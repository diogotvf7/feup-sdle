import redis

class DatabaseController:
    def __init__(self, port):
        self.redis = redis.StrictRedis(host='localhost', port=6379, db=0, decode_responses=True)
        self.client_namespace = f"client:{port}:"
        print("Your namespace is: " + self.client_namespace)

    def create_list(self, list_url):
        list_key = self.client_namespace + f"list:{list_url}"
        self.redis.hset(list_key, "finished", int(False))
        self.redis.sadd(self.client_namespace + "lists", list_url)

    def add_product(self, list_url, product_name, quantity):
        list_key = self.client_namespace + f"list:{list_url}"
        product_key = list_key + f":product:{product_name}"
        self.redis.hset(product_key, "quantity", quantity)
        self.redis.sadd(list_key + ":product_list", product_name)

    def update_list_status(self, list_url, finished):
        list_key = self.client_namespace + f"list:{list_url}"
        self.redis.hset(list_key, "finished", int(finished))

    def get_products(self, list_url):
        list_key = self.client_namespace + f"list:{list_url}"
        product_names = self.redis.smembers(list_key + ":product_list")

        products_quantity = {}
        for name in product_names:
            product_key = list_key + f":product:{name}"
            quantity = self.redis.hget(product_key, "quantity")
            if quantity is not None:
                products_quantity[name] = int(quantity)
    
        return products_quantity

    def get_list_info(self, list_url):
        list_key = self.client_namespace + f"list:{list_url}"
        return self.redis.hgetall(list_key)

    def delete_product(self, list_url, product_name):
        list_key = self.client_namespace + f"list:{list_url}"
        product_key = list_key + f":product:{product_name}"
        self.redis.delete(product_key)
        self.redis.srem(list_key + ":product_list", product_name)

    def delete_list(self, list_url):
        list_key = self.client_namespace + f"list:{list_url}"
        product_names = self.redis.smembers(list_key + ":product_list")
        for product_name in product_names:
            self.delete_product(list_url, product_name)
        self.redis.delete(list_key)
        self.redis.srem(self.client_namespace + "lists", list_url)

    def update_product_quantity(self, list_url, product_name, quantity):
        list_key = self.client_namespace + f"list:{list_url}"
        product_names = self.redis.smembers(list_key + ":product_list")
        for name in product_names:
            if(name == product_name):
                product_key = list_key + f":product:{product_name}"
                self.redis.hset(product_key, "quantity", quantity)
                return True
        return False

    def get_all_lists(self):
        created_lists = self.redis.smembers(self.client_namespace + "lists")
        joined_lists = self.redis.smembers(self.client_namespace + "joined_lists")
        return created_lists.union(joined_lists)

    def join_list(self, list_url):
        self.redis.sadd(self.client_namespace + "joined_lists", list_url)

