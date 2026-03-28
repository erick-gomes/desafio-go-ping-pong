# Desafio Go Ping Pong

Projeto simples em Go para praticar concorrência com goroutines e canais.

## Objetivo

Simular uma troca de mensagens "ping" e "pong" entre duas goroutines, coordenadas por um canal.

## Requisitos

- Go 1.20+ (ou versão compatível)

## Como executar

No diretório do projeto, execute:

```bash
go run main.go
```

## O que esperar

- O programa alterna mensagens entre `ping` e `pong`.
- A sincronização é feita por um canal sem buffer.
- O programa permanece em execução aguardando entrada no terminal (`fmt.Scanln()`).

## Estrutura

- `main.go`: lógica principal de concorrência e troca de mensagens.
