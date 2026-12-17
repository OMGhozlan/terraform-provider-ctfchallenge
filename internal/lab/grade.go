package lab

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type Check struct {
	Passed  bool
	Message string
}
type Result struct{ Checks []Check }

func (r *Result) check(ok bool, message string) { r.Checks = append(r.Checks, Check{ok, message}) }
func (r Result) Passed() bool {
	if len(r.Checks) == 0 {
		return false
	}
	for _, c := range r.Checks {
		if !c.Passed {
			return false
		}
	}
	return true
}
func equal(a, b interface{}) bool               { return reflect.DeepEqual(a, b) }
func list(v interface{}) []interface{}          { l, _ := v.([]interface{}); return l }
func dict(v interface{}) map[string]interface{} { m, _ := v.(map[string]interface{}); return m }
func str(v interface{}) string                  { s, _ := v.(string); return s }
func num(v interface{}) float64                 { n, _ := v.(float64); return n }
func allRefs(e Expr, refs ...string) bool {
	for _, r := range refs {
		if !e.Ref(r) {
			return false
		}
	}
	return true
}
func conditions(b Block, typ, ref string) bool {
	for _, c := range b.Children {
		if c.Type == typ && c.Attr("condition").Ref(ref) && strings.TrimSpace(str(c.Attr("error_message").Literal)) != "" {
			return true
		}
	}
	return false
}

const network = "ctfchallenge_network.core"
const api = "ctfchallenge_service.api"
const image = "data.ctfchallenge_image.base"
const worker = "ctfchallenge_service.worker"
const workload = "ctfchallenge_service.workload"
const debug = "ctfchallenge_service.debug"

func attached(r Resource, networkR, imageR Resource) bool {
	return r.Exists() && networkR.Exists() && imageR.Exists() && r.String("network_id") != "" && r.String("network_id") == networkR.String("id") && r.String("image_id") == imageR.String("id")
}
func hasOutput(s Source, v Values, name, ref string, expected interface{}) bool {
	b := s.Block("output", name)
	o, ok := v.Outputs[name]
	return b.Attr("value").Ref(ref) && ok && equal(o.Value, expected)
}
func Grade(id string, e Evidence) Result {
	r := Result{}
	s := e.Source
	v := e.State
	n := v.Resource(network)
	a := v.Resource(api)
	im := v.Resource(image)
	nb := s.Resource("ctfchallenge_network", "core")
	ab := s.Resource("ctfchallenge_service", "api")
	c := r.check
	switch id {
	case "01":
		c(nb.Exists() && n.Exists() && n.String("name") == "atlas" && n.String("cidr") == "10.20.0.0/24" && n.String("id") != "", "The core network is applied with the required name and CIDR.")
		c(nb.Attr("name").Is("atlas") && nb.Attr("cidr").Is("10.20.0.0/24"), "Declare the initial network with literal arguments.")
		c(hasOutput(s, v, "network_id", network+".id", n.Get("id")), "network_id references the actual provider-generated ID.")
	case "02":
		for _, name := range []string{"project", "environment"} {
			b := s.Block("variable", name)
			c(b.Attr("type").Ref("string") && b.Has("default"), "Declare a typed input with a default: "+name)
		}
		c(allRefs(s.Local("prefix"), "var.project", "var.environment") && s.Local("prefix").Kind("template"), "prefix interpolates both inputs.")
		c(allRefs(s.Local("common_tags"), "var.environment", "var.project") && nb.Attr("name").Ref("local.prefix") && nb.Attr("tags").Ref("local.common_tags"), "Use local naming and tags in the network.")
		c(n.String("name") == "atlas-dev" && dict(n.Get("tags"))["environment"] == "dev" && dict(n.Get("tags"))["project"] == "atlas", "Applied baseline has dev naming and tags.")
		p := e.Probes["environment"].Document.Planned.Resource(network)
		c(p.String("name") == "atlas-qa" && dict(p.Get("tags"))["environment"] == "qa", "Overriding environment actually changes the planned network.")
	case "03":
		c(im.Exists() && im.String("id") == "img-core-linux-stable" && s.Data("ctfchallenge_image", "base").Exists(), "Read the Linux stable image from the catalog.")
		c(attached(a, n, im) && a.String("name") == "atlas-dev-api" && a.Number("replicas") == 2 && a.String("status") == "ready", "Apply the API with the actual network and image IDs.")
		c(ab.Attr("network_id").Ref(network+".id") && ab.Attr("image_id").Ref(image+".id") && !ab.Has("depends_on"), "Use implicit dependencies instead of explicit redundant ordering.")
		c(hasOutput(s, v, "api_endpoint", api+".endpoint", a.Get("endpoint")), "Output the API endpoint from the resource.")
	case "04":
		c(s.Block("variable", "port_candidates").Attr("type").Kind("call:list"), "port_candidates uses an explicit list type.")
		p := s.Local("allowed_ports")
		c(p.Ref("var.port_candidates") && p.Kind("for_filter"), "Filter the input list using a for expression.")
		c(hasOutput(s, v, "allowed_ports", "local.allowed_ports", []interface{}{float64(80), float64(443), float64(8080)}), "The allowed_ports output contains exactly 80, 443, and 8080.")
		c(s.Local("api_tags").Kind("call:merge") && s.Local("api_tags").Ref("local.common_tags") && ab.Attr("tags").Ref("local.api_tags") && dict(a.Get("tags"))["role"] == "api" && dict(a.Get("tags"))["owner"] == "ops", "Merge API-specific labels with common tags.")
		c(s.Block("variable", "owner").Has("default") && s.Local("effective_owner").Kind("call:coalesce") && s.Local("effective_owner").Ref("var.owner") && hasOutput(s, v, "effective_owner", "local.effective_owner", "platform"), "Resolve the nullable owner with coalesce.")
	case "05":
		b := s.Resource("ctfchallenge_service", "worker")
		c(b.Attr("count").Ref("var.worker_count") && b.Attr("name").Ref("count.index"), "Use count and count.index to create the pool.")
		good := len(v.Instances(worker)) == 3
		ends := []interface{}{}
		for i := 0; i < 3; i++ {
			w := v.Resource(fmt.Sprintf("%s[%d]", worker, i))
			good = good && attached(w, n, im) && w.String("name") == fmt.Sprintf("atlas-dev-worker-%d", i+1) && w.Number("replicas") == 1
			ends = append(ends, w.Get("endpoint"))
		}
		c(good, "Three real numeric worker instances are applied.")
		c(s.Block("output", "worker_endpoints").Attr("value").Kind("splat") && hasOutput(s, v, "worker_endpoints", worker, ends), "Collect endpoints using a splat.")
		c(len(e.Probes["scale"].Document.Planned.Instances(worker)) == 2, "The worker_count override really scales the pool.")
	case "06":
		b := s.Resource("ctfchallenge_service", "workload")
		typ := s.Block("variable", "workloads").Attr("type")
		c(typ.Kind("call:map") && typ.Kind("call:object"), "Use a map of typed workload objects.")
		c(b.Attr("for_each").Ref("var.workloads") && b.Attr("name").Ref("each.key") && b.Attr("replicas").Ref("each.value.replicas"), "Use for_each with each.key and each.value.replicas.")
		expected := map[string]interface{}{}
		good := len(v.Instances(workload)) == 2
		for k, size := range map[string]float64{"frontend": 2, "metrics": 1} {
			w := v.Resource(fmt.Sprintf("%s[%q]", workload, k))
			good = good && attached(w, n, im) && w.String("name") == "atlas-dev-"+k && w.Number("replicas") == size
			expected[k] = w.Get("endpoint")
		}
		c(good, "Applied workloads have correct stable keys and sizing.")
		c(s.Block("output", "workload_endpoints").Attr("value").Kind("for") && hasOutput(s, v, "workload_endpoints", workload, expected), "Expose a map of workload endpoints.")
		p := e.Probes["keyed"].Document.Planned
		c(len(p.Instances(workload)) == 2 && p.Resource(workload+`["metrics"]`).Number("replicas") == 3 && p.Resource(workload+`["jobs"]`).Exists() && !p.Resource(workload+`["frontend"]`).Exists(), "Changing keys and sizing produces the intended instances.")
	case "07":
		b := s.Resource("ctfchallenge_service", "debug")
		c(b.Attr("count").Kind("conditional") && b.Attr("count").Ref("var.enable_debug"), "Use a boolean conditional for resource count.")
		out := s.Block("output", "debug_endpoint").Attr("value")
		c(out.Kind("call:try") && out.Ref(debug), "Safely reference the optional debug endpoint with try.")
		c(len(v.Instances(debug)) == 0 && v.Output("debug_endpoint").Value == nil, "No debug service or endpoint exists in the baseline.")
		p := e.Probes["debug"].Document.Planned
		c(len(p.Instances(debug)) == 1 && p.Resource(debug+"[0]").String("name") == "atlas-dev-debug", "Enabling debug plans exactly one service.")
	case "08":
		dyn := ab.Child("dynamic", "port")
		content := dyn.Child("content")
		c(dyn.Attr("for_each").Ref("local.allowed_ports") && content.Exists() && content.Has("number") && content.Attr("protocol").Is("tcp"), "Generate nested port blocks from the allowed ports with dynamic/content.")
		ports := []int{}
		good := true
		for _, p := range list(a.Get("port")) {
			m := dict(p)
			ports = append(ports, int(num(m["number"])))
			good = good && m["protocol"] == "tcp"
		}
		sort.Ints(ports)
		c(good && equal(ports, []int{80, 443, 8080}), "The applied API has exactly three TCP ingress ports.")
	case "09":
		b := s.Resource("ctfchallenge_service", "audit")
		audit := v.Resource("ctfchallenge_service.audit")
		c(b.Attr("depends_on").Ref(api) && !b.Attr("network_id").Ref(api) && !b.Attr("image_id").Ref(api) && !ab.Has("depends_on"), "Declare the operational API dependency explicitly and keep other relationships implicit.")
		c(attached(audit, n, im) && audit.String("name") == "atlas-dev-audit", "Apply the audit service on the existing infrastructure.")
	case "10":
		aliased := false
		for _, b := range s.Root {
			if b.Type == "provider" && equal(b.Labels, []string{"ctfchallenge"}) && b.Attr("alias").Is("edge") && b.Attr("region").Is("edge") {
				aliased = true
			}
		}
		c(aliased, "Configure the edge provider alias.")
		c(s.Resource("ctfchallenge_network", "edge").Attr("provider").Ref("ctfchallenge.edge") && s.Data("ctfchallenge_image", "edge").Attr("provider").Ref("ctfchallenge.edge"), "Select the alias using the provider meta-argument.")
		en := v.Resource("ctfchallenge_network.edge")
		ei := v.Resource("data.ctfchallenge_image.edge")
		c(en.String("name") == "atlas-dev-edge" && en.String("cidr") == "10.30.0.0/24" && en.String("region") == "edge" && ei.String("id") == "img-edge-linux-stable" && n.String("region") == "core", "Actual data and resources use the intended regions.")
	case "11":
		c(conditions(s.Block("variable", "worker_count"), "validation", "var.worker_count"), "Add meaningful worker_count validation.")
		lc := ab.Child("lifecycle")
		c(ab.Attr("replicas").Ref("var.api_replicas") && conditions(lc, "precondition", "var.api_replicas") && conditions(lc, "postcondition", "self.status"), "API capacity and status are enforced by real lifecycle conditions.")
		c(conditions(s.Data("ctfchallenge_image", "base").Child("lifecycle"), "postcondition", "self.region") && conditions(s.Block("output", "worker_endpoints"), "precondition", worker), "Enforce data and output contracts.")
		c(conditions(s.Block("check", "no_debug"), "assert", "var.enable_debug"), "Use a non-blocking check for debug policy.")
		p := e.Probes["invalid_worker"]
		c(p.Failed && p.HasDiagnostic("Invalid value for variable") && p.HasDiagnostic("worker_count"), "An invalid worker count is rejected by Terraform variable validation.")
		p = e.Probes["invalid_capacity"]
		c(p.Failed && p.HasDiagnostic("precondition") && (p.HasDiagnostic("ctfchallenge_service.api") || p.HasDiagnostic(`resource "ctfchallenge_service" "api"`)), "Invalid API capacity fails its Terraform precondition.")
		p = e.Probes["warning"]
		c(!p.Failed && p.HasDiagnostic("Check block assertion failed") && p.HasDiagnostic("no_debug"), "Enabling debug warns without failing the plan.")
	case "12":
		b := s.Block("module", "edge_worker")
		c(b.Attr("source").Is("./modules/service") && b.Attr("providers").Ref("ctfchallenge.edge") && b.Attr("network_id").Ref("ctfchallenge_network.edge.id") && b.Attr("image_id").Ref("data.ctfchallenge_image.edge.id"), "Call a local module with actual edge IDs and the provider mapping.")
		child := FindBlock(s.Child, "resource", "ctfchallenge_service", "this")
		childOK := child.Exists() && FindBlock(s.Child, "terraform").Child("required_providers").Has("ctfchallenge") && FindBlock(s.Child, "output", "endpoint").Attr("value").Ref("ctfchallenge_service.this.endpoint")
		for _, k := range []string{"name", "network_id", "image_id", "replicas"} {
			childOK = childOK && FindBlock(s.Child, "variable", k).Has("type") && child.Attr(k).Ref("var."+k)
		}
		for _, b := range s.Child {
			if b.Type == "provider" {
				childOK = false
			}
		}
		c(childOK, "The child has typed inputs, provider requirements, resource references and an endpoint output, without a provider configuration.")
		w := v.Resource("module.edge_worker.ctfchallenge_service.this")
		c(attached(w, v.Resource("ctfchallenge_network.edge"), v.Resource("data.ctfchallenge_image.edge")) && w.String("region") == "edge" && w.String("name") == "atlas-dev-edge-worker" && w.Number("replicas") == 2, "The module actually provisions a service using the passed edge provider.")
		c(hasOutput(s, v, "edge_endpoint", "module.edge_worker.endpoint", w.Get("endpoint")), "Expose the module endpoint to the root caller.")
	case "13":
		manifest := "name=atlas-dev\nregion=core\n"
		expr := s.Local("release_manifest")
		c(expr.Kind("call:templatefile") && expr.Ref("path.module") && expr.Ref("local.prefix"), "Generate the manifest with templatefile and path.module.")
		c(hasOutput(s, v, "release_manifest", "local.release_manifest", manifest), "The rendered manifest matches the platform configuration.")
		hash := sha256.Sum256([]byte(manifest))
		c(s.Block("output", "manifest_digest").Attr("value").Kind("call:sha256") && hasOutput(s, v, "manifest_digest", "local.release_manifest", hex.EncodeToString(hash[:])), "Compute the digest from the manifest in Terraform.")
		c(s.Block("variable", "training_token").Attr("sensitive").Is(true) && s.Block("output", "training_token").Attr("sensitive").Is(true) && v.Output("training_token").Sensitive && hasOutput(s, v, "training_token", "var.training_token", "training-token-only"), "Only a synthetic token is used; input and output are both marked sensitive.")
	case "14":
		lc := ab.Child("lifecycle")
		c(lc.Attr("create_before_destroy").Is(true) && lc.Attr("ignore_changes").Ref("tags") && lc.Attr("replace_triggered_by").Ref("terraform_data.rollout") && nb.Child("lifecycle").Attr("prevent_destroy").Is(true), "Use all four required native lifecycle rules on their intended resources.")
		c(s.Data("ctfchallenge_image", "base").Attr("channel").Ref("var.release_channel") && s.Resource("terraform_data", "rollout").Attr("triggers_replace").Ref("var.rollout_marker") && s.Local("api_tags").Ref("var.api_owner"), "Bind actual inputs to image, rollout trigger, and owner tags.")
		c(e.Probes["canary"].Document.ChangeAt(api).Actions("create", "delete"), "An image update plans create-before-destroy replacement for the API.")
		owner := e.Probes["owner"].Document
		c(owner.ChangeAt(api).Actions("no-op") && dict(owner.Planned.Resource(api).Get("tags"))["owner"] == "ops", "Owner-only change is ignored for the API.")
		c(e.Probes["rollout"].Document.ChangeAt(api).Actions("create", "delete") && e.Probes["rollout"].Document.ChangeAt("terraform_data.rollout").Change.Actions != nil && !e.Probes["rollout"].Document.ChangeAt("terraform_data.rollout").Actions("no-op"), "Changing rollout_marker forces replacement through replace_triggered_by.")
		p := e.Probes["destroy"]
		c(p.Failed && p.HasDiagnostic("prevent_destroy") && p.HasDiagnostic(network), "Destroy planning is blocked by the network's prevent_destroy.")
	case "15":
		b := FindBlock(s.Tests, "run", "default_capacity")
		bad := FindBlock(s.Tests, "run", "invalid_worker_count")
		c(b.Attr("command").Ref("plan") && conditions(b, "assert", api+".replicas"), "Write a plan-based test asserting API capacity.")
		c(bad.Attr("command").Ref("plan") && bad.Attr("expect_failures").Ref("var.worker_count") && bad.Child("variables").Attr("worker_count").Is(float64(6)), "Write a plan-based negative test targeting worker_count.")
		c(e.TestsPassed, "Terraform test actually passed the required test file.")
	case "16":
		from := "ctfchallenge_service.audit"
		to := "ctfchallenge_service.telemetry"
		moved := s.Block("moved")
		c(moved.Attr("from").Ref(from) && moved.Attr("to").Ref(to) && s.Resource("ctfchallenge_service", "telemetry").Exists() && !s.Resource("ctfchallenge_service", "audit").Exists(), "Rename the resource and declare its moved block.")
		ch := e.Plan.ChangeAt(to)
		c(v.Resource(from).Exists() && !v.Resource(to).Exists() && ch.PreviousAddress == from && ch.Actions("no-op") && v.Resource(from).String("id") != "" && v.Resource(from).String("id") == e.Plan.Planned.Resource(to).String("id"), "The live plan moves the existing instance without recreating it; grade before apply.")
	case "17":
		addr := "ctfchallenge_network.legacy"
		b := s.Block("import")
		c(b.Attr("to").Ref(addr) && b.Attr("id").Is("net-legacy-catalog") && s.Resource("ctfchallenge_network", "legacy").Exists(), "Declare an import block and its target network configuration.")
		ch := e.Plan.ChangeAt(addr)
		p := e.Plan.Planned.Resource(addr)
		c(!v.Resource(addr).Exists() && ch.Change.Importing != nil && ch.Change.Importing.ID == "net-legacy-catalog" && ch.Actions("no-op") && p.String("id") == "net-legacy-catalog" && p.String("cidr") == "10.90.0.0/24", "The live plan adopts the fixture without a create or update; grade before apply.")
	case "18":
		addr := "ctfchallenge_network.legacy"
		b := s.Block("removed")
		c(b.Attr("from").Ref(addr) && b.Child("lifecycle").Attr("destroy").Is(false) && !s.Resource("ctfchallenge_network", "legacy").Exists(), "Replace the resource with a removed block using destroy=false.")
		// Terraform versions before 1.15.6 may serialize forgotten resources as
		// null-valued planned_values stubs (hashicorp/terraform#38641). Use the
		// exact resource_changes action, not planned_values membership. The
		// integration test checks actual state absence after applying the plan.
		c(v.Resource(addr).String("id") == "net-legacy-catalog" && e.Plan.ChangeAt(addr).Actions("forget"), "The live plan forgets the managed network rather than deleting it; grade before apply.")
	default:
		c(false, "Unknown mission.")
	}
	return r
}
