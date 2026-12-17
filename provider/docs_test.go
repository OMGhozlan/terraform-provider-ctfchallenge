package provider

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Fail when a registered argument or computed field is missing from its reference.
func TestRegistryDocsMatchSchema(t *testing.T) {
	check := func(path string, fields map[string]*schema.Schema) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		var visit func(map[string]*schema.Schema)
		visit = func(fields map[string]*schema.Schema) {
			for name, field := range fields {
				if !strings.Contains(text, "`"+name+"`") {
					t.Errorf("%s: missing documented field %q", path, name)
				}
				if nested, ok := field.Elem.(*schema.Resource); ok {
					visit(nested.Schema)
				}
			}
		}
		visit(fields)
	}
	p := Provider()
	check(filepath.Join("..", "docs", "index.md"), p.Schema)
	for folder, resources := range map[string]map[string]*schema.Resource{"resources": p.ResourcesMap, "data-sources": p.DataSourcesMap} {
		for name, resource := range resources {
			path := filepath.Join("..", "docs", folder, strings.TrimPrefix(name, "ctfchallenge_")+".md")
			check(path, resource.Schema)
		}
	}
}
