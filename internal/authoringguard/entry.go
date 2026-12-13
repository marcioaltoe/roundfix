package authoringguard

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
		data = []byte("{\n}\n")
		d, e = readEntry(data)
		if e != nil {
			return nil, "", e
		}
	}
	var edits []settingsEdit
	if d.hooks.end == 0 {
		indent, unit, nl, compact := objectStyle(data, d.root, d.fields)
		member := `"hooks": {"PreToolUse": [` + currentEntry + `]}`
		if !compact {
			member = `"hooks": {` + nl + indent + unit + unit + `"PreToolUse": [` + currentEntry + `]` + nl + indent + unit + `}`
		}
		edits = append(edits, insertMembers(data, d.root, d.fields, member))
	} else if d.list.end == 0 {
		edits = append(edits, insertMembers(data, d.hooks, d.hookFields, `"PreToolUse": [`+currentEntry+`]`))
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

// FilePlan binds a read-only snapshot to the checkout and settings identity.
type FilePlan struct {
	Path                           string
	Action                         Action
	data, original                 []byte
	mode                           os.FileMode
	rootInfo, parentInfo, fileInfo os.FileInfo
	root                           string
}

func settingsSnapshot(root *os.Root) (parent, file os.FileInfo, data []byte, err error) {
	parent, err = root.Lstat(".claude")
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil, nil
	}
	if err != nil {
		return
	}
	if !parent.IsDir() || parent.Mode()&os.ModeSymlink != 0 {
		err = errors.New("settings parent .claude is not a regular directory; symbolic links refused")
		return
	}
	dir, e := root.OpenRoot(".claude")
	if e != nil {
		err = e
		return
	}
	defer dir.Close()
	actual, e := dir.Stat(".")
	if e != nil || !os.SameFile(parent, actual) {
		err = errors.New("settings directory changed")
		return
	}
	file, err = dir.Lstat("settings.json")
	if errors.Is(err, os.ErrNotExist) {
		return parent, nil, nil, nil
	}
	if err != nil {
		return
	}
	if !file.Mode().IsRegular() {
		err = errors.New("settings is not a regular file; symbolic links refused")
		return
	}
	f, e := dir.Open("settings.json")
	if e != nil {
		err = e
		return
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(file, opened) {
		err = errors.New("settings identity changed")
		return
	}
	data, err = io.ReadAll(f)
	return
}

// ReadSettings confines Doctor's inspection without creating any path.
func ReadSettings(repoRoot string) ([]byte, error) {
	root, e := os.OpenRoot(repoRoot)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	_, _, data, e := settingsSnapshot(root)
	return data, e
}

func PlanFile(repoRoot string, declared bool) (FilePlan, error) {
	p := FilePlan{Path: filepath.Join(repoRoot, ".claude", "settings.json"), root: repoRoot, mode: 0644}
	root, e := os.OpenRoot(repoRoot)
	if e != nil {
		return p, e
	}
	defer root.Close()
	p.rootInfo, e = root.Stat(".")
	if e != nil {
		return p, e
	}
	p.parentInfo, p.fileInfo, p.original, e = settingsSnapshot(root)
	if e != nil {
		return p, e
	}
	if p.fileInfo != nil {
		p.mode = p.fileInfo.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky)
	}
	p.data, p.Action, e = Edit(p.original, declared)
	return p, e
}
func sameSettingsInfo(a, b os.FileInfo) bool {
	return a == nil && b == nil || a != nil && b != nil && os.SameFile(a, b) && a.Mode() == b.Mode()
}
func (p FilePlan) revalidate(root *os.Root, parent os.FileInfo) error {
	opened, e := root.Stat(".")
	if e != nil || !os.SameFile(p.rootInfo, opened) {
		return errors.New("checkout identity changed; run a fresh roundfix skills install --target project")
	}
	current, e := os.Stat(p.root)
	if e != nil || !os.SameFile(p.rootInfo, current) {
		return errors.New("checkout identity changed; run a fresh roundfix skills install --target project")
	}
	dir, file, data, e := settingsSnapshot(root)
	if e != nil {
		return e
	}
	if !sameSettingsInfo(parent, dir) || !sameSettingsInfo(p.fileInfo, file) || !bytes.Equal(p.original, data) {
		return errors.New("settings changed during installation; run a fresh roundfix skills install --target project")
	}
	return nil
}

// LockSettingsRoot coordinates writers of shared Claude settings on the stable
// checkout directory with nonblocking acquisition. The caller must keep root
// open and call the release function exactly once on the acquiring goroutine;
// Windows pins that goroutine to its OS thread until release.
func LockSettingsRoot(root *os.Root) (func(), error) {
	return lockSettingsRoot(root)
}

// PrepareDirectory creates a missing settings parent after all installer
// preflight has succeeded, before generated authors need that same parent.
func (p *FilePlan) PrepareDirectory() error {
	if p.root == "" || p.parentInfo != nil || p.Action == "" || p.Action == "unchanged" {
		return nil
	}
	root, e := os.OpenRoot(p.root)
	if e != nil {
		return e
	}
	defer root.Close()
	unlock, e := LockSettingsRoot(root)
	if e != nil {
		return e
	}
	defer unlock()
	if e = p.revalidate(root, nil); e != nil {
		return e
	}
	if e = root.Mkdir(".claude", 0755); e != nil {
		return e
	}
	p.parentInfo, e = root.Lstat(".claude")
	if e != nil {
		return e
	}
	return p.revalidate(root, p.parentInfo)
}
func (p FilePlan) Apply() (returnErr error) {
	if p.root == "" {
		return nil
	}
	root, e := os.OpenRoot(p.root)
	if e != nil {
		return e
	}
	defer root.Close()
	unlock, e := LockSettingsRoot(root)
	if e != nil {
		return e
	}
	defer unlock()
	if e = p.revalidate(root, p.parentInfo); e != nil {
		return e
	}
	if p.Action == "" || p.Action == "unchanged" {
		return nil
	}
	parent := p.parentInfo
	if parent == nil {
		if e = root.Mkdir(".claude", 0755); e != nil {
			return e
		}
		parent, e = root.Lstat(".claude")
		if e != nil {
			return e
		}
	}
	dir, e := root.OpenRoot(".claude")
	if e != nil {
		return e
	}
	defer dir.Close()
	actual, e := dir.Stat(".")
	if e != nil || !os.SameFile(parent, actual) {
		return errors.New("settings directory changed")
	}
	name := ".settings-" + rand.Text()
	f, e := dir.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	defer func() {
		if err := dir.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			returnErr = errors.Join(returnErr, fmt.Errorf("clean settings temporary: %w", err))
		}
	}()
	if _, e = f.Write(p.data); e == nil {
		e = f.Chmod(p.mode)
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if e = p.revalidate(root, parent); e != nil {
		return e
	}
	// Atomic visibility, not filesystem compare-and-swap: an external editor
	// can still change the name between this final validation and Rename.
	return dir.Rename(name, "settings.json")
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

// objectStyle takes indentation from direct siblings, rather than a nested
// object or an unrelated root member. Existing whitespace is never rewritten.
func objectStyle(data []byte, object jsonSpan, fields map[string]jsonSpan) (indent, unit, nl string, compact bool) {
	nl = "\n"
	unit = "  "
	body := string(data[object.start:object.end])
	compact = !strings.Contains(body, "\n")
	if strings.Contains(body, "\r\n") {
		nl = "\r\n"
	}
	line := bytes.LastIndexByte(data[:object.start], '\n') + 1
	for i := line; i < object.start && (data[i] == ' ' || data[i] == '\t'); i++ {
		indent += string(data[i])
	}
	if len(fields) > 0 {
		// The first direct key starts after the opening brace and whitespace.
		// A value's continuation line need not share its key's indentation.
		key := object.start + 1
		for key < object.end && strings.ContainsRune(" \t\r\n", rune(data[key])) {
			key++
		}
		start := bytes.LastIndexByte(data[:key], '\n') + 1
		end := start
		for end < key && (data[end] == ' ' || data[end] == '\t') {
			end++
		}
		sibling := string(data[start:end])
		if strings.HasPrefix(sibling, indent) && len(sibling) > len(indent) {
			unit = strings.TrimPrefix(sibling, indent)
		}
	}
	return
}
func insertMembers(data []byte, object jsonSpan, fields map[string]jsonSpan, member string) settingsEdit {
	last := object.start + 1
	for _, span := range fields {
		if span.end > last {
			last = span.end
		}
	}
	indent, unit, nl, compact := objectStyle(data, object, fields)
	prefix := ""
	if len(fields) > 0 {
		prefix = ","
	}
	if !compact {
		prefix += nl + indent + unit
	}
	text := prefix + member
	if !compact && last == object.end-1 {
		text += nl + indent
	}
	return settingsEdit{jsonSpan{last, last}, []byte(text)}
}
