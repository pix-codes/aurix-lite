<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiError } from '../api/client'
import { list, review } from '../api/staff'
import type { StaffFilters, StaffTransaction, TransactionStatus } from '../types/api'
import { validateStaffFilters, type StaffFilterErrors } from '../utils/validation'
import ErrorBanner from '../components/ErrorBanner.vue'
import LoadingState from '../components/LoadingState.vue'
import Pagination from '../components/Pagination.vue'
import StaffTransactionRow from '../components/StaffTransactionRow.vue'

const page = ref(1)
const pageSize = ref(20)
const from = ref('')
const to = ref('')
const status = ref('')
const minAmount = ref('')
const maxAmount = ref('')
const applied = ref<StaffFilters>({})
const filterErrors = ref<StaffFilterErrors>({})
const items = ref<StaffTransaction[]>([])
const total = ref(0)
const loading = ref(true)
const error = ref<string | null>(null)
const reviewingId = ref<string | null>(null)

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    const result = await list({ page: page.value, pageSize: pageSize.value, ...applied.value })
    items.value = result.items
    total.value = result.total
  } catch (cause) {
    items.value = []
    total.value = 0
    error.value =
      cause instanceof ApiError && cause.code === 'VALIDATION'
        ? (cause.message || 'Invalid filters.')
        : 'Unable to load staff transactions. Please try again.'
  } finally {
    loading.value = false
  }
}

async function apply(): Promise<void> {
  filterErrors.value = validateStaffFilters({
    from: from.value,
    to: to.value,
    minAmount: minAmount.value,
    maxAmount: maxAmount.value,
  })
  if (Object.keys(filterErrors.value).length > 0) return

  applied.value = {
    from: from.value || undefined,
    to: to.value || undefined,
    status: status.value ? (status.value as TransactionStatus) : undefined,
    minAmount: minAmount.value ? Number(minAmount.value) : undefined,
    maxAmount: maxAmount.value ? Number(maxAmount.value) : undefined,
  }
  page.value = 1
  await load()
}

async function clear(): Promise<void> {
  from.value = ''
  to.value = ''
  status.value = ''
  minAmount.value = ''
  maxAmount.value = ''
  filterErrors.value = {}
  applied.value = {}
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

async function onReview(payload: { id: string; action: 'flag' | 'approve' }): Promise<void> {
  reviewingId.value = payload.id
  error.value = null
  try {
    const updated = await review(payload.id, payload.action)
    items.value = items.value.map((item) => (item.id === updated.id ? updated : item))
  } catch (cause) {
    if (cause instanceof ApiError && (cause.code === 'INVALID_REVIEW_TRANSITION' || cause.status === 404)) {
      await load()
      error.value =
        cause.code === 'INVALID_REVIEW_TRANSITION'
          ? 'That action is not valid for the current review status. The row has been refreshed.'
          : 'That transfer no longer exists. The list has been refreshed.'
    } else {
      error.value =
        cause instanceof ApiError && cause.code === 'VALIDATION'
          ? (cause.message || 'Invalid review action.')
          : 'Unable to review this transfer. Please try again.'
    }
  } finally {
    reviewingId.value = null
  }
}

onMounted(load)
</script>

<template>
  <h1>Staff transactions</h1>

  <form class="card filter-form" novalidate @submit.prevent="apply">
    <div class="filter-grid">
      <div class="field">
        <label for="staff-from">From</label>
        <input
          id="staff-from"
          v-model="from"
          type="date"
          :aria-invalid="Boolean(filterErrors.from)"
          aria-describedby="staff-from-error"
        />
        <p v-if="filterErrors.from" id="staff-from-error" class="field-error">{{ filterErrors.from }}</p>
      </div>
      <div class="field">
        <label for="staff-to">To</label>
        <input
          id="staff-to"
          v-model="to"
          type="date"
          :aria-invalid="Boolean(filterErrors.to)"
          aria-describedby="staff-to-error"
        />
        <p v-if="filterErrors.to" id="staff-to-error" class="field-error">{{ filterErrors.to }}</p>
      </div>
      <div class="field">
        <label for="staff-status">Status</label>
        <select id="staff-status" v-model="status">
          <option value="">Any</option>
          <option value="pending">pending</option>
          <option value="completed">completed</option>
          <option value="failed">failed</option>
        </select>
      </div>
      <div class="field">
        <label for="staff-min">Min amount (cents)</label>
        <input
          id="staff-min"
          v-model="minAmount"
          type="text"
          inputmode="numeric"
          :aria-invalid="Boolean(filterErrors.minAmount)"
          aria-describedby="staff-min-error"
        />
        <p v-if="filterErrors.minAmount" id="staff-min-error" class="field-error">{{ filterErrors.minAmount }}</p>
      </div>
      <div class="field">
        <label for="staff-max">Max amount (cents)</label>
        <input
          id="staff-max"
          v-model="maxAmount"
          type="text"
          inputmode="numeric"
          :aria-invalid="Boolean(filterErrors.maxAmount)"
          aria-describedby="staff-max-error"
        />
        <p v-if="filterErrors.maxAmount" id="staff-max-error" class="field-error">{{ filterErrors.maxAmount }}</p>
      </div>
    </div>
    <button type="submit">Apply filters</button>
    <button type="button" class="secondary-button" @click="clear">Clear</button>
  </form>

  <p class="hint">Review does not move money - it only changes the review status.</p>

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
              <th scope="col">Accounts</th>
              <th scope="col">Beneficiary</th>
              <th scope="col">Amount</th>
              <th scope="col">Status</th>
              <th scope="col">Reviewed by</th>
              <th scope="col">Reviewed at</th>
              <th scope="col">Created</th>
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            <StaffTransactionRow
              v-for="item in items"
              :key="item.id"
              :transaction="item"
              :busy="reviewingId === item.id"
              @review="onReview"
            />
          </tbody>
        </table>
      </div>
    </section>

    <p v-else-if="!error" class="card empty">No transactions match these filters.</p>

    <Pagination
      :page="page"
      :page-size="pageSize"
      :total="total"
      @update:page="changePage"
      @update:page-size="changePageSize"
    />
  </template>
</template>
