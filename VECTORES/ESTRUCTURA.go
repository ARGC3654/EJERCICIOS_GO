package main

import (
	"fmt"
)

type Persona struct {
	Nombre string
	Edad   int
}

type Libro struct {
	Titulo string
	Autor  string
	Año    int
}

func main() {

	p1 := Persona{"Ana", 30}
	p2 := Persona{Nombre: "Luis", Edad: 18}

	fmt.Println(p1.Nombre, p1.Edad)
	fmt.Println(p2)

	p1.Edad = 40
	fmt.Println(p1)

	per := []Persona{
		{"Jose", 18},
		{"Victor", 19},
		{"Chiquin", 20},
	}

	fmt.Println(per)

	per2 := append(per, Persona{"Crisley", 21})

	fmt.Println(per2)

	for _, DATO := range per2 {
		fmt.Printf("DATO: Persona, Nombre: %s, EDAD: %d\n",
			DATO.Nombre, DATO.Edad)
	}

	libros := []Libro{
		{"100 años sin ti", "Gabriel García Márquez", 1967},
		{"El Hobbit", "rodrigo", 1937},
		{"Padre Rico Padre Pobre", "hirushima", 1997},
		{"c++", "Joe ", 2005},
		{"la loca", "kevin", 2007},
		{"el come galletas", "Rchez", 2013},
		{"la bomba", "Andrés Cazu", 2014},
		{"Mi Proyecto de Vida", "yo", 2014},
		{"no todo es para siempre", "victor", 2015},
		{"Harry Potter", "será", 1997},
	}

	for _, libro := range libros {
		fmt.Printf("Título: %s | Autor: %s | Año: %d\n", libro.Titulo, libro.Autor, libro.Año)
	}

	fmt.Println("\n Libros entre 2014 2015")

	for _, libro := range libros {
		if libro.Año >= 2014 && libro.Año <= 2015 {
			fmt.Printf("-> %s (Año: %d)\n", libro.Titulo, libro.Año)
		}
	}
}
