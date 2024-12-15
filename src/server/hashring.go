package server

import (
	"bytes"
	"encoding/gob"
	"log"
	"math/rand"
	"sdle/src/crdts"
	"sdle/src/utils"
	"slices"
	"sort"
	"time"
)

const (
	N = 3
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
	Owner         *Server
	Servers       map[string]*Server
	SortedHashes  []uint64
	ServersByHash map[uint64]string
	Replicas      int
}

func NewHashRing(owner *Server, replicas int, fanout int) *HashRing {
	return &HashRing{
		Owner:         owner,
		Servers:       make(map[string]*Server),
		SortedHashes:  []uint64{},
		ServersByHash: make(map[uint64]string),
		Replicas:      replicas,
	}
}

func (hr *HashRing) GetReplicas() int {
	return hr.Replicas
}

func (hr *HashRing) ReadyStateQuorum(state int) bool {
	for _, server := range hr.Servers {
		if server.RS == 2 && state == 1 {
			continue
		}
		if server.RS != state {
			return false
		}
	}
	return true
}

func (hr *HashRing) GetOwner() *Server {
	return hr.Owner
}

func (hr *HashRing) Copy() *HashRing {
	newHr := NewHashRing(hr.Owner, hr.Replicas, len(hr.Servers))
	for _, server := range hr.Servers {
		newHr.AddServer(server.Copy())
	}
	return newHr
}

/**
 * AddServer - adds the server to the hash ring
 */
func (hr *HashRing) AddServer(server *Server) {
	if _, ok := hr.Servers[server.URL]; ok {
		return
	}

	hash := utils.Hash(server.URL)

	hr.ServersByHash[hash] = server.URL
	hr.Servers[server.URL] = server
	hr.SortedHashes = add_by_hash(hr.SortedHashes, hash)
}

/**
 * RemoveServer - removes the server from the hash ring
 */
func (hr *HashRing) RemoveServer(server *Server) {
	hash := utils.Hash(server.URL)

	delete(hr.ServersByHash, hash)
	delete(hr.Servers, server.URL)
	hr.SortedHashes = remove_by_hash(hr.SortedHashes, hash)
}

/**
 * GetServer - returns the server that is responsible for data with the given key
 */
//TODO: MISSING "VIRTUAL COPIES" OF THE SERVERS
func (hr *HashRing) GetServer(key string) *Server {
	if len(hr.Servers) == 0 {
		return nil
	}

	hash := utils.Hash(key)
	idx := sort.Search(len(hr.SortedHashes), func(i int) bool {
		return hr.SortedHashes[i] >= hash
	})

	if idx == len(hr.SortedHashes) {
		idx = 0
	}

	serverHash := hr.SortedHashes[idx]
	serverID := hr.ServersByHash[serverHash]
	return hr.Servers[serverID]
}

func (hr *HashRing) Merge(other *HashRing) bool {
	e := true
	for _, server := range hr.Servers {
		copy := other.Servers[server.URL]
		if copy == nil {
			e = false
			hr.AddServer(server)
		} else if server.Up != copy.Up && server.LastSeen.Before(copy.LastSeen) || server.RS != copy.RS {
			e = false
			hr.GetServer(server.URL).SetStatus(copy.Up)
			hr.GetServer(server.URL).SetRebalancingState(max(server.RS, copy.RS))
		}
	}
	for _, server := range other.Servers {
		copy := hr.Servers[server.URL]
		if copy == nil {
			e = false
			hr.AddServer(server)
		} else if server.Up != copy.Up && server.LastSeen.Before(copy.LastSeen) || server.RS != copy.RS {
			e = false
			hr.GetServer(server.URL).SetStatus(copy.Up)
			hr.GetServer(server.URL).SetRebalancingState(max(server.RS, copy.RS))
		}
	}

	return e
}

func (hr *HashRing) SelectRandom(fanout int) []*Server {
	selected := []*Server{}
	seen := make(map[string]bool)
	r := rand.New(rand.NewSource(time.Now().Unix()))

	for len(selected) < fanout && len(seen) < len(hr.SortedHashes) {
		random := r.Intn(len(hr.SortedHashes))
		hash := hr.SortedHashes[random]
		name := hr.ServersByHash[hash]

		if !seen[name] {
			selected = append(selected, hr.Servers[name])
			seen[name] = true
		}
	}
	return selected
}

func (hr *HashRing) Serialize() []byte {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	err := encoder.Encode(*hr)
	if err != nil {
		log.Fatalf("Failed to encode ShoppingList: %v", err)
	}

	return buffer.Bytes()
}

func DeserializeHashRing(data string) (*HashRing, error) {
	decoder := gob.NewDecoder(bytes.NewReader([]byte(data)))
	var hr HashRing
	err := decoder.Decode(&hr)
	if err != nil {
		return nil, err
	}

	return &hr, nil
}

// AllUp - checks if all servers are up
func (hr *HashRing) AllUp() bool {
	for _, server := range hr.Servers {
		if !server.Up {
			return false
		}
	}
	return true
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
	return hr.ServersByHash
}

func (hr *HashRing) String() string {
	str := ""
	for _, sv := range hr.Servers {
		str += " " + sv.String()
	}
	return str
}

func (hr *HashRing) GetServersLists(sl *crdts.ShoppingList) ([]*Server, []*Server) {
	var prefered_list []*Server
	server_hash := utils.Hash(hr.GetServer(sl.Id).URL)
	prefered_list = append(prefered_list, hr.Servers[hr.ServersByHash[server_hash]])

	for i := 0; i < len(hr.SortedHashes); i++ {
		if hr.SortedHashes[i] == server_hash {
			for j := 1; j < N; j++ {
				hash_server := hr.SortedHashes[(i+j)%len(hr.SortedHashes)]
				prefered_list = append(prefered_list, hr.Servers[hr.ServersByHash[hash_server]])
			}
			break
		}
	}
	responsibleServerMap := make(map[*Server]bool)
	for _, server := range prefered_list {
		responsibleServerMap[server] = true
	}

	var unprefered_list []*Server
	for _, server := range hr.Servers {
		if !responsibleServerMap[server] {
			unprefered_list = append(unprefered_list, server)
		}
	}

	return prefered_list, unprefered_list
}
