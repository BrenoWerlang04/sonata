import { describe, it, expect, beforeEach, vi } from 'vitest'
import { get } from 'svelte/store'
import { theme, toggleTheme } from '../themeStore.js'

describe('themeStore', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.clearAllMocks()
  })

  it('should initialize with light theme by default', () => {
    expect(get(theme)).toBe('light')
  })

  it('should toggle theme from light to dark', () => {
    toggleTheme()
    expect(get(theme)).toBe('dark')
  })

  it('should toggle theme from dark to light', () => {
    toggleTheme() // light -> dark
    toggleTheme() // dark -> light
    expect(get(theme)).toBe('light')
  })

  it('should persist theme in localStorage', () => {
    const setItemSpy = vi.spyOn(Storage.prototype, 'setItem')
    toggleTheme()
    expect(setItemSpy).toHaveBeenCalledWith('theme', 'dark')
  })

  it('should set data-theme attribute on document', () => {
    const setAttributeSpy = vi.spyOn(document.documentElement, 'setAttribute')
    toggleTheme()
    expect(setAttributeSpy).toHaveBeenCalledWith('data-theme', 'dark')
  })
})
