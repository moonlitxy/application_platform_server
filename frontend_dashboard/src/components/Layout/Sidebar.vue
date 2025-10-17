<template>
  <el-aside width="240px" class="sidebar">
    <div class="logo">
      <h2>管理面板</h2>
    </div>
    
    <el-menu
      :default-active="activeMenu"
      class="sidebar-menu"
      router
      unique-opened
    >
      <el-menu-item index="/dashboard">
        <el-icon><Odometer /></el-icon>
        <span>仪表板</span>
      </el-menu-item>
      
      <el-sub-menu index="user-management">
        <template #title>
          <el-icon><User /></el-icon>
          <span>用户管理</span>
        </template>
        <el-menu-item index="/users">
          <el-icon><UserFilled /></el-icon>
          <span>用户列表</span>
        </el-menu-item>
      </el-sub-menu>
      
      <el-sub-menu index="oauth">
        <template #title>
          <el-icon><Connection /></el-icon>
          <span>OAuth管理</span>
        </template>
        <el-menu-item index="/oauth-clients">
          <el-icon><Setting /></el-icon>
          <span>客户端管理</span>
        </el-menu-item>
        <el-menu-item index="/tokens">
          <el-icon><Key /></el-icon>
          <span>令牌管理</span>
        </el-menu-item>
      </el-sub-menu>
    </el-menu>
  </el-aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { 
  Odometer, 
  User, 
  UserFilled, 
  Key, 
  Connection, 
  Ticket 
} from '@element-plus/icons-vue'

const route = useRoute()

const activeMenu = computed(() => route.path)
</script>

<style scoped>
.sidebar {
  background: #304156;
  height: 100vh;
  overflow-y: auto;
}

.logo {
  padding: 20px;
  text-align: center;
  border-bottom: 1px solid #434a54;
}

.logo h2 {
  color: #ffffff;
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.sidebar-menu {
  border: none;
  background: transparent;
}

:deep(.el-menu-item) {
  color: #bfcbd9;
  background: transparent !important;
  border: none !important;
}

:deep(.el-menu-item:hover) {
  background: #263445 !important;
  color: #409eff;
}

:deep(.el-menu-item.is-active) {
  background: #409eff !important;
  color: #ffffff;
}

:deep(.el-sub-menu__title) {
  color: #bfcbd9;
  background: transparent !important;
}

:deep(.el-sub-menu__title:hover) {
  background: #263445 !important;
  color: #409eff;
}

:deep(.el-sub-menu .el-menu-item) {
  background: #1f2d3d !important;
  min-height: 40px;
}

:deep(.el-sub-menu .el-menu-item:hover) {
  background: #001528 !important;
}
</style>