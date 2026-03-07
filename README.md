# LRU Cache

Thread-safe LRU (Least Recently Used) cache implementation in Go with generics.

## Installation

```bash
go get github.com/elcruzo/lru-cache
```

## Usage

```go
package main

import (
    "fmt"
    lru "github.com/elcruzo/lru-cache"
)

func main() {
    cache := lru.New[string, int](100)

    cache.Put("a", 1)
    cache.Put("b", 2)

    if val, ok := cache.Get("a"); ok {
        fmt.Println(val) // 1
    }

    // Peek reads without affecting eviction order
    if val, ok := cache.Peek("b"); ok {
        fmt.Println(val) // 2
    }

    // Contains checks existence without affecting eviction order
    if cache.Contains("a") {
        fmt.Println("a exists")
    }

    cache.Delete("b")
    cache.Clear()
}
```

## API

| Method | Description |
|--------|-------------|
| `New[K, V](capacity)` | Create cache with capacity |
| `Get(key)` | Get value and mark as recently used; returns (value, exists) |
| `Peek(key)` | Get value without marking as recently used; returns (value, exists) |
| `Contains(key)` | Check if key exists without marking as recently used |
| `Put(key, value)` | Add or update entry |
| `Delete(key)` | Remove entry, returns true if found |
| `Len()` | Current number of entries |
| `Cap()` | Maximum capacity |
| `Clear()` | Remove all entries |
| `Keys()` | Get all keys (most recently used first) |

## Features

- Generic types (Go 1.21+)
- Thread-safe with RWMutex
- O(1) get/put operations
- Automatic eviction of least recently used items

## License

MIT License - see [LICENSE](LICENSE) for details.
