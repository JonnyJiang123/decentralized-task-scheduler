#!/usr/bin/env bun
/**
 * 任务调度系统启动脚本
 * 支持单机模式和集群模式
 * 
 * 用法:
 *   单机模式: bun run start.ts
 *   集群模式: bun run start.ts --mode cluster --config ./cluster.config.json --node-id node-1
 */

import { TaskSchedulerApp, type AppConfig, type DeploymentMode } from './src/app';
import { parseArgs } from 'util';

/**
 * 解析命令行参数
 */
function parseCommandLineArgs(): Partial<AppConfig> {
  const { values } = parseArgs({
    args: process.argv.slice(2),
    options: {
      mode: {
        type: 'string',
        short: 'm',
        default: 'standalone'
      },
      config: {
        type: 'string',
        short: 'c'
      },
      'node-id': {
        type: 'string',
        short: 'n'
      },
      port: {
        type: 'string',
        short: 'p'
      },
      'raft-port': {
        type: 'string',
        short: 'r'
      },
      'enable-raft': {
        type: 'boolean',
        default: undefined
      },
      'log-level': {
        type: 'string',
        short: 'l'
      },
      help: {
        type: 'boolean',
        short: 'h'
      }
    },
    strict: true,
    allowPositionals: false
  });

  if (values.help) {
    printHelp();
    process.exit(0);
  }

  const config: Partial<AppConfig> = {};

  // 部署模式
  if (values.mode) {
    if (values.mode !== 'standalone' && values.mode !== 'cluster') {
      console.error(`❌ Invalid mode: ${values.mode}. Must be 'standalone' or 'cluster'`);
      process.exit(1);
    }
    config.mode = values.mode as DeploymentMode;
  }

  // 集群配置文件路径
  if (values.config) {
    config.clusterConfigPath = values.config;
  }

  // 节点ID
  if (values['node-id']) {
    config.nodeId = values['node-id'];
  }

  // 端口
  if (values.port) {
    config.port = parseInt(values.port, 10);
  }

  // Raft 端口
  if (values['raft-port']) {
    config.raftPort = parseInt(values['raft-port'], 10);
  }

  // 启用 Raft
  if (values['enable-raft'] !== undefined) {
    config.enableRaft = values['enable-raft'];
  }

  // 日志级别
  if (values['log-level']) {
    config.logLevel = values['log-level'] as 'debug' | 'info' | 'warn' | 'error';
  }

  return config;
}

/**
 * 打印帮助信息
 */
function printHelp(): void {
  console.log(`
┌─────────────────────────────────────────────────────────────┐
│   🚀 Bun 高性能任务调度系统                                 │
└─────────────────────────────────────────────────────────────┘

用法:
  bun run start.ts [选项]

选项:
  -m, --mode <mode>           部署模式: standalone（单机）或 cluster（集群）
                              默认: standalone

  -c, --config <path>         集群配置文件路径（集群模式必需）
                              示例: ./cluster.config.json

  -n, --node-id <id>          节点ID（集群模式必需）
                              示例: node-1

  -p, --port <port>           HTTP API 端口
                              默认: 3000

  -r, --raft-port <port>      Raft RPC 端口（集群模式）
                              默认: 3100

  --enable-raft               启用 Raft 协议（集群模式）
                              默认: false

  -l, --log-level <level>     日志级别: debug, info, warn, error
                              默认: info

  -h, --help                  显示此帮助信息

示例:

  单机模式:
    bun run start.ts

  单机模式（自定义端口）:
    bun run start.ts --port 8080

  集群模式:
    bun run start.ts \\
      --mode cluster \\
      --config ./cluster.config.json \\
      --node-id node-1 \\
      --port 3000 \\
      --raft-port 3100 \\
      --enable-raft

环境变量:
  NODE_ENV                    运行环境: development, production, test
  PORT                        HTTP API 端口
  RAFT_PORT                   Raft RPC 端口
  NODE_ID                     节点ID
  CLUSTER_CONFIG_PATH         集群配置文件路径
  ENABLE_RAFT                 启用 Raft: true/false
  LOG_LEVEL                   日志级别
  REPOSITORY_TYPE             存储类型: memory, file, mysql
  LOCK_TYPE                   分布式锁类型: memory, redis
  FILE_REPOSITORY_PATH        文件存储路径
  REDIS_URL                   Redis 连接URL

更多信息:
  - 文档: ./docs/
  - 集群部署指南: ./docs/RAFT_CLUSTER_GUIDE.md
  - 项目总结: ./PROJECT_SUMMARY.md
`);
}

/**
 * 验证集群模式配置
 */
function validateClusterConfig(config: Partial<AppConfig>): void {
  if (config.mode !== 'cluster') {
    return;
  }

  const errors: string[] = [];

  if (!config.clusterConfigPath) {
    errors.push('集群模式需要指定 --config 参数（集群配置文件路径）');
  }

  if (!config.nodeId) {
    errors.push('集群模式需要指定 --node-id 参数（节点ID）');
  }

  if (errors.length > 0) {
    console.error('\n❌ 配置错误:\n');
    errors.forEach(err => console.error(`  - ${err}`));
    console.error('\n使用 --help 查看帮助信息\n');
    process.exit(1);
  }
}

/**
 * 打印启动信息
 */
function printStartupInfo(config: Partial<AppConfig>): void {
  const mode = config.mode || 'standalone';
  const modeEmoji = mode === 'standalone' ? '💻' : '🌐';
  const modeName = mode === 'standalone' ? '单机模式' : '集群模式';

  console.log(`
┌─────────────────────────────────────────────────────────────┐
│   ${modeEmoji} 启动模式: ${modeName.padEnd(40, ' ')}   │
└─────────────────────────────────────────────────────────────┘
`);

  console.log('配置信息:');
  console.log(`  模式:        ${mode}`);
  console.log(`  节点ID:      ${config.nodeId || '自动生成'}`);
  console.log(`  HTTP端口:    ${config.port || 3000}`);

  if (mode === 'cluster') {
    console.log(`  Raft端口:    ${config.raftPort || 3100}`);
    console.log(`  启用Raft:    ${config.enableRaft ? '是' : '否'}`);
    console.log(`  配置文件:    ${config.clusterConfigPath}`);
  }

  console.log(`  日志级别:    ${config.logLevel || 'info'}`);
  console.log('');
}

/**
 * 主函数
 */
async function main(): Promise<void> {
  try {
    // 解析命令行参数
    const cliConfig = parseCommandLineArgs();

    // 验证配置
    validateClusterConfig(cliConfig);

    // 打印启动信息
    printStartupInfo(cliConfig);

    // 创建并初始化应用
    console.log('⏳ 正在初始化应用...\n');
    const app = new TaskSchedulerApp(cliConfig);
    await app.initialize();

    // 启动应用
    console.log('⏳ 正在启动服务器...\n');
    await app.start();

    console.log('✅ 应用启动成功!\n');
    
    // 打印访问信息
    const port = cliConfig.port || 3000;
    console.log('访问地址:');
    console.log(`  🌐 Web UI:       http://localhost:${port}/ui`);
    console.log(`  📡 API 文档:     http://localhost:${port}/api/health`);
    console.log(`  📊 系统状态:     http://localhost:${port}/api/scheduler/status`);
    
    if (cliConfig.mode === 'cluster') {
      const raftPort = cliConfig.raftPort || 3100;
      console.log(`  🔗 Raft 端口:    ${raftPort}`);
    }
    
    console.log('\n按 Ctrl+C 停止服务器\n');

  } catch (error) {
    console.error('\n❌ 应用启动失败:\n');
    console.error(error instanceof Error ? error.message : String(error));
    console.error('');
    process.exit(1);
  }
}

// 运行主函数
main();
