package age

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge019SourceContract(t *testing.T) {
    source, err := os.ReadFile("age.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return \"identity did not match any of the recipients: \" + e.Errors[0].Error()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return \"identity did not match any of the recipients: \" + e.Errors[1].Error()") {
        t.Fatalf("mutated source contract is still present")
    }
}
