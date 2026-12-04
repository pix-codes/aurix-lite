<script setup lang="ts">
defineProps<{ message: string | null }>()
defineEmits<{ dismiss: [] }>()
</script>

<template>
  <div v-if="message" class="error-banner" role="alert">
    <span>{{ message }}</span>
    <button type="button" class="text-button" @click="$emit('dismiss')">Dismiss</button>
  </div>
</template>
