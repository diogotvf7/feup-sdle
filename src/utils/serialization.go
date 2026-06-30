package utils

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"sdle/src/crdts"
)

func Serialize(sl *crdts.ShoppingList) []byte {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	err := encoder.Encode(*sl)
	if err != nil {
		log.Fatalf("Failed to encode ShoppingList: %v", err)
	}

	return buffer.Bytes()
}

func Deserialize(msg []byte) (*crdts.ShoppingList, error) {
	shoppingList := &crdts.ShoppingList{}

	buffer := bytes.NewBuffer(msg)
	decoder := gob.NewDecoder(buffer)

	err := decoder.Decode(shoppingList)
	if err != nil {
		LOG("ERROR", fmt.Sprintf("Error deserializing: %v", err), " serialization.go:30")
		return nil, err
	}

	return shoppingList, nil
}
