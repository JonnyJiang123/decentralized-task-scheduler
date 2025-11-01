<template>
  <el-container style="height: 100vh">
    <el-header style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; display: flex; align-items: center; box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1); padding: 0 30px">
      <div style="display: flex; align-items: center; gap: 15px">
        <el-icon :size="32" style="color: #ffd04b">
          <DataBoard />
        </el-icon>
        <h1 style="margin: 0; font-size: 24px; font-weight: 600; letter-spacing: 0.5px">
          任务调度系统
        </h1>
        <el-tag type="success" effect="dark" size="small" style="margin-left: 10px">
          v1.0.0
        </el-tag>
      </div>
      <el-menu
        :default-active="$route.path"
        mode="horizontal"
        background-color="transparent"
        text-color="rgba(255, 255, 255, 0.95)"
        active-text-color="#ffd04b"
        router
        style="margin-left: auto; flex: none; border: none; font-size: 16px"
      >
        <el-menu-item index="/tasks" style="border-radius: 8px; margin: 0 5px; font-weight: 500">
          <el-icon><Document /></el-icon>
          <span style="margin-left: 8px; font-size: 16px">任务管理</span>
        </el-menu-item>
        <el-menu-item index="/executions" style="border-radius: 8px; margin: 0 5px; font-weight: 500">
          <el-icon><List /></el-icon>
          <span style="margin-left: 8px; font-size: 16px">执行记录</span>
        </el-menu-item>
        <el-menu-item index="/metrics" style="border-radius: 8px; margin: 0 5px; font-weight: 500; background-color: rgba(255, 208, 75, 0.2)">
          <el-icon style="color: #ffd04b"><Monitor /></el-icon>
          <span style="margin-left: 8px; font-size: 16px; color: #ffd04b">系统监控</span>
        </el-menu-item>
      </el-menu>
    </el-header>
    <el-main style="background: #f5f7fa; padding: 20px">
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
  background-color: rgba(255, 255, 255, 0.1) !important;
  transition: all 0.3s;
}

.el-menu--horizontal .el-menu-item.is-active {
  background-color: rgba(255, 208, 75, 0.2) !important;
  transition: all 0.3s;
}
</style>

