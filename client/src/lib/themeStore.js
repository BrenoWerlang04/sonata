import { writable } from 'svelte/store'

const storedTheme = typeof localStorage !== 'undefined'
  ? localStorage.getItem('theme') || 'light'
  : 'light'

export const theme = writable(storedTheme)

theme.subscribe(value => {
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('theme', value)
  }
  if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('data-theme', value)
  }
})

export function toggleTheme() {
  theme.update(current => current === 'light' ? 'dark' : 'light')
}
