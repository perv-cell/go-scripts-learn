package main

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var ErrParseDate = errors.New("Parse date error")
var ErrParseTask = errors.New("Parse task error")

// Task описывает задачу, выполненную в определенный день
type Task struct {
	Date  time.Time
	Dur   time.Duration
	Title string
}

// ParsePage разбирает страницу журнала
// и возвращает задачи, выполненные за день
func ParsePage(src string) ([]Task, error) {
	lines := strings.Split(src, "\n")
	date, err := parseDate(lines[0])
	if err != nil {
		return nil, err
	}
	tasks, _ := parseTasks(date, lines[1:])
	if err != nil {
		return nil, err
	}
	sortTasks(tasks)
	return tasks, nil
}

// parseDate разбирает дату в формате дд.мм.гггг
func parseDate(src string) (time.Time, error) {
	date, err := time.Parse("02.01.2006", src)
	if err != nil {
		return time.Time{}, ErrParseDate
	}
	return date, nil
}

// parseTasks разбирает задачи из записей журнала
// и считает общую длительность по каждой задаче
func parseTasks(date time.Time, lines []string) ([]Task, error) {
	var tasks []Task
	var since, of time.Time
	var title string
	var dur time.Duration
	re := regexp.MustCompile(`(\d+:\d+) - (\d+:\d+) (.+)`)
	for _, line := range lines {
		str := re.FindString(line)
		if str == "" {
			return nil, ErrParseTask
		}
		elements := strings.SplitN(str, " ", 4)
		title = elements[3]
		since, _ = time.Parse("15:04", elements[0])
		of, _ = time.Parse("15:04", elements[1])
		dur = of.Sub(since)
		tasks = append(tasks, Task{Date: date, Dur: dur, Title: title})
	}
	return nil, ErrParseTask
}

// sortTasks упорядочивает задачи по убыванию длительности
func sortTasks(tasks []Task) {
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Dur < tasks[j].Dur
	})
}

func main() {
	page := `15.04.2022
8:00 - 8:30 Завтрак
8:30 - 9:30 Оглаживание кота
9:30 - 10:00 Интернеты
10:00 - 14:00 Напряженная работа
14:00 - 14:45 Обед
14:45 - 15:00 Оглаживание кота
15:00 - 19:00 Напряженная работа
19:00 - 19:30 Интернеты
19:30 - 22:30 Безудержное веселье
22:30 - 23:00 Оглаживание кота`

	entries, err := ParsePage(page)
	if err != nil {
		panic(err)
	}
	fmt.Println("Мои достижения за", entries[0].Date.Format("2006-01-02"))
	for _, entry := range entries {
		fmt.Printf("- %v: %v\n", entry.Title, entry.Dur)
	}

	// ожидаемый результат
	/*
		Мои достижения за 2022-04-15
		- Напряженная работа: 8h0m0s
		- Безудержное веселье: 3h0m0s
		- Оглаживание кота: 1h45m0s
		- Интернеты: 1h0m0s
		- Обед: 45m0s
		- Завтрак: 30m0s
	*/
}
