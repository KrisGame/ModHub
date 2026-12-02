package instances

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
)

func curseForgeFingerprint(ctx context.Context, path string) (uint32, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := bufio.NewReaderSize(file, 64*1024)
	next := func() (byte, error) {
		for {
			b, err := reader.ReadByte()
			if err != nil {
				return 0, err
			}
			switch b {
			case ' ', '\t', '\r', '\n':
				continue
			default:
				return b, nil
			}
		}
	}
	var length uint32
	for {
		if length%65536 == 0 && ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if _, err := next(); err != nil {
			if !errors.Is(err, io.EOF) {
				return 0, err
			}
			break
		}
		length++
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	reader.Reset(file)

	// CurseForge uses MurmurHash2 with seed 1 over the whitespace-stripped bytes.
	const multiplier = uint32(0x5bd1e995)
	h := uint32(1) ^ length
	var block [4]byte
	for remaining := length; remaining > 0; {
		count := min(remaining, 4)
		clear(block[:])
		for i := uint32(0); i < count; i++ {
			b, err := next()
			if err != nil {
				return 0, err
			}
			block[i] = b
		}
		k := binary.LittleEndian.Uint32(block[:])
		if count == 4 {
			k *= multiplier
			k ^= k >> 24
			k *= multiplier
			h = h*multiplier ^ k
		} else {
			h = (h ^ k) * multiplier
		}
		remaining -= count
		if remaining%65536 < 4 && ctx.Err() != nil {
			return 0, ctx.Err()
		}
	}
	h ^= h >> 13
	h *= multiplier
	return h ^ (h >> 15), nil
}
