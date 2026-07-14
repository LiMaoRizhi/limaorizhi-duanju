import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'

// Element Plus 命令式 API（ElMessage / ElMessageBox）的样式不会自动导入
// 因为它们在各文件中被显式 import，auto-import 插件跳过了样式注入
// 必须在此手动导入 CSS，否则弹窗/toast 无样式（position:static、透明遮罩），用户看不到
import 'element-plus/es/components/message/style/css'
import 'element-plus/es/components/message-box/style/css'

import './styles/global.scss'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
