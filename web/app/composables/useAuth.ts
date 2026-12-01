import type { SessionResponse, AdminResponse, AuthStatusResponse} from '~/types'

const TOKEN_KEY = "proipam.token"

export function useAuth() {
  const token = useLocalStorage<string>(TOKEN_KEY, '')

  const enabled = useState<boolean|null>('auth.enabled', () => null)
  const admin = useState<AdminResponse | null>('auth.admin', () => null)

  const loggedIn = computed(() => token.value !== '')

  async function loadStatus(): Promise<boolean> {
    if (enabled.value === null) {
      const status = await $fetch<AuthStatusResponse>('/api/v1/auth/status')
      enabled.value = status.enabled
    }

    return enabled.value
  }

  async function login(username:string, password: string) {
    const session = await $fetch<SessionResponse>('/api/v1/auth/login', {
      method: "POST",
      body: {username, password}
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


