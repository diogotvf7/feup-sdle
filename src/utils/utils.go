package utils

import "fmt"

func AllTrue(arr []bool) bool {
	for _, v := range arr {
		if !v {
			return false
		}
	}
	return true
}

func GetURL(port int) string {
	return fmt.Sprintf("tcp://127.0.0.1:%d", port)
}
