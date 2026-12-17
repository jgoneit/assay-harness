package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadAndResolveLang(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil || len(cfg.Reviewers) != 0 || cfg.Lang != "" {
		t.Fatalf("missing config = %+v (%v)", cfg, err)
	}
	if err := os.WriteFile(filepath.Join(dir, File), []byte(`{"reviewers":["codex"],"lang":"en"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(dir)
	if err != nil || !slices.Equal(cfg.Reviewers, []string{"codex"}) || cfg.Lang != "en" {
		t.Fatalf("valid config = %+v (%v)", cfg, err)
	}
	for _, bad := range []string{
		`{"lang":"fr"}`,
		`{"unknown":1}`,
		`{"reviewers":["claude"]}{}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, File), []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir); err == nil {
			t.Errorf("Load(%s): expected error", bad)
		}
	}
	if got, err := ResolveLang("", "", ""); err != nil || got != "ko" {
		t.Errorf("default lang = %q (%v), want ko", got, err)
	}
	if got, err := ResolveLang("en", "ko", "ko"); err != nil || got != "en" {
		t.Errorf("flag precedence = %q (%v), want en", got, err)
	}
	if got, err := ResolveLang("", "en", "ko"); err != nil || got != "en" {
		t.Errorf("env precedence = %q (%v), want en", got, err)
	}
	if _, err := ResolveLang("jp", "", ""); err == nil {
		t.Error("invalid lang: expected error")
	}
}
