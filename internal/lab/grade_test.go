package lab

import (
	"encoding/json"
	"fmt"
	"testing"
)

func expr(refs ...string) Expr   { return Expr{Refs: refs} }
func literal(v interface{}) Expr { return Expr{Literal: v} }
func block(typ string, labels []string, attrs map[string]Expr, children ...Block) Block {
	return Block{Type: typ, Labels: labels, Attrs: attrs, Children: children}
}
func res(address string, values map[string]interface{}) Resource {
	return Resource{Address: address, Values: values}
}
func state(rs ...Resource) Values {
	return Values{Root: Module{Resources: rs}, Outputs: map[string]Output{}}
}
func change(addr, prev string, actions ...string) Change {
	c := Change{Address: addr, PreviousAddress: prev}
	c.Change.Actions = actions
	return c
}
func requirePass(t *testing.T, id string, e Evidence) {
	t.Helper()
	if r := Grade(id, e); !r.Passed() {
		for _, c := range r.Checks {
			if !c.Passed {
				t.Errorf("%s: %s", id, c.Message)
			}
		}
	}
}
func requireFail(t *testing.T, id string, e Evidence) {
	t.Helper()
	if Grade(id, e).Passed() {
		t.Errorf("%s passed invalid evidence", id)
	}
}
func TestCatalogAndFailClosed(t *testing.T) {
	missions := Catalog()
	if len(missions) != 18 {
		t.Fatalf("got %d missions", len(missions))
	}
	seen := map[string]bool{}
	flags := map[string]bool{}
	for i, m := range missions {
		t.Run(m.ID, func(t *testing.T) {
			if m.ID != fmt.Sprintf("%02d", i+1) || seen[m.ID] || m.Points <= 0 || len(m.Hints) != 2 || len(m.Tasks) == 0 || len(m.Topics) == 0 || flags[m.Flag()] || flagNames[m.ID] == "" {
				t.Fatalf("invalid mission metadata: %#v", m)
			}
			seen[m.ID] = true
			flags[m.Flag()] = true
			if i > 0 && (len(m.Prerequisites) != 1 || m.Prerequisites[0] != missions[i-1].ID) {
				t.Fatal("broken prerequisite")
			}
			requireFail(t, m.ID, Evidence{})
		})
	}
}
func TestBasicsMustUseProviderGeneratedOutput(t *testing.T) {
	e := Evidence{Source: Source{Root: []Block{block("resource", []string{"ctfchallenge_network", "core"}, map[string]Expr{"name": literal("atlas"), "cidr": literal("10.20.0.0/24")}), block("output", []string{"network_id"}, map[string]Expr{"value": expr(network + ".id")})}}, State: state(res(network, map[string]interface{}{"id": "net-random", "name": "atlas", "cidr": "10.20.0.0/24"}))}
	e.State.Outputs["network_id"] = Output{Value: "net-random"}
	requirePass(t, "01", e)
	e.Source.Root[1].Attrs["value"] = literal("net-random")
	requireFail(t, "01", e)
	e.Source.Root[1].Attrs["value"] = expr(network + ".id")
	e.State.Outputs["network_id"] = Output{Value: "invented"}
	requireFail(t, "01", e)
}
func TestCountRequiresInstancesSyntaxAndProbe(t *testing.T) {
	n := res(network, map[string]interface{}{"id": "net-random"})
	im := res(image, map[string]interface{}{"id": "img-core-linux-stable"})
	rs := []Resource{n, im}
	ends := []interface{}{}
	for i := 0; i < 3; i++ {
		endpoint := fmt.Sprintf("https://worker-%d.invalid", i)
		ends = append(ends, endpoint)
		rs = append(rs, res(fmt.Sprintf("%s[%d]", worker, i), map[string]interface{}{"name": fmt.Sprintf("atlas-dev-worker-%d", i+1), "network_id": "net-random", "image_id": "img-core-linux-stable", "replicas": float64(1), "endpoint": endpoint}))
	}
	e := Evidence{Source: Source{Root: []Block{block("resource", []string{"ctfchallenge_service", "worker"}, map[string]Expr{"count": expr("var.worker_count"), "name": expr("count.index")}), block("output", []string{"worker_endpoints"}, map[string]Expr{"value": {Refs: []string{worker}, Kinds: map[string]bool{"splat": true}}})}}, State: state(rs...), Probes: map[string]ProbeResult{"scale": {Document: Document{Planned: state(rs[:4]...)}}}}
	e.State.Outputs["worker_endpoints"] = Output{Value: ends}
	requirePass(t, "05", e)
	e.Probes["scale"] = ProbeResult{Document: Document{Planned: state(rs...)}}
	requireFail(t, "05", e)
	e.Probes["scale"] = ProbeResult{Document: Document{Planned: state(rs[:4]...)}}
	delete(e.Source.Root[0].Attrs, "count")
	requireFail(t, "05", e)
}
func TestMoveMustHavePreviousAddressAndIdentity(t *testing.T) {
	from := "ctfchallenge_service.audit"
	to := "ctfchallenge_service.telemetry"
	e := Evidence{Source: Source{Root: []Block{block("moved", nil, map[string]Expr{"from": expr(from), "to": expr(to)}), block("resource", []string{"ctfchallenge_service", "telemetry"}, nil)}}, State: state(res(from, map[string]interface{}{"id": "svc-old"})), Plan: Document{Changes: []Change{change(to, from, "no-op")}, Planned: state(res(to, map[string]interface{}{"id": "svc-old"}))}}
	requirePass(t, "16", e)
	e.Plan.Changes[0] = change(to, from, "delete", "create")
	requireFail(t, "16", e)
	e.Plan.Changes[0] = change(to, "", "no-op")
	requireFail(t, "16", e)
}
func TestImportAndForgetEvidence(t *testing.T) {
	addr := "ctfchallenge_network.legacy"
	networkR := res(addr, map[string]interface{}{"id": "net-legacy-catalog", "cidr": "10.90.0.0/24"})
	raw := `{"format_version":"1.2","resource_changes":[{"address":"ctfchallenge_network.legacy","change":{"actions":["no-op"],"importing":{"id":"net-legacy-catalog"}}}],"planned_values":{"root_module":{"resources":[{"address":"ctfchallenge_network.legacy","values":{"id":"net-legacy-catalog","cidr":"10.90.0.0/24"}}]}}}`
	p, err := ParseDocument([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	e := Evidence{Source: Source{Root: []Block{block("import", nil, map[string]Expr{"to": expr(addr), "id": literal("net-legacy-catalog")}), block("resource", []string{"ctfchallenge_network", "legacy"}, nil)}}, Plan: p}
	requirePass(t, "17", e)
	e.Plan.Changes[0].Change.Importing = nil
	requireFail(t, "17", e)
	e = Evidence{Source: Source{Root: []Block{block("removed", nil, map[string]Expr{"from": expr(addr)}, block("lifecycle", nil, map[string]Expr{"destroy": literal(false)}))}}, State: state(networkR), Plan: Document{Changes: []Change{change(addr, "", "forget")}}}
	requirePass(t, "18", e)
	e.Plan.Changes[0] = change(addr, "", "delete")
	requireFail(t, "18", e)
}
func TestNestedStateAndFormat(t *testing.T) {
	data := []byte(`{"format_version":"1.0","values":{"root_module":{"child_modules":[{"resources":[{"address":"module.edge_worker.ctfchallenge_service.this","values":{"replicas":2}}]}]},"outputs":{"training_token":{"sensitive":true,"value":"synthetic"}}}}`)
	d, err := ParseDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if d.Values.Resource("module.edge_worker.ctfchallenge_service.this").Number("replicas") != 2 || !d.Values.Output("training_token").Sensitive {
		t.Fatal("nested values lost")
	}
	if _, err = ParseDocument([]byte(`{"format_version":"2.0"}`)); err == nil {
		t.Fatal("accepted unsupported format")
	}
	if _, err = ParseDocument([]byte(`{`)); err == nil {
		t.Fatal("accepted invalid JSON")
	}
	if _, err = json.Marshal(d); err != nil {
		t.Fatal(err)
	}
}

// Terraform 1.7 through 1.15.5 can retain a forgotten resource as a null-valued
// planned_values stub (hashicorp/terraform#38641). These are synthetic excerpts
// of the affected and corrected JSON shapes, not captured execution logs.
func TestMission18ForgetPlanCompatibility(t *testing.T) {
	const addr = "ctfchallenge_network.legacy"
	const priorID = "net-legacy-catalog"
	const stub = `[{"address":"ctfchallenge_network.legacy","mode":"managed","type":"ctfchallenge_network","values":{"id":null,"name":null,"cidr":null}}]`
	const empty = `[]`
	cases := []struct {
		name, planned, changes, stateID string
		destroy, keepResource, wantPass bool
	}{
		{"affected planned_values stub", stub, `["forget"]`, priorID, false, false, true},
		{"corrected planned_values absent", empty, `["forget"]`, priorID, false, false, true},
		{"stub with delete", stub, `["delete"]`, priorID, false, false, false},
		{"absent with delete", empty, `["delete"]`, priorID, false, false, false},
		{"replacement", empty, `["delete","create"]`, priorID, false, false, false},
		{"create then forget", empty, `["create","forget"]`, priorID, false, false, false},
		{"no-op", empty, `["no-op"]`, priorID, false, false, false},
		{"missing change", empty, "", priorID, false, false, false},
		{"already removed from state", empty, `["forget"]`, "", false, false, false},
		{"wrong prior resource identity", stub, `["forget"]`, "net-other", false, false, false},
		{"destroy true", empty, `["forget"]`, priorID, true, false, false},
		{"resource still declared", empty, `["forget"]`, priorID, false, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changes := `[]`
			if tc.changes != "" {
				changes = fmt.Sprintf(`[{"address":%q,"change":{"actions":%s,"before":{"id":%q,"name":"legacy-catalog","cidr":"10.90.0.0/24"},"after":null}}]`, addr, tc.changes, priorID)
			}
			raw := fmt.Sprintf(`{"format_version":"1.2","resource_changes":%s,"planned_values":{"root_module":{"resources":%s}}}`, changes, tc.planned)
			p, err := ParseDocument([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			e := Evidence{Source: Source{Root: []Block{block("removed", nil, map[string]Expr{"from": expr(addr)}, block("lifecycle", nil, map[string]Expr{"destroy": literal(tc.destroy)}))}}, Plan: p}
			if tc.stateID != "" {
				e.State = state(res(addr, map[string]interface{}{"id": tc.stateID}))
			}
			if tc.keepResource {
				e.Source.Root = append(e.Source.Root, block("resource", []string{"ctfchallenge_network", "legacy"}, nil))
			}
			if tc.wantPass {
				requirePass(t, "18", e)
			} else {
				requireFail(t, "18", e)
			}
		})
	}
}
