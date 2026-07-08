package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("NOMBRE: ")
	scanner.Scan()
	nombre := strings.TrimSpace(scanner.Text())

	fmt.Print("APELLIDO: ")
	scanner.Scan()
	apellido := strings.TrimSpace(scanner.Text())

	if err := scanner.Err(); err != nil {
		fmt.Println("Error al leer:", err)
		return
	}

	fmt.Printf("HOLA %s %s\n", strings.ToUpper(nombre), strings.ToUpper(apellido))
}
