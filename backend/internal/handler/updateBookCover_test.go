package handler_test

import (
	"strings"
	"testing"

	"github.com/JoaoAnunciacaoDev/Silverfish---A-book-tracker/backend/internal/handler"
)

func TestUpdateBookCoverRequest_Validate(t *testing.T) {
	tests := []struct {
		name      string
		req       handler.UpdateBookCoverRequest
		expectErr bool
		wantURL   string
	}{
		{
			name:      "valido com url https",
			req:       handler.UpdateBookCoverRequest{CoverURL: "  https://example.com/cover.jpg  "},
			expectErr: false,
			wantURL:   "https://example.com/cover.jpg",
		},
		{
			name:      "valido com url http",
			req:       handler.UpdateBookCoverRequest{CoverURL: "http://example.com/capa.png"},
			expectErr: false,
			wantURL:   "http://example.com/capa.png",
		},
		{
			name:      "valido vazio para remover capa",
			req:       handler.UpdateBookCoverRequest{CoverURL: "   "},
			expectErr: false,
			wantURL:   "",
		},
		{
			name:      "invalido esquema javascript",
			req:       handler.UpdateBookCoverRequest{CoverURL: "javascript:alert(1)"},
			expectErr: true,
		},
		{
			name:      "invalido texto sem esquema",
			req:       handler.UpdateBookCoverRequest{CoverURL: "example.com/cover.jpg"},
			expectErr: true,
		},
		{
			name:      "invalido url muito longa",
			req:       handler.UpdateBookCoverRequest{CoverURL: "https://example.com/" + strings.Repeat("a", 2040)},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.req
			err := req.Validate()
			if (err != nil) != tt.expectErr {
				t.Fatalf("Validate() erro = %v, expectErr = %v", err, tt.expectErr)
			}
			if !tt.expectErr && req.CoverURL != tt.wantURL {
				t.Errorf("CoverURL = %q, want %q", req.CoverURL, tt.wantURL)
			}
		})
	}
}
