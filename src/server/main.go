package main

import "fmt"

func main() {
	// server := NewServer(3000)
	// server.Run()

	awset1 := NewAWSet("Server 1")
	awset2 := NewAWSet("Server 2")

	awset1.Add(LI{"Beyblade Pegasus", 3})
	awset1.Add(LI{"Beyblade Aquarius", 1})
	awset1.Add(LI{"Beyblade Signos", 1})

	awset2.Add(LI{"Cartão SIM", 1})
	awset2.Add(LI{"Nokia 3100", 1})

	awset1.Merge(awset2)

	fmt.Println(awset1.String())

	awset1.Remove("Nokia 3100")

	awset2.Merge(awset1)

	fmt.Println(awset2.String())

	awset1.Add(LI{"Livro Chefe Lujbomir", 14})
	awset2.Remove("Livro Chefe Lujbomir")

	awset1.Merge(awset2)
	awset2.Merge(awset1)

	fmt.Println(awset1.String())
}
