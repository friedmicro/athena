package main

import (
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

func loadCategories(cfg Config) (CategoriesConfig, error) {
	cats := defaultCategories()

	var raw string
	if b, err := os.ReadFile("./categories.yaml"); err == nil {
		raw = string(b)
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
