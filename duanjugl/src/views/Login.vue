<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

// 仅开发环境显示默认账号提示，生产环境不泄露
const isDev = import.meta.env.DEV

const formRef = ref<FormInstance>()
const loading = ref(false)
const form = reactive({
  username: '',
  password: '',
})

const rules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

onMounted(() => {
  // 用 store 的 isLoggedIn 判断，避免 401 清除用户后
  // store ref 未同步导致登录页与仪表盘互相重定向死循环
  if (authStore.isLoggedIn) {
    router.replace('/dashboard')
  }
})

async function handleLogin() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    loading.value = true
    try {
      await authStore.login(form.username, form.password)
      ElMessage.success('登录成功')
      const redirect = (route.query.redirect as string) || '/dashboard'
      router.replace(redirect)
    } catch {
      // 错误已在拦截器中提示
    } finally {
      loading.value = false
    }
  })
}
</script>

<template>
  <div class="login-page">
    <!-- 液态渐变光斑背景 -->
    <div class="liquid-bg">
      <div class="blob blob-1"></div>
      <div class="blob blob-2"></div>
      <div class="blob blob-3"></div>
      <div class="blob blob-4"></div>
      <div class="blob blob-5"></div>
    </div>
    <!-- 噪点纹理叠加 -->
    <div class="noise-layer"></div>

    <div class="login-container">
      <!-- 左侧品牌区 -->
      <div class="brand-panel">
        <div class="brand-logo">
          <div class="logo-mark">
            <img src="/logo.png" alt="Brisk TV" />
          </div>
          <div class="logo-text">
            <div class="logo-title">Brisk TV 管理后台</div>
            <div class="logo-subtitle">Admin Console</div>
          </div>
        </div>
        <div class="brand-slogan">
          <h2>统一治理你的短剧内容生态</h2>
          <p>用户、分类、短剧、集数、媒体文件,一站式可视化管理</p>
        </div>
        <div class="brand-features">
          <div class="feature-item">
            <span class="feature-dot"></span>
            <span>实时数据统计</span>
          </div>
          <div class="feature-item">
            <span class="feature-dot"></span>
            <span>可视化内容运营</span>
          </div>
          <div class="feature-item">
            <span class="feature-dot"></span>
            <span>媒体文件统一管理</span>
          </div>
        </div>
      </div>

      <!-- 右侧表单 - 毛玻璃卡片 -->
      <div class="form-panel">
        <div class="form-card">
          <div class="card-glow"></div>
          <div class="form-header">
            <h2>欢迎回来</h2>
            <p>请使用管理员账号登录</p>
          </div>
          <ElForm
            ref="formRef"
            :model="form"
            :rules="rules"
            size="large"
            label-position="top"
            @keyup.enter="handleLogin"
          >
            <ElFormItem label="用户名" prop="username">
              <ElInput
                v-model="form.username"
                placeholder="请输入用户名"
                clearable
                :prefix-icon="User"
              />
            </ElFormItem>
            <ElFormItem label="密码" prop="password">
              <ElInput
                v-model="form.password"
                type="password"
                placeholder="请输入密码"
                show-password
                clearable
                :prefix-icon="Lock"
              />
            </ElFormItem>
            <ElButton
              type="primary"
              size="large"
              class="login-btn"
              :loading="loading"
              @click="handleLogin"
            >
              登 录
            </ElButton>
          </ElForm>
          <div v-if="isDev" class="form-tip">
            <span>默认账号:admin（密码见后端 .env 中 ADMIN_PASSWORD）</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
@use '../styles/liquid.scss' as *;

.login-page {
  position: relative;
  width: 100%;
  height: 100vh;
  overflow: hidden;
  background: #f0f4f8;
}

/* === 液态渐变光斑 === */
.liquid-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
}

.blob {
  @include liquid-blob-base;
  opacity: 0.55;
}

.blob-1 {
  width: 480px;
  height: 480px;
  background: radial-gradient(circle at 30% 30%, #67e8f9, #06b6d4);
  top: -120px;
  left: -80px;
  animation: liquidMorph1 18s ease-in-out infinite;
}

.blob-2 {
  width: 560px;
  height: 560px;
  background: radial-gradient(circle at 40% 40%, #a5f3fc, #22d3ee);
  bottom: -180px;
  right: -120px;
  animation: liquidMorph2 22s ease-in-out infinite;
}

.blob-3 {
  width: 360px;
  height: 360px;
  background: radial-gradient(circle at 50% 50%, #e0f2fe, #7dd3fc);
  top: 30%;
  left: 45%;
  opacity: 0.4;
  animation: liquidMorph3 16s ease-in-out infinite;
}

.blob-4 {
  width: 300px;
  height: 300px;
  background: radial-gradient(circle at 50% 50%, #ddd6fe, #a78bfa);
  top: 60%;
  left: 10%;
  opacity: 0.3;
  animation: liquidMorph1 20s ease-in-out infinite reverse;
}

.blob-5 {
  width: 260px;
  height: 260px;
  background: radial-gradient(circle at 50% 50%, #fce7f3, #f9a8d4);
  top: 5%;
  right: 25%;
  opacity: 0.25;
  animation: liquidMorph2 24s ease-in-out infinite reverse;
}

/* 液态形变动画关键帧已抽到 global.scss，全局唯一避免覆盖冲突 */

/* 噪点纹理 - 增加质感 */
.noise-layer {
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0.025;
  background-image: url("data:image/svg+xml,%3Csvg viewBox='0 0 256 256' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='4' /%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' /%3E%3C/svg%3E");
  z-index: 1;
}

.login-container {
  position: relative;
  z-index: 2;
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  height: 100%;
  max-width: 1200px;
  margin: 0 auto;
  align-items: center;
  padding: 0 40px;
}

/* === 品牌区 === */
.brand-panel {
  color: #1e293b;
  padding: 40px;

  .brand-logo {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-bottom: 80px;

    .logo-mark {
      width: 56px;
      height: 56px;
      border-radius: 16px;
      overflow: hidden;
      display: flex;
      align-items: center;
      justify-content: center;
      box-shadow: 0 8px 32px rgba(6, 182, 212, 0.25);
      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
    }
    .logo-title {
      font-size: 22px;
      font-weight: 700;
      color: #0f172a;
    }
    .logo-subtitle {
      font-size: 12px;
      color: #64748b;
      letter-spacing: 0.5px;
      margin-top: 2px;
    }
  }

  .brand-slogan {
    margin-bottom: 48px;
    h2 {
      font-size: 34px;
      font-weight: 700;
      margin: 0 0 12px 0;
      line-height: 1.3;
      color: #0f172a;
      letter-spacing: -0.5px;
    }
    p {
      font-size: 15px;
      color: #475569;
      margin: 0;
      line-height: 1.6;
    }
  }

  .brand-features {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .feature-item {
    display: flex;
    align-items: center;
    gap: 12px;
    color: #334155;
    font-size: 14px;
    font-weight: 500;
  }
  .feature-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #06b6d4;
    box-shadow: 0 0 12px rgba(6, 182, 212, 0.6);
  }
}

/* === 表单区 - X 风格毛玻璃 === */
.form-panel {
  display: flex;
  justify-content: center;
}

.form-card {
  position: relative;
  width: 100%;
  max-width: 420px;
  padding: 48px 40px;
  background: rgba(255, 255, 255, 0.55);
  backdrop-filter: blur(40px) saturate(180%);
  -webkit-backdrop-filter: blur(40px) saturate(180%);
  border-radius: 28px;
  border: 1px solid rgba(255, 255, 255, 0.7);
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.1),
    0 8px 24px rgba(6, 182, 212, 0.08),
    inset 0 1px 0 rgba(255, 255, 255, 0.9);
  animation: slideUp 0.7s cubic-bezier(0.16, 1, 0.3, 1);
  overflow: hidden;
}

/* 卡片内部光晕 - 液态感 */
.card-glow {
  position: absolute;
  top: -40%;
  right: -30%;
  width: 300px;
  height: 300px;
  border-radius: 50%;
  background: radial-gradient(
    circle,
    rgba(103, 232, 249, 0.35) 0%,
    rgba(6, 182, 212, 0) 70%
  );
  pointer-events: none;
  animation: glowPulse 6s ease-in-out infinite;
}

@keyframes glowPulse {
  0%,
  100% {
    transform: scale(1);
    opacity: 0.6;
  }
  50% {
    transform: scale(1.2);
    opacity: 1;
  }
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(24px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.form-header {
  position: relative;
  margin-bottom: 32px;
  h2 {
    font-size: 26px;
    font-weight: 700;
    color: #0f172a;
    margin: 0 0 8px 0;
    letter-spacing: -0.3px;
  }
  p {
    font-size: 13px;
    color: #64748b;
    margin: 0;
  }
}

:deep(.el-form-item__label) {
  font-size: 13px;
  color: #334155;
  font-weight: 600;
  padding-bottom: 6px;
}

:deep(.el-input__wrapper) {
  border-radius: 12px;
  padding: 6px 14px;
  background: rgba(255, 255, 255, 0.6);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  box-shadow: 0 0 0 1px rgba(148, 163, 184, 0.25) inset;
  transition: all 0.25s ease;
  &:hover {
    background: rgba(255, 255, 255, 0.75);
    box-shadow: 0 0 0 1px rgba(6, 182, 212, 0.4) inset;
  }
  &.is-focus {
    background: rgba(255, 255, 255, 0.85);
    box-shadow: 0 0 0 2px rgba(6, 182, 212, 0.5) inset,
      0 4px 16px rgba(6, 182, 212, 0.12);
  }
}

:deep(.el-input__inner) {
  color: #1e293b;
  &::placeholder {
    color: #94a3b8;
  }
}

.login-btn {
  position: relative;
  width: 100%;
  margin-top: 12px;
  height: 46px;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 2px;
  border-radius: 12px;
  background: linear-gradient(135deg, #06b6d4 0%, #0891b2 100%);
  border: none;
  overflow: hidden;
  box-shadow: 0 8px 24px rgba(6, 182, 212, 0.3),
    inset 0 1px 0 rgba(255, 255, 255, 0.25);
  transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);
  &::before {
    content: '';
    position: absolute;
    inset: 0;
    background: linear-gradient(135deg, #22d3ee 0%, #06b6d4 100%);
    opacity: 0;
    transition: opacity 0.25s;
  }
  span {
    position: relative;
    z-index: 1;
  }
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 12px 32px rgba(6, 182, 212, 0.4),
      inset 0 1px 0 rgba(255, 255, 255, 0.3);
    &::before {
      opacity: 1;
    }
  }
  &:active {
    transform: translateY(0);
  }
}

.form-tip {
  position: relative;
  margin-top: 24px;
  text-align: center;
  font-size: 12px;
  color: #94a3b8;
}

@media (max-width: 768px) {
  .login-container {
    grid-template-columns: 1fr;
    padding: 20px;
  }
  .brand-panel {
    display: none;
  }
  .form-card {
    padding: 36px 28px;
  }
}
</style>
