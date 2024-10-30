import zmq
from database_controller import DatabaseController
import argparse


def main(port):
    # Create a local database for each client
    db_controller = DatabaseController(port)
    db_controller.create_database()



if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Start the Product Manager App with a specified port.")
    parser.add_argument("--port", type=int, default=5500, help="Port number to use for the app")
    args = parser.parse_args()

    main(args.port)
    