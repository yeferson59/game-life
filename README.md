# 🎮 Sistema de Encriptación con Juego de la Vida de Conway

## 📋 Descripción

Este proyecto implementa un **sistema de encriptación único** que utiliza el famoso **Juego de la Vida de Conway** para generar claves criptográficas. El autómata celular evoluciona durante 100 generaciones en un tablero de 50x50 células, creando patrones complejos y aparentemente aleatorios que se convierten en una clave binaria para encriptar texto.

## 🔬 ¿Cómo funciona?

1. **🎲 Generación de Semilla**: Se crea una semilla criptográficamente segura
2. **🎮 Inicialización**: Se genera un tablero de 50x50 células usando la semilla
3. **⏳ Evolución**: El tablero evoluciona durante 100 generaciones siguiendo las reglas de Conway
4. **🔐 Extracción de Clave**: El estado final se convierte en una clave binaria de 2,500 bits
5. **🔒 Encriptación**: Se usa XOR con la clave para encriptar el texto
6. **📊 Análisis**: Se evalúa la calidad criptográfica de la clave generada

## 🏗️ Estructura del Proyecto

```
game-life/
├── main.go          # Programa principal e interfaz de usuario
├── cryptography.go  # Implementación del Juego de la Vida
├── analytics.go     # Análisis estadístico y de calidad
├── prueba.go        # Funciones de prueba
├── go.mod           # Dependencias del proyecto
└── README.md        # Esta documentación
```

## 🚀 Uso

### Compilar y ejecutar:
```bash
go run .
```

### Ejemplo de uso:
```
=== SISTEMA DE ENCRIPTACIÓN CON JUEGO DE LA VIDA DE CONWAY ===
Este programa utiliza el Juego de la Vida para generar claves criptográficas.

Ingresa el texto que deseas encriptar: Hola mundo secreto
```

El programa te mostrará:
- 📝 Visualización del tablero inicial y final
- 📊 Estadísticas de cada generación
- 🔍 Análisis de patrones y entropía
- 🔑 Calidad de la clave criptográfica
- 🔒 Proceso completo de encriptación/desencriptación

## 📁 Archivos Generados

El programa crea automáticamente:
- `original_text.txt` - Texto original ingresado
- `encrypted_text.txt` - Texto encriptado en hexadecimal
- `cryptographic_key.bin` - Clave binaria generada
- `encryption_info.txt` - Información completa de la sesión

## 🧮 Características Técnicas

### Parámetros del Juego de la Vida:
- **Tablero**: 50x50 células (2,500 células totales)
- **Generaciones**: 100 iteraciones
- **Bordes**: Toroidales (los bordes se conectan)
- **Reglas**: Clásicas de Conway

### Análisis Criptográfico:
- **Entropía**: Medición de aleatoriedad
- **Balance de bits**: Proporción 0s/1s
- **Detección de patrones**: Bloques y estructuras
- **Calidad de clave**: Evaluación automática

## 🔒 Seguridad

### Fortalezas:
- ✅ Semilla criptográficamente segura
- ✅ Clave de 2,500 bits de longitud
- ✅ Comportamiento caótico del sistema
- ✅ Análise de calidad automático

### Consideraciones:
- ⚠️ Es un proyecto educativo/experimental
- ⚠️ No reemplaza algoritmos estándar como AES
- ⚠️ La clave debe mantenerse absolutamente secreta

## 🎯 Casos de Uso

- 📚 **Educativo**: Aprender sobre autómatas celulares y criptografía
- 🔬 **Investigación**: Explorar la generación de números pseudoaleatorios
- 🎮 **Entretenimiento**: Visualizar evolución de patrones complejos
- 🔐 **Prototipo**: Base para sistemas de encriptación más avanzados

## 🛠️ Requisitos

- Go 1.24.4 o superior
- Terminal con soporte para caracteres Unicode (para visualización)

## 🔧 Personalización

Puedes modificar las constantes en `cryptography.go`:
```go
const (
    Size        = 50  // Tamaño del tablero
    Generations = 100 // Número de generaciones
    PreviewSize = 20  // Tamaño de vista previa
)
```

## 📖 Referencias

- [Juego de la Vida de Conway](https://es.wikipedia.org/wiki/Juego_de_la_vida)
- [Autómatas Celulares](https://mathworld.wolfram.com/CellularAutomaton.html)
- [Criptografía XOR](https://en.wikipedia.org/wiki/XOR_cipher)

## 👨‍💻 Autor

Desarrollado por Yeferson Toloza como proyecto educativo en Go.

---

*"La simplicidad es la máxima sofisticación"* - Leonardo da Vinci
