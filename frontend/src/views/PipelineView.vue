<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { runQrPipeline } from '../api'
import { useAuth } from '../composables/useAuth'

const DEFAULT_MATRIX = `[
  [12, -51, 4],
  [6, 167, -68],
  [-4, 24, -41]
]`

const SAMPLE_3X2 = `[
  [1, 2],
  [3, 4],
  [5, 6]
]`

const router = useRouter()
const { getToken, logout } = useAuth()

const matrixInput = ref(DEFAULT_MATRIX)
const statusMessage = ref('')
const statusKind = ref('')
const running = ref(false)
const result = ref(null)

const statusClass = computed(() => {
  return statusKind.value ? `status ${statusKind.value}` : 'status'
})

const statItems = computed(() => {
  const stats = result.value?.stats
  if (!stats) return []
  return [
    { label: 'Máximo', value: formatNumber(stats.max) },
    { label: 'Mínimo', value: formatNumber(stats.min) },
    { label: 'Promedio', value: formatNumber(stats.average) },
    { label: 'Suma', value: formatNumber(stats.sum) },
    {
      label: 'Diagonal',
      value: stats.has_diagonal
        ? (stats.diagonal_matrices || []).join(', ') || 'sí'
        : 'ninguna',
    },
  ]
})

function setStatus(message, kind = '') {
  statusMessage.value = message
  statusKind.value = kind
}

function formatNumber(value) {
  return Number(value).toPrecision(8)
}

function formatMatrix(matrix) {
  return matrix
    .map((row) => row.map((n) => Number(n).toFixed(6)).join('  '))
    .join('\n')
}

function loadSample() {
  matrixInput.value = SAMPLE_3X2
}

function onLogout() {
  logout()
  router.push({ name: 'login' })
}

async function runPipeline() {
  let matrix
  try {
    matrix = JSON.parse(matrixInput.value)
  } catch {
    setStatus('JSON de matriz inválido.', 'error')
    return
  }

  running.value = true
  setStatus('Ejecutando Go → Node…')

  try {
    const data = await runQrPipeline(getToken(), matrix)
    result.value = {
      qText: formatMatrix(data.q),
      rText: formatMatrix(data.r),
      stats: data.stats,
    }
    setStatus('Pipeline completado.', 'ok')
  } catch (err) {
    setStatus(err.message, 'error')
  } finally {
    running.value = false
  }
}
</script>

<template>
  <div class="shell">
    <header class="top">
      <div class="brand">
        <div>
          <p class="brand-name">Matrix Pipeline</p>
          <p class="brand-sub">Vue · Go Fiber · QR → Node Express · Stats</p>
        </div>
      </div>

      <div class="session-box">
        <p class="token-state">Sesión activa</p>
        <button type="button" class="btn ghost" @click="onLogout">Cerrar sesión</button>
      </div>
    </header>

    <main class="layout">
      <section class="panel">
        <h1>Factorización QR</h1>
        <p class="lede">
          Ingresa una matriz rectangular (JSON). Go calcula Q y R, Node deriva las estadísticas.
        </p>

        <label class="field">
          <span>Matriz de entrada</span>
          <textarea v-model="matrixInput" rows="8" spellcheck="false" />
        </label>

        <div class="actions">
          <button
            type="button"
            class="btn primary"
            :disabled="running"
            @click="runPipeline"
          >
            Ejecutar pipeline
          </button>
          <button type="button" class="btn ghost" @click="loadSample">Ejemplo 3×2</button>
        </div>
        <p :class="statusClass" role="status">{{ statusMessage }}</p>
      </section>

      <section v-if="result" class="panel results">
        <h2>Resultado</h2>
        <div class="stats">
          <div v-for="item in statItems" :key="item.label" class="stat">
            <span class="label">{{ item.label }}</span>
            <span class="value">{{ item.value }}</span>
          </div>
        </div>
        <div class="matrices">
          <article>
            <h3>Q</h3>
            <pre>{{ result.qText }}</pre>
          </article>
          <article>
            <h3>R</h3>
            <pre>{{ result.rText }}</pre>
          </article>
        </div>
      </section>
    </main>
  </div>
</template>
