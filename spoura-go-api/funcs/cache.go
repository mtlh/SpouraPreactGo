package funcs

import (
	"fmt"
	"net/http"
)

// SetPublicCache marks a read-only response as cacheable in the browser and at the CDN
// edge, and allows a stale copy to be served while a fresh one is fetched. Turso can
// take hundreds of milliseconds to answer, so this is the difference between a warm
// response and a round-trip to the database for repeat visitors.
func SetPublicCache(w http.ResponseWriter, maxAgeSeconds int) {
	w.Header().Set(
		"Cache-Control",
		fmt.Sprintf(
			"public, max-age=%d, s-maxage=%d, stale-while-revalidate=%d",
			maxAgeSeconds,
			maxAgeSeconds,
			maxAgeSeconds*10,
		),
	)
}

// SetPrivateNoStore keeps user-specific responses (sessions, carts, orders) out of every
// cache. Vercel's default for functions is `public, max-age=0, must-revalidate`, which
// relies on revalidation rather than an explicit policy.
func SetPrivateNoStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
}
