// Package config reads the optional .assay-harness.json at the top of a repository.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// File is the configuration file's name at the repository top.
const File = ".assay-harness.json"

// Config holds the three settings docs/design.md §3 allows.
type Config struct {
	Verify    []string `json:"verify"`     // the verification command as argv
	TestPaths []string `json:"test_paths"` // extra path prefixes that count as tests
	Reviewers []string `json:"reviewers"`  // reviewers for assay-harness review
}

// Load reads root/.assay-harness.json. A missing file is an empty Config; an unreadable file,
// invalid JSON or an unknown key is an error.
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
	return c, nil
}
