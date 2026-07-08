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

	// 2. Leer comida favorita
	fmt.Print("Ingrese su comida favorita: ")
	comida, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error al leer la comida:", err)
		return
	}

	comida = strings.TrimSpace(comida)

	// Mensaje personalizado
	fmt.Printf("Me gusta mucho la %s también\n", comida)
}
