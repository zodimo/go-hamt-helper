package hamthelper

import (
	"testing"

	"github.com/raviqqe/hamt/v2"
)

func TestMap(t *testing.T) {
	t.Run("successful transformation", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := Map(m, TestStringKey("foo"), func(v int) int {
			return v * 2
		})

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Errorf("Expected success, got error: %v", err)
			return
		}

		updatedMap := result.Right().UnwrapUnsafe()
		// Verify original map is unchanged (immutability)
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

		result := Map(m, TestStringKey("bar"), func(v int) int {
			return v * 2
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

	t.Run("empty map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := Map(m, TestStringKey("foo"), func(v int) int {
			return v * 2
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

		result := Map(m, TestStringKey("greeting"), func(s string) string {
			return s + " world"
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

	t.Run("identity transformation", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := Map(m, TestStringKey("foo"), func(v int) int {
			return v
		})

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Errorf("Expected success, got error: %v", err)
			return
		}

		updatedMap := result.Right().UnwrapUnsafe()
		value := Get(updatedMap, TestStringKey("foo"))
		if value.IsNone() {
			t.Error("Expected value in updated map")
			return
		}

		if value.UnwrapUnsafe() != 42 {
			t.Errorf("Expected 42, got %d", value.UnwrapUnsafe())
		}
	})
}

func TestMap_EitherAPI(t *testing.T) {
	t.Run("Right value can be extracted", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("x"), 10)

		result := Map(m, TestStringKey("x"), func(v int) int {
			return v + 5
		})

		// Test Either API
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

		result := Map(m, TestStringKey("missing"), func(v int) int {
			return v * 2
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

func TestMap_ErrorHandling(t *testing.T) {
	t.Run("error message is correct", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := Map(m, TestStringKey("missing"), func(v int) int {
			return v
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
}
