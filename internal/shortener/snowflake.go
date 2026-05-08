package shortener

import (
	"errors"
	"sync"
	"time"
)

const (
	timestampBits  = 41
	workerIDBits   = 10
	sequenceBits   = 12
	maxWorkerID    = -1 ^ (-1 << workerIDBits)
	maxSequence    = -1 ^ (-1 << sequenceBits)
	workerIDShift  = sequenceBits
	timestampShift = sequenceBits + workerIDBits
	epoch          = 1609459200000
)

type SnowflakeGenerator struct {
	mu          sync.Mutex
	workerID    int64
	sequence    int64
	lastTime    int64
}

func NewSnowflakeGenerator(workerID int64) (*SnowflakeGenerator, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, errors.New("worker ID must be between 0 and 1023")
	}
	return &SnowflakeGenerator{
		workerID: workerID,
		lastTime: -1,
	}, nil
}

func (g *SnowflakeGenerator) Generate(input string) (string, error) {
	id, err := g.nextID()
	if err != nil {
		return "", err
	}
	return g.encodeID(id), nil
}

func (g *SnowflakeGenerator) nextID() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()

	if now < g.lastTime {
		return 0, errors.New("clock moved backwards")
	}

	if now == g.lastTime {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			for now <= g.lastTime {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTime = now

	return ((now - epoch) << timestampShift) |
		(g.workerID << workerIDShift) |
		g.sequence, nil
}

func (g *SnowflakeGenerator) encodeID(id int64) string {
	if id == 0 {
		return string(base62Chars[0])
	}

	var chars []byte
	for id > 0 {
		chars = append([]byte{base62Chars[id%int64(base62Len)]}, chars...)
		id = id / int64(base62Len)
	}

	return string(chars)
}
