package main

import (
	"embed"
	"image/color"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed riffic.otf
var fontData embed.FS

const (
	cellSize = 212
	padding  = 10
	fontSize = 40
)

type Position struct {
	X, Y int
}

type Game struct {
	board    uint64
	score    int
	gameOver bool
	newGame  bool
}

// ── Bitboard Layout ──────────────────────────────────────────────────────────
//
// 4×4 grid packed into one uint64. Each tile = 4 bits (log2 value).
//   0=empty, 1=2, 2=4, 3=8, ..., 17=131072
//
//   Row 0: bits  0–15     Row 1: bits 16–31
//   Row 2: bits 32–47     Row 3: bits 48–63
//
// Position (row, col) → bit offset = row*16 + col*4

// ── Lookup Tables ────────────────────────────────────────────────────────────

const rowLookupSize = 1 << 16

var (
	rowLookup    [rowLookupSize]uint16
	rowScore     [rowLookupSize]int
	rowMergeable [rowLookupSize]bool
)

func mergeRow(h uint16) (uint16, int) {
	var tiles [4]int
	for i := range 4 {
		tiles[i] = int((h >> (i * 4)) & 0xF)
	}
	var compact [4]int
	n := 0
	for _, v := range tiles {
		if v != 0 {
			compact[n] = v
			n++
		}
	}
	var merged [4]int
	pos := 0
	score := 0
	for i := 0; i < n; i++ {
		if i+1 < n && compact[i] == compact[i+1] {
			merged[pos] = compact[i] + 1
			score += 1 << merged[pos]
			i++
		} else {
			merged[pos] = compact[i]
		}
		pos++
	}
	var result uint16
	for i := range 4 {
		result |= uint16(merged[i]) << (i * 4)
	}
	return result, score
}

func init() {
	for h := range rowLookupSize {
		rowLookup[h], rowScore[h] = mergeRow(uint16(h))
	}
	for h := range rowLookupSize {
		for i := range 3 {
			a := (h >> (i * 4)) & 0xF
			b := (h >> ((i + 1) * 4)) & 0xF
			if a != 0 && a == b {
				rowMergeable[h] = true
				break
			}
		}
	}
}

// ── Precomputed Tile Data ────────────────────────────────────────────────────

var tileTexts = [18]string{
	"", "2", "4", "8", "16", "32", "64", "128", "256",
	"512", "1024", "2048", "4096", "8192", "16384", "32768", "65536", "131072",
}

var tileBG [18]color.RGBA
var tileFG [18]color.RGBA

func initTileColors() {
	dark := color.RGBA{R: 0x77, G: 0x6e, B: 0x65, A: 0xff}
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	tileBG[0] = rl.GetColor(0xeee4da59)
	tileBG[1] = rl.GetColor(0xeee4daff)
	tileBG[2] = rl.GetColor(0xede0c8ff)
	tileBG[3] = rl.GetColor(0xf2b179ff)
	tileBG[4] = rl.GetColor(0xf59563ff)
	tileBG[5] = rl.GetColor(0xf67c5fff)
	tileBG[6] = rl.GetColor(0xf65e3bff)
	tileBG[7] = rl.GetColor(0xedcf72ff)
	for i := 8; i <= 17; i++ {
		tileBG[i] = tileBG[7]
	}
	tileFG[1] = dark
	tileFG[2] = dark
	for i := 3; i <= 17; i++ {
		tileFG[i] = white
	}
}

// ── Bitboard Helpers ─────────────────────────────────────────────────────────

func tileAt(board uint64, pos int) int {
	return int((board >> (pos * 4)) & 0xF)
}

func setTileAt(board *uint64, pos int, val int) {
	*board &^= uint64(0xF) << (pos * 4)
	*board |= uint64(val) << (pos * 4)
}

func extractRow(board uint64, row int) uint16 {
	return uint16((board >> (row * 16)) & 0xFFFF)
}

func setRowBits(board *uint64, row int, val uint16) {
	shift := row * 16
	*board &^= uint64(0xFFFF) << shift
	*board |= uint64(val) << shift
}

func reverseRow(h uint16) uint16 {
	return ((h & 0xF) << 12) |
		(((h >> 4) & 0xF) << 8) |
		(((h >> 8) & 0xF) << 4) |
		((h >> 12) & 0xF)
}

func transpose(board uint64) uint64 {
	var result uint64
	for r := range 4 {
		for c := range 4 {
			tile := (board >> (r*16 + c*4)) & 0xF
			result |= tile << (c*16 + r*4)
		}
	}
	return result
}

// ── Empty Cells (stack-allocated, zero heap) ─────────────────────────────────

type emptyCellsResult struct {
	cells [16]Position
	count int
}

func findEmptyCells(board uint64) emptyCellsResult {
	var r emptyCellsResult
	for i := range 16 {
		if tileAt(board, i) == 0 {
			r.cells[r.count] = Position{i / 4, i % 4}
			r.count++
		}
	}
	return r
}

// ── Moves ────────────────────────────────────────────────────────────────────

func (g *Game) doMoveLeft() (bool, int) {
	moved := false
	scoreDelta := 0
	for r := range 4 {
		h := extractRow(g.board, r)
		newH := rowLookup[h]
		if newH != h {
			moved = true
			scoreDelta += rowScore[h]
		}
		setRowBits(&g.board, r, newH)
	}
	return moved, scoreDelta
}

func (g *Game) doMoveRight() (bool, int) {
	moved := false
	scoreDelta := 0
	for r := range 4 {
		h := extractRow(g.board, r)
		revH := reverseRow(h)
		revResult := rowLookup[revH]
		newH := reverseRow(revResult)
		if newH != h {
			moved = true
			scoreDelta += rowScore[revH]
		}
		setRowBits(&g.board, r, newH)
	}
	return moved, scoreDelta
}

func (g *Game) doMoveUp() (bool, int) {
	g.board = transpose(g.board)
	moved, score := g.doMoveLeft()
	g.board = transpose(g.board)
	return moved, score
}

func (g *Game) doMoveDown() (bool, int) {
	g.board = transpose(g.board)
	moved, score := g.doMoveRight()
	g.board = transpose(g.board)
	return moved, score
}

// ── Game Logic ───────────────────────────────────────────────────────────────

func canMerge(board uint64) bool {
	for r := range 4 {
		if rowMergeable[extractRow(board, r)] {
			return true
		}
	}
	t := transpose(board)
	for r := range 4 {
		if rowMergeable[extractRow(t, r)] {
			return true
		}
	}
	return false
}

func randomTileValue() int {
	if rand.Float64() < 0.9 {
		return 1
	}
	return 2
}

func addRandomTile(board uint64) uint64 {
	empty := findEmptyCells(board)
	if empty.count == 0 {
		return board
	}
	p := empty.cells[rand.Intn(empty.count)]
	setTileAt(&board, p.X*4+p.Y, randomTileValue())
	return board
}

func (g *Game) move(dir int) bool {
	var moved bool
	var scoreDelta int
	switch dir {
	case rl.KeyLeft:
		moved, scoreDelta = g.doMoveLeft()
	case rl.KeyRight:
		moved, scoreDelta = g.doMoveRight()
	case rl.KeyUp:
		moved, scoreDelta = g.doMoveUp()
	case rl.KeyDown:
		moved, scoreDelta = g.doMoveDown()
	}
	if moved {
		g.score += scoreDelta
		g.board = addRandomTile(g.board)
		return true
	}
	empty := findEmptyCells(g.board)
	if empty.count == 0 && !canMerge(g.board) {
		g.gameOver = true
	}
	return false
}

func NewGame() *Game {
	g := &Game{}
	g.Reset()
	return g
}

func (g *Game) Reset() {
	g.board = 0
	g.gameOver = false
	g.newGame = true
	g.score = 0
}

// ── Rendering ────────────────────────────────────────────────────────────────

func renderGrid(board uint64, cellSize, padding int, font rl.Font, fontSize int, scale float32) {
	cs := float32(cellSize) * scale
	pad := float32(padding) * scale

	rl.ClearBackground(rl.GetColor(0xbbada0ff))

	for r := range 4 {
		for c := range 4 {
			x := float32(c)*cs + pad
			y := float32(r)*cs + pad
			lv := tileAt(board, r*4+c)
			rect := rl.Rectangle{X: x, Y: y, Width: cs - pad*2, Height: cs - pad*2}
			rl.DrawRectangleRounded(rect, 0.2*scale, 8, tileBG[lv])
			if lv == 0 {
				continue
			}
			txtSize := float32(fontSize) * scale
			tw := rl.MeasureTextEx(font, tileTexts[lv], txtSize, 2).X
			rl.DrawTextEx(font, tileTexts[lv], rl.Vector2{
				X: rect.X + (rect.Width-tw)/2,
				Y: rect.Y + (rect.Height-txtSize)/2,
			}, txtSize, 2, tileFG[lv])
		}
	}
}

// ── Main ─────────────────────────────────────────────────────────────────────

func main() {
	rl.SetConfigFlags(rl.FlagWindowHighdpi)
	screenW := int32(850)
	screenH := int32(850)
	rl.InitWindow(screenW, screenH, "2048")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	initTileColors()
	fontBytes, _ := fontData.ReadFile("riffic.otf")
	font := rl.LoadFontFromMemory("riffic.otf", fontBytes, int32(len(fontBytes)), nil)
	game := NewGame()

	for !rl.WindowShouldClose() {
		if game.gameOver {
			rl.BeginDrawing()
			renderGrid(game.board, cellSize, padding, font, fontSize, 1.0)
			rl.DrawRectangle(0, 0, screenW, screenH, rl.Fade(rl.Black, 0.5))

			boxW, boxH := float32(360), float32(200)
			box := rl.Rectangle{
				X: float32(screenW)/2 - boxW/2, Y: float32(screenH)/2 - boxH/2,
				Width: boxW, Height: boxH,
			}
			rl.DrawRectangleRounded(box, 0.18, 8, rl.Fade(rl.Gray, 0.35))
			rl.DrawRectangleRoundedLines(box, 0.18, 8, rl.Gold)

			title := "GAME OVER"
			titleSize := float32(44)
			tw := rl.MeasureTextEx(font, title, titleSize, 2).X
			rl.DrawTextEx(font, title, rl.Vector2{X: box.X + (box.Width-tw)/2, Y: box.Y + 28}, titleSize, 2, rl.White)

			restart := "Press R to restart"
			rw := rl.MeasureTextEx(font, restart, float32(fontSize/2), 2).X
			rl.DrawTextEx(font, restart, rl.Vector2{X: box.X + (box.Width-float32(rw))/2, Y: box.Y + 110}, float32(fontSize/2), 2, rl.White)

			if rl.GetKeyPressed() == rl.KeyR {
				game.Reset()
			}
			rl.EndDrawing()
		} else {
			if game.newGame {
				game.board = addRandomTile(game.board)
				game.board = addRandomTile(game.board)
				game.newGame = false
			}
			rl.BeginDrawing()
			renderGrid(game.board, cellSize, padding, font, fontSize, 1.0)
			if key := rl.GetKeyPressed(); key != 0 {
				game.move(int(key))
			}
			rl.EndDrawing()
		}
	}
}
