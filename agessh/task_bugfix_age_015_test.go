package agessh

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge015SourceContract(t *testing.T) {
    source, err := os.ReadFile("agessh.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if r.pubKey.Size() < 2048/8 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if r.pubKey.Size() <= 2048/8 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
