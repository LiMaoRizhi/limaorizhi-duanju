<script setup lang="ts">
import { useRouter } from 'vue-router'
const router = useRouter()
</script>

<template>
  <div class="not-found">
    <div class="content">
      <div class="code">404</div>
      <div class="text">页面走丢了</div>
      <ElButton type="primary" @click="router.replace('/dashboard')">返回首页</ElButton>
    </div>
  </div>
</template>

<style scoped lang="scss">
.not-found {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--content-bg);

  .content {
    text-align: center;
  }
  .code {
    font-size: 120px;
    font-weight: 700;
    color: var(--color-primary);
    line-height: 1;
    margin-bottom: 16px;
    font-family: 'JetBrains Mono', monospace;
  }
  .text {
    font-size: 18px;
    color: var(--text-secondary);
    margin-bottom: 24px;
  }
}
</style>
