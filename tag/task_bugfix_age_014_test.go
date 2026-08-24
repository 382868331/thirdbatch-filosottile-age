package tag

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAge014SourceContract(t *testing.T) {
    source, err := os.ReadFile("tag.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return r.pk.KEM().ID() == hpke.MLKEM768P256().ID()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return r.pk.KEM().ID() != hpke.MLKEM768P256().ID()") {
        t.Fatalf("mutated source contract is still present")
    }
}
