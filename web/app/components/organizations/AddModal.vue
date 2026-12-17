<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'

const api = useApi()

const schema = z.object({
  name: z
    .string()
    .min(2, 'Organization name must be at least 2 characters')
    .max(64, 'Organization name must not exceed 64 characters'),

  code: z
    .string()
    .trim()
    .toUpperCase()
    .min(2, 'Organization code must be at least 2 characters')
    .max(10, 'Organization code must not exceed 10 characters')
    .regex(
    /^[A-Z0-9](?:[A-Z0-9-]*[A-Z0-9])?$/,
    'Organization code must contain only letters, numbers, and hyphens'
    ),

  description: z
    .string()
    .max(256, 'Organization description must not exceed 256 characters'),

  contact: z
    .string()
    .max(100, 'Organization contact must not exceed 100 characters')
})

type Schema = z.output<typeof schema>

const newOrg = ref<Schema>({
  name: '',
  code: '',
  description: '',
  contact: ''
})


const isNewOrganizationModal = ref(false)

const toast = useToast()
const formErrors = ref<FormError[]>([])

const {
  getFormErrors,
  handleApiError
} = useApiError()

const emit = defineEmits<{
  created: []
}>()

function resetForm() {
  newOrg.value = {
    name: '',
    code: '',
    description: '',
    contact: ''
  }

  formErrors.value = []
}

async function onSubmit(event: FormSubmitEvent<Schema>) {
  formErrors.value = []

  try {
    await api('/api/v1/organizations', {
      method: 'POST',
      body: event.data
    })

    isNewOrganizationModal.value = false

    resetForm()

    toast.add({
      title: 'Success',
      description: `New organization "${event.data.name}" added`,
      color: 'success'
    })

    emit('created')
  } catch (error) {
    const errors = getFormErrors(error)

    if (errors.length > 0) {
      formErrors.value = errors
      return
    }

    handleApiError(error)
  }
}
</script>

<template>
  <UModal v-model:open="isNewOrganizationModal" title="New Organization" description="Add a new organization">
    <UButton label="New Organization" icon="i-lucide-plus" />

    <template #body>
      <UForm
:schema="schema"
:state="newOrg"
:errors="formErrors"
class="space-y-4"
@submit="onSubmit">
        <UFormField label="Name" name="name" required>
          <UInput v-model="newOrg.name" placeholder="Organization A" class="w-full" />
        </UFormField>

        <UFormField label="Code" name="code" required>
          <UInput v-model="newOrg.code" placeholder="ORG-A" class="w-full" />
        </UFormField>

        <UFormField label="Contact" name="contact" hint="Optional">
          <UInput v-model="newOrg.contact" placeholder="Resposable" class="w-full" />
        </UFormField>

        <UFormField label="Description" name="description" hint="Optional">
          <UTextarea v-model="newOrg.description" placeholder="Description about organization" class="w-full" />
        </UFormField>

        <div class="flex justify-end gap-2">
          <UButton
label="Cancel"
color="neutral"
variant="subtle"
@click="isNewOrganizationModal = false" />

          <UButton
label="Create"
color="primary"
variant="solid"
type="submit" />
        </div>
      </UForm>
    </template>
  </UModal>
</template>
