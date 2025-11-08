package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var circlePos rl.Vector2

const maxSpeed = 100
const slidingThreshold = 150
const slidingK = 0.1

func main() {

	rl.InitWindow(1250, 750, "Kalla")
	circlePos = rl.NewVector2(0, 0)
	camera := rl.NewCamera2D(rl.NewVector2(0, 0), rl.NewVector2(-800, -450), 0, 1)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.BeginMode2D(camera)
		rl.ClearBackground(rl.Purple)

		var width, height = float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
		mousePos := rl.GetMousePosition()
		mouseOnWorld := rl.GetScreenToWorld2D(mousePos, camera)

		if rl.IsWindowFocused() {
			if d := width - mousePos.X; d < slidingThreshold {
				if d < 1 {
					d = 1
				}
				camera.Target.X += slidingK * (slidingThreshold / d)
			}
			if d := mousePos.X; d < slidingThreshold {
				fmt.Println("d", d, mousePos)
				if d < 1 {
					d = 1
				}
				camera.Target.X -= slidingK * (slidingThreshold / d)
			}

			if d := height - mousePos.Y; d < slidingThreshold {
				if d < 1 {
					d = 1
				}
				camera.Target.Y += slidingK * (slidingThreshold / d)
			}
			if d := mousePos.Y; d < slidingThreshold {
				if d < 1 {
					d = 1
				}
				camera.Target.Y -= slidingK * (slidingThreshold / d)
			}
		}
		leftCorner := rl.GetScreenToWorld2D(rl.NewVector2(0, 0), camera)
		rigthCorner := rl.GetScreenToWorld2D(rl.NewVector2(width, height), camera)

		for x := int32(leftCorner.X) - (int32(leftCorner.X) % 20); x <= int32(rigthCorner.X); x += 20 {
			for y := int32(leftCorner.Y) - (int32(leftCorner.Y) % 20); y <= int32(rigthCorner.Y); y += 20 {
				rl.DrawCircle(x, y, 2, rl.Red)
			}
		}

		distance := rl.Vector2Distance(mouseOnWorld, circlePos)
		if distance > 1 {
			direction := rl.Vector2Subtract(mouseOnWorld, circlePos)
			step := rl.Vector2Scale(direction, 0.1*min(distance, maxSpeed)/distance)
			circlePos = rl.Vector2Add(circlePos, step)
		}

		rl.DrawCircleV(circlePos, 50, rl.Yellow)

		rl.EndMode2D()
		rl.EndDrawing()
	}
}
