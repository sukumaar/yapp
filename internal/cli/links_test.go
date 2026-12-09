package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sukumaar/yapp/internal/catalog"
	"github.com/sukumaar/yapp/internal/shellenv"
	"github.com/sukumaar/yapp/internal/state"
)

func TestExistingInstallLinksAndUninstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	data, err := os.ReadFile("../catalog/testdata/catalog.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	app := c.Apps["jdk@25"]
	yapp := filepath.Join(home, ".yapp")
	for _, binary := range app.LinkedBinaries() {
		path := filepath.Join(yapp, app.InstallPath, binary.Path)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(yapp, "catalog.yaml"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	a := app.Artifacts[0]
	record := state.Install{Name: app.Name, Version: app.Version, Path: app.InstallPath, ArtifactURL: a.URL, SHA256: a.SHA256, OS: a.OS, Arch: a.Arch}
	if err := state.Record(yapp, "jdk@25", record); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	for i := 0; i < 2; i++ {
		if err := Execute(context.Background(), []string{"install", "jdk@25"}, &output); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(output.String(), `. "$HOME/.yapp/yapp-env.sh"`) || strings.Contains(output.String(), "reload ~/.bashrc") {
		t.Fatalf("missing portable environment activation command: %s", output.String())
	}
	for _, name := range []string{"java", "javac", "javap", "jar", "jshell"} {
		if _, err := os.Readlink(filepath.Join(yapp, "bin", name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(filepath.Join(yapp, "bin/javadoc")); !os.IsNotExist(err) {
		t.Fatal("exposed unlisted command")
	}
	env, err := os.ReadFile(filepath.Join(yapp, "yapp-env.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(env), "${YAPP_HOME}/bin") || strings.Contains(string(env), app.InstallPath+"/bin") || !strings.Contains(string(env), "JAVA_HOME") {
		t.Fatalf("unexpected PATH configuration: %s", env)
	}
	if err := Execute(context.Background(), []string{"uninstall", "jdk@25"}, &output); err != nil {
		t.Fatal(err)
	}
	env, err = os.ReadFile(filepath.Join(yapp, "yapp-env.sh"))
	if err != nil || strings.Contains(string(env), "JAVA_HOME") {
		t.Fatalf("JAVA_HOME remained after uninstall: %s (%v)", env, err)
	}
	if _, err := os.Lstat(filepath.Join(yapp, "bin/java")); !os.IsNotExist(err) {
		t.Fatal("owned link remains")
	}
	loaded, err := state.Load(yapp)
	if err != nil || len(loaded.Apps) != 0 {
		t.Fatalf("state=%v err=%v", loaded, err)
	}
}

func TestSymlinkFalseDoesNotExposeAppPath(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".yapp"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := catalog.Catalog{Apps: map[string]catalog.App{"tool": {InstallMode: &catalog.InstallMode{Symlink: false, Binaries: []catalog.Binary{{Path: "bin/tool"}}}, Environment: catalog.EnvironmentConfig{Paths: []string{"bin"}}}}}
	s := state.State{Apps: map[string]state.Install{"tool": {Path: "apps/tool/1"}}}
	variables, paths, err := shellSettings(c, s)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := shellenv.Render(&output, variables, paths); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "apps/tool") {
		t.Fatal("exposed isolated app through PATH")
	}
}
