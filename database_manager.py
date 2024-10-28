import sqlite3

sql_file_path = 'database/schema.sql'
db_file_path = 'database/schema.db'


# Create Operations
def createDatabase():
    with sqlite3.connect(db_file_path) as con:
        with open(sql_file_path, 'r') as sql_file:
            sql_script = sql_file.read()
        try:
            con.executescript(sql_script)
            print(f"Database created successfully at {db_file_path}")
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")

def createList(list_url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('INSERT INTO list (list_url) VALUES (?)', (list_url,))
        except sqlite3.IntegrityError:
            print(f"List with URL {list_url} already exists.")
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")

def addProduct(product_name, quantity, list_url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('INSERT INTO product (product_name, quantity, list_url) VALUES (?, ?, ?)', 
                        (product_name, quantity, list_url))
        except sqlite3.IntegrityError:
            print(f"Product '{product_name}' already exists in the list '{list_url}'.")
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")

# Read Operations
def readList(url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('SELECT * FROM list WHERE list_url = ?', (url,))
            results = cur.fetchall()
            return results
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")
            return []

def readProduct(product_name):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('SELECT * FROM product WHERE product_name = ?', (product_name,))
            results = cur.fetchall()
            return results
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")
            return []

def readListProducts(url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('SELECT * from product WHERE list_url = ?', (url,))
            results = cur.fetchall()
            return results
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")
            return []

# Delete Operations
def deleteProductFromList(product_name, url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('DELETE FROM product WHERE list_url = ? AND product_name = ?', (url, product_name))
            con.commit()
            if cur.rowcount == 0:
                print(f"No product found with name '{product_name}' in list '{url}'.")
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")

def deleteList(url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('DELETE FROM list WHERE list_url = ?', (url,))
            con.commit()
            if cur.rowcount == 0:
                print(f"No list found with URL '{url}'.")
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")

# Update Operations
def decrementProductQuantity(product_name, url):
    with sqlite3.connect(db_file_path) as con:
        cur = con.cursor()
        try:
            cur.execute('UPDATE product SET quantity = quantity - 1 WHERE product_name = ? AND list_url = ?', (product_name, url))
            con.commit()
            if cur.rowcount == 0:
                print(f"No product found with name '{product_name}' in list '{url}' to decrement.")
        except sqlite3.Error as e:
            print(f"An error occurred: {e}")


""" createDatabase()
createList('test')
addProduct('productA', 2, 'test')
readList('test')
readProduct('productA')
readListProducts('test')
decrementProductQuantity('productA', 'test')
deleteProductFromList('productA', 'test')
deleteList('test') """

