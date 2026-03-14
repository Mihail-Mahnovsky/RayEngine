package main

import (
	"math"

	kmath "github.com/Mihail-Mahnovsky/KMath"
	raylib "github.com/gen2brain/raylib-go/raylib"
)

type Camera struct {
	pos           kmath.Vec2
	delta         kmath.Vec2
	angle         float64
	speed         float64
	rotationSpeed float64
}

func MakeCamera() *Camera {
	return &Camera{
		pos:           kmath.MakeVec2(1.5, 1.5),
		delta:         kmath.MakeVec2(0, 0),
		angle:         0,
		speed:         10.0,
		rotationSpeed: 4.0,
	}
}

func (c *Camera) Move(deltaTime float64) {
	if raylib.IsKeyDown(raylib.KeyA) {
		c.angle -= c.rotationSpeed * deltaTime
	}
	if raylib.IsKeyDown(raylib.KeyD) {
		c.angle += c.rotationSpeed * deltaTime
	}

	c.delta.X = math.Cos(c.angle) * c.speed
	c.delta.Y = math.Sin(c.angle) * c.speed

	if raylib.IsKeyDown(raylib.KeyW) {
		c.pos.X += c.delta.X * deltaTime
		c.pos.Y += c.delta.Y * deltaTime
	}

	if raylib.IsKeyDown(raylib.KeyS) {
		c.pos.X -= c.delta.X * deltaTime
		c.pos.Y -= c.delta.Y * deltaTime
	}
}

func (c *Camera) Draw() {
	raylib.DrawCircle(int32(c.pos.X*64), int32(c.pos.Y*64), 5, raylib.Red)
	raylib.DrawLine(int32(c.pos.X*64), int32(c.pos.Y*64), int32((c.pos.X+math.Cos(c.angle)*0.5)*64), int32((c.pos.Y+math.Sin(c.angle)*0.5)*64), raylib.Red)
}
