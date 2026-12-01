<script setup lang="ts">
const props = withDefaults(defineProps<{
  id: number
  ipAddress: string
  hostname?: string
  redirectTo?: string
}>(), {
  hostname: '',
  redirectTo: undefined
})

const api = useApi()

const emit = defineEmits<{
  released: []
}>()

const toast = useToast()
const { handleApiError } = useApiError()

const isReleaseModal = ref(false)
const releasing = ref(false)

async function releaseIP() {
  releasing.value = true

  try {
    await api(`/api/v1/ips/${props.id}`, {
      method: 'DELETE'
    })

    isReleaseModal.value = false

    toast.add({
      title: 'Success',
      description: `IP ${props.ipAddress} released`,
      color: 'success'
    })

    emit('released')

    if (props.redirectTo) {
      navigateTo(props.redirectTo)
    }
  } catch (error) {
    handleApiError(error)
  } finally {
    releasing.value = false
  }
}
</script>

<template>
  <UModal
    v-model:open="isReleaseModal"
    :title="`Release ${ipAddress}?`"
    description="The allocation record is deleted and the IP Address becomes available again. This cannot be undone.">
    <slot :open="() => (isReleaseModal = true)">
      <UButton
        label="Release"
        icon="i-heroicons-trash"
        color="error"
        variant="outline" />
    </slot>

    <template #body>
      <div class="space-y-4">
        <p v-if="hostname" class="text-sm text-muted">
          Currently allocated to <span class="font-medium">{{ hostname }}</span>.
        </p>

        <div class="flex justify-end gap-2">
          <UButton
            label="Cancel"
            color="neutral"
            variant="subtle"
            :disabled="releasing"
            @click="isReleaseModal = false" />

          <UButton
            label="Release"
            color="error"
            variant="solid"
            :loading="releasing"
            @click="releaseIP" />
        </div>
      </div>
    </template>
  </UModal>
</template>
