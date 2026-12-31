package docker

import (
	"testing"

	"github.com/docker/docker/client"
)

// compile-time assertion that the docker client still satisfies the Client
// interface. Regression guard for https://github.com/makii42/gottaw/issues/4:
// a context type mismatch here used to make "go get" fail to build the package.
var _ Client = (*client.Client)(nil)

func TestNewClientReturnsClient(t *testing.T) {
	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() returned error: %v", err)
	}
	if c == nil {
		t.Fatal("NewClient() returned a nil client")
	}
}
