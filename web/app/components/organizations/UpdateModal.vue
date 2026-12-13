<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'

const api = useApi()

const props = defineProps<{
  organization: {
    id: number
    name: string
    code: string
    description: string
    contact: string
    active: boolean
  }
}>()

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
    .max(100, 'Organization contact must not exceed 100 characters'),

  active: z.boolean()
})

type Schema = z.output<typeof schema>

const updateOrg = reactive<Schema>({
  name: props.organization.name,
  code: props.organization.code,
  description: props.organization.description || '',
  contact: props.organization.contact || '',
  active: props.organization.active
})

const isUpdateOrganizationModal = ref(false)

const formErrors = ref<FormError[]>([])

const {
  getFormErrors,
  handleApiError
} = useApiError()

const toast = useToast()

const emit = defineEmits<{
  updated: []
}>()

async function onSubmit(event: FormSubmitEvent<Schema>) {
  formErrors.value = []

  try {
    await api(`/api/v1/organizations/${props.organization.id}`, {
      method: 'PUT',
      body: event.data
    })

    emit('updated')

    isUpdateOrganizationModal.value = false

    toast.add({
      title: 'Success',
      description: `Updated organization "${event.data.name}"`,
      color: 'success'
    })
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
  <UModal v-model:open="isUpdateOrganizationModal" title="Update Organization">
    <UButton
label="Edit"
icon="i-heroicons-pencil"
color="info"
variant="outline"
class="cursor-pointer" />

    <template #body>
      <UForm
:schema="schema"
:state="updateOrg"
:errors="formErrors"
class="space-y-4"
@submit="onSubmit">
        <UFormField label="Name" name="name" required>
          <UInput v-model="updateOrg.name" class="w-full" />
        </UFormField>

        <UFormField label="Code" name="code" required>
          <UInput v-model="updateOrg.code" class="w-full" />
        </UFormField>

        <UFormField label="Contact" name="contact" hint="Optional">
          <UInput v-model="updateOrg.contact" class="w-full" />
        </UFormField>

        <UFormField label="Description" name="description" hint="Optional">
          <UTextarea v-model="updateOrg.description" class="w-full" />
        </UFormField>

        <UFormField label="Active" name="active">
          <USwitch v-model="updateOrg.active" />
        </UFormField>

        <div class="flex justify-end gap-2">
          <UButton
label="Cancel"
color="neutral"
variant="subtle"
@click="isUpdateOrganizationModal = false" />

          <UButton
label="Update"
color="primary"
variant="solid"
type="submit" />
        </div>
      </UForm>
    </template>
  </UModal>
</template>
