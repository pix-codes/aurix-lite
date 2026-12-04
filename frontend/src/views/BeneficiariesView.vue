<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { create, list, remove } from '../api/beneficiaries'
import { ApiError } from '../api/client'
import type { Beneficiary } from '../types/api'
import { validateBeneficiary, type BeneficiaryErrors } from '../utils/validation'
import ErrorBanner from '../components/ErrorBanner.vue'
import LoadingState from '../components/LoadingState.vue'

const addErrorMessages: Record<string, string> = {
  DUPLICATE_BENEFICIARY: 'This beneficiary is already in your list.',
  ACCOUNT_NOT_FOUND: 'No account found with that number.',
  SELF_TRANSFER: 'You cannot add your own account.',
  VALIDATION: 'Name and account number are required.',
}

const items = ref<Beneficiary[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const formError = ref<string | null>(null)
const fieldErrors = ref<BeneficiaryErrors>({})
const name = ref('')
const accountNumber = ref('')
const adding = ref(false)
const confirmingId = ref<number | null>(null)

function updateError(cause: unknown): string {
  return cause instanceof ApiError && cause.code === 'BENEFICIARY_NOT_FOUND'
    ? 'That beneficiary was already removed. The list has been refreshed.'
    : 'Unable to update beneficiaries. Please try again.'
}

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    items.value = (await list()).items
  } catch (cause) {
    error.value = updateError(cause)
  } finally {
    loading.value = false
  }
}

async function add(): Promise<void> {
  formError.value = null
  fieldErrors.value = validateBeneficiary(name.value, accountNumber.value)
  if (Object.keys(fieldErrors.value).length > 0) return

  adding.value = true
  try {
    const created = await create({
      name: name.value.trim(),
      account_number: accountNumber.value.trim(),
    })
    items.value.push(created)
    name.value = ''
    accountNumber.value = ''
  } catch (cause) {
    formError.value =
      cause instanceof ApiError
        ? (addErrorMessages[cause.code] ?? 'Unable to add the beneficiary. Please try again.')
        : 'Unable to add the beneficiary. Please try again.'
  } finally {
    adding.value = false
  }
}

async function confirmRemove(id: number): Promise<void> {
  error.value = null
  confirmingId.value = null
  try {
    await remove(id)
    items.value = items.value.filter((item) => item.id !== id)
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === 404) await load()
    error.value = updateError(cause)
  }
}

onMounted(load)
</script>

<template>
  <h1>Beneficiaries</h1>

  <LoadingState v-if="loading" label="Loading beneficiaries…" />
  <template v-else>
    <ErrorBanner :message="error" @dismiss="error = null" />

    <section class="card">
      <h2>Your beneficiaries</h2>
      <p v-if="items.length === 0" class="empty">You have no beneficiaries yet. Add one below.</p>
      <div v-else class="table-scroll">
        <table>
          <thead>
            <tr>
              <th scope="col">Name</th>
              <th scope="col">Account number</th>
              <th scope="col">Added</th>
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in items" :key="item.id">
              <td>{{ item.name }}</td>
              <td>{{ item.account_number }}</td>
              <td>{{ new Date(item.created_at).toLocaleDateString() }}</td>
              <td>
                <template v-if="confirmingId === item.id">
                  <span>Delete {{ item.name }}?</span>
                  <button type="button" class="danger-button" @click="confirmRemove(item.id)">Delete</button>
                  <button type="button" class="secondary-button" @click="confirmingId = null">Cancel</button>
                </template>
                <button
                  v-else
                  type="button"
                  class="secondary-button"
                  :aria-label="`Delete ${item.name}`"
                  @click="confirmingId = item.id"
                >
                  Delete
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="card">
      <h2>Add a beneficiary</h2>
      <form novalidate @submit.prevent="add">
        <div class="field">
          <label for="beneficiary-name">Name</label>
          <input
            id="beneficiary-name"
            v-model="name"
            type="text"
            autocomplete="off"
            :aria-invalid="Boolean(fieldErrors.name)"
            aria-describedby="beneficiary-name-error"
          />
          <p v-if="fieldErrors.name" id="beneficiary-name-error" class="field-error">{{ fieldErrors.name }}</p>
        </div>

        <div class="field">
          <label for="beneficiary-account">Account number</label>
          <input
            id="beneficiary-account"
            v-model="accountNumber"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            :aria-invalid="Boolean(fieldErrors.accountNumber)"
            aria-describedby="beneficiary-account-error"
          />
          <p v-if="fieldErrors.accountNumber" id="beneficiary-account-error" class="field-error">
            {{ fieldErrors.accountNumber }}
          </p>
        </div>

        <ErrorBanner :message="formError" @dismiss="formError = null" />

        <button type="submit" :disabled="adding">
          {{ adding ? 'Adding…' : 'Add beneficiary' }}
        </button>
      </form>
    </section>
  </template>
</template>
