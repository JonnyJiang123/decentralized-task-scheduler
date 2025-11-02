package raft

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"go.uber.org/zap"

)

// RaftNode implements the Raft consensus algorithm
type RaftNode struct {
	mu sync.RWMutex

	// Persistent state on all servers
	currentTerm int64
	votedFor    string
	log         []LogEntry

	// Volatile state on all servers
	commitIndex int64
	lastApplied int64

	// Volatile state on leaders
	nextIndex  map[string]int64
	matchIndex map[string]int64

	// Node information
	nodeID    string
	state     RaftState
	leaderID  string
	nodes     []NodeInfo
	nodeMap   map[string]NodeInfo

	// Timers
	electionTimer  *time.Timer
	heartbeatTimer *time.Ticker

	// Configuration
	config RaftConfig

	// Channels
	stopCh      chan struct{}
	applyCh     chan LogEntry
	voteCh      chan bool
	appendCh    chan bool

	// Logger
	logger *zap.Logger

	// RPC client for communication with other nodes
	rpcClient *RaftRPCClient
}

// NewRaftNode creates a new Raft node
func NewRaftNode(config RaftConfig, applyCh chan LogEntry) *RaftNode {
	nodeMap := make(map[string]NodeInfo)
	for _, node := range config.Nodes {
		nodeMap[node.ID] = node
	}

	rn := &RaftNode{
		currentTerm: 0,
		votedFor:    "",
		log:         make([]LogEntry, 0),
		commitIndex: 0,
		lastApplied: 0,
		nextIndex:   make(map[string]int64),
		matchIndex:  make(map[string]int64),
		nodeID:      config.NodeID,
		state:       StateFollower,
		leaderID:    "",
		nodes:       config.Nodes,
		nodeMap:     nodeMap,
		config:      config,
		stopCh:      make(chan struct{}),
		applyCh:     applyCh,
		voteCh:      make(chan bool, 10),
		appendCh:    make(chan bool, 10),
		logger:      zap.L().Named("raft").With(zap.String("nodeId", config.NodeID)),
	}

	rn.rpcClient = NewRaftRPCClient(rn.nodes, rn.nodeID)
	return rn
}

// Start starts the Raft node
func (rn *RaftNode) Start() error {
	rn.logger.Info("Starting Raft node", zap.String("nodeId", rn.nodeID))
	
	rn.becomeFollower(0)
	
	go rn.run()
	
	return nil
}

// Stop stops the Raft node
func (rn *RaftNode) Stop() error {
	rn.logger.Info("Stopping Raft node", zap.String("nodeId", rn.nodeID))
	
	close(rn.stopCh)
	
	if rn.electionTimer != nil {
		rn.electionTimer.Stop()
	}
	if rn.heartbeatTimer != nil {
		rn.heartbeatTimer.Stop()
	}
	
	return nil
}

// run is the main loop for the Raft node
func (rn *RaftNode) run() {
	for {
		select {
		case <-rn.stopCh:
			return
		default:
		}

		rn.mu.RLock()
		state := rn.state
		rn.mu.RUnlock()

		switch state {
		case StateFollower:
			rn.runFollower()
		case StateCandidate:
			rn.runCandidate()
		case StateLeader:
			rn.runLeader()
		}
	}
}

// runFollower runs the follower state
func (rn *RaftNode) runFollower() {
	// Don't log on every heartbeat - too noisy
	// Only log on state transitions
	
	rn.resetElectionTimer()
	
	select {
	case <-rn.electionTimer.C:
		// Election timeout, become candidate
		rn.logger.Info("Election timeout, becoming candidate", zap.String("nodeId", rn.nodeID))
		rn.becomeCandidate()
	case <-rn.appendCh:
		// Received AppendEntries, reset election timer
		rn.resetElectionTimer()
	case <-rn.stopCh:
		return
	}
}

// runCandidate runs the candidate state
func (rn *RaftNode) runCandidate() {
	rn.logger.Info("Running as candidate", zap.String("nodeId", rn.nodeID))
	
	// Start election
	rn.startElection()
	
	// Wait for election result
	votesGranted := 1 // Vote for self
	votesNeeded := (len(rn.nodes) / 2) + 1
	
	rn.resetElectionTimer()
	
	for votesGranted < votesNeeded {
		select {
		case vote := <-rn.voteCh:
			if vote {
				votesGranted++
			}
			if votesGranted >= votesNeeded {
				// Won election, become leader
				rn.logger.Info("Won election, becoming leader", zap.String("nodeId", rn.nodeID), zap.Int("votes", votesGranted))
				rn.becomeLeader()
				return
			}
		case <-rn.appendCh:
			// Received AppendEntries from new leader, become follower
			rn.logger.Info("Received AppendEntries, becoming follower", zap.String("nodeId", rn.nodeID))
			rn.becomeFollower(rn.currentTerm)
			return
		case <-rn.electionTimer.C:
			// Election timeout, restart election
			rn.logger.Info("Election timeout, restarting election", zap.String("nodeId", rn.nodeID))
			return
		case <-rn.stopCh:
			return
		}
	}
}

// runLeader runs the leader state
func (rn *RaftNode) runLeader() {
	rn.logger.Info("Running as leader", zap.String("nodeId", rn.nodeID))
	
	// Initialize nextIndex and matchIndex
	rn.mu.Lock()
	for _, node := range rn.nodes {
		if node.ID != rn.nodeID {
			rn.nextIndex[node.ID] = rn.getLastLogIndex() + 1
			rn.matchIndex[node.ID] = 0
		}
	}
	rn.mu.Unlock()
	
	// Start heartbeat timer
	rn.heartbeatTimer = time.NewTicker(rn.config.HeartbeatInterval)
	defer rn.heartbeatTimer.Stop()
	
	for {
		select {
		case <-rn.heartbeatTimer.C:
			// Send heartbeats
			rn.sendHeartbeats()
		case <-rn.stopCh:
			return
		default:
			// Check if still leader
			rn.mu.RLock()
			if rn.state != StateLeader {
				rn.mu.RUnlock()
				return
			}
			rn.mu.RUnlock()
			time.Sleep(10 * time.Millisecond)
		}
	}
}

// becomeFollower transitions the node to follower state
func (rn *RaftNode) becomeFollower(term int64) {
	rn.mu.Lock()
	defer rn.mu.Unlock()
	
	rn.state = StateFollower
	rn.currentTerm = term
	rn.votedFor = ""
	rn.leaderID = ""
	
	if rn.heartbeatTimer != nil {
		rn.heartbeatTimer.Stop()
		rn.heartbeatTimer = nil
	}
}

// becomeCandidate transitions the node to candidate state
func (rn *RaftNode) becomeCandidate() {
	rn.mu.Lock()
	defer rn.mu.Unlock()
	
	rn.state = StateCandidate
	rn.currentTerm++
	rn.votedFor = rn.nodeID
	rn.leaderID = ""
}

// becomeLeader transitions the node to leader state
func (rn *RaftNode) becomeLeader() {
	rn.mu.Lock()
	defer rn.mu.Unlock()
	
	rn.state = StateLeader
	rn.leaderID = rn.nodeID
}

// startElection starts a new election
func (rn *RaftNode) startElection() {
	rn.mu.RLock()
	args := RequestVoteArgs{
		Term:         rn.currentTerm,
		CandidateID:  rn.nodeID,
		LastLogIndex: rn.getLastLogIndex(),
		LastLogTerm:  rn.getLastLogTerm(),
	}
	rn.mu.RUnlock()
	
	// Request votes from all other nodes
	for _, node := range rn.nodes {
		if node.ID == rn.nodeID {
			continue
		}
		
		go func(nodeID string) {
			reply, err := rn.rpcClient.RequestVote(context.Background(), nodeID, args)
			if err != nil {
				rn.logger.Error("Failed to request vote", zap.Error(err), zap.String("nodeId", nodeID))
				rn.voteCh <- false
				return
			}
			
			// Check if received a higher term
			if reply.Term > args.Term {
				rn.mu.Lock()
				if reply.Term > rn.currentTerm {
					rn.currentTerm = reply.Term
					rn.becomeFollower(reply.Term)
				}
				rn.mu.Unlock()
				rn.voteCh <- false
				return
			}
			
			rn.voteCh <- reply.VoteGranted
		}(node.ID)
	}
}

// sendHeartbeats sends heartbeat AppendEntries to all followers
func (rn *RaftNode) sendHeartbeats() {
	rn.mu.RLock()
	args := AppendEntriesArgs{
		Term:         rn.currentTerm,
		LeaderID:     rn.nodeID,
		PrevLogIndex: rn.getLastLogIndex(),
		PrevLogTerm:  rn.getLastLogTerm(),
		Entries:      []LogEntry{}, // Empty for heartbeat
		LeaderCommit: rn.commitIndex,
	}
	rn.mu.RUnlock()
	
	for _, node := range rn.nodes {
		if node.ID == rn.nodeID {
			continue
		}
		
		go func(nodeID string) {
			_, err := rn.rpcClient.AppendEntries(context.Background(), nodeID, args)
			if err != nil {
				rn.logger.Error("Failed to send heartbeat", zap.Error(err), zap.String("nodeId", nodeID))
			}
		}(node.ID)
	}
}

// resetElectionTimer resets the election timer with a random timeout
func (rn *RaftNode) resetElectionTimer() {
	if rn.electionTimer != nil {
		rn.electionTimer.Stop()
	}
	
	timeout := rn.randomElectionTimeout()
	rn.electionTimer = time.NewTimer(timeout)
}

// randomElectionTimeout returns a random election timeout
func (rn *RaftNode) randomElectionTimeout() time.Duration {
	min := rn.config.ElectionTimeoutMin.Milliseconds()
	max := rn.config.ElectionTimeoutMax.Milliseconds()
	timeout := min + rand.Int63n(max-min)
	return time.Duration(timeout) * time.Millisecond
}

// getLastLogIndex returns the index of the last log entry
func (rn *RaftNode) getLastLogIndex() int64 {
	if len(rn.log) == 0 {
		return 0
	}
	return rn.log[len(rn.log)-1].Index
}

// getLastLogTerm returns the term of the last log entry
func (rn *RaftNode) getLastLogTerm() int64 {
	if len(rn.log) == 0 {
		return 0
	}
	return rn.log[len(rn.log)-1].Term
}

// GetStatus returns the current status of the Raft node
func (rn *RaftNode) GetStatus() RaftStatus {
	rn.mu.RLock()
	defer rn.mu.RUnlock()
	
	return RaftStatus{
		NodeID:      rn.nodeID,
		State:       rn.state,
		Term:        rn.currentTerm,
		LeaderID:    rn.leaderID,
		LogLength:   int64(len(rn.log)),
		CommitIndex: rn.commitIndex,
	}
}

// IsLeader returns true if the node is the leader
func (rn *RaftNode) IsLeader() bool {
	rn.mu.RLock()
	defer rn.mu.RUnlock()
	return rn.state == StateLeader
}

// GetLeaderID returns the ID of the current leader
func (rn *RaftNode) GetLeaderID() string {
	rn.mu.RLock()
	defer rn.mu.RUnlock()
	return rn.leaderID
}

// AppendLog appends a new command to the log (only for leader)
func (rn *RaftNode) AppendLog(command interface{}) error {
	rn.mu.Lock()
	defer rn.mu.Unlock()
	
	if rn.state != StateLeader {
		return ErrNotLeader
	}
	
	entry := LogEntry{
		Term:    rn.currentTerm,
		Index:   rn.getLastLogIndex() + 1,
		Command: command,
	}
	
	rn.log = append(rn.log, entry)
	rn.logger.Info("Appended log entry", zap.Int64("index", entry.Index), zap.Int64("term", entry.Term))
	
	return nil
}

// Errors
var (
	ErrNotLeader = fmt.Errorf("not the leader")
)

// HandleRequestVote handles incoming RequestVote RPC
func (rn *RaftNode) HandleRequestVote(args *RequestVoteArgs) *RequestVoteReply {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	reply := &RequestVoteReply{
		Term:        rn.currentTerm,
		VoteGranted: false,
	}

	// Reply false if term < currentTerm
	if args.Term < rn.currentTerm {
		return reply
	}

	// If RPC request or response contains term T > currentTerm:
	// set currentTerm = T, convert to follower
	if args.Term > rn.currentTerm {
		rn.currentTerm = args.Term
		rn.votedFor = ""
		rn.state = StateFollower
	}

	// Grant vote if:
	// 1. Haven't voted for anyone else in this term
	// 2. Candidate's log is at least as up-to-date as receiver's log
	if (rn.votedFor == "" || rn.votedFor == args.CandidateID) &&
		isLogUpToDate(args.LastLogTerm, args.LastLogIndex, rn.getLastLogTerm(), rn.getLastLogIndex()) {
		reply.VoteGranted = true
		rn.votedFor = args.CandidateID
		rn.resetElectionTimer()
	}

	return reply
}

// HandleAppendEntries handles incoming AppendEntries RPC
func (rn *RaftNode) HandleAppendEntries(args *AppendEntriesArgs) *AppendEntriesReply {
	rn.mu.Lock()
	defer rn.mu.Unlock()

	reply := &AppendEntriesReply{
		Term:    rn.currentTerm,
		Success: false,
	}

	// Reply false if term < currentTerm
	if args.Term < rn.currentTerm {
		return reply
	}

	// If RPC request contains term T >= currentTerm:
	// set currentTerm = T, convert to follower
	if args.Term >= rn.currentTerm {
		rn.currentTerm = args.Term
		rn.leaderID = args.LeaderID
		if rn.state != StateFollower {
			rn.state = StateFollower
		}
		rn.resetElectionTimer()
	}

	// Signal that we received an AppendEntries (heartbeat or log replication)
	select {
	case rn.appendCh <- true:
	default:
	}

	// Reply false if log doesn't contain an entry at prevLogIndex
	// whose term matches prevLogTerm
	if args.PrevLogIndex > 0 {
		if args.PrevLogIndex > rn.getLastLogIndex() {
			return reply
		}

		// Find the log entry at PrevLogIndex
		var prevEntry *LogEntry
		for i := len(rn.log) - 1; i >= 0; i-- {
			if rn.log[i].Index == args.PrevLogIndex {
				prevEntry = &rn.log[i]
				break
			}
		}

		if prevEntry == nil || prevEntry.Term != args.PrevLogTerm {
			return reply
		}
	}

	// If an existing entry conflicts with a new one (same index
	// but different terms), delete the existing entry and all that follow it
	if len(args.Entries) > 0 {
		for _, entry := range args.Entries {
			// Find if we have this entry
			found := false
			for i, existing := range rn.log {
				if existing.Index == entry.Index {
					if existing.Term != entry.Term {
						// Conflict: delete this entry and all following
						rn.log = rn.log[:i]
					} else {
						// Entry matches, skip it
						found = true
					}
					break
				}
			}

			// Append new entry if not found
			if !found && entry.Index > rn.getLastLogIndex() {
				rn.log = append(rn.log, entry)
			}
		}
	}

	// Update commit index
	if args.LeaderCommit > rn.commitIndex {
		rn.commitIndex = min(args.LeaderCommit, rn.getLastLogIndex())
		// TODO: Apply committed entries to state machine
	}

	reply.Success = true
	return reply
}

// isLogUpToDate compares two logs to determine if the first is at least as up-to-date as the second
func isLogUpToDate(term1, index1, term2, index2 int64) bool {
	if term1 != term2 {
		return term1 > term2
	}
	return index1 >= index2
}

// min returns the minimum of two int64 values
func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

