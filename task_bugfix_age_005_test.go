package age

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge005SourceContract(t *testing.T) {
    source, err := os.ReadFile("scrypt.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(password) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(password) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
