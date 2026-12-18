<script setup lang="ts">
import { MAvatar, MSheet } from '@getcortexlabs/mavis-web'
import { IconMenu, IconLanguages, IconLock, IconMonitor, IconMoon, IconSearch, IconSun } from '@getcortexlabs/mavis-web/icons'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { boot } from './lib/boot'
import { short } from './lib/format'
import { speak, t } from './lib/i18n'
import { calm, rt, vPress } from './lib/motion'
import { nav } from './lib/nav'
import { connected, overview } from './lib/overview'
import { appearance } from './lib/theme'
import { palette } from './lib/ui'

const route = useRoute()
const menu = ref(false)
const list = useTemplateRef<HTMLElement>('list')
const coal = useTemplateRef<HTMLElement>('coal')
const ready = ref(false)

const active = computed(() => nav.findIndex((n) => n.name === route.name || (n.also && n.also === route.name)))
const badges = computed<Record<string, { n: number; hot: boolean }>>(() => {
  const c = overview.value?.counts
  return { jobs: { n: c?.failed ?? 0, hot: true }, retries: { n: c?.retries ?? 0, hot: false } }
})

let at: { x: number; y: number } | undefined

function place(animate: boolean) {
  if (active.value < 0) return
  const item = list.value?.children[active.value + 1] as HTMLElement | undefined
  const el = coal.value
  if (!item?.offsetWidth || !el) return
  const to = { x: item.offsetLeft, y: item.offsetTop }
  el.style.width = `${item.offsetWidth}px`
  el.style.height = `${item.offsetHeight}px`
  rt.refresh(el)
  if (!animate || !at || calm()) {
    rt.set(el, to)
  } else {
    const far = Math.abs(to.y - at.y) + Math.abs(to.x - at.x)
    const stretch = 1 + Math.min(0.5, far / 500)
    const tall = Math.abs(to.y - at.y) > Math.abs(to.x - at.x)
    rt.animate(el, to, { type: 'spring', bounce: 0.28, duration: 460 })
    rt.animate(el, tall ? { scaleY: [1, stretch, 1], scaleX: [1, 0.9, 1] } : { scaleX: [1, stretch, 1], scaleY: [1, 0.9, 1] }, { duration: 420, ease: 'easeInOut' })
    const icon = item.querySelector<HTMLElement>('.icon')
    if (icon) rt.animate(icon, { rotate: [0, -14, 10, 0], scale: [1, 1.25, 1] }, { duration: 460, ease: 'easeOut' })
  }
  at = to
  ready.value = true
}

watch(active, () => nextTick(() => place(true)))
const measure = new ResizeObserver(() => place(false))
onMounted(() => measure.observe(list.value!))
onBeforeUnmount(() => measure.disconnect())

const looks = ['system', 'light', 'dark'] as const
const look = computed(() => ({ system: IconMonitor, light: IconSun, dark: IconMoon })[appearance.value])

function nextLook(e: MouseEvent) {
  appearance.value = looks[(looks.indexOf(appearance.value) + 1) % looks.length]
  const icon = (e.currentTarget as HTMLElement).querySelector<HTMLElement>('.icon')
  if (icon && !calm()) rt.animate(icon, { rotate: [-120, 0], scale: [0.4, 1] }, 'bouncy')
}

const mac = /Mac|iPhone|iPad/.test(navigator.userAgent)
</script>

<template>
  <aside class="dock">
    <RouterLink to="/" class="brand" :aria-label="boot.title">
      <img src="./assets/icon.svg" alt="" />
      <b class="clip">{{ boot.title }}</b>
    </RouterLink>
    <nav ref="list" :aria-label="t('nav.label')">
      <span ref="coal" class="coal" :class="{ ready: ready && active >= 0 }" aria-hidden="true" />
      <RouterLink v-for="(n, i) in nav" :key="n.name" :to="n.to" class="item" :class="{ on: i === active, split: i === 4 }"
        :aria-current="i === active ? 'page' : undefined" :aria-label="t(n.label)" :title="t(n.label)">
        <span class="icon"><component :is="n.glyph" /></span>
        <span class="label">{{ t(n.label) }}</span>
        <span v-if="badges[n.name]?.n" class="count num" :class="{ hot: badges[n.name].hot }">{{ short(badges[n.name].n) }}</span>
      </RouterLink>
    </nav>
    <div v-if="boot.actor || !boot.write" class="foot">
      <MAvatar v-if="boot.actor" :name="boot.actor" :accessibility-label="t('actor',{ name: boot.actor })" />
      <div class="label clip">
        <b>{{ boot.actor }}</b>
        <span v-if="!boot.write" :title="t('readonly.hint')">{{ t('readonly') }}</span>
      </div>
    </div>
  </aside>
  <header class="bar">
    <button v-press type="button" class="tool mobile" :aria-label="t('nav.label')" @click="menu = true"><IconMenu /></button>
    <div class="title clip">{{ t(String(route.meta.title ?? 'nav.overview')) }}</div>
    <span class="live" :class="{ lost: !connected }" role="status"><i />{{ t(connected ? 'live' : 'live.lost') }}</span>
    <button v-press class="find" type="button" :aria-label="t('palette')" @click="palette = true">
      <IconSearch /><span>{{ t('palette.open') }}</span><kbd>{{ mac ? '⌘' : 'Ctrl ' }}K</kbd>
    </button>
    <IconLock v-if="!boot.write" class="lock" :aria-label="t('readonly')" />
    <label class="tool lang" :title="t('lang.label')">
      <IconLanguages />
      <select :value="boot.lang" :aria-label="t('lang.label')" @change="speak(($event.target as HTMLSelectElement).value)">
        <option v-for="l in boot.langs" :key="l.tag" :value="l.tag">{{ l.name }}</option>
      </select>
    </label>
    <button v-press type="button" class="tool" :title="`${t('theme')}: ${t(`theme.${appearance}`)}`" :aria-label="`${t('theme')}: ${t(`theme.${appearance}`)}`" @click="nextLook">
      <span class="icon"><component :is="look" /></span>
    </button>
  </header>
  <MSheet v-model:open="menu" :title="boot.title" :close-label="t('close')" align="stretch">
    <RouterLink v-for="(n,i) in nav" :key="n.name" :to="n.to" class="item" :class="{ on: active === i }" @click="menu = false">
      <component :is="n.glyph" />{{ t(n.label) }}
      <span v-if="badges[n.name]?.n" class="count num" :class="{hot: badges[n.name].hot}">{{ short(badges[n.name].n) }}</span>
    </RouterLink>
  </MSheet>
</template>

<style scoped>
.dock {
  position: fixed; inset: 0 auto 0 0;
  z-index: 20; width: 230px;
  display: flex; flex-direction: column;
  padding: 0 17px 18px;
  border-right: 1px solid var(--line);
  background: var(--panel);
  overflow-y: auto;
}
.brand {
  display: flex; align-items: center; gap: 8px;
  min-height: var(--bar-height); padding-inline: 10px;
  font: 800 34px/1 var(--display); letter-spacing: -.06em;
}
.brand img { width: 39px; transition: rotate .3s; }
.brand:hover img { rotate: -12deg; }
nav { position: relative; display: grid; gap: 4px; margin-bottom: 28px; }
.coal {
  position: absolute; top: 0; left: 0; border-radius: 14px;
  background: var(--ember-soft); opacity: 0;
}
.coal.ready { opacity: 1; }
.item {
  position: relative; display: flex; align-items: center; gap: 13px;
  height: 46px; padding-inline: 14px; border-radius: 14px;
  color: var(--ink-2); font: 590 16px/1.2 var(--display); letter-spacing: -.015em;
}
.split { margin-top: 28px; }
.split:before { content: ''; position: absolute; top: -17px; inset-inline: 11px; height: 1px; background: var(--line); }
.item:not(.on):hover { color: var(--ink); background: var(--raised); }
.item.on { color: var(--ember-ink); font-weight: 740; }
.icon { display: grid; }
.item svg, .tool svg { width: 20px; height: 20px; }
.count {
  margin-left: auto; min-width: 22px; padding: 0 7px;
  border-radius: 8px; background: var(--raised); color: var(--ink-2);
  font: 650 12px/21px var(--body); text-align: center;
}
.count.hot { background: var(--danger-soft); color: var(--danger-ink); }
.foot {
  margin-top: auto; display: flex; align-items: center; gap: 12px;
  border-top: 1px solid var(--line); padding: 20px 9px 4px;
}
.foot b { font: 690 16px/1.3 var(--display); }
.foot span { display: block; font-size: 12px; color: var(--ink-3); }
.bar {
  position: absolute; top: 0; width: 100%; max-width: 1610px; align-self: center;
  display: flex; align-items: center; gap: 10px;
  height: var(--bar-height); padding-inline: calc(230px + 3vw) 3vw;
}
.title { font: 750 31px/1.2 var(--display); letter-spacing: -.045em; }
.live {
  display: flex; align-items: center; gap: 7px; margin-left: 5px; padding: 4px 11px;
  color: var(--ok-ink); background: color-mix(in srgb,var(--succeeded) 10%,transparent);
  border-radius: 99px; font: 600 12px/1.5 var(--body);
}
.live i {
  width: 7px; height: 7px; border-radius: 50%; background: var(--succeeded);
  animation: pulse 2.5s ease-out infinite;
}
.live.lost { color: var(--danger-ink); background: var(--danger-soft); }
.live.lost i { background: currentColor; animation: none; }
@keyframes pulse {
  from { box-shadow: 0 0 0 0 color-mix(in srgb, var(--succeeded) 45%, transparent); }
  70%, to { box-shadow: 0 0 0 5px transparent; }
}
.find, .tool {
  position: relative; display: flex; align-items: center; justify-content: center;
  width: 40px; height: 40px; border: 1px solid var(--line);
  border-radius: 50%; background: var(--panel); color: var(--ink-2);
}
.find { margin-left: auto; width: 226px; border-radius: 99px; gap: 9px; padding: 0 9px 0 14px; color: var(--ink-3); }
.find:hover, .tool:hover { color: var(--ink); border-color: var(--line-strong); }
.find svg, .lock { width: 17px; height: 17px; flex: none; }
kbd { margin-left: auto; padding: 1px 8px; border-radius: 8px; background: var(--raised); font: 600 12px/1.8 var(--body); }
.lang select { position: absolute; inset: 0; width: 100%; opacity: 0; cursor: pointer; }
.lang:focus-within { outline: 2px solid var(--ember); }
.mobile { display: none; }
@media (max-width: 1100px) {
  .dock { width: 84px; padding-inline: 14px; }
  .brand, .foot, nav .item { padding-inline: 0; justify-content: center; }
  .brand b, .label { display: none; }
  .dock .count { position: absolute; top: -3px; right: -5px; font-size: 10px; line-height: 16px; }
  .bar { padding-left: 112px; }
}
@media (max-width: 720px) {
  .bar { position: fixed; background: var(--bg); z-index: 10; height: 74px; padding-inline: 14px; gap: 6px; }
  .title { font-size: clamp(18px, 5.5vw, 25px); }
  .dock, .find span, kbd { display: none; }
  .mobile { display: flex; }
  .live { font-size: 11px; padding: 3px 7px; margin: 0; }
  .tool, .find { flex: none; width: 36px; height: 36px; padding: 0; }
  .item.on { background: var(--ember-soft); }
}
@media (max-width: 410px) {
  .live { font-size: 0; padding: 0; gap: 0; }
}
</style>
