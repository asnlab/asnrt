package asnrt

import (
	"debug/buildinfo"
	"errors"
	"os"
	"path/filepath"
	"plugin"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/asnlab/asnrt/v2/spi"
)

// PluginEnv is the environment variable that names the plugin asnrt.so,
// when it is not beside the executable.
const PluginEnv = "ASNRT_PLUGIN"

// PluginName is the file name of the plugin.
const PluginName = "asnrt.so"

var pluginMu sync.Mutex

// LoadPlugin loads the runtime library's implementation from the plugin at
// path. A program calls it when the plugin is neither named by ASNRT_PLUGIN
// nor beside the executable; without a call, the first use of a project looks
// for it there. A program built with the implementation's static package does
// not load the plugin.
//
// The plugin loads only into a program built by the Go release it was built
// with, with -trimpath (GOFLAGS=-trimpath) and with cgo; the error says what
// differs.
func LoadPlugin(path string) error {
	pluginMu.Lock()
	defer pluginMu.Unlock()
	if spi.Registered() != nil {
		return nil
	}
	return loadPlugin(path)
}

func loadPlugin(path string) error {
	if _, err := os.Stat(path); err != nil {
		return errors.New("asnrt: " + err.Error())
	}
	if err := checkBuild(path); err != nil {
		return err
	}
	if _, err := plugin.Open(path); err != nil {
		return errors.New("asnrt: cannot load " + path + ": " + err.Error())
	}
	if spi.Registered() == nil {
		return errors.New("asnrt: " + path + " is not the plugin of the runtime library")
	}
	return checkImplementation()
}

// checkBuild compares how the plugin and this program were built, before
// plugin.Open, whose own message names a package rather than the cause.
func checkBuild(path string) error {
	plug, err := buildinfo.ReadFile(path)
	if err != nil {
		return errors.New("asnrt: " + path + " is not a Go plugin: " + err.Error())
	}
	prog, _ := debug.ReadBuildInfo()
	return compareBuilds(filepath.Base(path), plug, prog, runtime.Version())
}

// compareBuilds says what keeps the plugin name, built as plug says, from
// loading into this program, built by release as prog says (nil when the
// program has no build information): another Go release, no cgo, or
// -trimpath on one side only.
func compareBuilds(name string, plug, prog *debug.BuildInfo, release string) error {
	if plug.GoVersion != release {
		return errors.New("asnrt: " + name + " is for " + plug.GoVersion + ", this program was built with " +
			release + "; build it with " + plug.GoVersion + " (GOTOOLCHAIN=" + plug.GoVersion + ")")
	}
	if prog == nil {
		return nil
	}
	if setting(prog, "CGO_ENABLED") == "0" {
		return errors.New("asnrt: this program is built without cgo (CGO_ENABLED=0), and Go loads " + name +
			" only into a program built with cgo; build it with CGO_ENABLED=1 and a C compiler")
	}
	if trimpath(plug) && !trimpath(prog) {
		return errors.New("asnrt: " + name + " is built with -trimpath, this program without; build it with GOFLAGS=-trimpath")
	}
	if !trimpath(plug) && trimpath(prog) {
		return errors.New("asnrt: " + name + " is built without -trimpath, this program with it")
	}
	return nil
}

func trimpath(info *debug.BuildInfo) bool {
	return setting(info, "-trimpath") == "true"
}

// setting is the value of the build setting key, "" when there is none.
func setting(info *debug.BuildInfo, key string) string {
	for _, s := range info.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}

func checkImplementation() error {
	if v := spi.Registered().Version(); v != Version {
		return errors.New("asnrt: the runtime library's implementation is of version " + v +
			", this program uses github.com/asnlab/asnrt/v2 " + Version)
	}
	return nil
}

// implementation is the registered implementation, after loading the plugin
// from where it is looked for when none is registered.
func implementation() (spi.Implementation, error) {
	if impl := spi.Registered(); impl != nil {
		return impl, checkImplementation()
	}
	pluginMu.Lock()
	defer pluginMu.Unlock()
	if impl := spi.Registered(); impl != nil {
		return impl, checkImplementation()
	}
	var tried []string
	if env := os.Getenv(PluginEnv); env != "" {
		if err := loadPlugin(env); err != nil {
			return nil, err
		}
		return spi.Registered(), nil
	}
	tried = append(tried, PluginEnv+" (not set)")
	if exe, err := os.Executable(); err == nil {
		path := filepath.Join(filepath.Dir(exe), PluginName)
		if _, err := os.Stat(path); err == nil {
			if err := loadPlugin(path); err != nil {
				return nil, err
			}
			return spi.Registered(), nil
		}
		tried = append(tried, path)
	}
	return nil, errors.New("asnrt: the runtime library's implementation is not loaded: no " + PluginName +
		" found (tried " + strings.Join(tried, ", ") + "); call asnrt.LoadPlugin, set " + PluginEnv +
		", or import the implementation's static package")
}
