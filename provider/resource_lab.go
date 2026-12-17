package provider

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// These resources simulate infrastructure in Terraform state only. There is no
// cloud API, shared resource database, or cross-workspace uniqueness constraint.
func labString(description string, required, computed bool) *schema.Schema {
	return &schema.Schema{Type: schema.TypeString, Required: required, Computed: computed, Description: description}
}
func labTags() *schema.Schema {
	return &schema.Schema{Type: schema.TypeMap, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Infrastructure labels."}
}
func labName() *schema.Schema {
	s := labString("Human-readable resource name.", true, false)
	s.ValidateFunc = validation.StringIsNotEmpty
	return s
}
func labID(prefix string) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return prefix + "-" + hex.EncodeToString(b[:]), nil
}
func labRegion(m interface{}) string { return m.(*ProviderConfig).Region }
func labSet(d *schema.ResourceData, values map[string]interface{}) diag.Diagnostics {
	for k, v := range values {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}
func labRead(context.Context, *schema.ResourceData, interface{}) diag.Diagnostics { return nil }
func labDelete(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
	d.SetId("")
	return nil
}
func resourceLabNetwork() *schema.Resource {
	return &schema.Resource{
		Description: "A state-only simulated network. Import supports a single documented legacy fixture.",
		CreateContext: func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			id, err := labID("net")
			if err != nil {
				return diag.FromErr(err)
			}
			if ds := labSet(d, map[string]interface{}{"region": labRegion(m)}); ds.HasError() {
				return ds
			}
			d.SetId(id)
			return nil
		},
		ReadContext: labRead,
		UpdateContext: func(_ context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			return labSet(d, map[string]interface{}{"region": labRegion(m)})
		},
		DeleteContext: labDelete,
		Importer: &schema.ResourceImporter{StateContext: func(_ context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
			if d.Id() != "net-legacy-catalog" {
				return nil, fmt.Errorf("unknown simulated network %q; only net-legacy-catalog can be imported", d.Id())
			}
			if labRegion(m) != "core" {
				return nil, fmt.Errorf("legacy catalog network exists only in core")
			}
			for k, v := range map[string]interface{}{"name": "legacy-catalog", "cidr": "10.90.0.0/24", "tags": map[string]interface{}{}, "region": "core"} {
				if err := d.Set(k, v); err != nil {
					return nil, err
				}
			}
			return []*schema.ResourceData{d}, nil
		}},
		Schema: map[string]*schema.Schema{
			"name": labName(),
			"cidr": {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: func(v interface{}, k string) ([]string, []error) {
				if _, _, err := net.ParseCIDR(v.(string)); err != nil {
					return nil, []error{fmt.Errorf("%s must be a valid CIDR: %w", k, err)}
				}
				return nil, nil
			}},
			"tags": labTags(), "region": labString("Provider region.", false, true),
		},
	}
}
func resourceLabService() *schema.Resource {
	return &schema.Resource{
		Description: "A state-only simulated service. Changing image_id or network_id requires replacement.",
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			if d.HasChange("name") {
				if err := d.SetNewComputed("endpoint"); err != nil {
					return err
				}
			}
			if d.HasChange("enabled") {
				if err := d.SetNewComputed("status"); err != nil {
					return err
				}
			}
			return nil
		},
		CreateContext: func(_ context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			id, err := labID("svc")
			if err != nil {
				return diag.FromErr(err)
			}
			d.SetId(id)
			return labServiceValues(d, m)
		}, ReadContext: labRead,
		UpdateContext: func(_ context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			return labServiceValues(d, m)
		}, DeleteContext: labDelete,
		Schema: map[string]*schema.Schema{
			"name":       labName(),
			"network_id": {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: validation.StringIsNotEmpty},
			"image_id":   {Type: schema.TypeString, Required: true, ForceNew: true, ValidateFunc: validation.StringIsNotEmpty},
			"replicas":   {Type: schema.TypeInt, Optional: true, Default: 1, ValidateFunc: validation.IntBetween(1, 20)},
			"enabled":    {Type: schema.TypeBool, Optional: true, Default: true},
			"tags":       labTags(),
			"port": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"number":   {Type: schema.TypeInt, Required: true, ValidateFunc: validation.IntBetween(1, 65535)},
				"protocol": {Type: schema.TypeString, Optional: true, Default: "tcp", ValidateFunc: validation.StringInSlice([]string{"tcp", "udp"}, false)},
			}}},
			"region": labString("Provider region.", false, true), "endpoint": labString("Simulated endpoint (not a real DNS name).", false, true), "status": labString("ready or disabled.", false, true),
		},
	}
}
func labServiceValues(d *schema.ResourceData, m interface{}) diag.Diagnostics {
	status := "disabled"
	if d.Get("enabled").(bool) {
		status = "ready"
	}
	return labSet(d, map[string]interface{}{"region": labRegion(m), "status": status, "endpoint": fmt.Sprintf("https://%s.%s.invalid", d.Get("name").(string), labRegion(m))})
}
func dataSourceLabImage() *schema.Resource {
	return &schema.Resource{Description: "A deterministic local image catalog; no external lookup.", ReadContext: func(_ context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		region := labRegion(m)
		family := d.Get("family").(string)
		channel := d.Get("channel").(string)
		if ds := labSet(d, map[string]interface{}{"region": region, "version": map[string]string{"stable": "1.0", "canary": "2.0"}[channel]}); ds.HasError() {
			return ds
		}
		d.SetId(fmt.Sprintf("img-%s-%s-%s", region, family, channel))
		return nil
	}, Schema: map[string]*schema.Schema{
		"family":  {Type: schema.TypeString, Required: true, ValidateFunc: validation.StringInSlice([]string{"linux", "windows"}, false)},
		"channel": {Type: schema.TypeString, Optional: true, Default: "stable", ValidateFunc: validation.StringInSlice([]string{"stable", "canary"}, false)},
		"region":  labString("Provider region.", false, true), "version": labString("Catalog version.", false, true),
	}}
}
