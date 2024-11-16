package main

import (
	"crypto/sha256"
	"fmt"
	"sort"
)

// Hash Ring Operations - https://highscalability.com/consistent-hashing-algorithm/

// 1. Output of the hash function is on a virtual ring structure
// 2. Hashed IP addresses of nodes are used to assign a position for the nodes on the ring
// 3. The key is hashed with the same function that is used to find the position of the nodes
// 4. Hash ring is traversed in a clockwise direction starting from the position of the key until the first node is found
// 5. The data is stored or retrieved from the node that is found

/*
 * HashRing struct
 * This implementation abstracts the actual server from its hashed position
 * on the ring making it easier to add and remove servers from the ring
 */
type HashRing struct {
	servers      map[string]*Server
	sortedKeys   []int
	serversByKey map[int]string
	replicas     int
}

func NewHashRing(replicas int) *HashRing {
	return &HashRing{
		servers:      make(map[string]*Server),
		sortedKeys:   []int{},
		serversByKey: make(map[int]string),
		replicas:     replicas,
	}
}

func (hr *HashRing) AddServer(server *Server) {
	for i := 0; i < hr.replicas; i++ {
		replicaKey := fmt.Sprintf("%s-%d", server.URL, i)
		hash := hash(replicaKey)

		hr.servers[replicaKey] = server
		hr.serversByKey[hash] = replicaKey

		hr.sortedKeys = append(hr.sortedKeys, hash)
	}
	// TODO - adicionar logo no sítio certo
	sort.Ints(hr.sortedKeys)
}

func (hr *HashRing) RemoveServer(server *Server) {
	for i := 0; i < hr.replicas; i++ {
		replicaKey := fmt.Sprintf("%s-%d", server.URL, i)
		hash := hash(replicaKey)
		delete(hr.serversByKey, hash)
	}
	delete(hr.servers, server.URL)

	hr.sortedKeys = []int{}
	for key := range hr.serversByKey {
		hr.sortedKeys = append(hr.sortedKeys, key)
	}
	sort.Ints(hr.sortedKeys)
}

func (hr *HashRing) GetServer(key string) *Server {
	if len(hr.servers) == 0 {
		return nil
	}

	hash := hash(key)
	idx := sort.Search(len(hr.sortedKeys), func(i int) bool {
		return hr.sortedKeys[i] >= hash
	})

	if idx == len(hr.sortedKeys) {
		idx = 0
	}

	serverHash := hr.sortedKeys[idx]
	serverID := hr.serversByKey[serverHash]
	return hr.servers[serverID]
}

func hash(key string) int { // TODO : converter antes para string
	hash := sha256.New()
	hash.Write([]byte(key))
	hashBytes := hash.Sum(nil)
	return int(hashBytes[0])<<24 + int(hashBytes[1])<<16 + int(hashBytes[2])<<8 + int(hashBytes[3])
}
