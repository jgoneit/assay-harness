// Package markdown extracts inline code spans and source line references from Markdown
// without letting fenced code blocks or unmatched backticks invert span parity.
package markdown

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

// Ref is a parsed line reference inside an inline code span.
type Ref struct {
	Path       string
	Start, End int
}

var (
	colonRefPattern = regexp.MustCompile(`^([^\s:#]+):([0-9]+)(?:-([0-9]+))?$`)
	hashRefPattern  = regexp.MustCompile(`^([^\s:#]+)#L([0-9]+)(?:-L?([0-9]+))?$`)
)

// ParseRef reports whether span is a line reference (`path:line`, `path:a-b`, `path#La`,
// `path#La-Lb`, or `path#La-b`). Out-of-order or zero bounds still return ok=true so the caller
// counts them as invalid references rather than silently ignoring them.
func ParseRef(span string) (Ref, bool) {
	m := colonRefPattern.FindStringSubmatch(span)
	if m == nil {
		m = hashRefPattern.FindStringSubmatch(span)
	}
	if m == nil {
		return Ref{}, false
	}
	start, err1 := strconv.Atoi(m[2])
	end := start
	var err2 error
	if m[3] != "" {
		end, err2 = strconv.Atoi(m[3])
	}
	if err1 != nil || err2 != nil {
		return Ref{}, false
	}
	return Ref{Path: m[1], Start: start, End: end}, true
}

// MentionsPath reports whether any inline code span names path directly or with a line anchor.
func MentionsPath(spans []string, path string) bool {
	for _, s := range spans {
		if s == path || strings.HasPrefix(s, path+":") || strings.HasPrefix(s, path+"#L") {
			return true
		}
	}
	return false
}

// Digest returns the SHA-256 hex digest of body after trimming outer whitespace.
func Digest(body string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(body)))
	return hex.EncodeToString(sum[:])
}

// CodeSpans returns inline code spans from body, skipping fenced code blocks (``` or ~~~)
// and flushing inline parsing at Markdown block boundaries (blank lines, headings, list
// items, HTML block tags, and fences) so an odd backtick never inverts span parity later.
func CodeSpans(body string) []string {
	var spans []string
	var prose strings.Builder
	var fenceChar byte
	var fenceLen int
	flush := func() {
		if prose.Len() > 0 {
			spans = append(spans, parseInlineSpans(prose.String())...)
			prose.Reset()
		}
	}
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if fenceLen > 0 {
			if isClosingFence(line, fenceChar, fenceLen) {
				fenceChar, fenceLen = 0, 0
			}
			continue
		}
		if ch, n := openingFence(line); n > 0 {
			flush()
			fenceChar, fenceLen = ch, n
			continue
		}
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if isBlockBreak(line) {
			flush()
			spans = append(spans, parseInlineSpans(line)...)
			continue
		}
		if isListStart(line) {
			flush()
		}
		prose.WriteString(line)
		prose.WriteByte('\n')
	}
	flush()
	return spans
}

func isBlockBreak(line string) bool {
	trimmed := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(trimmed, "<details") || strings.HasPrefix(trimmed, "</details") || strings.HasPrefix(trimmed, "<summary") {
		return true
	}
	if leadingSpaces(line) <= 3 && strings.HasPrefix(trimmed, "#") {
		i := 0
		for i < len(trimmed) && trimmed[i] == '#' {
			i++
		}
		return i <= 6 && (i == len(trimmed) || trimmed[i] == ' ' || trimmed[i] == '\t')
	}
	return false
}

func isListStart(line string) bool {
	trimmed := strings.TrimLeft(line, " \t")
	if len(trimmed) >= 2 && (trimmed[0] == '-' || trimmed[0] == '*' || trimmed[0] == '+') && (trimmed[1] == ' ' || trimmed[1] == '\t') {
		return true
	}
	i := 0
	for i < len(trimmed) && trimmed[i] >= '0' && trimmed[i] <= '9' {
		i++
	}
	return i > 0 && i+1 < len(trimmed) && (trimmed[i] == '.' || trimmed[i] == ')') && (trimmed[i+1] == ' ' || trimmed[i+1] == '\t')
}

func openingFence(line string) (byte, int) {
	i := leadingSpaces(line)
	if i > 3 || i >= len(line) {
		return 0, 0
	}
	ch := line[i]
	if ch != '`' && ch != '~' {
		return 0, 0
	}
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	n := j - i
	if n < 3 {
		return 0, 0
	}
	// Per CommonMark, backtick fence info strings cannot contain backticks (that is an inline code span).
	if ch == '`' && strings.IndexByte(line[j:], '`') >= 0 {
		return 0, 0
	}
	return ch, n
}

func isClosingFence(line string, ch byte, minLen int) bool {
	i := leadingSpaces(line)
	if i > 3 || i >= len(line) || line[i] != ch {
		return false
	}
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	if j-i < minLen {
		return false
	}
	return strings.Trim(line[j:], " \t") == ""
}

func leadingSpaces(s string) int {
	i := 0
	for i < len(s) && s[i] == ' ' {
		i++
	}
	return i
}

func parseInlineSpans(s string) []string {
	var spans []string
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		openEnd := i
		for openEnd < len(s) && s[openEnd] == '`' {
			openEnd++
		}
		ticks := openEnd - i
		closeStart := findClosingTicks(s, openEnd, ticks)
		if closeStart < 0 {
			i = openEnd
			continue
		}
		content := strings.ReplaceAll(s[openEnd:closeStart], "\n", " ")
		if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.Trim(content, " ") != "" {
			content = content[1 : len(content)-1]
		}
		spans = append(spans, content)
		i = closeStart + ticks
	}
	return spans
}

func findClosingTicks(s string, from, ticks int) int {
	for j := from; j < len(s); {
		if s[j] != '`' {
			j++
			continue
		}
		end := j
		for end < len(s) && s[end] == '`' {
			end++
		}
		if end-j == ticks {
			return j
		}
		j = end
	}
	return -1
}
