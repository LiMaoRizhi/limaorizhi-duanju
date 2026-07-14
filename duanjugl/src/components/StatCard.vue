<script setup lang="ts">
defineProps<{
  title: string
  value: string | number
  suffix?: string
}>()
</script>

<template>
  <div class="stat-card">
    <div class="stat-body">
      <div class="stat-title">{{ title }}</div>
      <div class="stat-value num">
        {{ value }}
        <span v-if="suffix" class="stat-suffix">{{ suffix }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.stat-card {
  background: rgba(59, 130, 246, 0.06);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  border-radius: var(--radius-card);
  padding: 22px 24px;
  display: flex;
  align-items: center;
  box-shadow: var(--shadow-sm);
  transition: all 0.25s ease;
  border: 1px solid rgba(59, 130, 246, 0.12);
  &:hover {
    transform: translateY(-2px);
    box-shadow: var(--shadow-md);
    border-color: rgba(59, 130, 246, 0.2);
    background: rgba(59, 130, 246, 0.09);
  }
}

.stat-body {
  flex: 1;
  min-width: 0;
}

.stat-title {
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 8px;
  font-weight: 500;
}

.stat-value {
  font-size: 30px;
  font-weight: 700;
  color: var(--text-primary);
  line-height: 1.1;
  letter-spacing: -0.5px;
}

.stat-suffix {
  font-size: 14px;
  color: var(--text-secondary);
  font-weight: 400;
  margin-left: 4px;
}
</style>
