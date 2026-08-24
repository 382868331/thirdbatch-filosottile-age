package age

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAge008SourceContract(t *testing.T) {
    source, err := os.ReadFile("x25519.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if t != \"age\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if t == \"age\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
