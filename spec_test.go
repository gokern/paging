package paging_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gokern/paging"
)

// errListInvalid stands in for one service's own list sentinel.
var errListInvalid = errors.New("the list request is not one this collection accepts")

func testSpec() paging.Spec[orderBy] {
	return paging.NewSpec("vault", paging.Rules[orderBy]{
		MaxLimit:     100,
		DefaultLimit: 30,
		DefaultOrder: orderByCreatedAt,
		AllowedOrder: []orderBy{orderByCreatedAt, orderByAmount},
	}, errListInvalid)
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

	t.Run("limits come from the rules", func(t *testing.T) {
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

	t.Run("an unknown sort field is refused with the service sentinel", func(t *testing.T) {
		t.Parallel()

		_, err := testSpec().Build(paging.Pagination{SortBy: "-name"})

		require.ErrorIs(t, err, errListInvalid)
		require.NotErrorIs(t, err, paging.ErrInvalidOrderBy)
		require.Contains(t, err.Error(), "vault")
		require.Contains(t, err.Error(), `"name"`)
		require.Contains(t, err.Error(), "created_at, amount")
	})

	t.Run("a bare direction is refused, not replaced by the default", func(t *testing.T) {
		t.Parallel()

		_, err := testSpec().Build(paging.Pagination{SortBy: "-"})

		require.ErrorIs(t, err, errListInvalid)
		require.NotErrorIs(t, err, paging.ErrInvalidOrderBy)
	})
}

func TestSpec_Build_Reject(t *testing.T) {
	t.Parallel()

	t.Run("an oversized limit is refused with the service sentinel", func(t *testing.T) {
		t.Parallel()

		_, err := testSpec().Build(paging.Pagination{Limit: 101}, paging.Reject())

		require.ErrorIs(t, err, errListInvalid)
		require.NotErrorIs(t, err, paging.ErrInvalidLimit)
		require.Contains(t, err.Error(), "101")
	})

	t.Run("a negative page is refused with the service sentinel", func(t *testing.T) {
		t.Parallel()

		_, err := testSpec().Build(paging.Pagination{Page: -2}, paging.Reject())

		require.ErrorIs(t, err, errListInvalid)
		require.NotErrorIs(t, err, paging.ErrInvalidPage)
	})

	t.Run("a valid request passes", func(t *testing.T) {
		t.Parallel()

		pager, err := testSpec().Build(paging.Pagination{SortBy: sortAmountDesc, Limit: 100, Page: 4}, paging.Reject())

		require.NoError(t, err)
		require.Equal(t, uint64(300), pager.Offset())
	})
}

// A refusal wrapping nothing is one no transport can classify, and a spec
// naming no collection yields refusals nobody can attribute: both are startup
// panics.
func TestNewSpec_PanicsOnAnUnusableSpec(t *testing.T) {
	t.Parallel()

	rules := paging.Rules[orderBy]{
		MaxLimit:     100,
		DefaultLimit: 30,
		DefaultOrder: orderByCreatedAt,
		AllowedOrder: []orderBy{orderByCreatedAt},
	}

	require.Panics(t, func() { paging.NewSpec("", rules, errListInvalid) })
	require.Panics(t, func() { paging.NewSpec("vault", rules, nil) })
	require.Panics(t, func() {
		paging.NewSpec(
			"vault",
			paging.Rules[orderBy]{DefaultOrder: orderByCreatedAt},
			errListInvalid,
		)
	})
}
