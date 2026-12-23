package main

import (
	"log"

	"cool-practice/backend/internal/config"
	"cool-practice/backend/internal/router"
)

func main() {
	log.Fatal(router.New().Listen(":" + config.Load().Port))
}
