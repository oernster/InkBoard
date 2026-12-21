// Package structural runs the shared guards (remarkablepro-common's archtest)
// over the dashboard's tree: the dependency rule across this module and the
// shared one, the domain's purity, the one home for colours, no one's real
// data and the line cap. The guards' own tests plant a violation for each.
package structural

import (
	"path/filepath"
	"testing"

	"remarkablepro-common/archtest"
)

const module = "remarkablepro-display/"

func TestTheTreeKeepsEveryInvariant(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	archtest.Check(t, root, module)
}
