package server

import (
	"sdle/src/crdts"
	"sdle/src/utils"
	"slices"
	"sort"
)

const (
	N = 3
	W = 2
	R = 2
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
	servers       map[string]*Server
	sortedHash    []uint64
	serversByHash map[uint64]string
	replicas      int
}

func NewHashRing(replicas int) *HashRing {
	return &HashRing{
		servers:       make(map[string]*Server),
		sortedHash:    []uint64{},
		serversByHash: make(map[uint64]string),
		replicas:      replicas,
	}
}

/**
 * AddServer - adds the server to the hash ring
 */
func (hr *HashRing) AddServer(server *Server) {
	hash := utils.Hash(server.GetUrl())

	hr.serversByHash[hash] = server.GetUrl()
	hr.servers[server.GetUrl()] = server
	hr.sortedHash = add_by_hash(hr.sortedHash, hash)
}

/**
 * RemoveServer - removes the server from the hash ring
 */
func (hr *HashRing) RemoveServer(server *Server) {
	hash := utils.Hash(server.GetUrl())

	delete(hr.serversByHash, hash)
	delete(hr.servers, server.GetUrl())
	hr.sortedHash = remove_by_hash(hr.sortedHash, hash)
}

/**
 * GetServer - returns the server that is responsible for data with the given key
 */
//TODO: MISSING "VIRTUAL COPIES" OF THE SERVERS
func (hr *HashRing) getServer(key string) *Server {
	if len(hr.servers) == 0 {
		return nil
	}

	hash := utils.Hash(key)
	idx := sort.Search(len(hr.sortedHash), func(i int) bool {
		return hr.sortedHash[i] >= hash
	})

	if idx == len(hr.sortedHash) {
		idx = 0
	}

	serverHash := hr.sortedHash[idx]
	serverID := hr.serversByHash[serverHash]
	return hr.servers[serverID]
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

func (hr *HashRing) GetServersHashes() map[uint64]string {
	return hr.serversByHash
}


func (hr *HashRing) GetServersLists(sl *crdts.ShoppingList) ([]*Server, []*Server) {
	var prefered_list []*Server
	server_hash := utils.Hash(hr.getServer(sl.Id).GetUrl())
	prefered_list = append(prefered_list, hr.servers[hr.serversByHash[server_hash]])

	for i := 0; i < len(hr.sortedHash); i++ {
		if hr.sortedHash[i] == server_hash {
			for j := 1; j < N; j++ {
				hash_server := hr.sortedHash[(i+j)%len(hr.sortedHash)]
				prefered_list = append(prefered_list, hr.servers[hr.serversByHash[hash_server]])
			}
			break
		}
	}
	responsibleServerMap := make(map[*Server]bool)
	for _, server := range prefered_list {
		responsibleServerMap[server] = true
	}


	var unprefered_list []*Server
	for _, server := range hr.servers {
		if !responsibleServerMap[server] {
			unprefered_list = append(unprefered_list, server)
		}
	}

	return prefered_list, unprefered_list
}

