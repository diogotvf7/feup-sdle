package server

import (
	"encoding/json"
	"os"
	"sort"
)

/*
Loads the configuration file and returns the list of nodes
excluding the node with the given url
*/
func LoadConfig(path string, port int) ([]int, error) {
	cfg, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer cfg.Close()

	var nodes []int
	decoder := json.NewDecoder(cfg)
	err = decoder.Decode(&nodes)
	if err != nil {
		return nil, err
	}

	i := sort.Search(len(nodes), func(i int) bool {
		return nodes[i] == port
	})
	if i < len(nodes) && nodes[i] == port {
		return append(nodes[:i], nodes[i+1:]...), nil
	} else {
		return nodes, nil
	}
}
