/**
 * Raft 协议实现
 * 用于集群节点间的一致性协调和Leader选举
 */

import type { Logger } from './interfaces';

/**
 * Raft 节点状态
 */
export type RaftState = 'follower' | 'candidate' | 'leader';

/**
 * Raft 日志条目
 */
export interface LogEntry {
  term: number;           // 任期号
  index: number;          // 日志索引
  command: any;           // 命令内容（任务操作）
  timestamp: number;      // 时间戳
}

/**
 * 投票请求 (RequestVote RPC)
 */
export interface VoteRequest {
  term: number;           // 候选人的任期号
  candidateId: string;    // 候选人ID
  lastLogIndex: number;   // 候选人最后日志条目的索引
  lastLogTerm: number;    // 候选人最后日志条目的任期号
}

/**
 * 投票响应
 */
export interface VoteResponse {
  term: number;           // 当前任期号
  voteGranted: boolean;   // 是否投票给候选人
}

/**
 * 日志追加请求 (AppendEntries RPC)
 */
export interface AppendEntriesRequest {
  term: number;              // Leader的任期号
  leaderId: string;          // Leader的ID
  prevLogIndex: number;      // 前一个日志条目的索引
  prevLogTerm: number;       // 前一个日志条目的任期号
  entries: LogEntry[];       // 要追加的日志条目（心跳时为空）
  leaderCommit: number;      // Leader已提交的日志索引
}

/**
 * 日志追加响应
 */
export interface AppendEntriesResponse {
  term: number;              // 当前任期号
  success: boolean;          // 如果跟随者包含prevLogIndex和prevLogTerm匹配的日志则返回true
  matchIndex?: number;       // 跟随者已匹配的最高日志索引
}

/**
 * Raft 节点配置
 */
export interface RaftConfig {
  nodeId: string;
  electionTimeoutMin: number;  // 选举超时最小值（毫秒）
  electionTimeoutMax: number;  // 选举超时最大值（毫秒）
  heartbeatInterval: number;   // 心跳间隔（毫秒）
  peers: string[];             // 集群中其他节点的ID列表
}

/**
 * Raft 节点
 */
export class RaftNode {
  private config: RaftConfig;
  private logger: Logger;
  
  // 持久化状态（所有服务器都需要持久化）
  private currentTerm: number = 0;          // 当前任期号
  private votedFor: string | null = null;   // 当前任期投票给了谁
  private log: LogEntry[] = [];             // 日志条目
  
  // 易失状态（所有服务器都有）
  private commitIndex: number = 0;          // 已提交的最高日志索引
  private lastApplied: number = 0;          // 已应用到状态机的最高日志索引
  
  // Leader易失状态（选举后重新初始化）
  private nextIndex: Map<string, number>;   // 每个服务器下一个要发送的日志索引
  private matchIndex: Map<string, number>;  // 每个服务器已复制的最高日志索引
  
  // 当前状态
  private state: RaftState = 'follower';
  private leaderId: string | null = null;
  
  // 定时器
  private electionTimer: NodeJS.Timeout | null = null;
  private heartbeatTimer: NodeJS.Timeout | null = null;
  
  // 回调函数
  private onStateChange?: (state: RaftState) => void;
  private onLogCommit?: (entry: LogEntry) => void;
  private sendVoteRequest?: (peerId: string, request: VoteRequest) => Promise<VoteResponse>;
  private sendAppendEntries?: (peerId: string, request: AppendEntriesRequest) => Promise<AppendEntriesResponse>;

  constructor(config: RaftConfig, logger: Logger) {
    this.config = config;
    this.logger = logger;
    this.nextIndex = new Map();
    this.matchIndex = new Map();
  }

  /**
   * 启动 Raft 节点
   */
  start(): void {
    this.logger.log('info', 'Raft node starting', { 
      nodeId: this.config.nodeId,
      peers: this.config.peers 
    });
    
    this.becomeFollower(0);
    this.resetElectionTimer();
  }

  /**
   * 停止 Raft 节点
   */
  stop(): void {
    this.stopElectionTimer();
    this.stopHeartbeatTimer();
    this.logger.log('info', 'Raft node stopped', { nodeId: this.config.nodeId });
  }

  /**
   * 设置状态变更回调
   */
  setOnStateChange(callback: (state: RaftState) => void): void {
    this.onStateChange = callback;
  }

  /**
   * 设置日志提交回调
   */
  setOnLogCommit(callback: (entry: LogEntry) => void): void {
    this.onLogCommit = callback;
  }

  /**
   * 设置RPC发送函数
   */
  setRPCHandlers(
    sendVoteRequest: (peerId: string, request: VoteRequest) => Promise<VoteResponse>,
    sendAppendEntries: (peerId: string, request: AppendEntriesRequest) => Promise<AppendEntriesResponse>
  ): void {
    this.sendVoteRequest = sendVoteRequest;
    this.sendAppendEntries = sendAppendEntries;
  }

  /**
   * 处理投票请求
   */
  handleVoteRequest(request: VoteRequest): VoteResponse {
    this.logger.log('debug', 'Received vote request', { 
      from: request.candidateId,
      term: request.term 
    });

    // 如果请求的任期小于当前任期，拒绝投票
    if (request.term < this.currentTerm) {
      return { term: this.currentTerm, voteGranted: false };
    }

    // 如果请求的任期大于当前任期，更新状态
    if (request.term > this.currentTerm) {
      this.becomeFollower(request.term);
    }

    // 检查是否已经投过票
    const alreadyVoted = this.votedFor !== null && this.votedFor !== request.candidateId;
    
    // 检查候选人的日志是否至少和自己一样新
    const lastLogIndex = this.log.length - 1;
    const lastLogTerm = lastLogIndex >= 0 ? (this.log[lastLogIndex]?.term ?? 0) : 0;
    
    const logIsUpToDate = 
      request.lastLogTerm > lastLogTerm ||
      (request.lastLogTerm === lastLogTerm && request.lastLogIndex >= lastLogIndex);

    // 如果还没投票且候选人日志足够新，则投票
    if (!alreadyVoted && logIsUpToDate) {
      this.votedFor = request.candidateId;
      this.resetElectionTimer();
      
      this.logger.log('info', 'Voted for candidate', { 
        candidateId: request.candidateId,
        term: request.term 
      });
      
      return { term: this.currentTerm, voteGranted: true };
    }

    return { term: this.currentTerm, voteGranted: false };
  }

  /**
   * 处理日志追加请求（包括心跳）
   */
  handleAppendEntries(request: AppendEntriesRequest): AppendEntriesResponse {
    // 如果请求的任期小于当前任期，拒绝
    if (request.term < this.currentTerm) {
      return { term: this.currentTerm, success: false };
    }

    // 如果请求的任期大于当前任期，更新状态
    if (request.term > this.currentTerm) {
      this.becomeFollower(request.term);
    }

    // 重置选举定时器（收到Leader的消息）
    this.resetElectionTimer();
    this.leaderId = request.leaderId;

    // 如果是candidate，收到Leader消息后变为follower
    if (this.state === 'candidate') {
      this.becomeFollower(request.term);
    }

    // 检查日志一致性
    if (request.prevLogIndex >= 0) {
      const prevLog = this.log[request.prevLogIndex];
      if (!prevLog || prevLog.term !== request.prevLogTerm) {
        return { term: this.currentTerm, success: false };
      }
    }

    // 追加新日志条目
    if (request.entries.length > 0) {
      const insertIndex = request.prevLogIndex + 1;
      
      // 删除冲突的日志
      this.log.splice(insertIndex);
      
      // 追加新日志
      this.log.push(...request.entries);
      
      this.logger.log('debug', 'Appended log entries', {
        count: request.entries.length,
        newLogLength: this.log.length
      });
    }

    // 更新提交索引
    if (request.leaderCommit > this.commitIndex) {
      this.commitIndex = Math.min(request.leaderCommit, this.log.length - 1);
      this.applyCommittedEntries();
    }

    return { 
      term: this.currentTerm, 
      success: true,
      matchIndex: this.log.length - 1
    };
  }

  /**
   * 追加新命令（仅Leader）
   */
  async appendCommand(command: any): Promise<boolean> {
    if (this.state !== 'leader') {
      this.logger.log('warn', 'Attempted to append command on non-leader', {
        state: this.state
      });
      return false;
    }

    const entry: LogEntry = {
      term: this.currentTerm,
      index: this.log.length,
      command,
      timestamp: Date.now()
    };

    this.log.push(entry);
    
    this.logger.log('debug', 'Command appended to log', {
      index: entry.index,
      term: entry.term
    });

    // 立即向所有节点发送日志
    await this.replicateLog();

    return true;
  }

  /**
   * 转变为 Follower
   */
  private becomeFollower(term: number): void {
    this.currentTerm = term;
    this.state = 'follower';
    this.votedFor = null;
    this.leaderId = null;
    this.stopHeartbeatTimer();
    
    this.logger.log('info', 'Became follower', { term });
    this.onStateChange?.('follower');
  }

  /**
   * 转变为 Candidate 并开始选举
   */
  private async becomeCandidate(): Promise<void> {
    this.currentTerm++;
    this.state = 'candidate';
    this.votedFor = this.config.nodeId;
    this.leaderId = null;
    
    this.logger.log('info', 'Became candidate, starting election', { 
      term: this.currentTerm 
    });
    this.onStateChange?.('candidate');
    
    await this.startElection();
  }

  /**
   * 转变为 Leader
   */
  private becomeLeader(): void {
    this.state = 'leader';
    this.leaderId = this.config.nodeId;
    
    // 初始化 nextIndex 和 matchIndex
    this.nextIndex.clear();
    this.matchIndex.clear();
    
    for (const peer of this.config.peers) {
      this.nextIndex.set(peer, this.log.length);
      this.matchIndex.set(peer, -1);
    }
    
    this.stopElectionTimer();
    this.startHeartbeat();
    
    this.logger.log('info', 'Became leader', { term: this.currentTerm });
    this.onStateChange?.('leader');
  }

  /**
   * 开始选举
   */
  private async startElection(): Promise<void> {
    const lastLogIndex = this.log.length - 1;
    const lastLogTerm = lastLogIndex >= 0 ? (this.log[lastLogIndex]?.term ?? 0) : 0;

    const voteRequest: VoteRequest = {
      term: this.currentTerm,
      candidateId: this.config.nodeId,
      lastLogIndex,
      lastLogTerm
    };

    let votesReceived = 1; // 投票给自己
    const majority = Math.floor((this.config.peers.length + 1) / 2) + 1;

    // 向所有节点请求投票
    const votePromises = this.config.peers.map(async (peerId) => {
      if (!this.sendVoteRequest) return;
      
      try {
        const response = await this.sendVoteRequest(peerId, voteRequest);
        
        // 如果收到更高的任期，变为follower
        if (response.term > this.currentTerm) {
          this.becomeFollower(response.term);
          return;
        }
        
        if (response.voteGranted && this.state === 'candidate') {
          votesReceived++;
          
          this.logger.log('debug', 'Received vote', { 
            from: peerId,
            totalVotes: votesReceived,
            majority 
          });
          
          // 如果获得多数票，成为Leader
          if (votesReceived >= majority) {
            this.becomeLeader();
          }
        }
      } catch (error) {
        this.logger.log('warn', 'Failed to request vote', { 
          peerId,
          error: error instanceof Error ? error.message : String(error)
        });
      }
    });

    await Promise.all(votePromises);
    
    // 如果选举超时后仍是candidate，重新开始选举
    if (this.state === 'candidate') {
      this.resetElectionTimer();
    }
  }

  /**
   * 开始心跳
   */
  private startHeartbeat(): void {
    this.stopHeartbeatTimer();
    
    const sendHeartbeat = async () => {
      if (this.state !== 'leader') return;
      
      await this.replicateLog();
    };
    
    // 立即发送一次心跳
    sendHeartbeat();
    
    // 定期发送心跳
    this.heartbeatTimer = setInterval(sendHeartbeat, this.config.heartbeatInterval);
  }

  /**
   * 复制日志到所有节点
   */
  private async replicateLog(): Promise<void> {
    if (!this.sendAppendEntries) return;
    
    const promises = this.config.peers.map(async (peerId) => {
      const nextIdx = this.nextIndex.get(peerId) ?? this.log.length;
      const prevLogIndex = nextIdx - 1;
      const prevLogTerm = prevLogIndex >= 0 ? (this.log[prevLogIndex]?.term ?? 0) : 0;
      const entries = this.log.slice(nextIdx);
      
      const request: AppendEntriesRequest = {
        term: this.currentTerm,
        leaderId: this.config.nodeId,
        prevLogIndex,
        prevLogTerm,
        entries,
        leaderCommit: this.commitIndex
      };
      
      try {
        if (!this.sendAppendEntries) return;
        const response = await this.sendAppendEntries(peerId, request);
        
        // 如果收到更高的任期，变为follower
        if (response.term > this.currentTerm) {
          this.becomeFollower(response.term);
          return;
        }
        
        if (this.state !== 'leader') return;
        
        if (response.success) {
          // 更新 nextIndex 和 matchIndex
          if (response.matchIndex !== undefined) {
            this.matchIndex.set(peerId, response.matchIndex);
            this.nextIndex.set(peerId, response.matchIndex + 1);
          }
          
          // 检查是否可以提交新的日志
          this.updateCommitIndex();
        } else {
          // 日志不一致，回退 nextIndex
          const currentNext = this.nextIndex.get(peerId) ?? 0;
          this.nextIndex.set(peerId, Math.max(0, currentNext - 1));
        }
      } catch (error) {
        this.logger.log('warn', 'Failed to append entries', {
          peerId,
          error: error instanceof Error ? error.message : String(error)
        });
      }
    });
    
    await Promise.all(promises);
  }

  /**
   * 更新提交索引
   */
  private updateCommitIndex(): void {
    // 找到多数节点已复制的最高索引
    const matchIndexes = Array.from(this.matchIndex.values()).sort((a, b) => b - a);
    const majority = Math.floor((this.config.peers.length + 1) / 2);
    
    if (matchIndexes.length >= majority) {
      const newCommitIndex = matchIndexes[majority - 1];
      
      if (newCommitIndex !== undefined && newCommitIndex > this.commitIndex) {
        const logEntry = this.log[newCommitIndex];
        if (logEntry && logEntry.term === this.currentTerm) {
          this.commitIndex = newCommitIndex;
          this.applyCommittedEntries();
          
          this.logger.log('debug', 'Commit index updated', { 
            commitIndex: this.commitIndex 
          });
        }
      }
    }
  }

  /**
   * 应用已提交的日志
   */
  private applyCommittedEntries(): void {
    while (this.lastApplied < this.commitIndex) {
      this.lastApplied++;
      const entry = this.log[this.lastApplied];
      
      if (entry) {
        this.logger.log('debug', 'Applying log entry', { 
          index: this.lastApplied,
          term: entry.term 
        });
        
        this.onLogCommit?.(entry);
      }
    }
  }

  /**
   * 重置选举定时器
   */
  private resetElectionTimer(): void {
    this.stopElectionTimer();
    
    const timeout = this.randomElectionTimeout();
    this.electionTimer = setTimeout(() => {
      if (this.state !== 'leader') {
        this.becomeCandidate();
      }
    }, timeout);
  }

  /**
   * 停止选举定时器
   */
  private stopElectionTimer(): void {
    if (this.electionTimer) {
      clearTimeout(this.electionTimer);
      this.electionTimer = null;
    }
  }

  /**
   * 停止心跳定时器
   */
  private stopHeartbeatTimer(): void {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  /**
   * 生成随机选举超时时间
   */
  private randomElectionTimeout(): number {
    const min = this.config.electionTimeoutMin;
    const max = this.config.electionTimeoutMax;
    return Math.floor(Math.random() * (max - min + 1)) + min;
  }

  /**
   * 获取当前状态
   */
  getState(): RaftState {
    return this.state;
  }

  /**
   * 获取当前任期
   */
  getTerm(): number {
    return this.currentTerm;
  }

  /**
   * 获取当前Leader ID
   */
  getLeaderId(): string | null {
    return this.leaderId;
  }

  /**
   * 是否是Leader
   */
  isLeader(): boolean {
    return this.state === 'leader';
  }

  /**
   * 获取日志
   */
  getLog(): LogEntry[] {
    return [...this.log];
  }

  /**
   * 获取统计信息
   */
  getStats() {
    return {
      nodeId: this.config.nodeId,
      state: this.state,
      term: this.currentTerm,
      leaderId: this.leaderId,
      logLength: this.log.length,
      commitIndex: this.commitIndex,
      lastApplied: this.lastApplied
    };
  }
}
