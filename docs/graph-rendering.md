# Rendering the package graph

Notes on how the web UI's package graph page (`/graph`) draws its picture, and
the alternatives that were considered and not taken.

## What we use

[`github.com/goccy/go-graphviz`](https://github.com/goccy/go-graphviz) (v0.2.x).
It runs Graphviz compiled to WebAssembly inside the Go process, through
[wazero](https://wazero.io), so there is no cgo and no `dot` binary to install.
The server turns the neighborhood of a package into DOT, renders it to SVG and
inlines the SVG in `graph.html`. Graphviz's `URL` attribute makes each node a
link, so the page needs no JavaScript.

Things to know:

* `MODULE.bazel` has a `go_deps.gazelle_override` for the module, like the one
  for buildtools, so gazelle doesn't try to generate proto rules for its
  checked-in generated code.
* The WASM build has no font metrics, so it estimates text widths. It knows
  Courier, Helvetica and Times, but not `monospace`. Use a known family or the
  node boxes come out too narrow for their labels.
* Layout time grows steeply with the number of edges, and edge labels count
  because each label becomes a layout node. On a sample package in a large
  workspace, 130 packages and about 1000 edges took 90 seconds (native `dot`
  took the same, so it is Graphviz and not the WASM build). With labels dropped,
  `nslimit=1` and `mclimit=0.2`, and at most 60 nodes, a page renders in about
  half a second.  Edge weights are shown as line width and a tooltip instead of
  labels.
* The component graph (`/graph?by=scc`) is drawn in topological layers: the
  condensation is acyclic, so `quotient.Layers` groups its components by longest
  path from one nothing depends on, and each layer becomes a `rank=same`
  subgraph in the DOT. Grouping by the whole condensation's layers rather than
  the drawn neighborhood's keeps a component's layer the same from every
  viewpoint, and no edge can join two nodes of one group, so the layering holds
  for the subgraph too.
* The top-level graph (`/graph?by=top`) is not layered: it is a partial quotient
  whose nodes the reader opens one path segment at a time, so it can be cyclic
  and has no natural rank. It draws the whole frontier rather than a
  neighborhood, because a frontier of groups is the picture, and it needs no
  `pkg`. It is capped at the same 60 nodes as the others, dropping the deepest
  groups first, since expanding many prefixes accumulates nodes and Graphviz's
  layout still grows with the edges. Because the cap is on nodes and the useful
  picture is small (TensorFlow's top level is four groups, its next level
  fourteen), the cap is a backstop rather than a routine limit.

## Alternatives not taken

**Shell out to `dot`.** The simplest option, and it gives the same pictures. It
adds a runtime dependency that `bazel run` can't provide, so every user would
need Graphviz installed. It is the fallback if go-graphviz stops being
maintained or a Graphviz feature it lacks is needed.

**Client-side rendering from JSON.** The server would send nodes and edges, and
the browser would draw them with [Cytoscape.js](https://js.cytoscape.org) (with
the ELK or dagre layout), [d3-graphviz](https://github.com/magjac/d3-graphviz)
or [vis-network](https://visjs.github.io/vis-network/). This gives zoom, pan and
expanding a node in place, which the server-rendered page can't. It was
rejected for now because it needs a vendored JavaScript bundle (the page has no
external dependencies) and the page would stop working without JavaScript. Worth
revisiting if the graph view needs real interactivity. Interactive layouts also
need care at the sizes this tool meets, where a force-directed layout of
hundreds of nodes is a hairball.

**A pure-Go layout library.** We know of none with layered (Sugiyama-style)
layout of the quality `dot` has, and layered layout is what dependency graphs
need. Force-directed layouts are easy to write but show no direction or
layering. Writing our own layered layout is a project in itself.

**Other renderers** such as D2 or Mermaid. D2 is a Go library, but it is aimed
at hand-written diagrams and its layout engines are either `dagre` (run through
a JavaScript runtime) or the commercial TALA or ELK. Mermaid needs a browser or
Node. Neither beats Graphviz for machine-generated dependency graphs.
