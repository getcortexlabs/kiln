<script setup lang="ts">
import { IconCheck, IconCopy } from '@getcortexlabs/mavis-web/icons'
import { computed, onBeforeUnmount, ref } from 'vue'
import { t } from '../lib/i18n'
import { vPress } from '../lib/motion'
import { say } from '../lib/ui'
import { Exact } from '../lib/api'

const props = defineProps<{ value: unknown }>()
const text = computed(() => pretty(props.value))
const copied = ref(false)
let reset = 0
async function copy() {
  try {
    await navigator.clipboard.writeText(text.value)
    copied.value = true
    clearTimeout(reset)
    reset = window.setTimeout(() => copied.value = false, 1800)
  } catch {
    say(t('code.failed'), 'error')
  }
}
onBeforeUnmount(() => clearTimeout(reset))

function pretty(value: unknown, depth = 0): string {
  if (value instanceof Exact) return value.source
  if (!value || typeof value !== 'object') return JSON.stringify(value)
  const array = Array.isArray(value)
  const pad = '  '.repeat(depth)
  const entries = Object.entries(value).map(([k,v]) =>
    pad + '  ' + (array ? '' : JSON.stringify(k) + ': ') + pretty(v, depth + 1))
  const body = entries.length ? '\n' + entries.join(',\n') + '\n' + pad : ''
  return array ? '[' + body + ']' : '{' + body + '}'
}
</script>

<template>
  <div class="json">
    <pre tabindex="0">{{ text }}</pre>
    <button v-press type="button" :class="{ copied }" :title="t(copied ? 'code.copied' : 'code.copy')" :aria-label="t(copied ? 'code.copied' : 'code.copy')" @click="copy">
      <IconCheck v-if="copied" /><IconCopy v-else />
    </button>
  </div>
</template>

<style scoped>
.json { position: relative; }
pre { padding-right: 52px; }
button {
  position: absolute; top: 8px; right: 9px; display: grid; place-items: center;
  width: 32px; height: 32px; background: #ffffff10; color: #cdd8ee; border-radius: 9px;
}
button:hover { background: #ffffff24; }
button.copied { color: #6bf1cb; }
svg { width: 16px; height: 16px; }
</style>
