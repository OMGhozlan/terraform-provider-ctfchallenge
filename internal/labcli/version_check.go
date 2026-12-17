package labcli

import (
	"encoding/json"
	"fmt"
)

func checkVersionJSON(out []byte, expected string) error {
	var info struct {
		Selections map[string]string `json:"provider_selections"`
	}
	if err := json.Unmarshal(out, &info); err != nil {
		return fmt.Errorf("decode terraform version: %w", err)
	}
	selected := info.Selections["registry.terraform.io/omghozlan/ctfchallenge"]
	if selected == "" {
		return fmt.Errorf("ctfchallenge provider is not selected; initialize the matching workshop first")
	}
	if selected != expected {
		return fmt.Errorf("workshop selects ctfchallenge %s but companion is %s; use matching release files and reinitialize", selected, expected)
	}
	return nil
}
