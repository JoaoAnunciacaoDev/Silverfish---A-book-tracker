package handler_test

import (
	"strings"
	"testing"

	"github.com/JoaoAnunciacaoDev/Silverfish---A-book-tracker/backend/internal/handler"
)

func TestCreateReviewRequest_Validate(t *testing.T) {
	floatPtr := func(v float64) *float64 { return &v }

	tests := []struct {
		name      string
		req       handler.CreateReviewRequest
		expectErr bool
	}{
		{
			name:      "valido com nota 10 e comentario",
			req:       handler.CreateReviewRequest{Rating: floatPtr(10), Comment: "Excelente livro!", HasSpoiler: false},
			expectErr: false,
		},
		{
			name:      "valido com nota quebrada 2.5 e spoiler",
			req:       handler.CreateReviewRequest{Rating: floatPtr(2.5), Comment: "Final chocante", HasSpoiler: true},
			expectErr: false,
		},
		{
			name:      "valido com nota 0.5",
			req:       handler.CreateReviewRequest{Rating: floatPtr(0.5), Comment: "Muito fraco"},
			expectErr: false,
		},
		{
			name:      "valido com nota 0 sem comentario",
			req:       handler.CreateReviewRequest{Rating: floatPtr(0), Comment: ""},
			expectErr: false,
		},
		{
			name:      "invalido com step fora de 0.5 (ex: 2.3)",
			req:       handler.CreateReviewRequest{Rating: floatPtr(2.3), Comment: "Nota estranha"},
			expectErr: true,
		},
		{
			name:      "invalido sem nota",
			req:       handler.CreateReviewRequest{Rating: nil, Comment: "Sem nota"},
			expectErr: true,
		},
		{
			name:      "invalido com nota negativa",
			req:       handler.CreateReviewRequest{Rating: floatPtr(-1), Comment: "Ruim"},
			expectErr: true,
		},
		{
			name:      "invalido com nota maior que 10",
			req:       handler.CreateReviewRequest{Rating: floatPtr(10.5), Comment: "Top"},
			expectErr: true,
		},
		{
			name:      "invalido com comentario acima de 1000 caracteres",
			req:       handler.CreateReviewRequest{Rating: floatPtr(8.5), Comment: strings.Repeat("A", 1001)},
			expectErr: true,
		},
		{
			name:      "valido com comentario exatamente 1000 caracteres",
			req:       handler.CreateReviewRequest{Rating: floatPtr(8.5), Comment: strings.Repeat("B", 1000)},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.expectErr {
				t.Errorf("Validate() erro = %v, expectErr = %v", err, tt.expectErr)
			}
		})
	}
}

func TestUpdateReviewRequest_Validate(t *testing.T) {
	floatPtr := func(v float64) *float64 { return &v }
	strPtr := func(v string) *string { return &v }
	boolPtr := func(v bool) *bool { return &v }

	tests := []struct {
		name      string
		req       handler.UpdateReviewRequest
		expectErr bool
	}{
		{
			name:      "valido alterando apenas nota inteira",
			req:       handler.UpdateReviewRequest{Rating: floatPtr(9)},
			expectErr: false,
		},
		{
			name:      "valido alterando nota para decimal 7.5 e spoiler",
			req:       handler.UpdateReviewRequest{Rating: floatPtr(7.5), HasSpoiler: boolPtr(true)},
			expectErr: false,
		},
		{
			name:      "valido alterando apenas comentario",
			req:       handler.UpdateReviewRequest{Comment: strPtr("Novo comentario")},
			expectErr: false,
		},
		{
			name:      "invalido com step fora de 0.5 (ex: 4.8)",
			req:       handler.UpdateReviewRequest{Rating: floatPtr(4.8)},
			expectErr: true,
		},
		{
			name:      "invalido com nota maior que 10",
			req:       handler.UpdateReviewRequest{Rating: floatPtr(12)},
			expectErr: true,
		},
		{
			name:      "invalido com comentario maior que 1000 chars",
			req:       handler.UpdateReviewRequest{Comment: strPtr(strings.Repeat("X", 1001))},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.expectErr {
				t.Errorf("Validate() erro = %v, expectErr = %v", err, tt.expectErr)
			}
		})
	}
}
