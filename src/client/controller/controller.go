package controller

import (
	"fmt"
	"sdle/src/client/view"
	"sdle/src/crdts"
	"sdle/src/database"
	"strconv"
	"strings"

	"github.com/manifoldco/promptui"
)

type CLIController struct {
	dbController *database.DatabaseController
	view         *view.CLIView
	cart         map[string]*crdts.ShoppingList
}

func NewCLIController(db *database.DatabaseController, view *view.CLIView) *CLIController {

	cart := make(map[string]*crdts.ShoppingList)

	err := createInitialCart(&cart, db, view)
	if err != nil {
		view.DisplayError(err)
	}

	return &CLIController{
		dbController: db,
		view:         view,
		cart:         cart,
	}
}

func (c *CLIController) GetUserInput(promptLabel string) (string, error) {
	prompt := promptui.Prompt{
		Label: promptLabel,
	}
	return prompt.Run()
}

func (c *CLIController) parseArgs(args string, expectedCount int) ([]string, error) {
	parsedArgs := strings.Fields(args)
	if len(parsedArgs) < expectedCount {
		return nil, fmt.Errorf("insufficient arguments provided")
	} else if len(parsedArgs) > expectedCount {
		return nil, fmt.Errorf("too many arguments provided")
	}
	return parsedArgs, nil
}

func (c *CLIController) doesListExist(listName string) bool {
	if _, exists := c.cart[listName]; exists {
		return true
	}
	return false
}

func (c *CLIController) addList(args string) {
	parsedArgs, err := c.parseArgs(args, 1)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listURL := parsedArgs[0]
	if c.doesListExist(listURL) {
		return
	}
	c.cart[listURL] = crdts.NewAWSet(listURL)
	c.dbController.AddList(listURL)
	c.view.DisplayMessage(fmt.Sprintf("Shopping list '%s' created successfully", listURL))
}

func (c *CLIController) getMyLists() {
	lists, err := c.dbController.ReadLists()
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.view.DisplayMessage(fmt.Sprintf("Your lists: %v\n", lists))
}

func (c *CLIController) getListInfo(args string) {
	parsedArgs, err := c.parseArgs(args, 1)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listURL := parsedArgs[0]
	if !c.doesListExist(listURL) {
		return
	}

	products, err := c.dbController.ReadListProducts(listURL)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	finishedStatus, err := c.dbController.ReadListInfo(listURL)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.view.DisplayMessage(fmt.Sprintf("Information for list '%s':\nFinished: %s\nProducts: %v\n", listURL, strconv.FormatBool(finishedStatus), products))
}

func (c *CLIController) addProduct(args string) {

	parsedArgs, err := c.parseArgs(args, 3)

	if err != nil {
		c.view.DisplayError(err)
		return
	}

	listURL := parsedArgs[0]

	if !c.doesListExist(listURL) {
		c.view.DisplayMessage(fmt.Sprintf("The list '%s' does not exist", listURL))
		return
	}

	productName := parsedArgs[1]
	quantityStr := parsedArgs[2]

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.cart[listURL].Add(productName, quantity)
	c.dbController.UpdateListInfo(c.cart[listURL])

	c.view.DisplayMessage(fmt.Sprintf("Product '%s' added to list '%s' with quantity %d.\n", productName, listURL, quantity))
}

func (c *CLIController) deleteProduct(args string) {
	parsedArgs, err := c.parseArgs(args, 2)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listURL := parsedArgs[0]
	if !c.doesListExist(listURL) {
		return
	}
	productName := parsedArgs[1]
	c.cart[listURL].Remove(productName)
	c.dbController.UpdateListInfo(c.cart[listURL])
	c.view.DisplayMessage(fmt.Sprintf("Product '%s' successfully deleted from list '%s'.\n", productName, listURL))
}

func (c *CLIController) changeProdQuantity(args string, isIncrement bool) {
	parsedArgs, err := c.parseArgs(args, 3)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listURL := parsedArgs[0]
	if !c.doesListExist(listURL) {
		return
	}
	productName := parsedArgs[1]
	quantityStr := parsedArgs[2]
	quantity, err := strconv.Atoi(quantityStr)
	if err != nil {
		c.view.DisplayError(err)
		return
	}

	if isIncrement {
		c.cart[listURL].Increment(productName, quantity)
		c.dbController.UpdateListInfo(c.cart[listURL])
		c.view.DisplayMessage(fmt.Sprintf("Product '%s' quantity incremented to %d in list '%s'.\n", productName, quantity, listURL))
	} else {
		c.cart[listURL].Decrement(productName, quantity)
		c.dbController.UpdateListInfo(c.cart[listURL])
		c.view.DisplayMessage(fmt.Sprintf("Product '%s' quantity decremented to %d in list '%s'.\n", productName, quantity, listURL))
	}
}

func createInitialCart(cart *map[string]*crdts.ShoppingList, db *database.DatabaseController, view *view.CLIView) error {
	userLists, err := db.ReadLists()
	if err != nil {
		view.DisplayError(err)
		return err
	}
	if len(userLists) > 0 {
		for _, list := range userLists {
			shoppingList := crdts.NewAWSet(list)
			products, err := db.ReadListProducts(list)
			if err != nil {
				view.DisplayError(err)
				return nil
			}
			for _, product := range products {
				productName, quantity := product[0].(string), product[1].(int)
				shoppingList.Add(productName, quantity)
			}
			(*cart)[list] = shoppingList
		}
	}
	return nil
}

// USED FOR CLIENTS
func (c *CLIController) RunCommand(input string) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return
	}

	command, args := fields[0], strings.Join(fields[1:], " ")
	switch command {
	case "create_list", "join_list":
		c.addList(args)
	case "get_my_lists":
		c.getMyLists()
	case "get_list_info":
		c.getListInfo(args)
	case "add_product":
		c.addProduct(args)
	case "delete_product":
		c.deleteProduct(args)
	case "increment_prod_quantity":
		c.changeProdQuantity(args, true)
	case "decrement_prod_quantity":
		c.changeProdQuantity(args, false)
	case "quit":
		c.view.DisplayMessage("Exiting CLI.")
	default:
		c.view.DisplayMessage(fmt.Sprintf("Unknown command: %s", command))
	}
}
