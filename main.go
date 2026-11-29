package main

import (
	"embed"
	"io/fs"
	"log"

	"oneonone/internal/bootstrap"
)

//go:embed frontend/dist
var frontend embed.FS

func main() {
	assets, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	if err := bootstrap.Run(assets); err != nil {
		log.Fatal(err)
	}
}
