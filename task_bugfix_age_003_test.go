package age

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge003SourceContract(t *testing.T) {
    source, err := os.ReadFile("x25519.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if _, err := rand.Read(ephemeral); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if _, err := rand.Read(ephemeral); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
