package server

/*
 *  i  | Operation                | Arguments                                          |  Type  |  Code
 *  ---|--------------------------|----------------------------------------------------|--------|---------
 *  1  . CreateList 			  |	(listURL string)								   |	+	|   +l
 *  2  . AddProduct 			  |	(listURL, productName string, quantity int)		   |	+   |   +p
 *  3  . JoinList 				  |	(listURL string)								   |	+   |   jl
 *  4  . DeleteProduct			  |	(listURL, productName string)					   |	-   |   -p
 *  5  . DeleteList				  |	(listURL string)								   |	-   |   -l
 *  6  . GetProducts			  |	(listURL string)								   |	r   |   rp
 *  7  . GetListInfo			  |	(listURL string)								   |	r   |   rl
 *  8  . GetAllLists			  |	()												   |	r   |   ra
 *  9  . UpdateProductQuantity	  |	(listURL, productName string, quantity int)		   |	w   |   up
 *  10 . UpdateListStatus		  |	(listURL string, finished bool)					   |	w   |   ul
 */

// type Message struct {
// 	code        string
// 	URL         string
// 	productName string
// 	quantity    int
// 	finished    bool
// }

// func ConsumeMessage(database *Database, message string) {
// 	parts := strings.Fields(message)
// 	operation := parts[0]
// 	args := parts[1:]

// 	switch operation {
// 	case "+l": // CreateList
// 		listURL := args[0]

// 		log.Printf("- List created at: %s", listURL)
// 		database.CreateList(listURL)

// 	case "+p": // AddProduct
// 		listURL := args[0]
// 		productName := args[1]
// 		quantity, _ := strconv.Atoi(args[2])

// 		log.Printf(" - Added %dx%s to list '%s'", quantity, productName, listURL)
// 		database.AddProduct(listURL, productName, quantity)

// 	case "rp": // GetProducts
// 		listURL := args[0]

// 		products := database.GetProducts(listURL)
// 		log.Printf(` - Read products of '%s':`, listURL)
// 		log.Println(products)

// 	default:
// 		fmt.Println("Unknown operation:", operation)
// 	}
// }
