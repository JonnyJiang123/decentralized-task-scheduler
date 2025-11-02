package raft

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// RaftRPCClient handles RPC communication with other Raft nodes
type RaftRPCClient struct {
	nodes    []NodeInfo
	nodeID   string
	client   *http.Client
	nodeURLs map[string]string
}

// NewRaftRPCClient creates a new Raft RPC client
func NewRaftRPCClient(nodes []NodeInfo, nodeID string) *RaftRPCClient {
	nodeURLs := make(map[string]string)
	for _, node := range nodes {
		// Use Address if provided, otherwise construct from Host:Port
		if node.Address != "" {
			nodeURLs[node.ID] = node.Address
		} else {
			nodeURLs[node.ID] = fmt.Sprintf("http://%s:%d", node.Host, node.RaftPort)
		}
	}

	return &RaftRPCClient{
		nodes:    nodes,
		nodeID:   nodeID,
		client:   &http.Client{Timeout: 5 * time.Second},
		nodeURLs: nodeURLs,
	}
}

// RequestVote sends a RequestVote RPC to a node
func (c *RaftRPCClient) RequestVote(ctx context.Context, nodeID string, args RequestVoteArgs) (*RequestVoteReply, error) {
	url := c.nodeURLs[nodeID]
	if url == "" {
		return nil, fmt.Errorf("unknown node: %s", nodeID)
	}

	data, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url+"/raft/vote", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var reply RequestVoteReply
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return nil, err
	}

	return &reply, nil
}

// AppendEntries sends an AppendEntries RPC to a node
func (c *RaftRPCClient) AppendEntries(ctx context.Context, nodeID string, args AppendEntriesArgs) (*AppendEntriesReply, error) {
	url := c.nodeURLs[nodeID]
	if url == "" {
		return nil, fmt.Errorf("unknown node: %s", nodeID)
	}

	data, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url+"/raft/append", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var reply AppendEntriesReply
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return nil, err
	}

	return &reply, nil
}
