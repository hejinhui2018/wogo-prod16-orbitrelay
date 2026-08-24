package audit

import "orbitrelay/event"

// Filter returns events for an aggregate after a sequence cursor.
func Filter(rs []event.Record, aggregate string, after uint64) []event.Record {
	out := []event.Record{}
	for _, r := range rs {
		if (aggregate == "" || r.AggregateID == aggregate) && r.Seq > after {
			out = append(out, r)
		}
	}
	return out
}
