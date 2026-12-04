package main

const chaseRange = 5

func (g *Game) moveEnemies() {
	for _, e := range g.enemies {
		distX := absoluteValue(g.playerX - e.X)
		distY := absoluteValue(g.playerY - e.Y)

		dx := negOrPos(g.playerX - e.X)
		dy := negOrPos(g.playerY - e.Y)

		//if adjacent attack instead of move
		if distX+distY == 1 {
			g.playerHP -= enemyDmg
			continue
		}

		//doesnt notice the player
		if distX+distY > chaseRange {
			continue
		}

		//try one axis and then the other if blocked, starting with the furthest
		if distX > distY {
			if g.tryMoveEnemy(e, dx, 0) {
				continue
			}
			g.tryMoveEnemy(e, 0, dy)
		} else {
			if g.tryMoveEnemy(e, 0, dy) {
				continue
			}
			g.tryMoveEnemy(e, dx, 0)
		}
	}

}

// function to try moving an enemy and return true if it moves
func (g *Game) tryMoveEnemy(e *Enemy, dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return false
	}

	nx, ny := e.X+dx, e.Y+dy

	//cant move if it is a wall
	if !g.isInBounds(nx, ny) {
		return false
	}

	//combat
	if nx == g.playerX && ny == g.playerY {
		return false
	}

	if enemyAt(g.enemies, nx, ny) != nil {
		return false
	}

	e.X, e.Y = nx, ny

	return true
}

func negOrPos(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}
