// shows the output of logs to the system log
package main

import (
	"log"
	"log/syslog"
	"os"
)


// все эти логи отправляются в логи системы, с разными уровнями  важности 
func main() {

	// syslog.LOG_SYSLOG
	sysLog, err := syslog.New(syslog.LOG_SYSLOG, os.Args[0])
	if err != nil {
		log.Panic(err)
	}
	log.SetOutput(sysLog)
	log.Println("добавлена запись в журнал системы = ) ")

	alrtLog, err := syslog.New(syslog.LOG_ALERT, os.Args[0])
	if err != nil {
		log.Panic(err)
	}
	log.SetOutput(alrtLog)
	log.Println("добавлена запись в alert = ) ")
}
