<script>
  import { navigate } from 'svelte-routing'

  let roomCode = ''
  let error = ''

  function joinRoom() {
    if (!roomCode.trim()) {
      error = 'Digite o código da sala'
      return
    }

    navigate(`/participant/${roomCode.toUpperCase()}`)
  }
</script>

<div class="container">
  <div class="card">
    <h1>Entrar em uma Sala</h1>

    {#if error}
      <div class="error">{error}</div>
    {/if}

    <form on:submit|preventDefault={joinRoom}>
      <div class="form-group">
        <label for="roomCode">Código da Sala</label>
        <input
          id="roomCode"
          type="text"
          bind:value={roomCode}
          placeholder="Ex: ABC123"
          maxlength="6"
          style="text-transform: uppercase"
        />
      </div>

      <button type="submit" class="btn btn-primary">
        Entrar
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
    border-radius: 24px;
    padding: 50px 40px;
    box-shadow: var(--shadow-xl);
    max-width: 500px;
    width: 100%;
    border: 1px solid var(--border-color);
  }

  h1 {
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    font-size: 2.2em;
    font-weight: 800;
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
    color: #333;
    font-weight: 600;
    margin-bottom: 8px;
  }

  input[type="text"] {
    width: 100%;
    padding: 12px;
    border: 2px solid #ddd;
    border-radius: 8px;
    font-size: 1.5em;
    text-align: center;
    transition: border-color 0.2s;
  }

  input[type="text"]:focus {
    outline: none;
    border-color: #667eea;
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
    margin-bottom: 15px;
  }

  .btn-primary:hover {
    transform: translateY(-2px);
  }

  .btn-back {
    display: block;
    text-align: center;
    color: #667eea;
    text-decoration: none;
    font-weight: 600;
  }
</style>
