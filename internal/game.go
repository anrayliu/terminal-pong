package internal

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type Pong struct{}

func (p *Pong) Init(e *Engine) {
	e.SetStyle("default", tcell.StyleDefault.Background(color.Black).Foreground(color.Black))

	e.SetStyle("main", tcell.StyleDefault.Background(color.White))
	e.UseStyle("main")

}

func (p *Pong) Render(e *Engine) {
	e.DrawBox(0, 0, 10, 10)
}
