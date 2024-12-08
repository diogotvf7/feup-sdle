package database

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	"sdle/src/crdts"

	_ "github.com/mattn/go-sqlite3"
)

type DatabaseController struct {
	Port        int
	DbFilePath  string
	SqlFilePath string
}

func NewDatabaseController(port int, sqlFilePath string, isClient bool) (*DatabaseController, error) {
	var dbFilePath string

	if isClient {
		dbFilePath = fmt.Sprintf("../database/locals/database_%d.db", port)
	} else {
		dbFilePath = fmt.Sprintf("../../server/database/database_%d.db", port)
	}

	controller := &DatabaseController{
		Port:        port,
		DbFilePath:  dbFilePath,
		SqlFilePath: sqlFilePath,
	}

	err := controller.createDatabase()
	if err != nil {
		return nil, err
	}
	return controller, nil
}

//TODO: Function to join list

func (dc *DatabaseController) createDatabase() error {

	if _, err := os.Stat(dc.DbFilePath); os.IsNotExist(err) {
		db, err := sql.Open("sqlite3", dc.DbFilePath)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}
		defer db.Close()

		sqlScript, err := os.ReadFile(dc.SqlFilePath)
		if err != nil {
			return fmt.Errorf("failed to read SQL file: %w", err)
		}
		_, err = db.Exec(string(sqlScript))
		if err != nil {
			return fmt.Errorf("failed to execute SQL script: %w", err)
		}
		fmt.Printf("Database created successfully at %s\n", dc.DbFilePath)
	}
	return nil
}

func (dc *DatabaseController) ReadLists() ([][]string, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query("SELECT list_name, id FROM list")
	if err != nil {
		return nil, fmt.Errorf("an error occurred: %w", err)
	}
	defer rows.Close()

	var lists [][]string
	for rows.Next() {
		var listName string
		var id string
		if err := rows.Scan(&listName, &id); err != nil {
			return nil, err
		}
		lists = append(lists, []string{listName, id})
	}
	return lists, nil
}

func (dc *DatabaseController) ReadListInfo(name string) (bool, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return false, err
	}
	defer db.Close()

	var finished bool
	err = db.QueryRow("SELECT finished FROM list WHERE list_name = ?", name).Scan(&finished)
	if err != nil {
		return false, fmt.Errorf("an error occurred: %w", err)
	}
	return finished, nil
}

func (dc *DatabaseController) ReadListProducts(name string) ([][2]interface{}, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query("SELECT product_name, quantity FROM product WHERE list_name = ?", name)
	if err != nil {
		return nil, fmt.Errorf("an error occurred: %w", err)
	}
	defer rows.Close()

	var products [][2]interface{}
	for rows.Next() {
		var productName string
		var quantity int
		if err := rows.Scan(&productName, &quantity); err != nil {
			return nil, err
		}
		products = append(products, [2]interface{}{productName, quantity})
	}
	return products, nil
}

func (dc *DatabaseController) UpdateListInfo(shoppingList *crdts.ShoppingList) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	deleteQuery := `
	DELETE FROM product WHERE list_name = ? AND product_name NOT IN (?)
	`
	deleteStmt, err := db.Prepare(deleteQuery)
	if err != nil {
		return fmt.Errorf("failed to prepare delete statement: %v", err)
	}
	defer deleteStmt.Close()

	productNames := []string{}
	for _, item := range shoppingList.Elements() {
		productNames = append(productNames, item.Name)
	}
	if len(productNames) == 0 {
		_, err = deleteStmt.Exec(shoppingList.Name)
	} else {
		_, err = deleteStmt.Exec(shoppingList.Name, strings.Join(productNames, ","))
	}
	if err != nil {
		return fmt.Errorf("failed to delete removed products: %v", err)
	}

	productQuery := `
	INSERT or REPLACE INTO product (product_name, quantity, list_name) 
	VALUES (?, ?, ?)
	`
	stmt, err := db.Prepare(productQuery)
	if err != nil {
		return fmt.Errorf("failed to prepare product insert statement: %v", err)
	}
	defer stmt.Close()

	for _, item := range shoppingList.Elements() {
		quantity := item.Counter.Value()
		_, err = stmt.Exec(item.Name, quantity, shoppingList.Name)
		fmt.Printf("Exected %s with quantity %d on list %s", item.Name, quantity, shoppingList.Name)
		if err != nil {
			return fmt.Errorf("failed to insert product: %v", err)
		}
	}

	return nil
}

func (dc *DatabaseController) GetListId(listName string) (string, error){
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return "", err
	}
	defer db.Close()

	var id string
	err = db.QueryRow("SELECT id FROM list WHERE list_name = ?", listName).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("an error occurred: %w", err)
	}
	return id, nil
}

func (dc *DatabaseController) GetListNames() ([]string, error) {
    var listNames []string

    db, err := sql.Open("sqlite3", dc.DbFilePath)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }
    defer db.Close()

    rows, err := db.Query("SELECT list_name FROM list")
    if err != nil {
        return nil, fmt.Errorf("failed to query list names: %w", err)
    }
    defer rows.Close()

    for rows.Next() {
        var listName string
        if err := rows.Scan(&listName); err != nil {
            return nil, fmt.Errorf("failed to scan row: %w", err)
        }
        listNames = append(listNames, listName)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("error during row iteration: %w", err)
    }

    return listNames, nil
}



//TODO: Since list name is unique in the database it does not add a new list to the db. However the user should get feedback for this
func (dc *DatabaseController) AddList(listName string, listId string) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("INSERT INTO list (id, list_name, user_id) VALUES (?, ?, ?)", listId, listName, dc.Port)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
}

/* func (dc *DatabaseController) DeleteList(url string) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	res, err := db.Exec("DELETE FROM list WHERE list_name = ?", url)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		fmt.Printf("No list found with URL '%s'.\n", url)
	}
	return nil
} */

/* func (dc *DatabaseController) UpdateListStatus(url string, status bool) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("UPDATE list SET finished = ? WHERE list_name = ?", status, url)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
} */
