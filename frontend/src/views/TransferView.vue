<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { list } from '../api/beneficiaries'
import { ApiError } from '../api/client'
import { create } from '../api/transfers'
import type { Beneficiary, Transaction } from '../types/api'
import { formatMinor } from '../utils/money'
import { validateTransfer, type TransferErrors } from '../utils/validation'
import ErrorBanner from '../components/ErrorBanner.vue'
import LoadingState from '../components/LoadingState.vue'
import MoneyText from '../components/MoneyText.vue'

const errorMessages: Record<string, string> = {
  VALIDATION: 'A valid idempotency key is required.',
  INVALID_AMOUNT: 'Amount must be between 0.01 and 1000000.00 USD.',
  SELF_TRANSFER: 'You cannot send money to your own account.',
  INSUFFICIENT_FUNDS: 'Insufficient balance - the server checked your live balance.',
  CURRENCY_MISMATCH: 'The currency does not match your account.',
  BALANCE_OVERFLOW: 'The recipient balance would overflow.',
  BENEFICIARY_NOT_FOUND: 'That beneficiary no longer exists. Refresh the list and try again.',
  ACCOUNT_NOT_FOUND: 'Your account is not available right now.',
  IDEMPOTENCY_CONFLICT: 'This submission was already sent with a different amount. Start a new transfer.',
}

function newKey(): string {
  return crypto.randomUUID()
}

const beneficiaries = ref<Beneficiary[]>([])
const loadingBeneficiaries = ref(true)
const listError = ref<string | null>(null)
const selected = ref('')
const amount = ref('')
const fieldErrors = ref<TransferErrors>({})
const error = ref<string | null>(null)
const conflict = ref(false)
const submitting = ref(false)
const receipt = ref<Transaction | null>(null)
const idempotencyKey = ref(newKey())

const amountPreview = computed(() => {
  const trimmed = amount.value.trim()
  const value = Number(trimmed)
  return /^\d+$/.test(trimmed) && Number.isSafeInteger(value) ? formatMinor(value) : null
})

onMounted(async () => {
  try {
    beneficiaries.value = (await list()).items
  } catch {
    listError.value = 'Unable to load your beneficiaries. Please try again.'
  } finally {
    loadingBeneficiaries.value = false
  }
})

function reset(): void {
  selected.value = ''
  amount.value = ''
  fieldErrors.value = {}
  error.value = null
  conflict.value = false
  receipt.value = null
  idempotencyKey.value = newKey()
}

async function submit(): Promise<void> {
  error.value = null
  conflict.value = false
  const beneficiaryId = selected.value === '' ? null : Number(selected.value)
  fieldErrors.value = validateTransfer(beneficiaryId, amount.value)
  if (Object.keys(fieldErrors.value).length > 0 || beneficiaryId === null) return

  submitting.value = true
  try {
    receipt.value = await create(
      {
        beneficiary_id: beneficiaryId,
        amount_minor: Number(amount.value.trim()),
        currency_code: 'USD',
      },
      idempotencyKey.value,
    )
  } catch (cause) {
    conflict.value = cause instanceof ApiError && cause.code === 'IDEMPOTENCY_CONFLICT'
    error.value =
      cause instanceof ApiError
        ? (errorMessages[cause.code] ?? 'Unable to send money right now. Please try again.')
        : 'Unable to send money right now. Please try again.'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <h1>Send money</h1>

  <LoadingState v-if="loadingBeneficiaries" label="Loading beneficiaries…" />
  <template v-else>
    <ErrorBanner :message="listError" @dismiss="listError = null" />

    <section v-if="receipt" class="card receipt">
      <h2>Transfer sent</h2>
      <dl>
        <dt>Reference</dt>
        <dd>{{ receipt.reference_number }}</dd>
        <dt>To</dt>
        <dd>{{ receipt.beneficiary_name }}</dd>
        <dt>Amount</dt>
        <dd>
          <MoneyText
            :amount-minor="receipt.amount_minor"
            direction="debit"
            :currency="receipt.currency"
          />
        </dd>
      </dl>
      <button type="button" @click="reset">Send another</button>
    </section>

    <section v-else-if="beneficiaries.length === 0" class="card">
      <h2>No beneficiaries</h2>
      <p>Add a beneficiary before sending money.</p>
      <RouterLink to="/beneficiaries">Add a beneficiary</RouterLink>
    </section>

    <form v-else class="card" novalidate @submit.prevent="submit">
      <div class="field">
        <label for="transfer-beneficiary">Beneficiary</label>
        <select
          id="transfer-beneficiary"
          v-model="selected"
          :aria-invalid="Boolean(fieldErrors.beneficiary)"
          aria-describedby="transfer-beneficiary-error"
        >
          <option value="">Choose a beneficiary</option>
          <option v-for="item in beneficiaries" :key="item.id" :value="String(item.id)">
            {{ item.name }} - {{ item.account_number }}
          </option>
        </select>
        <p v-if="fieldErrors.beneficiary" id="transfer-beneficiary-error" class="field-error">
          {{ fieldErrors.beneficiary }}
        </p>
      </div>

      <div class="field">
        <label for="transfer-amount">Amount (USD cents)</label>
        <input
          id="transfer-amount"
          v-model="amount"
          type="text"
          inputmode="numeric"
          autocomplete="off"
          :aria-invalid="Boolean(fieldErrors.amount)"
          aria-describedby="transfer-amount-error"
        />
        <p v-if="fieldErrors.amount" id="transfer-amount-error" class="field-error">{{ fieldErrors.amount }}</p>
        <p v-else-if="amountPreview !== null" class="hint">{{ amountPreview }} USD</p>
      </div>

      <ErrorBanner :message="error" @dismiss="error = null" />
      <button v-if="conflict" type="button" class="secondary-button" @click="reset">
        Start a new transfer
      </button>

      <p class="hint">
        Your balance is checked by the server when you send. This form does not use cached balance data.
      </p>
      <button type="submit" :disabled="submitting">
        {{ submitting ? 'Sending…' : 'Send money' }}
      </button>
    </form>
  </template>
</template>
