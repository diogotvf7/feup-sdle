package main

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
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
	sortedKeys   []uint64
	serversByKey map[uint64]string
	replicas     int
}

func NewHashRing(replicas int) *HashRing {
	return &HashRing{
		servers:      make(map[string]*Server),
		sortedKeys:   []uint64{},
		serversByKey: make(map[uint64]string),
		replicas:     replicas,
	}
}

/**
 * AddServer - adds the server to the hash ring
 */
func (hr *HashRing) AddServer(server *Server) {
	hash := hash(server.URL)

	hr.serversByKey[hash] = server.URL
	hr.servers[server.URL] = server
	hr.sortedKeys = add_by_hash(hr.sortedKeys, hash)
}

/**
 * RemoveServer - removes the server from the hash ring
 */
func (hr *HashRing) RemoveServer(server *Server) {
	hash := hash(server.URL)

	delete(hr.serversByKey, hash)
	delete(hr.servers, server.URL)
	hr.sortedKeys = remove_by_hash(hr.sortedKeys, hash)
}

/**
 * GetServer - returns the server that is responsible for data with the given key
 */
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

/**
 * hash - returns the hash of the given key
 */
func hash(key string) uint64 {
	hash := sha256.New()
	hash.Write([]byte(key))
	hashBytes := hash.Sum(nil)
	return binary.BigEndian.Uint64(hashBytes[:8])
}

/**
 * findClosest - returns the index of the closest element to the given item. Follows a similar approach to binary search
 */
func findClosest(array []uint64, item uint64) int {
	var low, high, result int = 0, len(array) - 1, -1

	for low <= high {
		var mid int = low + (high-low)/2

		if array[mid] < item {
			result = mid
			low = mid + 1
		} else {
			high = mid - 1
		}

	}
	return result
}

func add_by_hash(array []uint64, hash uint64) []uint64 {
	idx := findClosest(array, hash) + 1
	return slices.Insert(array, idx, hash)
}

func remove(slice []uint64, idx int) []uint64 {
	return append(slice[:idx], slice[idx+1:]...)
}

func remove_by_hash(array []uint64, hash uint64) []uint64 {
	idx := sort.Search(len(array), func(i int) bool {
		return array[i] == hash
	})
	return remove(array, idx)
}
