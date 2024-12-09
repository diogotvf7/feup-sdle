package controller

import (
	"fmt"
	"sdle/src/crdts"
	"sdle/src/database"
	"sdle/src/router"
	"sdle/src/utils"
	"sdle/src/view"
	"strconv"
	"strings"

	"github.com/pebbe/zmq4"
)

type Controller struct {
	dbController *database.DatabaseController
	view         *view.CLIView
	cart         map[string]*crdts.ShoppingList
	soc          *zmq4.Socket
	rm           *router.RouterMngr
}

func NewController(db *database.DatabaseController, view *view.CLIView, soc *zmq4.Socket, rm *router.RouterMngr) (*Controller, error) {

	cart := make(map[string]*crdts.ShoppingList)

	if err := createInitialCart(&cart, db); err != nil {
		view.DisplayError(err)
	}

	return &Controller{
		dbController: db,
		view:         view,
		cart:         cart,
		soc:          soc,
		rm:           rm,
	}, nil
}

func (c *Controller) doesListExist(id string) bool {
	if _, exists := c.cart[id]; exists {
		return true
	}
	return false
}

func (c *Controller) addList(args string) {
	parsedArgs, err := utils.ParseArgs(args, 1)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listName := parsedArgs[0]

	listNames, err := c.dbController.GetListNames()
	if err != nil {
		c.view.DisplayError(err)
	}

	for _, name := range listNames {
		if name == listName {
			c.view.DisplayMessage(fmt.Sprintf("Name %s already exists", listName))
			return
		}
	}

	sl := crdts.NewAWSet(listName)
	c.cart[sl.Id] = sl

	c.dbController.AddList(listName, sl.Id)
	c.view.DisplayMessage(fmt.Sprintf("Shopping list '%s' created successfully", listName))

	c.processCloudUpdate(c.cart[sl.Id])
}

func (c *Controller) getMyLists() {
	lists, err := c.dbController.ReadLists()
	var listNames []string
	for _, list := range lists {
		listNames = append(listNames, list[0])
	}

	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.view.DisplayMessage(fmt.Sprintf("Your lists: %v\n", listNames))
}

func (c *Controller) getListInfo(args string) {
	parsedArgs, err := utils.ParseArgs(args, 1)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listName := parsedArgs[0]
	id, _ := c.dbController.GetListId(listName)

	if !c.doesListExist(id) {
		return
	}

	products, err := c.dbController.ReadListProducts(listName)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	finishedStatus, err := c.dbController.ReadListInfo(listName)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.view.DisplayMessage(fmt.Sprintf("Information for list '%s':\nFinished: %s\nProducts: %v\n", listName, strconv.FormatBool(finishedStatus), products))
}

func (c *Controller) addProduct(args string) {

	parsedArgs, err := utils.ParseArgs(args, 3)

	if err != nil {
		c.view.DisplayError(err)
		return
	}

	listName := parsedArgs[0]
	id, _ := c.dbController.GetListId(listName)

	if !c.doesListExist(id) {
		c.view.DisplayMessage(fmt.Sprintf("The list '%s' does not exist", listName))
		return
	}

	productName := parsedArgs[1]
	quantityStr := parsedArgs[2]

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.cart[id].Add(productName, quantity)
	c.dbController.UpdateListInfo(c.cart[id])
	c.view.DisplayMessage(fmt.Sprintf("Product '%s' added to list '%s' with quantity %d.\n", productName, listName, quantity))

	c.processCloudUpdate(c.cart[id])
}

func (c *Controller) deleteProduct(args string) {
	parsedArgs, err := utils.ParseArgs(args, 2)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listName := parsedArgs[0]
	id, _ := c.dbController.GetListId(listName)

	if !c.doesListExist(id) {
		return
	}

	productName := parsedArgs[1]
	c.cart[id].Remove(productName)
	c.dbController.UpdateListInfo(c.cart[id])
	c.view.DisplayMessage(fmt.Sprintf("Product '%s' successfully deleted from list '%s'.\n", productName, listName))

	c.processCloudUpdate(c.cart[id])
}

func (c *Controller) changeProdQuantity(args string, isIncrement bool) {
	parsedArgs, err := utils.ParseArgs(args, 3)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	listName := parsedArgs[0]
	id, _ := c.dbController.GetListId(listName)

	if !c.doesListExist(id) {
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
		c.cart[id].Increment(productName, quantity)
		c.dbController.UpdateListInfo(c.cart[id])
		c.view.DisplayMessage(fmt.Sprintf("Product '%s' quantity incremented to %d in list '%s'.\n", productName, quantity, listName))
	} else {
		c.cart[id].Decrement(productName, quantity)
		c.dbController.UpdateListInfo(c.cart[id])
		c.view.DisplayMessage(fmt.Sprintf("Product '%s' quantity decremented to %d in list '%s'.\n", productName, quantity, listName))
	}

	c.processCloudUpdate(c.cart[id])
}

func createInitialCart(cart *map[string]*crdts.ShoppingList, db *database.DatabaseController) error {
	userLists, err := db.ReadLists()
	if err != nil {
		return err
	}
	if len(userLists) > 0 {
		for _, list := range userLists {
			shoppingList := crdts.NewAwSetWithId(list[0], list[1])
			products, err := db.ReadListProducts(list[0])
			if err != nil {
				return nil
			}
			for _, product := range products {
				productName, quantity := product[0].(string), product[1].(int)
				shoppingList.Add(productName, quantity)
			}
			(*cart)[list[1]] = shoppingList
		}
	}
	return nil
}

func (c *Controller) processCloudUpdate(sl *crdts.ShoppingList) {
	if c.rm.IsOnline() {
		if err := c.send2Server(sl); err != nil {
			c.view.DisplayError(err)
			c.view.DisplayMessage("Change was still made locally")
		} else {
			c.view.DisplayMessage("Server updated")
		}
	} else {
		c.view.DisplayMessage("Server not available. Change only made locally")
	}
}

func (c *Controller) send2Server(shoppingList *crdts.ShoppingList) error {
	if c.soc == nil {
		return fmt.Errorf("socket is not initialized")
	}
	if _, err := c.soc.SendBytes(utils.Serialize(shoppingList), 0); err != nil {
		return fmt.Errorf("failed sending the data to the socket: %w", err)
	}
	if _, err := c.soc.RecvMessage(0); err != nil {
		return fmt.Errorf("timeout to receive response from the server: %w", err)
	}
	return nil
}

func (c *Controller) UpdateServer(shoppingList *crdts.ShoppingList) error {

	fmt.Println("RECEIVED SHOPPING LIST\n", shoppingList.String())
	if c.doesListExist(shoppingList.Id) {
		sl := c.cart[shoppingList.Id]
		fmt.Println("BEFORE MERGE\n", sl.String())

		if sl == nil {
			return fmt.Errorf("shoppingList with id %s exists in cart but is nil", shoppingList.Id)
		}

		sl.Merge(shoppingList)

		fmt.Println("AFTER MERGE\n", sl.String())
		c.dbController.UpdateListInfo(sl)
	} else {
		c.cart[shoppingList.Id] = shoppingList
		c.dbController.AddList(shoppingList.Name, shoppingList.Id)
	}

	return nil
}

// Used for Clients
func (c *Controller) RunCommand(input string) {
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
