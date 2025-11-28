package main

// валидатор пароля
import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

type validator func(s string) bool

// задаём минимально колличество букв в пароле
func checkMinChars(countChar int) func(s string) bool {
	count := 0
	return func(s string) bool {
		for _, char := range s {
			if unicode.IsLetter(char) {
				count += 1
			}
		}
		return countChar <= count
	}
}

// задаёт минимальное колличество цифр в пароле
func checkMinDigit(countDigit int) func(s string) bool {
	count := 0
	return func(s string) bool {
		for _, char := range s {
			if unicode.IsDigit(char) {
				count += 1
			}
		}
		return countDigit <= count
	}
}

func lenPassword(lenPass int) func(s string) bool {
	return func(s string) bool {
		if utf8.RuneCountInString(s) >= lenPass {
			return true
		} else {
			return false
		}
	}
}

// в эту функцию будут добаляться другие функции для валидации, true будет возвращаться при выполнении всех условий
func and(funcs ...validator) validator {
	return func(s string) bool {
		for _, f := range funcs {
			if !f(s) {
				return false
			}
		}
		return true
	}
}

// функция возвращает true если хотя бы одна функция вернёт true
func or(funcs ...validator) validator {
	return func(s string) bool {
		for _, f := range funcs {
			if f(s) {
				return true
			}
		}
		return false
	}
}

type password struct {
	password string
	validator
}

func (p *password) isValid() bool {
	pass := p.password
	return p.validator(pass)
}

func main() {
	strPass := readPassword()
	validator := or(and(checkMinChars(7), checkMinDigit(3)), lenPassword(10))
	password := newPassword(strPass, validator)
	isValid := password.isValid()
	if isValid {
		fmt.Println("Ваш пароль: валиден")
	} else {
		fmt.Println("Ваш пароль: не валиден")
	}
}

func newPassword(pass string, validator validator) *password {
	return &password{pass, validator}
}

func readPassword() string {
	var pass string
	fmt.Scan(&pass)
	return pass
}
