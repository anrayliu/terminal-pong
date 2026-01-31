package internal

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const PaddleW = 4
const PaddleH = 6
const PaddleSpeed = 1

func NewPongGame() *Pong {
	return &Pong{
		paddle1: Rect{
			X: 0,
			Y: 0,
			W: PaddleW,
			H: PaddleH,
		},
	}
}

type Pong struct {
	paddle1 Rect
}

func (game *Pong) Init(engine *Engine) {
	engine.SetStyle("default", tcell.StyleDefault.Background(color.Black).Foreground(color.Black))

	engine.SetStyle("main", tcell.StyleDefault.Background(color.White))
	engine.UseStyle("main")

}

func (game *Pong) Render(engine *Engine) {
	key, hasKey := engine.GetKey()
	if hasKey {
		if key == tcell.KeyDown {
			game.paddle1.Y = min(engine.ScreenH()-PaddleH, game.paddle1.Y+PaddleSpeed)
		} else if key == tcell.KeyUp {
			game.paddle1.Y = max(0, game.paddle1.Y-PaddleSpeed)
		}
	}

	engine.DrawRect(game.paddle1)
}
