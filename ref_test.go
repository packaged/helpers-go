package helpers

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

type refStruct struct {
	Name string
	Next *refStruct
}

// assertRef takes Ref as a function value because go fix rewrites direct calls
// to new(x), which would leave these tests checking the builtin.
func assertRef[T any](t *testing.T, name string, ref func(T) *T, in T) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		first, second := ref(in), ref(in)
		if assert.NotNil(t, first) && assert.NotNil(t, second) {
			assert.Equal(t, in, *first)
			assert.Equal(t, in, *second)
			assert.False(t, first == second, "each call must return its own pointer")
		}
	})
}

func TestRefValues(t *testing.T) {
	assertRef(t, "int", Ref[int], 5)
	assertRef(t, "zero int", Ref[int], 0)
	assertRef(t, "max int64", Ref[int64], math.MaxInt64)
	assertRef(t, "float", Ref[float64], 1.5)
	assertRef(t, "true", Ref[bool], true)
	assertRef(t, "false", Ref[bool], false)
	assertRef(t, "string", Ref[string], "x")
	assertRef(t, "empty string", Ref[string], "")
	assertRef(t, "array", Ref[[2]int], [2]int{1, 2})
	assertRef(t, "struct", Ref[refStruct], refStruct{Name: "a", Next: &refStruct{Name: "b"}})
	assertRef(t, "zero struct", Ref[refStruct], refStruct{})
	assertRef(t, "slice", Ref[[]int], []int{1, 2})
	assertRef(t, "map", Ref[map[string]int], map[string]int{"a": 1})
	assertRef(t, "pointer", Ref[*refStruct], &refStruct{Name: "a"})
	assertRef(t, "any", Ref[any], any(3))
	assertRef(t, "error", Ref[error], errors.New("x"))
}

// A nil input gives a non-nil pointer to the nil value.
func TestRefNil(t *testing.T) {
	assertRef(t, "pointer", Ref[*int], nil)
	assertRef(t, "slice", Ref[[]int], nil)
	assertRef(t, "map", Ref[map[string]int], nil)
	assertRef(t, "chan", Ref[chan int], nil)
	assertRef(t, "any", Ref[any], nil)
	assertRef(t, "error", Ref[error], nil)

	t.Run("func", func(t *testing.T) {
		ref := Ref[func()]
		got := ref(nil)
		if assert.NotNil(t, got) {
			assert.True(t, *got == nil)
		}
	})

	t.Run("typed nil in interface keeps its type", func(t *testing.T) {
		ref := Ref[any]
		got := *ref((*int)(nil))
		assert.True(t, got != nil)
		assert.IsType(t, (*int)(nil), got)
	})
}

func TestRefCopiesInput(t *testing.T) {
	ref := Ref[int]
	in := 1
	first, second := ref(in), ref(in)

	in = 2
	assert.Equal(t, 1, *first)

	*first = 3
	assert.Equal(t, 2, in)
	assert.Equal(t, 1, *second)
}
