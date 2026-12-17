package handler_test

import (
	"testing"
	"time"

	"github.com/JoaoAnunciacaoDev/Silverfish---A-book-tracker/backend/internal/handler"
)

func TestSessionExpiration(t *testing.T) {
	dur, maxAge := handler.SessionExpiration(false)
	if dur != 24*time.Hour {
		t.Errorf("SessionExpiration(false) duration = %v, want %v", dur, 24*time.Hour)
	}
	if maxAge != 0 {
		t.Errorf("SessionExpiration(false) maxAge = %d, want 0 (cookie de sessão)", maxAge)
	}

	dur, maxAge = handler.SessionExpiration(true)
	wantDur := 30 * 24 * time.Hour
	if dur != wantDur {
		t.Errorf("SessionExpiration(true) duration = %v, want %v", dur, wantDur)
	}
	if maxAge != int(wantDur.Seconds()) {
		t.Errorf("SessionExpiration(true) maxAge = %d, want %d", maxAge, int(wantDur.Seconds()))
	}
}
