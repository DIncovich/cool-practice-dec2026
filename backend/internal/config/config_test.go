package config_test

import (
	"testing"

	"cool-practice/backend/internal/config"
)

func TestLoad(t *testing.T) {
	t.Setenv("PORT", "")
	if got := config.Load().Port; got != "3000" {
		t.Errorf("port without PORT = %q, want 3000", got)
	}

	t.Setenv("PORT", "8080")
	if got := config.Load().Port; got != "8080" {
		t.Errorf("port = %q, want 8080", got)
	}
}
