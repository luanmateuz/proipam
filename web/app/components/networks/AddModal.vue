<script setup lang="ts">
import * as z from 'zod'
import type { FormError, FormSubmitEvent } from '@nuxt/ui'
import type { Organization, OrganizationsResponse } from '~/types'

const api = useApi()
const { fetchAll } = useFetchAll()

const schema = z.object({
  organizationId: z.unknown(),
  // .number()
  // .nonnegative(),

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

const isNewNetworkModal = ref(false)

const organizations = ref<Organization[]>([])

const newNetworkBlock = ref<FormState>({
  organizationId: undefined,
  network: '',
  cidr: 16,
  description: '',
  tags: ''
})

const emit = defineEmits<{
  created: []
}>()

watch(isNewNetworkModal, (open) => {
  if (open) {
    loadOrganizations()
  }
})

function resetForm() {
  newNetworkBlock.value = {
    organizationId: undefined,
    network: '',
    cidr: 16,
    description: '',
    tags: ''
  }

  formErrors.value = []
}

async function loadOrganizations() {
  try {
    organizations.value = await fetchAll<OrganizationsResponse, Organization>(
      '/api/v1/organizations',
      response => response.organizations
    )
  } catch (error) {
    handleApiError(error)
  }
}

async function createNetworkBlock(
  event: FormSubmitEvent<Schema>
) {
  formErrors.value = []

  try {
    await api('/api/v1/networks', {
      method: 'POST',
      body: event.data
    })

    isNewNetworkModal.value = false

    resetForm()

    toast.add({
      title: 'Success',
      description: `New network block "${event.data.network}/${event.data.cidr}" added`,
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
  <UModal v-model:open="isNewNetworkModal" title="New Network Block" description="Add a new network block">
    <UButton label="New Network" icon="i-lucide-plus" class="rounded-none" />

    <template #body>
      <UForm
:schema="schema"
:state="newNetworkBlock"
:errors="formErrors"
class="space-y-4"
        @submit="createNetworkBlock">
        <!-- Organization -->
        <UFormField label="Organization" name="organizationId" required>
          <USelectMenu
v-model="newNetworkBlock.organizationId"
:items="organizations"
label-key="name"
value-key="id"
            placeholder="Select organization..."
class="w-full"
searchable />
        </UFormField>

        <!-- Network -->
        <UFormField label="Network" name="network" required>
          <UInput v-model="newNetworkBlock.network" placeholder="e.g., 10.0.0.0" class="w-full" />
        </UFormField>

        <!-- CIDR -->
        <UFormField
label="CIDR"
name="cidr"
required
:hint="newNetworkBlock.network && newNetworkBlock.cidr
          ? `${newNetworkBlock.network} / ${newNetworkBlock.cidr}`
          : undefined
          ">
          <UInput
v-model.number="newNetworkBlock.cidr"
class="w-full"
type="number"
min="8"
max="30"
            placeholder="e.g., 16" />
        </UFormField>

        <!-- Description -->
        <UFormField label="Description" name="description" hint="Optional">
          <UTextarea
v-model="newNetworkBlock.description"
placeholder="Description about organization"
            class="w-full" />
        </UFormField>

        <!-- Tags -->
        <UFormField label="Tags (comma-separated)" name="tags" hint="Optional">
          <UInput v-model="newNetworkBlock.tags" class="w-full" placeholder="e.g., prod, cloud" />
        </UFormField>

        <!-- Actions -->
        <div class="flex justify-end gap-2">
          <UButton
label="Cancel"
color="neutral"
variant="subtle"
@click="isNewNetworkModal = false" />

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
