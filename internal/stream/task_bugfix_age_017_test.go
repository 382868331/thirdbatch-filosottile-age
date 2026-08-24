package stream

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge017SourceContract(t *testing.T) {
    source, err := os.ReadFile("stream.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "finalChunkIndex := chunks - 1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "finalChunkIndex := chunks + 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
