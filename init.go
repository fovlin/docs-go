package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"acovia.net/docs-go/internal/record"
)

//go:embed web scaffold
var assetsFS embed.FS

const version = "1.1.0"

func runInit(root string, force bool, configName string) error {
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		return fmt.Errorf("not a directory: %s", root)
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create project: %w", err)
	}

	if configName == "" {
		configName = defaultConfigFile
	}

	configTarget := configName
	if !filepath.IsAbs(configTarget) {
		configTarget = filepath.Join(root, configTarget)
	}
	if _, err := os.Stat(configTarget); err == nil && !force {
		return fmt.Errorf("%s already exists; use --force", configTarget)
	}

	var created, kept []string

	err := fs.WalkDir(assetsFS, "scaffold", func(current string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		relative := strings.TrimPrefix(current, "scaffold/")
		target := filepath.Join(root, filepath.FromSlash(relative))

		if info, err := os.Stat(target); err == nil && !force {
			if info.IsDir() {
				return fmt.Errorf("scaffold target %s is a directory", target)
			}
			kept = append(kept, relative)
			return nil
		}

		data, err := assetsFS.ReadFile(current)
		if err != nil {
			return err
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", relative, err)
		}

		created = append(created, relative)
		return nil
	})
	if err != nil {
		return err
	}

	if err := writeDefaultConfig(configTarget); err != nil {
		return err
	}
	configRelative, err := filepath.Rel(root, configTarget)
	if err != nil {
		configRelative = configTarget
	}
	created = append(created, filepath.ToSlash(configRelative))

	if err := os.MkdirAll(filepath.Join(root, defaultPublicDir), 0o755); err != nil {
		return fmt.Errorf("create public: %w", err)
	}
	record.Info(fmt.Sprintf("initialized %s", root))
	for _, name := range created {
		record.Info("  create  ", name)
	}
	for _, name := range kept {
		record.Info("  keep    ", name)
	}

	return nil
}

func writeDefaultConfig(path string) error {
	config := defaults()
	config.ThemeCSS = defaultThemeCSS

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}

	return nil
}
