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
	subSoc       *zmq4.Socket
	rm           *router.RouterMngr
	userId       string
}

func NewController(db *database.DatabaseController, view *view.CLIView, soc *zmq4.Socket, subSoc *zmq4.Socket, rm *router.RouterMngr, userId string) (*Controller, error) {

	cart, err := createInitialCart(db)
	if err != nil {
		view.DisplayError(err)
	}

	return &Controller{
		dbController: db,
		view:         view,
		cart:         cart,
		soc:          soc,
		subSoc:       subSoc,
		rm:           rm,
		userId:       userId,
	}, nil
}

func (c *Controller) GetDbController() *database.DatabaseController {
	return c.dbController
}

func (c *Controller) GetCart() map[string]*crdts.ShoppingList {
	return c.cart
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

	listNames, err := c.dbController.ReadListNames()
	if err != nil {
		c.view.DisplayError(err)
	}

	for _, name := range listNames {
		if name == listName {
			c.view.DisplayMessage(fmt.Sprintf("Name %s already exists", listName))
			return
		}
	}

	sl := crdts.NewShoppingList(listName, c.userId)
	c.cart[sl.Id] = sl

	c.dbController.AddList(listName, sl)
	c.view.DisplayMessage(fmt.Sprintf("Shopping list '%s' created successfully\n", listName))
	c.view.DisplayMessage(fmt.Sprintf("The id for this shopping list is '%s' . Share it only with people who should have acess to this list\n", sl.Id))
	c.subSoc.SetSubscribe(sl.Id)

	c.processCloudUpdate(sl)
}

func (c *Controller) joinList(args string) {
	parsedArgs, err := utils.ParseArgs(args, 2)
	if err != nil {
		c.view.DisplayError(err)
		return
	}

	id := parsedArgs[0]
	listName := parsedArgs[1]

	listNames, err := c.dbController.ReadListNames()
	if err != nil {
		c.view.DisplayError(err)
	}

	for _, name := range listNames {
		if name == listName {
			c.view.DisplayMessage(fmt.Sprintf("Name %s already exists", listName))
			return
		}
	}

	sl := crdts.ImportShoppingList(listName, id, c.userId)
	c.cart[sl.Id] = sl

	c.dbController.AddList(listName, sl)
	c.view.DisplayMessage(fmt.Sprintf("Shopping list '%s' joined successfully", listName))
	c.subSoc.SetSubscribe(sl.Id)

	c.processCloudUpdate(sl)
}

func (c *Controller) getMyLists() {
	listNames, err := c.dbController.ReadListNames()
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

	c.processCloudUpdate(c.cart[id])

	c.view.DisplayMessage(fmt.Sprintf("Information for list '%s':\nProducts: %v\n", listName, products))
}

func (c *Controller) doesProductExist(product string, listName string) bool {
	products, _ := c.dbController.ReadListProducts(listName)

	for _, p := range products {
		if p[0] == product {
			fmt.Println(p[0])
			return true
		}
	}

	return false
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

	if c.doesProductExist(productName, listName) {
		c.view.DisplayMessage(fmt.Sprintf("Product %s already exists in list %s", productName, listName))
		return
	}

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil {
		c.view.DisplayError(err)
		return
	}
	c.cart[id].Add(productName, quantity)

	c.dbController.UpdateListInfo(listName, c.cart[id])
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

	if !c.doesProductExist(productName, listName) {
		c.view.DisplayMessage(fmt.Sprintf("Product %s doesn't exist in list %s", productName, listName))
		return
	}

	c.cart[id].Remove(productName)
	c.dbController.UpdateListInfo(listName, c.cart[id])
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

	if !c.doesProductExist(productName, listName) {
		c.view.DisplayMessage(fmt.Sprintf("Product %s doesn't exist in list %s", productName, listName))
		return
	}

	if isIncrement {
		c.cart[id].Increment(productName, quantity)
		c.dbController.UpdateListInfo(listName, c.cart[id])
		c.view.DisplayMessage(fmt.Sprintf("Product '%s' quantity incremented to %d in list '%s'.\n", productName, quantity, listName))
	} else {
		c.cart[id].Decrement(productName, quantity)
		c.dbController.UpdateListInfo(listName, c.cart[id])
		c.view.DisplayMessage(fmt.Sprintf("Product '%s' quantity decremented to %d in list '%s'.\n", productName, quantity, listName))
	}

	c.processCloudUpdate(c.cart[id])
}

func createInitialCart(db *database.DatabaseController) (map[string]*crdts.ShoppingList, error) {
	cart, err := db.ReadCart()

	if err != nil {
		return nil, err
	}
	return cart, nil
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

func (c *Controller) UpdateServerDatabase(shoppingList *crdts.ShoppingList) (*crdts.ShoppingList, error) {
	fmt.Println("RECEIVED SHOPPING LIST\n", shoppingList.String())
	var updatedList *crdts.ShoppingList

	if c.doesListExist(shoppingList.Id) {
		sl := c.cart[shoppingList.Id]
		fmt.Println("BEFORE MERGE\n", sl.String())

		sl.Merge(shoppingList)
		fmt.Println("AFTER MERGE\n", sl.String())

		c.dbController.UpdateListInfo(sl.Id, sl)
		updatedList = sl
	} else {
		c.cart[shoppingList.Id] = shoppingList
		c.dbController.AddList(shoppingList.Id, shoppingList)
		updatedList = shoppingList
	}

	return updatedList, nil
}

// Used for Clients
func (c *Controller) RunCommand(input string) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return
	}

	command, args := fields[0], strings.Join(fields[1:], " ")
	switch command {
	case "create_list":
		c.addList(args)
	case "join_list":
		c.joinList(args)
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
