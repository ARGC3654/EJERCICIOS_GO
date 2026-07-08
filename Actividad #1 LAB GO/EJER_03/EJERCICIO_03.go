package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// 3. Leer una frase completa
	fmt.Print("INGRESE UNA FRASE: ")
	frase, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("ERROR AL LEER LA FRASE:", err)
		return
	}

	// Eliminar espacios al inicio y al final
	frase = strings.TrimSpace(frase)

	// Mostrar el resultado
	fmt.Println("LA FRASE SIN ESPACIOS AL INICIO Y FINAL:", frase)
}
