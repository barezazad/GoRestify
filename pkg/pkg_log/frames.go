package pkg_log

import (
	"runtime"
	"strconv"
	"strings"
)

const maxStackFrames = 8

// skipFramePrefixes are runtime, HTTP server, and logging frames.
// They show up on every request and hide the application call.
var skipFramePrefixes = []string{
	"runtime.",
	"runtime/",
	"testing.",
	"net/http.",
	"net/http/",
	"github.com/gin-gonic/gin.",
	"github.com/gin-gonic/gin/",
	"GoRestify/pkg/pkg_log.",
	"GoRestify/pkg/pkg_err.",
	"GoRestify/pkg/response.",
	"GoRestify/pkg/middleware.",
}

type logSource struct {
	function string
	file     string
	line     int
}

func keepFrame(function string) bool {
	if function == "" {
		return false
	}
	for _, prefix := range skipFramePrefixes {
		if strings.HasPrefix(function, prefix) {
			return false
		}
	}
	return true
}

// collectFrames returns application frames, oldest call last, capped at maxStackFrames.
// The first frame is the caller outside the logging packages.
func collectFrames() []runtime.Frame {
	var pcs [64]uintptr
	n := runtime.Callers(2, pcs[:])
	callers := runtime.CallersFrames(pcs[:n])

	frames := make([]runtime.Frame, 0, maxStackFrames)
	for {
		frame, more := callers.Next()
		if keepFrame(frame.Function) {
			frames = append(frames, frame)
			if len(frames) == maxStackFrames {
				break
			}
		}
		if !more {
			break
		}
	}
	return frames
}

func trimmedPath(path string) string {
	last := strings.LastIndexByte(path, '/')
	if last == -1 {
		return path
	}
	prev := strings.LastIndexByte(path[:last], '/')
	if prev == -1 {
		return path
	}
	return path[prev+1:]
}

func formatFrame(frame runtime.Frame) string {
	return frame.Function + " " + trimmedPath(frame.File) + ":" + strconv.Itoa(frame.Line)
}
