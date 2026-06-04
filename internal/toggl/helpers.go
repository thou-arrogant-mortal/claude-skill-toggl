package toggl

import (
	"strconv"
	"strings"
)

// parseID reports whether ref is a plain positive integer and returns it.
// Used to distinguish "give me entity #123" from "give me entity named X".
func parseID(ref string) (int64, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ref, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
