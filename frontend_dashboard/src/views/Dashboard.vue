<template>
  <MainLayout>
    <div class="dashboard">
      <!-- 统计卡片 -->
      <el-row :gutter="24" class="stats-row">
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon users">
                <el-icon><User /></el-icon>
              </div>
              <div class="stat-info">
                <h3>{{ stats.totalUsers }}</h3>
                <p>总用户数</p>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon clients">
                <el-icon><Connection /></el-icon>
              </div>
              <div class="stat-info">
                <h3>{{ stats.totalClients }}</h3>
                <p>OAuth客户端</p>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon tokens">
                <el-icon><Ticket /></el-icon>
              </div>
              <div class="stat-info">
                <h3>{{ stats.activeTokens }}</h3>
                <p>活跃令牌</p>
              </div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon codes">
                <el-icon><Key /></el-icon>
              </div>
              <div class="stat-info">
                <h3>{{ stats.authCodes }}</h3>
                <p>授权码</p>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
      
      <!-- 图表区域 -->
      <el-row :gutter="24" class="charts-row">
        <el-col :span="12">
          <el-card class="chart-card">
            <template #header>
              <div class="card-header">
                <span>用户登录趋势</span>
              </div>
            </template>
            <div class="chart-container">
              <v-chart :option="loginTrendOption" class="chart" />
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="12">
          <el-card class="chart-card">
            <template #header>
              <div class="card-header">
                <span>令牌使用分布</span>
              </div>
            </template>
            <div class="chart-container">
              <v-chart :option="tokenDistributionOption" class="chart" />
            </div>
          </el-card>
        </el-col>
      </el-row>
      
      <!-- 最近活动 -->
      <el-row :gutter="24" class="activity-row">
        <el-col :span="24">
          <el-card class="activity-card">
            <template #header>
              <div class="card-header">
                <span>最近活动</span>
                <el-button type="text" @click="refreshActivity">刷新</el-button>
              </div>
            </template>
            <el-timeline>
              <el-timeline-item
                v-for="activity in recentActivities"
                :key="activity.id"
                :timestamp="activity.timestamp"
                :type="activity.type"
              >
                {{ activity.description }}
              </el-timeline-item>
            </el-timeline>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </MainLayout>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { User, Connection, Ticket, Key } from '@element-plus/icons-vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, PieChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import MainLayout from '@/components/Layout/MainLayout.vue'
import { oauthApi } from '@/api/oauth'

use([
  CanvasRenderer,
  LineChart,
  PieChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

interface Stats {
  totalUsers: number
  totalClients: number
  activeTokens: number
  authCodes: number
}

interface Activity {
  id: string
  description: string
  timestamp: string
  type: 'primary' | 'success' | 'warning' | 'danger'
}

const stats = ref<Stats>({
  totalUsers: 0,
  totalClients: 0,
  activeTokens: 0,
  authCodes: 0
})

const recentActivities = ref<Activity[]>([
  {
    id: '1',
    description: '用户 admin 登录系统',
    timestamp: '2024-01-15 10:30:00',
    type: 'success'
  },
  {
    id: '2',
    description: '创建新的OAuth客户端',
    timestamp: '2024-01-15 09:15:00',
    type: 'primary'
  },
  {
    id: '3',
    description: '令牌 abc123 已过期',
    timestamp: '2024-01-15 08:45:00',
    type: 'warning'
  }
])

const loginTrendOption = ref({
  title: {
    text: '最近7天登录趋势'
  },
  tooltip: {
    trigger: 'axis'
  },
  xAxis: {
    type: 'category',
    data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
  },
  yAxis: {
    type: 'value'
  },
  series: [
    {
      data: [12, 19, 15, 22, 18, 25, 20],
      type: 'line',
      smooth: true,
      itemStyle: {
        color: '#409eff'
      }
    }
  ]
})

const tokenDistributionOption = ref({
  title: {
    text: '令牌类型分布'
  },
  tooltip: {
    trigger: 'item'
  },
  series: [
    {
      type: 'pie',
      radius: '50%',
      data: [
        { value: 35, name: '访问令牌' },
        { value: 25, name: '刷新令牌' },
        { value: 15, name: '授权码' },
        { value: 25, name: '其他' }
      ],
      emphasis: {
        itemStyle: {
          shadowBlur: 10,
          shadowOffsetX: 0,
          shadowColor: 'rgba(0, 0, 0, 0.5)'
        }
      }
    }
  ]
})

const loadStats = async () => {
  try {
    // 模拟数据，实际应该调用API
    stats.value = {
      totalUsers: 156,
      totalClients: 8,
      activeTokens: 42,
      authCodes: 15
    }
  } catch (error) {
    ElMessage.error('加载统计数据失败')
  }
}

const refreshActivity = () => {
  ElMessage.success('活动数据已刷新')
  // 这里可以重新加载活动数据
}

onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.dashboard {
  padding: 0;
}

.stats-row {
  margin-bottom: 24px;
}

.stat-card {
  height: 120px;
}

.stat-content {
  display: flex;
  align-items: center;
  height: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 16px;
  font-size: 24px;
  color: white;
}

.stat-icon.users {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.stat-icon.clients {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.stat-icon.tokens {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.stat-icon.codes {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
}

.stat-info h3 {
  margin: 0 0 4px 0;
  font-size: 28px;
  font-weight: 600;
  color: #2c3e50;
}

.stat-info p {
  margin: 0;
  color: #7f8c8d;
  font-size: 14px;
}

.charts-row {
  margin-bottom: 24px;
}

.chart-card {
  height: 400px;
}

.chart-container {
  height: 320px;
}

.chart {
  width: 100%;
  height: 100%;
}

.activity-row {
  margin-bottom: 24px;
}

.activity-card {
  min-height: 300px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>