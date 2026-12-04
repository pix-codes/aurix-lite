import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import { setAuthFailureHandlers, setHeaderProvider } from './api/client'
import { useAuth } from './composables/useAuth'
import './style.css'

const auth = useAuth()

setHeaderProvider(() => auth.token.value)
setAuthFailureHandlers({
  onUnauthorized: () => {
    auth.clear()
    if (router.currentRoute.value.name !== 'login') void router.push({ name: 'login' })
  },
  onForbidden: () => void router.push({ name: 'forbidden' }),
})

createApp(App).use(router).mount('#app')
