package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sdle/src/controller"
	"sdle/src/database"
	"sdle/src/router"
	"sdle/src/utils"
	"sdle/src/view"
	"strconv"
	"strings"
	"time"

	"github.com/pebbe/zmq4"
)

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()

	config, err := utils.LoadConfig("../config.json")
	if err != nil {
		log.Fatalf("Failed to read the config: %v", err)
		os.Exit(1)
	}

	context, err := zmq4.NewContext()
	if err != nil {
		log.Fatalf("Failed to create ZMQ context: %v", err)
	}
	defer context.Term()

	socket, err := context.NewSocket(zmq4.REQ)
	if err != nil {
		log.Fatalf("Failed to create DEALER socket: %v", err)
	}
	defer socket.Close()
	socket.SetRcvtimeo(5000 * time.Millisecond)

	sub, err := context.NewSocket(zmq4.SUB)
	if err != nil {
		log.Fatalf("Failed to create SUB socket: %v", err)
	}
	defer sub.Close()

	rm, err := router.NewRouterMngr(config.RoutersPorts, socket, 0)
	if err != nil {
		log.Println("Error connecting to router")
	}
	utils.MonitorHeartbeats(rm)

	rmSub, err := router.NewRouterMngr(config.RoutersPorts, sub, 3)
	if err != nil {
		log.Println("Error connecting to router on sub socket.")
	}
	utils.MonitorHeartbeats(rmSub)

	sqlFilePath := "../database/schema.sql"
	dbController, err := database.NewDatabaseController(*port, sqlFilePath, true)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	view, err := view.NewCLIView()
	if err != nil {
		os.Exit(1)
	}

	controller, err := controller.NewController(dbController, view, socket, sub, rm, strconv.Itoa(*port))
	if err != nil {
		os.Exit(1)
	}

	go listen_to_proxy(sub, controller)

	//TODO: Delete List ? What should be the behavior
	commands := map[string]string{
		"create_list":             "create_list <name>",
		"join_list":               "join_list <id> <name>",
		"get_my_lists":            "get_my_lists",
		"get_list_info":           "get_list_info <list_name>",
		"add_product":             "add_product <list_name> <product> <quantity>",
		"delete_product":          "delete_product <list_name> <product_name>",
		"increment_prod_quantity": "increment_prod_quantity <list_name> <product_name> <quantity>",
		"decrement_prod_quantity": "decrement_prod_quantity <list_name> <product_name> <quantity>",
		"quit":                    "Exit the CLI",
	}

	view.DisplayMessage("Welcome to ListManagerCLI. Type 'help' for available commands.")
	for {
		userInput, err := utils.GetUserInput("ListMngr")
		if err != nil {
			if err.Error() == "interrupt" {
				view.DisplayMessage("Exiting...")
				break
			}
			view.DisplayError(err)
			continue
		}

		userInput = strings.TrimSpace(userInput)
		if userInput == "help" {
			view.DisplayHelp(commands)
		} else if userInput == "quit" {
			break
		} else {
			controller.RunCommand(userInput)
		}
	}
}

func listen_to_proxy(sub *zmq4.Socket, c *controller.Controller) {
	for {
		msgParts, err := sub.RecvMessage(0)
		if err != nil {
			fmt.Printf("Error receiving message from server's PUB: %v\n", err)
			continue
		}

		topic := msgParts[0]
		sl, err := utils.Deserialize([]byte(msgParts[1]))

		dbController := c.GetDbController()
		cart := c.GetCart()

		dbController.UpdateListInfo(sl.Name, sl)
		cart[sl.Id] = sl

		fmt.Println("Topic:", topic)
		fmt.Println("shopping list:", sl)

	}
}
