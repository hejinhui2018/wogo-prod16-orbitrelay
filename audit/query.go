package audit

import (
	"orbitrelay/event"
	"orbitrelay/pagination"
	"sort"
)

type Query struct {
	Aggregate, Type string
	After           uint64
	Limit           int
}
type Result struct {
	Events []event.Record `json:"events"`
	Next   uint64         `json:"next"`
}

func QueryEvents(rs []event.Record, q Query) Result {
	x := make([]event.Record, 0)
	for _, r := range rs {
		if r.Seq <= q.After || (q.Aggregate != "" && r.AggregateID != q.Aggregate) || (q.Type != "" && r.Type != q.Type) {
			continue
		}
		x = append(x, r)
	}
	sort.Slice(x, func(i, j int) bool { return x[i].Seq < x[j].Seq })
	page, next := pagination.Page(x, 0, q.Limit)
	n := uint64(0)
	if next >= 0 && next < len(x) {
		n = x[next].Seq
	}
	return Result{page, n}
}
func Types(rs []event.Record) map[string]int {
	m := map[string]int{}
	for _, r := range rs {
		m[r.Type]++
	}
	return m
}
func Aggregates(rs []event.Record) []string {
	m := map[string]bool{}
	for _, r := range rs {
		m[r.AggregateID] = true
	}
	o := []string{}
	for k := range m {
		o = append(o, k)
	}
	sort.Strings(o)
	return o
}
