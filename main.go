package main

import (
	"fmt"

	raylib "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	w := MakeWorld()
	img := raylib.LoadImage("assets/osaka.jpeg")
	defer raylib.UnloadImage(img)
	var pixeles [225][225]raylib.Color

	for i := 0; i < 225; i += 1 {
		for j := 0; j < 225; j += 1 {
			pixeles[i][j] = raylib.GetImageColor(*img, int32(j), int32(i))
		}
	}

	raylib.InitWindow(screenWidth, screenHeight, "RayEngine")
	raylib.SetTargetFPS(144)

	for !raylib.WindowShouldClose() {
		w.cam.Move(float64(raylib.GetFrameTime()))
		raylib.BeginDrawing()
		raylib.ClearBackground(raylib.RayWhite)
		w.Render(w.ProjectRays(), pixeles)
		raylib.DrawText(fmt.Sprintf("fps : %d", raylib.GetFPS()), 10, 10, 20, raylib.Red)
		raylib.EndDrawing()
	}

	raylib.CloseWindow()
}
