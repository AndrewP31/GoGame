# GoGame

Andrew Pfohl
CSC461
DSU
GoGame
https://github.com/AndrewP31/GoGame

project description, required software, dependencies, setup instructions, how to run the project, and GitHub repository link.

Project Description:

This project involves learning a new programming language by building an application with it. I developed a turn based roguelike game in Go, using the Ebitengine library for 2D graphics and input. The game features randomly generated maps made of rooms and hallways between them, grid based movement, enemies that chase the player, combat, and a level up system that lets the player choose an upgrade from a random set. It has win and lose conditions and can be restarted after.

Required Software: Git and Go 1.27.2 or newer, tested on Windows 11

Dependencies: Ebitengine v2 (github.com/hajimehoshi/ebiten/v2), dependencies are in go.mod and are downloaded automatically by Go

Setup:

1. Install Go

2. Get the code by downloading my code or cloning my repo

3. Download the dependencies using: go mod download

How to run:

1. Inside the project folder run: "go run ."

Controls:

Arrow keys to move
Spacebar to wait one turn
1, 2, 3 keys to choose an upgrade after levelling up
R - restart after winning or losing

How to play:

You are the yellow square, enemies are red squares, the gray tiles are floor spaces and the black area is wall.
Each move uses a turn, enemies move after you move. Enemies will chase you when within 5 tiles. Enemies next to you attack instead of moving.
Bump into enemies to attack. Defeat 2 enemies to level up. Choose an upgrade with 1, 2, and 3 keys. The top left of the screen shows your stats.
Defeat all 5 enemies to win, if your HP hits 0 you lose.
Press R key to restart after winning or losing.


