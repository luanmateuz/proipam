<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'

const api = useApi()

const props = defineProps<{
  subnet: {
    id: number
    name: string
    network: string
    cidr: number
    vlanId: number
    description: string
  }
}>()

const emit = defineEmits<{
  updated: []
}>()

const schema = z.object({
  name: z
    .string()
    .min(1, 'Subnet name is required')
    .max(100, 'Subnet name must not exceed 100 characters'),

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
  name: string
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

const isUpdateSubnetModal = ref(false)
const loading = ref(false)

const updateSubnet = ref<FormState>({
  name: props.subnet.name,
  vlanId: props.subnet.vlanId != null ? String(props.subnet.vlanId) : '',
  description: props.subnet.description || ''
})

function resetForm() {
  updateSubnet.value = {
    name: props.subnet.name,
    vlanId: props.subnet.vlanId != null ? String(props.subnet.vlanId) : '',
    description: props.subnet.description || ''
  }

  formErrors.value = []
}

async function updateSubnetSubmit(
  event: FormSubmitEvent<Schema>
) {
  formErrors.value = []
  loading.value = true

  try {
    await api(`/api/v1/subnets/${props.subnet.id}`, {
      method: 'PUT',
      body: event.data
    })

    isUpdateSubnetModal.value = false

    toast.add({
      title: 'Success',
      description: `Subnet "${event.data.name}" updated`,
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
  () => props.subnet,
  () => {
    if (!isUpdateSubnetModal.value) {
      resetForm()
    }
  },
  { deep: true }
)

watch(isUpdateSubnetModal, (open) => {
  if (open) {
    resetForm()
  }
})
</script>

<template>
  <UModal
    v-model:open="isUpdateSubnetModal"
    title="Update Subnet"
    description="Update subnet details (network and CIDR cannot be changed)">
    <UButton
      label="Edit"
      icon="i-lucide-pencil"
      color="info"
      variant="outline"
      class="cursor-pointer mr-2" />

    <template #body>
      <UForm
        :schema="schema"
        :state="updateSubnet"
        :errors="formErrors"
        class="space-y-4"
        @submit="updateSubnetSubmit">
        <!-- Network (readonly) -->
        <UFormField label="Network" name="network">
          <UInput
            :model-value="`${subnet.network}/${subnet.cidr}`"
            disabled
            class="w-full" />
        </UFormField>

        <!-- Name -->
        <UFormField label="Name" name="name" required>
          <UInput v-model="updateSubnet.name" placeholder="e.g., Production Subnet" class="w-full" />
        </UFormField>

        <!-- VLAN ID -->
        <UFormField label="VLAN ID" name="vlanId" hint="Optional (1-4094)">
          <UInput
            v-model="updateSubnet.vlanId"
            class="w-full"
            type="number"
            min="1"
            max="4094"
            placeholder="e.g., 100" />
        </UFormField>

        <!-- Description -->
        <UFormField label="Description" name="description" hint="Optional">
          <UTextarea v-model="updateSubnet.description" placeholder="Description about subnet" class="w-full" />
        </UFormField>

        <!-- Actions -->
        <div class="flex justify-end gap-2">
          <UButton
            label="Cancel"
            color="neutral"
            variant="subtle"
            :disabled="loading"
            @click="isUpdateSubnetModal = false" />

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
