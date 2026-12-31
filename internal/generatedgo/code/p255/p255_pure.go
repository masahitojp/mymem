package p255

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p254"
	"sync/atomic"
	p "unsafe"
)

func Fn111(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, b, o, q, d, r, s, f, t, w, g, x, y, z, j i
	var A, k, l, C, D, E, c i
	_ = t
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o != 0 {
		c = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = 0
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(q)
	d = Fn608(m, l0, 21, b+14, 2, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 < d {
		goto c
	}
	*I(p.Add(a, v(u(l0))+308)) = 1
	c = d
a:
	m.G0 = b + 16
	return c
c:
	s = *I(p.Add(a, v(u(l0))+44))
	f = 0
	t = Fn1277(m, s, 11, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if g == 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+36))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i, i, i, i))(m, 1, x, 21, l0+312, 2, l0, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1944, 4)))
	if j != 0 {
		l = j
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 176, 4)))
	if k == 0 {
		c = d
		goto a
	}
	l = k
e:
	C = i(*B(p.Add(a, v(u(l0))+312)))
	D = i(*B(p.Add(a, v(u(l0))+313)))
	m.T0[l].(func(*base.Module, i, i, i))(m, l0, 16392, C<<8|D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = d
		goto a
	}
b:
	return 0
}
func Fn320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, o, q, r, g, s, t, h, w, x, d, y, z, A, e i
	var C, f, D, E, j, F, G, k, H, J, l, K, b i
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if o == 0 {
		goto g
	}
	if l1 != 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if q == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if r == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 1))))
	if t&8 != 0 {
		goto e
	}
	h = *I(p.Add(a, u(g)))
	if h < 772 {
		goto e
	}
	if h != 65536 {
		goto a
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 728, 4)))
	return x
b:
	return b
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2068, 4)))
	b = K
	goto b
d:
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	if y != 0 {
		e = d
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if z != 0 {
		e = d
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+96))
	e = base.B2i32(A == 0)
c:
	if e == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2068, 4)))
	if C != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+1880))
	if f == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if D == 772 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 728, 4)))
	return E
g:
	if l1 != 0 {
		b = c
		goto b
	}
	goto d
h:
	j = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 1))))
	if G&8 != 0 {
		goto f
	}
	k = *I(p.Add(a, u(j)))
	if k < 772 {
		goto f
	}
	if k != 65536 {
		goto a
	}
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if H == 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 728, 4)))
	if l != 0 {
		b = l
		goto b
	}
	goto a
	goto a
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, k, o, q, r, l, s, t, w, n, x, c, y, e, f, z i
	var A, C, D, E, F, g i
	var G j
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2432, 4)))
	k = *I(p.Add(a, v(u(l0))+2428))
	if u(d) < u(k) {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2436, 4)))
	if o == k {
		goto e
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 525115, 1137, 442475)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	Fn654(m, l0, 80, 321, l, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -2
b:
	return g
d:
	c = l0 + d*44
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1020, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	e = 1
	*I(p.Add(a, v(u(l0))+2432)) = d + e
	f = c + 1020
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1036, 4)))
	C = *I(p.Add(a, v(u(c))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = A + D
	E = *I(p.Add(a, v(u(l0))+8))
	if E == 0 {
		g = e
		goto b
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 2))) = h(F)
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 34, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8))) = G
	g = e
	goto b
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	n = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n == 1 {
		goto c
	}
	g = n
	goto b
a:
	return 0
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, c, A, C, o, d, q, r, e, s, t, f, D, E, F, g i
	var G, w, J, K, L, j, N, O, P, Q, k, l, x, R, y, n i
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3760, 4)))
	if A != 0 {
		goto e
	}
	C = 0
	*H(p.Add(a, v(u(l0))+2252)) = h(C)
f:
	n = 1
b:
	m.G0 = c + 16
	return n
e:
	o = c + 8
	d = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q == d {
		f = d
		goto c
	}
	r = *I(p.Add(a, u(l1)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if q+-1 != e {
		f = d
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	s = 1
	t = r + s
	*I(p.Add(a, u(l1))) = t + e
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = e
	*I(p.Add(a, u(o))) = t
	f = s
c:
	if f != 0 {
		goto g
	}
	D = 2
	*B(p.Add(a, v(u(l0))+2253)) = b(D)
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 523925, 2367, 388948)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 50, 110, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = g
	goto b
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w != 0 {
		goto h
	}
	J = 2
	*B(p.Add(a, v(u(l0))+2253)) = b(J)
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 523925, 2372, 388948)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 50, 110, j, j)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		n = j
		goto b
	}
a:
	return 0
h:
	O = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, v(u(l0))+3760))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3764, 4)))
	k = O
	l = w
i:
	if l != 0 {
		goto j
	}
	y = 2
k:
	*B(p.Add(a, v(u(l0))+2253)) = b(y)
	goto f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+2252)), 0, 1))) = b(x)
	y = 1
	goto k
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	R = Fn9462(m, P, x, Q)
	a = m.M
	if R == 0 {
		k = k + 1
		l = l + -1
		goto i
	}
	goto d
	goto d
}
func Fn2247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, y, z, A, C, D, E, F, G, g, n, d, o, H, q i
	var J, K, e, f, h, r, L, N, O, s, P, Q, R, S, T, V i
	var W, t i
	var l, X, w j
	x = m.G0
	c = x - 384
	m.G0 = c
	y = Fn2246(m, l0, c+320, 57, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	t = 0
c:
	m.G0 = c + 384
	return t
b:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 1))) = b(A)
	C = i(*B(p.Add(a, v(u(c))+320)))
	D = C & 252
	*B(p.Add(a, v(u(c))+320)) = b(D)
	E = i(*B(p.Add(a, v(u(c))+375)))
	F = E | 128
	*B(p.Add(a, v(u(c))+375)) = b(F)
	Fn2217(m, c+256, c+320, 57)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 1
d:
	if 3 < u(g) {
		goto e
	}
	n = 1
	d = c + 256
	o = 0
	H = m.G0
	q = H - 16
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = o - J&n
	K = *I(p.Add(a, v(u(q))+12))
	e = o
	l = 0
f:
	if e != 56 {
		goto g
	}
	f = 0
h:
	if f == 52 {
		goto i
	}
	h = d + f
	r = 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+r)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = L<<31 | i(u(N)>>1)
	f = f + r
	goto h
a:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 14758400, 4)))
	Fn2226(m, c, Q, c+256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2231(m, l1, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2216(m, c+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2233(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn3737(m, c+320, 57)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = -1
	goto c
j:
	g = g << (uint(n) % 32)
	goto d
g:
	s = d + e
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 4)))
	w = l + X + base.I64_extend_i32_u(P&K)
	*U(p.Add(a, u(s))) = u(w)
	e = e + 4
	l = j(v(w) >> 32)
	goto f
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, v(u(d))+52)) = base.I32_wrap_i64(l)<<31 | i(u(O)>>1)
	goto j
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, j, b, l, c, n, o, q, r, s, t, w, d, x, e, y i
	var z, f, A, B, C, g i
	_ = s
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 520544, 121, 68488)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 38, 786690, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	c = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	o = Fn9564(m, n)
	a = m.M
	if base.B2i32(o == c) == 0 {
		g = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	r = *I(p.Add(a, k[1]))
	s = Fn9562(m, r)
	a = m.M
	if q != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 520544, 128, 68488)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 38, 117, d, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
b:
	return g
d:
	e = *I(p.Add(a, v(u(l0))+68))
	if e != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 520544, 133, 68488)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 38, 125, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
e:
	B = m.T0[e].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
	goto b
}
func Fn2849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, h, l, d, n, o, q, r, s, t, w, e, x, y i
	var z, f i
	var g j
	c = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = c
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = g
	*I(p.Add(a, v(u(b))+12)) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	if l0 == c {
		d = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		d = c
		goto b
	}
	l = Fn4797(m, h)
	a = m.M
	d = l
b:
	*I(p.Add(a, v(u(b))+16)) = d
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531123, 78, 255059)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2574(m, 59, 101, 1016143, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c
c:
	m.G0 = b + 48
	return f
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+16))
	if s != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 531123, 86, 255059)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 59, 786693, e, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = e
		goto c
	}
a:
	return 0
f:
	y = Fn2851(m, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = base.B2i32(0 < y)
	goto c
}
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, s, t, w, x, k, y, f, z, A, l, C, D, n, c i
	var E, g, F, G, H, J, o, K, L, q, N, O, r, P, e, Q i
	var R, h i
	_, _ = N, R
	j = 0
	d = Fn3499(m, l1, 18)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		h = j
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	w = Fn9564(m, t)
	a = m.M
	if base.B2i32(w == 0) == 0 {
		h = j
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	k = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = l0
	f = Fn3936(m, l1, k, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	Fn3930(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	C = Fn3951(m, f, l, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = l
		goto b
	}
e:
	e = 1
b:
	Q = *I(p.Add(a, v(u(d))+8))
	R = Fn9562(m, Q)
	a = m.M
	h = e
c:
	return h
a:
	return 0
d:
	n = 0
	c = Fn3939(m, l1, k, 1124, n, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		e = n
		goto b
	}
	g = 0
	F = Fn3951(m, c, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		r = g
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = l0
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	J = H | 1
	*B(p.Add(a, v(u(c))+104)) = b(J)
	o = 0
	K = Fn3945(m, c, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	q = 0
	N = Fn3929(m, c, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = q
f:
	Fn3930(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = r
	goto b
}
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, l, t, w, x, y, b, z, A, f, B, n, d i
	var g, h, C, D, E, e, F, G, H, J, K, L, o, N, O, j i
	_ = O
	q = m.G0
	c = q - 16
	m.G0 = c
	r = Fn4114(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	j = 0
c:
	m.G0 = c + 16
	return j
e:
	l = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17638404, 4)))
	w = Fn9564(m, t)
	a = m.M
	if base.B2i32(w == l) == 0 {
		j = l
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*I(p.Add(a, u(c))) = l1 & -32769
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17638412, 4)))
	b = Fn3457(m, y, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		o = x
		goto f
	}
	A = 0
	f = *I(p.Add(a, k[2]))
	if f == A {
		goto d
	}
	if f != 0 {
		goto g
	}
	n = -1
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n <= d {
		goto d
	}
	g = 0
	h = *I(p.Add(a, k[2]))
	if h == g {
		e = g
		goto b
	}
	if d < 0 {
		e = g
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C <= d {
		e = 0
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+d<<2)), 0, 4)))
	e = E
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[J].(func(*base.Module, i, i, i))(m, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	Fn3734(m, b, 523765, 272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 1
f:
	N = *I(p.Add(a, k[3]))
	O = Fn9562(m, N)
	a = m.M
	j = o
	goto c
a:
	return 0
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = B
	goto h
}
func Fn4143(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, g, l, n, o, q, r, s, t, c, w, d, h, j, x i
	var y, z, e, A, B, f i
	_ = B
	k = m.G0
	b = k - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l0
	*I(p.Add(a, v(u(b))+20)) = b + 24
	g = Fn4146(m, b+20, 9559696, 1478, 4, 1205)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n*24)), 9518088, 4)))
	f = o
b:
	m.G0 = b + 48
	return f
d:
	q = Fn4137(m, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523176, 673, 452982)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 8, 786703, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = c
		goto b
	}
a:
	return 0
e:
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17638420, 4)))
	if h == d {
		e = d
		goto c
	}
	*I(p.Add(a, v(u(b))+12)) = 1
	*I(p.Add(a, v(u(b))+16)) = b + 24
	j = Fn3458(m, h, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		e = d
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	e = z
c:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	B = Fn4028(m, A)
	a = m.M
	f = e
	goto b
}
func Fn4144(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, g, l, n, o, q, r, s, t, c, w, d, h, j, x i
	var y, z, e, A, B, f i
	_ = B
	k = m.G0
	b = k - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	*I(p.Add(a, v(u(b))+20)) = b + 24
	g = Fn4146(m, b+20, 9553776, 1478, 4, 1206)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n*24)), 9518088, 4)))
	f = o
b:
	m.G0 = b + 48
	return f
d:
	q = Fn4137(m, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523176, 646, 452993)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 8, 786703, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = c
		goto b
	}
a:
	return 0
e:
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17638420, 4)))
	if h == d {
		e = d
		goto c
	}
	*I(p.Add(a, v(u(b))+12)) = 2
	*I(p.Add(a, v(u(b))+16)) = b + 24
	j = Fn3458(m, h, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		e = d
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	e = z
c:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	B = Fn4028(m, A)
	a = m.M
	f = e
	goto b
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, c, k, l, n, d, o, q, r, e, s, f, t, g, w i
	var x, h, y, z i
	b = Fn3731(m, 40, 530075, 36)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn4025(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
	if c != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 530075, 41, 41908)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 3, 524303, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn3734(m, b, 530075, 42)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	return 0
a:
	return 0
d:
	r = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(b))+16)) = r
	if l0 == 0 {
		goto e
	}
	e = Fn1368(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = e
	if e == 0 {
		goto c
	}
e:
	if l1 == 0 {
		goto f
	}
	f = Fn1368(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = f
	if f == 0 {
		goto c
	}
f:
	g = Fn1368(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = g
	if g != 0 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
		if x&4 != 0 {
			h = *I(p.Add(a, v(u(b))+12))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
			*I(p.Add(a, v(u(h))+16)) = y | 4
		}
		*I(p.Add(a, v(u(b))+20)) = -1
		return b
	}
c:
	Fn4580(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, q, r, s, c, t, w, x, d i
	var f, y, z j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	if l0 == 0 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&6 != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531642, 1305, 112062)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 147, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
e:
	o = Fn3360(m, l0, 1010958)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	r = Fn3360(m, l0, 794504)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	d = -1
	goto b
a:
	return 0
c:
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 112312
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = t
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = y
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = z
	w = Fn3365(m, l0, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
}
func Fn4647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, q, r, s, c, t, w, x, d i
	var f, y, z j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	if l0 == 0 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&6 != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531642, 1365, 149985)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 147, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
e:
	o = Fn3360(m, l0, 1010958)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	r = Fn3360(m, l0, 794504)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	d = -1
	goto b
a:
	return 0
c:
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 150083
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = t
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = y
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = z
	w = Fn3365(m, l0, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
}
func Fn4763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, b, q, L, N, f, aG, O, r, h, s, d, P, t, Q, R i
	var w, S, T, U, V, W, x, aH, k, aI, y, aJ, z, aK, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, A, g, aj, l, n, C i
	var e, ak, D, al, am, E, an, ao, ap, aq, ar, F, aL, o, aM, G i
	var aN, H, aO, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, c i
	var K, aE i
	var aP, aQ j
	if l2 == 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4)))
	if aF&-2 == 2 {
		aE = 0
		goto e
	}
	b = *I(p.Add(a, v(u(l0))+368))
	q = *I(p.Add(a, v(u(l0))+376))
	if q == 0 {
		A = l1
		g = l2
		goto b
	}
	L = l0 + 200
	N = L + q
	f = b - q
	if u(f) <= u(l2) {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, N, l1, l2)
g:
	aG = *I(p.Add(a, v(u(l0))+376))
	K = aG + l2
c:
	*I(p.Add(a, v(u(l0))+376)) = K
a:
	aE = 1
e:
	return aE
b:
	if u(g) < u(b) {
		c = g
		goto d
	}
	aj = A
	l = g
h:
	if u(l) < u(b) {
		goto i
	}
	n = 0
	C = i(u(b) >> 3)
j:
	e = aj + n
	if C == 0 {
		goto k
	}
	ak = l0 + n
	D = 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 4)))
	am = -1431655766
	E = 3
	an = -858993460
	ao = 5
	ap = -252645136
	aq = al & am * E & an * ao & ap
	ar = 17
	F = 1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 1))))
	o = 8
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	G = 2
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 1))))
	H = 16
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 1))))
	as = aL<<(uint(o)%32) | aM | aN<<(uint(H)%32) | aO<<24
	at = 1431655765
	au = al & at
	av = 858993459
	aw = (i(u(au)>>(uint(F)%32)) | au) & av
	ax = 252645135
	ay = (i(u(aw)>>(uint(G)%32)) | aw) & ax
	az = (i(u(ay)>>(uint(D)%32)) | ay) & 16711935
	aA = as & at
	aB = (i(u(aA)>>(uint(F)%32)) | aA) & av
	aC = (i(u(aB)>>(uint(G)%32)) | aB) & ax
	aD = i(u(aC)>>(uint(D)%32)) | aC
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(ak))) = base.I64_extend_i32_u(aq*ar&-16777216|i(u(as&am*E&an*ao&ap*ar&-16711936*257)>>(uint(H)%32))|aq*4352&16711680)<<32 | base.I64_extend_i32_u((i(u(az)>>(uint(o)%32))|az)<<(uint(H)%32)|(aD&255|i(u(aD)>>(uint(o)%32))&65280)) ^ aQ
	n = n + o
	C = C + -1
	goto j
f:
	if f == 0 {
		goto l
	}
	base.MemoryCopy(m, N, l1, f)
l:
	O = L
	r = b
m:
	if u(r) < u(b) {
		goto n
	}
	h = 0
	s = i(u(b) >> 3)
o:
	d = O + h
	if s == 0 {
		goto p
	}
	P = l0 + h
	t = 4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 4)))
	R = -1431655766
	w = 3
	S = -858993460
	T = 5
	U = -252645136
	V = Q & R * w & S * T & U
	W = 17
	x = 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 1))))
	k = 8
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	y = 2
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))))
	z = 16
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 1))))
	X = aH<<(uint(k)%32) | aI | aJ<<(uint(z)%32) | aK<<24
	Y = 1431655765
	Z = Q & Y
	aa = 858993459
	ab = (i(u(Z)>>(uint(x)%32)) | Z) & aa
	ac = 252645135
	ad = (i(u(ab)>>(uint(y)%32)) | ab) & ac
	ae = (i(u(ad)>>(uint(t)%32)) | ad) & 16711935
	af = X & Y
	ag = (i(u(af)>>(uint(x)%32)) | af) & aa
	ah = (i(u(ag)>>(uint(y)%32)) | ag) & ac
	ai = i(u(ah)>>(uint(t)%32)) | ah
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(P))) = base.I64_extend_i32_u(V*W&-16777216|i(u(X&R*w&S*T&U*W&-16711936*257)>>(uint(z)%32))|V*4352&16711680)<<32 | base.I64_extend_i32_u((i(u(ae)>>(uint(k)%32))|ae)<<(uint(z)%32)|(ai&255|i(u(ai)>>(uint(k)%32))&65280)) ^ aP
	h = h + k
	s = s + -1
	goto o
n:
	*I(p.Add(a, v(u(l0))+376)) = 0
	A = l1 + f
	g = l2 - f
	goto b
p:
	Fn4756(m, l0)
	a = m.M
	O = d
	r = r - b
	goto m
d:
	if c == 0 {
		goto a
	}
	if c == 0 {
		K = c
		goto c
	}
	base.MemoryCopy(m, l0+200, A+g-c, c)
	K = c
	goto c
i:
	c = l
	goto d
k:
	Fn4756(m, l0)
	a = m.M
	aj = e
	l = l - b
	goto h
}
func Fn5069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, F, G, H, g, ab, J, h, ac, ad, ae, c, K, n, af i
	var o, ag, ah, q, ai, aj, ak, al, L, am, an, j, f, ao, N, r i
	var ap, aq, ar, d, O, s, as, t, at, au, w, av, aw, ax, ay, P i
	var az, aA, k, x, y, z, Q, R, S, T, U, A, l, C, D, V i
	var W, X, Y, Z, E, e i
	aa = m.G0
	b = aa - 64
	m.G0 = b
	F = 1
	if l1 == 0 {
		e = F
		goto a
	}
	if l0 == l1 {
		e = F
		goto a
	}
	if l0 != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = b + 64
	return e
j:
	G = 0
	H = G
	g = G
k:
	if l1 != 0 {
		goto l
	}
	J = -1
m:
	if !(g < J) {
		e = 1
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto d
	}
	if g < 0 {
		c = h
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ac <= g {
		c = 0
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+g<<2)), 0, 4)))
	c = ae
d:
	K = b + 16
	n = 0
	if c == n {
		j = n
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch af {
	case 0:
		goto n
	case 1:
		goto o
	default:
		j = n
	}
b:
	if j == 0 {
		e = h
		goto a
	}
	f = H
p:
	if l0 != 0 {
		goto q
	}
	N = -1
r:
	if N <= f {
		e = h
		goto a
	}
	r = 0
	if l0 == r {
		d = r
		goto e
	}
	if f < 0 {
		d = r
		goto e
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ap <= f {
		d = 0
		goto e
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+f<<2)), 0, 4)))
	d = ar
e:
	O = b + 48
	s = 0
	if d == s {
		k = s
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		k = s
	}
c:
	if k == 0 {
		e = h
		goto a
	}
	x = 0
	if l2 == x {
		A = x
		goto f
	}
	y = b + 32
	z = b
	Q = l2
u:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if R != S {
		goto v
	}
	T = 1
	U = Q + -1
	if U != 0 {
		y = y + T
		z = z + T
		Q = U
		goto u
	}
	A = x
f:
	if A < 0 {
		goto w
	}
	l = 0
	if l2 == l {
		E = l
		goto g
	}
	C = b + 48
	D = b + 16
	V = l2
x:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if W != X {
		goto y
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		C = C + Y
		D = D + Y
		V = Z
		goto x
	}
	E = l
g:
	if E <= 0 {
		H = f
		g = g + 1
		goto k
	}
	e = l
	goto a
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = ab
	goto m
h:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	an = Fn5061(m, b, am, l2, 255)
	a = m.M
	j = an
	goto b
o:
	q = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = Fn5061(m, K, aj, l2, q)
	a = m.M
	if ak == q {
		j = q
		goto b
	}
	al = *I(p.Add(a, v(u(c))+4))
	L = al + 4
	goto h
n:
	o = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ah = Fn5061(m, K, ag, l2, o)
	a = m.M
	if ah == o {
		j = o
		goto b
	}
	L = c + 4
	goto h
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = ao
	goto r
i:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aA = Fn5061(m, b+32, az, l2, 255)
	a = m.M
	k = aA
	goto c
t:
	w = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = Fn5061(m, O, aw, l2, w)
	a = m.M
	if ax == w {
		k = w
		goto c
	}
	ay = *I(p.Add(a, v(u(d))+4))
	P = ay + 4
	goto i
s:
	t = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	au = Fn5061(m, O, at, l2, t)
	a = m.M
	if au == t {
		k = t
		goto c
	}
	P = d + 4
	goto i
w:
	f = f + 1
	goto p
v:
	A = R - S
	goto f
y:
	E = W - X
	goto g
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, c, b, h, j, e, k, l, n, o, q, f, r, s, t i
	if l0|l1 == 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	c = 0
e:
	b = Fn3731(m, 16, 531820, 52)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	Fn1109(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return 0
d:
	d = Fn4166(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = d
	goto e
a:
	return 0
f:
	e = Fn4780(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if e != 0 {
		goto g
	}
	Fn3734(m, b, 531820, 59)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn1109(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531820, 61, 41790)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 34, 524303, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
g:
	if l2 == 0 {
		goto h
	}
	*I(p.Add(a, u(b))) = 16
h:
	if c != 0 {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = s
	*I(p.Add(a, u(l0))) = 0
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	return b
i:
	*I(p.Add(a, v(u(b))+4)) = c
	if l0 == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn5487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, b, t, w, x, e, n, y, o, z, A, f, h, C, j i
	var D, c, E, F, G, k, q, H, J, r, l, K, d i
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch t + -23 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = g
	}
a:
	m.G0 = b + 16
	return d
b:
	e = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, u(l0)))
	o = y + -1
	if o <= e {
		goto h
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+e)), 0, 1))))
	if u(z+-48) < 10 {
		e = e + 1
		goto g
	}
i:
	d = 0
	goto a
f:
	x = *I(p.Add(a, u(l0)))
	if x != 15 {
		d = g
		goto a
	}
	goto b
e:
	w = *I(p.Add(a, u(l0)))
	if w == 13 {
		goto b
	}
	d = g
	goto a
h:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))))
	if A != 90 {
		goto i
	}
	f = 0
	h = Fn5488(m, f, f, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	if h == 0 {
		l = f
		goto c
	}
	j = 0
	D = m.G0
	c = D - 96
	m.G0 = c
	E = Fn1045(m, l0, c+48)
	a = m.M
	if E == j {
		k = j
		goto d
	}
	F = Fn1045(m, h, c)
	a = m.M
	if F == 0 {
		k = j
		goto d
	}
	G = Fn3769(m, b+12, b+8, c+48, c)
	a = m.M
	k = G
d:
	m.G0 = c + 96
	if k == 0 {
		l = f
		goto c
	}
	q = -1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	J = *I(p.Add(a, v(u(b))+8))
	if q < H|J {
		goto k
	}
	r = 1
l:
	l = r
c:
	Fn1039(m, h)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		d = l
		goto a
	}
j:
	return 0
k:
	r = q
	goto l
}
func Fn6070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, c, h, j, k, d, l, n, o, q, r, e, s, t, w, x i
	var y, z, A, f i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	c = g&-2 | l6
	*B(p.Add(a, u(l0))) = b(c)
	if l3 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l4 == 15-h {
		goto e
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 525907, 239, 85793)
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
d:
	return f
c:
	if l1 == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l2 == o {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 525907, 247, 85793)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 105, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
e:
	if l4 == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+24, l3, l4)
g:
	n = c | 4
	*B(p.Add(a, u(l0))) = b(n)
	goto c
a:
	return 0
b:
	z = Fn6067(m, l0, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
	goto d
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		f = 0
		goto d
	}
	goto b
	goto b
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, k, l, b, n, o, q, r, c, s, d, t, w, e i
	var x, y, z, A, B, C, D, f i
	g = Fn6972(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		f = 0
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 528754, 532, 368809)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 132, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	return f
a:
	return 0
c:
	o = *I(p.Add(a, v(u(l0))+4))
	if o == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 528754, 537, 368809)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 136, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	if d != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 528754, 544, 368809)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 129, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	C = Fn6965(m, d, y, z, A, B, 1, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto b
}
func Fn7365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, y, b, o, z, A, B, q, r, C, j, e, s, D, f, E i
	var F, G, k, g, t, H, h, l, w, J, K, L, N, O, P, c i
	var x, Q, d i
	_ = Q
	n = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	z = Fn7347(m, l0, l1, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = n
		goto b
	}
	B = *I(p.Add(a, v(u(b))+12))
	if B != 0 {
		d = 1
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	if q == 0 {
		goto g
	}
	r = 0
	C = Fn9558(m, q)
	a = m.M
	if base.B2i32(C == r) == 0 {
		d = r
		goto b
	}
g:
	j = 0
	if l1 == j {
		f = j
		goto d
	}
	e = l1
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s == 0 {
		f = j
		goto d
	}
	D = Fn9471(m, 267850, s)
	a = m.M
	if D != 0 {
		goto i
	}
	f = e
d:
	if f == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	F = Fn3825(m, f, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	c = 0
c:
	x = *I(p.Add(a, u(l0)))
	if x == 0 {
		d = c
		goto b
	}
	Q = Fn9562(m, x)
	a = m.M
	d = c
b:
	m.G0 = b + 16
	return d
a:
	return 0
e:
	k = 0
	if l1 == k {
		h = k
		goto f
	}
	g = l1
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t == 0 {
		h = k
		goto f
	}
	H = Fn9471(m, 232944, t)
	a = m.M
	if H != 0 {
		goto k
	}
	h = g
f:
	if h == 0 {
		goto l
	}
	l = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if w == l {
		c = l
		goto c
	}
	J = Fn2799(m, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn3859(m, h, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = l
		goto c
	}
l:
	O = Fn7346(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto c
i:
	e = e + 20
	goto h
k:
	g = g + 20
	goto j
}
func Fn7398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, x, y, z, h, e, j, b, k, r, l, s, n, o, A i
	var B, C, D, E, F, t, G, H, q, w, J, K, g, L, N, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	d = 0
	x = Fn7396(m, l0, l3, l4, d, d, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = l0 + 84
	j = l1
	k = l2
	l = z
	n = h
	e = j
	b = k
	r = l
	s = n
e:
	o = 0
	A = Fn3072(m, f, l0+20, r, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = o
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+16))
	D = Fn3073(m, f, s, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = o
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+16))
	if u(b) <= u(F) {
		goto d
	}
	t = 0
	G = Fn3074(m, f, e, t, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = t
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+16))
	j = e + q
	k = b - q
	l = q
	n = e
	e = j
	b = k
	r = l
	s = n
	goto e
b:
	return c
a:
	return 0
d:
	w = 0
	J = Fn3074(m, f, h, w, 64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = w
		goto b
	}
	if b == 0 {
		goto f
	}
	base.MemoryCopy(m, e, h, b)
f:
	g = 0
	L = Fn7396(m, l0, l3, l4, g, g, g, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
	goto b
	goto d
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var h, j, a, k, l, b, G, n, d, e, H, o, I, q, J, r i
	var s, t, w, x, y, f, g, z, A, K, B, C, D, E, F i
	if l1 != l2 {
		h = l2 - l1
		j = h & 3
		if u(l1-l2) <= 4294967292 {
			a = l1
			k = 0
			l = h & -4
			for {
				b = 4
				G = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
				n = k<<(uint(b)%32) + G
				d = 24
				e = 240
				H = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+1)), 0, 1))))
				o = (i(u(n)>>(uint(d)%32))&e^n)<<(uint(b)%32) + H
				I = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+2)), 0, 1))))
				q = (i(u(o)>>(uint(d)%32))&e^o)<<(uint(b)%32) + I
				J = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+3)), 0, 1))))
				r = (i(u(q)>>(uint(d)%32))&e^q)<<(uint(b)%32) + J
				s = r & -268435456
				t = i(u(s)>>(uint(d)%32)) | s ^ r
				w = a + b
				x = l + -4
				if x != 0 {
					a = w
					k = t
					l = x
					continue
				}
				break
				break
			}
			y = w
			f = t
		} else {
			y = l1
			f = 0
		}
		if j == 0 {
			F = f
		} else {
			g = y
			z = f
			A = j
			for {
				K = i(*S(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
				B = z<<4 + K
				C = B & -268435456
				D = i(u(C)>>24) | C ^ B
				E = A + -1
				if E != 0 {
					g = g + 1
					z = D
					A = E
					continue
				}
				break
				break
			}
			F = D
		}
		return F
	}
	return 0
}
func Fn8419(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, h, j, f, k, d, q, r, s, t, l, w, g, n, x i
	var y, z, A, c, C, D i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9688264
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+8))
	if o == e {
		n = e
		goto c
	}
	h = 0
	j = e
	f = h
	k = h
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j+f)), 0, 4)))
	if d == 0 {
		goto a
	}
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	m.T0[s].(func(*base.Module, i))(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
a:
	l = k + 1
	w = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+8))
	if u(l) < u((w-g)>>2) {
		j = g
		f = f + 4
		k = l
		goto d
	}
	n = g
c:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 155, 1))))
	if -1 < x {
		c = n
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+144))
	z = *I(p.Add(a, v(u(l0))+152))
	Fn9018(m, y, z&2147483647)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	c = A
f:
	if c == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = c
	if c != l0+20 {
		goto g
	}
	C = 0
	*B(p.Add(a, v(u(l0))+140)) = b(C)
	return l0
e:
	return 0
b:
	return l0
g:
	D = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, c, D-c)
	a = m.M
	goto b
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, h, j, k, e, l, n, o, q, f, r, s, t, w, x i
	var g, y, z, A i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l4 != 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == h {
		goto b
	}
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == k {
		goto c
	}
a:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if l2 == t {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l2 != w {
		goto g
	}
f:
	if l3 != 1 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
	return
h:
	f = *I(p.Add(a, u(l1)))
	if l0 == f {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = Fn9471(m, e, r)
	a = m.M
	if s != 0 {
		goto a
	}
	goto c
b:
	o = *I(p.Add(a, v(u(l1))+4))
	if l2 != o {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if q == 1 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+28)) = l3
	return
e:
	if l0 == c {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = Fn9471(m, e, l)
	a = m.M
	if n != 0 {
		goto h
	}
	goto b
g:
	*I(p.Add(a, v(u(l1))+20)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = l3
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	g = 1
	*I(p.Add(a, v(u(l1))+40)) = x + g
	y = *I(p.Add(a, v(u(l1))+36))
	if y != g {
		goto d
	}
	z = *I(p.Add(a, v(u(l1))+24))
	if z != 2 {
		goto d
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 1))) = b(A)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4))) = 4
	goto a
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, e, f, q, c, g, r, s, t, d i
	var h, k, l, w j
	n = m.G0
	b = n - 96
	m.G0 = b
	if 7 < u(l2) {
		goto c
	}
	if l3 == 0 {
		goto d
	}
c:
	o = m.G1
	e = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4))) = e
a:
	d = -1
b:
	m.G0 = b + 96
	return d
d:
	f = Fn9135(m, l0, 1, l1, b+32)
	a = m.M
	if f != 0 {
		q = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = f
		goto a
	}
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	g = Fn9120(m, l0, b+8)
	a = m.M
	if g != 0 {
		r = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4))) = g
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if s == 3 {
		goto e
	}
	h = 2
f:
	if u(l2) < 4 {
		goto g
	}
	k = h
h:
	l = k | base.I64_extend_i32_u(l2<<5&64)
	w = *J(p.Add(a, v(u(b))+24))
	if l&w == l {
		d = c
		goto b
	}
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = 2
	goto a
e:
	h = 16384
	goto f
g:
	k = 0
	goto h
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var x u
	a := m.M
	var y, f, z, j, A, l, C, n, o, g, D, E, F, G, J, d i
	var q, K, L, r, N, O, P, Q, e, R, c, S, T, V, s, W i
	var X, t, Y, h, Z, aa, w, ab, ac i
	_, _ = O, aa
	y = m.G0
	f = y - 16
	m.G0 = f
	z = 1
	j = f + 12
	A = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A+376)), 0, 4)))
	if j == 0 {
		goto e
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = C
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 1))) = b(z)
	Fn9501(m, 17643840)
	a = m.M
	if l0 == 0 {
		goto f
	}
	n = 31
	o = Fn9462(m, l0, 0, n)
	a = m.M
	if o != 0 {
		goto g
	}
	g = n
h:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, i(17643856), l0, g)
i:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17643856, 1))) = b(D)
j:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 14761852, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, 0, 17643888, 4))) = l1
	if l1&8 == F {
		goto a
	}
	G = *I(p.Add(a, k[4]))
	if -1 < G {
		goto a
	}
	J = m.G0
	d = J - 32
	m.G0 = d
	q = Fn9172(m, 3, 2, 17, d+28)
	a = m.M
	if q == 0 {
		goto k
	}
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+28)), 0, 4))) = q
	e = -1
b:
	m.G0 = d + 32
	*I(p.Add(a, k[4])) = e
	if e < 0 {
		goto a
	}
	R = m.G0
	c = R - 112
	m.G0 = c
	base.MemoryFill(m, c+2, i(0), i(110))
	S = i(*H(p.Add(a, base.MemoryEA(m, 9719960, 0, 2))))
	if S&65535 != 3 {
		goto l
	}
	T = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(T)
	base.MemoryCopy(m, c+4, i(9719962), i(10))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(V)
	s = Fn9182(m, e, c+2)
	a = m.M
	if s != 0 {
		goto m
	}
n:
	m.G0 = c + 112
a:
	t = 17643840
	Y = *I(p.Add(a, base.MemoryEA(m, 17643840, 0, 4)))
	if -1 < Y {
		goto c
	}
o:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, k[5]))
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(h), base.Ui32(h+2147483647)))
	if h != Z {
		goto o
	}
	if h == -2147483647 {
		goto c
	}
	aa = Fn9368(m, t, 1)
	a = m.M
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if 2 < u(w) {
		goto p
	}
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 36, 1))) = b(w)
p:
	m.G0 = f + 16
	return
f:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 17643856, 1))) = b(E)
	goto j
g:
	g = o - l0
	goto h
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	r = Fn9163(m, L, 1)
	a = m.M
	if r != 0 {
		N = *I(p.Add(a, v(u(d))+28))
		O = Fn9096(m, N)
		a = m.M
		P = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(P+28)), 0, 4))) = r
		e = -1
		goto b
	}
	Q = *I(p.Add(a, v(u(d))+28))
	e = Q
	goto b
d:
	goto n
l:
	X = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(X+28)), 0, 4))) = 65535
	goto d
m:
	W = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+28)), 0, 4))) = s
	goto d
}
func Fn9495(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, t, l, d, w, h, n, x, y, o, c, e, f, g, z, A i
	var C, D, E, F i
	var q, r, s, G j
	k = 0
	t = m.G0
	l = 16
	d = t - l
	m.G0 = d
	w = m.G0
	h = w - l
	m.G0 = h
	n = Fn9115(m, k, 1, h+8)
	a = m.M
	if n == k {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
		q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		r = 1000000000
		s = base.I64_div_u_s(q, r)
		*J(p.Add(a, u(d))) = s
		G = q - s*r
		*U(p.Add(a, v(u(d))+8)) = u(G)
	} else {
		x = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(x+28)), 0, 4))) = n
	}
	m.G0 = h + 16
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = 4
	c = y*65537 ^ (i(u(d)>>(uint(o)%32)) + l0)
	e = 15
	f = 32
	g = 65
	z = i(u(c)>>25)&e | i(u(c)>>24)&f + g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(z)
	A = i(u(c)>>20)&e | i(u(c)>>19)&f + g
	*B(p.Add(a, v(u(l0))+4)) = b(A)
	C = i(u(c)>>(uint(e)%32))&e | i(u(c)>>14)&f + g
	*B(p.Add(a, v(u(l0))+3)) = b(C)
	D = i(u(c)>>10)&e | i(u(c)>>9)&f + g
	*B(p.Add(a, v(u(l0))+2)) = b(D)
	E = i(u(c)>>5)&e | i(u(c)>>(uint(o)%32))&f + g
	*B(p.Add(a, v(u(l0))+1)) = b(E)
	F = c&e | c<<1&f + g
	*B(p.Add(a, u(l0))) = b(F)
	m.G0 = d + 16
	return l0
}
func Fn9777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, o, q, g, h, c, j, d, b, e, r, k, l, n, s i
	f = 2147483639
	if u(f-l1) < u(l2) {
		goto d
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	q = *I(p.Add(a, u(l0)))
	if 1073741810 < u(l1) {
		d = f
		goto e
	}
	g = l2 + l1
	h = l1 << 1
	if u(h) < u(g) {
		goto f
	}
	c = h
g:
	if u(c) < 11 {
		goto h
	}
	j = c | 7 + 1
i:
	d = j
e:
	if o < 0 {
		goto j
	}
	b = l0
k:
	e = Fn9012(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, e, b, l4)
b:
	k = l5 + l4
	if l3 == k {
		goto c
	}
	l = l3 - k
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, e+l4+l6, b+l4+l5, l)
c:
	n = l1 + 1
	if n == 11 {
		goto l
	}
	Fn9018(m, b, n)
	a = m.M
l:
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+8)) = d | -2147483648
	return
d:
	Fn9654(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = g
	goto g
h:
	j = 11
	goto i
j:
	b = q
	goto k
a:
	return
}
func Fn9991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, e, f, o, q, r, s, t, w, x, y, z, d, A, g i
	var h, C, D, k, E, F, G, H, K, L, N, O, P, Q, l, R i
	var S i
	var T, U j
	_, _ = F, O
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if e == f {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	r = Fn9471(m, o, q)
	a = m.M
	if r != 0 {
		goto e
	}
d:
	s = *I(p.Add(a, u(l2)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l2, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
f:
	if d == 0 {
		goto b
	}
	if d == c {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if A != 1 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, u(c)))
	if u(g) < u(h) {
		goto c
	}
	C = *I(p.Add(a, v(u(c))+4))
	if u(h+C) <= u(g) {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if D != 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(d))+12)) = k
	E = *I(p.Add(a, v(u(d))+4))
	F = Fn28751(m, d, E, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 2 {
		goto g
	}
	O = Fn28758(m, c, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
e:
	y = Fn11996(m, e, l2, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto f
	}
a:
	return
b:
	return
g:
	if d == c {
		goto h
	}
	Q = i(*B(p.Add(a, v(u(c))+16)))
	if Q != 1 {
		goto i
	}
	l = 0
	*I(p.Add(a, v(u(c))+12)) = l
	*B(p.Add(a, v(u(c))+16)) = b(l)
	R = *I(p.Add(a, u(c)))
	Fn9058(m, R)
	a = m.M
	*J(p.Add(a, u(c))) = 0
i:
	S = 0
	*B(p.Add(a, v(u(c))+16)) = b(S)
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = U
h:
	goto b
	goto b
}
func Fn10617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, l, n, o, q, r, s, t, w, x, d, y, z, A i
	var B, e i
	var f j
	c = l2
	g = m.G0
	b = g - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 16 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c<<3+i(k[7]))), 0, 4)))
	Fn52178(m, r, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = b + 64
	return e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*I(p.Add(a, v(u(b))+48)) = -1
	*H(p.Add(a, v(u(b))+56)) = h(c)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c<<3+i(k[6]))), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = t
	f = 4294967784
	*J(p.Add(a, v(u(b))+40)) = f
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 300, 4)))
	*J(p.Add(a, v(u(b))+32)) = f
	d = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, b+32, 6, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		e = d
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = l1
	z = *I(p.Add(a, v(u(b))+60))
	*I(p.Add(a, v(u(b))+20)) = z
	A = *I(p.Add(a, v(u(b))+52))
	Fn52178(m, A, 0, b+16)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = d
		goto b
	}
a:
	return 0
}
func Fn10712(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var t, e, f, w, x, g, k, y, z, l, n, A, C, o, q, D i
	var E, r, b, c, F i
	var s, d j
	_, _, _, _ = w, y, A, D
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if t != 1 {
		goto e
	}
	if -1 < l1 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	e = 0
	f = 1
	w = Fn10626(m, l0, f, 1264, f, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = e
	c = 3
a:
	F = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(b)
	return c
d:
	b = r
	c = 0
	goto a
e:
	if l2 != 0 {
		goto f
	}
	s = l1
g:
	if l1 < 0 {
		goto h
	}
	d = l1
i:
	if -32769 < d {
		goto j
	}
	l = 1
	n = 0
	A = Fn10626(m, l0, l, 1264, l, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = 32768
	c = 3
	goto a
c:
	if v(l1) < 65536 {
		goto k
	}
	g = 1
	k = 0
	y = Fn10626(m, l0, g, 1264, g, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = 65535
		c = 3
		goto a
	}
b:
	return 0
k:
	r = base.I32_wrap_i64(l1)
	goto d
j:
	if d < 32768 {
		goto l
	}
	o = 1
	q = 0
	D = Fn10626(m, l0, o, 1264, o, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = 32767
	c = 3
	goto a
f:
	s = 65536
	goto g
h:
	d = s
	goto i
l:
	r = base.I32_wrap_i64(d)
	goto d
}
func Fn10785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, h, t, b, j, e, k, w, x, f, y, z, g i
	var d, A, B, l, n, C, D, c i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r + -7
	if 5 < u(h) {
		b = -2
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 9781084, 4)))
	b = t
c:
	j = 1
	e = l2 & j
	if e == 0 {
		goto d
	}
	k = 1
	w = Fn10786(m, l0, k, 1265, l1, b, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = j
		goto b
	}
d:
	if l2&42 != 0 {
		goto e
	}
	g = e
f:
	if l2&4 != 0 {
		goto g
	}
	l = g
h:
	if l2&17 != 16 {
		goto i
	}
	n = 1
	C = Fn10786(m, l0, 0, 1265, l1, b, l^n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = n
		goto b
	}
i:
	c = 0
b:
	return c
a:
	return 0
e:
	f = 1
	y = Fn10786(m, l0, f, 1264, l1, b, base.B2i32(e == 0))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = f
		goto b
	}
	g = f
	goto f
g:
	d = 1
	A = Fn10786(m, l0, d, 1299, l1, b, g^d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = d
		goto b
	}
	l = d
	goto h
}
func Fn10905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, d, o, c, q, r, s, t, g, w, x, y, z, h, j, A i
	var C, k, l, D, E, n, F, e, G, H, b i
	_, _, _ = A, D, G
	f = 0
	if u(l2) <= u(l1) {
		b = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	o = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	if d == 15060140 {
		g = l1
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, d, l1, l2, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l1 + s
d:
	if u(l2) <= u(g) {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6244, 4)))
	if w == 0 {
		b = 4
		goto a
	}
	x = *I(p.Add(a, v(u(c))+1024))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1042, 1))))
	if y != 0 {
		goto c
	}
	z = i(*B(p.Add(a, v(u(c))+1434)))
	if z&96 == 0 {
		goto c
	}
	h = 1
	j = 0
	A = Fn10626(m, l0, h, 1406, h, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return 4
a:
	return b
b:
	return 0
e:
	if l3 == 0 {
		b = f
		goto a
	}
	n = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6244, 4)))
	if F == 0 {
		b = n
		goto a
	}
	e = 0
	G = Fn10626(m, l0, e, 1265, 1, e, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	b = n
	goto a
c:
	k = 1
	l = 0
	D = Fn10626(m, l0, k, 1265, k, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return 4
}
func Fn11614(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, d, o, q, f, r, s, t, w, e, x, y, z, A i
	var C, D, E, F i
	var G, g, h j
	l = m.G0
	c = l - 16
	m.G0 = c
	n = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 208, 4)))
	f = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
	if f != 0 {
		goto c
	}
	h = 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	z = x & (y ^ -1)
	*B(p.Add(a, u(e))) = b(z)
a:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 16
		return
	}
b:
	return
c:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6326, 1))) = b(s)
	g = *J(p.Add(a, v(u(d))+v(k[8])))
	t = *I(p.Add(a, base.MemoryEA(m, v(u((6-f)<<3)), 14720976, 4)))
	w = base.I32_rem_s(base.I32_wrap_i64(g), t)
	h = g - base.I64_extend_i32_s(w)
	goto d
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if A != 1 {
		goto a
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(C)
	goto a
}
func Fn11627(m *base.Module, l0 int32) int32 {
	e := m.M
	var g, h, j, d, k, o, q, a, f, b, c, l, n i
	g = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		return 0
	}
	h = *I(p.Add(e, u(l0)))
	j = h + g
	d = h
	k = 0
c:
	o = i(*B(p.Add(e, base.MemoryEA(m, v(u(d)), 0, 1))))
	if o != 37 {
		f = d
		goto b
	}
	if d == j+-1 {
		f = d
		goto b
	}
	q = i(*B(p.Add(e, base.MemoryEA(m, v(u(d)), 1, 1))))
	a = d + 1
	switch q + -68 {
	case 0, 20, 21, 52:
		goto d
	default:
		f = a
	case 4, 39:
		goto e
	case 5, 15, 17, 18, 31, 32, 33, 36, 37, 40, 41, 44, 47, 49, 50, 53:
		goto f
	case 9, 19:
		b = a
		c = 64
		goto a
	case 16:
		goto g
	case 29, 30:
		goto h
	case 34:
		goto i
	case 38:
		goto j
	case 46:
		goto k
	}
b:
	b = f
	c = 1
a:
	l = c + k
	n = b + 1
	if n != j {
		d = n
		k = l
		goto c
	}
	return l
i:
	b = a
	c = 6
	goto a
g:
	b = a
	c = 8
	goto a
k:
	b = a
	c = 11
	goto a
e:
	b = a
	c = 7
	goto a
f:
	b = a
	c = 2
	goto a
j:
	b = a
	c = 3
	goto a
h:
	b = a
	c = 32
	goto a
d:
	b = a
	c = 4
	goto a
}
func Fn12062(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var e, n, c, o, q, d, r, f, s, g, t, w, x, y, h, z i
	var A, k, C i
	var D, E, l j
	e = 0
	n = m.G0
	c = n - 784
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(e)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, u(c))) = c + 17
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	d = m.T0[q].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	if f != 0 {
		l = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+4))
	D = Fn13014(m, s, g, g+t, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = D
b:
	A = i(*B(p.Add(a, v(u(c))+16)))
	if A != 1 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+12)) = k
	*B(p.Add(a, v(u(c))+16)) = b(k)
	C = *I(p.Add(a, u(c)))
	Fn9058(m, C)
	a = m.M
c:
	m.G0 = c + 784
	return l
a:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if y != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+12)) = h
	*B(p.Add(a, v(u(c))+16)) = b(h)
	z = *I(p.Add(a, u(c)))
	Fn9058(m, z)
	a = m.M
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return 0
}
func Fn12941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, r, s, f, t, e, w, g, x, k, y, z, A, C, D, l i
	var n, E, F, G, K, L, N, O, o, P, Q, R, S i
	var c, q, T, U j
	_ = A
	d = 0
	r = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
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
		goto b
	}
	g = 3
c:
	*I(p.Add(a, v(u(l0))+52)) = g
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = q
	x = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	*I(p.Add(a, v(u(k))+8)) = l0
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(z)
	*I(p.Add(a, u(l0))) = 9947380
	*J(p.Add(a, v(u(l0))+112)) = 0
	A = Fn28760(m, l0+24, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 15
	*B(p.Add(a, v(u(l0))+98)) = b(D)
	*I(p.Add(a, v(u(l0))+52)) = l6
	*I(p.Add(a, v(u(l0))+48)) = l5
	*I(p.Add(a, v(u(l0))+44)) = l4
	l = *I(p.Add(a, v(u(l0))+32))
	n = *I(p.Add(a, v(u(l0))+24))
	E = *I(p.Add(a, v(u(l0))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i) i)(m, l, n, n+E)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Q = 7937
	*H(p.Add(a, v(u(l0))+103)) = h(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	S = 1
	*B(p.Add(a, v(u(l0))+64)) = b(S)
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+56)) = U
	*I(p.Add(a, v(u(l0))+80)) = R * K
	return l0
b:
	g = e
	goto c
a:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if O != 1 {
		goto d
	}
	o = 0
	*I(p.Add(a, v(u(l0))+36)) = o
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	P = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, P)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
d:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return 0
}
func Fn13013(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, l, c, n, o, d, q, r, f, s, t, w, x, y, g, z i
	var A, h, C i
	var D, E, k j
	e = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(e)
	*I(p.Add(a, v(u(c))+20)) = 22
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*I(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, v(u(c))+8)) = c + 25
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	d = m.T0[o].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	k = 0
c:
	A = i(*B(p.Add(a, v(u(c))+24)))
	if A != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+20)) = h
	*B(p.Add(a, v(u(c))+24)) = b(h)
	C = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, C)
	a = m.M
d:
	m.G0 = c + 48
	return k
a:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if y != 1 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(c))+20)) = g
	*B(p.Add(a, v(u(c))+24)) = b(g)
	z = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, z)
	a = m.M
e:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return 0
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, u(d)))
	s = *I(p.Add(a, v(u(d))+4))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	D = Fn13014(m, r, f, f+s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = D
	goto c
}
func Fn13048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, e, J, K, l, L, n, b, N, O, P, Q, o i
	var R, q, r, S, T, s, t, f, j, U, V, d, W, X, Y, g i
	var k, w, Z, aa, ab, ac, ad, ae, x, y, af, z, ag, A, C, D i
	var ah, ai, aj, ak, al, h i
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if F != G {
		h = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 104, 2))))
	l = 0
	L = m.G0
	n = 32
	b = L - n
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 120, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e + n
	Fn13918(m, b+12, b+28)
	a = m.M
	o = *I(p.Add(a, v(u(b))+16))
	R = *I(p.Add(a, v(u(b))+28))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if o == q {
		k = l
		goto c
	}
	r = *I(p.Add(a, v(u(b))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	s = S + T<<2
	t = *I(p.Add(a, v(u(b))+24))
	f = o
	j = K - Q
d:
	if j != 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(f)>>6)&67108860)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+f&255<<2)), 0, 4)))
	k = V
c:
	m.G0 = b + 32
	w = 0
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	ab = Fn23985(m, aa, k, e+32, c+12, c+8, c+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		h = w
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ad == 0 {
		goto f
	}
	ae = *I(p.Add(a, v(u(c))+8))
	y = ae
g:
	af = *I(p.Add(a, v(u(e))+364))
	z = Fn9798(m, 164)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if z == 0 {
		h = w
		goto a
	}
	A = 2
	C = af + y<<(uint(A)%32)
	D = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 4)))
	aj = *I(p.Add(a, v(u(c))+4))
	ak = Fn13049(m, z, e+256, C, D, D, ai, base.B2i32(aj == A))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	h = ak
a:
	m.G0 = c + 16
	return h
h:
	k = l
	goto c
e:
	d = f + 1
i:
	if t != d {
		goto j
	}
	g = t
k:
	*I(p.Add(a, v(u(b))+16)) = g
	if g != q {
		f = g
		j = j + -1
		goto d
	}
	goto h
l:
	g = d + 0
	goto k
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(d)>>6)&67108860)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+d&255<<2)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 109, 1))))
	if Y != 0 {
		d = d + 1
		goto i
	}
	goto l
b:
	return 0
f:
	x = 0
	*I(p.Add(a, v(u(c))+8)) = x
	y = x
	goto g
}
func Fn13068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, d, o, q, e, r, f, s, t, w, x, g, y, h i
	var z, k, A i
	var C j
	l = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(l)
	d = 36
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = f
	h = f
c:
	z = i(*B(p.Add(a, v(u(c))+28)))
	if z != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
d:
	m.G0 = c + 80
	return h
a:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if x != 1 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, y)
	a = m.M
e:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
b:
	s = Fn27276(m, e, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
	goto c
}
func Fn13073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, d, n, o, e, q, r, s, t, w, f, x, g, y i
	var h, z i
	var A j
	k = 0
	l = m.G0
	c = l - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	d = 36
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	g = 1
c:
	y = i(*B(p.Add(a, v(u(c))+28)))
	if y != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
d:
	m.G0 = c + 80
	return g
a:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if w != 1 {
		goto e
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	x = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, x)
	a = m.M
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn27293(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto c
}
func Fn13187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, d, k, e j
	var s, l, f, t, w, g, x, n, c, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = f
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		n = g
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = c
	*I(p.Add(a, v(u(l0))+144)) = 9
	*B(p.Add(a, v(u(l0))+132)) = b(c)
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+124)) = 15060140
	e = 0
	*J(p.Add(a, v(u(l0))+116)) = e
	*I(p.Add(a, v(u(l0))+112)) = 9923240
	*I(p.Add(a, u(l0))) = 9922560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = e
	*B(p.Add(a, v(u(l0))+244)) = b(c)
	*J(p.Add(a, v(u(l0))+236)) = 1043677053171
	*H(p.Add(a, v(u(l0))+232)) = h(c)
	*B(p.Add(a, v(u(l0))+148)) = b(c)
	*J(p.Add(a, v(u(l0))+136)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = c
	*J(p.Add(a, v(u(l0))+280)) = e
	*I(p.Add(a, v(u(l0))+152)) = l0 + 156
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+256)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+264)), 0, 1))) = b(c)
	o = 1
	*B(p.Add(a, v(u(l0))+105)) = b(o)
	*I(p.Add(a, v(u(l0))+60)) = o
	*I(p.Add(a, v(u(l0))+56)) = 1016608
	return l0
}
func Fn13288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, h, k, e, l, n, o, q, f, r, s, t, w, x, y i
	var z, A, C, E i
	var F d
	var G j
	_, _, _, _ = h, n, s, w
	g = m.G0
	c = g - 64
	m.G0 = c
	if l3&512 == 0 {
		goto d
	}
	h = Fn28764(m, l2, 1016608, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = c + 64
	return
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if e == 0 {
		goto e
	}
	l = Fn9478(m, e)
	a = m.M
	n = Fn28764(m, l2, e, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
e:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	f = 20
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 32
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	r = i(*B(p.Add(a, v(u(l0))+104)))
	s = Fn28754(m, c+12, F, r, 15060140)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = Fn28763(m, l2, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	C = i(*B(p.Add(a, v(u(c))+28)))
	if C != 1 {
		goto a
	}
	E = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, E)
	a = m.M
	goto a
c:
	y = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if z != 1 {
		goto f
	}
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
}
func Fn13401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, e, y, z, A, C, D, E, f, g, F, h, G, H i
	var k, d i
	var b, l, n, o, q, r, s, t j
	w = m.G0
	c = w - 16
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if x != 0 {
		goto d
	}
	e = 0
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 672, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		d = e
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+106)))
	if D&1 == 0 {
		goto c
	}
	d = e
a:
	m.G0 = c + 16
	return d
c:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	l = 56
	n = 65280
	o = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = b<<(uint(l)%64) | b&n<<(uint(o)%64) | (b&q<<(uint(r)%64) | b&s<<(uint(t)%64)) | (j(v(b)>>(uint(t)%64))&s | j(v(b)>>(uint(r)%64))&q | (j(v(b)>>(uint(o)%64))&n | j(v(b)>>(uint(l)%64))))
	g = 8
	F = *I(p.Add(a, v(u(l0))+80))
	h = i(u(F+7) >> 3)
	G = Fn28764(m, l1, c+g-h+g, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto e
	}
	k = l1
f:
	d = k
	goto a
d:
	E = i(*B(p.Add(a, v(u(l0))+106)))
	if E != 0 {
		d = 0
		goto a
	}
	goto c
b:
	return 0
e:
	k = f
	goto f
}
func Fn13835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, f, g, d, e, q, h, r, s, t, j, w, x, y, k i
	var z, A, B, l, C, D, E, n, c i
	_, _ = x, D
	o = m.G0
	b = o - 16
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if f == 0 {
		goto c
	}
	g = l2 + 256
	d = f
e:
	e = Fn9798(m, 164)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l4 == 0 {
		goto f
	}
	h = 1
	if e == 0 {
		c = h
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	s = Fn13330(m, e, g, r, 1016759)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = Fn13873(m, l1, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	if j == 0 {
		c = h
		goto b
	}
	x = Fn13836(m, l0+92, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, u(d)))
	if n != 0 {
		d = n
		goto e
	}
c:
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
f:
	k = 1
	if e == 0 {
		c = k
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	A = Fn13330(m, e, g, z, 1016741)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = Fn13873(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
	if l == 0 {
		c = k
		goto b
	}
	D = Fn13836(m, l0+108, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, o, q, r, h, s, t, w, x, y, z, A, C, c, j i
	var D, E, F, G, H, J, K, L, N, O, P, k, l, e, d, f i
	var Q i
	_ = N
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(o != g))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 204, 4)))
	h = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	e = 2
	d = t
	f = h
c:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))) = b(Q)
	*B(p.Add(a, v(u(d))+1689)) = b(e)
	return f
d:
	w = i(*B(p.Add(a, v(u(l0))+464)))
	if w != 1 {
		c = g
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+276))
	z = Fn28181(m, l1, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(l0))+464)) = b(C)
	c = z
e:
	j = *I(p.Add(a, v(u(l0))+8))
	if c != 0 {
		goto b
	}
	D = i(*B(p.Add(a, v(u(l0))+177)))
	if D&1 != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if E == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 248, 4)))
	m.T0[H].(func(*base.Module, i, i))(m, l0, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+468))
	L = *I(p.Add(a, v(u(l0))+36))
	N = Fn28417(m, K, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *I(p.Add(a, v(u(l0))+8))
		k = 0
		e = k
		d = P
		f = k
		goto c
	}
a:
	return 0
b:
	if c != 0 {
		goto f
	}
	l = 0
g:
	e = l
	d = j
	f = c
	goto c
f:
	l = 2
	goto g
}
func Fn14741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, s, g, h, b, j, k, c, l, t, w, n, x, y, z i
	var A, C, o, q, r, D, E, F, G, J, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 300, 4)))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 372, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	b = h
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if j == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	c = k
g:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	if l == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+l<<2+-4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 168, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 252 {
		goto e
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if C&2 == 0 {
		d = -12
		goto c
	}
	*I(p.Add(a, u(l1))) = 16384
	return -12
c:
	return d
a:
	r = Fn14740(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 512, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = G
	goto c
d:
	q = b + 112
	if u(q) < u(h+g*112) {
		b = q
		goto f
	}
	goto a
e:
	o = c + 24
	if u(o) < u(k+j*24) {
		c = o
		goto g
	}
	goto d
b:
	return 0
}
func Fn14831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, k, e, l, n, g, o, q, r, s, t, h, w, x, y i
	var z, j, A, C, D, E, F, G, H, J, K, L, d i
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k != 0 {
		d = f
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	if e != 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	if l != 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4)))
	if n == 0 {
		d = f
		goto b
	}
e:
	g = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch o + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		d = g
	}
b:
	return d
f:
	d = 0
	goto b
a:
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(L)
	goto f
c:
	K = *I(p.Add(a, v(u(l2))+4))
	if K == 0 {
		d = g
		goto b
	}
	goto f
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	if j == 0 {
		goto a
	}
	A = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, v(u(l2))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	H = m.T0[j].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, A, C, D, E, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if H == 0 {
		goto a
	}
	goto c
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4)))
	if h == 0 {
		goto a
	}
	w = *I(p.Add(a, u(l2)))
	x = *I(p.Add(a, v(u(l2))+4))
	y = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		goto c
	}
	goto a
g:
	if e == 0 {
		goto a
	}
	q = *I(p.Add(a, u(l2)))
	r = *I(p.Add(a, v(u(l2))+4))
	s = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == 0 {
		goto a
	}
	goto c
d:
	return 0
}
func Fn15195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, g, k, l, t, n, o, q, c, r, s, w, x, d, e i
	var f, y i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if h&16 == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+44))
	g = *I(p.Add(a, v(u(l1))+24))
	if u(g) <= u(j) {
		k = j
		goto d
	}
	*I(p.Add(a, v(u(l1))+44)) = g
	k = g
d:
	n = k
	o = l1 + 20
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = n - q
	if 2147483640 <= u(c) {
		goto f
	}
	if u(c) < 11 {
		goto g
	}
	r = c | 7
	s = Fn9012(m, r+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r + -2147483647
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+4)) = c
	d = s
h:
	if c == 0 {
		e = d
		f = c
		goto a
	}
	base.MemoryCopy(m, d, q, c)
	e = d
	f = c
a:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))) = b(y)
	return
c:
	if h&8 == 0 {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(l)
		e = l0
		f = l
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+16))
	n = t
	o = l1 + 8
	goto e
f:
	Fn9654(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	if c != 0 {
		d = l0
		goto h
	}
	e = l0
	f = 0
	goto a
b:
	return
}
func Fn15429(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, g, c, h, k, l, n, o, e, f, q, r, s, t, w i
	var x, y, z, A j
	_ = o
	d = m.G0
	b = Fn9012(m, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9962980
	*I(p.Add(a, v(u(b))+4)) = 9962960
	*I(p.Add(a, u(b))) = 9962936
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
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
	*I(p.Add(a, v(u(b))+8)) = 9962920
	*I(p.Add(a, v(u(b))+4)) = 9962900
	*I(p.Add(a, u(b))) = 9962876
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	e = 24
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = z
	f = 8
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
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	o = Fn8959(m, b+4)
	a = m.M
	Fn9018(m, b, 32)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
d:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn16613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, e, f, w, x, c, y, h, d, k, z, g, l i
	var A, n, o, B, C, D, E, F, G, H, J, K, q, L i
	var N j
	_, _, _, _ = B, E, G, J
	r = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto b
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 * 1120
	if u(t-e) < u(f) {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
d:
	if c != 0 {
		goto e
	}
	return 1
b:
	return 0
c:
	w = Fn52150(m, b, f)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto d
	}
a:
	return 0
e:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto f
	}
	h = 0
	d = h
	k = h
g:
	z = *I(p.Add(a, v(u(l0))+4))
	g = z + d
	l = Fn18641(m, c+d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 560
	o = g + n
	B = Fn18641(m, l+n, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	G = Fn18643(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn18643(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = k + 1
	L = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(L) {
		d = d + 1120
		k = q
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto b
h:
	D = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	E = Fn18643(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn16805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, e, w, x, b, y, f, g, z i
	var A, c, C, D, E, F, G, d, h, H, J i
	var K j
	_ = s
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if k != 2 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	K = m.T0[n].(func(*base.Module, i) j)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+106)))
	if q != 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+107)))
	s = Fn28753(m, l1, K, r, 15060140)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return l1
b:
	return 0
c:
	e = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4)))
	b = m.T0[x].(func(*base.Module, i, i, i) i)(m, e, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+g+-1)), 0, 1))))
	if z != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+80))
	c = A + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(c) < u(C) {
		d = c
		h = f
		goto e
	}
	D = Fn28750(m, b, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+80))
	G = *I(p.Add(a, u(b)))
	d = F + -1
	h = G
e:
	if d == 0 {
		goto f
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	base.MemoryFill(m, h, H, d)
f:
	*I(p.Add(a, v(u(b))+8)) = 15060140
	J = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(b))+4)) = J + -1
	return b
a:
	return 0
d:
	*I(p.Add(a, v(u(b))+4)) = g + -1
	return b
}
func Fn17339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, c, f, k, l, n, d, o, q, g, r, h, s, t, w, x i
	var e, y, z, A i
	_ = s
	j = m.G0
	c = j - 32
	m.G0 = c
	f = Fn17338(m, l0, l1, l2, l3, l4, l5, 0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<2)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		goto a
	}
	d = Fn52206(m, 8, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9755556
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(r)
	*B(p.Add(a, v(u(c))+4)) = b(g)
	*I(p.Add(a, u(c))) = d
e:
	s = Fn28887(m, l5, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(c))+24)))
	if w != 1 {
		goto a
	}
	x = i(*B(p.Add(a, v(u(c))+4)))
	if x&1 != 0 {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return f
b:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(h)
	*I(p.Add(a, u(c))) = 0
	*B(p.Add(a, v(u(c))+4)) = b(h)
	goto e
}
func Fn17831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, l, n, o, e, q, r, c, s, t, w, f, x, y, d i
	var z, k, A, g i
	var B, C j
	_, _ = q, x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h&1 == 0 {
		goto c
	}
	b = Fn9012(m, 24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10038632
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = e
	if e == 17640232 {
		goto d
	}
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
d:
	B = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	r = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = b
	g = b
b:
	*I(p.Add(a, v(u(l0))+36)) = g
	return
c:
	if h&8 == 0 {
		goto e
	}
	c = Fn9012(m, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10038720
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = w
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = f
	if f == 17640232 {
		goto f
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
f:
	C = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l1
	y = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = c
	g = c
	goto b
a:
	return
e:
	d = Fn9012(m, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l1
	*I(p.Add(a, u(d))) = 10038812
	*I(p.Add(a, v(u(k))+4)) = d
	g = d
	goto b
}
func Fn17916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, c, l, r, d, s, n, f, t, w, g, e, x, y, z i
	var A, B, C, D, E, F, G, K, L, N, O, P, Q, R, S, o i
	var T, U, V i
	var k, W j
	_, _, _, _, _ = E, K, O, Q, U
	q = m.G0
	b = q - 32
	m.G0 = b
	c = l0 + 144
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	r = *I(p.Add(a, u(c)))
	if r == 0 {
		g = l
		goto b
	}
	d = l
c:
	s = Fn17936(m, l1, d)
	a = m.M
	if s != 0 {
		g = d
		goto b
	}
	n = 48
	f = d + n
	t = *I(p.Add(a, v(u(c))+16))
	w = *I(p.Add(a, u(c)))
	if f != t+w*n {
		d = f
		goto c
	}
	g = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	y = *I(p.Add(a, v(u(l0))+144))
	if e != x+y*48 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+4))
	Fn17920(m, c, l1, l2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
d:
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 2))))
	if B != 3 {
		o = e
		goto f
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = k
	*J(p.Add(a, u(b))) = k
	C = 4
	*H(p.Add(a, v(u(b))+22)) = h(C)
	D = *I(p.Add(a, v(u(l0))+4))
	E = Fn17727(m, b, e+24, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(b))+28))
	O = Fn17672(m, N+24, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn17561(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+28))
	o = S
f:
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn17727(m, o+24, l2, T)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto e
	}
a:
	return
g:
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn17561(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn18251(m *base.Module, l0 int32) int64 {
	a := m.M
	var q, A, c, C, D, r, E, F, l, G, H, K, s, L, f, g i
	var N, O, d, h, P, Q, R, n, o, S, T, t, U, w, V, e i
	var W, x, X i
	var y, Y, z j
	q = 0
	y = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(C)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = y
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 144, 4)))
	l = m.T0[F].(func(*base.Module, i, i) i)(m, r, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if l == 0 {
		z = y
		goto e
	}
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	O = m.G0
	d = O - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	*I(p.Add(a, v(u(d))+8)) = f
	h = 1
	switch N + -32 {
	case 0:
		goto f
	default:
		e = h
	case 4:
		goto b
	case 6:
		goto g
	}
a:
	m.G0 = d + 16
	z = base.I64_extend_i32_u(e ^ 1)
e:
	W = i(*B(p.Add(a, v(u(c))+28)))
	if W != 1 {
		goto h
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	X = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, X)
	a = m.M
h:
	m.G0 = c + 32
	return z
d:
	H = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if K != 1 {
		goto i
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	L = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, L)
	a = m.M
i:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	return 0
c:
	e = 0
	goto a
b:
	n = 1
	o = -16
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[9]))), 0, 4)))
	T = Fn65746(m, S, d+12, f)
	a = m.M
	if T != 0 {
		e = n
		goto a
	}
	t = *I(p.Add(a, v(u(d))+12))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if U != 45 {
		e = n
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = t + 1
	w = o + 4
	if w != 0 {
		o = w
		goto j
	}
	V = Fn65746(m, 6, d+12, f)
	a = m.M
	if V != 0 {
		e = n
		goto a
	}
	goto c
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Q != 123 {
		e = h
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	if R != 125 {
		e = h
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = g + 1
	goto b
f:
	P = Fn65746(m, 16, d+12, f)
	a = m.M
	if P == 0 {
		goto c
	}
	e = h
	goto a
}
func Fn18580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, d, f, j, k, l, n, o, q, r, s, t, c i
	e = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 42 < d {
		goto f
	}
	switch d + -1 {
	case 0:
		goto g
	case 1:
		c = e
		goto a
	case 2:
		goto h
	default:
	}
	if d == 9 {
		goto b
	}
	if d == 37 {
		goto b
	}
	c = e
a:
	m.G0 = b + 16
	return c
d:
	c = 1
	goto a
b:
	s = Fn18593(m, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = s
	goto a
e:
	if d == 43 {
		goto d
	}
	if d != 64 {
		c = e
		goto a
	}
	goto b
i:
	if i(1)<<(uint(f)%32)&100675585 != 0 {
		goto d
	}
	goto e
h:
	l = Fn18593(m, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		c = e
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+1024))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1048, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 2))))
	c = base.B2i32(r&423 != 0)
	goto a
g:
	j = Fn18593(m, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = j
	goto a
f:
	f = d + -90
	if u(f) <= 26 {
		goto i
	}
	goto e
c:
	return 0
}
func Fn18642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, f, g, r, c, s, h, d, t, k, l, n i
	var w, x, y, z, e j
	_, _ = o, t
	o = Fn13941(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 344
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = w
	g = 336
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 352, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8))) = z
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 1))) = b(r)
	c = l0 + 360
	Fn52066(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = l1 + 360
	base.MemoryCopy(m, c, h, i(180))
	d = *I(p.Add(a, v(u(l0))+456))
	t = base.B2i32(d == 2)
	if d == 2 {
		goto b
	}
	k = 20
c:
	*I(p.Add(a, v(u(l0))+412)) = c + k
	if d == 2 {
		goto d
	}
	l = 16
e:
	*I(p.Add(a, v(u(l0))+408)) = c + l
	base.MemoryFill(m, h, i(0), i(184))
	e = 0
	*J(p.Add(a, v(u(l1))+504)) = e
	*I(p.Add(a, v(u(l1))+492)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+512)), 0, 8))) = e
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+520)), 0, 1))) = b(n)
	*J(p.Add(a, v(u(l1))+524)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+532)), 0, 1))) = b(n)
	return l0
a:
	return 0
b:
	k = 44
	goto c
d:
	l = 40
	goto e
}
func Fn18665(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var k, l, n, c, o, q, e, f, r, s i
	var t j
	var w, x, y, g, z, A, C, h, E, F, b, G, H, K d
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	switch k {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
d:
	return
c:
	s = *I(p.Add(a, u(l1)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(l3))+16)) = base.F64_add(b, G)
	H = *D(p.Add(a, u(l3)))
	*D(p.Add(a, u(l3))) = base.F64_add(b, H)
	K = *D(p.Add(a, v(u(l3))+8))
	*D(p.Add(a, v(u(l3))+8)) = base.F64_add(b, K)
	goto d
b:
	r = *I(p.Add(a, u(l1)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 8)))
	h = base.F64_mul(l2, C)
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, u(l3))) = base.F64_add(h, E)
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(l3))+16)) = base.F64_add(h, F)
	return
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 97, 1))))
	if n != 0 {
		goto e
	}
	c = 8988
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1360, 8)))
	if base.F64_lt(base.F64_mul(l2, base.F64_convert_i32_s(q)), base.F64_convert_i64_u(t)) != 0 {
		goto g
	}
	e = 40
h:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	f = *I(p.Add(a, u(l1)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*D(p.Add(a, v(u(l3))+24)) = base.F64_add(x, base.F64_add(base.F64_mul(y, d(0.1)), g))
	z = *D(p.Add(a, u(l3)))
	*D(p.Add(a, u(l3))) = base.F64_add(base.F64_mul(l2, g), z)
	A = *D(p.Add(a, v(u(l3))+16))
	*D(p.Add(a, v(u(l3))+16)) = base.F64_add(A, base.F64_mul(w, base.F64_add(l2, d(0))))
	return
e:
	c = 9000
	goto f
g:
	e = 24
	goto h
}
func Fn18753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, d, e, q, f, g, k, l, n, r, s, t i
	var w j
	o = m.G0
	b = o - 432
	m.G0 = b
	base.MemoryFill(m, b+16, i(0), i(405))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if u(c+-5) < 4 {
		goto a
	}
	if c != 15 {
		goto b
	}
a:
	d = i(*H(p.Add(a, u(l1))))
	e = i(*H(p.Add(a, v(u(l1))+4)))
	g = d
	k = e
	l = d + e + 1
c:
	n = l & 65535
	if n == 0 {
		goto d
	}
	base.MemoryCopy(m, b+34, l1+6, n)
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 2))) = h(g)
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 2))) = h(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4))) = 319
	*I(p.Add(a, v(u(b))+424)) = 511465
	*I(p.Add(a, v(u(b))+24)) = 0
	*J(p.Add(a, v(u(b))+8)) = 4294967306
	r = i(*H(p.Add(a, v(u(l1))+2)))
	*H(p.Add(a, v(u(b))+30)) = h(r)
	w = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	s = Fn15017(m, l0+776, b+8, w)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	m.G0 = b + 432
	return s
b:
	q = i(*H(p.Add(a, v(u(l1))+4)))
	f = i(*H(p.Add(a, u(l1))))
	g = f
	k = q
	l = f
	goto c
e:
	return 0
}
func Fn18939(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, o, q, j, k, b i
	var y, z, r, s, A, t, l, B, w, x, n, C d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = e
		g = c
		for {
			h = i(u(f) >> 1)
			o = g + h<<5
			z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			q = base.F64_lt(y, z)
			if q != 0 {
				j = g
			} else {
				j = o + 32
			}
			if q != 0 {
				k = h
			} else {
				k = f + (h ^ -1)
			}
			if k != 0 {
				f = k
				g = j
				continue
			}
			break
			break
		}
		b = j
	}
	if b != c+e<<5 {
		if b != c {
			s = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			A = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
			t = s
			l = base.F64_sub(s, A)
		} else {
			r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			t = r
			l = r
		}
		B = *D(p.Add(a, v(u(l0))+16))
		w = base.F64_sub(base.F64_sub(d(1), B), t)
		x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		if base.F64_lt(x, n) == 0 {
			C = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			return base.F64_add(base.F64_mul(base.F64_sub(d(1), base.F64_div(base.F64_sub(x, n), base.F64_sub(C, n))), l), w)
		}
		return base.F64_add(l, w)
	}
	return d(0)
}
func Fn18968(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, A, k, l, b i
	var n, o, s, t, B j
	var C, E, F, w, x, q, y, z d
	_ = A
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
			A = base.B2i32(v(o) < v(n))
			if v(o) < v(n) {
				k = r + 32
			} else {
				k = g
			}
			if v(o) < v(n) {
				l = f + (h ^ -1)
			} else {
				l = h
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
			F = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			w = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
			x = base.F64_sub(F, w)
			q = w
		} else {
			E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			x = E
			q = d(0)
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		if v(t) <= v(s) {
			z = q
		} else {
			y = base.F64_convert_i64_u(s)
			B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			z = base.F64_add(base.F64_mul(x, base.F64_div(base.F64_sub(base.F64_convert_i64_u(t), y), base.F64_add(base.F64_sub(base.F64_convert_i64_u(B), y), d(1)))), q)
		}
		return z
	}
	C = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), C)
}
func Fn18982(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, A, k, l, b i
	var n, o, s, t, B j
	var C, E, F, w, x, q, y, z d
	_ = A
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
			A = base.B2i32(o < n)
			if o < n {
				k = r + 32
			} else {
				k = g
			}
			if o < n {
				l = f + (h ^ -1)
			} else {
				l = h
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
			F = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			w = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
			x = base.F64_sub(F, w)
			q = w
		} else {
			E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			x = E
			q = d(0)
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		if t <= s {
			z = q
		} else {
			y = base.F64_convert_i64_s(s)
			B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			z = base.F64_add(base.F64_mul(x, base.F64_div(base.F64_sub(base.F64_convert_i64_s(t), y), base.F64_add(base.F64_sub(base.F64_convert_i64_s(B), y), d(1)))), q)
		}
		return z
	}
	C = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), C)
}
func Fn19097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, n, z, g, A, o, C, q, D, k, E, F, f, l, r i
	var G, K, s, t, w, L i
	var c, x, d j
	base.MemoryFill(m, l0, i(0), i(116))
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	y = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	z = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(z)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = c
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		o = g
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = x
	C = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = D
	*I(p.Add(a, v(u(q))+8)) = l0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 2))) = h(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 1))) = b(k)
	*J(p.Add(a, v(u(l0))+124)) = d
	*J(p.Add(a, v(u(l0))+112)) = -8589934592
	*I(p.Add(a, u(l0))) = 10111148
	E = i(*B(p.Add(a, v(u(l0))+111)))
	F = E | 1
	*B(p.Add(a, v(u(l0))+111)) = b(F)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	*I(p.Add(a, v(u(l0))+120)) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	if r == k {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 384, 4)))
		t = s
		w = s
	} else {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 384, 4)))
		K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
		t = K
		w = G
	}
	*I(p.Add(a, v(u(f))+112)) = l0
	*I(p.Add(a, v(u(l0))+156)) = t
	if w != 15 {
	} else {
		L = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 497, 1))) = b(L)
	}
	*I(p.Add(a, v(u(l0))+152)) = -1
	return l0
}
func Fn19254(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, x, y, z, A, C, c, D, E, F i
	var f, G, g, K, k, L, N, O, d, P, Q, R, l, S, T, U i
	var V, e i
	var W j
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 1))))
	if n != 1 {
		goto c
	}
	o = 0
	*B(p.Add(a, v(u(l0))+18)) = b(o)
	q = *I(p.Add(a, v(u(l0))+12))
	r = Fn19251(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 1689, 2))) = h(w)
	return -1
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto e
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = W + 1
e:
	return 0
c:
	d = *I(p.Add(a, v(u(l0))+8))
	P = i(*B(p.Add(a, v(u(l0))+17)))
	if P != 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	l = Fn14726(m, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	T = Fn18612(m, l0, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
d:
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+12))
	A = Fn25299(m, x, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	if A == 0 {
		goto g
	}
	D = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1689, 2))) = h(D)
	return -1
a:
	return 0
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	f = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	g = -1
	K = *I(p.Add(a, v(u(f))+4))
	k = Fn14725(m, E, F, G, i(j(g<<(uint(K)%32))^j(g)))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	N = Fn18612(m, l0, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
f:
	V = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1689, 2))) = h(V)
	return -1
}
func Fn19272(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, q, r, h, c, s, t, w, x, y, z, j, A, k, C i
	var E, f, g, F, G, H, J, K, L, N, O, P, Q, R, l, S i
	var T, n i
	var U d
	_, _ = C, L
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(e)
	o = 1
	*B(p.Add(a, v(u(l0))+17)) = b(o)
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(e)
	h = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if s != 0 {
		n = e
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = i(*B(p.Add(a, v(u(l0))+16)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 468, 4)))
	j = m.T0[z].(func(*base.Module, i, i, i) i)(m, c, w, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+260)) = k
	*B(p.Add(a, v(u(c))+177)) = b(k)
	C = Fn25295(m, h, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 1
b:
	return n
c:
	f = 0
	*I(p.Add(a, v(u(c))+260)) = f
	*B(p.Add(a, v(u(c))+177)) = b(f)
	*I(p.Add(a, v(u(c))+288)) = 1
	g = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+H*112)), 6, 1))))
	if J&8 == f {
		l = g
		goto d
	}
	K = *I(p.Add(a, v(u(g))+4))
	L = Fn14790(m, K, 52)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+8))
	Fn28157(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*B(p.Add(a, v(u(l0))+36)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+8))
	l = R
d:
	U = *D(p.Add(a, v(u(l0))+24))
	S = Fn25242(m, l, U)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		n = S
		goto b
	}
a:
	return 0
}
func Fn19418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, D, n, E, F, e, G, H, K, f, o, h, q i
	var r, L, s, N, k, t, O, P, c, w, Q, x, l i
	var g, R, y j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C-D == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		l = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	H = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	o = H + K<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	q = 6
	r = 67108860
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>(uint(q)%32))&r)), 0, 4)))
	s = 255
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+h&s<<(uint(f)%32))), 0, 4)))
	k = 1
	t = h + k
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(t)>>(uint(q)%32))&r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+t&s<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = f
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+124)) = P
	*I(p.Add(a, v(u(c))+120)) = N
	Q = 8
	*B(p.Add(a, v(u(c))+98)) = b(Q)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	R = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = R * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto e
	}
	x = base.I32_wrap_i64(y)
f:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9869036
	l = e
	goto b
a:
	return 0
e:
	x = -1
	goto f
}
func Fn19505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, n, o, q, h, r, s, e, t, c, w, f, g i
	var k j
	l = m.G0
	d = l - 32
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if 1 < u(o-q) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = n
	h = 0
	Fn52178(m, 1582, h, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = h
b:
	m.G0 = d + 32
	return g
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 200, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = f
		*B(p.Add(a, v(u(c))+184)) = b(f)
		*I(p.Add(a, v(u(c))+180)) = f
		*I(p.Add(a, v(u(c))+176)) = 15060140
		*J(p.Add(a, v(u(c))+168)) = 0
		*B(p.Add(a, v(u(c))+164)) = b(f)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, v(u(c))+160)) = 1
		*I(p.Add(a, u(c))) = 10127836
		g = e
		goto b
	}
a:
	return 0
}
func Fn19602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, s, h, k, l, t, w, e, x, c, y, f, n, g i
	var o, q j
	r = m.G0
	d = r - 32
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	k = *I(p.Add(a, v(u(l3))+24))
	if h == k {
		goto a
	}
	if u(h-k) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	l = 0
	Fn52178(m, 1582, l, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l
c:
	m.G0 = d + 32
	return g
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 200, w, 9685386)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if e == 0 {
		g = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = o
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(f)
		*I(p.Add(a, v(u(c))+192)) = f
		n = 15060140
		*I(p.Add(a, v(u(c))+188)) = n
		q = 0
		*J(p.Add(a, v(u(c))+180)) = q
		*B(p.Add(a, v(u(c))+176)) = b(f)
		*I(p.Add(a, v(u(c))+172)) = f
		*I(p.Add(a, v(u(c))+168)) = n
		*J(p.Add(a, v(u(c))+160)) = q
		*I(p.Add(a, u(c))) = 10026640
		g = e
		goto c
	}
b:
	return 0
}
func Fn19614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, d, o, q, r, h, s, t, e, w, c, x, f, k, g i
	var l j
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if 1 < u(q-r) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	h = 0
	Fn52178(m, 1582, h, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = h
b:
	m.G0 = d + 32
	return g
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 200, t, 9685386)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = l
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = f
		*B(p.Add(a, v(u(c))+184)) = b(f)
		*I(p.Add(a, v(u(c))+180)) = f
		*I(p.Add(a, v(u(c))+176)) = 15060140
		*J(p.Add(a, v(u(c))+168)) = 0
		k = 1
		*B(p.Add(a, v(u(c))+164)) = b(k)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, v(u(c))+160)) = k
		*I(p.Add(a, u(c))) = 10137360
		g = e
		goto b
	}
a:
	return 0
}
func Fn19649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10986508
	q = g
	goto b
a:
	return 0
}
func Fn19652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10987296
	q = g
	goto b
a:
	return 0
}
func Fn19654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10988088
	q = g
	goto b
a:
	return 0
}
func Fn19656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10988876
	q = g
	goto b
a:
	return 0
}
func Fn19658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10989664
	q = g
	goto b
a:
	return 0
}
func Fn19660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10990452
	q = g
	goto b
a:
	return 0
}
func Fn19662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10991244
	q = g
	goto b
a:
	return 0
}
func Fn19664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10992032
	q = g
	goto b
a:
	return 0
}
func Fn19666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10992820
	q = g
	goto b
a:
	return 0
}
func Fn19680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, D, n, E, F, e, G, H, K, f, o, h, q i
	var r, L, s, N, k, t, O, P, c, w, Q, x, l i
	var g, R, y j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C-D == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		l = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	H = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	o = H + K<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	q = 6
	r = 67108860
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>(uint(q)%32))&r)), 0, 4)))
	s = 255
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+h&s<<(uint(f)%32))), 0, 4)))
	k = 1
	t = h + k
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(t)>>(uint(q)%32))&r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+t&s<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = f
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+124)) = P
	*I(p.Add(a, v(u(c))+120)) = N
	Q = 8
	*B(p.Add(a, v(u(c))+98)) = b(Q)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	R = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = R * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto e
	}
	x = base.I32_wrap_i64(y)
f:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9781400
	l = e
	goto b
a:
	return 0
e:
	x = -1
	goto f
}
func Fn19682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, D, n, E, F, e, G, H, K, f, o, h, q i
	var r, L, s, N, k, t, O, P, c, w, Q, x, l i
	var g, R, y j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C-D == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		l = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	H = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	o = H + K<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	q = 6
	r = 67108860
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>(uint(q)%32))&r)), 0, 4)))
	s = 255
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+h&s<<(uint(f)%32))), 0, 4)))
	k = 1
	t = h + k
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(t)>>(uint(q)%32))&r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+t&s<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = f
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+124)) = P
	*I(p.Add(a, v(u(c))+120)) = N
	Q = 8
	*B(p.Add(a, v(u(c))+98)) = b(Q)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	R = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = R * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto e
	}
	x = base.I32_wrap_i64(y)
f:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9782176
	l = e
	goto b
a:
	return 0
e:
	x = -1
	goto f
}
func Fn19703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, r, s, g, t, w, e, x, d, y, z, h, k, f i
	var l, A, n j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if 4294967290 < u(r-s+-7) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, w, 9685386)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(z)
	*I(p.Add(a, u(d))) = 10179980
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = h
	*B(p.Add(a, v(u(d))+104)) = b(h)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	A = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	n = A * 21
	if base.I32_wrap_i64(j(v(n)>>32)) != 0 {
		goto e
	}
	k = base.I32_wrap_i64(n)
f:
	*I(p.Add(a, v(u(d))+80)) = k
	f = e
	goto b
a:
	return 0
e:
	k = -1
	goto f
}
func Fn19753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 9743908
	q = g
	goto b
a:
	return 0
}
func Fn19771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10982564
	q = g
	goto b
a:
	return 0
}
func Fn19775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10983352
	q = g
	goto b
a:
	return 0
}
func Fn19781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10984140
	q = g
	goto b
a:
	return 0
}
func Fn19791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10984928
	q = g
	goto b
a:
	return 0
}
func Fn19827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10985716
	q = g
	goto b
a:
	return 0
}
func Fn19920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10993608
	q = g
	goto b
a:
	return 0
}
func Fn19954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10994396
	q = g
	goto b
a:
	return 0
}
func Fn19962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, u(c))) = 10995184
	q = g
	goto b
a:
	return 0
}
func Fn20417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, d, e, x, y, f, c, g, h, k, z, A, l, B, n i
	var o, C, q, r, D, E, s, F, G, t i
	var H j
	w = m.G0
	b = w - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if x == 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+112))
	f = 0
	c = f
	g = y
	h = f
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 304, 4)))
	H = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = H
	l = m.T0[A].(func(*base.Module, i, i, i) i)(m, k, b, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 4))) = l
	if l == 0 {
		t = f
		goto d
	}
	o = h + 1
	C = *I(p.Add(a, v(u(l0))+136))
	if u(o) < u(C) {
		c = c + 4
		g = n
		h = o
		goto c
	}
b:
	q = 1
	r = l0 + d>>(uint(q)%32)
	if d&q == 0 {
		s = e
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+e)), 0, 4)))
	s = E
e:
	F = m.T0[s].(func(*base.Module, i, i) i)(m, r, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = F
d:
	m.G0 = b + 16
	return t
a:
	return 0
}
func Fn21541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, o, q, r, s, e, t, w, x, y, k, l, n, b, z i
	var A, f, g, B, C, D, E, F, G, H, J, h, c i
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if d == j {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	return c & 1
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto b
	}
a:
	return 0
e:
	if l1 < 7 {
		goto f
	}
	k = l0 + 112
	l = j
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if b == 0 {
		h = l
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	f = b + A
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if u(g+-17) < 6 {
		goto h
	}
	if g != 1 {
		k = n
		l = g
		goto g
	}
	B = Fn21542(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
c:
	c = base.B2i32(b == 0) | h
	goto b
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, f, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = H
	goto c
f:
	D = Fn21542(m, l0, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
}
func Fn22147(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, c, n, g, b, o, j, k, d, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, e, F, G, h i
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == f {
		h = f
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = n
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if b == 0 {
		h = f
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if o == 0 {
		goto f
	}
	j = b
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	r = Fn26155(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	w = Fn26155(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		j = k
		goto g
	}
	e = d + 64
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = F
	*I(p.Add(a, u(c))) = 332432
	Fn52178(m, 1525, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
c:
	m.G0 = c + 16
	return h
i:
	e = b + 64
	goto b
j:
	e = b + 60
	goto b
h:
	e = d + 60
	goto b
d:
	E = *I(p.Add(a, u(g)))
	g = E
	goto e
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	z = Fn26155(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	C = Fn26155(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	goto d
a:
	return 0
}
func Fn23199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, l, h, n, d, C, o, D, e, E, F, G, q, r, J i
	var j, K, f, g, k, s, t, w, x, y, L, N, O, P, Q, z i
	var R i
	_ = P
	A = m.G0
	c = A - 16
	m.G0 = c
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	h = *I(p.Add(a, u(l1)))
	n = 1
	d = h + n
	*I(p.Add(a, u(l0))) = d
	C = *I(p.Add(a, v(u(l1))+4))
	o = i(*H(p.Add(a, v(u(l1))+14)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if u(D) < 3 {
		e = C
	} else {
		e = d + o + n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	E = i(*B(p.Add(a, u(h))))
	if 2 < u(E) {
		G = i(*H(p.Add(a, v(u(l1))+12)))
		q = G - o + -3
	} else {
		F = *I(p.Add(a, v(u(l1))+8))
		q = F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
	*I(p.Add(a, v(u(l0))+12)) = q
	if l == 0 {
		P = Fn9465(m, l2, e)
		a = m.M
		Q = *I(p.Add(a, v(u(l0))+12))
		z = Q
	} else {
		r = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
		*I(p.Add(a, v(u(c))+4)) = e
		*I(p.Add(a, u(c))) = 1409169
		J = m.G0
		j = J - 16
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = c
		if d == r {
			y = l2
		} else {
			K = *I(p.Add(a, v(u(j))+12))
			f = l2
			g = d
			k = K
			for {
				s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(s)
				if s == 0 {
				} else {
					t = 1
					f = f + t
					g = g + t
					continue
				}
				w = k + 4
				*I(p.Add(a, v(u(j))+12)) = w
				x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				if x != 0 {
					g = x
					k = w
					continue
				}
				break
				break
			}
			y = f
		}
		L = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(L)
		N = *I(p.Add(a, v(u(l0))+4))
		O = *I(p.Add(a, v(u(l0))+12))
		z = N + O + 1
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(R)
	*I(p.Add(a, v(u(l0))+20)) = z
	m.G0 = c + 16
	return l0
}
func Fn23276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, K, L, t, d, w, N, x, y, O, P, z, A, g, k, Q i
	var R, q, f, S, T, U, l, r, V, C, W, X, Y, Z, e, aa i
	var c, ab, ac, ad, ae, n, af, ag, ah, o, ai, s, D, aj, ak, E i
	var al i
	var F j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 68, 4)))
	L = m.G0
	t = 32
	d = L - t
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = K + t
	Fn13902(m, d+12, d+28)
	a = m.M
	w = *I(p.Add(a, v(u(d))+16))
	N = *I(p.Add(a, v(u(d))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if w == x {
		r = 0
		goto a
	}
	y = *I(p.Add(a, v(u(d))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = O + P<<2
	A = *I(p.Add(a, v(u(d))+24))
	g = w
	k = 0
c:
	if k == 0 {
		goto d
	}
	r = 0
a:
	m.G0 = d + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = r
	V = *I(p.Add(a, v(u(l1))+12))
	C = Fn9693(m, 248, V, 9685386)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if C != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+112)) = 0
	E = 1
g:
	al = *I(p.Add(a, v(u(l0))+116))
	return (base.B2i32(al == 0) | E) & 1
h:
	r = q
	goto a
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(g)>>6)&67108860)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+g&255<<2)), 0, 4)))
	if k != 0 {
		goto i
	}
	q = R
j:
	f = g + 1
k:
	if A != f {
		goto l
	}
	l = A
m:
	*I(p.Add(a, v(u(d))+16)) = l
	if l != x {
		g = l
		k = q
		goto c
	}
	goto h
i:
	q = k
	goto j
n:
	l = f + 0
	goto m
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(f)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+f&255<<2)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 109, 1))))
	if U != 0 {
		f = f + 1
		goto k
	}
	goto n
f:
	X = *I(p.Add(a, v(u(l1))+1024))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 448, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	e = 0
	aa = *I(p.Add(a, v(u(l0))+104))
	c = Fn13123(m, C, Z, e, e, aa)
	a = m.M
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = F
	*I(p.Add(a, u(c))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(e)
	*I(p.Add(a, v(u(c))+204)) = e
	*B(p.Add(a, v(u(c))+200)) = b(e)
	*I(p.Add(a, v(u(c))+196)) = e
	ab = 65535
	*H(p.Add(a, v(u(c))+192)) = h(ab)
	*I(p.Add(a, v(u(c))+188)) = e
	*B(p.Add(a, v(u(c))+184)) = b(e)
	*I(p.Add(a, v(u(c))+180)) = e
	*J(p.Add(a, v(u(c))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+48)) = 2
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 76, 4)))
	if n == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 384, 4)))
	if u(af+-15) < 2 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 400, 4)))
	*I(p.Add(a, v(u(n))+400)) = ag + 1
b:
	*I(p.Add(a, v(u(l0))+112)) = c
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1272, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = c
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))) = b(s)
	*J(p.Add(a, v(u(c))+236)) = 4
	*J(p.Add(a, v(u(c))+224)) = -4294967296
	D = 1
	*I(p.Add(a, v(u(c))+216)) = D
	*I(p.Add(a, v(u(c))+212)) = 9933540
	*I(p.Add(a, u(c))) = 9932856
	*I(p.Add(a, v(u(o))+1272)) = c + 220
	aj = *I(p.Add(a, v(u(o))+1264))
	*I(p.Add(a, v(u(o))+1264)) = aj + D
	*I(p.Add(a, v(u(c))+220)) = s
	ak = *I(p.Add(a, v(u(l0))+112))
	E = base.B2i32(ak == s)
	goto g
e:
	return 0
}
func Fn23647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, f, g, o, h, q, r, d, k, s, t, e, b, w, x i
	var y, z, A i
	var B, l, C j
	n = m.G0
	c = n - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f != 0 {
		d = f
		goto b
	}
	g = Fn9012(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = Fn23631(m, g, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+28)) = h
	d = h
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = k + 1
	s = Fn23633(m, d, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 43
	e = 0
	b = Fn23550(m, s, e, e, c+8, e, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	*I(p.Add(a, u(b))) = 10278476
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = x
	*J(p.Add(a, v(u(b))+16)) = l | 2199023255560
	y = *I(p.Add(a, v(u(l1))+8))
	C = *J(p.Add(a, v(u(l1))+16))
	Fn23616(m, b, y, base.I32_wrap_i64(j(v(C)>>9))&1073741823)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(b))+4)) = A
	m.G0 = c + 16
	return
c:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 24)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn23720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, f, g, o, h, q, r, d, k, s, t, e, b, w, x i
	var y, z, A i
	var B, l, C j
	n = m.G0
	c = n - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f != 0 {
		d = f
		goto b
	}
	g = Fn9012(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = Fn23537(m, g, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+28)) = h
	d = h
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = k + 1
	s = Fn23549(m, d, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 43
	e = 0
	b = Fn23550(m, s, e, e, c+8, e, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	*I(p.Add(a, u(b))) = 10279472
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = x
	*J(p.Add(a, v(u(b))+16)) = l | 2199023255560
	y = *I(p.Add(a, v(u(l1))+8))
	C = *J(p.Add(a, v(u(l1))+16))
	Fn23616(m, b, y, base.I32_wrap_i64(j(v(C)>>9))&1073741823)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(b))+4)) = A
	m.G0 = c + 16
	return
c:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 24)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn23768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, f, o, q, r, s, t, h, w, x, y, z, A, C i
	var c, D, g, E, d i
	var k j
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	f = Fn9646(m, e+4, 9359917)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 824, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(f)))
	t = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
c:
	h = 1
	w = Fn15245(m, l1, 1107296256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = h
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = i(*B(p.Add(a, v(u(l0))+16)))
	A = Fn16149(m, l1, y, z, base.B2i32(q&33554432 == 0))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		d = h
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(D+-3) < 2 {
		d = 0
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = k
	g = 0
	*I(p.Add(a, v(u(c))+588)) = g
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*I(p.Add(a, v(u(c))+72)) = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = k
	d = g
b:
	m.G0 = e + 16
	return d
a:
	return 0
}
func Fn25252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var r, b, e, s, f, t, w, x, y, z, A, B, C i
	var D, c, g, E, h, k, d, l, F, n, o, q j
	r = m.G0
	b = r - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	D = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))))
	s = *I(p.Add(a, u(e)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	c = j(1) << (uint(D) % 64)
	g = 0
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(base.I64_ctz(c))*88)), 4, 4)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	h = E | g
	k = (c + -1) & c
	if k != 0 {
		c = k
		g = h
		goto b
	}
	if base.B2i32(l3 == 0) == 0 {
		goto c
	}
	q = 0
d:
	x = Fn25257(m, l0, h, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	Fn25251(m, l1, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
c:
	d = l3
	l = 0
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(base.I64_ctz(d))*88)), 4, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	n = F | l
	o = (d + -1) & d
	if o != 0 {
		d = o
		l = n
		goto g
	}
	q = n
	goto d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	*I(p.Add(a, v(u(b))+8)) = l0
	Fn25251(m, l1, b+8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto f
	}
a:
	return
}
func Fn25425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, d, A, h, j, B, C, k, l, D, E, e, b, F, G i
	var n, o, q, r, H, J, s, t, K, L, f, c, N, O, w, x i
	var g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 312, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4)))
	j = 1
	B = Fn25103(m, l0+48, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = j
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if u(l) < u(k) {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+68))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	e = E
	b = k
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(b))) = F | G
	n = 4
	o = b + n
	if u(o) <= u(l) {
		e = e + n
		b = o
		goto e
	}
d:
	if A != 2 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+28))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 344, 4)))
	H = Fn25103(m, l0+144, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		g = j
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if u(t) < u(s) {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	f = L
	c = s
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(c))) = N | O
	w = 4
	x = c + w
	if u(x) <= u(t) {
		f = f + w
		c = x
		goto f
	}
c:
	g = 0
b:
	return g
a:
	return 0
}
func Fn25473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, f, g, y, z, A, B, k, l, n, b, C, D, o, q i
	var r, E, s, c, F, t, w, x i
	var d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 160
	e = l0 + 4
	if l1 != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		goto d
	}
	f = h
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	if g == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = f + 4
	if B == k {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l != 0 {
		f = l
		goto e
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
d:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	*I(p.Add(a, v(u(l0))+8)) = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == n {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn15338(m, b, D)
	a = m.M
	o = 0
	*I(p.Add(a, v(u(b))+12)) = o
	q = *I(p.Add(a, v(u(b))+4))
	if q == o {
		goto b
	}
	r = q << 2
	if r == 0 {
		goto b
	}
	E = *I(p.Add(a, u(b)))
	base.MemoryFill(m, E, i(0), r)
b:
	*I(p.Add(a, v(u(b))+20)) = 0
a:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = d
	*J(p.Add(a, v(u(l0))+20)) = d
	x = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+50)), 0, 8))) = d
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	s = 0
	*I(p.Add(a, v(u(l0))+4)) = s
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*J(p.Add(a, v(u(l0))+12)) = 0
	if c == s {
		goto a
	}
	if c == 0 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn15338(m, c, F)
	a = m.M
	t = *I(p.Add(a, u(c)))
	w = 0
	*I(p.Add(a, u(c))) = w
	if t == w {
		goto j
	}
	Fn9058(m, t)
	a = m.M
j:
	Fn9018(m, c, 28)
	a = m.M
i:
	goto a
g:
	return
}
func Fn25840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, f, o, q, r, c, d, s, t, w, x i
	var k, g j
	l = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(n-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 136
	c = f
b:
	if c == 0 {
		goto c
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = d
	*I(p.Add(a, v(u(c))+48)) = d
	k = 0
	*J(p.Add(a, v(u(c))+40)) = k
	g = 1
	*J(p.Add(a, v(u(c))+32)) = g
	*J(p.Add(a, v(u(c))+24)) = g
	*J(p.Add(a, v(u(c))+4)) = k
	s = 255
	*B(p.Add(a, v(u(c))+3)) = b(s)
	*I(p.Add(a, v(u(c))+104)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(d)
	t = i(*B(p.Add(a, v(u(c))+2)))
	w = t & 252
	*B(p.Add(a, v(u(c))+2)) = b(w)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 922388
	*I(p.Add(a, v(u(c))+96)) = l1
	x = 21
	*B(p.Add(a, u(c))) = b(x)
	*J(p.Add(a, v(u(c))+16)) = 0
	base.MemoryFill(m, c+56, i(0), i(40))
	return c
a:
	o = Fn52150(m, e, 136)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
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
func Fn26103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, k, l, n, o, q, d, e, r, s, f, t, w, j i
	var x, y, z, A, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g != 30 {
		d = g
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 932, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		b = 1
		goto a
	}
	q = *I(p.Add(a, v(u(c))+4))
	d = q
b:
	e = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 17905328, 4)))
	if r&l1 == e {
		b = e
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9072, 1))))
	if s != 0 {
		b = e
		goto a
	}
	f = 1
	if 30 < d {
		goto d
	}
	switch d + -1 {
	case 0, 2:
		goto e
	case 1:
		b = f
		goto a
	default:
	}
	if d != 9 {
		b = f
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1026, 1))))
	b = w ^ 1
a:
	return b & 1
c:
	return 0
f:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1492, 1))))
	b = A
	goto a
g:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1027, 1))))
	b = z
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 156, 1))))
	if x&1 != 0 {
		b = 0
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 169, 1))))
	b = base.B2i32(y == 0)
	goto a
d:
	if d == 31 {
		goto g
	}
	if d == 60 {
		goto f
	}
	if d != 65 {
		b = f
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 980, 4)))
	b = base.B2i32(t != 3)
	goto a
}
func Fn26339(m *base.Module, l0 int32) {
	a := m.M
	var g, d, y, e, z, n, A, o, q, h, b, B, C, r, D, E i
	var F, G, H, K, L, N, O, c, s, P, f, Q, t, R, w, S i
	var x, T i
	var l j
	_, _ = z, Q
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17906160, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	z = base.B2i32(e < g)
	if e < g {
		goto b
	}
	n = e
c:
	if n == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(d))+8))
	if e < g {
		goto d
	}
	o = d + 8
e:
	q = d
	h = o
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if B == 0 {
		c = q
		goto g
	}
	C = 0
	r = *I(p.Add(a, k[10]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i, i, i) i)(m, r, D, E, F, G, C)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	if L == 0 {
		goto i
	}
	O = *I(p.Add(a, k[11]))
	c = O
g:
	s = h + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	Q = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	t = c + 8
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f < 0 {
		goto l
	}
	w = f
m:
	if s != t+w<<2 {
		q = c
		h = s
		goto f
	}
a:
	return
b:
	n = y
	goto c
d:
	o = A
	goto e
i:
	S = *I(p.Add(a, v(u(b))+20))
	x = S + -1
	*I(p.Add(a, v(u(b))+20)) = x
	if x != 0 {
		goto a
	}
	Fn26355(m, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		l = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = l
		*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = l
		*J(p.Add(a, u(b))) = l
		goto a
	}
h:
	return
j:
	t = P
	goto k
l:
	w = R
	goto m
}
func Fn26730(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, l, e, t, w, g, x, y, z, A, n, d, c, o, C, D i
	var h, E, F, G, H, J, K, f, j, L, N, q, O, r i
	s = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	e = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, v(u(l0))+8))
	g = Fn13080(m, t, w, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
	d = 0
a:
	c = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if o == 0 {
		goto f
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if C&D == 0 {
		goto b
	}
	f = 1
c:
	j = 1
	L = f & j
	*B(p.Add(a, v(u(l0))+4)) = b(L)
	N = i(*B(p.Add(a, v(u(c))+17)))
	if N&j != 0 {
		goto g
	}
	q = d
h:
	O = i(*B(p.Add(a, v(u(c))+16)))
	if O != 0 {
		goto i
	}
	r = d
j:
	return r
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z == 3 {
		d = e
		goto a
	}
	if 4 < u(g) {
		d = e
		goto a
	}
	if i(1)<<(uint(g)%32)&22 == 0 {
		d = e
		goto a
	}
	A = *I(p.Add(a, v(u(l))+v(k[12])))
	if A != 0 {
		goto k
	}
	n = 0
l:
	d = n
	goto a
d:
	return 0
k:
	n = 2
	goto l
b:
	J = *I(p.Add(a, v(u(l0))+12))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 106, 1))))
	f = K
	goto c
f:
	h = 1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if E != h {
		goto m
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if F == 0 {
		goto b
	}
	f = h
	goto c
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1690, 1))))
	if H != 0 {
		f = h
		goto c
	}
	goto b
g:
	q = j
	goto h
i:
	r = q
	goto j
}
func Fn26992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, l, n, d, e, f, g, o, q, r, s, t, w, h, x i
	var y, z, A, C, D i
	_, _ = r, z
	j = m.G0
	c = j - 16
	m.G0 = c
	l = Fn52143(m, 17820760)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
b:
	e = l1 + d
	if l2 == d {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	if f != 0 {
		d = d + 1
		goto b
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6212, 4)))
	*I(p.Add(a, v(u(l0))+v(k[13]))) = g + 1
	o = *I(p.Add(a, v(u(l0))+v(k[14])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = o
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708508, 4)))
	*I(p.Add(a, v(u(c))+4)) = q
	*I(p.Add(a, u(c))) = 305589
	r = Fn9423(m, e, l2-d, 40147, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if w == t {
		goto d
	}
	h = *I(p.Add(a, k[10]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, h, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	C = Fn52139(m, l1, l1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 16
		return C
	}
a:
	return 0
}
func Fn27065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, z, k, b, A, l, e, n, o, B, C, q, D, E, f i
	var F, G, H, r, K, L, N, O, s, c, t, P, w, d, x, y i
	var Q i
	var R j
	_ = P
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, u(l2)))
	if z != k {
		goto c
	}
	if g == h {
		goto d
	}
c:
	b = g
a:
	A = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = e + 32
	if e != 0 {
		goto e
	}
	o = A
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+-48)), 0, 4)))
	q = o + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	f = m.T0[E].(func(*base.Module, i) i)(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if H < 0 {
		goto g
	}
	r = f
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, l, r, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		x = b
		goto i
	}
	s = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = b + 4
	P = base.B2i32(b == c)
	if b == c {
		goto j
	}
	w = t
k:
	if b == c {
		goto l
	}
	d = t
m:
	if s != k {
		b = d
		goto a
	}
	if w != h {
		b = d
		goto a
	}
	x = d
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = n
	*I(p.Add(a, v(u(l1))+4)) = x
d:
	R = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = R
	y = 8
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4))) = Q
	return
e:
	o = n
	goto f
b:
	return
g:
	r = G
	goto h
j:
	w = c
	goto k
l:
	d = b
	goto m
}
func Fn27314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, b, n, o, c, q, r, s, t, g, h, w, k, x, y i
	var d, e j
	_, _, _ = n, q, s
	f = l0 + 244
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 364, 4)))
	n = Fn52159(m, f, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = i(u(b+31)>>3) & 536870908
	q = Fn52159(m, l0+276, l1+c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn52159(m, l0+308, l1+c<<1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+252)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+356)), 0, 8))) = d
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 8))) = e
	*J(p.Add(a, v(u(l0))+260)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 8))) = d
	g = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(g+180)), 0, 8))) = d
	h = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 176, 4)))
	k = i(u(w+31)>>3) & 536870908
	if k == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(h))+172))
	base.MemoryFill(m, x, i(255), k)
b:
	*I(p.Add(a, v(u(l0))+344)) = l0 + 260
	*I(p.Add(a, v(u(l0))+340)) = f
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 464, 4))) = c
	return
a:
	return
}
func Fn27378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, k, b, l, d, c, n, e, o, q, r, s, f, t, w, x i
	var y, z, A, B, C, g i
	var D, E j
	h = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if d == h {
		goto a
	}
	c = d
b:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if n < 0 {
		goto c
	}
	e = 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = o
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = D
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	m.T0[l0].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto f
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
f:
	g = *I(p.Add(a, u(c)))
	if g != 0 {
		c = g
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	q = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, b, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
g:
	return
e:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto g
}
func Fn27407(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, t, k, w, l, x, y, z, A, n, o i
	var q, C, c, r, d, D, E, F, G, H, s i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	g = f + e<<2
	b = f
	h = 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	if t == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 144, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 1))))
	if w&1 == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(k))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		goto f
	}
g:
	return 1
a:
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if q == 0 {
		goto h
	}
	C = *I(p.Add(a, v(u(l0))+24))
	c = C
	r = q << 2
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if D == 0 {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if E == 0 {
		goto k
	}
j:
	F = *I(p.Add(a, v(u(d))+100))
	G = Fn28206(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto g
	}
k:
	s = r + -4
	if s != 0 {
		c = c + 4
		r = s
		goto i
	}
h:
	return 0
f:
	o = b + 4
	if o != g {
		b = o
		h = 1
		goto b
	}
	goto e
c:
	n = b + 4
	if n != g {
		b = n
		goto b
	}
	if h&1 == 0 {
		goto a
	}
	goto e
d:
	return 0
}
func Fn27427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, s, b, t, w, x, y, f, g, z, A, h, C i
	var D, j, E, k, F, G, e, l, H, J, n, c i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if q != 0 {
		goto e
	}
	r = Fn15143(m, l1, 4, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	c = 1
c:
	return c
b:
	c = 0
	goto c
e:
	if d == 0 {
		goto b
	}
	b = d
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if t == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if w == 0 {
		goto h
	}
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 4)))
	if x != 1 {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 452, 4))) = 1
d:
	n = *I(p.Add(a, v(u(b))+4))
	if n != 0 {
		b = n
		goto f
	}
	goto b
a:
	return 0
i:
	y = *I(p.Add(a, v(u(b))+12))
	f = b + 452
	g = b + 456
	z = Fn15060(m, l1, 4, y, f, g, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	h = 1
	C = Fn15134(m, l1, 4, b, 0, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 4))) = 3
	j = 1
	E = *I(p.Add(a, v(u(b))+12))
	k = 0
	F = Fn15060(m, l1, j, E, f, g, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = j
		goto c
	}
	e = 1
	l = 0
	H = Fn15134(m, l1, e, b, l, e, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		c = e
		goto c
	}
	goto d
	goto d
}
func Fn28110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, e, f, j, l, n, o, g, q, r, s, t, w, x i
	var y, z, A, B, d i
	_ = s
	h = m.G0
	b = h - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = -193
	if u(f) < u(e+f) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	Fn52178(m, 1102, 0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 48
	return d
d:
	if l1 != 0 {
		goto c
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if n == l {
		goto c
	}
	o = *I(p.Add(a, k[15]))
	if c == o {
		goto c
	}
	g = *I(p.Add(a, k[10]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, g, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = Fn28109(m, c, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = 0
		goto b
	}
a:
	return 0
f:
	A = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = A
	Fn52178(m, 1059, 0, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 2
	goto b
e:
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = y
	Fn52178(m, 1102, 0, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn28543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k, l, n, o, q, r, d i
	var s, t j
	_ = n
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = 10834348
	*I(p.Add(a, v(u(b))+8)) = 15960
	c = Fn9012(m, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b + 16
	*I(p.Add(a, v(u(c))+8)) = b + 24
	*I(p.Add(a, v(u(c))+4)) = b + 20
	*I(p.Add(a, u(c))) = b + 28
	*I(p.Add(a, u(b))) = c
	g = Fn28545(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	Fn9018(m, c, 16)
	a = m.M
	d = g
d:
	m.G0 = b + 32
	return d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto f
	}
	m.ExcPending = 1
	goto a
c:
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 16)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto b
f:
	m.G0 = b
	n = Fn9042(m, i(t))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 1
	goto d
e:
	return 0
}
func Fn28588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, d, e, n, f, c, o, g, q, r, s, t, w, h, x i
	var k, y, z, A, C, D, E, F i
	var G j
	_, _ = y, C
	l = m.G0
	b = l - 16
	m.G0 = b
	d = 46
	e = Fn9470(m, l1, d)
	a = m.M
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if n == d {
		goto b
	}
	f = 0
c:
	c = Fn9782(m, b+4, l1, f-l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = Fn28578(m, l0+16, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if g != 0 {
		goto a
	}
	h = l0 + 48
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = h + x<<2
	if l2 == 0 {
		goto f
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(i(1))))
a:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	m.G0 = b + 16
	return g
e:
	r = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto h
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
d:
	return 0
b:
	f = e
	goto c
f:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if z < 1 {
		goto a
	}
	A = *I(p.Add(a, u(b)))
	C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h+A<<2, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn28794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, z, l, c, g, n, o, A, q, r, h, j, s, C, t, D i
	var d, w, E, e, f, x, y i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if !(u(l2) < u(k)) {
		z = 10
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(z)
		*I(p.Add(a, u(l0))) = 0
		return
	}
	l = *I(p.Add(a, u(l1)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if c != 0 {
		goto d
	}
	g = 3
e:
	if c != 0 {
		goto f
	}
	n = 4
g:
	if c != 0 {
		goto h
	}
	o = 4
i:
	A = i(*B(p.Add(a, v(u(l1))+20)))
	if A != 0 {
		goto j
	}
	q = o * k
k:
	r = g*l2 + n + q
	h = l + r
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch j + -4 {
	case 0, 1, 2:
		goto b
	case 3, 4:
		goto l
	default:
	}
	s = h + 1
	if c == 0 {
		t = s
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	d = C
m:
	w = *I(p.Add(a, v(u(l1))+12))
	if u(w) < u(d) {
		goto n
	}
	if u(r+g) <= u(d) {
		goto o
	}
n:
	E = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(E)
	*I(p.Add(a, u(l0))) = 0
	return
c:
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	d = D
	goto m
b:
	Fn28795(m, l0, j, h+1, g+-1)
	a = m.M
	return
l:
	if c != 0 {
		goto b
	}
	t = h + 1
	goto c
d:
	g = 5
	goto e
f:
	n = 8
	goto g
h:
	o = 6
	goto i
j:
	q = 0
	goto k
o:
	e = l + d
	f = w - d
	switch j {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	Fn28795(m, l0, j, e, f)
	a = m.M
a:
	return
s:
	y = 1
	Fn28798(m, l0, y, e, f, y)
	a = m.M
	goto a
r:
	Fn28798(m, l0, 1, e, f, 0)
	a = m.M
	goto a
q:
	Fn28798(m, l0, 0, e, f, 1)
	a = m.M
	goto a
p:
	x = 0
	Fn28798(m, l0, x, e, f, x)
	a = m.M
	goto a
}
func Fn29134(m *base.Module) {
	a := m.M
	var g, A, b, h, B, C, D, c, E, F, G, o, H, f, q, K i
	var r, L, s, t, N, O, d, P, Q, R, w, S, T, V, e, W i
	var X, Y i
	var k, x, Z, l, y, aa, n, z, ab j
	_ = B
	g = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	h = 1
	B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(18367216), 4))), base.Ui32(h)))
	C = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, g, i(18367220), 1)), 255, base.Ui32(h)))
	if C&h == g {
		goto e
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1000000
	D = m.G0
	c = D - 16
	m.G0 = c
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if k < 1 {
		goto b
	}
	x = base.I64_div_u_s(k, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = x
	Z = x*3294967296 + k
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(Z)
	E = m.G1
g:
	F = Fn9094(m, c, c)
	a = m.M
	if F != -1 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4)))
	if G == 27 {
		goto g
	}
b:
	m.G0 = c + 16
	o = 1
	H = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, i(0), i(18367220), 1)), 255, base.Ui32(o)))
	if H&o != 0 {
		goto f
	}
e:
	f = 0
	Fn29133(m, 6, f)
	a = m.M
	base.AtomicStore32_8(m, f, i(18367220), f)
	q = 1
	K = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(18367216), 4))), base.Ui32(q)))
	if K != q {
		goto a
	}
	r = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(18367216), 4))), base.Ui32(r), base.Ui32(i(1))))
	if L != 0 {
		goto a
	}
	s = 0
	t = 1
	N = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, s, i(18367220), 1)), 255, base.Ui32(t)))
	if N&t == s {
		goto h
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1000000
	O = m.G0
	d = O - 16
	m.G0 = d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if l < 1 {
		goto c
	}
	y = base.I64_div_u_s(l, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	aa = y*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(aa)
	P = m.G1
j:
	Q = Fn9094(m, d, d)
	a = m.M
	if Q != -1 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P+28)), 0, 4)))
	if R == 27 {
		goto j
	}
c:
	m.G0 = d + 16
	w = 1
	S = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, i(0), i(18367220), 1)), 255, base.Ui32(w)))
	if S&w != 0 {
		goto i
	}
h:
	Fn9185(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1000000000
	V = m.G0
	e = V - 16
	m.G0 = e
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if n < 1 {
		goto d
	}
	z = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = z
	ab = z*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(ab)
	W = m.G1
l:
	X = Fn9094(m, e, e)
	a = m.M
	if X != -1 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+28)), 0, 4)))
	if Y == 27 {
		goto l
	}
d:
	m.G0 = e + 16
	goto a
k:
	return
}
func Fn29278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, h, o, e, q, f, k, r, s, t, w, x, g, y i
	var z, A, d i
	var C, D j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = m.T0[n].(func(*base.Module, i, i) i)(m, l0, c+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h < 0 {
		d = 0
		goto b
	}
	if h != 21 {
		d = 2012
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 858, 8))) = C
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 878, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+866)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+874)), 0, 4))) = q
	k = *I(p.Add(a, v(u(l1))+620))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if r == f {
		goto d
	}
	Fn29275(m, c, e, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, l0, c, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	d = f
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	d = -1
	goto b
d:
	g = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l0, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = g
		goto b
	}
	goto c
	goto c
}
func Fn30197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, c, s, k, f, t, l, w, n, x, g, y, h, z, A i
	var C, o, q, E, F, G, e i
	var H, I, J, K, L, N, O, P d
	j = 0
	r = m.G0
	c = r - 48
	m.G0 = c
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = H
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(c))+32)) = I
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = J
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = K
	*B(p.Add(a, v(u(c))+15)) = b(j)
	*B(p.Add(a, v(u(c))+14)) = b(j)
	s = m.G0
	k = 16
	f = s - k
	m.G0 = f
	t = Fn29441(m, c+40, c+32, f+15)
	a = m.M
	m.G0 = f + k
	if t != 0 {
		goto b
	}
	l = c + 15
	w = Fn30211(m, c+40)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(w)
	n = Fn30211(m, c+32)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(n)
	x = i(*B(p.Add(a, u(l))))
	if n&x != 0 {
		goto b
	}
	g = 16
	y = m.G0
	h = y - g
	m.G0 = h
	z = Fn29441(m, c+24, c+g, h+15)
	a = m.M
	m.G0 = h + g
	if z == 0 {
		goto c
	}
	A = Fn30209(m, c+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if A == 0 {
		goto c
	}
b:
	o = c + 24
	q = c + 16
	E = Fn29370(m, o, q)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	e = (E ^ -1) & base.F64_lt(L, N)
a:
	m.G0 = c + 48
	return e
c:
	F = i(*B(p.Add(a, v(u(c))+15)))
	if F == 0 {
		goto e
	}
	e = 0
	goto a
d:
	return 0
e:
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G != 0 {
		e = 1
		goto a
	}
	O = *D(p.Add(a, v(u(c))+40))
	P = *D(p.Add(a, v(u(c))+32))
	e = base.F64_lt(O, P)
	goto a
}
func Fn30381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, c, s, k, f, t, l, w, n, x, g, y, h, z, A i
	var C, o, q, E, F, G, e i
	var H, I, J, K, L, N, O, P d
	j = 0
	r = m.G0
	c = r - 48
	m.G0 = c
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = H
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = I
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(c))+24)) = J
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = K
	*B(p.Add(a, v(u(c))+15)) = b(j)
	*B(p.Add(a, v(u(c))+14)) = b(j)
	s = m.G0
	k = 16
	f = s - k
	m.G0 = f
	t = Fn29441(m, c+40, c+32, f+15)
	a = m.M
	m.G0 = f + k
	if t != 0 {
		goto b
	}
	l = c + 15
	w = Fn30211(m, c+40)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(w)
	n = Fn30211(m, c+32)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(n)
	x = i(*B(p.Add(a, u(l))))
	if n&x != 0 {
		goto b
	}
	g = 16
	y = m.G0
	h = y - g
	m.G0 = h
	z = Fn29441(m, c+24, c+g, h+15)
	a = m.M
	m.G0 = h + g
	if z == 0 {
		goto c
	}
	A = Fn30209(m, c+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if A == 0 {
		goto c
	}
b:
	o = c + 24
	q = c + 16
	E = Fn29370(m, o, q)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	e = (E ^ -1) & base.F64_lt(L, N)
a:
	m.G0 = c + 48
	return e
c:
	F = i(*B(p.Add(a, v(u(c))+15)))
	if F == 0 {
		goto e
	}
	e = 0
	goto a
d:
	return 0
e:
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G != 0 {
		e = 1
		goto a
	}
	O = *D(p.Add(a, v(u(c))+40))
	P = *D(p.Add(a, v(u(c))+32))
	e = base.F64_lt(O, P)
	goto a
}
func Fn30817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, q, e, f, g, k, l, n, o, r i
	var s, t, w, x, y, z, A, B, C j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	c = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	d = 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	e = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = t
	f = 40
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	g = 10841320
	*I(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = e
	*J(p.Add(a, v(u(b))+32)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = w
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = y
	k = 64
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = z
	*I(p.Add(a, v(u(b))+48)) = g
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = A
	l = 80
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	n = 88
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = C
	o = 96
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 2))) = h(r)
	*I(p.Add(a, v(u(l0))+4)) = b + 104
	return
}
func Fn31490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn31498(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn31479(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn31479(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn31479(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn31479(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn31489(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn31500(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn31997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn32002(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn31986(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn31986(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn31986(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn31986(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn31996(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn32004(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn32488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn32493(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn32477(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn32477(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn32477(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn32477(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn32487(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn32495(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn32635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn32639(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn32624(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn32624(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn32624(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn32624(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn32634(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn32641(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn32856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, q, e, f, g, k, l, n, o, r i
	var s, t, w, x, y, z, A, B, C j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = s
	c = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	d = 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	e = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = t
	f = 40
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	g = 10841392
	*I(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = e
	*J(p.Add(a, v(u(b))+32)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = w
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = y
	k = 64
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = z
	*I(p.Add(a, v(u(b))+48)) = g
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = A
	l = 80
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	n = 88
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = C
	o = 96
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 2))) = h(r)
	*I(p.Add(a, v(u(l0))+4)) = b + 104
	return
}
func Fn33431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn33439(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn33420(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn33420(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn33420(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn33420(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn33430(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn33441(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn33947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn33952(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn33936(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn33936(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn33936(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn33936(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn33946(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn33954(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn34472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn34477(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn34461(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn34461(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn34461(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn34461(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn34471(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn34479(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn34619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn34623(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn34608(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn34608(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn34608(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn34608(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn34618(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn34625(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn36208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn36212(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn36197(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn36197(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn36197(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn36197(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn36207(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn36214(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn36299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn36303(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn36288(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn36288(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn36288(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn36288(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn36298(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn36305(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn36340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn36344(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn36329(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn36329(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn36329(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn36329(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn36339(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn36346(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn36382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn36386(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn36371(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn36371(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn36371(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn36371(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn36381(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn36388(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn36473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn36477(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn36462(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn36462(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn36462(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn36462(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn36472(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn36479(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn36514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, G, H, K, L, q, r, g, b, aQ, N, aR, aS, O, P, Q i
	var aT, R, aU, aV, S, aW, aX, T, U, V, W, X, s, Y, aY, Z i
	var aa, t, ab, ac, aZ, w, a0, a1, a2, ad, h, ae, af, ag, ah, ai i
	var f, aj, ak, al, e, am, an, a3, ao, a4, ap, aq, ar, a5, c, as i
	var at, au, av, x, k, aw, ax, ay, az, aA, y, aB, a6, aC, a7, l i
	var z, d, A, B, C, aD, a8, aE, aF, aG, D, n, aH, aI, aJ, aK i
	var aL, E, aM, a9, aN, ba, bb, F, o, aO i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl j
	aP = m.G0
	G = aP - 32
	m.G0 = G
	if l0 != l1 {
		goto d
	}
	aO = l2
e:
	m.G0 = G + 32
	return aO
d:
	H = l1 - l0
	K = base.I32_div_s(H, i(20))
	if H < 21 {
		goto c
	}
	L = i(u(K+-2) >> 1)
	q = L
	r = l0 + L*20
f:
	if q < 0 {
		goto c
	}
	Fn36518(m, l0, l3, K, r)
	a = m.M
	q = q + -1
	r = r + -20
	goto f
g:
	g = base.I32_div_s(l1-l0, i(20))
	b = l1
h:
	if b == l2 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aS = Fn29684(m, aQ+N, aR+N)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, v(u(b))+16))
	if aS != 0 {
		goto j
	}
	Q = 4
	aT = Fn29683(m, P+Q, O+Q)
	a = m.M
	e = aT
a:
	if e == 0 {
		goto k
	}
	bc = *J(p.Add(a, u(b)))
	bd = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bd
	am = 16
	an = b + am
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = l0 + am
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = a4
	ap = 8
	aq = b + ap
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + ap
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = bf
	*J(p.Add(a, u(l0))) = bc
	*I(p.Add(a, u(ao))) = a3
	*J(p.Add(a, u(ar))) = be
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	as = base.I32_div_s(l0-l0, i(20))
	if g < 2 {
		goto b
	}
	at = i(u(g+-2) >> 1)
	if at < as {
		goto b
	}
	au = 1
	av = as << (uint(au) % 32)
	x = av | au
	k = l0 + x*20
	aw = av + 2
	if g <= aw {
		y = k
		aB = x
		goto l
	}
	ax = k + 20
	ay = Fn36503(m, l3, k, ax)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = k
n:
	if ay != 0 {
		goto o
	}
	aA = x
p:
	y = az
	aB = aA
l:
	a6 = Fn36503(m, l3, y, l0)
	a = m.M
	if a6 != 0 {
		goto b
	}
	aC = 16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a7
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bg
	bh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bh
	z = l0
	A = y
	C = aB
	l = z
	d = A
	B = C
q:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bi
	aD = 16
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aD)), 0, 4))) = a8
	aE = 8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 8))) = bj
	if at < B {
		goto r
	}
	aF = 1
	aG = B << (uint(aF) % 32)
	D = aG | aF
	n = l0 + D*20
	aH = aG + 2
	if g <= aH {
		E = n
		aM = D
		goto s
	}
	aI = n + 20
	aJ = Fn36503(m, l3, n, aI)
	a = m.M
	if aJ != 0 {
		goto t
	}
	aK = n
u:
	if aJ != 0 {
		goto v
	}
	aL = D
w:
	E = aK
	aM = aL
s:
	a9 = Fn36503(m, l3, E, c+8)
	a = m.M
	if a9 == 0 {
		z = d
		A = E
		C = aM
		l = z
		d = A
		B = C
		goto q
	}
r:
	bk = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(d))) = bk
	aN = 16
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aN)), 0, 4))) = ba
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = bl
b:
	m.G0 = c + 32
k:
	b = b + 20
	goto h
c:
	goto g
i:
	bb = base.I32_div_s(l1-l0, i(20))
	F = l1
	o = bb
x:
	if 1 < o {
		goto y
	}
	aO = b
	goto e
j:
	R = 24
	aU = Fn29687(m, P+R, O+R)
	a = m.M
	if aU == 0 {
		aV = *I(p.Add(a, v(u(b))+16))
		S = 24
		aW = *I(p.Add(a, v(u(l0))+16))
		aX = Fn29606(m, aV+S, aW+S)
		a = m.M
		e = aX
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	X = V + W
	s = 2
	Y = 1073741820
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(X)>>(uint(s)%32))&Y)), 0, 4)))
	Z = 15
	aa = 248
	t = aY + X&Z*aa
	ab = *I(p.Add(a, u(b)))
	ac = W + ab
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ac)>>(uint(s)%32))&Y)), 0, 4)))
	w = aZ + ac&Z*aa
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if a0 != s {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if a1 == 2 {
		a2 = Fn36513(m, l3, b, l0)
		a = m.M
		e = a2
		goto a
	}
z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	h = 3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	af = base.B2i32(ad == h) & base.B2i32(ae == h)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ai = base.B2i32(ag != h) | base.B2i32(ah != h)
	if ai != 0 {
		goto A
	}
	if af == 0 {
		e = 1
		goto a
	}
A:
	if ai&af != 0 {
		e = 0
		goto a
	}
	f = 1
	aj = base.B2i32(ad == f) & base.B2i32(ae == f)
	ak = base.B2i32(ag != f) | base.B2i32(ah != f)
	if ak != 0 {
		goto B
	}
	if aj == 0 {
		al = f
		goto C
	}
B:
	al = base.B2i32(u(ab) < u(V)) & (ak&aj ^ 1)
C:
	e = al
	goto a
m:
	az = ax
	goto n
o:
	aA = aw
	goto p
t:
	aK = aI
	goto u
v:
	aL = aH
	goto w
y:
	Fn36520(m, l0, F, l3, o)
	a = m.M
	F = F + -20
	o = o + -1
	goto x
}
func Fn38031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, k, C, l, E, n, o, F, c, G, H, q, e, J i
	var K, L, N, O, f, P, r, Q, R, S, s, t, w, T, U, V i
	var W, X, Y, Z, aa, g, ab, ac, ad, ae, af, ag, x, ah, j, ai i
	var aj, h i
	var ak, al d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y == 3 {
		h = 0
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	k = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if u(k) < 2 {
		h = 1
		goto a
	}
	if k != 2 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = E + -24
	o = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(c))) = al
	G = Fn29370(m, c+8, c)
	a = m.M
	if G == o {
		q = o
		goto f
	}
	H = Fn29440(m, l, n)
	a = m.M
	q = H
f:
	m.G0 = c + 16
	if q == 0 {
		goto c
	}
	e = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 2, 1))))
	if K != 70 {
		goto g
	}
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
d:
	ah = *I(p.Add(a, v(u(l0))+8))
	j = ah
e:
	if j == 3 {
		h = 0
		goto a
	}
	ai = *I(p.Add(a, u(l0)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 9, 1))))
	h = aj ^ 1
a:
	return h & 1
b:
	return 0
c:
	f = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 2, 1))))
	if r == 70 {
		goto h
	}
	if r != 48 {
		goto i
	}
h:
	Q = 1
	*B(p.Add(a, v(u(f))+9)) = b(Q)
j:
	s = *I(p.Add(a, v(u(l0))+8))
	t = 1
	w = s | t
	*I(p.Add(a, v(u(l0))+8)) = w
	if u(t) < u(s) {
		j = w
		goto e
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	V = Fn29384(m, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto k
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Z = Fn29384(m, X, Y+-24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto d
	}
k:
	g = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 5, 1))))
	if ac != 70 {
		goto l
	}
	ad = 1
	*B(p.Add(a, v(u(g))+9)) = b(ad)
m:
	ag = *I(p.Add(a, v(u(l0))+8))
	x = ag | 2
	*I(p.Add(a, v(u(l0))+8)) = x
	j = x
	goto e
g:
	N = i(*B(p.Add(a, v(u(e))+2)))
	if 245 < u((N+-58)&255) {
		goto n
	}
	O = 48
	*B(p.Add(a, v(u(e))+2)) = b(O)
n:
	goto d
i:
	R = i(*B(p.Add(a, v(u(f))+2)))
	if 246 < u((R+-58)&255) {
		goto o
	}
	S = 49
	*B(p.Add(a, v(u(f))+2)) = b(S)
o:
	goto j
l:
	ae = i(*B(p.Add(a, v(u(g))+5)))
	if 245 < u((ae+-58)&255) {
		goto p
	}
	af = 48
	*B(p.Add(a, v(u(g))+5)) = b(af)
p:
	goto m
}
func Fn38034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, k, C, l, E, n, o, F, c, G, H, q, e, J i
	var K, L, N, O, f, P, r, Q, R, S, s, t, w, T, U, V i
	var W, X, Y, Z, aa, g, ab, ac, ad, ae, af, ag, x, ah, j, ai i
	var aj, h i
	var ak, al d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y == 3 {
		h = 0
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	k = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if u(k) < 2 {
		h = 1
		goto a
	}
	if k != 2 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = E + -24
	o = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(c))) = al
	G = Fn29370(m, c+8, c)
	a = m.M
	if G == o {
		q = o
		goto f
	}
	H = Fn29440(m, l, n)
	a = m.M
	q = H
f:
	m.G0 = c + 16
	if q == 0 {
		goto c
	}
	e = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 6, 1))))
	if K != 70 {
		goto g
	}
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
d:
	ah = *I(p.Add(a, v(u(l0))+8))
	j = ah
e:
	if j == 3 {
		h = 0
		goto a
	}
	ai = *I(p.Add(a, u(l0)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 9, 1))))
	h = aj ^ 1
a:
	return h & 1
b:
	return 0
c:
	f = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 6, 1))))
	if r == 70 {
		goto h
	}
	if r != 48 {
		goto i
	}
h:
	Q = 1
	*B(p.Add(a, v(u(f))+9)) = b(Q)
j:
	s = *I(p.Add(a, v(u(l0))+8))
	t = 1
	w = s | t
	*I(p.Add(a, v(u(l0))+8)) = w
	if u(t) < u(s) {
		j = w
		goto e
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	V = Fn29384(m, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto k
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Z = Fn29384(m, X, Y+-24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto d
	}
k:
	g = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if ac != 70 {
		goto l
	}
	ad = 1
	*B(p.Add(a, v(u(g))+9)) = b(ad)
m:
	ag = *I(p.Add(a, v(u(l0))+8))
	x = ag | 2
	*I(p.Add(a, v(u(l0))+8)) = x
	j = x
	goto e
g:
	N = i(*B(p.Add(a, v(u(e))+6)))
	if 245 < u((N+-58)&255) {
		goto n
	}
	O = 48
	*B(p.Add(a, v(u(e))+6)) = b(O)
n:
	goto d
i:
	R = i(*B(p.Add(a, v(u(f))+6)))
	if 246 < u((R+-58)&255) {
		goto o
	}
	S = 49
	*B(p.Add(a, v(u(f))+6)) = b(S)
o:
	goto j
l:
	ae = i(*B(p.Add(a, v(u(g))+7)))
	if 245 < u((ae+-58)&255) {
		goto p
	}
	af = 48
	*B(p.Add(a, v(u(g))+7)) = b(af)
p:
	goto m
}
func Fn38191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, n, B, C, D, t, w, o, c, E, F, ac, ad, ae, d, G i
	var H, J, K, L, e, N, O, P, af, ag, q, Q, R, g, ah, ai i
	var S, x, y, h, b, j, r, k, T, U, V, f, W, X, Y, aj i
	var ak, l, z, Z, al, am, A, s, aa i
	ab = m.G0
	n = ab - 176
	m.G0 = n
	if l0 != l1 {
		goto h
	}
	aa = l2
i:
	m.G0 = n + 176
	return aa
h:
	B = l1 - l0
	C = base.I32_div_s(B, i(168))
	if B < 169 {
		goto d
	}
	D = i(u(C+-2) >> 1)
	t = D
	w = l0 + D*168
j:
	if t < 0 {
		goto d
	}
	Fn38193(m, l0, l3, C, w)
	a = m.M
	t = t + -1
	w = w + -168
	goto j
k:
	o = base.I32_div_s(l1-l0, i(168))
	c = l1
l:
	if c == l2 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if E < F {
		goto n
	}
	if E != F {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ad <= ac {
		goto e
	}
n:
	base.MemoryCopy(m, n+8, c, i(168))
	base.MemoryCopy(m, c, l0, i(164))
	base.MemoryCopy(m, l0, n+8, i(164))
	ae = m.G0
	d = ae - 160
	m.G0 = d
	G = base.I32_div_s(l0-l0, i(168))
	if o < 2 {
		goto a
	}
	H = i(u(o+-2) >> 1)
	if H < G {
		goto a
	}
	J = 1
	K = G << (uint(J) % 32)
	L = K | J
	e = l0 + L*168
	N = K + 2
	if o <= N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if O < P {
		goto o
	}
	if O != P {
		goto b
	}
	af = *I(p.Add(a, v(u(e))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if ag <= af {
		goto b
	}
o:
	q = e + 168
	Q = N
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	g = *I(p.Add(a, v(u(l0))+104))
	if R < g {
		goto a
	}
	if R == g {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = ah
r:
	base.MemoryCopy(m, d+56, l0, i(104))
	base.MemoryCopy(m, d, l0+112, i(56))
	h = l0
	j = q
	k = Q
	y = h
	b = j
	r = k
f:
	base.MemoryCopy(m, y, b, i(164))
	if H < r {
		goto g
	}
	T = 1
	U = r << (uint(T) % 32)
	V = U | T
	f = l0 + V*168
	W = U + 2
	if o <= W {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if X < Y {
		goto s
	}
	if X != Y {
		goto c
	}
	aj = *I(p.Add(a, v(u(f))+108))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if ak <= aj {
		goto c
	}
s:
	l = f + 168
	z = W
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if Z < g {
		goto g
	}
	if Z != g {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if x <= al {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
g:
	base.MemoryCopy(m, b, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = x
	*I(p.Add(a, v(u(b))+104)) = g
	base.MemoryCopy(m, b+112, d, i(52))
a:
	m.G0 = d + 160
e:
	c = c + 168
	goto l
d:
	goto k
m:
	am = base.I32_div_s(l1-l0, i(168))
	A = l1
	s = am
u:
	if 1 < s {
		goto v
	}
	aa = c
	goto i
b:
	q = e
	Q = L
	goto p
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ai < S {
		goto a
	}
	x = S
	goto r
c:
	l = f
	z = V
	goto t
v:
	Fn38195(m, l0, A, l3, s)
	a = m.M
	A = A + -168
	s = s + -1
	goto u
}
func Fn38350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, j, y, z, A, C, k, c, l, D, d, E, F, G i
	var H, J, e, K, n, L, N, O, o, q, r, P, Q, R, S, T i
	var U, V, W, f, X, Y, Z, aa, ab, ac, s, ad, h, ae, af, g i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 3 {
		g = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	j = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(j) < 2 {
		g = 1
		goto a
	}
	if j != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = m.G0
	k = 32
	c = C - k
	m.G0 = c
	l = c + 16
	Fn29839(m, z, l)
	a = m.M
	Fn29839(m, A+-24, c)
	a = m.M
	D = Fn29840(m, l, c)
	a = m.M
	m.G0 = c + k
	if D == 0 {
		goto c
	}
	d = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	if F != 70 {
		goto f
	}
	G = 1
	*B(p.Add(a, v(u(d))+9)) = b(G)
d:
	ad = *I(p.Add(a, v(u(l0))+8))
	h = ad
e:
	if h == 3 {
		g = 0
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 9, 1))))
	g = af ^ 1
a:
	return g & 1
b:
	return 0
c:
	e = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if n == 70 {
		goto g
	}
	if n != 48 {
		goto h
	}
g:
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
i:
	o = *I(p.Add(a, v(u(l0))+8))
	q = 1
	r = o | q
	*I(p.Add(a, v(u(l0))+8)) = r
	if u(q) < u(o) {
		h = r
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = Fn29337(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29337(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
j:
	f = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 5, 1))))
	if Y != 70 {
		goto k
	}
	Z = 1
	*B(p.Add(a, v(u(f))+9)) = b(Z)
l:
	ac = *I(p.Add(a, v(u(l0))+8))
	s = ac | 2
	*I(p.Add(a, v(u(l0))+8)) = s
	h = s
	goto e
f:
	H = i(*B(p.Add(a, v(u(d))+2)))
	if 245 < u((H+-58)&255) {
		goto m
	}
	J = 48
	*B(p.Add(a, v(u(d))+2)) = b(J)
m:
	goto d
h:
	N = i(*B(p.Add(a, v(u(e))+2)))
	if 246 < u((N+-58)&255) {
		goto n
	}
	O = 49
	*B(p.Add(a, v(u(e))+2)) = b(O)
n:
	goto i
k:
	aa = i(*B(p.Add(a, v(u(f))+5)))
	if 245 < u((aa+-58)&255) {
		goto o
	}
	ab = 48
	*B(p.Add(a, v(u(f))+5)) = b(ab)
o:
	goto l
}
func Fn38351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, j, y, z, A, C, k, c, l, D, d, E, F, G i
	var H, J, e, K, n, L, N, O, o, q, r, P, Q, R, S, T i
	var U, V, W, f, X, Y, Z, aa, ab, ac, s, ad, h, ae, af, g i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 3 {
		g = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	j = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(j) < 2 {
		g = 1
		goto a
	}
	if j != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = m.G0
	k = 32
	c = C - k
	m.G0 = c
	l = c + 16
	Fn29839(m, z, l)
	a = m.M
	Fn29839(m, A+-24, c)
	a = m.M
	D = Fn29840(m, l, c)
	a = m.M
	m.G0 = c + k
	if D == 0 {
		goto c
	}
	d = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 6, 1))))
	if F != 70 {
		goto f
	}
	G = 1
	*B(p.Add(a, v(u(d))+9)) = b(G)
d:
	ad = *I(p.Add(a, v(u(l0))+8))
	h = ad
e:
	if h == 3 {
		g = 0
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 9, 1))))
	g = af ^ 1
a:
	return g & 1
b:
	return 0
c:
	e = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if n == 70 {
		goto g
	}
	if n != 48 {
		goto h
	}
g:
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
i:
	o = *I(p.Add(a, v(u(l0))+8))
	q = 1
	r = o | q
	*I(p.Add(a, v(u(l0))+8)) = r
	if u(q) < u(o) {
		h = r
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = Fn29337(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29337(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
j:
	f = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 7, 1))))
	if Y != 70 {
		goto k
	}
	Z = 1
	*B(p.Add(a, v(u(f))+9)) = b(Z)
l:
	ac = *I(p.Add(a, v(u(l0))+8))
	s = ac | 2
	*I(p.Add(a, v(u(l0))+8)) = s
	h = s
	goto e
f:
	H = i(*B(p.Add(a, v(u(d))+6)))
	if 245 < u((H+-58)&255) {
		goto m
	}
	J = 48
	*B(p.Add(a, v(u(d))+6)) = b(J)
m:
	goto d
h:
	N = i(*B(p.Add(a, v(u(e))+6)))
	if 246 < u((N+-58)&255) {
		goto n
	}
	O = 49
	*B(p.Add(a, v(u(e))+6)) = b(O)
n:
	goto i
k:
	aa = i(*B(p.Add(a, v(u(f))+7)))
	if 245 < u((aa+-58)&255) {
		goto o
	}
	ab = 48
	*B(p.Add(a, v(u(f))+7)) = b(ab)
o:
	goto l
}
func Fn38493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, n, B, C, D, t, w, o, c, E, F, ac, ad, ae, d, G i
	var H, J, K, L, e, N, O, P, af, ag, q, Q, R, g, ah, ai i
	var S, x, y, h, b, j, r, k, T, U, V, f, W, X, Y, aj i
	var ak, l, z, Z, al, am, A, s, aa i
	ab = m.G0
	n = ab - 176
	m.G0 = n
	if l0 != l1 {
		goto h
	}
	aa = l2
i:
	m.G0 = n + 176
	return aa
h:
	B = l1 - l0
	C = base.I32_div_s(B, i(168))
	if B < 169 {
		goto d
	}
	D = i(u(C+-2) >> 1)
	t = D
	w = l0 + D*168
j:
	if t < 0 {
		goto d
	}
	Fn38495(m, l0, l3, C, w)
	a = m.M
	t = t + -1
	w = w + -168
	goto j
k:
	o = base.I32_div_s(l1-l0, i(168))
	c = l1
l:
	if c == l2 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if E < F {
		goto n
	}
	if E != F {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ad <= ac {
		goto e
	}
n:
	base.MemoryCopy(m, n+8, c, i(168))
	base.MemoryCopy(m, c, l0, i(164))
	base.MemoryCopy(m, l0, n+8, i(164))
	ae = m.G0
	d = ae - 160
	m.G0 = d
	G = base.I32_div_s(l0-l0, i(168))
	if o < 2 {
		goto a
	}
	H = i(u(o+-2) >> 1)
	if H < G {
		goto a
	}
	J = 1
	K = G << (uint(J) % 32)
	L = K | J
	e = l0 + L*168
	N = K + 2
	if o <= N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if O < P {
		goto o
	}
	if O != P {
		goto b
	}
	af = *I(p.Add(a, v(u(e))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if ag <= af {
		goto b
	}
o:
	q = e + 168
	Q = N
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	g = *I(p.Add(a, v(u(l0))+104))
	if R < g {
		goto a
	}
	if R == g {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = ah
r:
	base.MemoryCopy(m, d+56, l0, i(104))
	base.MemoryCopy(m, d, l0+112, i(56))
	h = l0
	j = q
	k = Q
	y = h
	b = j
	r = k
f:
	base.MemoryCopy(m, y, b, i(164))
	if H < r {
		goto g
	}
	T = 1
	U = r << (uint(T) % 32)
	V = U | T
	f = l0 + V*168
	W = U + 2
	if o <= W {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if X < Y {
		goto s
	}
	if X != Y {
		goto c
	}
	aj = *I(p.Add(a, v(u(f))+108))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if ak <= aj {
		goto c
	}
s:
	l = f + 168
	z = W
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if Z < g {
		goto g
	}
	if Z != g {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if x <= al {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
g:
	base.MemoryCopy(m, b, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = x
	*I(p.Add(a, v(u(b))+104)) = g
	base.MemoryCopy(m, b+112, d, i(52))
a:
	m.G0 = d + 160
e:
	c = c + 168
	goto l
d:
	goto k
m:
	am = base.I32_div_s(l1-l0, i(168))
	A = l1
	s = am
u:
	if 1 < s {
		goto v
	}
	aa = c
	goto i
b:
	q = e
	Q = L
	goto p
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ai < S {
		goto a
	}
	x = S
	goto r
c:
	l = f
	z = V
	goto t
v:
	Fn38497(m, l0, A, l3, s)
	a = m.M
	A = A + -168
	s = s + -1
	goto u
}
func Fn38771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, n, B, C, D, t, w, o, c, E, F, ac, ad, ae, d, G i
	var H, J, K, L, e, N, O, P, af, ag, q, Q, R, g, ah, ai i
	var S, x, y, h, b, j, r, k, T, U, V, f, W, X, Y, aj i
	var ak, l, z, Z, al, am, A, s, aa i
	ab = m.G0
	n = ab - 176
	m.G0 = n
	if l0 != l1 {
		goto h
	}
	aa = l2
i:
	m.G0 = n + 176
	return aa
h:
	B = l1 - l0
	C = base.I32_div_s(B, i(168))
	if B < 169 {
		goto d
	}
	D = i(u(C+-2) >> 1)
	t = D
	w = l0 + D*168
j:
	if t < 0 {
		goto d
	}
	Fn38773(m, l0, l3, C, w)
	a = m.M
	t = t + -1
	w = w + -168
	goto j
k:
	o = base.I32_div_s(l1-l0, i(168))
	c = l1
l:
	if c == l2 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if E < F {
		goto n
	}
	if E != F {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ad <= ac {
		goto e
	}
n:
	base.MemoryCopy(m, n+8, c, i(168))
	base.MemoryCopy(m, c, l0, i(164))
	base.MemoryCopy(m, l0, n+8, i(164))
	ae = m.G0
	d = ae - 160
	m.G0 = d
	G = base.I32_div_s(l0-l0, i(168))
	if o < 2 {
		goto a
	}
	H = i(u(o+-2) >> 1)
	if H < G {
		goto a
	}
	J = 1
	K = G << (uint(J) % 32)
	L = K | J
	e = l0 + L*168
	N = K + 2
	if o <= N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if O < P {
		goto o
	}
	if O != P {
		goto b
	}
	af = *I(p.Add(a, v(u(e))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if ag <= af {
		goto b
	}
o:
	q = e + 168
	Q = N
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	g = *I(p.Add(a, v(u(l0))+104))
	if R < g {
		goto a
	}
	if R == g {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = ah
r:
	base.MemoryCopy(m, d+56, l0, i(104))
	base.MemoryCopy(m, d, l0+112, i(56))
	h = l0
	j = q
	k = Q
	y = h
	b = j
	r = k
f:
	base.MemoryCopy(m, y, b, i(164))
	if H < r {
		goto g
	}
	T = 1
	U = r << (uint(T) % 32)
	V = U | T
	f = l0 + V*168
	W = U + 2
	if o <= W {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if X < Y {
		goto s
	}
	if X != Y {
		goto c
	}
	aj = *I(p.Add(a, v(u(f))+108))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if ak <= aj {
		goto c
	}
s:
	l = f + 168
	z = W
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if Z < g {
		goto g
	}
	if Z != g {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if x <= al {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
g:
	base.MemoryCopy(m, b, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = x
	*I(p.Add(a, v(u(b))+104)) = g
	base.MemoryCopy(m, b+112, d, i(52))
a:
	m.G0 = d + 160
e:
	c = c + 168
	goto l
d:
	goto k
m:
	am = base.I32_div_s(l1-l0, i(168))
	A = l1
	s = am
u:
	if 1 < s {
		goto v
	}
	aa = c
	goto i
b:
	q = e
	Q = L
	goto p
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ai < S {
		goto a
	}
	x = S
	goto r
c:
	l = f
	z = V
	goto t
v:
	Fn38775(m, l0, A, l3, s)
	a = m.M
	A = A + -168
	s = s + -1
	goto u
}
func Fn39014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, n, B, C, D, t, w, o, c, E, F, ac, ad, ae, d, G i
	var H, J, K, L, e, N, O, P, af, ag, q, Q, R, g, ah, ai i
	var S, x, y, h, b, j, r, k, T, U, V, f, W, X, Y, aj i
	var ak, l, z, Z, al, am, A, s, aa i
	ab = m.G0
	n = ab - 176
	m.G0 = n
	if l0 != l1 {
		goto h
	}
	aa = l2
i:
	m.G0 = n + 176
	return aa
h:
	B = l1 - l0
	C = base.I32_div_s(B, i(168))
	if B < 169 {
		goto d
	}
	D = i(u(C+-2) >> 1)
	t = D
	w = l0 + D*168
j:
	if t < 0 {
		goto d
	}
	Fn39016(m, l0, l3, C, w)
	a = m.M
	t = t + -1
	w = w + -168
	goto j
k:
	o = base.I32_div_s(l1-l0, i(168))
	c = l1
l:
	if c == l2 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if E < F {
		goto n
	}
	if E != F {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ad <= ac {
		goto e
	}
n:
	base.MemoryCopy(m, n+8, c, i(168))
	base.MemoryCopy(m, c, l0, i(164))
	base.MemoryCopy(m, l0, n+8, i(164))
	ae = m.G0
	d = ae - 160
	m.G0 = d
	G = base.I32_div_s(l0-l0, i(168))
	if o < 2 {
		goto a
	}
	H = i(u(o+-2) >> 1)
	if H < G {
		goto a
	}
	J = 1
	K = G << (uint(J) % 32)
	L = K | J
	e = l0 + L*168
	N = K + 2
	if o <= N {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if O < P {
		goto o
	}
	if O != P {
		goto b
	}
	af = *I(p.Add(a, v(u(e))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if ag <= af {
		goto b
	}
o:
	q = e + 168
	Q = N
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	g = *I(p.Add(a, v(u(l0))+104))
	if R < g {
		goto a
	}
	if R == g {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = ah
r:
	base.MemoryCopy(m, d+56, l0, i(104))
	base.MemoryCopy(m, d, l0+112, i(56))
	h = l0
	j = q
	k = Q
	y = h
	b = j
	r = k
f:
	base.MemoryCopy(m, y, b, i(164))
	if H < r {
		goto g
	}
	T = 1
	U = r << (uint(T) % 32)
	V = U | T
	f = l0 + V*168
	W = U + 2
	if o <= W {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if X < Y {
		goto s
	}
	if X != Y {
		goto c
	}
	aj = *I(p.Add(a, v(u(f))+108))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if ak <= aj {
		goto c
	}
s:
	l = f + 168
	z = W
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if Z < g {
		goto g
	}
	if Z != g {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if x <= al {
		h = b
		j = l
		k = z
		y = h
		b = j
		r = k
		goto f
	}
g:
	base.MemoryCopy(m, b, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = x
	*I(p.Add(a, v(u(b))+104)) = g
	base.MemoryCopy(m, b+112, d, i(52))
a:
	m.G0 = d + 160
e:
	c = c + 168
	goto l
d:
	goto k
m:
	am = base.I32_div_s(l1-l0, i(168))
	A = l1
	s = am
u:
	if 1 < s {
		goto v
	}
	aa = c
	goto i
b:
	q = e
	Q = L
	goto p
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ai < S {
		goto a
	}
	x = S
	goto r
c:
	l = f
	z = V
	goto t
v:
	Fn39018(m, l0, A, l3, s)
	a = m.M
	A = A + -168
	s = s + -1
	goto u
}
func Fn39291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn39624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, c, e, f, x, y, k, z, l, n, o, A, C, D i
	var q, r, g, E, F, s, t, G, H, w, J i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = 6
	if d&h == h {
		goto a
	}
	j = 0
	c = l1
	e = j
	f = j
c:
	if c == l2 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch x + -1 {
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
		g = d
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 247 < u((A+-58)&255) {
		q = d
		goto h
	}
	C = 50
	*B(p.Add(a, u(o))) = b(C)
	D = *I(p.Add(a, v(u(l0))+20))
	q = D
h:
	r = q | 5
	*I(p.Add(a, v(u(l0))+20)) = r
	g = r
g:
	if f&1 == 0 {
		t = g
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
	s = g | 2
	*I(p.Add(a, v(u(l0))+20)) = s
	t = s
i:
	if t == 7 {
		w = 1
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	w = H
j:
	J = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
	goto a
b:
	c = c + 144
	e = l
	f = n
	goto c
e:
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z != k {
		goto a
	}
	l = e
	n = k
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if y == 2 {
		l = 1
		n = f
		goto b
	}
	goto a
	goto a
}
func Fn40246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, w, x, y, z, l, e, n, A, B, C, E, F i
	var G, H, K, o, q, f, h, k, L, c, N, O, P, Q, g, R i
	var S, T, U, V, W, X, Y i
	var Z, aa j
	var ab, ac d
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = m.G0
	l = 32
	e = z - l
	m.G0 = e
	n = e + 16
	Fn29839(m, y, n)
	a = m.M
	Fn29839(m, l1, e)
	a = m.M
	A = Fn29840(m, n, e)
	a = m.M
	m.G0 = e + l
	if A != 0 {
		goto b
	}
d:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(H) < 3 {
		goto b
	}
	o = 8
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aa
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = q + -72
	h = q + -48
	k = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	N = Fn29296(m, l1, f)
	a = m.M
	if N != 0 {
		g = k
		goto c
	}
	O = Fn29296(m, l1, h)
	a = m.M
	if O != 0 {
		g = k
		goto c
	}
	P = Fn29296(m, f, h)
	a = m.M
	if P != 0 {
		g = k
		goto c
	}
	ab = Fn30095(m, f, l1, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ab
	ac = Fn30095(m, f, h, b)
	a = m.M
	*D(p.Add(a, u(c))) = ac
	Q = Fn30049(m, c+8, c)
	a = m.M
	g = Q
c:
	m.G0 = c + 16
	if g != 0 {
		goto b
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 44, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn33556(m, l0+4, T+-2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn40370(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var w, c, x, g, h, f, k, y, l, z, n, o, A, q, e, r i
	var s, t i
	var C, E, F, G j
	var H, K, L, N, O d
	w = m.G0
	c = w - 96
	m.G0 = c
	Fn32263(m, c+40, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = c + 88
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = f
	k = c + 68
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(f)
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(f)
	E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = E
	*I(p.Add(a, v(u(c))+84)) = g
	*I(p.Add(a, v(u(c))+80)) = g
	*I(p.Add(a, v(u(c))+64)) = f
	F = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = F
	G = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, u(c))) = G
	Fn40486(m, l0, c+16, c, c+39, c+56, c+72)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+64))
	z = i(*B(p.Add(a, u(k))))
	if z != 0 {
		goto b
	}
	n = 24
c:
	*I(p.Add(a, v(u(c))+84)) = l + n
	*I(p.Add(a, v(u(c))+80)) = l
	o = c + 80
	A = m.G0
	q = 48
	e = A - q
	m.G0 = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = H
	K = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = K
	s = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = s
	*I(p.Add(a, u(e))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = N
	O = Fn40483(m, l0, e, e+24)
	a = m.M
	m.G0 = e + q
	m.G0 = c + 96
	return O
a:
	return d(0)
b:
	n = 0
	goto c
}
func Fn40764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, l, n, o, q, e, H, K, r, L, s, N, t, w i
	var O, x, y, h, P, z, f, A, Q, R, C, g, E, S i
	var T, U, V, W d
	var X, Y, F j
	_, _ = H, S
	k = 0
	G = m.G0
	c = G - 96
	m.G0 = c
	l = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = U
	*I(p.Add(a, v(u(c))+48)) = l
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = W
	q = 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = Y
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(k)
	e = c + q
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = F
	*J(p.Add(a, v(u(c))+8)) = F
	H = Fn40735(m, c+32, l0, c+72, c+48, e)
	a = m.M
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if K != 0 {
		y = k
		goto a
	}
	r = *I(p.Add(a, v(u(e))+8))
	if r == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(e))+12))
	if L == 0 {
		goto b
	}
	s = *I(p.Add(a, u(e)))
	if r < 1 {
		goto d
	}
	N = *I(p.Add(a, v(u(e))+4))
	if s == 0-N {
		goto e
	}
	t = 1
f:
	h = t
c:
	if h != 0 {
		goto g
	}
	P = m.G0
	z = 32
	f = P - z
	m.G0 = f
	A = f + 16
	Fn29839(m, l0, A)
	a = m.M
	Fn29839(m, c+72, f)
	a = m.M
	Q = Fn29840(m, A, f)
	a = m.M
	m.G0 = f + z
	if Q == 0 {
		R = m.G0
		C = 32
		g = R - C
		m.G0 = g
		E = g + 16
		Fn29839(m, l0, E)
		a = m.M
		Fn29839(m, c+48, g)
		a = m.M
		S = Fn29840(m, E, g)
		a = m.M
		m.G0 = g + C
	}
g:
	m.G0 = c + 96
	return base.B2i32(h != 0)
a:
	h = y
	goto c
b:
	O = *I(p.Add(a, u(e)))
	if O != 0 {
		goto h
	}
	x = -1
i:
	y = x
	goto a
d:
	if s != 0 {
		goto j
	}
	w = -1
k:
	h = w
	goto c
e:
	t = -1
	goto f
j:
	w = 1
	goto k
h:
	x = 1
	goto i
}
func Fn41025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41891(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, f, h, j, k, l, b i
	var n, o, q, r, c, s, t, w, x d
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 7 {
		b = e
		goto b
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_ne(n, d(0)) != 0 {
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if base.F64_ne(o, d(0)) != 0 {
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if base.F64_ne(q, d(0)) != 0 {
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if base.F64_eq(r, d(0)) != 0 {
		b = e
		goto b
	}
a:
	f = 1
	h = base.AtomicLoad32_8u(m, i(0), i(18369984))
	if h&f != 0 {
		goto c
	}
	j = Fn8947(m, 18369984)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18369976, 8))) = 4527337695575248797
	Fn8949(m, 18369984)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	c = *D(p.Add(a, base.MemoryEA(m, 0, 18369976, 8)))
	s = *D(p.Add(a, v(u(l0))+32))
	*D(p.Add(a, v(u(l0))+32)) = base.F64_mul(c, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, v(u(l0))+40)) = base.F64_mul(c, t)
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*D(p.Add(a, v(u(l0))+48)) = base.F64_mul(c, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*D(p.Add(a, v(u(l0))+56)) = base.F64_add(base.F64_div(x, d(1e+06)), d(1))
	b = f
b:
	return b
d:
	return 0
}
func Fn41912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, c, k, l, n, o, q, b, r, d, s, t, w, x i
	var y j
	e = m.G0
	switch l2 {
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
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 10892176
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 10892184 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(r) < 9 {
		goto a
	}
	d = *I(p.Add(a, u(b)))
	if d == 0 {
		goto a
	}
	Fn9019(m, d)
	a = m.M
a:
	Fn9018(m, b, 16)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	*I(p.Add(a, u(l0))) = 0
	return
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	l = Fn41883(m, c, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto j
	}
	goto g
f:
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(f)
	*I(p.Add(a, u(l1))) = 10892176
	return
j:
	o = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, c, 16)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
i:
	return
h:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn42006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, k, s, G, f, t, H, I, g, w, J, K, L, h, x, N i
	var y, z, A, b, O, P, Q, R, l, S, T, n, o, U, V, W d
	var X, c, Y, Z, B, C, E, aa, ab, q, r, ac, ad, ae, af, e d
	F = m.G0
	k = F - 16
	m.G0 = k
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = z
	A = d(0)
	b = z
	s = 3
d:
	if s == 0 {
		goto e
	}
	G = m.G0
	f = G - 16
	m.G0 = f
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto f
	}
	if u(t) < 1044381696 {
		l = b
		goto c
	}
	O = Fn11988(m, b, d(0), 0)
	a = m.M
	l = O
c:
	m.G0 = f + 16
	S = *D(p.Add(a, v(u(l1))+16))
	I = m.G0
	g = I - 16
	m.G0 = g
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto g
	}
	if u(w) < 1045430272 {
		c = b
		goto a
	}
	T = Fn11985(m, b, d(0), 0)
	a = m.M
	c = T
a:
	m.G0 = g + 16
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = base.F64_mul(c, S)
	C = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(B, B)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_sub(base.F64_add(Y, Z), base.F64_mul(base.F64_mul(base.F64_mul(y, base.F64_mul(y, d(0.5))), l), C))
	E = Fn42001(m, k+8, l1+24, l0+312)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	*D(p.Add(a, u(l5))) = E
	A = C
	b = E
	s = s + -1
	goto d
e:
	aa = *D(p.Add(a, u(l2)))
	L = m.G0
	h = L - 16
	m.G0 = h
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(x) {
		goto i
	}
	if u(x) < 1044816030 {
		e = d(1)
		goto b
	}
	ab = Fn11982(m, b, d(0))
	a = m.M
	e = ab
b:
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(A, aa), e)
	m.G0 = k + 16
	return
f:
	if !(u(t) < 2146435072) {
		l = base.F64_sub(b, b)
		goto c
	}
	H = Fn11984(m, b, f)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	R = Fn11988(m, P, Q, H&1)
	a = m.M
	l = R
	goto c
g:
	if !(u(w) < 2146435072) {
		c = base.F64_sub(b, b)
		goto a
	}
	J = Fn11984(m, b, g)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	o = *D(p.Add(a, u(g)))
	switch J & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	U = Fn11985(m, o, n, 1)
	a = m.M
	c = U
	goto a
l:
	X = Fn11982(m, o, n)
	a = m.M
	c = base.F64_neg(X)
	goto a
k:
	W = Fn11985(m, o, n, 1)
	a = m.M
	c = base.F64_neg(W)
	goto a
j:
	V = Fn11982(m, o, n)
	a = m.M
	c = V
	goto a
h:
	return
i:
	if !(u(x) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	N = Fn11984(m, b, h)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	r = *D(p.Add(a, u(h)))
	switch N & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	ac = Fn11982(m, r, q)
	a = m.M
	e = ac
	goto b
o:
	af = Fn11985(m, r, q, 1)
	a = m.M
	e = af
	goto b
n:
	ae = Fn11982(m, r, q)
	a = m.M
	e = base.F64_neg(ae)
	goto b
m:
	ad = Fn11985(m, r, q, 1)
	a = m.M
	e = base.F64_neg(ad)
	goto b
}
func Fn42527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, ab, ac, ad, ae, r, H, af, ag, s, I, ah, h, t, P, ai i
	var w, K, aj, ak, x, L, al i
	var am, Q, k, an, y, z, ao, ap, aq, ar, l, R, S, T, U, as d
	var q, at, au, av, aw, A, f, g, c, N, e, V, W, ax, ay, X d
	var Y, O, B, az, b, aA, C, E, aB, aC, aD, aE, n, aF, F, G d
	var aG, aH, aI, aJ, o d
	var Z j
	aa = base.AtomicLoad32_8u(m, i(0), i(18375200))
	if aa&1 != 0 {
		goto g
	}
	ab = Fn8947(m, 18375200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
	if ab == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375192, 8))) = 4609753056924675352
	Fn8949(m, 18375200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
g:
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_eq(am, d(0)) != 0 {
		goto j
	}
	Q = *D(p.Add(a, v(u(l0))+16))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	ae = m.G0
	r = ae - 16
	m.G0 = r
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto k
	}
	if u(H) < 1045430272 {
		l = k
		goto a
	}
	an = Fn11985(m, k, d(0), 0)
	a = m.M
	l = an
a:
	m.G0 = r + 16
	R = *D(p.Add(a, base.MemoryEA(m, 0, 18375192, 8)))
	S = d(1)
	T = base.F64_mul(Q, l)
	U = d(0.5)
	as = Fn9793(m, base.F64_div(base.F64_sub(S, T), base.F64_add(T, S)), base.F64_mul(Q, U))
	a = m.M
	q = base.F64_mul(base.F64_add(k, R), U)
	ag = m.G0
	s = ag - 16
	m.G0 = s
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto l
	}
	if u(I) < 1044381696 {
		A = q
		goto e
	}
	at = Fn11988(m, q, d(0), 0)
	a = m.M
	A = at
e:
	m.G0 = s + 16
	f = base.F64_mul(as, A)
	Z = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(j(v(Z)>>32)) & 2147483647
	if u(h) < 1141899264 {
		goto m
	}
	if base.F64_ne(f, f) != 0 {
		O = f
		goto f
	}
	B = base.F64_copysign(d(1.5707963267948966), f)
i:
	b = base.F64_sub(base.F64_add(B, B), R)
n:
	ai = m.G0
	w = ai - 16
	m.G0 = w
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto o
	}
	if u(K) < 1044816030 {
		n = d(1)
		goto b
	}
	aA = Fn11982(m, b, d(0))
	a = m.M
	n = aA
b:
	m.G0 = w + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
	ak = m.G0
	x = ak - 16
	m.G0 = x
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto p
	}
	if u(L) < 1045430272 {
		o = b
		goto c
	}
	aF = Fn11985(m, b, d(0), 0)
	a = m.M
	o = aF
c:
	m.G0 = x + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = o
	return
h:
	return
j:
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	b = az
	goto n
k:
	if !(u(H) < 2146435072) {
		l = base.F64_sub(k, k)
		goto a
	}
	af = Fn11984(m, k, r)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	z = *D(p.Add(a, u(r)))
	switch af & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ao = Fn11985(m, z, y, 1)
	a = m.M
	l = ao
	goto a
s:
	ar = Fn11982(m, z, y)
	a = m.M
	l = base.F64_neg(ar)
	goto a
r:
	aq = Fn11985(m, z, y, 1)
	a = m.M
	l = base.F64_neg(aq)
	goto a
q:
	ap = Fn11982(m, z, y)
	a = m.M
	l = ap
	goto a
l:
	if !(u(I) < 2146435072) {
		A = base.F64_sub(q, q)
		goto e
	}
	ah = Fn11984(m, q, s)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	aw = Fn11988(m, au, av, ah&1)
	a = m.M
	A = aw
	goto e
f:
	B = O
	goto i
m:
	if 1071382527 < u(h) {
		goto t
	}
	if 1044381696 <= u(h) {
		c = f
		t = -1
		goto d
	}
	O = f
	goto f
d:
	N = base.F64_mul(c, c)
	e = base.F64_mul(N, N)
	V = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	W = base.F64_mul(N, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(h) {
		goto u
	}
	B = base.F64_sub(c, base.F64_mul(c, base.F64_add(V, W)))
	goto i
t:
	g = base.F64_abs(f)
	if 1072889855 < u(h) {
		goto v
	}
	if 1072037887 < u(h) {
		goto w
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), d(-1)), base.F64_add(g, d(2)))
	t = 0
	goto d
v:
	if 1073971199 < u(h) {
		goto x
	}
	c = base.F64_div(base.F64_add(g, d(-1.5)), base.F64_add(base.F64_mul(g, d(1.5)), d(1)))
	t = 2
	goto d
w:
	c = base.F64_div(base.F64_add(g, d(-1)), base.F64_add(g, d(1)))
	t = 1
	goto d
x:
	c = base.F64_div(d(-1), g)
	t = 3
	goto d
u:
	P = t << 3
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 9826080, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 9826112, 8)))
	X = base.F64_sub(ax, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(V, W)), ay), c))
	if Z < 0 {
		goto y
	}
	Y = X
z:
	O = Y
	goto f
y:
	Y = base.F64_neg(X)
	goto z
o:
	if !(u(K) < 2146435072) {
		n = base.F64_sub(b, b)
		goto b
	}
	aj = Fn11984(m, b, w)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	E = *D(p.Add(a, u(w)))
	switch aj & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aB = Fn11982(m, E, C)
	a = m.M
	n = aB
	goto b
C:
	aE = Fn11985(m, E, C, 1)
	a = m.M
	n = aE
	goto b
B:
	aD = Fn11982(m, E, C)
	a = m.M
	n = base.F64_neg(aD)
	goto b
A:
	aC = Fn11985(m, E, C, 1)
	a = m.M
	n = base.F64_neg(aC)
	goto b
p:
	if !(u(L) < 2146435072) {
		o = base.F64_sub(b, b)
		goto c
	}
	al = Fn11984(m, b, x)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	G = *D(p.Add(a, u(x)))
	switch al & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aG = Fn11985(m, G, F, 1)
	a = m.M
	o = aG
	goto c
F:
	aJ = Fn11982(m, G, F)
	a = m.M
	o = base.F64_neg(aJ)
	goto c
E:
	aI = Fn11985(m, G, F, 1)
	a = m.M
	o = base.F64_neg(aI)
	goto c
D:
	aH = Fn11982(m, G, F)
	a = m.M
	o = aH
	goto c
}
func Fn42952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, h, x, z, b, A, c, B, C, E, F, G, H, K, L, N i
	var O, P, Q, R, k, t, T, U, l, w, V i
	var e, n, W, o, q, X, Y, Z, aa, f, ab, r, s, ac, ad, ae d
	var af, g d
	var ag, ah, ai j
	_ = L
	y = m.G0
	h = y - 16
	m.G0 = h
	x = Fn9012(m, 304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	b = Fn41958(m, x, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10979084
	c = Fn9646(m, h+4, 114676)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	e = Fn41900(m, l1, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto g
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	*I(p.Add(a, u(b))) = 10978620
	n = base.F64_div(base.F64_add(e, e), d(3))
	R = m.G0
	k = R - 16
	m.G0 = k
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto h
	}
	if u(t) < 1044816030 {
		f = d(1)
		goto a
	}
	W = Fn11982(m, n, d(0))
	a = m.M
	f = W
a:
	m.G0 = k + 16
	U = m.G0
	l = U - 16
	m.G0 = l
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto i
	}
	if u(w) < 1044816030 {
		g = d(1)
		goto b
	}
	ab = Fn11982(m, e, d(0))
	a = m.M
	g = ab
b:
	m.G0 = l + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = base.F64_div(g, f)
	m.G0 = h + 16
	return b
c:
	N = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, x, 304)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
e:
	return 0
d:
	K = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	L = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
f:
	E = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto j
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto d
h:
	if !(u(t) < 2146435072) {
		f = base.F64_sub(n, n)
		goto a
	}
	T = Fn11984(m, n, k)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	q = *D(p.Add(a, u(k)))
	switch T & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	X = Fn11982(m, q, o)
	a = m.M
	f = X
	goto a
m:
	aa = Fn11985(m, q, o, 1)
	a = m.M
	f = aa
	goto a
l:
	Z = Fn11982(m, q, o)
	a = m.M
	f = base.F64_neg(Z)
	goto a
k:
	Y = Fn11985(m, q, o, 1)
	a = m.M
	f = base.F64_neg(Y)
	goto a
i:
	if !(u(w) < 2146435072) {
		g = base.F64_sub(e, e)
		goto b
	}
	V = Fn11984(m, e, l)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	s = *D(p.Add(a, u(l)))
	switch V & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	ac = Fn11982(m, s, r)
	a = m.M
	g = ac
	goto b
p:
	af = Fn11985(m, s, r, 1)
	a = m.M
	g = af
	goto b
o:
	ae = Fn11982(m, s, r)
	a = m.M
	g = base.F64_neg(ae)
	goto b
n:
	ad = Fn11985(m, s, r, 1)
	a = m.M
	g = base.F64_neg(ad)
	goto b
}
func Fn43213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, j, y, z, A, C, k, c, l, D, d, E, F, G i
	var H, J, e, K, n, L, N, O, o, q, r, P, Q, R, S, T i
	var U, V, W, f, X, Y, Z, aa, ab, ac, s, ad, h, ae, af, g i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 3 {
		g = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	j = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(j) < 2 {
		g = 1
		goto a
	}
	if j != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = m.G0
	k = 32
	c = C - k
	m.G0 = c
	l = c + 16
	Fn29839(m, z, l)
	a = m.M
	Fn29839(m, A+-24, c)
	a = m.M
	D = Fn29840(m, l, c)
	a = m.M
	m.G0 = c + k
	if D == 0 {
		goto c
	}
	d = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	if F != 70 {
		goto f
	}
	G = 1
	*B(p.Add(a, v(u(d))+9)) = b(G)
d:
	ad = *I(p.Add(a, v(u(l0))+8))
	h = ad
e:
	if h == 3 {
		g = 0
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 9, 1))))
	g = af ^ 1
a:
	return g & 1
b:
	return 0
c:
	e = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if n == 70 {
		goto g
	}
	if n != 48 {
		goto h
	}
g:
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
i:
	o = *I(p.Add(a, v(u(l0))+8))
	q = 1
	r = o | q
	*I(p.Add(a, v(u(l0))+8)) = r
	if u(q) < u(o) {
		h = r
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = Fn43216(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn43216(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
j:
	f = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 5, 1))))
	if Y != 70 {
		goto k
	}
	Z = 1
	*B(p.Add(a, v(u(f))+9)) = b(Z)
l:
	ac = *I(p.Add(a, v(u(l0))+8))
	s = ac | 2
	*I(p.Add(a, v(u(l0))+8)) = s
	h = s
	goto e
f:
	H = i(*B(p.Add(a, v(u(d))+2)))
	if 245 < u((H+-58)&255) {
		goto m
	}
	J = 48
	*B(p.Add(a, v(u(d))+2)) = b(J)
m:
	goto d
h:
	N = i(*B(p.Add(a, v(u(e))+2)))
	if 246 < u((N+-58)&255) {
		goto n
	}
	O = 49
	*B(p.Add(a, v(u(e))+2)) = b(O)
n:
	goto i
k:
	aa = i(*B(p.Add(a, v(u(f))+5)))
	if 245 < u((aa+-58)&255) {
		goto o
	}
	ab = 48
	*B(p.Add(a, v(u(f))+5)) = b(ab)
o:
	goto l
}
func Fn43214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, j, y, z, A, C, k, c, l, D, d, E, F, G i
	var H, J, e, K, n, L, N, O, o, q, r, P, Q, R, S, T i
	var U, V, W, f, X, Y, Z, aa, ab, ac, s, ad, h, ae, af, g i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 3 {
		g = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	j = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(j) < 2 {
		g = 1
		goto a
	}
	if j != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = m.G0
	k = 32
	c = C - k
	m.G0 = c
	l = c + 16
	Fn29839(m, z, l)
	a = m.M
	Fn29839(m, A+-24, c)
	a = m.M
	D = Fn29840(m, l, c)
	a = m.M
	m.G0 = c + k
	if D == 0 {
		goto c
	}
	d = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 6, 1))))
	if F != 70 {
		goto f
	}
	G = 1
	*B(p.Add(a, v(u(d))+9)) = b(G)
d:
	ad = *I(p.Add(a, v(u(l0))+8))
	h = ad
e:
	if h == 3 {
		g = 0
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 9, 1))))
	g = af ^ 1
a:
	return g & 1
b:
	return 0
c:
	e = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if n == 70 {
		goto g
	}
	if n != 48 {
		goto h
	}
g:
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
i:
	o = *I(p.Add(a, v(u(l0))+8))
	q = 1
	r = o | q
	*I(p.Add(a, v(u(l0))+8)) = r
	if u(q) < u(o) {
		h = r
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = Fn43216(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn43216(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
j:
	f = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 7, 1))))
	if Y != 70 {
		goto k
	}
	Z = 1
	*B(p.Add(a, v(u(f))+9)) = b(Z)
l:
	ac = *I(p.Add(a, v(u(l0))+8))
	s = ac | 2
	*I(p.Add(a, v(u(l0))+8)) = s
	h = s
	goto e
f:
	H = i(*B(p.Add(a, v(u(d))+6)))
	if 245 < u((H+-58)&255) {
		goto m
	}
	J = 48
	*B(p.Add(a, v(u(d))+6)) = b(J)
m:
	goto d
h:
	N = i(*B(p.Add(a, v(u(e))+6)))
	if 246 < u((N+-58)&255) {
		goto n
	}
	O = 49
	*B(p.Add(a, v(u(e))+6)) = b(O)
n:
	goto i
k:
	aa = i(*B(p.Add(a, v(u(f))+7)))
	if 245 < u((aa+-58)&255) {
		goto o
	}
	ab = 48
	*B(p.Add(a, v(u(f))+7)) = b(ab)
o:
	goto l
}
func Fn43707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, f, z, g, A, h, C, c, j, k, D, E, F, l, e i
	var n, G, o, q, r, s, d, t, w, H i
	if l1 == 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if x != 0 {
		goto b
	}
a:
	y = 0
	f = 17708608
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708592, 1))))
	if z&1 != 0 {
		goto c
	}
	g = 17709120
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	if A != 0 {
		goto e
	}
	h = g
f:
	C = Fn9478(m, l2)
	a = m.M
	c = y
g:
	j = l3 + c
	if 511-C == c {
		goto h
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
	if k != 0 {
		c = c + 1
		goto g
	}
i:
	E = Fn52070(m, l3, l3, 9359917, l2, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	return E
b:
	l = Fn9486(m, l1, 47)
	a = m.M
	if l != 0 {
		goto k
	}
	e = l1
l:
	n = Fn9486(m, e, 46)
	a = m.M
	if n != 0 {
		o = n
		goto m
	}
	G = Fn9478(m, e)
	a = m.M
	o = e + G
m:
	q = o - l1
	r = 511
	if u(q) < u(r) {
		goto n
	}
	s = r
o:
	d = 0
p:
	t = l3 + d
	if s == d {
		goto q
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	if w != 0 {
		d = d + 1
		goto p
	}
r:
	return l3
c:
	g = f
	goto d
e:
	h = f
	goto f
h:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(D)
	goto i
j:
	return 0
k:
	e = l
	goto l
n:
	s = q
	goto o
q:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(H)
	goto r
}
func Fn43758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, q, r, s, t, l, c, n, f, w, o, x, y i
	var z, A j
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	e = -12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = r
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+e)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 4294967297
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l2
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	l = 1
	*B(p.Add(a, v(u(l0))+8)) = b(l)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 11011844
	c = l0 + t
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = n
	*I(p.Add(a, v(u(l0))+44)) = c + 88
	*I(p.Add(a, v(u(l0))+40)) = c + 40
	*I(p.Add(a, v(u(l0))+16)) = n
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[8]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4528, 8)))
	*J(p.Add(a, v(u(c))+40)) = A
	f = *I(p.Add(a, v(u(l0))+40))
	w = 128
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 2))) = h(w)
	*J(p.Add(a, v(u(f))+32)) = 0
	o = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = o
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4)))
	y = *I(p.Add(a, v(u(l1))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = y
	return l0
}
func Fn44237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, o, q, c, r, s, t, w, x, f, y, z, A, C, D i
	var E, k, F, G, K, L, l, N, O, P, Q, R, S, T, g i
	var d, V, W j
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	c = e + 11
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 108, 4))))
	if 250 < v(d) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	f = 1
b:
	y = Fn44031(m, l0, l1, c, c+f-(e+11))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		k = 1
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+140))
	C = *I(p.Add(a, v(u(l0))+144))
	D = Fn44031(m, l0, l1, A, i(u(C+7)>>3))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
f:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 31 {
		goto g
	}
	l = 1
	if k != 0 {
		g = l
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+204))
	O = *I(p.Add(a, v(u(l0))+208))
	P = Fn44031(m, l0, l1, N, i(u(O+7)>>3))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	g = l
c:
	m.G0 = e + 16
	return g
e:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		t = 252
		*B(p.Add(a, u(c))) = b(t)
		f = 3
		goto b
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		w = 253
		*B(p.Add(a, u(c))) = b(w)
		V = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(V)
		W = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(W)
		f = 4
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	x = 254
	*B(p.Add(a, u(c))) = b(x)
	f = 9
	goto b
a:
	return 0
d:
	R = *I(p.Add(a, v(u(l0))+268))
	S = Fn44031(m, l0, l1, R, q-o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = S
	goto c
g:
	if k != 0 {
		g = 1
		goto c
	}
	goto d
	goto d
}
func Fn44844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, e, d, n, f i
	var g, h j
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+8)) = l1
	c = Fn9012(m, 1120)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 1))) = b(e)
	*I(p.Add(a, v(u(c))+1088)) = e
	*J(p.Add(a, v(u(c))+1080)) = 0
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, u(c))) = e
	base.MemoryFill(m, c+8, i(0), i(42))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 8))) = g
	*I(p.Add(a, v(u(c))+1096)) = 255
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 8))) = g
	*I(p.Add(a, u(l0))) = c
	d = Fn9012(m, 1120)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1092, 1))) = b(f)
		*I(p.Add(a, v(u(d))+1088)) = f
		*J(p.Add(a, v(u(d))+1080)) = 0
		*B(p.Add(a, v(u(d))+56)) = b(f)
		*I(p.Add(a, v(u(d))+52)) = f
		*I(p.Add(a, u(d))) = f
		base.MemoryFill(m, d+8, i(0), i(42))
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1104, 8))) = h
		*I(p.Add(a, v(u(d))+1096)) = 255
		*J(p.Add(a, base.MemoryEA(m, v(u(d+1112)), 0, 8))) = h
		*I(p.Add(a, v(u(l0))+4)) = d
		return l0
	}
a:
	return 0
}
func Fn44965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, c, d, s, t, w, b, e, x, y, f, z i
	var A, C, D, g, h i
	var E, F, G, H, K, L, N j
	_, _ = x, A
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	n = Fn44864(m, l0+456, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(l1))+1860)))
	if q != 1 {
		goto d
	}
	r = *I(p.Add(a, v(u(l1))+1856))
	if r != 0 {
		g = 0
		goto b
	}
d:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6544, 8))) = E
	c = 8
	d = l2 + c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[16]))), 0, 8))) = F
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = *I(p.Add(a, u(l2)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t+w<<2+-4)), 0, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6560, 8))) = G
	h = l1 + i(k[17])
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = H
	e = l1 + 6576
	x = Fn9696(m, e, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6632, 4)))
	K = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = K
	z = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(f))) = z
	L = *J(p.Add(a, v(u(l1))+v(k[18])))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6636, 8))) = L
	N = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[19]))), 0, 8))) = N
	A = Fn9696(m, l1+6652, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
b:
	return g
c:
	Fn23831(m, l1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = 2
		goto b
	}
a:
	return 0
}
func Fn44967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, e, n, F, o, G, q, r, s, t, f, w, x, g, y i
	var H, z, J, K, L, A, h, N, C, O, P, Q, R, d, j, D i
	var E i
	_ = P
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	if l1 == 0 {
		goto a
	}
	l = l0 + 536
	e = l1
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6544, 4)))
	if n < 1 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if c < 0 {
		goto d
	}
	o = l
e:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 1))) = b(G)
c:
	q = *I(p.Add(a, v(u(e))+v(k[20])))
	if q != 0 {
		e = q
		goto b
	}
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	if c < 0 {
		goto f
	}
	s = c
g:
	if s < 2 {
		goto h
	}
	t = l0 + 536
	f = 1
	w = c
	x = i(u(c) >> 31)
	g = 4
	y = r
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if x&1 != 0 {
		goto j
	}
	z = t
k:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+f)), 0, 1))))
	if J != 1 {
		d = w
		j = y
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+40))
	L = *I(p.Add(a, v(u(l0))+36))
	if L < 0 {
		goto m
	}
	A = l0 + 40
n:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+g)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if N&15 != 0 {
		goto o
	}
	C = 0
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if O == C {
		goto p
	}
o:
	P = Fn9547(m, h, 0)
	a = m.M
p:
	Q = *I(p.Add(a, v(u(l0))+540))
	R = *I(p.Add(a, v(u(l0))+532))
	d = R
	j = Q
l:
	D = f + 1
	if d < 0 {
		goto q
	}
	E = d
r:
	if D < E {
		f = D
		w = d
		x = i(u(d) >> 31)
		g = g + 4
		y = j
		goto i
	}
h:
	return
d:
	o = F
	goto e
f:
	s = r
	goto g
j:
	z = H
	goto k
m:
	A = K
	goto n
q:
	E = j
	goto r
}
func Fn45837(m *base.Module, l0 int32) int32 {
	var s u
	a := m.M
	var t, w, c, g, x, y, z, A, C, D, h, E, F, G, n, H i
	var J, K, L, e, N, o, f, d, O, q, j, r, l, P, Q i
	_, _ = y, Q
	t = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	y = Fn9559(m, x+4, t)
	a = m.M
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 650, 1))))
	if z != 0 {
		goto d
	}
	A = Fn45833(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = A
b:
	N = 0
	o = *I(p.Add(a, k[21]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(N)
	f = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = 0
	j = d & 2147483647
	if j == 1 {
		goto f
	}
	r = d + -1
g:
	if j == 2147483647 {
		goto h
	}
	l = r
i:
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(l)))
	if d != P {
		goto e
	}
	if l != 0 {
		goto c
	}
	if O != 0 {
		goto j
	}
	if -1 < d {
		goto c
	}
j:
	Q = Fn9368(m, f, j)
	a = m.M
c:
	m.G0 = c + 32
	return e
d:
	D = *I(p.Add(a, v(u(g))+640))
	h = Fn45594(m, 18381844, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
	F = *I(p.Add(a, v(u(g))+640))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = F
	Fn52178(m, 3074, 0, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = 1
		goto b
	}
a:
	return 0
k:
	n = h + 1516
	H = Fn9471(m, n, 230721)
	a = m.M
	if H != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	*I(p.Add(a, v(u(c))+16)) = 791050
	Fn52178(m, 3139, 0, c+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = 1
	goto b
l:
	K = Fn45836(m, l0, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto b
f:
	r = q
	goto g
h:
	l = q
	goto i
}
func Fn45988(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, g, n, o, c, d, q, k, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, e, G, K, L i
	var N j
	_, _ = D, G
	f = 0
	l = m.G0
	b = l - 3088
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == f {
		c = f
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+n*1200)), 100, 4)))
	c = o
d:
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 3084, 4))) = d
	q = 0
	*H(p.Add(a, v(u(b))+8)) = h(q)
	*J(p.Add(a, u(b))) = 4294967296
	k = Fn45974(m, b, c, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 137 {
		goto e
	}
	if k != 0 {
		e = d
		goto b
	}
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	w = Fn14822(m, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = d
		goto b
	}
	y = Fn45977(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
e:
	A = Fn45976(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
b:
	G = Fn45976(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	m.G0 = b + 3088
	return e
a:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn45976(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
c:
	return 0
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46429(m *base.Module) int32 {
	c := m.M
	var g, a, h, k, e, l, f i
	var d j
	g = m.G0
	a = Fn52206(m, 232, 16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		c = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
			*J(p.Add(c, v(u(a))+8)) = -1
			e = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(e)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = e
			*J(p.Add(c, v(u(a))+36)) = 8589934593
			*I(p.Add(c, v(u(a))+32)) = 11066888
			*I(p.Add(c, u(a))) = 11066520
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			base.MemoryFill(m, a+48, i(0), i(36))
			base.MemoryFill(m, a+88, i(0), i(38))
			l = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 126, 1))) = b(l)
			base.MemoryFill(m, a+128, i(0), i(72))
			d = -1
			*J(p.Add(c, base.MemoryEA(m, v(u(a+224)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a+216)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 8))) = d
		}
		if a != 0 {
			f = a + 32
		} else {
			f = 0
		}
		return f
	}
}
func Fn47511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47485(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47512(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47513(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47513(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47490(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47490(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47514(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47512(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47575(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47597(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47513(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47513(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47580(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47580(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47514(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47597(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47602(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47624(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47513(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47513(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47607(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47607(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47514(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47624(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47629(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47651(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47652(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47652(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47634(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47634(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47653(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47651(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47659(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47681(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47513(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47513(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47664(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47664(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47514(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47681(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47710(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47734(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47546(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47546(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47715(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47715(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47735(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47734(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, f, c, q, r, g, s, t, w, h, x i
	var y, z, A, B, d, C, D i
	var E j
	_, _, _, _ = l, w, A, C
	k = m.G0
	b = k - 48
	m.G0 = b
	l = Fn47740(m, b+4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn47762(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 0
	if e != 0 {
		d = f
		goto c
	}
	c = l0 + 80
	q = Fn47546(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = l0 + 84
	if q == g {
		goto d
	}
f:
	s = Fn47546(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == g {
		goto e
	}
	w = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto f
b:
	return 0
c:
	C = Fn47745(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 48
	return d
g:
	d = 1
	goto c
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn47745(m, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
d:
	Fn47735(m, b+40, c, l1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	h = Fn47762(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = h
	if h != 0 {
		d = f
		goto c
	}
	goto d
	goto e
}
func Fn47849(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var q, b, c, r, g, s, t, d, h, w, k, l, x, y, n, z i
	var A, C, D, E, F, G i
	var e, H, J, f, o j
	_, _, _ = t, E, G
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 105
	*I(p.Add(a, v(u(b))+8)) = 507941
	c = l0 + 40
	*I(p.Add(a, v(u(b))+4)) = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r&15 != 0 {
		goto c
	}
	g = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if s == g {
		goto d
	}
c:
	t = Fn9547(m, c, 0)
	a = m.M
d:
	e = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		o = e
		goto e
	}
	h = Fn46846(m, d+64, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == d+68 {
		f = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	if k == 0 {
		f = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	n = l + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	H = m.T0[A].(func(*base.Module, i) j)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = H
b:
	o = f
e:
	G = Fn9550(m, c)
	a = m.M
	m.G0 = b + 16
	return o
a:
	D = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn12971(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
f:
	return 0
}
func Fn47850(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var q, b, c, r, g, s, t, d, h, w, k, l, x, y, n, z i
	var A, C, D, E, F, G i
	var e, H, J, f, o j
	_, _, _ = t, E, G
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 105
	*I(p.Add(a, v(u(b))+8)) = 507941
	c = l0 + 40
	*I(p.Add(a, v(u(b))+4)) = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r&15 != 0 {
		goto c
	}
	g = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if s == g {
		goto d
	}
c:
	t = Fn9547(m, c, 0)
	a = m.M
d:
	e = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		o = e
		goto e
	}
	h = Fn46876(m, d+64, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == d+68 {
		f = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	if k == 0 {
		f = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	n = l + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	H = m.T0[A].(func(*base.Module, i) j)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = H
b:
	o = f
e:
	G = Fn9550(m, c)
	a = m.M
	m.G0 = b + 16
	return o
a:
	D = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn12971(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
f:
	return 0
}
func Fn47851(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var q, b, c, r, g, s, t, d, h, w, k, l, x, y, n, z i
	var A, C, D, E, F, G i
	var e, H, J, f, o j
	_, _, _ = t, E, G
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 105
	*I(p.Add(a, v(u(b))+8)) = 507941
	c = l0 + 40
	*I(p.Add(a, v(u(b))+4)) = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r&15 != 0 {
		goto c
	}
	g = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if s == g {
		goto d
	}
c:
	t = Fn9547(m, c, 0)
	a = m.M
d:
	e = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d == 0 {
		o = e
		goto e
	}
	h = Fn46970(m, d+64, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == d+68 {
		f = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if k == 0 {
		f = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	n = l + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	H = m.T0[A].(func(*base.Module, i) j)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = H
b:
	o = f
e:
	G = Fn9550(m, c)
	a = m.M
	m.G0 = b + 16
	return o
a:
	D = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn12971(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
f:
	return 0
}
func Fn48423(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, k, e, l, f i
	var d j
	g = m.G0
	a = Fn52206(m, 232, 16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		c = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
			*J(p.Add(c, v(u(a))+8)) = -1
			e = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(e)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = e
			*J(p.Add(c, v(u(a))+36)) = 8589934593
			*I(p.Add(c, v(u(a))+32)) = 11066888
			*I(p.Add(c, u(a))) = 11066520
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			base.MemoryFill(m, a+48, i(0), i(36))
			base.MemoryFill(m, a+88, i(0), i(38))
			l = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 126, 1))) = b(l)
			base.MemoryFill(m, a+128, i(0), i(72))
			d = -1
			*J(p.Add(c, base.MemoryEA(m, v(u(a+224)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a+216)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = d
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 8))) = d
		}
		if a != 0 {
			f = a + 32
		} else {
			f = 0
		}
		return f
	}
}
func Fn51149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11089760
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11089768 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 52)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 52)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn50996(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11089760
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 52)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11093104
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11093112 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 60)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51006(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11093104
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 60)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11093780
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11093788 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 68)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 68)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51016(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11093780
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 68)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11094476
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11094484 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 92)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 92)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51031(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11094476
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 92)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11095084
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11095092 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 72)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51039(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11095084
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 72)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11095864
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11095872 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 60)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51045(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11095864
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 60)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_ = q
	d = m.G0
	switch l2 {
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
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11096540
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11096548 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto i
	}
	q = Fn51057(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	Fn9018(m, b, 76)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 76)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	k = Fn51056(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto j
	}
	goto g
f:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11096540
	return
j:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 76)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return
h:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11097600
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11097608 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 84)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51069(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11097600
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11098480
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11098488 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 60)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51072(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11098480
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 60)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11099524
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11099532 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 52)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 52)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51079(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11099524
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 52)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, g, k, l, n, o, b, q, r, s, t, w, x i
	var y j
	_, _ = q, r
	d = m.G0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(x)
	*I(p.Add(a, u(l1))) = 11100152
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 11100160 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		q = Fn7946(m, b+12)
		a = m.M
		r = Fn7946(m, b)
		a = m.M
	}
	Fn9018(m, b, 100)
	a = m.M
	*I(p.Add(a, u(l1))) = 0
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 0
	return
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9012(m, 100)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	k = Fn51090(m, c, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	goto f
e:
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(e)
	*I(p.Add(a, u(l1))) = 11100152
	return
i:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 100)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
h:
	return
g:
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn51511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, e, f, s, g, t, w, x, b i
	var y, z, A, B, C, D, h i
	var E, F, G j
	_ = t
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11105296
	*I(p.Add(a, u(l0))) = 11105176
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
	c = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if l < 0 {
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	h = 20
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11021644
	e = 28
	f = Fn48791(m, l0+e, l1+e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 40
	t = Fn48792(m, l0+g, l1+g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = D
	return l0
b:
	o = *I(p.Add(a, v(u(l1))+12))
	q = *I(p.Add(a, v(u(l1))+16))
	Fn16351(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
e:
	return 0
a:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, C)
	a = m.M
f:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto e
d:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46564(m, f, y)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46564(m, f, z)
	a = m.M
	Fn46582(m, b+16)
	a = m.M
	Fn9018(m, b, 40)
	a = m.M
g:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn52091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, k, q, r, s, l, c, t, w, x, y, f, e, g, z i
	var A, C, D, n, h, d, E, F, G i
	var H j
	_, _, _, _ = r, y, D, G
	b = l0 + 56
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	k = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if q == k {
		goto d
	}
c:
	r = Fn9547(m, b, 0)
	a = m.M
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	l = *I(p.Add(a, v(u(l0))+40))
	c = s - l
	if u(l2) <= u(c) {
		h = l1
		d = l2
		goto a
	}
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, l, l1, c)
e:
	t = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = t + c
	w = Fn52085(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto f
	}
	y = Fn9550(m, b)
	a = m.M
	return 1
a:
	if d == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l0))+40))
	base.MemoryCopy(m, E, h, d)
g:
	F = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = F + d
	G = Fn9550(m, b)
	a = m.M
	return 0
f:
	f = l1 + c
	e = l2 - c
	if u(e) < 4096 {
		h = f
		d = e
		goto a
	}
	g = e & -4096
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	A = Fn52087(m, l0, f, g, z|4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		goto h
	}
	D = Fn9550(m, b)
	a = m.M
	n = -1
	*I(p.Add(a, v(u(l0))+144)) = n
	return n
b:
	return 0
h:
	H = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = H + base.I64_extend_i32_u(g)
	h = f + g
	d = e & 4095
	goto a
}
func Fn52568(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, B, e, c, f, q, C, l, D, r, s, g, h, E, n i
	var F, t, d, G, w, x, o, H, J, K, L, N, O, P, Q, R i
	var S, T, y i
	var z, U j
	_, _, _ = B, H, L
	A = m.G0
	b = A - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	B = 18402940
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 18402940, 4, 4)))
	if c == e {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	q = base.I32_popcnt(c)
	if 1 < u(q) {
		goto f
	}
	l = (c + -1) & f
c:
	D = *I(p.Add(a, k[22]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+l<<2)), 0, 4)))
	if r == 0 {
		d = e
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = e
		goto b
	}
	g = s
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if f == h {
		goto h
	}
	if 1 < u(q) {
		goto i
	}
	n = h & (c + -1)
d:
	if n != l {
		d = e
		goto b
	}
j:
	t = *I(p.Add(a, u(g)))
	if t != 0 {
		g = t
		goto g
	}
	d = e
b:
	if d != 0 {
		goto k
	}
	Fn12960(m, 444521)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 16
	return y
k:
	y = d + 12
	goto e
l:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	if w == 0 {
		goto m
	}
	m.ExcPending = 1
a:
	return 0
f:
	if u(f) < u(c) {
		l = f
		goto c
	}
	C = base.I32_rem_u_s(f, c)
	l = C
	goto c
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if F != f {
		goto j
	}
	d = g
	goto b
i:
	if u(h) < u(c) {
		n = h
		goto d
	}
	E = base.I32_rem_u_s(h, c)
	n = E
	goto d
m:
	x = i(z)
	m.G0 = b
	o = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 11144808
	*I(p.Add(a, u(o))) = 0
	H = Fn9026(m, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if K != 1 {
		goto n
	}
	L = Fn9042(m, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	O = Fn52570(m, 18402940, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto o
	}
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = O
	goto e
n:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
o:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		{
			m.ExcTag = u(Q)
			m.ExcVals[0] = v(U)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, e, o, f, q, r, b, s, g, h, t, w, k, x i
	var y, z, A, B, d, C, D, E i
	var F, G j
	_, _ = z, D
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(n-e, i(12))
	if u(l1) <= u(o) {
		goto b
	}
	if 357913942 <= u(l1) {
		goto c
	}
	f = 12
	q = *I(p.Add(a, v(u(l0))+4))
	r = base.I32_div_s(q-e, f)
	b = Fn53255(m, c+f, l1, r, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = base.I32_div_s(h-g, i(-12))
	k = t + w*12
	Fn53256(m, l0, g, h, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	d = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = d
	*I(p.Add(a, u(l0))) = k
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = d
	C = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = G
	*I(p.Add(a, v(u(b))+12)) = C
	*I(p.Add(a, u(b))) = d
	D = Fn53257(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	Fn53258(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn53257(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn53498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, d, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, K, L, N, O i
	var P j
	_ = A
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if g != 0 {
		goto b
	}
	h = Fn54129(m, l1, 0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if h == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = Fn53459(m, l1, n, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	Fn54239(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = Fn7962(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	A = Fn9696(m, z, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	H = *I(p.Add(a, u(d)))
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(K)
d:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto b
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return
c:
	return
a:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn53704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, c, h, k, d, l, b, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, f i
	var K j
	_, _, _, _, _, _, _, _ = n, q, s, w, y, C, F, H
	e = 0
	g = m.G0
	c = g - 160
	m.G0 = c
	if l0 == e {
		f = e
		goto c
	}
	h = Fn7885(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	f = 1
c:
	m.G0 = c + 160
	return f
d:
	d = Fn52838(m, c+8, 1, 12683)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	b = d + 4
	n = Fn9639(m, b, 1475852, 25)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn8133(m, b, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9639(m, b, 1553880, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn8123(m, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, b, 1516152, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = Fn8117(m, b, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	H = Fn59015(m, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		f = e
		goto c
	}
b:
	return 0
a:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = Fn59015(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn53818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53856(m, b+4, l2, l3, l4, l5, l6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53850(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, j, l, n, o, d, e, A, c, f, q, r, s, g i
	var t, w, x, B, C, D, E, y i
	_ = C
	h = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 2))))
	l = 8
	n = j<<(uint(l)%32) | i(u(j)>>(uint(l)%32))
	o = n & 65535
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = (h - d) & l0
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if A <= -1 {
		goto c
	}
	c = o
a:
	if u(c) < u(d) {
		goto d
	}
	f = *I(p.Add(a, v(u(e))+34))
	q = 24
	r = 65280
	s = 8
	g = *I(p.Add(a, v(u(e))+4))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f<<(uint(q)%32) | f&r<<(uint(s)%32) | (i(u(f)>>(uint(s)%32))&r | i(u(f)>>(uint(q)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = (d + -1) & l0
	B = *I(p.Add(a, k[23]))
	C = Fn9386(m, B, 1557723, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if n&65535 == 0 {
		c = h
		goto a
	}
	c = (d + -1) & (l0 + o)
	goto a
d:
	m.G0 = b + 32
	if c != 0 {
		goto e
	}
	y = 0
f:
	return y
b:
	return 0
e:
	y = e + c
	goto f
}
func Fn53897(m *base.Module, l0 int32) {
	a := m.M
	var c, n, g, o, d, q, h, r, k, s, t, l, w, x i
	var e, f j
	c = Fn9055(m, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(g)
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = c
	e = 0
	*J(p.Add(a, u(c))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 8))) = e
	Fn53123(m, c, 3, 505635, 713)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn9055(m, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(d))+24)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = d
	f = 0
	*J(p.Add(a, u(d))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+13)), 0, 8))) = f
	Fn53123(m, d, 53, 505635, 718)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	l = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706628
	Fn9040(m, l, 9706744, 3542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = Fn9036(m, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 9706628
	Fn9040(m, k, 9706744, 3542)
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
}
func Fn54276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, q, r, z, A, e, f, g, h, s, t, k, C, D, l, n i
	var c, w, x, E, y, o i
	var F, G j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	F = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(q)+16) <= v(F) {
		e = d
		f = q
		goto d
	}
	r = Fn59052(m, l3, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	e = r
	f = A
d:
	g = e + f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l0
	if l2 != -1 {
		goto e
	}
	y = 0
	o = g
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = l2
	*I(p.Add(a, v(u(o))+4)) = y
	return
a:
	return
e:
	h = *I(p.Add(a, v(u(l3))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	t = l2&-8 + 8
	G = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(t)) <= v(G) {
		l = s
		n = h
		goto b
	}
	k = Fn59052(m, l3, l2+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto g
	}
	c = 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l2)), 0, 1))) = b(w)
	if l2 == w {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l1 != 0 {
		goto i
	}
	x = 11154292
j:
	base.MemoryCopy(m, c, x, l2)
c:
	E = *I(p.Add(a, u(l0)))
	y = c
	o = E
	goto f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + t
	c = n + l
	goto h
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = D
	n = k
	goto b
i:
	x = l1
	goto j
}
func Fn54392(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, j, l, n, o, d, e, A, c, f, q, r, s, g i
	var t, w, x, B, C, D, E, y i
	_ = C
	h = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 2))))
	l = 8
	n = j<<(uint(l)%32) | i(u(j)>>(uint(l)%32))
	o = n & 65535
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = (h - d) & l0
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if A <= -1 {
		goto c
	}
	c = o
a:
	if u(c) < u(d) {
		goto d
	}
	f = *I(p.Add(a, v(u(e))+34))
	q = 24
	r = 65280
	s = 8
	g = *I(p.Add(a, v(u(e))+4))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f<<(uint(q)%32) | f&r<<(uint(s)%32) | (i(u(f)>>(uint(s)%32))&r | i(u(f)>>(uint(q)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = (d + -1) & l0
	B = *I(p.Add(a, k[23]))
	C = Fn9386(m, B, 1557723, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if n&65535 == 0 {
		c = h
		goto a
	}
	c = (d + -1) & (l0 + o)
	goto a
d:
	m.G0 = b + 32
	if c != 0 {
		goto e
	}
	y = 0
f:
	return y
b:
	return 0
e:
	y = e + c
	goto f
}
func Fn54449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, w, d, x, y, z, e, f, g, h i
	var k, A, C i
	var c, l j
	_ = x
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn54443(m, l0, 4, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, v(u(l0))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	d = i(u(w)>>1) & 15
	if d != 0 {
		goto b
	}
	c = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	g = base.I32_wrap_i64(j(v(c) >> 32))
	h = base.I32_wrap_i64(c)
	l = c & -72057594037927936
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	if l1 != 0 {
		goto d
	}
	k = 46
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r + k + 38
	*J(p.Add(a, v(u(b))+4)) = base.I64_extend_i32_u(g)&16777215<<32 | l | base.I64_extend_i32_u(h)
	A = Fn53338(m, b, l3, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 16
		return A
	}
a:
	return 0
b:
	x = 0
	y = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	e = (y | z<<16) & 131071
	if e != 0 {
		goto f
	}
	f = 147456
g:
	g = f
	h = i(512) << (uint(d) % 32) & 130048
	l = 0
	goto c
f:
	f = e | 131072
	goto g
d:
	k = 36
	goto e
}
func Fn54726(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, l, g, d, h, x, y, z, A, B, j, n, k, o, C i
	var q, r, b, s, t, w, c, D i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if f == 0 {
		c = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if l == 0 {
		c = e
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 244, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if d != x {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	z = *I(p.Add(a, v(u(h))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	B = *I(p.Add(a, v(u(g))+4))
	j = 0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(B+j*A)), 0, 4)))
	k = z
	o = d
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if C == n {
		goto e
	}
	q = o + -1
	if q != 0 {
		k = k + y
		o = q
		goto d
	}
	return 0
b:
	Fn58989(m, 1419129, 505868, 720)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
g:
	c = t
	goto a
e:
	r = l0 + 100
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if b == n {
		goto i
	}
	if b != 0 {
		r = b + 348
		goto h
	}
i:
	s = 0
	t = base.B2i32(b != s)
	if b == s {
		c = t
		goto a
	}
	w = j + 1
	if w != d {
		j = w
		goto c
	}
	goto g
f:
	return 0
}
func Fn55021(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, c, d, G, H, K, L, N, k, l, n, e, O, P, Q, R i
	var S, T, U, f, g, o, q, r, s, t, w, V, W, h i
	var b, x, y, z, A, C, D, E, X j
	_, _, _ = P, S, V
	F = m.G0
	c = F - 160
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l0+32, G<<8|H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 24
	l = 65280
	n = 8
	if L == d<<(uint(k)%32)|d&l<<(uint(n)%32)|(i(u(d)>>(uint(n)%32))&l|i(u(d)>>(uint(k)%32))) {
		goto c
	}
	e = Fn52838(m, c+8, 2, 13580)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	C = 24
	D = 4278190080
	E = 8
	P = Fn8127(m, e+4, b<<(uint(x)%64)|b&y<<(uint(z)%64)|(b&A<<(uint(C)%64)|b&D<<(uint(E)%64))|(j(v(b)>>(uint(E)%64))&D|j(v(b)>>(uint(C)%64))&A|(j(v(b)>>(uint(z)%64))&y|j(v(b)>>(uint(x)%64)))))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	V = Fn59015(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
b:
	m.G0 = c + 160
	return h
c:
	U = i(*B(p.Add(a, u(l0))))
	if U != 0 {
		h = 1
		goto b
	}
	f = l0
	g = l0 + 1
	o = 16383
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto f
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto e
	}
	w = 0
g:
	h = base.B2i32(w != 0)
	goto b
a:
	return 0
d:
	R = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn59015(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
f:
	w = q - r
	goto g
}
func Fn55162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, c, l, f, n, o, q, e, r, s, t, w, x, y i
	var d j
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h == 0 {
		goto c
	}
	Fn58989(m, 203878, 503434, 293)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = d
	*I(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, v(u(l0))+24)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(e)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(c))+44)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(c))+24)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(c))+28)) = t
	w = *I(p.Add(a, v(u(l0))+16))
	x = Fn55223(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return x
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn9055(m, 64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	f = Fn9036(m, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
b:
	return 0
}
func Fn55572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, h, d, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F i
	var G, H j
	_, _, _, _, _ = l, q, t, x, E
	e = m.G0
	b = e - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 1616
	*I(p.Add(a, v(u(b))+168)) = 514833
	G = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+8)) = G
	Fn52839(m, l0, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6740, 4))) = g
	c = Fn52838(m, b+16, 3, 13458)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	d = c + 4
	l = Fn9639(m, d, 1547476, 28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+v(k[24])))
	q = Fn8119(m, d, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	x = Fn59015(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(z))
	A = base.AtomicLoad32_8u(m, l0, i(28))
	if A != 1 {
		goto c
	}
	B = 0
	base.AtomicStore32_8(m, l0, i(28), B)
	C = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = F + 1
c:
	m.G0 = b + 176
	return
a:
	return
b:
	s = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn59015(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn55583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, h, l, n, o, d, q, r, s, t, w, x, y, z i
	var A, C, D, E, e i
	var F j
	_, _ = l, w
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 1 {
		goto b
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(h)
	e = 0
c:
	m.G0 = c + 16
	return e
b:
	l = Fn55584(m, c, l0+l2*52+248)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(o))
	q = base.AtomicLoad32_8u(m, d, i(60))
	if q != 1 {
		goto d
	}
	r = 0
	base.AtomicStore32_8(m, d, i(60), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = x + 1
d:
	y = Fn55559(m, l0+180, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2121
	*I(p.Add(a, v(u(c))+8)) = 514833
	F = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = F
	A = *I(p.Add(a, k[26]))
	Fn52839(m, A+32, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *I(p.Add(a, u(l0)))
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
		e = base.B2i32(D == 1) & (y & E)
		goto c
	}
a:
	return 0
}
func Fn55722(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, b, g, h, l, n, c, o, q, r, s, t, w, x, y i
	var z, d, e j
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 617
	*I(p.Add(a, v(u(b))+8)) = 338297
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, g+256, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	if l != 0 {
		e = d
		goto b
	}
	if d == 0 {
		goto c
	}
	e = d + -1
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = e
	n = 0
	c = *I(p.Add(a, k[27]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(256), 4))), u(n))
	o = base.AtomicLoad32_8u(m, c, i(284))
	if o != 1 {
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, c, i(284), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = w + 1
d:
	if l1 == 0 {
		goto e
	}
	x = 1
	base.AtomicStore32_8(m, l0, i(40), x)
e:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	Fn58989(m, 1083240, 339450, 264)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55770(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, j, l, n, o, d, e, A, c, f, q, r, s, g i
	var t, w, x, B, C, D, E, y i
	_ = C
	h = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 2))))
	l = 8
	n = j<<(uint(l)%32) | i(u(j)>>(uint(l)%32))
	o = n & 65535
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = (h - d) & l0
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if A <= -1 {
		goto c
	}
	c = o
a:
	if u(c) < u(d) {
		goto d
	}
	f = *I(p.Add(a, v(u(e))+34))
	q = 24
	r = 65280
	s = 8
	g = *I(p.Add(a, v(u(e))+4))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f<<(uint(q)%32) | f&r<<(uint(s)%32) | (i(u(f)>>(uint(s)%32))&r | i(u(f)>>(uint(q)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = (d + -1) & l0
	B = *I(p.Add(a, k[23]))
	C = Fn9386(m, B, 1557723, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if n&65535 == 0 {
		c = h
		goto a
	}
	c = (d + -1) & (l0 + o)
	goto a
d:
	m.G0 = b + 32
	if c != 0 {
		goto e
	}
	y = 0
f:
	return y
b:
	return 0
e:
	y = e + c
	goto f
}
func Fn56646(m *base.Module, l0 int32) {
	a := m.M
	var r, C, D, E, F, G, K, g, L, c, l, n, f, s, t, N i
	var O, P, w, x, Q, R, S, d, y, T, W, X, z, Y, Z, o i
	var aa i
	var A, ab, q, ac, ad, e j
	_, _ = N, Q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn54330(m, D, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	Fn57561(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if K != 0 {
		goto b
	}
	g = *I(p.Add(a, k[28]))
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(64), 8)))))
	if -1 < A {
		q = A
		goto e
	}
	ab = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(72), 8)))))
	q = ab
e:
	ac = base.I64_div_u_s(q, j(496))
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(2752), 8)))))
	if v(q+ac<<4+12) <= v(ad) {
		goto b
	}
	Fn57126(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4)))
	n = 1
	f = 0
	e = 0
	*J(p.Add(a, v(u(c))+544)) = e
	s = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(n)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = e
	t = c + 564
	*I(p.Add(a, v(u(c))+548)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(s))) = t
	N = 556
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	P = O + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(P))
	*J(p.Add(a, u(c))) = e
	w = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	x = c + 20
	*I(p.Add(a, v(u(c))+4)) = x
	*I(p.Add(a, u(w))) = x
	Q = 12
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	S = R + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(S))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = e
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	d = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1100, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+y<<2)), 14862256, 1))))
	if T != 1 {
		goto f
	}
	*I(p.Add(a, v(u(d))+1100)) = l
f:
	if l != 2 {
		o = d
		goto c
	}
	if y != 2 {
		o = d
		goto c
	}
	W = i(*B(p.Add(a, v(u(d))+1090)))
	if W != 1 {
		goto d
	}
	X = *I(p.Add(a, v(u(d))+1092))
	Fn57557(m, 18416520, X)
	a = m.M
	z = 0
	*I(p.Add(a, v(u(d))+1092)) = z
	*B(p.Add(a, v(u(d))+1090)) = b(z)
	Y = *I(p.Add(a, v(u(d))+1100))
	if Y != 2 {
		goto d
	}
	*I(p.Add(a, v(u(d))+1100)) = 0
d:
	*I(p.Add(a, v(u(d))+1100)) = 2
	Z = *I(p.Add(a, u(l0)))
	o = Z
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 1108, 4))) = C
	Fn56647(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		return
	}
a:
	return
}
func Fn56700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, r, s, h, j, d, f, k, t, w, l, n, e, x, y i
	var z, o, A, g, C, D, E, F, G, q, H, J, K, L, N, O i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	h = r<<8 | s
	j = b + h
	if h != 0 {
		goto c
	}
	d = 0
d:
	if d != 0 {
		goto e
	}
	f = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = i(*B(p.Add(a, u(c))))
	w = i(*B(p.Add(a, v(u(c))+1)))
	l = t<<8 | w
	n = b + l
	if l != 0 {
		goto g
	}
	e = 0
h:
	if e != 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn57541(m, x+4, f, 2, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
j:
	if e != 0 {
		goto k
	}
	g = 0
l:
	if d != 0 {
		goto m
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn57541(m, C+6, g, 2, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	G = *I(p.Add(a, v(u(l1))+4))
	q = 2
	H = *I(p.Add(a, v(u(l1))+8))
	Fn57541(m, G+q, 0, q, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+4))
	L = *I(p.Add(a, v(u(l1))+8))
	Fn57541(m, K, 0, 2, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn56703(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
c:
	d = j
	goto d
e:
	f = d - b
	goto f
i:
	o = 2
	Fn57541(m, n+o, f, o, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
g:
	e = n
	goto h
a:
	return
k:
	g = e - b
	goto l
m:
	Fn57541(m, j, g, 2, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn56757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, o, q, r, g, s, t, w, k, d, x, y, e, l i
	var z i
	var A, C j
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l1
	*I(p.Add(a, v(u(c))+16)) = o
	q = *I(p.Add(a, v(u(f))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	g = i(u(r)>>1) & 15
	if g != 0 {
		*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(g) % 32) & 130048
		s = 0
		t = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (t | w<<16) & 131071
		if k != 0 {
			d = k | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, v(u(c))+12)) = h(d)
		x = i(u(d) >> 16)
		*B(p.Add(a, v(u(c))+14)) = b(x)
	} else {
		A = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, v(u(c))+8)) = A
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 186
	*I(p.Add(a, v(u(c))+24)) = 506875
	C = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = C
	e = 0
	l = Fn53750(m, c+16, c+8, 2, e, e, c, y, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = l
	m.G0 = c + 32
	return l
}
func Fn56945(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A, B, C, D j
	_, _ = n, t
	d = m.G0
	b = d - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 744
	*I(p.Add(a, v(u(b))+32)) = 512797
	A = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+16)) = A
	c = Fn54415(m, b+40, b+16, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(b))+24)) = B
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	C = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = C
	g = Fn56946(m, f+98376, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	t = Fn56864(m, c+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, k[29]))
	Fn56866(m, x+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	m.G0 = b + 48
	return g
a:
	return 0
b:
	l = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = Fn56864(m, c+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, q+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.ExcPending = 0
	m.G0 = b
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
func Fn57863(m *base.Module, l0 int32) {
	a := m.M
	var t, h, w, c, x, j, y, z, k, A, d, C, e, f, l, D i
	var E, n, o, F, q, r, g, G, s i
	t = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	c = h
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if x != 94 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if y == 0 {
		goto e
	}
	Fn54131(m, j, w, c+116, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	d = 0
	*I(p.Add(a, v(u(c))+116)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*I(p.Add(a, v(u(c))+80)) = d
d:
	Fn57874(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if e == 0 {
		goto g
	}
	f = 0
h:
	l = e + f
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	if D == 0 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, E)
	a = m.M
i:
	n = f + 12
	if n != 192 {
		f = n
		goto h
	}
	Fn9058(m, e)
	a = m.M
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if o == 0 {
		goto j
	}
	Fn57884(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if q != 0 {
		c = q
		goto c
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if r == 0 {
		goto k
	}
	g = r
l:
	Fn57874(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	if s != 0 {
		g = s
		goto l
	}
k:
	return
e:
	k = 0
	Fn53890(m, j, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto f
	}
a:
	return
}
func Fn58091(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, b, j, k, l, f, n, c, o, q, r, e, s, t, w i
	var x, y, z, g i
	h = m.G0
	d = h - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(316), 4)))))
	if b == k {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = 319926
	Fn58092(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	Fn57890(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = f
	*I(p.Add(a, v(u(c))+56)) = f
	Fn58913(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	e = Fn56988(m, 0, r, 4, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	if e == 10 {
		goto d
	}
	Fn57889(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn58085(m, d+12, b, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+216)) = 9359917
	y = *I(p.Add(a, v(u(d))+12))
	g = y
e:
	m.G0 = d + 16
	return g
b:
	g = 10
	goto e
a:
	return 0
d:
	Fn57891(m, c, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+216)) = 9359917
	goto b
}
func Fn58093(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, c, f, k, l, g, b, n, o, q, r, s, e, t, w i
	var x, y, z, A, h i
	j = m.G0
	d = j - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 319593
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if f != 0 {
		g = f
		goto b
	}
	Fn58094(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+80))
	g = l
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	Fn57890(m, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = o
	*I(p.Add(a, v(u(b))+56)) = b
	Fn58913(m, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = Fn56988(m, 0, r, s, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	if e == 10 {
		goto d
	}
	Fn57889(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn58085(m, d+12, c, b, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+216)) = 9359917
	z = *I(p.Add(a, v(u(d))+12))
	h = z
e:
	m.G0 = d + 16
	return h
a:
	return 0
d:
	Fn57891(m, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+216)) = 9359917
	h = 10
	goto e
}
func Fn58150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, l, n, o, q, r, d, s, t, e, w, f, x, y i
	var z, A, c i
	var B j
	_ = z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 430
	*I(p.Add(a, v(u(b))+8)) = 513281
	B = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = B
	Fn52839(m, l0+4, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if l != 10 {
		goto c
	}
	n = Fn58146(m, l0+72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+60)) = 13
c:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(e))
	w = base.AtomicLoad32_8u(m, l0, i(32))
	if w != 1 {
		c = e
		goto b
	}
	f = 0
	base.AtomicStore32_8(m, l0, i(32), f)
	x = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = A + 1
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870568, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 65616, 4)))
	d = q - r
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	if !(u(l1) <= u(d)) {
		c = l0 + 76
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+72))
	t = *I(p.Add(a, v(u(l0))+v(k[30])))
	c = s + t
	goto b
}
func Fn58364(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, j, l, n, o, d, e, A, c, f, q, r, s, g i
	var t, w, x, B, C, D, E, y i
	_ = C
	h = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 2))))
	l = 8
	n = j<<(uint(l)%32) | i(u(j)>>(uint(l)%32))
	o = n & 65535
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = (h - d) & l0
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if A <= -1 {
		goto c
	}
	c = o
a:
	if u(c) < u(d) {
		goto d
	}
	f = *I(p.Add(a, v(u(e))+34))
	q = 24
	r = 65280
	s = 8
	g = *I(p.Add(a, v(u(e))+4))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f<<(uint(q)%32) | f&r<<(uint(s)%32) | (i(u(f)>>(uint(s)%32))&r | i(u(f)>>(uint(q)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = (d + -1) & l0
	B = *I(p.Add(a, k[23]))
	C = Fn9386(m, B, 1557723, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if n&65535 == 0 {
		c = h
		goto a
	}
	c = (d + -1) & (l0 + o)
	goto a
d:
	m.G0 = b + 32
	if c != 0 {
		goto e
	}
	y = 0
f:
	return y
b:
	return 0
e:
	y = e + c
	goto f
}
func Fn58575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, k, l, n, d, o, e, q, f, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H j
	_, _ = o, r
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn9646(m, l0, 11198940)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn7985(m, b+4, k+51200016)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	o = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = b + 4
d:
	q = *I(p.Add(a, v(u(b))+8))
	if d < 0 {
		goto e
	}
	f = d
f:
	r = Fn7953(m, c, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	D = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return
a:
	return
b:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto i
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < w {
		goto j
	}
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, x, y&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
c:
	e = n
	goto d
e:
	f = q
	goto f
}
func Fn59710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, P, b, c, e, n, Q, f, R, t, S, T, U, g, V, w i
	var x, W, o, q, d, y, X, r, Y, Z, z, A, aa, ab, B, ac i
	var C, ad, D, ae, E, F, af, l, k, ag, G, ah, ai, J, K, L i
	var N, aj, ak, al, am, an, ao, O i
	var ap j
	_, _ = aj, am
	s = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = b + 24
	n = b + 20
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if l1 < Q {
		l = s
		goto a
	}
	f = Fn59630(m, c, l1)
	a = m.M
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 2))))
	if u(R) <= u(f) {
		l = s
		goto a
	}
	t = 0
	S = i(*H(p.Add(a, v(u(c))+22)))
	if u(f) < u(S) {
		o = l1
		q = t
		d = f
		goto b
	}
	T = i(*H(p.Add(a, v(u(c))+26)))
	if u(T&65535) <= u(f) {
		o = l1
		q = t
		d = f
		goto b
	}
	U = i(*H(p.Add(a, v(u(c))+24)))
	g = l1 + i(u(f)>>3) - U
	if 65535 < u(g) {
		goto d
	}
	w = 1
	x = g
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = w
	W = Fn59635(m, c, g)
	a = m.M
	o = g
	q = e
	d = W
b:
	y = i(*H(p.Add(a, v(u(c))+10)))
	if u(d) < u(y) {
		l = q
		goto a
	}
	if d == y {
		goto f
	}
	X = i(*H(p.Add(a, v(u(c))+12)))
	if d != X|1 {
		goto g
	}
f:
	r = o + -44032
	Y = base.I32_div_s(r, i(588))
	Z = Y + 4352
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(Z)
	z = 28
	A = base.I32_div_s(r, z)
	aa = base.I32_rem_s(A, i(21))
	ab = aa + 4449
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))) = h(ab)
	B = r - A*z
	if B != 0 {
		goto h
	}
	C = 2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = C
	k = e
j:
	if k != 0 {
		goto k
	}
	O = 0
l:
	m.G0 = b + 32
	return O
k:
	if k != b+24 {
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if G&1 == 0 {
		goto n
	}
	ah = 2
	*H(p.Add(a, v(u(l2))+4)) = h(ah)
	L = 0
o:
	N = 0
	aj = Fn60381(m, l2, N, L, b+24, N, ag)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
p:
	O = 1
	goto l
a:
	k = l
	goto j
d:
	V = g&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))) = h(V)
	w = 2
	x = i(u(g)>>10) + -10304
	goto e
g:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	D = i(*H(p.Add(a, v(u(c))+26)))
	ae = i(*H(p.Add(a, v(u(c))+22)))
	if u(d) < u(D) {
		goto q
	}
	E = d - D + ae
r:
	F = ad + E&65534
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = af & 31
	l = F + 2
	goto a
h:
	ac = B + 4519
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(ac)
	C = 3
	goto i
q:
	E = d
	goto r
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	am = Fn60346(m, l2, 0, b+16, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto s
	}
	*I(p.Add(a, v(u(b))+8)) = k
	goto p
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	J = base.I32_extend16_s(G)
	if J < 0 {
		goto t
	}
	K = J >> 5
u:
	L = K
	goto o
t:
	K = ai
	goto u
c:
	return 0
s:
	ao = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
}
func Fn59866(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, g, G, q, c, r, J, j, k, K, d, l, s, t, w i
	var x, y, e, z, A, n, L, N, O, C, P, Q, R, S, f, D i
	var E, U, F i
	_, _ = L, P
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 2))))
	if o&1 != 0 {
		F = 0
		goto b
	}
	b = l0 + 200
	g = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	q = base.I32_extend16_s(o)
	if q < g {
		goto c
	}
	c = q >> 5
d:
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	if r&1 != 0 {
		e = -1
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	j = base.I32_extend16_s(r)
	if j&2 != 0 {
		goto f
	}
	k = J
g:
	K = *I(p.Add(a, v(u(b))+8))
	if j < 0 {
		goto h
	}
	d = j >> 5
i:
	if g < d {
		goto j
	}
	l = d
k:
	s = d - l
	if c < s {
		goto l
	}
	t = s
m:
	if c < 0 {
		goto n
	}
	w = t
o:
	x = Fn60551(m, k+l<<1, 95, w)
	a = m.M
	if x != 0 {
		goto p
	}
	y = -1
q:
	e = y
e:
	if e == -1 {
		goto r
	}
	if 0 < e {
		goto s
	}
	z = i(*H(p.Add(a, v(u(l0))+204)))
	if z&1 != 0 {
		goto t
	}
	A = z & 30
u:
	*H(p.Add(a, v(u(l0))+204)) = h(A)
	return 1
b:
	return F
r:
	O = i(*B(p.Add(a, v(u(l0))+140)))
	if O&1 != 0 {
		goto v
	}
	C = l0 + 136
	P = Fn60348(m, b, C, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn60339(m, C)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 1
c:
	c = G
	goto d
f:
	k = l0 + 206
	goto g
h:
	d = K
	goto i
j:
	l = g
	goto k
l:
	t = c
	goto m
n:
	w = 0
	goto o
p:
	y = (x - k) >> 1
	goto q
s:
	n = 0
	L = Fn60381(m, b, e, 2147483647, n, n, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 1
t:
	A = 2
	goto u
a:
	return 0
v:
	S = *I(p.Add(a, v(u(l0))+208))
	f = i(*T(p.Add(a, v(u(l0))+204)))
	if f < 0 {
		goto w
	}
	D = f >> 5
x:
	if D < 1 {
		goto y
	}
	if f&1 != 0 {
		goto z
	}
	E = f & 30
A:
	*H(p.Add(a, v(u(l0))+204)) = h(E)
	return 1
y:
	Fn60339(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	F = 0
	goto b
w:
	D = S
	goto x
z:
	E = 2
	goto A
}
func Fn59883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, k, d, l, n, c, o, q, r, s, t, w, x i
	var y j
	_ = r
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < f {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if g&1 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = l0 + 76
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	Fn60060(m, b+28, k, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn60392(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(q)
	*I(p.Add(a, u(c))) = 11515044
	r = Fn60348(m, c, l0+76, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+20)) = l0
	Fn60059(m, b+28, n, b+12, b+8, 3, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
e:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn60042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, j, k, l, n, o, q, r, s, t i
	var w, x i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < d {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if e != 218 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if f != 39 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
	if h != 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if c == 84 {
		goto c
	}
	if c != 67 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 13, 1))))
	if j != 109 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	if k != 110 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if l != 68 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if n != 1 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11477160
	o = i(*H(p.Add(a, u(b))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + o
	return
b:
	return
a:
	*I(p.Add(a, u(l1))) = 3
	Fn60048(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto b
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 13, 1))))
	if q != 111 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	if r != 67 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if s != 80 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if t != 1 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11477168
	w = i(*H(p.Add(a, u(b))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + w
	return
d:
	return
}
func Fn60264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, J, K, f, s, t, g, w, L, x, y, z, A, h, j i
	var B, N, k, C, c, O, D, P, l, n, Q, o, b, E, d, F i
	var G, e i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = 2
	J = base.I32_div_s(q, r)
	if q < r {
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+8))
	f = K
	s = J
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = 255
	w = t & g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	x = L + -1
	y = x & g
	if u(g) < u(x^t) {
		goto f
	}
	if u(l1) < u(w) {
		goto c
	}
	if u(y) < u(l1) {
		goto c
	}
g:
	return 1
a:
	return e
d:
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if j == h {
		e = h
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if B < 1 {
		e = h
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = N
	C = 0
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if u(O) < 32 {
		goto i
	}
	D = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = i(*T(p.Add(a, v(u(c))+4)))
	if l < D {
		goto j
	}
	n = l >> 5
k:
	if u(n) <= u(D) {
		d = 65535
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l&2 != 0 {
		goto l
	}
	o = Q
m:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+0)), 0, 2))))
	if b&63488 != 55296 {
		d = b
		goto b
	}
	if b&1024 != 0 {
		goto n
	}
	if 1 == n {
		d = b
		goto b
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 2))))
	if E&64512 != 56320 {
		d = b
		goto b
	}
	F = b<<10 + E + -56613888
o:
	if l1 == F&255 {
		goto g
	}
i:
	G = C + 1
	if B != G {
		k = k + 4
		C = G
		goto h
	}
	e = 0
	goto a
c:
	A = s + -1
	if A != 0 {
		f = f + 8
		s = A
		goto e
	}
	goto d
f:
	z = 1
	if u(w) <= u(l1) {
		e = z
		goto a
	}
	if u(l1) <= u(y) {
		e = z
		goto a
	}
	goto c
b:
	F = d
	goto o
j:
	n = P
	goto k
l:
	o = c + 6
	goto m
n:
	d = b
	goto b
}
func Fn60272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, c, h, e, j, f, l, n, w, d, x i
	var o, y, z i
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if r|s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(l0))+20)))
	if t&1 != 0 {
		goto a
	}
	g = 0
	if g < l2 {
		goto d
	}
	c = g
e:
	h = 0
	if h < l1 {
		goto f
	}
	e = h
g:
	j = 1114111
	if e < j {
		goto h
	}
	f = j
i:
	if u(c) < u(f) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1114112
	*I(p.Add(a, v(u(b))+4)) = f
	l = 1114111
	if u(c) < u(l) {
		goto k
	}
	n = l
l:
	*I(p.Add(a, v(u(b))+8)) = n + 1
	Fn60273(m, l0, b+4, 2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
j:
	d = *I(p.Add(a, v(u(l0))+36))
	if d == 0 {
		goto a
	}
	if d == 11206224 {
		goto c
	}
	x = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if o == x {
		goto m
	}
	y = *I(p.Add(a, k[31]))
	m.T0[o].(func(*base.Module, i, i))(m, y, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	*J(p.Add(a, v(u(l0))+36)) = 0
a:
	m.G0 = b + 16
	return l0
d:
	c = l2
	goto e
f:
	e = l1
	goto g
h:
	f = e
	goto i
k:
	n = c
	goto l
b:
	return 0
m:
	Fn9058(m, d)
	a = m.M
	goto c
}
func Fn60458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, G, an, b, d, ao, q, s, J, ap, aq, c, h, K, t, ar i
	var L, as, at, au, N, av, w, aw, j, k, ax, e, g, n, O, P i
	var x, Q, y, R, z, ay, S, az, aA, T, U, V, W, A, aB, aC i
	var X, Y, B, Z, aD, aa, ab, ac, ad, ae, C, aE, af, ag, aF, f i
	var D, aG, aH, aI, aJ, r, o, E, aK, ah, aL, aM, aN, ai, aO, F i
	var aj, aP, ak, l, al, aQ, aR, aS, aT i
	if l3 == 0 {
		return 0
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < am {
		goto d
	}
	if l0 != 0 {
		goto g
	}
	*I(p.Add(a, u(l3))) = 1
	return 0
d:
	return 0
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if G == an+-1 {
		*I(p.Add(a, u(l3))) = 8
		return 0
	}
	b = G + 1
	*I(p.Add(a, v(u(l0))+104)) = b
	d = *I(p.Add(a, v(u(l0))+88))
	switch i(u(d) >> 28) {
	case 0, 6:
		goto h
	case 1, 7, 14:
	case 2, 4, 5:
		goto i
	case 3:
		goto j
	case 8, 9:
		goto k
	default:
		goto d
	}
	*I(p.Add(a, u(l3))) = 17
	goto d
j:
	aS = Fn60459(m, l0, d, b, l1, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	return aS
k:
	aJ = *I(p.Add(a, v(u(l0))+4))
	r = aJ + 20
	o = -1
	if b < 0 {
		l = o
		goto b
	}
	E = d & 268435455
	switch i(u(d)>>28) + -8 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		l = o
	}
b:
	al = l
n:
	aQ = Fn60459(m, l0, al, b, l1, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	return aQ
i:
	ax = *I(p.Add(a, v(u(l0))+4))
	e = ax + 20
	g = -1
	if b < 0 {
		f = g
		goto a
	}
	n = d & 268435455
	switch i(u(d)>>28) + -2 {
	case 0:
		goto o
	default:
		f = g
	case 2:
		goto p
	case 3:
		goto q
	}
a:
	D = f
f:
	aG = *I(p.Add(a, v(u(l0))+104))
	aH = Fn60459(m, l0, D, aG, l1, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	return aH
h:
	ao = *I(p.Add(a, v(u(l0))+4))
	q = ao + 20
	if d&-268435456 != 1610612736 {
		goto r
	}
	s = d & 268435455
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if J <= s {
		goto s
	}
	ap = *I(p.Add(a, v(u(q))+24))
	c = ap + s<<1
t:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if h&64512 == 56320 {
		goto u
	}
	if h == 0 {
		L = c
		goto v
	}
	K = c
w:
	t = K + 2
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if ar != 0 {
		K = t
		goto w
	}
	L = t
v:
	j = c
	k = (L - c) >> 1
c:
	if l1 == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
x:
	return j
r:
	N = 0
	if 268435455 < u(d) {
		j = N
		k = N
		goto c
	}
	if d != 0 {
		goto y
	}
	w = 11533088
z:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	j = w + 4
	k = aw
	goto c
s:
	aq = *I(p.Add(a, v(u(q))+8))
	c = aq + (s-J)<<1
	goto t
u:
	if !(57326 < u(h)) {
		j = c + 2
		k = h & 1023
		goto c
	}
	if !(57342 < u(h)) {
		as = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
		j = c + 4
		k = h<<16 | as + 537985024
		goto c
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	j = c + 6
	k = at<<16 | au
	goto c
y:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	w = av + d<<2
	goto z
p:
	if n == 0 {
		f = g
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ac = ab + n<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad <= b {
		f = g
		goto a
	}
	ae = ac + 4
	if l2 == 0 {
		goto A
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ae+b<<2)), 0, 4)))
	if C < 0 {
		goto B
	}
	af = ab + C
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = af
A:
	ag = 2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ad<<(uint(ag)%32)+b<<(uint(ag)%32))), 0, 4)))
	f = aF
	goto a
q:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	T = aA + n<<1
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	if u(U) <= u(b) {
		f = g
		goto a
	}
	V = T + 2
	if l2 == 0 {
		goto D
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+b<<1)), 0, 2))))
	if W <= A {
		goto E
	}
	aB = *I(p.Add(a, v(u(e))+4))
	X = aB + A
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = X
D:
	Y = 1
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+b<<(uint(Y)%32)+U<<(uint(Y)%32))), 0, 2))))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if B < Z {
		aa = B
		goto G
	}
	aD = *I(p.Add(a, v(u(e))+28))
	aa = B - Z + aD
G:
	D = aa | 1610612736
	goto f
o:
	if n == 0 {
		f = g
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	P = O + n<<2
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	if u(x) <= u(b) {
		f = g
		goto a
	}
	Q = P + 2
	y = 1
	if l2 == 0 {
		goto H
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+b<<1)), 0, 2))))
	if R <= z {
		goto I
	}
	S = O + z
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = S
H:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q+x<<(uint(y)%32)+(x^-1)&y<<(uint(y)%32)+b<<2)), 0, 4)))
	D = az
	goto f
I:
	ay = *I(p.Add(a, v(u(e))+12))
	S = ay + z - R
	goto J
E:
	aC = *I(p.Add(a, v(u(e))+12))
	X = aC + A - W
	goto F
B:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	af = aE + C&2147483647
	goto C
e:
	return 0
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ai = aN + E<<1
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if u(aO) <= u(b) {
		l = o
		goto b
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai+b<<1)), 2, 2))))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if F < aj {
		ak = F
		goto K
	}
	aP = *I(p.Add(a, v(u(r))+28))
	ak = F - aj + aP
K:
	l = ak | 1610612736
	goto b
l:
	if E == 0 {
		l = o
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ah = aK + E<<2
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if aL <= b {
		l = o
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ah+b<<2)), 4, 4)))
	al = aM
	goto n
}
func Fn60619(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, l, c, n, d, o, e, q, f, r, g, s, t, h i
	if 31 < u(l0) {
		b = l0 + 128
		if 8 < u(b) {
			c = l0 + -65536
			if 34 < u(c) {
				d = l0 + -65792
				if 32 < u(d) {
					e = l0 + -66048
					if 13 < u(e) {
						f = l0 + -66304
						if 21 < u(f) {
							g = l0 + -66560
							if 8 < u(g) {
								if l0&-2 != 66816 {
									h = 568652
								} else {
									t = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2+i(k[32]))), 0, 4)))
									h = t
								}
								return h
							}
							s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11535488, 4)))
							return s
						}
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 11535392, 4)))
						return r
					}
					q = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 11535328, 4)))
					return q
				}
				o = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 11535184, 4)))
				return o
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 11535040, 4)))
			return n
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b<<2)), 11534992, 4)))
		return l
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 11534864, 4)))
	return j
}
func Fn60681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, c, f, o, g, q, r, s, t, h, w, x, y, z i
	var A, d, C, k, D, E, b, F, G i
	var H, K, L, N, O j
	_, _ = E, G
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 676, 1))))
	if n != 0 {
		return 145
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if c == 0 {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2136, 8)))
	*J(p.Add(a, v(u(c))+2136)) = H + 1
b:
	f = Fn60669(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+508))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 665, 1))))
	if q != 0 {
		h = g
		goto d
	}
	r = Fn60666(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+508))
	h = t
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 672, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4652, 4)))
	y = Fn52246(m, w, x, f, 20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	K = *J(p.Add(a, v(u(l0))+528))
	*J(p.Add(a, v(u(l0))+528)) = K + base.I64_extend_i32_s(f)
	A = *I(p.Add(a, v(u(l0))+508))
	d = A + 536
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C&15 != 0 {
		goto e
	}
	k = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if D == k {
		goto f
	}
e:
	E = Fn9547(m, d, 0)
	a = m.M
f:
	b = *I(p.Add(a, v(u(l0))+508))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 680, 8)))
	*J(p.Add(a, v(u(b))+680)) = L + 1
	F = i(*B(p.Add(a, v(u(b))+524)))
	if F != 1 {
		goto g
	}
	N = *J(p.Add(a, v(u(l0))+528))
	*J(p.Add(a, v(u(b))+528)) = N
g:
	G = Fn9550(m, b+536)
	a = m.M
	O = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, v(u(l0))+96)) = O + 1
	return 0
a:
	return 0
c:
	return -1
}
func Fn61039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, d, q, e, f, r, s, t, w, x, y, z, g, c i
	var A, C, h, k, D, E, F, l, G j
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+20)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 224, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	h = A - C
	k = base.I64_extend_i32_u(l2 + 20)
	if v(k) <= v(h) {
		goto b
	}
	D = *J(p.Add(a, v(u(d))+16))
	E = *J(p.Add(a, v(u(d))+8))
	if v(k) <= v(D+h+E*-20) {
		goto b
	}
	q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+496)), 0, 4))) = 135
	c = 1
a:
	m.G0 = b + 32
	return c
b:
	e = l2
d:
	f = 1
	r = Fn61040(m, l0, e, b+8, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		c = f
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))))
	if t != 0 {
		l = -1
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 8)))
	l = F
e:
	G = *J(p.Add(a, v(u(b))+8))
	x = *I(p.Add(a, v(u(b))+16))
	y = Fn61041(m, l0, G, x, l, b+28, b+24, b+20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		c = f
		goto a
	}
	g = *I(p.Add(a, v(u(b))+24))
	if g != 0 {
		e = g
		goto d
	}
	c = 0
	goto a
c:
	return 0
}
func Fn61191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, s, t, h, c, j, d, e, w, k, x, y, z, b, l, f i
	var n, A, o, q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 124, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 412, 4)))
	h = t + l1*68
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 2))))
	if c&512 == 0 {
		goto d
	}
	d = 8
a:
	e = Fn61192(m, l0, h, l2, l3, s+l1<<3, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if k == 0 {
		r = e
		goto e
	}
	if e != 0 {
		b = k
		l = e
		goto f
	}
	x = Fn60972(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+100))
	b = z
	l = x
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == b+24 {
		o = b
		goto c
	}
	if f != 0 {
		goto g
	}
	q = b
h:
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, v(u(l0))+100)) = 0
	r = l
e:
	return r
d:
	if c&129 == 0 {
		d = 4
		goto a
	}
	if c&2048 != 0 {
		goto i
	}
	j = 65
j:
	d = j
	goto a
i:
	j = 32833
	goto j
b:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	q = o
	goto h
g:
	Fn9058(m, f)
	a = m.M
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = n
	*I(p.Add(a, u(b))) = n
	A = *I(p.Add(a, v(u(l0))+100))
	o = A
	goto c
}
func Fn61197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, j, e, r, s, k, t, l, d, w, f, x, n, y, o i
	var z, h, g i
	q = m.G0
	c = q - 16
	m.G0 = c
	j = l0 + 2
	e = l2 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	k = r<<8&32512 | s - j
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if t&46 != 0 {
		goto b
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l
	d = l0 + l
	w = base.I32_div_u_s(k, d<<1)
	f = e + d*w
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = f + d
	if d == 0 {
		g = f
		goto a
	}
	base.MemoryCopy(m, l3, f, d)
	g = f
a:
	m.G0 = c + 16
	return g
b:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(x)
	n = e
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	o = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, l1, l0, c+12, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if o != 0 {
		goto e
	}
	g = 0
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = o
	g = n
	goto a
e:
	h = *I(p.Add(a, v(u(c))+12))
	if u(h) < u(e+i(u(k)>>1)-l0+-2) {
		n = h
		goto c
	}
	goto f
d:
	return 0
}
func Fn61228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, d, y, e, g, k, z, A, B, C, l, D, E, n i
	var F, f i
	var o, q, c, G, r, K, s, L, t, N j
	w = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(w)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	if v(o) < v(q) {
		goto c
	}
	c = q
d:
	d = base.I32_wrap_i64(c)
	if c == 0 {
		goto e
	}
	G = *J(p.Add(a, u(l1)))
	y = *I(p.Add(a, v(u(l1))+8))
	r = G
	e = y
	g = 1
f:
	k = -1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	A = Fn52216(m, z, b+14, 2, r, 52)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		f = k
		goto b
	}
	K = *J(p.Add(a, u(l1)))
	s = K + 2
	*J(p.Add(a, u(l1))) = s
	C = *I(p.Add(a, v(u(l0))+132))
	l = i(*H(p.Add(a, v(u(b))+14)))
	D = Fn52216(m, C, e, l, s, 52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = k
		goto b
	}
	L = *J(p.Add(a, u(l1)))
	t = L + base.I64_extend_i32_u(l)
	*J(p.Add(a, u(l1))) = t
	n = g + 1
	if u(n) <= u(d) {
		r = t
		e = e + l2
		g = n
		goto f
	}
	*I(p.Add(a, v(u(l1))+24)) = d
	F = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = F
	N = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = N - c
e:
	f = l2 * d
b:
	m.G0 = b + 16
	return f
c:
	c = o
	goto d
a:
	return 0
}
func Fn62435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, o, q, r, f, s, k, l, t, d, w, x, y i
	var z, n i
	var A j
	_ = y
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	e = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = o
f:
	l = k & 65535
	switch l {
	case 0, 1:
		goto g
	case 2:
		d = l0 + 392
		goto a
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n != 0 {
		c = n
		e = e + 4
		goto d
	}
c:
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(u(f)>>3))), 0, 1))))
	if i(u(s)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto f
a:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, c, A, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	goto b
j:
	d = l0 + 416
	goto a
i:
	d = l0 + 408
	goto a
h:
	d = l0 + 400
	goto a
g:
	Fn63357(m, l0+32, l, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
k:
	return 0
}
func Fn62932(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var b, n, o, c, d, f, q, r, g, s, h, t, j, e, w, x i
	var y, k, z i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4)))
	*I(p.Add(a, v(u(l0))+536)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4)))
	*I(p.Add(a, v(u(l0))+540)) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(o) <= u(b) {
		goto a
	}
	c = b
b:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto a
	}
	f = c & 127
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(q) <= u(f) {
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	g = r + f*896
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	h = *I(p.Add(a, v(u(l0))+536))
	if s&3 != 2 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+540))
	if t == 1 {
		goto d
	}
c:
	j = 1
	*I(p.Add(a, v(u(l0))+540)) = j
	e = h + j
	*I(p.Add(a, v(u(l0))+536)) = e
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(w) <= u(e)) {
		c = e
		goto b
	}
a:
	k = 1
	*I(p.Add(a, v(u(l0))+540)) = k
	z = *I(p.Add(a, v(u(l0))+536))
	*I(p.Add(a, v(u(l0))+536)) = z + k
	return 137
d:
	*I(p.Add(a, v(u(l0))+548)) = 2
	*I(p.Add(a, v(u(l0))+544)) = h
	x = Fn62933(m, l0, g, 18700992)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
	return 0
}
func Fn62948(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var b, n, o, c, d, f, q, r, g, s, h, t, j, e, w, x i
	var y, k, z i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	*I(p.Add(a, v(u(l0))+440)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	*I(p.Add(a, v(u(l0))+444)) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(o) <= u(b) {
		goto a
	}
	c = b
b:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto a
	}
	f = c & 127
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(q) <= u(f) {
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	g = r + f*768
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	h = *I(p.Add(a, v(u(l0))+440))
	if s&3 != 2 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+444))
	if t == 1 {
		goto d
	}
c:
	j = 1
	*I(p.Add(a, v(u(l0))+444)) = j
	e = h + j
	*I(p.Add(a, v(u(l0))+440)) = e
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(w) <= u(e)) {
		c = e
		goto b
	}
a:
	k = 1
	*I(p.Add(a, v(u(l0))+444)) = k
	z = *I(p.Add(a, v(u(l0))+440))
	*I(p.Add(a, v(u(l0))+440)) = z + k
	return 137
d:
	*I(p.Add(a, v(u(l0))+452)) = 2
	*I(p.Add(a, v(u(l0))+448)) = h
	x = Fn62949(m, l0, g, 18700992)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
	return 0
}
func Fn62962(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var b, n, o, c, d, f, q, r, g, s, h, t, j, e, w, x i
	var k, y i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, v(u(l0))+184)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+188)) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(o) <= u(b) {
		goto a
	}
	c = b
c:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		goto a
	}
	f = c & 255
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(q) <= u(f) {
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	g = r + f*3904
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(464), 4)))))
	h = *I(p.Add(a, v(u(l0))+184))
	if s&3 != 2 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+188))
	if t == 1 {
		goto b
	}
d:
	j = 1
	*I(p.Add(a, v(u(l0))+188)) = j
	e = h + j
	*I(p.Add(a, v(u(l0))+184)) = e
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(w) <= u(e)) {
		c = e
		goto c
	}
a:
	k = 1
	*I(p.Add(a, v(u(l0))+188)) = k
	y = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = y + k
	return 137
b:
	*I(p.Add(a, v(u(l0))+196)) = 2
	*I(p.Add(a, v(u(l0))+192)) = h
	x = Fn62963(m, l0, g, 18700992)
	a = m.M
	return x
	goto b
}
func Fn62978(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var b, n, o, c, d, f, q, r, g, s, h, t, j, e, w, x i
	var y, k, z i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	*I(p.Add(a, v(u(l0))+280)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	*I(p.Add(a, v(u(l0))+284)) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(o) <= u(b) {
		goto a
	}
	c = b
b:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto a
	}
	f = c & 127
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(q) <= u(f) {
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	g = r + f*576
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	h = *I(p.Add(a, v(u(l0))+280))
	if s&3 != 2 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+284))
	if t == 1 {
		goto d
	}
c:
	j = 1
	*I(p.Add(a, v(u(l0))+284)) = j
	e = h + j
	*I(p.Add(a, v(u(l0))+280)) = e
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(w) <= u(e)) {
		c = e
		goto b
	}
a:
	k = 1
	*I(p.Add(a, v(u(l0))+284)) = k
	z = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(l0))+280)) = z + k
	return 137
d:
	*I(p.Add(a, v(u(l0))+292)) = 2
	*I(p.Add(a, v(u(l0))+288)) = h
	x = Fn62979(m, l0, g, 18700992)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
	return 0
}
func Fn63018(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var as, e, K, L, N, h, O, x, P, k, at, l, au, av, Q, R i
	var S, aw, ax, T, y, n, ay, az, V, W, X, Y, aA, Z, z, o i
	var A, aa, C, aB, aC, ab, b, aD, ac, f, D, aE, aF, ad, c, aG i
	var ae, g, aH, aI, aJ, af, E, ag, q, aK, r, aL, aM, ah, ai, aj i
	var aN, aO, ak, F, s, aP, aQ, al, am, an, ao, aR, ap, G, H i
	var t, aq, w, ar j
	_, _ = au, aL
	as = m.G0
	e = as - 16
	m.G0 = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+184)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = K
	L = 18574840
	*I(p.Add(a, v(u(e))+8)) = L
	N = 137
	h = e + 12
	O = l0 + 184
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 65535 < u(x) {
		goto c
	}
	P = x & 255
	k = i(u(x) >> 8)
l:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	at = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+k<<2, i(0), 4)))))
	if l == at {
		goto c
	}
	au = 68
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	Q = 3904
	R = P * Q
	S = av + R
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	T = aw + ax*Q
	if u(T) <= u(S) {
		goto i
	}
	y = R
	n = S
m:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n+464, i(0), 4)))))
	if ay&3 != 2 {
		goto n
	}
	az = base.I32_div_s(y, i(3904))
	V = az + k<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = V
	Z = V + 1
	z = n
o:
	*I(p.Add(a, u(h))) = Z
	if z == 0 {
		H = N
		goto j
	}
	o = z
p:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if aa == 0 {
		goto k
	}
	C = A + 40
	t = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 504, 8)))
	aB = base.B2i32(t == 0)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 1))))
	if aC != 1 {
		goto q
	}
	b = aB ^ 1
d:
	aD = *I(p.Add(a, v(u(C))+8))
	switch aD {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
		ac = 0
	}
w:
	f = ac
a:
	if f == 0 {
		goto e
	}
	if aa == 1 {
		goto k
	}
	D = A + 64
	w = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 3256, 8)))
	aE = base.B2i32(w == 0)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if aF != 1 {
		goto x
	}
	c = aE ^ 1
f:
	aG = *I(p.Add(a, v(u(D))+8))
	switch aG {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
		ae = 0
	}
D:
	g = ae
b:
	if g == 0 {
		goto e
	}
k:
	aH = Fn63011(m, l0, o+3248)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto E
	}
	if aH != 0 {
		goto e
	}
	aJ = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+188)) = aJ + 1
	H = 0
j:
	m.G0 = e + 16
	return H
c:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(8), 4)))))
	Z = aA
	z = 0
	goto o
i:
	Y = k + 1
	if Y != 256 {
		P = 0
		k = Y
		goto l
	}
	goto c
n:
	W = 3904
	X = n + W
	if u(X) < u(T) {
		y = y + W
		n = X
		goto m
	}
	goto i
F:
	H = N
	goto j
e:
	af = *I(p.Add(a, v(u(e))+8))
	E = *I(p.Add(a, u(h)))
	if 65535 < u(E) {
		goto g
	}
	ag = E & 255
	q = i(u(E) >> 8)
G:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	aK = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af+148+q<<2, i(0), 4)))))
	if r == aK {
		goto g
	}
	aL = 68
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	ah = 3904
	ai = ag * ah
	aj = aM + ai
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	ak = aN + aO*ah
	if u(ak) <= u(aj) {
		goto h
	}
	F = ai
	s = aj
H:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s+464, i(0), 4)))))
	if aP&3 != 2 {
		goto I
	}
	aQ = base.I32_div_s(F, i(3904))
	al = aQ + q<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = al
	ap = al + 1
	G = s
J:
	*I(p.Add(a, u(h))) = ap
	if G != 0 {
		o = G
		goto p
	}
	goto F
q:
	ab = -1
	if t == 0 {
		b = ab
		goto d
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	if v(t) < v(aq) {
		b = ab
		goto d
	}
	b = base.B2i32(v(aq) < v(t))
	goto d
u:
	ac = base.B2i32(0 < b)
	goto w
v:
	f = i(u(b) >> 31)
	goto a
t:
	f = base.B2i32(b < 1)
	goto a
s:
	f = base.B2i32(-1 < b)
	goto a
r:
	f = base.B2i32(b == 0)
	goto a
x:
	ad = -1
	if w == 0 {
		c = ad
		goto f
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 8)))
	if v(w) < v(ar) {
		c = ad
		goto f
	}
	c = base.B2i32(v(ar) < v(w))
	goto f
B:
	ae = base.B2i32(0 < c)
	goto D
C:
	g = i(u(c) >> 31)
	goto b
A:
	g = base.B2i32(c < 1)
	goto b
z:
	g = base.B2i32(-1 < c)
	goto b
y:
	g = base.B2i32(c == 0)
	goto b
E:
	return 0
g:
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(8), 4)))))
	ap = aR
	G = 0
	goto J
h:
	ao = q + 1
	if ao != 256 {
		ag = 0
		q = ao
		goto G
	}
	goto g
I:
	am = 3904
	an = s + am
	if u(an) < u(ak) {
		F = F + am
		s = an
		goto H
	}
	goto h
	goto h
}
func Fn63267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, h, k, l, d, n, f, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, g i
	var J j
	_, _, _ = s, A, F
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = e
	c = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = h
f:
	switch f & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 0 {
		b = g
		c = c + 4
		goto d
	}
c:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto f
i:
	J = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))))
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, b, J, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, b, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, b, l0+20, o, 16044356)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return 0
}
func Fn64051(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, n, g, o, q, f, r, s, t i
	var e, h j
	c = Fn9012(m, 297600)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15053632
	*I(p.Add(a, u(c))) = 11572040
	*I(p.Add(a, v(u(c))+8)) = c + 297576
	d = c + 24
	n = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544424
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 211240, 1))) = b(g)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 211244, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[33]))) = b(g)
	*B(p.Add(a, v(u(d))+v(k[34]))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 214452, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296064, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[36]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[38]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[39]))), 0, 8))) = e
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = q
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296104, 4))) = f
	*I(p.Add(a, u(d))) = 11543960
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296208, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296468, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296540, 4))) = f
	r = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*B(p.Add(a, v(u(c))+v(k[40]))) = b(f)
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 297568, 8))) = h
	*B(p.Add(a, v(u(c))+v(k[41]))) = b(f)
	*B(p.Add(a, v(u(c))+v(k[42]))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[43]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[44]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[45]))), 0, 4))) = f
	*B(p.Add(a, v(u(c))+v(k[46]))) = b(base.B2i32(t == 16))
	return c
}
func Fn64292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, c, q, e, r, s, t, b, g, k, w, d i
	var f j
	l = m.G0
	if l1 != 0 {
		d = 0
		goto a
	}
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(q-e) < 376 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = e + 376
	b = e
c:
	g = 0
	if b == g {
		d = g
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = f
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	*J(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = k
	*I(p.Add(a, v(u(b))+40)) = 929863
	*I(p.Add(a, u(b))) = 11575812
	w = 1
	*H(p.Add(a, v(u(b))+48)) = h(w)
	*I(p.Add(a, v(u(b))+36)) = 11550292
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = f
	d = b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	return 0
b:
	r = Fn52150(m, c, 376)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto c
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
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
func Fn64718(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var k, c, e, l, f, g, n, o, q, r, s, t, w, x, y, z i
	var A, C, h, d i
	var D j
	_ = x
	k = m.G0
	c = k - 208
	m.G0 = c
	e = 1
	if l0 == 0 {
		d = e
		goto a
	}
	if l2 == 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto d
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
	d = f
a:
	m.G0 = c + 208
	return d
d:
	base.MemoryFill(m, c+12, i(0), i(196))
	g = Fn52009(m, l3, 32, 0, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if g != 0 {
		goto e
	}
	d = 1
	goto a
f:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 1))) = b(h)
	d = h
	goto a
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto f
c:
	w = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	if w == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
e:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = Fn65624(m, l1, base.I32_wrap_i64(l2)+-1, g, o, q, r, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto h
i:
	m.G0 = c
	x = Fn9042(m, i(D))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn52473(m, 233989)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = e
	goto a
g:
	return 0
}
func Fn64928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var l, d, e, n, o, q, r, s, f, t, c, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, g, P, Q, h i
	var k, R, S j
	_, _, _ = E, H, P
	l = m.G0
	d = l - 1536
	m.G0 = d
	e = Fn65061(m, d, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn64926(m, e, l1, l3, d+1532)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		g = 1
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	f = Fn9693(m, 128, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if f == 0 {
		goto g
	}
	c = Fn12990(m, f)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l4
	*I(p.Add(a, u(c))) = 9948728
	w = 8
	*B(p.Add(a, v(u(c))+98)) = b(w)
	*I(p.Add(a, v(u(c))+80)) = 21
	if l4 < k {
		goto d
	}
	x = i(*B(p.Add(a, v(u(c))+107)))
	if x&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+80)) = 22
d:
	y = 1
	*B(p.Add(a, v(u(c))+103)) = b(y)
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1532, 4)))
	A = Fn64927(m, e, z, l2, l3, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	g = A
f:
	P = Fn65062(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	h = g
h:
	m.G0 = d + 1536
	return h
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto i
	}
	m.ExcPending = 1
	goto a
c:
	D = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = Fn65062(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto b
i:
	m.G0 = d
	H = Fn9042(m, i(S))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn52473(m, 475162)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 1
	goto h
e:
	return 0
}
func Fn65069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, h, j, z, A, c, B, d, C, e, D, l, n, o, f i
	var q, r, E, s, F, G, H, J, K, t, w, x, g i
	_ = C
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	*I(p.Add(a, u(b))) = l1
	if l0 != 0 {
		goto c
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = 28323
	j = 8
	z = Fn26360(m, h, b+j, 5, j, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
b:
	m.G0 = b + 16
	return g
c:
	c = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6472, 4)))
	d = *I(p.Add(a, v(u(l0))+v(k[47])))
	C = base.B2i32(d < c)
	if d < c {
		goto d
	}
	e = d
e:
	if e == 0 {
		g = c
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+v(k[48])))
	if d < c {
		goto f
	}
	l = l0 + 6468
g:
	n = 2
	o = 0
	f = l
	q = e << (uint(n) % 32)
h:
	r = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+l1<<(uint(n)%32))), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if F&G == r {
		t = r
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = J
i:
	w = t | o
	x = q + -4
	if x != 0 {
		o = w
		f = f + 4
		q = x
		goto h
	}
	g = w
	goto b
a:
	return 0
d:
	e = B
	goto e
f:
	l = D
	goto g
}
func Fn65219(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, c, g, h, k, l, n, o, q, r, s, t i
	var w j
	_ = n
	d = m.G0
	a = d - 1264
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 1260, 4))) = 0
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4)))
	c = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, a+1260)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, a+1064, i(0), i(196))
	h = *I(p.Add(b, v(u(a))+1260))
	k = Fn65614(m, l0, c, h, a+1064)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+20)) = a + 1068
	n = Fn9423(m, a+32, 1024, 1562038, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(b, u(l0)))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(b, u(a))) = a + 32
	m.T0[r].(func(*base.Module, i, i, i, i))(m, l0, 1, 85, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	Fn9058(m, c)
	b = m.M
c:
	m.G0 = a + 1264
	return
b:
	return
a:
	t = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn9058(m, c)
	b = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
}
func Fn65334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, n, c, o, y, g, q, r i
	var z, A, C, d, e, D, f, s, t, h, l, E, F, w, x j
	b = l2
a:
	if b < 8 {
		goto b
	}
	n = b + -8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(n+l1)), 0, 8)))
	if z == 2314885530818453536 {
		b = n
		goto a
	}
b:
	c = l1 + b
c:
	if u(c) <= u(l1) {
		goto d
	}
	o = c + -1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if y == 32 {
		c = o
		goto c
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	g = l1
	d = A
	e = C
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	D = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 13440224, 1))))
	f = (e&63+d)*D + e<<8 ^ e
	s = d + 3
	t = j(*B(p.Add(a, v(u(q))+v(k[49]))))
	if base.B2i32(t == 0) == 0 {
		goto f
	}
	h = s
	l = f
g:
	r = g + 1
	if u(r) < u(c+0) {
		g = r
		d = h
		e = l
		goto e
	}
	w = h
	x = l
h:
	*J(p.Add(a, u(l3))) = x
	*J(p.Add(a, u(l4))) = w
	return
d:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	w = E
	x = F
	goto h
f:
	h = d + 6
	l = (f&63+s)*t + f<<8 ^ f
	goto g
}
func Fn65339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, s, d, c, t, w, x, y, k, l, z, n, A, e, C, f i
	var D, o, E, F, q, g, h, r i
	if l2 == 0 {
		r = l3
		goto b
	}
	j = l1 + l2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = l1
	c = l3
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == 0 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	l = *I(p.Add(a, v(u(l0))+64))
	if l == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z+k<<2)), 0, 4)))
	if n == 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+A*12)), 0, 4)))
	if e < 256 {
		f = c
		goto f
	}
	C = i(u(e) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(C)
	f = c + 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(e)
	o = f + 1
g:
	g = d + 2
	h = o
h:
	if u(g) < u(j) {
		d = g
		c = h
		goto c
	}
	r = h
b:
	return r - l3
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	q = 1
	g = d + q
	h = c + q
	goto h
d:
	return 0
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(k)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(D)
	o = c + 2
	goto g
}
func Fn65505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var t, c, g, h, j, w, x, k, y, e, l, n, o, q, r, z i
	var A, s, C, f, D, E, F i
	var G d
	t = m.G0
	c = t - 272
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	g = 255
	if u(l2) < u(g) {
		goto c
	}
	h = g
d:
	j = l1 + h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	k = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, c+12, l1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 1 <= k {
		goto e
	}
	f = c + 16
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	G = Fn65650(m, c+16, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l3)))
	F = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, u(l3))) = l1 + (E-(c+16))*F
	m.G0 = c + 272
	return G
e:
	e = c + 16
	l = k
	n = l1
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 100 < u(o+-1) {
		f = e
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	q = e + 1
	r = n + l
	z = *I(p.Add(a, v(u(l0))+108))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	s = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, c+12, r, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < s {
		e = q
		l = s
		n = r
		goto f
	}
	f = q
	goto b
c:
	h = l2
	goto d
a:
	return d(0)
}
func Fn65711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, H, K, b, c, L, q, N, f, r, O, P, s, Q, g, R i
	var S, d, e, T, t, V, h, w, W, X, x, Y, y, k, l, Z i
	var z, aa, A, ab, ac, ad, ae i
	var B, n, af, ag, o, C, D, E, F, ah j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if G != 2 {
		b = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, v(u(l0))+4))
		L = *I(p.Add(a, v(u(l0))+8))
		if c|b != 0 {
			q = b*365 + c*31 + L + -31
			if 2 < u(c) {
				N = base.I32_div_s(c<<2+23, i(-10))
				f = b
				r = q + N
			} else {
				f = b + -1
				r = q
			}
			O = base.I32_div_s(f, i(4))
			P = base.I32_div_s(f, i(100))
			s = 3
			Q = base.I32_div_s(P*s+s, i(-4))
			g = O + r + Q
		} else {
			g = 0
		}
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
		if R != 2 {
			d = *I(p.Add(a, u(l1)))
			e = *I(p.Add(a, v(u(l1))+4))
			T = *I(p.Add(a, v(u(l1))+8))
			if e|d != 0 {
				t = d*365 + e*31 + T + -31
				if 2 < u(e) {
					V = base.I32_div_s(e<<2+23, i(-10))
					h = d
					w = t + V
				} else {
					h = d + -1
					w = t
				}
				W = base.I32_div_s(h, i(4))
				X = base.I32_div_s(h, i(100))
				x = 3
				Y = base.I32_div_s(X*x+x, i(-4))
				y = W + w + Y
			} else {
				y = 0
			}
			k = y
			l = g
		} else {
			S = *I(p.Add(a, v(u(l1))+8))
			k = S
			l = g
		}
	} else {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		K = *I(p.Add(a, v(u(l0))+8))
		k = H
		l = K
	}
	Z = *I(p.Add(a, v(u(l0))+16))
	z = 60
	aa = *I(p.Add(a, v(u(l0))+12))
	A = 3600
	ab = *I(p.Add(a, v(u(l0))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ad = *I(p.Add(a, v(u(l1))+12))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	B = base.I64_extend_i32_s(l2)
	n = 1000000
	af = j(*U(p.Add(a, v(u(l0))+24)))
	ag = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	o = (base.I64_extend_i32_s(l-k*l2)*86400+base.I64_extend_i32_u(Z*z+aa*A+ab)-base.I64_extend_i32_u(ac*z+ad*A+ae)*B)*n + (af - ag*B)
	C = 63
	D = o >> (uint(C) % 64)
	E = o ^ D - D
	F = base.I64_div_u_s(E, n)
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = F
	ah = E - F*n
	*U(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = u(ah)
	return base.I32_wrap_i64(j(v(o) >> (uint(C) % 64)))
}
func Fn66040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, e, q, r, s, t, b, j, c, k, f, g, l, w, x i
	var y, n, o i
	if l3 <= l4 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = l3 - l4
	e = l1 + l4<<2
c:
	if d != 0 {
		goto d
	}
	q = Fn9012(m, 48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	j = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14733660
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = j
	base.MemoryFill(m, b+8, i(0), i(40))
	c = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = b
	k = h + -1
	if k != 0 {
		h = k
		e = e + 4
		goto c
	}
b:
	if l3 < 1 {
		goto f
	}
	f = l1
	g = l2
	l = l3
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn66110(m, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 4
	o = l + -1
	if o != 0 {
		f = f + n
		g = g + n
		l = o
		goto g
	}
f:
	return
d:
	s = Fn66126(m, d, 48)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		j = d
		goto e
	}
a:
	return
}
func Fn66074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, e, l, c, n, f, o, q, r, d, s, g, t, w, x i
	var h, j, y i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b&7 == 0 {
		goto b
	}
	if b&1 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = 1
	*I(p.Add(a, v(u(l0))+8)) = k | e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c&e == 0 {
		f = c
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c&-2)), 0, 4)))
	f = n
d:
	Fn66129(m, l0+16, l&-4, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	if b&2 == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q | 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d&1 == 0 {
		g = d
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	g = s
f:
	Fn66129(m, l0+20, r&-4, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	if b&4 == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x | b
b:
	h = *I(p.Add(a, v(u(l1))+4))
	if h&1 == 0 {
		goto h
	}
	j = 4
	Fn66281(m, l0+j, h&-2+j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	return
a:
	return
}
func Fn66185(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var z, b, A, C, D, E, F, c, h, l, e, n, o, q, G, d i
	var H, K, k, r, L, s, N, f, g, t, O, w, P, x, y i
	var Q, R j
	z = m.G0
	b = z - 48
	m.G0 = b
	A = Fn25781(m, b+47, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	E = *I(p.Add(a, v(u(l1))+4))
	F = *I(p.Add(a, v(u(l1))+8))
	c = (E + -1) & base.I32_wrap_i64(j(v(base.I64_extend_i32_u(A^F)*-7046029254386353131)>>32))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D+c<<2)), 0, 4)))
	l = h & 1
	if h == 0 {
		goto a
	}
	if l != 0 {
		goto a
	}
	e = h
e:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if Q != l2 {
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
	if l == 0 {
		goto c
	}
	o = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = l2
	y = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8))) = l2
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(b))+8)) = R
	G = m.G0
	d = G - y
	m.G0 = d
	H = *I(p.Add(a, v(u(l1))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+c<<2)), 0, 4)))
	k = K + -1
	Fn66262(m, d+o, k, b+o)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if r == q {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = r
	g = L
h:
	if l3 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = g
	*I(p.Add(a, u(l3))) = f
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if f != t {
		goto j
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 6, 1))))
	if g == O {
		x = 0
		goto k
	}
j:
	w = 24
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f+g&255*w+w)), 0, 4)))
	x = P
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = x
	m.G0 = d + 16
	goto b
f:
	n = *I(p.Add(a, u(e)))
	if n != 0 {
		e = n
		goto e
	}
	goto c
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6, 1))))
	f = s
	g = N
	goto h
}
func Fn66412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, c, q, r, d, e, s, t, f, g, w, x, h, k, y i
	var z, l, n, A, B, C, D, E, F i
	var G j
	_, _, _, _, _ = q, s, w, y, A
	o = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	b = l1 & 1
	if b != 0 {
		goto b
	}
	c = 9359917
c:
	q = Fn7953(m, l0, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l1 & 2
	if d != 0 {
		goto d
	}
	e = 9359917
e:
	s = Fn7953(m, l0, e, i(u(d)>>1))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = l1 & 4
	if f != 0 {
		goto f
	}
	g = 9359917
g:
	w = Fn7953(m, l0, g, i(u(f)>>2))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = l1 & 8
	if h != 0 {
		goto h
	}
	k = 9359917
i:
	y = Fn7953(m, l0, k, i(u(h)>>3))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = l1 & 16
	if l != 0 {
		goto j
	}
	n = 9359917
k:
	A = Fn7953(m, l0, n, i(u(l)>>4))
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < D {
		goto l
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	return
b:
	c = 1409390
	goto c
d:
	e = 1409995
	goto e
f:
	g = 1555618
	goto g
h:
	k = 1499234
	goto i
j:
	n = 1089314
	goto k
}
func Fn66531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, e, f, g, k, l, b, n, h, o, q, r, s, c i
	d = -6
	if l2 == 0 {
		c = d
		goto a
	}
	if l3 != 56 {
		c = d
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if j&255 != 49 {
		c = d
		goto a
	}
	if l0 != 0 {
		goto c
	}
	return -2
a:
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if e != 0 {
		g = e
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 0
	f = 28871
	*I(p.Add(a, v(u(l0))+32)) = f
	g = f
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if k != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+36)) = 28872
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = m.T0[g].(func(*base.Module, i, i, i) i)(m, l, 1, 7120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if b == 0 {
		return -4
	}
	base.MemoryFill(m, b+8, i(0), i(7112))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 16180
	*I(p.Add(a, u(b))) = l0
	*I(p.Add(a, v(u(l0))+28)) = b
	h = Fn66530(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+40))
	r = *I(p.Add(a, v(u(l0))+36))
	m.T0[r].(func(*base.Module, i, i))(m, q, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, v(u(l0))+28)) = 0
		c = h
		goto a
	}
b:
	return 0
}
