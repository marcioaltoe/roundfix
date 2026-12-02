package spec

import (
	"reflect"
	"strings"
	"testing"
)

func TestVerificationCommandsComeOnlyFromFirstColumnBullets(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		bullets string
		want    []string
	}{
		{
			name:    "expectation sub-bullet",
			bullets: "- `<command>` — expected: ...\n  - Esperado: o padrão traz `chave` e não repete `key`. ...\n",
			want:    []string{"<command>"},
		},
		{
			name:    "bullet without code span",
			bullets: "- No command here.\n",
		},
		{
			name:    "commands in order",
			bullets: "- `test -f first.txt`\n- `test -f second.txt`\n",
			want:    []string{"test -f first.txt", "test -f second.txt"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := parseVerificationCommands([]byte("## Verification\n\n" + tt.bullets))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseVerificationCommands = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestALongVerificationOperandIsNotAPath(t *testing.T) {
	t.Parallel()
	paths, err := TaskVerificationFiles(t.TempDir(), Task{
		Verification: []string{`grep -q "` + strings.Repeat("a", 256) + `" missing.txt`},
	})
	if err != nil {
		t.Fatalf("TaskVerificationFiles: %v", err)
	}
	if len(paths) != 0 {
		t.Fatalf("TaskVerificationFiles = %q, want no paths", paths)
	}
}
