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
func (l *Libro) EstaDisponible() bool { return l.disponible }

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
