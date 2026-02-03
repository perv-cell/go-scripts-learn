package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type pair struct {
	word       string
	countSymol int
}

type nextFunc func() string

func countSymbol(done chan<- struct{}, wordChan <-chan string, countSymbol chan<- pair) {
	var count int
	word := <-wordChan
	for range word {
		count += 1
	}
	pair := pair{
		word:       word,
		countSymol: count,
	}
	countSymbol <- pair
	done <- struct{}{}
}

// в этой функции мы запустим бесконечный цикл, который будет генерировать слова пока не кончится текст
// и посылать слова в канал для обработки
func submitWords(f nextFunc, out chan<- string) {
	for {
		word := f()
		if word != "" {
			out <- word
		} else {
			close(out)
			break
		}
	}
}

// симуляция непрерывного написания слов пользоввателем
func generationWord(str string) nextFunc {
	words := strings.Fields(str)
	index := 0
	return func() string {
		if index == len(words) {
			return ""
		} else {
			index++
			return words[index]
		}
	}
}

func main() {
	rdr := bufio.NewScanner(os.Stdin)
	rdr.Scan()
	fmt.Print(rdr.Text())
}
