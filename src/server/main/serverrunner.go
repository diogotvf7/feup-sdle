package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	controller "sdle/src/controller/server"
	"sdle/src/crdts"
	"sdle/src/database"
	"sdle/src/server"
	. "sdle/src/utils"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pebbe/zmq4"
)

type SyncResult struct {
	Success bool
	Port    int
}

const (
	W      = 2
	R      = 2
	FANOUT = 3
)

func listen_to_nodes(cl *controller.ServerController) {
	sr := cl.GetSockets()
	for {
		msg, err := sr.RepSl.RecvMessageBytes(0)
		if err != nil {
			sr.RepSl.Send("NACK", 0)
			continue
		}

		operation := string(msg[0])
		if operation == "write" {
			sl, err := Deserialize(msg[1])
			if err != nil {
				sr.RepSl.Send("NACK", 0)
			}

			if _, err = cl.UpdateServerDatabase(sl); err != nil {
				sr.RepSl.Send("NACK", 0)
			}
			sr.RepSl.Send("ACK", 0)

		} else if operation == "read" {
			server_cl := cl.GetServerCart()[string(msg[1])]
			if server_cl != nil {
				sr.RepSl.SendMessage(Serialize(server_cl))
				msg, _ := sr.RepSl.RecvMessageBytes(0)
				new_sl, _ := Deserialize(msg[1])
				cl.GetServerCart()[new_sl.Id] = new_sl

			} else {
				sr.RepSl.SendMessage([]byte("NACK"))
			}

		} else if operation == "writeBack" {
			sl, err := Deserialize(msg[1])
			if err != nil {
				sr.RepSl.Send("NACK", 0)
			}
			sl.Hint = -1
			if _, err = cl.UpdateServerDatabase(sl); err != nil {
				sr.RepSl.Send("NACK", 0)
			}
			sr.RepSl.SendMessage("ACK")
			fmt.Println("ACK SENT")
		}
	}
}

func get_responsible_servers(msg []byte, hr *server.HashRing) ([]*server.Server, []*server.Server, *crdts.ShoppingList) {
	sl, err := Deserialize(msg)
	if err != nil {
		log.Fatalf("error deserializing : %v", err)
	}

	prefered_list, unprefered_list := hr.GetServersLists(sl)
	return prefered_list, unprefered_list, sl
}

func write_operation(cl *controller.ServerController, preference_list []*server.Server, unprefered_list []*server.Server, client_sl *crdts.ShoppingList) {
	c := make(chan SyncResult)
	write_quorum := 0
	var failed_ports []int

	number_responses := len(preference_list)
	sr := cl.GetSockets()

	for _, server := range preference_list {
		if server.Port != sr.Port {
			go sync_write_to_replicas(Serialize(client_sl), server, sr.Ctx, c)
		} else {
			number_responses--
			if _, err := cl.UpdateServerDatabase(client_sl); err != nil {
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

	if !check_quorum(write_quorum, W) {
		fmt.Println("Quorum not reached")
		for _, server := range unprefered_list {
			if server.Port != sr.Port {
				hint := failed_ports[0]
				new_hinted_sl := client_sl.NewHintedShoppingList(hint)
				go sync_write_to_replicas(Serialize(new_hinted_sl), server, sr.Ctx, c)

				result := <-c
				if result.Success {
					write_quorum++
					failed_ports = failed_ports[1:]
				}
			} else {
				hint := failed_ports[0]
				new_hinted_sl := client_sl.NewHintedShoppingList(hint)

				if _, err := cl.UpdateServerDatabase(new_hinted_sl); err == nil {
					write_quorum++
					failed_ports = failed_ports[1:]
				}
			}
			if check_quorum(write_quorum, W) {
				sr.Rl.SendMessage([]byte("ACK"))
				return
			}
		}
		sr.Rl.SendMessage([]byte("NACK"))
		return
	}
	sr.Rl.SendMessage([]byte("ACK"))
}

func read_operation(cl *controller.ServerController, preference_list []*server.Server, unprefered_list []*server.Server, client_sl *crdts.ShoppingList) {
	c := make(chan *crdts.ShoppingList)
	var sls []*crdts.ShoppingList
	sr := cl.GetSockets()

	number_responses := len(preference_list)
	for _, server := range preference_list {
		if server.Port != sr.Port {
			go sync_read_to_replicas(client_sl.Id, server, c, sr.Ctx)
		} else {
			number_responses--
			own_sl := cl.GetServerCart()[client_sl.Id]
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

	if !check_quorum(len(sls), R) {
		for _, server := range unprefered_list {
			if server.Port != sr.Port {
				go sync_read_to_replicas(client_sl.Id, server, c, sr.Ctx)
				result := <-c
				if result != nil {
					sls = append(sls, result)
				}
			} else {
				if cl.GetServerCart()[client_sl.Id] != nil {
					sls = append(sls, cl.GetServerCart()[client_sl.Id])
				}
			}
			if check_quorum(len(sls), R) {
				break
			}
		}
	}

	if len(sls) >= R {

		for _, other_sl := range sls {
			client_sl.Merge(other_sl)
		}
		for _, preferred := range preference_list {
			go sync_merged_read(client_sl, preferred, sr.Ctx)
		}
		if _, err := sr.Rl.SendMessage(Serialize(client_sl)); err != nil {
			log.Printf("Error sending message back to the client: %v", err)
		}
	} else {
		fmt.Printf("Read operation was unable to be achieve as read_quorum fell short with a value of %d\n", len(sls))
		if _, err := sr.Rl.SendMessage([]byte("NACK")); err != nil {
			log.Printf("Error sending acknowledgment: %v", err)
		}
	}
}

func sync_write_to_replicas(msg []byte, server *server.Server, ctx *zmq4.Context, c chan SyncResult) {
	req_temp, _ := ctx.NewSocket(zmq4.REQ)
	req_temp.SetRcvtimeo(2000 * time.Millisecond)

	port := server.Port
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

func sync_read_to_replicas(id string, server *server.Server, c chan *crdts.ShoppingList, ctx *zmq4.Context) {
	req_temp, err := ctx.NewSocket(zmq4.REQ)
	if err != nil {
		c <- nil
	}

	req_temp.SetRcvtimeo(2000 * time.Millisecond)
	req_temp.SetSndtimeo(2000 * time.Millisecond)

	port := server.Port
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
		} else {
			response_cl, err := Deserialize(response[0])
			if err != nil {
				fmt.Printf("Error deserailizing in SyncReadToReplicas: %v", err)
			}
			c <- response_cl
		}
	}
	req_temp.Close()
}

func sync_merged_read(sl *crdts.ShoppingList, server *server.Server, ctx *zmq4.Context) {
	req_temp, err := ctx.NewSocket(zmq4.REQ)
	if err != nil {
		return
	}

	req_temp.SetRcvtimeo(2000 * time.Millisecond)
	req_temp.SetSndtimeo(2000 * time.Millisecond)

	port := server.Port
	req_temp.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", port+2))

	if _, err := req_temp.SendMessage("write", Serialize(sl)); err != nil {
		return
	}

	req_temp.RecvMessageBytes(0)
	req_temp.Close()
}

func check_quorum(actual int, goal int) bool {
	return actual >= goal
}

func checkForHintedShoppingLists(cl *controller.ServerController, ctx *zmq4.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		for _, sl := range cl.GetServerCart() {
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

				if _, err := req_temp.SendMessage("writeBack", Serialize(sl)); err != nil {
					req_temp.Close()
					continue
				}

				response, err := req_temp.RecvMessage(0)
				if err != nil {
					req_temp.Close()
					continue
				}

				if response[0] == "ACK" {
					cl.GetServerDatabaseController().DeleteList(sl.Id)
					delete(cl.GetServerCart(), sl.Id)
				}

				req_temp.Close()
			}
		}
	}
}

func listen_to_router(cl *controller.ServerController) {
	for {
		LOG("Router", "Connection established")
		msg, err := cl.GetSockets().Rl.RecvMessageBytes(0)
		if err != nil {
			log.Fatalf("error listening: %v", err)
		}

		operation := string(msg[0])
		prefered_list, unprefered_list, client_sl := get_responsible_servers(msg[1], cl.GetOHashRing())
		fmt.Println("THE RESPONSIBLES FOR THIS SHIT ARE:")
		for _, s := range prefered_list {
			fmt.Println(s.Port)
		}

		if operation == "write" {
			write_operation(cl, prefered_list, unprefered_list, client_sl)
		} else if operation == "read" {
			read_operation(cl, prefered_list, unprefered_list, client_sl)
		}

	}
}

func send_gossip(cl *controller.ServerController) {
	// LOG("send_gossip", cl.GetOHashRing().String())
	res := make([]bool, FANOUT)
	var wg sync.WaitGroup
	for cl.IsInfected() {
		selected_servers := cl.GetOHashRing().SelectRandom(FANOUT)
		// LOG(fmt.Sprintf("Snd gossip : %d ➡️", cl.GetSockets().Port), fmt.Sprintf("%v", selected_servers))

		for i, s := range selected_servers {
			wg.Add(1)
			go func() {
				defer wg.Done()

				socket, _ := cl.GetSockets().Ctx.NewSocket(zmq4.REQ)
				defer socket.Close()
				socket.SetRcvtimeo(2 * time.Second)

				URL := fmt.Sprintf("tcp://127.0.0.1:%d", s.Port+GOSSIP_OFFSET)
				if err := socket.Connect(URL); err != nil {
					LOG("ERROR", fmt.Sprintf("1. Error connecting to %d: %v\n", s.Port+GOSSIP_OFFSET, err))

				}

				if _, err := socket.SendMessage(cl.GetOHashRing().Serialize()); err != nil {
					log.Fatalf("error sending message: %v", err)
				}

				msg, err := socket.RecvMessage(0)
				if err != nil {
					if !s.Up { // Didn't receive a response from a server that is already down
						res[i] = true
						return
					} else { // Didn't receive a response from a server that is supposed to be up
						LOG("ERROR", fmt.Sprintf("%v", err))
						cl.GetOHashRing().GetServer(s.URL).SetStatus(false)
						res[i] = false
						return
					}
				} else if string(msg[0]) == "ACK" { // Received an ACK
					cl.GetOHashRing().GetServer(s.URL).SetStatus(true)
					res[i] = true
				} else { // Received a message that is not an ACK, there are updates to the hash ring that need to be merged
					rhr, err := server.DeserializeHashRing(msg[0])
					if err != nil {
						log.Fatalf("error deserializing message: %v", err)
					}

					cl.SetReadyToRebalance() // Passar para detro do merge
					cl.LockHashRing()
					res[i] = cl.GetOHashRing().Merge(rhr)
					cl.UnlockHashRing()
				}
			}()
		}
		wg.Wait()

		// LOG(fmt.Sprintf("Snd gossip : %d ⬅️ ", cl.GetSockets().Port), fmt.Sprintf("%v", res))

		if AllTrue(res) {
			cl.SetInfected(false)
		}
	}
}

func listen_to_gossip(cl *controller.ServerController) {
	LOG("listen_to_gossip")
	for {
		msg, err := cl.GetSockets().Gossip.RecvMessage(0)
		if err != nil {
			log.Fatalf("error listening: %v", err)
		}

		rhr, err := server.DeserializeHashRing(msg[0])
		if err != nil {
			log.Fatalf("error deserializing message: %v", err)
		}

		cl.LockHashRing()
		var uptodate bool = cl.GetOHashRing().Merge(rhr)
		cl.UnlockHashRing()

		// LOG(fmt.Sprintf("Rcv gossip : %d ⬅️ %d", cl.GetSockets().Port, rhr.Owner), rhr.ToString())

		if uptodate {
			if _, err := cl.GetSockets().Gossip.SendMessage([]byte("ACK")); err != nil {
				log.Printf("Error sending ACK: %v", err)
			}
		} else {
			if _, err := cl.GetSockets().Gossip.SendMessage(cl.GetOHashRing().Serialize()); err != nil {
				log.Fatalf("error sending message: %v", err)
			}

			cl.SetReadyToRebalance() // Passar para detro do merge
			cl.SetInfected(true)
			go send_gossip(cl)
		}
	}
}

func cron_job(cl *controller.ServerController) {
	LOG("cron_job")
	for {
		now := time.Now()
		seconds := now.Second()

		if seconds%2 == 0 {
			cl.LockHashRing()
			LOG("Hashring", cl.GetOHashRing().String())
			cl.UnlockHashRing()
		}

		if seconds%10 == 0 {
			fmt.Print("\n\n")
			cl.SetInfected(true)
			go send_gossip(cl)
		}

		time.Sleep(1 * time.Second)
	}
}

func listen_to_rebalance(cl *controller.ServerController) {
	LOG("listen_to_rebalance")
	for {
		msg, err := cl.GetSockets().RR.RecvMessage(0)
		if err != nil {
			LOG("ERROR", fmt.Sprintf("Error receiving message: %v", err))
			return
		}

		routingID := msg[0]
		message := msg[1]

		sl, err := Deserialize([]byte(message))
		if err != nil {
			LOG("ERROR", fmt.Sprintf("Error deserializing message: %v", err))
			cl.GetSockets().RR.SendMessage(routingID, []byte("NACK"))
			continue
		}

		if _, err := cl.UpdateServerDatabase(sl); err != nil {
			LOG("ERROR", fmt.Sprintf("Error updating database: %v", err))
			cl.GetSockets().RR.SendMessage(routingID, []byte("NACK"))
		} else {
			LOG("Rebalance", fmt.Sprintf("Updated database with %s", sl.Id))
			cl.GetSockets().RR.SendMessage(routingID, []byte("ACK"))
		}
	}
}

func send_rebalance(cl *controller.ServerController, s *server.Server, sl *crdts.ShoppingList) bool {
	LOG("send_rebalance")
	if s.Port == cl.GetSockets().Port {
		return true
	}

	for _, server := range cl.GetOHashRing().Servers {
		dealer_socket := cl.GetSockets().RDS[server.Port]
		if server.Port == cl.GetSockets().Port || dealer_socket != nil {
			continue
		}

		dealer_socket, err := cl.GetSockets().Ctx.NewSocket(zmq4.DEALER)
		if err != nil {
			LOG("ERROR", fmt.Sprintf("Error creating socket: %v", err))
			return false
		}

		URL := GetURL(server.Port + REBALANCE_ROUTER_OFFSET)
		if err := dealer_socket.Connect(URL); err != nil {
			LOG("ERROR", fmt.Sprintf("2. Error connecting to %d: %v", server.Port+REBALANCE_ROUTER_OFFSET, err))
			return false
		}

		cl.LockSockets()
		cl.GetSockets().RDS[server.Port] = dealer_socket
		cl.UnlockSockets()
	}

	socket, ok := cl.GetSockets().RDS[s.Port]
	if !ok {
		LOG("ERROR", fmt.Sprintf("Error getting socket for %d", s.Port))
		return false
	}

	if _, err := socket.SendMessage(Serialize(sl)); err != nil {
		LOG("ERROR", fmt.Sprintf("Error sending message: %v", err))
		return false
	}

	msg, err := socket.RecvMessage(0)
	if err != nil {
		LOG("ERROR", fmt.Sprintf("Error receiving message: %v", err))
		return false
	}

	if msg[0] == "ACK" {
		LOG("Rebalance", "Received ACK")
		return true
	} else {
		LOG("Rebalance", "Received NACK")
		return false
	}
}

func rebalance(cl *controller.ServerController) {
	var wg sync.WaitGroup

	LOG("Rebalance", fmt.Sprintf("Rebalancing %d lists", len(cl.GetServerCart())))
	for _, list := range cl.GetServerCart() {
		prefered_list, _ := cl.GetUHashRing().GetServersLists(list)

		for _, s := range prefered_list {
			wg.Add(1)
			go func(s *server.Server) {
				defer wg.Done()
				LOG("Rebalance", fmt.Sprintf("Sending to %d", s.Port+REBALANCE_DEALER_OFFSET))

				if !send_rebalance(cl, s, list) {
					LOG("Rebalance", fmt.Sprintf("Failed to send to %d", s.Port+REBALANCE_DEALER_OFFSET))
				} else {
					LOG("Rebalance", fmt.Sprintf("Sent to %d with success", s.Port+REBALANCE_DEALER_OFFSET))
				}
			}(s)
		}
	}
	wg.Wait()

	LOG("DEBUG", cl.GetOHashRing().String())
	// cl.LockHashRing()
	// cl.GetOHashRing().GetOwner().RS = 2
	// cl.UnlockHashRing()
}

func request_state_confirmation(cl *controller.ServerController, s *server.Server, state int) bool {
	LOG("request_state_confirmation", fmt.Sprintf("Requesting state confirmation from %d", s.Port))
	socket, err := cl.GetSockets().Ctx.NewSocket(zmq4.REQ)
	if err != nil {
		LOG("ERROR", fmt.Sprintf("Error creating socket: %v", err))
		return false
	}
	defer socket.Close()

	URL := GetURL(s.Port + STATE_CONFIRM_OFFSET)
	if err := socket.Connect(URL); err != nil {
		LOG("ERROR", fmt.Sprintf("3. Error connecting to %d: %v", s.Port+STATE_CONFIRM_OFFSET, err))
		return false
	}

	message := fmt.Sprintf("%d", state)
	if _, err := socket.SendMessage(message); err != nil {
		LOG("ERROR", fmt.Sprintf("Error sending message: %v", err))
		return false
	}

	ack, err := socket.RecvMessage(0)
	if err != nil {
		LOG("ERROR", fmt.Sprintf("Error receiving message: %v", err))
		return false
	} else if ack[0] != "ACK" {
		LOG("ERROR", fmt.Sprintf("Received %s from %d", ack[0], s.Port))
		return false
	}

	LOG("request_state_confirmation", fmt.Sprintf("Received ACK from %d", s.Port))
	return true
}

func listen_to_state_confirmation(cl *controller.ServerController) {
	LOG("listen_to_state_confirmation")

	for {
		msg, err := cl.GetSockets().SC.RecvMessage(0)
		if err != nil {
			LOG("ERROR", fmt.Sprintf("Error receiving message: %v", err))
			continue
		}

		state, err := strconv.Atoi(msg[0])
		if err != nil {
			LOG("ERROR", fmt.Sprintf("Error converting message to int: %v", err))
			cl.GetSockets().SC.SendMessage("NACK")
			continue
		}

		cl.LockHashRing()
		if cl.GetOHashRing().ReadyStateQuorum(state) {
			// if cl.GetOHashRing().GetOwner().RS == state {
			cl.GetSockets().SC.SendMessage("ACK")
		} else {
			cl.GetSockets().SC.SendMessage("NACK")
		}
		cl.UnlockHashRing()
	}
}

func rebalance_state_machine(cl *controller.ServerController) {
	LOG("rebalance_state_machine")
	rebalance_state := 1
	max_retries := 5               // Maximum number of retries
	retry_delay := time.Second * 2 // Delay between retries

	for {
		switch rebalance_state {
		case 1:
			ack_quorum := int32(len(cl.GetOHashRing().Servers) - 1)

			// Retry logic for level 1
			for {
				ack_count := collect_acks(cl, ack_quorum, 1, max_retries, retry_delay)
				if ack_count >= ack_quorum {
					LOG("Rebalance", "Achieved ready state quorum : level 1")
					break
				}
				LOG("Rebalance", "Retrying for level 1 quorum")
			}

			rebalance(cl)
			rebalance_state = 2
			cl.LockHashRing()
			cl.GetOHashRing().GetOwner().RS = 2
			cl.UnlockHashRing()
		case 2:
			ack_quorum := int32(len(cl.GetOHashRing().Servers) - 1)

			// Retry logic for level 2
			for {
				ack_count := collect_acks(cl, ack_quorum, 2, max_retries, retry_delay)
				if ack_count >= ack_quorum {
					LOG("Rebalance", "Achieved ready state quorum : level 2")
					break
				}
				LOG("Rebalance", "Retrying for level 2 quorum")
			}

			cl.LockHashRing()
			cl.SynchHashRing()
			cl.UnlockHashRing()
			rebalance_state = 0
		default:
		}
	}
}

func collect_acks(cl *controller.ServerController, ack_quorum int32, state int, max_retries int, retry_delay time.Duration) int32 {
	var ack_count int32 = 0
	var wg sync.WaitGroup // WaitGroup to synchronize all goroutines

	for _, s := range cl.GetOHashRing().Servers {
		if s.Port != cl.GetSockets().Port {
			wg.Add(1) // Increment the WaitGroup counter

			// Launch a goroutine for each server
			go func(server *server.Server) {
				defer wg.Done() // Decrement the counter when the goroutine completes
				retries := 0

				for retries < max_retries {
					if request_state_confirmation(cl, server, state) {
						atomic.AddInt32(&ack_count, 1)
						return // Stop retrying if an ACK is received
					} else {
						LOG("Rebalance", fmt.Sprintf("NACK received from server %d, retrying...", server.Port))
						retries++
						time.Sleep(retry_delay)
					}
				}

				LOG("Rebalance", fmt.Sprintf("Max retries reached for server %d", server.Port))
			}(s)
		}
	}

	wg.Wait() // Wait for all goroutines to finish
	return atomic.LoadInt32(&ack_count)
}

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()
	fmt.Println(*port)

	sv := server.NewServer(*port, GetURL(*port))

	// Ports for inner communication between the servers
	var gossipAddr string = GetURL(*port + GOSSIP_OFFSET)
	var rebalanceRouterAddr string = GetURL(*port + REBALANCE_ROUTER_OFFSET)
	var stateConfirmationAddr string = GetURL(*port + STATE_CONFIRM_OFFSET)
	var repSlAddr string = GetURL(*port + SL_OUT_OFFSET)
	var pubAddr string = GetURL(*port + ROUTER_OUT_OFFSET)

	config, err := LoadConfig("../../config.json")
	if err != nil {
		log.Fatalf("Failed to read the config: %v", err)
		os.Exit(1)
	}
	hr := server.NewHashRing(sv, len(config.ServerPorts), 4)
	hr.AddServer(sv)
	for _, node := range config.ServerPorts {
		server := server.NewServer(node, GetURL(node))
		hr.AddServer(server)
	}

	context, _ := zmq4.NewContext()
	defer context.Term()

	gossip, _ := context.NewSocket(zmq4.REP)
	defer gossip.Close()

	rr, _ := context.NewSocket(zmq4.ROUTER)
	defer rr.Close()

	ss, _ := context.NewSocket(zmq4.REP)
	defer ss.Close()

	rl, _ := context.NewSocket(zmq4.REP)
	defer rl.Close()

	for _, router := range config.RoutersPorts {
		if err := rl.Connect(fmt.Sprintf("tcp://127.0.0.1:%d", router+1)); err != nil {
			fmt.Println("Error connecting to router:", err)
		}
	}

	repSl, _ := context.NewSocket(zmq4.REP)
	defer repSl.Close()

	pub, _ := context.NewSocket(zmq4.PUB)
	defer pub.Close()

	if err := gossip.Bind(gossipAddr); err != nil {
		fmt.Println("Error connecting:", err)
	}

	if err := rr.Bind(rebalanceRouterAddr); err != nil {
		fmt.Println("Error binding:", err)
	}

	if err := ss.Bind(stateConfirmationAddr); err != nil {
		fmt.Println("Error binding:", err)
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

	sr_info := controller.NewServerSockets(*port, context, gossip, rr, ss, rl, pub, hr, repSl)
	controller, err := controller.NewServerController(db, sr_info, hr)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	go listen_to_router(controller)
	go listen_to_nodes(controller)
	go checkForHintedShoppingLists(controller, context)
	go cron_job(controller)
	go listen_to_gossip(controller)
	go send_gossip(controller)
	go listen_to_rebalance(controller)
	go rebalance_state_machine(controller)
	go listen_to_state_confirmation(controller)

	select {}
}
