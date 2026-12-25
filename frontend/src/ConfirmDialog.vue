<script setup>
import { t } from './i18n'
import { ref, onMounted } from 'vue'
const props = defineProps({ action: Object, busy: Boolean, error: String })
const emit = defineEmits(['close', 'apply'])
const dialog = ref(null)
onMounted(() => dialog.value.showModal())
</script>
<template>
  <dialog class="confirm" ref="dialog" aria-labelledby="confirm-title" @cancel.prevent="!props.busy && emit('close')">
    <header class="dialog-head"><h2 id="confirm-title">{{ action.title }}</h2></header>
    <section class="confirm-text">
      <p>{{ action.text }}</p>
      <pre v-if="action.path">{{ action.path }}</pre>
      <p class="error" role="alert" v-if="error">{{ error }}</p>
    </section>
    <footer>
      <button class="plain" :disabled="busy" autofocus @click="emit('close')">{{ t('cancel') }}</button>
      <button :class="action.danger ? 'danger' : 'primary'" :disabled="busy" @click="emit('apply')">
        {{ busy ? t('working') : action.label }}
      </button>
    </footer>
  </dialog>
</template>
