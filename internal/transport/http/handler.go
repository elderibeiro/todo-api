package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"todo-api/internal/domain/todo"
	"todo-api/internal/log"
	usecase "todo-api/internal/usecase/todo"
)

type Handler struct {
	Create *usecase.Create
	Get    *usecase.Get
	List   *usecase.List
	Update *usecase.Update
	Delete *usecase.Delete
	Logger log.Logger
}

func (h *Handler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error(r.Context(), "invalid request body", log.Field{Key: "error", Value: err.Error()})
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	t, err := h.Create.Execute(r.Context(), req.Title)
	if err != nil {
		writeError(r.Context(), w, err, h.Logger)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(toResponse(t))
}

func (h *Handler) ListTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.List.Execute(r.Context())
	if err != nil {
		writeError(r.Context(), w, err, h.Logger)
		return
	}

	resp := make([]TodoResponse, len(todos))
	for i, t := range todos {
		resp[i] = toResponse(t)
	}

	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) TodoByID(w http.ResponseWriter, r *http.Request) {
	// Simple path parsing /todos/{id}
	// r.URL.Path mapping expected:
	// /todos/ -> List (handled by router dispatch ideally, but regex/custom logic here if using ServeMux)
	// We will rely on ServeMux stripping but let's parse ID carefully.

	// Assuming Router passes /todos/{id} requests here directly or via wrapper
	// Common pattern with standard lib ServeMux in Go 1.22 is matching /todos/{id}
	// For older Go or simple strip:
	id := strings.TrimPrefix(r.URL.Path, "/todos/")

	switch r.Method {
	case http.MethodGet:
		h.getTodo(w, r, id)
	case http.MethodPut:
		h.updateTodo(w, r, id)
	case http.MethodDelete:
		h.deleteTodo(w, r, id)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) getTodo(w http.ResponseWriter, r *http.Request, id string) {
	t, err := h.Get.Execute(r.Context(), id)
	if err != nil {
		writeError(r.Context(), w, err, h.Logger)
		return
	}
	json.NewEncoder(w).Encode(toResponse(t))
}

func (h *Handler) updateTodo(w http.ResponseWriter, r *http.Request, id string) {
	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	t, err := h.Update.Execute(r.Context(), id, req.Title, req.MarkDone)
	if err != nil {
		writeError(r.Context(), w, err, h.Logger)
		return
	}
	json.NewEncoder(w).Encode(toResponse(t))
}

func (h *Handler) deleteTodo(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.Delete.Execute(r.Context(), id); err != nil {
		writeError(r.Context(), w, err, h.Logger)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toResponse(t *todo.Todo) TodoResponse {
	return TodoResponse{
		ID:        t.ID,
		Title:     t.Title,
		Done:      t.Done,
		CreatedAt: t.CreatedAt,
	}
}
