package hamthelper

import (
	"testing"

	"github.com/raviqqe/hamt/v2"
	"github.com/zodimo/go-maybe"
)

func TestFlatMap(t *testing.T) {
	t.Run("successful transformation", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := FlatMap(m, TestStringKey("foo"), func(v int) maybe.Maybe[int] {
			return maybe.Some(v * 2)
		})

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Errorf("Expected success, got error: %v", err)
			return
		}

		updatedMap := result.Right().UnwrapUnsafe()
		// Verify original map is unchanged
		originalValue := Get(m, TestStringKey("foo"))
		if originalValue.IsNone() || originalValue.UnwrapUnsafe() != 42 {
			t.Error("Original map should be unchanged")
		}

		// Verify updated map has new value
		updatedValue := Get(updatedMap, TestStringKey("foo"))
		if updatedValue.IsNone() {
			t.Error("Expected value in updated map")
			return
		}

		if updatedValue.UnwrapUnsafe() != 84 {
			t.Errorf("Expected 84, got %d", updatedValue.UnwrapUnsafe())
		}
	})

	t.Run("key not found", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := FlatMap(m, TestStringKey("bar"), func(v int) maybe.Maybe[int] {
			return maybe.Some(v * 2)
		})

		if !result.IsLeft() {
			t.Error("Expected error, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Error("Expected error, got nil")
			return
		}
		if err.Error() != "key not found" {
			t.Errorf("Expected 'key not found', got %q", err.Error())
		}
	})

	t.Run("function returns None", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := FlatMap(m, TestStringKey("foo"), func(v int) maybe.Maybe[int] {
			return maybe.None[int]()
		})

		if !result.IsLeft() {
			t.Error("Expected error, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Error("Expected error, got nil")
			return
		}
		if err.Error() != "function returned none" {
			t.Errorf("Expected 'function returned none', got %q", err.Error())
		}
	})

	t.Run("conditional transformation", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("positive"), 10)
		m = m.Insert(TestStringKey("negative"), -5)

		// Only transform positive values
		result := FlatMap(m, TestStringKey("positive"), func(v int) maybe.Maybe[int] {
			if v > 0 {
				return maybe.Some(v * 2)
			}
			return maybe.None[int]()
		})

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Errorf("Expected success, got error: %v", err)
			return
		}

		updatedMap := result.Right().UnwrapUnsafe()
		value := Get(updatedMap, TestStringKey("positive"))
		if value.IsNone() {
			t.Error("Expected value in updated map")
			return
		}

		if value.UnwrapUnsafe() != 20 {
			t.Errorf("Expected 20, got %d", value.UnwrapUnsafe())
		}

		// Negative value should return None
		result2 := FlatMap(m, TestStringKey("negative"), func(v int) maybe.Maybe[int] {
			if v > 0 {
				return maybe.Some(v * 2)
			}
			return maybe.None[int]()
		})

		if !result2.IsLeft() {
			t.Error("Expected error for negative value")
			return
		}

		err2 := result2.Left().UnwrapUnsafe()
		if err2.Error() != "function returned none" {
			t.Errorf("Expected 'function returned none', got %q", err2.Error())
		}
	})

	t.Run("empty map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := FlatMap(m, TestStringKey("foo"), func(v int) maybe.Maybe[int] {
			return maybe.Some(v * 2)
		})

		if !result.IsLeft() {
			t.Error("Expected error, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("string transformation", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, string]()
		m = m.Insert(TestStringKey("greeting"), "hello")

		result := FlatMap(m, TestStringKey("greeting"), func(s string) maybe.Maybe[string] {
			if len(s) > 0 {
				return maybe.Some(s + " world")
			}
			return maybe.None[string]()
		})

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Errorf("Expected success, got error: %v", err)
			return
		}

		updatedMap := result.Right().UnwrapUnsafe()
		value := Get(updatedMap, TestStringKey("greeting"))
		if value.IsNone() {
			t.Error("Expected value in updated map")
			return
		}

		if value.UnwrapUnsafe() != "hello world" {
			t.Errorf("Expected \"hello world\", got %q", value.UnwrapUnsafe())
		}
	})
}

func TestFlatMap_EitherAPI(t *testing.T) {
	t.Run("Right value can be extracted", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("x"), 10)

		result := FlatMap(m, TestStringKey("x"), func(v int) maybe.Maybe[int] {
			return maybe.Some(v + 5)
		})

		if result.IsLeft() {
			t.Error("Expected Right, got Left")
			return
		}

		if result.IsRight() {
			value := result.Right().UnwrapUnsafe()
			updatedValue := Get(value, TestStringKey("x"))
			if updatedValue.IsNone() || updatedValue.UnwrapUnsafe() != 15 {
				t.Error("Failed to extract Right value")
			}
		}
	})

	t.Run("Left value contains error", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := FlatMap(m, TestStringKey("missing"), func(v int) maybe.Maybe[int] {
			return maybe.Some(v * 2)
		})

		if !result.IsLeft() {
			t.Error("Expected Left, got Right")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Error("Expected error in Left value")
		}
	})
}

func TestFlatMap_ErrorHandling(t *testing.T) {
	t.Run("key not found error message", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := FlatMap(m, TestStringKey("missing"), func(v int) maybe.Maybe[int] {
			return maybe.Some(v)
		})

		if !result.IsLeft() {
			t.Fatal("Expected error")
		}

		receivedErr := result.Left().UnwrapUnsafe()
		if receivedErr == nil {
			t.Fatal("Expected error")
		}

		if receivedErr.Error() != "key not found" {
			t.Errorf("Expected 'key not found', got %q", receivedErr.Error())
		}
	})

	t.Run("function returned none error message", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := FlatMap(m, TestStringKey("foo"), func(v int) maybe.Maybe[int] {
			return maybe.None[int]()
		})

		if !result.IsLeft() {
			t.Fatal("Expected error")
		}

		receivedErr := result.Left().UnwrapUnsafe()
		if receivedErr == nil {
			t.Fatal("Expected error")
		}

		if receivedErr.Error() != "function returned none" {
			t.Errorf("Expected 'function returned none', got %q", receivedErr.Error())
		}
	})
}

func TestFlatMap_MaybeIntegration(t *testing.T) {
	t.Run("maybe.FlatMap is used correctly", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("test"), 5)

		// Test that the maybe.FlatMap integration works
		result := FlatMap(m, TestStringKey("test"), func(v int) maybe.Maybe[int] {
			// Chain multiple maybe operations
			first := maybe.Some(v * 2)
			return maybe.FlatMap(first, func(x int) maybe.Maybe[int] {
				return maybe.Some(x + 1)
			})
		})

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Errorf("Expected success, got error: %v", err)
			return
		}

		updatedMap := result.Right().UnwrapUnsafe()
		value := Get(updatedMap, TestStringKey("test"))
		if value.IsNone() {
			t.Error("Expected value")
			return
		}

		// 5 * 2 + 1 = 11
		if value.UnwrapUnsafe() != 11 {
			t.Errorf("Expected 11, got %d", value.UnwrapUnsafe())
		}
	})
}
