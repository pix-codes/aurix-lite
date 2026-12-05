<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuth } from '../composables/useAuth'

const router = useRouter()
const { role, logout, homeRoute } = useAuth()

async function signOut(): Promise<void> {
  logout()
  await router.push({ name: 'login' })
}
</script>

<template>
  <header class="app-header">
    <RouterLink class="brand" :to="homeRoute">AurixPay Lite</RouterLink>
    <nav aria-label="Main navigation">
      <template v-if="role === 'customer'">
        <RouterLink to="/dashboard">Dashboard</RouterLink>
        <RouterLink to="/beneficiaries">Beneficiaries</RouterLink>
        <RouterLink to="/transfer">Send money</RouterLink>
        <RouterLink to="/transactions">History</RouterLink>
      </template>
      <RouterLink v-else :to="homeRoute">Review queue</RouterLink>
      <span class="role-badge">{{ role }}</span>
      <button type="button" @click="signOut">Log out</button>
    </nav>
  </header>
</template>
