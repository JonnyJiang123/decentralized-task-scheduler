<template>
  <el-container style="height: 100vh">
    <el-header style="background: #409eff; color: white; display: flex; align-items: center">
      <h1 style="margin: 0">分布式任务调度系统</h1>
      <el-menu
        :default-active="$route.path"
        mode="horizontal"
        background-color="#409eff"
        text-color="#fff"
        active-text-color="#ffd04b"
        router
        style="margin-left: 50px; flex: 1; border: none"
      >
        <el-menu-item index="/tasks">任务管理</el-menu-item>
        <el-menu-item index="/executions">执行记录</el-menu-item>
        <el-menu-item index="/metrics">系统监控</el-menu-item>
      </el-menu>
    </el-header>
    <el-main>
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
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
</style>

