<template>
  <el-container class="layout-container">
    <el-aside width="200px">
      <div class="logo"><h3>库存管理系统</h3></div>
      <el-menu :default-active="activeMenu" router background-color="#304156" text-color="#bfcbd9" active-text-color="#409eff">
        <el-menu-item index="/dashboard"><el-icon><HomeFilled /></el-icon><span>首页</span></el-menu-item>
        <el-menu-item index="/products"><el-icon><Goods /></el-icon><span>商品管理</span></el-menu-item>
        <el-menu-item index="/inventory"><el-icon><Box /></el-icon><span>库存管理</span></el-menu-item>
        <el-menu-item index="/transactions"><el-icon><List /></el-icon><span>出入库记录</span></el-menu-item>
        <el-menu-item index="/warehouses" v-if="userStore.isAdmin()"><el-icon><OfficeBuilding /></el-icon><span>仓库管理</span></el-menu-item>
        <el-menu-item index="/suppliers" v-if="userStore.isAdmin()"><el-icon><User /></el-icon><span>供应商管理</span></el-menu-item>
        <el-menu-item index="/users" v-if="userStore.isAdmin()"><el-icon><Avatar /></el-icon><span>用户管理</span></el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header>
        <div class="header-content">
          <span class="title">{{ pageTitle }}</span>
          <el-dropdown>
            <span class="username">
              {{ userStore.userInfo?.username }}
              <el-tag v-if="userStore.isAdmin()" type="danger" size="small" style="margin-left: 8px">管理员</el-tag>
              <el-tag v-else type="info" size="small" style="margin-left: 8px">普通用户</el-tag>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item disabled>{{ userStore.userInfo?.email }}</el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main><router-view /></el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const activeMenu = computed(() => route.path)
const pageTitle = computed(() => {
  const titles: Record<string, string> = {
    '/dashboard': '首页',
    '/products': '商品管理',
    '/inventory': '库存管理',
    '/transactions': '出入库记录',
    '/warehouses': '仓库管理',
    '/suppliers': '供应商管理',
    '/users': '用户管理'
  }
  return titles[route.path] || '库存管理系统'
})

const handleLogout = () => {
  ElMessageBox.confirm('确定要退出登录吗？', '提示', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' })
    .then(() => { userStore.logout(); ElMessage.success('已退出登录'); router.push('/login') })
    .catch(() => {})
}
</script>

<style scoped>
.layout-container { height: 100vh; }
.el-aside { background-color: #304156; color: #fff; }
.logo { height: 60px; display: flex; align-items: center; justify-content: center; background-color: #2b3a4a; }
.logo h3 { margin: 0; font-size: 18px; color: #fff; }
.el-header { background-color: #fff; border-bottom: 1px solid #e6e6e6; display: flex; align-items: center; padding: 0 20px; }
.header-content { width: 100%; display: flex; justify-content: space-between; align-items: center; }
.title { font-size: 18px; font-weight: 500; color: #303133; }
.username { cursor: pointer; display: flex; align-items: center; gap: 5px; }
.el-main { background-color: #f0f2f5; padding: 20px; }
</style>
