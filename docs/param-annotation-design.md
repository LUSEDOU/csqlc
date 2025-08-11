# csqlc param annotation design

This document captures the current design direction for parameter annotations and mapping between SQL positional placeholders and generated code.

## Philosophy
- **Single path**: SQL uses positional `?` only. No named placeholders in SQL.
- **Metadata as source of truth**: Parameters are declared with `-- @param:` directives. No dual declaration.
- **Non-handholding**: No linting or friendly guidance. We do not attempt to detect or correct user mistakes.
- **Deterministic over helpful**: The mapping is mechanical and predictable, even if it leads to runtime/compile-time errors downstream.
- **Compiler-first feedback**: Let the language compiler and/or DB driver surface mistakes (types, arity), not this tool.

## Metadata grammar
- One or more `-- @param:` lines.
- Items are comma-separated. Multiple lines accumulate in order.
- Item forms:
  - `name [type]`
  - `name [type] * N` (repeat N times, linear expansion)
  - `name [type] @pos i1 i2 ...` (explicit positions, non-linear repeats)
- Rules:
  - You may mix `@pos` and non-`@pos` items in the same query.
  - If `@pos` is present for an item, omit `* N` for that item.
  - Order of items (after expansion and positioning) defines mapping to `?` placeholders.
  - Type must be declared at least once per unique `name`. Subsequent mentions may omit it.

## Mapping algorithm (deterministic, minimal checks)
Let `M` be the naïve count of `?` characters in the SQL string (we do not skip those inside string literals).

1) Initialize `slots` as an array of length `M`, all empty.

2) Place explicit-position items:
   - For each `@pos` item and each listed index `k` in order:
     - If `k < 0` or `k >= M`: silently drop this occurrence.
     - Else if `slots[k]` is empty: place the item at `k`.
     - Else: slide forward to the next index `j > k` where `slots[j]` is empty and place it there.
     - If no empty slot exists ahead: drop this occurrence.

3) Place inferred-position items (including `* N` expansions):
   - Traverse `slots` left-to-right and fill each empty position with the next pending occurrence.
   - If occurrences remain after all `slots` are filled: drop the extras.

4) No validation phase is performed.
   - Empty `slots` after placement are allowed. Code generation will pass fewer arguments than `?` placeholders, and the DB driver will fail at runtime.

## Type and name resolution
- The first mention of a parameter `name` that declares a `type` defines the field type.
- Later mentions with a conflicting `type` are ignored (first-type-wins).
- Mentions without an explicit `type` inherit the first declared type.

## Generated API shape
- Struct fields: unique parameter names with their first declared types (one field per name).
- Call argument list: the fully expanded, ordered list from `slots`, ignoring dropped occurrences.

## Examples

### Linear repeats without indexing
```
-- @param: query string * 2
-- @param: limit int
```
Maps to args: `query, query, limit`.

### Non-linear repeats with explicit positions
```
-- @param: repeated string @pos 0 3 8, anotherOne int
```
If SQL has `M = 10` `?`, positions 0,3,8 receive `repeated`. Remaining free positions fill left-to-right with `anotherOne` and subsequent items.

### Collisions slide forward
```
-- @param: a int @pos 2
-- @param: b int @pos 2
```
`a` takes index 2; `b` slides to the next free slot after 2.

### Out-of-range indices are dropped
```
-- @param: x int @pos 9999
```
No placement occurs; the occurrence is silently dropped.

### Over-capacity occurrences are dropped
```
-- @param: q string * 1000
```
Only the first `M` empty slots are filled; the rest are dropped.

## Notes on current repo examples (belity)
- `go/testdata/belity/service.sql` and generated `service.go` already use positional `?` with repeated params via metadata lines. This design keeps SQL unchanged and scales to repeat-heavy queries without special-casing.

## Out of scope (for now)
- Named placeholders inside SQL (e.g., `$name`). Planned only for a future breaking protocol tag.
- Position annotations inside SQL.

## Opt-in stricter mode (future)
- A future, optional mode may enforce full coverage, perform precise `?` counting, and produce diagnostics. It is not enabled by default and not part of the baseline philosophy above.
