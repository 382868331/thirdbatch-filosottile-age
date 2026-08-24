package age

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge013SourceContract(t *testing.T) {
    source, err := os.ReadFile("pq.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
