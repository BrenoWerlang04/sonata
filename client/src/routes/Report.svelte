<script>
  import { onMount } from 'svelte'
  import { navigate } from 'svelte-routing'

  export let roomId

  let room = null
  let loading = true

  onMount(async () => {
    try {
      const response = await fetch(`/api/rooms/${roomId}`)
      if (response.ok) {
        room = await response.json()
      }
    } catch (err) {
      console.error('Error fetching room data:', err)
    }
    loading = false
  })

  function downloadReport() {
    if (!room) return

    let report = `Relatório - ${room.name}\n`
    report += `Código da Sala: ${roomId}\n`
    report += `Data: ${new Date(room.createdAt).toLocaleString('pt-BR')}\n\n`

    if (room.participants && room.participants.length > 0) {
      report += `${'='.repeat(50)}\n`
      report += `PARTICIPANTES (${room.participants.length})\n`
      report += `${'='.repeat(50)}\n\n`
      room.participants.forEach((participant, index) => {
        report += `${index + 1}. ${participant}\n`
      })
      report += '\n'
    }

    room.slides.forEach((slide, index) => {
      report += `\n${'='.repeat(50)}\n`
      report += `Tema ${index + 1}: ${slide.theme}\n`
      report += `${'='.repeat(50)}\n\n`

      const sortedWords = Object.entries(slide.words)
        .sort((a, b) => b[1] - a[1])

      report += 'Palavras (ordenadas por frequência):\n'
      sortedWords.forEach(([word, count]) => {
        report += `  ${word}: ${count}\n`
      })

      report += `\nTotal de palavras únicas: ${sortedWords.length}\n`
      report += `Total de contribuições: ${sortedWords.reduce((sum, [, count]) => sum + count, 0)}\n`
    })

    const blob = new Blob([report], { type: 'text/plain' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `relatorio_${roomId}_${Date.now()}.txt`
    a.click()
    URL.revokeObjectURL(url)
  }

  function getTotalWords(words) {
    return Object.values(words).reduce((sum, count) => sum + count, 0)
  }

  function getTopWords(words, limit = 5) {
    return Object.entries(words)
      .sort((a, b) => b[1] - a[1])
      .slice(0, limit)
  }
</script>

<div class="container">
  {#if loading}
    <div class="card">
      <div class="loading">Carregando relatório...</div>
    </div>
  {:else if !room}
    <div class="card">
      <h1>Relatório não encontrado</h1>
      <p>Não foi possível carregar os dados da sala.</p>
      <a href="/" class="btn btn-primary">Voltar ao Início</a>
    </div>
  {:else}
    <div class="report">
      <div class="header">
        <div>
          <h1>Relatório da Sessão</h1>
          <h2>{room.name}</h2>
          <p class="room-code">Código: {roomId}</p>
        </div>
        <div>
          <button class="btn btn-download" on:click={downloadReport}>
            Baixar Relatório
          </button>
          <a href="/" class="btn btn-secondary">Voltar ao Início</a>
        </div>
      </div>

      <div class="summary">
        <div class="stat">
          <div class="stat-value">{room.slides.length}</div>
          <div class="stat-label">Temas</div>
        </div>
        <div class="stat">
          <div class="stat-value">
            {room.participants ? room.participants.length : 0}
          </div>
          <div class="stat-label">Participantes</div>
        </div>
        <div class="stat">
          <div class="stat-value">
            {room.slides.reduce((sum, slide) => sum + Object.keys(slide.words).length, 0)}
          </div>
          <div class="stat-label">Palavras Únicas</div>
        </div>
        <div class="stat">
          <div class="stat-value">
            {room.slides.reduce((sum, slide) => sum + getTotalWords(slide.words), 0)}
          </div>
          <div class="stat-label">Total de Contribuições</div>
        </div>
      </div>

      {#if room.participants && room.participants.length > 0}
        <div class="participants-report">
          <h3>Participantes da Sessão</h3>
          <div class="participants-grid">
            {#each room.participants as participant, index}
              <div class="participant-badge">
                <span class="participant-number">{index + 1}</span>
                <span class="participant-name">{participant}</span>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <div class="slides-report">
        {#each room.slides as slide, index}
          <div class="slide-report">
            <div class="slide-header">
              <h3>Tema {index + 1}: {slide.theme}</h3>
            </div>

            <div class="slide-stats">
              <div class="mini-stat">
                <strong>{Object.keys(slide.words).length}</strong>
                <span>palavras únicas</span>
              </div>
              <div class="mini-stat">
                <strong>{getTotalWords(slide.words)}</strong>
                <span>contribuições</span>
              </div>
            </div>

            {#if Object.keys(slide.words).length > 0}
              <div class="top-words">
                <h4>Top 5 Palavras Mais Citadas</h4>
                <div class="words-list">
                  {#each getTopWords(slide.words) as [word, count], i}
                    <div class="word-rank">
                      <span class="rank">#{i + 1}</span>
                      <span class="word">{word}</span>
                      <span class="count">{count}x</span>
                    </div>
                  {/each}
                </div>
              </div>

              <div class="all-words">
                <h4>Todas as Palavras</h4>
                <div class="word-tags">
                  {#each Object.entries(slide.words).sort((a, b) => b[1] - a[1]) as [word, count]}
                    <span class="tag">
                      {word} <strong>({count})</strong>
                    </span>
                  {/each}
                </div>
              </div>
            {:else}
              <div class="no-data">
                <p>Nenhuma palavra foi contribuída neste tema.</p>
              </div>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}
</div>

<style>
  .container {
    min-height: 100vh;
    padding: 40px 20px;
  }

  .card {
    max-width: 600px;
    margin: 0 auto;
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
    text-align: center;
  }

  .loading {
    color: var(--primary);
    font-size: 1.2em;
    padding: 40px;
  }

  .report {
    max-width: 1200px;
    margin: 0 auto;
  }

  .header {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 40px;
    margin-bottom: 30px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 20px;
  }

  .header h1 {
    color: var(--primary);
    font-size: 2.5em;
    margin-bottom: 10px;
  }

  .header h2 {
    color: var(--text-primary);
    font-size: 1.5em;
    margin-bottom: 10px;
  }

  .room-code {
    color: #764ba2;
    font-weight: 600;
    font-size: 1.1em;
  }

  .btn {
    padding: 12px 24px;
    border: none;
    border-radius: 10px;
    font-weight: 600;
    cursor: pointer;
    text-decoration: none;
    display: inline-block;
    margin: 5px;
    transition: transform 0.2s;
  }

  .btn:hover {
    transform: translateY(-2px);
  }

  .btn-download {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
  }

  .btn-secondary {
    background: var(--card-bg);
    color: var(--primary);
    border: 2px solid #667eea;
  }

  .btn-primary {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
  }

  .summary {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 20px;
    margin-bottom: 30px;
  }

  .stat {
    background: var(--card-bg);
    border-radius: 15px;
    padding: 30px;
    text-align: center;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }

  .stat-value {
    font-size: 3em;
    font-weight: bold;
    color: var(--primary);
    margin-bottom: 10px;
  }

  .stat-label {
    color: var(--text-secondary);
    font-size: 1.1em;
  }

  .participants-report {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 30px;
    margin-bottom: 30px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }

  .participants-report h3 {
    color: var(--primary);
    font-size: 1.8em;
    margin-bottom: 20px;
  }

  .participants-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 15px;
  }

  .participant-badge {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 15px;
    background: linear-gradient(135deg, #f0f0f0 0%, #e0e0e0 100%);
    border-radius: 10px;
    transition: transform 0.2s;
  }

  .participant-badge:hover {
    transform: translateY(-2px);
  }

  .participant-number {
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    border-radius: 50%;
    font-weight: bold;
    font-size: 0.9em;
  }

  .participant-name {
    font-weight: 600;
    color: var(--text-primary);
  }

  .slide-report {
    background: var(--card-bg);
    border-radius: 20px;
    padding: 30px;
    margin-bottom: 20px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }

  .slide-header {
    margin-bottom: 20px;
    padding-bottom: 15px;
    border-bottom: 2px solid #f0f0f0;
  }

  .slide-header h3 {
    color: var(--primary);
    font-size: 1.8em;
  }

  .slide-stats {
    display: flex;
    gap: 30px;
    margin-bottom: 25px;
  }

  .mini-stat {
    display: flex;
    flex-direction: column;
  }

  .mini-stat strong {
    font-size: 1.5em;
    color: #764ba2;
  }

  .mini-stat span {
    color: var(--text-secondary);
    font-size: 0.9em;
  }

  .top-words {
    margin-bottom: 25px;
  }

  .top-words h4 {
    color: var(--text-primary);
    margin-bottom: 15px;
    font-size: 1.2em;
  }

  .words-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .word-rank {
    display: flex;
    align-items: center;
    gap: 15px;
    padding: 12px 15px;
    background: #f8f9fa;
    border-radius: 10px;
  }

  .rank {
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    border-radius: 50%;
    font-weight: bold;
  }

  .word {
    flex: 1;
    font-size: 1.1em;
    font-weight: 600;
    color: var(--text-primary);
  }

  .count {
    background: var(--card-bg);
    padding: 5px 15px;
    border-radius: 20px;
    font-weight: 600;
    color: var(--primary);
  }

  .all-words {
    margin-top: 25px;
  }

  .all-words h4 {
    color: var(--text-primary);
    margin-bottom: 15px;
    font-size: 1.2em;
  }

  .word-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .tag {
    background: #f0f0f0;
    padding: 8px 15px;
    border-radius: 20px;
    color: var(--text-primary);
    font-size: 0.95em;
  }

  .tag strong {
    color: var(--primary);
  }

  .no-data {
    text-align: center;
    padding: 40px;
    color: #999;
  }
</style>
