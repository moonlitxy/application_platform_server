<template>
  <MainLayout>
    <div class="tokens-page">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>令牌管理</span>
            <el-button type="primary" @click="refreshTokens">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </template>
        
        <!-- 筛选栏 -->
        <div class="filter-bar">
          <el-row :gutter="16">
            <el-col :span="6">
              <el-select v-model="filterForm.type" placeholder="令牌类型" clearable>
                <el-option label="访问令牌" value="access_token" />
                <el-option label="授权码" value="auth_code" />
              </el-select>
            </el-col>
            <el-col :span="6">
              <el-select v-model="filterForm.status" placeholder="状态" clearable>
                <el-option label="有效" value="valid" />
                <el-option label="已过期" value="expired" />
                <el-option label="已撤销" value="revoked" />
              </el-select>
            </el-col>
            <el-col :span="6">
              <el-input
                v-model="filterForm.clientId"
                placeholder="客户端ID"
                clearable
              />
            </el-col>
            <el-col :span="6">
              <el-button type="primary" @click="handleFilter">筛选</el-button>
              <el-button @click="resetFilter">重置</el-button>
            </el-col>
          </el-row>
        </div>
        
        <!-- 令牌统计 -->
        <div class="stats-bar">
          <el-row :gutter="16">
            <el-col :span="6">
              <el-statistic title="总令牌数" :value="tokenStats.total" />
            </el-col>
            <el-col :span="6">
              <el-statistic title="有效令牌" :value="tokenStats.valid" />
            </el-col>
            <el-col :span="6">
              <el-statistic title="已过期" :value="tokenStats.expired" />
            </el-col>
            <el-col :span="6">
              <el-statistic title="已撤销" :value="tokenStats.revoked" />
            </el-col>
          </el-row>
        </div>
        
        <!-- 访问令牌表格 -->
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="访问令牌" name="access_tokens">
            <el-table
              v-loading="loading"
              :data="accessTokens"
              stripe
              style="width: 100%"
            >
              <el-table-column prop="id" label="令牌ID" width="120" />
              <el-table-column prop="clientID" label="客户端ID" width="120" />
              <el-table-column prop="userID" label="用户ID" width="120" />
              <el-table-column label="令牌" width="200">
                <template #default="scope">
                  <div class="token-cell">
                    <span v-if="!scope.row.showToken">
                      {{ scope.row.token.substring(0, 8) }}...
                    </span>
                    <span v-else>{{ scope.row.token }}</span>
                    <el-button
                      type="text"
                      size="small"
                      @click="toggleToken(scope.row)"
                      class="token-toggle"
                    >
                      <el-icon>
                        <View v-if="!scope.row.showToken" />
                        <Hide v-else />
                      </el-icon>
                    </el-button>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="100">
                <template #default="scope">
                  <el-tag :type="getTokenStatusType(scope.row)">
                    {{ getTokenStatus(scope.row) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="expiresAt" label="过期时间" width="160" />
              <el-table-column prop="createdAt" label="创建时间" width="160" />
              <el-table-column label="操作" width="200" fixed="right">
                <template #default="scope">
                  <el-button type="primary" size="small" @click="viewToken(scope.row)">
                    查看
                  </el-button>
                  <el-button 
                    type="danger" 
                    size="small" 
                    @click="revokeToken(scope.row)"
                    :disabled="isTokenExpired(scope.row)"
                  >
                    撤销
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
          
          <el-tab-pane label="授权码" name="auth_codes">
            <el-table
              v-loading="loading"
              :data="authCodes"
              stripe
              style="width: 100%"
            >
              <el-table-column prop="id" label="授权码ID" width="120" />
              <el-table-column prop="clientID" label="客户端ID" width="120" />
              <el-table-column prop="userID" label="用户ID" width="120" />
              <el-table-column label="授权码" width="200">
                <template #default="scope">
                  <div class="token-cell">
                    <span v-if="!scope.row.showCode">
                      {{ scope.row.code.substring(0, 8) }}...
                    </span>
                    <span v-else>{{ scope.row.code }}</span>
                    <el-button
                      type="text"
                      size="small"
                      @click="toggleCode(scope.row)"
                      class="token-toggle"
                    >
                      <el-icon>
                        <View v-if="!scope.row.showCode" />
                        <Hide v-else />
                      </el-icon>
                    </el-button>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="100">
                <template #default="scope">
                  <el-tag :type="getCodeStatusType(scope.row)">
                    {{ getCodeStatus(scope.row) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="expiresAt" label="过期时间" width="160" />
              <el-table-column prop="createdAt" label="创建时间" width="160" />
              <el-table-column label="操作" width="150" fixed="right">
                <template #default="scope">
                  <el-button type="primary" size="small" @click="viewCode(scope.row)">
                    查看
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
        </el-tabs>
        
        <!-- 分页 -->
        <div class="pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="totalItems"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>
      
      <!-- 令牌详情对话框 -->
      <el-dialog
        v-model="dialogVisible"
        :title="dialogTitle"
        width="600px"
        @close="closeDialog"
      >
        <el-descriptions :column="1" border>
          <el-descriptions-item label="ID">
            {{ currentItem.id }}
          </el-descriptions-item>
          <el-descriptions-item label="客户端ID">
            {{ currentItem.clientID }}
          </el-descriptions-item>
          <el-descriptions-item label="用户ID">
            {{ currentItem.userID }}
          </el-descriptions-item>
          <el-descriptions-item :label="activeTab === 'access_tokens' ? '令牌' : '授权码'">
            <div class="token-display">
              {{ activeTab === 'access_tokens' ? currentItem.token : currentItem.code }}
              <el-button
                type="text"
                size="small"
                @click="copyToClipboard(activeTab === 'access_tokens' ? currentItem.token : currentItem.code)"
              >
                <el-icon><CopyDocument /></el-icon>
              </el-button>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="activeTab === 'access_tokens' ? getTokenStatusType(currentItem) : getCodeStatusType(currentItem)">
              {{ activeTab === 'access_tokens' ? getTokenStatus(currentItem) : getCodeStatus(currentItem) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="过期时间">
            {{ currentItem.expiresAt }}
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ currentItem.createdAt }}
          </el-descriptions-item>
        </el-descriptions>
        
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="closeDialog">关闭</el-button>
            <el-button 
              v-if="activeTab === 'access_tokens' && !isTokenExpired(currentItem)"
              type="danger" 
              @click="revokeCurrentToken"
            >
              撤销令牌
            </el-button>
          </span>
        </template>
      </el-dialog>
    </div>
  </MainLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Refresh,
  View,
  Hide,
  CopyDocument
} from '@element-plus/icons-vue'
import MainLayout from '@/components/Layout/MainLayout.vue'
import type { AccessToken, AuthCode } from '@/types/oauth'

interface AccessTokenWithDisplay extends AccessToken {
  showToken?: boolean
}

interface AuthCodeWithDisplay extends AuthCode {
  showCode?: boolean
}

const loading = ref(false)
const activeTab = ref('access_tokens')
const accessTokens = ref<AccessTokenWithDisplay[]>([])
const authCodes = ref<AuthCodeWithDisplay[]>([])

const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)

const filterForm = reactive({
  type: '',
  status: '',
  clientId: ''
})

const tokenStats = reactive({
  total: 0,
  valid: 0,
  expired: 0,
  revoked: 0
})

const dialogVisible = ref(false)
const dialogTitle = ref('')
const currentItem = ref<any>({})

const loadAccessTokens = async () => {
  try {
    loading.value = true
    // 模拟数据
    accessTokens.value = [
      {
        id: 'at_001',
        clientID: '10000',
        userID: '1001',
        token: 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...',
        expiresAt: '2024-01-16 10:30:00',
        createdAt: '2024-01-15 10:30:00',
        showToken: false
      },
      {
        id: 'at_002',
        clientID: '10001',
        userID: '1002',
        token: 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ8...',
        expiresAt: '2024-01-14 15:20:00',
        createdAt: '2024-01-14 14:20:00',
        showToken: false
      }
    ]
    totalItems.value = accessTokens.value.length
  } catch (error) {
    ElMessage.error('加载访问令牌失败')
  } finally {
    loading.value = false
  }
}

const loadAuthCodes = async () => {
  try {
    loading.value = true
    // 模拟数据
    authCodes.value = [
      {
        id: 'ac_001',
        clientID: '10000',
        userID: '1001',
        code: 'abc123def456ghi789',
        expiresAt: '2024-01-15 10:35:00',
        createdAt: '2024-01-15 10:30:00',
        showCode: false
      },
      {
        id: 'ac_002',
        clientID: '10001',
        userID: '1002',
        code: 'xyz789uvw456rst123',
        expiresAt: '2024-01-14 14:25:00',
        createdAt: '2024-01-14 14:20:00',
        showCode: false
      }
    ]
    totalItems.value = authCodes.value.length
  } catch (error) {
    ElMessage.error('加载授权码失败')
  } finally {
    loading.value = false
  }
}

const loadStats = () => {
  tokenStats.total = 45
  tokenStats.valid = 32
  tokenStats.expired = 8
  tokenStats.revoked = 5
}

const refreshTokens = () => {
  if (activeTab.value === 'access_tokens') {
    loadAccessTokens()
  } else {
    loadAuthCodes()
  }
  loadStats()
  ElMessage.success('数据已刷新')
}

const handleTabChange = (tabName: string) => {
  activeTab.value = tabName
  currentPage.value = 1
  if (tabName === 'access_tokens') {
    loadAccessTokens()
  } else {
    loadAuthCodes()
  }
}

const handleFilter = () => {
  // 实现筛选逻辑
  ElMessage.info('筛选功能开发中...')
}

const resetFilter = () => {
  filterForm.type = ''
  filterForm.status = ''
  filterForm.clientId = ''
  handleFilter()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
}

const toggleToken = (token: AccessTokenWithDisplay) => {
  token.showToken = !token.showToken
}

const toggleCode = (code: AuthCodeWithDisplay) => {
  code.showCode = !code.showCode
}

const isTokenExpired = (token: AccessToken) => {
  return new Date(token.expiresAt) < new Date()
}

const isCodeExpired = (code: AuthCode) => {
  return new Date(code.expiresAt) < new Date()
}

const getTokenStatus = (token: AccessToken) => {
  return isTokenExpired(token) ? '已过期' : '有效'
}

const getTokenStatusType = (token: AccessToken) => {
  return isTokenExpired(token) ? 'warning' : 'success'
}

const getCodeStatus = (code: AuthCode) => {
  return isCodeExpired(code) ? '已过期' : '有效'
}

const getCodeStatusType = (code: AuthCode) => {
  return isCodeExpired(code) ? 'warning' : 'success'
}

const viewToken = (token: AccessToken) => {
  currentItem.value = token
  dialogTitle.value = '访问令牌详情'
  dialogVisible.value = true
}

const viewCode = (code: AuthCode) => {
  currentItem.value = code
  dialogTitle.value = '授权码详情'
  dialogVisible.value = true
}

const revokeToken = async (token: AccessToken) => {
  try {
    await ElMessageBox.confirm(
      `确定要撤销令牌 "${token.id}" 吗？`,
      '确认撤销',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用撤销API
    ElMessage.success('令牌撤销成功')
    await loadAccessTokens()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('撤销令牌失败')
    }
  }
}

const revokeCurrentToken = async () => {
  await revokeToken(currentItem.value)
  dialogVisible.value = false
}

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

const closeDialog = () => {
  dialogVisible.value = false
  currentItem.value = {}
}

onMounted(() => {
  loadAccessTokens()
  loadStats()
})
</script>

<style scoped>
.tokens-page {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-bar {
  margin-bottom: 20px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 8px;
}

.stats-bar {
  margin-bottom: 20px;
  padding: 20px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
}

.token-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.token-toggle {
  padding: 0;
  min-height: auto;
}

.token-display {
  display: flex;
  align-items: center;
  gap: 8px;
  word-break: break-all;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>