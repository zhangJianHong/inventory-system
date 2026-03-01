<template>
  <div class="inventory">
    <!-- 库存列表 -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>库存管理</span>
          <div class="header-actions">
            <el-select v-model="filterWarehouse" placeholder="选择仓库" clearable style="width: 200px; margin-right: 10px" @change="loadInventory">
              <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
            </el-select>
            <el-button-group>
              <el-button type="success" @click="showStockInDialog">
                <el-icon><CirclePlus /></el-icon> 入库
              </el-button>
              <el-button type="warning" @click="showStockOutDialog">
                <el-icon><Remove /></el-icon> 出库
              </el-button>
              <el-button v-if="userStore.isAdmin()" type="primary" @click="showTransferDialog">
                <el-icon><Sort /></el-icon> 调拨
              </el-button>
              <el-button v-if="userStore.isAdmin()" @click="showAdjustDialog">
                <el-icon><Edit /></el-icon> 调整
              </el-button>
            </el-button-group>
          </div>
        </div>
      </template>

      <el-table :data="inventoryList" border stripe v-loading="loading">
        <el-table-column prop="product.sku" label="SKU" width="120" />
        <el-table-column prop="product.name" label="商品名称" />
        <el-table-column prop="warehouse.name" label="仓库" width="120" />
        <el-table-column prop="quantity" label="库存数量" width="100" align="right">
          <template #default="{ row }">
            <span :class="{ 'low-stock': row.quantity <= row.product.min_stock }">
              {{ row.quantity }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="locked_quantity" label="锁定数量" width="100" align="right" />
        <el-table-column prop="product.min_stock" label="最小库存" width="100" align="right" />
        <el-table-column label="库存状态" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.quantity <= row.product.min_stock" type="danger">库存不足</el-tag>
            <el-tag v-else-if="row.quantity <= row.product.min_stock * 2" type="warning">库存偏低</el-tag>
            <el-tag v-else type="success">正常</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="updated_at" label="更新时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.updated_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 入库对话框 -->
    <el-dialog v-model="stockInVisible" title="入库操作" width="600px">
      <el-form :model="stockInForm" :rules="stockInRules" ref="stockInFormRef" label-width="100px">
        <el-form-item label="商品" prop="product_id">
          <el-select v-model="stockInForm.product_id" placeholder="请选择商品" filterable style="width: 100%">
            <el-option v-for="p in products" :key="p.id" :label="`${p.sku} - ${p.name}`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="仓库" prop="warehouse_id">
          <el-select v-model="stockInForm.warehouse_id" placeholder="请选择仓库" style="width: 100%">
            <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="入库数量" prop="quantity">
          <el-input-number v-model="stockInForm.quantity" :min="1" style="width: 100%" />
        </el-form-item>
        <el-form-item label="供应商">
          <el-select v-model="stockInForm.supplier_id" placeholder="请选择供应商" clearable style="width: 100%">
            <el-option v-for="s in suppliers" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="参考单号">
          <el-input v-model="stockInForm.reference_no" placeholder="请输入参考单号" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="stockInForm.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="stockInVisible = false">取消</el-button>
        <el-button type="primary" @click="handleStockIn" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>

    <!-- 出库对话框 -->
    <el-dialog v-model="stockOutVisible" title="出库操作" width="600px">
      <el-form :model="stockOutForm" :rules="stockOutRules" ref="stockOutFormRef" label-width="100px">
        <el-form-item label="商品" prop="product_id">
          <el-select v-model="stockOutForm.product_id" placeholder="请选择商品" filterable style="width: 100%">
            <el-option v-for="p in products" :key="p.id" :label="`${p.sku} - ${p.name}`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="仓库" prop="warehouse_id">
          <el-select v-model="stockOutForm.warehouse_id" placeholder="请选择仓库" style="width: 100%">
            <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="出库数量" prop="quantity">
          <el-input-number v-model="stockOutForm.quantity" :min="1" style="width: 100%" />
        </el-form-item>
        <el-form-item label="参考单号">
          <el-input v-model="stockOutForm.reference_no" placeholder="请输入参考单号" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="stockOutForm.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="stockOutVisible = false">取消</el-button>
        <el-button type="primary" @click="handleStockOut" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>

    <!-- 调拨对话框 -->
    <el-dialog v-model="transferVisible" title="库存调拨" width="600px">
      <el-form :model="transferForm" :rules="transferRules" ref="transferFormRef" label-width="120px">
        <el-form-item label="商品" prop="product_id">
          <el-select v-model="transferForm.product_id" placeholder="请选择商品" filterable style="width: 100%">
            <el-option v-for="p in products" :key="p.id" :label="`${p.sku} - ${p.name}`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="调出仓库" prop="from_warehouse_id">
          <el-select v-model="transferForm.from_warehouse_id" placeholder="请选择调出仓库" style="width: 100%">
            <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="调入仓库" prop="to_warehouse_id">
          <el-select v-model="transferForm.to_warehouse_id" placeholder="请选择调入仓库" style="width: 100%">
            <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="调拨数量" prop="quantity">
          <el-input-number v-model="transferForm.quantity" :min="1" style="width: 100%" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="transferForm.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="transferVisible = false">取消</el-button>
        <el-button type="primary" @click="handleTransfer" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>

    <!-- 调整对话框 -->
    <el-dialog v-model="adjustVisible" title="库存调整" width="600px">
      <el-form :model="adjustForm" :rules="adjustRules" ref="adjustFormRef" label-width="100px">
        <el-form-item label="商品" prop="product_id">
          <el-select v-model="adjustForm.product_id" placeholder="请选择商品" filterable style="width: 100%">
            <el-option v-for="p in products" :key="p.id" :label="`${p.sku} - ${p.name}`" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="仓库" prop="warehouse_id">
          <el-select v-model="adjustForm.warehouse_id" placeholder="请选择仓库" style="width: 100%">
            <el-option v-for="wh in warehouses" :key="wh.id" :label="wh.name" :value="wh.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="调整数量" prop="quantity">
          <el-input-number v-model="adjustForm.quantity" style="width: 100%" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px">
            正数增加，负数减少
          </span>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="adjustForm.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="adjustVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdjust" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../stores/user'
import { inventoryApi, productApi, warehouseApi, supplierApi } from '../api'

const userStore = useUserStore()

const loading = ref(false)
const submitLoading = ref(false)
const filterWarehouse = ref<number>()

// 对话框显示状态
const stockInVisible = ref(false)
const stockOutVisible = ref(false)
const transferVisible = ref(false)
const adjustVisible = ref(false)

// 表单引用
const stockInFormRef = ref()
const stockOutFormRef = ref()
const transferFormRef = ref()
const adjustFormRef = ref()

// 数据列表
const inventoryList = ref([])
const products = ref([])
const warehouses = ref([])
const suppliers = ref([])

// 入库表单
const stockInForm = reactive({
  product_id: undefined as number | undefined,
  warehouse_id: undefined as number | undefined,
  quantity: 1,
  supplier_id: undefined as number | undefined,
  reference_no: '',
  remark: ''
})

// 出库表单
const stockOutForm = reactive({
  product_id: undefined as number | undefined,
  warehouse_id: undefined as number | undefined,
  quantity: 1,
  reference_no: '',
  remark: ''
})

// 调拨表单
const transferForm = reactive({
  product_id: undefined as number | undefined,
  from_warehouse_id: undefined as number | undefined,
  to_warehouse_id: undefined as number | undefined,
  quantity: 1,
  remark: ''
})

// 调整表单
const adjustForm = reactive({
  product_id: undefined as number | undefined,
  warehouse_id: undefined as number | undefined,
  quantity: 0,
  remark: ''
})

// 验证规则
const stockInRules = {
  product_id: [{ required: true, message: '请选择商品', trigger: 'change' }],
  warehouse_id: [{ required: true, message: '请选择仓库', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入入库数量', trigger: 'blur' }]
}

const stockOutRules = {
  product_id: [{ required: true, message: '请选择商品', trigger: 'change' }],
  warehouse_id: [{ required: true, message: '请选择仓库', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入出库数量', trigger: 'blur' }]
}

const transferRules = {
  product_id: [{ required: true, message: '请选择商品', trigger: 'change' }],
  from_warehouse_id: [{ required: true, message: '请选择调出仓库', trigger: 'change' }],
  to_warehouse_id: [{ required: true, message: '请选择调入仓库', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入调拨数量', trigger: 'blur' }]
}

const adjustRules = {
  product_id: [{ required: true, message: '请选择商品', trigger: 'change' }],
  warehouse_id: [{ required: true, message: '请选择仓库', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入调整数量', trigger: 'blur' }]
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

const loadInventory = async () => {
  loading.value = true
  try {
    const res = await inventoryApi.getList({ warehouse_id: filterWarehouse.value })
    inventoryList.value = res.data || []
  } catch (error) {
    console.error('加载库存列表失败:', error)
  } finally {
    loading.value = false
  }
}

const loadBaseData = async () => {
  try {
    const [productsRes, warehousesRes, suppliersRes] = await Promise.all([
      productApi.getList({ page: 1, page_size: 1000 }),
      warehouseApi.getList(),
      supplierApi.getList()
    ])
    products.value = productsRes.data?.list || []
    warehouses.value = warehousesRes.data || []
    suppliers.value = suppliersRes.data || []
  } catch (error) {
    console.error('加载基础数据失败:', error)
  }
}

const showStockInDialog = () => {
  Object.assign(stockInForm, {
    product_id: undefined,
    warehouse_id: filterWarehouse.value,
    quantity: 1,
    supplier_id: undefined,
    reference_no: '',
    remark: ''
  })
  stockInVisible.value = true
}

const showStockOutDialog = () => {
  Object.assign(stockOutForm, {
    product_id: undefined,
    warehouse_id: filterWarehouse.value,
    quantity: 1,
    reference_no: '',
    remark: ''
  })
  stockOutVisible.value = true
}

const showTransferDialog = () => {
  Object.assign(transferForm, {
    product_id: undefined,
    from_warehouse_id: undefined,
    to_warehouse_id: undefined,
    quantity: 1,
    remark: ''
  })
  transferVisible.value = true
}

const showAdjustDialog = () => {
  Object.assign(adjustForm, {
    product_id: undefined,
    warehouse_id: filterWarehouse.value,
    quantity: 0,
    remark: ''
  })
  adjustVisible.value = true
}

const handleStockIn = async () => {
  await stockInFormRef.value?.validate()
  submitLoading.value = true

  try {
    await inventoryApi.stockIn(stockInForm)
    ElMessage.success('入库成功')
    stockInVisible.value = false
    loadInventory()
  } catch (error) {
    console.error('入库失败:', error)
  } finally {
    submitLoading.value = false
  }
}

const handleStockOut = async () => {
  await stockOutFormRef.value?.validate()
  submitLoading.value = true

  try {
    await inventoryApi.stockOut(stockOutForm)
    ElMessage.success('出库成功')
    stockOutVisible.value = false
    loadInventory()
  } catch (error) {
    console.error('出库失败:', error)
  } finally {
    submitLoading.value = false
  }
}

const handleTransfer = async () => {
  await transferFormRef.value?.validate()

  if (transferForm.from_warehouse_id === transferForm.to_warehouse_id) {
    ElMessage.warning('调出仓库和调入仓库不能相同')
    return
  }

  submitLoading.value = true

  try {
    await inventoryApi.transfer(transferForm)
    ElMessage.success('调拨成功')
    transferVisible.value = false
    loadInventory()
  } catch (error) {
    console.error('调拨失败:', error)
  } finally {
    submitLoading.value = false
  }
}

const handleAdjust = async () => {
  await adjustFormRef.value?.validate()
  submitLoading.value = true

  try {
    await inventoryApi.adjust(adjustForm)
    ElMessage.success('调整成功')
    adjustVisible.value = false
    loadInventory()
  } catch (error) {
    console.error('调整失败:', error)
  } finally {
    submitLoading.value = false
  }
}

onMounted(() => {
  loadBaseData()
  loadInventory()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  align-items: center;
}

.low-stock {
  color: #f56c6c;
  font-weight: bold;
}
</style>
