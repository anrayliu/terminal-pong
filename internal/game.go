package internal

import (
	"math"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const PaddleW = 4
const PaddleH = 8
const PaddleSpeed = 1
const BallW = 2
const BallH = 1
const BallSpeed = 1
const RestTime = 2
const Difficulty = 50 // 0 - 100

type Pong struct {
	paddle1  Rect
	paddle2  Rect
	ball     Rect
	ballVelX int
	ballVelY int
	timer    time.Time
	waiting  bool
	aiTarget int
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
	}
}

func (game *Pong) resetBall(engine *Engine) {
	game.ball.X = engine.ScreenW()/2 - BallW/2
	game.ball.Y = engine.ScreenH()/2 - BallH/2

	game.ballVelX = 0
	game.ballVelY = 0

	game.timer = time.Now()
	game.waiting = true

	game.aiTarget = game.ball.Y + BallH/2
}

func (game *Pong) resetPaddles(engine *Engine) {
	game.paddle1.Y = engine.ScreenH()/2 - PaddleH/2
	game.paddle2.X = engine.ScreenW() - PaddleW
	game.paddle2.Y = game.paddle1.Y
}

func (game *Pong) launchBall(engine *Engine) {
	game.ballVelX = BallSpeed
	if RandRange(0, 2) == 0 {
		game.ballVelX *= -1
	}
	game.ballVelY = BallSpeed
	if RandRange(0, 2) == 0 {
		game.ballVelY *= -1
	}
	game.waiting = false
}

func (game *Pong) moveAI(engine *Engine) {
	if RandRange(0, 99) < Difficulty {
		game.aiTarget = game.ball.Y
	}

	if math.Abs(float64(game.aiTarget-game.paddle2.Y+PaddleH/2)) < PaddleH {
		return
	}

	if game.aiTarget < game.paddle2.Y+PaddleH/2 {
		game.paddle2.Y = max(0, game.paddle2.Y-PaddleSpeed)
	} else if game.aiTarget > game.paddle2.Y+PaddleH/2 {
		game.paddle2.Y = min(engine.ScreenH()-PaddleH, game.paddle2.Y+PaddleSpeed)
	}
}

func (game *Pong) moveBall(engine *Engine) {
	if game.waiting {
		if time.Now().Sub(game.timer) < RestTime*time.Second {
			return
		}

		game.launchBall(engine)
	}

	game.ball.X += game.ballVelX

	if Colliding(game.ball, game.paddle1) || Colliding(game.ball, game.paddle2) {
		game.ballVelX *= -1
		game.ball.X += game.ballVelX
	} else if game.ball.X < 0 || game.ball.X > engine.ScreenW()-BallW {
		game.resetProps(engine)
		return
	}

	game.ball.Y += game.ballVelY

	if game.ball.Y < 0 || game.ball.Y > engine.ScreenH()-BallH ||
		Colliding(game.ball, game.paddle1) || Colliding(game.ball, game.paddle2) {
		game.ballVelY *= -1
		game.ball.Y += game.ballVelY
	}
}

func (game *Pong) handleMovement(engine *Engine) {
	if game.waiting {
		return
	}

	key, hasKey := engine.GetKey()
	if !hasKey {
		return
	}

	if key == tcell.KeyDown {
		game.paddle1.Y = min(engine.ScreenH()-PaddleH, game.paddle1.Y+PaddleSpeed)
	} else if key == tcell.KeyUp {
		game.paddle1.Y = max(0, game.paddle1.Y-PaddleSpeed)
	}
}

func (game *Pong) handleResize(engine *Engine) {
	if engine.resize {
		game.resetProps(engine)
	}
}

func (game *Pong) resetProps(engine *Engine) {
	game.resetBall(engine)
	game.resetPaddles(engine)
}

func (game *Pong) draw(engine *Engine) {
	engine.DrawRect(game.paddle1)
	engine.DrawRect(game.paddle2)
	engine.DrawRect(game.ball)
}

func (game *Pong) Init(engine *Engine) {
	engine.SetStyle("default", tcell.StyleDefault.Background(color.Black).Foreground(color.Black))

	engine.SetStyle("main", tcell.StyleDefault.Background(color.White))
	engine.UseStyle("main")

	game.resetProps(engine)
}

func (game *Pong) Render(engine *Engine) {
	game.handleResize(engine)

	game.handleMovement(engine)

	game.moveBall(engine)

	game.moveAI(engine)

	game.draw(engine)
}
