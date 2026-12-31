package p283

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p282"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, l, g, n, o, q, r, h, b, d, s, t, w, x i
	var y, e, z, f i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = Fn239(m, l0, j, l0+8, l0+12, l1, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	g = 1
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	q = m.T0[o].(func(*base.Module) i)(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		f = g
		goto b
	}
	h = 0
	b = h
	d = h
d:
	s = Fn4797(m, c)
	a = m.M
	if s <= b {
		goto c
	}
	t = Fn4798(m, c, b)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	b = b + 1
	d = d + base.B2i32(w < 772)
	goto d
a:
	return 0
b:
	return f
c:
	if d != 0 {
		f = g
		goto b
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 531362, 3386, 62910)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 185, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = e
	goto b
	goto c
}
func Fn332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, X, C, D, d, E, e, F, Y, j, G, H, k, Z, l, J i
	var K, n, aa, o, L, N, O, q, ab, P, f, b, c, ac, r, w i
	var ad, Q, R, S, x, y, s, g, h, t, T, ae, U, V, af, ag i
	var ah, ai, aj, W, ak, al, z i
	A = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if X <= l1 {
		z = A
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+60))
	if C != 0 {
		goto h
	}
	D = 3760
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 4)))
	if d == 0 {
		goto e
	}
	if C != 0 {
		goto j
	}
	E = 3764
k:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 4)))
	F = 0
	if d&3 == F {
		goto f
	}
	if e == 0 {
		goto f
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Y != 2 {
		goto l
	}
	g = d
	h = e
b:
	t = g
	T = h
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ae != 2 {
		goto n
	}
	V = t
o:
	if V == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+l1*20)), 4, 4)))
	return base.B2i32(ah != 0)
d:
	return z
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	W = aj + l1*20
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if ak == 0 {
		z = A
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	z = base.B2i32(al != 0)
	goto d
h:
	D = 3768
	goto i
j:
	E = 3772
	goto k
c:
	V = 0
	goto o
a:
	if f == 0 {
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ac == 2 {
		y = b
		s = c
		goto g
	}
	if u(c) < 4 {
		y = b
		s = c
		goto g
	}
	r = b
	w = c
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Q = ad ^ 33686018
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		g = r
		h = w
		goto b
	}
	S = r + 4
	x = w + -4
	if 3 < u(x) {
		r = S
		w = x
		goto p
	}
	y = S
	s = x
g:
	if s == 0 {
		goto c
	}
	g = y
	h = s
	goto b
f:
	f = base.B2i32(e != F)
	b = d
	c = e
	goto a
l:
	j = e + -1
	G = 0
	H = base.B2i32(j != G)
	k = d + 1
	if k&3 == G {
		f = H
		b = k
		c = j
		goto a
	}
	if j == 0 {
		f = H
		b = k
		c = j
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if Z == 2 {
		g = k
		h = j
		goto b
	}
	l = e + -2
	J = 0
	K = base.B2i32(l != J)
	n = d + 2
	if n&3 == J {
		f = K
		b = n
		c = l
		goto a
	}
	if l == 0 {
		f = K
		b = n
		c = l
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aa == 2 {
		g = n
		h = l
		goto b
	}
	o = e + -3
	L = 0
	N = base.B2i32(o != L)
	O = 3
	q = d + O
	if q&O == L {
		f = N
		b = q
		c = o
		goto a
	}
	if o == 0 {
		f = N
		b = q
		c = o
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ab == 2 {
		g = q
		h = o
		goto b
	}
	P = e + -4
	f = base.B2i32(P != 0)
	b = d + 4
	c = P
	goto a
n:
	U = T + -1
	if U != 0 {
		t = t + 1
		T = U
		goto m
	}
	goto c
	goto c
}
func Fn666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, k, l, n, b, o, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == f {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 525115, 1001, 235894)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn654(m, l0, 70, 267, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k) < 16705 {
		d = 1
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 525115, 1016, 235894)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn654(m, l0, 22, 150, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, l, d, n, e, o, g, f, q, r, h, j, k, a i
	c = 1
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 2680, 4)))
	if l == 0 {
		a = c
		goto a
	}
	d = *I(p.Add(b, v(u(l0))+2476))
	if d == 0 {
		a = c
		goto a
	}
	if d != 0 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto e
	}
	g = 0
f:
	if g&8388608 == 0 {
		a = c
		goto a
	}
	f = *I(p.Add(b, v(u(l0))+12))
	if u(f+-770) < 2 {
		goto b
	}
	switch f + -65277 {
	case 0, 2:
		goto b
	case 1:
		a = c
		goto a
	default:
	}
	if f != 256 {
		a = c
		goto a
	}
b:
	if l2 == 0 {
		a = c
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = base.I32_div_u_s(l2+-1, q)
	h = r + 1
	j = *I(p.Add(b, v(u(l0))+2680))
	if u(h) < u(j) {
		goto g
	}
	k = j
h:
	a = k
a:
	return a
c:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = n
	goto d
e:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 4)))
	g = o
	goto f
g:
	k = h
	goto h
}
func Fn702(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, e, j, k, c, f, l, n, o, q, r, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g != 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if u(d) <= u(h) {
		goto c
	}
	e = 0
	if d != 1 {
		b = e
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+76))
	if j != 0 {
		b = e
		goto a
	}
c:
	Fn676(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
e:
	b = 1
a:
	return b
b:
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2432, 4)))
	l = *I(p.Add(a, v(u(l0))+2428))
	if u(f) < u(l) {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2436, 4)))
	if f != n {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+1008))
	if o != 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2440, 4)))
	if q == 241 {
		b = c
		goto a
	}
	Fn661(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
d:
	return 0
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, k, c, l, n, o, q, r, s, b, t, d i
	var w j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2224, 1))))
	if e == 0 {
		return 2
	}
	f = Fn3788(m, l1, 1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn3774(m, l1, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	c = 1
	w = j(*B(p.Add(a, v(u(l0))+2224)))
	l = Fn3788(m, l1, w, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn3775(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = c
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 522350, 105, 294030)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, e, j, k, d, l, g, n, o, q, r, h, s, b i
	c = 0
	if l2 == c {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		if f == 0 {
			b = c
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
			if e == 0 {
				b = c
			} else {
				j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
				if j&2 == 0 {
					b = c
				} else {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
					d = f + k
					l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					if l != 0 {
						b = c
					} else {
						if l1 == 0 {
						} else {
							g = *I(p.Add(a, v(u(d))+4))
							if g == 0 {
							} else {
								n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
								o = *I(p.Add(a, u(d)))
								base.MemoryCopy(m, n, o, g)
							}
							q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
							r = *I(p.Add(a, v(u(d))+4))
							*I(p.Add(a, u(l1))) = q + r
						}
						h = 1
						if l0 == 0 {
							b = h
						} else {
							s = *I(p.Add(a, v(u(d))+4))
							*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = s
							b = h
						}
					}
				}
			}
		}
	}
	return b
}
func Fn1200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, d, l, n, o, e, q, r, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l2 != -1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1109(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1174(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return 1
a:
	return b
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		goto d
	}
	d = Fn1173(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	if d == 0 {
		b = c
		goto a
	}
d:
	n = *I(p.Add(a, u(l0)))
	Fn1109(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = l1
	e = 1
	if l2 == 0 {
		b = e
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	Fn1095(m, q, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = e
		goto a
	}
b:
	return 0
}
func Fn1400(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	if l0 <= 15359 {
		goto c
	}
	a = 256
a:
	if l1 == -1 {
		d = a
		goto d
	}
	if l1 < 160 {
		goto b
	}
	b = i(u(l1) >> 1)
	if u(b) < u(a) {
		goto e
	}
	c = a
f:
	d = c
d:
	return d
b:
	return 0
c:
	if !(l0 <= 7679) {
		a = 192
		goto a
	}
	if !(l0 <= 3071) {
		a = 128
		goto a
	}
	if !(l0 <= 2047) {
		a = 112
		goto a
	}
	if l0 < 1024 {
		goto b
	}
	a = 80
	goto a
e:
	c = b
	goto f
}
func Fn1440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, c, j, k, l, n, d, o, q, e i
	if l0 != l2 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 530033, 22, 443422)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 3, 524550, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	c = 0
	j = Fn1434(m, c, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		e = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	return e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if n != 0 {
		goto e
	}
	d = 419
f:
	o = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = o
	goto b
e:
	d = 418
	goto f
}
func Fn1827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, g, h, l, b, c, n, o, d, q, j i
	e = 786690
	f = 163
	if l0 == 0 {
		b = e
		c = f
		goto b
	}
	if l1 == 0 {
		b = e
		c = f
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if g != 0 {
		goto c
	}
	b = 108
	c = 167
b:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531256, c, 499033)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 37, b, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = d
d:
	return j
c:
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		j = h
		goto d
	}
	b = 106
	c = 171
	goto b
a:
	return 0
}
func Fn1886(m *base.Module, l0 int32, l1 int32) int32 {
	var a, f, g, h, c, j, d, k, l, n, b, o, e, q i
	a = Fn1882(m, l0, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn2571(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 532309, 910, 119818)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 120, c, c)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	d = Fn1874(m, a, l1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto c
	}
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 532309, 914, 119818)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 16, 121, b, b)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = b
c:
	Fn1876(m, a)
	q = m.ExcPending
	if q == 0 {
		return e
	}
a:
	return 0
}
func Fn2006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b, j, k, l, n, o, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if c == 0 {
		goto c
	}
	e = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		return 0
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn2032(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn2038(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = b
	if b == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if k != 1172 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = l | 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = n + 1
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = o + 1
	q = *I(p.Add(a, v(u(l0))+12))
	return base.B2i32(q != 0)
a:
	return 0
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, k, l, g, n, h, o, q, j, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == c {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	if f != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn2573(m, 520677, 986, 43350)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 16, 786689, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return 0
a:
	return b
c:
	h = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h != 1 {
		b = h
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	j = 1
	*I(p.Add(a, v(u(l0))+56)) = q + j
	b = j
	goto a
b:
	return 0
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var d, a, c, b i
	d = m.G0
	a = d - 64
	m.G0 = a
	if l2&1 == 0 {
		Fn2198(m, a, l1)
		Fn2198(m, l0, a)
		c = -2
	} else {
		Fn2198(m, l0, l1)
		c = -1
	}
	b = l2 + c
	for {
		if b == 0 {
			break
		}
		Fn2198(m, a, l0)
		Fn2198(m, l0, a)
		b = b + -2
		continue
		break
	}
	m.G0 = a + 64
	return
}
func Fn2265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, e, f, k, l, n, c, o, q, r, s, t, g, w i
	var x, y, z, A, h i
	_ = z
	j = m.G0
	b = j - 16
	m.G0 = b
	d = b + 12
	e = b + 4
	if d == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	l = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = l
b:
	if e == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
c:
	c = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = *I(p.Add(a, v(u(b))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	g = Fn2263(m, o, q, r, t, c, c, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		h = c
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = Fn3238(m, l0, y, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 1
d:
	m.G0 = b + 16
	return h
a:
	return 0
}
func Fn2482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, j, k, c, l, n, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, 0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 527123, 92, 331657)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 101, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
d:
	m.G0 = b + 16
	return e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = n
	goto d
a:
	return 0
}
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, j, k, c, l, n, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, 0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 524278, 78, 232455)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 146, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
d:
	m.G0 = b + 16
	return e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = n
	goto d
a:
	return 0
}
func Fn2501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, j, k, c, l, n, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, 0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 522137, 78, 65844)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 147, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
d:
	m.G0 = b + 16
	return e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = n
	goto d
a:
	return 0
}
func Fn2519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, j, k, c, l, n, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, 0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 527237, 79, 331636)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 101, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
d:
	m.G0 = b + 16
	return e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = n
	goto d
a:
	return 0
}
func Fn2619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, k, g, l, n, c, h, j, o, q, r, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 256 {
		goto d
	}
	if e != 128 {
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 136, 4)))
	if g == 0 {
		goto a
	}
	l = m.T0[g].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return l
a:
	c = 0
	h = *I(p.Add(a, v(u(l0))+4))
	if h == c {
		d = c
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	if j == 0 {
		d = c
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = m.T0[j].(func(*base.Module, i, i) i)(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
c:
	return d
b:
	return 0
}
func Fn2630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, k, g, l, n, c, h, j, o, q, r, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 256 {
		goto d
	}
	if e != 128 {
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	if g == 0 {
		goto a
	}
	l = m.T0[g].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return l
a:
	c = 0
	h = *I(p.Add(a, v(u(l0))+4))
	if h == c {
		d = c
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	if j == 0 {
		d = c
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = m.T0[j].(func(*base.Module, i, i) i)(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
c:
	return d
b:
	return 0
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, l, n, o, q, c, r, d, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	e = Fn3247(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 116 {
		goto c
	}
	if e != 28 {
		goto d
	}
	g = Fn3253(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	d = j
b:
	s = Fn3181(m, l0, l1, l2, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
d:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 529188, 1747, 252512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 224, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = c
	goto b
c:
	k = Fn3241(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
		d = n
		goto b
	}
a:
	return 0
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, j, k, c, l i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1 != 1 {
		goto a
	}
	g = Fn3434(m, e, d, 1, l2, l3, b+12, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g
c:
	if c < 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = l + 1
d:
	m.G0 = b + 16
	return c
a:
	j = Fn3433(m, e, d, 1, l2, l3, b+12, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
b:
	return 0
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, c i
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = Fn2617(m, f, b, b+76)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn2621(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	r = Fn2615(m, o, b, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = Fn2617(m, t, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		c = 1
		goto c
	}
a:
	c = 0
c:
	m.G0 = b + 80
	return c
b:
	return 0
}
func Fn3452(m *base.Module, l0 int32) int32 {
	l := m.M
	var c, g, a, d, b, e, h, k, n, f i
	c = 0
	if l0 == c {
		f = c
	} else {
		g = i(*B(p.Add(l, base.MemoryEA(m, v(u(l0)), 0, 1))))
		if g == 0 {
			f = c
		} else {
			a = 0
			d = l0 + 1
			b = g
			e = 256
			for {
				if b&255 == 0 {
					break
				}
				h = (i(u(b)>>2) ^ b) & 15
				k = e | base.I32_extend8_s(b)
				n = i(*B(p.Add(l, base.MemoryEA(m, v(u(d)), 0, 1))))
				a = i(j(a<<(uint(h)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(a))>>(uint(base.I64_extend_i32_u(32-h))%64))))) ^ k*k
				d = d + 1
				b = n
				e = e + 256
				continue
				break
			}
			f = i(u(a)>>16) ^ a
		}
	}
	return f
}
func Fn3511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, j, k, c, l, n, o, q, r, s, t i
	var w, x i
	_ = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	e = *I(p.Add(a, v(u(l3))+16))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	b = m.T0[f].(func(*base.Module, i, i, i) i)(m, l1, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l3))+16))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if l2 != 0 {
		goto c
	}
	c = 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, v(u(l3))+20))
	q = m.T0[j].(func(*base.Module, i, i, i, i, i, i) i)(m, c, b, l0, l, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l3))+20))
	t = *I(p.Add(a, v(u(l3))+16))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, b, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	k = *I(p.Add(a, v(u(l3))+4))
	c = k
	goto d
}
func Fn4095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h i
	base.MemoryCopy(m, l0, l1, i(152))
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
b:
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l3
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+24))
	b = Fn3730(m, e<<4, 531984, 203)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = b
	if b != 0 {
		goto e
	}
	return 0
a:
	return 1
d:
	return 0
e:
	g = *I(p.Add(a, v(u(l1))+20))
	c = g<<4 + 16
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+64))
	base.MemoryCopy(m, b, h, c)
	goto a
}
func Fn4306(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, j, c, e, f i
	b = Fn3731(m, 4416, 530730, 68)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		f = 0
		goto b
	}
	d = Fn2713(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	if d != 0 {
		goto c
	}
	Fn3734(m, b, 530730, 73)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	return f
a:
	return 0
c:
	c = 1
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = c
	e = b + 320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	*I(p.Add(a, v(u(l0))+20)) = 1
	f = c
	goto b
}
func Fn4429(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, j, d, k, e, l, f, n, g, o, q i
	b = Fn3731(m, 28, 528139, 98)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = Fn4025(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	d = Fn4430(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	e = Fn4430(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = Fn4780(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	g = Fn4780(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	if c == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn4426(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, d, l, n, e, c, f, g i
	if l3 <= l1+-11 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 532353, 38, 1071400)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 4, 110, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	n = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(n)
	e = l0 + 2
	c = l1 - l3 + -3
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, e, i(255), c)
c:
	f = e + c
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	if l3 == g {
		goto d
	}
	base.MemoryCopy(m, f+1, l2, l3)
d:
	return 1
a:
	return 0
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, n, o, q, r, s, t, w i
	var x, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = Fn4149(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 26 {
		d = 0
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 530528, 162, 536569)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 35, 101, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn4246(m, n, 9582716, l1, l2, r, 1, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, g, a, h, f, k, l, d i
	var e j
	c = 0
	g = m.G0
	a = g - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a+44)), 0, 4))) = c
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+36)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 8))) = e
	*I(p.Add(b, v(u(a))+16)) = l0
	*I(p.Add(b, v(u(a))+12)) = 5
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 8, 4)))
	if f == c {
		d = c
		goto a
	}
	k = m.T0[f].(func(*base.Module, i, i) i)(m, l2, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 1 <= k {
		d = c
		goto a
	}
	d = -1
a:
	m.G0 = a + 48
	return d
b:
	return 0
}
func Fn5084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, k, f, l, g, n, o, h, q, j, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	switch l1 {
	case 0:
		b = l0
		goto b
	case 1:
		goto d
	default:
		d = c
	}
a:
	return d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	return base.B2i32(k == 0)
d:
	b = l0 + 4
	goto b
e:
	f = Fn5080(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = f
	if f == 0 {
		d = c
		goto a
	}
	g = Fn1167(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = g
	h = *I(p.Add(a, u(b)))
	if g != 0 {
		goto f
	}
	Fn5081(m, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = 0
		*I(p.Add(a, u(b))) = j
		return j
	}
c:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 0
	d = 1
	goto a
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, r, d, s, f, t, g, h, j, w, x, e, l, y, z i
	var n, A, o, C, q, c i
	_ = s
	if l2 == 0 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	k = b & 2
	if k == 0 {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if r&4 == 0 {
		goto b
	}
f:
	if b&1 == 0 {
		goto g
	}
	h = i(u(b)>>4) & 1
d:
	return h
e:
	j = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 1))))
	if w&2 == j {
		c = j
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if x&134 != 128 {
		c = j
		goto a
	}
	e = 0
	l = Fn5372(m, l1, 83, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if l < 0 {
		c = e
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+56))
	n = Fn5434(m, z, l)
	a = m.M
	if n != 0 {
		goto i
	}
	o = 0
j:
	if o == 0 {
		c = e
		goto a
	}
	C = i(*B(p.Add(a, v(u(l1))+132)))
	if C&4 == 0 {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	if q&8 == 0 {
		c = e
		goto a
	}
	c = base.B2i32(q&257 == 0)
a:
	return c
c:
	h = g
	goto d
b:
	g = 0
	goto c
g:
	d = 8256
	s = base.B2i32(b&d == d)
	if b&d == d {
		goto k
	}
	f = 4
l:
	if b&d == d {
		g = f
		goto c
	}
	if k != 0 {
		g = f
		goto c
	}
	if b&8 == 0 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if t&7 == 0 {
		goto b
	}
	h = 5
	goto d
k:
	f = 3
	goto l
h:
	return 0
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = base.B2i32(0 < A)
	goto j
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, c, k, g, e, l, n, o, d, q, r, s, t, w i
	var x, y, h i
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	c = f
c:
	if l2 != 0 {
		goto d
	}
	g = -1
e:
	if g <= c {
		goto f
	}
	e = 0
	if l2 == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l <= c {
		d = 0
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+c<<2)), 0, 4)))
	d = o
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = Fn5261(m, b+12, q, r, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		c = c + 1
		goto c
	}
	w = *I(p.Add(a, v(u(b))+12))
	Fn5262(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = 0
g:
	m.G0 = b + 16
	return h
f:
	y = *I(p.Add(a, v(u(b))+12))
	h = y
	goto g
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = k
	goto e
b:
	return 0
}
func Fn5289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, f, j, c, k, d, l, n i
	if l1 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531962, 34, 899426)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 34, 786690, f, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	c = Fn3730(m, e+1, 531962, 37)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	return 0
a:
	return 0
d:
	d = *I(p.Add(a, u(l1)))
	if d == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	base.MemoryCopy(m, c, l, d)
e:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(n)
	return c
}
func Fn5499(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h, j, k, l, n i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if b == 0 {
		goto b
	}
	d = m.T0[b].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
b:
	c = *I(p.Add(a, v(u(l0))+16))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if f != 0 {
		goto d
	}
	Fn5522(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+16)) = 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	Fn5465(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+84)) = 0
	k = *I(p.Add(a, v(u(l0))+80))
	Fn4942(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
	Fn3576(m, 5, l0, l0+124)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 8))) = 0
		return
	}
a:
	return
}
func Fn5568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k i
	var l, n j
	b = Fn2816(m, l1, 1072115)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if d&1048832 != 256 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 20
c:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 4))) = e
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = n
	return 1
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	h = Fn5563(m, 9604452, l1, l0, l2, l3, f, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return h
	}
b:
	return 0
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, d, j, e, k, l, n, o, q, f i
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	d = Fn5631(m, c, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = c
		goto b
	}
	e = Fn3128(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3229(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = n
	if l0 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn4602(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = e
c:
	f = e
b:
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, d, j, e, k, l, n, o, q, f i
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	d = Fn5631(m, c, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = c
		goto b
	}
	e = Fn3244(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3229(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = n
	if l0 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1783(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = e
c:
	f = e
b:
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn5641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, d, j, e, k, l, n, o, q, f i
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	d = Fn5631(m, c, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = c
		goto b
	}
	e = Fn3249(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3229(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = n
	if l0 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2255(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = e
c:
	f = e
b:
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = l0 + 208
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	d = i(*B(p.Add(a, v(u(l0))+52)))
	if d&1 == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	e = Fn4088(m, b, l1, l3, l2, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
c:
	return 0
a:
	return 1
d:
	if c == 0 {
		goto f
	}
	j = Fn4089(m, b, l1, l3, l2, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	goto a
e:
	g = Fn4086(m, b, l1, l3, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	goto a
b:
	return 0
f:
	l = Fn4087(m, b, l1, l3, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, k, l, n, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	if b != -1 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 521562, 120, 313624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 166, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	if l3 != 0 {
		goto c
	}
	d = 1
	e = b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	return d
a:
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+372))
	d = k
	e = n
	goto d
}
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var f, a, g, h, j, k, l, c, n, d, o, q, r, s, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = Fn6827(m, g, l1, a+12, a+8)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	e = 1
c:
	m.G0 = a + 16
	return e
b:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	l = *I(p.Add(b, v(u(a))+8))
	c = *I(p.Add(b, u(l0)))
	if c != 0 {
		goto d
	}
	d = 0
e:
	o = Fn6349(m, k, l, a, l3, l4, a, a, d, l0+4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(b, v(u(a))+12))
	Fn3734(m, r, 526960, 92)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		e = o
		goto c
	}
a:
	return 0
d:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = n
	goto e
}
func Fn6904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, k, r, d, h, l, s, t, w, x, j, e, n, y, f i
	var o, q, z, A, B, C, b i
	g = 0
	if l1 == g {
		d = g
		goto c
	}
	c = l1
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		d = g
		goto c
	}
	r = Fn9471(m, 520139, k)
	a = m.M
	if r != 0 {
		goto f
	}
	d = c
c:
	if d == 0 {
		goto g
	}
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l == h {
		b = h
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = Fn3859(m, d, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = h
		goto a
	}
g:
	j = 0
	if l1 == j {
		f = j
		goto d
	}
	e = l1
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n == 0 {
		f = j
		goto d
	}
	y = Fn9471(m, 66308, n)
	a = m.M
	if y != 0 {
		goto i
	}
	f = e
d:
	if f == 0 {
		goto j
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	if q == 0 {
		b = o
		goto a
	}
	z = Fn2817(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn3859(m, f, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		b = o
		goto a
	}
j:
	b = 1
a:
	return b
f:
	c = c + 20
	goto e
b:
	return 0
i:
	e = e + 20
	goto h
}
func Fn6928(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, c, r, s, t, w i
	var x j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6926(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = Fn5724(m, f, g, b+12, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+8))
	o = Fn5724(m, l, n, b+4, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	c = 32
	r = Fn5715(m, b+c, l0+c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = t
	return b
b:
	return 0
a:
	return 0
c:
	Fn6929(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6939(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, c, r, s, t, w i
	var x j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6938(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = Fn5724(m, f, g, b+24, b+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, v(u(l0))+20))
	o = Fn5724(m, l, n, b+16, b+20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	c = 4
	r = Fn5715(m, b+c, l0+c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = t
	return b
b:
	return 0
a:
	return 0
c:
	Fn6940(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6962(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3067(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn5714(m, l0+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3736(m, f, g, 528754, 330)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn3736(m, j, k, 528754, 331)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn3736(m, n, o, 528754, 332)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		base.MemoryFill(m, l0+4, i(0), i(48))
		*I(p.Add(a, u(l0))) = b
		return
	}
a:
	return
}
func Fn7095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, j, k, c, l i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if l1 != 1 {
		goto a
	}
	g = Fn3434(m, e, d, 0, l2, l3, b+12, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g
c:
	if c < 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+108)) = l + 1
d:
	m.G0 = b + 16
	return c
a:
	j = Fn3433(m, e, d, 0, l2, l3, b+12, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
b:
	return 0
}
func Fn7252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, h, j, c, d, e, f, g, k, l, a i
	if l1&131 == 0 {
		return 1
	}
	b = 3
	if l1&b != b {
		goto d
	}
	h = Fn4576(m, l0)
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return base.B2i32(h != 0)
d:
	c = 1
	if l1&c == 0 {
		goto e
	}
	d = l1 & 2
	e = Fn4730(m, l0)
	f = 0
	g = base.B2i32(d == 0) & base.B2i32(e != f)
	if d == f {
		a = g
		goto a
	}
	if e != 0 {
		goto b
	}
	a = g
a:
	return a
c:
	return 0
b:
	k = Fn4574(m, l0)
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	a = base.B2i32(k != 0)
	goto a
e:
	if l1&2 == 0 {
		a = c
		goto a
	}
	goto b
	goto b
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, n, o, d, e, g, h, j, k, q, r, l, s, t, c i
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(n) < u(l3) {
		c = f
	} else {
		o = *I(p.Add(a, v(u(l0))+4))
		if o == 0 {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			if u(r-l) < u(l2) {
				c = f
			} else {
				if l2 == 0 {
				} else {
					s = *I(p.Add(a, v(u(l0))+20))
					base.MemoryCopy(m, l1, s+l, l2)
				}
				t = *I(p.Add(a, v(u(l0))+32))
				*I(p.Add(a, v(u(l0))+32)) = t + l2
				c = 1
			}
		} else {
			d = l1
			e = l2
			for {
				if e == 0 {
					c = 1
					break
				}
				g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
				h = g<<13 ^ g
				j = i(u(h)>>17) ^ h
				k = j<<5 ^ j
				*I(p.Add(a, v(u(l0))+44)) = k
				q = k & 255
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
				d = d + 1
				e = e + -1
				continue
				break
			}
		}
	}
	return c
}
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, d, f, g, h, e, j, k, l, n, o, q, a i
	b = 0
	if l2 != 0 {
		goto d
	}
	c = 0
	d = 9683120
e:
	f = Fn6995(m, l0, l1)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		a = b
		goto b
	}
	if c == 0 {
		goto c
	}
	if l3 != 0 {
		goto f
	}
	e = 1
g:
	if e != 0 {
		goto c
	}
	j = Fn7845(m, l0, -1, l3)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		a = b
		goto b
	}
c:
	l = Fn6986(m, l0, -1, d, 11)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		a = b
		goto b
	}
	o = Fn6996(m, l0, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	a = base.B2i32(o != 0)
b:
	return a
d:
	if l2 != 4096 {
		a = b
		goto b
	}
	c = 1
	d = 9683131
	goto e
a:
	return 0
f:
	h = Fn9463(m, l3, 17638484, 20)
	e = base.B2i32(h == 0)
	goto g
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, h, c, j, d, e, f, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = i(*B(p.Add(a, v(u(l0))+80)))
	c = 1
	m.T0[b].(func(*base.Module, i, i, i, i, i, i))(m, l2, l1, l3, g, l0+32, i(u(h)>>(uint(c)%32))&c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return 1
c:
	d = l0 + 32
	e = *I(p.Add(a, v(u(l0))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = i(*B(p.Add(a, v(u(l0))+80)))
	if k&2 == 0 {
		goto d
	}
	Fn4058(m, l2, l1, l3, f, d, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	return 0
d:
	Fn4059(m, l2, l1, l3, f, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8177(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 9687496
	*I(p.Add(a, u(l0))) = 9687476
	*I(p.Add(a, v(u(l0))+4)) = 9686584
	b = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < b {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+36))
	d = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, c, d&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	e = Fn8423(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn8067(m, l0+56)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		Fn9018(m, l0, 140)
		a = m.M
		return
	}
b:
	return
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, e, f, g, d, c, o, q, r, s, t, w, x, y i
	var h i
	var z j
	_, _ = t, y
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if l1 == l {
	} else {
		if l1 == -1 {
			f = 17643464
		} else {
			f = l1
		}
		*I(p.Add(a, k[0])) = f
	}
	g = -1
	if e != 0 {
		d = e
	} else {
		d = g
	}
	if d == 17643464 {
		c = g
	} else {
		c = d
	}
	*I(p.Add(a, v(u(b))+8)) = c
	o = *I(p.Add(a, v(u(b))+12))
	q = Fn9427(m, l0, l2, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		s = i(m.ExcTag)
		z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		t = Fn8319(m, b+8)
		a = m.M
		w = m.ExcPending
		if w != 0 {
		} else {
			{
				m.ExcTag = u(s)
				m.ExcVals[0] = v(z)
				m.ExcPending = 1
			}
		}
		return 0
	}
	if c == 0 {
	} else {
		x = 0
		y = *I(p.Add(a, k[0]))
		if c == x {
		} else {
			if c == -1 {
				h = 17643464
			} else {
				h = c
			}
			*I(p.Add(a, k[0])) = h
		}
	}
	m.G0 = b + 16
	return q
}
func Fn8866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, d, e, f, b, o, g, c, q, h, r, s, t, w i
	var j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if k == -1 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, v(u(l1))+12))
	f = l
	b = n
c:
	if u(f) <= u(b) {
		j = 0
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	g = 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+b<<(uint(g)%32))), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	h = q & 3
	if h == g {
		goto d
	}
	return base.B2i32(h == 0)
b:
	d = 0
	*I(p.Add(a, v(u(l1))+12)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l1))+16)) = e
	f = e
	b = d
	goto c
a:
	return j
d:
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = t
		goto a
	}
	return 0
}
func Fn9092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, d, e i
	var f, g, h, n j
	k = m.G0
	b = k - 16
	m.G0 = b
	c = Fn9115(m, l0, 1, b+8)
	a = m.M
	if c == 0 {
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
		f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*J(p.Add(a, u(l1))) = h
		n = f - h*g
		*U(p.Add(a, v(u(l1))+8)) = u(n)
		e = d
	} else {
		l = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = c
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn9204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, d, j, e, k, l, f, c, n, g i
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	d = Fn9152(m, l0, a+12)
	b = m.M
	if l0 != 0 {
		f = l0
		c = d
		goto a
	}
	if d != 68 {
		f = l0
		c = d
		goto a
	}
	j = *I(p.Add(b, v(u(a))+12))
	e = Fn9055(m, j)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	l = Fn9152(m, e, a+12)
	b = m.M
	f = e
	c = l
a:
	if c == 0 {
		g = f
		goto d
	}
	n = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(n+28)), 0, 4))) = c
c:
	g = 0
d:
	m.G0 = a + 16
	return g
b:
	return 0
}
func Fn9277(m *base.Module, l0 float64) float64 {
	var b, r, s, a, g, t, w, c, x, l, n, y, o, e, z, h d
	var q, A d
	var B, f, C j
	var D, k i
	b = base.F64_abs(l0)
	B = base.I64_reinterpret_f64(l0)
	D = base.I32_wrap_i64(j(v(B)>>52)) & 2047
	if 1021 < u(D) {
		goto e
	}
	if u(D) < 991 {
		q = b
		goto f
	}
	r = base.F64_add(b, b)
	a = base.F64_add(r, base.F64_div(base.F64_mul(b, r), base.F64_sub(d(1), b)))
g:
	f = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < f {
		goto h
	}
	if v(f) < 13830554455654793216 {
		goto i
	}
	if base.F64_eq(a, d(-1)) != 0 {
		z = math.Float64frombits(v(0xfff0000000000000))
		goto b
	}
	h = base.F64_div(base.F64_sub(a, a), d(0))
a:
	q = base.F64_mul(h, d(0.5))
f:
	if B < 0 {
		goto j
	}
	A = q
k:
	return A
e:
	s = base.F64_div(b, base.F64_sub(d(1), b))
	a = base.F64_add(s, s)
	goto g
b:
	h = z
	goto a
c:
	n = base.F64_div(c, base.F64_add(c, d(2)))
	y = base.F64_mul(c, base.F64_mul(c, d(0.5)))
	o = base.F64_mul(n, n)
	e = base.F64_mul(o, o)
	z = base.F64_add(base.F64_mul(l, d(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(n, base.F64_add(y, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_add(base.F64_mul(l, d(1.9082149292705877e-10)), x)), y)))
	goto b
d:
	g = base.F64_add(a, d(1))
	C = base.I64_reinterpret_f64(g)
	k = base.I32_wrap_i64(j(v(C)>>32)) + 614242
	if 1129316351 < u(k) {
		w = d(0)
		goto l
	}
	if 1074790399 < u(k) {
		goto m
	}
	t = base.F64_sub(a, base.F64_add(g, d(-1)))
n:
	w = base.F64_div(t, g)
l:
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(k&1048575+1072079006)<<32|C&4294967295), d(-1))
	x = w
	l = base.F64_convert_i32_s(i(u(k)>>20) + -1023)
	goto c
h:
	if v(f) <= 9218868437227405311 {
		goto d
	}
	h = a
	goto a
i:
	if !(2034237440 <= u(base.I32_wrap_i64(j(v(f)>>31)))) {
		h = a
		goto a
	}
	if 13822319959671308288 <= v(f) {
		goto d
	}
	c = a
	x = d(0)
	l = d(0)
	goto c
m:
	t = base.F64_add(base.F64_sub(a, g), d(1))
	goto n
j:
	A = base.F64_neg(q)
	goto k
}
func Fn9332(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n i
	d = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	if l0 == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 109, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(f)
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 110, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(g)
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(h)
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(j)
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 113, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(k)
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 114, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))) = b(l)
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 115, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))) = b(n)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = -1
	return
}
func Fn9378(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, e, b, n, o, f i
	_ = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c + -1 | c
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, v(u(l0))+24))
	if g == h {
		goto a
	}
	d = 0
	j = *I(p.Add(a, v(u(l0))+32))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = 0
	*I(p.Add(a, v(u(l0))+24)) = e
	*J(p.Add(a, v(u(l0))+16)) = 0
	b = *I(p.Add(a, u(l0)))
	if b&4 == e {
		goto c
	}
	*I(p.Add(a, u(l0))) = b | 32
	return -1
b:
	return 0
c:
	n = *I(p.Add(a, v(u(l0))+40))
	o = *I(p.Add(a, v(u(l0))+44))
	f = n + o
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = f
	return b << 27 >> 31
}
func Fn9481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var h, f, a, g, b, j, k, l, n, c, d, o, q, r i
	if l2 == 0 {
		return 0
	}
	h = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
		goto b
	}
	o = l1
	q = 0
c:
	r = i(*B(p.Add(e, base.MemoryEA(m, v(u(o)), 0, 1))))
	return q - r
b:
	f = l0 + 1
	a = l1
	g = l2 + -1
	b = h
d:
	j = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 1))))
	if b&255 != j {
		c = a
		d = b
		goto a
	}
	if j == 0 {
		c = a
		d = b
		goto a
	}
	if g == 0 {
		c = a
		d = b
		goto a
	}
	k = 1
	l = a + k
	n = i(*B(p.Add(e, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n != 0 {
		f = f + k
		a = l
		g = g + -1
		b = n
		goto d
	}
	c = l
	d = 0
a:
	o = c
	q = d & 255
	goto c
}
func Fn9626(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, e, h, f i
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(d)
	c = Fn52206(m, 2112, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c, i(0), i(2104))
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2104, 8))) = 1
	e = Fn52206(m, 8192, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		goto d
	}
	Fn9058(m, f)
	a = m.M
d:
	*I(p.Add(a, u(l0))) = 0
b:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return l0
c:
	*J(p.Add(a, u(l0))) = 0
	goto b
a:
	return 0
}
func Fn10560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, g, e, t, k, w, f, x, l, y, n, z, o, A, C i
	var D, q i
	var d, r j
	c = Fn9693(m, 128, l1, 9685386)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
		e = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
		t = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		k = 15060140
		*I(p.Add(a, v(u(c))+44)) = k
		*B(p.Add(a, v(u(c))+40)) = b(e)
		*I(p.Add(a, v(u(c))+36)) = e
		*I(p.Add(a, v(u(c))+32)) = k
		*I(p.Add(a, v(u(c))+28)) = e
		*J(p.Add(a, v(u(c))+20)) = d
		*I(p.Add(a, u(c))) = 9948048
		w = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(w)
		*H(p.Add(a, v(u(c))+96)) = h(e)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = d
		f = 1
		*B(p.Add(a, v(u(c))+76)) = b(f)
		*J(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(f)
		*J(p.Add(a, v(u(c))+56)) = d
		x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if x&4096 != 0 {
			l = f
		} else {
			l = 3
		}
		*I(p.Add(a, v(u(c))+52)) = l
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = r
		y = m.G1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = z
		*I(p.Add(a, v(u(n))+8)) = c
		o = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(o)
		*I(p.Add(a, u(c))) = 9947380
		*J(p.Add(a, v(u(c))+112)) = 0
		*I(p.Add(a, v(u(c))+48)) = 4
		*I(p.Add(a, v(u(c))+44)) = g
		A = 15
		*B(p.Add(a, v(u(c))+98)) = b(A)
		*I(p.Add(a, v(u(c))+80)) = o
		C = 7937
		*H(p.Add(a, v(u(c))+103)) = h(C)
		D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
		if D&4096 != 0 {
			q = 1
		} else {
			q = 3
		}
		*I(p.Add(a, v(u(c))+52)) = q
	}
	return c
}
func Fn10651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, j, k, l, n, e, o, q, r, s, f i
	g = m.G0
	c = g - 48
	m.G0 = c
	d = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 300, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, c+8, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		f = d
		goto b
	}
	n = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6328, 1))) = b(o)
	q = *I(p.Add(a, v(u(e))+1764))
	r = Fn27292(m, c+8, q, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
b:
	m.G0 = c + 48
	return f
a:
	return 0
}
func Fn10794(m *base.Module, l0 int32) int64 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, c, t, w i
	var x, d, e, f j
	g = m.G0
	a = g - 48
	m.G0 = a
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 412, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l != 0 {
		f = 0
	} else {
		o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		q = *I(p.Add(b, v(u(a))+24))
		r = *I(p.Add(b, v(u(a))+16))
		s = *I(p.Add(b, v(u(a))+12))
		if s != 0 {
			c = 0
		} else {
			c = r * 24
		}
		t = *I(p.Add(b, v(u(a))+20))
		x = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))))
		d = base.I64_extend_i32_s(o|q<<6|(c+t)<<12)<<24 + x
		w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 1))))
		if w != 0 {
			e = 0 - d
		} else {
			e = d
		}
		f = e
	}
	m.G0 = a + 48
	return f
}
func Fn10796(m *base.Module, l0 int32) int64 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, c, t, w i
	var x, d, e, f j
	g = m.G0
	a = g - 48
	m.G0 = a
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 416, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l != 0 {
		f = 0
	} else {
		o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		q = *I(p.Add(b, v(u(a))+24))
		r = *I(p.Add(b, v(u(a))+16))
		s = *I(p.Add(b, v(u(a))+12))
		if s != 0 {
			c = 0
		} else {
			c = r * 24
		}
		t = *I(p.Add(b, v(u(a))+20))
		x = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))))
		d = base.I64_extend_i32_s(o|q<<6|(c+t)<<12)<<24 + x
		w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 1))))
		if w != 0 {
			e = 0 - d
		} else {
			e = d
		}
		f = e
	}
	m.G0 = a + 48
	return f
}
func Fn10801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 408, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn27275(m, l3, l1, l2, l4, f, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn27277(m, b, l5)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return h
	}
a:
	return 0
}
func Fn10822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, c, g, k, d, s, l, e, f i
	var n, o j
	q = l3
	r = l4
	if l6 == 31 {
		c = 6
	} else {
		c = l6
	}
	if c != 0 {
		g = c + 20
	} else {
		g = 19
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	k = 0
	*H(p.Add(a, v(u(l0))+16)) = h(k)
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = k
	base.MemoryFill(m, l0+56, i(0), i(40))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = d
	s = 1
	*B(p.Add(a, v(u(l0))+136)) = b(s)
	*J(p.Add(a, v(u(l0))+128)) = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = o
	*J(p.Add(a, v(u(l0))+112)) = o
	*H(p.Add(a, v(u(l0))+108)) = h(d)
	*B(p.Add(a, v(u(l0))+107)) = b(r)
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	*I(p.Add(a, v(u(l0))+100)) = d
	*I(p.Add(a, v(u(l0))+96)) = g
	if l2 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	l = 0
	*H(p.Add(a, v(u(l0))+104)) = h(l)
	*I(p.Add(a, v(u(l0))+48)) = l
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 9768564
	e = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = e | 128
	f = i(*B(p.Add(a, v(u(l0))+107)))
	if f == 0 {
	} else {
		if f&8 != 0 {
		} else {
			*I(p.Add(a, v(u(l0))+100)) = e | 1152
			if f&4 == 0 {
			} else {
				*I(p.Add(a, v(u(l0))+100)) = e | 9344
			}
		}
	}
	return l0
}
func Fn10829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l, n, o i
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if c != 0 {
		goto a
	}
	f = Fn28761(m, l1, 249994, 9)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, d, j, h, 1441999, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, v(u(l1))+4)) = n
		goto c
	}
b:
	return
}
func Fn10856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l, n, o i
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if c != 0 {
		goto a
	}
	f = Fn28761(m, l1, 397532, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, d, j, h, 1442017, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, v(u(l1))+4)) = n
		goto c
	}
b:
	return
}
func Fn10863(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var g, c, e, h, k, l i
	var f, d j
	_ = h
	if l1 < 0 {
		goto a
	}
	if 2155 < v(l1) {
		goto a
	}
	if 1800 < v(l1+-100) {
		goto c
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(c)
	e = 1
	h = Fn10626(m, l0, e, 1264, e, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	return 3
c:
	if base.B2i32(l1 == 0) == 0 {
		goto e
	}
	d = 0
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(d)
	return 0
d:
	return 0
e:
	if !(69 < v(l1)) {
		d = l1 + 100
		goto b
	}
	if 1900 < v(l1) {
		goto f
	}
	f = l1
g:
	d = f
	goto b
f:
	f = l1 + -1900
	goto g
}
func Fn10899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l, n, o i
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if c != 0 {
		goto a
	}
	f = Fn28761(m, l1, 396564, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, d, j, h, 1442013, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, v(u(l1))+4)) = n
		goto c
	}
b:
	return
}
func Fn11037(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var l, g, k, n, o, q, r, s, d, t, w, x, e, y, z i
	var A, f, c, C, D j
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	A = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	if v(A) <= v(l1+-1) {
		goto d
	}
	d = 0
	c = l1
b:
	t = *I(p.Add(a, v(u(l0))+156))
	switch t + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	case 7:
		goto i
	}
a:
	return d
d:
	g = 1
	k = 0
	n = Fn10626(m, l0, g, 1265, g, k, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto j
	}
	f = 0
	if l1 != f {
		goto c
	}
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6244, 4)))
	if s != 0 {
		goto c
	}
	d = 0
	c = f
	goto b
j:
	return 0
c:
	d = 4
	c = f
	goto b
i:
	z = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = c
	goto a
h:
	y = *I(p.Add(a, v(u(l0))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = u(c)
	goto a
g:
	e = *I(p.Add(a, v(u(l0))+4))
	C = j(v(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(C)
	D = j(v(c) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(D)
	*B(p.Add(a, u(e))) = b(c)
	goto a
f:
	x = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(c)
	goto a
e:
	w = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(c)
	goto a
}
func Fn11520(m *base.Module, l0 int32) int64 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, c, t, w i
	var x, d, e, f j
	g = m.G0
	a = g - 48
	m.G0 = a
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 236, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l != 0 {
		f = 0
	} else {
		o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		q = *I(p.Add(b, v(u(a))+24))
		r = *I(p.Add(b, v(u(a))+16))
		s = *I(p.Add(b, v(u(a))+12))
		if s != 0 {
			c = 0
		} else {
			c = r * 24
		}
		t = *I(p.Add(b, v(u(a))+20))
		x = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))))
		d = base.I64_extend_i32_s(o|q<<6|(c+t)<<12)<<24 + x
		w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 1))))
		if w != 0 {
			e = 0 - d
		} else {
			e = d
		}
		f = e
	}
	m.G0 = a + 48
	return f
}
func Fn11571(m *base.Module, l0 int32) int64 {
	a := m.M
	var s, c, t, g, w, x, h, y, d, e, z, k, A, f, l, C i
	var D, n, E, o, q, F i
	var r j
	s = m.G0
	c = s - 48
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 232, 4)))
	h = m.T0[x].(func(*base.Module, i, i, i) i)(m, g, c+8, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		r = 0
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		if e|d != 0 {
			k = d*365 + e*31 + z + -31
			if 2 < u(e) {
				A = base.I32_div_s(e<<2+23, i(-10))
				f = d
				l = k + A
			} else {
				f = d + -1
				l = k
			}
			C = base.I32_div_s(f, i(4))
			D = base.I32_div_s(f, i(100))
			n = 3
			E = base.I32_div_s(D*n+n, i(-4))
			o = C + l + E
		} else {
			o = 0
		}
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
		F = base.I32_rem_s(o+q+5, i(7))
		r = base.I64_extend_i32_s(F) + base.I64_extend_i32_u(q)
	}
	m.G0 = c + 48
	return r
}
func Fn11647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, d, s, t, w i
	var x, y, z, b i
	if l0 == l1 {
		return 1
	}
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 2 {
		b = c
		goto b
	}
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 672, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 47 {
		b = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if o != q {
		b = c
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, v(u(l1))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, d, t, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = y
b:
	return b
a:
	return 0
}
func Fn11934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, l, g, n, o, q, r, c, s, h, d, j, e i
	f = 1
	k = Fn12006(m, l0, l1, 0, 2, f, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = f
		goto b
	}
	g = 1
	n = Fn12006(m, l0, l1, 2, 3, g, 246)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 1))))
	s = 11
	*B(p.Add(a, v(u(l0))+98)) = b(s)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	h = 6
	if u(c) < u(h) {
		goto c
	}
	d = h
d:
	*B(p.Add(a, v(u(l0))+104)) = b(d)
	j = 0
	*I(p.Add(a, v(u(l0))+80)) = d + base.B2i32(c != j) + 10
	e = j
b:
	return e
a:
	return 0
c:
	d = c
	goto d
}
func Fn11990(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, h, j, l, e, n, o, q, r, f, s, t, w, x i
	var b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, d, l0, 883437)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	e = *I(p.Add(a, k[1]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, e, l0, 883245)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	f = *I(p.Add(a, k[1]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, f, l0, 854480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = base.B2i32(w == 0)
b:
	return b
a:
	return 0
}
func Fn11993(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, g, t, e, w, l, x, n, y, o, z, f, A, q i
	var c, r j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		l = e
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = r
	x = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	*I(p.Add(a, v(u(n))+8)) = l0
	o = 6
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	*I(p.Add(a, u(l0))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	*I(p.Add(a, v(u(l0))+48)) = o
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	z = 257
	*H(p.Add(a, v(u(l0))+105)) = h(z)
	*I(p.Add(a, v(u(l0))+80)) = 0
	f = 1
	*B(p.Add(a, v(u(l0))+103)) = b(f)
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	A = *I(p.Add(a, k[2]))
	if A&4096 != 0 {
		q = f
	} else {
		q = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = q
	return l0
}
func Fn11994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, o, q, f, r, e, s, g, t, k, w, x, y, z, A, l i
	var C i
	var c, n, D j
	d = 0
	o = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	t = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(k))+8)) = l0
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(x)
	*I(p.Add(a, u(l0))) = 9947380
	*J(p.Add(a, v(u(l0))+112)) = 0
	Fn11995(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		z = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = o
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if A != 1 {
		} else {
			l = 0
			*I(p.Add(a, v(u(l0))+36)) = l
			*B(p.Add(a, v(u(l0))+40)) = b(l)
			C = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, C)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(z)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn12112(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, d, k, l, n, o, q, e, r, s i
	var c, f, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	c = m.T0[l].(func(*base.Module, i) j)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		g = 0
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+107)))
	if r == 0 {
		goto c
	}
	return c
a:
	return 0
b:
	return g
c:
	if c != j(-9223372036854775807-1) {
		goto d
	}
	Fn13471(m, l0, 774777)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
d:
	f = c >> 63
	g = c ^ f - f
	goto b
}
func Fn12677(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, b, h, j, c, k, e, l, n, o, q, r i
	var s, f d
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	c = m.T0[j].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = d(0)
c:
	m.G0 = b + 16
	return f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, u(c)))
	n = *I(p.Add(a, v(u(c))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	s = m.T0[q].(func(*base.Module, i, i, i, i, i) d)(m, e, l, n, b+8, b+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = s
		goto c
	}
a:
	return d(0)
}
func Fn13003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, l, e, n, f, o, q, d i
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 232, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, c+8, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
	if e != 0 {
		d = 0
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	*B(p.Add(a, v(u(l1))+12)) = b(f)
	*J(p.Add(a, u(l1))) = 1
	d = l1
a:
	m.G0 = c + 48
	return d
c:
	o = Fn28816(m, c+8, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = o
		goto a
	}
b:
	return 0
}
func Fn13004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, l, e, n, f, o, q, d i
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 236, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
	if e != 0 {
		d = 0
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	*B(p.Add(a, v(u(l1))+12)) = b(f)
	*J(p.Add(a, u(l1))) = 1
	d = l1
a:
	m.G0 = c + 48
	return d
c:
	o = Fn28816(m, c+8, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = o
		goto a
	}
b:
	return 0
}
func Fn13050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, k, l, n, o, f, q, g, h, j, e i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if b == d {
		e = d
		goto b
	}
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if c == 2 {
		goto a
	}
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if l != 0 {
		goto c
	}
	n = i(*B(p.Add(a, v(u(b))+107)))
	if n&8 == 0 {
		goto a
	}
c:
	o = i(*H(p.Add(a, v(u(b))+104)))
	if o < k {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = 3107
e:
	j = f
f:
	*I(p.Add(a, v(u(l1))+4)) = j
	e = 1
b:
	return e
a:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 101, 1))))
	if q&2 == 0 {
		e = d
		goto b
	}
	if c == 1 {
		goto g
	}
	g = 3818
h:
	if c != 0 {
		goto i
	}
	h = 3109
j:
	j = h
	goto f
d:
	f = 3767
	goto e
g:
	g = 3768
	goto h
i:
	h = g
	goto j
}
func Fn13123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, q, g, r, e, s, k, t, l, w, f, x, n i
	var c, o j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	t = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(l))+8)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 0
	*I(p.Add(a, v(u(l0))+140)) = l4
	*I(p.Add(a, v(u(l0))+136)) = l3
	*I(p.Add(a, v(u(l0))+132)) = l2
	*I(p.Add(a, v(u(l0))+128)) = l1
	f = 0
	*B(p.Add(a, v(u(l0))+124)) = b(f)
	*I(p.Add(a, v(u(l0))+120)) = l4
	*I(p.Add(a, v(u(l0))+116)) = l3
	*I(p.Add(a, v(u(l0))+112)) = l2
	*I(p.Add(a, u(l0))) = 9927408
	if l4 == f {
		n = f
	} else {
		x = Fn9478(m, l4)
		a = m.M
		n = x
	}
	*I(p.Add(a, v(u(l0))+60)) = n
	*I(p.Add(a, v(u(l0))+56)) = l4
	return l0
}
func Fn13247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, h, c, j, k, l, n, o, q, f i
	_ = o
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = e
	if e == d {
		goto b
	}
	Fn13779(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	c = *I(p.Add(a, v(u(b))+8))
	if c == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == l1 {
		f = c
		goto c
	}
	o = Fn13780(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
c:
	m.G0 = b + 16
	return f
b:
	f = 0
	goto c
a:
	return 0
}
func Fn13269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, o, q, r, s, d, e, f, g, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))) = b(r)
	s = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l1))+12)) = s
	d = *I(p.Add(a, v(u(l0))+136))
	if d != 0 {
		e = d
	} else {
		e = 9359917
	}
	*I(p.Add(a, v(u(l1))+4)) = e
	f = *I(p.Add(a, v(u(l0))+112))
	if f != 0 {
		g = f
	} else {
		g = 9359917
	}
	*I(p.Add(a, u(l1))) = g
	h = *I(p.Add(a, v(u(l0))+116))
	if h != 0 {
		j = h
	} else {
		j = 9359917
	}
	*I(p.Add(a, v(u(l1))+8)) = j
	k = *I(p.Add(a, v(u(l0))+120))
	if k != 0 {
		l = k
	} else {
		l = 9359917
	}
	*I(p.Add(a, v(u(l1))+16)) = l
	return
}
func Fn13389(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, g, r, f, s, k, t, l, w, d, x, y, z i
	var c, n, o j
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		k = f
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	t = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(l))+8)) = l0
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+136)) = d
	o = 0
	*J(p.Add(a, v(u(l0))+128)) = o
	*I(p.Add(a, v(u(l0))+120)) = d
	*J(p.Add(a, v(u(l0))+112)) = o
	x = 257
	*H(p.Add(a, v(u(l0))+105)) = h(x)
	y = 1
	*B(p.Add(a, v(u(l0))+103)) = b(y)
	z = 246
	*B(p.Add(a, v(u(l0))+98)) = b(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = d
	*I(p.Add(a, v(u(l0))+152)) = 9
	*I(p.Add(a, u(l0))) = 9944648
	*B(p.Add(a, v(u(l0))+156)) = b(d)
	*J(p.Add(a, v(u(l0))+144)) = 1
	*I(p.Add(a, v(u(l0))+160)) = l0 + 164
	return l0
}
func Fn13439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, c, l, n, o, q, r, s, d, t, w i
	var b i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if e != 0 {
		goto c
	}
	f = Fn13434(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		return 7
	}
c:
	h = i(*B(p.Add(a, v(u(l0))+106)))
	if h != 1 {
		goto d
	}
	j = Fn13798(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
d:
	c = Fn13273(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))))
	if n != 1 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 254 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+224))
	if d == 0 {
		b = c
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if u(w) <= u(t) {
		b = c
		goto a
	}
	b = 3
a:
	return b
}
func Fn13753(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+284)) = 0
	}
	f = i(*B(p.Add(a, v(u(l0))+132)))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+128)) = c
		*B(p.Add(a, v(u(l0))+132)) = b(c)
		g = *I(p.Add(a, v(u(l0))+116))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+116)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, v(u(l0))+40)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn13862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, c, f, g, h, j, k, l, n, o, q, r, s i
	_, _, _ = g, j, o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if d == 1 {
		goto b
	}
	e = 1529876
c:
	if d != 0 {
		goto d
	}
	c = 1529810
e:
	f = Fn9478(m, c)
	a = m.M
	g = Fn28764(m, l2, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn28764(m, l2, 1531843, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn13861(m, l2, l1, l2, l, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28764(m, l2, 1535252, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn13861(m, l2, l1, l2, r, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	e = 1535002
	goto c
d:
	c = e
	goto e
a:
	return
}
func Fn13936(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, j, k, l, n, o, q, d, e, r i
	_ = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto a
	}
	h = g
b:
	b = h + -4
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = 0
	*I(p.Add(a, u(b))) = j
	if c == j {
		d = b
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+8))
	d = q
c:
	if f != d {
		h = d
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, e, r-e)
	a = m.M
e:
	return l0
d:
	return 0
}
func Fn14524(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, g, h, j, k, d, f, l, n, o, q, b, r i
	_, _ = j, o
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+92)) = e
	if c == e {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+88))
	f = 0
	*I(p.Add(a, v(u(l0))+88)) = f
	if d == f {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+72)) = b
	r = *I(p.Add(a, v(u(l0))+76))
	Fn9018(m, b, r-b)
	a = m.M
d:
	return l0
a:
	return 0
}
func Fn14680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, e, h, j, l, n, o, c, q, b i
	d = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6049, 1))))
	if f != 0 {
		b = d
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+v(k[3]))))
	if g != 0 {
		b = d
		goto a
	}
	e = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if h != e {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if j != 1 {
		goto d
	}
	l = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711089, 1))))
	if n&1 == l {
		goto b
	}
d:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if o == 1 {
		goto b
	}
	c = i(*B(p.Add(a, v(u(l0))+v(k[4]))))
	if l1 != 0 {
		b = c
		goto a
	}
	if c&1 != 0 {
		goto c
	}
	b = c
a:
	return b & 1
c:
	q = i(*B(p.Add(a, v(u(l0))+1442)))
	b = base.B2i32(q&24 == 0)
	goto a
b:
	if l1 != 0 {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn14704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, g, w, h, j, c, d, k i
	var x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 228, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = 2
		d = e
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	g = Fn28181(m, l1, t, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = j
	d = g
b:
	k = *I(p.Add(a, v(u(l0))+8))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(x)
	*B(p.Add(a, v(u(k))+1689)) = b(c)
	return d
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, g, w, h, j, c, d, k i
	var x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 232, 4)))
	e = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = e
		d = 2
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	g = Fn28181(m, l1, t, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = g
	d = j
b:
	k = *I(p.Add(a, v(u(l0))+8))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(x)
	*B(p.Add(a, v(u(k))+1689)) = b(d)
	return c
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, g, w, h, j, c, d, k i
	var x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 236, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = 2
		d = e
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	g = Fn28181(m, l1, t, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = j
	d = g
b:
	k = *I(p.Add(a, v(u(l0))+8))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(x)
	*B(p.Add(a, v(u(k))+1689)) = b(c)
	return d
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, w, g, x, h, j, c, d i
	var k, y i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 196, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = 2
		d = e
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+276))
	g = Fn28181(m, l1, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = j
	d = g
b:
	k = *I(p.Add(a, v(u(l0))+8))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(y)
	*B(p.Add(a, v(u(k))+1689)) = b(c)
	return d
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, w, g, x, h, j, c, d i
	var k, y i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 420, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = 2
		d = e
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+276))
	g = Fn28181(m, l1, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = j
	d = g
b:
	k = *I(p.Add(a, v(u(l0))+8))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(y)
	*B(p.Add(a, v(u(k))+1689)) = b(c)
	return d
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) {
	a := m.M
	var g, h, k, c, l, n, o, e i
	var q, f, r, s d
	var b j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	q = m.T0[h].(func(*base.Module, i, i, i, j) d)(m, l1, l2, base.I32_trunc_sat_f64_u(l3), base.I64_trunc_sat_f64_u(l4))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1820, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = Fn14776(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
		e = *I(p.Add(a, v(u(c))+1816))
		r = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, u(l0))) = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(f, r), base.F64_mul(base.F64_sub(d(1), f), s))), d(0))
		return
	}
a:
	return
}
func Fn15058(m *base.Module, l0 int32) {
	a := m.M
	var n, e, f, o, g, q, r, c, s, d, t i
	var l j
	_, _ = q, r
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if n != 1 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		if e == 0 {
		} else {
			f = *I(p.Add(a, u(l0)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4260, 4)))
			if e == o {
			} else {
				g = f + 3240
				q = Fn9546(m, g)
				a = m.M
				*I(p.Add(a, v(u(f))+v(k[5]))) = e
				r = Fn9550(m, g)
				a = m.M
			}
		}
	}
	c = 0
	*B(p.Add(a, v(u(l0))+36)) = b(c)
	s = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = c
	*I(p.Add(a, v(u(d))+588)) = c
	*B(p.Add(a, v(u(d))+76)) = b(c)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = l
	*I(p.Add(a, v(u(d))+72)) = c
	*H(p.Add(a, v(u(d))+68)) = h(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = c
	Fn52178(m, 3836, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	return
}
func Fn15160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, h, k, l, c, d, n, o i
	var q j
	e = m.G0
	a = e - 16
	m.G0 = a
	Fn15380(m, a+4, l0, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	h = Fn15381(m, l0, g)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.G0 = a + 16
	return h
a:
	return 0
b:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	d = 0
	*I(p.Add(b, v(u(a))+4)) = d
	if c == d {
		goto c
	}
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	if n != 1 {
		goto d
	}
	Fn15382(m, c+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	Fn9058(m, c)
	b = m.M
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn15165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, h, k, l, c, d, n, o i
	var q j
	e = m.G0
	a = e - 16
	m.G0 = a
	Fn15390(m, a+4, l0, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	h = Fn15391(m, l0, g)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.G0 = a + 16
	return h
a:
	return 0
b:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	d = 0
	*I(p.Add(b, v(u(a))+4)) = d
	if c == d {
		goto c
	}
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	if n != 1 {
		goto d
	}
	Fn15392(m, c+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	Fn9058(m, c)
	b = m.M
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn15384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n, o, q i
	var r, s j
	_ = l
	c = m.G0
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if d < 0 {
		goto c
	}
	r = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = r
	b = 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))) = e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = q
a:
	return
c:
	f = *I(p.Add(a, u(l2)))
	g = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, l1, f, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	if k == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return
e:
	m.G0 = c
	l = Fn9042(m, i(s))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n, o, q i
	var r, s j
	_ = l
	c = m.G0
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if d < 0 {
		goto c
	}
	r = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = r
	b = 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))) = e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = q
a:
	return
c:
	f = *I(p.Add(a, u(l2)))
	g = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, l1, f, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	if k == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return
e:
	m.G0 = c
	l = Fn9042(m, i(s))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, n, c, e, o, d, q, r, s i
	var t j
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn15926(m, b+4, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = Fn15927(m, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.G0 = b + 16
	return k
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = 0
	*I(p.Add(a, v(u(b))+4)) = e
	if c == e {
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if o != 1 {
		goto b
	}
	d = c + 8
	Fn15895(m, c+20, 0)
	a = m.M
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < q {
		goto b
	}
	r = *I(p.Add(a, u(d)))
	s = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
b:
	Fn9058(m, c)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn15929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n, o, q i
	var r, s j
	_ = l
	c = m.G0
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if d < 0 {
		goto c
	}
	r = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = r
	b = 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))) = e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = q
a:
	return
c:
	f = *I(p.Add(a, u(l2)))
	g = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, l1, f, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	if k == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return
e:
	m.G0 = c
	l = Fn9042(m, i(s))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, j, d, l, n, e, o, q, r, s, t, w i
	var x i
	_, _, _, _ = n, o, r, x
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 17823476, 1))))
	if h == f {
		goto a
	}
	c = 17823448
	j = i(*B(p.Add(a, base.MemoryEA(m, 17823448, 0, 1))))
	if j&15 != 0 {
		goto c
	}
	d = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if l == d {
		goto a
	}
c:
	n = Fn9547(m, c, 0)
	a = m.M
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	*I(p.Add(a, u(b))) = l1
	e = *I(p.Add(a, k[6]))
	o = Fn9386(m, e, 1561181, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn9376(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	w = i(*B(p.Add(a, k[7])))
	if w == t {
		goto d
	}
	x = Fn9550(m, 17823448)
	a = m.M
d:
	m.G0 = b + 16
	return
b:
	return
}
func Fn16098(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, h, c, j, f, k, l, d, n, o, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = g | 256
	e = *I(p.Add(a, v(u(l0))+8))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 53, 1))))
	if h != 1 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	if u(j-f) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = f + 8
	d = f
c:
	if d == 0 {
		goto d
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(n)
d:
	*I(p.Add(a, v(u(e))+12)) = 0
	*I(p.Add(a, v(u(e))+8)) = d
	o = *I(p.Add(a, v(u(l0))+8))
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 1))) = b(q)
a:
	return 0
b:
	k = Fn52150(m, c, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
	return 0
}
func Fn16160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, n, e, f, g, o, h, q, j, k, r, s, t, w i
	var x, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	b = c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if f != 0 {
		goto d
	}
	g = 9359917
e:
	o = Fn9471(m, n, g)
	a = m.M
	if o != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	j = *I(p.Add(a, v(u(e))+4))
	if j != 0 {
		goto f
	}
	k = 9359917
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, h, q, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if t != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 1
	return
a:
	return
b:
	l = *I(p.Add(a, u(b)))
	if l != 0 {
		b = l
		goto c
	}
	goto a
d:
	g = f
	goto e
f:
	k = j
	goto g
h:
	return
}
func Fn16291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, e, f, c, j, k, l, n, d, o, q, r, s i
	_, _ = k, q
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < g {
		goto b
	}
	h = *I(p.Add(a, u(l2)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(l2))+4)) = e
c:
	if l0 != 0 {
		goto d
	}
	c = 9359917
e:
	j = Fn9478(m, c)
	a = m.M
	k = Fn7953(m, l2, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7959(m, l2, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	d = 9359917
g:
	o = Fn9478(m, d)
	a = m.M
	q = Fn7953(m, l2, d, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn7959(m, l2, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	f = 0
	*B(p.Add(a, v(u(l2))+11)) = b(f)
	*B(p.Add(a, u(l2))) = b(f)
	goto c
d:
	c = l0
	goto e
a:
	return
f:
	d = l1
	goto g
}
func Fn16426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, o, q, z, r, b, c, d, s, t i
	var w, x, y, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if f != g {
		return base.B2i32(u(f) < u(g))
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if h != j {
		return base.B2i32(u(h) < u(j))
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if k != l {
		return base.B2i32(u(k) < u(l))
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	if n != o {
		return base.B2i32(u(n) < u(o))
	}
	q = 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = z + -4
	b = 0
	if r == b {
		e = b
		goto a
	}
	c = l1 + q
	d = l2 + q
	s = r
b:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if t != w {
		goto c
	}
	x = 1
	y = s + -1
	if y != 0 {
		c = c + x
		d = d + x
		s = y
		goto b
	}
	e = b
a:
	return i(u(e) >> 31)
c:
	e = t - w
	goto a
}
func Fn16663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, d, j, k, l, n, o, e, f, q i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if j != 0 {
		e = 1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	if l != 3 {
		e = 1
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	e = base.B2i32(o != 0)
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	if f != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1455506
	Fn52178(m, 1235, 0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	m.G0 = c + 16
	return f
c:
	return 0
}
func Fn16689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, r, g, h, s, b, c, d, e, j, k, t, w, l, x, n i
	var o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 364, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = s
	c = l1
	d = l2
	e = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	l = m.T0[w].(func(*base.Module, i, i, i) i)(m, k, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if l != 0 {
		q = l
		goto d
	}
	n = 4
	o = e + n
	if u(o) < u(h+g<<2) {
		b = b + n
		c = c + j
		d = d + j
		e = o
		goto b
	}
a:
	q = 0
d:
	return q
c:
	return 0
}
func Fn16734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, c, j, e, k i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if f != 0 {
		return l0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 440, g, 9685386)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		return 0
	}
	c = Fn16709(m, d, l1, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9988608
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 4))) = 9
		e = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 1))) = b(e)
		*J(p.Add(a, v(u(c))+376)) = 1
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
		*I(p.Add(a, v(u(c))+360)) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = e
		*I(p.Add(a, v(u(c))+392)) = c + 396
		return c
	}
a:
	return 0
}
func Fn16893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, j, e, f, k, l, n, d i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = Fn16663(m, l0, l3, l3, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	d = 1
b:
	m.G0 = c + 16
	return d
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 3, 1))) = b(e)
	f = 1
	k = e ^ f
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == 2 {
		goto d
	}
	d = 0
	goto b
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 800570
	Fn52178(m, 1235, 0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn16953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	var h j
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l3
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l2
	c = Fn16954(m, l0, l4, l1, a+8, a+4)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(b, base.MemoryEA(m, v(u(c)), 256, 4))) = l5
		*I(p.Add(b, u(c))) = 9985844
		m.G0 = a + 16
		return c
	}
	f = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	if l5 == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l5 + 8
	Fn12948(m, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn17114(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, e, f, c, k, g, l, n, o, q, r i
	var s, h d
	j = m.G0
	e = j - 16
	m.G0 = e
	f = l0 + 24
	c = Fn12218(m, l0+216, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(base.B2i32(c == 0))
	if c != 0 {
		goto b
	}
	h = d(0)
c:
	m.G0 = e + 16
	return h
a:
	return d(0)
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, u(c)))
	n = *I(p.Add(a, v(u(c))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	s = m.T0[q].(func(*base.Module, i, i, i, i, i) d)(m, g, l, n, e+8, e+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = s
	goto c
}
func Fn17276(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, f, d, q, g, e, r, s, h, t, c, w, j, x i
	var k, l i
	_, _ = o, w
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	o = base.B2i32(b < 0)
	if b < 0 {
		goto a
	}
	f = b
b:
	if f == 0 {
		l = b
		goto c
	}
	d = l0 + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto d
	}
	g = d
e:
	e = g
f:
	r = Fn17281(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	h = 84
	t = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	w = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	j = d
i:
	x = *I(p.Add(a, v(u(l0))+12))
	if c < 0 {
		goto j
	}
	k = c
k:
	if r+h != j+k*84 {
		e = e + h
		goto f
	}
	l = c
c:
	if l < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
a:
	f = n
	goto b
d:
	g = q
	goto e
g:
	return
h:
	j = t
	goto i
j:
	k = x
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = 0
	return
}
func Fn17290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, b, e, h, j, k, l, n, o, q, d i
	f = Fn12002(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = 1
		goto b
	}
	c = 0
	b = 1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(h) <= u(b+-1) {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 4)))
	k = Fn17291(m, j, b, 453591)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = c + 4
		b = b + 1
		goto c
	}
	d = 1
b:
	return d
a:
	return 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = Fn17292(m, l1, n, l0+164, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn17302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, b, e, h, j, k, l, n, o, q, d i
	f = Fn12002(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = 1
		goto b
	}
	c = 0
	b = 1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(h) <= u(b+-1) {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 4)))
	k = Fn17291(m, j, b, 67243)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = c + 4
		b = b + 1
		goto c
	}
	d = 1
b:
	return d
a:
	return 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = Fn17292(m, l1, n, l0+940, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn17318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, g, f, j, k, d, l, n, o i
	e = 1
	c = Fn12006(m, l0, l1, 0, e, e, 245)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	f = 16044356
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = f
	j = 287
	*H(p.Add(a, v(u(l0))+104)) = h(j)
	*I(p.Add(a, v(u(l0))+44)) = f
	k = *I(p.Add(a, base.MemoryEA(m, 88, 16044356, 4)))
	d = k * 17
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	l = 15
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		n = 250
		*B(p.Add(a, v(u(l0))+98)) = b(n)
		return c
	}
	o = 251
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	goto a
}
func Fn17391(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, c, e, h, j, f, k i
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*I(p.Add(a, v(u(l0))+164)) = d
	if e == d {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e + 8
	Fn12948(m, c+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	k = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, k)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	m.G0 = c + 16
	return l0
b:
	return 0
}
func Fn17708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, k, l, n, o, q, r i
	var d, s, t j
	_, _ = n, q
	e = m.G0
	a = e - 32
	m.G0 = a
	c = a + 24
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(c))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	s = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(b, v(u(a))+8)) = s
	g = 1029
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	Fn17920(m, l0, a+8, l2, l3)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 32
	return l0
b:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn17780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, k i
	var l, n, o j
	_, _ = f, h
	e = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038224
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = c
	if c == 17640232 {
	} else {
		f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	if d == 0 {
	} else {
		h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+48)) = l4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(l0))+44)) = k
	return l0
}
func Fn17801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, b, q, e, c, d, f, g, h, k i
	var r, s j
	l = m.G0
	if l3 == 0 {
		goto a
	}
	Fn17820(m, l0, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == l2 {
		k = e
		goto c
	}
	c = l1
	d = e
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	f = 8
	g = d + f
	h = c + f
	if h != l2 {
		c = h
		d = g
		goto d
	}
	k = g
c:
	*I(p.Add(a, v(u(l0))+4)) = k
a:
	return
b:
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, q-b)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return
}
func Fn17968(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, c, d, k, l, n, o, q, r i
	var e, s j
	_, _ = n, q
	f = m.G0
	a = f - 32
	m.G0 = a
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = e
	*D(p.Add(b, v(u(a))+8)) = l1
	g = 534
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	if l3 != 0 {
		goto b
	}
	c = 2
c:
	if l3 != 0 {
		goto d
	}
	d = 0
e:
	Fn17963(m, l0, c, a+8, l2, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 32
	return
f:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
b:
	c = 3
	goto c
d:
	d = 10001
	goto e
}
func Fn17971(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, c, d, k, l, n, o, q, r i
	var e, s j
	_, _ = n, q
	f = m.G0
	a = f - 32
	m.G0 = a
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = e
	*D(p.Add(b, v(u(a))+8)) = l1
	g = 534
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	if l3 != 0 {
		goto b
	}
	c = 4
c:
	if l3 != 0 {
		goto d
	}
	d = 0
e:
	Fn17963(m, l0, c, a+8, l2, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 32
	return
f:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
b:
	c = 5
	goto c
d:
	d = 10002
	goto e
}
func Fn18267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, b, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_, _, _, _, _ = c, e, q, s, w
	c = Fn28764(m, l2, 348596, 13)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9813(m, l2, 40)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if n == 0 {
		goto b
	}
	o = i(*B(p.Add(a, v(u(l0))+192)))
	if o&1 != 0 {
		goto b
	}
	q = Fn28764(m, l2, 238353, 8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = j(*U(p.Add(a, v(u(l0))+196)))
	s = Fn28768(m, l2, y)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = Fn9813(m, l2, 41)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
}
func Fn18645(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, j, k, l, c, n, d, o, q, e, r, s, f, t, g i
	b = l0 + 360
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+360))
	l = *I(p.Add(a, v(u(l0))+388))
	c = j + k - l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	if n != 2 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4))) = c
c:
	d = 0
	o = Fn52085(m, b, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == -1 {
		goto d
	}
	e = 0
	r = Fn52084(m, b, 1, 0, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		g = d
		goto e
	}
d:
	f = 0
	Fn52178(m, 1878, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
e:
	return g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4))) = c
	goto c
a:
	return 0
}
func Fn19087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f j
	var k, g, b, l, h, n, o, q i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = c
	k = *I(p.Add(a, v(u(l0))+120))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if g == 0 {
		goto b
	}
	b = g
c:
	Fn26575(m, b, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if h != 0 {
		b = h
		goto c
	}
b:
	Fn19064(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	o = *I(p.Add(a, v(u(l0))+120))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 1))))
	if q&2 == 0 {
		f = d
		goto d
	}
	e = d | j(-9223372036854775807-1)
	*J(p.Add(a, v(u(l0))+144)) = e
	f = e
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = f
	return
a:
	return
}
func Fn19257(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, b, d, k, l, n, o, q, r i
	_ = o
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+h*112)), 6, 1))))
	if j&8 == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(c))+4))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	if d == 0 {
		goto c
	}
	Fn28420(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+468)) = 0
c:
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 260, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, b, 53)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn19260(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, b, d, k, l, n, o, q, r i
	_ = o
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+h*112)), 6, 1))))
	if j&8 == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(c))+4))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	if d == 0 {
		goto c
	}
	Fn28420(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+468)) = 0
c:
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 260, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, b, 53)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn19274(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, b, d, k, l, n, o, q, r i
	_ = o
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+h*112)), 6, 1))))
	if j&8 == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(c))+4))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	if d == 0 {
		goto c
	}
	Fn28420(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+468)) = 0
c:
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 260, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, b, 53)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn19302(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, g, h, j, k, d, f, l, n, o, q, b, r i
	_, _ = j, o
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = e
	if c == e {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+28))
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	if d == f {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = b
	r = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, b, r-b)
	a = m.M
d:
	return l0
a:
	return 0
}
func Fn19355(m *base.Module, l0 int32) {
	a := m.M
	var b, h, k, c j
	var d, l, n, e, o, q, f, r, s, g, t, w i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	if b != -1 {
		c = b
	} else {
		d = *I(p.Add(a, v(u(l0))+128))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
		*J(p.Add(a, v(u(l0))+152)) = h
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 280, 4)))
		if e == 0 {
		} else {
			o = *I(p.Add(a, v(u(l0))+144))
			q = *I(p.Add(a, v(u(d))+32))
			base.MemoryCopy(m, o, q, e)
		}
		k = *J(p.Add(a, v(u(l0))+152))
		c = k
	}
	f = *I(p.Add(a, v(u(l0))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 280, 4)))
	if g == 0 {
	} else {
		t = *I(p.Add(a, v(u(f))+48))
		w = *I(p.Add(a, v(u(l0))+144))
		base.MemoryCopy(m, t, w, g)
	}
	return
}
func Fn19458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, c, g, k j
	var x, l, d, y, z, e, A, n, f, o, q, r, C, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = t
	x = 12
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	z = 256
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	o = 0
	*I(p.Add(a, v(u(l0))+128)) = o
	*I(p.Add(a, v(u(l0))+112)) = o
	*I(p.Add(a, u(l0))) = 10062444
	q = 3
	*I(p.Add(a, v(u(l0))+48)) = q
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = r
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if C&4096 != 0 {
		s = f
	} else {
		s = q
	}
	*I(p.Add(a, v(u(l0))+52)) = s
	return l0
}
func Fn20187(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, b, h, j, c, k, e, l, n, o, q, r i
	var s, f d
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	c = m.T0[j].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = d(0)
c:
	m.G0 = b + 16
	return f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, u(c)))
	n = *I(p.Add(a, v(u(c))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	s = m.T0[q].(func(*base.Module, i, i, i, i, i) d)(m, e, l, n, b+8, b+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = s
		goto c
	}
a:
	return d(0)
}
func Fn20466(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l i
	var n, o, q, r j
	_, _ = g, l
	d = m.G0
	b = Fn52206(m, 1264, 48)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn9012(m, 24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn20467(m, c, 14775900, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	l = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 18399440, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 1192, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, 0, 18399448, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 1200, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, 0, 18399456, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 1208, 8))) = r
b:
	return b
a:
	return 0
c:
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 24)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn20676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, c, e, f, g, o, h, j, k, q, d, r i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(b < 0)
	if b < 0 {
		c = l
	} else {
		c = l0 + 8
	}
	e = l1 << 2
	f = c + e
	g = f + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = o
	} else {
		h = b
	}
	j = h << 2
	if g == c+j {
		d = b
	} else {
		k = j - e + -4
		if k == 0 {
		} else {
			base.MemoryCopy(m, f, g, k)
		}
		q = *I(p.Add(a, v(u(l0))+4))
		d = q
	}
	if d < 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = r + -1
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = d + -1
	return
}
func Fn20803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	l = Fn25571(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 0
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = Fn51958(m, l0+4, l1, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 36
	goto e
}
func Fn20804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	l = Fn25571(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 0
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = Fn51959(m, l0+4, l1, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 36
	goto e
}
func Fn20815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	l = Fn25571(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 0
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = Fn51960(m, l0+4, l1, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 36
	goto e
}
func Fn20836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	l = Fn25571(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 0
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = Fn51966(m, l0+4, l1, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 36
	goto e
}
func Fn20837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, d, e i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, u(b))) = f
	l = Fn25571(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 0
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = Fn51966(m, l0+4, l1, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	d = 0
e:
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	d = l0 + 36
	goto e
}
func Fn21173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281200
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281200
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281200
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10808560
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10808452
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10808672
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281200
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10808780
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281200
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281200
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10808340
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn21316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, n, o, d i
	var q, e j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, b+31)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		d = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	*J(p.Add(a, v(u(c))+136)) = q | 128
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*J(p.Add(a, v(u(b))+8)) = e
	n = m.T0[l].(func(*base.Module, i, i) i)(m, b+8, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn21446(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h j
	var c, k, l, n, o, q, d, r, s, t, w, x, e, y, z, f i
	var A, C i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if g == -1 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 300, 4)))
	if q == 1 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 300, 4)))
	if x == 4 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	f = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 152, 1))) = b(C)
	h = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = h
a:
	return 0
b:
	return 0
}
func Fn21471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, k, l, n, e, o, q, r, s, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		goto d
	}
	if l1 == 0 {
		goto a
	}
	d = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if k&d == 0 {
		goto a
	}
	l = Fn21472(m, l0, 1, 377388)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	b = d
c:
	return b
a:
	b = 0
	goto c
d:
	if l1 == 0 {
		goto e
	}
	e = 1
	o = Fn21473(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		b = e
		goto c
	}
e:
	if l2 == 0 {
		goto a
	}
	r = Fn21473(m, l0, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = 1
		goto c
	}
	goto a
b:
	return 0
}
func Fn22159(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, g, l, n, o, e, h, j, q, r, s, t, f i
	b = 0
	if l0 == b {
		f = b
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = k
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		f = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if g == 0 {
		goto e
	}
	l = Fn27197(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
e:
	o = *I(p.Add(a, u(d)))
	e = o
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if h == 0 {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	if j == 0 {
		goto h
	}
	q = Fn27197(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
h:
	s = *I(p.Add(a, u(e)))
	e = s
	goto f
a:
	return f
g:
	t = *I(p.Add(a, u(c)))
	c = t
	goto d
c:
	f = 1
	goto a
b:
	return 0
}
func Fn22309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, f, g, c, h, k, l, n i
	var o j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i))(m, b+4, d, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < h {
	} else {
		k = *I(p.Add(a, u(c)))
		l = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, k, l&2147483647)
		a = m.M
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(c))) = o
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = n
	m.G0 = b + 16
	return
}
func Fn22522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, e, h, j, k, l, n, f, o, q, r, c i
	d = 0
	if l3&10 != 0 {
		c = d
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if g&2 != 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if j == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	f = l1 + -1
	if f == 0 {
		goto a
	}
	o = *I(p.Add(a, u(l2)))
	base.MemoryFill(m, o+1, i(0), f)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = r + l1
	c = 1
b:
	return c
c:
	if l1 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	base.MemoryCopy(m, q, e, l1)
	goto a
}
func Fn22646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, d, g, n, o, c, h i
	var e, q, k j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		h = 1
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		b = l
		e = 0
		d = 0
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if g == 0 {
				c = d
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
				o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
				if o != 0 {
					*I(p.Add(a, u(b))) = 0
					q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
					*J(p.Add(a, v(u(l1))+24)) = q & base.I64_rotl(j(-2), e)
					c = d
				} else {
					c = 1
				}
			}
			k = e + 1
			if base.I64_extend_i32_u(f) != k {
				b = b + 4
				e = k
				d = c
				continue
			}
			break
			break
		}
		h = c ^ 1
	}
	return h & 1
}
func Fn22669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l, n, o i
	_ = l
	b = Fn22672(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 15 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = f + b
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1504, 4)))
	if u(i(u(j)>>1)) <= u(c) {
		goto c
	}
	Fn22667(m, l0+24, c, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	l = Fn22672(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = o + b
c:
	return
a:
	return
}
func Fn22673(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, c, d, n, f, g, o, h, q, r, j i
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if c < e {
		goto a
	}
	d = c
b:
	if d == 0 {
		j = e
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+24))
	if c < 0 {
		goto d
	}
	f = l0 + 24
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g<<1
	*I(p.Add(a, v(u(b))+8)) = d - g
	o = *I(p.Add(a, v(u(l0))+4))
	h = 8
	q = Fn59112(m, o, b+12, b+h, l0+h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	j = q
c:
	m.G0 = b + 16
	return j
a:
	d = l
	goto b
d:
	f = n
	goto e
f:
	return 0
}
func Fn22745(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, h, j, l, n, o, d, q, r, s, t i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if e != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+76))
	Fn24177(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+76))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4288, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	*I(p.Add(a, v(u(c))+v(k[8]))) = b
	j = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 84, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.AtomicStore32_8(m, c, i(3296), n)
	d = *I(p.Add(a, v(u(c))+v(k[8])))
	if d == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3300), 4))), u(s))
b:
	*I(p.Add(a, v(u(l0))+216)) = 0
	return
a:
	return
}
func Fn22777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, e, f, d, l, c, n, o, g, q i
	var r, h, s j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	if e != 0 {
		goto c
	}
	f = l3
d:
	d = Fn22818(m, l0+12, l1, l2, l3, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if n == 5 {
		goto e
	}
	o = 5
	*B(p.Add(a, v(u(c))+4)) = b(o)
e:
	*I(p.Add(a, u(c))) = d
	*I(p.Add(a, v(u(l0))+68)) = c + 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	h = r + base.I64_extend_i32_u(l2)
	*J(p.Add(a, v(u(l0))+104)) = h
	s = *J(p.Add(a, v(u(l0))+96))
	if v(h) < v(s) {
		goto b
	}
	g = 0
	Fn52178(m, 6110, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return base.B2i32(d == 0)
c:
	f = e
	goto d
a:
	return 0
}
func Fn23009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, n, e, o, f, c, q, r, s, t, d i
	var g j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = Fn12285(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	e = 0
	Fn52178(m, 1204, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 16
	return d
c:
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9020, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if q != 1 {
		d = f
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	*J(p.Add(a, u(b))) = g
	m.T0[s].(func(*base.Module, i, i, i))(m, c, l1, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = f
		goto b
	}
a:
	return 0
}
func Fn23112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, l, c, d, f, g, h, n, j, o, q, r, k i
	_ = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = *I(p.Add(a, u(b)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(f) < 3 {
		goto c
	}
	g = c + d + 2
d:
	h = i(*H(p.Add(a, v(u(b))+12)))
	if 2 < u(f) {
		goto e
	}
	n = *I(p.Add(a, v(u(b))+8))
	j = n
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	q = Fn23104(m, l1, o, c, h, d, g, j, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if k != 0 {
		b = k
		goto b
	}
a:
	return
c:
	g = l
	goto d
e:
	j = h + (d ^ -1) + -2
	goto f
g:
	return
}
func Fn23278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, n, o, F, G, J, q, K, r, L, N, O, P, s, Q, e i
	var R, f, t, d, w, S, g, x, k, T, V, W i
	var c, y, z, A, l, C, D j
	_ = L
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, v(u(l2))+4))
	o = n + 13
	if u(o) <= u(E) {
		q = n
		goto a
	}
	F = Fn28751(m, l2, o, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l2))+4))
	q = J
a:
	K = *I(p.Add(a, u(l2)))
	r = K + q
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 1515634, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = N
	O = i(*H(p.Add(a, base.MemoryEA(m, 0, 1515638, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 2))) = h(O)
	P = *I(p.Add(a, v(u(l2))+4))
	s = P + 5
	*I(p.Add(a, v(u(l2))+4)) = s
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))))
	Q = *I(p.Add(a, u(l2)))
	e = Q + s
	R = m.G0
	f = R - 16
	m.G0 = f
	if !(-1 < c) {
	}
	t = Fn65655(m, f+15, c)
	a = m.M
	d = e + t
	if t&1 != 0 {
		goto d
	}
	g = d
	A = c
e:
	if u(g) <= u(e) {
		goto f
	}
	x = g
	l = A
g:
	k = x + -2
	C = 100
	D = base.I64_div_u_s(l, C)
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(l-D*C)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(T)
	if u(e) < u(k) {
		x = k
		l = D
		goto g
	}
f:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(V)
	m.G0 = f + 16
	W = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - W
c:
	return
b:
	return
d:
	w = d + -1
	y = 10
	z = base.I64_div_u_s(c, y)
	S = base.I32_wrap_i64(c-z*y) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(S)
	g = w
	A = z
	goto e
}
func Fn23291(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, c, e, g, h, j i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 10275360
	*I(p.Add(a, u(l0))) = 10223168
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = 14814388
	*I(p.Add(a, v(u(b))+12)) = b + 8
	f = *I(p.Add(a, v(u(l0))+8))
	if f == d {
		goto a
	}
	c = f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	g = *I(p.Add(a, u(c)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	if e != 0 {
		c = e
		goto b
	}
a:
	return l0
c:
	return 0
}
func Fn23307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, n, o, F, G, J, q, K, r, L, N, O, P, s, Q, e i
	var R, f, t, d, w, S, g, x, k, T, V, W i
	var c, y, z, A, l, C, D j
	_ = L
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, v(u(l2))+4))
	o = n + 13
	if u(o) <= u(E) {
		q = n
		goto a
	}
	F = Fn28751(m, l2, o, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l2))+4))
	q = J
a:
	K = *I(p.Add(a, u(l2)))
	r = K + q
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 1515609, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = N
	O = i(*H(p.Add(a, base.MemoryEA(m, 0, 1515613, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 2))) = h(O)
	P = *I(p.Add(a, v(u(l2))+4))
	s = P + 5
	*I(p.Add(a, v(u(l2))+4)) = s
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))))
	Q = *I(p.Add(a, u(l2)))
	e = Q + s
	R = m.G0
	f = R - 16
	m.G0 = f
	if !(-1 < c) {
	}
	t = Fn65655(m, f+15, c)
	a = m.M
	d = e + t
	if t&1 != 0 {
		goto d
	}
	g = d
	A = c
e:
	if u(g) <= u(e) {
		goto f
	}
	x = g
	l = A
g:
	k = x + -2
	C = 100
	D = base.I64_div_u_s(l, C)
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(l-D*C)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(T)
	if u(e) < u(k) {
		x = k
		l = D
		goto g
	}
f:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(V)
	m.G0 = f + 16
	W = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - W
c:
	return
b:
	return
d:
	w = d + -1
	y = 10
	z = base.I64_div_u_s(c, y)
	S = base.I32_wrap_i64(c-z*y) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(S)
	g = w
	A = z
	goto e
}
func Fn23314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, q, r, J, K, L, s, N, t, O, P, Q, R, w, S, f i
	var T, g, U, d, x, e, y, V, k, z, l, W, X, Y i
	var n, c, A, C, D, o, E, F j
	_ = O
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	q = *I(p.Add(a, v(u(l2))+4))
	r = q + 14
	if u(r) <= u(G) {
		s = q
		goto a
	}
	J = Fn28751(m, l2, r, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l2))+4))
	s = L
a:
	N = *I(p.Add(a, u(l2)))
	t = N + s
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 1514147, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 1514150, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+3)), 0, 4))) = Q
	R = *I(p.Add(a, v(u(l2))+4))
	w = R + 6
	*I(p.Add(a, v(u(l2))+4)) = w
	n = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))))
	S = *I(p.Add(a, u(l2)))
	f = S + w
	T = m.G0
	g = T - 16
	m.G0 = g
	if -1 < n {
		c = n
		d = f
		goto d
	}
	U = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(U)
	c = 0 - n
	d = f + 1
d:
	x = Fn65655(m, g+15, c)
	a = m.M
	e = d + x
	if x&1 != 0 {
		goto e
	}
	k = e
	D = c
f:
	if u(k) <= u(d) {
		goto g
	}
	z = k
	o = D
h:
	l = z + -2
	E = 100
	F = base.I64_div_u_s(o, E)
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-F*E)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(W)
	if u(d) < u(l) {
		z = l
		o = F
		goto h
	}
g:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(X)
	m.G0 = g + 16
	Y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = e - Y
c:
	return
b:
	return
e:
	y = e + -1
	A = 10
	C = base.I64_div_u_s(c, A)
	V = base.I32_wrap_i64(c-C*A) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(V)
	k = y
	D = C
	goto f
}
func Fn23455(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, d, h, j, x, e, k, y, z, l, n, A, B, C, b, D i
	var c, E, f, F, o, g, q, r, s, G, t, H, J, K, L, N i
	_ = E
	w = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 400, 4)))
	if j == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(h))+124))
	e = x
	k = j << 2
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<2)), 0, 4)))
	if l == 0 {
		goto e
	}
	Fn11435(m, l)
	a = m.M
e:
	n = k + -4
	if n != 0 {
		e = e + 4
		k = n
		goto d
	}
c:
	A = *I(p.Add(a, v(u(l0))+16))
	Fn14756(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	Fn23456(m, l0+108)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = l0 + 36
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	E = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	f = c
g:
	if f == 0 {
		t = c
		goto h
	}
	F = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto i
	}
	o = l0 + 44
j:
	g = o
	q = f << 2
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r == 0 {
		goto l
	}
	Fn9018(m, r, 8)
	a = m.M
l:
	s = q + -4
	if s != 0 {
		g = g + 4
		q = s
		goto k
	}
	G = *I(p.Add(a, v(u(b))+4))
	t = G
h:
	if t < 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+4)) = 0
n:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if -1 < J {
		goto o
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn9058(m, K)
	a = m.M
o:
	L = *I(p.Add(a, v(u(l0))+40))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, v(u(l0))+44))
	Fn9058(m, N)
	a = m.M
p:
	return l0
a:
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = D
	goto g
i:
	o = F
	goto j
m:
	*I(p.Add(a, v(u(b))+12)) = 0
	goto n
q:
	return 0
}
func Fn23470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e j
	var f, b, g, h, l, n, o, q, r, s, t, w, x, c, y i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l1))+12)) = g
	h = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l1))+8)) = h
	l = *I(p.Add(a, v(u(l1))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(l1))+20)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn13322(m, l2, r)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *I(p.Add(a, v(u(l1))+v(k[9])))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
		e = *J(p.Add(a, v(u(l1))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
		y = *I(p.Add(a, v(u(l1))+20))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = y
		*J(p.Add(a, v(u(l1))+8)) = d
		*I(p.Add(a, v(u(l1))+20)) = l
		return t
	}
a:
	return 0
}
func Fn23529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, e, f, g, h, l, n, c i
	var o j
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = base.I32_wrap_i64(j(v(o)>>9)) & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	f = 1
	if u(e) < 4 {
		c = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		c = f
		goto a
	}
	if u(i(u(e+-4)>>4)) < u(g) {
		c = f
		goto a
	}
	h = 4
	*I(p.Add(a, v(u(b))+8)) = d + h + g<<(uint(h)%32) + -16
	l = Fn23503(m, l1, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn23954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, j, c, k, l, n, o, d, q, r, s, t, f, w, g i
	var b i
	e = 2
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if h == 1 {
		b = e
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1680, 1))))
	if j == 0 {
		b = e
		goto a
	}
	c = 2
	k = *I(p.Add(a, v(u(l0))+1640))
	if k == c {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if u(o+-5) < 4 {
		b = c
		goto a
	}
	d = 5
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 17905328, 1))))
	if r&1 != 0 {
		b = d
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 568, 1))))
	if s != 1 {
		goto b
	}
	if l3 != 0 {
		b = d
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6329, 1))))
	if t != 0 {
		b = d
		goto a
	}
b:
	f = 2
	w = *I(p.Add(a, v(u(l0))+64))
	if w < f {
		goto c
	}
	g = 5
d:
	b = g
a:
	return b
c:
	g = f
	goto d
}
func Fn24264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, n, o, f, q, r, e, s, g, t, w, x, y, k, z i
	var A, C, c, l, D j
	d = 0
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = A
	o = 12
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	r = 256
	*H(p.Add(a, v(u(l0))+96)) = h(r)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(t)
	*I(p.Add(a, u(l0))) = 9947380
	*J(p.Add(a, v(u(l0))+112)) = 0
	Fn11995(m, l0, l2, l3, l4, 4, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if y != 1 {
		} else {
			k = 0
			*I(p.Add(a, v(u(l0))+36)) = k
			*B(p.Add(a, v(u(l0))+40)) = b(k)
			z = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, z)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn24277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, o, f, q, r, e, s, g, t, w, x, y, z, A, k i
	var C i
	var D, E, c, l, F j
	d = 0
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = D
	o = 12
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	r = 256
	*H(p.Add(a, v(u(l0))+96)) = h(r)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	t = 15
	*B(p.Add(a, v(u(l0))+98)) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	*I(p.Add(a, u(l0))) = 10729200
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn13302(m, l0, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		z = i(m.ExcTag)
		F = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if A != 1 {
		} else {
			k = 0
			*I(p.Add(a, v(u(l0))+36)) = k
			*B(p.Add(a, v(u(l0))+40)) = b(k)
			C = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, C)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(z)
			m.ExcVals[0] = v(F)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn24280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, g j
	var t, l, d, w, x, e, y, n, o, z, f, A, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	t = 12
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	x = 256
	*H(p.Add(a, v(u(l0))+96)) = h(x)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	o = 6
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	*I(p.Add(a, u(l0))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	*I(p.Add(a, v(u(l0))+48)) = o
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	z = 257
	*H(p.Add(a, v(u(l0))+105)) = h(z)
	*I(p.Add(a, v(u(l0))+80)) = 0
	f = 1
	*B(p.Add(a, v(u(l0))+103)) = b(f)
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	A = *I(p.Add(a, k[2]))
	if A&4096 != 0 {
		q = f
	} else {
		q = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = q
	return l0
}
func Fn24295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, r, s, k, l, t j
	var w, n, d, x, y, e, z, o, q, f i
	c = 0
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	w = 12
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	y = 256
	*H(p.Add(a, v(u(l0))+96)) = h(y)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if z&4096 != 0 {
		o = e
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = l
	q = 1
	*I(p.Add(a, v(u(l0))+136)) = q
	*B(p.Add(a, v(u(l0))+132)) = b(q)
	f = 0
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = f
	t = j(v(g) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = u(t)
	*U(p.Add(a, v(u(l0))+172)) = u(g)
	*I(p.Add(a, v(u(l0))+168)) = f
	*I(p.Add(a, v(u(l0))+160)) = 10256680
	*I(p.Add(a, u(l0))) = 10255936
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = l
	return l0
}
func Fn24313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, l, d j
	var s, n, e, t, w, f, x, o, g, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = f
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = g
	k = 0
	*I(p.Add(a, v(u(l0))+112)) = k
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+172)) = k
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10053948
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, l, d j
	var s, n, e, t, w, f, x, o, g, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = f
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = g
	k = 0
	*I(p.Add(a, v(u(l0))+112)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+176)) = k
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 9868212
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, l, d j
	var s, n, e, t, w, f, x, o, g, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = f
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = g
	k = 0
	*I(p.Add(a, v(u(l0))+112)) = k
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+172)) = k
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10065564
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281336
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn24571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281336
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn24574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281336
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn24576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 281474976710656
	*I(p.Add(a, u(b))) = 10281336
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
c:
	return b
a:
	g = Fn52150(m, c, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn24790(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	Fn15659(m, a+14, l0, 859213, 20)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	if f != 1 {
		goto c
	}
	c = 0
b:
	m.G0 = a + 16
	return c
a:
	return 0
c:
	Fn15659(m, a+12, l0, 827511, 19)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(b, v(u(a))+12)))
	if h != 0 {
		c = 0
		goto b
	}
	*I(p.Add(b, u(a))) = 827487
	Fn52178(m, 1227, 0, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn24803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, e, f, n, o, d i
	var q j
	g = m.G0
	b = g - 16
	m.G0 = b
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	c = 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+8+c)), 0, 4)))
	k = Fn10178(m, h, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto d
	}
	e = c + 4
	if e == 8 {
		goto e
	}
	c = e
	goto c
a:
	m.G0 = b + 16
	return d
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == 0 {
		goto f
	}
	n = Fn10178(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		d = 1
		goto a
	}
f:
	d = 0
	goto a
d:
	d = 1
	goto a
b:
	return 0
}
func Fn24826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, h, b, k, e, c i
	var l j
	d = 0
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	if l1 == d {
		goto a
	}
	Fn24233(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	c = l1 << 2
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, e, i(0), c)
c:
	*I(p.Add(a, v(u(l0))+4)) = e + c
a:
	return l0
b:
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, k-b)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	return 0
}
func Fn24830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, j, r, c, s, e, k, t, w, l, n, x, d, y, o i
	var f, z, A, g, B i
	_ = s
	q = m.G0
	b = q - 32
	m.G0 = b
	j = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	s = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	e = l1
c:
	if e != 0 {
		goto d
	}
	k = 10036784
e:
	*I(p.Add(a, u(j))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	t = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(t)
	w = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto f
	}
	l = c
g:
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = *I(p.Add(a, u(l0)))
	if x == 0 {
		g = n
		goto a
	}
	d = n
h:
	y = Fn17640(m, b, d)
	a = m.M
	if y != 0 {
		g = d
		goto a
	}
	o = 48
	f = d + o
	z = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, u(l0)))
	if f != z+A*o {
		d = f
		goto h
	}
	g = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	m.G0 = b + 32
	return B
b:
	e = r
	goto c
d:
	k = e
	goto e
f:
	l = w
	goto g
}
func Fn24892(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, c, d, k, l, n, o, q, r i
	var e, s j
	_, _ = n, q
	f = m.G0
	a = f - 32
	m.G0 = a
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = e
	*D(p.Add(b, v(u(a))+8)) = l1
	g = 534
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	if l3 != 0 {
		goto b
	}
	c = 2
c:
	if l3 != 0 {
		goto d
	}
	d = 0
e:
	Fn24887(m, l0, c, a+8, l2, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 32
	return
f:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
b:
	c = 3
	goto c
d:
	d = 10001
	goto e
}
func Fn24895(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, c, d, k, l, n, o, q, r i
	var e, s j
	_, _ = n, q
	f = m.G0
	a = f - 32
	m.G0 = a
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = e
	*D(p.Add(b, v(u(a))+8)) = l1
	g = 534
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	if l3 != 0 {
		goto b
	}
	c = 4
c:
	if l3 != 0 {
		goto d
	}
	d = 0
e:
	Fn24887(m, l0, c, a+8, l2, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 32
	return
f:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
b:
	c = 5
	goto c
d:
	d = 10002
	goto e
}
func Fn25172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, d, b, j, r, k, e, c, s, l, f, g, n, t, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = h
	j = d
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if r != q {
		goto c
	}
	e = b
d:
	if e != 0 {
		goto e
	}
	c = h + d<<2
f:
	s = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, v(u(l0))+8))
	f = s + l<<2
	if c == f {
		return 0
	}
	g = c + 4
	if g == f {
		o = l
		goto g
	}
	n = f - g
	if n == 0 {
		goto h
	}
	base.MemoryCopy(m, c, g, n)
h:
	t = *I(p.Add(a, v(u(l0))+8))
	o = t
g:
	*I(p.Add(a, v(u(l0))+8)) = o + -1
	return 1
a:
	e = 0
	goto d
c:
	k = j + -1
	if k != 0 {
		b = b + 4
		j = k
		goto b
	}
	goto a
e:
	c = e
	goto f
}
func Fn25244(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, c, q, r, s, e, f, g, t, w, x i
	var h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch j {
	case 0:
		h = 0
		goto b
	case 1:
		goto c
	default:
	}
	n = Fn9798(m, 200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	c = Fn10072(m, n)
	a = m.M
	q = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9762024
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = r
	s = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+172)) = e
	if e != 0 {
		goto d
	}
	f = c + 164
e:
	*I(p.Add(a, v(u(c))+168)) = f
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = g
	*I(p.Add(a, u(c))) = 9761284
	*I(p.Add(a, v(u(c))+188)) = 14814388
	*I(p.Add(a, v(u(c))+184)) = g
	t = 1
	*B(p.Add(a, v(u(c))+103)) = b(t)
	*I(p.Add(a, v(u(c))+192)) = c + 188
	Fn10081(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 1
	*B(p.Add(a, v(u(c))+176)) = b(x)
	h = c
b:
	return h
c:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	return l
a:
	return 0
d:
	f = s
	goto e
}
func Fn25264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn25311(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	base.MemoryFill(m, b+12, i(0), i(36))
	h = Fn25312(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 != k {
		goto d
	}
a:
	m.G0 = b + 48
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn25265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, n i
	var c, e, g, h, j, o, q, r d
	var k f
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
		c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
		if base.F64_eq(c, d(-1)) != 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
			e = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
			if base.F64_eq(e, d(-1)) != 0 {
			} else {
				k = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				g = base.F64_promote_f32(k)
				if base.F32_gt(k, f(0)) != 0 {
					h = base.F64_div(e, g)
				} else {
					h = d(0)
				}
				j = base.F64_mul(c, h)
				*D(p.Add(a, v(u(l2))+56)) = base.F64_mul(j, g)
				o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
				q = *D(p.Add(a, v(u(l1))+8))
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				r = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
				*D(p.Add(a, v(u(l2))+64)) = base.F64_add(base.F64_add(o, q), base.F64_mul(j, r))
			}
		}
	}
	return
}
func Fn25299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, f, g, h, d, j, r, l, n, s, t, w, x, y, e i
	var o, b i
	c = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	*I(p.Add(a, v(u(l0))+v(k[10]))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f == c {
		b = c
		goto a
	}
	g = 0
	h = f
	d = g
	j = g
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4)))
	if l == 0 {
		e = h
		goto c
	}
	n = 1
	s = Fn26728(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s != 0 {
		b = n
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x == 3 {
		b = n
		goto a
	}
	y = *I(p.Add(a, v(u(l2))+4))
	e = y
c:
	o = j + 1
	if u(o) < u(e) {
		h = e
		d = d + 4
		j = o
		goto b
	}
	b = 0
a:
	*I(p.Add(a, v(u(l0))+v(k[10]))) = q
	return b
d:
	return 0
}
func Fn25364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, f, g, h, j, l, n, o, q, r, s, t, w, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4344, 4)))
	if d == 0 {
		goto c
	}
	c = d
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, 15078284, f, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, k[11]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, 15078284, n, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if t == 0 {
		goto b
	}
	Fn25358(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, u(c)))
	if e != 0 {
		c = e
		goto d
	}
c:
	return
a:
	return
}
func Fn25390(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, l, b, n, c, o, d, q, g, e, h, r, s, t, j i
	_, _ = o, r
	f = 0
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = f
	if l == f {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	o = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto d
	}
	g = b + 8
e:
	e = g
	h = d * 52
f:
	r = Fn46719(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	j = h + -52
	if j != 0 {
		e = e + 52
		h = j
		goto f
	}
a:
	return l0
b:
	d = n
	goto c
d:
	g = q
	goto e
g:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
}
func Fn25528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	_, _, _, _ = c, f, l, o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if b == 0 {
		goto b
	}
	c = Fn28764(m, l2, 1510191, 10)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if e != 2 {
		goto c
	}
	f = Fn28764(m, l2, 1476755, 6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, v(u(l0))+160))
	Fn22032(m, l1, l2, h, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+472))
	switch k + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	return
a:
	return
e:
	o = Fn28764(m, l2, 1475708, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	l = Fn28764(m, l2, 240613, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
}
func Fn25571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, k, l, c, n, h, j, o, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != 0 {
		goto b
	}
	g = 0
	d = g
	e = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = d
	return e
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	c = Fn16850(m, 20, l, 9685386)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if c == 0 {
		d = 0
		e = 1
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(h)
	*I(p.Add(a, u(c))) = f
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = j
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+8)) = o
	*I(p.Add(a, v(u(c))+4)) = j
	d = c
	e = h
	goto a
c:
	return 0
}
func Fn25576(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+132))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+131)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+120))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+107)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+96))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, j)
		a = m.M
	}
	k = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, l)
		a = m.M
	}
	return l0
}
func Fn25723(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, b i
	var A j
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 280, 4)))
	d = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 188, 4)))
	A = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if A&4611686018427387904 != 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if s != 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 280, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 148, 4)))
	b = base.B2i32(z == 0)
b:
	return b
a:
	return 0
}
func Fn25897(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k i
	var l, n j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch d + -100 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn25897(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn25897(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	n = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	Fn25930(m, b, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
}
func Fn26157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, d, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	if l0 == l1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = Fn9471(m, c, g)
	a = m.M
	if h == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = j
	Fn52178(m, 1253, 0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 1
c:
	m.G0 = b + 16
	return e
a:
	if l1 != 0 {
		goto d
	}
	d = l0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	e = 0
	goto c
b:
	return 0
d:
	d = l1
	goto e
}
func Fn26353(m *base.Module, l0 int32) {
	a := m.M
	var c, g, h, e, j, k, d, l, n, f, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if g == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
			e = h + -1
			*I(p.Add(a, v(u(c))+20)) = e
			j = *I(p.Add(a, v(u(c))+16))
			if j != 2 {
			} else {
				if e != 0 {
				} else {
					k = 1
					*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(k)
				}
			}
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if d == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		if l == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
			f = n + -1
			*I(p.Add(a, v(u(d))+20)) = f
			o = *I(p.Add(a, v(u(d))+16))
			if o != 2 {
			} else {
				if f != 0 {
				} else {
					q = 1
					*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(q)
				}
			}
		}
	}
	*J(p.Add(a, v(u(l0))+388)) = 0
	return
}
func Fn26435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, d, f i
	e = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+236)) = l1
	switch l1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto a
	case 13, 14:
		goto b
	case 15:
		goto c
	default:
	}
	c = l1 + -245
	if 9 < u(c) {
		goto b
	}
	d = i(1) << (uint(c) % 32)
	if d&240 != 0 {
		goto d
	}
	if d&769 != 0 {
		goto c
	}
	if c == 1 {
		goto a
	}
b:
	f = 0
	*B(p.Add(a, v(u(l0))+244)) = b(f)
	*I(p.Add(a, v(u(l0))+236)) = 243
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = l3
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = 15060140
	return
}
func Fn27100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, c, e, f, g, o, h, j, k, q, d, r i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(b < 0)
	if b < 0 {
		c = l
	} else {
		c = l0 + 8
	}
	e = l1 << 2
	f = c + e
	g = f + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = o
	} else {
		h = b
	}
	j = h << 2
	if g == c+j {
		d = b
	} else {
		k = j - e + -4
		if k == 0 {
		} else {
			base.MemoryCopy(m, f, g, k)
		}
		q = *I(p.Add(a, v(u(l0))+4))
		d = q
	}
	if d < 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = r + -1
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = d + -1
	return
}
func Fn27102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, c, e, f, g, o, h, j, k, q, d, r i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(b < 0)
	if b < 0 {
		c = l
	} else {
		c = l0 + 8
	}
	e = l1 << 2
	f = c + e
	g = f + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = o
	} else {
		h = b
	}
	j = h << 2
	if g == c+j {
		d = b
	} else {
		k = j - e + -4
		if k == 0 {
		} else {
			base.MemoryCopy(m, f, g, k)
		}
		q = *I(p.Add(a, v(u(l0))+4))
		d = q
	}
	if d < 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = r + -1
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = d + -1
	return
}
func Fn27206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	var k j
	c = m.G0
	b = c - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	d = Fn46967(m, l1, l2, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
a:
	m.G0 = b + 16
	return
c:
	f = *I(p.Add(a, v(u(b))+8))
	if f != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	goto a
b:
	return
d:
	g = Fn46974(m, l1, l2, b+8|4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
		goto a
	}
	k = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
	goto a
}
func Fn27756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, c i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if e == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	Fn52178(m, 1765, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	c = 1
b:
	m.G0 = b + 16
	return c
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if k&1023 != 1 {
		goto f
	}
	c = 0
	goto b
c:
	h = Fn27625(m, l0, l1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	l = Fn27620(m, b, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto b
}
func Fn27814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var n u
	a := m.M
	var o, q, c, r, s, t, w, x, y, z, A, h, e, d, C, j i
	var f, l, g, D, E, F, G, H, J i
	_, _, _ = s, y, E
	o = 0
	q = m.G0
	c = q - 96
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	s = Fn9559(m, r+4, o)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = 0
	x = *I(p.Add(a, k[12]))
	y = Fn44961(m, l2+t+1336, x, c, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = 0
	h = *I(p.Add(a, k[13]))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(A)
	e = h + 4
c:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = 0
	f = d & 2147483647
	if f == 1 {
		goto d
	}
	l = d + -1
e:
	if f == 2147483647 {
		goto f
	}
	g = l
g:
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(g)))
	if d != D {
		goto c
	}
	if g != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	if -1 < d {
		goto a
	}
h:
	E = Fn9368(m, e, f)
	a = m.M
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = Fn9478(m, c)
	a = m.M
	H = Fn52155(m, F, c, G)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 96
		return H
	}
b:
	return 0
d:
	l = j
	goto e
f:
	g = j
	goto g
}
func Fn28142(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, e, d, n, o, f, g, q, b, r, s, t, h, c i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if j != 0 {
		c = l0
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+76)))
	if k&1 != 0 {
		c = l0
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+88)))
	if l&1 != 0 {
		c = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	if e == 0 {
		c = l0
		goto a
	}
	d = e
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = 2
	g = *I(p.Add(a, v(u(d))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q+g&255<<(uint(f)%32))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if r != 0 {
		c = b
		goto a
	}
	s = i(*B(p.Add(a, v(u(b))+76)))
	if s&1 != 0 {
		c = b
		goto a
	}
	t = i(*B(p.Add(a, v(u(b))+88)))
	if t&1 != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if h != 0 {
		d = h
		goto b
	}
	c = b
a:
	return c
}
func Fn28252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b, n, o i
	_, _, _, _ = c, e, g, n
	switch l4 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
b:
	if l3 != 0 {
		goto g
	}
	b = 212328
h:
	n = Fn28764(m, l1, b, 9)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	return
e:
	g = Fn28764(m, l1, 1511892, 9)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, l5, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = Fn28764(m, l1, 308416, 5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
c:
	c = Fn28764(m, l1, 213873, 6)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto b
	}
a:
	return
g:
	b = 11568
	goto h
}
func Fn28261(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1732, 4)))
	c = *I(p.Add(a, v(u(l0))+1728))
	if u(e-c) < 560 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1728)) = c + 560
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	*I(p.Add(a, u(b))) = 10831152
	base.MemoryFill(m, b+8, i(0), i(38))
c:
	return b
a:
	f = Fn52150(m, l0+1724, 560)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn28305(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, j, b, k, d, e, l, n, c, g i
	f = Fn9478(m, l0)
	a = m.M
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+380)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = f&-8 + 8
	if u(k-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c == 0 {
		goto a
	}
	g = f + 1
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, g)
a:
	return c
b:
	l = Fn52150(m, b, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
	return 0
}
func Fn28306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, j, e, f, k, l, c, n i
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	f = l1&-8 + 8
	if u(j-e) < u(f) {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + f
	c = e
b:
	if c == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	base.MemoryCopy(m, c, l0, l1)
d:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l1)), 0, 1))) = b(n)
c:
	return c
a:
	k = Fn52150(m, d, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
	return 0
}
func Fn28629(m *base.Module, l0 int32) {
	a := m.M
	var e, c, l, d, f, g, h, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	if e != 0 {
		g = e
		goto a
	}
	c = Fn52206(m, 40, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = 0
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(d)
	*J(p.Add(a, v(u(c))+12)) = 35184372097024
	f = 18399584
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = d
	*I(p.Add(a, v(u(c))+32)) = 4192
	*I(p.Add(a, v(u(l0))+652)) = c
	g = c
a:
	h = *I(p.Add(a, v(u(l0))+44))
	j = 1048576
	if u(j) < u(h) {
		goto c
	}
	k = j
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = k
	return
b:
	return
c:
	k = h
	goto d
}
func Fn28893(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, g, h, j, k, e, l, n, o, q, f, r, s, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if d != 1 {
		goto b
	}
	if b == 0 {
		return 0
	}
b:
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	switch j + -6 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = 1
	}
a:
	return c
c:
	f = 1
	r = i(*B(p.Add(a, v(u(l0))+20)))
	if u(f) < u(r) {
		c = f
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+8))
	c = s
	goto a
e:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	return q
f:
	e = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	n = *I(p.Add(a, v(u(e))+8))
	return (l - n) >> 2
d:
	return 0
}
func Fn29088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, r, s, t, c, w, x, y, z, d i
	var e, f, g, h, l, n j
	o = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = 32
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 8)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i, i) i)(m, b, base.I32_wrap_i64(e), base.I32_wrap_i64(j(v(e)>>(uint(f)%64))), base.I32_wrap_i64(g), base.I32_wrap_i64(j(v(g)>>(uint(f)%64))))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = o
		goto b
	}
	c = *I(p.Add(a, k[1]))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	l = 32
	n = *J(p.Add(a, v(u(l2))+44))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i) i)(m, c, base.I32_wrap_i64(h), base.I32_wrap_i64(j(v(h)>>(uint(l)%64))), base.I32_wrap_i64(n), base.I32_wrap_i64(j(v(n)>>(uint(l)%64))))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = base.B2i32(y == 0)
b:
	return d
a:
	return 0
}
func Fn29105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, k, d, l, n, e, o i
	var q, r j
	if l1 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = l1
c:
	c = 2
	g = b + -1
	h = i(u(g) >> 1)
	k = f + h<<(uint(c)%32)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	n = f + b<<(uint(c)%32)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	if o != c {
		goto d
	}
	if l == 2 {
		goto b
	}
a:
	return
b:
	*I(p.Add(a, u(k))) = e
	*I(p.Add(a, u(n))) = d
	if 1 < u(g) {
		b = h
		goto c
	}
	goto a
d:
	if l == 2 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	if r < q {
		goto a
	}
	goto b
	goto b
}
func Fn29735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn29449(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 20
		d = d + 1
		goto a
	}
	return
}
func Fn29892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e i
	var f, g, h, j, k, l, n, o d
	c = m.G0
	b = c - 32
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, u(b))) = j
	Fn29900(m, b+24, b+16, b+8, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	k = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
	l = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = l
	n = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = n
	o = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = o
	m.G0 = b + 32
	return
}
func Fn30173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn29849(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 20
		d = d + 1
		goto a
	}
	return
}
func Fn30367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn30226(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn30705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, c, w, x, e, g, f, l, y, d, h, z, n, A, C i
	var j, D, E, o, F, q, G, H, r, s i
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	*I(p.Add(a, v(u(c))+8)) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = w + -48
b:
	g = e + 24
	if g == x {
		goto c
	}
	f = c + 8
	l = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(l)
	*B(p.Add(a, v(u(d))+14)) = b(l)
	h = Fn30697(m, l0, g, e, f, d+15, d+14)
	a = m.M
	switch h + 1 {
	case 0, 2:
		goto d
	case 1:
		goto a
	default:
	}
	C = Fn29558(m, g, e, l0)
	a = m.M
	j = C
e:
	if j == 0 {
		goto f
	}
	if j*h < 1 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = D + h
a:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	q = E ^ 1
g:
	m.G0 = d + 16
	if q&1 != 0 {
		e = e + -24
		goto b
	}
c:
	G = *I(p.Add(a, v(u(c))+8))
	H = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if G != 0 {
		goto h
	}
	r = -1
i:
	if H != 0 {
		goto j
	}
	s = r
k:
	return s
f:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(F)
	q = o
	goto g
d:
	z = i(*B(p.Add(a, v(u(d))+15)))
	if z != 0 {
		goto l
	}
	n = e
m:
	A = Fn30698(m, l0, n, h)
	a = m.M
	j = A
	goto e
l:
	n = g
	goto m
h:
	r = 1
	goto i
j:
	s = 0
	goto k
}
func Fn30748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r i
	c = m.G0
	b = c - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn30775(m, l1, l2, f+-1, l5, b+15, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(l) < 2 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return l4
a:
	return 0
}
func Fn31041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r i
	c = m.G0
	b = c - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn30775(m, l1, l2, f+-1, l5, b+15, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(l) < 2 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return l4
a:
	return 0
}
func Fn31053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn30802(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn31093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, h, k, l, e, n, o, f, q i
	var r j
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l1 == d {
		goto b
	}
	Fn31828(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn31829(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	o = 1
	*B(p.Add(a, v(u(c))+12)) = b(o)
	f = c + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if q != 0 {
		goto c
	}
	Fn31833(m, f)
	a = m.M
c:
	m.G0 = c + 16
	return l0
a:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 8
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if n != 0 {
		goto d
	}
	Fn31833(m, e)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn31509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, o, q, e, c, a, d, k, r, s, t, l, n, f, g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = base.I32_div_s(o-j, i(80))
	e = q
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			r = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if r != 1 {
				f = c
				g = d
			} else {
				s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				l = base.B2i32(u(s) < 2) & base.B2i32(1 < u(t))
				if l != 0 {
					n = k
				} else {
					n = c
				}
				f = n
				g = d + l
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn31939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, c, d, k, e, f, l i
	var n j
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = h
	d = 1
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == k {
		m.G0 = b + 16
		return
	}
	e = 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = f
	n = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn31087(m, c, l1, b, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l2))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn31948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn31111(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn32133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*I(p.Add(b, v(u(a))+24)) = l3
	*I(p.Add(b, v(u(a))+20)) = a + 28
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+12)) = l3
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l3
	*I(p.Add(b, u(a))) = l3
	d = Fn32135(m, l0, a+16, a+20, a+12, a+8, a+4, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, v(u(a))+28))
	m.G0 = a + 32
	return f
}
func Fn32219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*I(p.Add(b, v(u(a))+24)) = l3
	*I(p.Add(b, v(u(a))+20)) = a + 28
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+12)) = l3
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l3
	*I(p.Add(b, u(a))) = l3
	d = Fn32220(m, l0, a+16, a+20, a+12, a+8, a+4, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, v(u(a))+28))
	m.G0 = a + 32
	return f
}
func Fn32601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, c, d, k, e, f, l i
	var n j
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = h
	d = 1
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == k {
		m.G0 = b + 16
		return
	}
	e = 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = f
	n = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn31938(m, c, l1, b, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l2))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn32740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, f, P, Q, g, h, e, n, R, c, k, S, T, t, U i
	var V, W, q, w, x, o, y, X, r, Y, Z, aa, ab, ac, z, l i
	var ad, A, ae, C, af, E, F, ag, G, H, s i
	var K j
	var L, ah, ai d
	N = 0
	O = m.G0
	f = O - 32
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(N)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = K
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Q = *I(p.Add(a, v(u(l1))+4))
	g = Q
f:
	h = g + 24
	if h == P {
		goto g
	}
	e = f + 8
	n = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn30300(m, c+4, l0, g, h, e, c+15, c+14, c+13)
	a = m.M
	k = *I(p.Add(a, v(u(c))+4))
	if k == n {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+8)))
	if S != 0 {
		goto h
	}
	switch k + 1 {
	case 0, 2:
		goto i
	default:
	}
	V = i(*B(p.Add(a, v(u(c))+13)))
	if V != 0 {
		goto j
	}
	W = Fn30039(m, l2, g, h, l0)
	a = m.M
	o = W
b:
	if o != 0 {
		goto k
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(X)
	z = y
l:
	m.G0 = c + 16
	if z&1 != 0 {
		g = h
		goto f
	}
g:
	l = f + 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ad != 0 {
		H = 0
		goto c
	}
	A = *I(p.Add(a, v(u(l))+8))
	if A == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(l))+12))
	if ae == 0 {
		goto d
	}
	C = *I(p.Add(a, u(l)))
	if A < 1 {
		goto m
	}
	af = *I(p.Add(a, v(u(l))+4))
	if C == 0-af {
		goto n
	}
	E = 1
o:
	s = E
e:
	m.G0 = f + 32
	return s
a:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	z = ac ^ 1
	goto l
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = aa - k
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ab - k
	goto a
i:
	T = i(*B(p.Add(a, v(u(c))+15)))
	if T != 0 {
		goto p
	}
	t = h
q:
	U = Fn30301(m, l2, l0, t, c+4)
	a = m.M
	o = U
	goto b
p:
	t = g
	goto q
j:
	q = 0
	w = base.B2i32(q < k) - base.B2i32(k < q)
	L = d(3.141592653589793)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(L, ah), ai), L) != 0 {
		goto r
	}
	x = w
s:
	o = x
	goto b
r:
	x = q - w
	goto s
k:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto t
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Y + r
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = Z + r
	goto a
c:
	s = H
	goto e
d:
	ag = *I(p.Add(a, u(l)))
	if ag != 0 {
		goto u
	}
	G = -1
v:
	H = G
	goto c
m:
	if C != 0 {
		goto w
	}
	F = -1
x:
	s = F
	goto e
n:
	E = -1
	goto o
w:
	F = 1
	goto x
u:
	G = 1
	goto v
}
func Fn32785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r i
	c = m.G0
	b = c - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn32812(m, l1, l2, f+-1, l5, b+15, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(l) < 2 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return l4
a:
	return 0
}
func Fn32876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e i
	var f, g, h, j, k, l, n, o d
	c = m.G0
	b = c - 32
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, u(b))) = j
	Fn29900(m, b+24, b+16, b+8, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	k = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
	l = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = l
	n = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = n
	o = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = o
	m.G0 = b + 32
	return
}
func Fn33074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r i
	c = m.G0
	b = c - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn32812(m, l1, l2, f+-1, l5, b+15, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(l) < 2 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return l4
a:
	return 0
}
func Fn33086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn32839(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn33125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, h, k, l, e, n, o, f, q i
	var r j
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l1 == d {
		goto b
	}
	Fn33785(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn33786(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	o = 1
	*B(p.Add(a, v(u(c))+12)) = b(o)
	f = c + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if q != 0 {
		goto c
	}
	Fn33790(m, f)
	a = m.M
c:
	m.G0 = c + 16
	return l0
a:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 8
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if n != 0 {
		goto d
	}
	Fn33790(m, e)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn33450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, o, q, e, c, a, d, k, r, s, t, l, n, f, g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = base.I32_div_s(o-j, i(80))
	e = q
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			r = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if r != 1 {
				f = c
				g = d
			} else {
				s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				l = base.B2i32(u(s) < 2) & base.B2i32(1 < u(t))
				if l != 0 {
					n = k
				} else {
					n = c
				}
				f = n
				g = d + l
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn33727(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, c, b, k, e, l, n i
	var o, q, f, g, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, l1, b+8, e+15)
	a = m.M
	m.G0 = e + c
	if l == 0 {
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	h = o
b:
	m.G0 = b + 16
	return h
a:
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = base.F64_sqrt(f)
	r = Fn33728(m, g)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = base.F64_mul(base.F64_mul(q, d(0.5)), base.F64_add(base.F64_div(base.F64_mul(base.F64_sub(d(1), f), r), g), d(1)))
		goto b
	}
	return d(0)
}
func Fn33889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, c, d, k, e, f, l i
	var n j
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = h
	d = 1
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == k {
		m.G0 = b + 16
		return
	}
	e = 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = f
	n = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn33119(m, c, l1, b, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l2))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn33898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn33142(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn34083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*I(p.Add(b, v(u(a))+24)) = l3
	*I(p.Add(b, v(u(a))+20)) = a + 28
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+12)) = l3
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l3
	*I(p.Add(b, u(a))) = l3
	d = Fn34085(m, l0, a+16, a+20, a+12, a+8, a+4, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, v(u(a))+28))
	m.G0 = a + 32
	return f
}
func Fn34113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e i
	var f, g, h, j, k, l, n, o d
	c = m.G0
	b = c - 32
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, u(b))) = j
	Fn29900(m, b+24, b+16, b+8, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	k = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k
	l = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
	n = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = n
	o = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = o
	m.G0 = b + 32
	return
}
func Fn34178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*I(p.Add(b, v(u(a))+24)) = l3
	*I(p.Add(b, v(u(a))+20)) = a + 28
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+12)) = l3
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l3
	*I(p.Add(b, u(a))) = l3
	d = Fn34179(m, l0, a+16, a+20, a+12, a+8, a+4, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, v(u(a))+28))
	m.G0 = a + 32
	return f
}
func Fn34262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, f, P, Q, g, h, e, n, R, c, k, S, T, t, U i
	var V, W, q, w, x, o, y, X, r, Y, Z, aa, ab, ac, z, l i
	var ad, A, ae, C, af, E, F, ag, G, H, s i
	var K j
	var L, ah, ai d
	N = 0
	O = m.G0
	f = O - 32
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(N)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = K
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	g = Q
f:
	h = g + 24
	if h == P {
		goto g
	}
	e = f + 8
	n = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn33806(m, c+4, l0, g, h, e, c+15, c+14, c+13)
	a = m.M
	k = *I(p.Add(a, v(u(c))+4))
	if k == n {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+8)))
	if S != 0 {
		goto h
	}
	switch k + 1 {
	case 0, 2:
		goto i
	default:
	}
	V = i(*B(p.Add(a, v(u(c))+13)))
	if V != 0 {
		goto j
	}
	W = Fn33808(m, g, h, l0)
	a = m.M
	o = W
b:
	if o != 0 {
		goto k
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(X)
	z = y
l:
	m.G0 = c + 16
	if z&1 != 0 {
		g = h
		goto f
	}
g:
	l = f + 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ad != 0 {
		H = 0
		goto c
	}
	A = *I(p.Add(a, v(u(l))+8))
	if A == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(l))+12))
	if ae == 0 {
		goto d
	}
	C = *I(p.Add(a, u(l)))
	if A < 1 {
		goto m
	}
	af = *I(p.Add(a, v(u(l))+4))
	if C == 0-af {
		goto n
	}
	E = 1
o:
	s = E
e:
	m.G0 = f + 32
	return s
a:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	z = ac ^ 1
	goto l
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = aa - k
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ab - k
	goto a
i:
	T = i(*B(p.Add(a, v(u(c))+15)))
	if T != 0 {
		goto p
	}
	t = h
q:
	U = Fn33807(m, l2, l0, t, c+4)
	a = m.M
	o = U
	goto b
p:
	t = g
	goto q
j:
	q = 0
	w = base.B2i32(q < k) - base.B2i32(k < q)
	L = d(3.141592653589793)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(L, ah), ai), L) != 0 {
		goto r
	}
	x = w
s:
	o = x
	goto b
r:
	x = q - w
	goto s
k:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto t
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Y + r
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = Z + r
	goto a
c:
	s = H
	goto e
d:
	ag = *I(p.Add(a, u(l)))
	if ag != 0 {
		goto u
	}
	G = -1
v:
	H = G
	goto c
m:
	if C != 0 {
		goto w
	}
	F = -1
x:
	s = F
	goto e
n:
	E = -1
	goto o
w:
	F = 1
	goto x
u:
	G = 1
	goto v
}
func Fn34585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, c, d, k, e, f, l i
	var n j
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = h
	d = 1
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == k {
		m.G0 = b + 16
		return
	}
	e = 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = f
	n = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn33888(m, c, l1, b, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l2))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn35150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f d
	var g, h, j, k, l, n, o, q, r, s, t, w, x, y, z, A i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = c
	e = *D(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = e
	f = *D(p.Add(a, v(u(l0))+16))
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8))) = f
		return
	}
a:
	return
}
func Fn35451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, c, w, x, e, g, f, l, y, d, h, z, n, A, C i
	var j, D, E, o, F, q, G, H, r, s i
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	*I(p.Add(a, v(u(c))+8)) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = w + -48
b:
	g = e + 24
	if g == x {
		goto c
	}
	f = c + 8
	l = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(l)
	*B(p.Add(a, v(u(d))+14)) = b(l)
	h = Fn35453(m, l0, g, e, f, d+15, d+14)
	a = m.M
	switch h + 1 {
	case 0, 2:
		goto d
	case 1:
		goto a
	default:
	}
	C = Fn35455(m, g, e, l0)
	a = m.M
	j = C
e:
	if j == 0 {
		goto f
	}
	if j*h < 1 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = D + h
a:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	q = E ^ 1
g:
	m.G0 = d + 16
	if q&1 != 0 {
		e = e + -24
		goto b
	}
c:
	G = *I(p.Add(a, v(u(c))+8))
	H = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if G != 0 {
		goto h
	}
	r = -1
i:
	if H != 0 {
		goto j
	}
	s = r
k:
	return s
f:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(F)
	q = o
	goto g
d:
	z = i(*B(p.Add(a, v(u(d))+15)))
	if z != 0 {
		goto l
	}
	n = e
m:
	A = Fn35454(m, l0, n, h)
	a = m.M
	j = A
	goto e
l:
	n = g
	goto m
h:
	r = 1
	goto i
j:
	s = 0
	goto k
}
func Fn35464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h i
	_ = f
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+20)) = l1
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l2
	*I(p.Add(c, v(u(a))+8)) = l2
	*I(p.Add(c, v(u(a))+4)) = l2
	f = Fn35465(m, l0, a+20, a+24, a+16, a+12, a+8, a+4)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = i(*B(p.Add(c, v(u(a))+24)))
	m.G0 = a + 32
	return (h ^ -1) & 1
}
func Fn35508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn35389(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 44
		d = d + 1
		goto a
	}
	return
}
func Fn35652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h i
	_ = f
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+20)) = l1
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l2
	*I(p.Add(c, v(u(a))+8)) = l2
	*I(p.Add(c, v(u(a))+4)) = l2
	f = Fn35653(m, l0, a+20, a+24, a+16, a+12, a+8, a+4)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = i(*B(p.Add(c, v(u(a))+24)))
	m.G0 = a + 32
	return (h ^ -1) & 1
}
func Fn35838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h i
	_ = f
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+20)) = l1
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l2
	*I(p.Add(c, v(u(a))+8)) = l2
	*I(p.Add(c, v(u(a))+4)) = l2
	f = Fn35839(m, l0, a+20, a+24, a+16, a+12, a+8, a+4)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = i(*B(p.Add(c, v(u(a))+24)))
	m.G0 = a + 32
	return (h ^ -1) & 1
}
func Fn35991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h i
	_ = f
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l2
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+20)) = l1
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l2
	*I(p.Add(c, v(u(a))+8)) = l2
	*I(p.Add(c, v(u(a))+4)) = l2
	f = Fn35992(m, l0, a+20, a+24, a+16, a+12, a+8, a+4)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = i(*B(p.Add(c, v(u(a))+24)))
	m.G0 = a + 32
	return (h ^ -1) & 1
}
func Fn36220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, o, q, e, c, a, d, k, r, s, t, l, n, f, g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = base.I32_div_s(o-j, i(80))
	e = q
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			r = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if r != 1 {
				f = c
				g = d
			} else {
				s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				l = base.B2i32(u(s) < 2) & base.B2i32(1 < u(t))
				if l != 0 {
					n = k
				} else {
					n = c
				}
				f = n
				g = d + l
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn36394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, j, o, q, e, c, a, d, k, r, s, t, l, n, f, g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = base.I32_div_s(o-j, i(80))
	e = q
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			r = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if r != 1 {
				f = c
				g = d
			} else {
				s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				l = base.B2i32(u(s) < 2) & base.B2i32(1 < u(t))
				if l != 0 {
					n = k
				} else {
					n = c
				}
				f = n
				g = d + l
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn36737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, k, e, d, f, l, g, n, o i
	var q j
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn36671(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = q | 2199023255552
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	e = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d != 0 {
		goto b
	}
	f = e
c:
	*I(p.Add(a, v(u(b))+8)) = f
	if d == 0 {
		g = e
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = l
d:
	*I(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, u(b))) = g
	n = Fn37009(m, l0, b+8, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 16
		return n
	}
a:
	return 0
b:
	f = 0
	goto c
}
func Fn37650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn30800(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 20
		d = d + 1
		goto a
	}
	return
}
func Fn37724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, c, d, h, e, k, l i
	var n j
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = k
	n = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	Fn32837(m, c, l1, l2, l3, b, l5)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, v(u(l4))+4)) = d
		c = c + 20
		d = d + 1
		goto a
	}
	return
}
func Fn38015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, k, d, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, C, D, E i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	if d == 70 {
		goto c
	}
	if d != 48 {
		goto d
	}
c:
	l = 1
	*B(p.Add(a, v(u(l1))+9)) = b(l)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s*20)), 8, 4)))
	w = Fn29384(m, l6, t+-24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 5, 1))))
	if z != 70 {
		goto i
	}
	A = 1
	*B(p.Add(a, v(u(l1))+9)) = b(A)
a:
	*I(p.Add(a, u(l0))) = 0
	f = 0
	*J(p.Add(a, v(u(l0))+24)) = f
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = f
	return
d:
	n = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((n+-58)&255) {
		goto j
	}
	o = 49
	*B(p.Add(a, v(u(l1))+2)) = b(o)
j:
	goto e
f:
	c = e
	goto g
h:
	return
i:
	C = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((C+-58)&255) {
		goto k
	}
	D = 48
	*B(p.Add(a, v(u(l1))+5)) = b(D)
k:
	goto a
}
func Fn38017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, k, d, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, C, D, E i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if d == 70 {
		goto c
	}
	if d != 48 {
		goto d
	}
c:
	l = 1
	*B(p.Add(a, v(u(l1))+9)) = b(l)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s*20)), 8, 4)))
	w = Fn29384(m, l6, t+-24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 7, 1))))
	if z != 70 {
		goto i
	}
	A = 1
	*B(p.Add(a, v(u(l1))+9)) = b(A)
a:
	*I(p.Add(a, u(l0))) = 0
	f = 0
	*J(p.Add(a, v(u(l0))+24)) = f
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = f
	return
d:
	n = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((n+-58)&255) {
		goto j
	}
	o = 49
	*B(p.Add(a, v(u(l1))+6)) = b(o)
j:
	goto e
f:
	c = e
	goto g
h:
	return
i:
	C = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((C+-58)&255) {
		goto k
	}
	D = 48
	*B(p.Add(a, v(u(l1))+7)) = b(D)
k:
	goto a
}
func Fn38057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, n, g, h, o, c, q, r, j, s, k, l, e i
	var t, w d
	if l2 == l3 {
		e = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	switch f + -1 {
	case 0, 3:
		goto b
	default:
		e = 1
	}
a:
	return e
b:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n != 1 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = m.G0
	c = o - 16
	m.G0 = c
	t = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(c))) = w
	q = Fn29370(m, c+8, c)
	a = m.M
	if q == g {
		j = g
		goto d
	}
	r = Fn29652(m, l2, h)
	a = m.M
	j = r
d:
	m.G0 = c + 16
	if j == 0 {
		e = g
		goto a
	}
	switch f + -1 {
	case 0:
	default:
		e = 1
		goto a
	case 3:
		goto e
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	l = 1
	*B(p.Add(a, u(l0))) = b(l)
	e = l
	goto a
c:
	k = 1
	if f != k {
		e = k
		goto a
	}
	goto f
e:
	s = 0
	*B(p.Add(a, u(l0))) = b(s)
	return 1
}
func Fn38336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, k, d, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, C, D, E i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	if d == 70 {
		goto c
	}
	if d != 48 {
		goto d
	}
c:
	l = 1
	*B(p.Add(a, v(u(l1))+9)) = b(l)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s*20)), 8, 4)))
	w = Fn29337(m, l6, t+-24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 5, 1))))
	if z != 70 {
		goto i
	}
	A = 1
	*B(p.Add(a, v(u(l1))+9)) = b(A)
a:
	*I(p.Add(a, u(l0))) = 0
	f = 0
	*J(p.Add(a, v(u(l0))+24)) = f
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = f
	return
d:
	n = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((n+-58)&255) {
		goto j
	}
	o = 49
	*B(p.Add(a, v(u(l1))+2)) = b(o)
j:
	goto e
f:
	c = e
	goto g
h:
	return
i:
	C = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((C+-58)&255) {
		goto k
	}
	D = 48
	*B(p.Add(a, v(u(l1))+5)) = b(D)
k:
	goto a
}
func Fn38338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, k, d, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, C, D, E i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if d == 70 {
		goto c
	}
	if d != 48 {
		goto d
	}
c:
	l = 1
	*B(p.Add(a, v(u(l1))+9)) = b(l)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s*20)), 8, 4)))
	w = Fn29337(m, l6, t+-24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 7, 1))))
	if z != 70 {
		goto i
	}
	A = 1
	*B(p.Add(a, v(u(l1))+9)) = b(A)
a:
	*I(p.Add(a, u(l0))) = 0
	f = 0
	*J(p.Add(a, v(u(l0))+24)) = f
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = f
	return
d:
	n = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((n+-58)&255) {
		goto j
	}
	o = 49
	*B(p.Add(a, v(u(l1))+6)) = b(o)
j:
	goto e
f:
	c = e
	goto g
h:
	return
i:
	C = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((C+-58)&255) {
		goto k
	}
	D = 48
	*B(p.Add(a, v(u(l1))+7)) = b(D)
k:
	goto a
}
func Fn38366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, l, n, f, d, g, o, q, h, j, c i
	if l2 == l3 {
		c = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	switch e + -1 {
	case 0, 3:
		goto b
	default:
		c = 1
	}
a:
	return c
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k != 1 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = m.G0
	f = 32
	d = n - f
	m.G0 = d
	g = d + 16
	Fn29877(m, l2, g)
	a = m.M
	Fn29877(m, l, d)
	a = m.M
	o = Fn29840(m, g, d)
	a = m.M
	m.G0 = d + f
	if o == 0 {
		c = 0
		goto a
	}
	switch e + -1 {
	case 0:
	default:
		c = 1
		goto a
	case 3:
		goto d
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	j = 1
	*B(p.Add(a, u(l0))) = b(j)
	c = j
	goto a
c:
	h = 1
	if e != h {
		c = h
		goto a
	}
	goto e
d:
	q = 0
	*B(p.Add(a, u(l0))) = b(q)
	return 1
}
func Fn38631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, k, d, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, C, D, E i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if d == 70 {
		goto c
	}
	if d != 48 {
		goto d
	}
c:
	l = 1
	*B(p.Add(a, v(u(l1))+9)) = b(l)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s*20)), 8, 4)))
	w = Fn29384(m, l6, t+-24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 7, 1))))
	if z != 70 {
		goto i
	}
	A = 1
	*B(p.Add(a, v(u(l1))+9)) = b(A)
a:
	*I(p.Add(a, u(l0))) = 0
	f = 0
	*J(p.Add(a, v(u(l0))+24)) = f
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = f
	return
d:
	n = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((n+-58)&255) {
		goto j
	}
	o = 49
	*B(p.Add(a, v(u(l1))+6)) = b(o)
j:
	goto e
f:
	c = e
	goto g
h:
	return
i:
	C = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((C+-58)&255) {
		goto k
	}
	D = 48
	*B(p.Add(a, v(u(l1))+7)) = b(D)
k:
	goto a
}
func Fn38657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, n, g, h, o, c, q, r, j, s, k, l, e i
	var t, w d
	if l2 == l3 {
		e = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	switch f + -1 {
	case 0, 3:
		goto b
	default:
		e = 1
	}
a:
	return e
b:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n != 1 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = m.G0
	c = o - 16
	m.G0 = c
	t = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(c))) = w
	q = Fn29370(m, c+8, c)
	a = m.M
	if q == g {
		j = g
		goto d
	}
	r = Fn29652(m, l2, h)
	a = m.M
	j = r
d:
	m.G0 = c + 16
	if j == 0 {
		e = g
		goto a
	}
	switch f + -1 {
	case 0:
	default:
		e = 1
		goto a
	case 3:
		goto e
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	l = 1
	*B(p.Add(a, u(l0))) = b(l)
	e = l
	goto a
c:
	k = 1
	if f != k {
		e = k
		goto a
	}
	goto f
e:
	s = 0
	*B(p.Add(a, u(l0))) = b(s)
	return 1
}
func Fn38874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var g, h, k, d, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, C, D, E i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if d == 70 {
		goto c
	}
	if d != 48 {
		goto d
	}
c:
	l = 1
	*B(p.Add(a, v(u(l1))+9)) = b(l)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto f
	}
	c = q
g:
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s*20)), 8, 4)))
	w = Fn29337(m, l6, t+-24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 7, 1))))
	if z != 70 {
		goto i
	}
	A = 1
	*B(p.Add(a, v(u(l1))+9)) = b(A)
a:
	*I(p.Add(a, u(l0))) = 0
	f = 0
	*J(p.Add(a, v(u(l0))+24)) = f
	E = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = f
	return
d:
	n = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((n+-58)&255) {
		goto j
	}
	o = 49
	*B(p.Add(a, v(u(l1))+6)) = b(o)
j:
	goto e
f:
	c = e
	goto g
h:
	return
i:
	C = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((C+-58)&255) {
		goto k
	}
	D = 48
	*B(p.Add(a, v(u(l1))+7)) = b(D)
k:
	goto a
}
func Fn38900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, l, n, f, d, g, o, q, h, j, c i
	if l2 == l3 {
		c = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	switch e + -1 {
	case 0, 3:
		goto b
	default:
		c = 1
	}
a:
	return c
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k != 1 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = m.G0
	f = 32
	d = n - f
	m.G0 = d
	g = d + 16
	Fn29877(m, l2, g)
	a = m.M
	Fn29877(m, l, d)
	a = m.M
	o = Fn29840(m, g, d)
	a = m.M
	m.G0 = d + f
	if o == 0 {
		c = 0
		goto a
	}
	switch e + -1 {
	case 0:
	default:
		c = 1
		goto a
	case 3:
		goto d
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	j = 1
	*B(p.Add(a, u(l0))) = b(j)
	c = j
	goto a
c:
	h = 1
	if e != h {
		c = h
		goto a
	}
	goto e
d:
	q = 0
	*B(p.Add(a, u(l0))) = b(q)
	return 1
}
func Fn39303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, e, n, o, q, r, f, c, g, s, t, w, x, d i
	var h, y, z i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	e = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if u(e) < 2 {
		goto a
	}
	if e != 2 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = m.G0
	f = 32
	c = r - f
	m.G0 = c
	g = c + 16
	Fn29839(m, o, g)
	a = m.M
	Fn29839(m, q+-24, c)
	a = m.M
	s = Fn29840(m, g, c)
	a = m.M
	m.G0 = c + f
	if s == 0 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 1))) = b(w)
	return
a:
	return
c:
	return
b:
	x = *I(p.Add(a, u(l0)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 9, 1))) = b(d)
	h = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = h | d
	if u(d) < u(h) {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if z == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	goto a
}
func Fn39348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, f, r, g, s, h, j, t, c, w, x, k, y, z i
	var A, e, l, C, E i
	var F, G d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	f = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if u(f) < 2 {
		goto a
	}
	if f != 2 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = s + -24
	j = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	F = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	w = Fn29370(m, c+8, c)
	a = m.M
	if w == j {
		k = j
		goto d
	}
	x = Fn29440(m, g, h)
	a = m.M
	k = x
d:
	m.G0 = c + 16
	if k == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 9, 1))) = b(z)
	return
a:
	return
c:
	return
b:
	A = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9, 1))) = b(e)
	l = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = l | e
	if u(e) < u(l) {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if E == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	goto a
}
func Fn40313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, c, q, h, k, f, g, r, l, s, t, n, w i
	var x d
	var y j
	e = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l1 == e {
		goto a
	}
	Fn40326(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	k = l1 << 3
	f = k
	g = h
c:
	if f != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = h + k
a:
	t = 1
	*B(p.Add(a, v(u(c))+12)) = b(t)
	n = c + 8
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if w != 0 {
		goto e
	}
	Fn40331(m, n)
	a = m.M
e:
	m.G0 = c + 16
	return l0
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 8
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	if s != 0 {
		goto f
	}
	Fn40331(m, l)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
d:
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = x
	f = f + -8
	g = g + 8
	goto c
}
func Fn40441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, n, o, q, r, s, c, e, f, g, h i
	_ = r
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l1+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	r = Fn40754(m, l0+16, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+40)) = c
	e = base.B2i32(u(d) < 2)
	*B(p.Add(a, v(u(l0))+12)) = b(e)
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	f = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = f
	if u(d) < 2 {
		goto b
	}
	g = -24
c:
	h = j + g
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, u(l0))) = h
	return
a:
	return
b:
	g = c
	goto c
}
func Fn40480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, n, o, q, r, s, c, e, f, g, h i
	_ = r
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l1+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	r = Fn40501(m, l0+16, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+40)) = c
	e = base.B2i32(u(d) < 2)
	*B(p.Add(a, v(u(l0))+12)) = b(e)
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	f = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = f
	if u(d) < 2 {
		goto b
	}
	g = -24
c:
	h = j + g
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, u(l0))) = h
	return
a:
	return
b:
	g = c
	goto c
}
func Fn40508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, j, f, w, l, x, c, n, o, q, y, r, z, A, k i
	var g, s, C, E, h i
	var F, G, H, J d
	_, _ = y, A
	t = m.G0
	e = t - 16
	m.G0 = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	w = base.I32_div_s(j-f, i(24))
	switch w {
	case 0:
		h = 0
		goto a
	case 1:
		goto c
	default:
	}
	k = f
d:
	g = k + 24
	s = base.B2i32(g == j)
	if g == j {
		h = s
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	*I(p.Add(a, v(u(e))+8)) = k
	C = Fn40514(m, e+8, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if C != 0 {
		k = g
		goto d
	}
	h = s
a:
	m.G0 = e + 16
	return h
c:
	l = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	n = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = G
	*I(p.Add(a, v(u(c))+16)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = J
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*I(p.Add(a, v(u(c))+8)) = l
	y = Fn30696(m, f, c+40, c+16, c+8)
	a = m.M
	r = i(*B(p.Add(a, v(u(c))+12)))
	if r != 1 {
		goto b
	}
	z = Fn29294(m, f, c+40)
	a = m.M
	if z != 0 {
		goto b
	}
	A = Fn29294(m, f, c+16)
	a = m.M
b:
	m.G0 = c + 64
	h = r ^ 1
	goto a
e:
	return 0
}
func Fn40633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, j, f, w, l, x, c, n, o, q, y, r, z, A, k i
	var g, s, C, E, h i
	var F, G, H, J d
	_, _ = y, A
	t = m.G0
	e = t - 16
	m.G0 = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	w = base.I32_div_s(j-f, i(24))
	switch w {
	case 0:
		h = 0
		goto a
	case 1:
		goto c
	default:
	}
	k = f
d:
	g = k + 24
	s = base.B2i32(g == j)
	if g == j {
		h = s
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	*I(p.Add(a, v(u(e))+8)) = k
	C = Fn40514(m, e+8, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if C != 0 {
		k = g
		goto d
	}
	h = s
a:
	m.G0 = e + 16
	return h
c:
	l = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	n = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = G
	*I(p.Add(a, v(u(c))+16)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = J
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*I(p.Add(a, v(u(c))+8)) = l
	y = Fn30696(m, f, c+40, c+16, c+8)
	a = m.M
	r = i(*B(p.Add(a, v(u(c))+12)))
	if r != 1 {
		goto b
	}
	z = Fn29294(m, f, c+40)
	a = m.M
	if z != 0 {
		goto b
	}
	A = Fn29294(m, f, c+16)
	a = m.M
b:
	m.G0 = c + 64
	h = r ^ 1
	goto a
e:
	return 0
}
func Fn40761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, k, f, z, A, C, c, n, o, q, r, s, E, t, F i
	var G, l, g, w, H, K, h i
	var L, N, O, P d
	var Q, R, x j
	_, _ = E, G
	y = m.G0
	e = y - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	z = base.I32_div_s(k-f, i(24))
	switch z {
	case 0:
		h = 0
		goto a
	case 1:
		goto c
	default:
	}
	l = f
d:
	g = l + 24
	w = base.B2i32(g == k)
	if g == k {
		h = w
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	*I(p.Add(a, v(u(e))+8)) = l
	H = Fn40765(m, e+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if H != 0 {
		l = g
		goto d
	}
	h = w
a:
	m.G0 = e + 16
	return h
c:
	A = 0
	C = m.G0
	c = C - 96
	m.G0 = c
	n = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = N
	*I(p.Add(a, v(u(c))+48)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = P
	r = 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = R
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(A)
	s = c + r
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
	*J(p.Add(a, v(u(c))+8)) = x
	E = Fn40735(m, c+32, f, c+72, c+48, s)
	a = m.M
	t = Fn40736(m, s)
	a = m.M
	if t != 0 {
		goto b
	}
	F = Fn29296(m, f, c+72)
	a = m.M
	if F != 0 {
		goto b
	}
	G = Fn29296(m, f, c+48)
	a = m.M
b:
	m.G0 = c + 96
	h = base.B2i32(t != 0)
	goto a
e:
	return 0
}
func Fn40883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, k, f, z, A, C, c, n, o, q, r, s, E, t, F i
	var G, l, g, w, H, K, h i
	var L, N, O, P d
	var Q, R, x j
	_, _ = E, G
	y = m.G0
	e = y - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	z = base.I32_div_s(k-f, i(24))
	switch z {
	case 0:
		h = 0
		goto a
	case 1:
		goto c
	default:
	}
	l = f
d:
	g = l + 24
	w = base.B2i32(g == k)
	if g == k {
		h = w
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	*I(p.Add(a, v(u(e))+8)) = l
	H = Fn40765(m, e+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if H != 0 {
		l = g
		goto d
	}
	h = w
a:
	m.G0 = e + 16
	return h
c:
	A = 0
	C = m.G0
	c = C - 96
	m.G0 = c
	n = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = N
	*I(p.Add(a, v(u(c))+48)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = P
	r = 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = R
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(A)
	s = c + r
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
	*J(p.Add(a, v(u(c))+8)) = x
	E = Fn40735(m, c+32, f, c+72, c+48, s)
	a = m.M
	t = Fn40736(m, s)
	a = m.M
	if t != 0 {
		goto b
	}
	F = Fn29296(m, f, c+72)
	a = m.M
	if F != 0 {
		goto b
	}
	G = Fn29296(m, f, c+48)
	a = m.M
b:
	m.G0 = c + 96
	h = base.B2i32(t != 0)
	goto a
e:
	return 0
}
func Fn41008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, c, n, o, q, r i
	var s, t d
	var w j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn41009(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn36075(m, s, t, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn36078(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	m.G0 = b + 16
	return r
a:
	return 0
b:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn41024(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, j, o, q, e, c, a, d, k, r, s, t, l, n, f, g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = base.I32_div_s(o-j, i(80))
	e = q
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			r = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if r != 1 {
				f = c
				g = d
			} else {
				s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				l = base.B2i32(u(s) < 2) & base.B2i32(1 < u(t))
				if l != 0 {
					n = k
				} else {
					n = c
				}
				f = n
				g = d + l
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn41027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41108(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, j, o, q, e, c, a, d, k, r, s, t, l, n, f, g i
	h = 0
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = base.I32_div_s(o-j, i(80))
	e = q
	c = h
	a = j + 48
	d = h
	for {
		if e == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-24)), 0, 4)))
		if k <= c {
			f = c
			g = d
		} else {
			r = *I(p.Add(b, base.MemoryEA(m, v(u(a+-8)), 0, 4)))
			if r != 1 {
				f = c
				g = d
			} else {
				s = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
				t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				l = base.B2i32(u(s) < 2) & base.B2i32(1 < u(t))
				if l != 0 {
					n = k
				} else {
					n = c
				}
				f = n
				g = d + l
			}
		}
		e = e + -1
		c = f
		a = a + 80
		d = g
		continue
		break
	}
	return d
}
func Fn41111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, e, t, w, x, y, c, z, d, A, C, D, h, f, E, k i
	var l, n, o, q, F, r, g i
	var G, H, K, L, N, O, P j
	s = m.G0
	e = s - 80
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn30632(m, e, l0, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn30633(m, l2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = H
	k = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = L
	l = 40
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = N
	n = 48
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = O
	o = 56
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = P
	q = 64
	Fn31092(m, d+q, c+q)
	a = m.M
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 64
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + r
b:
	m.G0 = e + 80
	return
a:
	return
c:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = m.G0
	h = 16
	f = D - h
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn31816(m, f+12)
	a = m.M
	m.G0 = f + h
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn41720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn41781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, e, t, w, x, y, c, z, d, A, C, D, h, f, E, k i
	var l, n, o, q, F, r, g i
	var G, H, K, L, N, O, P j
	s = m.G0
	e = s - 80
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn30572(m, e, l0, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn30573(m, l2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = H
	k = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = L
	l = 40
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = N
	n = 48
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = O
	o = 56
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = P
	q = 64
	Fn31092(m, d+q, c+q)
	a = m.M
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 64
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + r
b:
	m.G0 = e + 80
	return
a:
	return
c:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = m.G0
	h = 16
	f = D - h
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn31816(m, f+12)
	a = m.M
	m.G0 = f + h
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn41804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, h, e, j, k, l, n, o, q, r, b, c, s, t, f i
	_, _ = g, s
	d = 4
	g = Fn41856(m, l0, l1, l2, l3, l4+d, l5+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = l5 + 28
	if l4 == l5 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	k = *I(p.Add(a, v(u(l4))+28))
	l = base.I32_div_s(j-k, i(24))
	Fn33856(m, e, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	r = *I(p.Add(a, v(u(l4))+28))
	b = r
	c = o
c:
	if b == q {
		goto d
	}
	s = Fn41856(m, l0, l1, l2, l3, b, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 24
		b = b + f
		c = c + f
		goto c
	}
a:
	return
d:
	return
}
func Fn41810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, h, e, j, k, l, n, o, q, r, b, c, s, t, f i
	_, _ = g, s
	d = 4
	g = Fn41851(m, l0, l1, l2, l3, l4+d, l5+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = l5 + 28
	if l4 == l5 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	k = *I(p.Add(a, v(u(l4))+28))
	l = base.I32_div_s(j-k, i(24))
	Fn31895(m, e, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	r = *I(p.Add(a, v(u(l4))+28))
	b = r
	c = o
c:
	if b == q {
		goto d
	}
	s = Fn41851(m, l0, l1, l2, l3, b, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 24
		b = b + f
		c = c + f
		goto c
	}
a:
	return
d:
	return
}
func Fn42071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, J, b, K, r, s, L, N, O, P, c, Q, t, w, R, S d
	var T, U, f, V, W, B, X, Y, Z, aa, C, ab, ac, e, ad, x d
	var y, ae, af, ag, ah, g, ai, z, A, aj, ak, al, am, h, an d
	var ao, k, E, ap, aq, l, F, ar, n, as, o, G, at, au, q, H i
	var av i
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ao = m.G0
	k = ao - 16
	m.G0 = k
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		if u(E) < 2146435072 {
			ap = Fn11984(m, b, k)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			s = *D(p.Add(a, u(k)))
			switch ap & 3 {
			default:
				L = Fn11985(m, s, r, 1)
				a = m.M
				c = L
			case 1:
				N = Fn11982(m, s, r)
				a = m.M
				c = N
			case 2:
				O = Fn11985(m, s, r, 1)
				a = m.M
				c = base.F64_neg(O)
			case 3:
				P = Fn11982(m, s, r)
				a = m.M
				c = base.F64_neg(P)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(E) < 1045430272 {
			c = b
		} else {
			K = Fn11985(m, b, d(0), 0)
			a = m.M
			c = K
		}
	}
	m.G0 = k + 16
	aq = m.G0
	l = aq - 16
	m.G0 = l
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(F) {
		if u(F) < 2146435072 {
			ar = Fn11984(m, b, l)
			a = m.M
			t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			w = *D(p.Add(a, u(l)))
			switch ar & 3 {
			default:
				R = Fn11982(m, w, t)
				a = m.M
				f = R
			case 1:
				S = Fn11985(m, w, t, 1)
				a = m.M
				f = base.F64_neg(S)
			case 2:
				T = Fn11982(m, w, t)
				a = m.M
				f = base.F64_neg(T)
			case 3:
				U = Fn11985(m, w, t, 1)
				a = m.M
				f = U
			}
		} else {
			f = base.F64_sub(b, b)
		}
	} else {
		if u(F) < 1044816030 {
			f = d(1)
		} else {
			Q = Fn11982(m, b, d(0))
			a = m.M
			f = Q
		}
	}
	m.G0 = l + 16
	n = l0 + 328
	V = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	W = *D(p.Add(a, u(l3)))
	B = base.F64_mul(c, c)
	X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	Y = *D(p.Add(a, v(u(n))+24))
	Z = *D(p.Add(a, v(u(n))+16))
	aa = *D(p.Add(a, v(u(n))+8))
	C = base.F64_sub(base.F64_add(I, J), base.F64_sub(base.F64_mul(V, W), base.F64_mul(base.F64_mul(c, f), base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, X), Y)), Z)), aa))))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	e = base.F64_div(base.F64_mul(f, ab), base.F64_mul(C, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, base.F64_mul(c, ac))))))
	as = m.G0
	o = as - 16
	m.G0 = o
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(G) {
		if u(G) < 2146435072 {
			at = Fn11984(m, e, o)
			a = m.M
			x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			y = *D(p.Add(a, u(o)))
			switch at & 3 {
			default:
				ae = Fn11985(m, y, x, 1)
				a = m.M
				g = ae
			case 1:
				af = Fn11982(m, y, x)
				a = m.M
				g = af
			case 2:
				ag = Fn11985(m, y, x, 1)
				a = m.M
				g = base.F64_neg(ag)
			case 3:
				ah = Fn11982(m, y, x)
				a = m.M
				g = base.F64_neg(ah)
			}
		} else {
			g = base.F64_sub(e, e)
		}
	} else {
		if u(G) < 1045430272 {
			g = e
		} else {
			ad = Fn11985(m, e, d(0), 0)
			a = m.M
			g = ad
		}
	}
	m.G0 = o + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(C, g)
	au = m.G0
	q = au - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(H) {
		if u(H) < 2146435072 {
			av = Fn11984(m, e, q)
			a = m.M
			z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			A = *D(p.Add(a, u(q)))
			switch av & 3 {
			default:
				aj = Fn11982(m, A, z)
				a = m.M
				h = aj
			case 1:
				ak = Fn11985(m, A, z, 1)
				a = m.M
				h = base.F64_neg(ak)
			case 2:
				al = Fn11982(m, A, z)
				a = m.M
				h = base.F64_neg(al)
			case 3:
				am = Fn11985(m, A, z, 1)
				a = m.M
				h = am
			}
		} else {
			h = base.F64_sub(e, e)
		}
	} else {
		if u(H) < 1044816030 {
			h = d(1)
		} else {
			ai = Fn11982(m, e, d(0))
			a = m.M
			h = ai
		}
	}
	m.G0 = q + 16
	an = *D(p.Add(a, v(u(l0))+312))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(an, base.F64_mul(C, h))
	return
}
func Fn42127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, w, x, y, z, A, r, b, B, C, h, k, E, F, G, H d
	var c, I, J, l, n, K, L, N, O, e, P, s d
	var Q, f, o, R, S, g, q, T i
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	y = *D(p.Add(a, v(u(l0))+320))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	A = *D(p.Add(a, v(u(l0))+328))
	r = base.F64_div(z, A)
	b = base.F64_sub(base.F64_add(t, base.F64_div(w, x)), base.F64_mul(base.F64_mul(y, r), r))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	B = *D(p.Add(a, v(u(l1))+24))
	Q = m.G0
	f = Q - 16
	m.G0 = f
	o = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(o) {
		if u(o) < 2146435072 {
			R = Fn11984(m, b, f)
			a = m.M
			h = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			k = *D(p.Add(a, u(f)))
			switch R & 3 {
			default:
				E = Fn11985(m, k, h, 1)
				a = m.M
				c = E
			case 1:
				F = Fn11982(m, k, h)
				a = m.M
				c = F
			case 2:
				G = Fn11985(m, k, h, 1)
				a = m.M
				c = base.F64_neg(G)
			case 3:
				H = Fn11982(m, k, h)
				a = m.M
				c = base.F64_neg(H)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(o) < 1045430272 {
			c = b
		} else {
			C = Fn11985(m, b, d(0), 0)
			a = m.M
			c = C
		}
	}
	m.G0 = f + 16
	I = *D(p.Add(a, v(u(l0))+328))
	S = m.G0
	g = S - 16
	m.G0 = g
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(q) {
		if u(q) < 2146435072 {
			T = Fn11984(m, b, g)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			n = *D(p.Add(a, u(g)))
			switch T & 3 {
			default:
				K = Fn11982(m, n, l)
				a = m.M
				e = K
			case 1:
				L = Fn11985(m, n, l, 1)
				a = m.M
				e = base.F64_neg(L)
			case 2:
				N = Fn11982(m, n, l)
				a = m.M
				e = base.F64_neg(N)
			case 3:
				O = Fn11985(m, n, l, 1)
				a = m.M
				e = O
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(q) < 1044816030 {
			e = d(1)
		} else {
			J = Fn11982(m, b, d(0))
			a = m.M
			e = J
		}
	}
	m.G0 = g + 16
	P = *D(p.Add(a, u(l2)))
	s = d(1)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(P, base.F64_mul(e, base.F64_mul(I, base.F64_div(s, base.F64_sqrt(base.F64_sub(s, base.F64_mul(c, base.F64_mul(B, c))))))))
	return
}
func Fn42153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, c, o, f, g, q, r, s, t, b, w, k, x, l, y d
	var z, e, h, A i
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_abs(n)
	z = m.G0
	e = z - 16
	m.G0 = e
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(h) {
		if u(h) < 2146435072 {
			A = Fn11984(m, c, e)
			a = m.M
			f = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			g = *D(p.Add(a, u(e)))
			switch A & 3 {
			default:
				q = Fn11985(m, g, f, 1)
				a = m.M
				b = q
			case 1:
				r = Fn11982(m, g, f)
				a = m.M
				b = r
			case 2:
				s = Fn11985(m, g, f, 1)
				a = m.M
				b = base.F64_neg(s)
			case 3:
				t = Fn11982(m, g, f)
				a = m.M
				b = base.F64_neg(t)
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(h) < 1045430272 {
			b = c
		} else {
			o = Fn11985(m, c, d(0), 0)
			a = m.M
			b = o
		}
	}
	m.G0 = e + 16
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = base.F64_sqrt(base.F64_add(base.F64_mul(b, d(-3)), d(4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(w, d(0.46065886596178063)), k)
	x = *D(p.Add(a, u(l5)))
	l = base.F64_mul(base.F64_sub(d(2), x), d(1.4472025091165353))
	*D(p.Add(a, u(l5))) = l
	y = *D(p.Add(a, u(l3)))
	if base.F64_lt(y, d(0)) == 0 {
	} else {
		*D(p.Add(a, u(l5))) = base.F64_neg(l)
	}
	return
}
func Fn42524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, Q, R, S, h, y, T, z, g, l, A i
	var U, V, W, o, X, Y, Z, B, C, E, aa, ab, n, q, ac, ad d
	var ae, af, ag, F, ah, G, b, f, c, r, e, H, I, ai, aj, K d
	var L, s, t d
	var w, x, ak, N, O j
	_ = T
	P = base.AtomicLoad32_8u(m, i(0), i(18375168))
	if P&1 != 0 {
		goto d
	}
	Q = Fn8947(m, 18375168)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if Q == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375160, 8))) = 4605249457297304856
	Fn8949(m, 18375168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
d:
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = U
	V = *D(p.Add(a, base.MemoryEA(m, 0, 18375160, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = base.F64_mul(W, d(0.8))
	w = base.I64_reinterpret_f64(o)
	h = base.I32_wrap_i64(j(v(w)>>52)) & 2047
	if 63 <= u(h+-969) {
		goto g
	}
	y = h
h:
	T = 0
	Z = *D(p.Add(a, k[14]))
	B = *D(p.Add(a, k[15]))
	C = base.F64_add(base.F64_mul(o, Z), B)
	E = base.F64_sub(C, B)
	aa = *D(p.Add(a, k[16]))
	ab = *D(p.Add(a, k[17]))
	n = base.F64_add(base.F64_mul(E, aa), base.F64_add(base.F64_mul(E, ab), o))
	q = base.F64_mul(n, n)
	ac = *D(p.Add(a, k[18]))
	ad = *D(p.Add(a, k[19]))
	ae = *D(p.Add(a, k[20]))
	af = *D(p.Add(a, k[21]))
	x = base.I64_reinterpret_f64(C)
	z = base.I32_wrap_i64(x) << 4 & 2032
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 9729496, 8)))
	F = base.F64_add(base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(n, ac), ad)), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(n, ae), af)), base.F64_add(ag, n)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(z+i(k[22]))), 0, 8)))
	N = ak + x<<45
	if y != 0 {
		goto i
	}
	ah = Fn11977(m, F, N, x)
	a = m.M
	b = ah
a:
	O = base.I64_reinterpret_f64(b)
	g = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if u(g) < 1141899264 {
		goto j
	}
	if base.F64_ne(b, b) != 0 {
		s = b
		goto c
	}
	t = base.F64_copysign(d(1.5707963267948966), b)
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(base.F64_sub(t, V), d(2.5))
	return
e:
	return
g:
	if !(969 <= u(h)) {
		b = d(1)
		goto a
	}
	if u(h) < 1033 {
		y = 0
		goto h
	}
	if w == -4503599627370496 {
		b = d(0)
		goto a
	}
	if h == 2047 {
		b = base.F64_add(o, d(1))
		goto a
	}
	if !(-1 < w) {
		X = Fn9792(m, 0)
		a = m.M
		b = X
		goto a
	}
	Y = Fn9791(m, 0)
	a = m.M
	b = Y
	goto a
i:
	G = base.F64_reinterpret_i64(N)
	b = base.F64_add(base.F64_mul(G, F), G)
	goto a
c:
	t = s
	goto f
j:
	if 1071382527 < u(g) {
		goto k
	}
	if 1044381696 <= u(g) {
		c = b
		l = -1
		goto b
	}
	s = b
	goto c
b:
	r = base.F64_mul(c, c)
	e = base.F64_mul(r, r)
	H = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	I = base.F64_mul(r, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(g) {
		goto l
	}
	t = base.F64_sub(c, base.F64_mul(c, base.F64_add(H, I)))
	goto f
k:
	f = base.F64_abs(b)
	if 1072889855 < u(g) {
		goto m
	}
	if 1072037887 < u(g) {
		goto n
	}
	c = base.F64_div(base.F64_add(base.F64_add(f, f), d(-1)), base.F64_add(f, d(2)))
	l = 0
	goto b
m:
	if 1073971199 < u(g) {
		goto o
	}
	c = base.F64_div(base.F64_add(f, d(-1.5)), base.F64_add(base.F64_mul(f, d(1.5)), d(1)))
	l = 2
	goto b
n:
	c = base.F64_div(base.F64_add(f, d(-1)), base.F64_add(f, d(1)))
	l = 1
	goto b
o:
	c = base.F64_div(d(-1), f)
	l = 3
	goto b
l:
	A = l << 3
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 9826080, 8)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 9826112, 8)))
	K = base.F64_sub(ai, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(H, I)), aj), c))
	if O < 0 {
		goto p
	}
	L = K
q:
	s = L
	goto c
p:
	L = base.F64_neg(K)
	goto q
}
func Fn42571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, c, t, w, h, e, k i
	var x j
	var l, n, y, z, o, q, f d
	r = m.G0
	b = r - 16
	m.G0 = b
	g = Fn9012(m, 320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn41958(m, g, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 4607394977673999205
		h = 8
		e = c + 296
		k = b + h
		l = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 24, 8))) = 0
		n = base.F64_add(l, l)
		y = Fn11987(m, n)
		a = m.M
		z = *D(p.Add(a, u(k)))
		o = base.F64_add(n, y)
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = o
		q = Fn11987(m, z)
		a = m.M
		f = base.F64_sqrt(base.F64_div(base.F64_mul(q, d(6.283185307179586)), o))
		*D(p.Add(a, v(u(e))+8)) = base.F64_div(f, q)
		*D(p.Add(a, u(e))) = base.F64_div(base.F64_add(f, f), d(3.141592653589793))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10943460
		m.G0 = b + 16
		return c
	}
	w = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, g, 320)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 320)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8))) = 4613957994367403772
		*J(p.Add(a, v(u(b))+304)) = 4610110389061756062
		*J(p.Add(a, v(u(b))+296)) = 4606369699211262128
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10943968
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 320)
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
func Fn42756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10962728
	Fn42757(m, l1, b+8, b+296, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10962260
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10963260
	Fn42757(m, l1, b+8, b+296, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10962892
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10963792
	Fn42757(m, l1, b+8, b+296, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10963424
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10964324
	Fn42757(m, l1, b+8, b+296, 3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10963956
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn42787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l i
	var n, o j
	_ = k
	c = m.G0
	d = Fn9012(m, 352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = Fn41958(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10964864
	Fn42757(m, l1, b+8, b+296, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 10964492
	return b
a:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 352)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	k = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn43656(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, e, j, k, c, l, n, o, q, r, d, s, t i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6204, 4))) = 0
	g = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4))) = 0
	h = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+380)), 0, 4))) = 0
	e = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6204, 4))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(e))+3380)) = k
	c = *I(p.Add(a, u(l0)))
	l = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4))) = c
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4404, 1))) = b(n)
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+380)), 0, 4))) = c + 12
	q = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = q
	r = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r+544)), 0, 4)))
	if d != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3756, 4)))
		*I(p.Add(a, v(u(l0))+12)) = s
		t = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(d))+3756)) = t
		return l0
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	return l0
}
func Fn43818(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, j i
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997772
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+28)) = 0
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c == 0 {
		goto b
	}
	Fn9058(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+44)) = 0
b:
	f = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	m.T0[d].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	return l0
d:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn44007(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, j, k, l, n, o, d, e, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto a
	}
	h = g
b:
	b = h + -4
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = 0
	*I(p.Add(a, u(b))) = j
	if c == j {
		d = b
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	d = o
c:
	if f != d {
		h = d
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, e, q-e)
	a = m.M
e:
	return l0
d:
	return 0
}
func Fn44084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52580(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 4))) = d
	*I(p.Add(c, v(u(a))+144)) = d
	*J(p.Add(c, v(u(a))+136)) = 0
	*I(p.Add(c, v(u(a))+124)) = d
	f = 1
	*B(p.Add(c, v(u(a))+120)) = b(f)
	*I(p.Add(c, v(u(a))+116)) = d
	*I(p.Add(c, v(u(a))+112)) = 11001448
	*I(p.Add(c, u(a))) = 11001408
	*I(p.Add(c, v(u(a))+156)) = a + 88
	*I(p.Add(c, v(u(a))+152)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+128)) = g & h
	return a
}
func Fn44108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52694(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 4))) = d
	*I(p.Add(c, v(u(a))+144)) = d
	*J(p.Add(c, v(u(a))+136)) = 0
	*I(p.Add(c, v(u(a))+124)) = d
	f = 1
	*B(p.Add(c, v(u(a))+120)) = b(f)
	*I(p.Add(c, v(u(a))+116)) = d
	*I(p.Add(c, v(u(a))+112)) = 11010796
	*I(p.Add(c, u(a))) = 11010748
	*I(p.Add(c, v(u(a))+156)) = a + 88
	*I(p.Add(c, v(u(a))+152)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+128)) = g & h
	return a
}
func Fn44161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h i
	d = Fn52671(m, l0+136, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = c
	*I(p.Add(a, v(u(l0))+44)) = l0 + 224
	*I(p.Add(a, v(u(l0))+40)) = l0 + 176
	*I(p.Add(a, v(u(l0))+32)) = c
	*J(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+8)) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 11001544
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11001644
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+16)) = g & h
	return l0
}
func Fn44519(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	c = l0 + -176
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if e != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147356
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	Fn9058(m, c)
	a = m.M
	return
}
func Fn44637(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = l0 + -112
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11010248
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-9)), 0, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-20)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, d, e, h, j, g i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = l1 + 4
	if f == c {
	} else {
		b = f
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
			}
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
			}
			*J(p.Add(a, u(b))) = 0
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			Fn9058(m, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			Fn9058(m, j)
			a = m.M
			Fn9018(m, b, 16)
			a = m.M
			g = *I(p.Add(a, u(l1)))
			if g != c {
				b = g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l1))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l1
	return
}
func Fn44919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, f, a, g, h, d, k, l, n, o, q, r i
	var s j
	_, _ = n, q
	e = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 44, 4)))
	h = *I(p.Add(c, v(u(l1))+40))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 4))) = l0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(e)
	if h < 0 {
		goto b
	}
	d = l1 + 44
c:
	Fn44918(m, l0, l2, d+l2<<2+-4, a+8)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	q = Fn43801(m, a+8)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 16
	return
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn43801(m, a+8)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
b:
	d = g
	goto c
}
func Fn44923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var o u
	a := m.M
	var e, q, r, k, s, f, t, w, x, g, y, d, c, z, l, h i
	var n, j, A, C i
	_, _, _ = q, w, C
	if l2 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto c
	}
	q = Fn9563(m, e+4, 0)
	a = m.M
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(r)
c:
	k = Fn44924(m, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = Fn52206(m, k+1, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	if f != 0 {
		goto d
	}
	return -1
b:
	return 0
d:
	w = Fn44925(m, l0, f, 0, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l2 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
	d = g + 4
e:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = 0
	h = c & 2147483647
	if h == 1 {
		goto f
	}
	n = c + -1
g:
	if h == 2147483647 {
		goto h
	}
	j = n
i:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(j)))
	if c != A {
		goto e
	}
	if j != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	if -1 < c {
		goto a
	}
j:
	C = Fn9368(m, d, h)
	a = m.M
a:
	return k
f:
	n = l
	goto g
h:
	j = l
	goto i
}
func Fn45076(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, j, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 4, 4)))
	switch d + -1 {
	case 0:
		goto d
	case 1, 2, 7:
		goto b
	case 3, 4, 5, 6:
		a = 1
		goto a
	case 8:
		goto e
	default:
	}
	e = d + -30
	if 11 < u(e) {
		goto c
	}
	f = 1
	if f<<(uint(e)%32)&3073 == 0 {
		goto c
	}
	a = f
a:
	return a & 1
b:
	a = 0
	goto a
c:
	if u(d+-74) < 2 {
		a = 1
		goto a
	}
	goto b
e:
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 1026, 1))))
	a = j
	goto a
d:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 524, 4)))
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(g)), 156, 1))))
	a = h & 1
	goto a
}
func Fn45118(m *base.Module) {
	a := m.M
	var g, b, h, j, l, c, n, o, q, d, r, s, t, e, u, v i
	var w, f, x, y i
	_, _, _, _, _ = h, n, r, u, x
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	if b == g {
		goto b
	}
	h = Fn45111(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	l = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18380748, 4)))
	if c == l {
		goto c
	}
	n = Fn45111(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18381548, 4)))
	if d == q {
		goto d
	}
	r = Fn45111(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 0
	e = *I(p.Add(a, k[23]))
	if e == t {
		goto e
	}
	u = Fn45111(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	w = 0
	f = *I(p.Add(a, k[24]))
	if f == w {
		goto f
	}
	x = Fn45111(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	return
a:
	return
}
func Fn45206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, D, f, E, r, F, g, s, t, h, n, G, d, H, j i
	var J, o, w, q, k, K, x, y, z, l, A, C, L i
	_, _ = E, J
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	e = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	E = base.B2i32(f < e)
	if f < e {
		goto b
	}
	r = c + 44
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if f < e {
		goto d
	}
	g = f
e:
	s = 0
	if s < g {
		goto f
	}
	t = s
g:
	h = e
	n = r
h:
	if t == h {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if G == 0 {
		h = h + 1
		n = n + 4
		goto h
	}
	if g <= h+0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = d
	*B(p.Add(a, v(u(c))+84)) = b(d)
	H = *I(p.Add(a, v(u(c))+48))
	j = *I(p.Add(a, v(u(c))+40))
	J = base.B2i32(j < d)
	if j < d {
		goto i
	}
	o = j
j:
	if o < 1 {
		goto a
	}
	w = c + 44
	q = c + 76
	k = 1
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if j < d {
		goto l
	}
	x = w
m:
	y = x + k<<2 + -4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		C = q
		goto n
	}
	l = q
o:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if A != 0 {
		l = A + 16
		goto o
	}
	*I(p.Add(a, u(l))) = z
	*I(p.Add(a, u(y))) = 0
	C = l
n:
	if k != o {
		q = C
		k = k + 1
		goto k
	}
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1864, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = L
	return 0
b:
	r = D
	goto c
d:
	g = F
	goto e
f:
	t = g
	goto g
i:
	o = H
	goto j
l:
	x = K
	goto m
}
func Fn45217(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, b, n, o, q, r i
	var s j
	_, _ = g, o
	c = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18381572))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18381572)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = Fn45105(m, 18381556)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18381568, 4)))
	base.AtomicStore32_8(m, n, b, b)
	o = Fn9255(m, 18845, b, 1024)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn8949(m, 18381572)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	return 18381556
a:
	return 0
c:
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 18381572)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn45329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, b, q, e, c, d, r, f, g, h, k i
	var s j
	l = m.G0
	if l3 == 0 {
		goto a
	}
	Fn45370(m, l0, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == l2 {
		k = e
		goto c
	}
	c = l1
	d = e
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	f = 4
	g = d + f
	h = c + f
	if h != l2 {
		c = h
		d = g
		goto d
	}
	k = g
c:
	*I(p.Add(a, v(u(l0))+4)) = k
a:
	return
b:
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, q-b)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return
}
func Fn45358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, s, c, t, k, w, x, y, z, l, e, d, n, o, f, q i
	var A, g, r, C i
	var D, E j
	h = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(h)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == h {
		goto b
	}
	Fn45373(m, l0, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = Fn45374(m, l0, l1, l2, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = w
b:
	m.G0 = c + 16
	return
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if d == n {
		g = d
		r = e
		goto e
	}
	o = n
f:
	f = o + -56
	Fn45325(m, f)
	a = m.M
	if f != d {
		o = f
		goto f
	}
	q = *I(p.Add(a, u(l)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	g = A
	r = q
e:
	*I(p.Add(a, v(u(e))+4)) = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn9018(m, g, C-g)
	a = m.M
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return
c:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = k
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn45747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, h, d, e, j, f, k, l i
	_ = j
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4)))))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4)))
		*I(p.Add(a, v(u(l0))+552)) = c + 1
		g = *I(p.Add(a, v(u(l0))+8))
		h = *I(p.Add(a, v(u(l0))+4))
		if h < 0 {
			d = g
		} else {
			d = l0 + 8
		}
		e = 536
		base.MemoryCopy(m, l1, d+c*e, e)
		j = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4))), base.Ui32(i(1))))
		f = *I(p.Add(a, v(u(l0))+552))
		k = *I(p.Add(a, v(u(l0))+544))
		if f != k {
		} else {
			*I(p.Add(a, v(u(l0))+552)) = 0
			l = *I(p.Add(a, v(u(l0))+548))
			*I(p.Add(a, v(u(l0))+548)) = l - f
		}
	}
	return base.B2i32(b != 0)
}
func Fn45769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, g, c, l, h, n, o, d, e, b, j, f, q i
	_, _ = o, q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if k != 64 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 14904, 4)))
	c = g + 1740
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l&15 != 0 {
		goto b
	}
	h = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if n == h {
		goto c
	}
b:
	o = Fn9547(m, c, 0)
	a = m.M
c:
	d = *I(p.Add(a, v(u(l1))+52))
	if d == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1492, 4)))
	b = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = e
	j = *I(p.Add(a, v(u(b))+8))
	if j != 0 {
		b = j
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b
f:
	*I(p.Add(a, v(u(e))+52)) = d
	*I(p.Add(a, v(u(b))+8)) = f
d:
	q = Fn9550(m, c)
	a = m.M
	*I(p.Add(a, v(u(l1))+52)) = 0
a:
	return
}
func Fn46349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46418(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return
a:
	return
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46374(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, c, r, d, e, b, f, s, t, w, x, g i
	var y, h j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 148, 4)))
	y = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if y != -1 {
		return 1
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 344, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d != e {
		goto b
	}
	return 0
a:
	return 0
b:
	b = d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 124, 4)))
	h = m.T0[t].(func(*base.Module, i) j)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = base.B2i32(h != -1)
	if h != -1 {
		goto d
	}
	g = b + 4
	if g != e {
		b = g
		goto c
	}
d:
	return x
}
func Fn46555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, g, d, h, e, f, q, j i
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn46575(m, b+8, l, n, l1, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == 0 {
		e = c
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if e != q {
				e = f
				continue
			}
			break
			break
		}
		j = f
	} else {
		d = g
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
		j = d
	}
	*I(p.Add(a, v(u(l0))+4)) = j
	m.G0 = b + 16
	return l0
}
func Fn46615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, c, k, q, l, e, d, f, r, D, s, E, t, w, h, g i
	var x, F, G, j, H, y, K, L, N, n, o, O, z, A i
	C = m.G0
	c = C - 16
	m.G0 = c
	k = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto d
	}
	Fn46621(m, c, l1, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = G
	*I(p.Add(a, u(g))) = j
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, j)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	N = *I(p.Add(a, u(c)))
	n = 0
	*I(p.Add(a, u(c))) = n
	o = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = n
	if o == n {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O != 1 {
		goto h
	}
	Fn46609(m, o+16)
	a = m.M
h:
	Fn9018(m, o, 44)
	a = m.M
g:
	z = N
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = c + 16
	return
c:
	e = k
	f = q
	l = e
	d = f
b:
	r = d + 16
	D = Fn46383(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		e = d
		f = s
		l = e
		d = f
		goto b
	}
	h = d
	g = d
	goto a
j:
	h = d
	g = t
	goto a
i:
	E = Fn46383(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		h = d
		g = l
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		e = t
		f = w
		l = e
		d = f
		goto b
	}
	goto j
e:
	return
}
func Fn46668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, e, n, g, c, h, d, o, q, r, f, s, t, j i
	_, _, _ = l, o, s
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	l = base.B2i32(b < 0)
	if b < 0 {
		goto c
	}
	e = b
d:
	if e == 0 {
		goto e
	}
	n = *I(p.Add(a, u(l1)))
	if b < 0 {
		goto f
	}
	g = l1
g:
	c = g
	h = e
h:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch d + -59 {
	case 0, 2:
		goto i
	case 1:
		f = d
		goto a
	default:
	}
	if d != 92 {
		f = d
		goto a
	}
i:
	o = Fn23177(m, l0, 1, 92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = i(*B(p.Add(a, u(c))))
	f = r
a:
	s = Fn23177(m, l0, 1, base.I32_extend8_s(f))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = h + -1
	if j != 0 {
		c = c + 1
		h = j
		goto h
	}
e:
	return
c:
	e = k
	goto d
f:
	g = n
	goto g
b:
	return
}
func Fn46708(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385839, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, k[25]))
		Fn9058(m, c)
		a = m.M
	}
	d = *I(p.Add(a, k[26]))
	if -1 < d {
	} else {
		e = *I(p.Add(a, k[27]))
		Fn9058(m, e)
		a = m.M
	}
	f = *I(p.Add(a, k[28]))
	if -1 < f {
	} else {
		g = *I(p.Add(a, k[29]))
		Fn9058(m, g)
		a = m.M
	}
	h = *I(p.Add(a, k[30]))
	if -1 < h {
	} else {
		j = *I(p.Add(a, k[31]))
		Fn9058(m, j)
		a = m.M
	}
	return
}
func Fn46723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, h, k, l, n, d, o, q, r, s, t, e, f, w i
	var x j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if b < 0 {
		goto b
	}
	c = b
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 81, 1))))
	Fn23175(m, l2, c*h, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l2)))
	n = i(*S(p.Add(a, v(u(l2))+11)))
	if n < 0 {
		goto d
	}
	d = l2
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23175(m, l2, r, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 8
	f = l2 + e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = w
	x = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = x
	*J(p.Add(a, u(l2))) = 0
	*I(p.Add(a, u(f))) = 0
	return
b:
	c = g
	goto c
a:
	return
d:
	d = l
	goto e
}
func Fn46828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o, q i
	var r, s j
	_, _ = k, o
	d = 0
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	*B(p.Add(a, v(u(l0))+8)) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = 2
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	*I(p.Add(a, v(u(l0))+12)) = l0 + 16
	e = Fn27221(m, l0+28, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn24152(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6228, 4))) = l2
	return l0
a:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn47142(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
c:
	return 0
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = Fn27222(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46879(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46878(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn46918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46921(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46920(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn46936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46940(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46939(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn46969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46973(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46972(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn47004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn47007(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn47006(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn47028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn47029(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn47027(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn47056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn47060(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn47059(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn48378(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var h, a, k, l, n, d, e i
	var f, g j
	h = m.G0
	a = Fn52206(m, 56, 16)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		m.ExcPending = 0
		m.G0 = h
		Fn8954(m)
		c = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			f = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
			g = -1
			*J(p.Add(c, v(u(a))+8)) = g
			n = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(n)
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8))) = g
			*J(p.Add(c, v(u(a))+40)) = f
			d = 0
			*B(p.Add(c, v(u(a))+36)) = b(d)
			*I(p.Add(c, v(u(a))+32)) = 11063268
			*I(p.Add(c, u(a))) = 11063100
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = d
		}
		if a != 0 {
			e = a + 32
		} else {
			e = 0
		}
		return e
	}
}
func Fn48767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o i
	var q j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b+4, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn48764(m, l0, b+4, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, o)
	a = m.M
c:
	m.G0 = b + 16
	return
a:
	return
b:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, l)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn48860(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, o, q, e, r i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if f != -1 {
		goto b
	}
	d = Fn48325(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91628
	if q < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = o
	goto d
}
func Fn48914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, l, n, d, o, q, r, e, f, s, g, h, t, w i
	var x, y i
	var z, A j
	_, _, _ = l, t, x
	k = m.G0
	c = 16
	b = k - c
	m.G0 = b
	l = Fn48773(m, l0+c, l2, 406314)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	d = 375309
	o = Fn17637(m, l2, d)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	r = *I(p.Add(a, u(l2)))
	if o != q+r*48 {
		goto b
	}
	h = 1
c:
	if h != 0 {
		goto d
	}
	A = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(A)
d:
	t = Fn48915(m, l1, l0+40, l2, 380867)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn48773(m, l0+52, l2, 1031909)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 16
		return 0
	}
a:
	return 0
b:
	e = 1
	f = Fn25611(m, l2, d)
	a = m.M
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if s&e == 0 {
		g = e
		goto e
	}
	z = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = z
	g = 0
e:
	h = g
	goto c
}
func Fn48964(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, o, q, e, r i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if f != -1 {
		goto b
	}
	d = Fn48375(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91574
	if q < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = o
	goto d
}
func Fn50280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _ = b, k
	b = Fn46689(m, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn49029(m, l2, l0+8, 369642, 9)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn49029(m, l2, l0+9, 369801, 10)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn48765(m, l2, l0+12, 298587, 8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn48765(m, l2, l0+16, 298596, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn48764(m, l2, l0+20, 1031895, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = j + -8
	k = Fn48911(m, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn50287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, k, l, c i
	var n, o j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11077776
	*I(p.Add(a, u(l0))) = 11077636
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))) = h(d)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = n
	b = l0 + 20
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	if e < 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	c = 28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+20))
	k = *I(p.Add(a, v(u(l1))+24))
	Fn16351(m, b, g, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
	return 0
}
func Fn50497(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, o, q, e, r i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	if f != -1 {
		goto b
	}
	d = Fn48507(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91596
	if q < 0 {
		goto c
	}
	e = c
d:
	*I(p.Add(a, u(b))) = e
	Fn52178(m, 3506, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(f == -1)
a:
	return 0
c:
	e = o
	goto d
}
func Fn51156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l2 == 4 {
		b = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(b)
		*I(p.Add(a, u(l1))) = 11101192
		return
	}
	if !(1 < u(l2)) {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
		return
	}
	switch l2 + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(g)
	*I(p.Add(a, u(l1))) = 11101192
a:
	return
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 11101200 {
		*I(p.Add(a, u(l1))) = l0
		return
	}
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, d, n, o, q, r, s i
	var t j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn41918(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn41915(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0+4, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return r
c:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706800
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = -1
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(d)))
	if d < n+d {
		goto d
	}
	Fn9016(m, f+-12)
	a = m.M
d:
	o = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, c, q, r, s, t, e, f, h, g, b, w, x, y, z i
	var A, B, k, C, l, D, E, F, G, H, n, J, K i
	var L j
	_, _ = G, J
	o = m.G0
	d = o - 48
	m.G0 = d
	c = Fn46828(m, d, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn47146(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		n = 1
		goto c
	}
	e = l0 + 340
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == h {
		l = f
		goto d
	}
	g = f
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if b == 0 {
		goto f
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, x)
	a = m.M
g:
	y = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, z)
	a = m.M
h:
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto i
	}
	B = *I(p.Add(a, u(b)))
	Fn9058(m, B)
	a = m.M
i:
	Fn9018(m, b, 44)
	a = m.M
f:
	k = g + 4
	if k != h {
		g = k
		goto e
	}
	C = *I(p.Add(a, u(e)))
	l = C
d:
	*I(p.Add(a, v(u(e))+4)) = l
	D = Fn51270(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = D
c:
	J = Fn46829(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = d + 48
	return n
b:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	G = Fn46829(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, c, l, q, n, e, d, f, r, D, s, E, t, w, h, g i
	var x, F, G, j, H, y, K, L, N, o, k, O, P, Q, z, A i
	C = m.G0
	c = C - 16
	m.G0 = c
	l = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto d
	}
	h = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto e
	}
	Fn48848(m, c, l1, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = G
	*I(p.Add(a, u(g))) = j
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto g
	}
	*I(p.Add(a, u(l1))) = y
g:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, j)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	N = *I(p.Add(a, u(c)))
	o = 0
	*I(p.Add(a, u(c))) = o
	k = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = o
	if k == o {
		goto h
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O != 1 {
		goto b
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 27, 1))))
	if -1 < P {
		goto b
	}
	Q = *I(p.Add(a, v(u(k))+16))
	Fn9058(m, Q)
	a = m.M
b:
	Fn9018(m, k, 28)
	a = m.M
h:
	z = N
	A = 1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = c + 16
	return
d:
	e = l
	f = q
	n = e
	d = f
c:
	r = d + 16
	D = Fn25398(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		e = d
		f = s
		n = e
		d = f
		goto c
	}
	h = d
	g = d
	goto a
j:
	h = d
	g = t
	goto a
i:
	E = Fn25398(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		h = d
		g = n
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		e = t
		f = w
		n = e
		d = f
		goto c
	}
	goto j
f:
	return
}
func Fn52090(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, d, n, o, q, e i
	_, _ = g, n
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if c == 0 {
		goto b
	}
	g = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = *I(p.Add(a, v(u(l0))+88))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, b+15, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = -2147483648
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d == 0 {
		goto d
	}
	n = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	e = q
c:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn52143(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, j, d, k, l, c, n, e, o, q, r i
	_, _ = l, r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		g = *I(p.Add(a, u(l0)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		return h
	}
	b = l0 + 12
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j&15 != 0 {
		goto a
	}
	d = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if k == d {
		goto b
	}
a:
	l = Fn9547(m, b, 0)
	a = m.M
b:
	c = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+8))
	if c == n {
		goto c
	}
	e = c + 1
d:
	*I(p.Add(a, v(u(l0))+4)) = e
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4)))
	r = Fn9550(m, b)
	a = m.M
	return q
c:
	e = 0
	goto d
}
func Fn52237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, c, k, y, f, z, l, A, g, C, D, E, h i
	var d, F, G, H, K, n, e, o, q, r, s, t, L, N, O, P j
	var Q, R, S j
	w = m.G0
	b = w - 144
	m.G0 = b
	x = m.G0
	c = x - 64
	m.G0 = c
	k = Fn9122(m, l0, c)
	a = m.M
	if k == 0 {
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
		F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
		*J(p.Add(a, v(u(b))+16)) = F
		G = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, v(u(b))+8)) = G
		H = *J(p.Add(a, u(c)))
		*J(p.Add(a, u(b))) = H
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = d
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, v(u(b))+48)) = K
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = f
		*I(p.Add(a, v(u(b))+84)) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = d
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
		e = 1000000000
		o = base.I64_div_u_s(n, e)
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = o
		q = *J(p.Add(a, v(u(c))+48))
		r = base.I64_div_u_s(q, e)
		*J(p.Add(a, v(u(b))+88)) = r
		s = *J(p.Add(a, v(u(c))+40))
		t = base.I64_div_u_s(s, e)
		*J(p.Add(a, v(u(b))+72)) = t
		L = s - t*e
		*U(p.Add(a, v(u(b))+80)) = u(L)
		N = q - r*e
		*U(p.Add(a, v(u(b))+96)) = u(N)
		O = n - o*e
		*U(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = u(O)
		*I(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 4))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = d
		z = i(*B(p.Add(a, v(u(c))+16)))
		l = (z + -1) & 255
		if 8 < u(l) {
			g = f
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 9708236, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = A
			g = f
		}
	} else {
		y = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(y+28)), 0, 4))) = k
		g = -1
	}
	m.G0 = c + 64
	if g != -1 {
		P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		if P != Q {
			h = 0
		} else {
			R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			h = base.B2i32(R == S)
		}
	} else {
		C = m.G1
		D = m.G4
		E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(C+496)), 0, 4))) = E
		h = 0
	}
	m.G0 = b + 144
	return h
}
func Fn52247(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(c) {
		switch c + -251 {
		case 0:
			*I(p.Add(a, u(l0))) = b + 1
			return -1
		case 1:
			*I(p.Add(a, u(l0))) = b + 3
			e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
			return e
		case 2:
			*I(p.Add(a, u(l0))) = b + 4
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
			return f | g<<16
		default:
			*I(p.Add(a, u(l0))) = b + 9
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
			return h
		}
	} else {
		*I(p.Add(a, u(l0))) = b + 1
		d = i(*B(p.Add(a, u(b))))
		return d
	}
}
func Fn52353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, d, w, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18401004, 4)))
	if x != 0 {
		goto e
	}
	y = 18401004
	s = y
	t = y
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = s
	return t
e:
	d = x
	e = 18401004
	b = d
	w = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l1
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = F
		e = b
		b = d
		w = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l1)))
	q = i(*S(p.Add(a, v(u(l1))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l1
w:
	ab = *I(p.Add(a, v(u(l1))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = w
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = P
		e = O
		b = d
		w = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn52362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, d, w, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18401016, 4)))
	if x != 0 {
		goto e
	}
	y = 18401016
	s = y
	t = y
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = s
	return t
e:
	d = x
	e = 18401016
	b = d
	w = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l1
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = F
		e = b
		b = d
		w = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l1)))
	q = i(*S(p.Add(a, v(u(l1))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l1
w:
	ab = *I(p.Add(a, v(u(l1))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = w
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = P
		e = O
		b = d
		w = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn52366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, d, g, q, e, h, a, r, j, c, k, l, n, o i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		a = l1
		goto a
	}
	d = l1
	g = f
b:
	q = Fn9471(m, g, l0)
	b = m.M
	if q == 0 {
		a = d
		goto a
	}
	e = d + 4
	h = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h != 0 {
		d = e
		g = h
		goto b
	}
	a = e
a:
	r = base.B2i32(u(l1+l2<<2+-4) <= u(a))
	if u(l1+l2<<2+-4) <= u(a) {
		goto c
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if j != 0 {
		goto d
	}
	o = a
e:
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 0, 4))) = l0
c:
	return r
d:
	c = a
	k = j
f:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	l = c + 4
	n = *I(p.Add(b, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if n != 0 {
		c = l
		k = n
		goto f
	}
	o = l
	goto e
}
func Fn52817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, d, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = Fn52812(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn52818(m, b, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if b == g {
		goto b
	}
	Fn58090(m, d, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4))) = l1
	Fn52819(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	return
a:
	return
c:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(r)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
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
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52852(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, j, k, l i
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18403096, 4)))
	if c == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, 20, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		m.G0 = b + 16
		return base.B2i32(j != 1)
	}
	Fn58989(m, 84122, 518332, 4537)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 207055, 518332, 4535)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn53058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, d, c, h, j, k, l, n, o, q, e, r, s i
	_ = o
	f = Fn52798(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
b:
	*I(p.Add(a, u(d))) = l1
	return
a:
	return
c:
	if c == 0 {
		goto b
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if h != 0 {
		goto d
	}
	Fn58885(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4)))
	if k != 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4)))
	if l == 0 {
		goto f
	}
e:
	Fn58883(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	o = Fn58780(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *I(p.Add(a, u(d)))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))) = b(r)
	Fn58885(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn53151(m *base.Module) {
	a := m.M
	var e, c, f, g, h, j, l, d i
	Fn54875(m, 18408256)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18408300, 4))) = c
	*B(p.Add(a, k[32])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 18408303, 4))) = c
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408362, 1))))
	if f != 1 {
		goto b
	}
	g = *I(p.Add(a, k[33]))
	Fn53412(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn54876(m, 18408312)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn54875(m, 18408312)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		*I(p.Add(a, k[34])) = d
		*B(p.Add(a, k[35])) = b(d)
		*I(p.Add(a, k[36])) = d
		return
	}
a:
	return
}
func Fn53424(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j i
	_ = f
	d = m.G0
	b = d - 176
	m.G0 = b
	if u(l0) < 4243767280 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = Fn53425(m, b+16, 1, 12110, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 3956
	*I(p.Add(a, v(u(c))+152)) = 512239
	*I(p.Add(a, u(c))) = 11200404
	f = Fn59017(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	Fn53426(m, h, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
}
func Fn53485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, d, g, c, h, j, k, l, n i
	_ = j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 73, 1))))
	if e == 1 {
		Fn58989(m, 751976, 512239, 7454)
		a = m.M
		n = m.ExcPending
		if n != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 1))))
		if f != 0 {
		} else {
			d = 0
			*I(p.Add(a, v(u(l1))+200)) = d
			g = 1
			*B(p.Add(a, v(u(l1))+208)) = b(g)
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
			*I(p.Add(a, v(u(l1))+204)) = c
			if c == d {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = l1
			}
			*I(p.Add(a, v(u(l0))+68)) = l1
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
			if h != 0 {
			} else {
				*I(p.Add(a, v(u(l0))+72)) = l1
			}
			j = 76
			k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4)))))
			l = k + 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(l))
		}
		return
	}
}
func Fn53603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, n, c, o, e, q, r, s, t, f, g, h, k, l, w i
	var x, y j
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == d {
		goto b
	}
	Fn53605(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = Fn53606(m, l0, l1, l2, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = q
b:
	m.G0 = c + 16
	return
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 0 {
		goto d
	}
	Fn53610(m, g, h)
	a = m.M
	k = *I(p.Add(a, u(f)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn9018(m, l, w-l)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
c:
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn53882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, j, e, f, k, c, l, n, o, d, q i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	h = base.B2i32(b == g)
	if b == 47 {
		d = h
		goto a
	}
	if b != g {
		d = h
		goto a
	}
	j = 1
	e = l0 + j
	f = l1 + j
	k = b
b:
	if k&255 == 0 {
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = base.B2i32(c == l)
	if c == 47 {
		d = n
		goto a
	}
	o = 1
	if c == l {
		e = e + o
		f = f + o
		k = c
		goto b
	}
	d = n
a:
	return d
c:
	Fn58989(m, 1070850, 505635, 276)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn53888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c u
	var d, e, f, g, a, h, j, b, k i
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(0), 4)))))
	if d == 2 {
		goto a
	}
	e = 0
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(e), base.Ui32(i(1))))
	if f != 0 {
		goto c
	}
	m.T0[l1].(func(*base.Module, i))(m, l2)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	a = 1
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(a), base.Ui32(i(2))))
	if h == a {
		goto a
	}
	Fn58989(m, 473992, 340555, 99)
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(0), 4)))))
	if b != 1 {
		goto d
	}
	goto c
b:
	return
d:
	if b == 2 {
		goto a
	}
	Fn58989(m, 0, 340555, 116)
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53992(m *base.Module, l0 int32) int32 {
	var b, c, a, d, e, f, g i
	if 255 < u(l0) {
		goto a
	}
	b = 1
	c = l0 & b
	a = i(u(l0)>>(uint(b)%32)) & 15
	d = l0 & 192
	if l0&32 == 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	if d == 192 {
		goto a
	}
	if 5 < u(a) {
		goto a
	}
	if a != 0 {
		goto c
	}
	e = 1003882
d:
	return e
a:
	Fn58989(m, 1419036, 500725, 444)
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d == 192 {
		goto a
	}
	if a != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	f = 779679
g:
	return f
c:
	e = 979562
	goto d
f:
	f = 788322
	goto g
e:
	return 0
}
func Fn54048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.M
	var d, f, a, g, h, k, l i
	var e j
	_ = k
	d = 0
	f = m.G0
	a = f - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = d
	*J(p.Add(c, v(u(a))+36)) = 0
	*I(p.Add(c, v(u(a))+20)) = d
	*B(p.Add(c, v(u(a))+16)) = b(d)
	*J(p.Add(c, v(u(a))+8)) = 2207613190656
	g = Fn57613(m, a+8, 1428915, l0, l1, l3, l2)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		c = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = base.I64_extend_i32_u(l2)
		if 0 <= e|l3 {
			k = Fn9116(m, l0, l3, e, 4)
			c = m.M
		} else {
		}
		m.G0 = a + 48
		return g
	}
}
func Fn54107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, b, r, Q, R, S, T, s, e, t, w, U, V, c, x, y i
	var z, f, g, A, B, h, W, C, X, D, k, E, F, Y, Z, d i
	var G, H, K, l, n, L, N, o, aa, O, ab i
	var q, ac j
	_, _ = X, ab
	P = m.G0
	b = P - 32
	m.G0 = b
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = q
	r = Fn54109(m, l0, l1, l2, l3, l4, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if R == 0 {
		goto b
	}
	Fn54110(m, b, 0, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	D = *I(p.Add(a, v(u(b))+8))
	k = *I(p.Add(a, v(u(b))+4))
	E = (D - k) >> 2
	if u(E) < 3 {
		l = D
		n = k
		L = E
		goto e
	}
	F = k
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(b))+4))
	d = Z + 4
	*I(p.Add(a, v(u(b))+4)) = d
	G = *I(p.Add(a, v(u(b))+8))
	H = 2
	K = (G - d) >> (uint(H) % 32)
	if u(H) < u(K) {
		F = d
		goto f
	}
	l = G
	n = d
	L = K
e:
	switch L + -1 {
	case 0:
		N = 512
		goto c
	case 1:
		goto g
	default:
	}
h:
	if n == l {
		goto i
	}
	o = n
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
	O = o + 4
	if O != l {
		o = O
		goto j
	}
i:
	ab = Fn52881(m, b)
	a = m.M
	m.G0 = b + 32
	return r
a:
	T = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	s = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	t = (s - e) >> 2
	if u(t) < 3 {
		f = s
		g = e
		A = t
		goto k
	}
	w = e
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, U)
	a = m.M
	V = *I(p.Add(a, v(u(b))+4))
	c = V + 4
	*I(p.Add(a, v(u(b))+4)) = c
	x = *I(p.Add(a, v(u(b))+8))
	y = 2
	z = (x - c) >> (uint(y) % 32)
	if u(y) < u(z) {
		w = c
		goto l
	}
	f = x
	g = c
	A = z
k:
	switch A + -1 {
	case 0:
		B = 512
		goto d
	case 1:
		goto m
	default:
	}
n:
	if g == f {
		goto o
	}
	h = g
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, W)
	a = m.M
	C = h + 4
	if C != f {
		h = C
		goto p
	}
o:
	X = Fn52881(m, b)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return 0
d:
	*I(p.Add(a, v(u(b))+16)) = B
	goto n
m:
	B = 1024
	goto d
c:
	*I(p.Add(a, v(u(b))+16)) = N
	goto h
g:
	N = 1024
	goto c
}
func Fn54108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, b, r, Q, R, S, T, s, e, t, w, U, V, c, x, y i
	var z, f, g, A, B, h, W, C, X, D, k, E, F, Y, Z, d i
	var G, H, K, l, n, L, N, o, aa, O, ab i
	var q, ac j
	_, _ = X, ab
	P = m.G0
	b = P - 32
	m.G0 = b
	q = 0
	*J(p.Add(a, base.MemoryEA32(m, u(b+16), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA32(m, u(b+8), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA32(m, u(b), 0, 8))) = q
	r = Fn54111(m, l0, l1, l2, l3, l4, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA32(m, u(b), 20, 24)))
	if R == 0 {
		goto b
	}
	Fn54110(m, b, 0, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 20, 24))) = 0
	D = *I(p.Add(a, v(u(b))+8))
	k = *I(p.Add(a, v(u(b))+4))
	E = (D - k) >> 2
	if u(E) < 3 {
		l = D
		n = k
		L = E
		goto e
	}
	F = k
f:
	Y = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(b))+4))
	d = Z + 4
	*I(p.Add(a, v(u(b))+4)) = d
	G = *I(p.Add(a, v(u(b))+8))
	H = 2
	K = (G - d) >> (uint(H) % 32)
	if u(H) < u(K) {
		F = d
		goto f
	}
	l = G
	n = d
	L = K
e:
	switch L + -1 {
	case 0:
		N = 512
		goto c
	case 1:
		goto g
	default:
	}
h:
	if n == l {
		goto i
	}
	o = n
j:
	aa = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	Fn9058(m, aa)
	a = m.M
	O = o + 4
	if O != l {
		o = O
		goto j
	}
i:
	ab = Fn52881(m, b)
	a = m.M
	m.G0 = b + 32
	return r
a:
	T = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 20, 24))) = 0
	s = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	t = (s - e) >> 2
	if u(t) < 3 {
		f = s
		g = e
		A = t
		goto k
	}
	w = e
l:
	U = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	Fn9058(m, U)
	a = m.M
	V = *I(p.Add(a, v(u(b))+4))
	c = V + 4
	*I(p.Add(a, v(u(b))+4)) = c
	x = *I(p.Add(a, v(u(b))+8))
	y = 2
	z = (x - c) >> (uint(y) % 32)
	if u(y) < u(z) {
		w = c
		goto l
	}
	f = x
	g = c
	A = z
k:
	switch A + -1 {
	case 0:
		B = 512
		goto d
	case 1:
		goto m
	default:
	}
n:
	if g == f {
		goto o
	}
	h = g
p:
	W = *I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4)))
	Fn9058(m, W)
	a = m.M
	C = h + 4
	if C != f {
		h = C
		goto p
	}
o:
	X = Fn52881(m, b)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return 0
d:
	*I(p.Add(a, v(u(b))+16)) = B
	goto n
m:
	B = 1024
	goto d
c:
	*I(p.Add(a, v(u(b))+16)) = N
	goto h
g:
	N = 1024
	goto c
}
func Fn54165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46422(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return
a:
	return
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn54185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, l, g, n, o, h, q, c, j, k, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if d == b {
		goto a
	}
	e = (d-b)<<8 + -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, v(u(l0))+16))
	g = f + l
	if e != g {
		c = g
		j = b
		k = f
		goto c
	}
	Fn54186(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, v(u(l0))+4))
	c = o + h
	j = q
	k = h
c:
	*I(p.Add(a, v(u(l0))+20)) = k + 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(u(c)>>8)&16777212)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+c&1023<<2)), 0, 4))) = s
	return
a:
	e = 0
	goto b
d:
	return
}
func Fn54250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, g, D, E, l, d, b, n, o, F, av, G, H, J, q, K i
	var L, N, O, P, Q, R, aw, T, U, ax, V, W, X, r, Y, Z i
	var aa, ab, ac, ad, ay, az, aA, aB, e, c, f, s, h, ae, af, aC i
	var ag, ah, ai, aj, t, ak, al, am, an, aD, ao, w, x, ap, aE, aF i
	var aG, y, z, j, aq, A, aH, ar, aI, as, at, aJ, C i
	au = m.G0
	g = au - 16
	m.G0 = g
	D = 11153888
	E = i(*S(p.Add(a, base.MemoryEA(m, 11153888, 0, 1))))
	l = E & 255
	if l != 0 {
		goto g
	}
	c = l1
a:
	if c == 0 {
		C = 50
		goto c
	}
	f = c + 16
d:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	h = f + 1
	ae = s & 255
	if ae == 32 {
		f = h
		goto d
	}
	if 4294967290 < u(s+-14) {
		f = h
		goto d
	}
	switch ae + -43 {
	case 0:
		af = 1
		goto e
	default:
	case 2:
		goto h
	}
	ag = s
	ah = f + 0
	ai = 1
i:
	aj = ag + -48
	if 9 < u(aj) {
		w = 0
		goto j
	}
	t = ah + 1
	ak = aj
	al = 0
k:
	am = 10
	an = al*am - ak
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ao = aD + -48
	if u(ao) < u(am) {
		t = t + 1
		ak = ao
		al = an
		goto k
	}
	w = an
j:
	if ai != 0 {
		goto l
	}
	x = w
m:
	ap = -51
	if u(ap) < u(x+ap) {
		C = x
		goto c
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	y = 1618
	z = aE
	j = -40
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[37]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[38]))), 0, 4)))
	if y < A {
		goto f
	}
	if aq+A <= y {
		goto f
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	ar = 2
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+(y-A)<<(uint(ar)%32)+z<<(uint(ar)%32))), 0, 4)))
	at = aI
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 963554
	Fn25222(m, l0, 1, 1618, at, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto p
	}
	C = 50
c:
	m.G0 = g + 16
	return C
g:
	d = 0
	b = Fn9469(m, l1, E)
	a = m.M
	if b == d {
		e = d
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, 11153888, 1, 1))))
	if n != 0 {
		goto q
	}
	c = b
	goto a
b:
	c = e
	goto a
q:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if o == 0 {
		e = d
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, 11153888, 2, 1))))
	if F != 0 {
		goto r
	}
	av = i(*B(p.Add(a, u(b))))
	G = 8
	H = av<<(uint(G)%32) | o
	J = l<<(uint(G)%32) | n
	if H != J {
		goto s
	}
	c = b
	goto a
r:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if R == 0 {
		e = d
		goto b
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, 11153888, 3, 1))))
	if aw != 0 {
		goto t
	}
	T = 8
	U = 16
	ax = i(*B(p.Add(a, u(b))))
	V = 24
	W = R<<(uint(T)%32) | o<<(uint(U)%32) | ax<<(uint(V)%32)
	X = n<<(uint(U)%32) | l<<(uint(V)%32) | F<<(uint(T)%32)
	if W != X {
		goto u
	}
	c = b
	goto a
s:
	q = b
	K = H
v:
	L = q + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+2)), 0, 1))))
	O = N & 255
	if O == 0 {
		goto w
	}
	P = K<<8&65280 | O
	if P != J {
		q = L
		K = P
		goto v
	}
w:
	if N&255 != 0 {
		goto x
	}
	Q = 0
y:
	c = Q
	goto a
x:
	Q = L
	goto y
t:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if ay == 0 {
		e = d
		goto b
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, 11153888, 4, 1))))
	if az != 0 {
		goto z
	}
	aA = Fn9490(m, b, D)
	a = m.M
	c = aA
	goto a
u:
	r = b
	Y = W
A:
	Z = r + 1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+3)), 0, 1))))
	ab = aa & 255
	if ab == 0 {
		goto B
	}
	ac = (Y | ab) << 8
	if ac != X {
		r = Z
		Y = ac
		goto A
	}
B:
	if aa&255 != 0 {
		goto C
	}
	ad = 0
D:
	c = ad
	goto a
C:
	ad = Z
	goto D
z:
	aB = Fn9491(m, b, D)
	a = m.M
	e = aB
	goto b
e:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	ag = aC
	ah = h
	ai = af
	goto i
h:
	af = 0
	goto e
l:
	x = 0 - w
	goto m
E:
	at = 433701
	goto o
f:
	as = j + 4
	if as != 0 {
		z = aq + z
		j = as
		goto n
	}
	goto E
p:
	return 0
}
func Fn54319(m *base.Module, l0 int32) {
	a := m.M
	var w, x, y, z, g, A, d, C, k, l, h, b, j, c, n, o i
	var q, r, e, f, s, t, D, E, F, G, H, J i
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if w&128 == 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+32))
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	z = *I(p.Add(a, v(u(l0))+36))
	g = Fn53429(m, y, z, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514985, 1))))
	if C != 1 {
		goto d
	}
	k = 11154512
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l != 0 {
		goto e
	}
	s = k
	t = 0
f:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t-D == 0 {
		goto g
	}
d:
	E = *I(p.Add(a, v(u(l0))+16))
	F = Fn9478(m, d)
	a = m.M
	G = Fn59051(m, E, d, F+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = G
g:
	Fn53430(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	return
b:
	return
e:
	h = d + 1
	b = k
	j = 13
	c = l
h:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c&255 != n {
		e = b
		f = c
		goto c
	}
	if n == 0 {
		e = b
		f = c
		goto c
	}
	if j == 0 {
		e = b
		f = c
		goto c
	}
	o = 1
	q = b + o
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != 0 {
		h = h + o
		b = q
		j = j + -1
		c = r
		goto h
	}
	e = q
	f = 0
c:
	s = e
	t = f & 255
	goto f
}
func Fn54388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, c, d, e, f, q, r, g, h, j, k, s, t i
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u((l-n)&l0)), 42, 1))))
	if -1 < o {
		goto c
	}
	c = l0 + -5
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = d & 208
	if l2 != 0 {
		goto d
	}
	f = e
e:
	q = f | d&15
	*B(p.Add(a, u(c))) = b(q)
	if l1 == 0 {
		goto a
	}
	Fn57768(m, l1, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	Fn54387(m, l0, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
c:
	g = l0 + -6
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	j = h & 208
	if l2 != 0 {
		goto f
	}
	k = j
g:
	s = k | h&15
	*B(p.Add(a, u(g))) = b(s)
	goto a
d:
	f = e | 32
	goto e
b:
	return
f:
	k = j | 32
	goto g
}
func Fn54482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, c, l, e, n, d, o, f, q, g, r, s, h, t, w i
	_ = l
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u((j-k)&l1)), 42, 1))))
	l = base.B2i32(-1 < c)
	if -1 < c {
		e = -6
	} else {
		e = -5
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	d = n & -32
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if o != 0 {
		if -1 < c {
			h = l1 + -6
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			w = t&15 | d
			*B(p.Add(a, u(h))) = b(w)
			return
		}
		g = l1 + -5
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		s = r&15 | d
		*B(p.Add(a, u(g))) = b(s)
		return
	}
	if c < 0 {
		f = -5
	} else {
		f = -6
	}
	Fn57541(m, l1+f, d&255, 1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	return
}
func Fn54943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, l, g, c, n, h, k i
	var d j
	e = l1 * 48
	f = Fn9055(m, e+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
	if e == 0 {
	} else {
		g = 0
		for {
			c = f + g
			n = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(n)
			d = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
			h = 48
			*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d
			k = g + h
			if u(k) < u(e) {
				g = k
				continue
			}
			break
			break
		}
	}
	return f + 16
}
func Fn54992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, b, d, e, q, f, g, h, j, r, k, l i
	if l1 == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		b = (n-o)>>5 + l1
		if b < 1 {
			f = 127
			g = f - b
			h = 5
			j = c - i(u(g)>>(uint(h)%32))&134217724
			r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			k = r + (g^-1)&f<<(uint(h)%32)
			l = j
		} else {
			d = 5
			e = c + i(u(b)>>(uint(d)%32))&134217724
			q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			k = q + b&127<<(uint(d)%32)
			l = e
		}
		*I(p.Add(a, v(u(l0))+4)) = k
		*I(p.Add(a, u(l0))) = l
	}
	return l0
}
func Fn55075(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var e, a, c, d, f, g, h, j i
	_, _ = f, h
	e = m.G0
	a = e - 48
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		goto a
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = d
	*I(p.Add(b, v(u(a))+20)) = 47
	*I(p.Add(b, v(u(a))+16)) = c
	f = Fn9423(m, l2, l3, 45590, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	return
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
	h = Fn9423(m, l2, l3, 202486, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
b:
	return
}
func Fn55319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, d, g, h, j, k, l, e, n, w, o, x, q, y, r i
	var s, f, b, z i
	t = base.I32_div_s(l2+-2, i(2))
	c = l0
	d = 0
a:
	g = 1
	h = d << (uint(g) % 32)
	j = h | g
	k = 2
	l = c + d<<(uint(k)%32)
	e = l + 4
	n = h + k
	if n < l2 {
		goto b
	}
	f = j
	b = e
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = z
	if f <= t {
		c = b
		d = f
		goto a
	}
	return b
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = l + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = Fn55310(m, l1, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if q != 0 {
		goto e
	}
	r = j
f:
	if q != 0 {
		goto g
	}
	s = e
h:
	f = r
	b = s
	goto c
d:
	return 0
e:
	r = n
	goto f
g:
	s = o
	goto h
}
func Fn55394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, h, k, f, l, n, o, q, c, g, r, s i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if d == b {
		goto a
	}
	e = (d-b)<<7 + -1
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = h + k
	if e != f {
		c = f
		g = b
		goto c
	}
	Fn55406(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, v(u(l0))+4))
	c = n + o
	g = q
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(c)>>7)&33554428)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+c&511<<3)), 0, 8))) = t
	s = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = s + 1
	return
a:
	e = 0
	goto b
d:
	return
}
func Fn55459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, b, j, k, l, c, f, n, d, o, q, e i
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = l0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	Fn55521(m, b, l2, l3, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j+l<<2)), 0, 4)))
	f = Fn55460(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	d = Fn55709(m, c, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto b
	}
	Fn55461(m, c+180, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 48
	return e
a:
	return 0
}
func Fn55541(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, l, n, o, q, r, c, b, s, t i
	d = m.G0
	Fn53150(m, l0+180)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	j = *I(p.Add(a, u(l0)))
	Fn55544(m, g, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6951, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+v(k[39])))
	r = *I(p.Add(a, v(u(l0))+v(k[40])))
	Fn9018(m, q, r&2147483647)
	a = m.M
c:
	c = l0 + 224
	b = *I(p.Add(a, v(u(l0))+228))
	if b == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn44265(m, c, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn44265(m, c, t)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn55556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, d, l, n, c i
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6724, 4)))
	if f != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 48
	return c
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6748, 4)))
	if g != 0 {
		c = 1
		goto a
	}
	if l1 == 0 {
		h = *I(p.Add(a, v(u(l0))+v(k[41])))
		c = base.B2i32(h == 1)
		goto a
	}
	Fn55521(m, b, l1, l2, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = *I(p.Add(a, v(u(l0))+v(k[41])))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6752, 1))))
		c = base.B2i32(d != l) | base.B2i32(d == 2)&(n^1)
		goto a
	}
	return 0
}
func Fn55658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, j, k, l, n, o i
	e = m.G0
	c = e - 144
	m.G0 = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 49, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 128
	Fn55524(m, l1, c+12, c+8, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	h = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+20)) = h
	j = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l0))+16)) = j
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, d, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 144
		return n
	}
a:
	return 0
}
func Fn55748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, n, g, o, q, h, r, c, k, l, s i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if d == b {
		goto a
	}
	e = (d-b)<<7 + -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, v(u(l0))+16))
	g = f + n
	if e != g {
		c = g
		k = b
		l = f
		goto c
	}
	Fn55200(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, v(u(l0))+4))
	c = q + h
	k = r
	l = h
c:
	*I(p.Add(a, v(u(l0))+20)) = l + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(c)>>7)&33554428)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+c&511<<3)), 0, 8))) = t
	return
a:
	e = 0
	goto b
d:
	return
}
func Fn55788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, c, n, g, d, o, q, r, h, k, s, t i
	var l j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		h = e
		goto a
	}
	f = 0
	c = Fn59055(m, f, 321, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	g = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	d = c + 24
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	*I(p.Add(a, u(g))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	r = q + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(r))
c:
	*I(p.Add(a, v(u(l0))+24)) = c
	h = c
a:
	k = Fn59051(m, h, l1, l2+1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, u(l0))) = k
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(k+l2)), 0, 1))) = b(t)
		return
	}
b:
	return
}
func Fn55789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, c, n, g, d, o, q, r, h, k, s, t i
	var l j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		h = e
		goto a
	}
	f = 0
	c = Fn59055(m, f, 321, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	g = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	d = c + 24
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	*I(p.Add(a, u(g))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	r = q + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(r))
c:
	*I(p.Add(a, v(u(l0))+24)) = c
	h = c
a:
	k = Fn59051(m, h, l1, l2+1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, v(u(l0))+4)) = k
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(k+l2)), 0, 1))) = b(t)
		return
	}
b:
	return
}
func Fn55807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, g, c, h, j, k, l, n i
	var o, q f
	_ = k
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn59005(m, l1, b+8, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *F(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	q = *F(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*F(p.Add(a, v(u(c))+24)) = base.F32_add(o, q)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if h == 0 {
		goto b
	}
	Fn58989(m, 203745, 513946, 3298)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
c:
	k = Fn59001(m, l1, b+8, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		*I(p.Add(a, v(u(l0))+96)) = n + 44
		goto b
	}
a:
	return
}
func Fn55853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d <= 0 {
		goto c
	}
	b = 2
a:
	c = Fn9060(m, 1, 56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = b
	Fn55834(m, l1, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return c
c:
	if !(0 <= d) {
		b = 1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if !(e <= 0) {
		b = 4
		goto a
	}
	if !(0 <= e) {
		b = 5
		goto a
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if !(1 <= f) {
		return 0
	}
	b = 3
	goto a
b:
	return 0
}
func Fn55972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, e, j, c, k, l, n, o, q, r, d i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn53331(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 10 {
		d = 11
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	c = Fn54112(m, base.I64_extend_i32_u(l0)|-4294967296, j, b+12, e, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 31
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	n = Fn55919(m, l2, c, l, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4))) = r
	d = n
	goto b
}
func Fn56187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q i
	var r, s j
	_, _ = l, o
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	base.MemoryFill(m, b+4, i(0), i(40))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = e
	*I(p.Add(a, v(u(c))+184)) = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn54177(m, c, r, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = Fn46843(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 48
	return g
b:
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = Fn46843(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn56374(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, e, k, l, n, f, o, q, r i
	var s j
	g = m.G0
	b = l0 + 12
	Fn8039(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == d {
		goto b
	}
	e = c
c:
	Fn56372(m, l0+92, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	f = e + 4
	if f != d {
		e = f
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = o
b:
	Fn8040(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn8005(m, l0+36)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return base.B2i32(c != d)
	}
a:
	return 0
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn8040(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn56568(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, c, f, g, h, j, k, l, n i
	_, _ = g, l
	d = m.G0
	a = d - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = e & 240
	if c == 32 {
		goto b
	}
	if c != 16 {
		goto c
	}
	Fn58667(m, a, l0, -1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn58677(m, a, l2, 126)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	m.G0 = a + 48
	return
b:
	Fn58667(m, a, l0, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn58677(m, a, l2, 126)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
c:
	Fn58989(m, 0, 506972, 400)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, j, l, e, n, o i
	_, _ = j, n
	f = m.G0
	b = f - 16
	m.G0 = b
	c = 0
b:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+c, i(0), 4)))))
	if c == 8 {
		goto c
	}
	d = 1553880
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, v(u(b))+4)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[42]))), 0, 4)))
	*I(p.Add(a, u(b))) = h
	j = Fn9386(m, l1, 172600, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c + 4
	if e != 12 {
		c = e
		goto b
	}
	n = Fn9415(m, 10, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = b + 16
	return
c:
	d = 9359917
	goto d
a:
	return
}
func Fn56660(m *base.Module, l0 int32) {
	a := m.M
	var h, e, b, c, d, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b = 24
	c = 65280
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e<<(uint(b)%32) | e&c<<(uint(d)%32) | (i(u(e)>>(uint(d)%32))&c | i(u(e)>>(uint(b)%32)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f<<(uint(b)%32) | f&c<<(uint(d)%32) | (i(u(f)>>(uint(d)%32))&c | i(u(f)>>(uint(b)%32)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g<<(uint(b)%32) | g&c<<(uint(d)%32) | (i(u(g)>>(uint(d)%32))&c | i(u(g)>>(uint(b)%32)))
	return
}
func Fn56778(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, e, g, h, k, l, d, n, o i
	var q j
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	h = *I(p.Add(a, v(u(e))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 87
	*I(p.Add(a, v(u(b))+24)) = 506663
	q = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = q
	d = 8
	n = Fn53750(m, b+16, g+d, 2, c, c, b+d, l0+d, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	m.G0 = b + 32
	return n
}
func Fn56863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, k i
	var e, l, n j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))))
	g = Fn56934(m, c+98376, l*1048577+n^1653893711)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = c + g&511*96 + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = e
	Fn52839(m, d, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn57049(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = d, f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 11176476
	*I(p.Add(a, u(l0))) = 11176456
	*I(p.Add(a, v(u(l0))+4)) = 11176664
	b = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < b {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+36))
	Fn9058(m, c)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	d = Fn8423(m, l0+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn8075(m, l0+56)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 140)
		a = m.M
		return
	}
b:
	return
}
func Fn57067(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, l, f, n, d, o, q, r, e, s, t, w i
	var x i
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(112), 4))), u(g))
	j = *I(p.Add(a, u(l0)))
	c = Fn57881(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(116), 4))), u(f))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = n & -257
	if c == f {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if d == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if q != c {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+44))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 1))))
	if s != 1 {
		goto c
	}
	t = 0
	*B(p.Add(a, v(u(e))+124)) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 296, 4))) = 17
c:
	w = *I(p.Add(a, v(u(d))+32))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn57207(m *base.Module, l0 int32, l1 int64) {
	var c, e, b, a, f, g, h j
	var k i
	c = l1
	e = base.I64_trunc_sat_f64_u(base.F64_floor(base.F64_mul(base.F64_convert_i64_u(c), d(0.95))))
	if 1023 < v(e) {
		atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(8), 8))), v(c))
		b = -512
		a = e & b
		atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(0), 8))), v(a))
		f = base.I64_trunc_sat_f64_u(base.F64_floor(base.F64_mul(base.F64_convert_i64_u(a), d(0.9375)))) & b
		atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(24), 8))), v(f))
		g = (a - j(v(a)>>3)) & b
		atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(16), 8))), v(g))
		h = (a - j(v(a)>>5)) & b
		atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(32), 8))), v(h))
		return
	}
	Fn58989(m, 13272, 502953, 479)
	k = m.ExcPending
	if k != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, k i
	var l, d, c, e j
	_ = g
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn57140(m, l1, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(2856), 8)))))
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(576), 8)))))
	if v(d) <= v(c) {
		goto b
	}
	Fn58989(m, 259329, 507661, 626)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c - d
	e = -512
	*J(p.Add(a, u(l0))) = (c+511)&e - l&e
	m.G0 = b + 16
	return
}
func Fn57293(m *base.Module, l0 int64, l1 int64) {
	var a, b, c, d i
	if v(l0) <= 2047 {
		goto b
	}
	if base.B2i32(l0&511 == 0) == 0 {
		goto c
	}
	if base.B2i32(l1&511 == 0) == 0 {
		goto d
	}
	if l1 != 0 {
		return
	}
	Fn58989(m, 1083916, 510431, 666)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1086875, 510431, 665)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1086279, 510431, 664)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 907400, 510431, 663)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57499(m *base.Module, l0 int32) {
	a := m.M
	var g, b, n, o, h, c, q, r, j, d, s, t, l, e, w, x i
	var f, y, z, A, B, C, D i
	_ = A
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	*I(p.Add(a, k[43])) = g
	if b == g {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	Fn57500(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = b + 84
	c = *I(p.Add(a, v(u(b))+88))
	if c == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn57501(m, h, q)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57501(m, h, r)
	a = m.M
	Fn9018(m, c, 56)
	a = m.M
c:
	j = b + 72
	d = *I(p.Add(a, v(u(b))+76))
	if d == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn57501(m, j, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57501(m, j, t)
	a = m.M
	Fn9018(m, d, 56)
	a = m.M
d:
	l = b + 60
	e = *I(p.Add(a, v(u(b))+64))
	if e == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn57501(m, l, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57501(m, l, x)
	a = m.M
	Fn9018(m, e, 56)
	a = m.M
e:
	f = *I(p.Add(a, v(u(b))+52))
	if f == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn57502(m, y)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57502(m, z)
	a = m.M
	Fn9018(m, f, 56)
	a = m.M
f:
	A = Fn8038(m, b+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8038(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9018(m, C, 128)
	a = m.M
b:
	return
a:
	return
}
func Fn57539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, am, k, t, an, w, x, b, h, l, y, z, ao, A, C, ap i
	var aq, D, E, ar, as, at, F, G, o, H, J, K, L, N, au, O i
	var P, av, aw, Q, R, ax, ay, az, d, e, aA, T, U, c, j, n i
	var V, W, aB, X, Y, aC, aD, Z, aa, aE, aF, aG, ab, ac, q, ad i
	var ae, af, ag, ah, aH, ai, aj, aI, aJ, ak, al, aK, aL, aM, f, g i
	var aN, r i
	s = 0
	am = m.G0
	k = am - 16
	m.G0 = k
	t = l0 + 1
	if u(l1) < u(t) {
		r = s
	} else {
		an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = an & 127
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = t
		if u(l1) < u(l0+3) {
			r = s
		} else {
			w = k + 12
			x = 0
			b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
			if u(l1) <= u(b) {
				d = x
				e = x
			} else {
				h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
				l = h & 255
				if h < 0 {
					if 4294967231 < u(h) {
						if 4294967263 < u(h) {
							if 4294967279 < u(h) {
								if 4294967287 < u(h) {
									if 4294967291 < u(h) {
										if 4294967293 < u(h) {
											Q = 0
											R = b + 4
											if u(l1) < u(R) {
												d = Q
												e = Q
											} else {
												ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
												ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
												az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
												d = R
												e = ax<<16 | ay<<8 | az | -16777216
											}
										} else {
											O = 0
											P = b + 3
											if u(l1) < u(P) {
												d = O
												e = O
											} else {
												av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
												aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
												d = P
												e = l<<16 | av<<8 | aw | -131072
											}
										}
									} else {
										L = 0
										N = b + 2
										if u(l1) < u(N) {
											d = L
											e = L
										} else {
											au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
											d = N
											e = l<<8 | au | -1024
										}
									}
								} else {
									F = 0
									G = b + 5
									if u(l1) < u(G) {
										d = F
										e = F
									} else {
										o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
										H = 24
										J = 65280
										K = 8
										d = G
										e = o<<(uint(H)%32) | o&J<<(uint(K)%32) | (i(u(o)>>(uint(K)%32))&J | i(u(o)>>(uint(H)%32)))
									}
								}
							} else {
								D = 0
								E = b + 4
								if u(l1) < u(E) {
									d = D
									e = D
								} else {
									ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
									as = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
									at = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
									d = E
									e = ar<<16 | l<<24&251658240 | as<<8 | at
								}
							}
						} else {
							A = 0
							C = b + 3
							if u(l1) < u(C) {
								d = A
								e = A
							} else {
								ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
								aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
								d = C
								e = ap<<8 | l<<16&2031616 | aq
							}
						}
					} else {
						y = 0
						z = b + 2
						if u(l1) < u(z) {
							d = y
							e = y
						} else {
							ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
							d = z
							e = l<<8&16128 | ao
						}
					}
				} else {
					d = b + 1
					e = l
				}
			}
			*I(p.Add(a, u(w))) = d
			*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
			aA = *I(p.Add(a, v(u(k))+12))
			if aA == 0 {
				r = s
			} else {
				T = k + 12
				U = 0
				c = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
				if u(l1) <= u(c) {
					f = U
					g = U
				} else {
					j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
					n = j & 255
					if j < 0 {
						if 4294967231 < u(j) {
							if 4294967263 < u(j) {
								if 4294967279 < u(j) {
									if 4294967287 < u(j) {
										if 4294967291 < u(j) {
											if 4294967293 < u(j) {
												ak = 0
												al = c + 4
												if u(l1) < u(al) {
													f = ak
													g = ak
												} else {
													aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
													aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
													aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
													f = al
													g = aK<<16 | aL<<8 | aM | -16777216
												}
											} else {
												ai = 0
												aj = c + 3
												if u(l1) < u(aj) {
													f = ai
													g = ai
												} else {
													aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
													aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
													f = aj
													g = n<<16 | aI<<8 | aJ | -131072
												}
											}
										} else {
											ag = 0
											ah = c + 2
											if u(l1) < u(ah) {
												f = ag
												g = ag
											} else {
												aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
												f = ah
												g = n<<8 | aH | -1024
											}
										}
									} else {
										ab = 0
										ac = c + 5
										if u(l1) < u(ac) {
											f = ab
											g = ab
										} else {
											q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
											ad = 24
											ae = 65280
											af = 8
											f = ac
											g = q<<(uint(ad)%32) | q&ae<<(uint(af)%32) | (i(u(q)>>(uint(af)%32))&ae | i(u(q)>>(uint(ad)%32)))
										}
									}
								} else {
									Z = 0
									aa = c + 4
									if u(l1) < u(aa) {
										f = Z
										g = Z
									} else {
										aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
										aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
										aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
										f = aa
										g = aE<<16 | n<<24&251658240 | aF<<8 | aG
									}
								}
							} else {
								X = 0
								Y = c + 3
								if u(l1) < u(Y) {
									f = X
									g = X
								} else {
									aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
									aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
									f = Y
									g = aC<<8 | n<<16&2031616 | aD
								}
							}
						} else {
							V = 0
							W = c + 2
							if u(l1) < u(W) {
								f = V
								g = V
							} else {
								aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
								f = W
								g = n<<8&16128 | aB
							}
						}
					} else {
						f = c + 1
						g = n
					}
				}
				*I(p.Add(a, u(T))) = f
				*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = g
				aN = *I(p.Add(a, v(u(k))+12))
				r = aN
			}
		}
	}
	m.G0 = k + 16
	return r
}
func Fn57593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, g, k, l, n, s, t, w, b, c, x, y, z, o, d i
	var e, A, q i
	var r, C j
	f = 10
	if l2 != 0 {
		goto b
	}
	d = f
	e = 0
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == A {
		goto c
	}
	q = 100
d:
	return q
b:
	h = l2
	g = 0
e:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, u(l0)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if s&1 == 0 {
		goto f
	}
	t = Fn9102(m, n, l, k, r)
	a = m.M
	b = t
g:
	if 0 <= b {
		goto h
	}
	d = 100
	e = g
	goto a
i:
	d = f
	e = c
	goto a
h:
	c = b + g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == x {
		d = f
		e = c
		goto a
	}
	C = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = C + base.I64_extend_i32_u(b)
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = y - b
	z = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = z + b
	o = h + -1
	if o != 0 {
		h = o
		g = c
		goto e
	}
	goto i
f:
	w = Fn9103(m, n, l, k, r)
	a = m.M
	b = w
	goto g
c:
	q = d
	goto d
}
func Fn57635(m *base.Module) {
	a := m.M
	var g, b, h, j, c, d, l, n, e, f, o, q, r i
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18424756, 4)))
	if b == g {
		goto b
	}
	h = Fn57630(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
b:
	c = 0
	*I(p.Add(a, k[44])) = c
	d = *I(p.Add(a, k[45]))
	if d == c {
		goto c
	}
	l = Fn57630(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
c:
	e = 0
	*I(p.Add(a, k[45])) = e
	f = *I(p.Add(a, k[46]))
	if f == e {
		goto d
	}
	o = Fn57630(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9058(m, o)
	a = m.M
d:
	r = 0
	*I(p.Add(a, k[46])) = r
	return
a:
	return
}
func Fn58080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = l1
	switch l2 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn58989(m, 1076431, 511683, 174)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1045375, 511683, 175)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1045404, 511683, 167)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return l0 + l2
c:
	if 256 <= u(c) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(c)
	goto b
d:
	if 65536 <= u(c) {
		goto f
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(c)
	goto b
a:
	return 0
}
func Fn58121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, b, d, n, e, f, g, o, h, j i
	if l1 == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		b = (k-l)>>2 + l1
		if b < 1 {
			e = 1023
			f = e - b
			g = c - i(u(f)>>8)&16777212
			o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			h = o + (f^-1)&e<<2
			j = g
		} else {
			d = c + i(u(b)>>8)&16777212
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			h = n + b&1023<<2
			j = d
		}
		*I(p.Add(a, v(u(l0))+4)) = h
		*I(p.Add(a, u(l0))) = j
	}
	return l0
}
func Fn58135(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, n, x, c, y, f, o, z, q, g, r, b, A i
	var h, s, B, t, j, w i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if k == d {
			c = d
		} else {
			e = k
			for {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
				if l == 0 {
				} else {
					Fn9058(m, l+-16)
					a = m.M
					*I(p.Add(a, v(u(e))+24)) = 0
				}
				n = *I(p.Add(a, v(u(e))+4))
				if n != d {
					e = n
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, v(u(l0))+4))
			c = x
		}
		y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		if y == 0 {
		} else {
			*I(p.Add(a, v(u(c))+8)) = 0
			f = *I(p.Add(a, v(u(c))+4))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			z = *I(p.Add(a, u(c)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = q
			*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = o
			if f == c {
			} else {
				g = f
				for {
					r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
					Fn9018(m, g, 28)
					a = m.M
					if r != c {
						g = r
						continue
					}
					break
					break
				}
			}
		}
		b = *I(p.Add(a, v(u(l0))+4))
		if b == 0 {
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if A == 0 {
			} else {
				*I(p.Add(a, v(u(b))+8)) = 0
				h = *I(p.Add(a, v(u(b))+4))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				B = *I(p.Add(a, u(b)))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = t
				*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = s
				if h == b {
				} else {
					j = h
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
						Fn9018(m, j, 28)
						a = m.M
						if w != b {
							j = w
							continue
						}
						break
						break
					}
				}
			}
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return
}
func Fn58289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, b, r, s, t, c, w i
	var x i
	var y j
	_, _ = t, y
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57679(m, e, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	y = Fn57690(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k != 1503 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, v(u(l0))+12))
		return o
	}
a:
	return 0
b:
	q = *I(p.Add(a, u(l0)))
	b = 0
	r = Fn58339(m, q, l5, l2, b, 1, l4, l4, l3, b, b, d+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = 11
		goto c
	}
	t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(2692), 4))), base.Ui32(i(1))))
	c = 10
c:
	w = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return c
}
func Fn58346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, e, g, h, j, k, f i
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 132, 136))) = l3
	*I(p.Add(a, v(u(l0))+88)) = 1
	c = *I(p.Add(a, base.MemoryEA32(m, u(l5), 4, 8)))
	d = *I(p.Add(a, u(l5)))
	e = *I(p.Add(a, base.MemoryEA32(m, u(l0), 148, 152)))
	g = *I(p.Add(a, base.MemoryEA32(m, u(l1), 20, 24)))
	h = i(*B(p.Add(a, base.MemoryEA32(m, u(g), 49, 50))))
	if h&128 == 0 {
		goto a
	}
	Fn54359(m, l1, e, l2, l3, l0, d, c, l4, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	f = 0
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = 3
	return
a:
	Fn54348(m, l1, e, l2, l3, 1, l0, 0, d, c, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn58355(m *base.Module, l0 int32) {
	a := m.M
	var b, e, g, n, c, h, f, j, d, k, o, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		goto a
	}
	d = b
	k = -2
b:
	*I(p.Add(a, u(l0))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = -1
	*I(p.Add(a, u(d))) = o & (i(u(l)>>(uint(k+32)%32)) ^ l)
c:
	return
a:
	g = b + 4
	*I(p.Add(a, u(l0))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = 32 - e
	h = 2
	if u(c) < u(h) {
		goto d
	}
	f = h
e:
	j = -1
	*I(p.Add(a, u(b))) = n & (i(base.Ui32(i(-1))>>(uint(c-f)%32))&(j<<(uint(e)%32)) ^ j)
	if 1 < u(c) {
		goto c
	}
	d = g
	k = f + -2
	goto b
d:
	f = c
	goto e
}
func Fn58456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, j, k, c, g, l, e, n, f, o, q, r, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = h
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+41)), 0, 1))))
	if j&32 != 0 {
		goto c
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if k == l1 {
		goto d
	}
c:
	b = b + 96
	goto b
d:
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4)))
	if g == c {
		d = c
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1828, 4)))
	if e == 0 {
		d = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>3))), 0, 1))))
	if i(u(o)>>(uint(f&7)%32))&1 == 0 {
		d = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+f<<2)), 0, 4)))
	d = r
a:
	return d
}
func Fn58482(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11198312), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18426904, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24194, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		*J(p.Add(b, base.MemoryEA(m, 0, 18426988, 8))) = 0
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn58656(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, c, e, d, f, g, l, b, n i
	h = m.G0
	Fn54291(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		m.ExcPending = 0
		m.G0 = h
		Fn8954(m)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if c == e {
			b = c
		} else {
			d = c
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				if f == 0 {
				} else {
					Fn9058(m, f)
					a = m.M
				}
				g = d + 4
				if g != e {
					d = g
					continue
				}
				break
				break
			}
			l = *I(p.Add(a, v(u(l0))+24))
			b = l
		}
		if b == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+28)) = b
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			Fn9018(m, b, n-b)
			a = m.M
		}
		return l0
	}
}
func Fn58679(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11199328), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18515252, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24230, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		*J(p.Add(b, base.MemoryEA(m, 0, 18515280, 8))) = 0
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn58696(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, c, a, j, e, d, f, g, k, l, n i
	_ = l
	h = m.G0
	c = 16
	a = h - c
	m.G0 = a
	if 4244167295 < u(l0+c) {
		goto b
	}
	e = l0
	d = 15
	f = 50467
c:
	g = Fn9055(m, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = e
	*I(p.Add(b, u(a))) = 11199552
	l = Fn9423(m, g, d, f, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = a + 16
	return g
b:
	j = base.I32_rem_u_s(-17-l0, i(127))
	e = j + 1
	d = c
	f = 50474
	goto c
a:
	return 0
}
func Fn59099(m *base.Module, l0 int32) {
	a := m.M
	var e, n, b, f, o, c, q, g, h, r, s, t, w, x, y, z i
	var k, A, B, d, C, D, l, E j
	_, _ = q, y
	e = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	f = b + 72
	o = m.G0
	c = o - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	k = 1000000000
	q = Fn9115(m, e, k, c+8)
	a = m.M
	A = *J(p.Add(a, v(u(c))+8))
	B = base.I64_div_u_s(A, k)
	if f == e {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = B
a:
	m.G0 = c + 16
	g = b + 24
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	if v(d+-67908586878892801) < 18310926899920143615 {
		goto b
	}
	h = 0
	Fn9574(m, d, h, b+56, b+60, h, b+64)
	a = m.M
	C = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))))
	r = Fn9578(m, d+C, g)
	a = m.M
	if -1 < r {
		goto c
	}
b:
	s = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4))) = 61
c:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	l = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = base.I64_rotl(D, l)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	w = base.I32_rem_s(t, i(100))
	*I(p.Add(a, u(b))) = w
	x = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, v(u(b))+4)) = x + 1
	E = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = base.I64_rotl(E, l)
	y = Fn9424(m, l0, 493194, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 80
		return
	}
	return
}
func Fn59253(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, b, o, q, d, c, r, s, e i
	_, _, _, _ = h, l, o, r
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3004, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3008, 4)))
	h = Fn60589(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	l = Fn60245(m, l0+2852)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 2700
c:
	o = Fn60245(m, l0+b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = b + -152
	if d != 2244 {
		b = d
		goto c
	}
	c = 1828
d:
	r = Fn60245(m, l0+c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = c + -152
	if e != -148 {
		c = e
		goto d
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, k, d, l i
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 11205552
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn59359(m, g, l0+8, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn59359(m, f, l0+4, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = 12
	Fn59359(m, k, l0+d, b+d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn59535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, k, l, n, o, q, r, s, t i
	var w, x, c j
	_ = s
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if 0 < d {
		goto b
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	f = Fn60585(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	h = *I(p.Add(a, v(u(l1))+28))
	if h < b {
		goto d
	}
	w = *J(p.Add(a, v(u(l1))+32))
	c = w + base.I64_extend_i32_u(b)
e:
	if l3 <= base.I32_wrap_i64(c) {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = Fn60258(m, o, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn60581(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
b:
	return 0
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	x = m.T0[l].(func(*base.Module, i) j)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = x
	goto e
}
func Fn59571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, d, k, l, e, n i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b < f {
		e = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch g + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn9185(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return e
d:
	d = Fn60392(m, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d == 0 {
		e = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11256012
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	e = d
	goto a
c:
	c = Fn60392(m, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c == 0 {
		e = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11255948
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = j
	return c
b:
	return 0
}
func Fn59951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, f, g, d, b, h, j, k, l, n, o, q, r, s, t i
	var w i
	_, _ = e, n
	if l1 != 0 {
		goto b
	}
	c = 0
	e = Fn59952(m, l0, c, l2, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	Fn59948(m, l0, l2<<1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	b = Fn59953(m, l0, d, l2, d, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < j {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, b, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn60054(m, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*I(p.Add(a, v(u(l0))+4)) = 0
		return
	}
a:
	return
}
func Fn60014(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, b, h, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d <= f {
		c = 65535
	} else {
		e = d + -1
		*I(p.Add(a, v(u(l0))+8)) = e
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		b = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+e<<1)), 0, 2))))
		if e <= f {
			c = b
		} else {
			if b&64512 != 56320 {
				c = b
			} else {
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+d<<1+-4)), 0, 2))))
				if h&64512 != 55296 {
					c = b
				} else {
					*I(p.Add(a, v(u(l0))+8)) = d + -2
					c = b + h<<10 + -56613888
				}
			}
		}
	}
	return c
}
func Fn60065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, n, g, d, h, s, o, q, r, j, k, t, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == c {
		return 1
	}
	e = 0
	if b == e {
		l = e
		goto a
	}
	if c == 0 {
		l = e
		goto a
	}
	f = 0
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if n == f {
		j = c
		k = f
		goto b
	}
	g = n
	d = c
	h = b + 2
d:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if g&65535 == s {
		goto e
	}
	j = d
	k = g
b:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	l = base.B2i32(k&65535 == t)
a:
	return l
c:
	j = q
	k = f
	goto b
e:
	o = 2
	q = d + o
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	if r != 0 {
		g = r
		d = q
		h = h + o
		goto d
	}
	goto c
	goto c
}
func Fn60066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, n, g, d, h, s, o, q, r, j, k, t, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == c {
		return 1
	}
	e = 0
	if b == e {
		l = e
		goto a
	}
	if c == 0 {
		l = e
		goto a
	}
	f = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if n == f {
		j = c
		k = f
		goto b
	}
	g = n
	d = c
	h = b + 1
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g&255 == s {
		goto e
	}
	j = d
	k = g
b:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	l = base.B2i32(k&255 == t)
a:
	return l
c:
	j = q
	k = f
	goto b
e:
	o = 1
	q = d + o
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != 0 {
		g = r
		d = q
		h = h + o
		goto d
	}
	goto c
	goto c
}
func Fn60081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, j, k, l, d, w, x, n, e, o, q, r, s, t i
	f = 0
	c = l1
	g = f
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		q = c
		goto a
	}
	k = c
	l = j
	d = f - l1 + c
d:
	w = Fn9471(m, l2, l)
	a = m.M
	if w != 0 {
		goto e
	}
	x = i(u(d) >> 2)
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(x)
	t = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(t)
	return
g:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(s)
	t = s
	goto f
a:
	r = 1
	if g&r == 0 {
		c = q + 4
		g = r
		goto c
	}
	goto g
b:
	q = e
	goto a
e:
	n = 4
	e = k + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o != 0 {
		k = e
		l = o
		d = d + n
		goto d
	}
	goto b
	goto b
}
func Fn60350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, f, g, c, j, d, k, l, e, n, r, s i
	_ = r
	o = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(o)
	*I(p.Add(a, u(l0))) = 11515044
	b = i(*T(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if -1 < l2 {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		g = b >> 5
		if b < 0 {
			c = f
		} else {
			c = g
		}
		if l2 < c {
			j = l2
		} else {
			j = c
		}
		d = j
		k = g
		l = f
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		d = 0
		k = b >> 5
		l = q
	}
	e = 0
	if b < e {
		n = l
	} else {
		n = k
	}
	r = Fn60351(m, l0, e, e, l1, d, n-d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	return l0
}
func Fn60370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var s, e, f, g, t, h, a, j, b, k, l, n, o, q, c, r i
	s = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = i(*H(p.Add(d, v(u(l0))+4)))
	if e&2 != 0 {
		f = l0 + 6
	} else {
		f = s
	}
	g = 0
	t = *I(p.Add(d, v(u(l0))+8))
	h = base.I32_extend16_s(e)
	if h < g {
		a = t
	} else {
		a = h >> 5
	}
	if l1 < a {
		j = l1
	} else {
		j = a
	}
	if l1 < 0 {
		b = g
	} else {
		b = j
	}
	k = 1
	l = f + b<<(uint(k)%32)
	n = l3 + l4<<(uint(k)%32)
	if l == n {
	} else {
		o = a - b
		if l2 < o {
			q = l2
		} else {
			q = o
		}
		if l2 < 0 {
			c = 0
		} else {
			c = q
		}
		if c < 1 {
		} else {
			r = c << 1
			if r == 0 {
			} else {
				base.MemoryCopy(m, n, l, r)
			}
		}
	}
	return
}
func Fn60647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, k, l, n, e, o, q, r, s, c, f, d, t, g, h i
	var w i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b < 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b <= j {
		e = b
		goto d
	}
c:
	k = Fn60648(m, l0, b, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+4))
	e = n
d:
	Fn60649(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+4))
	if q < 1 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = r
	f = 0
	d = s
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
	g = 4
	h = f + 1
	w = *I(p.Add(a, v(u(l1))+4))
	if h < w {
		c = c + g
		f = h
		d = d + g
		goto e
	}
b:
	return
a:
	return
}
func Fn60780(m *base.Module, l0 int32) {
	a := m.M
	var j, b, d, l, f, n, g, o, c, e, q, h, r, s, t, w i
	_, _, _ = o, r, s
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	if j == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+284))
	d = *I(p.Add(a, v(u(l0))+280))
	if d == 0 {
		f = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4)))
	f = l
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4))) = f
	Fn60773(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	g = l0 + 176
	o = Fn9546(m, 18400844)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e = *I(p.Add(a, u(g)))
	if e == 0 {
		h = c
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	q = *I(p.Add(a, k[47]))
	h = q
e:
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
f:
	*I(p.Add(a, k[47])) = h
	r = Fn9550(m, 18400844)
	a = m.M
	s = Fn9544(m, l0+188)
	a = m.M
g:
	w = *I(p.Add(a, v(u(l0))+164))
	Fn9058(m, w)
	a = m.M
	Fn9058(m, l0)
	a = m.M
	return
a:
	Fn60773(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto g
	}
d:
	return
}
func Fn61345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, e, h, j, k, l, n, b, o, q, r, s, t, f i
	_ = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+508))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+512)) = e
	b = e
c:
	if b != 0 {
		goto d
	}
	return 128
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	m.T0[k].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+512))
		b = n
		goto c
	}
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+512))
	if t != 0 {
		goto e
	}
	f = 128
f:
	return f
e:
	f = 0
	goto f
}
func Fn61403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, h, e, k, l, n, o, f i
	var q j
	_ = l
	g = m.G0
	c = g - 48
	m.G0 = c
	if l2 < 1 {
		goto a
	}
	d = l2
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = k
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	l = Fn9466(m, c, e, 15)
	a = m.M
	*I(p.Add(a, v(u(c))+32)) = c
	n = 0
	*B(p.Add(a, v(u(c))+15)) = b(n)
	Fn61402(m, l0, c+24, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = d + -1
	if f != 0 {
		d = f
		goto b
	}
a:
	m.G0 = c + 48
	return
c:
	return
}
func Fn61502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, e, g, c, h, d, j, k, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if f&4 == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
		if u(l2) <= u(e) {
			c = l2
		} else {
			g = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 1))) = b(g)
			c = e
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4))) = c
		*I(p.Add(a, v(u(l0))+336)) = l1
		h = i(*B(p.Add(a, v(u(l0))+8)))
		if h&4 == 0 {
		} else {
			d = *I(p.Add(a, v(u(l0))+56))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 880, 4))) = c
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 1))))
			*B(p.Add(a, v(u(d))+864)) = b(j)
			k = *I(p.Add(a, v(u(l0))+332))
			*I(p.Add(a, v(u(d))+868)) = k
			if c == 0 {
			} else {
				if c == 0 {
				} else {
					l = *I(p.Add(a, v(u(d))+876))
					base.MemoryCopy(m, l, l1, c)
				}
			}
		}
	}
	return
}
func Fn61715(m *base.Module, l0 int32, l1 int32) {
	var c, h, a, j, d, k, l, e, b, n, o, f, g i
	_ = j
	c = 0
b:
	h = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+c<<2, i(0), 4)))))
	if a == h {
		goto a
	}
	j = 68
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	e = k + l*3904
	if u(e) <= u(d) {
		goto a
	}
	b = d
c:
	n = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b+464, i(0), 4)))))
	if n&3 != 2 {
		goto d
	}
	m.T0[l1].(func(*base.Module, i))(m, b)
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	f = b + 3904
	if u(f) < u(e) {
		b = f
		goto c
	}
a:
	g = c + 1
	if g != 256 {
		c = g
		goto b
	}
	return
e:
	return
}
func Fn61718(m *base.Module, l0 int32, l1 int32) {
	var c, h, a, j, d, k, l, e, b, n, o, f, g i
	_ = j
	c = 0
b:
	h = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+c<<2, i(0), 4)))))
	if a == h {
		goto a
	}
	j = 68
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	e = k + l*896
	if u(e) <= u(d) {
		goto a
	}
	b = d
c:
	n = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b+436, i(0), 4)))))
	if n&3 != 2 {
		goto d
	}
	m.T0[l1].(func(*base.Module, i))(m, b)
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	f = b + 896
	if u(f) < u(e) {
		b = f
		goto c
	}
a:
	g = c + 1
	if g != 128 {
		c = g
		goto b
	}
	return
e:
	return
}
func Fn61721(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, e, c, f, g, h, j i
	if u(l0) < 1000 {
		h = 14892676
		goto c
	}
	a = -40
	b = 0
d:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[48]))), 0, 4)))
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[49]))), 0, 4)))
	if u(l0) < u(c) {
		goto a
	}
	if u(e+c) <= u(l0) {
		goto a
	}
	g = l0 + b - c + 1
e:
	h = g*24 + 14892676
c:
	j = *I(p.Add(d, base.MemoryEA(m, v(u(h)), 0, 4)))
	return j
b:
	g = 0
	goto e
a:
	f = a + 4
	if f != 0 {
		a = f
		b = e + b
		goto d
	}
	goto b
	goto b
}
func Fn62281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, l, b i
	var d, e, n, o, q, f, g, r j
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if h != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = k + l<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			if d|e == 0 {
			} else {
				n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				*J(p.Add(a, v(u(l0))+16)) = n + d
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				*J(p.Add(a, v(u(l0))+24)) = o + e
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(q+-1) < v(f) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
				g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				if v(g) <= v(r) {
				} else {
					*J(p.Add(a, v(u(l0))+40)) = g
				}
			}
		}
	}
	return
}
func Fn62282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, l, b i
	var d, e, n, o, q, f, g, r j
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if h != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = k + l<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			if d|e == 0 {
			} else {
				n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				*J(p.Add(a, v(u(l0))+16)) = n + d
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				*J(p.Add(a, v(u(l0))+24)) = o + e
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(q+-1) < v(f) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
				g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				if v(g) <= v(r) {
				} else {
					*J(p.Add(a, v(u(l0))+40)) = g
				}
			}
		}
	}
	return
}
func Fn62283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, l, b i
	var d, e, n, o, q, f, g, r j
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if h != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = k + l<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			if d|e == 0 {
			} else {
				n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				*J(p.Add(a, v(u(l0))+16)) = n + d
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				*J(p.Add(a, v(u(l0))+24)) = o + e
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(q+-1) < v(f) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
				g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				if v(g) <= v(r) {
				} else {
					*J(p.Add(a, v(u(l0))+40)) = g
				}
			}
		}
	}
	return
}
func Fn62284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, l, b i
	var d, e, n, o, q, f, g, r j
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if h != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = k + l<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			if d|e == 0 {
			} else {
				n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				*J(p.Add(a, v(u(l0))+16)) = n + d
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				*J(p.Add(a, v(u(l0))+24)) = o + e
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(q+-1) < v(f) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
				g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				if v(g) <= v(r) {
				} else {
					*J(p.Add(a, v(u(l0))+40)) = g
				}
			}
		}
	}
	return
}
func Fn62431(m *base.Module) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, x, y, z, A, e, d i
	var B, f, C, D, g, b, E, F, G, H, J, h, j, K i
	_ = B
	k = m.G0
	c = k - 16
	m.G0 = c
	Fn61755(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn61757(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn61725(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn61727(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn61737(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn61739(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn61746(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn61748(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn62449(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn62451(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9722668
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, z, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
c:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18541104), 4)))))
	if d == 0 {
		goto b
	}
	B = 68
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	g = C + D*896
	if u(g) <= u(f) {
		goto b
	}
	b = f
d:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
	if E&3 != 2 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+804)), 0, 4)))
	G = Fn62157(m, 18541648, F)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+808)), 0, 4)))
	J = Fn61787(m, 18542340, H)
	a = m.M
	Fn61621(m, b, G, J)
	a = m.M
e:
	h = b + 896
	if u(h) < u(g) {
		b = h
		goto d
	}
b:
	j = e + 1
	if j != 128 {
		e = j
		goto c
	}
	Fn61627(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 16
		return 0
	}
a:
	return 0
}
func Fn62461(m *base.Module) int64 {
	a := m.M
	var f, b, g, d, h, k, c, l, n, o, q, r i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn62462(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d != 0 {
		goto c
	}
	e = 0
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto b
	}
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, u(d)))
	e = base.I64_extend_i32_u((h - k) >> 2)
	goto d
}
func Fn62672(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, e, h, j, l, n, f, o, q, c, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+64)) = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18667136, 4)))
	if u(g) <= u(b) {
		goto a
	}
	d = b
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	l = m.T0[j].(func(*base.Module, i, i) i)(m, e, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+64))
	if l == 0 {
		goto d
	}
	Fn62669(m, l0, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+68)) = q + 1
	return 0
a:
	return 137
b:
	return 0
d:
	c = f + 1
	*I(p.Add(a, v(u(l0))+64)) = c
	r = *I(p.Add(a, k[50]))
	if u(c) < u(r) {
		d = c
		goto c
	}
	goto a
	goto a
}
func Fn63015(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+184)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18574840
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 65535 < u(g) {
		goto a
	}
	o = g & 255
	c = i(u(g) >> 8)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 3904
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+464, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(3904))
	w = K + c<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+188)) = N + 1
	O = Fn63011(m, l0, j+3248)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	B = O
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 256 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 3904
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn63424(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, e, f, j, k, l, n, o, b, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+32)) = c
	g = *I(p.Add(a, v(u(l0))+24))
	if u(g) <= u(c) {
		goto a
	}
	d = c
b:
	h = *I(p.Add(a, v(u(l0))+20))
	e = h + d*544
	*I(p.Add(a, v(u(l0))+28)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+32))
	b = o + 1
	if l == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = b
	return 0
a:
	*I(p.Add(a, v(u(l0))+28)) = 0
	return 137
c:
	return 0
d:
	*I(p.Add(a, v(u(l0))+32)) = b
	q = *I(p.Add(a, v(u(l0))+24))
	if u(b) < u(q) {
		d = b
		goto b
	}
	goto a
	goto a
}
func Fn63470(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e i
	var f j
	a = Fn9012(m, 168)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = f
	*I(p.Add(c, v(u(a))+4)) = 15048628
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 8))) = f
	d = 1
	*B(p.Add(c, v(u(a))+152)) = b(d)
	*B(p.Add(c, v(u(a))+132)) = b(d)
	e = 0
	*I(p.Add(c, v(u(a))+128)) = e
	*B(p.Add(c, v(u(a))+120)) = b(d)
	*B(p.Add(c, v(u(a))+100)) = b(d)
	*I(p.Add(c, v(u(a))+96)) = e
	*B(p.Add(c, v(u(a))+88)) = b(d)
	*B(p.Add(c, v(u(a))+68)) = b(d)
	*I(p.Add(c, v(u(a))+64)) = e
	*I(p.Add(c, u(a))) = 11562808
	*I(p.Add(c, v(u(a))+8)) = a + 160
	return a
}
func Fn63575(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 488)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15049524
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, u(a))) = 11564372
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 416, 4))) = d
	*B(p.Add(c, v(u(a))+28)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 480, 4))) = d
	e = 1
	*J(p.Add(c, v(u(a))+472)) = e
	*J(p.Add(c, v(u(a))+464)) = e
	*B(p.Add(c, v(u(a))+224)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 464
	return a
}
func Fn63577(m *base.Module) int64 {
	var a, d, e, j, k, b, f, g, h, l, n, c i
	a = 0
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18576120), 4)))))
	if d == a {
		b = a
	} else {
		e = d << 12
		j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18576188), 4)))))
		if j == 4096 {
			b = e
		} else {
			k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18576188), 4)))))
			b = e + k + -4096
		}
	}
	f = 0
	g = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, f, i(18642196), 4)))))
	if g == f {
		c = a
	} else {
		h = g << 10
		l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18642264), 4)))))
		if l == 1024 {
			c = h
		} else {
			n = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18642264), 4)))))
			c = h + n + -1024
		}
	}
	return base.I64_extend_i32_u(c + b)
}
func Fn63679(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, h, w, x, y, z, j, l, n, A, e, C, o, d, c, D i
	var q, f, r, g, E, F i
	_, _ = z, F
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if h == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, w, l1, h)
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	z = Fn9559(m, y+4, x)
	a = m.M
	j = 134
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if 255 < u(l) {
		e = j
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 18381868, 4)))
	if n == 0 {
		e = j
		goto a
	}
	Fn63678(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	e = 0
a:
	C = 0
	o = *I(p.Add(a, k[51]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(C)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	f = c & 2147483647
	if f == 1 {
		goto f
	}
	r = c + -1
g:
	if f == 2147483647 {
		goto h
	}
	g = r
i:
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != E {
		goto e
	}
	if g != 0 {
		goto b
	}
	if D != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	F = Fn9368(m, d, f)
	a = m.M
b:
	return e
d:
	return 0
f:
	r = q
	goto g
h:
	g = q
	goto i
}
func Fn63711(m *base.Module, l0 int32, l1 int32) int32 {
	var P u
	a := m.M
	var Q, o, R, S, T, V, q, r, c, s, f, W, X, t, w, Y i
	var x, Z, y, z, aa, ab, ac, ad, ae, A, C, af, D, E, F, ag i
	var g, G, ah, ai, aj, h, ak, H, e, d, al, K, l, L, n, am i
	var an i
	var N, O j
	_, _, _, _, _, _, _, _ = V, X, Z, aa, ac, ai, aj, an
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if o == 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, R, l1, o)
c:
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	V = Fn9559(m, T+4, S)
	a = m.M
	q = 134
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	if 255 < u(r) {
		h = q
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 18381868, 4)))
	if c == 0 {
		h = q
		goto a
	}
	s = c + 1516
	f = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, v(u(l0))+212)) = f
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+20, s, f)
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 7988, 4)))
	X = Fn9546(m, W+1224)
	a = m.M
	t = *I(p.Add(a, v(u(c))+v(k[52])))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1492, 4)))
	if w != 0 {
		goto e
	}
	x = 9359917
f:
	Z = Fn9550(m, t+1224)
	a = m.M
	y = 1140
	z = c + y
	aa = Fn9546(m, z)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+v(k[52])))
	ac = Fn9546(m, ab+y)
	a = m.M
	ad = *I(p.Add(a, v(u(c))+v(k[52])))
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad, i(1500), 4)))))
	*I(p.Add(a, v(u(l0))+220)) = 0
	A = 1
	if ae != 0 {
		goto g
	}
	C = 2
h:
	*I(p.Add(a, v(u(l0))+216)) = C
	af = *I(p.Add(a, k[53]))
	if x != af {
		goto i
	}
	D = 0
	N = Fn9095(m, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+v(k[52])))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 14192, 8)))
	if N < O {
		goto j
	}
	F = D
k:
	*I(p.Add(a, v(u(l0))+220)) = F
	g = E
	G = A
l:
	*B(p.Add(a, v(u(l0))+224)) = b(G)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 7088, 4)))
	*I(p.Add(a, v(u(l0))+228)) = ah
	ai = Fn9550(m, g+1140)
	a = m.M
	aj = Fn9550(m, z)
	a = m.M
	h = 0
a:
	ak = 0
	H = *I(p.Add(a, k[51]))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(ak)
	e = H + 4
m:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	K = 0
	l = d & 2147483647
	if l == 1 {
		goto n
	}
	L = d + -1
o:
	if l == 2147483647 {
		goto p
	}
	n = L
q:
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(n)))
	if d != am {
		goto m
	}
	if n != 0 {
		goto b
	}
	if al != 0 {
		goto r
	}
	if -1 < d {
		goto b
	}
r:
	an = Fn9368(m, e, l)
	a = m.M
b:
	return h
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4320, 4)))
	x = Y
	goto f
g:
	C = A
	goto h
i:
	ag = *I(p.Add(a, v(u(c))+v(k[52])))
	g = ag
	G = 0
	goto l
j:
	F = base.I32_wrap_i64(O - N)
	goto k
n:
	L = K
	goto o
p:
	n = K
	goto q
}
func Fn63726(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, h, w, x, y, z, j, l, n, A, e, C, o, d, c, D i
	var q, f, r, g, E, F i
	_, _ = z, F
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if h == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, w, l1, h)
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	z = Fn9559(m, y+4, x)
	a = m.M
	j = 134
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1528, 4)))
	if 255 < u(l) {
		e = j
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 18381868, 4)))
	if n == 0 {
		e = j
		goto a
	}
	Fn63725(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	e = 0
a:
	C = 0
	o = *I(p.Add(a, k[51]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(C)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	f = c & 2147483647
	if f == 1 {
		goto f
	}
	r = c + -1
g:
	if f == 2147483647 {
		goto h
	}
	g = r
i:
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != E {
		goto e
	}
	if g != 0 {
		goto b
	}
	if D != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	F = Fn9368(m, d, f)
	a = m.M
b:
	return e
d:
	return 0
f:
	r = q
	goto g
h:
	g = q
	goto i
}
func Fn63767(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, w, x, y, h, z, j, l, n, A, e, C, o, d, c, D i
	var q, f, r, g, E, F i
	_, _ = x, F
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	x = Fn9559(m, w+4, t)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if h == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, z, l1, h)
c:
	j = 134
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5856, 4)))
	if 255 < u(l) {
		e = j
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 18381868, 4)))
	if n == 0 {
		e = j
		goto a
	}
	Fn63766(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	e = 0
a:
	C = 0
	o = *I(p.Add(a, k[51]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(C)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	f = c & 2147483647
	if f == 1 {
		goto f
	}
	r = c + -1
g:
	if f == 2147483647 {
		goto h
	}
	g = r
i:
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != E {
		goto e
	}
	if g != 0 {
		goto b
	}
	if D != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	F = Fn9368(m, d, f)
	a = m.M
b:
	return e
d:
	return 0
f:
	r = q
	goto g
h:
	g = q
	goto i
}
func Fn63933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, j, y, e, k, z, A, C, d, D, b, l, f, E, F i
	var G, n, o, H, J, K, L, q, N, r, g, O, s, h, P, t i
	var c i
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if w != 1 {
		c = 137
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if j == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, y, l1, j)
b:
	e = 134
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1124, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18699156, 4)))
	if u(z) <= u(k+-1) {
		c = e
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18699184, 4)))
	d = C + k*1344
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	if D == A {
		c = e
		goto a
	}
	b = d + -1344
	if b == 0 {
		c = e
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
	*I(p.Add(a, v(u(l0))+20)) = b
	f = d + -1320
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if E == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	G = Fn27273(m)
	a = m.M
	if u(G+-1) < u(F) {
		n = 136
		goto d
	}
c:
	n = 128
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4)))
	*I(p.Add(a, v(u(l0))+88)) = o
	H = *I(p.Add(a, v(u(b))+156))
	if H == 0 {
		r = f
		g = o
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	K = Fn27273(m)
	a = m.M
	L = *I(p.Add(a, v(u(b))+156))
	if u(K+-1) < u(J) {
		goto f
	}
	q = f
g:
	N = *I(p.Add(a, v(u(l0))+88))
	r = q
	g = N
e:
	if g == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+24, r, g)
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1272, 4)))
	*I(p.Add(a, v(u(l0))+92)) = O
	s = d + -1100
	h = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, v(u(l0))+1120)) = h
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+96, s, h)
i:
	if l&3 != 2 {
		t = 1
		goto j
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
	t = base.B2i32(l != P)
j:
	c = t
a:
	return c
f:
	q = L
	goto g
}
func Fn64293(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, e, f, j, k, l, n, o, b, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+32)) = c
	g = *I(p.Add(a, v(u(l0))+24))
	if u(g) <= u(c) {
		goto a
	}
	d = c
b:
	h = *I(p.Add(a, v(u(l0))+20))
	e = h + d*1128
	*I(p.Add(a, v(u(l0))+28)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+32))
	b = o + 1
	if l == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = b
	return 0
a:
	*I(p.Add(a, v(u(l0))+28)) = 0
	return 137
c:
	return 0
d:
	*I(p.Add(a, v(u(l0))+32)) = b
	q = *I(p.Add(a, v(u(l0))+24))
	if u(b) < u(q) {
		d = b
		goto b
	}
	goto a
	goto a
}
func Fn64313(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, d i
	var c j
	a = Fn9012(m, 8088)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15055552
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = c
	d = 0
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = 11576220
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8064, 8))) = c
	*I(p.Add(b, v(u(a))+8)) = a + 8064
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a+56)), 0, 4))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+i(k[54]))), 0, 8))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[55]))), 0, 4))) = d
	return a
}
func Fn64412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, d, g, h, b, j, k, l, n, o, q i
	_, _ = h, l
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 1 {
		goto b
	}
	d = 23987716
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(g)))
	b = *I(p.Add(a, u(l1)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch j {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	*I(p.Add(a, u(l1))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = q + -1
	return
b:
	d = 23987712
	goto c
e:
	Fn9058(m, b)
	a = m.M
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = Fn7885(m, b, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return
}
func Fn64742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, e, j, d, k, l, n, o, q, f, r, s i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		goto a
	}
	c = 1
	e = Fn27259(m, c, c, c, l1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = e
	if l1 == 0 {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6932), 4)))))
	k = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(k+544)), 0, 4))) = d
	if d == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18527928, 4)))
	n = Fn9565(m)
	a = m.M
	if l == n {
		goto a
	}
	Fn52240(m, d+2164)
	a = m.M
a:
	q = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q+544)), 0, 4)))
	if f == 0 {
		goto c
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3240, 1))) = b(r)
c:
	if l2 == 0 {
		goto d
	}
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 6164, 4))) = 0
d:
	return
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn64765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, g, s, l, aj, Q, ak, al, am, q, t, f, R, w, x, an i
	var ao, ap, y, aq, S, T, U, V, z, ar, W, A, k, c, e, as i
	var at, au, d, X, Y, av, C, aw, ax, D, ay, Z, r, E, az, aa i
	var ab, ac, aA, aB, aC, aD, F, ad, G, aE, aF, K, ae, L, n, N i
	var af, ag, ah, o, O i
	var aG, P j
	ai = m.G0
	g = ai - 528
	m.G0 = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 520, 4))) = s
	if s == 0 {
		goto g
	}
	base.MemoryFill(m, g+8, i(0), s)
g:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 524, 4))) = l
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = 8
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+l2*24+Q)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = *I(p.Add(a, v(u(l0))+16))
	q = ak - al - am
	t = 65536
	f = g + Q
	R = 4
	w = g + R
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 512, 4)))
	if u(t) < u(x+R) {
		o = l
		goto a
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 516, 2))) = h(an)
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 518, 2))) = h(ao)
	if x == 0 {
		goto h
	}
	base.MemoryCopy(m, f, q+4, x)
h:
	ap = *I(p.Add(a, v(u(f))+512))
	y = ap + 4
	aq = i(*H(p.Add(a, v(u(f))+516)))
	S = y + aq
	*I(p.Add(a, u(w))) = S
	if u(S) <= u(t) {
		goto i
	}
	T = 0
	*I(p.Add(a, u(w))) = T
	O = T
e:
	m.G0 = g + 528
	return O
b:
	O = 1690
	goto e
a:
	O = o
	goto e
i:
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+4))
	if U == V {
		o = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if z == 0 {
		o = l
		goto a
	}
	ar = i(*H(p.Add(a, v(u(f))+518)))
	W = 0
	A = W
	k = t - y
	c = U + 36
	e = q + y
j:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-29)), 0, 1))))
	if as != 0 {
		N = A
		af = k
		ag = e
		goto f
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 2))))
	au = *I(p.Add(a, u(l3)))
	d = au + z*l4*24 + at*24
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(X)
	Y = c + -31
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if av != 1 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	C = 0
	*B(p.Add(a, v(u(d))+4)) = b(C)
	*I(p.Add(a, v(u(d))+8)) = C
	*H(p.Add(a, v(u(d))+2)) = h(C)
l:
	r = d + 2
	E = d + 8
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
	if 1 < u(az) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = e
	if X&65535 != 8 {
		goto n
	}
	aa = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(aa)
	if u(aa) <= u(k) {
		goto o
	}
	goto b
p:
	o = ah
	goto a
f:
	ah = 0
	if c == V {
		o = ah
		goto a
	}
	if u(N) < u(z) {
		A = N
		k = af
		c = c + 36
		e = ag
		goto j
	}
	goto p
c:
	N = A + 1
	af = k - n
	ag = e + n
	goto f
k:
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 2))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	D = 0
	*I(p.Add(a, v(u(d))+8)) = D
	*H(p.Add(a, v(u(d))+2)) = h(D)
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 2))))
	Z = i(u(ax)>>(uint(ay)%32)) & 1
	*B(p.Add(a, v(u(d))+4)) = b(Z)
	if Z != 0 {
		n = D
		goto c
	}
	goto l
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = P
	n = L
	goto c
o:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	L = 8
	P = aG
	goto d
m:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 1))))
	if aB != 0 {
		goto q
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-19)), 0, 1))))
	aD = i(*B(p.Add(a, u(Y))))
	if base.B2i32(ar&2 != W)&aC&(aD^1) == 0 {
		goto r
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = e
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(F)
	if u(k) < u(F) {
		goto b
	}
	n = F
	goto c
n:
	ab = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(ab)
	if u(k) < u(ab) {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-20)), 0, 1))))
	if aA == 1 {
		L = 4
		P = base.I64_extend_i32_u(ac)
		goto d
	}
	L = 4
	P = base.I64_extend_i32_s(ac)
	goto d
r:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-18)), 0, 1))))
	if ad != 0 {
		goto s
	}
	G = 2
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = e + G
	if ad == 0 {
		goto u
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	K = aE
v:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(K)
	ae = G + K&65535
	if u(k) < u(ae) {
		goto b
	}
	n = ae
	goto c
s:
	G = 1
	goto t
u:
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	K = aF
	goto v
}
func Fn64980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, c, f, g, h, d, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = f, k, o
	b = m.G0
	if l0 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l2 != 0 {
		goto d
	}
	c = 9359917
e:
	f = Fn7951(m, e, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+24)) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if l3 != 0 {
		goto f
	}
	d = 9359917
g:
	k = Fn7951(m, h, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if n == 0 {
		goto i
	}
	m.ExcPending = 1
	goto a
d:
	c = l2
	goto e
f:
	d = l3
	goto g
i:
	m.G0 = b
	o = Fn9042(m, i(w))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn52473(m, 210942)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	return
}
func Fn65210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, n, h, o, e, f, j, q, r, k, l, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	g = 256
	if u(l2) < u(g) {
		c = l2
	} else {
		c = g
	}
	d = Fn9014(m, c+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l2 == 0 {
	} else {
		if l1 != 0 {
			h = l1
		} else {
			h = 9359917
		}
		o = *I(p.Add(a, base.MemoryEA(m, 40, 15078284, 4)))
		e = d
		f = h
		j = c
		for {
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(r)
			k = 1
			l = j + -1
			if l != 0 {
				e = e + k
				f = f + k
				j = l
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = d
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(s)
	return l0
}
func Fn65544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c, d, e i
	a = l1
	if u(a) < 55296 {
		goto a
	}
	if a&-8192 != 57344 {
		goto b
	}
a:
	if u(l2+2) <= u(l3) {
		goto c
	}
	return -102
b:
	if 4293918719 <= u(a+-1114112) {
		goto d
	}
	return 0
c:
	*H(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(a)
	return 2
d:
	if !(u(l2+4) <= u(l3)) {
		return -104
	}
	c = 1023
	d = a&c | 56320
	*H(p.Add(b, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(d)
	e = i(u(a+983040)>>10)&c | 55296
	*H(p.Add(b, u(l2))) = h(e)
	return 4
}
func Fn65705(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, k, l, n, o, q, r, s, t, w, x, y, z, A, C, b i
	var D, E i
	var F, c, d, G, e, f, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch h {
	case 0:
		goto a
	case 1, 3:
		goto b
	case 2:
		goto c
	default:
		g = 0
	}
d:
	return g
c:
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	if C != 0 {
		goto e
	}
	b = A * 24
f:
	D = *I(p.Add(a, v(u(l0))+12))
	G = j(*U(p.Add(a, v(u(l0))+24)))
	e = base.I64_extend_i32_s(y|z<<6|(b+D)<<12)<<24 + G
	E = i(*B(p.Add(a, v(u(l0))+28)))
	if E != 0 {
		goto g
	}
	f = e
h:
	g = f
	goto d
b:
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+20))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	F = j(*U(p.Add(a, v(u(l0))+24)))
	c = base.I64_extend_i32_u(o<<6|q<<12|r)<<24 | base.I64_extend_i32_u((s*13+t)<<5|w)<<41 + F
	x = i(*B(p.Add(a, v(u(l0))+28)))
	if x != 0 {
		goto i
	}
	d = c
j:
	return d
a:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+8))
	return base.I64_extend_i32_u((k*13+l)<<5|n) << 41
i:
	d = 0 - c
	goto j
e:
	b = 0
	goto f
g:
	f = 0 - e
	goto h
}
func Fn66033(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, k, c, l, n, d, e, f, o, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g < 1 {
		goto c
	}
	Fn66034(m, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = i(*B(p.Add(a, v(u(l0))+8)))
	if j&1 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = k & -4
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(c)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(c))+4)) = d
b:
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	o = i(*B(p.Add(a, v(u(l0))+4)))
	if o&1 == f {
		goto e
	}
	Fn66280(m, l0+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	return
a:
	return
d:
	e = 0
	*B(p.Add(a, v(u(c))+11)) = b(e)
	*B(p.Add(a, u(c))) = b(e)
	goto b
}
func Fn66057(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, k, c, l, n, d, e, f, o, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g < 1 {
		goto c
	}
	Fn66058(m, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = i(*B(p.Add(a, v(u(l0))+8)))
	if j&1 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = k & -4
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(c)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(c))+4)) = d
b:
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	o = i(*B(p.Add(a, v(u(l0))+4)))
	if o&1 == f {
		goto e
	}
	Fn66280(m, l0+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	return
a:
	return
d:
	e = 0
	*B(p.Add(a, v(u(c))+11)) = b(e)
	*B(p.Add(a, u(c))) = b(e)
	goto b
}
func Fn66080(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, k, c, l, n, d, e, f, o, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g < 1 {
		goto c
	}
	Fn45323(m, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = i(*B(p.Add(a, v(u(l0))+8)))
	if j&1 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = k & -4
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(c)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(c))+4)) = d
b:
	f = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	o = i(*B(p.Add(a, v(u(l0))+4)))
	if o&1 == f {
		goto e
	}
	Fn66280(m, l0+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	return
a:
	return
d:
	e = 0
	*B(p.Add(a, v(u(c))+11)) = b(e)
	*B(p.Add(a, u(c))) = b(e)
	goto b
}
