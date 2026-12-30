package config

import (
	"path/filepath"
	"testing"
)

func TestFlagsOverrideEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PROJECT_ROOT", root)
	t.Setenv("ADDR", "127.0.0.1:9000")
	t.Setenv("DATA_DIR", "from-env")
	t.Setenv("STATIC_DIR", "")
	cfg, err := Load([]string{"-addr", "127.0.0.1:9010", "-data-dir", "from-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:9010" || cfg.DataDir != "from-flag" || cfg.StaticDir != filepath.Join(root, "frontend", "dist") {
		t.Fatal(cfg)
	}
}
