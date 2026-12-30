// Package config resolves runtime paths, environment variables and CLI flags.
package config

import (
	"flag"
	"os"
	"path/filepath"
)

type Config struct {
	Addr      string
	DataDir   string
	StaticDir string
}

func Load(args []string) (Config, error) {
	root := projectRoot()
	var cfg Config
	flags := flag.NewFlagSet("smart-fridge", flag.ContinueOnError)
	flags.StringVar(&cfg.Addr, "addr", env("ADDR", "127.0.0.1:8080"), "HTTP listen address")
	flags.StringVar(&cfg.DataDir, "data-dir", env("DATA_DIR", filepath.Join(root, "data")), "directory containing products, catalog and recipes JSON")
	flags.StringVar(&cfg.StaticDir, "static-dir", env("STATIC_DIR", filepath.Join(root, "frontend", "dist")), "built React files")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func projectRoot() string {
	if root := os.Getenv("PROJECT_ROOT"); root != "" {
		return root
	}
	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	for _, candidate := range []string{cwd, filepath.Dir(cwd), filepath.Dir(filepath.Dir(executable))} {
		if _, err := os.Stat(filepath.Join(candidate, "data", "catalog.json")); err == nil {
			return candidate
		}
	}
	return cwd
}
