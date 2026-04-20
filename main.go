package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	var path string
	if len(os.Args) < 2 {
		path = "./README.txt"
	} else {
		path = os.Args[1]
	}
	f, err := os.Open(path)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	if len(os.Args) > 2 {
		off, err := strconv.Atoi(os.Args[2])
		if err == nil {
			_, err = f.Seek(int64(off), 0)
			if err != nil {
				fmt.Println("Error seeking:", err)
				return
			}
			if len(os.Args) > 3 {
				pk, err := strconv.Atoi(os.Args[3])
				if err == nil {
					reader.Reset(io.LimitReader(f, int64(pk)))
				}
				if err != nil {
					fmt.Println("Error converting peek size:", err)
					reader.Reset(f)
				}
			} else {
				reader.Reset(f)
			}
		}
		if err != nil {
			fmt.Println("Error converting offset:", err)
		}
	}
	b := make([]byte, 16)
	for {
		n, err := reader.Read(b)
		if n > 0 {
			fmt.Print(string(b[:n]))
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error reading file:", err)
			return
		}
	}
}
