package gittest

import (
	"os"
	"sync"
	"testing"
)

var repositoryTemplates sync.Map

type repositoryTemplate struct {
	once sync.Once
	dir  string
}

// SeededRepository returns an independent copy under t.TempDir of the whole
// repository build creates. Each key is built once per test process.
func SeededRepository(t testing.TB, key string, build func(dir string)) string {
	t.Helper()
	value, _ := repositoryTemplates.LoadOrStore(key, &repositoryTemplate{})
	template := value.(*repositoryTemplate)
	template.once.Do(func() {
		dir, err := os.MkdirTemp("", "gittest-template-")
		if err != nil {
			t.Fatalf("gittest: create template: %v", err)
		}
		// The template belongs to the process, not the first caller's cleanup.
		build(dir)
		template.dir = dir
	})
	if template.dir == "" {
		t.Fatal("gittest: template build did not finish")
	}
	destination := t.TempDir()
	if err := os.CopyFS(destination, os.DirFS(template.dir)); err != nil {
		t.Fatalf("gittest: copy template: %v", err)
	}
	return destination
}
