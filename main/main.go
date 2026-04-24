package main

import (
	"bufio"
	"flag"
	"fmt"
	math "go-cli-tools/math_utils"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type WordStats struct {
	Word  string
	Count int
}

func main() {
	wc := flag.Bool("wc", false, "Word count")
	flag.Parse()
	var path string
	if *wc {
		if len(flag.Args()) >= 1 {
			path = flag.Args()[0]
		} else {
			path = "./README.txt"
		}
		f, err := os.Open(path)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer f.Close()

		lines := 0
		words := 0
		chars := 0

		scanner := bufio.NewScanner(f)
		wordmap := make(map[string]int)
		for scanner.Scan() {
			line := scanner.Text()
			lines++
			for range line {
				chars++
			}
			wordsInLine := strings.Fields(line)
			for _, word := range wordsInLine {
				wordmap[word]++
			}
			words += len(wordsInLine)
		}
		stats := make([]WordStats, 0, len(wordmap))
		for word, count := range wordmap {
			stats = append(stats, WordStats{Word: word, Count: count})
		}
		sort.Slice(stats, func(i, j int) bool {
			return stats[i].Count > stats[j].Count
		})
		fmt.Println("Top 5 most common words:")
		for i := 0; i < 5 && i < len(stats); i++ {
			fmt.Printf("%s: %d\n", stats[i].Word, stats[i].Count)
		}
		fmt.Printf("Lines: %d, Words: %d, Chars: %d\n", lines, words, chars)
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "multi" {
		var a int
		var b int
		var ptr1 *int = &a
		var ptr2 *int = &b
		fmt.Println("Введите число")
		fmt.Scan(ptr1)
		fmt.Println("Введите число")
		fmt.Scan(ptr2)
		outmulti := math.Multi(*ptr1, *ptr2)
		fmt.Printf("Результат: %d\n", outmulti)
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "math" {
		var num int
		var exp int
		var ptr1 *int = &num
		var ptr2 *int = &exp
		fmt.Println("Введите число")
		fmt.Scan(ptr1)
		fmt.Println("Для проверки на чётность - введите 0. Для возведения в степень - введите степень")
		fmt.Scan(ptr2)
		mathematics(*ptr1, *ptr2)
		return
	}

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

func mathematics(num, exp int) {
	if exp == 0 {
		outbool := math.IsEven(num)
		if outbool == false {
			fmt.Println("Число нечетное")
		} else {
			fmt.Println("Число четное")
		}
	} else {
		outpow := math.Power(num, exp)
		fmt.Println(outpow)
	}
}
