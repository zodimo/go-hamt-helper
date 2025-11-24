package hamthelper

import (
	"github.com/raviqqe/hamt/v2"
	"github.com/zodimo/go-either"
	"github.com/zodimo/go-maybe"
)

func FlatMap[T any, KEY hamt.Entry[KEY]](h hamt.Map[KEY, T], key KEY, f func(T) maybe.Maybe[T]) either.Either[error, hamt.Map[KEY, T]] {

	v := Get[T](h, key)
	if v.IsNone() {
		return either.Left[error, hamt.Map[KEY, T]](ErrKeyNotFound)
	}

	out := maybe.FlatMap(v, f)
	if out.IsNone() {
		return either.Left[error, hamt.Map[KEY, T]](ErrFunctionReturnedNone)
	}

	return either.Right[error, hamt.Map[KEY, T]](h.Insert(key, out.UnwrapUnsafe()))
}
