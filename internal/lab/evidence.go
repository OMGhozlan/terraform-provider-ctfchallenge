package lab

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Expr is evidence from a parsed HCL expression, not a learner-supplied claim.
type Expr struct {
	Refs    []string
	Kinds   map[string]bool
	Literal interface{}
}

func (e Expr) Ref(prefix string) bool {
	for _, r := range e.Refs {
		if r == prefix || strings.HasPrefix(r, prefix+".") {
			return true
		}
	}
	return false
}
func (e Expr) Kind(kind string) bool { return e.Kinds[kind] }
func (e Expr) Is(v interface{}) bool {
	return fmt.Sprint(e.Literal) == fmt.Sprint(v) && e.Literal != nil
}

type Block struct {
	Type     string
	Labels   []string
	Attrs    map[string]Expr
	Children []Block
}

func (b Block) Attr(name string) Expr { return b.Attrs[name] }
func (b Block) Has(name string) bool  { _, ok := b.Attrs[name]; return ok }
func (b Block) Child(typ string, labels ...string) Block {
	return FindBlock(b.Children, typ, labels...)
}
func (b Block) Exists() bool { return b.Type != "" }
func FindBlock(blocks []Block, typ string, labels ...string) Block {
	for _, b := range blocks {
		if b.Type != typ || len(b.Labels) != len(labels) {
			continue
		}
		same := true
		for i, l := range labels {
			if b.Labels[i] != l {
				same = false
			}
		}
		if same {
			return b
		}
	}
	return Block{}
}

type Source struct{ Root, Child, Tests []Block }

func (s Source) Block(typ string, labels ...string) Block { return FindBlock(s.Root, typ, labels...) }
func (s Source) Resource(typ, name string) Block          { return s.Block("resource", typ, name) }
func (s Source) Data(typ, name string) Block              { return s.Block("data", typ, name) }
func (s Source) Local(name string) Expr {
	for _, b := range s.Root {
		if b.Type == "locals" && b.Has(name) {
			return b.Attr(name)
		}
	}
	return Expr{}
}

type Resource struct {
	Address      string                 `json:"address"`
	Type         string                 `json:"type"`
	Mode         string                 `json:"mode"`
	ProviderName string                 `json:"provider_name"`
	Values       map[string]interface{} `json:"values"`
}

func (r Resource) Get(key string) interface{} { return r.Values[key] }
func (r Resource) String(key string) string   { v, _ := r.Get(key).(string); return v }
func (r Resource) Number(key string) float64  { v, _ := r.Get(key).(float64); return v }
func (r Resource) Exists() bool               { return r.Address != "" }

type Output struct {
	Value     interface{} `json:"value"`
	Sensitive bool        `json:"sensitive"`
}
type Module struct {
	Resources []Resource `json:"resources"`
	Children  []Module   `json:"child_modules"`
}
type Values struct {
	Root    Module            `json:"root_module"`
	Outputs map[string]Output `json:"outputs"`
}
type Change struct {
	Address         string `json:"address"`
	PreviousAddress string `json:"previous_address"`
	Change          struct {
		Actions   []string               `json:"actions"`
		Before    map[string]interface{} `json:"before"`
		After     map[string]interface{} `json:"after"`
		Importing *struct {
			ID string `json:"id"`
		} `json:"importing"`
	} `json:"change"`
}

func (c Change) Actions(s ...string) bool {
	return strings.Join(c.Change.Actions, ",") == strings.Join(s, ",")
}

type Document struct {
	FormatVersion string   `json:"format_version"`
	Values        Values   `json:"values"`
	Planned       Values   `json:"planned_values"`
	Changes       []Change `json:"resource_changes"`
}

func ParseDocument(data []byte) (Document, error) {
	var d Document
	if err := json.Unmarshal(data, &d); err != nil {
		return d, err
	}
	if !strings.HasPrefix(d.FormatVersion, "1.") {
		return d, fmt.Errorf("unsupported Terraform JSON format %q", d.FormatVersion)
	}
	return d, nil
}
func (v Values) All() []Resource {
	var out []Resource
	var visit func(Module)
	visit = func(m Module) {
		out = append(out, m.Resources...)
		for _, c := range m.Children {
			visit(c)
		}
	}
	visit(v.Root)
	return out
}
func (v Values) Resource(addr string) Resource {
	for _, r := range v.All() {
		if r.Address == addr {
			return r
		}
	}
	return Resource{}
}
func (v Values) Instances(base string) []Resource {
	var out []Resource
	for _, r := range v.All() {
		if r.Address == base || strings.HasPrefix(r.Address, base+"[") {
			out = append(out, r)
		}
	}
	return out
}
func (v Values) Output(name string) Output { return v.Outputs[name] }
func (d Document) ChangeAt(addr string) Change {
	for _, c := range d.Changes {
		if c.Address == addr {
			return c
		}
	}
	return Change{}
}

type Probe struct {
	Name        string
	Args        []string
	ExpectError bool
}
type ProbeResult struct {
	Document   Document
	Failed     bool
	Diagnostic string
}

func (p ProbeResult) HasDiagnostic(s string) bool {
	return strings.Contains(strings.ToLower(p.Diagnostic), strings.ToLower(s))
}

type Evidence struct {
	Source      Source
	State       Values
	Plan        Document
	Probes      map[string]ProbeResult
	TestsPassed bool
}

func Probes(id string) []Probe {
	switch id {
	case "02":
		return []Probe{{"environment", []string{"-var=environment=qa"}, false}}
	case "05":
		return []Probe{{"scale", []string{"-var=worker_count=2"}, false}}
	case "06":
		return []Probe{{"keyed", []string{`-var=workloads={metrics={replicas=3},jobs={replicas=1}}`}, false}}
	case "07":
		return []Probe{{"debug", []string{"-var=enable_debug=true"}, false}}
	case "11":
		return []Probe{{"invalid_worker", []string{"-var=worker_count=0"}, true}, {"invalid_capacity", []string{"-var=api_replicas=1"}, true}, {"warning", []string{"-var=enable_debug=true"}, false}}
	case "14":
		return []Probe{{"canary", []string{"-var=release_channel=canary"}, false}, {"owner", []string{"-var=api_owner=security"}, false}, {"rollout", []string{"-var=rollout_marker=v2"}, false}, {"destroy", []string{"-destroy"}, true}}
	}
	return nil
}
