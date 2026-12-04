package main

import (
	"image/color"

	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	tileSize = 32
	gridW    = 20
	gridH    = 15
)

type Game struct {
	playerX, playerY                 int
	floorImg                         *ebiten.Image
	playerImg                        *ebiten.Image
	tiles                            [][]TileType
	wallImg                          *ebiten.Image
	enemies                          []*Enemy
	enemyImg                         *ebiten.Image
	playerDmg, playerMaxHP, playerHP int
	gameOver                         bool
	level, defeats, lifesteal        int
	choosingUpgrade                  bool
	upgradeChoices                   []Upgrade
	won                              bool
}

func NewGame() *Game {
	floor := ebiten.NewImage(tileSize-1, tileSize-1)
	floor.Fill(color.RGBA{60, 60, 70, 255})

	wall := ebiten.NewImage(tileSize-1, tileSize-1)
	wall.Fill(color.RGBA{0, 0, 0, 0})

	player := ebiten.NewImage(tileSize-8, tileSize-8)
	player.Fill(color.RGBA{200, 200, 60, 255})

	enemy := ebiten.NewImage(tileSize-8, tileSize-8)
	enemy.Fill(color.RGBA{255, 0, 0, 255})

	tiles, startX, startY := NewMap()

	return &Game{
		playerX:     startX,
		playerY:     startY,
		floorImg:    floor,
		playerImg:   player,
		wallImg:     wall,
		tiles:       tiles,
		enemies:     SpawnEnemies(tiles, startX, startY),
		enemyImg:    enemy,
		playerHP:    playerStartHP,
		playerMaxHP: playerStartHP,
		playerDmg:   playerStartDmg,
		level:       1,
	}

}

func (g *Game) Update() error {

	if g.gameOver {
		//restart the game if R is pressed with refreshed map, enemies, and stats
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			*g = *NewGame()
		}
		return nil
	}

	if g.choosingUpgrade {
		g.handleUpgradeInput()
		return nil
	}

	dx, dy := 0, 0

	//grid movement
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		dx = -1
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		dx = 1
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
		dy = -1
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
		dy = 1
	}

	turnTaken := false

	if dx != 0 || dy != 0 {
		nx, ny := g.playerX+dx, g.playerY+dy

		if enemy := enemyAt(g.enemies, nx, ny); enemy != nil {
			g.attackEnemy(enemy) //attack when bumping enemy
			turnTaken = true
		} else if g.isInBounds(nx, ny) {
			g.playerX, g.playerY = nx, ny
			turnTaken = true
		}
	}

	//space to wait a turn
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		turnTaken = true
	}

	if turnTaken {
		g.moveEnemies()
	}

	if g.playerHP <= 0 {
		g.gameOver = true
	} else if len(g.enemies) == 0 {
		g.gameOver = true
		g.won = true
	}

	return nil
}

// edges and walls have collision
func (g *Game) isInBounds(x, y int) bool {
	return x >= 0 && x < gridW && y >= 0 && y < gridH && g.tiles[y][x] != Wall
}

func (g *Game) Draw(screen *ebiten.Image) {

	//floor or wall
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			img := g.floorImg
			if g.tiles[y][x] == Wall {
				img = g.wallImg
			}

			options := &ebiten.DrawImageOptions{}
			options.GeoM.Translate(float64(x*tileSize), float64(y*tileSize))
			screen.DrawImage(img, options)
		}
	}

	//enemies
	for _, e := range g.enemies {
		options := &ebiten.DrawImageOptions{}
		options.GeoM.Translate(float64(e.X*tileSize+4), float64(e.Y*tileSize+4))
		screen.DrawImage(g.enemyImg, options)
	}

	//player
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(float64(g.playerX*tileSize+4), float64(g.playerY*tileSize+4))
	screen.DrawImage(g.playerImg, options)

	//show player hp, attack damage, level, and enemies left
	ebitenutil.DebugPrint(screen, fmt.Sprintf("HP: %d / %d Attack: %d Lvl: %d Enemies: %d", g.playerHP, g.playerMaxHP, g.playerDmg, g.level, len(g.enemies)))

	//level up screen
	if g.choosingUpgrade && !g.gameOver {
		ebitenutil.DebugPrintAt(screen, "LEVEL UP! Press 1, 2, or 3:", 150, 120)
		for i, u := range g.upgradeChoices {
			ebitenutil.DebugPrintAt(screen, fmt.Sprintf(("(%d) %s"), i+1, u.Description), 150, 150+i*20)
		}
	}

	//game over text
	if g.gameOver {
		msg := "GAME OVER"
		if g.won {
			msg = "YOU WIN!"
		}
		ebitenutil.DebugPrintAt(screen, msg+" - Press R to reset", gridW*tileSize/2-90, gridH*tileSize/2)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return gridW * tileSize, gridH * tileSize
}
