<script setup lang="ts">
import Pot from './Pot.vue'
import type { State } from '../lib/types'

defineProps<{ title: string; text?: string; state?: State }>()
</script>

<template>
  <div class="empty">
    <div class="shelf" aria-hidden="true">
      <span v-for="i in 3" :key="i" :style="{ animationDelay: `${i * -0.9}s` }"><Pot :state="state ?? 'succeeded'" :seed="i + 1" :size="i === 2 ? 64 : 48" /></span>
      <i />
    </div>
    <h3>{{ title }}</h3>
    <p v-if="text">{{ text }}</p>
    <slot />
  </div>
</template>

<style scoped>
.empty {
  display: grid;
  justify-items: center;
  gap: 6px;
  padding: 56px 24px 60px;
  text-align: center;
}
.shelf {
  position: relative;
  display: flex;
  align-items: flex-end;
  gap: 12px;
  padding: 0 22px 8px;
  margin-bottom: 16px;
}
.shelf span {
  transform-origin: 50% 100%;
  animation: sway 3.4s ease-in-out infinite;
}
.shelf i {
  position: absolute;
  inset: auto 0 0;
  height: 8px;
  border-radius: 4px;
  background: var(--line-strong);
}
@keyframes sway {
  0%, 60%, 100% { transform: none; }
  70% { transform: rotate(6deg); }
  80% { transform: rotate(-4deg); }
  90% { transform: rotate(2deg); }
}
h3 {
  font-size: 20px;
  font-weight: 680;
  letter-spacing: -0.02em;
}
p {
  max-width: 46ch;
  color: var(--ink-2);
}
</style>
