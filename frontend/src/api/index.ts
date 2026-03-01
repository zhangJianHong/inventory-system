import request from '../utils/request'

export const authApi = {
  login: (data: { username: string; password: string }) => {
    return request({
      url: '/auth/login',
      method: 'post',
      data
    })
  },

  register: (data: { username: string; password: string; email: string }) => {
    return request({
      url: '/auth/register',
      method: 'post',
      data
    })
  }
}

export const productApi = {
  getList: (params: any) => {
    return request({
      url: '/products',
      method: 'get',
      params
    })
  },

  getDetail: (id: number) => {
    return request({
      url: `/products/${id}`,
      method: 'get'
    })
  },

  create: (data: any) => {
    return request({
      url: '/products',
      method: 'post',
      data
    })
  },

  update: (id: number, data: any) => {
    return request({
      url: `/products/${id}`,
      method: 'put',
      data
    })
  },

  delete: (id: number) => {
    return request({
      url: `/products/${id}`,
      method: 'delete'
    })
  }
}

export const inventoryApi = {
  getList: (params: any) => {
    return request({
      url: '/inventory',
      method: 'get',
      params
    })
  },

  getTransactions: (params: any) => {
    return request({
      url: '/inventory/transactions',
      method: 'get',
      params
    })
  },

  stockIn: (data: any) => {
    return request({
      url: '/inventory/in',
      method: 'post',
      data
    })
  },

  stockOut: (data: any) => {
    return request({
      url: '/inventory/out',
      method: 'post',
      data
    })
  },

  adjust: (data: any) => {
    return request({
      url: '/inventory/adjust',
      method: 'post',
      data
    })
  },

  transfer: (data: any) => {
    return request({
      url: '/inventory/transfer',
      method: 'post',
      data
    })
  }
}

export const warehouseApi = {
  getList: () => {
    return request({
      url: '/warehouses',
      method: 'get'
    })
  },

  create: (data: any) => {
    return request({
      url: '/warehouses',
      method: 'post',
      data
    })
  },

  update: (id: number, data: any) => {
    return request({
      url: `/warehouses/${id}`,
      method: 'put',
      data
    })
  },

  delete: (id: number) => {
    return request({
      url: `/warehouses/${id}`,
      method: 'delete'
    })
  }
}

export const supplierApi = {
  getList: () => {
    return request({
      url: '/suppliers',
      method: 'get'
    })
  },

  create: (data: any) => {
    return request({
      url: '/suppliers',
      method: 'post',
      data
    })
  },

  update: (id: number, data: any) => {
    return request({
      url: `/suppliers/${id}`,
      method: 'put',
      data
    })
  },

  delete: (id: number) => {
    return request({
      url: `/suppliers/${id}`,
      method: 'delete'
    })
  }
}
