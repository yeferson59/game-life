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
