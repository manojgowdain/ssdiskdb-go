// TTL stores a session that expires, reads its remaining time, extends it and
// removes the expiry.
//
//	SSDISKDB_URL='ssdiskdb://<api-key>@localhost:8971/my-app' go run ./examples/ttl
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	ssdiskdb "github.com/manojgowdain/ssdiskdb-go"
)

func main() {
	ctx := context.Background()
	db, err := ssdiskdb.Connect(ctx, os.Getenv("SSDISKDB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Set(ctx, "session:42", map[string]any{"userId": 42}, ssdiskdb.TTL(30*time.Minute)); err != nil {
		log.Fatal(err)
	}
	left, err := db.TTL(ctx, "session:42")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("expires in", left.Round(time.Second))

	if _, err := db.Expire(ctx, "session:42", 2*time.Hour); err != nil { // extend
		log.Fatal(err)
	}
	if _, err := db.Persist(ctx, "session:42"); err != nil { // never expire
		log.Fatal(err)
	}
	left, _ = db.TTL(ctx, "session:42")
	fmt.Println("no expiry:", left == ssdiskdb.NoExpiry)
}
