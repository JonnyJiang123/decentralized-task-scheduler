/**
 * 集群节点通信和发现模块
 * 基于 HTTP 实现节点间的 RPC 通信
 */

import type { Logger } from '../core/interfaces';
import type { VoteRequest, VoteResponse, AppendEntriesRequest, AppendEntriesResponse } from '../core/raft_node';

/**
 * 集群节点信息
 */
export interface ClusterNodeInfo {
  id: string;
  host: string;
  port: number;
  raftPort: number;  // Raft RPC通信端口
}

/**
 * 集群配置
 */
export interface ClusterConfig {
  nodes: ClusterNodeInfo[];
}

/**
 * 节点通信管理器
 */
export class NodeCommunicator {
  private logger: Logger;
  private localNodeId: string;
  private peers: Map<string, ClusterNodeInfo>;
  private httpTimeout: number = 5000; // HTTP请求超时时间

  constructor(localNodeId: string, logger: Logger) {
    this.localNodeId = localNodeId;
    this.logger = logger;
    this.peers = new Map();
  }

  /**
   * 加载集群配置
   */
  loadClusterConfig(config: ClusterConfig): void {
    for (const node of config.nodes) {
      if (node.id !== this.localNodeId) {
        this.peers.set(node.id, node);
      }
    }

    this.logger.log('info', 'Cluster config loaded', {
      localNode: this.localNodeId,
      peerCount: this.peers.size,
      peers: Array.from(this.peers.keys())
    });
  }

  /**
   * 添加节点
   */
  addPeer(node: ClusterNodeInfo): void {
    if (node.id !== this.localNodeId) {
      this.peers.set(node.id, node);
      this.logger.log('info', 'Peer added', { nodeId: node.id });
    }
  }

  /**
   * 移除节点
   */
  removePeer(nodeId: string): void {
    this.peers.delete(nodeId);
    this.logger.log('info', 'Peer removed', { nodeId });
  }

  /**
   * 获取所有节点ID
   */
  getPeerIds(): string[] {
    return Array.from(this.peers.keys());
  }

  /**
   * 获取节点信息
   */
  getPeerInfo(nodeId: string): ClusterNodeInfo | undefined {
    return this.peers.get(nodeId);
  }

  /**
   * 发送投票请求
   */
  async sendVoteRequest(peerId: string, request: VoteRequest): Promise<VoteResponse> {
    const peer = this.peers.get(peerId);
    if (!peer) {
      throw new Error(`Unknown peer: ${peerId}`);
    }

    const url = `http://${peer.host}:${peer.raftPort}/raft/vote`;
    
    try {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(request),
        signal: AbortSignal.timeout(this.httpTimeout)
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      return await response.json() as VoteResponse;
    } catch (error) {
      this.logger.log('warn', 'Failed to send vote request', {
        peerId,
        error: error instanceof Error ? error.message : String(error)
      });
      throw error;
    }
  }

  /**
   * 发送日志追加请求
   */
  async sendAppendEntries(peerId: string, request: AppendEntriesRequest): Promise<AppendEntriesResponse> {
    const peer = this.peers.get(peerId);
    if (!peer) {
      throw new Error(`Unknown peer: ${peerId}`);
    }

    const url = `http://${peer.host}:${peer.raftPort}/raft/append`;
    
    try {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(request),
        signal: AbortSignal.timeout(this.httpTimeout)
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      return await response.json() as AppendEntriesResponse;
    } catch (error) {
      this.logger.log('warn', 'Failed to send append entries', {
        peerId,
        error: error instanceof Error ? error.message : String(error)
      });
      throw error;
    }
  }

  /**
   * 同步槽位信息
   */
  async syncSlotMap(peerId: string, slotMap: Record<string, number[]>): Promise<boolean> {
    const peer = this.peers.get(peerId);
    if (!peer) {
      throw new Error(`Unknown peer: ${peerId}`);
    }

    const url = `http://${peer.host}:${peer.raftPort}/raft/sync-slots`;
    
    try {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ slotMap }),
        signal: AbortSignal.timeout(this.httpTimeout)
      });

      return response.ok;
    } catch (error) {
      this.logger.log('warn', 'Failed to sync slot map', {
        peerId,
        error: error instanceof Error ? error.message : String(error)
      });
      return false;
    }
  }

  /**
   * 从节点获取任务列表
   */
  async fetchTasksFromPeer(peerId: string): Promise<any[]> {
    const peer = this.peers.get(peerId);
    if (!peer) {
      throw new Error(`Unknown peer: ${peerId}`);
    }

    const url = `http://${peer.host}:${peer.port}/api/tasks`;
    
    try {
      const response = await fetch(url, {
        method: 'GET',
        headers: { 'Accept': 'application/json' },
        signal: AbortSignal.timeout(this.httpTimeout)
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      const data = await response.json() as { tasks: any[] };
      return data.tasks || [];
    } catch (error) {
      this.logger.log('warn', 'Failed to fetch tasks from peer', {
        peerId,
        error: error instanceof Error ? error.message : String(error)
      });
      throw error;
    }
  }

  /**
   * 健康检查
   */
  async checkPeerHealth(peerId: string): Promise<boolean> {
    const peer = this.peers.get(peerId);
    if (!peer) {
      return false;
    }

    const url = `http://${peer.host}:${peer.raftPort}/raft/health`;
    
    try {
      const response = await fetch(url, {
        method: 'GET',
        signal: AbortSignal.timeout(this.httpTimeout)
      });

      return response.ok;
    } catch (error) {
      return false;
    }
  }

  /**
   * 批量健康检查
   */
  async checkAllPeersHealth(): Promise<Map<string, boolean>> {
    const healthMap = new Map<string, boolean>();
    
    const promises = Array.from(this.peers.keys()).map(async (peerId) => {
      const isHealthy = await this.checkPeerHealth(peerId);
      healthMap.set(peerId, isHealthy);
    });

    await Promise.all(promises);
    return healthMap;
  }
}

/**
 * 从文件加载集群配置
 */
export async function loadClusterConfigFromFile(configPath: string): Promise<ClusterConfig> {
  try {
    const file = Bun.file(configPath);
    const content = await file.text();
    const config = JSON.parse(content) as ClusterConfig;
    
    // 验证配置格式
    if (!config.nodes || !Array.isArray(config.nodes)) {
      throw new Error('Invalid cluster config: missing nodes array');
    }

    for (const node of config.nodes) {
      if (!node.id || !node.host || !node.port || !node.raftPort) {
        throw new Error(`Invalid node config: ${JSON.stringify(node)}`);
      }
    }

    return config;
  } catch (error) {
    throw new Error(`Failed to load cluster config from ${configPath}: ${error instanceof Error ? error.message : String(error)}`);
  }
}

/**
 * 从环境变量加载集群配置
 */
export function loadClusterConfigFromEnv(): ClusterConfig | null {
  const clusterNodesEnv = process.env.CLUSTER_NODES;
  if (!clusterNodesEnv) {
    return null;
  }

  try {
    // 格式: node1:host1:port1:raftPort1,node2:host2:port2:raftPort2
    const nodeStrings = clusterNodesEnv.split(',');
    const nodes: ClusterNodeInfo[] = [];

    for (const nodeStr of nodeStrings) {
      const [id, host, portStr, raftPortStr] = nodeStr.trim().split(':');
      if (!id || !host || !portStr || !raftPortStr) {
        throw new Error(`Invalid node format: ${nodeStr}`);
      }

      nodes.push({
        id,
        host,
        port: parseInt(portStr, 10),
        raftPort: parseInt(raftPortStr, 10)
      });
    }

    return { nodes };
  } catch (error) {
    console.error('Failed to parse CLUSTER_NODES env var:', error);
    return null;
  }
}
