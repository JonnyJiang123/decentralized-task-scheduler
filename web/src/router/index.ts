import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import TaskListView from '@/views/TaskListView.vue'
import TaskDetailView from '@/views/TaskDetailView.vue'
import TaskExecutionHistoryView from "@/views/TaskExecutionHistoryView.vue";
import ExecutionListView from "@/views/ExecutionListView.vue";
import MetricsView from "@/views/MetricsView.vue";

const routes: RouteRecordRaw[] = [
  { path: "/", redirect: "/tasks" },
  { path: "/tasks", component: TaskListView },
  { path: "/tasks/:id", component: TaskDetailView, props: true },
  {
    path: "/tasks/:id/history",
    component: TaskExecutionHistoryView,
    props: true,
  },
  { path: "/executions", component: ExecutionListView },
  { path: "/metrics", component: MetricsView },
];

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
