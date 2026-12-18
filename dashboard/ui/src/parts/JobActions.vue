<script setup lang="ts">
import { MButton } from '@getcortexlabs/mavis-web'
import { computed } from 'vue'
import { send } from '../lib/api'
import { boot } from '../lib/boot'
import { plural, t } from '../lib/i18n'
import { refreshOverview } from '../lib/overview'
import type { State } from '../lib/types'
import { ask, say } from '../lib/ui'

const props = defineProps<{
  state: State
  id?: number
  selected?: number[]
  filters?: { queue?: string; kind?: string; batch?: number }
}>()
const emit = defineEmits<{ changed: [] }>()
const all = computed(() => !props.id && !props.selected?.length)
const actions = computed(() => {
  const list = []
  if (['failed','scheduled','succeeded','deleted'].includes(props.state)) list.push('requeue')
  if (!['succeeded','deleted'].includes(props.state)) list.push('delete')
  return list
})

const verb = (op: string) => t('action.' + (op === 'delete' && props.state === 'processing' ? 'cancel' : op))

function confirm(op: string) {
  const id = props.id
  const ids = props.selected?.slice()
  const state = props.state
  const filters = props.filters
  const label = verb(op)
  if (!id && !ids?.length && !filters) return
  ask({
    title: id ? t('job.confirm', { verb: label, id })
      : ids?.length ? t('jobs.confirm_selected', { verb: label })
      : t('jobs.confirm_all', { verb: label, state: t('state.' + state + '.job') }),
    text: ids?.length ? plural('selected', ids.length) : undefined,
    verb: label,
    danger: op === 'delete',
    async run() {
      const result = await send<{ count: number }>(id ? `/jobs/${id}/${op}` : '/jobs/' + op,
        id ? {} : ids?.length ? { ids, state } : { ...filters, state })
      say(plural(op === 'delete' ? 'flash.deleted' : 'flash.requeued', result.count))
      emit('changed')
      refreshOverview()
    },
  })
}
</script>

<template>
  <div v-if="boot.write && (!all || filters)" class="toolbar">
    <MButton v-for="op in actions" :key="op" size="sm" :variant="op === 'delete' ? 'secondary' : 'primary'"
      :class="{ danger: op === 'delete' }" @click="confirm(op)">
      {{ all ? t('jobs.all', { verb: verb(op) }) : verb(op) }}
    </MButton>
  </div>
</template>
