// Package labsource extracts structural evidence using HashiCorp's native HCL parser.
package labsource

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/omghozlan/terraform-provider-ctfchallenge/internal/lab"
	ctyjson "github.com/zclconf/go-cty/cty/json"
)

// Load reads exactly the root, canonical local child module and native test file.
// Override and JSON configs are deliberately outside the native-HCL curriculum.
func Load(dir string) (lab.Source, error) {
	var s lab.Source
	var err error
	if s.Root, err = loadDir(dir); err != nil {
		return s, err
	}
	child := filepath.Join(dir, "modules", "service")
	if _, err = os.Stat(child); err == nil {
		if s.Child, err = loadDir(child); err != nil {
			return s, err
		}
	} else if !os.IsNotExist(err) {
		return s, err
	}
	test := filepath.Join(dir, "tests", "platform.tftest.hcl")
	if _, err = os.Stat(test); err == nil {
		if s.Tests, err = loadFile(test); err != nil {
			return s, err
		}
	} else if !os.IsNotExist(err) {
		return s, err
	}
	return s, nil
}
func loadDir(dir string) ([]lab.Block, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []lab.Block
	for _, f := range entries {
		if f.IsDir() || strings.HasPrefix(f.Name(), ".") {
			continue
		}
		name := f.Name()
		if strings.HasSuffix(name, ".tf.json") || name == "override.tf" || strings.HasSuffix(name, "_override.tf") {
			return nil, fmt.Errorf("unsupported JSON or override configuration: %s; use ordinary .tf files for this lab", name)
		}
		if !strings.HasSuffix(name, ".tf") {
			continue
		}
		blocks, err := loadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		out = append(out, blocks...)
	}
	return out, nil
}
func loadFile(path string) ([]lab.Block, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	file, diags := hclsyntax.ParseConfig(data, path, hcl.Pos{Line: 1, Column: 1})
	if diags.HasErrors() {
		return nil, fmt.Errorf("%s", diags.Error())
	}
	return blocks(file.Body.(*hclsyntax.Body)), nil
}
func blocks(body *hclsyntax.Body) []lab.Block {
	var out []lab.Block
	for _, b := range body.Blocks {
		block := lab.Block{Type: b.Type, Labels: b.Labels, Attrs: map[string]lab.Expr{}, Children: blocks(b.Body)}
		for k, a := range b.Body.Attributes {
			block.Attrs[k] = expression(a.Expr)
		}
		out = append(out, block)
	}
	return out
}
func expression(e hclsyntax.Expression) lab.Expr {
	result := lab.Expr{Kinds: map[string]bool{}}
	for _, t := range e.Variables() {
		parts := []string{}
		for _, step := range t {
			switch step := step.(type) {
			case hcl.TraverseRoot:
				parts = append(parts, step.Name)
			case hcl.TraverseAttr:
				parts = append(parts, step.Name)
			case hcl.TraverseIndex: // preserve the reference prefix; instance key is checked in Terraform JSON
			}
		}
		result.Refs = append(result.Refs, strings.Join(parts, "."))
	}
	// Visit real AST nodes, never match source text or comments.
	hclsyntax.VisitAll(e, func(n hclsyntax.Node) hcl.Diagnostics {
		switch x := n.(type) {
		case *hclsyntax.ForExpr:
			result.Kinds["for"] = true
			if x.CondExpr != nil {
				result.Kinds["for_filter"] = true
			}
		case *hclsyntax.ConditionalExpr:
			result.Kinds["conditional"] = true
		case *hclsyntax.SplatExpr:
			result.Kinds["splat"] = true
		case *hclsyntax.FunctionCallExpr:
			result.Kinds["call:"+x.Name] = true
		case *hclsyntax.TemplateExpr, *hclsyntax.TemplateWrapExpr:
			result.Kinds["template"] = true
		}
		return nil
	})
	// Only evaluate context-free constant expressions. Terraform performs all real evaluation.
	if v, d := e.Value(nil); !d.HasErrors() && v.IsKnown() {
		if b, err := ctyjson.Marshal(v, v.Type()); err == nil {
			_ = json.Unmarshal(b, &result.Literal)
		}
	}
	return result
}
