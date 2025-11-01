<template>
  <el-container style="height: 100vh">
    <el-header style="background: #001529; color: white; display: flex; align-items: center; box-shadow: 0 2px 8px rgba(0,0,0,0.1); padding: 0 30px; height: 60px">
      <div style="display: flex; align-items: center; gap: 12px">
        <el-icon :size="28" style="color: #1890ff">
          <DataBoard />
        </el-icon>
        <h1 style="margin: 0; font-size: 20px; font-weight: 600; letter-spacing: 0.5px; color: white">
          任务调度系统
        </h1>
        <el-tag type="success" effect="plain" size="small" style="margin-left: 8px; border-color: #52c41a; color: #52c41a">
          v1.0.0
        </el-tag>
      </div>
      <el-menu
        :default-active="$route.path"
        mode="horizontal"
        background-color="#001529"
        text-color="rgba(255, 255, 255, 0.85)"
        active-text-color="#1890ff"
        router
        style="margin-left: auto; flex: none; border: none; font-size: 14px"
      >
        <el-menu-item index="/tasks" style="margin: 0 4px; height: 60px; line-height: 60px">
          <el-icon :size="16"><Document /></el-icon>
          <span style="margin-left: 6px; font-size: 14px">任务管理</span>
        </el-menu-item>
        <el-menu-item index="/executions" style="margin: 0 4px; height: 60px; line-height: 60px">
          <el-icon :size="16"><List /></el-icon>
          <span style="margin-left: 6px; font-size: 14px">执行记录</span>
        </el-menu-item>
        <el-menu-item index="/metrics" style="margin: 0 4px; height: 60px; line-height: 60px">
          <el-icon :size="16"><Monitor /></el-icon>
          <span style="margin-left: 6px; font-size: 14px">系统监控</span>
        </el-menu-item>
      </el-menu>
    </el-header>
    <el-main style="background: #f0f2f5; padding: 24px">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
import { DataBoard, Document, List, Monitor } from '@element-plus/icons-vue'
</script>

<style>
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Oxygen',
    'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans', 'Helvetica Neue',
    sans-serif;
}

#app {
  height: 100vh;
}

/* 美化菜单项hover效果 */
.el-menu--horizontal .el-menu-item:hover {
  background-color: rgba(255, 255, 255, 0.08) !important;
}

.el-menu--horizontal .el-menu-item.is-active {
  border-bottom: 2px solid #1890ff !important;
  background-color: rgba(24, 144, 255, 0.1) !important;
}

.el-menu--horizontal .el-menu-item {
  border-bottom: 2px solid transparent;
  transition: all 0.3s ease;
}
</style>

