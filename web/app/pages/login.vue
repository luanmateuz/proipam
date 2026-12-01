<script setup lang="ts">
import * as z from 'zod'
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

definePageMeta({
  layout: false
})

const schema = z.object({
  username: z.string().min(1, 'Username is required'),
  password: z.string().min(1, 'Password is required')
})

type Schema = z.output<typeof schema>

const route = useRoute()
const { login } = useAuth()
const { getApiError, handleApiError } = useApiError()

const errorMessage = ref<string | null>(null)

const fields: AuthFormField[] = [
  {
    name: 'username',
    type: 'text',
    label: 'Username',
    placeholder: 'Enter your username',
    autocomplete: 'username',
    required: true
  },
  {
    name: 'password',
    type: 'password',
    label: 'Password',
    placeholder: 'Enter your password',
    autocomplete: 'current-password',
    required: true
  }
]

/**
 * Only a path of this application, never another site (open redirect).
 */
function redirectTarget(): string {
  const redirect = route.query.redirect

  if (
    typeof redirect === 'string'
    && redirect.startsWith('/')
    && !redirect.startsWith('//')
  ) {
    return redirect
  }

  return '/'
}

async function onSubmit(event: FormSubmitEvent<Schema>) {
  errorMessage.value = null

  try {
    await login(event.data.username, event.data.password)
    await navigateTo(redirectTarget())
  } catch (error) {
    if (getApiError(error)?.code === 'UNAUTHORIZED') {
      errorMessage.value = 'Invalid username or password.'
      return
    }

    handleApiError(error)
  }
}
</script>

<template>
  <main class="flex min-h-screen w-full items-center justify-center bg-elevated/25 p-4">
    <UCard class="w-full max-w-sm">
      <template #header>
        <div class="space-y-1 text-center">
          <h1 class="text-xl font-semibold">
            proIPAM
          </h1>
        </div>
      </template>

      <UAuthForm
:schema="schema"
:fields="fields"
title="Login"
description="Sign in as the administrator."
        icon="i-lucide-user"
:submit="{ label: 'Sign In', block: true }"
@submit="onSubmit">
        <template #validation>
          <UAlert
v-if="errorMessage"
color="error"
variant="soft"
:title="errorMessage" />
        </template>
      </UAuthForm>
    </UCard>
  </main>
</template>
