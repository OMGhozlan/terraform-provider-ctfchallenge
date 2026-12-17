// Package lab defines the ordered curriculum and evaluates observable evidence.
package lab

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed catalog.json
var catalogJSON []byte

type Mission struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Goal          string   `json:"goal"`
	Tasks         []string `json:"tasks"`
	Topics        []string `json:"topics"`
	Hints         []string `json:"hints"`
	Points        int      `json:"points"`
	Mode          string   `json:"mode"`
	Prerequisites []string `json:"prerequisites"`
}

var catalog = loadCatalog()

func loadCatalog() []Mission {
	var c []Mission
	if err := json.Unmarshal(catalogJSON, &c); err != nil {
		panic(err)
	}
	return c
}
func Catalog() []Mission { return append([]Mission(nil), catalog...) }
func Find(id string) (Mission, error) {
	for _, m := range catalog {
		if m.ID == id {
			return m, nil
		}
	}
	return Mission{}, fmt.Errorf("unknown mission %q; run ctf list", id)
}
func (m Mission) Flag() string { return fmt.Sprintf("flag{atlas_%s_%s}", m.ID, flagNames[m.ID]) }

var flagNames = map[string]string{"01": "foundation", "02": "parameterized", "03": "dependency_graph", "04": "policy", "05": "pool", "06": "stable_keys", "07": "optional", "08": "dynamic_ingress", "09": "ordered", "10": "edge", "11": "contracts", "12": "module", "13": "manifest", "14": "lifecycle", "15": "tested", "16": "moved", "17": "adopted", "18": "handoff"}
