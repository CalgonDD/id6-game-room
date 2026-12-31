package main

// Every failure reaches the page as a code (its plain texts are p_<code> in web/i18n) plus the details that fill the
// blanks; the technical text stays in Result / Error, under "Technical details".

import (
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/crypto/ssh"
)

type problem struct {
	code string // "" only adds details to the problem it wraps
	vars map[string]string
	err  error
}

func (p *problem) Error() string { return p.err.Error() }
func (p *problem) Unwrap() error { return p.err }

// because marks err with its code; details are name, value pairs.
func because(code string, err error, details ...string) error {
	return &problem{code, vars(details...), err}
}

func vars(details ...string) map[string]string {
	m := map[string]string{}
	for i := 0; i+1 < len(details); i += 2 {
		m[details[i]] = details[i+1]
	}
	return m
}

// problemOf is the code and details of err. An error nothing marked is a dropped connection or "unknown",
// for which the page shows the installer's own words.
func problemOf(err error) (string, map[string]string) {
	code, details := "", map[string]string{}
	for e := err; e != nil; e = errors.Unwrap(e) {
		if p, ok := e.(*problem); ok {
			if code == "" {
				code = p.code
			}
			for k, v := range p.vars {
				if _, set := details[k]; !set {
					details[k] = v
				}
			}
		}
	}
	switch {
	case code != "":
	case connectionLost(err):
		code = "dropped"
	default:
		code = "unknown"
	}
	return code, details
}

// connectionLost: the link to the car broke, as opposed to a command that ran and failed (ssh.ExitError).
func connectionLost(err error) bool {
	var exit *ssh.ExitError
	if errors.As(err, &exit) {
		return false
	}
	var missing *ssh.ExitMissingError
	var netErr net.Error
	return errors.Is(err, errLostCar) || errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) ||
		errors.As(err, &missing) || errors.As(err, &netErr)
}

// hasErrno: Windows' own socket codes are not Go's syscall.ECONNREFUSED etc., so both are looked for.
func hasErrno(err error, codes ...syscall.Errno) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && slices.Contains(codes, errno)
}

// connectProblem is why sshConnect failed.
func connectProblem(err error) (string, map[string]string) {
	if code, details := problemOf(err); code != "unknown" && code != "dropped" {
		return code, details
	}
	var netErr net.Error
	msg := err.Error()
	switch {
	case strings.Contains(msg, "unable to authenticate"):
		return "password", nil
	case hasErrno(err, syscall.ECONNREFUSED, 10061) || strings.Contains(msg, "connection refused"):
		return "locked", nil
	case hasErrno(err, syscall.ENETUNREACH, 10051, 10049):
		return "nolink", nil
	case strings.Contains(msg, "could not reach head unit SSH"):
		return "noreply", nil
	case errors.As(err, &netErr) || errors.Is(err, io.EOF) || strings.Contains(msg, "EOF") || strings.Contains(msg, "reset"):
		return "slow", nil
	}
	return "unknown", nil
}
