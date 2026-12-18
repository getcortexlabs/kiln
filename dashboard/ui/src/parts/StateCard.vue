<script setup lang="ts">
import { motionValue, springValue } from '@rafaelaugusto/jolt/web/values'
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { countCap, num, short } from '../lib/format'
import { t } from '../lib/i18n'
import { calm, rt, vTilt } from '../lib/motion'
import { drip, hash } from '../lib/shapes'
import type { State } from '../lib/types'
import Num from './Num.vue'
import Pot from './Pot.vue'

const props = defineProps<{ state: State; value: number; capped?: boolean; note: string; alert?: boolean }>()

const glaze = useTemplateRef<SVGPathElement>('glaze')
const drop = useTemplateRef<HTMLElement>('drop')
const pot = useTemplateRef<HTMLElement>('pot')
const target = motionValue(rt, 0)
const pour = springValue(rt, target, { stiffness: 70, damping: 8 })
const seed = hash(props.state)

const draw = () => glaze.value?.setAttribute('d', drip(520, seed, 7 + pour.get() * 4, 4 + pour.get() * 20))
const level = (n: number) => (n ? Math.min(1, 0.35 + Math.log10(n + 1) / 7) : 0)

onMounted(() => {
  pour.subscribe(draw)
  draw()
  target.set(level(props.value))
})
onBeforeUnmount(() => {
  pour.dispose()
  target.dispose()
})

watch(
  () => props.value,
  (n, last) => {
    const base = level(n)
    if (n > last && !calm() && !document.hidden) {
      target.set(base + 0.5)
      setTimeout(() => !target.disposed && target.set(base), 260)
      if (drop.value) rt.animate(drop.value, { y: [0, 130], opacity: [1, 1, 0], scaleY: [0.6, 1.5, 1] }, { duration: 620, ease: 'easeIn' })
      if (pot.value) rt.animate(pot.value, { scale: [1, 1.14, 1], rotate: [0, -7, 5, 0] }, { duration: 460, ease: 'easeOut' })
    } else target.set(base)
  },
)

const text = (n: number) => (props.capped && n >= countCap ? `${num(countCap)}+` : short(n))
</script>

<template>
  <RouterLink v-tilt="6" :to="`/jobs/${state}`" class="state" :class="[`s-${state}`, { zero: !value, alert }]">
    <div class="face card">
      <svg class="glaze" width="520" height="60" aria-hidden="true"><path ref="glaze" /></svg>
      <i ref="drop" class="drop" aria-hidden="true" />
      <span ref="pot" class="pot"><Pot :state="state" :seed="seed % 5" :size="46" /></span>
      <b><Num :value="value" :format="text" /></b>
      <span class="name">{{ t(`state.${state}`) }}</span>
      <small>{{ note }}</small>
    </div>
  </RouterLink>
</template>

<style scoped>
.state {
  display: block;
}
.face {
  position: relative;
  overflow: hidden;
  display: grid;
  align-content: end;
  height: 178px;
  padding: 18px 20px;
}
.glaze {
  position: absolute;
  top: 0;
  left: 0;
  fill: var(--s);
}
.zero .glaze {
  opacity: 0.45;
}
.drop {
  position: absolute;
  top: 20px;
  left: 34%;
  width: 8px;
  height: 12px;
  border-radius: 50% 50% 50% 50% / 65% 65% 35% 35%;
  background: var(--s);
  opacity: 0;
}
.pot {
  position: absolute;
  right: 16px;
  bottom: 18px;
}
b {
  font: 740 38px/1.05 var(--display);
  letter-spacing: -0.045em;
}
.zero b {
  color: var(--ink-3);
}
.name {
  font: 630 15px/1.4 var(--display);
}
small {
  font-size: 12.5px;
  color: var(--ink-3);
}
.alert small {
  color: var(--danger-ink);
}
</style>
