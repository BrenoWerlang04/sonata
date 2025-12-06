<script>
  import { navigate } from 'svelte-routing'

  let roomName = ''
  let themes = ['']
  let loading = false
  let error = ''

  function addTheme() {
    themes = [...themes, '']
  }

  function removeTheme(index) {
    themes = themes.filter((_, i) => i !== index)
  }

  function updateTheme(index, value) {
    themes[index] = value
  }

  async function createRoom() {
    if (!roomName.trim()) {
      error = 'Nome da sala é obrigatório'
      return
    }

    const validThemes = themes.filter(t => t.trim())
    if (validThemes.length === 0) {
      error = 'Adicione pelo menos um tema'
      return
    }

    loading = true
    error = ''

    try {
      const response = await fetch('/api/rooms', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          name: roomName,
          themes: validThemes
        })
      })

      if (!response.ok) throw new Error('Erro ao criar sala')

      const data = await response.json()
      navigate(`/owner/${data.roomId}/${data.ownerId}`)
    } catch (err) {
      error = 'Erro ao criar sala. Tente novamente.'
      loading = false
    }
  }
</script>

<div class="container">
  <div class="card">
    <h1>Criar Nova Sala</h1>

    {#if error}
      <div class="error">{error}</div>
    {/if}

    <form on:submit|preventDefault={createRoom}>
      <div class="form-group">
        <label for="roomName">Nome da Sala</label>
        <input
          id="roomName"
          type="text"
          bind:value={roomName}
          placeholder="Ex: Reunião de Brainstorm"
          disabled={loading}
        />
      </div>

      <div class="form-group">
        <label>Temas / Slides</label>
        {#each themes as theme, i}
          <div class="theme-input">
            <input
              type="text"
              value={theme}
              on:input={(e) => updateTheme(i, e.target.value)}
              placeholder="Ex: Ideias para o produto"
              disabled={loading}
            />
            {#if themes.length > 1}
              <button
                type="button"
                class="btn-remove"
                on:click={() => removeTheme(i)}
                disabled={loading}
              >
                ✕
              </button>
            {/if}
          </div>
        {/each}
        <button type="button" class="btn-add" on:click={addTheme} disabled={loading}>
          + Adicionar Tema
        </button>
      </div>

      <button type="submit" class="btn btn-primary" disabled={loading}>
        {loading ? 'Criando...' : 'Criar Sala'}
      </button>

      <a href="/" class="btn-back">Voltar</a>
    </form>
  </div>
</div>

<style>
  .container {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 100vh;
    padding: 20px;
  }

  .card {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
    max-width: 600px;
    width: 100%;
  }

  h1 {
    color: var(--primary);
    font-size: 2em;
    margin-bottom: 30px;
    text-align: center;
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

  .theme-input {
    display: flex;
    gap: 10px;
    margin-bottom: 10px;
  }

  .theme-input input {
    flex: 1;
  }

  .btn-remove {
    background: #ff4444;
    color: white;
    border: none;
    border-radius: 8px;
    width: 40px;
    cursor: pointer;
    font-size: 1.2em;
  }

  .btn-add {
    width: 100%;
    padding: 10px;
    background: #f0f0f0;
    border: 2px dashed #ddd;
    border-radius: 8px;
    cursor: pointer;
    color: var(--primary);
    font-weight: 600;
    transition: all 0.2s;
  }

  .btn-add:hover {
    background: #e8e8e8;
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

  .btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .btn-primary {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    margin-bottom: 15px;
  }

  .btn-primary:hover:not(:disabled) {
    transform: translateY(-2px);
  }

  .btn-back {
    display: block;
    text-align: center;
    color: var(--primary);
    text-decoration: none;
    font-weight: 600;
  }
</style>
