<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Database, Cable, History, Plus, RefreshCw, ShieldCheck, ArrowRight, CheckCircle2, X, CircleAlert,
  PlugZap, Trash2, Pencil, Search,
  LoaderCircle, Languages, ChevronDown
} from 'lucide-vue-next'
import { call, defaults, engineName, message } from './api'
import { formatDatabases } from './databases'
import { locale, preference, applyLanguage, t } from './i18n'
import BridgeArt from './BridgeArt.vue'
import ConnectionEditor from './ConnectionEditor.vue'
import ClientSetup from './ClientSetup.vue'
import ConfirmDialog from './ConfirmDialog.vue'
import ProjectLinks from './ProjectLinks.vue'
import logo from '../logo.svg'

const pages = computed(() => [
  { title: t('connections'), icon: Database, method: 'ListConnections', hint: t('connectionsHint') },
  { title: t('clients'), icon: Cable, method: 'Clients', hint: t('clientsHint') },
  { title: t('activity'), icon: History, method: 'ListActivity', hint: t('activityHint') }
])
const pageIndex = ref(0)
const page = computed(() => pages.value[pageIndex.value])
const items = ref([])
const editor = ref(null)
const action = ref(null)
const busy = ref('')
const error = ref('')
const modalError = ref('')
const note = ref('')
const search = ref('')
let timer
function databaseLabel(c) {
  return formatDatabases(c) || t('allDatabases')
}
const filtered = computed(() => {
  const key = search.value.trim().toLowerCase()
  if (!key) return items.value
  return items.value.filter(c => [
    c.name, c.host, c.ssh?.host || '', engineName(c.engine), c.database || t('allDatabases'), ...(c.additionalDatabases || [])
  ].some(value => value.toLowerCase().includes(key)))
})

function notify(text) {
  clearTimeout(timer)
  note.value = text
  timer = setTimeout(() => note.value = '', 3200)
}
async function refresh() {
  if (busy.value) return
  busy.value = 'load'
  error.value = ''
  try { items.value = await call(page.value.method) || [] }
  catch (err) { error.value = message(err) }
  finally { busy.value = '' }
}
function switchPage(i) {
  if (busy.value) return
  if (pageIndex.value !== i) {
    pageIndex.value = i
    items.value = []
    search.value = ''
    note.value = ''
  }
  refresh()
}
function edit(c) {
  editor.value = c
  note.value = ''
}
async function saved() {
  editor.value = null
  await refresh()
  notify(t('saved'))
}
function remove(c) {
  modalError.value = ''
  action.value = {
    title: t('confirmDelete', c.name),
    text: t('deleteHint'),
    method: 'DeleteConnection', args: [c.id], label: t('remove'), danger: true, result: t('removed'),
  }
}
function configure(c) {
  modalError.value = ''
  action.value = {
    title: t(c.configured ? 'confirmDisconnect' : 'confirmConnect', c.name),
    text: c.configured ? t('disconnectHint')
      : t('connectHint'),
    path: c.path, method: 'SetClient', args: [c.id, !c.configured], danger: c.configured,
    label: c.configured ? t('removeClient') : t('setupClient'), result: t('restart', c.name),
  }
}
async function apply() {
  const a = action.value
  busy.value = 'apply'
  modalError.value = ''
  try {
    await call(a.method, ...a.args)
    action.value = null
    notify(a.result)
  } catch (err) { modalError.value = message(err) }
  finally { busy.value = '' }
  if (!action.value) await refresh()
}
function copy(text, feedback) {
  return invoke('copy', () => call('CopyText', text), feedback)
}
async function invoke(id, fn, text) {
  busy.value = id
  error.value = ''
  note.value = ''
  try { await fn(); notify(text) }
  catch (err) { error.value = message(err) }
  finally { busy.value = '' }
}
function keypress(e) {
  if (editor.value || action.value || busy.value) return
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'n') {
    e.preventDefault()
    if (pageIndex.value !== 0) switchPage(0)
    edit(defaults())
  }
}
function time(at) {
  return new Date(at).toLocaleString(locale.value === 'zh' ? 'zh-CN' : 'en-US', { hour12: false, month:'2-digit', day:'2-digit',hour:'2-digit',minute:'2-digit',second:'2-digit' })
}
async function changeLanguage(event) {
  const select = event.target
  const requested = select.value
  busy.value = 'language'
  note.value = ''
  error.value = ''
  try {
    applyLanguage(await call('SetLanguage', requested))
  } catch (err) {
    select.value = preference.value
    error.value = message(err)
  } finally {
    busy.value = ''
  }
}

onMounted(() => { refresh(); window.addEventListener('keydown', keypress) })
onUnmounted(() => { clearTimeout(timer); window.removeEventListener('keydown', keypress) })
</script>

<template>
  <aside>
    <div class="brand"><img :src="logo" alt="" />DB Bridge</div>
    <nav>
      <button v-for="(p, i) in pages" :key="p.title" :aria-current="pageIndex === i ? 'page' : undefined"
        @click="switchPage(i)" :disabled="!!busy"><component :is="p.icon"/>{{ p.title }}</button>
    </nav>
    <div class="grow"/>
    <ProjectLinks/>
    <label class="language" :title="t('language')">
      <Languages aria-hidden="true"/>
      <select :aria-label="t('language')" :value="preference" :disabled="!!busy" @change="changeLanguage">
        <option value="auto">{{ t('automatic') }}</option>
        <option value="zh" lang="zh-CN">简体中文</option>
        <option value="en" lang="en">English</option>
      </select>
      <ChevronDown aria-hidden="true"/>
    </label>
    <div class="security"><ShieldCheck/><div><strong>{{ t('protected') }}</strong><p>{{ t('secureHint') }}</p></div></div>
  </aside>
  <main>
    <header class="page-head">
      <div><h1>{{ page.title }}</h1><p>{{ page.hint }}</p></div>
      <button class="icon refresh" :title="t('refresh')" :aria-label="t('refresh')" :disabled="!!busy" @click="refresh"><RefreshCw :class="{spin:busy==='load'}"/></button>
      <button v-if="pageIndex === 0 && items.length" class="primary" :disabled="!!busy" @click="edit(defaults())"><Plus/>{{ t('newConnection') }}</button>
    </header>
    <div v-if="error" class="error inline alert" role="alert"><CircleAlert/><span class="grow">{{ error }}</span>
      <button class="icon" :aria-label="t('dismiss')" @click="error = ''"><X/></button>
    </div>
    <div class="center" v-if="!items.length && busy === 'load'"><LoaderCircle class="spin"/></div>
    <div class="center" v-else-if="!items.length && error">
      <button class="plain" @click="refresh"><RefreshCw/>{{ t('reload') }}</button>
    </div>
    <template v-else-if="pageIndex === 0">
      <div v-if="!items.length" class="center welcome">
        <BridgeArt/>
        <h2>{{ t('welcome') }}</h2>
        <p>{{ t('welcomeHint') }}</p>
        <button class="primary" @click="edit(defaults())"><Plus/>{{ t('newConnection') }}</button>
        <button class="text-btn" @click="switchPage(1)">{{ t('setup') }} <ArrowRight/></button>
      </div>
      <template v-else>
        <div class="split toolbar">
          <label class="search"><Search/><input type="search" v-model="search" :placeholder="t('search')" /></label>
          <p class="hint">{{ t('total', items.length, items.filter(c=>c.enabled).length) }}</p>
        </div>
        <div class="scroll">
          <ul class="connections">
            <li v-for="c in filtered" :key="c.id">
              <div :class="['tile', c.engine]"><Database/></div>
              <div class="details">
                <div class="inline"><strong :title="c.name">{{ c.name }}</strong>
                  <span v-if="c.ssh" class="ssh-badge" :title="t('sshThrough', c.ssh.host, c.ssh.port)">SSH</span>
                  <span v-if="!c.tls" class="warn" :title="t('tlsOff')">{{ t('noTls') }}</span>
                </div>
                <p :title="c.host + ':' + c.port + ' / ' + databaseLabel(c)">{{ engineName(c.engine) }} · {{ c.host }}:{{ c.port }} / {{ databaseLabel(c) }}</p>
              </div>
              <span :class="['status',!c.enabled?'off':c.readOnly?'ok':'warn']"><i/>
                {{ !c.enabled ? t('disabled') : c.readOnly ? t('aiRead') : t('aiWrite') }}
              </span>
              <button class="icon" :title="t('test')" :aria-label="t('test') + ' ' + c.name" :disabled="!!busy"
                @click="invoke(c.id, () => call('TestConnection', c, '', ''), t('connected', c.name))">
                <LoaderCircle v-if="busy===c.id" class="spin"/><PlugZap v-else/>
              </button>
              <button class="icon" :title="t('edit')" :aria-label="t('edit') + ' ' + c.name" :disabled="!!busy" @click="edit(c)"><Pencil/></button>
              <button class="icon trash" :title="t('remove')" :aria-label="t('remove') + ' ' + c.name" :disabled="!!busy" @click="remove(c)"><Trash2/></button>
            </li>
          </ul>
          <p class="center no-results" v-if="!filtered.length">{{ t('noMatches') }}</p>
        </div>
      </template>
    </template>
    <ClientSetup v-else-if="pageIndex === 1" :clients="items" :busy="!!busy" @configure="configure" @copy="copy"/>
    <div v-else-if="!items.length" class="center">
      <History class="muted-icon"/><h2>{{ t('noActivity') }}</h2><p>{{ t('activityPrompt') }}</p>
    </div>
    <section v-else class="scroll">
      <table>
        <thead><tr><th>{{ t('when') }}</th><th>{{ t('connection') }}</th><th>{{ t('operation') }}</th><th>{{ t('result') }}</th><th>{{ t('rows') }}</th><th>{{ t('duration') }}</th></tr></thead>
        <tbody><tr v-for="(a, i) in items" :key="i">
          <td :title="a.at">{{ time(a.at) }}</td><td>{{ a.name }}</td><td :title="a.tool">{{ t(a.tool) }}</td>
          <td><span :class="['inline', a.success?'ok':'error']">{{ a.success?t('success'):t('failure') }}</span></td>
          <td>{{ a.rows }}</td><td>{{ a.durationMs }} ms</td>
        </tr></tbody>
      </table>
    </section>
    <div v-if="note" role="status" class="toast"><CheckCircle2/>{{ note }}</div>
  </main>
  <ConnectionEditor v-if="editor" :connection="editor" @close="editor=null" @saved="saved"/>
  <ConfirmDialog v-if="action" :action="action" :busy="!!busy" :error="modalError" @close="action=null" @apply="apply"/>
</template>
