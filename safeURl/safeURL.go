package main

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

func slugify(lock *sync.RWMutex, cansel chan struct{}, src string) string {
	chanStrings := cutString(cansel, 20, src) // 20 символов от строки будут отправляться в канал для обработки
	chanSimbol := unsafeSimbolSend(cansel, chanStrings)
	strChanged := clearUnsafeSimbol(lock, cansel, src, chanSimbol)
	return strChanged
}

func cutString(cancel chan struct{}, countSimbol int, str string) <-chan string {
	out := make(chan string)
	var stringToProcess string
	var step int = countSimbol
	lenStr := utf8.RuneCountInString(str) - 1 // чтобы с индексами не оплашать
	go func() {
		defer close(out)
		var idxStart, idxEnd int
		for idxEnd < lenStr {
			if idxEnd+step > lenStr {
				idxStart = idxEnd
				idxEnd = lenStr
			} else {
				idxStart = idxEnd
				idxEnd += step
			}
			stringToProcess = strings.Clone(str[idxStart:idxEnd])
			select {
			case out <- stringToProcess:
			case <-cancel:
				return
			}
		}
	}()
	return out
}

func unsafeSimbolSend(cancel chan struct{}, in <-chan string) <-chan rune {
	out := make(chan rune)
	var wg sync.WaitGroup
	go func() {
		defer close(out)
		for str := range in {
			wg.Add(1)
			go func(str string) {
				defer wg.Done()
				for _, r := range str {
					if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' {
						select {
						case out <- r:
						case <-cancel:
							return
						}
					}
				}
			}(str)
		}
		wg.Wait()
	}()
	return out
}

func clearUnsafeSimbol(lock *sync.RWMutex, cansel chan struct{}, str string, in <-chan rune) string {
	var wg sync.WaitGroup
	for r := range in {
		select {
		case <-cansel:
			return ""
		default:
			wg.Add(1)
			go func() {
				defer wg.Done()
				lock.Lock()
				str = strings.ReplaceAll(str, string(r), "-")
				lock.Unlock()
			}()
		}
	}
	wg.Wait()
	str = strings.TrimLeft(str, "-")
	str = strings.TrimRight(str, "-")
	return str
}

func main() {
	str := "aslkdvnap!!!!..v.dswd\\984-12359-=2341=3g..s.bf/dfs;adlbnasdp'vasdkasdv3294-12[q\\/]/]/"
	var lock sync.RWMutex
	cancel := make(chan struct{})
	res := slugify(&lock, cancel, str)
	fmt.Println(res)
}
