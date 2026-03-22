package main

import (
	"fmt"
	"math/rand"
	"strings"
)

const (
	Size        = 50 // Tamaño del tablero (50x50)
	Generations = 100
	PreviewSize = 20 // Tamaño para vista previa del tablero
)

type Grid [][]int

// Initializa la cuadrícula con valores 0 o 1 aleatorios.
func NewGrid() Grid {
	grid := make(Grid, Size)
	for i := range grid {
		grid[i] = make([]int, Size)
		for j := range grid[i] {
			grid[i][j] = rand.Intn(2)
		}
	}
	return grid
}

// Cuenta los vecinos vivos de una celda (considerando bordes cerrados).
func (g Grid) CountNeighbors(row, col int) int {
	count := 0
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			if i == 0 && j == 0 {
				continue
			}
			x := (row + i + Size) % Size // Evita índices negativos
			y := (col + j + Size) % Size
			count += g[x][y]
		}
	}
	return count
}

// Calcula la siguiente generación según las reglas de Conway.
func (g Grid) NextGeneration() Grid {
	newGrid := make(Grid, Size)
	for i := range newGrid {
		newGrid[i] = make([]int, Size)
	}
	for i := range g {
		for j := range g[i] {
			neighbors := g.CountNeighbors(i, j)
			if g[i][j] == 1 { // Célula viva
				newGrid[i][j] = 1 // Sobrevive si tiene 2 o 3 vecinos
				if neighbors < 2 || neighbors > 3 {
					newGrid[i][j] = 0
				}
			} else { // Célula muerta
				newGrid[i][j] = 0 // Inicialmente muerta
				if neighbors == 3 {
					newGrid[i][j] = 1
				}
			}
		}
	}
	return newGrid
}

// Inicializa la cuadrícula con una semilla específica.
func NewGridWithSeed(seed int64) Grid {
	rand.NewSource(seed)
	grid := make(Grid, Size)
	for i := range grid {
		grid[i] = make([]int, Size)
		for j := range grid[i] {
			grid[i][j] = rand.Intn(2)
		}
	}
	return grid
}

// Cuenta el número total de células vivas en el tablero.
func (g Grid) CountLiveCells() int {
	count := 0
	for i := range g {
		for j := range g[i] {
			count += g[i][j]
		}
	}
	return count
}

// Imprime una vista previa del tablero (20x20 del centro).
func (g Grid) Print() {
	start := (Size - PreviewSize) / 2
	end := start + PreviewSize

	fmt.Println("   ┌" + strings.Repeat("─", PreviewSize*2) + "┐")
	for i := start; i < end; i++ {
		fmt.Print("   │")
		for j := start; j < end; j++ {
			if g[i][j] == 1 {
				fmt.Print("██")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println("│")
	}
	fmt.Println("   └" + strings.Repeat("─", PreviewSize*2) + "┘")
	fmt.Printf("   Vista del centro (%dx%d) del tablero completo (%dx%d)\n", PreviewSize, PreviewSize, Size, Size)
}

// Exporta el tablero como una cadena binaria (para uso criptográfico).
func ExportToBinary(grid Grid) []byte {
	var binaryArr []byte
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 1 {
				binaryArr = append(binaryArr, 1)
			} else {
				binaryArr = append(binaryArr, 0)
			}
		}
	}
	return binaryArr
}
