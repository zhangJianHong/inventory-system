import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../stores/user'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('../views/Login.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/',
      component: () => import('../views/Layout.vue'),
      meta: { requiresAuth: true },
      redirect: '/dashboard',
      children: [
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('../views/Dashboard.vue')
        },
        {
          path: 'products',
          name: 'Products',
          component: () => import('../views/Products.vue')
        },
        {
          path: 'inventory',
          name: 'Inventory',
          component: () => import('../views/Inventory.vue')
        },
        {
          path: 'transactions',
          name: 'Transactions',
          component: () => import('../views/Transactions.vue')
        },
        {
          path: 'warehouses',
          name: 'Warehouses',
          component: () => import('../views/Warehouses.vue'),
          meta: { requiresAdmin: true }
        },
        {
          path: 'suppliers',
          name: 'Suppliers',
          component: () => import('../views/Suppliers.vue'),
          meta: { requiresAdmin: true }
        },
        {
          path: 'users',
          name: 'Users',
          component: () => import('../views/Users.vue'),
          meta: { requiresAdmin: true }
        }
      ]
    }
  ]
})

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()

  if (to.meta.requiresAuth && !userStore.token) {
    next('/login')
  } else if (to.path === '/login' && userStore.token) {
    next('/')
  } else if (to.meta.requiresAdmin && !userStore.isAdmin()) {
    // 需要管理员权限但当前用户不是管理员
    next('/dashboard')
  } else {
    next()
  }
})

export default router
