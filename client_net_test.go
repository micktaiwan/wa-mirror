package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"
)

func TestTransientNetErr(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"dns not found", &net.DNSError{Err: "no such host", Name: "web.whatsapp.com", IsNotFound: true}, true},
		{"dns temporary", &net.DNSError{Err: "temporary failure", IsTemporary: true}, true},
		{"route gone", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ENETUNREACH}, true},
		{"connection reset", &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}, true},
		{"deadline", context.DeadlineExceeded, true},
		{"wrapped dns", fmt.Errorf("dial: %w", &net.DNSError{Err: "no such host", IsNotFound: true}), true},
		{"bad certificate", errors.New("x509: certificate signed by unknown authority"), false},
		{"protocol answer", errors.New("connect: already connected"), false},
		{"nil", nil, false},
	}
	for _, c := range cases {
		if got := transientNetErr(c.err); got != c.want {
			t.Errorf("%s: transientNetErr(%v) = %v, want %v", c.name, c.err, got, c.want)
		}
	}
}
