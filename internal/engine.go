package internal

import (
	"errors"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type Engine struct {
	screen tcell.Screen

	currentStyle tcell.Style
	styles       map[string]tcell.Style
	hasKey       bool
	key          tcell.Key
	resize       bool
}

func NewEngine() *Engine {
	s, err := tcell.NewScreen()
	if err != nil {
		panic("failed to create screen")
	}

	err = s.Init()
	if err != nil {
		panic("failed to init screen")
	}

	e := Engine{
		screen: s,
		styles: make(map[string]tcell.Style),
		hasKey: false,
		key:    tcell.KeyRune,
	}

	e.SetStyle("default", tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset))
	e.UseStyle("default")

	return &e
}

func (e *Engine) GetKey() (tcell.Key, bool) {
	return e.key, e.hasKey
}

func (e *Engine) ScreenW() int {
	w, _ := e.screen.Size()
	return w
}

func (e *Engine) ScreenH() int {
	_, h := e.screen.Size()
	return h
}

func (e *Engine) SetStyle(name string, s tcell.Style) {
	e.styles[name] = s
}

func (e *Engine) UseStyle(name string) error {
	_, ok := e.styles[name]
	if !ok {
		return errors.New("style does not exist")
	}

	e.currentStyle = e.styles[name]

	return nil
}

func (e *Engine) DrawBox(x, y, w, h int) {
	for row := y; row < y+h; row++ {
		for col := x; col < x+w; col++ {
			e.screen.Put(col, row, " ", e.currentStyle)
		}
	}
}

func (e *Engine) DrawRect(rect Rect) {
	e.DrawBox(rect.X, rect.Y, rect.W, rect.H)
}

func (e *Engine) Run(game Game) {
	defer e.cleanUp()

	game.Init(e)

	for {
		e.hasKey = false
		e.key = tcell.KeyRune
		e.resize = false

		select {
		case event := <-e.screen.EventQ():
			switch event := event.(type) {
			case *tcell.EventResize:
				e.resize = true
				e.screen.Sync()
			case *tcell.EventKey:
				if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyCtrlC {
					return
				} else {
					e.hasKey = true
					e.key = event.Key()
				}
			}
		default:
		}

		e.screen.Fill(' ', e.styles["default"])

		game.Render(e)

		e.screen.Show()

		time.Sleep(33 * time.Millisecond)
	}

}

func (e *Engine) cleanUp() {
	maybePanic := recover()
	e.screen.Fini()
	if maybePanic != nil {
		panic(maybePanic)
	}
}

type Game interface {
	Init(*Engine)
	Render(*Engine)
}
