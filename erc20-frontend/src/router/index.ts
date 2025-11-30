import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from '../views/DashboardView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'dashboard',
      component: DashboardView,
    },
    {
      path: '/balance/:address',
      name: 'balance-detail',
      component: () => import('../views/BalanceDetailView.vue'),
    },
    {
      path: '/token-operations',
      name: 'token-operations',
      component: () => import('../views/TokenOperationsView.vue'),
    },
  ],
})

export default router
