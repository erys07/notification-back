package rabbitmq

import (
	"encoding/json"
	"notification-back/models"
	"strings"
	"testing"
)

func TestPublicarNotificacao(t *testing.T) {
	tests := []struct {
		name        string
		notificacao models.NotificacaoRequest
		expectError bool
	}{
		{
			name: "Publicação bem-sucedida",
			notificacao: models.NotificacaoRequest{
				MensagemID:       "123e4567-e89b-12d3-a456-426614174000",
				ConteudoMensagem: "Mensagem de teste",
			},
			expectError: false,
		},
		{
			name: "Publicação com mensagem vazia",
			notificacao: models.NotificacaoRequest{
				MensagemID:       "123e4567-e89b-12d3-a456-426614174001",
				ConteudoMensagem: "",
			},
			expectError: false,
		},
		{
			name: "Publicação com ID vazio",
			notificacao: models.NotificacaoRequest{
				MensagemID:       "",
				ConteudoMensagem: "Mensagem válida",
			},
			expectError: false,
		},
		{
			name: "Publicação com mensagem longa",
			notificacao: models.NotificacaoRequest{
				MensagemID:       "123e4567-e89b-12d3-a456-426614174002",
				ConteudoMensagem: "Esta é uma mensagem muito longa " + strings.Repeat("a", 1000),
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(tt.notificacao)
			if err != nil {
				if !tt.expectError {
					t.Errorf("Erro inesperado ao serializar: %v", err)
				}
				return
			}

			if len(body) == 0 {
				t.Error("O corpo da mensagem não deve estar vazio")
			}

			var notificacaoDecodificada models.NotificacaoRequest
			err = json.Unmarshal(body, &notificacaoDecodificada)
			if err != nil {
				t.Errorf("Erro ao deserializar: %v", err)
				return
			}

			if notificacaoDecodificada.MensagemID != tt.notificacao.MensagemID {
				t.Errorf("MensagemID esperado: %s, obtido: %s", tt.notificacao.MensagemID, notificacaoDecodificada.MensagemID)
			}

			if notificacaoDecodificada.ConteudoMensagem != tt.notificacao.ConteudoMensagem {
				t.Errorf("ConteudoMensagem esperado: %s, obtido: %s", tt.notificacao.ConteudoMensagem, notificacaoDecodificada.ConteudoMensagem)
			}
		})
	}
}

func TestSerializarNotificacao(t *testing.T) {
	notificacao := models.NotificacaoRequest{
		MensagemID:       "test-id-123",
		ConteudoMensagem: "Teste de mensagem",
	}

	body, err := json.Marshal(notificacao)
	if err != nil {
		t.Fatalf("Erro inesperado na serialização: %v", err)
	}

	if len(body) == 0 {
		t.Error("O corpo da mensagem não deve estar vazio")
	}

	bodyStr := string(body)
	if !strings.Contains(bodyStr, "test-id-123") {
		t.Error("Deve conter o mensagemId")
	}
	if !strings.Contains(bodyStr, "Teste de mensagem") {
		t.Error("Deve conter o conteudoMensagem")
	}
}

func TestDeserializarNotificacao(t *testing.T) {
	jsonStr := `{"mensagemId":"123","conteudoMensagem":"Teste"}`
	var notificacao models.NotificacaoRequest

	err := json.Unmarshal([]byte(jsonStr), &notificacao)
	if err != nil {
		t.Fatalf("Erro inesperado na deserialização: %v", err)
	}

	if notificacao.MensagemID != "123" {
		t.Errorf("MensagemID esperado: '123', obtido: '%s'", notificacao.MensagemID)
	}

	if notificacao.ConteudoMensagem != "Teste" {
		t.Errorf("ConteudoMensagem esperado: 'Teste', obtido: '%s'", notificacao.ConteudoMensagem)
	}
}
