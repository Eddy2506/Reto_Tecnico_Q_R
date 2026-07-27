<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '../composables/useAuth'

const router = useRouter()
const route = useRoute()
const { login } = useAuth()

const username = ref('demo')
const password = ref('demo1234')
const showPassword = ref(false)
const loading = ref(false)
const error = ref('')

async function onSubmit() {
  error.value = ''
  loading.value = true
  try {
    await login(username.value, password.value)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.replace(redirect || '/')
  } catch (err) {
    error.value = err.message || 'No se pudo iniciar sesión'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="shell login-shell">
    <header class="brand brand-center">
      <div>
        <p class="brand-name">Matrix Pipeline</p>
        <p class="brand-sub">Vue · Go Fiber · QR → Node Express · Stats</p>
      </div>
    </header>

    <section class="panel login-panel">
      <h1>Iniciar sesión</h1>

      <form class="login-form" @submit.prevent="onSubmit">
        <label class="field">
          <span>Usuario</span>
          <input
            v-model="username"
            type="text"
            autocomplete="username"
            required
          />
        </label>

        <label class="field">
          <span>Clave</span>
          <div class="password-wrap">
            <input
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              required
            />
            <button
              type="button"
              class="eye-btn"
              :aria-label="showPassword ? 'Ocultar clave' : 'Mostrar clave'"
              @click="showPassword = !showPassword"
            >
              <svg v-if="!showPassword" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
                <path
                  fill="currentColor"
                  d="M12 5c-5 0-9.27 3.11-11 7 1.73 3.89 6 7 11 7s9.27-3.11 11-7c-1.73-3.89-6-7-11-7zm0 12a5 5 0 1 1 0-10 5 5 0 0 1 0 10zm0-8a3 3 0 1 0 .001 6.001A3 3 0 0 0 12 9z"
                />
              </svg>
              <svg v-else viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
                <path
                  fill="currentColor"
                  d="M2.1 3.51 3.51 2.1l18.39 18.39-1.41 1.41-3.13-3.13A11.8 11.8 0 0 1 12 19c-5 0-9.27-3.11-11-7a12.7 12.7 0 0 1 4.68-5.29L2.1 3.51zM12 7a5 5 0 0 1 4.9 4.03l-1.6-1.6A3 3 0 0 0 12 9c-.28 0-.55.04-.8.12L9.5 7.42A4.9 4.9 0 0 1 12 7zm-5 5c0-.4.05-.78.14-1.15L4.7 8.41A10.7 10.7 0 0 0 1 12c1.73 3.89 6 7 11 7 1.4 0 2.73-.25 3.96-.7l-2.1-2.1A5 5 0 0 1 7 12z"
                />
              </svg>
            </button>
          </div>
        </label>

        <button type="submit" class="btn primary login-btn" :disabled="loading">
          {{ loading ? 'Entrando…' : 'Entrar' }}
        </button>
      </form>

      <p v-if="error" class="status error" role="alert">{{ error }}</p>
      <p class="hint">Demo: <code>demo</code> / <code>demo1234</code></p>
    </section>
  </div>
</template>
