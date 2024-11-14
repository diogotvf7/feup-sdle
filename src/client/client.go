package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"sdle/src/client/cli"
	"sdle/src/client/database"

	"github.com/manifoldco/promptui"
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

	sqlFilePath := "src/client/database/schema.sql"
	dbController, err := database.NewDatabaseController(*port, sqlFilePath, true)
	if err != nil {
		fmt.Println("Error initializing database:", err)
		os.Exit(1)
	}

	cli := cli.NewMyCli(dbController)
	fmt.Println("Welcome to ListManagerCLI. Type 'help' for available commands")

	commands := map[string]string{
		"create_list":          "create_list <name>",
		"join_list":            "join_list <name>",
		"get_my_lists":         "get_my_lists",
		"add_product":          "add_product <list_name> <product> <quantity>",
		"update_list_status":   "update_list_status <list_name> <0/1>",
		"get_list_info":        "get_list_info <list_name>",
		"delete_list":          "delete_list <list_name>",
		"delete_product":       "delete_product <list_name> <product_name>",
		"set_product_quantity": "set_product_quantity <list_name> <product_name> <quantity>",
		"quit":                 "Exit the CLI",
	}

	prompt := promptui.Prompt{
		Label: "ListMngr",
	}

	for {
		userInput, err := prompt.Run()
		if err != nil {
			if err.Error() == "interrupt" {
				fmt.Println("\nExiting...")
				break
			}
			fmt.Println("Error reading input:", err)
			break
		}

		userInput = strings.TrimSpace(userInput)
		if userInput == "quit" {
			break
		} else if userInput == "help" {
			fmt.Println("Available commands:")
			for cmd, desc := range commands {
				fmt.Printf("%s: %s\n", cmd, desc)
			}
		} else {
			cli.RunCommand(userInput)
		}
	}
}
