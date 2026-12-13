package protocol

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

const (
	StatusAccept       = "✅ ACCEPT"
	StatusReservations = "🟡 ACCEPT-WITH-RESERVATIONS"
	StatusBlock        = "❌ BLOCK"
)

type Signoff struct {
	Agent           string `json:"agent"`
	Date            string `json:"date"`
	Status          string `json:"status"`
	Notes           string `json:"notes,omitempty"`
	CounterProposal string `json:"counter_proposal,omitempty"`
	Line            int    `json:"line"`
}

type SignoffDocument struct {
	Path     string
	Raw      string
	Signoffs []Signoff
}

var signoffHeader = regexp.MustCompile(`^### Signoff:\s*([A-Za-z0-9._-]+)\s+(?:—|-)\s+(\d{4}-\d{2}-\d{2})\s*$`)

func CanonicalStatus(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if before, _, ok := strings.Cut(value, "("); ok {
		value = strings.TrimSpace(before)
	}
	switch strings.ToLower(value) {
	case "accept", strings.ToLower(StatusAccept):
		return StatusAccept, nil
	case "reserve", "reservations", "accept-with-reservations", strings.ToLower(StatusReservations):
		return StatusReservations, nil
	case "block", strings.ToLower(StatusBlock):
		return StatusBlock, nil
	default:
		return "", fmt.Errorf("unknown signoff status %q", raw)
	}
}

// ParseSignoffDocument reads votes after the first signoff heading.
// Line numbers identify the start of each block in the original document.
func ParseSignoffDocument(filename, raw string) SignoffDocument {
	doc := SignoffDocument{Path: filename, Raw: raw}
	active := false
	var vote *Signoff
	for i, rawLine := range strings.Split(raw, "\n") {
		line := strings.TrimSpace(rawLine)
		if !active {
			rest, ok := strings.CutPrefix(line, "## ")
			active = ok && strings.HasPrefix(strings.ToLower(strings.TrimSpace(rest)), "signoff")
			continue
		}
		if m := signoffHeader.FindStringSubmatch(line); m != nil {
			doc.Signoffs = append(doc.Signoffs, Signoff{Agent: m[1], Date: m[2], Line: i + 1})
			vote = &doc.Signoffs[len(doc.Signoffs)-1]
			continue
		}
		if vote == nil {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch {
		case key == "Status":
			vote.Status = strings.TrimSpace(value)
		case key == "Notes":
			vote.Notes = strings.TrimSpace(value)
		case strings.HasPrefix(key, "Counter-proposal"):
			vote.CounterProposal = strings.TrimSpace(value)
		}
	}
	return doc
}

var cliArchiveName = regexp.MustCompile(`^round-[0-9]{2,}-consensus-aborted-[0-9]{2,}\.md$`)

// ArchivedDecision returns the normalized decision at the replacement boundary.
// The caller checks the filing roster for each appended block.
func ArchivedDecision(filename, previous, archive string) (string, bool) {
	previous = strings.ReplaceAll(previous, "\r\n", "\n")
	archive = strings.ReplaceAll(archive, "\r\n", "\n")
	added, ok := strings.CutPrefix(archive, previous)
	if !ok {
		return "", false
	}
	if cliArchiveName.MatchString(path.Base(filename)) {
		const marker = "\n\n## Reopen reason\n\n"
		additions, reason, found := strings.Cut(added, marker)
		if !found || !strings.HasSuffix(reason, "\n") || strings.TrimSpace(reason) == "" || reason != strings.TrimSpace(reason)+"\n" {
			return "", false
		}
		// Without an append the pinned base fixes the only possible boundary.
		// With an append, a second delimiter could be inside either signed text or the reason.
		if strings.TrimSpace(additions) != "" && strings.Contains(reason, marker) {
			return "", false
		}
		added = additions
	}
	if added != "" {
		if !strings.HasSuffix(previous, "\n") && !strings.HasPrefix(added, "\n") {
			return "", false
		}
		extra := strings.TrimSpace(added)
		header, _, _ := strings.Cut(extra, "\n")
		if !signoffHeader.MatchString(header) {
			return "", false
		}
		votes := ParseSignoffDocument(filename, "## Signoffs\n"+extra).Signoffs
		for _, vote := range votes {
			status, err := CanonicalStatus(vote.Status)
			if err != nil || status != StatusAccept && vote.Notes == "" || status == StatusBlock && vote.CounterProposal == "" {
				return "", false
			}
		}
	}
	return previous + added, true
}
