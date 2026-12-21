package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func defaultCategories() CategoriesConfig {
	return CategoriesConfig{
		Default: "game",
		Apps:    map[string]string{},
		Limits:  map[string]Limits{},
	}
}

func readCategoriesSource(cfg Config) (string, error) {
	if inline := strings.TrimSpace(cfg.Categories); inline != "" {
		return inline, nil
	}
	if path := cfg.CategoriesPath; path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read categories file %q: %w", path, err)
		}
		return string(b), nil
	}
	b, err := os.ReadFile("./categories.yaml")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("read categories file %q: %w", "./categories.yaml", err)
	}
	return string(b), nil
}

func loadCategories(cfg Config) (CategoriesConfig, error) {
	cats := defaultCategories()

	raw, err := readCategoriesSource(cfg)
	if err != nil {
		return cats, err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return cats, nil
	}
	if err := yaml.Unmarshal([]byte(raw), &cats); err != nil {
		return cats, err
	}
	if cats.Default == "" {
		cats.Default = "game"
	}
	if cats.Apps == nil {
		cats.Apps = map[string]string{}
	}
	if cats.Limits == nil {
		cats.Limits = map[string]Limits{}
	}
	return cats, nil
}

func (c CategoriesConfig) category(program string) string {
	if cat, ok := c.Apps[program]; ok && cat != "" {
		return cat
	}
	return c.Default
}

func (c CategoriesConfig) limits(category string) Limits {
	if l, ok := c.Limits[category]; ok {
		return l
	}
	return Limits{}
}
