// Table from Shafaet Brady Hussain, Quantum Seal V, CC BY 4.0. See NOTICE.
package main

var phaseNames = [...]string{"−0", "−-0", "0", "+.0", "+0", "++0"}

// The four unassigned pairs stay zero. No V14 word is zero.
var pairWords = func() (table [6][6]uint16) {
	for i, p := range phases {
		table[p[0]][p[1]] = uint16(codewords[i])
	}
	return
}()

// Signed basis vectors (+X, -X, +Y, -Y, +Z, -Z). The two slots
// of an ordered pair belong to separate copies of R^3.
func directionDot(a, b int64) int64 {
	return truth(a == b) - truth(a == b^1)
}

var innerProducts = func() (table [32][32]int8) {
	for i, a := range phases {
		for j, b := range phases {
			table[i][j] = int8(directionDot(a[0], b[0]) + directionDot(a[1], b[1]))
		}
	}
	return
}()

var phases = [...][2]int64{
	{0, 1},
	{0, 2},
	{0, 3},
	{0, 4},
	{0, 5},
	{2, 0},
	{2, 1},
	{2, 3},
	{2, 4},
	{2, 5},
	{4, 0},
	{4, 1},
	{4, 2},
	{4, 3},
	{4, 4},
	{4, 5},
	{5, 4},
	{5, 5},
	{5, 2},
	{5, 3},
	{5, 0},
	{5, 1},
	{3, 4},
	{3, 5},
	{3, 2},
	{3, 0},
	{3, 1},
	{1, 4},
	{1, 5},
	{1, 2},
	{1, 3},
	{1, 0},
}
var codewords = [...]int64{
	0b00111000101101,
	0b01110001011001,
	0b01100010110101,
	0b01000101101101,
	0b00001011011101,
	0b00010110111001,
	0b00101101110001,
	0b01011011100001,
	0b01100100111010,
	0b00101101001110,
	0b00111110100010,
	0b00011001111010,
	0b01010111001010,
	0b01001010101110,
	0b01110001100110,
	0b00000111110110,
	0b11111000001010,
	0b10001110011010,
	0b10110101010010,
	0b10101000110110,
	0b11100110000110,
	0b11000001011110,
	0b11010010110010,
	0b10011011000110,
	0b10100100011101,
	0b11010010001101,
	0b11101001000101,
	0b11110100100001,
	0b10111010010001,
	0b10011101001001,
	0b10001110100101,
	0b11000111010001,
}
