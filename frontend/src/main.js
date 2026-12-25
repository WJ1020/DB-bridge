import { createApp } from 'vue'
import App from './App.vue'
import { call } from './api'
import { applyLanguage } from './i18n'
import './style.css'

async function start() {
  // Render in the persisted language on the first frame. If reading it fails,
  // i18n.js has already selected a fallback from the browser locale.
  try { applyLanguage(await call('Language')) } catch {}
  createApp(App).mount('#app')
}
start()
