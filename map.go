package hamthelper

import (
	"github.com/raviqqe/hamt/v2"
	"github.com/zodimo/go-either"
)

func Map[T any, KEY hamt.Entry[KEY]](h hamt.Map[KEY, T], key KEY, f func(T) T) either.Either[error, hamt.Map[KEY, T]] {

	v := Get[T](h, key)

	if v.IsNone() {
		return either.Left[error, hamt.Map[KEY, T]](ErrKeyNotFound)
	}

	return either.Right[error, hamt.Map[KEY, T]](h.Insert(key, f(v.UnwrapUnsafe())))
}
