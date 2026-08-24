package clock

import "time"

// Clock abstracts time for deterministic tests.
type Clock interface{ Now() time.Time }
type Real struct{}

// Now returns UTC wall time.
func (Real) Now() time.Time { return time.Now().UTC() }
