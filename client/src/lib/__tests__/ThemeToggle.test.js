import { describe, it, expect, vi } from 'vitest'
import { render, fireEvent } from '@testing-library/svelte'
import ThemeToggle from '../ThemeToggle.svelte'
import { theme } from '../themeStore.js'
import { get } from 'svelte/store'

describe('ThemeToggle', () => {
  it('should render toggle button', () => {
    const { container } = render(ThemeToggle)
    const button = container.querySelector('button')
    expect(button).toBeInTheDocument()
    expect(button).toHaveClass('theme-toggle')
  })

  it('should show moon icon in light mode', () => {
    theme.set('light')
    const { container } = render(ThemeToggle)
    const svg = container.querySelector('svg')
    expect(svg).toBeInTheDocument()
    const path = svg.querySelector('path')
    expect(path).toHaveAttribute('d', 'M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z')
  })

  it('should show sun icon in dark mode', () => {
    theme.set('dark')
    const { container } = render(ThemeToggle)
    const svg = container.querySelector('svg')
    expect(svg).toBeInTheDocument()
    const circle = svg.querySelector('circle')
    expect(circle).toBeInTheDocument()
  })

  it('should toggle theme on click', async () => {
    const { container } = render(ThemeToggle)
    const button = container.querySelector('button')
    const initialTheme = get(theme)

    await fireEvent.click(button)

    const newTheme = get(theme)
    expect(newTheme).not.toBe(initialTheme)
  })

  it('should have proper accessibility attributes', () => {
    const { container } = render(ThemeToggle)
    const button = container.querySelector('button')
    expect(button).toHaveAttribute('aria-label', 'Toggle theme')
  })
})
