package p235

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p234"
	"sync/atomic"
	p "unsafe"
)

func Fn672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, g, q, r, s, h, t, w, j, x, y, k, z, A i
	var d, B, l, C, D, b, E, F, e, G, c i
	f = Fn3819(m, l1, 125390)
	a = m.M
	if f == 0 {
		goto e
	}
	n = Fn3845(m, f, l0+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	b = 1208
b:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 525115, b, 124751)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 316, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = e
c:
	return c
e:
	g = Fn3819(m, l1, 429435)
	a = m.M
	if g == 0 {
		goto f
	}
	q = Fn3830(m, g, l0+56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	b = 1214
	goto b
a:
	return 0
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s != 0 {
		goto g
	}
	h = Fn3819(m, l1, 294553)
	a = m.M
	if h == 0 {
		goto d
	}
	t = Fn3847(m, h, l0+996)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		b = 1222
		goto b
	}
d:
	d = 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if B != 3 {
		c = d
		goto c
	}
	l = Fn3819(m, l1, 492607)
	a = m.M
	if l == 0 {
		c = d
		goto c
	}
	C = Fn3822(m, l, l0+2464)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = d
		goto c
	}
	b = 1250
	goto b
g:
	j = Fn3819(m, l1, 354277)
	a = m.M
	if j == 0 {
		goto h
	}
	x = Fn3847(m, j, l0+2512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = 1229
		goto b
	}
h:
	k = Fn3819(m, l1, 354266)
	a = m.M
	if k == 0 {
		goto d
	}
	z = Fn3847(m, k, l0+2516)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	b = 1235
	goto b
}
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, q, r, s, f, t, w, b, x, l, g, y, z, A i
	var c, h, C, D, E, F, G, H, J, j, K, L, N, O, P, k i
	var Q, e i
	n = m.G0
	d = n - 16
	m.G0 = d
	o = Fn3774(m, l2, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531317, 2791, 150171)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 786691, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = f
c:
	m.G0 = d + 16
	return e
f:
	if l1 == 0 {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1985, 1))))
	if w&2 != 0 {
		goto d
	}
	b = 0
g:
	if l1 != 0 {
		goto h
	}
	l = -1
i:
	if l <= b {
		goto d
	}
	g = 0
	if l1 == g {
		c = g
		goto e
	}
	if b < 0 {
		c = g
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if y <= b {
		c = 0
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+b<<2)), 0, 4)))
	c = A
e:
	if c == 0 {
		goto b
	}
	h = Fn5602(m, c, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	D = Fn3773(m, l2, h, d+12, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = Fn5602(m, c, d+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != h {
		goto b
	}
	b = b + 1
	goto g
a:
	return 0
d:
	L = Fn3775(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = 1
		goto c
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531317, 2815, 150171)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = k
	goto c
j:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 531317, 2808, 150171)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = j
	goto c
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = x
	goto i
b:
	goto j
}
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, k, q, l, r, s, t, b, w, x, y, n, c, d, o i
	var z, e, A, C, h, D, E, j i
	f = 0
	if l1 == f {
		j = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g == 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if k == 0 {
		goto c
	}
	m.T0[k].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 1
b:
	return j
c:
	t = i(*B(p.Add(a, u(l1))))
	if t == 5 {
		c = -1
		goto e
	}
	b = *I(p.Add(a, v(u(l1))+4))
	switch b + -1 {
	case 0:
		goto g
	case 1, 2, 3:
		c = b
		goto e
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	if b == -4 {
		goto j
	}
	c = b
e:
	if l2 == 0 {
		goto k
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = 549755813888
	*I(p.Add(a, v(u(d))+4)) = c
	e = d
l:
	A = i(*B(p.Add(a, u(l1))))
	if A != 5 {
		goto d
	}
	if e == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = C | 64
d:
	E = *I(p.Add(a, u(l0)))
	j = base.B2i32(E != 0)
	goto b
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if l == 0 {
		goto c
	}
	r = m.T0[l].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
j:
	h = Fn3730(m, 8, 521231, 299)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == 0 {
		j = f
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 4294967295
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	goto d
h:
	n = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = n
	return n
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = y
	return 1
i:
	w = Fn4136(m, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = w
	return 1
k:
	o = Fn1072(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	e = o
	goto l
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, f, s, j, t, w, g, x, k, q, r, y, z, A, h i
	var C, l, n, o, D, E, F, G, e i
	_, _, _ = s, x, C
	a = l2
	if l0 == 0 {
		goto e
	}
	if 1 <= l1 {
		goto f
	}
	return -1
b:
	return 1
c:
	if 2047 < u(a) {
		goto g
	}
	f = 2
	s = base.B2i32(u(c) < u(f))
	if u(c) < u(f) {
		goto h
	}
	j = f
i:
	if l0 == 0 {
		e = j
		goto a
	}
	if u(c) < u(f) {
		e = j
		goto a
	}
	t = a&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(t)
	w = i(u(a)>>6) | 192
	*B(p.Add(d, u(l0))) = b(w)
	return 2
f:
	if 127 < u(a) {
		c = l1
		goto c
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	goto b
e:
	if 128 <= u(a) {
		c = 4
		goto c
	}
	goto b
d:
	return -2
a:
	return e
g:
	if 65535 < u(a) {
		goto j
	}
	if a&63488 == 55296 {
		goto d
	}
	g = 3
	x = base.B2i32(u(c) < u(g))
	if u(c) < u(g) {
		goto k
	}
	k = g
l:
	if l0 == 0 {
		e = k
		goto a
	}
	if u(c) < u(g) {
		e = k
		goto a
	}
	q = 63
	r = 128
	y = a&q | r
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(y)
	z = i(u(a)>>12) | 224
	*B(p.Add(d, u(l0))) = b(z)
	A = i(u(a)>>6)&q | r
	*B(p.Add(d, v(u(l0))+1)) = b(A)
	return 3
h:
	j = -1
	goto i
j:
	if 1114111 < u(a) {
		goto d
	}
	h = 4
	C = base.B2i32(u(c) < u(h))
	if u(c) < u(h) {
		goto m
	}
	l = h
n:
	if l0 == 0 {
		e = l
		goto a
	}
	if u(c) < u(h) {
		e = l
		goto a
	}
	n = 63
	o = 128
	D = a&n | o
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(D)
	E = i(u(a)>>18) | 240
	*B(p.Add(d, u(l0))) = b(E)
	F = i(u(a)>>6)&n | o
	*B(p.Add(d, v(u(l0))+2)) = b(F)
	G = i(u(a)>>12)&n | o
	*B(p.Add(d, v(u(l0))+1)) = b(G)
	e = 4
	goto a
k:
	k = -1
	goto l
m:
	l = -1
	goto n
}
func Fn2073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, b, A, B, l, n, o, c, C, D, q, r, s, d, E, F i
	var f, G, H, J, g, K, L, N, h, O, j, t, k, w, P, x i
	var Q, R, S, T, y, U, e i
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if A != B {
		c = 0
		goto b
	}
	l = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if n == 0 {
		c = l
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o == 0 {
		c = l
		goto b
	}
	c = base.B2i32(n == o)
b:
	if c == 0 {
		goto g
	}
	if l3 == 0 {
		goto e
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if C != D {
		d = 0
		goto c
	}
	q = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if r == 0 {
		d = q
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if s == 0 {
		d = q
		goto c
	}
	d = base.B2i32(r == s)
c:
	if d != 0 {
		goto e
	}
g:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 531602, 1135, 304468)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 101, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = f
d:
	m.G0 = b + 16
	return e
e:
	if l2|l4 != 0 {
		goto h
	}
	H = Fn2064(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		e = H
		goto d
	}
a:
	return 0
h:
	if l5 != 0 {
		j = l5
		t = 0
		goto f
	}
	g = Fn1419(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g != 0 {
		j = g
		t = g
		goto f
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 531602, 1147, 304468)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 786691, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = h
	goto d
f:
	k = 0
	w = base.B2i32(l3 != k) & base.B2i32(l4 != k)
	P = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	if x == k {
		goto i
	}
	Q = m.T0[x].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, l1, l2, w, b+12, b+8, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = Q
j:
	Fn1420(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = y
	goto d
i:
	S = Fn2085(m, l0, l1, l2, w, b+12, b+8, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
	goto j
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, z, k, A, B, l, C, h, D, c, n, b, E, F, G, H i
	var J, j, K, o, d, L, N, O, q, r, P, Q, R, s, S, T i
	var t, w, x, e, f, g, U, V, W i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Fn1463(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(l0))+80)) = k
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	Fn1363(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, v(u(l0))+84)) = l
	if l4 != 0 {
		c = l4
		n = l
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	h = Fn1416(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		c = h
		n = h
		goto c
	}
	return 0
a:
	return 0
c:
	b = Fn1461(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		t = k
		goto d
	}
	F = Fn1464(m, b, l1, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 522309, 166, 367432)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 524291, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = b
	x = j
f:
	e = w
	f = x
	g = 0
b:
	Fn1363(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn1420(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn1463(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return g
d:
	w = t
	x = 0
	goto f
e:
	o = 0
	d = Fn1365(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		e = b
		f = 0
		g = o
		goto b
	}
	N = Fn1408(m, d, 9391864, b, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		e = b
		f = d
		g = o
		goto b
	}
	*I(p.Add(a, v(u(l0))+84)) = d
	*I(p.Add(a, v(u(l0))+80)) = b
	q = 0
	r = Fn2139(m, l0, l1, l2, l3, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r != 0 {
		e = q
		f = q
		g = r
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+80))
	Fn1463(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	*I(p.Add(a, v(u(l0))+80)) = s
	S = *I(p.Add(a, v(u(l0))+84))
	Fn1363(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+84)) = 0
	t = s
	goto d
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, j, k, c, l, n, o, d, q, r, s, e, t, f, w, x i
	var y, z, g, A, B, C, D, E, h, F i
	if l1 == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if b != 0 {
		goto e
	}
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520617, 116, 27527)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 128, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	if l2 == 32 {
		goto d
	}
	if l2 == 56 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 520617, 122, 27527)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 105, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
d:
	if l3 == 0 {
		goto b
	}
	if u(l2) <= u(l5) {
		goto f
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 520617, 131, 27527)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 106, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	return 1
f:
	f = l0 + 9
	if l2 != 32 {
		goto g
	}
	w = Fn2191(m, l3, b, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 520617, 146, 27527)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 164, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
g:
	B = Fn2244(m, l3, b, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 520617, 160, 27527)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 164, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, aA, aB, ad, c, ae, q, aC, aD, aE, aF, E, F, aG, aH, cb i
	var aI, aJ, aK, af, d, ag, r, aL, aM, aN, aO, G, H, aP, aQ, cc i
	var aR, aS, aT, ah, e, ai, s, aU, aV, aW, aX, J, K, aY, aZ, cd i
	var a0, a1, a2, aj, f, ak, t, a3, a4, a5, a6, L, N, a7, a8, ce i
	var a9, ba, bb, al, g, am, w, bc, bd, be, bf, O, P, bg, bh, cf i
	var bi, bj, bk, an, h, ao, x, bl, bm, bn, bo, Q, R, bp, bq, cg i
	var br, bs, bt, ap, j, aq, y, bu, bv, bw, bx, S, T, by, bz, ch i
	var bA, bB, bC, ar, k, as, z, bD, bE, bF, bG, U, V, bH, bI, ci i
	var bJ, bK, bL, at, l, au, A, bM, bN, bO, bP, W, X, bQ, bR, cj i
	var bS, bT, bU, av, n, aw, C, bV, bW, bX, bY, Y, Z, bZ, b0, ck i
	var b1, b2, b3, ax, o, ay, D, b4, b5, b6, b7, aa, ab, b8, b9, cl i
	var ca, b, cm, az i
	ac = 0
	if l0 == ac {
		az = ac
		goto m
	}
	aA = 879692
	if l1 != 0 {
		goto n
	}
	aI = 0
o:
	if aI != 0 {
		goto p
	}
	b = 65535
a:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = cm | b
	az = 1
m:
	return az
p:
	aJ = 1010958
	if l1 != 0 {
		goto q
	}
	aR = 0
r:
	if aR != 0 {
		goto s
	}
	b = 1
	goto a
n:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aB != 0 {
		goto t
	}
	aG = aA
	aH = 0
u:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	aI = aH - cb
	goto o
t:
	ad = l0 + 1
	c = aA
	ae = l1 + -1
	q = aB
v:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&255 != aC {
		E = c
		F = q
		goto b
	}
	if aC == 0 {
		E = c
		F = q
		goto b
	}
	if ae == 0 {
		E = c
		F = q
		goto b
	}
	aD = 1
	aE = c + aD
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aF != 0 {
		ad = ad + aD
		c = aE
		ae = ae + -1
		q = aF
		goto v
	}
	E = aE
	F = 0
b:
	aG = E
	aH = F & 255
	goto u
s:
	aS = 1010989
	if l1 != 0 {
		goto w
	}
	a0 = 0
x:
	if a0 != 0 {
		goto y
	}
	b = 2
	goto a
q:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aK != 0 {
		goto z
	}
	aP = aJ
	aQ = 0
A:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	aR = aQ - cc
	goto r
z:
	af = l0 + 1
	d = aJ
	ag = l1 + -1
	r = aK
B:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r&255 != aL {
		G = d
		H = r
		goto c
	}
	if aL == 0 {
		G = d
		H = r
		goto c
	}
	if ag == 0 {
		G = d
		H = r
		goto c
	}
	aM = 1
	aN = d + aM
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aO != 0 {
		af = af + aM
		d = aN
		ag = ag + -1
		r = aO
		goto B
	}
	G = aN
	H = 0
c:
	aP = G
	aQ = H & 255
	goto A
y:
	a1 = 890277
	if l1 != 0 {
		goto C
	}
	a9 = 0
D:
	if a9 != 0 {
		goto E
	}
	b = 4
	goto a
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aT != 0 {
		goto F
	}
	aY = aS
	aZ = 0
G:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	a0 = aZ - cd
	goto x
F:
	ah = l0 + 1
	e = aS
	ai = l1 + -1
	s = aT
H:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if s&255 != aU {
		J = e
		K = s
		goto d
	}
	if aU == 0 {
		J = e
		K = s
		goto d
	}
	if ai == 0 {
		J = e
		K = s
		goto d
	}
	aV = 1
	aW = e + aV
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if aX != 0 {
		ah = ah + aV
		e = aW
		ai = ai + -1
		s = aX
		goto H
	}
	J = aW
	K = 0
d:
	aY = J
	aZ = K & 255
	goto G
E:
	ba = 1004420
	if l1 != 0 {
		goto I
	}
	bi = 0
J:
	if bi != 0 {
		goto K
	}
	b = 2048
	goto a
C:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if a2 != 0 {
		goto L
	}
	a7 = a1
	a8 = 0
M:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	a9 = a8 - ce
	goto D
L:
	aj = l0 + 1
	f = a1
	ak = l1 + -1
	t = a2
N:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t&255 != a3 {
		L = f
		N = t
		goto e
	}
	if a3 == 0 {
		L = f
		N = t
		goto e
	}
	if ak == 0 {
		L = f
		N = t
		goto e
	}
	a4 = 1
	a5 = f + a4
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if a6 != 0 {
		aj = aj + a4
		f = a5
		ak = ak + -1
		t = a6
		goto N
	}
	L = a5
	N = 0
e:
	a7 = L
	a8 = N & 255
	goto M
K:
	bj = 963090
	if l1 != 0 {
		goto O
	}
	br = 0
P:
	if br != 0 {
		goto Q
	}
	b = 8
	goto a
I:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bb != 0 {
		goto R
	}
	bg = ba
	bh = 0
S:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	bi = bh - cf
	goto J
R:
	al = l0 + 1
	g = ba
	am = l1 + -1
	w = bb
T:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w&255 != bc {
		O = g
		P = w
		goto f
	}
	if bc == 0 {
		O = g
		P = w
		goto f
	}
	if am == 0 {
		O = g
		P = w
		goto f
	}
	bd = 1
	be = g + bd
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bf != 0 {
		al = al + bd
		g = be
		am = am + -1
		w = bf
		goto T
	}
	O = be
	P = 0
f:
	bg = O
	bh = P & 255
	goto S
Q:
	bs = 796543
	if l1 != 0 {
		goto U
	}
	bA = 0
V:
	if bA != 0 {
		goto W
	}
	b = 64
	goto a
O:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bk != 0 {
		goto X
	}
	bp = bj
	bq = 0
Y:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	br = bq - cg
	goto P
X:
	an = l0 + 1
	h = bj
	ao = l1 + -1
	x = bk
Z:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if x&255 != bl {
		Q = h
		R = x
		goto g
	}
	if bl == 0 {
		Q = h
		R = x
		goto g
	}
	if ao == 0 {
		Q = h
		R = x
		goto g
	}
	bm = 1
	bn = h + bm
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if bo != 0 {
		an = an + bm
		h = bn
		ao = ao + -1
		x = bo
		goto Z
	}
	Q = bn
	R = 0
g:
	bp = Q
	bq = R & 255
	goto Y
W:
	bB = 792327
	if l1 != 0 {
		goto aa
	}
	bJ = 0
ab:
	if bJ != 0 {
		goto ac
	}
	b = 128
	goto a
U:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bt != 0 {
		goto ad
	}
	by = bs
	bz = 0
ae:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	bA = bz - ch
	goto V
ad:
	ap = l0 + 1
	j = bs
	aq = l1 + -1
	y = bt
af:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if y&255 != bu {
		S = j
		T = y
		goto h
	}
	if bu == 0 {
		S = j
		T = y
		goto h
	}
	if aq == 0 {
		S = j
		T = y
		goto h
	}
	bv = 1
	bw = j + bv
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if bx != 0 {
		ap = ap + bv
		j = bw
		aq = aq + -1
		y = bx
		goto af
	}
	S = bw
	T = 0
h:
	by = S
	bz = T & 255
	goto ae
ac:
	bK = 756924
	if l1 != 0 {
		goto ag
	}
	bS = 0
ah:
	if bS != 0 {
		goto ai
	}
	b = 1536
	goto a
aa:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bC != 0 {
		goto aj
	}
	bH = bB
	bI = 0
ak:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	bJ = bI - ci
	goto ab
aj:
	ar = l0 + 1
	k = bB
	as = l1 + -1
	z = bC
al:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z&255 != bD {
		U = k
		V = z
		goto i
	}
	if bD == 0 {
		U = k
		V = z
		goto i
	}
	if as == 0 {
		U = k
		V = z
		goto i
	}
	bE = 1
	bF = k + bE
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if bG != 0 {
		ar = ar + bE
		k = bF
		as = as + -1
		z = bG
		goto al
	}
	U = bF
	V = 0
i:
	bH = U
	bI = V & 255
	goto ak
ai:
	bT = 837785
	if l1 != 0 {
		goto am
	}
	b1 = 0
an:
	if b1 != 0 {
		goto ao
	}
	b = 512
	goto a
ag:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bL != 0 {
		goto ap
	}
	bQ = bK
	bR = 0
aq:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	bS = bR - cj
	goto ah
ap:
	at = l0 + 1
	l = bK
	au = l1 + -1
	A = bL
ar:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A&255 != bM {
		W = l
		X = A
		goto j
	}
	if bM == 0 {
		W = l
		X = A
		goto j
	}
	if au == 0 {
		W = l
		X = A
		goto j
	}
	bN = 1
	bO = l + bN
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if bP != 0 {
		at = at + bN
		l = bO
		au = au + -1
		A = bP
		goto ar
	}
	W = bO
	X = 0
j:
	bQ = W
	bR = X & 255
	goto aq
ao:
	b2 = 1071586
	if l1 != 0 {
		goto as
	}
	ca = 0
at:
	if ca != 0 {
		az = ac
		goto m
	}
	b = 1024
	goto a
am:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bU != 0 {
		goto au
	}
	bZ = bT
	b0 = 0
av:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 1))))
	b1 = b0 - ck
	goto an
au:
	av = l0 + 1
	n = bT
	aw = l1 + -1
	C = bU
aw:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if C&255 != bV {
		Y = n
		Z = C
		goto k
	}
	if bV == 0 {
		Y = n
		Z = C
		goto k
	}
	if aw == 0 {
		Y = n
		Z = C
		goto k
	}
	bW = 1
	bX = n + bW
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if bY != 0 {
		av = av + bW
		n = bX
		aw = aw + -1
		C = bY
		goto aw
	}
	Y = bX
	Z = 0
k:
	bZ = Y
	b0 = Z & 255
	goto av
as:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if b3 != 0 {
		goto ax
	}
	b8 = b2
	b9 = 0
ay:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))))
	ca = b9 - cl
	goto at
ax:
	ax = l0 + 1
	o = b2
	ay = l1 + -1
	D = b3
az:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if D&255 != b4 {
		aa = o
		ab = D
		goto l
	}
	if b4 == 0 {
		aa = o
		ab = D
		goto l
	}
	if ay == 0 {
		aa = o
		ab = D
		goto l
	}
	b5 = 1
	b6 = o + b5
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if b7 != 0 {
		ax = ax + b5
		o = b6
		ay = ay + -1
		D = b7
		goto az
	}
	aa = b6
	ab = 0
l:
	b8 = aa
	b9 = ab & 255
	goto ay
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, c, l, h, d, e, f, g, n, o, q, r, s, t, w i
	var x, j, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P i
	_, _, _ = w, E, O
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	l = *I(p.Add(a, v(u(l0))+96))
	if l&8192 != 0 {
		goto c
	}
	h = l0 + 32
	d = l1
	e = l2
	f = l3
	g = l3 << 3
d:
	if u(f) < 268435456 {
		goto e
	}
	n = Fn2811(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = n
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	Fn4071(m, e, d, -2147483648, c, h, b+8, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+8))
	w = Fn2812(m, l0, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 268435456
	d = d + j
	e = e + j
	f = f + -268435456
	g = g + -2147483648
	goto d
b:
	m.G0 = b + 16
	return 1
c:
	G = Fn2811(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = G
	J = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	Fn4071(m, l2, l1, l3, c, l0+32, b+12, J, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = Fn2812(m, l0, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	if f == 0 {
		goto b
	}
	y = Fn2811(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	Fn4071(m, e, d, g, c, h, b+4, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+4))
	E = Fn2812(m, l0, D)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return 0
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, a8, bU, G, bV, bW, a9, bX, c, as, at, au, av, bY, bZ, ba i
	var b0, b1, bb, b2, bc, H, h, k, l, K, L, aw, N, ax, O, ay i
	var bd, az, aA, r, E, aB, b3, b4, be, b5, b6, b7, aC, b8, bf, b9 i
	var bg, bh, P, Q, R, S, T, bi, U, bj, bk, bl, bm, x, aD, s i
	var aE, ca, cb, cc, cd, ce, aF, aG, aH, aI, cf, bn, bo, V, W, X i
	var Y, Z, bp, aa, bq, br, bs, bt, y, aJ, e, aK, cg, ch, ci, cj i
	var ck, aL, aM, aN, z, aO, cl, cm, cn, co, cp, bu, cq, bv, cr, bw i
	var bx, cs, by, g, d, ab, n, o, q, ac, ad, aP, ae, aQ, af, aR i
	var bz, aS, aT, t, F, aU, ct, cu, bA, cv, cw, cx, aV, cy, bB, cz i
	var bC, bD, ag, ah, ai, aj, ak, bE, al, bF, bG, bH, bI, A, aW, w i
	var aX, cA, cB, cC, cD, cE, aY, aZ, a0, a1, cF, bJ, bK, am, an, ao i
	var ap, aq, bL, ar, bM, bN, bO, bP, C, a2, f, a3, cG, cH, cI, cJ i
	var cK, a4, a5, a6, D, a7, cL, cM, cN, cO, cP, bQ, cQ, bR, cR, bS i
	var bT i
	var cS, cT j
	_ = cs
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1|l2 == 0 {
		goto d
	}
	if l1 == 0 {
		goto g
	}
	a8 = Fn2814(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	G = base.I32_div_s(a8, i(2))
	if 0 < a8 {
		goto k
	}
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 523884, 3240, 27223)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a9 = 0
	Fn2574(m, 6, 130, a9, a9)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return 0
d:
	return 1
g:
	if l2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4))) = b + 248
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = cS
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(l0))+32)) = cT
	goto d
a:
	return 0
k:
	c = G << 3
	if l3 == 0 {
		goto l
	}
	as = l1
	at = l1 + G
	au = G
	av = 0
m:
	if au == 0 {
		goto n
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	ba = 1
	as = as + ba
	at = at + ba
	au = au + -1
	av = bY ^ bZ | av
	goto m
h:
	*I(p.Add(a, v(u(b))+504)) = by
	g = l1 + G
	d = b + 248
	if g == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if c == 128 {
		goto e
	}
	if c == 256 {
		goto e
	}
	if c == 192 {
		goto e
	}
o:
	*I(p.Add(a, v(u(b))+508)) = 793
	*I(p.Add(a, v(u(b))+496)) = b
	goto g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4))) = 0
	cs = Fn2638(m, l1, c, b)
	a = m.M
	by = 794
	goto h
p:
	bc = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4))) = bc
	if l1 == bc {
		goto c
	}
	if b == 0 {
		goto c
	}
	if c == 128 {
		goto f
	}
	if c == 256 {
		goto f
	}
	if c == 192 {
		goto f
	}
q:
	by = 793
	goto h
n:
	if av&255 != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn2573(m, 523884, 3261, 27223)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bb = 0
	Fn2574(m, 6, 192, bb, bb)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	return 0
c:
	goto q
f:
	if c != 128 {
		goto r
	}
	*I(p.Add(a, v(u(b))+240)) = 10
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = 24
	k = 65280
	l = 8
	K = H<<(uint(h)%32) | H&k<<(uint(l)%32) | (i(u(H)>>(uint(l)%32))&k | i(u(H)>>(uint(h)%32)))
	*I(p.Add(a, u(b))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = L<<(uint(h)%32) | L&k<<(uint(l)%32) | (i(u(L)>>(uint(l)%32))&k | i(u(L)>>(uint(h)%32)))
	*I(p.Add(a, v(u(b))+4)) = aw
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ax = N<<(uint(h)%32) | N&k<<(uint(l)%32) | (i(u(N)>>(uint(l)%32))&k | i(u(N)>>(uint(h)%32)))
	*I(p.Add(a, v(u(b))+8)) = ax
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ay = O<<(uint(h)%32) | O&k<<(uint(l)%32) | (i(u(O)>>(uint(l)%32))&k | i(u(O)>>(uint(h)%32)))
	*I(p.Add(a, v(u(b))+12)) = ay
	if c != 128 {
		goto s
	}
	bd = K
	az = 9479440
	aA = -160
t:
	r = b + aA
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+172)), 0, 4)))
	aB = 1020
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>14)&aB)), 9475347, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>6)&aB)), 9476370, 1))))
	be = 16
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E&255<<2)), 9477393, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>22)&aB)), 9478416, 1))))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aC = b3<<24 ^ bd ^ b4<<(uint(be)%32) ^ b5<<8 ^ b6 ^ b7
	*I(p.Add(a, base.MemoryEA(m, v(u(r+176)), 0, 4))) = aC
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(r+164)), 0, 4)))
	bf = b8 ^ aC
	*I(p.Add(a, base.MemoryEA(m, v(u(r+180)), 0, 4))) = bf
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(r+168)), 0, 4)))
	bg = b9 ^ bf
	*I(p.Add(a, base.MemoryEA(m, v(u(r+184)), 0, 4))) = bg
	*I(p.Add(a, base.MemoryEA(m, v(u(r+188)), 0, 4))) = bg ^ E
	bh = aA + be
	if bh != 0 {
		bd = aC
		az = az + 4
		aA = bh
		goto t
	}
u:
	goto c
r:
	if c == 192 {
		*I(p.Add(a, v(u(b))+240)) = 12
		goto i
	}
	*I(p.Add(a, v(u(b))+240)) = 14
	goto i
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Q = 24
	R = 65280
	S = 8
	*I(p.Add(a, v(u(b))+16)) = P<<(uint(Q)%32) | P&R<<(uint(S)%32) | (i(u(P)>>(uint(S)%32))&R | i(u(P)>>(uint(Q)%32)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bi = T<<(uint(Q)%32) | T&R<<(uint(S)%32) | (i(u(T)>>(uint(S)%32))&R | i(u(T)>>(uint(Q)%32)))
	*I(p.Add(a, v(u(b))+20)) = bi
	if c != 192 {
		goto v
	}
	U = -168
	bj = K
	bk = ay
	bl = aw
	bm = ax
	x = bi
	aD = 9479440
w:
	s = b + U
	aE = 1020
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>14)&aE)), 9475347, 1))))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>6)&aE)), 9476370, 1))))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(x&255<<2)), 9477393, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>22)&aE)), 9478416, 1))))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aF = ca<<24 ^ bj ^ cb<<16 ^ cc<<8 ^ cd ^ ce
	*I(p.Add(a, base.MemoryEA(m, v(u(s+192)), 0, 4))) = aF
	aG = bl ^ aF
	*I(p.Add(a, base.MemoryEA(m, v(u(s+196)), 0, 4))) = aG
	aH = bm ^ aG
	*I(p.Add(a, base.MemoryEA(m, v(u(s+200)), 0, 4))) = aH
	aI = bk ^ aH
	*I(p.Add(a, base.MemoryEA(m, v(u(s+204)), 0, 4))) = aI
	if U == 0 {
		goto u
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(s+184)), 0, 4)))
	bn = cf ^ aI
	*I(p.Add(a, base.MemoryEA(m, v(u(s+208)), 0, 4))) = bn
	bo = bn ^ x
	*I(p.Add(a, base.MemoryEA(m, v(u(s+212)), 0, 4))) = bo
	U = U + 24
	bj = aF
	bk = aI
	bl = aG
	bm = aH
	x = bo
	aD = aD + 4
	goto w
v:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	W = 24
	X = 65280
	Y = 8
	*I(p.Add(a, v(u(b))+24)) = V<<(uint(W)%32) | V&X<<(uint(Y)%32) | (i(u(V)>>(uint(Y)%32))&X | i(u(V)>>(uint(W)%32)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	bp = Z<<(uint(W)%32) | Z&X<<(uint(Y)%32) | (i(u(Z)>>(uint(Y)%32))&X | i(u(Z)>>(uint(W)%32)))
	*I(p.Add(a, v(u(b))+28)) = bp
	if c != 256 {
		goto c
	}
	aa = -192
	bq = K
	br = ay
	bs = aw
	bt = ax
	y = bp
	aJ = 9479440
x:
	e = b + aa
	aK = 1020
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>14)&aK)), 9475347, 1))))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>6)&aK)), 9476370, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(y&255<<2)), 9477393, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>22)&aK)), 9478416, 1))))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = cg<<24 ^ bq ^ ch<<16 ^ ci<<8 ^ cj ^ ck
	*I(p.Add(a, base.MemoryEA(m, v(u(e+224)), 0, 4))) = aL
	aM = bs ^ aL
	*I(p.Add(a, base.MemoryEA(m, v(u(e+228)), 0, 4))) = aM
	aN = bt ^ aM
	*I(p.Add(a, base.MemoryEA(m, v(u(e+232)), 0, 4))) = aN
	z = br ^ aN
	*I(p.Add(a, base.MemoryEA(m, v(u(e+236)), 0, 4))) = z
	if aa == 0 {
		goto c
	}
	aO = 1020
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>22)&aO)), 9475347, 1))))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 4)))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>14)&aO)), 9476370, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>6)&aO)), 9477393, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(z&255<<2)), 9478416, 1))))
	bu = cl<<24 ^ cm ^ cn<<16 ^ co<<8 ^ cp
	*I(p.Add(a, base.MemoryEA(m, v(u(e+240)), 0, 4))) = bu
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(e+212)), 0, 4)))
	bv = cq ^ bu
	*I(p.Add(a, base.MemoryEA(m, v(u(e+244)), 0, 4))) = bv
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e+216)), 0, 4)))
	bw = cr ^ bv
	*I(p.Add(a, base.MemoryEA(m, v(u(e+248)), 0, 4))) = bw
	bx = bw ^ y
	*I(p.Add(a, base.MemoryEA(m, v(u(e+252)), 0, 4))) = bx
	aa = aa + 32
	bq = aL
	br = z
	bs = aM
	bt = aN
	y = bx
	aJ = aJ + 4
	goto x
b:
	goto o
e:
	if c != 128 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 10
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	n = 24
	o = 65280
	q = 8
	ac = ab<<(uint(n)%32) | ab&o<<(uint(q)%32) | (i(u(ab)>>(uint(q)%32))&o | i(u(ab)>>(uint(n)%32)))
	*I(p.Add(a, u(d))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aP = ad<<(uint(n)%32) | ad&o<<(uint(q)%32) | (i(u(ad)>>(uint(q)%32))&o | i(u(ad)>>(uint(n)%32)))
	*I(p.Add(a, v(u(d))+4)) = aP
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aQ = ae<<(uint(n)%32) | ae&o<<(uint(q)%32) | (i(u(ae)>>(uint(q)%32))&o | i(u(ae)>>(uint(n)%32)))
	*I(p.Add(a, v(u(d))+8)) = aQ
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aR = af<<(uint(n)%32) | af&o<<(uint(q)%32) | (i(u(af)>>(uint(q)%32))&o | i(u(af)>>(uint(n)%32)))
	*I(p.Add(a, v(u(d))+12)) = aR
	if c != 128 {
		goto z
	}
	bz = ac
	aS = 9479440
	aT = -160
A:
	t = d + aT
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t+172)), 0, 4)))
	aU = 1020
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(F)>>14)&aU)), 9475347, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(F)>>6)&aU)), 9476370, 1))))
	bA = 16
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(F&255<<2)), 9477393, 1))))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(F)>>22)&aU)), 9478416, 1))))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aV = ct<<24 ^ bz ^ cu<<(uint(bA)%32) ^ cv<<8 ^ cw ^ cx
	*I(p.Add(a, base.MemoryEA(m, v(u(t+176)), 0, 4))) = aV
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(t+164)), 0, 4)))
	bB = cy ^ aV
	*I(p.Add(a, base.MemoryEA(m, v(u(t+180)), 0, 4))) = bB
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(t+168)), 0, 4)))
	bC = cz ^ bB
	*I(p.Add(a, base.MemoryEA(m, v(u(t+184)), 0, 4))) = bC
	*I(p.Add(a, base.MemoryEA(m, v(u(t+188)), 0, 4))) = bC ^ F
	bD = aT + bA
	if bD != 0 {
		bz = aV
		aS = aS + 4
		aT = bD
		goto A
	}
B:
	goto b
y:
	if c == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 12
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 14
	goto j
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ah = 24
	ai = 65280
	aj = 8
	*I(p.Add(a, v(u(d))+16)) = ag<<(uint(ah)%32) | ag&ai<<(uint(aj)%32) | (i(u(ag)>>(uint(aj)%32))&ai | i(u(ag)>>(uint(ah)%32)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	bE = ak<<(uint(ah)%32) | ak&ai<<(uint(aj)%32) | (i(u(ak)>>(uint(aj)%32))&ai | i(u(ak)>>(uint(ah)%32)))
	*I(p.Add(a, v(u(d))+20)) = bE
	if c != 192 {
		goto C
	}
	al = -168
	bF = ac
	bG = aR
	bH = aP
	bI = aQ
	A = bE
	aW = 9479440
D:
	w = d + al
	aX = 1020
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>14)&aX)), 9475347, 1))))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>6)&aX)), 9476370, 1))))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(A&255<<2)), 9477393, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>22)&aX)), 9478416, 1))))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aY = cA<<24 ^ bF ^ cB<<16 ^ cC<<8 ^ cD ^ cE
	*I(p.Add(a, base.MemoryEA(m, v(u(w+192)), 0, 4))) = aY
	aZ = bH ^ aY
	*I(p.Add(a, base.MemoryEA(m, v(u(w+196)), 0, 4))) = aZ
	a0 = bI ^ aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(w+200)), 0, 4))) = a0
	a1 = bG ^ a0
	*I(p.Add(a, base.MemoryEA(m, v(u(w+204)), 0, 4))) = a1
	if al == 0 {
		goto B
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(w+184)), 0, 4)))
	bJ = cF ^ a1
	*I(p.Add(a, base.MemoryEA(m, v(u(w+208)), 0, 4))) = bJ
	bK = bJ ^ A
	*I(p.Add(a, base.MemoryEA(m, v(u(w+212)), 0, 4))) = bK
	al = al + 24
	bF = aY
	bG = a1
	bH = aZ
	bI = a0
	A = bK
	aW = aW + 4
	goto D
C:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	an = 24
	ao = 65280
	ap = 8
	*I(p.Add(a, v(u(d))+24)) = am<<(uint(an)%32) | am&ao<<(uint(ap)%32) | (i(u(am)>>(uint(ap)%32))&ao | i(u(am)>>(uint(an)%32)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	bL = aq<<(uint(an)%32) | aq&ao<<(uint(ap)%32) | (i(u(aq)>>(uint(ap)%32))&ao | i(u(aq)>>(uint(an)%32)))
	*I(p.Add(a, v(u(d))+28)) = bL
	if c != 256 {
		goto b
	}
	ar = -192
	bM = ac
	bN = aR
	bO = aP
	bP = aQ
	C = bL
	a2 = 9479440
E:
	f = d + ar
	a3 = 1020
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>14)&a3)), 9475347, 1))))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>6)&a3)), 9476370, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(C&255<<2)), 9477393, 1))))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>22)&a3)), 9478416, 1))))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a4 = cG<<24 ^ bM ^ cH<<16 ^ cI<<8 ^ cJ ^ cK
	*I(p.Add(a, base.MemoryEA(m, v(u(f+224)), 0, 4))) = a4
	a5 = bO ^ a4
	*I(p.Add(a, base.MemoryEA(m, v(u(f+228)), 0, 4))) = a5
	a6 = bP ^ a5
	*I(p.Add(a, base.MemoryEA(m, v(u(f+232)), 0, 4))) = a6
	D = bN ^ a6
	*I(p.Add(a, base.MemoryEA(m, v(u(f+236)), 0, 4))) = D
	if ar == 0 {
		goto b
	}
	a7 = 1020
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>22)&a7)), 9475347, 1))))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(f+208)), 0, 4)))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>14)&a7)), 9476370, 1))))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>6)&a7)), 9477393, 1))))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(D&255<<2)), 9478416, 1))))
	bQ = cL<<24 ^ cM ^ cN<<16 ^ cO<<8 ^ cP
	*I(p.Add(a, base.MemoryEA(m, v(u(f+240)), 0, 4))) = bQ
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(f+212)), 0, 4)))
	bR = cQ ^ bQ
	*I(p.Add(a, base.MemoryEA(m, v(u(f+244)), 0, 4))) = bR
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(f+216)), 0, 4)))
	bS = cR ^ bR
	*I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4))) = bS
	bT = bS ^ C
	*I(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 4))) = bT
	ar = ar + 32
	bM = a4
	bN = D
	bO = a5
	bP = a6
	C = bT
	a2 = a2 + 4
	goto E
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, c, E, F, G, H, q, J, K, r, L, s, N, k i
	var O, t, w, l, h, n, e, f, j, x, y, z, A, B, C, D i
	var P, Q, o i
	if l0 == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
i:
	return base.B2i32(l0|l1 == 0)
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	b = *I(p.Add(a, v(u(l0))+56))
	c = *I(p.Add(a, v(u(l1))+56))
	if b == c {
		e = d
		f = g
		j = b
		goto b
	}
	if b == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	E = Fn2962(m, b, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 531098, 384, 335797)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 6, 101, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return -1
c:
	return o
k:
	o = 1
	goto c
g:
	D = 0
	if y != 0 {
		o = D
		goto c
	}
	if C != 0 {
		o = D
		goto c
	}
	P = Fn3001(m, A, B, z, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
b:
	if f|e == 0 {
		goto k
	}
	x = 0
	y = base.B2i32(f == x)
	z = e
	A = j
	B = f
	C = base.B2i32(e == x)
	goto g
d:
	if b != 0 {
		goto l
	}
	l = d
	h = 0
	n = c
h:
	if h == n {
		e = l
		f = g
		j = h
		goto b
	}
	return -2
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if K == 0 {
		goto d
	}
	if g != 0 {
		goto m
	}
	e = d
	f = 0
	j = c
	goto b
e:
	if c == 0 {
		goto d
	}
	goto f
a:
	return 0
m:
	r = Fn2960(m, l0, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	s = 0
	y = s
	z = d
	A = c
	B = r
	C = base.B2i32(d == s)
	goto g
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if N == 0 {
		l = d
		h = b
		n = c
		goto h
	}
	if d == 0 {
		e = 0
		f = g
		j = b
		goto b
	}
	k = Fn2960(m, l1, b, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto n
	}
	t = c
o:
	if k != 0 {
		goto p
	}
	w = d
q:
	l = w
	h = b
	n = t
	goto h
n:
	t = b
	goto o
p:
	w = k
	goto q
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, x, b, o, e, j, g, f, y, k, z, h, A, B, C, D i
	var E, F, l, G, q, r, s, t, w, n, H, J, K, L, N, c i
	d = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	if l1 == d {
		c = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if o == 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	j = *I(p.Add(a, v(u(l1))+56))
	g = *I(p.Add(a, v(u(l0))+56))
	if g == 0 {
		f = j
		goto g
	}
	if g != j {
		h = g
		goto c
	}
	f = g
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	if y == 0 {
		goto d
	}
	if e != 0 {
		goto d
	}
	k = Fn3004(m, f, o, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		t = k
		w = k
		n = f
		goto e
	}
	c = d
b:
	m.G0 = b + 16
	return c
e:
	H = *I(p.Add(a, v(u(l0))+56))
	if H != 0 {
		goto f
	}
	J = Fn3225(m, l0, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	Fn2988(m, n, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = d
	goto b
c:
	A = Fn2962(m, h, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, v(u(b))+8)) = e
	C = Fn2959(m, l1, l2, 751, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	c = 0
	goto b
d:
	h = f
	goto c
a:
	return 0
i:
	q = *I(p.Add(a, v(u(b))+8))
	if e != 0 {
		goto j
	}
	r = q
k:
	if e != 0 {
		goto l
	}
	s = q
m:
	t = s
	w = r
	n = h
	goto e
h:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 531098, 487, 23346)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 101, l, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = l
	goto b
j:
	r = 0
	goto k
l:
	s = e
	goto m
f:
	*I(p.Add(a, v(u(l0))+60)) = t
	Fn2957(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, D, c, l, n, E, o, q, F, r, s, t, w, x, G, y i
	var e, z, H, K, L, f, h, A, N, O, P, Q, C, R, S, d i
	var g j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = k - D
	if c != 0 {
		goto d
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if n&1 != 0 {
		d = l
		goto b
	}
	if n&2 == 0 {
		goto d
	}
	if l2 == 0 {
		d = l
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l1))+8))
	q = E - o
	F = *I(p.Add(a, v(u(l1))+4))
	if q != F {
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+12)) = k - o
e:
	*J(p.Add(a, v(u(l1))+4)) = 0
d:
	r = *I(p.Add(a, v(u(l1))+8))
	if r == 0 {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+4))
	if s != 0 {
		x = s
		goto g
	}
	t = *I(p.Add(a, u(l0)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if w == 0 {
		goto a
	}
	x = w
g:
	G = *I(p.Add(a, v(u(l1))+4))
	y = x + G
	if y != 0 {
		goto h
	}
	z = 1
i:
	if z != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	C = 1
	if l2 == 0 {
		d = C
		goto b
	}
	R = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = R
	Fn3734(m, l1, 523054, 314)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	d = C
	goto b
f:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if H&1 == 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	if K == 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if L&2 != 0 {
		goto a
	}
j:
	f = 1
	h = c
k:
	if u(h) < 256 {
		goto l
	}
	f = f + 1
	h = i(u(h) >> 8)
	goto k
h:
	g = base.I64_extend_i32_u(c)
	e = r
m:
	if e != 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(y+-1+e)), 0, 1))) = b(g)
		g = j(v(g) >> 8)
		e = e + -1
		goto m
	}
	z = base.B2i32(g == 0)
	goto i
l:
	A = 0
	N = Fn3788(m, l0, base.I64_extend_i32_u(c), f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		d = A
		goto b
	}
	if u(c) < 128 {
		goto a
	}
	P = Fn3788(m, l0, base.I64_extend_i32_u(f|128), 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		d = A
		goto b
	}
	goto a
c:
	return 0
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, o, D, q, r, s, E, F, G, H, K, L, N, t, e i
	var f, g, h, O, P, Q, k, w, x, l, d, y, z, R, S, T i
	var U, n i
	var A, V, W, X, Y j
	C = m.G0
	c = C - 80
	m.G0 = c
	o = -1
	if u(l2+-16) < 4294967281 {
		n = o
		goto a
	}
	if u(l3+-17) < 4294967280 {
		n = o
		goto a
	}
	base.MemoryFill(m, l0+72, i(0), i(80))
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = A
	D = l3 << 4
	*B(p.Add(a, u(c))) = b(D)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	q = c - l2
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, q+16, l1, l2)
b:
	r = 1
	s = q + 15
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	F = E | r
	*B(p.Add(a, u(s))) = b(F)
	V = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = V
	W = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+48)) = W
	G = i(*B(p.Add(a, v(u(c))+63)))
	H = G & 192
	*B(p.Add(a, v(u(c))+63)) = b(H)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, u(l0)))
	m.T0[L].(func(*base.Module, i, i, i))(m, c+48, c+64, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(c))+24)) = X
	Y = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+16)) = Y
	t = c + 64
	e = t
	f = t | 1
	g = 8
	h = c + 32
d:
	if g == 0 {
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	Q = O ^ P
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Q)
	k = 1
	e = e + k
	f = f + k
	g = g + -1
	h = h + k
	goto d
a:
	m.G0 = c + 80
	return n
c:
	return 0
e:
	w = i(*B(p.Add(a, v(u(c))+15)))
	x = c + 16 | i(u(w&56)>>3)
	l = w & 7
	d = 15
	y = 0
f:
	if !(d < 0) {
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+d)), 0, 1))))
		R = i(j(z<<(uint(l)%32)) | j(y))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+120+d)), 0, 1))) = b(R)
		d = d + -1
		y = i(u(z) >> (uint(8-l) % 32))
		goto f
	}
g:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 135, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	U = S | i(u(T)>>(uint(8-l)%32))
	*B(p.Add(a, v(u(l0))+135)) = b(U)
	n = r
	goto a
	goto g
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, c, l, n, f, g, o, q, r, s, t, h, w, x, y i
	var z, j, A, B, C, d, D, E, F, G, H, J, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l0 != 0 {
		goto e
	}
	c = 0
f:
	switch l1 + -111 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if l1 == 148 {
		goto i
	}
	if l1 == 12 {
		goto j
	}
	if l1 == 101 {
		goto k
	}
	if l1 == 120 {
		goto l
	}
	if l1 != 1 {
		goto m
	}
	l = *I(p.Add(a, v(u(l0))+20))
	if l == 0 {
		goto b
	}
	if b != 0 {
		goto n
	}
	f = 0
o:
	g = Fn2614(m, b, f, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g < 1 {
		e = g
		goto c
	}
	q = Fn1277(m, c, 1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = k
	goto f
b:
	return 0
c:
	return e
m:
	H = Fn1277(m, c, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = H
	goto c
d:
	*I(p.Add(a, v(u(l0))+20)) = 1
	return 1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	goto d
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	F = Fn2621(m, E, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	goto d
g:
	d = Fn2614(m, b, l3, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = 1
	return d
k:
	x = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = x & -16
	y = Fn1277(m, c, 101, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = A
	B = *I(p.Add(a, v(u(l0))+28))
	C = *I(p.Add(a, v(u(j))+28))
	*I(p.Add(a, v(u(l0))+28)) = B | C&15
	return y
i:
	w = *I(p.Add(a, v(u(l0))+20))
	if w == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+40)) = l3
	return 1
h:
	s = *I(p.Add(a, v(u(l0))+20))
	if s == 0 {
		goto b
	}
	if b != 0 {
		goto p
	}
	h = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
	return 1
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = n
	goto o
a:
	return 0
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = t
	goto q
}
func Fn4810(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, b, k, w, x, e, h, y, z, j, l, n, A, B, C i
	var D, E, F, G, H, J, K, L, N, O, c, o, P, q, Q, d i
	var R, r, s, S, f i
	g = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 1
	k = l0 + 40
d:
	w = Fn4811(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = g
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 0 {
		goto i
	}
	h = 0
	if e == h {
		j = h
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y == 0 {
		j = h
		goto e
	}
	z = Fn4787(m, e, 0)
	a = m.M
	j = z
e:
	c = j
f:
	o = *I(p.Add(a, v(u(l0))+12))
	if o == 0 {
		d = c
		goto g
	}
	if c == 0 {
		d = c
		goto g
	}
	P = *I(p.Add(a, v(u(l0))+16))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, c, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	d = q
g:
	Fn3885(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+20))
	if r == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(s) < 2 {
		goto c
	}
	if r == s {
		goto c
	}
	Fn4807(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
b:
	m.G0 = b + 16
	return f
j:
	f = d
	goto b
a:
	return 0
i:
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		goto h
	}
	n = 0
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = n
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i, i, i) i)(m, A, 1369, b+8, 720, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+32)) = 1
	f = g
	goto b
h:
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, G, H, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto f
k:
	E = *I(p.Add(a, v(u(l0))+4))
	if E == 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(b))+8))
	c = F
	goto f
c:
	goto j
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, x, h, y, z, c, k, A, l, d, f i
	var B, C, D, e, E, g, F, G, H, K, L, N, O, n i
	var o j
	_, _, _, _ = w, y, G, N
	q = m.G0
	b = q - 64
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = Fn1017(m, b+56, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if 18446744069414584320 < v(o+-2147483647) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l3
	w = Fn1302(m, l2, 1017693, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	c = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k != 0 {
		goto g
	}
	l = -1
h:
	if c < l {
		goto i
	}
	n = 1
j:
	m.G0 = b + 64
	return n
d:
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	h = base.I32_wrap_i64(o)
	*I(p.Add(a, v(u(b))+44)) = h
	*I(p.Add(a, v(u(b))+40)) = h + 1
	y = Fn1302(m, l2, 1446408, b+32)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto e
	}
a:
	return 0
i:
	d = 0
	f = *I(p.Add(a, v(u(l1))+4))
	if f == d {
		e = d
		goto b
	}
	if c < 0 {
		e = d
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if B <= c {
		e = 0
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c<<2)), 0, 4)))
	e = D
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn5298(m, d, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		n = d
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = l3
	G = Fn1302(m, l2, 1539707, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn3734(m, g, 523031, 84)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	N = Fn5112(m, l2, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = c + 1
	goto f
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = A
	goto h
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, j, F, G, H, k, g, q, l, J, K, L, r, N, O i
	var s, P, t, w, b, Q, x, y, R, n, S, T, U, d, V, W i
	var z, X, A, Y, B, Z, C, f, e, aa, D, o, h i
	E = m.G0
	c = E - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	if l3&196608 == 0 {
		goto e
	}
	if l1 != 0 {
		g = l1
		q = 0
		goto h
	}
	j = 0
	if l2 == j {
		k = j
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if F <= j {
		k = 0
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+0)), 0, 4)))
	k = H
f:
	g = k
	q = 1
h:
	l = Fn5349(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l2 != 0 {
		goto i
	}
	K = Fn5353(m, l, -1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
c:
	m.G0 = c + 16
	return h
e:
	h = 0
	goto c
a:
	return 0
i:
	r = 0
	N = Fn5415(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 2 {
		C = r
		goto g
	}
	s = Fn5353(m, l, -1, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != 0 {
		f = r
		e = s
		goto b
	}
	t = g
	w = l
	b = q
j:
	if l2 != 0 {
		goto k
	}
	x = -1
l:
	y = Fn5663(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x <= b {
		goto m
	}
	n = 0
	if l2 == n {
		d = n
		goto d
	}
	if b < 0 {
		d = n
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if S <= b {
		d = 0
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+b<<2)), 0, 4)))
	d = U
d:
	V = Fn5415(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 2 {
		C = b
		goto g
	}
	z = Fn5349(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = Fn5353(m, z, y, c+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A != 0 {
		f = b
		e = A
		goto b
	}
	t = d
	w = z
	b = b + 1
	goto j
b:
	aa = *I(p.Add(a, v(u(c))+12))
	if l3 == aa {
		goto n
	}
	D = 61
o:
	if e == 60 {
		goto p
	}
	o = e
q:
	if l0 == 0 {
		h = o
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f - base.B2i32(u(e+-59) < 2)&base.B2i32(f != 0)
	h = o
	goto c
g:
	f = C
	e = 56
	goto b
m:
	B = Fn5353(m, w, y, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	f = b
	e = B
	goto b
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = Q
	goto l
n:
	D = 60
	goto o
p:
	o = D
	goto q
}
func Fn5552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, E, e, z, c, o, q, F, G, H, j, J, r, s, t, K i
	var L, N, k, O, w, P, Q, R, l, S, f, g, n, T, U, V i
	var W, X, A, Y, Z, B, aa, C, d, x, ab, ac, ad, h, ae, D i
	var y i
	if l0 == 0 {
		goto h
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto i
	}
	e = -1
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 1
	if l2 < e {
		goto k
	}
	z = e
l:
	if l2 < 0 {
		goto m
	}
	c = z
n:
	if l3 != -1 {
		goto o
	}
	if c == 0 {
		f = 1
		g = 0
		goto b
	}
	o = c + -1
	q = 0
	if b == q {
		j = q
		goto c
	}
	if o < 0 {
		j = q
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F <= o {
		j = 0
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+o<<2)), 0, 4)))
	j = H
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = 0
	g = J
b:
	n = Fn5599(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if n == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = g
	U = Fn4785(m, b, n, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 529647, 228, 13757)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 11, 524303, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
p:
	Fn5598(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	y = 0
g:
	return y
q:
	B = 1
	if f == 0 {
		y = B
		goto g
	}
	if b != 0 {
		goto r
	}
	C = -1
s:
	d = c + 1
t:
	if C <= d {
		y = B
		goto g
	}
	x = 0
	if b == x {
		h = x
		goto d
	}
	if d < 0 {
		h = x
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ab <= d {
		h = 0
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+d<<2)), 0, 4)))
	h = ad
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = 1
	*I(p.Add(a, v(u(h))+8)) = ae + D
	d = d + D
	goto t
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = E
	goto j
k:
	z = l2
	goto l
m:
	c = e
	goto n
o:
	r = base.B2i32(l3 == 0)
	if c < e {
		goto u
	}
	if c != 0 {
		goto v
	}
	f = r
	g = 0
	goto b
u:
	w = 0
	if b == w {
		l = w
		goto e
	}
	if c < 0 {
		l = w
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if P <= c {
		l = 0
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+c<<2)), 0, 4)))
	l = R
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	f = r
	g = S
	goto b
v:
	s = c + -1
	t = 0
	if b == t {
		k = t
		goto f
	}
	if s < 0 {
		k = t
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if K <= s {
		k = 0
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+s<<2)), 0, 4)))
	k = N
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	f = r
	g = O + 1
	goto b
a:
	return 0
r:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = aa
	goto s
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, t, w, c, e, b, k, x, l, y, z, n, o, A, C i
	var q, D, E, F, r, G, H, I, j, J, f, g, K, s i
	h = 0
	d = Fn5412(m, l1, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		s = h
		goto f
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if w != 0 {
		goto g
	}
	f = 1
	g = 511
b:
	Fn3734(m, d, 529626, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = f
f:
	return s
a:
	return 0
g:
	c = d + 1
h:
	e = 0
i:
	b = c + e
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if k != 47 {
		n = k
		goto j
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if base.B2i32(u(x+-65) < 26) == 0 {
		goto c
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if l == 61 {
		goto d
	}
	if base.B2i32(u(l+-65) < 26) == 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	if y == 61 {
		goto d
	}
c:
	z = i(*B(p.Add(a, u(b))))
	n = z
j:
	if n&255 != 0 {
		goto k
	}
d:
	o = c - c + e
	A = Fn1274(m, l0, c, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o-A != 0 {
		goto e
	}
	q = 533
	D = i(*B(p.Add(a, u(b))))
	if D != 0 {
		goto l
	}
	f = 1
	g = q
	goto b
m:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 529626, 536, 75954)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, 524295, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = j
	g = 537
	goto b
e:
	goto m
k:
	e = e + 1
	goto i
l:
	E = Fn1274(m, l0, 1553880, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 2 {
		goto e
	}
	r = 1
	G = i(*B(p.Add(a, u(b))))
	if G != 0 {
		c = b + r
		goto h
	}
	f = r
	g = q
	goto b
}
func Fn7014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, h, w, x, y, k, z, c, A, B, d, l, C, n, o i
	var e, q, D, r, E, g, F, G, H, K, f i
	var L, N, s, O, P j
	t = m.G0
	b = t - 96
	m.G0 = b
	h = Fn2934(m, l2, l0, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 526481, 401, 376507)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 524557, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = k
b:
	m.G0 = b + 96
	return f
c:
	c = Fn2926(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2939(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == 0 {
		f = c
		goto b
	}
	if c == 0 {
		f = c
		goto b
	}
	d = b + 32
	l = 0
	if l1 == l {
		n = l
		goto d
	}
	C = Fn9478(m, l1)
	a = m.M
	n = C
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = n
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = 66308
	o = b + 52
	if l3 == 0 {
		g = o
		goto e
	}
	e = b + 12
	q = 0
	if l3 == q {
		r = q
		goto f
	}
	D = Fn9478(m, l3)
	a = m.M
	r = D
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = r
	*I(p.Add(a, v(u(e))+8)) = l3
	*I(p.Add(a, v(u(e))+4)) = 4
	*I(p.Add(a, u(e))) = 155499
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = E
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = N
	g = b + 72
e:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = s
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = F
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = P
	G = Fn2933(m, c, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		f = c
		goto b
	}
	Fn2927(m, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		f = 0
		goto b
	}
a:
	return 0
}
func Fn8385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640064
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640064), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640064, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640064, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640072
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640072), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640072, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640072, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640416
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640416, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640408
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640408, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640424
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640424), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640424, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640424, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640432
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640432), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640432, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640432, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640440
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640440), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640440, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640440, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640456
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640456), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640456, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640456, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640448
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640448), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640448, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640448, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640464
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640464), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640464, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640464, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640472
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640472), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640472, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640472, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640480
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640480), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640480, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640480, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640080
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640080), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640080, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640080, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640088
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640088), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640088, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640088, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640096
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640096), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640096, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640096, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640104
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640104), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640104, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640104, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640144
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640144), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640144, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640144, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640152
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640152), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640152, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640152, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640160
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640160), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640160, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640160, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640168
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640168), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640168, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640168, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640176
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640176), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640176, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640176, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640184
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640184), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640184, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640184, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640192
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640192), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640192, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640192, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640200
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640200), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640200, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640200, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640112
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640112), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640112, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640112, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640120
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640120), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640120, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640120, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640128
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640128), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640128, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640128, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640136
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640136), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640136, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640136, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640208
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640208), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640208, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640208, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, h, k, t, d, e, w, x, y i
	var z, A, B, C, f, g, D, E, F, G, H i
	var J j
	_, _ = r, s
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 17640216
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640216), 4)))))
	if o == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640216, b+8, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = 4
	c = *I(p.Add(a, base.MemoryEA(m, 4, 17640216, 4)))
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(1))))
	h = l0 + 8
	k = c + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	e = (t - d) >> 2
	if u(k) < u(e) {
		f = d
		goto b
	}
	if u(c) <= u(e) {
		goto f
	}
	Fn8416(m, h, c-e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = C
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+k<<2)), 0, 4)))
	if g == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+k<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
f:
	if u(e) <= u(c) {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + c<<2
	f = d
	goto b
g:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(i(-1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn8852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, F, k, e, l, n, o, f, g, G, H, q, r, J, K i
	var s, L, N, O, d, P, t, w, x, y, z, A, h, j, Q, R i
	var C, D, S, T i
	E = m.G0
	c = E - 16
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if F != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(e+1) <= u(l) {
		q = k
		r = e
		goto d
	}
	n = l << 1
	o = e + 993
	if u(o) < u(n) {
		goto e
	}
	f = o
f:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, k, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+4))
	q = g
	r = H
d:
	J = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 1))) = b(J)
	K = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = K + 1
c:
	s = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, c+8, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto g
	}
	P = *I(p.Add(a, v(u(c))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = w + d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(x) <= u(y) {
		C = t
		D = w
		goto h
	}
	z = y << 1
	A = x + 992
	if u(A) < u(z) {
		goto i
	}
	h = A
j:
	*I(p.Add(a, v(u(l1))+8)) = h
	j = Fn9061(m, t, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l1))+4))
	C = j
	D = R
h:
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, C+D, P, d)
k:
	S = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = S + d
g:
	m.G0 = c + 16
	return
b:
	Fn9185(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = n
	goto f
a:
	return
i:
	h = z
	goto j
}
func Fn9350(m *base.Module) {
	a := m.M
	var j, b, l, n, c, o, q, r, d, e, s, t, f, w, x, y i
	var z, g, A, h, C, D, E, F i
	j = m.G0
	b = j - 32
	m.G0 = b
	l = Fn9169(m, b+8)
	a = m.M
	if l != 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = Fn9060(m, n, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	q = Fn9168(m, c)
	a = m.M
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(b))+8))
	if r == 0 {
		goto b
	}
	d = c
	e = 0
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	switch t {
	case 0:
		f = 0
		goto c
	case 1:
		goto h
	default:
	}
i:
	Fn9058(m, c)
	a = m.M
	Fn9074(m, 71)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9058(m, c)
	a = m.M
	Fn9074(m, 71)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9074(m, 71)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9074(m, 70)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	Fn9058(m, c)
	a = m.M
	h = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(17687992), 4))), base.Ui32(h), base.Ui32(i(1))))
	if C != 0 {
		goto j
	}
	Fn9154(m, 313766)
	a = m.M
j:
	m.G0 = b + 32
	return
k:
	g = e + 1
	A = *I(p.Add(a, v(u(b))+8))
	if u(g) < u(A) {
		d = d + 2
		e = g
		goto g
	}
	goto b
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 268435456
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = f
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17689316, 4)))
	if w != 0 {
		goto l
	}
	*I(p.Add(a, k[0])) = 4180
l:
	x = Fn9345(m, s, b+12, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if -1 < x {
		goto k
	}
	goto i
h:
	f = 4181
	goto c
}
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ar u
	a := m.M
	var as, b, h, at, D, au, q, av, r, aw, s, t, E, F, ax, ay i
	var az, aA, w, G, k, K, aB, L, N, O, g, P, aC, Q, aD, R i
	var x, S, T, aE, aF, l, V, y, aG, d, W, aH, aI, aJ, X, aK i
	var Y, aL, aM, aN, Z, aO, aP, aa, aQ, aR, aS, ab, n, aT, e, ac i
	var aU, aV, aW, ad, aX, ae, aY, o, aZ, af, a0, ag, a1, ah, a2, a3 i
	var a4, ai, c, f, a5, aj, ak, al, a6, am, a7, a8, a9, ba, bb, bc i
	var z, A, bd, be, bf, bg, bh, bi, bj, C i
	var an, ao, ap, aq, bk j
	_, _, _, _, _, _, _, _, _ = at, aE, aI, aM, aR, bb, bf, bg, bi
	as = m.G0
	b = as - 32
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	at = base.B2i32(h == 114)
	if h == 114 {
		goto h
	}
	D = 268435456
i:
	au = Fn9469(m, l1, 43)
	a = m.M
	if au != 0 {
		goto j
	}
	q = D
k:
	av = Fn9469(m, l1, 120)
	a = m.M
	if av != 0 {
		goto l
	}
	r = q
m:
	aw = Fn9469(m, l1, 101)
	a = m.M
	if aw != 0 {
		goto n
	}
	s = r
o:
	if h == 114 {
		goto p
	}
	t = s | 4096
q:
	if h == 119 {
		goto r
	}
	E = t
s:
	F = E | base.B2i32(h == 97)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	if 0 <= ax {
		goto t
	}
	T = 1
u:
	aE = Fn9376(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if l0 != 0 {
		goto v
	}
	if F&1073741824 == 0 {
		goto w
	}
	l = *I(p.Add(a, v(u(l2))+56))
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = V
	y = b + 16
	aG = m.G0
	d = aG - 32
	m.G0 = d
	switch V {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4, 5:
		goto B
	default:
	}
	aS = m.G1
	ab = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+ab)), 0, 4))) = ab
a:
	m.G0 = d + 32
w:
	n = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = F & -1073762305
	aT = m.G0
	e = aT - 32
	m.G0 = e
	switch i(3) {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4, 5:
		goto G
	default:
	}
	a4 = m.G1
	ai = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(a4+ai)), 0, 4))) = ai
	c = -1
b:
	m.G0 = e + 32
	if 0 <= c {
		goto d
	}
e:
	bi = Fn9373(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	C = 0
f:
	m.G0 = b + 32
	return C
h:
	D = 67108864
	goto i
j:
	q = 335544320
	goto k
l:
	r = q | 16384
	goto m
n:
	s = r | 1073741824
	goto o
p:
	t = s
	goto q
r:
	E = t | 32768
	goto s
t:
	ay = *I(p.Add(a, v(u(l2))+72))
	az = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+376)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	if ay&-1073741825 != w {
		goto H
	}
	S = 0
I:
	T = base.B2i32(S == 0)
	goto u
H:
	G = 1
	k = l2 + 72
	K = 0
	aB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(K), base.Ui32(w)))
	if aB == K {
		x = G
		goto g
	}
	L = 0
	N = w | 1073741824
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(L), base.Ui32(N)))
	if O == L {
		x = G
		goto g
	}
	g = O
J:
	if g&1073741824 == 0 {
		goto K
	}
	Q = g
L:
	Fn9503(m, k, 0, Q, 1)
	a = m.M
M:
	aD = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(aD), base.Ui32(N)))
	if R != 0 {
		g = R
		goto J
	}
	x = 1
g:
	S = x
	goto I
K:
	P = g | 1073741824
	aC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(g), base.Ui32(P)))
	if aC != g {
		goto M
	}
	Q = P
	goto L
c:
	return 0
N:
	bg = Fn9373(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	goto e
d:
	if T != 0 {
		C = l2
		goto f
	}
	z = l2 + 72
O:
	ar++
	if ar&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bd = 0
	be = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(A), base.Ui32(bd)))
	if A != be {
		goto O
	}
	if A&1073741824 == 0 {
		goto P
	}
	bf = Fn9368(m, z, 1)
	a = m.M
P:
	C = l2
	goto f
v:
	f = Fn9385(m, l0, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	if f == 0 {
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	ak = *I(p.Add(a, v(u(l2))+56))
	if aj == ak {
		goto Q
	}
	al = Fn9130(m, aj, ak)
	a = m.M
	if al != 0 {
		goto R
	}
	am = 0
S:
	if am < 0 {
		goto N
	}
Q:
	*I(p.Add(a, v(u(f))+56)) = -1
	a7 = *I(p.Add(a, v(u(f))+28))
	*I(p.Add(a, v(u(l2))+28)) = a7
	bk = *J(p.Add(a, v(u(f))+32))
	*J(p.Add(a, v(u(l2))+32)) = bk
	a8 = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(l2))+12)) = a8
	a9 = *I(p.Add(a, u(l2)))
	ba = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l2))) = a9&1 | ba
	bb = Fn9373(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	goto d
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = b + 20
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = Fn9149(m, l, aP, 0, d+4)
	a = m.M
	if aa == 0 {
		goto T
	}
	aQ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+28)), 0, 4))) = aa
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = b + 20
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Z = Fn9121(m, l, aN&4095)
	a = m.M
	if Z != 0 {
		goto U
	}
	goto a
z:
	Y = Fn9120(m, l, d+8)
	a = m.M
	if Y == 0 {
		goto V
	}
	aL = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+28)), 0, 4))) = Y
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = b + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	X = Fn9163(m, l, aJ&1)
	a = m.M
	if X != 0 {
		goto W
	}
	goto a
x:
	W = Fn9162(m, l, d+8)
	a = m.M
	if W != 0 {
		aH = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aH+28)), 0, 4))) = W
		goto a
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))))
	goto a
W:
	aK = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aK+28)), 0, 4))) = X
	goto a
V:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	ao = an & 64
	aM = i(*H(p.Add(a, v(u(d))+10)))
	if an&16386 == 0 {
		goto X
	}
	if ao == 0 {
		goto a
	}
	goto a
X:
	if ao == 0 {
		goto a
	}
	goto a
U:
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+28)), 0, 4))) = Z
	goto a
T:
	aR = *I(p.Add(a, v(u(d))+4))
	goto a
G:
	ag = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = b + ag
	a1 = *I(p.Add(a, u(b)))
	ah = Fn9149(m, n, a1, 0, e+ag)
	a = m.M
	if ah == 0 {
		goto Y
	}
	a2 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+28)), 0, 4))) = ah
	c = -1
	goto b
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = b + 4
	aZ = *I(p.Add(a, u(b)))
	af = Fn9121(m, n, aZ&4095)
	a = m.M
	if af != 0 {
		goto Z
	}
	c = 0
	goto b
E:
	ae = Fn9120(m, n, e+8)
	a = m.M
	if ae == 0 {
		goto aa
	}
	aY = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aY+28)), 0, 4))) = ae
	c = -1
	goto b
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = b + 4
	aW = *I(p.Add(a, u(b)))
	ad = Fn9163(m, n, aW&1)
	a = m.M
	if ad != 0 {
		goto ab
	}
	c = 0
	goto b
C:
	ac = Fn9162(m, n, e+8)
	a = m.M
	if ac != 0 {
		aU = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aU+28)), 0, 4))) = ac
		c = -1
		goto b
	}
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))))
	c = aV & 1
	goto b
ab:
	aX = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aX+28)), 0, 4))) = ad
	c = -1
	goto b
aa:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aq = ap & 64
	o = i(*H(p.Add(a, v(u(e))+10)))
	if ap&16386 == 0 {
		goto ac
	}
	if aq == 0 {
		goto ad
	}
	c = o | 335544320
	goto b
ac:
	if aq == 0 {
		goto ae
	}
	c = o | 268435456
	goto b
ad:
	c = o | 67108864
	goto b
ae:
	c = o | 134217728
	goto b
Z:
	a0 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a0+28)), 0, 4))) = af
	c = -1
	goto b
Y:
	a3 = *I(p.Add(a, v(u(e))+4))
	c = a3
	goto b
R:
	a6 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a6+28)), 0, 4))) = al
	am = -1
	goto S
}
func Fn9536(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+l0<<2)), 0, 4)))
	return e
}
func Fn9780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, o, d, k, f, q, r, s, t, l, g, b, w, x, y, n i
	var z, A, B, C, D, E, F, G, H, J, K, h, L, N, O, P i
	var c i
	var Q j
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == e {
		c = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA32(m, u(l4), 12, 16)))
	f = l2 - l1
	if f < 1 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(q), 48, 52)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, l1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != f {
		c = e
		goto a
	}
c:
	l = l3 - l1
	if k <= l {
		goto d
	}
	g = k - l
	b = Fn9781(m, d+4, g, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if y < 0 {
		goto e
	}
	n = b
f:
	z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA32(m, u(z), 48, 52)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, l0, n, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	H = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < H {
		goto h
	}
	J = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
h:
	if B != g {
		c = 0
		goto a
	}
d:
	h = l3 - l2
	if h < 1 {
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA32(m, u(L), 48, 52)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l0, l2, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != h {
		c = 0
		goto a
	}
i:
	*I(p.Add(a, v(u(l4))+12)) = 0
	c = l0
a:
	m.G0 = d + 16
	return c
b:
	return 0
g:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
e:
	n = x
	goto f
}
func Fn9826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var f, r, c, s, d, g, t, w, x, h, y, z, k, A, l, C i
	var D, E, F, G, n, H, K, o, L i
	var N, q, O, P, e j
	f = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if 19 < u(g) {
		goto c
	}
	if i(1)<<(uint(g)%32)&941184 == 0 {
		goto c
	}
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 136, 4)))
	N = m.T0[w].(func(*base.Module, i) j)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(h)
	if h != 0 {
		goto d
	}
	q = N
e:
	e = q
b:
	K = i(*B(p.Add(a, v(u(c))+28)))
	if K != 1 {
		goto f
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	L = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, L)
	a = m.M
f:
	m.G0 = c + 32
	return e
a:
	F = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if G != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	H = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, H)
	a = m.M
g:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
c:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	k = m.T0[z].(func(*base.Module, i, i) i)(m, d, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(l)
	if l == 0 {
		goto h
	}
	e = -1
	goto b
d:
	q = -1
	goto e
h:
	if k == 0 {
		e = 0
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 98, 1))))
	D = *I(p.Add(a, v(u(l3))+56))
	O = Fn9851(m, l0, k, base.B2i32(C != 10), D, c+11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = O
	goto b
}
func Fn9857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, w, x, y, z, A, C, D, E, F, G, j, k i
	var c, H, J, K, L, N, O, P, Q, R, S, e, T, f, l, U i
	var V, W, X, n, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, h i
	var o, ai, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 3 {
		goto c
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 552, 4)))
	m.T0[x].(func(*base.Module, i))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 552, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 532, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	d = 0
b:
	return d & 1
c:
	n = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if Y != 1 {
		g = n
		goto e
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 244, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
e:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 105, 1))))
	if ad != 1 {
		h = n
		goto f
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 244, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = ag
f:
	o = g | h
	ai = g ^ h ^ o
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ai)
	d = o
	goto b
a:
	return 0
d:
	j = 0
	k = j
	c = j
g:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 536, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 536, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9857(m, K, P, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		f = k
		goto h
	}
	e = 1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if T != e {
		d = e
		goto b
	}
	f = e
h:
	l = c + 1
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 532, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u(l) < u(W) {
		k = f
		c = l
		goto g
	}
	d = f
	goto b
}
func Fn11101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, r, s, t, w, x, c, y, z, l, A, g, n, C, j i
	var D, E, F, o, G, J, q, d, f, K, L, N, O, P i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch k + -1 {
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
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if z != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(l0))+172)) = l
	*B(p.Add(a, v(u(l0))+176)) = b(l)
	A = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, A)
	a = m.M
h:
	g = 0
	*B(p.Add(a, v(u(l0))+176)) = b(g)
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+164)) = g
	n = 9767320
	*I(p.Add(a, v(u(l0))+160)) = n
	*I(p.Add(a, v(u(l0))+168)) = y
	q = n
	d = g
i:
	f = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+156))
	switch K + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
a:
	O = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+P)), 0, 4))) = q
	return 0
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 4)))
	j = Fn52157(m, l1, C, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto o
	}
	if j != 0 {
		goto p
	}
	return 1
b:
	if c != 0 {
		goto n
	}
	goto g
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = x
	goto b
e:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	c = t | w<<16
	goto b
d:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	c = s
	goto b
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	c = r
	goto b
p:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if F != 1 {
		goto q
	}
	o = 0
	*I(p.Add(a, v(u(l0))+172)) = o
	*B(p.Add(a, v(u(l0))+176)) = b(o)
	G = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, G)
	a = m.M
q:
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+160)) = j
	J = 0
	*B(p.Add(a, v(u(l0))+176)) = b(J)
	*I(p.Add(a, v(u(l0))+164)) = c
	*I(p.Add(a, v(u(l0))+168)) = E
	q = j
	d = c
	goto i
o:
	return 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	goto a
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	L = i(u(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(L)
	N = i(u(d) >> 8)
	*B(p.Add(a, v(u(f))+1)) = b(N)
	goto a
k:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(d)
	goto a
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	goto a
}
func Fn11533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, e, f, t, w, x, y, g, h, z, A, C, D, E i
	var F, G, H, K, k, l, n, L, o, N, O, P, q, Q, R, S i
	var T, d i
	var U, V j
	r = m.G0
	c = r - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if t != 7 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 240, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, c+16, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	g = 1
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	d = g
a:
	m.G0 = c + 32
	return d
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 232, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	l = 1
	if F != 0 {
		d = l
		goto a
	}
	if k&1 != 0 {
		d = l
		goto a
	}
	n = 1
	L = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6328, 1))) = b(n)
	N = *I(p.Add(a, v(u(o))+1764))
	O = Fn27292(m, l1, N, c+16, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		d = n
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i, i, j))(m, q, l1, V)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(c))+12))
	d = base.B2i32(T != 0)
	goto a
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	m.T0[A].(func(*base.Module, i, i, j))(m, h, l1, U)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *I(p.Add(a, v(u(c))+12))
		d = base.B2i32(D != 0)
		goto a
	}
b:
	return 0
}
func Fn11608(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, r, c, s, f, e, t, h, w, x, g, y, z, l, A, C i
	var D, E, F, G, H, K, L, N i
	var O, n, o, q, P j
	_ = L
	d = 0
	r = m.G0
	c = r - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(d)
	*I(p.Add(a, v(u(c))+84)) = d
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = -2
	s = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if e == 0 {
		g = d
		goto b
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(t)
	h = *I(p.Add(a, v(u(f))+v(k[1])))
	w = *I(p.Add(a, base.MemoryEA(m, v(u((6-e)<<3)), 14720976, 4)))
	x = base.I32_rem_s(h, w)
	g = h - x
b:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 732, 4)))
	l = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i, i, j))(m, l, c, O)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 2
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+88)) = b(e)
	F = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+16))
	H = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+24)) = g
	n = 0
	*J(p.Add(a, u(c))) = n
	o = base.I64_extend_i32_s(H|(G<<6|F<<12))<<24 + base.I64_extend_i32_u(g)
	K = i(*B(p.Add(a, v(u(c))+28)))
	if K != 0 {
		goto c
	}
	q = o
d:
	*J(p.Add(a, v(u(c))+40)) = q
	L = Fn65686(m, c, c+48, e)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		P = *J(p.Add(a, v(u(c))+40))
		m.G0 = c + 96
		return P
	}
a:
	return 0
c:
	q = n - o
	goto d
}
func Fn13291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, g, F, G, d, H, h, j, K, L, c, s, k, t, w i
	var N, x, y, e, f, l, n, z, A, C, D, O, o, E, P i
	q = 1
	r = l2 + q
	g = i(u(r) >> (uint(q) % 32))
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	j = g&2147483640 + 8
	if u(H-h) < u(j) {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = h + j
	c = h
b:
	if c != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	return
a:
	K = Fn52150(m, d, j)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto b
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = c
	s = c + g
	if r&-2 == l2 {
		y = l1
		e = c
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((k+-65)&255) < 26 {
		goto e
	}
	t = -87
f:
	if u((k+-48)&255) < 10 {
		goto g
	}
	w = t
h:
	N = w + k
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(N)
	x = 1
	y = l1 + x
	e = c + x
d:
	if e == s {
		E = e
		goto i
	}
	f = y
	l = e
j:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	if u((n+-65)&255) < 26 {
		goto k
	}
	z = -87
l:
	if u((n+-48)&255) < 10 {
		goto m
	}
	A = z
n:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u((C+-48)&255) < 10 {
		goto o
	}
	D = 9
p:
	O = A + n + (D+C)<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(O)
	o = l + 1
	if o != s {
		f = f + 2
		l = o
		goto j
	}
	E = o
i:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(P)
	return
e:
	t = -55
	goto f
g:
	w = -48
	goto h
k:
	z = -55
	goto l
m:
	A = -48
	goto n
o:
	D = 0
	goto p
}
func Fn13314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, d, x, y i
	var z, A, e, B, C, D, E, f, F, G, H i
	var J j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 9780968
	*I(p.Add(a, v(u(b))+24)) = 5071
	k = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(b))+16)) = k
	*I(p.Add(a, v(u(b))+12)) = 9781020
	*I(p.Add(a, v(u(b))+8)) = 5072
	l = Fn28923(m, h, b+16, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if e == 0 {
		goto c
	}
	B = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
c:
	E = *I(p.Add(a, v(u(b))+28))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if f == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(b))+16))
	m.T0[f].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
e:
	m.G0 = b + 32
	return l
b:
	o = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if c == 0 {
		goto g
	}
	r = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if d == 0 {
		goto i
	}
	x = *I(p.Add(a, v(u(b))+16))
	m.T0[d].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return 0
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, f, g, q, E, h, r, F, s, t, G, c, j, w i
	var x, k, y, z, e, l, H, J, K, n, A, B, L, d, o i
	C = m.G0
	b = C - 16
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = D
b:
	m.G0 = b + 16
	return o
e:
	if l2 == 0 {
		goto f
	}
	d = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	o = d
	goto b
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if f == 0 {
		goto g
	}
	g = f
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	if q != 0 {
		g = q
		goto h
	}
	E = *I(p.Add(a, v(u(g))+4))
	if E == 0 {
		goto c
	}
	h = f
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	if r != 0 {
		h = r
		goto i
	}
	F = *I(p.Add(a, v(u(h))+4))
	t = F
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	c = G
k:
	j = l0
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if w != 0 {
		goto m
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 76, 4)))
	if x != 0 {
		j = x
		goto l
	}
m:
	if w == 0 {
		d = c
		goto a
	}
	k = l0
n:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if y != 0 {
		goto o
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	if z != 0 {
		k = z
		goto n
	}
o:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if e == 0 {
		d = c
		goto a
	}
	if c != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	o = e
	goto b
c:
	c = 0
	goto k
g:
	s = *I(p.Add(a, v(u(l0))+4))
	if s != 0 {
		t = s
		goto j
	}
	goto c
p:
	l = Fn13827(m, l1, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	J = Fn13827(m, l1, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if l != 0 {
		goto q
	}
	B = b + 12
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = J
	L = *I(p.Add(a, v(u(b))+12))
	d = L
	goto a
d:
	return 0
q:
	n = l
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if A != 0 {
		n = A
		goto s
	}
	B = n
	goto r
}
func Fn15026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, c, d, f, q, r, s, g, t, w, j, x, y, z i
	var A, k, e, l, C i
	n = m.G0
	b = n - 432
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l2<<3+84)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 8))) = 0
	base.MemoryFill(m, b+8, i(0), i(413))
	c = o
c:
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if u(f+-5) < 4 {
		goto d
	}
	if f != 15 {
		goto e
	}
d:
	q = i(*H(p.Add(a, u(d))))
	r = i(*H(p.Add(a, v(u(d))+4)))
	g = q + r + 1
f:
	t = *I(p.Add(a, v(u(c))+20))
	w = *I(p.Add(a, v(u(c))+4))
	j = g & 65535
	if j == 0 {
		goto g
	}
	base.MemoryCopy(m, b+34, d+6, j)
g:
	*I(p.Add(a, v(u(b))+428)) = 3706
	*I(p.Add(a, v(u(b))+424)) = 512374
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+24)) = c
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(b))+28)) = x
	y = i(*H(p.Add(a, v(u(d))+4)))
	*H(p.Add(a, v(u(b))+32)) = h(y)
	z = Fn15010(m, l0, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		c = w
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l2<<3+84)), 0, 4)))
	if k == 0 {
		goto a
	}
	e = k
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn15025(m, l0, 2, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l != 0 {
		e = l
		goto h
	}
a:
	m.G0 = b + 432
	return base.B2i32(c != 0)
e:
	s = i(*H(p.Add(a, u(d))))
	g = s
	goto f
b:
	return 0
}
func Fn16005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = d + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = f + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = h + j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = k + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = n + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = q + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = s + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = w + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = y + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = A + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = E + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = G + H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, v(u(l0))+60)) = L + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, v(u(l0))+64)) = O + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = Q + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = U + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = W + X
	return
}
func Fn16129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, f, t, w, d, x, g, y, z, n, A, C, D, E, F i
	var l, o, G, H, h, q, J, K, L, N, O, P, b, Q, r, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, c i
	var ao j
	s = m.G0
	e = s - 48
	m.G0 = e
	f = 1
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if t != f {
		c = f
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if w != 0 {
		c = f
		goto a
	}
	d = Fn26123(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = e + 48
	return c
c:
	g = *I(p.Add(a, v(u(l0))+v(k[2])))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = Fn9471(m, g+100, y)
	a = m.M
	if z != 0 {
		goto d
	}
	n = *I(p.Add(a, k[3]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, n, A, g+564)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		c = f
		goto a
	}
d:
	l = 1
	o = 0
	G = Fn15060(m, l0, 4, 9968156, o, o, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		c = l
		goto a
	}
	h = 1
	q = 0
	J = Fn15060(m, l0, h, 9968156, q, q, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = h
		goto a
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b = Fn15509(m, e+12, L, N, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	r = 0
	R = Fn15662(m, g, b, 17821784, r, 1, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ae {
		goto f
	}
	af = *I(p.Add(a, v(u(b))+24))
	ag = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, af, ag&2147483647)
	a = m.M
f:
	ah = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ah {
		goto g
	}
	ai = *I(p.Add(a, v(u(b))+12))
	aj = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
g:
	ak = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ak {
		goto h
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
h:
	if R != 0 {
		c = 0
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 827, 1))))
	c = i(u(an&2) >> 1)
	goto a
b:
	return 0
e:
	U = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < V {
		goto i
	}
	W = *I(p.Add(a, v(u(b))+24))
	X = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, W, X&2147483647)
	a = m.M
i:
	Y = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < Y {
		goto j
	}
	Z = *I(p.Add(a, v(u(b))+12))
	aa = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
j:
	ab = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, u(b)))
	ad = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
	goto b
}
func Fn17266(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var k, b, d, f, e, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, g, D, E, F, G, H, K, L, N, O, P, c i
	var h, Q j
	_ = H
	k = m.G0
	b = k - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto d
	}
	if d != l1 {
		goto d
	}
	f = 0
	*I(p.Add(a, u(l0))) = f
	c = f
a:
	m.G0 = b + 32
	return c
d:
	e = 0
	if d != 0 {
		c = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 416, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l1, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q {
	case 0:
		goto c
	case 1:
		c = e
		goto a
	default:
	}
	switch l3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	*I(p.Add(a, u(l0))) = l1
	c = 0
	goto a
b:
	return 0
g:
	O = Fn17253(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		c = 1
		goto a
	}
	goto c
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	E = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+16)) = E
	h = 4294967676
	*J(p.Add(a, v(u(b))+8)) = h
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 300, 4)))
	*J(p.Add(a, u(b))) = h
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, l1, b, 2, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Q = *J(p.Add(a, v(u(b))+24))
	if Q&l2 == 0 {
		goto c
	}
	L = Fn17253(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	c = 1
	goto a
e:
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 1 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 579, 1))))
	if z != 0 {
		c = e
		goto a
	}
h:
	A = Fn17252(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
	g = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if D != 0 {
		c = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = l1
	c = g
	goto a
}
func Fn17531(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, c, l, n, o, q, d, r, s, e, t, w, f, x i
	var y, g, z i
	_ = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10031420
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 972, 4)))
		Fn9058(m, j)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 10020360
	k = i(*B(p.Add(a, v(u(l0))+956)))
	if k != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		l = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	n = Fn17278(m, l0+220)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	q = i(*B(p.Add(a, v(u(l0))+216)))
	if q != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		r = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+196)))
	if s != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		t = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	w = i(*B(p.Add(a, v(u(l0))+176)))
	if w != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		x = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	y = i(*B(p.Add(a, v(u(l0))+40)))
	if y != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		z = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, z)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, q, g, L, N i
	var O, P d
	var Q j
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(t-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 32
	return g
d:
	w = Fn52150(m, l1, 88)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	L = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if N == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10109980
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18804(m, n, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+F<<4 {
		goto i
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = O
	P = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+16)) = P
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	Fn18805(m, n, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	f = f + 16
	goto h
i:
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != 0 {
		goto j
	}
	q = e
k:
	g = q
	goto a
j:
	q = 0
	goto k
}
func Fn18833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, q, g, L, N i
	var O d
	var P, Q j
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(t-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 32
	return g
d:
	w = Fn52150(m, l1, 88)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	L = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if N == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110060
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18834(m, n, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+F<<4 {
		goto i
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = O
	P = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(c))+16)) = P
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	Fn18835(m, n, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	f = f + 16
	goto h
i:
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != 0 {
		goto j
	}
	q = e
k:
	g = q
	goto a
j:
	q = 0
	goto k
}
func Fn18847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, q, g, L, N i
	var O d
	var P, Q j
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(t-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 32
	return g
d:
	w = Fn52150(m, l1, 88)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	L = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if N == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110100
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18848(m, n, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+F<<4 {
		goto i
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = O
	P = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(c))+16)) = P
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	Fn18849(m, n, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	f = f + 16
	goto h
i:
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != 0 {
		goto j
	}
	q = e
k:
	g = q
	goto a
j:
	q = 0
	goto k
}
func Fn19133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, x, c, f, y, z, o, A, C, D, e, g, q, E, F, r i
	var s, t, G, k, K, L, N, O, w, P i
	var d, l, Q j
	_ = K
	n = l4
	x = m.G0
	base.MemoryFill(m, l0, i(0), i(116))
	c = Fn12990(m, l0)
	a = m.M
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = d
	f = 0
	*I(p.Add(a, v(u(c))+128)) = f
	*J(p.Add(a, v(u(c))+120)) = d
	*J(p.Add(a, v(u(c))+112)) = -8589934592
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = f
	*J(p.Add(a, v(u(c))+180)) = 25769803776
	*J(p.Add(a, v(u(c))+172)) = 4294967296
	*J(p.Add(a, v(u(c))+164)) = d
	*I(p.Add(a, u(c))) = 10112556
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 2))) = h(f)
	y = i(*B(p.Add(a, v(u(c))+111)))
	z = y | 1
	*B(p.Add(a, v(u(c))+111)) = b(z)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = l
	o = 0
	*B(p.Add(a, v(u(c))+212)) = b(o)
	*I(p.Add(a, v(u(c))+208)) = o
	A = 1
	*B(p.Add(a, v(u(c))+205)) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 1))) = b(n)
	*I(p.Add(a, v(u(c))+224)) = l2
	*I(p.Add(a, u(c))) = 10113964
	*I(p.Add(a, v(u(c))+164)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+197)), 0, 8))) = l
	C = m.T0[l2].(func(*base.Module, i) i)(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+228)) = C
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 524, 4)))
	*I(p.Add(a, v(u(c))+120)) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	if q == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	s = E
	t = F
c:
	*I(p.Add(a, v(u(e))+112)) = c
	*I(p.Add(a, v(u(c))+156)) = t
	if s != 15 {
		goto d
	}
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 497, 1))) = b(G)
d:
	k = 0
	*B(p.Add(a, v(u(c))+190)) = b(k)
	*I(p.Add(a, v(u(c))+152)) = 1
	*B(p.Add(a, v(u(c))+212)) = b(k)
	*B(p.Add(a, v(u(c))+106)) = b(k)
	K = Fn19127(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return c
	}
a:
	N = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if O != 1 {
		goto e
	}
	w = 0
	*I(p.Add(a, v(u(c))+36)) = w
	*B(p.Add(a, v(u(c))+40)) = b(w)
	P = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, P)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
e:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4)))
	s = r
	t = r
	goto c
}
func Fn20859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, h, o, q, r, s, t, w, l, d, x, k, y, z, A i
	var c, C, D, E, F, e, G, H, K, L, f i
	var N j
	g = 0
	n = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 51
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1029, 1))) = b(o)
	q = *I(p.Add(a, v(u(h))+76))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	s = Fn25499(m, q, l1, r, 1, g, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = g
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+1024))
	l = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 1048, 4))) = l
	d = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	if u(x-k) < 56 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = k + 56
	c = k
d:
	if c == 0 {
		f = g
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	D = *I(p.Add(a, v(u(l0))+228))
	E = *I(p.Add(a, v(u(l1))+12))
	F = *I(p.Add(a, v(u(l0))+224))
	N = *J(p.Add(a, v(u(l0))+236))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = N
	*I(p.Add(a, v(u(c))+16)) = l
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, v(u(c))+20)) = F
	*I(p.Add(a, u(c))) = 10279816
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+28)) = e
	*I(p.Add(a, v(u(c))+40)) = D
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(C)
	G = *I(p.Add(a, v(u(l0))+224))
	if 1 < u(G+-1) {
		goto e
	}
	H = *I(p.Add(a, v(u(l0))+232))
	K = Fn23750(m, c, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		f = e
		goto b
	}
e:
	f = c
b:
	return f
a:
	return 0
c:
	y = Fn52150(m, d, 56)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto d
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bI, bJ, x, aE, bK, o, aF, y, aG, z, A, aH, C, D, aI, E i
	var aJ, F, aK, aL, aM, aN, aO, bL, bM, aP, G, H, aQ, J, aR, K i
	var aS, aT, e, bN, aU, bO, bP, aV, bQ, aW, bR, bS, aX, bT, h, bU i
	var bV, L, bW, bX, j, bY, c, k, bZ, N, b0, O, P, b1, aY, q i
	var aZ, b2, b3, Q, b4, a0, R, S, a1, T, a2, U, a3, a4, a5, r i
	var V, a6, W, X, a7, Y, a8, Z, a9, ba, b5, b6, aa, ab, bb, ac i
	var bc, ad, bd, be, ae, af, bf, ag, bg, ah, bh, bi, f, b7, ai, b8 i
	var b9, ca, cb, cc, l, cd, d, n, ce, aj, cf, ak, al, cg, bj, s i
	var bk, ch, ci, am, cj, bl, an, ao, bm, ap, bn, aq, bo, bp, bq, t i
	var ar, br, as, at, bs, au, bt, av, bu, bv, ck, cl, aw, ax, bw, ay i
	var bx, az, by, bz, aA, aB, bA, aC, bB, aD, bC, bD, g, w, bE, bF i
	var bG, bH i
	_ = ca
	Fn22201(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = bJ + 132
	aE = 0
	bK = m.G0
	o = bK - 16
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if u(y) <= u(aF) {
		aO = aE
		goto g
	}
	aG = 0
	z = aF
	A = -1
n:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aH == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = aH
	C = 0
	D = o + 8
p:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aI == 0 {
		goto q
	}
	E = 0
	aJ = A - C
r:
	F = 1
	aK = aJ + F
	if i(u(aI)>>(uint(E)%32))&F == 0 {
		E = E + F
		aJ = aK
		goto r
	}
	e = aK
h:
	if e != -1 {
		goto s
	}
	w = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 2
	bE = 36
	bF = -1
	bG = w
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+bE)), 0, 4))) = bF
	bH = bG
u:
	return bH
a:
	return 0
s:
	if l1 == 0 {
		goto v
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if bN != 1 {
		goto i
	}
	aU = *I(p.Add(a, v(u(l0))+36))
	if aU == -1 {
		goto i
	}
	bO = *I(p.Add(a, u(l0)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 72, 4)))
	aV = m.T0[bP].(func(*base.Module, i, i, i) i)(m, l0, aU, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aV != 0 {
		bH = aV
		goto u
	}
i:
	aW = 1
	*I(p.Add(a, v(u(l0))+44)) = aW
	bR = *I(p.Add(a, u(l0)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 64, 4)))
	aX = m.T0[bS].(func(*base.Module, i, i, i) i)(m, l0, e, aW)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aX == 0 {
		goto j
	}
	w = aX
	goto f
k:
	e = -1
	goto h
g:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bM = *I(p.Add(a, v(u(x))+8))
	aP = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = bL & (bM ^ aP)
	G = aE
	H = aO + aP
w:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+12+G)), 0, 1))))
	if aQ == 0 {
		goto x
	}
	J = 0
	aR = H
y:
	K = 1
	aS = aR + K
	if i(u(aQ)>>(uint(J)%32))&K == 0 {
		J = J + K
		aR = aS
		goto y
	}
	e = aS
	goto h
z:
	aO = aM << 5
	goto g
o:
	aM = aG + 1
	aN = z + 4
	if u(aN) < u(y) {
		aG = aM
		z = aN
		A = A + 32
		goto n
	}
	goto z
q:
	aL = C + -8
	if aL != -32 {
		C = aL
		D = D + 1
		goto p
	}
	goto k
x:
	aT = G + 1
	if aT != 4 {
		G = aT
		H = H + 8
		goto w
	}
	goto k
A:
	if u(h) <= u(e) {
		w = L
		goto f
	}
	ai = e
B:
	b8 = *I(p.Add(a, u(l0)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 72, 4)))
	ca = m.T0[b9].(func(*base.Module, i, i, i) i)(m, l0, ai, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, v(u(l0))+12))
	l = cc + 132
	cd = m.G0
	d = cd - 16
	n = ai + 1
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if u(ce) <= u(n) {
		g = -1
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	cf = *I(p.Add(a, u(l)))
	ak = i(u(n) >> 5)
	al = cf + ak<<2
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = cg
	bj = 3
	s = i(u(n)>>(uint(bj)%32)) & bj
	if s == 0 {
		goto l
	}
	if s == 0 {
		goto l
	}
	base.MemoryFill(m, d+8, i(0), s)
l:
	bk = d + 8 | s
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	ci = ch & (i(255) << (uint(n&7) % 32))
	*B(p.Add(a, u(bk))) = b(ci)
	am = *I(p.Add(a, v(u(d))+8))
	if al != aj {
		goto C
	}
	cj = *I(p.Add(a, v(u(l))+8))
	bl = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = am & (cj ^ bl)
	an = 0
	ao = n&-32 + bl
D:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+an)), 0, 1))))
	if bm == 0 {
		goto E
	}
	ap = 0
	bn = ao
F:
	aq = 1
	bo = bn + aq
	if i(u(bm)>>(uint(ap)%32))&aq == 0 {
		ap = ap + aq
		bn = bo
		goto F
	}
	g = bo
b:
	if u(g) < u(h) {
		ai = g
		goto B
	}
	w = L
	goto f
j:
	*I(p.Add(a, v(u(l0))+36)) = e
	b7 = *I(p.Add(a, v(u(l0))+20))
	bE = 40
	bF = b7 + -1
	bG = 0
	goto t
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	h = e
G:
	bU = *I(p.Add(a, u(l0)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 64, 4)))
	L = m.T0[bV].(func(*base.Module, i, i, i) i)(m, l0, h, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if L != 0 {
		goto A
	}
	bX = *I(p.Add(a, v(u(l0))+12))
	j = bX + 132
	bY = m.G0
	c = bY - 16
	k = h + 1
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if u(bZ) <= u(k) {
		f = -1
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	b0 = *I(p.Add(a, u(j)))
	O = i(u(k) >> 5)
	P = b0 + O<<2
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b1
	aY = 3
	q = i(u(k)>>(uint(aY)%32)) & aY
	if q == 0 {
		goto m
	}
	if q == 0 {
		goto m
	}
	base.MemoryFill(m, c+8, i(0), q)
m:
	aZ = c + 8 | q
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	b3 = b2 & (i(255) << (uint(k&7) % 32))
	*B(p.Add(a, u(aZ))) = b(b3)
	Q = *I(p.Add(a, v(u(c))+8))
	if P != N {
		goto H
	}
	b4 = *I(p.Add(a, v(u(j))+8))
	a0 = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Q & (b4 ^ a0)
	R = 0
	S = k&-32 + a0
I:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+R)), 0, 1))))
	if a1 == 0 {
		goto J
	}
	T = 0
	a2 = S
K:
	U = 1
	a3 = a2 + U
	if i(u(a1)>>(uint(T)%32))&U == 0 {
		T = T + U
		a2 = a3
		goto K
	}
	f = a3
c:
	if f != -1 {
		h = f
		goto G
	}
	goto j
e:
	f = -1
	goto c
H:
	if Q != 0 {
		goto L
	}
	a5 = P
	r = O<<5 | 31
M:
	V = a5 + 4
	if u(N) <= u(V) {
		goto N
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if a6 == 0 {
		a5 = V
		r = r + 32
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = a6
	W = 0
	X = r
O:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+W)), 0, 1))))
	if a7 == 0 {
		goto P
	}
	Y = 0
	a8 = X
Q:
	Z = 1
	a9 = a8 + Z
	if i(u(a7)>>(uint(Y)%32))&Z == 0 {
		Y = Y + Z
		a8 = a9
		goto Q
	}
	f = a9
	goto c
J:
	a4 = R + 1
	if a4 != 4 {
		R = a4
		S = S + 8
		goto I
	}
	goto e
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Q
	ae = 0
	af = O<<5 + -1
R:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+ae)), 0, 1))))
	if bf == 0 {
		goto S
	}
	ag = 0
	bg = af
T:
	ah = 1
	bh = bg + ah
	if i(u(bf)>>(uint(ag)%32))&ah == 0 {
		ag = ag + ah
		bg = bh
		goto T
	}
	f = bh
	goto c
N:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	b6 = *I(p.Add(a, v(u(j))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b5 & (b6 ^ -1)
	aa = 0
	ab = c + 12
U:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if bb == 0 {
		goto V
	}
	ac = 0
	bc = r - aa
W:
	ad = 1
	bd = bc + ad
	if i(u(bb)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		bc = bd
		goto W
	}
	f = bd
	goto c
P:
	ba = W + 1
	if ba != 4 {
		W = ba
		X = X + 8
		goto O
	}
	goto e
V:
	be = aa + -8
	if be != -32 {
		aa = be
		ab = ab + 1
		goto U
	}
	goto e
S:
	bi = ae + 1
	if bi != 4 {
		ae = bi
		af = af + 8
		goto R
	}
	goto e
d:
	g = -1
	goto b
C:
	if am != 0 {
		goto X
	}
	bq = al
	t = ak<<5 | 31
Y:
	ar = bq + 4
	if u(aj) <= u(ar) {
		goto Z
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if br == 0 {
		bq = ar
		t = t + 32
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = br
	as = 0
	at = t
aa:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+as)), 0, 1))))
	if bs == 0 {
		goto ab
	}
	au = 0
	bt = at
ac:
	av = 1
	bu = bt + av
	if i(u(bs)>>(uint(au)%32))&av == 0 {
		au = au + av
		bt = bu
		goto ac
	}
	g = bu
	goto b
E:
	bp = an + 1
	if bp != 4 {
		an = bp
		ao = ao + 8
		goto D
	}
	goto d
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = am
	aA = 0
	aB = ak<<5 + -1
ad:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aA)), 0, 1))))
	if bA == 0 {
		goto ae
	}
	aC = 0
	bB = aB
af:
	aD = 1
	bC = bB + aD
	if i(u(bA)>>(uint(aC)%32))&aD == 0 {
		aC = aC + aD
		bB = bC
		goto af
	}
	g = bC
	goto b
Z:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cl = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ck & (cl ^ -1)
	aw = 0
	ax = d + 12
ag:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if bw == 0 {
		goto ah
	}
	ay = 0
	bx = t - aw
ai:
	az = 1
	by = bx + az
	if i(u(bw)>>(uint(ay)%32))&az == 0 {
		ay = ay + az
		bx = by
		goto ai
	}
	g = by
	goto b
ab:
	bv = as + 1
	if bv != 4 {
		as = bv
		at = at + 8
		goto aa
	}
	goto d
ah:
	bz = aw + -8
	if bz != -32 {
		aw = bz
		ax = ax + 1
		goto ag
	}
	goto d
ae:
	bD = aA + 1
	if bD != 4 {
		aA = bD
		aB = aB + 8
		goto ad
	}
	goto d
	goto d
}
func Fn22686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, d, c, o, q, r, s, t, w, x, g, y, z i
	var A, B, C, e, D, E, F, G, H, h, K, f, L, N, O i
	var P j
	_, _ = r, F
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	l = Fn22687(m, l1, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if d == c {
		f = c
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = c
c:
	L = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < L {
		goto e
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, N, O<<1)
	a = m.M
e:
	m.G0 = b + 16
	return f
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = g
	if e == 0 {
		h = g
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	h = H
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	f = base.B2i32(0 < K)
	goto c
b:
	z = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto h
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C<<1)
	a = m.M
h:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
d:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+380)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	g = Fn22688(m, x, b, b+12, 17707688, 17707684)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto f
	goto a
}
func Fn23260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, D, E, g, F, G, H, h, K, l, n, L, o, q, r i
	var s, t, N, w, O, P, x, Q, R, S, y, T, U, V, W, d i
	var X, z, e, Y, A, f, Z, aa i
	var ab, ac, ad, ae, af, ag j
	_, _, _, _ = O, P, T, U
	C = m.G0
	c = C - 32
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 1))))
	if D&1 == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if E != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if g != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 4)))
	*I(p.Add(a, v(u(l0))+v(k[4]))) = F + 1
a:
	m.G0 = c + 32
	return
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G == 0 {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 4)))
		*I(p.Add(a, v(u(l0))+v(k[4]))) = H + 1
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+v(k[2])))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	*I(p.Add(a, v(u(l1))+204)) = 0
	l = c + 24
	n = l1 + 468
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = L
	o = c + 16
	q = l1 + 460
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = ab
	r = c + 8
	s = l1 + 452
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 444, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ad
	t = l0 + 3384
	N = *I(p.Add(a, v(u(l0))+v(k[2])))
	if t == N {
		goto e
	}
	w = l0 + 3240
	O = Fn9546(m, w)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[2]))) = t
	P = Fn9550(m, w)
	a = m.M
e:
	x = 1
	Q = Fn15133(m, l0, 4194304, l1, 0, x, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+204)) = K
	S = *I(p.Add(a, v(u(l0))+v(k[2])))
	if h == S {
		goto f
	}
	y = l0 + 3240
	T = Fn9546(m, y)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[2]))) = h
	U = Fn9550(m, y)
	a = m.M
f:
	V = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(n))) = V
	ae = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(q))) = ae
	af = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(s))) = af
	ag = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l1))+444)) = ag
	if Q == 0 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[5]))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if X != 0 {
		goto b
	}
	z = 1
	*B(p.Add(a, v(u(d))+8)) = b(z)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = Y + z
	A = *I(p.Add(a, u(e)))
	if A == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if f == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = Z + 1
b:
	goto a
c:
	return
g:
	Fn23256(m, l0, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn23309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, X, c, k, Y, x, y, z, Z, A, C, l, aa, D, E, ab i
	var ac, ad, F, ae, G, af, ag, ah, ai, n, J, K, aj, ak, al, L i
	var am, an, ao, N, O, ap, o, aq, q, ar, e, P, f, Q, as, r i
	var R, s, at, au, av i
	var t, d, S, T, U, w, V, W j
	_ = af
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	X = *I(p.Add(a, v(u(l0))+32))
	c = X
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(g) < u(k) {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(g) < u(Y+k) {
		goto c
	}
b:
	x = *I(p.Add(a, v(u(c))+12))
	if x != 0 {
		c = x
		goto a
	}
d:
	A = 15
	C = 1
	l = 0
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	D = *I(p.Add(a, v(u(l2))+4))
	E = D + A
	if u(E) <= u(aa) {
		F = D
		goto f
	}
	ab = Fn28751(m, l2, E, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	if ab != 0 {
		goto h
	}
	ad = *I(p.Add(a, v(u(l2))+4))
	F = ad
f:
	ae = *I(p.Add(a, u(l2)))
	G = ae + F
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 1517927, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 1517930, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+3)), 0, 4))) = ah
	ai = *I(p.Add(a, v(u(l2))+4))
	n = ai + 6
	*I(p.Add(a, v(u(l2))+4)) = n
	if C != 0 {
		O = n
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	K = J + 1
	if K == 0 {
		goto j
	}
	aj = *I(p.Add(a, u(l2)))
	ak = *I(p.Add(a, u(l)))
	base.MemoryCopy(m, aj+n, ak, K)
j:
	al = *I(p.Add(a, v(u(l2))+4))
	L = al + J
	*I(p.Add(a, v(u(l2))+4)) = L
	am = *I(p.Add(a, u(l2)))
	an = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(am+L)), 0, 1))) = b(an)
	ao = *I(p.Add(a, v(u(l2))+4))
	N = ao + 1
	*I(p.Add(a, v(u(l2))+4)) = N
	O = N
i:
	t = j(*I(p.Add(a, v(u(l0))+36)))
	ap = *I(p.Add(a, u(l2)))
	o = ap + O
	aq = m.G0
	q = aq - 16
	m.G0 = q
	if -1 < t {
		d = t
		e = o
		goto k
	}
	ar = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ar)
	d = 0 - t
	e = o + 1
k:
	P = Fn65655(m, q+15, d)
	a = m.M
	f = e + P
	if P&1 != 0 {
		goto l
	}
	r = f
	U = d
m:
	if u(r) <= u(e) {
		goto n
	}
	R = r
	w = U
o:
	s = R + -2
	V = 100
	W = base.I64_div_u_s(w, V)
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(at)
	if u(e) < u(s) {
		R = s
		w = W
		goto o
	}
n:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(au)
	m.G0 = q + 16
	av = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = f - av
h:
	return
c:
	y = *I(p.Add(a, v(u(c))+84))
	if y == 0 {
		goto d
	}
	z = y + (g-k)<<3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = Z + 15
	C = 0
	l = z
	goto e
g:
	return
l:
	Q = f + -1
	S = 10
	T = base.I64_div_u_s(d, S)
	as = base.I32_wrap_i64(d-T*S) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(as)
	r = Q
	U = T
	goto m
}
func Fn25088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, q, b, e, r, s, c, t, w, f, x, y, z, A i
	var B, g, C, D, E, F, G, h, H, J, j, K, L, N, O, P i
	var l, Q, R, S, T i
	_, _ = z, N
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	d = n + l1
	*I(p.Add(a, v(u(l0))+260)) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	q = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	if u(d) <= u(o) {
		goto b
	}
d:
	e = *I(p.Add(a, v(u(l0))+224))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	c = Fn14704(m, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	if c != 137 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6216, 4)))
	*I(p.Add(a, v(u(b))+v(k[6]))) = w | 128
	f = *I(p.Add(a, v(u(l0))+64))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, f, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn25089(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
c:
	return 1
f:
	P = *I(p.Add(a, v(u(l0))+224))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	m.T0[R].(func(*base.Module, i, i, i))(m, l, c, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn25089(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6216, 4)))
	*I(p.Add(a, v(u(b))+v(k[6]))) = J | 64
	j = *I(p.Add(a, v(u(l0))+64))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, j, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
e:
	g = *I(p.Add(a, v(u(l0))+64))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, g, b, l0+228)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+264))
	h = G + 1
	*I(p.Add(a, v(u(l0))+264)) = h
	H = *I(p.Add(a, v(u(l0))+260))
	if u(h) < u(H) {
		goto d
	}
	goto b
a:
	return 0
}
func Fn25716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, N, O, P, Q, g, h, x, y, R, o, q, z, A, B, d i
	var C, r, s, b, k, S, l, T, D, E, t, c, U, V, W, F i
	var e i
	var f, G, H, K, n, L j
	_ = T
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 380, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	if P == 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 444, 4)))
	if h == 64 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if j(v(f)>>(uint(base.I64_extend_i32_u(h))%64))&1 == 0 {
		goto h
	}
	if base.B2i32(f == 0) == 0 {
		o = g
		q = h
		H = f
		goto c
	}
	e = h
a:
	return e
d:
	return 64
e:
	C = 0
	r = C
	s = C
	b = -1
	k = 64
	n = 0
i:
	if base.I64_extend_i32_u(d) == n {
		t = b
		c = k
		goto f
	}
	if j(v(K)>>(uint(n)%64))&1 == 0 {
		t = b
		c = k
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(S+r)), 0, 4)))
	T = base.B2i32(u(l) < u(b))
	if u(l) < u(b) {
		goto j
	}
	D = b
k:
	if u(l) < u(b) {
		goto l
	}
	E = k
m:
	t = D
	c = E
f:
	L = n + 1
	if base.I64_extend_i32_u(A) != L {
		r = r + 112
		s = s + 1
		b = t
		k = c
		n = L
		goto i
	}
	if d != 64 {
		goto n
	}
	return c
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 372, 4)))
	if z == 0 {
		e = q
		goto a
	}
	A = z
	B = o
	d = q
	K = H
	goto e
o:
	R = *I(p.Add(a, u(l0)))
	o = R
	q = 64
	H = G
	goto c
h:
	if f == 0 {
		goto d
	}
	x = 64
	y = *I(p.Add(a, v(u(g))+372))
	if y != 0 {
		A = y
		B = g
		d = x
		K = f
		goto e
	}
	e = x
	goto a
b:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.B2i32(G == 0) == 0 {
		goto o
	}
	goto d
g:
	return 0
j:
	D = l
	goto k
l:
	E = s
	goto m
n:
	if c == 64 {
		e = d
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+c*112)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 364, 4)))
	if u(V) < u(W) {
		goto p
	}
	F = d
q:
	e = F
	goto a
p:
	F = c
	goto q
}
func Fn25810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32 {
	a := m.M
	var e, f, g, b, t, w, x, y, z, h, k, A, C, D, E, F i
	var l, G, H, K, L, N, O, P, n, Q, R, S, T, U, V, W i
	var o, X, Y, Z, aa, ab, ac, ad, q, d i
	var r, c, s, ae, af, ag j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if f == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(e))+4))
	b = g
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	if w != x {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if r == 0 {
		goto e
	}
	c = r
h:
	y = *I(p.Add(a, v(u(l0))+40))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 320, 4)))
	h = base.I32_wrap_i64(base.I64_ctz(c))
	k = Fn25844(m, z+h*80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, u(b)))
	if k != C {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	E = Fn25845(m, l0, l1, l2, k, h, D, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto f
	}
	return 1
c:
	return d
d:
	d = 0
	goto c
a:
	q = b + 8
	if q != g+f<<3 {
		b = q
		goto g
	}
	goto d
e:
	l = *I(p.Add(a, v(u(l0))+40))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 324, 4)))
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if H == 0 {
		goto a
	}
	K = *I(p.Add(a, u(b)))
	ae = *J(p.Add(a, v(u(l0))+80))
	L = Fn25846(m, K, l, ae)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+4))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 1))))
	if P&128 == 0 {
		goto a
	}
	n = 1
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, u(l0)))
	S = Fn12333(m, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		d = n
		goto c
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 300, 4)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 160, 8)))
	W = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	ag = m.T0[Y].(func(*base.Module, i) j)(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if v(ag) < v(af) {
		goto a
	}
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, v(u(b))+4))
	ac = Fn25845(m, l0, l1, l2, aa, -1, ab, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		d = n
		goto c
	}
	goto a
f:
	s = (c + -1) & c
	if s != 0 {
		c = s
		goto h
	}
	goto e
b:
	return 0
}
func Fn26188(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, H, n, J, e, c, K, d, L, f, o, q, N, r, g i
	var O, h, s, t, j, w, P, x, y, z, k, Q, A, l, C, R i
	var D, S, E, F i
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 372, 4)))
	if n == 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = 0
d:
	c = J + e*112
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if K&1 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = L
	o = d
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	*I(p.Add(a, v(u(q))+100)) = N | 262144
	r = o + -1
	if r != 0 {
		f = f + 24
		o = r
		goto f
	}
e:
	g = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 84, 4)))
	if h == g {
		k = g
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if s == 0 {
		k = g
		goto c
	}
	t = s
	j = h + 4
	w = 1
g:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 102, 1))))
	x = 4
	y = i(u(P&x)>>2) & w
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if z != 0 {
		t = z
		j = j + x
		w = y
		goto g
	}
	k = y
c:
	if d == 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	A = d
	l = Q
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 100, 4)))
	*I(p.Add(a, v(u(C))+100)) = R & -262145
	D = A + -1
	if D != 0 {
		A = D
		l = l + 24
		goto i
	}
h:
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 762467
	Fn52178(m, 1503, 0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	F = 1
k:
	m.G0 = b + 16
	return F
a:
	F = 0
	goto k
b:
	E = e + 1
	if E != n {
		e = E
		goto d
	}
	goto a
j:
	return 0
}
func Fn26228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, y, z, A, C, D, E, F, d, G, e i
	var H, g, k, l, J, h, f, K, L, N, n, o, O, j, P, Q i
	var R, S, q i
	_ = G
	r = m.G0
	c = r - 528
	m.G0 = c
	s = Fn9478(m, l2)
	a = m.M
	if u(s) < 512 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn52178(m, 1680, 0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	q = 1
e:
	m.G0 = c + 528
	return q
d:
	w = Fn9478(m, l1)
	a = m.M
	x = Fn52246(m, l0, l1, w, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn52246(m, l0, 1555618, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn52246(m, l0, 1021240, 1, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn52246(m, l0, 1555618, 1, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = c + 16
	G = Fn9466(m, d, l2, 511)
	a = m.M
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 511, 1))) = b(e)
	H = Fn9478(m, d)
	a = m.M
	g = Fn9485(m, d, 47, H+1)
	a = m.M
	if g == 0 {
		goto b
	}
	k = 35
	l = Fn9470(m, g, k)
	a = m.M
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if J == k {
		goto f
	}
	h = 0
g:
	if h == 0 {
		goto b
	}
	f = h
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if K|32 != 112 {
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if L != 35 {
		goto c
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(N)
b:
	P = Fn26229(m, l0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn52246(m, l0, 1555618, 1, 2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		q = base.B2i32(z != e) + base.B2i32(x != e) + base.B2i32(C != e) + base.B2i32(E != e) + P + base.B2i32(R != 0)
		goto e
	}
a:
	return 0
f:
	h = l
	goto g
c:
	n = 35
	o = Fn9470(m, f+1, n)
	a = m.M
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if O == n {
		goto i
	}
	j = 0
j:
	if j != 0 {
		f = j
		goto h
	}
	goto b
i:
	j = o
	goto j
}
func Fn26512(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, w, b, x, e, y, z, A, k, f, C, D, l, g, E, n i
	var F, G, o, H, K, q, d, r, s, L, t, N, O, P, Q, c i
	var R, S j
	h = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if x != 1 {
		c = h
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+76))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if y == 0 {
		c = h
		goto a
	}
	z = *I(p.Add(a, v(u(e))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	k = e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == A {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 111, 1))))
	if D&16 == 0 {
		k = f
		goto c
	}
	c = 1
a:
	m.G0 = b + 32
	return c
d:
	l = l0 + 144
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g == 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = 15021
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 300, 4)))
	R = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = R
	o = 1
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, n, b+8, o, b+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H == 0 {
		l = g
		goto e
	}
	c = o
	goto a
f:
	q = l0 + 160
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = 0
	s = base.B2i32(d != r)
	if d == r {
		c = s
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = 15022
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 300, 4)))
	S = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = S
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, t, b, 1, b+20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		q = d
		goto g
	}
	c = s
	goto a
b:
	return 0
}
func Fn26941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, O, c, P, h, Q, R, e, x, y, S, T, l, n, f, z i
	var o, U, A, V, C, D, E, W, X, Y, Z, aa, F, ab, ac, ad i
	var q, r, g, G, s, ae, H, af, K, L, N, ag, d, ah, t i
	var ai j
	_ = Y
	w = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if P != 0 {
		t = w
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 172, 4)))
	if Q == 0 {
		t = w
		goto c
	}
	R = 1
	*B(p.Add(a, v(u(l0))+12)) = b(R)
	e = 0
	if 1304 < l2 {
		goto i
	}
	switch l2 + -1142 {
	case 0:
		goto j
	case 1:
		goto b
	case 2, 3:
		d = e
		goto a
	case 4:
		goto d
	default:
	}
	if l2 != 1054 {
		d = e
		goto a
	}
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	q = 1356
	r = 0
	g = -40
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if q < s {
		goto e
	}
	if G+s <= q {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	H = 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+(q-s)<<(uint(H)%32)+r<<(uint(H)%32))), 0, 4)))
	L = af
l:
	ai = *J(p.Add(a, v(u(h))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ai
	N = 1
	Fn25222(m, l1, N, 1356, L, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	d = N
a:
	ah = 0
	*B(p.Add(a, v(u(l0))+12)) = b(ah)
	t = d
c:
	m.G0 = c + 32
	return t
b:
	d = 1
	goto a
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	if x != 0 {
		F = x
		goto m
	}
	y = l0 + 20
	*I(p.Add(a, v(u(l0))+532)) = y
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	l = 1142
	n = 0
	f = -40
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	if l < o {
		goto g
	}
	if z+o <= l {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	A = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+(l-o)<<(uint(A)%32)+n<<(uint(A)%32))), 0, 4)))
	D = V
o:
	E = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 60, 4)))
	X = *I(p.Add(a, v(u(h))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = X
	*I(p.Add(a, v(u(c))+8)) = W
	*I(p.Add(a, v(u(c))+4)) = E + 100
	*I(p.Add(a, u(c))) = 765000
	Y = Fn9423(m, y, 512, D, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	aa = *I(p.Add(a, v(u(l0))+532))
	F = aa
m:
	ab = Fn9471(m, F, l5)
	a = m.M
	if ab == 0 {
		d = e
		goto a
	}
	goto b
i:
	if l2 == 1305 {
		goto d
	}
	if l2 == 1370 {
		goto b
	}
	d = e
	goto a
p:
	D = 433701
	goto o
g:
	C = f + 4
	if C != 0 {
		n = z + n
		f = C
		goto n
	}
	goto p
f:
	return 0
h:
	L = 433701
	goto l
e:
	K = g + 4
	if K != 0 {
		r = G + r
		g = K
		goto k
	}
	goto h
	goto h
}
func Fn28874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, j, k, r, B, c, l, e, n, C, D, o, g, s, d i
	var f, E, F, G, t, q, w, H, J, K, h, x, y, z, L, N i
	var O i
	_ = N
	A = m.G0
	b = A - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	if j == k {
		goto d
	}
	r = 62 - base.I32_clz((j-k)>>2)<<1
e:
	Fn28873(m, k, j, b+8, r, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l == c {
		o = l
		goto b
	}
	e = l
f:
	n = e + 4
	if n == c {
		goto g
	}
	C = Fn28875(m, b+12, e, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = n
		goto f
	}
	g = e + 0
h:
	s = g + 8
	if s == c {
		y = g
		goto i
	}
	d = g
	f = s
j:
	E = Fn28875(m, b+12, d, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		h = d
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = 0
	*I(p.Add(a, u(f))) = t
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = G
	w = d + 4
	if q == t {
		h = w
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	m.T0[J].(func(*base.Module, i))(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = w
c:
	x = f + 4
	if x != c {
		d = h
		f = x
		goto j
	}
	y = h
i:
	z = y + 4
k:
	L = *I(p.Add(a, v(u(l0))+12))
	N = Fn28876(m, l0+8, z, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	r = 0
	goto e
a:
	return
b:
	if o == c {
		z = c
		goto k
	}
	g = o
	goto h
g:
	o = e + 4
	goto b
}
func Fn30568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N, O, P j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 144
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = r
	*I(p.Add(a, v(u(b))+108)) = l7
	*I(p.Add(a, v(u(b))+104)) = l4
	*I(p.Add(a, v(u(b))+100)) = l1
	*I(p.Add(a, v(u(b))+96)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = l8
	*I(p.Add(a, v(u(b))+136)) = l3
	*I(p.Add(a, v(u(b))+112)) = b + 116
	*I(p.Add(a, v(u(b))+124)) = b + 128
	Fn34396(m, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn33102(m, c+8, l4)
	a = m.M
	Fn33103(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn34494(m, b+124)
	a = m.M
	L = Fn34495(m, b+112)
	a = m.M
	m.G0 = b + 144
	return
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn34494(m, b+124)
	a = m.M
	G = Fn34495(m, b+112)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+84)) = l2
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = N
	*I(p.Add(a, v(u(b))+92)) = l8
	*I(p.Add(a, v(u(b))+88)) = l3
	*I(p.Add(a, v(u(b))+80)) = l7
	*I(p.Add(a, v(u(b))+76)) = l6
	*I(p.Add(a, v(u(b))+72)) = l4
	*I(p.Add(a, v(u(b))+68)) = l1
	*I(p.Add(a, v(u(b))+64)) = l0
	*I(p.Add(a, v(u(b))+56)) = l8
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = l7
	*I(p.Add(a, v(u(b))+24)) = l4
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = l0
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = O
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+12)) = B
	C = 257
	*H(p.Add(a, v(u(b))+10)) = h(C)
	Fn34398(m, b+16, l5, b+12, b+10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N, O, P j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 144
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = r
	*I(p.Add(a, v(u(b))+108)) = l7
	*I(p.Add(a, v(u(b))+104)) = l4
	*I(p.Add(a, v(u(b))+100)) = l1
	*I(p.Add(a, v(u(b))+96)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = l8
	*I(p.Add(a, v(u(b))+136)) = l3
	*I(p.Add(a, v(u(b))+112)) = b + 116
	*I(p.Add(a, v(u(b))+124)) = b + 128
	Fn34581(m, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn33102(m, c+8, l4)
	a = m.M
	Fn33103(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn34640(m, b+124)
	a = m.M
	L = Fn34641(m, b+112)
	a = m.M
	m.G0 = b + 144
	return
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn34640(m, b+124)
	a = m.M
	G = Fn34641(m, b+112)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+84)) = l2
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = N
	*I(p.Add(a, v(u(b))+92)) = l8
	*I(p.Add(a, v(u(b))+88)) = l3
	*I(p.Add(a, v(u(b))+80)) = l7
	*I(p.Add(a, v(u(b))+76)) = l6
	*I(p.Add(a, v(u(b))+72)) = l4
	*I(p.Add(a, v(u(b))+68)) = l1
	*I(p.Add(a, v(u(b))+64)) = l0
	*I(p.Add(a, v(u(b))+56)) = l8
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = l7
	*I(p.Add(a, v(u(b))+24)) = l4
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = l0
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = O
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+12)) = B
	C = 257
	*H(p.Add(a, v(u(b))+10)) = h(C)
	Fn34583(m, b+16, l5, b+12, b+10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N, O, P j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 144
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = r
	*I(p.Add(a, v(u(b))+108)) = l7
	*I(p.Add(a, v(u(b))+104)) = l4
	*I(p.Add(a, v(u(b))+100)) = l1
	*I(p.Add(a, v(u(b))+96)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = l8
	*I(p.Add(a, v(u(b))+136)) = l3
	*I(p.Add(a, v(u(b))+112)) = b + 116
	*I(p.Add(a, v(u(b))+124)) = b + 128
	Fn33112(m, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn33102(m, c+8, l4)
	a = m.M
	Fn33103(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn33502(m, b+124)
	a = m.M
	L = Fn33503(m, b+112)
	a = m.M
	m.G0 = b + 144
	return
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn33502(m, b+124)
	a = m.M
	G = Fn33503(m, b+112)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+84)) = l2
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = N
	*I(p.Add(a, v(u(b))+92)) = l8
	*I(p.Add(a, v(u(b))+88)) = l3
	*I(p.Add(a, v(u(b))+80)) = l7
	*I(p.Add(a, v(u(b))+76)) = l6
	*I(p.Add(a, v(u(b))+72)) = l4
	*I(p.Add(a, v(u(b))+68)) = l1
	*I(p.Add(a, v(u(b))+64)) = l0
	*I(p.Add(a, v(u(b))+56)) = l8
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = l7
	*I(p.Add(a, v(u(b))+24)) = l4
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = l0
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = O
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+12)) = B
	C = 257
	*H(p.Add(a, v(u(b))+10)) = h(C)
	Fn33114(m, b+16, l5, b+12, b+10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N, O, P j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 144
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = r
	*I(p.Add(a, v(u(b))+108)) = l7
	*I(p.Add(a, v(u(b))+104)) = l4
	*I(p.Add(a, v(u(b))+100)) = l1
	*I(p.Add(a, v(u(b))+96)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = l8
	*I(p.Add(a, v(u(b))+136)) = l3
	*I(p.Add(a, v(u(b))+112)) = b + 116
	*I(p.Add(a, v(u(b))+124)) = b + 128
	Fn33884(m, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn33102(m, c+8, l4)
	a = m.M
	Fn33103(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn33969(m, b+124)
	a = m.M
	L = Fn33970(m, b+112)
	a = m.M
	m.G0 = b + 144
	return
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn33969(m, b+124)
	a = m.M
	G = Fn33970(m, b+112)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+84)) = l2
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = N
	*I(p.Add(a, v(u(b))+92)) = l8
	*I(p.Add(a, v(u(b))+88)) = l3
	*I(p.Add(a, v(u(b))+80)) = l7
	*I(p.Add(a, v(u(b))+76)) = l6
	*I(p.Add(a, v(u(b))+72)) = l4
	*I(p.Add(a, v(u(b))+68)) = l1
	*I(p.Add(a, v(u(b))+64)) = l0
	*I(p.Add(a, v(u(b))+56)) = l8
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = l7
	*I(p.Add(a, v(u(b))+24)) = l4
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = l0
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = O
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+12)) = B
	C = 257
	*H(p.Add(a, v(u(b))+10)) = h(C)
	Fn33886(m, b+16, l5, b+12, b+10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn30968(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn30978(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn30977(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn31176(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31186(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31185(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn31680(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31690(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31689(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn31740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, o, c, q, Y, Z, aa, ab, b, r, ac, ad, ae, f i
	var s, af, ag, ah, t, ai, aj, ak, al, am, g, an, w, x, e, y i
	var z, A, ao, ap, aq, B, C, ar, as, at, E, F, h, G, H, au i
	var K, L, av, N, O i
	var aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, P, aG, aH, Q, aI, aJ, R, aK, aL, S, T, aM, U, V d
	var W, X d
	_, _, _ = an, au, av
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	l = 16
	n = 24
	o = l3 + k*n
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ax
	c = l3 + k*56
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = ay
	q = 72
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = aD
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = Fn31293(m, l5)
	a = m.M
	ab = Fn31294(m, l5)
	a = m.M
	b = Fn29558(m, Z, aa, ab)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ae = Fn31294(m, l5)
	a = m.M
	f = Fn29558(m, ac, ad, ae)
	a = m.M
	s = *I(p.Add(a, v(u(l5))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	ah = Fn31293(m, l5)
	a = m.M
	t = Fn29558(m, af, ag, ah)
	a = m.M
	if f != t {
		goto a
	}
	ai = *I(p.Add(a, v(u(l5))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = Fn31294(m, l5)
	a = m.M
	al = Fn31293(m, l5)
	a = m.M
	am = Fn29558(m, aj, ak, al)
	a = m.M
	if am*b != -1 {
		goto c
	}
	g = 1
	an = base.B2i32(b == g)
	if b == g {
		goto d
	}
	w = g
e:
	*I(p.Add(a, v(u(l2))+96)) = w
	if b == g {
		goto f
	}
	x = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = x
	return
a:
	if t*f == -1 {
		goto h
	}
	au = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	K = 2
j:
	*I(p.Add(a, v(u(l2))+96)) = K
	if b == -1 {
		goto k
	}
	L = 1
l:
	*I(p.Add(a, v(u(l2))+40)) = L
	return
c:
	if b != 0 {
		goto a
	}
	e = 2
	y = Fn31170(m, l0, e)
	a = m.M
	aE = *D(p.Add(a, v(u(l2))+8))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	P = base.F64_sub(aE, aF)
	aG = *D(p.Add(a, v(u(l2))+16))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	Q = base.F64_sub(aG, aH)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(P, P), base.F64_mul(Q, Q))
	z = Fn31170(m, l1, e)
	a = m.M
	aI = *D(p.Add(a, v(u(l2))+8))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	R = base.F64_sub(aI, aJ)
	aK = *D(p.Add(a, v(u(l2))+16))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	S = base.F64_sub(aK, aL)
	T = base.F64_add(base.F64_mul(R, R), base.F64_mul(S, S))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = T
	aM = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aM, T) == 0 {
		goto m
	}
	A = 1
	ao = Fn31170(m, l1, A)
	a = m.M
	ap = Fn31170(m, l1, e)
	a = m.M
	aq = Fn31170(m, l0, e)
	a = m.M
	U = Fn30739(m, ao, ap, aq, l6)
	a = m.M
	V = d(0)
	B = base.F64_gt(U, V)
	if B|base.F64_lt(U, V) != A {
		goto b
	}
	h = B
n:
	if h != 0 {
		goto o
	}
	G = 1
p:
	*I(p.Add(a, v(u(l2))+96)) = G
	if h != 0 {
		goto q
	}
	H = 2
r:
	*I(p.Add(a, v(u(l2))+40)) = H
s:
	return
d:
	w = 2
	goto e
f:
	x = 1
	goto g
b:
	F = 4
	*I(p.Add(a, v(u(l2))+96)) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	goto s
m:
	C = 1
	ar = Fn31170(m, l0, C)
	a = m.M
	as = Fn31170(m, l0, e)
	a = m.M
	at = Fn31170(m, l1, e)
	a = m.M
	W = Fn30739(m, ar, as, at, l6)
	a = m.M
	X = d(0)
	E = base.F64_lt(W, X)
	if base.F64_gt(W, X)|E == C {
		h = E
		goto n
	}
	goto b
o:
	G = 2
	goto p
q:
	H = 1
	goto r
h:
	av = base.B2i32(f == -1)
	if f == -1 {
		goto t
	}
	N = 2
u:
	*I(p.Add(a, v(u(l2))+96)) = N
	if f == -1 {
		goto v
	}
	O = 1
w:
	*I(p.Add(a, v(u(l2))+40)) = O
	return
i:
	K = 1
	goto j
k:
	L = 2
	goto l
t:
	N = 1
	goto u
v:
	O = 2
	goto w
}
func Fn31761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn31756(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31766(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31765(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn33002(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33012(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33011(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn33205(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33215(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33214(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn33615(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33625(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33624(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn33667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, l, n, c, o, N, O, P, Q, b, q, R, S, T, f i
	var r, U, V, W, s, X, Y, Z, aa, ab, g, ac, t, w, e, x i
	var y, ad, ae, af, ag, ah, ai, z, aj, A, B, ak, C, E i
	var al, am, an, ao, ap, aq, ar, as j
	var at, au, F, av, aw, G, ax, ay, H, az, aA, K, L, aB d
	_, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ag, ah, ai, aj, ak
	h = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 6
	k = 16
	l = 24
	n = l3 + h*l
	al = *J(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(n+k)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = am
	c = l3 + h*56
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	o = 72
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = as
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = Fn33315(m, l5)
	a = m.M
	Q = Fn33316(m, l5)
	a = m.M
	b = Fn30039(m, l5, O, P, Q)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	T = Fn33316(m, l5)
	a = m.M
	f = Fn30039(m, l5, R, S, T)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	W = Fn33315(m, l5)
	a = m.M
	s = Fn30039(m, l5, U, V, W)
	a = m.M
	if f != s {
		goto a
	}
	X = *I(p.Add(a, v(u(l5))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn33316(m, l5)
	a = m.M
	aa = Fn33315(m, l5)
	a = m.M
	ab = Fn30039(m, l5, Y, Z, aa)
	a = m.M
	if ab*b != -1 {
		goto b
	}
	g = 1
	ac = base.B2i32(b == g)
	if b == g {
		goto c
	}
	t = g
d:
	*I(p.Add(a, v(u(l2))+96)) = t
	if b == g {
		goto e
	}
	w = 2
f:
	*I(p.Add(a, v(u(l2))+40)) = w
	return
a:
	if s*f == -1 {
		goto g
	}
	aj = base.B2i32(b == -1)
	if b == -1 {
		goto h
	}
	A = 2
i:
	*I(p.Add(a, v(u(l2))+96)) = A
	if b == -1 {
		goto j
	}
	B = 1
k:
	*I(p.Add(a, v(u(l2))+40)) = B
	return
b:
	if b != 0 {
		goto a
	}
	e = 2
	x = Fn33199(m, l0, e)
	a = m.M
	at = *D(p.Add(a, v(u(l2))+8))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = base.F64_sub(at, au)
	av = *D(p.Add(a, v(u(l2))+16))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	G = base.F64_sub(av, aw)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(F, F), base.F64_mul(G, G))
	y = Fn33199(m, l1, e)
	a = m.M
	ax = *D(p.Add(a, v(u(l2))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = base.F64_sub(ax, ay)
	az = *D(p.Add(a, v(u(l2))+16))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	K = base.F64_sub(az, aA)
	L = base.F64_add(base.F64_mul(H, H), base.F64_mul(K, K))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = L
	aB = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(aB, L) == 0 {
		goto l
	}
	ad = Fn33199(m, l1, 1)
	a = m.M
	ae = Fn33199(m, l1, e)
	a = m.M
	af = Fn33199(m, l0, e)
	a = m.M
m:
	z = 4
	*I(p.Add(a, v(u(l2))+96)) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	return
c:
	t = 2
	goto d
e:
	w = 1
	goto f
l:
	ag = Fn33199(m, l0, 1)
	a = m.M
	ah = Fn33199(m, l0, e)
	a = m.M
	ai = Fn33199(m, l1, e)
	a = m.M
	goto m
g:
	ak = base.B2i32(f == -1)
	if f == -1 {
		goto n
	}
	C = 2
o:
	*I(p.Add(a, v(u(l2))+96)) = C
	if f == -1 {
		goto p
	}
	E = 1
q:
	*I(p.Add(a, v(u(l2))+40)) = E
	return
h:
	A = 1
	goto i
j:
	B = 2
	goto k
n:
	C = 1
	goto o
p:
	E = 2
	goto q
}
func Fn33687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn33682(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33692(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33691(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, g, n, o, d, q, r, h, s, t, w i
	var e, f j
	k = 0
	l = m.G0
	c = l - 128
	m.G0 = c
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = e
	*J(p.Add(a, v(u(c))+80)) = e
	*I(p.Add(a, v(u(c))+64)) = 10841228
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
	*J(p.Add(a, v(u(c))+104)) = e
	g = 10841320
	*I(p.Add(a, v(u(c))+72)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(k)
	*I(p.Add(a, v(u(c))+96)) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = n
b:
	if d == o {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if q == r {
		goto d
	}
	f = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = f
	*J(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+8)) = 10841228
	*J(p.Add(a, v(u(c))+56)) = f
	*J(p.Add(a, v(u(c))+48)) = f
	h = 10841320
	*I(p.Add(a, v(u(c))+16)) = h
	*I(p.Add(a, v(u(c))+40)) = h
	Fn35144(m, d, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn35166(m, c+64, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	d = d + 20
	goto b
c:
	Fn35167(m, c+64, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 128
		return
	}
a:
	return
}
func Fn35371(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn35366(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35376(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35375(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn35586(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35596(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35595(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn35765(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35775(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35774(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn35931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, c, y, d, e, g, z, q, h, k, A, r, s, l, b i
	var B, t, C, n, D, E, o, w, F i
	var G, H, K, L j
	x = m.G0
	f = x - 32
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, u(l0)))
	if c == y {
		goto b
	}
	o = c
a:
	w = o + -4
	*I(p.Add(a, v(u(l0))+4)) = w
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = F
	m.G0 = f + 32
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(d) {
		goto c
	}
	g = 2
	z = base.I32_div_s((e-d)>>(uint(g)%32)+1, g)
	q = z << (uint(g) % 32)
	h = d - c
	k = d + q - h
	if d == c {
		r = d
		goto d
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, h)
e:
	A = *I(p.Add(a, v(u(l0))+8))
	r = A
d:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+8)) = r + q
	o = k
	goto a
c:
	s = 1
	if e == c {
		goto f
	}
	l = (e - c) >> (uint(s) % 32)
g:
	b = Fn35926(m, f+12, l, i(u(l+3)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35936(m, b, t, (C-t)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35935(m, b)
	a = m.M
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, D-n)
	a = m.M
i:
	E = *I(p.Add(a, v(u(l0))+4))
	o = E
	goto a
h:
	return
f:
	l = s
	goto g
}
func Fn38818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn38816(m, l0, l1, l2, l5)
	z = Fn38815(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn38815(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn38815(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn38825(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn38825(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn38825(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn38825(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn38834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 160
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
b:
	m.G0 = c + 160
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	goto a
d:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	goto a
}
func Fn39068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn39066(m, l0, l1, l2, l5)
	z = Fn39065(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn39065(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn39065(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn39075(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn39075(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn39075(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn39075(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn39084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, e, c, y, b, d, f, z, A, g, B, C, h, j, D, E i
	var k, F, G, l, n, H, J, o, q, K, L, r, s, N, O, t i
	var w, P, Q i
	x = m.G0
	e = 160
	c = x - e
	m.G0 = c
	y = m.G0
	b = y - e
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < f {
		goto c
	}
	if d != f {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if z < A {
		goto c
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if g < d {
		goto f
	}
	if g != d {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C <= B {
		goto a
	}
f:
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	h = *I(p.Add(a, v(u(l1))+104))
	j = *I(p.Add(a, v(u(l0))+104))
	if h < j {
		goto g
	}
	if h != j {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if E <= D {
		goto a
	}
g:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto h
	}
	if o != q {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if L <= K {
		goto b
	}
h:
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, v(u(l1))+104))
	if r < s {
		goto i
	}
	if r != s {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if O <= N {
		goto b
	}
i:
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, v(u(l0))+104))
	if t < w {
		goto j
	}
	if t != w {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Q <= P {
		goto b
	}
j:
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
b:
	m.G0 = c + 160
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if k < d {
		goto k
	}
	if k != d {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if G <= F {
		goto d
	}
k:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	goto a
d:
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
	l = *I(p.Add(a, v(u(l2))+104))
	n = *I(p.Add(a, v(u(l1))+104))
	if l < n {
		goto l
	}
	if l != n {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if J <= H {
		goto a
	}
l:
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	goto a
}
func Fn39701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn39699(m, l0, l1, l2, l5)
	z = Fn39698(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn39698(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn39698(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 36
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn39708(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 36
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn39708(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 36
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn39708(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 36
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn39708(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn39720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var w, g, a, x, b, y, z, A, B, h, j, k, C, D, E, c i
	var l, n, o, F, G, H, d, q, r, s, I, J, K, e, t, u i
	var v, L, M, N, f i
	_ = y
	w = m.G0
	g = 160
	a = w - g
	m.G0 = a
	x = m.G0
	b = x - g
	m.G0 = b
	y = Fn39718(m, l0, l1, l2, l5)
	z = Fn39717(m, l5, l3, l2)
	if z == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		A = Fn39717(m, l5, l2, l1)
		if A == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			B = Fn39717(m, l5, l1, l0)
			if B == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	h = 100
	j = l4 + h
	k = l3 + h
	C = Fn29683(m, j, k)
	if C == 0 {
		D = Fn29684(m, j, k)
		if D != 0 {
			E = Fn39727(m, l4, l3)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, a, l3, i(160))
		base.MemoryCopy(m, l3, l4, i(160))
		base.MemoryCopy(m, l4, a, i(160))
		l = 100
		n = l3 + l
		o = l2 + l
		F = Fn29683(m, n, o)
		if F == 0 {
			G = Fn29684(m, n, o)
			if G != 0 {
				H = Fn39727(m, l3, l2)
				d = H
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, a, l2, i(160))
			base.MemoryCopy(m, l2, l3, i(160))
			base.MemoryCopy(m, l3, a, i(160))
			q = 100
			r = l2 + q
			s = l1 + q
			I = Fn29683(m, r, s)
			if I == 0 {
				J = Fn29684(m, r, s)
				if J != 0 {
					K = Fn39727(m, l2, l1)
					e = K
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
				t = 100
				u = l1 + t
				v = l0 + t
				L = Fn29683(m, u, v)
				if L == 0 {
					M = Fn29684(m, u, v)
					if M != 0 {
						N = Fn39727(m, l1, l0)
						f = N
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f == 0 {
				} else {
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, l1, i(160))
					base.MemoryCopy(m, l1, a, i(160))
				}
			}
		}
	}
	m.G0 = a + 160
	return
}
func Fn40578(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var C, b, t, w, h, E, c, k, F, e, x, G, y, f, l, H i
	var g i
	var K, L j
	var N, O, P, Q, R, n, S, o, q, T, U, z, V, W, X, Y d
	var r, s, Z, aa, A, B d
	C = m.G0
	b = C - 64
	m.G0 = b
	t = 8
	w = b + 40
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = K
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = N
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = O
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = L
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = Q
	h = 16
	E = m.G0
	c = E - h
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b + h
	*I(p.Add(a, v(u(c))+8)) = b + 48
	Fn37553(m, c+t)
	a = m.M
	m.G0 = c + h
	k = 16
	F = m.G0
	e = F - k
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + k
	*I(p.Add(a, v(u(e))+8)) = b + 32
	Fn37553(m, e+8)
	a = m.M
	m.G0 = e + k
	R = *D(p.Add(a, v(u(b))+32))
	n = *D(p.Add(a, v(u(b))+48))
	S = *D(p.Add(a, u(w)))
	o = *D(p.Add(a, v(u(b))+56))
	q = base.F64_add(base.F64_mul(R, n), base.F64_mul(S, o))
	if base.F64_le(q, d(0)) == 0 {
		z = base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))
		if base.F64_le(z, q) == 0 {
			*D(p.Add(a, v(u(b))+8)) = base.F64_div(q, z)
			x = 8
			G = m.G0
			y = 16
			f = G - y
			m.G0 = f
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + x
			*I(p.Add(a, v(u(f))+8)) = b + 48
			Fn37554(m, f+x)
			a = m.M
			m.G0 = f + y
			l = 16
			H = m.G0
			g = H - l
			m.G0 = g
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
			*I(p.Add(a, v(u(g))+8)) = b + l
			Fn37555(m, g+8)
			a = m.M
			m.G0 = g + l
			X = *D(p.Add(a, v(u(b))+24))
			Y = *D(p.Add(a, v(u(b))+16))
			r = X
			s = Y
		} else {
			V = *D(p.Add(a, v(u(l2))+16))
			W = *D(p.Add(a, v(u(l2))+8))
			r = V
			s = W
		}
	} else {
		T = *D(p.Add(a, v(u(l1))+16))
		U = *D(p.Add(a, v(u(l1))+8))
		r = T
		s = U
	}
	Z = *D(p.Add(a, u(l0)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	m.G0 = b + 64
	A = base.F64_sub(aa, r)
	B = base.F64_sub(Z, s)
	return base.F64_add(base.F64_mul(A, A), base.F64_add(base.F64_mul(B, B), d(0)))
}
func Fn41851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, h, w, c, e, k, x, y, z, A, B i
	var C, l, f, n, E, F, G, H, J, K, L, N, O, P, o i
	var Q, R d
	var S, T j
	_, _ = E, H
	q = m.G0
	b = q - 32
	m.G0 = b
	if l4 == l5 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i))(m, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	w = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(w) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	k = 8
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = R
	x = *I(p.Add(a, u(l5)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = c + 24
	e = e + 1
	goto c
b:
	A = Fn41852(m, l0, l1, l2, l3, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	o = A
e:
	m.G0 = b + 32
	return o
a:
	return 0
d:
	C = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	if C != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(S)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891472
	n = 0
	*I(p.Add(a, u(f))) = n
	E = Fn9026(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	H = Fn9042(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = n
	goto e
f:
	Fn9045(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn41856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, h, w, c, e, k, x, y, z, A, B i
	var C, l, f, n, E, F, G, H, J, K, L, N, O, P, o i
	var Q, R d
	var S, T j
	_, _ = E, H
	q = m.G0
	b = q - 32
	m.G0 = b
	if l4 == l5 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i))(m, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	w = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(w) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	k = 8
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = R
	x = *I(p.Add(a, u(l5)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = c + 24
	e = e + 1
	goto c
b:
	A = Fn41854(m, l0, l1, l2, l3, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	o = A
e:
	m.G0 = b + 32
	return o
a:
	return 0
d:
	C = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	if C != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(S)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891572
	n = 0
	*I(p.Add(a, u(f))) = n
	E = Fn9026(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	H = Fn9042(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = n
	goto e
f:
	Fn9045(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn42266(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var W, c, X, n, K, Y, Z, aa, o, L, ab, S, T, ac, q, N i
	var ad, ae, r, O, af, w, ag, ah, ai, aj, ak, al, s, P, am i
	var Q, t, an, x, y, ao, ap, aq, ar, f, as, at, au, z, A, av d
	var aw, ax, ay, g, b, az, B, C, aA, aB, aC, aD, h, aE, E, F d
	var aF, aG, aH, aI, k, U, V, e, R, aJ, aK, aL, G, H, aM, aN d
	var aO, aP, l, aQ d
	var aR j
	_, _ = aj, ak
	W = m.G0
	c = W - 32
	m.G0 = c
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	t = *D(p.Add(a, u(l0)))
	if base.F64_ne(t, d(0)) != 0 {
		goto h
	}
	if base.F64_eq(Q, d(1)) != 0 {
		e = l2
		R = t
		goto g
	}
	X = m.G0
	n = X - 16
	m.G0 = n
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto i
	}
	if u(K) < 1045430272 {
		f = l2
		goto a
	}
	an = Fn11985(m, l2, d(0), 0)
	a = m.M
	f = an
a:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_mul(f, Q)
	as = Fn42012(m, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	at = *D(p.Add(a, u(l0)))
	e = as
	R = at
g:
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	al = m.G0
	s = al - 16
	m.G0 = s
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto j
	}
	if u(P) < 1044816030 {
		l = d(1)
		goto b
	}
	aL = Fn11982(m, e, d(0))
	a = m.M
	l = aL
b:
	m.G0 = s + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(base.F64_add(R, l), base.F64_mul(aK, aJ))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(e, aQ)
	m.G0 = c + 32
	return
h:
	aa = m.G0
	o = aa - 16
	m.G0 = o
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto k
	}
	if u(L) < 1045430272 {
		g = l2
		goto c
	}
	au = Fn11985(m, l2, d(0), 0)
	a = m.M
	g = au
c:
	m.G0 = o + 16
	b = l2
	S = -9
l:
	T = S + 1
	if T == 0 {
		goto m
	}
	ac = m.G0
	q = ac - 16
	m.G0 = q
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto n
	}
	if u(N) < 1044816030 {
		h = d(1)
		goto d
	}
	az = Fn11982(m, b, d(0))
	a = m.M
	h = az
d:
	m.G0 = q + 16
	ae = m.G0
	r = ae - 16
	m.G0 = r
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto o
	}
	if u(O) < 1045430272 {
		k = b
		goto e
	}
	aE = Fn11985(m, b, d(0), 0)
	a = m.M
	k = aE
e:
	m.G0 = r + 16
	U = base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(t, b), k), base.F64_mul(g, Q)), base.F64_add(t, h))
	V = base.F64_sub(b, U)
	if base.F64_lt(base.F64_abs(U), d(1e-07)) != 0 {
		e = V
		R = t
		goto g
	}
	b = V
	S = T
	goto l
i:
	if !(u(K) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto a
	}
	Y = Fn11984(m, l2, n)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	y = *D(p.Add(a, u(n)))
	switch Y & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ao = Fn11985(m, y, x, 1)
	a = m.M
	f = ao
	goto a
r:
	ar = Fn11982(m, y, x)
	a = m.M
	f = base.F64_neg(ar)
	goto a
q:
	aq = Fn11985(m, y, x, 1)
	a = m.M
	f = base.F64_neg(aq)
	goto a
p:
	ap = Fn11982(m, y, x)
	a = m.M
	f = ap
	goto a
f:
	return
k:
	if !(u(L) < 2146435072) {
		g = base.F64_sub(l2, l2)
		goto c
	}
	ab = Fn11984(m, l2, o)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	A = *D(p.Add(a, u(o)))
	switch ab & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	av = Fn11985(m, A, z, 1)
	a = m.M
	g = av
	goto c
u:
	ay = Fn11982(m, A, z)
	a = m.M
	g = base.F64_neg(ay)
	goto c
t:
	ax = Fn11985(m, A, z, 1)
	a = m.M
	g = base.F64_neg(ax)
	goto c
s:
	aw = Fn11982(m, A, z)
	a = m.M
	g = aw
	goto c
m:
	w = Fn41819(m, c+16, -20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 429496729743
	*I(p.Add(a, v(u(c))+4)) = 574567
	*I(p.Add(a, u(c))) = 242063
	Fn41820(m, w, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if !(u(N) < 2146435072) {
		h = base.F64_sub(b, b)
		goto d
	}
	ad = Fn11984(m, b, q)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch ad & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aA = Fn11982(m, C, B)
	a = m.M
	h = aA
	goto d
y:
	aD = Fn11985(m, C, B, 1)
	a = m.M
	h = aD
	goto d
x:
	aC = Fn11982(m, C, B)
	a = m.M
	h = base.F64_neg(aC)
	goto d
w:
	aB = Fn11985(m, C, B, 1)
	a = m.M
	h = base.F64_neg(aB)
	goto d
o:
	if !(u(O) < 2146435072) {
		k = base.F64_sub(b, b)
		goto e
	}
	af = Fn11984(m, b, r)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	F = *D(p.Add(a, u(r)))
	switch af & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aF = Fn11985(m, F, E, 1)
	a = m.M
	k = aF
	goto e
B:
	aI = Fn11982(m, F, E)
	a = m.M
	k = base.F64_neg(aI)
	goto e
A:
	aH = Fn11985(m, F, E, 1)
	a = m.M
	k = base.F64_neg(aH)
	goto e
z:
	aG = Fn11982(m, F, E)
	a = m.M
	k = aG
	goto e
v:
	ai = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	aj = Fn8971(m, w+8)
	a = m.M
	ak = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto f
j:
	if !(u(P) < 2146435072) {
		l = base.F64_sub(e, e)
		goto b
	}
	am = Fn11984(m, e, s)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	H = *D(p.Add(a, u(s)))
	switch am & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	aM = Fn11982(m, H, G)
	a = m.M
	l = aM
	goto b
E:
	aP = Fn11985(m, H, G, 1)
	a = m.M
	l = aP
	goto b
D:
	aO = Fn11982(m, H, G)
	a = m.M
	l = base.F64_neg(aO)
	goto b
C:
	aN = Fn11985(m, H, G, 1)
	a = m.M
	l = base.F64_neg(aN)
	goto b
}
func Fn43860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, c, h, A, j, k, e, l, n, o, q, b, B, C, r i
	var s, D, E, t, f, w, g, x, F, G, H, J, y, K i
	_ = H
	z = m.G0
	d = z - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(h) <= u(c) {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = A
	y = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = y
	m.G0 = d + 32
	return
d:
	Fn43863(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *I(p.Add(a, u(l0)))
	k = (c - j) >> 2
	e = k + 1
	if 1073741824 <= u(e) {
		goto d
	}
	l = h - j
	n = l >> 1
	if u(e) < u(n) {
		goto e
	}
	o = e
f:
	if u(l) < 2147483644 {
		goto g
	}
	q = 1073741823
h:
	b = Fn43861(m, d+12, q, k, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = 0
	*I(p.Add(a, u(l1))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = C
	*I(p.Add(a, v(u(b))+8)) = s + 4
	D = *I(p.Add(a, v(u(b))+4))
	E = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	f = E - t
	w = D - f
	if f == r {
		goto i
	}
	base.MemoryCopy(m, w, t, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = w
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = x
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(b))+12)) = F
	*I(p.Add(a, u(b))) = g
	H = Fn43862(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = x
	goto c
e:
	o = n
	goto f
g:
	q = o
	goto h
a:
	return
}
func Fn43873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, C, h, D, E, F, G, H, j, J, k, l, n, o, q i
	var f, r, e, s, t, d, w, x, K, g, L, N, O, P, Q, y i
	var R, S, z i
	_, _ = E, O
	A = m.G0
	c = A - 160
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if C != 1 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	D = h ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(D)
	if h != 0 {
		goto e
	}
	E = Fn7950(m, l0+52, 271173, 100)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	m.G0 = c + 160
	return
e:
	G = 0
	*B(p.Add(a, v(u(l0))+48)) = b(G)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if H != 0 {
		goto a
	}
	j = c + 16
	base.MemoryFill(m, j, i(0), i(128))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = J
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	n = l + k
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, j, l1+104, n)
f:
	o = l0 + 140
	q = c + 4
	f = l0 + 144
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if r == 0 {
		goto c
	}
	e = r
	s = f
g:
	t = Fn28424(m, e+16, q)
	a = m.M
	if t != 0 {
		goto h
	}
	d = e
i:
	if t != 0 {
		goto j
	}
	w = 0
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	if x != 0 {
		e = x
		s = d
		goto g
	}
	if d == f {
		goto c
	}
	K = Fn28424(m, q, d+16)
	a = m.M
	if K == 0 {
		g = d
		goto l
	}
c:
	g = f
l:
	if g == l0+144 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	if L != 1 {
		goto d
	}
	N = 1
	*B(p.Add(a, v(u(l0))+49)) = b(N)
	O = Fn7950(m, l0+52, 967551, 41)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto a
	}
b:
	return
d:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	y = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = y
	Fn14837(m, c+152, o, y, 9958345, c+148, c+147)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	if Q != 0 {
		goto m
	}
	z = 1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 156, 4))) = z
	goto a
h:
	d = s
	goto i
j:
	w = 4
	goto k
m:
	z = 2
	goto n
}
func Fn43999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, b, c, k, l, n, o, q, e, r, s, t, w, x, y i
	var z, f, A, B, C, D, E, F, G, H, g, K, L, N i
	var O, P j
	_, _, _ = l, w, F
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	c = Fn44000(m, l0, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, u(c))) = 11000608
	*I(p.Add(a, v(u(c))+64)) = l2
	l = Fn43822(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 11000756
	*I(p.Add(a, v(u(b))+20)) = 18215
	*I(p.Add(a, v(u(b))+12)) = c
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, c, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+24))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if g == 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(b))+12))
	m.T0[g].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	m.G0 = b + 32
	return c
a:
	return 0
b:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c + 68
	Fn43817(m, b+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn43818(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
c:
	y = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if f == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(b))+12))
	m.T0[f].(func(*base.Module, i))(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, c, r, s, t, d, e, w, x, y, z, A, h, C i
	var D, E, F, G, k, H, J, K, L, N, l, O, P, Q, R, S i
	var f, T, U, W, g, X, Y, Z, aa i
	var ab j
	_, _, _, _ = E, K, Q, ab
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 104, 1))))
	if q&1 == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2440, 4)))
	*I(p.Add(a, v(u(c))+2440)) = r + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6208, 4)))
	ab = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s&63*1680, i(17711320), 8))), base.Ui64(j(1))))
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 5
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	w = *I(p.Add(a, v(u(l0))+20))
	if w == 1 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 320, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 14 {
		f = e
		goto e
	}
d:
	*I(p.Add(a, v(u(d))+4)) = 40
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 972, 4))) = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 260, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, h, 25)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+136))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 260, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, k, 36)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+136))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 260, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l, 33)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+136))
	f = S
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	*I(p.Add(a, v(u(f))+168)) = T
	U = Fn44214(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+136))
	if U != 0 {
		goto f
	}
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1701, 1))) = b(X)
b:
	Fn44209(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		return 0
	}
a:
	return 0
f:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1701, 1))) = b(Y)
	Fn28162(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn44308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, c, x, y, z, A, C, D, E, F, G, H, J, K, L i
	var N, O, j, P, Q, R, T, U, V, W, f, g, d, l, h, X i
	var n, Y, o, q, Z, aa, ab, ac, ad, r, ae, s, af, e i
	_ = C
	t = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18385180, 1))))
	if x != 1 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18385184, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 1639, 1))))
	if -1 < z {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	C = Fn43617(m, 18376512, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 32
	return e
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	F = Fn44833(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch F {
	default:
	case 1:
		goto e
	case 2:
		e = t
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+168))
	J = Fn44835(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+168))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 600, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = j + 76
	m.T0[N].(func(*base.Module, i, i, i, i, i))(m, l1, 1, P, 1489935, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *I(p.Add(a, v(u(l0))+168))
		T = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(R)), 6330, 1))) = b(T)
		e = -1
		goto b
	}
a:
	return 0
f:
	U = *I(p.Add(a, v(u(l0))+168))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 1756, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	f = 13119
	g = 0
	d = -40
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
	if f < h {
		goto d
	}
	if l+h <= f {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	n = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+(f-h)<<(uint(n)%32)+g<<(uint(n)%32))), 0, 4)))
	q = Y
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = *I(p.Add(a, v(u(l0))+92))
	ac = *I(p.Add(a, v(u(l0))+96))
	ad = *I(p.Add(a, v(u(l0))+100))
	if ad != 0 {
		goto i
	}
	r = 1017468
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = r
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 11002864, 4)))
	*I(p.Add(a, v(u(c))+16)) = ae
	s = 1
	m.T0[aa].(func(*base.Module, i, i, i, i, i))(m, l1, s, 13119, q, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = s
	goto b
k:
	q = 433701
	goto h
d:
	o = d + 4
	if o != 0 {
		g = l + g
		d = o
		goto g
	}
	goto k
i:
	r = ac
	goto j
}
func Fn44361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, z, c, d, A, g, C, D, E, F, G, q, H, h, K, r i
	var L, N, O, P, Q, s, R, S, t, k, e, l, T, U, w, V i
	var W, x, n, X, Y, Z, aa, y i
	var f, ab j
	_, _, _, _ = L, P, T, Z
	o = 0
	z = m.G0
	c = z - 160
	m.G0 = c
	d = Fn44939(m, c+96, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = f
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = g
	*I(p.Add(a, u(c))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = f
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+36)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = f
	*J(p.Add(a, v(u(c))+76)) = f
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	E = *I(p.Add(a, v(u(l0))+92))
	F = Fn44935(m, c, D, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		e = 0
		l = o
		goto c
	}
	q = Fn44924(m, c, 11013292)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	h = Fn52206(m, q+1, 16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	r = 0
	e = r
	l = r
c:
	T = Fn44910(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn44942(m, d+48, V)
	a = m.M
	W = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, W)
	a = m.M
	x = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = w
	if x == w {
		goto e
	}
	Fn9058(m, x)
	a = m.M
e:
	n = *I(p.Add(a, v(u(d))+4))
	if n == 0 {
		goto f
	}
	*I(p.Add(a, v(u(d))+8)) = n
	Fn9058(m, n)
	a = m.M
f:
	if e != 0 {
		goto g
	}
	y = 1
h:
	m.G0 = c + 160
	return y
a:
	return 0
b:
	O = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn44910(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn44942(m, d+48, R)
	a = m.M
	S = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, S)
	a = m.M
	t = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = s
	if t == s {
		goto i
	}
	Fn9058(m, t)
	a = m.M
i:
	k = *I(p.Add(a, v(u(d))+4))
	if k == 0 {
		goto j
	}
	*I(p.Add(a, v(u(d))+8)) = k
	Fn9058(m, k)
	a = m.M
j:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
d:
	L = Fn44925(m, c, h, 0, 11013292)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = h
	l = q
	goto c
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l1, e, l, 15060140)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9058(m, e)
	a = m.M
	y = 0
	goto h
}
func Fn44991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, c, au, av, aw, ax, ay, az, L, aA, aB, aC, t, aD, w, b i
	var N, O, x, y, e, P, z, aE, f, A, h, B, Q, aF, aG, R i
	var S, T, U, C, aH, g, aI, aJ, aK, aL, V, aM, W, aN, X, aO i
	var aP, Y, D, Z, aa, ab, l, E, aQ, n, aR, ac, aS, ad, aT, aU i
	var aV, ae, aW, aX, aY, af, F, ag, ah, ai, o, G, aZ, q, a0, aj i
	var a1, ak, a2, a3, a4, al, a5, a6, a7, am, H, an, ao, ap, r, K i
	var a8, s, a9, aq, ba, ar, bb, bc, bd, as, be, bf, d i
	var bg j
	_, _, _, _, _, _ = aR, aX, a0, a6, a9, bf
	at = m.G0
	c = at - 48
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	av = Fn44930(m, au+72, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 371837
	Fn52178(m, 3546, 0, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = 2
b:
	m.G0 = c + 48
	return d
e:
	L = l0 + 168
	aA = Fn44932(m, L, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 973229
	Fn52178(m, 3546, 0, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = 2
	goto b
i:
	ay = *I(p.Add(a, k[9]))
	Fn44921(m, l1, ay+72)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto e
	}
a:
	return 0
j:
	t = 0
	aD = m.G0
	w = aD - 32
	m.G0 = w
	b = Fn27698(m, w+8, l0+456)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if N == t {
		g = t
		goto c
	}
	O = *I(p.Add(a, v(u(b))+4))
	if O == 0 {
		g = t
		goto c
	}
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, u(b)))
	e = O
	P = N
k:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	z = Fn44922(m, l1, e, bg)
	a = m.M
	if z != 0 {
		goto d
	}
	if x < e {
		goto d
	}
	aE = *I(p.Add(a, v(u(b))+16))
	f = e
	A = e << 2
	h = aE
l:
	if h != 0 {
		goto m
	}
	B = f + 1
	*I(p.Add(a, v(u(b))+4)) = B
	Q = 0
	if x <= f {
		U = Q
		goto n
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	aG = *I(p.Add(a, v(u(y))+8))
	if aG < 0 {
		goto o
	}
	R = y + 12
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+A)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = T
	U = T
n:
	if x+1 != B {
		f = B
		A = A + 4
		h = U
		goto l
	}
	g = Q
c:
	m.G0 = w + 32
	if g == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 982588
	Fn52178(m, 3546, 0, c+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = 2
	goto b
q:
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 17711084, 4)))
	aK = Fn44890(m, aJ, l1, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		d = 2
		goto b
	}
	V = Fn44920(m, l0+264, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if V != 0 {
		d = V
		goto b
	}
	W = Fn44920(m, l0+72, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if W != 0 {
		d = W
		goto b
	}
	X = Fn44920(m, L, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if X != 0 {
		d = X
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	Y = *I(p.Add(a, v(u(l1))+40))
	if Y < 0 {
		goto r
	}
	D = Y
s:
	if D < 1 {
		goto t
	}
	Z = l1 + 44
	aa = 0
	ab = aa
	l = aa
u:
	E = ab + 1
	aQ = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, v(u(l1))+40))
	aR = base.B2i32(n < 0)
	if n < 0 {
		goto v
	}
	ac = n
w:
	if ac < E {
		goto f
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if n < 0 {
		goto x
	}
	ad = Z
y:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ad+l)), 0, 4)))
	if aT == 0 {
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aV = *I(p.Add(a, v(u(l0))+36))
	if aV < 0 {
		goto z
	}
	ae = l0 + 40
A:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ae+l+4)), 0, 4)))
	aX = Fn9546(m, aW)
	a = m.M
f:
	if D != E {
		ab = E
		l = l + 4
		goto u
	}
t:
	aY = *I(p.Add(a, v(u(l1))+48))
	af = *I(p.Add(a, v(u(l1))+40))
	if af < 0 {
		goto B
	}
	F = af
C:
	if F < 1 {
		goto D
	}
	ag = l1 + 44
	ah = 0
	ai = ah
	o = ah
E:
	G = ai + 1
	aZ = *I(p.Add(a, v(u(l1))+48))
	q = *I(p.Add(a, v(u(l1))+40))
	a0 = base.B2i32(q < 0)
	if q < 0 {
		goto F
	}
	aj = q
G:
	if aj < G {
		goto g
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if q < 0 {
		goto H
	}
	ak = ag
I:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+o)), 0, 4)))
	if a2 == 0 {
		goto g
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	a4 = *I(p.Add(a, v(u(l0))+36))
	if a4 < 0 {
		goto J
	}
	al = l0 + 40
K:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(al+o+4)), 0, 4)))
	a6 = Fn9514(m, a5+28)
	a = m.M
g:
	if F != G {
		ai = G
		o = o + 4
		goto E
	}
D:
	a7 = *I(p.Add(a, v(u(l1))+48))
	am = *I(p.Add(a, v(u(l1))+40))
	if am < 0 {
		goto L
	}
	H = am
M:
	if H < 1 {
		goto N
	}
	an = l1 + 44
	ao = 0
	ap = ao
	r = ao
O:
	K = ap + 1
	a8 = *I(p.Add(a, v(u(l1))+48))
	s = *I(p.Add(a, v(u(l1))+40))
	a9 = base.B2i32(s < 0)
	if s < 0 {
		goto P
	}
	aq = s
Q:
	if aq < K {
		goto h
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if s < 0 {
		goto R
	}
	ar = an
S:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ar+r)), 0, 4)))
	if bb == 0 {
		goto h
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	bd = *I(p.Add(a, v(u(l0))+36))
	if bd < 0 {
		goto T
	}
	as = l0 + 40
U:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(as+r+4)), 0, 4)))
	bf = Fn9550(m, be)
	a = m.M
h:
	if H != K {
		ap = K
		r = r + 4
		goto O
	}
N:
	d = 0
	goto b
d:
	g = z
	goto c
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(b))+20)) = C
	aH = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(b))+16)) = aH
	if C == 0 {
		goto d
	}
	if f != 0 {
		e = f
		P = C
		goto k
	}
	g = z
	goto c
o:
	R = aF
	goto p
r:
	D = aP
	goto s
v:
	ac = aQ
	goto w
x:
	ad = aS
	goto y
z:
	ae = aU
	goto A
B:
	F = aY
	goto C
F:
	aj = aZ
	goto G
H:
	ak = a1
	goto I
J:
	al = a3
	goto K
L:
	H = a7
	goto M
P:
	aq = a8
	goto Q
R:
	ar = ba
	goto S
T:
	as = bc
	goto U
}
func Fn45249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, q, c, r, s, t, w, x, y, h, z, A, l, C, D, E i
	var F, G, J, K, L, n, N, O, P, e, Q, R, S, T, U, W i
	var X, Y, Z, f, aa, ab, ac, ad, ae, o, af, d i
	var ag j
	_, _, _, _, _, _, _ = D, F, Q, Z, ad, ae, ag
	g = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2416, 4)))
	*I(p.Add(a, v(u(l0))+2416)) = r + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	ag = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s&63*1680, i(17711216), 8))), base.Ui64(j(1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818736, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6335, 1))) = b(t)
	w = Fn15245(m, l0, 524288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = g
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6592, 4)))
	if y != 0 {
		goto d
	}
	h = l0 + 6592
	z = Fn45232(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = Fn45236(m, c+16, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn45237(m, h, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn24085(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	J = Fn45238(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = g
		goto b
	}
d:
	if u(l2) < 10 {
		goto e
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	n = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 4)))
	*I(p.Add(a, v(u(l0))+v(k[10]))) = N
	Fn45250(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+v(k[11])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	e = l1 + 10
	*I(p.Add(a, u(c))) = e
	Q = Fn16042(m, 17823484, l0, P, 452076, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = Fn9478(m, e)
	a = m.M
	U = Fn52155(m, S, e, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn45251(m, l0, U, base.I64_extend_i32_u(n), 0, L)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+v(k[10])))
	if Y == 0 {
		goto f
	}
	Z = Fn9546(m, 17711184)
	a = m.M
	f = Fn45246(m, 18381576, l0+4512)
	a = m.M
	if f == 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 400, 4)))
	ac = *I(p.Add(a, v(u(l0))+v(k[12])))
	if ab != ac {
		goto c
	}
	ad = Fn45247(m, 18381576, f)
	a = m.M
c:
	ae = Fn9550(m, 17711184)
	a = m.M
f:
	d = 1
b:
	m.G0 = c + 32
	return d
a:
	return 0
e:
	o = 0
	Fn52178(m, 1835, o, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn45379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, h, k, N, e, l, n, O, o, q, r, s, P, t, w i
	var x, y, z, A, C, D, E, Q, R, S, F, G, f, T, H, K i
	var L i
	var U, g, V, W, X, Y, Z j
	if l1 == l2 {
		goto a
	}
	d = l3
	c = l1
b:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
	h = 8
	k = c + h
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 4))) = N
	g = 0
	*J(p.Add(a, u(c))) = g
	e = 0
	*I(p.Add(a, u(k))) = e
	l = 20
	n = c + l
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4))) = O
	o = 12
	q = c + o
	V = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = V
	*J(p.Add(a, u(q))) = g
	*I(p.Add(a, u(n))) = e
	r = 32
	s = c + r
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 4))) = P
	t = 24
	w = c + t
	W = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 8))) = W
	*J(p.Add(a, u(w))) = g
	*I(p.Add(a, u(s))) = e
	x = 64
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 1))) = b(y)
	z = 40
	A = c + z
	C = d + z
	if y != 1 {
		goto c
	}
	D = 44
	E = c + D
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = R
	S = 1
	*B(p.Add(a, u(E))) = b(S)
d:
	F = 72
	G = c + F
	if G != l2 {
		d = d + F
		c = G
		goto b
	}
	f = l1
e:
	Fn45324(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	H = f + 72
	if H != l2 {
		f = H
		goto e
	}
a:
	return
c:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = X
	K = 54
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 8))) = Y
	L = 48
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 8))) = Z
	goto d
f:
	return
}
func Fn45538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, k, l, n, o, d, q, r, s, t, w, e, x, y i
	var z, A, B, C, D, E, F, G, H, K, L, N, O, f, g i
	var P, Q, R, T, U j
	b = m.G0
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if h < 0 {
		goto b
	}
	P = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = P
	c = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = k
c:
	d = l0 + 12
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if q < 0 {
		goto d
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Q
	f = 20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = r
e:
	e = l0 + 24
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if x < 0 {
		goto f
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = R
	g = 32
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = y
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = O
	return l0
b:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
h:
	return 0
a:
	G = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto h
d:
	s = *I(p.Add(a, v(u(l1))+12))
	t = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, d, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	z = *I(p.Add(a, v(u(l1))+24))
	A = *I(p.Add(a, v(u(l1))+28))
	Fn7948(m, e, z, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto g
	}
	C = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn45555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, c, g, h, k, l, n, d, o, q, r, s, t, w, e i
	var x, y, z, A, B, C, D, E, F, G, H, K, L i
	var N, O, P, Q, R j
	b = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	c = l0 + 4
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if g < 0 {
		goto b
	}
	N = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 4))) = h
c:
	d = l0 + 16
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if o < 0 {
		goto d
	}
	O = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = O
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = q
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = w
	e = l0 + 32
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if x < 0 {
		goto f
	}
	P = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = y
	return l0
b:
	k = *I(p.Add(a, u(l2)))
	l = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
g:
	return 0
h:
	return l0
a:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto g
d:
	r = *I(p.Add(a, u(l3)))
	s = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, d, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	z = *I(p.Add(a, u(l5)))
	A = *I(p.Add(a, v(u(l5))+4))
	Fn7948(m, e, z, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto h
	}
	C = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn45768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, z, A, C, D, E, F, G, H, n, d, K, o, L, N, f i
	var q, r, O, b, g, e, s, P, Q, t, R, S, T, h, V, j i
	var c, w, l, x, W i
	_, _ = N, W
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if y != 64 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 64, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l3)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 60, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 14904, 4)))
	d = n + 1740
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if K&15 != 0 {
		goto d
	}
	o = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if L == o {
		goto e
	}
d:
	N = Fn9547(m, d, 0)
	a = m.M
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1492, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	if q == 0 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(f))+52)) = r
	O = *I(p.Add(a, v(u(l1))+v(k[10])))
	b = q
	g = r
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 192, 4)))
	t = P + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 4)))
	if O != R {
		goto c
	}
	S = *I(p.Add(a, v(u(l1))+1712))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	if S != T {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == 0 {
		j = e
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = e
	V = *I(p.Add(a, v(u(b))+8))
	j = V
h:
	if j == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = h
i:
	*J(p.Add(a, v(u(b))+8)) = 0
	c = b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
	w = *I(p.Add(a, v(u(c))+8))
	if w != 0 {
		c = w
		goto j
	}
	l = *I(p.Add(a, v(u(l1))+52))
	if l == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c
k:
	*I(p.Add(a, v(u(l1))+52)) = b
	*I(p.Add(a, v(u(c))+8)) = l
	x = g
l:
	if e != 0 {
		b = e
		g = x
		goto g
	}
f:
	W = Fn9550(m, d)
	a = m.M
a:
	return
b:
	return
c:
	if g&1 != 0 {
		goto m
	}
	*I(p.Add(a, v(u(f))+52)) = b
m:
	x = 1
	goto l
}
func Fn46336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, b, h, k, l, d, n, e, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, T, V, W, X, Y, Z, aa i
	var ab, ac, ad, f, ae j
	g = m.G0
	c = g - 16
	m.G0 = c
	b = Fn46434(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	d = Fn11138(m, c+4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = b + l
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, e, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, u(d)))
	Fn9058(m, y)
	a = m.M
d:
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 68, 4)))
	m.T0[A].(func(*base.Module, i, j))(m, b, ac)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 76, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, b, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4528, 8)))
	f = Fn46674(m, ad)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 92, 4)))
	m.T0[H].(func(*base.Module, i, j))(m, b, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 100, 4)))
	m.T0[N].(func(*base.Module, i, j))(m, b, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+1028))
	Q = Fn46911(m, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	m.T0[Z].(func(*base.Module, i))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = c + 16
		return Q
	}
b:
	return 0
a:
	T = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	m.T0[W].(func(*base.Module, i))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto b
c:
	s = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(d)))
	Fn9058(m, w)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn46340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, n, o, q, e, d, r, s, t, w, f, x, y, z i
	var A, C, D, E, F, G, H, J, g, K, L, N, O, P, Q, R i
	var h, S, T, U, V, W i
	var X, Y j
	_, _, _ = F, P, V
	k = m.G0
	c = k - 800
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = Fn16374(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = 0
	d = Fn11099(m, l2, l, n, o, e, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 336, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	f = 766
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = f
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+12)) = c + 32
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 216, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, d, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(c))+12))
	E = *I(p.Add(a, v(u(c))+16))
	F = Fn18321(m, l0, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	R = i(*B(p.Add(a, v(u(c))+28)))
	if R != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	S = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, S)
	a = m.M
e:
	T = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = c + 800
	return
c:
	L = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
d:
	H = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if J != 1 {
		goto f
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
f:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto c
}
func Fn50716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C, E, F d
	var G, H, J, K, L, N, O, P, Q, R, S, T, U, V, W, X d
	var Y, Z, aa, ab, ac, ad d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1042 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if base.F64_ne(B, C) != 0 {
		b = c
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	if base.F64_ne(E, F) != 0 {
		b = c
		goto a
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	if base.F64_ne(G, H) != 0 {
		b = c
		goto a
	}
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	if base.F64_ne(J, K) != 0 {
		b = c
		goto a
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
	if base.F64_ne(L, N) != 0 {
		b = c
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 8)))
	if base.F64_ne(O, P) != 0 {
		b = c
		goto a
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
	if base.F64_ne(Q, R) != 0 {
		b = c
		goto a
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	if base.F64_ne(S, T) != 0 {
		b = c
		goto a
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 8)))
	if base.F64_ne(U, V) != 0 {
		b = c
		goto a
	}
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
	if base.F64_ne(W, X) != 0 {
		b = c
		goto a
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 8)))
	if base.F64_ne(Y, Z) != 0 {
		b = c
		goto a
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	if base.F64_ne(aa, ab) != 0 {
		b = c
		goto a
	}
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 8)))
	b = base.F64_eq(ac, ad)
a:
	return b
b:
	return 0
}
func Fn50718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C, E, F d
	var G, H, J, K, L, N, O, P, Q, R, S, T, U, V, W, X d
	var Y, Z, aa, ab, ac, ad d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1043 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if base.F64_ne(B, C) != 0 {
		b = c
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	if base.F64_ne(E, F) != 0 {
		b = c
		goto a
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	if base.F64_ne(G, H) != 0 {
		b = c
		goto a
	}
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	if base.F64_ne(J, K) != 0 {
		b = c
		goto a
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
	if base.F64_ne(L, N) != 0 {
		b = c
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 8)))
	if base.F64_ne(O, P) != 0 {
		b = c
		goto a
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
	if base.F64_ne(Q, R) != 0 {
		b = c
		goto a
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	if base.F64_ne(S, T) != 0 {
		b = c
		goto a
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 8)))
	if base.F64_ne(U, V) != 0 {
		b = c
		goto a
	}
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
	if base.F64_ne(W, X) != 0 {
		b = c
		goto a
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 8)))
	if base.F64_ne(Y, Z) != 0 {
		b = c
		goto a
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	if base.F64_ne(aa, ab) != 0 {
		b = c
		goto a
	}
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 8)))
	b = base.F64_eq(ac, ad)
a:
	return b
b:
	return 0
}
func Fn51826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, k, l, n, o, q, c, r, s, t, w, x, e, y, z i
	var A, B, C, D, E, F, G, H, K, f, g, h i
	var L, N, O, P, Q j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11110460
	*I(p.Add(a, u(l0))) = 11110344
	b = l0 + 8
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if k < 0 {
		goto b
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = L
	f = 16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = l
c:
	c = l0 + 20
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	if r < 0 {
		goto d
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	g = 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = s
e:
	e = l0 + 32
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if y < 0 {
		goto f
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	h = 40
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = z
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l2
	return l0
b:
	n = *I(p.Add(a, v(u(l1))+8))
	o = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, n, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
h:
	return 0
a:
	G = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, K)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto h
d:
	t = *I(p.Add(a, v(u(l1))+20))
	w = *I(p.Add(a, v(u(l1))+24))
	Fn16351(m, c, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	A = *I(p.Add(a, v(u(l1))+32))
	B = *I(p.Add(a, v(u(l1))+36))
	Fn16351(m, e, A, B)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto g
	}
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, F)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn51856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, k, l, n, o, q, c, r, s, t, w, x, e, y, z i
	var A, B, C, D, E, F, G, H, K, f, g, h i
	var L, N, O, P, Q j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11110744
	*I(p.Add(a, u(l0))) = 11110628
	b = l0 + 8
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if k < 0 {
		goto b
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = L
	f = 16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = l
c:
	c = l0 + 20
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	if r < 0 {
		goto d
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	g = 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = s
e:
	e = l0 + 32
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if y < 0 {
		goto f
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
	h = 40
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = z
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l2
	return l0
b:
	n = *I(p.Add(a, v(u(l1))+8))
	o = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, n, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
h:
	return 0
a:
	G = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, K)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto h
d:
	t = *I(p.Add(a, v(u(l1))+20))
	w = *I(p.Add(a, v(u(l1))+24))
	Fn16351(m, c, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	A = *I(p.Add(a, v(u(l1))+32))
	B = *I(p.Add(a, v(u(l1))+36))
	Fn16351(m, e, A, B)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto g
	}
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, F)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn52215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, C, d, D, E, F, q, G, l, f, H, J, K, e i
	var L, r, N, h, n, o, s, t, O, P, Q, R, g, w, T, x i
	var U, y, V, W, X, Y, Z, aa, ab, ac i
	var ad j
	_ = P
	z = m.G0
	c = z - 160
	m.G0 = c
	A = Fn52187(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = Fn9646(m, c+20, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn52186(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = m.G4
f:
	q = Fn9118(m, l0)
	a = m.M
	if q != 0 {
		goto g
	}
	l = 0
h:
	if l != -1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if f == 27 {
		goto f
	}
	H = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(H+496)), 0, 4))) = f
	if l1&24 == 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	e = c + 32
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(L)
	r = f + -120
	if 89 < u(r) {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 11141184, 4)))
	h = e
	n = N
	o = 127
j:
	if o == 0 {
		goto k
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(s)
	t = 1
	if s != 0 {
		h = h + t
		n = n + t
		o = o + -1
		goto j
	}
d:
	Q = i(*B(p.Add(a, u(e))))
	if Q == 0 {
		goto l
	}
	R = Fn9471(m, e, 276951)
	a = m.M
	if R != 0 {
		goto e
	}
l:
	g = 0
m:
	w = e + g
	if 127 == g {
		goto n
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[13]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(T)
	x = g + 1
	if x != 14 {
		g = x
		goto m
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = f
	if K < 0 {
		goto o
	}
	y = d
p:
	*I(p.Add(a, u(c))) = y
	Fn52178(m, 4, 0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aa {
		goto q
	}
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
q:
	m.G0 = c + 160
	return l
a:
	return 0
b:
	W = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < X {
		goto r
	}
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
g:
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = q
	l = -1
	goto h
i:
	P = Fn9475(m, f, e, 128)
	a = m.M
	goto d
k:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(O)
	goto d
n:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(U)
	goto e
o:
	y = J
	goto p
}
func Fn52413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, e, f, y, n, o, z, A, q, c, k, d, B, C i
	var r, s, D, l, E, t, F, G, H, J, K, g, L, h, N i
	var O j
	_ = H
	w = m.G0
	b = w - 48
	m.G0 = b
	x = m.G0
	e = x - 16
	m.G0 = e
	f = i(*T(p.Add(a, base.MemoryEA(m, 140, 9708336, 2))))
	if f != 0 {
		goto g
	}
	y = m.G1
	n = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(y+n)), 0, 4))) = n
	c = -1
a:
	m.G0 = e + 16
	if c == -1 {
		goto h
	}
	k = c
i:
	d = Fn15999(m, b+8, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	C = m.G4
	r = k
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = Fn9325(m, l1, b+20, s, D-s, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = l
	if l == 27 {
		goto d
	}
	if l != 68 {
		goto e
	}
	t = r << 1
	Fn52414(m, d, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	r = t
	goto d
g:
	if -2 < f {
		goto j
	}
	switch f&255 + -1 {
	case 0:
		c = 200809
		goto a
	case 1:
		goto k
	default:
	case 3:
		goto l
	case 5, 6:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	}
j:
	c = f
	goto a
n:
	c = 0
	goto a
m:
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = o
	z = Fn9155(m, e+12)
	a = m.M
	A = *I(p.Add(a, v(u(e))+12))
	if z != 0 {
		goto p
	}
	q = A
q:
	c = q
	goto a
o:
	c = 2147483647
	goto a
l:
	c = 65536
	goto a
k:
	c = 131072
	goto a
p:
	q = o
	goto q
h:
	k = 256
	goto i
c:
	return
f:
	h = *I(p.Add(a, u(d)))
	if h == 0 {
		goto r
	}
	*I(p.Add(a, v(u(d))+4)) = h
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, h, N-h)
	a = m.M
r:
	m.G0 = b + 48
	return
s:
	base.MemoryFill(m, l0, i(0), i(68))
	goto f
b:
	K = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, g, L-g)
	a = m.M
t:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
e:
	G = *I(p.Add(a, v(u(b))+4))
	if G == 0 {
		goto s
	}
	H = Fn52415(m, l0, b+20)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto f
	goto e
}
func Fn53207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, d, l, n, o, q, r, s, t, w, x, y i
	var z i
	var c, A j
	_, _ = h, n
	e = m.G0
	b = e - 176
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if v(c) <= 8388607 {
		goto c
	}
	if 549755813889 <= v(c) {
		goto d
	}
	if base.B2i32(c&1048575 == 0) == 0 {
		goto e
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if f != 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 13391
	Fn52178(m, 4156, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
e:
	Fn58989(m, 1087131, 518332, 22148)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 763109, 518332, 22147)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 369652, 518332, 22146)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = 0
	*J(p.Add(a, k[14])) = c
	A = *J(p.Add(a, k[15]))
	if c == A {
		goto b
	}
	*J(p.Add(a, k[15])) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = j(v(c) >> 20)
	d = Fn53203(m, b+24, 3, 13884, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	n = Fn59015(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, k[16]))
	Fn57264(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, k[16]))
	t = base.AtomicLoad32_8u(m, s, i(2768))
	if t != 0 {
		goto b
	}
	Fn25222(m, l0, 1, 1210, 1106735, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
}
func Fn53525(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, n, w, x, y, z, o, c, A, e, C, d, f, D i
	var E, F, G, H, g, h, k, q, r, K, l, L i
	var N, O j
	_ = A
	s = m.G0
	b = s - 16
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if t < 0 {
		goto e
	}
	n = 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = w
	N = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = N
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	A = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	e = b
g:
	C = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto h
	}
	d = c
i:
	if d == 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+d+-1)), 0, 1))))
	if f == 42 {
		goto c
	}
	if f == 92 {
		goto c
	}
	if f != 47 {
		goto b
	}
c:
	Fn7968(m, b, d+-1, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	goto a
e:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, v(u(l0))+4))
	Fn7948(m, b, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
k:
	return 0
b:
	g = d
l:
	h = 0
	if g == h {
		l = h
		goto d
	}
	k = g + -1
	q = k + e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if r == 92 {
		goto m
	}
	if r != 47 {
		g = k
		goto l
	}
m:
	if k == -1 {
		l = h
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+1)), 0, 1))))
	l = base.B2i32(K == 46)
d:
	if -1 < c {
		goto n
	}
	L = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, o, L&2147483647)
	a = m.M
n:
	m.G0 = b + 16
	return l
j:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto o
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto k
f:
	e = o
	goto g
h:
	d = C
	goto i
}
func Fn53528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, g, h, l, n, o, d, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F i
	var G j
	_, _, _, _ = t, y, C, D
	e = m.G0
	c = e - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9399
	*I(p.Add(a, v(u(c))+8)) = 512239
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = G
	b = l0 + 128
	Fn58611(m, b, 0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l1 == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = l1
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(128), 4)))))
	if g != 0 {
		goto d
	}
	h = 0
	base.AtomicStore32_8(m, l0, i(133), h)
d:
	l = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if n == l {
		goto e
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if o != -268435456 {
		goto f
	}
e:
	d = 536870912
	q = 0
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d)))
	if r+d <= q {
		goto g
	}
	s = base.AtomicLoad32_8u(m, l0, i(132))
	if s != 1 {
		goto b
	}
	t = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(132), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = z + 1
b:
	m.G0 = c + 16
	return
a:
	return
g:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1465327, 512239, 9401)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if A == -536870912 {
		goto h
	}
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if B != -805306368 {
		goto i
	}
h:
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto b
i:
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn53570(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, c, e, n, o, f, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, g i
	var k, K j
	d = 0
	l = m.G0
	c = l - 224
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(d)
	*I(p.Add(a, v(u(c))+48)) = d
	*H(p.Add(a, v(u(c))+44)) = h(d)
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+28)) = -1
	k = 0
	*J(p.Add(a, v(u(c))+20)) = k
	*J(p.Add(a, v(u(c))+12)) = 51
	*J(p.Add(a, u(c))) = k
	base.MemoryFill(m, c+56, i(0), i(160))
	*I(p.Add(a, v(u(c))+8)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if o < 0 {
		goto c
	}
	f = e
d:
	Fn54863(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn54860(m, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(c))+8))
	if t != -1 {
		goto e
	}
	Fn58989(m, 1467672, 512239, 11069)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = n
	goto d
a:
	return 0
g:
	E = *I(p.Add(a, v(u(c))+28))
	Fn54857(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	m.G0 = c + 224
	if y == 10 {
		goto i
	}
	g = -1
j:
	return g
b:
	A = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn54857(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
e:
	if r == 10 {
		goto l
	}
	Fn58989(m, 795263, 512239, 11070)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto f
l:
	y = Fn54869(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto g
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = E
	goto j
}
func Fn53671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, l, n, o, q, d, r, s, t, c, w, x i
	var y, z, A, C, D, E, F, G i
	var H, K j
	_, _ = o, F
	e = m.G0
	b = e - 32
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(f))
	g = base.AtomicLoad32_8u(m, l0, i(8844))
	if g != 1 {
		goto d
	}
	h = 0
	base.AtomicStore32_8(m, l0, i(8844), h)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8820, 4)))
	Fn57688(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = q + 1
d:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if u(d+-1) < 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 417
	*I(p.Add(a, v(u(b))+24)) = 504031
	H = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = H
	Fn53641(m, c, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	base.AtomicStore32_8(m, l1, i(20), x)
	*I(p.Add(a, v(u(b))+20)) = 422
	*I(p.Add(a, v(u(b))+16)) = 504031
	K = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, l0+8816, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(z))
	A = base.AtomicLoad32_8u(m, c, i(16))
	if A != 1 {
		goto b
	}
	C = 0
	base.AtomicStore32_8(m, c, i(16), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = G + 1
	goto b
f:
	c = l1 + 240
	goto c
e:
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	c = s + t*9120 + 192
	goto c
}
func Fn53768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, c, h, k, l, e, n, f, o, q, r, s, t, w i
	var x, y i
	var z, A, B, C, D, E, F, G, H, K, L j
	_, _, _, _, _ = s, t, w, x, y
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = 11152504
	*I(p.Add(a, v(u(b))+20)) = 23099
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = d
b:
	z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1+56+c, i(0), 8)))))
	h = *I(p.Add(a, v(u(b))+20))
	m.T0[h].(func(*base.Module, i, j))(m, b+12, z)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	e = c + 64
	if e != 4096 {
		c = e
		goto b
	}
	n = *I(p.Add(a, v(u(b))+24))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if f == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(b))+12))
	m.T0[f].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	s = 4104
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(4104), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4104), 8))), v(A))
	t = 4112
	B = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(4112), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4112), 8))), v(B))
	w = 4120
	C = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(4120), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4120), 8))), v(C))
	x = 4128
	D = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(4128), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4128), 8))), v(D))
	y = 4136
	E = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(4136), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4136), 8))), v(E))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4144, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4152, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4160, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4168, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4176, 8))) = L
	m.G0 = b + 32
	return
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53800(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	var E u
	a := m.M
	var F, n, G, H, o, q, K, r, L, N, O, s, P, c, Q, R i
	var d, t, S, e, f, g, h, k, w, x i
	var T, W, y, l, z, X, A, C, D, Y, Z j
	_, _, _, _ = T, W, Y, Z
	F = m.G1
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = m.G1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+504)), 0, 1))))
	if H != 0 {
		goto b
	}
	o = m.G1
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+504)), 0, 1))) = b(q)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+512)), 0, 1))))
	if K&q != 0 {
		goto b
	}
	r = m.G1
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+512)), 0, 1))) = b(L)
	N = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r+508)), 0, 4))) = N
b:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+508)), 0, 1))))
	s = n + O<<6
	P = 64
	T = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(64), 8))), base.Ui64(j(1))))
	c = s + P
	Q = base.AtomicLoad32_8u(m, n, i(8))
	if Q != 1 {
		goto e
	}
	W = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	*I(p.Add(a, u(l3))) = R
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = w
	*I(p.Add(a, u(l0))) = c
	return
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	Z = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	return
e:
	d = *I(p.Add(a, u(l3)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	S = *I(p.Add(a, u(d)))
	y = 0
	e = 14870720
	l = y
	z = y
g:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(l2)>>(uint(l)%64)))&255<<6)), 0, 8)))
	A = X ^ z
	C = l + 8
	if C != 64 {
		e = e + 8
		l = C
		z = A
		goto g
	}
	f = t + -1
	g = f & base.I32_wrap_i64(A)
	if u(g+t) <= u(g) {
		goto d
	}
	h = g
	k = f
h:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	w = S + h&f<<4
	D = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8)))))
	if D == l2 {
		goto f
	}
	if 18446744073709551613 < v(D) {
		goto d
	}
	if k != 0 {
		h = h + 1
		k = k + -1
		goto h
	}
d:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	*I(p.Add(a, u(l3))) = x
	if x == 0 {
		goto c
	}
	Y = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto a
	goto c
}
func Fn54020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, q, c, e, r, s, t, f, g, w, x, b, D, y, h i
	var E, F, z, k, A, l, G, B, n, o, H, K i
	var L j
	C = m.G0
	d = C - 32
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u((q-c)>>1) < u(l1) {
		goto b
	}
	if l1 == 0 {
		r = c
		goto c
	}
	e = l1 << 1
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, c, i(0), e)
d:
	r = c + e
c:
	*I(p.Add(a, v(u(l0))+4)) = r
e:
	m.G0 = d + 32
	return
f:
	Fn54023(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *I(p.Add(a, u(l0)))
	t = (c - s) >> 1
	f = t + l1
	if f <= -1 {
		goto f
	}
	g = q - s
	if u(f) < u(g) {
		goto g
	}
	w = f
h:
	if u(g) < 2147483646 {
		goto i
	}
	x = 2147483647
j:
	b = Fn54021(m, d+12, x, t, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = l1 << 1
	if h == 0 {
		goto k
	}
	base.MemoryFill(m, y, i(0), h)
k:
	*I(p.Add(a, v(u(b))+8)) = y + h
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	k = F - z
	A = E - k
	if k == 0 {
		goto l
	}
	base.MemoryCopy(m, A, z, k)
l:
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, u(l0))) = A
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = l
	G = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = L
	*I(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, u(b))) = l
	B = *I(p.Add(a, v(u(b))+4))
	n = *I(p.Add(a, v(u(b))+8))
	if B == n {
		goto m
	}
	*I(p.Add(a, v(u(b))+8)) = n + (B-n+1)&-2
m:
	o = *I(p.Add(a, u(b)))
	if o == 0 {
		goto n
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, o, H-o)
	a = m.M
n:
	goto e
g:
	w = g
	goto h
i:
	x = w
	goto j
a:
	return
}
func Fn54163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, V, q, W, X, Y, r, Z, aa, c, ab, ac, g, s, ad i
	var t, h, j, w, x, y, z, A, C, ae, D, b, af, ag, E, ah i
	var ai, aj, F, ak, al, d, am, G, e, an, f, ao, H, ap, aq, ar i
	var J, k, l, n, K, L, N, O, P, o, as, Q, R i
	_ = ao
	T = m.G0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	q = m.T0[V].(func(*base.Module, i) i)(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-48)), 0, 4)))
	r = q + Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	c = m.T0[aa].(func(*base.Module, i) i)(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if g < 0 {
		goto e
	}
	s = g
f:
	if s != 7 {
		goto g
	}
	ad = *I(p.Add(a, u(c)))
	if g < 0 {
		goto h
	}
	t = c
i:
	h = t
	j = 752205
	w = 7
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if x != y {
		goto k
	}
	z = 1
	A = w + -1
	if A != 0 {
		h = h + z
		j = j + z
		w = A
		goto j
	}
	C = 0
l:
	if C == 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		return ae
	}
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if D == 0 {
		R = 0
		goto c
	}
	b = D
m:
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	E = m.T0[ag].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-48)), 0, 4)))
	F = E + aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	d = m.T0[al].(func(*base.Module, i) i)(m, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = Fn9478(m, G)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ao = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	H = f
o:
	if e != H {
		goto b
	}
	if e != -1 {
		goto p
	}
	Fn12959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	s = ac
	goto f
h:
	t = ad
	goto i
k:
	C = x - y
	goto l
c:
	return R
r:
	R = 0
	goto c
b:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if Q != 0 {
		b = Q
		goto m
	}
	goto r
n:
	H = an
	goto o
p:
	ar = *I(p.Add(a, u(d)))
	if f < 0 {
		goto s
	}
	J = d
t:
	k = 0
	if e == k {
		o = k
		goto d
	}
	l = J
	n = G
	K = e
u:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if L != N {
		goto v
	}
	O = 1
	P = K + -1
	if P != 0 {
		l = l + O
		n = n + O
		K = P
		goto u
	}
	o = k
d:
	if o != 0 {
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if as&1 != 0 {
		goto b
	}
	return b
q:
	m.ExcPending = 0
	m.G0 = T
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = ar
	goto t
v:
	o = L - N
	goto d
}
func Fn54195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, l, n, o, q, r, s, t, w, x, y, e, z i
	var A, C, D, E, F, G, H, J, f, K, g, L, N, O, P, Q i
	var R, T j
	_ = A
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn11138(m, c, 307376)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(d)))
	Fn9058(m, x)
	a = m.M
c:
	if o != 0 {
		goto d
	}
	Fn58989(m, 1421460, 517148, 3932)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
a:
	return
d:
	e = Fn11138(m, c, 307376)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn46405(m, l1, e, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(e)))
	Fn9058(m, H)
	a = m.M
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if K&32768 != 0 {
		goto h
	}
	g = 3
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*I(p.Add(a, v(u(f))+52)) = (g+L)<<20&1072693248 | N&-1072693249
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 1))) = b(Q)
	m.G0 = c + 16
	return
f:
	D = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, u(e)))
	Fn9058(m, F)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
h:
	g = 2
	goto i
}
func Fn54202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, l, n, o, q, r, s, t, w, x, y, e, z i
	var A, C, D, E, F, G, H, J, f, K, g, L, N, O, P, Q i
	var R, T j
	_ = A
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn11138(m, c, 307376)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(d)))
	Fn9058(m, x)
	a = m.M
c:
	if o != 0 {
		goto d
	}
	Fn58989(m, 1421460, 517148, 3932)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
a:
	return
d:
	e = Fn11138(m, c, 307376)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn46405(m, l1, e, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(e)))
	Fn9058(m, H)
	a = m.M
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if K&32768 != 0 {
		goto h
	}
	g = 3
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*I(p.Add(a, v(u(f))+52)) = (g+L)<<20&1072693248 | N&-1072693249
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 1))) = b(Q)
	m.G0 = c + 16
	return
f:
	D = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, u(e)))
	Fn9058(m, F)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
h:
	g = 2
	goto i
}
func Fn54247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, E, c, e, h, F, q, j, r, G, s, H, t, f, k, J i
	var d, w, l, x, n, o, y, K, z, A, B, C, L, g, D, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, u(l0)))
	if b == E {
		goto b
	}
	g = b
a:
	D = g + -4
	*I(p.Add(a, v(u(l0))+4)) = D
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = N
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(c) {
		goto c
	}
	h = 2
	F = base.I32_div_s((e-c)>>(uint(h)%32)+1, h)
	q = F << (uint(h) % 32)
	j = c - b
	r = c + q - j
	if c == b {
		s = c
		goto d
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, r, b, j)
e:
	G = *I(p.Add(a, v(u(l0))+8))
	s = G
d:
	*I(p.Add(a, v(u(l0))+8)) = s + q
	g = r
	goto a
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = 1
	if e == b {
		goto f
	}
	f = (e - b) >> (uint(t) % 32)
g:
	k = Fn54245(m, H, f, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	d = k + (f+3)&-4
	w = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+4))
	if w == l {
		B = d
		goto i
	}
	x = w - l
	n = l
	o = d
	y = x
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = K
	z = 4
	A = y + -4
	if A != 0 {
		n = n + z
		o = o + z
		y = A
		goto j
	}
	B = d + x
i:
	*I(p.Add(a, v(u(l0))+12)) = k + f<<2
	*I(p.Add(a, v(u(l0))+8)) = B
	*I(p.Add(a, v(u(l0))+4)) = d
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if C == 0 {
		g = d
		goto a
	}
	Fn9058(m, C)
	a = m.M
	L = *I(p.Add(a, v(u(l0))+4))
	g = L
	goto a
f:
	f = t
	goto g
h:
	return
}
func Fn54248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, E, c, e, h, F, q, j, r, G, s, t, f, k, H, d i
	var w, l, x, n, o, y, J, z, A, B, C, K, g, D, L i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, u(l0)))
	if b == E {
		goto b
	}
	g = b
a:
	D = g + -4
	*I(p.Add(a, v(u(l0))+4)) = D
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = L
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(c) {
		goto c
	}
	h = 2
	F = base.I32_div_s((e-c)>>(uint(h)%32)+1, h)
	q = F << (uint(h) % 32)
	j = c - b
	r = c + q - j
	if c == b {
		s = c
		goto d
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, r, b, j)
e:
	G = *I(p.Add(a, v(u(l0))+8))
	s = G
d:
	*I(p.Add(a, v(u(l0))+8)) = s + q
	g = r
	goto a
c:
	t = 1
	if e == b {
		goto f
	}
	f = (e - b) >> (uint(t) % 32)
g:
	k = Fn54245(m, l0, f, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	d = k + (f+3)&-4
	w = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+4))
	if w == l {
		B = d
		goto i
	}
	x = w - l
	n = l
	o = d
	y = x
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = J
	z = 4
	A = y + -4
	if A != 0 {
		n = n + z
		o = o + z
		y = A
		goto j
	}
	B = d + x
i:
	*I(p.Add(a, v(u(l0))+12)) = k + f<<2
	*I(p.Add(a, v(u(l0))+8)) = B
	*I(p.Add(a, v(u(l0))+4)) = d
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if C == 0 {
		g = d
		goto a
	}
	Fn9058(m, C)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+4))
	g = K
	goto a
f:
	f = t
	goto g
h:
	return
}
func Fn54686(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, o, R i
	var S, T, V, W, X, Y i
	var Z j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if D != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		h = k
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = *I(p.Add(a, v(u(l0))+16))
	X = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(X))
	Fn54687(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	return 0
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn54687(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if H != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if E == 2 {
		goto j
	}
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+16))
	L = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(L))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	m.T0[O].(func(*base.Module, i))(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if R != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn54824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, c, l, n, o, q, r, s, t, w, x, f, y, z i
	var A, B, d, C, D, E, F, G, H, K, g, L, N, O, P, h i
	var Q, R j
	k = m.G0
	b = k - 656
	m.G0 = b
	e = Fn9478(m, l2)
	a = m.M
	c = Fn57816(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn57823(m, c, 406314, l2, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn57823(m, c, 372189, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = t
	Fn54699(m, l1, b, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn57829(m, c, 1, 404565, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = Fn54700(m, l1, c, 1021402)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 371173
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	z = Fn54701(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn57887(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *J(p.Add(a, v(u(l0))+360))
	if Q != R {
		h = z
		goto b
	}
	d = Fn57816(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn57823(m, d, 406314, l2, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l3)))
	F = *I(p.Add(a, v(u(l3))+4))
	Fn57823(m, d, 372189, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn54699(m, l1, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn57829(m, d, 1, 404565, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = Fn54700(m, l1, d, 1025597)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+216)) = 371223
	N = Fn54701(m, l0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn57887(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = N
b:
	m.G0 = b + 656
	return h
a:
	return 0
}
func Fn55083(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, q, r, s, f, t, w, x, y, z, g, A, B, C i
	var h, D, k, E, F, G, H, K, d, l, L, N, e, O, P i
	var n, Q j
	_, _, _, _ = w, H, L, O
	o = m.G0
	c = o - 624
	m.G0 = c
	b = Fn9646(m, c+456, 11158652)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	base.MemoryFill(m, b+16, i(0), i(128))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = n
	*I(p.Add(a, v(u(b))+56)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = 1065353216
	r = Fn55084(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 124 {
		goto d
	}
	f = Fn52838(m, c+304, 1, 13771)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	w = Fn59015(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = Fn55085(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = 10
		goto c
	}
	g = Fn55086(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 10 {
		goto e
	}
	B = Fn52838(m, c+152, 1, 13581)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	l = g
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	L = Fn59015(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = l
c:
	O = Fn55088(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = c + 624
		return e
	}
b:
	return 0
a:
	G = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = Fn55088(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
e:
	h = Fn55087(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 10
	if h == k {
		e = k
		goto c
	}
	E = Fn52838(m, c, 1, 13581)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	l = h
	goto f
}
func Fn55157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, r, s, t, w, x, h, y, a, e, j, k, l, f, z, n i
	var o, c, d, g i
	_ = z
	q = m.G0
	if l2 != 0 {
		goto c
	}
	Fn58989(m, 1083145, 503434, 151)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if t == 0 {
		goto e
	}
	h = l2 * 6
f:
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 128, 4)))
	a = base.I32_div_u_s(y, h)
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	e = *I(p.Add(b, base.MemoryEA(m, 0, 14870640, 4)))
	j = i(u(e) >> 1)
	k = 1024
	if u(k) < u(j) {
		goto g
	}
	l = k
h:
	f = l + 4096
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	if 65536 < u(a) {
		goto i
	}
	if u(a) < u(e) {
		g = e
		goto b
	}
	if u(a) < u(f<<1) {
		goto j
	}
	g = a - f
b:
	*I(p.Add(b, u(l0))) = g
j:
	return
d:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	return
e:
	w = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 44, 4)))
	x = *I(p.Add(b, v(u(l1))+40))
	h = (w - x) >> 2 * l2
	goto f
g:
	l = j
	goto h
i:
	if u(a) <= 2097151 {
		goto l
	}
	c = -1048576
	d = 1048576
a:
	*I(p.Add(b, v(u(l0))+4)) = d
	g = c + a
	goto b
l:
	if !(u(a) <= 1048575) {
		c = -524288
		d = 524288
		goto a
	}
	if !(u(a) <= 524287) {
		c = -131072
		d = 131072
		goto a
	}
	z = base.B2i32(262143 < u(a))
	if 262143 < u(a) {
		goto m
	}
	n = -32768
n:
	if 262143 < u(a) {
		goto o
	}
	o = 32768
p:
	c = n
	d = o
	goto a
m:
	n = -65536
	goto n
o:
	o = 65536
	goto p
}
func Fn55244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, E, c, e, h, F, q, j, r, G, s, H, t, f, k, J i
	var d, w, l, x, n, o, y, K, z, A, B, C, L, g, D, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, u(l0)))
	if b == E {
		goto b
	}
	g = b
a:
	D = g + -4
	*I(p.Add(a, v(u(l0))+4)) = D
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = N
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(c) {
		goto c
	}
	h = 2
	F = base.I32_div_s((e-c)>>(uint(h)%32)+1, h)
	q = F << (uint(h) % 32)
	j = c - b
	r = c + q - j
	if c == b {
		s = c
		goto d
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, r, b, j)
e:
	G = *I(p.Add(a, v(u(l0))+8))
	s = G
d:
	*I(p.Add(a, v(u(l0))+8)) = s + q
	g = r
	goto a
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = 1
	if e == b {
		goto f
	}
	f = (e - b) >> (uint(t) % 32)
g:
	k = Fn55242(m, H, f, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	d = k + (f+3)&-4
	w = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+4))
	if w == l {
		B = d
		goto i
	}
	x = w - l
	n = l
	o = d
	y = x
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = K
	z = 4
	A = y + -4
	if A != 0 {
		n = n + z
		o = o + z
		y = A
		goto j
	}
	B = d + x
i:
	*I(p.Add(a, v(u(l0))+12)) = k + f<<2
	*I(p.Add(a, v(u(l0))+8)) = B
	*I(p.Add(a, v(u(l0))+4)) = d
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if C == 0 {
		g = d
		goto a
	}
	Fn9058(m, C)
	a = m.M
	L = *I(p.Add(a, v(u(l0))+4))
	g = L
	goto a
f:
	f = t
	goto g
h:
	return
}
func Fn55245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, E, c, e, h, F, q, j, r, G, s, t, f, k, H, d i
	var w, l, x, n, o, y, J, z, A, B, C, K, g, D, L i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, u(l0)))
	if b == E {
		goto b
	}
	g = b
a:
	D = g + -4
	*I(p.Add(a, v(u(l0))+4)) = D
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = L
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(c) {
		goto c
	}
	h = 2
	F = base.I32_div_s((e-c)>>(uint(h)%32)+1, h)
	q = F << (uint(h) % 32)
	j = c - b
	r = c + q - j
	if c == b {
		s = c
		goto d
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, r, b, j)
e:
	G = *I(p.Add(a, v(u(l0))+8))
	s = G
d:
	*I(p.Add(a, v(u(l0))+8)) = s + q
	g = r
	goto a
c:
	t = 1
	if e == b {
		goto f
	}
	f = (e - b) >> (uint(t) % 32)
g:
	k = Fn55242(m, l0, f, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	d = k + (f+3)&-4
	w = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+4))
	if w == l {
		B = d
		goto i
	}
	x = w - l
	n = l
	o = d
	y = x
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = J
	z = 4
	A = y + -4
	if A != 0 {
		n = n + z
		o = o + z
		y = A
		goto j
	}
	B = d + x
i:
	*I(p.Add(a, v(u(l0))+12)) = k + f<<2
	*I(p.Add(a, v(u(l0))+8)) = B
	*I(p.Add(a, v(u(l0))+4)) = d
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if C == 0 {
		g = d
		goto a
	}
	Fn9058(m, C)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+4))
	g = K
	goto a
f:
	f = t
	goto g
h:
	return
}
func Fn55315(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, o, e, f, q, r, s, d, c, t, w, x, g i
	var h, y, z i
	var A, B, C j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == n {
		goto c
	}
	Fn58989(m, 1464836, 509275, 386)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if e != f {
		goto e
	}
	Fn58989(m, 1464433, 509275, 387)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 1502 {
		goto f
	}
	Fn58989(m, 762085, 509275, 388)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, v(u(l0))+8)) = 10
	d = e
g:
	if d == f {
		goto h
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if t == 1502 {
		goto i
	}
	Fn58989(m, 762077, 509275, 393)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.G0 = b + 16
	return
i:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if A == B {
		goto j
	}
	*I(p.Add(a, v(u(c))+8)) = 10
	Fn55312(m, l0+20, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+20))
	C = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	Fn55316(m, h, g, b+8, (g-h)>>2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	d = d + 4
	goto g
d:
	return
}
func Fn55615(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T j
	_, _, _, _, _ = l, q, C, E, P
	e = m.G0
	c = e - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 243
	*I(p.Add(a, v(u(c))+8)) = 504916
	R = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = R
	Fn52839(m, l0+20, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(g)
	d = Fn52838(m, c+8, 3, 13458)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	l = Fn9639(m, d+4, 465172, 22)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	E = Fn59015(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(G))
	H = base.AtomicLoad32_8u(m, l0, i(48))
	if H != 1 {
		goto d
	}
	K = 0
	base.AtomicStore32_8(m, l0, i(48), K)
	L = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = Q + 1
d:
	m.G0 = c + 160
	return
a:
	return
b:
	s = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(48))
	if w != 1 {
		goto f
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(48), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = D + 1
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
c:
	o = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = Fn59015(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
g:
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
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, y, a, z, e, g, h, k, A, l, B, C, n, D, E, F i
	var f i
	var c, o, q, r, s, t, w, x j
	d = 0
	y = m.G0
	a = y - 96
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 4))) = l2
	z = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(b, v(u(a))+44)) = d
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = d
	*I(p.Add(b, v(u(a))+88)) = a + 48
	*I(p.Add(b, v(u(a))+84)) = a + 12
	if u(e) < 32769 {
		goto c
	}
	g = 4194304
d:
	if u(e) < 16385 {
		goto e
	}
	h = g
f:
	k = base.I32_div_u_s(h, e)
	A = base.I32_div_u_s(z&131071, k)
	l = l2 + (i(u(k<<1+7)>>3)+24)*A + 150
	B = Fn57669(m, -1, a+84, l, 0)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = d
		goto b
	}
	n = 1
	*I(p.Add(b, v(u(a))+8)) = n
	*I(p.Add(b, v(u(a))+44)) = 32
	D = Fn57668(m, a+8, n, l)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		f = d
		goto b
	}
	c = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	o = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	w = 4278190080
	x = 8
	Fn55624(m, a, l1, c<<(uint(o)%64)|c&q<<(uint(r)%64)|(c&s<<(uint(t)%64)|c&w<<(uint(x)%64))|(j(v(c)>>(uint(x)%64))&w|j(v(c)>>(uint(t)%64))&s|(j(v(c)>>(uint(r)%64))&q|j(v(c)>>(uint(o)%64)))), a+80)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = a + 96
	return f
c:
	g = 2097152
	goto d
e:
	h = 1048576
	goto f
a:
	return 0
}
func Fn55743(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, o, R i
	var S, T, V, W, X, Y i
	var Z j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA32(m, u(x+376), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA32(m, u(c), 68, 72)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA32(m, u(l0), 16, 20)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if D != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		h = k
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = *I(p.Add(a, v(u(l0))+16))
	X = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(X))
	Fn55744(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	return 0
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn55744(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if H != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if E == 2 {
		goto j
	}
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+16))
	L = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(L))
	N = *I(p.Add(a, base.MemoryEA32(m, u(l0), 32, 36)))
	O = *I(p.Add(a, v(u(l0))+28))
	m.T0[O].(func(*base.Module, i))(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if R != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, B, b, C, D, g, h, k, d, l, n, o, q, e, r i
	var s, t, E, F, G, H, K, c, w, x, L, y, N i
	var f, O, P j
	z = m.G0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	b = Fn9012(m, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		m.ExcPending = 0
		m.G0 = z
		Fn8954(m)
		a = m.M
		D = m.ExcPending
		if D != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
		g = b + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
		f = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
		*I(p.Add(a, v(u(l0))+4)) = g
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
		k = 0
		d = h
		l = base.B2i32(h == k)
		n = 1
		o = k
		for {
			if l&1 != 0 {
				c = d
			} else {
				q = d + -1
				*I(p.Add(a, v(u(l2))+20)) = q
				e = *I(p.Add(a, v(u(l2))+16))
				r = e + 1
				*I(p.Add(a, v(u(l2))+16)) = r
				s = 3
				t = *I(p.Add(a, v(u(l2))+4))
				E = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>7)&33554428)), 0, 4)))
				O = *J(p.Add(a, base.MemoryEA(m, v(u(E+e&511<<(uint(s)%32))), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+o<<(uint(s)%32))), 0, 8))) = O
				if u(r) < 1024 {
					c = q
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
					Fn9058(m, F)
					a = m.M
					G = *I(p.Add(a, v(u(l2))+4))
					*I(p.Add(a, v(u(l2))+4)) = G + 4
					H = *I(p.Add(a, v(u(l2))+16))
					*I(p.Add(a, v(u(l2))+16)) = H + -512
					K = *I(p.Add(a, v(u(l2))+20))
					c = K
				}
			}
			w = 1
			x = 0
			if n&w != 0 {
				d = c
				l = base.B2i32(c == x)
				n = x
				o = w
				continue
			}
			break
			break
		}
		if c == 0 {
		} else {
			L = *I(p.Add(a, v(u(l2))+4))
			y = *I(p.Add(a, v(u(l2))+16))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(y)>>7)&33554428)), 0, 4)))
			P = *J(p.Add(a, base.MemoryEA(m, v(u(N+y&511<<3)), 0, 8)))
			*J(p.Add(a, v(u(b))+16)) = P
		}
		return
	}
}
func Fn56907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, o, K, L, q, d, r, N, O, e, P, Q, R i
	var S, T, V, W, X, Y i
	var h, l, s, f, c, t, g, w, x, y, z, A, B, C, n, Z j
	var D, E, aa j
	_ = X
	F = m.G0
	b = F - 64
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn52871(m, b+40, G+16, b+63)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = b + 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	s = 0
	f = 4294967295
	c = 32
	t = j(v(h) >> (uint(c) % 64))
	g = h&f*1048577 + t ^ 1653893711
	w = j(v(g) >> (uint(c) % 64))
	x = j(v(l) >> (uint(c) % 64))
	y = g & f
	z = l & f
	A = y * z
	B = j(v(A)>>(uint(c)%64)) + y*x
	C = B&f + w*z
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = s*l + s*g + w*x + j(v(B)>>(uint(c)%64)) + j(v(C)>>(uint(c)%64))
	*J(p.Add(a, u(o))) = C<<(uint(c)%64) | A&f
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	n = *J(p.Add(a, v(u(b))+40))
	Z = *J(p.Add(a, v(u(b))+24))
	D = g - n*Z
	if v(D) < v(n) {
		goto c
	}
	E = n
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L+base.I32_wrap_i64(D-E)<<2)), 0, 4)))
	if q == 0 {
		goto e
	}
	d = q
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if N != base.I32_wrap_i64(h) {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if O != base.I32_wrap_i64(t) {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 755
	*I(p.Add(a, v(u(b))+40)) = 505535
	e = *I(p.Add(a, u(d)))
	aa = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = aa
	Fn52839(m, e, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn56958(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(R))
	S = base.AtomicLoad32_8u(m, e, i(28))
	if S != 1 {
		goto b
	}
	T = 0
	base.AtomicStore32_8(m, e, i(28), T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = Y + 1
b:
	if r != 0 {
		d = r
		goto f
	}
e:
	m.G0 = b + 64
	return
a:
	return
c:
	E = 0
	goto d
}
func Fn56962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, o, K, L, q, d, r, N, O, e, P, Q, R i
	var S, T, V, W, X, Y i
	var h, l, s, f, c, t, g, w, x, y, z, A, B, C, n, Z j
	var D, E, aa j
	_ = X
	F = m.G0
	b = F - 64
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn52871(m, b+40, G+16, b+63)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = b + 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	s = 0
	f = 4294967295
	c = 32
	t = j(v(h) >> (uint(c) % 64))
	g = h&f*1048577 + t ^ 1653893711
	w = j(v(g) >> (uint(c) % 64))
	x = j(v(l) >> (uint(c) % 64))
	y = g & f
	z = l & f
	A = y * z
	B = j(v(A)>>(uint(c)%64)) + y*x
	C = B&f + w*z
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = s*l + s*g + w*x + j(v(B)>>(uint(c)%64)) + j(v(C)>>(uint(c)%64))
	*J(p.Add(a, u(o))) = C<<(uint(c)%64) | A&f
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	n = *J(p.Add(a, v(u(b))+40))
	Z = *J(p.Add(a, v(u(b))+24))
	D = g - n*Z
	if v(D) < v(n) {
		goto c
	}
	E = n
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L+base.I32_wrap_i64(D-E)<<2)), 0, 4)))
	if q == 0 {
		goto e
	}
	d = q
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if N != base.I32_wrap_i64(h) {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if O != base.I32_wrap_i64(t) {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 2387
	*I(p.Add(a, v(u(b))+40)) = 512797
	e = *I(p.Add(a, u(d)))
	aa = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = aa
	Fn52839(m, e, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn56958(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(R))
	S = base.AtomicLoad32_8u(m, e, i(28))
	if S != 1 {
		goto b
	}
	T = 0
	base.AtomicStore32_8(m, e, i(28), T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = Y + 1
b:
	if r != 0 {
		d = r
		goto f
	}
e:
	m.G0 = b + 64
	return
a:
	return
c:
	E = 0
	goto d
}
func Fn57321(m *base.Module) {
	a := m.M
	var h, b, j, l, c, n, o, d, q, r, e, s, t, f, u, v i
	var g, w, x, y, z, A, B, C i
	h = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18514396, 4)))
	if b == h {
		goto b
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if j&-2 == 2 {
		goto c
	}
b:
	l = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18514408, 4)))
	if c == l {
		goto d
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if n&-2 == 2 {
		goto e
	}
d:
	o = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18514444, 4)))
	if d == o {
		goto f
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if q&-2 == 2 {
		goto g
	}
f:
	r = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18514456, 4)))
	if e == r {
		goto h
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if s&-2 == 2 {
		goto i
	}
h:
	t = 0
	f = *I(p.Add(a, k[18]))
	if f == t {
		goto j
	}
	u = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if u&-2 == 2 {
		goto k
	}
j:
	v = 0
	g = *I(p.Add(a, k[19]))
	if g == v {
		goto l
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if w&-2 == 2 {
		goto m
	}
l:
	return
m:
	Fn58989(m, 1469366, 513418, 920)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1469242, 513418, 919)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1469302, 513418, 918)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1469334, 513418, 917)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1469212, 513418, 916)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1469180, 513418, 915)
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
}
func Fn57325(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, o, R i
	var S, T, V, W, X, Y i
	var Z j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if D != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		h = k
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = *I(p.Add(a, v(u(l0))+16))
	X = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(X))
	Fn57326(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	return 0
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn57326(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if H != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if E == 2 {
		goto j
	}
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+16))
	L = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(L))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	m.T0[O].(func(*base.Module, i))(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if R != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn57342(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G i
	var H, K j
	_, _ = t, D
	c = m.G0
	b = c - 32
	m.G0 = b
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if d == 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1520
	*I(p.Add(a, v(u(b))+24)) = 513418
	H = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = H
	Fn52839(m, l0+1224, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1521
	*I(p.Add(a, v(u(b))+16)) = 513418
	K = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, l0+1600, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	h = Fn57256(m, l0, g&-4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 10 {
		goto c
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(1628))
	if o != 1 {
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(1628), q)
	r = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = w + 1
d:
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(x))
	y = base.AtomicLoad32_8u(m, l0, i(1252))
	if y != 1 {
		goto e
	}
	z = 0
	base.AtomicStore32_8(m, l0, i(1252), z)
	A = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = E + 1
e:
	m.G0 = b + 32
	return
c:
	Fn58989(m, 795263, 513418, 1527)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 513418, 1518)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57343(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G i
	var H, K j
	_, _ = t, D
	c = m.G0
	b = c - 32
	m.G0 = b
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if d == 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1520
	*I(p.Add(a, v(u(b))+24)) = 513418
	H = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = H
	Fn52839(m, l0+1224, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1521
	*I(p.Add(a, v(u(b))+16)) = 513418
	K = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, l0+1600, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	h = Fn57256(m, l0, g|3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 10 {
		goto c
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(1628))
	if o != 1 {
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(1628), q)
	r = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = w + 1
d:
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(x))
	y = base.AtomicLoad32_8u(m, l0, i(1252))
	if y != 1 {
		goto e
	}
	z = 0
	base.AtomicStore32_8(m, l0, i(1252), z)
	A = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = E + 1
e:
	m.G0 = b + 32
	return
c:
	Fn58989(m, 795263, 513418, 1527)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 513418, 1518)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57355(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, f, c, g, h, j, k, b, s, t, w, x, y, z i
	var A, d, B, l, n, e, C i
	_ = z
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2623, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(l0))+2612))
		r = *I(p.Add(a, v(u(l0))+2620))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+2492))
	if f == 0 {
	} else {
		c = f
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
	h = *I(p.Add(a, v(u(l0))+2484))
	j = 0
	*I(p.Add(a, v(u(l0))+2484)) = j
	if h == j {
	} else {
		Fn9058(m, h)
		a = m.M
	}
	k = l0 + 1652
	b = *I(p.Add(a, v(u(l0))+1656))
	if b == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn57221(m, k, s)
		a = m.M
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn57221(m, k, t)
		a = m.M
		Fn9058(m, b)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(l0))+1643)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(l0))+1632))
		y = *I(p.Add(a, v(u(l0))+1640))
		Fn9018(m, x, y&2147483647)
		a = m.M
	}
	z = Fn57280(m, l0+1152)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	d = *I(p.Add(a, v(u(l0))+1092))
	if d == 0 {
	} else {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
		Fn9058(m, d-B)
		a = m.M
		*I(p.Add(a, v(u(l0))+1092)) = 0
	}
	l = *I(p.Add(a, v(u(l0))+388))
	if l == 0 {
	} else {
		Fn9058(m, l+-16)
		a = m.M
		*I(p.Add(a, v(u(l0))+388)) = 0
	}
	n = *I(p.Add(a, v(u(l0))+196))
	if n == 0 {
	} else {
		Fn9058(m, n+-16)
		a = m.M
		*I(p.Add(a, v(u(l0))+196)) = 0
	}
	e = *I(p.Add(a, v(u(l0))+128))
	if e == 0 {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
		Fn9058(m, e-C)
		a = m.M
		*I(p.Add(a, v(u(l0))+128)) = 0
	}
	return l0
}
func Fn57468(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, l, x, y, n, o, c, z, A, q, B, C, D, E i
	var r, e, s, f, g, F, h, G, d, H, K, L, N, O, P i
	var Q, R, S j
	_, _ = D, O
	t = m.G0
	b = t - 16416
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16412, 4))) = 701
	*I(p.Add(a, v(u(b))+v(k[20]))) = 503985
	Q = *J(p.Add(a, v(u(b))+v(k[20])))
	*J(p.Add(a, v(u(b))+8)) = Q
	Fn52839(m, l+12, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = l0 + 4
	if n == o {
		goto c
	}
	c = n
d:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	z = *I(p.Add(a, k[21]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	B = Fn53977(m, A, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	D = Fn53978(m, x, R, S, b+16, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto e
	}
	e = r
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s != 0 {
		e = s
		goto f
	}
	h = e
g:
	if h != o {
		c = h
		goto d
	}
c:
	G = 0
	d = *I(p.Add(a, k[21]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(G))
	H = base.AtomicLoad32_8u(m, d, i(40))
	if H != 1 {
		goto b
	}
	K = 0
	base.AtomicStore32_8(m, d, i(40), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = P + 1
b:
	m.G0 = b + 16416
	return
a:
	return
e:
	f = c
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != F {
		f = g
		goto h
	}
	h = g
	goto g
}
func Fn57575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, d, t, w, x, f, y, g, z, A, C, h, D, E i
	var k, F, l, n, G, o, q, H, e i
	var K, L j
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	*I(p.Add(a, v(u(c))+20)) = 11178984
	*I(p.Add(a, v(u(c))+16)) = 24019
	*I(p.Add(a, v(u(c))+8)) = c + 24
	d = 0
d:
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s+64+d, i(0), 8)))))
	t = *I(p.Add(a, v(u(c))+16))
	m.T0[t].(func(*base.Module, i, j))(m, c+8, K)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	f = d + 64
	if f != 8192 {
		d = f
		goto d
	}
	y = *I(p.Add(a, v(u(c))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if g == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(c))+8))
	m.T0[g].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
f:
	L = *J(p.Add(a, v(u(c))+24))
	if L != 0 {
		goto h
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	e = h
b:
	m.G0 = c + 32
	return e
e:
	m.ExcPending = 0
	m.G0 = c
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
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if k != 0 {
		n = k
		goto i
	}
	F = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	if l == 0 {
		goto c
	}
	n = l
i:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(6288), 4)))))
	if G == 0 {
		goto c
	}
	o = 1317
	q = 0
	Fn52178(m, o, q, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = o
	goto b
c:
	e = 0
	goto b
}
func Fn57652(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, o, R i
	var S, T, V, W, X, Y i
	var Z j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if D != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		h = k
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = *I(p.Add(a, v(u(l0))+16))
	X = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(X))
	Fn57653(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	return 0
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn57653(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if H != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if E == 2 {
		goto j
	}
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+16))
	L = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(L))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	m.T0[O].(func(*base.Module, i))(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if R != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn57994(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, G, l, n, J, f, c, o, g, K, d, q, r, s, t i
	var h, w, x, j, y, z, A, C, D, E, e, L, N, O, P, Q i
	var k i
	F = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 1))))
	l = G << 8
	n = -1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 1))))
	f = l | J
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	o = F - c
	g = o & b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if n < K {
		goto d
	}
	d = f & 65535
	if d == 0 {
		goto a
	}
	q = 0
	if base.I32_extend16_s(l) < q {
		goto e
	}
	r = base.B2i32(5 < u(d))
f:
	if r != 1 {
		k = q
		goto c
	}
	s = 65535
	t = (c + s) & (b + d)
	j = t & s
	y = t
	z = 112
g:
	if u(c+-8) <= u(j) {
		goto a
	}
	if u(j) < u(z) {
		goto a
	}
	A = 65535
	C = y & A
	D = i(*H(p.Add(a, v(u(g))+40)))
	E = 8
	if u((D<<(uint(E)%32)|i(u(D)>>(uint(E)%32)))&A) < u(C) {
		goto a
	}
	e = g + C
	*I(p.Add(a, v(u(l0))+4)) = e
	if (c+-1)&e&-5 == 112 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = L + 1
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Q = *I(p.Add(a, v(u(l0))+16))
	k = base.B2i32(u(P) <= u(Q))
c:
	return k
a:
	return 0
d:
	h = f & 65535
	if h == 0 {
		goto a
	}
	w = h - (c+-1)&b
	x = w >> 31
	if u(w^x-x) < 7 {
		goto a
	}
	j = h
	y = f
	z = 116
	goto g
e:
	r = base.B2i32(u(d) < 65531)
	goto f
h:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e&o)), 42, 1))))
	if -1 < N {
		goto b
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-3)), 0, 1))))
	if O&7 != 3 {
		k = 0
		goto c
	}
	goto b
	goto b
}
func Fn58109(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, j, l, n, o, q, b, r, s, t, w, x i
	var d, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	_, _, _, _, _, _ = n, q, B, E, J, K
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if e != 2 {
		goto c
	}
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(f))
	g = base.AtomicLoad32_8u(m, c, i(28))
	if g != 1 {
		goto d
	}
	h = 0
	base.AtomicStore32_8(m, c, i(28), h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = o + 1
d:
	q = 0
	b = *I(p.Add(a, k[22]))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if r != 0 {
		goto e
	}
	s = 0
	base.AtomicStore32_8(m, b, i(5), s)
e:
	t = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if w == t {
		goto f
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if x != -268435456 {
		goto g
	}
f:
	d = 536870912
	y = 0
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d)))
	if z+d <= y {
		goto h
	}
	A = base.AtomicLoad32_8u(m, b, i(4))
	if A != 1 {
		goto b
	}
	B = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[17])) = F + 1
b:
	*I(p.Add(a, v(u(l0))+244)) = 0
	return
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 891302, 511683, 2717)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if G == -536870912 {
		goto i
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if H != -805306368 {
		goto j
	}
i:
	J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto b
j:
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn58164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var t, c, f, g, h, k, e, l, n, w, o, q, d, x, y, z i
	var A, r, C, D, E, b i
	var F, G, H, J, K, L, s j
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if t&4 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 55
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 10
	c = 0
	if u(l7) <= u(l6+2) {
		b = c
		goto a
	}
	f = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	switch g + -97 {
	case 0:
		goto d
	case 1:
		s = 0
		h = f
		k = g
		goto c
	default:
	}
e:
	*I(p.Add(a, u(l2))) = 39
	return 0
a:
	return b
c:
	e = l6 + h
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = l & 255
	if -1 < l {
		o = n
		q = f
		goto f
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	o = n<<8&32512 | w
	q = 2
f:
	d = e + q + o
	if u(l7) < u(d) {
		b = c
		goto a
	}
	Fn53973(m, d, 1, l0, l8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if y&64 != 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(l8))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l8+8+z<<2)), 0, 4)))
	r = d + A&268435455
	if u(l7) < u(r) {
		b = c
		goto a
	}
	C = Fn58297(m, d, l0, l8, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn58176(m, l0, l1, l2, l3, l5, k, s, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = r
	goto a
d:
	if u(l7) <= u(l6+8) {
		b = c
		goto a
	}
	F = j(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 2, 1))))
	G = j(*B(p.Add(a, v(u(l6))+1)))
	H = j(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 3, 1))))
	J = j(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 1))))
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 5, 1))))
	L = j(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 6, 1))))
	s = F<<32 | G<<40 | H<<24 | J<<16 | K<<8 | L
	h = 7
	k = 97
	goto c
b:
	return 0
}
func Fn59540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, b, s, t, w, x, y, c, k, z, d, A, e, B, C i
	var D, E, F, G, f, H, g, J, K, L, N, O, P, l, Q, n i
	var o, R, S, q i
	var T j
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	Fn59539(m, l0, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	if 0 < t {
		q = h
		goto e
	}
	Fn60173(m, 18525768)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	c = y
c:
	if c < 1 {
		goto f
	}
	k = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	d = c + -1
	if z < c {
		c = d
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A+d<<2)), 0, 4)))
	if e == 0 {
		c = d
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		c = d
		goto c
	}
	o = e
g:
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525792), 4)))))
	Fn8040(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = o
e:
	m.G0 = b + 16
	return q
a:
	return 0
d:
	l = 0
	Q = *I(p.Add(a, v(u(b))+12))
	if l < Q {
		goto h
	}
	n = f
i:
	o = n
	goto g
b:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525792), 4)))))
	Fn8040(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
f:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	f = m.T0[G].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if J == 0 {
		goto j
	}
	Fn60631(m, g, f, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto d
j:
	Fn60630(m, g, f, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto d
h:
	n = l
	goto i
}
func Fn59764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, n, o, d, q, r, s, t, e, w, x, f, y, z i
	var A, g, C, h, D, E, F, G, H, K, L, N, O, P i
	var Q j
	_, _ = F, H
	k = m.G0
	c = k - 80
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < l {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n != 45472 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if o == 6 {
		goto d
	}
c:
	*I(p.Add(a, u(l2))) = 3
a:
	m.G0 = c + 80
	return
d:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))) = b(d)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if q == d {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+4)) = l1 + r
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+8)) = l1 + t
f:
	e = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	f = Fn60020(m, e, -1, l1+w, x, e, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = f
	z = *I(p.Add(a, u(l2)))
	if 0 < z {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if A&253 == 0 {
		goto g
	}
	*I(p.Add(a, u(l2))) = 3
	goto a
b:
	return
g:
	g = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = l1 + C
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = D
	Q = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = Q
	Fn60355(m, c+16, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn60359(m, l0+36, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn60353(m, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, v(u(l0))+20)) = i(u(L) >> 2)
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	*I(p.Add(a, v(u(l0))+16)) = l1 + O
	P = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(P))
	goto a
}
func Fn59831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, A, V, B, W, X, s, C, Y, Z, aa, ab, ac, D, E i
	var ad, F, c, k, ae, G, d, af, e, l, ag, t, w, J, n, K i
	var ah, L, ai, N, aj, ak, x, O, al, am, an, P, ao, ap, Q, aq i
	var ar, as, f, o, at, R, g, au, j, q, av, y, z, S, r, T i
	var aw i
	U = m.G0
	b = U - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn60357(m, l2, 157)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if A != 0 {
		goto g
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if B&1 == 0 {
		goto h
	}
	W = 2
	*H(p.Add(a, v(u(l2))+4)) = h(W)
a:
	m.G0 = b + 16
	return l2
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ac = i(*H(p.Add(a, v(u(l2))+4)))
	if ac&2 != 0 {
		goto i
	}
	D = ab
j:
	E = Fn59832(m, Z, aa, A, D, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+12))
	if 0 < F {
		goto k
	}
	c = E
l:
	if c < -1 {
		goto c
	}
	k = i(*H(p.Add(a, v(u(l2))+4)))
	if k&16 == 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(l2))+12))
	G = k & 2
	if G != 0 {
		goto m
	}
	d = ae
n:
	if c != -1 {
		goto o
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if G != 0 {
		goto p
	}
	e = af
q:
	if d < 1 {
		w = e
		goto d
	}
	l = e
r:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if ag == 0 {
		w = l
		goto d
	}
	t = l + 2
	if u(t) < u(e+d<<1) {
		l = t
		goto r
	}
	w = t
d:
	n = (w - e) >> 1
s:
	if 1023 < n {
		goto t
	}
	K = n<<5 | k&31
u:
	ah = K & 65519
	*H(p.Add(a, v(u(l2))+4)) = h(ah)
c:
	if F != 15 {
		goto a
	}
	L = Fn60357(m, l2, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if L != 0 {
		goto v
	}
	N = i(*H(p.Add(a, v(u(l2))+4)))
	if N&1 == 0 {
		goto w
	}
	aj = 2
	*H(p.Add(a, v(u(l2))+4)) = h(aj)
	goto a
b:
	return 0
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	s = base.I32_extend16_s(B)
	if s < 0 {
		goto x
	}
	C = s >> 5
y:
	if C == 0 {
		goto a
	}
	Y = s & 30
	*H(p.Add(a, v(u(l2))+4)) = h(Y)
	goto a
x:
	C = X
	goto y
i:
	D = 29
	goto j
k:
	c = 0
	goto l
m:
	d = 29
	goto n
o:
	if c < d {
		goto z
	}
	J = d
A:
	n = J
	goto s
p:
	e = l2 + 6
	goto q
z:
	J = c
	goto A
t:
	*I(p.Add(a, v(u(l2))+8)) = n
	K = k | -32
	goto u
v:
	am = i(*H(p.Add(a, v(u(l2))+4)))
	an = *I(p.Add(a, v(u(l2))+12))
	P = 0
	*I(p.Add(a, v(u(b))+12)) = P
	ao = *I(p.Add(a, v(u(l0))+32))
	ap = *I(p.Add(a, v(u(l1))+32))
	if am&2 != 0 {
		goto B
	}
	Q = an
C:
	aq = Fn59832(m, ao, ap, L, Q, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *I(p.Add(a, v(u(b))+12))
	if 0 < as {
		goto D
	}
	f = aq
E:
	if f < -1 {
		goto e
	}
	o = i(*H(p.Add(a, v(u(l2))+4)))
	if o&16 == 0 {
		goto e
	}
	at = *I(p.Add(a, v(u(l2))+12))
	R = o & 2
	if R != 0 {
		goto F
	}
	g = at
G:
	if f != -1 {
		goto H
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if R != 0 {
		goto I
	}
	j = au
J:
	if g < 1 {
		z = j
		goto f
	}
	q = j
K:
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if av == 0 {
		z = q
		goto f
	}
	y = q + 2
	if u(y) < u(j+g<<1) {
		q = y
		goto K
	}
	z = y
f:
	r = (z - j) >> 1
L:
	if 1023 < r {
		goto M
	}
	T = r<<5 | o&31
N:
	aw = T & 65519
	*H(p.Add(a, v(u(l2))+4)) = h(aw)
e:
	goto a
w:
	ak = *I(p.Add(a, v(u(l2))+8))
	x = base.I32_extend16_s(N)
	if x < 0 {
		goto O
	}
	O = x >> 5
P:
	if O == 0 {
		goto a
	}
	al = x & 30
	*H(p.Add(a, v(u(l2))+4)) = h(al)
	goto a
O:
	O = ak
	goto P
B:
	Q = 29
	goto C
D:
	f = P
	goto E
F:
	g = 29
	goto G
H:
	if f < g {
		goto Q
	}
	S = g
R:
	r = S
	goto L
I:
	j = l2 + 6
	goto J
Q:
	S = f
	goto R
M:
	*I(p.Add(a, v(u(l2))+8)) = r
	T = o | -32
	goto N
}
func Fn59839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, o, b, q, e, r, d, s, t, w, x, c, y, z, A, C i
	var D, E, F, G, k, J, K, L, N, O, P, Q, R, S, T, U i
	var V, W, l, X, Y, Z, f, aa, ab, n i
	var ac, ad j
	_, _, _, _, _ = N, Q, T, V, aa
	g = 0
	o = m.G0
	b = o - 128
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if g < q {
		n = g
		goto f
	}
	e = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	d = Fn60345(m, b+64, r, -1, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if t&1 == 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = 7
	f = e
c:
	aa = Fn60353(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = f
f:
	m.G0 = b + 128
	return n
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 92, 4)))
	c = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, d, l2, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		f = e
		goto c
	}
	if l3 != 0 {
		goto h
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, c, 0, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = C
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i))(m, c)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		f = l
		goto c
	}
a:
	return 0
d:
	V = Fn60353(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = k
	goto i
b:
	S = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn60353(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
h:
	E = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(E)
	*I(p.Add(a, u(b))) = 11515044
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	k = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, l0, c, b, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if k == 0 {
		goto d
	}
	K = Fn59788(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	N = Fn59826(m, K, l3)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto d
	}
e:
	P = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn60353(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
}
func Fn59871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, t, w, x, y, b, d, z, h, c, A, B, C, e i
	var k, l, f, n, o, D, E, F, G, q, H, J, K, L, N, O i
	var P, Q, R i
	var S, T j
	g = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < r {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	*I(p.Add(a, u(l2))) = 1
	return
d:
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	Fn60173(m, 18525976)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		goto f
	}
	d = Fn60392(m, 24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if d == 0 {
		goto g
	}
	h = 0
	c = Fn60621(m, d, h, h, 5, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	G = *I(p.Add(a, u(l2)))
	if 1 <= G {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	q = c
j:
	Fn60630(m, q, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526000), 4)))))
	Fn8040(m, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i))(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
b:
	J = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526000), 4)))))
	Fn8040(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
g:
	F = *I(p.Add(a, u(l2)))
	if 0 < F {
		goto c
	}
	*I(p.Add(a, u(l2))) = 7
	goto c
f:
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e < k {
		goto k
	}
	l = e
l:
	f = e
	n = l + 1
m:
	o = n + -1
	if o == 0 {
		q = b
		goto j
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+f)), 0, 4)))
	if l1 != E {
		f = f + 4
		n = o
		goto m
	}
	goto c
h:
	B = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
k:
	l = k
	goto l
}
func Fn59882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, J, b, K, s, L, N, O, P, Q, R, S, T, U, t, V i
	var e, w, W, f, g, X, k, x, Y, y, Z, z, A, l, n, o i
	var C, D, E, F, G, q, aa, ab, ac, ad, ae, af, ag, ah, c, ai i
	var aj, r i
	var ak j
	_, _, _ = T, ag, ai
	d = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if d < K {
		r = d
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if s == -1 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != O {
		r = d
		goto c
	}
g:
	Q = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(Q)
	*I(p.Add(a, u(b))) = 11515044
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	t = i(*H(p.Add(a, v(u(l0))+80)))
	if t&1 == 0 {
		goto h
	}
	V = i(*B(p.Add(a, v(u(b))+4)))
	if V&1 != 0 {
		goto e
	}
	c = 0
b:
	ai = Fn60353(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = c
c:
	m.G0 = b + 64
	return r
a:
	return 0
d:
	af = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn60353(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
e:
	aa = *I(p.Add(a, v(u(l0))+72))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 56, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, l2, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	c = ad
	goto b
h:
	e = 0
	w = i(*H(p.Add(a, v(u(b))+4)))
	if w&1 != 0 {
		c = e
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+84))
	f = base.I32_extend16_s(t)
	if f < 0 {
		goto i
	}
	g = f >> 5
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = base.I32_extend16_s(w)
	if k < 0 {
		goto k
	}
	x = k >> 5
l:
	if g != x {
		c = e
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+92))
	if f&2 != 0 {
		goto m
	}
	y = Y
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if k&2 != 0 {
		goto o
	}
	z = Z
p:
	A = g << 1
	l = 0
	if A == l {
		q = l
		goto f
	}
	n = y
	o = z
	C = A
q:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if D != E {
		goto r
	}
	F = 1
	G = C + -1
	if G != 0 {
		n = n + F
		o = o + F
		C = G
		goto q
	}
	q = l
f:
	if q != 0 {
		c = e
		goto b
	}
	goto e
i:
	g = W
	goto j
k:
	x = X
	goto l
m:
	y = l0 + 82
	goto n
o:
	z = b + 6
	goto p
r:
	q = D - E
	goto f
}
func Fn59935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, d, c, y, z, A, C, D, l, n, E, f, g, F, o, e i
	var G, q, h, r, J, s, t, k, w, K, L i
	var N j
	_ = K
	x = m.G0
	d = x - 64
	m.G0 = d
	c = Fn60392(m, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn59917(m, d, z+l1<<3, l0+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	l = 0
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if n&17 != 0 {
		f = l
		goto b
	}
	if n&2 == 0 {
		goto f
	}
	f = d + 6
b:
	g = f + l2<<1
	if l4 == 0 {
		o = l
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	o = F
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l4
	*I(p.Add(a, v(u(c))+20)) = l3
	e = 0
	*I(p.Add(a, v(u(c))+16)) = e
	*B(p.Add(a, v(u(c))+12)) = b(e)
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	*I(p.Add(a, u(c))) = 11475960
	if f == e {
		k = e
		goto c
	}
	G = base.I32_div_s(l3+-32, i(32))
	if l3 < 1 {
		k = e
		goto c
	}
	q = 1
	h = g
	r = 0
h:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	s = r*37 + J
	t = h + (G<<(uint(q)%32) + 2)
	if u(t) < u(g+l3<<(uint(q)%32)) {
		h = t
		r = s
		goto h
	}
	k = s
c:
	w = 37
	*I(p.Add(a, v(u(c))+4)) = (l3*w+o)*w + k + -1835437561
	K = Fn60353(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = d + 64
	return c
a:
	return 0
e:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = E
	goto b
}
func Fn60160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, w, x, y, e, z, A, c, h, j, q, C, r, D, f i
	var s, k, E, d, F, G, t, H, J, g, K, L, l i
	n = l0 + 52
	o = n + l1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if w == 1 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x+l1<<2)), 0, 4)))
		return y
	}
	if 4095 < l1 {
		goto c
	}
	e = Fn60168(m, l0, 64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if e < 0 {
		l = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = l1 & -4
	h = e
	j = e << 2
	q = A
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = c << 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 4)))
	f = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+j+f)), 0, 4))) = D
	if u(f) < 60 {
		f = f + 4
		goto e
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 1))) = b(s)
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 4))) = h
	if c < l1|3 {
		c = c + s
		h = h + 16
		j = j + 64
		q = k
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k+l1<<2)), 0, 4)))
	return E
a:
	return l
c:
	d = Fn60168(m, l0, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if d < 0 {
		l = d
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = 2
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+l1<<(uint(t)%32))), 0, 4)))
	g = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+d<<(uint(t)%32)+g)), 0, 4))) = J
	if u(g) < 60 {
		g = g + 4
		goto f
	}
	K = 1
	*B(p.Add(a, u(o))) = b(K)
	L = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+l1<<2)), 0, 4))) = d
	l = d
	goto a
b:
	return 0
}
func Fn61276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, f, e, g, l, G, aJ, K, aK, n, L, N, o, aL, w, O i
	var aM, aN, P, aO, Q, aP, aQ, R, x, aR, aS, S, T, V, aT, aU i
	var W, y, X, Y, Z, aa, aV, aW, ab, d, aX, q, ac, ad, ae, r i
	var af, ag, ah, s, ai, aj, ak, t, al, am, an, ao, ap, aY, aq, ar i
	var aZ i
	var a0, a1, as, k, z, A, at, au, a2, C, a3, D, a4, E, av, aw j
	var ax, a5, a6, ay, a7, a8, a9, F, az, aA, c, aB, aC, aD, aE, aF j
	var aG, aH, ba, bb, bc, bd, be, bf, bg j
	aI = m.G0
	f = aI - 64
	m.G0 = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	g = f + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if l != 0 {
		goto c
	}
	G = *I(p.Add(a, u(e)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if G == aJ {
		goto d
	}
	K = G
e:
	n = K
	as = 4294967295
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = as
	if l1 == 1 {
		goto g
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = k
	L = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, v(u(e))+8))
	if L == N {
		av = k
		aw = k
		ax = k
		goto h
	}
	z = 0
	o = L
	A = z
	at = z
	au = z
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = A
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 8)))
	C = a2 + at
	a3 = *J(p.Add(a, v(u(w))+24))
	D = a3 + au
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 8)))
	E = a4 + A
	O = o + 16
	if O != N {
		o = O
		A = E
		at = C
		au = D
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = C
	*J(p.Add(a, v(u(e))+16)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = E
	av = E
	aw = C
	ax = D
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = av
	*J(p.Add(a, v(u(g))+8)) = aw
	*J(p.Add(a, u(g))) = ax
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aM
	aN = *I(p.Add(a, v(u(e))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = aN
	if n != 0 {
		goto j
	}
	Q = 0
	ay = k
k:
	*J(p.Add(a, v(u(g))+32)) = ay
	*I(p.Add(a, v(u(g))+44)) = Q
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4))) = aP
g:
	*I(p.Add(a, v(u(l0))+136)) = 0
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(l0))+96)) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(l0))+104)) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	*J(p.Add(a, v(u(l0))+48)) = a9
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	*I(p.Add(a, v(u(l0))+112)) = aQ
	R = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	F = -1
	az = j(*U(p.Add(a, base.MemoryEA(m, v(u(x)), 372, 4))))
	if v(az) < 64 {
		goto l
	}
	aA = F
m:
	*J(p.Add(a, v(u(x))+256)) = aA
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 372, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	T = *I(p.Add(a, v(u(l0))+472))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	if V == 0 {
		goto n
	}
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 14890228, 4)))
	aU = base.I32_div_u_s(aT, V)
	*I(p.Add(a, v(u(l0))+136)) = aU
n:
	*I(p.Add(a, v(u(l0))+280)) = 6
	W = 0
	*I(p.Add(a, v(u(l0))+132)) = W
	if l1&8 == W {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 376, 4)))
	if y == 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	if X == 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 60, 4)))
	if u(y) < u(Y) {
		goto o
	}
	Z = Y
p:
	aa = Z << 2
	if aa == 0 {
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 160, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 60, 4)))
	base.MemoryCopy(m, aW, X, aa)
b:
	if l1&32 == 0 {
		goto a
	}
	if S < aS {
		goto q
	}
	ab = 64
r:
	*I(p.Add(a, v(u(l0))+268)) = ab
	d = *I(p.Add(a, v(u(l0))+40))
	aX = *I(p.Add(a, v(u(l0))+280))
	c = *J(p.Add(a, v(u(f))+40))
	switch aX + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	}
a:
	m.G0 = f + 64
	return 0
c:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aK = *I(p.Add(a, u(l)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 224, 8)))
	n = l
	as = a0 + a1
	goto f
d:
	K = 0
	goto e
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 272, 8)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 332, 4)))
	Q = aO
	ay = a5 + a6
	goto k
l:
	aA = F<<(uint(az)%64) ^ F
	goto m
o:
	Z = y
	goto p
q:
	ab = S
	goto r
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	goto a
t:
	aq = base.I32_wrap_i64(c)
	ar = 8
	aZ = aq<<(uint(ar)%32) | i(u(aq&65280)>>(uint(ar)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(aZ)
	goto a
u:
	bg = j(v(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(bg)
	ao = base.I32_wrap_i64(c)
	ap = 8
	aY = ao<<(uint(ap)%32) | i(u(ao&65280)>>(uint(ap)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(aY)
	goto a
v:
	t = base.I32_wrap_i64(c)
	al = 24
	am = 65280
	an = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t<<(uint(al)%32) | t&am<<(uint(an)%32) | (i(u(t)>>(uint(an)%32))&am | i(u(t)>>(uint(al)%32)))
	goto a
w:
	bf = j(v(c) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(bf)
	s = base.I32_wrap_i64(c)
	ai = 24
	aj = 65280
	ak = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4))) = s<<(uint(ai)%32) | s&aj<<(uint(ak)%32) | (i(u(s)>>(uint(ak)%32))&aj | i(u(s)>>(uint(ai)%32)))
	goto a
x:
	bd = j(v(c) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(bd)
	be = j(v(c) >> 40)
	*B(p.Add(a, u(d))) = b(be)
	r = base.I32_wrap_i64(c)
	af = 24
	ag = 65280
	ah = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 4))) = r<<(uint(af)%32) | r&ag<<(uint(ah)%32) | (i(u(r)>>(uint(ah)%32))&ag | i(u(r)>>(uint(af)%32)))
	goto a
y:
	ba = j(v(c) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(ba)
	bb = j(v(c) >> 40)
	*B(p.Add(a, v(u(d))+1)) = b(bb)
	bc = j(v(c) >> 48)
	*B(p.Add(a, u(d))) = b(bc)
	q = base.I32_wrap_i64(c)
	ac = 24
	ad = 65280
	ae = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 4))) = q<<(uint(ac)%32) | q&ad<<(uint(ae)%32) | (i(u(q)>>(uint(ae)%32))&ad | i(u(q)>>(uint(ac)%32)))
	goto a
z:
	aB = 56
	aC = 65280
	aD = 40
	aE = 16711680
	aF = 24
	aG = 4278190080
	aH = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c<<(uint(aB)%64) | c&aC<<(uint(aD)%64) | (c&aE<<(uint(aF)%64) | c&aG<<(uint(aH)%64)) | (j(v(c)>>(uint(aH)%64))&aG | j(v(c)>>(uint(aF)%64))&aE | (j(v(c)>>(uint(aD)%64))&aC | j(v(c)>>(uint(aB)%64))))
	goto a
}
func Fn61599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, d, e, c, w, x, y, z, A, C, D, E, F, f i
	var G, H, J, g, h, K, n, o, L, N, O, P, Q, R, S, T i
	var V, W, j, X, Y, Z, k, l, aa, q, r, ab i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, z, D, E, F, G, J, K, L, N, O, Q, T, V, W
	_, _, _, _ = X, Z, aa, ab
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if s != 1 {
	} else {
		t = 1
		base.AtomicStore32_8(m, l1, i(0), t)
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		d = *I(p.Add(a, v(u(l0))+12))
		e = *I(p.Add(a, v(u(l0))+4))
		c = *I(p.Add(a, v(u(l0))+8))
		if u(c) < u(e) {
			C = 1
			base.AtomicStore32_8(m, l2, i(0), C)
			D = 4
			E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(c)))
			F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(c)))
			f = e - c
			G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(f)))
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(H)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			if u(f) < u(g) {
				h = f
			} else {
				h = g
			}
			K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(g-h)))
			n = l2
			o = h
		} else {
			w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(e)))
			x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(c)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(y)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			n = l1
			o = A
		}
		L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(24), 4))), base.Ui32(o)))
		if u(b) < u(d) {
			S = 1
			base.AtomicStore32_8(m, l2, i(0), S)
			T = 12
			V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(b)))
			W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(b)))
			j = d - b
			X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(12), 4))), base.Ui32(j)))
			Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(Y)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			if u(j) < u(k) {
				l = j
			} else {
				l = k
			}
			aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(k-l)))
			q = l
			r = l2
		} else {
			N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(d)))
			O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(b)))
			P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(P)))
			R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			q = R
			r = l1
		}
		ab = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(32), 4))), base.Ui32(q)))
	}
	return
}
func Fn62095(m *base.Module) {
	a := m.M
	var c, n, h, e, l i
	var d, f, g j
	c = 0
	for {
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[23]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[24]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[25]))), 0, 8))) = d
		f = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[28]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[29]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[30]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[31]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[36]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[38]))), 0, 8))) = f
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[39]))), 0, 1))) = b(n)
		h = c + 136
		if h != 8840 {
			c = h
			continue
		}
		break
		break
	}
	e = -320
	for {
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[40]))), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[41]))), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[42]))), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[43]))), 0, 8))) = -1
		l = e + 32
		if l != 0 {
			e = l
			continue
		}
		break
		break
	}
	return
}
func Fn62344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, c, r, d, s, t, e, w, x, y, z, f j
	var A, g, B, C, h, D, E, F, G, i, H, k, I, K j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	if b == 0 {
	} else {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = l + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
		*J(p.Add(a, v(u(l0))+16)) = n + o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
		if v(q) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
		if v(d) <= v(r) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
		*J(p.Add(a, v(u(l0))+40)) = s + t
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if e == 0 {
	} else {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		*J(p.Add(a, v(u(l0))+48)) = w + e
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
		*J(p.Add(a, v(u(l0))+56)) = x + y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
		if v(z) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+64)) = f
		}
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
		if v(g) <= v(A) {
		} else {
			*J(p.Add(a, v(u(l0))+72)) = g
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
		*J(p.Add(a, v(u(l0))+80)) = B + C
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if h == 0 {
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
		*J(p.Add(a, v(u(l0))+88)) = D + h
		E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
		F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
		*J(p.Add(a, v(u(l0))+96)) = E + F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		if v(G) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+104)) = i
		}
		H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(k) <= v(H) {
		} else {
			*J(p.Add(a, v(u(l0))+112)) = k
		}
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
		*J(p.Add(a, v(u(l0))+120)) = I + K
	}
	return
}
func Fn63297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, V, f, C, d, aB, aC, g, W, D, aD, aE, aF, X, aG, Y i
	var Z, aa, aH, aI, ab, aJ, ac, ad, aK, c, h, b, aL, aM, ae, e i
	var aN, E, af, ag, l, ah, aO, n, aP, F, ai, aj, o, ak, aQ, q j
	var aR, G, al, am, r, an, aS, s, ao, H, K, aT, aU, aV, aW, t j
	var L, w, N, ap, aq, ar, as, at, aX, aY, O, x, P, y, Q, au j
	var av, aw, ax, ay, aZ, z, R, az, S, T, A, a0, B j
	_ = aA
	aA = 0
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	f = 134
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	if u(d) < u(C) {
		e = f
		goto a
	}
	aB = *I(p.Add(a, k[44]))
	if u(C+aB*320) <= u(d) {
		e = f
		goto a
	}
	aC = base.I32_rem_u_s(d-C, i(320))
	if d == 0 {
		e = f
		goto a
	}
	if aC != 0 {
		e = f
		goto a
	}
	if l0 == l1 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+536))
	if 511 < u(g+-1) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4))) = g
	if g == 0 {
		goto b
	}
	W = 24
	base.MemoryCopy(m, l0+W, l1+W, g)
b:
	D = d + 24
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if aD != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = D
c:
	ad = 128
j:
	aN = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = aN
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D+ad)), 0, 4)))
	*I(p.Add(a, v(u(l0))+544)) = aK
	c = l0 + 560
	h = *I(p.Add(a, v(u(l0))+12))
	b = l1 + 552
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	if E == 0 {
		goto d
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if v(ag) < v(af) {
		goto d
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = l * ag
	*J(p.Add(a, v(u(c))+16)) = l * af
	ah = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(c))+8)) = l * ah
	aO = base.I64_div_u_s(ah, E)
	*J(p.Add(a, v(u(c))+24)) = l * aO
k:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aP
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = F
	if F == 0 {
		goto e
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	if v(aj) < v(ai) {
		goto e
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = o * aj
	*J(p.Add(a, v(u(c))+64)) = o * ai
	ak = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(c))+56)) = o * ak
	aQ = base.I64_div_u_s(ak, F)
	*J(p.Add(a, v(u(c))+72)) = o * aQ
l:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aR
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = G
	if G == 0 {
		goto f
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	if v(am) < v(al) {
		goto f
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = r * am
	*J(p.Add(a, v(u(c))+112)) = r * al
	an = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(c))+104)) = r * an
	aS = base.I64_div_u_s(an, G)
	*J(p.Add(a, v(u(c))+120)) = r * aS
m:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = ao
	H = *J(p.Add(a, u(b)))
	if base.B2i32(H == 0) == 0 {
		goto n
	}
	K = 0
	t = K
	L = K
	w = -1
	N = K
o:
	ap = *J(p.Add(a, v(u(b))+40))
	if ap == 0 {
		O = H
		x = t
		P = L
		y = w
		Q = N
		goto p
	}
	aq = *J(p.Add(a, v(u(b))+64))
	if v(aq) < v(t) {
		goto q
	}
	ar = aq
r:
	as = *J(p.Add(a, v(u(b))+56))
	if v(w) < v(as) {
		goto s
	}
	at = as
t:
	aX = *J(p.Add(a, v(u(b))+72))
	aY = *J(p.Add(a, v(u(b))+48))
	O = ap + H
	x = ar
	P = aX + L
	y = at
	Q = aY + N
p:
	au = *J(p.Add(a, v(u(b))+80))
	if au == 0 {
		z = O
		R = x
		az = P
		S = y
		T = Q
		goto u
	}
	av = *J(p.Add(a, v(u(b))+104))
	if v(av) < v(x) {
		goto v
	}
	aw = av
w:
	ax = *J(p.Add(a, v(u(b))+96))
	if v(y) < v(ax) {
		goto x
	}
	ay = ax
y:
	aZ = *J(p.Add(a, v(u(b))+88))
	z = au + O
	R = aw
	az = P + ao
	S = ay
	T = aZ + Q
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	if z == 0 {
		goto g
	}
	if v(R) < v(S) {
		goto g
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = A * R
	*J(p.Add(a, v(u(c))+160)) = A * S
	*J(p.Add(a, v(u(c))+152)) = A * T
	a0 = base.I64_div_u_s(T, z)
	*J(p.Add(a, v(u(c))+168)) = A * a0
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = az
	if V&3 != 2 {
		e = f
		goto a
	}
	aL = 0
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if V == aM {
		goto A
	}
	ae = 134
B:
	e = ae
a:
	return e
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4))) = 0
	goto b
i:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	aF = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aF+384)), 0, 4)))
	if X != 0 {
		goto C
	}
	Y = 0
D:
	Z = *I(p.Add(a, v(u(d))+156))
	if u(Y+-1) < u(aE) {
		goto E
	}
	aa = D
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = aa
	if Z == 0 {
		goto c
	}
	aH = *I(p.Add(a, v(u(d))+164))
	aI = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4)))
	if ab != 0 {
		goto G
	}
	ac = 0
H:
	if u(ac+-1) < u(aH) {
		ad = 136
		goto j
	}
	goto c
C:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 1968, 4)))
	Y = aG
	goto D
E:
	aa = Z
	goto F
G:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1968, 4)))
	ac = aJ
	goto H
d:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+592)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+584)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+576)), 0, 8))) = n
	goto k
e:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+640)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+632)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 8))) = q
	goto l
f:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+688)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+680)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 8))) = s
	goto m
n:
	aT = *J(p.Add(a, v(u(b))+32))
	aU = *J(p.Add(a, v(u(b))+24))
	aV = *J(p.Add(a, v(u(b))+16))
	aW = *J(p.Add(a, v(u(b))+8))
	t = aU
	L = aT
	w = aV
	N = aW
	goto o
q:
	ar = t
	goto r
s:
	at = w
	goto t
v:
	aw = x
	goto w
x:
	ay = y
	goto y
g:
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+736)), 0, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+728)), 0, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+720)), 0, 8))) = B
	goto z
A:
	ae = aL
	goto B
}
func Fn63961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, c, f, s, t, w, g, x, q, y, z, A, C, D, E i
	var F, G, K, L, N, O, P, Q, R, k, S, T, V, W, X, l i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, r i
	var am, d, an, ao, ap, e, aq, ar j
	_, _, _, _ = D, N, ae, ak
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == n {
		goto e
	}
	c = o
	f = l3 + 4
f:
	if l4 == 0 {
		goto g
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = s
h:
	switch q & 65535 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r != 0 {
		c = r
		f = f + 4
		goto f
	}
e:
	return 0
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(g)>>3))), 0, 1))))
	if i(u(x)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	q = g
	goto h
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, c, ag, ah, 16044356)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	goto a
m:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, c, aa, ab, 16044356)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	goto a
l:
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	e = ap + 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch V + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	case 7:
		goto s
	}
b:
	goto a
k:
	am = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))))
	d = am + 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch P + -1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	case 7:
		goto x
	}
c:
	goto a
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, c, F, G, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	goto a
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, c, y, z, 16044356)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto a
	}
d:
	return 0
x:
	T = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = d
	goto c
w:
	S = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = u(d)
	goto c
v:
	k = *I(p.Add(a, v(u(c))+4))
	an = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(an)
	ao = j(v(d) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(ao)
	*B(p.Add(a, u(k))) = b(d)
	goto c
u:
	R = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))) = h(d)
	goto c
t:
	Q = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(d)
	goto c
s:
	Z = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = e
	goto b
r:
	Y = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = u(e)
	goto b
q:
	l = *I(p.Add(a, v(u(c))+4))
	aq = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(aq)
	ar = j(v(e) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(ar)
	*B(p.Add(a, u(l))) = b(e)
	goto b
p:
	X = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(e)
	goto b
o:
	W = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(e)
	goto b
}
func Fn64620(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, aV, c, d, aW, t, ag, ah, w, aX, x, ai, aj, y, aY, z i
	var ak, al, am, A, aZ, an, j, e, f, a0, L, W, a1, ao, ap, aq i
	var X, Y, N, n, o, O, ar, a2, as, Z, at, q, au, av, C, aw i
	var k, a3, D, ax, ay, E, a4, F, az, aA, G, a5, H, aB, aC, J i
	var a6, aD, l, g, h, a7, P, aa, a8, aE, aF, aG, ab, ac, Q, r i
	var s, R, aH, a9, aI, ad, S, aJ, K, ba, bb, bc, bd, be, aK, T i
	var ae, aL, bf, aM, af, aN, aO, U, aP, aQ, bg, aR, aS, bh, aT, aU i
	_, _, _ = bc, bf, bg
	V = 0
	aV = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c&3 == V {
		goto g
	}
	if d == 0 {
		goto g
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aW != 0 {
		goto k
	}
	n = c
	o = d
c:
	O = n
	ar = o
l:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if a2 != 0 {
		goto m
	}
	Z = O
n:
	if Z == 0 {
		S = V
		goto o
	}
	at = 0
	q = Z
p:
	au = 1
	av = at + au
	C = q + au
	aw = 0
	k = d + c - C
	if C&3 == aw {
		goto h
	}
	if k == 0 {
		goto h
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if a3 != 0 {
		goto q
	}
	r = C
	s = k
d:
	R = r
	aH = s
r:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if a9 != 0 {
		goto s
	}
	ad = R
t:
	if ad != 0 {
		at = av
		q = ad
		goto p
	}
	S = av
o:
	aJ = S*3 + d
	K = Fn52206(m, aJ+1, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto u
	}
	if K != 0 {
		goto v
	}
	return -1
e:
	Z = 0
	goto n
a:
	if j == 0 {
		goto e
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a0 == 0 {
		Y = e
		N = f
		goto i
	}
	if u(f) < 4 {
		Y = e
		N = f
		goto i
	}
	L = e
	W = f
w:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ao = a1 ^ 0
	ap = -2139062144
	if (16843008-ao|ao)&ap != ap {
		n = L
		o = W
		goto c
	}
	aq = L + 4
	X = W + -4
	if 3 < u(X) {
		L = aq
		W = X
		goto w
	}
	Y = aq
	N = X
i:
	if N == 0 {
		goto e
	}
	n = Y
	o = N
	goto c
g:
	j = base.B2i32(d != V)
	e = c
	f = d
	goto a
k:
	t = d + -1
	ag = 0
	ah = base.B2i32(t != ag)
	w = c + 1
	if w&3 == ag {
		j = ah
		e = w
		f = t
		goto a
	}
	if t == 0 {
		j = ah
		e = w
		f = t
		goto a
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aX == 0 {
		n = w
		o = t
		goto c
	}
	x = d + -2
	ai = 0
	aj = base.B2i32(x != ai)
	y = c + 2
	if y&3 == ai {
		j = aj
		e = y
		f = x
		goto a
	}
	if x == 0 {
		j = aj
		e = y
		f = x
		goto a
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aY == 0 {
		n = y
		o = x
		goto c
	}
	z = d + -3
	ak = 0
	al = base.B2i32(z != ak)
	am = 3
	A = c + am
	if A&am == ak {
		j = al
		e = A
		f = z
		goto a
	}
	if z == 0 {
		j = al
		e = A
		f = z
		goto a
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if aZ == 0 {
		n = A
		o = z
		goto c
	}
	an = d + -4
	j = base.B2i32(an != 0)
	e = c + 4
	f = an
	goto a
m:
	as = ar + -1
	if as != 0 {
		O = O + 1
		ar = as
		goto l
	}
	goto e
f:
	ad = 0
	goto t
b:
	if l == 0 {
		goto f
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if a7 == 0 {
		ac = g
		Q = h
		goto j
	}
	if u(h) < 4 {
		ac = g
		Q = h
		goto j
	}
	P = g
	aa = h
x:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aE = a8 ^ 0
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		r = P
		s = aa
		goto d
	}
	aG = P + 4
	ab = aa + -4
	if 3 < u(ab) {
		P = aG
		aa = ab
		goto x
	}
	ac = aG
	Q = ab
j:
	if Q == 0 {
		goto f
	}
	r = ac
	s = Q
	goto d
h:
	l = base.B2i32(k != aw)
	g = C
	h = k
	goto b
q:
	D = k + -1
	ax = 0
	ay = base.B2i32(D != ax)
	E = q + 2
	if E&3 == ax {
		l = ay
		g = E
		h = D
		goto b
	}
	if D == 0 {
		l = ay
		g = E
		h = D
		goto b
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if a4 == 0 {
		r = E
		s = D
		goto d
	}
	F = k + -2
	az = 0
	aA = base.B2i32(F != az)
	aU = 3
	G = q + aU
	if G&aU == az {
		l = aA
		g = G
		h = F
		goto b
	}
	if F == 0 {
		l = aA
		g = G
		h = F
		goto b
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if a5 == 0 {
		r = G
		s = F
		goto d
	}
	H = k + -3
	aB = 0
	aC = base.B2i32(H != aB)
	J = q + 4
	if J&3 == aB {
		l = aC
		g = J
		h = H
		goto b
	}
	if H == 0 {
		l = aC
		g = J
		h = H
		goto b
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if a6 == 0 {
		r = J
		s = H
		goto d
	}
	aD = k + -4
	l = base.B2i32(aD != 0)
	g = q + 5
	h = aD
	goto b
s:
	aI = aH + -1
	if aI != 0 {
		R = R + 1
		aH = aI
		goto r
	}
	goto f
u:
	m.ExcPending = 0
	m.G0 = aV
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	return 0
v:
	if S != 0 {
		goto z
	}
	U = c
	aP = K
A:
	if u(c) < u(U) {
		goto B
	}
	aQ = d
C:
	bg = Fn9466(m, aP, U, aQ)
	a = m.M
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+aJ)), 0, 1))) = b(aR)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aS&2 == aR {
		aT = aS
		goto D
	}
	Fn9058(m, c)
	a = m.M
	bh = *I(p.Add(a, v(u(l0))+24))
	aT = bh
D:
	*I(p.Add(a, v(u(l0))+16)) = K
	*I(p.Add(a, v(u(l0))+24)) = aT | 2
	return 0
z:
	bc = 0
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 1081167, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 1081171, 1))))
	aK = S
	T = c
	ae = K
E:
	aL = Fn9478(m, T)
	a = m.M
	bf = Fn9465(m, ae, T)
	a = m.M
	aM = aL + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = bd
	af = aM + 4
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(be)
	aN = T + aL + 1
	aO = aK + -1
	if aO != 0 {
		aK = aO
		T = aN
		ae = af
		goto E
	}
	U = aN
	aP = af
	goto A
B:
	aQ = U - c
	goto C
}
func Fn65080(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, q, c, r, s, t, d, e, w, f, g, x, y, z, h i
	var k, A, B, C, D, E, F, G, H, K, l, L, n i
	var N, O, P j
	_ = G
	o = m.G0
	b = o - 48
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	n = 0
d:
	m.G0 = b + 48
	return n
c:
	q = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = s
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = O
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = t
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4)))
	if d != 0 {
		g = d
		goto f
	}
	e = 0
	Fn26621(m, c, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+1160))
	if f == 0 {
		goto g
	}
	g = f
f:
	x = *I(p.Add(a, v(u(c))+1156))
	*I(p.Add(a, v(u(b))+16)) = x
	h = g
	k = 1164
h:
	*I(p.Add(a, v(u(b))+20)) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = A
	B = *I(p.Add(a, v(u(c))+1024))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = C
	D = Fn65069(m, c, 10, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = D
i:
	n = l
	goto d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	if F == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
g:
	y = *I(p.Add(a, v(u(c))+1032))
	*I(p.Add(a, v(u(b))+16)) = y
	z = *I(p.Add(a, v(u(c))+1036))
	h = z
	k = 1736
	goto h
k:
	m.G0 = b
	G = Fn9042(m, i(P))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 1
	goto i
j:
	return 0
}
func Fn65081(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, c, d, s, t, w, e, f, x, g, h, y, z, A i
	var k, l, B, C, D, E, F, G, H, n, K, o i
	var L, N, O j
	_ = F
	q = m.G0
	b = q - 48
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	o = 0
e:
	m.G0 = b + 48
	return o
d:
	r = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 8 < u(d) {
		goto b
	}
	if i(1)<<(uint(d)%32)&278 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = w
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4)))
	if e != 0 {
		h = e
		goto f
	}
	f = 0
	Fn26621(m, c, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+1160))
	if g == 0 {
		goto g
	}
	h = g
f:
	y = *I(p.Add(a, v(u(c))+1156))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = y
	k = h
	l = 1164
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = N
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = B
	C = Fn65069(m, c, 4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	n = C
i:
	o = n
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	if E == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
g:
	z = *I(p.Add(a, v(u(c))+1032))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = z
	A = *I(p.Add(a, v(u(c))+1036))
	k = A
	l = 1736
	goto h
k:
	m.G0 = b
	F = Fn9042(m, i(O))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 1
	goto i
j:
	return 0
}
func Fn65423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, d, w, x, e, y, z, f, A, g, C, D, E, h, F i
	var G, H, j, J, k, K, L, N, O, P, l, c, Q, n, o, R i
	var S, T, U, q, V, W, r, X i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+l4)), 0, 1))))
	d = t << 9
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	e = m.T0[x].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+l4<<2)), 0, 4))) = e
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l3))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, u(f)))
	if u(A-g) <= u(l4) {
		goto d
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g+l4)), 0, 1))) = b(C)
	if d == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+l4<<2)), 0, 4)))
	base.MemoryFill(m, E, i(0), d)
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if h == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if F != 2 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+l4)), 0, 1))))
	j = H << 9
	if j == 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l3))+20))
	k = l4 << 2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+k)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+k)), 0, 4)))
	base.MemoryCopy(m, K, N, j)
a:
	return base.B2i32(e == 0)
b:
	return 0
d:
	Fn65426(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+l4)), 0, 1))))
	if P == 0 {
		goto a
	}
	l = l4 << 2
	c = 0
f:
	Q = *I(p.Add(a, v(u(l2))+12))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+l4)), 0, 1))))
	o = n << 1
	if o == 0 {
		goto g
	}
	R = *I(p.Add(a, v(u(l3))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+l)), 0, 4)))
	T = *I(p.Add(a, v(u(l3))+12))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+l4)), 0, 1))))
	q = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+l)), 0, 4)))
	base.MemoryCopy(m, S+c*U<<(uint(q)%32), W+c*n<<(uint(q)%32), o)
g:
	r = c + 1
	if r != 256 {
		c = r
		goto f
	}
	goto a
	goto a
}
func Fn65682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, w, aj, ak, g, c, x, y, z, A, C, D, f, E, k, d i
	var F, G, J, al, l, K, L, n, o, N, O, am, P, Q, R, an i
	var S, T, ao, e, U, V, ap, aq, W, q, X, Y, Z, aa, j, ab i
	var ac, ar, r, ad, s, t, ae, af, as, ag, at, ah i
	ai = m.G0
	w = ai - 16
	m.G0 = w
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if aj != 1 {
		g = l1
	} else {
		ak = 45
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(ak)
		g = l1 + 1
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if 99999 < u(c) {
		if 99999999 < u(c) {
			if u(c) < 1000000000 {
				D = 9
			} else {
				D = 10
			}
			f = D
		} else {
			if u(c) < 1000000 {
				A = 6
			} else {
				A = 7
			}
			if u(c) < 10000000 {
				C = A
			} else {
				C = 8
			}
			f = C
		}
	} else {
		if 999 < u(c) {
			if u(c) < 10000 {
				z = 4
			} else {
				z = 5
			}
			f = z
		} else {
			if u(c) < 10 {
				x = 1
			} else {
				x = 2
			}
			if u(c) < 100 {
				y = x
			} else {
				y = 3
			}
			f = y
		}
	}
	E = 2
	if E < f {
		k = f
	} else {
		k = E
	}
	d = g + k
	if k&1 != 0 {
		F = d + -1
		G = 10
		J = base.I32_div_u_s(c, G)
		al = c - J*G | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(al)
		l = F
		K = J
	} else {
		l = d
		K = c
	}
	if u(l) <= u(g) {
	} else {
		L = l
		n = K
		for {
			o = L + -2
			N = 100
			O = base.I32_div_u_s(n, N)
			am = i(*H(p.Add(a, base.MemoryEA(m, v(u((n-O*N)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(am)
			if u(g) < u(o) {
				L = o
				n = O
				continue
			}
			break
			break
		}
	}
	P = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(P)
	Q = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(P)
	if 99 < u(Q) {
		R = 0
	} else {
		R = Q
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(R<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(d))+1)) = h(an)
	S = *I(p.Add(a, v(u(l0))+20))
	if 99 < u(S) {
		T = 0
	} else {
		T = S
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(T<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(ao)
	e = d + 6
	U = e - l1
	if l2 == 0 {
		at = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(at)
		ah = U
	} else {
		V = *I(p.Add(a, v(u(l0))+24))
		ap = 0
		aq = 46
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aq)
		W = 1
		q = l2 + W
		*B(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 1))) = b(ap)
		if 6-l2 < W {
			j = V
		} else {
			X = V
			Y = 7 - l2
			for {
				Z = base.I32_div_u_s(X, i(10))
				aa = Y + -1
				if 1 < u(aa) {
					X = Z
					Y = aa
					continue
				}
				break
				break
			}
			j = Z
		}
		if l2&1 != 0 {
			ab = 10
			ac = base.I32_div_u_s(j, ab)
			ar = j - ac*ab | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(e+l2)), 0, 1))) = b(ar)
			r = l2
			ad = ac
		} else {
			r = q
			ad = j
		}
		if r < 2 {
		} else {
			s = r + 2
			t = ad
			for {
				ae = 100
				af = base.I32_div_u_s(t, ae)
				as = i(*H(p.Add(a, base.MemoryEA(m, v(u((t-af*ae)<<1)), 11140344, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(e+s+-4)), 0, 2))) = h(as)
				ag = s + -2
				if 3 < u(ag) {
					s = ag
					t = af
					continue
				}
				break
				break
			}
		}
		ah = q + U
	}
	m.G0 = w + 16
	return ah
}
func Fn65698(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, e, s, b, f, g, h, k, l, c, n, o i
	var t, w, x, q, y, z, r, A, C, D, E, F, G, I, J j
	if 6 < u(l1) {
		goto a
	}
	d = i(1) << (uint(l1) % 32)
	if d&6 != 0 {
		goto b
	}
	if d&24 != 0 {
		goto c
	}
	if i(1)<<(uint(l1)%32)&96 != 0 {
		goto d
	}
a:
	t = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	w = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	x = j(*B(p.Add(a, u(l0))))
	return t<<32 | w<<24 | x<<40 + -140737488355328
d:
	D = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	E = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	F = j(*B(p.Add(a, v(u(l0))+3)))
	G = j(*B(p.Add(a, v(u(l0))+2)))
	I = j(*B(p.Add(a, v(u(l0))+1)))
	J = j(*B(p.Add(a, u(l0))))
	return D<<8 | E | F<<16 | G<<24 | I<<32 | J<<40 + -140737488355328
c:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 2))))
	l = 8
	c = (k<<(uint(l)%32) | i(u(k)>>(uint(l)%32))) & 65535
	n = base.B2i32(-1 < h) & base.B2i32(c != 0)
	if n != 0 {
		goto e
	}
	r = -8388608
f:
	A = j(*B(p.Add(a, v(u(l0))+1)))
	C = j(*B(p.Add(a, v(u(l0))+2)))
	if n != 0 {
		goto g
	}
	o = c
h:
	return (r+(A<<8|C|base.I64_extend_i32_u(h)&255<<16))<<24 + base.I64_extend_i32_s(o*100)
b:
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	b = s & 255
	f = base.B2i32(-1 < e) & base.B2i32(b != 0)
	if f != 0 {
		goto i
	}
	q = -8388608
j:
	y = j(*B(p.Add(a, v(u(l0))+1)))
	z = j(*B(p.Add(a, v(u(l0))+2)))
	if f != 0 {
		goto k
	}
	g = b
l:
	return (q+(y<<8|z|base.I64_extend_i32_u(e)&255<<16))<<24 + base.I64_extend_i32_s(g*10000)
i:
	q = -8388607
	goto j
k:
	g = b | 268435200
	goto l
e:
	r = -8388607
	goto f
g:
	o = c | 1073676288
	goto h
}
func Fn66252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, d, n, c, y, z, W, o, q, X, A, Y, g, Z, r, aa i
	var h, ab, C, ac, k, s, D, ad, t, E, F, G, H, K, w, e i
	var f, L, N, O, P, Q, l, ae, R, af, ag, S, ah, ai, T, aj i
	var x, ak, al, am, an, ao, ap, U j
	V = m.G0
	d = V - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, u(l2)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, u(l2)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 7, 1))))
	if W == 0 {
		goto e
	}
	x = *J(p.Add(a, u(l2)))
	if -1 < x {
		goto a
	}
	o = base.I32_wrap_i64(x)
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 7, 1))))
	if X != 0 {
		goto g
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	*I(p.Add(a, u(l2))) = q
	*I(p.Add(a, v(u(l2))+4)) = A + -1
	if A == 0 {
		o = q
		goto f
	}
a:
	k = 24
	s = c + n*k
	D = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, v(u(l2))+4))
	t = D + ad*k
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = ak
	E = 16
	al = *J(p.Add(a, base.MemoryEA(m, v(u(t+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+E)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(t+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+k)), 0, 8))) = am
	l = D
b:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))))
	R = -1
	af = ae + R
	*B(p.Add(a, v(u(l))+6)) = b(af)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = ag + R
	U = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = U
	*J(p.Add(a, u(d))) = U
	Fn66265(m, l0, l1, d)
	a = m.M
	if y != 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 7, 1))))
	if ah == 0 {
		goto h
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = ai + 1
	*I(p.Add(a, v(u(l0))+4)) = T
	aj = i(*B(p.Add(a, v(u(S))+6)))
	if T < aj {
		goto c
	}
h:
	Fn66264(m, l0)
	a = m.M
c:
	m.G0 = d + 16
	return
d:
	F = i(*B(p.Add(a, v(u(c))+6)))
	G = n + 1
	H = G & 255
	if F == H {
		l = c
		goto b
	}
	K = c + 8
	w = 24
	e = K + n*w
	f = K + H*w
	L = (F - G) & 255 * w
i:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = an
	N = 16
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 8))) = ao
	O = 8
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 8))) = ap
	P = 24
	Q = L + -24
	if Q != 0 {
		e = e + P
		f = f + P
		L = Q
		goto i
	}
	l = c
	goto b
e:
	Y = i(*B(p.Add(a, v(u(l2))+4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+Y<<2+248)), 0, 4)))
	*I(p.Add(a, u(l2))) = g
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	if Z != 0 {
		C = g
		goto j
	}
	r = g
k:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r+aa<<2+248)), 0, 4)))
	*I(p.Add(a, u(l2))) = h
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 7, 1))))
	if ab == 0 {
		r = h
		goto k
	}
	C = h
j:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 6, 1))))
	*I(p.Add(a, v(u(l2))+4)) = ac + -1
	goto a
g:
	*J(p.Add(a, u(l2))) = x
	goto a
}
func Fn66354(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, w, f, k, l, x, y, z, n, A, d, C, D, o, E i
	var F, G, H, K, L, q, r, g, s, N, O, P, Q, R, S, T i
	var t, U, V, W i
	var h, X j
	_ = G
	e = m.G0
	c = Fn66355(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if v(h) < 4294967296 {
		goto c
	}
	f = base.I32_wrap_i64(h)
	k = base.I32_wrap_i64(j(v(h)>>30)) & -4
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = k + -4
	if n != 0 {
		f = f + 4
		k = n
		goto d
	}
c:
	if l2 != 0 {
		goto b
	}
	A = m.G1
	d = A + 640
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C != 1 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	o = D + -1
	if o == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+48))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	G = Fn9405(m, E, o, 1, F)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
b:
	return
e:
	Fn66455(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 1
	*B(p.Add(a, u(d))) = b(L)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = *I(p.Add(a, v(u(c))+4))
	if q == r {
		goto f
	}
	g = r
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, s, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	t = g + 4
	if t != q {
		g = t
		goto g
	}
f:
	U = 0
	*B(p.Add(a, u(d))) = b(U)
	Fn66459(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	goto b
h:
	Q = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(R)
	Fn66459(m, c)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		{
			m.ExcTag = u(Q)
			m.ExcVals[0] = v(X)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
