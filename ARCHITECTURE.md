# Arquitetura do Sistema

## Visão Geral

O sistema é uma aplicação web full-stack com comunicação em tempo real usando WebSockets.

```
┌─────────────┐         WebSocket          ┌─────────────┐
│   Cliente   │ ◄─────────────────────────► │   Servidor  │
│  (Svelte)   │         HTTP/REST           │    (Go)     │
└─────────────┘ ◄─────────────────────────► └─────────────┘
```

## Backend (Go)

### Estruturas de Dados

#### Hub
```go
type Hub struct {
    rooms      map[string]*Room
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}
```
- Gerencia todas as salas ativas
- Usa channels para registro/desregistro de clientes
- Thread-safe com RWMutex

#### Room
```go
type Room struct {
    ID            string
    OwnerID       string
    Name          string
    Clients       map[*Client]bool
    PendingUsers  map[string]*PendingUser
    CurrentSlide  int
    Slides        []Slide
    IsActive      bool
    CreatedAt     time.Time
    mu            sync.RWMutex
}
```
- Representa uma sala de nuvem de palavras
- Mantém lista de clientes aprovados e pendentes
- Thread-safe com mutex próprio

#### Client
```go
type Client struct {
    ID       string
    Username string
    Conn     *websocket.Conn
    Room     *Room
    IsOwner  bool
}
```
- Representa uma conexão WebSocket
- Diferencia dono da sala de participantes

#### Slide
```go
type Slide struct {
    ID          string
    Theme       string
    Words       map[string]int
    IsFinished  bool
}
```
- Cada tema/slide mantém suas próprias palavras
- Mapa word→count para tracking de frequência

### Fluxo de Mensagens WebSocket

#### Ciclo de Vida da Conexão

```
Cliente                    Servidor
  │                           │
  ├─────── connect ──────────►│
  │                           │
  ├───── join_as_owner ──────►│
  │    ou request_join        │
  │                           │
  │◄────── joined/approved ───┤
  │                           │
  │◄────── word_update ───────┤ (broadcast)
  │                           │
  │──── submit_word ──────────►│
  │                           │
  │                          ...
  │                           │
  │◄──── session_ended ───────┤
  │                           │
  └─────── disconnect ────────┘
```

#### Tipos de Mensagens

**Cliente → Servidor**:
- `join_as_owner`: Dono entra com roomId + ownerId
- `request_join`: Participante solicita entrada com roomId + username
- `approve_user`: Dono aprova userId específico
- `reject_user`: Dono rejeita userId específico
- `submit_word`: Participante envia palavra
- `next_slide`: Dono avança slide
- `prev_slide`: Dono volta slide
- `end_session`: Dono encerra sessão

**Servidor → Cliente(s)**:
- `joined`: Confirmação de entrada (unicast)
- `approved`: Participante aprovado (unicast)
- `rejected`: Participante rejeitado (unicast)
- `pending_user`: Novo usuário aguardando (broadcast para donos)
- `user_joined`: Usuário entrou na sala (broadcast)
- `word_update`: Atualização da nuvem (broadcast)
- `slide_changed`: Mudança de slide (broadcast)
- `session_ended`: Sessão encerrada (broadcast)
- `error`: Mensagem de erro (unicast)

### Endpoints HTTP/REST

```
POST /api/rooms
  Body: { name, themes[] }
  Response: { roomId, ownerId, room }

GET /api/rooms/:id
  Response: { room }

GET /ws
  Upgrade: websocket
```

### Concorrência e Thread Safety

1. **Hub Level**: RWMutex protege o mapa de rooms
2. **Room Level**: Cada room tem seu próprio RWMutex
3. **Broadcast**: Usa RLock para leitura durante broadcast
4. **Channels**: register/unregister usam channels para sincronização

```go
// Exemplo de broadcast thread-safe
func (r *Room) broadcast(message Message) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    data, _ := json.Marshal(message)
    for client := range r.Clients {
        client.Conn.WriteMessage(websocket.TextMessage, data)
    }
}
```

## Frontend (Svelte)

### Estrutura de Componentes

```
App.svelte (Router)
│
├── Home.svelte
│
├── CreateRoom.svelte
│   └── [POST /api/rooms]
│
├── JoinRoom.svelte
│   └── → ParticipantRoom
│
├── OwnerRoom.svelte
│   ├── WebSocket connection
│   ├── Pending users approval
│   ├── Slide navigation
│   └── WordCloud.svelte
│
├── ParticipantRoom.svelte
│   ├── WebSocket connection
│   ├── Word submission
│   └── WordCloud.svelte
│
└── Report.svelte
    └── [GET /api/rooms/:id]
```

### Gerenciamento de Estado WebSocket

Cada componente que usa WebSocket gerencia sua própria conexão:

```javascript
let ws = null

onMount(() => {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  ws = new WebSocket(`${protocol}//${window.location.host}/ws`)

  ws.onopen = () => { /* connect */ }
  ws.onmessage = (event) => { handleMessage(JSON.parse(event.data)) }
  ws.onerror = (error) => { /* error handling */ }
  ws.onclose = () => { /* cleanup */ }
})

onDestroy(() => {
  if (ws) ws.close()
})
```

### Reatividade Svelte

Usa declarações reativas `$:` para atualizar a UI:

```javascript
let room = null

$: currentSlide = room?.slides[room.currentSlide]
$: slideWords = currentSlide?.words || {}
```

### Componente WordCloud

Algoritmo de posicionamento e dimensionamento:

```javascript
function calculateSize(count, allWords) {
  const maxCount = Math.max(...Object.values(allWords))
  const minCount = Math.min(...Object.values(allWords))
  const minSize = 16
  const maxSize = 80

  const normalized = (count - minCount) / (maxCount - minCount)
  return minSize + (normalized * (maxSize - minSize))
}

function getRandomPosition() {
  return {
    x: Math.random() * 80 + 10,  // 10-90%
    y: Math.random() * 80 + 10   // 10-90%
  }
}
```

## Fluxo de Dados Completo

### Caso: Participante Envia Palavra

```
1. Participante digita "inovação" e pressiona Enter
   │
   ├─► ParticipantRoom.svelte: submitWord()
   │
   ├─► WebSocket.send({ type: "submit_word", payload: { word: "inovação" }})
   │
   └─► Servidor Go recebe mensagem
       │
       ├─► Identifica client.Room
       │
       ├─► room.Slides[currentSlide].Words["inovação"]++
       │
       └─► room.broadcast({ type: "word_update", payload: { words: {...} }})
           │
           └─► Todos os clientes recebem
               │
               ├─► OwnerRoom.svelte atualiza room.slides[currentSlide].words
               │   └─► WordCloud.svelte re-renderiza com novo tamanho
               │
               └─► ParticipantRoom.svelte atualiza room.slides[currentSlide].words
                   └─► WordCloud.svelte re-renderiza com novo tamanho
```

## Segurança

### Validações Implementadas

1. **Autenticação de Dono**:
   - roomId + ownerId devem corresponder
   - Apenas dono pode aprovar/rejeitar/navegar

2. **Permissões**:
   - Apenas participantes (não donos) podem enviar palavras
   - Apenas donos podem controlar slides

3. **CORS**:
   - CheckOrigin: true (permite qualquer origem em dev)
   - Produção deve configurar origins específicas

### Melhorias de Segurança Sugeridas

- [ ] Rate limiting por IP
- [ ] Token JWT para autenticação
- [ ] Validação de input (XSS, injection)
- [ ] Limite de tamanho de palavra
- [ ] Timeout de sessões inativas
- [ ] Lista de palavras proibidas
- [ ] CORS restrito em produção

## Escalabilidade

### Limitações Atuais

- Armazenamento em memória (rooms são perdidas ao reiniciar)
- Sem persistência de dados
- Limitado a um único servidor (sem load balancing)

### Melhorias para Escala

1. **Persistência**:
   - Redis para rooms ativas
   - PostgreSQL para histórico

2. **Mensageria**:
   - Redis Pub/Sub para broadcast entre instâncias
   - Permitiria múltiplos servidores

3. **Load Balancing**:
   - Nginx com sticky sessions
   - Ou Redis como session store

4. **Otimizações**:
   - Connection pooling
   - Message batching
   - Compressão WebSocket

## Monitoramento

### Métricas Importantes

- Número de rooms ativas
- Número de conexões WebSocket
- Mensagens por segundo
- Tempo de resposta
- Erros de conexão

### Logging Atual

```go
log.Printf("Error reading message: %v", err)
log.Printf("Error broadcasting to client: %v", err)
```

### Melhorias Sugeridas

- Structured logging (logrus, zap)
- Níveis de log (DEBUG, INFO, WARN, ERROR)
- Metrics com Prometheus
- Tracing com OpenTelemetry

## Build e Deploy

### Desenvolvimento

```bash
# Backend
cd server && go run main.go

# Frontend
cd client && npm run dev
```

### Produção

```bash
# Build frontend
cd client && npm run build

# Build backend
cd server && go build -o wordcloud

# Deploy
./wordcloud  # Serve frontend em /
```

### Docker (Sugestão)

```dockerfile
# Multi-stage build
FROM node:18 AS frontend
WORKDIR /app/client
COPY client/package*.json ./
RUN npm install
COPY client/ ./
RUN npm run build

FROM golang:1.21 AS backend
WORKDIR /app/server
COPY server/go.* ./
RUN go mod download
COPY server/*.go ./
RUN CGO_ENABLED=0 go build -o wordcloud

FROM alpine:latest
WORKDIR /app
COPY --from=backend /app/server/wordcloud .
COPY --from=frontend /app/client/public ./client/public
EXPOSE 8080
CMD ["./wordcloud"]
```

## Testes

### Testes Sugeridos

**Backend**:
- Unit tests para Room.broadcast()
- Unit tests para Hub.run()
- Integration tests para WebSocket handlers
- Load tests para concorrência

**Frontend**:
- Component tests (Svelte Testing Library)
- E2E tests (Playwright)
- Visual regression tests

**Sistema**:
- Teste de múltiplos participantes simultâneos
- Teste de reconexão
- Teste de perda de pacotes
