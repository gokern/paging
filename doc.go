// Package paging turns a raw list request (limit, page, sort) into a validated
// [Pager] and exposes it to SQL repositories and to response metadata.
//
// A [Rules] value is a collection's closed vocabulary: the page-size bounds
// and the sort fields a client may ask for. [Rules.MustValid] refuses an
// unusable vocabulary at startup, and [Rules.New] resolves a request against
// it. [NewSpec] binds a [Rules] to a service sentinel and a subject noun so
// that every refusal of one collection reads and classifies the same way.
//
// # Clamp and reject
//
// Out-of-range limit and page values are clamped by default: a missing or
// non-positive limit becomes the default, a limit above the maximum becomes
// the maximum, and a non-positive page becomes page 1. Pass [Reject] to
// [Rules.New] or [Spec.Build] to refuse them instead; the choice is made per
// call and never inferred. An unknown sort field is always refused.
//
// # Sort syntax
//
// A sort value is a field name with an optional leading "-" for descending
// order ("created_at", "-created_at"). An empty value means "the default
// order". A bare "-" names no field and is refused by [SortField.Validate]
// before any default is applied, so it never silently turns into the default.
//
// # SQL
//
// [Pager.ToPagerSQL] returns the repository-facing view. Its OrderBy method
// takes the unique tiebreak columns of the query, so LIMIT/OFFSET pages stay
// deterministic. Page depth is not bounded: an absurd page produces a
// saturated OFFSET that answers with an empty page.
package paging
