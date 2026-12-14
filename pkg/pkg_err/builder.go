package pkg_err

import (
	"fmt"
	"strings"

	"GoRestify/pkg/pkg_log"
	"errors"
)

// PkgErr is main type for controlling the package
type PkgErr struct {
	err    error
	data   []interface{}
	logged bool
}

// New return an initiate of the PkgErr.
// The error is logged once, when Build is called.
func New(errStr, code string, data ...interface{}) *PkgErr {
	var pkgErr PkgErr
	err := errors.New(errStr)

	if len(code) > 2 {
		pkgErr.err = AddCode(err, code)
	} else {
		pkgErr.err = err
	}
	pkgErr.data = data

	return &pkgErr
}

// Take initiate the error wrapper.
// The error is logged once, when Build is called.
func Take(err error, code string, data ...interface{}) *PkgErr {
	var pkgErr PkgErr

	if len(code) > 2 {
		pkgErr.err = AddCode(err, code)
	} else {
		pkgErr.err = err
	}
	pkgErr.data = data

	return &pkgErr
}

// Message append a message to the error
func (p *PkgErr) Message(message string, params ...interface{}) *PkgErr {
	p.err = addMessage(p.err, message, params...)
	return p
}

// Custom is used when some value like status code and basic data needs to be appended to the error
func (p *PkgErr) Custom(custom customError) *PkgErr {
	p.err = SetCustom(p.err, custom)
	return p
}

// InvalidParam is used when want to pint to a field which caused the error
func (p *PkgErr) InvalidParam(field, reason string, params ...interface{}) *PkgErr {
	p.err = AddInvalidParam(p.err, field, reason, params...)
	return p
}

// Build returns the built error and logs it once.
// Client failures (status below 500) keep source and omit the stack.
// Unexpected failures include a short application stack.
func (p *PkgErr) Build() error {
	if p == nil {
		return nil
	}
	if !p.logged && p.err != nil {
		p.logged = true
		message := p.summary()
		if clientError(p.err) {
			pkg_log.LogHandled(p.err, message, p.data...)
		} else {
			pkg_log.LogError(p.err, message, p.data...)
		}
	}
	return p.err
}

func (p *PkgErr) summary() string {
	msg, params, ok := messageOf(p.err)
	if ok {
		return formatMessage(msg, params)
	}
	if theme, found := UniqErrorMap[GetCustom(p.err)]; found && theme.Title != "" {
		return theme.Title
	}
	return p.err.Error()
}

func messageOf(err error) (string, []interface{}, bool) {
	var msg string
	var params []interface{}
	found := false

	for err != nil {
		switch e := err.(type) {
		case *withMessage:
			if e.Msg != "" {
				msg = e.Msg
				params = e.Params
				found = true
			}
			err = e.Err
		case *withCode:
			err = e.Err
		case *withCustom:
			err = e.Err
		case *withType:
			err = e.Err
		case *withPath:
			err = e.Err
		case *withStatus:
			err = e.Err
		case *withInvalidParam:
			err = e.Err
		default:
			if u, ok := err.(interface{ Unwrap() error }); ok {
				err = u.Unwrap()
				continue
			}
			err = nil
		}
	}

	return msg, params, found
}

func formatMessage(msg string, params []interface{}) string {
	if len(params) == 0 || !strings.Contains(msg, "%") {
		return msg
	}
	return fmt.Sprintf(msg, params...)
}

func clientError(err error) bool {
	custom := GetCustom(err)
	if custom == Nil {
		return false
	}
	theme, ok := UniqErrorMap[custom]
	if !ok || theme.Status == 0 {
		return false
	}
	return theme.Status < 500
}
