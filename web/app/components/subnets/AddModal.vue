<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'
import type { NetworkSummaryResponse, NetworksListResponse } from '~/types'

const api = useApi()
const { fetchAll } = useFetchAll()

const schema = z.object({
  networkId: z.unknown(),

  name: z
    .string()
    .min(1, 'Subnet name is required')
    .max(100, 'Subnet name must not exceed 100 characters'),

  network: z
    .ipv4(),

  cidr: z
    .number()
    .int()
    .min(8, 'Subnet CIDR must be at least 8')
    .max(30, 'Subnet CIDR must not exceed 30'),

  vlanId: z.preprocess(
    value => {
      if (value === '' || value === undefined || value === null) {
        return null
      }

      return Number(value)
    },
    z.number()
      .int('VLAN ID must be an integer')
      .min(1, 'VLAN ID must be at least 1')
      .max(4094, 'VLAN ID must not exceed 4094')
      .nullable()
  ),

  description: z
    .string()
    .max(256, 'Subnet description must not exceed 256 characters')
})

type FormState = {
  networkId: undefined | number
  name: string
  network: string
  cidr: number
  vlanId: string
  description: string
}

type Schema = z.output<typeof schema>

const toast = useToast()
const formErrors = ref<FormError[]>([])

const {
  getFormErrors,
  handleApiError
} = useApiError()

const isNewSubnetModal = ref(false)

const networks = ref<{ id: number; label: string }[]>([])

const newSubnet = ref<FormState>({
  networkId: undefined,
  name: '',
  network: '',
  cidr: 24,
  vlanId: '',
  description: ''
})

const emit = defineEmits<{
  created: []
}>()

watch(isNewSubnetModal, (open) => {
  if (open) {
    loadNetworks()
  }
})

function resetForm() {
  newSubnet.value = {
    networkId: undefined,
    name: '',
    network: '',
    cidr: 24,
    vlanId: '',
    description: ''
  }

  formErrors.value = []
}

async function loadNetworks() {
  try {
    const summaries = await fetchAll<NetworksListResponse, NetworkSummaryResponse>(
      '/api/v1/networks',
      response => response.networks
    )

    networks.value = summaries.map(summary => ({
      id: summary.network.id,
      label: `${summary.network.network}/${summary.network.cidr} - ${summary.network.description || 'No description'}`
    }))
  } catch (error) {
    handleApiError(error)
  }
}

async function createSubnet(
  event: FormSubmitEvent<Schema>
) {
  formErrors.value = []

  try {
    await api('/api/v1/subnets', {
      method: 'POST',
      body: event.data
    })

    isNewSubnetModal.value = false

    resetForm()

    toast.add({
      title: 'Success',
      description: `New subnet "${event.data.name}" added`,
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
  <UModal v-model:open="isNewSubnetModal" title="New Subnet" description="Add a new subnet to a network block">
    <UButton label="New Subnet" icon="i-lucide-plus" class="rounded-none" />

    <template #body>
      <UForm
:schema="schema"
:state="newSubnet"
:errors="formErrors"
class="space-y-4"
@submit="createSubnet">
        <!-- Network -->
        <UFormField label="Network Block" name="networkId" required>
          <USelectMenu
v-model="newSubnet.networkId"
:items="networks"
label-key="label"
value-key="id"
            placeholder="Select network block..."
class="w-full"
searchable />
        </UFormField>

        <!-- Name -->
        <UFormField label="Name" name="name" required>
          <UInput v-model="newSubnet.name" placeholder="e.g., Production Subnet" class="w-full" />
        </UFormField>

        <!-- Subnet Network -->
        <UFormField label="Subnet IP" name="network" required>
          <UInput v-model="newSubnet.network" placeholder="e.g., 10.0.1.0" class="w-full" />
        </UFormField>

        <!-- CIDR -->
        <UFormField
label="CIDR"
name="cidr"
type="number"
min="1"
max="32"
required
:hint="newSubnet.network && newSubnet.cidr
          ? `${newSubnet.network}/${newSubnet.cidr}`
          : undefined
          ">
          <UInput
v-model.number="newSubnet.cidr"
class="w-full"
type="number"
min="8"
max="30"
            placeholder="e.g., 24" />
        </UFormField>

        <!-- VLAN ID -->
        <UFormField label="VLAN ID" name="vlanId" hint="Optional (1-4094)">
          <UInput
v-model="newSubnet.vlanId"
class="w-full"
type="number"
min="1"
max="4094"
placeholder="e.g., 100" />
        </UFormField>

        <!-- Description -->
        <UFormField label="Description" name="description" hint="Optional">
          <UTextarea v-model="newSubnet.description" placeholder="Description about subnet" class="w-full" />
        </UFormField>

        <!-- Actions -->
        <div class="flex justify-end gap-2">
          <UButton
label="Cancel"
color="neutral"
variant="subtle"
@click="isNewSubnetModal = false" />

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
