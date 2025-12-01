package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"notification-back/models"
	"notification-back/rabbitmq"
	"notification-back/storage"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Handler struct {
	rabbitClient *rabbitmq.Client
	storage      *storage.Storage
}

func NewHandler(rabbitClient *rabbitmq.Client, storage *storage.Storage) *Handler {
	return &Handler{
		rabbitClient: rabbitClient,
		storage:      storage,
	}
}

func (h *Handler) NotificarHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req models.NotificacaoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Erro ao decodificar requisição: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.MensagemID == "" {
		http.Error(w, "mensagemId é obrigatório", http.StatusBadRequest)
		return
	}
	if req.ConteudoMensagem == "" {
		http.Error(w, "conteudoMensagem é obrigatório", http.StatusBadRequest)
		return
	}

	h.storage.SetInitialStatus(req.MensagemID)

	if err := h.rabbitClient.PublicarNotificacao(req); err != nil {
		log.Printf("Erro ao publicar notificação: %v", err)
		http.Error(w, "Erro ao processar notificação: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	response := models.NotificacaoResponse{
		MensagemID: req.MensagemID,
		Status:     models.StatusAguardando,
		Message:    "Notificação recebida e será processada assincronamente",
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) NotificarComIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ConteudoMensagem string `json:"conteudoMensagem"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Erro ao decodificar requisição: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.ConteudoMensagem == "" {
		http.Error(w, "conteudoMensagem é obrigatório", http.StatusBadRequest)
		return
	}

	mensagemID := uuid.New().String()

	notificacao := models.NotificacaoRequest{
		MensagemID:       mensagemID,
		ConteudoMensagem: req.ConteudoMensagem,
	}

	h.storage.SetInitialStatus(mensagemID)

	if err := h.rabbitClient.PublicarNotificacao(notificacao); err != nil {
		log.Printf("Erro ao publicar notificação: %v", err)
		http.Error(w, "Erro ao processar notificação: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	response := models.NotificacaoResponse{
		MensagemID: mensagemID,
		Status:     models.StatusAguardando,
		Message:    "Notificação recebida e será processada assincronamente",
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) StatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	mensagemID := vars["mensagemId"]

	if mensagemID == "" {
		http.Error(w, "mensagemId é obrigatório", http.StatusBadRequest)
		return
	}

	status, exists := h.storage.GetStatus(mensagemID)
	if !exists {
		http.Error(w, "Notificação não encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := models.StatusResponse{
		MensagemID: mensagemID,
		Status:     status,
	}

	json.NewEncoder(w).Encode(response)
}
