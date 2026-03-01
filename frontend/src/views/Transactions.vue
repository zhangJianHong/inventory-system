<template>
  <div class="transactions">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>出入库记录</span>
          <el-button type="primary" @click="loadTransactions" :icon="Refresh">刷新</el-button>
        </div>
      </template>

      <!-- 筛选条件 -->
      <div class="filter-bar">
        <el-select v-model="filters.product_id" placeholder="选择商品" clearable filterable style="width: 200px" @change="handleFilterChange">
          <el-option v-for="p in products" :key="p.id" :label="`${p.sku} - ${p.name}`" :value="p.id" />
        </el-select>
        <el-select v-model="filters.warehouse_id" placeholder="选择仓库" clearable style="width: 150px; margin-left: 10px" @change="handleFilterChange">
          <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
        </el-select>
        <el-select v-model="filters.transaction_type" placeholder="操作类型" clearable style="width: 120px; margin-left: 10px" @change="handleFilterChange">
          <el-option label="入库" value="in" />
          <el-option label="出库" value="out" />
          <el-option label="调拨" value="transfer" />
          <el-option label="调整" value="adjust" />
        </el-select>
      </div>

      <el-table :data="transactions" border stripe v-loading="loading" style="margin-top: 15px">
        <el-table-column prop="transaction_no" label="流水号" width="160" />
        <el-table-column prop="product.sku" label="SKU" width="100" />
        <el-table-column prop="product.name" label="商品名称" width="180" show-overflow-tooltip />
        <el-table-column prop="warehouse.name" label="仓库" width="100" />
        <el-table-column prop="transaction_type" label="操作类型" width="80">
          <template #default="{ row }">
            <el-tag :type="getTransactionTypeTag(row.transaction_type)">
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
        <el-table-column prop="before_quantity" label="变动前" width="80" align="right" />
        <el-table-column prop="after_quantity" label="变动后" width="80" align="right" />
        <el-table-column prop="supplier.name" label="供应商" width="120" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.supplier?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="reference_no" label="参考单号" width="120" />
        <el-table-column prop="remark" label="备注" min-width="150" show-overflow-tooltip />
        <el-table-column prop="user.username" label="操作人" width="100" />
        <el-table-column prop="created_at" label="操作时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.page_size"
          :total="pagination.total"
          :page-sizes="[20, 50, 100, 200]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadTransactions"
          @current-change="loadTransactions"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { inventoryApi, productApi, warehouseApi } from '../api'

const loading = ref(false)
const transactions = ref([])
const products = ref([])
const warehouses = ref([])

const filters = reactive({
  product_id: undefined as number | undefined,
  warehouse_id: undefined as number | undefined,
  transaction_type: ''
})

const pagination = reactive({
  page: 1,
  page_size: 20,
  total: 0
})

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

const loadTransactions = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.page_size,
      product_id: filters.product_id,
      warehouse_id: filters.warehouse_id
    }

    const res = await inventoryApi.getTransactions(params)
    transactions.value = res.data?.list || []

    // 前端过滤交易类型
    if (filters.transaction_type) {
      transactions.value = transactions.value.filter((t: any) => {
        if (filters.transaction_type === 'transfer') {
          return t.transaction_type === 'transfer_in' || t.transaction_type === 'transfer_out'
        }
        return t.transaction_type === filters.transaction_type
      })
    }

    pagination.total = res.data?.total || 0
  } catch (error) {
    console.error('加载出入库记录失败:', error)
  } finally {
    loading.value = false
  }
}

const loadBaseData = async () => {
  try {
    const [productsRes, warehousesRes] = await Promise.all([
      productApi.getList({ page: 1, page_size: 1000 }),
      warehouseApi.getList()
    ])
    products.value = productsRes.data?.list || []
    warehouses.value = warehousesRes.data || []
  } catch (error) {
    console.error('加载基础数据失败:', error)
  }
}

const handleFilterChange = () => {
  pagination.page = 1
  loadTransactions()
}

onMounted(() => {
  loadBaseData()
  loadTransactions()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 15px;
}
</style>
