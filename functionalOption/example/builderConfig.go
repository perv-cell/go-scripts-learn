package databaseconn

import (
	"errors"
	"fmt"
	"math/rand"
	"net"
)

const (
	minPort = 9000
	maxPort = 9100
)

type option struct {
	host     *string
	port     *int
	username *string
	pass     string
	nameDb   *string
}

type Option func(option *option) error

func WithPort(port int) Option {
	return func(option *option) error {
		if port < 0 {
			return errors.New("port must be intager positive")
		}
		if port == 0 {
			for {
				port := minPort + rand.Intn(maxPort-minPort+1)
				if IsPortAvailable(port) {
					option.port = &port
					return nil
				}
			}
		} else {
			option.port = &port
			return nil
		}
	}
}

func WithNameDb(nameDb string) Option {
	return func(option *option) error {
		option.nameDb = &nameDb
		return nil
	}
}

func WithHost(host string) Option {
	return func(option *option) error {
		option.host = &host
		return nil
	}
}

func WithUser(username string) Option {
	return func(option *option) error {
		option.username = &username
		return nil
	}
}

func ConnectDB(pass string, opts ...Option) error {
	var option option
	for _, opt := range opts {
		err := opt(&option)
		if err != nil {
			return err
		}
	}
	if option.port == nil {
		port := 5432
		option.port = &port
	}
	if option.nameDb == nil {
		nameDb := "postgres"
		option.nameDb = &nameDb
	}
	if option.host == nil {
		host := "localhost"
		option.host = &host
	}
	if option.username == nil {
		usermane := "postgres"
		option.username = &usermane
	}
	if pass == "" {
		return errors.New("pass must be not empty")
	}
	option.pass = pass
	return nil
}

func IsPortAvailable(port int) bool {

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false
	}
	defer listener.Close()

	return true
}
