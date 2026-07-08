package main

import "fmt"

func main() {
	fmt.Println("BIENVENIDO A LA APLICACIÓN DE 6TO COMPUTACIOÓN")
	nombre, err := leerTexto("INGRESE SU NOMBRE")
	if err != nil {
		fmt.Print("ERROR AL LEER EL NOMBRE", err)
		return
	}
	edad, err := leerTexto("INGRESE SU EDAD")
	if err != nil {
		fmt.Print("ERROR AL LEER LA EDAD", err)
		return
	}

	fmt.Printf("hola bro¡ %s, tienes %s años de edad \n", nombre, edad)

	//-VERIFICAR SI ES MAYOR DE EDAD

	if edad >= "18" {
		fmt.Printf("insano  %d, ERES MAYOR DE EDAD", edad)
	} else {
		fmt.Printf("%d, NO ERES MENOR DE EDAD", edad)

	}

	//-ESTRUCTURA II
	switch edad {
	case "18":
		fmt.Printf("%d, TU EDAD ES", edad)
	case "19":
		fmt.Printf("%d, TU EDAD ES", edad)
	default:
		fmt.Printf("%d, TU EDAD ES", edad)
	}

	//-ESTRUCTURA III ciclos

	for i := 0; i < 5; i++ {
		fmt.Printf("Iteración %d \n", i)
	}

	//-ESTRUCTURA 4 CICLO WHILE

	cont := 0
	for cont < 5 {
		cont++
		fmt.Printf("CONTADOR: %d \n", cont)

	}

	//-ESTRUCTURA 5 CICLO DO WHILE
	cont2 := 0
	for {
		fmt.Println(cont2)
		cont2++
		if cont2 > 5 {
			break
		}
	}

}
