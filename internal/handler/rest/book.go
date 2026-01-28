package rest

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/ilhamrobyana/yventures-test/internal/usecase/book"
)

type BookHandler struct {
	usecase *book.BookUsecase
}

func NewBookHandler(uc *book.BookUsecase) *BookHandler {
	return &BookHandler{usecase: uc}
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *BookHandler) ParseBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.respondError(w, http.StatusMethodNotAllowed, "Method not allowed. Use POST.")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Failed to read file from request: "+err.Error())
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Failed to read file content: "+err.Error())
		return
	}

	books, err := h.usecase.ParseBook(data)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Failed to parse ONIX XML: "+err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, books)
}

func (h *BookHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *BookHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, ErrorResponse{Error: message})
}
