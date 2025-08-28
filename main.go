package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"simisimi/core"
	"simisimi/input"
	"simisimi/render"
	"time"
)

func main() {
	screenWidth := int32(800)
	screenHeight := int32(600)
	rl.InitWindow(screenWidth, screenHeight, "Raylib + Go MVC-ish Structure")
	rl.SetTargetFPS(60)

	start := time.Now()

	for !rl.WindowShouldClose() {
		if input.IsExitPressed() {
			break
		}

		elapsed := time.Since(start).Seconds()
		dx, dy := core.UpdatePosition(elapsed)

		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		render.DrawTextLabel()
		render.DrawCircle(float32(screenWidth/2)+dx, float32(screenHeight/2)+dy)

		rl.EndDrawing()
	}

	rl.CloseWindow()
}
