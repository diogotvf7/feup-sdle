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
	"time"

	"github.com/pebbe/zmq4"
)

type ServerRunnerInfo struct {
	port int
	ctx  *zmq4.Context
	//Sockets to Gossip
	in  *zmq4.Socket
	out *zmq4.Socket
	//Socket to Receive Messages from the router
	rl *zmq4.Socket
	//Sockets to Receive Shoppings Lists from other servers
	repSl *zmq4.Socket

	// Socket for Pub/Sub communication with proxy
	pub *zmq4.Socket

	hr *server.HashRing
	cl *controller.Controller
}

type SyncResult struct {
	Success bool
	Port    int
}

const (
	W = 2
	R = 2
)

func NewServerRunner(port int, ctx *zmq4.Context, in *zmq4.Socket, out *zmq4.Socket, rl *zmq4.Socket, pub *zmq4.Socket,
	hr *server.HashRing, cl *controller.Controller, repSl *zmq4.Socket) *ServerRunnerInfo {
	return &ServerRunnerInfo{
		port:  port,
		ctx:   ctx,
		in:    in,
		out:   out,
		rl:    rl,
		pub:   pub,
		hr:    hr,
		cl:    cl,
		repSl: repSl,
	}
}

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()
	fmt.Println(*port)

	//Ports for inner communication between the servers
	var inAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port)
	var outAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+1)
	var repSlAddr string = fmt.Sprintf("tcp://*:%d", *port+2)
	var pubAddr string = fmt.Sprintf("tcp://127.0.0.1:%d", *port+3)

	config, err := utils.LoadConfig("../../config.json")
	if err != nil {
		log.Fatalf("Failed to read the config: %v", err)
		os.Exit(1)
	}
	hr := server.NewHashRing(len(config.ServerPorts))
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

	repSl, _ := context.NewSocket(zmq4.REP)
	defer repSl.Close()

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

	if err := in.Bind(inAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	if err := repSl.Bind(repSlAddr); err != nil {
		fmt.Println("Error binding:", err)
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
	controller, err := controller.NewController(db, view, rl, rm, strconv.Itoa(*port), context)
	if err != nil {
		os.Exit(1)
	}

	sr_info := NewServerRunner(*port, context, in, out, rl, pub, hr, controller, repSl)

	go gossip(sr_info)
	go listen_to_router(sr_info)
	go listen_to_nodes(sr_info)
	go checkForHintedShoppingLists(sr_info, context)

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
		fmt.Println("Ready to receive information from the router")
		msg, err := sr.rl.RecvMessageBytes(0)
		if err != nil {
			log.Fatalf("error listening: %v", err)
		}

		operation := string(msg[0])
		 prefered_list, unprefered_list, client_sl := is_server_responsible(msg[1], sr.hr)
		fmt.Println("THE RESPONSIBLES FOR THIS SHIT ARE:")
		for _, s := range prefered_list {
			fmt.Println(s.GetPort())
		}
		fmt.Println()

		if operation == "write" {
			write_operation(sr, prefered_list, unprefered_list, client_sl)
		} else if operation == "read" {
			read_operation(sr, prefered_list, unprefered_list, client_sl)
		}

	}
}

func listen_to_nodes(sr *ServerRunnerInfo) {
	for {
		msg, err := sr.repSl.RecvMessageBytes(0)
		if err != nil {
			sr.repSl.Send("NACK", 0)
			continue
		}

		operation := string(msg[0])
		if operation == "write" {
			sl, err := utils.Deserialize(msg[1])
			if err != nil {
				sr.repSl.Send("NACK", 0)
			}

			if _, err = sr.cl.UpdateServerDatabase(sl); err != nil {
				sr.repSl.Send("NACK", 0)
			}
			sr.repSl.Send("ACK", 0)

		} else if operation == "read" {
			server_cl := sr.cl.GetCart()[string(msg[1])]
			if server_cl != nil {
				sr.repSl.SendMessage(utils.Serialize(server_cl))
				msg, _ := sr.repSl.RecvMessageBytes(0)
				new_sl, _ := utils.Deserialize(msg[1])
				sr.cl.GetCart()[new_sl.Id] = new_sl

			}else{
				sr.repSl.SendMessage([]byte("NACK"))
			}

		} else if operation == "writeBack" {
			sl, err := utils.Deserialize(msg[1])
			if err != nil {
				sr.repSl.Send("NACK", 0)
			}
			sl.Hint = -1
			if _, err = sr.cl.UpdateServerDatabase(sl); err != nil {
				sr.repSl.Send("NACK", 0)
			}
			sr.repSl.SendMessage("ACK")
			fmt.Println("ACK SENT")
		}
	}
}

func is_server_responsible(msg []byte, hr *server.HashRing) ([]*server.Server, []*server.Server, *crdts.ShoppingList) {
	sl, err := utils.Deserialize(msg)
	if err != nil {
		log.Fatalf("error deserializing : %v", err)
	}

	prefered_list, unprefered_list := hr.GetServersLists(sl)
	return prefered_list, unprefered_list, sl
}

func write_operation(sr *ServerRunnerInfo, preference_list []*server.Server, unprefered_list []*server.Server, client_sl *crdts.ShoppingList) {
	c := make(chan SyncResult)
	write_quorum := 0
	var failed_ports []int

	number_responses := len(preference_list)

	for _, server := range preference_list {
		if server.GetPort() != sr.port {
			go SyncWriteToReplicas(utils.Serialize(client_sl), server, sr.ctx, c)
		} else {
			number_responses--
			if _, err := sr.cl.UpdateServerDatabase(client_sl); err != nil {
				continue
			}
			write_quorum++
		}
	}

	for range number_responses {
		result := <-c
		if !result.Success {
			failed_ports = append(failed_ports, result.Port)
		} else {
			write_quorum++
		}
	}

	if !checkQuorum(write_quorum, W) {
		fmt.Println("Quorum not reached")
		for _, server := range unprefered_list {
			if server.GetPort() != sr.port {
				hint := failed_ports[0]
				new_hinted_sl := client_sl.NewHintedShoppingList(hint)
				go SyncWriteToReplicas(utils.Serialize(new_hinted_sl), server, sr.ctx, c)

				result := <-c
				if result.Success {
					write_quorum++
					failed_ports = failed_ports[1:]
				} 
			} else {
				hint := failed_ports[0]
				new_hinted_sl := client_sl.NewHintedShoppingList(hint)

				if _, err := sr.cl.UpdateServerDatabase(new_hinted_sl); err == nil {
					write_quorum++
					failed_ports = failed_ports[1:]
				}				
			}
			if checkQuorum(write_quorum, W) { sr.rl.SendMessage([]byte("ACK")) ; return }
		}
		sr.rl.SendMessage([]byte("NACK"))
		return
	}
	sr.rl.SendMessage([]byte("ACK"))
}

func read_operation(sr *ServerRunnerInfo, preference_list []*server.Server, unprefered_list []*server.Server, client_sl *crdts.ShoppingList) {
	c := make(chan *crdts.ShoppingList)
	var sls []*crdts.ShoppingList

	number_responses := len(preference_list)
	for _, server := range preference_list {
		if server.GetPort() != sr.port {
			go SyncReadToReplicas(client_sl.Id, server, c, sr.ctx)
		} else {
			number_responses--
			own_sl := sr.cl.GetCart()[client_sl.Id]
			if own_sl != nil {
				sls = append(sls, own_sl)
			}
		}
	}

	for range number_responses {
		result := <-c
		if result != nil {
			sls = append(sls, result)
		}
	}

	if !checkQuorum(len(sls), R) {
		for _, server := range unprefered_list {
			if server.GetPort() != sr.port {
				go SyncReadToReplicas(client_sl.Id, server, c, sr.ctx)
				result := <-c
				if result != nil {
					sls = append(sls, result)
				}
			} else {
				if sr.cl.GetCart()[client_sl.Id] != nil {
					sls = append(sls, sr.cl.GetCart()[client_sl.Id])
				}
			}
			if checkQuorum(len(sls), R) {
				break
			}
		}
	}

	if len(sls) >= R {

		for _, other_sl := range sls {
			client_sl.Merge(other_sl)
		}
		for _, preferred := range preference_list {
			go SyncMergedRead(client_sl, preferred, sr.ctx)
		}
		if _, err := sr.rl.SendMessage(utils.Serialize(client_sl)); err != nil {
			log.Printf("Error sending message back to the client: %v", err)
		}
	} else {
		fmt.Printf("Read operation was unable to be achieve as read_quorum fell short with a value of %d\n", len(sls))
		if _, err := sr.rl.SendMessage([]byte("NACK")); err != nil {
			log.Printf("Error sending acknowledgment: %v", err)
		}
	}
}

func SyncWriteToReplicas(msg []byte, server *server.Server, ctx *zmq4.Context, c chan SyncResult) {
	req_temp, _ := ctx.NewSocket(zmq4.REQ)
	req_temp.SetRcvtimeo(2000 * time.Millisecond)

	port := server.GetPort()
	req_temp.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", port+2))

	if _, err := req_temp.SendMessage("write", msg); err != nil {
		c <- SyncResult{false, port}
	}
	response, err := req_temp.RecvMessage(0)
	if err != nil {
		c <- SyncResult{false, port}
	} else {
		if response[0] == "ACK" {
			fmt.Println("Received an ACK")
			c <- SyncResult{true, port}
		} else if response[0] == "NACK" {
			c <- SyncResult{false, port}
		}
	}
	req_temp.Close()
}

func SyncReadToReplicas(id string, server *server.Server, c chan *crdts.ShoppingList, ctx *zmq4.Context) {
	req_temp, err := ctx.NewSocket(zmq4.REQ)
	if err != nil {
		c <- nil
	}

	req_temp.SetRcvtimeo(2000 * time.Millisecond)
	req_temp.SetSndtimeo(2000 * time.Millisecond)

	port := server.GetPort()
	req_temp.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", port+2))

	if _, err := req_temp.SendMessage("read", []byte(id)); err != nil {
		c <- nil
	}
	response, err := req_temp.RecvMessageBytes(0)
	if err != nil {
		c <- nil
	} else {
		if string(response[0]) == "NACK" {
			c <- nil
		}else {
			response_cl, err := utils.Deserialize(response[0])
			if err != nil {
				fmt.Printf("Error deserailizing in SyncReadToReplicas: %v", err)
			}
			c <- response_cl
		}
	}
	req_temp.Close()
}

func SyncMergedRead(sl *crdts.ShoppingList, server *server.Server, ctx *zmq4.Context) {
	req_temp , err := ctx.NewSocket(zmq4.REQ)
	if err != nil { return }
	
	req_temp.SetRcvtimeo(2000 * time.Millisecond)
	req_temp.SetSndtimeo(2000 * time.Millisecond)

	port := server.GetPort()
	req_temp.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", port+2))

	if _, err := req_temp.SendMessage("write", utils.Serialize(sl)); err != nil {
		return
	}

	req_temp.RecvMessageBytes(0)
	req_temp.Close()
}

func checkQuorum(actual int, goal int) bool {
	return actual >= goal
}

func checkForHintedShoppingLists(sr *ServerRunnerInfo, ctx *zmq4.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		for _, sl := range sr.cl.GetCart() {
			if sl.Hint != -1 {
				fmt.Println("Send hint to port ", sl.Hint)
				req_temp, err := ctx.NewSocket(zmq4.REQ)
				if err != nil {
					fmt.Println("Error creating socket:", err)
					continue
				}

				req_temp.SetRcvtimeo(9000 * time.Millisecond)
				req_temp.SetSndtimeo(9000 * time.Millisecond)

				err = req_temp.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", sl.Hint+2))
				if err != nil {
					req_temp.Close()
					continue
				}

				if _, err := req_temp.SendMessage("writeBack", utils.Serialize(sl)); err != nil {
					req_temp.Close()
					continue
				}

				response, err := req_temp.RecvMessage(0)
				if err != nil {
					req_temp.Close()
					continue
				}

				if response[0] == "ACK" {
					sr.cl.GetDatabaseController().DeleteList(sl.Id)
					delete(sr.cl.GetCart(), sl.Id)
				}

				req_temp.Close()
			}
		}
	}
}
