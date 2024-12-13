package database

import (
	"database/sql"
	"fmt"
	"os"
	"sdle/src/crdts"
	"sdle/src/utils"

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
		dbFilePath = fmt.Sprintf("../../database/server/database_%d.db", port)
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

func (dc *DatabaseController) ReadCart() (map[string]*crdts.ShoppingList, error) {
    db, err := sql.Open("sqlite3", dc.DbFilePath)
    if err != nil {
        return nil, err
    }
    defer db.Close()

    rows, err := db.Query("SELECT key, value FROM Cart")
    if err != nil {
        return nil, fmt.Errorf("an error occurred: %w", err)
    }
    defer rows.Close()

    cart := make(map[string]*crdts.ShoppingList)

    for rows.Next() {
		var id string
        var value []byte
        if err := rows.Scan(&id, &value); err != nil {
            return nil, err
        }
        sl, err := utils.Deserialize(value)
        if err != nil {
            return nil, err
        }
        cart[sl.Id] = sl
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return cart, nil
}

func (dc *DatabaseController) AddList(key string, value *crdts.ShoppingList) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("INSERT INTO Cart (key, value) VALUES (?, ?)", key, utils.Serialize(value))
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
}

func (dc *DatabaseController) ReadListNames() ([]string, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
    if err != nil {
        return nil, err
    }
    defer db.Close()

    rows, err := db.Query("SELECT key FROM Cart")
    if err != nil {
        return nil, fmt.Errorf("an error occurred: %w", err)
    }
    defer rows.Close()

    var listNames []string
    for rows.Next() {
        var key string
        if err := rows.Scan(&key); err != nil {
            return nil, err
        }
		listNames = append(listNames, key)
	}
    if err := rows.Err(); err != nil {
        return nil, err
    }

    return listNames, nil

}

func (dc *DatabaseController) ReadListProducts(key string) ([][2]interface{}, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var value []byte
	err = db.QueryRow("SELECT value FROM Cart WHERE key = ?", key).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no entry found for key: %s", key)
		}
		return nil, fmt.Errorf("failed to retrieve data: %w", err)
	}

	sl, err := utils.Deserialize(value)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve data: %w", err)
	}

	var products [][2]interface{}
	for _, node := range sl.Elements() {
		product := [2]interface{}{node.Name, node.Counter.Value()}
		products = append(products, product)
	}	

	return products, nil
}

func (dc *DatabaseController) UpdateListInfo(key string , shoppingList *crdts.ShoppingList) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	/* fmt.Println()
	fmt.Println(shoppingList.String()) */

	value := utils.Serialize(shoppingList)
	if _, err = db.Exec("INSERT or REPLACE INTO Cart (key, value) VALUES (?, ?)", key, value) ; err != nil {
		return err
	}
	return nil
}

func (dc *DatabaseController) DeleteList(key string) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("DELETE FROM Cart WHERE key = ?", key)
	if err != nil {
		return err
	}
	return nil
}


func (dc *DatabaseController) GetListId(key string) (string, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return "", err
	}
	defer db.Close()

	var value []byte
	err = db.QueryRow("SELECT value FROM Cart WHERE key = ?", key).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no entry found for key: %s", key)
		}
		return "", fmt.Errorf("failed to retrieve data: %w", err)
	}

	sl, err := utils.Deserialize(value)
	if err != nil {
		return "", fmt.Errorf("failed to deserialize data: %w", err)
	}

	return sl.Id, nil
}

