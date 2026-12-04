<script setup lang="ts">
import AppHeader from './components/AppHeader.vue'
import LoadingState from './components/LoadingState.vue'
import { useAuth } from './composables/useAuth'

const { ready, isAuthenticated } = useAuth()
</script>

<template>
  <LoadingState v-if="!ready" label="Checking your session…" />
  <div v-else class="app-shell">
    <AppHeader v-if="isAuthenticated" />
    <main class="app-main">
      <RouterView />
    </main>
  </div>
</template>
