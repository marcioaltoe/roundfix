package baseline

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

func TestRequiredSkillsListPairsEachModuleWithItsOwnSortedSkills(t *testing.T) {
	t.Parallel()
	c, err := LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.RequiredSkillsList()
	if err != nil {
		t.Fatal(err)
	}
	if list.Schema != RequiredSkillsListSchema {
		t.Fatalf("schema = %q", list.Schema)
	}
	ids := c.ModuleIDs()
	if len(list.Modules) != len(ids) {
		t.Fatalf("modules = %d, want %d", len(list.Modules), len(ids))
	}
	for i, id := range ids {
		entry, ok := c.Module(id)
		if !ok {
			t.Fatalf("missing module %s", id)
		}
		var raw struct {
			RequiredSkills []string `json:"requiredSkills"`
		}
		if err := json.Unmarshal(entry.Data, &raw); err != nil {
			t.Fatal(err)
		}
		slices.Sort(raw.RequiredSkills)
		got := list.Modules[i]
		if got.Module != id || !slices.Equal(got.Skills, raw.RequiredSkills) {
			t.Errorf("entry %d = %+v, want %s skills %v", i, got, id, raw.RequiredSkills)
		}
		if got.Skills == nil {
			t.Errorf("%s skills are nil", id)
		}
	}
}

func TestRequiredSkillsListEncodesAModuleWithoutSkillsAsAnEmptyList(t *testing.T) {
	t.Parallel()
	c, err := LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var encoded [2][]byte
	for i := range encoded {
		list, err := c.RequiredSkillsList()
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, module := range list.Modules {
			if module.Module != "external-triage" {
				continue
			}
			found = true
			data, err := json.Marshal(module)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != `{"module":"external-triage","skills":[]}` {
				t.Fatalf("empty module JSON = %s", data)
			}
		}
		if !found {
			t.Fatal("external-triage missing")
		}
		encoded[i], err = json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(encoded[0], encoded[1]) {
		t.Fatal("successive lists encode differently")
	}
}
