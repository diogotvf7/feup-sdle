import zmq
import datetime
import os


menu = """
Product DynaManager
1. Create List
2. Add Product
3. Read products
"""

def main():
    # Create a ZeroMQ context
    context = zmq.Context()

    # Create a REQ (Request) socket to communicate with the server
    socket = context.socket(zmq.REQ)
    socket.connect("tcp://localhost:3000")

    lists = []

    while True:
        os.system("clear")
        print(menu)
        choice = input("Enter choice: ")
        if choice == "1":
            list_name = input("Enter list name: ")
            lists.append(list_name)
            socket.send_string(f"+l {list_name}")
        elif choice == "2":
            list_name = input(f"""{lists}
Enter list name: """)
            name = input("Enter product name: ")
            quantity = input("Enter product quantity: ")
            socket.send_string(f"+p {list_name} {name} {quantity}")
        elif choice == "3":
            list_name = input(f"""{lists}
                              Enter list name: """)
            socket.send_string(f"rp {list_name}")
        else:
            print("Invalid choice")
            continue

        # Wait for the server's reply
        # message = socket.recv_string()
        # print(f"Client received: {message}")


if __name__ == "__main__":
    main()
