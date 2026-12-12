package authoringguard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

var (
	ErrNotStrictJSON   = errors.New("settings are not strict JSON")
	ErrUnexpectedShape = errors.New("settings have an unexpected shape")
	ErrSharedGroup     = errors.New("authoring guard shares a handler group")
)

type Action string
type State string
type jsonSpan struct{ start, end int }

const currentEntry = `{"matcher":"Write|Edit","hooks":[{"type":"command","command":"roundfix hook authoring-write || exit 0","timeout":10}]}`

type entryDocument struct {
	root, hooks, list  jsonSpan
	fields, hookFields map[string]jsonSpan
	groups             []jsonSpan
	owned              []int
	current            bool
}

func readEntry(data []byte) (d entryDocument, err error) {
	if data == nil {
		return d, nil
	}
	if !json.Valid(data) {
		return d, ErrNotStrictJSON
	}
	d.root = jsonSpan{len(data) - len(bytes.TrimLeft(data, " \t\r\n")), len(bytes.TrimRight(data, " \t\r\n"))}
	d.fields, err = objectSpans(data[d.root.start:d.root.end], d.root.start)
	if err != nil {
		return
	}
	var ok bool
	d.hooks, ok = d.fields["hooks"]
	if !ok {
		return
	}
	d.hookFields, err = objectSpans(data[d.hooks.start:d.hooks.end], d.hooks.start)
	if err != nil {
		return
	}
	d.list, ok = d.hookFields["PreToolUse"]
	if !ok {
		return
	}
	if data[d.list.start] != '[' {
		return d, ErrUnexpectedShape
	}
	dec := json.NewDecoder(bytes.NewReader(data[d.list.start:d.list.end]))
	_, err = dec.Token()
	if err != nil {
		return
	}
	for dec.More() {
		var raw json.RawMessage
		if err = dec.Decode(&raw); err != nil {
			return
		}
		end := d.list.start + int(dec.InputOffset())
		d.groups = append(d.groups, jsonSpan{end - len(raw), end})
		var g struct{ Hooks []struct{ Command string } }
		if json.Unmarshal(raw, &g) != nil {
			continue
		}
		owned := false
		for _, h := range g.Hooks {
			if strings.HasPrefix(h.Command, "roundfix hook authoring-write") {
				owned = true
			}
		}
		if owned {
			if len(g.Hooks) != 1 {
				return d, ErrSharedGroup
			}
			d.owned = append(d.owned, len(d.groups)-1)
			var a, b any
			if err = json.Unmarshal(raw, &a); err != nil {
				return
			}
			if err = json.Unmarshal([]byte(currentEntry), &b); err != nil {
				return
			}
			d.current = reflect.DeepEqual(a, b)
		}
	}
	return
}
func Inspect(data []byte) (State, error) {
	d, e := readEntry(data)
	if e != nil {
		return "", e
	}
	if len(d.owned) == 0 {
		return "missing", nil
	}
	if len(d.owned) == 1 && d.current {
		return "present", nil
	}
	return "other-form", nil
}
func Edit(data []byte, declared bool) ([]byte, Action, error) {
	d, e := readEntry(data)
	if e != nil {
		return nil, "", e
	}
	if !declared && len(d.owned) == 0 {
		return bytes.Clone(data), "", nil
	}
	if declared && len(d.owned) == 1 && d.current {
		return bytes.Clone(data), "unchanged", nil
	}
	action := Action("added")
	if !declared {
		action = "removed"
	} else if len(d.owned) > 0 {
		action = "replaced"
	} else if data == nil {
		action = "created"
	}
	if data == nil {
		data = []byte("{}\n")
		d, e = readEntry(data)
		if e != nil {
			return nil, "", e
		}
	}
	nl := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	unit := "  "
	for _, line := range strings.Split(string(data), "\n") {
		trim := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trim, `"`) && len(trim) < len(line) {
			unit = line[:len(line)-len(trim)]
			break
		}
	}
	var edits []settingsEdit
	if d.hooks.end == 0 {
		edits = append(edits, insertMembers(d.root, d.fields, []string{`"hooks": {` + nl + unit + unit + `"PreToolUse": [` + currentEntry + `]` + nl + unit + `}`}, "", nl))
	} else if d.list.end == 0 {
		edits = append(edits, insertMembers(d.hooks, d.hookFields, []string{`"PreToolUse": [` + currentEntry + `]`}, unit, nl))
	} else {
		remove := map[int]bool{}
		for n, i := range d.owned {
			if declared && n == 0 {
				edits = append(edits, settingsEdit{d.groups[i], []byte(currentEntry)})
			} else {
				remove[i] = true
			}
		}
		var kept []int
		for i := range d.groups {
			if !remove[i] {
				kept = append(kept, i)
			}
		}
		if len(kept) == 0 && len(d.groups) > 0 {
			edits = append(edits, settingsEdit{jsonSpan{d.groups[0].start, d.groups[len(d.groups)-1].end}, nil})
		} else if len(kept) > 0 {
			if kept[0] > 0 {
				edits = append(edits, settingsEdit{jsonSpan{d.groups[0].start, d.groups[kept[0]].start}, nil})
			}
			for n, i := range kept {
				next := len(d.groups)
				if n+1 < len(kept) {
					next = kept[n+1]
				}
				if next > i+1 {
					edits = append(edits, settingsEdit{jsonSpan{d.groups[i].end, d.groups[next-1].end}, nil})
				}
			}
		}
		if declared && len(d.owned) == 0 {
			pos := d.list.start + 1
			prefix := ""
			if len(d.groups) > 0 {
				pos = d.groups[len(d.groups)-1].end
				prefix = ", "
			}
			edits = append(edits, settingsEdit{jsonSpan{pos, pos}, []byte(prefix + currentEntry)})
		}
	}
	out := applySettingsEdits(data, edits)
	state, e := Inspect(out)
	if e != nil {
		return nil, "", fmt.Errorf("validate edited settings: %w", e)
	}
	if declared && state != "present" || !declared && state != "missing" {
		return nil, "", ErrUnexpectedShape
	}
	return out, action, nil
}

type FilePlan struct {
	Path   string
	Action Action
	data   []byte
	mode   os.FileMode
}

func PlanFile(repoRoot string, declared bool) (FilePlan, error) {
	p := FilePlan{Path: filepath.Join(repoRoot, ".claude", "settings.json"), mode: 0644}
	info, e := os.Lstat(p.Path)
	var data []byte
	if e == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return p, fmt.Errorf("settings symbolic link refused")
		}
		p.mode = info.Mode().Perm()
		data, e = os.ReadFile(p.Path)
	}
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return p, fmt.Errorf("read settings: %w", e)
	}
	p.data, p.Action, e = Edit(data, declared)
	return p, e
}
func (p FilePlan) Apply() error {
	if p.Action == "" || p.Action == "unchanged" {
		return nil
	}
	if info, e := os.Lstat(p.Path); e == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("settings symbolic link refused")
	} else if e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	if e := os.MkdirAll(filepath.Dir(p.Path), 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p.Path), ".settings-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(p.mode); e == nil {
		_, e = f.Write(p.data)
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p.Path)
}
func objectSpans(data []byte, offset int) (map[string]jsonSpan, error) {
	if len(data) == 0 || data[0] != '{' {
		return nil, ErrUnexpectedShape
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if _, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("read object opening: %w", err)
	}
	fields := make(map[string]jsonSpan)
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("read object key: %w", err)
		}
		name, ok := token.(string)
		if !ok {
			return nil, ErrUnexpectedShape
		}
		if _, exists := fields[name]; exists {
			return nil, fmt.Errorf("duplicate key %q: %w", name, ErrUnexpectedShape)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("read object value: %w", err)
		}
		end := offset + int(dec.InputOffset())
		fields[name] = jsonSpan{end - len(raw), end}
	}
	return fields, nil
}

type settingsEdit struct {
	jsonSpan
	data []byte
}

func applySettingsEdits(data []byte, edits []settingsEdit) []byte {
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	result := bytes.Clone(data)
	for _, edit := range edits {
		next := make([]byte, 0, len(result)-(edit.end-edit.start)+len(edit.data))
		next = append(next, result[:edit.start]...)
		next = append(next, edit.data...)
		next = append(next, result[edit.end:]...)
		result = next
	}
	return result
}

func insertMembers(object jsonSpan, fields map[string]jsonSpan, members []string, indent, nl string) settingsEdit {
	last := object.start + 1
	for _, span := range fields {
		if span.end > last {
			last = span.end
		}
	}
	prefix := nl + indent + "  "
	if len(fields) > 0 {
		prefix = "," + prefix
	}
	text := prefix + strings.Join(members, ","+nl+indent+"  ")
	// Existing whitespace before the closing brace stays exactly where it was.
	if last == object.end-1 {
		text += nl + indent
	}
	return settingsEdit{jsonSpan{last, last}, []byte(text)}
}
