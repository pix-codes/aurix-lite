<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiError } from '../api/client'
import { list } from '../api/transactions'
import type { Transaction } from '../types/api'
import ErrorBanner from '../components/ErrorBanner.vue'
import LoadingState from '../components/LoadingState.vue'
import Pagination from '../components/Pagination.vue'
import TransactionRow from '../components/TransactionRow.vue'

const page = ref(1)
const pageSize = ref(20)
const queryInput = ref('')
const activeQuery = ref('')
const items = ref<Transaction[]>([])
const total = ref(0)
const loading = ref(true)
const error = ref<string | null>(null)
const searchUnavailable = ref(false)

function errorText(cause: unknown): string {
  if (!(cause instanceof ApiError)) return 'Unable to load transactions. Please try again.'
  if (cause.code === 'SEARCH_UNAVAILABLE') {
    return 'Search is temporarily unavailable. Clear search to see your full history.'
  }
  if (cause.code === 'ACCOUNT_NOT_FOUND') return 'Your account is not available right now.'
  if (cause.code === 'VALIDATION') return 'Invalid page settings. Showing the first page instead.'
  return 'Unable to load transactions. Please try again.'
}

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  searchUnavailable.value = false
  try {
    const result = await list({ page: page.value, pageSize: pageSize.value, q: activeQuery.value })
    items.value = result.items
    total.value = result.total
  } catch (cause) {
    items.value = []
    total.value = 0
    if (cause instanceof ApiError && cause.code === 'VALIDATION' && page.value !== 1) {
      page.value = 1
      await load()
      return
    }
    error.value = errorText(cause)
    searchUnavailable.value = cause instanceof ApiError && cause.code === 'SEARCH_UNAVAILABLE'
  } finally {
    loading.value = false
  }
}

async function search(): Promise<void> {
  activeQuery.value = queryInput.value.trim()
  page.value = 1
  await load()
}

async function clearSearch(): Promise<void> {
  queryInput.value = ''
  activeQuery.value = ''
  page.value = 1
  await load()
}

async function changePage(next: number): Promise<void> {
  page.value = next
  await load()
}

async function changePageSize(next: number): Promise<void> {
  pageSize.value = next
  page.value = 1
  await load()
}

onMounted(load)
</script>

<template>
  <h1>Transaction history</h1>

  <form class="search-form" @submit.prevent="search">
    <label for="history-q">Search by beneficiary name, reference number, or amount in cents</label>
    <div class="search-row">
      <input id="history-q" v-model="queryInput" type="search" autocomplete="off" />
      <button type="submit">Search</button>
      <button
        v-if="activeQuery || searchUnavailable"
        type="button"
        class="secondary-button"
        @click="clearSearch"
      >
        Clear search
      </button>
    </div>
    <p class="hint">Search uses an index that may lag recent transfers.</p>
  </form>

  <LoadingState v-if="loading" label="Loading transactions…" />
  <template v-else>
    <ErrorBanner :message="error" @dismiss="error = null" />
    <button v-if="error" type="button" class="secondary-button retry" @click="load">Retry</button>

    <section v-if="items.length > 0" class="card">
      <div class="table-scroll">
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
            <TransactionRow v-for="item in items" :key="item.id" :transaction="item" />
          </tbody>
        </table>
      </div>
    </section>

    <p v-else-if="!error" class="card empty">
      {{ activeQuery ? 'No transactions match your search.' : 'No transactions yet.' }}
    </p>

    <Pagination
      :page="page"
      :page-size="pageSize"
      :total="total"
      @update:page="changePage"
      @update:page-size="changePageSize"
    />
  </template>
</template>
