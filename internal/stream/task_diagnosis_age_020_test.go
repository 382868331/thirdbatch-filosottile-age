package stream

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAge020SourceContract(t *testing.T) {
    source, err := os.ReadFile("stream.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for len(p) > 0 && off < r.size {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for len(p) > 0 || off < r.size {") {
        t.Fatalf("mutated source contract is still present")
    }
}
