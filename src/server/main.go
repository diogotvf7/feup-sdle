package main

func main() {
	// server := NewServer(3000)
	// server.Run()

	cc1 := NewCasualContext()
	cc2 := NewCasualContext()

	cc1.Next()
	cc1.Next()
	cc2.Next()

	cc1.Merge(cc2)

	cc1.Print()

	// cc1.Next()
	// cc2.Next()

	// cc2.Next()

	// cc1.Merge(cc2)

}
