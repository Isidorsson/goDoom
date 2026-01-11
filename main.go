package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"time"

	"golang.org/x/term"
)

const (
	screenWidth  = 120
	screenHeight = 40 // Actual pixel rows = screenHeight * 2 due to half-blocks
	fov          = math.Pi / 3
	maxDepth     = 20.0
	minimapSize  = 14
)

// RGB color
type RGB struct {
	R, G, B uint8
}

// Doom-like color palette
var (
	// Wall colors (brown gradient)
	wallColorBright = RGB{210, 180, 140} // Tan
	wallColorDark   = RGB{80, 50, 30}    // Dark brown

	// Wall side colors (slightly redder for contrast)
	wallSideBright = RGB{190, 150, 120}
	wallSideDark   = RGB{60, 35, 25}

	// Ceiling
	ceilColor = RGB{30, 30, 35}

	// Floor colors (gray concrete)
	floorBright = RGB{90, 90, 95}
	floorDark   = RGB{25, 25, 30}
)

// Map
var gameMap = []string{
	"################################################################",
	"#..............................................................#",
	"#..............................................................#",
	"#.......########............#####.....................####.....#",
	"#.......#......#............#...#.....................#..#.....#",
	"#.......#......#............#...#.....................#..#.....#",
	"#.......#......#............#...#.....................####.....#",
	"#.......########............#####.............................#",
	"#..............................................................#",
	"#...........#######...........................................#",
	"#...........#.....#.......##########..........................#",
	"#...........#.....#.......#........#..........................#",
	"#...........#######.......#........#..........................#",
	"#......................#..#........#..........................#",
	"#......................#..##########..........................#",
	"#......................#......................................#",
	"#..............................................................#",
	"#......####................................................#####",
	"#......#..#................................................#...#",
	"#......#..#................................................#...#",
	"#......####.......#####....................................#####",
	"#.................#...#.......................................#",
	"#.................#...#.......................................#",
	"#.................#####.......................................#",
	"#..............................................................#",
	"#..............................................................#",
	"#.....#########................................................#",
	"#.....#.......#.........###########...........................#",
	"#.....#.......#.........#.........#...........................#",
	"#.....#.......#.........#.........#...........................#",
	"#.....#########.........###########...........................#",
	"################################################################",
}

var mapWidth = len(gameMap[0])
var mapHeight = len(gameMap)

var playerX = 2.0
var playerY = 2.0
var playerAngle = 0.0

// Shooting state
var shooting = false
var shootFrame = 0
var ammo = 50
var kills = 0

// Movement state for gun sway
var walkTime = 0.0
var isMoving = false

// Enemy struct
type Enemy struct {
	X, Y    float64
	Alive   bool
	Health  int
	Speed   float64
	HitTime int // For hit flash effect
}

// Enemies list
var enemies = []Enemy{
	{X: 10, Y: 5, Alive: true, Health: 3, Speed: 0.02},
	{X: 20, Y: 10, Alive: true, Health: 3, Speed: 0.02},
	{X: 15, Y: 15, Alive: true, Health: 3, Speed: 0.025},
	{X: 25, Y: 8, Alive: true, Health: 3, Speed: 0.02},
	{X: 30, Y: 20, Alive: true, Health: 3, Speed: 0.03},
	{X: 40, Y: 15, Alive: true, Health: 3, Speed: 0.02},
	{X: 50, Y: 25, Alive: true, Health: 3, Speed: 0.025},
}

// Enemy colors
var (
	enemyRed      = RGB{180, 40, 40}
	enemyDarkRed  = RGB{120, 20, 20}
	enemyBrown    = RGB{100, 60, 40}
	enemyEye      = RGB{255, 255, 100}
	enemyHit      = RGB{255, 255, 255}
)

// Gun colors
var (
	gunMetal      = RGB{70, 70, 80}
	gunMetalLight = RGB{100, 100, 110}
	gunMetalDark  = RGB{40, 40, 50}
	gunHighlight  = RGB{140, 140, 150}
	gunShadow     = RGB{25, 25, 35}
	skinTone      = RGB{210, 160, 130}
	skinDark      = RGB{180, 130, 100}
	skinShadow    = RGB{150, 100, 70}
	transparent   = RGB{0, 0, 0} // Will be skipped

	// Muzzle flash colors
	flashWhite  = RGB{255, 255, 240}
	flashYellow = RGB{255, 220, 100}
	flashOrange = RGB{255, 150, 50}
	flashRed    = RGB{255, 80, 30}
)

// Muzzle flash sprite (drawn above gun when shooting)
var muzzleFlashData = [][]int{
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 1, 1, 2, 2, 1, 1, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 2, 2, 1, 1, 0, 0, 0, 0},
	{0, 0, 0, 0, 1, 2, 2, 3, 3, 4, 4, 3, 3, 2, 2, 1, 0, 0, 0},
	{0, 0, 0, 1, 2, 2, 3, 3, 4, 4, 4, 4, 3, 3, 2, 2, 1, 0, 0},
	{0, 0, 1, 2, 2, 3, 3, 4, 4, 4, 4, 4, 4, 3, 3, 2, 2, 1, 0},
	{0, 0, 1, 2, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 3, 3, 2, 1, 0},
	{0, 0, 0, 1, 2, 3, 3, 4, 4, 4, 4, 4, 4, 3, 3, 2, 1, 0, 0},
	{0, 0, 0, 0, 1, 2, 3, 3, 4, 4, 4, 4, 3, 3, 2, 1, 0, 0, 0},
	{0, 0, 0, 0, 0, 1, 2, 3, 3, 4, 4, 3, 3, 2, 1, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 1, 2, 3, 3, 3, 3, 2, 1, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 1, 2, 2, 2, 2, 1, 0, 0, 0, 0, 0, 0},
}

func getFlashColor(code int) RGB {
	switch code {
	case 1:
		return flashRed
	case 2:
		return flashOrange
	case 3:
		return flashYellow
	case 4:
		return flashWhite
	default:
		return transparent
	}
}

// Doom-style pistol sprite as pixel data (0=transparent, 1-9=colors)
// Much more detailed with hand and proper shading
var gunSpriteData = [][]int{
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 2, 2, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 4, 2, 2, 4, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 4, 4, 2, 2, 4, 4, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 5, 5, 5, 5, 5, 2, 4, 4, 2, 2, 2, 2, 4, 4, 2, 5, 5, 5, 5, 5, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 2, 2, 2, 2, 2, 4, 4, 2, 2, 2, 2, 2, 2, 4, 4, 2, 2, 2, 2, 2, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 4, 4, 4, 4, 4, 4, 4, 2, 2, 2, 2, 2, 2, 2, 2, 4, 4, 4, 4, 4, 4, 4, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 4, 4, 4, 4, 4, 4, 4, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 4, 4, 4, 4, 4, 4, 4, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 2, 4, 4, 4, 4, 4, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 4, 4, 4, 4, 4, 2, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 5, 5, 3, 3, 3, 3, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 5, 5, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 3, 3, 3, 3, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 3, 3, 3, 3, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 3, 3, 3, 3, 2, 2, 2, 2, 3, 3, 3, 3, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 6, 7, 7, 7, 7, 7, 5, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 5, 7, 7, 7, 7, 7, 6, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 7, 7, 7, 6, 6, 6, 7, 7, 5, 3, 3, 3, 3, 3, 3, 3, 3, 5, 7, 7, 6, 6, 6, 7, 7, 7, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 7, 7, 6, 6, 8, 8, 6, 6, 7, 7, 5, 5, 5, 5, 5, 5, 5, 5, 7, 7, 6, 6, 8, 8, 6, 6, 7, 7, 6, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 7, 7, 6, 8, 8, 8, 8, 8, 6, 6, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 6, 6, 8, 8, 8, 8, 8, 6, 7, 7, 6, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 7, 6, 8, 8, 8, 8, 8, 8, 8, 6, 6, 7, 7, 7, 7, 7, 7, 7, 7, 6, 6, 8, 8, 8, 8, 8, 8, 8, 6, 7, 6, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 6, 8, 8, 8, 8, 8, 8, 8, 8, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 8, 8, 8, 8, 8, 8, 8, 8, 6, 6, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 6, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 6, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 6, 6, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 6, 6, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 6, 6, 6, 6, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 6, 6, 6, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}

func getGunColor(code int) RGB {
	switch code {
	case 1:
		return gunShadow
	case 2:
		return gunMetal
	case 3:
		return gunMetalDark
	case 4:
		return gunMetalLight
	case 5:
		return gunHighlight
	case 6:
		return skinShadow
	case 7:
		return skinDark
	case 8:
		return skinTone
	default:
		return transparent
	}
}

func rgb(r, g, b uint8) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}

func rgbBg(r, g, b uint8) string {
	return fmt.Sprintf("\033[48;2;%d;%d;%dm", r, g, b)
}

func lerpColor(c1, c2 RGB, t float64) RGB {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return RGB{
		R: uint8(float64(c1.R) + t*(float64(c2.R)-float64(c1.R))),
		G: uint8(float64(c1.G) + t*(float64(c2.G)-float64(c1.G))),
		B: uint8(float64(c1.B) + t*(float64(c2.B)-float64(c1.B))),
	}
}

func main() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println("Error setting raw mode:", err)
		return
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	fmt.Print("\033[?25l")
	fmt.Print("\033[2J")
	defer fmt.Print("\033[?25h\033[0m")

	inputChan := make(chan byte, 10)
	go func() {
		buf := make([]byte, 1)
		for {
			os.Stdin.Read(buf)
			select {
			case inputChan <- buf[0]:
			default:
			}
		}
	}()

	running := true
	frameCount := 0
	startTime := time.Now()

	// Double-height pixel buffer (using half-block technique)
	pixelHeight := screenHeight * 2
	pixels := make([][]RGB, pixelHeight)
	for i := range pixels {
		pixels[i] = make([]RGB, screenWidth)
	}

	for running {
		isMoving = false
		select {
		case key := <-inputChan:
			moveSpeed := 0.4
			rotSpeed := 0.2
			switch key {
			case 'q', 'Q', 27:
				running = false
			case 'w', 'W':
				newX := playerX + math.Cos(playerAngle)*moveSpeed
				newY := playerY + math.Sin(playerAngle)*moveSpeed
				if !isWall(newX, playerY) {
					playerX = newX
					isMoving = true
				}
				if !isWall(playerX, newY) {
					playerY = newY
					isMoving = true
				}
			case 's', 'S':
				newX := playerX - math.Cos(playerAngle)*moveSpeed
				newY := playerY - math.Sin(playerAngle)*moveSpeed
				if !isWall(newX, playerY) {
					playerX = newX
					isMoving = true
				}
				if !isWall(playerX, newY) {
					playerY = newY
					isMoving = true
				}
			case 'a', 'A':
				playerAngle -= rotSpeed
			case 'd', 'D':
				playerAngle += rotSpeed
			case ' ', 'f', 'F': // Shoot
				if !shooting && ammo > 0 {
					shooting = true
					shootFrame = 0
					ammo--
				}
			}
		default:
		}

		// Update walk animation
		if isMoving {
			walkTime += 0.3
		} else {
			// Slowly return to center
			walkTime *= 0.9
		}

		// Update shooting animation
		if shooting {
			shootFrame++
			if shootFrame > 8 {
				shooting = false
				shootFrame = 0
			}
		}

		// Update enemies - move towards player
		for i := range enemies {
			if !enemies[i].Alive {
				continue
			}

			// Decrease hit flash timer
			if enemies[i].HitTime > 0 {
				enemies[i].HitTime--
			}

			// Calculate direction to player
			dx := playerX - enemies[i].X
			dy := playerY - enemies[i].Y
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist > 0.5 { // Don't get too close
				// Normalize and move
				dx /= dist
				dy /= dist

				newX := enemies[i].X + dx*enemies[i].Speed
				newY := enemies[i].Y + dy*enemies[i].Speed

				// Check collision with walls
				if !isWall(newX, enemies[i].Y) {
					enemies[i].X = newX
				}
				if !isWall(enemies[i].X, newY) {
					enemies[i].Y = newY
				}
			}
		}

		// Check if shooting hits an enemy (on first frame of shot)
		if shooting && shootFrame == 1 {
			// Find closest enemy in crosshair
			var closestEnemy *Enemy
			closestDist := maxDepth

			for i := range enemies {
				if !enemies[i].Alive {
					continue
				}

				// Check if enemy is roughly in front of player
				dx := enemies[i].X - playerX
				dy := enemies[i].Y - playerY
				dist := math.Sqrt(dx*dx + dy*dy)

				// Calculate angle to enemy
				angleToEnemy := math.Atan2(dy, dx)
				angleDiff := angleToEnemy - playerAngle

				// Normalize angle
				for angleDiff > math.Pi {
					angleDiff -= 2 * math.Pi
				}
				for angleDiff < -math.Pi {
					angleDiff += 2 * math.Pi
				}

				// Check if enemy is within ~15 degrees of center and closer than current closest
				if math.Abs(angleDiff) < 0.3 && dist < closestDist {
					closestDist = dist
					closestEnemy = &enemies[i]
				}
			}

			if closestEnemy != nil {
				closestEnemy.Health--
				closestEnemy.HitTime = 5 // Flash white for 5 frames
				if closestEnemy.Health <= 0 {
					closestEnemy.Alive = false
					kills++
				}
			}
		}

		// Clear pixel buffer
		for y := 0; y < pixelHeight; y++ {
			for x := 0; x < screenWidth; x++ {
				pixels[y][x] = RGB{0, 0, 0}
			}
		}

		// Depth buffer for sprite rendering
		depthBuffer := make([]float64, screenWidth)

		// Raycasting
		for x := 0; x < screenWidth; x++ {
			rayAngle := (playerAngle - fov/2.0) + (float64(x)/float64(screenWidth))*fov
			rayDirX := math.Cos(rayAngle)
			rayDirY := math.Sin(rayAngle)

			// DDA raycasting
			mapX := int(playerX)
			mapY := int(playerY)

			deltaDistX := math.Abs(1.0 / rayDirX)
			deltaDistY := math.Abs(1.0 / rayDirY)

			var stepX, stepY int
			var sideDistX, sideDistY float64

			if rayDirX < 0 {
				stepX = -1
				sideDistX = (playerX - float64(mapX)) * deltaDistX
			} else {
				stepX = 1
				sideDistX = (float64(mapX) + 1.0 - playerX) * deltaDistX
			}
			if rayDirY < 0 {
				stepY = -1
				sideDistY = (playerY - float64(mapY)) * deltaDistY
			} else {
				stepY = 1
				sideDistY = (float64(mapY) + 1.0 - playerY) * deltaDistY
			}

			hit := false
			side := 0 // 0 = x-side, 1 = y-side
			distance := 0.0

			for !hit && distance < maxDepth {
				if sideDistX < sideDistY {
					sideDistX += deltaDistX
					mapX += stepX
					side = 0
				} else {
					sideDistY += deltaDistY
					mapY += stepY
					side = 1
				}

				if mapX < 0 || mapX >= mapWidth || mapY < 0 || mapY >= mapHeight {
					hit = true
					distance = maxDepth
				} else if gameMap[mapY][mapX] == '#' {
					hit = true
					if side == 0 {
						distance = sideDistX - deltaDistX
					} else {
						distance = sideDistY - deltaDistY
					}
				}
			}

			// Fisheye correction
			distance *= math.Cos(rayAngle - playerAngle)

			// Store in depth buffer
			depthBuffer[x] = distance

			// Calculate wall height in pixels
			wallHeight := int(float64(pixelHeight) / distance)
			if wallHeight > pixelHeight*2 {
				wallHeight = pixelHeight * 2
			}

			wallTop := (pixelHeight - wallHeight) / 2
			wallBottom := wallTop + wallHeight

			// Calculate wall texture coordinate
			var wallX float64
			if side == 0 {
				wallX = playerY + distance*rayDirY
			} else {
				wallX = playerX + distance*rayDirX
			}
			wallX -= math.Floor(wallX)

			// Draw column
			for y := 0; y < pixelHeight; y++ {
				if y < wallTop {
					// Ceiling with distance shading
					ceilDist := float64(pixelHeight/2-y) / float64(pixelHeight/2)
					shade := 0.3 + 0.7*(1.0-ceilDist)
					pixels[y][x] = RGB{
						uint8(float64(ceilColor.R) * shade),
						uint8(float64(ceilColor.G) * shade),
						uint8(float64(ceilColor.B) * shade),
					}
				} else if y >= wallTop && y < wallBottom {
					// Wall with distance and texture shading
					t := distance / maxDepth

					// Add subtle texture variation
					texY := float64(y-wallTop) / float64(wallHeight)
					texVariation := 1.0 + 0.1*math.Sin(wallX*50)*math.Sin(texY*30)

					var wallColor RGB
					if side == 0 {
						wallColor = lerpColor(wallColorBright, wallColorDark, t)
					} else {
						wallColor = lerpColor(wallSideBright, wallSideDark, t)
					}

					pixels[y][x] = RGB{
						uint8(math.Min(255, float64(wallColor.R)*texVariation)),
						uint8(math.Min(255, float64(wallColor.G)*texVariation)),
						uint8(math.Min(255, float64(wallColor.B)*texVariation)),
					}
				} else {
					// Floor with distance shading
					floorDist := float64(y-pixelHeight/2) / float64(pixelHeight/2)
					t := 1.0 - floorDist
					floorColor := lerpColor(floorBright, floorDark, t)
					pixels[y][x] = floorColor
				}
			}
		}

		// Draw minimap
		minimapX := screenWidth - minimapSize - 3
		minimapStartY := 2
		viewRadius := minimapSize / 2

		for my := 0; my < minimapSize; my++ {
			for mx := 0; mx < minimapSize; mx++ {
				mapViewX := int(playerX) - viewRadius + mx
				mapViewY := int(playerY) - viewRadius + my

				screenX := minimapX + mx
				pixelY := minimapStartY*2 + my

				if screenX >= 0 && screenX < screenWidth && pixelY >= 0 && pixelY < pixelHeight {
					dx := float64(mx) - float64(viewRadius)
					dy := float64(my) - float64(viewRadius)
					distFromCenter := math.Sqrt(dx*dx + dy*dy)

					if distFromCenter < 1.0 {
						// Player (red)
						pixels[pixelY][screenX] = RGB{255, 50, 50}
					} else if mapViewX >= 0 && mapViewX < mapWidth && mapViewY >= 0 && mapViewY < mapHeight {
						if gameMap[mapViewY][mapViewX] == '#' {
							pixels[pixelY][screenX] = RGB{180, 130, 80} // Wall
						} else {
							pixels[pixelY][screenX] = RGB{40, 40, 45} // Empty
						}
					}
				}
			}
		}

		// Draw enemies as sprites
		for _, enemy := range enemies {
			if !enemy.Alive {
				continue
			}

			// Calculate enemy position relative to player
			dx := enemy.X - playerX
			dy := enemy.Y - playerY
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < 0.5 || dist > maxDepth {
				continue // Too close or too far
			}

			// Calculate angle to enemy
			angleToEnemy := math.Atan2(dy, dx)
			angleDiff := angleToEnemy - playerAngle

			// Normalize angle difference
			for angleDiff > math.Pi {
				angleDiff -= 2 * math.Pi
			}
			for angleDiff < -math.Pi {
				angleDiff += 2 * math.Pi
			}

			// Check if enemy is in field of view
			if math.Abs(angleDiff) > fov/2+0.2 {
				continue
			}

			// Calculate screen X position
			screenXPos := (0.5 + angleDiff/fov) * float64(screenWidth)

			// Calculate sprite size based on distance
			spriteHeight := int(float64(pixelHeight) / dist * 0.8)
			spriteWidth := spriteHeight / 2
			if spriteHeight > pixelHeight {
				spriteHeight = pixelHeight
			}
			if spriteWidth < 4 {
				spriteWidth = 4
			}

			// Calculate screen positions
			spriteTop := (pixelHeight - spriteHeight) / 2
			spriteBottom := spriteTop + spriteHeight
			spriteLeft := int(screenXPos) - spriteWidth/2
			spriteRight := spriteLeft + spriteWidth

			// Draw enemy sprite (simple demon-like shape)
			for sx := spriteLeft; sx < spriteRight; sx++ {
				if sx < 0 || sx >= screenWidth {
					continue
				}

				// Check depth buffer - only draw if in front of walls
				if dist >= depthBuffer[sx] {
					continue
				}

				// Calculate relative X position in sprite (0 to 1)
				relX := float64(sx-spriteLeft) / float64(spriteWidth)

				for sy := spriteTop; sy < spriteBottom; sy++ {
					if sy < 0 || sy >= pixelHeight {
						continue
					}

					// Calculate relative Y position in sprite (0 to 1)
					relY := float64(sy-spriteTop) / float64(spriteHeight)

					// Simple demon shape
					var color RGB
					isPixel := false

					// Body (oval shape)
					centerX := 0.5
					centerY := 0.55
					radiusX := 0.35
					radiusY := 0.4

					distFromCenter := math.Pow((relX-centerX)/radiusX, 2) + math.Pow((relY-centerY)/radiusY, 2)

					if distFromCenter < 1.0 {
						isPixel = true
						// Body shading
						if relX < 0.45 {
							color = enemyDarkRed
						} else {
							color = enemyRed
						}
					}

					// Head (smaller circle on top)
					headY := 0.2
					headRadius := 0.2
					headDist := math.Pow((relX-centerX)/headRadius, 2) + math.Pow((relY-headY)/headRadius, 2)

					if headDist < 1.0 {
						isPixel = true
						color = enemyRed
						if relX < 0.45 {
							color = enemyDarkRed
						}
					}

					// Eyes (two small yellow dots)
					eyeY := 0.18
					leftEyeX := 0.4
					rightEyeX := 0.6
					eyeRadius := 0.06

					leftEyeDist := math.Pow((relX-leftEyeX)/eyeRadius, 2) + math.Pow((relY-eyeY)/eyeRadius, 2)
					rightEyeDist := math.Pow((relX-rightEyeX)/eyeRadius, 2) + math.Pow((relY-eyeY)/eyeRadius, 2)

					if leftEyeDist < 1.0 || rightEyeDist < 1.0 {
						isPixel = true
						color = enemyEye
					}

					// Horns
					if relY < 0.15 {
						hornWidth := 0.08
						leftHornX := 0.3
						rightHornX := 0.7

						if math.Abs(relX-leftHornX) < hornWidth*(0.15-relY)/0.15 ||
							math.Abs(relX-rightHornX) < hornWidth*(0.15-relY)/0.15 {
							isPixel = true
							color = enemyBrown
						}
					}

					if isPixel {
						// Apply hit flash
						if enemy.HitTime > 0 {
							color = enemyHit
						}

						// Distance shading
						shade := 1.0 - (dist / maxDepth * 0.5)
						pixels[sy][sx] = RGB{
							uint8(float64(color.R) * shade),
							uint8(float64(color.G) * shade),
							uint8(float64(color.B) * shade),
						}
					}
				}
			}
		}

		// Draw enemies on minimap too
		for _, enemy := range enemies {
			if !enemy.Alive {
				continue
			}
			emx := int(enemy.X) - int(playerX) + viewRadius
			emy := int(enemy.Y) - int(playerY) + viewRadius
			if emx >= 0 && emx < minimapSize && emy >= 0 && emy < minimapSize {
				screenX := minimapX + emx
				pixelY := minimapStartY*2 + emy
				if screenX >= 0 && screenX < screenWidth && pixelY >= 0 && pixelY < pixelHeight {
					pixels[pixelY][screenX] = RGB{255, 0, 0}
				}
			}
		}

		// Draw gun sprite with proper pixel colors
		gunWidth := len(gunSpriteData[0])
		gunHeight := len(gunSpriteData)

		// Gun sway when walking
		swayX := int(math.Sin(walkTime) * 3)
		swayY := int(math.Abs(math.Sin(walkTime*2)) * 2)

		gunStartX := (screenWidth-gunWidth)/2 + swayX
		gunStartY := pixelHeight - gunHeight - 2 + swayY

		// Add recoil effect when shooting
		gunRecoil := 0
		if shooting && shootFrame < 4 {
			gunRecoil = 4 - shootFrame // Gun kicks up then returns
		}

		for sy := 0; sy < gunHeight; sy++ {
			for sx := 0; sx < gunWidth; sx++ {
				colorCode := gunSpriteData[sy][sx]
				if colorCode == 0 {
					continue // Transparent
				}

				px := gunStartX + sx
				py := gunStartY + sy + gunRecoil

				if px >= 0 && px < screenWidth && py >= 0 && py < pixelHeight {
					pixels[py][px] = getGunColor(colorCode)
				}
			}
		}

		// Draw muzzle flash when shooting (first few frames)
		if shooting && shootFrame < 3 {
			flashWidth := len(muzzleFlashData[0])
			flashHeight := len(muzzleFlashData)
			flashStartX := (screenWidth-flashWidth)/2 + swayX
			flashStartY := gunStartY - flashHeight + 2 + gunRecoil

			// Make flash brighter on first frame
			brightnessMult := 1.0
			if shootFrame == 0 {
				brightnessMult = 1.2
			}

			for fy := 0; fy < flashHeight; fy++ {
				for fx := 0; fx < flashWidth; fx++ {
					colorCode := muzzleFlashData[fy][fx]
					if colorCode == 0 {
						continue
					}

					px := flashStartX + fx
					py := flashStartY + fy

					if px >= 0 && px < screenWidth && py >= 0 && py < pixelHeight {
						flashColor := getFlashColor(colorCode)
						// Apply brightness multiplier
						pixels[py][px] = RGB{
							uint8(math.Min(255, float64(flashColor.R)*brightnessMult)),
							uint8(math.Min(255, float64(flashColor.G)*brightnessMult)),
							uint8(math.Min(255, float64(flashColor.B)*brightnessMult)),
						}
					}
				}
			}

			// Screen flash effect on first frame
			if shootFrame == 0 {
				for y := 0; y < pixelHeight; y++ {
					for x := 0; x < screenWidth; x++ {
						// Add slight yellow tint to whole screen
						pixels[y][x] = RGB{
							uint8(math.Min(255, float64(pixels[y][x].R)*1.1+15)),
							uint8(math.Min(255, float64(pixels[y][x].G)*1.05+10)),
							uint8(math.Min(255, float64(pixels[y][x].B)*0.95)),
						}
					}
				}
			}
		}

		// Render using half-block technique
		var buf bytes.Buffer
		buf.WriteString("\033[H")

		for y := 0; y < screenHeight; y++ {
			topY := y * 2
			bottomY := y*2 + 1

			for x := 0; x < screenWidth; x++ {
				topColor := pixels[topY][x]
				bottomColor := pixels[bottomY][x]

				// Use ▀ (upper half block) with fg=top, bg=bottom
				buf.WriteString(rgb(topColor.R, topColor.G, topColor.B))
				buf.WriteString(rgbBg(bottomColor.R, bottomColor.G, bottomColor.B))
				buf.WriteString("▀")
			}
			buf.WriteString("\033[0m\033[K\r\n")
		}

		// FPS
		frameCount++
		elapsed := time.Since(startTime).Seconds()
		fps := float64(frameCount) / elapsed

		// Status bar
		buf.WriteString("\033[38;2;80;80;80m════════════════════════════════════════════════════════════════════════════════════════════════════════════════════════\033[0m\r\n")
		ammoColor := "\033[38;2;200;200;200m"
		if ammo < 10 {
			ammoColor = "\033[38;2;255;50;50m" // Red when low
		}
		buf.WriteString(fmt.Sprintf("\033[38;2;200;50;50;1mDOOM\033[0m │ \033[38;2;200;50;50mHP:\033[38;2;200;200;200m100 │ \033[38;2;200;200;50mAMMO:%s%d\033[0m │ \033[38;2;100;200;100mKILLS:\033[38;2;200;200;200m%d\033[0m │ \033[38;2;100;100;100mSPACE=Shoot WASD=Move\033[0m │ \033[38;2;100;100;100mFPS:\033[38;2;150;150;150m%.0f\033[K", ammoColor, ammo, kills, fps))

		os.Stdout.Write(buf.Bytes())
		time.Sleep(time.Millisecond * 16) // ~60 FPS target
	}

	fmt.Print("\033[2J\033[H\033[0m")
	fmt.Println("Thanks for playing Terminal Doom!")
}

func isWall(x, y float64) bool {
	mapX := int(x)
	mapY := int(y)
	if mapX < 0 || mapX >= mapWidth || mapY < 0 || mapY >= mapHeight {
		return true
	}
	return gameMap[mapY][mapX] == '#'
}
