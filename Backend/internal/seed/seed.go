package main

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "math/rand"
    "os"
    "time"

    _ "github.com/lib/pq"
    "github.com/redis/go-redis/v9"
)

func main() {
    ctx := context.Background()

    dbURL := getenv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/leaderboard?sslmode=disable")
    redisAddr := getenv("REDIS_ADDR", "redis:6379")

    db, err := sql.Open("postgres", dbURL)
    if err != nil {
        log.Fatalf("failed to connect to postgres: %v", err)
    }
    defer db.Close()

    // ✅ Ensure users table exists before anything else
    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id TEXT PRIMARY KEY,
            username TEXT NOT NULL,
            rating INT NOT NULL
        );
    `)
    if err != nil {
        log.Fatalf("failed to create users table: %v", err)
    }

    // Redis client
    rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("failed to connect to redis: %v", err)
    }

    rand.Seed(time.Now().UnixNano())

    fmt.Println("🧹 Clearing old data...")

    // Clear Postgres and Redis
    _, _ = db.Exec("TRUNCATE TABLE users;")
    rdb.FlushAll(ctx)

    fmt.Println("🌱 Seeding new users...")

    tx, err := db.Begin()
    if err != nil {
        log.Fatalf("failed to start transaction: %v", err)
    }

    userCount := 10000
    for i := 1; i <= userCount; i++ {
        username := fmt.Sprintf("user_%d", i)
        rating := rand.Intn(3700) + 500 // between 500–4200
        _, err := tx.Exec("INSERT INTO users (id, username, rating) VALUES ($1, $2, $3)", username, username, rating)
        if err != nil {
            log.Fatalf("insert failed for %s: %v", username, err)
        }

        rdb.ZAdd(ctx, "leaderboard:zset", redis.Z{
            Score:  float64(rating),
            Member: username,
        })

        if i%1000 == 0 {
            fmt.Printf("Inserted %d users...\n", i)
        }
    }

    if err := tx.Commit(); err != nil {
        log.Fatalf("commit failed: %v", err)
    }

    fmt.Println("✅ Done seeding 10,000 users (ratings 500–4200).")
}

func getenv(k, fallback string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return fallback
}
