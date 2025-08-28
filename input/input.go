package input

import rl "github.com/gen2brain/raylib-go/raylib"

func IsExitPressed() bool {
	return rl.IsKeyPressed(rl.KeyEscape)
}
