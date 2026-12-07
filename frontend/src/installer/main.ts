import { createApp } from 'vue'
import { createPinia } from 'pinia'
import PrimeVue from 'primevue/config'
import Aura from '@primeuix/themes/aura'
import { definePreset } from '@primeuix/themes'
import 'primeicons/primeicons.css'
import '../style.css'
import InstallerApp from './InstallerApp.vue'
import { installClickFallback } from './clickFallback'

const BetterNAS = definePreset(Aura, {
  semantic: {
    primary: {
      50: '{indigo.50}', 100: '{indigo.100}', 200: '{indigo.200}', 300: '{indigo.300}', 400: '{indigo.400}',
      500: '{indigo.500}', 600: '{indigo.600}', 700: '{indigo.700}', 800: '{indigo.800}', 900: '{indigo.900}', 950: '{indigo.950}',
    },
  },
})

document.documentElement.classList.add('bn-dark')
installClickFallback(document)

createApp(InstallerApp)
  .use(createPinia())
  .use(PrimeVue, { theme: { preset: BetterNAS, options: { darkModeSelector: '.bn-dark' } } })
  .mount('#app')
