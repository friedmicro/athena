package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

const (
	httpReadHeaderTimeout = 5 * time.Second
	httpReadTimeout       = 15 * time.Second
	httpWriteTimeout      = 30 * time.Second
	httpIdleTimeout       = 60 * time.Second
)

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
		IdleTimeout:       httpIdleTimeout,
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() Config {
	return Config{
		DBHost:         env("DB_HOST", "localhost"),
		DBUser:         env("DB_USER", "root"),
		DBPassword:     env("DB_PASSWORD", ""),
		DBName:         env("DB_NAME", ""),
		Port:           env("PORT", "5007"),
		Categories:     env("CATEGORIES_YAML", ""),
		CategoriesPath: env("CATEGORIES_PATH", ""),
		Timezone:       env("TIMEZONE", "America/Los_Angeles"),
	}
}

func main() {
	cfg := loadConfig()

	if err := initDB(cfg); err != nil {
		log.Fatalf("init db: %v", err)
	}
	cats, err := loadCategories(cfg)
	if err != nil {
		log.Fatalf("load categories: %v", err)
	}
	log.Printf("categories default=%q apps=%d limits=%d", cats.Default, len(cats.Apps), len(cats.Limits))

	mux := http.NewServeMux()
	mux.HandleFunc("/api/start", handleStart(cfg, cats))
	mux.HandleFunc("/api/stop", handleStop(cfg))
	mux.HandleFunc("/api/activity", handleActivity(cfg, cats))
	mux.HandleFunc("/api/allowed", handleAllowed(cfg, cats))
	mux.HandleFunc("/healthz", handleHealth)

	addr := "0.0.0.0:" + cfg.Port
	log.Printf("Athena Activity API listening on %s", addr)
	srv := newHTTPServer(addr, corsMiddleware(mux))
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
