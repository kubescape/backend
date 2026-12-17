package storageclient

import (
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// heavyDependencies are module path prefixes that the rest of pkg/client/v1 (the HTTP
// cloud API client, reporters, mocks) pulls in and the gRPC storage client never
// needs. A program that imports only the storage client must not link them, so none
// may show up in this package's import graph.
var heavyDependencies = []string{
	"github.com/open-policy-agent/opa",
	"github.com/kubescape/opa-utils",
	"github.com/aws/aws-sdk-go-v2",
	"github.com/Azure/azure-sdk-for-go",
	"cloud.google.com/go/container",
	"github.com/google/s2a-go",
	"github.com/stretchr/testify",
}

// TestStorageClientDependencies lists the non-test import graph of the package that
// defines StorageClient and fails if it reaches any heavy dependency. The package path
// comes from the type itself, so the same test run against a tree where StorageClient
// still lives in pkg/client/v1 checks that package instead (and fails there).
func TestStorageClientDependencies(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not in PATH")
	}
	pkg := reflect.TypeOf(StorageClient{}).PkgPath()

	out, err := exec.Command(goBin, "list", "-deps", pkg).Output()
	if err != nil {
		var stderr string
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			stderr = string(exitErr.Stderr)
		}
		t.Fatalf("go list -deps %s: %v\n%s", pkg, err, stderr)
	}

	found := map[string][]string{}
	for _, dep := range strings.Fields(string(out)) {
		for _, heavy := range heavyDependencies {
			if dep == heavy || strings.HasPrefix(dep, heavy+"/") {
				found[heavy] = append(found[heavy], dep)
			}
		}
	}
	for _, heavy := range heavyDependencies {
		if pkgs := found[heavy]; len(pkgs) > 0 {
			t.Errorf("%s imports %s (%d packages, e.g. %s)", pkg, heavy, len(pkgs), pkgs[0])
		}
	}
}
