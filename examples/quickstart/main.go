// Quickstart stores a struct, reads it back and handles a missing key.
//
//	SSDISKDB_URL='ssdiskdb://<api-key>@localhost:8971/my-app' go run ./examples/quickstart
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	ssdiskdb "github.com/manojgowdain/ssdiskdb-go"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := ssdiskdb.Connect(ctx, os.Getenv("SSDISKDB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Set(ctx, "user:1", User{Name: "Asha", Email: "asha@example.com"}); err != nil {
		log.Fatal(err)
	}
	user, err := ssdiskdb.GetAs[User](ctx, db, "user:1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", user)

	if _, err := db.Get(ctx, "user:404"); errors.Is(err, ssdiskdb.ErrNotFound) {
		fmt.Println("user:404 does not exist")
	}

	views, err := db.Incr(ctx, "views")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("views:", views)
}
