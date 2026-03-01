<template>
  <div class="dashboard">
    <!-- 统计卡片 -->
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%)">
              <el-icon><Goods /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.productCount }}</div>
              <div class="stat-label">商品总数</div>
              <div class="stat-trend success">
                <el-icon><TrendCharts /></el-icon> SKU管理
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%)">
              <el-icon><Box /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.totalQuantity }}</div>
              <div class="stat-label">库存总量</div>
              <div class="stat-trend">
                {{ stats.inventoryCount }} 条记录
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)">
              <el-icon><OfficeBuilding /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.warehouseCount }}</div>
              <div class="stat-label">仓库数量</div>
              <div class="stat-trend success">
                <el-icon><TrendCharts /></el-icon> 分布管理
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-icon" style="background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.supplierCount }}</div>
              <div class="stat-label">供应商数量</div>
              <div class="stat-trend success">
                <el-icon><TrendCharts /></el-icon> 供应链
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 图表区域 -->
    <el-row :gutter="20" style="margin-top: 20px">
      <!-- 库存预警 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span><el-icon><Warning /></el-icon> 库存预警</span>
              <el-tag :type="lowStockItems.length > 0 ? 'danger' : 'success'">
                {{ lowStockItems.length }} 件商品
              </el-tag>
            </div>
          </template>
          <div class="low-stock-list" v-loading="loading">
            <el-empty v-if="lowStockItems.length === 0 && !loading" description="暂无库存预警" />
            <div v-for="item in lowStockItems.slice(0, 6)" :key="item.id" class="low-stock-item">
              <div class="item-info">
                <div class="item-name">{{ item.product?.name }}</div>
                <div class="item-sku">{{ item.product?.sku }}</div>
              </div>
              <div class="item-stock">
                <el-progress
                  :percentage="getStockPercentage(item)"
                  :color="getStockColor(item)"
                  :show-text="false"
                  style="width: 80px; margin-right: 10px"
                />
                <span class="stock-quantity" :style="{ color: getStockColor(item) }">
                  {{ item.quantity }} / {{ item.product?.min_stock }}
                </span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 仓库库存分布 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span><el-icon><DataAnalysis /></el-icon> 仓库库存分布</span>
            </div>
          </template>
          <div class="warehouse-stats" v-loading="loading">
            <el-empty v-if="warehouseStats.length === 0 && !loading" description="暂无数据" />
            <div v-for="stat in warehouseStats" :key="stat.warehouse_id" class="warehouse-stat-item">
              <div class="warehouse-info">
                <span class="warehouse-name">{{ stat.warehouse_name }}</span>
                <span class="warehouse-count">{{ stat.item_count }} 种商品</span>
              </div>
              <div class="warehouse-quantity">
                <span class="quantity-value">{{ stat.total_quantity }}</span>
                <span class="quantity-label">件</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 最近操作 -->
    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header>
            <div class="card-header">
              <span><el-icon><Clock /></el-icon> 最近出入库记录</span>
              <el-button type="primary" size="small" @click="$router.push('/transactions')">
                查看全部 <el-icon><ArrowRight /></el-icon>
              </el-button>
            </div>
          </template>
          <el-table :data="recentTransactions" stripe v-loading="loading" size="small">
            <el-table-column prop="transaction_no" label="流水号" width="150" />
            <el-table-column prop="product.name" label="商品" width="180" />
            <el-table-column prop="warehouse.name" label="仓库" width="100" />
            <el-table-column prop="transaction_type" label="类型" width="80">
              <template #default="{ row }">
                <el-tag :type="getTransactionTypeTag(row.transaction_type)" size="small">
                  {{ getTransactionTypeName(row.transaction_type) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="quantity" label="数量" width="80" align="right">
              <template #default="{ row }">
                <span :style="{ color: row.quantity > 0 ? '#67c23a' : '#f56c6c' }">
                  {{ row.quantity > 0 ? '+' : '' }}{{ row.quantity }}
                </span>
              </template>
            </el-table-column>
            <el-table-column prop="user.username" label="操作人" width="100" />
            <el-table-column prop="created_at" label="时间" width="160">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <!-- 快捷操作 -->
    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header>
            <span><el-icon><Operation /></el-icon> 快捷操作</span>
          </template>
          <div class="quick-actions">
            <el-button type="primary" @click="$router.push('/products')">
              <el-icon><Plus /></el-icon> 添加商品
            </el-button>
            <el-button type="success" @click="$router.push('/inventory')">
              <el-icon><CirclePlus /></el-icon> 商品入库
            </el-button>
            <el-button type="warning" @click="$router.push('/inventory')">
              <el-icon><Remove /></el-icon> 商品出库
            </el-button>
            <el-button type="info" @click="$router.push('/transactions')">
              <el-icon><List /></el-icon> 查看记录
            </el-button>
            <el-button @click="refreshData" :loading="loading">
              <el-icon><Refresh /></el-icon> 刷新数据
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { productApi, inventoryApi, warehouseApi, supplierApi } from '../api'

const router = useRouter()
const loading = ref(false)

const stats = reactive({
  productCount: 0,
  inventoryCount: 0,
  totalQuantity: 0,
  warehouseCount: 0,
  supplierCount: 0
})

const inventoryList = ref([])
const recentTransactions = ref([])

// 低库存商品
const lowStockItems = computed(() => {
  return inventoryList.value.filter((item: any) =>
    item.quantity <= (item.product?.min_stock || 0)
  ).sort((a: any, b: any) => a.quantity - b.quantity)
})

// 仓库统计
const warehouseStats = computed(() => {
  const statsMap = new Map()
  inventoryList.value.forEach((item: any) => {
    const whId = item.warehouse_id
    if (!statsMap.has(whId)) {
      statsMap.set(whId, {
        warehouse_id: whId,
        warehouse_name: item.warehouse?.name || '未知',
        item_count: 0,
        total_quantity: 0
      })
    }
    const stat = statsMap.get(whId)
    stat.item_count++
    stat.total_quantity += item.quantity
  })
  return Array.from(statsMap.values()).sort((a, b) => b.total_quantity - a.total_quantity)
})

const getStockPercentage = (item: any) => {
  const minStock = item.product?.min_stock || 1
  const quantity = Math.max(0, item.quantity)
  const percentage = Math.min(100, Math.round((quantity / minStock) * 100))
  return percentage
}

const getStockColor = (item: any) => {
  const minStock = item.product?.min_stock || 1
  if (item.quantity === 0) return '#909399'
  if (item.quantity < minStock) return '#f56c6c'
  if (item.quantity < minStock * 2) return '#e6a23c'
  return '#67c23a'
}

const getTransactionTypeName = (type: string) => {
  const typeMap: Record<string, string> = {
    'in': '入库',
    'out': '出库',
    'transfer_in': '调入',
    'transfer_out': '调出',
    'adjust': '调整'
  }
  return typeMap[type] || type
}

const getTransactionTypeTag = (type: string) => {
  const tagMap: Record<string, string> = {
    'in': 'success',
    'out': 'warning',
    'transfer_in': 'primary',
    'transfer_out': 'info',
    'adjust': 'danger'
  }
  return tagMap[type] || 'info'
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

const loadStats = async () => {
  loading.value = true
  try {
    const [productsRes, inventoryRes, warehousesRes, suppliersRes, transactionsRes] = await Promise.all([
      productApi.getList({ page: 1, page_size: 1 }),
      inventoryApi.getList({}),
      warehouseApi.getList(),
      supplierApi.getList(),
      inventoryApi.getTransactions({ page: 1, page_size: 10 })
    ])

    stats.productCount = productsRes.data?.total || 0
    inventoryList.value = inventoryRes.data || []
    stats.inventoryCount = inventoryList.value.length
    stats.totalQuantity = inventoryList.value.reduce((sum: number, item: any) => sum + item.quantity, 0)
    stats.warehouseCount = warehousesRes.data?.length || 0
    stats.supplierCount = suppliersRes.data?.length || 0
    recentTransactions.value = transactionsRes.data?.list || []
  } catch (error) {
    console.error('加载统计数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 数据已经在后端初始化完成，移除此按钮相关逻辑
const refreshData = () => {
  loadStats()
  ElMessage.success('数据刷新成功！')
}

onMounted(() => loadStats())
</script>

<style scoped>
.stat-card {
  cursor: pointer;
  transition: all 0.3s ease;
  border-radius: 12px;
  overflow: hidden;
}

.stat-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.12);
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 15px;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 26px;
  flex-shrink: 0;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
  line-height: 1;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 5px;
}

.stat-trend {
  font-size: 12px;
  color: #909399;
  margin-top: 5px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.stat-trend.success {
  color: #67c23a;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.low-stock-list {
  max-height: 280px;
  overflow-y: auto;
}

.low-stock-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.low-stock-item:last-child {
  border-bottom: none;
}

.item-info {
  flex: 1;
}

.item-name {
  font-size: 14px;
  color: #303133;
  margin-bottom: 4px;
}

.item-sku {
  font-size: 12px;
  color: #909399;
}

.item-stock {
  display: flex;
  align-items: center;
}

.stock-quantity {
  font-weight: 600;
  font-size: 14px;
  min-width: 70px;
  text-align: right;
}

.warehouse-stats {
  max-height: 280px;
  overflow-y: auto;
}

.warehouse-stat-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  margin-bottom: 8px;
  background: #f8f9fa;
  border-radius: 8px;
}

.warehouse-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.warehouse-name {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

.warehouse-count {
  font-size: 12px;
  color: #909399;
}

.warehouse-quantity {
  text-align: right;
}

.quantity-value {
  font-size: 20px;
  font-weight: bold;
  color: #409eff;
}

.quantity-label {
  font-size: 12px;
  color: #909399;
  margin-left: 2px;
}

.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.quick-actions .el-button {
  flex-shrink: 0;
}
</style>
