package wif

import (
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/url"
	"strings"
)

func isLoopback(host string) bool {
	host = strings.Trim(host, "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// requireHTTPSOrLoopback allows plain http only on loopback, so the conformance harness can run.
func requireHTTPSOrLoopback(raw, what string) error {
	u, err := url.Parse(raw)
	if err == nil && u.Host != "" && (u.Scheme == "https" || (u.Scheme == "http" && isLoopback(u.Hostname()))) {
		return nil
	}
	return configInvalid(what + " must be https (plain http only on loopback)")
}

// osReason is a file error's reason without the path, which the message already names.
func osReason(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err.Error()
	}
	return err.Error()
}

// logger is slog's default logger, read on each use so a later slog.SetDefault applies.
func logger() *slog.Logger {
	return slog.Default()
}
