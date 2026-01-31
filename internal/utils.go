package internal

import "math/rand/v2"

type Rect struct {
	X int
	Y int
	W int
	H int
}

func Colliding(r1 Rect, r2 Rect) bool {
	return r1.X < r2.X+r2.W &&
		r1.X+r1.W > r2.X &&
		r1.Y < r2.Y+r2.H &&
		r1.Y+r1.H > r2.Y
}

func RandRange(min, max int) int {
	return rand.IntN(max-min) + min
}
