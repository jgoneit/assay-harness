// Package config reads the optional .assay-harness.json at the top of a repository.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// File is the configuration file's name at the repository top.
const File = ".assay-harness.json"

// Config holds the repository settings allowed by docs/design.md.
type Config struct {
	Reviewers []string `json:"reviewers"` // reviewers for assay-harness review
	Lang      string   `json:"lang"`      // optional facts and template language: "ko" or "en"
}

// Load reads root/.assay-harness.json. A missing file is an empty Config; invalid JSON, an
// unknown key, an unsupported lang, or anything after the one object is an error.
func Load(root string) (Config, error) {
	var c Config
	b, err := os.ReadFile(filepath.Join(root, File))
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", File, err)
	}
	if dec.Decode(new(json.RawMessage)) != io.EOF {
		return c, fmt.Errorf("%s: data after the configuration object", File)
	}
	if c.Lang != "" && c.Lang != "ko" && c.Lang != "en" {
		return c, fmt.Errorf("%s: unsupported lang %q (want \"ko\" or \"en\")", File, c.Lang)
	}
	return c, nil
}

// ResolveLang picks the output language with precedence: flag > env > config > "ko".
func ResolveLang(flagVal, envVal, cfgVal string) (string, error) {
	for _, v := range []string{flagVal, envVal, cfgVal} {
		if v == "" {
			continue
		}
		if v != "ko" && v != "en" {
			return "", fmt.Errorf("unsupported lang %q (want \"ko\" or \"en\")", v)
		}
		return v, nil
	}
	return "ko", nil
}
