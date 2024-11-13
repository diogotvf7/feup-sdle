package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"

	"github.com/redis/go-redis/v9"
)

/*
 *  Database operations
 *  1  . CreateList 				(listURL string)										+
 *  2  . AddProduct 				(listURL, productName string, quantity int)				+
 *  3  . JoinList 					(listURL string)										+
 *  4  . DeleteProduct				(listURL, productName string)							-
 *  5  . DeleteList					(listURL string)										-
 *  6  . GetProducts				(listURL string)										r
 *  7  . GetListInfo				(listURL string)										r
 *  8  . GetAllLists				()														r
 *  9  . UpdateProductQuantity		(listURL, productName string, quantity int)				w
 *  10 . UpdateListStatus			(listURL string, finished bool)							w
 */

type Database struct {
	client          *redis.Client
	clientNamespace string
	ctx             context.Context
}

func NewDatabase(port int) *Database {
	cmd := exec.Command("redis-server", "--port", fmt.Sprintf("%d", port))
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}

	log.Printf(" - Redis serviced opened at %s", fmt.Sprintf("localhost:%d", port))

	ctx := context.Background()
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("localhost:%d", port),
		Password: "",
		DB:       0,
	})

	_, err := client.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis on port %d: %v", port, err)
	}

	clientNamespace := fmt.Sprintf("client:%d:", port)

	return &Database{
		client:          client,
		clientNamespace: clientNamespace,
		ctx:             ctx,
	}
}

func (dc *Database) Close() {
	dc.client.Close()
}

func (dc *Database) CreateList(listURL string) {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	dc.client.HSet(dc.ctx, listKey, "finished", 0)
	dc.client.SAdd(dc.ctx, dc.clientNamespace+"lists", listURL)
}

func (dc *Database) AddProduct(listURL, productName string, quantity int) {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	productKey := listKey + fmt.Sprintf(":product:%s", productName)
	dc.client.HSet(dc.ctx, productKey, "quantity", quantity)
	dc.client.SAdd(dc.ctx, listKey+":product_list", productName)
}

func (dc *Database) UpdateListStatus(listURL string, finished bool) {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	dc.client.HSet(dc.ctx, listKey, "finished", finished)
}

func (dc *Database) GetProducts(listURL string) map[string]int {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	productNames := dc.client.SMembers(dc.ctx, listKey+":product_list").Val()

	productsQuantity := make(map[string]int)
	for _, name := range productNames {
		productKey := listKey + fmt.Sprintf(":product:%s", name)
		quantityStr := dc.client.HGet(dc.ctx, productKey, "quantity").Val()
		var quantity int
		fmt.Sscanf(quantityStr, "%d", &quantity)
		productsQuantity[name] = quantity
	}

	return productsQuantity
}

func (dc *Database) GetListInfo(listURL string) map[string]string {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	return dc.client.HGetAll(dc.ctx, listKey).Val()
}

func (dc *Database) DeleteProduct(listURL, productName string) {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	productKey := listKey + fmt.Sprintf(":product:%s", productName)
	dc.client.Del(dc.ctx, productKey)
	dc.client.SRem(dc.ctx, listKey+":product_list", productName)
}

func (dc *Database) DeleteList(listURL string) {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	productNames := dc.client.SMembers(dc.ctx, listKey+":product_list").Val()
	for _, productName := range productNames {
		dc.DeleteProduct(listURL, productName)
	}
	dc.client.Del(dc.ctx, listKey)
	dc.client.SRem(dc.ctx, dc.clientNamespace+"lists", listURL)
}

func (dc *Database) UpdateProductQuantity(listURL, productName string, quantity int) bool {
	listKey := dc.clientNamespace + fmt.Sprintf("list:%s", listURL)
	productNames := dc.client.SMembers(dc.ctx, listKey+":product_list").Val()
	for _, name := range productNames {
		if name == productName {
			productKey := listKey + fmt.Sprintf(":product:%s", productName)
			dc.client.HSet(dc.ctx, productKey, "quantity", quantity)
			return true
		}
	}
	return false
}

func (dc *Database) GetAllLists() []string {
	createdLists := dc.client.SMembers(dc.ctx, dc.clientNamespace+"lists").Val()
	joinedLists := dc.client.SMembers(dc.ctx, dc.clientNamespace+"joined_lists").Val()
	allLists := append(createdLists, joinedLists...)
	return allLists
}

func (dc *Database) JoinList(listURL string) {
	dc.client.SAdd(dc.ctx, dc.clientNamespace+"joined_lists", listURL)
}
