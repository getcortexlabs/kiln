<script setup lang="ts">
import {
  IconCircleCheck, IconCircleX, IconClock, IconFlame, IconGauge,
  IconGitBranch, IconLayers, IconTrash,
} from '@getcortexlabs/mavis-web/icons'
import type { State } from '../lib/types'

defineProps<{ state: State }>()
const icons = {
  awaiting: IconGitBranch, scheduled: IconClock, throttled: IconGauge, enqueued: IconLayers,
  processing: IconFlame, succeeded: IconCircleCheck, failed: IconCircleX, deleted: IconTrash,
}
</script>

<template>
  <span class="sign" :class="'s-' + state" aria-hidden="true"><component :is="icons[state]" /></span>
</template>

<style scoped>
.sign { display: inline-grid; place-items: center; flex: none; color: color-mix(in srgb,var(--s) 82%, var(--ink)); }
.sign svg { width: 17px; height: 17px; transition: transform .32s cubic-bezier(.24,1.7,.56,1); }
a:hover .sign svg { transform: rotate(-12deg) scale(1.13); }
</style>
