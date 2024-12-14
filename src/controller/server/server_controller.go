package controller

import (
	"fmt"
	"sdle/src/crdts"
	"sdle/src/database"
	"sdle/src/server"
	"sync"

	"github.com/pebbe/zmq4"
)

type ServerSockets struct {
	Port int
	Ctx  *zmq4.Context
	//Sockets to Gossip
	In  *zmq4.Socket
	Out *zmq4.Socket
	//Socket to Receive Messages from the router
	Rl *zmq4.Socket
	//Sockets to Receive Shoppings Lists from other servers
	RepSl *zmq4.Socket
	// Socket for Pub/Sub communication with proxy
	Pub *zmq4.Socket
}

func NewServerSockets(port int, ctx *zmq4.Context, in *zmq4.Socket, out *zmq4.Socket, rl *zmq4.Socket, pub *zmq4.Socket,
	hr *server.HashRing, repSl *zmq4.Socket) *ServerSockets {
	return &ServerSockets{
		Port:  port,
		Ctx:   ctx,
		In:    in,
		Out:   out,
		Rl:    rl,
		Pub:   pub,
		RepSl: repSl,
	}
}

type ServerController struct {
	dbController *database.DatabaseController
	cart         map[string]*crdts.ShoppingList
	ssoc         *ServerSockets

	hr    *server.HashRing
	mu_hr sync.Mutex

	infected bool
	mu_i     sync.Mutex
}

func NewServerController(db *database.DatabaseController, ssoc *ServerSockets, hr *server.HashRing) (*ServerController, error) {
	cart, err := createInitialServerCart(db)
	if err != nil {
		return nil, err
	}

	return &ServerController{
		dbController: db,
		cart:         cart,
		ssoc:         ssoc,
		hr:           hr,
	}, nil
}

func (c *ServerController) IsInfected() bool {
	return c.infected
}

func (c *ServerController) SetInfected(infected bool) {
	c.mu_i.Lock()
	c.infected = infected
	c.mu_i.Unlock()
}

func (c *ServerController) LockHashRing() {
	c.mu_hr.Lock()
}

func (c *ServerController) UnlockHashRing() {
	c.mu_hr.Unlock()
}

func (c *ServerController) GetServerDbController() *database.DatabaseController {
	return c.dbController
}

func (c *ServerController) GetServerCart() map[string]*crdts.ShoppingList {
	return c.cart
}

func (c *ServerController) GetHashRing() *server.HashRing {
	return c.hr
}

func (c *ServerController) GetSockets() *ServerSockets {
	return c.ssoc
}

func createInitialServerCart(db *database.DatabaseController) (map[string]*crdts.ShoppingList, error) {
	cart, err := db.ReadCart()

	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (c *ServerController) doesListExistServer(id string) bool {
	if _, exists := c.cart[id]; exists {
		return true
	}
	return false
}

func (c *ServerController) UpdateServerDatabase(shoppingList *crdts.ShoppingList) (*crdts.ShoppingList, error) {
	fmt.Println("RECEIVED SHOPPING LIST\n", shoppingList.String())
	var updatedList *crdts.ShoppingList

	if c.doesListExistServer(shoppingList.Id) {
		sl := c.cart[shoppingList.Id]
		fmt.Println("BEFORE MERGE\n", sl.String())

		sl.Merge(shoppingList)
		fmt.Println("AFTER MERGE\n", sl.String())

		c.dbController.UpdateListInfo(sl.Id, sl)
		updatedList = sl
	} else {
		c.cart[shoppingList.Id] = shoppingList
		c.dbController.AddList(shoppingList.Id, shoppingList)
		updatedList = shoppingList
	}

	return updatedList, nil
}

func (c *ServerController) GetServerDatabaseController() *database.DatabaseController {
	return c.dbController
}
