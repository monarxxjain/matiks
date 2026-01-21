package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/gorilla/mux"
    "matiks-leaderboard-backend/internal/service"
)

func main() {
    ctx := context.Background()

    dbURL := os.Getenv("DATABASE_URL")
    redisAddr := os.Getenv("REDIS_ADDR")
    if dbURL == "" {
        dbURL = "postgres://postgres:postgres@postgres:5432/leaderboard?sslmode=disable"
    }
    if redisAddr == "" {
        redisAddr = "redis:6379"
    }

    kafkaBrokers := os.Getenv("KAFKA_BROKERS")
    svc, err := service.NewService(ctx, dbURL, redisAddr, kafkaBrokers)
    if err != nil {
        log.Fatalf("failed to initialize service: %v", err)
    }

    r := mux.NewRouter()

    // ✅ ADD THIS BLOCK HERE
    r.Use(func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
            w.Header().Set("Access-Control-Allow-Origin", "*")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
            if req.Method == "OPTIONS" {
                w.WriteHeader(http.StatusNoContent)
                return
            }
            next.ServeHTTP(w, req)
        })
    })

    // Routes
    r.HandleFunc("/api/leaderboard", svc.HandleLeaderboard).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/search", svc.HandleSearch).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/user/{id}/rating", svc.HandleUpdateRating).Methods("POST", "OPTIONS")

    srv := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        WriteTimeout: 15 * time.Second,
        ReadTimeout:  15 * time.Second,
    }

    fmt.Println("✅ Server running on :8080")
    log.Fatal(srv.ListenAndServe())
}



func getenv(k, fallback string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return fallback
}
