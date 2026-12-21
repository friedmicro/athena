package main

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

const schema = `
CREATE TABLE IF NOT EXISTS sessions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    program VARCHAR(255) NOT NULL,
    category VARCHAR(75) NOT NULL DEFAULT 'game',
    start_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    end_time DATETIME DEFAULT NULL,
    INDEX idx_program (program),
    INDEX idx_start_time (start_time),
    INDEX idx_end_time (end_time)
)`

const (
	dbDialTimeout  = 5 * time.Second
	dbReadTimeout  = 10 * time.Second
	dbWriteTimeout = 10 * time.Second
)

func baseMySQLConfig(cfg Config) mysql.Config {
	return mysql.Config{
		User:                 cfg.DBUser,
		Passwd:               cfg.DBPassword,
		Net:                  "tcp",
		Addr:                 cfg.DBHost,
		AllowNativePasswords: true,
		Timeout:              dbDialTimeout,
		ReadTimeout:          dbReadTimeout,
		WriteTimeout:         dbWriteTimeout,
	}
}

func mysqlDSN(cfg Config) string {
	c := baseMySQLConfig(cfg)
	c.DBName = cfg.DBName
	c.ParseTime = true
	c.Loc = LA
	return c.FormatDSN()
}

func openServer(cfg Config) (*sql.DB, error) {
	c := baseMySQLConfig(cfg)
	return sql.Open("mysql", c.FormatDSN())
}

func initDB(cfg Config) error {
	if cfg.DBName == "" {
		return fmt.Errorf("DB_NAME must be set")
	}
	db, err := openServer(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	if _, err := db.Exec("CREATE DATABASE IF NOT EXISTS " + quoteIdent(cfg.DBName)); err != nil {
		return err
	}
	if _, err := db.Exec("USE " + quoteIdent(cfg.DBName)); err != nil {
		return err
	}
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	return nil
}

func quoteIdent(name string) string {
	return "`" + name + "`"
}

func getDB(cfg Config) (*sql.DB, error) {
	return sql.Open("mysql", mysqlDSN(cfg))
}

func openSession(db *sql.DB) (*SessionRow, error) {
	row := db.QueryRow(
		"SELECT id, program, category, start_time, end_time FROM sessions WHERE end_time IS NULL ORDER BY start_time DESC LIMIT 1",
	)
	s := &SessionRow{}
	err := row.Scan(&s.ID, &s.Program, &s.Category, &s.StartTime, &s.EndTime)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func stopOpenSession(db *sql.DB, id int64) error {
	_, err := db.Exec("UPDATE sessions SET end_time = NOW() WHERE id = ? AND end_time IS NULL", id)
	return err
}

func replaceOpenSession(db *sql.DB, program, category string) (int64, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("UPDATE sessions SET end_time = NOW() WHERE end_time IS NULL"); err != nil {
		return 0, err
	}
	res, err := tx.Exec(
		"INSERT INTO sessions (program, category, start_time) VALUES (?, ?, NOW())",
		program, category,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func overlapSeconds(start, end, since, now time.Time) int64 {
	if start.Before(since) {
		start = since
	}
	if end.After(now) {
		end = now
	}
	if !end.After(start) {
		return 0
	}
	return int64(end.Sub(start) / time.Second)
}

func categorySeconds(db *sql.DB, category string, since, now time.Time, open *SessionRow) (int64, error) {
	var total sql.NullFloat64
	err := db.QueryRow(`
		SELECT COALESCE(SUM(GREATEST(0, TIMESTAMPDIFF(SECOND, GREATEST(start_time, ?), LEAST(end_time, ?)))), 0)
		FROM sessions
		WHERE category = ?
		  AND end_time IS NOT NULL
		  AND end_time > ?
		  AND start_time < ?`, since, now, category, since, now).Scan(&total)
	if err != nil {
		return 0, err
	}
	t := int64(total.Float64)
	if open != nil && open.Category == category {
		t += overlapSeconds(open.StartTime, now, since, now)
	}
	return t, nil
}
