<!-- markdownlint-disable MD033 -->
# csqlc ‑ a suckless SQL-to-code pipeline
*“One protobuf, two binaries, zero bullshit.”*

---

## 1.  Goals

| What we want | What we do NOT want |
|--------------|---------------------|
| Raw, hand-written SQL stays untouched | ORMs, DSLs, query builders |
| Type-safe Go/Dart/OCaml/… wrappers | Reflection, runtime codegen |
| Cross-language backends | Shared libraries, package managers |
| Users patch *their* backend if they need more | Central governance, plugins |

---

## 2.  Wanted Result

```
csqlc-<backend>-read  file.sql  > catalog.binpb
csqlc-<backend>-<lang>-write < catalog.binpb > file.sql.go
```

- **Reader** turns SQL into a protobuf `Catalog`.
- **Writer** turns that protobuf into idiomatic code.
- Both binaries are single static executables.
- Nothing else is required.

---

## 3.  Boundaries

| Component | Responsibility | Forbidden |
|-----------|----------------|-----------|
| **Reader** | Parse SQL, placeholders, metadata, emit protobuf | No linting, no execution, no dialect rewrites |
| **Protocol** | `csqlc.proto` (git-tagged) | No negotiation, no JSON |
| **Writer** | Consume protobuf, spit code | No SQL parsing, no network |
| **Metadata** | Free-form `--@meta key value` | No central registry |

---

## 4.  Philosophy

1. **Protocol over implementation** – change the schema, not the tools.
2. **Compile-time only** – the pipeline ends before your program runs.
3. **Patch culture** – fork, tweak, re-compile; upstream stays tiny.
4. **One spec, many binaries** – every backend pins exactly one protocol tag.

---

## 5.  Step-by-Step Workflow

1. Write SQL
   ```sql
   --@meta go_package main
   --@name GetUser
   --@param id int
   --@field id   int64
   --@field name string
   SELECT id, name FROM users WHERE id = ?;
   ```

2. Run reader
   ```
   csqlc-go-read users.sql > users.binpb
   ```

3. Run writer
   ```
   csqlc-go-go-write < users.binpb > users.sql.go
   ```

4. `go build ./...` – compiler tells you if you lied about types.

---

## 6.  Roadmap

| Phase | Milestone | Protocol Tag | Notes |
|-------|-----------|--------------|-------|
| **v0.1** | Go reader + Go writer, positional `?` only | `v1.0.0` | MVP shipped |
| **v0.2** | Add `fields` + `--@field` overrides | `v1.1.0` | Type-safe structs |
| **v0.3** | Metadata map + `--@meta` passthrough | `v1.1.0` | Backends free to react |
| **v0.4** | Dart backend binaries | `v1.1.0` | Same protobuf |
| **v0.5** | OCaml reader (fast) for Go writer | `v1.1.0` | Mix-n-match proven |
| **v1.0** | Query-builder fragments spec | `v1.2.0` | Optional `--@frag` comments |
| **Future** | Named placeholders `$name`, dialect hints | `v2.0.0` | Breaking change, new tag |

---

## 7.  Contributing (Patch Culture)

- Fork the backend you care about.
- Bump the protobuf tag if you need new fields.
- Re-compile, ship your own binaries.
- Send PR **only** if it keeps the core protocol and binary size tiny.

---

## 8.  Repository Layout

```
csqlc/
├── proto/
│   └── csqlc.proto          # single source of truth
├── go/                      # reference backend
│   ├── cmd/csqlc-go-read/
│   └── cmd/csqlc-go-go-write/
├── dart/
├── ocaml/
└── README.md
```

---

**End of file.**
Patch, build, enjoy.
