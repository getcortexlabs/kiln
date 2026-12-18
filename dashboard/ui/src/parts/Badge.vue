<script setup lang="ts">
import { t } from '../lib/i18n'
import type { State } from '../lib/types'

defineProps<{ state: State; label?: string }>()
</script>

<template>
  <span class="badge" :class="`s-${state}`"><i :class="{ live: state === 'processing' }" />{{ label ?? t(`state.${state}`) }}</span>
</template>

<style scoped>
.badge {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 3px 11px 3px 9px;
  border-radius: 99px;
  background: color-mix(in srgb, var(--s) 13%, var(--panel));
  font-size: 12.5px;
  font-weight: 550;
  line-height: 1.5;
  white-space: nowrap;
}
i {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--s);
}
.live {
  animation: breathe 1.4s ease-in-out infinite;
}
@keyframes breathe {
  50% {
    box-shadow: 0 0 0 4px color-mix(in srgb, var(--s) 25%, transparent);
  }
}
</style>
