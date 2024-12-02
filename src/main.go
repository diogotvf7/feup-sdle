package main

import (
	"bufio"
	"fmt"
	"os"
	"sdle/src/server"
	"strconv"

	"github.com/pebbe/zmq4"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("1. Tests\n2. Run Server\n3. Run client\n")
	input, _ := reader.ReadString('\n')
	fmt.Println(input)

	switch input {
	case "1\n":
		server.TestFindClosest()
		server.TestHashRing()
		server.TestConfig()
	case "2\n":
		fmt.Print("Enter port number: ")
		input, _ := reader.ReadString('\n')
		port, err := strconv.Atoi(input[:len(input)-1])
		if err != nil {
			fmt.Println("Invalid port number: ", err)
			return
		}

		sr := server.NewServerRunner(port)
		sr.Run()

	case "3\n":
		context, _ := zmq4.NewContext()
		defer context.Term()

		out, err := context.NewSocket(zmq4.REQ)
		if err != nil {
			fmt.Println("Error creating socket: ", err)
			return
		}
		defer out.Close()

		out.Connect("tcp://127.0.0.1:3000")

		for input != "exit\n" {
			fmt.Print("Enter message: ")
			input, _ := reader.ReadString('\n')
			_, err := out.Send(input, 0)
			if err != nil {
				fmt.Println("Error sending message: ", err)
				continue
			}

			reply, err := out.Recv(0)
			if err != nil {
				fmt.Println("Error receiving reply: ", err)
			} else {
				fmt.Println("Server reply:", reply)
			}
		}
	}
}
