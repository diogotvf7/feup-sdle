package server

import (
	"fmt"
	"sdle/src/crdts"
	"sdle/src/utils"
)

// func TestHashRing() {
// 	t := NewTest("HashRing")

// 	hr := NewHashRing(3000, 3, 1)

// 	s1 := NewServer(1, "url/1")
// 	s2 := NewServer(2, "url/2")
// 	s3 := NewServer(3, "url/3")
// 	s4 := NewServer(4, "url/4")
// 	s5 := NewServer(5, "url/5")

// 	hr.AddServer(s1)
// 	hr.AddServer(s2)
// 	hr.AddServer(s3)
// 	hr.AddServer(s4)
// 	hr.AddServer(s5)

// 	t.check(len(hr.SortedHashes) == 5)

// 	fmt.Println(hr.SortedHashes)
// }

func TestConfig() {
	t := NewTest("Config")

	config, err := utils.LoadConfig("../config.json")
	heper := []int{
		3000,
		3010,
		3020,
		3030,
	}

	t.check(err == nil)                        //1
	t.check(config != nil)                     //2
	t.check(len(config.ServerPorts) == 3)      //3
	t.check(config.ServerPorts[0] == heper[0]) //4
	t.check(config.ServerPorts[1] == heper[1]) //5
	t.check(config.ServerPorts[2] == heper[2]) //6
}

func TestFindClosest() {
	t := NewTest("findClosest")

	arr1 := []uint64{5, 10, 15, 20, 25, 30, 35, 40}
	closest1 := findClosest(arr1, 39)
	closest2 := findClosest(arr1, 6)

	arr2 := []uint64{1000, 1003, 1004, 1006, 1200}
	closest3 := findClosest(arr2, 1001)
	closest4 := findClosest(arr2, 1002)
	closest5 := findClosest(arr2, 1005)
	closest6 := findClosest(arr2, 200)

	t.check(closest1 == 6)
	t.check(closest2 == 0)
	t.check(closest3 == 0)
	t.check(closest4 == 0)
	t.check(closest5 == 2)
	t.check(closest6 == -1)
}

func printSeparator() {
	fmt.Println("\033[92m------------------------------------------------\033[39m")
}

func testCrdts() {
	awset1 := crdts.NewShoppingList("Server 1", "awset1")
	awset2 := crdts.NewShoppingList("Server 2", "awset2")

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
