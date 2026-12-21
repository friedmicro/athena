package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func calculate_category(r *http.Request, cats CategoriesConfig) (string, string, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", "", err
	}
	program := ""
	if len(bytes.TrimSpace(body)) > 0 {
		var data struct {
			Program string `json:"program"`
		}
		if err := json.Unmarshal(body, &data); err != nil {
			return "", "", err
		}
		program = data.Program
	}
	return program, cats.category(program), nil
}

func handleStart(cfg Config, cats CategoriesConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			methodNotAllowed(w, "POST")
			return
		}

		program, category, err := calculate_category(r, cats)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"status": "error", "message": "invalid json"})
			return
		}

		db, err := getDB(cfg)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		defer db.Close()

		id, err := replaceOpenSession(db, program, category)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "message": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":     "ok",
			"session_id": id,
			"program":    program,
			"category":   category,
		})
	}
}

func handleStop(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			methodNotAllowed(w, "POST")
			return
		}
		db, err := getDB(cfg)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		defer db.Close()

		sess, err := openSession(db)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "message": err.Error()})
			return
		}
		if sess == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"status": "error", "message": "No running session"})
			return
		}
		if err := stopOpenSession(db, sess.ID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "message": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":     "ok",
			"session_id": sess.ID,
			"program":    sess.Program,
			"category":   sess.Category,
		})
	}
}

func calculate_limit_and_allowance(cats CategoriesConfig, category string, period string, seconds int64) (int64, bool) {
	limits := cats.limits(category)
	var limit int64
	if period == "weekly" {
		limit = limits.WeeklySeconds
	} else {
		limit = limits.DailySeconds
	}
	allowed := limit == 0 || seconds < limit
	return limit, allowed
}

func calculate_remaining(limit int64, seconds int64) int64 {
	remaining := int64(0)
	if limit > 0 {
		remaining = limit - seconds
		if remaining < 0 {
			remaining = 0
		}
	}
	return remaining
}

func handleActivity(cfg Config, cats CategoriesConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, "GET")
			return
		}
		q := r.URL.Query()
		category := q.Get("category")
		if category == "" {
			category = cats.Default
		}
		period := q.Get("period")

		var seconds int64
		switch period {
		case "weekly":
			_, weekSeconds, err := calculate_seconds(cfg, category)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			seconds = weekSeconds
		default:
			period = "daily"
			todaySeconds, _, err := calculate_seconds(cfg, category)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			seconds = todaySeconds
		}

		limit, allowed := calculate_limit_and_allowance(cats, category, period, seconds)
		remaining := calculate_remaining(limit, seconds)

		writeJSON(w, http.StatusOK, map[string]any{
			"category":          category,
			"period":            period,
			"seconds":           seconds,
			"limit_seconds":     limit,
			"remaining_seconds": remaining,
			"allowed":           allowed,
		})
	}
}

var LA = mustLoadLocation(env("TIMEZONE", "America/Los_Angeles"))

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func laNow() time.Time {
	return time.Now().In(LA)
}

func daysSinceMonday(t time.Time) int {
	return (int(t.Weekday()) + 6) % 7
}

func getMonday(now time.Time) time.Time {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, LA)
	return start.AddDate(0, 0, -daysSinceMonday(start))
}

func get_dates() (time.Time, time.Time, time.Time) {
	now := laNow()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, LA)
	monday := getMonday(now)
	return now, today, monday
}

func calculate_seconds(cfg Config, category string) (int64, int64, error) {
	now, today, monday := get_dates()

	db, err := getDB(cfg)
	if err != nil {
		return 0, 0, err
	}
	defer db.Close()

	open, err := openSession(db)
	if err != nil {
		return 0, 0, err
	}
	todaySeconds, err := categorySeconds(db, category, today, now, open)
	if err != nil {
		return 0, 0, err
	}
	weekSeconds, err := categorySeconds(db, category, monday, now, open)
	if err != nil {
		return 0, 0, err
	}

	return todaySeconds, weekSeconds, nil
}

func calculate_limits_and_allowance(cats CategoriesConfig, category string, todaySeconds int64, weekSeconds int64) (Limits, bool) {
	limits := cats.limits(category)
	allowed := true
	if limits.DailySeconds > 0 && todaySeconds >= limits.DailySeconds {
		allowed = false
	}
	if limits.WeeklySeconds > 0 && weekSeconds >= limits.WeeklySeconds {
		allowed = false
	}
	return limits, allowed
}

func handleAllowed(cfg Config, cats CategoriesConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, "GET")
			return
		}
		program := r.URL.Query().Get("program")
		category := cats.category(program)

		todaySeconds, weekSeconds, err := calculate_seconds(cfg, category)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		limits, allowed := calculate_limits_and_allowance(cats, category, todaySeconds, weekSeconds)

		writeJSON(w, http.StatusOK, map[string]any{
			"allowed":       allowed,
			"program":       program,
			"category":      category,
			"today_seconds": todaySeconds,
			"daily_limit":   limits.DailySeconds,
			"week_seconds":  weekSeconds,
			"weekly_limit":  limits.WeeklySeconds,
		})
	}
}
