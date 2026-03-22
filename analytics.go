package main

import (
	"fmt"
	"math"
)

// Analiza la distribución de células vivas en cada generación
func analyzeGeneration(grid Grid, generation int) {
	liveCells := grid.CountLiveCells()
	totalCells := Size * Size
	density := float64(liveCells) / float64(totalCells) * 100
	
	if generation%20 == 0 {
		fmt.Printf("   📊 Gen %d: %d células vivas (%.2f%% densidad)\n", generation, liveCells, density)
	}
}

// Calcula la entropía del tablero para medir la aleatoriedad
func calculateEntropy(grid Grid) float64 {
	liveCells := grid.CountLiveCells()
	totalCells := Size * Size
	
	if liveCells == 0 || liveCells == totalCells {
		return 0.0
	}
	
	p1 := float64(liveCells) / float64(totalCells)
	p0 := 1.0 - p1
	
	entropy := -p1*math.Log2(p1) - p0*math.Log2(p0)
	return entropy
}

// Analiza patrones en el tablero
func analyzePatterns(grid Grid) {
	// Contar bloques 2x2
	blocks := 0
	
	for i := 0; i < Size-1; i++ {
		for j := 0; j < Size-1; j++ {
			// Detectar bloques (patrón 2x2 de células vivas)
			if grid[i][j] == 1 && grid[i][j+1] == 1 && 
			   grid[i+1][j] == 1 && grid[i+1][j+1] == 1 {
				blocks++
			}
		}
	}
	
	entropy := calculateEntropy(grid)
	
	fmt.Printf("📈 Análisis del tablero final:\n")
	fmt.Printf("   - Entropía: %.4f bits\n", entropy)
	fmt.Printf("   - Bloques 2x2 detectados: %d\n", blocks)
	fmt.Printf("   - Nivel de aleatoriedad: %.1f%%\n", entropy*100)
}

// Muestra estadísticas de la clave generada
func analyzeKey(key []byte) {
	if len(key) == 0 {
		return
	}
	
	ones := 0
	for _, b := range key {
		if b == 1 {
			ones++
		}
	}
	
	balance := float64(ones) / float64(len(key)) * 100
	
	fmt.Printf("🔑 Análisis de la clave criptográfica:\n")
	fmt.Printf("   - Longitud: %d bits\n", len(key))
	fmt.Printf("   - Bits en 1: %d (%.2f%%)\n", ones, balance)
	fmt.Printf("   - Bits en 0: %d (%.2f%%)\n", len(key)-ones, 100-balance)
	
	// Evaluar calidad de la clave
	var quality string
	if balance >= 45 && balance <= 55 {
		quality = "EXCELENTE ✅"
	} else if balance >= 40 && balance <= 60 {
		quality = "BUENA ✅"
	} else if balance >= 30 && balance <= 70 {
		quality = "ACEPTABLE ⚠️"
	} else {
		quality = "DEFICIENTE ❌"
	}
	
	fmt.Printf("   - Calidad del balance: %s\n", quality)
}
