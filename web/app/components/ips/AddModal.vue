<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'
import type { AllocationStatus, SubnetsResponse } from '~/types'

const api = useApi()

const props = defineProps<{
  subnetId?: number
  ipAddress?: string
}>()

const emit = defineEmits<{
  created: []
}>()

const schema = z.object({
  subnetId: z
    .number({ error: 'Subnet is required' })
    .int()
    .positive('Subnet is required'),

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
  subnetId: number | undefined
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

const isAllocateModal = ref(false)
const loading = ref(false)

const subnets = ref<{ id: number, label: string }[]>([])

const statusItems = [
  { value: 'assigned', label: 'Assigned' },
  { value: 'reserved', label: 'Reserved' }
]

function initialState(): FormState {
  return {
    subnetId: props.subnetId,
    ipAddress: props.ipAddress ?? '',
    macAddress: '',
    status: 'assigned',
    hostname: '',
    note: ''
  }
}

const newAllocation = ref<FormState>(initialState())

const selectedSubnetLabel = computed(() => {
  if (newAllocation.value.subnetId == null) {
    return undefined
  }

  return subnets.value.find(
    subnet => subnet.id === newAllocation.value.subnetId
  )?.label
})

onMounted(() => {
  loadSubnets()
})

function resetForm() {
  newAllocation.value = initialState()
  formErrors.value = []
}

async function loadSubnets() {
  try {
    const response = await api<SubnetsResponse>(
      '/api/v1/subnets?page=1&limit=100'
    )

    subnets.value = (response.subnets || []).map(summary => ({
      id: summary.subnet.id,
      label: `${summary.subnet.cidrNotation} - ${summary.subnet.name || 'Unnamed'}`
    }))
  } catch (error) {
    handleApiError(error)
  }
}

async function allocateIP(event: FormSubmitEvent<Schema>) {
  formErrors.value = []
  loading.value = true

  try {
    await api('/api/v1/ips', {
      method: 'POST',
      body: event.data
    })

    isAllocateModal.value = false
    resetForm()

    toast.add({
      title: 'Success',
      description: `IP ${event.data.ipAddress} allocated to ${event.data.hostname}`,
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
  } finally {
    loading.value = false
  }
}

watch(isAllocateModal, (open) => {
  if (open) {
    resetForm()
  }
})
</script>

<template>
  <UModal
    v-model:open="isAllocateModal"
    title="Allocate IP"
    description="Reserve or assign an IPv4 address inside a subnet">
    <slot :open="() => (isAllocateModal = true)">
      <UButton label="Allocate IP" icon="i-lucide-plus" />
    </slot>

    <template #body>
      <UForm
        :schema="schema"
        :state="newAllocation"
        :errors="formErrors"
        class="space-y-4"
        @submit="allocateIP">
        <!-- Subnet -->
        <UFormField
          label="Subnet"
          name="subnetId"
          required
          :hint="selectedSubnetLabel">
          <USelectMenu
            v-model="newAllocation.subnetId"
            :items="subnets"
            :disabled="props.subnetId != null"
            label-key="label"
            value-key="id"
            placeholder="Select subnet..."
            class="w-full"
            searchable />
        </UFormField>

        <!-- IP address -->
        <UFormField
          label="IP Address"
          name="ipAddress"
          required
          hint="Must be inside the subnet, and not its network or broadcast address">
          <UInput
            v-model="newAllocation.ipAddress"
            placeholder="e.g., 192.168.1.10"
            class="w-full font-mono" />
        </UFormField>

        <!-- Hostname -->
        <UFormField label="Hostname" name="hostname" required>
          <UInput
            v-model="newAllocation.hostname"
            placeholder="e.g., server01"
            class="w-full" />
        </UFormField>

        <!-- Status -->
        <UFormField label="Status" name="status" required>
          <USelectMenu
            v-model="newAllocation.status"
            :items="statusItems"
            label-key="label"
            value-key="value"
            class="w-full" />
        </UFormField>

        <!-- MAC address -->
        <UFormField label="MAC Address" name="macAddress" hint="Optional">
          <UInput
            v-model="newAllocation.macAddress"
            placeholder="e.g., 00:11:22:33:44:55"
            class="w-full font-mono" />
        </UFormField>

        <!-- Note -->
        <UFormField label="Note" name="note" hint="Optional">
          <UTextarea
            v-model="newAllocation.note"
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
            @click="isAllocateModal = false" />

          <UButton
            label="Allocate"
            color="primary"
            variant="solid"
            type="submit"
            :loading="loading" />
        </div>
      </UForm>
    </template>
  </UModal>
</template>
