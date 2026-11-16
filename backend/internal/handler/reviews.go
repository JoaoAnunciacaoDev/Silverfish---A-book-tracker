package handler

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/JoaoAnunciacaoDev/Silverfish---A-book-tracker/backend/internal/schemas"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateReviewRequest struct {
	Rating     *float64 `json:"rating"`
	Comment    string   `json:"comment"`
	HasSpoiler bool     `json:"has_spoiler"`
}

func (r *CreateReviewRequest) Validate() error {
	if r.Rating == nil {
		return errors.New("a nota é obrigatória (de 0 a 10)")
	}
	if *r.Rating < 0 || *r.Rating > 10 {
		return errors.New("a nota deve estar entre 0 e 10")
	}

	stepVal := *r.Rating * 2
	if math.Abs(stepVal-math.Round(stepVal)) > 1e-6 {
		return errors.New("a nota deve estar em intervalos de 0.5 (ex: 0.5, 1.0, 1.5, ...)")
	}

	r.Comment = strings.TrimSpace(r.Comment)
	if len([]rune(r.Comment)) > 1000 {
		return errors.New("o comentário não pode ultrapassar 1000 caracteres")
	}

	return nil
}

type UpdateReviewRequest struct {
	Rating     *float64 `json:"rating"`
	Comment    *string  `json:"comment"`
	HasSpoiler *bool    `json:"has_spoiler"`
}

func (r *UpdateReviewRequest) Validate() error {
	if r.Rating != nil {
		if *r.Rating < 0 || *r.Rating > 10 {
			return errors.New("a nota deve estar entre 0 e 10")
		}
		stepVal := *r.Rating * 2
		if math.Abs(stepVal-math.Round(stepVal)) > 1e-6 {
			return errors.New("a nota deve estar em intervalos de 0.5 (ex: 0.5, 1.0, 1.5, ...)")
		}
	}

	if r.Comment != nil {
		*r.Comment = strings.TrimSpace(*r.Comment)
		if len([]rune(*r.Comment)) > 1000 {
			return errors.New("o comentário não pode ultrapassar 1000 caracteres")
		}
	}

	return nil
}

// CreateBookReviewHandler cria ou atualiza a avaliação para um livro da estante
func CreateBookReviewHandler(c *gin.Context) {
	userVal, _ := c.Get("currentUser")
	user := userVal.(*schemas.User)
	bookID := c.Param("id")

	var req CreateReviewRequest
	if err := c.BindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "formato JSON inválido")
		return
	}

	if err := req.Validate(); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// 1. Verifica se o livro existe
	var book schemas.Book
	if err := db.First(&book, "id = ?", bookID).Error; err != nil {
		sendError(c, http.StatusNotFound, "livro não encontrado")
		return
	}

	// 2. Verifica se o usuário tem o livro na estante
	var userBook schemas.UserBook
	if err := db.Where("user_id = ? AND book_id = ?", user.ID, bookID).First(&userBook).Error; err != nil {
		sendError(c, http.StatusBadRequest, "você só pode avaliar livros adicionados à sua estante")
		return
	}

	now := time.Now()

	// 3. Se já existe avaliação do usuário para este livro, atualiza suavemente (upsert)
	var existingReview schemas.BookReview
	if err := db.Where("user_id = ? AND book_id = ?", user.ID, bookID).First(&existingReview).Error; err == nil {
		existingReview.Rating = *req.Rating
		existingReview.Comment = req.Comment
		existingReview.HasSpoiler = req.HasSpoiler
		existingReview.UpdatedAt = now

		if err := db.Save(&existingReview).Error; err != nil {
			sendError(c, http.StatusInternalServerError, "erro ao atualizar avaliação")
			return
		}

		_ = RecordActivity(db, user.ID, schemas.ActivityReviewPosted, &bookID, map[string]interface{}{
			"rating":      existingReview.Rating,
			"comment":     existingReview.Comment,
			"has_spoiler": existingReview.HasSpoiler,
			"book_title":  book.Title,
		})

		existingReview.User = user
		existingReview.Book = &book

		c.JSON(http.StatusOK, gin.H{
			"message": "Avaliação atualizada com sucesso",
			"review":  existingReview,
		})
		return
	}

	review := schemas.BookReview{
		ID:         uuid.NewString(),
		UserID:     user.ID,
		BookID:     bookID,
		Rating:     *req.Rating,
		Comment:    req.Comment,
		HasSpoiler: req.HasSpoiler,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := db.Create(&review).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao registrar avaliação")
		return
	}

	// Emite atividade no feed social
	_ = RecordActivity(db, user.ID, schemas.ActivityReviewPosted, &bookID, map[string]interface{}{
		"rating":      review.Rating,
		"comment":     review.Comment,
		"has_spoiler": review.HasSpoiler,
		"book_title":  book.Title,
	})

	review.User = user
	review.Book = &book

	c.JSON(http.StatusCreated, gin.H{
		"message": "Avaliação registrada com sucesso",
		"review":  review,
	})
}

// ListBookReviewsHandler lista avaliações de um livro específico
func ListBookReviewsHandler(c *gin.Context) {
	bookID := c.Param("id")

	var reviews []schemas.BookReview
	if err := db.Preload("User").Where("book_id = ?", bookID).Order("created_at DESC").Find(&reviews).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao consultar avaliações")
		return
	}

	// Calcula média
	var avgRating float64
	var count int64
	db.Model(&schemas.BookReview{}).Where("book_id = ?", bookID).Count(&count)
	if count > 0 {
		var sum float64
		db.Model(&schemas.BookReview{}).Where("book_id = ?", bookID).Select("COALESCE(SUM(rating), 0)").Scan(&sum)
		avgRating = sum / float64(count)
	}

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
		"count":   count,
		"average": avgRating,
	})
}

// ListMyReviewsHandler lista todas as avaliações feitas pelo usuário autenticado
func ListMyReviewsHandler(c *gin.Context) {
	userVal, _ := c.Get("currentUser")
	user := userVal.(*schemas.User)

	var reviews []schemas.BookReview
	if err := db.Preload("Book").Where("user_id = ?", user.ID).Order("created_at DESC").Find(&reviews).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao consultar suas avaliações")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
		"count":   len(reviews),
	})
}

// UpdateReviewHandler atualiza nota ou comentário de uma avaliação do próprio usuário
func UpdateReviewHandler(c *gin.Context) {
	userVal, _ := c.Get("currentUser")
	user := userVal.(*schemas.User)
	reviewID := c.Param("id")

	var req UpdateReviewRequest
	if err := c.BindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "formato JSON inválido")
		return
	}

	if err := req.Validate(); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	var review schemas.BookReview
	if err := db.Where("id = ? AND user_id = ?", reviewID, user.ID).First(&review).Error; err != nil {
		sendError(c, http.StatusNotFound, "avaliação não encontrada")
		return
	}

	if req.Rating != nil {
		review.Rating = *req.Rating
	}
	if req.Comment != nil {
		review.Comment = *req.Comment
	}
	if req.HasSpoiler != nil {
		review.HasSpoiler = *req.HasSpoiler
	}
	review.UpdatedAt = time.Now()

	if err := db.Save(&review).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao salvar avaliação")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Avaliação atualizada com sucesso",
		"review":  review,
	})
}

// DeleteReviewHandler exclui uma avaliação existente
func DeleteReviewHandler(c *gin.Context) {
	userVal, _ := c.Get("currentUser")
	user := userVal.(*schemas.User)
	reviewID := c.Param("id")

	var review schemas.BookReview
	if err := db.Where("id = ? AND user_id = ?", reviewID, user.ID).First(&review).Error; err != nil {
		sendError(c, http.StatusNotFound, "avaliação não encontrada")
		return
	}

	if err := db.Delete(&review).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "erro ao excluir avaliação")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Avaliação excluída com sucesso",
	})
}
