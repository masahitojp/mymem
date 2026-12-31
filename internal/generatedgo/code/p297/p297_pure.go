package p297

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p296"
	"sync/atomic"
	p "unsafe"
)

func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, d, g, e, h, f, q i
	if l1 == 0 {
		b = 0
		if l0 == b {
			c = b
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			if l != 0 {
				c = b
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
				c = o
			}
		}
		d = c
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 80, 4)))
		d = k
	}
	g = 0
	if g < d {
		e = d
	} else {
		e = g
	}
	h = 5
	if e < h {
		f = e
	} else {
		f = h
	}
	if l2 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 9361648, 4)))
	return q
}
func Fn274(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o i
	_, _ = j, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+44))
	b = Fn1284(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	g = *I(p.Add(a, v(u(l0))+2328))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, f, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+48))
	n = Fn1260(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = 0
b:
	return 1
a:
	return 0
}
func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c i
	a = 0
	if l1 == 1 {
		b = a
		goto b
	}
	if 16384 < u(l1) {
		goto a
	}
	b = l1
b:
	*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 516, 4))) = b
	if l2 == 1 {
		c = a
		goto c
	}
	if 16384 < u(l2) {
		goto a
	}
	c = l2
c:
	*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 520, 4))) = c
	return 1
a:
	return 0
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, a, d, e, f i
	if 7 < u(l2) {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 531362, 7086, 424772)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn863(m, l0, 80, 786691, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn369(m, 1010958, l0, l1, 8, l3, l4)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn375(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, j, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if b == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 760, 1))))
	if 3 < u((c+-1)&255) {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 4)))
	d = i(256) << (uint(c) % 32)
	if u(d) < u(j) {
		h = d
		goto b
	}
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2020, 4)))
	if u(e) < u(f) {
		goto c
	}
	g = f
d:
	h = g
b:
	return h
c:
	g = e
	goto d
}
func Fn424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, n, o, D, q, r, s, t, g, w, x, y, z, E i
	var A, h, d, B, C, e, j, F, k, l i
	b = l1
a:
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = b + 1
	n = f & 255
	if n == 32 {
		b = c
		goto a
	}
	if 4294967290 < u(f+-14) {
		b = c
		goto a
	}
	switch n + -43 {
	case 0:
		o = 1
		goto b
	default:
	case 2:
		goto e
	}
	q = f
	r = b + 0
	s = 1
f:
	t = q + -48
	if 9 < u(t) {
		h = 0
		goto g
	}
	g = r + 1
	w = t
	x = 0
h:
	y = 10
	z = x*y - w
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	A = E + -48
	if u(A) < u(y) {
		g = g + 1
		w = A
		x = z
		goto h
	}
	h = z
g:
	if s != 0 {
		goto i
	}
	d = h
j:
	if d < 0 {
		l = 0
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if B != 0 {
		goto k
	}
	C = 0
l:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		l = C
		goto c
	}
	j = 0
	if e == j {
		k = j
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if F != 0 {
		k = j
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 3720, 4))) = d
	k = 1
d:
	l = k
c:
	return l
b:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = D
	r = c
	s = o
	goto f
e:
	o = 0
	goto b
i:
	d = 0 - h
	goto j
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 536, 4))) = d
	C = 1
	goto l
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, f, g, d, e i
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if a == 0 {
		d = c
		goto a
	}
	if u(l3) < u(a) {
		e = 0
		goto b
	}
	if a == 0 {
		goto c
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 4)))
	base.MemoryCopy(m, l0, f, a)
c:
	g = *I(p.Add(b, u(l2)))
	d = g
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	e = 1
b:
	return e
}
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, d, e, f, g, b i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn139(m, l0, 1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	b = 0
c:
	m.G0 = a + 16
	return b
b:
	f = Fn359(m, l0, l1, 64, a+12)
	g = m.ExcPending
	if g == 0 {
		b = base.B2i32(f != 0)
		goto c
	}
a:
	return 0
}
func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, e, f, g, h, k, l i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2472, 4)))
	if j != 0 {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		d = base.B2i32(c&255 == 23)
		if c&255 == 23 {
			e = 92
		} else {
			e = 0
		}
		f = d
		g = l2 + d
		h = e
	} else {
		b = 0
		f = b
		g = l2
		h = b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	k = Fn657(m, l0, g, h, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return base.B2i32(k != 0)
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, j, s, t, k, l, n, f, d, g, w, o, x, q, r i
	var y, b, z, A, B, e i
	c = 0
	if l2&l1 == c {
		e = c
		goto b
	}
	h = l2 & 2048
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	k = t & 8
	if h|k != 0 {
		goto e
	}
	l = *I(p.Add(a, u(j)))
	d = base.B2i32(771 < l) & base.B2i32(l != 65536)
c:
	g = 0
	if l1&8 != 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w == 768 {
		b = g
		goto a
	}
f:
	if i(u(l1)>>4)&d != 0 {
		b = g
		goto a
	}
	o = l1 & 32
	if base.B2i32(o == 0)|i(u(l2&128)>>7)|d != 1 {
		b = g
		goto a
	}
	if o == 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	q = 0
	if d|base.B2i32(x == q) == q {
		b = g
		goto a
	}
g:
	r = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	b = base.B2i32(l1&64 == r) | base.B2i32(y == r)
a:
	if b == 0 {
		e = c
		goto b
	}
	if l1&32 == 0 {
		goto d
	}
	if l2&128 == 0 {
		goto d
	}
	if l3 < 772 {
		e = c
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if B&8 != 0 {
		e = c
		goto b
	}
d:
	e = 1
b:
	return e
e:
	n = i(u(h) >> 11)
	if l1&4 == 0 {
		d = n
		goto c
	}
	f = 0
	if base.B2i32(h != f)&base.B2i32(k == f) == f {
		b = f
		goto a
	}
	d = n
	goto c
}
func Fn814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == b {
		d = b
	} else {
		f = *I(p.Add(a, u(l0)))
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		if e+-1 != c {
			d = b
		} else {
			*I(p.Add(a, v(u(l0))+4)) = 0
			g = 1
			h = f + g
			*I(p.Add(a, u(l0))) = h + c
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
			*I(p.Add(a, u(l1))) = h
			d = g
		}
	}
	return d
}
func Fn883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	switch c + -3 {
	case 0, 4:
		goto b
	default:
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522379, 4230, 537148)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786689, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, v(u(l0))+164)) = 7
	return 1
a:
	return 0
}
func Fn913(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, l, c i
	d = 0
	e = Fn567(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	if g == 0 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if j&196609 == 0 {
		goto c
	}
	b = 0
	k = Fn553(m, l0, b, b, b, -2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = b
		goto a
	}
c:
	c = 1
a:
	return c
b:
	return 0
}
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, j, k, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	if f == 0 {
		goto c
	}
	c = Fn591(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		e = c
		goto b
	}
c:
	d = *I(p.Add(a, v(u(b))+132))
	if d != 0 {
		goto d
	}
	return 0
b:
	return e
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	j = m.T0[d].(func(*base.Module, i, i, i) i)(m, h, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
	goto b
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, b, c, d, e, f i
	if l1 == l2 {
		f = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 1))))
	if j&8 != 0 {
		goto b
	}
	if l1 < l2 {
		goto c
	}
	b = 1
d:
	return b
a:
	return f
b:
	if l1 == 256 {
		goto e
	}
	c = l1
f:
	if l2 == 256 {
		goto g
	}
	d = l2
h:
	if d < c {
		goto i
	}
	e = 1
j:
	f = e
	goto a
c:
	b = -1
	goto d
e:
	c = 65280
	goto f
g:
	d = 65280
	goto h
i:
	e = -1
	goto j
}
func Fn942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var d, e, f, g, b, h i
	c = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2280, 4))))
	d = Fn3788(m, l1, c, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531317, 705, 376708)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, v(u(l0))+2280)) = -1
	return 1
a:
	return 0
}
func Fn1033(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var J, c, A, C, e, f, g, h, k, D, E, s, F, G, t, l i
	var w, K, H, n, d, o, q, x, y, z, L i
	var r j
	J = m.G0
	c = J - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	A = c + 4
	r = l1
	C = 8
	for {
		e = C + -1
		*B(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 1))) = b(r)
		if 255 < v(r) {
			r = j(v(r) >> 8)
			C = e
			continue
		}
		break
		break
	}
	f = A + e
	g = 8 - e
	h = c + 12
	k = 0
	D = 1
	if f != 0 {
		E = 0
		if g == E {
			o = k
			q = D
			x = k
			y = E
		} else {
			s = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if l2 != 0 {
				G = 255
				if u(s) <= 4294967168 {
					if s == -128 {
						t = g + -1
						l = 0
						w = f + 1
						for {
							if t == 0 {
								break
							}
							K = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
							t = t + -1
							l = l | K
							w = w + 1
							continue
							break
						}
						if l != 0 {
							H = -1
						} else {
							H = 0
						}
						n = H
						d = base.B2i32(l != 0)
					} else {
						n = G
						d = 0
					}
				} else {
					n = G
					d = 1
				}
			} else {
				F = 0
				n = F
				d = base.B2i32(s < F)
			}
			o = n
			q = g + d
			x = g
			y = d
		}
	} else {
		o = k
		q = D
		x = k
		y = 0
	}
	if h == 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if z == 0 {
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(o)
			Fn1014(m, z+y, f, x, o&255)
			a = m.M
			L = *I(p.Add(a, u(h)))
			*I(p.Add(a, u(h))) = L + q
		}
	}
	m.G0 = c + 16
	return q
}
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	}
	if l1 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
		f = *I(p.Add(a, v(u(l4))+8))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	}
	if l3 == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
	}
	return 1
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, j i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	if e&2 != 0 {
		c = 1573314
	} else {
		c = 1558325
	}
	h = Fn1302(m, l0, c, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h i
	var k j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	if e&2 != 0 {
		c = 1572353
	} else {
		c = 1558248
	}
	g = Fn1302(m, l0, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, g, a, c, h, j, d, e i
	b = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	if l2 < b {
		e = b
		goto a
	}
	c = Fn1272(m, l0, l1, l2, a+12)
	f = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(f, base.MemoryEA(m, v(u(a)), 12, 4)))
	if 0 < c {
		goto c
	}
	d = c
d:
	e = d
a:
	m.G0 = a + 16
	return e
b:
	return 0
c:
	d = j
	goto d
}
func Fn1331(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g i
	if l0 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = i(*B(p.Add(a, v(u(l0))+29)))
	if f&2 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
b:
	Fn1490(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	return 1
c:
	return 0
}
func Fn1368(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, a, h, j, k i
	if l0 == 0 {
		goto a
	}
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if c&8 == 0 {
		goto c
	}
	d = Fn1366(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
d:
	if a == 0 {
		goto a
	}
	h = Fn1369(m, a, l0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
	return a
a:
	return 0
c:
	f = Fn1365(m)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto d
	}
b:
	return 0
e:
	Fn1363(m, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, f, k, l, n, b, o, c, d, q, e, g i
	if -1 < l2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 522962, 86, 89852)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 3, 119, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	l = Fn1476(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		g = b
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + o + -4
d:
	if 1 <= c {
		goto e
	}
	e = 0
f:
	*I(p.Add(a, v(u(l0))+4)) = e
	g = e
c:
	if g != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
g:
	return l
a:
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		e = c
		goto f
	}
	c = c + -1
	d = d + -4
	goto d
}
func Fn1477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, f, k, l, n, b, o, c, d, q, e, g i
	if -1 < l2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 522962, 155, 89842)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 3, 119, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	l = Fn1478(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		g = b
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + o + -4
d:
	if 1 <= c {
		goto e
	}
	e = 0
f:
	*I(p.Add(a, v(u(l0))+4)) = e
	g = e
c:
	if g != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
g:
	return l
a:
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		e = c
		goto f
	}
	c = c + -1
	d = d + -4
	goto d
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, d, e, j, k, l, f, n, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c != 0 {
		d = c
		goto b
	}
	b = Fn1785(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = b
	if b == 0 {
		goto c
	}
	d = b
b:
	e = 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = Fn3424(m, d+e, j+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		f = *I(p.Add(a, v(u(l0))+20))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
		g = 1
		*I(p.Add(a, v(u(f))+108)) = n + g
		return g
	}
c:
	return 0
a:
	return 0
}
func Fn1860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, f, e, g, h, c, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if d == 0 {
		goto c
	}
	b = Fn1988(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	e = Fn3238(m, l0, 408, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	Fn1987(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
b:
	return c
c:
	j = *I(p.Add(a, u(l1)))
	k = Fn3224(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
}
func Fn1956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	if l1 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn1369(m, l1, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
c:
	if l2 == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	f = Fn1369(m, l2, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
d:
	if l3 == 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	j = Fn1369(m, l3, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
e:
	return 1
b:
	return 0
a:
	return 0
}
func Fn2059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531602, 619, 83765)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = m.T0[b].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn2138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = Fn1369(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	k = Fn1369(m, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	q = Fn1369(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = s
	b = 1
b:
	return b
a:
	return 0
}
func Fn2230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d, e, n, o, f, q, r, c, g, s, t, h, w i
	var x i
	var G, H, I, K, y, L, N, O, z, P, Q, A, R, S, T, C j
	var U, V, W, D, X, Y, Z, E, aa, ab, F, ac, ad j
	k = 64
	b = l0 + k
	l = l1 + k
	d = 0
	for {
		if d == 64 {
			break
		}
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
		H = *J(p.Add(a, base.MemoryEA(m, v(u(l+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = G + H
		d = d + 8
		continue
		break
	}
	I = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	y = j(v(K) >> 56)
	*J(p.Add(a, v(u(b))+32)) = I + y
	e = 0
	for {
		if e == -56 {
			break
		}
		n = b + e
		o = n + 56
		L = j(*B(p.Add(a, base.MemoryEA(m, v(u(n+55)), 0, 1))))
		N = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		*J(p.Add(a, u(o))) = L + N&72057594037927935
		e = e + -8
		continue
		break
	}
	O = *J(p.Add(a, u(b)))
	z = O&72057594037927935 + y
	*J(p.Add(a, u(b))) = z
	P = *J(p.Add(a, v(u(b))+32))
	Q = *J(p.Add(a, v(u(b))+56))
	A = j(v(Q) >> 56)
	*J(p.Add(a, v(u(b))+32)) = P + A
	f = 0
	for {
		if f == -56 {
			break
		}
		q = b + f
		r = q + 56
		R = j(*B(p.Add(a, base.MemoryEA(m, v(u(q+55)), 0, 1))))
		S = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(r))) = R + S&72057594037927935
		f = f + -8
		continue
		break
	}
	*J(p.Add(a, u(b))) = z&72057594037927935 + A
	c = 0
	for {
		if c == 64 {
			break
		}
		T = *J(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 8)))
		if c == 32 {
			C = 144115188075855868
		} else {
			C = 144115188075855870
		}
		U = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = T + C - U
		c = c + 8
		continue
		break
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	D = j(v(W) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = V + D
	g = 0
	for {
		if g == -56 {
			break
		}
		s = l0 + g
		t = s + 56
		X = j(*B(p.Add(a, base.MemoryEA(m, v(u(s+55)), 0, 1))))
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		*J(p.Add(a, u(t))) = X + Y&72057594037927935
		g = g + -8
		continue
		break
	}
	Z = *J(p.Add(a, u(l0)))
	E = Z&72057594037927935 + D
	*J(p.Add(a, u(l0))) = E
	aa = *J(p.Add(a, v(u(l0))+32))
	ab = *J(p.Add(a, v(u(l0))+56))
	F = j(v(ab) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = aa + F
	h = 0
	for {
		if h == -56 {
			break
		}
		w = l0 + h
		x = w + 56
		ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(w+55)), 0, 1))))
		ad = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, u(x))) = ac + ad&72057594037927935
		h = h + -8
		continue
		break
	}
	*J(p.Add(a, u(l0))) = E&72057594037927935 + F
	Fn2196(m, l0+192, b, l0)
	a = m.M
	base.MemoryCopy(m, l0+128, i(9473776), i(64))
	return
}
func Fn2240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, g, s, t, h, w, x, b, e, k, y, z, l, A, C i
	var q, c, f, D, n, E, F, o, G, H i
	var U, I, V, W, X, K, Y, Z, aa, L, ab, ac, N, ad, ae, af j
	var ag, ah, ai, O, aj, ak, al, P, am, an, Q, ao, ap, aq, ar, as j
	var at, R, au, av, aw, S, ax, ay, T, az, aA j
	r = l1 + 64
	d = 0
	for {
		if d == 64 {
			break
		}
		U = *J(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 8)))
		if d == 32 {
			I = 144115188075855868
		} else {
			I = 144115188075855870
		}
		V = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = U + I - V
		d = d + 8
		continue
		break
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	K = j(v(X) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = W + K
	g = 0
	for {
		if g == -56 {
			break
		}
		s = l0 + g
		t = s + 56
		Y = j(*B(p.Add(a, base.MemoryEA(m, v(u(s+55)), 0, 1))))
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		*J(p.Add(a, u(t))) = Y + Z&72057594037927935
		g = g + -8
		continue
		break
	}
	aa = *J(p.Add(a, u(l0)))
	L = aa&72057594037927935 + K
	*J(p.Add(a, u(l0))) = L
	ab = *J(p.Add(a, v(u(l0))+32))
	ac = *J(p.Add(a, v(u(l0))+56))
	N = j(v(ac) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = ab + N
	h = 0
	for {
		if h == -56 {
			break
		}
		w = l0 + h
		x = w + 56
		ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(w+55)), 0, 1))))
		ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, u(x))) = ad + ae&72057594037927935
		h = h + -8
		continue
		break
	}
	*J(p.Add(a, u(l0))) = L&72057594037927935 + N
	b = l0 + 64
	e = 0
	for {
		if e == 64 {
			break
		}
		af = *J(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 8)))
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = af + ag
		e = e + 8
		continue
		break
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	O = j(v(ai) >> 56)
	*J(p.Add(a, v(u(b))+32)) = ah + O
	k = 0
	for {
		if k == -56 {
			break
		}
		y = b + k
		z = y + 56
		aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(y+55)), 0, 1))))
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		*J(p.Add(a, u(z))) = aj + ak&72057594037927935
		k = k + -8
		continue
		break
	}
	al = *J(p.Add(a, u(b)))
	P = al&72057594037927935 + O
	*J(p.Add(a, u(b))) = P
	am = *J(p.Add(a, v(u(b))+32))
	an = *J(p.Add(a, v(u(b))+56))
	Q = j(v(an) >> 56)
	*J(p.Add(a, v(u(b))+32)) = am + Q
	l = 0
	for {
		if l == -56 {
			break
		}
		A = b + l
		C = A + 56
		ao = j(*B(p.Add(a, base.MemoryEA(m, v(u(A+55)), 0, 1))))
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		*J(p.Add(a, u(C))) = ao + ap&72057594037927935
		l = l + -8
		continue
		break
	}
	*J(p.Add(a, u(b))) = P&72057594037927935 + Q
	q = l0 + 128
	Fn2197(m, q, l1+192, 78164)
	a = m.M
	Fn2205(m, q, 9473648, q)
	a = m.M
	c = l0 + 192
	f = 0
	for {
		if f == 64 {
			break
		}
		D = l1 + 128 + f
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
		ar = *J(p.Add(a, u(D)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = aq + ar
		f = f + 8
		continue
		break
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	R = j(v(at) >> 56)
	*J(p.Add(a, v(u(c))+32)) = as + R
	n = 0
	for {
		if n == -56 {
			break
		}
		E = c + n
		F = E + 56
		au = j(*B(p.Add(a, base.MemoryEA(m, v(u(E+55)), 0, 1))))
		av = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		*J(p.Add(a, u(F))) = au + av&72057594037927935
		n = n + -8
		continue
		break
	}
	aw = *J(p.Add(a, u(c)))
	S = aw&72057594037927935 + R
	*J(p.Add(a, u(c))) = S
	ax = *J(p.Add(a, v(u(c))+32))
	ay = *J(p.Add(a, v(u(c))+56))
	T = j(v(ay) >> 56)
	*J(p.Add(a, v(u(c))+32)) = ax + T
	o = 0
	for {
		if o == -56 {
			break
		}
		G = c + o
		H = G + 56
		az = j(*B(p.Add(a, base.MemoryEA(m, v(u(G+55)), 0, 1))))
		aA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
		*J(p.Add(a, u(H))) = az + aA&72057594037927935
		o = o + -8
		continue
		break
	}
	*J(p.Add(a, u(c))) = S&72057594037927935 + T
	return
}
func Fn2411(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4796(m, b, 750)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, d, 520464, 210)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, f, 520464, 211)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 520464, 212)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn2420(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, d, e, f, c, g i
	a = 0
	b = Fn2419(m, l0, 18, l1, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if -1 < b {
		goto b
	}
	Fn2571(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 526206, 177, 413256)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 138, c, c)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	return base.B2i32(b&7 != 0)
a:
	return 0
}
func Fn2433(m *base.Module, l0 int32) {
	a := m.M
	var c i
	var b j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = c
	b = 0
	*J(p.Add(a, v(u(l0))+72)) = b
	*I(p.Add(a, v(u(l0))+32)) = c
	*J(p.Add(a, v(u(l0))+24)) = b
	*J(p.Add(a, u(l0))) = b
	*J(p.Add(a, v(u(l0))+44)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = b
	return
}
func Fn2439(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l, b i
	d = 0
	e = Fn2437(m, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	c = Fn2438(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		b = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17636764, 4)))
	j = Fn4792(m, h, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		b = 1
		goto b
	}
	Fn3734(m, c, 531486, 163)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn2536(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n i
	_ = e
	b = 0
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 17636832, 1))))
	if c != b {
		d = *I(p.Add(a, base.MemoryEA(m, 17636836, 0, 4)))
		e = Fn9541(m, d)
		a = m.M
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17636840, 4)))
	Fn4029(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, k[0])) = h
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17636844, 4)))
	Fn3453(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*I(p.Add(a, k[1])) = n
		return
	}
a:
	return
}
func Fn2546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, a, c, f i
	d = Fn2537(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		return 0
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, u(a))) = c | l0<<23&2139095040
	a = a + 8
	goto b
a:
	return 0
c:
	Fn2539(m, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
}
func Fn3239(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, c, f, g, d, h, j, k i
	_ = j
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn1057(m, a+12, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	d = 0
c:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	j = Fn2430(m, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = a + 16
	return d
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = g
	goto c
a:
	return 0
}
func Fn3303(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d i
	c = Fn3731(m, 60, 527149, 58)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = -1
		*J(p.Add(a, u(c))) = 8589936640
		d = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = c
		*I(p.Add(a, v(u(l0))+56)) = 2
		*I(p.Add(a, v(u(l0))+52)) = c + 28
		return d
	}
	return 0
}
func Fn3318(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c i
	b = Fn3730(m, 24, 527214, 40)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
		*I(p.Add(a, v(u(b))+8)) = c
		*J(p.Add(a, u(b))) = 962072676352
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = b
		*I(p.Add(a, v(u(l0))+56)) = 2
		*I(p.Add(a, v(u(l0))+52)) = b + 12
		return 1
	}
	return 0
}
func Fn3336(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn2032(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn1987(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn3734(m, g, 527170, 98)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, b, 527170, 99)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
b:
	return
a:
	return
}
func Fn3382(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, j, k, l, n, e i
	b = 1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if f&b == 0 {
		e = b
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+32))
	d = *I(p.Add(a, v(u(l0))+28))
	if d == 0 {
		goto b
	}
	g = Fn3380(m, l0, d, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
a:
	return e
b:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+36))
	l = Fn3370(m, l0, -1, j, 15, k, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto a
	}
c:
	return 0
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, b, g, h i
	if l1 != 0 {
		goto c
	}
	b = 0
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1360(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = b
	return 1
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d&2 == 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(l1))+16))
	if e&1 == 0 {
		b = l1
		goto a
	}
d:
	c = Fn1368(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
b:
	return 0
}
func Fn3698(m *base.Module) {
	a := m.M
	var e, b, f, g, h, j, c, k, d i
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn2564(m, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto b
	}
	h = Fn3603(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == -1 {
		goto c
	}
	k = Fn4013(m, 17636836, c)
	a = m.M
c:
	d = h
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 17638284, 4))) = d
	m.G0 = b + 16
	return
a:
	return
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, b i
	d = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638384, 1))))
	if e != 0 {
		b = d
	} else {
		if l0 == 0 {
		} else {
			*I(p.Add(a, k[2])) = l0
		}
		if l1 == 0 {
		} else {
			*I(p.Add(a, k[3])) = l1
		}
		c = 1
		if l2 == 0 {
			b = c
		} else {
			*I(p.Add(a, k[4])) = l2
			b = c
		}
	}
	return b
}
func Fn3745(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, d i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = Fn9067(m, e)
	a = m.M
	g = Fn9096(m, f)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	Fn9058(m, h)
	a = m.M
	c = 1
	switch g + c {
	case 0:
		goto b
	case 1:
		d = c
		goto c
	default:
	}
a:
	j = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 28
b:
	d = 0
c:
	return d
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var a, b, c, h, d, j, e, k, l, n, q, o, f i
	a = l0
	b = l1
	c = l2
	for {
		h = 0
		if c == h {
			f = h
			break
		}
		d = i(*S(p.Add(g, base.MemoryEA(m, v(u(a)), 0, 1))))
		if u(d+-65) < 26 {
			j = d ^ 32
		} else {
			j = d
		}
		e = i(*S(p.Add(g, base.MemoryEA(m, v(u(b)), 0, 1))))
		if u(e+-65) < 26 {
			k = e ^ 32
		} else {
			k = e
		}
		l = j - k
		if l != 0 {
			f = l
			break
		}
		n = 0
		q = i(*B(p.Add(g, u(a))))
		if q == n {
			f = n
			break
		}
		o = 1
		a = a + o
		b = b + o
		c = c + -1
		continue
		break
	}
	return f
}
func Fn3772(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		c = e
		goto b
	}
	b = 0
	f = *I(p.Add(a, u(l0)))
	if f == b {
		d = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		d = b
		goto a
	}
	c = g
b:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if h&1 == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, v(u(l0))+8))
	return c + j - k
a:
	return d
c:
	l = *I(p.Add(a, v(u(l0))+8))
	d = c + l
	goto a
}
func Fn3788(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	f := m.M
	var g, l, a, n, o, h, c, k, e i
	var d j
	g = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	if 8 < u(l2) {
		e = g
		goto a
	}
	n = Fn3770(m, l0, l2, a+12)
	f = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		e = g
		goto a
	}
	h = *I(p.Add(f, base.MemoryEA(m, v(u(a)), 12, 4)))
	if h != 0 {
		goto c
	}
	k = 1
d:
	e = k
a:
	m.G0 = a + 16
	return e
b:
	return 0
c:
	d = l1
	c = l2
e:
	if c != 0 {
		*B(p.Add(f, base.MemoryEA(m, v(u(h+-1+c)), 0, 1))) = b(d)
		d = j(v(d) >> 8)
		c = c + -1
		goto e
	}
	k = base.B2i32(d == 0)
	goto d
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d, j, k i
	b = -1
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2+l3+b)), 0, 1))))
	if b < e {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 523578, 184, 475198)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 125, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	d = 0
	j = Fn3879(m, l0, l1, l2, l3, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 523578, 1453, 348610)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	f = Fn3860(m, l0, l1, l2, 5)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn3884(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g i
	var b j
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 1 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3736(m, d, e, 529317, 21)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	Fn3885(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
b:
	return
a:
	return
}
func Fn3915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, j, k, l i
	if l0 != 0 {
		goto b
	}
	c = 0
c:
	b = Fn3499(m, c, 18)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f != g {
		goto d
	}
	return 1
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = d
	goto c
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	j = *I(p.Add(a, v(u(l0))+100))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
}
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, a i
	c = 0
	d = Fn9478(m, l0)
	b = m.M
	e = Fn9478(m, l1)
	b = m.M
	if d <= e+1 {
		a = c
	} else {
		f = l0 + d - e
		g = Fn9471(m, f, l1)
		b = m.M
		if g != 0 {
			a = c
		} else {
			h = i(*B(p.Add(b, base.MemoryEA(m, v(u(f+-1)), 0, 1))))
			if h != 32 {
				a = c
			} else {
				a = d + (e ^ -1)
			}
		}
	}
	return a
}
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto c
	}
	Fn3734(m, b, 531684, 497)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
c:
	if l1 == 0 {
		goto b
	}
	c = Fn3747(m, l1, 531684, 501)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = c
	if c != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	return 1
}
func Fn4402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = c<<13 ^ c
	b = i(u(d)>>17) ^ d
	*I(p.Add(a, v(u(l1))+8)) = b<<5 ^ b
	if b&1 == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l1)))
	f = Fn3457(m, e, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn4374(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = j + 1
	return
a:
	return
}
func Fn4443(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = m.T0[b].(func(*base.Module, i) i)(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 530216, 98, 352510)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 213, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
}
func Fn4580(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1363(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1363(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1363(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1363(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn4029(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, l0, 530075, 88)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4609(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, t, f, af, J, K, L, h, d, w, x, N, ag, y, ah, ai i
	var aj, O, P, ak, al, am, a, an, Q, R, ao, z, S, A, C, D i
	var k, ap, T, l, aq, U, V, E, W, c, F i
	var X, n, G, o, Y, H, Z, g, q, aa, ab, ac, r, s, ad, ae j
	var ar j
	_, _, _ = ag, ap, aq
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = t + -1
	af = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 1))))
	if af&4 == 0 {
		goto e
	}
	J = *I(p.Add(b, v(u(e))+8))
	K = 0
	if K < J {
		goto f
	}
	L = K
g:
	h = 0
	d = h
	w = h
	x = h
	N = h
h:
	if L == d {
		goto i
	}
	ag = base.B2i32(f == d)
	if f == d {
		goto j
	}
	y = N
k:
	ah = *I(p.Add(b, u(e)))
	ai = *I(p.Add(b, base.MemoryEA(m, v(u(ah+w)), 0, 4)))
	aj = Fn1357(m, ai)
	b = m.M
	if f == d {
		goto l
	}
	O = 0
m:
	d = d + 1
	w = w + 4
	x = (y^-1)&32 + x + O
	N = y
	goto h
b:
	an = *I(p.Add(b, v(u(l0))+8))
	if an != 1 {
		goto n
	}
	Q = 0
	R = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if R != 0 {
		goto o
	}
	z = -1
p:
	if z < 1 {
		F = Q
		goto c
	}
	if 1024 <= a {
		goto q
	}
	A = 2
d:
	if A < z+2 {
		F = Q
		goto c
	}
n:
	if a != 2048 {
		goto r
	}
	c = 112
a:
	F = c
c:
	return F
e:
	if t != 0 {
		goto s
	}
	a = 0
	goto b
f:
	L = J
	goto g
i:
	if t != 0 {
		goto t
	}
	P = 0
u:
	a = P
	goto b
j:
	y = -1
	goto k
l:
	O = aj
	goto m
t:
	P = x
	goto u
s:
	ak = *I(p.Add(b, u(e)))
	al = *I(p.Add(b, base.MemoryEA(m, v(u(ak+f<<2)), 0, 4)))
	am = Fn1357(m, al)
	b = m.M
	a = am + f<<5
	goto b
o:
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 0, 4)))
	z = ao
	goto p
q:
	if !(4096 <= u(a)) {
		A = 3
		goto d
	}
	if u(a) < 8192 {
		goto v
	}
	S = 5
w:
	A = S
	goto d
v:
	S = 4
	goto w
r:
	if a == 15360 {
		goto x
	}
	if a == 4096 {
		goto y
	}
	if a == 6144 {
		goto z
	}
	if a == 7680 {
		goto A
	}
	if a == 8192 {
		goto B
	}
	if a == 3072 {
		c = 128
		goto a
	}
	if a <= 687736 {
		goto C
	}
	c = 1200
	goto a
x:
	c = 256
	goto a
B:
	c = 200
	goto a
A:
	c = 192
	goto a
z:
	c = 176
	goto a
y:
	c = 152
	goto a
C:
	if !(8 <= a) {
		c = 0
		goto a
	}
	X = base.I64_extend_i32_u(a) * 181704
	C = 0
	n = X
D:
	if 524287 < v(n) {
		goto E
	}
	D = C
	G = n
	k = 131072
F:
	if k == 0 {
		goto G
	}
	o = G * G
	ap = base.B2i32(137438953471 < v(o))
	if 137438953471 < v(o) {
		goto H
	}
	T = 0
I:
	if 137438953471 < v(o) {
		goto J
	}
	Y = 18
K:
	D = T + D
	G = j(v(o) >> (uint(Y) % 64))
	k = i(u(k) >> 1)
	goto F
E:
	C = C + 262144
	n = j(v(n) >> 1)
	goto D
G:
	H = 18
	Z = base.I64_div_u_s(base.I64_extend_i32_u(D)<<(uint(H)%64), j(378193))
	l = 63
	g = j(v(j(v(Z*X)>>(uint(H)%64))*Z) >> (uint(H) % 64))
	q = 0
L:
	if l < 0 {
		goto M
	}
	aa = 1
	ab = q << (uint(aa) % 64)
	ac = ab | aa
	r = base.I64_extend_i32_u(l)
	s = q * ac * 6
	aq = base.B2i32(v(s) < v(j(v(g)>>(uint(r)%64))))
	if v(s) < v(j(v(g)>>(uint(r)%64))) {
		goto N
	}
	ad = ab
O:
	if v(s) < v(j(v(g)>>(uint(r)%64))) {
		goto P
	}
	ae = 0
Q:
	l = l + -3
	g = ae + g
	q = ad
	goto L
H:
	T = k
	goto I
J:
	Y = 19
	goto K
M:
	ar = base.I64_div_u_s(j(v(q*2064801792)>>18)+-1229455, j(181704))
	U = (base.I32_wrap_i64(ar) + 4) & 65528
	if u(a) < 15361 {
		goto R
	}
	V = 1200
S:
	if u(a) < 7681 {
		goto T
	}
	E = V
U:
	if u(U) < u(E) {
		goto V
	}
	W = E
W:
	c = W
	goto a
N:
	ad = ac
	goto O
P:
	ae = (s ^ -1) << (uint(r) % 64)
	goto Q
R:
	V = 256
	goto S
T:
	E = 192
	goto U
V:
	W = U
	goto W
}
func Fn4686(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn1363(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn3734(m, e, 527191, 128)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn3734(m, g, 527191, 129)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, b, 527191, 130)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4732(m *base.Module, l0 int32, l1 int32) int32 {
	var w, l, n, c, J, x, d, K, y, z, o, A, a, L, M, q i
	var N, r i
	var B, e, s, f, C, t, D, b, g, E, F, G, h, k, H, I j
	var O j
	_, _ = J, K
	w = 1
	if l0 != 2048 {
		goto d
	}
	a = 112
a:
	if l1 == -1 {
		r = w
		goto c
	}
	if l1 == a {
		r = w
		goto c
	}
	Fn2571(m)
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn2573(m, 525410, 185, 329360)
	M = m.ExcPending
	if M != 0 {
		goto b
	}
	q = 0
	Fn2574(m, 4, 176, q, q)
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	r = q
c:
	return r
d:
	if l0 == 15360 {
		goto e
	}
	if l0 == 4096 {
		goto f
	}
	if l0 == 6144 {
		goto g
	}
	if l0 == 7680 {
		goto h
	}
	if l0 == 8192 {
		goto i
	}
	if l0 == 3072 {
		a = 128
		goto a
	}
	if l0 <= 687736 {
		goto j
	}
	a = 1200
	goto a
e:
	a = 256
	goto a
i:
	a = 200
	goto a
h:
	a = 192
	goto a
g:
	a = 176
	goto a
f:
	a = 152
	goto a
j:
	if !(8 <= l0) {
		a = 0
		goto a
	}
	B = base.I64_extend_i32_u(l0) * 181704
	l = 0
	e = B
k:
	if 524287 < v(e) {
		goto l
	}
	n = l
	s = e
	c = 131072
m:
	if c == 0 {
		goto n
	}
	f = s * s
	J = base.B2i32(137438953471 < v(f))
	if 137438953471 < v(f) {
		goto o
	}
	x = 0
p:
	if 137438953471 < v(f) {
		goto q
	}
	C = 18
r:
	n = x + n
	s = j(v(f) >> (uint(C) % 64))
	c = i(u(c) >> 1)
	goto m
l:
	l = l + 262144
	e = j(v(e) >> 1)
	goto k
n:
	t = 18
	D = base.I64_div_u_s(base.I64_extend_i32_u(n)<<(uint(t)%64), j(378193))
	d = 63
	b = j(v(j(v(D*B)>>(uint(t)%64))*D) >> (uint(t) % 64))
	g = 0
s:
	if d < 0 {
		goto t
	}
	E = 1
	F = g << (uint(E) % 64)
	G = F | E
	h = base.I64_extend_i32_u(d)
	k = g * G * 6
	K = base.B2i32(v(k) < v(j(v(b)>>(uint(h)%64))))
	if v(k) < v(j(v(b)>>(uint(h)%64))) {
		goto u
	}
	H = F
v:
	if v(k) < v(j(v(b)>>(uint(h)%64))) {
		goto w
	}
	I = 0
x:
	d = d + -3
	b = I + b
	g = H
	goto s
o:
	x = c
	goto p
q:
	C = 19
	goto r
t:
	O = base.I64_div_u_s(j(v(g*2064801792)>>18)+-1229455, j(181704))
	y = (base.I32_wrap_i64(O) + 4) & 65528
	if u(l0) < 15361 {
		goto y
	}
	z = 1200
z:
	if u(l0) < 7681 {
		goto A
	}
	o = z
B:
	if u(y) < u(o) {
		goto C
	}
	A = o
D:
	a = A
	goto a
u:
	H = G
	goto v
w:
	I = (k ^ -1) << (uint(h) % 64)
	goto x
y:
	z = 256
	goto z
A:
	o = 192
	goto B
C:
	A = y
	goto D
b:
	return 0
}
func Fn4816(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	b = Fn4815(m, 1, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531554, 631, 928009)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 44, 524332, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = l0
	return b
a:
	return 0
}
func Fn4828(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == 0 {
		goto a
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	e = base.AtomicFence(m)
d:
	f = *I(p.Add(a, v(u(l0))+48))
	Fn3930(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	Fn3734(m, l0, 527599, 39)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
e:
	return
c:
	if 1 < c {
		goto e
	}
	goto d
b:
	return
}
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	if l2 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	}
	if l3 == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l4 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = b
	}
	return b & 1
}
func Fn5456(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1109(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = i(*B(p.Add(a, u(l0))))
	if d&4 != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4796(m, e, 1641)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4796(m, g, 1468)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 531820, 27)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn5483(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520340, 295, 68471)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *I(p.Add(a, base.MemoryEA32(m, u(l0), 140, 144)))
	if f == 0 {
		goto c
	}
	g = Fn5471(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	j = Fn5472(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn5535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e i
	if l1 != 0 {
		goto a
	}
	b = 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if c == b {
		goto c
	}
	Fn3734(m, c, 525528, 427)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+52)) = b
c:
	if l1 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = 0
e:
	return
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	b = d
	goto b
d:
	return
}
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, r, j, k, b, e, s, t, w, d, l, f, x, n i
	var y, z, A, o, q i
	if l0 == 0 {
		goto b
	}
	g = -1
	if g < l2 {
		goto d
	}
	h = g
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto f
	}
	j = -1
g:
	k = h
h:
	b = k + 1
	if j <= b {
		goto b
	}
	e = 0
	if c == e {
		d = e
		goto a
	}
	if b < 0 {
		d = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s <= b {
		d = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+b<<2)), 0, 4)))
	d = w
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = f - x
	if n != 0 {
		o = n
		goto c
	}
	if f != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		k = b
		goto h
	}
	return b
b:
	return -1
d:
	h = l2
	goto e
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = r
	goto g
c:
	q = o
	goto j
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	A = Fn9463(m, y, z, f)
	a = m.M
	o = A
	goto c
}
func Fn5630(m *base.Module, l0 int32) int32 {
	var a, d, e, f, g, b, h, c i
	a = Fn5629(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, a, i(28), 4))), base.Ui32(i(1))))
	if 0 < e {
		c = a
		goto b
	}
	Fn2571(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520594, 478, 95169)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 786691, b, b)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn5811(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, f, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	a = Fn3750(m, l0, 904, 525752, 48)
	d = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 584, 4)))
	if f == 0 {
		goto c
	}
	*I(p.Add(d, v(u(a))+584)) = a + 648
c:
	c = a
a:
	return c
b:
	return 0
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if c&8 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 525066, 562, 313559)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 114, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return 1
a:
	return 0
}
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = i(u(l0+7) >> 3)
	if l1 == 0 {
		if l2 == 0 {
			b = 4
			return a<<1 + i(u(l0+15)>>(uint(b)%32))*5 + b
		}
		return a + 4
	}
	if l2 == 0 {
		return a<<1 + 64
	}
	return a*3 + 44
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l0 == 0 {
		c = b
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(84), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < d) == 0 {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1721(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1
	g = Fn6830(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g
a:
	return c
b:
	return 0
}
func Fn7311(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn2608(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn5714(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3737(m, l0+36, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3737(m, l0+708, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 521300, 163)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b != 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+4))
	Fn5705(m, c, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if e == 0 {
		goto b
	}
	f = Fn7338(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+24))
	j = *I(p.Add(a, v(u(l0))+52))
	m.T0[j].(func(*base.Module, i, i, i))(m, h, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn7339(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, h, j, c, d, k, e i
	b = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == b {
		e = b
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 530645, 138, 484518)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	if j == 2 {
		goto c
	}
	c = 193
d:
	d = 0
	Fn2574(m, 57, c, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
b:
	return e
a:
	return 0
c:
	c = 192
	goto d
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, a, e, f, g, h, j, k, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	a = l1 + 4
	e = l2 + 1
b:
	f = e + -1
	if f == 0 {
		c = b
		goto a
	}
	g = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 4)))
	h = Fn2816(m, l0, g)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		a = a + 8
		e = f
		goto b
	}
	k = *I(p.Add(d, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
	c = k
a:
	return c
c:
	return 0
}
func Fn7931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, g, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(b) < u(l1) {
		d = 0
	} else {
		e = 0
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		c = (f + l0 + -1) & (e - l0)
		g = c - f
		if u(b-l1) < u(g) {
			d = e
		} else {
			*I(p.Add(a, u(l2))) = c
			*I(p.Add(a, u(l3))) = b - g
			d = c
		}
	}
	return d
}
func Fn7942(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	_ = d
	b = m.G0
	a = Fn9036(m, 8)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn7940(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, a, 9707080, 3546)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, j, k, d, e, f, l, n i
	_ = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	h = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	if u(l2) <= u(c) {
		goto d
	}
	Fn15192(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *I(p.Add(a, u(l1)))
	if b < 0 {
		goto e
	}
	d = l1
f:
	e = c - l2
	if u(e) < u(l3) {
		goto g
	}
	f = l3
h:
	l = Fn7950(m, l0, d+l2, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	c = g
	goto c
a:
	return 0
e:
	d = k
	goto f
g:
	f = e
	goto h
}
func Fn8034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j i
	_ = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	m.T0[g].(func(*base.Module, i))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	j = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = j
	return l0
c:
	return 0
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, c, f i
	var d j
	e = m.G0
	a = e - 16
	m.G0 = a
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = d
	*J(p.Add(b, u(a))) = d
	c = Fn7998(m, l0, a, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = 9686332
	m.G0 = a + 16
	return c
}
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, j, c, k, d, l, e, n, o i
	_ = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	k = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = b
c:
	l = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto d
	}
	e = c
e:
	n = Fn8293(m, l0, l1, l2, l3, l4, l5, d, d+e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
b:
	d = j
	goto c
d:
	e = l
	goto e
}
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, j, c, k, d, l, e, n, o i
	_ = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	k = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = b
c:
	l = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto d
	}
	e = c
e:
	n = Fn8304(m, l0, l1, l2, l3, l4, l5, d, d+e<<2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
b:
	d = j
	goto c
d:
	e = l
	goto e
}
func Fn8526(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = base.AtomicLoad32_8u(m, i(0), i(17640492))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640492)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn8527(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640488, 4))) = 17640640
	Fn8949(m, 17640492)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17640488, 4)))
	return g
a:
	return 0
}
func Fn8532(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = base.AtomicLoad32_8u(m, i(0), i(17640508))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640508)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn8533(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640504, 4))) = 17640992
	Fn8949(m, 17640508)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17640504, 4)))
	return g
a:
	return 0
}
func Fn8538(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = base.AtomicLoad32_8u(m, i(0), i(17640524))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640524)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn8539(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640520, 4))) = 17641600
	Fn8949(m, 17640524)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17640520, 4)))
	return g
a:
	return 0
}
func Fn9013(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, e, f, g, h, b, k i
	var l j
	_ = f
	a = m.G0
	c = Fn9012(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	if e != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = a
	f = Fn9042(m, i(l))
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9043(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	goto c
d:
	return 0
}
func Fn9015(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, e, f, g, h, b, k i
	var l j
	_ = f
	a = m.G0
	c = Fn9014(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	if e != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = a
	f = Fn9042(m, i(l))
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9043(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	goto c
d:
	return 0
}
func Fn9025(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, j, l, n, c, d i
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 17642592, 1))))
	if f == e {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 17642593, 1))))
	d = g
b:
	return d & 1
a:
	h = Fn9252(m, 801213)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		l = 0
		n = 1
		*B(p.Add(a, k[5])) = b(n)
		c = base.B2i32(h != l)
		*B(p.Add(a, base.MemoryEA(m, 0, 17642593, 1))) = b(c)
		d = c
		goto b
	}
	return 0
}
func Fn9027(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_, _ = g, j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn9025(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	g = Fn9386(m, c, 9331078, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9376(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	{
		m.ExcTag = u(i(0))
		m.ExcVals[0] = v(u(l0))
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn9270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c i
	if l1 != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		b = Fn9269(m, d, e, l0)
		a = m.M
		if b != 0 {
			c = b
		} else {
			c = l0
		}
		return c
	}
	return l0
}
func Fn9517(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var R, C, j, S, c, T, e, V, W, D, E, X, k, r, l, f i
	var F, Y, Z, G, s, n, g, H, J, o, h, t, K, w, aa, ab i
	var ac, L, N, O, x, y, ad, ae, af, ag, z, A, ah, ai, aj, q i
	var P, ak, Q i
	_, _, _ = W, ac, af
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if R != 0 {
		goto e
	}
	C = 1
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j
	T = 32
	e = l0 + T
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(j), base.Ui32(C)))
	if V == j {
		goto f
	}
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1)), base.Ui32(i(2))))
g:
	D = 0
	E = 2
	Fn9503(m, e, D, E, 1)
	a = m.M
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(D), base.Ui32(E)))
	if X != 0 {
		goto g
	}
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
		o = j
		h = k
		t = base.B2i32(k != 0)
		goto b
	}
	r = C
	l = 0
	f = k
h:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	F = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(F), base.Ui32(i(1))))
	if Y == F {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 12
	Z = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = Z + 1
	s = r
	n = l
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = 0
	J = base.B2i32(g != H)
	if s == H {
		o = n
		h = g
		t = J
		goto b
	}
	if g != 0 {
		r = s
		l = n
		f = g
		goto h
	}
	o = n
	h = g
	t = J
b:
	if t == 0 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if K == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 0
l:
	*I(p.Add(a, v(u(h))+4)) = 0
m:
	*I(p.Add(a, v(u(l0))+20)) = h
n:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = 0
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(w), base.Ui32(aa)))
	if w != ab {
		goto n
	}
	if w != 2 {
		goto o
	}
	ac = Fn9368(m, e, 1)
	a = m.M
o:
	L = *I(p.Add(a, v(u(c))+12))
	if L == 0 {
		goto p
	}
	N = L
q:
	Fn9503(m, c+12, 0, N, 1)
	a = m.M
	O = *I(p.Add(a, v(u(c))+12))
	if O != 0 {
		N = O
		goto q
	}
p:
	if o == 0 {
		goto c
	}
	x = o + 12
r:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ad = 0
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(y), base.Ui32(ad)))
	if y != ae {
		goto r
	}
	if y != 2 {
		goto c
	}
	af = Fn9368(m, x, 1)
	a = m.M
c:
	m.G0 = c + 16
	return 0
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ag == 0 {
		goto d
	}
	z = l0 + 8
s:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(A), base.Ui32(A+1)))
	if A != ah {
		goto s
	}
	ai = 0
	aj = m.G0
	q = aj - 16
	m.G0 = q
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 15, 1))) = b(ai)
	P = 1
t:
	ak = Fn9158(m, z, q+15)
	a = m.M
	if ak != 0 {
		goto a
	}
	Q = P + -1
	if Q == 0 {
		goto a
	}
	P = Q
	goto t
i:
	if l != 0 {
		goto u
	}
	G = f
v:
	s = r + -1
	n = G
	goto j
u:
	G = l
	goto v
k:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto m
d:
	return 0
a:
	m.G0 = q + 16
	goto d
	goto a
}
func Fn9527(m *base.Module) {
	a := m.M
	var h, d, j, e, l, n, o, q, c, f, r, g i
	_, _ = j, l
	h = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	if d != h {
		*I(p.Add(a, k[6])) = d + -1
		return
	}
	j = base.AtomicFence(m)
	e = 0
	*I(p.Add(a, k[7])) = e
	l = base.AtomicFence(m)
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if n == e {
		goto b
	}
	o = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	f = 1
c:
	r = Fn9158(m, 17643168, c+15)
	a = m.M
	if r != 0 {
		goto a
	}
	g = f + -1
	if g == 0 {
		goto a
	}
	f = g
	goto c
b:
	return
a:
	m.G0 = c + 16
	goto b
	goto a
}
func Fn9603(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a i
	var e, f j
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn9591(m, a, l1, l2, l3, l4^j(-9223372036854775807-1))
	b = m.M
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	f = *J(p.Add(b, u(a)))
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	m.G0 = a + c
	return
}
func Fn9606(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b j
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = j(v(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64)) | l2<<(uint(c)%64)
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	}
	*J(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 8))) = a
	*J(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	return
}
func Fn9609(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b j
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | j(v(l1)>>(uint(c)%64))
			b = j(v(l2) >> (uint(c) % 64))
		}
	} else {
		a = j(v(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	}
	*J(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 8))) = a
	*J(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	return
}
func Fn9615(m *base.Module, l0 int32) {
	a := m.M
	var q, r, e, h, f, d, j, c, k, s, l, t, n, w, g, o i
	var x, y, z i
	_ = y
	q = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, 0, 17710432, 4))) = 9722328
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 17710956
	h = e + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == q {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		if d == j {
			g = d
			o = f
		} else {
			c = j + -20
			for {
				k = c + 16
				s = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
				if s != 1 {
				} else {
					l = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
					*B(p.Add(a, u(k))) = b(l)
					t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn9058(m, t)
					a = m.M
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
				}
				if c+-12 != d {
					c = c + -32
					continue
				}
				break
				break
			}
			n = *I(p.Add(a, u(h)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			g = w
			o = n
		}
		*I(p.Add(a, v(u(f))+4)) = d
		x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
		Fn9018(m, g, x-g)
		a = m.M
	}
	y = Fn44761(m, 17710432)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return
	}
	m.G0 = e + 16
	return
}
func Fn9660(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, j, l, n, o, c, q, r, s, t, d, b, e, u i
	var v, w, x i
	_, _, _, _, _ = g, h, t, u, v
	Fn9710(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9544(m, 18367284)
	a = m.M
	h = Fn29198(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn20577(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9632(m)
	a = m.M
	n = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 17702456, 1))))
	if o != 0 {
		goto b
	}
	c = n
c:
	Fn52198(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn16063(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = Fn9564(m, 23987892)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23987936, 4)))
	if d == s {
		goto d
	}
	Fn9058(m, d)
	a = m.M
d:
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987952, 4))) = b
	*I(p.Add(a, k[8])) = b
	*I(p.Add(a, k[9])) = b
	*I(p.Add(a, k[10])) = b
	*I(p.Add(a, k[11])) = b
	*I(p.Add(a, k[12])) = b
	*I(p.Add(a, k[13])) = b
	e = 23987892
	u = Fn9562(m, e)
	a = m.M
	v = Fn9556(m, e)
	a = m.M
	Fn62084(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9259(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	c = 3
	goto c
}
func Fn9714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(504), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	f = Fn9424(m, l2, 497770, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = b + 16
	return 0
}
func Fn9756(m *base.Module, l0 int32) {
	a := m.M
	var q, e, h, f, d, j, c, k, r, l, s, n, t, g, o, w i
	var x, y i
	q = m.G0
	e = q - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9722328
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 524
	h = e + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		if d == j {
			g = d
			o = f
		} else {
			c = j + -20
			for {
				k = c + 16
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
				if r != 1 {
				} else {
					l = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
					*B(p.Add(a, u(k))) = b(l)
					s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn9058(m, s)
					a = m.M
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
				}
				if c+-12 != d {
					c = c + -32
					continue
				}
				break
				break
			}
			n = *I(p.Add(a, u(h)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			g = t
			o = n
		}
		*I(p.Add(a, v(u(f))+4)) = d
		w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
		Fn9018(m, g, w-g)
		a = m.M
	}
	x = Fn44761(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return
	}
	Fn9018(m, x, 536)
	a = m.M
	m.G0 = e + 16
	return
}
func Fn9768(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 8)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn9769(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9706968, 4139)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn9822(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, k, l, c, n, o, q, r, s, t i
	var e, f j
	d = Fn9798(m, 128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	e = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = e
	*I(p.Add(a, u(c))) = 9948728
	n = 8
	*B(p.Add(a, v(u(c))+98)) = b(n)
	*I(p.Add(a, v(u(c))+80)) = 21
	if e < f {
		goto b
	}
	o = i(*B(p.Add(a, v(u(c))+107)))
	if o&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = 22
b:
	q = 1
	*B(p.Add(a, v(u(c))+103)) = b(q)
	r = 13
	*B(p.Add(a, v(u(c))+98)) = b(r)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
	t = i(u(s)>>5) & 1
	*B(p.Add(a, v(u(c))+107)) = b(t)
c:
	return d
a:
	return 0
}
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != l0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
a:
	if b != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if u(c) < 2 {
		goto c
	}
	*I(p.Add(a, u(l1))) = l0
	*I(p.Add(a, v(u(l0))+92)) = c + -1
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn26582(m, d, l0, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
b:
	return 0
d:
	return 0
}
func Fn9925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o i
	var q, r j
	Fn12004(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 4)))
	q = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 4)))
	r = m.T0[n].(func(*base.Module, i) j)(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = q & r
		return
	}
a:
	return
}
func Fn9930(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, b, j, k, l, n, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 1 < u((f+9)&255) {
		e = 0
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if g != 6 {
		b = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	b = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l
a:
	return e
c:
	return 0
}
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, g, h, f, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(a, v(u(l0))+132))
	d = 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+l1<<(uint(d)%32))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+l2<<(uint(d)%32))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, b, g, h, j, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	return base.B2i32(o != 0)
}
func Fn10122(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, k, q, r, c, s, d, l, g, n, t i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		c = Fn10571(m, f, q, r)
		a = m.M
		s = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
		d = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
		*B(p.Add(a, v(u(c))+104)) = b(d)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		l = 1
		*I(p.Add(a, v(u(c))+80)) = l
		*I(p.Add(a, u(c))) = 9758276
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
		*I(p.Add(a, v(u(c))+284)) = -1
		*J(p.Add(a, v(u(c))+276)) = e
		*B(p.Add(a, v(u(c))+272)) = b(d)
		*I(p.Add(a, v(u(c))+268)) = d
		g = 15060140
		*I(p.Add(a, v(u(c))+264)) = g
		*J(p.Add(a, v(u(c))+256)) = e
		*B(p.Add(a, v(u(c))+252)) = b(d)
		*I(p.Add(a, v(u(c))+248)) = d
		*I(p.Add(a, v(u(c))+244)) = g
		*J(p.Add(a, v(u(c))+236)) = e
		*J(p.Add(a, v(u(c))+228)) = 12884901889
		*I(p.Add(a, v(u(c))+224)) = g
		*I(p.Add(a, v(u(c))+220)) = d
		*B(p.Add(a, v(u(c))+216)) = b(l)
		n = *I(p.Add(a, v(u(c))+116))
		*I(p.Add(a, v(u(c))+168)) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
		*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
		*I(p.Add(a, v(u(c))+172)) = n + 4
		*I(p.Add(a, u(c))) = 9742324
		*I(p.Add(a, v(u(c))+136)) = 0
		t = *I(p.Add(a, v(u(l0))+84))
		*I(p.Add(a, v(u(c))+84)) = t
	}
	return f
}
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))))
	if e != 0 {
		d = 0
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+176))
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+176)) = l2
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 98, 1))))
	g = base.B2i32(u(c) < 19) & i(base.Ui32(i(414848))>>(uint(c)%32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 305, 1))) = b(g)
	return 0
a:
	return d
b:
	h = Fn10135(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = h
		goto a
	}
	return 0
}
func Fn10515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, d, h, e, j, k, l, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	h = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = d + 1
	n = *I(p.Add(a, v(u(l0))+8))
	if u(f) < u(n) {
		b = b + 4
		d = f
		goto b
	}
a:
	return
c:
	return
}
func Fn10614(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g i
	d = m.G0
	c = Fn52206(m, 12, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
			*I(p.Add(a, u(c))) = 9755492
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(g)
		}
		return c
	}
}
func Fn10693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, b, d, e, f i
	a = i(u(l1)>>8) & 255
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if a == b {
		d = l1 & 255
		e = i(*B(p.Add(c, v(u(l0))+145)))
		f = base.B2i32(u(e) < u(d)) - base.B2i32(u(d) < u(e))
	} else {
		f = base.B2i32(u(b) < u(a)) - base.B2i32(u(a) < u(b))
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	return 1
}
func Fn10755(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.M
	var e, a, f, g, h, c i
	var j d
	e = m.G0
	a = e - 16
	m.G0 = a
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l1
	f = Fn10754(m, l0, a+8, d(3.4028234663852886e+38))
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *D(p.Add(b, v(u(a))+8))
	*F(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4))) = base.F32_demote_f64(j)
	m.G0 = a + 16
	if f != 0 {
		c = 3
	} else {
		c = 0
	}
	return c
}
func Fn10767(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.M
	var e, a, f, g, h, c i
	var j d
	e = m.G0
	a = e - 16
	m.G0 = a
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l1
	f = Fn10754(m, l0, a+8, d(1.7976931348623157e+308))
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *D(p.Add(b, v(u(a))+8))
	*D(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 8))) = j
	m.G0 = a + 16
	if f != 0 {
		c = 3
	} else {
		c = 0
	}
	return c
}
func Fn10862(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, c, e, g, h, j, k i
	_ = g
	if base.F64_lt(l1, d(0)) != 0 {
		goto a
	}
	if base.F64_gt(l1, d(2155)) == 0 {
		goto b
	}
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(c)
	e = 1
	g = Fn10626(m, l0, e, 1264, e, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return 3
b:
	j = Fn10863(m, l0, base.I64_trunc_sat_f64_s(l1), l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn11039(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var c, d, e, f, g, h, b j
	switch l1 + -1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
		b = 0
	case 7:
		goto e
	}
f:
	return b
e:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = h
	goto f
d:
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))))
	return g
c:
	e = j(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	f = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	return e | f<<16
b:
	d = j(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	return d
a:
	c = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	return c
}
func Fn11072(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, f, a, g, h, k, l, d i
	var n j
	e = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 15, 1))) = b(e)
	n = Fn10641(m, l0, l1, 1, a+15)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn11071(m, l0, n, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(c, v(u(a))+15)))
	m.G0 = a + 16
	if l != 0 {
		goto b
	}
	d = h
c:
	return d
a:
	return 0
b:
	d = 3
	goto c
}
func Fn11089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var d, a, e, f i
	d = 0
	a = Fn10623(m, l0, l1, l2, l3, l4, l5, l6)
	c = m.M
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 156, 4))) = i(u(l2) >> 3)
	*I(p.Add(c, v(u(a))+152)) = l2 & 7
	*B(p.Add(c, v(u(a))+148)) = b(d)
	*I(p.Add(c, v(u(a))+144)) = d
	*I(p.Add(c, u(a))) = 9769000
	e = *I(p.Add(c, v(u(a))+100))
	*I(p.Add(c, v(u(a))+100)) = e | 32
	if l3 != 0 {
	} else {
		*B(p.Add(c, v(u(a))+106)) = b(d)
	}
	*I(p.Add(c, u(a))) = 9769400
	*I(p.Add(c, v(u(a))+152)) = 0
	*I(p.Add(c, v(u(a))+156)) = i(u(l2+7) >> 3)
	f = *I(p.Add(c, v(u(a))+100))
	*I(p.Add(c, v(u(a))+100)) = f | 32
	return a
}
func Fn11097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, o, c, e, f, d, q, g, r i
	var k, l j
	n = l3
	o = l4
	if l6 == 31 {
		c = 6
	} else {
		c = l6
	}
	if c != 0 {
		e = c + 11
	} else {
		e = 10
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = k
	f = 0
	*H(p.Add(a, v(u(l0))+16)) = h(f)
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = f
	base.MemoryFill(m, l0+56, i(0), i(40))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = d
	q = 1
	*B(p.Add(a, v(u(l0))+136)) = b(q)
	*J(p.Add(a, v(u(l0))+128)) = 0
	l = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = l
	*J(p.Add(a, v(u(l0))+112)) = l
	*H(p.Add(a, v(u(l0))+108)) = h(d)
	*B(p.Add(a, v(u(l0))+107)) = b(o)
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	*I(p.Add(a, v(u(l0))+100)) = d
	*I(p.Add(a, v(u(l0))+96)) = e
	if l2 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	g = 0
	*H(p.Add(a, v(u(l0))+104)) = h(g)
	*I(p.Add(a, v(u(l0))+48)) = g
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 9777268
	r = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = r | 128
	return l0
}
func Fn11098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, o, c, e, f, d, q, g, r i
	var k, l j
	n = l3
	o = l4
	if l6 == 31 {
		c = 6
	} else {
		c = l6
	}
	if c != 0 {
		e = c + 20
	} else {
		e = 19
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = k
	f = 0
	*H(p.Add(a, v(u(l0))+16)) = h(f)
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = f
	base.MemoryFill(m, l0+56, i(0), i(40))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = d
	q = 1
	*B(p.Add(a, v(u(l0))+136)) = b(q)
	*J(p.Add(a, v(u(l0))+128)) = 0
	l = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = l
	*J(p.Add(a, v(u(l0))+112)) = l
	*H(p.Add(a, v(u(l0))+108)) = h(d)
	*B(p.Add(a, v(u(l0))+107)) = b(o)
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	*I(p.Add(a, v(u(l0))+100)) = d
	*I(p.Add(a, v(u(l0))+96)) = e
	if l2 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	g = 0
	*H(p.Add(a, v(u(l0))+104)) = h(g)
	*I(p.Add(a, v(u(l0))+48)) = g
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 9777688
	r = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = r | 128
	return l0
}
func Fn11441(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, l, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b == 0 {
	} else {
		base.MemoryFill(m, e, i(0), b)
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j != 0 {
		d = 0
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1688, 1))))
		if l != 0 {
			c = 0
		} else {
			c = 6
		}
		d = c
	}
	return d
}
func Fn11518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	b = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if b != 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
		if f&255 != 11 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
			if g == 2 {
			} else {
				*I(p.Add(a, v(u(l1))+32)) = 2
				*I(p.Add(a, v(u(l1))+8)) = 0
				*J(p.Add(a, u(l1))) = 0
			}
		}
	}
	return b
}
func Fn11585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, j, e, k, l, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	d = 1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f == d {
		g = Fn12001(m, l0, l1, l2)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if g != 0 {
			c = d
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
			if j != 0 {
				c = 0
			} else {
				e = 0
				k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1024, 4)))
				*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1040, 1))) = b(e)
				c = e
			}
		}
		return c
	}
	return 0
}
func Fn11645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, h, j i
	d = 1
	e = Fn12006(m, l0, l1, 0, d, d, 12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
	} else {
		g = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(g)
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
		if 19 < u(c) {
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9823864, 1))))
			*B(p.Add(a, v(u(l0))+160)) = b(h)
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 9823784, 4)))
			*I(p.Add(a, v(u(l0))+80)) = j
		}
	}
	return e
}
func Fn11969(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f i
	var g j
	d = m.G0
	c = 16
	b = Fn52206(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
			*I(p.Add(a, u(b))) = 9823668
			g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
		}
		return b
	}
}
func Fn12027(m *base.Module, l0 int32) {
	a := m.M
	var q, g, c, h, r, s, e, d, j, f, t, l, w, n, o, x i
	var y, z i
	_ = x
	q = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	c = 3020
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1756, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	e = h
	d = -40
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 4)))
	if c < f {
		goto a
	}
	if j+f <= c {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	l = 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+(c-f)<<(uint(l)%32)+e<<(uint(l)%32))), 0, 4)))
	o = w
c:
	x = Fn24115(m, g, c, h, 1, o, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(z)
	return
e:
	o = 433701
	goto c
a:
	n = d + 4
	if n != 0 {
		e = j + e
		d = n
		goto b
	}
	goto e
d:
	return
}
func Fn12039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e i
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + 8
	Fn12948(m, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9058(m, c)
	a = m.M
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn12165(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, c, k, l, n, o, q, r i
	var e, f d
	var g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	e = m.T0[l].(func(*base.Module, i) d)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	f = d(0)
	if base.F64_lt(e, f) != 0 {
		g = -1
	} else {
		g = base.I64_extend_i32_u(base.F64_gt(e, f))
	}
	return g
}
func Fn12192(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, k, d, l, e i
	var n, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	d = m.T0[k].(func(*base.Module, i, i) i)(m, c, l0+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if d != 0 {
		n = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))))
		e = 0
		f = n
	} else {
		e = 1
		f = 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return f
}
func Fn12212(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, j, k, l, f, n, w, d, o, x, e, y, z, g i
	var q, h, A, C, D, r i
	s = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if j == 0 {
		goto a
	}
	k = 0
	l = j
	f = k
	n = k
c:
	w = *I(p.Add(a, v(u(c))+4))
	d = w + f
	o = d + 16
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if x != 1 {
		g = l
		goto d
	}
	e = 0
	*B(p.Add(a, u(o))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = e
	*I(p.Add(a, u(d))) = e
	z = *I(p.Add(a, v(u(c))+8))
	g = z
d:
	q = n + 1
	if u(q) < u(g) {
		l = g
		f = f + 20
		n = q
		goto c
	}
a:
	h = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn27368(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 70, 1))) = b(r)
	*I(p.Add(a, u(h))) = r
b:
	return l0
e:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn12222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, j, b, k, l, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	c = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != c {
		goto a
	}
	f = Fn12001(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = c
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	k = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1040, 2))) = h(k)
	l = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+52)) = l | 8
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn12236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, e, j, c, k, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f != 1 {
		d = 0
		goto a
	}
	g = Fn12001(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = 1
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 1))) = b(e)
	k = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = k | 32
	d = e
a:
	return d
b:
	return 0
}
func Fn12240(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+8))
					l = *I(p.Add(a, v(u(b))+16))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				Fn9058(m, b)
				a = m.M
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn12354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, e, j, c, k, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f != 1 {
		d = 0
		goto a
	}
	g = Fn12001(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = 1
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 1))) = b(e)
	k = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = k | 32
	d = e
a:
	return d
b:
	return 0
}
func Fn12380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, e, j, c, k, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f != 1 {
		d = 0
		goto a
	}
	g = Fn12001(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = 1
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 1))) = b(e)
	k = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = k | 32
	d = e
a:
	return d
b:
	return 0
}
func Fn12960(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 8)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn12961(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9707020, 4139)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn12964(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn13042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, k, f, l, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	f = m.T0[k].(func(*base.Module, i, i) i)(m, e, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 24
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn13155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, y, o, d, h, z, k, q, A j
	var C, D, r, s, e, f, g, E, l, t, w, x, F, G i
	_ = F
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	C = i(*B(p.Add(a, v(u(l0))+107)))
	if C != 1 {
		n = 63
		y = j(v(c) >> (uint(n) % 64))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(y)
		o = c >> (uint(n) % 64)
		d = c ^ o - o
	} else {
		D = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(D)
		d = c
	}
	if base.B2i32(d == 0) == 0 {
		r = 0
		h = d
		for {
			s = r + 1
			z = base.I64_div_u_s(h, j(1000000000))
			if 999999999 < v(h) {
				r = s
				h = z
				continue
			}
			break
			break
		}
		e = s
	} else {
		e = 1
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	f = *I(p.Add(a, v(u(l1))+8))
	if e < f {
		g = e
	} else {
		g = f
	}
	*I(p.Add(a, u(l1))) = g * 9
	if f == 0 {
	} else {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		k = d
		l = g<<2 + E + -4
		t = g
		for {
			q = base.I64_div_u_s(k, j(1000000000))
			A = q*3294967296 + k
			*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = u(A)
			w = t + -1
			if w != 0 {
				k = q
				l = l + -4
				t = w
				continue
			}
			break
			break
		}
	}
	if f < e {
		x = 2
	} else {
		x = 0
	}
	F = Fn28811(m, l1, 30, x)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	return l1
}
func Fn13224(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, c, h, j, k, l, n, e, f, o, q i
	var r d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 4)))
	r = m.T0[j].(func(*base.Module, i) d)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return d(0)
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 212, 1))))
	q = e | o
	*B(p.Add(a, v(u(f))+212)) = b(q)
	return r
}
func Fn13226(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, l, n, d, e, o, q i
	var r j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	r = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return r
}
func Fn13228(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, l, n, d, e, o, q i
	var r j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4)))
	r = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return r
}
func Fn13230(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, l, n, d, e, o, q i
	var r j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4)))
	r = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return r
}
func Fn13232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return j
}
func Fn13236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return j
}
func Fn13238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return j
}
func Fn13359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))))
	if e != 1 {
		goto a
	}
	f = Fn13798(m, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
a:
	h = *I(p.Add(a, v(u(l0))+160))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = Fn13080(m, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+160))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
		*B(p.Add(a, v(u(l0))+106)) = b(q)
		return k
	}
b:
	return 0
}
func Fn13460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, l, n, o, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 23 {
		c = 0
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, b, h, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = base.B2i32(n == 0)
b:
	return c
a:
	return 0
}
func Fn13510(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d == 0 {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
		if g != 1 {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
			c = k
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
			c = h
		}
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		c = base.B2i32(e&f != 0)
	}
	return c & 1
}
func Fn13591(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, c, g, h, k, l i
	var d, b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if e != 0 {
		b = 4611686018427387904
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	d = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+111)))
	b = base.I64_extend_i32_u(l&16) << 59
a:
	return b
b:
	return 0
}
func Fn13594(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, j, k, d, l, n, o, q i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = i(*B(p.Add(a, v(u(l0))+111)))
	d = k & 16
	*B(p.Add(a, v(u(l0))+111)) = b(d)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 111, 1))))
	q = o | d
	*B(p.Add(a, v(u(l0))+111)) = b(q)
	return
b:
	return
}
func Fn13737(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6340, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+c<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn13738(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6340, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+c<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn13906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, f, g, d, h, j, k i
	_ = j
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	d = g & c
	if d != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = Fn12335(m, h, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return base.B2i32(d != 0)
b:
	return 0
}
func Fn13923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c i
	_ = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l1
	d = Fn13965(m, l0, (l3-l2)>>2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if d != 0 {
		goto b
	}
	b = l2
c:
	f = Fn13954(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b + 4
	if c != l3 {
		b = c
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn14249(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g j
	var h, c, k, l, n i
	d = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = k
	*I(p.Add(a, v(u(l0))+76)) = c
	e = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, v(u(l0))+32)) = b(n)
		f = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = e - d + f
		g = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = g + 1
		return 0
	}
a:
	return 0
}
func Fn14262(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h j
	var k, f, c, d, e, l i
	g = Fn7923(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if f != 1 {
		e = -1
		goto a
	}
	c = 0
	*B(p.Add(a, v(u(l0))+68)) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if d == c {
		e = c
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = h + 1
	e = c
a:
	Fn13975(m, l0+8, g, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return e
	}
b:
	return 0
}
func Fn14279(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g j
	var h, k, l, n i
	d = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	e = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = e - d
	if k != 1 {
		goto b
	}
	n = 0
	*B(p.Add(a, v(u(l0))+32)) = b(n)
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, v(u(l0))+40)) = f + c
c:
	return -1
a:
	return 0
b:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, v(u(l0))+48)) = g + c
	goto c
}
func Fn14593(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn14619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c i
	_ = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l1
	d = Fn13969(m, l0, (l3-l2)>>2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if d != 0 {
		goto b
	}
	b = l2
c:
	f = Fn13967(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b + 4
	if c != l3 {
		b = c
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn14785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	var k j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = e
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8))) = k
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 4))) = g
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 177, 1))) = b(c)
	h = i(u(l4)>>3) & 1
	*B(p.Add(a, v(u(l0))+176)) = b(h)
	return c
}
func Fn14823(m *base.Module, l0 int32) {
	a := m.M
	var b, e, d, c, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = e + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = d
	*I(p.Add(a, v(u(b))+340)) = d
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if f&1 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn14829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4)))
	if d == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, f, g, l2+13)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l2))+4))
	if k == 0 {
		return 1
	}
a:
	return 0
c:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(l)
	goto a
b:
	return 0
}
func Fn15057(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, j, l i
	_, _, _ = g, h, j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if e != 1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		if b == 0 {
		} else {
			c = *I(p.Add(a, u(l0)))
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4260, 4)))
			if b == f {
			} else {
				d = c + 3240
				g = Fn9546(m, d)
				a = m.M
				*I(p.Add(a, v(u(c))+v(k[16]))) = b
				h = Fn9550(m, d)
				a = m.M
			}
		}
	}
	j = Fn15630(m, l0+44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return l0
}
func Fn15083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, d i
	var e, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if b != 0 {
		f = Fn9478(m, b)
		a = m.M
		e = base.I64_extend_i32_u(f) << 32
	} else {
		e = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = e | base.I64_extend_i32_u(b)
	g = j(*U(p.Add(a, v(u(l1))+4)))
	c = *I(p.Add(a, u(l1)))
	if c != 0 {
		d = c
	} else {
		d = 9359917
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g<<32 | base.I64_extend_i32_u(d)
	return
}
func Fn15104(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+15)&-16
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn15118(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, k, l, n, o, q, e, g, d, h, b, j, r, s, t i
	var w, x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15122(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15122(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			q = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if g == 0 {
			b = e
		} else {
			d = g
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				if h != 0 {
					d = h
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
		}
		j = *I(p.Add(a, u(l0)))
		if b == 0 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15122(m, j, r)
			a = m.M
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15122(m, j, s)
			a = m.M
			t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < t {
			} else {
				w = *I(p.Add(a, v(u(b))+16))
				x = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, w, x&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
	}
	return l0
}
func Fn15184(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn15338(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15342(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn15369(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9018(m, a, 24)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15431(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn15432(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9962672, 8680)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn15469(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 40)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn15470(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9964132, 8681)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn15627(m *base.Module) {
	var a, b, c, d, e, f, g, h i
	_, _, _, _ = a, c, e, g
	a = Fn9646(m, 17821784, 827604)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn9255(m, 8776, 0, 1024)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9646(m, 17821796, 859347)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 8777, 0, 1024)
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn15632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	if l1 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l1)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	Fn9018(m, l1, 16)
	a = m.M
a:
	return
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn15696(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, h, f, g, j, b, k, l, n, o, q, r, s, t, w i
	var c, x, y, z, A, B, C, D, E, F i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		h = Fn15674(m, e)
		a = m.M
		Fn9018(m, h, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		j = Fn15674(m, g)
		a = m.M
		Fn9018(m, j, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(b))+24))
		n = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+12))
		r = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(b)))
		w = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 4
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+24))
		z = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+12))
		C = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, u(c)))
		F = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	return l0
}
func Fn15729(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < g {
		goto c
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, h, j&2147483647)
	a = m.M
c:
	return
b:
	return
}
func Fn15730(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9018(m, a, 24)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15783(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn15787(m, b+8)
				a = m.M
				Fn9058(m, b)
				a = m.M
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn15800(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, d, e, f, j, c, k, t, l, n, o, q, w, x, y, z i
	var b, g, h, r i
	if l1 == l0 {
		r = l0
	} else {
		s = base.I32_div_s(l1-l0, i(60))
		d = l0
		e = s
		for {
			f = i(u(e) >> 1)
			j = 60
			c = d + f*j
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
			if t == 0 {
				if k == 0 {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
					b = base.B2i32(u(z) < u(y))
				} else {
					b = 0
				}
			} else {
				if k != 0 {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					if l == n {
						o = *I(p.Add(a, v(u(l2))+12))
						q = *I(p.Add(a, v(u(c))+12))
						if o == q {
							w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
							x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
							b = base.B2i32(u(x) < u(w))
						} else {
							b = base.B2i32(q < o)
						}
					} else {
						b = base.B2i32(l < n)
					}
				} else {
					b = 1
				}
			}
			if b != 0 {
				g = d
			} else {
				g = c + j
			}
			if b != 0 {
				h = f
			} else {
				h = e + (f ^ -1)
			}
			if h != 0 {
				d = g
				e = h
				continue
			}
			break
			break
		}
		r = g
	}
	return r
}
func Fn15871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, d, e, f, j, c, k, t, l, n, o, q, w, x, y, z i
	var b, g, h, r i
	if l1 == l0 {
		r = l0
	} else {
		s = base.I32_div_s(l1-l0, i(36))
		d = l0
		e = s
		for {
			f = i(u(e) >> 1)
			j = 36
			c = d + f*j
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
			if t == 0 {
				if k == 0 {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
					b = base.B2i32(u(z) < u(y))
				} else {
					b = 0
				}
			} else {
				if k != 0 {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					if l == n {
						o = *I(p.Add(a, v(u(l2))+12))
						q = *I(p.Add(a, v(u(c))+12))
						if o == q {
							w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
							x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
							b = base.B2i32(u(x) < u(w))
						} else {
							b = base.B2i32(q < o)
						}
					} else {
						b = base.B2i32(l < n)
					}
				} else {
					b = 1
				}
			}
			if b != 0 {
				g = d
			} else {
				g = c + j
			}
			if b != 0 {
				h = f
			} else {
				h = e + (f ^ -1)
			}
			if h != 0 {
				d = g
				e = h
				continue
			}
			break
			break
		}
		r = g
	}
	return r
}
func Fn15939(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+8))
					l = *I(p.Add(a, v(u(b))+16))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				Fn9018(m, b, 20)
				a = m.M
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
		e = 0
		*I(p.Add(a, v(u(l0))+8)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn15946(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn16013(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn16038(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn16028(m, c+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn16028(m, c+944)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+40))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+40)) = 0
	return
a:
	return
}
func Fn16083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, f, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	f = m.T0[j].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 4
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn16087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, f, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	f = m.T0[j].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 4
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn16088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, f, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	f = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, e, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 4
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn16123(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f i
	var g j
	d = m.G0
	c = 16
	b = Fn52206(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
			*I(p.Add(a, u(b))) = 9971128
			g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
		}
		return b
	}
}
func Fn16302(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d, e, f i
	if l0 == 0 {
	} else {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9018(m, a, 84)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn16366(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, f, b, c, l, g, n, d, h, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if e != f {
		goto a
	}
	j = 0
b:
	return j
a:
	b = 0
	c = e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = Fn16375(m, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if u(b) < u(g) {
		goto e
	}
	d = b
f:
	h = *I(p.Add(a, u(c)))
	if h != f {
		b = d
		c = h
		goto c
	}
	j = d
	goto b
d:
	return 0
e:
	d = g
	goto f
}
func Fn16461(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if h != 1 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+16))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	m.T0[k].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return c
a:
	return 0
}
func Fn16587(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn16664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn11999(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	return a
}
func Fn16673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != l0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 0
b:
	d = 0
	if c != 0 {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e != f {
		b = d
		goto a
	}
	g = Fn17252(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		b = 1
		goto a
	}
	*I(p.Add(a, u(l1))) = l0
	b = 0
a:
	return b
c:
	return 0
}
func Fn16726(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, g, b, h, j, k, l, n, c, o, q, r i
	var s, t d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if e != 1 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	s = m.T0[j].(func(*base.Module, i) d)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return s
a:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	t = m.T0[q].(func(*base.Module, i) d)(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return t
	}
b:
	return d(0)
}
func Fn16794(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, b, h, k, l, n, o i
	var d, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 105, 1))))
	if h != 1 {
		goto a
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 244, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		e = d
		goto c
	}
a:
	e = d + 1
c:
	*J(p.Add(a, u(c))) = e
	return
b:
	return
}
func Fn16799(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, k, c, e i
	var l, n d
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if g != 4 {
		k = *I(p.Add(a, v(u(l0))+116))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		e = base.B2i32(f == 0)
		*B(p.Add(a, v(u(l0))+106)) = b(e)
		if e == 0 {
			return base.F64_div(n, base.F64_convert_i64_s(f))
		}
		return d(0)
	}
	l = Fn13007(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	return l
}
func Fn16813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, j, b, k, l, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	c = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != c {
		goto a
	}
	f = Fn16659(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = c
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	k = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1040, 2))) = h(k)
	l = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+52)) = l | 8
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn16984(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, c, h, k, l, n, o, q, d i
	var r, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	r = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, v(u(l0))+216))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		e = 0
	} else {
		e = r
	}
	return e
}
func Fn16985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, j, k, l, n, o, q, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, v(u(l0))+216))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		e = 0
	} else {
		e = k
	}
	return e
}
func Fn16986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, j, k, l, n, o, q, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 152, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, v(u(l0))+216))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		e = 0
	} else {
		e = k
	}
	return e
}
func Fn17510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, d, e i
	c = Fn12006(m, l0, l1, 0, -1, 1, 245)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 16044356
		g = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(g)
		h = *I(p.Add(a, base.MemoryEA(m, 88, 16044356, 4)))
		d = h << 24
		*I(p.Add(a, v(u(l0))+80)) = d
		if d != 0 {
			e = -5
		} else {
			e = 15
		}
		*B(p.Add(a, v(u(l0))+98)) = b(e)
	}
	return c
}
func Fn17576(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, g i
	var h d
	e = m.G0
	c = 16
	b = Fn52206(m, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = e
		Fn8954(m)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
			*I(p.Add(a, u(b))) = 10035608
			h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
		}
		return b
	}
}
func Fn17630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l1 != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	b = 0
b:
	*I(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b + l1
	*I(p.Add(a, v(u(l0))+12)) = b + (d - c)
	return
a:
	e = Fn9061(m, c, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		b = e
		goto b
	}
	return
}
func Fn17735(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e j
	var b, c, f, g, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l1) <= v(e) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = base.I32_wrap_i64(l1) * 24
	if c != 0 {
		goto b
	}
	Fn9058(m, b)
	a = m.M
	d = 0
c:
	*J(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+16)) = d
a:
	return l0
b:
	f = Fn9061(m, b, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = f
		goto c
	}
	return 0
}
func Fn17739(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 17)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17745(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 14)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17751(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 15)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17769(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 6)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17770(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 11)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17778(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 7)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17779(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 8)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17785(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038136
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn17798(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17799(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		Fn9018(m, b, d-b)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+16))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+20)) = c
		e = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return
}
func Fn17802(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 16)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, l, s, f, t, w, x, n, y, o, q, e, g, z, h i
	var A, r i
	var k, C, D, E, F j
	if l1 == l2 {
	} else {
		d = l3
		c = l1
		for {
			k = 0
			C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = C
			l = 8
			D = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = D
			*J(p.Add(a, v(u(d))+16)) = k
			s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
			*I(p.Add(a, v(u(d))+24)) = s
			E = *J(p.Add(a, v(u(c))+16))
			*J(p.Add(a, v(u(d))+16)) = E
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = k
			f = 0
			*I(p.Add(a, v(u(c))+24)) = f
			*J(p.Add(a, v(u(c))+16)) = k
			t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
			*I(p.Add(a, v(u(d))+28)) = t
			w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
			*I(p.Add(a, v(u(d))+32)) = w
			x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
			*I(p.Add(a, v(u(d))+36)) = x
			*I(p.Add(a, v(u(c))+28)) = f
			*I(p.Add(a, v(u(c))+32)) = f
			*I(p.Add(a, v(u(c))+36)) = f
			F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = F
			n = 48
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))) = b(y)
			o = 52
			q = c + o
			if q != l2 {
				d = d + o
				c = q
				continue
			}
			break
			break
		}
		e = l1
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
			if g == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = g
				z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
				Fn9018(m, g, z-g)
				a = m.M
			}
			h = *I(p.Add(a, v(u(e))+16))
			if h == 0 {
			} else {
				*I(p.Add(a, v(u(e))+20)) = h
				A = *I(p.Add(a, v(u(e))+24))
				Fn9018(m, h, A-h)
				a = m.M
			}
			r = e + 52
			if r != l2 {
				e = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn17818(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn17824(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 3)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17828(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 5)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17832(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 4)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17834(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038384
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn17837(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038476
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn17839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == d {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if e != f {
		goto a
	}
	*I(p.Add(a, u(l1))) = -995
	*I(p.Add(a, v(u(l1))+8)) = b + 1
	g = *I(p.Add(a, v(u(l0))+4))
	c = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = c
	return
a:
	*I(p.Add(a, u(l1))) = -993
	c = 0
	goto b
}
func Fn17841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == d {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e != f {
		goto a
	}
	*I(p.Add(a, u(l1))) = -995
	*I(p.Add(a, v(u(l1))+8)) = b + 1
	g = *I(p.Add(a, v(u(l0))+4))
	c = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = c
	return
a:
	*I(p.Add(a, u(l1))) = -993
	c = 0
	goto b
}
func Fn17842(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038632
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn17845(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038720
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn17868(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 1)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17871(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 2)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17875(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 12)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8584(m, a, 9)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9695912, 3900)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn17879(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+1)&-2
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn18090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	if 7 < d-c {
		b = c
		goto a
	}
	Fn18082(m, l0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	b = f
a:
	*I(p.Add(a, v(u(l0))+12)) = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = (base.I64_extend_i32_u(l1) ^ -3750763034362895579) * 1099511628211
	return 1
b:
	return 0
}
func Fn18101(m *base.Module, l0 int32) {
	a := m.M
	var q, r, s, f, g, h, t, b, c, w, d, x, y, j, e, k i
	var l, z, A, n, o, B, C i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, v(u(l0))+16))
	f = r + s + -1
	g = 78
	h = base.I32_div_u_s(f, g)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(q+h<<2)), 0, 4)))
	b = t + (f-h*g)*52
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = c
		w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
		Fn9018(m, c, w-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+16))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+20)) = d
		x = *I(p.Add(a, v(u(b))+24))
		Fn9018(m, d, x-d)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+20))
	j = -1
	*I(p.Add(a, v(u(l0))+20)) = y + j
	e = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if e == k {
		l = 0
	} else {
		l = (e-k)>>2*78 + j
	}
	z = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, v(u(l0))+16))
	n = l - (z + A)
	if base.B2i32(u(n) < 156)&(1|base.B2i32(u(n) < 78)) != 0 {
	} else {
		o = -4
		B = *I(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 4)))
		Fn9018(m, B, 4056)
		a = m.M
		C = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = C + o
	}
	return
}
func Fn18109(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn18114(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn18217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, e, j, c, k, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f != 1 {
		d = 0
		goto a
	}
	g = Fn12001(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = 1
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 1))) = b(e)
	k = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = k | 32
	d = e
a:
	return d
b:
	return 0
}
func Fn18258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, d, k, l, n, e, o, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	d = m.T0[j].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		f = 0
	} else {
		o = *I(p.Add(a, v(u(l0))+44))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
		f = d
	}
	return f
}
func Fn18294(m *base.Module, l0 int32) int64 {
	a := m.M
	var bd, ah, be, bf, D, bg, bh, bi, n, w, E, F, G, H, J, bj i
	var bk, K, ai, L, N, o, x, y, O, aj, z, A, ak, al, am, an i
	var ao, ap, g, bl, aq, q, r, bm, bn, ar, bo, bp, as, bq, br, at i
	var bs, bt, au, bu, h, j, av, aw, ax, ay, az, s, t, bv, P, bw i
	var Q, bx, R, by, S, bz, T, aA, aB, l, aC, aD, aE, aF, aG, bA i
	var U, aH, bB, aI, aJ, bC, V, aK, bD, aL, aM, bE, W, aN, bF, aO i
	var aP, bG, X, aQ, bH, aR, aS, bI, aT, Y, bJ, aU, aV, Z, C, aa i
	var c, aW, ab, bK, f, d, bL, e, aX, bM, bN, aY, bO, bP, aZ, bQ i
	var bR, a0, bS, bT, a1, bU, bV, a2, bW, bX, a3, a4, bY, bZ, a5, a6 i
	var ac, a7, ad, ae, af, a8, ag, b0, b1, a9, ba, bb, bc i
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 144, 4)))
	D = m.T0[bf].(func(*base.Module, i, i) i)(m, ah, l0+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if D == 0 {
		bh = 1
		*B(p.Add(a, v(u(l0))+106)) = b(bh)
		return 0
	}
	bi = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bi)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if n != 0 {
		goto c
	}
	bc = 0
d:
	return base.I64_extend_i32_u(bc)
b:
	return 0
c:
	E = -1
	if u(w) < 23 {
		Z = n
		C = w
		aa = E
		goto e
	}
	if n&3 != 0 {
		goto f
	}
	o = n
	x = E
	y = w
a:
	O = base.I32_div_u_s(y, i(20))
	aj = O + -1
	if aj != 0 {
		goto g
	}
	z = 0
	l = o
	aC = x
	aD = z
	aE = z
	aF = z
	aG = z
h:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = bA ^ aC
	aH = 4
i:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(U&255<<2)), 14736624, 4)))
	aI = bB ^ i(u(U)>>8)
	aJ = aH + -1
	if aJ != 0 {
		U = aI
		aH = aJ
		goto i
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	V = aE ^ bC ^ aI
	aK = 4
j:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(V&255<<2)), 14736624, 4)))
	aL = bD ^ i(u(V)>>8)
	aM = aK + -1
	if aM != 0 {
		V = aL
		aK = aM
		goto j
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	W = aD ^ bE ^ aL
	aN = 4
k:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(W&255<<2)), 14736624, 4)))
	aO = bF ^ i(u(W)>>8)
	aP = aN + -1
	if aP != 0 {
		W = aO
		aN = aP
		goto k
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	X = aF ^ bG ^ aO
	aQ = 4
l:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(X&255<<2)), 14736624, 4)))
	aR = bH ^ i(u(X)>>8)
	aS = aQ + -1
	if aS != 0 {
		X = aR
		aQ = aS
		goto l
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aT = 4
	Y = aG ^ bI ^ aR
m:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y&255<<2)), 14736624, 4)))
	aU = bJ ^ i(u(Y)>>8)
	aV = aT + -1
	if aV != 0 {
		aT = aV
		Y = aU
		goto m
	}
	Z = l + 20
	C = O*-20 + y
	aa = aU
e:
	if u(C) < 8 {
		a7 = Z
		ad = C
		ae = aa
		goto n
	}
	c = Z
	aW = C
	ab = aa
o:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = 255
	d = 2
	bL = *I(p.Add(a, base.MemoryEA(m, v(u((bK^ab)&f<<(uint(d)%32))), 14736624, 4)))
	e = 8
	aX = bL ^ i(u(ab)>>(uint(e)%32))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u((bM^aX)&f<<(uint(d)%32))), 14736624, 4)))
	aY = i(u(aX)>>(uint(e)%32)) ^ bN
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u((bO^aY)&f<<(uint(d)%32))), 14736624, 4)))
	aZ = i(u(aY)>>(uint(e)%32)) ^ bP
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u((bQ^aZ)&f<<(uint(d)%32))), 14736624, 4)))
	a0 = i(u(aZ)>>(uint(e)%32)) ^ bR
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u((bS^a0)&f<<(uint(d)%32))), 14736624, 4)))
	a1 = i(u(a0)>>(uint(e)%32)) ^ bT
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u((bU^a1)&f<<(uint(d)%32))), 14736624, 4)))
	a2 = i(u(a1)>>(uint(e)%32)) ^ bV
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u((bW^a2)&f<<(uint(d)%32))), 14736624, 4)))
	a3 = i(u(a2)>>(uint(e)%32)) ^ bX
	a4 = 7
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+a4)), 0, 1))))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u((bY^a3)&f<<(uint(d)%32))), 14736624, 4)))
	a5 = i(u(a3)>>(uint(e)%32)) ^ bZ
	a6 = c + e
	ac = aW + -8
	if u(a4) < u(ac) {
		c = a6
		aW = ac
		ab = a5
		goto o
	}
	a7 = a6
	ad = ac
	ae = a5
n:
	if ad == 0 {
		bb = ae
		goto p
	}
	af = a7
	a8 = ad
	ag = ae
q:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u((b0^ag)&255<<2)), 14736624, 4)))
	a9 = b1 ^ i(u(ag)>>8)
	ba = a8 + -1
	if ba != 0 {
		af = af + 1
		a8 = ba
		ag = a9
		goto q
	}
	bb = a9
p:
	bc = bb ^ -1
	goto d
f:
	F = n + 1
	G = n
	H = w
	J = E
r:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u((bj^J)&255<<2)), 14736624, 4)))
	K = bk ^ i(u(J)>>8)
	ai = 1
	L = G + ai
	N = H + -1
	if H == ai {
		o = L
		x = K
		y = N
		goto a
	}
	if F&3 != 0 {
		F = F + 1
		G = L
		H = N
		J = K
		goto r
	}
	o = L
	x = K
	y = N
	goto a
g:
	A = 0
	ak = x
	al = A
	am = aj
	an = A
	ao = A
	ap = A
	g = o
s:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aq = bl ^ ap
	q = 255
	r = 2
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aq&q<<(uint(r)%32))), 14737648, 4)))
	bn = *I(p.Add(a, v(u(g))+12))
	ar = bn ^ ao
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ar&q<<(uint(r)%32))), 14737648, 4)))
	bp = *I(p.Add(a, v(u(g))+8))
	as = bp ^ al
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(as&q<<(uint(r)%32))), 14737648, 4)))
	br = *I(p.Add(a, v(u(g))+4))
	at = br ^ an
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(at&q<<(uint(r)%32))), 14737648, 4)))
	bt = *I(p.Add(a, u(g)))
	au = bt ^ ak
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(au&q<<(uint(r)%32))), 14737648, 4)))
	h = 0
	j = 8
	av = bu
	aw = bq
	ax = bs
	ay = bo
	az = bm
t:
	s = 255
	t = 2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aq)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[17]))), 0, 4)))
	P = bv ^ az
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(ar)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[17]))), 0, 4)))
	Q = bw ^ ay
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(as)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[17]))), 0, 4)))
	R = bx ^ aw
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(at)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[17]))), 0, 4)))
	S = by ^ ax
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(au)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[17]))), 0, 4)))
	T = bz ^ av
	aA = h + 1024
	if aA != 3072 {
		h = aA
		j = j + 8
		av = T
		aw = R
		ax = S
		ay = Q
		az = P
		goto t
	}
	aB = am + -1
	if aB != 0 {
		ak = T
		al = R
		am = aB
		an = S
		ao = Q
		ap = P
		g = g + 20
		goto s
	}
	l = o + O*20 + -20
	aC = T
	aD = R
	aE = S
	aF = Q
	aG = P
	goto h
}
func Fn18579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, f, g, h, a i
	c = Fn18580(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = 1
	e = Fn18581(m, l0, l1, l2, l5, l6)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto c
	}
	if l3 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	g = Fn18581(m, l0, l3, l4, l5, l6)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		a = b
		goto c
	}
b:
	a = 0
c:
	return a
a:
	return 0
}
func Fn18670(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*D(p.Add(a, v(u(l0))+56)) = c
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*D(p.Add(a, v(u(l0))+80)) = e
	f = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, v(u(l0))+72)) = f
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	g = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(l0))+64)) = base.F64_add(base.F64_mul(c, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(h&(k^-1)))), d(0.1))), g)
	return
}
func Fn18671(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*D(p.Add(a, v(u(l0))+56)) = c
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*D(p.Add(a, v(u(l0))+80)) = e
	f = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, v(u(l0))+72)) = f
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	g = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(l0))+64)) = base.F64_add(base.F64_mul(c, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(h&(k^-1)))), d(0.1))), g)
	return
}
func Fn18680(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn18691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, k, l, n, o, b i
	var q j
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == c {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		b = c
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = m.T0[g].(func(*base.Module, i, j, i) i)(m, d, q, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		b = 1
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	b = base.B2i32(o == 3)
a:
	return b
b:
	return 0
}
func Fn18692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, e, g, h, k, l, n, o, q, b i
	var r j
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == c {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		b = c
		goto a
	}
	e = 1
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	k = m.T0[h].(func(*base.Module, i, j, i) i)(m, d, r, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		b = e
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	b = base.B2i32(q == 3)
a:
	return b
b:
	return 0
}
func Fn18767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, j, k, e, l, d, n, o, q, f, r, s, g, t i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18767(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn18767(m, l0, j)
			a = m.M
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
			if k != 1 {
			} else {
				e = 0
				*I(p.Add(a, v(u(c))+28)) = e
				*B(p.Add(a, v(u(c))+32)) = b(e)
				l = *I(p.Add(a, v(u(c))+16))
				Fn9058(m, l)
				a = m.M
				*J(p.Add(a, v(u(c))+16)) = 0
			}
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if d == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn18767(m, l0, n)
			a = m.M
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			Fn18767(m, l0, o)
			a = m.M
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
			if q != 1 {
			} else {
				f = 0
				*I(p.Add(a, v(u(d))+28)) = f
				*B(p.Add(a, v(u(d))+32)) = b(f)
				r = *I(p.Add(a, v(u(d))+16))
				Fn9058(m, r)
				a = m.M
				*J(p.Add(a, v(u(d))+16)) = 0
			}
		}
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if s != 1 {
		} else {
			g = 0
			*I(p.Add(a, v(u(l1))+28)) = g
			*B(p.Add(a, v(u(l1))+32)) = b(g)
			t = *I(p.Add(a, v(u(l1))+16))
			Fn9058(m, t)
			a = m.M
			*J(p.Add(a, v(u(l1))+16)) = 0
		}
	}
	return
}
func Fn18768(m *base.Module, l0 int32) {
	a := m.M
	var f, c, n, o, q, g, r, d, h, j, k, s, e, l i
	f = l0 + 76
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn18767(m, f, n)
		a = m.M
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn18767(m, f, o)
		a = m.M
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
		if q != 1 {
		} else {
			g = 0
			*I(p.Add(a, v(u(c))+28)) = g
			*B(p.Add(a, v(u(c))+32)) = b(g)
			r = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, r)
			a = m.M
			*J(p.Add(a, v(u(c))+16)) = 0
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	d = l0 + 36
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
	} else {
		j = 0
		*I(p.Add(a, u(d))) = j
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = j
		k = 18399584
		*I(p.Add(a, v(u(d))+8)) = k
		*I(p.Add(a, v(u(d))+4)) = k
		s = *I(p.Add(a, v(u(d))+16))
		*I(p.Add(a, v(u(d))+12)) = s
		e = h
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9058(m, e)
			a = m.M
			if l != 0 {
				e = l
				continue
			}
			break
			break
		}
	}
	Fn9018(m, l0, 96)
	a = m.M
	return
}
func Fn18774(m *base.Module, l0 int32) {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18773(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	}
	Fn9018(m, l0, 96)
	a = m.M
	return
}
func Fn18778(m *base.Module, l0 int32) {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18777(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	}
	Fn9018(m, l0, 96)
	a = m.M
	return
}
func Fn18782(m *base.Module, l0 int32) {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18781(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	}
	Fn9018(m, l0, 96)
	a = m.M
	return
}
func Fn18786(m *base.Module, l0 int32) {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18785(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	}
	Fn9018(m, l0, 96)
	a = m.M
	return
}
func Fn18790(m *base.Module, l0 int32) {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18789(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	}
	Fn9018(m, l0, 96)
	a = m.M
	return
}
func Fn19000(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, j, a, d, e, k, f, g, h i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		j = *I(p.Add(b, v(u(l0))+76))
		a = j + 88
		d = 0
		e = c * 96
		for {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			f = d + k
			g = e + -96
			if g != 0 {
				a = a + 96
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 0
	}
	return h
}
func Fn19065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	var g, h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	g = m.T0[e].(func(*base.Module, i) j)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if g&-4611686018427387905 == 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
	*J(p.Add(a, v(u(c))+144)) = h | 2305843009213693952
a:
	return 0
b:
	return 0
}
func Fn19178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, h, c i
	var d j
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = 4294967868
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = d
	g = Fn19177(m, f, a, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	if g != 0 {
		c = 0
	} else {
		c = l0
	}
	return c
}
func Fn19179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, h, c i
	var d j
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = 4294967876
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = d
	g = Fn19177(m, f, a, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	if g != 0 {
		c = 0
	} else {
		c = l0
	}
	return c
}
func Fn19279(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn19430(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, k, d, l, e i
	var n, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	d = m.T0[k].(func(*base.Module, i, i) i)(m, c, l0+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if d != 0 {
		n = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))))
		e = 0
		f = n << 3
	} else {
		e = 1
		f = 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return f
}
func Fn20136(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9018(m, a, 24)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn20138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, w, l, x, d, c, n, y, f, o, q, g, z, r, e i
	var A, h, C, D, s, t i
	j = l2 + 8
	k = Fn12247(m, l1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = k
	l = Fn20140(m, l1, k, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		s = l
		t = 0
		goto e
	}
	d = *I(p.Add(a, v(u(l2))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = base.I32_popcnt(c)
	if 1 < u(n) {
		goto f
	}
	f = (c + -1) & d
b:
	o = *I(p.Add(a, u(l1)))
	q = o + f<<2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if g != 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, u(l2))) = z
	*I(p.Add(a, v(u(l1))+8)) = l2
	*I(p.Add(a, u(q))) = l1 + 8
	r = *I(p.Add(a, u(l2)))
	if r == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 < u(n) {
		goto h
	}
	h = e & (c + -1)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+h<<2)), 0, 4))) = l2
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = D + 1
	s = l2
	t = 1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
a:
	return
f:
	if u(d) < u(c) {
		f = d
		goto b
	}
	y = base.I32_rem_u_s(d, c)
	f = y
	goto b
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(l2))) = C
	*I(p.Add(a, u(g))) = l2
	goto c
h:
	if u(e) < u(c) {
		h = e
		goto d
	}
	A = base.I32_rem_u_s(e, c)
	h = A
	goto d
}
func Fn20225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, l, b i
	var n j
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != l1 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if f != 0 {
		b = c
		goto a
	}
	d = l0 + 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(l0))+28)) = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = g
	h = *I(p.Add(a, v(u(l0))+24))
	k = *I(p.Add(a, v(u(l0))+12))
	Fn20223(m, l0, d, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = 1
a:
	return b
b:
	return 0
}
func Fn20273(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, r, e, s, c, d, f, t, w, g, h i
	var k, x, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 22 {
		h = l0
		goto b
	}
	e = Fn9798(m, 160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	return 0
b:
	return h
a:
	return 0
c:
	k = 0
	c = Fn12990(m, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = k
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	f = 0
	*I(p.Add(a, v(u(c))+112)) = f
	*I(p.Add(a, v(u(c))+120)) = l0
	t = 8
	*B(p.Add(a, v(u(c))+98)) = b(t)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(w)
	x = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	l = x * 21
	if base.I32_wrap_i64(j(v(l)>>32)) != 0 {
		goto d
	}
	g = base.I32_wrap_i64(l)
e:
	*I(p.Add(a, v(u(c))+80)) = g
	*I(p.Add(a, u(c))) = 10194400
	h = c
	goto b
d:
	g = -1
	goto e
}
func Fn20297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, g, l, d, e, n, c, f, o, q, r i
	var h j
	if l2 == 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
		if g != 0 {
			d = g
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			d = l
		}
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		d = k
	}
	e = Fn9798(m, 160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if e == 0 {
	} else {
		c = Fn12990(m, e)
		a = m.M
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
		f = 1
		*I(p.Add(a, v(u(c))+136)) = f
		*B(p.Add(a, v(u(c))+132)) = b(f)
		*I(p.Add(a, v(u(c))+128)) = f
		*I(p.Add(a, v(u(c))+112)) = 0
		*I(p.Add(a, v(u(c))+120)) = d
		o = 31
		*B(p.Add(a, v(u(c))+104)) = b(o)
		q = 5
		*B(p.Add(a, v(u(c))+98)) = b(q)
		*I(p.Add(a, u(c))) = 9831892
		*I(p.Add(a, v(u(c))+80)) = 23
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, v(u(c))+116)) = c + 120
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
		*B(p.Add(a, v(u(c))+111)) = b(r)
		*I(p.Add(a, u(c))) = 10196648
	}
	return e
}
func Fn20355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, e, j, c, k, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f != 1 {
		d = 0
		goto a
	}
	g = Fn12001(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = 1
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 1))) = b(e)
	k = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = k | 32
	d = e
a:
	return d
b:
	return 0
}
func Fn20419(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, h, e, j, k, l, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if g == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	h = *I(p.Add(a, v(u(l0))+112))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 552, 4)))
	m.T0[k].(func(*base.Module, i))(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = d + 1
	n = *I(p.Add(a, v(u(l0))+136))
	if u(f) < u(n) {
		b = b + 4
		d = f
		goto b
	}
a:
	return
c:
	return
}
func Fn20498(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < g {
		goto c
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, h, j&2147483647)
	a = m.M
c:
	return
b:
	return
}
func Fn20643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	if 21 < u(l1) {
		goto a
	}
	if i(1)<<(uint(l1)%32)&4014080 == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if c != 1 {
		b = 0
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2+i(k[18]))), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 16, 1))))
	b = e
b:
	return b & 1
a:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	b = f
	goto b
}
func Fn20717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn16390(m, e, 20000, b+15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 1
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	j = Fn10068(m, h, l1, l0+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn20806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	c = Fn20807(m, l1+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = c
	if c != 0 {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = f << 1 & 2
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
		*J(p.Add(a, v(u(b))+100)) = g
		return l0 + 36
	}
	return 0
}
func Fn20845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, d i
	var h, k j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, f, 20000, b+15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, v(u(d))+136)) = h | k
	}
	m.G0 = b + 16
	return c
}
func Fn21020(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		b = c
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if h != 1 {
			b = c
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			if j != 0 {
				b = c
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
				if k != 0 {
					b = c
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
					if l != 0 {
						b = c
					} else {
						n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
						if n != 0 {
							b = c
						} else {
							o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
							b = base.B2i32(o == 0)
						}
					}
				}
			}
		}
	}
	return b
}
func Fn21241(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, c, d, e, f, k, l, n, o, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 0 {
		g = 0
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+28))
	b = j
	c = l0 + 20
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = b + -1
	if e != 0 {
		b = e
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	g = n
a:
	return g
c:
	return 0
}
func Fn21256(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	return l0
c:
	return 0
}
func Fn21349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n, o, q, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e != f {
		b = c
		goto a
	}
	g = i(*B(p.Add(a, u(l0))))
	h = i(*B(p.Add(a, u(l1))))
	if g != h {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, d, j, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = base.B2i32(o == 0)
a:
	return b
b:
	return 0
}
func Fn21480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, b, e, l1, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn21502(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n, o, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	d = 1
	j = Fn21473(m, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		b = d
		goto b
	}
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if l != 1 {
		b = 0
		goto b
	}
	n = Fn21473(m, l0, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
b:
	return b
a:
	return 0
}
func Fn21516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b = Fn21517(m, e, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = b
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = l2
	}
	return base.B2i32(b == 0)
}
func Fn21618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, c, a, g, d, h i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e+-92)), 0, 4)))
	c = l0 + f + 4
	a = -32
a:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[19]))), 0, 4)))
	d = Fn21561(m, l1, c, g)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	if a != 0 {
		c = c + 12
		a = a + 4
		goto a
	}
c:
	return d
b:
	return 0
}
func Fn21797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, c, a, g, d, h i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e+-92)), 0, 4)))
	c = l0 + f + 8
	a = -32
a:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[19]))), 0, 4)))
	d = Fn21561(m, l1, c, g)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	if a != 0 {
		c = c + 12
		a = a + 4
		goto a
	}
c:
	return d
b:
	return 0
}
func Fn21842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, c, a, g, d, h i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e+-92)), 0, 4)))
	c = l0 + f + 8
	a = -32
a:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[19]))), 0, 4)))
	d = Fn21561(m, l1, c, g)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	if a != 0 {
		c = c + 12
		a = a + 4
		goto a
	}
c:
	return d
b:
	return 0
}
func Fn22129(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn22306(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn9757(m, b+8)
				a = m.M
				Fn9058(m, b)
				a = m.M
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn22387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, j, d, k, l, e, f, g, n, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = c + l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(b) <= u(j) {
		f = c
		g = b
		goto a
	}
	d = 0
	k = Fn28751(m, l0, b+l2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		h = d
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = e
	g = e + l1
a:
	*I(p.Add(a, v(u(l0))+4)) = g
	n = *I(p.Add(a, u(l0)))
	h = n + f
c:
	return h
b:
	return 0
}
func Fn22520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, f, c, g, l, n, t, w, x, y, z, o, A, C, D, h i
	var E, j, d, q, F, r, G, H, J, K, L, s, N, O, P, k i
	var Q i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if e != 0 {
		goto g
	}
	f = l7
h:
	if e != 0 {
		goto i
	}
	c = l4
j:
	g = 0
	l = i(*S(p.Add(a, u(l0))))
	if l < g {
		goto k
	}
	if l3&5 != 0 {
		h = g
		goto c
	}
	if l&1 != 0 {
		h = g
		goto c
	}
k:
	n = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if w == 0 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if x == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(z)
	o = l1 + -1
	if o == 0 {
		goto a
	}
	A = *I(p.Add(a, u(c)))
	base.MemoryFill(m, A+1, i(0), o)
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = D + l1
	h = 1
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = h + E
	if e != 0 {
		goto l
	}
	j = l6
m:
	if e != 0 {
		goto n
	}
	d = l2
o:
	q = 0
	if l5&10 != 0 {
		k = q
		goto e
	}
	F = i(*B(p.Add(a, v(u(l0))+1)))
	if F&2 != 0 {
		k = q
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if H == 0 {
		goto f
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if J == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	s = l1 + -1
	if s == 0 {
		goto b
	}
	N = *I(p.Add(a, u(d)))
	base.MemoryFill(m, N+1, i(0), s)
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = P + l1
	k = 1
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(j))) = k + Q
	return
g:
	f = l6
	goto h
i:
	c = l2
	goto j
d:
	if l1 == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	base.MemoryCopy(m, C, n, l1)
	goto a
l:
	j = l7
	goto m
n:
	d = l4
	goto o
f:
	if l1 == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	base.MemoryCopy(m, O, r, l1)
	goto b
}
func Fn22548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c i
	_ = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l1
	d = Fn22567(m, l0, (l3-l2)>>2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if d != 0 {
		goto b
	}
	b = l2
c:
	f = Fn22545(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b + 4
	if c != l3 {
		b = c
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn22557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c i
	_ = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l1
	d = Fn22496(m, l0, (l3-l2)>>2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if d != 0 {
		goto b
	}
	b = l2
c:
	f = Fn22493(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b + 4
	if c != l3 {
		b = c
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn22578(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, b i
	c = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if e != 0 {
		b = c
		goto b
	}
	d = Fn22573(m, l0, l1, l2, l3, l5, l6, 4, l7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	g = Fn22573(m, l0, l1, l2, l3, l5, l6, 7, l8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn22644(m, l1, l4, d, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn22586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, d, k, l, b i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if e&1 != 0 {
		b = 0
		goto a
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	g = *I(p.Add(a, u(l1)))
	h = i(*H(p.Add(a, v(u(l1))+8)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	d = Fn16217(m, f, g, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 < d {
		b = c
		goto a
	}
	if d != 0 {
		goto c
	}
	l = i(*B(p.Add(a, v(u(l1))+12)))
	if l&4 == 0 {
		b = c
		goto a
	}
c:
	b = 1
a:
	return b
b:
	return 0
}
func Fn22706(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn22737(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn22826(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn22853(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, k, l, n, o, q, e, g, d, h, b, j, r, s, t i
	var w, x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn22824(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn22824(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			q = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if g == 0 {
			b = e
		} else {
			d = g
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				if h != 0 {
					d = h
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
		}
		j = *I(p.Add(a, u(l0)))
		if b == 0 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn22824(m, j, r)
			a = m.M
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn22824(m, j, s)
			a = m.M
			t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < t {
			} else {
				w = *I(p.Add(a, v(u(b))+16))
				x = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, w, x&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
	}
	return l0
}
func Fn22873(m *base.Module, l0 int32) int32 {
	var h u
	a := m.M
	var j, k, l, e, b, n, f, c, g, d, o, q i
	_, _ = k, q
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if j != 1 {
		goto b
	}
	k = Fn9550(m, 17906692)
	a = m.M
b:
	l = i(*B(p.Add(a, u(l0))))
	if l != 1 {
		goto a
	}
	e = 17820816
c:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	f = 0
	c = b & 2147483647
	if c == 1 {
		goto d
	}
	g = b + -1
e:
	if c == 2147483647 {
		goto f
	}
	d = g
g:
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != o {
		goto c
	}
	if d != 0 {
		goto a
	}
	if n != 0 {
		goto h
	}
	if -1 < b {
		goto a
	}
h:
	q = Fn9368(m, e, c)
	a = m.M
a:
	return l0
d:
	g = f
	goto e
f:
	d = f
	goto g
}
func Fn22951(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23179(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn23180(m, b, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *I(p.Add(a, u(b)))
	d = 0
	*I(p.Add(a, u(b))) = d
	if c == d {
		goto c
	}
	Fn9058(m, c)
	a = m.M
c:
	Fn9018(m, b, 44)
	a = m.M
	*I(p.Add(a, u(l0))) = 0
a:
	return
b:
	return
}
func Fn23209(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d, e, f i
	if l0 == 0 {
	} else {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, k, l, n, o, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	c = Fn15149(m, l1, e, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	if c != 0 {
		d = 0
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+252))
	k = *I(p.Add(a, v(u(l0))+260))
	l = *I(p.Add(a, u(l0)))
	n = Fn15150(m, l1, j, k, base.B2i32(l == 2))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n ^ 1
b:
	return d
a:
	return 0
}
func Fn23415(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	return l0
c:
	return 0
}
func Fn23434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, d, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+4)) = e + f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	c = g + h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(c) <= u(j) {
	} else {
		*I(p.Add(a, v(u(b))+8)) = c
	}
	d = *I(p.Add(a, v(u(l0))+28))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if d <= k {
	} else {
		*I(p.Add(a, v(u(b))+28)) = d
	}
	return b
}
func Fn23642(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn23646(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn23728(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn23736(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn23840(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn23899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1808, 4)))
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	b = Fn15027(m, l0+776, d, 10, o)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	Fn23896(m, l0, 1, f, g, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = Fn14790(m, k, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn23951(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn23958(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn24071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	var k, l, n j
	_ = g
	b = l0 + 776
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	Fn15023(m, b, 0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	Fn15023(m, b, 1, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = k
	l = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = l
	n = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = n
	g = Fn24070(m, l0+24, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn24125(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6204, 4))) = 0
	b = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(b+384)), 0, 4))) = 0
	c = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+380)), 0, 4))) = 0
	return
}
func Fn24150(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn24190(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn24252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, d, e, a, f, b, g i
	c = Fn9471(m, l2, 211184)
	if c != 0 {
		goto b
	}
	Fn24163(m, l1, l0, 1149, 0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
b:
	e = Fn9471(m, l2, 462979)
	if e != 0 {
		goto c
	}
	a = 0
	Fn52178(m, 3950, a, a)
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	b = 0
	Fn52178(m, 1105, b, b)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
}
func Fn24554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn16390(m, e, 20000, b+15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 1
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = Fn10068(m, h, l1, l0+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn24618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, c, g, e, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		return 0
	}
	f = *I(p.Add(a, v(u(l0))+24))
	b = f
	c = d<<2 + -4
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = Fn10178(m, g, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	if c != 0 {
		b = b + 4
		c = c + -4
		goto a
	}
c:
	return e
b:
	return 0
}
func Fn24686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, c, n, o, d i
	e = Fn13023(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = 1
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = *I(p.Add(a, v(u(l0))+24))
	j = *I(p.Add(a, v(u(l0))+28))
	k = Fn65623(m, g, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+52)) = k
	n = Fn13262(m, l0, l0+24, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n == 0)
b:
	return d
a:
	return 0
}
func Fn24700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	var k j
	d = m.G0
	c = d - 16
	m.G0 = c
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = k
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	g = Fn16390(m, f, 20000, c+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = c + 16
	return g
}
func Fn24840(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn25091(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, o, c, h, j, k, l, q, d, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10739776
	b = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
	} else {
		f = 0
		*I(p.Add(a, u(b))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
		g = 18399584
		*I(p.Add(a, v(u(b))+8)) = g
		*I(p.Add(a, v(u(b))+4)) = g
		o = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = o
		c = e
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	}
	j = *I(p.Add(a, u(b)))
	if j == 0 {
	} else {
		k = 0
		*I(p.Add(a, u(b))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
		l = 18399584
		*I(p.Add(a, v(u(b))+8)) = l
		*I(p.Add(a, v(u(b))+4)) = l
		q = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = q
		d = j
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if n != 0 {
				d = n
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(e+-3) < 2 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 616, 8))) = 0
		d = 0
		*I(p.Add(a, v(u(c))+588)) = d
		*I(p.Add(a, v(u(c))+72)) = 1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
		*I(p.Add(a, v(u(c))+624)) = f
		g = *J(p.Add(a, v(u(l1))+v(k[20])))
		*J(p.Add(a, v(u(c))+608)) = g
		*B(p.Add(a, v(u(c))+76)) = b(d)
	}
	return 0
}
func Fn25255(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn25363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, g, b, e, h, j, f i
	if l1 == 0 {
		goto b
	}
	c = l1
c:
	d = Fn25362(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	b = d
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if h == 0 {
		goto f
	}
	Fn25358(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	if e != 0 {
		b = e
		goto e
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if f != 0 {
		c = f
		goto c
	}
b:
	return
a:
	return
}
func Fn25393(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _ = g, l
	b = 0
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if d == b {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn28317(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = Fn28314(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn25464(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, c, h, j, e, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if g != 3 {
		goto a
	}
	c = *I(p.Add(a, v(u(d))+1024))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h != 0 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1041, 1))))
	if j&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+20))
	if e == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if k == 0 {
		goto a
	}
b:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 1))) = b(l)
a:
	return l0
}
func Fn25474(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+8))
					l = *I(p.Add(a, v(u(b))+16))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				Fn9058(m, b)
				a = m.M
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn25517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = d, h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 4)))
	if c != 5 {
		goto a
	}
	d = Fn28764(m, l1, 1509837, 13)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1042, 1))))
	if g != 1 {
		goto c
	}
	h = Fn28764(m, l1, 1521735, 7)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn25746(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn25754(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g, h i
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+380)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	if u(f-c) < 16 {
		g = Fn52150(m, b, 16)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	*I(p.Add(a, v(u(b))+4)) = c + 16
	return c
}
func Fn25804(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, f, g, h, t, d, j, c, k, l, n, w, e i
	var o i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q != 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		b = r + 184
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if s != 0 {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if c == 0 {
			} else {
				k = c + 8
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
				l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				n = 0
				*I(p.Add(a, u(c))) = n
				w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = w - k
				if l == n {
				} else {
					e = l
					for {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						Fn9058(m, e)
						a = m.M
						if o != 0 {
							e = o
							continue
						}
						break
						break
					}
				}
			}
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if f == 0 {
			} else {
				g = 0
				*I(p.Add(a, u(b))) = g
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
				h = 18399584
				*I(p.Add(a, v(u(b))+8)) = h
				*I(p.Add(a, v(u(b))+4)) = h
				t = *I(p.Add(a, v(u(b))+16))
				*I(p.Add(a, v(u(b))+12)) = t
				d = f
				for {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					Fn9058(m, d)
					a = m.M
					if j != 0 {
						d = j
						continue
					}
					break
					break
				}
			}
		}
	}
	return l0
}
func Fn25818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	if l2 != 0 {
		if l2 <= 63 {
			if 64 <= u(l2) {
				Fn12960(m, 424110)
				a = m.M
				d = m.ExcPending
				if d != 0 {
					return 0
				}
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
				c = *I(p.Add(a, base.MemoryEA(m, v(u(b+l1<<6+i(u(l2)>>3)&536870908)), 40, 4)))
				return i(u(c)>>(uint(l2)%32)) & 1
			}
		} else {
			return 0
		}
	} else {
		return 1
	}
}
func Fn26016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, f, g, h, j, k, y, l, z, A, n, b, c, d, o, q i
	var r, s, t, e, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	g = 6
	h = f + l1<<(uint(g)%32)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	k = f + l2<<(uint(g)%32)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	if j != y {
		w = 0
		goto b
	}
	l = 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+l)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k+l)), 4, 4)))
	n = j << 2
	b = 0
	if n == b {
		e = b
		goto a
	}
	c = z
	d = A
	o = n
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if q != r {
		goto d
	}
	s = 1
	t = o + -1
	if t != 0 {
		c = c + s
		d = d + s
		o = t
		goto c
	}
	e = b
a:
	w = base.B2i32(e == 0)
b:
	return w
d:
	e = q - r
	goto a
}
func Fn26032(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 8)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn16610(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9707132, 3546)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn26314(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn26325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, h, q, j, r, s, t, w, d, x, e, y, k, f i
	var g, z, A, C, l, D, E, F, G i
	_, _, _, _ = s, x, A, G
	if l0 != 0 {
		goto d
	}
	c = 0
e:
	if l1 == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if o == 0 {
		goto b
	}
	h = 17906692
	q = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if q&15 != 0 {
		goto f
	}
	j = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(j), base.Ui32(i(10))))
	if r == j {
		goto g
	}
f:
	s = Fn9547(m, h, 0)
	a = m.M
g:
	if l1 == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+12))
	if t == 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	d = *I(p.Add(a, v(u(c))+240))
	x = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	e = c + 244
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if d < 0 {
		goto j
	}
	k = d
k:
	f = k << 2
l:
	if u(e+f) < u(e) {
		goto c
	}
	g = f + -4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
	if l1 != z {
		f = g
		goto l
	}
	A = Fn26324(m, c+236, g>>2)
	a = m.M
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = C + -1
	*I(p.Add(a, v(u(l1))+20)) = l
	D = *I(p.Add(a, v(u(l1))+16))
	if D != 2 {
		goto a
	}
	if l != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(E)
a:
	Fn26326(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	G = Fn9550(m, 17906692)
	a = m.M
b:
	return
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = n
	goto e
h:
	e = w
	goto i
j:
	k = y
	goto k
m:
	return
}
func Fn26354(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d, e, f i
	if l0 == 0 {
	} else {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26356(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d, e, f i
	if l0 == 0 {
	} else {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26433(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_, _ = e, j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6340, 4)))
	if c != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+1160))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+1156))
	e = Fn16040(m, 17823484, l0, 23, d, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	return
a:
	return
b:
	g = *I(p.Add(a, v(u(l0))+1032))
	h = *I(p.Add(a, v(u(l0))+1036))
	j = Fn16040(m, 17823484, l0, 23, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	return
}
func Fn26484(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, l, d, b, e, f, g i
	var c, n j
	h = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	Fn26493(m, l0, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if d == 0 {
		} else {
			b = d
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn9058(m, b)
				a = m.M
				if e != 0 {
					b = e
					continue
				}
				break
				break
			}
		}
		f = *I(p.Add(a, u(l0)))
		g = 0
		*I(p.Add(a, u(l0))) = g
		if f == g {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn26487(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn26552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, d, g, h, j, k, l, n, o, b i
	c = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 472, 1))))
	if f != 0 {
		b = c
		goto a
	}
	e = l1
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	if d == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 1))))
	if g == 0 {
		e = d
		goto b
	}
	b = c
a:
	return b
c:
	h = *I(p.Add(a, v(u(l1))+56))
	if h == 0 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Fn26550(m, k, l, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto a
	}
	return 0
}
func Fn26741(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, j, c, d, k i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if e != 1 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+4))
	g = Fn13846(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn23914(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 4)))
	d = 0
	*I(p.Add(a, v(u(l0))+1784)) = d
	if c == d {
		goto c
	}
	Fn9058(m, c)
	a = m.M
c:
	k = 0
	*B(p.Add(a, v(u(l0))+1780)) = b(k)
	return
a:
	return
}
func Fn26795(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _, _ = b, g, n
	b = Fn28764(m, l1, 1019716, 8)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn26873(m, l0, l1, d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9813(m, l1, 64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn26873(m, l0, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9813(m, l1, 32)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn26883(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+15)&-16
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn27048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == b {
		goto a
	}
	if u(l1) <= u(b) {
		goto c
	}
	c = Fn25851(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if l1 == e {
		goto a
	}
d:
	f = Fn27177(m, l0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+8))
	if l1 != h {
		goto d
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn27165(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn27195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k, l, n, o, q, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d != 2 {
		b = 0
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, c, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		b = e
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	o = Fn27194(m, l0, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = o
a:
	return b
b:
	return 0
}
func Fn27196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, k, l, n, o, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b == 0 {
		return 0
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, f, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = e
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+8))
	n = Fn27194(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	return d
a:
	return 0
}
func Fn27367(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn27588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn27597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn27634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, d, e, c, g, f, r, h, s, j, l, t, w i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = 3089
	e = 0
	c = -40
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[14]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 4)))
	if d < f {
		goto a
	}
	if g+f <= d {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	Fn25222(m, l1, 1, 1681, l, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	m.G0 = b + 16
	return 0
e:
	l = 433701
	goto c
a:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto b
	}
	goto e
d:
	return 0
}
func Fn27712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, d, e, c, g, f, r, h, s, j, l, t, w i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = 1681
	e = 0
	c = -40
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[14]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 4)))
	if d < f {
		goto a
	}
	if g+f <= d {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	Fn25222(m, l1, 1, 1287, l, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	m.G0 = b + 16
	return 0
e:
	l = 433701
	goto c
a:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto b
	}
	goto e
d:
	return 0
}
func Fn27882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn27901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn27966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f i
	var c, g, h, k, d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = l1 + e + 1336
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 8)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 1))))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if f == base.B2i32(g != 0) {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		d = k & (c ^ -1)
	} else {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		d = h | c
	}
	*J(p.Add(a, u(b))) = d
	return 0
}
func Fn28015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn28023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn28051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*J(p.Add(a, u(b))) = c
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	m.G0 = b + 16
	return
}
func Fn28157(m *base.Module, l0 int32) {
	a := m.M
	var o, q, r, c, s, e, f, t, g, d, w, x, h, k, y, z i
	var l, n, A, C, D i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 18, 1))))
	if q&1 == 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 444, 4)))
	if 63 < u(c) {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	e = *I(p.Add(a, v(u(l0))+160))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+c*112)), 12, 4)))
	if f == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+c*112)), 52, 4)))
	g = f * 24
	d = t + 16
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	h = x + -1
	k = w + i(u(h)>>3)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	z = i(j(y) | j(i(1)<<(uint(h&7)%32)))
	*B(p.Add(a, u(k))) = b(z)
	l = g + -24
	if l != 0 {
		g = l
		d = d + 24
		goto c
	}
b:
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 152, 4)))
	m.T0[C].(func(*base.Module, i))(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
a:
	return
d:
	return
}
func Fn28189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	if u(e-c) < 144 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = c + 144
	d = c
b:
	if d != 0 {
		goto c
	}
	return 0
a:
	f = Fn52150(m, b, 144)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = f
		goto b
	}
d:
	return 0
c:
	h = Fn28190(m, d, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	return h
}
func Fn28203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, c, j, k, l, n, d, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1828, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn28824(m, c, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	l = *I(p.Add(a, v(u(l0))+1828))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	d = i(*H(p.Add(a, v(u(l1))+104)))
	e = n + i(u(d)>>3)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = o & base.I32_rotl(i(-2), d&7)
	*B(p.Add(a, u(e))) = b(q)
	return
}
func Fn28368(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28414(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	d = b - c
	if d != 4 {
		e = -4
		*I(p.Add(a, v(u(l0))+12)) = b + e
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c+d+e)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
		Fn28416(m, l0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		return
	}
	*I(p.Add(a, v(u(l0))+12)) = b + -4
	return
}
func Fn28444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e, j, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	g = *I(p.Add(a, v(u(l0))+v(k[21])))
	if g < 0 {
		goto b
	}
	d = l0 + 4604
c:
	h = *I(p.Add(a, v(u(b))+8))
	e = d + h*36
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[c].(func(*base.Module, i, i, i))(m, l0, j, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = 0
a:
	return 0
b:
	d = f
	goto c
d:
	return 0
}
func Fn28461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var b, d, e, f, g, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l1))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, u(l0))) = c
	if b == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn28514(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c i
	_ = d
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18365848, 4))) = 10834024
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18365916, 4)))
	Fn28508(m, 18365904, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	b = 0
	c = *I(p.Add(a, k[22]))
	*I(p.Add(a, k[22])) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	return
}
func Fn28603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e, f i
	_, _ = d, f
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	d = Fn9444(m, l0+85, 511, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = Fn9465(m, l0+597, l2)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn29028(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn29030(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn29444(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, c, f, g, h i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	a = 255
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	c = 70
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 5, 1))))
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 6, 1))))
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 7, 1))))
	return (base.B2i32(d == 84) | base.B2i32(u((d+-48)&a) < 10)) & base.B2i32(e&a == c) & base.B2i32(f&a == c) & base.B2i32(g&a == c) & base.B2i32(h&a == c)
}
func Fn29659(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 44)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn29658(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10840800, 16197)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn29690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, b, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(j, k)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_div(l, n)
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return h
}
func Fn29778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, e, f, g, l, a, n, o, h, j, k i
	var q, r, s, t d
	c = l0
	e = (l1 - l0) >> 4
	for {
		if e == 0 {
			break
		}
		f = i(u(e) >> 1)
		g = c + f<<4
		l = m.G0
		a = l - 16
		m.G0 = a
		q = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = q
		r = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
		*D(p.Add(b, u(a))) = r
		n = Fn29370(m, a+8, a)
		b = m.M
		if n == 0 {
			s = *D(p.Add(b, v(u(a))+8))
			t = *D(p.Add(b, u(a)))
			h = base.F64_lt(s, t)
		} else {
			o = Fn29770(m, l2, g)
			b = m.M
			h = o
		}
		m.G0 = a + 16
		if h != 0 {
			j = f
		} else {
			j = e + (f ^ -1)
		}
		if h != 0 {
			k = c
		} else {
			k = g + 16
		}
		c = k
		e = j
		continue
		break
	}
	return c
}
func Fn29798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, f, g, j, q, e, h, r, c, s, t, k, l i
	var w, x, y, z d
	n = 0
	o = m.G0
	f = 16
	g = o - f
	m.G0 = g
	j = 15
	q = m.G0
	e = q - f
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(n)
	h = Fn29833(m, l0, l1, l2, g+j, e+j)
	a = m.M
	m.G0 = e + f
	if h != l1 {
		r = m.G0
		c = r - 16
		m.G0 = c
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
		x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		*D(p.Add(a, u(c))) = x
		s = Fn29370(m, c+8, c)
		a = m.M
		if s == 0 {
			y = *D(p.Add(a, v(u(c))+8))
			z = *D(p.Add(a, u(c)))
			k = base.F64_lt(y, z)
		} else {
			t = Fn29595(m, l2, h)
			a = m.M
			k = t
		}
		m.G0 = c + 16
		l = k ^ 1
	} else {
		l = 0
	}
	m.G0 = g + 16
	return l
}
func Fn29827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, h, c, W, b, z, A, B, C, k, f, D, E, F i
	var G, H, l, K, X, L, n, o, d, q, r, s, N, O, P, t i
	var g, Q, R, S, T, U, w, V, Y i
	var Z, aa, ab, ac, ad, ae j
	x = l1 - l0
	e = base.I32_div_s(x, i(24))
	if x < 25 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	h = y
	c = l0 + y*24
c:
	if h < 0 {
		goto b
	}
	W = m.G0
	b = W - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(24))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	k = C | B
	f = l0 + k*24
	D = C + 2
	if e <= D {
		l = f
		K = k
		goto d
	}
	E = f + 24
	F = Fn29593(m, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = k
h:
	l = G
	K = H
d:
	X = Fn29593(m, l, c)
	a = m.M
	if X != 0 {
		goto a
	}
	L = 16
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aa
	o = c
	q = l
	s = K
	n = o
	d = q
	r = s
i:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = ab
	N = 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+N)), 0, 8))) = ac
	if A < r {
		goto j
	}
	O = 1
	P = r << (uint(O) % 32)
	t = P | O
	g = l0 + t*24
	Q = P + 2
	if e <= Q {
		w = g
		V = t
		goto k
	}
	R = g + 24
	S = Fn29593(m, g, R)
	a = m.M
	if S != 0 {
		goto l
	}
	T = g
m:
	if S != 0 {
		goto n
	}
	U = t
o:
	w = T
	V = U
k:
	Y = Fn29593(m, w, b+8)
	a = m.M
	if Y == 0 {
		o = d
		q = w
		s = V
		n = o
		d = q
		r = s
		goto i
	}
j:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = ae
a:
	m.G0 = b + 32
	h = h + -1
	c = c + -24
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	T = R
	goto m
n:
	U = Q
	goto o
}
func Fn29891(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a i
	var e, f, g, h d
	c = 0
	e = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_ne(e, d(1.7976931348623157e+308)) != 0 {
		a = c
	} else {
		f = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
		if base.F64_ne(f, d(1.7976931348623157e+308)) != 0 {
			a = c
		} else {
			g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
			if base.F64_ne(g, d(-1.7976931348623157e+308)) != 0 {
				a = c
			} else {
				h = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 8)))
				a = base.F64_eq(h, d(-1.7976931348623157e+308))
			}
		}
	}
	return a
}
func Fn29895(m *base.Module) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = base.AtomicLoad32_8u(m, i(0), i(18367648))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 18367648)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367640, 8))) = -4609115380302729960
	Fn8949(m, 18367648)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18367640, 8)))
	return g
b:
	return d(0)
}
func Fn29898(m *base.Module) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = base.AtomicLoad32_8u(m, i(0), i(18367632))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 18367632)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367624, 8))) = -4613618979930100456
	Fn8949(m, 18367632)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18367624, 8)))
	return g
b:
	return d(0)
}
func Fn29901(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, f, j, c, k, g i
	var l, n, o, q d
	h = m.G0
	e = 16
	a = h - e
	m.G0 = a
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(base.F64_sub(l, n))
	*J(p.Add(b, u(a))) = 4618760256179416344
	f = a + 8
	j = m.G0
	c = j - e
	m.G0 = c
	o = *D(p.Add(b, u(a)))
	q = *D(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_le(o, q) != 0 {
		g = 1
	} else {
		k = Fn29441(m, a, f, c+15)
		b = m.M
		g = k
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return g
}
func Fn30077(m *base.Module, l0 int32) int32 {
	c := m.M
	var a d
	var b i
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_gt(a, d(1.5707963267948966)) == 0 {
		goto a
	}
	if base.F64_lt(a, d(3.141592653589793)) != 0 {
		return -1
	}
a:
	if base.F64_gt(a, d(-1.5707963267948966)) == 0 {
		return 1
	}
	if base.F64_lt(a, d(0)) != 0 {
		goto b
	}
	b = 1
c:
	return b
b:
	b = -1
	goto c
}
func Fn30212(m *base.Module) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = base.AtomicLoad32_8u(m, i(0), i(18367592))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 18367592)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367584, 8))) = 4609753056924675352
	Fn8949(m, 18367592)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18367584, 8)))
	return g
b:
	return d(0)
}
func Fn30220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c, d, e, h, f, g i
	a = l0
	b = (l1 - l0) >> 4
a:
	if b == 0 {
		goto b
	}
	c = i(u(b) >> 1)
	d = a + c<<4
	e = Fn30197(m, l2, d)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	f = b + (c ^ -1)
e:
	if e != 0 {
		goto f
	}
	g = d + 16
g:
	a = g
	b = f
	goto a
b:
	return a
c:
	return 0
d:
	f = c
	goto e
f:
	g = a
	goto g
}
func Fn30408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, d, e, a, b, f i
	c = l1 - l0
	d = base.I32_div_s(c, i(24))
	if c < 25 {
		goto a
	}
	e = i(u(d+-2) >> 1)
	a = e
	b = l0 + e*24
b:
	if a < 0 {
		goto a
	}
	Fn30409(m, l0, l2, d, b)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	a = a + -1
	b = b + -24
	goto b
a:
	return
c:
	return
}
func Fn30455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n i
	var o j
	_, _ = g, l
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843676
	b = 4
	e = Fn30456(m, l0+b, l1+b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 28
	g = Fn30457(m, l0+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	l = Fn30458(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn30508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n i
	var o j
	_, _ = g, l
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843832
	b = 4
	e = Fn30509(m, l0+b, l1+b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 28
	g = Fn30510(m, l0+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	l = Fn30511(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn30573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33124(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 32
}
func Fn30633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31091(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 32
}
func Fn30789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn30791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn30875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, f i
	var h, j, k, l, n, o d
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = h
	j = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = j
	e = b + 8
	switch l0 + 1 {
	case 0:
		goto b
	default:
		c = 0
	case 2:
		goto c
	}
a:
	f = c
d:
	m.G0 = b + 32
	return f
b:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 8)))
	c = base.F64_gt(n, o)
	goto a
c:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_lt(k, l) != 0 {
		c = 1
		goto a
	}
	f = 0
	goto d
}
func Fn31068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, f, g, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = b + i(u(c)>>2)&1073741820
	f = *I(p.Add(a, v(u(l1))+8))
	if f != b {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = g + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn31083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, f, g, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = b + i(u(c)>>2)&1073741820
	f = *I(p.Add(a, v(u(l1))+8))
	if f != b {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = g + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn31085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31693(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn31087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g i
	Fn31792(m, l0+4, l1, l2, l3, l4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto c
	}
	return
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = f + 1
	Fn31792(m, b, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = b + 24
	goto b
}
func Fn31101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	var e, f j
	b = Fn9036(m, 32)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10842200
	*I(p.Add(a, v(u(b))+4)) = 10842180
	*I(p.Add(a, u(b))) = 10842156
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	f = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = base.I64_rotl(f, j(32))
	Fn9040(m, b, 10841988, 16246)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn31296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, f, b, c, s, g, e, h, j, t, w, x, k, l i
	var n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l1)))
	b = q
	c = d
c:
	if b == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, v(u(b))+16))
	if g == f {
		goto e
	}
	e = base.B2i32(g < f)
f:
	if e != 0 {
		goto g
	}
	h = b
h:
	if e != 0 {
		goto i
	}
	j = 0
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+j)), 0, 4)))
	b = t
	c = h
	goto c
a:
	return o
b:
	o = d
	goto a
d:
	if c == d {
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(c))+16))
	if k == l {
		goto k
	}
	n = base.B2i32(k < l)
l:
	if n != 1 {
		o = c
		goto a
	}
	goto b
e:
	e = base.B2i32(s < r)
	goto f
g:
	h = c
	goto h
i:
	j = 4
	goto j
k:
	n = base.B2i32(w < x)
	goto l
}
func Fn31299(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31319(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 24
}
func Fn31337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, e, a, c, k, f, d, g, h, l i
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(b, u(l1)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
		f = *I(p.Add(b, v(u(a))+16))
		if f == e {
			d = base.B2i32(k < j)
		} else {
			d = base.B2i32(f < e)
		}
		if d != 0 {
			g = c
		} else {
			g = a
		}
		if d != 0 {
			h = 4
		} else {
			h = 0
		}
		l = *I(p.Add(b, base.MemoryEA(m, v(u(a+h)), 0, 4)))
		a = l
		c = g
		continue
		break
	}
	return c
}
func Fn31343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31360(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn31346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, b, f, g, c, q, r, h i
	var s, t, w, x, y, z d
	j = base.AtomicLoad32_8u(m, i(0), i(18367696))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18367696)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367688, 8))) = 4636737291354636288
	Fn8949(m, 18367696)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	e = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = w
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = x
	f = b + 40
	g = b + 32
	c = Fn29573(m, b+8, f, g, b+24, b+16)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, 18367688, 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, u(c))) = base.F64_mul(y, z)
	q = Fn29574(m, f, g, c)
	a = m.M
	if q == e {
		h = e
		goto c
	}
	r = Fn29574(m, b+24, b+16, c)
	a = m.M
	h = r
c:
	m.G0 = b + 48
	return h
b:
	return 0
}
func Fn31440(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, f, g, h, c, j, k, e i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == 0 {
		return 0
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l0 != d {
		goto d
	}
	*I(p.Add(b, u(a))) = 0
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if f != 0 {
		h = f
		goto a
	}
	e = a
b:
	return e
a:
	c = h
c:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j != 0 {
		c = j
		goto c
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 4, 4)))
	if k != 0 {
		c = k
		goto c
	}
	e = c
	goto b
d:
	g = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = g
	if d == g {
		e = a
		goto b
	}
	h = d
	goto a
}
func Fn31457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31459(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn31495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, h, c, d, e i
	var k, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = base.I32_div_s(g-b, i(-24))
	c = h + -1
	d = base.I32_rem_s(f+l2, c)
	e = b + (0-(d+d>>31&c))*24
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8))) = l
	return 1
}
func Fn31496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, h, k, b, l, e, f, g i
	var n, o j
	c = 16
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = 24
	l = base.I32_div_s(k-d, b)
	e = l + -1
	f = base.I32_rem_s(h+l2, e)
	g = d + f>>31&e*b + f*b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = o
	return 1
}
func Fn31497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn31479(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn31479(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn31479(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn31479(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn31557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31566(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn31570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31591(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn31571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn31592(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn31603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn31700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	var e, f j
	b = Fn9036(m, 32)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841960
	*I(p.Add(a, v(u(b))+4)) = 10841940
	*I(p.Add(a, u(b))) = 10841916
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	f = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = base.I64_rotl(f, j(32))
	Fn9040(m, b, 10841796, 16248)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn31705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(26))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*26)*152
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn31775(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn31774(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10841796, 16248)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn31915(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn31914(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10841988, 16246)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn31938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g i
	Fn32104(m, l0+4, l1, l2, l3, l4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto c
	}
	return
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = f + 1
	Fn32104(m, b, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = b + 24
	goto b
}
func Fn31984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, d, g, b, h, j, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = e + f*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < d {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		b = g + d*24
	} else {
		b = c + 4
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k + -1
}
func Fn32001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn31986(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn31986(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn31986(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn31986(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn32012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32021(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn32024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32043(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn32025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32044(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn32055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn32279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(40))
	c = b + 40
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -40
a:
	e = Fn32285(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn32492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn32477(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn32477(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn32477(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn32477(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn32503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32512(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn32515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32534(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn32516(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32535(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn32546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn32638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn32624(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn32624(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn32624(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn32624(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn32649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32658(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn32661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32680(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn32662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn32681(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn32692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn32826(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn32828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn32875(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a i
	var e, f, g, h d
	c = 0
	e = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ne(e, d(1.7976931348623157e+308)) != 0 {
		a = c
	} else {
		f = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
		if base.F64_ne(f, d(1.7976931348623157e+308)) != 0 {
			a = c
		} else {
			g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
			if base.F64_ne(g, d(-1.7976931348623157e+308)) != 0 {
				a = c
			} else {
				h = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 8)))
				a = base.F64_eq(h, d(-1.7976931348623157e+308))
			}
		}
	}
	return a
}
func Fn32925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, t, g, c, h, w, b, x, j, k, e i
	var y, z, A, B, C, l, E, n, o, q, F, r, s d
	f = 0
	t = m.G0
	g = 32
	c = t - g
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841392
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = y
	z = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+16)) = z
	h = 8
	w = m.G0
	b = w - g
	m.G0 = b
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c+h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = B
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = C
	x = Fn32949(m, b+24, b+16, b+h)
	a = m.M
	if x != 0 {
		e = f
	} else {
		switch l0 + 1 {
		case 0:
			k = b + 8
			q = Fn29860(m, k, b+24)
			a = m.M
			F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
			*D(p.Add(a, u(b))) = F
			r = Fn29860(m, k, b)
			a = m.M
			s = d(0)
			e = base.F64_le(q, r) & (base.F64_gt(q, s) & base.F64_ge(r, s))
		default:
			e = f
		case 2:
			j = b + 16
			l = Fn29860(m, j, b+24)
			a = m.M
			E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*D(p.Add(a, u(b))) = E
			n = Fn29860(m, j, b)
			a = m.M
			o = d(0)
			e = base.F64_le(n, o) & base.F64_le(n, l) & base.F64_lt(l, o)
		}
	}
	m.G0 = b + 32
	m.G0 = c + 32
	return e
}
func Fn33102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, f, g, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = b + i(u(c)>>2)&1073741820
	f = *I(p.Add(a, v(u(l1))+8))
	if f != b {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = g + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn33116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, f, g, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = b + i(u(c)>>2)&1073741820
	f = *I(p.Add(a, v(u(l1))+8))
	if f != b {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = g + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn33340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, b, f, g, c, q, r, h i
	var s, t, w, x, y, z d
	j = base.AtomicLoad32_8u(m, i(0), i(18367792))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18367792)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367784, 8))) = 4636737291354636288
	Fn8949(m, 18367792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	e = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = w
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = x
	f = b + 40
	g = b + 32
	c = Fn29573(m, b+8, f, g, b+24, b+16)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, 18367784, 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, u(c))) = base.F64_mul(y, z)
	q = Fn29574(m, f, g, c)
	a = m.M
	if q == e {
		h = e
		goto c
	}
	r = Fn29574(m, b+24, b+16, c)
	a = m.M
	h = r
c:
	m.G0 = b + 48
	return h
b:
	return 0
}
func Fn33399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33401(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn33436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, h, c, d, e i
	var k, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = base.I32_div_s(g-b, i(-24))
	c = h + -1
	d = base.I32_rem_s(f+l2, c)
	e = b + (0-(d+d>>31&c))*24
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8))) = l
	return 1
}
func Fn33437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, h, k, b, l, e, f, g i
	var n, o j
	c = 16
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = 24
	l = base.I32_div_s(k-d, b)
	e = l + -1
	f = base.I32_rem_s(h+l2, e)
	g = d + f>>31&e*b + f*b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = o
	return 1
}
func Fn33438(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn33420(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn33420(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn33420(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn33420(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn33495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33504(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn33507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33526(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn33508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33527(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn33538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn33633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(26))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*26)*152
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn33738(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = Fn9036(m, 36)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9962936
	d = Fn33746(m, b+4, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = -1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, u(b))) = 10842332
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842356
	*I(p.Add(a, v(u(b))+12)) = 10842376
	Fn9040(m, b, 10842240, 16252)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn33749(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 36)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn33748(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10842240, 16252)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn33757(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = Fn9036(m, 36)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9962936
	d = Fn33760(m, b+4, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = -1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, u(b))) = 10842472
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842496
	*I(p.Add(a, v(u(b))+12)) = 10842516
	Fn9040(m, b, 10842384, 16253)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn33763(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 36)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn33762(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10842384, 16253)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn33888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g i
	Fn34054(m, l0+4, l1, l2, l3, l4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto c
	}
	return
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = f + 1
	Fn34054(m, b, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = b + 24
	goto b
}
func Fn33934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, d, g, b, h, j, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = e + f*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < d {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		b = g + d*24
	} else {
		b = c + 4
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k + -1
}
func Fn33951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn33936(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn33936(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn33936(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn33936(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn33962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33971(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn33974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33993(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn33975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn33994(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn34005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn34239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(40))
	c = b + 40
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -40
a:
	e = Fn34245(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn34476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn34461(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn34461(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn34461(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn34461(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn34487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn34496(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn34499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn34518(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn34500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn34519(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn34530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn34622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn34608(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn34608(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn34608(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn34608(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn34633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn34642(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn34645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn34664(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn34646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	Fn34665(m, a+8, l0, l1, 9958345, a+4, a+3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 20
}
func Fn34676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, h, k, d i
	var e j
	c = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = h
	d = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+24)) = d
	return
}
func Fn35020(m *base.Module, l0 int32) {
	b := m.M
	var d, e, a, c, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(b, v(u(l0))+4))
	a = e
a:
	c = a + 20
	if c == d {
		goto b
	}
	Fn34749(m, a+4, a+24)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	a = c
	goto a
b:
	Fn32344(m, l0+4, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
}
func Fn35034(m *base.Module, l0 int32) {
	b := m.M
	var d, e, a, c, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(b, v(u(l0))+4))
	a = e
a:
	c = a + 20
	if c == d {
		goto b
	}
	Fn34759(m, a+4, a+24)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	a = c
	goto a
b:
	Fn34332(m, l0+4, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
}
func Fn35144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != d {
		goto b
	}
	Fn35163(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	return
b:
	Fn35150(m, c, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = c + 24
d:
	if b == d {
		goto c
	}
	Fn35164(m, l1, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = b + 24
		goto d
	}
a:
	return
}
func Fn35147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	Fn35163(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == d {
		goto b
	}
	Fn35150(m, c, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = c + 24
c:
	if b == d {
		goto b
	}
	Fn35164(m, l1, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = b + 24
		goto c
	}
a:
	return
b:
	return
}
func Fn35166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, f, g i
	var h, k, l, n j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if e != 0 {
		Fn35146(m, l0, l1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		return
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = h
	c = 24
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, v(u(l0))+40)) = l
	d = 48
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = n
	f = 1
	*B(p.Add(a, v(u(l0))+56)) = b(f)
	return
}
func Fn35228(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn29284(m, a, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn35321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, a, d, f, b, g, h i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(c, v(u(l0))+4))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(c, u(a))) = l1
	b = f
a:
	g = base.B2i32(b == d)
	if b == d {
		goto b
	}
	h = Fn35323(m, a, b)
	c = m.M
	if h != 0 {
		b = b + 24
		goto a
	}
b:
	m.G0 = a + 16
	return g
}
func Fn35353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(25))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*25)*160
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(28))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*28)*144
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, f, g, j, q, e, h, r, c, s, t, k, l i
	var w, x, y, z d
	n = 0
	o = m.G0
	f = 16
	g = o - f
	m.G0 = g
	j = 15
	q = m.G0
	e = q - f
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(n)
	h = Fn35650(m, l0, l1, l2, g+j, e+j)
	a = m.M
	m.G0 = e + f
	if h != l1 {
		r = m.G0
		c = r - 16
		m.G0 = c
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
		x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		*D(p.Add(a, u(c))) = x
		s = Fn29370(m, c+8, c)
		a = m.M
		if s == 0 {
			y = *D(p.Add(a, v(u(c))+8))
			z = *D(p.Add(a, u(c)))
			k = base.F64_lt(y, z)
		} else {
			t = Fn29595(m, l2, h)
			a = m.M
			k = t
		}
		m.G0 = c + 16
		l = k ^ 1
	} else {
		l = 0
	}
	m.G0 = g + 16
	return l
}
func Fn35721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, a, d, f, b, g, h i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(c, v(u(l0))+4))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(c, u(a))) = l1
	b = f
a:
	g = base.B2i32(b == d)
	if b == d {
		goto b
	}
	h = Fn35723(m, a, b)
	c = m.M
	if h != 0 {
		b = b + 24
		goto a
	}
b:
	m.G0 = a + 16
	return g
}
func Fn35752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(25))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*25)*160
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(28))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*28)*144
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d, a, b, e, f, g, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	b = Fn35988(m, l0, l1, l2, a+15)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != l1 {
		goto b
	}
	c = 0
c:
	m.G0 = a + 16
	return c
b:
	f = Fn30381(m, l2, b)
	g = m.ExcPending
	if g == 0 {
		c = f ^ 1
		goto c
	}
a:
	return 0
}
func Fn36211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn36197(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn36197(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn36197(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn36197(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn36302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn36288(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn36288(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn36288(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn36288(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn36343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn36329(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn36329(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn36329(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn36329(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn36385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn36371(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn36371(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn36371(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn36371(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn36476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn36462(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn36462(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn36462(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn36462(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn36517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, Y, b, z, A, B, C, l, f, D, E, F i
	var G, H, n, K, Z, L, aa, g, o, d, q, r, s, N, ab, O i
	var P, Q, t, h, R, S, T, U, V, w, W, ac, X, ad i
	var ae, af, ag, ah, ai, aj j
	x = l1 - l0
	e = base.I32_div_s(x, i(20))
	if x < 21 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*20
c:
	if k < 0 {
		goto b
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	z = base.I32_div_s(c-l0, i(20))
	if e < 2 {
		goto a
	}
	A = i(u(e+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	l = C | B
	f = l0 + l*20
	D = C + 2
	if e <= D {
		n = f
		K = l
		goto d
	}
	E = f + 20
	F = Fn36503(m, l2, f, E)
	a = m.M
	if F != 0 {
		goto e
	}
	G = f
f:
	if F != 0 {
		goto g
	}
	H = l
h:
	n = G
	K = H
d:
	Z = Fn36503(m, l2, n, c)
	a = m.M
	if Z != 0 {
		goto a
	}
	L = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = af
	o = c
	q = n
	s = K
	g = o
	d = q
	r = s
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	N = 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ab
	O = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = ah
	if A < r {
		goto j
	}
	P = 1
	Q = r << (uint(P) % 32)
	t = Q | P
	h = l0 + t*20
	R = Q + 2
	if e <= R {
		w = h
		W = t
		goto k
	}
	S = h + 20
	T = Fn36503(m, l2, h, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = h
m:
	if T != 0 {
		goto n
	}
	V = t
o:
	w = U
	W = V
k:
	ac = Fn36503(m, l2, w, b+8)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = W
		g = o
		d = q
		r = s
		goto i
	}
j:
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = ai
	X = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = ad
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aj
a:
	m.G0 = b + 32
	k = k + -1
	c = c + -20
	goto c
b:
	return
e:
	G = E
	goto f
g:
	H = D
	goto h
l:
	U = S
	goto m
n:
	V = R
	goto o
}
func Fn36641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, l, n, o, q, e, r, g, s, t, c, d, w, h, x i
	var y, z, A, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if k != f {
		goto a
	}
	l = Fn12001(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = f
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1040, 1))) = b(g)
	s = *I(p.Add(a, v(u(e))+76))
	if s == g {
		goto c
	}
	t = *I(p.Add(a, v(u(e))+64))
	c = r
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	if d == t {
		goto c
	}
	w = i(*B(p.Add(a, v(u(c))+488)))
	h = 2
	x = w | h
	*B(p.Add(a, v(u(c))+488)) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	z = y | h
	*B(p.Add(a, v(u(d))+56)) = b(z)
	A = *I(p.Add(a, v(u(d))+8))
	c = A
	goto e
b:
	return j
a:
	j = 0
	goto b
d:
	return 0
c:
	goto a
}
func Fn36642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, h, c, d, j, f, k, l, n, o i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1040, 1))) = b(e)
	g = *I(p.Add(a, v(u(l0))+76))
	if g == e {
	} else {
		h = *I(p.Add(a, v(u(l0))+64))
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
			if d == h {
				break
			}
			j = i(*B(p.Add(a, v(u(c))+488)))
			f = 2
			k = j | f
			*B(p.Add(a, v(u(c))+488)) = b(k)
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
			n = l | f
			*B(p.Add(a, v(u(d))+56)) = b(n)
			o = *I(p.Add(a, v(u(d))+8))
			c = o
			continue
			break
		}
	}
	return
}
func Fn36649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, l, n, o, q, e, r, g, s, t, c, d, w, h, x i
	var y, z, A, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if k != f {
		goto a
	}
	l = Fn12001(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = f
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1040, 1))) = b(g)
	s = *I(p.Add(a, v(u(e))+76))
	if s == g {
		goto c
	}
	t = *I(p.Add(a, v(u(e))+64))
	c = r
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	if d == t {
		goto c
	}
	w = i(*B(p.Add(a, v(u(c))+488)))
	h = 2
	x = w | h
	*B(p.Add(a, v(u(c))+488)) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	z = y | h
	*B(p.Add(a, v(u(d))+56)) = b(z)
	A = *I(p.Add(a, v(u(d))+8))
	c = A
	goto e
b:
	return j
a:
	j = 0
	goto b
d:
	return 0
c:
	goto a
}
func Fn36993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	j := m.M
	var c, a, b, d, f, e, k, g, h i
	_ = k
	c = *I(p.Add(j, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a = l0
	b = (l1 - l0) >> 2
	for {
		if b == 0 {
			break
		}
		d = i(u(b) >> 1)
		f = a + d<<2
		e = *I(p.Add(j, base.MemoryEA(m, v(u(f)), 0, 4)))
		k = base.B2i32(u(c) < u(e))
		if u(c) < u(e) {
			g = d
		} else {
			g = b + (d ^ -1)
		}
		if u(c) < u(e) {
			h = a
		} else {
			h = f + 4
		}
		a = h
		b = g
		continue
		break
	}
	return a
}
func Fn37001(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn37000(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10887788, 16636)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn37141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, a, b, f, d i
	var g j
	e = m.G0
	a = e - 16
	m.G0 = a
	if l0 == l1 {
		d = l1
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
		*I(p.Add(c, v(u(a))+8)) = l0
		g = *J(p.Add(c, v(u(a))+8))
		*J(p.Add(c, u(a))) = g
		b = l0 + 24
		for {
			if b == l1 {
				break
			}
			f = Fn37144(m, a, b)
			c = m.M
			if f != 0 {
				break
			}
			b = b + 24
			continue
			break
		}
		d = b
	}
	m.G0 = a + 16
	return d
}
func Fn37294(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
	for {
		if b == f {
			break
		}
		d = b + -4
		*I(p.Add(a, v(u(l0))+8)) = d
		b = d
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn37343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, f i
	var g, h, k, l j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if e != 0 {
		Fn30850(m, l0, l1)
		a = m.M
		Fn30851(m, l0, l1)
		a = m.M
		return
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = g
	c = 16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = k
	d = 40
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	f = 1
	*B(p.Add(a, v(u(l0))+48)) = b(f)
	return
}
func Fn37362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, a, b, f, d i
	var g j
	e = m.G0
	a = e - 16
	m.G0 = a
	if l0 == l1 {
		d = l1
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
		*I(p.Add(c, v(u(a))+8)) = l0
		g = *J(p.Add(c, v(u(a))+8))
		*J(p.Add(c, u(a))) = g
		b = l0 + 24
		for {
			if b == l1 {
				break
			}
			f = Fn37365(m, a, b)
			c = m.M
			if f != 0 {
				break
			}
			b = b + 24
			continue
			break
		}
		d = b
	}
	m.G0 = a + 16
	return d
}
func Fn37445(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
	for {
		if b == f {
			break
		}
		d = b + -4
		*I(p.Add(a, v(u(l0))+8)) = d
		b = d
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn37520(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn30681(m, a, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn37640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	a = l0
a:
	e = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	g = Fn37622(m, a, f)
	c = m.M
	if g^1 == 0 {
		a = a + 44
		goto a
	}
b:
	m.G0 = b + 16
	return e
}
func Fn37714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	a = l0
a:
	e = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	f = Fn37715(m, b+12, a)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f == 0 {
		a = a + 44
		goto a
	}
b:
	m.G0 = b + 16
	return e
c:
	return 0
}
func Fn37952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	var e, f j
	b = Fn9036(m, 32)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889120
	*I(p.Add(a, v(u(b))+4)) = 10889100
	*I(p.Add(a, u(b))) = 10889076
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	f = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = base.I64_rotl(f, j(32))
	Fn9040(m, b, 10888964, 16909)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn37957(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn37956(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10888964, 16909)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn39757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 1))))
	if d != 0 {
		goto b
	}
	e = i(*B(p.Add(a, v(u(b))+33)))
	if e != 1 {
		goto c
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10889380
	Fn9040(m, c, 10755200, 3542)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = Fn39810(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn39761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 1))))
	if d != 0 {
		goto b
	}
	e = i(*B(p.Add(a, v(u(b))+33)))
	if e != 1 {
		goto c
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10889380
	Fn9040(m, c, 10755200, 3542)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = Fn39824(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn39763(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn30681(m, a, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn39914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, g, h, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = e
	for {
		if b == l1 {
			break
		}
		if b+-24 == l1 {
			break
		}
		c = b + -48
		if c == l1 {
			break
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		g = Fn30875(m, 0-l3, c, l4, l5, f)
		a = m.M
		if g == 0 {
			break
		}
		h = *I(p.Add(a, u(l2)))
		d = h + -24
		*I(p.Add(a, u(l2))) = d
		b = d
		continue
		break
	}
	return
}
func Fn39915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, c, e, b, f, g i
	var h, l, n d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = j + 1
	e = k
c:
	if e == l2 {
		goto a
	}
	b = e + 24
	if b == l2 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	switch l4 + 1 {
	case 0:
		goto d
	default:
		f = 0
	case 2:
		goto e
	}
b:
	g = f
f:
	if g != 0 {
		*I(p.Add(a, u(l3))) = c
		*I(p.Add(a, u(l1))) = b
		c = c + 1
		e = b
		goto c
	}
a:
	return
d:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 40, 8)))
	f = base.F64_gt(h, n)
	goto b
e:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_lt(h, l) != 0 {
		f = 1
		goto b
	}
	g = 0
	goto f
}
func Fn39916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var j, a, e, c, f, g i
	var h, k, l d
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a = j
c:
	if a == l1 {
		goto a
	}
	if a+-24 == l1 {
		goto a
	}
	e = a + -48
	if e == l1 {
		goto a
	}
	h = *D(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8)))
	switch 0 - l3 + 1 {
	case 0:
		goto d
	default:
		c = 0
	case 2:
		goto e
	}
b:
	f = c
f:
	if f != 0 {
		g = a + -24
		*I(p.Add(b, u(l2))) = g
		a = g
		goto c
	}
a:
	return
d:
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 40, 8)))
	c = base.F64_gt(h, l)
	goto b
e:
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 16, 8)))
	if base.F64_lt(h, k) != 0 {
		c = 1
		goto b
	}
	f = 0
	goto f
}
func Fn40142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var L, o, N, c, O, h i
	var P, k, Q, q, R, S, w, x, T, y, z, A, B, r, e, f d
	var C, b, E, g, F, G, l, H, s, I, K, n, U d
	var t j
	L = m.G0
	o = L - 16
	m.G0 = o
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = P
	N = m.G0
	c = N - 32
	m.G0 = c
	k = Fn40156(m, l2, l1)
	a = m.M
	Q = Fn40156(m, l2, l3)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = Q
	*J(p.Add(a, v(u(c))+8)) = 0
	O = Fn29370(m, c+24, c+8)
	a = m.M
	if O != 0 {
		r = k
		goto b
	}
	q = Fn40156(m, l3, l1)
	a = m.M
	Fn40157(m, c+8, l1, l2, l3)
	a = m.M
	R = *D(p.Add(a, v(u(c))+16))
	S = Fn11986(m, R)
	a = m.M
	w = *D(p.Add(a, v(u(c))+24))
	x = *D(p.Add(a, v(u(c))+8))
	T = Fn11986(m, x)
	a = m.M
	if base.F64_gt(base.F64_div(base.F64_mul(k, T), w), d(0)) == 0 {
		goto c
	}
	if base.F64_gt(base.F64_div(base.F64_mul(q, S), w), d(0)) == 0 {
		goto c
	}
	y = Fn11987(m, x)
	a = m.M
	z = base.F64_mul(k, y)
	A = base.F64_mul(z, base.F64_sub(y, z))
	r = base.F64_div(A, base.F64_add(base.F64_sqrt(base.F64_sub(d(0.25), A)), d(0.5)))
b:
	m.G0 = c + 32
	e = base.F64_sqrt(r)
	t = base.I64_reinterpret_f64(e)
	h = base.I32_wrap_i64(j(v(t)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto e
	}
	if h+-1072693248|base.I32_wrap_i64(t) != 0 {
		goto f
	}
	n = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	U = *D(p.Add(a, u(l0)))
	m.G0 = o + 16
	return base.F64_mul(U, base.F64_add(n, n))
c:
	if base.F64_lt(q, k) != 0 {
		goto g
	}
	B = k
h:
	r = B
	goto b
g:
	B = q
	goto h
e:
	if 1071644671 < u(h) {
		goto i
	}
	if u(h+-1048576) < 1044381696 {
		K = e
		goto d
	}
	f = base.F64_mul(e, e)
	n = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto a
f:
	n = base.F64_div(d(0), base.F64_sub(e, e))
	goto a
d:
	n = K
	goto a
i:
	C = d(1)
	b = base.F64_mul(base.F64_sub(C, base.F64_abs(e)), d(0.5))
	E = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), C))
	g = base.F64_sqrt(b)
	if u(h) < 1072640819 {
		goto j
	}
	F = base.F64_add(base.F64_mul(g, E), g)
	s = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(F, F), d(-6.123233995736766e-17)))
k:
	if t < 0 {
		goto l
	}
	I = s
m:
	K = I
	goto d
j:
	G = d(0.7853981633974483)
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	H = base.F64_div(base.F64_sub(b, base.F64_mul(l, l)), base.F64_add(g, l))
	s = base.F64_add(base.F64_sub(base.F64_sub(G, base.F64_add(l, l)), base.F64_sub(base.F64_mul(base.F64_add(g, g), E), base.F64_sub(d(6.123233995736766e-17), base.F64_add(H, H)))), G)
	goto k
l:
	I = base.F64_neg(s)
	goto m
}
func Fn40168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f, g, h, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = e
	for {
		if b == l1 {
			break
		}
		if b+-24 == l1 {
			break
		}
		c = b + -48
		if c == l1 {
			break
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		g = Fn32925(m, 0-l3, c, l4, l5, f)
		a = m.M
		if g == 0 {
			break
		}
		h = *I(p.Add(a, u(l2)))
		d = h + -24
		*I(p.Add(a, u(l2))) = d
		b = d
		continue
		break
	}
	return
}
func Fn40169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, c, e, b, f, g i
	var h, l, n d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = j + 1
	e = k
c:
	if e == l2 {
		goto a
	}
	b = e + 24
	if b == l2 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	switch l4 + 1 {
	case 0:
		goto d
	default:
		f = 0
	case 2:
		goto e
	}
b:
	g = f
f:
	if g != 0 {
		*I(p.Add(a, u(l3))) = c
		*I(p.Add(a, u(l1))) = b
		c = c + 1
		e = b
		goto c
	}
a:
	return
d:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 40, 8)))
	f = base.F64_gt(h, n)
	goto b
e:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_lt(h, l) != 0 {
		f = 1
		goto b
	}
	g = 0
	goto f
}
func Fn40170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var j, a, e, c, f, g i
	var h, k, l d
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a = j
c:
	if a == l1 {
		goto a
	}
	if a+-24 == l1 {
		goto a
	}
	e = a + -48
	if e == l1 {
		goto a
	}
	h = *D(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8)))
	switch 0 - l3 + 1 {
	case 0:
		goto d
	default:
		c = 0
	case 2:
		goto e
	}
b:
	f = c
f:
	if f != 0 {
		g = a + -24
		*I(p.Add(b, u(l2))) = g
		a = g
		goto c
	}
a:
	return
d:
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 40, 8)))
	c = base.F64_gt(h, l)
	goto b
e:
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 16, 8)))
	if base.F64_lt(h, k) != 0 {
		c = 1
		goto b
	}
	f = 0
	goto f
}
func Fn40304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e i
	d = m.G0
	a = d - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = -4616189618054758400
	c = Fn40313(m, l0, l2*l1, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(b, v(u(c))+12)) = l1
	m.G0 = a + 16
	return c
}
func Fn40307(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn29284(m, a, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn40312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	var e, f j
	b = Fn9036(m, 32)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10890464
	*I(p.Add(a, v(u(b))+4)) = 10890444
	*I(p.Add(a, u(b))) = 10890420
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	f = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = base.I64_rotl(f, j(32))
	Fn9040(m, b, 10890312, 16942)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn40318(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn40317(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10890312, 16942)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn40349(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn29284(m, a, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn40408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e j
	var d, f i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	d = 0
	*B(p.Add(a, v(u(l0))+20)) = b(d)
	*I(p.Add(a, v(u(l0))+16)) = d
	*B(p.Add(a, v(u(l0))+12)) = b(d)
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(l0))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = c
	Fn40753(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn40414(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, h, j, k, d, l, e, f i
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = g
	c = 0
a:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == h {
		return c
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 44, 4)))
	d = m.T0[k].(func(*base.Module, i) i)(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = d + -1
	if u(d) < u(e) {
		goto c
	}
	f = e
d:
	a = a + 20
	c = f + c
	goto a
b:
	return 0
c:
	f = 0
	goto d
}
func Fn40452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e j
	var d, f i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	d = 0
	*B(p.Add(a, v(u(l0))+20)) = b(d)
	*I(p.Add(a, v(u(l0))+16)) = d
	*B(p.Add(a, v(u(l0))+12)) = b(d)
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(l0))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = c
	Fn40500(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn40458(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, h, j, k, d, l, e, f i
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = g
	c = 0
a:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == h {
		return c
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 44, 4)))
	d = m.T0[k].(func(*base.Module, i) i)(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = d + -1
	if u(d) < u(e) {
		goto c
	}
	f = e
d:
	a = a + 20
	c = f + c
	goto a
b:
	return 0
c:
	f = 0
	goto d
}
func Fn40523(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
	for {
		if b == f {
			break
		}
		d = b + -16
		*I(p.Add(a, v(u(l0))+8)) = d
		b = d
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40541(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, c, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = Fn9012(m, 376)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	*I(p.Add(a, u(d))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if e == c {
	} else {
		Fn9018(m, e, 376)
		a = m.M
	}
	m.G0 = b + 16
	return d
}
func Fn40543(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, d, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn9012(m, 376)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, u(c))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if e == d {
	} else {
		Fn9018(m, e, 376)
		a = m.M
	}
	m.G0 = b + 16
	return c
}
func Fn40560(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn40559(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10890776, 16958)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn40647(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h i
	_ = g
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a = 0
a:
	if d*24 == a {
		goto b
	}
	c = l0 + 8 + a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	a = a + 24
	goto a
b:
	return l0
c:
	return 0
}
func Fn40659(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
	for {
		if b == f {
			break
		}
		d = b + -16
		*I(p.Add(a, v(u(l0))+8)) = d
		b = d
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40777(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
	for {
		if b == f {
			break
		}
		d = b + -16
		*I(p.Add(a, v(u(l0))+8)) = d
		b = d
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, e i
	var f, g, h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	Fn40794(m, l0, b, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = g
	h = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(l1))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = j
	m.G0 = b + 32
	return
}
func Fn40796(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, c, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = Fn9012(m, 376)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	*I(p.Add(a, u(d))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if e == c {
	} else {
		Fn9018(m, e, 376)
		a = m.M
	}
	m.G0 = b + 16
	return d
}
func Fn40798(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, d, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn9012(m, 376)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, u(c))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if e == d {
	} else {
		Fn9018(m, e, 376)
		a = m.M
	}
	m.G0 = b + 16
	return c
}
func Fn40899(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h i
	_ = g
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a = 0
a:
	if d*24 == a {
		goto b
	}
	c = l0 + 8 + a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	a = a + 24
	goto a
b:
	return l0
c:
	return 0
}
func Fn40913(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
	for {
		if b == f {
			break
		}
		d = b + -16
		*I(p.Add(a, v(u(l0))+8)) = d
		b = d
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40997(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn29284(m, a, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn41233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == e {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
		if f != g {
			b = c
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
			if h != j {
				b = c
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				if -1 < k {
					b = c
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
					if l < 0 {
						b = c
					} else {
						n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
						o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
						b = base.B2i32(n == o)
					}
				}
			}
		}
	}
	return b
}
func Fn41493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, d, f, g i
	var h, k j
	e = m.G0
	b = e - 16
	m.G0 = b
	c = 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	f = Fn34143(m, b, l2, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = b + 16
	return f ^ 1
}
func Fn41569(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	b = m.G0
	a = Fn9036(m, 20)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn30681(m, a, l1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9040(m, a, 10755152, 16196)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn41836(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 44)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn41835(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10891752, 16985)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn41901(m *base.Module) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = base.AtomicLoad32_8u(m, i(0), i(18372368))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 18372368)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372360, 8))) = 4580687790476533049
	Fn8949(m, 18372368)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18372360, 8)))
	return g
b:
	return d(0)
}
func Fn41915(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = Fn9036(m, 36)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9962936
	d = Fn41919(m, b+4, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = -1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, u(b))) = 10892384
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10892408
	*I(p.Add(a, v(u(b))+12)) = 10892428
	Fn9040(m, b, 10892248, 16991)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn41922(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 36)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn41921(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10892248, 16991)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn41934(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 32)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn41933(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10892456, 16992)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn41949(m *base.Module) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = base.AtomicLoad32_8u(m, i(0), i(18372384))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 18372384)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372376, 8))) = 4633260481411531256
	Fn8949(m, 18372384)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18372376, 8)))
	return g
b:
	return d(0)
}
func Fn41980(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 44)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn41979(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10893964, 16993)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn42106(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var B, x, b, C, o, q, E, F, G, H, c, I, e, J, r, s d
	var K, L, N, O, f, P, h, Q, t, w, R, S, T, U, g d
	var V, k, y, W, X, l, z, Y, Z, n, A, aa i
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = base.F64_add(x, x)
	V = m.G0
	k = V - 16
	m.G0 = k
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		if u(y) < 2146435072 {
			W = Fn11984(m, b, k)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			q = *D(p.Add(a, u(k)))
			switch W & 3 {
			default:
				E = Fn11985(m, q, o, 1)
				a = m.M
				c = E
			case 1:
				F = Fn11982(m, q, o)
				a = m.M
				c = F
			case 2:
				G = Fn11985(m, q, o, 1)
				a = m.M
				c = base.F64_neg(G)
			case 3:
				H = Fn11982(m, q, o)
				a = m.M
				c = base.F64_neg(H)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(y) < 1045430272 {
			c = b
		} else {
			C = Fn11985(m, b, d(0), 0)
			a = m.M
			c = C
		}
	}
	m.G0 = k + 16
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = base.F64_add(b, b)
	X = m.G0
	l = X - 16
	m.G0 = l
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(z) {
		if u(z) < 2146435072 {
			Y = Fn11984(m, e, l)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			s = *D(p.Add(a, u(l)))
			switch Y & 3 {
			default:
				K = Fn11985(m, s, r, 1)
				a = m.M
				f = K
			case 1:
				L = Fn11982(m, s, r)
				a = m.M
				f = L
			case 2:
				N = Fn11985(m, s, r, 1)
				a = m.M
				f = base.F64_neg(N)
			case 3:
				O = Fn11982(m, s, r)
				a = m.M
				f = base.F64_neg(O)
			}
		} else {
			f = base.F64_sub(e, e)
		}
	} else {
		if u(z) < 1045430272 {
			f = e
		} else {
			J = Fn11985(m, e, d(0), 0)
			a = m.M
			f = J
		}
	}
	m.G0 = l + 16
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = base.F64_add(b, e)
	Z = m.G0
	n = Z - 16
	m.G0 = n
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(A) {
		if u(A) < 2146435072 {
			aa = Fn11984(m, h, n)
			a = m.M
			t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			w = *D(p.Add(a, u(n)))
			switch aa & 3 {
			default:
				R = Fn11985(m, w, t, 1)
				a = m.M
				g = R
			case 1:
				S = Fn11982(m, w, t)
				a = m.M
				g = S
			case 2:
				T = Fn11985(m, w, t, 1)
				a = m.M
				g = base.F64_neg(T)
			case 3:
				U = Fn11982(m, w, t)
				a = m.M
				g = base.F64_neg(U)
			}
		} else {
			g = base.F64_sub(h, h)
		}
	} else {
		if u(A) < 1045430272 {
			g = h
		} else {
			Q = Fn11985(m, h, d(0), 0)
			a = m.M
			g = Q
		}
	}
	m.G0 = n + 16
	return base.F64_add(base.F64_mul(P, g), base.F64_add(base.F64_mul(I, f), base.F64_add(x, base.F64_mul(B, c))))
}
func Fn42275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, t, k, l, w, x, y, z, c, A, n, o, B, C, E, F d
	var e, G, H, q, I, J, K, L, N, O d
	var P, f, r, Q, R, g, s, S, h i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	P = m.G0
	f = P - 16
	m.G0 = f
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			Q = Fn11984(m, b, f)
			a = m.M
			k = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			l = *D(p.Add(a, u(f)))
			switch Q & 3 {
			default:
				w = Fn11985(m, l, k, 1)
				a = m.M
				c = w
			case 1:
				x = Fn11982(m, l, k)
				a = m.M
				c = x
			case 2:
				y = Fn11985(m, l, k, 1)
				a = m.M
				c = base.F64_neg(y)
			case 3:
				z = Fn11982(m, l, k)
				a = m.M
				c = base.F64_neg(z)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(r) < 1045430272 {
			c = b
		} else {
			t = Fn11985(m, b, d(0), 0)
			a = m.M
			c = t
		}
	}
	m.G0 = f + 16
	R = m.G0
	g = R - 16
	m.G0 = g
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			S = Fn11984(m, b, g)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			o = *D(p.Add(a, u(g)))
			switch S & 3 {
			default:
				B = Fn11982(m, o, n)
				a = m.M
				e = B
			case 1:
				C = Fn11985(m, o, n, 1)
				a = m.M
				e = base.F64_neg(C)
			case 2:
				E = Fn11982(m, o, n)
				a = m.M
				e = base.F64_neg(E)
			case 3:
				F = Fn11985(m, o, n, 1)
				a = m.M
				e = F
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(s) < 1044816030 {
			e = d(1)
		} else {
			A = Fn11982(m, b, d(0))
			a = m.M
			e = A
		}
	}
	m.G0 = g + 16
	h = l0 + 296
	G = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	H = *D(p.Add(a, u(l3)))
	q = base.F64_mul(c, c)
	I = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	J = *D(p.Add(a, v(u(h))+24))
	K = *D(p.Add(a, v(u(h))+16))
	L = *D(p.Add(a, v(u(h))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(base.F64_mul(G, H), base.F64_mul(base.F64_mul(c, e), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, I), J)), K)), L)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(e, N), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, base.F64_mul(c, O)))))
	return
}
func Fn42341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, f, b, g, q, c, r i
	var s, h, t, w, j, x, y, z, e, k, l, n, A d
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	g = 8
	h = d(0)
	q = m.G0
	c = q - f
	m.G0 = c
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
	w = Fn11987(m, t)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	j = d(1)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, u(c))) = base.F64_sub(j, x)
	y = Fn41973(m, c+g, l1+f, c)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0+296)), 0, 8)))
	e = base.F64_div(y, z)
	if base.F64_lt(e, h) != 0 {
		k = d(-1)
	} else {
		k = h
	}
	if base.F64_gt(e, d(0)) != 0 {
		l = j
	} else {
		l = k
	}
	if base.F64_gt(base.F64_abs(e), d(1)) != 0 {
		n = l
	} else {
		n = e
	}
	A = Fn11979(m, n)
	a = m.M
	m.G0 = c + 16
	*D(p.Add(a, v(u(b))+8)) = A
	Fn42343(m, l2, b+8, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn42593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, e, t, h, k, w, x, y, z, b, q, c, A, B, C, E d
	var l, r d
	var F, f, n, G, H, g, o, I i
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	F = m.G0
	f = F - 16
	m.G0 = f
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(n) {
		if u(n) < 2146435072 {
			G = Fn11984(m, e, f)
			a = m.M
			h = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			k = *D(p.Add(a, u(f)))
			switch G & 3 {
			default:
				w = Fn11982(m, k, h)
				a = m.M
				b = w
			case 1:
				x = Fn11985(m, k, h, 1)
				a = m.M
				b = base.F64_neg(x)
			case 2:
				y = Fn11982(m, k, h)
				a = m.M
				b = base.F64_neg(y)
			case 3:
				z = Fn11985(m, k, h, 1)
				a = m.M
				b = z
			}
		} else {
			b = base.F64_sub(e, e)
		}
	} else {
		if u(n) < 1044816030 {
			b = d(1)
		} else {
			t = Fn11982(m, e, d(0))
			a = m.M
			b = t
		}
	}
	m.G0 = f + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(s, d(0.5)), base.F64_add(b, d(1)))
	q = *D(p.Add(a, u(l3)))
	c = base.F64_mul(q, d(0.5))
	H = m.G0
	g = H - 16
	m.G0 = g
	o = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(o) {
		if u(o) < 2146435072 {
			I = Fn11984(m, c, g)
			a = m.M
			B = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			E = Fn11988(m, B, C, I&1)
			a = m.M
			l = E
		} else {
			l = base.F64_sub(c, c)
		}
	} else {
		if u(o) < 1044381696 {
			l = c
		} else {
			A = Fn11988(m, c, d(0), 0)
			a = m.M
			l = A
		}
	}
	m.G0 = g + 16
	r = base.F64_sub(q, l)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(r, r)
	return
}
func Fn42719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, c, b, f, g, h d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = d(1.01346)
	b = base.F64_div(e, c)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(f, base.F64_mul(base.F64_sub(g, base.F64_mul(h, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(b, d(1.2158542)), b), d(1))))), c))
	return
}
func Fn42980(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 44)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn42979(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10980696, 16987)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn42990(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 44)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn42989(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10980948, 16988)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn43020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, f, j, k, l, n, o, c, q, r, s, t, d i
	e = 1
	g = Fn36686(m, l0, l1, 0, e, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = e
		goto b
	}
	f = 1
	j = Fn36686(m, l0, l1, f, 2, 5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	l = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(l)
	n = *I(p.Add(a, v(u(l0))+44))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	c = o * 16
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto d
	}
	q = 15
	*B(p.Add(a, v(u(l0))+98)) = b(q)
c:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(t)
	d = 0
b:
	return d
a:
	return 0
d:
	if !(16777215 < u(c)) {
		r = 250
		*B(p.Add(a, v(u(l0))+98)) = b(r)
		goto c
	}
	s = 251
	*B(p.Add(a, v(u(l0))+98)) = b(s)
	goto c
}
func Fn43603(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, j, k, f, c, l, n, b, g, o, d, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10996820
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	if e == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[j].(func(*base.Module, i))(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	f = l0 + 3372
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3376, 4)))
	if c == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn43700(m, f, l)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn43700(m, f, n)
	a = m.M
	Fn9018(m, c, 20)
	a = m.M
c:
	b = l0 + 3264
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9018(m, g, o<<3)
	a = m.M
d:
	d = *I(p.Add(a, u(b)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = d
	q = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, d, q-d)
	a = m.M
e:
	return l0
b:
	return 0
}
func Fn43615(m *base.Module, l0 int32) int32 {
	var k u
	a := m.M
	var l, n, o, q, g, d, c, r, h, e, j, f, s, t i
	_ = t
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if o != 1 {
		goto a
	}
	q = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	d = g + 4
b:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 0
	e = c & 2147483647
	if e == 1 {
		goto c
	}
	j = c + -1
d:
	if e == 2147483647 {
		goto e
	}
	f = j
f:
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != s {
		goto b
	}
	if f != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	if -1 < c {
		goto a
	}
g:
	t = Fn9368(m, d, e)
	a = m.M
a:
	return l0
c:
	j = h
	goto d
e:
	f = h
	goto f
}
func Fn43751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6284, 4))) = 1
	c = Fn14690(m, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if l2 == 0 {
		b = c
		goto a
	}
	if c != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+1024))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f != 108 {
		b = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j
a:
	return b
b:
	return 0
}
func Fn43787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var b, d, e, f, g, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l1))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, u(l0))) = c
	if b == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43800(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+15)&-16
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn43897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var b, d, e, f, g, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l1))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, u(l0))) = c
	if b == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, c, d, e, f, g, b i
	_ = f
	a = Fn52214(m, l3, 67108864, 16)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a < 0 {
		goto b
	}
	d = Fn52077(m, l0+8, a, l5, 1, 0, 0, l4, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = 0
		goto c
	}
	f = Fn52215(m, a, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	b = 1
c:
	return b
a:
	return 0
}
func Fn43940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, b, j, d, k, l, n, o, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b < 1 {
		f = b
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, d, l1, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	e = b
d:
	f = e
b:
	return f
a:
	return 0
c:
	e = -1
	goto d
}
func Fn43941(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, e, f, g, h, c, k, l, n, o, q, d i
	var r j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	g = m.T0[f].(func(*base.Module, i, j) i)(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	r = j(*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i, j) i)(m, c, l1+r)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
b:
	return d
a:
	return 0
}
func Fn44011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, f, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	f = m.T0[j].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 4
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn44012(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11000608
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 68
	Fn43817(m, b+12)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn43818(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		Fn9018(m, e, 80)
		a = m.M
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn44157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, l i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1442, 1))))
	if c&16 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12912, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12960, 4)))
	if e != 0 {
		goto a
	}
b:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 8)))
	*J(p.Add(a, v(u(l1))+v(k[23]))) = n
	return 0
a:
	f = Fn45642(m, l1, 0, 1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn45643(m, l1, 1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return base.B2i32(f|h != 0)
	}
c:
	return 0
}
func Fn44179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, l, c, f, d, n, o, q, r, s, e, t, w, g, x i
	var y i
	_ = l
	h = Fn52671(m, l0+136, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	l = 11001932
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, 11001932, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	d = -12
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 11001932, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = o
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = c
	*I(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	s = 1
	*B(p.Add(a, v(u(l0))+8)) = b(s)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 11011844
	e = l0 + r
	*I(p.Add(a, v(u(l0))+44)) = e + 88
	*I(p.Add(a, v(u(l0))+40)) = e + 40
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	*I(p.Add(a, v(u(l0))+16)) = t & w
	g = *I(p.Add(a, k[24]))
	*I(p.Add(a, u(l0))) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 4)))
	y = *I(p.Add(a, k[25]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11001920
	*I(p.Add(a, u(l0))) = 11001800
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = 11001900
	return l0
}
func Fn44187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	var k j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(f)
	g = Fn44031(m, l0, l1, c, 13)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = c + 16
	return g
}
func Fn44190(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, k, d i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h + 1516
	Fn52178(m, 4117, 0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6330, 1))) = b(d)
	m.G0 = c + 16
	return d
}
func Fn44550(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = l0 + -132
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = l0 + -128
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-124)), 0, 1))))
		if e != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, u(c))) = 0
	}
	return b
}
func Fn44714(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11000608
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 68
	Fn43817(m, b+12)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn43818(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		Fn9018(m, e, 80)
		a = m.M
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn44811(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn44854(m *base.Module) {
	a := m.M
	var e, l, c, f, g, h, n, o i
	var d, q, r, s, t j
	_ = n
	e = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18380640, 1))) = b(e)
	*I(p.Add(a, k[26])) = e
	base.MemoryFill(m, i(18380644), i(0), i(36))
	l = m.G0
	c = l - 32
	f = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	g = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	h = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	q = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, 18380644, 0, 8))) = q
	r = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, 18380652, 0, 8))) = r
	s = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, 18380660, 0, 8))) = s
	t = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, 18380668, 0, 8))) = t
	n = Fn9255(m, 18788, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn44947(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 35, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+24))
				f = *I(p.Add(b, v(u(a))+32))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, o, q, e, r, s, f, c, t, w, x, y, z, A, g i
	var h, C, D, E, F, G i
	var H, l j
	_ = F
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if n != 1 {
		goto a
	}
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	q = *I(p.Add(a, v(u(l1))+v(k[21])))
	if q < d {
		goto b
	}
	e = l1 + 4604
c:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+s*36)), 0, 4)))
	if f != 0 {
		goto d
	}
	h = 1
e:
	if h != 0 {
		goto a
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(C)
a:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if D != 1 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1792, 4)))
	if E == 2 {
		goto g
	}
f:
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(504), 4))), base.Ui32(i(1))))
	Fn23831(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
g:
	return
d:
	c = f + 280
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if t != 0 {
		g = d
		goto i
	}
	w = *I(p.Add(a, v(u(c))+152))
	if w != 2 {
		goto j
	}
	x = *I(p.Add(a, v(u(c))+104))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, v(u(c))+56))
	A = *I(p.Add(a, v(u(c))+84))
	l = base.I64_extend_i32_s(y + z - A)
k:
	g = base.B2i32(l == 0)
i:
	h = g
	goto e
b:
	e = o
	goto c
j:
	H = *J(p.Add(a, v(u(c))+64))
	l = H
	goto k
h:
	return
}
func Fn45056(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn44197(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+12)) = b
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		goto a
	}
	d = c << 2
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, h, i(0), d)
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return
c:
	return
}
func Fn45190(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn45260(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, k, l, n, o, q, e, g, d, h, b, j, r, s, t i
	var w, x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15219(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15219(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			q = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if g == 0 {
			b = e
		} else {
			d = g
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				if h != 0 {
					d = h
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
		}
		j = *I(p.Add(a, u(l0)))
		if b == 0 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15219(m, j, r)
			a = m.M
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15219(m, j, s)
			a = m.M
			t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < t {
			} else {
				w = *I(p.Add(a, v(u(b))+16))
				x = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, w, x&2147483647)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
	}
	return l0
}
func Fn45548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, j, c, k, l, n, d, o, q i
	_, _, _, _ = e, g, k, o
	e = Fn9696(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 12
	g = Fn9696(m, l0+b, l1+b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = j
	c = 28
	k = Fn9696(m, l0+c, l1+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = n
	d = 44
	o = Fn9696(m, l0+d, l1+d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn45716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, j, k, d, e, l, n, o, q i
	_ = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16040, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	e = k + i(u(d)>>3)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = l & base.I32_rotl(i(-2), d&7)
	*B(p.Add(a, u(e))) = b(n)
	o = Fn45709(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn45724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, b, g, d i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = Fn45753(m, l0, (l3-l2)>>2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if e != 0 {
		goto b
	}
	b = l2
c:
	Fn45722(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = b + 4
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn45936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, k, b i
	var e, l j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))))
	if f&96 != 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+16))
	if g == 0 {
		b = c
		goto a
	}
	e = *J(p.Add(a, v(u(d))+32))
	if e == 0 {
		b = c
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1056, 8))) = e
	l = j(*U(p.Add(a, v(u(d))+24)))
	h = Fn45934(m, l0, l0+540, e-l)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = h
a:
	return b
b:
	return 0
}
func Fn45982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k i
	if l1 != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
			if g != 1 {
			} else {
				h = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(h)
			}
		} else {
			d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
			f = d & (e ^ -1)
			*B(p.Add(a, u(c))) = b(f)
		}
		j = Fn11014(m, l1, l2)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return base.B2i32(j != 0)
	}
	return 1
}
func Fn46007(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46043(m *base.Module) {
	var a, b, c, d, e, f, g, h i
	_, _, _, _ = a, c, e, g
	a = Fn9646(m, 18385268, 536813)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn9255(m, 19129, 0, 1024)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9255(m, 19130, 0, 1024)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19131, 0, 1024)
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn46060(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46092(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46100(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46107(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46129(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46136(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46173(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46176(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46179(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46183(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46186(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46189(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46192(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46197(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46200(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46203(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn46618(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn47086(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g, h, j, k i
	Fn46854(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn46874(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn46892(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn47088(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47010(m, l0)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47070(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn47038(m, l0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn46906(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47089(m, l0)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46982(m, l0)
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn47124(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn48458(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 40, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 0
	e = Fn48459(m, a, b, b, l0, 1, l1)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48532(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 40, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 0
	e = Fn48533(m, a, b, b, l0, 1, l1)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, g, b, w, k, x, y, z, A, C, c, D, l, E, n, F i
	var G, d, o, e, K, q i
	var r, s, f, L j
	t = m.G0
	g = 32
	b = t - g
	m.G0 = b
	w = Fn9478(m, l2)
	a = m.M
	k = b + 24
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = r
	*I(p.Add(a, u(k))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = r
	x = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(x)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(w)
	Fn17639(m, b+4, l1, b+8)
	a = m.M
	y = *I(p.Add(a, v(u(b))+4))
	m.G0 = b + g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	A = *I(p.Add(a, u(l1)))
	if y != z+A*48 {
		C = m.G0
		c = C - 32
		m.G0 = c
		D = Fn9478(m, l2)
		a = m.M
		l = c + 16
		s = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = s
		*I(p.Add(a, u(l))) = l2
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		E = 1029
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(E)
		*J(p.Add(a, u(c))) = base.I64_extend_i32_u(D)
		Fn17639(m, c+28, l1, c)
		a = m.M
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		F = *I(p.Add(a, v(u(l1))+16))
		G = *I(p.Add(a, u(l1)))
		if n == F+G*48 {
			d = m.G1
			o = d + 400
			f = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(d+416)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(d+408)), 0, 8))) = f
			e = o
		} else {
			e = n + 24
		}
		m.G0 = c + 32
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
		if K&1 == 0 {
			q = 1
		} else {
			L = *J(p.Add(a, u(e)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = L
			q = 0
		}
		return q
	}
	return 1
}
func Fn48853(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, k, l, n, o, e, g, d, h, b, j, q, r, s, t i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if g == 0 {
			b = e
		} else {
			d = g
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				if h != 0 {
					d = h
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
		}
		j = *I(p.Add(a, u(l0)))
		if b == 0 {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46572(m, j, q)
			a = m.M
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46572(m, j, r)
			a = m.M
			s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < s {
			} else {
				t = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, t)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
	}
	return l0
}
func Fn49599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, k, l, n, o, q, r, s i
	var t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	t = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-48)), 0, 4)))
	b = l0 + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	r = m.T0[q].(func(*base.Module, i, i, j, i) i)(m, l0, l1, t, l)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
}
func Fn50223(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn50422(m *base.Module, l0 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 8)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn50471(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9706912, 4139)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn50587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = 1
	*J(p.Add(a, v(u(l1))+4)) = 8589934593
	j = Fn12400(m, l1+24, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 16043876
		return 0
	}
a:
	return 0
}
func Fn50674(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, e, f, g, h, j, k, l, n, o, q i
	var c, r, s d
	b = l0 + -32
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	c = base.F64_neg(l1)
c:
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4)))
	r = m.T0[k].(func(*base.Module, i) d)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 164, 4)))
	s = m.T0[o].(func(*base.Module, i) d)(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return base.F64_mul(base.F64_add(c, r), s)
	}
a:
	return d(0)
b:
	c = l1
	goto c
}
func Fn50675(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, f, g, h, j, k, l, n, o, q, r i
	var s, t, c, e d
	b = l0 + -32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4)))
	s = m.T0[g].(func(*base.Module, i) d)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4)))
	t = m.T0[k].(func(*base.Module, i) d)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.F64_sub(base.F64_div(l1, s), t)
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 172, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	e = base.F64_neg(c)
c:
	return e
a:
	return d(0)
b:
	e = c
	goto c
}
func Fn50683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, e, f, g, h, j, k i
	var l d
	_, _ = e, j
	c = m.G0
	a = c - 368
	m.G0 = a
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = Fn65638(m, l, a+16, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn41845(m, l0+8, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn29411(m, g, a+16)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 368
		return
	}
a:
	return
}
func Fn51219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn51224(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 56
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn51225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, c, h, e, k, l, n, o, q, r i
	var s j
	_ = k
	f = m.G0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	d = 4
	c = Fn29655(m, l0+d, l1+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 16
	k = Fn29655(m, l0+e, l1+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn51244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, c, h, e, k, l, n, o, q, r i
	var s j
	_ = k
	f = m.G0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	d = 4
	c = Fn51251(m, l0+d, l1+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 20
	k = Fn51251(m, l0+e, l1+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn51295(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn51877(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, h, j i
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(e)
	f = *I(p.Add(a, v(u(c))+4))
	Fn14731(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4))) = 0
a:
	Fn9018(m, l0, 4)
	a = m.M
	return
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn51949(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, k, l, d i
	var n j
	_, _ = g, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1716, 1))) = b(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6232, 1))) = b(f)
	g = Fn46843(m, l0+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn46335(m, l0+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto b
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1440, 8))) = n
b:
	return l0
a:
	return 0
}
func Fn52066(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_, _ = d, f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(l0))+132)) = -1
	d = Fn52094(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b < 0 {
		goto c
	}
	f = Fn52215(m, b, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, v(u(l0))+124))
	Fn9058(m, h)
	a = m.M
	j = *I(p.Add(a, v(u(l0))+128))
	Fn9058(m, j)
	a = m.M
b:
	return
a:
	return
}
func Fn52200(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, d, e, f, k, c, g i
	if l0 == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if -1 < h {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			Fn9058(m, j)
			a = m.M
		}
		b = l0 + 816
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if d == 0 {
		} else {
			e = 0
			*I(p.Add(a, u(b))) = e
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
			f = 18399584
			*I(p.Add(a, v(u(b))+8)) = f
			*I(p.Add(a, v(u(b))+4)) = f
			k = *I(p.Add(a, v(u(b))+16))
			*I(p.Add(a, v(u(b))+12)) = k
			c = d
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, c)
				a = m.M
				if g != 0 {
					c = g
					continue
				}
				break
				break
			}
		}
		Fn9058(m, l0)
		a = m.M
	}
	return
}
func Fn52332(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn52332(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn52332(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn52332(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn52332(m, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+16))
			s = *I(p.Add(a, v(u(l0))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn52398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, h, b, j, d, k, e, l, n, o, f i
	_ = j
	c = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if g != c {
		f = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	j = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	d = l0 + 12
c:
	k = *I(p.Add(a, v(u(l0))+16))
	if b < 0 {
		goto d
	}
	e = b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = Fn3120(m, l1, l2, d, e, l, 9491600, l4, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	f = base.B2i32(n == 0)
a:
	return f
b:
	d = h
	goto c
d:
	e = k
	goto e
f:
	return 0
}
func Fn52441(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn52461(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, e, f, c, n, o, g, h, d, j, q, r, s, t i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn52461(m, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn52461(m, l)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			f = 0
			*I(p.Add(a, v(u(b))+20)) = f
			if e == f {
			} else {
				Fn52427(m, e)
				a = m.M
			}
			Fn9018(m, b, 24)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn52461(m, n)
			a = m.M
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn52461(m, o)
			a = m.M
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
			h = 0
			*I(p.Add(a, v(u(c))+20)) = h
			if g == h {
			} else {
				Fn52427(m, g)
				a = m.M
			}
			Fn9018(m, c, 24)
			a = m.M
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		j = 0
		*I(p.Add(a, v(u(l0))+20)) = j
		if d == j {
		} else {
			q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(d))+24))
				s = *I(p.Add(a, v(u(d))+32))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			t = Fn52465(m, d)
			a = m.M
			Fn9018(m, t, 36)
			a = m.M
		}
		Fn9018(m, l0, 24)
		a = m.M
	}
	return
}
func Fn52470(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn52478(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn52478(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn52478(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn52478(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn52478(m, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+16))
			s = *I(p.Add(a, v(u(l0))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn52505(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn52510(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn52736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	b = Fn52733(m, l0, d, e, f, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 1073741824
	h = Fn52737(m, b+44, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, v(u(b))+60)) = 1073741824
		return b
	}
a:
	return 0
}
func Fn52748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var b, d, e, f, g, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l1))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, u(l0))) = c
	if b == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn52751(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11148520
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn52763(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, j, k, c, l, d i
	_ = j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = Fn65777(m, b, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if u(f) < 4294967177 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+12))
	j = Fn65750(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	d = c
d:
	*I(p.Add(a, v(u(l0))+32)) = d
b:
	return
c:
	l = *I(p.Add(a, v(u(l0))+36))
	d = l
	goto d
a:
	return
}
func Fn52808(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
		f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, l0, 298090)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			m.ExcPending = 0
			m.G0 = c
			Fn8954(m)
			a = m.M
			h = m.ExcPending
			if h != 0 {
				return 0
			}
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			return base.B2i32(f == 0)
		}
	} else {
		return 1
	}
}
func Fn52831(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l i
	_, _ = e, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+376)), 0, 4)))
	e = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(d)))
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	if f|268435456 != -1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn57688(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = l + 1
a:
	return
b:
	return
}
func Fn52836(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l i
	_, _ = e, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+376)), 0, 4)))
	e = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(d)))
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	if f|268435456 != -1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn57688(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = l + 1
a:
	return
b:
	return
}
func Fn52839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	f = *I(p.Add(a, k[28]))
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
	j = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(h)))
	if l == j {
		goto a
	}
	Fn52849(m, l0, f, e, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn52883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, b, g, h, j, k, e i
	c = Fn14701(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	d = 0
	b = Fn8999(m, c, 9958348, 11149656, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4))) = k
	e = b
b:
	return e
a:
	return 0
}
func Fn52918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, k, f i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2056, 8)))
			*J(p.Add(a, v(u(b))+2056)) = l + 1
		}
	}
	d = 0
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 560, 4)))
	e = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, d, d, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e == 120 {
		f = 137
	} else {
		f = e
	}
	return f
}
func Fn52919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, k, f i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2064, 8)))
			*J(p.Add(a, v(u(b))+2064)) = l + 1
		}
	}
	d = 0
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 560, 4)))
	e = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, d, d, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e == 120 {
		f = 137
	} else {
		f = e
	}
	return f
}
func Fn52980(m *base.Module, l0 int32) {
	a := m.M
	var c, e, b, f, d, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c != 0 {
		d = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	b = Fn52955(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = b
	if b == 0 {
		goto c
	}
	d = b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	h = *I(p.Add(a, v(u(l0))+48))
	Fn9058(m, h)
	a = m.M
	Fn9058(m, g)
	a = m.M
	return
b:
	return
}
func Fn52983(m *base.Module, l0 int32) {
	a := m.M
	var c, e, b, f, d, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c != 0 {
		d = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	b = Fn52955(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = b
	if b == 0 {
		goto c
	}
	d = b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	h = *I(p.Add(a, v(u(l0))+48))
	Fn9058(m, h)
	a = m.M
	Fn9058(m, g)
	a = m.M
	return
b:
	return
}
func Fn53029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, c, h, j, k, d, l, e, f i
	b = Fn52007(m, l0, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if u(c) < 2 {
		goto b
	}
	h = base.I32_div_u_s(l1, c)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	d = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, b, l3, l3+l2, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if u(d) < u(l2) {
		goto c
	}
	e = l2
d:
	return e
b:
	if u(l2) < u(l1) {
		goto e
	}
	f = l1
f:
	return f
a:
	return 0
c:
	e = d
	goto d
e:
	f = l2
	goto f
}
func Fn53129(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn53198(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, c, h, d, e, j i
	_ = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	g = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	if b < 0 {
		goto d
	}
	d = l0
e:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+c+-1)), 0, 1))))
	if e == 92 {
		goto f
	}
	if e != 47 {
		goto a
	}
f:
	Fn7968(m, l0, c+-1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto g
	}
a:
	return
b:
	c = f
	goto c
d:
	d = h
	goto e
g:
	return
}
func Fn53537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	var k j
	b = m.G0
	Fn53432(m, l0, l1, 1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn53198(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	return
b:
	e = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < f {
		goto c
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, g, h&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn53542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6224, 4)))
	if b == 512 {
		goto a
	}
	if b == 1024 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn54227(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn53580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, h, c, d, e, f, j, k, g, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = 1
	e = h + c>>(uint(d)%32)
	f = *I(p.Add(a, u(b)))
	if c&d == 0 {
		g = f
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j+f)), 0, 4)))
		g = k
	}
	m.T0[g].(func(*base.Module, i, i, i, i, i, i, i))(m, e, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn53641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	f = *I(p.Add(a, k[28]))
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
	j = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(h)))
	if l == j {
		goto a
	}
	Fn53663(m, l0, f, e, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn53780(m *base.Module) {
	a := m.M
	var f, g, c, b, d, h, j, e, l, n i
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if g == f {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	h = *I(p.Add(a, k[29]))
	Fn53713(m, h+b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	e = d + 1
	l = *I(p.Add(a, k[30]))
	if u(e) < u(l) {
		b = b + 9120
		d = e
		goto b
	}
a:
	Fn53712(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
c:
	return
}
func Fn53844(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn53893(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, j, a, f, b, k, g, h, c i
	e = 0
	j = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(i(u(j)>>20)&1023) <= u(l1) {
		c = e
		goto a
	}
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a == 0 {
		c = e
		goto a
	}
	if l1 != 0 {
		goto b
	}
	return a
a:
	return c
b:
	f = l1
	b = a
c:
	k = Fn9478(m, b)
	d = m.M
	g = b + k + 1
	h = f + -1
	if h != 0 {
		f = h
		b = g
		goto c
	}
	c = g
	goto a
}
func Fn54022(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+1)&-2
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn54182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, k, d, e i
	var l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	g = (l1 + 7) & -8
	l = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(f)+base.I64_extend_i32_u(g)) <= v(l) {
		d = b
		e = f
		goto a
	}
	c = Fn59052(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + g
	return d + e
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = k
	goto a
b:
	return 0
}
func Fn54192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = base.B2i32(u(b) < 2048) & (l1 | base.B2i32(u(b) < 1024))
	if c != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn9058(m, e)
		a = m.M
		f = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = f + 4
		g = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = g + -1024
	}
	return c ^ 1
}
func Fn54538(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn54544(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u(c) <= u(b) {
		return b - c
	}
	Fn58989(m, 207330, 338697, 108)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn54560(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn54614(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn54681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var b, d, e, f, g, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l1))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, u(l0))) = c
	if b == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn54831(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11156880
	Fn54875(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	*B(p.Add(a, v(u(l0))+41)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+47)), 0, 4))) = c
	g = Fn53149(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54902(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var b, d, e j
	var f, g, c, h, k, l, n, o, q, r, s, t i
	b = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 364, 4)))
	d = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = Fn52810(m, l2, b, b, 0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 196, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn54136(m, r, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn54919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, k, d, l, n, e i
	var f, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(f) <= v(g) {
		if v(g) <= v(f) {
			h = *I(p.Add(a, u(b)))
			k = *I(p.Add(a, u(c)))
			d = h - k
			if d != 0 {
				e = d
			} else {
				l = *I(p.Add(a, v(u(b))+4))
				n = *I(p.Add(a, v(u(c))+4))
				e = l - n
			}
			return e
		}
		return -1
	}
	return 1
}
func Fn54942(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9055(m, 96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		base.MemoryFill(m, b, i(0), i(96))
		return b
	}
	c = Fn9036(m, 4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
	Fn9040(m, c, 9706744, 3542)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54953(m *base.Module) {
	a := m.M
	var c, d, e, f, b, h, j, g i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	if 5 < u(c) {
		goto a
	}
	if c == 3 {
		goto a
	}
	d = *I(p.Add(a, k[31]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == f {
		goto a
	}
	b = e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn53388(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	g = b + 4
	if g != f {
		b = g
		goto b
	}
a:
	return
c:
	return
}
func Fn55042(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn55048(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn55165(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, j, f, k, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c == d {
		goto a
	}
	b = c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if j&8 == 0 {
		goto c
	}
	f = Fn55162(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if f != 10 {
		h = f
		goto e
	}
c:
	g = b + 4
	if g != d {
		b = g
		goto b
	}
a:
	h = 10
e:
	return h
d:
	return 0
}
func Fn55337(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != 0 {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		return f + b<<2 + -4
	}
	Fn58989(m, 1464952, 339032, 94)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn55454(m *base.Module, l0 int32) int32 {
	var b, h, c, d, j, e, a, f, g, k i
	b = 0
	h = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b, i(18416520), 4)))))
	if h == b {
		goto b
	}
	a = 3983
	f = 1
c:
	if l0 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	g = 0
	Fn52178(m, a, g, g)
	k = m.ExcPending
	if k != 0 {
		goto d
	}
a:
	return a
b:
	c = 0
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, c, i(18409552), 4)))))
	j = base.B2i32(d == 2)
	if d == 2 {
		goto e
	}
	e = c
f:
	a = e
	f = j
	goto c
e:
	e = 3633
	goto f
d:
	return 0
}
func Fn55477(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_, _, _ = d, f, h
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
		goto b
	}
	d = Fn8028(m, b+24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn53173(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8033(m, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn53170(m, b, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9018(m, b, 56)
	a = m.M
b:
	return l0
a:
	return 0
}
func Fn55500(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_, _, _ = d, f, h
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
		goto b
	}
	d = Fn8028(m, b+24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn53173(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8033(m, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn53170(m, b, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9018(m, b, 56)
	a = m.M
b:
	return l0
a:
	return 0
}
func Fn55503(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_, _, _ = d, f, h
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
		goto b
	}
	d = Fn8028(m, b+24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn53173(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8033(m, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn53170(m, b, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9018(m, b, 56)
	a = m.M
b:
	return l0
a:
	return 0
}
func Fn55727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, b, e, h, j, l, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if c != 0 {
		b = c
		goto a
	}
	g = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	if d != 0 {
		b = d
		goto a
	}
	return 0
a:
	e = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6588, 4)))
	j = *I(p.Add(a, v(u(b))+v(k[32])))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 204, 4)))
	if l != 0 {
		goto b
	}
	f = i(u(h)>>(uint(e)%32)) & 1
c:
	return f
b:
	f = e
	goto c
}
func Fn55866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, v(u(l1))+12))
			c = b + d<<2
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if l0 != e {
			} else {
				*I(p.Add(a, u(c))) = 0
			}
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if f == 0 {
		} else {
			g = *I(p.Add(a, v(u(l0))+4))
			Fn9058(m, g)
			a = m.M
		}
		Fn9058(m, l0)
		a = m.M
	}
	return
}
func Fn55879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, v(u(l1))+12))
			c = b + d<<2
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if l0 != e {
			} else {
				*I(p.Add(a, u(c))) = 0
			}
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if f == 0 {
		} else {
			g = *I(p.Add(a, v(u(l0))+4))
			Fn9058(m, g)
			a = m.M
		}
		Fn9058(m, l0)
		a = m.M
	}
	return
}
func Fn55944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, l, n, e, c, f, o, g, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if b != 0 {
		l = *I(p.Add(a, v(u(d))+64))
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+l1*24)), 12, 2))))
		e = n & 1023
		if e == 0 {
			j = b
		} else {
			c = b
			f = e
			for {
				o = Fn9478(m, c)
				a = m.M
				g = c + o + 1
				h = f + -1
				if h != 0 {
					c = g
					f = h
					continue
				}
				break
				break
			}
			j = g
		}
		return j
	}
	return 0
}
func Fn56001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, b, g, h, k, e i
	var l j
	c = Fn14701(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	d = 0
	b = Fn8999(m, c, 9958348, 11170984, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 8))) = l
	e = b
b:
	return e
a:
	return 0
}
func Fn56075(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn56176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, k, d, e i
	var l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	g = (l1 + 7) & -8
	l = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(f)+base.I64_extend_i32_u(g)) <= v(l) {
		d = b
		e = f
		goto a
	}
	c = Fn59052(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + g
	return d + e
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = k
	goto a
b:
	return 0
}
func Fn56203(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		Fn9018(m, b, d-b)
		a = m.M
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = c
		e = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn56252(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		Fn9018(m, b, d-b)
		a = m.M
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = c
		e = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn56254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, c, k, l i
	var n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+l2<<2)), 0, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+l2<<3)), 0, 8))) = n
	g = i(*B(p.Add(a, v(u(l1))+16)))
	if g&1 != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+12))
		c = h + i(u(l2)>>3)
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		l = k & base.I32_rotl(i(-2), l2&7)
		*B(p.Add(a, u(c))) = b(l)
	}
	return
}
func Fn56538(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, e, w, j, x, c, f, o, y, l, z, q, r, g, h, A i
	var n, C, s, d, D, E i
	_ = x
	t = l0
	e = 0
	w = m.G0
	j = w - 16
	m.G0 = j
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 15, 1))) = b(t)
	x = 18410616
	c = *I(p.Add(a, base.MemoryEA(m, 18410616, 4, 4)))
	if c == e {
		d = e
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+15)), 0, 1))))
	o = base.I32_popcnt(c)
	if 1 < u(o) {
		goto d
	}
	l = (c + -1) & f
b:
	z = *I(p.Add(a, k[33]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z+l<<2)), 0, 4)))
	if q == 0 {
		d = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == 0 {
		d = e
		goto a
	}
	g = r
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == f {
		goto f
	}
	if 1 < u(o) {
		goto g
	}
	n = h & (c + -1)
c:
	if n != l {
		d = e
		goto a
	}
h:
	s = *I(p.Add(a, u(g)))
	if s != 0 {
		g = s
		goto e
	}
	d = e
a:
	if d != 0 {
		goto i
	}
	Fn12960(m, 444521)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.G0 = j + 16
	return E
d:
	if u(f) < u(c) {
		l = f
		goto b
	}
	y = base.I32_rem_u_s(f, c&255)
	l = y
	goto b
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if C != f {
		goto h
	}
	d = g
	goto a
g:
	if u(h) < u(c) {
		n = h
		goto c
	}
	A = base.I32_rem_u_s(h, c)
	n = A
	goto c
j:
	return 0
}
func Fn56686(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var c, l, n i
	d = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+38)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+37)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+36)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+35)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+34)) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+34, 6, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	return
}
func Fn56702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, b, j, c, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	b = i(u(h)>>1) & 15
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if b != 0 {
		c = i(512) << (uint(b) % 32) & 130048
	} else {
		c = j & 131071
	}
	k = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, e+c-l1<<1+-12, l2, 2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn56712(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var c, l, n i
	d = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+32)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+31)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+30)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+29)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+28)) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+28, 6, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	return
}
func Fn56713(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var c, l, n i
	d = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+38)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+37)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+36)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+35)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+34)) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+34, 6, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	return
}
func Fn56779(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, j, k, b, c, d, l, g, n, o, q, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == 0 {
		e = f
		goto a
	}
	b = f
	c = 0
b:
	if b != 10 {
		e = b
		goto a
	}
	d = Fn56780(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	g = c + 1
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if u(g) < u(q) {
		b = d
		c = g
		goto b
	}
	e = d
a:
	return e
c:
	return 0
}
func Fn56811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, e, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	d = f<<8 | g
	e = c + d
	if b != e {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn57541(m, c+4, h<<8|j+d, 2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return base.B2i32(b == e)
b:
	return 0
}
func Fn57266(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, d, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2492, 4)))
	if c == 0 {
		goto a
	}
	b = c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if e == l0+2880 {
		goto c
	}
	d = *I(p.Add(a, u(b)))
	if d != 0 {
		b = d
		goto b
	}
a:
	Fn58989(m, 1470046, 507661, 1933)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2496, 4)))
	return base.B2i32(g == 1)
d:
	return 0
}
func Fn57351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f j
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b+-16)
		a = m.M
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	d = 64
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(64), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), v(f))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
}
func Fn57409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var d, e, f, g j
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
	} else {
		c = 0
		d = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = d
		e = *J(p.Add(a, k[34]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = e
		f = *J(p.Add(a, k[35]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = f
		g = *J(p.Add(a, k[36]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	}
	return base.B2i32(b != 0)
}
func Fn57412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var d, e, f, g j
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
	} else {
		c = 0
		d = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = d
		e = *J(p.Add(a, k[34]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = e
		f = *J(p.Add(a, k[35]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = f
		g = *J(p.Add(a, k[36]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	}
	return base.B2i32(b != 0)
}
func Fn57415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var d, e, f, g j
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
	} else {
		c = 0
		d = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = d
		e = *J(p.Add(a, k[34]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = e
		f = *J(p.Add(a, k[35]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = f
		g = *J(p.Add(a, k[36]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	}
	return base.B2i32(b != 0)
}
func Fn57418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var d, e, f, g j
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
	} else {
		c = 0
		d = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = d
		e = *J(p.Add(a, k[34]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = e
		f = *J(p.Add(a, k[35]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = f
		g = *J(p.Add(a, k[36]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	}
	return base.B2i32(b != 0)
}
func Fn57421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var d, e, f, g j
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
	} else {
		c = 0
		d = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = d
		e = *J(p.Add(a, k[34]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = e
		f = *J(p.Add(a, k[35]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = f
		g = *J(p.Add(a, k[36]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	}
	return base.B2i32(b != 0)
}
func Fn57559(m *base.Module, l0 int32) {
	a := m.M
	var n, o, q, r, e, f, s, g, t, w, h, l, x, y, c, z i
	var A, C, d i
	var D, E, F, G, H, J, K, L, N, O j
	_, _, _, _, _, _, _, _, _, _ = D, E, F, G, H, J, K, L, N, O
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1090, 1))))
	if n != 0 {
	} else {
		o = m.G1
		q = m.G1
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+504)), 0, 1))))
		if r != 0 {
		} else {
			e = m.G1
			f = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(e+504)), 0, 1))) = b(f)
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+512)), 0, 1))))
			if s&f != 0 {
			} else {
				g = m.G1
				t = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(g+512)), 0, 1))) = b(t)
				w = Fn9565(m)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(g+508)), 0, 4))) = w
			}
		}
		h = 18416520
		l = *I(p.Add(a, base.MemoryEA(m, v(u(o+508)), 0, 4)))
		x = 0
		y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
		if y != 3 {
			d = x
		} else {
			c = l<<6&8128 + 18416584
			z = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
			switch z + -1 {
			case 0, 1:
				E = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
			case 2:
				F = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
			case 3:
				G = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
			case 4:
				H = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
			default:
				D = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
			}
			A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
			if A == 3 {
				d = 1
			} else {
				C = *I(p.Add(a, k[37]))
				switch C + -1 {
				case 0, 1:
					K = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
				case 2:
					L = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
				case 3:
					N = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
				case 4:
					O = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
				default:
					J = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
				}
				d = 0
			}
		}
		*B(p.Add(a, v(u(l0))+1090)) = b(d)
		if d == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4))) = l
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4))) = 2
		}
	}
	return
}
func Fn57656(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn57679(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, d, e, f, g, h i
	var c, k j
	b = l0 + 16
	Fn53125(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 0 {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.B2i32(l1 != 0)&base.B2i32(l1 != c) != 0 {
		goto a
	}
c:
	Fn57680(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = i(*B(p.Add(a, u(l0))))
	if g != 0 {
		goto a
	}
	k = *J(p.Add(a, v(u(l0))+8))
	if k == c {
		goto c
	}
a:
	Fn53127(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
b:
	return
}
func Fn57891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, c, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 8476583 {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(g)
		*I(p.Add(a, v(u(l0))+48)) = 2
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
		c = -1
		*I(p.Add(a, v(u(l1))+96)) = h + c
		d = *I(p.Add(a, v(u(l0))+44))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		*I(p.Add(a, v(u(d))+44)) = j + c
		return
	}
	Fn58989(m, 842102, 513991, 751)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58066(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, j, c, k, e, l, f, g, n, b i
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if c == 0 {
		b = d
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		if e == -3 {
			b = d
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			f = -1
			*I(p.Add(a, v(u(l0))+24)) = l + f
			g = 1
			if e == f {
				b = g
			} else {
				n = *I(p.Add(a, u(c)))
				*I(p.Add(a, v(u(l0))+20)) = n
				b = g
			}
		}
	}
	return b
}
func Fn58221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = 10
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4))), u(d))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	b = *I(p.Add(a, u(l0)))
	if u(b) <= u(l1) {
		goto a
	}
	Fn58182(m, l0, b-l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	Fn58215(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 10
	}
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn58342(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn58520(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	switch d + -3 {
	case 0:
		goto a
	case 1, 2, 3, 4, 5:
		goto b
	case 6:
		c = 1
		goto c
	default:
	}
	c = 0
c:
	return c
b:
	Fn58989(m, 0, 503904, 2810)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18514364, 4)))
	return base.B2i32(l0 == b) | base.B2i32(e != b)
d:
	return 0
}
func Fn58921(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, b, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if c != 0 {
		b = c
		goto a
	}
	e = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	if d == 0 {
		goto b
	}
	b = d
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 5208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8))) = g
b:
	return
}
func Fn59059(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == 0 {
		goto a
	}
	d = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if b == d {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+48))
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(f))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 21, 1))))
	if g == 5 {
		goto c
	}
	Fn53643(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return
c:
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn59088(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b&4096 != 0 {
		e = 1
	} else {
		if b&64 == 0 {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
			if h&4 != 0 {
				c = 20
			} else {
				c = 10
			}
			d = i(u(g) >> (uint(c) % 32))
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
			d = i(u(f) >> 13)
		}
		e = d & 1023
	}
	return e
}
func Fn59089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, k, d, e i
	var l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	g = (l1 + 7) & 16376
	l = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(f)+base.I64_extend_i32_u(g)) <= v(l) {
		d = b
		e = f
		goto a
	}
	c = Fn59052(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + g
	return d + e
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = k
	goto a
b:
	return 0
}
func Fn59245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < c {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	d = Fn60245(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn60393(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
d:
	*I(p.Add(a, u(l0))) = l1
	if l1 == 0 {
		*I(p.Add(a, u(l2))) = 7
		return
	}
b:
	return
c:
	if l1 == 0 {
		goto b
	}
	g = Fn60245(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn60393(m, g)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
}
func Fn59296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, c, f, g i
	if l1 < 1 {
		goto a
	}
	if l1 <= l4 {
		goto b
	}
a:
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = b
	return b
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = d - e
	if !(c < l1) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = c
		f = *I(p.Add(a, v(u(l0))+4))
		g = *I(p.Add(a, v(u(l0))+12))
		return f + g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l4
	return l3
}
func Fn59299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h, j i
	if l0 == l1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < d {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	f = Fn59300(m, l0, e+1, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l1))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = b
	c = b + 1
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, h, j, c)
a:
	return l0
b:
	return 0
}
func Fn59305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, c, g, e, h, j i
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	b = base.I32_extend16_s(d)
	if d&17 != 0 {
		c = 0
	} else {
		if b&2 == 0 {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			c = f
		} else {
			c = l1 + 6
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b < 0 {
		e = g
	} else {
		e = b >> 5
	}
	h = Fn59306(m, l0, c, e, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return h
}
func Fn59345(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, c, f, g, h i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == 0 {
		goto b
	}
	d = a + -4
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto c
	}
	c = e<<6 + a + -64
d:
	f = Fn60353(m, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != a {
		c = c + -64
		goto d
	}
c:
	Fn60395(m, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn59361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = c
	f = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(c)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	k = Fn59301(m, l0, g, h, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		r = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		o = Fn59114(m, l0)
		a = m.M
		q = m.ExcPending
		if q != 0 {
		} else {
			{
				m.ExcTag = u(n)
				m.ExcVals[0] = v(r)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn59395(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = f, j
	c = m.G0
	Fn60054(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if b == 0 {
		goto c
	}
	f = Fn59114(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = Fn59424(m, l0+56)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59433(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11207556
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto b
	}
	d = Fn59114(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn59645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, s, t, g, b, w, h, x, y, j, z, A, c, k, C, D i
	var E, l, F, n, o, q, r, G, d, e i
	f = 0
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if l1 < s {
		e = f
		goto b
	}
	if 65535 < u(l1) {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l1)>>8))), 0, 1))))
	if g == 0 {
		e = f
		goto b
	}
	if i(1)<<(uint(i(u(l1)>>5)&7)%32)&g == 0 {
		e = f
		goto b
	}
d:
	b = Fn59630(m, l0, l1)
	a = m.M
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(b) < u(w) {
		c = b
		goto c
	}
	if u(b) < 64512 {
		goto e
	}
	h = i(u(b) >> 1)
	d = h<<8 | h&255
a:
	e = d & 65535
b:
	return e
f:
	d = i(u(j) >> 1)
	goto a
c:
	k = 0
	C = i(*H(p.Add(a, v(u(l0))+10)))
	if u(c) <= u(C) {
		d = k
		goto a
	}
	D = i(*H(p.Add(a, v(u(l0))+12)))
	if c == D|1 {
		d = k
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = i(*H(p.Add(a, v(u(l0))+26)))
	F = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(l) {
		goto g
	}
	n = c - l + F
h:
	o = E + n&65534
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	r = i(u(q) >> 8)
	if q&128 == 0 {
		d = r
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-1)), 0, 1))))
	d = G<<8 | r
	goto a
e:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if u(x) <= u(b) {
		d = 0
		goto a
	}
	y = i(*H(p.Add(a, v(u(l0))+26)))
	if u(y) <= u(b) {
		c = b
		goto c
	}
	j = b & 6
	if u(j) < 3 {
		goto f
	}
	z = i(*H(p.Add(a, v(u(l0))+24)))
	A = Fn59635(m, l0, l1+i(u(b)>>3)-z)
	a = m.M
	c = A
	goto c
g:
	n = c
	goto h
}
func Fn59854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 25 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
b:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	d = *I(p.Add(a, v(u(l0))+108))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(l0))+112)) = e
	f = Fn59803(m, d, l0+116, c, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
d:
	return
a:
	if 0 < b {
		goto d
	}
	goto b
c:
	return
}
func Fn59857(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _, _, _ = b, d, f, h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295680
	b = Fn60353(m, l0+200)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn60353(m, l0+136)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn60353(m, l0+72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11294792
	h = Fn60353(m, l0+4)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l0
	}
a:
	return 0
}
func Fn59924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, b, d, j, e, k, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+l1<<3)), 0, 4)))
	h = *I(p.Add(a, v(u(l0))+16))
	b = i(*T(p.Add(a, v(u(l0))+12)))
	if b < 0 {
		d = h
	} else {
		d = b >> 5
	}
	if u(d) <= u(c) {
		f = 65535
	} else {
		j = *I(p.Add(a, v(u(l0))+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = j
		}
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+c<<1)), 0, 2))))
		f = k
	}
	return f
}
func Fn59933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	b = d + l2
	e = Fn59934(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+92)) = b
		if l2 < 1 {
		} else {
			c = l2 << 1
			if c == 0 {
			} else {
				g = *I(p.Add(a, v(u(l0))+84))
				h = *I(p.Add(a, v(u(l0))+88))
				base.MemoryCopy(m, g+(h-b)<<1, l1, c)
			}
		}
	}
	j = *I(p.Add(a, v(u(l0))+92))
	return j
}
func Fn59959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, o, q, b i
	if l0 != l1 {
		c = 0
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		d = -4
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h+d)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if g != k {
			b = c
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if l != n {
				b = c
			} else {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				b = base.B2i32(o == q)
			}
		}
		return b
	}
	return 1
}
func Fn60018(m *base.Module) {
	a := m.M
	var c, d, e, f, g, b i
	_ = f
	Fn60173(m, 18526348)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn60019(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = 0
		*I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4))) = b
		*I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4))) = b
		*I(p.Add(a, base.MemoryEA(m, 0, 18525568, 4))) = b
		*I(p.Add(a, k[38])) = b
		return
	}
a:
	return
}
func Fn60132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	if -1 < l1 {
		b = l1
		goto b
	}
	d = Fn9478(m, l0)
	a = m.M
	b = d
b:
	if b != 2 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u((e&223+-91)&255) < 230 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if u((f+-48)&255) < 10 {
		c = 1
		goto c
	}
a:
	c = 0
c:
	return c
}
func Fn60179(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, k, g, l, n, o, b, q, h, j, c i
	if l0 < 64976 {
		goto c
	}
	d = 30
	if u(l0) < 65008 {
		c = d
		goto b
	}
	e = 65534
	if l0&e == e {
		c = d
		goto b
	}
c:
	if l0&-1024 == 55296 {
		goto d
	}
	f = 32
e:
	if 55295 < u(l0) {
		goto f
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
	b = k<<2 + l0&31
a:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
	h = q & 31
	if h == 18 {
		goto g
	}
	j = h
h:
	c = j
b:
	return c
d:
	f = 31
	goto e
f:
	if 65535 < u(l0) {
		goto i
	}
	if u(l0) < 56320 {
		goto j
	}
	g = 0
k:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+i(u(l0)>>4)&268435454)), 11355840, 2))))
	b = l<<2 + l0&31
	goto a
i:
	if 1114111 < u(l0) {
		b = 4876
		goto a
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+n<<1)), 11355840, 2))))
	b = o<<2 + l0&31
	goto a
j:
	g = 640
	goto k
g:
	j = f
	goto h
}
func Fn60186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, f, c, g, e, h i
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	b = base.I32_extend16_s(d)
	if d&17 != 0 {
		c = 0
	} else {
		if b&2 == 0 {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			c = f
		} else {
			c = l1 + 6
		}
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b < 0 {
		e = g
	} else {
		e = b >> 5
	}
	Fn60244(m, l0, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn60205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b < e {
		d = b
		goto a
	}
	if u(l0) < 20 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 1
	return 0
a:
	return d
b:
	c = l0 * 12
	Fn60208(m, c+18526404, 24846, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 18526400, 4)))
		d = g
		goto a
	}
	return 0
}
func Fn60227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, c, l, n, o, g, q, b, r, s, t, w, x, y, z i
	var d, A, e, h i
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	l = Fn60222(m, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = *I(p.Add(a, v(u(c))+12))
	if 0 < o {
		h = f
	} else {
		g = 0
		if u(l1+-72) < 4294967281 {
			e = g
		} else {
			if i(1)<<(uint(l1+-57)%32)&15968 != 0 {
				e = g
			} else {
				q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[39]))), 0, 1))))
				b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if 65535 < u(l0) {
					if 1114111 < u(l0) {
						z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
						d = z + -1
					} else {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
						if l0 < w {
							y = Fn60021(m, b, l0)
							a = m.M
							d = y
						} else {
							x = *I(p.Add(a, v(u(b))+12))
							d = x + -2
						}
					}
				} else {
					s = *I(p.Add(a, u(b)))
					t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l0)>>5)&134217726)), 0, 2))))
					d = l0&63 + t
				}
				A = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 1))))
				e = i(u(A)>>(uint(q)%32)) & 1
			}
		}
		h = e
	}
	m.G0 = c + 16
	return h
}
func Fn60326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k i
	_ = j
	b = l0 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if c == 0 {
		goto c
	}
	if c != b {
		e = c
		goto d
	}
c:
	f = Fn60258(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	d = Fn60250(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+156)) = d
	e = d
d:
	j = Fn60237(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn60357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, d, j, k, e, c i
	if l1 < -1 {
		c = 0
		goto a
	}
	b = 0
	f = Fn60343(m, l0, l1, -1, 1, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	j = d&15 | 16
	*H(p.Add(a, v(u(l0))+4)) = h(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d&2 != 0 {
		goto c
	}
	e = k
d:
	c = e
a:
	return c
b:
	return 0
c:
	e = l0 + 6
	goto d
}
func Fn60459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, x, n, y, z, A, o, q, h, B, C, g, j, r, D, E i
	var b, c, s, k, F, t, G, J, K, w, L, l, N, d, e i
	if l1&-268435456 != 805306368 {
		goto d
	}
	f = Fn60460(m, l0, l2, 0, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l4 == 0 {
		goto e
	}
	n = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if n < y {
		h = n
		goto c
	}
	if f != 0 {
		goto f
	}
	q = 1
g:
	*I(p.Add(a, u(l4))) = q
e:
	h = 0
c:
	Fn60451(m, f, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return h
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = C + 20
	if l1&-268435456 != 1610612736 {
		goto h
	}
	j = l1 & 268435455
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if r <= j {
		goto i
	}
	D = *I(p.Add(a, v(u(g))+24))
	b = D + j<<1
j:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if c&64512 == 56320 {
		goto k
	}
	if c == 0 {
		t = b
		goto l
	}
	s = b
m:
	k = s + 2
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if F != 0 {
		s = k
		goto m
	}
	t = k
l:
	d = b
	e = (t - b) >> 1
a:
	if l3 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
n:
	return d
b:
	return 0
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	o = Fn60492(m, z+20, A, l3)
	a = m.M
	if o != 0 {
		h = o
		goto c
	}
	q = 17
	goto g
h:
	w = 0
	if 268435455 < u(l1) {
		d = w
		e = w
		goto a
	}
	if l1 != 0 {
		goto o
	}
	l = 11533088
p:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = l + 4
	e = N
	goto a
i:
	E = *I(p.Add(a, v(u(g))+8))
	b = E + (j-r)<<1
	goto j
k:
	if !(57326 < u(c)) {
		d = b + 2
		e = c & 1023
		goto a
	}
	if !(57342 < u(c)) {
		G = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		d = b + 4
		e = c<<16 | G + 537985024
		goto a
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	d = b + 6
	e = J<<16 | K
	goto a
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	l = L + l1<<2
	goto p
}
func Fn60506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	m.T0[f].(func(*base.Module, i, i, i))(m, b, l0, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn60507(m, d, b, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn60532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = 0
	c = Fn60529(m, -1, l1, l3, l4, l5, b, b, l6, l7, l8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if 0 < g {
		goto a
	}
	if l4 < c {
		e = 15
		goto c
	}
	if l7 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	if d < 1 {
		goto a
	}
	e = d
c:
	*I(p.Add(a, u(l8))) = e
a:
	return c
b:
	return 0
}
func Fn60641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < d {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	Fn59981(m, e, f, 4, 24483, b+12, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn61093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, e, j, k, f, l i
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	c = 8
	g = d<<(uint(c)%32) | i(u(d)>>(uint(c)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(g)
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	j = e<<(uint(c)%32) | i(u(e)>>(uint(c)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))) = h(j)
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(k)
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 2))))
	l = f<<(uint(c)%32) | i(u(f)>>(uint(c)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))) = h(l)
	return l0 + 7
}
func Fn61149(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, c i
	var l j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = -1
	d = *I(p.Add(a, u(l0)))
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 428, 4))))
	*J(p.Add(a, v(u(l0))+232)) = l
	e = i(*B(p.Add(a, v(u(l0))+296)))
	if e&16 == b {
		c = b
		goto a
	}
	f = Fn52085(m, l0+368, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	h = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+496)), 0, 4)))
	c = k
a:
	return c
b:
	return 0
}
func Fn61190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, j, k, d, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if c == 0 {
		goto a
	}
	b = c + l1*352
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 4)))
	j = Fn52312(m, b, l2, g+l3, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	d = 128
d:
	return d
a:
	l = Fn61191(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
c:
	d = 0
	goto d
}
func Fn61340(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, b, h, j, k, e i
	_ = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if f == 0 {
		goto a
	}
	g = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(96), 4))), base.Ui32(i(1))))
a:
	d = 0
	*I(p.Add(a, v(u(l0))+508)) = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if b == d {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	e = 0
	*I(p.Add(a, v(u(l0))+512)) = e
	return e
c:
	return 0
}
func Fn61421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, f, d, g, e, h, j, a i
	if l0 == 0 {
		return 0
	}
	c = 0
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, c, i(18701420), 4)))))
	if u(f) < u(l0) {
		a = c
		goto a
	}
	d = 0
	g = *I(p.Add(b, base.MemoryEA(m, 0, 18701348, 4)))
	e = g + l0*320 + -320
	if e == d {
		a = d
		goto a
	}
	h = Fn61852(m, e, l1, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	a = h
a:
	return a
b:
	return 0
}
func Fn61650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, d, n, o, q, r, s, t, l i
	e = 196
	b = l0 + e
	c = l2 + e
	f = 32
a:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g != h {
		goto b
	}
	j = 1
	k = f + -1
	if k != 0 {
		b = b + j
		c = c + j
		f = k
		goto a
	}
	d = 0
c:
	if d != 0 {
		l = d
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i, i, i) i)(m, 15996320, l0, n, l2, o, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	l = s
d:
	return l
b:
	d = g - h
	goto c
e:
	return 0
}
func Fn61659(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, q, f, r, s, t, w, g, h, x, j, k, d, e, y i
	var z, A, C, l, n, o i
	_ = x
	b = 15054192
	c = 11541684
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if s == r {
		goto b
	}
	t = Fn9467(m, l0, f)
	a = m.M
	g = t
c:
	if g == 0 {
		o = b
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto a
	}
	x = 18667096
	j = *I(p.Add(a, base.MemoryEA(m, 18667096, 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 18667096, 4, 4)))
	if j == k {
		goto e
	}
	d = j
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = Fn61658(m, l0, z)
	a = m.M
	if A != 0 {
		goto g
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 1))))
	if C&1 == 0 {
		n = e
		goto h
	}
g:
	l = d + 4
	if l != k {
		d = l
		goto f
	}
e:
	n = 0
h:
	o = n
d:
	return o
b:
	w = Fn9471(m, l0, f)
	a = m.M
	g = w
	goto c
}
func Fn62054(m *base.Module, l0 int32) {
	a := m.M
	var c, h, b, d, j, f, k, l, e, n, o, q, g i
	_, _, _ = h, k, l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = Fn9546(m, 18400844)
	a = m.M
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		f = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4)))
	f = j
a:
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4))) = f
	k = Fn9550(m, 18400844)
	a = m.M
	l = Fn9544(m, c+12)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	g = *I(p.Add(a, v(u(l0))+24))
	if g == 0 {
		goto e
	}
	Fn9018(m, g, 100)
	a = m.M
e:
	Fn9018(m, l0, 104)
	a = m.M
	return
d:
	return
}
func Fn62142(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn62600(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, d, l, e, n, o, f, q, g, a, h, c, j i
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(k) < 3 {
		goto c
	}
	d = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1<<2)), 18667152, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l*24)), 14892660, 4)))
	n = base.B2i32(e == d)
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1840, 1))))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1844, 4)))
	q = *I(p.Add(b, v(u(l0))+1836))
	if o == d {
		goto d
	}
	a = n ^ 1
b:
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = 0
	}
j:
	c = h
a:
	if c == 0 {
		j = d
		goto k
	}
c:
	j = 1
k:
	return j
d:
	g = -1
	if e == d {
		a = g
		goto b
	}
	if e < f {
		a = g
		goto b
	}
	a = base.B2i32(f < e)
	goto b
h:
	h = base.B2i32(0 < a)
	goto j
i:
	c = i(u(a) >> 31)
	goto a
g:
	c = base.B2i32(a < 1)
	goto a
f:
	c = base.B2i32(-1 < a)
	goto a
e:
	c = base.B2i32(a == 0)
	goto a
}
func Fn62618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, d, l, e, n, o, f, q, g, a, h, c, j i
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(k) < 2 {
		goto c
	}
	d = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1<<2)), 18667152, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l*24)), 14892660, 4)))
	n = base.B2i32(e == d)
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1340, 1))))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1344, 4)))
	q = *I(p.Add(b, v(u(l0))+1336))
	if o == d {
		goto d
	}
	a = n ^ 1
b:
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = 0
	}
j:
	c = h
a:
	if c == 0 {
		j = d
		goto k
	}
c:
	j = 1
k:
	return j
d:
	g = -1
	if e == d {
		a = g
		goto b
	}
	if e < f {
		a = g
		goto b
	}
	a = base.B2i32(f < e)
	goto b
h:
	h = base.B2i32(0 < a)
	goto j
i:
	c = i(u(a) >> 31)
	goto a
g:
	c = base.B2i32(a < 1)
	goto a
f:
	c = base.B2i32(-1 < a)
	goto a
e:
	c = base.B2i32(a == 0)
	goto a
}
func Fn62650(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, d, l, e, n, o, f, q, g, a, h, c, j i
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(k) < 2 {
		goto c
	}
	d = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1<<2)), 18667152, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l*24)), 14892660, 4)))
	n = base.B2i32(e == d)
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 548, 1))))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 552, 4)))
	q = *I(p.Add(b, v(u(l0))+544))
	if o == d {
		goto d
	}
	a = n ^ 1
b:
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = 0
	}
j:
	c = h
a:
	if c == 0 {
		j = d
		goto k
	}
c:
	j = 1
k:
	return j
d:
	g = -1
	if e == d {
		a = g
		goto b
	}
	if e < f {
		a = g
		goto b
	}
	a = base.B2i32(f < e)
	goto b
h:
	h = base.B2i32(0 < a)
	goto j
i:
	c = i(u(a) >> 31)
	goto a
g:
	c = base.B2i32(a < 1)
	goto a
f:
	c = base.B2i32(-1 < a)
	goto a
e:
	c = base.B2i32(a == 0)
	goto a
}
func Fn62680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, w, c, h, d, e, x, j, f, y, z, A, C, k, l, g i
	var n, D, o, E, F, q, r, G, J, s i
	t = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(t)
	h = l0 + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, v(u(l1))+16))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(x) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		f = *I(p.Add(a, v(u(l1))+20))
		y = *I(p.Add(a, u(e)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
		if z == j {
			g = f
			n = d
		} else {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if A == 0 {
			} else {
				C = 1
				*B(p.Add(a, u(h))) = b(C)
			}
			k = d + -1
			*I(p.Add(a, v(u(l1))+24)) = k
			l = f + 1
			*I(p.Add(a, v(u(l1))+20)) = l
			g = l
			n = k
		}
		D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		*I(p.Add(a, v(u(l1))+24)) = n + -1
		o = 1
		*I(p.Add(a, v(u(l1))+20)) = g + o
		*I(p.Add(a, v(u(l1))+16)) = e + 24
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = E + o
		*B(p.Add(a, base.MemoryEA(m, v(u(c+15)), 0, 1))) = b(D)
		F = *I(p.Add(a, v(u(l1))+24))
		if F != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+15)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if J != 0 {
		s = 2
	} else {
		s = G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
	m.G0 = c + 16
	return
}
func Fn62685(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var c, d, e, a, f i
	base.MemoryCopy(m, l0+64, l1, i(56))
	c = l0 + 120
	d = *I(p.Add(g, base.MemoryEA(m, v(u(l1)), 48, 4)))
	e = 8191
	if u(d) < u(e) {
		a = d
	} else {
		a = e
	}
	f = 0
	*B(p.Add(g, base.MemoryEA(m, v(u(c+a)), 0, 1))) = b(f)
	if a == f {
	} else {
		base.MemoryCopy(m, c, l1+56, a)
	}
	return 0
}
func Fn63007(m *base.Module) int64 {
	a := m.M
	var b, f, d, e, g, h, c i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18695424, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if g == 256 {
			c = e
		} else {
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + h + -256
		}
	}
	return base.I64_extend_i32_u(c * f)
}
func Fn63040(m *base.Module) int64 {
	a := m.M
	var b, f, d, e, g, h, c i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18695436, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if g == 256 {
			c = e
		} else {
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + h + -256
		}
	}
	return base.I64_extend_i32_u(c * f)
}
func Fn63078(m *base.Module) int64 {
	a := m.M
	var b, f, d, e, g, h, c i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18695444, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if g == 256 {
			c = e
		} else {
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + h + -256
		}
	}
	return base.I64_extend_i32_u(c * f)
}
func Fn63111(m *base.Module) int64 {
	a := m.M
	var b, f, d, e, g, h, c i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if g == 256 {
			c = e
		} else {
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + h + -256
		}
	}
	return base.I64_extend_i32_u(c * f)
}
func Fn63407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, w, c, h, d, e, x, j, f, y, z, A, C, k, l, g i
	var n, D, o, E, F, q, r, G, J, s i
	t = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(t)
	h = l0 + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, v(u(l1))+16))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(x) {
		r = -1
	} else {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
		f = *I(p.Add(a, v(u(l1))+20))
		y = *I(p.Add(a, u(e)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
		if z == j {
			g = f
			n = d
		} else {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if A == 0 {
			} else {
				C = 1
				*B(p.Add(a, u(h))) = b(C)
			}
			k = d + -1
			*I(p.Add(a, v(u(l1))+24)) = k
			l = f + 1
			*I(p.Add(a, v(u(l1))+20)) = l
			g = l
			n = k
		}
		D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		*I(p.Add(a, v(u(l1))+24)) = n + -1
		o = 1
		*I(p.Add(a, v(u(l1))+20)) = g + o
		*I(p.Add(a, v(u(l1))+16)) = e + 24
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = E + o
		*B(p.Add(a, base.MemoryEA(m, v(u(c+15)), 0, 1))) = b(D)
		F = *I(p.Add(a, v(u(l1))+24))
		if F != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+15)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if J != 0 {
		s = 0
	} else {
		s = G
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(s)
	m.G0 = c + 16
	return
}
func Fn63686(m *base.Module) int64 {
	var l u
	a := m.M
	var n, o, q, r, g, s, t, d, c, w, h, e, j, f, x, y i
	_, _ = q, y
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18381840, 4)))
	q = Fn9559(m, o+4, n)
	a = m.M
	r = 0
	g = *I(p.Add(a, k[40]))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	s = *I(p.Add(a, k[41]))
	t = *I(p.Add(a, k[42]))
	d = g + 4
b:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 0
	e = c & 2147483647
	if e == 1 {
		goto c
	}
	j = c + -1
d:
	if e == 2147483647 {
		goto e
	}
	f = j
f:
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != x {
		goto b
	}
	if f != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	if -1 < c {
		goto a
	}
g:
	y = Fn9368(m, d, e)
	a = m.M
a:
	return base.I64_extend_i32_u((t - s) >> 5)
c:
	j = h
	goto d
e:
	f = h
	goto f
}
func Fn63695(m *base.Module) int64 {
	var l u
	a := m.M
	var n, o, q, r, g, s, t, d, c, w, h, e, j, f, x, y i
	_, _ = q, y
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17710612, 4)))
	q = Fn9559(m, o+4, n)
	a = m.M
	r = 0
	g = *I(p.Add(a, k[43]))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17710956, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17710960, 4)))
	d = g + 4
b:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 0
	e = c & 2147483647
	if e == 1 {
		goto c
	}
	j = c + -1
d:
	if e == 2147483647 {
		goto e
	}
	f = j
f:
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != x {
		goto b
	}
	if f != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	if -1 < c {
		goto a
	}
g:
	y = Fn9368(m, d, e)
	a = m.M
a:
	return base.I64_extend_i32_u((t - s) >> 5)
c:
	j = h
	goto d
e:
	f = h
	goto f
}
func Fn63833(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g i
	var h j
	d = m.G0
	b = Fn9012(m, 4288)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = Fn63842(m, b, 15051444)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11568456
		return c
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, b, 4288)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn63854(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g i
	var h j
	d = m.G0
	b = Fn9012(m, 4288)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = Fn63842(m, b, 15051572)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11568824
		return c
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, b, 4288)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn64327(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, E, c, F, n, h, G, o, j, q, H, r, K, d, L i
	var s, N, t, w, O, e, P, x, k, Q, y, l, z, R, A, S i
	var f, T, B, U, C, D, V, W i
	_, _, _, _ = F, L, P, T
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	*I(p.Add(a, v(u(l0))+24)) = g
	*I(p.Add(a, u(l0))) = 11576220
	b = l0 + 40
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	F = base.B2i32(c < g)
	if c < g {
		n = E
	} else {
		n = c
	}
	if n == 0 {
		w = c
	} else {
		h = l0 + 48
		G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if c < g {
			o = G
		} else {
			o = h
		}
		j = o
		for {
			q = j + 72
			H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			Fn9058(m, H)
			a = m.M
			*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = 0
			r = j + 80
			K = *I(p.Add(a, v(u(b))+8))
			d = *I(p.Add(a, v(u(b))+4))
			L = base.B2i32(d < 0)
			if d < 0 {
				s = K
			} else {
				s = h
			}
			N = *I(p.Add(a, v(u(b))+12))
			if d < 0 {
				t = N
			} else {
				t = d
			}
			if r != s+t*80 {
				j = r
				continue
			}
			break
			break
		}
		w = d
	}
	if w < 0 {
		*I(p.Add(a, v(u(b))+12)) = 0
	} else {
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	O = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, v(u(b))+4))
	P = base.B2i32(e < 0)
	if e < 0 {
		x = O
	} else {
		x = e
	}
	if x == 0 {
		D = e
	} else {
		k = l0 + 48
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		if e < 0 {
			y = Q
		} else {
			y = k
		}
		l = y
		for {
			z = l + 72
			R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
			Fn9058(m, R)
			a = m.M
			*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 0
			A = l + 80
			S = *I(p.Add(a, v(u(b))+8))
			f = *I(p.Add(a, v(u(b))+4))
			T = base.B2i32(f < 0)
			if f < 0 {
				B = S
			} else {
				B = k
			}
			U = *I(p.Add(a, v(u(b))+12))
			if f < 0 {
				C = U
			} else {
				C = f
			}
			if A != B+C*80 {
				l = A
				continue
			}
			break
			break
		}
		D = f
	}
	if D < 0 {
		*I(p.Add(a, v(u(b))+12)) = 0
	} else {
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if -1 < V {
	} else {
		W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		Fn9058(m, W)
		a = m.M
	}
	return l0
}
func Fn64361(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s, t i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 948, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	if c == d {
	} else {
		e = d
		for {
			b = e + -56
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+44))
				h = *I(p.Add(a, v(u(b))+52))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			j = i(*S(p.Add(a, v(u(b))+39)))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+28))
				l = *I(p.Add(a, v(u(b))+36))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			n = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < n {
			} else {
				o = *I(p.Add(a, v(u(b))+12))
				q = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, o, q&2147483647)
				a = m.M
			}
			r = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < r {
			} else {
				s = *I(p.Add(a, u(b)))
				t = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, s, t&2147483647)
				a = m.M
			}
			if b != c {
				e = b
				continue
			}
			break
			break
		}
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18744664, 8))) = 0
	*I(p.Add(a, v(u(l0))+952)) = c
	return
}
func Fn64365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, f, l1, b)
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	h = *I(p.Add(a, v(u(l0))+948))
	j = base.I32_div_s(g-h, i(56))
	if u(j) <= u(c) {
		d = 137
		goto b
	}
	k = Fn64364(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = k
b:
	return d
c:
	return 0
}
func Fn64371(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 8))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	if b == d {
		goto a
	}
	e = d
b:
	c = e + -72
	Fn45324(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if c != b {
		e = c
		goto b
	}
a:
	*J(p.Add(a, base.MemoryEA(m, 0, 18744776, 8))) = 0
	*I(p.Add(a, v(u(l0))+788)) = b
	return
c:
	return
}
func Fn64377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, f, l1, b)
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	h = *I(p.Add(a, v(u(l0))+784))
	j = base.I32_div_s(g-h, i(72))
	if u(j) <= u(c) {
		d = 137
		goto b
	}
	k = Fn64376(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = k
b:
	return d
c:
	return 0
}
func Fn64382(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g, h, j i
	_, _, _ = b, d, f
	a = 21890460
b:
	b = Fn8004(m, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8004(m, a+-48)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8038(m, a+-72)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn64383(m, a+-92)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 18744832 {
		a = a + -192
		goto b
	}
	return
a:
	return
}
func Fn64633(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, e, f, g i
	d = m.G0
	a = Fn52206(m, l1+1, 0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		c = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, a, l0, l1)
			}
			g = 0
			*B(p.Add(c, base.MemoryEA(m, v(u(a+l1)), 0, 1))) = b(g)
		}
		return a
	}
}
func Fn64704(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, k, l, n, o, q, e, g, d, h, b, j, r, s, t i
	var w, x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn64686(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn64686(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			q = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		Fn9018(m, c, 40)
		a = m.M
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if g == 0 {
			b = e
		} else {
			d = g
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				if h != 0 {
					d = h
					continue
				}
				break
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
		}
		j = *I(p.Add(a, u(l0)))
		if b == 0 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn64686(m, j, r)
			a = m.M
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn64686(m, j, s)
			a = m.M
			t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < t {
			} else {
				w = *I(p.Add(a, v(u(b))+16))
				x = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, w, x&2147483647)
				a = m.M
			}
			Fn9018(m, b, 40)
			a = m.M
		}
	}
	return l0
}
func Fn64907(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23988124, 4)))
	e = Fn64897(m, d, 3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 0
		goto b
	}
	g = *I(p.Add(a, k[44]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module) i)(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn64935(m *base.Module) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 11581688
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		b = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		return
	}
}
func Fn65001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, b, d, e, f, l, g, h, j, k i
	if l2 == 0 {
	} else {
		a = l0
		b = l1
		d = l2
		for {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4)))
			if e != 0 {
				f = 4
				l = Fn9478(m, e)
				c = m.M
				g = b + f
				h = l
				j = a + f
			} else {
				g = b
				h = 0
				j = a
			}
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = h
			k = d + -1
			if k != 0 {
				a = j
				b = g
				d = k
				continue
			}
			break
			break
		}
	}
	return
}
func Fn65126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a, c, d, e, f, g, h i
	_ = d
	b = m.G0
	a = Fn9798(m, 128)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = Fn11994(m, a, l1, l2, 15060140, 4, 3)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn65119(m, l0, a)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn65238(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9018(m, a, 24)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn65388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, c, b, d, f i
	var g j
	a = l2
a:
	if a < 8 {
		goto b
	}
	c = a + -8
	g = *J(p.Add(e, base.MemoryEA(m, v(u(c+l1)), 0, 8)))
	if g == 2314885530818453536 {
		a = c
		goto a
	}
b:
	b = a
c:
	if u(l1+b) <= u(l1) {
		goto d
	}
	d = b + -1
	f = i(*B(p.Add(e, base.MemoryEA(m, v(u(d+l1)), 0, 1))))
	if f == 32 {
		b = d
		goto c
	}
d:
	return b
}
func Fn65398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, j, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == 0 {
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))))
		d = j
		b = 0
		for {
			e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+b)), 0, 1))))
			if u(e) <= u(d&255) {
				f = d
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = b
				f = e
			}
			g = b + 1
			if g != 256 {
				d = f
				b = g
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn65409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, h, a, f, g i
	if u(l3) <= u(l2) {
		g = -101
	} else {
		d = 0
		e = *I(p.Add(c, base.MemoryEA(m, v(u(i(u(l1)>>6)&1020)), 13723296, 4)))
		if e == d {
			a = d
		} else {
			h = i(*B(p.Add(c, base.MemoryEA(m, v(u(e+l1&255)), 0, 1))))
			a = h
		}
		*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
		f = 0
		g = base.B2i32(l1 == f) | base.B2i32(a&255 != f)
	}
	return g
}
func Fn65434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(b, v(u(a))+8)) = e
	h = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = h
	f = Fn65435(m, l0, a, l1, l2, l3, l4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn65488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, h, j, e, k, f, g, b i
	if l3 == 0 {
		b = l1
		goto a
	}
	d = l3
	a = l1
b:
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 108, 4)))
	j = *I(p.Add(c, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, a, l2)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	b = l2 + 2
a:
	return b - l1
e:
	b = f
	goto a
d:
	f = a + e
	g = d + -1
	if g != 0 {
		d = g
		a = f
		goto b
	}
	goto e
c:
	return 0
}
func Fn65630(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn65643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(l0) < u(d) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(l0) < u(e) {
		goto b
	}
a:
	Fn9058(m, l0)
	a = m.M
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 15 < b {
		goto c
	}
	c = l1 + b<<2 + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, u(c))) = l0
c:
	return
}
func Fn65655(m *base.Module, l0 int32, l1 int64) int32 {
	var t, c, d, e, f, g, h, j, a, k, l, n, o, q, r, b i
	var s i
	t = m.G0
	c = t - 16
	m.G0 = c
	if 9999999999 < v(l1) {
		if 999999999999999 < v(l1) {
			if 999999999999999999 < v(l1) {
				if v(l1) < 10000000000000000000 {
					r = 19
				} else {
					r = 20
				}
				b = r
			} else {
				if v(l1) < 10000000000000000 {
					o = 16
				} else {
					o = 17
				}
				if v(l1) < 100000000000000000 {
					q = o
				} else {
					q = 18
				}
				b = q
			}
		} else {
			if 9999999999999 < v(l1) {
				if v(l1) < 100000000000000 {
					n = 14
				} else {
					n = 15
				}
				b = n
			} else {
				if v(l1) < 100000000000 {
					k = 11
				} else {
					k = 12
				}
				if v(l1) < 1000000000000 {
					l = k
				} else {
					l = 13
				}
				b = l
			}
		}
		s = b
	} else {
		if 99999 < v(l1) {
			if 99999999 < v(l1) {
				if v(l1) < 1000000000 {
					j = 9
				} else {
					j = 10
				}
				a = j
			} else {
				if v(l1) < 1000000 {
					g = 6
				} else {
					g = 7
				}
				if v(l1) < 10000000 {
					h = g
				} else {
					h = 8
				}
				a = h
			}
		} else {
			if 999 < v(l1) {
				if v(l1) < 10000 {
					f = 4
				} else {
					f = 5
				}
				a = f
			} else {
				if v(l1) < 10 {
					d = 1
				} else {
					d = 2
				}
				if v(l1) < 100 {
					e = d
				} else {
					e = 3
				}
				a = e
			}
		}
		s = a
	}
	m.G0 = c + 16
	return s
}
func Fn65695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, k, b, l i
	var n, o, d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		goto b
	}
	f = base.I32_div_u_s(l1, i(1000))
	*I(p.Add(a, v(u(l0))+24)) = f
b:
	n = j(*U(p.Add(a, v(u(l0))+8)))
	o = j(*U(p.Add(a, v(u(l0))+12)))
	d = n*24 + o
	if 838 < v(d) {
		goto c
	}
	c = 0
	if d != 838 {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+16))
	if g != 59 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 59 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+24))
	if k == 0 {
		b = c
		goto a
	}
c:
	b = 1
a:
	if b == 0 {
		goto d
	}
	*J(p.Add(a, v(u(l0))+16)) = 253403070523
	*J(p.Add(a, v(u(l0))+8)) = 3599182594048
	*I(p.Add(a, v(u(l0))+24)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = l | 2
d:
	return 0
}
func Fn65778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, b i
	c = Fn65779(m, l0, l1, l2, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if 4294967176 < u(c) {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if f != 1 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2452, 4)))
	return g - h
a:
	return b
b:
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2412, 4)))
	k = *I(p.Add(a, v(u(l0))+2408))
	d = j - k
	if d != 0 {
		b = d
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+604))
	b = l
	goto a
}
func Fn66030(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, d, j, f, b, k, l, n, o, q, g, c, r, s, t i
	_ = o
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h&1 == 0 {
	} else {
		e = l0 + 4
		d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if d&1 == 0 {
			f = d
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
			f = j
		}
		if f != 0 {
		} else {
			b = d & -2
			if b == 0 {
			} else {
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+4))
					n = *I(p.Add(a, v(u(b))+12))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				Fn9018(m, b, 16)
				a = m.M
			}
			*I(p.Add(a, u(e))) = 0
		}
	}
	o = Fn66031(m, l0+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	if g == 2 {
	} else {
		c = g ^ 2
		if c&3 != 0 {
		} else {
			r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < r {
			} else {
				s = *I(p.Add(a, u(c)))
				t = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, s, t&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
	}
	return l0
}
func Fn66054(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, d, j, f, b, k, l, n, o, q, g, c, r, s, t i
	_ = o
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h&1 == 0 {
	} else {
		e = l0 + 4
		d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if d&1 == 0 {
			f = d
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
			f = j
		}
		if f != 0 {
		} else {
			b = d & -2
			if b == 0 {
			} else {
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+4))
					n = *I(p.Add(a, v(u(b))+12))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				Fn9018(m, b, 16)
				a = m.M
			}
			*I(p.Add(a, u(e))) = 0
		}
	}
	o = Fn66055(m, l0+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	if g == 2 {
	} else {
		c = g ^ 2
		if c&3 != 0 {
		} else {
			r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < r {
			} else {
				s = *I(p.Add(a, u(c)))
				t = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, s, t&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
	}
	return l0
}
func Fn66077(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, d, j, f, b, k, l, n, o, q, g, c, r, s, t i
	_ = o
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h&1 == 0 {
	} else {
		e = l0 + 4
		d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if d&1 == 0 {
			f = d
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
			f = j
		}
		if f != 0 {
		} else {
			b = d & -2
			if b == 0 {
			} else {
				k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+4))
					n = *I(p.Add(a, v(u(b))+12))
					Fn9018(m, l, n&2147483647)
					a = m.M
				}
				Fn9018(m, b, 16)
				a = m.M
			}
			*I(p.Add(a, u(e))) = 0
		}
	}
	o = Fn66078(m, l0+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	if g == 2 {
	} else {
		c = g ^ 2
		if c&3 != 0 {
		} else {
			r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < r {
			} else {
				s = *I(p.Add(a, u(c)))
				t = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, s, t&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
	}
	return l0
}
func Fn66132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c-l1+16 < l2 {
		goto a
	}
	Fn66133(m, l3, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if f < 0 {
		goto d
	}
	b = l3
e:
	base.MemoryCopy(m, b, l1, l2)
c:
	return l1 + l2
a:
	g = Fn66292(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
d:
	b = e
	goto e
}
func Fn66235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if b != 1 {
		goto a
	}
	c = Fn66233(m, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return c
a:
	e = *I(p.Add(a, u(l0)))
	if l2 <= e-l3 {
		goto c
	}
	f = Fn66232(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l3, l1, l2)
d:
	return l3 + l2
}
func Fn66270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, l, f, n, o, r, s, b, g, c i
	var h, q j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if k != 0 {
		d = 0
		e = k
		for {
			l = 1
			f = i(u(e+d) >> (uint(l) % 32))
			n = l0 + 8 + f*24
			h = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			if h == q {
				o = *I(p.Add(a, u(n)))
				if o != 0 {
					r = *I(p.Add(a, u(l1)))
					s = Fn9463(m, o, r, base.I32_wrap_i64(h))
					a = m.M
					b = i(u(s) >> 31)
				} else {
					b = 0
				}
			} else {
				b = base.B2i32(v(h) < v(q))
			}
			if b != 0 {
				g = f + l
			} else {
				g = d
			}
			if b != 0 {
				c = e
			} else {
				c = f
			}
			if g != c {
				d = g
				e = c
				continue
			}
			break
			break
		}
		return c
	}
	return 0
}
func Fn66281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, j, b, k, e, l, f, n, o i
	_, _ = k, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c&1 == 0 {
		goto a
	}
	d = c&-2 + 4
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	k = base.B2i32(b < 0)
	if b < 0 {
		goto c
	}
	e = l1
d:
	l = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		goto e
	}
	f = b
f:
	n = Fn7953(m, d, e, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	return
a:
	g = Fn66135(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto b
	}
g:
	return
c:
	e = j
	goto d
e:
	f = l
	goto f
}
func Fn66286(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
