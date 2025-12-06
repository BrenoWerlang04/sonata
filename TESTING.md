# Guia de Testes

Este documento descreve como testar manualmente todas as funcionalidades do sistema.

## Pré-requisitos

Certifique-se de que a aplicação está rodando:
```bash
# Terminal 1
cd server && go run main.go

# Terminal 2
cd client && npm run dev
```

Abra pelo menos **3 janelas/abas** do navegador:
- 1 para o organizador
- 2+ para participantes

## Teste 1: Criar Sala

**Objetivo**: Verificar criação de sala com múltiplos temas

1. Na janela 1, acesse http://localhost:5173
2. Clique em "Criar Sala"
3. Preencha:
   - Nome: "Teste de Brainstorm"
   - Tema 1: "Ideias inovadoras"
   - Clique em "+ Adicionar Tema"
   - Tema 2: "Problemas atuais"
   - Tema 3: "Soluções propostas"
4. Clique em "Criar Sala"

**Resultado Esperado**:
- ✅ Sala criada com código (ex: ABC123)
- ✅ Redirecionado para página do organizador
- ✅ Modal pedindo nome do organizador
- ✅ Após inserir nome, ver interface de controle

## Teste 2: Solicitar Entrada na Sala

**Objetivo**: Verificar fluxo de solicitação de entrada

### Participante 1 (Janela 2)

1. Acesse http://localhost:5173
2. Clique em "Entrar em uma Sala"
3. Digite o código da sala criada
4. Clique em "Entrar"
5. Digite nome: "João"
6. Clique em "Solicitar Entrada"

**Resultado Esperado**:
- ✅ Tela de "Aguardando Aprovação"
- ✅ Spinner de carregamento visível

### Participante 2 (Janela 3)

1. Repita os passos acima
2. Use nome: "Maria"

**Resultado Esperado**:
- ✅ Também aparece tela de aguardando

## Teste 3: Aprovar/Rejeitar Participantes

**Objetivo**: Verificar sistema de aprovação

### Organizador (Janela 1)

1. Verifique a seção "Solicitações Pendentes"
2. Deve mostrar "João" e "Maria"
3. Clique no ✓ (aprovar) para "João"
4. Clique no ✕ (rejeitar) para "Maria"

**Resultado Esperado**:
- ✅ João: tela muda para interface de participante
- ✅ Maria: recebe mensagem de "Acesso Negado"
- ✅ Organizador: lista de pendentes fica vazia

## Teste 4: Enviar Palavras

**Objetivo**: Verificar submissão e atualização de palavras

### Participante (Janela 2 - João)

1. Verifique que está no tema "Ideias inovadoras"
2. Digite: "inteligência"
3. Pressione Enter
4. Digite: "automação"
5. Pressione Enter
6. Digite: "inteligência" (novamente)
7. Pressione Enter

**Resultado Esperado**:
- ✅ Palavras aparecem na nuvem
- ✅ "inteligência" aparece maior que "automação"
- ✅ Contador mostra (2) para "inteligência" e (1) para "automação"

### Organizador (Janela 1)

**Resultado Esperado**:
- ✅ Vê as mesmas palavras simultaneamente
- ✅ Tamanhos são atualizados em tempo real

## Teste 5: Navegação entre Slides

**Objetivo**: Verificar mudança de temas

### Organizador (Janela 1)

1. Clique no botão "Próximo →"
2. Verifique que tema mudou para "Problemas atuais"
3. Clique em "Próximo →" novamente
4. Agora deve estar em "Soluções propostas"
5. Clique em "← Anterior"
6. Deve voltar para "Problemas atuais"

**Resultado Esperado**:
- ✅ Contador de slides atualiza (1/3, 2/3, 3/3)
- ✅ Nuvem de palavras muda para o slide atual
- ✅ Tema exibido é atualizado
- ✅ Botão "← Anterior" desabilitado no primeiro slide
- ✅ Botão "Próximo →" desabilitado no último slide

### Participante (Janela 2)

**Resultado Esperado**:
- ✅ Tema muda automaticamente
- ✅ Nuvem é limpa (mostra palavras do novo slide)
- ✅ Campo de entrada é limpo
- ✅ Contador de slide sincronizado com organizador

## Teste 6: Múltiplas Palavras em Diferentes Slides

**Objetivo**: Verificar isolamento de dados por slide

1. **Slide 1** (Organizador volta para primeiro tema):
   - João envia: "inovação", "criatividade", "inovação"

2. **Slide 2** (Organizador avança):
   - João envia: "lentidão", "bugs", "lentidão", "lentidão"

3. **Slide 3** (Organizador avança):
   - João envia: "refatorar", "testes"

4. **Voltar para Slide 1**:
   - Organizador clica "← Anterior" até voltar

**Resultado Esperado**:
- ✅ Slide 1: mostra "inovação (2)", "criatividade (1)"
- ✅ Slide 2: mostra "lentidão (3)", "bugs (1)"
- ✅ Slide 3: mostra "refatorar (1)", "testes (1)"
- ✅ Ao voltar, palavras antigas permanecem
- ✅ Palavras não vazam entre slides

## Teste 7: Reconexão de Participante

**Objetivo**: Verificar entrada de novo participante após início

### Participante 3 (Nova janela)

1. Abra nova aba/janela
2. Entre com código da sala
3. Nome: "Carlos"
4. Solicite entrada

### Organizador

5. Aprove "Carlos"

### Carlos

6. Envie palavra: "teste"

**Resultado Esperado**:
- ✅ Carlos vê slide atual (não começa do primeiro)
- ✅ Carlos vê palavras já enviadas no slide atual
- ✅ Palavra de Carlos aparece para todos

## Teste 8: Encerrar Sessão e Relatório

**Objetivo**: Verificar geração de relatório

### Organizador (Janela 1)

1. Clique em "Encerrar Sessão"
2. Confirme o alerta

**Resultado Esperado**:
- ✅ Redirecionado para página de relatório
- ✅ Mostra estatísticas:
   - Total de temas (3)
   - Total de palavras únicas
   - Total de contribuições
- ✅ Cada tema mostra:
   - Nome do tema
   - Top 5 palavras
   - Lista completa de palavras
   - Contadores de frequência

### Todos os Participantes (Janelas 2, 3)

**Resultado Esperado**:
- ✅ Recebem mensagem "Sessão Encerrada"
- ✅ Não podem mais enviar palavras

## Teste 9: Download de Relatório

**Objetivo**: Verificar exportação de dados

### Organizador (Página de Relatório)

1. Clique em "Baixar Relatório"

**Resultado Esperado**:
- ✅ Arquivo .txt é baixado
- ✅ Contém:
   - Nome da sala
   - Código da sala
   - Data/hora
   - Todos os temas
   - Todas as palavras com frequências
   - Estatísticas por tema

## Teste 10: Casos Extremos

### Teste 10.1: Sala sem Participantes

1. Crie nova sala
2. Como organizador, navegue entre slides
3. Encerre sessão

**Resultado Esperado**:
- ✅ Funciona normalmente
- ✅ Relatório mostra "Nenhuma palavra"

### Teste 10.2: Palavra Muito Longa

1. Entre como participante
2. Envie palavra com 50+ caracteres

**Resultado Esperado**:
- ⚠️ Atualmente aceita (sem limite)
- 💡 Sugestão: adicionar validação

### Teste 10.3: Caracteres Especiais

1. Envie: "café", "ação", "naïve", "😀"

**Resultado Esperado**:
- ✅ Aceita acentos
- ✅ Aceita emojis
- ✅ Exibe corretamente

### Teste 10.4: Código Inválido

1. Tente entrar com código "XXXYYY"

**Resultado Esperado**:
- ✅ Mostra "Room not found"

### Teste 10.5: Múltiplas Aprovações Rápidas

1. 5 participantes solicitam entrada simultaneamente
2. Organizador aprova todos rapidamente

**Resultado Esperado**:
- ✅ Todos conectam sem erros
- ✅ Palavras de todos aparecem

## Teste 11: Desconexão

### Teste 11.1: Participante Fecha Navegador

1. Participante fecha aba
2. Organizador envia próximo slide

**Resultado Esperado**:
- ✅ Sistema não trava
- ✅ Outros participantes funcionam normalmente

### Teste 11.2: Organizador Fecha Navegador

1. Organizador fecha aba
2. Participante tenta enviar palavra

**Resultado Esperado**:
- ⚠️ Participantes ficam em limbo
- 💡 Sugestão: adicionar timeout ou heartbeat

## Checklist de Funcionalidades

- [ ] Criar sala
- [ ] Adicionar múltiplos temas
- [ ] Remover tema
- [ ] Gerar código único
- [ ] Solicitar entrada
- [ ] Aprovar participante
- [ ] Rejeitar participante
- [ ] Enviar palavra
- [ ] Palavra aumenta com repetição
- [ ] Sincronização em tempo real
- [ ] Navegar para próximo slide
- [ ] Navegar para slide anterior
- [ ] Contador de slides
- [ ] Encerrar sessão
- [ ] Visualizar relatório
- [ ] Top 5 palavras por tema
- [ ] Todas as palavras por tema
- [ ] Download de relatório
- [ ] Estatísticas gerais
- [ ] Interface responsiva
- [ ] Cores aleatórias nas palavras
- [ ] Posicionamento aleatório
- [ ] Animações suaves

## Problemas Conhecidos

1. **Persistência**: Dados perdidos ao reiniciar servidor
2. **Reconexão**: Sem reconexão automática ao cair conexão
3. **Validação**: Sem limite de tamanho de palavra
4. **Timeout**: Salas permanecem na memória indefinidamente
5. **Segurança**: CORS aberto em desenvolvimento

## Sugestões de Melhoria

1. Adicionar testes automatizados (E2E com Playwright)
2. Implementar reconexão automática
3. Adicionar indicador de "usuário está digitando"
4. Mostrar número de participantes online
5. Adicionar lista de participantes ativos
6. Implementar sistema de votação nas palavras
7. Adicionar filtro de palavras ofensivas
8. Exportar relatório em PDF/CSV
9. Adicionar gráficos no relatório
10. Implementar timer por slide
