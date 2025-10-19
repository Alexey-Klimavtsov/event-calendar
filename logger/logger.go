package logger

import (
	"fmt"
	"log"
	"os"
)

var (
	logFile      *os.File
	infoLogger   *log.Logger
	errorLogger  *log.Logger
	systemLogger *log.Logger
)

func InitLogger(filename string) error {
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("ошибка создания файла лога: %w", err)
	}

	logFile = f
	flags := log.Ldate | log.Ltime | log.Lshortfile
	infoLogger = log.New(logFile, "INFO:", flags)
	errorLogger = log.New(logFile, "ERROR:", flags)
	systemLogger = log.New(logFile, "SYSTEM:", flags)

	return nil
}

func Info(msg string) {
	infoLogger.Output(2, msg)
}

func Error(msg string) {
	errorLogger.Output(2, msg)
}

func System(msg string) {
	systemLogger.Output(2, msg)
}

func Close() error {
	return logFile.Close()
}
