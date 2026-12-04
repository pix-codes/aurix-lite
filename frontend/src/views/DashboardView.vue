<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiError } from '../api/client'
import { getDashboard } from '../api/dashboard'
import type { Dashboard } from '../types/api'
import ErrorBanner from '../components/ErrorBanner.vue'
import LoadingState from '../components/LoadingState.vue'
import MoneyText from '../components/MoneyText.vue'
import TransactionRow from '../components/TransactionRow.vue'

const dashboard = ref<Dashboard | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    dashboard.value = await getDashboard()
  } catch (cause) {
    dashboard.value = null
    error.value =
      cause instanceof ApiError && cause.code === 'ACCOUNT_NOT_FOUND'
        ? 'Your account is not available right now.'
        : 'Unable to load your dashboard. Please try again.'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <h1>Dashboard</h1>

  <LoadingState v-if="loading" label="Loading dashboard…" />
  <template v-else>
    <ErrorBanner :message="error" @dismiss="error = null" />
    <button v-if="error" type="button" class="secondary-button" @click="load">Retry</button>

    <section v-if="dashboard" class="card">
      <h2>Account {{ dashboard.account.number }}</h2>
      <p class="balance-label">Available balance</p>
      <p class="balance">
        <MoneyText
          :amount-minor="dashboard.account.balance_minor"
          :currency="dashboard.account.currency"
        />
      </p>
      <p class="hint">
        Balance may be briefly out of date. Updating in background. <a href="#" @click.prevent="load">Refresh</a>
      </p>
    </section>

    <section v-if="dashboard" class="card">
      <h2>Recent transactions</h2>
      <p v-if="dashboard.recent_transactions.length === 0" class="empty">No transactions yet.</p>
      <div v-else class="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Reference</th>
              <th scope="col">Beneficiary</th>
              <th scope="col">Amount</th>
              <th scope="col">Status</th>
              <th scope="col">Date</th>
            </tr>
          </thead>
          <tbody>
            <TransactionRow
              v-for="transaction in dashboard.recent_transactions"
              :key="transaction.id"
              :transaction="transaction"
            />
          </tbody>
        </table>
      </div>
    </section>
  </template>
</template>
