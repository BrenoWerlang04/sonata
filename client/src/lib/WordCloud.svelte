<script>
  import { onMount } from 'svelte'

  export let words = {}

  let wordElements = []
  let placedElements = []

  $: {
    const entries = Object.entries(words).map(([word, count]) => ({
      word,
      count,
      size: calculateSize(count, words),
      color: getRandomColor()
    }))

    entries.sort((a, b) => b.size - a.size)

    placedElements = []
    wordElements = entries.map(entry => {
      const position = findNonOverlappingPosition(entry, placedElements)
      const element = { ...entry, position }
      placedElements.push(element)
      return element
    })
  }

  function calculateSize(count, allWords) {
    const counts = Object.values(allWords)
    const maxCount = Math.max(...counts, 1)
    const minCount = Math.min(...counts, 1)

    const minSize = 16
    const maxSize = 80

    if (maxCount === minCount) return (minSize + maxSize) / 2

    const normalized = (count - minCount) / (maxCount - minCount)
    return minSize + (normalized * (maxSize - minSize))
  }

  function getRandomColor() {
    const colors = [
      '#667eea',
      '#764ba2',
      '#f093fb',
      '#4facfe',
      '#43e97b',
      '#fa709a',
      '#fee140',
      '#30cfd0'
    ]
    return colors[Math.floor(Math.random() * colors.length)]
  }

  function findNonOverlappingPosition(element, placed) {
    const maxAttempts = 50
    const wordLength = element.word.length
    const estimatedWidth = (wordLength * element.size * 0.6) / window.innerWidth * 100
    const estimatedHeight = (element.size * 1.2) / window.innerHeight * 100

    for (let attempt = 0; attempt < maxAttempts; attempt++) {
      const spiralRadius = attempt * 3
      const angle = attempt * 0.5

      const centerX = 50
      const centerY = 50

      const x = centerX + spiralRadius * Math.cos(angle)
      const y = centerY + spiralRadius * Math.sin(angle)

      if (x < 5 || x > 95 || y < 5 || y > 95) continue

      const position = { x, y }

      if (!checkOverlap(position, estimatedWidth, estimatedHeight, placed)) {
        return position
      }
    }

    return {
      x: Math.random() * 80 + 10,
      y: Math.random() * 80 + 10
    }
  }

  function checkOverlap(position, width, height, placed) {
    for (const element of placed) {
      const elemWidth = (element.word.length * element.size * 0.6) / window.innerWidth * 100
      const elemHeight = (element.size * 1.2) / window.innerHeight * 100

      const dx = Math.abs(position.x - element.position.x)
      const dy = Math.abs(position.y - element.position.y)

      const minDistanceX = (width + elemWidth) / 2 + 2
      const minDistanceY = (height + elemHeight) / 2 + 2

      if (dx < minDistanceX && dy < minDistanceY) {
        return true
      }
    }
    return false
  }
</script>

<div class="word-cloud">
  {#if wordElements.length === 0}
    <div class="empty-state">
      <p>Nenhuma palavra ainda...</p>
      <p class="hint">Seja o primeiro a contribuir!</p>
    </div>
  {:else}
    {#each wordElements as item (item.word)}
      <span
        class="word"
        style="
          font-size: {item.size}px;
          color: {item.color};
          left: {item.position.x}%;
          top: {item.position.y}%;
        "
      >
        {item.word}
        <span class="count">({item.count})</span>
      </span>
    {/each}
  {/if}
</div>

<style>
  .word-cloud {
    position: relative;
    width: 100%;
    height: 100%;
    min-height: 400px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .empty-state {
    text-align: center;
    color: #999;
  }

  .empty-state p {
    margin: 10px 0;
    font-size: 1.2em;
  }

  .hint {
    font-size: 1em !important;
    color: #bbb;
  }

  .word {
    position: absolute;
    font-weight: bold;
    transform: translate(-50%, -50%);
    transition: all 0.5s ease;
    animation: fadeIn 0.5s ease;
    white-space: nowrap;
    cursor: default;
    user-select: none;
  }

  .word:hover {
    transform: translate(-50%, -50%) scale(1.1);
  }

  .count {
    font-size: 0.6em;
    opacity: 0.7;
    margin-left: 4px;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
      transform: translate(-50%, -50%) scale(0);
    }
    to {
      opacity: 1;
      transform: translate(-50%, -50%) scale(1);
    }
  }
</style>
