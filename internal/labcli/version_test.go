package labcli

import "testing"

func TestCheckVersionJSON(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		ok          bool
	}{
		{"matching", `{"provider_selections":{"registry.terraform.io/omghozlan/ctfchallenge":"2.0.0"}}`, true},
		{"old", `{"provider_selections":{"registry.terraform.io/omghozlan/ctfchallenge":"1.1.2"}}`, false},
		{"missing", `{"provider_selections":{}}`, false},
		{"other", `{"provider_selections":{"registry.terraform.io/example/ctfchallenge":"2.0.0"}}`, false},
		{"invalid", `{`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkVersionJSON([]byte(tc.input), "2.0.0"); (err == nil) != tc.ok {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
