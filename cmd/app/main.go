package main

import (
	"fmt"
	"os"

	"github.com/z80020100/go-template/internal/logger"
)

func main() {
	log, err := logger.NewDefault()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Logger initialization failed: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if r := recover(); r != nil {
			log.Error("Application panic", logger.Any("panic", r))
		}
		log.Close()
	}()

	log.Info("Application started")
	log.Info("Application finished")
}
