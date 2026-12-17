<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'
import type { Organization } from '~/types'

const api = useApi()

const props = defineProps<{
  network: {
    id: number
    organizationId: number | undefined
    network: string
    cidr: number
    description: string
    tags: string[]
  }
}>()

const emit = defineEmits<{
  updated: []
}>()

const schema = z.object({
  organizationId: z.unknown(),

  network: z
    .ipv4(),

  cidr: z
    .number()
    .int()
    .min(8, 'Network CIDR must be at least 8')
    .max(30, 'Network CIDR must not exceed 30'),

  description: z
    .string()
    .max(256, 'Network description must not exceed 256 characters'),

  tags: z
    .string()
    .transform(value =>
      value
        .split(',')
        .map(tag => tag.trim())
        .filter(tag => tag.length > 0)
    )
    .pipe(
      z.array(z.string()).max(
        10,
        'Network tags must not exceed 10 tags.'
      )
    )
})

type FormState = {
  organizationId: undefined | number
  network: string
  cidr: number
  description: string
  tags: string
}

type Schema = z.output<typeof schema>

const toast = useToast()
const formErrors = ref<FormError[]>([])

const {
  getFormErrors,
  handleApiError
} = useApiError()

const isUpdateNetworkModal = ref(false)
const loading = ref(false)

const organizations = ref<Organization[]>([])

const updateNetworkBlock = ref<FormState>({
  organizationId: props.network.organizationId,
  network: props.network.network,
  cidr: props.network.cidr,
  description: props.network.description || '',
  tags: props.network.tags.join(', ')
  // tags: Array.isArray(props.network.tags)
  //   ? props.network.tags.join(', ')
  //   : props.network.tags || ''
})

function resetForm() {
  updateNetworkBlock.value = {
    organizationId: props.network.organizationId,
    network: props.network.network,
    cidr: props.network.cidr,
    description: props.network.description || '',
    tags: props.network.tags.join(', ')
    // tags: Array.isArray(props.network.tags)
    // ? props.network.tags.join(', ')
    // : props.network.tags || ''
  }

  formErrors.value = []
}

async function loadOrganization() {
  const organizationId = props.network.organizationId

  if (organizationId == null) {
    organizations.value = []
    return
  }

  try {
    organizations.value = [
      await api<Organization>(
        `/api/v1/organizations/${organizationId}`
      )
    ]
  } catch (error) {
    handleApiError(error)
  }
}

async function updateNetworkBlockSubmit(
  event: FormSubmitEvent<Schema>
) {
  formErrors.value = []
  loading.value = true

  const data = {
    description: event.data.description,
    tags: event.data.tags
  }

  try {
    await api(`/api/v1/networks/${props.network.id}`, {
      method: 'PUT',
      body: data
    })

    isUpdateNetworkModal.value = false

    toast.add({
      title: 'Success',
      description: `Network block "${event.data.network}/${event.data.cidr}" updated`,
      color: 'success'
    })

    emit('updated')
  } catch (error) {
    const errors = getFormErrors(error)

    if (errors.length > 0) {
      formErrors.value = errors
      return
    }

    handleApiError(error)
  } finally {
    loading.value = false
  }
}

watch(
  () => props.network,
  () => {
    if (!isUpdateNetworkModal.value) {
      resetForm()
    }
  },
  { deep: true }
)

watch(isUpdateNetworkModal, (open) => {
  if (open) {
    resetForm()
    loadOrganization()
  }
})
</script>

<template>
  <UModal
v-model:open="isUpdateNetworkModal"
title="Update Network Block"
    description="Its not possible update Network/CIDR">
    <UButton
label="Edit"
icon="i-lucide-pencil"
color="info"
variant="outline"
class="cursor-pointer mr-2" />

    <template #body>
      <UForm
:schema="schema"
:state="updateNetworkBlock"
:errors="formErrors"
class="space-y-4"
        @submit="updateNetworkBlockSubmit">
        <!-- Organization -->
        <UFormField label="Organization" name="organizationId" required>
          <USelectMenu
v-model="updateNetworkBlock.organizationId"
disabled
:items="organizations"
label-key="name"
            value-key="id"
placeholder="Select organization..."
class="w-full"
searchable />
        </UFormField>

        <!-- Network -->
        <UFormField label="Network" name="network" required>
          <UInput
v-model="updateNetworkBlock.network"
disabled
placeholder="e.g., 10.0.0.0"
class="w-full" />
        </UFormField>

        <!-- CIDR -->
        <UFormField
label="CIDR"
name="cidr"
required
:hint="updateNetworkBlock.network && updateNetworkBlock.cidr
          ? `${updateNetworkBlock.network} / ${updateNetworkBlock.cidr}`
          : undefined
          ">
          <UInput
v-model.number="updateNetworkBlock.cidr"
disabled
class="w-full"
type="number"
min="8"
max="30"
            placeholder="e.g., 16" />
        </UFormField>

        <!-- Description -->
        <UFormField label="Description" name="description" hint="Optional">
          <UTextarea v-model="updateNetworkBlock.description" placeholder="Description about network" class="w-full" />
        </UFormField>

        <!-- Tags -->
        <UFormField label="Tags (comma-separated)" name="tags" hint="Optional">
          <UInput v-model="updateNetworkBlock.tags" class="w-full" placeholder="e.g., prod, cloud" />
        </UFormField>

        <!-- Actions -->
        <div class="flex justify-end gap-2">
          <UButton
label="Cancel"
color="neutral"
variant="subtle"
:disabled="loading"
            @click="isUpdateNetworkModal = false" />

          <UButton
label="Update"
color="primary"
variant="solid"
type="submit"
:loading="loading" />
        </div>
      </UForm>
    </template>
  </UModal>
</template>
