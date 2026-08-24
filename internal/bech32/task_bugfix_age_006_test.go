package bech32

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge006SourceContract(t *testing.T) {
    source, err := os.ReadFile("bech32.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
