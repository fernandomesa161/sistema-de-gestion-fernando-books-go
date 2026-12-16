package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/models"
	"github.com/fernandomesa161/sistema-de-gestion-fernando-books-go/repository"
)

type Handler struct {
	sistema repository.GestorInventario
}

func NewHandler(s repository.GestorInventario) *Handler {
	return &Handler{sistema: s}
}

func obtenerID(r *http.Request) (int, error) {
	idStr := strings.TrimSpace(r.URL.Query().Get("id"))
	if idStr == "" {
		return 0, fmt.Errorf("falta el parámetro 'id' en la URL")
	}
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("el 'id' debe ser un número entero positivo")
	}
	return id, nil
}

// Servicio 1 (GET) y Servicio 2 (POST): /api/libros
func (h *Handler) librosHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		libros := h.sistema.ListarLibros()
		respuesta := make([]models.LibroJSON, 0, len(libros))
		for _, l := range libros {
			respuesta = append(respuesta, l.ToJSON())
		}
		json.NewEncoder(w).Encode(respuesta)

	case http.MethodPost:
		var entrada models.LibroJSON
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			http.Error(w, `{"error":"JSON inválido"}`, http.StatusBadRequest)
			return
		}
		if entrada.ID <= 0 {
			entrada.ID = h.sistema.SiguienteIDDisponible()
		}
		nuevoLibro, err := models.NewLibro(entrada.ID, strings.TrimSpace(entrada.Titulo), strings.TrimSpace(entrada.Autor))
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
			return
		}
		if err := h.sistema.AgregarLibro(nuevoLibro); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(nuevoLibro.ToJSON())

	default:
		http.Error(w, `{"error":"Método no permitido"}`, http.StatusMethodNotAllowed)
	}
}

// Servicio 3 (GET): /api/libros/buscar?id=1
func (h *Handler) buscarPorIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := obtenerID(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	libro, err := h.sistema.BuscarPorID(id)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(libro.ToJSON())
}

// Servicio 4 (GET): /api/libros/autor?nombre=Martin
func (h *Handler) buscarPorAutorHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	nombre := strings.TrimSpace(r.URL.Query().Get("nombre"))
	if nombre == "" {
		http.Error(w, `{"error":"Falta el parámetro 'nombre'"}`, http.StatusBadRequest)
		return
	}
	libros := h.sistema.BuscarPorAutor(nombre)
	respuesta := make([]models.LibroJSON, 0, len(libros))
	for _, l := range libros {
		respuesta = append(respuesta, l.ToJSON())
	}
	json.NewEncoder(w).Encode(respuesta)
}

// Servicio 5 (GET): /api/libros/disponibles
func (h *Handler) disponiblesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	libros := h.sistema.ListarDisponibles()
	respuesta := make([]models.LibroJSON, 0, len(libros))
	for _, l := range libros {
		respuesta = append(respuesta, l.ToJSON())
	}
	json.NewEncoder(w).Encode(respuesta)
}

// Servicio 6 (PUT): /api/libros/actualizar?id=1
func (h *Handler) actualizarHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"Usa método PUT"}`, http.StatusMethodNotAllowed)
		return
	}
	id, err := obtenerID(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	var datos models.LibroJSON
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, `{"error":"JSON inválido"}`, http.StatusBadRequest)
		return
	}
	actualizado, err := h.sistema.ActualizarLibro(id, strings.TrimSpace(datos.Titulo), strings.TrimSpace(datos.Autor), datos.Disponible)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(actualizado.ToJSON())
}

// Servicio 7 (PUT): /api/libros/prestar?id=1
func (h *Handler) prestarHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"Usa método PUT"}`, http.StatusMethodNotAllowed)
		return
	}
	id, err := obtenerID(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	if err := h.sistema.PrestarLibro(id); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusConflict)
		return
	}
	libro, _ := h.sistema.BuscarPorID(id)
	json.NewEncoder(w).Encode(libro.ToJSON())
}

// Servicio 8 (PUT): /api/libros/devolver?id=1
func (h *Handler) devolverHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"Usa método PUT"}`, http.StatusMethodNotAllowed)
		return
	}
	id, err := obtenerID(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	if err := h.sistema.DevolverLibro(id); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusConflict)
		return
	}
	libro, _ := h.sistema.BuscarPorID(id)
	json.NewEncoder(w).Encode(libro.ToJSON())
}

// Servicio 9 (DELETE): /api/libros/eliminar?id=2
func (h *Handler) eliminarHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodDelete {
		http.Error(w, `{"error":"Usa método DELETE"}`, http.StatusMethodNotAllowed)
		return
	}
	id, err := obtenerID(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	if err := h.sistema.EliminarLibro(id); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"mensaje": "Libro eliminado correctamente"})
}

// IniciarServidor registra los 9 servicios web en el puerto especificado.
func (h *Handler) IniciarServidor(puerto string) {
	http.HandleFunc("/api/libros", h.librosHandler)
	http.HandleFunc("/api/libros/buscar", h.buscarPorIDHandler)
	http.HandleFunc("/api/libros/autor", h.buscarPorAutorHandler)
	http.HandleFunc("/api/libros/disponibles", h.disponiblesHandler)
	http.HandleFunc("/api/libros/actualizar", h.actualizarHandler)
	http.HandleFunc("/api/libros/prestar", h.prestarHandler)
	http.HandleFunc("/api/libros/devolver", h.devolverHandler)
	http.HandleFunc("/api/libros/eliminar", h.eliminarHandler)

	if err := http.ListenAndServe(puerto, nil); err != nil {
		fmt.Println("\n[Error en servidor HTTP]:", err)
	}
}
