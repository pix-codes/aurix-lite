<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuth } from '../composables/useAuth'

const router = useRouter()
const { role, logout } = useAuth()

async function signOut(): Promise<void> {
  logout()
  await router.push({ name: 'login' })
}
</script>

<template>
  <header class="app-header">
    <RouterLink class="brand" to="/home">AurixPay Lite</RouterLink>
    <nav aria-label="Main navigation">
      <RouterLink to="/home">Home</RouterLink>
      <span class="role-badge">{{ role }}</span>
      <button type="button" @click="signOut">Log out</button>
    </nav>
  </header>
</template>
