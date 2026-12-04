package main

const (
	playerStartHP  = 10
	playerStartDmg = 1
	enemyDmg       = 1
)

// function to damage an enemy and remove it if it takes enough damage
func (g *Game) attackEnemy(e *Enemy) {
	e.HP -= g.playerDmg
	if e.HP <= 0 {
		g.removeEnemy(e)

		//defeats count toward levels and heal if the player has the upgrade
		g.defeats++
		g.heal(g.lifesteal)
		if g.defeats%enemyDefeatsNeeded == 0 {
			g.level++
			g.offerUpgrades()
		}
	}
}

// function to delete an enemy from the slice
func (g *Game) removeEnemy(target *Enemy) {
	for i, e := range g.enemies {
		if e == target {
			g.enemies = append(g.enemies[:i], g.enemies[i+1:]...)
			return
		}
	}
}
