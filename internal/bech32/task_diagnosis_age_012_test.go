package bech32

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAge012SourceContract(t *testing.T) {
    source, err := os.ReadFile("bech32.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c < 33 || c > 126 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c < 33 || c >= 126 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
