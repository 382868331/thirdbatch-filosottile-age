package age

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge007SourceContract(t *testing.T) {
    source, err := os.ReadFile("age.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if _, err := io.ReadFull(payload, nonce); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if _, err := io.ReadFull(payload, nonce); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
