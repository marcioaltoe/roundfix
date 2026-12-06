package speccheck

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"roundfix/internal/preflight"
	"roundfix/internal/spec"
)

// CodeMigrationConsumersUnnamed identifies an unnamed migration list consumer.
const CodeMigrationConsumersUnnamed = "SC-MIGRATION-CONSUMERS-UNNAMED"

func migrationDirectory(directory string) bool {
	for _, component := range strings.Split(directory, "/") {
		switch strings.ToLower(component) {
		case "migrations", "migration", "migrate":
			return true
		}
	}
	return false
}

func migrationTestFile(name string) bool {
	name = path.Base(name)
	if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_test.py") || strings.HasSuffix(name, "_test.rs") || strings.HasPrefix(name, "test_") && strings.HasSuffix(name, ".py") {
		return true
	}
	switch path.Ext(name) {
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts":
		return strings.Contains(name, ".test.") || strings.Contains(name, ".spec.")
	}
	return false
}

func detectMigrationConsumers(result *Result, repoRoot string, graph *spec.Graph) error {
	tasks := make(map[string]spec.Task, len(graph.Tasks))
	triggered := false
	for _, task := range graph.Tasks {
		tasks[task.ID] = task
		if task.Status == spec.StatusCompleted || task.ID == graph.QATaskID || task.Type == spec.TaskTypeQA {
			continue
		}
		for _, ref := range task.Context {
			if ref.Kind == spec.ContextKindCreates && migrationDirectory(path.Dir(ref.Path)) {
				triggered = true
			}
		}
	}
	if !triggered {
		return nil
	}
	tracked, err := (preflight.ExecGitRunner{}).RunGit(context.Background(), repoRoot, "ls-files", "--stage", "-z")
	if err != nil {
		return fmt.Errorf("list migration consumers: %w", err)
	}
	files := make(map[string][]string)
	tests := make(map[string]string)
	var testPaths []string
	for _, entry := range strings.Split(tracked, "\x00") {
		metadata, name, ok := strings.Cut(entry, "\t")
		if !ok || !strings.HasPrefix(metadata, "100") {
			continue
		}
		files[path.Dir(name)] = append(files[path.Dir(name)], name)
		if !migrationTestFile(name) {
			continue
		}
		content, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(name)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read migration consumer %q: %w", name, err)
		}
		if _, seen := tests[name]; !seen {
			testPaths = append(testPaths, name)
		}
		tests[name] = string(content)
	}
	for _, task := range graph.Tasks {
		if task.Status == spec.StatusCompleted || task.ID == graph.QATaskID || task.Type == spec.TaskTypeQA {
			continue
		}
		taskPath := filepath.Join(filepath.Dir(graph.Spec.Dir), filepath.FromSlash(task.File))
		content, err := os.ReadFile(taskPath)
		if err != nil {
			return fmt.Errorf("read migration Task %q: %w", taskPath, err)
		}
		named := make(map[string]bool)
		addNames := func(task spec.Task, content []byte) {
			for _, ref := range task.Context {
				named[strings.TrimPrefix(ref.Path, "./")] = true
			}
			// Only literal consumer suites name a test; prose and commands do not.
			lines := markdownSectionLines(proofOutsideFences(content), "Consumers")
			for index := 0; index < len(lines); index++ {
				entry := strings.TrimSpace(lines[index])
				for index+1 < len(lines) && (strings.HasPrefix(lines[index+1], " ") || strings.HasPrefix(lines[index+1], "\t")) {
					index++
					entry += " " + strings.TrimSpace(lines[index])
				}
				declaration := consumerEntryPattern.FindStringSubmatch(entry)
				if len(declaration) != 3 {
					continue
				}
				for _, match := range consumerSuitePattern.FindAllStringSubmatch(declaration[2], -1) {
					named[strings.TrimPrefix(match[1], "./")] = true
				}
			}
		}
		addNames(task, content)
		for _, line := range markdownSectionLines(proofOutsideFences(content), "Consumers") {
			match := consumerCheckpointPattern.FindStringSubmatch(strings.TrimSpace(line))
			if len(match) != 2 {
				continue
			}
			checkpoint, ok := tasks[match[1]]
			if !ok || checkpoint.ID == graph.QATaskID || checkpoint.Type == spec.TaskTypeQA {
				continue
			}
			checkpointPath := filepath.Join(filepath.Dir(graph.Spec.Dir), filepath.FromSlash(checkpoint.File))
			checkpointContent, err := os.ReadFile(checkpointPath)
			if err != nil {
				return fmt.Errorf("read migration checkpoint %q: %w", checkpointPath, err)
			}
			addNames(checkpoint, checkpointContent)
		}
		reported := make(map[string]bool)
		for _, ref := range task.Context {
			directory := path.Dir(ref.Path)
			if ref.Kind != spec.ContextKindCreates || !migrationDirectory(directory) {
				continue
			}
			existing := files[directory]
			matchingExtension := false
			for _, file := range existing {
				if path.Ext(file) == path.Ext(ref.Path) {
					matchingExtension = true
				}
			}
			if !matchingExtension {
				continue
			}
			components := strings.Split(directory, "/")
			suffix := directory
			if len(components) > 1 {
				suffix = strings.Join(components[len(components)-2:], "/")
			}
			for _, test := range testPaths {
				if named[test] || reported[test] {
					continue
				}
				text := tests[test]
				knows := strings.Contains(text, suffix)
				count := 0
				for _, file := range existing {
					if strings.Contains(text, path.Base(file)) {
						count++
					}
				}
				if !knows && count < 2 {
					continue
				}
				reported[test] = true
				display := artifactDisplayPath(repoRoot, taskPath)
				result.Findings = append(result.Findings, Finding{
					Code: CodeMigrationConsumersUnnamed, Severity: SeverityError,
					Summary: fmt.Sprintf("%s creates %s but names nowhere %s, which knows the list of %s", display, ref.Path, test, directory),
					Where:   []Location{{Path: display, Line: sectionLineContaining(proofOutsideFences(content), "Context", "\x00")}},
					Fix:     fmt.Sprintf("Name %s under ## Context (interface: when the Task changes it, instruction: when it only reads it) or as a consumer suite under ## Consumers, following the write-tasks rule \"Consumers of a shared contract\".", test),
				})
			}
		}
	}
	return nil
}
