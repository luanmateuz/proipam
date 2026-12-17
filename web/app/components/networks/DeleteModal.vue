<script setup lang="ts">
withDefaults(defineProps<{
  net?: string
}>(), {
  net: 'Undefined'
})

const api = useApi()

const route = useRoute()
const toast = useToast()

const isDeleteNetworkModal = ref(false)

const deleting = ref(false)

async function onSubmit() {
  deleting.value = true

  try {
    const id = route.params.id

    await api(`/api/v1/networks/${id}`, {
      method: 'DELETE',
    })
    navigateTo('/networks')
  } catch (error) {
    console.error('Failed to delete network:', error)

    toast.add({
      title: 'Error',
      description: 'Failed to delete network.',
      color: 'error'
    })
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <UModal
v-model:open="isDeleteNetworkModal"
:title="`Delete the '${net}' network block?`"
    :description="`Are you sure, this action cannot be undone.`">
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
          @click="isDeleteNetworkModal = false" />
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
