package main

import (
	"math"

	raylib "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

type World struct {
	cam *Camera
	m   Map
}

func MakeWorld() World {
	return World{
		cam: MakeCamera(),
		m:   MakeMap(),
	}
}

func (w *World) ProjectRays() []float64 {
	fov := math.Pi / 3
	numRays := 320
	depths := make([]float64, numRays)

	for ray := 0; ray < numRays; ray++ {
		angle := w.cam.angle - fov/2 + fov*float64(ray)/float64(numRays)

		for d := 0.0; d < 20; d += 0.05 {
			x := w.cam.pos.X + d*math.Cos(angle)
			y := w.cam.pos.Y + d*math.Sin(angle)

			tileX := int(x)
			tileY := int(y)

			if tileX >= 0 && tileX < 16 && tileY >= 0 && tileY < 16 {
				if w.m.M[tileY][tileX] == 1 {
					depths[ray] = d * math.Cos(angle-w.cam.angle)

					raylib.DrawLine(
						int32(w.cam.pos.X*64),
						int32(w.cam.pos.Y*64),
						int32(x*64),
						int32(y*64),
						raylib.Blue,
					)
					break
				}
			} else {
				break
			}
		}
	}

	return depths
}

func (w *World) Render(RayDepths []float64) {
	raylib.DrawRectangle(0, 0, screenWidth, screenHeight/2, raylib.SkyBlue)
	raylib.DrawRectangle(0, screenHeight/2, screenWidth, screenHeight/2, raylib.DarkGreen)

	numRays := float64(len(RayDepths))
	wWidth := float64(screenWidth) / numRays

	for i, depth := range RayDepths {
		if depth < 0.1 {
			depth = 0.1
		}

		lineHeight := float64(screenHeight) / depth
		if lineHeight > float64(screenHeight) {
			lineHeight = float64(screenHeight)
		}

		colorValue := uint8(255 - int(depth*10))
		if colorValue < 50 {
			colorValue = 50
		}

		raylib.DrawRectangleRec(
			raylib.NewRectangle(float32(float64(i)*wWidth), float32(screenHeight/2-int(lineHeight)/2), float32(wWidth)+1.0, float32(lineHeight)),
			raylib.Color{R: colorValue, G: colorValue, B: colorValue, A: 255},
		)
	}
}
