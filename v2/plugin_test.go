package asnrt

import (
	"runtime/debug"
	"testing"
)

func TestCompareBuilds(t *testing.T) {
	built := func(release string, settings ...string) *debug.BuildInfo {
		info := &debug.BuildInfo{GoVersion: release}
		for i := 0; i < len(settings); i += 2 {
			info.Settings = append(info.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
		}
		return info
	}
	shipped := built("go1.27.5", "-buildmode", "plugin", "-trimpath", "true", "CGO_ENABLED", "1")
	for _, c := range []struct {
		name    string
		prog    *debug.BuildInfo
		release string
		want    string
	}{
		{"as built", built("go1.27.5", "-trimpath", "true", "CGO_ENABLED", "1"), "go1.27.5", ""},
		{"no build information", nil, "go1.27.5", ""},
		{"another release", built("go1.27.3", "-trimpath", "true", "CGO_ENABLED", "1"), "go1.27.3",
			"asnrt: asnrt.so is for go1.27.5, this program was built with go1.27.3; build it with go1.27.5 (GOTOOLCHAIN=go1.27.5)"},
		{"no cgo", built("go1.27.5", "-trimpath", "true", "CGO_ENABLED", "0"), "go1.27.5",
			"asnrt: this program is built without cgo (CGO_ENABLED=0), and Go loads asnrt.so only into a program built with cgo; build it with CGO_ENABLED=1 and a C compiler"},
		{"no -trimpath", built("go1.27.5", "CGO_ENABLED", "1"), "go1.27.5",
			"asnrt: asnrt.so is built with -trimpath, this program without; build it with GOFLAGS=-trimpath"},
	} {
		got := ""
		if err := compareBuilds("asnrt.so", shipped, c.prog, c.release); err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	untrimmed := built("go1.27.5", "-buildmode", "plugin", "CGO_ENABLED", "1")
	err := compareBuilds("asnrt.so", untrimmed, built("go1.27.5", "-trimpath", "true", "CGO_ENABLED", "1"), "go1.27.5")
	if err == nil || err.Error() != "asnrt: asnrt.so is built without -trimpath, this program with it" {
		t.Errorf("untrimmed plugin: %v", err)
	}
}
