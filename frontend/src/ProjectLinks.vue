<script setup>
import { ref } from 'vue'
import { ArrowUpRight, BookOpen, Bug } from 'lucide-vue-next'
import { call } from './api'
import { t } from './i18n'

const links = [
  { page: 'details', label: 'projectDetails', hint: 'projectDetailsHint', icon: BookOpen },
  { page: 'issue', label: 'reportIssue', hint: 'reportIssueHint', icon: Bug },
]
const opening = ref(false)
const failed = ref(false)

async function openPage(page) {
  if (opening.value) return
  opening.value = true
  failed.value = false
  try {
    await call('OpenProjectPage', page)
  } catch {
    // Keep any original connection error visible while the user reports it.
    failed.value = true
  } finally {
    opening.value = false
  }
}
</script>

<template>
  <div class="project-links" role="group" aria-label="GitHub">
    <button v-for="link in links" :key="link.page" type="button" :title="t(link.hint)"
      :disabled="opening" @click="openPage(link.page)">
      <component :is="link.icon" aria-hidden="true"/>
      {{ t(link.label) }}
      <ArrowUpRight class="external" aria-hidden="true"/>
    </button>
    <p v-if="failed" class="error" role="alert">{{ t('projectOpenFailed') }}</p>
  </div>
</template>

<style scoped>
.project-links { display:grid; gap:2px; margin:12px 0 9px; flex-shrink:0 }
button { justify-content:flex-start; padding:0 8px; gap:8px; height:34px }
button:hover:not(:disabled) { color:var(--brand); background:var(--tint) }
.external { margin-left:auto; width:14px; height:14px; color:var(--muted) }
button:hover .external,button:focus-visible .external { color:inherit }
p { padding:2px 8px; font-size:12px }
</style>
