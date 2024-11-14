package database

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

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
		dbFilePath = fmt.Sprintf("src/client/database/locals/database_%d.db", port)
	} else {
		dbFilePath = fmt.Sprintf("src/server/database/database_%d.db", port)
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

func (dc *DatabaseController) AddList(listURL string) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("INSERT INTO list (list_url, user_id) VALUES (?, ?)", listURL, dc.Port)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("list with URL %s already exists", listURL)
		}
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
}

func (dc *DatabaseController) AddProduct(listURL, productName string, quantity int) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("INSERT INTO product (product_name, quantity, list_url) VALUES (?, ?, ?)", productName, quantity, listURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("product '%s' already exists in the list '%s'", productName, listURL)
		}
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
}

func (dc *DatabaseController) ReadLists() ([]string, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query("SELECT list_url FROM list")
	if err != nil {
		return nil, fmt.Errorf("an error occurred: %w", err)
	}
	defer rows.Close()

	var lists []string
	for rows.Next() {
		var listURL string
		if err := rows.Scan(&listURL); err != nil {
			return nil, err
		}
		lists = append(lists, listURL)
	}
	return lists, nil
}

func (dc *DatabaseController) ReadListInfo(url string) (bool, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return false, err
	}
	defer db.Close()

	var finished bool
	err = db.QueryRow("SELECT finished FROM list WHERE list_url = ?", url).Scan(&finished)
	if err != nil {
		return false, fmt.Errorf("an error occurred: %w", err)
	}
	return finished, nil
}

func (dc *DatabaseController) ReadListProducts(url string) ([][2]interface{}, error) {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query("SELECT product_name, quantity FROM product WHERE list_url = ?", url)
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

func (dc *DatabaseController) DeleteProduct(url, productName string) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	res, err := db.Exec("DELETE FROM product WHERE list_url = ? AND product_name = ?", url, productName)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		fmt.Printf("No product found with name '%s' in list '%s'.\n", productName, url)
	}
	return nil
}

func (dc *DatabaseController) DeleteList(url string) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	res, err := db.Exec("DELETE FROM list WHERE list_url = ?", url)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		fmt.Printf("No list found with URL '%s'.\n", url)
	}
	return nil
}

func (dc *DatabaseController) UpdateProductQuantity(url, productName string, newQuantity int) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("UPDATE product SET quantity = ? WHERE list_url = ? AND product_name = ?", newQuantity, url, productName)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
}

func (dc *DatabaseController) UpdateListStatus(url string, status bool) error {
	db, err := sql.Open("sqlite3", dc.DbFilePath)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec("UPDATE list SET finished = ? WHERE list_url = ?", status, url)
	if err != nil {
		return fmt.Errorf("an error occurred: %w", err)
	}
	return nil
}
