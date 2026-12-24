package chaingame

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestNewBoard(t *testing.T) {

}

func TestBoard_Capacities(t *testing.T) {

}

func TestBoard_Clone(t *testing.T) {
	board := load("RG", "BB")
	clone := board.Clone()

	if !reflect.DeepEqual(clone, board) {
		t.Fatalf("clone: wanted %v, got %v", board, clone)
	}

	clone[0][0] = Blue
	if board[0][0] != Red {
		t.Errorf("clone shares its storage with the original")
	}
}

func TestBoard_ColorTiles(t *testing.T) {

}

func TestBoard_Dimensions(t *testing.T) {

}

func TestBoard_Histogram(t *testing.T) {

}

func TestBoard_Len(t *testing.T) {

}

func TestBoard_Load(t *testing.T) {

}

func TestBoard_Randomize(t *testing.T) {

}

func TestBoard_Remove(t *testing.T) {
	h, w := 20, 10
	board := NewBoard(h, w)
	board.Randomize(AllColors)
	t.Log(board)

	tiles := board.Tiles()
	t.Log(tiles)

	board = board.Remove(tiles[0])

	if board == nil {
		t.Errorf("Removing one tile should not empty the board")
	}

	t.Log("Removing", tiles[0])
	t.Log(board)
}

func TestBoard_RemoveAll(t *testing.T) {
	h, w := 20, 10
	board := NewBoard(h, w)
	board.Randomize(Red)
	t.Log(board)

	tiles := board.Tiles()
	t.Log(tiles)

	board = board.Remove(tiles[0])

	if board.Len() != 0 {
		t.Errorf("Removing all tiles should result in an empty board")
	}

	t.Log("Removing", tiles[0])
	t.Log(board)
}

func TestBoard_String(t *testing.T) {

}

// Tiles is compared with a naive flood fill on many random boards.
func TestBoard_Tiles(t *testing.T) {
	rng := rand.New(rand.NewSource(1))

	for n := range 1000 {
		board := randomBoard(rng)

		got, want := canonical(board.Tiles()), canonical(floodFill(board))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("board #%d %v:\nwanted %v\ngot    %v", n, board, want, got)
		}
	}
}

// Every move of many random games is compared with a naive implementation.
func TestBoard_RemoveGravity(t *testing.T) {
	rng := rand.New(rand.NewSource(2))

	for n := range 1000 {
		board := randomBoard(rng)

		for tiles := board.Tiles(); len(tiles) > 0; tiles = board.Tiles() {
			// Tiles come in random order: sort them to replay the same games.
			sort.Slice(tiles, func(i, j int) bool {
				return canonical(tiles[i : i+1])[0] < canonical(tiles[j : j+1])[0]
			})
			tile := tiles[rng.Intn(len(tiles))]

			want := naiveRemove(board, tile)
			before := fmt.Sprint(rows(board))
			board = board.Remove(tile)

			if got := rows(board); !reflect.DeepEqual(got, want) {
				t.Fatalf("game #%d, removing %v from %s:\nwanted %v\ngot    %v", n, tile, before, want, got)
			}
		}
	}
}

func load(lines ...string) Board {
	board := NewBoard(len(lines), len(lines[0]))
	board.Load(lines)
	return board
}

func randomBoard(rng *rand.Rand) Board {
	board := NewBoard(1+rng.Intn(15), 1+rng.Intn(15))
	colors := 1 + rng.Intn(int(AllColors)-1)

	for _, row := range board {
		for j := range row {
			row[j] = Color(1 + rng.Intn(colors))
		}
	}
	return board
}

// rows copies the cells of a board, an empty board yields no rows.
func rows(b Board) [][]Color {
	out := [][]Color{}
	for _, row := range b {
		out = append(out, append([]Color{}, row...))
	}
	return out
}

// canonical makes sets of tiles comparable.
func canonical(tiles Tiles) []string {
	out := make([]string, 0, len(tiles))
	for _, tile := range tiles {
		blocks := make([]string, 0, len(tile))
		for _, b := range tile {
			blocks = append(blocks, fmt.Sprintf("(%02d,%02d)", b.r, b.c))
		}
		sort.Strings(blocks)
		out = append(out, fmt.Sprint(blocks))
	}
	sort.Strings(out)
	return out
}

// floodFill lists the groups of at least two adjacent blocks of the same color.
func floodFill(b Board) Tiles {
	var tiles Tiles
	seen := make(map[block]bool)

	h, w := b.Dims()
	for r := range h {
		for c := range w {
			if b[r][c] == NoColor || seen[newBlock(r, c)] {
				continue
			}

			seen[newBlock(r, c)] = true
			tile := Tile{newBlock(r, c)}
			for i := 0; i < len(tile); i++ {
				x := tile[i]
				i, j := x.Row(), x.Column()
				for _, next := range [][2]int{{i - 1, j}, {i + 1, j}, {i, j - 1}, {i, j + 1}} {
					if next[0] < 0 || next[0] >= h || next[1] < 0 || next[1] >= w {
						continue
					}
					if y := newBlock(next[0], next[1]); !seen[y] && b[y.r][y.c] == b[r][c] {
						seen[y] = true
						tile = append(tile, y)
					}
				}
			}

			if len(tile) > 1 {
				tiles = append(tiles, tile)
			}
		}
	}
	return tiles
}

// naiveRemove lets blocks fall, then closes empty columns and drops empty rows.
func naiveRemove(b Board, tile Tile) [][]Color {
	h, w := b.Dims()
	removed := make(map[block]bool)
	for _, x := range tile {
		removed[x] = true
	}

	var columns [][]Color // bottom up
	height := 0
	for c := range w {
		var column []Color
		for r := h - 1; r >= 0; r-- {
			if b[r][c] != NoColor && !removed[newBlock(r, c)] {
				column = append(column, b[r][c])
			}
		}
		if len(column) > 0 {
			columns = append(columns, column)
			if len(column) > height {
				height = len(column)
			}
		}
	}

	out := [][]Color{}
	for r := height - 1; r >= 0; r-- {
		row := make([]Color, len(columns))
		for c, column := range columns {
			if r < len(column) {
				row[c] = column[r]
			}
		}
		out = append(out, row)
	}
	return out
}

// A clone has the shape of the board it copies, and the same capacity.
func TestBoard_CloneShrunk(t *testing.T) {
	tests := map[string]Board{
		"one column removed": load("RGB", "RGB"),
		"one row removed":    load("RR", "GB"),
		"emptied":            load("RR", "RR"),
	}

	for name, board := range tests {
		// Remove the red tile.
		for _, tile := range board.Tiles() {
			if board[tile[0].r][tile[0].c] == Red {
				board = board.Remove(tile)
				break
			}
		}
		clone := board.Clone()

		if got, want := rows(clone), rows(board); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: wanted %v, got %v", name, want, got)
		}
		if got, want := clone.Cap(), board.Cap(); got != want {
			t.Errorf("%s: capacity: wanted %d, got %d", name, want, got)
		}
	}
}

// A board keeps its storage through removals: it can be filled again.
func TestBoard_CopyTo(t *testing.T) {
	rng := rand.New(rand.NewSource(5))

	for n := range 200 {
		board := randomBoard(rng)
		scratch := board.Clone()

		for range 3 {
			played := board.CopyTo(scratch)
			if !reflect.DeepEqual(played, board) {
				t.Fatalf("board #%d: wanted %v, got %v", n, board, played)
			}
			for tiles := floodFill(played); len(tiles) > 0; tiles = floodFill(played) {
				played = played.Remove(tiles[0])
			}
		}
	}
}
