package labsource

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNativeSyntaxNotComment(t *testing.T) {
	dir := t.TempDir()
	text := `# count = var.worker_count
resource "ctfchallenge_service" "worker" {
  name = "count.index"
}
locals {
  filtered = [for p in var.ports : p if p != 22]
}
output "endpoints" {
  value = ctfchallenge_service.worker[*].endpoint
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	b := s.Resource("ctfchallenge_service", "worker")
	if b.Has("count") || b.Attr("name").Ref("count.index") {
		t.Fatal("comment or string treated as syntax")
	}
	if !s.Local("filtered").Kind("for_filter") || !s.Local("filtered").Ref("var.ports") {
		t.Fatal("filtered expression not recognized")
	}
	if !s.Block("output", "endpoints").Attr("value").Kind("splat") {
		t.Fatal("splat not recognized")
	}
}
func TestAllInstructorCheckpointsParse(t *testing.T) {
	dirs, err := os.ReadDir(filepath.Join("..", "..", "lab", "instructor", "checkpoints"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 18 {
		t.Fatalf("expected 18 checkpoint directories, got %d", len(dirs))
	}
	for _, d := range dirs {
		t.Run(d.Name(), func(t *testing.T) {
			if _, err := Load(filepath.Join("..", "..", "lab", "instructor", "checkpoints", d.Name())); err != nil {
				t.Fatal(err)
			}
		})
	}
}
