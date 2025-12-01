package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"notification-back/config"
	"notification-back/models"

	"github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn          *amqp091.Connection
	channel       *amqp091.Channel
	filaEntrada   string
	filaStatus    string
	statusChannel chan models.Status
}

func NewClient(cfg *config.Config, statusChannel chan models.Status) (*Client, error) {
	conn, err := amqp091.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("falha ao abrir canal: %w", err)
	}

	client := &Client{
		conn:          conn,
		channel:       channel,
		filaEntrada:   cfg.FilaEntrada,
		filaStatus:    cfg.FilaStatus,
		statusChannel: statusChannel,
	}

	if err := client.declareQueues(); err != nil {
		client.Close()
		return nil, fmt.Errorf("falha ao declarar filas: %w", err)
	}

	return client, nil
}

func (c *Client) declareQueues() error {
	_, err := c.channel.QueueDeclare(
		c.filaEntrada,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("falha ao declarar fila de entrada: %w", err)
	}

	_, err = c.channel.QueueDeclare(
		c.filaStatus,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("falha ao declarar fila de status: %w", err)
	}

	return nil
}

func (c *Client) PublicarNotificacao(notificacao models.NotificacaoRequest) error {
	body, err := json.Marshal(notificacao)
	if err != nil {
		return fmt.Errorf("falha ao serializar notificação: %w", err)
	}

	err = c.channel.PublishWithContext(
		context.Background(),
		"",
		c.filaEntrada,
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("falha ao publicar mensagem: %w", err)
	}

	log.Printf("Notificação publicada na fila: mensagemId=%s", notificacao.MensagemID)
	return nil
}

func (c *Client) IniciarConsumidor() error {
	msgs, err := c.channel.Consume(
		c.filaEntrada,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("falha ao registrar consumidor: %w", err)
	}

	log.Printf("Consumidor iniciado para a fila: %s", c.filaEntrada)

	go func() {
		for msg := range msgs {
			c.processarMensagem(msg)
		}
	}()

	return nil
}

func (c *Client) processarMensagem(msg amqp091.Delivery) {
	var notificacao models.NotificacaoRequest

	err := json.Unmarshal(msg.Body, &notificacao)
	if err != nil {
		log.Printf("Erro ao deserializar mensagem: %v", err)
		msg.Nack(false, false)
		return
	}

	log.Printf("Processando notificação: mensagemId=%s", notificacao.MensagemID)

	processarNotificacao(notificacao)

	status := models.StatusProcessado

	err = c.publicarStatus(notificacao.MensagemID, status)
	if err != nil {
		log.Printf("Erro ao publicar status: %v", err)
	}

	if c.statusChannel != nil {
		c.statusChannel <- models.Status{
			MensagemID: notificacao.MensagemID,
			Status:     status,
		}
	}

	msg.Ack(false)
}

func (c *Client) publicarStatus(mensagemID, status string) error {
	statusMsg := models.Status{
		MensagemID: mensagemID,
		Status:     status,
	}

	body, err := json.Marshal(statusMsg)
	if err != nil {
		return fmt.Errorf("falha ao serializar status: %w", err)
	}

	err = c.channel.PublishWithContext(
		context.Background(),
		"",
		c.filaStatus,
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("falha ao publicar status: %w", err)
	}

	log.Printf("Status publicado na fila: mensagemId=%s, status=%s", mensagemID, status)
	return nil
}

func (c *Client) IniciarConsumidorStatus() error {
	msgs, err := c.channel.Consume(
		c.filaStatus,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("falha ao registrar consumidor de status: %w", err)
	}

	log.Printf("Consumidor de status iniciado para a fila: %s", c.filaStatus)

	go func() {
		for msg := range msgs {
			var status models.Status
			if err := json.Unmarshal(msg.Body, &status); err == nil && c.statusChannel != nil {
				c.statusChannel <- status
			}
		}
	}()

	return nil
}

func (c *Client) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
