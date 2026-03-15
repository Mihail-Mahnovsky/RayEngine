package main

import (
	"math"

	raylib "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

type Ray struct {
	depth       float64
	hitX        float64
	hitY        float64
	verticalHit bool
}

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

func (w *World) ProjectRays() []Ray {
	fov := math.Pi / 3
	numRays := 320
	depths := make([]Ray, numRays)

	for ray := 0; ray < numRays; ray++ {
		angle := w.cam.angle - fov/2 + fov*float64(ray)/float64(numRays)

		hit := false

		for d := 0.0; d < 30; d += 0.05 {
			x := w.cam.pos.X + d*math.Cos(angle)
			y := w.cam.pos.Y + d*math.Sin(angle)

			hitX := x - math.Floor(x)
			hitY := y - math.Floor(y)

			tileX := int(x)
			tileY := int(y)

			if tileX >= 0 && tileX < 16 && tileY >= 0 && tileY < 16 {
				if w.m.M[tileY][tileX] == 1 {
					dx := math.Min(hitX, 1-hitX)
					dy := math.Min(hitY, 1-hitY)

					vertical := dx < dy

					depths[ray] = Ray{
						depth:       d * math.Cos(angle-w.cam.angle),
						hitX:        hitX,
						hitY:        hitY,
						verticalHit: vertical,
					}
					hit = true
					break
				}
			} else {
				break
			}
		}

		if !hit {
			depths[ray] = Ray{
				depth: 30,
			}
		}
	}

	return depths
}

func (w *World) Render(rays []Ray, texture [225][225]raylib.Color) {
	// sky and floor
	raylib.DrawRectangle(0, 0, screenWidth, screenHeight/2, raylib.SkyBlue)
	raylib.DrawRectangle(0, screenHeight/2, screenWidth, screenHeight/2, raylib.DarkGreen)

	numRays := len(rays)

	textureWidth := 225
	textureHeight := 225

	for i := 0; i < numRays; i++ {
		ray := rays[i]
		screenX := int32(float64(i) * float64(screenWidth) / float64(numRays))
		nextX := int32(float64(i+1) * float64(screenWidth) / float64(numRays))
		columnWidth := nextX - screenX

		if ray.depth <= 0 {
			continue
		}

		if ray.depth < 0.0001 {
			ray.depth = 0.0001
		}

		lineHeight := float64(screenHeight) / ray.depth
		if lineHeight > float64(screenHeight) {
			lineHeight = float64(screenHeight)
		}

		fx := ray.hitX - math.Floor(ray.hitX)
		fy := ray.hitY - math.Floor(ray.hitY)

		var texX int

		if ray.verticalHit {
			texX = int(fy * float64(textureWidth))
		} else {
			texX = int(fx * float64(textureWidth))
		}

		if texX < 0 {
			texX = 0
		}
		if texX >= textureWidth {
			texX = textureWidth - 1
		}

		startY := int32(float64(screenHeight)/2 - lineHeight/2)

		for y := 0; y < int(lineHeight); y++ {

			texY := int(float64(y) * float64(textureHeight) / lineHeight)

			if texY < 0 {
				texY = 0
			}
			if texY >= textureHeight {
				texY = textureHeight - 1
			}

			color := texture[texY][texX]

			screenY := startY + int32(y)

			raylib.DrawRectangle(screenX, screenY, columnWidth, 1, color)
		}
	}
}
