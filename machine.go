// Copyright 2026 Shafaet Brady Hussain. Apache-2.0.
// This runtime is also compiled into standalone native programs.
package main

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

const DefaultBudget int64 = 50000000
const maxCells = 1 << 20
const maxOutput = 1 << 20
const maxQubits = 14

type trap struct {
	line    int
	message string
}

func (t trap) Error() string {
	if t.line > 0 {
		return fmt.Sprintf("line %d: %s", t.line, t.message)
	}
	return t.message
}

type machine struct {
	// A Studio replay may bind only its two checked, write-only ports.
	port func(int, [4]int64) bool
	// Optional per-depth scratch registers for a bounded, unobserved preview.
	registers           *[256][]int64
	fuel                int64
	depth, line         int
	out                 strings.Builder
	ram                 [][]int64
	used                int
	q                   []complex128
	lanes               [4]int64
	ready               [4]int64
	issue               [4]int64
	macs, gates, cycles int64
	auto                vectorEngine
}

func (m *machine) stop(msg string) { panic(trap{m.line, msg}) }
func (m *machine) charge(n int64) {
	if n < 0 || n > m.fuel {
		m.stop("execution budget exceeded")
	}
	m.fuel -= n
}
func (m *machine) enter() {
	m.charge(1)
	m.depth++
	if m.depth > 256 {
		m.stop("call depth limit exceeded")
	}
}
func (m *machine) write(s string) {
	if len(s) > maxOutput-m.out.Len() {
		m.stop("output limit exceeded")
	}
	m.out.WriteString(s)
}
func (m *machine) num(x int64, typ string) {
	if typ == "z5" {
		n := m.decode(x)
		p := phases[n]
		m.write(fmt.Sprintf("%05b [%s, %s] %014b", n, phaseNames[p[0]], phaseNames[p[1]], x))
		return
	}
	if typ == "f64" {
		m.write(strconv.FormatFloat(real64(x), 'g', -1, 64))
	} else {
		m.write(strconv.FormatInt(x, 10))
	}
}
func truth(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
func real64(x int64) float64 { return math.Float64frombits(uint64(x)) }
func asBits(x float64) int64 { return int64(math.Float64bits(x)) }
func (m *machine) finite(x float64) int64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		m.stop("non-finite floating point result")
	}
	return asBits(x)
}
func (m *machine) idiv(a, b int64) int64 {
	if b == 0 {
		m.stop("integer division by zero")
	}
	return a / b
}
func (m *machine) floor(a, b int64) int64 {
	q := m.idiv(a, b)
	if a%b != 0 && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}
func (m *machine) rem(a, b int64) int64 {
	if b == 0 {
		m.stop("remainder by zero")
	}
	return a % b
}
func (m *machine) shift(x int64) uint {
	if x < 0 || x >= 64 {
		m.stop("shift count must be 0 through 63")
	}
	return uint(x)
}
func (m *machine) alloc(n int64) int64 {
	if n < 0 || n > maxCells || int(n) > maxCells-m.used || len(m.ram) >= 8192 {
		m.stop("vector allocation limit exceeded")
	}
	m.charge(n)
	m.used += int(n)
	m.ram = append(m.ram, make([]int64, int(n)))
	return int64(len(m.ram) - 1)
}
func (m *machine) vector(id int64) []int64 {
	if id < 0 || id >= int64(len(m.ram)) {
		m.stop("invalid vector")
	}
	return m.ram[id]
}
func (m *machine) cell(id, i int64) *int64 {
	v := m.vector(id)
	if i < 0 || i >= int64(len(v)) {
		m.stop("vector index out of range")
	}
	return &v[i]
}
func (m *machine) index(n, max int64, what string) int64 {
	if n < 0 || n >= max {
		m.stop(what + " out of range")
	}
	return n
}

func (m *machine) word(n int64) int64 { return codewords[m.index(n, 32, "five-bit input")] }
func (m *machine) decode(x int64) int64 {
	b := decodeWord(x)
	if b < 0 {
		m.stop("invalid V14 word")
	}
	return b
}
func signed5(n int64) int64 { return (n ^ 16) - 16 }
func (m *machine) pack(n int64) int64 {
	if n < -16 || n > 15 {
		m.stop("signed lane input must be -16 through 15")
	}
	return codewords[n&31]
}

// Issue one four-lane bundle at a time. Independent lanes can share a
// simulated issue cycle, but another operation on that lane needs a new one.
// The second cycle retires the product. Cycle counts are a model only.
func (m *machine) mac(l, a, b int64) int64 {
	l = m.index(l, 4, "lane")
	x := signed5(m.decode(a))
	y := signed5(m.decode(b))
	start := max(m.cycles, m.issue[l])
	m.issue[l] = start + 1
	m.ready[l] = start + 2
	m.cycles = start
	m.lanes[l] += x * y
	m.macs++
	return m.lanes[l]
}
func (m *machine) sync() int64 {
	for _, x := range m.ready {
		m.cycles = max(m.cycles, x)
	}
	return m.cycles
}

// A private issue bank per invocation keeps dot products independent of
// lane(), sync(), clear() and the explicit MAC counter. Each request starts
// with four free lanes and retires its last bundle one cycle later.
// These are model cycles, separate from the VM budget and elapsed time.
type vectorEngine struct {
	words, integers, cycles int64
	byteTerms               int64
}

func (e *vectorEngine) retire(n int, words bool) {
	if n == 0 {
		return
	}
	if words {
		e.words += int64(n)
	} else {
		e.integers += int64(n)
	}
	e.cycles += int64((n+3)/4) + 1
}

func (m *machine) laneProduct(x, y int64) int32 {
	return m.productFrom(productLanes(), x, y)
}

func (m *machine) productFrom(laneTable *[1 << 14]uint8, x, y int64) int32 {
	a, b := laneTable[x&16383], laneTable[y&16383]
	if uint64(x)|uint64(y) >= 16384 || a&b == 0 {
		m.stop("invalid V14 word")
	}
	return (int32(a) - 48) * (int32(b) - 48)
}

func (m *machine) vectorDot(v, w []int64, words bool) int64 {
	if len(v) != len(w) {
		if words {
			m.stop("zdot requires equal lengths")
		}
		m.stop("dot needs equal lengths")
	}
	n := len(v)
	m.charge(int64(n))
	var a, b, c, d int64
	if words {
		if n == 0 {
			return 0
		}
		// Resolve the table once per vector, outside the four-lane loop.
		lanes := productLanes()
		for i := 3; i < n; i += 4 {
			a += int64(m.productFrom(lanes, v[i-3], w[i-3]))
			b += int64(m.productFrom(lanes, v[i-2], w[i-2]))
			c += int64(m.productFrom(lanes, v[i-1], w[i-1]))
			d += int64(m.productFrom(lanes, v[i], w[i]))
		}
		for i := n &^ 3; i < n; i++ {
			a += int64(m.productFrom(lanes, v[i], w[i]))
		}
	} else {
		// Ordinary integer vectors always retain all 64 bits.
		for i := 3; i < n; i += 4 {
			a += v[i-3] * w[i-3]
			b += v[i-2] * w[i-2]
			c += v[i-1] * w[i-1]
			d += v[i] * w[i]
		}
		for i := n &^ 3; i < n; i++ {
			a += v[i] * w[i]
		}
	}
	sum := a + b + c + d
	m.auto.retire(n, words)
	return sum
}

// byteReduction receives two equally long slices after range and fuel
// checks. On Boolean endpoints 0 and 16 the mirror probability is XOR.
// Over unary thresholds it counts exactly |x-y|. Collapse those 255 signs
// to one integer difference per lane. No floating-point work is needed.
//
// An OR of all operands also catches every high bit, including the sign.
// No result is observable before validation, and no vector is modified.
func (m *machine) byteReduction(op string, v, w []int64) int64 {
	n := len(v)
	var a, b, c, d, invalid int64
	switch op {
	case "sad8":
		for k := 3; k < n; k += 4 {
			x0, x1, x2, x3 := v[k-3], v[k-2], v[k-1], v[k]
			y0, y1, y2, y3 := w[k-3], w[k-2], w[k-1], w[k]
			invalid |= x0 | x1 | x2 | x3 | y0 | y1 | y2 | y3
			a += mirrorGap(x0, y0)
			b += mirrorGap(x1, y1)
			c += mirrorGap(x2, y2)
			d += mirrorGap(x3, y3)
		}
		for k := n &^ 3; k < n; k++ {
			invalid |= v[k] | w[k]
			a += mirrorGap(v[k], w[k])
		}
	case "dot8":
		for k := 3; k < n; k += 4 {
			x0, x1, x2, x3 := v[k-3], v[k-2], v[k-1], v[k]
			y0, y1, y2, y3 := w[k-3], w[k-2], w[k-1], w[k]
			invalid |= x0 | x1 | x2 | x3 | y0 | y1 | y2 | y3
			a += x0 * y0
			b += x1 * y1
			c += x2 * y2
			d += x3 * y3
		}
		for k := n &^ 3; k < n; k++ {
			invalid |= v[k] | w[k]
			a += v[k] * w[k]
		}
	default: // bits8
		for k := 3; k < n; k += 4 {
			x0, x1, x2, x3 := v[k-3], v[k-2], v[k-1], v[k]
			invalid |= x0 | x1 | x2 | x3
			a += int64(bits.OnesCount64(uint64(x0)))
			b += int64(bits.OnesCount64(uint64(x1)))
			c += int64(bits.OnesCount64(uint64(x2)))
			d += int64(bits.OnesCount64(uint64(x3)))
		}
		for k := n &^ 3; k < n; k++ {
			invalid |= v[k]
			a += int64(bits.OnesCount64(uint64(v[k])))
		}
	}
	if uint64(invalid) > 255 {
		m.stop("byte out of range")
	}
	if n != 0 {
		m.auto.byteTerms += int64(n)
		m.auto.cycles += int64((n+3)/4) + 1
	}
	return a + b + c + d
}

func mirrorGap(x, y int64) int64 {
	delta := x - y
	flip := delta >> 63
	return (delta ^ flip) - flip
}

// Convert nonzero XORs to one. Unsigned negation works for every
// possible 64-bit difference, including exactly the high bit.
func mismatch(a, b int64) uint64 {
	u := uint64(a ^ b)
	return (u | -u) >> 63
}

// This reduction packs four Boolean results per step. It keeps integer
// equality exact even for vector inputs outside the octet range.
func (m *machine) matchLanes(x, y []int64, literal int64) uint64 {
	n := len(x)
	if n == 0 {
		return 0
	}
	m.auto.byteTerms += int64(n)
	m.auto.cycles += int64((n+3)/4) + 1
	var out uint64
	if y == nil {
		for i := 3; i < n; i += 4 {
			v := mismatch(x[i-3], literal) | mismatch(x[i-2], literal)<<1 | mismatch(x[i-1], literal)<<2 | mismatch(x[i], literal)<<3
			out |= v << uint(i-3)
		}
		for i := n &^ 3; i < n; i++ {
			out |= mismatch(x[i], literal) << uint(i)
		}
		return ^out & ((uint64(1) << uint(n)) - 1)
	}
	for i := 3; i < n; i += 4 {
		v := mismatch(x[i-3], y[i-3]) | mismatch(x[i-2], y[i-2])<<1 | mismatch(x[i-1], y[i-1])<<2 | mismatch(x[i], y[i])<<3
		out |= v << uint(i-3)
	}
	for i := n &^ 3; i < n; i++ {
		out |= mismatch(x[i], y[i]) << uint(i)
	}
	return out
}

func (m *machine) resetQ(n int64) {
	if n < 1 || n > maxQubits {
		m.stop("qubit count must be 1 through 14")
	}
	m.charge(1 << n)
	size := 1 << n
	if cap(m.q) < size {
		m.q = make([]complex128, size)
	} else {
		m.q = m.q[:size]
		clear(m.q)
	}
	m.q[0] = 1
}
func (m *machine) mask(bit int64) int {
	if bit < 0 || bit >= maxQubits || 1<<bit >= len(m.q) {
		m.stop("qubit index out of range or qinit missing")
	}
	return 1 << bit
}
func (m *machine) gate(name string, a []int64) {
	mask := m.mask(a[0])
	m.charge(int64(len(m.q)))
	m.gates++
	if name == "cx" || name == "cz" {
		v := m.mask(a[1])
		if mask == v {
			m.stop("gate needs two different qubits")
		}
		// Enumerate exactly the states carrying both bits. For CX
		// each swap touches a distinct partner with the target bit off.
		both := mask | v
		if name == "cx" {
			for i := both; i < len(m.q); i = (i + 1) | both {
				m.q[i], m.q[i^v] = m.q[i^v], m.q[i]
			}
		} else {
			for i := both; i < len(m.q); i = (i + 1) | both {
				m.q[i] = -m.q[i]
			}
		}
		return
	}
	var p, r, s, t complex128
	switch name {
	case "h":
		k := complex(1/math.Sqrt2, 0)
		p, r, s, t = k, k, k, -k
	case "x":
		r, s = 1, 1
	case "z":
		p, t = 1, -1
	case "ry", "rz":
		sin, cos := math.Sincos(real64(a[1]) / 2)
		if name == "ry" {
			p, r, s, t = complex(cos, 0), complex(-sin, 0), complex(sin, 0), complex(cos, 0)
		} else {
			p, t = complex(cos, -sin), complex(cos, sin)
		}
	default:
		m.stop("unknown gate")
	}
	// Skip the upper half of each pair of contiguous amplitude runs.
	for base := 0; base < len(m.q); base += 2 * mask {
		for i := base; i < base+mask; i++ {
			j := i + mask
			u, v := m.q[i], m.q[j]
			m.q[i] = p*u + r*v
			m.q[j] = s*u + t*v
		}
	}
}

// qsample returns a new histogram of independent simulated preparations.
// The current amplitudes are neither measured in place nor modified.
// PCG is a deterministic simulation source. Never use it for key material.
func (m *machine) sampleQ(shots, seed int64) int64 {
	n := len(m.q)
	if n == 0 {
		m.stop("qsample needs qinit")
	}
	if shots < 1 || shots > 1000000 {
		m.stop("shots must be 1 through 1000000")
	}
	// One pass over the amplitudes plus at most log2(n)+1 probes
	// per shot. The output vector has its own allocation charge.
	m.charge(int64(n) + shots*int64(bits.Len(uint(n))))
	out := m.alloc(int64(n))
	histogram := m.vector(out)
	cumulative := make([]float64, n)
	total := 0.0
	// When the CDF has only one or two nonempty intervals we can
	// sample by direct comparison. Test the same cumulative sums as
	// the generic path. No epsilon threshold or state approximation.
	active, first, second := 0, 0, 0
	for i, x := range m.q {
		next := total + norm(x)
		if next > total {
			if active == 0 {
				first = i
			} else if active == 1 {
				second = i
			}
			active++
		}
		total = next
		cumulative[i] = total
	}
	if !(total > 0) || math.IsInf(total, 0) {
		m.stop("invalid quantum state")
	}
	if active == 1 {
		histogram[first] = shots
		return out
	}
	rng := rand.NewPCG(uint64(seed), 0x5a4d41544851)
	if active == 2 {
		cutoff := cumulative[first]
		// Find the first 53-bit draw on the right exactly once. A
		// division followed by rounding can move the boundary by one.
		// For small requests keep the cheaper direct comparison.
		if shots >= 1024 {
			lo, hi := uint64(0), uint64(1<<53)
			for lo < hi {
				mid := (lo + hi) / 2
				if float64(mid)*(1.0/(1<<53))*total < cutoff {
					lo = mid + 1
				} else {
					hi = mid
				}
			}
			var left uint64
			for j := int64(0); j < shots; j++ {
				_, below := bits.Sub64(rng.Uint64()>>11, lo, 0)
				left += below
			}
			histogram[first], histogram[second] = int64(left), shots-int64(left)
			return out
		}
		var left int64
		for j := int64(0); j < shots; j++ {
			u := float64(rng.Uint64()>>11) * (1.0 / (1 << 53)) * total
			if u < cutoff {
				left++
			}
		}
		histogram[first], histogram[second] = left, shots-left
		return out
	}
	if shots >= 262144 {
		sampleSplit(cumulative, histogram, rng, shots, total)
		return out
	}
	if shots >= 8192 {
		sampleIndexed(cumulative, histogram, rng, shots, total)
		return out
	}
	for j := int64(0); j < shots; j++ {
		u := float64(rng.Uint64()>>11) * (1.0 / (1 << 53)) * total
		if u >= total {
			u = math.Nextafter(total, 0)
		}
		lo, hi := 0, n-1
		for lo < hi {
			mid := lo + (hi-lo)/2
			if u < cumulative[mid] {
				hi = mid
			} else {
				lo = mid + 1
			}
		}
		histogram[lo]++
	}
	return out
}

// Partition the existing 53-bit PCG draw, retaining every low bit when
// needed. A bucket whose *last attainable* draw stays below its first
// outcome's cumulative mass has only one possible answer. Slots with a
// boundary carry a flag in the otherwise unused high bit of the index.
// The caller bounds the state count by 2^14 and checks total > 0.
func sampleSplit(cdf []float64, hist []int64, rng *rand.PCG, shots int64, total float64) {
	const width = 14
	const count = 1 << width
	const shift = 53 - width
	const mixed = uint16(1 << 15)
	var table [count + 1]uint16
	last, pos := len(cdf)-1, 0
	for i := 0; i < count; i++ {
		first := float64(uint64(i)<<shift) * (1.0 / (1 << 53)) * total
		if first >= total {
			first = math.Nextafter(total, 0)
		}
		for pos < last && cdf[pos] <= first {
			pos++
		}
		lo := uint16(pos)
		end := float64((uint64(i+1)<<shift)-1) * (1.0 / (1 << 53)) * total
		if end >= cdf[pos] {
			lo |= mixed
		}
		table[i] = lo
	}
	table[count] = uint16(last)
	for i := int64(0); i < shots; i++ {
		draw := rng.Uint64() >> 11
		key := draw >> shift
		tag := table[key]
		if tag < mixed {
			hist[tag]++
			continue
		}
		lo := int(tag &^ mixed)
		u := float64(draw) * (1.0 / (1 << 53)) * total
		if u >= total {
			u = math.Nextafter(total, 0)
		}
		if u >= cdf[lo] {
			lo++
			hi := int(table[key+1] &^ mixed)
			for lo < hi {
				m := (lo + hi) / 2
				if u < cdf[m] {
					hi = m
				} else {
					lo = m + 1
				}
			}
		}
		hist[lo]++
	}
}

// Narrow the binary search with the top 12 bits of the same 53-bit
// draw. Each entry is the first CDF value strictly above the smallest
// possible draw in that bucket. The next bucket bounds the answer from
// above by monotonicity. Multiplying a binary fraction by total in the
// same order as the sampling loop preserves ties and seeded histograms.
func sampleIndexed(cdf []float64, hist []int64, rng *rand.PCG, shots int64, total float64) {
	const buckets = 1 << 12
	var index [buckets + 1]uint16 // maxQubits is 14
	last, pos := len(cdf)-1, 0
	for k := 0; k < buckets; k++ {
		start := float64(k) * (1.0 / buckets) * total
		if start >= total {
			start = math.Nextafter(total, 0)
		}
		for pos < last && cdf[pos] <= start {
			pos++
		}
		index[k] = uint16(pos)
	}
	index[buckets] = uint16(last)
	for j := int64(0); j < shots; j++ {
		draw := rng.Uint64() >> 11
		k := draw >> (53 - 12)
		u := float64(draw) * (1.0 / (1 << 53)) * total
		if u >= total {
			u = math.Nextafter(total, 0)
		}
		lo := int(index[k])
		if u >= cdf[lo] {
			lo++
			hi := int(index[k+1])
			for lo < hi {
				mid := (lo + hi) / 2
				if u < cdf[mid] {
					hi = mid
				} else {
					lo = mid + 1
				}
			}
		}
		hist[lo]++
	}
}

func norm(x complex128) float64 { return real(x)*real(x) + imag(x)*imag(x) }
func (m *machine) expect(mask int) int64 {
	m.charge(int64(len(m.q)))
	z := 0.0
	for i, x := range m.q {
		if t := i & mask; t == 0 || t&(t-1) != 0 {
			z += norm(x)
		} else {
			z -= norm(x)
		}
	}
	return m.finite(z)
}

// Signature characters: i = i64, f = f64, v = integer vector, - = no return value.
// The first character describes the result.
var intrinsic = map[string]string{
	"zfold5": "iviii", "zunfold5": "iviii",
	"dot8": "iviii", "sad8": "iviii", "bits8": "ivii", "parity64": "ii",
	"decimal_pair": "iii",
	"u64le":        "ivi",
	"u16le":        "ivi",
	"pair":         "wii",
	"recover14":    "ii",
	"phasedot":     "iii", "zinner": "iww", "zreflect": "wwi", "zalign": "ivv",
	"v14": "ii", "unv14": "ii", "valid14": "ii", "mirror": "ii", "phase": "iii", "showword": "-i",
	"pack5": "ii", "signed5": "ii", "mac": "-iii", "lane": "ii", "sync": "i", "macs": "i", "clear": "-",
	"zeros": "vi", "len": "iv", "dot": "ivv",
	"eqmask": "iviii", "diffmask": "iviii", "popcount": "ii", "ctz": "ii",
	"zdist":    "iv",
	"zmirrors": "iv", "zcenter": "wv", "zinvalid": "iv", "zdot": "ivv", "zhist": "vv",
	"z5": "wi", "from14": "wi", "raw14": "iw", "value5": "iw", "first": "iw", "second": "iw",
	"qsample": "vii", "qinit": "-i", "h": "-i", "x": "-i", "z": "-i", "ry": "-if", "rz": "-if", "cx": "-ii", "cz": "-ii",
	"prob": "fi", "ez": "fi", "ezz": "fii", "gates": "i",
	"sqrt": "ff", "sin": "ff", "cos": "ff", "exp": "ff", "tanh": "ff", "floor": "ff", "round": "ff",
	"f64": "fi", "i64": "if", "assert": "-i", "min": "iii", "max": "iii",
	"fabs": "ff", "tan": "ff", "log": "ff", "log2": "ff", "ceil": "ff", "pow": "fff", "hypot": "fff", "atan2": "fff", "pymod": "iii",
}

// ringWords transforms V14 words in place. The seed and returned carry
// are decoded ranks. Check the whole range before changing an alias.
func (m *machine) ringWords(id, first, n, seed int64, inverse bool) int64 {
	all := m.vector(id)
	if first < 0 || n < 0 || first > int64(len(all))-n || uint64(seed) > 31 {
		m.stop("invalid V14 span or seed")
	}
	m.charge(2 * n)
	v := all[first : first+n]
	for _, word := range v {
		if decodeWord(word) < 0 {
			m.stop("invalid V14 word")
		}
	}
	const ones uint64 = 0x0001000100010001
	const mask = 31 * ones
	prev := uint64(seed)
	for len(v) >= 4 {
		a := uint64(decodeWord(v[0])) | uint64(decodeWord(v[1]))<<16 |
			uint64(decodeWord(v[2]))<<32 | uint64(decodeWord(v[3]))<<48
		var z uint64
		if inverse {
			// Inclusive prefix in two shifts. Largest lane: 4*31+31.
			d := (a >> 1 & (15 * ones)) ^ ((a & ones) * 31)
			d += d << 16
			d += d << 32
			z = (d + prev*ones) & mask
			prev = z >> 48
		} else {
			// Guard against borrowing between lanes before reducing mod 32.
			d := (a + 32*ones - ((a << 16) | prev)) & mask
			z = ((d << 1) & mask) ^ (((d >> 4) & ones) * 31)
			prev = a >> 48
		}
		v[0], v[1], v[2], v[3] = codewords[z&31], codewords[(z>>16)&31], codewords[(z>>32)&31], codewords[z>>48]
		v = v[4:]
	}
	for i, w := range v {
		a := uint64(decodeWord(w))
		if inverse {
			prev = (prev + ((a >> 1) ^ -(a & 1))) & 31
			v[i] = codewords[prev]
		} else {
			d := signed5(int64((a - prev) & 31))
			v[i] = codewords[(d<<1)^(d>>63)]
			prev = a
		}
	}
	return int64(prev)
}

// This is deliberately separate from strict decoding. The minimum V14
// distance is six, so at most one candidate can be within two bit flips.
func recover14(w int64) int64 {
	if uint64(w) >= 1<<14 {
		return -1
	}
	for i, candidate := range codewords {
		if bits.OnesCount64(uint64(w^candidate)) <= 2 {
			return int64(i)
		}
	}
	return -1
}

func (m *machine) pair(a, b int64) int64 {
	if uint64(a) < 6 && uint64(b) < 6 {
		if w := pairWords[a][b]; w != 0 {
			return int64(w)
		}
	}
	m.stop("unused V14 phase pair")
	return 0
}

func (m *machine) phasedot(a, b int64) int64 {
	return directionDot(m.index(a, 6, "phase"), m.index(b, 6, "phase"))
}

func (m *machine) zreflect(w, mask int64) int64 {
	m.index(mask, 8, "reflection mask")
	p := phases[m.decode(w)]
	// The omitted pairs are four diagonals closed under axis reflection.
	return m.pair(p[0]^((mask>>(p[0]>>1))&1), p[1]^((mask>>(p[1]>>1))&1))
}

func (m *machine) zinner(a, b int64) int64 {
	return int64(innerProducts[m.decode(a)][m.decode(b)])
}

func (m *machine) zalign(a, b int64) int64 {
	x, y := m.vector(a), m.vector(b)
	if len(x) != len(y) {
		m.stop("mismatched vectors")
	}
	m.charge(int64(len(x)))
	var sum int64
	for i, w := range x {
		sum += m.zinner(w, y[i])
	}
	return sum
}

func (m *machine) callBuiltin(name string, a ...int64) int64 {
	switch name {
	case "z5":
		return m.word(a[0])
	case "from14":
		m.decode(a[0])
		return a[0]
	case "raw14":
		m.decode(a[0])
		return a[0]
	case "value5":
		return m.decode(a[0])
	case "recover14":
		return recover14(a[0])
	case "pair":
		return m.pair(a[0], a[1])
	case "phasedot":
		return m.phasedot(a[0], a[1])
	case "zreflect":
		return m.zreflect(a[0], a[1])
	case "zinner":
		return m.zinner(a[0], a[1])
	case "zalign":
		return m.zalign(a[0], a[1])
	case "first":
		return phases[m.decode(a[0])][0]
	case "second":
		return phases[m.decode(a[0])][1]
	case "v14":
		return m.word(a[0])
	case "unv14":
		return m.decode(a[0])
	case "valid14":
		return truth(decodeWord(a[0]) >= 0)
	case "mirror":
		return m.zmirror(a[0])
	case "phase":
		return phases[m.decode(a[0])][m.index(a[1], 2, "phase position")]
	case "showword":
		n := m.decode(a[0])
		p := phases[n]
		m.write(fmt.Sprintf("%05b  [%s, %s]  %014b\n", n, phaseNames[p[0]], phaseNames[p[1]], a[0]))
	case "pack5":
		return m.pack(a[0])
	case "signed5":
		return signed5(m.decode(a[0]))
	case "mac":
		return m.mac(a[0], a[1], a[2])
	case "lane":
		l := m.index(a[0], 4, "lane")
		m.cycles = max(m.cycles, m.ready[l])
		return m.lanes[l]
	case "sync":
		return m.sync()
	case "macs":
		return m.macs
	case "clear":
		m.sync()
		m.lanes = [4]int64{}
	case "zfold5", "zunfold5":
		return m.ringWords(a[0], a[1], a[2], a[3], name == "zunfold5")
	case "zeros":
		return m.alloc(a[0])
	case "zdist":
		return m.zdist(m.vector(a[0]))
	case "zmirrors", "zcenter", "zinvalid", "zhist":
		return m.wordStats(name, m.vector(a[0]))
	case "zdot", "dot":
		return m.vectorDot(m.vector(a[0]), m.vector(a[1]), name == "zdot")
	case "len":
		return int64(len(m.vector(a[0])))
	case "popcount":
		return int64(bits.OnesCount64(uint64(a[0])))
	case "parity64":
		x := uint64(a[0])
		for s := 1; s < 64; s *= 2 {
			x ^= x << s
		}
		return int64(x)
	case "dot8", "sad8", "bits8":
		v := m.vector(a[0])
		i, j, n := a[1], a[1], a[2]
		if name != "bits8" {
			j, n = a[2], a[3]
		}
		if n < 0 || i < 0 || j < 0 || i > int64(len(v))-n || j > int64(len(v))-n {
			m.stop("invalid byte span")
		}
		m.charge(n)
		return m.byteReduction(name, v[i:i+n], v[j:j+n])
	case "u16le":
		v, off := m.vector(a[0]), a[1]
		if off < 0 || off >= int64(len(v))-1 {
			m.stop("invalid byte pair")
		}
		if (uint64(v[off]) | uint64(v[off+1])) > 255 {
			m.stop("byte out of range")
		}
		return v[off] + 256*v[off+1]
	case "u64le":
		v, off := m.vector(a[0]), a[1]
		if off < 0 || off > int64(len(v))-8 {
			m.stop("invalid byte span")
		}
		var word uint64
		for j, value := range v[off : off+8] {
			if uint64(value) > 255 {
				m.stop("byte out of range")
			}
			word |= uint64(value) << (8 * j)
		}
		return int64(word)
	case "decimal_pair":
		w, sep := uint64(a[0]), a[1]
		if uint64(sep) > 255 || (sep >= 48 && sep <= 57) {
			return -1
		}
		var packed int64
		for k := 0; k < 2; k++ {
			var field int64
			for count := 0; ; count++ {
				b := int64(w & 255)
				w >>= 8
				if b == sep && count > 0 {
					break
				}
				if count >= 3 || b < 48 || b > 57 {
					return -1
				}
				field = 10*field + b - 48
			}
			packed |= field << (16 * k)
		}
		return packed
	case "ctz":
		return int64(bits.TrailingZeros64(uint64(a[0])))
	case "eqmask", "diffmask":
		v := m.vector(a[0])
		off, b, n := a[1], a[2], a[3]
		if n < 0 || n > 64 || off < 0 || off > int64(len(v))-n ||
			(name == "diffmask" && (b < 0 || b > int64(len(v))-n)) {
			m.stop("invalid comparison span")
		}
		m.charge(n)
		left := v[off : off+n : off+n]
		if name == "eqmask" {
			return int64(m.matchLanes(left, nil, b))
		}
		return int64(m.matchLanes(left, v[b:b+n:b+n], 0))
	case "qsample":
		return m.sampleQ(a[0], a[1])
	case "qinit":
		m.resetQ(a[0])
	case "h", "x", "z", "ry", "rz", "cx", "cz":
		m.gate(name, a)
	case "prob":
		return m.finite(norm(m.q[m.index(a[0], int64(len(m.q)), "basis state")]))
	case "ez":
		return m.expect(m.mask(a[0]))
	case "ezz":
		return m.expect(m.mask(a[0]) ^ m.mask(a[1]))
	case "gates":
		return m.gates
	case "sqrt":
		return m.finite(math.Sqrt(real64(a[0])))
	case "fabs":
		return m.finite(math.Abs(real64(a[0])))
	case "log":
		return m.finite(math.Log(real64(a[0])))
	case "log2":
		return m.finite(math.Log2(real64(a[0])))
	case "tan":
		return m.finite(math.Tan(real64(a[0])))
	case "ceil":
		return m.finite(math.Ceil(real64(a[0])))
	case "pow":
		return m.finite(math.Pow(real64(a[0]), real64(a[1])))
	case "hypot":
		return m.finite(math.Hypot(real64(a[0]), real64(a[1])))
	case "atan2":
		return m.finite(math.Atan2(real64(a[0]), real64(a[1])))
	case "pymod":
		return a[0] - m.floor(a[0], a[1])*a[1]
	case "sin":
		return m.finite(math.Sin(real64(a[0])))
	case "cos":
		return m.finite(math.Cos(real64(a[0])))
	case "exp":
		return m.finite(math.Exp(real64(a[0])))
	case "tanh":
		return m.finite(math.Tanh(real64(a[0])))
	case "floor":
		return m.finite(math.Floor(real64(a[0])))
	case "round":
		return m.finite(math.Round(real64(a[0])))
	case "f64":
		return asBits(float64(a[0]))
	case "i64":
		x := real64(a[0])
		if x >= 0x1p63 || x < -0x1p63 {
			m.stop("floating point conversion out of range")
		}
		return int64(x)
	case "assert":
		if a[0] == 0 {
			m.stop("assertion failed")
		}
	case "min":
		return min(a[0], a[1])
	case "max":
		return max(a[0], a[1])
	default:
		m.stop("unknown operation")
	}
	return 0
}
func argValue(text, typ string) (int64, error) {
	switch typ {
	case "z5":
		x, e := strconv.ParseUint(text, 10, 5)
		if e != nil {
			return 0, fmt.Errorf("expected 0 through 31")
		}
		return codewords[x], nil
	case "i64":
		return strconv.ParseInt(text, 10, 64)
	case "f64":
		x, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsInf(x, 0) || math.IsNaN(x) {
			return 0, fmt.Errorf("expected finite f64")
		}
		return asBits(x), nil
	}
	return 0, fmt.Errorf("only numeric parameters can enter through the command line")
}
func arguments(raw []string, types []string) ([]int64, error) {
	if len(raw) != len(types) {
		return nil, fmt.Errorf("expected %d arguments, received %d", len(types), len(raw))
	}
	vals := make([]int64, len(types))
	for i, s := range raw {
		n, err := argValue(s, types[i])
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", i+1, err)
		}
		vals[i] = n
	}
	return vals, nil
}
func runtimeError(err *error) {
	if e := recover(); e != nil {
		if f, ok := e.(trap); ok {
			*err = f
		} else {
			panic(e)
		}
	}
}
func reportError(err error) { fmt.Fprintln(os.Stderr, "zmath:", err); os.Exit(1) }

// This mask acts on the stored signals and leaves both marker bits alone.
func (m *machine) zmirror(w int64) int64 {
	m.decode(w)
	return w ^ 0x3ffc
}
func (m *machine) zalu(op string, x, y int64) int64 {
	a, b := m.decode(x), m.decode(y)
	switch op {
	case "z+":
		return codewords[(a+b)&31]
	case "z-":
		return codewords[(a-b)&31]
	case "z*":
		return codewords[(a*b)&31]
	case "z&":
		return codewords[a&b]
	case "z|":
		return codewords[a|b]
	case "z^":
		return codewords[a^b]
	case "z==":
		return truth(x == y)
	case "z!=":
		return truth(x != y)
	}
	m.stop("unknown ZBA operation")
	return 0
}

// Sum Hamming distances over unordered pairs without enumerating the pairs.
// At each bit, all different pairs consist of a one paired with a zero.
func (m *machine) zdist(values []int64) int64 {
	m.charge(int64(len(values)) + 32*14)
	var hist [32]int64
	for _, w := range values {
		hist[m.decode(w)]++
	}
	var sum int64
	for bit := uint(0); bit < 14; bit++ {
		var ones int64
		for j, w := range codewords {
			ones += ((w >> bit) & 1) * hist[j]
		}
		sum += ones * (int64(len(values)) - ones)
	}
	return sum
}
func (m *machine) wordStats(name string, v []int64) int64 {
	m.charge(int64(len(v)))
	if name == "zinvalid" {
		var count int64
		for _, x := range v {
			if decodeWord(x) < 0 {
				count++
			}
		}
		return count
	}
	var hist [32]int64
	for _, x := range v {
		hist[m.decode(x)]++
	}
	switch name {
	case "zhist":
		id := m.alloc(32)
		copy(m.vector(id), hist[:])
		return id
	case "zmirrors":
		m.charge(16)
		var pairs int64
		for i := 0; i < 16; i++ {
			pairs += hist[i] * hist[31-i]
		}
		return pairs
	}
	if len(v) == 0 {
		m.stop("zcenter requires at least one word")
	}
	m.charge(2 * 32 * 14)
	var ones [14]int64
	for i, w := range codewords {
		for j := range ones {
			ones[j] += ((w >> j) & 1) * hist[i]
		}
	}
	best, cost := int64(0), int64(1)<<60
	for _, w := range codewords {
		sum := int64(0)
		for j, count := range ones {
			if w>>j&1 == 1 {
				sum += int64(len(v)) - count
			} else {
				sum += count
			}
		}
		if sum < cost {
			best, cost = w, sum
		}
	}
	return best
}
func within(x, end, step int64) int64 { return truth(step > 0 && x < end || step < 0 && x > end) }
func (m *machine) advance(x, step int64) int64 {
	y := x + step
	if step > 0 && y < x || step < 0 && y > x {
		m.stop("range counter overflow")
	}
	return y
}

// Exact modular i64 arithmetic. In particular, -MinInt64 remains MinInt64,
// just as it does for the source expression max(d,-d).
func response(a, b, c, d, e, k, center int64) int64 {
	r := a + e + center*c - k*(b+d)
	return max(r, -r)
}

func (e *vectorEngine) filter(v []int64, k, center int64) int64 {
	var a, b, c, d int64
	for i := 0; i+7 < len(v); i += 4 {
		w := v[i : i+8]
		a += response(w[0], w[1], w[2], w[3], w[4], k, center)
		b += response(w[1], w[2], w[3], w[4], w[5], k, center)
		c += response(w[2], w[3], w[4], w[5], w[6], k, center)
		d += response(w[3], w[4], w[5], w[6], w[7], k, center)
	}
	// Two multiplies per output, four lanes per issue group.
	e.retire(2*(len(v)-4), false)
	return a + b + c + d
}

// filterSpan proves the window and the available work before any side
// effects. Tail samples run normally to restore every visible temporary.
func (m *machine) filterSpan(id, begin, limit, step, cost int64) ([]int64, int64) {
	if begin < 2 || limit <= begin || limit > maxCells || limit-begin < 256 || step != 1 ||
		id < 0 || id >= int64(len(m.ram)) {
		return nil, 0
	}
	n := (limit - begin - 1) &^ 3
	v := m.ram[id]
	if limit+2 > int64(len(v)) || m.fuel < n*cost {
		return nil, 0
	}
	m.charge(n * cost)
	return v[begin-2 : begin+n+2], n
}
