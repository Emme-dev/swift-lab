// Package ports holds the interfaces to everything outside the core.
package ports

import "time"

// Clock tells the time, so that tests can control it.
type Clock interface{ Now() time.Time }
