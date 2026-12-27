package domain

import "time"

const (
	maxFailures     = 10
	lockoutDuration = 15 * time.Minute
)

// IsLocked reports whether sign-in is refused for now.
func IsLocked(until *time.Time, now time.Time) bool { return until != nil && until.After(now) }

// AddFailure counts one wrong password or code. The tenth locks the account for 15 minutes. After a
// lock has ended, counting starts again.
func AddFailure(failures int16, until *time.Time, now time.Time) (int16, *time.Time, bool) {
	if until != nil && !until.After(now) {
		failures, until = 0, nil
	}
	failures++
	if failures < maxFailures {
		return failures, until, false
	}
	end := now.Add(lockoutDuration)
	return failures, &end, true
}
