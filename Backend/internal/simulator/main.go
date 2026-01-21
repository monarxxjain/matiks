package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "math/rand"
    "os"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/segmentio/kafka-go"
)

type ScoreUpdate struct {
    UserID string `json:"user_id"`
    Rating int64  `json:"rating"`
    Ts     int64  `json:"ts"`
}

func main() {
    ctx := context.Background()
    redisAddr := getenv("REDIS_ADDR", "redis:6379")
    kafkaBrokers := getenv("KAFKA_BROKERS", "kafka:9092")

    rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("redis ping: %v", err)
    }

    writer := kafka.NewWriter(kafka.WriterConfig{
        Brokers: []string{kafkaBrokers},
        Topic:   "score_updates",
    })

    rand.Seed(time.Now().UnixNano())

    fmt.Println("Simulator started, generating updates...")

    // Fetch top 15 players once
    topUsers, err := rdb.ZRevRange(ctx, "leaderboard:zset", 0, 9).Result()
    if err != nil {
        log.Fatalf("failed to get top users: %v", err)
    }

    lastRefreshed := time.Now()

    for {
        // Refresh top 10 every 5 seconds
        if time.Since(lastRefreshed) > 5*time.Second {
            newTop, err := rdb.ZRevRange(ctx, "leaderboard:zset", 0, 9).Result()
            if err == nil && len(newTop) > 0 {
                topUsers = newTop
            }
            lastRefreshed = time.Now()
        }

        // Choose user
        var userID string
        if rand.Float64() < 0.8 && len(topUsers) > 0 {
            // 80% chance: pick from *current* top 10
            userID = topUsers[rand.Intn(len(topUsers))]
        } else {
            // 20% chance: random user
            userID = fmt.Sprintf("user_%d", rand.Intn(10000)+1)
        }

        // Generate new rating (±200 variation)
        delta := rand.Intn(401) - 200
        newRating := int64(1000 + rand.Intn(4000) + delta)
        if newRating < 100 {
            newRating = 100
        } else if newRating > 5000 {
            newRating = 5000
        }

        msg := ScoreUpdate{
            UserID: userID,
            Rating: newRating,
            Ts:     time.Now().Unix(),
        }

        data, _ := json.Marshal(msg)
        _ = writer.WriteMessages(ctx, kafka.Message{
            Key:   []byte(userID),
            Value: data,
        })

        log.Printf("Generated update for %s — new rating: %d", userID, newRating)
        time.Sleep(time.Duration(300+rand.Intn(400)) * time.Millisecond)
    }
}

func getenv(k, fallback string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return fallback
}
