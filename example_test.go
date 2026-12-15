package ssdiskdb_test

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	ssdiskdb "github.com/manojgowdain/ssdiskdb-go"
)

// These examples are compiled by `go test` but not run: they need a server.

type User struct {
	Name string `json:"name"`
}

func ExampleConnect() {
	ctx := context.Background()
	db, err := ssdiskdb.Connect(ctx, "ssdiskdb://<api-key>@localhost:8971/my-app")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Set(ctx, "user:1", User{Name: "Asha"}, ssdiskdb.TTL(time.Hour)); err != nil {
		log.Fatal(err)
	}
	user, err := ssdiskdb.GetAs[User](ctx, db, "user:1")
	if err != nil {
		log.Fatal(err)
	}
	log.Println(user.Name)
}

func ExampleNew() {
	db, err := ssdiskdb.New("https://db.example.com",
		ssdiskdb.WithAPIKey(os.Getenv("SSDISKDB_API_KEY")),
		ssdiskdb.WithServerID("my-app"),
		ssdiskdb.WithTimeout(5*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
}

func ExampleClient_Set_ttl() {
	ctx := context.Background()
	db, _ := ssdiskdb.New("ssdiskdb://<api-key>@localhost:8971/my-app")

	_, _ = db.Set(ctx, "session:42", map[string]any{"userId": 42}, ssdiskdb.TTL(30*time.Minute))
	created, _ := db.Set(ctx, "lock:report", "worker-1", ssdiskdb.IfNotExists(), ssdiskdb.TTL(10*time.Second))
	_ = created
	left, err := db.TTL(ctx, "session:42")
	if err == nil && left != ssdiskdb.NoExpiry {
		log.Println("expires in", left)
	}
	_, _ = db.Expire(ctx, "session:42", 2*time.Hour)
	_, _ = db.ExpireAt(ctx, "report", time.Now().Add(24*time.Hour))
	_, _ = db.Persist(ctx, "session:42")
	_, _ = db.Set(ctx, "session:42", map[string]any{"userId": 42, "seen": true}, ssdiskdb.KeepTTL())
	_ = db.HSet(ctx, "user:1", "otp", "493021", ssdiskdb.TTL(5*time.Minute))
}

func ExampleGetAs() {
	type Order struct {
		ID    string   `json:"id"`
		Items []string `json:"items"`
		Total float64  `json:"total"`
	}
	ctx := context.Background()
	db, _ := ssdiskdb.New("ssdiskdb://<api-key>@localhost:8971/my-app")

	_, _ = db.Set(ctx, "order:7", Order{ID: "7", Items: []string{"pen"}, Total: 2.5})
	order, err := ssdiskdb.GetAs[Order](ctx, db, "order:7")
	if err == nil {
		log.Println(order.Total)
	}
	raw, _ := db.HGetAll(ctx, "user:1")
	profile, _ := ssdiskdb.Decode[User](raw)
	_ = profile

	_ = db.JSONSet(ctx, "config", "$", map[string]any{"theme": "dark", "limits": map[string]any{"rpm": 60}})
	_ = db.JSONSet(ctx, "config", "$.limits.rpm", 120)
	rpm, _ := db.JSONGet(ctx, "config", "$.limits.rpm")
	_ = rpm
}

func ExampleClient_Atomic() {
	ctx := context.Background()
	db, _ := ssdiskdb.New("ssdiskdb://<api-key>@localhost:8971/my-app")

	result, err := db.Atomic(ctx,
		[]ssdiskdb.Check{ssdiskdb.CheckEquals("stock", 5)},
		ssdiskdb.IncrOp("stock", -1),
		ssdiskdb.SetOp("order:1", "reserved"),
	)
	_, _ = result, err
	swapped, _ := db.Cas(ctx, "version", 1, 2)
	created, _ := db.Cas(ctx, "version", ssdiskdb.Missing, 1)
	_, _ = swapped, created
}

func ExampleOperationError() {
	ctx := context.Background()
	db, _ := ssdiskdb.New("ssdiskdb://<api-key>@localhost:8971/my-app")

	_, err := db.Get(ctx, "user:1")
	var opErr *ssdiskdb.OperationError
	var connErr *ssdiskdb.ConnectionError
	switch {
	case errors.Is(err, ssdiskdb.ErrNotFound):
		// missing
	case errors.Is(err, ssdiskdb.ErrAuthentication):
		// wrong API key or server ID
	case errors.As(err, &connErr) && connErr.OutcomeUnknown:
		// a write was sent but no answer came back
	case errors.As(err, &opErr):
		log.Printf("server refused: %v (status %d)", opErr, opErr.Status)
	case err != nil:
		log.Print(err)
	}
}

func Example_context() {
	db, _ := ssdiskdb.New("ssdiskdb://<api-key>@localhost:8971/my-app")

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := db.Get(ctx, "slow"); errors.Is(err, context.DeadlineExceeded) {
		log.Print("gave up after 200 ms")
	}

	http.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		user, err := ssdiskdb.GetAs[User](r.Context(), db, "user:"+r.URL.Query().Get("id"))
		_, _ = user, err
	})
}
