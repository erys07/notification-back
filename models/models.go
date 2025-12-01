package models

type NotificacaoRequest struct {
	MensagemID       string `json:"mensagemId"`
	ConteudoMensagem string `json:"conteudoMensagem"`
}

type NotificacaoResponse struct {
	MensagemID string `json:"mensagemId"`
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
}

type StatusResponse struct {
	MensagemID string `json:"mensagemId"`
	Status     string `json:"status"`
}

type Status struct {
	MensagemID string
	Status     string
}

const (
	StatusAguardando = "AGUARDANDO_PROCESSAMENTO"
	StatusProcessado = "PROCESSADO_SUCESSO"
	StatusFalha      = "FALHA_PROCESSAMENTO"
)
