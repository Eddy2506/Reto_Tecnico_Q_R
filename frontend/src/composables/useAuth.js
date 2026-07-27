import { computed, ref } from 'vue'
import { issueToken } from '../api'

const TOKEN_KEY = 'access_token'

const accessToken = ref(sessionStorage.getItem(TOKEN_KEY) || '')

export function useAuth() {
  const isAuthenticated = computed(() => Boolean(accessToken.value))

  const tokenPreview = computed(() => {
    if (!accessToken.value) return ''
    return `${accessToken.value.slice(0, 18)}…`
  })

  async function login(username, password) {
    const data = await issueToken(username.trim(), password)
    accessToken.value = data.access_token
    sessionStorage.setItem(TOKEN_KEY, accessToken.value)
    return data
  }

  function logout() {
    accessToken.value = ''
    sessionStorage.removeItem(TOKEN_KEY)
  }

  function getToken() {
    return accessToken.value
  }

  return {
    accessToken,
    isAuthenticated,
    tokenPreview,
    login,
    logout,
    getToken,
  }
}
