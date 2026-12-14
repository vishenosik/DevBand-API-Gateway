package main

import (
	"flag"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

func main() {
	config.Flags()
	flag.Parse()

	application := NewApp()
	application.Run()
}
