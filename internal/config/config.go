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

// Config holds the three settings docs/design.md §3 allows.
type Config struct {
	Verify    []string `json:"verify"`     // the verification command as argv
	TestPaths []string `json:"test_paths"` // extra path prefixes that count as tests
	Reviewers []string `json:"reviewers"`  // reviewers for assay-harness review
}

// Load reads root/.assay-harness.json. A missing file is an empty Config.
func Load(root string) (Config, error) {
	b, err := os.ReadFile(filepath.Join(root, File))
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	return Parse(b)
}

// TestPathsAt reads test_paths from a configuration committed earlier. Unknown keys and data
// after the first object are ignored: that file is history, not the configuration being run.
func TestPathsAt(b []byte) ([]string, error) {
	var c Config
	err := json.NewDecoder(bytes.NewReader(b)).Decode(&c)
	return c.TestPaths, err
}

// Parse decodes one configuration object. Invalid JSON, an unknown key or anything after the
// object is an error.
func Parse(b []byte) (Config, error) {
	var c Config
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
