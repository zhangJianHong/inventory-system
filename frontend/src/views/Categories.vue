<template>
  <div class="category-list">
    <el-card>
      <div class="toolbar">
        <el-button type="primary" @click="handleAdd"><el-icon><Plus /></el-icon>添加分类</el-button>
      </div>
      <el-table :data="tableData" border v-loading="loading" row-key="id">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="分类名称" width="200" />
        <el-table-column prop="code" label="分类编码" width="150" />
        <el-table-column prop="description" label="描述" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="600px">
      <el-form :model="formData" :rules="rules" ref="formRef" label-width="120px">
        <el-form-item label="分类名称" prop="name"><el-input v-model="formData.name" /></el-form-item>
        <el-form-item label="分类编码"><el-input v-model="formData.code" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="formData.description" type="textarea" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import axios from 'axios'
const API_BASE = 'http://localhost:8080/api/v1'
const token = localStorage.getItem('token') || ''
const tableData = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref()
const formData = reactive({ id: null, name: '', code: '', description: '' })
const rules = { name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }] }
const fetchData = async () => {
  loading.value = true
  try {
    const response = await axios.get(`${API_BASE}/categories`, { headers: { Authorization: `Bearer ${token}` } })
    if (response.data.code === 0) tableData.value = response.data.data || []
  } catch (error) { ElMessage.error('获取分类列表失败') } finally { loading.value = false }
}
const handleAdd = () => { dialogTitle.value = '添加分类'; Object.assign(formData, { id: null, name: '', code: '', description: '' }); dialogVisible.value = true }
const handleEdit = (row: any) => { dialogTitle.value = '编辑分类'; Object.assign(formData, row); dialogVisible.value = true }
const handleDelete = (row: any) => {
  ElMessageBox.confirm('确定要删除该分类吗？', '提示', { type: 'warning' })
    .then(async () => { await axios.delete(`${API_BASE}/categories/${row.id}`, { headers: { Authorization: `Bearer ${token}` } }); ElMessage.success('删除成功'); fetchData() })
}
const handleSubmit = async () => {
  await formRef.value.validate()
  try {
    const data = { name: formData.name, code: formData.code, description: formData.description }
    if (formData.id) { await axios.put(`${API_BASE}/categories/${formData.id}`, data, { headers: { Authorization: `Bearer ${token}` } }); ElMessage.success('更新成功') }
    else { await axios.post(`${API_BASE}/categories`, data, { headers: { Authorization: `Bearer ${token}` } }); ElMessage.success('添加成功') }
    dialogVisible.value = false; fetchData()
  } catch (error) { ElMessage.error('操作失败') }
}
onMounted(() => { fetchData() })
</script>
<style scoped>.category-list{padding:20px}.toolbar{margin-bottom:20px}</style>
