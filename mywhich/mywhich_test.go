package main

import (
	"fmt"
	"testing"
	"time"
)

func TestParallelSearchFile(t *testing.T) {
	start := time.Now()
	parallelSearchFile("/", "ilia.txt", 1)
	end := time.Since(start)
	fmt.Println(end)
}
