package main

import (
	"crypto/rand"
	"fmt"
	"time"
)

func main() {
	for {
		curr_time := time.Now().String()
		fmt.Println(curr_time + " " + randomString(16))
		time.Sleep(5 * time.Second)
	}
}

func randomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
