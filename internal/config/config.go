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

// Config holds the two settings docs/design.md §3 allows.
type Config struct {
	Verify    []string `json:"verify"`    // the verification command as argv
	Reviewers []string `json:"reviewers"` // reviewers for assay-harness review
}

// Load reads root/.assay-harness.json. A missing file is an empty Config; invalid JSON, an
// unknown key or anything after the one object is an error.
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
	return c, nil
}
