package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAge004SourceContract(t *testing.T) {
    source, err := os.ReadFile("age.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "newArgs = append(newArgs, os.Args[i+1:]...)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "newArgs = append(newArgs, os.Args[i- 1:]...)") {
        t.Fatalf("mutated source contract is still present")
    }
}
