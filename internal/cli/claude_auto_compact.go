package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"

	roundconfig "roundfix/internal/config"
)

func compactModelName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if strings.HasSuffix(name, "]") {
		if i := strings.LastIndex(name, "["); i >= 0 {
			name = strings.TrimSpace(name[:i])
		}
	}
	return name
}

func usedClaudeModels(config roundconfig.Config) []string {
	names := map[string]bool{}
	add := func(name string) {
		name = compactModelName(name)
		if name != "" && name != "default" {
			names[name] = true
		}
	}
	if h := config.Skills.Authoring.Claude; h != nil {
		entries := []*roundconfig.AuthoringEntry{h.Reader, h.Idea, h.PRD, h.TechSpec, h.Tasks}
		if h.Research != nil {
			entries = append(entries, &h.Research.AuthoringEntry)
		}
		for _, e := range entries {
			if e != nil {
				add(e.Model)
				if e.Fallback != nil {
					add(e.Fallback.Model)
				}
			}
		}
	}
	for _, category := range roundconfig.ConfiguredWorkCategories(config) {
		p, err := roundconfig.ResolveProfile(config, category, nil)
		if err != nil {
			continue
		}
		for _, s := range append([]roundconfig.AgentSelection{p.Profile.Preferred}, p.Profile.Fallbacks...) {
			if strings.EqualFold(s.Runtime, "claude") {
				add(s.Model)
			}
		}
	}
	result := make([]string, 0, len(names))
	for n := range names {
		result = append(result, n)
	}
	sort.Strings(result)
	return result
}

func claudeAutoCompactFindings(models []string, settings []byte) ([]string, error) {
	var document struct {
		Window json.RawMessage                       `json:"autoCompactWindow"`
		Models map[string]map[string]json.RawMessage `json:"modelSettings"`
	}
	if settings != nil {
		if err := json.Unmarshal(settings, &document); err != nil {
			return nil, err
		}
	}
	items := map[string]string{}
	check := func(label string, value json.RawMessage) {
		if len(value) == 0 {
			items[label] = label + " not set"
			return
		}
		raw := strings.TrimSpace(string(value))
		integer, ok := new(big.Int).SetString(raw, 10)
		if !ok || integer.Sign() <= 0 {
			items[label] = label + " " + raw + " is not a token count"
			return
		}
		if integer.Cmp(big.NewInt(roundconfig.RecommendedAutoCompactWindow)) > 0 {
			items[label] = fmt.Sprintf("%s %s, recommended %d or less", label, raw, roundconfig.RecommendedAutoCompactWindow)
		}
	}
	for _, model := range models {
		name := compactModelName(model)
		found := false
		for key, entry := range document.Models {
			normalized := compactModelName(key)
			if normalized != name && (strings.HasPrefix(name, "claude-") || !strings.HasPrefix(normalized, "claude-"+name+"-")) {
				continue
			}
			if value, exists := entry["autoCompactWindow"]; exists {
				found = true
				check(key, value)
			}
		}
		if !found {
			check(name, document.Window)
		}
	}
	labels := make([]string, 0, len(items))
	for label := range items {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	result := make([]string, 0, len(labels))
	for _, label := range labels {
		result = append(result, items[label])
	}
	return result, nil
}

func doctorClaudeAutoCompactResult(loaded roundconfig.Loaded, claudeHome string) (CheckResult, bool) {
	models := usedClaudeModels(loaded.Config)
	result := CheckResult{Name: HealthCheckClaudeAutoCompact, Status: CheckStatusSkipped, Detail: "the home directory is unknown"}
	if len(models) == 0 {
		return result, false
	}
	if loaded.HomeDir == "" {
		return result, true
	}
	folder := claudeHome
	if folder == "" {
		folder = filepath.Join(loaded.HomeDir, ".claude")
	}
	path := filepath.Join(folder, "settings.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = nil
		err = nil
	}
	var findings []string
	if err == nil {
		findings, err = claudeAutoCompactFindings(models, data)
	}
	result.Status = CheckStatusWarn
	if err != nil {
		result.Detail = fmt.Sprintf("%s cannot be read: %v", path, err)
		result.NextAction = "repair the file, then run roundfix doctor again"
		return result, true
	}
	if len(findings) > 0 {
		result.Detail = strings.Join(findings, "; ")
		result.NextAction = "run /autocompact 300k in Claude on each model named"
		return result, true
	}
	noun := "models"
	if len(models) == 1 {
		noun = "model"
	}
	result.Status = CheckStatusOK
	result.Detail = fmt.Sprintf("%d %s at or under %d", len(models), noun, roundconfig.RecommendedAutoCompactWindow)
	return result, true
}
