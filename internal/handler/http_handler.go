package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"zhang2110/payment-system/internal/service"
	"zhang2110/payment-system/internal/store"
)

type Handler struct {
	svc *service.PaymentService
}

func NewHandler(svc *service.PaymentService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/payments", h.handlePayments)
	mux.HandleFunc("/payments/", h.handlePaymentByID)
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handlePayments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var in service.CreatePaymentInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		tx, err := h.svc.CreatePayment(in)
		if err != nil {
			if errors.Is(err, service.ErrInvalidInput) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusCreated, tx)
	case http.MethodGet:
		items, err := h.svc.List()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, items)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handlePaymentByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/payments/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	id := parts[0]

	if len(parts) == 1 && r.Method == http.MethodGet {
		tx, err := h.svc.Get(id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, tx)
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		var (
			tx  interface{}
			err error
		)
		switch parts[1] {
		case "capture":
			tx, err = h.svc.MarkSucceeded(id)
		case "refund":
			tx, err = h.svc.Refund(id)
		default:
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		if err != nil {
			switch {
			case errors.Is(err, service.ErrInvalidStatus):
				writeError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, store.ErrNotFound):
				writeError(w, http.StatusNotFound, err.Error())
			default:
				writeError(w, http.StatusInternalServerError, "internal error")
			}
			return
		}
		writeJSON(w, http.StatusOK, tx)
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func writeJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}
