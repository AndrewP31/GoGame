package main

import "math/rand"

const (
	numEnemies  = 5
	minDistance = 5
)

type Enemy struct {
	X, Y int
	HP   int
}

//places enemies on random floor tiles away from the player
func SpawnEnemies(tiles [][]TileType, playerX, playerY int) []*Enemy {
	var enemies []*Enemy

	for attempts := 0; attempts < 200 && len(enemies) < numEnemies; attempts++ {
		x := rand.Intn(gridW)
		y := rand.Intn(gridH)

		if tiles[y][x] != Floor {
			continue
		}

		if enemyAt(enemies, x, y) != nil {
			continue
		}

		if absoluteValue(x-playerX)+absoluteValue(y-playerY) < minDistance {
			continue
		}
		enemies = append(enemies, &Enemy{X: x, Y: y, HP: 3})
	}

	return enemies

}

//function to return the enemy at (x,y) or nil if none
func enemyAt(enemies []*Enemy, x, y int) *Enemy {
	for _, e := range enemies {
		if e.X == x && e.Y == y {
			return e
		}
	}

	return nil
}

func absoluteValue(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
