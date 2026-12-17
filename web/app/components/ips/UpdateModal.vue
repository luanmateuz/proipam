<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'
import type { AllocationStatus, IPAllocation } from '~/types'

const api = useApi()

const props = defineProps<{
  allocation: IPAllocation
  subnetLabel?: string
}>()

const emit = defineEmits<{
  updated: []
}>()

const schema = z.object({
  ipAddress: z
    .ipv4({ error: 'Must be a valid IPv4 address' }),

  macAddress: z
    .string()
    .max(17, 'MAC address must not exceed 17 characters'),

  status: z
    .enum(['assigned', 'reserved'], { error: 'Status is required' }),

  hostname: z
    .string()
    .min(1, 'Hostname is required')
    .max(32, 'Hostname must not exceed 32 characters'),

  note: z
    .string()
    .max(128, 'Note must not exceed 128 characters')
})

type FormState = {
  ipAddress: string
  macAddress: string
  status: AllocationStatus
  hostname: string
  note: string
}

type Schema = z.output<typeof schema>

const toast = useToast()
const formErrors = ref<FormError[]>([])

const {
  getFormErrors,
  handleApiError
} = useApiError()

const isUpdateModal = ref(false)
const loading = ref(false)

const statusItems = [
  { value: 'assigned', label: 'Assigned' },
  { value: 'reserved', label: 'Reserved' }
]

function initialState(): FormState {
  return {
    ipAddress: props.allocation.ipAddress,
    macAddress: props.allocation.macAddress || '',
    status: props.allocation.status,
    hostname: props.allocation.hostname,
    note: props.allocation.note || ''
  }
}

const updatedAllocation = ref<FormState>(initialState())

function resetForm() {
  updatedAllocation.value = initialState()
  formErrors.value = []
}

async function updateAllocation(event: FormSubmitEvent<Schema>) {
  formErrors.value = []
  loading.value = true

  try {
    await api(`/api/v1/ips/${props.allocation.id}`, {
      method: 'PUT',
      body: event.data
    })

    isUpdateModal.value = false

    toast.add({
      title: 'Success',
      description: `IP ${event.data.ipAddress} updated`,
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
  () => props.allocation,
  () => {
    if (!isUpdateModal.value) {
      resetForm()
    }
  },
  { deep: true }
)

watch(isUpdateModal, (open) => {
  if (open) {
    resetForm()
  }
})
</script>

<template>
  <UModal
    v-model:open="isUpdateModal"
    title="Update IP Allocation"
    description="The subnet cannot be changed. To move the address to another subnet, release it and allocate again.">
    <slot :open="() => (isUpdateModal = true)">
    <UButton
label="Edit"
icon="i-lucide-pencil"
color="info"
variant="outline"
class="cursor-pointer mr-2" />
    </slot>

    <template #body>
      <UForm
        :schema="schema"
        :state="updatedAllocation"
        :errors="formErrors"
        class="space-y-4"
        @submit="updateAllocation">
        <!-- Subnet (readonly) -->
        <UFormField v-if="subnetLabel" label="Subnet" name="subnet">
          <UInput
            :model-value="subnetLabel"
            disabled
            class="w-full font-mono" />
        </UFormField>

        <!-- IP address -->
        <UFormField
          label="IP Address"
          name="ipAddress"
          required
          hint="Must stay inside the subnet, and not be its network or broadcast address">
          <UInput
            v-model="updatedAllocation.ipAddress"
            placeholder="e.g., 192.168.1.10"
            class="w-full font-mono" />
        </UFormField>

        <!-- Hostname -->
        <UFormField label="Hostname" name="hostname" required>
          <UInput
            v-model="updatedAllocation.hostname"
            placeholder="e.g., server01"
            class="w-full" />
        </UFormField>

        <!-- Status -->
        <UFormField label="Status" name="status" required>
          <USelectMenu
            v-model="updatedAllocation.status"
            :items="statusItems"
            label-key="label"
            value-key="value"
            class="w-full" />
        </UFormField>

        <!-- MAC address -->
        <UFormField label="MAC Address" name="macAddress" hint="Optional">
          <UInput
            v-model="updatedAllocation.macAddress"
            placeholder="e.g., 00:11:22:33:44:55"
            class="w-full font-mono" />
        </UFormField>

        <!-- Note -->
        <UFormField label="Note" name="note" hint="Optional">
          <UTextarea
            v-model="updatedAllocation.note"
            placeholder="What is this address used for?"
            class="w-full" />
        </UFormField>

        <!-- Actions -->
        <div class="flex justify-end gap-2">
          <UButton
            label="Cancel"
            color="neutral"
            variant="subtle"
            :disabled="loading"
            @click="isUpdateModal = false" />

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
