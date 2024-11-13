package cli

import (
	"fmt"
	"sdle/src/client/database"
	"strconv"
	"strings"
)

type MyCli struct {
	dbController *database.DatabaseController
}

func NewMyCli(db *database.DatabaseController) *MyCli {
	return &MyCli{dbController: db}
}

func (cli *MyCli) DisplayError(msg string) {
	fmt.Println(msg)
}

func (cli *MyCli) ParseArgs(args string, expectedCount int) ([]string, bool) {
	parsedArgs := strings.Fields(args)
	if len(parsedArgs) < expectedCount {
		cli.DisplayError("Insufficient arguments provided.")
		return nil, false
	}
	return parsedArgs, true
}

func (cli *MyCli) CreateList(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 1)
	if ok {
		listURL := parsedArgs[0]
		if err := cli.dbController.AddList(listURL); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("List '%s' successfully created.\n", listURL)
		}
	}
}

func (cli *MyCli) JoinList(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 1)
	if ok {
		listURL := parsedArgs[0]
		if err := cli.dbController.AddList(listURL); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("Successfully joined list '%s'.\n", listURL)
		}
	}
}

func (cli *MyCli) GetMyLists(args string) {
	lists, err := cli.dbController.ReadLists()
	if err != nil {
		cli.DisplayError(err.Error())
	} else {
		fmt.Printf("Your lists: %v\n", lists)
	}
}

func (cli *MyCli) AddProduct(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 3)
	if ok {
		listURL, productName := parsedArgs[0], parsedArgs[1]
		quantity, err := strconv.Atoi(parsedArgs[2])
		if err != nil {
			cli.DisplayError("Invalid quantity.")
			return
		}
		if err := cli.dbController.AddProduct(listURL, productName, quantity); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("Product '%s' added to list '%s' with quantity %d.\n", productName, listURL, quantity)
		}
	}
}

func (cli *MyCli) UpdateListStatus(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 2)
	if ok {
		listURL := parsedArgs[0]
		finished, err := strconv.Atoi(parsedArgs[1])
		if err != nil || (finished != 0 && finished != 1) {
			cli.DisplayError("Status should be 0 or 1.")
			return
		}
		if err := cli.dbController.UpdateListStatus(listURL, finished == 1); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("List '%s' successfully updated.\n", listURL)
		}
	}
}

func (cli *MyCli) GetListInfo(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 1)
	if ok {
		listURL := parsedArgs[0]
		finished, err := cli.dbController.ReadListInfo(listURL)
		if err != nil {
			cli.DisplayError(err.Error())
			return
		}

		products, err := cli.dbController.ReadListProducts(listURL)
		if err != nil {
			cli.DisplayError(err.Error())
			return
		}

		finishedStatus := "False"
		if finished {
			finishedStatus = "True"
		}
		fmt.Printf("Information for list '%s':\nFinished: %s\nProducts: %v\n", listURL, finishedStatus, products)
	}
}

func (cli *MyCli) DeleteList(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 1)
	if ok {
		listURL := parsedArgs[0]
		if err := cli.dbController.DeleteList(listURL); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("List '%s' successfully deleted.\n", listURL)
		}
	}
}

func (cli *MyCli) DeleteProduct(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 2)
	if ok {
		listURL, productName := parsedArgs[0], parsedArgs[1]
		if err := cli.dbController.DeleteProduct(listURL, productName); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("Product '%s' successfully deleted from list '%s'.\n", productName, listURL)
		}
	}
}

func (cli *MyCli) SetProductQuantity(args string) {
	parsedArgs, ok := cli.ParseArgs(args, 3)
	if ok {
		listURL, productName := parsedArgs[0], parsedArgs[1]
		quantity, err := strconv.Atoi(parsedArgs[2])
		if err != nil {
			cli.DisplayError("Invalid quantity.")
			return
		}
		if err := cli.dbController.UpdateProductQuantity(listURL, productName, quantity); err != nil {
			cli.DisplayError(err.Error())
		} else {
			fmt.Printf("Product '%s' quantity updated to %d in list '%s'.\n", productName, quantity, listURL)
		}
	}
}

func (cli *MyCli) Quit() {
	fmt.Println("Exiting CLI.")
}

func (cli *MyCli) RunCommand(input string) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return
	}

	command, args := fields[0], strings.Join(fields[1:], " ")
	switch command {
	case "create_list":
		cli.CreateList(args)
	case "join_list":
		cli.JoinList(args)
	case "get_my_lists":
		cli.GetMyLists(args)
	case "add_product":
		cli.AddProduct(args)
	case "update_list_status":
		cli.UpdateListStatus(args)
	case "get_list_info":
		cli.GetListInfo(args)
	case "delete_list":
		cli.DeleteList(args)
	case "delete_product":
		cli.DeleteProduct(args)
	case "set_product_quantity":
		cli.SetProductQuantity(args)
	case "quit":
		cli.Quit()
	default:
		fmt.Println("Unknown command:", command)
	}
}
