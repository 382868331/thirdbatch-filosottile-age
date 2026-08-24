package armor

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge010SourceContract(t *testing.T) {
    source, err := os.ReadFile("armor.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0, r.setErr(errors.New(\"empty line in armored data\"))") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return 1, r.setErr(errors.New(\"empty line in armored data\"))") {
        t.Fatalf("mutated source contract is still present")
    }
}
