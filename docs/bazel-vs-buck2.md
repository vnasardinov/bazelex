# Gemini’s Comparison of Bazel and Buck2

Setting aside implementation languages, **Bazel** and **Buck2** share
the same core lineage—hermetic, reproducible builds driven by Starlark
and dependency graphs—but they diverge sharply in **graph execution
model, rule expressiveness, output layout, remote execution posture, and
ecosystem maturity**.

## Core Architectural Differences

-   **Phased vs. Unphased Computation:** Bazel traditionally executes in
    distinct phases (loading/evaluating targets, analyzing
    configurations/actions, then executing actions). Buck2 is
    **unphased** and built on its **DICE** incremental computation
    engine, treating target resolution, analysis, and action execution
    as nodes in a single unified dependency graph. This allows
    finer-grained incremental invalidation and greater overlap between
    stages.

-   **Static vs. Dynamic Graph Expressiveness:** While both rely mostly
    on static dependency declarations, Buck2 exposes dynamic
    capabilities directly to rule authors on top of its graph:

-   **Dynamic dependencies:** Rules can generate or inspect an
    intermediate artifact before deciding what subsequent dependencies
    and actions to materialize (useful for languages with import-driven
    graphs or distributed ThinLTO).

-   **Anonymous targets:** Rules can synthesize targets on the fly
    without user-facing names so unrelated targets can share
    deduplicated build work.

-   **Transitive Sets vs. Depsets:** Both use set-like structures to
    avoid exponential memory growth when propagating transitive
    metadata. Buck2’s **transitive sets** are wired directly into the
    build graph itself rather than acting solely as a Starlark
    value/memory optimization, shrinking graph overhead.

-   **Language-Agnostic Core:** Buck2 keeps its core engine strictly
    decoupled from language-specific logic. Capabilities such as **dep
    files** (declaring unused inputs so changes to them do not
    invalidate builds) and **incremental actions** (short-circuiting
    repeat work inside an action) are first-class primitives available
    to all rules rather than special built-in hooks reserved for core
    languages.

------------------------------------------------------------------------

## Side-by-Side Comparison

| Dimension                     | Bazel                                                                              | Buck2                                                                                   |
|-------------------------------|------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|
| **Execution Model**           | Phased graph (loading → analysis → execution)                                      | Unphased single graph via DICE                                                          |
| **Dynamic Graph Features**    | Primarily static dependency graphs with configuration transitions                  | Supports **dynamic dependencies** and **anonymous targets**                             |
| **Remote Execution Posture**  | Pioneer and de facto standard of **REAPI** across many third-party backends        | Designed **remote-execution-first**; REAPI-compatible, but richest in Meta-scale setups |
| **Build Output Layout**       | Uses convenience symlinks (`bazel-out/`, etc.) pointing to an external output base | Writes directly under `buck-out/` with configuration hashes baked into paths            |
| **Build Files & Conventions** | `BUILD` / `BUILD.bazel`, `//visibility:public`, `data` attribute                   | `BUCK` (configurable), `visibility = ["PUBLIC"]`, `resources` attribute                 |
| **Ecosystem & Maturity**      | Broadest language rulesets, tooling, docs, and multi-org battle testing            | Newer external ecosystem; high internal polish at Meta, smaller community footprint     |

------------------------------------------------------------------------

## Execution, Outputs, and Developer Ergonomics

-   **Remote Execution First:** Buck2 treats local execution essentially
    as a special case of remote execution, precomputing structures like
    directory hashes with remote dispatch in mind. Bazel helped
    establish the open **Remote Execution API (REAPI)** ecosystem,
    giving organizations wide choice among open-source and commercial
    remote workers and caches.
-   **Output Paths and Symlinks:** Bazel creates convenience symlinks in
    the workspace root (such as `bazel-out`) that point to artifacts
    stored elsewhere. Buck2 places outputs under `buck-out/` with
    configuration hashes embedded directly in the path structure, which
    helps avoid collisions across multi-configuration builds.
-   **Terminal UI and Diagnostics:** Buck2 places heavy emphasis on
    modern terminal UI rendering, structured progress reporting, and
    clearer Starlark/build error formatting.

## Practical Trade-Offs

-   **Choose Bazel** when you want an established cross-industry
    standard, broad polyglot ruleset coverage out of the box, extensive
    third-party REAPI tooling, and deep community documentation.
-   **Choose Buck2** when you want its unphased DICE engine, dynamic
    rule primitives, or tight alignment with Meta-style workflows—while
    accounting for a smaller external ecosystem and fewer off-the-shelf
    community integrations.

# See also

-   [The Build System Wars — Bazel, Buck2, Pants, and Whether Your
    Monorepo Actually Needs
    One](https://tianpan.co/forum/t/the-build-system-wars-bazel-buck2-pants-and-whether-your-monorepo-actually-needs-one/615),
    Feb 12, 2026
-   [Bazel vs Buck2 vs Pants: Choosing the Right Build System in
    2026](https://www.hermetiq.com/blog/bazel-vs-buck2-vs-pants), Feb
    20, 2026
