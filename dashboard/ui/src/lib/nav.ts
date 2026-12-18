import {
  IconBoxes, IconCalendarClock, IconGauge, IconLayoutDashboard, IconLayers, IconListOrdered, IconRotateCcw, IconServer,
} from '@getcortexlabs/mavis-web/icons'
import type { Component } from 'vue'
import { boot } from './boot'

export interface NavItem {
  name: string
  to: string
  label: string
  icon: string
  glyph: Component
  also?: string
}

export const nav: NavItem[] = [
  { name: 'overview', to: '/', label: 'nav.overview', icon: 'house', glyph: IconLayoutDashboard },
  { name: 'jobs', to: '/jobs/enqueued', label: 'nav.jobs', icon: 'package', glyph: IconBoxes, also: 'job' },
  { name: 'retries', to: '/retries', label: 'nav.retries', icon: 'rotate-ccw', glyph: IconRotateCcw },
  { name: 'recurring', to: '/recurring', label: 'nav.recurring', icon: 'calendar-clock', glyph: IconCalendarClock },
  { name: 'queues', to: '/queues', label: 'nav.queues', icon: 'repeat', glyph: IconListOrdered },
  { name: 'servers', to: '/servers', label: 'nav.servers', icon: 'server', glyph: IconServer },
  { name: 'batches', to: '/batches', label: 'nav.batches', icon: 'layers', glyph: IconLayers, also: 'batch' },
  ...(boot.limits ? [{ name: 'limits', to: '/limits', label: 'nav.limits', icon: 'gauge', glyph: IconGauge }] : []),
]
