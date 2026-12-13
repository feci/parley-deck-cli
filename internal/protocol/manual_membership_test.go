package protocol

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"parley-deck-cli/internal/quota"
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

type historyFixture struct {
	t                               *testing.T
	root, dir, base, kickoff, relay string
	change                          manualChange
}

func (f *historyFixture) git(args ...string) string {
	f.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", f.root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_COMMITTER_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	out, e := cmd.CombinedOutput()
	if e != nil {
		f.t.Fatalf("git %v: %s (%v)", args, out, e)
	}
	return strings.TrimSpace(string(out))
}
func (f *historyFixture) write(p, raw string) {
	f.t.Helper()
	p = filepath.Join(f.root, p)
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		f.t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(raw), 0600); e != nil {
		f.t.Fatal(e)
	}
}
func (f *historyFixture) prompt(ids, extra string) {
	f.write(f.base+"00-prompt.md", "---\nidea: probe\ntrack: standard\nparticipants: ["+ids+"]\n"+extra+"---\n")
}
func (f *historyFixture) commit() string {
	f.t.Helper()
	f.git("add", "-A")
	f.git("commit", "-qm", "Record", "--allow-empty")
	return f.git("rev-parse", "HEAD")
}
func (f *historyFixture) history() manualHistory {
	return manualHistory{Version: 1, Idea: "probe", Kickoff: f.kickoff, Changes: []manualChange{f.change}, Dispositions: []manualDisposition{}}
}
func (f *historyFixture) record(h manualHistory) string {
	b, e := json.Marshal(h)
	if e != nil {
		f.t.Fatal(e)
	}
	f.write(f.base+manualFilename, string(b))
	return f.commit()
}
func newHistoryFixture(t *testing.T, roles string) *historyFixture {
	f := &historyFixture{t: t, root: t.TempDir(), base: "parley-deck/ideas/probe/"}
	f.dir = filepath.Join(f.root, f.base)
	f.git("init", "-q")
	f.prompt("a, b, c", roles)
	f.kickoff = f.commit()
	f.change = manualChange{Before: []string{"a", "b", "c"}, After: []string{"a", "b"}, Admissions: []manualAdmission{}}
	f.relay = "parley-deck/inbox/user-to-a_probe_departure.md"
	f.write(f.relay, "---\nfrom: user\nto: a\nidea: probe\ndate: 2026-12-12\n---\nRelayed by the owner's session.\n\n> Question: Which member leaves?\n> Selected: Remove c.\n\n## Membership decision\n\n```json\n{\"idea\":\"probe\",\"before\":[\"a\",\"b\",\"c\"],\"after\":[\"a\",\"b\"],\"admissions\":[]}\n```\n")
	c := f.commit()
	a, e := quota.BindAuthority(f.root, "probe", f.relay, c, "Remove c.")
	if e != nil {
		t.Fatal(e)
	}
	f.change.Authority = a
	return f
}
func (f *historyFixture) check(dir string, want error) {
	f.t.Helper()
	current, known, e := QuotaMembers(dir, []string{"outsider"})
	if want != nil {
		if current != nil || known != nil || e == nil || e.Error() != want.Error() {
			f.t.Fatalf("got %v, %v, %v; want %v", current, known, e, want)
		}
		return
	}
	if e != nil || !slices.Equal(current, []string{"a", "b"}) || !slices.Equal(known, []string{"a", "b", "c"}) {
		f.t.Fatal(current, known, e)
	}
}

func TestManualReplay(t *testing.T) {
	for _, test := range []string{"facilitator", "organizer", "no authority", "different facilitator", "wrong organizer", "nonparticipant organizer", "duplicate facilitator", "conflicting roles", "lenses", "bad role", "duplicate roster", "no-op", "extra admission", "outsider initial", "outsider after", "omitted reversal", "track drift", "wrong kickoff", "worktree edit", "worktree delete", "committed delete", "symlink", "index only", "retry", "unrelated commit", "wrong selection", "same P", "relay after T", "relay at T", "escape", "wrong mode", "wrong blob", "bad digest", "alias", "non-Git", "shallow", "live roster", "live track", "committed roster divergence", "unknown key", "malformed predecessor", "truncation", "rewrite", "wrong from", "wrong to", "wrong idea", "mismatched JSON"} {
		t.Run(test, func(t *testing.T) {
			roles := "facilitator: a\n"
			switch test {
			case "organizer":
				roles = "organizer: a\n"
			case "no authority":
				roles = ""
			case "wrong organizer":
				roles = "organizer: b\n"
			case "nonparticipant organizer":
				roles = "organizer: outsider\n"
			case "different facilitator":
				roles = "facilitator: b\n"
			case "duplicate facilitator":
				roles += roles
			case "conflicting roles":
				roles += "organizer: b\n"
			case "bad role":
				roles = "organizer: [a]\n"
			case "lenses":
				roles = "roles:\n  a: organizer\n"
			case "duplicate roster":
				roles += "participants: [a, b, c]\n"
			}
			f := newHistoryFixture(t, roles)
			h := f.history()
			roleFile := f.base + "00-prompt.md"
			rec := f.base + manualFilename
			expected := error(nil)
			switch test {
			case "no authority", "wrong organizer", "nonparticipant organizer", "different facilitator", "duplicate facilitator", "conflicting roles", "lenses", "bad role":
				expected = manualAuthorityError
			case "duplicate roster":
				expected = manualField("participants")
			case "outsider initial":
				h.Changes[0].Before[0] = "outsider"
				expected = manualTransitionError
			case "outsider after":
				h.Changes[0].After[0] = "outsider"
				expected = manualTransitionError
			case "no-op":
				h.Changes[0].After = h.Changes[0].Before
				expected = manualTransitionError
			case "wrong kickoff":
				h.Kickoff = f.change.Authority.Commit
				expected = manualTransitionError
			case "extra admission":
				h.Changes[0].Admissions = []manualAdmission{{Agent: "c", Kind: "catch-up", Evidence: []manualPassage{{f.kickoff, roleFile, "idea: probe"}}}}
				expected = manualAuthorityError
			case "wrong selection":
				h.Changes[0].Authority.Quote = "Which member leaves?"
				expected = manualAuthorityError
			case "escape":
				h.Changes[0].Authority.Path = "parley-deck/inbox/../" + filepath.Base(f.relay)
				expected = manualEvidence(h.Changes[0].Authority.Path)
			case "wrong blob":
				h.Changes[0].Authority.Blob = f.kickoff
				expected = manualEvidence(f.relay)
			case "bad digest":
				h.Changes[0].Authority.SHA256 = strings.Repeat("0", 64)
				expected = manualEvidence(f.relay)
			case "wrong mode":
				os.Remove(filepath.Join(f.root, f.relay))
				if e := os.Symlink("elsewhere", filepath.Join(f.root, f.relay)); e != nil {
					t.Skip(e)
				}
				h.Changes[0].Authority.Commit = f.commit()
				expected = manualEvidence(f.relay)
			case "wrong from", "wrong to", "wrong idea", "mismatched JSON":
				raw, e := os.ReadFile(filepath.Join(f.root, f.relay))
				if e != nil {
					t.Fatal(e)
				}
				fields := map[string][2]string{"wrong from": {"from: user", "from: a"}, "wrong to": {"to: a", "to: b"}, "wrong idea": {"idea: probe", "idea: other"}, "mismatched JSON": {`"after":["a","b"]`, `"after":["b","a"]`}}
				parts := fields[test]
				s := strings.Replace(string(raw), parts[0], parts[1], 1)
				f.write(f.relay, s)
				a := &h.Changes[0].Authority
				a.Commit = f.commit()
				a.Blob = f.git("rev-parse", a.Commit+":"+f.relay)
				a.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(s)))
				expected = manualAuthorityError
			case "unrelated commit":
				tree := f.git("rev-parse", "HEAD^{tree}")
				h.Changes[0].Authority.Commit = f.git("commit-tree", tree, "-m", "Other root")
				expected = manualAuthorityError
			case "omitted reversal":
				f.prompt("a, c", roles)
				f.commit()
				f.prompt("a, b, c", roles)
				f.commit()
				expected = manualTransitionError
			case "relay after T", "same P", "relay at T":
				// Rebuild this boundary as a retrospective publication without prior authority.
				f.prompt("a, b", roles)
				h.Changes[0].Authority.Commit = f.commit()
				expected = manualAuthorityError
				if test == "relay after T" {
					h.Changes[0].Authority.Commit = f.commit()
				}
			case "malformed predecessor":
				f.write(rec, "{")
				f.commit()
				expected = manualField("<record>")
			}
			f.prompt("a, b", roles)
			pub := f.record(h)
			switch test {
			case "committed roster divergence":
				f.prompt("b, a", roles)
				f.commit()
				expected = manualTransitionError
			case "track drift":
				raw := f.git("show", "HEAD:"+roleFile)
				f.write(roleFile, strings.Replace(raw, "track: standard", "track: fast", 1)+"\n")
				f.commit()
				expected = manualTransitionError
			case "worktree edit":
				f.write(rec, "{}")
				expected = manualChanged
			case "worktree delete", "committed delete":
				os.Remove(filepath.Join(f.root, rec))
				if test == "committed delete" {
					f.commit()
				}
				expected = manualChanged
			case "symlink":
				p := filepath.Join(f.root, rec)
				os.Remove(p)
				if e := os.Symlink("00-prompt.md", p); e != nil {
					t.Skip(e)
				}
				expected = manualChanged
			case "index only":
				f.git("reset", "--soft", pub+"^")
				os.Remove(filepath.Join(f.root, rec))
				expected = manualChanged
			case "retry":
				f.commit()
			case "live roster":
				f.prompt("b, a", roles)
				expected = manualDrift
			case "live track":
				raw := f.git("show", "HEAD:"+roleFile)
				f.write(roleFile, strings.Replace(raw, "track: standard", "track: fast", 1))
				expected = manualDrift
			case "alias":
				raw := f.git("show", "HEAD:"+roleFile)
				f.write(roleFile, strings.Replace(raw, "idea: probe", "idea: alias", 1))
				f.write("parley-deck/ideas/a-shadow/00-prompt.md", "---\nidea: probe\nparticipants: [outsider]\n---\n")
				rows, e := readIdeas(filepath.Dir(f.dir))
				if e != nil || len(rows) != 2 || rows[0].Path != f.dir || rows[0].Slug != "probe" || len(rows[0].Participants) != 0 || rows[0].QuotaPending != manualDrift.Error() {
					t.Fatal(rows, e)
				}
				expected = manualDrift
			case "non-Git":
				for _, copyRelay := range []bool{false, true} {
					dst := &historyFixture{root: t.TempDir(), t: t}
					dir := filepath.Join(dst.root, f.base)
					dst.write(roleFile, f.git("show", "HEAD:"+roleFile))
					if copyRelay {
						dst.write(f.relay, f.git("show", "HEAD:"+f.relay))
					}
					current, _, e := QuotaMembers(dir, []string{"legacy"})
					if e != nil || !slices.Equal(current, []string{"legacy"}) {
						t.Fatal(current, e)
					}
					dst.write(rec, f.git("show", "HEAD:"+rec))
					f.check(dir, manualUnavailable)
				}
				return
			case "shallow":
				dir := filepath.Join(t.TempDir(), "copy")
				f.git("clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(f.root), dir)
				f.check(filepath.Join(dir, f.base), manualUnavailable)
				copy := *f
				copy.root = dir
				if copy.git("rev-parse", "--is-shallow-repository") != "true" {
					t.Fatal("reader fetched history")
				}
				copy.git("fetch", "-q", "--unshallow")
				f.check(filepath.Join(dir, f.base), nil)
				return
			case "unknown key":
				raw := f.git("show", "HEAD:"+rec)
				f.write(rec, strings.Replace(raw, `"version"`, `"Version"`, 1))
				f.commit()
				expected = manualField("Version")
			case "rewrite":
				h.Changes[0].Authority.Quote = "Remove"
				f.record(h)
				expected = manualChanged
			case "truncation":
				h.Changes = nil
				f.record(h)
				expected = manualField("changes")
			}
			f.check(f.dir, expected)
		})
	}
}

func TestManualStrictJSON(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	valid, _ := json.Marshal(f.history())
	for _, tc := range []struct{ from, to, key string }{
		{"{", "[", "<record>"}, {"", "{}", "<record>"}, {`"version":1`, `"version":1,"version":1`, "version"}, {`"path":`, `"Path":`, "Path"}, {`"before":`, `"unknown":`, "unknown"}, {`"after":["a","b"]`, `"after":["a","a"]`, "after"}, {`"dispositions":[]`, `"dispositions":null`, "dispositions"}, {`"version":1`, `"version":"1"`, "version"}, {`"idea":"probe",`, "", "idea"}, {`"admissions":[]`, `"admissions":{}`, "admissions"},
	} {
		raw := strings.Replace(string(valid), tc.from, tc.to, 1)
		if tc.from == "" {
			raw = string(valid) + tc.to
		}
		_, e := decodeManualHistory([]byte(raw), "probe")
		if e == nil || e.Error() != manualField(tc.key).Error() {
			t.Errorf("%s: %v", tc.key, e)
		}
	}
}

func TestManualMergeParents(t *testing.T) {
	for _, third := range []bool{false, true} {
		for _, which := range []string{"compatible", "second parent", "divergent", "rewritten", "record loss", "incomparable", "new transition", "ambiguous evidence"} {
			t.Run(fmt.Sprintf("%t/%s", third, which), func(t *testing.T) {
				f := newHistoryFixture(t, "facilitator: a\n")
				anchor := f.git("rev-parse", "HEAD")
				h := f.history()
				f.prompt("a, b", "facilitator: a\n")
				tip := f.record(h)
				tree := f.git("rev-parse", tip+"^{tree}")
				baseTree := f.git("rev-parse", anchor+"^{tree}")
				left := f.git("commit-tree", baseTree, "-p", anchor, "-m", "Left")
				right := f.git("commit-tree", baseTree, "-p", anchor, "-m", "Right")
				var expected error
				switch which {
				case "divergent":
					f.git("rm", "--cached", f.base+manualFilename)
					sideTree := f.git("write-tree")
					right = f.git("commit-tree", sideTree, "-p", anchor, "-m", "Different transition")
					expected = manualTransitionError
				case "record loss":
					tree = baseTree
					expected = manualChanged
				case "rewritten", "incomparable":
					h.Changes[0].Authority.Quote = "Remove"
					f.record(h)
					right = f.git("commit-tree", f.git("rev-parse", "HEAD^{tree}"), "-p", anchor, "-m", "Conflicting record")
					expected = manualChanged
				case "new transition":
					tree = baseTree // Keep record but reverse the roster outside its entries.
					f.prompt("a, b, c", "facilitator: a\n")
					f.git("add", "-A")
					tree = f.git("write-tree")
					expected = manualTransitionError
				case "ambiguous evidence":
					f.write(f.base+"consensus.md", "Other evidence.")
					f.git("add", "-A")
					other := f.git("write-tree")
					right = f.git("commit-tree", other, "-p", tip, "-m", "Other evidence")
					f.prompt("b, a", "facilitator: a\n")
					f.git("add", "-A")
					tree = f.git("write-tree")
					expected = manualTransitionError
				}
				parents := []string{left, tip}
				if third {
					parents = []string{left, right, tip}
				} else if which != "compatible" && which != "second parent" {
					parents = []string{right, tip}
				}
				if which == "second parent" {
					slices.Reverse(parents)
				}
				args := []string{"commit-tree", tree, "-m", "Merge"}
				for _, p := range parents {
					args = append(args, "-p", p)
				}
				merge := f.git(args...)
				f.git("reset", "--hard", merge)
				f.check(f.dir, expected)
			})
		}
	}
}

func TestManualPublicationBoundary(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	f.prompt("a, b", "facilitator: a\n")
	f.record(f.history())
	r, e := openManualRepo(f.root, "probe")
	if e != nil {
		t.Fatal(e)
	}
	defer r.close()
	if e = r.loadTrees(f.dir, nil); e != nil {
		t.Fatal(e)
	}
	if e = r.lineage(); e != nil {
		t.Fatal(e)
	}
	// These equalities cannot be encoded in the real commit that contains its
	// own hash. Check the same verifier with the actual publication as input.
	c := r.head
	proof := manualPassage{Commit: c.id, Path: f.base + "00-prompt.md", Text: "idea: probe"}
	for _, want := range []error{manualAdmissionError("c"), manualDispositionError("example")} {
		if _, _, e := r.passage(proof, c, want); e != want {
			t.Fatal(e)
		}
	}
	authority := f.change.Authority
	authority.Commit = c.id
	_, e = r.relay(authority, c, membershipDecision{})
	if e != manualAuthorityError {
		t.Fatal(e)
	}
}

func TestManualSnapshotsWithCompatibleThirdParent(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	anchor := f.git("rev-parse", "HEAD")
	h := f.history()
	f.prompt("a, b", "facilitator: a\n")
	f.record(h)
	round := func(id, extra string) string {
		return "---\nidea: probe\nagent: " + id + "\nround: 1\n" + extra + "---\n\n## Summary\n\nChecked.\n\n## Proposed approach\n\nCheck it.\n\n## Risks\n\nNone.\n\n## Existing alternatives\n\nChecked.\n\n## Concerns / open questions\n\nNone.\n"
	}
	f.write(f.base+"round-01/a.md", round("a", ""))
	catchupPath := f.base + "round-01/c.md"
	f.write(catchupPath, round("c", "catch-up: true\njoin-from: round-02\nread-priors: [round-01/a.md]\n"))
	catchup := f.commit()
	p := "parley-deck/inbox/user-to-a_probe_return.md"
	raw := "---\nfrom: user\nto: a\nidea: probe\ndate: 2026-12-13\n---\nRelayed by the owner's session.\n\n> Question: Who returns?\n> Selected: Readmit c.\n\n## Membership decision\n\n```json\n{\"idea\":\"probe\",\"before\":[\"a\",\"b\"],\"after\":[\"a\",\"b\",\"c\"],\"admissions\":[{\"agent\":\"c\",\"kind\":\"catch-up\"}]}\n```\n"
	f.write(p, raw)
	commit := f.commit()
	a, e := quota.BindAuthority(f.root, "probe", p, commit, "Readmit c.")
	if e != nil {
		t.Fatal(e)
	}
	ret := manualChange{Before: f.change.After, After: f.change.Before, Authority: a, Admissions: []manualAdmission{{Agent: "c", Kind: "catch-up", Evidence: []manualPassage{{catchup, catchupPath, "join-from: round-02"}}}}}
	f.prompt("a, b, c", "facilitator: a\n")
	h.Changes = append(h.Changes, ret)
	tip := f.record(h)
	baseTree := f.git("rev-parse", anchor+"^{tree}")
	tree := f.git("rev-parse", tip+"^{tree}")
	l := f.git("commit-tree", baseTree, "-p", anchor, "-m", "Left")
	m := f.git("commit-tree", baseTree, "-p", anchor, "-m", "Middle")
	for _, order := range [][]string{{l, m, tip}, {tip, l, m}, {m, tip, l}} {
		merge := f.git("commit-tree", tree, "-p", order[0], "-p", order[1], "-p", order[2], "-m", "Join")
		f.git("reset", "--hard", merge)
		current, known, e := QuotaMembers(f.dir, nil)
		if e != nil || !slices.Equal(current, f.change.Before) || !slices.Equal(known, f.change.Before) {
			t.Fatal(current, known, e)
		}
	}
}

func TestManualSeparateRecordPrefixes(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	f.prompt("a, b", "facilitator: a\n")
	h := f.history()
	base := f.record(h)
	extra := h.Changes[0]
	extra.Before, extra.After = extra.After, extra.Before
	h.Changes = append(h.Changes, extra)
	left := f.record(h)
	f.git("reset", "--hard", base)
	h.Changes = h.Changes[:1]
	h.Dispositions = []manualDisposition{{ID: "obligation-" + strings.Repeat("a", 64), Kind: "resolved", Rationale: "The review closed it.", Evidence: []manualPassage{{base, f.base + "00-prompt.md", "idea: probe"}}}}
	right := f.record(h)
	h.Changes = append(h.Changes, extra)
	both := f.record(h)
	tree := f.git("rev-parse", both+"^{tree}")
	for _, order := range [][]string{{base, left, right}, {right, base, left}} {
		merge := f.git("commit-tree", tree, "-p", order[0], "-p", order[1], "-p", order[2], "-m", "Union")
		f.git("reset", "--hard", merge)
		f.check(f.dir, manualChanged)
	}
}

func TestManualStoreInPinnedTree(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	f.prompt("a, b", "facilitator: a\n")
	f.record(f.history())
	p := f.base + "quota-kickoff.json"
	f.write(p, "{}")
	f.git("add", p)
	if err := os.Remove(filepath.Join(f.root, p)); err != nil {
		t.Fatal(err)
	}
	f.check(f.dir, manualMixed)
	if e := CheckManualStoreConflict(f.dir); e != manualMixed {
		t.Fatal(e)
	}
	f.git("commit", "-qm", "Record quota store from index")
	f.check(f.dir, manualMixed)
	if e := CheckManualStoreConflict(f.dir); e != manualMixed {
		t.Fatal(e)
	}
}

func TestManualRecordedSlugAfterDirectoryRemoval(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	f.prompt("a, b", "facilitator: a\n")
	f.record(f.history())
	if err := os.RemoveAll(f.dir); err != nil {
		t.Fatal(err)
	}
	f.write("parley-deck/ideas/a-shadow/00-prompt.md", "---\nidea: probe\nparticipants: [outsider]\n---\n")
	rows, e := readIdeas(filepath.Dir(f.dir))
	if e != nil || len(rows) != 2 || rows[0].Path != f.dir || rows[0].QuotaPending != manualChanged.Error() || len(rows[0].Participants) != 0 {
		t.Fatal(rows, e)
	}
}

func TestManualDiscoveryAfterUnshallow(t *testing.T) {
	f := newHistoryFixture(t, "facilitator: a\n")
	f.prompt("a, b", "facilitator: a\n")
	f.record(f.history())
	f.git("rm", f.base+manualFilename)
	f.commit()

	clone := *f
	clone.root = filepath.Join(t.TempDir(), "shallow")
	clone.dir = filepath.Join(clone.root, clone.base)
	f.git("clone", "--depth", "1", "file://"+filepath.ToSlash(f.root), clone.root)
	membership, err := ReadManualMembership(clone.dir)
	if err != nil || membership != nil {
		t.Fatal(membership, err)
	}
	clone.git("fetch", "--unshallow")
	clone.check(clone.dir, manualChanged)
}

func TestManualOwnerAuthorityAndAdmissionErrors(t *testing.T) {
	for _, test := range []string{"extra admission", "missing admission", "unrelated evidence", "missing blob", "path traversal", "late authority", "same transition", "unpublished prior", "retro without prior", "copied original", "symlinked prior"} {
		t.Run(test, func(t *testing.T) {
			f := newHistoryFixture(t, "facilitator: a\n")
			h := f.history()
			ch := &h.Changes[0]
			priorText := "The owner answered: Remove c."
			priorPath := f.base + "organizer-notes.md"
			f.write(priorPath, priorText)
			prior := f.commit()
			f.prompt("a, b", "facilitator: a\n")
			transition := f.commit()
			ch.Prior = &manualPassage{prior, priorPath, priorText}
			relayRaw := f.git("show", f.change.Authority.Commit+":"+f.relay) + "\n"
			expected := manualAuthorityError
			switch test {
			case "extra admission", "missing admission", "unrelated evidence":
				// The owner projection and the historical roster both match this
				// change. Only the admission proof is invalid.
				if test == "extra admission" {
					ch.Admissions = []manualAdmission{{Agent: "a", Kind: "catch-up", Evidence: []manualPassage{{prior, priorPath, priorText}}}}
				} else {
					ch.After = []string{"a", "b", "d"}
					f.git("reset", "--hard", prior)
					f.prompt("a, b, d", "facilitator: a\n")
					priorText = "The owner answered: Remove c. Add d."
					f.write(priorPath, priorText)
					transition = f.commit()
					ch.Prior = &manualPassage{transition, priorPath, priorText}
					relayRaw = strings.Replace(relayRaw, `"after":["a","b"]`, `"after":["a","b","d"]`, 1)
					if test == "unrelated evidence" {
						ch.Admissions = []manualAdmission{{Agent: "d", Kind: "catch-up", Evidence: []manualPassage{{prior, priorPath, "The owner answered:"}}}}
					}
				}
				if len(ch.Admissions) > 0 {
					a := ch.Admissions[0]
					relayRaw = strings.Replace(relayRaw, `"admissions":[]`, fmt.Sprintf(`"admissions":[{"agent":%q,"kind":"catch-up"}]`, a.Agent), 1)
				}
				id := "a"
				if test != "extra admission" {
					id = "d"
				}
				expected = manualAdmissionError(id)
			case "unpublished prior":
				ch.Prior.Commit = f.commit()
			case "retro without prior":
				ch.Prior = nil
			case "missing blob":
				ch.Prior.Commit = strings.Repeat("a", 40)
				expected = manualUnavailable
			case "path traversal":
				ch.Prior.Path = f.base + "../other"
				expected = manualEvidence(ch.Prior.Path)
			case "late authority":
				ch.Authority.Commit = f.change.Authority.Commit
				f.record(h)
				f.check(f.dir, expected)
				return
			case "same transition":
				ch.Authority.Commit = transition
				f.record(h)
				f.check(f.dir, expected)
				return
			case "symlinked prior":
				f.git("reset", "--hard", f.change.Authority.Commit)
				os.Remove(filepath.Join(f.root, priorPath))
				if e := os.Symlink("00-prompt.md", filepath.Join(f.root, priorPath)); e != nil {
					t.Skip(e)
				}
				prior = f.commit()
				ch.Prior.Commit = prior
				f.prompt("a, b", "facilitator: a\n")
				f.commit()
				expected = manualEvidence(priorPath)
			case "copied original":
				ch.Prior.Commit = transition
			}
			f.write(f.relay, relayRaw)
			c := f.commit()
			a, e := quota.BindAuthority(f.root, "probe", f.relay, c, "Remove c.")
			if e != nil {
				t.Fatal(e)
			}
			ch.Authority = a
			f.record(h)
			if test == "copied original" {
				f.check(f.dir, nil)
			} else {
				f.check(f.dir, expected)
			}
		})
	}
}

func TestManualProtectedSuffixFields(t *testing.T) {
	base := "## Signoffs\n### Signoff: a - 2026-12-12\nStatus: accept\n"
	vote := "\n### Signoff: b - 2026-12-12\nStatus: accept\n"
	for _, tc := range []struct {
		extra string
		valid bool
	}{
		{vote + strings.Replace(vote, "b -", "c -", 1), true},
		{vote + "## Addendum\n", false}, {vote + "Extra text.\n", false}, {vote + "Status: reserve\nNotes: Check.\n", false},
		{vote + "Notes: First.\nNotes: Second.\n", false},
	} {
		for _, archive := range []bool{false, true} {
			p, raw := "consensus.md", base+tc.extra
			if archive {
				p = "round-01-consensus-aborted-01.md"
				raw += "\n\n## Reopen reason\n\nCheck again.\n"
			}
			if _, ok := ArchivedDecision(p, base, raw); ok != tc.valid {
				t.Errorf("%s suffix %q: valid=%t", p, tc.extra, ok)
			}
		}
	}
}

func TestManualProtectedSeparator(t *testing.T) {
	base := "## Signoffs\n### Signoff: a - 2026-12-12\nStatus: accept"
	for _, tc := range []struct {
		end, extra string
		valid      bool
	}{
		{"\n", "\n", true}, {"\n", " \t", true}, {"\r\n", "\r\n", true}, {"", "\n \t", true}, {"", " \t\n", false}, {"\n", "\v", false},
	} {
		_, ok := ArchivedDecision("consensus.md", base+tc.end, base+tc.end+tc.extra)
		if ok != tc.valid {
			t.Errorf("end %q suffix %q: valid=%t", tc.end, tc.extra, ok)
		}
		if _, ok := ArchivedDecision("round-01-consensus-aborted-01.md", base+tc.end, base+tc.end+tc.extra); ok {
			t.Error("accepted archive without reason")
		}
	}
}
