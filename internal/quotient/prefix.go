package quotient

import "strings"

// Prefix returns the first level '/'-separated segments of a package name, or
// the whole name when it has fewer than level of them. A level below 1 counts as
// 1, and the root package ("") is its own prefix at every level. So
// Prefix("a/b/c", 2) is "a/b", and Prefix("a", 5) is "a".
func Prefix(name string, level int) string {
	if level < 1 {
		level = 1
	}
	seen := 0
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			seen++
			if seen == level {
				return name[:i]
			}
		}
	}
	return name
}

// Prefixes returns the package prefixes that contain name, from the top level
// down to name itself: Prefixes("a/b/c") is ["a", "a/b", "a/b/c"]. A package
// that is already top level gives just itself, and the root package gives [""].
func Prefixes(name string) []string {
	var prefixes []string
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			prefixes = append(prefixes, name[:i])
		}
	}
	return append(prefixes, name)
}

// Expanded is the set of package prefixes a drill-down has opened: the state
// behind a partial quotient. A package collapses into the shallowest prefix
// above it that is not open, so opening a prefix splits its group one level
// further down and leaves the packages below still whole.
type Expanded map[string]bool

// Partition returns the group a package collapses into: the shallowest of its
// prefixes that is not open, or the package itself once every prefix up to it is
// open. It is a Partition, so Collapse takes it directly.
func (e Expanded) Partition(name string) string {
	for level := 1; ; level++ {
		g := Prefix(name, level)
		if g == name || !e[g] {
			return g
		}
	}
}

// Close returns the downward-closed form of e: a prefix is kept only if every
// prefix above it is open too. A set built by opening nodes one level at a time
// is already closed, so this matters for a set read from a URL, where a
// hand-written value could name a/b without a and would otherwise have no
// effect, since the walk above a/b stops at a.
func (e Expanded) Close() Expanded {
	closed := make(Expanded, len(e))
	for name := range e {
		if !e[name] {
			continue
		}
		keep := true
		// The proper prefixes of name are its first len(prefixes)-1 entries.
		for _, p := range Prefixes(name)[:strings.Count(name, "/")] {
			if !e[p] {
				keep = false
				break
			}
		}
		if keep {
			closed[name] = true
		}
	}
	return closed
}

// Without returns e with prefix and every prefix under it removed: what closing
// prefix's node does, merging its subpackages back into the group above it. It
// does not close the result, but removing whole subtrees keeps a closed set
// closed, so callers can pass it on as is.
func (e Expanded) Without(prefix string) Expanded {
	out := make(Expanded, len(e))
	under := prefix + "/"
	for name := range e {
		if name == prefix || strings.HasPrefix(name, under) {
			continue
		}
		out[name] = true
	}
	return out
}
