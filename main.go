package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	file, err := os.Open(`C:\laragon\www\kost-tracker\storage\logs\laravel.log`)

	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	file.Seek(0, io.SeekEnd)

	for {
		line, err := reader.ReadString('\n')

		if err != nil {

			time.Sleep(500 * time.Millisecond)
			continue
		}

		fmt.Print(line)
	}
}
