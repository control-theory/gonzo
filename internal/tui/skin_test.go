package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/control-theory/gonzo/skins"
)

func TestLoadSkinByNameUsesBuiltinSkins(t *testing.T) {
	configDir := t.TempDir()

	for _, name := range []string{"dracula", "nord.yaml", "github-light"} {
		skin, err := LoadSkinByName(name, configDir)
		if err != nil {
			t.Fatalf("LoadSkinByName(%q) with empty config dir: %v", name, err)
		}
		if skin.Colors.Primary == DefaultSkin().Colors.Primary {
			t.Errorf("LoadSkinByName(%q) returned default colors", name)
		}
	}
}

func TestLoadSkinByNamePrefersUserSkin(t *testing.T) {
	configDir := t.TempDir()
	skinsDir := filepath.Join(configDir, "skins")
	if err := os.MkdirAll(skinsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	custom := "name: dracula\ncolors:\n  primary: \"#123456\"\n"
	if err := os.WriteFile(filepath.Join(skinsDir, "dracula.yaml"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	skin, err := LoadSkinByName("dracula", configDir)
	if err != nil {
		t.Fatal(err)
	}
	if skin.Colors.Primary != "#123456" {
		t.Errorf("expected user skin to override built-in, got primary %q", skin.Colors.Primary)
	}
}

func TestLoadSkinByNameUnknownSkin(t *testing.T) {
	if _, err := LoadSkinByName("does-not-exist", t.TempDir()); err == nil {
		t.Error("expected error for unknown skin")
	}
}

// Every embedded skin must load by its file name, so the docs can call them built-in.
func TestLoadSkinByNameLoadsEveryBuiltinSkin(t *testing.T) {
	entries, err := skins.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no embedded skins found")
	}
	configDir := t.TempDir()
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".yaml")
		if _, err := LoadSkinByName(name, configDir); err != nil {
			t.Errorf("LoadSkinByName(%q): %v", name, err)
		}
	}
}
