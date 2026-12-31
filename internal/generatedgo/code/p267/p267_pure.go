package p267

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p266"
	"sync/atomic"
	p "unsafe"
)

func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, l, n, o, q, d, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 2))))
	if f&456 == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531707, 5253, 93024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
d:
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto e
	}
	Fn3736(m, l1, l2, 531707, 5269)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(l0))+60))
	if t != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 8))) = 0
f:
	return d
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	k = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l0, c+72, l1, l2, c+4)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = base.B2i32(o != 0)
		goto d
	}
a:
	return 0
e:
	Fn3737(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn186(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3229(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn187(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, h, 522226, 285)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3734(m, k, 522226, 286)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+28))
	Fn3734(m, n, 522226, 287)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn5391(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+60))
	Fn5391(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn800(m, l0+68)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, x, 522226, 294)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3734(m, l0, 522226, 296)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, P, d, s, t, l, c, n, e, w, x, y, z, g, h i
	var A, C, Q, D, j, o, q, E, R, T, U, V, F, G, W, H i
	var r, X, Y, J, K, L, Z, aa, N, ab, O, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == 0 {
		goto g
	}
	P = Fn9478(m, b)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(P) <= u(d) {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	if s&1 == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
	D = 0
j:
	if D != 0 {
		goto a
	}
h:
	if s&2 == 0 {
		J = b
		K = d
		goto e
	}
	j = b
	o = f
	q = d
k:
	E = 0
	if q == E {
		r = E
		goto c
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	T = Fn3556(m, R)
	a = m.M
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	V = Fn3556(m, U)
	a = m.M
	F = T - V
	if F != 0 {
		r = F
		goto c
	}
	G = 0
	W = i(*B(p.Add(a, u(j))))
	if W == G {
		r = G
		goto c
	}
	H = 1
	j = j + H
	o = o + H
	q = q + -1
	goto k
a:
	return 0
b:
	return k
f:
	*I(p.Add(a, u(l1))) = O
	k = 1
	goto b
g:
	L = 1
	Z = i(*B(p.Add(a, u(l0))))
	if Z&L == 0 {
		k = L
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aa != 45 {
		goto a
	}
	N = 0
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if ab == N {
		k = N
		goto b
	}
	O = b + 1
	goto f
i:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if t != 0 {
		goto l
	}
	A = f
	C = 0
m:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	D = C - Q
	goto j
l:
	l = b + 1
	c = f
	n = d + -1
	e = t
n:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != w {
		g = c
		h = e
		goto d
	}
	if w == 0 {
		g = c
		h = e
		goto d
	}
	if n == 0 {
		g = c
		h = e
		goto d
	}
	x = 1
	y = c + x
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if z != 0 {
		l = l + x
		c = y
		n = n + -1
		e = z
		goto n
	}
	g = y
	h = 0
d:
	A = g
	C = h & 255
	goto m
e:
	O = J + K
	goto f
o:
	if r != 0 {
		k = 0
		goto b
	}
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, v(u(l0))+8))
	J = X
	K = Y
	goto e
c:
	goto o
}
func Fn397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, e, F, f, G, n, o, H, q, d, g, J, h, K i
	var r, s, L, t, N, w, x, O, y, z, A, P, C, D, Q, R i
	var E, T, U, j, b i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k&2 == 0 {
		w = k
		goto d
	}
	l = 1
	c = l1
	e = 499600
e:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = Fn3556(m, F)
	a = m.M
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = Fn3556(m, G)
	a = m.M
	if f != n {
		q = n
		goto f
	}
	o = 1
	H = i(*B(p.Add(a, u(c))))
	if H != 0 {
		c = c + o
		e = e + o
		goto e
	}
	q = f
f:
	if f-q == 0 {
		b = l
		goto a
	}
	d = l1
	g = 499601
g:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = Fn3556(m, J)
	a = m.M
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	r = Fn3556(m, K)
	a = m.M
	if h != r {
		t = r
		goto h
	}
	s = 1
	L = i(*B(p.Add(a, u(d))))
	if L != 0 {
		d = d + s
		g = g + s
		goto g
	}
	t = h
h:
	if h-t == 0 {
		b = l
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	w = N
d:
	x = 1
	if w&x == 0 {
		goto i
	}
	O = Fn9471(m, l1, 253162)
	a = m.M
	if O == 0 {
		b = x
		goto a
	}
i:
	y = 0
	z = 58
	A = Fn9470(m, l1, z)
	a = m.M
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if P == z {
		goto j
	}
	C = y
k:
	if C != 0 {
		b = y
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if D == 0 {
		goto l
	}
	Q = Fn311(m, D, 92, 0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	j = Q
c:
	b = base.B2i32(0 < j)
a:
	return b
j:
	C = A
	goto k
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if E != 0 {
		goto m
	}
	j = 1
	goto c
b:
	return 0
m:
	T = Fn269(m, E, 92, 0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	j = T
	goto c
}
func Fn579(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, e i
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	g = *I(p.Add(a, v(u(l0))+604))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 708, 4))) = g
	*I(p.Add(a, u(b))) = c
	h = *I(p.Add(a, v(u(l0))+4))
	j = Fn228(m, h, d, b+12, b+8, b+4, b, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	Fn862(m, l0, 80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
c:
	m.G0 = b + 16
	return e
b:
	n = *I(p.Add(a, v(u(l0))+664))
	Fn261(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+664)) = q
	r = *I(p.Add(a, v(u(l0))+668))
	Fn260(m, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *I(p.Add(a, v(u(b))+8))
		*I(p.Add(a, v(u(l0))+668)) = t
		w = *I(p.Add(a, v(u(b))+4))
		*I(p.Add(a, v(u(l0))+672)) = w
		x = *I(p.Add(a, u(b)))
		*I(p.Add(a, v(u(l0))+676)) = x
		e = 1
		goto c
	}
a:
	return 0
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, h, k, l, n, o, q, r, e, s, t, f, b, w, x, y i
	var z, g, A, c i
	var B j
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2492, 4)))
	k = Fn3788(m, l1, base.I64_extend_i32_u(l3), 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	B = j(*U(p.Add(a, v(u(l2))+4)))
	n = Fn3788(m, l1, B, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = Fn3774(m, l1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+2484))
	if e == 0 {
		goto d
	}
	s = Fn3770(m, l1, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
d:
	f = 1
	if h != 0 {
		goto e
	}
	b = d
f:
	if b == 0 {
		c = f
		goto c
	}
	w = Fn3771(m, l1, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = f
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 525115, 1635, 84261)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn654(m, l0, 80, 786691, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
c:
	return c
a:
	return 0
e:
	b = d + 1024
	goto f
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, q, r, h, j, k, d, c, e, s, l, t, n, o, w i
	var b i
	f = l2 & 2048
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	h = r & 8
	if f|h != 0 {
		goto c
	}
	j = *I(p.Add(a, u(g)))
	c = base.B2i32(771 < j) & base.B2i32(j != 65536)
b:
	e = 0
	if l1&8 != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 768 {
		b = e
		goto a
	}
d:
	if i(u(l1)>>4)&c != 0 {
		b = e
		goto a
	}
	l = l1 & 32
	if base.B2i32(l == 0)|i(u(l2&128)>>7)|c != 1 {
		b = e
		goto a
	}
	if l == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	n = 0
	if c|base.B2i32(t == n) == n {
		b = e
		goto a
	}
e:
	o = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	b = base.B2i32(l1&64 == o) | base.B2i32(w == o)
a:
	return b
c:
	k = i(u(f) >> 11)
	if l1&4 == 0 {
		c = k
		goto b
	}
	d = 0
	if base.B2i32(f != d)&base.B2i32(h == d) == d {
		b = d
		goto a
	}
	c = k
	goto b
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, g, b, j, c, k, l, n, d, e, o, q, h i
	f = 483
	g = 482
	b = Fn3730(m, 12, 522018, 476)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn3730(m, 8, 522018, 478)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		d = f
		e = g
		goto b
	}
	if c == 0 {
		d = f
		e = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l4
	*I(p.Add(a, v(u(b))+4)) = l3
	*I(p.Add(a, u(b))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l6
	*I(p.Add(a, u(c))) = l7
	l = Fn802(m, l0, 0, l1, l2, 464, 311, 312, b, 313, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		h = 1
		goto c
	}
	d = 503
	e = 502
b:
	Fn3734(m, b, 522018, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn3734(m, c, 522018, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
c:
	return h
a:
	return 0
}
func Fn922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, e, q, r, s, f, c, t, g, h, w, x, j, k i
	var y, z, A, C, D, E, F, d, l i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4)))
	if n == 257 {
		d = b
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+168))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q != 20 {
		goto b
	}
	r = Fn944(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto b
	}
	return 0
d:
	return l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	l = 1
	goto d
b:
	f = 0
	c = *I(p.Add(a, v(u(l0))+36))
	t = base.B2i32(c == 256)
	if c == 256 {
		goto e
	}
	g = f
f:
	if c == 256 {
		goto g
	}
	h = b + 12
h:
	w = Fn138(m, l0, e+g, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		l = f
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+176))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if k == 0 {
		d = j
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+36))
	z = *I(p.Add(a, v(u(l0))+168))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	C = *I(p.Add(a, v(u(l0))+32))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i, i, i, i))(m, 0, y, 22, A, j+12, C, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *I(p.Add(a, v(u(l0))+176))
		d = F
		goto a
	}
c:
	return 0
e:
	g = 12
	goto f
g:
	h = b
	goto h
}
func Fn1248(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, k, l, e, f, n, o, q, r, g, h i
	b = Fn3731(m, 32, 528684, 47)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		h = 0
		goto b
	}
	c = 4096
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	d = Fn3730(m, c, 528684, 52)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if d != 0 {
		goto c
	}
	Fn3734(m, b, 528684, 54)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	return h
a:
	return 0
c:
	e = 4096
	*I(p.Add(a, v(u(b))+4)) = e
	f = Fn3730(m, e, 528684, 58)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	if f != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, o, 528684, 60)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn3734(m, b, 528684, 61)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	g = 1
	*I(p.Add(a, v(u(l0))+20)) = g
	*I(p.Add(a, v(u(l0))+28)) = 0
	h = g
	goto b
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, d, c, l, n, o, e, q, f, g, r, s, t, w, x i
	var h, y, z, j i
	k = m.G0
	b = k - 16
	m.G0 = b
	if l3 != 0 {
		f = l3
		g = 0
		goto b
	}
	d = 0
	c = Fn1416(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		f = c
		g = c
		goto b
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 530552, 525, 382457)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 3, 524291, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = d
c:
	m.G0 = b + 16
	return j
b:
	r = Fn1451(m, l0, l1, l2, f, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if t == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 530552, 532, 382457)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 3, 108, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	Fn1420(m, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = r
		goto c
	}
a:
	return 0
}
func Fn1473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, w, x, f, b, d, c, e, y i
	var g, h, j, z i
	if l0 == l1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	l = *I(p.Add(a, v(u(l1))+4))
	n = Fn1370(m, l0, l+1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
e:
	return 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, u(l1)))
	f = 0
	b = w
	d = x
	c = f
	e = f
f:
	y = *I(p.Add(a, v(u(l1))+4))
	if y <= e {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g<<(uint(h)%32) | c
	j = 4
	b = b + j
	d = d + j
	c = i(u(g) >> 31)
	e = e + h
	goto f
d:
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = t
	goto b
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = Fn1370(m, l0, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	goto b
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = z + c
	return 1
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	var h, f, k, l, n, g, o, q, r j
	b = 0
	for {
		if b == 64 {
			break
		}
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		if b == 32 {
			f = 144115188075855868
		} else {
			f = 144115188075855870
		}
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = h + f - k
		b = b + 8
		continue
		break
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	g = j(v(n) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = l + g
	c = 0
	for {
		if c == -56 {
			break
		}
		d = l0 + c
		e = d + 56
		o = j(*B(p.Add(a, base.MemoryEA(m, v(u(d+55)), 0, 1))))
		q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = o + q&72057594037927935
		c = c + -8
		continue
		break
	}
	r = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = r&72057594037927935 + g
	return
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	var h, f, k, l, n, g, o, q, r j
	b = 0
	for {
		if b == 64 {
			break
		}
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		if b == 32 {
			f = 144115188075855868
		} else {
			f = 144115188075855870
		}
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = h + f - k
		b = b + 8
		continue
		break
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	g = j(v(n) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = l + g
	c = 0
	for {
		if c == -56 {
			break
		}
		d = l0 + c
		e = d + 56
		o = j(*B(p.Add(a, base.MemoryEA(m, v(u(d+55)), 0, 1))))
		q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = o + q&72057594037927935
		c = c + -8
		continue
		break
	}
	r = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = r&72057594037927935 + g
	return
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, d, e, l, b, n, o, q, f, r, g, s, t, w i
	var x, y, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	if l2 == 1087 {
		goto b
	}
	if l2 != 1034 {
		goto c
	}
b:
	if l2 == 1034 {
		goto d
	}
	c = 2
e:
	e = c
f:
	l = *I(p.Add(a, v(u(l1))+8))
	b = Fn2254(m, k, e, 0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 527405, 393, 299359)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 524304, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
c:
	if l2 == 1035 {
		goto h
	}
	d = 3
i:
	e = d
	goto f
d:
	c = 0
	goto e
h:
	d = 1
	goto i
g:
	g = 1
	s = Fn2261(m, b, l0, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto j
	}
	w = Fn3238(m, j, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		h = g
		goto k
	}
j:
	Fn2255(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
k:
	return h
a:
	return 0
}
func Fn2429(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, j, l, n, o, q, c, r, d, s, t, u, v i
	var w, x, e i
	_ = x
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 522873, 90, 86124)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 38, 786690, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = Fn4030(m, 17636756, 755)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17636760, 4)))
	if n != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522873, 95, 86124)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 38, 524303, c, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
d:
	d = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	t = Fn9564(m, s)
	a = m.M
	if base.B2i32(t == d) == 0 {
		e = d
		goto e
	}
	u = Fn2427(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *I(p.Add(a, k[0]))
	x = Fn9562(m, w)
	a = m.M
	e = u
e:
	return e
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, n, b, o, g, h, d, j, e, q, r, s, t, u, v i
	var w, f, x, k i
	l = m.G0
	c = l - 1024
	m.G0 = c
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 17637136, 1))))
	b = Fn4875(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	k = -1
d:
	m.G0 = c + 1024
	return k
c:
	g = -1
	if n&255 != 0 {
		goto e
	}
	h = l3
f:
	if l3 != 0 {
		goto g
	}
	d = h
h:
	j = 1023
	if l2 < j {
		goto i
	}
	e = j
j:
	q = Fn4879(m, b, d, 0, l0, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		f = g
		goto b
	}
	if l4 == 0 {
		goto k
	}
	s = Fn4883(m, b, d, 0, c, l1, e, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		f = g
		goto b
	}
k:
	u = Fn4888(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn3737(m, c, 1024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = u
b:
	Fn4877(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = f
		goto d
	}
a:
	return 0
e:
	h = 17637136
	goto f
g:
	d = l3
	goto h
i:
	e = l2
	goto j
}
func Fn2928(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, k, l, n, o, c, q, r i
	var d j
	_ = k
	if l0 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if g == 0 {
		goto a
	}
	b = Fn3730(m, 8, 531533, 62)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, base.I32_wrap_i64(d), i(16), 4))), base.Ui32(i(1))))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = c
	if c == 0 {
		goto c
	}
	return b
a:
	return 0
b:
	return 0
c:
	Fn2927(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3274(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, j, k, d, l, e, f, g, n, o, q, r, s, t i
	var w, x, y, z i
	_, _, _ = q, t, y
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if c != 0 {
		e = c
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if j == 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	d = Fn1057(m, b+12, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, v(u(l0))+20)) = f
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if g == 0 {
		goto e
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	o = *I(p.Add(a, v(u(b))+12))
	q = Fn2430(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = Fn2430(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn2430(m, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*I(p.Add(a, v(u(l0))+16)) = 0
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, b, j, d, k, e, l, f, n, o, q, r, g i
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	if l2 == c {
		d = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = j
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l5
	*I(p.Add(a, v(u(b))+24)) = l4
	*I(p.Add(a, v(u(b))+20)) = l3
	*I(p.Add(a, v(u(b))+12)) = 0
	Fn3505(m, l0, l1, d, 1036, 1037, 1038, 1039, 1040, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	f = m.T0[l].(func(*base.Module, i, i, i) i)(m, e, l2, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, 0, l2, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn3531(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, b, c, n, d, o, e, q, f, r, s, g i
	var t, w, x j
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	t = *J(p.Add(a, base.MemoryEA(m, 0, 9500220, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = t
	w = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = w
	x = *J(p.Add(a, k[2]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	*I(p.Add(a, v(u(b))+8)) = l0
	c = Fn3731(m, 20, 524769, 528)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = Fn4025(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	if d == 0 {
		goto b
	}
	e = Fn3515(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e
	if e == 0 {
		goto b
	}
	f = Fn4780(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	if f == 0 {
		goto b
	}
	g = c
c:
	m.G0 = b + 32
	return g
b:
	Fn3532(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = h
		goto c
	}
a:
	return 0
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, bn, cl, bo, b4, b5, cm, cn, co, cp, c, bp, aL, af, t, b6 i
	var bq, br, bs, bt, bu, bv, bw, k, ag, aM, ah, n, ai, aN, aj, ak i
	var bx, by, bz, al, am, an, ao, bA, bB, bC, ap, aq, ar, as, bD, bE i
	var bF, at, w, x, e, y, aO, z, o, A, aP, C, D, E, F, G i
	var H, K, L, N, O, au, bG, bH, b7, f, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, cq, b8, bI, cr, b9, ca, cs, cb i
	var ct, cc, bJ, cd, cu, cv, cw, cx, d, bK, a4, av, P, ce, bL, bM i
	var bN, bO, bP, bQ, bR, l, aw, a5, ax, q, ay, a6, az, aA, bS, bT i
	var bU, aB, aC, aD, aE, bV, bW, bX, aF, aG, aH, aI, bY, bZ, b0, aJ i
	var Q, R, g, S, a7, T, r, U, a8, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, aK, b1, b2, cf, h, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, cy, cg, b3, cz, ch, ci, cA, cj, cB, ck i
	var cC, cD, cE, cF, cG i
	var cH j
	s = l1 + 24
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	cl = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(s+bn)), 0, 1))) = b(cl)
	bo = bn + 1
	if 57 <= u(bo) {
		b4 = 0
		b5 = 63 - bn
		if b5 == b4 {
		} else {
			base.MemoryFill(m, s+bo, i(0), b5)
		}
		cm = *I(p.Add(a, v(u(l1))+12))
		cn = *I(p.Add(a, v(u(l1))+8))
		co = *I(p.Add(a, v(u(l1))+4))
		cp = *I(p.Add(a, u(l1)))
		c = s
		bp = 1
		aL = cm
		af = cn
		t = co
		b6 = cp
		for {
			if bp == 0 {
				break
			}
			bq = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
			br = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
			bs = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			bu = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
			bv = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
			bw = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
			k = 3
			ag = base.I32_rotl(bt+((af^aL)&t^aL+b6), k)
			aM = 7
			ah = base.I32_rotl(br+aL+(ag&(t^af)^af), aM)
			n = 11
			ai = base.I32_rotl(bs+af+(ah&(ag^t)^t), n)
			aN = 19
			aj = base.I32_rotl(bq+t+(ai&(ah^ag)^ag), aN)
			ak = base.I32_rotl(bw+ag+(aj&(ai^ah)^ah), k)
			bx = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
			by = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
			bz = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
			al = base.I32_rotl(bz+ah+(ak&(aj^ai)^ai), aM)
			am = base.I32_rotl(by+ai+(al&(ak^aj)^aj), n)
			an = base.I32_rotl(bx+aj+(am&(al^ak)^ak), aN)
			ao = base.I32_rotl(bv+ak+(an&(am^al)^al), k)
			bA = *I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4)))
			bB = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
			bC = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
			ap = base.I32_rotl(bC+al+(ao&(an^am)^am), aM)
			aq = base.I32_rotl(bB+am+(ap&(ao^an)^an), n)
			ar = base.I32_rotl(bA+an+(aq&(ap^ao)^ao), aN)
			as = base.I32_rotl(bu+ao+(ar&(aq^ap)^ap), k)
			bD = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
			bE = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
			bF = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
			at = base.I32_rotl(bF+ap+(as&(ar^aq)^aq), aM)
			w = base.I32_rotl(bE+aq+(at&(as^ar)^ar), n)
			x = base.I32_rotl(bD+ar+(w&(at^as)^as), aN)
			e = 1518500249
			y = base.I32_rotl(bt+as+(x&(w|at)|w&at)+e, k)
			aO = 5
			z = base.I32_rotl(bw+at+(y&(x|w)|x&w)+e, aO)
			o = 9
			A = base.I32_rotl(bv+w+(z&(y|x)|y&x)+e, o)
			aP = 13
			C = base.I32_rotl(bu+x+(A&(z|y)|z&y)+e, aP)
			D = base.I32_rotl(br+y+(C&(A|z)|A&z)+e, k)
			E = base.I32_rotl(bz+z+(D&(C|A)|C&A)+e, aO)
			F = base.I32_rotl(bC+A+(E&(D|C)|D&C)+e, o)
			G = base.I32_rotl(bF+C+(F&(E|D)|E&D)+e, aP)
			H = base.I32_rotl(bs+D+(G&(F|E)|F&E)+e, k)
			K = base.I32_rotl(by+E+(H&(G|F)|G&F)+e, aO)
			L = base.I32_rotl(bB+F+(K&(H|G)|H&G)+e, o)
			N = base.I32_rotl(bE+G+(L&(K|H)|K&H)+e, aP)
			O = base.I32_rotl(bq+H+(N&(L|K)|L&K)+e, k)
			au = base.I32_rotl(bx+K+(O&(N|L)|N&L)+e, aO)
			bG = base.I32_rotl(bA+L+(au&(O|N)|O&N)+e, o)
			bH = base.I32_rotl(bD+N+(bG&(au|O)|au&O)+e, aP)
			b7 = bH ^ bG
			f = 1859775393
			aQ = base.I32_rotl(bt+O+(b7^au)+f, k)
			aR = base.I32_rotl(bv+au+(b7^aQ)+f, o)
			aS = base.I32_rotl(bw+bG+(aQ^bH^aR)+f, n)
			aT = 15
			aU = base.I32_rotl(bu+bH+(aR^aQ^aS)+f, aT)
			aV = base.I32_rotl(bs+aQ+(aS^aR^aU)+f, k)
			aW = base.I32_rotl(bB+aR+(aU^aS^aV)+f, o)
			aX = base.I32_rotl(by+aS+(aV^aU^aW)+f, n)
			aY = base.I32_rotl(bE+aU+(aW^aV^aX)+f, aT)
			aZ = base.I32_rotl(br+aV+(aX^aW^aY)+f, k)
			a0 = base.I32_rotl(bC+aW+(aY^aX^aZ)+f, o)
			a1 = base.I32_rotl(bz+aX+(aZ^aY^a0)+f, n)
			a2 = base.I32_rotl(bF+aY+(a0^aZ^a1)+f, aT)
			a3 = base.I32_rotl(bq+aZ+(a1^a0^a2)+f, k)
			cq = *I(p.Add(a, u(l1)))
			b8 = a3 + cq
			*I(p.Add(a, u(l1))) = b8
			bI = base.I32_rotl(bA+a0+(a2^a1^a3)+f, o)
			cr = *I(p.Add(a, v(u(l1))+12))
			b9 = bI + cr
			*I(p.Add(a, v(u(l1))+12)) = b9
			ca = base.I32_rotl(bx+a1+(a3^a2^bI)+f, n)
			cs = *I(p.Add(a, v(u(l1))+8))
			cb = ca + cs
			*I(p.Add(a, v(u(l1))+8)) = cb
			ct = *I(p.Add(a, v(u(l1))+4))
			cc = base.I32_rotl(bD+a2+(bI^a3^ca)+f, aT) + ct
			*I(p.Add(a, v(u(l1))+4)) = cc
			c = c + 64
			bp = bp + -1
			aL = b9
			af = cb
			t = cc
			b6 = b8
			continue
			break
		}
		bJ = b4
	} else {
		bJ = bo
	}
	cd = 56 - bJ
	if cd == 0 {
	} else {
		base.MemoryFill(m, s+bJ, i(0), cd)
	}
	cH = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+80)) = cH
	cu = *I(p.Add(a, v(u(l1))+12))
	cv = *I(p.Add(a, v(u(l1))+8))
	cw = *I(p.Add(a, v(u(l1))+4))
	cx = *I(p.Add(a, u(l1)))
	d = s
	bK = 1
	a4 = cu
	av = cv
	P = cw
	ce = cx
	for {
		if bK == 0 {
			break
		}
		bL = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
		bM = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
		bN = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
		bO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		bP = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
		bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
		bR = *I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4)))
		l = 3
		aw = base.I32_rotl(bO+((av^a4)&P^a4+ce), l)
		a5 = 7
		ax = base.I32_rotl(bM+a4+(aw&(P^av)^av), a5)
		q = 11
		ay = base.I32_rotl(bN+av+(ax&(aw^P)^P), q)
		a6 = 19
		az = base.I32_rotl(bL+P+(ay&(ax^aw)^aw), a6)
		aA = base.I32_rotl(bR+aw+(az&(ay^ax)^ax), l)
		bS = *I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4)))
		bT = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
		bU = *I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4)))
		aB = base.I32_rotl(bU+ax+(aA&(az^ay)^ay), a5)
		aC = base.I32_rotl(bT+ay+(aB&(aA^az)^az), q)
		aD = base.I32_rotl(bS+az+(aC&(aB^aA)^aA), a6)
		aE = base.I32_rotl(bQ+aA+(aD&(aC^aB)^aB), l)
		bV = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
		bW = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
		bX = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
		aF = base.I32_rotl(bX+aB+(aE&(aD^aC)^aC), a5)
		aG = base.I32_rotl(bW+aC+(aF&(aE^aD)^aD), q)
		aH = base.I32_rotl(bV+aD+(aG&(aF^aE)^aE), a6)
		aI = base.I32_rotl(bP+aE+(aH&(aG^aF)^aF), l)
		bY = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
		bZ = *I(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 4)))
		b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 4)))
		aJ = base.I32_rotl(b0+aF+(aI&(aH^aG)^aG), a5)
		Q = base.I32_rotl(bZ+aG+(aJ&(aI^aH)^aH), q)
		R = base.I32_rotl(bY+aH+(Q&(aJ^aI)^aI), a6)
		g = 1518500249
		S = base.I32_rotl(bO+aI+(R&(Q|aJ)|Q&aJ)+g, l)
		a7 = 5
		T = base.I32_rotl(bR+aJ+(S&(R|Q)|R&Q)+g, a7)
		r = 9
		U = base.I32_rotl(bQ+Q+(T&(S|R)|S&R)+g, r)
		a8 = 13
		V = base.I32_rotl(bP+R+(U&(T|S)|T&S)+g, a8)
		W = base.I32_rotl(bM+S+(V&(U|T)|U&T)+g, l)
		X = base.I32_rotl(bU+T+(W&(V|U)|V&U)+g, a7)
		Y = base.I32_rotl(bX+U+(X&(W|V)|W&V)+g, r)
		Z = base.I32_rotl(b0+V+(Y&(X|W)|X&W)+g, a8)
		aa = base.I32_rotl(bN+W+(Z&(Y|X)|Y&X)+g, l)
		ab = base.I32_rotl(bT+X+(aa&(Z|Y)|Z&Y)+g, a7)
		ac = base.I32_rotl(bW+Y+(ab&(aa|Z)|aa&Z)+g, r)
		ad = base.I32_rotl(bZ+Z+(ac&(ab|aa)|ab&aa)+g, a8)
		ae = base.I32_rotl(bL+aa+(ad&(ac|ab)|ac&ab)+g, l)
		aK = base.I32_rotl(bS+ab+(ae&(ad|ac)|ad&ac)+g, a7)
		b1 = base.I32_rotl(bV+ac+(aK&(ae|ad)|ae&ad)+g, r)
		b2 = base.I32_rotl(bY+ad+(b1&(aK|ae)|aK&ae)+g, a8)
		cf = b2 ^ b1
		h = 1859775393
		a9 = base.I32_rotl(bO+ae+(cf^aK)+h, l)
		ba = base.I32_rotl(bQ+aK+(cf^a9)+h, r)
		bb = base.I32_rotl(bR+b1+(a9^b2^ba)+h, q)
		bc = 15
		bd = base.I32_rotl(bP+b2+(ba^a9^bb)+h, bc)
		be = base.I32_rotl(bN+a9+(bb^ba^bd)+h, l)
		bf = base.I32_rotl(bW+ba+(bd^bb^be)+h, r)
		bg = base.I32_rotl(bT+bb+(be^bd^bf)+h, q)
		bh = base.I32_rotl(bZ+bd+(bf^be^bg)+h, bc)
		bi = base.I32_rotl(bM+be+(bg^bf^bh)+h, l)
		bj = base.I32_rotl(bX+bf+(bh^bg^bi)+h, r)
		bk = base.I32_rotl(bU+bg+(bi^bh^bj)+h, q)
		bl = base.I32_rotl(b0+bh+(bj^bi^bk)+h, bc)
		bm = base.I32_rotl(bL+bi+(bk^bj^bl)+h, l)
		cy = *I(p.Add(a, u(l1)))
		cg = bm + cy
		*I(p.Add(a, u(l1))) = cg
		b3 = base.I32_rotl(bV+bj+(bl^bk^bm)+h, r)
		cz = *I(p.Add(a, v(u(l1))+12))
		ch = b3 + cz
		*I(p.Add(a, v(u(l1))+12)) = ch
		ci = base.I32_rotl(bS+bk+(bm^bl^b3)+h, q)
		cA = *I(p.Add(a, v(u(l1))+8))
		cj = ci + cA
		*I(p.Add(a, v(u(l1))+8)) = cj
		cB = *I(p.Add(a, v(u(l1))+4))
		ck = base.I32_rotl(bY+bl+(b3^bm^ci)+h, bc) + cB
		*I(p.Add(a, v(u(l1))+4)) = ck
		d = d + 64
		bK = bK + -1
		a4 = ch
		av = cj
		P = ck
		ce = cg
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+88)) = 0
	Fn3737(m, s, 64)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		return 0
	}
	cD = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = cD
	cE = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = cE
	cF = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = cF
	cG = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = cG
	return 1
}
func Fn4052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, cJ, c5, cK, cQ, cR, c6, c7, c8, c9, c, cL, bJ, ax, g, cS i
	var ay, bK, bL, bM, bN, bO, bP, az, bQ, aA, bR, bS, l, aB, bT, bU i
	var n, bV, o, bW, q, r, bX, bY, s, t, w, x, bZ, b0, y, z i
	var A, C, b1, b2, aC, D, E, b3, F, b4, G, b5, H, K, L, N i
	var O, P, Q, R, S, T, U, aD, b6, cT, aE, aF, b7, aG, aH, b8 i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, e, b9, aV i
	var ca, aW, cb, aX, cc, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, da i
	var cU, cd, db, cV, cM, dc, cW, dd, cX, cN, cY, de, df, dg, dh, d i
	var cO, ce, a8, h, cZ, a9, cf, cg, ch, ci, cj, ck, ba, cl, bb, cm i
	var cn, V, bc, co, cp, W, cq, X, cr, Y, Z, cs, ct, aa, ab, ac i
	var ad, cu, cv, ae, af, ag, ah, cw, cx, bd, ai, aj, cy, ak, cz, al i
	var cA, am, an, ao, ap, aq, ar, as, at, au, av, aw, be, cB, c0, bf i
	var bg, cC, bh, bi, cD, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, f, cE, bw, cF, bx, cG, by, cH, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, di, c1, cI, dj, c2, cP, dk, c3, dl, c4, dm, dn i
	var do, dp, dq i
	var dr j
	k = l1 + 24
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	c5 = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(k+cJ)), 0, 1))) = b(c5)
	cK = cJ + 1
	if 57 <= u(cK) {
		cQ = 0
		cR = 63 - cJ
		if cR == cQ {
		} else {
			base.MemoryFill(m, k+cK, i(0), cR)
		}
		c6 = *I(p.Add(a, v(u(l1))+12))
		c7 = *I(p.Add(a, v(u(l1))+8))
		c8 = *I(p.Add(a, v(u(l1))+4))
		c9 = *I(p.Add(a, u(l1)))
		c = k
		cL = 1
		bJ = c6
		ax = c7
		g = c8
		cS = c9
		for {
			if cL == 0 {
				break
			}
			ay = 16
			bK = *I(p.Add(a, base.MemoryEA(m, v(u(c+ay)), 0, 4)))
			bL = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
			bM = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
			bN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			bO = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
			bP = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
			az = 4
			bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 4)))
			aA = 20
			bR = *I(p.Add(a, base.MemoryEA(m, v(u(c+aA)), 0, 4)))
			bS = 7
			l = base.I32_rotl(bN+(cS+((ax^bJ)&g^bJ))+-680876936, bS) + g
			aB = 12
			bT = *I(p.Add(a, base.MemoryEA(m, v(u(c+aB)), 0, 4)))
			bU = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			n = base.I32_rotl(bJ+bQ+(l&(g^ax)^ax)+-389564586, aB) + l
			bV = 17
			o = base.I32_rotl(ax+bU+(n&(l^g)^g)+606105819, bV) + n
			bW = 22
			q = base.I32_rotl(g+bT+(o&(n^l)^l)+-1044525330, bW) + o
			r = base.I32_rotl(bK+l+(q&(o^n)^n)+-176418897, bS) + q
			bX = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
			bY = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
			s = base.I32_rotl(n+bR+(r&(q^o)^o)+1200080426, aB) + r
			t = base.I32_rotl(o+bY+(s&(r^q)^q)+-1473231341, bV) + s
			w = base.I32_rotl(q+bX+(t&(s^r)^r)+-45705983, bW) + t
			x = base.I32_rotl(bL+r+(w&(t^s)^s)+1770035416, bS) + w
			bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4)))
			b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
			y = base.I32_rotl(s+bO+(x&(w^t)^t)+-1958414417, aB) + x
			z = base.I32_rotl(b0+t+(y&(x^w)^w)+-42063, bV) + y
			A = base.I32_rotl(bZ+w+(z&(y^x)^x)+-1990404162, bW) + z
			C = base.I32_rotl(bM+x+(A&(z^y)^y)+1804603682, bS) + A
			b1 = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
			b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
			aC = base.I32_rotl(bP+y+(C&(A^z)^z)+-40341101, aB) + C
			D = base.I32_rotl(b2+z+(aC&(C^A)^A)+-1502002290, bV) + aC
			E = base.I32_rotl(b1+A+(D&(aC^C)^C)+1236535329, bW) + D
			b3 = 5
			F = base.I32_rotl(bQ+C+((E^D)&aC^D)+-165796510, b3) + E
			b4 = 9
			G = base.I32_rotl(bY+aC+((F^E)&D^E)+-1069501632, b4) + F
			b5 = 14
			H = base.I32_rotl(bZ+D+((G^F)&E^F)+643717713, b5) + G
			K = base.I32_rotl(bN+E+((H^G)&F^G)+-373897302, aA) + H
			L = base.I32_rotl(bR+F+((K^H)&G^H)+-701558691, b3) + K
			N = base.I32_rotl(b0+G+((L^K)&H^K)+38016083, b4) + L
			O = base.I32_rotl(b1+H+((N^L)&K^L)+-660478335, b5) + N
			P = base.I32_rotl(bK+K+((O^N)&L^N)+-405537848, aA) + O
			Q = base.I32_rotl(bO+L+((P^O)&N^O)+568446438, b3) + P
			R = base.I32_rotl(b2+N+((Q^P)&O^P)+-1019803690, b4) + Q
			S = base.I32_rotl(bT+O+((R^Q)&P^Q)+-187363961, b5) + R
			T = base.I32_rotl(bL+P+((S^R)&Q^R)+1163531501, aA) + S
			U = base.I32_rotl(bP+Q+((T^S)&R^S)+-1444681467, b3) + T
			aD = base.I32_rotl(bU+R+((U^T)&S^T)+-51403784, b4) + U
			b6 = base.I32_rotl(bX+S+((aD^U)&T^U)+1735328473, b5) + aD
			cT = b6 ^ aD
			aE = base.I32_rotl(bM+T+(cT&U^aD)+-1926607734, aA) + b6
			aF = base.I32_rotl(bR+U+(cT^aE)+-378558, az) + aE
			b7 = 11
			aG = base.I32_rotl(bL+aD+(aE^b6^aF)+-2022574463, b7) + aF
			aH = base.I32_rotl(bZ+b6+(aF^aE^aG)+1839030562, ay) + aG
			b8 = 23
			aI = base.I32_rotl(b2+aE+(aG^aF^aH)+-35309556, b8) + aH
			aJ = base.I32_rotl(bQ+aF+(aH^aG^aI)+-1530992060, az) + aI
			aK = base.I32_rotl(bK+aG+(aI^aH^aJ)+1272893353, b7) + aJ
			aL = base.I32_rotl(bX+aH+(aJ^aI^aK)+-155497632, ay) + aK
			aM = base.I32_rotl(b0+aI+(aK^aJ^aL)+-1094730640, b8) + aL
			aN = base.I32_rotl(bP+aJ+(aL^aK^aM)+681279174, az) + aM
			aO = base.I32_rotl(bN+aK+(aM^aL^aN)+-358537222, b7) + aN
			aP = base.I32_rotl(bT+aL+(aN^aM^aO)+-722521979, ay) + aO
			aQ = base.I32_rotl(bY+aM+(aO^aN^aP)+76029189, b8) + aP
			aR = base.I32_rotl(bO+aN+(aP^aO^aQ)+-640364487, az) + aQ
			aS = base.I32_rotl(bM+aO+(aQ^aP^aR)+-421815835, b7) + aR
			aT = base.I32_rotl(b1+aP+(aR^aQ^aS)+530742520, ay) + aS
			aU = base.I32_rotl(bU+aQ+(aS^aR^aT)+-995338651, b8) + aT
			e = -1
			b9 = 6
			aV = base.I32_rotl(bN+aR+(aU|(aS^e)^aT)+-198630844, b9) + aU
			ca = 10
			aW = base.I32_rotl(bX+aS+(aV|(aT^e)^aU)+1126891415, ca) + aV
			cb = 15
			aX = base.I32_rotl(b2+aT+(aW|(aU^e)^aV)+-1416354905, cb) + aW
			cc = 21
			aY = base.I32_rotl(bR+aU+(aX|(aV^e)^aW)+-57434055, cc) + aX
			aZ = base.I32_rotl(bM+aV+(aY|(aW^e)^aX)+1700485571, b9) + aY
			a0 = base.I32_rotl(bT+aW+(aZ|(aX^e)^aY)+-1894986606, ca) + aZ
			a1 = base.I32_rotl(b0+aX+(a0|(aY^e)^aZ)+-1051523, cb) + a0
			a2 = base.I32_rotl(bQ+aY+(a1|(aZ^e)^a0)+-2054922799, cc) + a1
			a3 = base.I32_rotl(bL+aZ+(a2|(a0^e)^a1)+1873313359, b9) + a2
			a4 = base.I32_rotl(b1+a0+(a3|(a1^e)^a2)+-30611744, ca) + a3
			a5 = base.I32_rotl(bY+a1+(a4|(a2^e)^a3)+-1560198380, cb) + a4
			a6 = base.I32_rotl(bP+a2+(a5|(a3^e)^a4)+1309151649, cc) + a5
			a7 = base.I32_rotl(bK+a3+(a6|(a4^e)^a5)+-145523070, b9) + a6
			da = *I(p.Add(a, u(l1)))
			cU = a7 + da
			*I(p.Add(a, u(l1))) = cU
			cd = base.I32_rotl(bZ+a4+(a7|(a5^e)^a6)+-1120210379, ca) + a7
			db = *I(p.Add(a, v(u(l1))+12))
			cV = cd + db
			*I(p.Add(a, v(u(l1))+12)) = cV
			cM = base.I32_rotl(bU+a5+(cd|(a6^e)^a7)+718787259, cb) + cd
			dc = *I(p.Add(a, v(u(l1))+8))
			cW = cM + dc
			*I(p.Add(a, v(u(l1))+8)) = cW
			dd = *I(p.Add(a, v(u(l1))+4))
			cX = cM + dd + base.I32_rotl(bO+a6+(cM|(a7^e)^cd)+-343485551, cc)
			*I(p.Add(a, v(u(l1))+4)) = cX
			c = c + 64
			cL = cL + e
			bJ = cV
			ax = cW
			g = cX
			cS = cU
			continue
			break
		}
		cN = cQ
	} else {
		cN = cK
	}
	cY = 56 - cN
	if cY == 0 {
	} else {
		base.MemoryFill(m, k+cN, i(0), cY)
	}
	dr = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+80)) = dr
	de = *I(p.Add(a, v(u(l1))+12))
	df = *I(p.Add(a, v(u(l1))+8))
	dg = *I(p.Add(a, v(u(l1))+4))
	dh = *I(p.Add(a, u(l1)))
	d = k
	cO = 1
	ce = de
	a8 = df
	h = dg
	cZ = dh
	for {
		if cO == 0 {
			break
		}
		a9 = 16
		cf = *I(p.Add(a, base.MemoryEA(m, v(u(d+a9)), 0, 4)))
		cg = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
		ch = *I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4)))
		ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		cj = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
		ck = *I(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 4)))
		ba = 4
		cl = *I(p.Add(a, base.MemoryEA(m, v(u(d+ba)), 0, 4)))
		bb = 20
		cm = *I(p.Add(a, base.MemoryEA(m, v(u(d+bb)), 0, 4)))
		cn = 7
		V = base.I32_rotl(ci+(cZ+((a8^ce)&h^ce))+-680876936, cn) + h
		bc = 12
		co = *I(p.Add(a, base.MemoryEA(m, v(u(d+bc)), 0, 4)))
		cp = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
		W = base.I32_rotl(ce+cl+(V&(h^a8)^a8)+-389564586, bc) + V
		cq = 17
		X = base.I32_rotl(a8+cp+(W&(V^h)^h)+606105819, cq) + W
		cr = 22
		Y = base.I32_rotl(h+co+(X&(W^V)^V)+-1044525330, cr) + X
		Z = base.I32_rotl(cf+V+(Y&(X^W)^W)+-176418897, cn) + Y
		cs = *I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4)))
		ct = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
		aa = base.I32_rotl(W+cm+(Z&(Y^X)^X)+1200080426, bc) + Z
		ab = base.I32_rotl(X+ct+(aa&(Z^Y)^Y)+-1473231341, cq) + aa
		ac = base.I32_rotl(Y+cs+(ab&(aa^Z)^Z)+-45705983, cr) + ab
		ad = base.I32_rotl(cg+Z+(ac&(ab^aa)^aa)+1770035416, cn) + ac
		cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
		cv = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
		ae = base.I32_rotl(aa+cj+(ad&(ac^ab)^ab)+-1958414417, bc) + ad
		af = base.I32_rotl(cv+ab+(ae&(ad^ac)^ac)+-42063, cq) + ae
		ag = base.I32_rotl(cu+ac+(af&(ae^ad)^ad)+-1990404162, cr) + af
		ah = base.I32_rotl(ch+ad+(ag&(af^ae)^ae)+1804603682, cn) + ag
		cw = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
		cx = *I(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 4)))
		bd = base.I32_rotl(ck+ae+(ah&(ag^af)^af)+-40341101, bc) + ah
		ai = base.I32_rotl(cx+af+(bd&(ah^ag)^ag)+-1502002290, cq) + bd
		aj = base.I32_rotl(cw+ag+(ai&(bd^ah)^ah)+1236535329, cr) + ai
		cy = 5
		ak = base.I32_rotl(cl+ah+((aj^ai)&bd^ai)+-165796510, cy) + aj
		cz = 9
		al = base.I32_rotl(ct+bd+((ak^aj)&ai^aj)+-1069501632, cz) + ak
		cA = 14
		am = base.I32_rotl(cu+ai+((al^ak)&aj^ak)+643717713, cA) + al
		an = base.I32_rotl(ci+aj+((am^al)&ak^al)+-373897302, bb) + am
		ao = base.I32_rotl(cm+ak+((an^am)&al^am)+-701558691, cy) + an
		ap = base.I32_rotl(cv+al+((ao^an)&am^an)+38016083, cz) + ao
		aq = base.I32_rotl(cw+am+((ap^ao)&an^ao)+-660478335, cA) + ap
		ar = base.I32_rotl(cf+an+((aq^ap)&ao^ap)+-405537848, bb) + aq
		as = base.I32_rotl(cj+ao+((ar^aq)&ap^aq)+568446438, cy) + ar
		at = base.I32_rotl(cx+ap+((as^ar)&aq^ar)+-1019803690, cz) + as
		au = base.I32_rotl(co+aq+((at^as)&ar^as)+-187363961, cA) + at
		av = base.I32_rotl(cg+ar+((au^at)&as^at)+1163531501, bb) + au
		aw = base.I32_rotl(ck+as+((av^au)&at^au)+-1444681467, cy) + av
		be = base.I32_rotl(cp+at+((aw^av)&au^av)+-51403784, cz) + aw
		cB = base.I32_rotl(cs+au+((be^aw)&av^aw)+1735328473, cA) + be
		c0 = cB ^ be
		bf = base.I32_rotl(ch+av+(c0&aw^be)+-1926607734, bb) + cB
		bg = base.I32_rotl(cm+aw+(c0^bf)+-378558, ba) + bf
		cC = 11
		bh = base.I32_rotl(cg+be+(bf^cB^bg)+-2022574463, cC) + bg
		bi = base.I32_rotl(cu+cB+(bg^bf^bh)+1839030562, a9) + bh
		cD = 23
		bj = base.I32_rotl(cx+bf+(bh^bg^bi)+-35309556, cD) + bi
		bk = base.I32_rotl(cl+bg+(bi^bh^bj)+-1530992060, ba) + bj
		bl = base.I32_rotl(cf+bh+(bj^bi^bk)+1272893353, cC) + bk
		bm = base.I32_rotl(cs+bi+(bk^bj^bl)+-155497632, a9) + bl
		bn = base.I32_rotl(cv+bj+(bl^bk^bm)+-1094730640, cD) + bm
		bo = base.I32_rotl(ck+bk+(bm^bl^bn)+681279174, ba) + bn
		bp = base.I32_rotl(ci+bl+(bn^bm^bo)+-358537222, cC) + bo
		bq = base.I32_rotl(co+bm+(bo^bn^bp)+-722521979, a9) + bp
		br = base.I32_rotl(ct+bn+(bp^bo^bq)+76029189, cD) + bq
		bs = base.I32_rotl(cj+bo+(bq^bp^br)+-640364487, ba) + br
		bt = base.I32_rotl(ch+bp+(br^bq^bs)+-421815835, cC) + bs
		bu = base.I32_rotl(cw+bq+(bs^br^bt)+530742520, a9) + bt
		bv = base.I32_rotl(cp+br+(bt^bs^bu)+-995338651, cD) + bu
		f = -1
		cE = 6
		bw = base.I32_rotl(ci+bs+(bv|(bt^f)^bu)+-198630844, cE) + bv
		cF = 10
		bx = base.I32_rotl(cs+bt+(bw|(bu^f)^bv)+1126891415, cF) + bw
		cG = 15
		by = base.I32_rotl(cx+bu+(bx|(bv^f)^bw)+-1416354905, cG) + bx
		cH = 21
		bz = base.I32_rotl(cm+bv+(by|(bw^f)^bx)+-57434055, cH) + by
		bA = base.I32_rotl(ch+bw+(bz|(bx^f)^by)+1700485571, cE) + bz
		bB = base.I32_rotl(co+bx+(bA|(by^f)^bz)+-1894986606, cF) + bA
		bC = base.I32_rotl(cv+by+(bB|(bz^f)^bA)+-1051523, cG) + bB
		bD = base.I32_rotl(cl+bz+(bC|(bA^f)^bB)+-2054922799, cH) + bC
		bE = base.I32_rotl(cg+bA+(bD|(bB^f)^bC)+1873313359, cE) + bD
		bF = base.I32_rotl(cw+bB+(bE|(bC^f)^bD)+-30611744, cF) + bE
		bG = base.I32_rotl(ct+bC+(bF|(bD^f)^bE)+-1560198380, cG) + bF
		bH = base.I32_rotl(ck+bD+(bG|(bE^f)^bF)+1309151649, cH) + bG
		bI = base.I32_rotl(cf+bE+(bH|(bF^f)^bG)+-145523070, cE) + bH
		di = *I(p.Add(a, u(l1)))
		c1 = bI + di
		*I(p.Add(a, u(l1))) = c1
		cI = base.I32_rotl(cu+bF+(bI|(bG^f)^bH)+-1120210379, cF) + bI
		dj = *I(p.Add(a, v(u(l1))+12))
		c2 = cI + dj
		*I(p.Add(a, v(u(l1))+12)) = c2
		cP = base.I32_rotl(cp+bG+(cI|(bH^f)^bI)+718787259, cG) + cI
		dk = *I(p.Add(a, v(u(l1))+8))
		c3 = cP + dk
		*I(p.Add(a, v(u(l1))+8)) = c3
		dl = *I(p.Add(a, v(u(l1))+4))
		c4 = cP + dl + base.I32_rotl(cj+bH+(cP|(bI^f)^cI)+-343485551, cH)
		*I(p.Add(a, v(u(l1))+4)) = c4
		d = d + 64
		cO = cO + f
		ce = c2
		a8 = c3
		h = c4
		cZ = c1
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+88)) = 0
	Fn3737(m, k, 64)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		return 0
	}
	dn = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = dn
	do = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = do
	dp = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = dp
	dq = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = dq
	return 1
}
func Fn4115(m *base.Module) {
	a := m.M
	var e, f, l, b, n, o, q, c, g, r, d, s, h, j, t i
	e = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17638412, 4))) = e
	f = Fn4025(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, k[3])) = f
	if f == 0 {
		goto b
	}
	b = Fn3451(m, 1191, 1192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 1196
	*I(p.Add(a, v(u(b))+20)) = 1195
	*I(p.Add(a, v(u(b))+12)) = 1193
	*I(p.Add(a, v(u(b))+16)) = 1194
c:
	*I(p.Add(a, k[4])) = b
	o = *I(p.Add(a, k[3]))
	c = o
	g = b
d:
	if g != 0 {
		h = c
		j = 1
		goto e
	}
	Fn4029(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, k[3])) = d
	s = *I(p.Add(a, k[4]))
	h = d
	j = base.B2i32(s != d)
e:
	t = 0
	*I(p.Add(a, k[5])) = j & base.B2i32(h != t)
	return
a:
	return
b:
	q = *I(p.Add(a, k[4]))
	c = e
	g = q
	goto d
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, o, q, r, g, s, h, c, t, j, w, x, k i
	var y, d, z, A, e i
	b = Fn4474(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if b == 14759196 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto d
	}
	n = m.T0[f].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
c:
	h = 0
	c = Fn4476(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		e = h
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j == 0 {
		goto e
	}
	w = Fn3961(m, j, 1, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
d:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531579, 450, 37799)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 36, 101, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -1
b:
	return e
e:
	k = Fn4479(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k == 0 {
		e = h
		goto b
	}
	d = 0
	z = Fn4454(m, k, l1, l2, l3, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, o, q, r, g, s, h, c, t, j, w, x, k i
	var y, d, z, A, e i
	b = Fn4474(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if b == 14759196 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto d
	}
	n = m.T0[f].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
c:
	h = 0
	c = Fn4476(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		e = h
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j == 0 {
		goto e
	}
	w = Fn3961(m, j, 0, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
d:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531579, 489, 37818)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 36, 101, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -1
b:
	return e
e:
	k = Fn4484(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k == 0 {
		e = h
		goto b
	}
	d = 0
	z = Fn4454(m, k, l1, l2, l3, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
}
func Fn4584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, k, l, n, o, q, r, c, d, s, t i
	var w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 530075, 138, 37548)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 3, 107, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if k != -1 {
		goto f
	}
	*I(p.Add(a, v(u(l2))+20)) = 0
b:
	if l1 == 0 {
		goto g
	}
	o = *I(p.Add(a, v(u(l2))+4))
	q = Fn1369(m, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
g:
	c = *I(p.Add(a, u(l2)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if d == 0 {
		goto h
	}
	s = Fn1455(m, l0, l0, c, d, l3)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
h:
	w = *I(p.Add(a, v(u(l2))+12))
	x = Fn1447(m, l0, l0, c, w, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
c:
	return 0
f:
	l = Fn4582(m, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, l, n, o, q, r, s, t, w, x, y, z, A, B, C, d i
	var D, h, j, b, e, f, E, F, G, c, H, J, K, L, N, O i
	var P, Q, R, k i
	_, _, _, _, _, _, _, _ = l, q, t, y, B, J, N, Q
	if l0 != 0 {
		goto c
	}
	k = 0
d:
	return k
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		return 1
	}
	l = Fn4792(m, l1, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = Fn4792(m, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	t = Fn4792(m, l2, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	y = Fn4792(m, l2, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	B = Fn4792(m, l3, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	h = Fn4797(m, D)
	a = m.M
	if d < h {
		goto e
	}
	j = d
f:
	b = d
g:
	if j == b {
		k = 1
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+76))
	f = 0
	if e == f {
		c = f
		goto b
	}
	if b < 0 {
		c = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if E <= b {
		c = 0
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+b<<2)), 0, 4)))
	c = G
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = Fn4792(m, l1, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	N = Fn4792(m, l2, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Q = Fn4792(m, l3, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		b = b + 1
		goto g
	}
a:
	return 0
e:
	j = h
	goto f
}
func Fn4735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, b, J, K, L, N, O, P, Q, R, S, T, U, V i
	var r, h, d, W, e, s, t, f, w, x, X, y, Y, z, g, j i
	var Z, aa, k, ab, l, A, ac, B, ad, n, C, D, E, o, q, ae i
	var af, F i
	Fn1421(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn1423(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = Fn1423(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	l = 0
d:
	if l1 == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if A == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l1))+36)) = A + -1
k:
	return l
a:
	return 0
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = K | 4
	L = Fn1373(m, b, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	P = *I(p.Add(a, v(u(l0))+20))
	Q = Fn1665(m, c, b, O, P, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+20))
	U = Fn1665(m, c, c, S, T, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	if b == 0 {
		goto l
	}
	if c != 0 {
		goto m
	}
l:
	if b != 0 {
		goto n
	}
	r = base.B2i32(c != 0)
o:
	j = r
f:
	if j == 0 {
		l = 1
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 525410, 454, 65434)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 177, k, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = k
	goto d
m:
	h = *I(p.Add(a, v(u(b))+12))
	if h != 0 {
		goto p
	}
	d = 1
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if h != W {
		g = d
		goto b
	}
	e = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(c))+4))
	if s < e {
		g = d
		goto b
	}
	if h != 0 {
		goto r
	}
	t = -1
s:
	if e < s {
		goto g
	}
	f = e<<2 + -4
	w = e + 1
t:
	x = w + -1
	if 1 <= x {
		goto u
	}
	j = 0
	goto f
n:
	r = -1
	goto o
p:
	d = -1
	goto q
b:
	j = g
	goto f
r:
	t = 1
	goto s
g:
	g = t
	goto b
u:
	X = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(X+f)), 0, 4)))
	Y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+f)), 0, 4)))
	if u(z) < u(y) {
		g = d
		goto b
	}
	if u(z) <= u(y) {
		f = f + -4
		w = x
		goto t
	}
	goto g
e:
	goto k
j:
	ac = *I(p.Add(a, v(u(l1))+24))
	B = ac + -1
	*I(p.Add(a, v(u(l1))+24)) = B
	ad = *I(p.Add(a, v(u(l1))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ad+B<<2)), 0, 4)))
	C = *I(p.Add(a, v(u(l1))+32))
	if u(C) <= u(n) {
		goto h
	}
	D = *I(p.Add(a, v(u(l1))+12))
	E = n - C
	*I(p.Add(a, v(u(l1))+12)) = D + E
	o = E
	q = (D + -1) & 15
v:
	if o == 0 {
		goto h
	}
	if q != 0 {
		goto w
	}
	ae = *I(p.Add(a, v(u(l1))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 320, 4)))
	*I(p.Add(a, v(u(l1))+4)) = af
	F = 15
x:
	o = o + 1
	q = F
	goto v
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 0
	*I(p.Add(a, v(u(l1))+32)) = n
	goto e
w:
	F = q + -1
	goto x
}
func Fn5335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, C, D, E, F, b, G, c, k, l, n, d, e i
	var f, o, q, r, s, t, g, h, w, j i
	if l1 == 0 {
		return base.B2i32(l0 != 0)
	}
	if l0 == 0 {
		return -1
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+4))
	if y == 0 {
		goto f
	}
e:
	z = Fn5602(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto b
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if C == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(l1))+4))
	if D == 0 {
		goto h
	}
g:
	E = Fn5602(m, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		goto b
	}
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = b - G
	if c|b != 0 {
		goto i
	}
	return 0
b:
	return -2
a:
	return 0
i:
	if c != 0 {
		h = c
		goto j
	}
	k = -2
	l = *I(p.Add(a, v(u(l0))+12))
	if l == 0 {
		j = k
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+12))
	if n == 0 {
		j = k
		goto c
	}
	d = 0
	if b == d {
		g = d
		goto d
	}
	e = l
	f = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		e = e + s
		f = f + s
		o = t
		goto k
	}
	g = d
d:
	h = g
j:
	w = 0
	j = base.B2i32(w < h) - base.B2i32(h < w)
c:
	return j
l:
	g = q - r
	goto d
}
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, b, c, l, f, g, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, h, D, j, E, F, d, G i
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn1085(m, e, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	f = 0
	g = b + 12
	if g == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
c:
	o = *I(p.Add(a, v(u(b))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = Fn4149(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 260, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if r == w {
		goto d
	}
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = Fn4149(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 408 {
		d = f
		goto b
	}
	B = *I(p.Add(a, v(u(l2))+260))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	if C != 1172 {
		d = f
		goto b
	}
d:
	h = *I(p.Add(a, u(l2)))
	if h != 0 {
		goto e
	}
	j = 0
f:
	E = m.T0[l3].(func(*base.Module, i, i, i) i)(m, c, j, l2+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
b:
	Fn1088(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = D
	goto f
}
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, k, b, l, c, n, o, q, r, s, d, t, g, w, h, x i
	var j, y, z, A, e i
	_ = r
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn5701(m, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	o = Fn4263(m, c, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn1260(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= o {
		goto c
	}
	e = 1
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	d = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn3734(m, d, 527023, 107)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	if h != 0 {
		goto d
	}
	j = 0
e:
	y = Fn6303(m, g, t, b, l3, l4, l5, l6, j, l0+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn3734(m, g, 527023, 112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = y
	goto b
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = x
	goto e
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, k, b, e, l, n, o, q, r, f, g, d, s, t, w, x i
	var y, z, h, A, j i
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	e = -1
	*I(p.Add(a, v(u(b))+8)) = e
	if l4 == c {
		f = c
		g = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	n = m.T0[l4].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l, b+12, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	j = 0
d:
	m.G0 = b + 16
	return j
b:
	d = Fn6757(m, l1, l2, f, g, l5, l6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	t = Fn4181(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = t
f:
	Fn5624(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = h
	goto d
c:
	q = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, v(u(b))+12))
	f = r
	g = q
	goto b
a:
	return 0
e:
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, v(u(b))+12))
	Fn6756(m, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	goto f
}
func Fn6579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, j, k, c, l, n, f, o, q, r, g, s, d i
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if e != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 810, 236530)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 786690, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, u(b))) = n
	f = Fn1144(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if -1 < f {
		d = f
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 520283, 820, 236530)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 524301, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = 0
		goto b
	}
a:
	return 0
}
func Fn6763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, c, g, q, h, f, r, s, t, w, x i
	var d, y, z, j i
	_ = w
	k = m.G0
	b = k - 16
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531040, 175, 433101)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	j = e
d:
	m.G0 = b + 16
	return j
c:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = Fn1892(m, l2, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g < 1 {
		d = c
		goto b
	}
	h = *I(p.Add(a, v(u(b))+12))
	if h == 0 {
		d = c
		goto b
	}
	f = Fn5701(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	s = Fn1274(m, f, h, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn1260(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = s
b:
	y = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, y, 531040, 97)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = d
		goto d
	}
a:
	return 0
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, l, h, j, k, d, n, o, q, r, s, t, w, e, f, x i
	var y, g, z, b i
	c = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	switch l + -3 {
	case 0:
		goto e
	default:
		b = c
	case 2:
		goto f
	case 3:
		goto g
	}
a:
	return b
c:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn2573(m, 528226, f, 354291)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 57, e, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = g
	goto a
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if n == -1 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto h
	}
	o = *I(p.Add(a, v(u(l0))+20))
	q = Fn2816(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
h:
	if l2 == 0 {
		b = c
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+88))
	t = Fn2816(m, s, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		b = c
		goto a
	}
i:
	e = 174
	f = 198
	goto c
f:
	switch l3 + -672 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	if l3 == 64 {
		k = 51
		goto m
	}
	k = -1
m:
	d = k
d:
	if d != -1 {
		b = c
		goto a
	}
	e = 170
	f = 189
	goto c
e:
	h = 168
	j = 183
	if l1 != 0 {
		e = h
		f = j
		goto c
	}
	if l3 != 0 {
		e = h
		f = j
		goto c
	}
	b = c
	goto a
l:
	d = 53
	goto d
k:
	d = 54
	goto d
j:
	d = 52
	goto d
b:
	return 0
}
func Fn7966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, f, l, c, d, n, g, h, o, q, r, s i
	_ = k
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*S(p.Add(a, v(u(l0))+11)))
	k = base.B2i32(e < 0)
	if e < 0 {
		goto b
	}
	f = 10
c:
	l = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto d
	}
	c = e
e:
	d = Fn9478(m, l1)
	a = m.M
	if u(f-c) < u(d) {
		goto f
	}
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	if e < 0 {
		goto g
	}
	g = l0
h:
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, g+c, l1, d)
i:
	h = c + d
	o = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < o {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = h
k:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 1))) = b(r)
	return l0
a:
	return l0
f:
	Fn7944(m, l0, f, c+d-f, c, c, 0, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	goto a
b:
	f = j&2147483647 + -1
	goto c
d:
	c = l
	goto e
g:
	g = n
	goto h
j:
	q = h & 127
	*B(p.Add(a, v(u(l0))+11)) = b(q)
	goto k
l:
	return 0
}
func Fn8067(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, d, b, h, j, k, l, n, o, e, q, r, s, t i
	var w, x i
	_ = q
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686352
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		goto c
	}
	d = c
	b = c<<2 + -4
d:
	h = *I(p.Add(a, v(u(l0))+36))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+32))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	m.T0[l].(func(*base.Module, i, i, i))(m, 0, l0, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	e = d + -1
	if e != 0 {
		d = e
		b = b + -4
		goto d
	}
c:
	q = Fn8423(m, l0+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+32))
	Fn9058(m, s)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+36))
	Fn9058(m, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn9058(m, w)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn9058(m, x)
	a = m.M
b:
	return l0
e:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, o, q, f, r, c, s, t, d, w, x, y, g, h i
	var z, j, A, C, D, k, E, F i
	_ = E
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+4)) = n
	q = *I(p.Add(a, u(l0)))
	f = -12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 4)))
	c = l0 + r
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+f)), 0, 4)))
	d = l1 + t
	Fn8072(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(c))+72)) = y
	*I(p.Add(a, v(u(d))+72)) = x
	g = 80
	h = c + g
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	j = d + g
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, u(h))) = b(A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = D
	*I(p.Add(a, v(u(d))+76)) = C
	*B(p.Add(a, u(j))) = b(z)
	k = 12
	E = Fn8145(m, l0+k, l1+k)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = e + 16
		return l0
	}
a:
	return 0
}
func Fn8598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 30
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514179
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9696024
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514705
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9696024
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, r, l, f, g, c, s, t, n, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = s
	t = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(t)
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514877
	o = c + n
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9696024
	q = c + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, r, l, f, g, c, s, t, n, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = s
	t = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(t)
	n = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514523
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9696024
	q = c + n
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 18
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514673
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9696024
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 26
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1515925
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9696024
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514632
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9696024
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 17
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1515956
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9696024
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, r, l, f, g, c, s, n, o, q, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = s
	n = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1515952
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9696024
	q = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(q))) = h(w)
	return o
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, r, l, f, g, c, n, s, t, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	n = 24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4))) = s
	t = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1514154
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9696024
	q = c + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, r, l, f, g, c, s, t, n, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = s
	t = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(t)
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 35078
	o = c + n
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9705656
	q = c + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = r
	s = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 10
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 22969
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9705656
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8659(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, g, a, h, j, k, b, l i
	if l0 == l1 {
		goto a
	}
	d = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 95 {
		goto b
	}
	e = l0 + 1
	if e == l1 {
		goto a
	}
	f = i(*S(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 9 < u(f+-48) {
		goto c
	}
	return l0 + 2
a:
	return l0
b:
	if 9 < u(d+-48) {
		goto a
	}
	b = l0 + 1
d:
	if b != l1 {
		goto e
	}
	return l1
c:
	if f != 95 {
		goto a
	}
	g = l0 + 2
	if g == l1 {
		goto a
	}
	a = g
f:
	h = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if 9 < u(h+-48) {
		goto g
	}
	j = a + 1
	if j != l1 {
		a = j
		goto f
	}
	goto a
g:
	if h == 95 {
		goto h
	}
	k = l0
i:
	return k
h:
	k = a + 1
	goto i
e:
	l = i(*S(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	if u(l+-48) < 10 {
		b = b + 1
		goto d
	}
	goto a
	goto a
}
func Fn8686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, t, w, n, o, x, y i
	var z i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = r
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = t
	w = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(w)
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9703044
	o = c + 13
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	y = x&61440 | 1344
	*H(p.Add(a, u(o))) = h(y)
	return n
d:
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[6]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, q, r, s, t, w, x, g, d, h, j, k, e, f, y i
	var z, l, n, A, C, D i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if s&192 == 64 {
		goto b
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+1) <= u(h) {
		l = g
		n = d
		goto c
	}
	j = h << 1
	k = d + 993
	if u(k) < u(j) {
		goto d
	}
	e = k
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l1))+4))
	l = f
	n = z
c:
	A = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))) = b(A)
	C = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = C + 1
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = j
	goto e
}
func Fn8838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, j, k, d, e, o, q, l, n, r, s, b, t, w i
	var x, y, z, A, B, C i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+2) <= u(g) {
		l = f
		n = c
		goto b
	}
	j = g << 1
	k = c + 994
	if u(k) < u(j) {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l1))+4))
	l = e
	n = q
b:
	r = 14906
	*H(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 2))) = h(r)
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = s + 2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if y&192 == 64 {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	return
e:
	Fn9185(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j
	goto d
a:
	return
}
func Fn8919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, t, w, g, h, b, k, l, n, o, c, d, x, y, q i
	var r, z, A i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if v(e) < 4294967296 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = base.I32_wrap_i64(j(v(e) >> 32))
	k = h + b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k) <= u(l) {
		q = g
		r = h
		goto c
	}
	n = l << 1
	o = k + 992
	if u(o) < u(n) {
		goto d
	}
	c = o
e:
	*I(p.Add(a, v(u(l1))+8)) = c
	d = Fn9061(m, g, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if d == 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(l1))+4))
	q = d
	r = y
c:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, q+r, base.I32_wrap_i64(e), b)
g:
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = z + b
b:
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = n
	goto e
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var h, a, j, f, c, k, l, g, d, n, o, e i
	h = m.G0
	a = h - 48
	m.G0 = a
	if -1 < l3 {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l2
		*I(p.Add(b, v(u(a))+40)) = l1
		c = Fn9124(m, l0, a+40, 1, l3, a+36)
		b = m.M
		if c == 0 {
			o = *I(p.Add(b, v(u(a))+36))
			e = o
		} else {
			if c != 76 {
				d = c
			} else {
				k = Fn9120(m, l0, a+8)
				b = m.M
				if k != 0 {
					d = 76
				} else {
					l = i(*B(p.Add(b, v(u(a))+16)))
					if l&2 != 0 {
						g = 70
					} else {
						g = 8
					}
					d = g
				}
			}
			n = m.G1
			*I(p.Add(b, base.MemoryEA(m, v(u(n+28)), 0, 4))) = d
			e = -1
		}
	} else {
		j = m.G1
		f = 28
		*I(p.Add(b, base.MemoryEA(m, v(u(j+f)), 0, 4))) = f
		e = -1
	}
	m.G0 = a + 48
	return e
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var h, a, j, f, c, k, l, g, d, n, o, e i
	h = m.G0
	a = h - 48
	m.G0 = a
	if -1 < l3 {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l2
		*I(p.Add(b, v(u(a))+40)) = l1
		c = Fn9127(m, l0, a+40, 1, l3, a+36)
		b = m.M
		if c == 0 {
			o = *I(p.Add(b, v(u(a))+36))
			e = o
		} else {
			if c != 76 {
				d = c
			} else {
				k = Fn9120(m, l0, a+8)
				b = m.M
				if k != 0 {
					d = 76
				} else {
					l = i(*B(p.Add(b, v(u(a))+16)))
					if l&64 != 0 {
						g = 70
					} else {
						g = 8
					}
					d = g
				}
			}
			n = m.G1
			*I(p.Add(b, base.MemoryEA(m, v(u(n+28)), 0, 4))) = d
			e = -1
		}
	} else {
		j = m.G1
		f = 28
		*I(p.Add(b, base.MemoryEA(m, v(u(j+f)), 0, 4))) = f
		e = -1
	}
	m.G0 = a + 48
	return e
}
func Fn9256(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var e, f, g, h, b, r, s, t, j, d, w, l, n, o, x, c i
	var y, z i
	_ = z
	Fn9501(m, 17643180)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17643184, 4)))
	if e != 0 {
		g = e
		goto c
	}
	f = 17643192
	*I(p.Add(a, k[7])) = f
	g = f
c:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17643188, 4)))
	if h != 32 {
		j = g
		d = h
		goto a
	}
	b = Fn9060(m, 260, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
	n = -1
f:
	o = 17643180
	x = *I(p.Add(a, base.MemoryEA(m, 17643180, 0, 4)))
	if -1 < x {
		goto b
	}
g:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, k[9]))
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(c), base.Ui32(c+2147483647)))
	if c != y {
		goto g
	}
	if c == -2147483647 {
		goto b
	}
	z = Fn9368(m, o, 1)
	a = m.M
b:
	return n
a:
	w = 0
	*I(p.Add(a, k[8])) = d + 1
	l = j + d<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = 4176
	n = w
	goto f
e:
	s = 0
	t = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	*I(p.Add(a, k[7])) = b
	j = b
	d = s
	goto a
d:
	return 0
}
func Fn9367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.M
	var g, a, e, h, f, j, k, l, n, d i
	g = m.G0
	a = g - 32
	m.G0 = a
	if l0&3 != 0 {
		d = -28
		goto a
	}
	e = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 31, 1))) = b(e)
	if l3 < 1 {
		goto b
	}
	*J(p.Add(c, v(u(a))+16)) = l3
	f = 1
c:
	*B(p.Add(c, v(u(a))+8)) = b(f)
	j = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == l2 {
		goto d
	}
	d = -6
a:
	m.G0 = a + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 0
	*B(p.Add(c, v(u(a))+16)) = b(h)
	f = e
	goto c
d:
	k = Fn9157(m, l0, l2, a+8, a+31)
	c = m.M
	if k != 0 {
		goto e
	}
	l = i(*B(p.Add(c, v(u(a))+31)))
	if l != 0 {
		goto f
	}
	n = *I(p.Add(c, u(l0)))
	if n == l2 {
		d = -73
		goto a
	}
f:
	d = 0
	goto a
}
func Fn9583(m *base.Module, l0 int32) int64 {
	b := m.M
	var T, e, f, o, B, g, C, q, c, U, r, s, D, E, F, t i
	var G, H, a, J, V, K, d, h, L, l, w, x, W, y, N, O i
	var X i
	var P, n, z, Q, R, A, S, Y, Z, aa j
	T = m.G0
	e = T - 16
	m.G0 = e
	P = j(*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4))))
	f = *I(p.Add(b, v(u(l0))+16))
	if u(f) < 12 {
		n = P
		q = f
		goto d
	}
	o = 12
	B = base.I32_div_s(f, o)
	g = f - B*o
	if g < 0 {
		goto e
	}
	C = g
f:
	n = base.I64_extend_i32_s(B+g>>31) + P
	q = C
d:
	c = e + 12
	U = m.G0
	if 136 < v(n+-2) {
		goto g
	}
	r = base.I32_wrap_i64(n)
	s = (r + -68) >> 2
	if r&3 != 0 {
		goto h
	}
	D = s + -1
	if c == 0 {
		t = D
		goto a
	}
	E = D
	F = 1
i:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = F
	t = E
a:
	S = base.I64_extend_i32_s(r*31536000 + t*86400 + 2087447296)
j:
	W = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4)))
	y = *I(p.Add(b, base.MemoryEA(m, v(u(q<<2+i(k[10]))), 0, 4)))
	if W != 0 {
		goto k
	}
	N = y
l:
	if 1 < q {
		goto m
	}
	O = y
n:
	X = *I(p.Add(b, v(u(l0))+12))
	Y = j(*I(p.Add(b, v(u(l0))+8)))
	Z = j(*I(p.Add(b, v(u(l0))+4)))
	aa = j(*I(p.Add(b, u(l0))))
	m.G0 = e + 16
	return aa + (S + base.I64_extend_i32_s(O) + base.I64_extend_i32_s(X+-1)*86400 + Y*3600 + Z*60)
e:
	C = g + o
	goto f
g:
	z = n + -100
	Q = 400
	R = base.I64_div_s(z, Q)
	A = z - R*Q
	if c != 0 {
		goto o
	}
	G = U - 16 + 12
p:
	H = base.I32_wrap_i64(A)
	if A < 0 {
		goto q
	}
	a = H
r:
	if a != 0 {
		goto s
	}
	J = 0
	l = 1
	w = J
	x = J
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4))) = l
	S = z*31536000 + base.I64_extend_i32_s(w*24+(base.I32_wrap_i64(A>>63)+base.I32_wrap_i64(R))*97+x-l)*86400 + 946771200
	goto j
h:
	if c == 0 {
		t = s
		goto a
	}
	E = s
	F = 0
	goto i
o:
	G = c
	goto p
s:
	if a < 200 {
		goto t
	}
	if u(a) < 300 {
		goto u
	}
	d = a + -300
	h = 3
c:
	if d != 0 {
		goto v
	}
	L = 0
	l = L
	w = h
	x = L
	goto b
q:
	a = H + 400
	goto r
t:
	V = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	K = a
x:
	d = K
	h = V
	goto c
u:
	d = a + -200
	h = 2
	goto c
w:
	K = a + -100
	goto x
v:
	l = base.B2i32(d&3 == 0)
	w = h
	x = i(u(d) >> 2)
	goto b
k:
	N = y + 86400
	goto l
m:
	O = N
	goto n
}
func Fn9655(m *base.Module) {
	a := m.M
	var y, c, z, h, A, d, e, j, n, o, q, r, C, D, k, E i
	var f, g, l, s, t, w, x, F, G, H, J i
	_ = H
	y = m.G0
	c = y - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	*I(p.Add(a, v(u(c))+48)) = 9359917
	z = m.G0
	h = z - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 48
	A = *I(p.Add(a, v(u(h))+12))
	d = 17818768
	e = 1060156
	j = A
	for {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(n)
		if n == 0 {
		} else {
			o = 1
			d = d + o
			e = e + o
			continue
		}
		q = j + 4
		*I(p.Add(a, v(u(h))+12)) = q
		r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		if r != 0 {
			e = r
			j = q
			continue
		}
		break
		break
	}
	C = 0
	*B(p.Add(a, u(d))) = b(C)
	*I(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+32)) = 9359917
	D = m.G0
	k = D - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 32
	E = *I(p.Add(a, v(u(k))+12))
	f = 17818832
	g = 1075183
	l = E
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
		w = l + 4
		*I(p.Add(a, v(u(k))+12)) = w
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		if x != 0 {
			g = x
			l = w
			continue
		}
		break
		break
	}
	F = 0
	*B(p.Add(a, u(f))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 262799
	*I(p.Add(a, v(u(c))+4)) = 17818768
	*I(p.Add(a, v(u(c))+8)) = 759776
	*I(p.Add(a, v(u(c))+12)) = 1065876
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, u(c))) = G
	H = Fn9414(m, 9330991, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		return
	}
	m.G0 = c + 64
	return
}
func Fn9701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x i
	var y, z, A j
	d = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	b = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
b:
	c = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < 0 {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = n
	return l0
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
d:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto d
}
func Fn9705(m *base.Module) {
	a := m.M
	var y, c, z, h, A, d, e, j, n, o, q, r, C, D, k, E i
	var f, g, l, s, t, w, x, F, G, H, J i
	_ = H
	y = m.G0
	c = y - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	*I(p.Add(a, v(u(c))+48)) = 9359917
	z = m.G0
	h = z - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 48
	A = *I(p.Add(a, v(u(h))+12))
	d = 17818768
	e = 1060156
	j = A
	for {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(n)
		if n == 0 {
		} else {
			o = 1
			d = d + o
			e = e + o
			continue
		}
		q = j + 4
		*I(p.Add(a, v(u(h))+12)) = q
		r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		if r != 0 {
			e = r
			j = q
			continue
		}
		break
		break
	}
	C = 0
	*B(p.Add(a, u(d))) = b(C)
	*I(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+32)) = 9359917
	D = m.G0
	k = D - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 32
	E = *I(p.Add(a, v(u(k))+12))
	f = 17818832
	g = 1075183
	l = E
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
		w = l + 4
		*I(p.Add(a, v(u(k))+12)) = w
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		if x != 0 {
			g = x
			l = w
			continue
		}
		break
		break
	}
	F = 0
	*B(p.Add(a, u(f))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 262799
	*I(p.Add(a, v(u(c))+4)) = 17818832
	*I(p.Add(a, v(u(c))+8)) = 759776
	*I(p.Add(a, v(u(c))+12)) = 1065876
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, u(c))) = G
	H = Fn9414(m, 9330991, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		return
	}
	m.G0 = c + 64
	return
}
func Fn9752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, k, l, d, y, e, n, o, z, g, f, q, r, s, A i
	var C, D, E, F, G, t, K, L, N, w i
	var O j
	x = m.G0
	c = x - 432
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA32(m, u(l1), 8, 12)))
	l = *I(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 424, 432))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	d = c + 28
	y = 4
	*B(p.Add(a, base.MemoryEA32(m, u(d), 6, 7))) = b(y)
	e = 0
b:
	n = d + e
	if e == 192 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA32(m, u(l+e), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(n+7), 0, 1))) = b(o)
	if o != 0 {
		e = e + 1
		goto b
	}
d:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
e:
	q = d + f
	if g == 192 {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA32(m, u(k+g), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(q), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		f = f + s
		goto e
	}
g:
	C = f + -5
	*H(p.Add(a, u(d))) = h(C)
	D = i(*H(p.Add(a, v(u(d))+2)))
	E = f - D + -8
	*H(p.Add(a, v(u(d))+4)) = h(E)
	*I(p.Add(a, v(u(c))+428)) = 14431
	*I(p.Add(a, v(u(c))+424)) = 517037
	*I(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = 4294967306
	O = j(*U(p.Add(a, base.MemoryEA32(m, u(l0), 1500, 1504))))
	F = Fn15017(m, l0+776, c+8, O)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		w = 1
		goto h
	}
	t = 0
	Fn23896(m, l0, t, l, k, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn46535(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = L
h:
	m.G0 = c + 432
	return w
c:
	z = 0
	*B(p.Add(a, base.MemoryEA32(m, u(n+7), 0, 1))) = b(z)
	goto d
f:
	A = 0
	*B(p.Add(a, base.MemoryEA32(m, u(q), 0, 1))) = b(A)
	goto g
a:
	return 0
}
func Fn9815(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, j, k, l, n, o, b, q, r, s, t, w, x, y, z i
	var e, f, A, g, C, d i
	_ = y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 672, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 4 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+172))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	if b == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 26, 1))))
	if r != 0 {
		goto a
	}
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 684, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, b, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	e = *I(p.Add(a, v(u(l0))+164))
	if e == 0 {
		goto d
	}
	f = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 1))))
	if A != f {
		d = f
		goto c
	}
d:
	g = *I(p.Add(a, v(u(l0))+168))
	if g != 0 {
		goto e
	}
	d = 0
c:
	return d & 1
b:
	return 0
e:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 174, 1))))
	d = C ^ 1
	goto c
}
func Fn10083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, k, d, l, z, A, n, C, o, D, c, f, q, E, F i
	var r, G, s, t, g, w i
	var x, H, y j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if h == 0 {
		goto a
	}
	k = e
	d = h
	l = e + 4
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 560, 4)))
	n = m.T0[A].(func(*base.Module, i, i, i) i)(m, d, l1, 7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if n != 0 {
		t = n
		goto c
	}
	o = Fn9798(m, 168)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	return 1
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if w != 0 {
		k = g
		d = w
		l = g + 4
		goto d
	}
	goto a
b:
	return 0
e:
	x = 0
	c = Fn12990(m, o)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	q = 0
	*I(p.Add(a, v(u(c))+112)) = q
	*I(p.Add(a, v(u(c))+120)) = d
	E = 8
	*B(p.Add(a, v(u(c))+98)) = b(E)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(q)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(F)
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = H * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto f
	}
	r = base.I32_wrap_i64(y)
g:
	*I(p.Add(a, v(u(c))+80)) = r
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(s)
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9734424
	t = c
	goto c
f:
	r = -1
	goto g
}
func Fn10174(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var f, h, c, d, g, k, l, n, o, e, q, r, s, t, w, x i
	var y j
	_ = w
	f = l3
	h = m.G0
	c = h - 32
	m.G0 = c
	d = l0 + l1<<2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, u(d)))
	if n != 1 {
		goto c
	}
	q = Fn13481(m, e, l2, f, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = q
b:
	m.G0 = c + 32
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l4
	*B(p.Add(a, v(u(c))+16)) = b(f)
	*J(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 4328
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 300, 4)))
	y = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = y
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, e, c, 1, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, e, E, F, G, H, K, f, g, L, N, O, h, d, P, c i
	var Q, k, l, n, o, R, S, q, r, s, t, w, x, T i
	var U, y, z, A, C, V j
	D = m.G0
	e = D - 48
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 304, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, l0, e+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
b:
	K = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i, i, j))(m, g, l1, U)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = y
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = y
	d = e + 8
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if Q == h {
		goto c
	}
	l = 1
d:
	n = 8
	o = 4
	R = Fn65711(m, l1, d, l, c+n, c+o)
	a = m.M
	*B(p.Add(a, v(u(l1))+28)) = b(R)
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(l1))+24)) = S
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	A = 86400
	C = base.I64_div_s(z, A)
	q = base.I32_wrap_i64(z - C*A)
	r = 3600
	s = base.I32_div_s(q, r)
	*I(p.Add(a, v(u(l1))+12)) = s
	t = q - s*r
	w = 60
	x = base.I32_div_s(base.I32_extend16_s(t), w)
	*I(p.Add(a, v(u(l1))+16)) = base.I32_extend16_s(x)
	*I(p.Add(a, v(u(l1))+20)) = base.I32_extend16_s(t - x*w)
	Fn65706(m, base.I64_extend32_s(C), l1, l1+o, l1+n)
	a = m.M
e:
	*I(p.Add(a, v(u(l1))+32)) = 1
	m.G0 = c + 16
	m.G0 = e + 48
	return 0
a:
	return 0
f:
	*I(p.Add(a, v(u(l1))+12)) = k
	T = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(l1))+16)) = T
	V = *J(p.Add(a, v(u(d))+20))
	*J(p.Add(a, v(u(l1))+20)) = V
	goto e
c:
	k = *I(p.Add(a, v(u(d))+12))
	if u(k) <= 23 {
		goto f
	}
	l = -1
	goto d
}
func Fn10864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, d, D, E, f, g, F, G, H, h, c, K, e, L, k, l i
	var N, O, n, o, q, r, s, t, P, Q, R, S, T, w i
	var V, x, y, z, A, W, X, Y j
	C = m.G0
	d = C - 48
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if u(D) < 2 {
		goto b
	}
	E = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i, i, j))(m, g, d+8, V)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = x
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = h
	c = d + 8
	K = m.G0
	e = K - 16
	m.G0 = e
	L = i(*B(p.Add(a, v(u(l1))+28)))
	if L == h {
		goto c
	}
	l = 1
d:
	N = Fn65711(m, c, l1, l, e+8, e+4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(N)
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, u(c))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+24)) = O
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	z = 86400
	A = base.I64_div_s(y, z)
	n = base.I32_wrap_i64(y - A*z)
	o = 3600
	q = base.I32_div_s(n, o)
	*I(p.Add(a, v(u(c))+12)) = q
	r = n - q*o
	s = 60
	t = base.I32_div_s(base.I32_extend16_s(r), s)
	*I(p.Add(a, v(u(c))+16)) = base.I32_extend16_s(t)
	*I(p.Add(a, v(u(c))+20)) = base.I32_extend16_s(r - t*s)
	Fn65706(m, base.I64_extend32_s(A), c, d+12, d+16)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1
	m.G0 = e + 16
	X = j(*U(p.Add(a, v(u(d))+8)))
	Q = Fn10863(m, l0, X, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
f:
	m.G0 = d + 48
	return w
b:
	Y = j(*U(p.Add(a, u(l1))))
	S = Fn10863(m, l0, Y, d)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		w = S
		goto f
	}
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
	P = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = P
	W = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = W
	goto e
c:
	k = *I(p.Add(a, v(u(l1))+12))
	if u(k) <= 23 {
		goto g
	}
	l = -1
	goto d
}
func Fn10873(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var q, a, e, f, g, h, k, l, r, s i
	var n, t, o, d j
	q = m.G0
	a = q - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	n = 63
	t = j(v(l1) >> (uint(n) % 64))
	*B(p.Add(c, v(u(a))+32)) = b(t)
	*J(p.Add(c, v(u(a))+36)) = 0
	o = l1 >> (uint(n) % 64)
	d = l1 ^ o - o
	*I(p.Add(c, v(u(a))+28)) = base.I32_wrap_i64(d) & 16777215
	e = 31
	*I(p.Add(c, v(u(a))+12)) = base.I32_wrap_i64(j(v(d)>>41)) & e
	f = base.I32_wrap_i64(j(v(d) >> 24))
	g = 63
	*I(p.Add(c, v(u(a))+24)) = f & g
	*I(p.Add(c, v(u(a))+16)) = base.I32_wrap_i64(j(v(d)>>36)) & e
	*I(p.Add(c, v(u(a))+20)) = i(u(f)>>6) & g
	h = base.I32_wrap_i64(j(v(d) >> 46))
	k = 13
	l = base.I32_div_u_s(h, k)
	*I(p.Add(c, v(u(a))+4)) = l
	*I(p.Add(c, v(u(a))+8)) = h - l*k
	r = Fn10871(m, l0, a+4, a+44)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	m.G0 = a + 48
	return r
}
func Fn10968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, k, l, n, o, q, r, d, s, t i
	var w, x, y, z, A, C, D, E, F, G, H i
	_, _ = g, t
	b = l0 + 160
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l1, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	j = *I(p.Add(a, v(u(l0))+24))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1691, 1))))
	if k != 0 {
		goto d
	}
	if c&1 != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 372, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+176)))
	if r&1 == 0 {
		goto c
	}
b:
	x = *I(p.Add(a, v(u(l0))+160))
	y = *I(p.Add(a, v(u(l0))+164))
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 308, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l0, x, y, C)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return G
	}
a:
	return 0
c:
	d = 0
	*I(p.Add(a, v(u(l0))+172)) = d
	s = *I(p.Add(a, v(u(l0))+164))
	t = Fn28751(m, b, s, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	if c&1 != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, e, s, t, w, c, x, y, h, k, z, A, l, B, C i
	var f, D, E, F, d, n, g i
	var G, H, o, K, L, q j
	r = m.G0
	b = r - 528
	m.G0 = b
	G = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))))
	o = G*24 + H
	if 838 < v(o) {
		goto e
	}
	e = 0
	if o != 838 {
		c = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != 59 {
		c = e
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if t != 59 {
		c = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if w == 0 {
		c = e
		goto a
	}
e:
	c = 1
a:
	if c == 0 {
		g = 0
		goto c
	}
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	h = 6
	if u(l1) < u(h) {
		goto f
	}
	k = h
g:
	z = Fn65686(m, l0, b+12, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = z
	l = 1
	B = Fn27278(m, y, l, b+12, 2, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
		g = l
		goto c
	}
	K = j(*U(p.Add(a, v(u(l0))+8)))
	L = j(*U(p.Add(a, v(u(l0))+12)))
	q = K*24 + L
	if 838 < v(q) {
		goto h
	}
	f = 0
	if q != 838 {
		d = f
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if D != 59 {
		d = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if E != 59 {
		d = f
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if F == 0 {
		d = f
		goto b
	}
h:
	d = 1
b:
	if d == 0 {
		g = 0
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 253403070523
	*J(p.Add(a, v(u(l0))+8)) = 3599182594048
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	g = n
c:
	m.G0 = b + 528
	return g
f:
	k = l1
	goto g
d:
	return 0
}
func Fn12232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bc, h, bd, be, l, bf, bg, bh, c, E, bi, bj, P, bk, am i
	var an, s, Q, j, d, bl, ao, bm, ap, q, e, aq, y, t, f, R i
	var S, g, ar, as, T, at, U, au, V, bn, bo, av, aw, ax, ay, az i
	var bp, n, aA, o, aB, W, aC, X, bq, aD, aE, Y, br, aF, z, aG i
	var bs, Z, aa, bt, r, aH, ab, aI, aJ, aK, aL, aM, aN, aO, ac, w i
	var F, bu, aP, aQ, aR, bv, ad, aS, aT, aU, aV, ae, A, aW, bw, af i
	var ag, G, aX, ah, aY, ai, aj, bx, H, aZ, ak, a0, a1, a2, a3, a4 i
	var a5, al, C, D, x, a6, a7, by, bz, a8, a9, K, L, N, bA, bB i
	var ba, bC, bD, bb i
	_, _, _, _ = bu, bv, bA, bC
	O = 0
	bc = m.G0
	h = bc - 64
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = O
	*I(p.Add(a, v(u(h))+16)) = 9
	*B(p.Add(a, v(u(h))+20)) = b(O)
	*J(p.Add(a, v(u(h))+8)) = 1
	*I(p.Add(a, v(u(h))+24)) = h + 28
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 152, 4)))
	l = m.T0[be].(func(*base.Module, i, i) i)(m, l0, h+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bg != 0 {
		bb = O
		goto m
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 82 < u(bh) {
		goto n
	}
	*I(p.Add(a, v(u(l1))+4)) = 83
n:
	c = h + 8
	E = i(*B(p.Add(a, v(u(l0))+104)))
	if E < 1 {
		goto o
	}
	bi = base.I32_div_u_s(E+8, i(9))
	P = bi
p:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	am = 8
	an = 9
	s = base.I32_div_s(bk+am, an)
	Q = *I(p.Add(a, u(l)))
	j = base.I32_div_s(Q+am, an)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto q
	case 1, 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aq = d - j
	y = j + P
	t = base.B2i32(d < y)
	if d < y {
		goto u
	}
	f = E
v:
	if -1 < f+Q {
		goto w
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = R
	*B(p.Add(a, v(u(c))+12)) = b(R)
	*J(p.Add(a, u(c))) = 1
	N = R
f:
	bA = Fn28811(m, l, 30, N)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	ba = 0
	bC = Fn28812(m, 30, h+8, ba, ba, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto e
	}
	bb = l1
m:
	m.G0 = h + 64
	return bb
e:
	return 0
o:
	bj = base.I32_div_s(E+1, i(9))
	P = bj
	goto p
q:
	q = 10
	goto b
t:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bm != 0 {
		goto x
	}
	ap = 10
y:
	q = ap
	goto b
s:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bl != 0 {
		goto z
	}
	ao = 0
A:
	q = ao
	goto b
r:
	q = 5
	goto b
z:
	ao = 10
	goto A
x:
	ap = 0
	goto y
w:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if d < y {
		goto B
	}
	g = P
C:
	if c == l {
		aw = S
		goto D
	}
	if g < s {
		goto E
	}
	ar = g
F:
	as = 2
	T = ar<<(uint(as)%32) + j<<(uint(as)%32)
	if T < 1 {
		goto G
	}
	at = T + S
	U = T + e + -4
H:
	au = -4
	V = at + au
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = bn
	if u(S) < u(V) {
		at = V
		U = U + au
		goto H
	}
G:
	bo = i(*B(p.Add(a, v(u(l))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(bo)
	if d < j {
		goto I
	}
	av = j
J:
	*I(p.Add(a, u(c))) = av * 9
	aw = e
D:
	if g <= s {
		goto K
	}
	if d < y {
		goto L
	}
	ax = y
M:
	ay = (ax - (j + s)) << 2
	if ay == 0 {
		K = t
		L = f
		goto g
	}
	az = 2
	base.MemoryFill(m, e+j<<(uint(az)%32)+s<<(uint(az)%32), i(0), ay)
	K = t
	L = f
g:
	*I(p.Add(a, v(u(c))+4)) = L
	N = K
	goto f
u:
	f = aq * 9
	goto v
B:
	g = aq
	goto C
E:
	ar = s
	goto F
I:
	av = d
	goto J
K:
	bp = *I(p.Add(a, v(u(l))+4))
	if bp <= f {
		K = t
		L = f
		goto g
	}
	n = g + j
	aA = n<<2 + -4
	o = e + aA
	aB = g * 9
	if f != aB {
		goto N
	}
	W = aw + aA
	if q == 5 {
		goto O
	}
	if q != 0 {
		goto c
	}
	aC = s - g
	if aC < 1 {
		goto c
	}
	X = W + aC<<2
P:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if bq != 0 {
		goto h
	}
	aD = X + -4
	if u(aD) <= u(W) {
		goto c
	}
	X = aD
	goto P
L:
	ax = d
	goto M
d:
	if s <= g {
		goto i
	}
	if u(Q+16) < 17 {
		goto Q
	}
	aH = n
R:
	if f != 0 {
		goto S
	}
	ab = aH
T:
	if d <= ab {
		goto i
	}
	aI = 2
	aJ = ab << (uint(aI) % 32)
	aK = e + aJ
	aL = aK + 4
	aM = d<<(uint(aI)%32) + e
	if u(aM) < u(aL) {
		goto U
	}
	aN = aM
V:
	aO = (e^-1-aJ+aN)&-4 + 4
	if aO == 0 {
		goto i
	}
	base.MemoryFill(m, aK, i(0), aO)
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 999999999 < ac {
		goto W
	}
	if ac != 0 {
		C = r
		D = t
		x = f
		goto a
	}
	ai = r
X:
	if ai == e {
		goto Y
	}
	aj = ai + -4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if bx != 0 {
		C = aj
		D = t
		x = f
		goto a
	}
	ai = aj
	goto X
Z:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = bt + 1
	r = o
	goto d
h:
	if 1 <= n {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	r = o + 4
	goto d
N:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u((aB+(f^-1))<<2+i(k[11]))), 0, 4)))
	z = base.I32_div_s(br, aF)
	aG = 10
	bs = base.I32_div_s(z, aG)
	Z = z - bs*aG
	if q < Z {
		goto aa
	}
	if q != 5 {
		aa = z
		goto j
	}
	if Z != 5 {
		aa = z
		goto j
	}
aa:
	aa = z + 10
j:
	*I(p.Add(a, u(o))) = (aa - Z) * aF
	r = o
	goto d
c:
	if g != 0-j {
		r = o
		goto d
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Y
	*B(p.Add(a, v(u(c))+12)) = b(Y)
	*J(p.Add(a, u(c))) = 1
	N = Y
	goto f
O:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if 599999999 < aE {
		goto h
	}
	if 99999999 < u(aE+-500000000) {
		goto c
	}
	goto h
Q:
	aH = 1
	goto R
S:
	ab = n
	goto T
U:
	aN = aL
	goto V
a:
	a6 = *I(p.Add(a, u(c)))
	a7 = base.I32_rem_s(a6, i(9))
	if a7 == 0 {
		goto k
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(a7<<2+i(k[11]))), 0, 4)))
	if by < bz {
		goto k
	}
	*I(p.Add(a, u(c))) = a6 + 1
k:
	a8 = 0
	if a8 < x {
		goto ab
	}
	a9 = a8
ac:
	K = D
	L = a9
	goto g
W:
	*I(p.Add(a, u(r))) = ac + -1000000000
	w = r + -4
ad:
	if u(w) < u(e) {
		goto ae
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bu = base.B2i32(999999998 < F)
	if 999999998 < F {
		goto af
	}
	aP = 1
ag:
	*I(p.Add(a, u(w))) = aP + F
	if 999999998 < F {
		w = w + -4
		goto ad
	}
	C = w + 0
	D = t
	x = f
	goto a
ae:
	aQ = j << 2
	aR = g + -1
	bv = base.B2i32(n < d)
	if n < d {
		goto ah
	}
	ad = aR
ai:
	aS = 0
	if aS < ad {
		goto aj
	}
	aT = aS
ak:
	aU = aT << 2
	aV = e + aQ + aU
	if n < d {
		goto al
	}
	ae = 1
am:
	if 1 <= aU+aQ {
		goto an
	}
	G = aV
	aX = ae
ao:
	if n < d {
		goto ap
	}
	ah = aR * 9
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 1
	aY = *I(p.Add(a, u(c)))
	if aY < d*9 {
		goto ar
	}
	C = G
	D = 2
	x = ah
	goto a
af:
	aP = -999999999
	goto ag
ah:
	ad = g
	goto ai
aj:
	aT = ad
	goto ak
al:
	ae = t
	goto am
an:
	A = aV
	aW = ae
as:
	if u(e+d<<2) <= u(A) {
		af = 2
		goto at
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = bw
	af = aW
at:
	ag = A + -4
	if u(e) < u(ag) {
		A = ag
		aW = af
		goto as
	}
	G = ag
	aX = af
	goto ao
ap:
	ah = f
	goto aq
ar:
	*I(p.Add(a, u(c))) = aY + 1
	C = G
	D = aX
	x = ah
	goto a
Y:
	H = 0
	*B(p.Add(a, v(u(c))+12)) = b(H)
	*I(p.Add(a, u(c))) = 1
	if H < f {
		goto au
	}
	aZ = H
av:
	*I(p.Add(a, v(u(c))+4)) = aZ
	if g < 0 {
		al = H
		goto l
	}
	ak = 0
	a0 = 2
	a1 = n << (uint(a0) % 32)
	a2 = j << (uint(a0) % 32)
	a3 = a1 - a2
	if u(e-a2+a1) < u(a3) {
		goto aw
	}
	a4 = a3
ax:
	a5 = a4 + 4
	if a5 == 0 {
		al = ak
		goto l
	}
	base.MemoryFill(m, e, i(0), a5)
	al = ak
l:
	N = al
	goto f
au:
	aZ = f
	goto av
aw:
	a4 = ak
	goto ax
ab:
	a9 = x
	goto ac
}
func Fn12245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, f, g, o, e, d, j, k, l, q, r, s, t i
	n = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))) = b(n)
	c = 0
a:
	f = l0 + c
	if c == 192 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+7)), 0, 1))) = b(g)
	if g != 0 {
		c = c + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(l0))+2)) = h(c)
	e = 0
	d = c + 8
d:
	j = l0 + d
	if e == 192 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
	l = 1
	if k != 0 {
		e = e + l
		d = d + l
		goto d
	}
f:
	r = d + -5
	*H(p.Add(a, u(l0))) = h(r)
	s = i(*H(p.Add(a, v(u(l0))+2)))
	t = d - s + -8
	*H(p.Add(a, v(u(l0))+4)) = h(t)
	return
b:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+7)), 0, 1))) = b(o)
	goto c
e:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(q)
	goto f
}
func Fn12374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, x, d, y, z, A, l, e, C, D, f, g, c, n i
	var h, E, o, F, q, r, G, H, j i
	_ = G
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if s != 1 {
		j = 0
		goto a
	}
	t = Fn12001(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		j = 1
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1024, 4)))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(y)
	z = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(d))+52)) = z | 32
	A = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	e = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	f = 3965
	g = e
	c = -40
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if f < h {
		goto c
	}
	if n+h <= f {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	o = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+(f-h)<<(uint(o)%32)+g<<(uint(o)%32))), 0, 4)))
	r = F
f:
	G = Fn24115(m, l, 1287, e, 1, r, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	j = e
a:
	return j
b:
	return 0
d:
	r = 433701
	goto f
c:
	q = c + 4
	if q != 0 {
		g = n + g
		c = q
		goto e
	}
	goto d
	goto d
}
func Fn12956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, j, e, k, c, l, f, g, n, o, q, r i
	_ = j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	j = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = 10
c:
	k = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto d
	}
	c = d
e:
	if u(e-c) < u(l2) {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	if d < 0 {
		goto g
	}
	f = l0
h:
	if l2 == 0 {
		goto i
	}
	base.MemoryCopy(m, f+c, l1, l2)
i:
	g = c + l2
	n = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < n {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = g
k:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 1))) = b(q)
	return l0
a:
	return l0
f:
	Fn12958(m, l0, e, c+l2-e, c, c, 0, l2, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	goto a
b:
	e = h&2147483647 + -1
	goto c
d:
	c = k
	goto e
g:
	f = l
	goto h
j:
	o = g & 127
	*B(p.Add(a, v(u(l0))+11)) = b(o)
	goto k
l:
	return 0
}
func Fn13333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, g, c, d, q, r, e, s, t, w, h, k, x, y i
	var l, z, A, f i
	var B j
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 304, 4)))
	B = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = B
	e = m.T0[r].(func(*base.Module, i, i, i) i)(m, g, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	f = 0
a:
	m.G0 = b + 16
	return f
c:
	t = *I(p.Add(a, v(u(l0))+160))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if e != w {
		f = e
		goto a
	}
	h = 1
	k = l0 + d>>(uint(h)%32)
	if d&h == 0 {
		l = c
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+c)), 0, 4)))
	l = y
d:
	z = m.T0[l].(func(*base.Module, i, i) i)(m, k, l2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = z
		goto a
	}
b:
	return 0
}
func Fn13341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, n, d, o, q, b, r, s, t, w, e i
	var x, y, z, A, B, C, D, E, F, G i
	var H j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	d = Fn9798(m, 212)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	q = *I(p.Add(a, v(u(l0))+156))
	b = Fn13131(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = s
	H = *J(p.Add(a, v(u(l0))+132))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 8))) = H
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 280, 4)))
	e = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 1 {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 280, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	*I(p.Add(a, v(u(b))+116)) = G
d:
	return b
}
func Fn13956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	var b j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	b = 0
	*J(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, v(u(l0))+84)) = c
	*J(p.Add(a, v(u(l0))+76)) = b
	*I(p.Add(a, v(u(l0))+68)) = c
	*J(p.Add(a, v(u(l0))+60)) = b
	*I(p.Add(a, v(u(l0))+52)) = c
	*J(p.Add(a, v(u(l0))+44)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+113)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = b
	*I(p.Add(a, v(u(l0))+104)) = d
	*I(p.Add(a, v(u(l0))+88)) = d
	*I(p.Add(a, v(u(l0))+72)) = d
	*I(p.Add(a, v(u(l0))+56)) = d
	*I(p.Add(a, v(u(l0))+40)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = c
	e = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+160)) = e
	*J(p.Add(a, v(u(l0))+164)) = b
	return l0
}
func Fn14832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, b, l, e, f, n, o, q, r, s, g i
	var h j
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6228, 4))) = l1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	l = *I(p.Add(a, v(u(l0))+1880))
	if l != 0 {
		goto d
	}
	e = d
e:
	if l2 == 0 {
		goto f
	}
	if u(l1) <= 3 {
		goto g
	}
	g = 1
b:
	m.G0 = c + 16
	return g
d:
	e = b
	goto e
a:
	g = 0
	goto b
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if n == f {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = f
	o = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = o | 2
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	*J(p.Add(a, u(c))) = h
	m.T0[r].(func(*base.Module, i, i, i))(m, b, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	goto a
f:
	if e == 0 {
		g = d
		goto b
	}
	f = d
	goto c
g:
	if e == 0 {
		goto a
	}
	f = l1 + 1
	goto c
h:
	return 0
}
func Fn15418(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, k, l, n, o, e, f, g, q, d, r, s, t, w i
	var x j
	_ = t
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto b
	}
	e = 9707648
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 4, 9707736, 4)))
	if f == g {
		goto a
	}
	q = Fn9471(m, f, g)
	a = m.M
	if q == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9707204
	*I(p.Add(a, u(d))) = 9962960
	Fn15426(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto c
	}
e:
	return 0
a:
	w = *I(p.Add(a, u(l0)))
	m.G0 = b + 16
	return w + 4
d:
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto e
}
func Fn15679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, c, k, d, l, n, o, f, q, r i
	var g j
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		d = e
		goto c
	}
	c = Fn9012(m, 20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1065353216
	*I(p.Add(a, v(u(l0))+4)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	d = c
c:
	l = Fn15680(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	Fn15681(m, b+24, d, l1, 9958345, b+20, b+19)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = q | l2
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn15682(m, b+24, d, l1, l1, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15846(m *base.Module, l0 int32) {
	a := m.M
	var k, e, l, f, n, o, c, g, d, q, r, s, t, w, x, b i
	var h, y, z, A, B, C, D, E, F, G, H, K, L, N i
	var O j
	_, _ = l, z
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4)))))
	if k == 0 {
		goto b
	}
	e = l0 + 8
	l = 0
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(0), 8)))))
	*J(p.Add(a, base.MemoryEA(m, 0, 17821896, 8))) = O
	f = l0 + 28
	n = Fn52043(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
d:
	g = 0
	d = Fn52063(m, e, c, 8920, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = Fn52061(m, e, c, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, x)
	a = m.M
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if b == 0 {
		goto c
	}
	h = b + 116
	Fn15673(m, h)
	a = m.M
	Fn15673(m, h)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	Fn15220(m, b+104, y)
	a = m.M
	z = Fn15221(m, b+84)
	a = m.M
	A = *I(p.Add(a, v(u(b))+76))
	Fn15122(m, b+72, A)
	a = m.M
	B = *I(p.Add(a, v(u(b))+64))
	Fn15122(m, b+60, B)
	a = m.M
	C = *I(p.Add(a, v(u(b))+48))
	Fn15222(m, b+44, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+32))
	Fn15122(m, b+28, D)
	a = m.M
	E = *I(p.Add(a, v(u(b))+20))
	Fn15122(m, b+16, E)
	a = m.M
	Fn9058(m, b)
	a = m.M
c:
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), u(F))
	Fn52044(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn52043(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = H
	goto d
b:
	return
a:
	return
e:
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), u(L))
	Fn52044(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x i
	var y, z, A j
	d = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	b = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
b:
	c = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < 0 {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = n
	return l0
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
d:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto d
}
func Fn16368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, j, d, k, e, l, h, n, o, q, f, r i
	_ = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = i(*S(p.Add(a, v(u(l0))+11)))
	j = base.B2i32(c < 0)
	if c < 0 {
		d = g&2147483647 + -1
	} else {
		d = 10
	}
	if u(d) < u(l2) {
		q = *I(p.Add(a, v(u(l0))+4))
		if c < 0 {
			f = q
		} else {
			f = c
		}
		Fn12958(m, l0, d, l2-d, f, 0, f, l2, l1)
		a = m.M
		r = m.ExcPending
		if r != 0 {
			return 0
		}
		return l0
	}
	k = *I(p.Add(a, u(l0)))
	if c < 0 {
		e = k
	} else {
		e = l0
	}
	if l2 != 0 {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, e, l1, l2)
		}
		l = i(*B(p.Add(a, v(u(l0))+11)))
		h = l
	} else {
		h = i(u(g) >> 24)
	}
	if -1 < base.I32_extend8_s(h) {
		n = l2 & 127
		*B(p.Add(a, v(u(l0))+11)) = b(n)
	} else {
		*I(p.Add(a, v(u(l0))+4)) = l2
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l2)), 0, 1))) = b(o)
	return l0
}
func Fn17374(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, x, j, e, k, l, n, o, d, q, y, z, A, B, C i
	var D, f, b, g, r, E, s, t, w, F i
	_, _ = x, E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	x = base.B2i32(c < 0)
	if c < 0 {
		j = h
	} else {
		j = c
	}
	if j == 0 {
		w = c
	} else {
		e = l0 + 8
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if c < 0 {
			l = k
		} else {
			l = e
		}
		n = h
		o = c
		d = l
		q = k
		for {
			y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
			if -1 < y {
				f = n
				b = o
				g = q
			} else {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				A = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
				Fn9018(m, z, A&2147483647)
				a = m.M
				B = *I(p.Add(a, v(u(l0))+12))
				C = *I(p.Add(a, v(u(l0))+8))
				D = *I(p.Add(a, v(u(l0))+4))
				f = B
				b = D
				g = C
			}
			r = d + 12
			E = base.B2i32(b < 0)
			if b < 0 {
				s = g
			} else {
				s = e
			}
			if b < 0 {
				t = f
			} else {
				t = b
			}
			if r != s+t*12 {
				n = f
				o = b
				d = r
				q = g
				continue
			}
			break
			break
		}
		w = b
	}
	if w < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		F = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, F)
		a = m.M
		return l0
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return l0
}
func Fn17506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, k, c, l, n, e, o, q, r, s, t, w, x, g i
	var y, z, f, A, C, D i
	d = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if n == 5 {
		goto c
	}
	e = l
d:
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		g = e
		goto e
	}
	t = *I(p.Add(a, v(u(c))+44))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	x = base.I32_div_u_s(e, w)
	g = x
e:
	*I(p.Add(a, v(u(l0))+44)) = 16044356
	y = 31
	*B(p.Add(a, v(u(l0))+104)) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, 88, 16044356, 4)))
	f = z * g
	*I(p.Add(a, v(u(l0))+80)) = f
	if 65535 < u(f) {
		goto f
	}
	A = 15
	*B(p.Add(a, v(u(l0))+98)) = b(A)
	return d
b:
	return d
a:
	return 0
c:
	e = 22
	goto d
f:
	if !(16777215 < u(f)) {
		C = 250
		*B(p.Add(a, v(u(l0))+98)) = b(C)
		return d
	}
	D = 251
	*B(p.Add(a, v(u(l0))+98)) = b(D)
	goto b
}
func Fn17578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, h, f, k, l, n, o, g i
	var b, q, r j
	c = m.G0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = b
	*I(p.Add(a, v(u(l0))+32)) = l3
	*I(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, v(u(l0))+24)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = b
	*I(p.Add(a, v(u(l0))+52)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = b
	if l1 != 0 {
		goto b
	}
	d = l0 + 32
	e = Fn9012(m, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = Fn17584(m, e, 65536, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = f
b:
	return l0
a:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, o)
	a = m.M
	g = *I(p.Add(a, v(u(d))+4))
	if g == 0 {
		goto d
	}
	Fn9018(m, g, 1)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
c:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 12)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn17847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, c, q, r, d, s, g, b, e, h, f, t, w, j, k i
	var x, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = n + o*12
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 1))))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+12))
	d = *I(p.Add(a, v(u(l1))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = s - g
	if r-d < b {
		goto e
	}
	if b < 1 {
		goto b
	}
	e = g
	h = b
	f = d
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t != w {
		goto a
	}
	j = 1
	k = h + -1
	if k == 0 {
		goto b
	}
	e = e + j
	h = k
	f = f + j
	goto f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = l
	return
d:
	l = 0
	goto c
e:
	*I(p.Add(a, u(l1))) = -993
	goto d
b:
	*I(p.Add(a, u(l1))) = -994
	*I(p.Add(a, v(u(l1))+8)) = d + b
	x = *I(p.Add(a, v(u(l0))+4))
	l = x
	goto c
a:
	*I(p.Add(a, u(l1))) = -993
	goto d
}
func Fn18212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, d, l, e, n, o, q, r, s, t, w, x, y i
	var f, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	j = Fn9478(m, l1)
	a = m.M
	k = Fn9478(m, l2)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	e = (j + k + 2) * l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(e) < u(n) {
		goto c
	}
	o = Fn28750(m, l0+24, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
c:
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = l1
	w = m.T0[t].(func(*base.Module, i, i, i, i, i) i)(m, d, r, e, 173055, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = w
b:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(y)
	g = 0
e:
	m.G0 = c + 16
	return g
d:
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	g = f
	goto e
a:
	return 0
}
func Fn18608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, h, f, r, c, s, b, t, d, j, e, k, w, l, x i
	var n, y, g i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if -1 < q {
		goto b
	}
	h = o
c:
	if u(l1) <= u(h) {
		g = 0
		goto a
	}
	f = Fn52206(m, l1<<2, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if f == 0 {
		g = 1
		goto a
	}
	c = 0
	s = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(b < c)
	if b < c {
		goto e
	}
	d = b
f:
	if d == 0 {
		goto g
	}
	j = l0 + 8
	e = c
	k = d
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b < c {
		goto i
	}
	l = j
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 4))) = x
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto h
	}
g:
	if -1 < b {
		goto k
	}
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, y)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	g = 0
a:
	return g
b:
	h = 1
	goto c
d:
	return 0
e:
	d = s
	goto f
i:
	l = w
	goto j
}
func Fn19171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, g, h, c, j, k, l, n, o, d, q, r, s, e, t, w i
	var x, y, z, f, A, C, D i
	_, _, _, _ = g, n, x, A
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if b == 6 {
		goto b
	}
	if b != 1 {
		goto c
	}
b:
	g = Fn28764(m, l2, 1017064, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	Fn19095(m, l0, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
c:
	c = *I(p.Add(a, v(u(l0))+164))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9813(m, l2, 32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	e = m.T0[s].(func(*base.Module, i, i) i)(m, d, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9478(m, e)
	a = m.M
	x = Fn28764(m, l2, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+232)))
	if z != 0 {
		goto e
	}
	f = 1509896
f:
	A = Fn28764(m, l2, f, 5)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto d
	}
a:
	return
e:
	f = 1518755
	goto f
}
func Fn19176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, h, c, y, j, k, l, z, A, d, n, C, D, o i
	var q, r, s, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if f != 0 {
		h = 1
		c = *I(p.Add(a, v(u(e))+12))
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 1))))
		if y != 0 {
			j = h
		} else {
			j = 2
		}
		k = *I(p.Add(a, v(u(c))+36))
		l = *I(p.Add(a, v(u(c))+40))
		if k == l {
			w = 0
		} else {
			z = *I(p.Add(a, v(u(c))+32))
			A = *I(p.Add(a, v(u(c))+52))
			d = k
			n = 0
			for {
				C = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<2+i(u(d)>>6)&67108860)), 0, 4)))
				D = *I(p.Add(a, base.MemoryEA(m, v(u(C+d&255<<2)), 0, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 80, 4)))
				q = 4096
				if u(o) < u(q) {
					r = o
				} else {
					r = q
				}
				s = r + n
				t = d + 1
				if l != t {
					d = t
					n = s
					continue
				}
				break
				break
			}
			w = s
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = w
		*B(p.Add(a, v(u(l0))+4)) = b(j)
		*I(p.Add(a, u(l0))) = f
		x = h
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
		x = g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(x)
	return
}
func Fn19270(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, q, r, s, t, e, w, f, g, x, y, d, z i
	var A, C, D, h, E, j, F, k, G, H, J i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if n != 0 {
		d = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 468, 4)))
	e = m.T0[t].(func(*base.Module, i, i, i) i)(m, c, q, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+260)) = f
	*B(p.Add(a, v(u(c))+177)) = b(f)
	j = e
d:
	F = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, k, j, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 1
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 172, 1))) = b(A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 216, 4)))
	h = m.T0[D].(func(*base.Module, i) i)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		j = h
		goto d
	}
	return 0
c:
	g = 0
	*I(p.Add(a, v(u(c))+260)) = g
	*B(p.Add(a, v(u(c))+177)) = b(g)
	*I(p.Add(a, v(u(c))+288)) = 1
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	d = y
	goto b
a:
	return 0
}
func Fn19457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, t, w, x, l, y, z, e, A, c, g, n, o, q, C i
	var r, h, k i
	var f j
	s = m.G0
	d = s - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = l
c:
	m.G0 = d + 32
	return k
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		k = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	n = 0
	*I(p.Add(a, v(u(c))+128)) = n
	*I(p.Add(a, v(u(c))+112)) = n
	*I(p.Add(a, u(c))) = 10062444
	o = 3
	*I(p.Add(a, v(u(c))+48)) = o
	*I(p.Add(a, v(u(c))+116)) = c + 120
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+44)) = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if C&4096 != 0 {
		goto d
	}
	r = o
e:
	*I(p.Add(a, v(u(c))+52)) = r
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(h)
	*I(p.Add(a, v(u(c))+176)) = h
	*I(p.Add(a, v(u(c))+172)) = 15060140
	*J(p.Add(a, v(u(c))+164)) = 0
	*B(p.Add(a, v(u(c))+160)) = b(h)
	*I(p.Add(a, u(c))) = 10086572
	k = e
	goto c
b:
	return 0
d:
	r = g
	goto e
}
func Fn19717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, t, w, x, l, y, z, e, A, c, g, n, o, q, C i
	var r, h, k i
	var f j
	s = m.G0
	d = s - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = l
c:
	m.G0 = d + 32
	return k
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		k = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	n = 0
	*I(p.Add(a, v(u(c))+128)) = n
	*I(p.Add(a, v(u(c))+112)) = n
	*I(p.Add(a, u(c))) = 10062444
	o = 3
	*I(p.Add(a, v(u(c))+48)) = o
	*I(p.Add(a, v(u(c))+116)) = c + 120
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+44)) = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if C&4096 != 0 {
		goto d
	}
	r = o
e:
	*I(p.Add(a, v(u(c))+52)) = r
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(h)
	*B(p.Add(a, v(u(c))+176)) = b(h)
	*I(p.Add(a, v(u(c))+172)) = h
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10087356
	k = e
	goto c
b:
	return 0
d:
	r = g
	goto e
}
func Fn20412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, n, o, q j
	var r, d, b, e, s, f, t, w, x, y, g, z, A, B, C, h i
	var D, E, F, k, G i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if r == 0 {
		goto b
	}
	d = 0
	b = d
	e = d
c:
	s = *I(p.Add(a, v(u(l0))+112))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	m.T0[w].(func(*base.Module, i, i, i))(m, f, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+112))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y+b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	l = m.T0[A].(func(*base.Module, i) j)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *J(p.Add(a, v(u(l0))+120))
	*J(p.Add(a, v(u(l0))+120)) = l | n
	C = *I(p.Add(a, v(u(l0))+112))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C+b)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 192, 4)))
	o = m.T0[E].(func(*base.Module, i) j)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *J(p.Add(a, v(u(l0))+128))
	*J(p.Add(a, v(u(l0))+128)) = o | q
	k = e + 1
	G = *I(p.Add(a, v(u(l0))+136))
	if u(k) < u(G) {
		b = b + 4
		e = k
		goto c
	}
b:
	return
a:
	return
}
func Fn20750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	*I(p.Add(a, u(b))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	if o != l0+448 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+452)) = b
d:
	*I(p.Add(a, v(u(l0))+448)) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	*I(p.Add(a, v(u(l0))+456)) = q + 1
c:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn20768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, k, l, n, o, q, r, s, t, f, w, x, y, d i
	var z, c i
	var g, A, C j
	h = m.G0
	b = h - 48
	m.G0 = b
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn16390(m, k, 20000, b+47)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = e
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*J(p.Add(a, v(u(b))+24)) = g
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, v(u(b))+8)) = C
	s = Fn20764(m, q, b+24, o, r, b+8, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		c = e
		goto a
	}
	f = 0
	w = *I(p.Add(a, v(u(l0))+20))
	if w != 0 {
		c = f
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 1))))
	if y != 0 {
		c = f
		goto a
	}
	d = 0
	Fn52178(m, 3522, d, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 48
	return c
b:
	return 0
}
func Fn20790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, r, h, c, s, t, w, x, y, e, k, l, g i
	var z, n, o j
	f = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	if h == f {
		g = f
		goto a
	}
	c = h
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if s == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	if t == 0 {
		goto b
	}
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4)))
	if w == 1 {
		goto e
	}
	x = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	Fn52178(m, 3569, 0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	g = 1
a:
	m.G0 = d + 16
	return g
g:
	g = f
	goto a
b:
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto c
	}
	goto g
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		goto h
	}
	k = 4
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = k
	*B(p.Add(a, v(u(c))+495)) = b(base.B2i32(e == 0))
	z = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	if e == 1 {
		goto j
	}
	n = 4294967295
k:
	if e != 0 {
		goto l
	}
	o = 11
m:
	*J(p.Add(a, v(u(c))+436)) = z<<32 | o
	goto b
f:
	return 0
h:
	k = 3
	goto i
j:
	n = 3
	goto k
l:
	o = n
	goto m
}
func Fn21212(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 148
	Fn20794(m, b+12)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+128)) = 0
	}
	f = *I(p.Add(a, v(u(l0))+112))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+112)) = 0
	}
	g = *I(p.Add(a, v(u(l0))+96))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+96)) = 0
	}
	h = *I(p.Add(a, v(u(l0))+80))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	j = *I(p.Add(a, v(u(l0))+64))
	if j == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+64)) = 0
	}
	k = *I(p.Add(a, v(u(l0))+48))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+48)) = 0
	}
	l = *I(p.Add(a, v(u(l0))+32))
	if l == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+32)) = 0
	}
	m.G0 = b + 16
	return l0
}
func Fn21406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, e, q, h, c, r, j, d, f, s, t, w, g, x, y, k i
	var l, z, A, n, C i
	o = m.G0
	e = o - 16
	m.G0 = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if h < 0 {
		c = q
	} else {
		c = h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if j < 0 {
		d = r
	} else {
		d = j
	}
	f = Fn14961(m, l0, c+d, e+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if w < 0 {
		g = t
	} else {
		g = f
	}
	if d == 0 {
	} else {
		if d == 0 {
		} else {
			x = *I(p.Add(a, u(l1)))
			y = i(*S(p.Add(a, v(u(l1))+11)))
			if y < 0 {
				k = x
			} else {
				k = l1
			}
			base.MemoryCopy(m, g, k, d)
		}
	}
	l = g + d
	if c == 0 {
	} else {
		if c == 0 {
		} else {
			z = *I(p.Add(a, u(l2)))
			A = i(*S(p.Add(a, v(u(l2))+11)))
			if A < 0 {
				n = z
			} else {
				n = l2
			}
			base.MemoryCopy(m, l, n, c)
		}
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 1))) = b(C)
	m.G0 = e + 16
	return
}
func Fn21574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, b, c, e, f, g, h, l, n, o, q, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+j)), 0, 4))) = k
	b = 0
	for {
		c = l0 + b
		e = c + 4
		*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
		f = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = 0
		g = b + f
		if g != 108 {
			b = g
			continue
		}
		break
		break
	}
	h = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = n
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 8))) = 0
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	*I(p.Add(a, v(u(l0))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = r
	return l0
}
func Fn22042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, k, l, n, o, e, f, b, q, r, g, s, h, t, w i
	var j, x i
	if l2 < 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	if c == 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(d))+107)))
	if l != 0 {
		goto a
	}
	n = Fn27316(m, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		return 1
	}
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e != f {
		goto c
	}
	return 0
b:
	return 0
c:
	b = e
d:
	q = *I(p.Add(a, v(u(l0))+32))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	g = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(g)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s+b&255<<(uint(g)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	j = m.T0[w].(func(*base.Module, i, i, i) i)(m, h, l1, l2+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if j != 0 {
		goto e
	}
	if f+-1 != b {
		b = b + 1
		goto d
	}
e:
	return j
}
func Fn22218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, j, k, l, n, o, d, q, r, s, t, w, x, y i
	var c, e, z, A, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = *I(p.Add(a, v(u(l0))+20))
	if u(g) <= u(b) {
		f = 137
		goto b
	}
	if l2 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, l0, b, l1, h, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
c:
	e = *I(p.Add(a, v(u(l0))+36))
	if c != 137 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+36)) = e + 1
	z = Fn22210(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
b:
	return f
d:
	d = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if q != 6 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, b, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
a:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto c
e:
	*I(p.Add(a, v(u(l0))+24)) = e
	f = c
	goto b
}
func Fn22782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, g, n, f, o, q, r, s, c, e, t, w, h, x i
	var y d
	var z, k, A j
	l = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if g == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, v(u(l0))+16))
	if u(n-f) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = f + 8
	c = g
	e = f
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if t == 3 {
		goto e
	}
	w = 3
	*B(p.Add(a, v(u(c))+4)) = b(w)
e:
	*I(p.Add(a, u(c))) = e
	if e == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = c + 8
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	k = z + 8
	*J(p.Add(a, v(u(l0))+104)) = k
	A = *J(p.Add(a, v(u(l0))+96))
	if v(k) < v(A) {
		goto a
	}
	h = 0
	Fn52178(m, 6110, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	return
c:
	o = Fn52150(m, l0+12, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		s = *I(p.Add(a, v(u(l0))+68))
		c = s
		e = o
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn22899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, k, l, n, d, o, q, r, s, t, w, x, e i
	var f, y, g j
	h = m.G0
	b = h - 32
	m.G0 = b
	c = Fn9013(m, 16, 9685386)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	*J(p.Add(a, v(u(b))+8)) = f
	l = Fn22900(m, l1, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
c:
	m.G0 = b + 32
	return e
b:
	d = Fn22897(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	*J(p.Add(a, v(u(b))+16)) = g
	r = Fn22900(m, l1, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = r
		goto c
	}
a:
	return 0
d:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, c)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn23118(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, j, d, e, k, l, n, f, o, q, r, s, t, w i
	var x, g i
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = c + d
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if k != 32 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	Fn52178(m, 1458, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	g = 1
e:
	m.G0 = b + 32
	return g
c:
	n = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, f, c, e, 64, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != r {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if t == 0 {
		g = n
		goto e
	}
f:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = w
	Fn52178(m, 1059, 0, b+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	return 0
}
func Fn23151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, d, x, e, n, o, y, g, f, q, r, s, z, A i
	var C, D, E, F, G, l i
	var K j
	t = m.G0
	c = t - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w != 1 {
		l = 0
		goto a
	}
	d = c + 28
	x = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(x)
	e = 0
b:
	n = d + e
	if e == 192 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+7)), 0, 1))) = b(o)
	if o != 0 {
		e = e + 1
		goto b
	}
d:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
e:
	q = d + f
	if g == 192 {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[14]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		f = f + s
		goto e
	}
g:
	A = f + -5
	*H(p.Add(a, u(d))) = h(A)
	C = i(*H(p.Add(a, v(u(d))+2)))
	D = f - C + -8
	*H(p.Add(a, v(u(d))+4)) = h(D)
	*I(p.Add(a, v(u(c))+428)) = 1124
	*I(p.Add(a, v(u(c))+424)) = 512845
	*I(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = 8589934593
	K = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	E = Fn15017(m, l1+776, c+8, K)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if E != 0 {
		l = 1
		goto a
	}
	G = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = G
	*I(p.Add(a, u(l0))) = 2
	l = 0
a:
	m.G0 = c + 432
	return l
c:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+7)), 0, 1))) = b(y)
	goto d
f:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(z)
	goto g
h:
	return 0
}
func Fn23248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, d, k, l, n, b, o, q, r i
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = f
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(j-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, u(b))) = o
	q = *I(p.Add(a, v(u(l0))+48))
	if q != l0+44 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+48)) = b
d:
	*I(p.Add(a, v(u(l0))+44)) = b
	r = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = r + 1
c:
	return base.B2i32(b == 0)
a:
	k = Fn52150(m, c, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn23259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, g, w, x, y, h, j, z, l, A, C, D, E i
	var F, G, n, H, J, K, d, L, o, e, N, q, f, O i
	_, _, _, _ = A, C, H, J
	r = m.G0
	c = r - 16
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 1))))
	if s&1 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if g != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 4)))
	*I(p.Add(a, v(u(l0))+v(k[15]))) = w + 1
a:
	m.G0 = c + 16
	return
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 4)))
		*I(p.Add(a, v(u(l0))+v(k[15]))) = y + 1
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+v(k[16])))
	j = l0 + 3384
	z = *I(p.Add(a, v(u(l0))+v(k[16])))
	if j == z {
		goto d
	}
	l = l0 + 3240
	A = Fn9546(m, l)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[16]))) = j
	C = Fn9550(m, l)
	a = m.M
d:
	D = Fn23245(m, l1, l0, c+15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	G = *I(p.Add(a, v(u(l0))+v(k[16])))
	if h == G {
		goto f
	}
	n = l0 + 3240
	H = Fn9546(m, n)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[16]))) = h
	J = Fn9550(m, n)
	a = m.M
f:
	if D != 0 {
		goto g
	}
	if F&1 != 0 {
		goto a
	}
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if L != 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, v(u(d))+8)) = b(o)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = N + o
	q = *I(p.Add(a, u(e)))
	if q == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if f == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = O + 1
b:
	goto a
e:
	return
}
func Fn23295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, d, j, e, k, l, n, b, o, q, r i
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(j-e) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
b:
	if b != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	return
a:
	k = Fn52150(m, d, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = r + 1
	return
}
func Fn24253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = q + 1
	goto d
}
func Fn24379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn24404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*I(p.Add(a, u(b))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if o != l0+164 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+168)) = b
d:
	*I(p.Add(a, v(u(l0))+164)) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	*I(p.Add(a, v(u(l0))+172)) = q + 1
c:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn24869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, n, g, o, k, q, r, l, s, t, c, w, d, x i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = b + 1
	*I(p.Add(a, u(l1))) = f
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if n != 114 {
		d = f
		goto a
	}
	g = b + 2
	*I(p.Add(a, u(l1))) = g
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if o != 117 {
		d = g
		goto a
	}
	k = b + 3
	*I(p.Add(a, u(l1))) = k
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if q != 101 {
		d = k
		goto a
	}
	*I(p.Add(a, u(l1))) = b + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	l = *I(p.Add(a, v(u(l2))+44))
	if 23 < r-l {
		c = l
		goto b
	}
	Fn17616(m, l2+32, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l2))+44))
	c = t
b:
	*I(p.Add(a, v(u(l2))+44)) = c + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	w = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(w)
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 3
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d - x
	return
c:
	return
}
func Fn25130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, l, n, o, q, b, r, e, s, t, w, x, f, g, y i
	var z, A, B, C, h, D, E, F, c i
	var G j
	if l2 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	d = 0
	l = Fn28270(m, k, l0, 2, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 1
		goto b
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	b = Fn14822(m, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(l1))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, e, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+4))
	if w != 0 {
		goto e
	}
	g = 0
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	m.T0[z].(func(*base.Module, i, i, i))(m, f, b, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 72, 4)))
	return base.B2i32(C == 3)
b:
	return c
a:
	return 0
d:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, u(l4))) = G + 1
	if l3 == 0 {
		goto g
	}
	h = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	E = Fn28270(m, D, l0, 2, h, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = h
		goto b
	}
g:
	c = 0
	goto b
e:
	g = 1024
	goto f
}
func Fn25483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	var b j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 0
	base.MemoryFill(m, l0, i(0), i(57))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = -1
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = b
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 2))) = h(f)
	*I(p.Add(a, v(u(l0))+92)) = e
	base.MemoryFill(m, l0+104, i(0), i(33))
	if 18 < u(l1) {
	} else {
		if i(base.Ui32(i(505977))>>(uint(l1)%32))&1 == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 10758016, 4)))
			*I(p.Add(a, v(u(l0))+20)) = g
		}
	}
	return l0
}
func Fn25585(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, O, P, Q, f, g, R, S, T, U, C, h, j, c, V i
	var e, d, W, D, l, E, n, o, q, X, r, F, s, G, t, H i
	var J, K, Y, L, w, x, y, Z, aa, N, ab, ac, b, ad, ae, af i
	var ag, ah, ai i
	_ = V
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	A = *I(p.Add(a, v(u(l0))+24))
	if u(z) < u(A) {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = O
b:
	V = 10793040
	e = *I(p.Add(a, v(u(l0))+44))
	d = 0
	W = *I(p.Add(a, base.MemoryEA(m, 10793040, 4, 4)))
	if u(W) <= u(c+-1) {
		b = d
		goto a
	}
	D = *I(p.Add(a, k[18]))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D+c<<2+-4)), 0, 4)))
	E = l & 255
	if E != 0 {
		goto e
	}
	t = e
	H = l
f:
	J = i(u(H) >> 16)
	if J == 823 {
		b = d
		goto a
	}
	K = J << 4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 10793792, 4)))
	L = t - e
	w = t
	x = c - L
	y = Y + L
g:
	if x != 0 {
		goto h
	}
	b = K + 10793792
a:
	if b == 0 {
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	return ae
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Q = *I(p.Add(a, v(u(l0))+16))
	f = z
	g = P
j:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 0, 1))))
	switch S + -4 {
	case 0, 4:
		goto k
	default:
		c = g
		goto b
	case 5:
		goto l
	}
m:
	c = j
	goto b
k:
	C = 1
	h = f + C
	*I(p.Add(a, v(u(l0))+28)) = h
	j = g + C
	*I(p.Add(a, v(u(l0))+48)) = j
	if h != A {
		f = h
		g = j
		goto j
	}
	goto m
l:
	T = Fn25586(m, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return T
	}
n:
	return 0
i:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	ah = Fn52155(m, ag, e, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+44)) = ah
	return 1033
e:
	n = e
	o = l
	q = E
o:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 10806960, 1))))
	if u(r) < u(q) {
		b = d
		goto a
	}
	if u(i(u(o)>>8)&255) < u(r) {
		b = d
		goto a
	}
	F = n + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D+(i(u(o)>>16)-q+r)<<2)), 0, 4)))
	G = s & 255
	if G != 0 {
		n = F
		o = s
		q = G
		goto o
	}
	t = F
	H = s
	goto f
c:
	b = d
	goto a
h:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	N = 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10806960, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 10806960, 1))))
	if ab == ac {
		w = w + N
		x = x + -1
		y = y + N
		goto g
	}
	goto c
	goto c
}
func Fn25694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, b, c, x, y, d, z, A, e, B, C i
	var D, E, f, g i
	var h, k, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 188, 4)))
	h = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	k = m.T0[t].(func(*base.Module, i) j)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if (h|k)&4611686018427387904 == 0 {
		goto b
	}
	l = h & 4611686018427387904
	if base.I32_wrap_i64(j(v(l)>>62)) != 0 {
		goto c
	}
	b = 0
d:
	n = 0
	if k&4611686018427387904 == n {
		goto e
	}
	c = base.B2i32(l == n)
f:
	return c
b:
	if l2 == 0 {
		g = 0
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	d = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2+y<<(uint(d)%32))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2+C<<(uint(d)%32))), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	g = base.B2i32(f < e) - base.B2i32(e < f)
g:
	return g
a:
	return 0
c:
	b = -1
	goto d
e:
	c = b
	goto f
}
func Fn26021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, d, e, w, f, g, h, x, k, l, y, c, n, o, q i
	var r, z, s j
	t = m.G0
	b = t - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(w+l1<<6)), 56, 8)))
	f = e & base.I32_wrap_i64(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	g = d & base.I32_wrap_i64(j(v(r)>>32))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	if f|g == 0 {
		q = l1
		goto a
	}
	h = l1
b:
	z = Fn26022(m, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+88))
	l = 6
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k+h<<(uint(l)%32))), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(base.I64_ctz(z))<<2)), 4, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(k+c<<(uint(l)%32))), 56, 8)))
	n = e & base.I32_wrap_i64(s)
	*I(p.Add(a, v(u(b))+8)) = n
	o = d & base.I32_wrap_i64(j(v(s)>>32))
	*I(p.Add(a, v(u(b))+12)) = o
	if n|o != 0 {
		h = c
		goto b
	}
	q = c
a:
	m.G0 = b + 16
	return q
c:
	return 0
}
func Fn26144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, g, n, d, h, o, j, k, e, f, q, r, s, c i
	l = m.G0
	b = l - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	g = Fn26145(m, l0, l1, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	j = l1
	k = 750884
	e = g
d:
	f = 1
	if e == 1525 {
		goto e
	}
	if e != 1680 {
		c = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	Fn52178(m, 1680, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
b:
	m.G0 = b + 32
	return c
c:
	d = 0
	if l2 == d {
		c = d
		goto b
	}
	h = Fn26145(m, l0, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	j = l2
	k = 750754
	e = h
	goto d
a:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = r
	*I(p.Add(a, v(u(b))+16)) = 332432
	Fn52178(m, 1525, 0, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn26718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, f, g, c, o, q, h, r, k, s, t, d, w, e i
	var l j
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = l2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == g {
		e = 0
		goto a
	}
	c = f
b:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	h = 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(h)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r+c&255<<(uint(h)%32))), 0, 4)))
	l = 4294967680
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 300, 4)))
	*J(p.Add(a, u(b))) = l
	d = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, k, b, 1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if d != 0 {
		e = d
		goto a
	}
	if g+-1 != c {
		c = c + 1
		goto b
	}
	e = d
a:
	m.G0 = b + 16
	return e
c:
	return 0
}
func Fn26876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, x, d, y, e, f, g, P, h, z, j, A, l, C i
	var D, E, Q, F, n, o, q, R, S, G, T, U, b, V, r, s i
	var H, t, W, X, Y, Z, aa, ab, ac, ad, w, J, ae, af, K, L i
	_ = N
	if l2 == 0 {
		goto a
	}
	N = 10760352
	c = 0
	O = *I(p.Add(a, base.MemoryEA(m, 10760352, 4, 4)))
	if u(O) <= u(l2+-1) {
		b = c
		goto b
	}
	x = *I(p.Add(a, k[19]))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x+l2<<2+-4)), 0, 4)))
	y = d & 255
	if y != 0 {
		goto c
	}
	l = l1
	C = d
d:
	D = i(u(C) >> 16)
	if D == 823 {
		b = c
		goto b
	}
	E = D << 4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 10793792, 4)))
	F = l - l1
	n = l
	o = l2 - F
	q = Q + F
e:
	if o != 0 {
		goto f
	}
	b = E + 10793792
b:
	if b != 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if V == 36 {
		goto a
	}
	r = l1
	s = 1
g:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 108, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, H, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto h
	}
	switch Y {
	case 0:
		goto a
	case 1:
		goto i
	default:
		w = s
	}
j:
	J = r + 1
	if u(J) < u(l1+l2) {
		r = J
		s = w
		goto g
	}
	if w&1 != 0 {
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1441, 1))))
	if ae&8 == 0 {
		L = -1
		goto k
	}
a:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 1))))
	if af&4 != 0 {
		goto l
	}
	K = 96
m:
	L = K
k:
	return L
c:
	e = l1
	f = d
	g = y
n:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 10806960, 1))))
	if u(h) < u(g) {
		b = c
		goto b
	}
	if u(i(u(f)>>8)&255) < u(h) {
		b = c
		goto b
	}
	z = e + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x+(i(u(f)>>16)-g+h)<<2)), 0, 4)))
	A = j & 255
	if A != 0 {
		e = z
		f = j
		g = A
		goto n
	}
	l = z
	C = j
	goto d
o:
	b = c
	goto b
f:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	G = 1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 10806960, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 10806960, 1))))
	if T == U {
		n = n + G
		o = o + -1
		q = q + G
		goto e
	}
	goto o
i:
	aa = 0
	ab = *I(p.Add(a, k[20]))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 72, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+t)), 0, 1))))
	if ad == aa {
		goto a
	}
	w = base.B2i32(u((t+-48)&255) < 10) & s
	goto j
h:
	return 0
l:
	K = 34
	goto m
}
func Fn27094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, h, f, r, c, s, b, t, d, j, e, k, w, l, x i
	var n, y, g i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if -1 < q {
		goto b
	}
	h = o
c:
	if u(l1) <= u(h) {
		g = 0
		goto a
	}
	f = Fn52206(m, l1<<2, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if f == 0 {
		g = 1
		goto a
	}
	c = 0
	s = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(b < c)
	if b < c {
		goto e
	}
	d = b
f:
	if d == 0 {
		goto g
	}
	j = l0 + 8
	e = c
	k = d
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b < c {
		goto i
	}
	l = j
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 4))) = x
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto h
	}
g:
	if -1 < b {
		goto k
	}
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, y)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	g = 0
a:
	return g
b:
	h = 1
	goto c
d:
	return 0
e:
	d = s
	goto f
i:
	l = w
	goto j
}
func Fn27095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, h, f, r, c, s, b, t, d, j, e, k, w, l, x i
	var n, y, g i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if -1 < q {
		goto b
	}
	h = o
c:
	if u(l1) <= u(h) {
		g = 0
		goto a
	}
	f = Fn52206(m, l1<<2, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if f == 0 {
		g = 1
		goto a
	}
	c = 0
	s = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(b < c)
	if b < c {
		goto e
	}
	d = b
f:
	if d == 0 {
		goto g
	}
	j = l0 + 8
	e = c
	k = d
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b < c {
		goto i
	}
	l = j
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 4))) = x
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto h
	}
g:
	if -1 < b {
		goto k
	}
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, y)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	g = 0
a:
	return g
b:
	h = 1
	goto c
d:
	return 0
e:
	d = s
	goto f
i:
	l = w
	goto j
}
func Fn27096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, h, f, r, c, s, b, t, d, j, e, k, w, l, x i
	var n, y, g i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if -1 < q {
		goto b
	}
	h = o
c:
	if u(l1) <= u(h) {
		g = 0
		goto a
	}
	f = Fn52206(m, l1<<2, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if f == 0 {
		g = 1
		goto a
	}
	c = 0
	s = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(b < c)
	if b < c {
		goto e
	}
	d = b
f:
	if d == 0 {
		goto g
	}
	j = l0 + 8
	e = c
	k = d
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b < c {
		goto i
	}
	l = j
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 4))) = x
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto h
	}
g:
	if -1 < b {
		goto k
	}
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, y)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	g = 0
a:
	return g
b:
	h = 1
	goto c
d:
	return 0
e:
	d = s
	goto f
i:
	l = w
	goto j
}
func Fn27097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, h, f, r, c, s, b, t, d, j, e, k, w, l, x i
	var n, y, g i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if -1 < q {
		goto b
	}
	h = o
c:
	if u(l1) <= u(h) {
		g = 0
		goto a
	}
	f = Fn52206(m, l1<<2, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if f == 0 {
		g = 1
		goto a
	}
	c = 0
	s = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(b < c)
	if b < c {
		goto e
	}
	d = b
f:
	if d == 0 {
		goto g
	}
	j = l0 + 8
	e = c
	k = d
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b < c {
		goto i
	}
	l = j
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 4))) = x
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto h
	}
g:
	if -1 < b {
		goto k
	}
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, y)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	g = 0
a:
	return g
b:
	h = 1
	goto c
d:
	return 0
e:
	d = s
	goto f
i:
	l = w
	goto j
}
func Fn27675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, l, e, n, d, o, q, r, s, t, f, w, x, b i
	var g, y, z j
	h = m.G0
	c = h - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(l+-2) < 3 {
		b = 0
		goto a
	}
	e = 0
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, 0, 17709960, 8)))
	if v(g) <= v(y) {
		b = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	d = Fn9646(m, c+4, 9359917)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 824, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
c:
	if q&32768 != 0 {
		b = e
		goto a
	}
	z = *J(p.Add(a, k[21]))
	*J(p.Add(a, v(u(l2))+16)) = z
	f = 1
	w = Fn22962(m, l1, 360930, f, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
a:
	m.G0 = c + 16
	return b
b:
	return 0
}
func Fn28161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, f, t, g, w, x, y, z, c, A, h, C, k, l, D, n i
	var d, E, F, o, q, G, J, r, e, K, L, N, O i
	_ = y
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1697, 1))))
	if s != 0 {
		goto a
	}
	f = 1
	*B(p.Add(a, v(u(l0))+1697)) = b(f)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if t != f {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 260, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, g, 7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	c = l0 + 276
	A = *I(p.Add(a, v(u(l0))+280))
	h = i(u(A+31)>>3) & 536870908
	if h == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+276))
	base.MemoryFill(m, C, i(0), h)
d:
	k = *I(p.Add(a, v(u(l0))+160))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+l1*112)), 12, 4)))
	if l == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k+l1*112)), 52, 4)))
	n = l * 24
	d = D + 16
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	o = F + -1
	q = E + i(u(o)>>3)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	J = i(j(G) | j(i(1)<<(uint(o&7)%32)))
	*B(p.Add(a, u(q))) = b(J)
	r = n + -24
	if r != 0 {
		n = r
		d = d + 24
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+344)) = c
	*I(p.Add(a, v(u(l0))+340)) = c
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if K&1 == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 152, 4)))
	m.T0[N].(func(*base.Module, i))(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn28273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, k, l, n, o, q, r, G, s, e, H, c, f, J i
	var K, t, L, N, O, P, Q, w, x, R, S, y, T, z, A, C i
	var D, V, E, W, X, Y, F, Z, aa i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if d != 0 {
		goto c
	}
	g = 0
	h = 1
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8+l1<<3+g<<2)), 0, 4)))
	if k == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = n
	r = l
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 172, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1256, 4)))
	if s == 0 {
		goto f
	}
	e = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	c = H
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4)))
	if f == -1 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 340, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	t = K + i(u(f)>>3)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	N = i(j(L) | j(i(1)<<(uint(f&7)%32)))
	*B(p.Add(a, u(t))) = b(N)
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))))
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 344, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = *I(p.Add(a, v(u(c))+228))
	x = Q + i(u(w)>>3)
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	S = i(j(R) | j(i(1)<<(uint(w&7)%32)))
	*B(p.Add(a, u(x))) = b(S)
b:
	y = *I(p.Add(a, v(u(c))+220))
	if y != 0 {
		c = y
		goto h
	}
	T = *I(p.Add(a, v(u(e))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 224, 4)))
	if z != 0 {
		e = z
		goto g
	}
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C != 0 {
		q = C
		r = A
		goto e
	}
a:
	D = 1
	if h&D != 0 {
		g = D
		h = 0
		goto d
	}
	V = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 152, 4)))
	m.T0[X].(func(*base.Module, i))(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto i
	}
	return d
c:
	F = 0
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(14844664), 4)))))
	m.T0[Z].(func(*base.Module, i, i, i))(m, 1064, l0+45, F)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		return d
	}
i:
	return 0
}
func Fn28620(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, j, l, n, o, q, r, s, t, w, x, y i
	var z, d i
	_, _ = w, x
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	if c == 0 {
		goto b
	}
	f = Fn9460(m, c, b+12, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	l = Fn9460(m, j+1, b+12, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+12))
	q = Fn9460(m, o+1, b+12, 10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l*100 + f*10000 + q
c:
	m.G0 = b + 16
	return d
b:
	*I(p.Add(a, v(u(l0))+80)) = 2014
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	w = Fn9465(m, l0+85, t)
	a = m.M
	x = 0
	y = i(*H(p.Add(a, k[22])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(y)
	z = *I(p.Add(a, k[23]))
	*I(p.Add(a, v(u(l0))+597)) = z
	d = s
	goto c
a:
	return 0
}
func Fn28673(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, k, e, l, n, d, o, q, b i
	var c j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 4)))
	Fn9058(m, f)
	a = m.M
	g = *I(p.Add(a, v(u(l0))+616))
	Fn9058(m, g)
	a = m.M
	h = *I(p.Add(a, v(u(l0))+620))
	Fn9058(m, h)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	Fn9058(m, k)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	if e == 0 {
		goto b
	}
	Fn28635(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, v(u(l0))+652))
	Fn9058(m, n)
	a = m.M
	d = *I(p.Add(a, v(u(l0))+608))
	if d == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn259(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
c:
	b = 0
	*I(p.Add(a, v(u(l0))+896)) = b
	*I(p.Add(a, v(u(l0))+652)) = b
	*I(p.Add(a, v(u(l0))+888)) = b
	c = 0
	*J(p.Add(a, v(u(l0))+640)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+608)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+616)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+632)), 0, 4))) = b
	return
a:
	return
}
func Fn28708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, l, b, n, o, q, r, s, f, c, g, t, w, d, h, x i
	var y, e i
	_ = x
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18366772, 1))))
	if n != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 460523
	o = *I(p.Add(a, k[24]))
	Fn28603(m, l0, 2059, 1081172, o, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = j
b:
	m.G0 = b + 32
	return e
d:
	if u(l2) < 5 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 392032
	r = *I(p.Add(a, k[24]))
	Fn28603(m, l0, 2059, 1081172, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	if 4 < u(l2) {
		goto c
	}
	f = l2<<2 + 18366752
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	w = Fn9471(m, t, l1)
	a = m.M
	if w != 0 {
		f = c
		goto f
	}
	d = g
g:
	if d != 0 {
		e = d
		goto b
	}
	h = 0
	x = Fn28704(m, l0, l1, l2, b, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = h
		goto b
	}
a:
	return 0
c:
	d = 0
	goto g
}
func Fn28798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, e, o, q, r, s, t, d, f, w, x i
	var h, k, l, n j
	g = l1
	c = l4
	if c != 0 {
		e = 8
	} else {
		e = 4
	}
	if u(e) <= u(l3) {
		if c == 0 {
			s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
			t = i(*H(p.Add(a, u(l2))))
			d = s
			f = t
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			r = *I(p.Add(a, u(l2)))
			d = q
			f = r
		}
		if u(d) <= u(l3) {
			if c != 0 {
				h = 5
			} else {
				h = 3
			}
			k = base.I64_extend_i32_u(f)
			if c != 0 {
				l = 6
			} else {
				l = 4
			}
			if g != 0 {
				n = 0
			} else {
				n = l * k
			}
			if v(h*k+base.I64_extend_i32_u(e)+n) <= v(base.I64_extend_i32_u(d)) {
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(c)
				*B(p.Add(a, v(u(l0))+20)) = b(g)
				*I(p.Add(a, v(u(l0))+12)) = d
				*I(p.Add(a, v(u(l0))+8)) = f
				*I(p.Add(a, u(l0))) = l2
				return
			}
			x = 10
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(x)
			*I(p.Add(a, u(l0))) = 0
			return
		}
		w = 10
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(w)
		*I(p.Add(a, u(l0))) = 0
		return
	}
	o = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(o)
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn29774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, d, x, g, W, f, h, y, z, A, B, k, C, D, E, F i
	var G, l, b, H, n, I, K, L, X, c, N, O, o, Y, P, q i
	var r, s, t, e, w, Q, R, S, Z, T, U i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	V = m.G0
	d = V - 16
	m.G0 = d
	if l3 < 2 {
		goto a
	}
	x = 8
	g = d + x
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ab
	W = base.I32_div_s(l3+-2, i(2))
	f = l0
	h = 0
c:
	y = 1
	z = h << (uint(y) % 32)
	A = z | y
	B = f + h<<4
	k = B + 16
	C = z + 2
	if C < l3 {
		goto d
	}
	l = A
	b = k
e:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ac
	H = 8
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+H)), 0, 8))) = ad
	if l <= W {
		f = b
		h = l
		goto c
	}
	n = l1 + -16
	if b != n {
		goto f
	}
	ae = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(b))) = ae
	af = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = af
a:
	m.G0 = d + 16
	return
f:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(b))) = ag
	I = l1 + -8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = ah
	ai = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(n))) = ai
	aj = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(I))) = aj
	K = 16
	L = (b + K - l0) >> 4
	X = m.G0
	c = X - K
	m.G0 = c
	if L < 2 {
		goto b
	}
	N = i(u(L+-2) >> 1)
	O = l0 + N<<4
	U = 0
	o = b + U
	Y = Fn29759(m, O, o)
	a = m.M
	if Y == U {
		goto b
	}
	P = 8
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = al
	r = o
	t = N
	w = O
	q = r
	s = t
	e = w
g:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = am
	Q = 8
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+Q)), 0, 8))) = an
	if s == 0 {
		goto h
	}
	R = i(u(s+-1) >> 1)
	S = l0 + R<<4
	Z = Fn29759(m, S, c)
	a = m.M
	if Z != 0 {
		r = e
		t = R
		w = S
		q = r
		s = t
		e = w
		goto g
	}
h:
	ao = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = ao
	T = 8
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8))) = ap
b:
	m.G0 = c + 16
	goto a
d:
	D = B + 32
	E = Fn29759(m, k, D)
	a = m.M
	if E != 0 {
		goto i
	}
	F = k
j:
	if E != 0 {
		goto k
	}
	G = A
l:
	l = G
	b = F
	goto e
i:
	F = D
	goto j
k:
	G = C
	goto l
}
func Fn29886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, e, j, f, g, h, i, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	j = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(j, d(0)) == 0 {
		goto c
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto d
	}
	f = d(0)
	if base.F64_lt(a, f) != 0 {
		b = f
		goto a
	}
b:
	return
a:
	*D(p.Add(c, u(l0))) = b
	goto b
c:
	if base.F64_le(e, d(0)) == 0 {
		goto e
	}
	h = d(0)
	if base.F64_gt(a, h) != 0 {
		b = h
		goto a
	}
	goto b
d:
	g = d(3.141592653589793)
	if base.F64_gt(a, g) != 0 {
		b = g
		goto a
	}
	goto b
e:
	i = d(-3.141592653589793)
	if base.F64_lt(a, i) == 0 {
		goto b
	}
	b = i
	goto a
}
func Fn30060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, e, j, f, g, h, i, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	j = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(j, d(0)) == 0 {
		goto c
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto d
	}
	f = d(0)
	if base.F64_lt(a, f) != 0 {
		b = f
		goto a
	}
b:
	return
a:
	*D(p.Add(c, u(l0))) = b
	goto b
c:
	if base.F64_le(e, d(0)) == 0 {
		goto e
	}
	h = d(0)
	if base.F64_gt(a, h) != 0 {
		b = h
		goto a
	}
	goto b
d:
	g = d(3.141592653589793)
	if base.F64_gt(a, g) != 0 {
		b = g
		goto a
	}
	goto b
e:
	i = d(-3.141592653589793)
	if base.F64_lt(a, i) == 0 {
		goto b
	}
	b = i
	goto a
}
func Fn30075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, q, c, C, r, e, s, h, E, j, F, k, G i
	var l, H, f i
	var I, K, n, L, N, g, t, w, o, x d
	y = m.G0
	b = y - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 117, 1))))
	if z != 0 {
		f = 1
		goto a
	}
	A = m.G0
	q = 16
	c = A - q
	m.G0 = c
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(I, K)
	Fn29844(m, c+8)
	a = m.M
	n = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + q
	*D(p.Add(a, v(u(b))+16)) = n
	C = m.G0
	r = 16
	e = C - r
	m.G0 = e
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	N = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(L, N)
	Fn29844(m, e+8)
	a = m.M
	g = *D(p.Add(a, v(u(e))+8))
	m.G0 = e + r
	*D(p.Add(a, v(u(b))+8)) = g
	if base.F64_lt(g, d(0)) == 0 {
		o = n
		x = g
		goto b
	}
	t = base.F64_neg(g)
	*D(p.Add(a, v(u(b))+8)) = t
	w = base.F64_neg(n)
	*D(p.Add(a, v(u(b))+16)) = w
	o = w
	x = t
b:
	s = 1
	if base.F64_ge(o, d(0)) == 0 {
		goto c
	}
	if base.F64_le(o, x) != 0 {
		f = s
		goto a
	}
c:
	h = 16
	E = m.G0
	j = E - h
	m.G0 = j
	F = Fn29441(m, b+h, b+24, j+15)
	a = m.M
	m.G0 = j + h
	if F != 0 {
		f = s
		goto a
	}
	k = 16
	G = m.G0
	l = G - k
	m.G0 = l
	H = Fn29441(m, b+k, b+8, l+15)
	a = m.M
	m.G0 = l + k
	f = H
a:
	m.G0 = b + 32
	return f
}
func Fn30097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, e, j, f, g, h, i, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	j = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(j, d(0)) == 0 {
		goto c
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto d
	}
	f = d(0)
	if base.F64_lt(a, f) != 0 {
		b = f
		goto a
	}
b:
	return
a:
	*D(p.Add(c, u(l0))) = b
	goto b
c:
	if base.F64_le(e, d(0)) == 0 {
		goto e
	}
	h = d(0)
	if base.F64_gt(a, h) != 0 {
		b = h
		goto a
	}
	goto b
d:
	g = d(3.141592653589793)
	if base.F64_gt(a, g) != 0 {
		b = g
		goto a
	}
	goto b
e:
	i = d(-3.141592653589793)
	if base.F64_lt(a, i) == 0 {
		goto b
	}
	b = i
	goto a
}
func Fn30216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, d, c, l, e, g, h, n i
	var o, q, r, s, t, w, x, y j
	k = m.G0
	b = k - 16
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	f = 8
	d = b + f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = q
	c = Fn30217(m, l0, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = l1 + -16
	if c != e {
		goto c
	}
	r = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	s = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
a:
	m.G0 = b + 16
	return
c:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	g = l1 + -8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = w
	x = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(e))) = x
	y = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(g))) = y
	h = c + 16
	Fn30218(m, l0, h, l2, (h-l0)>>4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
}
func Fn30565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn33081(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn34436(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn32841(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn32841(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn33140(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn33271(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn32841(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn32841(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn33896(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn33909(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn32841(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn32841(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn32823(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn33224(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn32841(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn32841(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn31048(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn32452(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn30804(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn30804(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn31109(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn31247(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn30804(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn30804(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn31946(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn31959(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn30804(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn30804(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, g, e i
	var t j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn30786(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn31197(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = m.G0
		g = 16
		e = s - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn30804(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return 1
	}
a:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn30804(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn30708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, h, z, n, A, b, l, c, B, C, E, F, G, j, H, k i
	var o, J, e, K, L, q, r, N, f, O, P, s, t, Q, g, R i
	var S, w, x i
	var T, U, V, W, X, Y d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = y
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == z {
		x = -1
		goto b
	}
	n = Fn30694(m, l0, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if -1 < n {
		goto e
	}
	h = h + 20
	goto d
b:
	return x
e:
	b = h
	l = base.B2i32(n == 0)
a:
	c = b + 20
	B = *I(p.Add(a, v(u(l1))+8))
	if c == B {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if u(F) < 2 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	k = H + -24
	o = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	T = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(e))) = U
	K = Fn29370(m, e+8, e)
	a = m.M
	if K == o {
		q = o
		goto g
	}
	L = Fn29440(m, j, k)
	a = m.M
	q = L
g:
	m.G0 = e + 16
	if q != 0 {
		b = c
		goto a
	}
	r = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = V
	W = *D(p.Add(a, v(u(j))+8))
	*D(p.Add(a, u(f))) = W
	O = Fn29370(m, f+8, f)
	a = m.M
	if O == r {
		s = r
		goto h
	}
	P = Fn29440(m, l0, j)
	a = m.M
	s = P
h:
	m.G0 = f + 16
	if s != 0 {
		goto i
	}
	t = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	X = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = X
	Y = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(g))) = Y
	R = Fn29370(m, g+8, g)
	a = m.M
	if R == t {
		w = t
		goto j
	}
	S = Fn29440(m, l0, k)
	a = m.M
	w = S
j:
	m.G0 = g + 16
	if w == 0 {
		b = c
		goto a
	}
i:
	b = c
	l = l + 1
	goto a
c:
	return 0
f:
	x = (l ^ -1) & 1
	goto b
}
func Fn31080(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn31460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, e, n, o, q, r, s, t, w, x, c, y, d, z, A, C i
	var D, E, h, f, F, j, k, G, H, J, K, L, N, O, g, P i
	l = m.G0
	e = l - 32
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	q = base.I32_div_s(n-o, i(20))
	r = Fn31470(m, l0, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	x = base.I32_div_s(t-w, i(20))
	c = Fn31471(m, e+12, r, x, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l3
	*I(p.Add(a, v(u(d))+12)) = l4
	z = 0
	*B(p.Add(a, v(u(d))+8)) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(d))) = A
	*I(p.Add(a, v(u(c))+8)) = d + 20
	D = *I(p.Add(a, v(u(c))+4))
	E = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, u(l0)))
	f = E - h
	F = base.I32_div_s(f, i(-20))
	j = D + F*20
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, j, h, f)
b:
	*I(p.Add(a, v(u(c))+4)) = j
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = k
	G = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l0))) = G
	*I(p.Add(a, v(u(c))+4)) = k
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+4)) = J
	*I(p.Add(a, v(u(c))+8)) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(c))+12)) = K
	N = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = N
	O = *I(p.Add(a, v(u(l0))+4))
	Fn31476(m, c)
	a = m.M
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, g, P-g)
	a = m.M
c:
	m.G0 = e + 32
	return O
a:
	return 0
}
func Fn31935(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn32409(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn32598(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn32747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, y, j, z, b, h, c, A, B, C, D, E, k, F, l i
	var G, n, e, o, H, J, q, f, r, K, L, s, g, t, N, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = x
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == y {
		w = -1
		goto b
	}
	j = Fn32739(m, l0, d, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if -1 < j {
		goto e
	}
	d = d + 20
	goto d
b:
	return w
e:
	b = d
	h = base.B2i32(j == 0)
a:
	c = b + 20
	A = *I(p.Add(a, v(u(l1))+8))
	if c == A {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if u(D) < 2 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	l = F + -24
	G = m.G0
	n = 32
	e = G - n
	m.G0 = e
	o = e + 16
	Fn29839(m, k, o)
	a = m.M
	Fn29839(m, l, e)
	a = m.M
	H = Fn29840(m, o, e)
	a = m.M
	m.G0 = e + n
	if H != 0 {
		b = c
		goto a
	}
	J = m.G0
	q = 32
	f = J - q
	m.G0 = f
	r = f + 16
	Fn29839(m, l0, r)
	a = m.M
	Fn29839(m, k, f)
	a = m.M
	K = Fn29840(m, r, f)
	a = m.M
	m.G0 = f + q
	if K != 0 {
		goto g
	}
	L = m.G0
	s = 32
	g = L - s
	m.G0 = g
	t = g + 16
	Fn29839(m, l0, t)
	a = m.M
	Fn29839(m, l, g)
	a = m.M
	N = Fn29840(m, t, g)
	a = m.M
	m.G0 = g + s
	if N == 0 {
		b = c
		goto a
	}
g:
	b = c
	h = h + 1
	goto a
c:
	return 0
f:
	w = (h ^ -1) & 1
	goto b
}
func Fn32871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, c, f, g, k, l, n i
	var d j
	h = m.G0
	b = h - 96
	m.G0 = b
	e = 0
b:
	c = b + e
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	g = e + 48
	if g != 96 {
		e = g
		goto b
	}
	Fn32872(m, l1, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn32873(m, l0, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn32874(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn33113(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn33402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, e, n, o, q, r, s, t, w, x, c, y, d, z, A, C i
	var D, E, h, f, F, j, k, G, H, J, K, L, N, O, g, P i
	l = m.G0
	e = l - 32
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	q = base.I32_div_s(n-o, i(20))
	r = Fn33411(m, l0, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	x = base.I32_div_s(t-w, i(20))
	c = Fn33412(m, e+12, r, x, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l3
	*I(p.Add(a, v(u(d))+12)) = l4
	z = 0
	*B(p.Add(a, v(u(d))+8)) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(d))) = A
	*I(p.Add(a, v(u(c))+8)) = d + 20
	D = *I(p.Add(a, v(u(c))+4))
	E = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, u(l0)))
	f = E - h
	F = base.I32_div_s(f, i(-20))
	j = D + F*20
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, j, h, f)
b:
	*I(p.Add(a, v(u(c))+4)) = j
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = k
	G = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l0))) = G
	*I(p.Add(a, v(u(c))+4)) = k
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+4)) = J
	*I(p.Add(a, v(u(c))+8)) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(c))+12)) = K
	N = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = N
	O = *I(p.Add(a, v(u(l0))+4))
	Fn33417(m, c)
	a = m.M
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, g, P-g)
	a = m.M
c:
	m.G0 = e + 32
	return O
a:
	return 0
}
func Fn33774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, e, j, f, g, h, i, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	j = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(j, d(0)) == 0 {
		goto c
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto d
	}
	f = d(0)
	if base.F64_lt(a, f) != 0 {
		b = f
		goto a
	}
b:
	return
a:
	*D(p.Add(c, u(l0))) = b
	goto b
c:
	if base.F64_le(e, d(0)) == 0 {
		goto e
	}
	h = d(0)
	if base.F64_gt(a, h) != 0 {
		b = h
		goto a
	}
	goto b
d:
	g = d(3.141592653589793)
	if base.F64_gt(a, g) != 0 {
		b = g
		goto a
	}
	goto b
e:
	i = d(-3.141592653589793)
	if base.F64_lt(a, i) == 0 {
		goto b
	}
	b = i
	goto a
}
func Fn33885(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn34397(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn34582(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, j, k, l, B, C, n, o, D, E, q, r, F, G i
	var s, J, K, L, f, d, c, t, e, w, x, N, y, z i
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = j + i(u(k)>>2)&1073741820
	B = *I(p.Add(a, v(u(l0))+8))
	if B != j {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = o + i(u(q)>>2)&1073741820
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto d
	}
	s = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = *I(p.Add(a, v(u(b))+4))
	f = K
	d = J
f:
	c = f
	t = f + -3968
g:
	if c == L {
		goto a
	}
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 2))) = h(e)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	w = 248
	x = c + w
	*I(p.Add(a, v(u(b))+12)) = x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = t + w
	if N != y {
		c = x
		t = y
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = z
	f = z
	d = d + 4
	goto f
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + k&15*248
	goto c
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = G + q&15*248
	goto e
a:
	m.G0 = b + 16
	return
	goto a
}
func Fn35089(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, f, e, d, g, h, k, l, o, q, r i
	var s, t j
	_ = q
	n = m.G0
	c = n - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = f
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+8)) = l0 + 12
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = l1
	d = f
	for {
		if e == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		g = 8
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = s
		h = 16
		t = *J(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = t
		*I(p.Add(a, u(d))) = 10841320
		k = 24
		l = d + k
		*I(p.Add(a, v(u(c))+28)) = l
		e = e + k
		d = l
		continue
		break
	}
	o = 1
	*B(p.Add(a, v(u(c))+20)) = b(o)
	q = Fn30471(m, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	m.G0 = c + 32
	return
}
func Fn35095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, f, e, d, g, h, k, l, o, q, r i
	var s, t j
	_ = q
	n = m.G0
	c = n - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = f
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+8)) = l0 + 12
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = l1
	d = f
	for {
		if e == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		g = 8
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = s
		h = 16
		t = *J(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = t
		*I(p.Add(a, u(d))) = 10841392
		k = 24
		l = d + k
		*I(p.Add(a, v(u(c))+28)) = l
		e = e + k
		d = l
		continue
		break
	}
	o = 1
	*B(p.Add(a, v(u(c))+20)) = b(o)
	q = Fn30524(m, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	m.G0 = c + 32
	return
}
func Fn35231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, x, y, z, A, B, C, E, F, G, H, J, K i
	var L, N, f, g, e, h, c, O, P, j i
	var Q, R, S, T, k, l, n, o, q, r, U, V, W d
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = Q
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = R
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = S
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, u(b))) = T
	f = 0
	g = b + 24
	e = b + 8
	k = *D(p.Add(a, u(b)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	h = 1
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_ge(n, o) == f {
		goto c
	}
	if base.F64_le(l, k) != 0 {
		c = h
		goto b
	}
c:
	q = base.F64_sub(k, o)
	if base.F64_ge(q, d(6.283185307179586)) != 0 {
		c = h
		goto b
	}
	r = base.F64_sub(l, n)
	if base.F64_lt(q, r) != 0 {
		c = 0
		goto b
	}
	U = Fn29993(m, e, g)
	a = m.M
	V = *D(p.Add(a, u(e)))
	W = *D(p.Add(a, u(b)))
	c = base.F64_le(base.F64_add(r, base.F64_add(U, V)), W)
b:
	if c == 0 {
		j = f
		goto d
	}
	O = Fn35236(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
d:
	m.G0 = b + 32
	return j
a:
	return 0
}
func Fn37373(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var l, s, a, t, n, e, w, o, x, q, y, r, f, z, g, A i
	var C, E, h, F, j, G, k i
	var H, I, J, K d
	l = 0
	s = m.G0
	a = s - 48
	m.G0 = a
	H = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 8))) = H
	I = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(c, v(u(a))+32)) = I
	J = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(c, v(u(a))+24)) = J
	K = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(c, v(u(a))+16)) = K
	*B(p.Add(c, v(u(a))+15)) = b(l)
	*B(p.Add(c, v(u(a))+14)) = b(l)
	t = m.G0
	n = 16
	e = t - n
	m.G0 = e
	w = Fn29441(m, a+40, a+32, e+15)
	c = m.M
	m.G0 = e + n
	if w != 0 {
		goto a
	}
	o = a + 15
	x = Fn37377(m, a+40)
	c = m.M
	*B(p.Add(c, base.MemoryEA(m, v(u(o)), 0, 1))) = b(x)
	q = Fn37377(m, a+32)
	c = m.M
	*B(p.Add(c, base.MemoryEA(m, v(u(a+14)), 0, 1))) = b(q)
	y = i(*B(p.Add(c, u(o))))
	if q&y != 0 {
		goto a
	}
	r = 0
	f = 16
	z = m.G0
	g = z - f
	m.G0 = g
	A = Fn29441(m, a+24, a+f, g+15)
	c = m.M
	m.G0 = g + f
	if A == 0 {
		k = r
		goto b
	}
	C = Fn37376(m, a+24)
	c = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C == 0 {
		k = r
		goto b
	}
a:
	h = 16
	F = m.G0
	j = F - h
	m.G0 = j
	G = Fn29441(m, a+24, a+h, j+15)
	c = m.M
	m.G0 = j + h
	k = G
b:
	m.G0 = a + 48
	return k
c:
	return 0
}
func Fn39357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, x, y, z, A, g, e, h, c, f, B i
	var C, E, F, G, H, J, K, j i
	var L, N, O, k, l, n, P, Q, R, o, S, T d
	q = m.G0
	b = q - 32
	m.G0 = b
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = L
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = N
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = O
	g = b + 24
	e = b + 16
	h = b + 8
	c = 1
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_ge(k, l)^c|(base.F64_le(k, n)^c) != c {
		f = c
		goto b
	}
	if base.F64_ge(base.F64_sub(n, l), d(6.283185307179586)) != 0 {
		f = c
		goto b
	}
	P = Fn29993(m, e, g)
	a = m.M
	Q = *D(p.Add(a, u(e)))
	R = *D(p.Add(a, u(h)))
	f = base.F64_le(base.F64_add(P, Q), R)
b:
	if f == 0 {
		j = 0
		goto c
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	j = base.F64_ge(o, S) & base.F64_le(o, T)
c:
	m.G0 = b + 32
	return j
a:
	return 0
}
func Fn39504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, d, e, f, k, l, n, o, g, q, r, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == j {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if d == 2 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if e != 2 {
		goto e
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 246 < u((k+-58)&255) {
		goto a
	}
	l = 49
	*B(p.Add(a, u(f))) = b(l)
a:
	c = c + 160
	goto b
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 9, 1))))
	return t
e:
	switch d + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch e + -1 {
	case 0, 2:
	default:
		goto a
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 245 < u((q+-58)&255) {
		goto a
	}
	r = 48
	*B(p.Add(a, u(g))) = b(r)
	goto a
}
func Fn40160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, e, j, f, g, h, i, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	j = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(j, d(0)) == 0 {
		goto c
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto d
	}
	f = d(0)
	if base.F64_lt(a, f) != 0 {
		b = f
		goto a
	}
b:
	return
a:
	*D(p.Add(c, u(l0))) = b
	goto b
c:
	if base.F64_le(e, d(0)) == 0 {
		goto e
	}
	h = d(0)
	if base.F64_gt(a, h) != 0 {
		b = h
		goto a
	}
	goto b
d:
	g = d(3.141592653589793)
	if base.F64_gt(a, g) != 0 {
		b = g
		goto a
	}
	goto b
e:
	i = d(-3.141592653589793)
	if base.F64_lt(a, i) == 0 {
		goto b
	}
	b = i
	goto a
}
func Fn40180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, ac, ad, g, ae, af, z, A, C, ag, E, c, h, l, ah, ai i
	var n, o, aj, F, G, ak, q, al, am, H, J, K, an, L, e, j i
	var r, ao, ap, s, t, aq, N, O, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, P, Q, R, aD, S, f, k, w, aE, aF, x, y i
	var aG, T, U, aH, V i
	var aI, aJ, W, aK, aL, X, aM, aN, Y, aO, aP, Z, aa, aQ d
	_, _, _, _, _, _, _, _, _, _, _ = am, as, at, au, av, aw, ax, ay, az, aA, aC
	switch l2 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = ab
b:
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	W = base.F64_sub(aI, aJ)
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	X = base.F64_sub(aK, aL)
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 8))) = base.F64_add(base.F64_mul(W, W), base.F64_mul(X, X))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if ae != 1 {
		goto j
	}
	af = *I(p.Add(a, v(u(l1))+12))
	q = af
k:
	aM = *D(p.Add(a, v(u(l3))+8))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	Y = base.F64_sub(aM, aN)
	aO = *D(p.Add(a, v(u(l3))+16))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	Z = base.F64_sub(aO, aP)
	aa = base.F64_add(base.F64_mul(Y, Y), base.F64_mul(Z, Z))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 200, 8))) = aa
	aQ = *D(p.Add(a, v(u(l3))+88))
	if base.F64_lt(aQ, aa) == 0 {
		goto l
	}
	al = i(*B(p.Add(a, v(u(l1))+16)))
	if al != 1 {
		goto m
	}
	am = *I(p.Add(a, v(u(l1))+12))
n:
	switch l2 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
a:
	V = 4
	*I(p.Add(a, v(u(l3))+152)) = V
	*I(p.Add(a, v(u(l3))+40)) = V
	return
i:
	ad = Fn40181(m, l0)
	a = m.M
	g = ad
	goto b
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = ac
	goto b
j:
	z = *I(p.Add(a, v(u(l1))+8))
	A = z + 24
	C = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if A != ag {
		goto q
	}
	E = 0
r:
	c = A
	h = C
	l = E
c:
	switch l {
	case 0:
		goto s
	default:
	}
	ai = Fn29296(m, z, c)
	a = m.M
	if ai == 0 {
		goto t
	}
	n = c + 24
	o = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if n == aj {
		goto u
	}
	F = n
	G = o
v:
	c = F
	h = G
	l = 1
	goto c
q:
	E = 1
	goto r
u:
	c = n
	h = o
	l = 0
	goto c
t:
	ak = 1
	*B(p.Add(a, v(u(l1))+16)) = b(ak)
	*I(p.Add(a, v(u(l1))+12)) = c
	q = c
	goto k
s:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = ah + 24
	G = h
	goto v
l:
	switch l2 + -1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
d:
	switch l2 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
e:
	aB = i(*B(p.Add(a, v(u(l1))+16)))
	if aB != 1 {
		goto A
	}
	aC = *I(p.Add(a, v(u(l1))+12))
B:
	goto a
m:
	H = *I(p.Add(a, v(u(l1))+8))
	J = H + 24
	K = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if J != an {
		goto C
	}
	L = 0
D:
	e = J
	j = K
	r = L
f:
	switch r {
	case 0:
		goto E
	default:
	}
	ap = Fn29296(m, H, e)
	a = m.M
	if ap == 0 {
		goto F
	}
	s = e + 24
	t = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if s == aq {
		goto G
	}
	N = s
	O = t
H:
	e = N
	j = O
	r = 1
	goto f
C:
	L = 1
	goto D
G:
	e = s
	j = t
	r = 0
	goto f
F:
	ar = 1
	*B(p.Add(a, v(u(l1))+16)) = b(ar)
	*I(p.Add(a, v(u(l1))+12)) = e
	goto n
E:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	N = ao + 24
	O = j
	goto H
p:
	au = Fn40181(m, l0)
	a = m.M
	goto a
o:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	goto a
x:
	ax = Fn40181(m, l0)
	a = m.M
	goto d
w:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	goto d
z:
	aA = Fn40181(m, l0)
	a = m.M
	goto e
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	goto e
A:
	P = *I(p.Add(a, v(u(l1))+8))
	Q = P + 24
	R = *I(p.Add(a, u(l1)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if Q != aD {
		goto I
	}
	S = 0
J:
	f = Q
	k = R
	w = S
g:
	switch w {
	case 0:
		goto K
	default:
	}
	aF = Fn29296(m, P, f)
	a = m.M
	if aF == 0 {
		goto L
	}
	x = f + 24
	y = *I(p.Add(a, u(l1)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if x == aG {
		goto M
	}
	T = x
	U = y
N:
	f = T
	k = U
	w = 1
	goto g
I:
	S = 1
	goto J
M:
	f = x
	k = y
	w = 0
	goto g
L:
	aH = 1
	*B(p.Add(a, v(u(l1))+16)) = b(aH)
	*I(p.Add(a, v(u(l1))+12)) = f
	goto B
K:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	T = aE + 24
	U = k
	goto N
}
func Fn40278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, f, t, w, S, T, g, l, x, e, n, U, c, h, V, W i
	var y, X, Y, Z, q, z, A, o, C, aa, r, ab, ac, ad, ae, af i
	var E, k, ag, F, ah, G, ai, H, K, aj, L, N, s, O i
	var ak, al, P j
	var Q, am, an d
	R = m.G0
	f = R - 48
	m.G0 = f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *I(p.Add(a, v(u(l1))+4))
	S = base.I32_div_s(t-w, i(24))
	if u(S) < 4 {
		O = -1
		goto f
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = al
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 1))) = b(T)
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = P
	g = t + -48
g:
	l = g + 24
	if l == w {
		goto h
	}
	x = f + 8
	e = f + 24
	n = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn30300(m, c+4, l0, l, g, e, c+15, c+14, c+13)
	a = m.M
	h = *I(p.Add(a, v(u(c))+4))
	if h == n {
		goto a
	}
	V = i(*B(p.Add(a, v(u(c))+8)))
	if V != 0 {
		goto i
	}
	switch h + 1 {
	case 0, 2:
		goto j
	default:
	}
	Y = i(*B(p.Add(a, v(u(c))+13)))
	if Y != 0 {
		goto k
	}
	Z = Fn30039(m, x, l, g, l0)
	a = m.M
	o = Z
b:
	if o != 0 {
		goto l
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = C
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(aa)
	E = C
m:
	m.G0 = c + 16
	if E&1 != 0 {
		g = g + -24
		goto g
	}
h:
	k = f + 24
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ag != 0 {
		N = 0
		goto c
	}
	F = *I(p.Add(a, v(u(k))+8))
	if F == 0 {
		goto d
	}
	ah = *I(p.Add(a, v(u(k))+12))
	if ah == 0 {
		goto d
	}
	G = *I(p.Add(a, u(k)))
	if F < 1 {
		goto n
	}
	ai = *I(p.Add(a, v(u(k))+4))
	if G == 0-ai {
		goto o
	}
	H = 1
p:
	s = H
e:
	O = s
f:
	m.G0 = f + 48
	return O
a:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	E = af ^ 1
	goto m
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = ad - h
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ae - h
	goto a
j:
	W = i(*B(p.Add(a, v(u(c))+15)))
	if W != 0 {
		goto q
	}
	y = g
r:
	X = Fn30301(m, x, l0, y, c+4)
	a = m.M
	o = X
	goto b
q:
	y = l
	goto r
k:
	q = 0
	z = base.B2i32(q < h) - base.B2i32(h < q)
	Q = d(3.141592653589793)
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(Q, am), an), Q) != 0 {
		goto s
	}
	A = z
t:
	o = A
	goto b
s:
	A = q - z
	goto t
l:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto u
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = ab + r
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = ac + r
	goto a
c:
	s = N
	goto e
d:
	aj = *I(p.Add(a, u(k)))
	if aj != 0 {
		goto v
	}
	L = -1
w:
	N = L
	goto c
n:
	if G != 0 {
		goto x
	}
	K = -1
y:
	s = K
	goto e
o:
	H = -1
	goto p
x:
	K = 1
	goto y
v:
	L = 1
	goto w
}
func Fn40510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, B, n, c, C, o, e, g, b, q, E, r, f, s, h, j i
	var F, G, H, K, t, w, L, N, O, P, x, y, Q, R, S, T d
	var z, A, k, U d
	l = l2 + 24
	if l != l3 {
		goto b
	}
	B = m.G0
	n = 16
	c = B - n
	m.G0 = c
	Fn37549(m, c, l1, l2, l2)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	m.G0 = c + n
	t = base.F64_sub(H, K)
	w = base.F64_sub(F, G)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(t, t), base.F64_add(base.F64_mul(w, w), d(0)))
	h = l2
	j = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = j
	*I(p.Add(a, u(l0))) = h
	return
b:
	C = m.G0
	o = 16
	e = C - o
	m.G0 = e
	Fn37549(m, e, l1, l2, l)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	m.G0 = e + o
	x = base.F64_sub(O, P)
	y = base.F64_sub(L, N)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(x, x), base.F64_add(base.F64_mul(y, y), d(0)))
	g = l2
	b = l2 + 48
c:
	if b == l3 {
		goto d
	}
	q = b + -24
	E = m.G0
	r = 16
	f = E - r
	m.G0 = f
	Fn37549(m, f, l1, q, b)
	a = m.M
	Q = *D(p.Add(a, v(u(l1))+8))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	S = *D(p.Add(a, v(u(l1))+16))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	m.G0 = f + r
	z = base.F64_sub(S, T)
	A = base.F64_sub(Q, R)
	k = base.F64_add(base.F64_mul(z, z), base.F64_add(base.F64_mul(A, A), d(0)))
	if base.F64_eq(k, d(0)) != 0 {
		goto e
	}
	U = *D(p.Add(a, u(l5)))
	if base.F64_lt(k, U) == 0 {
		s = g
		goto f
	}
	*D(p.Add(a, u(l5))) = k
	s = q
f:
	g = s
	b = b + 24
	goto c
e:
	*J(p.Add(a, u(l5))) = 0
	h = b + -24
	j = b
	goto a
d:
	h = g
	j = g + 24
	goto a
}
func Fn40763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, t, o, b, w, q, c, g, f, j, x, r, e, s, k, l i
	var y, z, A, B, C, E, F, G, H, K, L, N, O, P, Q, R d
	var S, T, U, V, n, W d
	h = l2 + 24
	if h != l3 {
		goto b
	}
	t = m.G0
	o = 80
	b = t - o
	m.G0 = b
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = z
	A = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+32)) = A
	B = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(b))+24)) = B
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = E
	Fn40731(m, b+56, b+48, b+40, b+32, b+24, b+16, b+8, l4)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	m.G0 = b + o
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = F
	k = l2
	l = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*I(p.Add(a, u(l0))) = k
	return
b:
	w = m.G0
	q = 80
	c = w - q
	m.G0 = c
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+40)) = H
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, v(u(c))+24)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = N
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = O
	Fn40731(m, c+56, c+48, c+40, c+32, c+24, c+16, c+8, l4)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	m.G0 = c + q
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = P
	g = l2
	f = l2 + 48
c:
	if f == l3 {
		goto d
	}
	j = f + -24
	x = m.G0
	r = 80
	e = x - r
	m.G0 = e
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	*D(p.Add(a, v(u(e))+40)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, v(u(e))+32)) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = T
	U = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(e))+16)) = U
	V = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(e))+8)) = V
	Fn40731(m, e+56, e+48, e+40, e+32, e+24, e+16, e+8, l4)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	m.G0 = e + r
	if base.F64_eq(n, d(0)) != 0 {
		goto e
	}
	W = *D(p.Add(a, u(l5)))
	if base.F64_lt(n, W) == 0 {
		s = g
		goto f
	}
	*D(p.Add(a, u(l5))) = n
	s = j
f:
	g = s
	f = f + 24
	goto c
e:
	*J(p.Add(a, u(l5))) = 0
	k = f + -24
	l = f
	goto a
d:
	k = g
	l = g + 24
	goto a
}
func Fn40825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, G, b, H, o, f, q, I, K, r, g, s, L, N, t, h i
	var w, O, x, y, z, A, B, P, C, e, n, Q, c, E, R, S i
	var T, F, j, k i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah d
	l = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	H = m.G0
	o = 32
	f = H - o
	m.G0 = f
	q = f + 16
	Fn29877(m, l3, q)
	a = m.M
	Fn29839(m, l1, f)
	a = m.M
	I = Fn29840(m, q, f)
	a = m.M
	m.G0 = f + o
	if I != 0 {
		k = l
	} else {
		K = m.G0
		r = 32
		g = K - r
		m.G0 = g
		s = g + 16
		Fn29877(m, l3, s)
		a = m.M
		Fn29839(m, l2, g)
		a = m.M
		L = Fn29840(m, s, g)
		a = m.M
		m.G0 = g + r
		if L != 0 {
			k = l
		} else {
			N = m.G0
			t = 32
			h = N - t
			m.G0 = h
			w = h + 16
			Fn29839(m, l1, w)
			a = m.M
			Fn29839(m, l2, h)
			a = m.M
			O = Fn29840(m, w, h)
			a = m.M
			m.G0 = h + t
			if O != 0 {
				k = l
			} else {
				U = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = U
				V = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				*D(p.Add(a, v(u(b))+24)) = V
				W = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
				*D(p.Add(a, v(u(b))+16)) = W
				X = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
				*D(p.Add(a, v(u(b))+8)) = X
				x = 40
				y = 32
				z = 24
				A = 16
				B = 8
				Fn30096(m, b+x, b+y, b+z, b+A, b+B, l0)
				a = m.M
				Y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
				*D(p.Add(a, u(b))) = Y
				P = m.G0
				C = 80
				e = P - C
				m.G0 = e
				Z = *D(p.Add(a, v(u(l1))+8))
				*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = Z
				aa = *D(p.Add(a, v(u(l1))+16))
				*D(p.Add(a, v(u(e))+24)) = aa
				ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
				*D(p.Add(a, v(u(e))+16)) = ab
				ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
				*D(p.Add(a, v(u(e))+8)) = ac
				Fn30096(m, e+x, e+y, e+z, e+A, e+B, l0)
				a = m.M
				ad = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
				m.G0 = e + C
				*D(p.Add(a, v(u(b))+40)) = ad
				n = 0
				Q = m.G0
				c = Q - 32
				m.G0 = c
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
				*J(p.Add(a, v(u(c))+16)) = 4614256656552045848
				ae = *D(p.Add(a, u(b)))
				af = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
				*D(p.Add(a, v(u(c))+8)) = base.F64_sub(ae, af)
				E = c + 8
				Fn30061(m, E)
				a = m.M
				R = Fn29370(m, E, c+24)
				a = m.M
				if R != 0 {
					j = n
				} else {
					S = Fn29370(m, c+8, c+16)
					a = m.M
					if S != 0 {
						j = n
					} else {
						ag = *D(p.Add(a, v(u(c))+16))
						*D(p.Add(a, u(c))) = base.F64_neg(ag)
						T = Fn29370(m, c+8, c)
						a = m.M
						if T != 0 {
							j = n
						} else {
							ah = *D(p.Add(a, v(u(c))+8))
							if base.F64_gt(ah, d(0)) != 0 {
								F = -1
							} else {
								F = 1
							}
							j = F
						}
					}
				}
				m.G0 = c + 32
				k = j
			}
		}
	}
	m.G0 = b + 80
	return k
}
func Fn40957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, J, K, g, L, c, N, l, n, h, o, O, P, Q, R, S i
	var q, T, e, U, r, s, j, t, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, f, ak, w, x, k, y, al, am, an i
	var ao, ap, z i
	var aq, ar, A, as, at, C, au, av, aw, ax, ay, az, E, aA, aB, F d
	var G, aC, aD, aE, aF, aG, aH, aI, aJ, aK d
	_, _, _, _, _, _, _, _, _, _, _ = Z, aa, ab, ac, ad, ae, af, ag, ah, ai, ap
	switch l2 {
	default:
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		g = H
	case 1:
		J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = J
	case 2:
		K = Fn40855(m, l0)
		a = m.M
		g = K
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	A = base.F64_sub(aq, ar)
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	C = base.F64_sub(as, at)
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 8))) = base.F64_add(base.F64_mul(A, A), base.F64_mul(C, C))
	L = m.G0
	c = L - 32
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if N != 0 {
	} else {
		l = *I(p.Add(a, v(u(l1))+12))
		au = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = au
		av = *D(p.Add(a, v(u(l))+8))
		*D(p.Add(a, v(u(c))+16)) = av
		n = l1 + 16
		h = 0
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			aw = *D(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 8)))
			*D(p.Add(a, v(u(c))+8)) = aw
			ax = *D(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 8)))
			*D(p.Add(a, u(c))) = ax
			O = Fn30112(m, c+16, c)
			a = m.M
			if O == 0 {
				break
			}
			P = *I(p.Add(a, u(l1)))
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
			if u(Q) <= u(h) {
				break
			}
			Fn30232(m, n)
			a = m.M
			h = h + 1
			continue
			break
		}
		R = 1
		*B(p.Add(a, v(u(l1))+32)) = b(R)
	}
	S = *I(p.Add(a, v(u(l1))+16))
	m.G0 = c + 32
	q = S + -24
	ay = *D(p.Add(a, u(l3)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	E = base.F64_sub(ay, az)
	aA = *D(p.Add(a, v(u(l3))+8))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	F = base.F64_sub(aA, aB)
	G = base.F64_add(base.F64_mul(E, E), base.F64_mul(F, F))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8))) = G
	aC = *D(p.Add(a, v(u(l3))+80))
	if base.F64_lt(aC, G) == 0 {
		switch l2 + -1 {
		default:
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		case 1:
			ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		case 2:
			af = Fn40855(m, l0)
			a = m.M
		}
		switch l2 {
		default:
			ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		case 1:
			ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		case 2:
			ai = Fn40855(m, l0)
			a = m.M
		}
		aj = m.G0
		f = aj - 32
		m.G0 = f
		ak = i(*B(p.Add(a, v(u(l1))+32)))
		if ak != 0 {
		} else {
			w = *I(p.Add(a, v(u(l1))+12))
			aH = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = aH
			aI = *D(p.Add(a, v(u(w))+8))
			*D(p.Add(a, v(u(f))+16)) = aI
			x = l1 + 16
			k = 0
			for {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
				aJ = *D(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 8)))
				*D(p.Add(a, v(u(f))+8)) = aJ
				aK = *D(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
				*D(p.Add(a, u(f))) = aK
				al = Fn30112(m, f+16, f)
				a = m.M
				if al == 0 {
					break
				}
				am = *I(p.Add(a, u(l1)))
				an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 68, 4)))
				if u(an) <= u(k) {
					break
				}
				Fn30232(m, x)
				a = m.M
				k = k + 1
				continue
				break
			}
			ao = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ao)
		}
		ap = *I(p.Add(a, v(u(l1))+16))
		m.G0 = f + 32
	} else {
		T = m.G0
		e = T - 32
		m.G0 = e
		U = i(*B(p.Add(a, v(u(l1))+32)))
		if U != 0 {
		} else {
			r = *I(p.Add(a, v(u(l1))+12))
			aD = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aD
			aE = *D(p.Add(a, v(u(r))+8))
			*D(p.Add(a, v(u(e))+16)) = aE
			s = l1 + 16
			j = 0
			for {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
				aF = *D(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8)))
				*D(p.Add(a, v(u(e))+8)) = aF
				aG = *D(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8)))
				*D(p.Add(a, u(e))) = aG
				V = Fn30112(m, e+16, e)
				a = m.M
				if V == 0 {
					break
				}
				W = *I(p.Add(a, u(l1)))
				X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 68, 4)))
				if u(X) <= u(j) {
					break
				}
				Fn30232(m, s)
				a = m.M
				j = j + 1
				continue
				break
			}
			Y = 1
			*B(p.Add(a, v(u(l1))+32)) = b(Y)
		}
		Z = *I(p.Add(a, v(u(l1))+16))
		m.G0 = e + 32
		switch l2 {
		default:
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		case 1:
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		case 2:
			ac = Fn40855(m, l0)
			a = m.M
		}
	}
	z = 4
	*I(p.Add(a, v(u(l3))+88)) = z
	*I(p.Add(a, v(u(l3))+32)) = z
	return
}
func Fn42037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, f, H, I, J, K, g, L, b, N, n, o, O, P, Q, R d
	var c, A, S, q, r, T, U, V, W, e, B, s, C, t, E, F d
	var w d
	var X, h, x, Y, Z, k, y, aa, ab, l, z, ac i
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = base.F64_mul(G, d(0.5))
	X = m.G0
	h = X - 16
	m.G0 = h
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(x) {
		if u(x) < 2146435072 {
			Y = Fn11984(m, f, h)
			a = m.M
			I = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			J = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			K = Fn11988(m, I, J, Y&1)
			a = m.M
			g = K
		} else {
			g = base.F64_sub(f, f)
		}
	} else {
		if u(x) < 1044381696 {
			g = f
		} else {
			H = Fn11988(m, f, d(0), 0)
			a = m.M
			g = H
		}
	}
	m.G0 = h + 16
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = base.F64_mul(L, d(0.5))
	Z = m.G0
	k = Z - 16
	m.G0 = k
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		if u(y) < 2146435072 {
			aa = Fn11984(m, b, k)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			o = *D(p.Add(a, u(k)))
			switch aa & 3 {
			default:
				O = Fn11985(m, o, n, 1)
				a = m.M
				c = O
			case 1:
				P = Fn11982(m, o, n)
				a = m.M
				c = P
			case 2:
				Q = Fn11985(m, o, n, 1)
				a = m.M
				c = base.F64_neg(Q)
			case 3:
				R = Fn11982(m, o, n)
				a = m.M
				c = base.F64_neg(R)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(y) < 1045430272 {
			c = b
		} else {
			N = Fn11985(m, b, d(0), 0)
			a = m.M
			c = N
		}
	}
	m.G0 = k + 16
	A = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(g, g)))
	ab = m.G0
	l = ab - 16
	m.G0 = l
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		if u(z) < 2146435072 {
			ac = Fn11984(m, b, l)
			a = m.M
			q = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			r = *D(p.Add(a, u(l)))
			switch ac & 3 {
			default:
				T = Fn11982(m, r, q)
				a = m.M
				e = T
			case 1:
				U = Fn11985(m, r, q, 1)
				a = m.M
				e = base.F64_neg(U)
			case 2:
				V = Fn11982(m, r, q)
				a = m.M
				e = base.F64_neg(V)
			case 3:
				W = Fn11985(m, r, q, 1)
				a = m.M
				e = W
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(z) < 1044816030 {
			e = d(1)
		} else {
			S = Fn11982(m, b, d(0))
			a = m.M
			e = S
		}
	}
	m.G0 = l + 16
	B = base.F64_add(base.F64_mul(A, e), d(1))
	s = base.F64_div(base.F64_mul(c, A), B)
	C = d(1.3333333333333333)
	t = base.F64_div(g, B)
	E = base.F64_mul(t, t)
	F = base.F64_mul(s, s)
	w = d(3)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(s, C), base.F64_add(base.F64_mul(E, d(-3)), base.F64_add(F, w)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(base.F64_mul(t, C), base.F64_sub(base.F64_add(base.F64_mul(F, w), w), E))
	return
}
func Fn43513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, d, e, f, k, l, n, o, g, q, r, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == j {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if d == 2 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if e != 2 {
		goto e
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 246 < u((k+-58)&255) {
		goto a
	}
	l = 49
	*B(p.Add(a, u(f))) = b(l)
a:
	c = c + 160
	goto b
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 9, 1))))
	return t
e:
	switch d + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch e + -1 {
	case 0, 2:
	default:
		goto a
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 245 < u((q+-58)&255) {
		goto a
	}
	r = 48
	*B(p.Add(a, u(g))) = b(r)
	goto a
}
func Fn43677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, k, l, g, n, h, o, q, d, r, s, t, w, x i
	var y, j i
	e = l0 + 2472
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2512, 4)))
	c = Fn9478(m, l1)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2516, 4)))
	if u(k) < u(f+c) {
		goto c
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l1, c)
d:
	l = *I(p.Add(a, v(u(l0))+2512))
	g = l + c
	*I(p.Add(a, v(u(l0))+2512)) = g
	d = g
e:
	r = *I(p.Add(a, v(u(l0))+2516))
	if u(r) < u(d+1) {
		goto f
	}
	s = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(s)
	t = *I(p.Add(a, v(u(l0))+2512))
	*I(p.Add(a, v(u(l0))+2512)) = t + 1
	return 0
a:
	return j
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	h = m.T0[n].(func(*base.Module, i, i, i) i)(m, e, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h != 0 {
		j = h
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+2512))
	d = q
	goto e
b:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, 9359890, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = x
	goto a
}
func Fn43865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, k, l, b, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	_, _ = g, o
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if e != 0 {
		goto c
	}
	f = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 2))) = h(f)
	g = Fn7950(m, l0+52, 460365, 25)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 276, 4)))
	b = Fn9646(m, c+4, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn43866(m, l0, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto b
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
	goto b
a:
	return
d:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn44249(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, h, j, k, l, f, n, g, o, q, c, r, s, t, w i
	var x, y, z, A, C i
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = 11002204
	*I(p.Add(a, u(l0))) = 11002136
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1372, 4)))
	*I(p.Add(a, v(u(l0))+1372)) = e
	if d == e {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = i(*B(p.Add(a, v(u(l0))+344)))
	if l != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(l0))+340)) = f
	*B(p.Add(a, v(u(l0))+344)) = b(f)
	n = *I(p.Add(a, v(u(l0))+328))
	Fn9058(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+328)) = 0
c:
	*I(p.Add(a, v(u(l0))+192)) = 11011844
	g = *I(p.Add(a, v(u(l0))+196))
	if g == 0 {
		goto d
	}
	o = i(*B(p.Add(a, v(u(l0))+200)))
	if o != 1 {
		goto e
	}
	Fn9058(m, g)
	a = m.M
e:
	*I(p.Add(a, v(u(l0))+196)) = 0
d:
	*I(p.Add(a, u(l0))) = 11147656
	q = *I(p.Add(a, v(u(l0))+176))
	Fn9058(m, q)
	a = m.M
	c = 0
	*I(p.Add(a, v(u(l0))+176)) = c
	r = *I(p.Add(a, v(u(l0))+172))
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, v(u(l0))+172)) = c
	s = *I(p.Add(a, v(u(l0))+164))
	Fn9058(m, s)
	a = m.M
	*I(p.Add(a, v(u(l0))+164)) = c
	t = *I(p.Add(a, v(u(l0))+184))
	Fn9058(m, t)
	a = m.M
	*I(p.Add(a, v(u(l0))+184)) = c
	w = i(*S(p.Add(a, v(u(l0))+147)))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+136))
	y = *I(p.Add(a, v(u(l0))+144))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	z = i(*S(p.Add(a, v(u(l0))+123)))
	if -1 < z {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+112))
	C = *I(p.Add(a, v(u(l0))+120))
	Fn9018(m, A, C&2147483647)
	a = m.M
g:
	return l0
b:
	return 0
}
func Fn44294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, d, o, q, k, e, r, f, s, g, t, w, x, h i
	var y, z i
	var A j
	l = m.G0
	c = Fn52676(m, l0+352, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = Fn44198(m, l0, 11002840, l0, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11005804
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = 11005784
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 434, 1))))
	if w != 1 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	*I(p.Add(a, v(u(d))+408)) = x
d:
	*I(p.Add(a, u(c))) = 11002828
	*I(p.Add(a, u(d))) = 11002684
	*I(p.Add(a, v(u(d))+344)) = 11002808
	h = *I(p.Add(a, v(u(d))+40))
	if h == 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	if y != 1 {
		goto b
	}
	z = *I(p.Add(a, v(u(d))+204))
	*B(p.Add(a, v(u(h))+42)) = b(base.B2i32(z != 0))
b:
	return d
a:
	return 0
c:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147672
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	if k == 0 {
		goto e
	}
	Fn9058(m, k)
	a = m.M
	*I(p.Add(a, v(u(c))+164)) = 0
e:
	e = *I(p.Add(a, v(u(c))+144))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+148)) = e
	r = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, e, r-e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(c))+132))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+136)) = f
	s = *I(p.Add(a, v(u(c))+140))
	Fn9018(m, f, s-f)
	a = m.M
g:
	g = *I(p.Add(a, v(u(c))+120))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+124)) = g
	t = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, g, t-g)
	a = m.M
h:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn44298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, f, l, n, o, g, q, r, s, t, w, x, y, z, d i
	var A, B, C, h, D, b, j, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 4)))
	if f == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	n = *I(p.Add(a, v(u(c))+56))
	base.MemoryCopy(m, l, n, f)
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	*I(p.Add(a, v(u(l0))+280)) = o
	g = Fn44204(m, l0, l1, l0+204, 1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+64))
	s = *I(p.Add(a, v(u(l0))+136))
	t = Fn23998(m, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = 3819
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+136))
	y = *I(p.Add(a, v(u(l0))+64))
	Fn28164(m, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+136))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	C = *I(p.Add(a, v(u(d))+56))
	h = Fn14821(m, A, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = b + 260
	*I(p.Add(a, v(u(b))+340)) = b + 244
	if h == 169 {
		goto d
	}
	j = h
e:
	e = j
b:
	return e
a:
	return 0
d:
	j = 0
	goto e
}
func Fn44306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, j, k, l, n, e, o, q, r, s i
	_ = r
	f = m.G0
	b = f - 288
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 11002864, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if g == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	*I(p.Add(a, v(u(b))+16)) = c
	h = Fn9423(m, b+32, 256, 1422380, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = h
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l1, b+32, e, 15060140)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 288
	return 0
b:
	k = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	*I(p.Add(a, v(u(b))+4)) = d
	*I(p.Add(a, u(b))) = c
	l = Fn9423(m, b+32, 256, 197272, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto c
	}
a:
	return 0
}
func Fn44770(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, x, y, z, A, c, h, C, e, d i
	var D, j, f, k, g, E, F i
	_, _ = o, F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	o = Fn9559(m, n+4, 0)
	a = m.M
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 1))))
	if q != 0 {
		c = 0
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 481, 1))))
	if r&255 != 0 {
		c = 0
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 482, 1))))
	if s&255 != 0 {
		c = 0
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 483, 1))))
	if t&255 != 0 {
		c = 0
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 1))))
	if w&255 != 0 {
		c = 0
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 485, 1))))
	if x&255 != 0 {
		c = 0
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4)))
	if y != l0+492 {
		c = 0
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	if z != l0+504 {
		c = 0
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	c = base.B2i32(A == l0+516)
a:
	h = *I(p.Add(a, v(u(l0))+180))
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(C)
	e = h + 4
c:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = 0
	f = d & 2147483647
	if f == 1 {
		goto d
	}
	k = d + -1
e:
	if f == 2147483647 {
		goto f
	}
	g = k
g:
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(g)))
	if d != E {
		goto c
	}
	if g != 0 {
		goto b
	}
	if D != 0 {
		goto h
	}
	if -1 < d {
		goto b
	}
h:
	F = Fn9368(m, e, f)
	a = m.M
b:
	return c
d:
	k = j
	goto e
f:
	g = j
	goto g
}
func Fn44814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, c, k, l, h, n, o, q, r, s, j, t, w, x, y i
	var z, A, C, e, D, f, E, F i
	_, _, _, _, _, _ = k, o, r, w, y, A
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	g = l0 + 516
	if d == g {
		goto b
	}
	if d != 0 {
		goto c
	}
	f = -1
d:
	*I(p.Add(a, v(u(l1))+4)) = f
	E = *I(p.Add(a, u(l1)))
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+f)), 0, 1))) = b(F)
b:
	return
c:
	c = d
e:
	k = Fn9813(m, l1, 40)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = Fn9478(m, h)
	a = m.M
	o = Fn28764(m, l1, h, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9813(m, l1, 44)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	t = Fn9478(m, j)
	a = m.M
	w = Fn28764(m, l1, j, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9813(m, l1, 41)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9813(m, l1, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+4))
	if e == g {
		goto f
	}
	if e != 0 {
		c = e
		goto e
	}
f:
	D = *I(p.Add(a, v(u(l1))+4))
	f = D + -1
	goto d
a:
	return
}
func Fn45116(m *base.Module) {
	a := m.M
	var g, b, h, j, l, c, n, o, q, d, r, s, t, e, w, x i
	var y, f, z, A i
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	if b == g {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 1))))
	if h != 1 {
		goto b
	}
	Fn45112(m, b, 1)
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
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 1))))
	if n != 1 {
		goto c
	}
	Fn45112(m, c, 1)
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
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 1))))
	if r != 1 {
		goto d
	}
	Fn45112(m, d, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 0
	e = *I(p.Add(a, k[25]))
	if e == t {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 1))))
	if w != 1 {
		goto e
	}
	Fn45112(m, e, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	y = 0
	f = *I(p.Add(a, k[26]))
	if f == y {
		goto f
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 1))))
	if z != 1 {
		goto f
	}
	Fn45112(m, f, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	return
a:
	return
}
func Fn45207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, k, f, l, g, n, o, c, q, e, r, s i
	var t, d j
	h = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = l1
	f = Fn9012(m, 64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = Fn44939(m, f, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	c = Fn9012(m, 96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*I(p.Add(a, v(u(c))+28)) = e
	*I(p.Add(a, u(c))) = e
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = d
	*J(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(l0))+8)) = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+36)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 1))) = b(e)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1864, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
b:
	return
c:
	o = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, f, 64)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn45295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x i
	var y, z, A j
	d = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	b = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
b:
	c = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < 0 {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = n
	return l0
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
d:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto d
}
func Fn45406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, d, h, k, e, l, n, o, q, r, s, t, w, x i
	var f i
	var y, z j
	b = m.G0
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
e:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11016552
	f = d
	goto b
c:
	e = Fn9012(m, 84)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = Fn45451(m, e, n, o, q, r, s, l0+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	f = t
	goto b
d:
	c = Fn9012(m, 48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn45448(m, c, 33, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto f
	}
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 48)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
	x = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 84)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn45559(m *base.Module, l0 int32) {
	var j u
	a := m.M
	var k, b, c, l, g, n, o, q, r, d, s, t, w, e, f, x i
	var y, h, z i
	_, _, _, _ = o, t, y, z
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 287
	*I(p.Add(a, v(u(b))+8)) = 513077
	c = l0 + 3268
	*I(p.Add(a, v(u(b))+4)) = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l&15 != 0 {
		goto b
	}
	g = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if n == g {
		goto c
	}
b:
	o = Fn9547(m, c, 0)
	a = m.M
c:
	q = base.AtomicLoad32_8u(m, l0, i(3348))
	if q != 1 {
		goto a
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(3348), r)
	d = l0 + 3296
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		goto d
	}
	t = Fn9521(m, d, -1)
	a = m.M
a:
	h = *I(p.Add(a, v(u(b))+4))
	if h == 0 {
		goto e
	}
	z = Fn9550(m, h)
	a = m.M
e:
	m.G0 = b + 16
	return
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w == 0 {
		goto f
	}
	e = l0 + 3304
g:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != x {
		goto g
	}
	y = Fn9368(m, e, 2147483647)
	a = m.M
f:
	goto a
}
func Fn45731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, h, f, s, c, t, b, w, d, k, e, l, x, n, o i
	var y, g i
	var z j
	_ = w
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	if -1 < r {
		goto b
	}
	h = q
c:
	if u(l1) <= u(h) {
		g = 0
		goto a
	}
	f = Fn52206(m, l1<<3, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if f == 0 {
		g = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+4))
	w = base.B2i32(b < c)
	if b < c {
		goto e
	}
	d = b
f:
	if d == 0 {
		goto g
	}
	k = l0 + 8
	e = c
	l = d
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b < c {
		goto i
	}
	n = k
j:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(n+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 8))) = z
	o = l + -1
	if o != 0 {
		e = e + 8
		l = o
		goto h
	}
g:
	if -1 < b {
		goto k
	}
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, y)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	g = 0
a:
	return g
b:
	h = 1
	goto c
d:
	return 0
e:
	d = t
	goto f
i:
	n = x
	goto j
}
func Fn46341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, j, f, k, l, n, o, q, r, g, s, t, h, w, b i
	var c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch e {
	case 0:
		goto d
	case 1:
		b = 3
		goto a
	case 2:
		goto e
	case 3:
		goto f
	case 4, 5, 16:
		goto g
	case 6, 7, 10, 11, 12, 13, 14, 15:
		c = d
		goto c
	case 8:
		goto h
	case 9:
		goto i
	default:
	}
	if e != 246 {
		c = d
		goto c
	}
	g = Fn16373(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))))
	b = g - base.B2i32(t != h) - base.B2i32(g != h)&(w^1)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	c = 0
c:
	return c
d:
	n = Fn16373(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))))
	r = *I(p.Add(a, v(u(l0))+32))
	b = n - (q ^ 1) - base.B2i32(r != 0)
	goto a
g:
	k = Fn16373(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = k
	goto a
h:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))))
	if j != 0 {
		goto j
	}
	f = 19
k:
	b = f
	goto a
f:
	b = 10
	goto a
i:
	b = 7
	goto a
e:
	b = 5
	goto a
j:
	f = 20
	goto k
b:
	return 0
}
func Fn46594(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, k, b, l, d, n, o, q, r, s, e, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_ = g
	f = m.G0
	c = f - 16
	m.G0 = c
	g = Fn46585(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	b = Fn11138(m, c+4, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = Fn48400(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = Fn48400(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-60)), 0, 4)))
	Fn46595(m, 18385296, b, r, 0, e+x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, u(b)))
	Fn9058(m, D)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	return
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto d
	}
	B = *I(p.Add(a, u(b)))
	Fn9058(m, B)
	a = m.M
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
}
func Fn47170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g, h, k, l, n, o i
	var q j
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = c
	d = b + 24
	Fn47171(m, b, l0, d, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027292
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, v(u(b))+8)) = q
	Fn47172(m, b+24, l0+32, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if k != 0 {
		goto d
	}
	Fn47173(m, l0+64, l1+40, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	if n != 0 {
		goto e
	}
	Fn47174(m, l0+96, l1+88, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
a:
	return
}
func Fn47494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47491(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, A, b, c, x, k, Y, l, Z, B, aa, n, ab, C, ac, e i
	var ad, f, D, E, F, o, G, H, K, y, d, L, q, ae, r, af i
	var N, ag, s, ah, O, ai, g, aj, h, P, Q, R, t, T, z i
	var U, V, W, X j
	_, _, _, _ = Z, ab, af, ah
	w = l0 + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A == 0 {
		goto a
	}
	b = l1 + 12
	c = A
	x = w
f:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if v(V) <= v(U) {
		goto g
	}
	y = c + 4
	d = x
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if L != 0 {
		c = L
		x = d
		goto f
	}
	if d == w {
		goto a
	}
	W = *J(p.Add(a, v(u(l1))+32))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	if v(W) < v(X) {
		goto a
	}
	if v(X) < v(W) {
		z = d
		goto c
	}
	q = d + 28
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	af = base.B2i32(r < 0)
	if r < 0 {
		goto h
	}
	N = b
i:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	ah = base.B2i32(s < 0)
	if s < 0 {
		goto j
	}
	O = q
k:
	ai = *I(p.Add(a, v(u(q))+4))
	if s < 0 {
		goto l
	}
	g = s
m:
	aj = *I(p.Add(a, v(u(b))+4))
	if r < 0 {
		goto n
	}
	h = r
o:
	if u(g) < u(h) {
		goto p
	}
	P = h
q:
	Q = Fn9463(m, N, O, P)
	a = m.M
	if Q != 0 {
		t = Q
		goto d
	}
	if h == g {
		t = 0
		goto d
	}
	if u(h) < u(g) {
		goto r
	}
	R = 1
s:
	t = R
d:
	T = 0
	if -1 < base.I32_extend8_s(base.B2i32(T < t)-base.B2i32(t < T)) {
		z = d
		goto c
	}
a:
	z = w
c:
	return z
g:
	if !(v(U) <= v(V)) {
		y = c
		d = c
		goto b
	}
	k = c + 28
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	Z = base.B2i32(l < 0)
	if l < 0 {
		goto t
	}
	B = k
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	ab = base.B2i32(n < 0)
	if n < 0 {
		goto v
	}
	C = b
w:
	ac = *I(p.Add(a, v(u(b))+4))
	if n < 0 {
		goto x
	}
	e = n
y:
	ad = *I(p.Add(a, v(u(k))+4))
	if l < 0 {
		goto z
	}
	f = l
A:
	if u(e) < u(f) {
		goto B
	}
	D = f
C:
	E = Fn9463(m, B, C, D)
	a = m.M
	if E != 0 {
		o = E
		goto e
	}
	if f == e {
		o = 0
		goto e
	}
	if u(f) < u(e) {
		goto D
	}
	F = 1
E:
	o = F
e:
	G = 0
	H = base.I32_extend8_s(base.B2i32(G < o) - base.B2i32(o < G))
	if H < 0 {
		goto F
	}
	K = c
G:
	y = c + i(u(H)>>29)&4
	d = K
	goto b
t:
	B = Y
	goto u
v:
	C = aa
	goto w
x:
	e = ac
	goto y
z:
	f = ad
	goto A
B:
	D = e
	goto C
D:
	F = -1
	goto E
F:
	K = x
	goto G
h:
	N = ae
	goto i
j:
	O = ag
	goto k
l:
	g = ai
	goto m
n:
	h = aj
	goto o
p:
	P = g
	goto q
r:
	R = -1
	goto s
}
func Fn47533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47530(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47557(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47581(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47608(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47635(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47665(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47692(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47716(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, b, d, e, f, n, g, h, j, o, q, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	if u(k) <= u(l) {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(l0))+212))
	b = *I(p.Add(a, v(u(l0))+208))
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
d:
	f = b + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != d {
		goto e
	}
	g = c - b - e + -4
	h = f + 4
	if h == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, f, h, g)
b:
	*I(p.Add(a, v(u(l0))+212)) = f + g
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
	Fn47746(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+236))
	if u(s) < u(r) {
		goto c
	}
a:
	return
e:
	j = e + 4
	if b+j != c {
		e = j
		goto d
	}
	goto f
g:
	return
}
func Fn47929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, e, d, l, n, o, q, r, f, s, t, w, x, g, c i
	var y, h, z, A i
	var C j
	_ = w
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = k + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = e
	*I(p.Add(a, v(u(b))+340)) = e
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if l&1 == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4)))
	m.T0[o].(func(*base.Module, i))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, v(u(b))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, j, i) i)(m, f, C, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+160))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = h
	z = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, z, g, h)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return c
	}
a:
	return 0
}
func Fn48654(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11059424
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11059244
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+40))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, h)
		a = m.M
	}
	j = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < j {
	} else {
		k = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, k)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11059072
	*I(p.Add(a, u(b))) = 11058944
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < l {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, n)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn49951(m *base.Module, l0 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = 0
	*I(p.Add(a, u(l0))) = 11074352
	base.MemoryFill(m, l0+4, i(0), i(36))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = b
	*I(p.Add(a, v(u(l0))+40)) = l0 + 44
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = b
	*I(p.Add(a, v(u(l0))+52)) = l0 + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = b
	*I(p.Add(a, v(u(l0))+64)) = l0 + 68
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = b
	*I(p.Add(a, v(u(l0))+76)) = l0 + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = b
	*I(p.Add(a, v(u(l0))+88)) = l0 + 92
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8))) = b
	*I(p.Add(a, v(u(l0))+100)) = l0 + 104
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = b
	*I(p.Add(a, v(u(l0))+112)) = l0 + 116
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 0
	*I(p.Add(a, v(u(l0))+124)) = l0 + 128
	return l0
}
func Fn51925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, c, l, d, n, e, o, q, r, f, s, t, w, x i
	var g, y, z, A, C, D i
	var E j
	_, _ = n, o
	h = m.G0
	b = Fn11138(m, l0, 545043)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	n = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = d
e:
	if u(c) < u(e) {
		goto f
	}
	o = Fn12956(m, b, 545043, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	return
g:
	c = c + 1
	goto c
a:
	A = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, u(b)))
	Fn9058(m, D)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
f:
	r = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto i
	}
	f = l1
j:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	if s != 96 {
		goto k
	}
	Fn23174(m, b, 96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
k:
	w = *I(p.Add(a, u(l1)))
	x = i(*S(p.Add(a, v(u(l1))+11)))
	if x < 0 {
		goto l
	}
	g = l1
m:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 1))))
	Fn23174(m, b, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
d:
	e = l
	goto e
i:
	f = r
	goto j
l:
	g = w
	goto m
}
func Fn52207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, h, e, j, k, l, n, d, o, b i
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	if l3&64 == 0 {
		goto c
	}
	g = Fn52206(m, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
a:
	m.G0 = c + 16
	return b
c:
	e = Fn9061(m, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	if l3&256 == 0 {
		goto d
	}
	b = l1
	goto a
b:
	return 0
d:
	if l3&128 == 0 {
		goto e
	}
	Fn9058(m, l1)
	a = m.M
e:
	k = m.G1
	l = m.G4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+496)), 0, 4))) = n
	d = 0
	if l3&24 == d {
		b = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l2
	Fn52178(m, 5, 1024, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = d
	goto a
}
func Fn52245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, c, e, f, g, h, j, r, k, l, s, d, n, t, o, w i
	q = Fn9478(m, l0)
	a = m.M
	c = Fn9485(m, l0, 64, q+1)
	a = m.M
	if c != 0 {
		f = c - l0
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
		g = l1 + (f ^ -1)
		*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = g
		h = *I(p.Add(a, u(l3)))
		if u(h) < 97 {
			k = h
			l = g
		} else {
			j = 96
			*I(p.Add(a, u(l3))) = j
			r = *I(p.Add(a, u(l5)))
			k = j
			l = r
		}
		if u(l) < 256 {
			d = k
		} else {
			*I(p.Add(a, u(l5))) = 255
			s = *I(p.Add(a, u(l3)))
			d = s
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, l2, l0, d)
		}
		n = *I(p.Add(a, u(l5)))
		if n == 0 {
		} else {
			base.MemoryCopy(m, l4, c+1, n)
		}
	} else {
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
	}
	t = *I(p.Add(a, u(l3)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 1))) = b(o)
	w = *I(p.Add(a, u(l5)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4+w)), 0, 1))) = b(o)
	return
}
func Fn52341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, V, b, A, W, C, D, h, E, F, j, d, k, l, n, G i
	var X, H, Y, J, K, o, L, N, O, Z, q, P, r, Q, aa, e i
	var R, S, T, s, ab, t, w, f, ac, x, ad, y, ae, af, z, U i
	var ag, ah, ai, aj, ak, al, c i
	_ = ak
	g = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	if l2 == g {
		c = g
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if W != 0 {
		goto f
	}
	w = 0
b:
	if w == 0 {
		c = g
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	x = *I(p.Add(a, v(u(f))+4))
	ad = Fn9478(m, l2)
	a = m.M
	y = ad&-8 + 8
	if u(ac-x) < u(y) {
		goto g
	}
	*I(p.Add(a, v(u(f))+4)) = x + y
	z = x
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	U = 1
	if z == 0 {
		c = U
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn22301(m, ag, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		c = U
		goto a
	}
	aj = *I(p.Add(a, v(u(b))+12))
	ak = Fn9465(m, aj, l2)
	a = m.M
	Fn52342(m, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D != 0 {
		goto i
	}
	T = 0
j:
	s = 0
	if T == s {
		t = s
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if ab == 0 {
		t = s
		goto d
	}
	t = -1
d:
	w = t
	goto b
i:
	h = 0
	E = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	j = D
	d = h
	k = h
k:
	if F&255 != 0 {
		goto l
	}
	N = l1
	O = j
m:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	q = N
	P = Z
n:
	if P&255 != 0 {
		goto o
	}
	r = q
p:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Q == 32 {
		goto q
	}
	if Q == 0 {
		goto r
	}
	e = d
e:
	R = k + 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C+R<<2)), 0, 4)))
	if S != 0 {
		j = S
		d = e
		k = R
		goto k
	}
	T = e
	goto j
l:
	l = l1
	n = j
	G = F
s:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+G&255)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+H)), 0, 1))))
	if X != Y {
		q = l
		P = H
		goto n
	}
	J = 1
	K = n + J
	o = l + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if L != 0 {
		l = o
		n = K
		G = L
		goto s
	}
	N = o
	O = K
	goto m
o:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aa != 0 {
		e = d
		goto e
	}
	e = d + h
	goto e
q:
	r = r + 1
	goto p
r:
	w = k + 1
	goto b
g:
	ae = Fn52150(m, f, y)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		z = ae
		goto h
	}
c:
	return 0
}
func Fn52954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, l, n, o, q, g, r, s, h, j i
	k = m.G0
	b = k - 32
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	c = l1 + 56
	d = l2
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, f, e, 11149296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11149296
	g = 1
	Fn25222(m, l0, g, 1280, 1107637, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 11149296
	Fn52178(m, 1280, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = g
e:
	m.G0 = b + 32
	return j
b:
	j = 0
	goto e
c:
	h = d + -1
	if h != 0 {
		c = c + 112
		d = h
		goto d
	}
	goto b
a:
	return 0
}
func Fn53211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, c, h, j, k, l, n, d, e, o, q i
	f = m.G0
	b = f - 4016
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4000
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = m.T0[g].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	e = 1
e:
	m.G0 = b + 4016
	return e
c:
	Fn58989(m, 206350, 518332, 21447)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 206334, 518332, 21446)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c != b+16 {
		d = c
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(b))+12))
	l = Fn52155(m, j, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	e = 0
	goto e
a:
	return 0
}
func Fn53250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, y, z, A, C, o, D, c, E, F, G, g, H, q, K, h i
	var k, L, r, N, d, s, O, P, t, Q, l, n, R, w, S, e i
	var x, T, V, W, X i
	var Y, Z j
	_ = P
	f = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if y != 0 {
		c = f
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if z != 0 {
		c = f
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if A&1 != 0 {
		c = f
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if C < 8 {
		goto e
	}
	o = 1
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18514364, 4)))
	if u(o) < u(D) {
		c = o
		goto b
	}
e:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	c = base.B2i32(Y == Z)
b:
	if c == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(l1))+12))
	F = Fn57604(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	g = 0
	*B(p.Add(a, v(u(l1))+8)) = b(g)
	*I(p.Add(a, v(u(l1))+12)) = -1
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(18405944), 4))), base.Ui32(i(1))))
	if H == g {
		goto h
	}
	q = *I(p.Add(a, u(l1)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 73, 1))))
	switch K + -1 {
	case 0, 1:
		d = 1
		goto c
	default:
	case 3:
		goto i
	}
	d = 0
c:
	s = d
j:
	if s != 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	P = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, O, i(104), 4))), base.Ui32(i(1))))
k:
	t = *I(p.Add(a, u(l1)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 73, 1))))
	switch Q + -1 {
	case 0, 1:
		e = 1
		goto d
	default:
	case 3:
		goto l
	}
	e = 0
d:
	x = e
m:
	if x == 0 {
		goto n
	}
	Fn53364(m, l0+56, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	return
h:
	Fn58989(m, 1082546, 512239, 3011)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 93291, 512239, 3004)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1470931, 512239, 3000)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	h = 0
	k = *I(p.Add(a, v(u(q))+20))
	if k == h {
		d = h
		goto c
	}
	if u(k+50800016) < 50800000 {
		d = h
		goto c
	}
	L = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if r == L {
		d = 1
		goto c
	}
	N = Fn53277(m, r, k)
	a = m.M
	s = N ^ 1
	goto j
l:
	l = 0
	n = *I(p.Add(a, v(u(t))+20))
	if n == l {
		e = l
		goto d
	}
	if u(n+50800016) < 50800000 {
		e = l
		goto d
	}
	R = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if w == R {
		e = 1
		goto d
	}
	S = Fn53277(m, w, n)
	a = m.M
	x = S ^ 1
	goto m
}
func Fn53449(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, l, n, g, o, h, k, q, r, s i
	var d j
	_, _ = l, q
	c = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = d
	e = l0 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = c
	*J(p.Add(a, v(u(l0))+532)) = d
	f = l0 + 20
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = c
	*I(p.Add(a, u(e))) = f
	l = 12
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	g = 1
	o = n + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(o))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = d
	h = l0 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1084, 4))) = c
	*J(p.Add(a, v(u(l0))+1076)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 4))) = c
	k = l0 + 564
	*I(p.Add(a, v(u(l0))+548)) = k
	*I(p.Add(a, u(h))) = k
	q = 556
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4)))))
	s = r + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4))), u(s))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4))) = c
	*B(p.Add(a, v(u(l0))+1090)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4))) = c
	return l0
}
func Fn53540(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))))
	if b != 1 {
	} else {
		c = i(*S(p.Add(a, v(u(l0))+59)))
		if -1 < c {
		} else {
			d = *I(p.Add(a, v(u(l0))+48))
			e = *I(p.Add(a, v(u(l0))+56))
			Fn9018(m, d, e&2147483647)
			a = m.M
		}
		f = i(*S(p.Add(a, v(u(l0))+47)))
		if -1 < f {
		} else {
			g = *I(p.Add(a, v(u(l0))+36))
			h = *I(p.Add(a, v(u(l0))+44))
			Fn9018(m, g, h&2147483647)
			a = m.M
		}
		j = i(*S(p.Add(a, v(u(l0))+35)))
		if -1 < j {
		} else {
			k = *I(p.Add(a, v(u(l0))+24))
			l = *I(p.Add(a, v(u(l0))+32))
			Fn9018(m, k, l&2147483647)
			a = m.M
		}
		n = i(*S(p.Add(a, v(u(l0))+23)))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l0))+12))
			q = *I(p.Add(a, v(u(l0))+20))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		r = i(*S(p.Add(a, v(u(l0))+11)))
		if -1 < r {
		} else {
			s = *I(p.Add(a, u(l0)))
			t = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, s, t&2147483647)
			a = m.M
		}
	}
	return l0
}
func Fn53590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, d, e, f, b, c, q, g, h, j, l, r, s, t, w i
	var x, y, z, A i
	_ = z
	n = m.G0
	Fn53366(m, l0, 881)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == e {
		l = 0
		goto b
	}
	f = 0
	b = d
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 50799999 < u(c+50800016) {
		g = c
		goto d
	}
	q = base.I32_rem_u_s(-17-c, i(127))
	g = q + 1
d:
	h = f + base.B2i32(g == l1)
	j = b + 8
	if j != e {
		f = h
		b = j
		goto c
	}
	l = h
b:
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(r))
	s = base.AtomicLoad32_8u(m, l0, i(116))
	if s != 1 {
		goto e
	}
	t = 0
	base.AtomicStore32_8(m, l0, i(116), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[28])) = A + 1
e:
	return l
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn53621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn53906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, e, f, o, g, q, h, r, c, b, s, t, w, x, j i
	var y, k, d i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if n&4 != 0 {
		goto c
	}
	e = 10
d:
	f = i(u(l)>>(uint(e)%32)) & 1023
	if l2 != 0 {
		g = 0
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))))
	g = i(u(o&16) >> 4)
e:
	if f == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	h = q + l2*12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = r
	b = 0
g:
	if b != 0 {
		goto h
	}
	s = i(*B(p.Add(a, v(u(l0))+33)))
	if (g^-1)&i(u(s&16)>>4) != 0 {
		goto a
	}
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t != w {
		goto a
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	j = x & 4095
	if j == 0 {
		d = b
		goto b
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 2))))
	if u(y&4095+-1) < u(j) {
		d = b
		goto b
	}
a:
	k = b + 1
	if f != k {
		c = c + 12
		b = k
		goto g
	}
f:
	d = -1
b:
	return d
c:
	e = 20
	goto d
}
func Fn53960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, d, e, o, q, f, r, s, g, k, b, l, t, w i
	var x j
	c = l2
	n = c * 20
	d = n + 28
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	q = (n + 35) & -8
	x = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(o)+base.I64_extend_i32_u(q)) <= v(x) {
		g = e
		k = o
		goto b
	}
	f = Fn59052(m, l3, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	b = 0
d:
	if d == 0 {
		goto e
	}
	base.MemoryFill(m, b, i(0), d)
e:
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(l)
	*H(p.Add(a, v(u(b))+2)) = h(c)
	*H(p.Add(a, u(b))) = h(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l
	*I(p.Add(a, v(u(b))+8)) = b + 28
	*H(p.Add(a, v(u(b))+4)) = h(c)
	Fn53946(m, b, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn57939(m, b, l1, l0, c, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = k + q
	b = g + k
	goto d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	g = f
	k = s
	goto b
a:
	return 0
}
func Fn54334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, j, f, c, g, k, h, d, l, n, o, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	base.MemoryCopy(m, l0, l1, i(160))
	*I(p.Add(a, v(u(l0))+144)) = e
	*I(p.Add(a, v(u(l0))+140)) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if j == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if u(f) <= u(e) {
		h = b
		d = f
		goto c
	}
	Fn9058(m, b)
	a = m.M
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	g = Fn9055(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+144)) = c
	*I(p.Add(a, v(u(l0))+140)) = g
	h = g
	d = c
c:
	if d == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+140))
	base.MemoryCopy(m, h, l, d)
e:
	n = *I(p.Add(a, v(u(l0))+140))
	o = *I(p.Add(a, v(u(l1))+96))
	q = *I(p.Add(a, v(u(l1))+140))
	*I(p.Add(a, v(u(l0))+96)) = n + (o - q)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, v(u(l0))+100)) = r
	return
d:
	return
}
func Fn54386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, r, e, s, t, w, x, f, y, g, h, j, k, z, A i
	var l, n, o, q, C, D i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, v(u(l1))+8))
	r = *I(p.Add(a, u(l1)))
	e = Fn57010(m, l0, d, c, r, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 10 {
		goto c
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u((t-w)&c)), 42, 1))))
	if -1 < x {
		goto d
	}
	f = d + 64
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = c + -5
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	j = h & 208
	if l2 != 0 {
		goto e
	}
	k = j
f:
	z = k | h&15
	*B(p.Add(a, u(g))) = b(z)
	if y == 0 {
		goto b
	}
	Fn57768(m, f, c, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn54387(m, c, l2, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	return e
a:
	return 0
d:
	l = c + -6
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	o = n & 208
	if l2 != 0 {
		goto g
	}
	q = o
h:
	C = q | n&15
	*B(p.Add(a, u(l))) = b(C)
	goto b
e:
	k = j | 32
	goto f
g:
	q = o | 32
	goto h
}
func Fn54441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, d, k, l, e, n, o, q, f, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_, _, _, _, _, _ = k, o, s, x, A, C
	g = m.G0
	b = g - 160
	m.G0 = b
	c = Fn52838(m, b+8, 1, 11852)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	d = c + 4
	k = Fn9639(m, d, 1525603, 22)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = Fn59032(m, d, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9639(m, e, 1511074, 7)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = Fn54261(m, e, l1+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9639(m, f, 1524434, 10)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	x = Fn54262(m, f, w+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = Fn59015(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 160
		return
	}
b:
	return
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn59015(m, c)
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
}
func Fn54465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, b, e, l, c, f, g, h, n, j, o, q, d, r i
	_ = o
	k = m.G0
	b = k - 16
	m.G0 = b
	if l3 == 0 {
		goto d
	}
	if l0 != l1 {
		goto e
	}
	d = 0
a:
	m.G0 = b + 16
	return d
f:
	Fn58989(m, 1031491, 507366, 1425)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l4 == 0 {
		d = c
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 184, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	if n < g {
		goto g
	}
	j = 101
h:
	*I(p.Add(a, v(u(b))+4)) = h + j
	o = Fn54463(m, 1, f, b, l2, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = c
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14862284, 4)))
	c = l0
	f = l
	goto c
e:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 10 <= u(e) {
		goto f
	}
	c = l0 + 1
	f = e
	goto c
g:
	j = 99
	goto h
b:
	return 0
}
func Fn55253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, k, d, l, n, o, q, e, r, s, c i
	var t, w j
	f = m.G0
	b = f - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn55254(m, b+36, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = Fn55255(m, b+20, k, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, v(u(b))+36))
	e = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(b))) = w
	Fn55256(m, o, q, 0, n, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+36))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+40)) = c
	Fn9058(m, c)
	a = m.M
b:
	m.G0 = b + 48
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn55311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d, j, k, l, n, o, q, r, s i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != -1 {
		goto c
	}
	Fn58989(m, 1467650, 509275, 365)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 16
	return 10
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn9055(m, 136)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	d = Fn9036(m, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	o = Fn55295(m, c, l, l1, l2, l3, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	Fn55312(m, l0+40, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
b:
	return 0
}
func Fn55378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, j, w, c, k, d, l, e, f, n, x, g, o, q, y, z i
	var A, B, C, b, r, D, h, s, E i
	t = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if l1 == w {
		goto b
	}
	c = l1
	k = j
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if u(l) < 2 {
		h = k
		goto d
	}
	e = 20
	f = l
	n = 1
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = x + e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	if o == -1 {
		b = f
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q == 0 {
		b = f
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = Fn59051(m, y, q, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	*I(p.Add(a, u(g))) = z
	C = i(*H(p.Add(a, v(u(d))+2)))
	b = C
a:
	r = n + 1
	if u(r) < u(b&65535) {
		e = e + 20
		f = b
		n = r
		goto e
	}
	D = *I(p.Add(a, u(l0)))
	h = D
d:
	s = c + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s != E {
		c = s
		k = h
		goto c
	}
b:
	return
f:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
}
func Fn55393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y j
	_ = r
	c = m.G0
	b = c - 16
	m.G0 = b
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 60
	*I(p.Add(a, v(u(b))+8)) = 509443
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	Fn52839(m, l0+36, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	Fn55394(m, l0+8, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+4)))
	if g != 0 {
		goto c
	}
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), u(h))
	l = base.AtomicLoad32_8u(m, l0, i(64))
	if l != 1 {
		goto d
	}
	n = 0
	base.AtomicStore32_8(m, l0, i(64), n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[28])) = s + 1
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn55836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(d+-7) <= 4294967292 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	if e != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = l1
	*I(p.Add(a, v(u(l0))+28)) = l1
	return l0
f:
	Fn58989(m, 310200, 504523, 352)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 310199, 504523, 348)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 769637, 504523, 345)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 56596, 504523, 343)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if b == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+28)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l1
	return l0
a:
	return 0
}
func Fn56223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, l, n, o, q, j, d, r, s, k, t, w i
	var x, y, z, A, c i
	e = 2
	if l0 == 0 {
		c = e
		goto a
	}
	f = l0
	b = l1 + 56
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, h, g, 762230)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o == 0 {
		goto e
	}
c:
	j = f + -1
	if j == 0 {
		c = e
		goto a
	}
	f = j
	b = b + 112
	goto b
a:
	return c
e:
	d = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 1))))
	if r&1 == d {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+-44)), 0, 4)))
	if s != 1 {
		c = d
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 18, 1))))
	if t&128 != 0 {
		c = d
		goto a
	}
	w = *I(p.Add(a, u(b)))
	x = Fn9471(m, w, 762230)
	a = m.M
	if x != 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, u(k)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	A = Fn9471(m, z, 967292)
	a = m.M
	c = base.B2i32(A == 0)
	goto a
d:
	return 0
}
func Fn56520(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var h, a, e, k, l, f, n, o, q, r, s, t, w i
	var d, x, y, g, z j
	h = m.G0
	a = h - 96
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 88, 8))) = l1
	if l1 == 0 {
		goto a
	}
	d = *J(p.Add(c, base.MemoryEA(m, v(u(a+88)), 0, 8)))
	if v(d+-67908586878892801) < 18310926899920143615 {
		goto b
	}
	e = 0
	Fn9574(m, d, e, a+32, a+36, e, a+40)
	c = m.M
	x = j(*I(p.Add(c, v(u(a))+36)))
	k = Fn9578(m, d+x, a)
	c = m.M
	if -1 < k {
		goto c
	}
b:
	l = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 61
c:
	f = 0
	*I(p.Add(c, v(u(a))+72)) = f
	*B(p.Add(c, v(u(a))+76)) = b(f)
	*J(p.Add(c, v(u(a))+80)) = 1
	n = *I(p.Add(c, v(u(a))+16))
	*I(p.Add(c, v(u(a))+52)) = n + 1
	y = *J(p.Add(c, v(u(a))+8))
	g = 32
	*J(p.Add(c, v(u(a))+56)) = base.I64_rotl(y, g)
	z = *J(p.Add(c, u(a)))
	*J(p.Add(c, v(u(a))+64)) = base.I64_rotl(z, g)
	o = *I(p.Add(c, v(u(a))+20))
	q = base.I32_rem_s(o+1900, i(10000))
	*I(p.Add(c, v(u(a))+48)) = q
d:
	r = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(c, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, a+48, 1)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.G0 = a + 96
	return t
a:
	base.MemoryFill(m, a+48, i(0), i(40))
	goto d
e:
	return 0
}
func Fn56723(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, j, b, c, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	Fn56724(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn56725(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn56711(m, f+12, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 2))) = h(c)
	k = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, b+28, 6, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, n+40, 0, 4, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, r+48, -1, 4, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, w+52, 65535, 2, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, z+54, 0, 4, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, C+58, 0, 4, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn57127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, t, D, E, F, G, H, K, L i
	var N, O j
	_ = E
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	*I(p.Add(a, u(b))) = A
	B = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(B+-1) {
		goto d
	}
	t = b + 16
	D = Fn9478(m, t)
	a = m.M
	E = Fn7953(m, l0, t, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn57315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn57367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn57709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, f, n, g, o, h, b, j, q, e, c, d i
	if l0 == 0 {
		b = l2
	} else {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if k&4 == 0 {
			b = l2
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			f = l + l2*12
			n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
			if o&4095 != 0 {
				h = i(u(g) >> 16)
			} else {
				h = g & 32767
			}
			b = h
		}
	}
	j = 0
	if b == j {
		e = j
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b<<2)), 8, 4)))
		e = q & 268435455
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b<<2+12)), 0, 4)))
	if 0 <= c {
		if c&536870912 == 0 {
			if c&268435456 == 0 {
				d = c&268435455 - e
			} else {
				d = -5
			}
		} else {
			d = -2
		}
	} else {
		d = -1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	return e
}
func Fn57735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, j, k, l, n, o, c, q, r, d, s, e, t, w i
	var x, f, y, z, A i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	h = i(*B(p.Add(a, v(u(b))+54)))
	j = i(*B(p.Add(a, v(u(b))+47)))
	k = i(*B(p.Add(a, v(u(b))+46)))
	l = i(*S(p.Add(a, v(u(b))+42)))
	n = i(*B(p.Add(a, v(u(b))+41)))
	o = i(*B(p.Add(a, v(u(b))+40)))
	c = Fn57727(m, l0, l1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(b))+54)))
	d = 8
	s = i(*B(p.Add(a, v(u(b))+55)))
	if l < 0 {
		goto c
	}
	e = 125
d:
	t = i(*B(p.Add(a, v(u(b))+40)))
	w = i(*B(p.Add(a, v(u(b))+41)))
	x = i(*S(p.Add(a, v(u(b))+42)))
	if x < 0 {
		goto e
	}
	f = -125
f:
	y = i(*B(p.Add(a, v(u(b))+47)))
	z = i(*B(p.Add(a, v(u(b))+46)))
	Fn57733(m, l2, l1, l3, r<<(uint(d)%32)|s-(h<<(uint(d)%32)|g), e-n+j+(t<<8|w)+f-y+(k-(z+o))<<8, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	return base.B2i32(c != 0)
a:
	return 0
c:
	e = 120
	goto d
e:
	f = -120
	goto f
}
func Fn57761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, f, n, g, o, h, b, j, q, e, c, d i
	if l0 == 0 {
		b = l3
	} else {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if k&4 == 0 {
			b = l3
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			f = l + l3*12
			n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
			if o&4095 != 0 {
				h = i(u(g) >> 16)
			} else {
				h = g & 32767
			}
			b = h
		}
	}
	j = 0
	if b == j {
		e = j
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b<<2)), 8, 4)))
		e = q & 268435455
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b<<2+12)), 0, 4)))
	if 0 <= c {
		if c&536870912 == 0 {
			if c&268435456 == 0 {
				d = c&268435455 - e
			} else {
				d = -5
			}
		} else {
			d = -2
		}
	} else {
		d = -1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	return l1 + e
}
func Fn57774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, ac, ad, J, ae, af, K, L, N, ag, ah, O, P, Q, c, ai i
	var x, g, r, R, t, S, z, h, T, A, e, C, s, w, D, j i
	var E, f, U, V, W, X, l, F, aj, ak, al, am, an, Y, ao, ap i
	var n, o, d, aq, ar, as, at, au, Z, av, aw, q, ax, y, G, ay i
	var aa, az, ab, aA i
	H = l1
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1089, 1))) = b(ac)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1100, 4)))
	J = -3
	if u(J) < u(ad+J) {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	af = (ae + 255) & l0
	K = *I(p.Add(a, v(u(l2))+552))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 520, 4)))
	if u(L+13) < 513 {
		O = K
		P = L
		goto e
	}
	N = Fn53450(m, l2+544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 520, 4)))
	O = N
	P = ah
e:
	Q = 50
	c = O + P
	ai = 0
	x = *I(p.Add(a, k[29]))
	g = (ai - x) & l0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	R = 16
	t = i(*B(p.Add(a, v(u(g))+4)))
	S = 24
	z = r<<(uint(R)%32) | t<<(uint(S)%32)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	T = 8
	A = z | h<<(uint(T)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	C = A | e
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	w = i(*B(p.Add(a, v(u(g))+34)))
	D = s<<(uint(R)%32) | w<<(uint(S)%32)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	E = D | j<<(uint(T)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	U = E | f
	if U != 0 {
		goto f
	}
	if u(x) < 32769 {
		goto g
	}
	V = 4194304
h:
	if u(x) < 16385 {
		goto i
	}
	W = V
j:
	X = base.I32_div_u_s(W, x)
	if u(C) < u(X) {
		goto k
	}
	if u(C) < u(X*3) {
		y = c
		goto l
	}
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	F = c + 1
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(f)
	n = F
	o = 1
a:
	d = n + o
	if 127 < u(C) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	q = 1
b:
	ax = *I(p.Add(a, v(u(l2))+1096))
	*I(p.Add(a, v(u(l2))+1096)) = ax + 1
	y = d + q
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))) = b(H)
	*B(p.Add(a, u(y))) = b(af)
	G = *I(p.Add(a, v(u(l2))+552))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 520, 4)))
	aa = y - G + 2
	*I(p.Add(a, v(u(G))+520)) = aa
	az = *I(p.Add(a, v(u(l2))+560))
	ab = -16777217
	*I(p.Add(a, v(u(l2))+560)) = az - ay&ab + aa&ab
	Fn57535(m, l2, l0, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
d:
	return
c:
	return
o:
	if 16383 < u(E) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	aj = j | 128
	*B(p.Add(a, v(u(c))+1)) = b(aj)
	n = l
	o = 2
	goto a
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	l = c + 1
	if 127 < u(U) {
		goto o
	}
	F = l
	goto m
g:
	V = 2097152
	goto h
i:
	W = 1048576
	goto j
p:
	if !(2097151 < u(D)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(j)
		ak = s | 192
		*B(p.Add(a, v(u(c))+1)) = b(ak)
		n = l
		o = 3
		goto a
	}
	if !(15 < u(w&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(j)
		*B(p.Add(a, v(u(c))+2)) = b(s)
		al = w | 224
		*B(p.Add(a, v(u(c))+1)) = b(al)
		n = l
		o = 4
		goto a
	}
	if !(u(E) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		am = j & 251
		*B(p.Add(a, v(u(c))+1)) = b(am)
		n = l
		o = 2
		goto a
	}
	if !(u(D) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(j)
		an = s & 253
		*B(p.Add(a, v(u(c))+1)) = b(an)
		n = l
		o = 3
		goto a
	}
	Y = 255
	if w&Y == Y {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(j)
		*B(p.Add(a, v(u(c))+2)) = b(s)
		ao = 254
		*B(p.Add(a, v(u(c))+1)) = b(ao)
		n = l
		o = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(j)
	*B(p.Add(a, v(u(c))+3)) = b(s)
	*B(p.Add(a, v(u(c))+2)) = b(w)
	ap = 240
	*B(p.Add(a, v(u(c))+1)) = b(ap)
	n = l
	o = 5
	goto a
n:
	if !(16383 < u(A)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		aq = h | 128
		*B(p.Add(a, u(d))) = b(aq)
		q = 2
		goto b
	}
	if !(2097151 < u(z)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(h)
		ar = r | 192
		*B(p.Add(a, u(d))) = b(ar)
		q = 3
		goto b
	}
	if !(15 < u(t&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(h)
		*B(p.Add(a, v(u(d))+1)) = b(r)
		as = t | 224
		*B(p.Add(a, u(d))) = b(as)
		q = 4
		goto b
	}
	if !(u(A) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		at = h & 251
		*B(p.Add(a, u(d))) = b(at)
		q = 2
		goto b
	}
	if !(u(z) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(h)
		au = r & 253
		*B(p.Add(a, u(d))) = b(au)
		q = 3
		goto b
	}
	Z = 255
	if t&Z == Z {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(h)
		*B(p.Add(a, v(u(d))+1)) = b(r)
		av = 254
		*B(p.Add(a, u(d))) = b(av)
		q = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(h)
	*B(p.Add(a, v(u(d))+2)) = b(r)
	*B(p.Add(a, v(u(d))+1)) = b(t)
	aw = 240
	*B(p.Add(a, u(d))) = b(aw)
	q = 5
	goto b
}
func Fn58188(m *base.Module, l0 int32) {
	var l u
	a := m.M
	var n, b, o, c, q, f, r, g, d, e, s, t, w, x, y i
	var k j
	_, _ = r, y
	n = m.G0
	b = n - 16
	m.G0 = b
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32(i(1))))
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = 472
	f = c + q
	r = base.AtomicFence(m)
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(472), 4)))))
	if g < 1 {
		goto b
	}
	d = g
c:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if e == d {
		goto d
	}
	if 0 < e {
		d = e
		goto c
	}
b:
	k = base.I64_extend_i32_u(i(517356)) | 584115552256
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	Fn58609(m, f, 1, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
a:
	m.G0 = b + 16
	return
d:
	t = 136
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 522, 2))) = h(t)
	*I(p.Add(a, v(u(c))+512)) = 517356
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+376)), 0, 4)))
	y = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(492), 4))), base.Ui32(x)))
	goto a
e:
	return
}
func Fn58277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var b, h, k, l, d, n, o, q, r, s, e, f, t, w, x i
	var y, c, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	g = base.I64_rem_u_s(y, c)
	if v(c) < v(l3) {
		goto b
	}
	if v(c) < v(g+l3) {
		goto c
	}
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h+k<<2)), 0, 4)))
	d = base.I32_wrap_i64(l3)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	q = *I(p.Add(a, v(u(l0))+28))
	r = m.T0[q].(func(*base.Module, i, i, i, i, j) i)(m, l0+20, l, d, n+o*base.I32_wrap_i64(g), base.I64_extend_i32_u(l2))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = 10
		goto d
	}
	e = 12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(236), 4))), u(e))
	f = e
d:
	t = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = t + d
	return f
c:
	Fn58989(m, 361426, 507991, 156)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 361434, 507991, 155)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn58352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, d, e, h, k, l, n, f i
	var o, q j
	g = m.G0
	c = g - 32
	m.G0 = c
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = d
	if l1 != 0 {
		goto a
	}
	e = 3
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 49, 1))))
	if k&128 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 565
	*I(p.Add(a, v(u(c))+24)) = 338747
	o = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = o
	Fn54362(m, l1, l2, l0, 0, c+8, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = f
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = 3
	m.G0 = c + 32
	return
a:
	e = d
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 568
	*I(p.Add(a, v(u(c))+16)) = 338747
	q = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = q
	Fn54360(m, l1, l2, 1, l0, 0, c, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
d:
	return
}
func Fn58423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) {
	a := m.M
	var f, c, h, G, H, k, K, l, L, n, N, o, O, P, Q, R j
	var S, T, U, V, q, W, r, X, s, Y, t, Z, w, aa, ab, ac j
	var ad, ae, af, ag j
	var x, ah, ai, y, g, aj, ak, al, z, d, A, C, D, E, am, F i
	var e i
	f = l4
	c = l5
	if l1 == 0 {
		if l3 != 0 {
			am = *I(p.Add(a, base.MemoryEA(m, v(u(l2+l3<<2)), 8, 4)))
			F = am & 268435455
		} else {
			F = 0
		}
		e = l0 + F
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(c)
		q = 8
		W = j(v(c) >> (uint(q) % 64))
		*B(p.Add(a, v(u(e))+11)) = b(W)
		r = 16
		X = j(v(c) >> (uint(r) % 64))
		*B(p.Add(a, v(u(e))+10)) = b(X)
		s = 24
		Y = j(v(c) >> (uint(s) % 64))
		*B(p.Add(a, v(u(e))+9)) = b(Y)
		t = 32
		Z = j(v(c) >> (uint(t) % 64))
		*B(p.Add(a, v(u(e))+8)) = b(Z)
		w = 40
		aa = j(v(c) >> (uint(w) % 64))
		*B(p.Add(a, v(u(e))+7)) = b(aa)
		ab = j(v(c) >> 48)
		*B(p.Add(a, v(u(e))+6)) = b(ab)
		*B(p.Add(a, v(u(e))+5)) = b(f)
		ac = j(v(f) >> (uint(q) % 64))
		*B(p.Add(a, v(u(e))+4)) = b(ac)
		ad = j(v(f) >> (uint(r) % 64))
		*B(p.Add(a, v(u(e))+3)) = b(ad)
		ae = j(v(f) >> (uint(s) % 64))
		*B(p.Add(a, v(u(e))+2)) = b(ae)
		af = j(v(f) >> (uint(t) % 64))
		*B(p.Add(a, v(u(e))+1)) = b(af)
		ag = j(v(f) >> (uint(w) % 64))
		*B(p.Add(a, u(e))) = b(ag)
		return
	}
	x = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	g = *I(p.Add(a, u(l1)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 43, 1))))
	ak = i(*B(p.Add(a, v(u(g))+42)))
	if l3 == x {
		z = x
	} else {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l2+l3<<2)), 8, 4)))
		z = al & 268435455
	}
	d = l0 + z
	h = 40
	G = j(v(c) >> (uint(h) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))) = b(G)
	H = j(v(c) >> 48)
	*B(p.Add(a, v(u(d))+6)) = b(H)
	k = 8
	K = j(v(f) >> (uint(k) % 64))
	*B(p.Add(a, v(u(d))+4)) = b(K)
	l = 16
	L = j(v(f) >> (uint(l) % 64))
	*B(p.Add(a, v(u(d))+3)) = b(L)
	n = 24
	N = j(v(f) >> (uint(n) % 64))
	*B(p.Add(a, v(u(d))+2)) = b(N)
	o = 32
	O = j(v(f) >> (uint(o) % 64))
	*B(p.Add(a, v(u(d))+1)) = b(O)
	P = j(v(f) >> (uint(h) % 64))
	*B(p.Add(a, u(d))) = b(P)
	A = d + 5
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(c)
	Q = j(v(c) >> (uint(k) % 64))
	*B(p.Add(a, v(u(d))+11)) = b(Q)
	R = j(v(c) >> (uint(l) % 64))
	*B(p.Add(a, v(u(d))+10)) = b(R)
	S = j(v(c) >> (uint(n) % 64))
	*B(p.Add(a, v(u(d))+9)) = b(S)
	T = j(v(c) >> (uint(o) % 64))
	*B(p.Add(a, v(u(d))+8)) = b(T)
	if y != 0 {
		C = i(512) << (uint(y) % 32)
	} else {
		C = 0
	}
	D = 8
	E = C - (aj|ak<<(uint(D)%32)&32512)<<1 + g + i(u(ai<<(uint(D)%32)|ah)>>3)*-13
	U = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E+17)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E+22)), 0, 8))) = V
	return
}
func Fn58623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_, _ = h, n
	c = m.G0
	b = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	h = Fn58625(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, t, E, F, G, H, K, L, N i
	var O j
	_ = F
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	C = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(C+-1) {
		goto d
	}
	t = b + 16
	E = Fn9478(m, t)
	a = m.M
	F = Fn7953(m, l0, t, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[27]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < K {
		goto j
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn59082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, f, n, g, o, h, b, j, q, e, c, d i
	if l0 == 0 {
		b = l3
	} else {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if k&4 == 0 {
			b = l3
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			f = l + l3*12
			n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 2))))
			if o&4095 != 0 {
				h = i(u(g) >> 16)
			} else {
				h = g & 32767
			}
			b = h
		}
	}
	j = 0
	if b == j {
		e = j
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b<<2)), 8, 4)))
		e = q & 268435455
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b<<2+12)), 0, 4)))
	if 0 <= c {
		if c&536870912 == 0 {
			if c&268435456 == 0 {
				d = c&268435455 - e
			} else {
				d = -5
			}
		} else {
			d = -2
		}
	} else {
		d = -1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	return l1 + e
}
func Fn59539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, c, h, k, l, n, o, q, r, s, t, w i
	var x j
	d = m.G0
	Fn60173(m, 18525736)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != 0 {
		goto b
	}
	b = Fn60392(m, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = Fn60621(m, b, 24359, 0, 8, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11533292
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < r {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = c
b:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525760), 4)))))
	Fn8040(m, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < q {
		goto b
	}
	*I(p.Add(a, u(l1))) = 7
	goto b
d:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525760), 4)))))
	Fn8040(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
e:
	Fn60524(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn59967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, g, s, t, w, x, y, z, A, e, h, j, c, d, B i
	var C, k, l, D, n, E, o, F, G, q, b i
	if l0 == l1 {
		return 1
	}
	f = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if t != y {
		b = f
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if z != A {
		b = f
		goto a
	}
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h < e {
		b = e
		goto a
	}
	j = h
	c = 60
	d = 0
c:
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 2))))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 2))))
	if B != C {
		goto b
	}
	k = l0 + d
	l = 40
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 4)))
	n = l1 + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+l)), 0, 4)))
	if D != E {
		goto b
	}
	o = 16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 4)))
	if F != G {
		goto b
	}
	q = j + -1
	if q == 0 {
		b = e
		goto a
	}
	j = q
	c = c + 2
	d = d + 4
	goto c
a:
	return b
b:
	b = 0
	goto a
}
func Fn60067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, x, y, z, g, h, j, k, n, o, q, l, r i
	var s, t, w, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == d {
		goto b
	}
	e = 0
	if c == e {
		b = e
		goto a
	}
	if d == 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f != x {
		b = e
		goto a
	}
	if f == 0 {
		goto b
	}
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, u(c)))
	g = z
	h = y
	j = f + -1
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u((k+-65)&255) < 26 {
		goto d
	}
	n = k
e:
	o = 255
	q = n & o
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if u((l+-65)&o) < 26 {
		goto f
	}
	r = l
g:
	s = r & 255
	t = base.B2i32(q == s)
	if q != s {
		b = t
		goto a
	}
	w = 1
	if j != 0 {
		g = g + w
		h = h + w
		j = j + -1
		goto c
	}
	b = t
a:
	return b
b:
	return 1
d:
	n = k | 32
	goto e
f:
	r = l | 32
	goto g
}
func Fn60251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, r, s, t, l, f, g, w, x, n, o, h, j, k, q i
	var y, d, z, A, B, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if e != r {
		b = c
		goto a
	}
	if e < 1 {
		goto c
	}
	s = *I(p.Add(a, v(u(l1))+8))
	t = *I(p.Add(a, v(u(l0))+8))
	l = e
	f = s
	g = t
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w != x {
		b = c
		goto a
	}
	n = 4
	o = l + -1
	if o != 0 {
		l = o
		f = f + n
		g = g + n
		goto d
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if h == 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if k != 0 {
		goto f
	}
	if j == 0 {
		goto b
	}
	b = c
a:
	return b
b:
	b = 1
	goto a
f:
	d = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if base.B2i32(j != d)^base.B2i32(z != d) != 0 {
		b = d
		goto a
	}
	if j == 0 {
		goto b
	}
	A = Fn60629(m, h, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	if A == 0 {
		b = d
		goto a
	}
	goto b
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if q == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if y == 0 {
		goto b
	}
	b = c
	goto a
g:
	return 0
}
func Fn60367(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var l, d, e, n, f, g, a, h, j, k, b i
	l = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*T(p.Add(c, v(u(l0))+4)))
	if d < 0 {
		goto b
	}
	e = d >> 5
c:
	if u(e) <= u(l1) {
		b = 65535
		goto a
	}
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d&2 != 0 {
		goto d
	}
	f = n
e:
	g = f + l1<<1
	a = i(*H(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 2))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 != 0 {
		goto f
	}
	h = l1 + 1
	if h == e {
		b = a
		goto a
	}
	j = i(*H(p.Add(c, base.MemoryEA(m, v(u(f+h<<1)), 0, 2))))
	if j&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + j + -56613888
a:
	return b
b:
	e = l
	goto c
d:
	f = l0 + 6
	goto e
f:
	if l1 < 1 {
		b = a
		goto a
	}
	k = i(*H(p.Add(c, base.MemoryEA(m, v(u(g+-2)), 0, 2))))
	if k&64512 != 55296 {
		b = a
		goto a
	}
	b = a + k<<10 + -56613888
	goto a
}
func Fn60591(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, n, g, c, b, o, q, h, k, d i
	var l, e j
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f < n {
		d = f
		goto a
	}
	if v(l2+-2147483648) < 18446744071562067967 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	g = l1
d:
	if l1 != 0 {
		goto e
	}
	c = g
f:
	if c != 0 {
		goto g
	}
b:
	*I(p.Add(a, u(l3))) = 1
	return 0
a:
	return d
g:
	b = Fn60588(m, l0, 0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	q = *I(p.Add(a, u(l3)))
	if 0 < q {
		d = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	*I(p.Add(a, v(u(b))+52)) = 11534604
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = l2
	*I(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, v(u(b))+40)) = 0
	if l2 == -1 {
		goto i
	}
	h = 4
j:
	*I(p.Add(a, v(u(b))+8)) = h
	l = 0
	if l < l2 {
		goto k
	}
	e = l
l:
	*J(p.Add(a, v(u(b))+16)) = e
	k = base.I32_wrap_i64(e)
	*I(p.Add(a, v(u(b))+44)) = k
	*I(p.Add(a, v(u(b))+28)) = k
	d = b
	goto a
c:
	g = 11534600
	goto d
e:
	c = l1
	goto f
h:
	return 0
i:
	h = 6
	goto j
k:
	e = l2
	goto l
}
func Fn60754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var q, r, d, s, t, w, e, x, y, z, A, B, C, g, D, h i
	var E, c, k, b j
	var l, n, o f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 160, 4)))
	d = r + l1*112
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if s != 1 {
		c = -1
		if l2 == 0 {
			b = c
		} else {
			if l3 == 0 {
				b = c
			} else {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
				x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
				if e != x {
					b = c
				} else {
					y = *I(p.Add(a, u(d)))
					if e != y {
						b = c
					} else {
						z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
						if z != 0 {
							b = c
						} else {
							A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
							if A != 3 {
								b = c
							} else {
								k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
								if v(k) < 2 {
									b = k
								} else {
									B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
									C = *I(p.Add(a, v(u(d))+12))
									g = (C + -1) << 2
									l = *F(p.Add(a, base.MemoryEA(m, v(u(B+g)), 0, 4)))
									if base.F32_ne(l, f(-1)) != 0 {
										o = l
									} else {
										D = *I(p.Add(a, v(u(d))+60))
										h = *I(p.Add(a, base.MemoryEA(m, v(u(D+g)), 0, 4)))
										if h != 0 {
											n = base.F32_convert_i32_u(h)
										} else {
											n = f(-1)
										}
										o = n
									}
									b = base.I64_trunc_sat_f32_u(o)
								}
							}
						}
					}
				}
			}
		}
		return b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	E = Fn60788(m, t, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return E
}
func Fn60798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, d, q, r, s, k, b, t, l, w, x, e, f, g i
	var n, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		o = l1
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = j
	d = l1
c:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 1))))
	if r != 0 {
		goto d
	}
	b = d
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	if t&40 != 0 {
		goto f
	}
	e = b
	f = q
a:
	g = e + f
g:
	n = c + 28
	if u(n) < u(j+h*28) {
		c = n
		d = g
		goto c
	}
	o = g
b:
	return o - l1
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = d + 1
	if s == 0 {
		g = k
		goto g
	}
	b = k
	goto e
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l != 255 {
		e = b + 1
		f = l
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	e = b + 3
	f = w<<8 | x
	goto a
}
func Fn60803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, j, s, t, w, l, e, n, x, y, o, f, z, b, A i
	var c, C, d, g, q, D i
	_, _ = t, D
	h = 18400760
	r = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if r&15 != 0 {
		goto e
	}
	j = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(j), base.Ui32(i(10))))
	if s == j {
		goto f
	}
e:
	t = Fn9547(m, h, 0)
	a = m.M
f:
	w = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4)))
	if l == w {
		goto a
	}
	e = l
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 164, 4)))
	y = Fn9471(m, l0, x)
	a = m.M
	if y == 0 {
		goto h
	}
	o = *I(p.Add(a, v(u(e))+4))
	if o == 0 {
		goto a
	}
	e = o
	goto g
b:
	D = Fn9550(m, 18400760)
	a = m.M
	return q
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4))) = b
	c = b + 360
	C = 0
	d = *I(p.Add(a, k[30]))
	if d == C {
		goto j
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	*I(p.Add(a, u(d))) = c
l:
	*I(p.Add(a, k[30])) = c
	*I(p.Add(a, v(u(b))+364)) = d
	q = b
	goto b
c:
	q = 0
	goto b
m:
	b = Fn60800(m, f, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	if b != 0 {
		goto i
	}
	goto c
d:
	if f != 0 {
		goto m
	}
	z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(z+496)), 0, 4))) = 44
	goto c
a:
	f = 0
	goto d
h:
	f = n
	goto d
n:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	goto l
}
func Fn60816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, c, o, d, q, e, f, r, s, t, w, x, g i
	var y, h i
	var z j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = Fn60795(m, l1, n, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 1
	q = *I(p.Add(a, u(l1)))
	e = q & d
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 460, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	if e != 0 {
		goto b
	}
	f = 4
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	r = *I(p.Add(a, v(u(l1))+400))
	s = *I(p.Add(a, v(u(l0))+44))
	t = Fn52312(m, l1+112, s, c, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	x = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4))) = 121
	h = d
e:
	m.G0 = b + 16
	return h
a:
	return 0
b:
	f = 65
	goto c
d:
	g = *I(p.Add(a, u(l0)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 8)))
	y = *I(p.Add(a, v(u(l1))+400))
	*J(p.Add(a, v(u(g))+104)) = z + base.I64_extend_i32_u(y-r)
	h = 0
	goto e
}
func Fn60915(m *base.Module, l0 int32) {
	a := m.M
	var w, g, b, h, j, k, x, c, l, y, d, z, A, e, n, o i
	var C, D, E, f, F, G, q, H, J, r, s, t i
	_ = H
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 18, 1))))
	b = l0 + 104
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		goto c
	}
	j = 0
	*I(p.Add(a, u(b))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = j
	k = 18399584
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, v(u(b))+4)) = k
	x = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = x
	c = h
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	if l != 0 {
		c = l
		goto d
	}
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if y == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	d = 0
e:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 412, 4)))
	e = A + d*68
	n = 1
	o = 0
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if C&128 == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+144))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	f = D + E*72 + o*36
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if F == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if q == 0 {
		goto g
	}
	H = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
g:
	r = 0
	*I(p.Add(a, v(u(f))+4)) = r
	s = 1
	if n&s != 0 {
		n = r
		o = s
		goto f
	}
b:
	t = d + 1
	if t != g {
		d = t
		goto e
	}
a:
	return
h:
	return
}
func Fn60973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, e, f, k, l, g, d, n, o, h, q, r i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))))
	if e&4 == 0 {
		goto c
	}
	f = 476998
d:
	Fn60823(m, l0, f, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	g = l
e:
	d = *I(p.Add(a, v(u(c))+196))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 598, 1))))
	if d == n {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	if d == 1 {
		goto f
	}
	h = 24014
g:
	Fn60823(m, l0, h, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if r&8 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+144)) = o
b:
	m.G0 = b + 16
	return 0
c:
	if e&2 == 0 {
		g = c
		goto e
	}
	f = 483443
	goto d
a:
	return 0
f:
	h = 23959
	goto g
}
func Fn61080(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, d, n, f, o, q, r, g, e, s, t, w, x, h, y i
	var z, j, k i
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 598, 1))))
	if n != 1 {
		k = 0
		goto b
	}
	f = 0
	*B(p.Add(a, v(u(d))+598)) = b(f)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	q = Fn61070(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(d))+196))
	if g == 0 {
		h = f
		goto c
	}
	e = g + -1
	*I(p.Add(a, v(u(d))+196)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	s = i(u(e) >> 8)
	*B(p.Add(a, v(u(c))+14)) = b(s)
	t = *I(p.Add(a, v(u(d))+556))
	w = Fn52217(m, t, c+14, 2, 24, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = base.B2i32(w != 0)
c:
	if q != 0 {
		j = 1
		goto d
	}
	y = Fn61070(m, l0, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = base.B2i32(y != 0)
d:
	k = h | j
b:
	m.G0 = c + 16
	return k
a:
	return 0
}
func Fn61114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, ax, ay, Q, az, t, aA, n, R, S, U, V, aB, W, X i
	var aC, g, Y, Z, aa, ab, ac, w, aD, o, q, aE, h, aF, aG, aH i
	var aI, aJ, ad, ae, x, y, af, ag, z, ah, ai, A, r, s, aK, aL i
	var aM, aj, ak, C, c, D, d, al, E, am, F, an, G, ao, J, ap i
	var aq, K, ar, as, L, at, N, au, av, O, e, f, P, aw i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(k) < u(l) {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 11538256, 4)))
	ay = *I(p.Add(a, u(l1)))
	Q = k - l
	g = ax & i(u(ay)>>(uint(Q)%32))
	Y = Q
e:
	*I(p.Add(a, v(u(l1))+4)) = Y
	Z = l2 + g
	if u(Z) <= u(l3) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	return
d:
	az = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(t) < u(aA) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	V = 0
h:
	*I(p.Add(a, u(l1))) = V
	aB = *I(p.Add(a, u(l1)))
	W = l - k
	X = 32 - W
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 11538256, 4)))
	g = i(j(i(u(aB)>>(uint(X)%32))) | j(az&aC<<(uint(W)%32)))
	Y = X
	goto e
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = t + 4
	R = 24
	S = 65280
	U = 8
	V = n<<(uint(R)%32) | n&S<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&S | i(u(n)>>(uint(R)%32)))
	goto h
f:
	aa = 0 - g
	if Z == l3 {
		goto b
	}
	ab = -1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	aD = *I(p.Add(a, v(u(l1))+4))
	o = l2
	q = aD
i:
	if u(q) < u(w) {
		goto j
	}
	aE = *I(p.Add(a, u(l1)))
	x = q
	y = aE
k:
	af = *I(p.Add(a, u(ac)))
	ag = x - w
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+i(u(y)>>(uint(ag)%32))&i(j(ab<<(uint(w)%32))^j(ab))<<1)), 0, 2))))
	ah = base.I32_extend16_s(z)
	if -1 < ah {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ah)
	P = x - i(u(z)>>8)&31
m:
	aw = o + 1
	if aw != l3+aa {
		o = aw
		q = P
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = P
b:
	if g == 0 {
		goto n
	}
	base.MemoryFill(m, l3+aa, i(32), g)
n:
	return
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(h) <= u(aF+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto b
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	aI = i(*B(p.Add(a, v(u(h))+1)))
	*I(p.Add(a, v(u(l1))+8)) = h + 3
	aJ = *I(p.Add(a, u(l1)))
	ad = 24
	ae = aH | aJ<<(uint(ad)%32) | aI<<8 | aG<<16
	*I(p.Add(a, u(l1))) = ae
	x = q + ad
	y = ae
	goto k
l:
	ai = af + z<<1
	A = y
	r = ag
o:
	if u(r) <= 7 {
		goto p
	}
	C = A
	c = r
q:
	D = c + -8
	d = i(u(C) >> (uint(D) % 32))
	al = ai + i(u(d)>>6)&2
	E = i(*T(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if -1 < E {
		goto r
	}
	e = E
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(e)
	P = f
	goto m
c:
	e = O
	f = D
	goto a
p:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = s + 3
	aj = 24
	ak = aL<<8 | (aM | A<<(uint(aj)%32)) | aK<<16
	*I(p.Add(a, u(l1))) = ak
	C = ak
	c = r | aj
	goto q
r:
	am = al + E<<1 + i(u(d)>>5)&2
	F = i(*T(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	if !(-1 < F) {
		e = F
		f = c + -2
		goto a
	}
	an = am + F<<1 + i(u(d)>>4)&2
	G = i(*T(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	if !(-1 < G) {
		e = G
		f = c + -3
		goto a
	}
	ao = an + G<<1 + i(u(d)>>3)&2
	J = i(*T(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	if !(-1 < J) {
		e = J
		f = c + -4
		goto a
	}
	ap = 2
	aq = ao + J<<1 + i(u(d)>>(uint(ap)%32))&ap
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))))
	if !(-1 < K) {
		e = K
		f = c + -5
		goto a
	}
	ar = 1
	as = aq + K<<(uint(ar)%32) + i(u(d)>>(uint(ar)%32))&2
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	if !(-1 < L) {
		e = L
		f = c + -6
		goto a
	}
	at = as + L<<1 + d&2
	N = i(*T(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))))
	if !(-1 < N) {
		e = N
		f = c + -7
		goto a
	}
	au = 1
	av = at + N<<(uint(au)%32) + d<<(uint(au)%32)&2
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	if O < 0 {
		goto c
	}
	ai = av + O<<1
	A = C
	r = D
	goto o
	goto c
}
func Fn61526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, n, g, e, o, f, q, d, h, r, k, s i
	var t, w j
	_ = q
	l = m.G0
	c = l - 64
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n&4 == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = t
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
		e = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(e)
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		q = base.B2i32(f < e)
		if f < e {
			d = o
		} else {
			d = f
		}
		if d == 0 {
		} else {
			h = c + 24
			if d == 0 {
			} else {
				r = *I(p.Add(a, v(u(l1))+16))
				if f < e {
					k = r
				} else {
					k = l1 + 16
				}
				base.MemoryCopy(m, h, k, d)
			}
			s = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(h+d)), 0, 1))) = b(s)
		}
		base.MemoryCopy(m, g+80, c+8, i(49))
		base.MemoryCopy(m, g+152, l2, i(64))
	}
	return
}
func Fn61811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, c, g, h, k, l, n, o, q, r, s i
	var t, e j
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn61812(m, 18543040, d+12, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l0
		t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, v(u(c))+16)) = t
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = -1
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
		e = 0
		*J(p.Add(a, v(u(c))+32)) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = e
		*B(p.Add(a, v(u(c))+8)) = b(k)
		l = 0
		n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
		o = h & n
		*B(p.Add(a, u(c))) = b(o)
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		r = q&-4 + 6
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(r))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if s&1 == l {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = c
		}
	}
	m.G0 = d + 16
	return c
}
func Fn62069(m *base.Module) {
	var n u
	a := m.M
	var e, d, o, f, q, r, g, b, h, k i
	var c, l j
	_ = o
	e = 0
	for {
		n++
		if n&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18642268), 4)))))
		if d == 0 {
		} else {
			o = 68
			f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			g = q + r*704
			if u(g) <= u(f) {
			} else {
				b = f
				for {
					c = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+632)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+624)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+648)), 0, 8))) = c
					l = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+640)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(b+408)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+416)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+424)), 0, 8))) = l
					base.MemoryFill(m, b+432, i(0), i(192))
					h = b + 704
					if u(h) < u(g) {
						b = h
						continue
					}
					break
					break
				}
			}
		}
		k = e + 1
		if k != 1024 {
			e = k
			continue
		}
		break
		break
	}
	return
}
func Fn62103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var c j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*J(p.Add(a, u(b))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 112, 16044356, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, 16044356, l1, e, b+8, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 4)))
	n = *I(p.Add(a, k[31]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i, i))(m, 16044356, l1+100, l, b+8, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 456, 4)))
	s = *I(p.Add(a, k[31]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	m.T0[t].(func(*base.Module, i, i, i, i, i))(m, 16044356, l1+360, r, b+8, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *I(p.Add(a, v(u(b))+8))
		m.G0 = b + 16
		return x
	}
a:
	return 0
}
func Fn62673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, o, h, j, c, d, q, r, s, e, t, k, l, w, n i
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if 5564 < u(g+-1) {
		h = f
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 18667152, 4)))
	h = o*24 + 14892656
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if j == 0 {
		goto c
	}
	c = j
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = q
f:
	l = k & 65535
	if 6 < u(l) {
		goto a
	}
	Fn63372(m, l0+24, l, c, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != 0 {
		c = n
		d = d + 4
		goto d
	}
c:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(e)>>3))), 0, 1))))
	if i(u(t)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	k = e
	goto f
g:
	return 0
}
func Fn63051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, q, c, h, e, j, r, s, d, t, f, k, l, w, n i
	var x, y, z, b i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if g == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, q, l1, g)
b:
	c = 134
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050360, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(h)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		b = c
		goto a
	}
	j = h & 255
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(r) <= u(j) {
		b = c
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	d = s + j*3904
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if t&3 != 2 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050364, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3344, 4)))
	if k != 0 {
		goto c
	}
	if f != 0 {
		b = c
		goto a
	}
	l = 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3348, 4)))
	n = w + l*1456
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	if x == 0 {
		b = c
		goto a
	}
	y = Fn63050(m, l0, d, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	b = y
a:
	return b
c:
	if u(k) <= u(f) {
		b = c
		goto a
	}
	l = f
	goto d
e:
	return 0
}
func Fn63112(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c i
	var d j
	a = Fn9012(m, 992)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 976, 4))) = c
	d = 0
	*J(p.Add(b, v(u(a))+968)) = d
	*I(p.Add(b, v(u(a))+960)) = c
	*I(p.Add(b, v(u(a))+880)) = c
	*I(p.Add(b, v(u(a))+812)) = c
	*I(p.Add(b, v(u(a))+296)) = c
	*J(p.Add(b, v(u(a))+60)) = d
	*I(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15046580
	*J(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, v(u(a))+8)) = a + 984
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
	base.MemoryFill(m, a+72, i(0), i(33))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 984, 8))) = 0
	*I(p.Add(b, u(a))) = 11558352
	*I(p.Add(b, v(u(a))+12)) = 18715096
	return a
}
func Fn63266(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var ao, e, E, F, G, h, H, t, J, j, ap, l, aq, ar, K, L i
	var N, as, at, O, w, n, au, av, P, Q, R, S, aw, T, x, c i
	var V, ax, ay, az, aA, aB, W, g, y, b, aC, aD, X, Y, o, z i
	var aE, aF, aG, Z, aa, aH, aI, ab, aJ, aK, aL, aM, ac, f, aN, ad i
	var A, ae, q, aO, r, aP, aQ, af, ag, ah, aR, aS, ai, B, s, aT i
	var aU, aj, ak, al, am, aV, an, C, D i
	_, _, _ = aq, aB, aP
	ao = m.G0
	e = ao - 16
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4)))
	*I(p.Add(a, v(u(l0))+548)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = E
	F = 18548520
	*I(p.Add(a, v(u(e))+8)) = F
	G = 137
	h = e + 12
	H = l0 + 548
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 16777215 < u(t) {
		goto b
	}
	J = t & 4095
	j = i(u(t) >> 12)
j:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	ap = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+j<<2, i(0), 4)))))
	if l == ap {
		goto b
	}
	aq = 68
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	K = 704
	L = J * K
	N = ar + L
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	O = as + at*K
	if u(O) <= u(N) {
		goto f
	}
	w = L
	n = N
k:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if au&3 != 2 {
		goto l
	}
	av = base.I32_div_s(w, i(704))
	P = av + j<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = P
	T = P + 1
	x = n
m:
	*I(p.Add(a, u(h))) = T
	if x == 0 {
		D = G
		goto g
	}
	c = x
n:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = m.T0[ay].(func(*base.Module, i, i) i)(m, V, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	if az == 0 {
		goto h
	}
	aB = 0
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	g = 134
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4)))
	if u(b) < u(y) {
		f = g
		goto a
	}
	aC = *I(p.Add(a, k[32]))
	if u(y+aC*320) <= u(b) {
		f = g
		goto a
	}
	aD = base.I32_rem_u_s(b-y, i(320))
	if b == 0 {
		f = g
		goto a
	}
	if aD != 0 {
		f = g
		goto a
	}
	X = l0 + 20
	Y = c + 24
	if X == Y {
		goto c
	}
	o = *I(p.Add(a, v(u(c))+536))
	if 511 < u(o+-1) {
		goto p
	}
	*I(p.Add(a, v(u(l0))+532)) = o
	if o == 0 {
		goto c
	}
	base.MemoryCopy(m, X, Y, o)
c:
	z = b + 24
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if aE != 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+536)) = z
i:
	ab = 128
r:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z+ab)), 0, 4)))
	*I(p.Add(a, v(u(l0))+540)) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4)))
	*I(p.Add(a, v(u(l0))+544)) = aK
	if W&3 != 2 {
		f = g
		goto a
	}
	aL = 0
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if W == aM {
		goto s
	}
	ac = 134
t:
	f = ac
a:
	if f != 0 {
		goto h
	}
	aN = *I(p.Add(a, v(u(l0))+548))
	*I(p.Add(a, v(u(l0))+552)) = aN + 1
	D = 0
g:
	m.G0 = e + 16
	return D
b:
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(8), 4)))))
	T = aw
	x = 0
	goto m
f:
	S = j + 1
	if S != 4096 {
		J = 0
		j = S
		goto j
	}
	goto b
l:
	Q = 704
	R = n + Q
	if u(R) < u(O) {
		w = w + Q
		n = R
		goto k
	}
	goto f
u:
	D = G
	goto g
h:
	ad = *I(p.Add(a, v(u(e))+8))
	A = *I(p.Add(a, u(h)))
	if 16777215 < u(A) {
		goto d
	}
	ae = A & 4095
	q = i(u(A) >> 12)
v:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	aO = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad+148+q<<2, i(0), 4)))))
	if r == aO {
		goto d
	}
	aP = 68
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	af = 704
	ag = ae * af
	ah = aQ + ag
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	ai = aR + aS*af
	if u(ai) <= u(ah) {
		goto e
	}
	B = ag
	s = ah
w:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if aT&3 != 2 {
		goto x
	}
	aU = base.I32_div_s(B, i(704))
	aj = aU + q<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aj
	an = aj + 1
	C = s
y:
	*I(p.Add(a, u(h))) = an
	if C != 0 {
		c = C
		goto n
	}
	goto u
o:
	return 0
p:
	*I(p.Add(a, v(u(l0))+532)) = 0
	goto c
q:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	aG = Fn27273(m)
	a = m.M
	Z = *I(p.Add(a, v(u(b))+156))
	if u(aG+-1) < u(aF) {
		goto z
	}
	aa = z
A:
	*I(p.Add(a, v(u(l0))+536)) = aa
	if Z == 0 {
		goto i
	}
	aH = *I(p.Add(a, v(u(b))+164))
	aI = Fn27273(m)
	a = m.M
	if u(aI+-1) < u(aH) {
		ab = 136
		goto r
	}
	goto i
z:
	aa = Z
	goto A
s:
	ac = aL
	goto t
d:
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad, i(8), 4)))))
	an = aV
	C = 0
	goto y
e:
	am = q + 1
	if am != 4096 {
		ae = 0
		q = am
		goto v
	}
	goto d
x:
	ak = 704
	al = s + ak
	if u(al) < u(ai) {
		B = B + ak
		s = al
		goto w
	}
	goto e
	goto e
}
func Fn63300(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var ap, e, F, G, H, h, K, w, L, l, aq, n, ar, as, N, O i
	var P, at, au, Q, x, o, av, aw, R, S, T, V, ax, W, y, b i
	var X, ay, az, aA, aB, aC, Y, g, z, c, aD, aE, q, Z, A, aF i
	var aG, aH, aa, ab, aI, aJ, ac, aK, aL, aM, aN, ad, f, aO, ae, B i
	var af, r, aP, s, aQ, aR, ag, ah, ai, aS, aT, aj, C, t, aU, aV i
	var ak, al, am, an, aW, ao, D, E i
	var aX j
	_, _, _ = ar, aC, aQ
	ap = m.G0
	e = ap - 16
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 756, 4)))
	*I(p.Add(a, v(u(l0))+752)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = F
	G = 18548520
	*I(p.Add(a, v(u(e))+8)) = G
	H = 137
	h = e + 12
	K = l0 + 752
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 16777215 < u(w) {
		goto b
	}
	L = w & 4095
	l = i(u(w) >> 12)
j:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	aq = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+l<<2, i(0), 4)))))
	if n == aq {
		goto b
	}
	ar = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	N = 704
	O = L * N
	P = as + O
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	Q = at + au*N
	if u(Q) <= u(P) {
		goto f
	}
	x = O
	o = P
k:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if av&3 != 2 {
		goto l
	}
	aw = base.I32_div_s(x, i(704))
	R = aw + l<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = R
	W = R + 1
	y = o
m:
	*I(p.Add(a, u(h))) = W
	if y == 0 {
		E = H
		goto g
	}
	b = y
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 760, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, X, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	if aA == 0 {
		goto h
	}
	aC = 0
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	g = 134
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if u(c) < u(z) {
		f = g
		goto a
	}
	aD = *I(p.Add(a, k[32]))
	if u(z+aD*320) <= u(c) {
		f = g
		goto a
	}
	aE = base.I32_rem_u_s(c-z, i(320))
	if c == 0 {
		f = g
		goto a
	}
	if aE != 0 {
		f = g
		goto a
	}
	if l0 == b {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+536))
	if 511 < u(q+-1) {
		goto p
	}
	*I(p.Add(a, v(u(l0))+536)) = q
	if q == 0 {
		goto c
	}
	Z = 24
	base.MemoryCopy(m, l0+Z, b+Z, q)
c:
	A = c + 24
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if aF != 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+540)) = A
i:
	ac = 128
r:
	aX = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+552)) = aX
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A+ac)), 0, 4)))
	*I(p.Add(a, v(u(l0))+544)) = aK
	aL = *I(p.Add(a, v(u(l0))+12))
	Fn63281(m, l0+560, aL, b+552)
	a = m.M
	if Y&3 != 2 {
		f = g
		goto a
	}
	aM = 0
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if Y == aN {
		goto s
	}
	ad = 134
t:
	f = ad
a:
	if f != 0 {
		goto h
	}
	aO = *I(p.Add(a, v(u(l0))+752))
	*I(p.Add(a, v(u(l0))+756)) = aO + 1
	E = 0
g:
	m.G0 = e + 16
	return E
b:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(8), 4)))))
	W = ax
	y = 0
	goto m
f:
	V = l + 1
	if V != 4096 {
		L = 0
		l = V
		goto j
	}
	goto b
l:
	S = 704
	T = o + S
	if u(T) < u(Q) {
		x = x + S
		o = T
		goto k
	}
	goto f
u:
	E = H
	goto g
h:
	ae = *I(p.Add(a, v(u(e))+8))
	B = *I(p.Add(a, u(h)))
	if 16777215 < u(B) {
		goto d
	}
	af = B & 4095
	r = i(u(B) >> 12)
v:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	aP = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae+148+r<<2, i(0), 4)))))
	if s == aP {
		goto d
	}
	aQ = 68
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	ag = 704
	ah = af * ag
	ai = aR + ah
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(72), 4)))))
	aj = aS + aT*ag
	if u(aj) <= u(ai) {
		goto e
	}
	C = ah
	t = ai
w:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4)))))
	if aU&3 != 2 {
		goto x
	}
	aV = base.I32_div_s(C, i(704))
	ak = aV + r<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = ak
	ao = ak + 1
	D = t
y:
	*I(p.Add(a, u(h))) = ao
	if D != 0 {
		b = D
		goto n
	}
	goto u
o:
	return 0
p:
	*I(p.Add(a, v(u(l0))+536)) = 0
	goto c
q:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aH = Fn27273(m)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+156))
	if u(aH+-1) < u(aG) {
		goto z
	}
	ab = A
A:
	*I(p.Add(a, v(u(l0))+540)) = ab
	if aa == 0 {
		goto i
	}
	aI = *I(p.Add(a, v(u(c))+164))
	aJ = Fn27273(m)
	a = m.M
	if u(aJ+-1) < u(aI) {
		ac = 136
		goto r
	}
	goto i
z:
	ab = aa
	goto A
s:
	ad = aM
	goto t
d:
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(8), 4)))))
	ao = aW
	D = 0
	goto y
e:
	an = r + 1
	if an != 4096 {
		af = 0
		r = an
		goto v
	}
	goto d
x:
	al = 704
	am = t + al
	if u(am) < u(aj) {
		C = C + al
		t = am
		goto w
	}
	goto e
	goto e
}
func Fn63355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, s, c, t, d, w, e, k, f, l, n, g, o, q, h, r i
	var x, y i
	_ = w
	j = 0
	s = m.G0
	c = s - 1056
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = j
	if l0 == j {
		goto a
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18699064), 4)))))
	if t != 0 {
		goto a
	}
	d = c + 16
	w = Fn9466(m, d, l0, 1024)
	a = m.M
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 1))) = b(e)
	k = i(*B(p.Add(a, u(d))))
	if k == e {
		h = e
		goto b
	}
	f = d
	l = 0
	n = k
c:
	if n&255 == 47 {
		goto d
	}
	g = l
e:
	o = f + 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q != 0 {
		f = o
		l = g
		n = q
		goto c
	}
	h = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	if h != 0 {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, u(c))) = d + r
	x = Fn9423(m, l2, l3, 493840, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	*I(p.Add(a, u(l4))) = x
a:
	m.G0 = c + 1056
	return
d:
	g = f
	goto e
f:
	r = h - d + 1
	goto g
h:
	return
}
func Fn63492(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var aa, c, x, y, z, d, A, l, B, e, ab, f, ac, ad, C, D i
	var E, ae, af, F, n, g, ag, G, H, J, K, ah, L, o, q, N i
	var ai, aj, ak, al, am, an, ao, O, r, P, h, ap, j, aq, ar, Q i
	var R, S, as, at, T, s, k, au, V, W, X, Y, av, Z, t, w i
	_, _ = ac, aq
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	*I(p.Add(a, v(u(l0))+712)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 18570564
	*I(p.Add(a, v(u(c))+8)) = y
	z = 137
	d = c + 12
	A = l0 + 712
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 1048575 < u(l) {
		goto a
	}
	B = l & 1023
	e = i(u(l) >> 10)
h:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ab = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18570712+e<<2, i(0), 4)))))
	if f == ab {
		goto a
	}
	ac = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = 9
	D = B << (uint(C) % 32)
	E = ad + D
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	F = ae + af<<(uint(C)%32)
	if u(F) <= u(E) {
		goto d
	}
	n = D
	g = E
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if ag&3 != 2 {
		goto j
	}
	G = n>>9 + e<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = G
	L = G + 1
	o = g
k:
	*I(p.Add(a, u(d))) = L
	if o == 0 {
		w = z
		goto e
	}
	q = o
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 720, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, N, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	if ak == 0 {
		goto g
	}
	am = Fn63489(m, l0, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	if am != 0 {
		goto g
	}
	ao = *I(p.Add(a, v(u(l0))+712))
	*I(p.Add(a, v(u(l0))+716)) = ao + 1
	w = 0
e:
	m.G0 = c + 16
	return w
a:
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4)))))
	L = ah
	o = 0
	goto k
d:
	K = e + 1
	if K != 1024 {
		B = 0
		e = K
		goto h
	}
	goto a
j:
	H = 512
	J = g + H
	if u(J) < u(F) {
		n = n + H
		g = J
		goto i
	}
	goto d
m:
	w = z
	goto e
g:
	O = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, u(d)))
	if 1048575 < u(r) {
		goto b
	}
	P = r & 1023
	h = i(u(r) >> 10)
n:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ap = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+148+h<<2, i(0), 4)))))
	if j == ap {
		goto b
	}
	aq = 68
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	Q = 9
	R = P << (uint(Q) % 32)
	S = ar + R
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	T = as + at<<(uint(Q)%32)
	if u(T) <= u(S) {
		goto c
	}
	s = R
	k = S
o:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if au&3 != 2 {
		goto p
	}
	V = s>>9 + h<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = V
	Z = V + 1
	t = k
q:
	*I(p.Add(a, u(d))) = Z
	if t != 0 {
		q = t
		goto l
	}
	goto m
f:
	return 0
b:
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(8), 4)))))
	Z = av
	t = 0
	goto q
c:
	Y = h + 1
	if Y != 1024 {
		P = 0
		h = Y
		goto n
	}
	goto b
p:
	W = 512
	X = k + W
	if u(X) < u(T) {
		s = s + W
		k = X
		goto o
	}
	goto c
	goto c
}
func Fn63568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, k, H, d, J, l, n, e, K, b, f, L, N, O, o i
	var q, P, Q, r, R, S, T, V, s, W, X, Y, t, w, Z, x i
	var g, y, z, aa, A, h, C, j, ab, D, ac, E, ad, c i
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if F != 1 {
		c = 137
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if k == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, H, l1, k)
d:
	d = 134
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	switch J + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = d
	}
a:
	return c
b:
	c = 0
	goto a
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if j == 0 {
		c = d
		goto a
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(ab) < u(j) {
		c = d
		goto a
	}
	D = 0
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(18701436), 4)))))
	E = ac + j*192 + -192
	if E == D {
		c = d
		goto a
	}
	Fn63567(m, l0, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if l == 0 {
		c = d
		goto a
	}
	n = l + -1
	if n == 79 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11541360, 4)))
	K = m.G0
	b = K - 64
	m.G0 = b
	f = e + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	if L != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = f
c:
	r = 128
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 4)))
	*I(p.Add(a, v(u(l0))+24)) = R
	base.MemoryFill(m, b+8, i(0), i(56))
	Fn61605(m, e+192, b+8)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	T = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(b))+12))
	s = T - V
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = S + s
	W = *I(p.Add(a, v(u(b))+32))
	X = *I(p.Add(a, v(u(b))+16))
	Y = *I(p.Add(a, v(u(b))+20))
	t = X - Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = W + t
	w = *I(p.Add(a, v(u(b))+36))
	Z = *I(p.Add(a, v(u(b))+44))
	x = w - Z
	if u(w) < u(x) {
		goto j
	}
	g = x
k:
	*I(p.Add(a, v(u(b))+36)) = g
	y = t - g
	*I(p.Add(a, v(u(b))+56)) = y
	z = *I(p.Add(a, v(u(b))+28))
	aa = *I(p.Add(a, v(u(b))+40))
	A = z - aa
	if u(z) < u(A) {
		goto l
	}
	h = A
m:
	*I(p.Add(a, v(u(b))+28)) = h
	C = s - h
	*I(p.Add(a, v(u(b))+48)) = C
	if -1 < C {
		goto n
	}
	*I(p.Add(a, v(u(b))+48)) = 0
n:
	if -1 < y {
		goto o
	}
	*I(p.Add(a, v(u(b))+56)) = 0
o:
	base.MemoryCopy(m, l0+28, b+8, i(56))
	m.G0 = b + 64
	goto b
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4)))
	O = Fn27273(m)
	a = m.M
	o = *I(p.Add(a, v(u(e))+156))
	if u(O+-1) < u(N) {
		goto p
	}
	q = f
q:
	*I(p.Add(a, v(u(l0))+20)) = q
	if o == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(e))+164))
	Q = Fn27273(m)
	a = m.M
	if u(Q+-1) < u(P) {
		r = 136
		goto i
	}
	goto c
p:
	q = o
	goto q
j:
	g = 0
	goto k
l:
	h = 0
	goto m
g:
	return 0
}
func Fn63583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, w, k, l, d, n, o, e, x, y i
	var h, q, r, f, s, z, g j
	_ = y
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	c = l0 + 24
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(w)
	k = l0 + 28
	l = l1 + 16
	if k == l {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
	if 191 < u(d+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, k, l, d)
a:
	n = l0 + 224
	o = l1 + 212
	if n == o {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	if 191 < u(e+-1) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4))) = e
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, n, o, e)
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 624, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = h
	if h == 0 {
		goto c
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 640, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 8)))
	if v(r) < v(q) {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+12))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 8))) = f * r
	*J(p.Add(a, v(u(l0))+440)) = f * q
	s = *J(p.Add(a, v(u(l1))+632))
	*J(p.Add(a, v(u(l0))+432)) = f * s
	z = base.I64_div_u_s(s, h)
	*J(p.Add(a, v(u(l0))+448)) = f * z
f:
	if t&3 != 2 {
		goto g
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
g:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = 0
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4))) = 0
	goto b
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = g
	goto f
}
func Fn63895(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var am, d, A, B, C, e, D, r, E, f, an, g, ao, ap, F, G i
	var H, aq, ar, J, s, h, as, K, L, N, O, at, P, t, b, Q i
	var au, av, aw, ax, R, S, T, V, j, W, k, X, Y, l, ay, az i
	var Z, aa, aA, ab, w, ac, n, aB, o, aC, aD, ad, ae, af, aE, aF i
	var ag, x, q, aG, ah, ai, aj, ak, aH, al, y, z i
	_, _ = ao, aC
	am = m.G0
	d = am - 16
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	*I(p.Add(a, v(u(l0))+488)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = A
	B = 18528096
	*I(p.Add(a, v(u(d))+8)) = B
	C = 137
	e = d + 12
	D = l0 + 488
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 131071 < u(r) {
		goto a
	}
	E = r & 127
	f = i(u(r) >> 7)
j:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	an = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18528244+f<<2, i(0), 4)))))
	if g == an {
		goto a
	}
	ao = 68
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	F = 9
	G = E << (uint(F) % 32)
	H = ap + G
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	J = aq + ar<<(uint(F)%32)
	if u(J) <= u(H) {
		goto g
	}
	s = G
	h = H
k:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if as&3 != 2 {
		goto l
	}
	K = s>>9 + f<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = K
	P = K + 1
	t = h
m:
	*I(p.Add(a, u(e))) = P
	if t == 0 {
		z = C
		goto h
	}
	b = t
n:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, Q, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto o
	}
	if aw == 0 {
		goto i
	}
	R = l0 + 20
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	T = l0 + 280
	V = b + 4
	if T == V {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if 95 < u(j+-1) {
		goto p
	}
	*I(p.Add(a, v(u(l0))+376)) = j
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, T, V, j)
b:
	W = b + 104
	if R == W {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 4)))
	if 254 < u(k+-1) {
		goto q
	}
	*I(p.Add(a, v(u(l0))+276)) = k
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, R, W, k)
c:
	X = l0 + 380
	Y = b + 364
	if X == Y {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 460, 4)))
	if 95 < u(l+-1) {
		goto r
	}
	*I(p.Add(a, v(u(l0))+476)) = l
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, X, Y, l)
d:
	*I(p.Add(a, v(u(l0))+484)) = b + 465
	*I(p.Add(a, v(u(l0))+480)) = b + 464
	if S&3 != 2 {
		aa = 134
		goto s
	}
	ay = 0
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if S == az {
		goto t
	}
	Z = 134
u:
	aa = Z
s:
	if aa != 0 {
		goto i
	}
	aA = *I(p.Add(a, v(u(l0))+488))
	*I(p.Add(a, v(u(l0))+492)) = aA + 1
	z = 0
h:
	m.G0 = d + 16
	return z
a:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, B, i(8), 4)))))
	P = at
	t = 0
	goto m
g:
	O = f + 1
	if O != 1024 {
		E = 0
		f = O
		goto j
	}
	goto a
l:
	L = 512
	N = h + L
	if u(N) < u(J) {
		s = s + L
		h = N
		goto k
	}
	goto g
v:
	z = C
	goto h
i:
	ab = *I(p.Add(a, v(u(d))+8))
	w = *I(p.Add(a, u(e)))
	if 131071 < u(w) {
		goto e
	}
	ac = w & 127
	n = i(u(w) >> 7)
w:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aB = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab+148+n<<2, i(0), 4)))))
	if o == aB {
		goto e
	}
	aC = 68
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	ad = 9
	ae = ac << (uint(ad) % 32)
	af = aD + ae
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	ag = aE + aF<<(uint(ad)%32)
	if u(ag) <= u(af) {
		goto f
	}
	x = ae
	q = af
x:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if aG&3 != 2 {
		goto y
	}
	ah = x>>9 + n<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ah
	al = ah + 1
	y = q
z:
	*I(p.Add(a, u(e))) = al
	if y != 0 {
		b = y
		goto n
	}
	goto v
o:
	return 0
p:
	*I(p.Add(a, v(u(l0))+376)) = 0
	goto b
q:
	*I(p.Add(a, v(u(l0))+276)) = 0
	goto c
r:
	*I(p.Add(a, v(u(l0))+476)) = 0
	goto d
t:
	Z = ay
	goto u
e:
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(8), 4)))))
	al = aH
	y = 0
	goto z
f:
	ak = n + 1
	if ak != 1024 {
		ac = 0
		n = ak
		goto w
	}
	goto e
y:
	ai = 512
	aj = q + ai
	if u(aj) < u(ag) {
		x = x + ai
		q = aj
		goto x
	}
	goto f
	goto f
}
func Fn63911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, e, q, r, s, f, t, l, n, w, x, y, z, A, C i
	var D, E, F, G, K, L, g, N, O, o i
	var d, P, Q j
	_ = A
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == 0 {
		goto c
	}
	c = k
	e = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = q
f:
	switch l & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o != 0 {
		c = o
		e = e + 4
		goto d
	}
c:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(f)>>3))), 0, 1))))
	if i(u(t)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	l = f
	goto f
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 0 {
		goto i
	}
	d = 2
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch G + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 7:
		goto o
	}
a:
	goto b
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
	return 0
i:
	d = 1
	goto j
o:
	O = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = d
	goto a
n:
	N = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = u(d)
	goto a
m:
	g = *I(p.Add(a, v(u(c))+4))
	P = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(P)
	Q = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(Q)
	*B(p.Add(a, u(g))) = b(d)
	goto a
l:
	L = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(d)
	goto a
k:
	K = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(d)
	goto a
}
func Fn63912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, A, q, C, D, h, e, k, E, F, c, G, r, l, K, L i
	var N, s, O, n, f, P, t, Q, R, w, g, S, x, y i
	var T, V, W, X, Y, Z, z, d j
	_ = P
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if o != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = A
e:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if K != 1 {
		s = l
		goto f
	}
	Fn61896(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+20))
	s = N
f:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 13, 1))))
	if O != 1 {
		goto h
	}
	n = 0
i:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n<<2, i(18574988), 4)))))
	if f == 0 {
		goto b
	}
	P = 68
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	w = Q + R*3904
	if u(w) <= u(t) {
		goto b
	}
	g = t
j:
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+464, i(0), 4)))))
	if S&3 != 2 {
		goto k
	}
	Fn61819(m, g)
	a = m.M
k:
	x = g + 3904
	if u(x) < u(w) {
		g = x
		goto j
	}
b:
	y = n + 1
	if y != 256 {
		n = y
		goto i
	}
h:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	h = l4 + 4
	e = o
l:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 2))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(u(k)>>3))), 0, 1))))
	if i(u(E)>>(uint(k&7)%32))&1 == 0 {
		goto c
	}
	if k == 1 {
		goto m
	}
	return 131
n:
	l = q
	goto e
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		h = h + 4
		e = r
		goto l
	}
	goto n
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	c = *I(p.Add(a, v(u(e))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	switch G + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
		z = 0
	case 7:
		goto s
	}
t:
	d = z
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(base.B2i32(base.I32_wrap_i64(d) == 1))
	goto c
s:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	z = Z
	goto t
r:
	Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	d = Y
	goto a
q:
	W = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	X = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = W | X<<16
	goto a
p:
	V = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	d = V
	goto a
o:
	T = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	d = T
	goto a
g:
	return 0
}
func Fn63941(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, x, d, g, y, l, n, z, c, o, q, h, r, k, A, s i
	var t, C, D, E, w, e i
	var F, G j
	f = 137
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if x != 1 {
		e = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	*I(p.Add(a, v(u(l0))+48)) = d
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699140, 4)))
	if u(g) <= u(d+-1) {
		e = f
		goto a
	}
	y = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4)))
	n = l + d<<8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+-60)), 0, 4)))
	if z == y {
		e = f
		goto a
	}
	c = n + -256
	if c == 0 {
		e = f
		goto a
	}
	o = d + 1
	if u(o) < u(g) {
		goto c
	}
	q = o
d:
	h = d<<8 + l + 196
	r = d
e:
	k = r + 1
	if u(k) < u(g) {
		goto f
	}
	s = q
g:
	*I(p.Add(a, v(u(l0))+52)) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4)))))
	*I(p.Add(a, v(u(l0))+20)) = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
	*I(p.Add(a, v(u(l0))+24)) = C
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8)))
	*J(p.Add(a, v(u(l0))+28)) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 8)))
	*J(p.Add(a, v(u(l0))+36)) = G
	D = i(*B(p.Add(a, v(u(c))+4)))
	*B(p.Add(a, v(u(l0))+44)) = b(D)
	if t&3 != 2 {
		w = 1
		goto h
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4)))))
	w = base.B2i32(t != E)
h:
	e = w
a:
	return e
c:
	q = g
	goto d
b:
	s = k
	goto g
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 0 {
		h = h + 256
		r = k
		goto e
	}
	goto b
	goto b
}
func Fn63956(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, c, f, x, k, l, y, b, n, o, g, q, h, z, r i
	var s, A, C, D, t, d i
	var E, F, G, H j
	e = 137
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if w != 1 {
		d = e
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+64)) = c
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18699148, 4)))
	if u(f) <= u(c+-1) {
		d = e
		goto a
	}
	x = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4)))
	l = k + c<<8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+-40)), 0, 4)))
	if y == x {
		d = e
		goto a
	}
	b = l + -256
	if b == 0 {
		d = e
		goto a
	}
	n = c + 1
	if u(n) < u(f) {
		goto c
	}
	o = n
d:
	g = c<<8 + k + 216
	q = c
e:
	h = q + 1
	if u(h) < u(f) {
		goto f
	}
	r = o
g:
	*I(p.Add(a, v(u(l0))+68)) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 8)))
	*J(p.Add(a, v(u(l0))+52)) = E
	*I(p.Add(a, v(u(l0))+20)) = b
	A = *I(p.Add(a, v(u(b))+176))
	*I(p.Add(a, v(u(l0))+24)) = A
	F = *J(p.Add(a, v(u(b))+180))
	*J(p.Add(a, v(u(l0))+28)) = F
	G = *J(p.Add(a, v(u(b))+188))
	*J(p.Add(a, v(u(l0))+36)) = G
	H = *J(p.Add(a, v(u(b))+196))
	*J(p.Add(a, v(u(l0))+44)) = H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4)))
	*I(p.Add(a, v(u(l0))+60)) = C
	if s&3 != 2 {
		t = 1
		goto h
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4)))))
	t = base.B2i32(s != D)
h:
	d = t
a:
	return d
c:
	o = f
	goto d
b:
	r = h
	goto g
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z == 0 {
		g = g + 256
		q = h
		goto e
	}
	goto b
	goto b
}
func Fn64044(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var an, e, E, F, G, h, H, t, K, l, ao, n, ap, aq, L, N i
	var O, ar, as, P, w, o, at, au, Q, R, S, T, av, V, x, d i
	var W, aw, ax, ay, az, X, g, y, b, aA, aB, z, aC, aD, aE, Y i
	var Z, aF, aG, aa, aH, aI, aJ, ab, f, aK, ac, A, ad, q, aL, r i
	var aM, aN, ae, af, ag, aO, aP, ah, B, s, aQ, aR, ai, aj, ak, al i
	var aS, am, C, D i
	var aT j
	_, _ = ap, aM
	an = m.G0
	e = an - 16
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	*I(p.Add(a, v(u(l0))+232)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = E
	F = 18569360
	*I(p.Add(a, v(u(e))+8)) = F
	G = 137
	h = e + 12
	H = l0 + 232
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 65535 < u(t) {
		goto b
	}
	K = t & 255
	l = i(u(t) >> 8)
i:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	ao = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+l<<2, i(0), 4)))))
	if n == ao {
		goto b
	}
	ap = 68
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	L = 224
	N = K * L
	O = aq + N
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	P = ar + as*L
	if u(P) <= u(O) {
		goto e
	}
	w = N
	o = O
j:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+4, i(0), 4)))))
	if at&3 != 2 {
		goto k
	}
	au = base.I32_div_s(w, i(224))
	Q = au + l<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = Q
	V = Q + 1
	x = o
l:
	*I(p.Add(a, u(h))) = V
	if x == 0 {
		D = G
		goto f
	}
	d = x
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, W, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto n
	}
	if ay == 0 {
		goto g
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	g = 134
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if u(b) < u(y) {
		f = g
		goto a
	}
	aA = *I(p.Add(a, k[33]))
	if u(y+aA*320) <= u(b) {
		f = g
		goto a
	}
	aB = base.I32_rem_u_s(b-y, i(320))
	if b == 0 {
		f = g
		goto a
	}
	if aB != 0 {
		f = g
		goto a
	}
	z = b + 24
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if aC != 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+24)) = z
h:
	aa = 128
p:
	aT = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(l0))+32)) = aT
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z+aa)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = aH
	aI = *I(p.Add(a, v(u(l0))+12))
	Fn64026(m, l0+40, aI, d+96)
	a = m.M
	if X&3 != 2 {
		f = g
		goto a
	}
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if X == aJ {
		goto q
	}
	ab = 134
r:
	f = ab
a:
	if f != 0 {
		goto g
	}
	aK = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+236)) = aK + 1
	D = 0
f:
	m.G0 = e + 16
	return D
b:
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(8), 4)))))
	V = av
	x = 0
	goto l
e:
	T = l + 1
	if T != 256 {
		K = 0
		l = T
		goto i
	}
	goto b
k:
	R = 224
	S = o + R
	if u(S) < u(P) {
		w = w + R
		o = S
		goto j
	}
	goto e
s:
	D = G
	goto f
g:
	ac = *I(p.Add(a, v(u(e))+8))
	A = *I(p.Add(a, u(h)))
	if 65535 < u(A) {
		goto c
	}
	ad = A & 255
	q = i(u(A) >> 8)
t:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aL = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac+148+q<<2, i(0), 4)))))
	if r == aL {
		goto c
	}
	aM = 68
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	ae = 224
	af = ad * ae
	ag = aN + af
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	ah = aO + aP*ae
	if u(ah) <= u(ag) {
		goto d
	}
	B = af
	s = ag
u:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s+4, i(0), 4)))))
	if aQ&3 != 2 {
		goto v
	}
	aR = base.I32_div_s(B, i(224))
	ai = aR + q<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = ai
	am = ai + 1
	C = s
w:
	*I(p.Add(a, u(h))) = am
	if C != 0 {
		d = C
		goto m
	}
	goto s
n:
	return 0
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	aE = Fn27273(m)
	a = m.M
	Y = *I(p.Add(a, v(u(b))+156))
	if u(aE+-1) < u(aD) {
		goto x
	}
	Z = z
y:
	*I(p.Add(a, v(u(l0))+24)) = Z
	if Y == 0 {
		goto h
	}
	aF = *I(p.Add(a, v(u(b))+164))
	aG = Fn27273(m)
	a = m.M
	if u(aG+-1) < u(aF) {
		aa = 136
		goto p
	}
	goto h
x:
	Z = Y
	goto y
q:
	ab = 0
	goto r
c:
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(8), 4)))))
	am = aS
	C = 0
	goto w
d:
	al = q + 1
	if al != 256 {
		ad = 0
		q = al
		goto t
	}
	goto c
v:
	aj = 224
	ak = s + aj
	if u(ak) < u(ah) {
		B = B + aj
		s = ak
		goto u
	}
	goto d
	goto d
}
func Fn64154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, h, k, l, d, n, f, o, q, r, s, t, w, x i
	var y, z, A, g i
	var C j
	_, _ = t, z
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto b
	}
	b = e
	c = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = h
e:
	switch f & 65535 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 0 {
		b = g
		c = c + 4
		goto c
	}
b:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto e
g:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, b, C, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, o, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
h:
	return 0
}
func Fn64176(m *base.Module, l0 int32, l1 int32) int32 {
	var P u
	a := m.M
	var Q, n, y, R, z, b, T, A, f, j, o, V, k, W, C, X i
	var Y, Z, D, c, E, F, G, aa, H, q, r, J, ab, ac, g, s i
	var d, K, L, ad, N, t, w, O, ae, af, h, x, e, l i
	_ = W
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Q == 0 {
		goto j
	}
	n = l0 + 36
	y = 4
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if R != 1 {
		goto k
	}
	b = 1
h:
	T = *I(p.Add(a, v(u(n))+8))
	switch T {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
		A = 0
	}
q:
	f = A
c:
	if f == 0 {
		l = 0
		goto d
	}
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	o = 0
r:
	P++
	if P&8191 == 0 {
		base.SpinRelax()
	}
	V = 0
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+o, i(0), 4)))))
	if k == V {
		goto e
	}
	W = 68
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(72), 4)))))
	if u(j) < u(C) {
		goto e
	}
	if u(X+Y*704) <= u(j) {
		goto e
	}
	Z = base.I32_rem_u_s(j-C, i(704))
	if Z == 0 {
		c = j
		goto s
	}
e:
	D = o + 4
	if D != 16384 {
		o = D
		goto r
	}
	c = 0
s:
	if c != 0 {
		goto t
	}
	return 0
d:
	return l
k:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 13, 1))))
	if y < z {
		b = -1
		goto h
	}
	b = base.B2i32(z < y)
	goto h
o:
	A = base.B2i32(0 < b)
	goto q
p:
	f = i(u(b) >> 31)
	goto c
n:
	f = base.B2i32(b < 1)
	goto c
m:
	f = base.B2i32(-1 < b)
	goto c
l:
	f = base.B2i32(b == 0)
	goto c
t:
	E = *I(p.Add(a, v(u(l0))+4))
	if u(E) < 2 {
		goto i
	}
	F = 0
	G = c + 12
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	H = l0 + 65
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	r = i(*B(p.Add(a, v(u(l0))+64)))
	J = *I(p.Add(a, v(u(l0))+60))
	if J != 0 {
		goto u
	}
	if r != 0 {
		s = F & r
		goto f
	}
	if q == aa {
		goto v
	}
	d = 0
a:
	if d == 0 {
		l = F
		goto d
	}
	if E == 2 {
		goto i
	}
	K = 0
	L = c + 208
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4)))
	N = l0 + 405
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	w = i(*B(p.Add(a, v(u(l0))+404)))
	O = *I(p.Add(a, v(u(l0))+400))
	if O != 0 {
		goto w
	}
	if w != 0 {
		x = K & w
		goto g
	}
	if t == ad {
		goto x
	}
	e = 0
b:
	if e == 0 {
		l = K
		goto d
	}
i:
	l = 1
	goto d
f:
	d = s
	goto a
u:
	if r == 0 {
		goto y
	}
	g = 1
z:
	switch J + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
		s = 0
		goto f
	}
v:
	ab = Fn9479(m, G, H, q)
	a = m.M
	d = base.B2i32(ab == 0)
	goto a
y:
	ac = Fn9479(m, G, H, q)
	a = m.M
	g = ac
	goto z
C:
	s = base.B2i32(0 < g)
	goto f
D:
	d = i(u(g) >> 31)
	goto a
B:
	d = base.B2i32(g < 1)
	goto a
A:
	d = base.B2i32(-1 < g)
	goto a
g:
	e = x
	goto b
w:
	if w == 0 {
		goto E
	}
	h = 1
F:
	switch O + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
		x = 0
		goto g
	}
x:
	ae = Fn9479(m, L, N, t)
	a = m.M
	e = base.B2i32(ae == 0)
	goto b
E:
	af = Fn9479(m, L, N, t)
	a = m.M
	h = af
	goto F
I:
	x = base.B2i32(0 < h)
	goto g
J:
	e = i(u(h) >> 31)
	goto b
H:
	e = base.B2i32(h < 1)
	goto b
G:
	e = base.B2i32(-1 < h)
	goto b
}
func Fn64185(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var al, d, A, B, C, e, D, q, E, f, am, g, an, ao, F, G i
	var H, ap, aq, K, r, h, ar, as, L, N, O, P, at, Q, s, b i
	var R, au, av, aw, ax, S, t, ay, T, az, aA, V, aB, W, k, aC i
	var X, w, Y, l, aD, n, aE, aF, Z, aa, ab, aG, aH, ac, x, o i
	var aI, aJ, ad, ae, af, ag, aK, ah, y, z i
	var aL, ai, aM, aN, aj, ak, aO j
	_, _ = an, aE
	al = m.G0
	d = al - 16
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	*I(p.Add(a, v(u(l0))+456)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = A
	B = 18565084
	*I(p.Add(a, v(u(d))+8)) = B
	C = 137
	e = d + 12
	D = l0 + 456
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 1048575 < u(q) {
		goto a
	}
	E = q & 1023
	f = i(u(q) >> 10)
h:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	am = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18565232+f<<2, i(0), 4)))))
	if g == am {
		goto a
	}
	an = 68
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	F = 9216
	G = E * F
	H = ao + G
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	K = ap + aq*F
	if u(K) <= u(H) {
		goto e
	}
	r = G
	h = H
i:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h+8, i(0), 4)))))
	if ar&3 != 2 {
		goto j
	}
	as = base.I32_div_s(r, i(9216))
	L = as + f<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = L
	Q = L + 1
	s = h
k:
	*I(p.Add(a, u(e))) = Q
	if s == 0 {
		z = C
		goto f
	}
	b = s
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, R, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto m
	}
	if aw == 0 {
		goto g
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	t = 134
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	T = Fn61959(m, 18576044, ay)
	a = m.M
	if T == 0 {
		k = t
		goto b
	}
	az = Fn63360(m, l0+24, T)
	a = m.M
	if az != 0 {
		k = t
		goto b
	}
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(l0))+424)) = aL
	aA = *I(p.Add(a, v(u(b))+12))
	V = Fn61831(m, 18574840, aA)
	a = m.M
	if V != 0 {
		goto n
	}
	ai = 0
	aj = ai
	ak = ai
o:
	*J(p.Add(a, v(u(l0))+440)) = ak
	*J(p.Add(a, v(u(l0))+432)) = aj
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 9200, 8)))
	*J(p.Add(a, v(u(l0))+448)) = aO
	if S&3 != 2 {
		k = t
		goto b
	}
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if S == aB {
		goto p
	}
	W = 134
q:
	k = W
b:
	if k != 0 {
		goto g
	}
	aC = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+460)) = aC + 1
	z = 0
f:
	m.G0 = d + 16
	return z
a:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, B, i(8), 4)))))
	Q = at
	s = 0
	goto k
e:
	P = f + 1
	if P != 1024 {
		E = 0
		f = P
		goto h
	}
	goto a
j:
	N = 9216
	O = h + N
	if u(O) < u(K) {
		r = r + N
		h = O
		goto i
	}
	goto e
r:
	z = C
	goto f
g:
	X = *I(p.Add(a, v(u(d))+8))
	w = *I(p.Add(a, u(e)))
	if 1048575 < u(w) {
		goto c
	}
	Y = w & 1023
	l = i(u(w) >> 10)
s:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aD = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X+148+l<<2, i(0), 4)))))
	if n == aD {
		goto c
	}
	aE = 68
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	Z = 9216
	aa = Y * Z
	ab = aF + aa
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	ac = aG + aH*Z
	if u(ac) <= u(ab) {
		goto d
	}
	x = aa
	o = ab
t:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+8, i(0), 4)))))
	if aI&3 != 2 {
		goto u
	}
	aJ = base.I32_div_s(x, i(9216))
	ad = aJ + l<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ad
	ah = ad + 1
	y = o
v:
	*I(p.Add(a, u(e))) = ah
	if y != 0 {
		b = y
		goto l
	}
	goto r
m:
	return 0
n:
	aM = *J(p.Add(a, v(u(b))+16))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 504, 8)))
	aj = aN
	ak = aM
	goto o
p:
	W = 0
	goto q
c:
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(8), 4)))))
	ah = aK
	y = 0
	goto v
d:
	ag = l + 1
	if ag != 1024 {
		Y = 0
		l = ag
		goto s
	}
	goto c
u:
	ae = 9216
	af = o + ae
	if u(af) < u(ac) {
		x = x + ae
		o = af
		goto t
	}
	goto d
	goto d
}
func Fn64900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var r u
	a := m.M
	var s, f, t, g, w, x, y, z, A, h, j, C, D, E, F, G i
	var H, l, J, K, n, b, L, o, d, q, e, N, O, c i
	_, _, _ = x, A, O
	s = m.G0
	f = 17708308
	t = i(*B(p.Add(a, base.MemoryEA(m, 17708308, 0, 1))))
	if t&15 != 0 {
		goto d
	}
	g = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if w == g {
		goto e
	}
d:
	x = Fn9547(m, f, 0)
	a = m.M
e:
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770598, 1))))
	A = Fn9550(m, 17708308)
	a = m.M
	h = 1
	if z&h == y {
		c = h
		goto a
	}
	j = 1
	C = *I(p.Add(a, base.MemoryEA(m, 0, 23988116, 4)))
	D = Fn64897(m, C, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		c = j
		goto a
	}
	F = Fn9563(m, 23988144, 0)
	a = m.M
	G = *I(p.Add(a, k[34]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	l = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if F != 0 {
		c = l
		goto a
	}
	n = 23988144
f:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	o = 0
	d = b & 2147483647
	if d == 1 {
		goto g
	}
	q = b + -1
h:
	if d == 2147483647 {
		goto i
	}
	e = q
j:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(b), base.Ui32(e)))
	if b != N {
		goto f
	}
	if e != 0 {
		goto c
	}
	if L != 0 {
		goto k
	}
	if -1 < b {
		goto c
	}
k:
	O = Fn9368(m, n, d)
	a = m.M
c:
	c = l
a:
	return c
b:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	return 0
g:
	q = o
	goto h
i:
	e = o
	goto j
}
func Fn64986(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var h, b, d, e, k, l, f, n, o, q, r, s, t, w, x, g i
	var y, z, A, c i
	var B j
	_ = r
	h = m.G0
	b = h - 352
	m.G0 = b
	d = 1
	if l0 == 0 {
		c = d
		goto c
	}
	if 30 < u(l2) {
		goto d
	}
	e = 0
	k = Fn65636(m, l1, l2, e, b, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = k
e:
	y = Fn64982(m, l0, b, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = A + 1
	c = y
c:
	m.G0 = b + 352
	return c
d:
	f = 0
	n = Fn65639(m, l1, f, 342, b, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	g = n
	goto e
b:
	return 0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	if q != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	r = Fn9042(m, i(B))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn52473(m, 95242)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = d
	goto c
}
func Fn65061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, e, h, f, k, l, n, b, o, q, r, s, t, w i
	var x, y j
	_, _ = q, t
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l0
	d = Fn25539(m, l0+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 4))) = 0
	b = l1
d:
	*I(p.Add(a, v(u(l0))+12)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	*I(p.Add(a, v(u(b))+1024)) = d
	*I(p.Add(a, v(u(l0))+16)) = o
	q = Fn25475(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = Fn25468(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
c:
	e = Fn9012(m, 28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = Fn65045(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 4))) = f
		n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		b = n
		goto d
	}
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 28)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto b
}
func Fn65103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32 {
	c := m.M
	var h, j, a, g, e, f, k, l, n, o, q, r, d i
	_ = l
	h = l6
	j = m.G0
	a = j - 48
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 8))) = 2
	*B(p.Add(c, v(u(a))+36)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l4
	*I(p.Add(c, v(u(a))+24)) = l3
	*I(p.Add(c, v(u(a))+16)) = 0
	*J(p.Add(c, v(u(a))+8)) = 0
	g = base.I32_wrap_i64(l5)
	*I(p.Add(c, v(u(a))+32)) = g
	*I(p.Add(c, v(u(a))+20)) = l2
	e = 1
	if 838 < u(l2) {
		d = e
		goto a
	}
	if 59 < u(l3) {
		d = e
		goto a
	}
	if 59 < u(l4) {
		d = e
		goto a
	}
	if 999999 < u(g) {
		d = e
		goto a
	}
	f = Fn9798(m, 256)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	l = Fn19395(m, f, a+8, l7)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	o = Fn65102(m, l0, f, l1)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = o
a:
	m.G0 = a + 48
	return d
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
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
func Fn65120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32 {
	c := m.M
	var h, j, a, g, e, f, k, l, n, o, q, r, d i
	_ = l
	h = l5
	j = m.G0
	a = j - 48
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 8))) = 2
	*B(p.Add(c, v(u(a))+36)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l3
	*I(p.Add(c, v(u(a))+24)) = l2
	*I(p.Add(c, v(u(a))+16)) = 0
	*J(p.Add(c, v(u(a))+8)) = 0
	g = base.I32_wrap_i64(l4)
	*I(p.Add(c, v(u(a))+32)) = g
	*I(p.Add(c, v(u(a))+20)) = l1
	e = 1
	if 838 < u(l1) {
		d = e
		goto a
	}
	if 59 < u(l2) {
		d = e
		goto a
	}
	if 59 < u(l3) {
		d = e
		goto a
	}
	if 999999 < u(g) {
		d = e
		goto a
	}
	f = Fn9798(m, 256)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	l = Fn19395(m, f, a+8, l6)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	o = Fn65119(m, l0, f)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = o
a:
	m.G0 = a + 48
	return d
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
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
func Fn65138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var l, e, f, n, o, q, r, g, s, t, w, x, y, h, z, A i
	var d i
	var k, a j
	l = m.G0
	e = 1
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		d = e
		goto b
	}
	n = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(c, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		d = e
		goto b
	}
	g = Fn22759(m, f, l1)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if g == 0 {
		d = e
		goto b
	}
	w = Fn9471(m, l2, 87620)
	c = m.M
	if w != 0 {
		goto e
	}
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 106, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(x)
d:
	d = 0
b:
	return d
c:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
e:
	y = Fn9471(m, l2, 392301)
	c = m.M
	if y != 0 {
		goto g
	}
	h = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 98, 1))))
	switch h {
	case 0:
		k = 1
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	default:
	}
	switch h + -244 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	default:
	}
	k = 2097152
h:
	a = k
a:
	*J(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 8))) = a
	goto d
g:
	z = Fn9471(m, l2, 475096)
	c = m.M
	if z != 0 {
		d = e
		goto b
	}
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 107, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(A)
	goto d
N:
	a = 8589934592
	goto a
M:
	a = 4294967296
	goto a
L:
	a = 2147483648
	goto a
K:
	a = 1073741824
	goto a
J:
	a = 536870912
	goto a
I:
	a = 268435456
	goto a
H:
	a = 134217728
	goto a
G:
	a = 67108864
	goto a
F:
	a = 33554432
	goto a
E:
	a = 16777216
	goto a
D:
	a = 8388608
	goto a
C:
	a = 4194304
	goto a
B:
	a = 1048576
	goto a
A:
	a = 524288
	goto a
z:
	a = 262144
	goto a
y:
	a = 131072
	goto a
x:
	a = 65536
	goto a
w:
	a = 32768
	goto a
v:
	a = 16384
	goto a
u:
	a = 8192
	goto a
t:
	a = 4096
	goto a
s:
	a = 2048
	goto a
r:
	a = 1024
	goto a
q:
	a = 512
	goto a
p:
	a = 256
	goto a
o:
	a = 128
	goto a
n:
	a = 64
	goto a
m:
	a = 32
	goto a
l:
	a = 16
	goto a
k:
	a = 8
	goto a
j:
	a = 4
	goto a
i:
	a = 2
	goto a
}
func Fn65176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, e, c, k, f, l i
	var n, o j
	g = m.G0
	b = g - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*U(p.Add(a, v(u(b))+8)) = u(n)
	if 2 < u(l1) {
		goto b
	}
	o = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(l1<<4)) % 64))
	*H(p.Add(a, v(u(b))+12)) = h(o)
b:
	d = m.G4
	e = -1
c:
	c = Fn9072(m, b+8, 1, l2)
	a = m.M
	if -1 < c {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 27 {
		goto a
	}
	f = e + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f < l {
		e = f
		goto c
	}
a:
	m.G0 = b + 16
	return c
d:
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 73
	goto a
}
func Fn65371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, g, c, h, s, e, t, k i
	var w, x, y, f, d, z, l, n, A, C, o, q j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = l2
a:
	if b < 8 {
		goto b
	}
	g = b + -8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g+l1)), 0, 8)))
	if w == 2314885530818453536 {
		b = g
		goto a
	}
b:
	c = l1 + b
c:
	if u(c) <= u(l1) {
		goto d
	}
	h = c + -1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s == 32 {
		c = h
		goto c
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = l1
	f = x
	d = y
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	z = j(*B(p.Add(a, base.MemoryEA(m, v(u(r+t)), 0, 1))))
	l = (f+d&63)*z + d<<8 ^ d
	n = f + 3
	k = e + 1
	if u(k) < u(c+0) {
		e = k
		f = n
		d = l
		goto e
	}
	o = n
	q = l
f:
	*J(p.Add(a, u(l3))) = q
	*J(p.Add(a, u(l4))) = o
	return
d:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = A
	q = C
	goto f
}
func Fn65421(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l, n, o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 1 {
		b = 0
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch d + -1 {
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
a:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, u(l0))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = o
	Fn65418(m, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	b = 1
b:
	return b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 0
	*J(p.Add(a, v(u(l0))+100)) = 0
	h = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = h + 1
	goto a
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
	g = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = g + 1
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 0
	f = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l0))+104)) = f + 1
	goto a
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+108)) = e + 1
	goto a
g:
	return 0
}
func Fn65590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, g, W, y, d, e, n, h, o, z, A, C, r, D, s, E i
	var F, q, G, J, K, f, j, k, X, Y, L, N, c, Z, t, O i
	var aa, w, P, ab, Q, R, x, T, U, ac, l, ad i
	V = m.G0
	g = V - 16
	m.G0 = g
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if W == 0 {
		l = l1
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	e = l1
e:
	n = g + 12
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = h & 255
	if h < 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = o
	j = 1
c:
	if j == 0 {
		l = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(X) < u(k) {
		c = k
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y+i(u(k)>>6)&67108860)), 0, 4)))
	if L == 0 {
		c = k
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+k&255*12)), 0, 4)))
	*I(p.Add(a, v(u(g))+12)) = N
	c = N
d:
	if u(c) < 128 {
		Q = c
		R = 1
		goto g
	}
	if u(c) < 2048 {
		w = c
		P = 2
		goto h
	}
	if u(c) < 65536 {
		t = c
		O = 3
		goto i
	}
	if 2097151 < u(c) {
		x = 0
		goto j
	}
	Z = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(Z)
	t = i(u(c)>>6) | 65536
	O = 4
i:
	aa = t&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aa)
	w = i(u(t)>>6) | 2048
	P = O
h:
	ab = w&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(ab)
	Q = i(u(w)>>6) | 192
	R = P
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
	x = R
j:
	if x == 0 {
		l = d
		goto b
	}
	T = d + x
	U = e + j
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if ac != 0 {
		d = T
		e = U
		goto e
	}
	l = T
b:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ad)
	m.G0 = g + 16
	return l - l1
f:
	if 4294967263 < u(h) {
		goto k
	}
	z = 0
	if u(h) < 4294967234 {
		f = z
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if A&192 != 128 {
		f = z
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = A&63 | o<<6&1984
	j = 2
	goto c
a:
	j = f
	goto c
k:
	if 4294967279 < u(h) {
		goto l
	}
	C = 0
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	if r&49344 != 32896 {
		f = C
		goto a
	}
	D = o << 12 & 61440
	s = D | r<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = s | i(u(r)>>8)&63
	if u(s) < 2048 {
		f = C
		goto a
	}
	if u(D) < 57344 {
		goto m
	}
	E = 3
n:
	if 55295 < u(s) {
		goto o
	}
	F = 3
p:
	j = F
	goto c
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q&-1061109512 != -2139062032 {
		f = 0
		goto a
	}
	G = 4
	J = q<<(uint(G)%32)&258048 | o<<18&1835008
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = i(u(q)>>10)&4032 | i(u(q)>>24)&63 | J
	if u(J+-1114112) < 4293918720 {
		goto q
	}
	K = G
r:
	f = K
	goto a
m:
	E = 0
	goto n
o:
	F = E
	goto p
q:
	K = 0
	goto r
}
func Fn65593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, g, W, y, d, e, n, h, o, z, A, C, r, D, s, E i
	var F, q, G, J, K, f, j, k, X, Y, L, N, c, Z, t, O i
	var aa, w, P, ab, Q, R, x, T, U, ac, l, ad i
	V = m.G0
	g = V - 16
	m.G0 = g
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if W == 0 {
		l = l1
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	e = l1
e:
	n = g + 12
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = h & 255
	if h < 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = o
	j = 1
c:
	if j == 0 {
		l = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(X) < u(k) {
		c = k
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y+i(u(k)>>6)&67108860)), 0, 4)))
	if L == 0 {
		c = k
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+k&255*12)), 4, 4)))
	*I(p.Add(a, v(u(g))+12)) = N
	c = N
d:
	if u(c) < 128 {
		Q = c
		R = 1
		goto g
	}
	if u(c) < 2048 {
		w = c
		P = 2
		goto h
	}
	if u(c) < 65536 {
		t = c
		O = 3
		goto i
	}
	if 2097151 < u(c) {
		x = 0
		goto j
	}
	Z = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(Z)
	t = i(u(c)>>6) | 65536
	O = 4
i:
	aa = t&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aa)
	w = i(u(t)>>6) | 2048
	P = O
h:
	ab = w&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(ab)
	Q = i(u(w)>>6) | 192
	R = P
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
	x = R
j:
	if x == 0 {
		l = d
		goto b
	}
	T = d + x
	U = e + j
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if ac != 0 {
		d = T
		e = U
		goto e
	}
	l = T
b:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ad)
	m.G0 = g + 16
	return l - l1
f:
	if 4294967263 < u(h) {
		goto k
	}
	z = 0
	if u(h) < 4294967234 {
		f = z
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if A&192 != 128 {
		f = z
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = A&63 | o<<6&1984
	j = 2
	goto c
a:
	j = f
	goto c
k:
	if 4294967279 < u(h) {
		goto l
	}
	C = 0
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	if r&49344 != 32896 {
		f = C
		goto a
	}
	D = o << 12 & 61440
	s = D | r<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = s | i(u(r)>>8)&63
	if u(s) < 2048 {
		f = C
		goto a
	}
	if u(D) < 57344 {
		goto m
	}
	E = 3
n:
	if 55295 < u(s) {
		goto o
	}
	F = 3
p:
	j = F
	goto c
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q&-1061109512 != -2139062032 {
		f = 0
		goto a
	}
	G = 4
	J = q<<(uint(G)%32)&258048 | o<<18&1835008
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = i(u(q)>>10)&4032 | i(u(q)>>24)&63 | J
	if u(J+-1114112) < 4293918720 {
		goto q
	}
	K = G
r:
	f = K
	goto a
m:
	E = 0
	goto n
o:
	F = E
	goto p
q:
	K = 0
	goto r
}
func Fn66169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, d, l, n, e, o, f, y, z, g, A, q i
	var r, s, h, t, w, x j
	if u(l1) <= u(l0) {
		q = l0
		goto a
	}
	c = l0
c:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = base.I64_extend_i32_u(k) & 255
	if -1 < k {
		n = c
		x = r
		goto b
	}
	d = c + 1
	s = r
	h = 7
d:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = (base.I64_extend_i32_u(l)&255+-1)<<(uint(h)%64) + s
	if 0 <= l {
		n = d
		x = t
		goto b
	}
	w = h + 7
	if w != 70 {
		d = d + 1
		s = t
		h = w
		goto d
	}
	return 0
a:
	return q
e:
	q = e
	goto a
b:
	e = n + 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if o != f {
		g = o
		goto f
	}
	Fn66165(m, l2, f, f+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	z = *I(p.Add(a, u(l2)))
	g = z
f:
	*I(p.Add(a, u(l2))) = g + 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+g)), 0, 1))) = b(base.B2i32(x != 0))
	if u(e) < u(l1) {
		c = e
		goto c
	}
	goto e
g:
	return 0
}
func Fn66279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, o, e, q, c, h, j, r, s, f, k, t, l, n, w i
	var x i
	_ = o
	if l1 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	o = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = 10
c:
	q = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto d
	}
	c = d
e:
	if u(e-c) < u(l1) {
		goto f
	}
	f = c + l1
	k = i(u(g) >> 24)
g:
	t = *I(p.Add(a, u(l0)))
	l = base.I32_extend8_s(k)
	if l < 0 {
		goto h
	}
	n = l0
i:
	if -1 < l {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = f
k:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 1))) = b(x)
a:
	return
f:
	h = c + l1
	j = 0
	Fn9777(m, l0, e, h-e, c, c, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	s = i(*B(p.Add(a, v(u(l0))+11)))
	f = h
	k = s
	goto g
b:
	e = g&2147483647 + -1
	goto c
d:
	c = q
	goto e
l:
	return
h:
	n = t
	goto i
j:
	w = f & 127
	*B(p.Add(a, v(u(l0))+11)) = b(w)
	goto k
}
func Fn66359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g, h, b, k, l, n, o, q, r, s, t, w i
	var x j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17636628), 4)))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = Fn9646(m, c+4, 464712)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.T0[e].(func(*base.Module, i, i, i, i))(m, f, g, h, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto d
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
