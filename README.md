# go-hamt-helper

A helper library for working with HAMT (Hash Array Mapped Trie) maps in Go, providing functional programming utilities and improved error handling over the base `github.com/raviqqe/hamt/v2` package.

## Overview

`go-hamt-helper` extends the HAMT map functionality with:
- **Functional transformations**: `Map` and `FlatMap` operations for immutable map updates
- **Type-safe retrieval**: `Get` and `GetTyped` functions with proper error handling
- **Functional programming patterns**: Integration with `go-either` and `go-maybe` for composable error handling

## Features

- ✅ Immutable map transformations with `Map` and `FlatMap`
- ✅ Type-safe value retrieval with `Get` and `GetTyped`
- ✅ Functional error handling using `either.Either[error, T]`
- ✅ Optional value handling using `maybe.Maybe[T]`
- ✅ Full test coverage

## Installation

```bash
go get github.com/zodimo/go-hamt-helper
```

## Dependencies

- `github.com/raviqqe/hamt/v2` - Base HAMT implementation
- `github.com/zodimo/go-either` - Functional error handling
- `github.com/zodimo/go-maybe` - Optional value types

## Usage

### Basic Setup

First, ensure your key type implements the `hamt.Entry` interface:

```go
import (
    "hash/fnv"
    "github.com/raviqqe/hamt/v2"
)

type StringKey string

func (k StringKey) Hash() uint32 {
    h := fnv.New32a()
    h.Write([]byte(k))
    return h.Sum32()
}

func (k StringKey) Equal(other StringKey) bool {
    return k == other
}
```

### Get - Retrieve Values

`Get` retrieves a value from a HAMT map, returning a `maybe.Maybe[T]`:

```go
import (
    "github.com/raviqqe/hamt/v2"
    "github.com/zodimo/go-hamt-helper"
)

m := hamt.NewMap[StringKey, int]()
m = m.Insert(StringKey("foo"), 42)

value := hamthelper.Get(m, StringKey("foo"))
if value.IsSome() {
    v := value.UnwrapUnsafe() // 42
}
```

### GetTyped - Type-Safe Retrieval

`GetTyped` retrieves a typed value from a map with type checking:

```go
m := hamt.NewMap[StringKey, any]()
m = m.Insert(StringKey("count"), 42)

result := hamthelper.GetTyped[int](m, StringKey("count"))
if result.IsRight() {
    count := result.Right().UnwrapUnsafe() // 42 (typed as int)
}
```

### Map - Transform Values

`Map` applies a transformation function to a value in the map:

```go
m := hamt.NewMap[StringKey, int]()
m = m.Insert(StringKey("foo"), 42)

result := hamthelper.Map(m, StringKey("foo"), func(v int) int {
    return v * 2
})

if result.IsRight() {
    updatedMap := result.Right().UnwrapUnsafe()
    // Original map is unchanged (immutability)
    // updatedMap contains the transformed value
}
```

### FlatMap - Optional Transformations

`FlatMap` allows transformations that may return `None`, effectively removing the key if the transformation fails:

```go
m := hamt.NewMap[StringKey, int]()
m = m.Insert(StringKey("foo"), 42)

result := hamthelper.FlatMap(m, StringKey("foo"), func(v int) maybe.Maybe[int] {
    if v > 0 {
        return maybe.Some(v * 2)
    }
    return maybe.None[int]()
})

if result.IsRight() {
    updatedMap := result.Right().UnwrapUnsafe()
    // Contains transformed value or error if transformation returned None
}
```

## Error Handling

The library defines several error types:

- `ErrKeyNotFound` - Returned when a key doesn't exist in the map
- `ErrFunctionReturnedNone` - Returned when `FlatMap` function returns `None`
- `ErrValueIsNotOfType` - Returned when `GetTyped` encounters a type mismatch

All operations return `either.Either[error, T]` for composable error handling:

```go
result := hamthelper.Map(m, StringKey("key"), transform)

if result.IsLeft() {
    err := result.Left().UnwrapUnsafe()
    // Handle error
    return
}

// Use result
updatedMap := result.Right().UnwrapUnsafe()
```

## Examples

See the test files for comprehensive examples:
- `get_test.go` - Value retrieval examples
- `map_test.go` - Map transformation examples
- `flatmap_test.go` - FlatMap transformation examples
- `key_test.go` - Key implementation examples

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

