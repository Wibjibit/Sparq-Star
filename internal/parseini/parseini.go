// Package parseini is a comment-preserving INI codec for daemon config files.
//
// Design goals
//
//   - Round-trip fidelity: decoding then re-encoding without Set/Delete calls
//     produces byte-identical output. Whole-line comments (# or ;), inline
//     comments (` #` or ` ;` after a value), blank lines, per-line CRLF or LF
//     terminators, a leading UTF-8 BOM, and spacing around `=` are preserved.
//   - Flat files: keys appearing before any [Section] header live in the
//     virtual section "" (empty string). Callers pass "" as the section name
//     to Get/Set/Delete/Keys for those keys. This supports daemon files like
//     ircddbgateway and dstarrepeater that have no section headers at all.
//   - Duplicate sections are rejected at Decode time (returns an error).
//   - Duplicate keys within a section: Get returns the last value encountered;
//     Set rewrites the first occurrence in place and drops the rest on
//     Encode. An untouched Doc round-trips all duplicates unchanged.
//   - Section order and key order within sections are preserved exactly as
//     they appeared at Decode time. Newly inserted sections or keys append.
//
// Non-goals
//
//   - No value-type coercion — everything is a string. Higher-level code
//     (the schema reflection layer) handles int/bool/float parsing.
//   - No case folding. "Key" and "key" are distinct. MMDVM-family INIs are
//     consistent within a given file, so case sensitivity is correct.
//   - No escape handling. Values are taken literally between `=` and the
//     inline-comment marker (or EOL). This matches MMDVM parser behaviour.
package parseini

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// Doc is a decoded INI document. The zero value is not usable; obtain one via
// Decode or by constructing an empty one with `&Doc{}` and populating via Set.
type Doc struct {
	// sections stores every parsed section in order, including the implicit
	// "" section used for flat (no-section) files. Section names are unique
	// within a Doc (Decode rejects duplicates).
	sections []*section
	// idx maps section name to its slot in sections for O(1) lookup.
	idx map[string]int
	// hasBOM remembers whether the decoded input started with a UTF-8 BOM,
	// so Encode reproduces it.
	hasBOM bool
}

// section is an ordered list of lines within a single INI section. Lines may
// be key-value pairs, whole-line comments, blank separators, or the section
// header itself (stored as the first line so its original formatting and any
// inline comment survive).
type section struct {
	name   string // canonical section name, no brackets; "" for flat/pre-header
	header *line  // the "[Section] ; maybe comment\n" line; nil for the flat section
	lines  []*line
	// keyIdx maps key name to the first slot in lines that defines it.
	keyIdx map[string]int
}

// line is a single textual line from the source plus its structure. Exactly
// one of (kind) determines which fields are meaningful. We keep the raw
// suffix (whitespace around `=`, inline comment, EOL) verbatim so Encode can
// emit byte-identical output for unmodified lines.
type line struct {
	kind    lineKind
	key     string // key name (lineKV only), no surrounding whitespace
	value   string // value text (lineKV only), no surrounding whitespace, no inline comment
	raw     string // full original line including EOL; authoritative for untouched lines
	dirty   bool   // true once Set/Delete mutated the line; Encode rebuilds from key/value
	deleted bool   // true to drop the line entirely on Encode
}

type lineKind int

const (
	lineBlank lineKind = iota
	lineComment
	lineSection
	lineKV
)

// Decode parses src and returns a Doc. A leading UTF-8 BOM is tolerated and
// remembered for re-emission. Duplicate section headers produce an error so
// silent data loss never happens.
func Decode(src []byte) (*Doc, error) {
	d := &Doc{idx: map[string]int{}}

	if bytes.HasPrefix(src, []byte{0xEF, 0xBB, 0xBF}) {
		d.hasBOM = true
		src = src[3:]
	}

	// The implicit "" section captures lines before any [Section] header.
	current := newSection("", nil)
	d.sections = append(d.sections, current)
	d.idx[""] = 0

	scanner := bufio.NewScanner(bytes.NewReader(src))
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	scanner.Split(scanLinesKeepEOL)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()
		body, eol := splitEOL(raw)
		trim := strings.TrimSpace(body)

		switch {
		case trim == "":
			current.lines = append(current.lines, &line{kind: lineBlank, raw: raw})

		case trim[0] == '#' || trim[0] == ';':
			current.lines = append(current.lines, &line{kind: lineComment, raw: raw})

		case trim[0] == '[':
			name, err := parseSectionHeader(trim)
			if err != nil {
				return nil, fmt.Errorf("parseini: line %d: %w", lineNum, err)
			}
			if _, dup := d.idx[name]; dup {
				return nil, fmt.Errorf("parseini: line %d: duplicate section %q", lineNum, name)
			}
			hdr := &line{kind: lineSection, raw: raw}
			_ = eol
			current = newSection(name, hdr)
			d.idx[name] = len(d.sections)
			d.sections = append(d.sections, current)

		default:
			key, value, err := parseKV(body)
			if err != nil {
				return nil, fmt.Errorf("parseini: line %d: %w", lineNum, err)
			}
			kv := &line{kind: lineKV, key: key, value: value, raw: raw}
			if _, exists := current.keyIdx[key]; !exists {
				current.keyIdx[key] = len(current.lines)
			}
			current.lines = append(current.lines, kv)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("parseini: scan: %w", err)
	}

	// Strip the implicit "" section if it never collected any lines — this
	// keeps Sections() clean for the common "well-formed with headers" case.
	if len(d.sections) > 0 && d.sections[0].name == "" && len(d.sections[0].lines) == 0 {
		d.sections = d.sections[1:]
		delete(d.idx, "")
		for i, s := range d.sections {
			d.idx[s.name] = i
		}
	}

	return d, nil
}

// Encode serialises the Doc back to bytes. For lines that have not been
// mutated, the original raw text (including spacing and inline comments) is
// emitted verbatim. Mutated lines are rewritten as `Key=Value` followed by
// the original EOL style where known (LF if the line was newly inserted).
func (d *Doc) Encode() []byte {
	var buf bytes.Buffer
	if d.hasBOM {
		buf.Write([]byte{0xEF, 0xBB, 0xBF})
	}
	for _, sec := range d.sections {
		if sec.header != nil {
			writeLine(&buf, sec.header)
		}
		for _, ln := range sec.lines {
			if ln.deleted {
				continue
			}
			writeLine(&buf, ln)
		}
	}
	return buf.Bytes()
}

// Get returns the current value for section/key and whether it exists. The
// empty string section ("") addresses keys from flat files.
func (d *Doc) Get(sectionName, key string) (string, bool) {
	s, ok := d.section(sectionName)
	if !ok {
		return "", false
	}
	slot, ok := s.keyIdx[key]
	if !ok {
		return "", false
	}
	// Walk from the first index forward to return the last non-deleted
	// occurrence — "last wins" semantics mirror the MMDVM upstream parser.
	last := ""
	found := false
	for i := slot; i < len(s.lines); i++ {
		ln := s.lines[i]
		if ln.kind != lineKV || ln.deleted || ln.key != key {
			continue
		}
		last = ln.value
		found = true
	}
	return last, found
}

// Set writes value under section/key. If the section does not exist it is
// appended. If the key does not exist in that section it is appended. If the
// key exists, the first occurrence is rewritten in place and subsequent
// duplicates are dropped on the next Encode.
func (d *Doc) Set(sectionName, key, value string) {
	s, ok := d.section(sectionName)
	if !ok {
		s = newSection(sectionName, &line{
			kind: lineSection,
			raw:  "[" + sectionName + "]\n",
		})
		if sectionName == "" {
			s.header = nil
		}
		d.idx[sectionName] = len(d.sections)
		d.sections = append(d.sections, s)
	}

	if slot, exists := s.keyIdx[key]; exists {
		s.lines[slot].value = value
		s.lines[slot].dirty = true
		s.lines[slot].deleted = false
		for i := slot + 1; i < len(s.lines); i++ {
			if s.lines[i].kind == lineKV && s.lines[i].key == key {
				s.lines[i].deleted = true
			}
		}
		return
	}

	s.keyIdx[key] = len(s.lines)
	s.lines = append(s.lines, &line{
		kind:  lineKV,
		key:   key,
		value: value,
		dirty: true,
	})
}

// Delete removes every occurrence of key in section. Returns true if at least
// one row was removed. The associated comments and blank lines are preserved
// so Encode still looks natural.
func (d *Doc) Delete(sectionName, key string) bool {
	s, ok := d.section(sectionName)
	if !ok {
		return false
	}
	if _, exists := s.keyIdx[key]; !exists {
		return false
	}
	removed := false
	for _, ln := range s.lines {
		if ln.kind == lineKV && ln.key == key && !ln.deleted {
			ln.deleted = true
			removed = true
		}
	}
	if removed {
		delete(s.keyIdx, key)
	}
	return removed
}

// Sections returns every section name in document order. The implicit ""
// section (flat keys) is included only if it still holds at least one line.
func (d *Doc) Sections() []string {
	out := make([]string, 0, len(d.sections))
	for _, s := range d.sections {
		out = append(out, s.name)
	}
	return out
}

// Keys returns every live key in section in original order. Deleted keys and
// duplicates collapsed by Set are omitted.
func (d *Doc) Keys(sectionName string) []string {
	s, ok := d.section(sectionName)
	if !ok {
		return nil
	}
	seen := map[string]struct{}{}
	out := []string{}
	for _, ln := range s.lines {
		if ln.kind != lineKV || ln.deleted {
			continue
		}
		if _, dup := seen[ln.key]; dup {
			continue
		}
		seen[ln.key] = struct{}{}
		out = append(out, ln.key)
	}
	return out
}

func (d *Doc) section(name string) (*section, bool) {
	i, ok := d.idx[name]
	if !ok {
		return nil, false
	}
	return d.sections[i], true
}

func newSection(name string, hdr *line) *section {
	return &section{
		name:   name,
		header: hdr,
		keyIdx: map[string]int{},
	}
}

func parseSectionHeader(trim string) (string, error) {
	// Accept "[Name]" optionally followed by whitespace + inline comment.
	// The raw line has already been scanned separately; here we only need
	// the name for keying, so any tail is ignored.
	if !strings.HasPrefix(trim, "[") {
		return "", errors.New("section header must start with '['")
	}
	end := strings.IndexByte(trim, ']')
	if end < 0 {
		return "", errors.New("section header missing ']'")
	}
	name := strings.TrimSpace(trim[1:end])
	if name == "" {
		return "", errors.New("empty section name")
	}
	return name, nil
}

// parseKV splits a body line into key/value, tolerating inline comments
// introduced by " ;" or " #" (a space must precede the comment marker so that
// values like URLs with `#fragment` are preserved literally).
func parseKV(body string) (string, string, error) {
	eq := strings.IndexByte(body, '=')
	if eq < 0 {
		return "", "", fmt.Errorf("expected key=value, got %q", strings.TrimSpace(body))
	}
	key := strings.TrimSpace(body[:eq])
	if key == "" {
		return "", "", errors.New("empty key")
	}
	raw := body[eq+1:]
	// Strip a leading and trailing EOL the caller didn't remove.
	raw = strings.TrimRight(raw, "\r\n")
	value, _ := splitInlineComment(raw)
	value = strings.TrimRight(strings.TrimLeft(value, " \t"), " \t")
	return key, value, nil
}

// splitInlineComment returns (value, comment) where comment is empty when
// there is none. A comment marker counts only if it is preceded by
// whitespace, so `URL=http://x/#y` does not get truncated.
func splitInlineComment(s string) (string, string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c == ';' || c == '#') && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return s[:i], s[i:]
		}
	}
	return s, ""
}

// splitEOL separates a raw line into its body and terminator ("", "\n",
// "\r\n"). The scanner preserves the EOL so round-tripping keeps per-line
// line-ending style intact.
func splitEOL(raw string) (string, string) {
	switch {
	case strings.HasSuffix(raw, "\r\n"):
		return raw[:len(raw)-2], "\r\n"
	case strings.HasSuffix(raw, "\n"):
		return raw[:len(raw)-1], "\n"
	default:
		return raw, ""
	}
}

// writeLine emits a single line. For untouched lines we write the raw buffer;
// for mutated or synthesised lines we rebuild from key/value and append a LF.
func writeLine(buf *bytes.Buffer, ln *line) {
	if !ln.dirty && ln.raw != "" {
		buf.WriteString(ln.raw)
		return
	}
	switch ln.kind {
	case lineBlank:
		if ln.raw != "" {
			buf.WriteString(ln.raw)
		} else {
			buf.WriteByte('\n')
		}
	case lineComment, lineSection:
		if ln.raw != "" {
			buf.WriteString(ln.raw)
		}
	case lineKV:
		buf.WriteString(ln.key)
		buf.WriteByte('=')
		buf.WriteString(ln.value)
		// Preserve the original EOL style where possible.
		_, eol := splitEOL(ln.raw)
		if eol == "" {
			eol = "\n"
		}
		buf.WriteString(eol)
	}
}

// scanLinesKeepEOL is like bufio.ScanLines but keeps the trailing "\n" or
// "\r\n" in the returned token. This lets Encode reproduce mixed line-ending
// styles without guesswork.
func scanLinesKeepEOL(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[:i+1], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
