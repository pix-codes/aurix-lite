<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError } from '../api/client'
import { useAuth } from '../composables/useAuth'
import { validateLogin, type LoginErrors } from '../utils/validation'
import ErrorBanner from '../components/ErrorBanner.vue'

const router = useRouter()
const { login, loading, homeRoute } = useAuth()

const email = ref('')
const password = ref('')
const fieldErrors = ref<LoginErrors>({})
const error = ref<string | null>(null)

async function submit(): Promise<void> {
  error.value = null
  fieldErrors.value = validateLogin(email.value, password.value)
  if (Object.keys(fieldErrors.value).length > 0) return

  try {
    await login({ email: email.value.trim(), password: password.value })
    await router.push(homeRoute.value)
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === 429) {
      error.value = 'Too many sign-in attempts. Please wait a minute and try again.'
    } else if (cause instanceof ApiError && cause.status === 401) {
      error.value = 'Email or password is incorrect.'
    } else {
      error.value = 'Unable to sign in right now. Please try again.'
    }
  }
}
</script>

<template>
  <section class="card login-card">
    <h1>Sign in</h1>
    <form novalidate @submit.prevent="submit">
      <div class="field">
        <label for="email">Email</label>
        <input
          id="email"
          v-model="email"
          type="email"
          autocomplete="username"
          :aria-invalid="Boolean(fieldErrors.email)"
          aria-describedby="email-error"
        />
        <p v-if="fieldErrors.email" id="email-error" class="field-error">{{ fieldErrors.email }}</p>
      </div>

      <div class="field">
        <label for="password">Password</label>
        <input
          id="password"
          v-model="password"
          type="password"
          autocomplete="current-password"
          :aria-invalid="Boolean(fieldErrors.password)"
          aria-describedby="password-error"
        />
        <p v-if="fieldErrors.password" id="password-error" class="field-error">{{ fieldErrors.password }}</p>
      </div>

      <ErrorBanner :message="error" @dismiss="error = null" />

      <button type="submit" :disabled="loading">
        {{ loading ? 'Signing in…' : 'Sign in' }}
      </button>
    </form>
  </section>
</template>
