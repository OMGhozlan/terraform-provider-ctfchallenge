package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/omghozlan/terraform-provider-ctfchallenge/internal/lab"
)

func missionFields() map[string]*schema.Schema {
	fields := map[string]*schema.Schema{}
	for _, k := range []string{"title", "goal", "mode"} {
		fields[k] = &schema.Schema{Type: schema.TypeString, Computed: true}
	}
	for _, k := range []string{"tasks", "topics", "hints", "prerequisites"} {
		fields[k] = &schema.Schema{Type: schema.TypeList, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}}
	}
	fields["points"] = &schema.Schema{Type: schema.TypeInt, Computed: true}
	return fields
}
func missionValues(m lab.Mission) map[string]interface{} {
	return map[string]interface{}{"title": m.Title, "goal": m.Goal, "mode": m.Mode, "tasks": m.Tasks, "topics": m.Topics, "hints": m.Hints, "points": m.Points, "prerequisites": m.Prerequisites}
}
func dataSourceMission() *schema.Resource {
	fields := missionFields()
	fields["mission_id"] = &schema.Schema{Type: schema.TypeString, Required: true, Description: "Ordered mission ID, e.g. 01."}
	return &schema.Resource{Schema: fields, ReadContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
		m, err := lab.Find(d.Get("mission_id").(string))
		if err != nil {
			return diag.FromErr(err)
		}
		if ds := labSet(d, missionValues(m)); ds.HasError() {
			return ds
		}
		d.SetId(m.ID)
		return nil
	}}
}
func dataSourceMissions() *schema.Resource {
	fields := missionFields()
	fields["mission_id"] = &schema.Schema{Type: schema.TypeString, Computed: true}
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"missions":     {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: fields}},
		"total_points": {Type: schema.TypeInt, Computed: true},
	}, ReadContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
		var rows []interface{}
		points := 0
		for _, m := range lab.Catalog() {
			row := missionValues(m)
			row["mission_id"] = m.ID
			rows = append(rows, row)
			points += m.Points
		}
		if ds := labSet(d, map[string]interface{}{"missions": rows, "total_points": points}); ds.HasError() {
			return ds
		}
		d.SetId("atlas-v2")
		return nil
	}}
}
