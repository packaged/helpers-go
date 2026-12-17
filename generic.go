package helpers

// Ref returns a pointer to a copy of in.
//
// Deprecated: use the builtin new, which accepts a value since Go 1.26:
// new(in).
//
//go:fix inline
func Ref[T any](in T) *T {
	// Keep &in: go fix only rewrites Ref(x), with an inferred type, to new(x) in
	// callers when the body has this form. Running go fix here changes it to
	// new(in), so revert that.
	return &in
}

func Deref[T comparable](in *T) T {
	if in == nil {
		var empty T
		return empty
	}
	return *in
}

func Overlaps[T comparable](a, b []T) bool {
	for _, aa := range a {
		for _, bb := range b {
			if aa == bb {
				return true
			}
		}
	}
	return false
}

// If A generic ternary function which returns vtrue if cond is true, otherwise it returns vfalse.
func If[T any](cond bool, vtrue, vfalse T) T {
	if cond {
		return vtrue
	}
	return vfalse
}
