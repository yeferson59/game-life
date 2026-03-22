#!/bin/bash

echo "🎮 DEMO DEL SISTEMA DE ENCRIPTACIÓN CON JUEGO DE LA VIDA"
echo "======================================================="
echo ""
echo "Este script demuestra el funcionamiento del sistema..."
echo ""

# Crear un archivo temporal con texto de prueba
echo "Hola mundo, este es mi mensaje secreto usando el Juego de la Vida!" > temp_input.txt

echo "📝 Texto de entrada:"
cat temp_input.txt
echo ""

echo "🚀 Ejecutando el sistema de encriptación..."
echo "==========================================="

# Ejecutar el programa con el texto de entrada
./game-life < temp_input.txt

echo ""
echo "📁 Archivos generados:"
echo "======================"
ls -la *.txt *.bin 2>/dev/null | grep -E '\.(txt|bin)$' || echo "Los archivos se generarán durante la ejecución interactiva"

echo ""
echo "✅ Demo completado. Para usar interactivamente, ejecuta: ./game-life"

# Limpiar archivo temporal
rm -f temp_input.txt
