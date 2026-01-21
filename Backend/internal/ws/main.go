package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "sync"

    "github.com/gorilla/websocket"
    "github.com/segmentio/kafka-go"
)

type RankDelta struct {
    UserID  string `json:"user_id"`
    OldRank int64  `json:"old_rank"`
    NewRank int64  `json:"new_rank"`
    Rating  int64  `json:"rating"`
    Ts      int64  `json:"ts"`
}

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true }, // allow all origins for dev
}

type Hub struct {
    mu      sync.Mutex
    clients map[*websocket.Conn]struct{}
}

func NewHub() *Hub {
    return &Hub{clients: make(map[*websocket.Conn]struct{})}
}

func (h *Hub) AddClient(conn *websocket.Conn) {
    h.mu.Lock()
    h.clients[conn] = struct{}{}
    h.mu.Unlock()
}

func (h *Hub) RemoveClient(conn *websocket.Conn) {
    h.mu.Lock()
    delete(h.clients, conn)
    h.mu.Unlock()
    conn.Close()
}

func (h *Hub) Broadcast(msg []byte) {
    h.mu.Lock()
    defer h.mu.Unlock()
    for c := range h.clients {
        if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
            log.Println("write error, removing client:", err)
            delete(h.clients, c)
            c.Close()
        }
    }
}

func wsHandler(hub *Hub) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        conn, err := upgrader.Upgrade(w, r, nil)
        if err != nil {
            log.Println("upgrade:", err)
            return
        }
        hub.AddClient(conn)
        // simple read loop to keep connection alive; any client close will be handled
        go func() {
            defer hub.RemoveClient(conn)
            for {
                if _, _, err := conn.ReadMessage(); err != nil {
                    return
                }
            }
        }()
    }
}

func main() {
    kafkaBrokers := getenv("KAFKA_BROKERS", "kafka:9092")
    ctx := context.Background()

    hub := NewHub()

    // HTTP server for WebSocket
    http.HandleFunc("/ws", wsHandler(hub))
    go func() {
        addr := ":8081"
        fmt.Println("WS hub listening on", addr)
        log.Fatal(http.ListenAndServe(addr, nil))
    }()

    // Kafka reader for rank_deltas
    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers: []string{kafkaBrokers},
        Topic:   "rank_deltas",
        GroupID: "ws-broadcasters",
    })

    fmt.Println("WS hub started and subscribed to rank_deltas")
    for {
        m, err := reader.ReadMessage(ctx)
        if err != nil {
            log.Println("kafka read error:", err)
            continue
        }
        // forward message value to clients
        hub.Broadcast(m.Value)
    }
}

func getenv(k, fallback string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return fallback
}
