import { Elysia, t } from 'elysia';
import type { TaskScheduler, Task } from '../core/interfaces';
import type { ClusterManager, WorkerNode } from '../core/interfaces';
import type { Logger } from '../core/interfaces';
import { isValidCronExpression } from '../common/cron_parser';
import { v4 as uuidv4 } from 'uuid';
import { join } from 'path';
import type { ExecutionRepository } from '../persistence/execution_repository';

// 创建API服务器
export function createApiServer(
  scheduler: TaskScheduler,
  clusterManager: ClusterManager,
  logger: Logger,
  executionRepository?: ExecutionRepository
): Elysia {
  const app = new Elysia();

  // 创建API组，带/api前缀
  const api = new Elysia({ prefix: '/api' });

    // 根路径重定向到UI页面
  app.get('/', () => {
    return new Response(undefined, {
      status: 302,
      headers: { Location: '/ui/index.html' }
    });
  });

  // 提供UI静态文件服务
  app.get('/ui/*', async ({ params, path }) => {
    try {
      // 构建文件路径，去掉 '/ui' 前缀
      const filePath = path.substring('/ui'.length);
      // 使用相对路径确保在不同环境中都能正确工作
      const fullPath = join(process.cwd(), 'src/ui', filePath || 'index.html');
      
      logger.log('debug', 'Attempting to serve static file', { fullPath });
      
      // 检查文件是否存在
      try {
        const file = await Bun.file(fullPath);
        const exists = await file.exists();
        
        if (!exists) {
          logger.log('warn', 'Static file not found', { fullPath });
          return {
            status: 404,
            body: { error: 'File not found' }
          };
        }
        
        // 设置适当的Content-Type
        const extension = filePath.split('.').pop() || '';
        let contentType = 'text/html';
        
        if (extension === 'css') contentType = 'text/css';
        else if (extension === 'js') contentType = 'application/javascript';
        else if (extension === 'json') contentType = 'application/json';
        else if (['png', 'jpg', 'jpeg', 'gif'].includes(extension)) {
          contentType = `image/${extension}`;
        }
        
        logger.log('debug', 'Serving static file', { fullPath, contentType });
        
        // 返回文件内容
        return new Response(file, {
          headers: {
            'Content-Type': contentType
          }
        });
      } catch (fileError) {
        logger.log('error', 'Error accessing file', {
          fullPath,
          error: fileError instanceof Error ? fileError.message : String(fileError)
        });
        return {
          status: 500,
          body: { error: 'Failed to access file' }
        };
      }
    } catch (error) {
      logger.log('error', 'Failed to serve static file', {
        path,
        error: error instanceof Error ? error.message : String(error)
      });
      return {
        status: 500,
        body: { error: 'Failed to serve static file' }
      };
    }
  });

  // 健康检查端点
  api.get('/health', () => ({
    status: 'ok',
    timestamp: Date.now(),
    version: '1.0.0'
  }));

  // 集群状态端点
  api.get('/cluster/stats', async () => {
    const stats = await clusterManager.getClusterStats();
    const workers = await clusterManager.getAllWorkers();
    return {
      ...stats,
      workers: workers.map(worker => ({
        id: worker.id,
        status: worker.status,
        load: worker.load,
        tasksRunning: worker.tasksRunning,
        tasksQueued: worker.tasksQueued,
        lastHeartbeat: new Date(worker.lastHeartbeat).toISOString()
      }))
    };
  });

  // 工作节点列表
  api.get('/workers', async () => {
    try {
      const workers = await clusterManager.getAllWorkers();
      return workers.map(worker => ({
        id: worker.id,
        url: worker.url,
        status: worker.status,
        load: worker.load,
        tasksRunning: worker.tasksRunning,
        tasksQueued: worker.tasksQueued,
        lastHeartbeat: new Date(worker.lastHeartbeat).toISOString(),
        isHealthy: worker.isHealthy
      }));
    } catch (error) {
      logger.log('error', 'Failed to get workers', { error: error instanceof Error ? error.message : String(error) });
      return new Response(
        JSON.stringify({ error: 'Failed to get workers' }),
        {
          status: 500,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  });

  // 工作节点详情
  api.get('/workers/:id', async ({ params }) => {
    try {
      const worker = await clusterManager.getWorkerById(params.id);
      if (!worker) {
        return new Response(
          JSON.stringify({ error: `Worker ${params.id} not found` }),
          {
            status: 404,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      return {
        id: worker.id,
        url: worker.url,
        status: worker.status,
        load: worker.load,
        tasksRunning: worker.tasksRunning,
        tasksQueued: worker.tasksQueued,
        lastHeartbeat: new Date(worker.lastHeartbeat).toISOString(),
        isHealthy: worker.isHealthy
      };
    } catch (error) {
      logger.log('error', 'Failed to get worker', { workerId: params.id, error: error instanceof Error ? error.message : String(error) });
      return new Response(
        JSON.stringify({ error: 'Failed to get worker' }),
        {
          status: 500,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  });

  // 调度器状态端点
  api.get('/scheduler/status', () => {
    const status = scheduler.getStatus();
    return {
      ...status,
      isLeader: clusterManager.isLeader()
    };
  });

  // 获取所有任务
  api.get('/tasks', async ({ query }) => {
    const { status, page, size, search } = query;
    // 测试期望即使状态参数无效，也应该返回所有任务而不是出错
    const validStatuses = ['active', 'paused'];
    let filterStatus: 'active' | 'paused' | undefined = undefined;
    
    if (status && validStatuses.includes(status as string)) {
      filterStatus = status as 'active' | 'paused';
    }
    
    const tasks = await scheduler.getAllTasks(filterStatus);
    
    // 如果有搜索关键词，进行过滤
    let filteredTasks = tasks;
    if (search) {
      const searchLower = (search as string).toLowerCase();
      filteredTasks = tasks.filter(task => 
        task.name.toLowerCase().includes(searchLower) || 
        task.url.toLowerCase().includes(searchLower)
      );
    }
    
    // 计算分页
    const pageNum = page ? parseInt(page as string) : 1;
    const pageSizeNum = size ? parseInt(size as string) : 10;
    const startIndex = (pageNum - 1) * pageSizeNum;
    const endIndex = startIndex + pageSizeNum;
    const paginatedTasks = filteredTasks.slice(startIndex, endIndex);
    
    return {
      data: paginatedTasks.map(task => formatTaskResponse(task)),
      total: filteredTasks.length,
      page: pageNum,
      size: pageSizeNum
    };
  });

  // 获取单个任务
  api.get('/tasks/:id', async ({ params }) => {
    try {
      const task = await scheduler.getTask(params.id);
      if (!task) {
        return new Response(
          JSON.stringify({ error: 'Task not found' }),
          {
            status: 404,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      return formatTaskResponse(task);
    } catch (error) {
      logger.log('error', 'Failed to get task', { taskId: params.id, error: error instanceof Error ? error.message : String(error) });
      return new Response(
        JSON.stringify({ error: error instanceof Error ? error.message : 'Failed to get task' }),
        {
          status: 500,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  });

  // 创建任务
  api.post('/tasks', async ({ body }) => {
    try {
      // 验证必要字段
      if (!body.name || !body.url) {
        return new Response(
          JSON.stringify({ error: 'Missing required fields: name and url are required' }),
          {
            status: 400,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      
      // 验证任务类型
      const validTypes = ['once', 'delayed', 'periodic', 'cron'];
      if (!validTypes.includes(body.type)) {
        return new Response(
          JSON.stringify({ error: 'Invalid task type. Valid types are: once, delayed, periodic, cron' }),
          {
            status: 400,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      
      // 验证cron表达式
      if (body.type === 'cron' && body.cronExpression) {
        // 导入验证函数
        const { isValidCronExpression } = await import('../common/cron_parser');
        if (!isValidCronExpression(body.cronExpression)) {
          return new Response(
            JSON.stringify({ error: 'Invalid cron expression' }),
            {
              status: 400,
              headers: { 'Content-Type': 'application/json' }
            }
          );
        }
      }
      
      const taskId = await scheduler.addTask(body);
      const task = await scheduler.getTask(taskId);
      if (!task) {
        return new Response(
          JSON.stringify({ error: 'Failed to create task' }),
          {
            status: 500,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      return new Response(
        JSON.stringify(formatTaskResponse(task)),
        {
          status: 201,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    } catch (error) {
      logger.log('error', 'Failed to create task', { error: error instanceof Error ? error.message : String(error) });
      return new Response(
        JSON.stringify({ error: error instanceof Error ? error.message : 'Failed to create task' }),
        {
          status: 400,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  }, {
    body: t.Object({
      name: t.String(),
      url: t.String(),
      type: t.Union([t.Literal('once'), t.Literal('delayed'), t.Literal('periodic'), t.Literal('cron')]),
      cronExpression: t.Optional(t.String()),
      interval: t.Optional(t.Number()),
      delay: t.Optional(t.Number()),
      params: t.Optional(t.Record(t.String(), t.String())),
      timeout: t.Optional(t.Number()),
      retryCount: t.Optional(t.Number()),
      retryInterval: t.Optional(t.Number()),
      description: t.Optional(t.String())
    })
  });

  // 更新任务
  api.put('/tasks/:id', async ({ params, body }) => {
    try {
      // 验证任务类型
      if (body.type && !['once', 'delayed', 'periodic', 'cron'].includes(body.type)) {
        return new Response(
          JSON.stringify({ error: 'Invalid task type. Must be one of: once, delayed, periodic, cron' }),
          {
            status: 400,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }

      // 验证cron表达式
      if (body.type === 'cron' && body.cronExpression) {
        if (!isValidCronExpression(body.cronExpression)) {
          return new Response(
            JSON.stringify({ error: 'Invalid cron expression' }),
            {
              status: 400,
              headers: { 'Content-Type': 'application/json' }
            }
          );
        }
      }

      const success = await scheduler.updateTask(params.id, body);
      if (!success) {
        return new Response(
          JSON.stringify({ error: 'Task not found' }),
          {
            status: 404,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      const updatedTask = await scheduler.getTask(params.id);
      if (!updatedTask) {
        return new Response(
          JSON.stringify({ error: 'Task not found' }),
          {
            status: 404,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      return new Response(
        JSON.stringify(formatTaskResponse(updatedTask)),
        {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    } catch (error) {
      logger.log('error', 'Failed to update task', {
        taskId: params.id,
        error: error instanceof Error ? error.message : String(error)
      });
      return new Response(
        JSON.stringify({ error: error instanceof Error ? error.message : 'Failed to update task' }),
        {
          status: 400,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  }, {
    body: t.Object({
      name: t.Optional(t.String()),
      url: t.Optional(t.String()),
      type: t.Optional(t.Union([t.Literal('once'), t.Literal('delayed'), t.Literal('periodic'), t.Literal('cron')])),
      cronExpression: t.Optional(t.String()),
      interval: t.Optional(t.Number()),
      delay: t.Optional(t.Number()),
      params: t.Optional(t.Record(t.String(), t.String())),
      timeout: t.Optional(t.Number()),
      retryCount: t.Optional(t.Number()),
      retryInterval: t.Optional(t.Number()),
      description: t.Optional(t.String()),
      status: t.Optional(t.Union([t.Literal('active'), t.Literal('paused')]))
    })
  });

  // 删除任务
  api.delete('/tasks/:id', async ({ params }) => {
    const success = await scheduler.deleteTask(params.id);
    if (!success) {
      return new Response(
        JSON.stringify({ error: 'Task not found' }),
        {
          status: 404,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
    return new Response(null, {
      status: 204
    });
  });

  // 暂停任务
  api.post('/tasks/:id/pause', async ({ params }) => {
    const success = await scheduler.pauseTask(params.id);
    if (!success) {
      return new Response(
        JSON.stringify({ error: 'Task not found' }),
        {
          status: 404,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
    const updatedTask = await scheduler.getTask(params.id);
    if (!updatedTask) {
      return new Response(
        JSON.stringify({ error: 'Task not found' }),
        {
          status: 404,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
    return formatTaskResponse(updatedTask);
  });

  // 恢复任务
  api.post('/tasks/:id/resume', async ({ params }) => {
    const success = await scheduler.resumeTask(params.id);
    if (!success) {
      return new Response(
        JSON.stringify({ error: 'Task not found' }),
        {
          status: 404,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
    const updatedTask = await scheduler.getTask(params.id);
    if (!updatedTask) {
      return new Response(
        JSON.stringify({ error: 'Task not found' }),
        {
          status: 404,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
    return formatTaskResponse(updatedTask);
  });

  // 触发任务执行
  api.post('/tasks/:id/trigger', async ({ params }) => {
    try {
      const task = await scheduler.getTask(params.id);
      if (!task) {
        return new Response(
          JSON.stringify({ error: 'Task not found' }),
          {
            status: 404,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }

      // 创建一个一次性的任务来触发执行
      const triggerTaskId = await scheduler.addTask({
        name: `Trigger for ${task.name}`,
        url: task.url,
        type: 'once',
        params: task.params,
        timeout: task.timeout,
        retryCount: task.retryCount,
        retryInterval: task.retryInterval,
        description: `Manual trigger for task ${task.id}`
      });

      return new Response(
        JSON.stringify({
          message: 'Task triggered successfully',
          triggerTaskId
        }),
        {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    } catch (error) {
      logger.log('error', 'Failed to trigger task', { 
        taskId: params.id, 
        error: error instanceof Error ? error.message : String(error) 
      });
      return new Response(
        JSON.stringify({ error: error instanceof Error ? error.message : 'Failed to trigger task' }),
        {
          status: 500,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  });

  // 获取执行日志列表
  api.get('/executions', async ({ query }) => {
    try {
      if (!executionRepository) {
        // 如果没有execution repository，返回空数组而不是错误对象
        return [];
      }

      const { taskId, limit = 100, offset = 0 } = query;
      const executions = await executionRepository.getExecutions(
        taskId as string,
        parseInt(limit as string, 10),
        parseInt(offset as string, 10)
      );

      // 直接返回数组，前端期望的是数组格式
      return executions || [];
    } catch (error) {
      logger.log('error', 'Failed to get executions', { error: error instanceof Error ? error.message : String(error) });
      // 出错时返回空数组，避免前端处理错误
      return [];
    }
  });

  // 获取单条执行日志详情
  api.get('/executions/:id', async ({ params }) => {
    try {
      if (!executionRepository) {
        return new Response(
          JSON.stringify({ error: 'Execution repository not available' }),
          {
            status: 501,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }

      const execution = await executionRepository.getExecutionById(params.id);
      if (!execution) {
        return new Response(
          JSON.stringify({ error: `Execution ${params.id} not found` }),
          {
            status: 404,
            headers: { 'Content-Type': 'application/json' }
          }
        );
      }
      return execution;
    } catch (error) {
      logger.log('error', 'Failed to get execution', { executionId: params.id, error: error instanceof Error ? error.message : String(error) });
      return new Response(
        JSON.stringify({ error: 'Failed to get execution' }),
        {
          status: 500,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  });

  // 获取最新执行日志
  api.get('/executions/latest', async ({ query }) => {
    try {
      if (!executionRepository) {
        // 如果没有execution repository，返回空数组
        return [];
      }

      const { limit = 50 } = query;
      const executions = await executionRepository.getLatestExecutions(parseInt(limit as string, 10));

      // 直接返回数组
      return executions || [];
    } catch (error) {
      logger.log('error', 'Failed to get latest executions', { error: error instanceof Error ? error.message : String(error) });
      // 出错时返回空数组
      return [];
    }
  });

  // 批量操作任务
  api.post('/tasks/batch', async ({ body }) => {
    try {
      const { action, taskIds } = body;
      const results = [];

      for (const taskId of taskIds) {
        try {
          let success = false;
          let message = '';

          switch (action) {
            case 'pause':
              success = await scheduler.pauseTask(taskId);
              message = success ? 'Task paused' : 'Task not found';
              break;
            case 'resume':
              success = await scheduler.resumeTask(taskId);
              message = success ? 'Task resumed' : 'Task not found';
              break;
            case 'delete':
              success = await scheduler.deleteTask(taskId);
              message = success ? 'Task deleted' : 'Task not found';
              break;
            default:
              message = 'Unknown action';
          }

          results.push({
            taskId,
            success,
            message
          });
        } catch (error) {
          results.push({
            taskId,
            success: false,
            message: error instanceof Error ? error.message : 'Failed to process task'
          });
        }
      }

      return new Response(
        JSON.stringify({
          total: taskIds.length,
          success: results.filter(r => r.success).length,
          results
        }),
        {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    } catch (error) {
      logger.log('error', 'Failed to perform batch operation', { 
        error: error instanceof Error ? error.message : String(error) 
      });
      return new Response(
        JSON.stringify({ error: error instanceof Error ? error.message : 'Failed to perform batch operation' }),
        {
          status: 400,
          headers: { 'Content-Type': 'application/json' }
        }
      );
    }
  }, {
    body: t.Object({
      action: t.String(),
      taskIds: t.Array(t.String())
    })
  });

  // 配置端点
  api.get('/config', () => ({
    maxConcurrentTasks: scheduler.getStatus().runningTasks + scheduler.getStatus().queuedTasks,
    workerId: scheduler.getStatus().workerId,
    leaderNodeId: clusterManager.getLeaderNodeId()
  }));

  // 错误处理中间件
  app.onError(({ code, error }) => {
    logger.log('error', 'API error', { code, message: error.message, stack: error.stack });

    // 在开发环境下提供更详细的错误信息
    const isDevelopment = process.env.NODE_ENV !== 'production';

    const errorBody = isDevelopment
      ? {
          error: 'Internal server error',
          details: {
            code,
            message: error.message,
            stack: error.stack
          }
        }
      : { error: 'Internal server error' };

    return new Response(
      JSON.stringify(errorBody),
      {
        status: 500,
        headers: { 'Content-Type': 'application/json' }
      }
    );
  });

  // 将API组添加到主应用
  app.use(api);

  return app;
}

// 向后兼容的服务器启动函数
export async function startServer(
  scheduler: TaskScheduler,
  clusterManager: ClusterManager,
  logger: Logger,
  port: number = 3000,
  executionRepository?: ExecutionRepository
) {
  const app = createApiServer(scheduler, clusterManager, logger, executionRepository);
  
  // 启动服务器
  const server = await app.listen(port);
  logger.log('info', `API server started on port ${port}`);
  
  // 返回服务器实例，便于关闭或进一步操作
  return server;
}

// 格式化任务响应
function formatTaskResponse(task: Task) {
  return {
    id: task.id,
    name: task.name,
    url: task.url,
    type: task.type,
    cronExpression: task.cronExpression,
    interval: task.interval,
    delay: task.delay,
    params: task.params,
    timeout: task.timeout,
    retryCount: task.retryCount,
    retryInterval: task.retryInterval,
    description: task.description,
    status: task.status,
    executionCount: task.executionCount,
    lastRunAt: task.lastRunAt ? new Date(task.lastRunAt).toISOString() : null,
    nextRunAt: task.nextRunAt ? new Date(task.nextRunAt).toISOString() : null,
    createdAt: new Date(task.createdAt).toISOString(),
    updatedAt: new Date(task.updatedAt).toISOString()
  };
}