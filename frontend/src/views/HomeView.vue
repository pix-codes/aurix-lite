<script setup lang="ts">
import { useAuth } from '../composables/useAuth'

const { identity, role } = useAuth()
</script>

<template>
  <section class="card">
    <h1>Signed in</h1>
    <p>
      You are signed in as user <strong>{{ identity?.user_id }}</strong> with the
      <strong>{{ role }}</strong> role.
    </p>
  </section>
</template>
