package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600
	gridWidth    = 100
	gridHeight   = 75
	cellSize     = 8
)

type ParticleType int

const (
	Empty ParticleType = iota
	Sand
	Water
	Lava
	Food
	Tree
	Snow
	Wind
	House
	Farm
)

type Particle struct {
	Type     ParticleType
	Color    rl.Color
	Velocity rl.Vector2
	Age      int
}

type Dinosaur struct {
	Position  rl.Vector2
	Velocity  rl.Vector2
	Target    rl.Vector2
	Color     rl.Color
	Size      float32
	Hunger    int
	MaxHunger int
	Age       int
	Direction int // -1 for left, 1 for right
}

type HumanoidState int

const (
	Wandering HumanoidState = iota
	Seeking
	Building
	Farming
	Resting
)

type Humanoid struct {
	Position    rl.Vector2
	Velocity    rl.Vector2
	Target      rl.Vector2
	Color       rl.Color
	Size        float32
	Hunger      int
	MaxHunger   int
	Age         int
	Direction   int
	State       HumanoidState
	BuildTimer  int
	FarmTimer   int
	HomePos     rl.Vector2
	HasHome     bool
	Happiness   int
}

type Simulation struct {
	Grid          [][]Particle
	Buffer        [][]Particle
	MouseMode     ParticleType
	BrushSize     int
	Dinosaurs     []Dinosaur
	Humanoids     []Humanoid
	FoodTimer     int
	TreeTimer     int
	WindForce     rl.Vector2
	SnowTimer     int
	HumanoidTimer int
}

func NewSimulation() *Simulation {
	sim := &Simulation{
		Grid:          make([][]Particle, gridHeight),
		Buffer:        make([][]Particle, gridHeight),
		MouseMode:     Sand,
		BrushSize:     3,
		Dinosaurs:     make([]Dinosaur, 0),
		Humanoids:     make([]Humanoid, 0),
		FoodTimer:     0,
		TreeTimer:     0,
		WindForce:     rl.Vector2{X: 0, Y: 0},
		SnowTimer:     0,
		HumanoidTimer: 0,
	}

	for y := 0; y < gridHeight; y++ {
		sim.Grid[y] = make([]Particle, gridWidth)
		sim.Buffer[y] = make([]Particle, gridWidth)
	}

	// Spawn some initial dinosaurs
	for i := 0; i < 3; i++ {
		dino := Dinosaur{
			Position:  rl.Vector2{X: float32(20 + i*30), Y: float32(gridHeight - 10)},
			Velocity:  rl.Vector2{X: 0, Y: 0},
			Target:    rl.Vector2{X: float32(50), Y: float32(gridHeight - 10)},
			Color:     rl.Color{R: byte(100 + rand.Intn(100)), G: byte(150 + rand.Intn(100)), B: 50, A: 255},
			Size:      2.0 + rand.Float32(),
			Hunger:    50,
			MaxHunger: 100,
			Age:       0,
			Direction: 1,
		}
		sim.Dinosaurs = append(sim.Dinosaurs, dino)
	}

	// Spawn initial humanoids
	for i := 0; i < 8; i++ {
		human := Humanoid{
			Position:   rl.Vector2{X: float32(10 + i*10), Y: float32(gridHeight - 15)},
			Velocity:   rl.Vector2{X: 0, Y: 0},
			Target:     rl.Vector2{X: float32(50), Y: float32(gridHeight - 15)},
			Color:      rl.Color{R: byte(200 + rand.Intn(55)), G: byte(150 + rand.Intn(55)), B: byte(100 + rand.Intn(55)), A: 255},
			Size:       1.0,
			Hunger:     30,
			MaxHunger:  100,
			Age:        0,
			Direction:  1,
			State:      Wandering,
			BuildTimer: 0,
			FarmTimer:  0,
			HomePos:    rl.Vector2{X: -1, Y: -1},
			HasHome:    false,
			Happiness:  50,
		}
		sim.Humanoids = append(sim.Humanoids, human)
	}

	return sim
}

func (s *Simulation) IsValidPosition(x, y int) bool {
	return x >= 0 && x < gridWidth && y >= 0 && y < gridHeight
}

func (s *Simulation) GetParticle(x, y int) Particle {
	if !s.IsValidPosition(x, y) {
		return Particle{Type: Empty}
	}
	return s.Grid[y][x]
}

func (s *Simulation) SetParticle(x, y int, particle Particle) {
	if s.IsValidPosition(x, y) {
		s.Buffer[y][x] = particle
	}
}

func (s *Simulation) SwapParticles(x1, y1, x2, y2 int) {
	if s.IsValidPosition(x1, y1) && s.IsValidPosition(x2, y2) {
		s.Buffer[y1][x1], s.Buffer[y2][x2] = s.Grid[y2][x2], s.Grid[y1][x1]
	}
}

func (s *Simulation) UpdateSand(x, y int) {
	particle := s.Grid[y][x]

	// Try to fall down
	if y < gridHeight-1 && s.GetParticle(x, y+1).Type == Empty {
		s.SetParticle(x, y, Particle{Type: Empty})
		s.SetParticle(x, y+1, particle)
		return
	}

	// Try to fall into water
	if y < gridHeight-1 && s.GetParticle(x, y+1).Type == Water {
		s.SwapParticles(x, y, x, y+1)
		return
	}

	// Sand extinguishes lava (creates more sand and sometimes glass)
	if y < gridHeight-1 && s.GetParticle(x, y+1).Type == Lava {
		if rand.Float32() < 0.1 {
			// 10% chance to create glass when sand meets lava
			s.SetParticle(x, y+1, Particle{
				Type:  Sand, // Treating as special sand for now
				Color: rl.Color{R: 200, G: 255, B: 200, A: 180}, // Glass-like appearance
			})
		} else {
			s.SetParticle(x, y+1, Particle{
				Type:  Sand,
				Color: rl.Color{R: 180, G: 130, B: 80, A: 255}, // Darker sand from cooling lava
			})
		}
		return
	}

	// Try to slide diagonally
	if y < gridHeight-1 {
		leftEmpty := x > 0 && s.GetParticle(x-1, y+1).Type == Empty
		rightEmpty := x < gridWidth-1 && s.GetParticle(x+1, y+1).Type == Empty

		if leftEmpty && rightEmpty {
			if rand.Float32() < 0.5 {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x-1, y+1, particle)
			} else {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x+1, y+1, particle)
			}
			return
		} else if leftEmpty {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x-1, y+1, particle)
			return
		} else if rightEmpty {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x+1, y+1, particle)
			return
		}
	}

	// Stay in place
	s.SetParticle(x, y, particle)
}

func (s *Simulation) UpdateLava(x, y int) {
	particle := s.Grid[y][x]

	// Lava cools down over time when touching water or sand
	neighbors := [][]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}
	coolingChance := float32(0)
	for _, dir := range neighbors {
		nx, ny := x+dir[0], y+dir[1]
		if s.IsValidPosition(nx, ny) {
			neighborType := s.GetParticle(nx, ny).Type
			if neighborType == Water {
				coolingChance += 0.05 // 5% chance per water neighbor
			} else if neighborType == Sand {
				coolingChance += 0.01 // 1% chance per sand neighbor
			}
		}
	}

	if rand.Float32() < coolingChance {
		// Lava cools to sand
		s.SetParticle(x, y, Particle{
			Type:  Sand,
			Color: rl.Color{R: 100, G: 80, B: 60, A: 255}, // Dark cooled sand
		})
		return
	}

	// Lava falls like sand but slower and destroys water
	if y < gridHeight-1 {
		below := s.GetParticle(x, y+1)
		if below.Type == Empty || below.Type == Water {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x, y+1, particle)
			return
		}
	}

	// Lava flows horizontally like water but slower
	if rand.Float32() < 0.7 { // 70% chance to move, making it slower than water
		canMoveLeft := x > 0 && (s.GetParticle(x-1, y).Type == Empty || s.GetParticle(x-1, y).Type == Water)
		canMoveRight := x < gridWidth-1 && (s.GetParticle(x+1, y).Type == Empty || s.GetParticle(x+1, y).Type == Water)

		if canMoveLeft && canMoveRight {
			if rand.Float32() < 0.5 {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x-1, y, particle)
			} else {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x+1, y, particle)
			}
			return
		} else if canMoveLeft {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x-1, y, particle)
			return
		} else if canMoveRight {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x+1, y, particle)
			return
		}

		// Try to flow diagonally down
		if y < gridHeight-1 {
			leftDiag := s.GetParticle(x-1, y+1)
			rightDiag := s.GetParticle(x+1, y+1)
			leftDiagEmpty := x > 0 && (leftDiag.Type == Empty || leftDiag.Type == Water)
			rightDiagEmpty := x < gridWidth-1 && (rightDiag.Type == Empty || rightDiag.Type == Water)

			if leftDiagEmpty && rightDiagEmpty {
				if rand.Float32() < 0.5 {
					s.SetParticle(x, y, Particle{Type: Empty})
					s.SetParticle(x-1, y+1, particle)
				} else {
					s.SetParticle(x, y, Particle{Type: Empty})
					s.SetParticle(x+1, y+1, particle)
				}
				return
			} else if leftDiagEmpty {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x-1, y+1, particle)
				return
			} else if rightDiagEmpty {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x+1, y+1, particle)
				return
			}
		}
	}

	// Stay in place
	s.SetParticle(x, y, particle)
}

func (s *Simulation) UpdateWater(x, y int) {
	particle := s.Grid[y][x]

	// Water evaporates when touching lava
	neighbors := [][]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}
	for _, dir := range neighbors {
		nx, ny := x+dir[0], y+dir[1]
		if s.IsValidPosition(nx, ny) && s.GetParticle(nx, ny).Type == Lava {
			// Create steam effect (remove water)
			if rand.Float32() < 0.3 { // 30% chance to evaporate
				s.SetParticle(x, y, Particle{Type: Empty})
				return
			}
		}
	}

	// Try to fall down
	if y < gridHeight-1 && s.GetParticle(x, y+1).Type == Empty {
		s.SetParticle(x, y, Particle{Type: Empty})
		s.SetParticle(x, y+1, particle)
		return
	}

	// Water flows horizontally
	canMoveLeft := x > 0 && s.GetParticle(x-1, y).Type == Empty
	canMoveRight := x < gridWidth-1 && s.GetParticle(x+1, y).Type == Empty

	if canMoveLeft && canMoveRight {
		if rand.Float32() < 0.5 {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x-1, y, particle)
		} else {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x+1, y, particle)
		}
		return
	} else if canMoveLeft {
		s.SetParticle(x, y, Particle{Type: Empty})
		s.SetParticle(x-1, y, particle)
		return
	} else if canMoveRight {
		s.SetParticle(x, y, Particle{Type: Empty})
		s.SetParticle(x+1, y, particle)
		return
	}

	// Try to flow diagonally down
	if y < gridHeight-1 {
		leftDiagEmpty := x > 0 && s.GetParticle(x-1, y+1).Type == Empty
		rightDiagEmpty := x < gridWidth-1 && s.GetParticle(x+1, y+1).Type == Empty

		if leftDiagEmpty && rightDiagEmpty {
			if rand.Float32() < 0.5 {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x-1, y+1, particle)
			} else {
				s.SetParticle(x, y, Particle{Type: Empty})
				s.SetParticle(x+1, y+1, particle)
			}
			return
		} else if leftDiagEmpty {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x-1, y+1, particle)
			return
		} else if rightDiagEmpty {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(x+1, y+1, particle)
			return
		}
	}

	// Stay in place
	s.SetParticle(x, y, particle)
}

func (s *Simulation) Update() {
	// Copy current state to buffer
	for y := 0; y < gridHeight; y++ {
		copy(s.Buffer[y], s.Grid[y])
	}

	// Update particles from bottom to top, alternating left-right direction
	for y := gridHeight - 1; y >= 0; y-- {
		if y%2 == 0 {
			// Left to right
			for x := 0; x < gridWidth; x++ {
				particle := s.Grid[y][x]
				switch particle.Type {
				case Sand:
					s.UpdateSand(x, y)
				case Water:
					s.UpdateWater(x, y)
				case Lava:
					s.UpdateLava(x, y)
				case Snow:
					s.UpdateSnow(x, y)
				case Wind:
					s.UpdateWind(x, y)
				case Tree:
					s.UpdateTree(x, y)
				case House:
					s.UpdateHouse(x, y)
				case Farm:
					s.UpdateFarm(x, y)
				}
			}
		} else {
			// Right to left
			for x := gridWidth - 1; x >= 0; x-- {
				particle := s.Grid[y][x]
				switch particle.Type {
				case Sand:
					s.UpdateSand(x, y)
				case Water:
					s.UpdateWater(x, y)
				case Lava:
					s.UpdateLava(x, y)
				case Snow:
					s.UpdateSnow(x, y)
				case Wind:
					s.UpdateWind(x, y)
				case Tree:
					s.UpdateTree(x, y)
				case House:
					s.UpdateHouse(x, y)
				case Farm:
					s.UpdateFarm(x, y)
				}
			}
		}
	}

	// Swap buffers
	s.Grid, s.Buffer = s.Buffer, s.Grid

	// Update dinosaurs
	s.UpdateDinosaurs()

	// Update humanoids
	s.UpdateHumanoids()

	// Spawn food occasionally
	s.FoodTimer++
	if s.FoodTimer > 60 { // Every second at 60 FPS
		s.SpawnFood()
		s.FoodTimer = 0
	}

	// Update environmental systems
	s.UpdateEnvironment()
}

func (s *Simulation) SpawnFood() {
	// Spawn food on the ground level where dinosaurs can reach it
	for i := 0; i < 3; i++ {
		x := rand.Intn(gridWidth)

		// Find the ground level at this x position
		groundY := gridHeight - 1
		for y := gridHeight - 1; y >= 0; y-- {
			if s.Grid[y][x].Type != Empty {
				groundY = y - 1
				break
			}
		}

		// Spawn food slightly above ground
		if groundY > 5 {
			s.AddParticle(x, groundY, Food)
		}
	}
}

func (s *Simulation) FindNearestFood(dino *Dinosaur) *rl.Vector2 {
	var nearestFood *rl.Vector2
	minDistance := float32(999999)

	// Search in a reasonable radius around the dinosaur
	dinoX := int(dino.Position.X)
	dinoY := int(dino.Position.Y)
	searchRadius := 30

	for y := dinoY - searchRadius; y <= dinoY + searchRadius; y++ {
		for x := dinoX - searchRadius; x <= dinoX + searchRadius; x++ {
			if s.IsValidPosition(x, y) && s.Grid[y][x].Type == Food {
				foodPos := rl.Vector2{X: float32(x), Y: float32(y)}
				distance := rl.Vector2Distance(dino.Position, foodPos)
				if distance < minDistance {
					minDistance = distance
					nearestFood = &foodPos
				}
			}
		}
	}

	return nearestFood
}

func (s *Simulation) UpdateDinosaurs() {
	for i := range s.Dinosaurs {
		dino := &s.Dinosaurs[i]

		// Increase hunger over time
		dino.Age++
		if dino.Age%180 == 0 { // Every 3 seconds
			dino.Hunger++
			if dino.Hunger > dino.MaxHunger {
				dino.Hunger = dino.MaxHunger
			}
		}

		// Check for other dinosaurs nearby to avoid clustering
		avoidanceForce := rl.Vector2{X: 0, Y: 0}
		for j := range s.Dinosaurs {
			if i != j {
				other := &s.Dinosaurs[j]
				distance := rl.Vector2Distance(dino.Position, other.Position)
				if distance < 8 && distance > 0 { // Too close
					// Push away from other dinosaur
					direction := rl.Vector2Subtract(dino.Position, other.Position)
					direction = rl.Vector2Normalize(direction)
					avoidanceForce = rl.Vector2Add(avoidanceForce, rl.Vector2Scale(direction, 2.0))
				}
			}
		}

		// Find nearest food if hungry
		searching := false
		if dino.Hunger > 20 {
			if food := s.FindNearestFood(dino); food != nil {
				dino.Target = *food
				searching = true
			}
		}

		// If not searching for food, wander around more
		if !searching {
			// More frequent wandering
			if rand.Float32() < 0.05 { // 5% chance per frame
				dino.Target = rl.Vector2{
					X: dino.Position.X + float32(rand.Intn(40) - 20), // Wander nearby
					Y: dino.Position.Y + float32(rand.Intn(20) - 10),
				}

				// Keep target in bounds
				if dino.Target.X < 10 {
					dino.Target.X = 10
				}
				if dino.Target.X >= float32(gridWidth-10) {
					dino.Target.X = float32(gridWidth - 10)
				}
				if dino.Target.Y < 10 {
					dino.Target.Y = 10
				}
				if dino.Target.Y >= float32(gridHeight-10) {
					dino.Target.Y = float32(gridHeight - 10)
				}
			}
		}

		// Move towards target with avoidance
		dx := dino.Target.X - dino.Position.X + avoidanceForce.X
		dy := dino.Target.Y - dino.Position.Y + avoidanceForce.Y

		distance := dx*dx + dy*dy
		if distance > 1 { // If not at target
			speed := float32(0.3) // Slower movement
			if searching {
				speed = 0.6 // Faster when hungry
			}

			// Normalize movement
			length := float32(math.Sqrt(float64(distance)))
			if length > 0 {
				dx /= length
				dy /= length
			}

			if dx > 0.1 {
				dino.Direction = 1
				dino.Velocity.X = speed * dx
			} else if dx < -0.1 {
				dino.Direction = -1
				dino.Velocity.X = speed * dx
			} else {
				dino.Velocity.X *= 0.8 // Friction
			}

			dino.Velocity.Y = speed * dy
		} else {
			dino.Velocity.X *= 0.9 // Apply friction
			dino.Velocity.Y *= 0.9

			// Check if we reached food and eat it
			targetX := int(dino.Target.X)
			targetY := int(dino.Target.Y)
			if s.IsValidPosition(targetX, targetY) && s.Grid[targetY][targetX].Type == Food {
				s.Grid[targetY][targetX] = Particle{Type: Empty} // Eat the food
				dino.Hunger -= 30
				if dino.Hunger < 0 {
					dino.Hunger = 0
				}
			}
		}

		// Update position
		dino.Position.X += dino.Velocity.X
		dino.Position.Y += dino.Velocity.Y

		// Keep dinosaurs within bounds with soft boundaries
		if dino.Position.X < 5 {
			dino.Position.X = 5
			dino.Velocity.X = 0.5
			dino.Direction = 1
		}
		if dino.Position.X >= float32(gridWidth-5) {
			dino.Position.X = float32(gridWidth - 5)
			dino.Velocity.X = -0.5
			dino.Direction = -1
		}
		if dino.Position.Y < 5 {
			dino.Position.Y = 5
			dino.Velocity.Y = 0.5
		}
		if dino.Position.Y >= float32(gridHeight-5) {
			dino.Position.Y = float32(gridHeight - 5)
			dino.Velocity.Y = -0.5
		}
	}
}

func (s *Simulation) UpdateEnvironment() {
	// Update wind patterns (more dynamic)
	s.TreeTimer++
	timeScale := float64(s.TreeTimer) * 0.01
	s.WindForce.X = float32(math.Sin(timeScale)*2.0 + math.Sin(timeScale*3.0)*0.5)
	s.WindForce.Y = float32(math.Cos(timeScale*1.5)*0.3)

	// Seasonal cycles (every 20 seconds = 1 season)
	season := (s.TreeTimer / 1200) % 4

	// Tree growing (affected by season)
	if s.TreeTimer%90 == 0 { // Every 1.5 seconds
		growthMultiplier := 1.0
		if season == 1 { // Spring
			growthMultiplier = 2.0
		} else if season == 3 { // Winter
			growthMultiplier = 0.3
		}

		for i := 0; i < int(float64(3)*growthMultiplier); i++ {
			s.TryGrowTrees()
		}
	}

	// Weather systems based on season
	s.SnowTimer++
	if season == 3 { // Winter - more snow
		if s.SnowTimer > 15 && rand.Float32() < 0.3 {
			s.SpawnSnow()
			s.SnowTimer = 0
		}
	} else if season == 1 { // Spring - occasional rain (water)
		if s.SnowTimer > 45 && rand.Float32() < 0.15 {
			s.SpawnRain()
			s.SnowTimer = 0
		}
	} else { // Summer/Fall - less weather
		if s.SnowTimer > 60 && rand.Float32() < 0.05 {
			s.SpawnSnow()
			s.SnowTimer = 0
		}
	}

	// Natural disasters occasionally
	if s.TreeTimer%3600 == 0 && rand.Float32() < 0.3 { // Every minute, 30% chance
		s.SpawnNaturalDisaster()
	}
}

func (s *Simulation) TryGrowTrees() {
	for attempts := 0; attempts < 5; attempts++ {
		x := rand.Intn(gridWidth)
		y := gridHeight - 1

		// Find ground level
		for y > 0 && s.Grid[y][x].Type == Empty {
			y--
		}
		y-- // Place tree above ground

		if y > 0 && y < gridHeight-10 && s.IsValidPosition(x, y) {
			// Check if conditions are right for tree growth
			hasWater := false
			hasSoil := false
			hasExistingTree := false
			waterCount := 0
			soilCount := 0

			// Check nearby for water, sand (soil), and existing trees
			for dy := 0; dy < 4; dy++ {
				for dx := -3; dx <= 3; dx++ {
					checkX, checkY := x+dx, y+dy
					if s.IsValidPosition(checkX, checkY) {
						particle := s.Grid[checkY][checkX]
						if particle.Type == Water {
							hasWater = true
							waterCount++
						}
						if particle.Type == Sand {
							hasSoil = true
							soilCount++
						}
						if particle.Type == Tree && dx*dx+dy*dy < 9 { // Within 3 units
							hasExistingTree = true
						}
					}
				}
			}

			// Enhanced conditions: need water, soil, not too close to other trees
			// More water and soil = higher chance
			growthChance := float32(waterCount*soilCount) / 50.0
			if hasWater && hasSoil && !hasExistingTree && s.Grid[y][x].Type == Empty && rand.Float32() < growthChance {
				s.GrowTree(x, y)
			}
		}
	}
}

func (s *Simulation) GrowTree(startX, startY int) {
	// Grow trunk upward
	height := 5 + rand.Intn(8)
	for i := 0; i < height; i++ {
		y := startY - i
		if s.IsValidPosition(startX, y) && s.Grid[y][startX].Type == Empty {
			s.AddParticle(startX, y, Tree) // Trunk
		}
	}

	// Add branches and leaves
	for i := height - 3; i < height; i++ {
		y := startY - i
		for dx := -2; dx <= 2; dx++ {
			for dy := -1; dy <= 1; dy++ {
				x := startX + dx
				leafY := y + dy
				if s.IsValidPosition(x, leafY) && s.Grid[leafY][x].Type == Empty {
					if rand.Float32() < 0.6 { // 60% chance for leaves
						s.AddParticle(x, leafY, Tree) // Leaves
					}
				}
			}
		}
	}
}

func (s *Simulation) SpawnSnow() {
	for i := 0; i < 5; i++ {
		x := rand.Intn(gridWidth)
		y := 0
		s.AddParticle(x, y, Snow)
	}
}

func (s *Simulation) SpawnRain() {
	for i := 0; i < 8; i++ {
		x := rand.Intn(gridWidth)
		y := 0
		s.AddParticle(x, y, Water)
	}
}

func (s *Simulation) SpawnNaturalDisaster() {
	disasterType := rand.Intn(3)

	switch disasterType {
	case 0: // Volcano eruption
		x := rand.Intn(gridWidth)
		y := gridHeight - 5 - rand.Intn(10)
		for i := 0; i < 20; i++ {
			lavaX := x + rand.Intn(10) - 5
			lavaY := y + rand.Intn(5) - 2
			if s.IsValidPosition(lavaX, lavaY) {
				s.AddParticle(lavaX, lavaY, Lava)
			}
		}

	case 1: // Earthquake (shake sand)
		for i := 0; i < 50; i++ {
			x := rand.Intn(gridWidth)
			y := rand.Intn(gridHeight)
			if s.IsValidPosition(x, y) && s.Grid[y][x].Type == Sand {
				// Move sand particles around
				newX := x + rand.Intn(6) - 3
				newY := y + rand.Intn(6) - 3
				if s.IsValidPosition(newX, newY) && s.Grid[newY][newX].Type == Empty {
					s.Grid[newY][newX] = s.Grid[y][x]
					s.Grid[y][x] = Particle{Type: Empty}
				}
			}
		}

	case 2: // Blizzard
		for i := 0; i < 15; i++ {
			x := rand.Intn(gridWidth)
			y := 0
			s.AddParticle(x, y, Snow)
		}
		// Increase wind
		s.WindForce.X *= 2.0
	}
}

func (s *Simulation) UpdateSnow(x, y int) {
	particle := s.Grid[y][x]

	// Snow melts near lava
	neighbors := [][]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}
	for _, dir := range neighbors {
		nx, ny := x+dir[0], y+dir[1]
		if s.IsValidPosition(nx, ny) && s.GetParticle(nx, ny).Type == Lava {
			if rand.Float32() < 0.4 { // 40% chance to melt
				s.SetParticle(x, y, Particle{
					Type:  Water,
					Color: rl.Color{R: 100, G: 150, B: 200, A: 255},
				})
				return
			}
		}
	}

	// Snow falls down but is affected by wind
	windEffect := s.WindForce.X * 0.3
	targetX := x
	if windEffect > 0.5 {
		targetX = x + 1
	} else if windEffect < -0.5 {
		targetX = x - 1
	}

	// Try to fall down
	if y < gridHeight-1 && s.GetParticle(x, y+1).Type == Empty {
		s.SetParticle(x, y, Particle{Type: Empty})
		s.SetParticle(x, y+1, particle)
		return
	}

	// Try to move with wind
	if s.IsValidPosition(targetX, y) && s.GetParticle(targetX, y).Type == Empty && rand.Float32() < 0.3 {
		s.SetParticle(x, y, Particle{Type: Empty})
		s.SetParticle(targetX, y, particle)
		return
	}

	// Accumulate snow
	s.SetParticle(x, y, particle)
}

func (s *Simulation) UpdateWind(x, y int) {
	particle := s.Grid[y][x]

	// Wind particles move and push other particles
	direction := 1
	if s.WindForce.X < 0 {
		direction = -1
	}

	// Move wind particle
	newX := x + direction
	if s.IsValidPosition(newX, y) {
		target := s.GetParticle(newX, y)
		if target.Type == Empty {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(newX, y, particle)
		} else if target.Type == Sand || target.Type == Snow {
			// Push light particles
			if s.IsValidPosition(newX+direction, y) && s.GetParticle(newX+direction, y).Type == Empty {
				s.SetParticle(newX+direction, y, target)
				s.SetParticle(newX, y, particle)
				s.SetParticle(x, y, Particle{Type: Empty})
			}
		}
	} else {
		// Wind dissipates at edges
		s.SetParticle(x, y, Particle{Type: Empty})
	}
}

func (s *Simulation) UpdateTree(x, y int) {
	particle := s.Grid[y][x]

	// Trees can catch fire from lava
	neighbors := [][]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}
	for _, dir := range neighbors {
		nx, ny := x+dir[0], y+dir[1]
		if s.IsValidPosition(nx, ny) && s.GetParticle(nx, ny).Type == Lava {
			if rand.Float32() < 0.1 { // 10% chance to catch fire
				s.SetParticle(x, y, Particle{
					Type:  Lava,
					Color: rl.Color{R: 255, G: 100, B: 0, A: 255},
				})
				return
			}
		}
	}

	// Trees sway in wind
	if math.Abs(float64(s.WindForce.X)) > 1.0 && rand.Float32() < 0.05 {
		direction := 1
		if s.WindForce.X < 0 {
			direction = -1
		}

		newX := x + direction
		if s.IsValidPosition(newX, y) && s.GetParticle(newX, y).Type == Empty {
			s.SetParticle(x, y, Particle{Type: Empty})
			s.SetParticle(newX, y, particle)
			return
		}
	}

	// Trees stay in place
	s.SetParticle(x, y, particle)
}

func (s *Simulation) UpdateHumanoids() {
	// Collect indices of humanoids to remove (process backwards to avoid index issues)
	toRemove := make([]int, 0)

	for i := range s.Humanoids {
		human := &s.Humanoids[i]

		// Increase hunger and age over time
		human.Age++
		if human.Age%240 == 0 { // Every 4 seconds
			human.Hunger++
			if human.Hunger > human.MaxHunger {
				human.Hunger = human.MaxHunger
				// Mark humanoid for removal if too hungry
				if human.Hunger >= human.MaxHunger {
					toRemove = append(toRemove, i)
					continue
				}
			}
		}

		// Decide what to do based on needs and state
		s.UpdateHumanoidBehavior(human)

		// Update movement
		s.MoveHumanoid(human)

		// Keep humanoids in bounds
		if human.Position.X < 2 {
			human.Position.X = 2
		}
		if human.Position.X >= float32(gridWidth-2) {
			human.Position.X = float32(gridWidth - 2)
		}
		if human.Position.Y < 2 {
			human.Position.Y = 2
		}
		if human.Position.Y >= float32(gridHeight-2) {
			human.Position.Y = float32(gridHeight - 2)
		}
	}

	// Remove humanoids in reverse order to maintain correct indices
	for i := len(toRemove) - 1; i >= 0; i-- {
		idx := toRemove[i]
		s.Humanoids = append(s.Humanoids[:idx], s.Humanoids[idx+1:]...)
	}

	// Spawn new humanoids occasionally
	s.HumanoidTimer++
	if s.HumanoidTimer > 1800 && len(s.Humanoids) < 15 { // Every 30 seconds, max 15
		s.SpawnHumanoid()
		s.HumanoidTimer = 0
	}
}

func (s *Simulation) UpdateHumanoidBehavior(human *Humanoid) {
	// Survival priorities based on needs

	// Priority 1: Emergency - very hungry (survival mode)
	if human.Hunger > 80 {
		if food := s.FindNearestFoodForHuman(human); food != nil {
			human.Target = *food
			human.State = Seeking
			human.Happiness -= 2 // Stress from desperation
			return
		}
	}

	// Priority 2: Avoid dangers (lava, dinosaurs)
	danger := s.FindNearestDanger(human)
	if danger != nil {
		// Run away from danger
		escapeX := human.Position.X + (human.Position.X - danger.X) * 2
		escapeY := human.Position.Y + (human.Position.Y - danger.Y) * 2
		human.Target = rl.Vector2{X: escapeX, Y: escapeY}
		human.State = Seeking
		human.Happiness -= 5 // Fear reduces happiness
		return
	}

	// Priority 3: Build shelter if homeless and somewhat happy
	if !human.HasHome && human.Happiness > 30 {
		if s.FindBuildingSpot(human) {
			human.State = Building
			human.BuildTimer++
			if human.BuildTimer > 180 { // 3 seconds to build
				s.BuildHouse(human)
				human.BuildTimer = 0
				human.HasHome = true
				human.Happiness += 25
			}
			return
		}
	}

	// Priority 4: Find food when moderately hungry
	if human.Hunger > 50 {
		if food := s.FindNearestFoodForHuman(human); food != nil {
			human.Target = *food
			human.State = Seeking
			return
		}
	}

	// Priority 5: Farm for sustainable food (when well-fed and housed)
	if human.HasHome && human.Hunger < 40 && human.State != Farming && rand.Float32() < 0.4 {
		if s.FindFarmingSpot(human) {
			human.State = Farming
			human.FarmTimer = 0
		}
	}

	if human.State == Farming {
		human.FarmTimer++
		if human.FarmTimer > 240 { // 4 seconds to grow crops
			s.CreateFarm(human)
			human.FarmTimer = 0
			human.State = Wandering
			human.Happiness += 15
		}
		return
	}

	// Priority 6: Rest at home if tired and has home
	if human.HasHome && human.Happiness < 60 && rand.Float32() < 0.2 {
		human.Target = human.HomePos
		human.State = Resting
		human.Happiness += 1
		return
	}

	// Default: Wander around (exploration and socializing)
	if rand.Float32() < 0.08 || human.State == Wandering {
		// Try to move towards other humanoids for social interaction
		if len(s.Humanoids) > 1 && rand.Float32() < 0.3 {
			otherIdx := rand.Intn(len(s.Humanoids))
			if otherIdx < len(s.Humanoids) { // Safety check
				other := s.Humanoids[otherIdx]
				if &other != human {
					human.Target = rl.Vector2{
						X: other.Position.X + float32(rand.Intn(10)-5),
						Y: other.Position.Y + float32(rand.Intn(10)-5),
					}
				}
			}
		} else {
			human.Target = rl.Vector2{
				X: human.Position.X + float32(rand.Intn(60)-30),
				Y: human.Position.Y + float32(rand.Intn(30)-15),
			}
		}
		human.State = Wandering
		human.Happiness += 1 // Slight happiness from freedom
	}
}

func (s *Simulation) MoveHumanoid(human *Humanoid) {
	// Apply gravity - check if there's ground below
	groundY := human.Position.Y
	for y := int(human.Position.Y + 1); y < gridHeight; y++ {
		if s.IsValidPosition(int(human.Position.X), y) {
			particle := s.Grid[y][int(human.Position.X)]
			if particle.Type != Empty {
				groundY = float32(y - 1)
				break
			}
		}
		if y == gridHeight-1 {
			groundY = float32(gridHeight - 1)
		}
	}

	// Apply gravity if not on ground
	if human.Position.Y < groundY {
		human.Velocity.Y += 0.3 // Gravity
	} else {
		human.Position.Y = groundY
		if human.Velocity.Y > 0 {
			human.Velocity.Y = 0
		}
	}

	// Avoid other humanoids
	avoidanceForce := rl.Vector2{X: 0, Y: 0}
	for j := range s.Humanoids {
		other := &s.Humanoids[j]
		if human != other {
			distance := rl.Vector2Distance(human.Position, other.Position)
			if distance < 4 && distance > 0 {
				direction := rl.Vector2Subtract(human.Position, other.Position)
				direction = rl.Vector2Normalize(direction)
				avoidanceForce = rl.Vector2Add(avoidanceForce, rl.Vector2Scale(direction, 1.0))
			}
		}
	}

	// Move towards target
	dx := human.Target.X - human.Position.X + avoidanceForce.X
	dy := human.Target.Y - human.Position.Y + avoidanceForce.Y

	distance := dx*dx + dy*dy
	if distance > 1 {
		speed := float32(0.2) // Slow movement
		if human.State == Seeking {
			speed = 0.4 // Faster when seeking food
		}

		length := float32(math.Sqrt(float64(distance)))
		if length > 0 {
			dx /= length
			dy /= length
		}

		if dx > 0.1 {
			human.Direction = 1
		} else if dx < -0.1 {
			human.Direction = -1
		}

		human.Velocity.X = speed * dx
		// Only move vertically if on ground and trying to go up/down
		if human.Position.Y >= groundY {
			human.Velocity.Y = speed * dy * 0.3 // Reduced vertical movement
		}
	} else {
		human.Velocity.X *= 0.8

		// Check if reached food and eat it
		if human.State == Seeking {
			targetX := int(human.Target.X)
			targetY := int(human.Target.Y)
			if s.IsValidPosition(targetX, targetY) && s.Grid[targetY][targetX].Type == Food {
				s.Grid[targetY][targetX] = Particle{Type: Empty}
				human.Hunger -= 25
				if human.Hunger < 0 {
					human.Hunger = 0
				}
				human.Happiness += 5
				human.State = Wandering
			}
		}
	}

	// Update position
	human.Position.X += human.Velocity.X
	human.Position.Y += human.Velocity.Y
}

func (s *Simulation) FindNearestDanger(human *Humanoid) *rl.Vector2 {
	humanX := int(human.Position.X)
	humanY := int(human.Position.Y)
	dangerRadius := 15

	// Check for lava
	for y := humanY - dangerRadius; y <= humanY + dangerRadius; y++ {
		for x := humanX - dangerRadius; x <= humanX + dangerRadius; x++ {
			if s.IsValidPosition(x, y) && s.Grid[y][x].Type == Lava {
				return &rl.Vector2{X: float32(x), Y: float32(y)}
			}
		}
	}

	// Check for nearby dinosaurs
	for _, dino := range s.Dinosaurs {
		distance := rl.Vector2Distance(human.Position, dino.Position)
		if distance < 12 {
			return &dino.Position
		}
	}

	return nil
}

func (s *Simulation) FindNearestFoodForHuman(human *Humanoid) *rl.Vector2 {
	var nearestFood *rl.Vector2
	minDistance := float32(999999)

	humanX := int(human.Position.X)
	humanY := int(human.Position.Y)
	searchRadius := 25

	for y := humanY - searchRadius; y <= humanY + searchRadius; y++ {
		for x := humanX - searchRadius; x <= humanX + searchRadius; x++ {
			if s.IsValidPosition(x, y) && s.Grid[y][x].Type == Food {
				foodPos := rl.Vector2{X: float32(x), Y: float32(y)}
				distance := rl.Vector2Distance(human.Position, foodPos)
				if distance < minDistance {
					minDistance = distance
					nearestFood = &foodPos
				}
			}
		}
	}

	return nearestFood
}

func (s *Simulation) FindBuildingSpot(human *Humanoid) bool {
	// Look for a flat area with sand/ground
	humanX := int(human.Position.X)
	humanY := int(human.Position.Y)

	for dy := 0; dy < 10; dy++ {
		for dx := -10; dx <= 10; dx++ {
			x, y := humanX+dx, humanY+dy
			if s.IsValidPosition(x, y) && s.IsValidPosition(x+2, y) && s.IsValidPosition(x, y-2) {
				// Check if area is suitable for building
				suitable := true
				for checkY := y - 2; checkY <= y; checkY++ {
					for checkX := x; checkX <= x + 2; checkX++ {
						if !s.IsValidPosition(checkX, checkY) {
							suitable = false
							break
						}
						particle := s.Grid[checkY][checkX]
						if checkY == y {
							// Ground level should have sand or be empty
							if particle.Type != Sand && particle.Type != Empty {
								suitable = false
								break
							}
						} else {
							// Above ground should be empty
							if particle.Type != Empty {
								suitable = false
								break
							}
						}
					}
					if !suitable {
						break
					}
				}

				if suitable {
					human.Target = rl.Vector2{X: float32(x + 1), Y: float32(y - 1)}
					human.HomePos = human.Target
					return true
				}
			}
		}
	}
	return false
}

func (s *Simulation) BuildHouse(human *Humanoid) {
	centerX := int(human.HomePos.X)
	centerY := int(human.HomePos.Y)

	// Build a small 3x3 house
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			x, y := centerX+dx, centerY+dy
			if s.IsValidPosition(x, y) {
				// Walls on the edges, door in front
				if dx == 0 && dy == 1 {
					// Door opening
					continue
				} else if dx == -1 || dx == 1 || dy == -1 || dy == 1 {
					// Walls
					s.AddParticle(x, y, House)
				}
			}
		}
	}
}

func (s *Simulation) FindFarmingSpot(human *Humanoid) bool {
	humanX := int(human.Position.X)
	humanY := int(human.Position.Y)

	for dy := 0; dy < 8; dy++ {
		for dx := -8; dx <= 8; dx++ {
			x, y := humanX+dx, humanY+dy
			if s.IsValidPosition(x, y) && s.IsValidPosition(x+1, y) {
				// Check if area is suitable for farming (near water and empty ground)
				hasWater := false
				hasGround := false

				// Check nearby for water and ground
				for checkDy := -2; checkDy <= 2; checkDy++ {
					for checkDx := -2; checkDx <= 2; checkDx++ {
						checkX, checkY := x+checkDx, y+checkDy
						if s.IsValidPosition(checkX, checkY) {
							particle := s.Grid[checkY][checkX]
							if particle.Type == Water {
								hasWater = true
							}
							if particle.Type == Sand || particle.Type == Empty {
								hasGround = true
							}
						}
					}
				}

				if hasWater && hasGround && s.Grid[y][x].Type == Empty {
					human.Target = rl.Vector2{X: float32(x), Y: float32(y)}
					return true
				}
			}
		}
	}
	return false
}

func (s *Simulation) CreateFarm(human *Humanoid) {
	centerX := int(human.Target.X)
	centerY := int(human.Target.Y)

	// Create a small 2x2 farm plot
	for dy := 0; dy < 2; dy++ {
		for dx := 0; dx < 2; dx++ {
			x, y := centerX+dx, centerY+dy
			if s.IsValidPosition(x, y) && s.Grid[y][x].Type == Empty {
				s.AddParticle(x, y, Farm)
			}
		}
	}
}

func (s *Simulation) SpawnHumanoid() {
	// Spawn near existing humanoids or at edges
	var spawnX, spawnY float32

	if len(s.Humanoids) > 0 {
		// Spawn near existing humanoids
		existingIdx := rand.Intn(len(s.Humanoids))
		if existingIdx < len(s.Humanoids) { // Safety check
			existing := s.Humanoids[existingIdx]
			spawnX = existing.Position.X + float32(rand.Intn(20)-10)
			spawnY = existing.Position.Y + float32(rand.Intn(10)-5)
		} else {
			// Fallback to edge spawn
			spawnX = float32(10 + rand.Intn(gridWidth-20))
			spawnY = float32(gridHeight - 10)
		}
	} else {
		// Spawn at edges
		spawnX = float32(10 + rand.Intn(gridWidth-20))
		spawnY = float32(gridHeight - 10)
	}

	human := Humanoid{
		Position:   rl.Vector2{X: spawnX, Y: spawnY},
		Velocity:   rl.Vector2{X: 0, Y: 0},
		Target:     rl.Vector2{X: spawnX, Y: spawnY},
		Color:      rl.Color{R: byte(200 + rand.Intn(55)), G: byte(150 + rand.Intn(55)), B: byte(100 + rand.Intn(55)), A: 255},
		Size:       1.0,
		Hunger:     30,
		MaxHunger:  100,
		Age:        0,
		Direction:  1,
		State:      Wandering,
		BuildTimer: 0,
		FarmTimer:  0,
		HomePos:    rl.Vector2{X: -1, Y: -1},
		HasHome:    false,
		Happiness:  50,
	}
	s.Humanoids = append(s.Humanoids, human)
}

func (s *Simulation) UpdateHouse(x, y int) {
	particle := s.Grid[y][x]

	// Houses are stable but can burn
	neighbors := [][]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}
	for _, dir := range neighbors {
		nx, ny := x+dir[0], y+dir[1]
		if s.IsValidPosition(nx, ny) && s.GetParticle(nx, ny).Type == Lava {
			if rand.Float32() < 0.05 { // 5% chance to catch fire
				s.SetParticle(x, y, Particle{
					Type:  Lava,
					Color: rl.Color{R: 255, G: 100, B: 0, A: 255},
				})
				return
			}
		}
	}

	// House stays in place
	s.SetParticle(x, y, particle)
}

func (s *Simulation) UpdateFarm(x, y int) {
	particle := s.Grid[y][x]

	// Farms grow food based on conditions
	hasWater := false
	waterAdjacent := 0

	// Check for water nearby (farms need water)
	neighbors := [][]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}}
	for _, dir := range neighbors {
		nx, ny := x+dir[0], y+dir[1]
		if s.IsValidPosition(nx, ny) && s.GetParticle(nx, ny).Type == Water {
			hasWater = true
			waterAdjacent++
		}
	}

	// Growth chance increases with more water nearby
	growthChance := float32(0.005) // Base chance
	if hasWater {
		growthChance += float32(waterAdjacent) * 0.003
	}

	// Seasonal bonuses (from environmental system)
	season := (s.TreeTimer / 1200) % 4
	if season == 1 { // Spring
		growthChance *= 2.0
	} else if season == 2 { // Summer
		growthChance *= 1.5
	} else if season == 3 { // Winter
		growthChance *= 0.3
	}

	if rand.Float32() < growthChance {
		// Look for nearby empty spots to spawn food
		for _, dir := range neighbors {
			nx, ny := x+dir[0], y+dir[1]
			if s.IsValidPosition(nx, ny) && s.GetParticle(nx, ny).Type == Empty {
				s.SetParticle(nx, ny, Particle{
					Type:  Food,
					Color: rl.Color{R: 50, G: byte(150 + rand.Intn(50)), B: 50, A: 255},
				})
				break
			}
		}
	}

	// Farm stays in place
	s.SetParticle(x, y, particle)
}

func (s *Simulation) AddParticle(x, y int, particleType ParticleType) {
	if !s.IsValidPosition(x, y) || s.Grid[y][x].Type != Empty {
		return
	}

	var color rl.Color
	switch particleType {
	case Sand:
		// Vary sand color slightly
		brightness := byte(200 + rand.Intn(56))
		color = rl.Color{R: brightness, G: brightness - 50, B: 100, A: 255}
	case Water:
		// Vary water color slightly
		blue := byte(150 + rand.Intn(105))
		color = rl.Color{R: 50, G: 100, B: blue, A: 200}
	case Lava:
		// Vary lava color - red/orange with some variation
		red := byte(200 + rand.Intn(56))
		green := byte(50 + rand.Intn(100))
		color = rl.Color{R: red, G: green, B: 0, A: 255}
	case Food:
		// Green food particles
		green := byte(100 + rand.Intn(156))
		color = rl.Color{R: 50, G: green, B: 50, A: 255}
	case Tree:
		// Brown/green tree parts
		if rand.Float32() < 0.7 {
			// Brown trunk
			brown := byte(80 + rand.Intn(40))
			color = rl.Color{R: brown, G: brown - 20, B: 20, A: 255}
		} else {
			// Green leaves
			green := byte(60 + rand.Intn(80))
			color = rl.Color{R: 20, G: green, B: 30, A: 255}
		}
	case Snow:
		// White snow with slight variation
		white := byte(240 + rand.Intn(16))
		color = rl.Color{R: white, G: white, B: white, A: 255}
	case Wind:
		// Invisible/transparent wind
		color = rl.Color{R: 200, G: 200, B: 255, A: 30}
	case House:
		// Brown/gray house materials
		if rand.Float32() < 0.5 {
			// Wood
			brown := byte(120 + rand.Intn(50))
			color = rl.Color{R: brown, G: brown - 30, B: brown - 60, A: 255}
		} else {
			// Stone
			gray := byte(100 + rand.Intn(50))
			color = rl.Color{R: gray, G: gray, B: gray, A: 255}
		}
	case Farm:
		// Green/brown farm plots
		if rand.Float32() < 0.7 {
			// Soil
			brown := byte(60 + rand.Intn(40))
			color = rl.Color{R: brown, G: brown - 10, B: 20, A: 255}
		} else {
			// Crops
			green := byte(80 + rand.Intn(60))
			color = rl.Color{R: 30, G: green, B: 40, A: 255}
		}
	}

	s.Grid[y][x] = Particle{
		Type:  particleType,
		Color: color,
	}
}

func (s *Simulation) HandleInput() {
	// Switch particle types
	if rl.IsKeyPressed(rl.KeyOne) {
		s.MouseMode = Sand
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		s.MouseMode = Water
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		s.MouseMode = Lava
	}
	if rl.IsKeyPressed(rl.KeyFour) {
		s.MouseMode = Food
	}
	if rl.IsKeyPressed(rl.KeyFive) {
		s.MouseMode = Snow
	}
	if rl.IsKeyPressed(rl.KeySix) {
		s.MouseMode = Wind
	}

	// Adjust brush size
	if rl.IsKeyPressed(rl.KeyMinus) && s.BrushSize > 1 {
		s.BrushSize--
	}
	if rl.IsKeyPressed(rl.KeyEqual) {
		s.BrushSize++
	}

	// Clear screen
	if rl.IsKeyPressed(rl.KeyC) {
		for y := 0; y < gridHeight; y++ {
			for x := 0; x < gridWidth; x++ {
				s.Grid[y][x] = Particle{Type: Empty}
			}
		}
	}

	// Add particles with mouse
	if rl.IsMouseButtonDown(rl.MouseLeftButton) {
		mousePos := rl.GetMousePosition()
		gridX := int(mousePos.X) / cellSize
		gridY := int(mousePos.Y) / cellSize

		// Add particles in a brush pattern
		for dy := -s.BrushSize; dy <= s.BrushSize; dy++ {
			for dx := -s.BrushSize; dx <= s.BrushSize; dx++ {
				if dx*dx+dy*dy <= s.BrushSize*s.BrushSize {
					s.AddParticle(gridX+dx, gridY+dy, s.MouseMode)
				}
			}
		}
	}
}

func (s *Simulation) Render() {
	// Draw background gradient
	s.DrawBackground()

	for y := 0; y < gridHeight; y++ {
		for x := 0; x < gridWidth; x++ {
			particle := s.Grid[y][x]
			if particle.Type != Empty {
				s.DrawParticleWithEffects(x, y, particle)
			}
		}
	}

	// Draw dinosaurs with enhanced graphics
	for _, dino := range s.Dinosaurs {
		s.DrawDinosaurWithEffects(dino)
	}

	// Draw Haru's with enhanced graphics
	for _, human := range s.Humanoids {
		s.DrawHaruWithEffects(human)
	}

	// Enhanced UI with panels and better design
	s.DrawEnhancedUI()
}

func (s *Simulation) DrawBackground() {
	// Sky gradient based on season
	season := (s.TreeTimer / 1200) % 4
	var topColor, bottomColor rl.Color

	switch season {
	case 0: // Summer
		topColor = rl.Color{R: 135, G: 206, B: 250, A: 255}    // Sky blue
		bottomColor = rl.Color{R: 173, G: 216, B: 230, A: 255} // Light blue
	case 1: // Spring
		topColor = rl.Color{R: 152, G: 251, B: 152, A: 255}    // Pale green
		bottomColor = rl.Color{R: 135, G: 206, B: 250, A: 255} // Sky blue
	case 2: // Fall
		topColor = rl.Color{R: 255, G: 140, B: 0, A: 255}      // Orange
		bottomColor = rl.Color{R: 255, G: 165, B: 0, A: 255}   // Orange
	case 3: // Winter
		topColor = rl.Color{R: 176, G: 196, B: 222, A: 255}    // Light steel blue
		bottomColor = rl.Color{R: 220, G: 220, B: 220, A: 255} // Light gray
	}

	// Draw gradient rectangles
	for i := 0; i < 20; i++ {
		ratio := float32(i) / 20.0
		r := byte(float32(topColor.R)*(1-ratio) + float32(bottomColor.R)*ratio)
		g := byte(float32(topColor.G)*(1-ratio) + float32(bottomColor.G)*ratio)
		b := byte(float32(topColor.B)*(1-ratio) + float32(bottomColor.B)*ratio)

		rl.DrawRectangle(0, int32(i*screenHeight/20), screenWidth, screenHeight/20, rl.Color{R: r, G: g, B: b, A: 255})
	}
}

func (s *Simulation) DrawParticleWithEffects(x, y int, particle Particle) {
	screenX := int32(x * cellSize)
	screenY := int32(y * cellSize)

	switch particle.Type {
	case Sand:
		// Draw sand with slight texture variation
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add small highlights for texture
		if (x+y)%3 == 0 {
			highlight := rl.Color{R: particle.Color.R + 20, G: particle.Color.G + 20, B: particle.Color.B + 20, A: 255}
			rl.DrawRectangle(screenX+1, screenY+1, 2, 2, highlight)
		}

	case Water:
		// Draw water with transparency and flow effect
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add shimmer effect
		if (x+y+s.TreeTimer/10)%5 == 0 {
			shimmer := rl.Color{R: 255, G: 255, B: 255, A: 100}
			rl.DrawRectangle(screenX+2, screenY+1, 2, 1, shimmer)
		}

	case Lava:
		// Draw lava with glow effect
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add glow around lava
		glowColor := rl.Color{R: 255, G: 100, B: 0, A: 50}
		rl.DrawRectangle(screenX-1, screenY-1, cellSize+2, cellSize+2, glowColor)
		// Inner bright core
		core := rl.Color{R: 255, G: 200, B: 100, A: 255}
		rl.DrawRectangle(screenX+2, screenY+2, cellSize-4, cellSize-4, core)

	case Snow:
		// Draw snow with sparkle effect
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add sparkles
		if (x*3+y*7+s.TreeTimer/20)%8 == 0 {
			sparkle := rl.Color{R: 255, G: 255, B: 255, A: 200}
			rl.DrawPixel(screenX+int32(rand.Int()%cellSize), screenY+int32(rand.Int()%cellSize), sparkle)
		}

	case Tree:
		// Draw trees with depth
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add shadow effect
		shadow := rl.Color{R: particle.Color.R - 30, G: particle.Color.G - 30, B: particle.Color.B - 30, A: 255}
		rl.DrawRectangle(screenX+cellSize-2, screenY+cellSize-2, 2, 2, shadow)

	case House:
		// Draw houses with 3D effect
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add roof highlight
		roof := rl.Color{R: particle.Color.R + 40, G: particle.Color.G + 20, B: particle.Color.B, A: 255}
		rl.DrawRectangle(screenX, screenY, cellSize, 2, roof)
		// Add window
		window := rl.Color{R: 255, G: 255, B: 0, A: 180}
		rl.DrawRectangle(screenX+2, screenY+3, 2, 2, window)

	case Farm:
		// Draw farms with crop rows
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
		// Add crop pattern
		if particle.Color.G > 100 { // Green crops
			crop := rl.Color{R: 0, G: particle.Color.G + 30, B: 0, A: 255}
			rl.DrawRectangle(screenX+1, screenY, 2, cellSize, crop)
			rl.DrawRectangle(screenX+5, screenY, 2, cellSize, crop)
		}

	case Food:
		// Draw food with slight bounce animation
		bounceOffset := int32(math.Sin(float64(s.TreeTimer+x*10+y*10)*0.1) * 1.5)
		rl.DrawRectangle(screenX, screenY+bounceOffset, cellSize, cellSize, particle.Color)
		// Add glow for food
		foodGlow := rl.Color{R: particle.Color.R, G: particle.Color.G + 50, B: particle.Color.B, A: 100}
		rl.DrawRectangle(screenX-1, screenY+bounceOffset-1, cellSize+2, cellSize+2, foodGlow)

	case Wind:
		// Draw wind as flowing lines
		if particle.Color.A > 10 {
			windColor := rl.Color{R: 200, G: 200, B: 255, A: byte(30 + (s.TreeTimer%20))}
			rl.DrawLine(screenX, screenY+cellSize/2, screenX+cellSize, screenY+cellSize/2, windColor)
			rl.DrawLine(screenX+2, screenY+cellSize/2-1, screenX+cellSize+2, screenY+cellSize/2-1, windColor)
		}

	default:
		// Fallback for any other particle types
		rl.DrawRectangle(screenX, screenY, cellSize, cellSize, particle.Color)
	}
}

func (s *Simulation) DrawDinosaurWithEffects(dino Dinosaur) {
	screenX := int32(dino.Position.X * cellSize)
	screenY := int32(dino.Position.Y * cellSize)
	size := int32(dino.Size * cellSize)

	// Walking animation
	walkCycle := int32(math.Sin(float64(s.TreeTimer+int(dino.Position.X)*10)*0.3) * 2)

	// Draw shadow
	shadowColor := rl.Color{R: 0, G: 0, B: 0, A: 80}
	rl.DrawEllipse(screenX+size, screenY+size*2, float32(size), float32(size/2), shadowColor)

	// Draw dinosaur body with gradient
	bodyColor := dino.Color
	bodyHighlight := rl.Color{R: bodyColor.R + 30, G: bodyColor.G + 30, B: bodyColor.B + 30, A: 255}
	bodyShadow := rl.Color{R: bodyColor.R - 40, G: bodyColor.G - 40, B: bodyColor.B - 40, A: 255}

	// Main body
	rl.DrawRectangle(screenX, screenY+walkCycle, size*2, size, bodyColor)
	// Body highlight
	rl.DrawRectangle(screenX, screenY+walkCycle, size*2, size/3, bodyHighlight)
	// Body shadow
	rl.DrawRectangle(screenX, screenY+size*2/3+walkCycle, size*2, size/3, bodyShadow)

	// Draw legs with walking animation
	legOffset := walkCycle / 2
	legColor := rl.Color{R: bodyColor.R - 20, G: bodyColor.G - 20, B: bodyColor.B - 20, A: 255}
	rl.DrawRectangle(screenX+size/4, screenY+size+legOffset, size/3, size/2, legColor)
	rl.DrawRectangle(screenX+size+size/4, screenY+size-legOffset, size/3, size/2, legColor)

	// Draw dinosaur head with more detail
	headX := screenX
	if dino.Direction > 0 {
		headX += size * 2
	} else {
		headX -= size
	}

	// Head main shape
	rl.DrawRectangle(headX, screenY-size/2+walkCycle, size, size, bodyColor)
	// Head highlight
	rl.DrawRectangle(headX, screenY-size/2+walkCycle, size, size/3, bodyHighlight)

	// Eyes
	eyeColor := rl.Color{R: 255, G: 255, B: 255, A: 255}
	pupilColor := rl.Color{R: 0, G: 0, B: 0, A: 255}
	if dino.Direction > 0 {
		rl.DrawCircle(headX+size-3, screenY-size/4+walkCycle, 2, eyeColor)
		rl.DrawCircle(headX+size-3, screenY-size/4+walkCycle, 1, pupilColor)
	} else {
		rl.DrawCircle(headX+3, screenY-size/4+walkCycle, 2, eyeColor)
		rl.DrawCircle(headX+3, screenY-size/4+walkCycle, 1, pupilColor)
	}

	// Spikes/crest
	crestColor := rl.Color{R: bodyColor.R + 40, G: bodyColor.G - 20, B: bodyColor.B - 20, A: 255}
	for i := 0; i < 3; i++ {
		spikeX := screenX + int32(i)*size/2 + size/4
		rl.DrawTriangle(
			rl.Vector2{X: float32(spikeX), Y: float32(screenY + walkCycle)},
			rl.Vector2{X: float32(spikeX - 2), Y: float32(screenY - 4 + walkCycle)},
			rl.Vector2{X: float32(spikeX + 2), Y: float32(screenY - 4 + walkCycle)},
			crestColor,
		)
	}

	// Enhanced hunger bar with better graphics
	barWidth := int32(24)
	barHeight := int32(4)
	hungerPercent := float32(dino.Hunger) / float32(dino.MaxHunger)
	hungerWidth := int32(float32(barWidth) * hungerPercent)

	// Bar background
	rl.DrawRectangle(screenX-2, screenY-12, barWidth+4, barHeight+2, rl.Color{R: 0, G: 0, B: 0, A: 150})
	// Bar frame
	rl.DrawRectangleLines(screenX-1, screenY-11, barWidth+2, barHeight, rl.White)
	// Hunger bar (red to green gradient)
	for i := int32(0); i < hungerWidth; i++ {
		ratio := float32(i) / float32(barWidth)
		r := byte(255 * (1 - ratio))
		g := byte(255 * ratio)
		rl.DrawRectangle(screenX+i, screenY-10, 1, barHeight-2, rl.Color{R: r, G: g, B: 0, A: 255})
	}
}

func (s *Simulation) DrawHaruWithEffects(human Humanoid) {
	screenX := int32(human.Position.X * cellSize)
	screenY := int32(human.Position.Y * cellSize)
	size := int32(human.Size * cellSize)

	// Walking/working animation
	walkCycle := int32(math.Sin(float64(s.TreeTimer+int(human.Position.X)*7)*0.4) * 1.5)

	// Draw shadow
	shadowColor := rl.Color{R: 0, G: 0, B: 0, A: 60}
	rl.DrawEllipse(screenX+size, screenY+size*3, float32(size), float32(size/3), shadowColor)

	// Body colors with clothing variation
	bodyColor := human.Color
	skinColor := rl.Color{R: 255, G: 220, B: 177, A: 255}

	// Draw legs with walking animation
	legColor := rl.Color{R: bodyColor.R - 40, G: bodyColor.G - 40, B: bodyColor.B - 40, A: 255}
	rl.DrawRectangle(screenX+size/3, screenY+size*2+walkCycle/2, size/3, size, legColor)
	rl.DrawRectangle(screenX+size, screenY+size*2-walkCycle/2, size/3, size, legColor)

	// Draw humanoid body with clothing texture
	rl.DrawRectangle(screenX, screenY+walkCycle, size*2, size*2, bodyColor)
	// Add clothing pattern/buttons
	buttonColor := rl.Color{R: bodyColor.R + 50, G: bodyColor.G + 50, B: bodyColor.B + 50, A: 255}
	rl.DrawCircle(screenX+size, screenY+size/2+walkCycle, 1, buttonColor)
	rl.DrawCircle(screenX+size, screenY+size+walkCycle, 1, buttonColor)

	// Draw arms with activity-based animation
	armColor := skinColor
	armY := screenY + size/2 + walkCycle
	if human.State == Building || human.State == Farming {
		// Working motion
		workCycle := int32(math.Sin(float64(s.TreeTimer)*0.6) * 3)
		rl.DrawRectangle(screenX-size/2, armY+workCycle, size/2, size/3, armColor)
		rl.DrawRectangle(screenX+size*2, armY-workCycle, size/2, size/3, armColor)
	} else {
		// Normal arms
		rl.DrawRectangle(screenX-size/3, armY, size/2, size/3, armColor)
		rl.DrawRectangle(screenX+size*2-size/6, armY, size/2, size/3, armColor)
	}

	// Draw humanoid head with expression
	rl.DrawCircle(screenX+size, screenY-size+walkCycle, float32(size), skinColor)

	// Hair
	hairColor := rl.Color{R: byte(100 + rand.Intn(100)), G: byte(50 + rand.Intn(50)), B: byte(20 + rand.Intn(30)), A: 255}
	rl.DrawCircle(screenX+size, screenY-size*3/2+walkCycle, float32(size*2/3), hairColor)

	// Eyes based on state
	eyeColor := rl.Color{R: 255, G: 255, B: 255, A: 255}
	pupilColor := rl.Color{R: 0, G: 0, B: 0, A: 255}

	if human.State == Resting {
		// Sleeping eyes (lines)
		rl.DrawLine(screenX+size-2, screenY-size+walkCycle, screenX+size+1, screenY-size+walkCycle, pupilColor)
		rl.DrawLine(screenX+size+1, screenY-size+walkCycle, screenX+size+4, screenY-size+walkCycle, pupilColor)
	} else {
		// Normal eyes
		rl.DrawCircle(screenX+size-2, screenY-size+walkCycle, 1, eyeColor)
		rl.DrawCircle(screenX+size+2, screenY-size+walkCycle, 1, eyeColor)
		rl.DrawPixel(screenX+size-2, screenY-size+walkCycle, pupilColor)
		rl.DrawPixel(screenX+size+2, screenY-size+walkCycle, pupilColor)
	}

	// Mouth based on happiness
	mouthColor := rl.Color{R: 200, G: 100, B: 100, A: 255}
	if human.Happiness > 70 {
		// Happy smile
		rl.DrawCircle(screenX+size, screenY-size/2+walkCycle, 2, mouthColor)
	} else if human.Happiness < 30 {
		// Sad frown
		rl.DrawLine(screenX+size-1, screenY-size/2+1+walkCycle, screenX+size+1, screenY-size/2-1+walkCycle, mouthColor)
	} else {
		// Neutral
		rl.DrawLine(screenX+size-1, screenY-size/2+walkCycle, screenX+size+1, screenY-size/2+walkCycle, mouthColor)
	}

	// Enhanced state indicator with icon
	stateColor := rl.White
	switch human.State {
	case Seeking:
		stateColor = rl.Yellow
		// Draw search icon
		rl.DrawCircle(screenX+size*2+2, screenY-size*2+walkCycle, float32(size/2), stateColor)
		rl.DrawLine(screenX+size*2+4, screenY-size*2+2+walkCycle, screenX+size*2+6, screenY-size*2+4+walkCycle, stateColor)
	case Building:
		stateColor = rl.Brown
		// Draw hammer icon
		rl.DrawRectangle(screenX+size*2, screenY-size*2+walkCycle, size/2, size/4, stateColor)
	case Farming:
		stateColor = rl.Green
		// Draw plant icon
		rl.DrawRectangle(screenX+size*2+1, screenY-size*2+walkCycle, 2, size/2, stateColor)
	case Resting:
		stateColor = rl.Blue
		// Draw Z's for sleeping
		if human.State == Resting {
			rl.DrawText("z", screenX+size*2, screenY-size*2+walkCycle, size/2, stateColor)
		}
	default:
		stateColor = rl.White
	}

	// Simplified status indicators - just small dots instead of bars
	// Hunger indicator - small dot to the side
	hungerPercent := float32(human.Hunger) / float32(human.MaxHunger)
	if hungerPercent > 0.8 {
		// Red dot when very hungry
		rl.DrawCircle(screenX-4, screenY-size, 2, rl.Color{R: 255, G: 0, B: 0, A: 200})
	} else if hungerPercent > 0.5 {
		// Yellow dot when moderately hungry
		rl.DrawCircle(screenX-4, screenY-size, 2, rl.Color{R: 255, G: 255, B: 0, A: 200})
	}

	// Happiness indicator - small dot on other side
	happinessPercent := float32(human.Happiness) / 100.0
	if happinessPercent > 0.7 {
		// Green dot when happy
		rl.DrawCircle(screenX+size*2+4, screenY-size, 2, rl.Color{R: 0, G: 255, B: 0, A: 200})
	} else if happinessPercent < 0.3 {
		// Blue dot when sad
		rl.DrawCircle(screenX+size*2+4, screenY-size, 2, rl.Color{R: 0, G: 100, B: 255, A: 200})
	}
}

func (s *Simulation) DrawEnhancedUI() {
	// Draw semi-transparent panel background
	panelColor := rl.Color{R: 0, G: 0, B: 0, A: 180}
	rl.DrawRectangle(5, 5, 300, 280, panelColor)
	rl.DrawRectangleLines(5, 5, 300, 280, rl.Color{R: 100, G: 100, B: 100, A: 255})

	// Mode selection with colored indicators
	modeY := int32(15)
	modeText := "Current Tool: "
	modeColor := rl.White

	switch s.MouseMode {
	case Sand:
		modeText += "Sand (1)"
		modeColor = rl.Color{R: 194, G: 178, B: 128, A: 255}
		rl.DrawRectangle(15, 35, 20, 15, rl.Color{R: 194, G: 178, B: 128, A: 255})
	case Water:
		modeText += "Water (2)"
		modeColor = rl.Color{R: 100, G: 150, B: 255, A: 255}
		rl.DrawRectangle(15, 35, 20, 15, rl.Color{R: 100, G: 150, B: 255, A: 255})
	case Lava:
		modeText += "Lava (3)"
		modeColor = rl.Color{R: 255, G: 100, B: 0, A: 255}
		rl.DrawRectangle(15, 35, 20, 15, rl.Color{R: 255, G: 100, B: 0, A: 255})
	case Food:
		modeText += "Food (4)"
		modeColor = rl.Color{R: 100, G: 255, B: 100, A: 255}
		rl.DrawRectangle(15, 35, 20, 15, rl.Color{R: 100, G: 255, B: 100, A: 255})
	case Snow:
		modeText += "Snow (5)"
		modeColor = rl.Color{R: 255, G: 255, B: 255, A: 255}
		rl.DrawRectangle(15, 35, 20, 15, rl.Color{R: 255, G: 255, B: 255, A: 255})
	case Wind:
		modeText += "Wind (6)"
		modeColor = rl.Color{R: 200, G: 200, B: 255, A: 255}
		rl.DrawRectangle(15, 35, 20, 15, rl.Color{R: 200, G: 200, B: 255, A: 255})
	}

	rl.DrawText(modeText, 10, modeY, 18, modeColor)

	// Brush size with visual indicator
	rl.DrawText(fmt.Sprintf("Brush Size: %d", s.BrushSize), 45, 38, 16, rl.White)
	rl.DrawText("(- / +)", 160, 38, 14, rl.Gray)

	// Controls
	rl.DrawText("Controls:", 10, 65, 16, rl.Color{R: 200, G: 200, B: 100, A: 255})
	rl.DrawText("• Left click to paint", 10, 85, 14, rl.White)
	rl.DrawText("• Press C to clear", 10, 105, 14, rl.White)
	rl.DrawText("• 1-6 to switch tools", 10, 125, 14, rl.White)

	// Population info with icons
	rl.DrawText("Population:", 10, 150, 16, rl.Color{R: 200, G: 200, B: 100, A: 255})

	// Dinosaur count with icon
	dinoColor := rl.Color{R: 150, G: 200, B: 100, A: 255}
	rl.DrawRectangle(15, 170, 8, 6, dinoColor)
	rl.DrawRectangle(18, 168, 4, 4, dinoColor)
	rl.DrawText(fmt.Sprintf("Dinosaurs: %d", len(s.Dinosaurs)), 30, 172, 14, rl.White)

	// Haru count with icon
	haruColor := rl.Color{R: 255, G: 220, B: 177, A: 255}
	rl.DrawCircle(19, 194, 3, haruColor)
	rl.DrawRectangle(16, 198, 6, 8, rl.Color{R: 100, G: 150, B: 200, A: 255})
	rl.DrawText(fmt.Sprintf("Haru's: %d", len(s.Humanoids)), 30, 195, 14, rl.White)

	// Environment info with seasonal colors
	season := (s.TreeTimer / 1200) % 4
	seasonNames := []string{"Summer", "Spring", "Fall", "Winter"}
	seasonColors := []rl.Color{
		{R: 255, G: 255, B: 100, A: 255}, // Summer - yellow
		{R: 100, G: 255, B: 100, A: 255}, // Spring - green
		{R: 255, G: 150, B: 50, A: 255},  // Fall - orange
		{R: 200, G: 200, B: 255, A: 255}, // Winter - light blue
	}

	rl.DrawText("Environment:", 10, 220, 16, rl.Color{R: 200, G: 200, B: 100, A: 255})
	rl.DrawText(fmt.Sprintf("Season: %s", seasonNames[season]), 10, 240, 14, seasonColors[season])

	// Wind indicator with animation
	windStrength := math.Abs(float64(s.WindForce.X))
	windColor := rl.Color{R: 200, G: 200, B: 255, A: byte(100 + windStrength*50)}
	rl.DrawText(fmt.Sprintf("Wind: %.1f", s.WindForce.X), 10, 255, 14, windColor)

	// Wind visualization
	for i := 0; i < 5; i++ {
		offset := int32(math.Sin(float64(s.TreeTimer+i*20)*0.1) * float64(s.WindForce.X) * 2)
		rl.DrawLine(150+offset, 258+int32(i), 170+offset, 258+int32(i), windColor)
	}

	// Buildings count with icons
	houses := 0
	farms := 0
	for y := 0; y < gridHeight; y++ {
		for x := 0; x < gridWidth; x++ {
			if s.Grid[y][x].Type == House {
				houses++
			} else if s.Grid[y][x].Type == Farm {
				farms++
			}
		}
	}

	// House icon
	rl.DrawRectangle(200, 172, 12, 8, rl.Color{R: 139, G: 69, B: 19, A: 255})
	rl.DrawTriangle(
		rl.Vector2{X: 200, Y: 172},
		rl.Vector2{X: 206, Y: 165},
		rl.Vector2{X: 212, Y: 172},
		rl.Color{R: 160, G: 80, B: 20, A: 255},
	)
	rl.DrawText(fmt.Sprintf("Houses: %d", houses), 220, 172, 14, rl.White)

	// Farm icon
	rl.DrawRectangle(200, 195, 12, 8, rl.Color{R: 101, G: 67, B: 33, A: 255})
	rl.DrawRectangle(202, 192, 2, 6, rl.Color{R: 50, G: 150, B: 50, A: 255})
	rl.DrawRectangle(206, 192, 2, 6, rl.Color{R: 50, G: 150, B: 50, A: 255})
	rl.DrawRectangle(210, 192, 2, 6, rl.Color{R: 50, G: 150, B: 50, A: 255})
	rl.DrawText(fmt.Sprintf("Farms: %d", farms), 220, 195, 14, rl.White)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	rl.InitWindow(screenWidth, screenHeight, "Water and Sand Simulation")
	rl.SetTargetFPS(60)

	simulation := NewSimulation()

	for !rl.WindowShouldClose() {
		simulation.HandleInput()
		simulation.Update()

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		simulation.Render()
		rl.EndDrawing()
	}

	rl.CloseWindow()
}