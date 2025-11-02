package hashslot

import (
	"fmt"
	"hash/crc32"
	"sort"
	"sync"
)

const (
	// TotalSlots is the total number of hash slots (same as Redis Cluster)
	TotalSlots = 16384
)

// HashSlotManager manages hash slot allocation for the cluster
type HashSlotManager struct {
	mu          sync.RWMutex
	slotToNode  map[int]string   // Slot -> NodeID mapping
	nodeToSlots map[string][]int // NodeID -> Slots mapping
}

// NewHashSlotManager creates a new hash slot manager
func NewHashSlotManager() *HashSlotManager {
	return &HashSlotManager{
		slotToNode:  make(map[int]string),
		nodeToSlots: make(map[string][]int),
	}
}

// GetSlot calculates the hash slot for a given key using CRC16
func (h *HashSlotManager) GetSlot(key string) int {
	// Use CRC32 instead of CRC16 (Go standard library doesn't have CRC16)
	// We'll module by TotalSlots to get the slot
	checksum := crc32.ChecksumIEEE([]byte(key))
	return int(checksum % TotalSlots)
}

// AssignSlot assigns a slot to a node
func (h *HashSlotManager) AssignSlot(slot int, nodeID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if slot < 0 || slot >= TotalSlots {
		return fmt.Errorf("invalid slot: %d", slot)
	}

	// Remove from old node if exists
	if oldNodeID, exists := h.slotToNode[slot]; exists {
		h.removeSoltFromNode(oldNodeID, slot)
	}

	// Assign to new node
	h.slotToNode[slot] = nodeID
	h.nodeToSlots[nodeID] = append(h.nodeToSlots[nodeID], slot)
	sort.Ints(h.nodeToSlots[nodeID])

	return nil
}

// GetNodeForSlot returns the node ID for a given slot
func (h *HashSlotManager) GetNodeForSlot(slot int) (string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	nodeID, exists := h.slotToNode[slot]
	return nodeID, exists
}

// GetNodeForKey returns the node ID for a given key
func (h *HashSlotManager) GetNodeForKey(key string) (string, bool) {
	slot := h.GetSlot(key)
	return h.GetNodeForSlot(slot)
}

// GetSlotsForNode returns all slots assigned to a node
func (h *HashSlotManager) GetSlotsForNode(nodeID string) []int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	slots, exists := h.nodeToSlots[nodeID]
	if !exists {
		return []int{}
	}

	// Return a copy to prevent external modification
	result := make([]int, len(slots))
	copy(result, slots)
	return result
}

// GetSlotRanges returns the slot ranges for a node as a string (e.g., "0-5461,10923-16383")
func (h *HashSlotManager) GetSlotRanges(nodeID string) string {
	slots := h.GetSlotsForNode(nodeID)
	if len(slots) == 0 {
		return ""
	}

	ranges := []string{}
	start := slots[0]
	end := slots[0]

	for i := 1; i < len(slots); i++ {
		if slots[i] == end+1 {
			end = slots[i]
		} else {
			if start == end {
				ranges = append(ranges, fmt.Sprintf("%d", start))
			} else {
				ranges = append(ranges, fmt.Sprintf("%d-%d", start, end))
			}
			start = slots[i]
			end = slots[i]
		}
	}

	// Add last range
	if start == end {
		ranges = append(ranges, fmt.Sprintf("%d", start))
	} else {
		ranges = append(ranges, fmt.Sprintf("%d-%d", start, end))
	}

	result := ""
	for i, r := range ranges {
		if i > 0 {
			result += ","
		}
		result += r
	}

	return result
}

// Rebalance redistributes slots evenly across all nodes
func (h *HashSlotManager) Rebalance(nodeIDs []string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(nodeIDs) == 0 {
		return fmt.Errorf("no nodes provided")
	}

	// Clear existing assignments
	h.slotToNode = make(map[int]string)
	h.nodeToSlots = make(map[string][]int)

	// Distribute slots evenly
	slotsPerNode := TotalSlots / len(nodeIDs)
	remainder := TotalSlots % len(nodeIDs)

	slotIndex := 0
	for i, nodeID := range nodeIDs {
		slotsForThisNode := slotsPerNode
		if i < remainder {
			slotsForThisNode++
		}

		for j := 0; j < slotsForThisNode; j++ {
			h.slotToNode[slotIndex] = nodeID
			h.nodeToSlots[nodeID] = append(h.nodeToSlots[nodeID], slotIndex)
			slotIndex++
		}
	}

	return nil
}

// removeSoltFromNode removes a slot from a node's slot list
func (h *HashSlotManager) removeSoltFromNode(nodeID string, slot int) {
	slots, exists := h.nodeToSlots[nodeID]
	if !exists {
		return
	}

	newSlots := []int{}
	for _, s := range slots {
		if s != slot {
			newSlots = append(newSlots, s)
		}
	}

	if len(newSlots) == 0 {
		delete(h.nodeToSlots, nodeID)
	} else {
		h.nodeToSlots[nodeID] = newSlots
	}
}

// GetAllAssignments returns all slot assignments
func (h *HashSlotManager) GetAllAssignments() map[string]SlotAssignment {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make(map[string]SlotAssignment)
	for nodeID, slots := range h.nodeToSlots {
		result[nodeID] = SlotAssignment{
			Slots:  len(slots),
			Ranges: h.GetSlotRanges(nodeID),
		}
	}

	return result
}

// SlotAssignment represents the slot assignment for a node
type SlotAssignment struct {
	Slots  int    `json:"slots"`
	Ranges string `json:"ranges"`
}
