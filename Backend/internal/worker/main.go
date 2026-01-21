package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/redis/go-redis/v9"
    "github.com/segmentio/kafka-go"
)

type ScoreUpdate struct {
    UserID string `json:"user_id"`
    Rating int64  `json:"rating"`
    Ts     int64  `json:"ts"`
}

type RankDelta struct {
    UserID  string `json:"user_id"`
    OldRank int64  `json:"old_rank"`
    NewRank int64  `json:"new_rank"`
    Rating  int64  `json:"rating"`
    Ts      int64  `json:"ts"`
}

func main() {
    kafkaBrokers := getenv("KAFKA_BROKERS", "kafka:9092")
    redisAddr := getenv("REDIS_ADDR", "redis:6379")
    dbURL := getenv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/leaderboard")

    ctx := context.Background()

    // Redis client
    rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("redis ping: %v", err)
    }

    // Postgres
    dbpool, err := pgxpool.New(ctx, dbURL)
    if err != nil {
        log.Fatalf("pgx: %v", err)
    }
    defer dbpool.Close()

    // Kafka reader for score_updates
    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers: []string{kafkaBrokers},
        Topic:   "score_updates",
        GroupID: "leaderboard-workers",
    })

    // Kafka writer for rank_deltas
    writer := kafka.NewWriter(kafka.WriterConfig{
        Brokers: []string{kafkaBrokers},
        Topic:   "rank_deltas",
    })

    fmt.Println("Worker started, waiting for messages...")
    for {
        m, err := reader.ReadMessage(ctx)
        if err != nil {
            log.Println("read error:", err)
            time.Sleep(1 * time.Second)
            continue
        }
        var su ScoreUpdate
        if err := json.Unmarshal(m.Value, &su); err != nil {
            log.Println("unmarshal error:", err)
            continue
        }
    
        // Fetch old rank and old rating (from Redis)
        oldRank, err := rdb.ZRevRank(ctx, "leaderboard:zset", su.UserID).Result()
        if err == redis.Nil {
            oldRank = -1
        } else if err != nil {
            log.Println("zrevrank error:", err)
            oldRank = -1
        }
    
        oldScore, err := rdb.ZScore(ctx, "leaderboard:zset", su.UserID).Result()
        if err == redis.Nil {
            oldScore = 0
        }
    
        // Update Redis score
        if err := rdb.ZAdd(ctx, "leaderboard:zset", redis.Z{Score: float64(su.Rating), Member: su.UserID}).Err(); err != nil {
            log.Println("zadd error:", err)
            continue
        }
    
        // Persist to Postgres
        _, err = dbpool.Exec(ctx, "UPDATE users SET rating=$1 WHERE id=$2", int32(su.Rating), su.UserID)
        if err != nil {
            _, _ = dbpool.Exec(ctx, "INSERT INTO users (id, username, rating) VALUES ($1,$2,$3) ON CONFLICT (id) DO UPDATE SET rating = $3", su.UserID, su.UserID, int32(su.Rating))
        }
    
        // Get new rank
        newRank, err := rdb.ZRevRank(ctx, "leaderboard:zset", su.UserID).Result()
        if err != nil {
            log.Println("zrevrank after zadd error:", err)
            continue
        }
    
        delta := RankDelta{
            UserID:  su.UserID,
            OldRank: oldRank + 1,
            NewRank: newRank + 1,
            Rating:  su.Rating,
            Ts:      time.Now().Unix(),
        }
    
        b, _ := json.Marshal(delta)
        _ = writer.WriteMessages(ctx, kafka.Message{Key: []byte(su.UserID), Value: b})
    
        // 🎯 Improved detailed log
        log.Printf(
            "Processed update for %-10s | OldRank: %-5d (Rating: %-4.0f) → NewRank: %-5d (Rating: %-4d)",
            su.UserID, delta.OldRank, oldScore, delta.NewRank, su.Rating,
        )
    }
    
}

func getenv(k, fallback string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return fallback
}
