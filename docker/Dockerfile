# 使用官方Bun镜像作为基础镜像
FROM oven/bun:1 as base
WORKDIR /app

# 安装依赖
FROM base as deps
COPY package.json bun.lockb ./
RUN bun install --frozen-lockfile

# 构建应用
FROM base as builder
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN bun run build 2> /dev/null || echo "Build script not found, skipping build"

# 生产环境镜像
FROM base as production
ENV NODE_ENV=production
WORKDIR /app

# 从构建阶段复制必要的文件
COPY --from=deps /app/node_modules ./node_modules
COPY --from=builder /app/src ./src
COPY --from=builder /app/package.json ./
COPY --from=builder /app/bun.lockb ./

# 复制UI文件
COPY ./src/ui ./public/ui

# 暴露应用端口
EXPOSE 3000

# 设置启动命令
CMD ["bun", "run", "start"]