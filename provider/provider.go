package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns the schema for the ctfchallenge provider.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"region": {Type: schema.TypeString, Optional: true, Default: "core", ValidateFunc: validation.StringInSlice([]string{"core", "edge"}, false), Description: "Simulated deployment region."},
			"player_name": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("TF_CTF_PLAYER", "anonymous"),
				Description: "Legacy player label; Atlas progress is local",
			},
			"api_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("TF_CTF_API", ""),
				Description: "Legacy setting; no score API is implemented",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"ctfchallenge_network":            resourceLabNetwork(),
			"ctfchallenge_service":            resourceLabService(),
			"ctfchallenge_flag_validator":     resourceFlagValidator(),
			"ctfchallenge_puzzle_box":         resourcePuzzleBox(),
			"ctfchallenge_meta_challenge":     resourceMetaChallenge(),
			"ctfchallenge_validated_resource": resourceValidatedResource(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"ctfchallenge_image":             dataSourceLabImage(),
			"ctfchallenge_mission":           dataSourceMission(),
			"ctfchallenge_missions":          dataSourceMissions(),
			"ctfchallenge_hint":              dataSourceHint(),
			"ctfchallenge_list":              dataSourceChallengeList(),
			"ctfchallenge_challenge_info":    dataSourceChallengeInfo(),
			"ctfchallenge_validation_helper": dataSourceValidationHelper(),
		},
		ConfigureContextFunc: providerConfigure,
	}
}

// ProviderConfig holds the provider configuration.
type ProviderConfig struct {
	Region      string
	PlayerName  string
	APIEndpoint string
}

func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics

	config := &ProviderConfig{
		Region:      d.Get("region").(string),
		PlayerName:  d.Get("player_name").(string),
		APIEndpoint: d.Get("api_endpoint").(string),
	}

	return config, diags
}
