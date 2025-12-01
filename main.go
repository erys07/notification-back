package main

import (
	"log"
	"net/http"
	"notification-back/config"
	"notification-back/handlers"
	"notification-back/models"
	"notification-back/rabbitmq"
	"notification-back/storage"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.LoadConfig()

	log.Printf("Conectando ao RabbitMQ: %s", cfg.RabbitMQURL)
	log.Printf("Fila de Entrada: %s", cfg.FilaEntrada)
	log.Printf("Fila de Status: %s", cfg.FilaStatus)

	storage := storage.NewStorage()

	statusChannel := make(chan models.Status, 100)

	rabbitClient, err := rabbitmq.NewClient(cfg, statusChannel)
	if err != nil {
		log.Fatalf("Erro ao conectar ao RabbitMQ: %v", err)
	}
	defer rabbitClient.Close()

	log.Println("Conectado ao RabbitMQ com sucesso!")

	if err := rabbitClient.IniciarConsumidor(); err != nil {
		log.Fatalf("Erro ao iniciar consumidor: %v", err)
	}

	if err := rabbitClient.IniciarConsumidorStatus(); err != nil {
		log.Printf("Aviso: Erro ao iniciar consumidor de status: %v", err)
	}

	go func() {
		for status := range statusChannel {
			storage.SetStatus(status.MensagemID, status.Status)
			log.Printf("Status atualizado: mensagemId=%s, status=%s", status.MensagemID, status.Status)
		}
	}()

	handler := handlers.NewHandler(rabbitClient, storage)

	router := mux.NewRouter()

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/notificar", handler.NotificarHandler).Methods("POST")
	api.HandleFunc("/notificacao/status/{mensagemId}", handler.StatusHandler).Methods("GET")

	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	serverAddr := ":" + cfg.ServerPort
	log.Printf("Servidor iniciando na porta %s", cfg.ServerPort)
	log.Printf("Endpoint disponível: POST http://localhost:%s/api/notificar", cfg.ServerPort)
	log.Printf("Endpoint de status: GET http://localhost:%s/api/notificacao/status/{mensagemId}", cfg.ServerPort)

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Encerrando servidor...")
		if err := rabbitClient.Close(); err != nil {
			log.Printf("Erro ao fechar conexão RabbitMQ: %v", err)
		}
		os.Exit(0)
	}()

	if err := http.ListenAndServe(serverAddr, router); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
