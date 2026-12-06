package compressor

import (
	"bytes"
	"fmt"
)

const (
	topValue     uint64 = (1 << 32) - 1
	half         uint64 = 1 << 31
	firstQuarter uint64 = 1 << 30
	thirdQuarter uint64 = 3 << 30
)

// Writes bits from most significant to least significant.
type bitWriter struct {
	out     *bytes.Buffer
	current byte
	used    uint8
}

func (w *bitWriter) writeBit(bit uint8) {
	w.current = (w.current << 1) | (bit & 1)
	w.used++

	if w.used == 8 {
		w.out.WriteByte(w.current)
		w.current = 0
		w.used = 0
	}
}

func (w *bitWriter) flush() {
	if w.used > 0 {
		w.current <<= (8 - w.used)
		w.out.WriteByte(w.current)
		w.current = 0
		w.used = 0
	}
}

type arithmeticEncoder struct {
	low     uint64
	high    uint64
	pending uint64
	writer  *bitWriter
}

func newArithmeticEncoder(out *bytes.Buffer) *arithmeticEncoder {
	return &arithmeticEncoder{
		low:    0,
		high:   topValue,
		writer: &bitWriter{out: out},
	}
}

// Write a bit followed by all pending opposite bits.
func (e *arithmeticEncoder) outputBitPlusFollow(bit uint8) {
	e.writer.writeBit(bit)

	for e.pending > 0 {
		e.writer.writeBit(bit ^ 1)
		e.pending--
	}
}

// Encode one symbol using its cumulative frequency range.
func (e *arithmeticEncoder) encode(
	cumLow, cumHigh, total uint64,
) error {

	if total == 0 || total > firstQuarter {
		return fmt.Errorf("invalid frequency total: %d", total)
	}

	if cumLow >= cumHigh || cumHigh > total {
		return fmt.Errorf(
			"invalid cumulative range: [%d,%d) / %d",
			cumLow, cumHigh, total,
		)
	}

	rangeSize := e.high - e.low + 1

	oldLow := e.low

	e.high = oldLow +
		(rangeSize*cumHigh)/total - 1

	e.low = oldLow +
		(rangeSize*cumLow)/total

	// Renormalization.
	for {
		switch {
		// E1: Entire interval is in bottom half.
		case e.high < half:
			e.outputBitPlusFollow(0)

		// E2: Entire interval is in top half.
		case e.low >= half:
			e.outputBitPlusFollow(1)
			e.low -= half
			e.high -= half

		// E3: Interval is in the middle half.
		case e.low >= firstQuarter &&
			e.high < thirdQuarter:

			e.pending++
			e.low -= firstQuarter
			e.high -= firstQuarter

		default:
			return nil
		}

		e.low <<= 1
		e.high = (e.high << 1) | 1
	}
}

// Finish the encoding and flush remaining bits.
func (e *arithmeticEncoder) finish() {
	e.pending++

	if e.low < firstQuarter {
		e.outputBitPlusFollow(0)
	} else {
		e.outputBitPlusFollow(1)
	}

	e.writer.flush()
}
