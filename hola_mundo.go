package main

import (
	"bufio"
	"fmt"
	"os"

	//"strconv"
	"strings"
)

func main() {
	//reader := os.Stdin
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("INGRESE UN NUMERO: ")
	nombre, _ := reader.ReadString('\n')
	nombre = strings.TrimSpace(nombre)

	//VERSION 2: MANEJO DE ERRORES
	fmt.Print("EDAD: ")
	edad, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("ERROR AL LEER EDAD", err)
		return
	}
	edad = strings.TrimSpace(edad)
	fmt.Println("EDAD: ", edad)
}
