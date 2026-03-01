import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface UserInfo {
  id: number
  username: string
  email: string
  role: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(null)

  function setToken(newToken: string) {
    token.value = newToken
    localStorage.setItem('token', newToken)
  }

  function setUserInfo(info: UserInfo) {
    userInfo.value = info
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
  }

  // 判断是否是管理员
  function isAdmin(): boolean {
    return userInfo.value?.role === 'admin'
  }

  // 判断是否有权限
  function hasPermission(action: string): boolean {
    if (isAdmin()) return true

    // 普通用户权限
    const userPermissions = [
      'view:products',
      'view:inventory',
      'view:transactions',
      'create:stock_in',
      'create:stock_out'
    ]

    return userPermissions.includes(action)
  }

  return {
    token,
    userInfo,
    setToken,
    setUserInfo,
    logout,
    isAdmin,
    hasPermission
  }
})
