package main

// Mersenne Twister seeded like Python's random.Random(int), so the star
// field for a given day is the one the Python clock drew.

type mt struct {
	s  [624]uint32
	ix int
}

func newMT(seed uint32) *mt {
	m := &mt{}
	m.initGenrand(19650218)
	key := []uint32{seed}
	i, j := 1, 0
	k := 624
	if len(key) > k {
		k = len(key)
	}
	for ; k > 0; k-- {
		m.s[i] = (m.s[i] ^ ((m.s[i-1] ^ (m.s[i-1] >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= 624 {
			m.s[0] = m.s[623]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = 623; k > 0; k-- {
		m.s[i] = (m.s[i] ^ ((m.s[i-1] ^ (m.s[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= 624 {
			m.s[0] = m.s[623]
			i = 1
		}
	}
	m.s[0] = 0x80000000
	m.ix = 624
	return m
}

func (m *mt) initGenrand(seed uint32) {
	m.s[0] = seed
	for i := 1; i < 624; i++ {
		m.s[i] = 1812433253*(m.s[i-1]^(m.s[i-1]>>30)) + uint32(i)
	}
}

func (m *mt) u32() uint32 {
	if m.ix >= 624 {
		for k := 0; k < 624; k++ {
			y := (m.s[k] & 0x80000000) | (m.s[(k+1)%624] & 0x7fffffff)
			v := m.s[(k+397)%624] ^ (y >> 1)
			if y&1 != 0 {
				v ^= 0x9908b0df
			}
			m.s[k] = v
		}
		m.ix = 0
	}
	y := m.s[m.ix]
	m.ix++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// random is Python's Random.random().
func (m *mt) random() float64 {
	a, b := m.u32()>>5, m.u32()>>6
	return (float64(a)*67108864.0 + float64(b)) / 9007199254740992.0
}

func (m *mt) uniform(a, b float64) float64 { return a + (b-a)*m.random() }

// choiceOf4 is Python's choice() over a 4-item list: 3 random bits, retry while >= 4.
func (m *mt) choiceOf4() int {
	for {
		if r := int(m.u32() >> 29); r < 4 {
			return r
		}
	}
}
