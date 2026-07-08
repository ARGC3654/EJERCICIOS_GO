package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("INGRESE LA CIUDAD: ")
	ciudad, _ := reader.ReadString('\n')
	ciudad = strings.TrimSpace(ciudad)

	fmt.Print("INGRESE EL PAÍS: ")
	pais, _ := reader.ReadString('\n')
	pais = strings.TrimSpace(pais)

	// Mostrar en una sola línea
	fmt.Printf("Usted vive en: %s - %s\n", ciudad, pais)
}
