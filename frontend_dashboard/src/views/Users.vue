<template>
  <MainLayout>
    <div class="users-page">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>用户管理</span>
            <el-button type="primary" @click="refreshUsers">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </template>
        
        <!-- 搜索栏 -->
        <div class="search-bar">
          <el-row :gutter="16">
            <el-col :span="6">
              <el-input
                v-model="searchForm.userName"
                placeholder="用户名"
                clearable
                @clear="handleSearch"
                @keyup.enter="handleSearch"
              >
                <template #prefix>
                  <el-icon><User /></el-icon>
                </template>
              </el-input>
            </el-col>
            <el-col :span="6">
              <el-input
                v-model="searchForm.persName"
                placeholder="真实姓名"
                clearable
                @clear="handleSearch"
                @keyup.enter="handleSearch"
              >
                <template #prefix>
                  <el-icon><UserFilled /></el-icon>
                </template>
              </el-input>
            </el-col>
            <el-col :span="6">
              <el-input
                v-model="searchForm.orgCode"
                placeholder="组织代码"
                clearable
                @clear="handleSearch"
                @keyup.enter="handleSearch"
              >
                <template #prefix>
                  <el-icon><OfficeBuilding /></el-icon>
                </template>
              </el-input>
            </el-col>
            <el-col :span="6">
              <el-button type="primary" @click="handleSearch">
                <el-icon><Search /></el-icon>
                搜索
              </el-button>
              <el-button @click="resetSearch">重置</el-button>
            </el-col>
          </el-row>
        </div>
        
        <!-- 用户表格 -->
        <el-table
          v-loading="loading"
          :data="filteredUsers"
          stripe
          style="width: 100%"
          @sort-change="handleSortChange"
        >
          <el-table-column prop="id" label="用户ID" width="120" sortable />
          <el-table-column prop="userName" label="用户名" width="150" sortable />
          <el-table-column prop="persName" label="真实姓名" width="120" />
          <el-table-column prop="mobilenumb" label="手机号码" width="130" />
          <el-table-column prop="orgCode" label="组织代码" width="120" />
          <el-table-column prop="depCode" label="部门代码" width="120" />
          <el-table-column label="状态" width="100">
            <template #default="scope">
              <el-tag type="success">正常</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="最后登录" width="160">
            <template #default="scope">
              <span>{{ formatDate(scope.row.lastLogin) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewUser(scope.row)">
                查看
              </el-button>
              <el-button type="warning" size="small" @click="editUser(scope.row)">
                编辑
              </el-button>
              <el-button type="danger" size="small" @click="deleteUser(scope.row)">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        
        <!-- 分页 -->
        <div class="pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="totalUsers"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>
      
      <!-- 用户详情对话框 -->
      <el-dialog
        v-model="dialogVisible"
        :title="dialogTitle"
        width="600px"
        @close="closeDialog"
      >
        <el-form :model="currentUser" label-width="100px">
          <el-form-item label="用户ID">
            <el-input v-model="currentUser.id" readonly />
          </el-form-item>
          <el-form-item label="用户名">
            <el-input v-model="currentUser.userName" :readonly="!isEditing" />
          </el-form-item>
          <el-form-item label="真实姓名">
            <el-input v-model="currentUser.persName" :readonly="!isEditing" />
          </el-form-item>
          <el-form-item label="手机号码">
            <el-input v-model="currentUser.mobilenumb" :readonly="!isEditing" />
          </el-form-item>
          <el-form-item label="组织代码">
            <el-input v-model="currentUser.orgCode" :readonly="!isEditing" />
          </el-form-item>
          <el-form-item label="部门代码">
            <el-input v-model="currentUser.depCode" :readonly="!isEditing" />
          </el-form-item>
        </el-form>
        
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="closeDialog">取消</el-button>
            <el-button v-if="isEditing" type="primary" @click="saveUser">
              保存
            </el-button>
          </span>
        </template>
      </el-dialog>
    </div>
  </MainLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Refresh,
  User,
  UserFilled,
  OfficeBuilding,
  Search
} from '@element-plus/icons-vue'
import MainLayout from '@/components/Layout/MainLayout.vue'
import type { User as UserType } from '@/types/user'

interface SearchForm {
  userName: string
  persName: string
  orgCode: string
}

const loading = ref(false)
const users = ref<UserType[]>([])
const currentPage = ref(1)
const pageSize = ref(20)
const totalUsers = ref(0)

const searchForm = ref<SearchForm>({
  userName: '',
  persName: '',
  orgCode: ''
})

const dialogVisible = ref(false)
const dialogTitle = ref('')
const isEditing = ref(false)
const currentUser = ref<UserType>({
  id: '',
  userName: '',
  persName: '',
  mobilenumb: '',
  orgCode: '',
  depCode: ''
})

// 过滤后的用户列表
const filteredUsers = computed(() => {
  let result = users.value
  
  if (searchForm.value.userName) {
    result = result.filter(user => 
      user.userName.toLowerCase().includes(searchForm.value.userName.toLowerCase())
    )
  }
  
  if (searchForm.value.persName) {
    result = result.filter(user => 
      user.persName.toLowerCase().includes(searchForm.value.persName.toLowerCase())
    )
  }
  
  if (searchForm.value.orgCode) {
    result = result.filter(user => 
      user.orgCode.includes(searchForm.value.orgCode)
    )
  }
  
  return result
})

const loadUsers = async () => {
  try {
    loading.value = true
    // 模拟数据，实际应该调用API
    users.value = [
      {
        id: '1001',
        userName: 'admin',
        persName: '管理员',
        mobilenumb: '13800138000',
        orgCode: 'ORG001',
        depCode: 'DEP001'
      },
      {
        id: '1002',
        userName: 'user1',
        persName: '张三',
        mobilenumb: '13800138001',
        orgCode: 'ORG001',
        depCode: 'DEP002'
      },
      {
        id: '1003',
        userName: 'user2',
        persName: '李四',
        mobilenumb: '13800138002',
        orgCode: 'ORG002',
        depCode: 'DEP001'
      }
    ]
    totalUsers.value = users.value.length
  } catch (error) {
    ElMessage.error('加载用户数据失败')
  } finally {
    loading.value = false
  }
}

const refreshUsers = () => {
  loadUsers()
  ElMessage.success('用户数据已刷新')
}

const handleSearch = () => {
  currentPage.value = 1
  // 搜索逻辑已在computed中处理
}

const resetSearch = () => {
  searchForm.value = {
    userName: '',
    persName: '',
    orgCode: ''
  }
  handleSearch()
}

const handleSortChange = ({ column, prop, order }: any) => {
  // 实现排序逻辑
  console.log('Sort change:', { column, prop, order })
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
}

const viewUser = (user: UserType) => {
  currentUser.value = { ...user }
  dialogTitle.value = '用户详情'
  isEditing.value = false
  dialogVisible.value = true
}

const editUser = (user: UserType) => {
  currentUser.value = { ...user }
  dialogTitle.value = '编辑用户'
  isEditing.value = true
  dialogVisible.value = true
}

const deleteUser = async (user: UserType) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除用户 "${user.persName}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用删除API
    ElMessage.success('用户删除成功')
    await loadUsers()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除用户失败')
    }
  }
}

const saveUser = async () => {
  try {
    // 这里应该调用保存API
    ElMessage.success('用户信息保存成功')
    dialogVisible.value = false
    await loadUsers()
  } catch (error) {
    ElMessage.error('保存用户信息失败')
  }
}

const closeDialog = () => {
  dialogVisible.value = false
  currentUser.value = {
    id: '',
    userName: '',
    persName: '',
    mobilenumb: '',
    orgCode: '',
    depCode: ''
  }
}

const formatDate = (date: any) => {
  // 模拟最后登录时间
  return '2024-01-15 10:30:00'
}

onMounted(() => {
  loadUsers()
})
</script>

<style scoped>
.users-page {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-bar {
  margin-bottom: 20px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 8px;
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