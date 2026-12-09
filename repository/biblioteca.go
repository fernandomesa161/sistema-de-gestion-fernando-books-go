package repository

import
(
	"errors"
	"fmt"

	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/models"
)

// GestorInventario define el contrato de operaciones del repositorio (Unidad 3 - Interfaces).
type GestorInventario interface {
	AgregarLibro(libro *models.Libro) error
	BuscarPorID(id int) (*models.Libro, error)
	PrestarLibro(id int) error
	ListarLibros() []*models.Libro
}

// BibliotecaMemoria implementa GestorInventario utilizando un map en memoria (Unidad 2).
type BibliotecaMemoria struct {
	catalogo map[int]*models.Libro
}

// NewBibliotecaMemoria inicializa el mapa interno para evitar asignaciones sobre nil.
func NewBibliotecaMemoria() *BibliotecaMemoria {
	return &BibliotecaMemoria{
		catalogo: make(map[int]*models.Libro),
	}
}

// AgregarLibro inserta un ejemplar verificando previamente que el ID no esté duplicado.
func (b *BibliotecaMemoria) AgregarLibro(libro *models.Libro) error {
	if _, existe := b.catalogo[libro.GetID()]; existe {
		return fmt.Errorf("ya existe un libro registrado con el ID %d", libro.GetID())
	}
	b.catalogo[libro.GetID()] = libro
	return nil
}

// BuscarPorID realiza una búsqueda directa en el mapa y devuelve error si no existe.
func (b *BibliotecaMemoria) BuscarPorID(id int) (*models.Libro, error) {
	libro, existe := b.catalogo[id]
	if !existe {
		return nil, errors.New("no se encontró ningún libro con el ID especificado")
	}
	return libro, nil
}

// PrestarLibro coordina la localización del ejemplar y delega el cambio de estado al modelo.
func (b *BibliotecaMemoria) PrestarLibro(id int) error {
	libro, err := b.BuscarPorID(id)
	if err != nil {
		return err
	}
	return libro.Prestar()
}

// ListarLibros recorre el mapa y construye un slice dinámico con todos los ejemplares.
func (b *BibliotecaMemoria) ListarLibros() []*models.Libro {
	lista := make([]*models.Libro, 0, len(b.catalogo))
	for _, libro := range b.catalogo {
		lista = append(lista, libro)
	}
	return lista
}
