package hamthelper

import (
	"fmt"

	"github.com/raviqqe/hamt/v2"
	"github.com/zodimo/go-either"
	"github.com/zodimo/go-maybe"
)

func Get[T any, KEY hamt.Entry[KEY]](h hamt.Map[KEY, T], key KEY) maybe.Maybe[T] {
	vPtr := h.Find(key)
	if vPtr == nil {
		return maybe.None[T]()
	}
	v := *vPtr

	return maybe.Some(v)
}

func GetTyped[T any, KEY hamt.Entry[KEY]](h hamt.Map[KEY, any], key KEY) either.Either[error, T] {
	vPtr := h.Find(key)
	if vPtr == nil {
		return either.Left[error, T](ErrKeyNotFound)
	}
	v := *vPtr

	vTyped, ok := v.(T)
	if !ok {
		zeroValue := new(T)
		err := fmt.Errorf("value is not of type T: %T", zeroValue)
		wrappedError := fmt.Errorf("%w: %w", ErrValueIsNotOfType, err)
		return either.Left[error, T](wrappedError)
	}

	return either.Right[error, T](vTyped)
}
