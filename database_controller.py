import sqlite3
import os

class DatabaseController:
    def __init__(self, port, sql_file_path='database/schema.sql'):
        self.port = port
        self.db_file_path = f'database/local/database_{port}.db'
        self.sql_file_path = sql_file_path

    # Create Operations
    def create_database(self):
        if not os.path.exists(self.db_file_path):
            with sqlite3.connect(self.db_file_path) as con:
                with open(self.sql_file_path, 'r') as sql_file:
                    sql_script = sql_file.read()
                try:
                    con.executescript(sql_script)
                    print(f"Database created successfully at {self.db_file_path}")
                except sqlite3.Error as e:
                    print(f"An error occurred: {e}")

    def create_list(self, list_url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('INSERT INTO list (list_url, list_owner) VALUES (?,?)', (list_url, self.port))
            except sqlite3.IntegrityError:
                print(f"List with URL {list_url} already exists.")
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")

    def add_product(self, list_url, quantity, product_name):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('INSERT INTO product (product_name, quantity, list_url) VALUES (?, ?, ?)', 
                            (product_name, quantity, list_url))
            except sqlite3.IntegrityError:
                print(f"Product '{product_name}' already exists in the list '{list_url}'.")
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")

    # Read Operations
    def read_list(self, url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT * FROM list WHERE list_url = ?', (url,))
                return cur.fetchall()
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")
                return []
        
    def read_lists(self):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT * FROM list')
                return cur.fetchall()
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")
                return []

    def read_product(self, product_name):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT * FROM product WHERE product_name = ?', (product_name,))
                return cur.fetchall()
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")
                return []

    def read_list_products(self, url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT product_name, quantity FROM product WHERE list_url = ?', (url,))
                return cur.fetchall()
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")
                return []

    # Delete Operations
    def delete_product_from_list(self, url, product_name):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('DELETE FROM product WHERE list_url = ? AND product_name = ?', (url, product_name))
                con.commit()
                if cur.rowcount == 0:
                    print(f"No product found with name '{product_name}' in list '{url}'.")
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")

    def delete_list(self, url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT list_owner FROM list WHERE list_url = ?', (url,))
                result = cur.fetchone()
                if result is None:
                    print(f"No list found with URL '{url}'.")
                    return
                list_owner = result[0]
                if list_owner != self.port:
                    print(f"You do not have permission to delete this list. Owner is '{list_owner}', not '{self.port}'.")
                    return
                cur.execute('DELETE FROM list WHERE list_url = ? AND list_owner = ?', (url, self.port))
                con.commit()
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")


    # Update Operations
    def update_product_quantity(self, url, product_name, new_quantity):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('UPDATE product SET quantity = ? WHERE product_name = ? AND list_url = ?', 
                            (new_quantity, product_name, url))
                con.commit()
                if cur.rowcount == 0:
                    print(f"No product found with name '{product_name}' in list '{url}' to update.")
            except sqlite3.Error as e:
                print(f"An error occurred: {e}")
