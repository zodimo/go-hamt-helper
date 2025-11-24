package hamthelper

import "errors"

var ErrKeyNotFound = errors.New("key not found")
var ErrFunctionReturnedNone = errors.New("function returned none")
var ErrValueIsNotOfType = errors.New("value is not of the expected type")
