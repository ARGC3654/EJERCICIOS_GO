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

	// 3. Leer nombre de mascota
	fmt.Print("Ingrese el nombre de su mascota: ")
	nombre, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error al leer el nombre:", err)
		return
	}

	nombre = strings.TrimSpace(nombre)

	// Mostrar resultado
	fmt.Println("Tu mascota se llama:", nombre)
}
