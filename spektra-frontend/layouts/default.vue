<template>
  <div class="layout-default">
    <header class="header">
      <div class="container">
        <div class="header-content">
          <div class="logo">
            <h1>SPEKTRA</h1>
            <span class="tagline">Sistem Pengelolaan Ekstrakurikuler Terpadu</span>
          </div>
          <nav class="nav">
            <!-- Navigation akan ditambahkan nanti -->
          </nav>
        </div>
      </div>
    </header>

    <main class="main-content">
      <div class="container">
        <slot />
      </div>
    </main>

    <footer class="footer">
      <div class="container">
        <p>&copy; {{ currentYear }} SPEKTRA - Dinas Pendidikan</p>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
const currentYear = new Date().getFullYear()
</script>

<style scoped>
.layout-default {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  background-color: var(--primary-color);
  color: white;
  padding: 1rem 0;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.logo h1 {
  font-size: 1.75rem;
  font-weight: bold;
  margin: 0;
}

.logo .tagline {
  font-size: 0.875rem;
  opacity: 0.9;
}

.main-content {
  flex: 1;
  padding: 2rem 0;
  background-color: #f9fafb;
}

.footer {
  background-color: var(--dark-color);
  color: white;
  padding: 1.5rem 0;
  text-align: center;
}

.footer p {
  margin: 0;
  font-size: 0.875rem;
}

@media (max-width: 768px) {
  .header-content {
    flex-direction: column;
    gap: 1rem;
  }

  .logo h1 {
    font-size: 1.5rem;
  }
}
</style>
