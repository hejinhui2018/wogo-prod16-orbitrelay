package pagination

// Page returns a bounded slice and continuation offset.
func Page[T any](items []T, offset, limit int) ([]T, int) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 50
	}
	if offset >= len(items) {
		return []T{}, -1
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	next := -1
	if end < len(items) {
		next = end
	}
	return items[offset:end], next
}
