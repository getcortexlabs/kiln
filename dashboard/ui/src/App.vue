<script setup lang="ts">
import { MButton, MCommandPalette, MDialog, MScreen, MThemeProvider } from '@getcortexlabs/mavis-web'
import { useToast } from '@getcortexlabs/mavis-core/vue'
import { computed, nextTick, onBeforeUnmount, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Dock from './Dock.vue'
import { signedOut } from './lib/api'
import { boot } from './lib/boot'
import { speak, t } from './lib/i18n'
import { calm, rt } from './lib/motion'
import { nav } from './lib/nav'
import { overview } from './lib/overview'
import { appearance, themes, type Appearance } from './lib/theme'
import { states } from './lib/types'
import { bindToasts, confirmAsk, dialog, palette } from './lib/ui'

const route = useRoute()
const router = useRouter()
const main = ref<HTMLElement>()
const query = ref('')

bindToasts(useToast({ scope: 'app' }))

const title = ref('')
watchEffect(() => {
  const at = route.meta.title as string | undefined
  title.value = at ? t(at, { id: String(route.params.id ?? '') }) : ''
  document.title = `${route.name === 'job' ? t('job.title', { id: String(route.params.id) }) : title.value} · ${boot.title}`
})

const dark = window.matchMedia('(prefers-color-scheme: dark)')
const systemDark = ref(dark.matches)
const follow = () => (systemDark.value = dark.matches)
dark.addEventListener('change', follow)
onBeforeUnmount(() => dark.removeEventListener('change', follow))
const look = computed<'light' | 'dark'>(() =>
  appearance.value === 'system' ? (systemDark.value ? 'dark' : 'light') : appearance.value,
)

const items = computed(() => {
  const id = query.value.trim().match(/^#?(\d+)$/)?.[1]
  const list = [
    ...(id ? [{ value: `/jobs/${id}`, label: t('palette.job', { id }), keywords: [query.value], group: t('nav.jobs'), icon: 'search' }] : []),
    ...nav.filter((n) => n.name !== 'jobs').map((n) => ({ value: n.to, label: t(n.label), group: t('palette.go'), icon: n.icon })),
    ...states.map((s) => ({ value: `/jobs/${s}`, label: t(`state.${s}.jobs`), group: t('nav.jobs'), icon: 'package' })),
    ...(overview.value?.queue_list ?? []).map((q) => ({
      value: `/jobs/enqueued?queue=${encodeURIComponent(q.name)}`, label: q.name, description: t('col.queue'), group: t('nav.queues'), icon: 'repeat',
    })),
    ...(overview.value?.kinds ?? []).map((k) => ({
      value: `/jobs/succeeded?kind=${encodeURIComponent(k)}`, label: k, description: t('col.kind'), group: t('col.kinds'), icon: 'boxes',
    })),
    ...(['system', 'light', 'dark'] as const).map((a) => ({
      value: `theme:${a}`, label: t(`theme.${a}`), group: t('theme'), icon: a === 'system' ? 'monitor' : a === 'light' ? 'sun' : 'moon',
    })),
    ...boot.langs.map((l) => ({ value: `lang:${l.tag}`, label: l.name, group: t('lang.label'), icon: 'languages' })),
  ]
  return list as { value: string; label: string; group: string; icon: never }[]
})

function choose(value: string | number) {
  const to = String(value)
  if (to.startsWith('theme:')) appearance.value = to.slice(6) as Appearance
  else if (to.startsWith('lang:')) speak(to.slice(5))
  else router.push(to)
}

watch(palette, (open) => {
  if (!open) query.value = ''
})

watch(
  () => route.path,
  async (to, from) => {
    if (to.startsWith('/jobs/') && from.startsWith('/jobs/') && !/\d/.test(to + from)) return
    await nextTick()
    const el = main.value
    if (!el || calm() || document.hidden) return
    const run = rt.animate(el, { opacity: [0, 1], y: [10, 0] }, { duration: 190, ease: 'easeOut' })
    await run.finished
    rt.release(el)
  },
)

const reload = () => location.reload()
</script>

<template>
  <MThemeProvider :theme="themes[look]" :appearance="look">
    <MScreen class="screen" :dismiss-keyboard="false">
      <a class="skip" href="#main">{{ t('skip') }}</a>
      <Dock />
      <div id="main" ref="main" tabindex="-1">
        <RouterView />
      </div>
      <MCommandPalette
        v-model:open="palette"
        v-model:query="query"
        shortcut
        :label="t('palette')"
        :search-label="t('palette')"
        :placeholder="t('palette.hint')"
        :empty-label="t('palette.empty')"
        :close-label="t('close')"
        :items="items"
        @select="choose"
      />
      <MDialog
        v-model:open="dialog.open"
        :title="dialog.ask?.title ?? boot.title"
        :description="dialog.ask?.text"
        :confirm-label="dialog.ask?.verb ?? t('yes')"
        :cancel-label="t('back')"
        :loading-label="t('working')"
        :tone="dialog.ask?.danger ? 'danger' : 'default'"
        :loading="dialog.busy"
        @confirm="confirmAsk"
      />
      <div v-if="signedOut" class="out" role="alert">
        <p>{{ t('session.ended') }}</p>
        <MButton size="sm" @click="reload">{{ t('session.reload') }}</MButton>
      </div>
    </MScreen>
  </MThemeProvider>
</template>

<style scoped>
.screen {
  min-height: 100dvh;
  background: var(--bg) !important;
}
#main {
  align-self: center;
  width: 100%;
  max-width: 1610px;
  margin: 0 auto;
  padding: var(--bar-height) 3vw 72px calc(230px + 3vw);
  outline: none;
}
.skip {
  position: fixed;
  z-index: 60;
  top: 12px;
  left: 50%;
  translate: -50% -80px;
  padding: 10px 18px;
  border-radius: 99px;
  background: var(--ink);
  color: var(--bg);
}
.skip:focus {
  translate: -50% 0;
}
.out {
  position: fixed;
  z-index: 50;
  left: 50%;
  bottom: 24px;
  translate: -50% 0;
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 10px 10px 10px 22px;
  border-radius: 99px;
  background: var(--panel);
  box-shadow: var(--shadow-float);
}
@media (max-width: 1100px) {
  #main {
    padding-left: 112px;
  }
}
@media (max-width: 720px) {
  #main {
    padding: 74px 14px 108px;
  }
}
</style>
