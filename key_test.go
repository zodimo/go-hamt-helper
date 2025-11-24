package hamthelper

import (
	"testing"
)

func TestStringKey_Hash(t *testing.T) {
	t.Run("same key produces same hash", func(t *testing.T) {
		key1 := TestStringKey("test")
		key2 := TestStringKey("test")

		hash1 := key1.Hash()
		hash2 := key2.Hash()

		if hash1 != hash2 {
			t.Errorf("Expected same hash for same key, got %d != %d", hash1, hash2)
		}
	})

	t.Run("different keys produce different hashes", func(t *testing.T) {
		key1 := TestStringKey("test1")
		key2 := TestStringKey("test2")

		hash1 := key1.Hash()
		hash2 := key2.Hash()

		if hash1 == hash2 {
			t.Error("Expected different hashes for different keys")
		}
	})

	t.Run("hash is deterministic", func(t *testing.T) {
		key := TestStringKey("deterministic")

		hash1 := key.Hash()
		hash2 := key.Hash()
		hash3 := key.Hash()

		if hash1 != hash2 || hash2 != hash3 {
			t.Error("Hash should be deterministic")
		}
	})

	t.Run("empty string has hash", func(t *testing.T) {
		key := TestStringKey("")
		hash := key.Hash()

		// Just verify it doesn't panic and returns a value
		_ = hash
	})

	t.Run("long string has hash", func(t *testing.T) {
		longString := ""
		for i := 0; i < 1000; i++ {
			longString += "a"
		}
		key := TestStringKey(longString)
		hash := key.Hash()

		// Just verify it doesn't panic and returns a value
		_ = hash
	})
}

func TestStringKey_Equal(t *testing.T) {
	t.Run("same key is equal", func(t *testing.T) {
		key1 := TestStringKey("test")
		key2 := TestStringKey("test")

		if !key1.Equal(key2) {
			t.Error("Expected keys to be equal")
		}
	})

	t.Run("different keys are not equal", func(t *testing.T) {
		key1 := TestStringKey("test1")
		key2 := TestStringKey("test2")

		if key1.Equal(key2) {
			t.Error("Expected keys to not be equal")
		}
	})

	t.Run("empty strings are equal", func(t *testing.T) {
		key1 := TestStringKey("")
		key2 := TestStringKey("")

		if !key1.Equal(key2) {
			t.Error("Expected empty keys to be equal")
		}
	})

	t.Run("case sensitive", func(t *testing.T) {
		key1 := TestStringKey("Test")
		key2 := TestStringKey("test")

		if key1.Equal(key2) {
			t.Error("Expected keys to be case-sensitive")
		}
	})

	t.Run("reflexive", func(t *testing.T) {
		key := TestStringKey("test")

		if !key.Equal(key) {
			t.Error("Key should be equal to itself")
		}
	})

	t.Run("symmetric", func(t *testing.T) {
		key1 := TestStringKey("test")
		key2 := TestStringKey("test")

		if key1.Equal(key2) != key2.Equal(key1) {
			t.Error("Equality should be symmetric")
		}
	})
}

func TestStringKey_HamtEntry(t *testing.T) {
	t.Run("implements hamt.Entry interface", func(t *testing.T) {
		var _ interface {
			Hash() uint32
			Equal(TestStringKey) bool
		} = TestStringKey("test")

		// This test verifies the interface constraint is satisfied
		// The actual interface check happens at compile time via the var declaration
	})

	t.Run("can be used as HAMT key", func(t *testing.T) {
		// This is an integration test to verify StringKey works with HAMT
		key1 := TestStringKey("key1")
		key2 := TestStringKey("key2")

		// Verify they have different hashes (required for HAMT)
		if key1.Hash() == key2.Hash() {
			t.Error("Different keys should have different hashes for HAMT")
		}

		// Verify equality works correctly
		if !key1.Equal(TestStringKey("key1")) {
			t.Error("Equality check failed")
		}

		if key1.Equal(key2) {
			t.Error("Different keys should not be equal")
		}
	})
}

func TestStringKey_EdgeCases(t *testing.T) {
	t.Run("unicode characters", func(t *testing.T) {
		key1 := TestStringKey("测试")
		key2 := TestStringKey("测试")
		key3 := TestStringKey("test")

		if !key1.Equal(key2) {
			t.Error("Unicode keys should be equal")
		}

		if key1.Equal(key3) {
			t.Error("Different unicode keys should not be equal")
		}

		hash1 := key1.Hash()
		hash2 := key2.Hash()
		if hash1 != hash2 {
			t.Error("Same unicode keys should have same hash")
		}
	})

	t.Run("special characters", func(t *testing.T) {
		key1 := TestStringKey("key with spaces")
		key2 := TestStringKey("key\twith\ttabs")
		key3 := TestStringKey("key\nwith\nnewlines")

		// All should produce valid hashes
		_ = key1.Hash()
		_ = key2.Hash()
		_ = key3.Hash()

		// None should be equal
		if key1.Equal(key2) || key1.Equal(key3) || key2.Equal(key3) {
			t.Error("Keys with different special characters should not be equal")
		}
	})
}
