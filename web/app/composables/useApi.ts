export function useApi() {
  const { token, clearSession } = useAuth()

  return $fetch.create({
    onRequest({ options }) {
      if (!token.value) {
        return
      }

      const headers = new Headers(options.headers)
      headers.set('Authorization', `Bearer ${token.value}`)
      options.headers = headers
    },

    onResponseError({ response }) {
      if (response.status == 401) {
        clearSession()
        navigateTo('/login')
      }
    }
  })
}

