<script setup>
import { t } from './i18n'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { CheckCircle2, CircleAlert, LockKeyhole, PlugZap, X } from 'lucide-vue-next'
import { call, message } from './api'
import { formatDatabases, parseDatabases } from './databases'
import { useSSH } from './ssh'
import SSHSettings from './SSHSettings.vue'

const props = defineProps({ connection: Object })
const emit = defineEmits(['close', 'saved'])
const original = props.connection
const { ssh, ...fields } = original
const form = reactive(fields)
const tunnel = useSSH(ssh)
const databaseField = ref(null)
const databaseText = ref(formatDatabases(original))
const databases = computed(() => parseDatabases(databaseText.value))
const databaseHint = computed(() => {
  const { error, database, additionalDatabases } = databases.value
  if (error) return t(error)
  if (!database) return t('databaseBlank')
  return additionalDatabases.length ? t('databaseMany', additionalDatabases.length + 1) : t('databaseOne')
})
const dialog = ref(null)
const formEl = ref(null)
const password = ref('')
const pending = ref('')
const feedback = ref('')
const success = ref(false)
const consent = ref(false)
const needsPassword = computed(() => !original.id || tunnel.changed || (original.tls && !form.tls) ||
  ['engine', 'user', 'port', 'host'].some(k => form[k] !== original[k]))
const writeAccess = computed(() => form.enabled && !form.readOnly)
watch(() => tunnel.config, () => {
  password.value = ''
  feedback.value = ''
  consent.value = false
}, { deep: true, flush: 'sync' })
function sshPending(action) {
  if (action) {
    feedback.value = ''
    success.value = false
  }
  pending.value = action
}
function engineChanged() {
  if ([3306, 5432].includes(form.port)) form.port = form.engine === 'mysql' ? 3306 : 5432
}
function close() {
  if (pending.value) return
  password.value = ''
  tunnel.secret = ''
  dialog.value.close()
  emit('close')
}

async function run(action) {
  if (pending.value) return
  feedback.value = ''
  success.value = false
  const invalid = formEl.value.querySelector('input:invalid')
  if (invalid) {
    invalid.focus()
    feedback.value = invalid.type === 'number'
      ? t('range', invalid.min, invalid.max)
      : t(invalid.id === 'ssh-fingerprint' ? 'sshManual' : 'required')
    return
  }
  if (!form.name || !form.host || !form.user || (tunnel.config && (!tunnel.config.host || !tunnel.config.user))) {
    feedback.value = t('blank')
    return
  }
  if (databases.value.error) {
    databaseField.value.focus()
    return
  }
  if (writeAccess.value && action === 'save' && !consent.value) {
    feedback.value = t('mustConfirm')
    return
  }
  const connection = { ...form, ...databases.value, ssh: tunnel.config ? { ...tunnel.config } : null }
  pending.value = action
  try {
    if (action === 'test') {
      await call('TestConnection', connection, password.value, tunnel.secret)
      success.value = true
      feedback.value = t('tested')
    } else {
      await call('SaveConnection', connection, password.value, tunnel.secret)
      password.value = ''
      tunnel.secret = ''
      dialog.value.close()
      emit('saved')
    }
  } catch (err) {
    feedback.value = message(err)
  } finally { pending.value = '' }
}
onMounted(() => dialog.value.showModal())
</script>

<template>
  <dialog ref="dialog" aria-labelledby="edit-title" @cancel.prevent="close">
    <form ref="formEl" novalidate autocomplete="off" @submit.prevent="run('save')" @input="feedback = ''">
      <header class="dialog-head">
        <h2 id="edit-title">{{ original.id ? t('edit') : t('newConnection') }}</h2>
        <button type="button" class="icon" :title="t('close')" :aria-label="t('close')" :disabled="!!pending" @click="close"><X /></button>
      </header>
      <fieldset :disabled="!!pending">
        <div class="form-row">
          <label>{{ t('name') }}<input v-model.trim="form.name" :placeholder="t('sampleName')" required autofocus maxlength="64" /></label>
          <label>{{ t('engine') }}
            <select v-model="form.engine" @change="engineChanged">
              <option value="mysql">MySQL</option><option value="postgres">PostgreSQL</option>
            </select>
          </label>
        </div>
        <SSHSettings :tunnel="tunnel" :pending="pending" :editing="!!original.id"
          @pending="sshPending" @error="feedback = $event" />
        <p v-if="tunnel.config" class="hint">{{ t('sshTarget') }}</p>
        <div class="form-row host">
          <label>{{ t(tunnel.config ? 'databaseHost' : 'host') }}<input v-model.trim="form.host" required :placeholder="t('hostname')" spellcheck="false" /></label>
          <label>{{ t('port') }}<input v-model.number="form.port" type="number" required min="1" max="65535" /></label>
        </div>
        <div class="database-field">
          <label for="database-names" class="split">
            {{ t('database') }}<span class="hint">{{ t('databaseFormat') }}</span>
          </label>
          <input id="database-names" ref="databaseField" v-model="databaseText" @input="consent = false" :placeholder="t('databaseExample')"
            :aria-invalid="!!databases.error" aria-describedby="database-hint" spellcheck="false" />
          <p id="database-hint" class="hint" :class="{error: databases.error}">{{ databaseHint }}</p>
        </div>
        <div class="form-row">
          <label>{{ t(tunnel.config ? 'userHint' : 'user') }}<input v-model.trim="form.user" required :placeholder="t('userHint')" spellcheck="false" /></label>
          <label>{{ t(tunnel.config ? 'passwordHint' : 'password') }}<input v-model="password" type="password" autocomplete="new-password" :required="needsPassword"
            :placeholder="needsPassword ? (original.id ? t('reenter') : t('passwordHint')) : t('keep')" /></label>
        </div>
        <div class="split">
          <p class="hint inline"><LockKeyhole />{{ t('credentialHint') }}</p>
          <label class="inline"><input type="checkbox" v-model="form.tls" />{{ t('tls') }}</label>
        </div>
        <p v-if="!form.tls" class="warning">{{ t('tlsWarning') }}</p>
        <div class="separator"></div>
        <div class="split">
          <div>
            <strong>{{ t('allow') }}</strong>
            <p class="hint">{{ t('allowHint') }}</p>
          </div>
          <button type="button" class="switch" role="switch" :aria-checked="form.enabled" :aria-label="t('allow')"
            @click="form.enabled = !form.enabled; feedback = ''; consent = false"><span/></button>
        </div>
        <div class="form-row limits">
          <label>{{ t('access') }}<select v-model="form.readOnly" @change="consent = false">
            <option :value="true">{{ t('read') }}</option><option :value="false">{{ t('write') }}</option>
          </select></label>
          <label>{{ t('maxRows') }}<input v-model.number="form.maxRows" type="number" min="1" max="5000" required /></label>
          <label>{{ t('timeout') }}<input v-model.number="form.timeout" type="number" min="1" max="120" required /></label>
        </div>
        <label v-if="writeAccess" class="warning inline"><input type="checkbox" v-model="consent" />
          {{ t('consent') }}
        </label>
        <p v-else class="hint">{{ t('prod') }}</p>
      </fieldset>
      <p v-if="feedback" :class="['inline', 'feedback', success?'ok':'error']" role="status">
        <component :is="success ? CheckCircle2 : CircleAlert"/>{{ feedback }}
      </p>
      <footer>
        <button type="button" class="plain" :disabled="!!pending" @click="run('test')"><PlugZap/>
          {{ pending === 'test' ? t('testing') : t('test') }}
        </button>
        <div class="grow"></div>
        <button type="button" class="plain" :disabled="!!pending" @click="close">{{ t('cancel') }}</button>
        <button class="primary" :disabled="!!pending">{{ pending === 'save' ? t('saving') : t('save') }}</button>
      </footer>
    </form>
  </dialog>
</template>
