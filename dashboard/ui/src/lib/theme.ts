import { defineTheme, type MavisTheme, type ThemeOptions } from '@getcortexlabs/mavis-core'
import { ref, watchEffect } from 'vue'
import { remember } from './boot'

export type Appearance = 'system' | 'light' | 'dark'

const display = 'Bricolage, ui-sans-serif, system-ui, sans-serif'
const body = 'ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif'

const shared: Omit<ThemeOptions, 'name'> = {
  radius: { sm: 8, md: 12, lg: 20 },
  typography: {
    display: { fontFamily: display, fontSize: 64, fontWeight: '700', letterSpacing: -0.045, lineHeight: 1 },
    title: { fontFamily: display, fontSize: 40, fontWeight: '700', letterSpacing: -0.035, lineHeight: 1.05 },
    heading: { fontFamily: display, fontSize: 19, fontWeight: '600', letterSpacing: -0.015 },
    body: { fontFamily: body, fontSize: 14, lineHeight: 1.5 },
    caption: { fontFamily: body, fontSize: 12.5, lineHeight: 1.45 },
  },
  control: {
    sm: { height: 34, fontSize: 13, padding: 14 },
    md: { height: 42, fontSize: 14, padding: 18 },
    lg: { height: 50, fontSize: 15, padding: 24 },
  },
  components: {
    button: { fontFamily: display, fontWeight: '700', radius: 'full', paddingY: 6 },
    input: { fontFamily: body, fontSize: 13.5, paddingX: 12, paddingY: 7, radius: 'md', lineHeight: 1.4 },
  },
  motion: { pressScale: 0.95, releaseBounce: 0.4 },
}

const light = defineTheme({
  ...shared,
  name: 'porcelain',
  appearance: 'light',
  colors: {
    background: '#F6F7FB',
    surface: '#FFFFFF',
    elevated: '#EEF0F6',
    text: '#151C30',
    muted: '#566076',
    primary: '#151C30',
    onPrimary: '#FFFFFF',
    primarySoft: '#FFF0E4',
    accent: '#F6661D',
    onAccent: '#FFFFFF',
    accentSoft: '#FFF0E4',
    border: '#E4E7EF',
    warning: '#8F5E00',
    success: '#08705F',
    danger: '#B3203A',
  },
})

const dark = defineTheme(
  {
    name: 'night firing',
    appearance: 'dark',
    colors: {
      background: '#0D1220',
      surface: '#161E30',
      elevated: '#222E46',
      text: '#F5F7FF',
      muted: '#AAB6D0',
      primary: '#F5F7FF',
      onPrimary: '#151C30',
      primarySoft: '#44271F',
      accent: '#FF7D3D',
      onAccent: '#151C30',
      accentSoft: '#44271F',
      border: '#29344C',
      warning: '#F0B84A',
      success: '#4CD0B8',
      danger: '#FF8798',
    },
  },
  light,
)

export const themes: { light: MavisTheme; dark: MavisTheme } = { light, dark }

export const appearance = ref<Appearance>((document.documentElement.dataset.theme as Appearance) ?? 'system')

let first = true
watchEffect(() => {
  const root = document.documentElement
  const value = appearance.value
  if (value === 'system') delete root.dataset.theme
  else root.dataset.theme = value
  document.querySelector('meta[name=color-scheme]')?.setAttribute('content', value === 'system' ? 'light dark' : value)
  if (!first) remember('kiln_theme', value === 'system' ? '' : value)
  first = false
})
