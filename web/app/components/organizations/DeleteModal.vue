<script setup lang="ts">
withDefaults(defineProps<{
  name?: string
}>(), {
  name: 'Undefined'
})

const api = useApi()

const route = useRoute()
const toast = useToast()

const isDeleteOrganizationModal = ref(false)

const deleting = ref(false)

async function onSubmit() {
  deleting.value = true

  try {
    const id = route.params.id

    await api(`/api/v1/organizations/${id}`, {
      method: 'DELETE',
    })
    navigateTo('/organizations')
  } catch (error) {
    console.error('Failed to delete organization:', error)

    toast.add({
      title: 'Error',
      description: 'Failed to delete organization.',
      color: 'error'
    })
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <UModal
v-model:open="isDeleteOrganizationModal"
:title="`Delete ${name} organization`"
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
class="cursor-pointer"
          @click="isDeleteOrganizationModal = false" />
        <UButton
label="Delete"
color="error"
variant="solid"
class="cursor-pointer"
:loading="deleting"
          @click="onSubmit" />
      </div>
    </template>
  </UModal>
</template>
