<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'
import type { AdminResponse, APITokenResponse, SessionResponse } from '~/types'

const api = useApi()
const toast = useToast()
const { enabled, admin, setToken } = useAuth()
const { getApiError, getFormErrors, handleApiError } = useApiError()

// bcrypt only uses the first 72 bytes, so the limit counts bytes, not characters.
const byteLength = (value: string) => new TextEncoder().encode(value).length

const passwordSchema = z.object({
  currentPassword: z.string().min(1, 'Current password is required'),
  newPassword: z
    .string()
    .min(8, 'Password must be at least 8 characters')
    .refine(value => byteLength(value) <= 72, 'Password must not exceed 72 bytes'),
  confirmPassword: z.string()
}).refine(data => data.newPassword === data.confirmPassword, {
  message: 'Passwords do not match',
  path: ['confirmPassword']
})

type PasswordSchema = z.output<typeof passwordSchema>

function emptyPasswordForm(): PasswordSchema {
  return { currentPassword: '', newPassword: '', confirmPassword: '' }
}

const passwordForm = ref<PasswordSchema>(emptyPasswordForm())
const passwordErrors = ref<FormError[]>([])
const changingPassword = ref(false)

const loading = ref(false)
const errorMessage = ref<string | null>(null)

// The API token is only known right after it is generated, it is never returned again.
const newAPIToken = ref<string | null>(null)
// The action is kept after the modal closes, so its text does not change while it fades out.
type TokenAction = 'generate' | 'regenerate' | 'disable'
const tokenAction = ref<TokenAction>('generate')
const tokenModalOpen = ref(false)
const tokenBusy = ref(false)

const { copy, copied } = useClipboard({ legacy: true })

const hasAPIToken = computed(() => admin.value?.apiToken != null)

onMounted(async () => {
  // Without authentication there is no administrator to manage.
  if (!enabled.value) {
    await navigateTo('/')
    return
  }

  await loadAdmin()
})

async function loadAdmin() {
  loading.value = true
  errorMessage.value = null

  try {
    admin.value = await api<AdminResponse>('/api/v1/auth/admin')
  } catch (error) {
    errorMessage.value = getApiError(error)?.message ?? 'Failed to load the administrator'
  } finally {
    loading.value = false
  }
}

async function changePassword(event: FormSubmitEvent<PasswordSchema>) {
  passwordErrors.value = []
  changingPassword.value = true

  try {
    const session = await api<SessionResponse>('/api/v1/auth/password', {
      method: 'PUT',
      body: {
        currentPassword: event.data.currentPassword,
        newPassword: event.data.newPassword
      }
    })

    // The change revoked every session, including this one: keep the new token.
    setToken(session.token)
    passwordForm.value = emptyPasswordForm()

    toast.add({
      title: 'Password changed',
      description: 'Every other session was signed out. The API token still works.',
      color: 'success'
    })

    await loadAdmin()
  } catch (error) {
    const errors = getFormErrors(error)

    if (errors.length > 0) {
      passwordErrors.value = errors
      return
    }

    handleApiError(error)
  } finally {
    changingPassword.value = false
  }
}

async function confirmTokenAction() {
  const action = tokenAction.value
  tokenBusy.value = true

  try {
    if (action === 'generate' || action === 'regenerate') {
      const created = await api<APITokenResponse>('/api/v1/auth/api-token', { method: 'POST' })
      newAPIToken.value = created.token

      toast.add({
        title: 'API token generated',
        description: 'Copy it now, it is not shown again.',
        color: 'success'
      })
    } else if (action === 'disable') {
      await api('/api/v1/auth/api-token', { method: 'DELETE' })
      newAPIToken.value = null

      toast.add({
        title: 'API token disabled',
        description: 'Applications using it can no longer reach the API.',
        color: 'success'
      })
    }

    tokenModalOpen.value = false
    await loadAdmin()
  } catch (error) {
    handleApiError(error)
  } finally {
    tokenBusy.value = false
  }
}

function askTokenAction(action: TokenAction) {
  tokenAction.value = action
  tokenModalOpen.value = true
}

const tokenModalText = computed(() => {
  if (tokenAction.value === 'disable') {
    return {
      title: 'Disable the API token?',
      description: 'Every application using it stops working immediately.',
      label: 'Disable',
      color: 'error' as const
    }
  }

  if (tokenAction.value === 'regenerate') {
    return {
      title: 'Regenerate the API token?',
      description: 'The current token stops working immediately. Applications must use the new one.',
      label: 'Regenerate',
      color: 'primary' as const
    }
  }

  return {
    title: 'Generate an API token?',
    description: 'The token gives full access to the API and never expires. It is shown only once.',
    label: 'Generate',
    color: 'primary' as const
  }
})

function formatDate(value: string) {
  return new Date(value).toLocaleString()
}
</script>

<template>
  <UDashboardPanel id="admin">
    <template #header>
      <UDashboardNavbar title="Administrator">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UAlert
v-if="errorMessage"
color="error"
variant="soft"
class="mb-4"
:title="errorMessage" />

      <div v-if="loading && !admin" class="flex h-64 items-center justify-center">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
      </div>

      <div v-else-if="admin" class="mx-auto w-full max-w-3xl space-y-6">
        <UAlert
v-if="admin.defaultPassword"
color="warning"
variant="soft"
icon="i-lucide-shield-alert"
          title="The default password is in use"
          description="Anyone who knows the default credentials can sign in. Change the password below." />

        <!-- Administrator -->
        <UCard>
          <template #header>
            <h3 class="text-lg font-semibold">
              Administrator
            </h3>
          </template>

          <p class="text-sm font-medium text-muted">
            Username
          </p>
          <p class="mt-1 font-mono">
            {{ admin.username }}
          </p>
          <p class="mt-2 text-xs text-muted">
            The username comes from auth.username in the config file.
          </p>
        </UCard>

        <!-- Password -->
        <UCard>
          <template #header>
            <div>
              <h3 class="text-lg font-semibold">
                Change password
              </h3>
              <p class="mt-1 text-sm text-muted">
                Every other session is signed out. The API token keeps working.
              </p>
            </div>
          </template>

          <UForm
:schema="passwordSchema"
:state="passwordForm"
:errors="passwordErrors"
class="space-y-4"
            @submit="changePassword">
            <UFormField label="Current password" name="currentPassword" required>
              <UInput
v-model="passwordForm.currentPassword"
type="password"
autocomplete="current-password"
                class="w-full" />
            </UFormField>

            <UFormField label="New password" name="newPassword" required>
              <UInput
v-model="passwordForm.newPassword"
type="password"
autocomplete="new-password"
class="w-full" />
            </UFormField>

            <UFormField label="Confirm new password" name="confirmPassword" required>
              <UInput
v-model="passwordForm.confirmPassword"
type="password"
autocomplete="new-password"
                class="w-full" />
            </UFormField>

            <div class="flex justify-end">
              <UButton
type="submit"
label="Change password"
icon="i-lucide-key-round"
:loading="changingPassword" />
            </div>
          </UForm>
        </UCard>

        <!-- API token -->
        <UCard>
          <template #header>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h3 class="text-lg font-semibold">
                  API Token
                </h3>
                <p class="mt-1 text-sm text-muted">
                  For scripts and other applications. It never expires and there is only one.
                </p>
              </div>

              <UBadge v-if="hasAPIToken" color="success" variant="subtle">
                Active
              </UBadge>
              <UBadge v-else color="neutral" variant="subtle">
                Not configured
              </UBadge>
            </div>
          </template>

          <div class="space-y-4">
            <p v-if="admin.apiToken" class="text-sm text-muted">
              Generated {{ formatDate(admin.apiToken.createdAt) }}.
            </p>

            <!-- Shown once, right after the token is generated -->
            <div v-if="newAPIToken" class="space-y-3 rounded-lg bg-elevated/50 p-3">
              <UAlert
color="warning"
variant="subtle"
title="Copy the token now"
                description="It is not stored and cannot be shown again." />

              <div class="flex gap-2">
                <UInput
:model-value="newAPIToken"
readonly
class="w-full font-mono"
                  @focus="($event.target as HTMLInputElement).select()" />

                <UButton
:icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
:label="copied ? 'Copied' : 'Copy'"
                  color="neutral"
variant="outline"
@click="copy(newAPIToken)" />
              </div>

              <div class="flex justify-end">
                <UButton
label="Done"
color="neutral"
variant="ghost"
@click="newAPIToken = null" />
              </div>
            </div>

            <div class="flex justify-end gap-2">
              <UButton
v-if="hasAPIToken"
label="Disable"
icon="i-lucide-ban"
color="error"
variant="outline"
                @click="askTokenAction('disable')" />

              <UButton
:label="hasAPIToken ? 'Regenerate' : 'Generate token'"
                :icon="hasAPIToken ? 'i-lucide-refresh-cw' : 'i-lucide-key-round'"
                @click="askTokenAction(hasAPIToken ? 'regenerate' : 'generate')" />
            </div>
          </div>
        </UCard>
      </div>

      <UModal v-model:open="tokenModalOpen" :title="tokenModalText.title" :description="tokenModalText.description">
        <template #body>
          <div class="flex justify-end gap-2">
            <UButton
label="Cancel"
color="neutral"
variant="subtle"
:disabled="tokenBusy"
              @click="tokenModalOpen = false" />

            <UButton
:label="tokenModalText.label"
:color="tokenModalText.color"
:loading="tokenBusy"
              @click="confirmTokenAction" />
          </div>
        </template>
      </UModal>
    </template>
  </UDashboardPanel>
</template>
