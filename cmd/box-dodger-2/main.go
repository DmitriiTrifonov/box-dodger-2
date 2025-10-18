package main

import (
	"log"

	"github.com/DmitriiTrifonov/box-dodger-2/internal/app"
)

func main() {
	cfg := app.Config{
		Name: "box dodger 2",
		Window: struct{ Width, Height int }{
			Width:  1280,
			Height: 960,
		},
		Screen: struct {
			Width, Height int
			ScaleFactor   int
		}{
			Width:       320,
			Height:      240,
			ScaleFactor: -1,
		},
	}

	application := app.New(&cfg)

	application.Init()

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
