<script setup>
import { ref, computed, watch } from 'vue'
import { CheckCircle2, ChevronDown, CodeXml, Copy, FileCode, LockKeyhole,
  LoaderCircle, Monitor, PlugZap, Terminal } from 'lucide-vue-next'
import { t, locale } from './i18n'
import { call, message } from './api'

const props = defineProps({ clients: Array, busy: Boolean })
const emit = defineEmits(['configure', 'copy'])
const icons = { codex: Terminal, claude: Monitor, cursor: CodeXml, qwen: FileCode }
const managed = computed(() => props.clients.filter(client => client.path))
const manual = computed(() => props.clients.filter(client => !client.path))
const selected = ref('doubao')
const current = computed(() => manual.value.find(c => c.id === selected.value) || manual.value[0])
const expanded = ref('')
const showSnippet = ref(false)
const checking = ref(false)
const toolCount = ref(null)
const testError = ref('')
const format = computed(() => current.value?.id === 'deepseek' ? 'YAML' : 'JSON')
const fields = computed(() => [
  ['serverName', 'db_bridge'],
  ['command', current.value?.command],
  ['argument', '--mcp'],
].filter(([, value]) => value))

function selectGuide(id) {
  selected.value = id
  showSnippet.value = false
}
async function testMCP() {
  if (checking.value || props.busy) return
  checking.value = true
  toolCount.value = null
  testError.value = ''
  try { toolCount.value = await call('TestMCP') }
  catch (err) { testError.value = message(err) }
  finally { checking.value = false }
}
watch(locale, () => { testError.value = '' })
</script>

<template>
  <section class="scroll client-list">
    <div class="split local-check">
      <div role="status">
        <strong v-if="toolCount !== null" class="inline ok"><CheckCircle2/>{{ t('mcpReady', toolCount) }}</strong>
        <p v-if="testError" class="error">{{ testError }}</p>
        <p>{{ t('mcpTestHint') }}</p>
      </div>
      <button type="button" class="plain" :disabled="checking || busy" @click="testMCP">
        <LoaderCircle v-if="checking" class="spin"/><PlugZap v-else/>
        {{ checking ? t('testing') : t('mcpTest') }}
      </button>
    </div>
    <template v-if="current">
      <h2>{{ t('manualSetup') }}</h2>
      <article class="guide">
        <div class="choices" role="group" :aria-label="t('chooseClient')">
          <button v-for="client in manual" :key="client.id" :aria-pressed="current.id === client.id"
            @click="selectGuide(client.id)">{{ t(client.id) }}</button>
        </div>
        <div class="instructions">
          <p>{{ t(current.id + 'Guide') }}</p>
          <dl>
            <div v-for="[field, text] in fields" :key="field">
              <dt>{{ t(field) }}</dt>
              <dd><code>{{ text }}</code>
                <button class="icon" :title="t('copyField', t(field))" :aria-label="t('copyField', t(field))"
                  :disabled="busy" @click="emit('copy', text, t('fieldCopied', t(field)))"><Copy/></button>
              </dd>
            </div>
          </dl>
          <div class="split">
            <button class="text-btn" :aria-expanded="showSnippet" @click="showSnippet = !showSnippet">
              {{ t(showSnippet ? 'hideSnippet' : 'showSnippet', format) }}<ChevronDown :class="{flipped:showSnippet}"/>
            </button>
            <button class="plain" :disabled="busy" @click="emit('copy', current.config, t('copied'))">
              <Copy/>{{ t('copyFormat', format) }}
            </button>
          </div>
          <div v-if="showSnippet">
            <p class="hint">{{ t(format === 'YAML' ? 'yamlHelp' : 'jsonHelp') }}</p>
            <p v-if="format === 'YAML'" class="hint">{{ t('yamlLocation') }}</p>
            <pre>{{ current.config }}</pre>
          </div>
          <p v-else-if="format === 'YAML'" class="hint">{{ t('yamlHelp') }}</p>
          <p class="verification">{{ t(current.id === 'deepseek' ? 'verifyHarness' : 'verifyClient') }}</p>
        </div>
      </article>
    </template>
    <h2 v-if="managed.length">{{ t('automaticSetup') }}</h2>
    <article v-for="client in managed" :key="client.id">
      <div class="client-title">
        <div class="tile"><component :is="icons[client.id] || FileCode"/></div>
        <div class="details">
          <strong>{{ client.name }}</strong>
          <p :class="{ok:client.configured, warn:client.conflict}">{{ client.conflict ? t('conflict') : client.configured ? t('configured') : t('unconfigured') }}</p>
        </div>
        <button class="text-btn" :aria-expanded="expanded === client.id" @click="expanded = expanded === client.id ? '' : client.id">
          {{ expanded === client.id ? t('collapse') : t('view') }}<ChevronDown :class="{flipped:expanded === client.id}"/>
        </button>
        <button class="plain" :disabled="busy || client.conflict" @click="emit('configure',client)">
          {{ client.configured ? t('disconnect') : t('install') }}
        </button>
      </div>
      <div v-if="expanded === client.id" class="config">
        <p class="hint">{{ client.path }}</p>
        <pre>{{ client.config }}</pre>
        <button class="text-btn" :disabled="busy" @click="emit('copy', client.config, t('copied'))"><Copy/>{{ t('copy') }}</button>
      </div>
    </article>
    <p class="hint inline"><LockKeyhole/>{{ t('trusted') }}</p>
  </section>
</template>

<style scoped>
.local-check { padding:0 1px 15px; gap:18px }
.local-check p { font-size:12px }
.local-check strong { font-size:13px; margin-bottom:3px }
h2 { font-size:15px; margin:3px 0 10px }
.guide + h2 { margin-top:22px }
.choices { display:grid; grid-template-columns:repeat(4,1fr); padding:4px; border-radius:11px 11px 0 0; background:var(--side); gap:4px; border-bottom:1px solid var(--line) }
.choices button { padding:0 5px; font-size:13px; color:var(--muted) }
.choices button[aria-pressed=true] { background:var(--tint); color:var(--brand); font-weight:600 }
.instructions { padding:13px 17px; display:grid; gap:10px }
.instructions > p:first-child { color:var(--text) }
.instructions .hint { overflow-wrap:anywhere }
.instructions p,.instructions code { user-select:text; -webkit-user-select:text }
.instructions .text-btn { padding-left:0 }
.instructions pre { margin:6px 0 0 }
.instructions > .hint { margin-top:-4px }
.verification { border-top:1px solid var(--line); padding-top:9px; font-size:12px }
dl { background:var(--side); border-radius:8px; margin:0; padding:0 6px 0 13px }
dl div { display:flex; gap:8px; align-items:center; min-width:0 }
dl div+div { border-top:1px solid var(--line) }
dt { min-width:92px; color:var(--muted); font-size:12px }
dd { margin:0; display:flex; align-items:center; justify-content:space-between; gap:8px; min-width:0; flex:1 }
code { font:12px/1.5 ui-monospace,Consolas,monospace; overflow-wrap:anywhere; padding:5px 0 }
.icon .lucide { width:15px; height:15px }
.client-title { padding-block:11px }
@media(max-width:910px) {
  .choices button { font-size:12px }
  dt { min-width:80px }
}
</style>
