package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/api"
	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/models"
	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/repository"
)

func main() {
	// Se trabaja contra la interfaz GestorInventario para mantener bajo acoplamiento
	var sistema repository.GestorInventario = repository.NewBibliotecaMemoria()
	scanner := bufio.NewScanner(os.Stdin)

	// Precarga de datos iniciales para demostración funcional
	l1, _ := models.NewLibro(1, "Código Limpio", "Robert C. Martin")
	l2, _ := models.NewLibro(2, "Redes de Computadoras", "Andrew S. Tanenbaum")
	_ = sistema.AgregarLibro(l1)
	_ = sistema.AgregarLibro(l2)

	// Inicia la API REST con los 9 servicios web compartiendo la misma instancia del sistema
	servidorAPI := api.NewHandler(sistema)
	go servidorAPI.IniciarServidor(":8008")
	fmt.Println("API REST activa en http://localhost:8008/api/libros")

	for {
		fmt.Println("\n==========================================")
		fmt.Println("   SISTEMA DE GESTIÓN: FERNANDO BOOKS")
		fmt.Println("==========================================")
		fmt.Println("1. Registrar nuevo libro")
		fmt.Println("2. Listar catálogo completo")
		fmt.Println("3. Buscar libro por ID")
		fmt.Println("4. Prestar libro")
		fmt.Println("5. Salir")
		fmt.Print("Selecciona una opción: ")

		if !scanner.Scan() {
			break
		}
		opcion := strings.TrimSpace(scanner.Text())

		switch opcion {
		case "1":
			fmt.Print("Ingresa el ID numérico del libro: ")
			scanner.Scan()
			id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Error: El ID debe ser un número entero.")
				continue
			}

			fmt.Print("Ingresa el título: ")
			scanner.Scan()
			titulo := strings.TrimSpace(scanner.Text())

			fmt.Print("Ingresa el autor: ")
			scanner.Scan()
			autor := strings.TrimSpace(scanner.Text())

			nuevoLibro, err := models.NewLibro(id, titulo, autor)
			if err != nil {
				fmt.Println("Error de validación:", err)
				continue
			}

			if err := sistema.AgregarLibro(nuevoLibro); err != nil {
				fmt.Println("Error al guardar:", err)
			} else {
				fmt.Println("Libro registrado correctamente en el sistema.")
			}

		case "2":
			libros := sistema.ListarLibros()
			fmt.Println("\n--- Catálogo Actual ---")
			for _, l := range libros {
				estado := "Disponible"
				if !l.EstaDisponible() {
					estado = "Prestado"
				}
				fmt.Printf("[ID: %d] %s - %s | Estado: %s\n", l.GetID(), l.GetTitulo(), l.GetAutor(), estado)
			}

		case "3":
			fmt.Print("Ingresa el ID a buscar: ")
			scanner.Scan()
			id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Error: ID inválido.")
				continue
			}

			libro, err := sistema.BuscarPorID(id)
			if err != nil {
				fmt.Println("Aviso:", err)
			} else {
				fmt.Printf("Encontrado -> ID: %d | Título: %s | Autor: %s | Disponible: %v\n",
					libro.GetID(), libro.GetTitulo(), libro.GetAutor(), libro.EstaDisponible())
			}

		case "4":
			fmt.Print("Ingresa el ID del libro a prestar: ")
			scanner.Scan()
			id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Error: ID inválido.")
				continue
			}

			if err := sistema.PrestarLibro(id); err != nil {
				fmt.Println("No se pudo completar el préstamo:", err)
			} else {
				fmt.Println("Préstamo registrado con éxito.")
			}

		case "5":
			fmt.Println("Cerrando sistema Fernando Books...")
			return

		default:
			fmt.Println("Opción no válida, intenta nuevamente.")
		}
	}
}
