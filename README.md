# sistema de Chat TCP

Um sistema de chat simples implementado em Go usando TCP, sem necessidade de WebSockets

## Funcionalidades

- Chat em tempo real usando TCP
- Suporte a múltiplos usuários simultâneos
- Comandos especiais para gerenciar o chat
- Nicknames personalizáveis
- Lista de usuários online

## Estrutura do Projeto

```
go-chat/
├── go.mod
├── server/
│   └── main.go
├── client/
│   └── main.go
└── README.md
```

## Como Usar

### 1. Compilar

```bash
./build.sh
```

### 3. Executar o Servidor

```bash
./servidor
```

O servidor será iniciado na porta 8080 e aguardará conexões de clientes

### 4. Executar Clientes

Em terminais separados, execute:

```bash
./cliente
```

Você pode executar múltiplos clientes simultaneamente para simular um chat com vários usuários.

## Comandos Disponíveis

- `/nick <nome>` - Alterar seu nickname
- `/list` - Listar todos os usuários online
- `/quit` - Sair do chat

## Exemplo de Uso

1. **Terminal 1 (Servidor):**
   ```bash
   cd server
   go run main.go
   ```

2. **Terminal 2 (Cliente 1):**
   ```bash
   cd client
   go run main.go
   ```

3. **Terminal 3 (Cliente 2):**
   ```bash
   cd client
   go run main.go
   ```

Agora você pode conversar entre os clientes através do servidor

## Características Técnicas

- **Protocolo:** TCP
- **Porta padrão:** 8080
- **Concorrência:** Goroutines para gerenciar múltiplas conexões
- **Sincronização:** Mutex para acesso seguro aos dados compartilhados
- **Interface:** Linha de comando simples

## Personalização

Para alterar a porta do servidor, modifique a variável `porta` no arquivo `server/main.go`:

```go
porta := ":8080" // Altere para a porta desejada
```

Para conectar a um servidor remoto, modifique a variável `servidor` no arquivo `client/main.go`:

```go
servidor := "localhost:8080" // Altere para o endereço do servidor
``` # go-chat
