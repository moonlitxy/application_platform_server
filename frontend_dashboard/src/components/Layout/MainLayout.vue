<template>
  <el-container class="main-layout">
    <Sidebar />
    <el-container class="main-container">
      <Header />
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import Sidebar from './Sidebar.vue'
import Header from './Header.vue'
</script>

<style scoped>
.main-layout {
  height: 100vh;
}

.main-container {
  display: flex;
  flex-direction: column;
}

.main-content {
  background: #f5f5f5;
  padding: 24px;
  overflow-y: auto;
}
</style>