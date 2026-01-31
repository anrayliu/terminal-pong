package internal

import (
	"math/rand/v2"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const PaddleW = 4
const PaddleH = 6
const PaddleSpeed = 1
const BallW = 2
const BallH = 1
const BallSpeed = 1

type Pong struct {
	paddle1  Rect
	paddle2  Rect
	ball     Rect
	ballVelX int
	ballVelY int
	p1Score  int
	p2Score  int
}

func NewPongGame() *Pong {
	return &Pong{
		paddle1: Rect{
			X: 0,
			Y: 0,
			W: PaddleW,
			H: PaddleH,
		},
		paddle2: Rect{
			X: 0,
			Y: 0,
			W: PaddleW,
			H: PaddleH,
		},
		ball: Rect{
			X: 0,
			Y: 0,
			W: BallW,
			H: BallH,
		},
		ballVelX: BallSpeed,
		ballVelY: BallSpeed,
		p1Score:  0,
		p2Score:  0,
	}
}

func (game *Pong) resetBall(engine *Engine) {
	game.ball.X = engine.ScreenW()/2 - BallW/2
	game.ball.Y = engine.ScreenH()/2 - BallH/2

	game.ballVelX = BallSpeed
	if randRange(0, 2) == 0 {
		game.ballVelX *= -1
	}
	game.ballVelY = BallSpeed
	if randRange(0, 2) == 0 {
		game.ballVelY *= -1
	}

}

func (game *Pong) Init(engine *Engine) {
	engine.SetStyle("default", tcell.StyleDefault.Background(color.Black).Foreground(color.Black))

	engine.SetStyle("main", tcell.StyleDefault.Background(color.White))
	engine.UseStyle("main")

	game.paddle1.Y = engine.ScreenH()/2 - PaddleH/2
	game.paddle2.X = engine.ScreenW() - PaddleW
	game.paddle2.Y = game.paddle1.Y

	game.resetBall(engine)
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

	game.ball.X += game.ballVelX
	if Colliding(game.ball, game.paddle1) || Colliding(game.ball, game.paddle2) {
		game.ballVelX *= -1
		game.ball.X += game.ballVelX
	} else if game.ball.X < 0 {
		game.p2Score++
		game.resetBall(engine)
	} else if game.ball.X > engine.ScreenW()-BallW {
		game.p1Score++
		game.resetBall(engine)
	}

	game.ball.Y += game.ballVelY
	if game.ball.Y < 0 || game.ball.Y > engine.ScreenH()-BallH ||
		Colliding(game.ball, game.paddle1) || Colliding(game.ball, game.paddle2) {
		game.ballVelY *= -1
		game.ball.Y += game.ballVelY
	}

	if game.ball.Y < game.paddle2.Y+PaddleH/2 {
		game.paddle2.Y = max(0, game.paddle2.Y-PaddleSpeed)
	} else if game.ball.Y > game.paddle2.Y+PaddleH/2 {
		game.paddle2.Y = min(engine.ScreenH()-PaddleH, game.paddle2.Y+PaddleSpeed)
	}

	engine.DrawRect(game.paddle1)
	engine.DrawRect(game.paddle2)
	engine.DrawRect(game.ball)
}

func randRange(min, max int) int {
	return rand.IntN(max-min) + min
}
