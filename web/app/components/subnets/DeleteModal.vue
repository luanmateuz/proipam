<script setup lang="ts">
withDefaults(defineProps<{
  subnetName?: string
}>(), {
  subnetName: 'Undefined'
})

const api = useApi()

const route = useRoute()
const toast = useToast()

const isDeleteSubnetModal = ref(false)

const deleting = ref(false)

async function onSubmit() {
  deleting.value = true

  try {
    const id = route.params.id

    await api(`/api/v1/subnets/${id}`, {
      method: 'DELETE',
    })

    toast.add({
      title: 'Success',
      description: 'Subnet deleted successfully.',
      color: 'success'
    })

    navigateTo('/subnets')
  } catch (error) {
    console.error('Failed to delete subnet:', error)

    toast.add({
      title: 'Error',
      description: 'Failed to delete subnet.',
      color: 'error'
    })
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <UModal
    v-model:open="isDeleteSubnetModal"
    :title="`Delete the '${subnetName}' subnet?`"
    :description="`Are you sure? This action cannot be undone.`">
    <UButton
      label="Delete"
      icon="i-heroicons-trash"
      color="error"
      variant="outline"
      class="cursor-pointer" />

    <template #body>
      <div class="flex justify-end gap-2">
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          class="cursor-pointer rounded-none"
          @click="isDeleteSubnetModal = false" />
        <UButton
          label="Delete"
          color="error"
          variant="solid"
          loading-auto
          class="cursor-pointer"
          :loading="deleting"
          @click="onSubmit" />
      </div>
    </template>
  </UModal>
</template>
