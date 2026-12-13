<template>
  <div id="app">
    <NuxtRouteAnnouncer />
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </div>
</template>

<script setup lang="ts">
// Global app setup
useHead({
  titleTemplate: (titleChunk) => {
    return titleChunk 
      ? `${titleChunk} - SPEKTRA` 
      : 'SPEKTRA - Sistem Pengelolaan Ekstrakurikuler Terpadu'
  }
})
</script>
