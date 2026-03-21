package main

import (
	logger "github.com/AbiXnash/event-manager/utils"
)

var log = logger.GetInstance()

func main() {
	Start()
	log.Info("Server Started!")
}
