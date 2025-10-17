<template>
  <div class="login-container">
    <div class="login-card">
      <div class="login-header">
        <h1>应用平台管理系统</h1>
        <p>使用OAuth2.0统一认证登录</p>
      </div>
      
      <div class="login-content">
        <el-button 
          type="primary" 
          size="large" 
          :loading="loading"
          @click="handleLogin"
          class="login-btn"
        >
          <el-icon><User /></el-icon>
          OAuth登录
        </el-button>
        
        <div class="login-info">
          <p>点击上方按钮将跳转到OAuth认证服务器进行身份验证</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { User } from '@element-plus/icons-vue'

const loading = ref(false)

const handleLogin = async () => {
  try {
    loading.value = true
    // 跳转到OAuth认证服务器
    const authUrl = `http://localhost:9094/oauth/authorize?response_type=code&client_id=10000&redirect_uri=${encodeURIComponent('http://localhost:3000/oauth/callback')}&state=${generateState()}`
    
    // 保存state到sessionStorage用于验证
    sessionStorage.setItem('oauth_state', generateState())
    
    window.location.href = authUrl
  } catch (error) {
    ElMessage.error('登录失败，请重试')
    loading.value = false
  }
}

const generateState = () => {
  return Math.random().toString(36).substring(2, 15) + Math.random().toString(36).substring(2, 15)
}
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.login-card {
  background: white;
  border-radius: 16px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
  padding: 40px;
  width: 100%;
  max-width: 400px;
  text-align: center;
}

.login-header h1 {
  color: #2c3e50;
  margin-bottom: 8px;
  font-size: 28px;
  font-weight: 600;
}

.login-header p {
  color: #7f8c8d;
  margin-bottom: 32px;
  font-size: 14px;
}

.login-btn {
  width: 100%;
  height: 48px;
  font-size: 16px;
  border-radius: 8px;
  margin-bottom: 24px;
}

.login-info {
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
  border-left: 4px solid #409eff;
}

.login-info p {
  color: #606266;
  font-size: 13px;
  margin: 0;
  line-height: 1.5;
}
</style>