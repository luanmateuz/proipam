/**
 * Sends to the login page when authentication is enabled and there is no session.
 * An expired session is caught by useApi, on the first request that answers 401.
 */
export default defineNuxtRouteMiddleware(async (to) => {
  const { loadStatus, loggedIn } = useAuth()

  let enabled: boolean

  try {
    enabled = await loadStatus()
  } catch {
    // The API is down: let the page load and show its own error.
    return
  }

  if (!enabled) {
    return to.path === '/login' ? navigateTo('/') : undefined
  }

  if (to.path === '/login') {
    return loggedIn.value ? navigateTo('/') : undefined
  }

  if (!loggedIn.value) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }
})
