package main

type Persona struct {
	Nombre string
	Edad   int
	Email  string
}

func main() {

	// 2
	p1 := Persona{"Joan", 30, "Joan@gmail.com"}
	p2 := Persona{"ALEX", 30, "ALEX@gmail.com"}
	p3 := Persona{"PEPE", 30, "PEPE@gmail.com"}
	p4 := Persona{"JUAN", 30, "JUAN@gmail.com"}
	p5 := Persona{"JOSE", 30, "JOSE@gmail.com"}
	p6 := Persona{"JUAREZ", 30, "JUAREZ@gmail.com"}
	p7 := Persona{"LEAL", 30, "LEAL@gmail.com"}
	p8 := Persona{"JOSEFINA", 30, "JOSEFINA@gmail.com"}
	p9 := Persona{"XOAN", 30, "XOAN@gmail.com"}
	p10 := Persona{"ABRAHAM", 30, "ABRAHAM@gmail.com"}

	// 2
	personas2 := []Persona{
		{Nombre: "YHUN", Edad: 14, Email: "YH@gmail.com"},
		{Nombre: "KIMBERLY", Edad: 16, Email: "KIM@gmail.com"},
		{Nombre: "STHEFANY", Edad: 18, Email: "STHEF@gmail.com"},
		{Nombre: "LISBET", Edad: 11, Email: "LIS@gmail.com"},
		{Nombre: "DIANA", Edad: 19, Email: "DIAN@gmail.com"},
		{Nombre: "CRISLEY", Edad: 12, Email: "CRIS@gmail.com"},
		{Nombre: "DAYANA", Edad: 18, Email: "DAYNA@gmail.com"},
		{Nombre: "MARIA", Edad: 11, Email: "MARIA@gmail.com"},
		{Nombre: "PAULA", Edad: 16, Email: "PAL@gmail.com"},
		{Nombre: "VICTORIA", Edad: 18, Email: "VIC@gmail.com"},
	}

	// 3
	var personas3 []Persona

	p := Persona{}

	p = Persona{Nombre: "ALAN", Edad: 10, Email: "ALM@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "JONATHAN", Edad: 9, Email: "JONAS@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "ABNER", Edad: 78, Email: "ABNER@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "ALAN", Edad: 67, Email: "ALN@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "FRANK", Edad: 56, Email: "FRANK@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "ROBERTO", Edad: 23, Email: "ROBERT@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "ALEJANDRO", Edad: 66, Email: "ALEJN@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "GALICIA", Edad: 34, Email: "GALIC@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "HECTOR", Edad: 20, Email: "HECTOR@gmail.com"}
	personas3 = append(personas3, p)

	p = Persona{Nombre: "JAVIER", Edad: 19, Email: "JAVIER@gmail.com"}
	personas3 = append(personas3, p)

}
