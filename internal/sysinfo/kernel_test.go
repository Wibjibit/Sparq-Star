package sysinfo

import (
	"strings"
	"testing"
)

func TestReadKernel_HappyPath(t *testing.T) {
	s, err := readKernelAt(hostAFixture)
	if err != nil {
		t.Fatalf("readKernelAt: %v", err)
	}
	if !strings.HasPrefix(s, "Linux version 6.1.0-rpi7-rpi-v8") {
		t.Errorf("unexpected prefix: %q", s)
	}
	if strings.ContainsAny(s, "\r\n") {
		t.Errorf("EOL leaked into kernel string: %q", s)
	}
}

func TestReadKernel_MissingFile(t *testing.T) {
	if _, err := readKernelAt("testdata/does-not-exist"); err == nil {
		t.Fatal("expected error")
	}
}
