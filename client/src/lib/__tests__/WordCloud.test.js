import { describe, it, expect, beforeEach } from 'vitest'
import { render } from '@testing-library/svelte'
import WordCloud from '../WordCloud.svelte'

describe('WordCloud', () => {
  beforeEach(() => {
    Object.defineProperty(window, 'innerWidth', { writable: true, configurable: true, value: 1024 })
    Object.defineProperty(window, 'innerHeight', { writable: true, configurable: true, value: 768 })
  })

  it('should render empty state when no words', () => {
    const { container } = render(WordCloud, { props: { words: {} } })
    const emptyState = container.querySelector('.empty-state')
    expect(emptyState).toBeInTheDocument()
    expect(emptyState).toHaveTextContent('Nenhuma palavra ainda...')
    expect(emptyState).toHaveTextContent('Seja o primeiro a contribuir!')
  })

  it('should render words when provided', () => {
    const words = { 'javascript': 5, 'react': 3, 'svelte': 2 }
    const { container } = render(WordCloud, { props: { words } })

    const wordElements = container.querySelectorAll('.word')
    expect(wordElements.length).toBe(3)
  })

  it('should display word count', () => {
    const words = { 'javascript': 5 }
    const { container } = render(WordCloud, { props: { words } })

    const count = container.querySelector('.count')
    expect(count).toHaveTextContent('(5)')
  })

  it('should size words based on frequency', () => {
    const words = { 'popular': 10, 'rare': 1 }
    const { container } = render(WordCloud, { props: { words } })

    const wordElements = container.querySelectorAll('.word')
    const popularElement = Array.from(wordElements).find(el => el.textContent.includes('popular'))
    const rareElement = Array.from(wordElements).find(el => el.textContent.includes('rare'))

    expect(popularElement).toBeInTheDocument()
    expect(rareElement).toBeInTheDocument()

    const popularSize = parseFloat(popularElement.style.fontSize)
    const rareSize = parseFloat(rareElement.style.fontSize)

    expect(popularSize).toBeGreaterThan(rareSize)
  })

  it('should apply colors to words', () => {
    const words = { 'colorful': 1 }
    const { container } = render(WordCloud, { props: { words } })

    const wordElement = container.querySelector('.word')
    expect(wordElement.style.color).toBeTruthy()
  })

  it('should position words within bounds', () => {
    const words = { 'word1': 1, 'word2': 2, 'word3': 3 }
    const { container } = render(WordCloud, { props: { words } })

    const wordElements = container.querySelectorAll('.word')
    wordElements.forEach(element => {
      const left = parseFloat(element.style.left)
      const top = parseFloat(element.style.top)

      expect(left).toBeGreaterThanOrEqual(0)
      expect(left).toBeLessThanOrEqual(100)
      expect(top).toBeGreaterThanOrEqual(0)
      expect(top).toBeLessThanOrEqual(100)
    })
  })

  it('should update when words change', async () => {
    const { container, component } = render(WordCloud, { props: { words: { 'initial': 1 } } })

    let wordElements = container.querySelectorAll('.word')
    expect(wordElements.length).toBe(1)

    await component.$set({ words: { 'initial': 1, 'new': 2 } })

    wordElements = container.querySelectorAll('.word')
    expect(wordElements.length).toBe(2)
  })
})
