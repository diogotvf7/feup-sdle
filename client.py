import zmq
from database_controller import DatabaseController
from cli import MyCli
import argparse

def main(port):
    ##Create Local Database for each client
    db_controller = DatabaseController(port)
    cli = MyCli(db_controller)
    cli.cmdloop()

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Start the Product Manager App with a specified port.")
    parser.add_argument("--port", type=int, default=5500, help="Port number to use for the app")
    args = parser.parse_args()

    main(args.port)
