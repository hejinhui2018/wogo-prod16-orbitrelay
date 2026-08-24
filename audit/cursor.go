package audit

import "orbitrelay/event"

// Cursor returns the highest sequence in a result set.
func Cursor(rs []event.Record) uint64 {
	if len(rs) == 0 {
		return 0
	}
	return rs[len(rs)-1].Seq
}
