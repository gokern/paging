# Changelog

Notable changes to `paging`. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

Initial public version.

### Added

- `Rules[T]` with `MustValid`, `New`, `Default` and `AllowedOrderAsString`:
  the closed vocabulary of one collection (page-size bounds, allowed sort
  fields, default order) and its resolution of a raw request into a `Pager[T]`.
- `Pager[T]` with unexported fields, and its two views: `PagerSQL` for
  repositories and `PagerParams` for response metadata.
- `PagerSQL.OrderBy(tiebreak ...string)` formats `ORDER BY` columns with the
  tiebreak columns carrying the primary direction, and `Asc`/`Desc`.
- `Spec[T]`, `NewSpec` and `Spec.Build`: a collection's rules bound to the
  sentinel and noun its refusals use.
- `Reject()`: a per-call option that refuses an out-of-range limit or page
  (`ErrInvalidLimit`, `ErrInvalidPage`) instead of clamping it. Clamping is the
  default.
- `SortField`, `ParseSortField`, `TotalPages`.

### Behaviour

- A bare direction (`"-"`) is refused by `SortField.Validate`, which runs
  before the default order is applied; it is never read as "default,
  descending".
- `Rules.MustValid` panics on an `AllowedOrder` that contains the empty
  string.
- The zero `Pager` is invalid; `ToPagerSQL` and `ToPagerParams` panic on it
  instead of producing `LIMIT 0`.
- `Pager.Offset` saturates at `MaxInt64`; page depth is not bounded.
- `TotalPages(total int64, limit uint64) int` returns at least 1.
- `ErrInvalidOrderBy` reads `"paging: invalid order field"`. Every returned
  error is wrapped with `werr`.
- `NewSpec` takes its page-size bounds from `Rules` rather than fixed
  constants.
