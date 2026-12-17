package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/JoaoAnunciacaoDev/Silverfish---A-book-tracker/backend/internal/schemas"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultSessionDuration  = 24 * time.Hour
	rememberSessionDuration = 30 * 24 * time.Hour
)

type LoginRequest struct {
	EmailOrUsername string `json:"email_or_username"`
	Password        string `json:"password"`
	RememberMe      bool   `json:"remember_me"`
}

// SessionExpiration retorna a duração da sessão no banco e o Max-Age do cookie HTTP.
// Quando rememberMe é falso, o cookie usa Max-Age=0 (cookie de sessão do navegador) e expira em 24h no servidor.
// Quando rememberMe é verdadeiro, o cookie e a sessão persistem por 30 dias.
func SessionExpiration(rememberMe bool) (time.Duration, int) {
	if rememberMe {
		return rememberSessionDuration, int(rememberSessionDuration.Seconds())
	}
	return defaultSessionDuration, 0
}

func (r *LoginRequest) Validate() error {
	r.EmailOrUsername = strings.ToLower(strings.TrimSpace(r.EmailOrUsername))
	if r.EmailOrUsername == "" {
		return errors.New("email ou nome de usuário é obrigatório")
	}
	if r.Password == "" {
		return errors.New("senha é obrigatória")
	}
	return nil
}

func LoginHandler(c *gin.Context) {
	request := LoginRequest{}
	if err := c.BindJSON(&request); err != nil {
		sendError(c, http.StatusBadRequest, "formato JSON inválido")
		return
	}

	if err := request.Validate(); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Busca usuário por email ou por username
	var user schemas.User
	if err := db.Where("email = ? OR username = ?", request.EmailOrUsername, request.EmailOrUsername).First(&user).Error; err != nil {
		sendError(c, http.StatusUnauthorized, "email/usuário ou senha incorretos")
		return
	}

	// Compara hash bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		sendError(c, http.StatusUnauthorized, "email/usuário ou senha incorretos")
		return
	}

	// Gera 32 bytes criptograficamente seguros para o token bruto do cookie
	rawTokenBytes := make([]byte, 32)
	if _, err := rand.Read(rawTokenBytes); err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao gerar sessão")
		return
	}
	rawToken := hex.EncodeToString(rawTokenBytes)

	sessionDuration, cookieMaxAge := SessionExpiration(request.RememberMe)

	// Salva no banco o HMAC-SHA256 do token usando SESSION_SECRET
	session := schemas.Session{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		Token:     HashSessionToken(rawToken),
		ExpiresAt: time.Now().Add(sessionDuration),
		CreatedAt: time.Now(),
	}

	if err := db.Create(&session).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao registrar sessão no banco")
		return
	}

	// Define cookie seguro HttpOnly (SameSite=None para cross-origin em produção, Lax em desenvolvimento)
	isProd := cfg.Env == "production"
	if isProd {
		c.SetSameSite(http.SameSiteNoneMode)
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}
	c.SetCookie(
		SessionCookieName,
		rawToken,
		cookieMaxAge,
		"/",
		"",
		isProd,
		true,
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "Login realizado com sucesso",
		"user":    user,
	})
}
