package service

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
    "strings"
    "time"
        
    "github.com/segmentio/kafka-go"
    "github.com/gorilla/mux"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/redis/go-redis/v9"
)

type Service struct {
    ctx    context.Context
    db     *pgxpool.Pool
    rdb    *redis.Client
    lbKey  string
    kafkaW *kafka.Writer   // Kafka producer for score_updates
}

func NewService(ctx context.Context, dbURL, redisAddr, kafkaBrokers string) (*Service, error) {
    dbpool, err := pgxpool.New(ctx, dbURL)
    if err != nil {
        return nil, err
    }
    rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
    if err := rdb.Ping(ctx).Err(); err != nil {
        return nil, err
    }

    // Kafka writer
    w := kafka.NewWriter(kafka.WriterConfig{
        Brokers:  []string{kafkaBrokers},
        Topic:    "score_updates",
        Balancer: &kafka.LeastBytes{},
    })

    return &Service{ctx: ctx, db: dbpool, rdb: rdb, lbKey: "leaderboard:zset", kafkaW: w}, nil
}



// HandleLeaderboard responds to GET /api/leaderboard
func (s *Service) HandleLeaderboard(w http.ResponseWriter, r *http.Request) {
    ctx := s.ctx

    // Read pagination params
    offsetStr := r.URL.Query().Get("offset")
    limitStr := r.URL.Query().Get("limit")

    offset, _ := strconv.Atoi(offsetStr)
    if offset < 0 {
        offset = 0
    }

    limit, _ := strconv.Atoi(limitStr)
    if limit <= 0 || limit > 200 {
        limit = 100
    }

    // Fetch slice from Redis (sorted by score descending)
    members, err := s.rdb.ZRevRangeWithScores(ctx, s.lbKey, int64(offset), int64(offset+limit-1)).Result()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    ids := make([]string, len(members))
    for i, m := range members {
        ids[i] = fmt.Sprintf("%v", m.Member)
    }

    usernames, err := s.fetchUsernamesByIDs(ids)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Compute tie-aware rank
    type Item struct {
        ID         string `json:"id"`
        Username   string `json:"username"`
        Rating     int64  `json:"rating"`
        GlobalRank int64  `json:"global_rank"`
    }

    var results []Item
    var lastScore float64 = -1
    var lastRank int64 = 0

    for i, m := range members {
        id := fmt.Sprintf("%v", m.Member)
        rating := int64(m.Score)

        // Only increase rank when score decreases
        if i == 0 || m.Score < lastScore {
            lastRank = int64(offset) + int64(i) + 1
            lastScore = m.Score
        }

        results = append(results, Item{
            ID:         id,
            Username:   usernames[id],
            Rating:     rating,
            GlobalRank: lastRank,
        })
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "users":  results,
        "offset": offset,
        "limit":  limit,
        "count":  len(results),
    })
}


// HandleSearch responds to GET /api/search
func (s *Service) HandleSearch(w http.ResponseWriter, r *http.Request) {
    ctx := s.ctx
    q := strings.TrimSpace(r.URL.Query().Get("q"))
    if q == "" {
        http.Error(w, "query parameter 'q' is required", http.StatusBadRequest)
        return
    }

    limitStr := r.URL.Query().Get("limit")
    if limitStr == "" {
        limitStr = "50"
    }
    limit, _ := strconv.Atoi(limitStr)
    if limit <= 0 || limit > 1000 {
        limit = 50
    }

    rows, err := s.db.Query(ctx, `
        SELECT id::text, username, rating 
        FROM users 
        WHERE username ILIKE $1 
        ORDER BY rating DESC 
        LIMIT $2`, q+"%", limit)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    type U struct {
        ID       string
        Username string
        Rating   int64
    }
    users := []U{}
    distinct := map[int64]bool{}
    ratings := []int64{}

    for rows.Next() {
        var id string
        var uname string
        var rating int32
        if err := rows.Scan(&id, &uname, &rating); err == nil {
            users = append(users, U{ID: id, Username: uname, Rating: int64(rating)})
            if !distinct[int64(rating)] {
                distinct[int64(rating)] = true
                ratings = append(ratings, int64(rating))
            }
        }
    }

    // Compute rank for each unique rating using Redis
    ranks := map[int64]int64{}
    pipe := s.rdb.Pipeline()
    cmds := []*redis.IntCmd{}

    for _, rating := range ratings {
        min := fmt.Sprintf("(%d", rating)
        cmds = append(cmds, pipe.ZCount(ctx, s.lbKey, min, "+inf"))
    }

    _, _ = pipe.Exec(ctx)
    for i, cmd := range cmds {
        cnt, _ := cmd.Result()
        ranks[ratings[i]] = cnt + 1
    }

    type Item struct {
        ID         string `json:"id"`
        Username   string `json:"username"`
        Rating     int64  `json:"rating"`
        GlobalRank int64  `json:"global_rank"`
    }
    output := []Item{}
    for _, u := range users {
        output = append(output, Item{
            ID:         u.ID,
            Username:   u.Username,
            Rating:     u.Rating,
            GlobalRank: ranks[u.Rating],
        })
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{"users": output})
}

// HandleUpdateRating responds to POST /api/user/{id}/rating
func (s *Service) HandleUpdateRating(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]

    var payload struct {
        Rating int64 `json:"rating"`
    }
    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        http.Error(w, "invalid body", http.StatusBadRequest)
        return
    }
    if payload.Rating < 100 || payload.Rating > 5000 {
        http.Error(w, "rating out of range", http.StatusBadRequest)
        return
    }

    // Create event
    evt := map[string]interface{}{
        "user_id": id,
        "rating":  payload.Rating,
        "ts":      time.Now().Unix(),
    }
    b, _ := json.Marshal(evt)

    // Produce to Kafka (non-blocking best-effort)
    msg := kafka.Message{
        Key:   []byte(id),
        Value: b,
    }
    // WriteMessage is blocking; use a goroutine if you want fire-and-forget
    go func() {
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        _ = s.kafkaW.WriteMessages(ctx, msg)
    }()

    // respond immediately
    w.WriteHeader(http.StatusAccepted)
}


// Fetch usernames by IDs from Postgres
func (s *Service) fetchUsernamesByIDs(ids []string) (map[string]string, error) {
    result := make(map[string]string)
    if len(ids) == 0 {
        return result, nil
    }

    rows, err := s.db.Query(s.ctx, `SELECT id::text, username FROM users WHERE id::text = ANY($1)`, ids)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var id, username string
        if err := rows.Scan(&id, &username); err == nil {
            result[id] = username
        }
    }

    return result, nil
}
