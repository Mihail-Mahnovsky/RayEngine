package main

import (
	raylib "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	w := MakeWorld()

	raylib.InitWindow(screenWidth, screenHeight, "RayEngine")
	raylib.SetTargetFPS(60)

	for !raylib.WindowShouldClose() {
		w.cam.Move(float64(raylib.GetFrameTime()))
		raylib.BeginDrawing()
		raylib.ClearBackground(raylib.RayWhite)
		w.Render(w.ProjectRays())
		raylib.EndDrawing()
	}

	raylib.CloseWindow()
}
