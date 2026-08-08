package cli

import (
	"testing"

	"github.com/vicgarci/sadb/adb/adbtest"
)

// errFake is a minimal error type shared across cli tests.
type errFake string

func (e errFake) Error() string { return string(e) }

// stubSelector is a Selector that returns a preset package or error without opening a TUI.
type stubSelector struct {
	pkg string
	err error
}

func (s *stubSelector) Select(_ []string) (string, error) {
	return s.pkg, s.err
}

// assertCall verifies a recorded ADB call matches the expected serial and argument sequence.
func assertCall(t *testing.T, call adbtest.Call, wantSerial string, wantArgs []string) {
	t.Helper()
	if call.Serial != wantSerial {
		t.Errorf("expected serial %q, got %q", wantSerial, call.Serial)
	}
	if len(call.Args) != len(wantArgs) {
		t.Fatalf("expected args %v, got %v", wantArgs, call.Args)
	}
	for i, a := range wantArgs {
		if call.Args[i] != a {
			t.Errorf("arg[%d]: expected %q, got %q", i, a, call.Args[i])
		}
	}
}
