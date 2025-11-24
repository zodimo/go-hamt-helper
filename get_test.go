package hamthelper

import (
	"testing"

	"github.com/raviqqe/hamt/v2"
)

func TestGet(t *testing.T) {
	t.Run("existing key", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := Get(m, TestStringKey("foo"))

		if result.IsNone() {
			t.Error("Expected Some(42), got None")
			return
		}

		value := result.UnwrapUnsafe()
		if value != 42 {
			t.Errorf("Expected 42, got %d", value)
		}
	})

	t.Run("non-existent key", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := Get(m, TestStringKey("bar"))

		if !result.IsNone() {
			t.Error("Expected None, got Some")
		}
	})

	t.Run("empty map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := Get(m, TestStringKey("foo"))

		if !result.IsNone() {
			t.Error("Expected None, got Some")
		}
	})

	t.Run("string value", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, string]()
		m = m.Insert(TestStringKey("hello"), "world")

		result := Get(m, TestStringKey("hello"))

		if result.IsNone() {
			t.Error("Expected Some(\"world\"), got None")
			return
		}

		value := result.UnwrapUnsafe()
		if value != "world" {
			t.Errorf("Expected \"world\", got %q", value)
		}
	})

	t.Run("struct value", func(t *testing.T) {
		type Person struct {
			Name string
			Age  int
		}

		m := hamt.NewMap[TestStringKey, Person]()
		m = m.Insert(TestStringKey("alice"), Person{Name: "Alice", Age: 30})

		result := Get(m, TestStringKey("alice"))

		if result.IsNone() {
			t.Error("Expected Some(Person), got None")
			return
		}

		person := result.UnwrapUnsafe()
		if person.Name != "Alice" || person.Age != 30 {
			t.Errorf("Expected Person{Name: \"Alice\", Age: 30}, got %+v", person)
		}
	})
}

func TestGet_MaybeAPI(t *testing.T) {
	t.Run("Some value can be unwrapped", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()
		m = m.Insert(TestStringKey("x"), 100)

		result := Get(m, TestStringKey("x"))

		// Test that we can safely check and unwrap
		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		if value != 100 {
			t.Errorf("Expected 100, got %d", value)
		}
	})

	t.Run("None value cannot be unwrapped", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, int]()

		result := Get(m, TestStringKey("missing"))

		if !result.IsNone() {
			t.Error("Expected None")
		}

		// Note: UnwrapUnsafe() would panic on None, so we don't test that
		// The IsNone() check is the safe way to handle this
	})
}

func TestGet_TypeErased(t *testing.T) {
	t.Run("retrieve int from interface{} map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("number"), 42)

		result := Get[interface{}](m, TestStringKey("number"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		intValue, ok := value.(int)
		if !ok {
			t.Fatalf("Expected int, got %T", value)
		}

		if intValue != 42 {
			t.Errorf("Expected 42, got %d", intValue)
		}
	})

	t.Run("retrieve string from interface{} map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("text"), "hello")

		result := Get[interface{}](m, TestStringKey("text"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		strValue, ok := value.(string)
		if !ok {
			t.Fatalf("Expected string, got %T", value)
		}

		if strValue != "hello" {
			t.Errorf("Expected \"hello\", got %q", strValue)
		}
	})

	t.Run("retrieve struct from interface{} map", func(t *testing.T) {
		type Person struct {
			Name string
			Age  int
		}

		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("person"), Person{Name: "Bob", Age: 25})

		result := Get[interface{}](m, TestStringKey("person"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		person, ok := value.(Person)
		if !ok {
			t.Fatalf("Expected Person, got %T", value)
		}

		if person.Name != "Bob" || person.Age != 25 {
			t.Errorf("Expected Person{Name: \"Bob\", Age: 25}, got %+v", person)
		}
	})

	t.Run("retrieve slice from interface{} map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("items"), []int{1, 2, 3})

		result := Get[interface{}](m, TestStringKey("items"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		slice, ok := value.([]int)
		if !ok {
			t.Fatalf("Expected []int, got %T", value)
		}

		if len(slice) != 3 || slice[0] != 1 || slice[1] != 2 || slice[2] != 3 {
			t.Errorf("Expected [1, 2, 3], got %v", slice)
		}
	})

	t.Run("retrieve map from interface{} map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("data"), map[string]int{"a": 1, "b": 2})

		result := Get[interface{}](m, TestStringKey("data"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		mapValue, ok := value.(map[string]int)
		if !ok {
			t.Fatalf("Expected map[string]int, got %T", value)
		}

		if mapValue["a"] != 1 || mapValue["b"] != 2 {
			t.Errorf("Expected map[a:1 b:2], got %v", mapValue)
		}
	})

	t.Run("heterogeneous map with multiple types", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("int"), 42)
		m = m.Insert(TestStringKey("string"), "hello")
		m = m.Insert(TestStringKey("bool"), true)
		m = m.Insert(TestStringKey("float"), 3.14)

		// Retrieve int
		intResult := Get[interface{}](m, TestStringKey("int"))
		if intResult.IsNone() {
			t.Fatal("Expected Some for int")
		}
		intVal, ok := intResult.UnwrapUnsafe().(int)
		if !ok || intVal != 42 {
			t.Errorf("Expected int 42, got %v", intVal)
		}

		// Retrieve string
		strResult := Get[interface{}](m, TestStringKey("string"))
		if strResult.IsNone() {
			t.Fatal("Expected Some for string")
		}
		strVal, ok := strResult.UnwrapUnsafe().(string)
		if !ok || strVal != "hello" {
			t.Errorf("Expected string \"hello\", got %v", strVal)
		}

		// Retrieve bool
		boolResult := Get[interface{}](m, TestStringKey("bool"))
		if boolResult.IsNone() {
			t.Fatal("Expected Some for bool")
		}
		boolVal, ok := boolResult.UnwrapUnsafe().(bool)
		if !ok || boolVal != true {
			t.Errorf("Expected bool true, got %v", boolVal)
		}

		// Retrieve float
		floatResult := Get[interface{}](m, TestStringKey("float"))
		if floatResult.IsNone() {
			t.Fatal("Expected Some for float")
		}
		floatVal, ok := floatResult.UnwrapUnsafe().(float64)
		if !ok || floatVal != 3.14 {
			t.Errorf("Expected float64 3.14, got %v", floatVal)
		}
	})

	t.Run("type assertion failure", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("value"), "not an int")

		result := Get[interface{}](m, TestStringKey("value"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		_, ok := value.(int)
		if ok {
			t.Error("Expected type assertion to fail for string as int")
		}

		// Should succeed as string
		strValue, ok := value.(string)
		if !ok || strValue != "not an int" {
			t.Errorf("Expected string \"not an int\", got %v", value)
		}
	})

	t.Run("retrieve pointer from interface{} map", func(t *testing.T) {
		x := 100
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("ptr"), &x)

		result := Get[interface{}](m, TestStringKey("ptr"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		ptr, ok := value.(*int)
		if !ok {
			t.Fatalf("Expected *int, got %T", value)
		}

		if *ptr != 100 {
			t.Errorf("Expected *int with value 100, got %d", *ptr)
		}
	})

	t.Run("retrieve nil from interface{} map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("nil"), nil)

		result := Get[interface{}](m, TestStringKey("nil"))

		if result.IsNone() {
			t.Fatal("Expected Some(nil), got None")
		}

		value := result.UnwrapUnsafe()
		if value != nil {
			t.Errorf("Expected nil, got %v", value)
		}
	})

	t.Run("using any instead of interface{}", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("number"), 42)
		m = m.Insert(TestStringKey("text"), "hello")

		// Retrieve as any
		result := Get[any](m, TestStringKey("number"))
		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()
		intVal, ok := value.(int)
		if !ok || intVal != 42 {
			t.Errorf("Expected int 42, got %v", value)
		}

		// Retrieve string as any
		strResult := Get[any](m, TestStringKey("text"))
		if strResult.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		strVal, ok := strResult.UnwrapUnsafe().(string)
		if !ok || strVal != "hello" {
			t.Errorf("Expected string \"hello\", got %v", strVal)
		}
	})

	t.Run("type assertion with concrete type", func(t *testing.T) {
		type CustomType struct {
			Value string
		}

		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("custom"), CustomType{Value: "test"})

		result := Get[interface{}](m, TestStringKey("custom"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()

		// Assert to concrete type
		custom, ok := value.(CustomType)
		if !ok {
			t.Fatalf("Expected CustomType, got %T", value)
		}
		if custom.Value != "test" {
			t.Errorf("Expected Value \"test\", got %q", custom.Value)
		}
	})

	t.Run("type assertion to wrong type returns false", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("number"), 42)

		result := Get[interface{}](m, TestStringKey("number"))

		if result.IsNone() {
			t.Fatal("Expected Some, got None")
		}

		value := result.UnwrapUnsafe()

		// Try wrong type assertion
		_, ok := value.(string)
		if ok {
			t.Error("Expected type assertion to string to fail for int value")
		}

		// Correct type assertion should succeed
		intVal, ok := value.(int)
		if !ok {
			t.Error("Expected type assertion to int to succeed")
		}
		if intVal != 42 {
			t.Errorf("Expected 42, got %d", intVal)
		}
	})
}

func TestGetTyped(t *testing.T) {
	t.Run("retrieve int from any map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("number"), 42)

		result := GetTyped[int](m, TestStringKey("number"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		value := result.Right().UnwrapUnsafe()
		if value != 42 {
			t.Errorf("Expected 42, got %d", value)
		}
	})

	t.Run("retrieve string from any map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("text"), "hello")

		result := GetTyped[string](m, TestStringKey("text"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		value := result.Right().UnwrapUnsafe()
		if value != "hello" {
			t.Errorf("Expected \"hello\", got %q", value)
		}
	})

	t.Run("retrieve struct from any map", func(t *testing.T) {
		type Person struct {
			Name string
			Age  int
		}

		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("person"), Person{Name: "Bob", Age: 25})

		result := GetTyped[Person](m, TestStringKey("person"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		person := result.Right().UnwrapUnsafe()
		if person.Name != "Bob" || person.Age != 25 {
			t.Errorf("Expected Person{Name: \"Bob\", Age: 25}, got %+v", person)
		}
	})

	t.Run("retrieve slice from any map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("items"), []int{1, 2, 3})

		result := GetTyped[[]int](m, TestStringKey("items"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		slice := result.Right().UnwrapUnsafe()
		if len(slice) != 3 || slice[0] != 1 || slice[1] != 2 || slice[2] != 3 {
			t.Errorf("Expected [1, 2, 3], got %v", slice)
		}
	})

	t.Run("retrieve map from any map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("data"), map[string]int{"a": 1, "b": 2})

		result := GetTyped[map[string]int](m, TestStringKey("data"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		mapValue := result.Right().UnwrapUnsafe()
		if mapValue["a"] != 1 || mapValue["b"] != 2 {
			t.Errorf("Expected map[a:1 b:2], got %v", mapValue)
		}
	})

	t.Run("heterogeneous map with multiple types", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("int"), 42)
		m = m.Insert(TestStringKey("string"), "hello")
		m = m.Insert(TestStringKey("bool"), true)
		m = m.Insert(TestStringKey("float"), 3.14)

		// Retrieve int
		intResult := GetTyped[int](m, TestStringKey("int"))
		if intResult.IsLeft() {
			err := intResult.Left().UnwrapUnsafe()
			t.Fatalf("Expected success for int, got error: %v", err)
		}
		intVal := intResult.Right().UnwrapUnsafe()
		if intVal != 42 {
			t.Errorf("Expected int 42, got %d", intVal)
		}

		// Retrieve string
		strResult := GetTyped[string](m, TestStringKey("string"))
		if strResult.IsLeft() {
			err := strResult.Left().UnwrapUnsafe()
			t.Fatalf("Expected success for string, got error: %v", err)
		}
		strVal := strResult.Right().UnwrapUnsafe()
		if strVal != "hello" {
			t.Errorf("Expected string \"hello\", got %q", strVal)
		}

		// Retrieve bool
		boolResult := GetTyped[bool](m, TestStringKey("bool"))
		if boolResult.IsLeft() {
			err := boolResult.Left().UnwrapUnsafe()
			t.Fatalf("Expected success for bool, got error: %v", err)
		}
		boolVal := boolResult.Right().UnwrapUnsafe()
		if boolVal != true {
			t.Errorf("Expected bool true, got %v", boolVal)
		}

		// Retrieve float
		floatResult := GetTyped[float64](m, TestStringKey("float"))
		if floatResult.IsLeft() {
			err := floatResult.Left().UnwrapUnsafe()
			t.Fatalf("Expected success for float, got error: %v", err)
		}
		floatVal := floatResult.Right().UnwrapUnsafe()
		if floatVal != 3.14 {
			t.Errorf("Expected float64 3.14, got %v", floatVal)
		}
	})

	t.Run("type assertion failure returns error", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("value"), "not an int")

		result := GetTyped[int](m, TestStringKey("value"))

		if !result.IsLeft() {
			t.Error("Expected error for wrong type, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		// Verify error message contains type information
		errMsg := err.Error()
		if errMsg == "" {
			t.Error("Expected error message, got empty string")
		}
	})

	t.Run("retrieve pointer from any map", func(t *testing.T) {
		x := 100
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("ptr"), &x)

		result := GetTyped[*int](m, TestStringKey("ptr"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		ptr := result.Right().UnwrapUnsafe()
		if *ptr != 100 {
			t.Errorf("Expected *int with value 100, got %d", *ptr)
		}
	})

	t.Run("retrieve nil from any map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("nil"), nil)

		// nil stored as any cannot be type-asserted to a specific type
		// because nil doesn't have a concrete type
		// This should return an error
		result := GetTyped[int](m, TestStringKey("nil"))

		if !result.IsLeft() {
			t.Error("Expected error for nil type assertion, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		// Verify it's a type assertion error, not "key not found"
		if err.Error() == "key not found" {
			t.Error("Expected type assertion error, got 'key not found'")
		}
	})

	t.Run("using interface{} map", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, interface{}]()
		m = m.Insert(TestStringKey("number"), 42)
		m = m.Insert(TestStringKey("text"), "hello")

		// Retrieve as int
		result := GetTyped[int](m, TestStringKey("number"))
		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		value := result.Right().UnwrapUnsafe()
		if value != 42 {
			t.Errorf("Expected int 42, got %d", value)
		}

		// Retrieve string
		strResult := GetTyped[string](m, TestStringKey("text"))
		if strResult.IsLeft() {
			err := strResult.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		strVal := strResult.Right().UnwrapUnsafe()
		if strVal != "hello" {
			t.Errorf("Expected string \"hello\", got %q", strVal)
		}
	})

	t.Run("type assertion with concrete type", func(t *testing.T) {
		type CustomType struct {
			Value string
		}

		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("custom"), CustomType{Value: "test"})

		result := GetTyped[CustomType](m, TestStringKey("custom"))

		if result.IsLeft() {
			err := result.Left().UnwrapUnsafe()
			t.Fatalf("Expected success, got error: %v", err)
		}

		custom := result.Right().UnwrapUnsafe()
		if custom.Value != "test" {
			t.Errorf("Expected Value \"test\", got %q", custom.Value)
		}
	})

	t.Run("wrong type returns error", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("number"), 42)

		result := GetTyped[string](m, TestStringKey("number"))

		if !result.IsLeft() {
			t.Error("Expected error for wrong type (int as string), got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Fatal("Expected error, got nil")
		}
	})

	t.Run("key not found returns error", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()
		m = m.Insert(TestStringKey("foo"), 42)

		result := GetTyped[int](m, TestStringKey("missing"))

		if !result.IsLeft() {
			t.Error("Expected error for missing key, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		if err.Error() != "key not found" {
			t.Errorf("Expected 'key not found', got %q", err.Error())
		}
	})

	t.Run("empty map returns error", func(t *testing.T) {
		m := hamt.NewMap[TestStringKey, any]()

		result := GetTyped[int](m, TestStringKey("any"))

		if !result.IsLeft() {
			t.Error("Expected error for empty map, got success")
			return
		}

		err := result.Left().UnwrapUnsafe()
		if err == nil {
			t.Fatal("Expected error, got nil")
		}
	})
}
