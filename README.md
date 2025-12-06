# Nuvem de Palavras - Word Cloud

Aplicação interativa de nuvem de palavras em tempo real, similar ao Kahoot. Permite criar salas onde múltiplos participantes podem enviar palavras que são exibidas em uma nuvem dinâmica, com tamanho proporcional à frequência.

## Tecnologias

- **Backend**: Go com WebSockets (Gorilla WebSocket e Mux)
- **Frontend**: Svelte com Vite
- **Comunicação**: WebSockets para tempo real

## Funcionalidades

- ✅ Criar sala com múltiplos temas/slides
- ✅ Sistema de aprovação de participantes
- ✅ Nuvem de palavras dinâmica e responsiva
- ✅ Palavras aumentam de tamanho conforme repetição
- ✅ Navegação entre slides (anterior/próximo)
- ✅ Relatório completo no final da sessão
- ✅ Download de relatório em texto

## Estrutura do Projeto

```
sonata/
├── server/          # Backend em Go
│   ├── main.go
│   ├── go.mod
│   └── go.sum
├── client/          # Frontend em Svelte
│   ├── src/
│   │   ├── routes/
│   │   ├── lib/
│   │   ├── App.svelte
│   │   └── main.js
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
└── README.md
```

## Como Executar

### Pré-requisitos

- Go 1.21 ou superior
- Node.js 18 ou superior
- npm ou yarn

### 1. Instalar Dependências

#### Backend (Go)
```bash
cd server
go mod download
```

#### Frontend (Svelte)
```bash
cd client
npm install
```

### 2. Executar em Desenvolvimento

#### Terminal 1 - Backend
```bash
cd server
go run main.go
```

O servidor iniciará na porta 8080.

#### Terminal 2 - Frontend
```bash
cd client
npm run dev
```

O Vite iniciará o servidor de desenvolvimento (geralmente na porta 5173).

Acesse: http://localhost:5173

### 3. Build para Produção

#### Build do Frontend
```bash
cd client
npm run build
```

Isso criará os arquivos compilados em `client/public/`.

#### Executar Backend em Produção
```bash
cd server
go build -o wordcloud
./wordcloud
```

Acesse: http://localhost:8080

## Como Usar

### Para o Organizador (Dono da Sala)

1. Clique em "Criar Sala"
2. Defina um nome para a sessão
3. Adicione os temas (cada tema será um slide)
4. Clique em "Criar Sala"
5. Compartilhe o código da sala com os participantes
6. Aprove ou rejeite participantes que solicitarem entrada
7. Use os botões "Anterior" e "Próximo" para navegar entre slides
8. Clique em "Encerrar Sessão" para finalizar e ver o relatório

### Para Participantes

1. Clique em "Entrar em uma Sala"
2. Digite o código da sala fornecido pelo organizador
3. Digite seu nome
4. Aguarde a aprovação do organizador
5. Digite palavras relacionadas ao tema atual
6. As palavras aparecerão na nuvem e aumentarão de tamanho quando repetidas

## Fluxo de Dados (WebSocket)

### Mensagens do Cliente para o Servidor

- `join_as_owner`: Dono entra na sala
- `request_join`: Participante solicita entrada
- `submit_word`: Participante envia uma palavra
- `approve_user`: Dono aprova participante
- `reject_user`: Dono rejeita participante
- `next_slide`: Dono avança para próximo slide
- `prev_slide`: Dono volta para slide anterior
- `end_session`: Dono encerra a sessão

### Mensagens do Servidor para o Cliente

- `joined`: Confirmação de entrada
- `approved`: Participante foi aprovado
- `rejected`: Participante foi rejeitado
- `pending_user`: Nova solicitação de entrada
- `user_joined`: Notificação de novo participante
- `word_update`: Atualização da nuvem de palavras
- `slide_changed`: Mudança de slide
- `session_ended`: Sessão foi encerrada
- `error`: Erro genérico

## Arquitetura

### Backend (Go)

- **Hub**: Gerencia todas as salas e conexões WebSocket
- **Room**: Representa uma sala com seus slides e participantes
- **Client**: Representa uma conexão WebSocket (dono ou participante)
- **Slide**: Representa um tema com suas palavras

### Frontend (Svelte)

- **Home**: Página inicial
- **CreateRoom**: Formulário para criar sala
- **JoinRoom**: Formulário para entrar em sala
- **OwnerRoom**: Interface do organizador
- **ParticipantRoom**: Interface do participante
- **Report**: Relatório final
- **WordCloud**: Componente da nuvem de palavras

## Possíveis Melhorias Futuras

- [ ] Sistema de autenticação
- [ ] Persistência de dados em banco de dados
- [ ] Exportar relatório em PDF
- [ ] Gráficos e visualizações no relatório
- [ ] Chat entre participantes
- [ ] Temas personalizados (cores, fontes)
- [ ] Limite de tempo por slide
- [ ] Modo de votação nas palavras
- [ ] Histórico de sessões

## Licença

MIT
