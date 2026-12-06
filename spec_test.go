package paging_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gokern/paging"
)

var errListInvalid = errors.New("the list request is not one this collection accepts")

// invalidSortError is a service's refusal: it keeps the field and the allowed set
// as data a transport can read back.
type invalidSortError struct {
	Field   string
	Allowed string
}

func (e *invalidSortError) Error() string {
	return fmt.Sprintf("sort field %q is invalid; allowed: %s", e.Field, e.Allowed)
}

func (*invalidSortError) Is(target error) bool { return target == errListInvalid }

func refuseSort(field, allowed string) error {
	return &invalidSortError{Field: field, Allowed: allowed}
}

func testRulesForSpec() paging.Rules[orderBy] {
	return paging.Rules[orderBy]{
		MaxLimit:     100,
		DefaultLimit: 30,
		DefaultOrder: orderByCreatedAt,
		AllowedOrder: []orderBy{orderByCreatedAt, orderByAmount},
	}
}

func testSpec(opts ...paging.SpecOption) paging.Spec[orderBy] {
	return paging.NewSpec(testRulesForSpec(), refuseSort, opts...)
}

func TestSpec_Build(t *testing.T) {
	t.Parallel()

	t.Run("an empty request is the default order, newest first", func(t *testing.T) {
		t.Parallel()

		pager, err := testSpec().Build(paging.Pagination{})

		require.NoError(t, err)
		require.Equal(t, orderByCreatedAt, pager.OrderBy())
		require.True(t, pager.OrderDesc())
		require.Equal(t, uint64(30), pager.Limit())
		require.Equal(t, uint64(1), pager.Page())
	})

	t.Run("AscendingDefault makes an empty sort ascending", func(t *testing.T) {
		t.Parallel()

		pager, err := testSpec(paging.AscendingDefault()).Build(paging.Pagination{})

		require.NoError(t, err)
		require.Equal(t, orderByCreatedAt, pager.OrderBy())
		require.False(t, pager.OrderDesc())
	})

	t.Run("AscendingDefault does not touch an explicit direction", func(t *testing.T) {
		t.Parallel()

		pager, err := testSpec(
			paging.AscendingDefault(),
		).Build(paging.Pagination{SortBy: "-amount"})

		require.NoError(t, err)
		require.True(t, pager.OrderDesc())
	})

	t.Run("limits come from the rules and are clamped", func(t *testing.T) {
		t.Parallel()

		pager, err := testSpec().Build(paging.Pagination{Limit: 1000, Page: 2})

		require.NoError(t, err)
		require.Equal(t, uint64(100), pager.Limit())
		require.Equal(t, uint64(100), pager.Offset())
	})

	t.Run("a requested direction and field are honored", func(t *testing.T) {
		t.Parallel()

		pager, err := testSpec().Build(paging.Pagination{SortBy: sortAmount})
		require.NoError(t, err)
		require.Equal(t, orderByAmount, pager.OrderBy())
		require.False(t, pager.OrderDesc())

		pager, err = testSpec().Build(paging.Pagination{SortBy: sortAmountDesc})
		require.NoError(t, err)
		require.True(t, pager.OrderDesc())
	})
}

func TestSpec_Build_Refusals(t *testing.T) {
	t.Parallel()

	t.Run(
		"an unknown sort field reaches the builder with field and allowed set",
		func(t *testing.T) {
			t.Parallel()

			_, err := testSpec().Build(paging.Pagination{SortBy: "-name"})

			require.ErrorIs(t, err, errListInvalid)
			require.NotErrorIs(t, err, paging.ErrInvalidOrderBy)

			var refusal *invalidSortError
			require.ErrorAs(t, err, &refusal)
			require.Equal(t, "name", refusal.Field)
			require.Equal(t, "created_at, amount", refusal.Allowed)
		},
	)

	t.Run("a bare direction is refused, not replaced by the default", func(t *testing.T) {
		t.Parallel()

		_, err := testSpec().Build(paging.Pagination{SortBy: "-"})

		require.ErrorIs(t, err, errListInvalid)
		require.NotErrorIs(t, err, paging.ErrInvalidOrderBy)
	})

	t.Run("a builder that returns nil cannot turn a refusal into success", func(t *testing.T) {
		t.Parallel()

		spec := paging.NewSpec(testRulesForSpec(), func(string, string) error { return nil })

		_, err := spec.Build(paging.Pagination{SortBy: "name"})

		require.ErrorIs(t, err, paging.ErrInvalidOrderBy)
	})
}

func TestNewSpec_PanicsOnAnUnusableSpec(t *testing.T) {
	t.Parallel()

	require.Panics(t, func() { paging.NewSpec(testRulesForSpec(), nil) })
	require.Panics(t, func() {
		paging.NewSpec(paging.Rules[orderBy]{DefaultOrder: orderByCreatedAt}, refuseSort)
	})
}
