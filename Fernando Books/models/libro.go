package models

import "errors"

// Libro representa un ejemplar dentro del catálogo de la biblioteca.
// Sus campos inician en minúscula para aplicar encapsulación a nivel de paquete.
type Libro struct {
	id         int
	titulo     string
	autor      string
	disponible bool
}

// LibroJSON sirve para serializar y deserializar hacia/desde la API REST sin romper la encapsulación.
type LibroJSON struct {
	ID         int    `json:"id"`
	Titulo     string `json:"titulo"`
	Autor      string `json:"autor"`
	Disponible bool   `json:"disponible"`
}

// NewLibro actúa como constructor validando que los campos obligatorios no estén vacíos.
func NewLibro(id int, titulo, autor string) (*Libro, error) {
	if titulo == "" || autor == "" {
		return nil, errors.New("el título y el autor del libro son obligatorios")
	}
	return &Libro{
		id:         id,
		titulo:     titulo,
		autor:      autor,
		disponible: true,
	}, nil
}

// Métodos de acceso (Getters) para consulta controlada de atributos encapsulados.
func (l *Libro) GetID() int           { return l.id }
func (l *Libro) GetTitulo() string    { return l.titulo }
func (l *Libro) GetAutor() string     { return l.autor }
func (l *Libro) EstaDisponible() bool { return l.disponible }

// ToJSON convierte la entidad encapsulada en una estructura serializable.
func (l *Libro) ToJSON() LibroJSON {
	return LibroJSON{
		ID:         l.id,
		Titulo:     l.titulo,
		Autor:      l.autor,
		Disponible: l.disponible,
	}
}

// Actualizar modifica los datos del libro de forma controlada.
func (l *Libro) Actualizar(titulo, autor string, disponible bool) error {
	if titulo == "" || autor == "" {
		return errors.New("el título y el autor no pueden quedar vacíos")
	}
	l.titulo = titulo
	l.autor = autor
	l.disponible = disponible
	return nil
}

// Prestar valida la disponibilidad actual antes de modificar el estado encapsulado.
func (l *Libro) Prestar() error {
	if !l.disponible {
		return errors.New("el ejemplar ya se encuentra prestado a otro usuario")
	}
	l.disponible = false
	return nil
}

// Devolver restablece el estado disponible verificando que el libro estuviera prestado.
func (l *Libro) Devolver() error {
	if l.disponible {
		return errors.New("el ejemplar ya estaba disponible en inventario")
	}
	l.disponible = true
	return nil
}
