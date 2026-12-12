package protocol

import (
	"strings"
	"testing"
)

func TestManualSignoffArchiveBoundary(t *testing.T) {
	const block = "### Signoff: old - 2026-12-12\nStatus: block\nNotes: Keep this vote.\nCounter-proposal: Keep the old decision."
	for _, newline := range []string{"\n", "\r\n"} {
		for _, end := range []string{"", "\n"} {
			base := "## Signoffs\n" + block + "\n## Reopen reason\n\nPart of the signed decision." + end
			add := "\n\n### Signoff: current - 2026-12-12\nStatus: accept"
			reason := "\n\n## Reopen reason\n\nNew evidence.\n### Signoff: other - 2026-12-12\nStatus: block\n"
			input := strings.ReplaceAll(base+add+reason, "\n", newline)
			decision, ok := ArchivedDecision("round-02-consensus-aborted-01.md", base, input)
			if !ok || decision != base+add {
				t.Fatalf("wrong archive boundary for %q and final newline %q", newline, end)
			}
			doc := ParseSignoffDocument("consensus.md", decision)
			if len(doc.Signoffs) != 2 || doc.Signoffs[0].CounterProposal != "Keep the old decision." {
				t.Fatalf("signoffs = %+v", doc.Signoffs)
			}
			status, err := CanonicalStatus(doc.Signoffs[0].Status)
			if status != StatusBlock || err != nil {
				t.Fatalf("plain block = %q, %v", status, err)
			}
			if _, ok := ArchivedDecision("consensus-cycle-01.md", base, base+reason); ok {
				t.Fatal("ordinary archive accepted a CLI reason")
			}
		}
	}
}
