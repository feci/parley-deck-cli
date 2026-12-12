package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"parley-deck-cli/internal/quota"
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
