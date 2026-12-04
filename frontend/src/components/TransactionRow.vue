<script setup lang="ts">
import MoneyText from './MoneyText.vue'
import type { Transaction } from '../types/api'

defineProps<{ transaction: Transaction }>()
</script>

<template>
  <tr>
    <td>{{ transaction.reference_number }}</td>
    <td>{{ transaction.beneficiary_name }}</td>
    <td>
      <MoneyText
        :amount-minor="transaction.amount_minor"
        :direction="transaction.direction"
        :currency="transaction.currency"
      />
    </td>
    <td>
      <span class="badge">{{ transaction.status }}</span>
      <span class="badge">{{ transaction.review_status }}</span>
    </td>
    <td>{{ new Date(transaction.created_at).toLocaleDateString() }}</td>
  </tr>
</template>
