<script setup>
import { computed, nextTick, ref } from 'vue'
import { call, message } from './api'
import { t } from './i18n'

const props = defineProps({ tunnel: Object, pending: String, editing: Boolean })
const emit = defineEmits(['pending', 'error'])
const ssh = computed(() => props.tunnel.config)
const canProbe = computed(() => ssh.value.host && Number.isInteger(ssh.value.port) && ssh.value.port > 0 && ssh.value.port <= 65535)
const review = ref(null)

async function request(action) {
  if (props.pending) return
  emit('pending', action)
  try {
    if (action === 'probe') {
      await props.tunnel.probe((host, port) => call('SSHHostFingerprint', host, port))
      await nextTick()
      review.value?.scrollIntoView?.({ block: 'nearest' })
    } else {
      const path = await call('ChooseSSHKey')
      if (path) ssh.value.keyPath = path
    }
  } catch (err) {
    emit('error', message(err))
  } finally {
    emit('pending', '')
  }
}
</script>

<template>
  <section class="ssh-settings">
    <div class="split">
      <strong>{{ t('sshTunnel') }}</strong>
      <button type="button" class="switch" role="switch" :aria-label="t('sshTunnel')" :aria-checked="!!ssh"
        @click="tunnel.toggle"><span/></button>
    </div>
    <template v-if="ssh">
      <div class="form-row host">
        <label>{{ t('sshHost') }}<input v-model.trim="ssh.host" :placeholder="t('hostname')" required spellcheck="false" /></label>
        <label>{{ t('sshPort') }}<input v-model.number="ssh.port" type="number" required min="1" max="65535" /></label>
      </div>
      <div class="inline">
        <label class="grow">{{ t('sshFingerprint') }}
          <input id="ssh-fingerprint" v-model.trim="ssh.fingerprint" required spellcheck="false" placeholder="SHA256:…"
            aria-describedby="ssh-verify" />
        </label>
        <button type="button" class="plain" :disabled="!canProbe" @click="request('probe')">
          {{ t(pending === 'probe' ? 'working' : 'sshProbe') }}
        </button>
      </div>
      <div v-if="tunnel.candidate" ref="review" class="review" role="status">
        <code>{{ tunnel.candidate }}</code>
        <p id="ssh-verify" class="warning">{{ t(ssh.fingerprint && ssh.fingerprint !== tunnel.candidate ? 'sshMismatch' : 'sshVerify') }}</p>
        <div class="inline">
          <button type="button" class="primary" @click="tunnel.trust">{{ t('sshTrust') }}</button>
          <button type="button" class="plain" @click="tunnel.candidate = ''">{{ t('cancel') }}</button>
        </div>
      </div>
      <p v-else id="ssh-verify" class="hint">{{ t('sshManual') }}</p>
      <div class="form-row">
        <label>{{ t('sshUser') }}<input v-model.trim="ssh.user" required spellcheck="false" /></label>
        <label>{{ t('sshAuth') }}
          <select v-model="ssh.auth">
            <option value="key">{{ t('sshKey') }}</option>
            <option value="password">{{ t('password') }}</option>
          </select>
        </label>
      </div>
      <div v-if="ssh.auth === 'key'" class="inline">
        <label class="grow">{{ t('sshKeyPath') }}
          <input v-model="ssh.keyPath" required spellcheck="false" :placeholder="t('sshPathHint')" />
        </label>
        <button type="button" class="plain" @click="request('chooseKey')">
          {{ t(pending === 'chooseKey' ? 'working' : 'sshChoose') }}
        </button>
      </div>
      <label v-if="ssh.auth === 'key'">{{ t('sshPassphrase') }}
        <input v-model="tunnel.secret" type="password" autocomplete="new-password"
          :placeholder="t(tunnel.changed ? 'sshEncrypted' : 'sshKeep')" />
      </label>
      <label v-else>{{ t('sshPassword') }}
        <input v-model="tunnel.secret" type="password" autocomplete="new-password" :required="tunnel.changed"
          :placeholder="t(tunnel.changed ? 'sshPassword' : 'keep')" />
      </label>
    </template>
    <p v-if="editing && tunnel.changed" class="warning">{{ t(ssh ? 'sshReenter' : 'directReenter') }}</p>
  </section>
</template>

<style scoped>
.ssh-settings { display:flex; flex-direction:column; gap:10px; background:var(--side); border-radius:10px; padding:10px 13px }
.ssh-settings .inline { align-items:flex-end }
.ssh-settings .hint { margin-top:-6px }
.review { display:grid; gap:7px; padding:10px; border:1px solid var(--line); border-radius:8px; background:var(--panel) }
.review code { font-size:12px; user-select:text; -webkit-user-select:text; overflow-wrap:anywhere }
</style>
