package main

import (
	"errors"
	"log"
	"ssasample/example/sample"
)

func main() {
	err := sample.Fetch(1)
	if err != nil {
		if errors.Is(err, sample.ErrNotFound) {
			log.Println("error not found")
		}
		log.Println("other error")
	}
}
