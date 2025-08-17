package main

import (
	"fmt"
	"image/color"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func randomTileValue() int {
	if rand.Float64() < 0.9 { // 90% probability
		return 2
	} // 10% probability
	return 4
}

type emptyPosition struct {
	xPos int
	yPos int
}

func genRandomIndex() int {
	from := 0
	until := 3
	randomNum := rand.Intn(until-from+1) + from // Random number in [n, m]
	return randomNum
}

func genRandomTile(zeros []emptyPosition) (emptyPosition, int) {
	randTile := rand.Intn(len(zeros))
	return zeros[randTile], randomTileValue()
}

func getTileColor(val int) color.RGBA {
	var tileColor color.RGBA
	switch val {
	case 0:
		// #776e65
		tileColor = rl.GetColor(0xeee4da59)
	case 2:
		// #eee4da
		tileColor = rl.GetColor(0xeee4daff)
	case 4:
		//#ede0c8
		tileColor = rl.GetColor(0xede0c8ff)
	case 8:
		// #f2b179
		tileColor = rl.GetColor(0xf2b179ff)
	case 16:
		// #f59563
		tileColor = rl.GetColor(0xf59563ff)
	case 32:
		tileColor = rl.GetColor(0xf67c5fff)
	case 64:
		// #f65e3b
		tileColor = rl.GetColor(0xf65e3bff)
	case 128:
		// #edcf72
		tileColor = rl.GetColor(0xedcf72ff)
	case 256:
		tileColor = rl.GetColor(0xedcf72ff)
	default:
		tileColor = rl.GetColor(0xedcf72ff)
	}
	return tileColor
}

// renderScene draws the grid scaled by `scale` (1.0 = full screen).
// Use scale = 1.0 for normal screen rendering.
// Use scale = float32(rtWidth)/float32(screenW) when rendering into a smaller RT.
func renderScene(grid [][]int, cellSize, padding int, font rl.Font, fontSize int, scale float32) {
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
			tileColor := getTileColor(val)
			rect := rl.Rectangle{
				X:      x,
				Y:      y,
				Width:  cs - pad*2,
				Height: cs - pad*2,
			}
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

			if val > 4 {
				rl.DrawTextEx(font, text, rl.Vector2{X: textX, Y: textY}, txtSize, 2, rl.White)
			} else {
				rl.DrawTextEx(font, text, rl.Vector2{X: textX, Y: textY}, txtSize, 2, rl.GetColor(0x776e65ff))
			}
		}
	}
}

func main() {
	fmt.Println("let's go 2048")
	rl.SetConfigFlags(rl.FlagWindowHighdpi)
	screenW := int32(850)
	screenH := int32(850)
	rl.InitWindow(screenW, screenH, "2048")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	initCol, initRow := 4, 4
	grid := make([][]int, initRow)
	for i := range grid {
		grid[i] = make([]int, initCol)
	}

	// todo: move to options...
	rl.SetTargetFPS(60)

	// options
	font := rl.LoadFont("riffic.otf")
	fontSize := 40
	cellSize := 212
	padding := 10
	startFlag := true
	gameOver := false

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
		if gameOver {
			// Render full scene into tiny RT but scaled properly
			scaleSmall := float32(rtSmall.Texture.Width) / float32(screenW)
			rl.BeginTextureMode(rtSmall)
			renderScene(grid, cellSize, padding, font, fontSize, scaleSmall)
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
			key := rl.GetKeyPressed()
			if key == rl.KeyR {
				gameOver = false
				startFlag = true
				for i := range initRow {
					for j := range initCol {
						grid[i][j] = 0
					}
				}
			}
			rl.EndDrawing()
		} else {
			if startFlag {
				// todo: sometimes cause the same 2 output like 3,2 and 3,2 and one random number
				// i think OK but idk actually
				x := genRandomIndex()
				y := genRandomIndex()
				grid[x][y] = randomTileValue()
				x = genRandomIndex()
				y = genRandomIndex()
				grid[x][y] = randomTileValue()
				startFlag = false
			}
			rl.BeginDrawing()
			renderScene(grid, cellSize, padding, font, fontSize, 1.0)

			newGrid := make([][]int, initRow)
			for i := range newGrid {
				newGrid[i] = make([]int, initCol)
			}

			key := rl.GetKeyPressed()
			switch key {
			case rl.KeyRight:
				// traverse right to left
				canMergeAnywhere := false
				gridChanged := false
				zeros := make([]emptyPosition, 0, initCol*initRow)
				for i := range initRow {
					// todo: change name to last
					last := 0
					newGridColIndex := initCol - 1
					for j := initCol - 1; j >= 0; j-- {
						v := grid[i][j]
						if v == 0 {
							continue
						}
						// Check possible merges with right and down neighbors
						if (j-1 >= 0 && grid[i][j-1] == v) || (i+1 < initRow && grid[i+1][j] == v) {
							if v != 0 { // ignore empty tiles
								canMergeAnywhere = true
							}
						}

						switch last {
						case 0:
							last = v
						case v:
							newGrid[i][newGridColIndex] = last + v
							if newGrid[i][newGridColIndex] != grid[i][newGridColIndex] {
								gridChanged = true
							}
							newGridColIndex--
							last = 0
						default:
							newGrid[i][newGridColIndex] = last
							if last != grid[i][newGridColIndex] {
								gridChanged = true
							}
							newGridColIndex--
							last = v
						}
					}
					// {0, 2, 0, 2},
					// {2, 0, 2, 4},
					if last != 0 {
						newGrid[i][newGridColIndex] = last
						if last != grid[i][newGridColIndex] {
							gridChanged = true
						}
						newGridColIndex--
					}
					// for know empty spaces
					for newGridColIndex >= 0 {
						zeros = append(zeros, emptyPosition{xPos: i, yPos: newGridColIndex})
						newGridColIndex--
					}
				}
				if gridChanged {
					if len(zeros) > 0 {
						e, v := genRandomTile(zeros)
						newGrid[e.xPos][e.yPos] = v
					}
					grid = newGrid
				} else if len(zeros) == 0 && !canMergeAnywhere {
					gameOver = true
				}
			case rl.KeyLeft:
				canMergeAnywhere := false
				gridChanged := false
				zeros := make([]emptyPosition, 0, initCol*initRow)
				for i := range initRow {
					last := 0
					newGridColIndex := 0
					for j := range initCol {
						v := grid[i][j]

						if v == 0 {
							continue
						}

						if (j+1 < initCol && grid[i][j+1] == v) || (i+1 < initRow && grid[i+1][j] == v) {
							if v != 0 { // ignore empty tiles
								canMergeAnywhere = true
							}
						}

						switch last {
						case 0:
							last = v
						case v:
							newGrid[i][newGridColIndex] = last + v
							if newGrid[i][newGridColIndex] != grid[i][newGridColIndex] {
								gridChanged = true
							}
							newGridColIndex++
							last = 0
						default:
							newGrid[i][newGridColIndex] = last
							if last != grid[i][newGridColIndex] {
								gridChanged = true
							}
							newGridColIndex++
							last = v
						}
					}
					if last != 0 {
						newGrid[i][newGridColIndex] = last
						if last != grid[i][newGridColIndex] {
							gridChanged = true
						}
						newGridColIndex++
					}
					// for know empty spaces
					for newGridColIndex < initCol {
						pos := emptyPosition{
							xPos: i,
							yPos: newGridColIndex,
						}
						zeros = append(zeros, pos)
						newGridColIndex++
					}
				}
				if gridChanged {
					if len(zeros) > 0 {
						e, v := genRandomTile(zeros)
						newGrid[e.xPos][e.yPos] = v
					}
					grid = newGrid
				} else if len(zeros) == 0 && !canMergeAnywhere {
					gameOver = true
				}
			case rl.KeyUp:
				fmt.Println("up")
				// traverse upside to down
				/*
					0  4
					2  0
					2  0
					0  0
				*/
				gridChanged := false
				canMergeAnywhere := false
				zeros := make([]emptyPosition, 0, initCol*initRow)
				for j := range initCol {
					last := 0
					newGridRowIndex := 0
					for i := range initRow {
						v := grid[i][j]
						if v == 0 {
							continue
						}

						if (j+1 < initCol && grid[i][j+1] == v) || (i+1 < initRow && grid[i+1][j] == v) {
							if v != 0 { // ignore empty tiles
								canMergeAnywhere = true
							}
						}

						switch last {
						case 0:
							last = v
						case v:
							newGrid[newGridRowIndex][j] = last + v
							if newGrid[newGridRowIndex][j] != grid[newGridRowIndex][j] {
								gridChanged = true
							}
							newGridRowIndex++
							last = 0
						default:
							newGrid[newGridRowIndex][j] = last
							if last != grid[newGridRowIndex][j] {
								gridChanged = true
							}
							newGridRowIndex++
							last = v
						}
					}
					if last != 0 {
						newGrid[newGridRowIndex][j] = last
						if last != grid[newGridRowIndex][j] {
							gridChanged = true
						}
						newGridRowIndex++
					}
					// for know empty spaces
					for newGridRowIndex < initRow {
						pos := emptyPosition{
							xPos: newGridRowIndex,
							yPos: j,
						}
						zeros = append(zeros, pos)
						newGridRowIndex++
					}
				}
				if gridChanged {
					if len(zeros) > 0 {
						e, v := genRandomTile(zeros)
						newGrid[e.xPos][e.yPos] = v
					}
					grid = newGrid
				} else if len(zeros) == 0 && !canMergeAnywhere {
					gameOver = true
				}
			case rl.KeyDown:
				fmt.Println("down")
				// traverse downside to up
				/*
					0  0
					0  0
					2  0
					0  4
				*/
				gridChanged := false
				canMergeAnywhere := false
				zeros := make([]emptyPosition, 0, initCol*initRow)
				for j := range initCol {
					last := 0
					newGridRowIndex := initRow - 1
					for i := initRow - 1; i >= 0; i-- {
						v := grid[i][j]
						if v == 0 {
							continue
						}

						if (i-1 >= 0 && grid[i-1][j] == v) || (j+1 < initCol && grid[i][j+1] == v) {
							canMergeAnywhere = true
						}

						switch last {
						case 0:
							last = v
						case v:
							newGrid[newGridRowIndex][j] = last + v
							if newGrid[newGridRowIndex][j] != grid[newGridRowIndex][j] {
								gridChanged = true
							}
							newGridRowIndex--
							last = 0
						default:
							newGrid[newGridRowIndex][j] = last
							if last != grid[newGridRowIndex][j] {
								gridChanged = true
							}
							newGridRowIndex--
							last = v
						}
					}
					if last != 0 {
						newGrid[newGridRowIndex][j] = last
						if last != grid[newGridRowIndex][j] {
							gridChanged = true
						}
						newGridRowIndex--
					}
					// for know empty spaces
					for newGridRowIndex >= 0 {
						pos := emptyPosition{
							xPos: newGridRowIndex,
							yPos: j,
						}
						zeros = append(zeros, pos)
						newGridRowIndex--
					}
				}
				if gridChanged {
					if len(zeros) > 0 {
						e, v := genRandomTile(zeros)
						newGrid[e.xPos][e.yPos] = v
					}
					grid = newGrid
				} else if len(zeros) == 0 && !canMergeAnywhere {
					gameOver = true
				}
			}
			rl.EndDrawing()
		}
	}
}
