package pkg_log

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// requestIDs maps a goroutine id to the HTTP request id bound on it.
// A package-level string would be overwritten by concurrent requests.
var requestIDs sync.Map

// BindRequestID attaches id to logs on this goroutine.
// Call the returned function when the request finishes.
// Gin reuses goroutines, so skipping the unbind leaks the id into the next request.
func BindRequestID(id string) (unbind func()) {
	id = strings.TrimSpace(id)
	if id == "" {
		return func() {}
	}
	gid := currentGID()
	if gid == 0 {
		return func() {}
	}
	requestIDs.Store(gid, id)
	return func() { requestIDs.Delete(gid) }
}

func boundRequestID() string {
	v, ok := requestIDs.Load(currentGID())
	if !ok {
		return ""
	}
	id, _ := v.(string)
	return id
}

// currentGID parses this goroutine's id from its stack header.
// runtime has no supported goid API. The header is "goroutine 123 [running]:".
func currentGID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	b := buf[:n]
	const prefix = "goroutine "
	if len(b) <= len(prefix) || string(b[:len(prefix)]) != prefix {
		return 0
	}
	b = b[len(prefix):]
	i := 0
	for i < len(b) && b[i] >= '0' && b[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0
	}
	id, err := strconv.ParseUint(string(b[:i]), 10, 64)
	if err != nil {
		return 0
	}
	return id
}
