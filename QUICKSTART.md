# Guia Rápido - Nuvem de Palavras

## Início Rápido em 3 Passos

### 1. Instalar Dependências

```bash
# Backend (Go)
cd server
go mod download
cd ..

# Frontend (Svelte)
cd client
npm install
cd ..
```

### 2. Executar em Modo Desenvolvimento

**Opção A: Script Automático (Linux/Mac)**
```bash
./start-dev.sh
```

**Opção B: Manual (2 terminais)**

Terminal 1 - Backend:
```bash
cd server
go run main.go
```

Terminal 2 - Frontend:
```bash
cd client
npm run dev
```

### 3. Acessar

Abra o navegador em: **http://localhost:5173**

---

## Build para Produção

```bash
# Opção A: Script automático
./build.sh

# Opção B: Manual
cd client
npm run build
cd ../server
go build -o wordcloud main.go
```

Depois execute:
```bash
cd server
./wordcloud
```

Acesse: **http://localhost:8080**

---

## Estrutura de Arquivos Importantes

```
sonata/
├── server/
│   ├── main.go           # Servidor Go com WebSockets
│   └── go.mod            # Dependências Go
├── client/
│   ├── src/
│   │   ├── routes/       # Páginas Svelte
│   │   ├── lib/          # Componentes reutilizáveis
│   │   ├── App.svelte    # App principal
│   │   └── main.js       # Entry point
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
├── start-dev.sh          # Script de desenvolvimento
├── build.sh              # Script de build
└── README.md             # Documentação completa
```

---

## Fluxo de Uso Básico

### Para Organizador:
1. Criar Sala → Definir temas → Compartilhar código
2. Aprovar participantes
3. Navegar entre slides
4. Encerrar e ver relatório

### Para Participante:
1. Entrar com código → Aguardar aprovação
2. Digitar palavras relacionadas ao tema
3. Ver nuvem de palavras crescer

---

## Tecnologias

- **Backend**: Go 1.21+ com Gorilla WebSocket
- **Frontend**: Svelte 4 + Vite 5
- **Comunicação**: WebSocket em tempo real

---

## Problemas Comuns

**Erro: "go: command not found"**
→ Instale Go: https://go.dev/dl/

**Erro: "npm: command not found"**
→ Instale Node.js: https://nodejs.org/

**Porta 8080 em uso**
→ Mude a porta em `server/main.go` (linha final)

**Build falha**
→ Verifique se todas as dependências foram instaladas

---

## Links Úteis

- [Documentação Completa](README.md)
- [Go](https://go.dev)
- [Svelte](https://svelte.dev)
- [Gorilla WebSocket](https://github.com/gorilla/websocket)
