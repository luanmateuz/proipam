<script setup lang="ts">
</script>

<template>
  <UDashboardPanel id="dashboard">
    <template #header>
      <UDashboardNavbar title="Dashboard">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>

      </UDashboardNavbar>
    </template>

    <template #body>
      <div class="flex flex-wrap items-center justify-between gap-1.5">
        <h3 class="text-lg font-semibold">Stats</h3>

        <UButton
label="Refresh"
color="neutral"
variant="ghost"
icon="i-heroicons-arrow-path"
class="cursor-pointer" />
      </div>

      <UDashboardPanel>
        <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4 mb-8">

          <!-- Organizations -->
          <UCard class="rounded-none">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm text-gray-500 dark:text-gray-400">Total Organizations</p>
                <p class="font-bold">7</p>
              </div>
              <UIcon name="i-heroicons-building-office" class="w-8 h-8 text-blue-500" />
            </div>
          </UCard>

          <!-- Network Blocks -->
          <UCard class="rounded-none">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm text-gray-500 dark:text-gray-400">Network Blocks</p>
                <p class="font-bold">11</p>
              </div>
              <UIcon name="i-heroicons-building-office" class="w-8 h-8 text-blue-500" />
            </div>
          </UCard>

          <!-- Total Subnets -->
          <UCard class="rounded-none">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm text-gray-500 dark:text-gray-400">Total Subnets</p>
                <p class="font-bold">51</p>
              </div>
              <UIcon name="i-heroicons-building-office" class="w-8 h-8 text-blue-500" />
            </div>
          </UCard>

          <!-- IP Allocations -->
          <UCard class="rounded-none">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm text-gray-500 dark:text-gray-400">IP Allocations</p>
                <p class="font-bold">182</p>
              </div>
              <UIcon name="i-heroicons-building-office" class="w-8 h-8 text-blue-500" />
            </div>
          </UCard>

        </div>
      </UDashboardPanel>

    </template>
  </UDashboardPanel>
</template>
