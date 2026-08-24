package plugin

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge018SourceContract(t *testing.T) {
    source, err := os.ReadFile("plugin.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if p.fs == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if p.fs != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
