<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

onMounted(() => {
  if (auth.isAuthenticated) {
    auth.loadUser().catch(() => auth.logout())
  }
})

function handleLogout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="app-shell">
    <header class="app-header">
      <div class="brand">
        <span class="brand-mark">P</span>
        <span>ProjectX</span>
        <span class="brand-sub">dd-frame 前端示例</span>
      </div>
      <div v-if="auth.isAuthenticated" class="header-user">
        <span>{{ auth.user?.nickname || auth.user?.username || '用户' }}</span>
        <button class="btn btn-ghost" type="button" @click="handleLogout">退出</button>
      </div>
    </header>

    <main class="app-main">
      <RouterView />
    </main>
  </div>
</template>
