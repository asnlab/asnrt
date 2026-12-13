package asnrt

import (
	"regexp"
	"testing"
)

func TestVersionIsMajorTwo(t *testing.T) {
	// the module is github.com/asnlab/asnrt/v2: its versions are v2.x.y
	if !regexp.MustCompile(`^2\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("Version = %q, want 2.x.y", Version)
	}
}
