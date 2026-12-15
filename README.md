# SSDiskDB client for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/manojgowdain/ssdiskdb-go.svg)](https://pkg.go.dev/github.com/manojgowdain/ssdiskdb-go)
[![CI](https://github.com/manojgowdain/ssdiskdb-go/actions/workflows/ci.yml/badge.svg)](https://github.com/manojgowdain/ssdiskdb-go/actions/workflows/ci.yml)

The official Go client for [SSDiskDB](https://ssdiskdb.js.org/). Standard library only, a `context.Context` on every call, safe for concurrent use.

```bash
go get github.com/manojgowdain/ssdiskdb-go
```

## What is SSDiskDB?

SSDiskDB is a disk-first key-value database built on LevelDB. Data lives on SSD or NVMe and survives restarts; an optional in-memory cache keeps the hottest keys in RAM. It has strings, counters, hashes, lists, sets, sorted sets, JSON documents, streams, geospatial sets and bitmaps, expiry on every type, and all-or-nothing transactions. A server is reached over HTTP, gRPC or the Redis protocol, with a dashboard for keys, storage and backups. See <https://ssdiskdb.js.org/>.

## Why use SSDiskDB with Go?

- **Data bigger than RAM, at disk prices.** The data set lives on disk, so it can grow far beyond memory and is still there after a restart or crash.
- **Typed values.** Store any value `encoding/json` can marshal and decode it back into your structs with `GetAs[T]`; `[]byte` stays bytes.
- **One server for every language.** The same keys are reachable from Go, Node.js, Python, curl and Redis libraries.
- **A small, dependable client.** No dependencies outside the standard library, connection reuse, errors that work with `errors.Is` and `errors.As`, and no silent retries of writes.

## Installation

```bash
go get github.com/manojgowdain/ssdiskdb-go
```

You also need a running SSDiskDB server, 0.4 or newer:

```bash
curl -fsSL https://ssdiskdb.js.org/install.sh | bash   # Linux, macOS; installs a background service
npx @manojgowdain/ssdiskdb start                         # or run it in a terminal
```

Register your application on the server machine. `my-app` is the server ID, which names your namespace; the command prints the API key once:

```bash
ssdiskdb server add my-app
```

## Quick start

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	ssdiskdb "github.com/manojgowdain/ssdiskdb-go"
)

type User struct {
	Name string `json:"name"`
}

func main() {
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
	switch {
	case errors.Is(err, ssdiskdb.ErrNotFound):
		fmt.Println("no such user")
	case err != nil:
		log.Fatal(err)
	default:
		fmt.Println(user.Name) // Asha
	}
}
```

## Client configuration

`Connect` checks the server and the API key at once; `New` takes the same arguments and connects on the first call. A `Client` is safe for concurrent use and reuses its connections: create one and share it.

| Address | Meaning |
| --- | --- |
| `ssdiskdb://<api-key>@<host>:<port>/<server-id>` | HTTP. The API key and the data are not encrypted: use it on a trusted network only. |
| `ssdiskdb+https://<api-key>@<host>:<port>/<server-id>` | HTTPS, for a server started with `--tls-cert` and `--tls-key`. |
| `http://` or `https://<host>:<port>[/path]` with `WithAPIKey` and `WithServerID` | The same, also behind a reverse proxy with a path. |

The port is 8971 if you leave it out. `ssdiskdb+grpc://` addresses are refused: this client speaks HTTP.

```go
db, err := ssdiskdb.New("https://db.example.com",
	ssdiskdb.WithAPIKey(os.Getenv("SSDISKDB_API_KEY")),
	ssdiskdb.WithServerID("my-app"),
	ssdiskdb.WithTimeout(5*time.Second),
)
```

| Function | What it does |
| --- | --- |
| `New` | New creates a client without contacting the server. |
| `Connect` | Connect creates a client and checks that the server is reachable and accepts the API key. |
| `WithAPIKey` | WithAPIKey sets the API key, replacing the one in the URL. |
| `WithServerID` | WithServerID sets the server ID, replacing the one in the URL. |
| `WithTimeout` | WithTimeout limits each call, in addition to its context. |
| `WithTLSConfig` | WithTLSConfig sets the TLS configuration, for example for a private CA. |
| `WithHTTPClient` | WithHTTPClient replaces the HTTP client, for example to use a proxy. |

Keep the API key out of your code: read it from an environment variable or a secret store.

## Supported operations

Methods are named after the server's operations. Every method takes a `context.Context` first. The full signatures are on [pkg.go.dev](https://pkg.go.dev/github.com/manojgowdain/ssdiskdb-go).

### Strings and keys

| Method | What it does |
| --- | --- |
| `Get` | Get returns the value of a string key, or ErrNotFound. |
| `GetAs` | GetAs is Client.Get followed by Decode. |
| `Set` | Set stores a value under a string key. |
| `SetGet` | SetGet is Set, but returns the previous value and whether there was one. |
| `SetNX` | SetNX stores a value only if the string key does not exist. |
| `GetSet` | GetSet stores a value and returns the previous one and whether there was one. |
| `Append` | Append appends to a string value and returns its new length in UTF-8 bytes. |
| `StrLen` | StrLen returns the length of a string value in UTF-8 bytes, 0 if it is missing. |
| `Del` | Del deletes a key of any type and reports whether it existed. |
| `DelType` | DelType deletes only one type of a key: string, hash, zset, list, set, pf, geo, stream or json. |
| `Unlink` | Unlink is the same as Del. |
| `Exists` | Exists reports whether a key exists as any type. |
| `Type` | Type returns a key's type (see DelType for the names), or "none". |
| `Rename` | Rename renames a key and replaces newKey. |
| `RenameNX` | RenameNX renames a key unless newKey exists. |
| `Keys` | Keys returns every key matching a glob pattern with * and ?. |
| `ScanKeys` | ScanKeys returns one page of keys. |
| `ScanIter` | ScanIter iterates over keys. |
| `Scan` | Scan returns one page of string keys and their values, in key order. |
| `RandomKey` | RandomKey returns a random key, or ErrNotFound if there are none. |
| `DBSize` | DBSize returns the number of keys in this namespace. |
| `GetAllKeys` | GetAllKeys returns every stored record of this namespace in one answer. |
| `GetAllKeysPage` | GetAllKeysPage returns one page of stored records of every type. |
| `Flush` | Flush deletes every key of this namespace. |
| `FlushAll` | FlushAll is the same as Flush. |

### Expiry

| Method | What it does |
| --- | --- |
| `Expire` | Expire makes a key of any type expire after d. |
| `PExpire` | PExpire is the same as Expire. |
| `ExpireAt` | ExpireAt makes a key expire at a time. |
| `TTL` | TTL returns the time until a key expires, NoExpiry if it never does, or ErrNotFound. |
| `PTTL` | PTTL is the same as TTL. |
| `Persist` | Persist removes a key's expiry and reports whether it had one. |

### Several keys at once

| Method | What it does |
| --- | --- |
| `MGet` | MGet returns the values of several string keys, nil for the missing ones. |
| `MSet` | MSet stores several string keys in one atomic write and returns how many. |
| `MSetNX` | MSetNX stores several string keys only if none of them exists. |
| `MDelete` | MDelete deletes several string keys, and only string keys, in one write. |
| `Batch` | Batch applies SetOp and DeleteOp operations in one atomic write and returns how many. |

### Counters

| Method | What it does |
| --- | --- |
| `Incr` | Incr adds 1 to an integer counter (missing counts as 0) and returns the new value. |
| `Decr` | Decr subtracts 1 from an integer counter and returns the new value. |
| `IncrBy` | IncrBy adds to an integer counter and returns the new value. |
| `DecrBy` | DecrBy subtracts from an integer counter and returns the new value. |

### Hashes

| Method | What it does |
| --- | --- |
| `HSet` | HSet stores one hash field. |
| `HGet` | HGet returns one hash field, or ErrNotFound. |
| `HDel` | HDel deletes one hash field and reports whether it existed. |
| `HGetAll` | HGetAll returns a whole hash, which is empty if it does not exist. |
| `HMGet` | HMGet returns several hash fields, nil for the missing ones. |
| `HMSet` | HMSet stores several hash fields in one atomic write and returns how many. |
| `HExists` | HExists reports whether a hash has a field. |
| `HLen` | HLen returns the number of fields. |
| `HKeys` | HKeys returns the field names. |
| `HVals` | HVals returns the field values. |
| `HIncrBy` | HIncrBy adds to an integer hash field and returns the new value. |

### Sorted sets

| Method | What it does |
| --- | --- |
| `ZSet` | ZSet adds a member or changes its score. |
| `ZGet` | ZGet returns a member's score, or ErrNotFound. |
| `ZScore` | ZScore is the same as ZGet. |
| `ZDel` | ZDel removes a member and reports whether it existed. |
| `ZRem` | ZRem is the same as ZDel. |
| `ZRange` | ZRange returns members by rank, lowest score first. |
| `ZRangeWithScores` | ZRangeWithScores is ZRange with scores. |
| `ZRevRange` | ZRevRange returns members by rank, highest score first. |
| `ZRevRangeWithScores` | ZRevRangeWithScores is ZRevRange with scores. |
| `ZRangeByScore` | ZRangeByScore returns the members in a score range, lowest first. |
| `ZRangeByScoreWithScores` | ZRangeByScoreWithScores is ZRangeByScore with scores. |
| `ZRevRangeByScore` | ZRevRangeByScore returns the members in a score range, highest first. |
| `ZRevRangeByScoreWithScores` | ZRevRangeByScoreWithScores is ZRevRangeByScore with scores. |
| `ZRank` | ZRank returns a member's 0-based rank by ascending score, or ErrNotFound. |
| `ZRevRank` | ZRevRank returns a member's 0-based rank by descending score, or ErrNotFound. |
| `ZCard` | ZCard returns the number of members. |
| `ZCount` | ZCount returns the number of members with a score from low to high. |
| `ZIncrBy` | ZIncrBy adds to a member's score (a missing member starts at 0) and returns the new score. |
| `ZRemRangeByScore` | ZRemRangeByScore removes the members with a score from low to high and returns how many. |

### Transactions

| Method | What it does |
| --- | --- |
| `Atomic` | Atomic applies all operations, or none of them if a check fails. |
| `Cas` | Cas (compare and set) stores value only if the string key currently equals expected, and reports whether it did. |

### Lists

| Method | What it does |
| --- | --- |
| `LPush` | LPush puts values at the head, one after the other, so that the last one ends up first. |
| `RPush` | RPush puts values at the tail and returns the length of the list. |
| `LPop` | LPop removes and returns the first value, or ErrNotFound if the list is empty. |
| `RPop` | RPop removes and returns the last value, or ErrNotFound if the list is empty. |
| `LRange` | LRange returns the values from start to stop. |
| `LLen` | LLen returns the length of the list. |
| `LIndex` | LIndex returns the value at an index, or ErrNotFound. |

### Sets

| Method | What it does |
| --- | --- |
| `SAdd` | SAdd adds members and returns how many were new. |
| `SRem` | SRem removes members and returns how many existed. |
| `SMembers` | SMembers returns the members. |
| `SIsMember` | SIsMember reports whether a value is a member. |
| `SCard` | SCard returns the number of members. |

### Bitmaps

| Method | What it does |
| --- | --- |
| `SetBit` | SetBit sets one bit (0 or 1) of a string key and returns the previous one. |
| `GetBit` | GetBit returns one bit of a string key. |
| `BitCount` | BitCount returns the number of bits that are 1. |
| `BitOp` | BitOp combines string keys bit by bit (AND, OR or XOR) into destination and returns its length in bytes. |
| `BitField` | BitField runs several operations on single bits. |

### Distinct counts

| Method | What it does |
| --- | --- |
| `PFAdd` | PFAdd adds values and reports whether any was new. |
| `PFCount` | PFCount returns the number of distinct values in the keys together. |
| `PFMerge` | PFMerge adds the values of sources to destination and returns its number of values. |

### Geospatial

| Method | What it does |
| --- | --- |
| `GeoAdd` | GeoAdd adds places and returns how many were new. |
| `GeoDist` | GeoDist returns the distance between two members in m, km or mi, or ErrNotFound if one is missing. |
| `GeoSearch` | GeoSearch returns the members within a radius in m, km or mi, not sorted by distance. |

### Streams

| Method | What it does |
| --- | --- |
| `XAdd` | XAdd appends an entry and returns its ID. |
| `XRange` | XRange returns the entries from start to end, at most count of them if count is not 0. |
| `XRead` | XRead returns the entries after the given ID of each stream, at most count per stream if count is not 0. |

### JSON documents

| Method | What it does |
| --- | --- |
| `JSONSet` | JSONSet stores a JSON document, or the part of it at a dotted path such as "$.user.name". |
| `JSONGet` | JSONGet returns a JSON document or a part of it, or ErrNotFound. |
| `JSONDel` | JSONDel deletes a JSON document or a part of it and reports whether it existed. |

### Connection and server

| Method | What it does |
| --- | --- |
| `Handshake` | Handshake checks that the server is reachable and accepts the API key and server ID. |
| `Heartbeat` | Heartbeat marks this client as active in the server's dashboard. |
| `Close` | Close closes the idle connections. |
| `Stats` | Stats returns counters and latencies of the whole server, not only of this namespace. |
| `Do` | Do calls a server operation by its own name with positional arguments, for operations newer than this client. |

### Write options

`Set` and several other writes take options:

| Function | What it does |
| --- | --- |
| `TTL` | TTL makes a written key or field expire after d, which has millisecond precision. |
| `IfNotExists` | IfNotExists writes only if the key does not exist. |
| `IfExists` | IfExists writes only if the key exists. |
| `KeepTTL` | KeepTTL keeps the key's current expiry. |

### Operations and checks for `Atomic`, `Batch` and `Cas`

| Function | What it does |
| --- | --- |
| `SetOp` | SetOp stores a string key. |
| `SetKeepTTLOp` | SetKeepTTLOp stores a string key and keeps its expiry. |
| `DeleteOp` | DeleteOp deletes a string key. |
| `IncrOp` | IncrOp adds to an integer counter. |
| `HSetOp` | HSetOp stores a hash field. |
| `HDelOp` | HDelOp deletes a hash field. |
| `HIncrOp` | HIncrOp adds to an integer hash field. |
| `CheckEquals` | CheckEquals holds if the string key has exactly this value. |
| `CheckExists` | CheckExists holds if the string key exists, or with false if it does not. |
| `CheckFieldEquals` | CheckFieldEquals holds if the hash field has exactly this value. |
| `CheckFieldExists` | CheckFieldExists holds if the hash field exists, or with false if it does not. |

```go
// All or nothing, and only if the stock is still 5:
result, err := db.Atomic(ctx,
	[]ssdiskdb.Check{ssdiskdb.CheckEquals("stock", 5)},
	ssdiskdb.IncrOp("stock", -1),
	ssdiskdb.SetOp("order:1", "reserved"),
)

swapped, err := db.Cas(ctx, "version", 1, 2)                // compare and set
created, err := db.Cas(ctx, "version", ssdiskdb.Missing, 1) // only if it does not exist
```

`Do(ctx, operation, args...)` calls any server operation by its own name, for one this package does not wrap yet.

## TTL examples

Expiry works on keys of every type, and on single hash fields and sorted-set members. It has millisecond precision and survives restarts.

```go
// Expire 30 minutes after writing:
_, err := db.Set(ctx, "session:42", session, ssdiskdb.TTL(30*time.Minute))

// Only if it does not exist yet, for example a lock or a rate limit window:
created, err := db.Set(ctx, "lock:report", "worker-1", ssdiskdb.IfNotExists(), ssdiskdb.TTL(10*time.Second))

left, err := db.TTL(ctx, "session:42")    // time left, ssdiskdb.NoExpiry, or ErrNotFound
_, err = db.Expire(ctx, "session:42", 2*time.Hour)          // extend
_, err = db.ExpireAt(ctx, "report", time.Now().Add(24*time.Hour))
_, err = db.Persist(ctx, "session:42")                      // never expire

// Overwrite but keep the current expiry:
_, err = db.Set(ctx, "session:42", updated, ssdiskdb.KeepTTL())

// One hash field with its own expiry:
err = db.HSet(ctx, "user:1", "otp", "493021", ssdiskdb.TTL(5*time.Minute))
```

## JSON examples

Any value `encoding/json` can marshal can be stored. Values come back as `nil`, `bool`, `float64`, `string`, `[]byte`, `[]any` or `map[string]any`; `GetAs[T]` and `Decode[T]` convert them to your types.

```go
type Order struct {
	ID    string   `json:"id"`
	Items []string `json:"items"`
	Total float64  `json:"total"`
}

_, err := db.Set(ctx, "order:7", Order{ID: "7", Items: []string{"pen"}, Total: 2.5})
order, err := ssdiskdb.GetAs[Order](ctx, db, "order:7")

raw, err := db.HGetAll(ctx, "user:1")          // map[string]any
profile, err := ssdiskdb.Decode[Profile](raw)

// JSON documents: read and change a part with a dotted path.
err = db.JSONSet(ctx, "config", "$", map[string]any{"theme": "dark", "limits": map[string]any{"rpm": 60}})
err = db.JSONSet(ctx, "config", "$.limits.rpm", 120)
rpm, err := db.JSONGet(ctx, "config", "$.limits.rpm") // 120.0
```

Things to know:

- `[]byte` comes back unchanged as the whole value of a string key, hash field or JSON document. Inside lists, sets, stream fields or objects the server does not keep bytes; encode them yourself there, for example with base64.
- Numbers are `float64` on the server. An integer that would be rounded (above 2^53) is an error; store it as a string.
- `MSet`, `MGet`, `MDelete`, `Batch` and `Cas` work on string keys only.

## Error handling

| Error | Meaning |
| --- | --- |
| `ErrNotFound` | The key, field, member or path does not exist. Methods that return one value return it; `MGet` and `HMGet` put `nil` in place of missing values. |
| `ErrAuthentication` | The server refused the API key or server ID. |
| `ErrInvalidConfig` | The address or an option is wrong. |
| `*OperationError` | The server refused or failed the operation. `Status` is 400 for a mistake in the request, otherwise 500. |
| `*ConnectionError` | The server is unreachable, or the connection failed, timed out or was cancelled. It wraps the cause. |

```go
value, err := db.Get(ctx, "user:1")
var opErr *ssdiskdb.OperationError
var connErr *ssdiskdb.ConnectionError
switch {
case errors.Is(err, ssdiskdb.ErrNotFound):
	// missing
case errors.Is(err, ssdiskdb.ErrAuthentication):
	// wrong API key or server ID
case errors.As(err, &connErr) && connErr.OutcomeUnknown:
	// a write was sent but no answer came back: it may or may not have happened
case errors.As(err, &opErr):
	log.Printf("server refused: %v (status %d)", opErr, opErr.Status)
case err != nil:
	log.Print(err)
}
```

The client never repeats a write on its own: if the connection fails after a write was sent, it returns a `*ConnectionError` with `OutcomeUnknown` set, and you decide. A read that fails on a reused connection is repeated once.

## Context and timeouts

Every call takes a context, and stops when it is cancelled or its deadline passes. `WithTimeout` adds a limit to each call as well (30 seconds by default).

```go
ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
defer cancel()
if _, err := db.Get(ctx, "slow"); errors.Is(err, context.DeadlineExceeded) {
	// gave up after 200 ms
}

// In an HTTP handler, stop when the client goes away:
func handler(w http.ResponseWriter, r *http.Request) {
	user, err := ssdiskdb.GetAs[User](r.Context(), db, "user:"+r.URL.Query().Get("id"))
	// ...
}
```

## API reference

The complete reference, with every signature, type and constant, is on **[pkg.go.dev/github.com/manojgowdain/ssdiskdb-go](https://pkg.go.dev/github.com/manojgowdain/ssdiskdb-go)**. The server's operations, with the same calls over HTTP, Redis and other languages, are in the [SSDiskDB API reference](https://ssdiskdb.js.org/api/).

## Examples

Runnable programs in [`examples/`](examples/):

```bash
export SSDISKDB_URL='ssdiskdb://<api-key>@localhost:8971/my-app'
go run ./examples/quickstart   # structs, a missing key, a counter
go run ./examples/ttl          # expiry: set, read, extend, remove
```

### Or use a Redis library

SSDiskDB also speaks the Redis protocol. The background service opens it on port 6379; signing in with the server ID and API key opens the same keys this package sees (SSDiskDB 0.5 or newer):

```go
options, err := redis.ParseURL("redis://my-app:<api-key>@localhost:6379") // github.com/redis/go-redis/v9
client := redis.NewClient(options)
```

This package keeps value types and covers transactions with `Atomic`; a Redis library adds publish/subscribe and blocking commands. See [Redis compatibility](https://ssdiskdb.js.org/resp/).

## Supported Go versions

Go 1.21 and newer. CI tests the oldest supported version and the latest release. The module has no dependencies outside the standard library.

The client follows [semantic versioning](https://semver.org/). Until 1.0, a minor version (0.x.0) may change the API; the [changelog](CHANGELOG.md) says how.

## Contributing

Issues and pull requests are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md). Report problems with the server itself at [manojgowdain/ssdiskdb](https://github.com/manojgowdain/ssdiskdb/issues).

## License

[Apache-2.0](LICENSE)
