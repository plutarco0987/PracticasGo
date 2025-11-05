package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	// Ejercicio 1
	//var s string = "hola mundo hola go go go"
	//Ejercicio1(s)

	// Ejercicio 2
	//Ejercicio2()

	// Ejercicio 3
	//Ejercicio3("((()))")
	//Ejercicio3("((())")

	// Ejercicio 4
	// empleado := Empleado{Nombre: "Juan", Salario: 12000}
	// empleado2 := Empleado{Nombre: "Juan", Salario: 1000}
	// fmt.Printf("El Salario del empleado es %d y su impuesto %.2f\n", empleado.Salario, empleado.Ejercicio4())
	// fmt.Printf("El Salario del empleado es %d y su impuesto %.2f\n", empleado2.Salario, empleado2.Ejercicio4())

	// Ejercicio 5
	// numeros := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// pares := Ejercicio5(numeros)
	// fmt.Println("Números pares:", pares)

	// 	fmt.Println("=== Ejemplo 1: Función Async ===")
	// EjemploAsync()

	fmt.Println("\n=== Ejemplo 2: Multihilos (goroutines con WaitGroup) ===")
	//EjemploMultihilos()
	EjemploConLimite()
}

// /Contar palabras en una frase
func Ejercicio1(s string) {
	mapa := make(map[string]int)
	for _, palabra := range strings.Fields(s) {
		mapa[palabra]++
	}
	for palabra, cantidad := range mapa {
		fmt.Printf("La palabra '%s' aparece %d veces\n", palabra, cantidad)
	}
}

// suma todos los numeros de un archivo
func Ejercicio2() {
	//abro el archivo
	f, err := os.Open("numeros.txt")
	//verifico si hubo un error
	if err != nil {
		fmt.Println("Error al abrir el archivo:", err)
		return
	}
	//cierro el archivo al finalizar
	defer f.Close()

	//leo el archivo linea por linea
	scanner := bufio.NewScanner(f)
	suma := 0
	for scanner.Scan() {
		linea := scanner.Text()
		//convierto la linea a numero
		numero, err := strconv.Atoi(linea)
		if err == nil {
			suma += numero
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error al leer el archivo:", err)
		return
	}
	fmt.Println("La suma de los números es:", suma)
}

// Validar paréntesis balanceados
func Ejercicio3(s string) {
	mapa := make(map[string]int)
	for _, r := range s {
		if r == '(' {
			mapa["("]++
		} else if r == ')' {
			mapa[")"]++
		}
	}
	if mapa["("] == mapa[")"] {
		fmt.Println("Los paréntesis están balanceados.")
	} else {
		fmt.Println("Los paréntesis NO están balanceados.")
	}
}

type Empleado struct {
	Nombre  string
	Salario int
}

func (e Empleado) Ejercicio4() float64 {
	if e.Salario > 10000 {
		return float64(e.Salario) * 0.10
	}
	return 0.0
}

// iltrar números pares
func Ejercicio5(s []int) []int {
	var pares []int
	for _, num := range s {
		if num%2 == 0 {
			pares = append(pares, num)
		}
	}
	return pares
}

// -------------------------------------------------------------------
// 1️⃣ Ejemplo de función “async” (goroutine simple)
// -------------------------------------------------------------------
func tarea(nombre string) {
	for i := 1; i <= 3; i++ {
		fmt.Println(nombre, "→ paso", i)
		time.Sleep(time.Second)
	}
}

func EjemploAsync() {
	go tarea("Proceso A") // asíncrono
	go tarea("Proceso B") // asíncrono

	// Espera un poco para dejar que terminen (solo demostración)
	time.Sleep(4 * time.Second)
	fmt.Println("Async terminado.\n")
}

// -------------------------------------------------------------------
// 2️⃣ Ejemplo multihilos reales (varias goroutines con WaitGroup)
// -------------------------------------------------------------------
func trabajo(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Iniciando trabajo", id)
	time.Sleep(5 * time.Second)
	fmt.Println("Finalizando trabajo", id)
}

func EjemploMultihilos() {
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go trabajo(i, &wg)
	}
	wg.Wait()
	fmt.Println("Todos los trabajos terminados.\n")
}

func trabajo2(id int, wg *sync.WaitGroup, semaforo chan struct{}) {
	defer wg.Done()

	// Tomar espacio en el semáforo
	//aqui lo define el semaforo y lo asigna
	semaforo <- struct{}{}
	//una ves que termine lo livera y otros pueden trabajarlo
	defer func() { <-semaforo }() // liberar al final

	fmt.Println("Iniciando trabajo", id)
	time.Sleep(2 * time.Second)
	fmt.Println("Finalizando trabajo", id)
}

func EjemploConLimite() {
	var wg sync.WaitGroup
	semaforo := make(chan struct{}, 2) // solo 2 en paralelo

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go trabajo2(i, &wg, semaforo)
	}

	wg.Wait()
	fmt.Println("Todos los trabajos terminados.")
}
