package task1

import (
	"errors"
	"fmt"
	"log"
	"os"
)

func ReadFile(path string) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Panic Recovered: ", r)
			log.Printf("Panic : %v", r)
		}
	}()

	file, err := os.Open(path)
	if err != nil {
		return errors.New("failed to open file")
	}

	defer file.Close()
	fmt.Println("On Process Open and Reading File")

	content, err := os.ReadFile(path)
	if err != nil {
		panic("Cannot read this file")
	}

	fmt.Println(string(content))

	return nil
}
