import { computed, reactive, ref, watch } from 'vue'

// Keep the editable copy, candidate host key and secret separate. Only config
// belongs in the profile sent to the desktop service.
function copySSH({ host = '', port = 22, user = '', auth = 'key', keyPath = '', fingerprint = '' } = {}) {
  return { host, port, user, auth, keyPath, fingerprint }
}

export function useSSH(saved) {
  const original = saved ? copySSH(saved) : null
  const config = ref(saved ? copySSH(saved) : null)
  const secret = ref('')
  const candidate = ref('')
  const changed = computed(() => {
    if (!original || !config.value) return original !== config.value
    return Object.keys(original).some(key => original[key] !== config.value[key])
  })

  watch(config, () => { secret.value = '' }, { deep: true, flush: 'sync' })
  watch(() => config.value?.auth, () => {
    if (config.value) config.value.keyPath = ''
  }, { flush: 'sync' })

  let probeId = 0
  const endpoint = [() => config.value?.host, () => config.value?.port]
  watch(endpoint, () => {
    if (config.value) config.value.fingerprint = ''
  }, { flush: 'sync' })
  watch([...endpoint, () => config.value?.fingerprint], () => {
    probeId++
    candidate.value = ''
  }, { flush: 'sync' })

  async function probe(fetchFingerprint) {
    const id = ++probeId
    candidate.value = ''
    const { host, port } = config.value
    const result = await fetchFingerprint(host, port)
    if (id === probeId) candidate.value = result
  }

  function trust() {
    if (candidate.value) config.value.fingerprint = candidate.value
    candidate.value = ''
  }

  function toggle() {
    config.value = config.value ? null : copySSH()
  }

  return reactive({ config, secret, candidate, changed, toggle, probe, trust })
}
