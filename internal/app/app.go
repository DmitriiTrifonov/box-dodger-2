package app

import (
	"github.com/DmitriiTrifonov/box-dodger-2/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game interface {
	Run() error
}

type Config struct {
	Name   string
	Window struct {
		Width, Height int
	}
	Screen struct {
		Width, Height int
		ScaleFactor   int
	}
}

type App struct {
	cfg  *Config
	game Game
}

func New(appCfg *Config) *App {
	return &App{
		cfg: appCfg,
	}
}

func (app *App) Init() {
	ebiten.SetWindowTitle(app.cfg.Name)
	ebiten.SetWindowSize(app.cfg.Window.Width, app.cfg.Window.Height)
	screenScaleFactor := 1
	if app.cfg.Screen.ScaleFactor > 1 {
		screenScaleFactor = app.cfg.Screen.ScaleFactor
	}

	app.game = game.New(&game.Config{
		ScreenWidth:       app.cfg.Screen.Width,
		ScreenHeight:      app.cfg.Screen.Height,
		ScreenScaleFactor: screenScaleFactor,
	})
}

func (app *App) Run() error {
	return app.game.Run()
}
