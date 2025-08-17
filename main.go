package main

import (
	"fmt"
	"image/color"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	rows     = 4
	cols     = 4
	cellSize = 212
	padding  = 10
	fontSize = 40
)

type Position struct {
	X, Y int
}

type Game struct {
	grid      [][]int
	score     int
	gameOver  bool
	startFlag bool
}

func NewGame() *Game {
	g := &Game{}
	g.Reset()
	return g
}

func (g *Game) Reset() {
	g.grid = make([][]int, rows)
	for i := range g.grid {
		g.grid[i] = make([]int, cols)
	}
	g.gameOver = false
	g.startFlag = true
}

func (g *Game) addRandomTile(emptyTiles []Position) {
	if len(emptyTiles) > 0 {
		randTile := rand.Intn(len(emptyTiles))
		p := emptyTiles[randTile]
		v := randomTileValue()
		g.grid[p.X][p.Y] = v
	}
}

func randomTileValue() int {
	if rand.Float64() < 0.9 { // 90% probability
		return 2
	} // 10% probability
	return 4
}

func genRandomIndex() int {
	from := 0
	until := 3
	randomNum := rand.Intn(until-from+1) + from // Random number in [n, m]
	return randomNum
}

// #776e65
// #eee4da
//#ede0c8
// #f2b179
// #f59563
// #f65e3b
// #edcf72

func getTileColor(val int) color.RGBA {
	colors := map[int]color.RGBA{
		0:   rl.GetColor(0xeee4da59),
		2:   rl.GetColor(0xeee4daff),
		4:   rl.GetColor(0xede0c8ff),
		8:   rl.GetColor(0xf2b179ff),
		16:  rl.GetColor(0xf59563ff),
		32:  rl.GetColor(0xf67c5fff),
		64:  rl.GetColor(0xf65e3bff),
		128: rl.GetColor(0xedcf72ff),
		256: rl.GetColor(0xedcf72ff),
	}

	if c, ok := colors[val]; ok {
		return c
	}
	return rl.GetColor(0xedcf72ff)
}

// renderGrid draws the grid scaled by `scale` (1.0 = full screen).
// Use scale = 1.0 for normal screen rendering.
// Use scale = float32(rtWidth)/float32(screenW) when rendering into a smaller RT.
func renderGrid(grid [][]int, cellSize, padding int, font rl.Font, fontSize int, scale float32) {
	rows := len(grid)
	cols := len(grid[0])

	// scaled sizes (float)
	cs := float32(cellSize) * scale
	pad := float32(padding) * scale

	// Clear background for current render target
	rl.ClearBackground(rl.GetColor(0xbbada0ff))

	for r := range rows {
		for c := range cols {
			x := float32(c)*cs + pad
			y := float32(r)*cs + pad
			val := grid[r][c]
			rect := rl.Rectangle{
				X:      x,
				Y:      y,
				Width:  cs - pad*2,
				Height: cs - pad*2,
			}
			tileColor := getTileColor(val)
			rl.DrawRectangleRounded(rect, 0.2*scale, 8, tileColor)

			if val == 0 {
				continue
			}

			text := fmt.Sprintf("%d", val)
			// scale the font size down for the RT so measured width is correct
			txtSize := float32(fontSize) * scale
			tw := rl.MeasureTextEx(font, text, txtSize, 2).X
			textX := rect.X + (rect.Width-tw)/2
			textY := rect.Y + (rect.Height-txtSize)/2

			textColor := rl.White
			if val <= 4 {
				textColor = rl.GetColor(0x776e65ff)
			}
			rl.DrawTextEx(font, text, rl.Vector2{X: textX, Y: textY}, txtSize, 2, textColor)
		}
	}
}

func (g *Game) move(direction int32) bool {
	newGrid := make([][]int, rows)
	for i := range newGrid {
		newGrid[i] = make([]int, cols)
	}

	moved := false
	var zeros []Position
	var canMergeAnywhere bool

	switch direction {
	case rl.KeyRight:
		fmt.Println("right")
		moved, canMergeAnywhere, zeros = g.moveRight(newGrid)
	case rl.KeyLeft:
		fmt.Println("left")
		moved, canMergeAnywhere, zeros = g.moveLeft(newGrid)
	case rl.KeyUp:
		fmt.Println("up")
		moved, canMergeAnywhere, zeros = g.moveUp(newGrid)
	case rl.KeyDown:
		fmt.Println("down")
		moved, canMergeAnywhere, zeros = g.moveDown(newGrid)
	}

	if moved {
		g.grid = newGrid
		g.addRandomTile(zeros)
	} else if len(zeros) == 0 && !canMergeAnywhere {
		g.gameOver = true
	}

	return moved
}

func (g *Game) moveRight(newGrid [][]int) (bool, bool, []Position) {
	moved := false
	canMergeAnywhere := false
	zeros := make([]Position, 0, cols*rows)
	for i := range rows {
		pos := cols - 1
		last := 0
		for j := cols - 1; j >= 0; j-- {
			v := g.grid[i][j]
			if v == 0 {
				continue
			}
			// 2 0 0 4
			// Check possible merges with right and down neighbors
			if (j-1 >= 0 && g.grid[i][j-1] == v) || (i+1 < rows && g.grid[i+1][j] == v) {
				if v != 0 { // ignore empty tiles
					canMergeAnywhere = true
				}
			}

			switch last {
			case 0:
				last = v
			case v:
				newGrid[i][pos] = last + v
				if newGrid[i][pos] != g.grid[i][pos] {
					moved = true
				}
				pos--
				last = 0
			default:
				newGrid[i][pos] = last
				if last != g.grid[i][pos] {
					moved = true
				}
				pos--
				last = v
			}
		}

		if last != 0 {
			newGrid[i][pos] = last
			if last != g.grid[i][pos] { // Only mark moved if position changed
				moved = true
			}
			pos--
		}

		// for know empty spaces
		for pos >= 0 {
			zeros = append(zeros, Position{X: i, Y: pos})
			pos--
		}
	}
	return moved, canMergeAnywhere, zeros
}

func (g *Game) moveLeft(newGrid [][]int) (bool, bool, []Position) {
	canMergeAnywhere := false
	moved := false
	zeros := make([]Position, 0, cols*rows)
	for i := range rows {
		last := 0
		pos := 0
		for j := range cols {
			v := g.grid[i][j]

			if v == 0 {
				continue
			}

			if (j+1 < cols && g.grid[i][j+1] == v) || (i+1 < rows && g.grid[i+1][j] == v) {
				if v != 0 { // ignore empty tiles
					canMergeAnywhere = true
				}
			}

			switch last {
			case 0:
				last = v
			case v:
				newGrid[i][pos] = last + v
				if newGrid[i][pos] != g.grid[i][pos] {
					moved = true
				}
				pos++
				last = 0
			default:
				newGrid[i][pos] = last
				if last != g.grid[i][pos] {
					moved = true
				}
				pos++
				last = v
			}
		}
		if last != 0 {
			newGrid[i][pos] = last
			if last != g.grid[i][pos] {
				moved = true
			}
			pos++
		}
		// for know empty spaces
		for pos < cols {
			zeros = append(zeros, Position{
				X: i,
				Y: pos,
			})
			pos++
		}
	}
	return moved, canMergeAnywhere, zeros
}

func (g *Game) moveUp(newGrid [][]int) (bool, bool, []Position) {
	// traverse upside to down
	/*
		0  4
		2  0
		2  0
		0  0
	*/
	moved := false
	canMergeAnywhere := false
	zeros := make([]Position, 0, cols*rows)

	for j := range cols {
		last := 0
		pos := 0
		for i := range rows {
			v := g.grid[i][j]
			if v == 0 {
				continue
			}

			if (j+1 < cols && g.grid[i][j+1] == v) || (i+1 < rows && g.grid[i+1][j] == v) {
				if v != 0 { // ignore empty tiles
					canMergeAnywhere = true
				}
			}

			switch last {
			case 0:
				last = v
			case v:
				newGrid[pos][j] = last + v
				if newGrid[pos][j] != g.grid[pos][j] {
					moved = true
				}
				pos++
				last = 0
			default:
				newGrid[pos][j] = last
				if last != g.grid[pos][j] {
					moved = true
				}
				pos++
				last = v
			}
		}
		if last != 0 {
			newGrid[pos][j] = last
			if newGrid[pos][j] != g.grid[pos][j] {
				moved = true
			}
			pos++
		}
		// for know empty spaces
		for pos < rows {
			zeros = append(zeros, Position{
				X: pos,
				Y: j,
			})
			pos++
		}
	}
	return moved, canMergeAnywhere, zeros
}

func (g *Game) moveDown(newGrid [][]int) (bool, bool, []Position) {
	// traverse downside to up
	/*
		0  0
		0  0
		2  0
		0  4
	*/
	moved := false
	canMergeAnywhere := false
	zeros := make([]Position, 0, cols*rows)
	for j := range cols {
		last := 0
		pos := rows - 1
		for i := rows - 1; i >= 0; i-- {
			v := g.grid[i][j]
			if v == 0 {
				continue
			}

			if (i-1 >= 0 && g.grid[i-1][j] == v) || (j+1 < cols && g.grid[i][j+1] == v) {
				canMergeAnywhere = true
			}

			switch last {
			case 0:
				last = v
			case v:
				newGrid[pos][j] = last + v
				if newGrid[pos][j] != g.grid[pos][j] {
					moved = true
				}
				pos--
				last = 0
			default:
				newGrid[pos][j] = last
				if last != g.grid[pos][j] {
					moved = true
				}
				pos--
				last = v
			}
		}
		if last != 0 {
			newGrid[pos][j] = last
			if newGrid[pos][j] != g.grid[pos][j] {
				moved = true
			}
			pos--
		}
		// for know empty spaces
		for pos >= 0 {
			zeros = append(zeros, Position{
				X: pos,
				Y: j,
			})
			pos--
		}
	}
	return moved, canMergeAnywhere, zeros

}

func main() {
	fmt.Println("let's go 2048")
	rl.SetConfigFlags(rl.FlagWindowHighdpi)
	screenW := int32(850)
	screenH := int32(850)
	rl.InitWindow(screenW, screenH, "2048")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	// todo: move to options...
	rl.SetTargetFPS(60)

	// options
	font := rl.LoadFont("riffic.otf")
	game := NewGame()
	// UI / rendering config
	// prepare render textures for blur
	down1 := int32(6) // tiny
	down2 := int32(2) // medium
	rtSmall := rl.LoadRenderTexture(screenW/down1, screenH/down1)
	defer rl.UnloadRenderTexture(rtSmall)
	rtMedium := rl.LoadRenderTexture(screenW/down2, screenH/down2)
	defer rl.UnloadRenderTexture(rtMedium)

	// enable bilinear filtering
	rl.SetTextureFilter(rtSmall.Texture, rl.FilterBilinear)
	rl.SetTextureFilter(rtMedium.Texture, rl.FilterBilinear)

	for !rl.WindowShouldClose() {
		fmt.Println("is gameover", game.gameOver)
		if game.gameOver {
			fmt.Println("hello")
			// todo: put to function
			// renderGameOver(rtSmall, rtMedium, font, screenW, screenH)

			// Render full scene into tiny RT but scaled properly
			scaleSmall := float32(rtSmall.Texture.Width) / float32(screenW)
			rl.BeginTextureMode(rtSmall)
			renderGrid(game.grid, cellSize, padding, font, fontSize, scaleSmall)
			rl.EndTextureMode()

			// Upscale tiny RT into medium RT (smooth by bilinear)
			rl.BeginTextureMode(rtMedium)
			src := rl.Rectangle{X: 0, Y: 0, Width: float32(rtSmall.Texture.Width), Height: -float32(rtSmall.Texture.Height)}
			dst := rl.Rectangle{X: 0, Y: 0, Width: float32(rtMedium.Texture.Width), Height: float32(rtMedium.Texture.Height)}
			rl.DrawTexturePro(rtSmall.Texture, src, dst, rl.Vector2{0, 0}, 0.0, rl.White)
			rl.EndTextureMode()

			// Draw medium RT to screen, overlay + glass box
			rl.BeginDrawing()
			src2 := rl.Rectangle{X: 0, Y: 0, Width: float32(rtMedium.Texture.Width), Height: -float32(rtMedium.Texture.Height)}
			dst2 := rl.Rectangle{X: 0, Y: 0, Width: float32(screenW), Height: float32(screenH)}
			rl.DrawTexturePro(rtMedium.Texture, src2, dst2, rl.Vector2{0, 0}, 0.0, rl.White)

			// dark overlay
			rl.DrawRectangle(0, 0, int32(screenW), int32(screenH), rl.Fade(rl.Black, 0.25))

			// glass box
			boxW, boxH := float32(360.0), float32(200.0)
			box := rl.Rectangle{X: float32(screenW)/2 - boxW/2, Y: float32(screenH)/2 - boxH/2, Width: boxW, Height: boxH}
			rl.DrawRectangleRounded(box, 0.18, 8, rl.Fade(rl.Gray, 0.35))
			rl.DrawRectangleRoundedLines(box, 0.18, 8, rl.Gold)

			title := "GAME OVER"
			titleSize := float32(44)
			tw := rl.MeasureTextEx(font, title, titleSize, 2).X
			rl.DrawTextEx(font, title, rl.Vector2{X: box.X + (box.Width-tw)/2, Y: box.Y + 28}, titleSize, 2, rl.White)

			restart := "Press R to restart"
			rw := rl.MeasureTextEx(font, restart, float32(fontSize/2), 2).X
			rl.DrawTextEx(font, restart, rl.Vector2{X: box.X + (box.Width-float32(rw))/2, Y: box.Y + 110}, float32(fontSize/2), 2, rl.White)
			// todo: refactor
			if rl.GetKeyPressed() == rl.KeyR {
				game.Reset()
			}
			rl.EndDrawing()
		} else {
			if game.startFlag {
				// todo: a bit messy and 2 point can be same spot
				fmt.Println("start")
				x := genRandomIndex()
				y := genRandomIndex()
				fmt.Println(x, y)
				game.grid[x][y] = randomTileValue()
				x = genRandomIndex()
				y = genRandomIndex()
				fmt.Println(x, y)
				game.grid[x][y] = randomTileValue()
				game.startFlag = false
			}

			rl.BeginDrawing()
			renderGrid(game.grid, cellSize, padding, font, fontSize, 1.0)
			if key := rl.GetKeyPressed(); key != 0 {
				game.move(key)
			}
			rl.EndDrawing()
		}
	}
}
