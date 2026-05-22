package main

import (
	"bufio"
	"encoding/json"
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

var formatFlag = flag.String("format", "text", "Output format: text or json")

type Result struct {
	Filename string `json:"filename"`
	Lines    int    `json:"lines"`
	Words    int    `json:"words"`
	Chars    int    `json:"chars"`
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
		fmt.Println("=== Go CLI Tools ===")
		fmt.Println("Многофункциональная утилита для работы с текстом и базовой математикой.")
		fmt.Println("\nДоступные флаги:")
		fmt.Println("  -mode      Режим работы: help, read, wc, multi, math, grep (по умолчанию: read)")
		fmt.Println("  -file      Путь к файлу (для read, wc, grep)")
		fmt.Println("  -pattern   Строка поиска (для grep)")
		fmt.Println("  -format    Формат вывода (text или json для wc)")
		fmt.Println("  -a         Первое число / смещение для чтения")
		fmt.Println("  -b         Второе число / степень / лимит байт для чтения")
		fmt.Println("\nРежимы и примеры:")
		fmt.Println("  help  - Вывод этой справки")
		fmt.Println("  wc    - Подсчет строк, слов и символов в файле")
		fmt.Println("          > go run main.go -mode=wc -file=README.txt -format=json")
		fmt.Println("  grep  - Поиск строк в файле по паттерну")
		fmt.Println("          > go run main.go -mode=grep -file=README.txt -pattern=\"текст\"")
		fmt.Println("  read  - Чтение файла чанками (с поддержкой отступа -a и лимита -b)")
		fmt.Println("          > go run main.go -mode=read -file=README.txt -a=10 -b=50")
		fmt.Println("  math  - Возведение в степень (если -b > 0) или проверка на четность (если -b = 0)")
		fmt.Println("          > go run main.go -mode=math -a=2 -b=3")
		fmt.Println("  multi - Умножение двух чисел")
		fmt.Println("          > go run main.go -mode=multi -a=5 -b=5")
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
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading file:", err)
			return
		}
		stats := make([]WordStats, 0, len(wordmap))
		for word, count := range wordmap {
			stats = append(stats, WordStats{Word: word, Count: count})
		}
		sort.Slice(stats, func(i, j int) bool {
			return stats[i].Count > stats[j].Count
		})
		if *formatFlag == "json" {
			result := Result{
				Filename: path,
				Lines:    lines,
				Words:    words,
				Chars:    chars,
			}
			data, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Println("Top 5 most common words:")
			for i := 0; i < 5 && i < len(stats); i++ {
				fmt.Printf("%s: %d\n", stats[i].Word, stats[i].Count)
			}
			fmt.Printf("Lines: %d, Words: %d, Chars: %d\n", lines, words, chars)
		}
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
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading file:", err)
			return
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
