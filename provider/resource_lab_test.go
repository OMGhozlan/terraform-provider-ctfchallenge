package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"testing"
)

func TestProviderSchema(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatal(err)
	}
}
func TestLabServiceCRUD(t *testing.T) {
	r := resourceLabService()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"name": "atlas-api", "network_id": "net-test", "image_id": "img-core-linux-stable", "replicas": 2, "enabled": true})
	ctx := context.Background()
	cfg := &ProviderConfig{Region: "core"}
	if ds := r.CreateContext(ctx, d, cfg); ds.HasError() {
		t.Fatal(ds)
	}
	id := d.Id()
	if id == "" || d.Get("status") != "ready" || d.Get("endpoint") != "https://atlas-api.core.invalid" {
		t.Fatal("incorrect created state")
	}
	if err := d.Set("name", "atlas-api-v2"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("enabled", false); err != nil {
		t.Fatal(err)
	}
	if ds := r.UpdateContext(ctx, d, cfg); ds.HasError() {
		t.Fatal(ds)
	}
	if d.Id() != id || d.Get("status") != "disabled" || d.Get("endpoint") != "https://atlas-api-v2.core.invalid" {
		t.Fatal("update did not preserve identity or recompute values")
	}
	if ds := r.DeleteContext(ctx, d, cfg); ds.HasError() {
		t.Fatal(ds)
	}
	if d.Id() != "" {
		t.Fatal("delete did not clear ID")
	}
}
func TestLabImportFixture(t *testing.T) {
	r := resourceLabNetwork()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{})
	d.SetId("net-legacy-catalog")
	ctx := context.Background()
	cfg := &ProviderConfig{Region: "core"}
	if _, err := r.Importer.StateContext(ctx, d, cfg); err != nil {
		t.Fatal(err)
	}
	if d.Get("name") != "legacy-catalog" || d.Get("cidr") != "10.90.0.0/24" {
		t.Fatal("invalid imported values")
	}
	d.SetId("invalid")
	if _, err := r.Importer.StateContext(ctx, d, cfg); err == nil {
		t.Fatal("accepted an unknown fixture")
	}
}

func TestLegacyPuzzleClearsFlag(t *testing.T) {
	r := resourcePuzzleBox()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"inputs": map[string]interface{}{"input_1": "15", "input_2": "23", "input_3": "42", "input_4": "37", "input_5": "23"}})
	ctx := context.Background()
	if ds := r.CreateContext(ctx, d, nil); ds.HasError() {
		t.Fatal(ds)
	}
	if !d.Get("solved").(bool) || d.Get("secret_output").(string) == "" {
		t.Fatal("documented XOR example failed")
	}
	if err := d.Set("inputs", map[string]interface{}{"input_1": "15", "input_2": "23", "input_3": "42", "input_4": "37", "input_5": "11"}); err != nil {
		t.Fatal(err)
	}
	if ds := r.UpdateContext(ctx, d, nil); ds.HasError() {
		t.Fatal(ds)
	}
	if d.Get("solved").(bool) || d.Get("secret_output").(string) != "" {
		t.Fatal("unsolved update retained stale reward")
	}
}
