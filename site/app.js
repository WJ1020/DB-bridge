import { renderPreview } from './preview.js'

const query = selector => document.querySelector(selector)
const language = query('#language')
const preview = query('#window')
const tabs = document.querySelectorAll('.features button')
const menu = query('#toggle')
const copyButton = query('#copy-example')
const copyLabel = copyButton.querySelector('span')
const strings = [...document.querySelectorAll('[data-en]')].map(node => ({
  node, zh: node.textContent, en: node.dataset.en,
}))
const links = [...document.querySelectorAll('[data-url]')].map(node => ({
  node, zh: node.href, en: node.dataset.url,
}))
const title = { zh: document.title, en: 'DB Bridge · Local database access for AI clients' }
const preference = 'db-bridge.site.language'
const valid = value => ['zh', 'en'].includes(value)
let page = 'connections'
let lang
let copyTimer

function initialLanguage() {
  const explicit = new URL(location.href).searchParams.get('lang')
  if (valid(explicit)) return explicit
  try {
    const saved = localStorage.getItem(preference)
    if (valid(saved)) return saved
  } catch { /* Storage is optional. */ }
  return navigator.language.toLowerCase().startsWith('zh') ? 'zh' : 'en'
}

function showPreview(next) {
  if (![...tabs].some(tab => tab.dataset.show === next)) return
  page = next
  for (const tab of tabs) tab.setAttribute('aria-pressed', String(tab.dataset.show === page))
  query('.mobile-description').textContent = query('.features [aria-pressed="true"] span').textContent
  renderPreview(preview, lang, page)
}

function translate(next) {
  lang = next
  document.documentElement.lang = lang === 'zh' ? 'zh-CN' : 'en'
  document.title = title[lang]
  for (const item of strings) item.node.textContent = item[lang]
  for (const item of links) item.node.href = item[lang]
  menu.setAttribute('aria-label', lang === 'zh' ? '菜单' : 'Menu')
  showPreview(page)
}

function setMenu(open) {
  menu.setAttribute('aria-expanded', String(open))
  query('#nav').classList.toggle('open', open)
}

menu.addEventListener('click', () => setMenu(menu.getAttribute('aria-expanded') !== 'true'))
document.addEventListener('click', event => {
  if (!menu.contains(event.target)) setMenu(false)
})
document.addEventListener('keydown', event => {
  if (event.key === 'Escape' && menu.getAttribute('aria-expanded') === 'true') {
    setMenu(false)
    menu.focus()
  }
})
language.addEventListener('click', () => {
  translate(lang === 'zh' ? 'en' : 'zh')
  try { localStorage.setItem(preference, lang) } catch { /* Keep the in-page choice. */ }
  const url = new URL(location.href)
  if (url.searchParams.has('lang')) {
    url.searchParams.set('lang', lang)
    history.replaceState(null, '', url)
  }
})

for (const tab of tabs) tab.addEventListener('click', () => showPreview(tab.dataset.show))
preview.addEventListener('preview-select', event => showPreview(event.detail))
copyButton.addEventListener('click', async () => {
  clearTimeout(copyTimer)
  const example = query('#example')
  try {
    await navigator.clipboard.writeText(example.textContent)
    copyLabel.textContent = lang === 'zh' ? '已复制' : 'Copied'
  } catch {
    const range = document.createRange()
    range.selectNodeContents(example)
    const selection = window.getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
    copyLabel.textContent = lang === 'zh' ? '请手动复制' : 'Copy manually'
  }
  copyTimer = setTimeout(() => {
    copyLabel.textContent = lang === 'zh' ? '复制' : 'Copy'
  }, 2300)
})

translate(initialLanguage())
language.hidden = false
copyButton.hidden = false
document.documentElement.classList.add('ready')
