#Sistema de Gestión de Libros en Go (`sistema-de-gestion-fernando-books-go`)

Fecha: 15 de diciembre de 2026

Autor
Michael Fernando Mesa Rivadeneira ([@fernandomesa161](https://github.com/fernandomesa161))

---

## Objetivo del Programa
Desarrollar una API REST y sistema de gestión bibliotecaria en Go (Golang) aplicando principios de programación funcional y una arquitectura modular por capas, garantizando el manejo seguro de operaciones concurrentes y la integridad en la gestión del catálogo de libros.

---

## Descripción de las Principales Funcionalidades
Registro de Libros (`POST /api/libros`):** Permite incorporar nuevos libros al catálogo validando la estructura JSON y evitando duplicidad de identificadores.
Consulta General e Individual (`GET /api/libros` y `GET /api/libros/{id}`):** Lista todos los libros almacenados o consulta un ejemplar específico mediante su ID.
Actualización de Registros (`PUT /api/libros/{id}`):** Modifica la información o el estado de disponibilidad de un libro existente.
Eliminación de Libros (`DELETE /api/libros/{id}`):** Remueve registros del catálogo devolviendo confirmación de estado.
Control de Concurrencia: Sincroniza lecturas y escrituras simultáneas en el repositorio mediante `sync.RWMutex` para evitar condiciones de carrera (*race conditions*).
Encapsulación de Datos: Separa las entidades del dominio de las estructuras de transferencia JSON (`LibroJSON`).

---

Estructura del Proyecto

text
sistema-de-gestion-fernando-books-go/
├── api/
│   └── handlers.go         # Controladores HTTP (GET, POST, PUT, DELETE) y manejo de JSON
├── models/
│   └── libro.go            # Modelos de dominio, lógica pura y estructura LibroJSON
├── repository/
│   └── biblioteca.go       # Almacenamiento en memoria y control de concurrencia (sync.RWMutex)
├── go.mod                  # Definición del módulo y dependencias en Go
├── main.go                 # Punto de entrada y configuración del servidor HTTP (puerto 8008)
└── README.md               # Documentación del proyecto


link videos youtube:
TRABAJO AUTONOMO 1 PROGRAMACION ORIENTADA A OBJETOS: https://www.youtube.com/watch?v=LIXQ9s7UYXI
TRABAJO AUTONOMO 2 PROGRAMACION ORIENTADA A OBJETO: https://www.youtube.com/watch?v=wGvtPJBwduM
Evaluación en Contacto con el Docente PROGRAMACION ORIENTADA A OBJETOS: https://www.youtube.com/watch?v=dIRKqL5oMjw
