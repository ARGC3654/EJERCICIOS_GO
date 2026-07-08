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

	// 1. Leer color favorito
	fmt.Print("Ingrese su color favorito: ")
	color, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error al leer el color:", err)
		return
	}

	// Limpiar el salto de línea
	color = strings.TrimSpace(color)

	// Mostrar el resultado
	fmt.Println("Tu color favorito es:", color)
}
