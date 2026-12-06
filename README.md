# `paging`: validated list requests for SQL repositories

[![CI](https://github.com/gokern/paging/actions/workflows/ci.yml/badge.svg)](https://github.com/gokern/paging/actions/workflows/ci.yml)
[![Lint](https://github.com/gokern/paging/actions/workflows/lint.yml/badge.svg)](https://github.com/gokern/paging/actions/workflows/lint.yml)
[![CodeQL](https://github.com/gokern/paging/actions/workflows/codeql.yml/badge.svg)](https://github.com/gokern/paging/actions/workflows/codeql.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gokern/paging.svg)](https://pkg.go.dev/github.com/gokern/paging)
[![Go Version](https://img.shields.io/github/go-mod/go-version/gokern/paging)](go.mod)
[![License](https://img.shields.io/github/license/gokern/paging)](LICENSE)

`paging` turns a raw list request (`limit`, `page`, `sort`) into a validated
`Pager`, then hands it to a repository as `LIMIT`, `OFFSET` and an `ORDER BY`
list. Each collection declares the sort fields it accepts, so a client-supplied
sort value can only ever select from that list.

## Install

```sh
go get github.com/gokern/paging
```

Requires Go 1.26+.

## Quick start

```go
type column string

const (
    createdAt column = "created_at"
    amount    column = "amount"
)

var errInvalidList = errors.New("invalid list request")

// Once per collection, at package scope: an unusable spec panics at startup.
var invoices = paging.NewSpec("invoice", paging.Rules[column]{
    MaxLimit:     100,
    DefaultLimit: 30,
    DefaultOrder: createdAt,
    AllowedOrder: []column{createdAt, amount},
}, errInvalidList)

pager, err := invoices.Build(paging.Pagination{SortBy: "-amount", Limit: 20, Page: 3})
if err != nil {
    return err // wraps errInvalidList
}

sql := pager.ToPagerSQL()
orderBy := sql.OrderBy("invoices.id") // "amount DESC, invoices.id DESC"
// ... ORDER BY <orderBy> LIMIT sql.Limit() OFFSET sql.Offset()

params := pager.ToPagerParams()
totalPages := params.TotalPages(total) // for the response body
```

## Usage

**Sort syntax.** A sort value is a field name with an optional leading `-` for
descending. An empty value means the default order; under `Spec` that is the
default field, descending. A bare `-` is refused, never read as the default.

**Clamp or reject.** By default `limit` and `page` are clamped: a missing or
non-positive limit becomes `DefaultLimit`, a limit above `MaxLimit` becomes
`MaxLimit`, a non-positive page becomes 1. Pass `paging.Reject()` to
`Rules.New` or `Spec.Build` to refuse a negative or oversized limit
(`ErrInvalidLimit`) and a negative page (`ErrInvalidPage`) instead; zero still
means absent. The choice is made per call. An unknown sort field is always
refused (`ErrInvalidOrderBy`).

**Without a `Spec`.** `Rules.New(limit, page, orderBy, desc, opts...)` does the
same resolution on already-split input and returns this package's sentinels
directly. Call `Rules.MustValid` once at startup; it refuses a zero or
inconsistent page size and an allowed list that is empty or contains `""`.

**Tiebreaks.** `PagerSQL.OrderBy(tiebreak...)` appends each tiebreak column with
the primary direction. Pass a unique column so rows with equal sort keys keep a
total order and `LIMIT`/`OFFSET` pages do not repeat or skip rows. Tiebreak
columns are written into the result verbatim: they must be program-owned
identifiers, never request input.

**Offsets.** Page depth is not bounded. `Offset` saturates at `MaxInt64`, so an
absurd page answers with an empty page instead of wrapping around to real rows.

**Zero value.** A zero `Pager` is invalid. `ToPagerSQL` and `ToPagerParams` panic
on it rather than produce `LIMIT 0`.

**Errors.** Every returned error is wrapped with
[`werr`](https://github.com/gokern/werr), so `errors.Is` finds the sentinel and
the call site is recorded. `Spec` refusals wrap only the sentinel you pass to
`NewSpec`; this package's sentinels stay internal to the resolution.

## Development

```sh
mise run check   # lint, go mod tidy -diff, go test -race, govulncheck
```

## Links

- [API reference](https://pkg.go.dev/github.com/gokern/paging)
- [Changelog](CHANGELOG.md)
- [`werr`](https://github.com/gokern/werr), the error wrapper used here

## License

[MIT](LICENSE)
