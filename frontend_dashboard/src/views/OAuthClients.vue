<template>
  <MainLayout>
    <div class="oauth-clients-page">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>OAuth客户端管理</span>
            <div>
              <el-button type="success" @click="addClient">
                <el-icon><Plus /></el-icon>
                新增客户端
              </el-button>
              <el-button type="primary" @click="refreshClients">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </div>
        </template>
        
        <!-- 客户端表格 -->
        <el-table
          v-loading="loading"
          :data="clients"
          stripe
          style="width: 100%"
        >
          <el-table-column prop="id" label="客户端ID" width="120" />
          <el-table-column prop="domain" label="域名" width="200" />
          <el-table-column prop="redirectURI" label="回调地址" min-width="300" />
          <el-table-column label="密钥" width="150">
            <template #default="scope">
              <div class="secret-cell">
                <span v-if="!scope.row.showSecret">••••••••</span>
                <span v-else>{{ scope.row.secret }}</span>
                <el-button
                  type="text"
                  size="small"
                  @click="toggleSecret(scope.row)"
                  class="secret-toggle"
                >
                  <el-icon>
                    <View v-if="!scope.row.showSecret" />
                    <Hide v-else />
                  </el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="scope">
              <el-tag :type="scope.row.status === 1 ? 'success' : 'danger'">
                {{ scope.row.status === 1 ? '启用' : '禁用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="160">
            <template #default="scope">
              <span>{{ formatDate(scope.row.createdAt) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="250" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewClient(scope.row)">
                查看
              </el-button>
              <el-button type="warning" size="small" @click="editClient(scope.row)">
                编辑
              </el-button>
              <el-button 
                :type="scope.row.status === 1 ? 'danger' : 'success'" 
                size="small" 
                @click="toggleStatus(scope.row)"
              >
                {{ scope.row.status === 1 ? '禁用' : '启用' }}
              </el-button>
              <el-button type="danger" size="small" @click="deleteClient(scope.row)">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
      
      <!-- 客户端详情/编辑对话框 -->
      <el-dialog
        v-model="dialogVisible"
        :title="dialogTitle"
        width="600px"
        @close="closeDialog"
      >
        <el-form :model="currentClient" :rules="clientRules" ref="clientFormRef" label-width="120px">
          <el-form-item label="客户端ID" prop="id">
            <el-input v-model="currentClient.id" :readonly="!isAdding" />
          </el-form-item>
          <el-form-item label="客户端密钥" prop="secret">
            <el-input 
              v-model="currentClient.secret" 
              :readonly="!isEditing && !isAdding"
              type="password"
              show-password
            />
            <div class="form-tip" v-if="isAdding || isEditing">
              <el-button type="text" size="small" @click="generateSecret">
                生成随机密钥
              </el-button>
            </div>
          </el-form-item>
          <el-form-item label="域名" prop="domain">
            <el-input v-model="currentClient.domain" :readonly="!isEditing && !isAdding" />
          </el-form-item>
          <el-form-item label="回调地址" prop="redirectURI">
            <el-input 
              v-model="currentClient.redirectURI" 
              :readonly="!isEditing && !isAdding"
              type="textarea"
              :rows="3"
            />
          </el-form-item>
          <el-form-item label="状态" prop="status" v-if="isEditing || isAdding">
            <el-radio-group v-model="currentClient.status">
              <el-radio :label="1">启用</el-radio>
              <el-radio :label="0">禁用</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-form>
        
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="closeDialog">取消</el-button>
            <el-button v-if="isEditing || isAdding" type="primary" @click="saveClient">
              保存
            </el-button>
          </span>
        </template>
      </el-dialog>
    </div>
  </MainLayout>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus,
  Refresh,
  View,
  Hide
} from '@element-plus/icons-vue'
import MainLayout from '@/components/Layout/MainLayout.vue'
import type { OAuthClient } from '@/types/oauth'

interface ClientWithDisplay extends OAuthClient {
  showSecret?: boolean
  createdAt?: string
}

const loading = ref(false)
const clients = ref<ClientWithDisplay[]>([])

const dialogVisible = ref(false)
const dialogTitle = ref('')
const isEditing = ref(false)
const isAdding = ref(false)
const clientFormRef = ref()

const currentClient = ref<ClientWithDisplay>({
  id: '',
  secret: '',
  domain: '',
  redirectURI: '',
  status: 1
})

const clientRules = reactive({
  id: [
    { required: true, message: '请输入客户端ID', trigger: 'blur' },
    { min: 3, max: 20, message: '长度在 3 到 20 个字符', trigger: 'blur' }
  ],
  secret: [
    { required: true, message: '请输入客户端密钥', trigger: 'blur' },
    { min: 8, message: '密钥长度至少8个字符', trigger: 'blur' }
  ],
  domain: [
    { required: true, message: '请输入域名', trigger: 'blur' }
  ],
  redirectURI: [
    { required: true, message: '请输入回调地址', trigger: 'blur' },
    { type: 'url', message: '请输入有效的URL地址', trigger: 'blur' }
  ]
})

const loadClients = async () => {
  try {
    loading.value = true
    // 模拟数据，实际应该调用API
    clients.value = [
      {
        id: '10000',
        secret: '22222',
        domain: 'localhost',
        redirectURI: 'http://localhost:8082/server/oauth/callback',
        status: 1,
        createdAt: '2024-01-10 09:00:00',
        showSecret: false
      },
      {
        id: '10001',
        secret: '33333',
        domain: 'example.com',
        redirectURI: 'https://example.com/oauth/callback',
        status: 1,
        createdAt: '2024-01-12 14:30:00',
        showSecret: false
      },
      {
        id: '10002',
        secret: '44444',
        domain: 'test.com',
        redirectURI: 'https://test.com/auth/callback',
        status: 0,
        createdAt: '2024-01-14 16:45:00',
        showSecret: false
      }
    ]
  } catch (error) {
    ElMessage.error('加载客户端数据失败')
  } finally {
    loading.value = false
  }
}

const refreshClients = () => {
  loadClients()
  ElMessage.success('客户端数据已刷新')
}

const toggleSecret = (client: ClientWithDisplay) => {
  client.showSecret = !client.showSecret
}

const addClient = () => {
  currentClient.value = {
    id: '',
    secret: '',
    domain: '',
    redirectURI: '',
    status: 1
  }
  dialogTitle.value = '新增客户端'
  isAdding.value = true
  isEditing.value = false
  dialogVisible.value = true
}

const viewClient = (client: ClientWithDisplay) => {
  currentClient.value = { ...client }
  dialogTitle.value = '客户端详情'
  isEditing.value = false
  isAdding.value = false
  dialogVisible.value = true
}

const editClient = (client: ClientWithDisplay) => {
  currentClient.value = { ...client }
  dialogTitle.value = '编辑客户端'
  isEditing.value = true
  isAdding.value = false
  dialogVisible.value = true
}

const toggleStatus = async (client: ClientWithDisplay) => {
  try {
    const action = client.status === 1 ? '禁用' : '启用'
    await ElMessageBox.confirm(
      `确定要${action}客户端 "${client.id}" 吗？`,
      `确认${action}`,
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用API
    client.status = client.status === 1 ? 0 : 1
    ElMessage.success(`客户端${action}成功`)
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

const deleteClient = async (client: ClientWithDisplay) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除客户端 "${client.id}" 吗？此操作不可恢复！`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用删除API
    ElMessage.success('客户端删除成功')
    await loadClients()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除客户端失败')
    }
  }
}

const generateSecret = () => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let result = ''
  for (let i = 0; i < 32; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length))
  }
  currentClient.value.secret = result
}

const saveClient = async () => {
  try {
    await clientFormRef.value.validate()
    
    // 这里应该调用保存API
    ElMessage.success(isAdding.value ? '客户端创建成功' : '客户端更新成功')
    dialogVisible.value = false
    await loadClients()
  } catch (error) {
    ElMessage.error('保存失败，请检查输入信息')
  }
}

const closeDialog = () => {
  dialogVisible.value = false
  isEditing.value = false
  isAdding.value = false
  currentClient.value = {
    id: '',
    secret: '',
    domain: '',
    redirectURI: '',
    status: 1
  }
  clientFormRef.value?.resetFields()
}

const formatDate = (date: string) => {
  return date || '2024-01-15 10:30:00'
}

onMounted(() => {
  loadClients()
})
</script>

<style scoped>
.oauth-clients-page {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.secret-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.secret-toggle {
  padding: 0;
  min-height: auto;
}

.form-tip {
  margin-top: 4px;
  font-size: 12px;
  color: #909399;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>