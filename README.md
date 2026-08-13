# yashdb

Building a database from scratch in Go — one layer at a time.

This is a learning project. The goal is to understand how a database really works
by building it from the ground up, starting at raw bytes on disk and slowly
working up the stack. The roadmap follows the structure of
[UC Berkeley's CS186](https://cs186berkeley.net/).

## Philosophy

- Build strictly bottom-up: don't move to the next layer until the current one
  is solid and tested.
- Keep each layer small and honest about its limitations, then let the next
  layer address them.

## Roadmap (CS186 order)

- [x] **Disks** — the pager: the database as an array of fixed-size pages on disk
- [ ] **Files** — records, slotted pages, and heap files (files of records)
- [ ] **B+ Trees** — an ordered, on-disk index for fast lookups
- [ ] **Buffer Management** — a shared page cache with pinning and eviction
- [ ] **Relational Algebra** — operators and iterators
- [ ] **Query Optimization**
- [ ] **Transactions & Concurrency**
- [ ] **Recovery**

## What exists today: the Pager

The `pager` package presents a single database file as an array of fixed-size
(4 KB) pages. It is the only layer that touches disk; everything above it will
work in terms of "page N" instead of raw file offsets.

```go
p, _ := pager.NewPager("yash.db")
defer p.Close()

pg, _ := p.GetPage(0)      // read page 0 (zero-filled if it doesn't exist yet)
copy(pg.Data(), []byte("hello"))
p.WritePage(0, pg)         // write it back
p.Flush()                  // fsync to make it durable
```

The pager is deliberately minimal: no in-memory cache and no dirty tracking yet.
Those belong to the Buffer Management layer later, so the pager stays a thin,
stateless translator between page numbers and bytes on disk.

## Running

```bash
go run .        # tiny demo that writes to page 0 and persists across runs
go test ./...   # run the test suite
```

## Requirements

- Go 1.26+
