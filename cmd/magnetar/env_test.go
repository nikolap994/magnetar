package main

import (
	"testing"

	"github.com/nikolap994/magnetar/internal/auth"
	"github.com/nikolap994/magnetar/internal/config"
)

func TestExamplePasswordsAreRefused(t *testing.T) {
	for _, pw := range examplePasswords {
		store, err := config.Load(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("MAGNETAR_PASSWORD", pw)
		if err := applyEnv(store); err == nil {
			t.Errorf("%q from the documentation was accepted", pw)
		}
		if store.Get().PasswordHash != "" {
			t.Errorf("%q was saved", pw)
		}
	}

	s := config.Defaults()
	s.WebHost = "0.0.0.0"
	s.PasswordHash, _ = auth.HashPassword("change-me-please")
	if !examplePasswordInUse(s) {
		t.Error("an exposed server still using the example password was not noticed")
	}
	s.PasswordHash, _ = auth.HashPassword("a password of my own")
	if examplePasswordInUse(s) {
		t.Error("a real password was flagged")
	}
}
