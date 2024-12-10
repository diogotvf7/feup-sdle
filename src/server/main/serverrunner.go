package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sdle/src/controller"
	"sdle/src/crdts"
	"sdle/src/database"
	"sdle/src/router"
	"sdle/src/server"
	"sdle/src/utils"
	"sdle/src/view"
	"strconv"

	"github.com/pebbe/zmq4"
)

type ServerRunnerInfo struct {
	port string
	//Sockets to Gossip
	in  *zmq4.Socket
	out *zmq4.Socket
	//Socket to Receive Messages from the router
	rl *zmq4.Socket
	//Sockets to Send/Receive Shoppings Lists from other servers
	rtr *zmq4.Socket
	dlr *zmq4.Socket

	// Socket for Pub/Sub communication with proxy
	pub *zmq4.Socket

	hr *server.HashRing
	cl *controller.Controller
}

func NewServerRunner(port string, in *zmq4.Socket, out *zmq4.Socket, rl *zmq4.Socket, pub *zmq4.Socket,
	hr *server.HashRing, cl *controller.Controller, rtr *zmq4.Socket,
	dlr *zmq4.Socket) *ServerRunnerInfo {
	return &ServerRunnerInfo{
		port: port,
		in:   in,
		out:  out,
		rl:   rl,
		pub:  pub,
		hr:   hr,
		cl:   cl,
		rtr:  rtr,
		dlr:  dlr,
	}
}

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()
	fmt.Println(*port)

	//Ports for inner communication between the servers
	var inAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port)
	var outAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+1)
	var rtrAddr string = fmt.Sprintf("tcp://*:%d", *port+2)
	var pubAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+3)

	config, err := utils.LoadConfig("../../config.json")
	if err != nil {
		log.Fatalf("Failed to read the config: %v", err)
		os.Exit(1)
	}
	hr := server.NewHashRing(len(config.ServerPorts))
	for _, node := range config.ServerPorts {
		server := server.NewServer(strconv.Itoa(node), fmt.Sprintf("tcp://127.0.0.1:%d", node))
		hr.AddServer(server)
	}

	context, _ := zmq4.NewContext()
	defer context.Term()

	out, _ := context.NewSocket(zmq4.REQ)
	defer out.Close()

	in, _ := context.NewSocket(zmq4.REP)
	defer in.Close()

	rl, _ := context.NewSocket(zmq4.REP)
	defer rl.Close()

	rtr, _ := context.NewSocket(zmq4.ROUTER)
	defer rtr.Close()

	dlr, _ := context.NewSocket(zmq4.DEALER)
	defer dlr.Close()

	pub, _ := context.NewSocket(zmq4.PUB)
	defer pub.Close()

	rm, err := router.NewRouterMngr(config.RoutersPorts, rl, 1)
	if err != nil {
		log.Println("Error connecting to router, working locally")
	}
	utils.MonitorHeartbeats(rm)

	if err := out.Connect(outAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	dlr.SetIdentity(strconv.Itoa(*port))
	for _, nodeRtr := range config.ServerPorts {
		if nodeRtr != *port {
			if err := dlr.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", nodeRtr+2)); err != nil {
				fmt.Println("Error connecting:", err)
			}
		}
	}

	if err := in.Bind(inAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	if err := rtr.Bind(rtrAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	if err := pub.Bind(pubAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	sqlFilePath := "../../database/schema.sql"
	db, err := database.NewDatabaseController(*port, sqlFilePath, false)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	view, _ := view.NewCLIView()
	controller, err := controller.NewController(db, view, rl, nil, rm, strconv.Itoa(*port))
	if err != nil {
		os.Exit(1)
	}

	//TODO: Should probably send to the controller the pub socket to send the information
	sr_info := NewServerRunner(strconv.Itoa(*port), in, out, rl, pub, hr, controller, rtr, dlr)

	go gossip(sr_info)
	go listen_to_router(sr_info)
	go listen_to_nodes(sr_info)

	select {}
}

func gossip(sr *ServerRunnerInfo) {
	for {
		_, err := sr.in.Recv(0)
		if err != nil {
			fmt.Println("Error receiving message: ", err)
			continue
		}
		fmt.Println("Received message")

	}
}

func listen_to_router(sr *ServerRunnerInfo) {
	for {
		msg, err := sr.rl.RecvMessageBytes(0)
		if err != nil {
			log.Fatalf("error listening: %v", err)
		}

		//TODO: Needs to go out
		if _, err := sr.rl.SendMessage([]byte("ACK")); err != nil {
			log.Printf("Error sending acknowledgment: %v", err)
		}

		isResponsible, serverResponsible, sl := is_server_responsible(msg[0], sr.hr, sr.port)

		if isResponsible {

			if sl, err = sr.cl.UpdateServerDatabase(sl); err != nil {
				log.Fatalf("error merging lists: %v", err)
			}

			send_pub_message(sr.pub, sl.Id, utils.Serialize(sl))

		} else {
			sr.rtr.SendMessage(serverResponsible.GetPort(), msg)
			if _, err := sr.rtr.RecvMessage(0); err != nil {
				log.Fatalf("Error receiving reply: %v", err)
			}
		}
	}
}

func listen_to_nodes(sr *ServerRunnerInfo) {
	for {
		msg, err := sr.dlr.RecvMessageBytes(0)
		if err != nil {
			log.Fatalf("error receiving message: %v", err)
		}

		sl, err := utils.Deserialize(msg[0])
		if err != nil {
			log.Fatalf("error deserializing message: %v", err)
		}

		if sl, err = sr.cl.UpdateServerDatabase(sl); err != nil {
			log.Fatalf("error merging lists: %v", err)
		}

		send_pub_message(sr.pub, sl.Id, utils.Serialize(sl))

		sr.dlr.Send("ACK", 0)
	}
}

func is_server_responsible(msg []byte, hr *server.HashRing, port string) (bool, *server.Server, *crdts.ShoppingList) {
	sl, err := utils.Deserialize(msg)
	if err != nil {
		log.Fatalf("error deserializing : %v", err)
	}

	server := hr.GetServer(sl.Id)
	return server.GetPort() == port, server, sl
}

func send_pub_message(pub *zmq4.Socket, topic string, sl []byte) {
	_, err := pub.SendMessage(topic, sl)
	if err != nil {
		log.Println("Error sending PUB message:", err)
	} else {
		log.Println("Sent something on PUB socket.")
	}
}
