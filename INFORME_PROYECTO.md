<!-- Portada -->
# Sistema de Encriptación Basado en el Juego de la Vida de Conway

**Autor:** Yeferson Toloza
**Universidad:** Universidad de Pamplona
**Carrera:** Ingeniería de Sistemas
**Asignatura:** Lógica y Representación del Conocimiento
**Profesor:** Hernando Castañeda Marin
**Fecha:** 25 de Junio de 2025

---

## Resumen

Este informe describe el desarrollo de un sistema de encriptación experimental que utiliza el autómata celular conocido como Juego de la Vida de Conway para la generación de claves criptográficas. El sistema, implementado en el lenguaje Go, explora la relación entre sistemas dinámicos complejos y la criptografía, evaluando la calidad de las claves generadas y su aplicabilidad en el cifrado de texto mediante operaciones XOR. Se presentan los fundamentos teóricos, la metodología de implementación, los resultados obtenidos y una discusión sobre la seguridad y limitaciones del enfoque.

---

## Índice

1. [Introducción](#introducción)
2. [Marco Teórico](#marco-teórico)
3. [Metodología](#metodología)
4. [Resultados](#resultados)
5. [Discusión](#discusión)
6. [Conclusiones](#conclusiones)
7. [Referencias](#referencias)
8. [Anexos](#anexos)

---

## Introducción

La criptografía moderna busca métodos innovadores para la generación de claves seguras. Este proyecto propone un enfoque experimental: utilizar la evolución del Juego de la Vida de Conway como fuente de entropía para la creación de claves criptográficas. El objetivo es analizar la viabilidad de este método y su potencial como herramienta educativa y de investigación.

---

## Marco Teórico

### Juego de la Vida de Conway

El Juego de la Vida es un autómata celular propuesto por John Conway en 1970. Consiste en una cuadrícula de celdas que evolucionan según reglas simples, generando patrones complejos y caóticos. Su comportamiento pseudoaleatorio lo hace interesante para aplicaciones en criptografía.

### Criptografía XOR

El cifrado XOR es una técnica básica donde cada bit del texto se combina con un bit de la clave mediante la operación lógica XOR. Su seguridad depende completamente de la aleatoriedad y el secreto de la clave.

### Generación de Entropía

La entropía mide la aleatoriedad de un sistema. En criptografía, una clave con alta entropía es esencial para evitar ataques de predicción o fuerza bruta.

---

## Metodología

El sistema fue desarrollado en Go y sigue los siguientes pasos:

1. **Ingreso de texto:** El usuario introduce el mensaje a cifrar.
2. **Generación de semilla:** Se crea una semilla aleatoria criptográficamente segura.
3. **Inicialización del tablero:** Se genera un tablero de 50x50 celdas.
4. **Evolución:** El tablero evoluciona durante 100 generaciones.
5. **Extracción de clave:** El estado final se convierte en una clave binaria de 2,500 bits.
6. **Cifrado:** El texto se cifra usando XOR con la clave.
7. **Análisis:** Se evalúa la entropía y la calidad de la clave.
8. **Archivos generados:** Se guardan el texto original, el cifrado, la clave y la información de la sesión.

El código fuente está modularizado en archivos para la lógica principal, el autómata, el análisis y la automatización (Docker y scripts).

---

## Resultados

El sistema genera los siguientes archivos:

- `original_text.txt`: Texto original.
- `encrypted_text.txt`: Texto cifrado en hexadecimal.
- `cryptographic_key.bin`: Clave binaria generada.
- `encryption_info.txt`: Información de la sesión.

Ejemplo de ejecución:

- Texto original: Hola mundo, este es mi mensaje secreto usando el Juego de la Vida!
- Texto cifrado: 486f6d61...
- Longitud de la clave: 2,500 bits.
- Entropía y balance de bits evaluados automáticamente.

---

## Discusión

El uso del Juego de la Vida como generador de claves introduce un alto grado de complejidad y entropía, pero también desafíos en cuanto a la reproducibilidad y seguridad real frente a algoritmos estándar como AES. El sistema es útil como herramienta educativa y para explorar la relación entre autómatas celulares y criptografía, pero no debe usarse en aplicaciones críticas.

---

## Conclusiones

El proyecto demuestra que es posible utilizar autómatas celulares para la generación de claves criptográficas con alta entropía. Sin embargo, la seguridad depende de la confidencialidad de la semilla y la robustez del sistema frente a ataques. Se recomienda su uso con fines educativos y experimentales.

---

## Referencias

- Conway, J. H. (1970). The Game of Life. Scientific American.
- Schneier, B. (1996). Applied Cryptography. Wiley.
- [Juego de la Vida de Conway - Wikipedia](https://es.wikipedia.org/wiki/Juego_de_la_vida)
- [XOR cipher - Wikipedia](https://en.wikipedia.org/wiki/XOR_cipher)

---

## Anexos

### Estructura del Proyecto

```
game-life/
├── main.go
├── cryptography.go
├── analytics.go
├── Dockerfile
├── demo.sh
├── original_text.txt
├── encrypted_text.txt
├── cryptographic_key.bin
├── encryption_info.txt
├── README.md
```

### Fragmento de Código Principal

Ver archivo `main.go` para la lógica de interacción y cifrado.

```go

// -> analytics.go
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


// -> cryptography.go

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


// -> main.go

package main

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	fmt.Println("=== SISTEMA DE ENCRIPTACIÓN CON JUEGO DE LA VIDA DE CONWAY ===")
	fmt.Println("Este programa utiliza el Juego de la Vida para generar claves criptográficas.")
	fmt.Println()

	// Solicitar texto al usuario
	text := getUserInput()
	if text == "" {
		fmt.Println("No se ingresó texto válido.")
		return
	}

	fmt.Printf("\n📝 Texto original: %s\n", text)
	fmt.Printf("📊 Longitud del texto: %d caracteres\n\n", len(text))

	// Generar semilla inicial aleatoria
	fmt.Println("🎲 Generando semilla aleatoria inicial...")
	seed := generateRandomSeed()
	fmt.Printf("🔢 Semilla generada: %d\n\n", seed)

	// Inicializar juego con semilla
	fmt.Println("🎮 Inicializando el Juego de la Vida de Conway...")
	grid := NewGridWithSeed(seed)
	fmt.Printf("📏 Tablero creado: %dx%d células\n", Size, Size)
	fmt.Printf("📈 Células vivas iniciales: %d\n\n", grid.CountLiveCells())

	// Mostrar estado inicial
	fmt.Println("🔍 Estado inicial del tablero:")
	grid.Print()
	fmt.Println()

	// Simular evolución
	fmt.Printf("⏳ Simulando %d generaciones...\n", Generations)
	for i := 0; i < Generations; i++ {
		grid = grid.NextGeneration()
		analyzeGeneration(grid, i+1)
	}
	fmt.Println()

	// Mostrar estado final
	fmt.Println("🏁 Estado final del tablero:")
	grid.Print()
	fmt.Println()

	// Analizar patrones del tablero final
	analyzePatterns(grid)
	fmt.Println()

	// Exportar a binario (clave criptográfica)
	fmt.Println("🔐 Generando clave criptográfica del estado final...")
	key := ExportToBinary(grid)
	fmt.Printf("📊 Clave generada: %d bytes\n", len(key))
	fmt.Printf("🔍 Primeros 32 bytes: %v\n\n", key[:min(32, len(key))])

	// Analizar calidad de la clave
	analyzeKey(key)
	fmt.Println()

	// Encriptar el texto
	fmt.Println("🔒 Encriptando texto...")
	encryptedText := encryptText(text, key)
	fmt.Printf("✅ Texto encriptado: %s\n\n", encryptedText)

	// Desencriptar para verificar
	fmt.Println("🔓 Verificando desencriptación...")
	decryptedText := decryptText(encryptedText, key)
	fmt.Printf("✅ Texto desencriptado: %s\n", decryptedText)

	// Verificar integridad
	if text == decryptedText {
		fmt.Println("✅ ¡Encriptación exitosa! El texto coincide.")
	} else {
		fmt.Println("❌ Error: El texto desencriptado no coincide.")
	}

	// Guardar archivos
	fmt.Println("\n💾 Guardando archivos...")
	saveResults(text, encryptedText, key, seed)

	fmt.Println("\n🎉 ¡Proceso completado exitosamente!")
}

func getUserInput() string {
	fmt.Print("Ingresa el texto que deseas encriptar: ")
	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error al leer entrada: %v\n", err)
		return ""
	}
	return strings.TrimSpace(text)
}

func generateRandomSeed() int64 {
	var bytes [8]byte
	_, err := rand.Read(bytes[:])
	if err != nil {
		// Fallback a tiempo actual si falla la generación segura
		return time.Now().UnixNano()
	}
	return int64(binary.LittleEndian.Uint64(bytes[:]))
}

func encryptText(text string, key []byte) string {
	if len(key) == 0 {
		return text
	}

	encrypted := make([]byte, len(text))
	for i, char := range []byte(text) {
		keyByte := key[i%len(key)]
		encrypted[i] = char ^ keyByte
	}

	// Convertir a string hexadecimal para visualización
	result := ""
	for _, b := range encrypted {
		result += fmt.Sprintf("%02x", b)
	}
	return result
}

func decryptText(encryptedHex string, key []byte) string {
	if len(key) == 0 || len(encryptedHex)%2 != 0 {
		return ""
	}

	// Convertir de hexadecimal a bytes
	encrypted := make([]byte, len(encryptedHex)/2)
	for i := 0; i < len(encryptedHex); i += 2 {
		var b byte
		fmt.Sscanf(encryptedHex[i:i+2], "%02x", &b)
		encrypted[i/2] = b
	}

	// Desencriptar
	decrypted := make([]byte, len(encrypted))
	for i, encByte := range encrypted {
		keyByte := key[i%len(key)]
		decrypted[i] = encByte ^ keyByte
	}

	return string(decrypted)
}

func saveResults(originalText, encryptedText string, key []byte, seed int64) {
	// Guardar texto original
	err := os.WriteFile("original_text.txt", []byte(originalText), 0644)
	if err != nil {
		fmt.Printf("Error guardando texto original: %v\n", err)
	} else {
		fmt.Println("✅ Texto original guardado en: original_text.txt")
	}

	// Guardar texto encriptado
	err = os.WriteFile("encrypted_text.txt", []byte(encryptedText), 0644)
	if err != nil {
		fmt.Printf("Error guardando texto encriptado: %v\n", err)
	} else {
		fmt.Println("✅ Texto encriptado guardado en: encrypted_text.txt")
	}

	// Guardar clave criptográfica
	err = os.WriteFile("cryptographic_key.bin", key, 0644)
	if err != nil {
		fmt.Printf("Error guardando clave: %v\n", err)
	} else {
		fmt.Println("✅ Clave criptográfica guardada en: cryptographic_key.bin")
	}

	// Guardar información de la sesión
	info := "=== INFORMACIÓN DE ENCRIPTACIÓN ===\n"
	fmt.Println(info)
	info += fmt.Sprintf("Fecha: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	info += fmt.Sprintf("Semilla inicial: %d\n", seed)
	info += fmt.Sprintf("Generaciones simuladas: %d\n", Generations)
	info += fmt.Sprintf("Tamaño del tablero: %dx%d\n", Size, Size)
	info += fmt.Sprintf("Longitud del texto: %d caracteres\n", len(originalText))
	info += fmt.Sprintf("Longitud de la clave: %d bytes\n", len(key))
	info += fmt.Sprintf("\nTexto original: %s\n", originalText)
	info += fmt.Sprintf("\nTexto encriptado: %s\n", encryptedText)

	err = os.WriteFile("encryption_info.txt", []byte(info), 0644)
	if err != nil {
		fmt.Printf("Error guardando información: %v\n", err)
	} else {
		fmt.Println("✅ Información de sesión guardada en: encryption_info.txt")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```


## Archivos generados

- **original_text.txt**: Contiene el texto original ingresado por el usuario.
- **encrypted_text.txt**: Contiene el texto cifrado en formato hexadecimal.
- **cryptographic_key.bin**: Archivo binario con la clave generada a partir del estado final del tablero.
- **encryption_info.txt**: Documento con información de la sesión de encriptación, incluyendo semilla, parámetros y resumen del proceso.

### Anexos visuales

A continuación, se presentan capturas de pantalla del funcionamiento del sistema y los resultados obtenidos:

**Figura 1.** Interfaz inicial del sistema  
![Figura 1: Interfaz inicial](figura1_interfaz_inicial.png)

**Figura 2.** Visualización del tablero y generación de clave  
![Figura 2: Tablero y clave](figura2_tablero_clave.png)

**Figura 3.** Proceso de encriptación y desencriptación  
![Figura 3: Encriptación y desencriptación](figura3_encriptacion_desencriptacion.png)

**Figura 4.** Archivos generados tras la ejecución  
![Figura 4: Archivos generados](figura4_archivos_generados.png)

---
