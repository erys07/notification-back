package rabbitmq

import (
	"notification-back/models"
	"time"
)

func processarNotificacao(notificacao models.NotificacaoRequest) {
	time.Sleep(1500 * time.Millisecond)
}
