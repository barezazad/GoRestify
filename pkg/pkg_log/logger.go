package pkg_log

import (
	"encoding/json"
	"fmt"

	"github.com/sirupsen/logrus"
)

// Debug print struct with details with logrus ability
func Debug(objs ...interface{}) {
	for _, v := range objs {
		parts := make(map[string]interface{}, 2)
		parts["type"] = fmt.Sprintf("%T", v)
		parts["value"] = v
		dataInJSON, _ := json.Marshal(parts)

		logger.Debug(string(dataInJSON))
	}
}

// CheckError print all errors which happened inside the services, mainly they just have
// an error and a message
func CheckError(err error, message string, data ...interface{}) {
	if err != nil {
		LogError(err, message, data...)
	}
}

// LogError records an unexpected failure with source and a short stack.
func LogError(err error, message string, data ...interface{}) {
	emit(message, err, true, data...)
}

// LogHandled records a client or validation failure with source and no stack.
func LogHandled(err error, message string, data ...interface{}) {
	emit(message, err, false, data...)
}

func emit(message string, err error, withStack bool, data ...interface{}) {
	if logger == nil {
		return
	}

	fields := logrus.Fields{}
	frames := collectFrames()
	if len(frames) > 0 {
		frame := frames[0]
		fields["source"] = logrus.Fields{
			"function": frame.Function,
			"file":     trimmedPath(frame.File),
			"line":     frame.Line,
		}
	}
	if err != nil && err.Error() != message {
		fields["err"] = err.Error()
	}
	if withStack && len(frames) > 0 {
		lines := make([]string, len(frames))
		for i, frame := range frames {
			lines[i] = formatFrame(frame)
		}
		fields["stack"] = lines
	}
	if len(data) > 0 {
		fields["data"] = fmt.Sprintf("%+v", data)
	}
	if id := boundRequestID(); id != "" {
		fields["request_id"] = id
	}

	logger.WithFields(fields).Error(message)
}

// CheckInfo record the info
func CheckInfo(err error, message string, data ...interface{}) {
	if err != nil {
		logger.WithFields(logrus.Fields{
			"err": err.Error(),
		}).Info(message)
		if data != nil {
			logger.Debug(data...)
		}
	}
}

// Info is information
func Info(data ...interface{}) {
	logger.Info(data...)
}

// Error is error
func Error(data ...interface{}) {
	logger.Error(data...)
}

// Fatal stop application
func Fatal(data ...interface{}) {
	logger.Fatal(data...)
}
