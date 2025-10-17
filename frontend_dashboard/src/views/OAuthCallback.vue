<template>
  <div class="callback-container">
    <div class="callback-card">
      <el-icon class="loading-icon" v-if="loading"><Loading /></el-icon>
      <el-icon class="success-icon" v-else-if="success"><SuccessFilled /></el-icon>
      <el-icon class="error-icon" v-else><CircleCloseFilled /></el-icon>
      
      <h2 v-if="loading">正在处理登录...</h2>
      <h2 v-else-if="success">登录成功</h2>
      <h2 v-else>登录失败</h2>
      
      <p v-if="loading">请稍候，正在验证您的身份信息</p>
      <p v-else-if="success">即将跳转到管理面板</p>
      <p v-else>{{ errorMessage }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Loading, SuccessFilled, CircleCloseFilled } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const loading = ref(true)
const success = ref(false)
const errorMessage = ref('')

onMounted(async () => {
  try {
    const code = route.query.code as string
    const state = route.query.state as string
    
    if (!code || !state) {
      throw new Error('缺少必要的认证参数')
    }
    
    // 验证state参数
    const savedState = sessionStorage.getItem('oauth_state')
    if (state !== savedState) {
      throw new Error('状态参数验证失败，可能存在安全风险')
    }
    
    // 调用后端处理OAuth回调
    const response = await authApi.oauthCallback(code, state)
    
    if (response.code === 200) {
      // 保存认证信息
      authStore.setTokens(response.data.token, response.data.oauthAccessToken)
      authStore.setUser(response.data.user)
      
      success.value = true
      loading.value = false
      
      // 清理临时状态
      sessionStorage.removeItem('oauth_state')
      
      // 延迟跳转到仪表板
      setTimeout(() => {
        router.push('/dashboard')
      }, 2000)
    } else {
      throw new Error(response.message || '登录失败')
    }
  } catch (error: any) {
    loading.value = false
    success.value = false
    errorMessage.value = error.message || '登录过程中发生错误'
    ElMessage.error(errorMessage.value)
    
    // 3秒后跳转回登录页
    setTimeout(() => {
      router.push('/login')
    }, 3000)
  }
})
</script>

<style scoped>
.callback-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.callback-card {
  background: white;
  border-radius: 16px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
  padding: 60px 40px;
  text-align: center;
  max-width: 400px;
  width: 100%;
}

.loading-icon {
  font-size: 48px;
  color: #409eff;
  animation: spin 1s linear infinite;
  margin-bottom: 24px;
}

.success-icon {
  font-size: 48px;
  color: #67c23a;
  margin-bottom: 24px;
}

.error-icon {
  font-size: 48px;
  color: #f56c6c;
  margin-bottom: 24px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

h2 {
  color: #2c3e50;
  margin-bottom: 16px;
  font-size: 24px;
  font-weight: 600;
}

p {
  color: #7f8c8d;
  font-size: 14px;
  line-height: 1.5;
  margin: 0;
}
</style>