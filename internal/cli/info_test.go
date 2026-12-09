package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sukumaar/yapp/internal/catalog"
	"github.com/sukumaar/yapp/internal/state"
)

func TestWriteAppInfo(t *testing.T) {
	app := catalog.App{
		Name:        "Node.js",
		Version:     "24.21.0",
		InstallPath: "apps/node/24.21.0",
		ReleaseURL:  "https://nodejs.org/release",
		Executables: []string{"bin/node"},
		InstallMode: &catalog.InstallMode{Symlink: true, Binaries: []catalog.Binary{{Path: "bin/node"}, {Path: "bin/npm"}}},
		Artifacts:   []catalog.Artifact{{OS: "linux", Arch: "amd64", Format: "tar.gz", URL: "https://example.test/node.tar.gz", SHA256: "abc123"}},
	}
	var output bytes.Buffer
	err := writeAppInfo(&output, "node@24", app, state.Install{Version: app.Version, Path: app.InstallPath}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"==> node@24: Node.js 24.21.0",
		"Installed:    yes (24.21.0) — ~/.yapp/apps/node/24.21.0",
		"Commands:     node, npm",
		"linux/amd64 (tar.gz)",
		"SHA-256: abc123",
	} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("info output missing %q:\n%s", expected, output.String())
		}
	}
}

func TestWriteAppInfoCommandExposure(t *testing.T) {
	for _, test := range []struct {
		name     string
		mode     *catalog.InstallMode
		commands string
		wantPath bool
	}{
		{"legacy", nil, "tool", true},
		{"links", &catalog.InstallMode{Symlink: true, Binaries: []catalog.Binary{{Path: "bin/tool", Name: "renamed"}}}, "renamed", false},
		{"disabled", &catalog.InstallMode{Symlink: false, Binaries: []catalog.Binary{{Path: "bin/tool"}}}, "none", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := catalog.App{Executables: []string{"bin/tool"}, InstallMode: test.mode, Environment: catalog.EnvironmentConfig{Paths: []string{"bin"}}}
			var output bytes.Buffer
			if err := writeAppInfo(&output, "tool", app, state.Install{}, false); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "Commands:     "+test.commands+"\n") || strings.Contains(output.String(), "PATH entries:") != test.wantPath {
				t.Fatalf("incorrect command exposure: %s", output.String())
			}
		})
	}
}
