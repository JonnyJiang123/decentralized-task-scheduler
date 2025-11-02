package snowflake

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// Epoch 起始时间戳（2024-01-01 00:00:00 UTC）
	Epoch int64 = 1704067200000 // milliseconds

	// 位分配
	WorkerIDBits     = 10 // Worker ID位数
	SequenceBits     = 12 // 序列号位数
	
	// 最大值
	MaxWorkerID      = -1 ^ (-1 << WorkerIDBits) // 1023
	MaxSequence      = -1 ^ (-1 << SequenceBits) // 4095
	
	// 位移
	TimestampShift   = WorkerIDBits + SequenceBits // 22
	WorkerIDShift    = SequenceBits                // 12
)

var (
	ErrInvalidWorkerID = errors.New("worker ID must be between 0 and 1023")
	ErrClockBackwards  = errors.New("clock moved backwards")
)

// Generator Snowflake ID生成器
type Generator struct {
	mu           sync.Mutex
	workerID     int64
	sequence     int64
	lastTimestamp int64
}

// NewGenerator 创建ID生成器
func NewGenerator(workerID int64) (*Generator, error) {
	if workerID < 0 || workerID > MaxWorkerID {
		return nil, ErrInvalidWorkerID
	}
	
	return &Generator{
		workerID:     workerID,
		sequence:     0,
		lastTimestamp: 0,
	}, nil
}

// NextID 生成下一个ID
func (g *Generator) NextID() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	timestamp := g.currentTimestamp()
	
	// 时钟回拨检测
	if timestamp < g.lastTimestamp {
		return 0, ErrClockBackwards
	}
	
	// 同一毫秒内
	if timestamp == g.lastTimestamp {
		g.sequence = (g.sequence + 1) & MaxSequence
		
		// 序列号溢出，等待下一毫秒
		if g.sequence == 0 {
			timestamp = g.waitNextMillis(g.lastTimestamp)
		}
	} else {
		// 新的毫秒，重置序列号
		g.sequence = 0
	}
	
	g.lastTimestamp = timestamp
	
	// 组装ID: timestamp(41bit) | workerID(10bit) | sequence(12bit)
	id := ((timestamp - Epoch) << TimestampShift) |
		(g.workerID << WorkerIDShift) |
		g.sequence
	
	return id, nil
}

// NextIDString 生成字符串格式ID
func (g *Generator) NextIDString() (string, error) {
	id, err := g.NextID()
	if err != nil {
		return "", err
	}
	return formatID(id), nil
}

// currentTimestamp 获取当前时间戳（毫秒）
func (g *Generator) currentTimestamp() int64 {
	return time.Now().UnixNano() / 1e6
}

// waitNextMillis 等待下一毫秒
func (g *Generator) waitNextMillis(lastTimestamp int64) int64 {
	timestamp := g.currentTimestamp()
	for timestamp <= lastTimestamp {
		timestamp = g.currentTimestamp()
	}
	return timestamp
}

// formatID 格式化ID为字符串（十六进制）
func formatID(id int64) string {
	// 转为16进制字符串，保持简洁
	return fmt.Sprintf("%016x", id)
}

// ParseID 从字符串解析ID
func ParseID(s string) (int64, error) {
	var id int64
	_, err := fmt.Sscanf(s, "%x", &id)
	return id, err
}

// ExtractTimestamp 从ID中提取时间戳
func ExtractTimestamp(id int64) time.Time {
	timestamp := (id >> TimestampShift) + Epoch
	return time.Unix(timestamp/1000, (timestamp%1000)*1e6)
}

// ExtractWorkerID 从ID中提取Worker ID
func ExtractWorkerID(id int64) int64 {
	return (id >> WorkerIDShift) & MaxWorkerID
}

// ExtractSequence 从ID中提取序列号
func ExtractSequence(id int64) int64 {
	return id & MaxSequence
}
