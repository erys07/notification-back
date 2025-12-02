package config

import (
	"os"
)

type Config struct {
	RabbitMQURL string
	FilaEntrada string
	FilaStatus  string
	ServerPort  string
}

func LoadConfig() *Config {
	devName := os.Getenv("DEV_NAME")
	if devName == "" {
		devName = "erivaldo"
	}

	return &Config{
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://bjnuffmq:gj-YQIiEXyfxQxjsZtiYDKeXIT8ppUq7@jaragua-01.lmq.cloudamqp.com/bjnuffmq"),
		FilaEntrada: "fila.notificacao.entrada." + devName,
		FilaStatus:  "fila.notificacao.status." + devName,
		ServerPort:  getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
