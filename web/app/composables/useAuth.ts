import type { SessionResponse, AdminResponse, AuthStatusResponse } from '~/types'
import type { Ref } from 'vue'

const TOKEN_KEY = "proipam.token"

let sessionToken: Ref<string> | null = null

function useSessionToken(): Ref<string> {
  sessionToken ??= useLocalStorage<string>(TOKEN_KEY, '', { flush: 'sync' })
  return sessionToken
}

export function useAuth() {
  const token = useSessionToken()

  const enabled = useState<boolean | null>('auth.enabled', () => null)
  const admin = useState<AdminResponse | null>('auth.admin', () => null)

  const loggedIn = computed(() => token.value !== '')

  async function loadStatus(): Promise<boolean> {
    if (enabled.value === null) {
      const status = await $fetch<AuthStatusResponse>('/api/v1/auth/status')
      enabled.value = status.enabled
    }

    return enabled.value
  }

  async function login(username: string, password: string) {
    const session = await $fetch<SessionResponse>('/api/v1/auth/login', {
      method: "POST",
      body: { username, password }
    })

    token.value = session.token
    admin.value = null
  }

  function setToken(newToken: string) {
    token.value = newToken
  }

  function clearSession() {
    token.value = ''
    admin.value = null
  }

  function logout() {
    clearSession()
    navigateTo('/login')
  }

  return {
    token,
    enabled,
    admin,
    loggedIn,
    loadStatus,
    login,
    setToken,
    clearSession,
    logout
  }
}


