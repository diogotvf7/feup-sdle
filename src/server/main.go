package main

import (
	"fmt"
	"sdle/src/crdts"
)

func printSeparator() {
	fmt.Println("\033[92m------------------------------------------------\033[39m")
}

func main() {
	// server := NewServer(3000)
	// server.Run()

	awset1 := crdts.NewAWSet("Server 1")
	awset2 := crdts.NewAWSet("Server 2")

	awset1.Add("Beyblade Pegasus", 3)
	awset1.Add("Beyblade Aquarius", 1)
	awset1.Add("Beyblade Signos", 1)

	awset2.Add("Cartão SIM", 1)
	awset2.Add("Nokia 3100", 1)

	awset1.Merge(awset2)

	fmt.Println(awset1.String())
	printSeparator()

	awset1.Remove("Nokia 3100")

	awset2.Merge(awset1)

	fmt.Println(awset2.String())
	printSeparator()

	awset1.Add("Livro Chefe Lujbomir", 14)
	awset2.Remove("Livro Chefe Lujbomir")

	awset1.Merge(awset2)
	awset2.Merge(awset1)

	fmt.Println(awset1.String())
	printSeparator()

	awset1.Increment("Beyblade Pegasus", 1)
	awset1.Increment("Beyblade Pegasus", 1)
	awset1.Increment("Beyblade Pegasus", 1)
	awset1.Increment("Beyblade Pegasus", 1)

	awset2.Decrement("Beyblade Pegasus", 1)

	awset1.Merge(awset2)

	fmt.Println(awset1.String())
	printSeparator()

	awset1.Remove("Beyblade Pegasus")
	awset1.Remove("Livro Chefe Lujbomir")

	awset2.Merge(awset1)

	fmt.Println(awset2.String())
	printSeparator()
}
