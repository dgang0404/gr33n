package main

import (
	"strconv"
	"strings"
)

// jwtQueryTokenAllowed lists routes where ?token= is accepted because the
// browser client cannot set Authorization (EventSource SSE).
func jwtQueryTokenAllowed(path string) bool {
	parts := strings.Split(path, "/")
	if len(parts) != 5 || parts[0] != "" || parts[1] != "farms" || parts[3] != "sensors" || parts[4] != "stream" {
		return false
	}
	farmID, err := strconv.ParseInt(parts[2], 10, 64)
	return err == nil && farmID > 0
}
