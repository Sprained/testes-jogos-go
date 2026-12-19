package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Paddle struct {
	X, Y float32
	W, H float32
}

type Ball struct {
	X, Y   float32
	Size   float32
	VX, VY float32
}

type Game struct {
	left       Paddle
	right      Paddle
	ball       Ball
	scoreLeft  int
	scoreRight int
}

type Side int

const (
	None Side = iota
	Left
	Right
)

const (
	screenWidth  = 640
	screenHeight = 360
	margem       = 20
	paddleW      = 8
	paddleH      = 48
	paddleSpeed  = 3
	ballSize     = 6
	ballSpeedX   = 3
	ballSpeedY   = 2
)

func (p *Paddle) move(up, down ebiten.Key) {
	if ebiten.IsKeyPressed(up) {
		p.Y -= paddleSpeed
	}

	if ebiten.IsKeyPressed(down) {
		p.Y += paddleSpeed
	}

	if p.Y > screenHeight-p.H {
		p.Y = screenHeight - p.H
	}

	if p.Y < 0 {
		p.Y = 0
	}
}

func (b *Ball) reset() {
	b.X = (screenWidth - b.Size) / 2
	b.Y = (screenHeight - b.Size) / 2
	b.VX = -b.VX
}

func newGame() *Game {
	y := float32(screenHeight-paddleH) / 2
	xR := float32(screenWidth - margem - paddleW)

	g := &Game{
		left: Paddle{
			X: margem,
			Y: y,
			W: paddleW,
			H: paddleH,
		},
		right: Paddle{
			X: xR,
			Y: y,
			W: paddleW,
			H: paddleH,
		},
		ball: Ball{
			Size: ballSize,
			VX:   ballSpeedX,
			VY:   ballSpeedY,
		},
		scoreLeft:  0,
		scoreRight: 0,
	}

	g.ball.reset()

	return g
}

func (b *Ball) hits(p Paddle) bool {
	return b.X < p.X+p.W &&
		b.X+b.Size > p.X &&
		b.Y < p.Y+p.H &&
		b.Y+b.Size > p.Y
}

func (b *Ball) update() Side {
	b.X += b.VX
	b.Y += b.VY

	if b.Y > (screenHeight - b.Size) {
		b.Y = screenHeight - b.Size
		b.VY = -b.VY
	} else if b.Y < 0 {
		b.Y = 0
		b.VY = -b.VY
	}

	if b.X < 0 {
		b.reset()
		return Right
	}

	if b.X > (screenWidth - b.Size) {
		b.reset()
		return Left
	}

	return None
}

func (g *Game) Update() error {
	g.left.move(ebiten.KeyW, ebiten.KeyS)
	g.right.move(ebiten.KeyArrowUp, ebiten.KeyArrowDown)

	switch g.ball.update() {
	case Left:
		g.scoreLeft++
	case Right:
		g.scoreRight++
	}

	if g.ball.hits(g.left) {
		g.ball.VX = -g.ball.VX
		g.ball.X = g.left.X + g.left.W
	}
	if g.ball.hits(g.right) {
		g.ball.VX = -g.ball.VX
		g.ball.X = g.right.X - g.ball.Size
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, g.left.X, g.left.Y, g.left.W, g.left.H, color.White, false)
	vector.FillRect(screen, g.right.X, g.right.Y, g.right.W, g.right.H, color.White, false)
	vector.FillRect(screen, g.ball.X, g.ball.Y, g.ball.Size, g.ball.Size, color.White, false)

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d   %d", g.scoreLeft, g.scoreRight), screenWidth/2-20, 10)
}

func (g *Game) Layout(int, int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("Pong")
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
