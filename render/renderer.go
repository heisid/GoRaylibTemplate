package render

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func DrawTextLabel() {
	rl.DrawText("Golang + Raylib Boilerplate", 10, 10, 20, rl.DarkGray)
}

func DrawCircle(x, y float32) {
	rl.DrawCircle(int32(x), int32(y), 50, rl.SkyBlue)
}
