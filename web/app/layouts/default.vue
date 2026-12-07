<script setup lang="ts">
const open = ref(false)
const { enabled } = useAuth()

const ipamLinks = [{
  label: 'Dashboard',
  icon: 'i-heroicons-chart-bar',
  to: '/',
  onSelect: () => {
    open.value = false
  }
}, {
  label: 'Organizations',
  icon: 'i-heroicons-building-office',
  to: '/organizations',
  onSelect: () => {
    open.value = false
  }
}, {
  label: 'Networks',
  icon: 'i-lucide-network',
  to: '/networks',
  onSelect: () => {
    open.value = false
  }
}, {
  label: 'Subnets',
  icon: 'i-heroicons-queue-list',
  to: '/subnets',
  onSelect: () => {
    open.value = false
  }
}, {
  label: 'IP Allocations',
  icon: 'i-heroicons-arrows-right-left',
  to: '/ips',
  onSelect: () => {
    open.value = false
  }
}, {
  label: 'Audit Logs',
  icon: 'i-lucide-scroll-text',
  to: '/audit',
  onSelect: () => {
    open.value = false
  }
}]

// Administrator page exists only when authenticated is enabled.
const links = computed(() => enabled.value ? [...ipamLinks, {
  label: 'Administrator',
  icon: 'i-lucide-user-cog',
  to: '/admin',
  onSelect: () => {
    open.value = false
  }
}] : ipamLinks)
</script>

<template>
  <UDashboardGroup unit="rem">
    <UDashboardSidebar
id="default"
v-model:open="open"
collapsible
resizable
class="bg-elevated/25"
      :ui="{
        header: 'lg:border-b lg:border-default',
        footer: 'lg:border-t lg:border-default'
      }">
      <template #header="{ collapsed }">
        <NuxtLink
          to="/"
          aria-label="proIPAM"
          :class="['text-lg font-bold text-highlighted', collapsed ? 'mx-auto' : 'mx-2']">
          {{ collapsed ? 'p' : 'prototypeIPAM' }}
        </NuxtLink>
      </template>

      <template #default="{ collapsed }">
        <UNavigationMenu
:collapsed="collapsed"
:items="links"
orientation="vertical"
tooltip
popover />
      </template>

      <template #footer="{ collapsed }">
        <UserMenu :collapsed="collapsed" />
      </template>
    </UDashboardSidebar>

    <slot />

  </UDashboardGroup>
</template>
