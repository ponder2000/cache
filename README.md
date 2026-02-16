# cache/v2

[![Go Reference](https://pkg.go.dev/badge/github.com/ponder2000/cache/v2.svg)](https://pkg.go.dev/github.com/ponder2000/cache/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/ponder2000/cache/v2)](https://goreportcard.com/report/github.com/ponder2000/cache/v2)
[![License](https://img.shields.io/github/license/ponder2000/cache)](https://github.com/ponder2000/cache/blob/main/LICENSE)

cache is an in-memory cache library for Go, supporting key-value (`MapCacher`) and FIFO queue (`ListCacher`) caching with TTL-based expiration. Uses a shared janitor pool pattern for efficient background cleanup across many cache instances. Zero external dependencies.

The main advantage is that we can have one timer to watch multiple cache objects. This increases efficiency compared to `patrickmn/go-cache` when you need to have a large number of cache objects.

## Installation

```bash
go get -u github.com/ponder2000/cache/v2
```

## Usage

### Basic key-value cache

```go
package main

import (
	"fmt"
	"time"

	"github.com/ponder2000/cache/v2"
)

func main() {
	c := cache.NewMapCacher(5 * time.Second)

	c.Set("user:1", "Alice")
	c.Add("user:2", "Bob") // fails if key already exists

	val, err := c.Get("user:1")
	if err == nil {
		fmt.Println(val) // "Alice"
	}

	c.Delete("user:1") // manually remove a key
}
```

### FIFO queue cache

```go
c := cache.NewListCacher(5 * time.Second)
c.Add("event-1")
c.Add("event-2")

items, _ := c.GetUnexpired()
fmt.Println(items) // ["event-1", "event-2"]
```

### Janitor pool (background cleanup)

```go
// Create one janitor for every 100 caches, cleaning every 3 seconds
opt, err := cache.NewJanitorConfigOption(100, 3*time.Second)
if err != nil {
	log.Fatal(err)
}
pool := cache.NewJanitorPool(opt)
defer pool.Close() // stops all janitor goroutines

// Register caches for automatic cleanup
for i := 0; i < 1000; i++ {
	c := cache.NewListCacher(1 * time.Second)
	pool.RegisterCache(c)
}
// The pool creates 10 janitors, each watching 100 caches
```

## What's new in v2

### Bug fixes
- **Fixed race conditions** in `Purge()` (MapCacher and ListCacher) and `Add()` (MapCacher) — replaced double-locking patterns with single atomic lock operations
- **Fixed goroutine leaks** — janitor goroutines now stop cleanly via `Pool.Close()`
- **Fixed ticker resource leak** — janitors now call `ticker.Stop()` on shutdown
- **Fixed broken health check** — replaced non-functional `len(ticker.C)` check with actual purge duration measurement
- **Fixed memory leak** in ListCacher — purged slice entries are now nil'd to allow GC

### New features
- **`Pool.Close()`** — gracefully stops all janitor goroutines
- **`MapCacher.Delete(key)`** — manually remove a key from the cache
- **Input validation** — `NewJanitorConfigOption` / `NewConfigOption` now return `error` for invalid parameters (`cachePerJanitor <= 0`, `tickerInterval <= 0`)

### Performance
- `MapCacher.Purge()` deletes expired keys in-place instead of allocating an intermediate slice
- `ListCacher.GetUnexpired()` pre-allocates the result slice

### Breaking changes
- **Module path** changed from `github.com/ponder2000/cache` to `github.com/ponder2000/cache/v2`
- **`NewJanitorConfigOption`** (and `janitor.NewConfigOption`) now returns `(*ConfigOption, error)` instead of `*ConfigOption`
- **`MapCacher` interface** now includes `Delete(string) error`

## Running tests

```bash
make test           # run all tests
make test-verbose   # run with verbose output
make test-race      # run with race detector
make test-cover     # generate HTML coverage report
make test-all       # verbose + race detector
```

Or directly with `go test`:

```bash
go test ./...
go test ./... -v -race
```

## [Flow](https://www.figma.com/file/0jA2n6fxuDfxCHiIlUrfv1/Cache-Library?type=whiteboard&node-id=0%3A1&t=nWli2bmx50Zhb5F7-1)

<img src="https://drive.google.com/uc?export=view&id=1CwEtFDuhtP5JdukmXIxdo98WntNlUC_r">

## Documentation

For full package documentation, visit [pkg.go.dev](https://pkg.go.dev/github.com/ponder2000/cache/v2).

## License

This project is licensed under the [MIT License](LICENSE).

## Acknowledgments

Inspired from `patrickmn/go-cache`

## Contact

- Jay Saha
- Twitter: [@chotathanos](https://twitter.com/chotathanos)

Feel free to reach out if you have any questions or feedback!
