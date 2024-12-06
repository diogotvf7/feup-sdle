package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sdle/src/client/view"
	"sdle/src/controller"
	"sdle/src/database"
	"sdle/src/utils"
	"strings"
	"time"

	"github.com/pebbe/zmq4"
)

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()

	config, err := utils.LoadConfig("../config.json", -1)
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
	socket.SetRcvtimeo(5000 * time.Millisecond) //TODO: Timeout to receive, probably need one for sending


	routerAddress := fmt.Sprintf("tcp://127.0.0.1:%d", config.RoutersPorts[0])
	err = socket.Connect(routerAddress)
	if err != nil {
		log.Fatalf("Failed to connect to ROUTER at %s: %v", routerAddress, err)
	}

	sqlFilePath := "../database/schema.sql"
	dbController, err := database.NewDatabaseController(*port, sqlFilePath, true)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	view, err := view.NewCLIView()
	if err != nil {
		os.Exit(1)
	}

	controller, err := controller.NewController(dbController, view, socket)
	if err != nil {
		os.Exit(1)
	}

	//TODO: Delete List ? What should be the behavior
	commands := map[string]string{
		"create_list":             "create_list <name>",
		"join_list":               "join_list <name>",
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
