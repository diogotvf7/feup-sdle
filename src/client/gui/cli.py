import cmd

class MyCli(cmd.Cmd):
    prompt = 'ListMngr>> '
    intro = 'Welcome to ListManagerCLI. Type "help" for available commands.'

    def __init__(self, db):
        super().__init__()
        self.db_controller = db

    def _display_error(self, msg="Oops, something went wrong."):
        """Helper method for consistent error display."""
        print(msg)

    def _parse_args(self, args, expected_count):
        """Parse and validate the argument count."""
        parsed_args = args.split()
        if len(parsed_args) < expected_count:
            self._display_error("Insufficient arguments provided.")
            return None
        return parsed_args

    ##CHECKED
    def do_create_list(self, args):
        """Create a new list. Usage: create_list <list_url>"""
        parsed_args = self._parse_args(args, 1)
        if parsed_args:
            list_url = parsed_args[0]
            try:
                self.db_controller.add_list(list_url)
                print(f"List '{list_url}' successfully created.")
            except Exception as e:
                self._display_error(str(e))

    def do_join_list(self, args):
        """Join a list. Usage: join_list <list_url>"""
        parsed_args = self._parse_args(args, 1)
        if parsed_args:
            list_url = parsed_args[0]
            try:
                self.db_controller.add_list(list_url)
                print(f"Successfully joined list '{list_url}'.")
            except Exception as e:
                self._display_error(str(e))

    def do_get_my_lists(self, _):
        """Retrieve all lists you've created or joined."""
        try:
            lists = self.db_controller.read_lists()
            print("Your lists:", lists)
        except Exception as e:
            self._display_error(str(e))

    def do_add_product(self, args):
        """Add a product to a specific list. Usage: add_product <list_url> <product_name> <quantity>"""
        parsed_args = self._parse_args(args, 3)
        if parsed_args:
            list_url, product_name, quantity = parsed_args
            try:
                self.db_controller.add_product(list_url, product_name, quantity)
                print(f"Product '{product_name}' added to list '{list_url}' with quantity {quantity}.")
            except Exception as e:
                self._display_error(str(e))

    def do_update_list_status(self, args):
        """Update list status. Usage: update_list_status <list_url> <0/1> (0 if not finished)"""
        parsed_args = self._parse_args(args, 2)
        if parsed_args:
            list_url, finished = parsed_args
            try:
                finished = bool(int(finished))  # Convert to boolean
                self.db_controller.update_list_status(list_url, finished)
                print(f"List '{list_url}' successfully updated.")
            except ValueError:
                self._display_error("Status should be 0 or 1.")
            except Exception as e:
                self._display_error(str(e))

    def do_get_list_info(self, args):
        """Get products from a list. Usage: get_list_products <list_url>"""
        parsed_args = self._parse_args(args, 1)
        if parsed_args:
            list_url = parsed_args[0]
            try:
                list_info = "False" if self.db_controller.read_list_info(list_url) == 0 else "True"
                products = self.db_controller.read_list_products(list_url)
                print(f"Information from list '{list_url}':\nFinished: {list_info}\n{products}")
            except Exception as e:
                self._display_error(str(e))

    def do_delete_list(self, args):
        """Delete a list. Usage: delete_list <list_url>"""
        parsed_args = self._parse_args(args, 1)
        if parsed_args:
            list_url = parsed_args[0]
            try:
                self.db_controller.delete_list(list_url)
                print(f"List '{list_url}' successfully deleted.")
            except Exception as e:
                self._display_error(str(e))
        
    def do_delete_product(self, args):
        """Delete a product from a list. Usage delete_product <list_url> <product_name>"""
        parsed_args = self._parse_args(args, 2)
        if parsed_args:
            list_url = parsed_args[0]
            product_name = parsed_args[1]
            try:
                self.db_controller.delete_product(list_url, product_name)
                print(f"Product '{product_name}' successfully deleted from list '{list_url}'")
            except Exception as e:
                self._display_error(str(e))


    def do_set_product_quantity(self, args):
        """Update a product from a list. Usage set_product_quantity <list_url> <product_name> <quantity>"""
        parsed_args = self._parse_args(args, 3)
        if parsed_args:
            list_url = parsed_args[0]
            product_name = parsed_args[1]
            quantity = parsed_args[2]
            try:
                if(self.db_controller.update_product_quantity(str(list_url), str(product_name), int(quantity))):
                    print(f"Product '{product_name}' successfully updated from list '{list_url}' to quantity '{quantity}")
                else:
                    self._display_error("Product not found in the list provided")
            except Exception as e:
                self._display_error(str(e))
                
    def do_quit(self, _):
        """Exit the CLI."""
        return True

    def postcmd(self, stop, _):
        print()  # Add a newline after each command for readability
        return stop
