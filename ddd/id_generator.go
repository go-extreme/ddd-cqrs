package ddd

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sync"
	"time"
)

// IDGeneratorType defines the type of ID generator to use.
type IDGeneratorType string

const (
	// IDGeneratorUUIDv7 generates time-ordered UUID v7 IDs.
	IDGeneratorUUIDv7 IDGeneratorType = "uuidv7"
	// IDGeneratorSnowflake generates Twitter Snowflake-like IDs.
	IDGeneratorSnowflake IDGeneratorType = "snowflake"
)

// generateUUIDv7 generates a time-ordered UUID v7.
func generateUUIDv7() string {
	var uuid [16]byte

	// Unix timestamp in milliseconds (48 bits)
	timestamp := time.Now().UnixMilli()
	binary.BigEndian.PutUint32(uuid[0:4], uint32(timestamp>>16))
	binary.BigEndian.PutUint16(uuid[4:6], uint16(timestamp))

	// Random bytes
	rand.Read(uuid[6:])

	// Version 7
	uuid[6] = (uuid[6] & 0x0f) | 0x70
	// Variant RFC4122
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

var (
	snowflakeEpoch    int64 = 1704067200000 // 2024-01-01 00:00:00 UTC in milliseconds
	snowflakeSequence uint16
	snowflakeLastTime int64
	snowflakeMutex    sync.Mutex
)

// generateSnowflakeID generates a Twitter Snowflake-like ID.
// Format: 41 bits timestamp + 10 bits machine/node + 12 bits sequence
func generateSnowflakeID() string {
	snowflakeMutex.Lock()
	defer snowflakeMutex.Unlock()

	now := time.Now().UnixMilli()

	if now == snowflakeLastTime {
		snowflakeSequence = (snowflakeSequence + 1) & 0xFFF // 12 bits
		if snowflakeSequence == 0 {
			// Wait for next millisecond
			for now <= snowflakeLastTime {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		snowflakeSequence = 0
	}

	snowflakeLastTime = now

	// Generate random node ID (10 bits)
	var nodeID uint16
	binary.Read(rand.Reader, binary.BigEndian, &nodeID)
	nodeID = nodeID & 0x3FF // 10 bits

	// Combine: timestamp (41 bits) + node (10 bits) + sequence (12 bits)
	id := ((now - snowflakeEpoch) << 22) | (int64(nodeID) << 12) | int64(snowflakeSequence)

	return fmt.Sprintf("%d", id)
}
