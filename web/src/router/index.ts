import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import TaskListView from '@/views/TaskListView.vue'
import TaskDetailView from '@/views/TaskDetailView.vue'
import ExecutionListView from '@/views/ExecutionListView.vue'

const routes: RouteRecordRaw[] = [
  { path: '/', redirect: '/tasks' },
  { path: '/tasks', component: TaskListView },
  { path: '/tasks/:id', component: TaskDetailView, props: true },
  { path: '/executions', component: ExecutionListView }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
