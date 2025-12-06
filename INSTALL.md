# Guia de Instalação Completo

## Status Atual

✅ **Node.js e npm**: Instalados
⚠️ **Go**: Precisa ser instalado
✅ **Dependências npm**: Instaladas (client/node_modules)
⏳ **Dependências Go**: Aguardando instalação do Go

## Passo 1: Instalar Go

Escolha uma das opções abaixo:

### Opção A: Via Snap (Recomendado - Mais Fácil)

```bash
sudo snap install go --classic
```

Após a instalação, verifique:
```bash
go version
# Deve mostrar: go version go1.21.x linux/amd64
```

### Opção B: Download Manual

```bash
# 1. Baixar Go 1.21
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz

# 2. Remover instalação antiga (se existir)
sudo rm -rf /usr/local/go

# 3. Extrair para /usr/local
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz

# 4. Adicionar ao PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 5. Verificar instalação
go version
```

### Opção C: Via apt (Ubuntu 22.04+)

```bash
sudo apt update
sudo apt install golang-go -y
go version
```

## Passo 2: Instalar Dependências Go

Depois que o Go estiver instalado, execute:

```bash
cd /home/breno-werlang/Documentos/01\ -\ repositorios/teste/sonata/server
go mod download
```

Isso irá baixar:
- github.com/google/uuid
- github.com/gorilla/mux
- github.com/gorilla/websocket

## Passo 3: Verificar Instalações

```bash
# Verificar Go
go version

# Verificar Node.js
node --version

# Verificar npm
npm --version

# Verificar dependências npm
cd /home/breno-werlang/Documentos/01\ -\ repositorios/teste/sonata/client
ls node_modules | wc -l
# Deve mostrar 38 ou mais

# Verificar dependências Go (após instalar Go)
cd /home/breno-werlang/Documentos/01\ -\ repositorios/teste/sonata/server
go list -m all
```

## Passo 4: Executar Aplicação

### Desenvolvimento

**Terminal 1 - Backend:**
```bash
cd /home/breno-werlang/Documentos/01\ -\ repositorios/teste/sonata/server
go run main.go
```

**Terminal 2 - Frontend:**
```bash
cd /home/breno-werlang/Documentos/01\ -\ repositorios/teste/sonata/client
npm run dev
```

Acesse: http://localhost:5173

### Produção

```bash
# Build
cd /home/breno-werlang/Documentos/01\ -\ repositorios/teste/sonata
./build.sh

# Executar
cd server
./wordcloud
```

Acesse: http://localhost:8080

## Problemas Comuns

### "go: command not found"
- Go não está instalado ou não está no PATH
- Solução: Siga o Passo 1

### "sudo: a terminal is required"
- Você precisa executar comandos sudo manualmente no terminal
- Solução: Abra um terminal e execute os comandos com sudo

### Vulnerabilidades npm
- As vulnerabilidades são no ambiente de desenvolvimento (esbuild/vite)
- Não afetam o código em produção
- São conhecidas e não representam risco para desenvolvimento local

### "permission denied"
- Arquivos scripts não são executáveis
- Solução:
```bash
chmod +x start-dev.sh build.sh
```

## Resumo dos Comandos

```bash
# 1. Instalar Go (escolha uma opção)
sudo snap install go --classic

# 2. Instalar dependências Go
cd server
go mod download

# 3. Dependências npm (já instaladas)
cd ../client
npm install  # Já executado

# 4. Executar
cd ..
./start-dev.sh
```

## Próximos Passos

Após instalar o Go e as dependências, siga o [QUICKSTART.md](QUICKSTART.md) para começar a usar a aplicação.
