package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// начало решения

// Duration описывает продолжительность фильма
type Duration time.Duration

func (d Duration) MarshalJSON() ([]byte, error) {
	duration := time.Duration(d)

	totalSeconds := int(duration.Seconds())

	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60

	var res string

	if hours > 0 && minutes > 0 {
		res = fmt.Sprintf("%dh%dm", hours, minutes)
	} else if hours > 0 {
		res = fmt.Sprintf("%dh", hours)
	} else if minutes > 0 {
		res = fmt.Sprintf("%dm", minutes)
	}

	return json.Marshal(res)
}

// Rating описывает рейтинг фильма
type Rating int

func (r Rating) MarshalJSON() ([]byte, error) {
	var bytes []byte
	var err error
	switch r {
	case 0:
		bytes, err = json.Marshal("☆☆☆☆☆")
	case 1:
		bytes, err = json.Marshal("★☆☆☆☆")
	case 2:
		bytes, err = json.Marshal("★★☆☆☆")
	case 3:
		bytes, err = json.Marshal("★★★☆☆")
	case 4:
		bytes, err = json.Marshal("★★★★☆")
	case 5:
		bytes, err = json.Marshal("★★★★★")
	}
	return bytes, err
}

// Movie описывает фильм
type Movie struct {
	Title    string
	Year     int
	Director string
	Genres   []string
	Duration Duration
	Rating   Rating
}

// MarshalMovies кодирует фильмы в JSON.
// Если indent > 0 - форматирует с отступом в указанное количество пробелов.
func MarshalMovies(indent int, movies ...Movie) (string, error) {
	indentString := strings.Builder{}
	var err error
	var res []byte
	if indent > 0 {
		for ; indent >= 0; indent-- {
			indentString.WriteRune(' ')
		}
		res, err = json.MarshalIndent(movies, "", indentString.String())
	} else {
		res, err = json.Marshal(movies)
	}
	if err != nil {
		return "", err
	}
	return string(res), nil
}

// конец решения

func main() {
	m1 := Movie{
		Title:    "Interstellar",
		Year:     2014,
		Director: "Christopher Nolan",
		Genres:   []string{"Adventure", "Drama", "Science Fiction"},
		Duration: Duration(2*time.Hour + 49*time.Minute),
		Rating:   5,
	}
	m2 := Movie{
		Title:    "Sully",
		Year:     2016,
		Director: "Clint Eastwood",
		Genres:   []string{"Drama", "History"},
		Duration: Duration(time.Hour + 36*time.Minute),
		Rating:   4,
	}

	s, err := MarshalMovies(4, m1, m2)
	fmt.Println(err)
	// nil
	fmt.Println(s)
	/*
		[
		    {
		        "Title": "Interstellar",
		        "Year": 2014,
		        "Director": "Christopher Nolan",
		        "Genres": [
		            "Adventure",
		            "Drama",
		            "Science Fiction"
		        ],
		        "Duration": "2h49m",
		        "Rating": "★★★★★"
		    },
		    {
		        "Title": "Sully",
		        "Year": 2016,
		        "Director": "Clint Eastwood",
		        "Genres": [
		            "Drama",
		            "History"
		        ],
		        "Duration": "1h36m",
		        "Rating": "★★★★☆"
		    }
		]
	*/
}
