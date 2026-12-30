package main

import (
	"errors"
	"strings"
)

// QR Model 2, byte mode, low correction. Versions 1–5 use one RS block;
// version 6 uses two equal blocks. All sizes below are codewords (bytes).
type qrSpec struct{ data, ecc, blocks int }

var qrSpecs = [...]qrSpec{{19, 7, 1}, {34, 10, 1}, {55, 15, 1}, {80, 20, 1}, {108, 26, 1}, {136, 18, 2}}

func qrMul(x, y byte) (z byte) {
	for y != 0 {
		if y&1 != 0 {
			z ^= x
		}
		hi := x & 128
		x <<= 1
		if hi != 0 {
			x ^= 0x1d
		}
		y >>= 1
	}
	return
}
func qrECC(data []byte, n int) []byte {
	gen := []byte{1}
	root := byte(1)
	for i := 0; i < n; i++ {
		next := make([]byte, len(gen)+1)
		for j, v := range gen {
			next[j] ^= v
			next[j+1] ^= qrMul(v, root)
		}
		gen = next
		root = qrMul(root, 2)
	}
	rem := make([]byte, n)
	for _, v := range data {
		f := v ^ rem[0]
		copy(rem, rem[1:])
		rem[n-1] = 0
		for i := range rem {
			rem[i] ^= qrMul(gen[i+1], f)
		}
	}
	return rem
}
func qrWords(p []byte, s qrSpec) []byte {
	data := make([]byte, s.data)
	pos := 0
	put := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			data[pos/8] |= byte((v>>i)&1) << uint(7-pos%8)
			pos++
		}
	}
	put(4, 4)
	put(len(p), 8)
	for _, v := range p {
		put(int(v), 8)
	}
	put(0, 4)
	pad := byte(0xec)
	for i := pos / 8; i < len(data); i++ {
		data[i] = pad
		pad ^= 0xfd
	}
	per := s.data / s.blocks
	ecc := make([][]byte, s.blocks)
	for b := range ecc {
		ecc[b] = qrECC(data[b*per:(b+1)*per], s.ecc)
	}
	out := make([]byte, 0, len(data)+s.ecc*s.blocks)
	for i := 0; i < per; i++ {
		for b := range ecc {
			out = append(out, data[b*per+i])
		}
	}
	for i := 0; i < s.ecc; i++ {
		for b := range ecc {
			out = append(out, ecc[b][i])
		}
	}
	return out
}
func qrGrid(n int) [][]bool {
	a := make([][]bool, n)
	for i := range a {
		a[i] = make([]bool, n)
	}
	return a
}
func qrAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func qrMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func qrMask(m, x, y int) bool {
	switch m {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (y/2+x/3)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}
func qrSymbol(v, m int, words []byte) [][]bool {
	n := 17 + 4*v
	a, r := qrGrid(n), qrGrid(n)
	set := func(x, y int, b bool) {
		if x >= 0 && y >= 0 && x < n && y < n {
			a[y][x] = b
			r[y][x] = true
		}
	}
	for i := 0; i < n; i++ {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	for _, p := range [][2]int{{3, 3}, {n - 4, 3}, {3, n - 4}} {
		for y := -4; y <= 4; y++ {
			for x := -4; x <= 4; x++ {
				d := qrMax(qrAbs(x), qrAbs(y))
				set(p[0]+x, p[1]+y, d != 2 && d != 4)
			}
		}
	}
	if v > 1 {
		for y := -2; y <= 2; y++ {
			for x := -2; x <= 2; x++ {
				set(n-7+x, n-7+y, qrMax(qrAbs(x), qrAbs(y)) != 1)
			}
		}
	}
	fmtBits := 8 | m
	rem := fmtBits
	for i := 0; i < 10; i++ {
		rem = rem<<1 ^ ((rem >> 9) * 0x537)
	}
	f := (fmtBits<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return f>>i&1 != 0 }
	for i := 0; i < 6; i++ {
		set(8, i, bit(i))
	}
	set(8, 7, bit(6))
	set(8, 8, bit(7))
	set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		set(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		set(n-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		set(8, n-15+i, bit(i))
	}
	set(8, n-8, true)
	pos := 0
	up := true
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for t := 0; t < n; t++ {
			y := t
			if up {
				y = n - 1 - t
			}
			for x := right; x >= right-1; x-- {
				if r[y][x] {
					continue
				}
				b := pos < len(words)*8 && words[pos/8]>>uint(7-pos%8)&1 != 0
				a[y][x] = b != qrMask(m, x, y)
				pos++
			}
		}
		up = !up
	}
	return a
}

// Count the four Model 2 mask penalties. Virtual white borders count for
// finder-like runs, including scaled 1:1:3:1:1 motifs.
func qrPenalty(a [][]bool) int {
	n := len(a)
	score, dark := 0, 0
	for j := 0; j < n; j++ {
		for axis := 0; axis < 2; axis++ {
			runs := []int{n}
			prev := false
			size := 0
			for i := 0; i < n; i++ {
				b := a[j][i]
				if axis == 1 {
					b = a[i][j]
				}
				if b == prev {
					runs[len(runs)-1]++
					size++
				} else {
					prev = b
					runs = append(runs, 1)
					size = 1
				}
				if size == 5 {
					score += 3
				} else if size > 5 {
					score++
				}
			}
			if prev {
				runs = append(runs, n)
			} else {
				runs[len(runs)-1] += n
			}
			for i := 1; i+5 < len(runs); i += 2 {
				k := runs[i]
				if runs[i+1] == k && runs[i+2] == 3*k && runs[i+3] == k && runs[i+4] == k {
					if runs[i-1] >= 4*k && runs[i+5] >= k {
						score += 40
					}
					if runs[i+5] >= 4*k && runs[i-1] >= k {
						score += 40
					}
				}
			}
		}
		for x, b := range a[j] {
			if b {
				dark++
			}
			if x > 0 && j > 0 && a[j][x-1] == b && a[j-1][x] == b && a[j-1][x-1] == b {
				score += 3
			}
		}
	}
	return score + 10*(qrAbs(dark*20-n*n*10)/(n*n))
}
func qrEncode(payload string) ([][]bool, error) {
	for i, s := range qrSpecs {
		if len(payload) > s.data-2 {
			continue
		}
		words := qrWords([]byte(payload), s)
		var best [][]bool
		low := 1 << 30
		for mask := 0; mask < 8; mask++ {
			a := qrSymbol(i+1, mask, words)
			if p := qrPenalty(a); p < low {
				low = p
				best = a
			}
		}
		return best, nil
	}
	return nil, errors.New("address exceeds QR version 6 capacity")
}

// Light modules are ink on dark console backgrounds. Reserve four light modules
// (including the requested two) on all sides for standards-compliant scanning.
func qrRender(a [][]bool, ascii bool) string {
	var b strings.Builder
	n := len(a)
	light := func(x, y int) bool { return y < 0 || x < 0 || x >= n || y >= n || !a[y][x] }
	step := 2
	if ascii {
		step = 1
	}
	for y := -4; y < n+4; y += step {
		for x := -4; x < n+4; x++ {
			l := light(x, y)
			if ascii {
				if l {
					b.WriteString("##")
				} else {
					b.WriteString("  ")
				}
				continue
			}
			r := light(x, y+1)
			switch {
			case l && r:
				b.WriteRune('█')
			case l:
				b.WriteRune('▀')
			case r:
				b.WriteRune('▄')
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}
