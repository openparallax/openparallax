//go:build linux

package sandbox

import (
	"strings"
	"testing"

	"github.com/shoenig/go-landlock"
)

func TestLinuxDefaultPathsIncludeSystemCertificates(t *testing.T) {
	locker := landlock.New(defaultLinuxReadPaths()...)
	if !strings.Contains(locker.String(), "/etc/ssl/certs") && !strings.Contains(locker.String(), "/etc/pki/tls/certs") {
		t.Fatalf("expected Linux default paths to include system certificate directories, got %s", locker.String())
	}
}
