package logger

import (
	"log"
	"os"
)

var infoLogger = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)

func Info(msg string) {
	infoLogger.Println(msg)
}
