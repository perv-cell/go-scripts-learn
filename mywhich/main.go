// ищет и выдаёт подробную информацию о файле или папке
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func main() {
	parallelSearchFile("/", "ilia.txt", 8)
}

func parallelSearchFile(root string, filename string, workers int) {
	var resChan = make(chan string, workers)
	var mu *sync.Mutex
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		err := filepath.Walk(root, func(path string, fileInfo os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			select {
			case resChan <- path:
			default:
				inputInformationFile(path, filename, mu)

			}
			return nil
		})
		if err != nil {
			fmt.Printf("при обходе файловой системы произошла ошибка: %s", err)
		}
	}()
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range resChan {
				inputInformationFile(path, filename, mu)
			}
		}()
	}
}

func inputInformationFile(path, filename string, mu *sync.Mutex) error {

	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Name() == filename {
		if info.IsDir() {
			mu.Lock()
			fmt.Printf("Путь к директории: %s\n", path)
			mu.Unlock()
		} else {
			mu.Lock()
			fmt.Printf("Путь к файлу: %s\n", path)
			fmt.Printf("Размер: %dbytes\n", info.Size())
			mu.Unlock()
		}
	}
	return nil
}
