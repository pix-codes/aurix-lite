<script setup lang="ts">
import MoneyText from './MoneyText.vue'
import type { StaffTransaction } from '../types/api'

defineProps<{ transaction: StaffTransaction; busy: boolean }>()
const emit = defineEmits<{ review: [payload: { id: string; action: 'flag' | 'approve' }] }>()
</script>

<template>
  <tr>
    <td>{{ transaction.reference_number }}</td>
    <td :aria-label="`From account ${transaction.source_account_id} to account ${transaction.destination_account_id}`">
      {{ transaction.source_account_id }} → {{ transaction.destination_account_id }}
    </td>
    <td>{{ transaction.beneficiary_name }}</td>
    <td>
      <MoneyText :amount-minor="transaction.amount_minor" :currency="transaction.currency" />
    </td>
    <td>
      <span class="badge">{{ transaction.status }}</span>
      <span class="badge">{{ transaction.review_status }}</span>
    </td>
    <td>{{ transaction.reviewed_by ?? '-' }}</td>
    <td>{{ transaction.reviewed_at ? new Date(transaction.reviewed_at).toLocaleDateString() : '-' }}</td>
    <td>{{ new Date(transaction.created_at).toLocaleDateString() }}</td>
    <td>
      <button
        type="button"
        class="secondary-button"
        :disabled="busy || (transaction.review_status !== 'none' && transaction.review_status !== 'flagged')"
        @click="emit('review', { id: transaction.id, action: 'flag' })"
      >
        Flag
      </button>
      <button
        type="button"
        :disabled="busy || transaction.review_status !== 'flagged'"
        @click="emit('review', { id: transaction.id, action: 'approve' })"
      >
        Approve
      </button>
    </td>
  </tr>
</template>
