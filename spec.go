package paging

import (
	"errors"

	"github.com/gokern/werr/v2"
)

// Pagination is the raw list request as a transport hands it over: a sort
// field that may carry a leading '-' for descending, and a limit and page
// that may be absent, zero or negative.
type Pagination struct {
	SortBy SortField
	Limit  int
	Page   int
}

// Spec binds one collection's rules to the sentinel its refusals wrap.
//
// Without it every service writes out the same conversion: the same
// "empty sort means the default, newest first" fallback, the same
// validate-then-resolve order and the same refusal sentence, differing only
// in a sort enum, a sentinel and a noun. The order inside [Spec.Build] is the
// part a copy gets wrong: [SortField.Validate] runs before the fallback, so a
// syntactically broken sort is refused rather than silently replaced by the
// default.
//
// Build it once per collection, at package scope: [NewSpec] panics on an
// unusable spec, so a mistake is a startup failure rather than a refusal at
// the first request.
type Spec[T ~string] struct {
	rules    Rules[T]
	fallback SortField
	subject  string
	sentinel error
}

// NewSpec fixes the rules and the sentinel every refusal of this collection
// wraps. subject is the noun the refusal names. The page-size bounds and the
// default order come from rules; an empty sort request resolves to the default
// order, descending.
//
// The sentinel travels as a parameter because this package cannot know the
// caller's error registry. A nil sentinel would make refusals unclassifiable
// by the caller's errors.Is, so it panics here, as does a missing subject or
// a rule set that fails [Rules.MustValid].
func NewSpec[T ~string](subject string, rules Rules[T], sentinel error) Spec[T] {
	if subject == "" {
		panic("paging: a spec needs the noun its refusals name")
	}

	if sentinel == nil {
		panic("paging: a spec needs the sentinel its refusals wrap")
	}

	return Spec[T]{
		rules:    rules.MustValid(),
		fallback: SortField("-" + string(rules.DefaultOrder)),
		subject:  subject,
		sentinel: sentinel,
	}
}

// Build resolves a raw request into a pager, or refuses it with this
// collection's own sentinel. Limit and page are clamped unless [Reject] is
// passed.
//
// A refusal never carries this package's own sentinels outward: they are a
// detail of how the request was resolved, while the spec's sentinel is what a
// transport maps to a status.
func (s Spec[T]) Build(request Pagination, opts ...Option) (Pager[T], error) {
	if request.SortBy.Validate() != nil {
		return Pager[T]{}, s.refuseOrder(request.SortBy.Field())
	}

	sortBy := request.SortBy
	if sortBy == "" {
		sortBy = s.fallback
	}

	pager, err := s.rules.New(request.Limit, request.Page, sortBy.Field(), sortBy.Desc(), opts...)
	switch {
	case err == nil:
		return pager, nil
	case errors.Is(err, ErrInvalidLimit):
		return Pager[T]{}, werr.Wrapf(
			s.sentinel,
			"%s limit %d is invalid; allowed: up to %d",
			s.subject,
			request.Limit,
			s.rules.MaxLimit,
		)
	case errors.Is(err, ErrInvalidPage):
		return Pager[T]{}, werr.Wrapf(
			s.sentinel, "%s page %d is invalid; it must not be negative", s.subject, request.Page,
		)
	default:
		return Pager[T]{}, s.refuseOrder(sortBy.Field())
	}
}

func (s Spec[T]) refuseOrder(field string) error {
	return werr.Wrapf(
		s.sentinel,
		"%s sort field %q is invalid; allowed: %s",
		s.subject,
		field,
		s.rules.AllowedOrderAsString(),
	)
}
