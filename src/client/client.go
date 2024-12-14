package main

import (
	"flag"
	"log"
	"os"
	"sdle/src/controller/client"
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
		log.Fatalf("Failed to create Req socket: %v", err)
	}
	defer socket.Close()
	socket.SetRcvtimeo(5000 * time.Millisecond)
	socket.SetSndtimeo(5000 * time.Millisecond)

	background, err := context.NewSocket(zmq4.REQ)
	if err != nil {
		log.Fatalf("Failed to create Req socket: %v", err)
	}
	background.SetRcvtimeo(5000 * time.Millisecond)
	background.SetSndtimeo(5000 * time.Millisecond)

	rm, err := router.NewRouterMngr(config.RoutersPorts, socket, background, 0)
	if err != nil {
		log.Println("Error connecting to router")
	}
	utils.MonitorHeartbeats(rm)

	sqlFilePath := "../database/schema.sql"
	dbController, err := database.NewDatabaseController(*port, sqlFilePath, true)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	view, err := view.NewCLIView()
	if err != nil {
		os.Exit(1)
	}

	controller, err := controller.NewController(dbController, view, socket, background, rm, strconv.Itoa(*port), context)
	if err != nil {
		os.Exit(1)
	}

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

	go keep_data_updated(controller)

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

func keep_data_updated(c *controller.Controller) {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        cart := c.Cart
        dbController := c.GetDatabaseController()
        if len(cart) > 0 {
            for id, sl := range cart {
                new_sl := c.ProcessCloudRead(sl, true)
                if new_sl != nil {
                    cart[id] = new_sl
                    dbController.UpdateListInfo(sl.Name, new_sl)
                }
            }
        }
    }
}

