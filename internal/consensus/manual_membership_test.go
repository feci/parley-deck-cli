package consensus

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"parley-deck-cli/internal/membership"
	"parley-deck-cli/internal/protocol"
	"parley-deck-cli/internal/quota"
)

type recordObject = map[string]any
type manualDeck struct {
	t                                                   *testing.T
	root, slug, base, kickoff, track, role, facilitator string
	initial, current                                    []string
	changes, dispositions                               []recordObject
}

func (d *manualDeck) git(args ...string) string {
	d.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", d.root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_COMMITTER_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	out, e := cmd.CombinedOutput()
	if e != nil {
		d.t.Fatalf("git %v: %s (%v)", args, out, e)
	}
	return strings.TrimSpace(string(out))
}
func (d *manualDeck) put(p, body string) {
	d.t.Helper()
	writeFile(d.t, filepath.Join(d.root, d.base, p), body)
}
func (d *manualDeck) read(p string) string {
	d.t.Helper()
	raw, e := os.ReadFile(filepath.Join(d.root, d.base, p))
	if e != nil {
		d.t.Fatal(e)
	}
	return string(raw)
}
func (d *manualDeck) remove(p string) {
	d.t.Helper()
	if e := os.Remove(filepath.Join(d.root, d.base, p)); e != nil {
		d.t.Fatal(e)
	}
}
func (d *manualDeck) commit(msg string) string {
	d.t.Helper()
	d.git("add", "-A")
	d.git("commit", "--allow-empty", "-qm", msg)
	return d.git("rev-parse", "HEAD")
}
func (d *manualDeck) prompt(ids []string) {
	d.current = slices.Clone(ids)
	d.put("00-prompt.md", "---\nidea: "+d.slug+"\nparticipants: ["+strings.Join(ids, ", ")+"]\ntrack: "+d.track+"\n"+d.facilitator+"implementer: "+d.role+"\nstatus: consensus\n---\n")
}
func newManualDeck(t *testing.T, track string) *manualDeck {
	d := &manualDeck{t: t, root: t.TempDir(), slug: "addon-skills-ste100-alignment", track: track, role: "codex-1", facilitator: "facilitator: claude-1\n", initial: []string{"codex-1", "hermes-1", "r"}, changes: []recordObject{}, dispositions: []recordObject{}}
	d.base = "parley-deck/ideas/" + d.slug + "/"
	d.git("init", "-q")
	writeFile(t, filepath.Join(d.root, "parley-deck/COOPERATION.md"), "Transport: local-dir\n")
	d.prompt(d.initial)
	d.put("consensus.md", d.document(""))
	d.kickoff = d.commit("Kickoff")
	return d
}
func (d *manualDeck) document(body string) string {
	return "---\nidea: " + d.slug + "\ndrafted-by: hermes-1\n---\n\n## Signoffs\n" + body
}
func filed(agent, status string) string {
	out := "\n### Signoff: " + agent + " - 2026-12-12\nStatus: " + status + "\n"
	switch status {
	case "block":
		out += "Notes: The branch is open.\nCounter-proposal: Close the branch first.\n"
	case "reserve":
		out += "Notes: Check the release.\n"
	}
	return out
}
func jsonText(t *testing.T, v any) string {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func (d *manualDeck) relay(topic, heading, question, selection string, obj recordObject) quota.Authority {
	d.t.Helper()
	p := "parley-deck/inbox/user-to-claude-1_" + d.slug + "_" + topic + ".md"
	raw := "---\nfrom: user\nto: claude-1\nidea: " + d.slug + "\ndate: 2026-12-12\n---\n\nRelayed by the owner's session.\n\n> Question: " + question + "\n> Selected: " + selection + "\n\n## " + heading + " decision\n\n```json\n" + jsonText(d.t, obj) + "\n```\n"
	writeFile(d.t, filepath.Join(d.root, p), raw)
	commit := d.commit(topic)
	return quota.Authority{Commit: commit, Path: p, Blob: d.git("rev-parse", commit+":./"+p), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(raw))), Quote: selection}
}
func (d *manualDeck) change(before, after []string, topic, question, selection string, admissions []recordObject) recordObject {
	list := []recordObject{}
	for _, a := range admissions {
		list = append(list, recordObject{"agent": a["agent"], "kind": a["kind"]})
	}
	obj := recordObject{"idea": d.slug, "before": before, "after": after, "admissions": list}
	authority := d.relay(topic, "Membership", question, selection, obj)
	return recordObject{"before": before, "after": after, "admissions": admissions, "authority": authority}
}
func (d *manualDeck) publish() string {
	d.put("membership-history.json", jsonText(d.t, recordObject{"version": 1, "idea": d.slug, "kickoff": d.kickoff, "changes": d.changes, "dispositions": d.dispositions}))
	return d.commit("Publish record")
}
func (d *manualDeck) drop() {
	ids := d.current[1:]
	ch := d.change(d.current, ids, "departure", "Who leaves this cycle?", "Release "+d.current[0]+".", []recordObject{})
	d.changes = append(d.changes, ch)
	d.prompt(ids)
	d.publish()
}
func (d *manualDeck) status(review bool, triage string) Summary {
	d.t.Helper()
	s, e := Status(d.root, d.slug, review)
	if e != nil || s.Triage != triage {
		d.t.Fatalf("status: %s errors=%v missing=%v retained=%v, err=%v; want %s", s.Triage, s.Errors, s.Missing, s.Retained, e, triage)
	}
	return s
}
func (d *manualDeck) passage(commit, path, text string) recordObject {
	return recordObject{"commit": commit, "path": d.base + path, "text": text}
}
func (d *manualDeck) proofRound(n int, agent, body string) string {
	p := fmt.Sprintf("review/round-%02d/%s.md", n, agent)
	d.put(p, fmt.Sprintf("---\nidea: %s\nagent: %s\nreview-round: %d\nreviewed-commit: revision\n---\n\n## Findings\n\n%s\n", d.slug, agent, n, body))
	return p
}
func obligation(kind, agent, path, text string) string {
	return fmt.Sprintf("obligation-%x", sha256.Sum256([]byte(strings.Join([]string{kind, agent, path, text}, "\x00"))))
}

func TestManualCompletedSubstitution(t *testing.T) {
	for _, test := range []string{"complete", "review changed before E", "blocked", "missing voter", "duplicate", "fixes", "wrong revision", "wrong draft", "no repair", "wrong recipient", "later quote", "missing original", "bad original", "late evidence", "unknown disposition", "quotation only", "unrelated repair", "absent selection", "late echo", "late change", "three voters", "third voter missing", "standard complete", "fast complete", "successor absent", "independent absent", "strict complete", "strict empty placeholder", "strict detailed placeholder", "strict contradictory", "strict empty title", "strict unresolved", "strict limited scope", "strict old round", "malformed count", "duplicate gate", "blocked gate", "absent count", "invalid status", "missing notes", "wrong original recipient", "repair by implementer", "unrelated verified repair", "admission at P", "wrong prior selection"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			d.initial = []string{"codex-1", "hermes-1"}
			if strings.Contains(test, "three voters") || test == "third voter missing" {
				d.initial = append(d.initial, "third")
			}
			if test == "standard complete" || test == "successor absent" || test == "independent absent" {
				d.track = "standard"
			}
			if test == "fast complete" {
				d.track = "fast"
			}
			if strings.HasPrefix(test, "strict ") {
				d.facilitator += "strict_gate: true\n"
			}
			if test == "wrong original recipient" {
				d.facilitator = "facilitator: hermes-1\n"
			}
			d.prompt(d.initial)
			// Start the fixture at the two-participant kickoff.
			d.git("add", "-A")
			d.git("commit", "--amend", "--no-edit", "-q")
			d.kickoff = d.git("rev-parse", "HEAD")
			issue := "This quote says DISPUTED."
			d.put("round-01/codex-1.md", issue+"\n")
			accepted := "No `DISPUTED` claim remains."
			design := strings.Replace(d.document(filed("codex-1", "accept")+filed("hermes-1", "accept")), "## Signoffs", accepted+"\n\n## Signoffs", 1)
			if len(d.initial) > 2 {
				design += filed("third", "accept")
			}
			d.put("consensus.md", design)
			veto := filed("codex-1", "block")
			d.put("review/consensus.md", d.document(veto))
			d.commit("File votes")
			archive := "review/consensus-cycle-05-blocked.md"
			d.put(archive, d.read("review/consensus.md"))
			d.remove("review/consensus.md")
			vetoID := obligation("veto", "codex-1", archive, strings.TrimSpace(veto))
			ruling := "Fix the branch."
			original := "The owner answered: " + ruling + " Issue: " + vetoID
			d.put("organizer-notes.md", original)
			vetoCommit := d.commit("Original veto decision")
			if test == "late echo" {
				p := d.proofRound(5, "hermes-1", vetoID+" "+ruling)
				d.commit("First quotation in " + p)
			}
			qp := d.proofRound(6, "hermes-1", vetoID+" "+ruling)
			q := d.commit("Quote decision")
			if test == "wrong original recipient" {
				d.facilitator = "facilitator: claude-1\n"
				d.prompt(d.current)
				d.commit("Change facilitator")
			}
			membershipRuling := "Release codex-1. Admit claude-1 as implementer."
			prior := "The owner answered: " + membershipRuling
			if test == "wrong prior selection" {
				prior = "Question: " + membershipRuling + "\nThe owner answered: Keep the current implementer."
			}
			d.put("organizer-notes.md", original+"\n"+prior)
			priorCommit := d.commit("Original membership decision")
			before := slices.Clone(d.current)
			d.role = "claude-1"
			after := []string{"hermes-1", "claude-1"}
			if len(d.initial) > 2 {
				after = append(after, "third")
			}
			d.prompt(after)
			d.put("review/consensus.md", d.document(filed("hermes-1", "block")))
			transition := d.commit("Change implementer")
			d.put("review/consensus-cycle-05-draft-2-blocked.md", d.read("review/consensus.md"))
			d.remove("review/consensus.md")
			d.commit("Archive second draft")
			repair := "Verified the branch repair for " + vetoID
			if test == "unrelated repair" {
				repair = "The report has ten pages."
			}
			if test == "unrelated verified repair" {
				repair = "Verified the font size."
			}
			reviewer := "hermes-1"
			if test == "repair by implementer" {
				reviewer = "claude-1"
			}
			rp := d.proofRound(7, reviewer, repair)
			if strings.HasPrefix(test, "strict ") {
				scope := "full"
				if test == "strict limited scope" {
					scope = "fix-verification"
				}
				full := strings.Replace(d.read(rp), "reviewed-commit: revision", "scope: "+scope+"\nreviewed-commit: revision", 1) + "\n## Refutation attempts\n\nChecked the full diff.\n"
				if test == "strict limited scope" {
					full += "A full-scope review is still required.\n"
				}
				switch test {
				case "strict complete":
					for _, severity := range []string{"CRITICAL", "MAJOR", "MINOR", "NIT"} {
						full += "\n### [" + severity + "] None\n\nNo " + strings.ToLower(severity) + " findings.\n"
					}
				case "strict empty placeholder":
					full += "\n### [NIT] <title>\n"
				case "strict detailed placeholder":
					full += "\n### [NIT] <title>\n\nRepair the label.\n"
				case "strict contradictory":
					full += "\n### [MINOR] None.\n\nRepair the label.\n"
				case "strict empty title":
					full += "\n### [MAJOR]\n"
				}
				if test == "strict unresolved" {
					full += "\n### [NIT] Update the label\n"
				}
				d.put(rp, full)
				if test == "strict old round" {
					d.proofRound(8, "hermes-1", "Open issue.")
				}
			}
			repairCommit := d.commit("Verify repair")
			closeRaw := d.document(filed("hermes-1", "accept") + filed("claude-1", "accept"))
			closeRaw = strings.Replace(closeRaw, "---\n\n##", "outstanding_agreed_fixes: 0\nreview-cycle: 6\ndraft: 2\nreviewed-commit: revision\n---\n\n##", 1)
			if test == "three voters" {
				closeRaw += filed("third", "accept")
			}
			if strings.HasPrefix(test, "strict ") {
				closeRaw = strings.Replace(closeRaw, "outstanding_agreed_fixes:", "closing_review_round: 7\nstrict_gate_clean: true\noutstanding_agreed_fixes:", 1)
			}
			if test == "independent absent" || test == "successor absent" || test == "standard complete" || test == "fast complete" {
				d.put("IMPLEMENTATION.md", "---\nimplementer: claude-1\n---\n")
			}
			switch test {
			case "successor absent":
				closeRaw = strings.Replace(closeRaw, filed("claude-1", "accept"), "", 1)
			case "independent absent":
				closeRaw = strings.Replace(closeRaw, filed("hermes-1", "accept"), "", 1)
			case "malformed count":
				closeRaw = strings.Replace(closeRaw, "fixes: 0", "fixes: X", 1)
			case "duplicate gate":
				closeRaw = strings.Replace(closeRaw, "draft: 2", "blocked: false\nblocked: false\ndraft: 2", 1)
			case "blocked gate":
				closeRaw = strings.Replace(closeRaw, "draft: 2", "blocked: true\ndraft: 2", 1)
			case "absent count":
				closeRaw = strings.Replace(closeRaw, "outstanding_agreed_fixes: 0\n", "", 1)
			case "invalid status":
				closeRaw = strings.Replace(closeRaw, "Status: accept", "Status: unknown", 1)
			case "missing notes":
				closeRaw = strings.Replace(closeRaw, "Status: accept", "Status: reserve", 1)
			case "fixes":
				closeRaw = strings.Replace(closeRaw, "fixes: 0", "fixes: 1", 1)
			case "duplicate":
				closeRaw += filed("hermes-1", "accept")
			case "missing voter":
				closeRaw = strings.Replace(closeRaw, filed("hermes-1", "accept"), "", 1)
			}
			d.put("review/consensus.md", closeRaw)
			R := d.commit("Sign closing review")
			execRaw := "---\nidea: " + d.slug + "\nstatus: complete\nreview-status: complete\nimplementer: claude-1\nhead-commit: revision\n---\n\n## Completion\n\nClosing review/consensus.md, cycle 6, draft 2.\n"
			if test == "wrong revision" {
				execRaw = strings.Replace(execRaw, "head-commit: revision", "head-commit: other", 1)
			}
			if test == "wrong draft" {
				execRaw = strings.Replace(execRaw, "draft 2", "draft 1", 1)
			}
			d.put("IMPLEMENTATION.md", execRaw)
			if test == "review changed before E" {
				d.put("review/consensus.md", strings.Replace(closeRaw, "## Signoffs", "Check the final result.\n\n## Signoffs", 1))
			}
			E := d.commit("Complete implementation")
			if test == "blocked" {
				R = transition
			}
			admission := recordObject{"agent": "claude-1", "kind": "completed-substitution", "evidence": []recordObject{d.passage(E, "IMPLEMENTATION.md", "status: complete"), d.passage(R, "review/consensus.md", "## Signoffs")}}
			ch := d.change(before, after, "membership", "Who completes the repair?", membershipRuling, []recordObject{admission})
			ch["prior_ruling"] = d.passage(priorCommit, "organizer-notes.md", prior)
			if test == "late change" {
				ch["prior_ruling"] = d.passage(E, "organizer-notes.md", prior)
			}
			d.changes = append(d.changes, ch)
			authority := d.relay("veto", "Veto", "How should the branch close?", ruling, recordObject{"idea": d.slug, "id": vetoID})
			proofs := []recordObject{d.passage(vetoCommit, "organizer-notes.md", original), d.passage(q, qp, ruling), d.passage(repairCommit, rp, repair)}
			switch test {
			case "no repair":
				proofs = proofs[:2]
			case "missing original":
				proofs = proofs[1:]
			case "bad original":
				proofs[0] = d.passage(q, qp, ruling)
			case "later quote":
				proofs[1] = d.passage(repairCommit, rp, repair)
			case "wrong recipient":
				authority.Path = strings.Replace(authority.Path, "to-claude", "to-hermes", 1)
			case "absent selection":
				authority.Quote = "How should the branch close?"
			}
			disp := recordObject{"id": vetoID, "kind": "owner-ruling", "rationale": repair, "authority": authority, "evidence": proofs}
			if test == "unknown disposition" {
				disp["id"] = obligation("veto", "r", "x", "y")
			}
			quoted := recordObject{"id": obligation("dispute", "codex-1", "round-01/codex-1.md", issue), "kind": "quotation", "rationale": "The round quotes a rule.", "evidence": []recordObject{d.passage(priorCommit, "round-01/codex-1.md", issue), d.passage(priorCommit, "consensus.md", accepted)}}
			if test == "quotation only" {
				quoted["evidence"] = []recordObject{d.passage(priorCommit, "round-01/codex-1.md", issue)}
			}
			d.dispositions = append(d.dispositions, disp, quoted)
			if test == "late evidence" || test == "admission at P" {
				// Use a real local commit outside P's lineage. A hash cannot name
				// the commit that contains itself. The direct boundary test covers equality.
				unrelated := d.git("commit-tree", d.git("rev-parse", "HEAD^{tree}"), "-m", "Evidence outside publication")
				if test == "late evidence" {
					proofs[2]["commit"] = unrelated
				} else {
					admission["evidence"].([]recordObject)[0]["commit"] = unrelated
				}
			}
			d.publish()

			if !slices.Contains([]string{"complete", "three voters", "standard complete", "fast complete", "strict complete", "strict empty placeholder"}, test) {
				_, err := Status(d.root, d.slug, true)
				if err == nil {
					t.Fatal("accepted invalid evidence")
				}
				want := "manual membership: invalid disposition for "
				switch test {
				case "review changed before E", "strict detailed placeholder", "strict contradictory", "strict empty title", "blocked", "missing voter", "duplicate", "fixes", "wrong revision", "wrong draft", "third voter missing", "successor absent", "independent absent", "strict unresolved", "strict limited scope", "strict old round", "malformed count", "duplicate gate", "blocked gate", "absent count", "invalid status", "missing notes", "admission at P":
					want = "manual membership: invalid admission for claude-1"
				case "wrong recipient":
					want = "manual membership: invalid evidence "
				case "absent selection", "late change", "wrong original recipient", "wrong prior selection":
					want = "manual membership: invalid owner authority"
				}
				if !strings.HasPrefix(err.Error(), want) {
					t.Fatalf("got %v, want %s", err, want)
				}
				return
			}
			designResult := d.status(false, TriagePartial)
			if !slices.Equal(designResult.Missing, []string{"claude-1"}) || len(designResult.Errors)+len(designResult.Retained) != 0 {
				t.Fatal(designResult)
			}
			d.status(true, TriageReady)
			current, known, e := protocol.QuotaMembers(filepath.Join(d.root, d.base), nil)
			if e != nil || !slices.Equal(current, after) || !slices.Equal(known, append(slices.Clone(d.initial), "claude-1")) {
				t.Fatal(current, known, e)
			}
		})
	}
}

func TestManualMixedStoreBeforeMutation(t *testing.T) {
	for _, mixed := range []string{"quota-kickoff.json", "quota-history"} {
		t.Run(mixed, func(t *testing.T) {
			d := newManualDeck(t, "standard")
			d.put("membership-history.json", "{}")
			dir := filepath.Join(d.root, d.base)
			if mixed == "quota-history" {
				if e := os.Mkdir(filepath.Join(dir, mixed), 0700); e != nil {
					t.Fatal(e)
				}
			} else {
				d.put(mixed, "{}")
			}
			_, rev := membership.Revise(context.Background(), d.root, dir, "", nil, quota.Policy{}, quota.Authority{}, nil)
			for _, e := range []error{membership.RecordManual(d.root, dir), rev} {
				if e == nil || e.Error() != "conflicting membership stores: both quota history and membership-history.json exist" {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestLiveDeckConsensusCorpusNoStatusErrors(t *testing.T) {
	root := filepath.Join("..", "..")
	files, e := filepath.Glob(filepath.Join(root, "parley-deck", "ideas", "*", "consensus.md"))
	if e != nil || len(files) == 0 {
		t.Fatal(files, e)
	}
	var malformed []string
	for _, p := range files {
		slug := filepath.Base(filepath.Dir(p))
		s, e := Status(root, slug, false)
		if e != nil {
			t.Errorf("%s: %v", p, e)
			continue
		}
		if s.Triage == TriageMalformed {
			malformed = append(malformed, slug)
		}
	}
	expected := strings.Fields("integrate-parley-bidding-addon loop-engineering-research meta-protocol-change-devx-speed parley-design-skills protocol-restructure-appendices readme-skill-catalogue skills-cli-install-path sync-skill-protocol-fallback track-aware-driver")
	if !slices.Equal(malformed, expected) {
		t.Fatalf("malformed: %v", malformed)
	}
}

func TestManualLegacyExcludedIdeas(t *testing.T) {
	for _, slug := range strings.Fields("meta-protocol-change-driver-unstall meta-protocol-change-participant-dropout-review-gate-timing meta-protocol-change-participant-dropout meta-protocol-change-quota-auto-exclude meta-protocol-change-ste100-output-format protocol-generation-bias meta-protocol-change-participants-optional") {
		for _, review := range []bool{false, true} {
			s, e := Status("../..", slug, review)
			want := TriageReady
			switch slug {
			case "protocol-generation-bias":
				want = TriageReserved
			case "meta-protocol-change-participants-optional":
				if review {
					if !os.IsNotExist(e) {
						t.Fatal(e)
					}
					continue
				}
				want = TriagePartial
			}
			if e != nil || s.Triage != want {
				t.Errorf("%s review=%v: %s %v", slug, review, s.Triage, e)
			}
		}
	}
}

func TestManualArchiveAndAppend(t *testing.T) {
	for _, test := range []string{"active", "ordinary", "cli", "combined cli", "combined ordinary", "crlf", "no final newline", "literal heading", "reason with vote", "altered vote", "missing vote", "missing archive", "altered archive", "truncated archive", "wrong archive", "extra former vote", "late copy", "forged vote", "altered prefix", "duplicate", "live append", "former append"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			base := d.document(filed("codex-1", "block"))
			if test == "literal heading" {
				base += "\n## Reopen reason\n\nPart of the signed record.\n"
			}
			if test == "no final newline" {
				base = strings.TrimSuffix(base, "\n")
			}
			if test == "crlf" {
				base = strings.ReplaceAll(base, "\n", "\r\n")
			}
			if test == "forged vote" {
				base = d.document("")
			}
			d.put("consensus.md", base)
			d.commit("File decision")
			d.drop()
			if test == "forged vote" {
				d.put("consensus.md", base+filed("codex-1", "accept"))
				d.status(false, TriageMalformed)
				return
			}
			if test == "live append" || test == "former append" {
				id := "hermes-1"
				if test == "former append" {
					id = "codex-1"
				}
				s, e := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: id, Status: "accept"})
				if test == "former append" {
					if e == nil || e.Error() != "unknown participant \"codex-1\"" || d.read("consensus.md") != base {
						t.Fatal(e)
					}
				} else if e != nil || s.Triage != TriageBlocked {
					t.Fatal(s, e)
				}
				return
			}
			if test == "altered prefix" || test == "altered vote" || test == "duplicate" || test == "missing vote" {
				corrupt := strings.Replace(base, "The branch is open.", "Changed.", 1)
				switch test {
				case "altered prefix":
					corrupt = strings.Replace(base, "## Signoffs", "Changed\n## Signoffs", 1)
				case "duplicate":
					corrupt = base + filed("codex-1", "block")
				case "missing vote":
					corrupt = d.document("")
				}
				d.put("consensus.md", corrupt)
				s := d.status(false, TriageMalformed)
				if len(s.Errors) == 0 || !strings.Contains(strings.Join(s.Errors, " "), "historical signoff for codex-1") {
					t.Fatal(s)
				}
				if _, e := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: "r", Status: "accept"}); e == nil || !strings.HasPrefix(e.Error(), "cannot append to malformed consensus:") || d.read("consensus.md") != corrupt {
					t.Fatal(e)
				}
				if _, _, e := Finalize(d.root, d.slug, FinalizeOptions{}); e == nil {
					t.Fatal("finalized malformed consensus")
				}
				return
			}
			appendBlock := filed("hermes-1", "accept")
			full := base + appendBlock
			if !strings.HasPrefix(test, "combined") {
				d.put("consensus.md", full)
				d.commit("Append before reopen")
			}
			if test == "active" {
				s := d.status(false, TriageBlocked)
				if len(s.Retained) != 1 || s.Signoffs[0].Status != "block" {
					t.Fatal(s)
				}
				if _, _, e := Finalize(d.root, d.slug, FinalizeOptions{}); e == nil {
					t.Fatal("finalized blocked consensus")
				}
				return
			}
			archive := "consensus-cycle-01.md"
			bytes := full
			switch test {
			case "cli", "combined cli", "crlf", "no final newline", "literal heading", "reason with vote":
				archive = "round-02-consensus-aborted-01.md"
				bytes += "\n\n## Reopen reason\n\nReason.\n"
				if test == "reason with vote" {
					bytes += filed("codex-1", "accept")
				}
			case "altered archive":
				bytes = strings.Replace(bytes, "branch is open", "vote changed", 1)
			case "truncated archive":
				bytes = base
			case "extra former vote":
				bytes += filed("codex-1", "accept")
			case "wrong archive":
				archive = "review/consensus-copy.md"
			}
			if test != "missing archive" && test != "late copy" {
				d.put(archive, bytes)
			}
			d.put("consensus.md", strings.Replace(d.document(filed("hermes-1", "accept")+filed("r", "accept")), "## Signoffs", "New decision.\n## Signoffs", 1))
			d.commit("Reopen")
			if test == "late copy" {
				d.put(archive, full)
				d.commit("Copy later")
			}
			switch test {
			case "altered archive", "missing archive", "truncated archive", "wrong archive", "extra former vote", "late copy":
				d.status(false, TriageMalformed)
			default:
				s := d.status(false, TriageBlocked)
				if len(s.Missing) != 0 || len(s.Retained) != 1 {
					t.Fatal(s)
				}
			}
		})
	}
}

func TestManualPinnedReviewers(t *testing.T) {
	for _, track := range []string{"standard", "fast"} {
		for _, source := range []string{"FINAL.md", "IMPLEMENTATION.md"} {
			t.Run(track+"/"+source, func(t *testing.T) {
				d := newManualDeck(t, track)
				d.put("review/consensus.md", d.document(filed("r", "accept")))
				key := "implementer"
				if source == "FINAL.md" {
					key = "drafted-by"
				}
				role := "---\n" + key + ": r\n---\n"
				d.put(source, role)
				d.drop()
				d.status(true, TriagePartial)
				original := d.read("review/consensus.md")
				d.put(source, strings.Replace(role, ": r", ": hermes-1", 1))
				_, st := Status(d.root, d.slug, true)
				_, appendErr := AppendSignoff(d.root, d.slug, SignoffOptions{Review: true, Agent: "hermes-1", Status: "accept"})
				for _, e := range []error{st, appendErr} {
					if e == nil || e.Error() != "manual membership: prompt differs from recorded membership" {
						t.Fatal(e)
					}
				}
				if d.read("review/consensus.md") != original {
					t.Fatal("changed the review")
				}
				d.put(source, role)
				s, e := AppendSignoff(d.root, d.slug, SignoffOptions{Review: true, Agent: "hermes-1", Status: "accept"})
				if e != nil || s.Triage != TriageReady {
					t.Fatal(s, e)
				}
				d.put(source, "---\n"+key+": outsider\n---\n")
				d.commit("Unresolved role")
				if s := d.status(true, TriageReady); !slices.Equal(s.Participants, d.current) {
					t.Fatal(s)
				}
			})
		}
	}
}

func TestManualFinalVotes(t *testing.T) {
	for _, test := range []string{"collapsed", "separate", "unsigned separate", "ineligible", "changed", "lost", "archived", "missing consensus", "legacy"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "fast")
			final := d.document(filed("codex-1", "accept"))
			if test == "unsigned separate" || test == "collapsed" {
				final = d.document("")
			}
			d.put("FINAL.md", final)
			if test == "collapsed" || test == "missing consensus" || test == "legacy" {
				d.remove("consensus.md")
			}
			d.commit("File FINAL")
			if test == "legacy" {
				if _, e := Status(d.root, d.slug, false); !os.IsNotExist(e) {
					t.Fatal(e)
				}
				return
			}
			d.drop()
			switch test {
			case "collapsed", "missing consensus":
				s := d.status(false, TriagePartial)
				if filepath.Base(s.Path) != "FINAL.md" {
					t.Fatal(s)
				}
				for _, id := range d.current {
					s, e := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: id, Status: "accept"})
					if e != nil || filepath.Base(s.Path) != "FINAL.md" {
						t.Fatal(s, e)
					}
				}
				if len(d.status(false, TriageReady).Missing) > 0 {
					t.Fatal("missing vote")
				}
				if _, _, e := Finalize(d.root, d.slug, FinalizeOptions{}); e == nil {
					t.Fatal("accepted incomplete FINAL content")
				}
			case "unsigned separate", "separate":
				s := d.status(false, TriagePartial)
				if len(s.Missing) != 2 {
					t.Fatal(s)
				}
			case "archived":
				d.put("closed-draft.md", final)
				d.remove("FINAL.md")
				d.commit("Archive signed FINAL")
				d.status(false, TriagePartial)
			case "lost":
				d.remove("FINAL.md")
				s := d.status(false, TriageMalformed)
				if !slices.Contains(s.Errors, "missing historical signoff for codex-1") {
					t.Fatal(s)
				}
			case "ineligible":
				d.put("FINAL.md", final+filed("outsider", "accept"))
				d.status(false, TriageMalformed)
			case "changed":
				d.put("FINAL.md", strings.Replace(final, "## Signoffs", "Changed.\n## Signoffs", 1))
				d.status(false, TriageMalformed)
			}
		})
	}
}

func (d *manualDeck) returnMember(id string) {
	d.t.Helper()
	prior := "round-01/hermes-1.md"
	headings := "\n## Summary\n\nChecked.\n\n## Proposed approach\n\nRead.\n\n## Concerns / open questions\n\nNone.\n\n## Risks\n\nNone.\n\n## Existing alternatives\n\nChecked.\n"
	round := func(agent, extra string) string {
		return "---\nidea: " + d.slug + "\nagent: " + agent + "\nround: 1\n" + extra + "---\n" + headings
	}
	d.put(prior, round("hermes-1", ""))
	p := "round-01/" + id + ".md"
	d.put(p, round(id, "catch-up: true\njoin-from: round-02\nread-priors: ["+prior+"]\n"))
	c := d.commit("File catch-up")
	admission := recordObject{"agent": id, "kind": "catch-up", "evidence": []recordObject{d.passage(c, p, "join-from: round-02")}}
	next := append(slices.Clone(d.current), id)
	if slices.Contains(d.initial, id) {
		next = slices.Clone(d.initial)
	}
	ch := d.change(d.current, next, "return", "Who can return for round two?", "Readmit "+id+".", []recordObject{admission})
	d.changes = append(d.changes, ch)
	d.prompt(next)
	d.publish()
}

func TestManualVetoOccurrenceAndReturn(t *testing.T) {
	d := newManualDeck(t, "deliberation")
	p := "consensus.md"
	veto := filed("codex-1", "block")
	raw := d.document(veto + filed("hermes-1", "accept") + filed("r", "accept"))
	d.put(p, raw)
	d.role = "r"
	d.prompt(d.current)
	d.commit("File original veto")
	d.drop()
	s := d.status(false, TriageBlocked)
	if len(s.Retained) != 1 || s.Signoffs[0].Status != "block" {
		t.Fatal(s)
	}
	id := obligation("veto", "codex-1", p, strings.TrimSpace(veto))
	quote := "Resolve the branch veto."
	authority := d.relay("close", "Veto", "Which veto can close?", quote, recordObject{"idea": d.slug, "id": id})
	qp := d.proofRound(2, "hermes-1", quote+" "+id)
	q := d.commit("Quote owner")
	repair := "Verified the repair for " + id
	rp := d.proofRound(3, "hermes-1", repair)
	r := d.commit("Check repair")
	d.dispositions = append(d.dispositions, recordObject{"id": id, "kind": "owner-ruling", "authority": authority, "rationale": repair, "evidence": []recordObject{d.passage(q, qp, quote), d.passage(r, rp, repair)}})
	d.publish()
	s = d.status(false, TriageReady)
	if s.Signoffs[0].Status != "block" || d.read(p) != raw {
		t.Fatal(s)
	}
	d.returnMember("codex-1")
	s = d.status(false, TriagePartial)
	if !slices.Equal(s.Missing, []string{"codex-1"}) {
		t.Fatal(s)
	}
	d.put(p, raw+veto)
	d.commit("File second identical veto")
	d.status(false, TriageBlocked)
	next := []string{"hermes-1", "r"}
	ch := d.change(d.current, next, "departure-2", "Who leaves the second cycle?", "Release codex-1.", []recordObject{})
	d.changes = append(d.changes, ch)
	d.prompt(next)
	d.publish()
	s = d.status(false, TriageBlocked)
	if !slices.Equal(s.Retained, []string{id + ": veto from " + p}) || len(s.Signoffs) != 4 {
		t.Fatal(s)
	}
	d.dispositions = append(d.dispositions, d.dispositions[0])
	d.publish()
	if _, e := Status(d.root, d.slug, false); e == nil || e.Error() != "manual membership: invalid disposition for "+id {
		t.Fatal(e)
	}
}

func TestManualEligibilityAcrossReturn(t *testing.T) {
	for _, test := range []string{"before admission", "during absence", "fresh vote", "reservation", "consensus reopen", "changed slug", "other dropout", "reused ruling", "archived ruling", "copied ruling", "reattested ruling", "fresh removal", "explicit next decision", "ambiguous next decision"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "standard")
			p := "consensus.md"
			if test == "before admission" {
				d.put(p, d.document(filed("outsider", "accept")))
				d.commit("File before admission")
			}
			if test == "reservation" {
				d.put(p, d.document(filed("codex-1", "reserve")+filed("hermes-1", "accept")+filed("r", "accept")))
				d.commit("File reservation")
			}
			if test == "consensus reopen" {
				d.put(p, d.document(filed("codex-1", "block")))
				d.commit("File veto")
			}
			if test == "other dropout" {
				next := d.current[1:]
				ch := d.change(d.current, next, "other dropout", "Who must leave?", "Release codex-1 for this cycle. Another agent had a participant-failure-v1 dropout.", []recordObject{})
				d.changes = append(d.changes, ch)
				d.prompt(next)
				d.publish()
			} else {
				d.drop()
			}
			if test == "consensus reopen" {
				archive, e := Reopen(d.root, d.slug, ReopenOptions{Reason: "Check the branch.\n" + filed("outsider", "accept")})
				if e != nil {
					t.Fatal(e)
				}
				d.put(p, d.document(filed("hermes-1", "accept")+filed("r", "accept")))
				d.commit("Publish CLI archive and replacement")
				s := d.status(false, TriageBlocked)
				if len(s.Retained) != 1 || archive == "" {
					t.Fatal(s)
				}
				return
			}
			if test == "changed slug" {
				d.put("00-prompt.md", strings.Replace(d.read("00-prompt.md"), "idea: "+d.slug, "idea: edited", 1))
				writeFile(t, filepath.Join(d.root, "parley-deck/ideas/a-shadow/00-prompt.md"), "---\nidea: "+d.slug+"\nparticipants: [r]\n---\n")
				before := d.read(p)
				_, e := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: "r", Status: "accept"})
				if e == nil || e.Error() != "manual membership: prompt differs from recorded membership" || before != d.read(p) {
					t.Fatal(e)
				}
				if _, e := Status(d.root, "edited", false); e == nil {
					t.Fatal("selected alias")
				}
				return
			}
			if test == "reservation" {
				d.status(false, TriageReserved)
				return
			}
			if test == "during absence" {
				d.put(p, d.document(filed("codex-1", "accept")))
				d.commit("File during absence")
			}
			id := "codex-1"
			if test == "before admission" {
				id = "outsider"
			}
			d.returnMember(id)
			if test == "before admission" || test == "during absence" {
				d.status(false, TriageMalformed)
				return
			}
			if test == "other dropout" {
				s := d.status(false, TriagePartial)
				if !slices.Equal(s.Participants, d.initial) {
					t.Fatal(s)
				}
				return
			}
			if test == "fresh vote" {
				s, e := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: id, Status: "accept"})
				if e != nil || len(s.Errors) != 0 {
					t.Fatal(s, e)
				}
				return
			}
			old := d.changes[0]["authority"].(quota.Authority)
			next := []string{"hermes-1", "r"}
			ch := d.change(d.current, next, "again", "Who leaves this later cycle?", "Release codex-1.", []recordObject{})
			if test == "explicit next decision" || test == "ambiguous next decision" {
				// Use a new retrospective decision first filed at the preceding transition.
				base := d.git("rev-parse", "HEAD~2")
				d.git("reset", "--hard", "HEAD~1")
				text := "The owner answered: Release codex-1. From codex-1, hermes-1, r remove codex-1 next."
				if test == "ambiguous next decision" {
					text = "The owner answered: Release codex-1."
				}
				d.put("organizer-notes.md", text)
				d.git("add", "-A")
				d.git("commit", "--amend", "--no-edit", "-q")
				prev := d.git("rev-parse", "HEAD")
				if prev == base {
					t.Fatal("missing separate decision")
				}
				d.prompt(next)
				d.commit("Second departure")
				ch = d.change(d.initial, next, "retro", "Which change follows the return?", "Release codex-1.", []recordObject{})
				ch["prior_ruling"] = d.passage(prev, "organizer-notes.md", text)
			} else if test != "fresh removal" {
				a := ch["authority"].(quota.Authority)
				switch test {
				case "reused ruling":
					a = old
				case "copied ruling", "archived ruling":
					p := old.Path
					if test == "archived ruling" {
						p = strings.Replace(p, "/inbox/", "/inbox/archived/", 1)
					} else {
						p = strings.Replace(p, "departure", "copied", 1)
					}
					writeFile(t, filepath.Join(d.root, p), d.git("show", old.Commit+":"+old.Path)+"\n")
					a = old
					a.Path = p
					a.Commit = d.commit("Copy earlier ruling")
				case "reattested ruling":
					ch = d.change(d.current, next, "repeat", "Who leaves this cycle?", "Release codex-1.", []recordObject{})
					a = ch["authority"].(quota.Authority)
				}
				ch["authority"] = a
			}
			d.prompt(next)
			d.changes = append(d.changes, ch)
			d.publish()
			if test == "fresh removal" || test == "explicit next decision" {
				d.status(false, TriagePartial)
			} else {
				_, e := Status(d.root, d.slug, false)
				if e == nil || e.Error() != "manual membership: invalid owner authority" {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestManualFindingDisposition(t *testing.T) {
	for _, test := range []string{"open", "resolved", "independent", "execution implementer", "unsupported", "negated", "other finding"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "standard")
			d.role = "r"
			d.prompt(d.current)
			finding := "### [MAJOR] Fix the report"
			p := "review/round-01/codex-1.md"
			d.put(p, finding+"\n")
			d.commit("File finding")
			d.drop()
			id := obligation("finding", "codex-1", p, finding)
			if test == "open" {
				s := d.status(false, TriageBlocked)
				if !slices.Equal(s.Retained, []string{id + ": finding from " + p}) {
					t.Fatal(s)
				}
				return
			}
			who := "hermes-1"
			if test == "independent" {
				who = "r"
			}
			if test == "execution implementer" {
				d.put("IMPLEMENTATION.md", "---\nimplementer: hermes-1\n---\n")
			}
			text := "Resolved " + id
			switch test {
			case "unsupported":
				text = id
			case "negated":
				text = "Not resolved " + id
			case "other finding":
				text = "Resolved the other finding"
			}
			rp := d.proofRound(2, who, text)
			c := d.commit("Review finding")
			d.dispositions = append(d.dispositions, recordObject{"id": id, "kind": "resolved", "rationale": "The review checks the report.", "evidence": []recordObject{d.passage(c, rp, text)}})
			d.publish()
			if test == "resolved" {
				d.status(false, TriagePartial)
			} else {
				_, e := Status(d.root, d.slug, false)
				if e == nil || e.Error() != "manual membership: invalid disposition for "+id {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestManualValidCollapsedFinalize(t *testing.T) {
	d := newManualDeck(t, "fast")
	d.remove("consensus.md")
	raw := "---\nidea: " + d.slug + "\nstatus: final\n---\n"
	for _, section := range protocol.RequiredFinalSections {
		raw += "\n" + section + "\n\nRead the record.\nCheck each vote.\nKeep the archive.\n"
	}
	raw += "\n## Signoffs\n" + filed("hermes-1", "accept") + filed("r", "accept")
	d.put("FINAL.md", raw)
	d.drop()
	d.status(false, TriageReady)
	path, s, e := Finalize(d.root, d.slug, FinalizeOptions{})
	if e != nil || s.Triage != TriageReady || filepath.Base(path) != "FINAL.md" || d.read("FINAL.md") != raw {
		t.Fatal(path, s, e)
	}
}

func TestManualDuplicateOwnerAndKickoffDrop(t *testing.T) {
	d := newManualDeck(t, "deliberation")
	d.put("round-01/outsider.md", "---\nagent: outsider\nround: 1\nidea: "+d.slug+"\n---\n")
	d.put("00-prompt.md", strings.Replace(d.read("00-prompt.md"), "track:", "excluded: [outsider]\ntrack:", 1))
	d.put("consensus.md", d.document(filed("outsider", "accept")))
	d.commit("File outsider vote")
	d.drop()
	s := d.status(false, TriageMalformed)
	if !strings.Contains(strings.Join(s.Errors, " "), "unrecorded historical signoff for outsider") {
		t.Fatal(s)
	}
}

func TestManualOpaqueReasonAndAmbiguousBoundary(t *testing.T) {
	d := newManualDeck(t, "standard")
	base := d.document(filed("codex-1", "block"))
	d.put("consensus.md", base)
	d.commit("File veto")
	d.drop()
	d.put("round-01-consensus-aborted-01.md", base+filed("hermes-1", "accept")+"\n\n## Reopen reason\n\nSigned note or reason.\n\n## Reopen reason\n\nActual reason.\n")
	d.put("consensus.md", d.document(filed("r", "accept")))
	d.commit("Ambiguous append and reopen")
	d.status(false, TriageMalformed)
}

func TestManualApprovalAfterReturn(t *testing.T) {
	for _, status := range []string{"accept", "reserve"} {
		t.Run(status, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			d.put("consensus.md", d.document(filed("codex-1", status)+filed("hermes-1", "accept")+filed("r", "accept")))
			d.commit("File original votes")
			d.drop()
			d.returnMember("codex-1")
			want := TriageReady
			if status == "reserve" {
				want = TriageReserved
			}
			s := d.status(false, want)
			before := d.read("consensus.md")
			_, err := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: "codex-1", Status: "accept"})
			if len(s.Signoffs) != 3 || err == nil || err.Error() != "participant codex-1 already signed" || d.read("consensus.md") != before {
				t.Fatal(s, err)
			}
		})
	}
}

func TestManualMergeRetainsParentObligations(t *testing.T) {
	for _, order := range []string{"departure first", "review first"} {
		t.Run(order, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			d.put("consensus.md", d.document(filed("hermes-1", "accept")+filed("r", "accept")))
			base := d.commit("File current signoffs")
			d.git("checkout", "-qb", "departure")
			d.drop()
			d.git("checkout", "-qb", "review", base)
			archive := "consensus-cycle-01.md"
			vote := filed("codex-1", "block")
			d.put(archive, d.document(vote))
			finding := "### [CRITICAL] Check the result"
			round := d.proofRound(1, "codex-1", finding)
			d.commit("File review")
			first, second := "departure", "review"
			if order == "review first" {
				first, second = second, first
			}
			d.git("checkout", "-q", first)
			d.git("merge", "-q", "--no-edit", second)
			result := d.status(false, TriageBlocked)
			want := []string{
				obligation("veto", "codex-1", archive, strings.TrimSpace(vote)) + ": veto from " + archive,
				obligation("finding", "codex-1", round, finding) + ": finding from " + round,
			}
			slices.Sort(want)
			slices.Sort(result.Retained)
			if len(result.Errors) != 0 || !slices.Equal(result.Retained, want) {
				t.Fatal(result)
			}
		})
	}
}

func TestManualWorkspaceRefresh(t *testing.T) {
	d := newManualDeck(t, "deliberation")
	d.drop()
	for _, edited := range []bool{false, true} {
		if edited {
			d.prompt(d.initial)
		}
		trace := filepath.Join(t.TempDir(), "git.json")
		t.Setenv("GIT_TRACE2_EVENT", trace)
		workspace, err := protocol.ReadWorkspaceStatus(d.root)
		raw, readErr := os.ReadFile(trace)
		if readErr != nil || strings.Count(string(raw), `"name":"ls-files"`) != 1 {
			t.Fatalf("workspace index reads = %d, err=%v", strings.Count(string(raw), `"name":"ls-files"`), readErr)
		}
		if err != nil || len(workspace.Ideas) != 1 {
			t.Fatal(workspace, err)
		}
		idea := workspace.Ideas[0]
		_, err = Status(d.root, d.slug, false)
		if edited {
			if idea.QuotaPending != "manual membership: prompt differs from recorded membership" || err == nil || err.Error() != idea.QuotaPending {
				t.Fatal(idea, err)
			}
		} else if err != nil || idea.QuotaPending != "" || !slices.Equal(idea.Participants, d.current) {
			t.Fatal(idea, err)
		}
	}
}

func TestManualProtectedSuffixRefusesAppend(t *testing.T) {
	for _, target := range []string{"consensus.md", "round-01-consensus-aborted-01.md"} {
		for _, extra := range []string{"## Addendum\n", "Extra text.\n", "Status: accept\n"} {
			t.Run(target+"/"+strings.TrimSpace(extra), func(t *testing.T) {
				d := newManualDeck(t, "deliberation")
				base := d.document(filed("codex-1", "accept"))
				d.put("consensus.md", base)
				d.commit("File original vote")
				d.drop()
				raw := base + filed("hermes-1", "accept") + extra
				if target != "consensus.md" {
					raw += "\n\n## Reopen reason\n\nCheck again.\n"
					d.put("consensus.md", d.document(""))
				}
				d.put(target, raw)
				d.status(false, TriageMalformed)
				before := d.read("consensus.md")
				if _, err := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: "r", Status: "accept"}); err == nil || d.read("consensus.md") != before || d.read(target) != raw {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestManualBlankLineAfterVote(t *testing.T) {
	d := newManualDeck(t, "deliberation")
	base := d.document(filed("codex-1", "block"))
	d.put("consensus.md", base)
	d.commit("File original vote")
	d.drop()
	before := d.status(false, TriageBlocked)
	d.put("consensus.md", base+"\n")
	after := d.status(false, TriageBlocked)
	if !slices.Equal(before.Signoffs, after.Signoffs) || !slices.Equal(before.Retained, after.Retained) {
		t.Fatal(after)
	}
}

func TestManualSyntaxOnRequestedDecision(t *testing.T) {
	for _, review := range []bool{false, true} {
		for _, otherPresent := range []bool{false, true} {
			t.Run(fmt.Sprint(review, otherPresent), func(t *testing.T) {
				d := newManualDeck(t, "deliberation")
				target, other := "consensus.md", "review/consensus.md"
				if review {
					target, other = other, target
				}
				base := d.document(filed("codex-1", "accept"))
				d.put(target, base)
				if otherPresent {
					d.put(other, d.document(""))
				} else if review {
					d.remove(other)
				}
				d.commit("File original decision")
				d.drop()
				for _, tc := range []struct{ status, diag string }{
					{"bogus", `unknown signoff status "bogus"`},
					{"reserve", "notes are required for " + StatusReservations},
					{"block\nNotes: Check.", "counter-proposal is required for " + StatusBlock},
				} {
					raw := base + strings.Replace(filed("hermes-1", "accept"), "Status: accept", "Status: "+tc.status, 1)
					d.put(target, raw)
					line := protocol.ParseSignoffDocument(target, raw).Signoffs[1].Line
					s := d.status(review, TriageMalformed)
					if !slices.Equal(s.Errors, []string{fmt.Sprintf("line %d: %s", line, tc.diag)}) {
						t.Fatal(s.Errors)
					}
					if otherPresent {
						d.status(!review, TriagePartial)
					} else if _, err := Status(d.root, d.slug, !review); !os.IsNotExist(err) {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

func TestManualSecondProtectedVote(t *testing.T) {
	d := newManualDeck(t, "deliberation")
	d.initial = []string{"codex-1", "d", "hermes-1", "r"}
	d.prompt(d.initial)
	d.git("add", "-A")
	d.git("commit", "--amend", "--no-edit", "-q")
	d.kickoff = d.git("rev-parse", "HEAD")
	first := d.document(filed("codex-1", "accept"))
	second := first + filed("d", "reserve")
	d.put("consensus.md", second)
	d.commit("File two votes")
	d.drop()
	next := d.current[1:]
	ch := d.change(d.current, next, "second", "Who leaves this review?", "Release d.", []recordObject{})
	d.changes = append(d.changes, ch)
	d.prompt(next)
	d.publish()
	line := protocol.ParseSignoffDocument("", second).Signoffs[1].Line
	for _, tc := range []struct{ raw, want string }{
		{first, "missing historical signoff for d"},
		{strings.Replace(second, "Check the release.", "Check the report.", 1), fmt.Sprintf("line %d: unrecorded historical signoff for d", line)},
	} {
		d.put("consensus.md", tc.raw)
		s := d.status(false, TriageMalformed)
		if !slices.Equal(s.Errors, []string{tc.want}) {
			t.Errorf("errors=%v want %s", s.Errors, tc.want)
		}
	}
}

func TestManualMutationWithMissingSource(t *testing.T) {
	for _, source := range []string{"00-prompt.md", "directory"} {
		t.Run(source, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			d.drop()
			want := "manual membership: prompt differs from recorded membership"
			if source == "directory" {
				if err := os.RemoveAll(filepath.Join(d.root, d.base)); err != nil {
					t.Fatal(err)
				}
				want = "manual membership: history changed"
			} else {
				d.remove(source)
			}
			tree := func() string {
				return d.git("diff", "--binary", "HEAD") + "\n" + d.git("ls-files", "--others", "--exclude-standard")
			}
			before := tree()
			for name, run := range map[string]func() error{
				"status": func() error { _, err := Status(d.root, d.slug, false); return err },
				"draft":  func() error { _, err := Draft(d.root, d.slug, DraftOptions{}); return err },
				"append": func() error {
					_, err := AppendSignoff(d.root, d.slug, SignoffOptions{Agent: "r", Status: "accept"})
					return err
				},
				"finalize": func() error { _, _, err := Finalize(d.root, d.slug, FinalizeOptions{}); return err },
				"reopen":   func() error { _, err := Reopen(d.root, d.slug, ReopenOptions{Reason: "Check again."}); return err },
			} {
				if err := run(); err == nil || err.Error() != want || before != tree() {
					t.Errorf("%s: %v, want %s and identical tree", name, err, want)
				}
			}
		})
	}
}

func TestManualDuplicateReviewerRole(t *testing.T) {
	for _, source := range []string{"IMPLEMENTATION.md", "FINAL.md"} {
		for _, key := range []string{"implementer", "drafted-by"} {
			t.Run(source+"/"+key, func(t *testing.T) {
				d := newManualDeck(t, "standard")
				d.drop()
				d.put(source, "---\n"+key+": r\n"+key+": r\n---\n")
				if _, err := Status(d.root, d.slug, true); err == nil || err.Error() != "manual membership: prompt differs from recorded membership" {
					t.Fatal(err)
				}
				d.commit("Save duplicate role")
				if _, err := Status(d.root, d.slug, true); err == nil || err.Error() != "manual membership: invalid field "+key {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestManualReopenReasonAtFirstAppearance(t *testing.T) {
	for _, test := range []string{"unsigned", "before kickoff", "unknown source", "signed veto"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			p := "round-01-consensus-aborted-01.md"
			base := d.document("")
			if test == "signed veto" {
				base = d.document(filed("codex-1", "block")) + "\n## Reopen reason\n\nPart of the signed record.\n"
			}
			archive := base + "\n\n## Reopen reason\n\nCheck again." + filed("codex-1", "block")
			if test == "before kickoff" || test == "unknown source" {
				d.remove("00-prompt.md")
				if test == "unknown source" {
					d.remove("consensus.md")
				}
				d.git("add", "-A")
				d.git("commit", "--amend", "--no-edit", "-q")
				d.put(p, archive)
				d.put("consensus.md", d.document(filed("hermes-1", "accept")+filed("r", "accept")))
				d.commit("Archive before kickoff")
				d.prompt(d.initial)
				d.kickoff = d.commit("Kickoff")
			} else {
				d.put("consensus.md", base)
				d.commit("File source")
				d.put(p, archive)
				d.put("consensus.md", d.document(filed("hermes-1", "accept")+filed("r", "accept")))
				d.commit("Reopen")
			}
			d.drop()
			switch test {
			case "unknown source":
				s := d.status(false, TriageMalformed)
				line := protocol.ParseSignoffDocument(p, archive).Signoffs[0].Line
				if !slices.Contains(s.Errors, fmt.Sprintf("line %d: unrecorded historical signoff for codex-1", line)) {
					t.Fatal(s)
				}
			case "signed veto":
				s := d.status(false, TriageBlocked)
				if len(s.Retained) != 1 {
					t.Fatal(s)
				}
			default:
				s := d.status(false, TriageReady)
				if len(s.Retained) != 0 {
					t.Fatal(s)
				}
			}
		})
	}
}

func TestManualReturnAfterQuotaHistory(t *testing.T) {
	for _, test := range []string{"kickoff", "downgrade", "incomplete", "unrelated identity", "missing authority"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "standard")
			d.drop()
			now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
			agent := "codex-1"
			if test == "unrelated identity" {
				agent = "other"
			}
			policy := quota.NewParticipantPolicy(nil, nil)
			first := quota.FailedAttempt{InvocationID: "attempt-1", Status: "failed", FailureClass: "process_failure", ObservedAt: now, Excerpt: "Process failed."}
			second := first
			second.InvocationID = "attempt-2"
			second.RetryOf = first.InvocationID
			second.ObservedAt = now.Add(5 * time.Second)
			evidence := quota.Evidence{InvocationID: second.InvocationID, RuleID: quota.ParticipantFailureRule, Provenance: "supervisor-terminal", Eligible: true, ObservedAt: second.ObservedAt, Excerpt: second.Excerpt, Failure: &quota.FailedStep{Idea: d.slug, Agent: agent, Step: "readiness", Attempts: []quota.FailedAttempt{first, second}}}
			before := append(slices.Clone(d.current), agent)
			members := []quota.Member{{ID: d.current[0], Usable: true}, {ID: d.current[1], Usable: true}, {ID: agent, Evidence: &evidence}}
			dec := quota.Evaluate(policy, before, members, quota.Roles{})
			k := quota.NewKickoff(d.slug, "run", policy, d.current, &dec, now)
			if test == "downgrade" {
				k = quota.NewKickoff(d.slug, "run", policy, before, nil, now)
				evidence.Failure.Step = "round-01/" + agent + ".md"
				dec = quota.Evaluate(policy, before, members, quota.Roles{})
				h := &quota.History{Kickoff: &k, Current: before, Known: before}
				b := quota.NewBatch(h, "run", "round-01", before, dec, now)
				d.put("quota-history/000001.json", jsonText(t, b))
				h.Current = dec.After
				h.Batches = []quota.Batch{b}
				h.Revision = 1
				off := quota.Policy{Scope: quota.KickoffAndMidIdea}
				quote := (quota.RevisionDirective{Participants: dec.After, Policy: off}).Text()
				a := d.relay("policy", "Policy", "Which policy applies?", quote, recordObject{})
				b = quota.NewRevision(h, "run", dec.After, off, quota.Revision{Authority: &a}, now)
				d.put("quota-history/000002.json", jsonText(t, b))
			}
			d.put(quota.KickoffFile, jsonText(t, k))
			if test == "incomplete" {
				d.put("quota-history/000002.json", "{}")
			}
			d.commit("Save prior quota history")
			if test != "incomplete" {
				h, err := quota.ReadHistory(filepath.Join(d.root, d.base))
				if err != nil || !h.Dropped(agent) {
					t.Fatalf("invalid fixture: %v", err)
				}
			}
			d.remove(quota.KickoffFile)
			if err := os.RemoveAll(filepath.Join(d.root, d.base, quota.HistoryDir)); err != nil {
				t.Fatal(err)
			}
			d.commit("Remove quota files")
			d.returnMember("codex-1")
			if test == "missing authority" {
				d.changes[1]["authority"] = d.changes[0]["authority"]
				d.publish()
			}
			if test == "unrelated identity" {
				d.status(false, TriagePartial)
				return
			}
			_, err := Status(d.root, d.slug, false)
			if err == nil {
				t.Fatal("accepted return")
			}
			if test != "missing authority" && err.Error() != "manual membership: invalid admission for codex-1" {
				t.Fatal(err)
			}
		})
	}
}

func TestManualStatusDiscovery(t *testing.T) {
	for _, test := range []string{"index only", "index mixed", "deleted", "unshallow", "third parent", "subdirectory"} {
		t.Run(test, func(t *testing.T) {
			d := newManualDeck(t, "deliberation")
			if test == "subdirectory" {
				if err := os.Mkdir(filepath.Join(d.root, "sub"), 0755); err != nil {
					t.Fatal(err)
				}
				d.git("mv", "parley-deck", "sub/parley-deck")
				d.git("commit", "--amend", "--no-edit", "-q")
				d.root = filepath.Join(d.root, "sub")
				d.kickoff = d.git("rev-parse", "HEAD")
			}
			d.drop()
			want := ""
			switch test {
			case "index mixed":
				d.put("quota-history/000001.json", "{}")
				d.git("add", d.base+"quota-history/000001.json")
				if err := os.RemoveAll(filepath.Join(d.root, d.base, quota.HistoryDir)); err != nil {
					t.Fatal(err)
				}
				want = "conflicting membership stores: both quota history and membership-history.json exist"
			case "index only":
				d.git("reset", "--soft", "HEAD^")
				d.remove("membership-history.json")
				want = "manual membership: history changed"
			case "deleted", "unshallow":
				d.remove("membership-history.json")
				d.commit("Remove record")
				want = "manual membership: history changed"
				if test == "unshallow" {
					dest := filepath.Join(t.TempDir(), "copy")
					d.git("clone", "--depth", "1", "file://"+filepath.ToSlash(d.root), dest)
					d.root = dest
					ws, err := protocol.ReadWorkspaceStatus(dest)
					if err != nil || len(ws.Ideas) != 1 || ws.Ideas[0].Recorded {
						t.Fatal(ws, err)
					}
					d.status(false, TriagePartial)
					d.git("fetch", "--unshallow")
				}
			case "third parent":
				tip := d.git("rev-parse", "HEAD")
				tree := d.git("rev-parse", d.kickoff+"^{tree}")
				left := d.git("commit-tree", tree, "-p", d.kickoff, "-m", "Left")
				right := d.git("commit-tree", tree, "-p", d.kickoff, "-m", "Right")
				merge := d.git("commit-tree", d.git("rev-parse", "HEAD^{tree}"), "-p", left, "-p", right, "-p", tip, "-m", "Merge")
				d.git("reset", "--hard", merge)
			}
			ws, err := protocol.ReadWorkspaceStatus(d.root)
			if err != nil || len(ws.Ideas) != 1 || !ws.Ideas[0].Recorded || ws.Ideas[0].QuotaPending != want {
				t.Fatal(ws, err)
			}
			s, err := Status(d.root, d.slug, false)
			if want != "" {
				if err == nil || err.Error() != want || len(ws.Ideas[0].Participants) != 0 {
					t.Fatal(s, err)
				}
			} else if err != nil || s.Triage != TriagePartial || !slices.Equal(s.Participants, ws.Ideas[0].Participants) {
				t.Fatal(s, err)
			}
		})
	}
}

func TestManualTreeEntryReplacement(t *testing.T) {
	t.Run("historical vote and finding", func(t *testing.T) {
		d := newManualDeck(t, "deliberation")
		d.initial = []string{"c", "hermes-1", "r"}
		d.prompt(d.initial)
		d.remove("consensus.md")
		const round = "review/round-01/c.md"
		d.put("consensus.md/placeholder", "")
		d.put(round+"/placeholder", "")
		d.git("add", "-A")
		d.git("commit", "--amend", "--no-edit", "-q")
		d.kickoff = d.git("rev-parse", "HEAD")

		d.git("rm", "-qr", d.base+"consensus.md", d.base+round)
		vote := filed("c", "block")
		finding := "### [CRITICAL] Check the result"
		d.put("consensus.md", d.document(vote))
		d.proofRound(1, "c", finding)
		d.commit("File the vote and finding")
		d.drop()
		d.put("consensus.md", d.document(filed("hermes-1", "accept")+filed("r", "accept")))
		d.git("commit", "--amend", "-qa", "--no-edit")

		s := d.status(false, TriageMalformed)
		if !slices.Equal(s.Errors, []string{"missing historical signoff for c"}) {
			t.Errorf("errors = %v", s.Errors)
		}
		want := []string{
			obligation("veto", "c", "consensus.md", strings.TrimSpace(vote)) + ": veto from consensus.md",
			obligation("finding", "c", round, finding) + ": finding from " + round,
		}
		slices.Sort(want)
		slices.Sort(s.Retained)
		if !slices.Equal(s.Retained, want) {
			t.Errorf("retained = %v, want %v", s.Retained, want)
		}
	})

	t.Run("conflicting entry in HEAD", func(t *testing.T) {
		d := newManualDeck(t, "deliberation")
		d.drop()
		d.put("quota-history/placeholder", "")
		d.commit("File directory")
		d.git("rm", "-qr", d.base+quota.HistoryDir)
		d.put(quota.HistoryDir, "")
		d.commit("Replace directory with file")
		d.git("rm", "-q", d.base+quota.HistoryDir)

		_, err := Status(d.root, d.slug, false)
		if err == nil || err.Error() != "conflicting membership stores: both quota history and membership-history.json exist" {
			t.Fatalf("unexpected status error: %v", err)
		}
	})

	t.Run("historical review symlink", func(t *testing.T) {
		d := newManualDeck(t, "deliberation")
		d.put("review/placeholder", "00-prompt.md")
		commit := d.commit("File review directory")
		target := d.git("rev-parse", commit+":"+d.base+"review/placeholder")
		d.git("rm", "-qr", d.base+"review")
		// Record a symlink in Git on hosts without filesystem symlink support.
		d.git("update-index", "--add", "--cacheinfo", "120000,"+target+","+d.base+"review")
		d.git("commit", "-qm", "Replace review directory with symlink")
		d.drop()

		_, err := Status(d.root, d.slug, false)
		if err == nil || err.Error() != "manual membership: invalid evidence "+d.base+"review" {
			t.Fatalf("unexpected status error: %v", err)
		}
	})
}
