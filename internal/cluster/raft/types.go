package raft

import "time"

// RaftState represents the state of a Raft node
type RaftState string

const (
	StateFollower  RaftState = "follower"
	StateCandidate RaftState = "candidate"
	StateLeader    RaftState = "leader"
)

// NodeInfo represents information about a Raft node
type NodeInfo struct {
	ID       string `json:"id"`
	Address  string `json:"address"` // HTTP address (e.g., http://localhost:8081)
	Host     string `json:"host"`
	Port     int    `json:"port"`
	RaftPort int    `json:"raftPort"`
}

// LogEntry represents a single entry in the Raft log
type LogEntry struct {
	Term    int64       `json:"term"`
	Index   int64       `json:"index"`
	Command interface{} `json:"command"`
}

// RequestVoteArgs represents the arguments for RequestVote RPC
type RequestVoteArgs struct {
	Term         int64  `json:"term"`
	CandidateID  string `json:"candidateId"`
	LastLogIndex int64  `json:"lastLogIndex"`
	LastLogTerm  int64  `json:"lastLogTerm"`
}

// RequestVoteReply represents the reply for RequestVote RPC
type RequestVoteReply struct {
	Term        int64 `json:"term"`
	VoteGranted bool  `json:"voteGranted"`
}

// AppendEntriesArgs represents the arguments for AppendEntries RPC
type AppendEntriesArgs struct {
	Term         int64      `json:"term"`
	LeaderID     string     `json:"leaderId"`
	PrevLogIndex int64      `json:"prevLogIndex"`
	PrevLogTerm  int64      `json:"prevLogTerm"`
	Entries      []LogEntry `json:"entries"`
	LeaderCommit int64      `json:"leaderCommit"`
}

// AppendEntriesReply represents the reply for AppendEntries RPC
type AppendEntriesReply struct {
	Term    int64 `json:"term"`
	Success bool  `json:"success"`
}

// RaftConfig represents the configuration for a Raft node
type RaftConfig struct {
	NodeID              string
	ElectionTimeoutMin  time.Duration // Minimum election timeout (e.g., 150ms)
	ElectionTimeoutMax  time.Duration // Maximum election timeout (e.g., 300ms)
	HeartbeatInterval   time.Duration // Heartbeat interval (e.g., 50ms)
	Nodes               []NodeInfo    // All nodes in the cluster
}

// RaftStatus represents the current status of a Raft node
type RaftStatus struct {
	NodeID      string    `json:"nodeId"`
	State       RaftState `json:"state"`
	Term        int64     `json:"term"`
	LeaderID    string    `json:"leaderId"`
	LogLength   int64     `json:"logLength"`
	CommitIndex int64     `json:"commitIndex"`
}

// TaskCommand represents a task operation command in the Raft log
type TaskCommand struct {
	Type   string      `json:"type"` // CREATE, UPDATE, DELETE, PAUSE, RESUME
	TaskID string      `json:"taskId"`
	Data   interface{} `json:"data"`
}
