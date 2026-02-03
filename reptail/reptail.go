package main

import (
	"fmt"
	mathrand "math/rand"
	"os"
	"unicode/utf8"
)

// алфавит планеты Нибиру
const alphabet = "aeiourtnsl"

// Census реализует перепись населения.
// Записи о рептилоидах хранятся в каталоге census, в отдельных файлах,
// по одному файлу на каждую букву алфавита.
// В каждом файле перечислены рептилоиды, чьи имена начинаются
// на соответствующую букву, по одному рептилоиду на строку.
type Census struct {
	count int
	root  *os.Root
}

// Count возвращает общее количество переписанных рептилоидов.
func (c *Census) Count() int {
	return c.count
}

// Add записывает сведения о рептилоиде.
func (c *Census) Add(name string) {
	if name == "" {
		return
	}

	firstRune, _ := utf8.DecodeRuneInString(name)
	filename := fmt.Sprintf("%c.txt", firstRune)

	file, err := c.root.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	_, err = file.Write([]byte(name + "\n"))
	if err != nil {
		panic(err)
	}
	c.count++
}

// Close закрывает файлы, использованные переписью.
func (c *Census) Close() {
	c.root.Close()
}

// NewCensus создает новую перепись и пустые файлы
// для будущих записей о населении.
func NewCensus() *Census {
	err := os.Mkdir("census", 0755)
	if err != nil {
		panic(err)
	}
	dir, err := os.OpenRoot("census")
	if err != nil {
		panic(err)
	}
	for _, name := range alphabet {

		_, err := dir.Create(string(name) + ".txt")
		if err != nil {
			panic(err)
		}
	}
	return &Census{root: dir}
}

// ┌─────────────────────────────────┐
// │ не меняйте код ниже этой строки │
// └─────────────────────────────────┘

var rand = mathrand.New(mathrand.NewSource(0))

// randomName возвращает имя очередного рептилоида.
func randomName(n int) string {
	chars := make([]byte, n)
	for i := range chars {
		chars[i] = alphabet[rand.Intn(len(alphabet))]
	}
	return string(chars)
}

func main() {
	census := NewCensus()
	defer census.Close()
	for i := 0; i < 1024; i++ {
		reptoid := randomName(5)
		census.Add(reptoid)
	}
	fmt.Println(census.Count())
}
