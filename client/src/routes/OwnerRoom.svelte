<script>
  import { onMount, onDestroy } from 'svelte'
  import { navigate } from 'svelte-routing'
  import WordCloud from '../lib/WordCloud.svelte'

  export let roomId
  export let ownerId

  let ws = null
  let room = null
  let pendingUsers = []
  let username = ''
  let showUsernameModal = true
  let showCopyToast = false

  onMount(() => {
    // Username modal will be shown first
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
      ws.send(JSON.stringify({
        type: 'join_as_owner',
        payload: { roomId, ownerId, username }
      }))
    }

    ws.onmessage = (event) => {
      const message = JSON.parse(event.data)
      handleMessage(message)
    }

    ws.onerror = (error) => {
      console.error('WebSocket error:', error)
    }

    ws.onclose = () => {
      console.log('WebSocket disconnected')
    }
  }

  function handleMessage(message) {
    switch (message.type) {
      case 'joined':
        room = message.payload.room
        break

      case 'pending_user':
        pendingUsers = [...pendingUsers, {
          userId: message.payload.userId,
          username: message.payload.username
        }]
        break

      case 'word_update':
        if (room && room.slides[room.currentSlide]) {
          room.slides[room.currentSlide].words = message.payload.words
          room = room
        }
        break

      case 'error':
        alert(message.payload)
        break
    }
  }

  function startSession() {
    if (!username.trim()) {
      alert('Digite seu nome')
      return
    }
    showUsernameModal = false
    connectWebSocket()
  }

  function approveUser(userId) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'approve_user',
        payload: { userId }
      }))
      pendingUsers = pendingUsers.filter(u => u.userId !== userId)
    }
  }

  function rejectUser(userId) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'reject_user',
        payload: { userId }
      }))
      pendingUsers = pendingUsers.filter(u => u.userId !== userId)
    }
  }

  function nextSlide() {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'next_slide', payload: {} }))
      if (room.currentSlide < room.slides.length) {
        room.currentSlide++
        room = room
      }
    }
  }

  function prevSlide() {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'prev_slide', payload: {} }))
      if (room.currentSlide > 0) {
        room.currentSlide--
        room = room
      }
    }
  }

  function endSession() {
    if (confirm('Deseja realmente encerrar a sessão?')) {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'end_session', payload: {} }))
      }
      navigate(`/report/${roomId}`)
    }
  }

  function copyRoomCode() {
    navigator.clipboard.writeText(roomId)
    showCopyToast = true
    setTimeout(() => {
      showCopyToast = false
    }, 3000)
  }
</script>

{#if showUsernameModal}
  <div class="modal-overlay">
    <div class="modal">
      <h2>Bem-vindo, organizador!</h2>
      <p>Digite seu nome para começar a sessão</p>
      <form on:submit|preventDefault={startSession}>
        <input
          type="text"
          bind:value={username}
          placeholder="Seu nome"
          autofocus
        />
        <button type="submit" class="btn btn-primary">Iniciar Sessão</button>
      </form>
    </div>
  </div>
{:else if room}
  <div class="container">
    <div class="sidebar">
      <div class="room-info">
        <h2>{room.name}</h2>
        <div class="room-code" on:click={copyRoomCode}>
          <span>Código: {roomId}</span>
          <small>Clique para copiar</small>
        </div>
      </div>

      {#if room.participants && room.participants.length > 0}
        <div class="participants-section">
          <h3>Participantes ({room.participants.length})</h3>
          <div class="participants-list">
            {#each room.participants as participant}
              <div class="participant-item">
                <span class="participant-icon">👤</span>
                <span class="participant-name">{participant}</span>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      {#if pendingUsers.length > 0}
        <div class="pending-section">
          <h3>Solicitações Pendentes</h3>
          {#each pendingUsers as user}
            <div class="pending-user">
              <span>{user.username}</span>
              <div class="actions">
                <button class="btn-approve" on:click={() => approveUser(user.userId)}>
                  ✓
                </button>
                <button class="btn-reject" on:click={() => rejectUser(user.userId)}>
                  ✕
                </button>
              </div>
            </div>
          {/each}
        </div>
      {/if}

      <div class="controls">
        <h3>Controles</h3>
        <div class="slide-nav">
          <button
            class="btn btn-secondary"
            on:click={prevSlide}
            disabled={room.currentSlide === 0}
          >
            ← Anterior
          </button>
          <span class="slide-counter">
            {room.currentSlide + 1} / {room.slides.length}
          </span>
          <button
            class="btn btn-secondary"
            on:click={nextSlide}
            disabled={room.currentSlide >= room.slides.length - 1}
          >
            Próximo →
          </button>
        </div>
        <button class="btn btn-danger" on:click={endSession}>
          Encerrar Sessão
        </button>
      </div>

      <div class="slides-list">
        <h3>Temas</h3>
        {#each room.slides as slide, i}
          <div
            class="slide-item"
            class:active={i === room.currentSlide}
            class:finished={slide.isFinished}
          >
            <span class="slide-number">{i + 1}</span>
            <span class="slide-theme">{slide.theme}</span>
            {#if slide.isFinished}
              <span class="badge">✓</span>
            {/if}
          </div>
        {/each}
      </div>
    </div>

    <div class="main-content">
      {#if room.currentSlide < room.slides.length}
        <div class="current-slide">
          <h1>{room.slides[room.currentSlide].theme}</h1>
          <div class="word-cloud-container">
            <WordCloud words={room.slides[room.currentSlide].words} />
          </div>
        </div>
      {:else}
        <div class="finished-message">
          <h1>Todos os slides foram concluídos!</h1>
          <p>Você pode voltar para slides anteriores ou encerrar a sessão.</p>
        </div>
      {/if}
    </div>
  </div>
{/if}

{#if showCopyToast}
  <div class="toast-overlay">
    <div class="toast">
      <div class="toast-icon">✓</div>
      <div class="toast-content">
        <div class="toast-title">Código Copiado!</div>
        <div class="toast-message">O código <strong>{roomId}</strong> foi copiado para a área de transferência</div>
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.8);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    max-width: 400px;
    width: 90%;
    text-align: center;
  }

  .modal h2 {
    color: var(--primary);
    margin-bottom: 10px;
  }

  .modal p {
    color: var(--text-secondary);
    margin-bottom: 25px;
  }

  .modal input {
    width: 100%;
    padding: 12px;
    border: 2px solid #ddd;
    border-radius: 8px;
    font-size: 1em;
    margin-bottom: 15px;
  }

  .modal input:focus {
    outline: none;
    border-color: #667eea;
  }

  .container {
    display: flex;
    height: 100vh;
  }

  .sidebar {
    width: 350px;
    background: var(--card-bg);
    padding: 30px;
    overflow-y: auto;
    box-shadow: 2px 0 20px rgba(0, 0, 0, 0.1);
    border-right: 1px solid var(--border-color);
  }

  .room-info {
    margin-bottom: 30px;
  }

  .room-info h2 {
    color: var(--text-primary);
    margin-bottom: 15px;
  }

  .room-code {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    padding: 15px;
    border-radius: 10px;
    text-align: center;
    cursor: pointer;
    transition: transform 0.2s;
  }

  .room-code:hover {
    transform: scale(1.02);
  }

  .room-code small {
    display: block;
    font-size: 0.8em;
    margin-top: 5px;
    opacity: 0.9;
  }

  .participants-section {
    background: #e7f3ff;
    padding: 15px;
    border-radius: 10px;
    margin-bottom: 20px;
  }

  .participants-section h3 {
    color: #1565c0;
    font-size: 0.9em;
    margin-bottom: 10px;
  }

  .participants-list {
    max-height: 200px;
    overflow-y: auto;
  }

  .participant-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    background: var(--bg-primary);
    border-radius: 8px;
    margin-bottom: 6px;
  }

  .participant-icon {
    font-size: 1.2em;
  }

  .participant-name {
    font-weight: 500;
    color: var(--text-primary);
  }

  .pending-section {
    background: #fff3cd;
    padding: 15px;
    border-radius: 10px;
    margin-bottom: 30px;
  }

  .pending-section h3 {
    color: #856404;
    font-size: 0.9em;
    margin-bottom: 10px;
  }

  .pending-user {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 10px;
    background: var(--bg-primary);
    border-radius: 8px;
    margin-bottom: 8px;
  }

  .pending-user span {
    font-weight: 600;
    color: var(--text-primary);
  }

  .actions {
    display: flex;
    gap: 8px;
  }

  .btn-approve,
  .btn-reject {
    width: 35px;
    height: 35px;
    border: none;
    border-radius: 50%;
    cursor: pointer;
    font-size: 1.2em;
    transition: transform 0.2s;
  }

  .btn-approve {
    background: #28a745;
    color: white;
  }

  .btn-reject {
    background: #dc3545;
    color: white;
  }

  .btn-approve:hover,
  .btn-reject:hover {
    transform: scale(1.1);
  }

  .controls {
    margin-bottom: 30px;
  }

  .controls h3 {
    color: var(--text-primary);
    margin-bottom: 15px;
    font-size: 1em;
  }

  .slide-nav {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 15px;
  }

  .slide-counter {
    flex: 1;
    text-align: center;
    font-weight: 600;
    color: #667eea;
  }

  .btn {
    padding: 10px 20px;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .btn-primary {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    width: 100%;
  }

  .btn-secondary {
    background: #f0f0f0;
    color: #667eea;
    flex: 1;
  }

  .btn-secondary:hover:not(:disabled) {
    background: #e0e0e0;
  }

  .btn-danger {
    background: #dc3545;
    color: white;
    width: 100%;
  }

  .btn-danger:hover {
    background: #c82333;
  }

  .slides-list h3 {
    color: var(--text-primary);
    margin-bottom: 15px;
    font-size: 1em;
  }

  .slide-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 8px;
    background: #f8f9fa;
    transition: all 0.2s;
  }

  .slide-item.active {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
  }

  .slide-item.finished {
    opacity: 0.7;
  }

  .slide-number {
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(0, 0, 0, 0.1);
    border-radius: 50%;
    font-weight: 600;
  }

  .slide-theme {
    flex: 1;
    font-weight: 500;
  }

  .badge {
    background: rgba(255, 255, 255, 0.3);
    padding: 4px 8px;
    border-radius: 12px;
    font-size: 0.9em;
  }

  .main-content {
    flex: 1;
    padding: 40px;
    overflow-y: auto;
  }

  .current-slide h1 {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    font-size: 2.5em;
    margin-bottom: 30px;
    text-align: center;
  }

  .word-cloud-container {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    box-shadow: var(--shadow-xl);
    min-height: 500px;
  }

  .finished-message {
    text-align: center;
    padding: 100px 40px;
  }

  .finished-message h1 {
    color: white;
    margin-bottom: 20px;
  }

  .finished-message p {
    color: rgba(255, 255, 255, 0.9);
    font-size: 1.2em;
  }

  .toast-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding-top: 80px;
    pointer-events: none;
    z-index: 2000;
  }

  .toast {
    background: var(--card-bg);
    border-radius: 16px;
    padding: 20px 24px;
    box-shadow: var(--shadow-xl);
    display: flex;
    align-items: center;
    gap: 16px;
    min-width: 300px;
    max-width: 500px;
    pointer-events: auto;
    animation: slideDown 0.3s ease, fadeOut 0.3s ease 2.7s;
    border: 1px solid var(--border-color);
  }

  @keyframes slideDown {
    from {
      transform: translateY(-100px);
      opacity: 0;
    }
    to {
      transform: translateY(0);
      opacity: 1;
    }
  }

  @keyframes fadeOut {
    to {
      opacity: 0;
      transform: translateY(-20px);
    }
  }

  .toast-icon {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 24px;
    color: white;
    font-weight: bold;
    flex-shrink: 0;
  }

  .toast-content {
    flex: 1;
  }

  .toast-title {
    font-size: 1.1em;
    font-weight: 700;
    color: var(--text-primary);
    margin-bottom: 4px;
  }

  .toast-message {
    font-size: 0.95em;
    color: var(--text-secondary);
    line-height: 1.4;
  }

  .toast-message strong {
    color: var(--primary);
    font-weight: 700;
  }
</style>
