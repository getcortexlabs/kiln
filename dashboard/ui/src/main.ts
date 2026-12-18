import './main.css'
import './assets/icon.svg'
import {
  IconBoxes, IconCalendarClock, IconCheck, IconChevronDown, IconGauge, IconHouse, IconLanguages, IconLayers, IconMonitor, IconMoon,
  IconPackage, IconRepeat, IconRotateCcw, IconSearch, IconSearchX, IconServer, IconSun, IconX,
} from '@getcortexlabs/mavis-web/icons'
import { createMavisServices } from '@getcortexlabs/mavis-web/services'
import { createApp } from 'vue'
import App from './App.vue'
import { t } from './lib/i18n'
import { watchOverview } from './lib/overview'
import { themes } from './lib/theme'
import { router } from './router'

createApp(App)
  .use(
    createMavisServices({
      theme: themes.light,
      darkTheme: themes.dark,
      appearance: 'system',
      toast: { closeLabel: t('flash.dismiss') },
      iconFallback: 'none',
      icons: {
        boxes: IconBoxes, 'calendar-clock': IconCalendarClock, check: IconCheck, 'chevron-down': IconChevronDown, gauge: IconGauge,
        house: IconHouse, languages: IconLanguages, layers: IconLayers, monitor: IconMonitor, moon: IconMoon, package: IconPackage,
        repeat: IconRepeat, 'rotate-ccw': IconRotateCcw, search: IconSearch, 'search-x': IconSearchX, server: IconServer,
        sun: IconSun, x: IconX,
      },
    }),
  )
  .use(router)
  .mount('#app')

watchOverview()
