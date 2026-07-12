package tempbuffer

const bufferSize = 100

// Buffer is a fixed-size circular buffer of temperature readings.
type Buffer struct {
	data  [bufferSize]float64
	head  int
	count int
}

// New returns a new empty Buffer.
func New() *Buffer {
	return &Buffer{}
}

// Append adds a temperature reading to the buffer, overwriting the oldest
// entry when full.
func (b *Buffer) Append(temp float64) {
	b.data[b.head] = temp
	b.head = (b.head + 1) % bufferSize
	if b.count < bufferSize {
		b.count++
	}
}

// MovingAverage computes the arithmetic mean of non-zero entries among the
// most recent interval entries. If all entries in the window are zero (or the
// buffer is empty), it returns 0.
func (b *Buffer) MovingAverage(interval int) float64 {
	if interval <= 0 || b.count == 0 {
		return 0
	}

	n := interval
	if n > b.count {
		n = b.count
	}

	var sum float64
	var nonZeroCount int

	for i := range n {
		// Walk backwards from the most recent entry.
		idx := (b.head - 1 - i + bufferSize) % bufferSize
		v := b.data[idx]
		if v != 0 {
			sum += v
			nonZeroCount++
		}
	}

	if nonZeroCount == 0 {
		return 0
	}

	return sum / float64(nonZeroCount)
}
