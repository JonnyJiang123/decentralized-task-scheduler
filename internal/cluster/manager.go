package cluster

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster/hashslot"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster/raft"
	"go.uber.org/zap"
)

// ClusterConfig represents the cluster configuration
type ClusterConfig struct {
	Nodes []raft.NodeInfo `json:"nodes"`
}

// Manager manages the cluster state
type Manager struct {
	mu sync.RWMutex

	nodeID    string
	nodes     []raft.NodeInfo
	raftNode  *raft.RaftNode
	hashSlot  *hashslot.HashSlotManager
	applyCh   chan raft.LogEntry
	stopCh    chan struct{}
	logger    *zap.Logger

	// Configuration
	config ClusterConfig
}

// ManagerConfig represents the configuration for the cluster manager
type ManagerConfig struct {
	NodeID              string
	ConfigPath          string
	RaftPort            int
	ElectionTimeoutMin  time.Duration
	ElectionTimeoutMax  time.Duration
	HeartbeatInterval   time.Duration
}

// NewManager creates a new cluster manager
func NewManager(config ManagerConfig) (*Manager, error) {
	// Load cluster configuration from file
	clusterConfig, err := LoadClusterConfig(config.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load cluster config: %w", err)
	}

	// Find current node info
	var currentNode *raft.NodeInfo
	for i, node := range clusterConfig.Nodes {
		if node.ID == config.NodeID {
			currentNode = &clusterConfig.Nodes[i]
			break
		}
	}

	if currentNode == nil {
		return nil, fmt.Errorf("node %s not found in cluster config", config.NodeID)
	}

	// Create apply channel for Raft log entries
	applyCh := make(chan raft.LogEntry, 100)

	// Create Raft configuration
	raftConfig := raft.RaftConfig{
		NodeID:              config.NodeID,
		ElectionTimeoutMin:  config.ElectionTimeoutMin,
		ElectionTimeoutMax:  config.ElectionTimeoutMax,
		HeartbeatInterval:   config.HeartbeatInterval,
		Nodes:               clusterConfig.Nodes,
	}

	// Create Raft node
	raftNode := raft.NewRaftNode(raftConfig, applyCh)

	// Create hash slot manager
	hashSlotMgr := hashslot.NewHashSlotManager()

	// Initialize slot assignments
	nodeIDs := make([]string, len(clusterConfig.Nodes))
	for i, node := range clusterConfig.Nodes {
		nodeIDs[i] = node.ID
	}
	if err := hashSlotMgr.Rebalance(nodeIDs); err != nil {
		return nil, fmt.Errorf("failed to initialize hash slots: %w", err)
	}

	m := &Manager{
		nodeID:   config.NodeID,
		nodes:    clusterConfig.Nodes,
		raftNode: raftNode,
		hashSlot: hashSlotMgr,
		applyCh:  applyCh,
		stopCh:   make(chan struct{}),
		logger:   zap.NewExample(),
		config:   *clusterConfig,
	}

	return m, nil
}

// Start starts the cluster manager
func (m *Manager) Start() error {
	m.logger.Info("Starting cluster manager", zap.String("nodeId", m.nodeID))

	// Start Raft node
	if err := m.raftNode.Start(); err != nil {
		return fmt.Errorf("failed to start Raft node: %w", err)
	}

	// Start log applier
	go m.applyLogs()

	return nil
}

// Stop stops the cluster manager
func (m *Manager) Stop() error {
	m.logger.Info("Stopping cluster manager", zap.String("nodeId", m.nodeID))

	close(m.stopCh)

	if err := m.raftNode.Stop(); err != nil {
		return err
	}

	return nil
}

// applyLogs applies committed log entries to the state machine
func (m *Manager) applyLogs() {
	for {
		select {
		case entry := <-m.applyCh:
			m.logger.Debug("Applying log entry", zap.Int64("index", entry.Index), zap.Int64("term", entry.Term))
			// TODO: Apply command to task repository
			// This will be implemented when integrating with the scheduler
		case <-m.stopCh:
			return
		}
	}
}

// IsLeader returns true if this node is the leader
func (m *Manager) IsLeader() bool {
	return m.raftNode.IsLeader()
}

// GetLeaderID returns the ID of the current leader
func (m *Manager) GetLeaderID() string {
	return m.raftNode.GetLeaderID()
}

// GetRaftNode returns the underlying Raft node
func (m *Manager) GetRaftNode() *raft.RaftNode {
	return m.raftNode
}

// GetRaftStatus returns the current Raft status
func (m *Manager) GetRaftStatus() raft.RaftStatus {
	return m.raftNode.GetStatus()
}

// GetHashSlotAssignments returns all hash slot assignments
func (m *Manager) GetHashSlotAssignments() map[string]hashslot.SlotAssignment {
	return m.hashSlot.GetAllAssignments()
}

// GetNodeForKey returns the node ID responsible for a given key
func (m *Manager) GetNodeForKey(key string) (string, bool) {
	return m.hashSlot.GetNodeForKey(key)
}

// ShouldHandleTask returns true if this node should handle the task
func (m *Manager) ShouldHandleTask(taskID string) bool {
	nodeID, exists := m.hashSlot.GetNodeForKey(taskID)
	if !exists {
		return false
	}
	return nodeID == m.nodeID
}

// SubmitCommand submits a command to the Raft log
func (m *Manager) SubmitCommand(command interface{}) error {
	if !m.IsLeader() {
		leaderID := m.GetLeaderID()
		if leaderID == "" {
			return fmt.Errorf("no leader elected")
		}
		return fmt.Errorf("not the leader, current leader is %s", leaderID)
	}

	return m.raftNode.AppendLog(command)
}

// GetClusterStats returns cluster statistics
func (m *Manager) GetClusterStats() ClusterStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return ClusterStats{
		NodeID:      m.nodeID,
		NodeCount:   len(m.nodes),
		IsLeader:    m.IsLeader(),
		LeaderID:    m.GetLeaderID(),
		RaftStatus:  m.GetRaftStatus(),
		SlotAssignments: m.GetHashSlotAssignments(),
	}
}

// ClusterStats represents cluster statistics
type ClusterStats struct {
	NodeID          string                             `json:"nodeId"`
	NodeCount       int                                `json:"nodeCount"`
	IsLeader        bool                               `json:"isLeader"`
	LeaderID        string                             `json:"leaderId"`
	RaftStatus      raft.RaftStatus                    `json:"raftStatus"`
	SlotAssignments map[string]hashslot.SlotAssignment `json:"slotAssignments"`
}

// LoadClusterConfig loads cluster configuration from a JSON file
func LoadClusterConfig(path string) (*ClusterConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config ClusterConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
