package main

import (
	"bufio"
	"flag"
	"fmt"
	math "go-cli-tools/math_utils"
	"io"
	"os"
	"sort"
	"strings"
)

type WordStats struct {
	Word  string
	Count int
}

func main() {
	mode := flag.String("mode", "read", "Режим работы: read, wc, multi, math")
	file := flag.String("file", "./README.txt", "Файл для работы")
	pattern := flag.String("pattern", "", "Паттерн для поиска")
	a := flag.Int("a", 0, "Число 1")
	b := flag.Int("b", 0, "Число 2")
	flag.Parse()
	var path string
	path = *file
	if *mode == "help" {
		fmt.Println("Режимы работы: read, wc, multi, math")
		fmt.Println("read - чтение файла")
		fmt.Println("wc - подсчет слов в файле")
		fmt.Println("multi - умножение двух чисел")
		fmt.Println("math - проверка числа на четность или возведение в степень")
		fmt.Println("help - вывод этой справки")
		fmt.Println("Пример использования:")
		fmt.Println("go run main.go -mode=wc -file=README.txt")
		fmt.Println("go run main.go -mode=multi -a=2 -b=3")
		fmt.Println("go run main.go -mode=math -a=2 -b=3")
		fmt.Println("go run main.go -mode=read -file=README.txt -a=2 -b=3")
		return
	}
	if *mode == "wc" {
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

	if *mode == "multi" {
		var ptr1 *int = a
		var ptr2 *int = b
		fmt.Printf("Число 1: %d\n", *ptr1)
		fmt.Printf("Число 2: %d\n", *ptr2)
		outmulti := math.Multi(*ptr1, *ptr2)
		fmt.Printf("Результат: %d\n", outmulti)
		return
	}

	if *mode == "math" {
		var ptr1 *int = a
		var ptr2 *int = b
		fmt.Printf("Число: %d\n", *ptr1)
		fmt.Printf("Степень: %d\n", *ptr2)
		mathematics(*ptr1, *ptr2)
		return
	}

	if *mode == "grep" {
		f, err := os.Open(path)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		result := Grep(lines, *pattern)
		for _, line := range result {
			fmt.Println(line)
		}
		return
	}

	if *mode == "read" {
		f, err := os.Open(path)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer f.Close()
		reader := bufio.NewReader(f)
		if *a > 0 {
			off := *a
			_, err = f.Seek(int64(off), 0)
			if err != nil {
				fmt.Println("Error seeking:", err)
				return
			}
			if *b > 0 {
				pk := *b
				reader.Reset(io.LimitReader(f, int64(pk)))
			} else {
				reader.Reset(f)
			}
		}
		bytesslice := make([]byte, 16)
		for {
			n, err := reader.Read(bytesslice)
			if n > 0 {
				fmt.Print(string(bytesslice[:n]))
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				fmt.Println("Error reading file:", err)
				return
			}
		}
		return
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

func Grep(lines []string, pattern string) []string {
	var grepslice []string
	for _, line := range lines {
		if strings.Contains(line, pattern) {
			grepslice = append(grepslice, line)
		}
	}
	return grepslice
}
