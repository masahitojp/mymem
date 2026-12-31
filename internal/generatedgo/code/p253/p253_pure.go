package p253

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p252"
	"sync/atomic"
	p "unsafe"
)

func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, l, n, o, q, e, f, r, s, t, w, x, g, y, h, z i
	var A, C, D, j, E, c, k, F, G i
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2472, 4)))
	if l == d {
		c = d
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n != 23 {
		c = 0
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = 0
	o = 23
	*B(p.Add(a, u(l3))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l3))+4)) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	f = e&7 ^ 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4))) = f
	r = *I(p.Add(a, v(u(l5))+8))
	s = Fn3778(m, l4, e, r, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 527710, 664, 113475)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn654(m, l0, 80, 786691, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	k = c * 28
	F = Fn684(m, l0, l1, l2, 0, l4+k, l5+k, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
c:
	h = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = h
	z = Fn3770(m, l4, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = h
		goto b
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 527710, 669, 113475)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn654(m, l0, 80, 786691, j, j)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return 0
	}
a:
	return 0
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, n, o, q, b, f, z, A, B, C, D, E, F, g, r, s i
	var d, t, h, G, H, J, e, K, L, k, N, O, w, P, Q, R i
	var S, c, T, V, l, W, x i
	var X j
	if l0 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2268, 4)))
	if n != 0 {
		b = n
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+4))
	if o == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 484, 4)))
	if q != 0 {
		b = q
		goto e
	}
c:
	b = 0
e:
	if b == 0 {
		return 2
	}
	f = 491
	z = Fn3788(m, l1, 14, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = f
		goto b
	}
	B = Fn3774(m, l1, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = f
		goto b
	}
	D = Fn3774(m, l1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = f
		goto b
	}
	if b != 0 {
		goto f
	}
	g = -1
g:
	r = 0
	if r < g {
		goto h
	}
	s = r
i:
	d = 0
j:
	if s == d {
		goto k
	}
	t = 500
	h = 0
	if b == h {
		e = h
		goto d
	}
	if d < 0 {
		e = h
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if G <= d {
		e = 0
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+d<<2)), 0, 4)))
	e = J
d:
	if e == 0 {
		c = t
		goto b
	}
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))))
	K = Fn3788(m, l1, X, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = d + 1
		goto j
	}
	c = t
b:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 522350, c, 241306)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 80, 786691, l, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = l
l:
	return x
a:
	return 0
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = F
	goto g
h:
	s = g
	goto i
k:
	k = 508
	N = Fn3775(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = k
		goto b
	}
	w = 1
	P = Fn3788(m, l1, 0, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = k
		goto b
	}
	R = Fn3775(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		x = w
		goto l
	}
	c = k
	goto b
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, s, t, k, w, x, l, f, n, E, y, g, c, h, j, o i
	var q, r, z, A, C, d, F, D, G i
	e = 0
	s = 1
	if l0 != 0 {
		t = 0
		if l1 == t {
			h = e
			j = s
			o = e
			q = t
		} else {
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
			if l2 != 0 {
				x = 255
				if u(k) <= 4294967168 {
					if k == -128 {
						l = l1 + -1
						f = 0
						n = l0 + 1
						for {
							if l == 0 {
								break
							}
							E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
							l = l + -1
							f = f | E
							n = n + 1
							continue
							break
						}
						if f != 0 {
							y = -1
						} else {
							y = 0
						}
						g = y
						c = base.B2i32(f != 0)
					} else {
						g = x
						c = 0
					}
				} else {
					g = x
					c = 1
				}
			} else {
				w = 0
				g = w
				c = base.B2i32(k < w)
			}
			h = g
			j = l1 + c
			o = l1
			q = c
		}
	} else {
		h = e
		j = s
		o = e
		q = 0
	}
	if l3 == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		if r == 0 {
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(h)
			z = h & 255
			A = -1
			C = z & 1
			d = o
			for {
				if d == 0 {
					break
				}
				F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+A+d)), 0, 1))))
				D = C + (F ^ z)
				*B(p.Add(a, base.MemoryEA(m, v(u(r+q+A+d)), 0, 1))) = b(D)
				C = i(u(D) >> 8)
				d = d + -1
				continue
				break
			}
			G = *I(p.Add(a, u(l3)))
			*I(p.Add(a, u(l3))) = G + j
		}
	}
	return j
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, e, f, n, o, g, q, h, r, d, s, t, w, x, y i
	var z, b, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(l1) <= u(c) {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) < u(l1) {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto a
	}
	f = l1 - c
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, e+c, i(0), f)
a:
	*I(p.Add(a, u(l0))) = l1
	return l1
c:
	if u(l1) < 1610612733 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn2573(m, 524304, 88, 40318)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 7, 524550, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return 0
d:
	h = 3
	r = base.I32_div_u_s(l1+h, h)
	d = r << 2
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if s&1 == 0 {
		goto e
	}
	t = Fn1492(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = t
f:
	if b != 0 {
		goto g
	}
	return 0
b:
	return 0
e:
	x = *I(p.Add(a, v(u(l0))+4))
	y = Fn3733(m, x, d, 524304, 95)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = y
	goto f
g:
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	j = *I(p.Add(a, u(l0)))
	k = l1 - j
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, b+j, i(0), k)
	goto a
}
func Fn1695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, b, o, q, f, r, s, g, t, w, c, x, y, h, z i
	var A, d, B, C, j, D, E, k, l i
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	o = Fn1696(m, l0, l1, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		l = e
		goto b
	}
	f = *I(p.Add(a, v(u(b))+12))
	if f&1 == 0 {
		c = f
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 526715, 252, 37352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 5, 124, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+12))
	c = w
c:
	if c&2 == 0 {
		d = c
		goto d
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 526715, 254, 37352)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 5, 123, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+12))
	d = A
d:
	if d&4 == 0 {
		k = d
		goto e
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 526715, 256, 37352)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 5, 122, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	k = E
e:
	l = base.B2i32(k == 0)
b:
	m.G0 = b + 16
	return l
a:
	return 0
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, f, g, o, q, h, j, k, r, s, t, w, x, y i
	var l, z, A, B, C, D, E, d, F, G, H, J, K, L, e i
	_ = K
	c = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(b))+8)) = c
	f = b + 12
	g = b + 8
	if f == c {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
c:
	if g == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = q
d:
	h = b + 28
	j = b + 16
	if h == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	s = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = s
e:
	if j == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = t
f:
	w = *I(p.Add(a, v(u(b))+16))
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, v(u(b))+8))
	l = Fn1917(m, w, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = l
	if l == 0 {
		e = 0
		goto b
	}
	A = *I(p.Add(a, v(u(b))+24))
	B = Fn1891(m, b+20, b+28, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 527305, 119, 433398)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 142, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+20))
	Fn1987(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 32
	return e
a:
	return 0
g:
	J = *I(p.Add(a, v(u(b))+20))
	K = Fn3238(m, l0, 408, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = 1
	goto b
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, t, w, x, k, e, n, g, c, y, z, A, B, o, q i
	var l, h, C, D, E, F, G, j, H, r, J, K, L, s, d i
	f = 0
	if l1 == f {
		d = f
		goto a
	}
	if l2 == 0 {
		d = f
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		d = f
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if t == 0 {
		d = f
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = w & -16
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	k = l1
	e = l2
	n = 0
	g = x
c:
	if g == 0 {
		q = k
		l = e
		h = n
		goto d
	}
	if g < e {
		goto e
	}
	c = e
f:
	if c == 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	base.MemoryCopy(m, k, y+z, c)
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = A + c
	B = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = B - c
	o = c + n
	if e <= g {
		d = o
		goto a
	}
	q = k + c
	l = e - c
	h = o
d:
	C = Fn2317(m, b, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto h
	}
	return 0
a:
	return d
e:
	c = g
	goto f
h:
	E = *I(p.Add(a, v(u(l0))+44))
	F = *I(p.Add(a, v(u(b))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	j = Fn1271(m, E, F+G, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if 0 < j {
		goto i
	}
	r = *I(p.Add(a, v(u(l0))+44))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = J
	K = *I(p.Add(a, v(u(l0))+28))
	L = *I(p.Add(a, v(u(r))+28))
	*I(p.Add(a, v(u(l0))+28)) = K | L&15
	if -1 < j {
		d = h
		goto a
	}
	if 0 < h {
		goto j
	}
	s = j
k:
	d = s
	goto a
b:
	return 0
i:
	*I(p.Add(a, v(u(b))+12)) = j
	k = q
	e = l
	n = h
	g = j
	goto c
j:
	s = h
	goto k
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, Q, s, R, T, t, c, w, U, g, V, h, W, X, x, Y i
	var y, b, j, d, z, A, Z, B, C, D, E, l, F, G, H, J i
	var aa, K, n, L, N, e, O, ab, o, ac, q, ad, ae, P, af, ag i
	var ah, f i
	r = Fn3147(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r < 1 {
		f = r
		goto b
	}
	s = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if R != 2 {
		f = s
		goto b
	}
	switch l0 + -1 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
c:
	ag = Fn3145(m, l0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = ag
b:
	return f
a:
	return 0
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if y == 0 {
		f = s
		goto b
	}
	b = y
d:
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = b + 1
	z = j & 255
	if z == 32 {
		b = d
		goto d
	}
	if 4294967290 < u(j+-14) {
		b = d
		goto d
	}
	switch z + -43 {
	case 0:
		A = 1
		goto e
	default:
	case 2:
		goto h
	}
	B = j
	C = b + 0
	D = 1
i:
	E = B + -48
	if 9 < u(E) {
		n = 0
		goto j
	}
	l = C + 1
	F = E
	G = 0
k:
	H = 10
	J = G*H - F
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	K = aa + -48
	if u(K) < u(H) {
		l = l + 1
		F = K
		G = J
		goto k
	}
	n = J
j:
	if D != 0 {
		goto l
	}
	L = n
m:
	N = 0
	e = N
n:
	O = e + 28
	if O == 420 {
		o = N
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 4)))
	if ab != L {
		e = O
		goto n
	}
	o = e + 9499808
o:
	if o != 0 {
		goto p
	}
	q = 0
q:
	*I(p.Add(a, v(u(l2))+24)) = q
	if q != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 529188, 1049, 1056176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 6, 222, P, P)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 0
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	t = 0
	c = t
s:
	w = c + 28
	if w == 420 {
		g = t
		goto t
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	if U != T {
		c = w
		goto s
	}
	g = c + 9499808
t:
	if g != 0 {
		goto u
	}
	h = 0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = h
	if h != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 529188, 1038, 1056176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 6, 222, x, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
u:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = V
	goto v
w:
	*I(p.Add(a, v(u(l2))+20)) = 0
	goto c
e:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	B = Z
	C = d
	D = A
	goto i
h:
	A = 0
	goto e
l:
	L = 0 - n
	goto m
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = ac
	goto q
r:
	*I(p.Add(a, v(u(l2))+20)) = 0
	goto c
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, j, k, e, c, l, f, n, o, q, r, g, s, b i
	d = Fn3147(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		b = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if j != 2 {
		b = 0
		goto b
	}
	if l0 != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	switch k {
	case 0:
		e = 87522
		goto d
	case 1:
		goto e
	default:
	}
f:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 529188, 1133, 499387)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 147, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = -2
b:
	return b
a:
	return 0
c:
	c = Fn3145(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l0 != 7 {
		b = c
		goto b
	}
	if c < 1 {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	n = Fn9471(m, f, 87522)
	a = m.M
	if n != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l2))+20)) = 0
h:
	*I(p.Add(a, v(u(l2))+24)) = 0
	return c
d:
	*I(p.Add(a, v(u(l2))+20)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = e
	goto c
e:
	e = 367676
	goto d
i:
	*J(p.Add(a, v(u(l2))+20)) = 4294967294
	goto f
g:
	o = Fn9471(m, f, 367676)
	a = m.M
	if o != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l2))+20)) = 1
	goto h
}
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, j, k, c, l, n, o, q, r, e, s, t, w, g i
	var x, y, f i
	d = 0
	h = m.G0
	b = h - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	base.MemoryFill(m, b+4, i(0), i(56))
	if l1 == 0 {
		f = d
		goto b
	}
	j = Fn3424(m, b+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		f = d
		goto b
	}
	if l3 != 0 {
		goto d
	}
	c = b + 60
e:
	*I(p.Add(a, v(u(b))+36)) = -1
	*I(p.Add(a, v(u(b))+44)) = 2
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))))
	if l&4 == 0 {
		goto f
	}
	n = Fn3437(m, l0, b+4, l2, c, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
g:
	if e != 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if s&8 == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 529223, 125, 377998)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 5, 120, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	Fn3412(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = base.B2i32(e != 0)
b:
	m.G0 = b + 64
	return f
a:
	return 0
d:
	c = l3
	goto e
f:
	q = Fn3436(m, l0, b+4, l2, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto g
}
func Fn4862(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, w, x, y, g, z, h, j, A, B, k, C, d, D i
	var l, E, n, b, F, c, G, o, f, H, J, K, e, L, N, O i
	var P, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	t = Fn4149(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 21 {
		goto c
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 530528, 202, 159821)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 35, 121, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	h = *I(p.Add(a, v(u(l0))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if j != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 530528, 207, 159821)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 35, 101, k, k)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
d:
	d = h + 24
	if d != 0 {
		goto e
	}
	l = 0
f:
	if d != 0 {
		goto g
	}
	n = 0
h:
	b = Fn1094(m, j, 9582764, l, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	c = 0
j:
	if b != 0 {
		goto k
	}
	o = -1
l:
	if o <= c {
		q = b
		goto m
	}
	f = 0
	if b == f {
		e = f
		goto b
	}
	if c < 0 {
		e = f
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if H <= c {
		e = 0
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+c<<2)), 0, 4)))
	e = K
b:
	L = *I(p.Add(a, v(u(l0))+8))
	N = Fn4340(m, L, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = c + 1
		goto j
	}
	Fn4796(m, b, 1386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	q = 0
m:
	return q
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = D
	goto f
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = E
	goto h
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = G
	goto l
}
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, t, b, w, c, d, x, l, n, y, z, A, o, q, r i
	var e, f, g, h, B, C, s, D, E, F, G i
	if l0 != 0 {
		goto e
	}
	o = 786690
	q = 109
f:
	r = 0
	e = r
	f = o
	g = q
	h = r
b:
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 532078, g, 56656)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 11, f, s, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn5594(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if F != 0 {
		goto c
	}
	Fn4778(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	return 0
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		b = j
		goto d
	}
	k = Fn4780(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto d
	}
	o = 524303
	q = 115
	goto f
d:
	if b != 0 {
		goto g
	}
	c = -1
h:
	d = Fn5595(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	e = 0
	f = 524301
	g = 128
	h = b
	goto b
a:
	return 0
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = w
	goto h
i:
	if l2 < c {
		goto j
	}
	l = c
k:
	if l2 < 0 {
		goto l
	}
	n = l
m:
	y = Fn4785(m, b, d, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = d
		f = 524303
		g = 132
		h = b
		goto b
	}
	A = *I(p.Add(a, u(l0)))
	if A != 0 {
		goto n
	}
	*I(p.Add(a, u(l0))) = b
n:
	return b
j:
	l = l2
	goto k
l:
	n = c
	goto m
}
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, c, D, r, l, E, F, G, b, H, s, J, t, g, K i
	var n, w, x, e, o, L, N, O, h, P, Q, R, S, T, U, V i
	var y, W, X, Y, f, Z, z, A, C, j, k i
	q = 0
	d = q
	c = q
h:
	if l2 != 0 {
		goto i
	}
	r = -1
j:
	if r <= d {
		y = c
		goto g
	}
	l = 0
	if l2 == l {
		b = l
		goto a
	}
	if d < 0 {
		b = l
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if E <= d {
		b = 0
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+d<<2)), 0, 4)))
	b = G
a:
	if l1 == 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 132, 1))))
	if H&32 == 0 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if s != 0 {
		goto l
	}
	t = -1
m:
	if t == 1 {
		goto b
	}
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if g != 0 {
		goto n
	}
	n = -1
o:
	w = 0
	if w < n {
		goto p
	}
	x = w
q:
	e = 0
r:
	if x == e {
		goto b
	}
	o = 0
	if g == o {
		h = o
		goto c
	}
	if e < 0 {
		h = o
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if L <= e {
		h = 0
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+e<<2)), 0, 4)))
	h = O
c:
	P = Fn5344(m, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P != 0 {
		e = e + 1
		goto r
	}
	k = c
e:
	d = d + 1
	c = k
	goto h
s:
	if c == 0 {
		goto t
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = Fn1046(m, f+12, f+8, X, W)
	a = m.M
	if Z != 0 {
		goto u
	}
	j = -2
f:
	m.G0 = f + 16
	if j < 1 {
		k = c
		goto e
	}
t:
	k = b
	goto e
g:
	return y
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = D
	goto j
b:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, l0, l3, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if S == 0 {
		k = c
		goto e
	}
	U = Fn5485(m, l0, b, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	y = b
	goto g
l:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = J
	goto m
n:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	n = K
	goto o
p:
	x = n
	goto q
d:
	return 0
u:
	z = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if 0 < A {
		j = z
		goto f
	}
	C = *I(p.Add(a, v(u(f))+8))
	if 0 < C {
		j = z
		goto f
	}
	j = (A | C) >> 31
	goto f
}
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, e, h, j, k, l, f, n, o, q, g, r, s, t, w, x i
	var y, z, A, C, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = c
	e = i(*B(p.Add(a, v(u(l0))+80)))
	h = e&253 | l6<<1
	*B(p.Add(a, v(u(l0))+80)) = b(h)
	if l3 == c {
		goto e
	}
	j = Fn6056(m, l0, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	d = c
c:
	return d
b:
	if l1 == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+60))
	if l2 == n {
		goto f
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 525147, 101, 85567)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 105, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	if e&4 == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+56))
	if 2 < u(l+-2) {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+64))
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, f)
	goto b
a:
	return 0
d:
	A = Fn6050(m, l0, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(A != 0)
	goto c
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = c
		goto c
	}
	y = i(*B(p.Add(a, v(u(l0))+80)))
	z = y | 8
	*B(p.Add(a, v(u(l0))+80)) = b(z)
	goto d
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, c, j, k, d, l, n, o, q, e, r, s, t, w, x i
	var y, z, f i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	h = g&254 | l6
	*B(p.Add(a, v(u(l0))+52)) = b(h)
	if l3 == 0 {
		goto b
	}
	c = -129
	if u(c) < u(l4+c) {
		goto e
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 525803, 71, 85784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 109, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	return f
b:
	if l1 == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if l2 == n {
		goto f
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 525803, 81, 85784)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 105, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	*I(p.Add(a, v(u(l0))+8)) = l4
	if l4 == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+53, l3, l4)
g:
	*I(p.Add(a, v(u(l0))+48)) = 1
	goto b
a:
	return 0
d:
	y = Fn6082(m, l0, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto c
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = 0
		goto c
	}
	*J(p.Add(a, v(u(l0))+24)) = 0
	goto d
}
func Fn6844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, k, c, l, n, o, h, q, r, s, t, w, j i
	var x, y, z, A, B, C, d i
	b = 0
	if l1 == b {
		d = b
		goto b
	}
	if l0 == 0 {
		d = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	c = Fn1416(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 527889, 138, 133683)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 524291, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	return d
d:
	if f == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	r = Fn2060(m, f, g, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
c:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527889, 145, 133683)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 203, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn1420(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
e:
	Fn1420(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < A) == 0 {
		d = b
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1987(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l1
	d = 1
	goto b
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, n, q, o, f, r, b, s, c, t, w, x, y, z, A i
	var B, C, D, E, g, h, k, F, G, e i
	var H, K j
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 4096 {
		goto c
	}
	if l != 0 {
		e = d
		goto b
	}
	n = l0 + 24
	if n != 0 {
		goto e
	}
	o = 1
f:
	if o != 0 {
		goto c
	}
	f = 0
	g = f
	h = f
	k = f
d:
	Fn1411(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn4602(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = k
b:
	return e
c:
	r = *I(p.Add(a, u(l0)))
	b = Fn4604(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l2
	*I(p.Add(a, v(u(l0))+48)) = l1
	c = Fn1410(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 3056
		*I(p.Add(a, v(u(c))+4)) = l0
		*I(p.Add(a, u(c))) = 2
	}
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn4598(m, b, w, x, y, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = H
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = B
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = K
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	*I(p.Add(a, v(u(b))+92)) = C & -61441
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, v(u(b))+92)) = E | D
	g = 0
	h = c
	k = b
	goto d
e:
	q = Fn9463(m, n, 17638484, 20)
	a = m.M
	o = base.B2i32(q == 0)
	goto f
a:
	return 0
g:
	g = b
	h = c
	k = 0
	goto d
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.M
	var j, a, k, d, g, l, n, e, f, h, o, x, q, b, y, r i
	var s, t, z, A, w i
	_ = y
	j = l6 + base.B2i32(l5 != 1)
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(a) < u(j) {
		w = 0
		goto a
	}
	if l5 == 1 {
		t = -1
		goto b
	}
	k = l2 + a + -1
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if l7 == 0 {
		goto c
	}
	*I(p.Add(c, u(l0))) = a + (l6 ^ -1) - d
	return 1
a:
	return w
b:
	z = Fn7879(m, l0, l1, l2, l3, l4, l5, l6, t, l8)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = z
	goto a
c:
	g = j + d
	l = 256
	if u(a) < u(l) {
		goto e
	}
	n = l
f:
	e = (a - g ^ g | (g ^ a) ^ a ^ -1) >> 31
	f = 0
	h = k
g:
	if n == f {
		goto h
	}
	o = -1
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	if u(d) < u(f) {
		goto i
	}
	q = x ^ d ^ o
j:
	e = q & e
	f = f + 1
	h = h + -1
	goto g
e:
	n = a
	goto f
h:
	b = 255
	y = base.B2i32(e&b == b)
	if e&b == b {
		goto k
	}
	r = 0
l:
	*I(p.Add(c, u(l0))) = r + a
	if e&b == b {
		goto m
	}
	s = 0
n:
	t = s
	goto b
i:
	q = o
	goto j
k:
	r = d ^ -1
	goto l
m:
	s = -1
	goto n
d:
	return 0
}
func Fn8236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, d, k, l, n, e, o, f, c, q, r, s, t, w i
	var x, y, z, A, B i
	var C j
	_, _, _, _ = h, t, y, A
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn8422(m, b, l1+28)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 17640408
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if k == -1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640408, b+8, 3642)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	e = n + -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((o-f)>>2) <= u(e) {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if c != 0 {
		goto f
	}
e:
	Fn8163(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = Fn8423(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	m.G0 = b + 16
	return l2
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = Fn8423(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
c:
	return 0
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c, 9688016, 9688042, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, l, d, r, n, f, g, s, t, w, x, c, y, o, q, z i
	var A, C i
	var D, E j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = g + f
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c+37)), 0, 1))) = b(w)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(t)
	y = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(y)
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9697700
	q = c + 13
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	A = s&63 | z&61440 | 1344
	*H(p.Add(a, u(q))) = h(A)
	return o
d:
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[1]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn9429(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var F, c, s, t, o, w, x, y, z, f, A, G, d, B, C, q i
	var H, K, L i
	var b, r, D, g, e, E, N, O, P, Q, h, k, R, S, l, n j
	F = m.G0
	c = F - 32
	m.G0 = c
	s = base.I32_wrap_i64(j(v(l2) >> 48))
	t = 32767
	o = s & t
	if o == t {
		l = l1
		n = l2
		goto b
	}
	if o != 0 {
		goto e
	}
	b = 0
	r = l2 & 9223372036854775807
	D = 9223090561878065152
	if r == D {
		goto f
	}
	w = base.B2i32(v(D) < v(r))
g:
	if w != 0 {
		z = 1
		goto d
	}
	if base.B2i32(b|l1|(0|r) == 0) == 0 {
		goto h
	}
	f = 0
a:
	if f != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	l = l1
	n = l2
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = n
	m.G0 = c + 32
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o + -16382
	l = l1
	n = base.I64_extend_i32_u(s&32768|16382)<<48 | l2&281474976710655
	goto b
i:
	Fn9602(m, c, l1, l2, 0, 4645181540655955968)
	a = m.M
	A = c + 16
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	G = m.G0
	d = G - 32
	m.G0 = d
	B = base.I32_wrap_i64(j(v(e) >> 48))
	C = 32767
	q = B & C
	if q == C {
		h = g
		k = e
		goto c
	}
	if q != 0 {
		goto j
	}
	E = 0
	H = Fn9592(m, g, e, E, E)
	a = m.M
	if H != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	h = g
	k = e
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = k
	m.G0 = d + 32
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	S = *J(p.Add(a, v(u(c))+16))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = L + -120
	l = S
	n = R
	goto b
d:
	f = z
	goto a
f:
	w = base.B2i32(l1 != b)
	goto g
h:
	if b&l2 < 0 {
		goto l
	}
	if l2 == b {
		goto m
	}
	x = base.B2i32(l2 < b)
n:
	if x == 0 {
		goto o
	}
	f = -1
	goto a
l:
	if l2 == b {
		goto p
	}
	y = base.B2i32(b < l2)
q:
	if y == 0 {
		goto r
	}
	f = -1
	goto a
o:
	f = base.B2i32(l1^b|(l2^b) != 0)
	goto a
m:
	x = base.B2i32(v(l1) < v(b))
	goto n
r:
	z = base.B2i32(l1^b|(l2^b) != 0)
	goto d
p:
	y = base.B2i32(v(b) < v(l1))
	goto q
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q + -16382
	h = g
	k = base.I64_extend_i32_u(B&32768|16382)<<48 | e&281474976710655
	goto c
k:
	Fn9602(m, d, g, e, 0, 4645181540655955968)
	a = m.M
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	Fn9429(m, d+16, N, O, l3)
	a = m.M
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	Q = *J(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = K + -120
	h = Q
	k = P
	goto c
}
func Fn9538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, Q, q, R, r, S, T, U, V, W, s, t, h, X, c i
	var w, Y, Z, aa, ab, f, x, y, z, k, A, C, D, d, E, F i
	var ac, ad, G, ae, af, ag, ah, H, K, ai, aj, ak, l, L, g i
	var al, am, n, N, o, O j
	_, _ = ah, aj
	P = m.G0
	e = P - 16
	m.G0 = e
	Fn9571(m)
	a = m.M
	Q = 1
	q = e + 12
	R = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(R+376)), 0, 4)))
	if q == 0 {
		goto e
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = S
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))) = b(Q)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if T == 0 {
		U = 0
		V = m.G1
		W = *I(p.Add(a, base.MemoryEA(m, v(u(V+376)), 0, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(W)), 36, 1))) = b(U)
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if s == 0 {
		goto f
	}
	t = l0 + 28
	h = s
g:
	if 3 <= h {
		goto h
	}
	X = m.G0
	c = X - 16
	m.G0 = c
	if l2 != 0 {
		goto i
	}
	O = -1
j:
	z = 0
	k = Fn9367(m, t, 128, h, O)
	a = m.M
	A = z - k
	if k&-17 != -27 {
		goto k
	}
	C = A
l:
	if k != -73 {
		goto m
	}
	D = A
n:
	d = D
a:
	m.G0 = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if E == 0 {
		goto c
	}
	if d == 73 {
		goto c
	}
	if d != 28 {
		h = E
		goto g
	}
c:
	F = *I(p.Add(a, v(u(e))+12))
	if 2 < u(F) {
		goto o
	}
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 36, 1))) = b(F)
o:
	if d == 28 {
		g = d
		goto b
	}
	if d == 73 {
		g = d
		goto b
	}
p:
	ag = 0
	ah = base.AtomicFence(m)
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17643168, 4)))
	if H == ag {
		goto d
	}
	K = 0
	Fn9503(m, 17643168, 17691452, H, K)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if ai == K {
		goto d
	}
	aj = Fn9368(m, 17643168, 1)
	a = m.M
d:
	if l1 == 0 {
		goto q
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ak
q:
	l = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if L == l {
		g = l
		goto b
	}
	Fn9058(m, L)
	a = m.M
	g = l
b:
	m.G0 = e + 16
	return g
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = *I(p.Add(a, v(u(e))+12))
	if 2 < u(G) {
		goto r
	}
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 36, 1))) = b(G)
r:
	goto p
i:
	w = 28
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 999999999 < u(Y) {
		d = w
		goto a
	}
	Z = Fn9092(m, 0, c)
	a = m.M
	if Z != 0 {
		d = w
		goto a
	}
	al = *J(p.Add(a, u(l2)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	n = al - am
	*J(p.Add(a, u(c))) = n
	aa = *I(p.Add(a, v(u(l2))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = aa - ab
	*I(p.Add(a, v(u(c))+8)) = f
	if -1 < f {
		y = f
		o = n
		goto s
	}
	x = f + 1000000000
	*I(p.Add(a, v(u(c))+8)) = x
	N = n + -1
	*J(p.Add(a, u(c))) = N
	y = x
	o = N
s:
	if !(0 <= o) {
		d = 73
		goto a
	}
	O = o*1000000000 + base.I64_extend_i32_s(y)
	goto j
k:
	C = z
	goto l
m:
	D = C
	goto n
}
func Fn12131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, l, n, c, o, q, r, s, t, d, e, w, x, y i
	var z, A, B, f, C, g, D, E, F, G, H, J, K, L, b i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 0
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = base.B2i32(n == 15060140)
d:
	if l1 == 0 {
		d = 1
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = 0
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	d = base.B2i32(t == 15060140)
e:
	e = 0
	if c&d != 1 {
		b = e
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 10 {
		goto f
	}
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = base.B2i32(f != 9)
	if l1 == 0 {
		b = g
		goto b
	}
	if f == 9 {
		goto c
	}
	b = g
b:
	return b
a:
	return 0
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 10 {
		b = 0
		goto b
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 116, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = base.B2i32(K != 9)
	goto b
f:
	if l1 == 0 {
		b = e
		goto b
	}
	goto c
	goto c
}
func Fn12356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, c, n, g, o, q, r, s, t, e, w, f, x, y, z i
	var d i
	var h, A, C j
	k = l4
	l = m.G0
	c = Fn11999(m, l0, l1, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = h
	g = 0
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, u(c))) = 9829804
	o = 1
	*B(p.Add(a, v(u(c))+105)) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 1))) = b(g)
	q = i(*B(p.Add(a, v(u(c))+111)))
	r = q | 2
	*B(p.Add(a, v(u(c))+111)) = b(r)
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(w-f) < 32 {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = f + 32
	d = f
c:
	if d == 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(k)
	*J(p.Add(a, v(u(d))+8)) = C
	*J(p.Add(a, v(u(d))+16)) = 0
d:
	*I(p.Add(a, v(u(c))+164)) = d
	return c
a:
	return 0
b:
	x = Fn52150(m, e, 32)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = x
		goto c
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13020(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, e, n, o, q, c, r, s, N, O, P, Q, t, w, x i
	var f, y, g, z, d, A, R, S, h, C, D, E, F, G, H, K i
	var T, L j
	if l2 != 0 {
		goto a
	}
	k = 0
	d = k
	A = k
b:
	R = 246
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(R)
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(S)
	*B(p.Add(a, v(u(l0))+104)) = b(d)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	h = A + d
	C = 65
	if u(h) < u(C) {
		goto c
	}
	D = C
d:
	E = 0
	F = D + base.B2i32(d != E) + base.B2i32(h != E)
	G = 1
	if u(G) < u(F) {
		goto e
	}
	H = G
f:
	T = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	L = base.I64_extend_i32_u(H) * T
	if base.I32_wrap_i64(j(v(L)>>32)) != 0 {
		goto g
	}
	K = base.I32_wrap_i64(L)
h:
	*I(p.Add(a, v(u(l0))+80)) = K
	return
a:
	l = 0
	e = l1
	n = l2
	o = l
	q = l
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	s = q & 255
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 208, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	t = i(*B(p.Add(a, v(u(c))+104)))
	if t == 31 {
		goto k
	}
	w = t
l:
	x = (P - w) & 255
	if u(x) < u(s) {
		goto m
	}
	f = x
n:
	y = o & 255
	if u(r) < u(y) {
		goto o
	}
	g = r
p:
	z = n + -1
	if z != 0 {
		e = e + 4
		n = z
		o = g
		q = f
		goto i
	}
	d = g
	A = f
	goto b
j:
	return
k:
	w = 0
	goto l
m:
	f = s
	goto n
o:
	g = y
	goto p
c:
	D = h
	goto d
e:
	H = F
	goto f
g:
	K = -1
	goto h
}
func Fn13051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, d, e, o, f, g, q, r, s, t, w, x, y, h, z i
	var A, C, l, D, E i
	var F j
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+20)) = 9975944
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	*B(p.Add(a, v(u(c))+16)) = b(e)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	if e != 1 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
		if f == 0 {
		} else {
			*I(p.Add(a, v(u(c))+24)) = f
		}
		*I(p.Add(a, v(u(l1))+v(k[2]))) = c + 20
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	r = Fn9478(m, g)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	t = Fn15188(m, l1, q, g, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		F = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if y != 1 {
		} else {
			h = *I(p.Add(a, v(u(c))+12))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6944, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
			*I(p.Add(a, v(u(h))+v(k[2]))) = A
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(F)
			m.ExcPending = 1
		}
		return 0
	}
	C = i(*B(p.Add(a, v(u(c))+16)))
	if C != 1 {
	} else {
		l = *I(p.Add(a, v(u(c))+12))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6944, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
		*I(p.Add(a, v(u(l))+v(k[2]))) = E
	}
	m.G0 = c + 32
	return t
}
func Fn13192(m *base.Module, l0 int32) {
	a := m.M
	var o, x, k, l, g, q, n, c, y, z, A, f, C, D, h, E i
	var r, d, F, s, G, H, e, K, t, L, N, O, w i
	var P, Q, R, S, T, U, V, W, X j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if o == 0 {
	} else {
		x = *I(p.Add(a, v(u(l0))+280))
		k = l0 + 116
		l = l0 + 24
		g = l0 + 136
		q = o << 2
		n = x
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			y = *I(p.Add(a, v(u(l0))+80))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = y
			z = *I(p.Add(a, v(u(l0))+104))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = z
			P = *J(p.Add(a, v(u(l0))+256))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = P
			base.MemoryCopy(m, c+192, l0+192, i(40))
			Q = *J(p.Add(a, v(u(l0))+236))
			*J(p.Add(a, v(u(c))+236)) = Q
			A = i(*B(p.Add(a, v(u(l0))+244)))
			*B(p.Add(a, v(u(c))+244)) = b(A)
			R = *J(p.Add(a, v(u(l0))+248))
			*J(p.Add(a, v(u(c))+248)) = R
			f = c + 136
			if f == g {
			} else {
				S = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = S
				C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = C
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(D)
				h = 20
				for {
					E = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
					r = h + 4
					if r != 56 {
						h = r
						continue
					}
					break
					break
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 156
			}
			d = c + 24
			if l == d {
			} else {
				F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
				if F != 1 {
				} else {
					s = 0
					*I(p.Add(a, v(u(d))+12)) = s
					*B(p.Add(a, v(u(d))+16)) = b(s)
					G = *I(p.Add(a, u(d)))
					Fn9058(m, G)
					a = m.M
					*J(p.Add(a, u(d))) = 0
				}
				H = 0
				*B(p.Add(a, v(u(d))+16)) = b(H)
				T = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				*J(p.Add(a, u(d))) = T
				U = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
				*J(p.Add(a, v(u(d))+8)) = U
			}
			e = c + 116
			if k == e {
			} else {
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
				if K != 1 {
				} else {
					t = 0
					*I(p.Add(a, v(u(e))+12)) = t
					*B(p.Add(a, v(u(e))+16)) = b(t)
					L = *I(p.Add(a, u(e)))
					Fn9058(m, L)
					a = m.M
					*J(p.Add(a, u(e))) = 0
				}
				N = 0
				*B(p.Add(a, v(u(e))+16)) = b(N)
				V = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				*J(p.Add(a, u(e))) = V
				W = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				*J(p.Add(a, v(u(e))+8)) = W
			}
			O = *I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = O
			X = *J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8)))
			*J(p.Add(a, v(u(c))+44)) = X
			w = q + -4
			if w != 0 {
				q = w
				n = n + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn13335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, k, l, n, o, q, r, e, s, t, w, x, y, z, A, C i
	var D, d, E, F, f, G, H, g, J, K, L, h, N, b, j, O i
	var P, Q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if c != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+132))
	l = *I(p.Add(a, v(u(l0))+136))
	Fn13134(m, l0, l1, l2, l3, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 952, 1))))
	if q != 0 {
		b = c
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+124)))
	if r&1 == 0 {
		b = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 17 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+160))
	b = y
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 220, 4)))
	m.T0[P].(func(*base.Module, i, i, i, i))(m, j, l1, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return
	}
a:
	return
d:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+160))
	if C == 1 {
		b = d
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+136))
	if E != 0 {
		b = d
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+56))
	if F == 0 {
		b = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 280, 4)))
	g = m.T0[H].(func(*base.Module, i) i)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	h = 0
	Fn26823(m, l1, l2, K, L, h, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
}
func Fn13938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, f, g, t, w, d, x, j, e, k, y, b, z, l i
	var n, h, o, A, B, C, D, q, E i
	_ = C
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(r) {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	g = l1 * 56
	if u(s-f) < u(g) {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = f + g
	d = f
c:
	if d != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	t = Fn52150(m, c, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = t
		goto c
	}
e:
	return 0
d:
	x = *I(p.Add(a, v(u(l0))+8))
	if x == 0 {
		goto f
	}
	j = 0
	e = j
	k = j
g:
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = 0
	l = d + e
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = z
	n = 4
	base.MemoryCopy(m, l+n, b+n, i(52))
	h = *I(p.Add(a, u(b)))
	o = 0
	*I(p.Add(a, u(b))) = o
	if h == o {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
h:
	q = k + 1
	E = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(E) {
		e = e + 56
		k = q
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	goto a
}
func Fn14830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var c, k, a, d, e, l, n, f, g, j, o, q i
	_ = o
	c = 0
	k = m.G0
	a = k - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 68, 4))) = l7
	*I(p.Add(b, v(u(a))+64)) = l6
	*I(p.Add(b, v(u(a))+60)) = l5
	*I(p.Add(b, v(u(a))+56)) = l4
	*H(p.Add(b, v(u(a))+52)) = h(c)
	*I(p.Add(b, v(u(a))+48)) = l3
	*I(p.Add(b, v(u(a))+44)) = l2
	*I(p.Add(b, v(u(a))+40)) = l1
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, v(u(a))+8)) = 8492
	d = 8
	e = Fn26360(m, l0, a+d, 1, d, a+40)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	n = i(*B(p.Add(b, v(u(a))+52)))
	if n&1 == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	f = 0
	*H(p.Add(b, v(u(a))+20)) = h(f)
	*I(p.Add(b, v(u(a))+16)) = l3
	g = 1
	*I(p.Add(b, v(u(a))+12)) = g
	*I(p.Add(b, v(u(a))+8)) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = f
	*I(p.Add(b, v(u(a))+72)) = 8492
	j = 8
	o = Fn26360(m, l0, a+72, g, j, a+j)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = a + 80
	return e
b:
	return 0
}
func Fn15028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, r, s, t, j, w, P, Q, x, c, R, y, k, z, A i
	var B, C, S, T, D, E, l, F, G, d, J, K, U, V, g, n i
	var o, h, W, q, e, X, L, Y, f, Z, N i
	_ = Z
	O = m.G0
	b = O - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	s = r + -1
	*I(p.Add(a, v(u(l0))+32)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	j = *I(p.Add(a, v(u(l2))+4))
	if j == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = t
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = j
	w = l0 + l1<<3
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if P != l2 {
		goto f
	}
	Q = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = Q
f:
	x = *I(p.Add(a, v(u(l0))+24))
	if u(s) < u(x+-1) {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if r != x {
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if R == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+8))
	if y == 0 {
		goto h
	}
	k = y
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, k, 20)
	a = m.M
	if z != 0 {
		k = z
		goto i
	}
h:
	A = 0
	*I(p.Add(a, v(u(c))+8)) = A
	B = *I(p.Add(a, v(u(c))+4))
	if B == A {
		goto c
	}
	C = B << 2
	if C == 0 {
		goto c
	}
	S = *I(p.Add(a, u(c)))
	base.MemoryFill(m, S, i(0), C)
c:
	*I(p.Add(a, v(u(c))+12)) = 0
a:
	m.G0 = b + 16
	return
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = T
	D = b + 8
	E = b + 4
	l = Fn15050(m, c, E)
	a = m.M
	if l != 0 {
		goto j
	}
	g = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = g
	*I(p.Add(a, u(D))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if n == o {
		e = n
		goto d
	}
	h = n
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if W == l2 {
		e = h
		goto d
	}
	q = *I(p.Add(a, u(h)))
	if q != o {
		h = q
		goto k
	}
	e = q
d:
	if e == o {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+36))
	L = 0
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15055(m, f+4, X, e)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = L
	if N == L {
		goto l
	}
	Fn9018(m, N, 20)
	a = m.M
l:
	m.G0 = f + 16
	goto a
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = l
m:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if d == 0 {
		g = d
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if K != U {
		g = d
		goto b
	}
	V = Fn9463(m, J+6, F+6, K)
	a = m.M
	if V == 0 {
		G = d
		goto m
	}
	g = d
	goto b
}
func Fn15059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, g, h, f, k, l, d, t, w, x, y, n, z i
	var A, B, C, D, b, E, o, F, G, H, J, K, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, e i
	var ad j
	q = m.G0
	c = q - 48
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r != 0 {
		goto c
	}
	e = 0
b:
	m.G0 = c + 48
	return e
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	g = l1
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = 0
	l = base.B2i32(f != k)
	if f == k {
		e = l
		goto b
	}
	d = Fn26123(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17821784, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821795, 1))))
	if y < w {
		goto f
	}
	n = 17821784
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	Fn52178(m, 1227, 0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 1
	goto b
h:
	e = l
	goto b
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b = Fn15509(m, c+12, A, B, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 1
	F = Fn15662(m, s, b, 17821784, 0, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, v(u(b))+24))
	W = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, V, W&2147483647)
	a = m.M
j:
	X = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
k:
	aa = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aa {
		goto l
	}
	ab = *I(p.Add(a, u(b)))
	ac = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
l:
	if F == 0 {
		g = h
		goto d
	}
	goto h
a:
	return 0
f:
	n = x
	goto g
i:
	H = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < J {
		goto m
	}
	K = *I(p.Add(a, v(u(b))+24))
	L = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, K, L&2147483647)
	a = m.M
m:
	N = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < N {
		goto n
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, O, P&2147483647)
	a = m.M
n:
	Q = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < Q {
		goto o
	}
	R = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn15257(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, a, f, g, h, d, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	e = m.G0
	a = e - 16
	m.G0 = a
	f = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 1))) = b(f)
	*I(p.Add(c, v(u(a))+4)) = 1
	g = m.G1
	h = *I(p.Add(c, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	*I(p.Add(c, u(a))) = h
	d = Fn15792(m, a, 0)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Fn15062(m, l0)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	t = i(*B(p.Add(c, v(u(a))+8)))
	if t != 1 {
		goto d
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = 9969724
	w = *I(p.Add(c, u(a)))
	Fn15035(m, w+776, a+12)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = a + 16
	return d ^ 1
a:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 1))))
	if o != 1 {
		goto f
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = 9969724
	q = *I(p.Add(c, u(a)))
	Fn15035(m, q+776, a+12)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, d, r, s, t, w, x, e, y, z, A i
	var f, C, D, E, F, G, g, H, J, K, h, L, N, O, j, P i
	var Q, R, b i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))))
	if l != 0 {
		goto d
	}
	c = l0 + 28
	n = *I(p.Add(a, v(u(l0))+36))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, c, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	d = 1
	r = *I(p.Add(a, v(u(l0))+36))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, c, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = d
		goto b
	}
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))))
	if x != 0 {
		goto e
	}
	e = l0 + 44
	y = *I(p.Add(a, v(u(l0))+52))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, e, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	f = 1
	C = *I(p.Add(a, v(u(l0))+52))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, e, l1, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		b = f
		goto b
	}
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 1))))
	if G != 0 {
		goto f
	}
	g = l0 + 60
	H = *I(p.Add(a, v(u(l0))+68))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, g, l1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	h = 1
	L = *I(p.Add(a, v(u(l0))+68))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, g, l1, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = h
		goto b
	}
f:
	j = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 1))))
	if Q != 0 {
		b = j
		goto b
	}
	Fn15642(m, l1, l0+76)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = j
b:
	return b
c:
	return 1
a:
	return 0
}
func Fn15457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, b, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x, y, z, A, B, C, D, E i
	var F j
	_, _, _, _ = n, s, B, D
	e = m.G0
	c = e - 144
	m.G0 = c
	b = Fn15420(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn15456(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = Fn8117(m, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn15195(m, l0, b+4, c+143)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < y {
		goto c
	}
	z = *I(p.Add(a, v(u(b))+36))
	A = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, z, A&2147483647)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	B = Fn8423(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8075(m, b+56)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = c + 144
		return
	}
a:
	return
b:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = Fn15421(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn15468(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, g, c, h, k, l, n, o, e, f, q, r, s, t, w i
	var x, y, z, A, B j
	_ = o
	d = m.G0
	b = Fn9012(m, 40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9964328
	*I(p.Add(a, u(b))) = 9962936
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 9962980
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = x
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	m.T0[k].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(b))+16)) = 9964312
	*I(p.Add(a, v(u(b))+4)) = 9964292
	*I(p.Add(a, u(b))) = 9964268
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = z
	e = 32
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = A
	f = 16
	Fn15430(m, b+f, l0+f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return b
a:
	return 0
c:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	o = Fn8959(m, b+4)
	a = m.M
	Fn9018(m, b, 40)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
d:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	m.T0[t].(func(*base.Module, i))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn16353(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, k, e, l, n, o, q, r, s, t, w, x, y, d i
	var z, A, C, D, E, F, G, H, J, K, L, N, O, f i
	var P j
	_ = A
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	e = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 17 {
		f = e
		goto b
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 264, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	d = Fn11138(m, c, 238331)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = Fn46402(m, x, d, c+15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, u(d)))
	Fn9058(m, H)
	a = m.M
e:
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != 0 {
		f = e
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 104, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N&7 + e
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(d)))
	Fn9058(m, F)
	a = m.M
f:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn16668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, d, k, l, n, o, q, r, s, t, w, x, e, b, c i
	var y, z, A, f, C, D, E, g, F, G, H, J, K, L, N, O i
	_, _, _, _, _, _ = n, q, t, y, G, K
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 664, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9478(m, d)
	a = m.M
	n = Fn28764(m, l2, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9813(m, l2, 40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	if s != 1 {
		goto b
	}
	t = Fn28764(m, l2, 1512272, 9)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(l0))+128))
	if x == 0 {
		goto c
	}
	e = 0
	b = e
	c = e
d:
	if c == 0 {
		goto e
	}
	y = Fn9813(m, l2, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A+b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 220, 4)))
	m.T0[D].(func(*base.Module, i, i, i, i))(m, f, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = c + 1
	F = *I(p.Add(a, v(u(l0))+128))
	if u(g) < u(F) {
		b = b + 4
		c = g
		goto d
	}
c:
	G = Fn9813(m, l2, 41)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+164))
	if J == 0 {
		goto f
	}
	K = Fn28764(m, l2, 1530063, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+164))
	Fn13863(m, N+24, l1, l2, l3, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	return
a:
	return
}
func Fn16767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, d, F, G, H, J, K, L, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if f != 1 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if g != 0 {
		goto f
	}
	h = i(*B(p.Add(a, v(u(c))+272)))
	if h != 1 {
		goto d
	}
	j = i(*B(p.Add(a, v(u(c))+57)))
	if j != 0 {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 776, 4)))
	m.T0[l].(func(*base.Module, i))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if o != 1 {
		goto g
	}
	q = Fn16758(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
c:
	E = i(*B(p.Add(a, v(u(l0))+106)))
	if E != 0 {
		e = 0
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+212))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	return H
e:
	return e
f:
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	return 0
a:
	return 0
b:
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	e = base.B2i32(C == 3)
	goto e
g:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 780, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn16792(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, k, l, n, o, q, c, r, s, t, w, x, d i
	var y, z, A, C, D, E, F, G, H, K, e, L, N, O, P, Q i
	var R, S i
	var T, U j
	_, _, _, _, _ = o, w, A, F, R
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if f != 2 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	T = m.T0[h].(func(*base.Module, i) j)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+224)) = T
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 780, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+112))
	U = *J(p.Add(a, v(u(l0))+224))
	r = i(*B(p.Add(a, v(u(l0))+107)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, j, i) i)(m, c, U, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	d = l0 + 232
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 76, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, b, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 780, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+236))
	K = *I(p.Add(a, v(u(l0))+232))
	e = *I(p.Add(a, v(u(l0))+112))
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1752, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, e, K, H, O)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
a:
	return
}
func Fn16865(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, t, w, x, y, z, A, c, e, f, C, g, D, d, h, k i
	var l, E, F, G, H, n, o, K i
	var L, q, r, N, s, O, P j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 1))))
	if t != 1 {
		c = b
		goto b
	}
	w = i(*B(p.Add(a, v(u(b))+57)))
	if w != 0 {
		c = b
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 776, 4)))
	m.T0[y].(func(*base.Module, i))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+164))
	c = A
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 300, 4)))
	if f == 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 525, 1))))
	if C != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if g == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+236))
	d = D
	h = g << 2
	k = 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	n = k | G
	o = h + -4
	if o != 0 {
		d = d + 4
		h = o
		k = n
		goto d
	}
	if n&1 == 0 {
		goto a
	}
	L = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, v(u(l0))+224)) = 0
	q = 1
	K = i(*B(p.Add(a, v(u(l0))+211)))
	if K != 0 {
		goto e
	}
	r = L + q
f:
	N = *J(p.Add(a, v(u(l0))+216))
	s = r + N
	*J(p.Add(a, v(u(l0))+216)) = s
	return s
c:
	return 0
a:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, v(u(l0))+224)) = O + 1
	P = *J(p.Add(a, v(u(l0))+216))
	return P
e:
	r = q
	goto f
}
func Fn16885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, k, c, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, f i
	var N, e, O, g j
	h = m.G0
	d = h - 16
	m.G0 = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 188, 4)))
	N = m.T0[n].(func(*base.Module, i) j)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if N&-2305843009213693953 != 0 {
		goto b
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 2 {
		goto b
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	e = m.T0[x].(func(*base.Module, i) j)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = e
	if 0 < e {
		g = e
		goto c
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 244, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	O = *J(p.Add(a, v(u(l0))+216))
	g = O
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = g
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))) = b(E)
	f = 0
d:
	m.G0 = d + 16
	return f
b:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 664, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	Fn52178(m, 1210, 0, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = 1
		goto d
	}
a:
	return 0
}
func Fn16938(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, j, k, d, l, n, o, q, f, r, s, g, t, w, h i
	var x i
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9985016
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, v(u(l0))+252)) = e
	if c == e {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if j != 1 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(c))+4)))
	if k&1 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	q = i(*B(p.Add(a, v(u(l0))+248)))
	if q != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(l0))+244)) = f
	*B(p.Add(a, v(u(l0))+248)) = b(f)
	r = *I(p.Add(a, v(u(l0))+232))
	Fn9058(m, r)
	a = m.M
	*J(p.Add(a, v(u(l0))+232)) = 0
c:
	s = i(*B(p.Add(a, v(u(l0))+228)))
	if s != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(l0))+224)) = g
	*B(p.Add(a, v(u(l0))+228)) = b(g)
	t = *I(p.Add(a, v(u(l0))+212))
	Fn9058(m, t)
	a = m.M
	*J(p.Add(a, v(u(l0))+212)) = 0
d:
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(l0))+36)) = h
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	x = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, x)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
e:
	return l0
b:
	return 0
}
func Fn16944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, c, o, q, r, s, t, w, x, y i
	var z, A, C, d, D, E, F, G, H, J, K, L, e, N, O, P i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 245 {
		goto e
	}
	k = Fn13273(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if n != 1 {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if o != 0 {
		goto g
	}
	q = i(*B(p.Add(a, v(u(c))+272)))
	if q != 1 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(c))+57)))
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 776, 4)))
	m.T0[t].(func(*base.Module, i))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 780, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = 7
		goto h
	}
f:
	C = i(*B(p.Add(a, v(u(l0))+106)))
	if C == 1 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		goto i
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	F = D & (E ^ -1)
	*B(p.Add(a, u(d))) = b(F)
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	K = Fn11014(m, l1, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
h:
	return e
a:
	return 0
c:
	O = Fn13797(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
g:
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	goto c
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if G != 1 {
		goto d
	}
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(H)
	goto d
}
func Fn16952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, c, o, q, r, s, e, t, w, x, d, f, y, z i
	var A, g i
	var C, h j
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = Fn16665(m, l0, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l1
	d = 0
	*B(p.Add(a, v(u(c))+248)) = b(d)
	*I(p.Add(a, v(u(c))+244)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+240)) = f
	h = 0
	*J(p.Add(a, v(u(c))+232)) = h
	*B(p.Add(a, v(u(c))+228)) = b(d)
	*I(p.Add(a, v(u(c))+224)) = d
	*I(p.Add(a, v(u(c))+220)) = f
	*J(p.Add(a, v(u(c))+212)) = h
	*I(p.Add(a, u(c))) = 9985016
	y = 245
	*B(p.Add(a, v(u(c))+98)) = b(y)
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 16044356
	z = 31
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*I(p.Add(a, v(u(c))+80)) = -1
	A = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if A&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(c))+52)) = g
	return c
b:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if r != 1 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(l1))+4)))
	if s&1 != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l1)))
	if e == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
a:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
e:
	return 0
c:
	g = 1
	goto d
}
func Fn17844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, d, q, r, e, s, f, t, b, c, g, w, x, y, z i
	var A, C, h, D, E, F, G, H, J, j, K, k, L, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = n + o*12
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, v(u(l1))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
	f = d + -12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = s - t
	if r-e < b {
		goto f
	}
	if b < 1 {
		k = e
		goto b
	}
	c = 0
g:
	g = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, u(f)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w+c)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, g, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, v(u(l1))+8))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+c)), 0, 1))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, h, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if A != H {
		goto a
	}
	j = c + 1
	if b == j {
		goto h
	}
	c = j
	goto g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = l
	return
e:
	l = 0
	goto d
f:
	*I(p.Add(a, u(l1))) = -993
	goto e
b:
	*I(p.Add(a, u(l1))) = -994
	*I(p.Add(a, v(u(l1))+8)) = k + b
	L = *I(p.Add(a, v(u(l0))+4))
	l = L
	goto d
h:
	K = *I(p.Add(a, v(u(l1))+8))
	k = K
	goto b
a:
	*I(p.Add(a, u(l1))) = -993
	goto e
c:
	return
}
func Fn17853(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, l, n, o, q, r, A, d, B, s, e, c, t, w, h i
	var x, C, j, y, D, f, E, g, F, G, H, k, J, K, L i
	_ = G
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038872
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 68
	l = b + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		goto b
	}
	Fn14958(m, n, o)
	a = m.M
	q = *I(p.Add(a, u(l)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, r, A-r)
	a = m.M
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = d
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn9018(m, d, B-d)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 44
	s = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == t {
		j = c
		y = e
		goto e
	}
	w = t
f:
	h = w + -24
	Fn16124(m, h)
	a = m.M
	if h != c {
		w = h
		goto f
	}
	x = *I(p.Add(a, u(s)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	j = C
	y = x
e:
	*I(p.Add(a, v(u(e))+4)) = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, j, D-j)
	a = m.M
d:
	f = *I(p.Add(a, v(u(l0))+32))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+36)) = f
	E = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, f, E-f)
	a = m.M
g:
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+24)) = g
	F = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, g, F-g)
	a = m.M
h:
	G = Fn8423(m, l0+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	k = *I(p.Add(a, v(u(l0))+4))
	if k == 0 {
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn17886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, f, E, F, c, k, l, n, G, H, g, J, K, L, N i
	var o, h, O, q, d, r, P, s, Q, t, w, R, S, T, U, V i
	var x, j, W, y, e, z, X, A, Y i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = C + D<<3
	E = *I(p.Add(a, u(l1)))
	if E != -991 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = F + 1
	*I(p.Add(a, u(f))) = c
	k = *I(p.Add(a, v(u(l0))+16))
	l = base.B2i32(u(c) < u(k))
	n = *I(p.Add(a, v(u(l0))+12))
	if u(k) <= u(c) {
		g = l
		goto a
	}
	if u(c) < u(n) {
		g = l
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	H = *I(p.Add(a, v(u(l1))+8))
	g = base.B2i32(G != H)
a:
	if g == 0 {
		goto b
	}
	if u(c) < u(n) {
		goto b
	}
	*I(p.Add(a, u(l1))) = -992
	return
d:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
	w = *I(p.Add(a, v(u(l0))+16))
	if w == t {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+12))
	if R != 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = -992
	return
b:
	*I(p.Add(a, u(l1))) = -994
	if g == 0 {
		goto e
	}
	J = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = J
	K = *I(p.Add(a, v(u(l1))+28))
	L = *I(p.Add(a, v(u(l0))+20))
	N = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+L<<3)), 4, 4))) = N
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, v(u(l0))+24))
	if o == h {
		goto f
	}
	O = *I(p.Add(a, v(u(l1))+16))
	q = *I(p.Add(a, v(u(l1))+12))
	d = h*12 + O + -12
	r = o - h
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(P)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = q
	s = r + -1
	if s != 0 {
		d = d + 12
		r = s
		goto g
	}
f:
	return
e:
	Q = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = Q
	return
c:
	*I(p.Add(a, u(l1))) = -994
	if w == 0 {
		goto h
	}
	S = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = S
	T = *I(p.Add(a, v(u(l1))+28))
	U = *I(p.Add(a, v(u(l0))+20))
	V = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(T+U<<3)), 4, 4))) = V
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = *I(p.Add(a, v(u(l0))+24))
	if x == j {
		goto i
	}
	W = *I(p.Add(a, v(u(l1))+16))
	y = *I(p.Add(a, v(u(l1))+12))
	e = j*12 + W + -12
	z = x - j
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 1))) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = y
	A = z + -1
	if A != 0 {
		e = e + 12
		z = A
		goto j
	}
i:
	return
h:
	Y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = Y
	return
}
func Fn18219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, q, r, c, s, t, d, w, x, y, z, A, C, D, e i
	var E, F, G, H, J, j, K, L, N, k, O, l, n, f, P, Q i
	var R, g i
	h = 1
	o = Fn12006(m, l0, l1, 0, -1, h, 15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		g = h
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if t == 5 {
		goto d
	}
	d = s
e:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = d
		goto f
	}
	A = *I(p.Add(a, v(u(c))+44))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 88, 4)))
	D = base.I32_div_u_s(d, C)
	e = D
f:
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 664, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 1
	K = Fn13022(m, l0+44, H, E, j, 11, j, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		g = 1
		goto b
	}
	N = 31
	*B(p.Add(a, v(u(l0))+104)) = b(N)
	k = *I(p.Add(a, v(u(l0))+44))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4)))
	l = 4
	if u(l) < u(e) {
		goto g
	}
	n = l
h:
	f = O * n
	*I(p.Add(a, v(u(l0))+80)) = f
	if 65535 < u(f) {
		goto i
	}
	P = 15
	*B(p.Add(a, v(u(l0))+98)) = b(P)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = k
	g = 0
b:
	return g
a:
	return 0
d:
	d = 22
	goto e
g:
	n = e
	goto h
i:
	if !(16777215 < u(f)) {
		Q = 250
		*B(p.Add(a, v(u(l0))+98)) = b(Q)
		goto c
	}
	R = 251
	*B(p.Add(a, v(u(l0))+98)) = b(R)
	goto c
}
func Fn18308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, n, e, o, q, r, s, t, w, c, x, f, y i
	var g, z, A, C, D, E, F, G, H, h i
	var K j
	_, _, _ = s, x, A
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	l = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, d, n, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q != 0 {
		h = 0
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
	s = Fn12400(m, b, r+1352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(b)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	x = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	f = b
d:
	y = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto e
	}
	g = c
f:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	A = Fn28756(m, l1, f, g, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	G = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(b)))
	Fn9058(m, H)
	a = m.M
g:
	h = l1
b:
	m.G0 = b + 16
	return h
a:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, u(b)))
	Fn9058(m, F)
	a = m.M
h:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
c:
	f = w
	goto d
e:
	g = y
	goto f
}
func Fn18310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, n, e, o, q, r, s, t, w, c, x, f, y i
	var g, z, A, C, D, E, F, G, H, h i
	var K j
	_, _, _ = s, x, A
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	l = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, d, n, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q != 0 {
		h = 0
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
	s = Fn12400(m, b, r+1464)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(b)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	x = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	f = b
d:
	y = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto e
	}
	g = c
f:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	A = Fn28756(m, l1, f, g, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	G = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(b)))
	Fn9058(m, H)
	a = m.M
g:
	h = l1
b:
	m.G0 = b + 16
	return h
a:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, u(b)))
	Fn9058(m, F)
	a = m.M
h:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
c:
	f = w
	goto d
e:
	g = y
	goto f
}
func Fn18451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_, _ = n, r
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn9646(m, c+4, 277940)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	n = Fn9782(m, d+8, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = Fn28845(m, l1, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn18954(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, c, h, o, b, q, j, r, k, s, t, w, x, y, z, A i
	var B, C i
	var e, E, f, F, l, G, g d
	n = m.G0
	c = n - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	b = Fn18955(m, h, h+o*56, l1, c+15, c+14)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+76))
	r = *I(p.Add(a, v(u(l0))+80))
	if b != j+r*56 {
		goto c
	}
	g = d(0)
b:
	m.G0 = c + 16
	return g
c:
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	if b == j {
		f = e
		goto d
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	f = base.F64_sub(e, E)
d:
	F = *D(p.Add(a, v(u(l0))+16))
	l = base.F64_sub(base.F64_sub(d(1), F), e)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, k, s, t, w, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if -1 < A {
		goto e
	}
	g = base.F64_add(f, l)
	goto b
a:
	return d(0)
e:
	G = Fn19036(m, b, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = base.F64_add(base.F64_mul(base.F64_sub(d(1), G), f), l)
	goto b
}
func Fn18969(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, B, k, l, b i
	var n, o, s, t, C j
	var w, x, E, y, q, F, z, A d
	_ = B
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = e
		g = c
		for {
			h = i(u(f) >> 1)
			r = g + h<<5
			o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			B = base.B2i32(v(n) < v(o))
			if v(n) < v(o) {
				k = g
			} else {
				k = r + 32
			}
			if v(n) < v(o) {
				l = h
			} else {
				l = f + (h ^ -1)
			}
			if l != 0 {
				f = l
				g = k
				continue
			}
			break
			break
		}
		b = k
	}
	if b != c+e<<5 {
		if b != c {
			x = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			E = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
			y = x
			q = base.F64_sub(x, E)
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			y = w
			q = w
		}
		F = *D(p.Add(a, v(u(l0))+16))
		z = base.F64_sub(base.F64_sub(d(1), F), y)
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		if v(t) <= v(s) {
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			A = base.F64_convert_i64_u(C)
			return base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(A, base.F64_convert_i64_u(s)), base.F64_add(base.F64_sub(A, base.F64_convert_i64_u(t)), d(1))), q), z)
		}
		return base.F64_add(q, z)
	}
	return d(0)
}
func Fn18983(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, B, k, l, b i
	var n, o, s, t, C j
	var w, x, E, y, q, F, z, A d
	_ = B
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = e
		g = c
		for {
			h = i(u(f) >> 1)
			r = g + h<<5
			o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			B = base.B2i32(n < o)
			if n < o {
				k = g
			} else {
				k = r + 32
			}
			if n < o {
				l = h
			} else {
				l = f + (h ^ -1)
			}
			if l != 0 {
				f = l
				g = k
				continue
			}
			break
			break
		}
		b = k
	}
	if b != c+e<<5 {
		if b != c {
			x = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			E = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
			y = x
			q = base.F64_sub(x, E)
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			y = w
			q = w
		}
		F = *D(p.Add(a, v(u(l0))+16))
		z = base.F64_sub(base.F64_sub(d(1), F), y)
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		if t <= s {
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			A = base.F64_convert_i64_s(C)
			return base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(A, base.F64_convert_i64_s(s)), base.F64_add(base.F64_sub(A, base.F64_convert_i64_s(t)), d(1))), q), z)
		}
		return base.F64_add(q, z)
	}
	return d(0)
}
func Fn19012(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aw, Y, k, ax, Z, E, F, aa, G, H, ab, ay, J, K, L, b i
	var ac, az, ad, ae, aA, s, t, aB, aC, aD, af, ag, ah, l, n, ai i
	var aj, N, aE, f, aF, w, c, O, P, aG, g, aH, x, Q, e, R i
	var h, ak, aI, S, j, al, aJ, y, T, aK, am, an, o, ao, q, ap i
	var z, A, C, r, aL, aq, ar, aM, U, as, aN, at, au, aO i
	var V, aP, W, aQ, av, aR, X d
	aw = m.G0
	Y = aw - 16
	m.G0 = Y
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Z = k + ax<<7
	if Z == k {
		b = k
		goto h
	}
	E = k
	F = (Z - k) >> 7
i:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	G = i(u(F) >> 1)
	H = E + G<<7
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 68, 1))))
	if aa != ab {
		goto j
	}
	ay = Fn52037(m, l1, H+56, 0)
	a = m.M
	J = i(u(ay) >> 31)
k:
	if J != 0 {
		goto l
	}
	K = H + 128
m:
	if J != 0 {
		goto n
	}
	L = F + (G ^ -1)
o:
	if L != 0 {
		E = K
		F = L
		goto i
	}
	b = K
h:
	ac = *I(p.Add(a, v(u(l0))+76))
	az = *I(p.Add(a, v(u(l0))+80))
	if b != ac+az<<7 {
		goto p
	}
	X = d(0)
b:
	m.G0 = Y + 16
	return X
p:
	V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	if b == ac {
		W = V
		goto q
	}
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	W = base.F64_sub(V, aP)
q:
	aQ = *D(p.Add(a, v(u(l0))+16))
	av = base.F64_sub(base.F64_sub(d(1), aQ), V)
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	ae = i(*B(p.Add(a, v(u(b))+12)))
	if ad != ae {
		goto r
	}
	aA = *I(p.Add(a, v(u(b))+4))
	s = 8
	t = 9
	aB = base.I32_div_s(aA+s, t)
	aC = *I(p.Add(a, v(u(l1))+4))
	aD = base.I32_div_s(aC+s, t)
	af = *I(p.Add(a, u(b)))
	ag = base.I32_div_s(af+s, t)
	ah = 2
	l = *I(p.Add(a, v(u(b))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ai = *I(p.Add(a, u(l1)))
	aj = base.I32_div_s(ai+s, t)
	N = n + aj<<(uint(ah)%32)
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aE != 0 {
		c = n
		O = aj
		goto s
	}
	if ai < 1 {
		w = n
		goto c
	}
	f = n + 4
t:
	if u(N) <= u(f) {
		w = f
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aF == 0 {
		f = f + 4
		goto t
	}
	w = f
c:
	c = w
	O = (N - w) >> 2
s:
	P = l + ag<<(uint(ah)%32)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aG != 0 {
		Q = ag
		e = l
		goto u
	}
	if af < 1 {
		x = l
		goto d
	}
	g = l + 4
v:
	if u(P) <= u(g) {
		x = g
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aH == 0 {
		g = g + 4
		goto v
	}
	x = g
d:
	Q = (P - x) >> 2
	e = x
u:
	if Q <= O {
		goto w
	}
	U = 1
e:
	as = U
x:
	aN = i(*B(p.Add(a, v(u(l1))+12)))
	if aN == as {
		goto y
	}
	at = -1
z:
	au = at
A:
	if au < 0 {
		goto f
	}
B:
	aR = Fn19047(m, b, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	X = base.F64_add(base.F64_mul(base.F64_sub(d(1), aR), W), av)
	goto b
j:
	J = base.B2i32(u(ab) < u(aa))
	goto k
l:
	K = E
	goto m
n:
	L = G
	goto o
f:
	X = base.F64_add(W, av)
	goto b
r:
	if u(ad) <= u(ae) {
		goto B
	}
	goto f
w:
	if Q != O {
		goto g
	}
	R = aD<<2 + -4
D:
	h = N + R
	ak = base.B2i32(u(h) < u(c))
	if u(h) < u(c) {
		goto E
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aI == 0 {
		R = R + -4
		goto D
	}
E:
	S = aB<<2 + -4
F:
	j = P + S
	al = base.B2i32(u(j) < u(e))
	if u(j) < u(e) {
		goto G
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aJ == 0 {
		S = S + -4
		goto F
	}
G:
	if u(c) <= u(h) {
		goto H
	}
	z = c
	A = e
	C = ak
	r = al
a:
	if C != 0 {
		goto I
	}
	if r != 0 {
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aq = z
	ar = aL
J:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	U = base.B2i32(aM < ar)
	goto e
g:
	as = 0
	goto x
I:
	if r != 0 {
		goto K
	}
	U = 1
	goto e
H:
	if u(j) < u(e) {
		z = c
		A = e
		C = ak
		r = al
		goto a
	}
	y = c
	T = e
L:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aK != am {
		aq = y
		ar = am
		goto J
	}
	an = 4
	o = T + an
	ao = base.B2i32(u(j) < u(o))
	q = y + an
	ap = base.B2i32(u(h) < u(q))
	if u(h) < u(q) {
		z = q
		A = o
		C = ap
		r = ao
		goto a
	}
	if u(o) <= u(j) {
		y = q
		T = o
		goto L
	}
	z = q
	A = o
	C = ap
	r = ao
	goto a
K:
	au = 0
	goto A
y:
	at = 1
	goto z
C:
	return d(0)
}
func Fn19051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, x, k, y, z, l, n, o, A, q, e, f, g i
	var r, B, s i
	var C, t, D, w, E j
	h = 64
	b = base.I32_div_s(l1, h)
	c = l1 - b<<6
	d = base.I32_div_s(l2, h)
	if b != d {
		if c == 0 {
			n = l1
		} else {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			l = z + b<<3 + 8
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			w = -1
			*J(p.Add(a, u(l))) = D & (w<<(uint(base.I64_extend_i32_u(c))%64) ^ w)
			n = l1 - c + 64
		}
		o = l2 - d<<6
		if o == 0 {
			e = d
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			q = A + d<<3 + 8
			E = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			*J(p.Add(a, u(q))) = E & (j(-1) << (uint(base.I64_extend_i32_u(o)) % 64))
			e = l2 >> 6
		}
		f = base.I32_div_s(n, i(64))
		if e <= f {
		} else {
			g = f<<3 + 8
			r = e - f
			for {
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
				*J(p.Add(a, base.MemoryEA(m, v(u(B+g)), 0, 8))) = 0
				s = r + -1
				if s != 0 {
					g = g + 8
					r = s
					continue
				}
				break
				break
			}
		}
		return
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = x + b<<3 + 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	y = base.I32_rem_s(l2, i(64))
	t = -1
	*J(p.Add(a, u(k))) = C & (j(1)<<(uint(base.I64_extend_i32_u(y))%64) + t<<(uint(base.I64_extend_i32_u(c))%64) ^ t)
	return
}
func Fn19126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, e, J, K, o, q, L, f, N, O, P i
	var Q, k, R, S, T, U, V, r, W, X, Y, Z, aa, ab, s, ac i
	var ad, ae, t, b, w, af, x, y, ag, ah, z, A, g, h, ai, aj i
	var l, c, ak, al, am, j, n, an, ao, C i
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 1 {
		k = d
		goto e
	}
	e = d
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	o = 2
	q = *I(p.Add(a, v(u(e))+36))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(J+K<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(L+q&255<<(uint(o)%32))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 1 {
		e = f
		goto f
	}
	k = f
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if u(T+-2) < 3 {
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+120))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 568, 4)))
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 672, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 2 {
		goto b
	}
	s = 0
	ac = *I(p.Add(a, v(u(l0))+120))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = m.G0
	t = 32
	b = ae - t
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = ad + t
	Fn13902(m, b+12, b+28)
	a = m.M
	w = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if w == x {
		n = s
		goto c
	}
	y = *I(p.Add(a, v(u(b))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = ag + ah<<2
	A = *I(p.Add(a, v(u(b))+24))
	g = w
	h = 0
g:
	if h == 0 {
		goto h
	}
	n = 0
c:
	m.G0 = b + 32
	if n != 0 {
		C = s
		goto i
	}
b:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an<<5+l2<<2)), 9752176, 4)))
	*I(p.Add(a, v(u(l0))+184)) = ao
	C = l0
i:
	return C
a:
	return 0
j:
	n = l
	goto c
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(g)>>6)&67108860)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+g&255<<2)), 0, 4)))
	if h != 0 {
		goto k
	}
	l = aj
l:
	c = g + 1
m:
	if A != c {
		goto n
	}
	j = A
o:
	*I(p.Add(a, v(u(b))+16)) = j
	if j != x {
		g = j
		h = l
		goto g
	}
	goto j
k:
	l = h
	goto l
d:
	j = c + 0
	goto o
n:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(c)>>6)&67108860)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+c&255<<2)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 109, 1))))
	if am != 0 {
		c = c + 1
		goto m
	}
	goto d
	goto d
}
func Fn19336(m *base.Module, l0 int32) {
	a := m.M
	var c, l, b, n, d, e, f, o, q, r, s, g, t, w, x, y i
	var z, A, C, D, E, F, h i
	var G, k j
	c = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1252, 4)))
	d = *I(p.Add(a, v(u(l0))+1244))
	if d < c {
		goto d
	}
	e = d
e:
	if e != 0 {
		goto f
	}
	f = *I(p.Add(a, v(u(l0))+1200))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if o == 0 {
		g = c
		goto g
	}
	q = *I(p.Add(a, u(f)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = s
g:
	*I(p.Add(a, v(u(l0))+8)) = 4
	*I(p.Add(a, v(u(l0))+32)) = g
b:
	m.G0 = b + 32
	return
f:
	t = *I(p.Add(a, v(u(l0))+4))
	G = *J(p.Add(a, v(u(l0))+368))
	w = Fn19337(m, t, l0+1240, G, l0+1456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1484, 4)))
	if 1 < u(y+-1) {
		goto i
	}
	*I(p.Add(a, v(u(l0))+8)) = 4
	*I(p.Add(a, v(u(l0))+32)) = 0
	goto b
d:
	e = n
	goto e
h:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1456, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	Fn18660(m, b+24, l0+752, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if F != 0 {
		goto j
	}
	h = 0
k:
	*I(p.Add(a, v(u(l0))+32)) = h
	*I(p.Add(a, v(u(l0))+8)) = 4
	goto b
c:
	return
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch z {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	goto b
m:
	C = i(*B(p.Add(a, v(u(l0))+1493)))
	if C != 1 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto a
n:
	A = *I(p.Add(a, v(u(l0))+1484))
	if A != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto a
l:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto a
p:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto a
o:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto a
j:
	h = E
	goto k
}
func Fn19427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10122132
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9858840
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10013332
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10018020
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9906080
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9906860
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9858068
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9863504
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9874484
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10867312
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, g, h, k, r, s, e, t, c, w, x, y, l, f i
	var n j
	o = m.G0
	d = o - 32
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	h = *I(p.Add(a, v(u(l3))+24))
	if g == h {
		goto a
	}
	if u(g-h) < 3 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	k = 0
	Fn52178(m, 1582, k, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = k
c:
	m.G0 = d + 32
	return f
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = n
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(x)
		y = 5
		*B(p.Add(a, v(u(c))+98)) = b(y)
		*I(p.Add(a, v(u(c))+80)) = 23
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
		*I(p.Add(a, v(u(c))+172)) = l
		*I(p.Add(a, v(u(c))+168)) = 15060140
		*J(p.Add(a, v(u(c))+160)) = 0
		*I(p.Add(a, u(c))) = 10875968
		f = e
		goto c
	}
b:
	return 0
}
func Fn19914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10872084
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10872864
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10873644
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, h i
	var f, K, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = K * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10084204
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn20232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, d, w, c, x, y, e, z, A i
	var f, C, D, E, g, F, G, h, H, J, j i
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = Fn20222(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
c:
	s = *I(p.Add(a, v(u(l0))+44))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if t != 1 {
		goto d
	}
	d = 0
	*I(p.Add(a, v(u(l0))+212)) = d
	*B(p.Add(a, v(u(l0))+216)) = b(d)
	w = *I(p.Add(a, v(u(l0))+200))
	Fn9058(m, w)
	a = m.M
d:
	c = 0
	*B(p.Add(a, v(u(l0))+216)) = b(c)
	*I(p.Add(a, v(u(l0))+212)) = c
	*I(p.Add(a, v(u(l0))+204)) = c
	*I(p.Add(a, v(u(l0))+200)) = 9359917
	*I(p.Add(a, v(u(l0))+208)) = s
	x = *I(p.Add(a, v(u(l0))+172))
	if x == c {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	f = m.T0[A].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	D = Fn20233(m, f, l0+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+172))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	h = m.T0[G].(func(*base.Module, i, i) i)(m, g, l0+200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		j = h
		goto e
	}
b:
	J = 1
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	j = 0
e:
	return j
a:
	return 0
}
func Fn20670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, k, l, n, o, q, r, e, s, t, w, f, x, y i
	var g, z i
	var A j
	h = m.G0
	c = h - 64
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 32
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 29
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	Fn25514(m, l1, l, c+12, 57)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, v(u(c))+16))
	e = 1
	Fn20661(m, o, 418209, q, r, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(c))+28)))
	if y != 1 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
a:
	m.G0 = c + 64
	return l0
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if w != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	x = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, x)
	a = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn20987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_, _ = l, q
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f != 1 {
		goto b
	}
	b = Fn9646(m, c+4, 124813)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, 834236)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
e:
	q = Fn28845(m, l1, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto b
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
f:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn21383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21386(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, 57545)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, b, k, c, l, n, e, f, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, d+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn52206(m, 20, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9823728
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	f = l2 + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = o
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
	*J(p.Add(a, u(l2))) = 0
	*I(p.Add(a, u(f))) = e
c:
	q = Fn28845(m, h, b, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return q
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn21848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, o, f, q, r, s, g, h, t, w, x, d, y, k i
	var z, A, C, D, E, F, G, H, K, l, L, N, O, e i
	var P j
	_ = C
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	f = l0 + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if q == 0 {
		goto d
	}
	r = Fn21560(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	m.G0 = b + 16
	return e
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == g {
		d = c
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		d = c
		goto c
	}
	Fn20658(m, b, l1, 1, 0, 128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	d = x
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	k = m.T0[y].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	E = i(*B(p.Add(a, u(b))))
	if E&1 == 0 {
		e = k
		goto b
	}
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	H = i(*B(p.Add(a, v(u(b))+2)))
	K = i(*B(p.Add(a, v(u(b))+1)))
	if K != 0 {
		goto f
	}
	l = 2
g:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 10214465, 1))))
	Fn20663(m, F, G, H, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	e = k
	goto b
a:
	return 0
e:
	A = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn10058(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 3
	goto g
}
func Fn22085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, f, n, o, C, D, E, F, G, e, H, J, q, K, L i
	var h, j, g, r, l, N, s, O, t, w, P, x, Q, R, S, T i
	var U, y, z, c i
	A = m.G0
	d = A - 16
	m.G0 = d
	f = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1040, 1))) = b(f)
	C = Fn16390(m, n, 20000, d+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		c = f
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	F = Fn10068(m, E, l1, l0+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		c = f
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4))) = 2
	H = i(*B(p.Add(a, v(u(l0))+20)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(o))+1040)))
	if J != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1756, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	h = 1486
	j = 0
	g = -40
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	if h < l {
		goto c
	}
	if r+l <= h {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	s = 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+(h-l)<<(uint(s)%32)+j<<(uint(s)%32))), 0, 4)))
	w = O
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	Fn24162(m, q, l0+24, 202486, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = f
a:
	m.G0 = d + 16
	return c
b:
	return 0
d:
	x = 1
	Q = *I(p.Add(a, v(u(l0))+24))
	R = *I(p.Add(a, v(u(l0))+40))
	S = *I(p.Add(a, v(u(l0))+28))
	T = Fn22144(m, e, Q, R, S, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		c = x
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if y != 0 {
		goto g
	}
	c = 0
	goto a
h:
	w = 433701
	goto f
c:
	t = g + 4
	if t != 0 {
		j = r + j
		g = t
		goto e
	}
	goto h
g:
	z = 0
	*B(p.Add(a, v(u(e))+299)) = b(z)
	*I(p.Add(a, v(u(e))+264)) = y
	c = z
	goto a
}
func Fn22234(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, o, q, r, g j
	var s, h, c, t, f, w, x, e, y, z, A, C i
	_ = y
	d = 0
	s = m.G0
	h = 16
	c = s - h
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	t = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	if f != 0 {
		w = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(w)
		l = *J(p.Add(a, v(u(f))+v(k[5])))
		n = *J(p.Add(a, v(u(f))+v(k[6])))
		g = l*1000000 + n
	} else {
		x = m.G0
		e = x - 16
		m.G0 = e
		if c == 0 {
		} else {
			y = Fn9092(m, 0, e)
			a = m.M
			o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
			z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			A = base.I32_div_s(z, i(1000))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(A)
		}
		m.G0 = e + 16
		q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		g = q*1000000 + r
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(C)
	*J(p.Add(a, v(u(l0))+24)) = g
	m.G0 = c + 16
	return l0
}
func Fn22613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, k, l, n, o, q, r, s, t, w, x i
	var y, d, f, z, A, g j
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	*J(p.Add(a, v(u(l0))+8)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	Fn22614(m, l0+4, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(n)
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 8)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = d
	*D(p.Add(a, v(u(l0))+24)) = base.F64_convert_i64_u(y)
	f = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	if u(l2) < 64 {
		g = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn19048(m, c+8, s, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	A = *J(p.Add(a, v(u(c))+8))
	g = A
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = g
	base.MemoryFill(m, l0+72, i(0), i(40))
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn22817(m *base.Module, l0 int32) {
	a := m.M
	var o, b, e, g, q, r, h, s, j, c, t, k, f, w, x, l i
	var y, n, d, z, A i
	_, _ = q, w
	o = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o+544)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1160, 4)))
	if e == 0 {
		if b == 0 {
		} else {
			k = *I(p.Add(a, v(u(l0))+1032))
			f = *I(p.Add(a, v(u(l0))+1036))
			w = 2200
			x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4)))))
			l = x & -4
			y = l | 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4))), u(y))
			n = 1024
			if u(f) < u(n) {
				d = f
			} else {
				d = n
			}
			if k == 0 {
			} else {
				if f == 0 {
				} else {
					if d == 0 {
					} else {
						base.MemoryCopy(m, b+2212, k, d)
					}
				}
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 3236, 4))) = d
			z = l + 6
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4))), u(z))
		}
	} else {
		if b == 0 {
		} else {
			g = *I(p.Add(a, v(u(l0))+1156))
			q = 2200
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4)))))
			h = r & -4
			s = h | 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4))), u(s))
			j = 1024
			if u(e) < u(j) {
				c = e
			} else {
				c = j
			}
			if g == 0 {
			} else {
				if c == 0 {
				} else {
					base.MemoryCopy(m, b+2212, g, c)
				}
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 3236, 4))) = c
			t = h + 6
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4))), u(t))
		}
	}
	A = 1
	base.AtomicStore32_8(m, l0, i(1060), A)
	return
}
func Fn22818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, h, c, k, l, n, o, q, r, s, d, e, t, w, x, y i
	var z, g, A, C i
	var D j
	f = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+8)) = f
	if l4 == 0 {
		d = l1
		e = l2
		goto a
	}
	if l3 == l4 {
		d = l1
		e = l2
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	n = Fn9471(m, k, l)
	a = m.M
	if l4 == 15060140 {
		d = l1
		e = l2
		goto a
	}
	if l3 == 15060140 {
		d = l1
		e = l2
		goto a
	}
	if n == 0 {
		d = l1
		e = l2
		goto a
	}
	o = Fn28755(m, c+12, l1, l2, l3, l4, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		g = 0
		goto c
	}
	r = *I(p.Add(a, v(u(c))+16))
	s = *I(p.Add(a, v(u(c))+12))
	d = s
	e = r
a:
	t = Fn52155(m, l0, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = t
c:
	A = i(*B(p.Add(a, v(u(c))+28)))
	if A != 1 {
		goto d
	}
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
d:
	m.G0 = c + 32
	return g
b:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if y != 1 {
		goto e
	}
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
e:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn23257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, e, n, f, o, q, r, s, t, w, g, x, y, z i
	var h, A, C, k, D i
	var E j
	l = m.G0
	c = l - 1056
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = 1024
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 32
	Fn25506(m, l1, l0, c+12, 25)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if r != 1 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, v(u(c))+16))
	g = 1
	Fn20661(m, s, 21721, t, w, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	C = i(*B(p.Add(a, v(u(c))+28)))
	if C != 1 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
a:
	m.G0 = c + 1056
	return
b:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if z != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
d:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return
}
func Fn23430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l i
	var c j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = b
	*I(p.Add(a, v(u(l0))+12)) = l2
	c = 0
	*J(p.Add(a, v(u(l0))+4)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = c
	*I(p.Add(a, v(u(l0))+76)) = b
	*J(p.Add(a, v(u(l0))+68)) = c
	*I(p.Add(a, v(u(l0))+60)) = b
	*J(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+44)) = b
	*J(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = l3
	*I(p.Add(a, v(u(l0))+136)) = b
	*I(p.Add(a, v(u(l0))+108)) = b
	*I(p.Add(a, v(u(l0))+92)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+80)) = d
	*I(p.Add(a, v(u(l0))+64)) = d
	*I(p.Add(a, v(u(l0))+48)) = d
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+124)) = d
	*I(p.Add(a, v(u(l0))+96)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*J(p.Add(a, v(u(l0))+128)) = c
	*J(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, u(l0))) = e + 1
	*I(p.Add(a, v(u(l0))+120)) = b
	*I(p.Add(a, v(u(l0))+112)) = 14814388
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	h = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(l0))+20)) = g + h
	k = *I(p.Add(a, v(u(l2))+4))
	l = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l0))+16)) = k + l
	return l0
}
func Fn23548(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, d, n, e, o, c, q, r, s, f, t, g, w, h i
	var x, y i
	var z, A, B, C j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l != 0 {
		goto b
	}
	d = Fn9012(m, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 43
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn23550(m, d, e, e, b+8, o, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10279472
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = A&-497 | 32
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(c))+4)) = l0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if s != 0 {
		goto d
	}
	f = Fn9012(m, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 507
	g = 0
	w = *I(p.Add(a, v(u(l0))+24))
	h = Fn23535(m, f, g, g, b+8, w, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l0
d:
	C = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = C | 8
	m.G0 = b + 16
	return
a:
	return
c:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
e:
	y = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, f, 32)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn23891(m *base.Module) int32 {
	a := m.M
	var A, B, h, b, C, f, l, n, D, E, c, o, q, r, s, t i
	var F, G, e, w, x, H, y, K, z, L, N, O, P, Q i
	var g, R, S, T, d, U, V, W, X, Y, Z, aa j
	_ = H
	A = 0
	B = m.G0
	h = 16
	b = B - h
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, 0, 17903216, 4))) = A
	C = m.G0
	f = C - 32
	l = f + h
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = g
	n = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = g
	R = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, base.MemoryEA(m, 17903192, 0, 8))) = R
	S = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, 17903200, 0, 8))) = S
	T = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, 17903208, 0, 8))) = T
	D = 0
	*I(p.Add(a, k[7])) = D
	E = m.G0
	c = E - 48
	o = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	t = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	U = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, 17902524, 0, 8))) = U
	V = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, 17902532, 0, 8))) = V
	W = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, 17902540, 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, 17902548, 0, 8))) = X
	Y = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, 17902556, 0, 8))) = Y
	Z = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, 17902564, 0, 8))) = Z
	F = 0
	*I(p.Add(a, k[8])) = 17903176
	*I(p.Add(a, k[9])) = 17902584
	G = *I(p.Add(a, k[10]))
	if G == F {
		goto b
	}
	e = 18362016
	w = 0
c:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = x
	H = Fn9545(m, e, x)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = 0
	y = w + 1
	K = *I(p.Add(a, k[10]))
	if u(y) < u(K) {
		e = e + 56
		w = y
		goto c
	}
b:
	z = Fn9012(m, 28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = N
	O = Fn23892(m, z, 10, b+15, b+14, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	*I(p.Add(a, k[12])) = O
	m.G0 = b + 16
	return 0
a:
	return 0
d:
	Q = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, z, 28)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn23916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, c, q, r, G, f, d, s, t, w, H, h, g, x, J i
	var K, j, k, l, y, z, A, C, D, n, E, o i
	F = m.G0
	e = F - 400
	m.G0 = e
	c = 0
d:
	q = e + c
	if c == 192 {
		goto e
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	if r != 0 {
		c = c + 1
		goto d
	}
f:
	f = 0
	d = c + 2
g:
	s = e + d
	if f == 192 {
		goto h
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+-1)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		f = f + w
		d = d + w
		goto g
	}
i:
	h = 0
	if l0 == h {
		o = h
		goto a
	}
	g = l0
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 192, 4)))
	if J != d {
		goto b
	}
	K = *I(p.Add(a, v(u(x))+188))
	j = 0
	if d == j {
		n = j
		goto c
	}
	k = K
	l = e
	y = d
k:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if z != A {
		goto l
	}
	C = 1
	D = y + -1
	if D != 0 {
		k = k + C
		l = l + C
		y = D
		goto k
	}
	n = j
c:
	if n != 0 {
		goto b
	}
	o = g
a:
	m.G0 = e + 400
	return o
e:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(G)
	goto f
h:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+-1)), 0, 1))) = b(H)
	goto i
m:
	o = h
	goto a
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if E != 0 {
		g = E
		goto j
	}
	goto m
l:
	n = z - A
	goto c
}
func Fn24519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, g, y, z, A, C, D, E, F, c, G, K, f, L, n i
	var N, k, O, o, P, q, Q, r, s, R, l i
	var e, t, w j
	x = m.G0
	d = x - 16
	m.G0 = d
	g = 1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if y != g {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 287002
	*I(p.Add(a, u(d))) = 917527
	Fn52178(m, 1221, 0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = g
b:
	m.G0 = d + 16
	return l
c:
	A = *I(p.Add(a, v(u(l1))+4))
	C = Fn16390(m, A, 20000, d+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		l = g
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	c = Fn9693(m, 160, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	f = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	L = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(c))+44)) = n
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	N = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(N)
	*H(p.Add(a, v(u(c))+96)) = h(f)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	O = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if O&4096 != 0 {
		goto e
	}
	o = 3
f:
	*I(p.Add(a, v(u(c))+52)) = o
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = t
	P = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = Q
	*I(p.Add(a, v(u(q))+8)) = c
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	s = 0
	*I(p.Add(a, v(u(c))+128)) = s
	*I(p.Add(a, v(u(c))+112)) = s
	*B(p.Add(a, v(u(c))+104)) = b(K)
	R = 12
	*B(p.Add(a, v(u(c))+98)) = b(R)
	*I(p.Add(a, u(c))) = 9804160
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = w
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	l = base.B2i32(c == 0)
	goto b
a:
	return 0
e:
	o = k
	goto f
}
func Fn25068(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, e, l, f, n, o, g, q, r, s, t, w, x, b i
	var y, z, A, C, D, E, F, G, H, J, K i
	var L j
	_, _, _ = o, z, K
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6088, 4)))
	if d == 0 {
		goto c
	}
	e = 17704344
	l = i(*B(p.Add(a, base.MemoryEA(m, 17704344, 0, 1))))
	if l&15 != 0 {
		goto d
	}
	f = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if n == f {
		goto e
	}
d:
	o = Fn9547(m, e, 0)
	a = m.M
e:
	g = *I(p.Add(a, v(u(l0))+v(k[13])))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, v(u(g))+20)) = q + -1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704432, 1))))
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4)))
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, v(u(d))+16))
	b = Fn9782(m, c+4, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn25067(m, t, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < G {
		goto a
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
a:
	K = Fn9550(m, 17704344)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[13]))) = 0
c:
	m.G0 = c + 16
	return
f:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn25111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, x, c, y, g, z, A, d, C, D, e, h, k, b, E, F i
	var l, G, H, J, K, L, N, O, P, n, Q, R, o, q, S, T i
	var r, V, W, s, t, X, w i
	var Y j
	_, _ = P, T
	f = 0
	x = m.G0
	c = x - 3456
	m.G0 = c
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18379848), 4)))))
	if y == 1 {
		w = f
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if z != 3 {
		d = 0
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	d = A
d:
	C = *I(p.Add(a, v(u(l0))+1032))
	D = *I(p.Add(a, v(u(l0))+1036))
	e = 0
	if d == 1317 {
		goto e
	}
	h = d
f:
	if d == 1053 {
		goto g
	}
	k = h
h:
	b = Fn44047(m, c+8, l0, C, D, l2, e, 1, k, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = F + -12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+G)), 96, 4))) = l1
	H = *I(p.Add(a, u(l)))
	J = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+H)), 136, 4))) = J
	Fn43759(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn43648(m, 18376512, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	T = 11010312
	r = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, u(b))) = r
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+V)), 0, 4))) = W
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if s == 0 {
		goto i
	}
	Fn9058(m, s)
	a = m.M
i:
	*I(p.Add(a, u(b))) = 11011844
	t = *I(p.Add(a, v(u(b))+4))
	if t == 0 {
		goto j
	}
	X = i(*B(p.Add(a, v(u(b))+8)))
	if X != 1 {
		goto k
	}
	Fn9058(m, t)
	a = m.M
k:
	*I(p.Add(a, v(u(b))+4)) = 0
j:
	w = L
c:
	m.G0 = c + 3456
	return w
e:
	h = e
	goto f
g:
	k = e
	goto h
a:
	return 0
b:
	O = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = 11010312
	n = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+Q)), 0, 4))) = R
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if o == 0 {
		goto l
	}
	Fn9058(m, o)
	a = m.M
l:
	*I(p.Add(a, u(b))) = 11011844
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto m
	}
	S = i(*B(p.Add(a, v(u(b))+8)))
	if S != 1 {
		goto n
	}
	Fn9058(m, q)
	a = m.M
n:
	*I(p.Add(a, v(u(b))+4)) = 0
m:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn25407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, r, s, t, w, g, h, c, x, y, j, z, A, C, D i
	var k, E, F, G, l, H, J, K, L, n, d, e, N, o, b i
	f = 1
	q = Fn26700(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = f
		goto b
	}
	s = Fn26718(m, l1, l0+28, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = f
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if w != 1 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+64))
	h = *I(p.Add(a, v(u(l0))+68))
	if g == h {
		goto c
	}
	c = g
e:
	x = *I(p.Add(a, v(u(l0))+60))
	y = *I(p.Add(a, v(u(l0))+80))
	j = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<(uint(j)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+c&255<<(uint(j)%32))), 0, 4)))
	C = Fn26718(m, l1, A, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		b = 1
		goto b
	}
	k = c + 1
	if h != k {
		c = k
		goto e
	}
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if E != 2 {
		goto d
	}
	F = Fn26718(m, l1, l0+104, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	return 1
b:
	return b
a:
	return 0
d:
	K = *I(p.Add(a, v(u(l0))+16))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 64, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	if n != 0 {
		goto g
	}
	return 0
f:
	l = 1
	H = Fn26718(m, l1, l0+136, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		b = l
		goto b
	}
	goto d
g:
	d = n
h:
	e = Fn26701(m, d, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if o != 0 {
		d = o
		goto h
	}
	b = e
	goto b
}
func Fn25433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e j
	var d, g, f, h i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = l3
	d = 0
	*I(p.Add(a, v(u(l0))+68)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*I(p.Add(a, v(u(l0))+60)) = d
	*J(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+48)) = 10757760
	*J(p.Add(a, v(u(l0))+40)) = c
	*B(p.Add(a, v(u(l0))+36)) = b(d)
	*I(p.Add(a, v(u(l0))+32)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	base.MemoryFill(m, l0+80, i(0), i(60))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))) = b(f)
	*J(p.Add(a, v(u(l0))+164)) = 0
	h = 1
	*B(p.Add(a, v(u(l0))+160)) = b(h)
	*I(p.Add(a, v(u(l0))+156)) = f
	*J(p.Add(a, v(u(l0))+148)) = 1
	*I(p.Add(a, v(u(l0))+144)) = 10757760
	base.MemoryFill(m, l0+176, i(0), i(60))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = e
	*I(p.Add(a, v(u(l0))+260)) = l4
	*J(p.Add(a, v(u(l0))+248)) = e
	*I(p.Add(a, v(u(l0))+244)) = l1
	*I(p.Add(a, u(l0))) = 10757124
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 8))) = e
	return l0
}
func Fn25487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, e, f, l, g, c, d, n, o, q i
	_ = n
	Fn25472(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 236, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 524, 4))) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = l2
	*I(p.Add(a, v(u(l2))+520)) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4)))
	e = k + 1
	*I(p.Add(a, v(u(l0))+1016)) = e
	*I(p.Add(a, v(u(l2))+372)) = e
	f = *I(p.Add(a, v(u(l1))+8))
	if f != 0 {
		goto b
	}
	g = 0
c:
	*I(p.Add(a, v(u(l2))+468)) = g
	c = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 532, 4))) = c
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4))) = l2 + 532
d:
	*I(p.Add(a, v(u(l0))+72)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 536, 4))) = l0 + 72
	d = 0
	*B(p.Add(a, v(u(l2))+288)) = b(d)
	*B(p.Add(a, v(u(l2))+280)) = b(d)
	*J(p.Add(a, v(u(l2))+268)) = 0
	*I(p.Add(a, v(u(l2))+256)) = d
	*I(p.Add(a, v(u(l2))+276)) = l2
	n = Fn20750(m, l0, l2+256)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, v(u(l0))+76)) = l2
		*I(p.Add(a, v(u(l0))+64)) = l1
		*I(p.Add(a, v(u(l0))+68)) = l2
		q = 1
		*B(p.Add(a, v(u(l2))+288)) = b(q)
		return
	}
a:
	return
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 468, 4)))
	g = l + 1
	goto c
}
func Fn25594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, h, o, q, j, c, d, C, k, r, s, D, E, f, F i
	var t, l, w, x, y, n, z, g i
	e = l2 + l3
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l2
	o = A
	q = l4
b:
	j = 0
	if u(e) <= u(h) {
		g = j
		goto a
	}
	c = h
	d = o
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+k)), 0, 1))))
	switch r + -7 {
	case 0:
		g = j
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if r == 2 {
		goto f
	}
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	t = 1
	n = c + t
	z = d + t
g:
	if u(n) < u(e) {
		c = n
		d = z
		goto c
	}
	g = j
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = g
	return
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	l = c + 2
	w = d + 1
	x = q + -1
	if x != 0 {
		h = l
		o = w
		q = x
		goto b
	}
	y = e - l
	if y == 0 {
		goto h
	}
	base.MemoryCopy(m, w, l, y)
h:
	g = l3 - l4
	goto a
e:
	s = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	f = m.T0[E].(func(*base.Module, i, i, i) i)(m, s, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	if f == 0 {
		goto j
	}
	base.MemoryCopy(m, d, c, f)
j:
	n = c + f
	z = d + f
	goto g
i:
	return
}
func Fn25676(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, h, w, f, g, n, k, o, q, c, x, y i
	var z, A, l, B, r, s, t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if d == 0 {
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+8))
	b = 0
c:
	h = e + b*136
	z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 8)))
	if z == 0 {
		k = b
		goto a
	}
	w = *I(p.Add(a, v(u(h))+4))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	f = e + 88
	g = 0
d:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if l&A == 0 {
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 8)))
	r = B | l
	*J(p.Add(a, u(f))) = r
	if u(b) <= u(g) {
		goto b
	}
	if r != l {
		goto e
	}
b:
	n = g + 1
	if d != n {
		f = f + 136
		g = n
		goto d
	}
	k = b
a:
	o = k + 1
	if u(o) < u(d) {
		b = o
		goto c
	}
	q = 136
	c = e + q
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+-132)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 8)))
	y = base.B2i32(s&t != 0)
	if s&t != 0 {
		goto g
	}
	if u(c) < u(e+d*q) {
		c = c + 136
		goto f
	}
g:
	return y
e:
	k = g + -1
	goto a
}
func Fn26141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, s, h, H, o, K, L, N, c, k, t, O, P, Q, w, l i
	var R, S, x, T, y, U, d, V, W, X, z, e, Y, Z, aa, A i
	var n, ab, ac, C, D, ad, f, ae, af, ag, E, g, q, ah, F, ai i
	var aj, ak, al, am i
	var r j
	G = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	if u(H-o) < 40 {
		goto d
	}
	*I(p.Add(a, v(u(h))+4)) = o + 40
	c = o
e:
	if c != 0 {
		goto f
	}
	return 1
d:
	K = Fn52150(m, h, 40)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto e
	}
	m.ExcPending = 0
	m.G0 = G
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
f:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = k
	*I(p.Add(a, v(u(c))+28)) = k
	*B(p.Add(a, v(u(c))+32)) = b(k)
	r = 0
	*J(p.Add(a, u(c))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = r
	t = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(k)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if O != 0 {
		e = l1
		goto a
	}
	P = i(*B(p.Add(a, v(u(l1))+76)))
	if P&1 != 0 {
		e = l1
		goto a
	}
	Q = i(*B(p.Add(a, v(u(l1))+88)))
	if Q&1 != 0 {
		e = l1
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if w == 0 {
		e = l1
		goto a
	}
	l = w
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	x = 2
	T = *I(p.Add(a, v(u(l))+8))
	y = T + -1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<(uint(x)%32)+i(u(y)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(U+y&255<<(uint(x)%32))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if V != 0 {
		e = d
		goto a
	}
	W = i(*B(p.Add(a, v(u(d))+76)))
	if W&1 != 0 {
		e = d
		goto a
	}
	X = i(*B(p.Add(a, v(u(d))+88)))
	if X&1 != 0 {
		e = d
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if z != 0 {
		l = z
		goto g
	}
	e = d
a:
	*I(p.Add(a, v(u(c))+12)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4)))
	if Y != 0 {
		g = l2
		goto b
	}
	Z = i(*B(p.Add(a, v(u(l2))+76)))
	if Z&1 != 0 {
		g = l2
		goto b
	}
	aa = i(*B(p.Add(a, v(u(l2))+88)))
	if aa&1 != 0 {
		g = l2
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 520, 4)))
	if A == 0 {
		g = l2
		goto b
	}
	n = A
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	C = 2
	D = *I(p.Add(a, v(u(n))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(C)%32)+i(u(D)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ad+D&255<<(uint(C)%32))), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	if ae != 0 {
		g = f
		goto b
	}
	af = i(*B(p.Add(a, v(u(f))+76)))
	if af&1 != 0 {
		g = f
		goto b
	}
	ag = i(*B(p.Add(a, v(u(f))+88)))
	if ag&1 != 0 {
		g = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	if E != 0 {
		n = E
		goto h
	}
	g = f
b:
	*I(p.Add(a, u(t))) = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+20)) = q
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 296, 4)))
	*I(p.Add(a, v(u(q))+296)) = c
	*I(p.Add(a, v(u(c))+4)) = ah
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1024, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 448, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(c))) = ak
	al = Fn20750(m, F, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	return al
}
func Fn26156(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, d, e, y, z, A, C, f, g, c, n, h, D, o i
	var E, q, r, F, G, j, s, H, t, J, l i
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 255 < u(d) {
		goto e
	}
	e = 0
	if d == e {
		l = e
		goto a
	}
	j = x
	s = d
f:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if H == 64 {
		goto g
	}
	t = s + -1
	if t == 0 {
		l = e
		goto a
	}
	j = j + 1
	s = t
	goto f
a:
	m.G0 = b + 32
	return l
b:
	l = 1
	goto a
e:
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1756, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	f = 1469
	g = 0
	c = -40
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[3]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	if f < h {
		goto c
	}
	if n+h <= f {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	o = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+(f-h)<<(uint(o)%32)+g<<(uint(o)%32))), 0, 4)))
	r = E
i:
	F = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 255
	*I(p.Add(a, v(u(b))+4)) = r
	*I(p.Add(a, u(b))) = F
	Fn52178(m, 1470, 0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	goto b
j:
	r = 433701
	goto i
c:
	q = c + 4
	if q != 0 {
		g = n + g
		c = q
		goto h
	}
	goto j
d:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 64
	Fn52179(m, 1105, 1473078, 0, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn26194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, f, g, s, h, t, w, x, d, n, y, z, o, c, e, A i
	var k, q, l i
	var C, D j
	_ = y
	r = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4))) = l2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	g = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, v(u(g))+4))
	if u(s-h) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(g))+4)) = h + 24
	d = h
d:
	n = 1
	if d == 0 {
		l = n
		goto b
	}
	y = Fn24176(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 204, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	*J(p.Add(a, v(u(d))+8)) = C
	D = *J(p.Add(a, v(u(o))+196))
	*J(p.Add(a, u(d))) = D
	c = 0
	e = Fn26118(m, f, l0, d, c, c, c, 3, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		l = n
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 1))) = b(k)
	*I(p.Add(a, v(u(f))+264)) = e
	*I(p.Add(a, v(u(f))+268)) = e
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1164, 1))) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1703, 1))) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 532, 1))) = b(k)
	*I(p.Add(a, v(u(e))+100)) = l1
	l = k
b:
	return l
c:
	t = Fn52150(m, g, 24)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = t
		goto d
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn26485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, k, d, l, z, A, n, C, D, E, o, q, F, ab, G i
	var ac, J, ad, K, L, N, O, P, Q, f, c, R, ae, j, af, S i
	var T, g, h, ag, r, U, ah, s, t, w, V, W, X, Y, Z, x i
	var aa, e i
	b = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = y + 654
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 648, 2))))
	l = d & -4
	if l == b {
		o = b
		goto h
	}
	z = b
	A = l
	n = k
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	D = base.I32_rotl((i(u(C*-862048943)>>17)|C*380141568)*461845907^z, i(13))*5 + -430675100
	E = A + -4
	if E != 0 {
		z = D
		A = E
		n = n + 4
		goto i
	}
	o = D
h:
	q = k + l
	F = 0
	switch d & 3 {
	default:
		L = o
	case 1:
		J = F
		goto b
	case 2:
		G = F
		goto c
	case 3:
		goto j
	}
k:
	N = L ^ d
	O = 16
	P = (i(u(N)>>(uint(O)%32)) ^ N) * -2048144789
	Q = (i(u(P)>>13) ^ P) * -1028477387
	f = i(u(Q)>>(uint(O)%32)) ^ Q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		e = b
		goto a
	}
	R = base.I32_popcnt(c)
	if 1 < u(R) {
		goto l
	}
	j = (c + -1) & f
d:
	af = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(af+j<<2)), 0, 4)))
	if S == 0 {
		e = b
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if T == 0 {
		e = b
		goto a
	}
	g = T
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == f {
		goto n
	}
	if 1 < u(R) {
		goto o
	}
	r = h & (c + -1)
e:
	if r != j {
		e = b
		goto a
	}
f:
	aa = *I(p.Add(a, u(g)))
	if aa != 0 {
		g = aa
		goto m
	}
	e = b
a:
	return e
b:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	K = J ^ ad
	L = (i(u(K*-862048943)>>17)|K*380141568)*461845907 ^ o
	goto k
c:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	J = ac<<8 | G
	goto b
j:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	G = ab << 16
	goto c
l:
	if u(f) < u(c) {
		j = f
		goto d
	}
	ae = base.I32_rem_u_s(f, c)
	j = ae
	goto d
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 648, 2))))
	if ah != d {
		goto f
	}
	s = 0
	if d == s {
		x = s
		goto g
	}
	t = U + 654
	w = k
	V = d
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if W != X {
		goto q
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		t = t + Y
		w = w + Y
		V = Z
		goto p
	}
	x = s
g:
	if x != 0 {
		goto f
	}
	e = g
	goto a
o:
	if u(h) < u(c) {
		r = h
		goto e
	}
	ag = base.I32_rem_u_s(h, c)
	r = ag
	goto e
q:
	x = W - X
	goto g
}
func Fn27275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, c, t, f, g, h, w, x, j, y, k, l, d, z, n, o i
	var A, q, r, C, D, E, F, e i
	s = m.G0
	c = s - 48
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if t&32 == 0 {
		n = l1
		o = l2
		goto d
	}
	f = l1
	g = 0
e:
	h = c + g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	j = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, c+44, f, l1+l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if j < 1 {
		d = h
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if 127 < u(k) {
		d = h
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(k)
	l = g + 1
	if l != 31 {
		f = f + j
		g = l
		goto e
	}
	d = c + 31
c:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(z)
	n = c
	o = d - c
d:
	A = Fn65674(m, n, o, l3, l4, l5)
	a = m.M
	if A != 0 {
		e = 1
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l4&4 == 0 {
		goto f
	}
	r = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if C != 0 {
		e = r
		goto a
	}
	D = base.I32_div_u_s(q, i(1000))
	*I(p.Add(a, v(u(l3))+24)) = D
	e = r
a:
	m.G0 = c + 48
	return e
b:
	return 0
f:
	E = Fn65690(m, l3, q, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = E
	goto a
}
func Fn27373(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, c, s, t, w, x, d, y, z, A, C, D, E, h, F, G i
	var H, J, l, e, K, n, f, o, g, L, N i
	var O j
	_, _ = s, N
	r = m.G0
	c = r - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	s = Fn9563(m, 17906928, 0)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn9782(m, c+8, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn27359(m, c+24, t, d, d, c+20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto d
	}
	G = *I(p.Add(a, u(d)))
	H = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
d:
	if h&1 == 0 {
		goto e
	}
	J = 1
	*B(p.Add(a, k[14])) = b(J)
e:
	l = 17906928
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	n = 0
	f = e & 2147483647
	if f == 1 {
		goto g
	}
	o = e + -1
h:
	if f == 2147483647 {
		goto i
	}
	g = o
j:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(e), base.Ui32(g)))
	if e != L {
		goto f
	}
	if g != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	if -1 < e {
		goto a
	}
k:
	N = Fn9368(m, l, f)
	a = m.M
a:
	m.G0 = c + 32
	return (h ^ -1) & 1
c:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto l
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
b:
	return 0
g:
	o = n
	goto h
i:
	g = n
	goto j
}
func Fn27448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, e, x, f, y, z, A, g, k, C, l, n, D, h i
	var o, d, q, E, F, G, H, J, r, K, s, L, N, O, P, j i
	t = m.G0
	c = t - 16
	m.G0 = c
	Fn28157(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(x-f) < 160 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = f + 160
	g = f
d:
	k = 1
	if g == 0 {
		j = k
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 280, 4)))
	n = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	h = *I(p.Add(a, u(l1)))
	o = 0
	d = Fn10646(m, g, n, l, n, o, o, D, 15060140)
	a = m.M
	if u(l) < 256 {
		goto e
	}
	q = 2
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = q
	*I(p.Add(a, u(d))) = 9770204
	if h == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 404, 4)))
	*I(p.Add(a, v(u(h))+404)) = E + 1
g:
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 336, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+12))
	r = Fn9693(m, 212, J, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		j = k
		goto b
	}
	s = Fn13131(m, r, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 105, 1))) = b(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	O = Fn12334(m, l2, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
b:
	m.G0 = c + 16
	return j
a:
	return 0
c:
	y = Fn52150(m, e, 160)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		g = y
		goto d
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = 1
	goto f
}
func Fn27642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, z, d, f, A, g, C, D, E, F, h, G, j i
	var H, J, l, K, n, L, o, N, O, P, Q, q, R, r, S, T i
	var e, s, t, V, c i
	_, _, _, _, _ = z, D, J, O, T
	w = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18367208, 4)))
	z = Fn9550(m, 17820852)
	a = m.M
	d = *I(p.Add(a, k[15]))
	if y != 1 {
		goto d
	}
	if d != 0 {
		goto e
	}
	f = 17820852
	A = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if A&15 != 0 {
		goto f
	}
	g = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if C == g {
		goto g
	}
f:
	D = Fn9547(m, f, 0)
	a = m.M
g:
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	*I(p.Add(a, u(b))) = s
	t = 0
	*I(p.Add(a, k[16])) = t
	Fn52178(m, 1571, t, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = 1
	goto a
d:
	if d != 0 {
		goto h
	}
	n = 17820852
	L = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if L&15 != 0 {
		goto i
	}
	o = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if N == o {
		goto j
	}
i:
	O = Fn9547(m, n, 0)
	a = m.M
j:
	c = 0
	goto a
e:
	E = Fn29128(m, d, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	h = 17820852
	G = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if G&15 != 0 {
		goto k
	}
	j = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(j), base.Ui32(i(10))))
	if H == j {
		goto l
	}
k:
	J = Fn9547(m, h, 0)
	a = m.M
l:
	l = 0
	if E == l {
		c = l
		goto a
	}
	K = *I(p.Add(a, v(u(b))+12))
	s = K
	goto c
b:
	return 0
h:
	P = Fn29126(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	q = 17820852
	R = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if R&15 != 0 {
		goto m
	}
	r = 0
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if S == r {
		goto n
	}
m:
	T = Fn9547(m, q, 0)
	a = m.M
n:
	e = 0
	if P == e {
		c = e
		goto a
	}
	s = e
	goto c
}
func Fn27748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, c, h, j, k, l, n, o, d, q, r, s, t, w i
	var x, e i
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 1 < u(g) {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, b+30, c, 829635, 19)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 1))))
	if j != 0 {
		goto b
	}
	Fn15659(m, b+28, c, 859068, 23)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(b))+28)))
	if l != 0 {
		goto b
	}
	Fn15659(m, b+26, c, 859149, 22)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(b))+26)))
	if o != 1 {
		goto d
	}
b:
	e = 0
c:
	m.G0 = b + 32
	return e
d:
	d = Fn9646(m, b+12, 9359917)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
e:
	if r&32768 != 0 {
		e = 0
		goto c
	}
	*I(p.Add(a, u(b))) = 829534
	Fn52178(m, 1227, 0, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = 1
		goto c
	}
a:
	return 0
}
func Fn28143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, x, c, h, l, n, y, o, z, A, B, d, q, r, e i
	var C, D, s, E, b, F, G, H, K, L, t, N, w, O, P i
	var Q j
	_, _, _, _ = z, A, O, P
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	g = Fn28129(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	c = l0
e:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8)))
	if Q != 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(c))+196))
	if h != 0 {
		c = h
		goto e
	}
	l = l1 + 4260
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, v(u(l1))+v(k[17])))
	if n == y {
		goto h
	}
	o = l1 + 3240
	z = Fn9546(m, o)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[17]))) = n
	A = Fn9550(m, o)
	a = m.M
h:
	Fn23258(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if q == r {
		goto i
	}
	e = q
j:
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	s = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(s)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(E+e&255<<(uint(s)%32))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if F == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if G != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 452, 4))) = 1
d:
	t = e + 1
	if r != t {
		e = t
		goto j
	}
i:
	N = *I(p.Add(a, v(u(l1))+v(k[17])))
	if f == N {
		goto b
	}
	w = l1 + 3240
	O = Fn9546(m, w)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[17]))) = f
	P = Fn9550(m, w)
	a = m.M
b:
	return g
a:
	return 0
f:
	l = c + 208
	goto g
c:
	H = *I(p.Add(a, v(u(b))+12))
	K = *I(p.Add(a, v(u(b))+16))
	Fn15237(m, l1, b+444, H, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn28180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, O, P, e, Q, w, R, x, y, S, z, f, T, U, A, C i
	var V, W, D, g, h, X, Y, k, E, l, n, o, F, G, J, K i
	var L, q, Z, aa, ab, ac, ad, ae, N, af, ag, ah, ai, aj, ak, c i
	var d, r, s i
	t = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+l1*112)), 4, 1))))
	if P&1 == t {
		s = t
		goto a
	}
	e = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	w = i(u(Q+31)>>3) & 536870908
	if w == e {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+276))
	base.MemoryFill(m, R, i(0), w)
d:
	x = *I(p.Add(a, v(u(l0))+160))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+l1*112)), 12, 4)))
	if y == 0 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x+l1*112)), 52, 4)))
	z = y * 24
	f = S + 16
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0+276)), 0, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	A = U + -1
	C = T + i(u(A)>>3)
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	W = i(j(V) | j(i(1)<<(uint(A&7)%32)))
	*B(p.Add(a, u(C))) = b(W)
	D = z + -24
	if D != 0 {
		z = D
		f = f + 24
		goto f
	}
e:
	g = *I(p.Add(a, v(u(l0))+276))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = *I(p.Add(a, v(u(l0))+280))
	k = i(u(Y+31)>>3) & 536870908
	E = k + -4
	l = 0
	if E == l {
		q = l
		goto b
	}
	n = g
	o = X
	F = E
g:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if G != J {
		goto h
	}
	K = 1
	L = F + -1
	if L != 0 {
		n = n + K
		o = o + K
		F = L
		goto g
	}
	q = l
b:
	if q != 0 {
		c = k
		d = e
		r = g
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+284))
	aa = *I(p.Add(a, v(u(l0))+288))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if Z|ab != ac|ae {
		c = k
		d = e
		r = g
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 272, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	aj = *I(p.Add(a, v(u(l0))+280))
	ak = *I(p.Add(a, v(u(l0))+276))
	c = i(u(aj+31)>>3) & 536870908
	d = ah
	r = ak
c:
	if c == 0 {
		s = d
		goto a
	}
	base.MemoryFill(m, r, i(0), c)
	s = d
a:
	return s
h:
	q = G - J
	goto b
i:
	return 0
}
func Fn28266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, z, e, A, B, f, C, D, c, l, E, n, o, g, h, j i
	var q, F, G, d, H, r, J, K, L, N, O, s, t, w, x, y i
	var k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1732, 4)))
	e = *I(p.Add(a, v(u(b))+1728))
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 364, 4)))
	f = (B<<2 + 11) & -8
	if u(z-e) < u(f) {
		goto c
	}
	*I(p.Add(a, v(u(b))+1728)) = e + f
	c = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	l = 1
	if c == 0 {
		k = l
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		x = c
		goto e
	}
	g = o
	h = c
	j = n + 4
f:
	q = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 244, 4)))
	d = m.T0[G].(func(*base.Module, i, i, i) i)(m, g, q+1724, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	if d == 0 {
		k = l
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	K = *I(p.Add(a, v(u(r))+56))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 256, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, d, J-K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	s = 4
	t = h + s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if w != 0 {
		g = w
		h = t
		j = j + s
		goto f
	}
	x = t
e:
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = y
	k = y
a:
	return k
c:
	C = Fn52150(m, b+1724, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto d
	}
b:
	return 0
}
func Fn28410(m *base.Module, l0 int32) {
	a := m.M
	var j, B, k, l, e, b, n, o, q, f, g, C, r, D, E, F i
	var G, H, J, K, s, d, L, t, w, N, O, P, Q, R, S, T i
	var x, c, h, y, z, U, A, V i
	j = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = (B - k) >> 2
	e = k
	b = j
	n = j
b:
	o = 1
	q = b << (uint(o) % 32)
	f = q + 2
	g = q | o
	if u(l) <= u(g) {
		d = n
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+4))
	r = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+b<<(uint(r)%32))), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e+g<<(uint(r)%32))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = *I(p.Add(a, u(l0)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, C, E, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < J {
		goto d
	}
	s = b
e:
	d = s
c:
	if u(l) <= u(f) {
		c = d
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+8))
	w = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t+d<<(uint(w)%32))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t+f<<(uint(w)%32))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, u(l0)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, L, O, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto g
	}
	x = d
h:
	c = x
f:
	if c != b {
		h = *I(p.Add(a, v(u(l0))+8))
		y = 2
		z = h + b<<(uint(y)%32)
		U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
		A = h + c<<(uint(y)%32)
		V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
		*I(p.Add(a, u(z))) = V
		*I(p.Add(a, u(A))) = U
		e = h
		b = c
		n = c
		goto b
	}
i:
	return
a:
	return
d:
	s = g
	goto e
g:
	x = f
	goto h
	goto i
}
func Fn28441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, y, c, z, A, C, D, o, E, F, G, J, q, K, L, N i
	var O, P, f, Q, R, g, d, r, e, S, T, s, U, V, t, w i
	var l, W, x, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj j
	_, _, _, _, _ = C, G, N, Z, af
	n = 0
	y = m.G0
	c = y - 272
	m.G0 = c
	ah = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i, i) i)(m, l1, ah, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))))
	o = 0
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	G = m.T0[F].(func(*base.Module, i, j, i, i) i)(m, l1, ai, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	q = 0
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i, i) i)(m, l1, aj, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	P = 30768
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(P)
	f = c | 2
	Q = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+4))
	g = Q + R
	if 257 <= u(g<<1) {
		x = 0
		goto d
	}
	if g == 0 {
		l = f
		goto e
	}
	d = l0 + 12
	r = g
	e = f
f:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(S)>>4))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(T)
	s = 1
	U = i(*B(p.Add(a, u(d))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U&15+i(k[18]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 1))) = b(V)
	t = e + 2
	w = r + -1
	if w != 0 {
		d = d + s
		r = w
		e = t
		goto f
	}
	l = t
e:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(W)
	x = l - f
d:
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l1, c, x+2, 15060140)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 272
	return
a:
	return
c:
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, l1, l0+12, ab+ac, 15060140)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, G, b, h, g, q, H, J, K, L, N, r, c, d, O, s i
	var t, w, P, x, j, y, e, z, A, f, C, k, Q, l, D, n i
	var E, R, F i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o == G {
		return l0
	}
	b = l0
	h = o
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	switch K + -6 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		F = 0
	}
h:
	return F
a:
	return 0
i:
	F = n
	goto h
b:
	E = h + 4
	R = *I(p.Add(a, u(l2)))
	if E != R {
		b = n
		h = E
		goto d
	}
	goto i
f:
	if q != 0 {
		goto a
	}
	x = g + 20
	j = b + 12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 4, 4)))
	if y == 0 {
		goto c
	}
	e = y
	z = j
j:
	A = Fn28863(m, e, e+16, x)
	a = m.M
	if A != 0 {
		goto k
	}
	f = e
l:
	if A != 0 {
		goto m
	}
	C = 0
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 4)))
	if k != 0 {
		e = k
		z = f
		goto j
	}
	if f == j {
		goto c
	}
	Q = Fn28863(m, k, x, f+16)
	a = m.M
	if Q == 0 {
		l = f
		goto o
	}
c:
	l = j
o:
	if l == b+12 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if D == 0 {
		goto a
	}
	n = D
	goto b
g:
	if q != 1 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = *I(p.Add(a, v(u(b))+8))
	c = (N - r) >> 2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if O != 1 {
		goto p
	}
	if u(d) < u(c) {
		goto q
	}
	s = 0
r:
	w = s
s:
	if u(c) <= u(d) {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+w<<2)), 0, 4)))
	n = P
	goto b
e:
	return 0
p:
	if u(c) < u(d) {
		goto t
	}
	t = d
u:
	w = t
	goto s
q:
	s = c + (d ^ -1)
	goto r
t:
	t = c
	goto u
k:
	f = z
	goto l
m:
	C = 4
	goto n
}
func Fn29283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, d, c, C, D, E, F, n, o, G, H, g, e, h, q i
	var r, j, s, k, t, w, x, J, K, L, N, O, P, Q, R, S i
	var T, y, f, U, l, V, W, X i
	z = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	c = Fn29445(m, d+4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(z)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if C != D {
		goto c
	}
	E = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((E+-58)&255) {
		goto a
	}
	F = 48
	*B(p.Add(a, v(u(c))+2)) = b(F)
a:
	y = i(*B(p.Add(a, u(c))))
	f = 255
	U = i(*B(p.Add(a, v(u(c))+2)))
	l = 70
	V = i(*B(p.Add(a, v(u(c))+5)))
	W = i(*B(p.Add(a, v(u(c))+6)))
	X = i(*B(p.Add(a, v(u(c))+7)))
	m.G0 = d + 16
	return (base.B2i32(y == 84) | base.B2i32(u((y+-48)&f) < 10)) & base.B2i32(U&f == l) & base.B2i32(V&f == l) & base.B2i32(W&f == l) & base.B2i32(X&f == l)
c:
	n = d + 14
	o = 0
	G = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, v(u(l1))+8))
	g = o
	e = G
	h = o
b:
	if e != H {
		goto d
	}
	w = g
	x = h
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(w)
	*B(p.Add(a, u(n))) = b(x)
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))))
	if J != 1 {
		goto f
	}
	K = i(*B(p.Add(a, u(c))))
	if 245 < u((K+-58)&255) {
		goto g
	}
	L = 48
	*B(p.Add(a, u(c))) = b(L)
g:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	if N != 1 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((O+-58)&255) {
		goto a
	}
	P = 48
	*B(p.Add(a, v(u(c))+6)) = b(P)
	goto a
h:
	w = q
	x = t
	goto e
d:
	q = 1
	r = Fn29294(m, l0, e)
	a = m.M
	if r != 0 {
		goto i
	}
	j = q
j:
	s = e + 24
	if r != 0 {
		goto k
	}
	k = h
l:
	if k&1 == 0 {
		g = j
		e = s
		h = k
		goto b
	}
	t = 1
	if j&t == 0 {
		g = j
		e = s
		h = k
		goto b
	}
	goto h
i:
	j = g
	goto j
k:
	k = 1
	goto l
f:
	Q = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((Q+-58)&255) {
		goto m
	}
	R = 48
	*B(p.Add(a, v(u(c))+2)) = b(R)
m:
	S = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((S+-58)&255) {
		goto a
	}
	T = 48
	*B(p.Add(a, v(u(c))+6)) = b(T)
	goto a
}
func Fn31165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 240, 4)))
	w = *I(p.Add(a, v(u(l4))+236))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn31190(m, l5)
	a = m.M
	A = Fn29558(m, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 32
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	q = 80
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	r = 184
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn31189(m, l5)
	a = m.M
	H = Fn29558(m, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 32
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn31239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 240, 4)))
	w = *I(p.Add(a, v(u(l4))+236))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn31245(m, l5)
	a = m.M
	A = Fn29558(m, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 32
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	q = 80
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	r = 184
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn31244(m, l5)
	a = m.M
	H = Fn29558(m, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 32
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn31288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 240, 4)))
	w = *I(p.Add(a, v(u(l4))+236))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn31294(m, l5)
	a = m.M
	A = Fn29558(m, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 32
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	q = 80
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	r = 184
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn31293(m, l5)
	a = m.M
	H = Fn29558(m, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 32
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn31651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn31659(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn31659(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn31750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, g, w, x, y, z, c, e, h, k, A, B, C i
	var l, D, E, F, G, d, f, n, o, H, K, L, q i
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad, ae j
	r = m.G0
	b = r - 160
	m.G0 = b
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = O
	base.MemoryCopy(m, b+32, l2+24, i(128))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 240, 4)))
	t = *I(p.Add(a, v(u(l4))+236))
	if t != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	y = Fn31294(m, l5)
	a = m.M
	z = Fn29558(m, w, x, y)
	a = m.M
	c = b + 8
	e = l4 + 32
	switch z + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 3
	q = 80
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = W
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31742(m, B, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	if s != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	F = Fn31293(m, l5)
	a = m.M
	G = Fn29558(m, D, E, F)
	a = m.M
	d = b + 8
	f = l4 + 32
	switch G + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l4+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = ae
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31742(m, K, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = b + 160
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn32078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn32083(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn32083(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn32445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 240, 4)))
	w = *I(p.Add(a, v(u(l4))+236))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn31192(m, l5)
	a = m.M
	A = Fn29558(m, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 32
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	q = 80
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	r = 184
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn31191(m, l5)
	a = m.M
	H = Fn29558(m, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 32
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn31137(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn32568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn32573(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn32573(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn32713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn32718(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn32718(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn33196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	w = *I(p.Add(a, v(u(l4))+260))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn33219(m, l5)
	a = m.M
	A = Fn30039(m, l5, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 56
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = T
	q = 184
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+200)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn33218(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 56
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	r = 80
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn33266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	w = *I(p.Add(a, v(u(l4))+260))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn33270(m, l5)
	a = m.M
	A = Fn30039(m, l5, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 56
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = T
	q = 184
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+200)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn33269(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 56
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	r = 80
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn33312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	w = *I(p.Add(a, v(u(l4))+260))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn33316(m, l5)
	a = m.M
	A = Fn30039(m, l5, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 56
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = T
	q = 184
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+200)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn33315(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 56
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	r = 80
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn33586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn33594(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn33594(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn33676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 160
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(128))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	w = *I(p.Add(a, v(u(l4))+260))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn33316(m, l5)
	a = m.M
	A = Fn30039(m, l5, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 56
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 3
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+200)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33661(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn33315(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 56
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	q = 80
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = ad
	r = 144
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33661(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 160
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn34028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn34033(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn34033(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn34171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, Y, c, y, z, A, C, E, f, o, q, Z, e, g, aa, ab i
	var F, ac, ad, ae, s, G, H, r, af, t, ag, ah, ai, aj, ak, h i
	var al, K, am, L, an, N, O, ao, P, Q, w, ap, R, l, S, aq i
	var ar, T, n, U, as, x, V i
	var at, au, av, aw, W, ax, ay d
	var az, aA, X j
	_ = ak
	k = 0
	Y = m.G0
	c = Y - 96
	m.G0 = c
	y = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = au
	*I(p.Add(a, v(u(c))+48)) = y
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = av
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = aw
	C = c + 32
	E = 8
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l2+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = aA
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(k)
	f = c + E
	V = 16
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = X
	*J(p.Add(a, v(u(c))+8)) = X
	o = c + 72
	q = c + 48
	Z = m.G0
	e = Z - V
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(k)
	*B(p.Add(a, v(u(e))+14)) = b(k)
	*B(p.Add(a, v(u(e))+13)) = b(k)
	Fn30300(m, e+4, l0, o, q, f, e+15, e+14, e+13)
	a = m.M
	g = *I(p.Add(a, v(u(e))+4))
	if g == k {
		goto a
	}
	aa = i(*B(p.Add(a, v(u(e))+8)))
	if aa != 0 {
		goto g
	}
	switch g + 1 {
	case 0, 2:
		goto h
	default:
	}
	ad = i(*B(p.Add(a, v(u(e))+13)))
	if ad != 0 {
		goto i
	}
	ae = Fn30039(m, C, o, q, l0)
	a = m.M
	r = ae
b:
	if r != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(af)
k:
	m.G0 = e + 16
	h = c + 8
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if al != 0 {
		Q = 0
		goto c
	}
	K = *I(p.Add(a, v(u(h))+8))
	if K == 0 {
		goto d
	}
	am = *I(p.Add(a, v(u(h))+12))
	if am == 0 {
		goto d
	}
	L = *I(p.Add(a, u(h)))
	if K < 1 {
		goto l
	}
	an = *I(p.Add(a, v(u(h))+4))
	if L == 0-an {
		goto m
	}
	N = 1
n:
	w = N
e:
	if w != 0 {
		x = -1
		goto f
	}
	ap = m.G0
	R = 32
	l = ap - R
	m.G0 = l
	S = l + 16
	Fn29839(m, l0, S)
	a = m.M
	Fn29839(m, c+72, l)
	a = m.M
	aq = Fn29840(m, S, l)
	a = m.M
	m.G0 = l + R
	if aq != 0 {
		x = 0
		goto f
	}
	ar = m.G0
	T = 32
	n = ar - T
	m.G0 = n
	U = n + 16
	Fn29839(m, l0, U)
	a = m.M
	Fn29839(m, c+48, n)
	a = m.M
	as = Fn29840(m, U, n)
	a = m.M
	m.G0 = n + T
	x = as ^ 1
f:
	m.G0 = c + 96
	return x
a:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	goto k
g:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = ai - g
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(f))+12)) = aj - g
	goto a
h:
	ab = i(*B(p.Add(a, v(u(e))+15)))
	if ab != 0 {
		goto o
	}
	F = q
p:
	ac = Fn30301(m, C, l0, F, e+4)
	a = m.M
	r = ac
	goto b
o:
	F = o
	goto p
i:
	s = 0
	G = base.B2i32(s < g) - base.B2i32(g < s)
	W = d(3.141592653589793)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(W, ax), ay), W) != 0 {
		goto q
	}
	H = G
r:
	r = H
	goto b
q:
	H = s - G
	goto r
j:
	t = *I(p.Add(a, v(u(e))+4))
	if t*r < 1 {
		goto s
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = ag + t
s:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = ah + t
	goto a
c:
	w = Q
	goto e
d:
	ao = *I(p.Add(a, u(h)))
	if ao != 0 {
		goto t
	}
	P = -1
u:
	Q = P
	goto c
l:
	if L != 0 {
		goto v
	}
	O = -1
w:
	w = O
	goto e
m:
	N = -1
	goto n
v:
	O = 1
	goto w
t:
	P = 1
	goto u
}
func Fn34433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, w, g, x, y, z, A, c, e, h, k, B, C, D i
	var l, E, F, G, H, d, f, n, o, K, L, N, q, r i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	var ae, af j
	s = m.G0
	b = s - 256
	m.G0 = b
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	base.MemoryCopy(m, b+32, l2+24, i(224))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	w = *I(p.Add(a, v(u(l4))+260))
	if w != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn33221(m, l5)
	a = m.M
	A = Fn30039(m, l5, x, y, z)
	a = m.M
	c = b + 8
	e = l4 + 56
	switch A + 1 {
	case 0:
		goto f
	case 1:
		k = 0
		goto g
	case 2:
		h = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 3
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = T
	q = 184
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+200)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l4+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = X
	k = 1
g:
	if k == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, C, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	if t != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn33220(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	d = b + 8
	f = l4 + 56
	switch H + 1 {
	case 0:
		goto i
	case 1:
		o = 0
		goto j
	case 2:
		n = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	r = 80
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = af
	o = 1
j:
	if o == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn33158(m, L, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto h
f:
	h = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = n
	goto k
i:
	n = 1
	goto e
}
func Fn34552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn34557(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn34557(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn34697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, r, s, Q, z, R, f, S, T, t, U, V, W, X, Y i
	var g, A, C, Z, E, w, c, b, x, h, F, y, G, H, aa, ab i
	var ac, J, ad, ae, K, j, k, af, ag, l, n, o, L, ah, ai i
	var e, N, q d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn34702(m, l0, O)
	a = m.M
	r = 0
	s = 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *I(p.Add(a, u(l3)))
	R = base.I32_div_s(Q-z, i(80))
	if u(r) < u(R) {
		goto f
	}
	g = -1
g:
	if g < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, u(l3)))
	Z = base.I32_div_s(A-C, i(80))
	E = 0
	w = A
	c = C
	b = Z
	e = d(0)
	x = E
	h = E
h:
	F = base.I32_div_s(w-c, i(80))
	if u(F) <= u(h) {
		goto d
	}
	y = c + x
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4)))
	if g < G {
		goto d
	}
	if G != g {
		l = w
		n = c
		o = b
		q = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	J = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(J)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	K = ad + J&15*248 + ae*104 + 40
	j = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if af != 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
	N = *D(p.Add(a, v(u(K))+48))
	ag = base.I32_div_s(k-j, i(80))
	if b == ag {
		goto i
	}
	if base.F64_lt(N, e) == 0 {
		l = k
		n = j
		o = b
		q = e
		goto a
	}
i:
	l = k
	n = j
	o = h
	q = N
a:
	w = l
	c = n
	b = o
	e = q
	x = x + 80
	h = h + 1
	goto h
c:
	return 0
f:
	f = z + s
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	if T == 0 {
		goto b
	}
	t = Fn34702(m, l0, f+-24)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	switch U + -2 {
	case 0, 2:
		goto j
	default:
	}
b:
	r = r + 1
	s = s + 80
	goto e
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if V == W {
		goto k
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 1))))
	if X != 0 {
		goto b
	}
k:
	Y = *I(p.Add(a, u(f)))
	g = Y
	goto g
d:
	if b == F {
		goto c
	}
	L = c + b*80
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	return 1
}
func Fn35088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, d, r, s, g, t, b, c, k, l, n, e, f, h, o, w i
	var x, y, z, A, B, C i
	var D, E, F, G j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(q-d, i(24))
	if u(r) < u(l3) {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	g = s - d
	t = base.I32_div_s(g, i(24))
	if u(t) < u(l3) {
		goto c
	}
	b = l1
	c = d
d:
	if b == l2 {
		goto e
	}
	k = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = D
	l = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = E
	n = 24
	b = b + n
	c = c + n
	goto d
b:
	Fn30745(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn30746(m, l0, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn30463(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn35089(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
e:
	Fn30475(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	e = l1
	f = d + 8
	h = g
f:
	if h != 0 {
		F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = G
		o = 24
		e = e + o
		f = f + o
		h = h + -24
		goto f
	}
	Fn35089(m, l0, l1+g, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn35094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, d, r, s, g, t, b, c, k, l, n, e, f, h, o, w i
	var x, y, z, A, B, C i
	var D, E, F, G j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(q-d, i(24))
	if u(r) < u(l3) {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	g = s - d
	t = base.I32_div_s(g, i(24))
	if u(t) < u(l3) {
		goto c
	}
	b = l1
	c = d
d:
	if b == l2 {
		goto e
	}
	k = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = D
	l = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = E
	n = 24
	b = b + n
	c = c + n
	goto d
b:
	Fn32782(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn32783(m, l0, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn30516(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn35095(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
e:
	Fn30528(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	e = l1
	f = d + 8
	h = g
f:
	if h != 0 {
		F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = G
		o = 24
		e = e + o
		f = f + o
		h = h + -24
		goto f
	}
	Fn35095(m, l0, l1+g, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn37779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+3)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+1)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+3)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+1)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+3)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+1)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+3)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn37842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+1)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+3)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+1)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+3)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, z, A, l, C, n, o, q, r, g, D i
	var E, F, s, t, h, w, x, G, H, y, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch z + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	q = 1
	r = d | q
	*I(p.Add(a, v(u(l0))+20)) = r
	g = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(q)
	D = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((D+-58)&255) {
		s = r
		goto h
	}
	E = 49
	*B(p.Add(a, v(u(g))+1)) = b(E)
	F = *I(p.Add(a, v(u(l0))+20))
	s = F
h:
	t = s | 4
	*I(p.Add(a, v(u(l0))+20)) = t
	h = t
g:
	if f&1 == 0 {
		x = h
		goto i
	}
	w = h | 2
	*I(p.Add(a, v(u(l0))+20)) = w
	x = w
i:
	if x == 7 {
		y = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	y = H
j:
	J = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn40431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, d, c, l, n, o, q, e, r, s, t, w, b, E, f, x i
	var F, G, y, g, z, A, H, K, L, N, O, P, Q, R, S, h i
	var B, k, T, C, U i
	var V, W, X, Y j
	D = m.G0
	d = D - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	n = 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = W
	C = c + 16
c:
	*I(p.Add(a, v(u(l0))+4)) = C
	m.G0 = d + 32
	return
d:
	Fn40914(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = (c - o) >> 4
	e = q + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	w = 268435455
h:
	b = Fn40911(m, d+12, w, q, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = X
	x = 8
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 8))) = Y
	*I(p.Add(a, v(u(b))+8)) = f + 16
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	g = G - y
	z = F - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, z, y, g)
i:
	*I(p.Add(a, v(u(b))+4)) = z
	A = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = A
	H = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = H
	*I(p.Add(a, v(u(b))+4)) = A
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = L
	*I(p.Add(a, v(u(b))+8)) = K
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = O
	*I(p.Add(a, v(u(b))+12)) = N
	P = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = P
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(b))+8))
	S = *I(p.Add(a, v(u(b))+4))
	h = R
j:
	if h == S {
		goto k
	}
	B = h + -16
	*I(p.Add(a, v(u(b))+8)) = B
	h = B
	goto j
e:
	t = s
	goto f
g:
	w = t
	goto h
a:
	return
l:
	C = Q
	goto c
k:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto m
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, T-k)
	a = m.M
m:
	goto l
}
func Fn40470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, d, c, l, n, o, q, e, r, s, t, w, b, E, f, x i
	var F, G, y, g, z, A, H, K, L, N, O, P, Q, R, S, h i
	var B, k, T, C, U i
	var V, W, X, Y j
	D = m.G0
	d = D - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	n = 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = W
	C = c + 16
c:
	*I(p.Add(a, v(u(l0))+4)) = C
	m.G0 = d + 32
	return
d:
	Fn40660(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = (c - o) >> 4
	e = q + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	w = 268435455
h:
	b = Fn40657(m, d+12, w, q, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = X
	x = 8
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 8))) = Y
	*I(p.Add(a, v(u(b))+8)) = f + 16
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	g = G - y
	z = F - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, z, y, g)
i:
	*I(p.Add(a, v(u(b))+4)) = z
	A = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = A
	H = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = H
	*I(p.Add(a, v(u(b))+4)) = A
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = L
	*I(p.Add(a, v(u(b))+8)) = K
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = O
	*I(p.Add(a, v(u(b))+12)) = N
	P = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = P
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(b))+8))
	S = *I(p.Add(a, v(u(b))+4))
	h = R
j:
	if h == S {
		goto k
	}
	B = h + -16
	*I(p.Add(a, v(u(b))+8)) = B
	h = B
	goto j
e:
	t = s
	goto f
g:
	w = t
	goto h
a:
	return
l:
	C = Q
	goto c
k:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto m
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, T-k)
	a = m.M
m:
	goto l
}
func Fn42143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, o, q, r, e, f, s, h, l, t, w, x, y, b d
	var z, A, B, C, E, F, G, H, I, K, g, n, L i
	_ = I
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = base.AtomicLoad32_8u(m, i(0), i(18372960))
	if z&1 != 0 {
		goto c
	}
	A = Fn8947(m, 18372960)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372952, 8))) = -4632702816688450219
	Fn8949(m, 18372960)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	E = base.AtomicLoad32_8u(m, i(0), i(18372976))
	if E&1 != 0 {
		goto d
	}
	F = Fn8947(m, 18372976)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372968, 8))) = 4565328966262987599
	Fn8949(m, 18372976)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c
	I = 0
	q = *D(p.Add(a, base.MemoryEA(m, 0, 18372968, 8)))
	r = *D(p.Add(a, k[19]))
	e = *D(p.Add(a, u(l3)))
	f = base.F64_mul(base.F64_add(base.F64_mul(base.F64_abs(c), base.F64_add(base.F64_mul(base.F64_mul(c, c), q), r)), d(0.95)), base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, base.F64_mul(e, d(0.03))))), d(0.9))))
	K = m.G0
	g = K - 16
	m.G0 = g
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(n) {
		goto e
	}
	if u(n) < 1044816030 {
		b = d(1)
		goto a
	}
	s = Fn11982(m, f, d(0))
	a = m.M
	b = s
a:
	m.G0 = g + 16
	*D(p.Add(a, u(l4))) = base.F64_mul(c, b)
	return
b:
	return
e:
	if !(u(n) < 2146435072) {
		b = base.F64_sub(f, f)
		goto a
	}
	L = Fn11984(m, f, g)
	a = m.M
	h = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch L & 3 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	t = Fn11982(m, l, h)
	a = m.M
	b = t
	goto a
h:
	y = Fn11985(m, l, h, 1)
	a = m.M
	b = y
	goto a
g:
	x = Fn11982(m, l, h)
	a = m.M
	b = base.F64_neg(x)
	goto a
f:
	w = Fn11985(m, l, h, 1)
	a = m.M
	b = base.F64_neg(w)
	goto a
}
func Fn42212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var b, Z, n, o, aa, ab, ac, ad, c, q, r, A, O, P, Q, ae d
	var R, s, S, af, t, w, ag, ah, ai, aj, e, x, B, f, ak, T d
	var y, U, al, C, g, E, h, F, V, G, W, H, am, X, Y, an d
	var ao, k, I, ap, aq, l, J, ar, z, K i
	var L, N j
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ao = m.G0
	k = ao - 16
	m.G0 = k
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto g
	}
	if u(I) < 1044816030 {
		c = d(1)
		goto a
	}
	Z = Fn11982(m, b, d(0))
	a = m.M
	c = Z
a:
	m.G0 = k + 16
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	r = base.F64_abs(q)
	L = base.I64_reinterpret_f64(r)
	if 4604418530035630079 < v(L) {
		goto h
	}
	if v(L) < 4490088828488384512 {
		R = d(1)
		goto c
	}
	A = Fn41793(m, r)
	a = m.M
	O = d(1)
	P = base.F64_add(A, O)
	s = base.F64_add(base.F64_div(base.F64_mul(A, A), base.F64_add(P, P)), O)
d:
	S = base.F64_mul(base.F64_add(c, c), s)
	aq = m.G0
	l = aq - 16
	m.G0 = l
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto i
	}
	if u(J) < 1045430272 {
		e = b
		goto b
	}
	af = Fn11985(m, b, d(0), 0)
	a = m.M
	e = af
b:
	m.G0 = l + 16
	x = base.F64_copysign(d(0.5), q)
	B = base.F64_abs(q)
	N = base.I64_reinterpret_f64(B)
	if 4649454526309335039 < v(N) {
		goto j
	}
	f = Fn41793(m, B)
	a = m.M
	if 4607182418800017407 < v(N) {
		goto k
	}
	if v(N) < 4490088828488384512 {
		T = q
		goto e
	}
	y = base.F64_mul(x, base.F64_sub(base.F64_add(f, f), base.F64_div(base.F64_mul(f, f), base.F64_add(f, d(1)))))
f:
	U = base.F64_mul(base.F64_mul(e, d(-2)), y)
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	C = d(0)
	K = 32
	E = al
	F = C
	G = C
	H = C
	z = K
	g = E
	h = F
	V = G
	W = H
l:
	if z == -8 {
		goto m
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 8)))
	K = z + -8
	E = base.F64_add(base.F64_add(base.F64_mul(base.F64_neg(U), h), base.F64_sub(base.F64_mul(S, g), W)), am)
	F = base.F64_add(base.F64_sub(base.F64_mul(U, g), V), base.F64_mul(S, h))
	G = h
	H = g
	z = K
	g = E
	h = F
	V = G
	W = H
	goto l
g:
	if !(u(I) < 2146435072) {
		c = base.F64_sub(b, b)
		goto a
	}
	ap = Fn11984(m, b, k)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	o = *D(p.Add(a, u(k)))
	switch ap & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	aa = Fn11982(m, o, n)
	a = m.M
	c = aa
	goto a
p:
	ad = Fn11985(m, o, n, 1)
	a = m.M
	c = ad
	goto a
o:
	ac = Fn11982(m, o, n)
	a = m.M
	c = base.F64_neg(ac)
	goto a
n:
	ab = Fn11985(m, o, n, 1)
	a = m.M
	c = base.F64_neg(ab)
	goto a
c:
	s = R
	goto d
h:
	if !(4649454526309335039 < v(L)) {
		Q = Fn11976(m, r)
		a = m.M
		s = base.F64_mul(base.F64_add(Q, base.F64_div(d(1), Q)), d(0.5))
		goto d
	}
	ae = Fn41794(m, r)
	a = m.M
	R = ae
	goto c
i:
	if !(u(J) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	ar = Fn11984(m, b, l)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	w = *D(p.Add(a, u(l)))
	switch ar & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ag = Fn11985(m, w, t, 1)
	a = m.M
	e = ag
	goto b
s:
	aj = Fn11982(m, w, t)
	a = m.M
	e = base.F64_neg(aj)
	goto b
r:
	ai = Fn11985(m, w, t, 1)
	a = m.M
	e = base.F64_neg(ai)
	goto b
q:
	ah = Fn11982(m, w, t)
	a = m.M
	e = ah
	goto b
e:
	y = T
	goto f
j:
	ak = Fn41794(m, B)
	a = m.M
	T = base.F64_mul(base.F64_add(x, x), ak)
	goto e
k:
	y = base.F64_mul(x, base.F64_add(f, base.F64_div(f, base.F64_add(f, d(1)))))
	goto f
m:
	X = base.F64_mul(e, s)
	Y = base.F64_mul(c, y)
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_sub(base.F64_mul(X, g), base.F64_mul(Y, h))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(base.F64_mul(X, h), base.F64_mul(Y, g))
	an = *D(p.Add(a, u(l3)))
	return an
}
func Fn42321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aO, ah, l, aP, y, R, aQ, z, aR, A, S, aS, r, B, ai, C i
	var aj, aT, ak, aU i
	var aV, aW, aX, al, aY, am, c, aZ, G, H, a0, a1, a2, a3, s, I d
	var K, T, an, ao, ap, a4, aq, U, e, f, ar, b, as, x, at, au d
	var E, av, V, aw, ax, L, N, W, n, a5, ay, X, a6, O, P, a7 d
	var a8, a9, ba, t, bb, az, aA, aB, aC, bc, bd, be, o, q, g, Y d
	var h, aD, aE, bf, bg, aF, aG, Z, aa, bh, bi, bj, Q, bk, bl, bm d
	var aH, aI, aJ, bn, bo, F, ab, bp, bq, br, bs, bt, aK, bu, aL, w d
	var bv d
	var ac, ad, ae, aM, af, ag, bw, aN j
	_ = aT
	aO = m.G0
	ah = 16
	l = aO - ah
	m.G0 = l
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	am = *D(p.Add(a, v(u(l0))+328))
	c = base.F64_div(base.F64_sub(base.F64_mul(aX, al), aY), am)
	aP = m.G0
	y = aP - ah
	m.G0 = y
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto m
	}
	if u(R) < 1045430272 {
		s = c
		goto a
	}
	aZ = Fn11985(m, c, d(0), 0)
	a = m.M
	s = aZ
a:
	m.G0 = y + 16
	I = base.F64_div(base.F64_sub(base.F64_mul(aV, al), aW), am)
	K = base.F64_abs(I)
	ac = base.I64_reinterpret_f64(K)
	if 4604418530035630079 < v(ac) {
		goto n
	}
	if v(ac) < 4490088828488384512 {
		aq = d(1)
		goto g
	}
	T = Fn41793(m, K)
	a = m.M
	an = d(1)
	ao = base.F64_add(T, an)
	U = base.F64_add(base.F64_div(base.F64_mul(T, T), base.F64_add(ao, ao)), an)
h:
	e = base.F64_div(s, U)
	ad = base.I64_reinterpret_f64(e)
	z = base.I32_wrap_i64(j(v(ad)>>32)) & 2147483647
	if u(z) < 1072693248 {
		goto o
	}
	if z+-1072693248|base.I32_wrap_i64(ad) != 0 {
		goto p
	}
	L = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_neg(L)
	*J(p.Add(a, u(l))) = 0
	N = base.F64_copysign(d(0.5), I)
	W = base.F64_abs(I)
	ae = base.I64_reinterpret_f64(W)
	if 4649454526309335039 < v(ae) {
		goto q
	}
	n = Fn41793(m, W)
	a = m.M
	if 4607182418800017407 < v(ae) {
		goto r
	}
	if v(ae) < 4490088828488384512 {
		ay = I
		goto i
	}
	X = base.F64_mul(N, base.F64_sub(base.F64_add(n, n), base.F64_div(base.F64_mul(n, n), base.F64_add(n, d(1)))))
j:
	aR = m.G0
	A = aR - 16
	m.G0 = A
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto s
	}
	if u(S) < 1044816030 {
		t = d(1)
		goto b
	}
	a6 = Fn11982(m, c, d(0))
	a = m.M
	t = a6
b:
	m.G0 = A + 16
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	az = d(1)
	aA = *D(p.Add(a, u(l)))
	aB = base.F64_mul(d(0), aA)
	aC = d(0.5)
	bc = Fn9793(m, base.F64_div(base.F64_sub(az, aB), base.F64_add(aB, az)), base.F64_mul(aA, aC))
	a = m.M
	bd = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), bb), aC))
	a = m.M
	be = *D(p.Add(a, v(u(l0))+320))
	o = base.F64_div(X, t)
	aM = base.I64_reinterpret_f64(o)
	r = base.I32_wrap_i64(j(v(aM)>>32)) & 2147483647
	if u(r) < 1141899264 {
		goto t
	}
	if base.F64_ne(o, o) != 0 {
		Z = o
		goto f
	}
	aa = base.F64_copysign(d(1.5707963267948966), o)
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(aa, be)
	bh = *D(p.Add(a, v(u(l0))+312))
	bi = Fn9283(m, base.F64_div(bd, bc))
	a = m.M
	bj = *D(p.Add(a, v(u(l0))+320))
	Q = base.F64_div(base.F64_sub(bi, bh), bj)
	af = base.I64_reinterpret_f64(Q)
	C = base.I32_wrap_i64(j(v(af)>>52)) & 2047
	if 63 <= u(C+-969) {
		goto u
	}
	aj = C
v:
	aT = 0
	bm = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	aI = base.F64_add(base.F64_mul(Q, bm), aH)
	aJ = base.F64_sub(aI, aH)
	bn = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	bo = *D(p.Add(a, k[20]))
	F = base.F64_add(base.F64_mul(aJ, bn), base.F64_add(base.F64_mul(aJ, bo), Q))
	ab = base.F64_mul(F, F)
	bp = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	bq = *D(p.Add(a, k[21]))
	br = *D(p.Add(a, k[22]))
	bs = *D(p.Add(a, k[23]))
	ag = base.I64_reinterpret_f64(aI)
	ak = base.I32_wrap_i64(ag) << 4 & 2032
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 9729496, 8)))
	aK = base.F64_add(base.F64_mul(base.F64_mul(ab, ab), base.F64_add(base.F64_mul(F, bp), bq)), base.F64_add(base.F64_mul(ab, base.F64_add(base.F64_mul(F, br), bs)), base.F64_add(bt, F)))
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(ak+i(k[24]))), 0, 8)))
	aN = bw + ag<<45
	if aj != 0 {
		goto w
	}
	bu = Fn11977(m, aK, aN, ag)
	a = m.M
	w = bu
c:
	*D(p.Add(a, v(u(l))+8)) = w
	bv = Fn42322(m, l+8, l1+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto x
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_neg(bv)
	m.G0 = l + 16
	return
m:
	if !(u(R) < 2146435072) {
		s = base.F64_sub(c, c)
		goto a
	}
	aQ = Fn11984(m, c, y)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = *D(p.Add(a, u(y)))
	switch aQ & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	a0 = Fn11985(m, H, G, 1)
	a = m.M
	s = a0
	goto a
A:
	a3 = Fn11982(m, H, G)
	a = m.M
	s = base.F64_neg(a3)
	goto a
z:
	a2 = Fn11985(m, H, G, 1)
	a = m.M
	s = base.F64_neg(a2)
	goto a
y:
	a1 = Fn11982(m, H, G)
	a = m.M
	s = a1
	goto a
g:
	U = aq
	goto h
n:
	if !(4649454526309335039 < v(ac)) {
		ap = Fn11976(m, K)
		a = m.M
		U = base.F64_mul(base.F64_add(ap, base.F64_div(d(1), ap)), d(0.5))
		goto h
	}
	a4 = Fn41794(m, K)
	a = m.M
	aq = a4
	goto g
o:
	if 1071644671 < u(z) {
		goto B
	}
	if u(z+-1048576) < 1044381696 {
		ax = e
		goto l
	}
	f = base.F64_mul(e, e)
	L = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto e
p:
	L = base.F64_div(d(0), base.F64_sub(e, e))
	goto e
l:
	L = ax
	goto e
B:
	ar = d(1)
	b = base.F64_mul(base.F64_sub(ar, base.F64_abs(e)), d(0.5))
	as = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ar))
	x = base.F64_sqrt(b)
	if u(z) < 1072640819 {
		goto C
	}
	at = base.F64_add(base.F64_mul(x, as), x)
	V = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(at, at), d(-6.123233995736766e-17)))
D:
	if ad < 0 {
		goto E
	}
	aw = V
F:
	ax = aw
	goto l
C:
	au = d(0.7853981633974483)
	E = base.F64_reinterpret_i64(base.I64_reinterpret_f64(x) & -4294967296)
	av = base.F64_div(base.F64_sub(b, base.F64_mul(E, E)), base.F64_add(x, E))
	V = base.F64_add(base.F64_sub(base.F64_sub(au, base.F64_add(E, E)), base.F64_sub(base.F64_mul(base.F64_add(x, x), as), base.F64_sub(d(6.123233995736766e-17), base.F64_add(av, av)))), au)
	goto D
E:
	aw = base.F64_neg(V)
	goto F
i:
	X = ay
	goto j
q:
	a5 = Fn41794(m, W)
	a = m.M
	ay = base.F64_mul(base.F64_add(N, N), a5)
	goto i
r:
	X = base.F64_mul(N, base.F64_add(n, base.F64_div(n, base.F64_add(n, d(1)))))
	goto j
s:
	if !(u(S) < 2146435072) {
		t = base.F64_sub(c, c)
		goto b
	}
	aS = Fn11984(m, c, A)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	P = *D(p.Add(a, u(A)))
	switch aS & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	a7 = Fn11982(m, P, O)
	a = m.M
	t = a7
	goto b
I:
	ba = Fn11985(m, P, O, 1)
	a = m.M
	t = ba
	goto b
H:
	a9 = Fn11982(m, P, O)
	a = m.M
	t = base.F64_neg(a9)
	goto b
G:
	a8 = Fn11985(m, P, O, 1)
	a = m.M
	t = base.F64_neg(a8)
	goto b
f:
	aa = Z
	goto k
t:
	if 1071382527 < u(r) {
		goto J
	}
	if 1044381696 <= u(r) {
		g = o
		B = -1
		goto d
	}
	Z = o
	goto f
d:
	Y = base.F64_mul(g, g)
	h = base.F64_mul(Y, Y)
	aD = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aE = base.F64_mul(Y, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(r) {
		goto K
	}
	aa = base.F64_sub(g, base.F64_mul(g, base.F64_add(aD, aE)))
	goto k
J:
	q = base.F64_abs(o)
	if 1072889855 < u(r) {
		goto L
	}
	if 1072037887 < u(r) {
		goto M
	}
	g = base.F64_div(base.F64_add(base.F64_add(q, q), d(-1)), base.F64_add(q, d(2)))
	B = 0
	goto d
L:
	if 1073971199 < u(r) {
		goto N
	}
	g = base.F64_div(base.F64_add(q, d(-1.5)), base.F64_add(base.F64_mul(q, d(1.5)), d(1)))
	B = 2
	goto d
M:
	g = base.F64_div(base.F64_add(q, d(-1)), base.F64_add(q, d(1)))
	B = 1
	goto d
N:
	g = base.F64_div(d(-1), q)
	B = 3
	goto d
K:
	ai = B << 3
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 9826080, 8)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 9826112, 8)))
	aF = base.F64_sub(bf, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(aD, aE)), bg), g))
	if aM < 0 {
		goto O
	}
	aG = aF
P:
	Z = aG
	goto f
O:
	aG = base.F64_neg(aF)
	goto P
u:
	if !(969 <= u(C)) {
		w = d(1)
		goto c
	}
	if u(C) < 1033 {
		aj = 0
		goto v
	}
	if af == -4503599627370496 {
		w = d(0)
		goto c
	}
	if C == 2047 {
		w = base.F64_add(Q, d(1))
		goto c
	}
	if !(-1 < af) {
		bk = Fn9792(m, 0)
		a = m.M
		w = bk
		goto c
	}
	bl = Fn9791(m, 0)
	a = m.M
	w = bl
	goto c
w:
	aL = base.F64_reinterpret_i64(aN)
	w = base.F64_add(base.F64_mul(aL, aK), aL)
	goto c
x:
	return
}
func Fn42501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, e, k, l, n, o, q, f, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	c = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 296)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	e = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10938292
	Fn42502(m, l1, e+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10937828
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	f = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10938780
	Fn42502(m, l1, f+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10938316
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 296)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	o = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 296)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10893948
	w = Fn41872(m, f+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, k, l, n, o, q, r, s i
	var t j
	var w, e d
	f = m.G0
	c = Fn9012(m, 320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10941628
	l = base.AtomicLoad32_8u(m, i(0), i(18375264))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 18375264)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	w = Fn41901(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18375256, 8))) = w
	Fn8949(m, 18375264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = 4
	*I(p.Add(a, v(u(b))+312)) = 14842960
	*J(p.Add(a, v(u(b))+32)) = 0
	*J(p.Add(a, v(u(b))+8)) = 4708598816914276352
	e = *D(p.Add(a, base.MemoryEA(m, 0, 18375256, 8)))
	*D(p.Add(a, v(u(b))+80)) = base.F64_mul(e, d(-39))
	*D(p.Add(a, v(u(b))+72)) = base.F64_mul(e, d(-96))
	Fn42527(m, b+8, b+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10941260
	return b
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn43548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, c, t, w, x, f, g, d, y, z, A i
	var B, C, h, D, E, F, G, H, e, J, K, L, k i
	var N, l, O j
	_, _ = y, B
	n = m.G0
	b = n - 32
	m.G0 = b
	Fn43544(m, b+12, l0, 44, 61, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn43547(m, b+12, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = b + 16
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < J {
		goto d
	}
	K = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
d:
	k = q
e:
	m.G0 = b + 32
	return k
b:
	f = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	if f == 0 {
		goto f
	}
	m.ExcPending = 1
a:
	return 0
c:
	s = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 16
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
f:
	g = i(l)
	m.G0 = b
	d = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 10996100
	*I(p.Add(a, u(d))) = 0
	y = Fn9026(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if A != 1 {
		goto h
	}
	B = Fn9042(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn52178(m, 1105, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 1
	goto e
h:
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
i:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		{
			m.ExcTag = u(E)
			m.ExcVals[0] = v(O)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn43739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, s, t, l, w, x, y, n, g, h, z, A, B, d, e, o i
	var C, f, D, E, F, G, H, b, c, J, K, L, q, r i
	_ = G
	j = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	t = *I(p.Add(a, v(u(l1))+v(k[25])))
	if t < j {
		goto d
	}
	l = l1 + 4604
e:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+x*36)), 0, 4)))
	if l3 != 0 {
		goto f
	}
	n = 16
g:
	g = y + n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 248, 4)))
	if h == 0 {
		q = l2
		r = j
		goto h
	}
	z = Fn43607(m, g, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	b = l2
	c = 0
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 40, 4)))
	m.T0[K].(func(*base.Module, i))(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	q = b
	r = c
h:
	*I(p.Add(a, v(u(g))+248)) = q
	return r
d:
	l = s
	goto e
f:
	n = 280
	goto g
i:
	Fn43651(m, l0, l1, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	d = 1
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	if C != 3 {
		b = e
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 600, 4)))
	if 1597 < f {
		goto j
	}
	if f == 1026 {
		goto b
	}
	if f == 1197 {
		goto b
	}
	b = e
	c = d
	goto a
c:
	return 0
b:
	D = *I(p.Add(a, v(u(l1))+v(k[26])))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if E == 0 {
		b = e
		c = d
		goto a
	}
	F = *I(p.Add(a, v(u(g))+36))
	G = Fn7950(m, F, 1243465, 57)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	b = e
	c = d
	goto a
j:
	if f == 1705 {
		goto b
	}
	if f != 1598 {
		b = e
		c = d
		goto a
	}
	goto b
	goto b
}
func Fn43754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d j
	var f, c, g, k i
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	*I(p.Add(a, u(l0))) = 10997092
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 11000340
	*I(p.Add(a, v(u(l0))+44)) = 0
	*I(p.Add(a, v(u(l0))+40)) = 11000376
	*I(p.Add(a, v(u(l0))+36)) = l1
	*J(p.Add(a, v(u(l0))+24)) = 1095216660480
	*J(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, v(u(l0))+4)) = l0 + 8
	f = 56
	base.MemoryFill(m, l0+f, i(0), f)
	base.MemoryFill(m, l0+136, i(0), i(52))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = c
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*J(p.Add(a, v(u(l0))+188)) = 4294967295
	d = 0
	*J(p.Add(a, v(u(l0))+200)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+220)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = l4
	*I(p.Add(a, v(u(l0))+252)) = l3
	*I(p.Add(a, v(u(l0))+248)) = c
	*J(p.Add(a, v(u(l0))+240)) = d
	g = i(*H(p.Add(a, v(u(l0))+32)))
	k = g&65534 | l2
	*H(p.Add(a, v(u(l0))+32)) = h(k)
	return l0
}
func Fn44159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, r, s, t, w, l, d, x, c, n, e, o, q, y, z i
	var A, C, D i
	var E, F j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	g = -12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4))) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+g)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l2
	if l6 != 0 {
		l = 2
	} else {
		l = 1
	}
	*I(p.Add(a, v(u(l0))+24)) = l
	d = 0
	*I(p.Add(a, v(u(l0))+12)) = d
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 11011844
	c = l0 + w
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = n
	*I(p.Add(a, v(u(l0))+44)) = c + 88
	*I(p.Add(a, v(u(l0))+40)) = c + 40
	*I(p.Add(a, v(u(l0))+16)) = n
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[6]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4528, 8)))
	*J(p.Add(a, v(u(c))+40)) = F
	e = *I(p.Add(a, v(u(l0))+40))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 2))) = h(d)
	*J(p.Add(a, v(u(e))+32)) = 0
	o = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = o
	q = -12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4))) = z
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+q)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+C)), 92, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))) = b(base.B2i32(D != d))
	return l0
}
func Fn44732(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, j, k, l, n, o, d, q, r, s, t, w, x i
	var y, z, e, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013000
	g = base.AtomicLoad32_8u(m, i(0), i(18380616))
	if g&1 != 0 {
		goto b
	}
	h = Fn8947(m, 18380616)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = Fn44744(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18380612, 4))) = k
	Fn8949(m, 18380616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	o = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18380612, 4)))
	*I(p.Add(a, v(u(l0))+4)) = d
	q = base.AtomicLoad32_8u(m, o, i(18380624))
	if q&1 != 0 {
		goto c
	}
	r = Fn8947(m, 18380624)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18380620, 4))) = 64
	Fn8949(m, 18380624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18380620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	y = Fn9063(m, b+12, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	if y != 0 {
		goto d
	}
	c = e
e:
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	m.G0 = b + 16
	return l0
a:
	return 0
d:
	c = 0
	goto e
}
func Fn44993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, l, y, c, n, e, o, z, d, q, r, g, A, C, f i
	var s, t j
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 1))))
	if w&32 != 0 {
		f = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17711084, 4)))
	l = Fn44888(m, x, l1, l1+6544)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	switch l + 1 {
	case 0:
		f = l
		goto a
	default:
	case 2:
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	*I(p.Add(a, v(u(l1))+v(k[27]))) = C | 32
	f = 0
a:
	return f
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if n != 3 {
		d = c
		q = n
		goto d
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = s
	e = 0
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*H(p.Add(a, v(u(c))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+72)) = e
	*I(p.Add(a, v(u(c))+600)) = e
	*I(p.Add(a, v(u(c))+588)) = e
	o = *I(p.Add(a, v(u(l1))+v(k[28])))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	d = o
	q = z
d:
	r = 0
	*B(p.Add(a, v(u(l1))+v(k[29]))) = b(r)
	if q != 0 {
		f = r
		goto a
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = t
	g = 0
	*I(p.Add(a, v(u(d))+588)) = g
	*B(p.Add(a, v(u(d))+76)) = b(g)
	*I(p.Add(a, v(u(d))+72)) = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = t
	return g
b:
	return 0
}
func Fn45104(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, n, o, q, d, r, s, t, w, x, y i
	var z, A, e, f, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014160
	h = base.AtomicLoad32_8u(m, i(0), i(18381528))
	if h&1 != 0 {
		goto b
	}
	j = Fn8947(m, 18381528)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn45159(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18381524, 4))) = l
	Fn8949(m, 18381528)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18381524, 4)))
	*I(p.Add(a, v(u(l0))+4)) = d
	r = base.AtomicLoad32_8u(m, q, i(18381536))
	if r&1 != 0 {
		goto c
	}
	s = Fn8947(m, 18381536)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18381532, 4))) = 64
	Fn8949(m, 18381536)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18381532, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = x
	z = Fn9063(m, b+12, y, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	if z != 0 {
		goto d
	}
	c = e
e:
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	m.G0 = b + 16
	return l0
a:
	return 0
d:
	c = f
	goto e
}
func Fn45105(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, l, n, o, q, r, s, e, t, w, x, y, z, A i
	var C, D, f, g, d i
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014576
	j = base.AtomicLoad32_8u(m, i(0), i(18381544))
	if j&1 != 0 {
		goto b
	}
	l = Fn8947(m, 18381544)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn45161(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18381540, 4))) = o
	Fn8949(m, 18381544)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	s = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18381540, 4)))
	*I(p.Add(a, v(u(l0))+4)) = e
	t = base.AtomicLoad32_8u(m, s, i(18381536))
	if t&1 != 0 {
		goto c
	}
	w = Fn8947(m, 18381536)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	*I(p.Add(a, k[30])) = 64
	Fn8949(m, 18381536)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = 0
	A = *I(p.Add(a, k[30]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = z
	C = Fn9063(m, c+12, A, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+12))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	if C != 0 {
		goto d
	}
	d = f
e:
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	m.G0 = c + 16
	return l0
a:
	return 0
d:
	d = g
	goto e
}
func Fn45493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, d, s, t, e, h, w, j, x, y, b, D, c, k, z i
	var l, E, A, B, n, f, o, F, q, G, C i
	g = l1 - l0
	r = 2
	d = g >> (uint(r) % 32)
	s = l2 - l1
	t = s >> (uint(r) % 32)
	if d == t {
		goto b
	}
	h = t
	j = d
	e = h
	w = j
c:
	x = base.I32_rem_s(w, e)
	if x != 0 {
		h = x
		j = e
		e = h
		w = j
		goto c
	}
	y = l0 + e<<2
d:
	b = y + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = b + g
	l = b
	c = k
	z = l
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = E
	A = 2
	B = (l2 - c) >> (uint(A) % 32)
	if d < B {
		goto f
	}
	n = l0 + (d-B)<<(uint(A)%32)
g:
	if n != b {
		k = n
		l = c
		c = k
		z = l
		goto e
	}
	*I(p.Add(a, u(c))) = D
	if b != l0 {
		y = b
		goto d
	}
	return l0 + s
b:
	if l0 == l1 {
		goto a
	}
	if l1 == l2 {
		goto a
	}
	f = 0
h:
	o = l0 + f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = l1 + f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(o))) = G
	*I(p.Add(a, u(q))) = F
	if o+4 == l1 {
		goto a
	}
	C = 4
	if q+C != l2 {
		f = f + C
		goto h
	}
a:
	return l1
f:
	n = c + g
	goto g
}
func Fn45604(m *base.Module, l0 int32, l1 int32) int32 {
	var k u
	a := m.M
	var J, l, K, L, c, N, n, w, g, x, O, y, d, z, P, o i
	var Q, R, T, A, V, h, e, W, C, q, D, r, X, Y, Z, aa i
	var E, ab, ac, j, f, ad, F, s, G, t, ae, af, H i
	_, _, _ = L, Y, af
	J = m.G0
	l = J - 16
	m.G0 = l
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	L = Fn9559(m, K+4, 0)
	a = m.M
	c = Fn9646(m, l+4, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = l0 + 4
	w = *I(p.Add(a, v(u(l0))+4))
	if w == 0 {
		goto b
	}
	g = w
	x = n
e:
	O = Fn15126(m, g+16, c)
	a = m.M
	y = base.I32_extend8_s(O)
	if y < 0 {
		goto f
	}
	d = g
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(y)>>29)&4)), 0, 4)))
	if z != 0 {
		g = z
		x = d
		goto e
	}
	if d == n {
		goto b
	}
	P = Fn15126(m, c, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(P) {
		o = d
		goto h
	}
b:
	o = n
h:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto i
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
i:
	if o != l0+4 {
		goto j
	}
	A = *I(p.Add(a, v(u(l0))+24))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(V)
	h = A + 4
k:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	C = 0
	q = e & 2147483647
	if q == 1 {
		goto l
	}
	D = e + -1
m:
	if q == 2147483647 {
		goto n
	}
	r = D
o:
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(r)))
	if e != X {
		goto k
	}
	if r != 0 {
		goto c
	}
	if W != 0 {
		goto p
	}
	if -1 < e {
		goto c
	}
p:
	Y = Fn9368(m, h, q)
	a = m.M
c:
	Z = Fn45597(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	H = Z
q:
	m.G0 = l + 16
	return H
a:
	return 0
f:
	d = x
	goto g
j:
	E = *I(p.Add(a, v(u(l0))+24))
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ab)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	j = E + 4
r:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	F = 0
	s = f & 2147483647
	if s == 1 {
		goto s
	}
	G = f + -1
t:
	if s == 2147483647 {
		goto u
	}
	t = G
v:
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(f), base.Ui32(t)))
	if f != ae {
		goto r
	}
	if t != 0 {
		goto d
	}
	if ad != 0 {
		goto w
	}
	if -1 < f {
		goto d
	}
w:
	af = Fn9368(m, j, s)
	a = m.M
d:
	H = ac
	goto q
l:
	D = C
	goto m
n:
	r = C
	goto o
s:
	G = F
	goto t
u:
	t = F
	goto v
}
func Fn45726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, c, k, e, l, n, o, q, f, r, s, t, w, x, y i
	var z i
	var g, A j
	h = m.G0
	d = h - 16
	m.G0 = d
	c = Fn45727(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = e
	*B(p.Add(a, v(u(c))+161)) = b(e)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = g
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901592, 4)))
	*I(p.Add(a, v(u(c))+304)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+316)), 0, 8))) = g
	if l1 == -1 {
		goto b
	}
	n = i(*B(p.Add(a, v(u(c))+160)))
	if n&1 == 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, v(u(c))+161)) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn45728(m, c+304, l2, d+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	f = Fn52206(m, 513, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+184)) = f
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(z)
	*J(p.Add(a, v(u(c))+288)) = 0
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+308)), 0, 4)))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4)))
	Fn9058(m, w)
	a = m.M
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, y)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn45765(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	var C u
	a := m.M
	var D, c, f, E, o, F, G, b, H, q, r, s, g, K, t, d i
	var L, N, w, O, P, Q, h, R, l, S, T, W, x, X, y, n i
	var Y, Z, aa, ab, ac i
	var e, z, ad, A, ae j
	_, _ = G, ab
	D = m.G0
	c = D - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	if l2 != 0 {
		goto a
	}
	f = l1 + 1768
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if E&15 != 0 {
		goto b
	}
	o = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if F == o {
		goto a
	}
b:
	G = Fn9547(m, f, 0)
	a = m.M
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8560, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 8)))
	if e == 0 {
		q = b
		goto c
	}
	z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8)))))
	if z == 0 {
		goto d
	}
	if e < z {
		goto e
	}
d:
	H = *I(p.Add(a, v(u(l1))+v(k[31])))
	q = H
c:
	r = q + 152
	s = base.B2i32(e != 0)
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	K = *I(p.Add(a, v(u(b))+148))
	if u(K) <= u(g) {
		goto g
	}
	t = b + 8
	d = g
h:
	C++
	if C&8191 == 0 {
		base.SpinRelax()
	}
	L = *I(p.Add(a, v(u(b))+8))
	N = *I(p.Add(a, v(u(b))+4))
	if N < 0 {
		goto i
	}
	w = t
j:
	O = *I(p.Add(a, v(u(b))+144))
	P = base.I32_rem_u_s(d, O)
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w+P*136, i(92), 4)))))
	if Q == 0 {
		l = d
		goto k
	}
	h = d + 1
	R = *I(p.Add(a, v(u(b))+148))
	if u(h) < u(R) {
		d = h
		goto h
	}
	l = h
k:
	if l != g {
		goto l
	}
g:
	S = *I(p.Add(a, v(u(b))+144))
	n = S
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	Y = *I(p.Add(a, v(u(l1))+v(k[31])))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4)))
	if n == Z {
		goto n
	}
	aa = *I(p.Add(a, v(u(c))+12))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 120, 8)))
	A = ad
o:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8))), v(A))
p:
	if l2 != 0 {
		goto q
	}
	ab = Fn9550(m, l1+1768)
	a = m.M
q:
	ac = 16
	ae = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8)))))
	m.G0 = c + ac
	return ae
e:
	r = l0 + 24
	s = 0
	goto f
l:
	T = *I(p.Add(a, v(u(b))+8))
	W = *I(p.Add(a, v(u(b))+4))
	if W < 0 {
		goto r
	}
	x = t
s:
	X = *I(p.Add(a, v(u(b))+144))
	y = base.I32_rem_u_s(l+-1, X)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = x + y*136
	n = y
	goto m
i:
	w = L
	goto j
r:
	x = T
	goto s
n:
	if s == 0 {
		goto p
	}
	A = e
	goto o
}
func Fn45980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, l, n, o, q, r, s, t, w, x, y, z, A, g, C i
	var D, h, E, F, e, G, H, J, j, c, K, L, N, O, P, k i
	_, _ = n, r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		goto b
	}
	k = 0
c:
	return k & 1
b:
	if l1 != 0 {
		goto d
	}
	f = 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if l != f {
		goto e
	}
d:
	n = Fn28317(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = Fn28314(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(t)
f:
	C = *I(p.Add(a, u(l0)))
	Fn23920(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h != 0 {
		Fn9016(m, h)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	E = *I(p.Add(a, u(l0)))
	Fn24123(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	j = 0
	*I(p.Add(a, u(l0))) = j
	c = *I(p.Add(a, v(u(l0))+4))
	if c == j {
		goto h
	}
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4))) = c
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4404, 1))) = b(L)
	N = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(N+380)), 0, 4))) = c + 12
	O = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = O
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+4)) = 0
	P = i(*B(p.Add(a, v(u(l0))+8)))
	k = P
	goto c
e:
	w = Fn28316(m, d, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		g = f
		goto i
	}
	y = *I(p.Add(a, u(l0)))
	z = Fn28312(m, y, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
i:
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	goto f
a:
	return 0
}
func Fn47077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46454(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+28))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46454(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+28))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46879(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn46879(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47674(m, G+1680, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn46907(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 36
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46458(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+36))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46458(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+36))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46973(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn46973(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47727(m, G+2160, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn46983(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46442(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46442(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+4))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46871(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn46871(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47539(m, G+240, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn46875(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46444(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+8))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46444(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+8))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46889(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn46889(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47566(m, G+480, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn46893(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46446(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+12))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46446(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+12))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46940(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn46940(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47590(m, G+720, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn46947(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46448(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+16))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46448(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+16))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn47007(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn47007(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47617(m, G+960, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn47011(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 24
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46452(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+24))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46452(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+24))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn47029(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn47029(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47644(m, G+1440, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn47037(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 32
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46456(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+32))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46456(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+32))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46921(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn46921(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47701(m, G+1920, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn46926(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, t, w, e, n, x, f, b, g, y, z, o, q, h, r i
	var j, k, A, s, c, B, C, D, E, F, G, H, J, K i
	_ = E
	d = l1 + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l != 0 {
		e = l
		goto c
	}
	Fn46450(m, l1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+20))
	e = w
c:
	n = l0 + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = e
	b = x
	g = 0
d:
	if f != 0 {
		o = f
		goto e
	}
	Fn46450(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+20))
	o = z
e:
	if b == o+4 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto g
	}
	h = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = r
		goto h
	}
	s = h
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn47060(m, l1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == n {
		goto j
	}
	Fn47060(m, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn47755(m, G+1200, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = K
		b = s
		g = g + 1
		goto d
	}
a:
	return 0
f:
	return g
g:
	j = b
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != A {
		j = k
		goto k
	}
	s = k
	goto i
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	E = Fn47065(m, D, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47490(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, j i
	var w, c, k, F, G, H, J, K, l, x, L, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	j = h
	w = t
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 11027536
	k = 1
	*B(p.Add(a, v(u(c))+80)) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, G)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+40)) = 11027476
	H = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < H {
		goto i
	}
	J = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, J)
	a = m.M
i:
	Fn9018(m, c, 128)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+20))
	l = K
g:
	x = j + 4
	if x != l {
		j = x
		w = l
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+16))
	d = L
e:
	if d == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
j:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
k:
	return l0
d:
	return 0
}
func Fn47723(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var C, q, D, E, c, k, F, l, n, G, r, H, s, t, w, x i
	var d, J, o, K, L, y, e, N, O, P, Q, z, b, R, T, V i
	var W, X, Y, A, f, Z, aa, B, g, ab, ac, h, ad, ae i
	_, _ = C, H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4)))
	q = l0 + 156
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if E == 0 {
		goto a
	}
	c = l0 + 168
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != F {
		goto c
	}
	l = l0 + 164
d:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != G {
		goto d
	}
	r = 2147483647
	H = Fn9368(m, l, r)
	a = m.M
	s = *I(p.Add(a, u(c)))
	if s&r == 0 {
		goto a
	}
	t = s
e:
	w = 0
	Fn9503(m, c, w, t, w)
	a = m.M
	x = *I(p.Add(a, u(c)))
	if x&2147483647 != 0 {
		t = x
		goto e
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	Fn9018(m, d, J-d)
	a = m.M
f:
	o = *I(p.Add(a, v(u(l0))+208))
	if o == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+212)) = o
	Fn9058(m, o)
	a = m.M
g:
	K = *I(p.Add(a, v(u(l0))+116))
	Fn46516(m, l0+112, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = l0 + 96
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46513(m, y, N)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46513(m, y, O)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	P = *I(p.Add(a, v(u(l0))+84))
	Fn46472(m, l0+80, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = l0 + 64
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46512(m, z, R)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46512(m, z, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, W)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
i:
	X = *I(p.Add(a, v(u(l0))+52))
	Fn46466(m, l0+48, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = l0 + 32
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46511(m, A, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46511(m, A, aa)
	a = m.M
	Fn9058(m, f)
	a = m.M
k:
	B = l0 + 16
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn46514(m, B, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn46514(m, B, ac)
	a = m.M
	Fn9058(m, g)
	a = m.M
l:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn46510(m, l0, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn46510(m, l0, ae)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	return l0
b:
	return 0
}
func Fn48884(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, k, l, b, n, o, e, q, r, s, t, w, x, y, f i
	var z, A, B, C, D, E, F, G, g, h i
	var H, K, L, N j
	_ = y
	d = m.G0
	c = Fn52206(m, 64, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 11060672
	b = Fn48790(m, c, 11061024, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 11060948
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11060784
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = o
	e = b + 40
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	if q < 0 {
		goto e
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = H
	h = 48
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4))) = r
f:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = N
d:
	if c != 0 {
		goto g
	}
	g = 0
h:
	return g
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	G = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
e:
	s = *I(p.Add(a, v(u(l0))+40))
	t = *I(p.Add(a, v(u(l0))+44))
	Fn16351(m, e, s, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto f
	}
	x = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = 11061024
	f = *I(p.Add(a, base.MemoryEA(m, 11061024, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 11061024, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = A
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+-20)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 11061024, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 4))) = D
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < E {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, F)
	a = m.M
i:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
g:
	g = c + 32
	goto h
}
func Fn48973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, k, l, n, o, c, q, r, s, t, w, d, x, y i
	var e, z, A, C, f, D i
	var E, F, G j
	_ = x
	g = m.G0
	b = g - 1072
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	E = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	t = i(*B(p.Add(a, v(u(l0))+36)))
	w = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
	if s < 0 {
		goto b
	}
	d = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	x = Fn9424(m, b+48, 53435, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = Fn11138(m, b+36, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < A {
		goto d
	}
	C = *I(p.Add(a, u(l1)))
	Fn9058(m, C)
	a = m.M
d:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l1))) = G
	f = 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4))) = D
	m.G0 = b + 1072
	return
a:
	return
b:
	d = r
	goto c
}
func Fn50245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, g, o, h, q, r, s, b, t, w, e, x, k, l, y i
	var n, z, A, B, c, C, D, E, F, G, H i
	var K, L, N, O j
	_, _ = q, z
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 11021644
	*I(p.Add(a, v(u(l0))+4)) = 11077432
	*I(p.Add(a, u(l0))) = 11077284
	f = 12
	g = Fn48791(m, l0+f, l1+f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 24
	q = Fn48792(m, l0+h, l1+h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = l0 + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 11021644
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = x
	k = 44
	l = Fn48791(m, l0+k, l1+k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = 56
	z = Fn48792(m, l0+n, l1+n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = l3
	*I(p.Add(a, v(u(l0))+72)) = l2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = H
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = O
	return l0
a:
	return 0
c:
	s = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46564(m, g, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46564(m, g, w)
	a = m.M
	Fn46582(m, b+16)
	a = m.M
	Fn9018(m, b, 40)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
b:
	E = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11021644
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn46572(m, l0+24, F)
	a = m.M
	G = *I(p.Add(a, v(u(e))+8))
	Fn46564(m, l0+12, G)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	B = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46564(m, l, C)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46564(m, l, D)
	a = m.M
	Fn46582(m, c+16)
	a = m.M
	Fn9018(m, c, 40)
	a = m.M
f:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
}
func Fn50368(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, q, r, s, f, g, e, t, w, h, l, x, y, z, A i
	var C, D, n, E, F, G, H, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var d, ai, aj j
	_ = s
	o = m.G0
	c = Fn52206(m, 224, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c, i(0), i(224))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 11080456
	s = 11078664
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 11078664, 8, 4)))
	*I(p.Add(a, u(c))) = g
	e = -20
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 11078664, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))) = w
	h = *I(p.Add(a, k[32]))
	*I(p.Add(a, u(c))) = h
	l = -24
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 11078664, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = y
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 11078664, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 4))) = C
	*J(p.Add(a, v(u(c))+8)) = -1
	D = 1
	*B(p.Add(a, v(u(c))+28)) = b(D)
	*J(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	n = *I(p.Add(a, k[33]))
	*I(p.Add(a, u(c))) = n
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 11078664, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 4))) = F
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 11078664, 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 4))) = K
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-28)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, 11078664, 32, 4)))
	*B(p.Add(a, v(u(c))+44)) = b(f)
	*I(p.Add(a, v(u(c))+40)) = 2
	*J(p.Add(a, v(u(c))+32)) = 4294967298
	*I(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 4))) = O
	base.MemoryFill(m, c+48, i(0), i(132))
	d = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+184)) = d
	*I(p.Add(a, v(u(c))+216)) = 11078448
	*I(p.Add(a, u(c))) = 11077980
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 60, 4)))
	ai = m.T0[Q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 56, 4)))
	m.T0[T].(func(*base.Module, i))(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 84, 4)))
	aj = m.T0[W].(func(*base.Module, i) j)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 88, 4)))
	m.T0[Z].(func(*base.Module, i, j))(m, c, aj)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 68, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 72, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, c, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return c
b:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn50814(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, g, k i
	var f, d, e j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	c = l0 + 16
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = f
	*J(p.Add(a, v(u(c))+48)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 8))) = f
	h = 0
	*B(p.Add(a, v(u(c))+96)) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+100)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 1))) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 8))) = f
	base.MemoryFill(m, l0+120, i(0), i(57))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 4))) = g
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 8))) = d
	*B(p.Add(a, v(u(c))+216)) = b(g)
	*J(p.Add(a, v(u(c))+208)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+252)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 8))) = d
	*B(p.Add(a, v(u(c))+272)) = b(g)
	*J(p.Add(a, v(u(c))+264)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+300)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+308)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = d
	*B(p.Add(a, v(u(c))+304)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+329)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+345)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = d
	*B(p.Add(a, v(u(c))+340)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+376)), 0, 8))) = d
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 8))) = e
	k = 0
	*B(p.Add(a, v(u(l0))+464)) = b(k)
	*J(p.Add(a, v(u(l0))+456)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 8))) = e
	*B(p.Add(a, v(u(l0))+496)) = b(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 1))) = b(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+389)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+476)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+484)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+505)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+521)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+552)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+544)), 0, 8))) = e
	base.MemoryFill(m, l0+400, i(0), i(36))
	return l0
}
func Fn51536(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, f, b, s, t, w, x, g, d, y, z i
	var h, c, A, B, C, D, j, e, E, F, G, H, J, K i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11105812
	*I(p.Add(a, u(l0))) = 11105600
	k = Fn51537(m, l0+136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 135, 1))))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+124))
		Fn9058(m, o)
		a = m.M
	}
	q = i(*S(p.Add(a, v(u(l0))+123)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+112))
		Fn9058(m, r)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+80)) = 11021644
	f = l0 + 96
	b = *I(p.Add(a, v(u(l0))+100))
	if b == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, f, s)
		a = m.M
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, f, t)
		a = m.M
		w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < w {
		} else {
			x = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, x)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	g = l0 + 84
	d = *I(p.Add(a, v(u(l0))+88))
	if d == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46564(m, g, y)
		a = m.M
		z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46564(m, g, z)
		a = m.M
		Fn46582(m, d+16)
		a = m.M
		Fn9018(m, d, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+48)) = 11021644
	h = l0 + 64
	c = *I(p.Add(a, v(u(l0))+68))
	if c == 0 {
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, h, A)
		a = m.M
		B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, h, B)
		a = m.M
		C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < C {
		} else {
			D = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, D)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	j = l0 + 52
	e = *I(p.Add(a, v(u(l0))+56))
	if e == 0 {
	} else {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46564(m, j, E)
		a = m.M
		F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46564(m, j, F)
		a = m.M
		Fn46582(m, e+16)
		a = m.M
		Fn9018(m, e, 40)
		a = m.M
	}
	G = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < G {
	} else {
		H = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, H)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11106148
	*I(p.Add(a, u(l0))) = 11106020
	J = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < J {
	} else {
		K = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, K)
		a = m.M
	}
	return l0
}
func Fn51957(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	_, _, _, _, _, _, _ = e, g, n, q, s, w, y
	d = m.G0
	b = d - 64
	m.G0 = b
	base.MemoryCopy(m, b+12, i(11138344), i(44))
	c = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	*I(p.Add(a, v(u(b))+56)) = b + 12
	A = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, u(b))) = A
	e = Fn46662(m, 18389980, b, b+c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 22508, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389996, 8))) = 0
	*I(p.Add(a, k[34])) = 18389996
	n = Fn9255(m, 22509, l, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18390004, 283321)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 22510, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18390016, 413931)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 22511, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn52123(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var s, d, t, w, x, b, y, g, z, A, B, C, D, E, F, G i
	var H, h, J, l, c, K, n, e, o, f, L, N, q i
	var O j
	_, _ = x, N
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18399568, 4)))
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, k[35]))
	q = w
c:
	m.G0 = d + 16
	return q
b:
	x = Fn9559(m, 18399512, 0)
	a = m.M
	b = Fn9782(m, d+4, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	g = Fn52124(m, 18399548, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	if g != 0 {
		goto g
	}
	h = 18399576
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = 18399512
i:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 18399512, 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 18399512, 4, 4)))
	n = 0
	e = c & 2147483647
	if e == 1 {
		goto j
	}
	o = c + -1
k:
	if e == 2147483647 {
		goto l
	}
	f = o
m:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != L {
		goto i
	}
	if f != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
	if -1 < c {
		goto a
	}
n:
	N = Fn9368(m, l, e)
	a = m.M
a:
	q = J
	goto c
e:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < B {
		goto o
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
d:
	return 0
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = H + 8
	goto h
j:
	o = n
	goto k
l:
	f = n
	goto m
}
func Fn52172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, q, r, f, s, t, g, h, d, w, x, y, z, A i
	var B, e, j, k, l, c i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch o + -1 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = base.I32_div_u_s(s*120, i(100))
	g = t + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g
	h = 0
	d = Fn52206(m, g, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d == 0 {
		c = h
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	A = Fn66509(m, d, b+12, l1, y, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l3))) = e
	if A != 0 {
		l = h
		goto e
	}
	j = *I(p.Add(a, u(l2)))
	if u(e) < u(j) {
		goto f
	}
	k = 0
	*I(p.Add(a, u(l3))) = k
	l = k
e:
	Fn9058(m, d)
	a = m.M
	c = l
a:
	m.G0 = b + 16
	return c
c:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	c = f
	goto a
d:
	q = Fn52170(m, l0+4, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
b:
	return 0
f:
	*I(p.Add(a, u(l2))) = e
	*I(p.Add(a, u(l3))) = j
	c = d
	goto a
}
func Fn52236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, A, c, j, C, e, q, r, D, E, F, g, d, G, s, H i
	var h, l, n, t, w, J, K, L, N, f, x, O, y, P, Q, R i
	var S, z i
	_, _ = K, R
	o = 0
	A = m.G0
	c = A - 144
	m.G0 = c
	j = Fn9289(m, l1, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	e = o
e:
	q = l0 + e
	if e == 511 {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	if r != 0 {
		e = e + 1
		goto e
	}
g:
	Fn9058(m, j)
	a = m.M
	z = 0
h:
	m.G0 = c + 144
	return z
d:
	E = m.G1
	F = m.G4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+496)), 0, 4))) = g
	if l2&16 == 0 {
		goto i
	}
	d = c + 16
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	s = g + -120
	if 89 < u(s) {
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11141184, 4)))
	h = d
	l = H
	n = 127
k:
	if n == 0 {
		goto l
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		h = h + w
		l = l + w
		n = n + -1
		goto k
	}
b:
	L = i(*B(p.Add(a, u(d))))
	if L == 0 {
		goto m
	}
	N = Fn9471(m, d, 276951)
	a = m.M
	if N != 0 {
		goto c
	}
m:
	f = 0
n:
	x = d + f
	if 127 == f {
		goto o
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[36]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(O)
	y = f + 1
	if y != 14 {
		f = y
		goto n
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 26, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	R = Fn52134(m, l0, l1, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		z = -1
		goto h
	}
a:
	return 0
f:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(D)
	goto g
j:
	K = Fn9475(m, g, d, 128)
	a = m.M
	goto b
l:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(J)
	goto b
o:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(P)
	goto c
}
func Fn52501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, o, q, r, s, t, e, f, g, b, w, x, y, z, A i
	var B, C, h, D, k, E, l, F i
	var n, G, H, K j
	_ = x
	c = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	*I(p.Add(a, v(u(l0))+16)) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = n
	d = l0 + 24
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < 0 {
		goto b
	}
	G = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = G
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = q
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto d
	}
	g = f
	b = e + 8
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	x = Fn52496(m, l0, g, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h != 0 {
		g = h
		b = b + 8
		goto e
	}
d:
	return l0
a:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn52466(m, l0, E)
	a = m.M
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if l == k {
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, l, F<<2)
	a = m.M
g:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
b:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
f:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < A {
		goto h
	}
	B = *I(p.Add(a, v(u(l0))+24))
	C = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, B, C&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn52634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, c, t, w, x, g, h, k, e, l, n, o, y, q, f i
	var r i
	var z j
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = 0
	*I(p.Add(a, u(c))) = 11010180
	w = i(*B(p.Add(a, v(u(c))+82)))
	if w != 1 {
		goto c
	}
	z = *J(p.Add(a, v(u(c))+72))
	if 3 < v(z) {
		goto d
	}
	f = 276821
b:
	*I(p.Add(a, v(u(c))+32)) = f
	r = f
e:
	*B(p.Add(a, v(u(c))+82)) = b(base.B2i32(r == 0))
c:
	m.G0 = d + 16
	return c
a:
	return 0
d:
	x = *I(p.Add(a, v(u(c))+24))
	g = *I(p.Add(a, v(u(c))+12))
	h = *I(p.Add(a, v(u(c))+8))
	k = x - g + h
	if u(g) < u(h) {
		goto f
	}
	e = k
g:
	*I(p.Add(a, v(u(c))+96)) = e
	if e != 0 {
		goto h
	}
	f = 468236
	goto b
f:
	e = 0
	goto g
h:
	if u(e) < 512 {
		n = k
		goto i
	}
	l = 511
	*I(p.Add(a, v(u(c))+96)) = l
	n = l
i:
	o = Fn52581(m, c+8, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = o
	q = *I(p.Add(a, v(u(c))+32))
	if o|q != 0 {
		r = q
		goto e
	}
	f = 78446
	goto b
}
func Fn52681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, w, x, y, e, z, A, C, D, c, E, h, k, d, F i
	var G, l, n, o, H, K, q, L, r, s i
	var N, t, O j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	g = -12
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 4))) = x
	y = *I(p.Add(a, u(l0)))
	e = y + g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 82, 1))))
	if A != 1 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	N = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	D = *I(p.Add(a, u(e)))
	c = l0 + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = *I(p.Add(a, v(u(c))+8))
	t = N + base.I64_extend_i32_s(E-h) + 1
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(t) < v(O) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 163862
c:
	k = *I(p.Add(a, u(e)))
	d = l0 + k
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if F != 0 {
		r = k
		s = 0
		goto d
	}
	G = *I(p.Add(a, v(u(d))+24))
	l = *I(p.Add(a, v(u(d))+12))
	n = *I(p.Add(a, v(u(d))+8))
	if u(l) < u(n) {
		goto e
	}
	o = G - l + n
f:
	Fn52661(m, d+8, l0+4, o, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	K = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K+-12)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 32, 4)))
	r = q
	s = base.B2i32(L == 0)
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 82, 1))) = b(s)
a:
	return l0
b:
	*I(p.Add(a, v(u(c))+12)) = h + base.I32_wrap_i64(t)
	goto c
e:
	o = 0
	goto f
g:
	return 0
}
func Fn53278(m *base.Module, l0 int32) {
	a := m.M
	var q, b, l, r, s, n, c, d, e, f, g, o, h, t, w, x i
	var y, z, A i
	var C j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	l = *I(p.Add(a, u(l0)))
	if u(l+51200015) < 399999 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
		if l == r {
		} else {
			s = 0
			n = *I(p.Add(a, k[37]))
			if n == s {
			} else {
				base.MemoryFill(m, b, i(0), n)
			}
		}
	}
	c = *I(p.Add(a, v(u(l0))+4))
	d = 24
	e = 65280
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c<<(uint(d)%32) | c&e<<(uint(f)%32) | (i(u(c)>>(uint(f)%32))&e | i(u(c)>>(uint(d)%32)))
	g = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 4))) = g<<(uint(d)%32) | g&e<<(uint(f)%32) | (i(u(g)>>(uint(f)%32))&e | i(u(g)>>(uint(d)%32)))
	if q == 0 {
	} else {
		o = i(*B(p.Add(a, v(u(l0))+73)))
		if o != 0 {
			h = i(512) << (uint(o) % 32)
		} else {
			h = 0
		}
		if h == 0 {
		} else {
			t = *I(p.Add(a, v(u(l0))+64))
			base.MemoryFill(m, t, i(0), h)
		}
		w = *I(p.Add(a, v(u(l0))+64))
		x = *I(p.Add(a, v(u(b))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = x
		y = *I(p.Add(a, v(u(l0))+64))
		z = *I(p.Add(a, v(u(b))+34))
		*I(p.Add(a, base.MemoryEA(m, v(u(y)), 34, 4))) = z
		A = *I(p.Add(a, v(u(l0))+64))
		C = *J(p.Add(a, v(u(b))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = C
	}
	return
}
func Fn53409(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, c, w, e, f, h, j, x, l, n, o, q, g, b, y i
	var r, z, A, s, B, C, D, E, F, G, H i
	_ = G
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = t + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn53366(m, b, 3539)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = Fn53401(m, b, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	s = -1
e:
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(B))
	C = base.AtomicLoad32_8u(m, b, i(116))
	if C != 1 {
		goto f
	}
	D = 0
	base.AtomicStore32_8(m, b, i(116), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = H + 1
f:
	return s
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = w + l0&63<<2
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto g
	}
	l = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 2
	if l != 0 {
		goto i
	}
	q = n + l0&63<<(uint(o)%32)
j:
	g = q
	goto b
g:
	h = Fn9494(m, f, l0, (e-f)>>2)
	a = m.M
	if h != 0 {
		goto k
	}
	j = e
l:
	x = *I(p.Add(a, v(u(c))+4))
	l = base.B2i32(j != x)
	goto h
k:
	j = h
	goto l
i:
	q = n + l0&3<<(uint(o)%32) + 256
	goto j
a:
	return 0
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	s = A
	goto e
}
func Fn53871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, d, h, k, l, n, o, e, c, q, r, f, s, t, w i
	var x j
	g = m.G0
	b = g - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	if l2&(l2+-1) != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if l == d {
		goto d
	}
	n = Fn9055(m, l2*72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = n
	e = l2
	c = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 117
	*I(p.Add(a, v(u(b))+8)) = 513132
	q = *I(p.Add(a, v(u(l0))+48))
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = x
	Fn58606(m, q+c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		c = c + 72
		goto e
	}
	*I(p.Add(a, v(u(l0))+44)) = l2
	m.G0 = b + 16
	return
d:
	Fn58989(m, 842639, 513132, 111)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1429243, 513132, 107)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1083620, 513132, 106)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53900(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var c, d, O, P, Q, R, S, T, U, V, W, s, X, Y, Z, aa j
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	var ar, as, at, au, av, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF j
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, z, aS, aT, A, C, D, E, aU, aV, F, G, H, aW, e i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, n i
	var g, k, bc, bd, be, bf, bg, bh, bi, w, o, f, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, q, h, l, by, bz i
	var bA, bB, bC, bD, bE, x, r, bF, K, bG, bH, bI, bJ, y, bK, L i
	var bL, N i
	c = l1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	z = m.T0[aR].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	A = -3
	if u(A) < u(aT+A) {
		goto h
	}
	C = *I(p.Add(a, v(u(l3))+552))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 520, 4)))
	if u(z+D+23) < 513 {
		F = C
		G = D
		goto i
	}
	E = Fn53450(m, l3+544)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 520, 4)))
	F = E
	G = aV
i:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	H = F + G
	aW = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(aW)
	e = H + 1
	if 4294967295 < v(c) {
		goto j
	}
	if 127 < v(c) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
	o = 1
a:
	f = e + o
	if 4294967295 < v(d) {
		goto l
	}
	if 127 < v(d) {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	r = 1
b:
	bF = *I(p.Add(a, v(u(l3))+1096))
	*I(p.Add(a, v(u(l3))+1096)) = bF + 1
	K = f + r
	bG = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i, i, i) i)(m, l0, l2, K, z)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(l3))+552))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 520, 4)))
	L = K + bI - y
	*I(p.Add(a, v(u(y))+520)) = L
	bL = *I(p.Add(a, v(u(l3))+560))
	N = -16777217
	*I(p.Add(a, v(u(l3))+560)) = bL - bK&N + L&N
h:
	return
g:
	return
j:
	a4 = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(a4)
	s = j(v(c) >> 32)
	if 549755813887 < v(c) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(s)
	n = 2
c:
	g = e + n
	k = base.I32_wrap_i64(c)
	if 127 < u(k) {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(c)
	w = 1
d:
	o = w + n
	goto a
k:
	if !(16383 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(c)
		aX = i(u(base.I32_wrap_i64(c))>>8) | 128
		*B(p.Add(a, u(e))) = b(aX)
		o = 2
		goto a
	}
	if !(2097151 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(c)
		O = j(v(c) >> 8)
		*B(p.Add(a, v(u(e))+1)) = b(O)
		aY = i(u(base.I32_wrap_i64(c))>>16) | 192
		*B(p.Add(a, u(e))) = b(aY)
		o = 3
		goto a
	}
	if !(268435455 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(c)
		P = j(v(c) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(P)
		Q = j(v(c) >> 16)
		*B(p.Add(a, v(u(e))+1)) = b(Q)
		aZ = i(u(base.I32_wrap_i64(c))>>24) | 224
		*B(p.Add(a, u(e))) = b(aZ)
		o = 4
		goto a
	}
	if !(v(c) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(c)
		a0 = i(u(base.I32_wrap_i64(c))>>8) & 251
		*B(p.Add(a, u(e))) = b(a0)
		o = 2
		goto a
	}
	if !(v(c) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(c)
		R = j(v(c) >> 8)
		*B(p.Add(a, v(u(e))+1)) = b(R)
		a1 = i(u(base.I32_wrap_i64(c))>>16) & 253
		*B(p.Add(a, u(e))) = b(a1)
		o = 3
		goto a
	}
	if !(v(c) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(c)
		a2 = 254
		*B(p.Add(a, u(e))) = b(a2)
		S = j(v(c) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(S)
		T = j(v(c) >> 16)
		*B(p.Add(a, v(u(e))+1)) = b(T)
		o = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
	a3 = 240
	*B(p.Add(a, u(e))) = b(a3)
	U = j(v(c) >> 8)
	*B(p.Add(a, v(u(e))+3)) = b(U)
	V = j(v(c) >> 16)
	*B(p.Add(a, v(u(e))+2)) = b(V)
	W = j(v(c) >> 24)
	*B(p.Add(a, v(u(e))+1)) = b(W)
	o = 5
	goto a
n:
	if !(70368744177663 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(s)
		a5 = base.I32_wrap_i64(j(v(c)>>40)) | 128
		*B(p.Add(a, v(u(e))+1)) = b(a5)
		n = 3
		goto c
	}
	if !(9007199254740991 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(s)
		X = j(v(c) >> 40)
		*B(p.Add(a, v(u(e))+2)) = b(X)
		a6 = base.I32_wrap_i64(j(v(c)>>48)) | 192
		*B(p.Add(a, v(u(e))+1)) = b(a6)
		n = 4
		goto c
	}
	if !(1152921504606846975 < v(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(s)
		Y = j(v(c) >> 40)
		*B(p.Add(a, v(u(e))+3)) = b(Y)
		Z = j(v(c) >> 48)
		*B(p.Add(a, v(u(e))+2)) = b(Z)
		a7 = base.I32_wrap_i64(j(v(c)>>56)) | 224
		*B(p.Add(a, v(u(e))+1)) = b(a7)
		n = 5
		goto c
	}
	if !(v(c) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(s)
		a8 = base.I32_wrap_i64(j(v(c)>>40)) & 251
		*B(p.Add(a, v(u(e))+1)) = b(a8)
		n = 3
		goto c
	}
	if !(v(c) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(s)
		aa = j(v(c) >> 40)
		*B(p.Add(a, v(u(e))+2)) = b(aa)
		a9 = base.I32_wrap_i64(j(v(c)>>48)) & 253
		*B(p.Add(a, v(u(e))+1)) = b(a9)
		n = 4
		goto c
	}
	if !(v(c) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(s)
		ba = 254
		*B(p.Add(a, v(u(e))+1)) = b(ba)
		ab = j(v(c) >> 40)
		*B(p.Add(a, v(u(e))+3)) = b(ab)
		ac = j(v(c) >> 48)
		*B(p.Add(a, v(u(e))+2)) = b(ac)
		n = 5
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(s)
	bb = 240
	*B(p.Add(a, v(u(e))+1)) = b(bb)
	ad = j(v(c) >> 40)
	*B(p.Add(a, v(u(e))+4)) = b(ad)
	ae = j(v(c) >> 48)
	*B(p.Add(a, v(u(e))+3)) = b(ae)
	af = j(v(c) >> 56)
	*B(p.Add(a, v(u(e))+2)) = b(af)
	n = 6
	goto c
o:
	if !(16383 < u(k)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(c)
		bc = i(u(k)>>8) | 128
		*B(p.Add(a, u(g))) = b(bc)
		w = 2
		goto d
	}
	if !(2097151 < u(k)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(c)
		ag = j(v(c) >> 8)
		*B(p.Add(a, v(u(g))+1)) = b(ag)
		bd = i(u(k)>>16) | 192
		*B(p.Add(a, u(g))) = b(bd)
		w = 3
		goto d
	}
	if !(268435455 < u(k)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(c)
		ah = j(v(c) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(ah)
		ai = j(v(c) >> 16)
		*B(p.Add(a, v(u(g))+1)) = b(ai)
		be = i(u(k)>>24) | 224
		*B(p.Add(a, u(g))) = b(be)
		w = 4
		goto d
	}
	if !(u(k) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(c)
		bf = i(u(k)>>8) & 251
		*B(p.Add(a, u(g))) = b(bf)
		w = 2
		goto d
	}
	if !(u(k) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(c)
		aj = j(v(c) >> 8)
		*B(p.Add(a, v(u(g))+1)) = b(aj)
		bg = i(u(k)>>16) & 253
		*B(p.Add(a, u(g))) = b(bg)
		w = 3
		goto d
	}
	if !(u(k) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(c)
		bh = 254
		*B(p.Add(a, u(g))) = b(bh)
		ak = j(v(c) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(ak)
		al = j(v(c) >> 16)
		*B(p.Add(a, v(u(g))+1)) = b(al)
		w = 4
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(c)
	bi = 240
	*B(p.Add(a, u(g))) = b(bi)
	am = j(v(c) >> 8)
	*B(p.Add(a, v(u(g))+3)) = b(am)
	an = j(v(c) >> 16)
	*B(p.Add(a, v(u(g))+2)) = b(an)
	ao = j(v(c) >> 24)
	*B(p.Add(a, v(u(g))+1)) = b(ao)
	w = 5
	goto d
l:
	bq = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bq)
	t = j(v(d) >> 32)
	if 549755813887 < v(d) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(t)
	q = 2
e:
	h = f + q
	l = base.I32_wrap_i64(d)
	if 127 < u(l) {
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(d)
	x = 1
f:
	r = x + q
	goto b
m:
	if !(16383 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		bj = i(u(base.I32_wrap_i64(d))>>8) | 128
		*B(p.Add(a, u(f))) = b(bj)
		r = 2
		goto b
	}
	if !(2097151 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(d)
		ap = j(v(d) >> 8)
		*B(p.Add(a, v(u(f))+1)) = b(ap)
		bk = i(u(base.I32_wrap_i64(d))>>16) | 192
		*B(p.Add(a, u(f))) = b(bk)
		r = 3
		goto b
	}
	if !(268435455 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(d)
		aq = j(v(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(aq)
		ar = j(v(d) >> 16)
		*B(p.Add(a, v(u(f))+1)) = b(ar)
		bl = i(u(base.I32_wrap_i64(d))>>24) | 224
		*B(p.Add(a, u(f))) = b(bl)
		r = 4
		goto b
	}
	if !(v(d) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		bm = i(u(base.I32_wrap_i64(d))>>8) & 251
		*B(p.Add(a, u(f))) = b(bm)
		r = 2
		goto b
	}
	if !(v(d) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(d)
		as = j(v(d) >> 8)
		*B(p.Add(a, v(u(f))+1)) = b(as)
		bn = i(u(base.I32_wrap_i64(d))>>16) & 253
		*B(p.Add(a, u(f))) = b(bn)
		r = 3
		goto b
	}
	if !(v(d) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(d)
		bo = 254
		*B(p.Add(a, u(f))) = b(bo)
		at = j(v(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(at)
		au = j(v(d) >> 16)
		*B(p.Add(a, v(u(f))+1)) = b(au)
		r = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(d)
	bp = 240
	*B(p.Add(a, u(f))) = b(bp)
	av = j(v(d) >> 8)
	*B(p.Add(a, v(u(f))+3)) = b(av)
	aw = j(v(d) >> 16)
	*B(p.Add(a, v(u(f))+2)) = b(aw)
	ax = j(v(d) >> 24)
	*B(p.Add(a, v(u(f))+1)) = b(ax)
	r = 5
	goto b
p:
	if !(70368744177663 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(t)
		br = base.I32_wrap_i64(j(v(d)>>40)) | 128
		*B(p.Add(a, v(u(f))+1)) = b(br)
		q = 3
		goto e
	}
	if !(9007199254740991 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(t)
		ay = j(v(d) >> 40)
		*B(p.Add(a, v(u(f))+2)) = b(ay)
		bs = base.I32_wrap_i64(j(v(d)>>48)) | 192
		*B(p.Add(a, v(u(f))+1)) = b(bs)
		q = 4
		goto e
	}
	if !(1152921504606846975 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(t)
		az = j(v(d) >> 40)
		*B(p.Add(a, v(u(f))+3)) = b(az)
		aA = j(v(d) >> 48)
		*B(p.Add(a, v(u(f))+2)) = b(aA)
		bt = base.I32_wrap_i64(j(v(d)>>56)) | 224
		*B(p.Add(a, v(u(f))+1)) = b(bt)
		q = 5
		goto e
	}
	if !(v(d) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(t)
		bu = base.I32_wrap_i64(j(v(d)>>40)) & 251
		*B(p.Add(a, v(u(f))+1)) = b(bu)
		q = 3
		goto e
	}
	if !(v(d) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(t)
		aB = j(v(d) >> 40)
		*B(p.Add(a, v(u(f))+2)) = b(aB)
		bv = base.I32_wrap_i64(j(v(d)>>48)) & 253
		*B(p.Add(a, v(u(f))+1)) = b(bv)
		q = 4
		goto e
	}
	if !(v(d) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(t)
		bw = 254
		*B(p.Add(a, v(u(f))+1)) = b(bw)
		aC = j(v(d) >> 40)
		*B(p.Add(a, v(u(f))+3)) = b(aC)
		aD = j(v(d) >> 48)
		*B(p.Add(a, v(u(f))+2)) = b(aD)
		q = 5
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))) = b(t)
	bx = 240
	*B(p.Add(a, v(u(f))+1)) = b(bx)
	aE = j(v(d) >> 40)
	*B(p.Add(a, v(u(f))+4)) = b(aE)
	aF = j(v(d) >> 48)
	*B(p.Add(a, v(u(f))+3)) = b(aF)
	aG = j(v(d) >> 56)
	*B(p.Add(a, v(u(f))+2)) = b(aG)
	q = 6
	goto e
q:
	if !(16383 < u(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))) = b(d)
		by = i(u(l)>>8) | 128
		*B(p.Add(a, u(h))) = b(by)
		x = 2
		goto f
	}
	if !(2097151 < u(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(d)
		aH = j(v(d) >> 8)
		*B(p.Add(a, v(u(h))+1)) = b(aH)
		bz = i(u(l)>>16) | 192
		*B(p.Add(a, u(h))) = b(bz)
		x = 3
		goto f
	}
	if !(268435455 < u(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))) = b(d)
		aI = j(v(d) >> 8)
		*B(p.Add(a, v(u(h))+2)) = b(aI)
		aJ = j(v(d) >> 16)
		*B(p.Add(a, v(u(h))+1)) = b(aJ)
		bA = i(u(l)>>24) | 224
		*B(p.Add(a, u(h))) = b(bA)
		x = 4
		goto f
	}
	if !(u(l) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))) = b(d)
		bB = i(u(l)>>8) & 251
		*B(p.Add(a, u(h))) = b(bB)
		x = 2
		goto f
	}
	if !(u(l) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(d)
		aK = j(v(d) >> 8)
		*B(p.Add(a, v(u(h))+1)) = b(aK)
		bC = i(u(l)>>16) & 253
		*B(p.Add(a, u(h))) = b(bC)
		x = 3
		goto f
	}
	if !(u(l) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))) = b(d)
		bD = 254
		*B(p.Add(a, u(h))) = b(bD)
		aL = j(v(d) >> 8)
		*B(p.Add(a, v(u(h))+2)) = b(aL)
		aM = j(v(d) >> 16)
		*B(p.Add(a, v(u(h))+1)) = b(aM)
		x = 4
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))) = b(d)
	bE = 240
	*B(p.Add(a, u(h))) = b(bE)
	aN = j(v(d) >> 8)
	*B(p.Add(a, v(u(h))+3)) = b(aN)
	aO = j(v(d) >> 16)
	*B(p.Add(a, v(u(h))+2)) = b(aO)
	aP = j(v(d) >> 24)
	*B(p.Add(a, v(u(h))+1)) = b(aP)
	x = 5
	goto f
}
func Fn53920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, d, f, g, s, h, A, B, j, c, e, C, D, k, t i
	var E, l, w, F, x, n, y, o, q, G, r i
	_ = A
	z = m.G0
	b = z - 16
	m.G0 = b
	if l0 == l1 {
		goto b
	}
	d = l0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if g == 0 {
		j = f
		goto d
	}
	s = g + 188
	h = Fn53955(m, s, b+12)
	a = m.M
	if h != g+192 {
		goto e
	}
f:
	B = *I(p.Add(a, v(u(b))+12))
	j = B
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	if c == 0 {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn53930(m, c, C)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn53930(m, c, D)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	Fn9058(m, c)
	a = m.M
g:
	k = *I(p.Add(a, u(j)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	Fn59059(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	l = t
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn59057(m, k, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto j
	}
i:
	x = *I(p.Add(a, v(u(d))+4))
	if x == 0 {
		goto k
	}
	n = x
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if y != 0 {
		n = y
		goto l
	}
	r = n
m:
	if r != l1 {
		d = r
		goto c
	}
b:
	m.G0 = b + 16
	return
e:
	A = Fn53928(m, s, h)
	a = m.M
	Fn9058(m, h)
	a = m.M
	goto f
a:
	return
k:
	o = d
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != G {
		o = q
		goto n
	}
	r = q
	goto m
}
func Fn54283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, s, t, e, w, j, x, k, y, b, f, z, A, l, n, C i
	var D, o, q, E, c, g, F, G, r, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l3 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	e = s + l1*40
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if w&64 == 0 {
		goto f
	}
	j = -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = x & 1023
	if k == 0 {
		d = j
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	b = y
	f = 0
g:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 2))))
	if z&4095 != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if A != e {
		goto b
	}
	return f
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	e = t + l1*24
	goto e
c:
	return g
a:
	return d
f:
	n = -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if D&4 != 0 {
		goto h
	}
	o = 10
i:
	q = i(u(C)>>(uint(o)%32)) & 1023
	if q == 0 {
		d = n
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = E
	g = 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != F {
		goto k
	}
	if l2 != 0 {
		goto c
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	if G&4095 == 0 {
		goto c
	}
k:
	r = g + 1
	if q != r {
		c = c + 12
		g = r
		goto j
	}
	d = n
	goto a
b:
	l = f + 1
	if k != l {
		b = b + 12
		f = l
		goto g
	}
	d = j
	goto a
h:
	o = 20
	goto i
}
func Fn54376(m *base.Module, l0 int32) {
	a := m.M
	var s, b, g, t, h, k, c, f, d, w, x, l, y, n, z, o i
	var e, q, A, C, D, r i
	var E j
	s = m.G0
	b = s - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if t&64 == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(g))+4))
	if h == 0 {
		goto a
	}
	k = 0
	c = k
	f = k
d:
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		e = c
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if w&4 == 0 {
		e = c
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	l = x + f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 2))))
	if z&4095 != 0 {
		goto e
	}
	o = n & 32767
f:
	e = o
b:
	q = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 156
	*I(p.Add(a, v(u(b))+8)) = 340804
	E = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = E
	Fn57954(m, d, q, e, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+e<<2+12)), 0, 4)))
	if C&1073741824 == 0 {
		goto g
	}
	Fn54378(m, l0, c, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
g:
	r = c + 1
	if h != r {
		c = r
		f = f + 12
		goto d
	}
a:
	m.G0 = b + 16
	return
e:
	o = i(u(n) >> 16)
	goto f
c:
	return
}
func Fn54495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, c, k, e, l, n, f, o, q, r, g, s, t, w, d i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O j
	_, _, _, _, _, _, _, _, _ = l, q, t, y, B, D, F, J, L
	h = m.G0
	b = h - 160
	m.G0 = b
	c = Fn52838(m, b+8, 1, 13051)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	e = c + 4
	l = Fn9639(m, e, 1513821, 9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = Fn59032(m, e, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, f, 1527349, 5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn59032(m, f, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, g, 1510787, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = Fn54261(m, g, l0+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, d, 1524434, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	B = Fn54262(m, d, A+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	D = Fn9639(m, d, 1518777, 19)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8123(m, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	L = Fn59015(m, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 160
		return
	}
b:
	return
a:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = Fn59015(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
}
func Fn54776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, e, c, l, n, d, f, o, g, q, r, h, s, t i
	var w i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto d
	}
	c = Fn58997(m, 16, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 23250
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	*I(p.Add(a, v(u(l0))+16)) = c
	if l2 != 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 0 {
		goto b
	}
	d = 0
f:
	f = Fn54778(m, l0, l1, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	g = f + d
	q = *I(p.Add(a, v(u(l0))+4))
	if u(q) <= u(g) {
		goto b
	}
	d = g
	goto f
d:
	Fn58989(m, 90348, 505868, 4860)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 131340, 505868, 4859)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 16
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if l1 != 0 {
		goto h
	}
	h = l0
i:
	*I(p.Add(a, v(u(b))+8)) = h
	Fn54779(m, l0, l2, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	Fn58989(m, 1084261, 505868, 4877)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = l1
	goto i
}
func Fn54974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, O, b, w, x, c, h, k, P, j, y, z, l, d, n, e i
	var g, A, B, C, D, o, Q, R, E, F, G, S, H, q, T, J i
	var f, U, r, K, V, L, s, N i
	t = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = b + 4
	*I(p.Add(a, v(u(b))+8)) = x
	*I(p.Add(a, v(u(b))+4)) = x
	if w == l0 {
		J = t
		goto d
	}
	c = w
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != P {
		H = h
		goto a
	}
	if h != l0 {
		goto f
	}
	d = h
	n = 1
b:
	e = b + 4
	if c == d {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == l0 {
		goto h
	}
	if c != g {
		goto i
	}
	o = 1
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = Q - o
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = R + o
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	F = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(c))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = c
	*I(p.Add(a, u(e))) = g
	*I(p.Add(a, v(u(g))+4)) = e
g:
	if n != 0 {
		H = d
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = S
k:
	if q != l0 {
		c = q
		goto e
	}
	T = *I(p.Add(a, v(u(b))+12))
	J = T
d:
	f = b + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if U == 0 {
		goto c
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	r = *I(p.Add(a, v(u(f))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = *I(p.Add(a, u(f)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = K
	if r == f {
		goto c
	}
	s = r
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn9058(m, s)
	a = m.M
	if N != f {
		s = N
		goto l
	}
c:
	m.G0 = b + 16
	return J
a:
	q = H
	goto k
f:
	j = h
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	z = base.B2i32(y == k)
	if y != k {
		d = j
		n = z
		goto b
	}
	l = *I(p.Add(a, v(u(j))+4))
	if l != l0 {
		j = l
		goto m
	}
	d = l
	n = z
	goto b
i:
	A = 1
	B = c
n:
	C = A + 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if D != g {
		A = C
		B = D
		goto n
	}
	o = C
	goto j
}
func Fn55074(m *base.Module, l0 int32, l1 int64) {
	b := m.M
	var e, a, f, g, h, k, l, n, o, q, c, r, s, t, w, d i
	var x, y, z i
	var A j
	_, _ = g, l
	e = m.G0
	a = e - 96
	m.G0 = a
	Fn55075(m, l0, l1, a+16, 58)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn57587(m, a+16, a+95, a+88)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 95, 1))))
	if k != 1 {
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 11158460
	*I(p.Add(b, v(u(a))+8)) = 23324
	*I(p.Add(b, u(a))) = 23325
	l = Fn57597(m, a+16, a, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	w = *I(p.Add(b, v(u(a))+12))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	if d == 0 {
		goto b
	}
	x = *I(p.Add(b, u(a)))
	m.T0[d].(func(*base.Module, i))(m, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
b:
	m.G0 = a + 96
	return
a:
	return
c:
	o = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	if c == 0 {
		goto e
	}
	r = *I(p.Add(b, u(a)))
	m.T0[c].(func(*base.Module, i))(m, r)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, d, q, r, s, f, e, g, t, h, w, x, y, z i
	var A, B, C, D, E, k, F, G, H, K, L, N, O, l, P, n i
	var Q j
	o = m.G0
	b = o - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = r + f*20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	h = f << 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = w
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = 346
	*I(p.Add(a, v(u(b))+20)) = 511192
	Q = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = Q
	B = Fn59087(m, g, z, 0, -1, b+8, b+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = B
	D = *I(p.Add(a, v(u(d))+4))
	E = *I(p.Add(a, v(u(b))+28))
	k = Fn54055(m, e, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 10 {
		n = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	H = *I(p.Add(a, v(u(l1))+28))
	K = Fn55428(m, G, H, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	l = O + h
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = P + 1
	n = K
b:
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn55550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, c, r, d, s, t, w, x, y, z, A, C, D, g, E i
	var h, k, F, l, G, e, n, H, o i
	var J j
	_, _, _ = t, y, A
	f = 0
	q = m.G0
	c = q - 160
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18409548, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(r != f))
	if l1 == f {
		goto c
	}
	d = Fn52838(m, c+8, 3, 13458)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	t = Fn9639(m, d+4, 269434, 47)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = Fn59015(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if g != 0 {
		k = g
		goto e
	}
	E = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if h == 0 {
		goto b
	}
	k = h
e:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(6288), 4)))))
	if F == 0 {
		goto b
	}
	e = 1317
f:
	n = 0
	Fn52178(m, e, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = e
g:
	m.G0 = c + 160
	return o
a:
	return 0
d:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn59015(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
b:
	l = 0
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18409552), 4)))))
	if G != 2 {
		o = l
		goto g
	}
	e = 3633
	goto f
}
func Fn55558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, f, c, k, q, r, s, t, w, x, y, z, l, A, d, C i
	var h, D, n, g, E, F, G, H, J, K, L, N, O, e, P i
	var Q j
	_, _, _ = F, J, L
	o = m.G0
	f = o - 160
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = Fn55556(m, k, r, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(w)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	l = Fn55555(m, k, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	if l1 == 0 {
		e = d
		goto b
	}
	if l != 0 {
		e = d
		goto b
	}
	C = i(*B(p.Add(a, u(l2))))
	if C&255 == 0 {
		e = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = D + 1
	*I(p.Add(a, u(h))) = n
	if n != 12 {
		e = d
		goto b
	}
	*I(p.Add(a, u(h))) = 0
	g = Fn52838(m, f+8, 3, 11975)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	F = Fn9639(m, g+4, 425023, 39)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	L = Fn59015(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+12))
	e = O
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	m.G0 = f + 160
	return P
a:
	return 0
c:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	J = Fn59015(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn55566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, t, f, w, x, g, y, z, A, e, C, d, D, E i
	var F, h, G, H, l, n, c, K, L, N, O, P, Q, R, S i
	var T, V, o, W, q, X j
	_, _ = F, R
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1249
	*I(p.Add(a, v(u(b))+8)) = 514833
	T = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = T
	Fn52839(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 38, 1))))
	f = Fn55555(m, l0, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if x == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	y = *I(p.Add(a, v(u(l0))+56))
	if u(y) < u(g) {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+44))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if u(g) <= u(A) {
		goto b
	}
e:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	C = *I(p.Add(a, v(u(l0))+52))
	if C == e {
		h = e
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+44))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, u(l3))) = E
	F = Fn55565(m, l0+44, d)
	a = m.M
	Fn9018(m, d, 24)
	a = m.M
	h = D
f:
	l = h
g:
	*I(p.Add(a, u(l2))) = l
	*J(p.Add(a, v(u(l1))+4)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if n == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	if K == 0 {
		goto c
	}
	V = *J(p.Add(a, v(u(c))+408))
	o = V + base.I64_extend_i32_u(n)
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))))
	q = o & (0 - W)
	*J(p.Add(a, v(u(c))+408)) = o - q
	X = *J(p.Add(a, v(u(c))+384))
	*J(p.Add(a, v(u(c))+384)) = j(v(q)>>20) + X
c:
	*I(p.Add(a, v(u(l1))+48)) = 0
d:
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(L))
	N = base.AtomicLoad32_8u(m, l0, i(28))
	if N != 1 {
		goto h
	}
	O = 0
	base.AtomicStore32_8(m, l0, i(28), O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = S + 1
h:
	m.G0 = b + 16
	return f
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	G = Fn55563(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = G
	goto g
}
func Fn55589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var g, b, d, h, k, l, n, o, e, q, r, f, s, t, w, x i
	var y, z, A, B, C, c i
	var D, E j
	g = m.G0
	b = g - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = D
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, l1, b+8, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 48
	return c
c:
	if l4 == 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = e
	*I(p.Add(a, v(u(b))+32)) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	f = m.T0[r].(func(*base.Module, i, i, i) i)(m, l1, b+36, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	t = *I(p.Add(a, v(u(b))+36))
	w = *I(p.Add(a, v(u(b))+32))
	x = Fn55665(m, l0, l2, l5, t, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto b
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	E = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = E
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
}
func Fn56654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, d, e, f, h, j, k, l, n, o, q, r, s, t, w i
	var y, z, A, x, C, D, E i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = 24
	e = 65280
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g<<(uint(d)%32) | g&e<<(uint(f)%32) | (i(u(g)>>(uint(f)%32))&e | i(u(g)>>(uint(d)%32)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = h<<(uint(d)%32) | h&e<<(uint(f)%32) | (i(u(h)>>(uint(f)%32))&e | i(u(h)>>(uint(d)%32)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = j<<(uint(d)%32) | j&e<<(uint(f)%32) | (i(u(j)>>(uint(f)%32))&e | i(u(j)>>(uint(d)%32)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = k<<(uint(d)%32) | k&e<<(uint(f)%32) | (i(u(k)>>(uint(f)%32))&e | i(u(k)>>(uint(d)%32)))
	l = 11179840
	n = c
	o = 20
a:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if q != r {
		goto b
	}
	s = 1
	t = o + -1
	if t != 0 {
		l = l + s
		n = n + s
		o = t
		goto a
	}
	w = 0
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))) = b(base.B2i32(w == 0))
	y = i(*B(p.Add(a, v(u(c))+12)))
	z = i(u((y^-1)&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(z)
	A = i(*B(p.Add(a, v(u(c))+12)))
	x = 1
	C = i(u(A)>>6) & x
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 18, 1))) = b(C)
	D = i(*B(p.Add(a, v(u(c))+12)))
	E = i(u(D)>>5) & x
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))) = b(E)
	return
b:
	w = q - r
	goto c
}
func Fn56655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, c, d, e, k, f, g, h, l, n, o, z, A, C, D, s i
	var E, F, G, t, K, L, q, r, N, O, w, x, P, Q i
	var R j
	y = m.G0
	c = y - 64
	m.G0 = c
	d = c + 40
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 24
	g = 65280
	h = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k<<(uint(f)%32) | k&g<<(uint(h)%32) | (i(u(k)>>(uint(h)%32))&g | i(u(k)>>(uint(f)%32)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l<<(uint(f)%32) | l&g<<(uint(h)%32) | (i(u(l)>>(uint(h)%32))&g | i(u(l)>>(uint(f)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = n<<(uint(f)%32) | n&g<<(uint(h)%32) | (i(u(n)>>(uint(h)%32))&g | i(u(n)>>(uint(f)%32)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = o<<(uint(f)%32) | o&g<<(uint(h)%32) | (i(u(o)>>(uint(h)%32))&g | i(u(o)>>(uint(f)%32)))
	z = Fn9463(m, 11179840, e, 20)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(base.B2i32(z == 0))
	A = i(*B(p.Add(a, v(u(e))+12)))
	C = i(u((A^-1)&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(C)
	D = i(*B(p.Add(a, v(u(e))+12)))
	s = 1
	E = i(u(D)>>6) & s
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 18, 1))) = b(E)
	F = i(*B(p.Add(a, v(u(e))+12)))
	G = i(u(F)>>5) & s
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(G)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if t != -1 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if K == 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(c))+36)) = t
	L = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+32)) = L
	*I(p.Add(a, v(u(c))+24)) = 1187
	*I(p.Add(a, v(u(c))+20)) = 518164
	R = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = R
	q = 0
	r = Fn53750(m, c+32, l4, 2, q, q, c+8, l2, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 2))))
	x = 8
	switch (w<<(uint(x)%32)|i(u(w)>>(uint(x)%32)))&65535 + -24 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	m.G0 = c + 64
	return
e:
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+24)) = l2
	*I(p.Add(a, v(u(c))+20)) = r
	Fn56845(m, c+20, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
d:
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+24)) = l2
	*I(p.Add(a, v(u(c))+20)) = r
	Fn56747(m, c+20, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto a
	}
b:
	return
}
func Fn56695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, b, e, f, g, G, H, J, K, L, N, c, h, j, k i
	var O, P, Q i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	d = Fn56804(m, l, n, -1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, q+24, 29, 2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, w+38, 0, 1, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	Fn56696(m, l0, A+104)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 184, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 68, 4)))
	e = 24
	f = 65280
	g = 8
	G = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, D+12, b<<(uint(e)%32)|b&f<<(uint(g)%32)|(i(u(b)>>(uint(g)%32))&f|i(u(b)>>(uint(e)%32))), 4, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 184, 4)))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 184, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	h = 24
	j = 65280
	k = 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn57541(m, K+68, c<<(uint(h)%32)|c&j<<(uint(k)%32)|(i(u(c)>>(uint(k)%32))&j|i(u(c)>>(uint(h)%32))), 4, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	return Q
}
func Fn56704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, d, t, w, e, f, b, x, g, y, h, z, A, j, C i
	var k, D, E, F, l, G, n, H, J, K, o, L, q, N, O, P i
	var r, Q, R, S i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto b
	}
	Fn56729(m, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	d = *I(p.Add(a, u(l1)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	e = t<<8 | w
	f = d + e
	if e != 0 {
		goto c
	}
	b = 0
d:
	if b != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = *I(p.Add(a, u(l2)))
	if g != 0 {
		goto f
	}
	h = 0
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn57541(m, x+4, h, 2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	F = *I(p.Add(a, v(u(l2))+4))
	l = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, u(l1)))
	if l != 0 {
		goto i
	}
	n = 0
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn57541(m, F+2, n, 2, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, v(u(l2))+4))
	L = *I(p.Add(a, u(l2)))
	if o != 0 {
		goto k
	}
	q = 0
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn57541(m, K, q, 2, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l2))+4))
	if b != 0 {
		goto m
	}
	r = 0
n:
	Q = *I(p.Add(a, v(u(l2))+8))
	Fn57541(m, P, r, 2, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn56728(m, l0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
a:
	return
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	C = *I(p.Add(a, u(l2)))
	if j != 0 {
		goto o
	}
	k = 0
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn57541(m, f+2, k, 2, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
c:
	b = f
	goto d
f:
	h = g - y
	goto g
o:
	k = j - C
	goto p
i:
	n = l - G
	goto j
k:
	q = o - L
	goto l
m:
	r = b - d
	goto n
}
func Fn56706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, o, q, r, g, s, t, w, k, d, x, y, e, z i
	var A, C i
	var D, l, E j
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	q = *I(p.Add(a, v(u(f))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	g = i(u(r)>>1) & 15
	if g != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(g) % 32) & 130048
		s = 0
		t = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (t | w<<16) & 131071
		if k != 0 {
			d = k | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(d)
		x = i(u(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(x)
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	}
	y = *I(p.Add(a, v(u(l0))+4))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(l)
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 57
	*I(p.Add(a, v(u(c))+24)) = 500576
	E = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = E
	e = 0
	z = Fn53750(m, c+16, c+8, 2, e, e, c, y, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	m.G0 = c + 32
	return C + base.I32_wrap_i64(j(v(l)>>32))
}
func Fn57066(m *base.Module) {
	a := m.M
	var g, h, b, l, n, o, q, r, c, d, s, t, w, x, y, z i
	var e, A i
	var C, D, E, f, F, G j
	_ = y
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18517128, 4)))
	if l == g {
		goto b
	}
	n = 0
	o = *I(p.Add(a, k[39]))
	q = *I(p.Add(a, k[40]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 98524, 4)))
	c = r
	d = n
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = Fn7923(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	f = 1000000000
	F = base.I64_div_s(C, f)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = F
	G = base.I64_div_s(D-E, f)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, v(u(b))+4)) = w
	*I(p.Add(a, u(b))) = d
	y = Fn9386(m, o, 1556714, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = d + 1
	A = *I(p.Add(a, k[41]))
	if u(e) < u(A) {
		c = c + 40
		d = e
		goto c
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn57636(m *base.Module) {
	a := m.M
	var h, j, c, l, e, n, b, o, q, r, f, s, g, t, w, x i
	var y, z, A i
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	if h != 0 {
		goto c
	}
	j = 0
	c = Fn57637(m, j, 11179228)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, k[42])) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == n {
		goto b
	}
	b = e
d:
	o = base.AtomicLoad32_8u(m, b+72, i(0))
	if o == 1 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, k[37]))
	f = Fn9055(m, base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(r), d(1.3))))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = f
	if f == 0 {
		goto g
	}
	g = b + 76
	t = *I(p.Add(a, k[42]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if g == w {
		goto b
	}
	b = g
	goto d
f:
	Fn58989(m, 203857, 515009, 6345)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 381771, 515009, 6344)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	Fn58989(m, 204561, 515009, 6338)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn58989(m, 205602, 515009, 6353)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto h
}
func Fn57765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, c, j, q, r, d, s, k, l, e, t, w, n, o i
	var x, y, z, A, C, D, E i
	f = l0 + 8
	if !(u(f) <= u(l1)) {
		return 0
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	h = 8
	c = (g<<(uint(h)%32) | i(u(g)>>(uint(h)%32))) & 65535
	if u(c) < 120 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(j) <= u(c) {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	d = q<<8 | r
	if u(j) <= u(d) {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 2))))
	if s == 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 9, 1))))
	if k != 0 {
		goto c
	}
	l = 0
d:
	e = *I(p.Add(a, u(l3)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	n = (t<<8&32512|w)<<1 + d
	o = l - n
	if 4294967291 < u(o) {
		goto a
	}
	if (0-n)&3 != 0 {
		goto a
	}
	x = i(*B(p.Add(a, v(u(l2))+42)))
	y = i(*B(p.Add(a, v(u(l2))+43)))
	if u(x<<8&32512|y) <= u(i(u(o+4)>>2)+1) {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 4))) = A
b:
	return f
a:
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 152, 1))) = b(E)
	return C
c:
	l = i(512) << (uint(k) % 32)
	goto d
}
func Fn58062(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, h, c, j, o, k, l, b, n, g, q, r, s, d, t i
	var w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = e & 255
	if 16 < u(f) {
		goto c
	}
	h = i(u(e) >> 8)
	c = h & 65535
	j = i(1) << (uint(f) % 32)
	if j&34636 != 0 {
		d = c
		goto a
	}
	if j&88114 != 0 {
		goto d
	}
	if f != 13 {
		goto c
	}
	o = i(*B(p.Add(a, v(u(l0))+5)))
	if o&4 != 0 {
		d = c
		goto a
	}
	k = i(u(e)>>24) & 31
	l = 5
	b = base.I32_div_u_s(k, l)
	n = k - b*l
	g = n & 255
	if g == b {
		d = c
		goto a
	}
	if g == 0 {
		goto e
	}
	if u(b) <= u(n&255) {
		goto f
	}
	q = base.I32_rem_u_s(h&65535, b)
	if q == 0 {
		r = base.I32_div_u_s(c*g, b)
		return r
	}
	Fn58989(m, 1085552, 501469, 529)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 294286, 501469, 528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1083407, 501469, 527)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
d:
	d = 0
	goto a
c:
	Fn58989(m, 0, 501469, 541)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn58559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, q, f, g, d, r, h, c, s, l, n, t, w, x, y i
	var z, A, B i
	var C, D, e j
	_ = A
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1070
	*I(p.Add(a, v(u(b))+8)) = 338247
	C = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = C
	Fn52839(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if g == 0 {
		goto c
	}
	d = 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r+d<<2)), 0, 4)))
	if h == 0 {
		goto e
	}
	c = h
f:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 8)))
	Fn53969(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *J(p.Add(a, v(u(c))+288))
	if D == e {
		goto b
	}
	if e == -1 {
		goto b
	}
	*J(p.Add(a, v(u(c))+288)) = e + 1
b:
	l = *I(p.Add(a, v(u(c))+92))
	if l != 0 {
		c = l
		goto f
	}
e:
	n = d + 1
	if n != g {
		d = n
		goto d
	}
c:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(28))
	if w != 1 {
		goto g
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(28), x)
	y = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = B + 1
g:
	m.G0 = b + 16
	return
a:
	return
}
func Fn58663(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, f, g, c, h, t, l, w, x, n, d, o, e, y i
	var q, z, A, B, C i
	var D j
	_, _ = r, B
	r = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18515236, 4)))
	if f == g {
		goto b
	}
	c = f
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto d
	}
	Fn58664(m, h+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	l = c + 4
	if l != g {
		c = l
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 286
	*I(p.Add(a, v(u(b))+8)) = 517787
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = D
	Fn52839(m, 18515164, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	n = *I(p.Add(a, k[43]))
	if n == x {
		goto e
	}
	d = n
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if o != 0 {
		d = o
		goto f
	}
e:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18515164), 4))), u(e))
	y = base.AtomicLoad32_8u(m, e, i(18515192))
	if y != 1 {
		goto g
	}
	q = 0
	base.AtomicStore32_8(m, q, i(18515192), q)
	z = *I(p.Add(a, k[44]))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *I(p.Add(a, k[38]))
	*I(p.Add(a, k[38])) = C + 1
g:
	m.G0 = b + 16
	return
a:
	return
}
func Fn59024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, k, e, n, o, f, g, b, h, q, l, r i
	var s j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	s = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(k)+16) <= v(s) {
		f = d
		g = k
		goto a
	}
	e = Fn59052(m, l2, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	b = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	h = *I(p.Add(a, u(l0)))
	if h != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = b
	*J(p.Add(a, u(b))) = 0
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 16
	b = f + g
	goto d
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = e
	g = o
	goto a
b:
	return 0
f:
	Fn58989(m, 427835, 504433, 73)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c == 0 {
		*I(p.Add(a, u(b))) = 0
		*I(p.Add(a, v(u(b))+4)) = h
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = b
		return b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, u(b))) = c
	l = *I(p.Add(a, v(u(b))+4))
	if l != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = b
		return b
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	return b
}
func Fn59170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, c, f, g, k, d, l, n, o, q, r, s, t, w, x i
	var y, z, A i
	var B j
	_, _, _, _, _ = g, q, s, w, z
	e = m.G0
	a = e - 224
	m.G0 = a
	c = 112
	base.MemoryFill(m, a+c, i(0), c)
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = 112
	*I(p.Add(b, v(u(a))+112)) = 878368812
	base.MemoryFill(m, a, i(0), i(112))
	f = 2
	*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(f)
	*I(p.Add(b, u(l0))) = 11515044
	*I(p.Add(b, v(u(a))+12)) = 112
	*I(p.Add(b, u(a))) = 878368812
	g = Fn60590(m, a+112, l2, l3)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn60590(m, a, l0, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < n {
		goto b
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(b, v(u(d))+8)) = o | 8
b:
	q = Fn59171(m, l1, a+112, a, l3)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn60589(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn60589(m, a+112)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 224
		return
	}
a:
	y = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn60353(m, l0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
c:
	return
}
func Fn59471(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, j, l, n, c, e, o, q, f, r, s, t, g, h, w, x i
	var y, z, b i
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	j = 2
	l = l0 + j
	n = l0 << (uint(j) % 32)
	c = *I(p.Add(d, base.MemoryEA(m, v(u(n+i(k[45]))), 0, 4)))
	if 15 < c {
		goto c
	}
	if c < 1 {
		b = a
		goto a
	}
	e = l
	o = c + 1
d:
	q = e << 2
	f = *I(p.Add(d, base.MemoryEA(m, v(u(q+i(k[46]))), 0, 4)))
	if l1 < f {
		b = a
		goto a
	}
	r = e + 2
	s = *I(p.Add(d, base.MemoryEA(m, v(u(q+i(k[45]))), 0, 4)))
	if s <= l1 {
		goto e
	}
	y = r + l1 - f
f:
	z = *I(p.Add(d, base.MemoryEA(m, v(u(y<<2+i(k[46]))), 0, 4)))
	b = z
a:
	return b
c:
	g = l
	h = n + 11208216
g:
	w = *I(p.Add(d, base.MemoryEA(m, v(u(h)), 0, 4)))
	if l1 < w {
		b = a
		goto a
	}
	if l1 == w {
		goto b
	}
	x = g + 1
	if x < l0+c+-14 {
		g = x
		h = h + 4
		goto g
	}
	b = a
	goto a
e:
	t = o + -1
	if 1 < t {
		e = r - f + s
		o = t
		goto d
	}
	b = a
	goto a
b:
	y = c + g + -16
	goto f
	goto b
}
func Fn59498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, n, o, e, c, f, q, r, s, t, w, x, y i
	var z, A i
	var g j
	_, _, _ = r, t, z
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if d == l0+168 {
		goto b
	}
	if d == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+164)) = l1
	e = *I(p.Add(a, v(u(l0))+144))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = g
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 2))) = h(c)
	f = *I(p.Add(a, v(u(l0))+148))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = -1
	*I(p.Add(a, v(u(f))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if l1 == c {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if q == 0 {
		goto e
	}
d:
	r = Fn60591(m, l0+16, 0, 0, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
e:
	t = Fn60592(m, l0+16, l1, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn59684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, c, j, e, X, Y, A, C, f, Z, aa, k, ab, D, ac i
	var E, F, s, G, J, ad, t, K, L, ae, N, af, O, ag, g, l i
	var n, ah, w, ai, b, aj, ak, al, P, am, an, x, Q, ao, o, ap i
	var R, aq, ar, S, y, as, U, V, z, at, q, h, r i
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = l1
g:
	if u(l2) <= u(c) {
		r = c
		goto c
	}
	j = c + 2
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if e&63488 == 55296 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X+i(u(e)>>5)&2046)), 0, 2))))
	g = j
	l = e
	n = e&63 + Y
d:
	if u(l) < u(W) {
		r = c
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = 1
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+n<<(uint(w)%32))), 0, 2))))
	b = ai & 65535
	aj = i(*H(p.Add(a, v(u(l0))+18)))
	if u(b) < u(aj) {
		x = w
		goto e
	}
	ak = i(*H(p.Add(a, v(u(l0))+22)))
	if u(b) < u(ak) {
		goto i
	}
	Q = base.B2i32(u(b) < 64513) | base.B2i32(b == 65024)
j:
	if Q != 0 {
		r = c
		goto c
	}
	ao = i(*H(p.Add(a, v(u(l0))+10)))
	if u(ao) < u(b) {
		goto k
	}
	h = 1
a:
	if h == 0 {
		c = g
		goto g
	}
	r = g
c:
	return r
h:
	if e&1024 != 0 {
		goto f
	}
	if j == l2 {
		goto f
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	if A&64512 != 56320 {
		goto f
	}
	C = c + 4
	f = e<<10 + A + -56613888
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if f < Z {
		goto l
	}
	aa = *I(p.Add(a, v(u(d))+12))
	g = C
	l = f
	n = aa + -2
	goto d
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	g = j
	l = e
	n = ag + -1
	goto d
l:
	k = *I(p.Add(a, u(d)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 1))))
	if ab != 0 {
		goto m
	}
	D = 2040
n:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+f>>14<<1+D)), 0, 2))))
	E = i(*T(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>8)&62+ac<<1)), 0, 2))))
	F = E & 65535
	s = i(u(f) >> 4)
	G = s & 31
	if E < 0 {
		goto o
	}
	J = 1
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+G<<(uint(J)%32)+F<<(uint(J)%32))), 0, 2))))
	O = ad
p:
	g = C
	l = f
	n = O + f&15
	goto d
m:
	D = 128
	goto n
o:
	t = 1
	K = 2
	L = k + F&32767<<(uint(t)%32) + s&24<<(uint(t)%32) + i(u(G)>>(uint(K)%32))&6
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	N = s & 7 << (uint(t) % 32)
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+N)), 2, 2))))
	O = ae<<(uint(N+K)%32)&196608 | af
	goto p
e:
	Q = x
	goto j
i:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	P = al + b&65534
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if am&128 == 0 {
		x = w
		goto e
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+-2)), 0, 2))))
	x = base.B2i32(u(an) < 256)
	goto e
k:
	o = 1
	ap = i(*H(p.Add(a, v(u(l0))+12)))
	if b == ap|o {
		q = o
		goto b
	}
	R = i(*H(p.Add(a, v(u(l0))+22)))
	if u(R) <= u(b) {
		goto q
	}
	aq = i(*H(p.Add(a, v(u(l0))+26)))
	y = aq
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(b) < u(y&65535) {
		goto s
	}
	U = R + b - y
t:
	V = as + U&65534
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if u(z) <= 511 {
		goto u
	}
	h = 0
	goto a
b:
	h = q
	goto a
q:
	ar = i(*H(p.Add(a, v(u(l0))+30)))
	if !(u(b) < u(ar)) {
		h = base.B2i32(u(b) < 64513) | base.B2i32(b == 65024)
		goto a
	}
	S = i(*H(p.Add(a, v(u(l0))+26)))
	if u(S) <= u(b) {
		y = S
		goto r
	}
	h = base.B2i32(u(b&6) < 3)
	goto a
u:
	if u(z) < 256 {
		q = o
		goto b
	}
	if z&128 == 0 {
		q = o
		goto b
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+-2)), 0, 2))))
	q = base.B2i32(u(at) < 256)
	goto b
s:
	U = b
	goto t
}
func Fn59765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, k, l, n, c, f, o, q, r, s, t, w, x, y, z i
	var A, C i
	var e, D j
	_ = A
	d = 0
	g = m.G0
	k = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 2))) = h(k)
	e = 0
	*J(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, v(u(l0))+32)) = d
	*J(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+36)) = 11515044
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(d))
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d < n {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if u(f) < 20 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))))
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if r != 66 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))))
	if s != 114 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))))
	if t != 107 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if w != 32 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if x == 6 {
		goto c
	}
a:
	*I(p.Add(a, u(l2))) = 3
	return l0
b:
	return l0
c:
	Fn59764(m, l0, c+f, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*I(p.Add(a, v(u(l0))+32)) = l1
		goto b
	}
	z = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	A = Fn60353(m, l0+36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn59872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, C, b, k, D, e, c, E, f, l, F, n, G, o, q i
	var g, H, r, s, J, t, K, w, x, d, y, L, N, O, P, z i
	var h, Q, R, S, T, V, W i
	var X j
	A = m.G0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < B {
		goto c
	}
	if l1 != 0 {
		goto f
	}
	*I(p.Add(a, u(l2))) = 1
	return
c:
	return
f:
	Fn60173(m, 18525976)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if k < 1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = D
	c = 0
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l1 != E {
		goto h
	}
	f = 0
	if c < f {
		d = f
		goto d
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l <= c {
		d = f
		goto d
	}
	F = *I(p.Add(a, v(u(b))+12))
	n = c << 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+n)), 0, 4)))
	o = l + -1
	if u(o) <= u(c) {
		x = o
		goto i
	}
	q = c
	g = n
j:
	H = *I(p.Add(a, v(u(b))+12))
	r = H + g
	s = 4
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = J
	t = q + 1
	K = *I(p.Add(a, v(u(b))+4))
	w = K + -1
	if t < w {
		q = t
		g = g + s
		goto j
	}
	x = w
i:
	*I(p.Add(a, v(u(b))+4)) = x
	d = G
d:
	if d == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if y == 0 {
		goto e
	}
	m.T0[y].(func(*base.Module, i))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto k
	}
e:
	h = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, u(h)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
b:
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526000), 4)))))
	Fn8040(m, V)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto c
	}
a:
	return
h:
	z = c + 1
	if k != z {
		e = e + 4
		c = z
		goto g
	}
	goto b
k:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526000), 4)))))
	Fn8040(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn59902(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, j, b, k, c i
	d = 1
	if 37 < u(l0+-65) {
		goto c
	}
	if u(l0+-97) < 4294967270 {
		c = d
		goto b
	}
c:
	if 37 < u(l0+-65313) {
		goto d
	}
	if u(l0+-65345) < 4294967270 {
		c = d
		goto b
	}
d:
	if 55295 < u(l0) {
		goto e
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
	b = f<<2 + l0&31
a:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
	c = base.B2i32(k&31 == 9)
b:
	return c
e:
	if 65535 < u(l0) {
		goto f
	}
	if u(l0) < 56320 {
		goto g
	}
	e = 0
h:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+i(u(l0)>>4)&268435454)), 11355840, 2))))
	b = g<<2 + l0&31
	goto a
f:
	if 1114111 < u(l0) {
		b = 4876
		goto a
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+h<<1)), 11355840, 2))))
	b = j<<2 + l0&31
	goto a
g:
	e = 640
	goto h
}
func Fn59923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var V, a, W, X, l, C, n, o, Y, g, Z, q, r, aa, e, D i
	var s, E, F, ab, t, h, w, G, J, c, K, x, k, ac, f, ad i
	var y, z, ae, L, N, A, B, O, P, Q, R, S, d, af, ag, ah i
	var U, ai, aj, ak, al i
	var am j
	_, _, _ = ag, ai, ak
	V = m.G0
	a = V - 128
	m.G0 = a
	Fn59917(m, a+64, l1, l0)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	Fn59917(m, a, l2, l0)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	l = i(*T(p.Add(b, base.MemoryEA(m, v(u(a)), 68, 2))))
	C = i(*H(p.Add(b, v(u(a))+4)))
	if C&1 == 0 {
		goto d
	}
	U = (l ^ -1) & 1
e:
	ai = Fn60353(m, a)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn60353(m, a+64)
	b = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = a + 128
		return U
	}
b:
	return 0
c:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	ag = Fn60353(m, a+64)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
d:
	n = a + 64
	o = 0
	Y = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 4)))
	if l < o {
		goto f
	}
	g = l >> 5
g:
	Z = *I(p.Add(b, v(u(a))+16))
	q = base.I32_extend16_s(C)
	if q&2 != 0 {
		goto h
	}
	r = Z
i:
	aa = *I(p.Add(b, v(u(a))+8))
	if q < 0 {
		goto j
	}
	e = q >> 5
k:
	D = 0
	if D < e {
		goto l
	}
	s = D
m:
	E = i(*H(p.Add(b, base.MemoryEA(m, v(u(n)), 4, 2))))
	if E&1 != 0 {
		d = 255
		goto a
	}
	F = 0
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = base.I32_extend16_s(E)
	if t < F {
		goto n
	}
	h = t >> 5
o:
	if o < h {
		goto p
	}
	w = h
q:
	G = h - w
	if g < G {
		goto r
	}
	J = G
s:
	if g < 0 {
		goto t
	}
	c = J
u:
	if r != 0 {
		goto v
	}
	d = base.B2i32(c != 0)
a:
	U = base.I32_extend8_s(d)
	goto e
f:
	g = Y
	goto g
h:
	r = a + 6
	goto i
j:
	e = aa
	goto k
l:
	s = e
	goto m
n:
	h = ab
	goto o
p:
	w = o
	goto q
r:
	J = g
	goto s
t:
	c = F
	goto u
v:
	K = e >> 31 & e << 1
	x = r + K
	if -1 < s {
		f = s
		goto w
	}
	k = 0
x:
	ac = i(*H(p.Add(b, base.MemoryEA(m, v(u(x+K+k)), 0, 2))))
	if ac != 0 {
		k = k + 2
		goto x
	}
	f = (k + 0) >> 1
w:
	ad = base.B2i32(c < f)
	y = base.B2i32(f < c) - ad
	if c < f {
		goto y
	}
	z = f
z:
	if z < 1 {
		d = y
		goto a
	}
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 16, 4)))
	if t&2 != 0 {
		goto A
	}
	L = ae
B:
	N = L + w<<1
	if N == x {
		d = y
		goto a
	}
	A = x
	B = N
	O = z + 1
C:
	P = i(*H(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 2))))
	Q = i(*H(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 2))))
	if P != Q {
		goto D
	}
	R = 2
	S = O + -1
	if 1 < S {
		A = A + R
		B = B + R
		O = S
		goto C
	}
	d = y
	goto a
y:
	z = c
	goto z
A:
	L = a + 70
	goto B
D:
	d = i(u(P-Q)>>15) | 1
	goto a
}
func Fn60151(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, c, q, f, r, s, g, d, h, t, j, e, l, w, x i
	var n, y, z, A i
	o = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 11206224 {
		goto c
	}
	q = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == q {
		goto d
	}
	r = *I(p.Add(a, k[47]))
	m.T0[f].(func(*base.Module, i, i))(m, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if g == 0 {
		goto e
	}
	d = g
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn60393(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto f
	}
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if j == 0 {
		goto g
	}
	e = j
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn60393(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto h
	}
g:
	if b == 11206224 {
		goto b
	}
	x = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == x {
		goto i
	}
	y = *I(p.Add(a, k[47]))
	m.T0[n].(func(*base.Module, i, i))(m, y, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return l0
i:
	Fn9058(m, b)
	a = m.M
	goto b
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9058(m, c)
	a = m.M
	goto c
j:
	return 0
}
func Fn60195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, l, n, e, o, q, r, s, t, f, g, b, w, x, y, z i
	var A, B, C, D, d, h, E, F, G, H, J, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 <= c {
		b = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	e = m.T0[n].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l2)))
	if s == 0 {
		b = f
		goto b
	}
	if u(e) < 65536 {
		goto e
	}
	g = 2
f:
	*I(p.Add(a, u(l2))) = f + g
	return 2
b:
	if b <= l3 {
		j = b
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l0, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l2)))
	if C == 0 {
		j = d
		goto c
	}
	h = d + -1
	*I(p.Add(a, u(l2))) = h
	if d < 1 {
		k = 2
		goto d
	}
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, l1, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		J = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l2))) = J - base.B2i32(65535 < u(G))
		return 2
	}
a:
	return 0
e:
	g = 1
	goto f
d:
	return k
c:
	k = base.B2i32(l4 != 0) & base.B2i32(j == l3)
	goto d
}
func Fn60286(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, l, c, n, o, d, q, r, s, t, w, e, f, x, y i
	var b, z, g, A, C i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if h|j != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+20)))
	if l&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+16))
	d = o<<2 + -4
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, c, c+4, d)
e:
	q = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = q + -1
f:
	b = *I(p.Add(a, v(u(l0))+36))
	if b == 0 {
		goto a
	}
	if b == 11206224 {
		goto b
	}
	z = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == z {
		goto g
	}
	A = *I(p.Add(a, k[47]))
	m.T0[g].(func(*base.Module, i, i))(m, A, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
b:
	*J(p.Add(a, v(u(l0))+36)) = 0
a:
	return l0
d:
	r = *I(p.Add(a, v(u(l0))+16))
	s = Fn60235(m, l0, r+1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+16))
	e = w << 2
	if e == 0 {
		goto h
	}
	f = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, f+4, f, e)
h:
	x = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 0
	y = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = y + 1
	goto f
c:
	return 0
g:
	Fn9058(m, b)
	a = m.M
	goto b
}
func Fn60312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, k, l, n, o, q, r, s, t, w, x i
	var c, y, z j
	_, _ = s, w
	d = m.G0
	b = d - 112
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < e {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if f|g == 0 {
		goto e
	}
	*I(p.Add(a, u(l4))) = 30
b:
	m.G0 = b + 112
	return
e:
	k = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 2))) = h(k)
	*I(p.Add(a, v(u(b))+48)) = 11515044
	c = 0
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l2
	*I(p.Add(a, v(u(b))+28)) = l1
	*J(p.Add(a, v(u(b))+20)) = c
	y = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = y
	Fn60313(m, l0, b+28, l3, b+48, 1, b+8, 0, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, u(l4)))
	if 0 < n {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+40))
	if o == 0 {
		goto f
	}
	*I(p.Add(a, u(l4))) = 65538
a:
	w = Fn60353(m, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto b
c:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn60353(m, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
d:
	return
f:
	Fn60186(m, l0, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn60546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, n, g, o, q, r, B, a, s, t, j, C, w, c, D, k i
	var l, x, y, e, z, f, E, F, A i
	d = l2
	n = 0
	g = l0
a:
	o = base.I32_div_u_s(d, l3)
	q = d - o*l3
	if q < 10 {
		goto b
	}
	r = 55
c:
	B = r + q
	*H(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 2))) = h(B)
	a = n + 1
	s = g + 2
	if u(d) < u(l3) {
		goto d
	}
	if a < l1 {
		d = o
		n = a
		g = s
		goto a
	}
d:
	if l4 <= a {
		c = a
		goto e
	}
	t = l4 - a
	j = s
f:
	C = 48
	*H(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 2))) = h(C)
	w = t + -1
	if w != 0 {
		t = w
		j = j + 2
		goto f
	}
	c = l4
e:
	if l1 <= c {
		goto g
	}
	D = 0
	*H(p.Add(b, base.MemoryEA(m, v(u(l0+c<<1)), 0, 2))) = h(D)
g:
	if u(c) < 2 {
		goto h
	}
	if a < l4 {
		goto i
	}
	k = a
j:
	l = 1
	x = i(u(k) >> (uint(l) % 32))
	if u(l) < u(x) {
		goto k
	}
	y = l
l:
	e = l0
	z = y
	f = l0 + k<<1 + -2
m:
	E = i(*H(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 2))))
	F = i(*H(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 2))))
	*H(p.Add(b, u(f))) = h(F)
	*H(p.Add(b, u(e))) = h(E)
	A = z + -1
	if A != 0 {
		e = e + 2
		z = A
		f = f + -2
		goto m
	}
h:
	return c
b:
	r = 48
	goto c
i:
	k = l4
	goto j
k:
	y = x
	goto l
}
func Fn60670(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, h, l, n, o, q, s, f, t, g, w, x, y, z, r i
	var d i
	var A, C, D, E, F j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12868, 4)))
	e = *I(p.Add(a, v(u(l0))+v(k[48])))
	if c == e {
		goto a
	}
	h = c + -8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	C = *J(p.Add(a, v(u(l0))+512))
	if A != C {
		goto a
	}
	D = *J(p.Add(a, v(u(l0))+520))
	*J(p.Add(a, u(h))) = D
d:
	return 0
a:
	l = c - e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12876, 4)))
	if l>>4 != n+-1 {
		d = c
		goto b
	}
	o = n + 512
	*I(p.Add(a, v(u(l0))+v(k[50]))) = o
	q = o << 4
	s = i(*B(p.Add(a, v(u(l0))+v(k[51]))))
	if s == 0 {
		goto e
	}
	f = Fn52207(m, 0, e, q, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+v(k[48]))) = f
	if f != 0 {
		r = f
		goto c
	}
	return -1
b:
	E = *J(p.Add(a, v(u(l0))+512))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = E
	F = *J(p.Add(a, v(u(l0))+520))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = F
	*I(p.Add(a, v(u(l0))+v(k[49]))) = d + 16
	goto d
c:
	d = r + l
	goto b
e:
	g = Fn52206(m, q, 16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *I(p.Add(a, v(u(l0))+v(k[48])))
		base.MemoryCopy(m, g, x, i(8192))
		*I(p.Add(a, v(u(l0))+v(k[48]))) = g
		y = i(*B(p.Add(a, v(u(l0))+v(k[51]))))
		z = y + 1
		*B(p.Add(a, v(u(l0))+v(k[51]))) = b(z)
		r = g
		goto c
	}
f:
	return 0
}
func Fn61291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var o, q, h, r, s, t, a, k, d, l, f, n, w i
	var g, e j
	o = m.G0
	q = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 8, 4)))
	h = *I(p.Add(c, v(u(l3))+4))
	if u(q-h) < 544 {
		goto a
	}
	*I(p.Add(c, v(u(l3))+4)) = h + 544
	a = h
b:
	if a == 0 {
		goto c
	}
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = g
	k = 0
	*I(p.Add(c, v(u(a))+8)) = k
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = 9958364
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8))) = g
	*I(p.Add(c, v(u(a))+36)) = k
	*I(p.Add(c, v(u(a))+32)) = l0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 8))) = g
	base.MemoryFill(m, a+80, i(0), i(36))
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a+136)), 0, 4))) = d
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+128)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 296, 8))) = e
	*I(p.Add(c, v(u(a))+280)) = 8
	*J(p.Add(c, v(u(a))+272)) = 274877907008
	*B(p.Add(c, v(u(a))+264)) = b(d)
	*I(p.Add(c, v(u(a))+260)) = d
	*B(p.Add(c, v(u(a))+257)) = b(d)
	*I(p.Add(c, v(u(a))+248)) = d
	*I(p.Add(c, v(u(a))+240)) = d
	*I(p.Add(c, v(u(a))+220)) = d
	*J(p.Add(c, v(u(a))+144)) = -4616189618054758400
	*J(p.Add(c, v(u(a))+284)) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+292)), 0, 1))) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 400, 4))) = d
	*J(p.Add(c, v(u(a))+392)) = e
	*I(p.Add(c, v(u(a))+384)) = d
	*I(p.Add(c, v(u(a))+368)) = d
	*J(p.Add(c, v(u(a))+360)) = e
	*I(p.Add(c, v(u(a))+304)) = 64
	base.MemoryFill(m, a+312, i(0), i(44))
	l = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 468, 4))) = l
	*B(p.Add(c, v(u(a))+464)) = b(l)
	*J(p.Add(c, v(u(a))+456)) = 2
	f = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 476, 1))) = b(f)
	*I(p.Add(c, v(u(a))+472)) = f
	*I(p.Add(c, u(a))) = 11538396
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 500, 8))) = 0
	*J(p.Add(c, v(u(a))+492)) = 2199023256064
	n = 18399584
	*I(p.Add(c, v(u(a))+488)) = n
	*I(p.Add(c, v(u(a))+484)) = n
	*I(p.Add(c, v(u(a))+480)) = f
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 528, 4))) = f
	*I(p.Add(c, v(u(a))+512)) = 4192
	*I(p.Add(c, v(u(a))+520)) = 14814388
	*B(p.Add(c, base.MemoryEA(m, v(u(a+508)), 0, 1))) = b(f)
	w = *I(p.Add(c, base.MemoryEA(m, 0, 18527748, 4)))
	*I(p.Add(c, v(u(a))+516)) = w
	*I(p.Add(c, v(u(a))+524)) = a + 520
c:
	return a
a:
	r = Fn52150(m, l3, 544)
	c = m.M
	s = m.ExcPending
	if s == 0 {
		a = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn61399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, d, e, r, s, h, j, t, k, w, x, f, y, l, n i
	var z, o, g i
	q = m.G0
	c = q - 32
	m.G0 = c
	d = Fn9478(m, l1)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 4294967263 < u(d+e+-30) {
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = r
	Fn61771(m, 1861315, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	g = 1
a:
	m.G0 = c + 32
	return g
b:
	h = 47
	j = Fn9470(m, l1, h)
	a = m.M
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if t == h {
		goto d
	}
	k = 0
e:
	if k == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn61771(m, 1861235, c+16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = 1
		goto a
	}
c:
	return 0
f:
	if e == 0 {
		goto g
	}
	x = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, l2, x, e)
g:
	f = l2 + e
	if d == 0 {
		o = f
		goto h
	}
	y = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(y)
	l = f + 1
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, l, l1, d)
i:
	n = l + d
	z = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(z)
	o = n + 1
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o - l2
	g = 0
	goto a
d:
	k = j
	goto e
}
func Fn61620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, aO, aP, aQ, ac, ad, h, o, ae, aR, c, aS, aT, af, ag, j i
	var q, ah, aU, ai, aV, aW, aj, ak, k, r, al, aX, am, A, an, d i
	var C, D, s, E, ao, F, G, H, J, ap, aY, aZ, aq, ar, l, t i
	var as, a0, at, a1, au, K, av, e, L, N, w, O, aw, P, Q, R i
	var S, ax, a2, a3, ay, az, n, x, aA, a4, aB, T, aC, f, V, y i
	var aD, aE, W, X, aF, aG, a5, aH, Y, aI, g, Z, z, aJ, aK, aa i
	var ab, aL, aM i
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aN != 1 {
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if aO == 0 {
		goto b
	}
	aP = i(*B(p.Add(a, u(l0))))
	if aP != 0 {
		goto g
	}
	aQ = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ac == aQ {
		goto h
	}
	ad = *I(p.Add(a, v(u(l0))+844))
	h = ad
i:
	o = 0
	base.AtomicStore32_8(m, h, o, o)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+4, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+8, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+12, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+16, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+20, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+24, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+28, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+32, i(0), 4))), u(o))
	ae = h + 36
	if u(ae) < u(ad+ac*36) {
		h = ae
		goto i
	}
h:
	aR = 1
	*B(p.Add(a, u(l0))) = b(aR)
g:
	c = *I(p.Add(a, v(u(l0))+844))
	if l2 == 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aS != 0 {
		goto j
	}
	aT = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if af == aT {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	j = ag
l:
	q = 0
	base.AtomicStore32_8(m, j, q, q)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+4, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+8, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+12, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+16, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+20, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+24, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+28, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j+32, i(0), 4))), u(q))
	ah = j + 36
	if u(ah) < u(ag+af*36) {
		j = ah
		goto l
	}
k:
	aU = 1
	*B(p.Add(a, u(l2))) = b(aU)
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aV != 0 {
		goto m
	}
	aW = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if aj == aW {
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 732, 4)))
	k = ak
o:
	r = 0
	base.AtomicStore32_8(m, k, r, r)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+4, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+8, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+12, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+16, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+20, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+24, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+28, i(0), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k+32, i(0), 4))), u(r))
	al = k + 36
	if u(al) < u(ak+aj*36) {
		k = al
		goto o
	}
n:
	aX = 1
	*B(p.Add(a, u(l3))) = b(aX)
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 732, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	an = c + A*36
	if l1 != 0 {
		goto p
	}
	if A == 0 {
		goto c
	}
	d = c
	C = ai
	D = am
q:
	Fn61603(m, d, C, D)
	a = m.M
	s = 0
	base.AtomicStore32_8(m, d, s, s)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+8, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+12, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+16, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+20, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+24, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+28, i(0), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+32, i(0), 4))), u(s))
	E = 36
	ao = d + E
	if u(ao) < u(an) {
		d = ao
		C = C + E
		D = D + E
		goto q
	}
c:
	return
b:
	return
f:
	if l2 == 0 {
		goto r
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aY != 0 {
		goto s
	}
	aZ = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if aq == aZ {
		goto t
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	l = ar
u:
	t = 0
	base.AtomicStore32_8(m, l, t, t)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+4, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+8, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+12, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+16, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+20, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+24, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+28, i(0), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l+32, i(0), 4))), u(t))
	as = l + 36
	if u(as) < u(ar+aq*36) {
		l = as
		goto u
	}
t:
	a0 = 1
	*B(p.Add(a, u(l2))) = b(a0)
s:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	a1 = 0
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a1, i(18695460), 4)))))
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	av = c + K*36
	if l1 != 0 {
		goto v
	}
	if K == 0 {
		goto d
	}
	e = c
	L = at
	N = au
w:
	Fn61603(m, e, L, N)
	a = m.M
	w = 0
	base.AtomicStore32_8(m, e, w, w)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+4, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+8, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+12, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+16, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+20, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+24, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+28, i(0), 4))), u(w))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+32, i(0), 4))), u(w))
	O = 36
	aw = e + O
	if u(aw) < u(av) {
		e = aw
		L = L + O
		N = N + O
		goto w
	}
d:
	return
p:
	if A == 0 {
		goto c
	}
	F = c
	G = ai
	H = am
x:
	Fn61598(m, F, G, H)
	a = m.M
	J = 36
	ap = F + J
	if u(ap) < u(an) {
		F = ap
		G = G + J
		H = H + J
		goto x
	}
	goto c
r:
	if l3 == 0 {
		goto y
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if a2 != 0 {
		goto z
	}
	a3 = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ay == a3 {
		goto A
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 732, 4)))
	n = az
B:
	x = 0
	base.AtomicStore32_8(m, n, x, x)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+4, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+8, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+12, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+16, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+20, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+24, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+28, i(0), 4))), u(x))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n+32, i(0), 4))), u(x))
	aA = n + 36
	if u(aA) < u(az+ay*36) {
		n = aA
		goto B
	}
A:
	a4 = 1
	*B(p.Add(a, u(l3))) = b(a4)
z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 732, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aC = c + T*36
	if l1 != 0 {
		goto C
	}
	if T == 0 {
		goto e
	}
	f = c
	V = aB
D:
	Fn61602(m, f, V)
	a = m.M
	y = 0
	base.AtomicStore32_8(m, f, y, y)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+12, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+16, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+20, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+24, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+28, i(0), 4))), u(y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+32, i(0), 4))), u(y))
	aD = 36
	aE = f + aD
	if u(aE) < u(aC) {
		f = aE
		V = V + aD
		goto D
	}
e:
	return
v:
	if K == 0 {
		goto d
	}
	P = c
	Q = at
	R = au
E:
	Fn61598(m, P, Q, R)
	a = m.M
	S = 36
	ax = P + S
	if u(ax) < u(av) {
		P = ax
		Q = Q + S
		R = R + S
		goto E
	}
	goto d
y:
	a5 = 0
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a5, i(18695460), 4)))))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aI = c + Y*36
	if l1 != 0 {
		goto F
	}
	if Y == 0 {
		goto a
	}
	g = c
	Z = aH
G:
	Fn61602(m, g, Z)
	a = m.M
	z = 0
	base.AtomicStore32_8(m, g, z, z)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+4, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+8, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+12, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+16, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+20, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+24, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+28, i(0), 4))), u(z))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+32, i(0), 4))), u(z))
	aJ = 36
	aK = g + aJ
	if u(aK) < u(aI) {
		g = aK
		Z = Z + aJ
		goto G
	}
a:
	goto b
C:
	if T == 0 {
		goto e
	}
	W = c
	X = aB
H:
	Fn61596(m, W, X)
	a = m.M
	aF = 36
	aG = W + aF
	if u(aG) < u(aC) {
		W = aG
		X = X + aF
		goto H
	}
	goto e
F:
	if Y == 0 {
		goto a
	}
	aa = c
	ab = aH
I:
	Fn61596(m, aa, ab)
	a = m.M
	aL = 36
	aM = aa + aL
	if u(aM) < u(aI) {
		aa = aM
		ab = ab + aL
		goto I
	}
	goto a
	goto a
}
func Fn62247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var b u
	a := m.M
	var ac, c, ad, ae, af, ag, d, r, ah, e, ai, A, aj, ak, al, C i
	var f, am, an, ao, ap, D, g, s, E, h, aq, j, ar, as, F, G i
	var H, at, au, J, t, k, av, aw, K, L, N, O, ax, P, w, l i
	var ay, az, aA, aB, aC, Q, x, R, n, aD, o, aE, aF, S, T, V i
	var aG, aH, W, y, q, aI, aJ, X, Y, Z, aa, aK, ab, z i
	_, _, _ = ai, ar, aE
	ac = m.G0
	c = ac - 16
	m.G0 = c
	if l3 == 0 {
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
i:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if ag&1 == 0 {
		goto j
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	r = 0
k:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	ah = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+r, i(0), 4)))))
	if e == ah {
		goto c
	}
	ai = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(A) {
		goto c
	}
	if u(aj+ak*224) <= u(d) {
		goto c
	}
	al = base.I32_rem_u_s(d-A, i(224))
	if al == 0 {
		f = d
		goto l
	}
c:
	C = r + 4
	if C != 1024 {
		r = C
		goto k
	}
	f = 0
l:
	if f == 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if am != l2 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 44, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	D = 18569360
	*I(p.Add(a, v(u(c))+4)) = D
	g = c + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 65535 < u(s) {
		goto d
	}
	E = s & 255
	h = i(u(s) >> 8)
m:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aq = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+h<<2, i(0), 4)))))
	if j == aq {
		goto d
	}
	ar = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	F = 224
	G = E * F
	H = as + G
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	J = at + au*F
	if u(J) <= u(H) {
		goto g
	}
	t = G
	k = H
n:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+4, i(0), 4)))))
	if av&3 != 2 {
		goto o
	}
	aw = base.I32_div_s(t, i(224))
	K = aw + h<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = K
	P = K + 1
	w = k
p:
	*I(p.Add(a, u(g))) = P
	if w == 0 {
		goto a
	}
	l = w
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	if ay != l0 {
		goto h
	}
	az = *I(p.Add(a, v(u(l))+24))
	if az != l2 {
		goto h
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 44, 4)))
	m.T0[aB].(func(*base.Module, i, i))(m, l1, l)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
h:
	Q = *I(p.Add(a, v(u(c))+4))
	x = *I(p.Add(a, u(g)))
	if 65535 < u(x) {
		goto e
	}
	R = x & 255
	n = i(u(x) >> 8)
r:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aD = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q+148+n<<2, i(0), 4)))))
	if o == aD {
		goto e
	}
	aE = 68
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	S = 224
	T = R * S
	V = aF + T
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	W = aG + aH*S
	if u(W) <= u(V) {
		goto f
	}
	y = T
	q = V
s:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+4, i(0), 4)))))
	if aI&3 != 2 {
		goto t
	}
	aJ = base.I32_div_s(y, i(224))
	X = aJ + n<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = X
	ab = X + 1
	z = q
u:
	*I(p.Add(a, u(g))) = ab
	if z != 0 {
		l = z
		goto q
	}
	goto a
d:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(8), 4)))))
	P = ax
	w = 0
	goto p
g:
	O = h + 1
	if O != 256 {
		E = 0
		h = O
		goto m
	}
	goto d
o:
	L = 224
	N = k + L
	if u(N) < u(J) {
		t = t + L
		k = N
		goto n
	}
	goto g
e:
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aK
	z = 0
	goto u
f:
	aa = n + 1
	if aa != 256 {
		R = 0
		n = aa
		goto r
	}
	goto e
t:
	Y = 224
	Z = q + Y
	if u(Z) < u(W) {
		y = y + Y
		q = Z
		goto s
	}
	goto f
	goto f
}
func Fn62571(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, s, d, c, e, f, g, h, t, w, x, y, j, k i
	var z, l, n, o, A, C, D, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	if b == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if s&1 != 0 {
		goto a
	}
	d = b + 876
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4)))
	e = -129
	if u(e) < u(c+e) {
		goto d
	}
	base.MemoryFill(m, d, i(0), i(132))
e:
	g = *I(p.Add(a, v(u(l0))+232))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if h != 0 {
		l = 120
		n = g
		o = h
		goto f
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto g
	}
	j = 0
h:
	k = *I(p.Add(a, v(u(l0))+232))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = j
	n = k
	o = z
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = o + 1
	return l
a:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return D
d:
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, d, b+49, c)
i:
	if 127 < u(c) {
		goto c
	}
	f = 128 - c
	if f == 0 {
		goto c
	}
	base.MemoryFill(m, d+c, i(0), f)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1004, 4))) = c
	goto e
b:
	return 0
g:
	j = 120
	goto h
}
func Fn63379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D i
	_, _, _, _, _, _ = d, h, n, s, y, C
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
h:
	return
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, l0, 973515, 9, 16044356)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, 753937, 13, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, 982012, 8, 16044356)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, 935985, 4, 16044356)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, 911528, 6, 16044356)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, 810736, 4, 16044356)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn63659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, g, q, r, s, c, h, t, e, w i
	var f j
	k = m.G0
	if l1 != 0 {
		e = 0
		goto a
	}
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	if u(o-g) < 64 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = g + 64
	c = g
d:
	h = 0
	if c == h {
		e = h
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = f
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = f
	t = 1
	*B(p.Add(a, v(u(c))+52)) = b(t)
	*I(p.Add(a, v(u(c))+44)) = 970926
	*I(p.Add(a, u(c))) = 11565836
	*I(p.Add(a, v(u(c))+40)) = 11565980
	*I(p.Add(a, v(u(c))+16)) = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = f
	e = c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	Fn63656(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
c:
	q = Fn52150(m, d, 64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn63946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, e, q, r, s, f, t, n, w, x, y, z, A, C i
	var D, E, F, G, K, L, g, N, O, P, Q, R, S, T, V, o i
	var W, d, X, Y j
	_, _, _ = A, D, T
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l == k {
		goto d
	}
	c = l
	e = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	n = q
g:
	switch n & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o != 0 {
		c = o
		e = e + 4
		goto e
	}
d:
	return 0
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(f)>>3))), 0, 1))))
	if i(u(t)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	n = f
	goto g
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, c, P, Q, 16044356)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto a
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if F != 0 {
		goto l
	}
	d = 2
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch G + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	case 7:
		goto r
	}
b:
	goto a
i:
	W = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))))
	D = Fn10722(m, c, W, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto a
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
c:
	return 0
l:
	d = 1
	goto m
r:
	O = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = d
	goto b
q:
	N = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = u(d)
	goto b
p:
	g = *I(p.Add(a, v(u(c))+4))
	X = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(X)
	Y = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(Y)
	*B(p.Add(a, u(g))) = b(d)
	goto b
o:
	L = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(d)
	goto b
n:
	K = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(d)
	goto b
}
func Fn64063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, C, D, E, F, k i
	_, _ = x, E
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0, 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297568, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297572, 4)))
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, c, l0+296544, z, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296540, 4)))
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, c, l0+296472, s, 16044356)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
g:
	Fn63357(m, l0+296112, j, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn64286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, w, x, l, n, y, z, A, o, C, D, f, q i
	var r, e, E, s, t, F, G i
	var H j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = 64
	if u(g) < u(h) {
		d = g
	} else {
		d = h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = d
	if d == 0 {
	} else {
		w = *I(p.Add(a, u(l0)))
		base.MemoryCopy(m, c, w, d)
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = 2
	n = x << (uint(l) % 32)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 11575792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = y
	z = *I(p.Add(a, v(u(n))+v(k[52])))
	*I(p.Add(a, v(u(c))+80)) = z
	A = *I(p.Add(a, v(u(l0))+8))
	o = A << (uint(l) % 32)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[53]))), 0, 4)))
	*I(p.Add(a, v(u(c))+76)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[54]))), 0, 4)))
	*I(p.Add(a, v(u(c))+72)) = D
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		s = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = s
		t = s
	} else {
		q = Fn9478(m, f)
		a = m.M
		r = 1023
		if u(q) < u(r) {
			e = q
		} else {
			e = r
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = e
		if e == 0 {
		} else {
			base.MemoryCopy(m, c+88, f, e)
		}
		E = *I(p.Add(a, v(u(c))+1112))
		t = E
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 88, 1))) = b(F)
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = H
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = G + 1128
	return
}
func Fn64321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, h, x, c, l, f, n, y, z, d, A, B, C, o, D, e i
	var E, q, F, g, r, s, G, t, b i
	var H j
	_ = E
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if h == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, x, l1, h)
b:
	c = 134
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8064, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(l)>>6)&67108860, i(18574988), 4)))))
	if f == 0 {
		b = c
		goto a
	}
	n = l & 255
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(y) <= u(n) {
		b = c
		goto a
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	d = z + n*3904
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if A&3 != 2 {
		b = c
		goto a
	}
	B = Fn64319(m, l0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8068, 4)))
	D = *I(p.Add(a, v(u(l0))+52))
	e = *I(p.Add(a, v(u(l0))+44))
	E = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	q = e
e:
	if u(q) <= u(o) {
		b = c
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+48))
	if e < 0 {
		goto f
	}
	g = l0 + 48
g:
	if g == 0 {
		b = c
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	s = g + o*80
	*I(p.Add(a, v(u(l0))+v(k[55]))) = s
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[56]))) = H
	*I(p.Add(a, v(u(l0))+v(k[57]))) = s + 72
	if r&3 != 2 {
		b = c
		goto a
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if r == G {
		goto h
	}
	t = 134
i:
	b = t
a:
	return b
c:
	return 0
d:
	q = D
	goto e
f:
	g = F
	goto g
h:
	t = 0
	goto i
}
func Fn64586(m *base.Module) int32 {
	var x u
	a := m.M
	var y, z, g, A, h, C, D, l, E, n, F, G, H, K, L, o i
	var N, O, P, Q, R, c, S, T, q, r, V, s, d, W, t, e i
	var w, f, X, Y, Z, aa, ab, ac, ad, ae i
	var af j
	_, _, _, _, _, _, _, _, _ = z, D, G, N, Y, aa, ab, ad, ae
	y = 0
	af = *J(p.Add(a, base.MemoryEA(m, 0, 23987736, 8)))
	if base.B2i32(af == 0) != y {
		return -1
	}
	z = Fn9563(m, 23987756, 0)
	a = m.M
	g = 23987860
	A = i(*B(p.Add(a, base.MemoryEA(m, 23987860, 0, 1))))
	if A&15 != 0 {
		goto d
	}
	h = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if C == h {
		goto e
	}
d:
	D = Fn9547(m, g, 0)
	a = m.M
e:
	l = 23987804
	E = i(*B(p.Add(a, base.MemoryEA(m, 23987804, 0, 1))))
	if E&15 != 0 {
		goto f
	}
	n = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if F == n {
		goto g
	}
f:
	G = Fn9547(m, l, 0)
	a = m.M
g:
	H = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 23987832, 1))))
	if K == H {
		goto a
	}
	L = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	if o == L {
		goto h
	}
	N = Fn9564(m, o+73744)
	a = m.M
	O = 0
	*B(p.Add(a, k[58])) = b(O)
	Fn64647(m, 23987844)
	a = m.M
i:
	Fn64582(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = 0
	c = *I(p.Add(a, k[59]))
	if c == R {
		goto j
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn64587(m, c, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	q = *I(p.Add(a, u(c)))
	r = 0
	*I(p.Add(a, u(c))) = r
	if q == r {
		goto k
	}
	Fn9058(m, q)
	a = m.M
k:
	Fn9018(m, c, 44)
	a = m.M
j:
	V = 0
	*J(p.Add(a, k[60])) = 0
	*I(p.Add(a, k[61])) = V
	s = 23987756
l:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 23987756, 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 23987756, 4, 4)))
	t = 0
	e = d & 2147483647
	if e == 1 {
		goto m
	}
	w = d + -1
n:
	if e == 2147483647 {
		goto o
	}
	f = w
p:
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(d), base.Ui32(f)))
	if d != X {
		goto l
	}
	if f != 0 {
		goto c
	}
	if W != 0 {
		goto q
	}
	if -1 < d {
		goto c
	}
q:
	Y = Fn9368(m, s, e)
	a = m.M
c:
	Z = 23987804
	aa = Fn9550(m, Z)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, 23987804, 0, 4)))
	ac = 23987860
	ad = Fn9550(m, ac)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, 23987860, 0, 4)))
	return 0
a:
	goto i
h:
	P = 0
	*B(p.Add(a, k[58])) = b(P)
	goto a
b:
	return 0
m:
	w = t
	goto n
o:
	f = t
	goto p
}
func Fn64672(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.M
	var k, a, f, e, g, h, j, l, n, d i
	k = m.G0
	a = k - 64
	m.G0 = a
	base.MemoryFill(m, a+24, i(0), i(40))
	f = -30
	if 3 < u(l2) {
		d = f
	} else {
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = l1
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4))) = l2
		if l7 == 0 {
			d = f
		} else {
			if l8 == 0 {
				d = f
			} else {
				*I(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 4))) = l8
				e = -31
				if l5 == 0 {
					d = e
				} else {
					if 6 < u(l6) {
						d = e
					} else {
						g = a + 44
						if l6 == 0 {
						} else {
							base.MemoryCopy(m, g, l5, l6)
						}
						*I(p.Add(c, v(u(a))+52)) = l6
						h = 0
						*B(p.Add(c, base.MemoryEA(m, v(u(g+l6)), 0, 1))) = b(h)
						if l3 == h {
							d = e
						} else {
							if 9 < u(l4) {
								d = e
							} else {
								j = a + 28
								if l4 == 0 {
								} else {
									base.MemoryCopy(m, j, l3, l4)
								}
								*I(p.Add(c, v(u(a))+40)) = l4
								l = 0
								*B(p.Add(c, base.MemoryEA(m, v(u(j+l4)), 0, 1))) = b(l)
								*J(p.Add(c, v(u(a))+8)) = l0
								n = Fn64667(m, a+8, l7)
								c = m.M
								d = n
							}
						}
					}
				}
			}
		}
	}
	m.G0 = a + 64
	return d
}
func Fn64711(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, e, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, c, D, E, F, d i
	var G, H j
	_ = z
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	g = Fn64710(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto d
	}
	k = *I(p.Add(a, u(b)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if l < 0 {
		goto e
	}
	e = b
f:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17697884, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		d = c
		goto b
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
	d = c
b:
	m.G0 = b + 16
	return d
a:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	if y == 0 {
		goto h
	}
	m.ExcPending = 1
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = k
	goto f
h:
	m.G0 = b
	z = Fn9042(m, i(H))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	d = 1
	goto b
i:
	return 0
}
func Fn64939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, d, l, n, o, q, r, s, t, w, e, x, y i
	var z, A, C, f, D i
	var E j
	_, _, _ = n, A, D
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 42
	*I(p.Add(a, v(u(b))+8)) = 509879
	c = l1 + 3128
	*I(p.Add(a, v(u(b))+4)) = c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if h&15 != 0 {
		goto b
	}
	d = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if l == d {
		goto c
	}
b:
	n = Fn9547(m, c, 0)
	a = m.M
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(l1))+v(k[62]))))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+v(k[63])))
	if 1 < s {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+v(k[28])))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w == 3 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[64])))
	if e == 2 {
		goto d
	}
	if 2 < e {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if x&1 == 0 {
		goto a
	}
d:
	Fn24131(m, l1, 1053)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
a:
	f = *I(p.Add(a, v(u(b))+4))
	if f == 0 {
		goto f
	}
	D = Fn9550(m, f)
	a = m.M
f:
	m.G0 = b + 16
	return
e:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn12971(m, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
g:
	return
}
func Fn65498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, C, c, D, e, o, q, E, r, s, f, h, t, F, j, w i
	var G, x, y, k, d, z, H, J, A, K, l, g i
	_ = D
	n = 0
	C = m.G0
	c = C - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 65, 1))) = b(n)
	D = base.B2i32(-1 < l4&l3)
	if -1 < l4&l3 {
		goto b
	}
	e = n - l4
c:
	o = 10
	q = base.I32_div_u_s(e, o)
	E = q*246 + e + 48
	*B(p.Add(a, v(u(c))+64)) = b(E)
	r = c + 64
	if u(e) < u(o) {
		j = r
		goto d
	}
	s = r
	f = q
e:
	h = s + -1
	t = base.I32_div_u_s(f, i(10))
	F = t*246 + f + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(F)
	if 9 < u(f) {
		s = h
		f = t
		goto e
	}
	j = h
d:
	if -1 < l4&l3 {
		x = j
		goto f
	}
	w = j + -1
	G = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(G)
	x = w
f:
	if l2 == 0 {
		g = l1
		goto a
	}
	y = l1 + l2
	k = x
	d = l1
g:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z == 0 {
		g = d
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	A = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l0, z, d, y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	if A < 1 {
		g = d
		goto a
	}
	l = d + A
	if u(l) < u(y) {
		k = k + 1
		d = l
		goto g
	}
	g = l
a:
	m.G0 = c + 80
	return g - l1
b:
	e = l4
	goto c
h:
	return 0
}
func Fn65924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, d, s, t, w, k, b, e, x, f, l, y, n, o i
	var q i
	var r, z, A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	c = l1 - h
	if u(c) <= u(g) {
	} else {
		d = -1
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
		t = *I(p.Add(a, v(u(l0))+100))
		w = *I(p.Add(a, v(u(l0))+92))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
		r = base.I64_extend_i32_u(64 - k)
		b = g
		for {
			e = h + b
			switch l2 + -4 {
			default:
				x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				f = i(u(x*-1640531535) >> (uint(32-k) % 32))
			case 1:
				z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
				f = base.I32_wrap_i64(j(v(z*-3523014627271114752) >> (uint(r) % 64)))
			case 2:
				A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
				f = base.I32_wrap_i64(j(v(A*-3523014627193847808) >> (uint(r) % 64)))
			}
			l = w + f<<2
			y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			*I(p.Add(a, u(l))) = b
			n = t + b&i(j(d<<(uint(s+d)%32))^j(d))<<3
			o = 1
			*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
			*I(p.Add(a, u(n))) = y
			q = b + o
			if u(q) < u(c) {
				b = q
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+28)) = c
	return
}
func Fn65943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, f, g, h, j, k, D, l, n, c, o, b, E, q, r i
	var s, F, t, w, d, e, G, x, H, y, z, A i
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if B == 2 {
	} else {
		C = *I(p.Add(a, v(u(l0))+24))
		f = C + 1
		g = base.I32_clz(f)
		if l1 == 0 {
			k = 7936 - g<<8
		} else {
			h = 31 - g
			j = 8
			k = h<<(uint(j)%32) + i(u(f<<(uint(j)%32))>>(uint(h)%32))
		}
		*I(p.Add(a, v(u(l0))+40)) = k
	}
	D = *I(p.Add(a, v(u(l0))+28))
	l = D + 1
	n = base.I32_clz(l)
	if l1 == 0 {
		d = 7936
		e = 8
		G = *I(p.Add(a, v(u(l0))+36))
		x = 1
		H = *I(p.Add(a, v(u(l0))+32))
		y = d - n<<(uint(e)%32)
		z = d - base.I32_clz(H+x)<<(uint(e)%32)
		A = d - base.I32_clz(G+x)<<(uint(e)%32)
	} else {
		c = 31
		o = c - n
		b = 8
		E = *I(p.Add(a, v(u(l0))+36))
		q = 1
		r = E + q
		s = c - base.I32_clz(r)
		F = *I(p.Add(a, v(u(l0))+32))
		t = F + q
		w = c - base.I32_clz(t)
		y = o<<(uint(b)%32) + i(u(l<<(uint(b)%32))>>(uint(o)%32))
		z = w<<(uint(b)%32) + i(u(t<<(uint(b)%32))>>(uint(w)%32))
		A = s<<(uint(b)%32) + i(u(r<<(uint(b)%32))>>(uint(s)%32))
	}
	*I(p.Add(a, v(u(l0))+52)) = A
	*I(p.Add(a, v(u(l0))+48)) = z
	*I(p.Add(a, v(u(l0))+44)) = y
	return
}
func Fn66048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, q, r, g, s, t, w, h, x, y, z, j, A, B, C i
	var b, l, e, D, f, E, k, F, G, c, H, J, n i
	_ = E
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d&1 == 0 {
		g = l1
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = Fn66024(m, l2, 1, o&-4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
c:
	if d&2 == 0 {
		h = g
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = Fn66024(m, l2, 2, s&-4, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = t
d:
	if d&4 == 0 {
		j = h
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	y = Fn66024(m, l2, 3, x&-4, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
e:
	if d&8 == 0 {
		b = j
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	B = Fn66024(m, l2, 4, A&-4, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
f:
	l = *I(p.Add(a, v(u(l0))+4))
	if l&1 == 0 {
		n = b
		goto b
	}
	e = l & -2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	E = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	k = e + 4
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, v(u(e))+8))
	if f < 0 {
		goto i
	}
	c = f
j:
	if c <= F-b {
		goto k
	}
	H = Fn66232(m, l2, k, c, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
a:
	return 0
b:
	return n
g:
	k = D
	goto h
k:
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, b, k, c)
l:
	n = b + c
	goto b
i:
	c = G
	goto j
}
func Fn66177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, C, D, E, F, G, c, h, n, e, H, o, q, r, K i
	var d, L, N, k, s, O, t, P, f, g, w, Q, x, R, y, z i
	var l, S j
	A = m.G0
	b = A - 48
	m.G0 = b
	l = base.I64_extend_i32_u(l2)
	C = Fn25781(m, b+47, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, v(u(l1))+8))
	c = (F + -1) & base.I32_wrap_i64(j(v(base.I64_extend_i32_u(C^G)*-7046029254386353131)>>32))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E+c<<2)), 0, 4)))
	n = h & 1
	if h == 0 {
		goto a
	}
	if n != 0 {
		goto a
	}
	e = h
e:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if l2 != H&1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = e
b:
	m.G0 = b + 48
	return
d:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = 0
	goto b
a:
	if n == 0 {
		goto c
	}
	q = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = l
	z = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = l
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = r
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(b))+8)) = S
	K = m.G0
	d = K - z
	m.G0 = d
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+c<<2)), 0, 4)))
	k = N + -1
	Fn66262(m, d+q, k, b+q)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if s == r {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = s
	g = O
h:
	if l3 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = g
	*I(p.Add(a, u(l3))) = f
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if f != w {
		goto j
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if g == Q {
		y = 0
		goto k
	}
j:
	x = 24
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f+g&255*x+x)), 0, 4)))
	y = R
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	goto b
f:
	o = *I(p.Add(a, u(e)))
	if o != 0 {
		e = o
		goto e
	}
	goto c
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 6, 1))))
	f = t
	g = P
	goto h
}
func Fn66238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, d, y, z, A, B, C, e, D, c, l, n, E, f, g i
	var h, o, q, F, k, G, H, r, s, K, t, w i
	var L j
	_, _ = A, D
	x = m.G0
	b = x - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 15
	*I(p.Add(a, v(u(b))+16)) = 878726
	L = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = L
	y = Fn66344(m, b+24, 514314, 146, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn66345(m, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	c = e
d:
	l = 2147483647
	n = c + l
	E = *I(p.Add(a, v(u(d))+8))
	if e < 0 {
		goto e
	}
	f = 10
f:
	if u(c) < u(f) {
		goto g
	}
	g = c << 1
h:
	if u(n) < u(g) {
		goto i
	}
	h = g
j:
	o = 16
	if u(o) < u(h) {
		goto k
	}
	q = o
l:
	Fn66133(m, d, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if H < 0 {
		goto m
	}
	r = k
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = r + c
	s = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if t < 0 {
		goto o
	}
	w = t
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = w - c
	m.G0 = b + 32
	return 1
a:
	return 0
c:
	c = C
	goto d
e:
	f = E&l + -1
	goto f
g:
	g = f
	goto h
i:
	h = n
	goto j
k:
	q = h
	goto l
m:
	r = G
	goto n
o:
	w = K
	goto p
}
