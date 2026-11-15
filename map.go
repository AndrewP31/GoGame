package main

import (
	"math/rand"
)

type TileType int

const (
	Floor TileType = 1
	Wall  TileType = 2
)

const (
	maxRooms     = 30
	minRoomsSize = 4
	maxRoomsSize = 6
)

// rectangle room
type Rect struct {
	X, Y, W, H int
}

func (r Rect) Center() (int, int) {
	return r.X + r.W/2, r.Y + r.H/2
}

func NewMap() ([][]TileType, int, int) {
	//make the room have all walls
	tiles := make([][]TileType, gridH)
	for y := range tiles {
		tiles[y] = make([]TileType, gridW)
		for x := range tiles[y] {
			tiles[y][x] = Wall
		}
	}

	//place rooms
	var rooms []Rect

	for i := 0; i < maxRooms; i++ {
		w := minRoomsSize + rand.Intn(maxRoomsSize-minRoomsSize+1)
		h := minRoomsSize + rand.Intn(maxRoomsSize-minRoomsSize+1)

		x := 1 + rand.Intn(gridW-w-1)
		y := 1 + rand.Intn(gridH-h-1)
		room := Rect{x, y, w, h}

		//check for overlaps
		overlaps := false
		for _, other := range rooms {
			if room.Intersects(other) {
				overlaps = true
				break
			}
		}
		if overlaps {
			continue //skip to next try if there are any
		}

		makeRoom(tiles, room)

		//halls
		//connect to the last room with an L shaped hall
		if len(rooms) > 0 {
			x1, y1 := rooms[len(rooms)-1].Center()
			x2, y2 := room.Center()

			if rand.Intn(2) == 0 {
				roomH(tiles, x1, x2, y1)
				roomV(tiles, x2, y1, y2)
			} else {
				roomV(tiles, x1, y1, y2)
				roomH(tiles, x1, x2, y2)
			}
		}

		rooms = append(rooms, room)

	}

	startX, startY := rooms[0].Center() //center of the first room
	return tiles, startX, startY
}

// function to check for overlaps
func (r Rect) Intersects(o Rect) bool {
	return r.X <= o.X+o.W && r.X+r.W >= o.X && r.Y <= o.Y+o.H && r.Y+r.H >= o.Y
}

// makes a large room of tiles
func makeRoom(tiles [][]TileType, r Rect) {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			tiles[y][x] = Floor
		}
	}
}

// make a horizontal hall
func roomH(tiles [][]TileType, x1, x2, y int) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		tiles[y][x] = Floor
	}
}

// make a vertical hall
func roomV(tiles [][]TileType, x, y1, y2 int) {
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		tiles[y][x] = Floor
	}
}
