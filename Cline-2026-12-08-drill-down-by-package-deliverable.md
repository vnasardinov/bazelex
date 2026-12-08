Everything is green and Gazelle confirms the BUILD files are consistent.
Here’s the summary.

## What I built

You picked **expand-in-place with a breadcrumb**, so that’s what landed.
The feature is a new `by=top` mode on the existing `/graph` page — it’s
additive, so the package and component (`by=scc`) views are untouched.

### How it works

The key idea is that a package name is a path, so “quotient by top-level
package” is just the first level of the **package prefix tree**, and
drilling down is descending one directory level. I modelled that as
`quotient.Expanded` (a set of opened prefixes):

- `Expanded.Partition(name)` collapses each package into the shallowest
  prefix above it that isn’t open, so opening `a` splits the `a` group
  one level further down while everything below stays whole. Handing it
  to the existing `quotient.Collapse` gives the current partial
  quotient.
- The existing package graph’s edge weight is already “number of
  rule-to-rule dependencies”, so the collapsed edge weight **is** “how
  many edges of the original graph this quotiented edge represents” —
  for free. It’s rendered as line width + hover count, exactly like the
  package view.
- Node labels carry the package count (`tensorflow (832)`,
  `buildifier (5)`), groups get a double border, open groups are filled
  yellow, and the whole quotient is recomputed from the package graph
  per request — **no schema or database changes**.

### Your collapse question

The reverse operation is the **breadcrumb of open prefixes** above the
drawing: `top · buildifier ✕ · buildifier/config ✕`. Because the open
set is downward-closed, closing a prefix means “remove it and everything
under it”, which merges its subpackages back into the group above in one
click — and it always works. I also got the “click the parent to put the
children back” affordance for free in the common case: when the prefix
is itself a package (buildtools’ `edit`, `warn`, `buildifier`), the
parent node survives the expansion as a singleton, so clicking it
toggles back. That sugar fails when the directory has no BUILD
(TensorFlow’s `third_party`), which is exactly why the breadcrumb is the
canonical mechanism.

### Validation

`bazel test //...` — 5/5 pass. Live against your samples:

- **buildtools** (32 packages): 23 top-level groups; opening
  `buildifier` reveals `config/internal/npm/utils` with cross-links like
  `buildifier/utils -> warn (3): 1 dependencies`; breadcrumb collapse
  links verified.
- **TensorFlow** (1,027 packages): top level is 4 groups (`//`,
  `ci (1)`, `tensorflow (832)`, `third_party (193)`) with one edge
  `tensorflow -> third_party: 1515 dependencies`; opening `tensorflow`
  splits it into 14 groups with counts and aggregated edges
  (`tensorflow/python (151) -> tensorflow/core (204): 1595 dependencies`)
  — a huge readability win over the 1,000-node hairball. The `ci (1)`
  case also exercises a group whose prefix isn’t a package.
- Node cap stressed at 60 groups: the page shows “Showing the 60 groups
  closest to the top level; close a prefix to see the rest” and still
  renders in ~3.7s.

## Files changed

- `internal/quotient/prefix.go` + `prefix_test.go` (new): `Prefix`,
  `Prefixes`, `Expanded{Partition, Close, Without}` — pure and
  unit-tested.
- `internal/ui/graph.go`, `graph.html`: the `by=top` mode, `expand` URL
  state, breadcrumb, node labels/borders, downloads
  (`graph-top.dot`/`.svg`), and the truncation notice. `dot()` gained
  `groups`/`open`/`tip` and now omits the URL on non-clickable nodes.
- `internal/ui/graph_test.go`: `topDB` fixture +
  `TestGraphTopPage/DOT/Crumbs/Downloads`.
- Docs: `README.md`, `docs/graph-rendering.md`, `CLAUDE.md`, `TODO.md`,
  and a discovery link on `index.html`.

## Decisions worth your input later

- **Click semantics**: in `by=top` a node click opens/closes; the old
  re-center is intentionally dropped (the whole frontier is drawn). Leaf
  packages have nothing to open, so they’re not links — I considered
  linking them to the package view but kept it in-mode.
- **Cap policy**: I truncate the deepest groups first with a notice,
  rather than refuse, so you always see something; a smarter “you just
  opened X, keep it” rule is a small change if the truncation ever
  bites.
- I did **not** write a `top` quotient into the database, since the
  drill-down state is per-request. If you want SQL/Datalog to read the
  top-level grouping too, that’s a separate `graphdb` change.
