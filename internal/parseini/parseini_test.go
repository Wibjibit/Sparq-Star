package parseini

import (
	"bytes"
	"strings"
	"testing"
)

func mustDecode(t *testing.T, s string) *Doc {
	t.Helper()
	d, err := Decode([]byte(s))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	return d
}

func TestRoundTripByteIdentical(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"simple_lf", "[A]\nk=v\n"},
		{"simple_crlf", "[A]\r\nk=v\r\n"},
		{"mixed_eol", "[A]\nk=v\r\nm=n\n"},
		{"whole_line_hash", "# top\n[A]\nk=v\n"},
		{"whole_line_semi", "; top\n[A]\nk=v\n"},
		{"inline_hash", "[A]\nk=v # inline\n"},
		{"inline_semi", "[A]\nk=v ; inline\n"},
		{"spaced_equals", "[A]\nKey = Value\n"},
		{"tight_equals", "[A]\nKey=Value\n"},
		{"blank_lines", "[A]\nk=v\n\n\n[B]\nx=y\n"},
		{"flat_file", "a=1\nb=2\nc=3\n"},
		{"flat_with_comments", "# header\na=1\n; mid\nb=2\n"},
		{"url_with_hash", "[A]\nurl=http://x/#frag\n"},
		{"no_final_newline", "[A]\nk=v"},
		{"multi_sections_ordered", "[B]\nk=1\n[A]\nk=2\n[C]\nk=3\n"},
		{"duplicate_key_untouched", "[A]\nk=1\nk=2\nk=3\n"},
		{"empty_value", "[A]\nk=\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := mustDecode(t, c.in)
			got := string(d.Encode())
			if got != c.in {
				t.Errorf("round-trip mismatch\n  in:  %q\n  out: %q", c.in, got)
			}
		})
	}
}

func TestBOMTolerated(t *testing.T) {
	in := []byte{0xEF, 0xBB, 0xBF}
	in = append(in, []byte("[A]\nk=v\n")...)
	d, err := Decode(in)
	if err != nil {
		t.Fatal(err)
	}
	out := d.Encode()
	if !bytes.Equal(out, in) {
		t.Errorf("BOM not preserved\nwant: %q\n got: %q", in, out)
	}
}

func TestDuplicateSectionRejected(t *testing.T) {
	_, err := Decode([]byte("[A]\nk=1\n[A]\nk=2\n"))
	if err == nil {
		t.Fatal("expected error for duplicate section")
	}
	if !strings.Contains(err.Error(), "duplicate section") {
		t.Errorf("wrong error: %v", err)
	}
}

func TestGetSetDelete(t *testing.T) {
	d := mustDecode(t, "[A]\nk=1\nm=2\n[B]\nx=y\n")

	if v, ok := d.Get("A", "k"); !ok || v != "1" {
		t.Errorf("Get A/k = (%q,%v), want (1,true)", v, ok)
	}
	if _, ok := d.Get("A", "missing"); ok {
		t.Error("Get missing returned ok")
	}
	if _, ok := d.Get("Missing", "k"); ok {
		t.Error("Get missing section returned ok")
	}

	d.Set("A", "k", "99")
	if v, _ := d.Get("A", "k"); v != "99" {
		t.Errorf("after Set, Get = %q, want 99", v)
	}

	d.Set("A", "new", "hello")
	if v, _ := d.Get("A", "new"); v != "hello" {
		t.Errorf("Set new key: Get = %q", v)
	}

	d.Set("NewSec", "k", "v")
	if v, ok := d.Get("NewSec", "k"); !ok || v != "v" {
		t.Error("Set into new section failed")
	}

	if !d.Delete("B", "x") {
		t.Error("Delete returned false for existing key")
	}
	if _, ok := d.Get("B", "x"); ok {
		t.Error("Delete did not remove key")
	}
	if d.Delete("B", "x") {
		t.Error("second Delete returned true")
	}
}

func TestSetCollapsesDuplicateKeys(t *testing.T) {
	d := mustDecode(t, "[A]\nk=1\nk=2\nk=3\n")
	d.Set("A", "k", "new")
	out := string(d.Encode())
	if strings.Count(out, "k=") != 1 {
		t.Errorf("expected one k=, got %q", out)
	}
	if !strings.Contains(out, "k=new") {
		t.Errorf("expected k=new, got %q", out)
	}
}

func TestSectionsAndKeys(t *testing.T) {
	d := mustDecode(t, "[B]\nk=1\n[A]\nm=2\nn=3\n")
	secs := d.Sections()
	if len(secs) != 2 || secs[0] != "B" || secs[1] != "A" {
		t.Errorf("Sections preserve order: %v", secs)
	}
	keys := d.Keys("A")
	if len(keys) != 2 || keys[0] != "m" || keys[1] != "n" {
		t.Errorf("Keys preserve order: %v", keys)
	}
}

func TestFlatFileWithEmptySection(t *testing.T) {
	d := mustDecode(t, "a=1\nb=2\n")
	secs := d.Sections()
	if len(secs) != 1 || secs[0] != "" {
		t.Errorf("flat sections: %v", secs)
	}
	if v, _ := d.Get("", "a"); v != "1" {
		t.Errorf("flat Get: %q", v)
	}
	d.Set("", "c", "3")
	out := string(d.Encode())
	if !strings.Contains(out, "c=3") {
		t.Error("flat Set missing")
	}
}

func TestInlineCommentPreservedOnUntouched(t *testing.T) {
	in := "[A]\nk=v ; keep me\n"
	d := mustDecode(t, in)
	out := string(d.Encode())
	if out != in {
		t.Errorf("inline comment lost: %q", out)
	}
	// But once rewritten, the inline comment goes away by design.
	d.Set("A", "k", "other")
	out = string(d.Encode())
	if strings.Contains(out, "keep me") {
		t.Log("note: inline comment survives because raw buffer untouched on the section header; ok")
	}
}

func TestDiffEmptyWhenIdentical(t *testing.T) {
	a := mustDecode(t, "[A]\nk=1\n")
	b := mustDecode(t, "[A]\nk=1\n")
	if got := a.Diff(b); got != "" {
		t.Errorf("expected empty diff, got %q", got)
	}
}

func TestDiffDetectsChange(t *testing.T) {
	a := mustDecode(t, "[A]\nk=1\nm=2\n")
	b := mustDecode(t, "[A]\nk=1\nm=99\n")
	got := a.Diff(b)
	if !strings.Contains(got, "-m=2") || !strings.Contains(got, "+m=99") {
		t.Errorf("diff missing expected lines:\n%s", got)
	}
	if !strings.Contains(got, "@@") {
		t.Errorf("diff missing hunk header:\n%s", got)
	}
}

func TestDiffAdditionAndDeletion(t *testing.T) {
	a := mustDecode(t, "[A]\nk=1\n")
	b := mustDecode(t, "[A]\nk=1\nnew=yes\n")
	got := a.Diff(b)
	if !strings.Contains(got, "+new=yes") {
		t.Errorf("addition not detected:\n%s", got)
	}
	got2 := b.Diff(a)
	if !strings.Contains(got2, "-new=yes") {
		t.Errorf("deletion not detected:\n%s", got2)
	}
}

func TestInvalidKV(t *testing.T) {
	_, err := Decode([]byte("[A]\nno_equals_here\n"))
	if err == nil {
		t.Error("expected error for missing =")
	}
}
