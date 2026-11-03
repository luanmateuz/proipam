<script setup lang="ts">
const open = ref(false)

const links = [{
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
}]
</script>

<template>
  <UDashboardGroup unit="rem">
    <UDashboardSidebar
id="default"
v-model:open="open"
collapsible
resizable
class="bg-elevated/25"
      :ui="{ footer: 'lg:border-t lg:border-default' }">
      <template #header>
        <!-- prototypeIPAM -->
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
