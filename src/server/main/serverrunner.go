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
	. "sdle/src/utils"
	"sdle/src/view"
	"strconv"
	"sync"
	"time"

	"github.com/pebbe/zmq4"
)

const FANOUT = 3

type ServerRunnerInfo struct {
	port    int
	context *zmq4.Context

	cl *controller.Controller

	// Sockets for Gossip
	in *zmq4.Socket

	// Socket to Receive Messages from the router
	rl *zmq4.Socket

	// Sockets to Send/Receive Shoppings Lists from other servers
	rtr *zmq4.Socket
	dlr *zmq4.Socket

	pub *zmq4.Socket

	hr    *server.HashRing
	mu_hr sync.Mutex

	infected bool
	mu_i     sync.Mutex
}

func NewServerRunner(port int, context *zmq4.Context, in *zmq4.Socket, rl *zmq4.Socket, pub *zmq4.Socket, hr *server.HashRing, cl *controller.Controller, rtr *zmq4.Socket, dlr *zmq4.Socket) *ServerRunnerInfo {
	return &ServerRunnerInfo{
		port:     port,
		context:  context,
		in:       in,
		rl:       rl,
		pub:      pub,
		hr:       hr,
		cl:       cl,
		rtr:      rtr,
		dlr:      dlr,
		infected: true,
		mu_hr:    sync.Mutex{},
		mu_i:     sync.Mutex{},
	}
}

func send_gossip(sr *ServerRunnerInfo) {
	LOG("send_gossip", sr.hr.ToString())
	res := make([]bool, FANOUT)
	var wg sync.WaitGroup
	for sr.infected {
		selected_servers := sr.hr.SelectRandom(FANOUT)
		LOG(fmt.Sprintf("Snd gossip : %d ➡️", sr.port), fmt.Sprintf("%v", selected_servers))

		for i, s := range selected_servers {
			wg.Add(1)
			go func() {
				defer wg.Done()

				socket, _ := sr.context.NewSocket(zmq4.REQ)
				defer socket.Close()
				socket.SetRcvtimeo(2000 * time.Millisecond)

				URL := fmt.Sprintf("tcp://127.0.0.1:%d", s.Port+GOSSIP_IN_OFFSET)
				if err := socket.Connect(URL); err != nil {
					fmt.Printf("Error connecting to %d: %v\n", s.Port+GOSSIP_IN_OFFSET, err)
				}

				if _, err := socket.SendMessage(sr.hr.Serialize()); err != nil {
					log.Fatalf("error sending message: %v", err)
				}

				msg, err := socket.RecvMessage(0)
				if err != nil {
					if !s.Status {
						sr.mu_hr.Lock()
						res[i] = true
						sr.mu_hr.Unlock()
						return
					} else {
						LOG("ERROR", fmt.Sprintf("%v", err))
						sr.hr.GetServer(s.URL).SetStatus(false)
						sr.mu_hr.Lock()
						res[i] = false
						sr.mu_hr.Unlock()
						return
					}
				} else if string(msg[0]) == "ACK" {
					sr.hr.GetServer(s.URL).SetStatus(true)
					res[i] = true
				} else {
					rhr, err := server.DeserializeHashRing(msg[0])
					if err != nil {
						log.Fatalf("error deserializing message: %v", err)
					}

					res[i] = sr.hr.Merge(rhr)
				}
			}()
		}
		wg.Wait()

		LOG(fmt.Sprintf("Snd gossip : %d ⬅️", sr.port), fmt.Sprintf("%v", res))

		if utils.AllTrue(res) {
			sr.mu_i.Lock()
			sr.infected = false
			sr.mu_i.Unlock()
		}

		// allUp := sr.hr.AllUp()
		// if allUp {
		// 	sr.mu_i.Lock()
		// 	sr.infected = false
		// 	sr.mu_i.Unlock()
		// }
	}
}

func listen_to_gossip(sr *ServerRunnerInfo) {
	LOG("listen_to_gossip")
	for {
		msg, err := sr.in.RecvMessage(0)
		if err != nil {
			log.Fatalf("error listening: %v", err)
		}

		rhr, err := server.DeserializeHashRing(msg[0])
		if err != nil {
			log.Fatalf("error deserializing message: %v", err)
		}

		sr.mu_hr.Lock()
		var uptodate bool = sr.hr.Merge(rhr)
		sr.mu_hr.Unlock()

		LOG(fmt.Sprintf("Rcv gossip : %d ⬅️ %d", sr.port, rhr.Owner), rhr.ToString())

		if uptodate {
			if _, err := sr.in.SendMessage([]byte("ACK")); err != nil {
				log.Printf("Error sending ACK: %v", err)
			}
		} else {
			if _, err := sr.in.SendMessage(sr.hr.Serialize()); err != nil {
				log.Fatalf("error sending message: %v", err)
			}

			sr.mu_i.Lock()
			sr.infected = true
			sr.mu_i.Unlock()
			go send_gossip(sr)
		}
	}
}

func cron_job(sr *ServerRunnerInfo) {
	LOG("cron_job")
	for {
		now := time.Now()
		seconds := now.Second()

		if seconds%10 == 0 {
			fmt.Print("\n\n")
			sr.mu_i.Lock()
			sr.infected = true
			sr.mu_i.Unlock()
			go send_gossip(sr)
		}

		time.Sleep(1 * time.Second)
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

			send_pub_message(sr.pub, sl.Id, Serialize(sl))

		} else {
			sr.rtr.SendMessage(serverResponsible.Port, msg)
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

		sl, err := Deserialize(msg[0])
		if err != nil {
			log.Fatalf("error deserializing message: %v", err)
		}

		if sl, err = sr.cl.UpdateServerDatabase(sl); err != nil {
			log.Fatalf("error merging lists: %v", err)
		}

		send_pub_message(sr.pub, sl.Id, Serialize(sl))

		sr.dlr.Send("ACK", 0)
	}
}

func is_server_responsible(msg []byte, hr *server.HashRing, port int) (bool, *server.Server, *crdts.ShoppingList) {
	sl, err := Deserialize(msg)
	if err != nil {
		log.Fatalf("error deserializing : %v", err)
	}

	server := hr.GetServer(sl.Id)
	return server.Port == port, server, sl
}

func send_pub_message(pub *zmq4.Socket, topic string, sl []byte) {
	_, err := pub.SendMessage(topic, sl)
	if err != nil {
		log.Println("Error sending PUB message:", err)
	} else {
		log.Println("Sent something on PUB socket.")
	}
}

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()
	fmt.Println(*port)

	sv := server.NewServer(*port, fmt.Sprintf("tcp://127.0.0.1:%d", *port))

	//Ports for inner communication between the servers
	var inAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+GOSSIP_IN_OFFSET)
	var outAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+GOSSIP_OUT_OFFSET)
	var rtrAddr string = fmt.Sprintf("tcp://*:%d", *port+SL_OUT_OFFSET)
	var pubAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+ROUTER_OUT_OFFSET)

	config, err := LoadConfig("../../config.json")
	if err != nil {
		log.Fatalf("Failed to read the config: %v", err)
		os.Exit(1)
	}
	hr := server.NewHashRing(*port, len(config.ServerPorts), 4)
	hr.AddServer(sv)
	for _, node := range config.ServerPorts {
		server := server.NewServer(node, fmt.Sprintf("tcp://127.0.0.1:%d", node))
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
	MonitorHeartbeats(rm)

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
	sr_info := NewServerRunner(*port, context, in, rl, pub, hr, controller, rtr, dlr)

	go listen_to_router(sr_info)
	go listen_to_nodes(sr_info)
	go cron_job(sr_info)
	go listen_to_gossip(sr_info)
	go send_gossip(sr_info)

	select {}
}
