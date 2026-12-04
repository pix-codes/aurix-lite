<script setup lang="ts">
import { computed } from 'vue'
import { formatMinor } from '../utils/money'
import type { Direction } from '../types/api'

const props = withDefaults(
  defineProps<{ amountMinor: number; direction?: Direction; currency?: string }>(),
  { currency: 'USD' },
)

const sign = computed(() => (props.direction === 'debit' ? '−' : props.direction === 'credit' ? '+' : ''))
</script>

<template>
  <span :class="['money', direction ?? '']">
    <span v-if="direction" class="sr-only">{{ direction === 'debit' ? 'Sent' : 'Received' }}</span>
    {{ sign }}{{ formatMinor(amountMinor) }} {{ currency }}
  </span>
</template>
