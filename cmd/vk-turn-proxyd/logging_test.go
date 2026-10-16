package main

import "testing"

// WireGuard's error per unsent packet: once, then counted, the count told
// with the next different error.
func TestRepeatedErrorsAreCounted(t *testing.T) {
	var r repeats
	var out []string
	for _, m := range []string{"a", "a", "a", "b", "b", "a"} {
		if s := r.next(m); s != "" {
			out = append(out, s)
		}
	}
	want := []string{"a", "(the one before 2 more times) b", "(the one before 1 more times) a"}
	if len(out) != len(want) {
		t.Fatalf("%q, want %q", out, want)
	}
	for i := range want {
		if out[i] != want[i] {
			t.Fatalf("%q, want %q", out, want)
		}
	}
}
