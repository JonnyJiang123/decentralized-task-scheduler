// 解析cron表达式并计算下一次执行时间
// 验证cron表达式的有效性
export function isValidCronExpression(cronExpression: string): boolean {
  if (!cronExpression || typeof cronExpression !== 'string') {
    return false;
  }

  // 分割cron表达式为5个部分
  const parts = cronExpression.split(' ').filter(part => part.trim() !== '');
  if (parts.length !== 5) {
    return false;
  }

  // 验证每个部分
  const validators = [
    // 分钟 (0-59)
    (part: string) => validateCronPart(part, 0, 59),
    // 小时 (0-23)
    (part: string) => validateCronPart(part, 0, 23),
    // 日 (1-31)
    (part: string) => validateCronPart(part, 1, 31),
    // 月 (1-12)
    (part: string) => validateCronPart(part, 1, 12),
    // 星期几 (0-7, 0和7都是周日)
    (part: string) => {
      if (part === '*') return true;
      
      // 处理列表
      if (part.includes(',')) {
        return part.split(',').every(p => validateCronPart(p, 0, 7));
      }
      
      // 处理范围
      if (part.includes('-')) {
        const [start, end] = part.split('-');
        const startNum = Number(start);
        const endNum = Number(end);
        return !isNaN(startNum) && !isNaN(endNum) && startNum >= 0 && endNum <= 7;
      }
      
      // 处理单个值
      const num = Number(part);
      return !isNaN(num) && num >= 0 && num <= 7;
    }
  ];

  // 验证每个部分
  for (let i = 0; i < 5; i++) {
    if (!validators[i](parts[i])) {
      return false;
    }
  }

  return true;
}

// 验证单个cron部分（适用于分钟、小时、日、月）
function validateCronPart(part: string, min: number, max: number): boolean {
  if (part === '*') return true;
  
  // 处理步长表达式
  if (part.includes('/')) {
    const [range, step] = part.split('/');
    const stepNum = Number(step);
    if (isNaN(stepNum) || stepNum <= 0) return false;
    
    // 验证范围部分
    if (range === '*') return true;
    if (range.includes('-')) {
      const [start, end] = range.split('-');
      const startNum = Number(start);
      const endNum = Number(end);
      return !isNaN(startNum) && !isNaN(endNum) && startNum >= min && endNum <= max;
    }
    return false;
  }
  
  // 处理列表
  if (part.includes(',')) {
    return part.split(',').every(p => {
      const num = Number(p);
      return !isNaN(num) && num >= min && num <= max;
    });
  }
  
  // 处理范围
  if (part.includes('-')) {
    const [start, end] = part.split('-');
    const startNum = Number(start);
    const endNum = Number(end);
    return !isNaN(startNum) && !isNaN(endNum) && startNum >= min && endNum <= max;
  }
  
  // 处理单个值
  const num = Number(part);
  return !isNaN(num) && num >= min && num <= max;
}

export function getNextCronExecutionTime(cronExpression: string, lastRunTime?: number): number {
  // 支持标准的5位cron格式：* * * * *
  // 分别代表：分钟(0-59)、小时(0-23)、日(1-31)、月(1-12)、星期(0-7, 0和7都是周日)
  const now = lastRunTime ? new Date(lastRunTime) : new Date();
  const [minute, hour, day, month, dayOfWeek] = cronExpression.split(' ').map(part => part.trim());
  
  // 创建下一个可能的执行时间
  const nextRun = new Date(now.getTime() + 60000); // 至少下一分钟
  nextRun.setSeconds(0, 0);
  
  // 计算下一个符合cron表达式的时间
  let found = false;
  let maxIterations = 5000; // 防止无限循环
  
  while (!found && maxIterations > 0) {
    maxIterations--;
    
    // 检查是否符合所有条件
    const checkMinute = minute === '*' || parseCronField(minute, nextRun.getMinutes());
    const checkHour = hour === '*' || parseCronField(hour, nextRun.getHours());
    const checkDay = day === '*' || parseCronField(day, nextRun.getDate());
    const checkMonth = month === '*' || parseCronField(month, nextRun.getMonth() + 1);
    
    // 处理星期几（0和7都是周日）
    let checkDayOfWeek = dayOfWeek === '*';
    if (!checkDayOfWeek) {
      const actualDay = nextRun.getDay(); // 0-6，0是周日
      checkDayOfWeek = parseCronField(dayOfWeek, actualDay) || 
                      (dayOfWeek.includes('7') && actualDay === 0);
    }
    
    if (checkMinute && checkHour && checkDay && checkMonth && checkDayOfWeek) {
      found = true;
    } else {
      // 否则增加一分钟继续检查
      nextRun.setTime(nextRun.getTime() + 60000);
    }
  }
  
  if (!found) {
    // 如果超过最大迭代次数仍未找到，返回一个默认值（1天后）
    return Date.now() + 24 * 60 * 60 * 1000;
  }
  
  return nextRun.getTime();
}

// 解析单个cron字段，支持范围、列表和步长
function parseCronField(field: string, value: number): boolean {
  // 处理范围，如 1-5
  if (field.includes('-')) {
    const [start, end] = field.split('-').map(Number);
    return value >= start && value <= end;
  }
  
  // 处理列表，如 1,3,5
  if (field.includes(',')) {
    const values = field.split(',').map(Number);
    return values.includes(value);
  }
  
  // 处理步长，如 */5 或 1-10/2
  if (field.includes('/')) {
    const [range, step] = field.split('/');
    const stepValue = Number(step);
    
    if (range === '*') {
      // 如 */5 表示每5个单位执行一次
      return value % stepValue === 0;
    } else if (range.includes('-')) {
      // 如 1-10/2 表示在1-10范围内每2个单位执行一次
      const [start, end] = range.split('-').map(Number);
      return value >= start && value <= end && (value - start) % stepValue === 0;
    }
  }
  
  // 处理单个值
  return Number(field) === value;
}

// 验证cron表达式格式是否正确
export function isValidCronExpression(expression: string): boolean {
  const parts = expression.trim().split(' ').filter(Boolean);
  if (parts.length !== 5) {
    return false;
  }
  
  // 验证每个部分
  const [minute, hour, day, month, dayOfWeek] = parts;
  
  // 验证分钟 (0-59)
  if (!isValidCronPart(minute, 0, 59)) {
    return false;
  }
  
  // 验证小时 (0-23)
  if (!isValidCronPart(hour, 0, 23)) {
    return false;
  }
  
  // 验证日 (1-31)
  if (!isValidCronPart(day, 1, 31)) {
    return false;
  }
  
  // 验证月 (1-12)
  if (!isValidCronPart(month, 1, 12)) {
    return false;
  }
  
  // 验证星期 (0-7, 0和7都是周日)
  if (!isValidCronPart(dayOfWeek, 0, 7)) {
    return false;
  }
  
  return true;
}

// 验证单个cron部分是否有效
function isValidCronPart(part: string, min: number, max: number): boolean {
  // 处理通配符
  if (part === '*') {
    return true;
  }
  
  // 处理范围
  if (part.includes('-')) {
    const [start, end] = part.split('-');
    const startNum = Number(start);
    const endNum = Number(end);
    return !isNaN(startNum) && !isNaN(endNum) && startNum >= min && endNum <= max;
  }
  
  // 处理列表
  if (part.includes(',')) {
    const values = part.split(',');
    return values.every(val => {
      const num = Number(val);
      return !isNaN(num) && num >= min && num <= max;
    });
  }
  
  // 处理步长
  if (part.includes('/')) {
    const [range, step] = part.split('/');
    const stepNum = Number(step);
    
    if (isNaN(stepNum) || stepNum <= 0) {
      return false;
    }
    
    if (range === '*') {
      return true;
    }
    
    if (range.includes('-')) {
      const [start, end] = range.split('-');
      const startNum = Number(start);
      const endNum = Number(end);
      return !isNaN(startNum) && !isNaN(endNum) && startNum >= min && endNum <= max;
    }
    
    return false;
  }
  
  // 处理单个值
  const num = Number(part);
  return !isNaN(num) && num >= min && num <= max;
}