package quotient

import (
	"slices"
	"testing"
)

func TestPrefix(t *testing.T) {
	for _, c := range []struct {
		name  string
		level int
		want  string
	}{
		{"a/b/c", 1, "a"},
		{"a/b/c", 2, "a/b"},
		{"a/b/c", 3, "a/b/c"},
		{"a/b/c", 5, "a/b/c"},
		{"a/b/c", 0, "a"},
		{"a", 1, "a"},
		{"a", 3, "a"},
		{"", 1, ""},
	} {
		if got := Prefix(c.name, c.level); got != c.want {
			t.Errorf("Prefix(%q, %d) = %q, want %q", c.name, c.level, got, c.want)
		}
	}
}

func TestPrefixes(t *testing.T) {
	for _, c := range []struct {
		name string
		want []string
	}{
		{"a/b/c", []string{"a", "a/b", "a/b/c"}},
		{"a/b", []string{"a", "a/b"}},
		{"a", []string{"a"}},
		{"", []string{""}},
	} {
		if got := Prefixes(c.name); !slices.Equal(got, c.want) {
			t.Errorf("Prefixes(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestExpandedPartition(t *testing.T) {
	for _, c := range []struct {
		name string
		open Expanded
		want string
	}{
		{"a/b/c", Expanded{}, "a"},
		{"a/b/c", Expanded{"a": true}, "a/b"},
		{"a/b/c", Expanded{"a": true, "a/b": true}, "a/b/c"},
		{"a/b", Expanded{"a": true, "a/b": true}, "a/b"},
		{"a", Expanded{"a": true}, "a"},
		{"x/y", Expanded{"a": true}, "x"},
		{"", Expanded{}, ""},
	} {
		if got := c.open.Partition(c.name); got != c.want {
			t.Errorf("Expanded%v.Partition(%q) = %q, want %q", c.open, c.name, got, c.want)
		}
	}
}

func TestExpandedClose(t *testing.T) {
	for _, c := range []struct {
		desc string
		in   Expanded
		want Expanded
	}{
		{"no prefixes", Expanded{}, Expanded{}},
		{"a top level", Expanded{"a": true}, Expanded{"a": true}},
		{"a whole path", Expanded{"a": true, "a/b": true}, Expanded{"a": true, "a/b": true}},
		{"an orphan", Expanded{"a/b": true}, Expanded{}},
		{"an orphan under an open ancestor", Expanded{"a": true, "a/b/c": true}, Expanded{"a": true}},
	} {
		got := c.in.Close()
		if len(got) != len(c.want) {
			t.Errorf("%s: Close() = %v, want %v", c.desc, got, c.want)
			continue
		}
		for name := range c.want {
			if !got[name] {
				t.Errorf("%s: Close() = %v, want %v", c.desc, got, c.want)
			}
		}
	}
}

func TestExpandedWithout(t *testing.T) {
	in := Expanded{"a": true, "a/b": true, "a/c": true, "d": true}
	want := Expanded{"a": true, "a/c": true, "d": true}
	if got := in.Without("a/b"); len(got) != len(want) || !got["a"] || !got["a/c"] || !got["d"] {
		t.Errorf("Without(a/b) = %v, want %v", got, want)
	}
	// Removing a top-level prefix takes everything under it.
	if got := in.Without("a"); len(got) != 1 || !got["d"] {
		t.Errorf("Without(a) = %v, want just d", got)
	}
}

func TestCollapseByPrefix(t *testing.T) {
	// a/x -> a/y (within one top level) and a/y -> b (across two).
	g := New()
	g.Add("a/x", "a/y", 1)
	g.Add("a/x", "a/y", 2) // parallel edges sum: weight 3
	g.Add("a/y", "b", 4)

	// Collapsed to top level, the within-a edge is dropped and a -> b holds it.
	q := Collapse(g, Expanded{}.Partition)
	if got, want := q.Nodes(), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Fatalf("Nodes() = %v, want %v", got, want)
	}
	if got, want := q.Deps("a"), []Dep{{To: "b", Weight: 4}}; !slices.Equal(got, want) {
		t.Errorf("Deps(a) = %v, want %v", got, want)
	}

	// Opening a splits its group one level down.
	q = Collapse(g, Expanded{"a": true}.Partition)
	if got, want := q.Nodes(), []string{"a/x", "a/y", "b"}; !slices.Equal(got, want) {
		t.Fatalf("Nodes() = %v, want %v", got, want)
	}
	if got, want := q.Deps("a/x"), []Dep{{To: "a/y", Weight: 3}}; !slices.Equal(got, want) {
		t.Errorf("Deps(a/x) = %v, want %v", got, want)
	}
}
