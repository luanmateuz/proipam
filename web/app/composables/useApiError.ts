import type { FormError } from '@nuxt/ui'

interface ApiErrorDetails {
  field?: string
  resource?: string
  rule?: string
}

interface ApiError {
  code: string
  message: string
  details?: ApiErrorDetails
}

interface ApiErrorResponse {
  error: ApiError
}

interface FetchError {
  data?: ApiErrorResponse
  status?: number
}

export function useApiError() {
  const toast = useToast()

  function getApiError(error: unknown): ApiError | null {
    const fetchError = error as FetchError

    return fetchError.data?.error ?? null
  }

  function getFormErrors(error: unknown): FormError[] {
    const apiError = getApiError(error)

    if (!apiError) {
      return []
    }

    if (
      apiError.code === 'VALIDATION_ERROR' &&
      apiError.details?.field
    ) {
      return [
        {
          name: apiError.details.field,
          message: apiError.message
        }
      ]
    }

    return []
  }

  function handleApiError(error: unknown) {
    const apiError = getApiError(error)

    if (!apiError) {
      toast.add({
        title: 'Error',
        description: 'An unexpected error occurred.',
        color: 'error'
      })

      return
    }

    switch (apiError.code) {
      case 'VALIDATION_ERROR':
        toast.add({
          title: 'Validation error',
          description: apiError.message,
          color: 'error'
        })
        break

      case 'CONFLICT':
        toast.add({
          title: 'Conflict',
          description: apiError.message,
          color: 'warning'
        })
        break

      case 'CORE_RULE_ERROR':
        toast.add({
          title: 'Cannot complete operation',
          description: apiError.message,
          color: 'error'
        })
        break

      case 'NOT_FOUND':
        toast.add({
          title: 'Not found',
          description: apiError.message,
          color: 'error'
        })
        break

      case 'INTERNAL_ERROR':
      default:
        toast.add({
          title: 'Error',
          description: 'An internal error occurred. Please try again later.',
          color: 'error'
        })
    }
  }

  return {
    getApiError,
    getFormErrors,
    handleApiError
  }
}
