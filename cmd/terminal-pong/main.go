package main

import (
	"anray/terminal-pong/internal"
)

func main() {
	engine := internal.NewEngine()
	engine.Run(internal.Initgame, internal.RenderFrame)
}
