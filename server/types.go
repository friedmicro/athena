package main

import (
	"database/sql"
	"time"
)

type SessionRow struct {
	ID        int64
	Program   string
	Category  string
	StartTime time.Time
	EndTime   sql.NullTime
}

type CategoriesConfig struct {
	Default string            `yaml:"default"`
	Apps    map[string]string `yaml:"apps"`
	Limits  map[string]Limits `yaml:"limits"`
}

type Limits struct {
	DailySeconds  int64 `yaml:"daily_seconds"`
	WeeklySeconds int64 `yaml:"weekly_seconds"`
}

type Config struct {
	DBHost         string
	DBUser         string
	DBPassword     string
	DBName         string
	Port           string
	Categories     string
	CategoriesPath string
	Timezone       string
}
