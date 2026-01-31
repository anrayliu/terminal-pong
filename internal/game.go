package internal

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func Initgame(e *Engine) {
	e.SetStyle("default", tcell.StyleDefault.Background(color.Black).Foreground(color.Black))

	e.SetStyle("main", tcell.StyleDefault.Background(color.White))
	e.UseStyle("main")

}

func RenderFrame(e *Engine) {
	e.DrawBox(0, 0, 10, 10)
}
