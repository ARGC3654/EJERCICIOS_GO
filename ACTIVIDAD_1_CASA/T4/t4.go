package main

import (
	"bufio"
	"fmt"
	"os"

	//"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Leer Nombre
	fmt.Print("Ingrese su nombre: ")
	nombre, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error al leer el nombre:", err)
		return
	}
	nombre = strings.TrimSpace(nombre)

	// Leer Carrera o profesión
	fmt.Print("Ingrese su carrera o profesión: ")
	carrera, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error al leer la carrera:", err)
		return
	}
	carrera = strings.TrimSpace(carrera)

	// Mostrar mensaje combinado
	fmt.Printf("%s es estudiante de %s\n", nombre, carrera)
}
