package paging_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gokern/paging"
)

type orderBy string

const (
	sortAmount     = "amount"
	sortAmountDesc = "-amount"
)

const (
	orderByCreatedAt orderBy = "created_at"
	orderByAmount    orderBy = "amount"
)

func testRules() paging.Rules[orderBy] {
	return paging.Rules[orderBy]{
		MaxLimit:     100,
		DefaultLimit: 50,
		DefaultOrder: orderByCreatedAt,
		AllowedOrder: []orderBy{orderByCreatedAt, orderByAmount},
	}
}

func TestRules_MustValid(t *testing.T) {
	t.Parallel()

	t.Run("valid rules return themselves", func(t *testing.T) {
		t.Parallel()

		rules := testRules()
		require.Equal(t, rules, rules.MustValid())
	})

	unsafe := map[string]paging.Rules[orderBy]{
		"empty AllowedOrder": {MaxLimit: 100, DefaultLimit: 50, DefaultOrder: orderByCreatedAt},
		"DefaultOrder not in AllowedOrder": {
			MaxLimit:     100,
			DefaultLimit: 50,
			DefaultOrder: "unknown",
			AllowedOrder: []orderBy{orderByCreatedAt},
		},
		"empty field is allowed": {
			MaxLimit: 100, DefaultLimit: 50, DefaultOrder: "", AllowedOrder: []orderBy{""},
		},
		"empty field beside real ones": {
			MaxLimit: 100, DefaultLimit: 50, DefaultOrder: orderByCreatedAt,
			AllowedOrder: []orderBy{orderByCreatedAt, ""},
		},
		"zero DefaultLimit": {
			MaxLimit:     100,
			DefaultOrder: orderByCreatedAt,
			AllowedOrder: []orderBy{orderByCreatedAt},
		},
		"zero MaxLimit: there is no unlimited mode": {
			DefaultLimit: 50,
			DefaultOrder: orderByCreatedAt,
			AllowedOrder: []orderBy{orderByCreatedAt},
		},
		"DefaultLimit above MaxLimit: the swapped-constants bug": {
			MaxLimit: 30, DefaultLimit: 100, DefaultOrder: orderByCreatedAt,
			AllowedOrder: []orderBy{orderByCreatedAt},
		},
	}
	for name, rules := range unsafe {
		t.Run(name+" panics", func(t *testing.T) {
			t.Parallel()

			require.Panics(t, func() { rules.MustValid() })
		})
	}
}

func TestRules_Default(t *testing.T) {
	t.Parallel()

	pager := testRules().MustValid().Default()

	require.Equal(t, uint64(50), pager.Limit())
	require.Equal(t, uint64(1), pager.Page())
	require.Equal(t, uint64(0), pager.Offset())
	require.Equal(t, orderByCreatedAt, pager.OrderBy())
	require.False(t, pager.OrderDesc())
	require.Equal(t, "created_at ASC", pager.ToPagerSQL().OrderBy())
}

func TestRules_AllowedOrderAsString(t *testing.T) {
	t.Parallel()

	// The string is shipped to clients inside refusals: its format is
	// contract, not cosmetics.
	require.Equal(t, "created_at, amount", testRules().AllowedOrderAsString())
}

func TestRules_New(t *testing.T) {
	t.Parallel()

	t.Run("empty orderBy falls back to default", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(10, 1, "", true)

		require.NoError(t, err)
		require.Equal(t, orderByCreatedAt, pager.OrderBy())
		require.True(t, pager.OrderDesc())
	})

	t.Run("disallowed orderBy is rejected", func(t *testing.T) {
		t.Parallel()

		_, err := testRules().New(10, 1, "not_allowed", false)

		require.ErrorIs(t, err, paging.ErrInvalidOrderBy)
	})

	t.Run("non-positive limit and page fall back to defaults", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(0, 0, "", false)
		require.NoError(t, err)
		require.Equal(t, uint64(50), pager.Limit())
		require.Equal(t, uint64(1), pager.Page())

		pager, err = testRules().New(-5, -5, "", false)
		require.NoError(t, err)
		require.Equal(t, uint64(50), pager.Limit())
		require.Equal(t, uint64(1), pager.Page())
	})

	t.Run("limit exactly at max passes unclamped", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(100, 1, "", false)

		require.NoError(t, err)
		require.Equal(t, uint64(100), pager.Limit())
	})

	t.Run("limit above max is capped", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(1000, 1, string(orderByAmount), false)

		require.NoError(t, err)
		require.Equal(t, uint64(100), pager.Limit())
		require.Equal(t, orderByAmount, pager.OrderBy())
	})
}

func TestRules_New_Reject(t *testing.T) {
	t.Parallel()

	t.Run("a limit above max is refused", func(t *testing.T) {
		t.Parallel()

		_, err := testRules().New(101, 1, "", false, paging.Reject())

		require.ErrorIs(t, err, paging.ErrInvalidLimit)
	})

	t.Run("a negative limit is refused", func(t *testing.T) {
		t.Parallel()

		_, err := testRules().New(-1, 1, "", false, paging.Reject())

		require.ErrorIs(t, err, paging.ErrInvalidLimit)
	})

	t.Run("a negative page is refused", func(t *testing.T) {
		t.Parallel()

		_, err := testRules().New(10, -1, "", false, paging.Reject())

		require.ErrorIs(t, err, paging.ErrInvalidPage)
	})

	t.Run("zero still means absent", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(0, 0, "", false, paging.Reject())

		require.NoError(t, err)
		require.Equal(t, uint64(50), pager.Limit())
		require.Equal(t, uint64(1), pager.Page())
	})

	t.Run("the bound itself is accepted", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(100, 7, "", false, paging.Reject())

		require.NoError(t, err)
		require.Equal(t, uint64(100), pager.Limit())
		require.Equal(t, uint64(7), pager.Page())
	})

	t.Run("an unknown order is still refused", func(t *testing.T) {
		t.Parallel()

		_, err := testRules().New(10, 1, "nope", false, paging.Reject())

		require.ErrorIs(t, err, paging.ErrInvalidOrderBy)
	})
}

func TestPager_Offset(t *testing.T) {
	t.Parallel()

	t.Run("page 1 has zero offset", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(10, 1, "", false)
		require.NoError(t, err)
		require.Equal(t, uint64(0), pager.Offset())
	})

	t.Run("page 3 offsets by 2*limit", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(10, 3, "", false)
		require.NoError(t, err)
		require.Equal(t, uint64(20), pager.Offset())
	})

	t.Run("an absurd page saturates instead of wrapping", func(t *testing.T) {
		t.Parallel()

		// Unchecked, page*limit wraps modulo 2^64 into a small offset and the
		// "page" would read real rows from an arbitrary position.
		for _, page := range []int{math.MaxInt, math.MaxInt64} {
			pager, err := testRules().New(100, page, "", false)
			require.NoError(t, err)
			require.Equal(t, uint64(math.MaxInt64), pager.Offset())
		}
	})

	t.Run("a product past bigint without a 64-bit overflow saturates", func(t *testing.T) {
		t.Parallel()

		// (2^62+1-1)*3 = 3*2^62 fits in 64 bits but exceeds MaxInt64.
		pager, err := testRules().New(3, 1<<62+1, "", false)
		require.NoError(t, err)
		require.Equal(t, uint64(math.MaxInt64), pager.Offset())
	})
}

func TestPager_ZeroIsInvalid(t *testing.T) {
	t.Parallel()

	var zero paging.Pager[orderBy]

	require.PanicsWithValue(
		t,
		"paging: the zero Pager is invalid; build it with Rules.New, Rules.Default or Spec.Build",
		func() { zero.ToPagerSQL().OrderBy("id") },
	)
	require.Panics(t, func() { zero.ToPagerParams() })
}

func TestPager_ToPagerSQL(t *testing.T) {
	t.Parallel()

	pager, err := testRules().New(10, 2, string(orderByAmount), true)
	require.NoError(t, err)

	sql := pager.ToPagerSQL()

	require.Equal(t, uint64(10), sql.Limit())
	require.Equal(t, uint64(10), sql.Offset())
	require.Equal(t, "amount DESC", sql.OrderBy())
	require.True(t, sql.Desc())
	require.False(t, sql.Asc())
}

func TestPagerSQL_OrderByTiebreak(t *testing.T) {
	t.Parallel()

	t.Run("tiebreak columns carry the primary direction", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(10, 1, string(orderByAmount), true)
		require.NoError(t, err)
		require.Equal(t, "amount DESC, invoices.id DESC", pager.ToPagerSQL().OrderBy("invoices.id"))
	})

	t.Run("ascending direction applies to every column", func(t *testing.T) {
		t.Parallel()

		pager, err := testRules().New(10, 1, string(orderByAmount), false)
		require.NoError(t, err)
		require.Equal(
			t,
			"amount ASC, invoices.id ASC, invoices.seq ASC",
			pager.ToPagerSQL().OrderBy("invoices.id", "invoices.seq"),
		)
	})
}

func TestPager_ToPagerParams(t *testing.T) {
	t.Parallel()

	pager, err := testRules().New(10, 2, string(orderByAmount), true)
	require.NoError(t, err)

	params := pager.ToPagerParams()

	require.Equal(t, uint64(10), params.Limit())
	require.Equal(t, uint64(2), params.Page())
	require.Equal(t, "amount", params.OrderBy())
	require.True(t, params.Desc())
	require.Equal(t, 1, params.TotalPages(0))
	require.Equal(t, 10, params.TotalPages(95))
}

func TestSortField(t *testing.T) {
	t.Parallel()

	field := paging.SortField(sortAmountDesc)

	require.Equal(t, "amount", field.Field())
	require.True(t, field.Desc())
}

func TestSortField_Validate(t *testing.T) {
	t.Parallel()

	require.NoError(t, paging.SortField("").Validate())
	require.NoError(t, paging.SortField("state").Validate())
	require.NoError(t, paging.SortField("-state").Validate())
	require.ErrorIs(t, paging.SortField("-").Validate(), paging.ErrInvalidOrderBy)
}

func TestParseSortField(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		input    string
		wantName string
		wantDesc bool
	}{
		{name: "descending prefix", input: sortAmountDesc, wantName: sortAmount, wantDesc: true},
		{name: "ascending has no prefix", input: "amount", wantName: sortAmount},
		{name: "empty string", input: ""},
		{name: "bare direction names no field", input: "-", wantDesc: true},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			field, desc := paging.ParseSortField(testCase.input)

			require.Equal(t, testCase.wantName, field)
			require.Equal(t, testCase.wantDesc, desc)
		})
	}
}

func TestTotalPages(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		total int64
		limit uint64
		want  int
	}{
		{name: "exact multiple", total: 100, limit: 10, want: 10},
		{name: "rounds up", total: 95, limit: 10, want: 10},
		{name: "one past a multiple", total: 91, limit: 10, want: 10},
		{name: "under one page", total: 5, limit: 10, want: 1},
		{name: "zero total", total: 0, limit: 10, want: 1},
		{name: "negative total", total: -5, limit: 10, want: 1},
		{name: "zero limit", total: 100, limit: 0, want: 1},
		{name: "limit one at the int64 ceiling", total: math.MaxInt64, limit: 1, want: math.MaxInt},
		{name: "ceiling with a wide limit", total: math.MaxInt64, limit: math.MaxUint64, want: 1},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, testCase.want, paging.TotalPages(testCase.total, testCase.limit))
		})
	}
}
