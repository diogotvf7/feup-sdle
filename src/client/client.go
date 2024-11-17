package main

import (
	"flag"
	"log"
	"os"
	"sdle/src/client/controller"
	"sdle/src/client/view"
	"sdle/src/database"
	"sdle/src/utils"
	"strings"

	"github.com/pebbe/zmq4"
)

func main() {
	port := flag.Int("port", 5500, "Port number to use for the app")
	flag.Parse()

	context, err := zmq4.NewContext()
	if err != nil {
		log.Fatalf("Failed to create ZMQ context: %v", err)
	}
	defer context.Term()

	sqlFilePath := "src/database/schema.sql"
	dbController, err := database.NewDatabaseController(*port, sqlFilePath, true)
	if err != nil {
		os.Exit(1)
	}

	view, err := view.NewCLIView()
	if err != nil {
		os.Exit(1)
	}

	controller, err := controller.NewCLIController(dbController, view)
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
