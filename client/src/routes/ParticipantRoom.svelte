<script>
  import { onMount, onDestroy } from 'svelte'
  import WordCloud from '../lib/WordCloud.svelte'

  export let roomId

  let ws = null
  let username = ''
  let currentWord = ''
  let status = 'username' // username, waiting, approved, active
  let room = null
  let error = ''
  let rejectionReason = ''

  onMount(() => {
    connectWebSocket()
  })

  onDestroy(() => {
    if (ws) {
      ws.close()
    }
  })

  function connectWebSocket() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    ws = new WebSocket(`${protocol}//${window.location.host}/ws`)

    ws.onopen = () => {
      console.log('WebSocket connected')
    }

    ws.onmessage = (event) => {
      const message = JSON.parse(event.data)
      handleMessage(message)
    }

    ws.onerror = (error) => {
      console.error('WebSocket error:', error)
      error = 'Erro de conexão'
    }

    ws.onclose = () => {
      console.log('WebSocket disconnected')
    }
  }

  function handleMessage(message) {
    switch (message.type) {
      case 'approved':
        status = 'active'
        room = message.payload.room
        break

      case 'rejected':
        status = 'rejected'
        rejectionReason = message.payload
        break

      case 'error':
        error = message.payload
        break

      case 'word_update':
        if (room && room.slides[room.currentSlide]) {
          room.slides[room.currentSlide].words = message.payload.words
          room = room
        }
        break

      case 'slide_changed':
        if (room) {
          room.currentSlide = message.payload.currentSlide
          room = room
          currentWord = ''
        }
        break

      case 'session_ended':
        room = message.payload.room
        status = 'ended'
        break
    }
  }

  function requestJoin() {
    if (!username.trim()) {
      error = 'Digite seu nome'
      return
    }

    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'request_join',
        payload: { roomId, username }
      }))
      status = 'waiting'
      error = ''
    }
  }

  function submitWord() {
    if (!currentWord.trim()) return

    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'submit_word',
        payload: { word: currentWord.trim().toLowerCase() }
      }))
      currentWord = ''
    }
  }
</script>

<div class="container">
  {#if status === 'username'}
    <div class="card">
      <h1>Entrar na Sala</h1>
      <p class="room-code">Código: {roomId}</p>

      {#if error}
        <div class="error">{error}</div>
      {/if}

      <form on:submit|preventDefault={requestJoin}>
        <div class="form-group">
          <label for="username">Seu Nome</label>
          <input
            id="username"
            type="text"
            bind:value={username}
            placeholder="Digite seu nome"
            autofocus
          />
        </div>

        <button type="submit" class="btn btn-primary">
          Solicitar Entrada
        </button>
      </form>
    </div>

  {:else if status === 'waiting'}
    <div class="card">
      <div class="loading">
        <div class="spinner"></div>
        <h2>Aguardando Aprovação</h2>
        <p>O organizador da sala precisa aprovar sua entrada...</p>
      </div>
    </div>

  {:else if status === 'rejected'}
    <div class="card">
      <div class="rejected">
        <h2>Acesso Negado</h2>
        <p>{rejectionReason}</p>
        <button class="btn btn-primary" on:click={() => status = 'username'}>
          Tentar Novamente
        </button>
      </div>
    </div>

  {:else if status === 'active' && room}
    <div class="room-container">
      <div class="header">
        <div>
          <h1>{room.name}</h1>
          {#if room.slides[room.currentSlide]}
            <p class="theme">{room.slides[room.currentSlide].theme}</p>
          {/if}
        </div>
        <div class="slide-counter">
          Slide {room.currentSlide + 1} / {room.slides.length}
        </div>
      </div>

      {#if room.currentSlide < room.slides.length}
        <div class="word-cloud-container">
          <WordCloud words={room.slides[room.currentSlide].words} />
        </div>

        <div class="input-container">
          <form on:submit|preventDefault={submitWord}>
            <input
              type="text"
              bind:value={currentWord}
              placeholder="Digite uma palavra..."
              class="word-input"
            />
            <button type="submit" class="btn btn-submit">Enviar</button>
          </form>
        </div>
      {:else}
        <div class="waiting-message">
          <h2>Aguardando próximo slide...</h2>
        </div>
      {/if}
    </div>

  {:else if status === 'ended'}
    <div class="card">
      <h1>Sessão Encerrada</h1>
      <p>A sessão foi encerrada pelo organizador.</p>
    </div>
  {/if}
</div>

<style>
  .container {
    min-height: 100vh;
    padding: 20px;
  }

  .card {
    max-width: 500px;
    margin: 100px auto;
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
  }

  h1 {
    color: var(--primary);
    font-size: 2em;
    margin-bottom: 10px;
    text-align: center;
  }

  .room-code {
    text-align: center;
    font-size: 1.5em;
    font-weight: bold;
    color: #764ba2;
    margin-bottom: 30px;
  }

  .error {
    background: #fee;
    color: #c33;
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 20px;
    text-align: center;
  }

  .form-group {
    margin-bottom: 25px;
  }

  label {
    display: block;
    color: var(--text-primary);
    font-weight: 600;
    margin-bottom: 8px;
  }

  input[type="text"] {
    width: 100%;
    padding: 12px;
    border: 2px solid #ddd;
    border-radius: 8px;
    font-size: 1em;
    transition: border-color 0.2s;
  }

  input[type="text"]:focus {
    outline: none;
    border-color: var(--primary);
  }

  .btn {
    width: 100%;
    padding: 15px;
    border: none;
    border-radius: 10px;
    font-size: 1.1em;
    font-weight: 600;
    cursor: pointer;
    transition: transform 0.2s;
  }

  .btn-primary {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
  }

  .btn-primary:hover {
    transform: translateY(-2px);
  }

  .loading {
    text-align: center;
    padding: 40px 0;
  }

  .spinner {
    width: 50px;
    height: 50px;
    margin: 0 auto 20px;
    border: 4px solid #f3f3f3;
    border-top: 4px solid #667eea;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
  }

  .loading h2 {
    color: var(--primary);
    margin-bottom: 10px;
  }

  .loading p {
    color: var(--text-secondary);
  }

  .rejected {
    text-align: center;
    padding: 20px 0;
  }

  .rejected h2 {
    color: #c33;
    margin-bottom: 20px;
  }

  .room-container {
    max-width: 1200px;
    margin: 0 auto;
  }

  .header {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 30px;
    margin-bottom: 20px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .theme {
    color: #764ba2;
    font-size: 1.2em;
    font-weight: 600;
    margin-top: 5px;
  }

  .slide-counter {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    padding: 10px 20px;
    border-radius: 20px;
    font-weight: 600;
  }

  .word-cloud-container {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    margin-bottom: 20px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
    min-height: 400px;
  }

  .input-container {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 30px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }

  .input-container form {
    display: flex;
    gap: 15px;
  }

  .word-input {
    flex: 1;
    padding: 15px;
    border: 2px solid #ddd;
    border-radius: 10px;
    font-size: 1.1em;
  }

  .word-input:focus {
    outline: none;
    border-color: var(--primary);
  }

  .btn-submit {
    padding: 15px 40px;
    width: auto;
  }

  .waiting-message {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 100px 40px;
    text-align: center;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }

  .waiting-message h2 {
    color: var(--primary);
  }
</style>
