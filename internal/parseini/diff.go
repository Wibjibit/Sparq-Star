package parseini

import (
	"bytes"
	"fmt"
	"strings"
)

// Diff returns a unified diff (3 lines of context) comparing the receiver's
// current Encode output against other's. When the two documents are
// byte-identical the result is the empty string. The output format matches
// GNU diff `-u` closely enough for Phase 4's audit log and UI preview.
//
// Implementation is a simple line-based longest-common-subsequence walk; we
// deliberately avoid the full Myers algorithm because daemon INIs rarely
// exceed a few hundred lines and LCS is easier to audit for correctness.
func (d *Doc) Diff(other *Doc) string {
	var a, b []string
	if d != nil {
		a = splitLinesRetainingEOL(d.Encode())
	}
	if other != nil {
		b = splitLinesRetainingEOL(other.Encode())
	}
	return unifiedDiff(a, b, 3)
}

func splitLinesRetainingEOL(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	out := []string{}
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			out = append(out, string(data[start:i+1]))
			start = i + 1
		}
	}
	if start < len(data) {
		out = append(out, string(data[start:]))
	}
	return out
}

// lcs returns the indices (ia, ib) of matching lines in order. Memory is
// O(len(a)*len(b)) which is fine for files we ever serve (<10k lines).
func lcs(a, b []string) [][2]int {
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if a[i] == b[j] {
				dp[i+1][j+1] = dp[i][j] + 1
			} else if dp[i][j+1] >= dp[i+1][j] {
				dp[i+1][j+1] = dp[i][j+1]
			} else {
				dp[i+1][j+1] = dp[i+1][j]
			}
		}
	}
	pairs := make([][2]int, 0, dp[m][n])
	i, j := m, n
	for i > 0 && j > 0 {
		switch {
		case a[i-1] == b[j-1]:
			pairs = append([][2]int{{i - 1, j - 1}}, pairs...)
			i--
			j--
		case dp[i-1][j] >= dp[i][j-1]:
			i--
		default:
			j--
		}
	}
	return pairs
}

type diffOp struct {
	kind byte // ' ', '-', '+'
	ai   int
	bi   int
	text string
}

func buildOps(a, b []string, matches [][2]int) []diffOp {
	ops := make([]diffOp, 0, len(a)+len(b))
	ai, bi := 0, 0
	for _, m := range matches {
		for ai < m[0] {
			ops = append(ops, diffOp{kind: '-', ai: ai, bi: -1, text: a[ai]})
			ai++
		}
		for bi < m[1] {
			ops = append(ops, diffOp{kind: '+', ai: -1, bi: bi, text: b[bi]})
			bi++
		}
		ops = append(ops, diffOp{kind: ' ', ai: ai, bi: bi, text: a[ai]})
		ai++
		bi++
	}
	for ai < len(a) {
		ops = append(ops, diffOp{kind: '-', ai: ai, bi: -1, text: a[ai]})
		ai++
	}
	for bi < len(b) {
		ops = append(ops, diffOp{kind: '+', ai: -1, bi: bi, text: b[bi]})
		bi++
	}
	return ops
}

// unifiedDiff renders ops as unified-diff hunks with `context` lines on each
// side. Hunks that overlap (because two change regions are closer than
// 2*context lines apart) are merged into one.
func unifiedDiff(a, b []string, context int) string {
	matches := lcs(a, b)
	ops := buildOps(a, b, matches)
	if !hasChanges(ops) {
		return ""
	}

	var buf bytes.Buffer

	i := 0
	for i < len(ops) {
		if ops[i].kind == ' ' {
			i++
			continue
		}
		// Start of a change region; back up by `context` equal lines.
		start := i
		for start > 0 && ops[start-1].kind == ' ' && i-start < context {
			start--
		}
		// Extend end of hunk while changes remain within 2*context gap.
		end := i
		for end < len(ops) {
			if ops[end].kind != ' ' {
				end++
				continue
			}
			// Look ahead up to 2*context equal lines; if another change
			// follows, swallow them into this hunk.
			next := end
			for next < len(ops) && ops[next].kind == ' ' && next-end < 2*context {
				next++
			}
			if next < len(ops) && ops[next].kind != ' ' {
				end = next
				continue
			}
			break
		}
		// Append trailing context up to `context` lines.
		tail := 0
		for end < len(ops) && ops[end].kind == ' ' && tail < context {
			end++
			tail++
		}

		writeHunk(&buf, ops[start:end])
		i = end
	}

	return buf.String()
}

func hasChanges(ops []diffOp) bool {
	for _, op := range ops {
		if op.kind != ' ' {
			return true
		}
	}
	return false
}

func writeHunk(buf *bytes.Buffer, ops []diffOp) {
	aStart, aCount, bStart, bCount := hunkRange(ops)
	fmt.Fprintf(buf, "@@ -%d,%d +%d,%d @@\n",
		aStart, aCount, bStart, bCount)
	for _, op := range ops {
		buf.WriteByte(op.kind)
		// Trim the trailing newline so we can apply our own and emit the
		// "\ No newline at end of file" marker when it is missing.
		txt := op.text
		hasNL := strings.HasSuffix(txt, "\n")
		if hasNL {
			txt = strings.TrimSuffix(txt, "\n")
			txt = strings.TrimSuffix(txt, "\r")
		}
		buf.WriteString(txt)
		buf.WriteByte('\n')
		if !hasNL {
			buf.WriteString("\\ No newline at end of file\n")
		}
	}
}

func hunkRange(ops []diffOp) (aStart, aCount, bStart, bCount int) {
	aStart, bStart = 0, 0
	for _, op := range ops {
		if op.ai >= 0 && aStart == 0 {
			aStart = op.ai + 1
		}
		if op.bi >= 0 && bStart == 0 {
			bStart = op.bi + 1
		}
	}
	for _, op := range ops {
		switch op.kind {
		case ' ':
			aCount++
			bCount++
		case '-':
			aCount++
		case '+':
			bCount++
		}
	}
	if aStart == 0 && aCount == 0 {
		// All additions against an empty left side.
		aStart = 0
	} else if aStart == 0 {
		aStart = 1
	}
	if bStart == 0 && bCount == 0 {
		bStart = 0
	} else if bStart == 0 {
		bStart = 1
	}
	return
}
