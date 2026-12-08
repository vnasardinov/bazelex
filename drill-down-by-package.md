I've now got a clear picture of the codebase and the data. Here's my analysis and proposed plan — including my take on the collapse problem you flagged.

## WDYT — my verdict

I think this is the right direction, and the good news is that **most of the machinery already exists**. The engine already reads the full package graph back from the database (`PackageGraph`, `internal/engine/quotient.go`), and `internal/quotient` already has `Graph`, `Partition`, `Collapse` and `Layers`. "Quotient by top-level package" is just `Collapse` with a partition that groups a package by its first path segment, so **no schema change is strictly required** for the graph itself.

Two data points that shape the design (I queried your samples):

| db | targets | packages | top-level (segment 1) | level-2 fan-out under the big one |
| --- | --- | --- | --- | --- |
| buildtools | 545 | 32 | 23 | small (whole tree is ~31 level-2 groups) |
| tensorflow | 61,731 | 1,027 | **4** (`tensorflow` 832, `third_party` 193, `ci` 1, root 1) | `tensorflow` → 14; `tensorflow/core` → 28; `tensorflow/lite` → … |

Two takeaways:

* buildtools is already a great size for a top-level view (23 nodes).
* TensorFlow's top level is *too coarse* (4 nodes) — but that's exactly why the drill-down is essential, not optional: level 2 under `tensorflow` is 14 groups (`core` 204, `lite` 187, `python` 151, `compiler` 147, …), and each further level has a **directory-sized fan-out (~tens), not a subtree-sized one**. So "click to reveal immediate subpackages" keeps every repaint readable in practice.

The key mental model: a package name is a path, and "top-level packages" is the **first level of the package prefix tree**. Drilling down = descending one level of that tree; "immediate subpackages" = the distinct next path segment.

## Proposed plan

**1. Model the prefix tree in `internal/quotient` (new `prefix.go`).**
A package `a/b/c` has prefix levels `a`, `a/b`, `a/b/c` (a level past the end is the package itself). The view is defined by a *downward-closed* set of expanded prefixes. The partition of a package `p` is the shallowest `prefix(p, L)` that is not expanded:

```
for L := 1; ; L++ {
    g := prefix(p, L)
    if !expanded[g] || g == p { return g }
}
```

`Collapse(pkgGraph, part)` then gives the currently-shown graph, `len(members)` gives the subpackage count per node, and — because the package graph's edge weight is already the number of rule dependencies — **the collapsed edge weight is automatically "how many edges of the original graph this quotient edge represents."** (TF shows e.g. `tensorflow/lite/testing → tensorflow/lite: 4347`.) Existing rendering already encodes weight as `penwidth` + tooltip.

**2. Add a third quotient mode `by=top` to `/graph` (additive; `by=package` and `by=scc` untouched).**
Draw the whole collapsed graph; node label `name (n)` for expandable groups (n = packages inside), a distinct border/`peripheries=2` to signal "drillable", and a leaf package drawn plain. Node `URL` → `?by=top&expand=<prefixes>`. Because Graphviz gives a node exactly one link, in this mode click = **expand**, and re-centering is dropped (or moved onto the breadcrumb). The `graphKey`/`drawingCache` gain an `expand` field.

**3. README + `docs/graph-rendering.md` + `TODO.md`** updated, and tests in `graph_test.go` / `quotient_test.go`.

## Your collapse question (the part you asked me to weigh in on)

The honest answer: since this page is **stateless and the URL is the source of truth**, the reverse operation should be a **breadcrumb of expanded prefixes** above the drawing, each chip a "collapse this prefix" link (the first chip being "top"/root). Because the expansion set is downward-closed, collapsing `a` unambiguously means "remove `a` and every `a/*`", which collapses the whole sibling group back into the parent node in one click. That always works.

There's also a nice special case that gives you the click-the-parent affordance for free: when the prefix is itself a package (buildtools' `edit`, `warn`, `buildifier` all are), **the parent node survives the expansion** — it just becomes a singleton group (`buildifier (5)` → `buildifier`), so clicking it can toggle back to collapsed. But that fails when the directory has no BUILD file: TensorFlow's `third_party` is *not* a package, so after expanding it the parent node simply disappears and there's nothing left to click. So I'd make the breadcrumb the canonical mechanism and treat parent-click-toggle as sugar where the node still exists.

## One fork I'd like you to settle before I code

The main design choice is what "clicking a node" does, since it changes the page's whole feel:


