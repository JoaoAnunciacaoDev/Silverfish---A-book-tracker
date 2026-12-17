package handler

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/JoaoAnunciacaoDev/Silverfish---A-book-tracker/backend/internal/schemas"
	"github.com/gin-gonic/gin"
)

type UpdateBookCoverRequest struct {
	CoverURL string `json:"cover_url"`
}

func (r *UpdateBookCoverRequest) Validate() error {
	r.CoverURL = strings.TrimSpace(r.CoverURL)
	if r.CoverURL == "" {
		return nil
	}

	if len(r.CoverURL) > 2048 {
		return errors.New("a URL da capa não pode ultrapassar 2048 caracteres")
	}

	parsed, err := url.ParseRequestURI(r.CoverURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("informe uma URL válida iniciada por http:// ou https://")
	}

	return nil
}

func UpdateBookCoverHandler(c *gin.Context) {
	userVal, _ := c.Get("currentUser")
	user := userVal.(*schemas.User)
	id := strings.TrimSpace(c.Param("id"))

	var request UpdateBookCoverRequest
	if err := c.BindJSON(&request); err != nil {
		sendError(c, http.StatusBadRequest, "formato JSON inválido")
		return
	}

	if err := request.Validate(); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	var book schemas.Book
	if err := db.First(&book, "id = ?", id).Error; err != nil {
		sendError(c, http.StatusNotFound, "livro não encontrado no catálogo")
		return
	}

	if book.OpenLibraryKey != nil && strings.TrimSpace(*book.OpenLibraryKey) != "" {
		sendError(c, http.StatusForbidden, "apenas livros cadastrados manualmente podem ter a capa alterada")
		return
	}

	isOwner := book.CreatedBy != nil && *book.CreatedBy == user.ID
	if !isOwner && user.Role != "SUPERUSER" {
		sendError(c, http.StatusForbidden, "você não tem permissão para alterar a capa deste livro")
		return
	}

	book.CoverURL = request.CoverURL
	book.UpdatedAt = time.Now()

	if err := db.Save(&book).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao atualizar capa do livro")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Capa do livro atualizada com sucesso",
		"book":    book,
	})
}
