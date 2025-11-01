# Git 操作快速参考

## 仓库信息

- **Gitee 仓库地址**: https://gitee.com/jonnyjiang/decentralized-task-scheduler
- **用户名**: jonnyjiang
- **分支**: main

## 常用命令

### 查看状态
```bash
git status
```

### 添加文件
```bash
# 添加所有修改的文件
git add .

# 添加特定文件
git add <文件名>
```

### 提交更改
```bash
git commit -m "提交信息"
```

### 推送到远程仓库
```bash
# 推送到 main 分支
git push origin main

# 首次推送并设置上游分支
git push -u origin main
```

### 拉取最新代码
```bash
git pull origin main
```

### 查看提交历史
```bash
# 查看简洁的提交历史
git log --oneline

# 查看详细的提交历史
git log
```

### 查看远程仓库
```bash
git remote -v
```

### 分支操作
```bash
# 查看所有分支
git branch -a

# 创建新分支
git branch <分支名>

# 切换分支
git checkout <分支名>

# 创建并切换到新分支
git checkout -b <分支名>
```

## 完整工作流程

### 1. 修改代码后提交并推送
```bash
# 查看修改
git status

# 添加修改
git add .

# 提交
git commit -m "描述本次修改"

# 推送
git push origin main
```

### 2. 同步远程更新
```bash
# 拉取最新代码
git pull origin main

# 如果有冲突，解决冲突后
git add .
git commit -m "解决冲突"
git push origin main
```

## 配置信息

### 用户配置
```bash
git config --global user.name "JonnyJiang"
git config --global user.email "jonnyjiang219@gmail.com"
```

### 查看配置
```bash
git config --global --list
```

## 当前配置状态

✅ Git 已初始化
✅ 用户名和邮箱已配置
✅ 远程仓库已添加
✅ 首次提交已完成
✅ 代码已推送到 Gitee

## 项目统计

- **提交次数**: 1
- **文件数**: 73
- **代码行数**: 22,769+

## 在线访问

访问你的仓库: https://gitee.com/jonnyjiang/decentralized-task-scheduler
