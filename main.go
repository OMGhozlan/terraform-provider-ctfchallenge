package main

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
	"github.com/omghozlan/terraform-provider-ctfchallenge/internal/labcli"
	"github.com/omghozlan/terraform-provider-ctfchallenge/provider"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "ctf" {
		os.Exit(labcli.Run(os.Args[2:]))
	}
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: provider.Provider,
	})
}
