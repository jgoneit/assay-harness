// Package review builds review packets, read-only HEAD snapshots, and origin checks.
package review

import (
	"bytes"
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jgoneit/assay-harness/internal/gitx"
	"github.com/jgoneit/assay-harness/internal/verify"
)

//go:embed instructions.md
var instructions string

const (
	DefaultMaxBytes = 256 << 10
	MaxMaxBytes     = 900_000
	PacketPath      = ".assay-harness/PACKET.md" // inside the snapshot
)

type Options struct {
	Root, Base, Head, Context string // Root is repo top; Base, Head are full commit ids; Context "" for none
	MaxBytes                  int    // 0 means DefaultMaxBytes
}

type FileSize struct {
	Path  string
	Bytes int
}

// TooLarge is Packet's error when the packet is larger than the limit.
type TooLarge struct {
	Size, Max int
	Largest   []FileSize // up to five changed files, largest diff first, ties by path
}

func (e *TooLarge) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "review packet is %d bytes (limit %d)", e.Size, e.Max)
	for _, f := range e.Largest {
		fmt.Fprintf(&b, "\n  %s: %d bytes", f.Path, f.Bytes)
	}
	return b.String()
}

var lockFiles = map[string]bool{"go.sum": true, "package-lock.json": true, "pnpm-lock.yaml": true, "yarn.lock": true, "Cargo.lock": true, "poetry.lock": true}

// Packet builds the review packet of docs/design.md §7-2.
func Packet(o Options) ([]byte, error) {
	maxBytes := cmp.Or(o.MaxBytes, DefaultMaxBytes)
	if maxBytes < 0 || maxBytes > MaxMaxBytes {
		return nil, fmt.Errorf("review: max-bytes %d out of range (1..%d)", maxBytes, MaxMaxBytes)
	}
	var buf bytes.Buffer
	buf.WriteString(instructions)
	add := func(title, body string) {
		fmt.Fprintf(&buf, "\n## %s\n\n%s", title, body)
		if body != "" && body[len(body)-1] != '\n' {
			buf.WriteByte('\n')
		}
	}
	if out, err := gitx.Run(o.Root, "ls-tree", "-z", "--full-tree", "--end-of-options", o.Head, "--", "REVIEW.md"); err != nil {
		return nil, err
	} else if meta, _, ok := strings.Cut(string(out), "\t"); ok {
		if f := strings.Fields(meta); len(f) == 3 && f[1] == "blob" && (f[0] == "100644" || f[0] == "100755") {
			md, err := gitx.Run(o.Root, "cat-file", "blob", f[2])
			if err != nil {
				return nil, err
			}
			add("REVIEW.md", string(md))
		}
	}
	if b, err := os.ReadFile(filepath.Join(o.Root, verify.Private, "brief.md")); err == nil {
		add("Brief", string(b))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if o.Context != "" {
		b, err := os.ReadFile(o.Context)
		if err != nil {
			return nil, err
		}
		add("Context", string(b))
	}
	changes, err := gitx.Unrenamed(o.Root, o.Base, o.Head)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(changes, func(a, b gitx.Change) int { return cmp.Compare(a.Path, b.Path) })
	var list strings.Builder
	var tests, other []gitx.Change
	for _, c := range changes {
		stat, tag := fmt.Sprintf("+%d/-%d", c.Added, c.Deleted), ""
		if c.Binary {
			stat = "(binary)"
		}
		if verify.IsTest(c.Path) {
			tests, tag = append(tests, c), " [test]"
		} else {
			other = append(other, c)
		}
		fmt.Fprintf(&list, "- %s %s%s\n", c.Path, stat, tag)
	}
	add("Changed files", cmp.Or(list.String(), "(none)\n"))
	d, err := diffSection(o, tests)
	if err == nil {
		add("Test diff", cmp.Or(d, "(none)\n"))
		d, err = diffSection(o, other)
	}
	if err != nil {
		return nil, err
	}
	add("Other diff", cmp.Or(d, "(none)\n"))
	if buf.Len() <= maxBytes {
		return buf.Bytes(), nil
	}
	sizes := make([]FileSize, len(changes))
	for i, c := range changes {
		d, err := diffSection(o, changes[i:i+1])
		if err != nil {
			return nil, err
		}
		sizes[i] = FileSize{c.Path, len(d)}
	}
	slices.SortFunc(sizes, func(a, b FileSize) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Path, b.Path)) })
	return nil, &TooLarge{Size: buf.Len(), Max: maxBytes, Largest: sizes[:min(len(sizes), 5)]}
}

func diffSection(o Options, changes []gitx.Change) (string, error) {
	args := []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames",
		"--no-relative", "--src-prefix=a/", "--dst-prefix=b/", "--end-of-options", o.Base, o.Head, "--"}
	base := len(args)
	var locks strings.Builder
	for _, c := range changes {
		if lockFiles[filepath.Base(c.Path)] {
			fmt.Fprintf(&locks, "%s +%d/-%d omitted\n", c.Path, c.Added, c.Deleted)
		} else {
			args = append(args, ":(top,literal)"+c.Path)
		}
	}
	if len(args) == base {
		return locks.String(), nil
	}
	out, err := gitx.Run(o.Root, args...)
	return string(out) + locks.String(), err
}

// Snapshot extracts head's tree into src/ of a new temporary folder, writes packet to
// src/<PacketPath>, and makes src read-only; cleanup restores folder write bits and deletes it.
func Snapshot(root, head string, packet []byte) (src string, cleanup func() error, err error) {
	archive, err := gitx.Archive(root, head)
	if err != nil {
		return "", nil, err
	}
	tmp, err := os.MkdirTemp("", "assay-harness-review-*")
	if err != nil {
		return "", nil, err
	}
	src = filepath.Join(tmp, "src")
	clean := func() error { return errors.Join(chmodTree(src, true), os.RemoveAll(tmp)) }
	defer func() {
		if err != nil {
			_ = clean()
			src, cleanup = "", nil
		}
	}()
	if err = os.Mkdir(src, 0o755); err != nil {
		return
	}
	cmd := exec.Command("tar", "-x", "-f", "-", "-C", src)
	cmd.Stdin = bytes.NewReader(archive)
	if out, e := cmd.CombinedOutput(); e != nil {
		return "", nil, fmt.Errorf("tar extract: %w: %s", e, strings.TrimSpace(string(out)))
	}
	dst := filepath.Join(src, PacketPath)
	if fi, e := os.Lstat(filepath.Dir(dst)); (e == nil && !fi.IsDir()) || (e != nil && !errors.Is(e, fs.ErrNotExist)) {
		return "", nil, cmp.Or(e, fmt.Errorf("review: %s parent is not a directory", PacketPath))
	}
	if _, e := os.Lstat(dst); !errors.Is(e, fs.ErrNotExist) {
		return "", nil, cmp.Or(e, fmt.Errorf("review: snapshot already contains %s", PacketPath))
	}
	if err = os.MkdirAll(filepath.Dir(dst), 0o755); err == nil {
		if err = os.WriteFile(dst, packet, 0o644); err == nil {
			err = chmodTree(src, false)
		}
	}
	return src, clean, err
}

// chmodTree strips write bits (writable=false) or restores folder owner write bits, skipping symlinks.
func chmodTree(src string, writable bool) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if writable && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || d.Type()&fs.ModeSymlink != 0 || (writable && !d.IsDir()) {
			return err
		}
		info, err := d.Info()
		if err != nil || info.Mode()&fs.ModeSymlink != 0 {
			return err
		}
		if writable {
			return os.Chmod(p, info.Mode().Perm()|0o200)
		}
		return os.Chmod(p, info.Mode().Perm()&^0o222)
	})
}

// Origin is the state of the original repository that a review must not change (§7-6).
type Origin struct {
	Head   string
	Status []gitx.Entry
}

// Capture reads HEAD's commit and gitx.Status(root, verify.Private).
func Capture(root string) (o Origin, err error) {
	if o.Head, err = gitx.Commit(root, "HEAD"); err == nil {
		o.Status, err = gitx.Status(root, verify.Private)
	}
	return o, err
}

func (o Origin) Same(p Origin) bool { return o.Head == p.Head && slices.Equal(o.Status, p.Status) }
