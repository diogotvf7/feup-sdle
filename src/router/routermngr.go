package router

import (
	"fmt"
	"time"

	"math/rand"

	"github.com/pebbe/zmq4"
)

type RouterMngr struct {
	currentRouter int
	routers       []int
	socket        *zmq4.Socket
	bck           *zmq4.Socket
	connected     bool
	portOffset    int
	visited       map[int]bool
}

func NewRouterMngr(routers []int, socket *zmq4.Socket, bck *zmq4.Socket, portOffset int) (*RouterMngr, error) {

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	randomIndex := r.Intn(len(routers))
	randomRouter := routers[randomIndex]

	fmt.Println("Connected to router : ", randomRouter)

	if err := socket.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", randomRouter+portOffset)); err != nil {
		return nil, fmt.Errorf("error connecting to router port")
	}
	if err := bck.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", randomRouter+portOffset)); err != nil {
		return nil, fmt.Errorf("error connecting to router port")
	}

	visited := make(map[int]bool)
	visited[randomRouter] = true

	return &RouterMngr{
		currentRouter: randomRouter,
		routers:       routers,
		socket:        socket,
		bck:           bck,
		connected:     false,
		portOffset:    portOffset,
		visited:       visited,
	}, nil
}

func (rm *RouterMngr) GetCurrentRouter() int {
	return rm.currentRouter
}

func (rm *RouterMngr) IsOnline() bool {
	return rm.connected
}

func (rm *RouterMngr) SetConnectionStatus(status bool) {
	rm.connected = status
}

func (rm *RouterMngr) SetNewSocket(soc *zmq4.Socket, background bool) error {
	if !background {
		rm.socket = soc
	} else {
		rm.bck = soc
	}

	if err := soc.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", rm.currentRouter+rm.portOffset)); err != nil {
		return fmt.Errorf("error conencting new socket to the router")
	}
	return nil
}

func (rm *RouterMngr) nextRouter(currentPort int) int {
	var currentIndex int
	for i, port := range rm.routers {
		if port == currentPort {
			currentIndex = i
			break
		}
	}
	nextIndex := (currentIndex + 1) % len(rm.routers)
	return rm.routers[nextIndex]
}

func (rm *RouterMngr) SwitchRouter() error {
	if err := rm.socket.Disconnect(fmt.Sprintf("tcp://127.0.0.1:%d", rm.currentRouter+rm.portOffset)); err != nil {
		return fmt.Errorf("error disconnecting from previous router : %v", err)
	}

	if len(rm.routers) == 1 {
		return fmt.Errorf("error: no more routers")
	}

	newRouter := rm.nextRouter(rm.currentRouter)

	if err := rm.socket.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", newRouter+rm.portOffset)); err != nil {
		return fmt.Errorf("error switching to new router")
	}
	rm.currentRouter = newRouter
	rm.visited[newRouter] = true
	fmt.Printf("Switched to router %d\n", newRouter)

	return nil
}

func (rm *RouterMngr) AllRoutersVisited() bool {
	for _, router := range rm.routers {
		if !rm.visited[router] {
			return false
		}
	}
	return true
}

func (rm *RouterMngr) ResetRouters() {
	for _, router := range rm.routers {
		rm.visited[router] = false
	}
}
