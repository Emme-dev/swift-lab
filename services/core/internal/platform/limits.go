package platform

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// Limit is one rule and who it counts.
type Limit struct {
	Key    string
	Uses   int
	Window time.Duration
	// OnlyLoad marks a limit that may be skipped while the limiter's store is down.
	OnlyLoad bool
}

// UseLimits counts one use of each limit, and tells the caller about the one closest to being reached.
func UseLimits(w http.ResponseWriter, r *http.Request, limiter ports.Limiter, limits ...Limit) error {
	var tightest *ports.Allowance
	for _, limit := range limits {
		use := limiter.Use
		if limit.OnlyLoad {
			use = limiter.UseIfUp
		}
		left := use(r.Context(), limit.Key, limit.Uses, limit.Window)
		if left.Allowed && left.Limit == 0 {
			continue // Skipped.
		}
		if tightest == nil || tightest.Allowed && (!left.Allowed || left.Remaining < tightest.Remaining) {
			tightest = &left
		}
	}
	if tightest == nil {
		return nil
	}
	reset := Seconds(tightest.Reset)
	w.Header().Set("RateLimit-Limit", strconv.Itoa(tightest.Limit))
	w.Header().Set("RateLimit-Remaining", strconv.Itoa(tightest.Remaining))
	w.Header().Set("RateLimit-Reset", reset)
	if tightest.Allowed {
		return nil
	}
	return &Problem{
		Status: http.StatusTooManyRequests, Code: "rate_limited", RetryAfter: tightest.Reset,
		Message: "Too many attempts. Wait a little, then try again.",
	}
}

// Addresses finds the network address of a caller.
type Addresses struct{ trustForwarded bool }

// NewAddresses reads TRUST_FORWARDED_ADDRESS, which is off unless it is "true". Switch it on only when
// every request passes through our own forwarding layer. Otherwise callers could choose their address.
func NewAddresses() (Addresses, error) {
	switch value := os.Getenv("TRUST_FORWARDED_ADDRESS"); value {
	case "true":
		return Addresses{true}, nil
	case "", "false":
		return Addresses{false}, nil
	default:
		return Addresses{}, fmt.Errorf("TRUST_FORWARDED_ADDRESS must be true or false, not %q", value)
	}
}

// Of returns the address to count. Only the last forwarded address was written by our own layer. One
// customer usually has a whole /64 network of IPv6 addresses, so that counts as one.
func (a Addresses) Of(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if a.trustForwarded {
		all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if last := strings.TrimSpace(all[len(all)-1]); last != "" {
			host = last
		}
	}
	address, err := netip.ParseAddr(host)
	if err != nil {
		return "unknown"
	}
	if address = address.Unmap().WithZone(""); address.Is6() {
		return netip.PrefixFrom(address, 64).Masked().String()
	}
	return address.String()
}
