package raft

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// HTTPHandler handles HTTP requests for Raft RPC
type HTTPHandler struct {
	node *RaftNode
}

// NewHTTPHandler creates a new Raft HTTP handler
func NewHTTPHandler(node *RaftNode) *HTTPHandler {
	return &HTTPHandler{
		node: node,
	}
}

// RegisterRoutes registers the Raft HTTP routes
func (h *HTTPHandler) RegisterRoutes(router *gin.Engine) {
	raftGroup := router.Group("/raft")
	{
		raftGroup.POST("/vote", h.HandleRequestVote)
		raftGroup.POST("/append", h.HandleAppendEntries)
		raftGroup.GET("/status", h.HandleGetStatus)
	}
}

// HandleRequestVote handles RequestVote RPC
func (h *HTTPHandler) HandleRequestVote(c *gin.Context) {
	var args RequestVoteArgs
	if err := c.ShouldBindJSON(&args); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reply := h.node.HandleRequestVote(&args)
	c.JSON(http.StatusOK, reply)
}

// HandleAppendEntries handles AppendEntries RPC
func (h *HTTPHandler) HandleAppendEntries(c *gin.Context) {
	var args AppendEntriesArgs
	if err := c.ShouldBindJSON(&args); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reply := h.node.HandleAppendEntries(&args)
	c.JSON(http.StatusOK, reply)
}

// HandleGetStatus returns the current Raft status
func (h *HTTPHandler) HandleGetStatus(c *gin.Context) {
	status := h.node.GetStatus()
	c.JSON(http.StatusOK, status)
}

// Additional helper endpoints for debugging/monitoring

// HandleGetLeader returns the current leader ID
func (h *HTTPHandler) HandleGetLeader(c *gin.Context) {
	leaderID := h.node.GetLeaderID()
	c.JSON(http.StatusOK, gin.H{
		"leaderId": leaderID,
		"isLeader": h.node.IsLeader(),
	})
}

// HandleGetLogs returns the current log entries (for debugging)
func (h *HTTPHandler) HandleGetLogs(c *gin.Context) {
	h.node.mu.RLock()
	defer h.node.mu.RUnlock()

	// Return a limited view of logs to avoid large responses
	maxLogs := 100
	logs := h.node.log
	if len(logs) > maxLogs {
		logs = logs[len(logs)-maxLogs:]
	}

	c.JSON(http.StatusOK, gin.H{
		"logCount":   len(h.node.log),
		"recentLogs": logs,
	})
}

// HandleGetPeers returns the list of peer nodes
func (h *HTTPHandler) HandleGetPeers(c *gin.Context) {
	h.node.mu.RLock()
	defer h.node.mu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"nodeId": h.node.nodeID,
		"nodes":  h.node.nodes,
	})
}

// HandleSnapshot triggers a snapshot (placeholder for future implementation)
func (h *HTTPHandler) HandleSnapshot(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Snapshot functionality not yet implemented",
	})
}

// RaftStatusResponse represents the response for status endpoint
type RaftStatusResponse struct {
	NodeID      string      `json:"nodeId"`
	State       RaftState   `json:"state"`
	Term        int64       `json:"term"`
	LeaderID    string      `json:"leaderId"`
	LogLength   int64       `json:"logLength"`
	CommitIndex int64       `json:"commitIndex"`
	IsLeader    bool        `json:"isLeader"`
}

// MarshalJSON implements custom JSON marshaling for RaftStatus
func (s RaftStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(&RaftStatusResponse{
		NodeID:      s.NodeID,
		State:       s.State,
		Term:        s.Term,
		LeaderID:    s.LeaderID,
		LogLength:   s.LogLength,
		CommitIndex: s.CommitIndex,
		IsLeader:    s.State == StateLeader,
	})
}
