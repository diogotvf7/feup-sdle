import sqlite3
import os

class DatabaseController:
    def __init__(self, port, sql_file_path='src/client/database/schema.sql'):
        self.port = port
        self.db_file_path = f'src/client/database/locals/database_{port}.db'
        self.sql_file_path = sql_file_path
        self.create_database()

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
                    raise Exception(f"An error occurred: {e}") from e

    def add_list(self, list_url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('INSERT INTO list (list_url, user_id) VALUES (?, ?)', (list_url, self.port))
            except sqlite3.IntegrityError as e :
                raise Exception(f"List with URL {list_url} already exists.") from e
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e


    def add_product(self, list_url, product_name, quantity):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('INSERT INTO product (product_name, quantity, list_url) VALUES (?, ?, ?)', 
                            (product_name, quantity, list_url))
            except sqlite3.IntegrityError as e:
                raise Exception(f"Product '{product_name}' already exists in the list '{list_url}'.") from e
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e

    # Read Operations      
    # CHECKED  
    def read_lists(self):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT list_url FROM list')
                lists = cur.fetchall()
                return [item[0] for item in lists]
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e

    def read_list_info(self, url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT finished FROM list WHERE list_url = ?', (url,))
                return cur.fetchone()[0]
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e


    def read_list_products(self, url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT product_name, quantity FROM product WHERE list_url = ?', (url,))
                return cur.fetchall()
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e

    # Delete Operations
    def delete_product(self, url, product_name):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('DELETE FROM product WHERE list_url = ? AND product_name = ?', (url, product_name))
                con.commit()
                if cur.rowcount == 0:
                    print(f"No product found with name '{product_name}' in list '{url}'.")
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e
    # CHECKED
    def delete_list(self, url):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('SELECT * FROM list WHERE list_url = ?', (url,))
                result = cur.fetchone()
                if result is None:
                    print(f"No list found with URL '{url}'.")
                    return
                cur.execute('DELETE FROM list WHERE list_url = ?', (url,))
                con.commit()
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e


    # Update Operations
    def update_product_quantity(self, url, product_name, new_quantity):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:

                # Attempt to update the product
                cur.execute('UPDATE product SET quantity = ? WHERE list_url = ? AND product_name = ?',
                            (new_quantity,url, product_name))

                con.commit()
                return True
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e
            
    def update_list_status(self, url, status):
        with sqlite3.connect(self.db_file_path) as con:
            cur = con.cursor()
            try:
                cur.execute('UPDATE list SET finished = ? where list_url = ?', (status, url))
            except sqlite3.Error as e:
                raise Exception(f"An error occurred: {e}") from e
