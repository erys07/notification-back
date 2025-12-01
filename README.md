# Backend - Sistema de Notificações

Backend em Go que recebe notificações e processa de forma assíncrona usando RabbitMQ.

## O que faz

- Recebe notificações via HTTP
- Envia para o RabbitMQ para processamento assíncrono
- Processa as mensagens e atualiza o status
- Permite consultar o status de cada notificação

## Como rodar

### Opção 1: Docker

```bash
docker-compose up -d
```

### Opção 2: Local

1. Instala as dependências:
```bash
go mod download
```

2. Roda o servidor:
```bash
go run main.go
```

O servidor vai iniciar na porta 8080. A URL do RabbitMQ já está configurada por padrão.

## Endpoints

- `POST /api/notificar` - Envia uma notificação
- `GET /api/notificacao/status/{mensagemId}` - Consulta o status
- `GET /health` - Verifica se está funcionando

## Estrutura

```
config/      - Configurações
handlers/    - Endpoints HTTP
models/      - Modelos de dados
rabbitmq/    - Cliente RabbitMQ
storage/     - Cache em memória dos status
```

## Docker

Para rodar com Docker usando o RabbitMQ local:

```bash
docker-compose -f docker-compose.local.yml up
```

Isso vai subir o RabbitMQ e o backend. Interface do RabbitMQ: http://localhost:15672 (admin/admin)

## Testes

```bash
go test ./...
```
# notification-back
