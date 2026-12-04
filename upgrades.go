package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"math/rand"
)

const (
	upgradeChoicesDisplayed = 3
	enemyDefeatsNeeded      = 2
)

type Upgrade struct {
	Description string
	Apply       func(g *Game)
}

var upgradeTypes = []Upgrade{
	{"+1 attack", func(g *Game) { g.playerDmg++ }},
	{"+3 Max HP and heal 3", func(g *Game) {
		g.playerMaxHP += 3
		g.heal(3)
	}},
	{"Heal to full HP", func(g *Game) { g.playerHP = g.playerMaxHP }},
	{"+2 attack", func(g *Game) { g.playerDmg += 2 }},
	{"Heal +1 HP when defeating an enemy", func(g *Game) { g.lifesteal++ }},
}

// function to handle giving a choice of random upgrades to the player and pause the game.
func (g *Game) offerUpgrades() {
	g.upgradeChoices = nil
	for _, i := range rand.Perm(len(upgradeTypes))[:upgradeChoicesDisplayed] {
		g.upgradeChoices = append(g.upgradeChoices, upgradeTypes[i])
	}
	g.choosingUpgrade = true
}

// function to handle key input for picking upgrades
func (g *Game) handleUpgradeInput() {
	keys := []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3}

	for i, key := range keys {
		if i < len(g.upgradeChoices) && inpututil.IsKeyJustPressed(key) {
			g.upgradeChoices[i].Apply(g)
			g.upgradeChoices = nil
			g.choosingUpgrade = false
			return
		}
	}
}

// heal and cap healing at max hp
func (g *Game) heal(n int) {
	g.playerHP += n
	if g.playerHP > g.playerMaxHP {
		g.playerHP = g.playerMaxHP
	}
}
