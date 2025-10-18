package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Config struct {
	ScreenWidth       int
	ScreenHeight      int
	ScreenScaleFactor int
}

type Game struct {
	cfg *Config
}

// New Inits game object
func New(cfg *Config) *Game {
	return &Game{cfg: cfg}
}

// Update callback
func (game *Game) Update() error {
	return nil
}

// Draw callback
func (game *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "A great new sequel")
}

// Layout sets game screen size
func (game *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return game.cfg.ScreenWidth * game.cfg.ScreenScaleFactor,
		game.cfg.ScreenHeight * game.cfg.ScreenScaleFactor
}

func (game *Game) Run() error {
	return ebiten.RunGame(game)
}
