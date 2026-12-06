package paging_test

import (
	"errors"
	"fmt"

	"github.com/gokern/paging"
)

type column string

const (
	columnCreatedAt column = "created_at"
	columnAmount    column = "amount"
)

var errInvalidList = errors.New("invalid list request")

func ExampleRules_New() {
	rules := paging.Rules[column]{
		MaxLimit:     100,
		DefaultLimit: 30,
		DefaultOrder: columnCreatedAt,
		AllowedOrder: []column{columnCreatedAt, columnAmount},
	}.MustValid()

	// Limits are clamped by default: 500 becomes the maximum, page 0 page 1.
	pager, err := rules.New(500, 0, "amount", true)
	if err != nil {
		fmt.Println(err)

		return
	}

	sql := pager.ToPagerSQL()
	fmt.Println(sql.Limit(), sql.Offset(), sql.OrderBy("invoices.id"))

	// Reject is a per-call choice: the same request is now refused.
	_, err = rules.New(500, 0, "amount", true, paging.Reject())
	fmt.Println(errors.Is(err, paging.ErrInvalidLimit))

	// Output:
	// 100 0 amount DESC, invoices.id DESC
	// true
}

func ExampleSpec_Build() {
	spec := paging.NewSpec("invoice", paging.Rules[column]{
		MaxLimit:     100,
		DefaultLimit: 30,
		DefaultOrder: columnCreatedAt,
		AllowedOrder: []column{columnCreatedAt, columnAmount},
	}, errInvalidList)

	pager, err := spec.Build(paging.Pagination{Page: 3})
	if err != nil {
		fmt.Println(err)

		return
	}

	// An empty sort means the default order, newest first.
	fmt.Println(pager.OrderBy(), pager.OrderDesc(), pager.Offset())

	// A bare "-" names no field: it is refused, not replaced by the default.
	_, err = spec.Build(paging.Pagination{SortBy: "-"})
	fmt.Println(errors.Is(err, errInvalidList))

	// Output:
	// created_at true 60
	// true
}

func ExampleTotalPages() {
	fmt.Println(paging.TotalPages(95, 10), paging.TotalPages(0, 10))

	// Output: 10 1
}
