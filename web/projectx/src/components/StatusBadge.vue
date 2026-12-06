<script setup lang="ts">
/** 通用状态标签：演示单文件组件的基本结构 */
defineProps<{
  status: string
  tone?: 'neutral' | 'success' | 'warning' | 'danger'
}>()
</script>

<template>
  <span class="status-badge" :class="`tone-${tone || 'neutral'}`">{{ status }}</span>
</template>

<style scoped>
.status-badge {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 500;
  border: 1px solid var(--border, #d0d7de);
}
.tone-success { color: #1a7f37; border-color: #1a7f37; }
.tone-warning { color: #9a6700; border-color: #9a6700; }
.tone-danger { color: #cf222e; border-color: #cf222e; }
</style>
