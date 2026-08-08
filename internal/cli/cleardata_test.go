package cli

import (
	"testing"

	"github.com/vicgarci/sadb/adb/adbtest"
	"github.com/vicgarci/sadb/internal/search"
)

func TestRunClearData_DirectPackage(t *testing.T) {
	f := &adbtest.FakeRunner{}
	f.QueueResponse("Success", nil)

	err := runClearData(f, "emulator-5554", "com.example.app", &stubSelector{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(f.Calls) != 1 {
		t.Fatalf("expected 1 ADB call, got %d: %+v", len(f.Calls), f.Calls)
	}
	assertCall(t, f.Calls[0], "emulator-5554", []string{"shell", "pm", "clear", "com.example.app"})
}

func TestRunClearData_SearchPath_PmListThenClear(t *testing.T) {
	f := &adbtest.FakeRunner{}
	f.QueueResponse("package:com.example.foo\npackage:com.example.bar\n", nil) // pm list packages
	f.QueueResponse("Success", nil)                                             // pm clear

	err := runClearData(f, "emulator-5554", "", &stubSelector{pkg: "com.example.bar"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(f.Calls) != 2 {
		t.Fatalf("expected 2 ADB calls, got %d: %+v", len(f.Calls), f.Calls)
	}

	// Call 0: pm list packages
	assertCall(t, f.Calls[0], "emulator-5554", []string{"shell", "pm", "list", "packages"})

	// Call 1: pm clear selected package
	assertCall(t, f.Calls[1], "emulator-5554", []string{"shell", "pm", "clear", "com.example.bar"})
}

func TestRunClearData_SearchAborted_NoClearCall(t *testing.T) {
	f := &adbtest.FakeRunner{}
	f.QueueResponse("package:com.example.foo\n", nil) // pm list packages

	err := runClearData(f, "emulator-5554", "", &stubSelector{err: search.ErrAborted})
	if err != nil {
		t.Fatalf("expected nil error on abort, got %v", err)
	}

	if len(f.Calls) != 1 {
		t.Fatalf("expected 1 ADB call (pm list only), got %d: %+v", len(f.Calls), f.Calls)
	}
	if f.Calls[0].Args[0] == "shell" && len(f.Calls[0].Args) > 2 && f.Calls[0].Args[2] == "clear" {
		t.Errorf("pm clear must not be called when search is aborted")
	}
}

func TestRunClearData_ClearError_ReturnsError(t *testing.T) {
	f := &adbtest.FakeRunner{}
	f.QueueResponse("", errFake("failed to clear data"))

	err := runClearData(f, "emulator-5554", "com.example.app", &stubSelector{})
	if err == nil {
		t.Fatal("expected error when pm clear fails, got nil")
	}
}
