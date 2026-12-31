import { createRouter, createWebHistory } from 'vue-router'
import Home from '../view/HomeView.vue'
import Tree from '../view/TreeView.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home,
  },
  {
    path: '/tree/:code',
    name: 'Tree',
    component: Tree,
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

export default router
