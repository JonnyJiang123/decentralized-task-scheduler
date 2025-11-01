/**
 * 测试执行日志功能
 * 验证任务名称和错误信息是否正确显示
 */

const API_BASE = 'http://localhost:4000/api';

async function sleep(ms: number) {
  return new Promise(resolve => setTimeout(resolve, ms));
}

async function createTask(name: string, url: string, shouldFail: boolean = false) {
  const response = await fetch(`${API_BASE}/tasks`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      name,
      url,
      type: 'once',
      timeout: 5000,
      retryCount: 0,
    }),
  });

  if (!response.ok) {
    throw new Error(`Failed to create task: ${response.statusText}`);
  }

  const task = await response.json();
  console.log(`✅ 创建任务: ${name} (ID: ${task.id})`);
  return task;
}

async function getExecutionLogs() {
  const response = await fetch(`${API_BASE}/executions`);
  if (!response.ok) {
    throw new Error(`Failed to get execution logs: ${response.statusText}`);
  }
  return await response.json();
}

async function main() {
  console.log('🧪 开始测试执行日志功能...\n');

  // 1. 创建一个会成功的任务
  console.log('1️⃣ 创建成功任务 (访问百度)...');
  const successTask = await createTask(
    '百度连接测试',
    'https://www.baidu.com'
  );
  
  // 等待任务执行
  console.log('⏳ 等待任务执行...');
  await sleep(3000);

  // 2. 创建一个会失败的任务 (无效URL)
  console.log('\n2️⃣ 创建失败任务 (无效URL)...');
  const failTask = await createTask(
    '连接失败测试',
    'https://invalid-domain-that-does-not-exist-12345.com'
  );
  
  // 等待任务执行
  console.log('⏳ 等待任务执行...');
  await sleep(3000);

  // 3. 获取执行日志
  console.log('\n3️⃣ 获取执行日志...');
  const logs = await getExecutionLogs();
  
  console.log(`\n📋 共有 ${logs.length} 条执行日志:\n`);
  
  for (const log of logs) {
    console.log(`━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━`);
    console.log(`任务名称: ${log.taskName || '❌ 未设置'}`);
    console.log(`任务ID:   ${log.taskId}`);
    console.log(`执行状态: ${log.success ? '✅ 成功' : '❌ 失败'}`);
    console.log(`开始时间: ${new Date(log.startTime).toLocaleString('zh-CN')}`);
    console.log(`结束时间: ${new Date(log.endTime).toLocaleString('zh-CN')}`);
    console.log(`耗时:     ${log.duration}ms`);
    console.log(`工作节点: ${log.workerId}`);
    
    if (log.error) {
      console.log(`错误信息: ${log.error}`);
    }
    
    if (log.response) {
      const preview = log.response.substring(0, 100);
      console.log(`响应预览: ${preview}${log.response.length > 100 ? '...' : ''}`);
    }
  }
  
  console.log(`━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`);

  // 验证结果
  console.log('🔍 验证结果:');
  
  let allPassed = true;
  
  // 检查是否有任务名称
  const hasTaskNames = logs.every(log => log.taskName && log.taskName !== 'undefined');
  if (hasTaskNames) {
    console.log('✅ 所有执行日志都包含任务名称');
  } else {
    console.log('❌ 部分执行日志缺少任务名称');
    allPassed = false;
  }
  
  // 检查失败的任务是否有错误信息
  const failedLogs = logs.filter(log => !log.success);
  const hasErrorMessages = failedLogs.every(log => log.error && log.error.length > 0);
  if (failedLogs.length > 0 && hasErrorMessages) {
    console.log('✅ 失败任务都包含错误信息');
  } else if (failedLogs.length > 0) {
    console.log('❌ 部分失败任务缺少错误信息');
    allPassed = false;
  }
  
  // 检查成功的任务
  const successLogs = logs.filter(log => log.success);
  if (successLogs.length > 0) {
    console.log('✅ 有成功执行的任务');
  }
  
  console.log(`\n${allPassed ? '🎉 所有测试通过！' : '⚠️ 部分测试失败！'}`);
  
  process.exit(allPassed ? 0 : 1);
}

main().catch(error => {
  console.error('❌ 测试失败:', error);
  process.exit(1);
});
