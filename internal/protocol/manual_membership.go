package protocol

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"parley-deck-cli/internal/quota"
	"parley-deck-cli/internal/track"
)

const manualFilename = "membership-history.json"

type manualHistory struct {
	Version      int                 `json:"version"`
	Idea         string              `json:"idea"`
	Kickoff      string              `json:"kickoff"`
	Changes      []manualChange      `json:"changes"`
	Dispositions []manualDisposition `json:"dispositions"`
}

type manualChange struct {
	Before     []string          `json:"before"`
	After      []string          `json:"after"`
	Authority  quota.Authority   `json:"authority"`
	Prior      *manualPassage    `json:"prior_ruling,omitempty"`
	Admissions []manualAdmission `json:"admissions"`
}

type manualAdmission struct {
	Agent    string          `json:"agent"`
	Kind     string          `json:"kind"`
	Evidence []manualPassage `json:"evidence"`
}

type manualPassage struct {
	Commit string `json:"commit"`
	Path   string `json:"path"`
	Text   string `json:"text"`
}

type manualDisposition struct {
	ID        string           `json:"id"`
	Kind      string           `json:"kind"`
	Rationale string           `json:"rationale"`
	Evidence  []manualPassage  `json:"evidence"`
	Authority *quota.Authority `json:"authority,omitempty"`
}

var (
	manualObjectID        = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	manualDigest          = regexp.MustCompile(`^[0-9a-f]{64}$`)
	manualTransitionError = errors.New("manual membership: invalid roster transition")
	manualAuthorityError  = errors.New("manual membership: invalid owner authority")
	manualUnavailable     = errors.New("manual membership: Git evidence unavailable")
	manualChanged         = errors.New("manual membership: history changed")
	manualDrift           = errors.New("manual membership: prompt differs from recorded membership")
	manualMixed           = errors.New("conflicting membership stores: both quota history and membership-history.json exist")
)

func manualField(k string) error    { return fmt.Errorf("manual membership: invalid field %s", k) }
func manualEvidence(p string) error { return fmt.Errorf("manual membership: invalid evidence %s", p) }
func manualAdmissionError(id string) error {
	return fmt.Errorf("manual membership: invalid admission for %s", id)
}
func manualDispositionError(id string) error {
	return fmt.Errorf("manual membership: invalid disposition for %s", id)
}

// Check keys before typed decode. The standard decoder accepts case aliases
// and cannot identify the original duplicate key after conversion to a map.
func decodeManualJSON(raw []byte, target any) error {
	if !json.Valid(raw) || !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return manualField("<record>")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := manualJSONValue(d, reflect.TypeOf(target).Elem(), "<record>"); err != nil {
		return err
	}
	return quota.DecodeRevisionRequest(raw, target)
}

func manualJSONValue(d *json.Decoder, t reflect.Type, key string) error {
	token, err := d.Token()
	if err != nil {
		return manualField("<record>")
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		if token != json.Delim('{') {
			return manualField(key)
		}
		seen := map[string]bool{}
		for d.More() {
			k, _ := d.Token()
			name := k.(string)
			f, found := t.FieldByNameFunc(func(goName string) bool {
				field, _ := t.FieldByName(goName)
				tag, _, _ := strings.Cut(field.Tag.Get("json"), ",")
				return tag == name
			})
			if seen[name] || !found {
				return manualField(name)
			}
			seen[name] = true
			if err := manualJSONValue(d, f.Type, name); err != nil {
				return err
			}
		}
		for _, f := range reflect.VisibleFields(t) {
			name, option, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !seen[name] && option != "omitempty" {
				return manualField(name)
			}
		}
		_, err = d.Token()
	case reflect.Slice:
		if token != json.Delim('[') {
			return manualField(key)
		}
		for d.More() {
			if err := manualJSONValue(d, t.Elem(), key); err != nil {
				return err
			}
		}
		_, err = d.Token()
	case reflect.String:
		if _, ok := token.(string); !ok {
			return manualField(key)
		}
	case reflect.Int:
		v, ok := token.(json.Number)
		if !ok {
			return manualField(key)
		}
		if _, err := v.Int64(); err != nil {
			return manualField(key)
		}
	}
	return err
}

func validManualRoster(ids []string) bool {
	seen := map[string]bool{}
	for _, id := range ids {
		if !quotaManualID.MatchString(id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return len(ids) > 0
}

func safeManualPath(p string) bool {
	return p != "" && p != "." && p != ".." && path.Clean(p) == p && !strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "../") && !strings.ContainsAny(p, "\\\x00")
}

func checkPassage(slug string, p manualPassage) error {
	if !manualObjectID.MatchString(p.Commit) {
		return manualField("commit")
	}
	if !safeManualPath(p.Path) || !strings.HasPrefix(p.Path, "parley-deck/ideas/"+slug+"/") {
		return manualEvidence(p.Path)
	}
	if strings.TrimSpace(p.Text) == "" {
		return manualField("text")
	}
	return nil
}

func checkAuthorityFields(slug string, a quota.Authority) error {
	dir, base := path.Split(a.Path)
	name := strings.TrimSuffix(strings.TrimPrefix(base, "user-to-"), ".md")
	to, topic, found := strings.Cut(name, "_"+slug+"_")
	if !safeManualPath(a.Path) || dir != "parley-deck/inbox/" && dir != "parley-deck/inbox/archived/" || !strings.HasPrefix(base, "user-to-") || !strings.HasSuffix(base, ".md") || !found || !quotaManualID.MatchString(to) || topic == "" {
		return manualEvidence(a.Path)
	}
	if !manualObjectID.MatchString(a.Commit) {
		return manualField("commit")
	}
	if !manualObjectID.MatchString(a.Blob) {
		return manualField("blob")
	}
	if !manualDigest.MatchString(a.SHA256) {
		return manualField("sha256")
	}
	if strings.TrimSpace(a.Quote) == "" {
		return manualField("quote")
	}
	return nil
}

func decodeManualHistory(raw []byte, slug string) (*manualHistory, error) {
	var h manualHistory
	if err := decodeManualJSON(raw, &h); err != nil {
		return nil, err
	}
	if h.Version != 1 {
		return nil, manualField("version")
	}
	if h.Idea != slug {
		return nil, manualField("idea")
	}
	if !manualObjectID.MatchString(h.Kickoff) {
		return nil, manualField("kickoff")
	}
	if len(h.Changes) == 0 {
		return nil, manualField("changes")
	}
	for _, c := range h.Changes {
		if !validManualRoster(c.Before) {
			return nil, manualField("before")
		}
		if !validManualRoster(c.After) {
			return nil, manualField("after")
		}
		if slices.Equal(c.Before, c.After) {
			return nil, manualTransitionError
		}
		if err := checkAuthorityFields(slug, c.Authority); err != nil {
			return nil, err
		}
		if c.Prior != nil {
			if err := checkPassage(slug, *c.Prior); err != nil {
				return nil, err
			}
		}
		for _, a := range c.Admissions {
			if !quotaManualID.MatchString(a.Agent) {
				return nil, manualField("agent")
			}
			if a.Kind != "catch-up" && a.Kind != "completed-substitution" {
				return nil, manualField("kind")
			}
			if len(a.Evidence) == 0 {
				return nil, manualField("evidence")
			}
			for _, p := range a.Evidence {
				if err := checkPassage(slug, p); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, d := range h.Dispositions {
		if !strings.HasPrefix(d.ID, "obligation-") || !manualDigest.MatchString(strings.TrimPrefix(d.ID, "obligation-")) {
			return nil, manualField("id")
		}
		if d.Kind != "owner-ruling" && d.Kind != "resolved" && d.Kind != "quotation" {
			return nil, manualField("kind")
		}
		if strings.TrimSpace(d.Rationale) == "" {
			return nil, manualField("rationale")
		}
		if len(d.Evidence) == 0 {
			return nil, manualField("evidence")
		}
		if d.Kind == "owner-ruling" && d.Authority == nil {
			return nil, manualAuthorityError
		}
		if d.Authority != nil {
			if err := checkAuthorityFields(slug, *d.Authority); err != nil {
				return nil, err
			}
		}
		for _, p := range d.Evidence {
			if err := checkPassage(slug, p); err != nil {
				return nil, err
			}
		}
	}
	return &h, nil
}

func manualGit(root string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0")
	return cmd
}

func manualStoreGate(dir string) error {
	for _, name := range []string{"quota-kickoff.json", quota.HistoryDir} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			return manualMixed
		}
	}
	return nil
}

func CheckManualStoreConflict(dir string) error {
	recorded, err := hasManualRecord(dir)
	if err != nil || !recorded {
		return err
	}
	return checkRecordedStoreConflict(dir)
}

func checkRecordedStoreConflict(dir string) error {
	if err := manualStoreGate(dir); err != nil {
		return err
	}
	root := quota.IdeaRoot(dir)
	if _, err := manualGit(root, "rev-parse", "--git-dir").Output(); err != nil {
		return nil
	}
	base := "parley-deck/ideas/" + filepath.Base(dir) + "/"
	if err := indexedQuotaStore(root, base); err != nil {
		return err
	}
	if _, err := manualGit(root, "rev-parse", "--verify", "HEAD").Output(); err != nil {
		return nil
	}
	pinned, err := manualGit(root, "ls-tree", "-z", "HEAD", "--", base+"quota-kickoff.json", base+quota.HistoryDir).Output()
	if err != nil {
		return manualUnavailable
	}
	if len(pinned) > 0 {
		return manualMixed
	}
	return nil
}

func indexedQuotaStore(root, base string) error {
	indexed, err := manualGit(root, "ls-files", "-z", "--", base+"quota-kickoff.json", base+quota.HistoryDir).Output()
	if err != nil {
		return manualUnavailable
	}
	if len(indexed) > 0 {
		return manualMixed
	}
	return nil
}

type manualEntry struct{ mode, id string }
type manualCommit struct {
	id                    string
	parents               []*manualCommit
	entries               map[string]manualEntry
	prompt                map[string]string
	roster                []string
	track                 track.Track
	history               *manualHistory
	changes               []manualTransition
	changeP, dispositionP []*manualCommit
}
type manualTransition struct{ at, before *manualCommit }
type manualRepo struct {
	root, slug, base string
	prefix           string
	head             *manualCommit
	order            []*manualCommit
	commits          map[string]*manualCommit
	blobs            map[string]string
	cmd              *exec.Cmd
	input            io.WriteCloser
	output           *bufio.Reader
}

func openManualRepo(root, slug string) (*manualRepo, error) {
	probe, e := manualGit(root, "rev-parse", "--show-prefix", "--verify", "HEAD^{commit}").Output()
	prefix, head, ok := strings.Cut(string(probe), "\n")
	if e != nil || !ok {
		return nil, manualUnavailable
	}
	id := strings.TrimSpace(head)
	raw, e := manualGit(root, "rev-list", "--topo-order", "--reverse", "--parents", id).Output()
	if e != nil {
		return nil, manualUnavailable
	}
	r := &manualRepo{prefix: prefix, root: root, slug: slug, base: "parley-deck/ideas/" + slug + "/", commits: map[string]*manualCommit{}, blobs: map[string]string{}}
	var pairs strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			return nil, manualUnavailable
		}
		c := &manualCommit{id: f[0]}
		for _, pid := range f[1:] {
			p := r.commits[pid]
			if p == nil {
				return nil, manualUnavailable
			}
			c.parents = append(c.parents, p)
		}
		r.commits[c.id] = c
		r.order = append(r.order, c)
		pairs.WriteString(c.id)
		if len(c.parents) > 0 {
			pairs.WriteString(" " + c.parents[0].id)
		}
		pairs.WriteByte('\n')
	}
	if err := r.loadEntries(pairs.String()); err != nil {
		return nil, err
	}
	r.head = r.commits[id]
	if r.head == nil {
		return nil, manualUnavailable
	}
	r.cmd = manualGit(root, "cat-file", "--batch")
	r.input, e = r.cmd.StdinPipe()
	if e != nil {
		return nil, manualUnavailable
	}
	out, e := r.cmd.StdoutPipe()
	if e != nil {
		return nil, manualUnavailable
	}
	r.output = bufio.NewReader(out)
	if e = r.cmd.Start(); e != nil {
		return nil, manualUnavailable
	}
	return r, nil
}

func (r *manualRepo) close() {
	r.input.Close()
	io.Copy(io.Discard, r.output)
	r.cmd.Wait()
}

func (r *manualRepo) object(id, kind string) ([]byte, error) {
	if _, e := io.WriteString(r.input, id+"\n"); e != nil {
		return nil, manualUnavailable
	}
	header, e := r.output.ReadString('\n')
	f := strings.Fields(header)
	if e != nil || len(f) != 3 || f[0] != id || f[1] != kind {
		return nil, manualUnavailable
	}
	size, e := strconv.Atoi(f[2])
	if e != nil || size < 0 {
		return nil, manualUnavailable
	}
	data, e := io.ReadAll(io.LimitReader(r.output, int64(size)))
	if e != nil || len(data) != size {
		return nil, manualUnavailable
	}
	if b, e := r.output.ReadByte(); e != nil || b != '\n' {
		return nil, manualUnavailable
	}
	return data, nil
}

// Git supplies paths, modes, and object IDs relative to the first parent.
// The separate commit graph retains all parents for proof and replay.
func (r *manualRepo) loadEntries(pairs string) error {
	base := strings.TrimSuffix(r.base, "/")
	cmd := manualGit(r.root, "diff-tree", "--stdin", "--root", "-r", "-t", "--raw", "--no-abbrev", "--no-renames", "-z", "--", base, ":(glob)parley-deck/inbox/**/*_"+r.slug+"_*")
	cmd.Stdin = strings.NewReader(pairs)
	raw, err := cmd.Output()
	if err != nil {
		return manualUnavailable
	}
	changes := map[*manualCommit]map[string]manualEntry{}
	var commit *manualCommit
	for len(raw) > 0 {
		field, rest, ok := bytes.Cut(raw, []byte{0})
		if !ok {
			return manualUnavailable
		}
		raw = rest
		if !bytes.HasPrefix(field, []byte(":")) {
			commit = r.commits[string(field)]
			if commit == nil {
				return manualUnavailable
			}
			continue
		}
		name, rest, ok := bytes.Cut(raw, []byte{0})
		fields := strings.Fields(string(field))
		if !ok || len(fields) != 5 || commit == nil {
			return manualUnavailable
		}
		raw = rest
		p := strings.TrimPrefix(string(name), r.prefix)
		if p != base && !strings.HasPrefix(p, r.base) && !(strings.HasPrefix(p, "parley-deck/inbox/") && strings.Contains(path.Base(p), "_"+r.slug+"_")) {
			continue
		}
		if changes[commit] == nil {
			changes[commit] = map[string]manualEntry{}
		}
		// A type change can list the old entry's deletion after the new entry.
		if fields[1] != "000000" || changes[commit][p].mode == "" {
			changes[commit][p] = manualEntry{fields[1], fields[3]}
		}
	}
	for _, c := range r.order {
		if len(c.parents) > 0 {
			c.entries = c.parents[0].entries
		}
		if delta := changes[c]; len(delta) > 0 {
			c.entries = maps.Clone(c.entries)
			if c.entries == nil {
				c.entries = map[string]manualEntry{}
			}
			for p, ent := range delta {
				if ent.mode == "000000" {
					delete(c.entries, p)
				} else {
					c.entries[p] = ent
				}
			}
		}
	}
	return nil
}

func (r *manualRepo) blob(entry manualEntry, p string) (string, error) {
	if entry.mode != "100644" && entry.mode != "100755" {
		return "", manualEvidence(p)
	}
	if raw, ok := r.blobs[entry.id]; ok {
		return raw, nil
	}
	raw, e := r.object(entry.id, "blob")
	if e != nil {
		return "", e
	}
	r.blobs[entry.id] = string(raw)
	return string(raw), nil
}

func (r *manualRepo) read(c *manualCommit, p string) (string, error) {
	entry := c.entries[p]
	return r.blob(entry, p)
}

// Read only explicit top-level keys, before map conversion. Other prompt
// fields can contain free-form text that the legacy frontmatter reader accepts.
func manualMeta(raw string, keys ...string) (map[string]string, error) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")
	m := map[string]string{}
	if lines[0] != "---" {
		return m, manualTransitionError
	}
	for _, line := range lines[1:] {
		if line == "---" {
			return m, nil
		}
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		k = strings.Trim(strings.TrimSpace(k), `"'`)
		if !ok || !slices.Contains(keys, k) {
			continue
		}
		if _, found := m[k]; found {
			if k == "facilitator" || k == "organizer" {
				return nil, manualAuthorityError
			}
			return nil, manualField(k)
		}
		v = strings.TrimSpace(v)
		if len(v) > 0 && (v[0] == '\'' || v[0] == '"') {
			var scalar string
			if err := yaml.Unmarshal([]byte(v), &scalar); err != nil {
				if k == "organizer" || k == "facilitator" {
					return nil, manualAuthorityError
				}
				return nil, manualField(k)
			}
			v = scalar
		}
		m[k] = v
	}
	return nil, manualTransitionError
}

func readManualPrompt(raw string) (map[string]string, []string, track.Track, error) {
	m, e := manualMeta(raw, "idea", "participants", "track", "organizer", "facilitator", "implementer", "strict_gate")
	if e != nil {
		return nil, nil, "", e
	}
	var ids []string
	if strings.HasPrefix(m["participants"], "[") {
		if yaml.Unmarshal([]byte(m["participants"]), &ids) != nil {
			return nil, nil, "", manualTransitionError
		}
	} else {
		ids = strings.Split(m["participants"], ",")
		for i := range ids {
			ids[i] = strings.TrimSpace(ids[i])
		}
	}
	t, _, e := track.NormalizeStrict(m["track"])
	if !validManualRoster(ids) || e != nil {
		return nil, nil, "", manualTransitionError
	}
	for _, k := range []string{"facilitator", "organizer"} {
		if id, ok := m[k]; ok && !quotaManualID.MatchString(id) {
			return nil, nil, "", manualAuthorityError
		}
	}
	if m["facilitator"] != "" && m["organizer"] != "" && m["facilitator"] != m["organizer"] {
		return nil, nil, "", manualAuthorityError
	}
	return m, ids, t, nil
}

func manualPrefix[T any](prefix, full []T) bool {
	return len(prefix) <= len(full) && slices.EqualFunc(prefix, full[:len(prefix)], func(a, b T) bool { return reflect.DeepEqual(a, b) })
}
func recordPrefix(a, b *manualHistory) bool {
	return a == nil || b != nil && a.Idea == b.Idea && a.Version == b.Version && a.Kickoff == b.Kickoff && manualPrefix(a.Changes, b.Changes) && manualPrefix(a.Dispositions, b.Dispositions)
}
func ancestor(a, b *manualCommit) bool {
	if a == nil || b == nil {
		return false
	}
	stack := []*manualCommit{b}
	seen := map[*manualCommit]bool{}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if c == a {
			return true
		}
		if !seen[c] {
			seen[c] = true
			stack = append(stack, c.parents...)
		}
	}
	return false
}

// Both arrays must extend one parent. Independent publications of the
// same entry must also agree on the commit used for the evidence deadline.
func (r *manualRepo) loadHistory(c *manualCommit, record manualEntry, decoded map[string]*manualHistory) error {
	var parent *manualCommit
	for _, p := range c.parents {
		if p.history == nil {
			continue
		}
		if parent == nil || recordPrefix(parent.history, p.history) {
			parent = p
		}
	}
	if record.id == "" {
		if parent != nil {
			return manualChanged
		}
		return nil
	}
	if record.mode != "100644" && record.mode != "100755" {
		return manualChanged
	}
	h := decoded[record.id]
	if h == nil {
		raw, e := r.blob(record, r.base+manualFilename)
		if e != nil {
			return e
		}
		h, e = decodeManualHistory([]byte(raw), r.slug)
		if e != nil {
			return e
		}
		decoded[record.id] = h
	}
	c.history = h
	if parent != nil {
		for _, p := range c.parents {
			if !recordPrefix(p.history, parent.history) {
				return manualChanged
			}
		}
		if !recordPrefix(parent.history, h) {
			return manualChanged
		}
		c.changeP = slices.Clone(parent.changeP)
		c.dispositionP = slices.Clone(parent.dispositionP)
		for _, p := range c.parents {
			if p.history != nil && (!slices.Equal(p.changeP, c.changeP[:len(p.changeP)]) || !slices.Equal(p.dispositionP, c.dispositionP[:len(p.dispositionP)])) {
				return manualChanged
			}
		}
	}
	for len(c.changeP) < len(h.Changes) {
		c.changeP = append(c.changeP, c)
	}
	for len(c.dispositionP) < len(h.Dispositions) {
		c.dispositionP = append(c.dispositionP, c)
	}
	return nil
}

func (r *manualRepo) loadTrees(dir string, indexedQuota map[string]bool) error {
	for _, name := range []string{"quota-kickoff.json", quota.HistoryDir} {
		entry := r.head.entries[r.base+name]
		if entry.id != "" {
			return manualMixed
		}
	}
	if indexedQuota == nil {
		if err := indexedQuotaStore(r.root, r.base); err != nil {
			return err
		}
	} else if indexedQuota[r.slug] {
		return manualMixed
	}
	rec := r.head.entries[r.base+manualFilename]
	if rec.id == "" || rec.mode != "100644" && rec.mode != "100755" {
		return manualChanged
	}
	raw, e := r.blob(rec, r.base+manualFilename)
	if e != nil {
		return e
	}
	p := filepath.Join(dir, manualFilename)
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() {
		return manualChanged
	}
	work, e := os.ReadFile(p)
	if e != nil || string(work) != raw {
		return manualChanged
	}
	decoded := map[string]*manualHistory{}
	for _, c := range r.order {
		if ent := c.entries[strings.TrimSuffix(r.base, "/")]; ent.id != "" && ent.mode != "040000" {
			return manualTransitionError
		}
		if e = r.loadHistory(c, c.entries[r.base+manualFilename], decoded); e != nil {
			return e
		}
	}
	return nil
}

func (r *manualRepo) lineage() error {
	h := r.head.history
	kickoff := r.commits[h.Kickoff]
	if kickoff == nil {
		if shallow, _ := manualGit(r.root, "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(shallow)) == "true" {
			return manualUnavailable
		}
		if _, e := manualGit(r.root, "cat-file", "-e", h.Kickoff+"^{commit}").Output(); e != nil {
			return manualUnavailable
		}
		return manualTransitionError
	}
	for _, c := range r.order {
		var parent *manualCommit
		for _, p := range c.parents {
			if p.prompt != nil && (parent == nil || len(parent.changes) < len(p.changes)) {
				parent = p
			}
		}
		prompt := c.entries[r.base+"00-prompt.md"]
		if prompt.id == "" {
			if parent != nil {
				return manualTransitionError
			}
			continue
		}
		// A shallow boundary through the idea cannot prove its first prompt.
		if len(c.parents) == 0 {
			raw, e := r.object(c.id, "commit")
			if e != nil {
				return e
			}
			header, _, _ := bytes.Cut(raw, []byte("\n\n"))
			if bytes.Contains(header, []byte("\nparent ")) {
				return manualUnavailable
			}
		}
		raw, e := r.blob(prompt, r.base+"00-prompt.md")
		if e != nil {
			return e
		}
		c.prompt, c.roster, c.track, e = readManualPrompt(raw)
		if e != nil {
			return e
		}
		if c.prompt["idea"] != r.slug {
			return manualTransitionError
		}
		if parent == nil {
			if c != kickoff {
				return manualTransitionError
			}
			continue
		}
		for _, p := range c.parents {
			if p.prompt != nil && (!slices.Equal(p.changes, parent.changes[:len(p.changes)]) || p.track != parent.track) {
				return manualTransitionError
			}
		}
		if parent.track != c.track {
			return manualTransitionError
		}
		c.changes = parent.changes
		if !slices.Equal(parent.roster, c.roster) {
			for _, p := range c.parents {
				if p != parent && p.prompt != nil && len(p.changes) == len(parent.changes) && p.entries[strings.TrimSuffix(r.base, "/")] != parent.entries[strings.TrimSuffix(r.base, "/")] {
					return manualTransitionError
				}
			}
			c.changes = append(slices.Clone(c.changes), manualTransition{c, parent})
		}
	}
	if r.head.prompt == nil || len(r.head.changes) != len(h.Changes) {
		return manualTransitionError
	}
	for i, t := range r.head.changes {
		v := h.Changes[i]
		if !slices.Equal(t.before.roster, v.Before) || !slices.Equal(t.at.roster, v.After) {
			return manualTransitionError
		}
	}
	return nil
}

func (r *manualRepo) evidenceCommit(id string, limit *manualCommit, refusal error) (*manualCommit, error) {
	c := r.commits[id]
	if c == nil {
		shallow, _ := manualGit(r.root, "rev-parse", "--is-shallow-repository").Output()
		if strings.TrimSpace(string(shallow)) == "true" {
			return nil, manualUnavailable
		}
		if _, e := manualGit(r.root, "cat-file", "-e", id+"^{commit}").Output(); e != nil {
			return nil, manualUnavailable
		}
	}
	if c == nil || c.prompt == nil || !ancestor(c, limit) {
		return nil, refusal
	}
	return c, nil
}

func (r *manualRepo) passage(p manualPassage, limit *manualCommit, refusal error) (*manualCommit, string, error) {
	c, e := r.evidenceCommit(p.Commit, limit, refusal)
	if e != nil {
		return nil, "", e
	}
	if c == limit {
		return nil, "", refusal
	}
	raw, e := r.read(c, p.Path)
	if e != nil {
		return nil, "", e
	}
	if !strings.Contains(raw, p.Text) {
		return nil, "", manualEvidence(p.Path)
	}
	return c, raw, nil
}

type relayAdmission struct {
	Agent string `json:"agent"`
	Kind  string `json:"kind"`
}
type membershipDecision struct {
	Idea       string           `json:"idea"`
	Before     []string         `json:"before"`
	After      []string         `json:"after"`
	Admissions []relayAdmission `json:"admissions"`
}
type vetoDecision struct {
	Idea string `json:"idea"`
	ID   string `json:"id"`
}

var selectionLabel = regexp.MustCompile(`(?i)^(?:selected(?: answer| option)?|answer|the owner answered|text of the selected option|option text):\s*`)
var questionLabel = regexp.MustCompile(`(?i)^(?:question|context):\s*`)

func relayQuote(raw, quote string) (context, selected string, ok bool) {
	var group []string
	groups := 0
	inBlock := false
	for _, line := range strings.Split(raw, "\n") {
		text, found := strings.CutPrefix(line, ">")
		if !found {
			inBlock = false
			continue
		}
		if !inBlock {
			groups++
		}
		inBlock = true
		group = append(group, strings.TrimSpace(text))
	}
	if groups != 1 {
		return "", "", false
	}
	field := ""
	for _, line := range group {
		switch {
		case selectionLabel.MatchString(line):
			field = "selected"
			line = selectionLabel.ReplaceAllString(line, "")
		case questionLabel.MatchString(line):
			field = "context"
			line = questionLabel.ReplaceAllString(line, "")
		case strings.Contains(strings.ToLower(line), "unselected") || strings.HasPrefix(strings.ToLower(line), "other option"):
			field = ""
		}
		switch field {
		case "context":
			context += line + "\n"
		case "selected":
			selected += line + "\n"
		}
	}
	return strings.TrimSpace(context), strings.TrimSpace(selected), strings.Contains(selected, quote)
}

func decisionJSON(raw, heading string) (string, bool) {
	lines := strings.Split(raw, "\n")
	result := ""
	for i, line := range lines {
		if line != "## "+heading {
			continue
		}
		if result != "" {
			return "", false
		}
		i++
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		if i == len(lines) || lines[i] != "```json" {
			return "", false
		}
		start := i + 1
		for i = start; i < len(lines) && lines[i] != "```"; i++ {
		}
		if i == len(lines) {
			return "", false
		}
		result = strings.Join(lines[start:i], "\n")
		for i++; i < len(lines) && !strings.HasPrefix(lines[i], "## "); i++ {
			if strings.HasPrefix(lines[i], "```") {
				return "", false
			}
		}
	}
	return result, result != ""
}

type manualRelay struct {
	c                                 *manualCommit
	recipient, context, selected, raw string
}

func (r *manualRepo) relay(a quota.Authority, publication *manualCommit, expected any) (manualRelay, error) {
	var res manualRelay
	c, e := r.evidenceCommit(a.Commit, publication, manualAuthorityError)
	if e != nil {
		return res, e
	}
	if c == publication {
		return res, manualAuthorityError
	}
	entry := c.entries[a.Path]
	raw, e := r.blob(entry, a.Path)
	if e != nil {
		return res, e
	}
	if entry.id != a.Blob || fmt.Sprintf("%x", sha256.Sum256([]byte(raw))) != a.SHA256 || !strings.Contains(raw, a.Quote) {
		return res, manualEvidence(a.Path)
	}
	if r.prefix == "" && quota.ValidateAuthority(r.root, r.slug, a) != nil {
		return res, manualAuthorityError
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	m, e := manualMeta(raw, "from", "idea", "to", "date")
	if e != nil {
		return res, manualAuthorityError
	}
	recipient, _, _ := strings.Cut(strings.TrimPrefix(path.Base(a.Path), "user-to-"), "_"+r.slug+"_")
	_, e = time.Parse("2006-01-02", m["date"])
	if e != nil || m["from"] != "user" || m["idea"] != r.slug || m["to"] != recipient || !strings.Contains(strings.ToLower(raw), "relayed by") {
		return res, manualAuthorityError
	}
	context, selected, ok := relayQuote(raw, a.Quote)
	if !ok {
		return res, manualAuthorityError
	}
	var actual any
	var heading string
	switch expected.(type) {
	case membershipDecision:
		heading = "Membership decision"
		actual = &membershipDecision{}
	case vetoDecision:
		heading = "Veto decision"
		actual = &vetoDecision{}
	}
	block, ok := decisionJSON(raw, heading)
	if !ok || decodeManualJSON([]byte(block), actual) != nil || !reflect.DeepEqual(expected, reflect.ValueOf(actual).Elem().Interface()) {
		return res, manualAuthorityError
	}
	return manualRelay{c, recipient, context, selected, raw}, nil
}

func (r *manualRepo) files(c *manualCommit, dir string, visit func(string, manualEntry) error) error {
	if ent := c.entries[dir]; ent.id != "" && ent.mode != "040000" {
		return visit(dir, ent)
	}
	for _, p := range slices.Sorted(maps.Keys(c.entries)) {
		ent := c.entries[p]
		if ent.mode != "040000" && strings.HasPrefix(p, dir+"/") {
			if err := visit(p, ent); err != nil {
				return err
			}
		}
	}
	return nil
}

func normalizedText(raw string) string { return strings.Join(strings.Fields(raw), " ") }

var attributedSelection = regexp.MustCompile(`(?im)^\s*[-*> ]*(?:the owner answered(?: in chat[^:\n]*)?|selected(?: answer| option)?|owner decision|owner selected|answer):\s*(.+)$`)

func originalSelection(raw, quote string) bool {
	for _, line := range attributedSelection.FindAllStringSubmatch(raw, -1) {
		if strings.Contains(line[1], quote) {
			return true
		}
	}
	return false
}

func (r *manualRepo) firstRuling(rel manualRelay, prior *manualPassage, cutoff *manualCommit, quote string) (*manualCommit, error) {
	// A copy in a new file does not reset the clock. Search committed copies
	// across the idea and its inbox, including archives.
	var first *manualCommit
	seen := map[string]bool{}
	matches := map[string]bool{}
	for _, c := range r.order {
		if c.prompt == nil || !ancestor(c, cutoff) {
			continue
		}
		found := false
		for _, dir := range []string{strings.TrimSuffix(r.base, "/"), "parley-deck/inbox"} {
			e := r.files(c, dir, func(p string, ent manualEntry) error {
				if !strings.HasSuffix(p, ".md") || strings.HasPrefix(p, "parley-deck/inbox/") && !strings.Contains(path.Base(p), "_"+r.slug+"_") {
					return nil
				}
				if ent.mode != "100644" && ent.mode != "100755" {
					return nil
				}
				if !seen[ent.id] {
					raw, e := r.blob(ent, p)
					if e != nil {
						return e
					}
					seen[ent.id] = true
					if strings.Contains(raw, quote) {
						ctx, sel, ok := relayQuote(raw, quote)
						match := ok && normalizedText(ctx) == normalizedText(rel.context) && strings.Contains(sel, quote)
						if prior != nil {
							match = strings.Contains(normalizedText(raw), normalizedText(prior.Text)) || (rel.context != "" && strings.Contains(normalizedText(raw), normalizedText(rel.context)) && strings.Contains(raw, quote))
						}
						matches[ent.id] = match
					}
				}
				found = found || matches[ent.id]
				return nil
			})
			if e != nil {
				return nil, e
			}
		}
		if found {
			if first == nil {
				first = c
			} else if !ancestor(first, c) {
				return nil, manualAuthorityError
			}
		}
	}
	if first == nil {
		return nil, manualAuthorityError
	}
	m := first.prompt
	if m["facilitator"] != "" {
		if m["facilitator"] != rel.recipient {
			return nil, manualAuthorityError
		}
	} else if m["organizer"] != rel.recipient || !slices.Contains(first.roster, rel.recipient) {
		return nil, manualAuthorityError
	}
	return first, nil
}

func distinctIDs(from, to []string) []string {
	var out []string
	for _, id := range from {
		if !slices.Contains(to, id) {
			out = append(out, id)
		}
	}
	return out
}

func (r *manualRepo) changes() error {
	h := r.head.history
	previous := r.commits[h.Kickoff]
	used := map[string]bool{}
	type pendingAdmission struct {
		admission   manualAdmission
		transition  manualTransition
		publication *manualCommit
		decision    string
	}
	pending := map[*manualCommit]map[string]pendingAdmission{}
	for i, ch := range h.Changes {
		t, p := r.head.changes[i], r.head.changeP[i]
		expected := membershipDecision{r.slug, ch.Before, ch.After, []relayAdmission{}}
		for _, a := range ch.Admissions {
			expected.Admissions = append(expected.Admissions, relayAdmission{a.Agent, a.Kind})
		}
		rel, e := r.relay(ch.Authority, p, expected)
		if e != nil {
			return e
		}
		cutoff := rel.c
		decision := rel.selected
		if t.at == p {
			if ch.Prior != nil || !ancestor(rel.c, t.at) {
				return manualAuthorityError
			}
		} else {
			if ch.Prior == nil || t.at == rel.c || !ancestor(t.at, rel.c) {
				return manualAuthorityError
			}
			prior, _, e := r.passage(*ch.Prior, p, manualAuthorityError)
			if e != nil {
				return e
			}
			if !ancestor(prior, t.at) || !originalSelection(ch.Prior.Text, ch.Authority.Quote) {
				return manualAuthorityError
			}
			cutoff = prior
			decision = ch.Prior.Text
			for _, id := range append(distinctIDs(ch.Before, ch.After), distinctIDs(ch.After, ch.Before)...) {
				if !hasManualID(decision, id) {
					return manualAuthorityError
				}
			}
		}
		first, e := r.firstRuling(rel, ch.Prior, cutoff, ch.Authority.Quote)
		if e != nil {
			return e
		}
		if ch.Prior == nil && rel.c != first {
			return manualAuthorityError
		}
		key := normalizedText(rel.context) + "\x00" + ch.Authority.Quote
		if used[key] || !ancestor(previous, first) {
			return manualAuthorityError
		}
		used[key] = true
		if i > 0 && previous == first {
			for _, id := range ch.Before {
				if !hasManualID(decision, id) {
					return manualAuthorityError
				}
			}
			if !strings.Contains(strings.ToLower(decision), "next") {
				return manualAuthorityError
			}
		}
		if len(ch.After) < 2 && !(strings.Contains(strings.ToLower(decision), "solo") && regexp.MustCompile(`(?i)auth|cli|timeout|tool`).MatchString(decision)) {
			return manualAuthorityError
		}
		joined := distinctIDs(ch.After, ch.Before)
		admitted := map[string]bool{}
		for _, a := range ch.Admissions {
			if admitted[a.Agent] || !slices.Contains(joined, a.Agent) {
				return manualAdmissionError(a.Agent)
			}
			if err := r.checkPriorDropout(t.at, a.Agent); err != nil {
				return err
			}
			if pending[t.at] == nil {
				pending[t.at] = map[string]pendingAdmission{}
			}
			pending[t.at][a.Agent] = pendingAdmission{a, t, p, decision}
			admitted[a.Agent] = true
		}
		for _, id := range joined {
			if !admitted[id] {
				return manualAdmissionError(id)
			}
		}
		previous = t.at
	}
	// Resolve admissions at the review that needs them. A provisional seat
	// belongs only to its own substitution proof.
	visiting := map[*manualCommit]map[string]bool{}
	var validate func(*manualCommit, string) error
	validate = func(at *manualCommit, id string) error {
		proof, ok := pending[at][id]
		if !ok {
			return nil
		}
		if visiting[at][id] {
			return manualAdmissionError(id)
		}
		if visiting[at] == nil {
			visiting[at] = map[string]bool{}
		}
		visiting[at][id] = true
		if e := r.admission(proof.admission, proof.transition, proof.publication, proof.decision, validate); e != nil {
			return e
		}
		delete(pending[at], id)
		return nil
	}
	for _, t := range r.head.changes {
		for _, id := range distinctIDs(t.at.roster, t.before.roster) {
			if e := validate(t.at, id); e != nil {
				return e
			}
		}
	}

	return nil
}

// A removed quota store can still prove a permanent departure.
func (r *manualRepo) checkPriorDropout(at *manualCommit, id string) error {
	seen := map[[2]manualEntry]bool{}
	for _, c := range r.order {
		key := [2]manualEntry{c.entries[r.base+quota.KickoffFile], c.entries[r.base+quota.HistoryDir]}
		if key == [2]manualEntry{} || seen[key] || !ancestor(c, at) {
			continue
		}
		seen[key] = true
		raw, err := r.blob(key[0], r.base+quota.KickoffFile)
		var k quota.Kickoff
		if err != nil || quota.DecodeRevisionRequest([]byte(raw), &k) != nil || k.Validate() != nil || k.Idea != r.slug {
			return manualAdmissionError(id)
		}
		if key[1].id != "" && key[1].mode != "040000" {
			return manualAdmissionError(id)
		}
		dir := r.base + quota.HistoryDir + "/"
		var names []string
		for p, ent := range c.entries {
			if name, ok := strings.CutPrefix(p, dir); ok && !strings.HasPrefix(name, ".stage-") {
				if path.Base(name) != name || (ent.mode != "100644" && ent.mode != "100755") {
					return manualAdmissionError(id)
				}
				names = append(names, name)
			}
		}
		h, err := quota.ReplayHistory(filepath.Join(r.root, r.base), &k, names, func(name string) ([]byte, error) {
			raw, err := r.read(c, dir+name)
			return []byte(raw), err
		})
		if err != nil || h.Dropped(id) {
			return manualAdmissionError(id)
		}
	}
	return nil
}

func hasManualID(raw, id string) bool {
	for _, word := range strings.FieldsFunc(raw, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-')
	}) {
		if strings.EqualFold(strings.TrimRight(word, "."), id) {
			return true
		}
	}
	return false
}

func (r *manualRepo) firstBlob(c *manualCommit, p string) (*manualCommit, error) {
	entry := c.entries[p]
	var first *manualCommit
	for _, old := range r.order {
		if old.prompt == nil || !ancestor(old, c) {
			continue
		}
		v := old.entries[p]
		if v == entry {
			if first == nil {
				first = old
			} else if !ancestor(first, old) {
				return nil, manualTransitionError
			}
		}
	}
	return first, nil
}

// Reuse the filesystem validators against only the cited regular Git blobs.
func (r *manualRepo) catchup(c *manualCommit, a manualAdmission, p manualPassage, raw string) error {
	id := a.Agent
	rel := "round-01/" + id + ".md"
	if p.Path != r.base+rel || quota.ValidateCatchupSnapshot(raw, r.slug, id) != nil {
		return manualAdmissionError(id)
	}
	priors, e := quota.CatchupPriors(raw)
	if e != nil {
		return manualAdmissionError(id)
	}
	dir, e := os.MkdirTemp("", "parley-verified-round-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	for _, file := range append(priors, rel) {
		raw, e := r.read(c, r.base+file)
		if e != nil {
			return e
		}
		dst := filepath.Join(dir, filepath.FromSlash(file))
		if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
			return e
		}
		if e = os.WriteFile(dst, []byte(raw), 0600); e != nil {
			return e
		}
	}
	if ValidateQuotaCatchup(filepath.Join(dir, filepath.FromSlash(rel)), r.slug, id) != nil {
		return manualAdmissionError(id)
	}
	return nil
}

func (r *manualRepo) reviewers(c *manualCommit, live string) ([]string, error) {
	if c.track == track.Deliberation {
		return c.roster, nil
	}
	id, err := r.implementer(c, live)
	if err != nil {
		return nil, err
	}
	if id != "" && len(c.roster) > 1 {
		return distinctIDs(c.roster, []string{id}), nil
	}
	return c.roster, nil
}

func (r *manualRepo) implementer(c *manualCommit, live string) (string, error) {
	for _, candidate := range LegacyImplementerCandidates() {
		var raw string
		if live != "" {
			name := filepath.Join(live, candidate.File)
			info, e := os.Lstat(name)
			if os.IsNotExist(e) {
				continue
			}
			if e != nil || !info.Mode().IsRegular() {
				return "", manualDrift
			}
			b, e := os.ReadFile(name)
			if e != nil {
				return "", manualDrift
			}
			raw = string(b)
		} else {
			entry := c.entries[r.base+candidate.File]
			if entry.id == "" {
				continue
			}
			var e error
			raw, e = r.blob(entry, r.base+candidate.File)
			if e != nil {
				return "", e
			}
		}
		if !strings.HasPrefix(raw, "---\n") && !strings.HasPrefix(raw, "---\r\n") {
			continue
		}
		m, e := manualMeta(raw, "implementer", "drafted-by")
		if e != nil {
			if live == "" {
				return "", e
			}
			return "", manualDrift
		}
		for _, key := range candidate.Keys {
			if slices.Contains(c.roster, m[key]) {
				return m[key], nil
			}
		}
	}
	return "", nil
}

func (r *manualRepo) admission(a manualAdmission, t manualTransition, p *manualCommit, decision string, validate func(*manualCommit, string) error) error {
	fail := manualAdmissionError(a.Agent)
	var review, execution *manualCommit
	var reviewRaw, executionRaw string
	caught := false
	for _, proof := range a.Evidence {
		c, raw, e := r.passage(proof, p, fail)
		if e != nil {
			return e
		}
		switch {
		case a.Kind == "catch-up" && proof.Path == r.base+"round-01/"+a.Agent+".md":
			if e = r.catchup(c, a, proof, raw); e != nil {
				return e
			}
			caught = true
		case a.Kind == "completed-substitution" && proof.Path == r.base+"review/consensus.md":
			if review != nil && reviewRaw != raw {
				return fail
			}
			review, e = r.firstBlob(c, proof.Path)
			if e != nil {
				return e
			}
			reviewRaw = raw
		case a.Kind == "completed-substitution" && proof.Path == r.base+"IMPLEMENTATION.md":
			if execution != nil && executionRaw != raw {
				return fail
			}
			execution, e = r.firstBlob(c, proof.Path)
			if e != nil {
				return e
			}
			executionRaw = raw
		}
	}
	if a.Kind == "catch-up" {
		if !caught {
			return fail
		}
		return nil
	}
	old := t.before.prompt["implementer"]
	if old == "" || !slices.Contains(t.before.roster, old) || slices.Contains(t.at.roster, old) || t.before.prompt["facilitator"] != a.Agent || t.at.prompt["implementer"] != a.Agent || !hasManualID(decision, old) || !hasManualID(decision, a.Agent) {
		return fail
	}
	if !ancestor(t.at, review) || !ancestor(review, execution) || !slices.Contains(review.roster, a.Agent) {
		return fail
	}
	pinned, e := r.read(execution, r.base+"review/consensus.md")
	if e != nil {
		return e
	}
	if pinned != reviewRaw {
		return fail
	}
	rm, e := manualMeta(reviewRaw, "idea", "blocked", "outstanding_agreed_fixes", "reviewed-commit", "review-cycle", "draft", "strict_gate_clean", "closing_review_round")
	if e != nil {
		return fail
	}
	em, e := manualMeta(executionRaw, "idea", "implementer", "status", "head-commit", "review-status")
	if e != nil {
		return fail
	}
	if em["idea"] != r.slug || em["implementer"] != a.Agent || em["status"] != "complete" || rm["idea"] != r.slug {
		return fail
	}
	if v, ok := em["review-status"]; ok && v != "complete" {
		return fail
	}
	if v, ok := rm["blocked"]; ok && !strings.EqualFold(v, "false") {
		return fail
	}
	fixes, err := strconv.ParseUint(rm["outstanding_agreed_fixes"], 10, 64)
	if err != nil || fixes != 0 || em["head-commit"] != "" && rm["reviewed-commit"] != "" && em["head-commit"] != rm["reviewed-commit"] {
		return fail
	}
	completion, ok := manualSection(executionRaw, "Completion")
	if !ok || !strings.Contains(completion, "review/consensus.md") {
		return fail
	}
	for key, label := range map[string]string{"review-cycle": "cycle", "draft": "draft"} {
		if rm[key] != "" && !regexp.MustCompile(`(?i)\b`+label+`\s+`+regexp.QuoteMeta(rm[key])+`\b`).MatchString(completion) {
			return fail
		}
	}
	required, e := r.reviewers(review, "")
	if e != nil {
		return e
	}
	votes := ParseSignoffDocument("review/consensus.md", reviewRaw).Signoffs
	seen := map[string]bool{}
	independent := false
	for _, v := range votes {
		status, e := CanonicalStatus(v.Status)
		if seen[v.Agent] || e != nil || status == StatusBlock || status == StatusReservations && v.Notes == "" {
			return fail
		}
		if e = r.eligibleAtFiling(review, "review/consensus.md", v); e != nil {
			if e == manualUnavailable {
				return e
			}
			return fail
		}
		seen[v.Agent] = true
		if v.Agent != a.Agent && slices.Contains(required, v.Agent) {
			independent = true
		}
	}
	for _, id := range append(slices.Clone(required), a.Agent) {
		if !seen[id] {
			return fail
		}
	}
	if !independent {
		return fail
	}
	if strings.EqualFold(review.prompt["strict_gate"], "true") {
		round, e := strconv.Atoi(rm["closing_review_round"])
		if clean, declared := rm["strict_gate_clean"]; declared {
			if clean != "true" {
				return fail
			}
		} else {
			body, _, _ := strings.Cut(reviewRaw, "\n## Signoffs")
			matches := regexp.MustCompile(`(?im)^.*review/round-([0-9]+).*\b(?:zero findings|clean result)\b.*$`).FindAllStringSubmatch(body, -1)
			if len(matches) != 1 {
				return fail
			}
			cited, err := strconv.Atoi(matches[0][1])
			if err != nil || rm["closing_review_round"] != "" && cited != round {
				return fail
			}
			round = cited
			e = nil
		}
		if e != nil || round < 1 {
			return fail
		}
		if review.entries[r.base+"review"].mode != "040000" {
			return fail
		}
		for p := range review.entries {
			if suffix, ok := strings.CutPrefix(p, r.base+"review/round-"); ok {
				if n, err := strconv.Atoi(suffix); err == nil && n > round {
					return fail
				}
			}
		}
		for _, id := range required {
			if id == a.Agent {
				continue
			}
			raw, e := r.read(review, fmt.Sprintf("%sreview/round-%02d/%s.md", r.base, round, id))
			if e != nil {
				return fail
			}
			m, e := manualMeta(raw, "idea", "agent", "review-round", "reviewed-commit", "scope")
			if e != nil || m["agent"] != id || m["idea"] != r.slug || m["review-round"] != strconv.Itoa(round) || m["reviewed-commit"] == "" || m["reviewed-commit"] != rm["reviewed-commit"] {
				return fail
			}
			scope, declared := m["scope"]
			full := scope == "full" || !declared && manualFullScope.MatchString(raw)
			if !full || !hasNonEmptySection(raw, "## Refutation attempts") || !hasHeadingLine(raw, "## Findings") {
				return fail
			}
			if strictReviewHasFinding(raw) {
				return fail
			}
		}
	}
	// Verify each seat used by the closing review. A second substitution
	// that depends on this provisional seat makes a cycle.
	for _, transition := range review.changes {
		for _, id := range distinctIDs(transition.at.roster, transition.before.roster) {
			if (transition.at != t.at || id != a.Agent) && seen[id] {
				if err := validate(transition.at, id); err != nil {
					return fail
				}
			}
		}
	}
	return nil
}

func manualSection(raw, heading string) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if line == "## "+heading {
			end := i + 1
			for end < len(lines) && !strings.HasPrefix(lines[end], "## ") {
				end++
			}
			return strings.Join(lines[i+1:end], "\n"), true
		}
	}
	return "", false
}

type manualVote struct {
	Signoff
	text, origin   string
	bad, protected bool
}

type manualDoc struct {
	raw      string // complete normalized bytes, including any verified archive suffix
	decision string
	votes    []manualVote
}

func makeManualDoc(p, raw string) manualDoc {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	d := manualDoc{raw: raw, decision: raw}
	lines := strings.Split(raw, "\n")
	votes := ParseSignoffDocument(p, raw).Signoffs
	for i, v := range votes {
		end := len(lines)
		if i+1 < len(votes) {
			end = votes[i+1].Line - 1
		}
		d.votes = append(d.votes, manualVote{Signoff: v, text: strings.TrimSpace(strings.Join(lines[v.Line-1:end], "\n"))})
	}
	return d
}

func (r *manualRepo) eligibleAtFiling(c *manualCommit, p string, v Signoff) error {
	// Walk each applicable parent once, including all origins of a merge.
	stack := []*manualCommit{c}
	seen := map[*manualCommit]bool{}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[node] {
			continue
		}
		seen[node] = true
		current, err := r.read(node, r.base+p)
		if err != nil {
			return err
		}
		current = strings.ReplaceAll(current, "\r\n", "\n")
		inherited := false
		for _, parent := range node.parents {
			entry := parent.entries[r.base+p]
			if entry.id == "" {
				continue
			}
			old, err := r.blob(entry, r.base+p)
			if err != nil {
				return err
			}
			old = strings.ReplaceAll(old, "\r\n", "\n")
			if old == current || strings.HasPrefix(current, old) && slices.ContainsFunc(makeManualDoc(p, old).votes, func(previous manualVote) bool { return previous.Line == v.Line && previous.Signoff == v }) {
				inherited = true
				stack = append(stack, parent)
			}
		}
		if !inherited && !slices.Contains(node.roster, v.Agent) {
			return manualVoteError(v)
		}
	}
	return nil
}
func manualVoteError(v Signoff) error {
	return fmt.Errorf("line %d: unrecorded historical signoff for %s", v.Line, v.Agent)
}
func activeDecision(p string) bool {
	return p == "consensus.md" || p == "review/consensus.md" || p == "FINAL.md"
}

type manualObligation struct {
	quota.Obligation
	origin   string
	captured *manualCommit
	disposed bool
}
type decisionState struct {
	docs   map[string]manualDoc
	errors []string
}
type ManualMembership struct {
	Current, Known []string
	Reviewers      []string
	ReviewError    error
	Retained       []quota.Obligation
	Errors         []string
	Collapsed      bool
	docs           map[string]manualDoc
	disposed       map[string]bool
}

func (m *ManualMembership) Effective(p string) (current []Signoff) {
	for _, filed := range m.docs[p].votes {
		if !m.disposed[filed.origin] {
			current = append(current, filed.Signoff)
		}
	}
	return current
}

func manualPaths(t map[string]manualDoc) []string { return slices.Sorted(maps.Keys(t)) }

func docProblem(s *decisionState, msg string) {
	if !slices.Contains(s.errors, msg) {
		s.errors = append(s.errors, msg)
	}
}

func (r *manualRepo) decisionFiles(c *manualCommit, live string) (map[string]manualDoc, error) {
	out := map[string]manualDoc{}
	candidate := func(p string) bool {
		// A FINAL archive can use any Markdown name in the idea directory.
		return strings.HasSuffix(p, ".md") && (path.Dir(p) == "." || strings.Contains(path.Base(p), "consensus"))
	}
	add := func(p, raw string) {
		d := makeManualDoc(p, raw)
		if activeDecision(p) || strings.Contains(path.Base(p), "consensus") || len(d.votes) > 0 {
			out[p] = d
		}
	}
	if live != "" {
		e := filepath.WalkDir(live, func(name string, ent os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(live, name)
			if e != nil {
				return e
			}
			rel = filepath.ToSlash(rel)
			if rel == "review" && !ent.IsDir() {
				return manualEvidence(r.base + rel)
			}
			if ent.IsDir() || !candidate(rel) {
				return nil
			}
			if !ent.Type().IsRegular() {
				if activeDecision(rel) || strings.Contains(ent.Name(), "consensus") {
					return manualEvidence(r.base + rel)
				}
				return nil
			}
			raw, e := os.ReadFile(name)
			if e != nil {
				return e
			}
			add(rel, string(raw))
			return nil
		})
		return out, e
	}
	e := r.files(c, strings.TrimSuffix(r.base, "/"), func(p string, ent manualEntry) error {
		rel := strings.TrimPrefix(p, r.base)
		if rel == "review" {
			return manualEvidence(p)
		}
		if !candidate(rel) {
			return nil
		}
		if ent.mode != "100644" && ent.mode != "100755" {
			if activeDecision(rel) || strings.Contains(path.Base(rel), "consensus") {
				return manualEvidence(p)
			}
			return nil
		}
		raw, e := r.blob(ent, p)
		if e != nil {
			return e
		}
		add(rel, raw)
		return nil
	})
	return out, e
}

func carryVotes(d *manualDoc, previous manualDoc) {
	for i, old := range previous.votes {
		if i >= len(d.votes) {
			break
		}
		v := &d.votes[i]
		if old.Line != v.Line || old.text != v.text {
			continue
		}
		v.bad = v.bad || old.bad
		if v.origin == "" {
			v.origin = old.origin
		} else if v.origin != old.origin && old.protected {
			v.bad = true
		}
		v.protected = v.protected || old.protected
	}
}
func protectedVote(d manualDoc) (manualVote, bool) {
	for _, v := range d.votes {
		if v.protected {
			return v, true
		}
	}
	return manualVote{}, false
}

func (r *manualRepo) advanceDocuments(c *manualCommit, live string, parents []decisionState) (decisionState, error) {
	docs, e := r.decisionFiles(c, live)
	s := decisionState{docs: docs}
	if e != nil {
		return s, e
	}
	for _, parent := range parents {
		for _, msg := range parent.errors {
			docProblem(&s, msg)
		}
		for _, p := range manualPaths(parent.docs) {
			old := parent.docs[p]
			d, exists := docs[p]
			first, protected := protectedVote(old)
			if exists && d.raw == old.raw {
				if d.decision != old.decision {
					raw := d.raw
					d = makeManualDoc(p, old.decision)
					d.raw = raw
				}
				carryVotes(&d, old)
				docs[p] = d
				continue
			}
			if len(old.votes) > 0 && activeDecision(p) && exists && strings.HasPrefix(d.raw, old.raw) {
				if _, ok := appendedDecision(p, old.raw, d.raw, p == "FINAL.md"); ok {
					carryVotes(&d, old)
					docs[p] = d
					continue
				}
			}
			if !activeDecision(p) && !protected {
				continue
			}
			archive := ""
			verified := ""
			if activeDecision(p) {
				for _, candidate := range manualPaths(docs) {
					if activeDecision(candidate) || path.Dir(p) != path.Dir(candidate) || p != "FINAL.md" && !strings.Contains(path.Base(candidate), "consensus") {
						continue
					}
					if _, already := parent.docs[candidate]; already || len(old.votes) == 0 && !cliArchiveName.MatchString(path.Base(candidate)) {
						continue
					}
					if raw, ok := ArchivedDecision(candidate, old.raw, docs[candidate].raw); ok {
						if archive != "" {
							archive = ""
							break
						}
						archive = candidate
						verified = raw
					}
				}
			}
			if archive != "" {
				a := makeManualDoc(archive, verified)
				a.raw = docs[archive].raw
				carryVotes(&a, old)
				docs[archive] = a
				continue
			}
			if protected {
				carryVotes(&d, old)
				if exists {
					docs[p] = d
				}
				reported := false
				for _, v := range old.votes {
					if !v.protected {
						continue
					}
					idx := slices.IndexFunc(d.votes, func(now manualVote) bool { return now.Agent == v.Agent && now.Line == v.Line })
					if idx >= 0 && d.votes[idx].text == v.text {
						continue
					}
					if idx < 0 {
						idx = slices.IndexFunc(d.votes, func(now manualVote) bool { return now.Agent == v.Agent })
					}
					if idx < 0 {
						docProblem(&s, "missing historical signoff for "+v.Agent)
					} else {
						docProblem(&s, manualVoteError(d.votes[idx].Signoff).Error())
					}
					reported = true
				}
				if !reported {
					// The vote blocks match, but the decision prefix or suffix changed.
					docProblem(&s, manualVoteError(first.Signoff).Error())
				}
			}
		}
	}
	for _, p := range manualPaths(docs) {
		d := docs[p]
		// The parent comparison above sets decision only at a verified boundary.
		if c.prompt != nil && cliArchiveName.MatchString(path.Base(p)) && d.decision == d.raw && len(d.votes) > 0 {
			marker, _, _ := strings.Cut(d.raw, "\n\n## Reopen reason\n\n")
			line := strings.Count(marker, "\n") + 1
			i := slices.IndexFunc(d.votes, func(v manualVote) bool { return v.Line >= line })
			if i < 0 {
				i = len(d.votes) - 1
			}
			docProblem(&s, manualVoteError(d.votes[i].Signoff).Error())
		}
		if !activeDecision(p) && !strings.Contains(path.Base(p), "consensus") {
			_, protected := protectedVote(d)
			if !protected {
				delete(docs, p)
				continue
			}
		}
		if c.prompt == nil {
			continue
		} // Before kickoff, carry only the verified decision bytes.
		for i := range d.votes {
			v := &d.votes[i]
			if v.origin == "" {
				v.origin = fmt.Sprintf("%s/%s/%s/%d", c.id, live+p, v.Agent, v.Line)
				v.bad = !slices.Contains(c.roster, v.Agent)
			}
			if p == "FINAL.md" {
				v.protected = true
			}
			if v.bad {
				docProblem(&s, manualVoteError(v.Signoff).Error())
			}
		}
		docs[p] = d
	}
	return s, nil
}

func (r *manualRepo) capture(c *manualCommit, s *decisionState, departed []string, obs *[]manualObligation, seen map[string]bool) error {
	add := func(kind, agent, p, text, origin string) {
		if seen[origin] {
			return
		}
		seen[origin] = true
		*obs = append(*obs, manualObligation{Obligation: quota.Obligation{ID: retainedID(kind, agent, p, text), Kind: kind, Agent: agent, Path: p, Text: text}, origin: origin, captured: c})
	}
	for _, p := range manualPaths(s.docs) {
		d := s.docs[p]
		for i := range d.votes {
			v := &d.votes[i]
			if !activeDecision(p) {
				v.protected = true
			}
			if !slices.Contains(departed, v.Agent) {
				continue
			}
			v.protected = true
			st, e := CanonicalStatus(v.Status)
			if e != nil || st != StatusAccept && v.Notes == "" || st == StatusBlock && v.CounterProposal == "" {
				docProblem(s, manualVoteError(v.Signoff).Error())
				continue
			}
			if st == StatusBlock {
				add("veto", v.Agent, p, v.text, v.origin)
			}
		}
		s.docs[p] = d
	}
	participant := regexp.MustCompile(`^(?:review/)?round-[0-9]{2,}/([^/]+)\.md$`)
	return r.files(c, strings.TrimSuffix(r.base, "/"), func(p string, ent manualEntry) error {
		rel := strings.TrimPrefix(p, r.base)
		m := participant.FindStringSubmatch(rel)
		if m == nil || !slices.Contains(departed, m[1]) {
			return nil
		}
		raw, e := r.blob(ent, p)
		if e != nil {
			return e
		}
		participantObligations(raw, strings.EqualFold(c.prompt["strict_gate"], "true"), func(kind, text string) { add(kind, m[1], rel, text, retainedID(kind, m[1], rel, text)) })
		return nil
	})
}

func cloneDecisionState(s decisionState) decisionState {
	out := decisionState{docs: map[string]manualDoc{}, errors: slices.Clone(s.errors)}
	for p, d := range s.docs {
		d.votes = slices.Clone(d.votes)
		out.docs[p] = d
	}
	return out
}

func (r *manualRepo) documents(dir string) (decisionState, []manualObligation, error) {
	states := map[*manualCommit]decisionState{}
	children := map[*manualCommit]int{}
	for _, c := range r.order {
		for _, p := range c.parents {
			children[p]++
		}
	}
	obs := []manualObligation{}
	seen := map[string]bool{}
	for _, c := range r.order {
		if c.entries[strings.TrimSuffix(r.base, "/")].id == "" {
			continue
		}
		var parents []decisionState
		for _, p := range c.parents {
			s := states[p]
			if p.prompt != nil && !slices.Equal(p.roster, c.roster) {
				s = cloneDecisionState(s)
				if e := r.capture(p, &s, distinctIDs(p.roster, c.roster), &obs, seen); e != nil {
					return s, nil, e
				}
			}
			parents = append(parents, s)
			children[p]--
			if children[p] == 0 {
				delete(states, p)
			}
		}
		if len(c.parents) == 1 && len(parents) == 1 && c.entries[strings.TrimSuffix(r.base, "/")] == c.parents[0].entries[strings.TrimSuffix(r.base, "/")] {
			states[c] = parents[0]
			continue
		}
		state, e := r.advanceDocuments(c, "", parents)
		if e != nil {
			return state, nil, e
		}
		states[c] = state
	}
	live, e := r.advanceDocuments(r.head, dir, []decisionState{states[r.head]})
	return live, obs, e
}

func strictReviewHasFinding(raw string) bool {
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		m := retainedFinding.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		_, title, _ := strings.Cut(line, "]")
		title = strings.ToLower(strings.TrimSpace(title))
		if title != "none" && title != "none." && title != "<title>" {
			return true
		}
		level := len(strings.TrimSpace(line)) - len(strings.TrimLeft(strings.TrimSpace(line), "#"))
		for _, next := range lines[i+1:] {
			body := strings.TrimSpace(next)
			hashes := len(body) - len(strings.TrimLeft(body, "#"))
			if hashes > 0 && hashes <= level && len(body) > hashes && body[hashes] == ' ' {
				break
			}
			if body == "" {
				continue
			}
			if title != "<title>" && strings.EqualFold(strings.TrimSuffix(body, "."), "No "+m[1]+" findings") {
				continue
			}
			if title == "<title>" && strings.HasPrefix(body, "<") && strings.HasSuffix(body, ">") {
				continue
			}
			return true
		}
	}
	return false
}

var manualFullScope = regexp.MustCompile(`(?im)^\s*(?:I (?:performed|completed) (?:a |the )?(?:fresh )?full-scope review\b|(?:review )?scope: full(?:-scope review)?[.\t ]*$)`)
var canonicalRoundPath = regexp.MustCompile(`^(review/)?round-([0-9]{2,})/([A-Za-z0-9][A-Za-z0-9._-]*)\.md$`)

func (r *manualRepo) independent(c *manualCommit, p, raw string, ob manualObligation) (string, bool) {
	rel := strings.TrimPrefix(p, r.base)
	m, e := manualMeta(raw, "idea", "drafted-by", "author", "agent", "review-round", "round", "reviewed-commit")
	if e != nil || m["idea"] != r.slug {
		return "", false
	}
	author := ""
	if parts := canonicalRoundPath.FindStringSubmatch(rel); parts != nil {
		n, _ := strconv.Atoi(parts[2])
		key := "round"
		if parts[1] != "" {
			key = "review-round"
		}
		if m["agent"] != parts[3] || m[key] != strconv.Itoa(n) {
			return "", false
		}
		author = m["agent"]
	} else if activeDecision(rel) {
		author = m["drafted-by"]
		if author == "" {
			author = m["author"]
		}
		signed := map[string]bool{}
		for _, v := range ParseSignoffDocument(p, raw).Signoffs {
			status, e := CanonicalStatus(v.Status)
			if signed[v.Agent] || e != nil || status == StatusBlock || status == StatusReservations && v.Notes == "" || r.eligibleAtFiling(c, rel, v) != nil {
				return "", false
			}
			signed[v.Agent] = true
		}
		if !signed[author] {
			return "", false
		}
		voters := c.roster
		if rel == "review/consensus.md" {
			voters, e = r.reviewers(c, "")
			if e != nil {
				return "", false
			}
		}
		for _, id := range voters {
			if !signed[id] {
				return "", false
			}
		}
	} else {
		return "", false
	}
	id, err := r.implementer(c, "")
	designated := c.prompt["implementer"]
	return author, err == nil && (id != "" || designated != "") && slices.Contains(c.roster, author) && author != ob.Agent && author != id && author != designated
}

var repairAffirmation = regexp.MustCompile(`(?i)\b(closed|verified|fixed|repaired|resolved)\b`)
var repairNegation = regexp.MustCompile(`(?i)\b(?:not|never|cannot|cannot be|unverified|unresolved|unfixed|failed|still open)\b`)

func affirmedRepair(passage string) bool {
	return repairAffirmation.MatchString(passage) && !repairNegation.MatchString(passage)
}

func (r *manualRepo) disposition(d manualDisposition, p *manualCommit, ob manualObligation) error {
	fail := manualDispositionError(d.ID)
	// A disposition can be published with the capture or at a later revision.
	if !ancestor(ob.captured, p) {
		return fail
	}
	type evidence struct {
		c, first    *manualCommit
		raw         string
		proof       manualPassage
		independent bool
	}
	var items []evidence
	for _, proof := range d.Evidence {
		c, raw, e := r.passage(proof, p, fail)
		if e != nil {
			return e
		}
		first, e := r.firstBlob(c, proof.Path)
		if e != nil {
			return e
		}
		_, independent := r.independent(first, proof.Path, raw, ob)
		items = append(items, evidence{c, first, raw, proof, independent})
	}
	switch d.Kind {
	case "quotation", "resolved":
		if ob.Kind == "veto" || d.Kind == "quotation" && ob.Kind != "dispute" {
			return fail
		}
		original, accepted := false, false
		for _, ev := range items {
			rel := strings.TrimPrefix(ev.proof.Path, r.base)
			s := ev.proof.Text
			if rel == ob.Path && strings.Contains(s, ob.Text) {
				original = true
			}
			if !ev.independent || !strings.HasPrefix(rel, "review/") && !activeDecision(rel) {
				continue
			}
			if d.Kind == "quotation" {
				accepted = accepted || retainedNoDispute.MatchString(strings.ReplaceAll(s, "`", "")) || strings.Contains(s, d.ID) && affirmedRepair(s)
			} else {
				accepted = accepted || (strings.Contains(s, d.ID) || strings.Contains(s, ob.Text)) && affirmedRepair(s)
			}
		}
		if !accepted || d.Kind == "quotation" && !original {
			return fail
		}
	case "owner-ruling":
		if ob.Kind != "veto" {
			return fail
		}
		rel, e := r.relay(*d.Authority, p, vetoDecision{r.slug, d.ID})
		if e != nil {
			return e
		}
		start := 0
		cutoff := rel.c
		var original *manualPassage
		if len(items) > 0 && !items[0].independent {
			if len(items) < 3 || !originalSelection(items[0].proof.Text, d.Authority.Quote) || !ancestor(items[0].c, rel.c) || items[0].c == rel.c ||
				!strings.Contains(items[0].proof.Text, d.ID) && !strings.Contains(items[0].proof.Text, ob.Path) {
				return fail
			}
			original = &items[0].proof
			cutoff = items[0].c
			start = 1
		} else if strings.Contains(strings.ToLower(rel.raw), "retrospective") {
			return fail
		}
		if len(items) < start+2 {
			return fail
		}
		ruling, e := r.firstRuling(rel, original, cutoff, d.Authority.Quote)
		if e != nil {
			return e
		}
		q, repair := items[start], items[start+1]
		filed := r.commits[strings.SplitN(ob.origin, "/", 2)[0]]
		if !ancestor(filed, ruling) || !q.independent || !repair.independent || !ancestor(ruling, q.first) || ruling == q.first || !ancestor(q.first, repair.first) || q.first == repair.first || !strings.Contains(q.proof.Text, d.Authority.Quote) {
			return fail
		}
		quotedPath := strings.TrimPrefix(q.proof.Path, r.base)
		if !strings.Contains(repair.proof.Text, d.ID) && !strings.Contains(repair.proof.Text, quotedPath) && !strings.Contains(repair.proof.Text, ob.Path) || !affirmedRepair(repair.proof.Text) {
			return fail
		}
		// The next independent artifact on the issue must carry the ruling.
		// An explicit response, issue ID, or quote binds that artifact to this decision.
		for _, c := range r.order {
			if c == ruling || c == q.first || !ancestor(ruling, c) || !ancestor(c, q.first) {
				continue
			}
			err := r.files(c, strings.TrimSuffix(r.base, "/"), func(path string, ent manualEntry) error {
				rp := strings.TrimPrefix(path, r.base)
				if canonicalRoundPath.FindStringSubmatch(rp) == nil && !activeDecision(rp) {
					return nil
				}
				raw, e := r.blob(ent, path)
				if e != nil {
					return e
				}
				if !strings.Contains(raw, d.ID) && !strings.Contains(raw, d.Authority.Quote) && !strings.Contains(raw, ob.Path) {
					return nil
				}
				if _, ok := r.independent(c, path, raw, ob); !ok {
					return nil
				}
				first, e := r.firstBlob(c, path)
				if e != nil {
					return e
				}
				if first == c {
					return fail
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func readRecordedMembership(dir string, indexedQuota map[string]bool) (*ManualMembership, error) {
	if e := manualStoreGate(dir); e != nil {
		return nil, e
	}
	r, e := openManualRepo(quota.IdeaRoot(dir), filepath.Base(dir))
	if e != nil {
		return nil, e
	}
	defer r.close()
	if e = r.loadTrees(dir, indexedQuota); e != nil {
		return nil, e
	}
	if e = r.lineage(); e != nil {
		return nil, e
	}
	if e = r.changes(); e != nil {
		return nil, e
	}
	promptPath := filepath.Join(dir, "00-prompt.md")
	if info, e := os.Lstat(promptPath); e != nil || !info.Mode().IsRegular() {
		return nil, manualDrift
	}
	raw, e := os.ReadFile(promptPath)
	if e != nil {
		return nil, manualDrift
	}
	live, ids, t, e := readManualPrompt(string(raw))
	if e == manualAuthorityError {
		return nil, e
	}
	if e != nil || live["idea"] != r.slug || t != r.head.track || !slices.Equal(ids, r.head.roster) {
		return nil, manualDrift
	}
	m := &ManualMembership{Current: ids, Known: slices.Clone(r.commits[r.head.history.Kickoff].roster), disposed: map[string]bool{}}
	for _, tr := range r.head.changes {
		m.Known = append(m.Known, distinctIDs(tr.at.roster, m.Known)...)
	}
	m.Reviewers, m.ReviewError = r.reviewers(r.head, "")
	if m.ReviewError == nil {
		voters, e := r.reviewers(r.head, dir)
		if e != nil || !slices.Equal(voters, m.Reviewers) {
			m.ReviewError = manualDrift
		}
	}
	state, obligations, e := r.documents(dir)
	if e != nil {
		return nil, e
	}
	m.docs = state.docs
	if _, active := state.docs["consensus.md"]; !active && t == track.Fast {
		d := state.docs["FINAL.md"]
		m.Collapsed = hasHeadingLine(d.raw, "## Signoffs")
	}
	used := map[string]bool{}
	for i, disp := range r.head.history.Dispositions {
		if used[disp.ID] {
			return nil, manualDispositionError(disp.ID)
		}
		used[disp.ID] = true
		j := slices.IndexFunc(obligations, func(ob manualObligation) bool { return ob.ID == disp.ID })
		if j < 0 {
			return nil, manualDispositionError(disp.ID)
		}
		ob := &obligations[j]
		if e = r.disposition(disp, r.head.dispositionP[i], *ob); e != nil {
			return nil, e
		}
		ob.disposed = true
		if ob.Kind == "veto" {
			m.disposed[ob.origin] = true
		}
	}
	for _, ob := range obligations {
		if !ob.disposed {
			m.Retained = append(m.Retained, ob.Obligation)
		}
	}
	for _, path := range manualPaths(m.docs) {
		doc := m.docs[path]
		votes := map[string]bool{}
		historical := path != "consensus.md" && path != "review/consensus.md"
		if historical && len(doc.votes) > 0 {
			declared := frontmatterValue(doc.decision, "idea")
			if declared != "" && declared != r.slug {
				docProblem(&state, fmt.Sprintf("frontmatter idea=%q but this is the consensus for %q", declared, r.slug))
			}
		}
		for _, v := range doc.votes {
			status, err := CanonicalStatus(v.Status)
			if (historical || v.protected) && (err != nil || status != StatusAccept && v.Notes == "" || status == StatusBlock && v.CounterProposal == "") {
				docProblem(&state, manualVoteError(v.Signoff).Error())
			}
			if m.disposed[v.origin] {
				continue
			}
			if votes[v.Agent] && (historical || v.protected) {
				docProblem(&state, manualVoteError(v.Signoff).Error())
			}
			votes[v.Agent] = true
		}
	}
	m.Errors = state.errors

	return m, nil
}

func hasManualRecord(dir string) (bool, error) {
	if manualPresent(dir, nil) {
		return true, nil
	}
	records, _, err := manualRecords(filepath.Dir(dir))
	return manualPresent(dir, records), err
}

func ReadManualMembership(dir string) (*ManualMembership, error) {
	recorded, err := hasManualRecord(dir)
	if err != nil || !recorded {
		return nil, err
	}
	return readRecordedMembership(dir, nil)
}

// InspectMutationQuota validates a manual record before a quota mutation gate.
func InspectMutationQuota(dir string) (QuotaView, error) {
	recorded, err := hasManualRecord(dir)
	if err != nil {
		return QuotaView{}, err
	}
	if !recorded {
		return InspectQuota(dir)
	}
	if err = checkRecordedStoreConflict(dir); err != nil {
		return QuotaView{}, err
	}
	_, err = readRecordedMembership(dir, nil)
	return QuotaView{}, err
}

func (m *ManualMembership) Decision(p string) (string, bool) {
	d, ok := m.docs[p]
	return d.decision, ok
}
