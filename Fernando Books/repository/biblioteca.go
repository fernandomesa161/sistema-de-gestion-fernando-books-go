package repository

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/models"
)

// GestorInventario define el contrato de operaciones del repositorio .
type GestorInventario interface {
	AgregarLibro(libro *models.Libro) error
	BuscarPorID(id int) (*models.Libro, error)
	BuscarPorAutor(nombre string) []*models.Libro
	ListarLibros() []*models.Libro
	ListarDisponibles() []*models.Libro
	ActualizarLibro(id int, titulo, autor string, disponible bool) (*models.Libro, error)
	PrestarLibro(id int) error
	DevolverLibro(id int) error
	EliminarLibro(id int) error
	SiguienteIDDisponible() int
}

// BibliotecaMemoria implementa GestorInventario utilizando un map en memoria y sync.RWMutex.
type BibliotecaMemoria struct {
	catalogo map[int]*models.Libro
	mu       sync.RWMutex
}

// NewBibliotecaMemoria inicializa el mapa interno para evitar asignaciones sobre nil.
func NewBibliotecaMemoria() *BibliotecaMemoria {
	return &BibliotecaMemoria{
		catalogo: make(map[int]*models.Libro),
	}
}

// Siguiente ID Disponible calcula un ID libre si la petición POST no envía uno.
func (b *BibliotecaMemoria) SiguienteIDDisponible() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	maxID := 0
	for id := range b.catalogo {
		if id > maxID {
			maxID = id
		}
	}
	return maxID + 1
}

// AgregarLibro inserta un ejemplar verificando previamente que el ID no esté duplicado.
func (b *BibliotecaMemoria) AgregarLibro(libro *models.Libro) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.catalogo[libro.GetID()]; existe {
		return fmt.Errorf("ya existe un libro registrado con el ID %d", libro.GetID())
	}
	b.catalogo[libro.GetID()] = libro
	return nil
}

// BuscarPorID realiza una búsqueda directa en el mapa y devuelve error si no existe.
func (b *BibliotecaMemoria) BuscarPorID(id int) (*models.Libro, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	libro, existe := b.catalogo[id]
	if !existe {
		return nil, errors.New("no se encontró ningún libro con el ID especificado")
	}
	return libro, nil
}

// BuscarPorAutor filtra los ejemplares cuyo autor coincida parcialmente.
func (b *BibliotecaMemoria) BuscarPorAutor(nombre string) []*models.Libro {
	b.mu.RLock()
	defer b.mu.RUnlock()
	busqueda := strings.ToLower(strings.TrimSpace(nombre))
	lista := make([]*models.Libro, 0)
	for _, libro := range b.catalogo {
		if strings.Contains(strings.ToLower(libro.GetAutor()), busqueda) {
			lista = append(lista, libro)
		}
	}
	return lista
}

// ListarLibros recorre el mapa y construye un slice dinámico con todos los ejemplares.
func (b *BibliotecaMemoria) ListarLibros() []*models.Libro {
	b.mu.RLock()
	defer b.mu.RUnlock()
	lista := make([]*models.Libro, 0, len(b.catalogo))
	for _, libro := range b.catalogo {
		lista = append(lista, libro)
	}
	return lista
}

// ListarDisponibles devuelve únicamente los libros disponibles para préstamo.
func (b *BibliotecaMemoria) ListarDisponibles() []*models.Libro {
	b.mu.RLock()
	defer b.mu.RUnlock()
	lista := make([]*models.Libro, 0)
	for _, libro := range b.catalogo {
		if libro.EstaDisponible() {
			lista = append(lista, libro)
		}
	}
	return lista
}

// ActualizarLibro modifica los datos de un libro existente.
func (b *BibliotecaMemoria) ActualizarLibro(id int, titulo, autor string, disponible bool) (*models.Libro, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	libro, existe := b.catalogo[id]
	if !existe {
		return nil, errors.New("no se encontró ningún libro con el ID especificado")
	}
	if err := libro.Actualizar(titulo, autor, disponible); err != nil {
		return nil, err
	}
	return libro, nil
}

// PrestarLibro coordina la localización del ejemplar y delega el cambio de estado al modelo.
func (b *BibliotecaMemoria) PrestarLibro(id int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	libro, existe := b.catalogo[id]
	if !existe {
		return errors.New("no se encontró ningún libro con el ID especificado")
	}
	return libro.Prestar()
}

// DevolverLibro coordina la localización del ejemplar y restablece su disponibilidad.
func (b *BibliotecaMemoria) DevolverLibro(id int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	libro, existe := b.catalogo[id]
	if !existe {
		return errors.New("no se encontró ningún libro con el ID especificado")
	}
	return libro.Devolver()
}

// EliminarLibro remueve un ejemplar del mapa en memoria.
func (b *BibliotecaMemoria) EliminarLibro(id int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.catalogo[id]; !existe {
		return errors.New("no se encontró ningún libro con el ID especificado")
	}
	delete(b.catalogo, id)
	return nil
}
