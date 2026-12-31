package p281

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p280"
	"sync/atomic"
	p "unsafe"
)

func Fn234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, k, l, d, n, o, q, r i
	b = Fn4780(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f == 0 {
		goto b
	}
	g = Fn1588(m, l1, 58, 1, 59, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 1 {
		goto c
	}
	if b != 0 {
		goto d
	}
	c = -1
e:
	if c != 0 {
		goto b
	}
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527806, 1303, 143915)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 185, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn4778(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn4778(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	return 1
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = j
	goto e
}
func Fn291(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, j, d, k, e, l, n, f, o, q, r i
	if l0 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531362, 2070, 27636)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 177, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531362, 2074, 27636)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 190, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	q = Fn5350(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn301(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, g, e, f, h, j, k, l, n, o, q, r, s, t, c i
	d = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = d
	}
a:
	return c
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = s
	goto a
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, b, f, e, b+3704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return o
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, b, f, e, b+3704)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
b:
	return 0
}
func Fn568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, X, C, D, d, E, e, F, Y, j, G, H, k, Z, l, J i
	var K, n, aa, o, L, N, O, q, ab, P, f, b, c, ac, s, y i
	var ad, Q, R, S, z, A, t, g, h, w, T, ae, U, V, af, ag i
	var ah, ai, aj, W, ak, al, x i
	r = 0
	if l1 < r {
		x = r
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if X <= l1 {
		x = r
		goto c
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
	w = g
	T = h
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ae != 2 {
		goto n
	}
	V = w
o:
	if V == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+l1*20)), 4, 4)))
	return base.B2i32(ah != 0)
c:
	return x
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	W = aj + l1*20
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if ak == 0 {
		x = r
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	x = base.B2i32(al != 0)
	goto c
h:
	D = 3768
	goto i
j:
	E = 3772
	goto k
d:
	V = 0
	goto o
a:
	if f == 0 {
		goto d
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ac == 2 {
		A = b
		t = c
		goto g
	}
	if u(c) < 4 {
		A = b
		t = c
		goto g
	}
	s = b
	y = c
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Q = ad ^ 33686018
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		g = s
		h = y
		goto b
	}
	S = s + 4
	z = y + -4
	if 3 < u(z) {
		s = S
		y = z
		goto p
	}
	A = S
	t = z
g:
	if t == 0 {
		goto d
	}
	g = A
	h = t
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
		w = w + 1
		T = U
		goto m
	}
	goto d
	goto d
}
func Fn605(m *base.Module, l0 int32) {
	a := m.M
	var c, e, b, f, d, g, h, j, k, l, n, o, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(e))) = f
c:
	if b == 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, u(l0)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1984, 1))))
	if h&2 == 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn3737(m, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn3734(m, n, 532414, 65)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, q, 532414, 66)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn125(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	t = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(c))+4)) = t
	return
a:
	return
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if u(d) <= u(b) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+b*28+76)), 0, 4)))
	if e == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 525115, 1904, 163127)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn654(m, l0, 80, 786689, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	return -2
d:
	*I(p.Add(a, v(u(l0))+984)) = 0
	o = Fn690(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	goto c
a:
	return 0
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, k, l, n, o, q, r, f, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if d != g {
		goto c
	}
	h = Fn1437(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = h
	c = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	return b
c:
	e = Fn1388(m, l1, l2)
	a = m.M
	if e < 1 {
		goto d
	}
	k = *I(p.Add(a, v(u(l1))+12))
	l = Fn1438(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		c = k
		goto a
	}
b:
	return 0
d:
	if -1 < e {
		goto e
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = Fn1438(m, l0, l2, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	c = o
	goto a
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	b = 1
	c = 0
	goto a
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, k, l, n, o, q, r, f, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if d == g {
		goto c
	}
	h = Fn1437(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = h
	c = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	return b
c:
	e = Fn1388(m, l1, l2)
	a = m.M
	if e < 1 {
		goto d
	}
	k = *I(p.Add(a, v(u(l1))+12))
	l = Fn1438(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		c = k
		goto a
	}
b:
	return 0
d:
	if -1 < e {
		goto e
	}
	o = *I(p.Add(a, v(u(l2))+12))
	q = Fn1438(m, l0, l2, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	c = base.B2i32(o == 0)
	goto a
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	b = 1
	c = 0
	goto a
}
func Fn1767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, j, k, c, l, n, o, d, q, r, s, t, w i
	var e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	g = *I(p.Add(a, v(u(l1))+4))
	b = Fn1784(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 527349, 485, 299318)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 10, 524298, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	n = Fn1800(m, b, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	d = 1
	q = Fn1776(m, b, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn3238(m, f, 116, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = d
		goto d
	}
b:
	Fn1783(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
d:
	return e
a:
	return 0
}
func Fn1912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, b, n, g, o, q, r, h, e, j, s, t, w, f, c i
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch n + -4 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	}
a:
	m.G0 = b + 16
	return c
b:
	if h != 0 {
		goto g
	}
	f = 4
c:
	if f < 0 {
		c = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	c = 1
	goto a
f:
	o = Fn3864(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	if o == 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	h = r
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = g
	if g != 0 {
		h = g
		goto b
	}
	c = d
	goto a
h:
	return 0
g:
	e = -32
i:
	j = e + 8
	if j != 0 {
		goto j
	}
	f = -1
	goto c
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 4)))
	f = w
	goto c
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[1]))), 0, 4)))
	t = Fn3764(m, h, s)
	a = m.M
	if t != 0 {
		e = j
		goto i
	}
	goto d
	goto d
}
func Fn1915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, b, n, g, o, q, r, h, e, j, s, t, w, f, c i
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch n + -4 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	}
a:
	m.G0 = b + 16
	return c
b:
	if h != 0 {
		goto g
	}
	f = 1
c:
	if f < 0 {
		c = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	c = 1
	goto a
f:
	o = Fn3864(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	if o == 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	h = r
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = g
	if g != 0 {
		h = g
		goto b
	}
	c = d
	goto a
h:
	return 0
g:
	e = -24
i:
	j = e + 8
	if j != 0 {
		goto j
	}
	f = -1
	goto c
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 4)))
	f = w
	goto c
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 4)))
	t = Fn3764(m, h, s)
	a = m.M
	if t != 0 {
		e = j
		goto i
	}
	goto d
	goto d
}
func Fn2064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, j, k, l, e, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531602, 824, 12419)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == j {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531602, 828, 12419)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 101, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	o = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, j, k, l, c, n, o, q, d, e, f, b, r, s, g, t i
	var w, x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == 406 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531602, 841, 252536)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != q {
		b = 0
		goto b
	}
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		b = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		b = d
		goto b
	}
	b = base.B2i32(e == f)
b:
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531602, 845, 252536)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 101, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	w = Fn2163(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, d, n, o, q, e, f, g, b, r, s, h, t i
	var w, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531602, 1013, 367574)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != q {
		b = 0
		goto b
	}
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		b = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		b = e
		goto b
	}
	b = base.B2i32(f == g)
b:
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531602, 1017, 367574)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 101, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	w = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
}
func Fn2069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, d, n, o, q, e, f, g, b, r, s, h, t i
	var w, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531602, 992, 12395)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != q {
		b = 0
		goto b
	}
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		b = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		b = e
		goto b
	}
	b = base.B2i32(f == g)
b:
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531602, 996, 12395)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 101, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	w = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, d, n, o, q, e, f, g, b, r, s, h, t i
	var w, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 92, 4)))
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531602, 979, 68194)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != q {
		b = 0
		goto b
	}
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		b = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		b = e
		goto b
	}
	b = base.B2i32(f == g)
b:
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531602, 983, 68194)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 101, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	w = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, d, j, e, k, f, g i
	c = l0 + l1<<2
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))))
	if h&1 == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+192))
	if l2 == 0 {
		goto c
	}
	Fn3734(m, d, 339693, 25)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<2)), 256, 4))) = e
	g = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = g
e:
	return
b:
	f = 0
	*I(p.Add(a, v(u(c))+256)) = f
	*I(p.Add(a, v(u(c))+192)) = f
	g = f
	goto a
c:
	if d == 0 {
		goto e
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	g = 1
	goto a
d:
	return
}
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1 == 0 {
		goto d
	}
	if l1 == 8 {
		goto e
	}
	return -1
a:
	return 0
b:
	return 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 500, 4))) = h
	goto b
d:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4))) = f
	g = b
	h = f
	goto c
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	if d == 0 {
		goto f
	}
	if d != b {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 4))) = c
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4)))
	if e == 0 {
		goto b
	}
	if e != b+248 {
		goto a
	}
	g = c
	h = c + 248
	goto c
}
func Fn2901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, b, k, l, n, o, q, r, e, s, t, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c != 0 {
		h = c
		goto a
	}
	if l0 != 0 {
		goto d
	}
	d = 0
e:
	b = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = Fn2876(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l == n {
		goto f
	}
	*I(p.Add(a, v(u(l1))+8)) = l0
	q = *I(p.Add(a, v(u(b))+56))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	s = Fn3003(m, q, r, e<<1&2|e, 851, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto g
	}
	return 0
a:
	return h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = j
	goto e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(l1))+12)) = g
	h = g
	goto a
f:
	f = b + 60
	goto c
b:
	return 0
g:
	f = l1 + 16
	goto c
}
func Fn3259(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, o, q, e, h, j, r, f, k, s, l, t, w, x i
	var n, y, z, c i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if g != 0 {
		goto e
	}
	d = 1
	b = Fn3247(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if u(b+-1087) < 2 {
		c = d
		goto a
	}
	if b == 6 {
		c = d
		goto a
	}
	if b == 116 {
		c = d
		goto a
	}
	if b == 912 {
		c = d
		goto a
	}
	if b != 408 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+20))
	e = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if h == e {
		f = e
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == 0 {
		f = e
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	f = i(u(r^-1)>>2) & 1
d:
	return f
a:
	return c
c:
	c = 0
	goto a
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if k != 0 {
		goto f
	}
	l = 0
g:
	t = *I(p.Add(a, v(u(l0))+56))
	w = Fn2972(m, t, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	n = Fn3387(m, l, w, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
	Fn3384(m, n)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 1
	}
b:
	return 0
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = s
	goto g
}
func Fn3522(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, b, l, n, o, q, r, s i
	if l0 == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn4016(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	d = Fn3520(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3519(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+28))
	Fn4029(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+24))
	Fn4024(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+32))
	if d == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn3734(m, l, 529714, 343)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+32))
	Fn3734(m, o, 529714, 344)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn3734(m, l0, 529714, 348)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	Fn3521(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, b, h, j, k, f, e, l, c i
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14759152, 4)))
	if h != 1117 {
		goto c
	}
	j = Fn9063(m, b+12, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(l2))) = f
	c = f
a:
	m.G0 = b + 16
	return c
c:
	e = Fn3730(m, l1+l0, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = e
	if e == 0 {
		c = d
		goto a
	}
	c = (e + l1 + -1) & (0 - l1)
	goto a
b:
	return 0
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, d, f, e, h, j, k, l, n, o, q, c i
	b = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	f = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	if l1 != 0 {
		goto b
	}
	e = d + 12
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l0
	if l0 == 0 {
		c = b
		goto a
	}
	if l3 == 0 {
		c = b
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h == 45 {
		c = b
		goto a
	}
	j = Fn9460(m, l0, e, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = j
	l = *I(p.Add(a, u(f)))
	if l != 0 {
		c = b
		goto a
	}
	if l1 != 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if o != 0 {
		c = b
		goto a
	}
e:
	q = *I(p.Add(a, u(e)))
	c = base.B2i32(l0 != q)
a:
	m.G0 = d + 16
	return c
b:
	e = l1
	goto c
d:
	return 0
}
func Fn3931(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, j, e, k, f, l, g, n, o, q, r i
	c = Fn3731(m, 40, 529502, 311)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = Fn4783(m, 1130)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	if d == 0 {
		goto b
	}
	e = Fn4025(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	if e == 0 {
		goto b
	}
	f = Fn4780(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = f
	if f == 0 {
		goto b
	}
	g = Fn4025(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = g
	if g != 0 {
		goto c
	}
b:
	Fn3926(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, u(c))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	r = q | 1
	*B(p.Add(a, v(u(c))+36)) = b(r)
	return c
a:
	return 0
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, o, q, r, k, s, e, l, n, b, f, g, t, w, x i
	var d, y, z, A, B, C, D, h i
	_, _ = A, D
	j = 0
	c = Fn3934(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c == 0 {
		h = j
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	r = Fn9558(m, q)
	a = m.M
	if base.B2i32(r == 0) == 0 {
		h = j
		goto a
	}
	k = *I(p.Add(a, v(u(c))+8))
	if k != 0 {
		goto d
	}
	e = -1
e:
	l = 0
	if l < e {
		goto f
	}
	n = l
g:
	b = 0
h:
	if n == b {
		goto i
	}
	f = *I(p.Add(a, v(u(c))+8))
	g = 0
	if f == g {
		d = g
		goto b
	}
	if b < 0 {
		d = g
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t <= b {
		d = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+b<<2)), 0, 4)))
	d = x
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = *I(p.Add(a, v(u(d))+12))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, l1, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	b = b + 1
	goto h
a:
	return h
c:
	return 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	e = s
	goto e
f:
	n = e
	goto g
i:
	C = *I(p.Add(a, v(u(c))+16))
	D = Fn9562(m, C)
	a = m.M
	h = 1
	goto a
}
func Fn4470(m *base.Module) {
	a := m.M
	var f, g, h, d, e, j, l, n, c, o, q, r, s, t, w, x i
	var y i
	_ = l
	f = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638460, 1))))
	if g == f {
		goto b
	}
	h = 0
	d = *I(p.Add(a, k[4]))
	if d == h {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module))(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	l = Fn4471(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
e:
	if c == 4 {
		goto d
	}
	Fn7449(m, c)
	a = m.M
	c = c + 1
	goto e
b:
	return
a:
	return
d:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17638464, 4)))
	Fn4029(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, k[5])) = r
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17638468, 4)))
	Fn4029(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, k[6])) = w
	Fn3497(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, k[7])) = b(y)
	goto b
	goto d
}
func Fn4618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, o, k, d, b, e, f, g, h, q, r, s, c, t, w, l i
	var n i
	j = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	k = Fn4797(m, o)
	a = m.M
	if j < k {
		goto b
	}
	d = j
c:
	if d != 0 {
		goto d
	}
	n = 0
e:
	return n
d:
	if l1|l2 != 0 {
		goto f
	}
	return 1
b:
	d = k
	goto c
f:
	b = 0
	e = l2
	f = l1
g:
	if d == b {
		n = 1
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+76))
	h = 0
	if g == h {
		c = h
		goto a
	}
	if b < 0 {
		c = h
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q <= b {
		c = 0
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b<<2)), 0, 4)))
	c = s
a:
	if l1 == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
h:
	if l2 == 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = w
i:
	l = 4
	b = b + 1
	e = e + l
	f = f + l
	goto g
}
func Fn4811(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if b == 0 {
		goto b
	}
	if b != 0 {
		goto d
	}
	d = -1
e:
	e = *I(p.Add(a, v(u(l0))+36))
	if d != 0 {
		goto f
	}
	Fn4778(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
b:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto g
	}
	j = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	if q != 0 {
		c = n
		goto c
	}
g:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
c:
	return base.B2i32(c != 0)
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = f
	goto e
f:
	if e != 0 {
		c = 0
		goto c
	}
	goto b
a:
	return 0
}
func Fn4841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, o, q, r, d, s, e, t, f, w, x i
	var y, z, g, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c != 0 {
		d = c
		goto c
	}
	k = *I(p.Add(a, u(l2)))
	l = Fn3537(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	q = Fn3536(m, l, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	if l0 != 0 {
		f = l0
		goto b
	}
	s = *I(p.Add(a, u(l2)))
	e = Fn4832(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 16
	return h
a:
	return 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	x = Fn4395(m, f, d, w, l1, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+12))
	if x != 0 {
		goto e
	}
	g = 0
f:
	h = g
	goto d
e:
	g = z
	goto f
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, c, d, j, k, f, g, l, n i
	if l2 != 0 {
		goto b
	}
	e = 0
	f = e
	g = e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, l, 525528, 252)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = g
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
d:
	return 1
b:
	if l3 != 0 {
		c = l3
		goto e
	}
	h = Fn9478(m, l2)
	a = m.M
	c = h
e:
	d = Fn3730(m, c+1, 525528, 243)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		return 0
	}
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, d, l2, c)
f:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(k)
	f = c
	g = d
	goto c
a:
	return 0
}
func Fn5890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, j, c, k, l, n, o, q, r, s, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	f = e&254 | l4
	*B(p.Add(a, v(u(l0))+4)) = b(f)
	if l1 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l2 == g {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 521724, 90, 85456)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 105, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	return d
b:
	r = Fn5897(m, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto c
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		d = 0
		goto c
	}
	goto b
a:
	return 0
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, n, e, f, g, h, d, o, q, j, r, s, b i
	c = 0
	k = Fn6901(m, l0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if n != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+152))
	if e == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+160))
	if f == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+156))
	if g == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+164))
	if h == 0 {
		b = c
		goto a
	}
	d = 0
	o = Fn7395(m, l0, e, f, g, h, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		b = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = 1
c:
	j = 0
	r = Fn7398(m, l0, l1, l2, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
a:
	return b
b:
	return 0
}
func Fn6996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, f, l, g, n, o, h, q, j, r, s, e, t, w i
	var x, y, c i
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	f = b + 12
	if f != 0 {
		goto d
	}
	g = 0
e:
	if g == 0 {
		c = d
		goto a
	}
	n = Fn3775(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	h = b + 8
	if h != 0 {
		goto f
	}
	j = 0
g:
	if j == 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	s = *I(p.Add(a, v(u(b))+8))
	if r != s {
		goto h
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		goto i
	}
j:
	if e != 0 {
		goto c
	}
	c = d
a:
	m.G0 = b + 16
	return c
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l
	g = 1
	goto e
b:
	return 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = q
	j = 1
	goto g
c:
	x = Fn6988(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
	goto a
h:
	t = Fn3788(m, l0, 48, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	goto j
}
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var h, a, f, b, c, g, j, k, l, n, d i
	h = m.G0
	a = h - 16
	m.G0 = a
	if l2 != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = a + 16
	return d
b:
	f = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1
	c = l2
c:
	if -1 < c {
		goto d
	}
	g = 0
	j = Fn2725(m, f, g, a+12, b, 2147483647)
	e = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j == 0 {
		d = g
		goto a
	}
	b = b + 2147483647
	c = c + -2147483647
	goto c
d:
	l = Fn2725(m, f, 0, a+12, b, c)
	e = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto a
	}
e:
	return 0
}
func Fn7342(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, e, k, l, n, f, o, g, h, q, r, d, s, b i
	c = 1
	if l0 == 0 {
		b = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		b = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+24))
	l = m.T0[e].(func(*base.Module, i) i)(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	g = 182
	h = 760
d:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 528414, h, 352485)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, g, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = d
b:
	return b
c:
	f = Fn4025(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
	if f != 0 {
		b = c
		goto b
	}
	g = 180
	h = 765
	goto d
a:
	return 0
}
func Fn7644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, j, e, k, f, l, n i
	c = Fn3731(m, 168, 528226, 235)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	if l0 != 0 {
		goto e
	}
	f = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 8))) = -4
	*I(p.Add(a, v(u(c))+4)) = e
	l = i(*B(p.Add(a, v(u(c))+16)))
	n = l | 2
	*B(p.Add(a, v(u(c))+16)) = b(n)
	return c
g:
	return 0
b:
	Fn3734(m, c, 528226, 238)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	return 0
c:
	d = Fn3747(m, l1, 528226, 237)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto d
	}
	goto b
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = k
	goto f
}
func Fn7804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, g, b, c, a, e, k, h, l, j i
	f = l0 + 32
	g = l0 + 128
	b = l1
	c = l2
	a = l3
	for {
		if u(a) < 1073741824 {
			break
		}
		e = 1073741824
		k = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 1))))
		h = 1
		Fn3615(m, c, b, 8, e, g, f, i(u(k)>>(uint(h)%32))&h)
		d = m.M
		b = b + e
		c = c + e
		a = a + -1073741824
		continue
		break
	}
	if a == 0 {
	} else {
		l = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 1))))
		j = 1
		Fn3615(m, c, b, 8, a, g, f, i(u(l)>>(uint(j)%32))&j)
		d = m.M
	}
	return 1
}
func Fn8052(m *base.Module, l0 int32) {
	b := m.M
	var h, a, k, c, e, l, f, n i
	var d, g, o j
	h = m.G0
	a = h - 16
	m.G0 = a
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if d < 1 {
		goto a
	}
	g = base.I64_div_u_s(d, j(1000000000))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	o = g*3294967296 + d
	*U(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = u(o)
	k = m.G1
b:
	c = 0
	e = Fn9093(m, c, c, a, a)
	b = m.M
	if e == c {
		f = c
		goto c
	}
	l = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(l+28)), 0, 4))) = e
	f = -1
c:
	if f != -1 {
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(k+28)), 0, 4)))
	if n == 27 {
		goto b
	}
a:
	m.G0 = a + 16
	return
}
func Fn8064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, e, c, k, l, n, d, f, b, o, q, r, s, t, w, x i
	var y, g i
	var z j
	_, _, _ = k, l, x
	h = m.G0
	e = l1 + 28
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	if c == 17640232 {
		goto b
	}
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
b:
	l = Fn8424(m, e, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if d == 0 {
		goto c
	}
	f = d
	b = d<<2 + -4
d:
	o = *I(p.Add(a, v(u(l1))+36))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 4)))
	r = *I(p.Add(a, v(u(l1))+32))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b)), 0, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, 1, l1, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	g = f + -1
	if g != 0 {
		f = g
		b = b + -4
		goto d
	}
c:
	return
a:
	return
e:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	x = Fn8423(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn8173(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = f, h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 9687192
	b = l0 + -8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9687152
	*I(p.Add(a, v(u(l0))+4)) = 9686584
	*I(p.Add(a, u(l0))) = 9687172
	c = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+36))
	e = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	f = Fn8423(m, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn8067(m, l0+56)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return b
	}
b:
	return 0
}
func Fn8189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var a, e, f, g, d, h, j i
	a = l3 - l2
	if 2147483640 <= u(a) {
		goto b
	}
	if 10 < u(a) {
		goto c
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	d = l0
d:
	if l3 == l2 {
		goto a
	}
	if a == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l2, a)
a:
	h = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(d+a)), 0, 1))) = b(h)
	return
b:
	Fn9654(m)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = a | 7
	f = Fn9012(m, e+1)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = e + -2147483647
		*I(p.Add(c, u(l0))) = f
		*I(p.Add(c, v(u(l0))+4)) = a
		d = f
		goto d
	}
e:
	return
}
func Fn8874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, j, k, c, l, n, o, q, r, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if g&192 == 64 {
		goto b
	}
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if q&192 == 64 {
		goto c
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn8965(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706648
	return l0
}
func Fn9039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h, j, k, l i
	_ = e
	b = m.G0
	if l0 != 1 {
		goto b
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1+-4, i(0), 4))), base.Ui32(i(-1))))
	if d != 1 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-44)), 0, 4)))
	if c == 0 {
		goto d
	}
	e = m.T0[c].(func(*base.Module, i) i)(m, l1+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto e
	}
d:
	Fn9023(m, l1+-48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
c:
	return
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-36)), 0, 4)))
	Fn8955(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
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
}
func Fn9278(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var g, h j
	var k, c, l, e, q, r i
	var b, s, n, f, o d
	g = base.I64_reinterpret_f64(l0)
	k = 2047
	c = base.I32_wrap_i64(j(v(g)>>52)) & k
	if c == k {
		o = l0
		goto a
	}
	if c != 0 {
		goto d
	}
	if base.F64_ne(l0, d(0)) != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	return l0
a:
	return o
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c + -1022
	o = base.F64_reinterpret_i64(g&-9218868437227405313 | 4602678819172646912)
	goto a
e:
	b = base.F64_mul(l0, d(1.8446744073709552e+19))
	h = base.I64_reinterpret_f64(b)
	l = 2047
	e = base.I32_wrap_i64(j(v(h)>>52)) & l
	if e == l {
		n = b
		goto b
	}
	if e != 0 {
		goto f
	}
	if base.F64_ne(b, d(0)) != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	f = b
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = r + -64
	return f
b:
	f = n
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e + -1022
	n = base.F64_reinterpret_i64(h&-9218868437227405313 | 4602678819172646912)
	goto b
g:
	s = Fn9278(m, base.F64_mul(b, d(1.8446744073709552e+19)), l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = q + -64
	f = s
	goto c
}
func Fn9381(m *base.Module, l0 int32) int32 {
	var z u
	a := m.M
	var k, A, C, D, E, f, d, l, F, n, o, q, c, r, G, s i
	var H, t, g, J, K, L, N, w, h, j, O, P, Q, R, e, x i
	var S, y i
	k = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), base.Ui32(k), base.Ui32(i(1073741823))))
	if A == k {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	if C&-1073741825 != f {
		goto e
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == J {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = g + 1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	w = K
g:
	h = l0 + 72
h:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(j), base.Ui32(O)))
	if j != P {
		goto h
	}
	if j&1073741824 == 0 {
		goto c
	}
	Q = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(Q)
	x = 1
i:
	S = Fn9158(m, h, e+15)
	a = m.M
	if S != 0 {
		goto a
	}
	y = x + -1
	if y == 0 {
		goto a
	}
	x = y
	goto i
e:
	d = l0 + 72
	l = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(l), base.Ui32(f)))
	if F == l {
		goto d
	}
	n = 0
	o = f | 1073741824
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(n), base.Ui32(o)))
	if q == n {
		goto d
	}
	c = q
j:
	if c&1073741824 == 0 {
		goto k
	}
	s = c
l:
	Fn9503(m, d, 0, s, 1)
	a = m.M
m:
	H = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(H), base.Ui32(o)))
	if t != 0 {
		c = t
		goto j
	}
d:
	goto b
k:
	r = c | 1073741824
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(r)))
	if G != c {
		goto m
	}
	s = r
	goto l
f:
	L = Fn9379(m, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		w = L
		goto g
	}
	return 0
c:
	return w
a:
	m.G0 = e + 16
	goto c
	goto a
}
func Fn9407(m *base.Module, l0 int32) int32 {
	var z u
	a := m.M
	var k, A, C, D, E, f, d, l, F, n, o, q, c, r, G, s i
	var H, t, g, J, K, L, N, w, h, j, O, P, Q, R, e, x i
	var S, y i
	k = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), base.Ui32(k), base.Ui32(i(1073741823))))
	if A == k {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	if C&-1073741825 != f {
		goto e
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == J {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = g + 1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	w = K
g:
	h = l0 + 72
h:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(j), base.Ui32(O)))
	if j != P {
		goto h
	}
	if j&1073741824 == 0 {
		goto c
	}
	Q = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(Q)
	x = 1
i:
	S = Fn9158(m, h, e+15)
	a = m.M
	if S != 0 {
		goto a
	}
	y = x + -1
	if y == 0 {
		goto a
	}
	x = y
	goto i
e:
	d = l0 + 72
	l = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(l), base.Ui32(f)))
	if F == l {
		goto d
	}
	n = 0
	o = f | 1073741824
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(n), base.Ui32(o)))
	if q == n {
		goto d
	}
	c = q
j:
	if c&1073741824 == 0 {
		goto k
	}
	s = c
l:
	Fn9503(m, d, 0, s, 1)
	a = m.M
m:
	H = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(H), base.Ui32(o)))
	if t != 0 {
		c = t
		goto j
	}
d:
	goto b
k:
	r = c | 1073741824
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(r)))
	if G != c {
		goto m
	}
	s = r
	goto l
f:
	L = Fn9379(m, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		w = L
		goto g
	}
	return 0
c:
	return w
a:
	m.G0 = e + 16
	goto c
	goto a
}
func Fn9865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, k, l j
	var b, n, d, o, q, r, s, e, t, w, x, y, f, z, A, B i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = c
	b = l0 + 152
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	n = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	m.T0[q].(func(*base.Module, i, i, i))(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	g = m.T0[w].(func(*base.Module, i) j)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = g | h
	y = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 192, 4)))
	k = m.T0[A].(func(*base.Module, i) j)(m, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		l = *J(p.Add(a, u(b)))
		*J(p.Add(a, u(b))) = k | l
		return
	}
a:
	return
}
func Fn9942(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, e, f, n, o, g, q, r, s, h, t, w, x, y, z i
	var A, k i
	var C, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	d = 1
	e = l0 + c>>(uint(d)%32) + 168
	f = *I(p.Add(a, v(u(l0))+176))
	if c&d == 0 {
		g = f
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 4)))
	g = o
a:
	q = m.T0[g].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	k = 1
	l = 0
d:
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	return l
c:
	s = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	C = m.T0[w].(func(*base.Module, i) j)(m, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *I(p.Add(a, v(u(l0))+116))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
		k = A
		l = C
		goto d
	}
b:
	return 0
}
func Fn9944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, l, n, g, o, q, r, h, s, t, w, x, y i
	var z, A, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	d = 1
	e = l0 + c>>(uint(d)%32) + 168
	f = *I(p.Add(a, v(u(l0))+176))
	if c&d == 0 {
		g = f
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 4)))
	g = n
a:
	o = m.T0[g].(func(*base.Module, i) i)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	j = 1
	k = 0
d:
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	return k
c:
	r = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *I(p.Add(a, v(u(l0))+116))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
		j = A
		k = w
		goto d
	}
b:
	return 0
}
func Fn10021(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
b:
	if b == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	*I(p.Add(a, u(b))) = 9731692
c:
	return b
a:
	j = Fn52150(m, c, 16)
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
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var l, e, n, o, q, r, g, s, t, w i
	var b, c, h, k f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 164, 4)))
	b = m.T0[o].(func(*base.Module, i, i, j, j, i, d) f)(m, e, l1, l2, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.F32_eq(b, f(1)) != 0 {
		k = f(1)
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 164, 4)))
	c = m.T0[t].(func(*base.Module, i, i, j, j, i, d) f)(m, g, l1, l2, l3, l4, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F32_eq(c, f(1)) != 0 {
		goto c
	}
	h = base.F32_add(base.F32_mul(base.F32_mul(b, f(-2)), c), base.F32_add(b, c))
d:
	k = h
b:
	return k
a:
	return f(0)
c:
	h = f(1)
	goto d
}
func Fn10854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, d, b, g, l, n, D, h, o, q, r, s, t, k, w, x i
	var E, F i
	var G, K, L, y, N, O, z, P, Q, R, T, U, V, W, X, c j
	var e, A, f j
	C = m.G0
	d = C - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if 6 < u(g) {
		goto b
	}
	l = i(1) << (uint(g) % 32)
	if l&6 != 0 {
		goto c
	}
	if l&24 != 0 {
		goto d
	}
	if i(1)<<(uint(g)%32)&96 != 0 {
		goto e
	}
b:
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	L = j(*B(p.Add(a, u(b))))
	c = G<<32 | K<<24 | L<<40 + -140737488355328
a:
	e = 63
	A = c >> (uint(e) % 64)
	f = c ^ A - A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = f & 16777215 * 1000
	*J(p.Add(a, u(d))) = j(v(f)>>36)&1023*10000 + j(v(f)>>24)&e + j(v(f)>>30)&e*100
	E = Fn28817(m, d, base.I32_wrap_i64(j(v(c)>>(uint(e)%64))), l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	m.G0 = d + 16
	return E
e:
	R = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	T = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	U = j(*B(p.Add(a, v(u(b))+3)))
	V = j(*B(p.Add(a, v(u(b))+2)))
	W = j(*B(p.Add(a, v(u(b))+1)))
	X = j(*B(p.Add(a, u(b))))
	c = R<<8 | T | U<<16 | V<<24 | W<<32 | X<<40 + -140737488355328
	goto a
d:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 2))))
	t = 8
	k = (s<<(uint(t)%32) | i(u(s)>>(uint(t)%32))) & 65535
	w = base.B2i32(-1 < r) & base.B2i32(k != 0)
	if w != 0 {
		goto g
	}
	z = -8388608
h:
	P = j(*B(p.Add(a, v(u(b))+1)))
	Q = j(*B(p.Add(a, v(u(b))+2)))
	if w != 0 {
		goto i
	}
	x = k
j:
	c = (z+(P<<8|Q|base.I64_extend_i32_u(r)&255<<16))<<24 + base.I64_extend_i32_s(x*100)
	goto a
c:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	h = D & 255
	o = base.B2i32(-1 < n) & base.B2i32(h != 0)
	if o != 0 {
		goto k
	}
	y = -8388608
l:
	N = j(*B(p.Add(a, v(u(b))+1)))
	O = j(*B(p.Add(a, v(u(b))+2)))
	if o != 0 {
		goto m
	}
	q = h
n:
	c = (y+(N<<8|O|base.I64_extend_i32_u(n)&255<<16))<<24 + base.I64_extend_i32_s(q*10000)
	goto a
k:
	y = -8388607
	goto l
m:
	q = h | 268435200
	goto n
g:
	z = -8388607
	goto h
i:
	x = k | 1073676288
	goto j
f:
	return 0
}
func Fn10865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A i
	var c, d, e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f&g != 0 {
		goto a
	}
b:
	c = 0
	t = *I(p.Add(a, v(u(l0))+4))
	d = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if d == c {
		goto e
	}
	e = d + 1900
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, l1, e, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 1 {
		goto g
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto b
	}
	goto a
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	e = c
	goto f
}
func Fn11085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, n, o, q, r, d, s, t, g, e, h, k, l, c i
	if l3 != 0 {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
		if f != 0 {
			n = *I(p.Add(a, v(u(l0))+144))
			o = *I(p.Add(a, v(u(l0))+4))
			q = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+(l2-o))), 0, 2))))
			r = i(*B(p.Add(a, v(u(l0))+148)))
			d = -1
			s = i(u(q)>>(uint(r)%32)) & i(j(d<<(uint(f)%32))^j(d))
			*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(s)
			t = *I(p.Add(a, v(u(l0))+152))
			if t != 0 {
				g = d
			} else {
				g = 0
			}
			e = l1 + 1
			h = g
		} else {
			e = l1
			h = 0
		}
		k = h + l3
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
		if u(k) < u(l) {
			c = k
		} else {
			c = l
		}
		if c == 0 {
		} else {
			base.MemoryCopy(m, e, l2, c)
		}
		return e + c
	}
	return l1 + 1
}
func Fn11444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, q, r, s, c, h, k, t, d, f, w, x, l, y i
	var z, g, A j
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	if u(o-e) < 240 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 240
	c = e
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	h = 4
	base.MemoryCopy(m, c+h, l0+h, i(140))
	*I(p.Add(a, u(c))) = 9767332
	k = 152
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))) = t
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	*I(p.Add(a, u(c))) = 9774432
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+188)) = f
	g = 0
	*J(p.Add(a, v(u(c))+180)) = g
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = f
	*J(p.Add(a, v(u(c))+160)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	*I(p.Add(a, v(u(c))+212)) = f
	*J(p.Add(a, v(u(c))+204)) = g
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	*B(p.Add(a, v(u(c))+200)) = b(w)
	x = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(c))+156)) = x
	*I(p.Add(a, u(c))) = 9774836
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = A
	l = 232
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = y
c:
	return c
a:
	q = Fn52150(m, l1, 240)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn11508(m *base.Module) int32 {
	a := m.M
	var f, g, h, j, l, n, o, q, b, c, r, s, t, d, w, x i
	var e, y i
	_ = h
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	h = Fn11509(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = 0
	n = *I(p.Add(a, k[8]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == l {
		goto b
	}
	b = -40
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[9]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[10]))), 0, 4)))
	s = Fn52180(m, 5873, c, c+r+-1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	d = b + 4
	if d != 0 {
		b = d
		goto c
	}
	return 0
a:
	return 0
b:
	return 1
d:
	w = 0
	x = *I(p.Add(a, k[8]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn9058(m, y)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = w
	goto b
}
func Fn11995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, c, j, k, d, e, l, n, o, q, r, s, t, w, f, x i
	var y i
	_, _ = j, x
	g = 15
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(g)
	c = l0 + 24
	j = Fn28760(m, c, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = l5
	*I(p.Add(a, v(u(l0))+48)) = l4
	*I(p.Add(a, v(u(l0))+44)) = l3
	d = *I(p.Add(a, v(u(l0))+32))
	e = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, v(u(l0))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, d, e, e+l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = q * s
	Fn13055(m, l0+56, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 7937
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 2))) = h(w)
	f = 0
	x = Fn13262(m, l0, c, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
}
func Fn12022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, f, n, o, q, r, s, g, t, w, h, x, c, y i
	var z, A, C, e i
	var D d
	_ = A
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 128, 4)))
	D = m.T0[k].(func(*base.Module, i) d)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if n != 0 {
		e = f
		goto a
	}
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if s != 3 {
		goto c
	}
	g = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		e = f
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+44))
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(l0))+36)) = h
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	x = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, x)
	a = m.M
d:
	c = 0
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = t
	return l0 + 24
b:
	return 0
a:
	return e
c:
	y = i(*B(p.Add(a, v(u(l0))+104)))
	z = *I(p.Add(a, v(u(l0))+44))
	A = Fn28754(m, l1, D, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = l1
	goto a
}
func Fn12061(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, d, g, h, k, l, n, c, e, o, q, r, s, t, w, x i
	var y i
	var z, A j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if k != 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 19 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&949376 == 0 {
		goto b
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	z = m.T0[q].(func(*base.Module, i) j)(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *I(p.Add(a, v(u(l0))+116))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
		*B(p.Add(a, v(u(l0))+106)) = b(w)
		return z
	}
a:
	return 0
b:
	x = i(*B(p.Add(a, v(u(l0))+107)))
	A = Fn12062(m, c, x, l0+106)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return A
}
func Fn12142(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, d, l, n, o, e, q, r, s, t, w, x i
	var y, z i
	var A, C j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	A = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		goto b
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	C = m.T0[r].(func(*base.Module, i) j)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	if x == 1 {
		y = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(y)
		return 0
	}
	z = 0
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	return C | A
}
func Fn12143(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, d, l, n, o, e, q, r, s, t, w, x i
	var y, z i
	var A, C j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	A = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		goto b
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	C = m.T0[r].(func(*base.Module, i) j)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	if x == 1 {
		y = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(y)
		return 0
	}
	z = 0
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	return C & A
}
func Fn12144(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, d, l, n, o, e, q, r, s, t, w, x i
	var y, z i
	var A, C j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	A = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		goto b
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	C = m.T0[r].(func(*base.Module, i) j)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	if x == 1 {
		y = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(y)
		return 0
	}
	z = 0
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	return C ^ A
}
func Fn12195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, e, n, o, q, r, f, s, t, w i
	var x, y, b i
	c = 1
	g = Fn12006(m, l0, l1, 0, 2, c, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = c
		goto b
	}
	d = 1
	j = Fn12006(m, l0, l1, 2, 3, d, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		b = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 11
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 44
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 664, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = Fn13022(m, e, q, l, f, 11, f, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = Fn11992(m, l1, e, w+4, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
b:
	return b
a:
	return 0
}
func Fn12230(m *base.Module, l0 int32) float64 {
	c := m.M
	var e, g, a, h, j, k, l, n, o, q i
	var r, f d
	_ = o
	e = 0
	g = m.G0
	a = g - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	*I(p.Add(c, v(u(a))+16)) = 9
	*B(p.Add(c, v(u(a))+20)) = b(e)
	*J(p.Add(c, v(u(a))+8)) = 1
	*I(p.Add(c, v(u(a))+24)) = a + 28
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(c, base.MemoryEA(m, v(u(h)), 152, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if n != 0 {
		f = d(0)
		goto b
	}
	o = Fn52025(m, k, a)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *D(p.Add(c, u(a)))
	f = r
b:
	m.G0 = a + 64
	return f
a:
	return d(0)
}
func Fn12307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, t, w, x, y, z, A, C, D, E, F, G, H, d, K i
	var e, f, g, k, l, n, o, q, h, b i
	var r j
	if l0 == l1 {
		return 1
	}
	c = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 2 {
		b = c
		goto b
	}
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 672, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 672, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if A != F {
		b = c
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 8)))
	d = base.I32_wrap_i64(j(v(r) >> 32))
	if H != d {
		b = c
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+172))
	e = 0
	if d == e {
		h = e
		goto c
	}
	f = K
	g = base.I32_wrap_i64(r)
	k = d
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l != n {
		goto e
	}
	o = 1
	q = k + -1
	if q != 0 {
		f = f + o
		g = g + o
		k = q
		goto d
	}
	h = e
c:
	b = base.B2i32(h == 0)
b:
	return b
a:
	return 0
e:
	h = l - n
	goto c
}
func Fn12308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, e, k, l, r, n, c, f, d, s, t, w, x, y, z, A i
	var C, D, g i
	var o, h, E j
	_ = z
	q = m.G0
	e = q - 16
	m.G0 = e
	k = 1
	l = Fn9798(m, 264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l == 0 {
		g = k
		goto b
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = o
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*J(p.Add(a, u(e))) = o
	c = Fn12990(m, l)
	a = m.M
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	d = 0
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+120)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = d
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = d
	*J(p.Add(a, v(u(c))+164)) = h
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(s)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(d)
	E = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = E
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, c, l1, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = k
		goto b
	}
	z = Fn12283(m, c, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn12285(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
b:
	m.G0 = e + 16
	return g
a:
	return 0
}
func Fn12332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, d i
	_ = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	c = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != c {
		goto c
	}
	f = Fn12001(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	j = Fn10068(m, h, l1, l0+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = c
		goto b
	}
	l = i(*B(p.Add(a, v(u(l0))+111)))
	n = *I(p.Add(a, v(u(l0))+160))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 111, 1))))
	q = l | o
	*B(p.Add(a, v(u(l0))+111)) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = Fn25503(m, r, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1024, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 60, 1))) = b(y)
	z = *I(p.Add(a, v(u(l1))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 384, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 249, 1))) = b(base.B2i32(A&-2 == 12))
c:
	d = 0
b:
	return d
a:
	return 0
}
func Fn12426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, l, n, e, c, o i
	var f j
	_ = g
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	d = 17818768
	l = Fn9478(m, d)
	a = m.M
	f = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	n = *I(p.Add(a, k[11]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	e = 3
	c = Fn12427(m, l0, l1, b, d, l, n, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = 9
	*I(p.Add(a, v(u(c))+124)) = 1467538
	*I(p.Add(a, u(c))) = 9830544
	m.G0 = b + 16
	return c
}
func Fn12428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, l, n, e, c, o i
	var f j
	_ = g
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	d = 17818832
	l = Fn9478(m, d)
	a = m.M
	f = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	n = *I(p.Add(a, k[11]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	e = 3
	c = Fn12427(m, l0, l1, b, d, l, n, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = 21
	*I(p.Add(a, v(u(c))+124)) = 1469639
	*I(p.Add(a, u(c))) = 9831212
	m.G0 = b + 16
	return c
}
func Fn12864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, o, q, f, g, h, r, s, j, k, t, w, l i
	var x, y, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32)
	e = *I(p.Add(a, u(l1)))
	if b&c == 0 {
		f = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4)))
	f = q
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = *I(p.Add(a, u(l3)))
	r = m.T0[f].(func(*base.Module, i, i) i)(m, d, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		n = l0
		goto c
	}
	j = 1
	k = l0 + g>>(uint(j)%32)
	if g&j == 0 {
		l = h
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+h)), 0, 4)))
	l = w
d:
	x = m.T0[l].(func(*base.Module, i, i) i)(m, k, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
c:
	return n
a:
	return 0
}
func Fn13007(m *base.Module, l0 int32) float64 {
	c := m.M
	var e, g, a, h, j, k, l, n, o, q i
	var r, f d
	_ = o
	e = 0
	g = m.G0
	a = g - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = e
	*I(p.Add(c, v(u(a))+16)) = a + 20
	*I(p.Add(c, v(u(a))+8)) = 9
	*B(p.Add(c, v(u(a))+12)) = b(e)
	*J(p.Add(c, u(a))) = 1
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(c, base.MemoryEA(m, v(u(h)), 152, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, a)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if n != 0 {
		f = d(0)
		goto b
	}
	o = Fn52025(m, k, a+56)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *D(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8)))
	f = r
b:
	m.G0 = a + 64
	return f
a:
	return d(0)
}
func Fn13090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, s, g j
	var d, t, k, w, e, x, l, y, n, z, A, o, f, q, r i
	c = 0
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	t = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		l = e
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	y = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = z
	*I(p.Add(a, v(u(n))+8)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = l5
	*I(p.Add(a, v(u(l0))+132)) = l4
	A = 0
	*B(p.Add(a, v(u(l0))+128)) = b(A)
	*I(p.Add(a, v(u(l0))+124)) = l2
	*I(p.Add(a, v(u(l0))+120)) = 9919836
	*I(p.Add(a, u(l0))) = 9919164
	*J(p.Add(a, v(u(l0))+112)) = s
	o = 1
	*B(p.Add(a, v(u(l0))+105)) = b(o)
	f = l3 + -14
	if i(base.Ui32(i(57))>>(uint(f&255)%32))&o != 0 {
		q = base.I32_wrap_i64(j(base.Ui64(j(12146284953610)) >> (uint(base.I64_extend_i32_u(f)<<3) % 64)))
	} else {
		q = l3
	}
	if u(f) < 6 {
		r = q
	} else {
		r = l3
	}
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	return l0
}
func Fn13206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, r, s, t, w j
	var x, e, f, g, y, z, h, A, k, d, c, C, D, E, F, G i
	var H, K, l i
	_, _, _ = F, G, H
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 8))) = n
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))) = b(x)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = e
	f = 192
	base.MemoryCopy(m, l0+f, l1+f, i(40))
	if e != 7 {
	} else {
		q = *J(p.Add(a, v(u(l1))+136))
		*J(p.Add(a, v(u(l0))+136)) = q
		g = *I(p.Add(a, v(u(l0))+152))
		y = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 1))) = b(y)
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
		z = i(*B(p.Add(a, v(u(l1))+148)))
		*B(p.Add(a, v(u(l0))+148)) = b(z)
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if h == 0 {
	} else {
		A = *I(p.Add(a, v(u(l0))+280))
		k = h << 2
		d = A
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			C = *I(p.Add(a, v(u(l0))+80))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = C
			D = *I(p.Add(a, v(u(l0))+104))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = D
			r = *J(p.Add(a, v(u(l0))+256))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = r
			base.MemoryCopy(m, c+192, l0+192, i(40))
			s = *J(p.Add(a, v(u(l0))+236))
			*J(p.Add(a, v(u(c))+236)) = s
			E = i(*B(p.Add(a, v(u(l0))+244)))
			*B(p.Add(a, v(u(c))+244)) = b(E)
			t = *J(p.Add(a, v(u(l0))+248))
			*J(p.Add(a, v(u(c))+248)) = t
			F = Fn9901(m, c+136, l0+136)
			a = m.M
			G = Fn9992(m, c+24, l0+24)
			a = m.M
			H = Fn9992(m, c+116, l0+116)
			a = m.M
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = K
			w = *J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8)))
			*J(p.Add(a, v(u(c))+44)) = w
			l = k + -4
			if l != 0 {
				k = l
				d = d + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn13246(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, k, l, n, o, q, r, s, t, w, x, y i
	var z i
	var A j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, v(u(l0))+48)) = A
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	*H(p.Add(a, v(u(l0))+104)) = h(e)
	f = i(*B(p.Add(a, v(u(c))+98)))
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	g = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = g
	k = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(l0))+44)) = k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(l)
	n = 1
	*B(p.Add(a, v(u(l0))+103)) = b(n)
	o = i(*B(p.Add(a, v(u(c))+107)))
	*B(p.Add(a, v(u(l0))+107)) = b(o)
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	if s != 1 {
	} else {
		w = *I(p.Add(a, v(u(l0))+160))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 124, 1))))
		if y != 1 {
		} else {
			z = 1
			*B(p.Add(a, v(u(l0))+124)) = b(z)
		}
	}
	return
}
func Fn13252(m *base.Module, l0 int32) {
	a := m.M
	var j, c, d, k, l, f, n, o, g, h, e i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+84)) = c
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
		if d == c {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = o
			g = c
			h = 136
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
			if k != 0 {
			} else {
				l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
				if l != 0 {
				} else {
					f = 0
					*I(p.Add(a, v(u(l0))+120)) = f
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = f
				}
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
			g = n
			h = 160
		}
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = e
		*I(p.Add(a, v(u(l0))+188)) = e
		*B(p.Add(a, v(u(l0))+106)) = b(e)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = g
	}
	return
}
func Fn13305(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, g, h, d, j, k, l, n, f, o i
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = e
	if c == e {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if g != 1 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(c))+4)))
	if h&1 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	n = i(*B(p.Add(a, v(u(l0))+40)))
	if n != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	o = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, o)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return l0
b:
	return 0
}
func Fn13329(m *base.Module, l0 int32, l1 float64, l2 float32) float32 {
	a := m.M
	var c, o, q, e, r, s, t, w, x, y i
	var g, h, j, k, b d
	var l, n f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 172, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return f(0)
	}
	if e == 16 {
		x = *I(p.Add(a, v(u(l0))+156))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
		j = Fn9286(m, d(1), y)
		a = m.M
		if base.F64_lt(l1, j) != 0 {
			k = l1
		} else {
			k = j
		}
		b = k
	} else {
		if e != 247 {
			b = l1
		} else {
			s = *I(p.Add(a, v(u(l0))+156))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 160, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			g = base.F64_convert_i32_u(w)
			if base.F64_lt(l1, g) != 0 {
				h = l1
			} else {
				h = g
			}
			b = h
		}
	}
	l = base.F32_demote_f64(base.F64_div(d(1), b))
	if base.F32_gt(l2, l) != 0 {
		n = l2
	} else {
		n = l
	}
	return n
}
func Fn13406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, c, n, o, q, r, b, s, t, w i
	var x j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if d != 1 {
		goto d
	}
	e = i(*B(p.Add(a, v(u(l0))+98)))
	switch e + -7 {
	case 0, 3, 5:
		goto e
	default:
		b = 0
	case 4:
		goto f
	}
a:
	return b
c:
	s = i(*B(p.Add(a, v(u(l0))+98)))
	x = *J(p.Add(a, v(u(l0))+168))
	t = Fn27295(m, l1, s, x)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return t
d:
	l = i(*B(p.Add(a, v(u(l0))+140)))
	if l != 0 {
		goto g
	}
	c = 0
	n = Fn13402(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+106)))
	if q&1 != 0 {
		b = c
		goto a
	}
	goto c
e:
	h = Fn13003(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return h
f:
	f = Fn13004(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
g:
	r = i(*B(p.Add(a, v(u(l0))+106)))
	if r == 0 {
		goto c
	}
	b = 0
	goto a
}
func Fn13413(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, k, l, e, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9925324
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if c == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if f != 1 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(c))+4)))
	if g&1 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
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
	*I(p.Add(a, u(l0))) = 9948048
	l = i(*B(p.Add(a, v(u(l0))+40)))
	if l != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	n = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return l0
b:
	return 0
}
func Fn13430(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, b, g, h, j, k, l, n, o, q, r i
	var e, s, c d
	_ = q
	f = m.G0
	b = f - 16
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if g != 0 {
		goto d
	}
	e = d(0)
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 672, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = e
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+106)))
	if n&1 == 0 {
		goto c
	}
	c = e
a:
	m.G0 = b + 16
	return c
c:
	q = Fn52025(m, l0+144, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = s
	goto a
d:
	o = i(*B(p.Add(a, v(u(l0))+106)))
	if o != 0 {
		c = d(0)
		goto a
	}
	goto c
b:
	return d(0)
}
func Fn13472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, c, k, l, n, o, q, d, e, f, r, b i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 1))))
	if g != 0 {
		b = 0
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if c == 1 {
		goto d
	}
	if c != 13 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 664, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 1 {
		b = 1
		goto a
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d == 0 {
		goto e
	}
	if d != l1 {
		goto b
	}
	return 2
a:
	return b
b:
	b = 0
	goto a
c:
	return 0
e:
	e = 2
	f = *I(p.Add(a, v(u(l0))+128))
	if f == 0 {
		b = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if r == l1 {
		b = e
		goto a
	}
	goto b
	goto b
}
func Fn13483(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, e, h, j, k, l, n, o, b, q, r, s, t, w i
	var x, y, z, A, B, c i
	d = l0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 284, 4)))
	e = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 17 {
		b = e
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4)))
	b = o
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 2 {
		c = b
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 54 {
		c = b
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c = B
b:
	if c != d {
		d = c
		goto c
	}
	return c
a:
	return 0
}
func Fn13542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, e, r, g, s, f, t, k, w, l, x, y, n, z, A i
	var C i
	var d, o, D, E j
	c = Fn9798(m, 128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if c == 0 {
	} else {
		e = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
		r = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		g = 15060140
		*I(p.Add(a, v(u(c))+44)) = g
		*B(p.Add(a, v(u(c))+40)) = b(e)
		*I(p.Add(a, v(u(c))+36)) = e
		*I(p.Add(a, v(u(c))+32)) = g
		*I(p.Add(a, v(u(c))+28)) = e
		*J(p.Add(a, v(u(c))+20)) = d
		*I(p.Add(a, u(c))) = 9948048
		s = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(s)
		*H(p.Add(a, v(u(c))+96)) = h(e)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = d
		f = 1
		*B(p.Add(a, v(u(c))+76)) = b(f)
		*J(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(f)
		*J(p.Add(a, v(u(c))+56)) = d
		t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if t&4096 != 0 {
			k = f
		} else {
			k = 3
		}
		*I(p.Add(a, v(u(c))+52)) = k
		o = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = o
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = o
		w = m.G1
		l = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = x
		*I(p.Add(a, v(u(l))+8)) = c
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
		*I(p.Add(a, u(c))) = 9948728
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
		*B(p.Add(a, v(u(c))+98)) = b(y)
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = D
		E = *J(p.Add(a, v(u(l0))+56))
		*J(p.Add(a, v(u(c))+56)) = E
		n = 64
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 1))) = b(z)
		A = 1
		*B(p.Add(a, v(u(c))+103)) = b(A)
		C = *I(p.Add(a, v(u(l0))+80))
		*I(p.Add(a, v(u(c))+80)) = C
	}
	return c
}
func Fn14712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, h, L, b, c, j, k, l, n, o, q, N, O, P, e i
	var r, s, t, f, w, x, y, z, A, B, Q, R, S, g, C, E i
	var F, T, U, G, V, H i
	var W d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 228, 4)))
	h = m.T0[K].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		H = h
		goto b
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2496, 4)))
	j = 1
	k = base.I32_rem_u_s(c+j, i(624))
	*I(p.Add(a, v(u(b))+2496)) = k
	l = 2
	n = b + c<<(uint(l)%32)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+k<<(uint(l)%32))), 0, 4)))
	if o&j != 0 {
		goto d
	}
	q = 0
e:
	N = base.I32_rem_u_s(c+397, i(624))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+N<<2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = q ^ O ^ i(u(o&2147483646|P&-2147483648)>>1)
	*I(p.Add(a, u(n))) = e
	r = i(u(e)>>11) ^ e
	s = r<<7&-1658038656 ^ r
	t = s<<15&-272236544 ^ s
	f = *I(p.Add(a, v(u(b))+2496))
	w = 1
	x = base.I32_rem_u_s(f+w, i(624))
	*I(p.Add(a, v(u(b))+2496)) = x
	y = 2
	z = b + f<<(uint(y)%32)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+x<<(uint(y)%32))), 0, 4)))
	if A&w != 0 {
		goto f
	}
	B = 0
g:
	Q = base.I32_rem_u_s(f+397, i(624))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b+Q<<2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	g = B ^ R ^ i(u(A&2147483646|S&-2147483648)>>1)
	*I(p.Add(a, u(z))) = g
	C = i(u(g)>>11) ^ g
	E = C<<7&-1658038656 ^ C
	F = E<<15&-272236544 ^ E
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	if base.F64_gt(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(i(u(F)>>18)^F), d(4.294967296e+09)), base.F64_convert_i32_u(i(u(t)>>18)^t)), d(5.421010862427522e-20)), base.F64_div(W, d(100))) != 0 {
		goto h
	}
	return 0
b:
	return H
a:
	return 0
i:
	H = G
	goto b
d:
	q = -1727483681
	goto e
h:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 228, 4)))
	G = m.T0[U].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	goto i
f:
	B = -1727483681
	goto g
}
func Fn15277(m *base.Module) {
	a := m.M
	var f, b, c, g, d, h, k, l, n i
	var e, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1065353216
	*I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	d = Fn9012(m, 28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn15278(m, d, b+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4))) = k
	m.G0 = b + 16
	return
a:
	return
b:
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 28)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn15280(m *base.Module) {
	a := m.M
	var C, D, e, b, n, o, q, f, d, r, s, g, t, E, h, w i
	var F, G, j, x, H, y, l, z, J, c, A, K, B, L i
	C = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	if b == C {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		if n == 0 {
		} else {
			Fn9018(m, n, 1)
			a = m.M
		}
		o = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + o
		q = e + o
		f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		if d == 0 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
			if d == r {
				h = d
				w = f
			} else {
				s = r
				for {
					g = s + -272
					Fn15364(m, g)
					a = m.M
					if g != d {
						s = g
						continue
					}
					break
					break
				}
				t = *I(p.Add(a, u(q)))
				E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
				h = E
				w = t
			}
			*I(p.Add(a, v(u(f))+4)) = d
			F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
			Fn9018(m, h, F-h)
			a = m.M
		}
		G = *I(p.Add(a, v(u(b))+8))
		if G == 0 {
		} else {
			*I(p.Add(a, v(u(b))+8)) = 0
			j = *I(p.Add(a, v(u(b))+4))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			H = *I(p.Add(a, u(b)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = y
			*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = x
			if j == b {
			} else {
				l = j
				for {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
					Fn9018(m, l, 24)
					a = m.M
					if z != b {
						l = z
						continue
					}
					break
					break
				}
			}
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	J = 0
	c = *I(p.Add(a, k[12]))
	if c == J {
	} else {
		A = 0
		K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		Fn15369(m, c, K)
		a = m.M
		B = *I(p.Add(a, u(c)))
		*I(p.Add(a, u(c))) = A
		if B == A {
		} else {
			L = *I(p.Add(a, v(u(c))+4))
			Fn9018(m, B, L<<2)
			a = m.M
		}
		Fn9018(m, c, 20)
		a = m.M
	}
	m.G0 = e + 16
	return
}
func Fn15329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, h, n, j, d, k, e, f, o, g i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == l2 {
		goto a
	}
	b = l1
b:
	h = b + 16
	Fn15330(m, c+8, l0, l0+4, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto d
	}
	d = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto e
	}
	g = d
f:
	if g != l2 {
		b = g
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	return
d:
	e = b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != o {
		e = f
		goto g
	}
	g = f
	goto f
}
func Fn15633(m *base.Module, l0 int32) {
	a := m.M
	var d, k, b, l, e, n, f, o, q, c, r, g i
	var h j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 836, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4)))
	if d == k {
		c = d
	} else {
		b = d
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, l)
			a = m.M
			h = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
			e = b + 8
			n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = h
			f = b + 16
			o = *I(p.Add(a, v(u(l0))+840))
			if f != o {
				b = f
				continue
			}
			break
			break
		}
		q = *I(p.Add(a, v(u(l0))+836))
		c = q
	}
	*J(p.Add(a, v(u(l0))+836)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	g = 0
	*I(p.Add(a, v(u(l0))+844)) = g
	if c == g {
	} else {
		Fn9018(m, c, r-c)
		a = m.M
	}
	return
}
func Fn15671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, r, d, c, e, g, s, h, t, k, w, l, x i
	var n, y j
	var z f
	o = m.G0
	b = o - 16
	m.G0 = b
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = n
	z = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = z
	q = *I(p.Add(a, v(u(l1))+4))
	Fn15691(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	if d == 0 {
		goto b
	}
	c = d
c:
	e = 8
	g = c + e
	Fn15692(m, b+e, l0, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		c = h
		goto c
	}
b:
	m.G0 = b + 16
	return l0
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn15730(m, l0, w)
	a = m.M
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if l == k {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, l, x<<2)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn15927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, o, d, B, q, C, r, D, E, s, k, F, e i
	var b, l, G, f, H, t, w, g, K, n, L, x, h, N, j, O i
	var P i
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1
	*J(p.Add(a, u(c))) = 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = l1 + 8
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	B = base.B2i32(d < 0)
	if d < 0 {
		goto f
	}
	q = o
g:
	C = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto h
	}
	r = d
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i, i, i, i))(m, z, q, r, c+8, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l1))+4)) = s
	k = Fn15930(m, l0, s, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, v(u(l0))+4))
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto j
	}
	f = (b + -1) & e
c:
	if k != 0 {
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, v(u(l0))+12)) = l1
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+f<<2)), 0, 4))) = l0 + 12
	w = *I(p.Add(a, u(l1)))
	if w == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if 1 < u(l) {
		goto l
	}
	n = g & (b + -1)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+n<<2)), 0, 4))) = l1
a:
	P = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = P + 1
	m.G0 = c + 16
	return l1
f:
	q = A
	goto g
h:
	r = C
	goto i
b:
	return 0
j:
	if u(e) < u(b) {
		f = e
		goto c
	}
	G = base.I32_rem_u_s(e, b)
	f = G
	goto c
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(l1))) = L
	*I(p.Add(a, u(k))) = l1
	x = *I(p.Add(a, u(l1)))
	if x == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(l) {
		goto m
	}
	j = h & (b + -1)
e:
	if j == f {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+j<<2)), 0, 4))) = l1
	goto a
l:
	if u(g) < u(b) {
		n = g
		goto d
	}
	K = base.I32_rem_u_s(g, b)
	n = K
	goto d
m:
	if u(h) < u(b) {
		j = h
		goto e
	}
	N = base.I32_rem_u_s(h, b)
	j = N
	goto e
}
func Fn16273(m *base.Module) {
	var c u
	a := m.M
	var t, d, w, x, y, z, A, b, e, B, C, D, f, E, F, G i
	var H, J, K, L, N, j, g, O, l, h, P, n, Q, o, q, r i
	var s i
	_, _, _, _, _, _ = x, y, z, J, K, Q
	t = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18366904, 4)))
	if d == t {
		goto c
	}
	Fn29003(m, d)
	a = m.M
	Fn9018(m, d, 12)
	a = m.M
	w = 0
	*I(p.Add(a, k[13])) = w
	x = Fn9544(m, 18366908)
	a = m.M
	y = Fn9515(m, 18366936)
	a = m.M
	z = Fn9515(m, 18366988)
	a = m.M
c:
	A = 0
	b = *I(p.Add(a, k[14]))
	if b == A {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
e:
	Fn9018(m, b, 20)
	a = m.M
	H = 0
	*I(p.Add(a, k[14])) = H
	J = *I(p.Add(a, base.MemoryEA(m, 17823660, 0, 4)))
	K = 17823688
	L = *I(p.Add(a, base.MemoryEA(m, 17823688, 0, 4)))
	if L == 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 17823688, 12, 4)))
	if N == 0 {
		goto a
	}
	j = 17823700
f:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, 17823700, 0, 4)))
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(g), base.Ui32(g|-2147483648)))
	if g != O {
		goto f
	}
	l = 17823696
g:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, 17823696, 0, 4)))
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if h != P {
		goto g
	}
	n = 2147483647
	Q = Fn9368(m, l, n)
	a = m.M
	o = *I(p.Add(a, k[15]))
	if o&n == 0 {
		goto a
	}
	q = o
h:
	r = 0
	Fn9503(m, j, r, q, r)
	a = m.M
	s = *I(p.Add(a, k[15]))
	if s&2147483647 != 0 {
		q = s
		goto h
	}
a:
	return
b:
	return
}
func Fn16334(m *base.Module) {
	a := m.M
	var g, c, b, d, h, j, l, e, f, n i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17823976, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+8))
				l = *I(p.Add(a, v(u(b))+16))
				Fn9018(m, j, l&2147483647)
				a = m.M
			}
			Fn9018(m, b, 24)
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
	f = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[16])) = e
	if f == e {
	} else {
		n = *I(p.Add(a, k[17]))
		Fn9018(m, f, n<<2)
		a = m.M
	}
	return
}
func Fn16597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, H, o, g, q, r, s, t, d, w, J, K, L, N, O i
	var h, b, j, x, P, y, z, A, Q, R, B, S, T, U, e, V i
	var C, k, W, D, l, X, Y, E, Z, f, aa, F, ab, G i
	_, _, _, _, _ = H, P, V, X, aa
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	H = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	o = c
d:
	if o == 0 {
		A = c
		goto e
	}
	g = l0 + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c < 0 {
		goto f
	}
	r = g
g:
	s = n
	t = c
	d = r
	w = q
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if -1 < J {
		h = s
		b = t
		j = w
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	Fn9058(m, K)
	a = m.M
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, v(u(l0))+4))
	h = L
	b = O
	j = N
i:
	x = d + 80
	P = base.B2i32(b < 0)
	if b < 0 {
		goto j
	}
	y = g
k:
	if b < 0 {
		goto l
	}
	z = b
m:
	if x != y+z*80 {
		s = h
		t = b
		d = x
		w = j
		goto h
	}
	A = b
e:
	if A < 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, v(u(l1))+4))
	if -1 < R {
		goto p
	}
	B = Q
q:
	S = Fn14411(m, l0, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, v(u(l1))+4))
	V = base.B2i32(e < 0)
	if e < 0 {
		goto r
	}
	C = e
s:
	if C == 0 {
		goto b
	}
	k = l1 + 8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if e < 0 {
		goto t
	}
	D = k
u:
	l = D
v:
	X = Fn16606(m, l0, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = l + 80
	Z = *I(p.Add(a, v(u(l1))+8))
	f = *I(p.Add(a, v(u(l1))+4))
	aa = base.B2i32(f < 0)
	if f < 0 {
		goto w
	}
	F = k
x:
	ab = *I(p.Add(a, v(u(l1))+12))
	if f < 0 {
		goto y
	}
	G = f
z:
	if E != F+G*80 {
		l = E
		goto v
	}
b:
	return l0
c:
	o = n
	goto d
f:
	r = q
	goto g
j:
	y = j
	goto k
l:
	z = h
	goto m
n:
	*I(p.Add(a, v(u(l0))+12)) = 0
	goto o
p:
	B = 4
	goto q
a:
	return 0
r:
	C = U
	goto s
t:
	D = W
	goto u
w:
	F = Z
	goto x
y:
	G = ab
	goto z
}
func Fn16654(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, l, n, f, g, o, h, q, r, s, t i
	var k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if c == -1 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
			e = d + c<<3
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if l == 0 {
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 4)))
				if n == c {
				} else {
					k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					f = base.I32_wrap_i64(k)
					if f == 0 {
					} else {
						g = base.I32_wrap_i64(j(v(k)>>30)) & -4
						if g == 0 {
						} else {
							o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
							base.MemoryCopy(m, o, f, g)
						}
					}
					*I(p.Add(a, v(u(b))+560)) = c
				}
			}
		}
	}
	h = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return s
}
func Fn16977(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, f, b, c, g, q, h, r, s, t, w, x, y, k, l i
	var d, e, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o != 0 {
		goto b
	}
	n = 0
c:
	return n
b:
	f = 0
	d = 0
	b = f
	c = -1
	g = f
d:
	q = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 280, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25238(m, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+128))
	if x == 0 {
		e = d
		goto e
	}
	e = j(1)<<(uint(base.I64_extend_i32_u(c+k))%64) + d
e:
	l = g + 1
	if u(l) < u(k) {
		d = e
		b = b + 4
		c = c + -1
		g = l
		goto d
	}
	n = e
	goto c
a:
	return 0
}
func Fn17115(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, e, d, l, f, g, n, o, q, r i
	var s, h j
	k = m.G0
	c = k - 16
	m.G0 = c
	e = l0 + 24
	d = Fn12218(m, l0+216, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(base.B2i32(d == 0))
	if d != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 16
	return h
a:
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, u(d)))
	n = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	s = m.T0[q].(func(*base.Module, i, i, i, i) j)(m, f, g, c+8, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = s
	goto c
}
func Fn17650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, j, f, c, k, d i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g != 0 {
		goto a
	}
	e = Fn9012(m, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = e
	*I(p.Add(a, v(u(l0))+28)) = e
a:
	f = l1*3 + 7
	c = Fn9055(m, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
		*I(p.Add(a, v(u(l0))+8)) = c
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 4))) = d
		*I(p.Add(a, v(u(l0))+12)) = c + 1
		*I(p.Add(a, v(u(l0))+16)) = c + 2
		*I(p.Add(a, v(u(l0))+20)) = c + 3
		*I(p.Add(a, v(u(l0))+24)) = c + 4
		*I(p.Add(a, v(u(l0))+4)) = c + 5
		*I(p.Add(a, u(l0))) = c + 6
		return f
	}
b:
	return 0
}
func Fn17901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, j, c, k, f, l, n, o, d i
	e = Fn17903(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != l1 {
		d = e
		goto b
	}
	b = Fn17904(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != l1 {
		d = b
		goto b
	}
	if l1 == l2 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j != 46 {
		goto c
	}
	c = Fn9012(m, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = 10039448
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(f))+4)) = c
	return b + 1
b:
	return d
a:
	return 0
c:
	n = Fn17772(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto b
}
func Fn17909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, j, c, k, f, l, n, o, d i
	e = Fn17910(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != l1 {
		d = e
		goto b
	}
	b = Fn17911(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != l1 {
		d = b
		goto b
	}
	if l1 == l2 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j != 46 {
		goto c
	}
	c = Fn9012(m, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = 10039448
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(f))+4)) = c
	return b + 1
b:
	return d
a:
	return 0
c:
	n = Fn17772(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto b
}
func Fn18100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, f, k, t, w, l, x, y, z, A, g, n, o, q, C, c i
	var r, D, d, E, F, G, s, H, K i
	var e, L, N, O, P j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if h == f {
		goto a
	}
	k = (h-f)>>2*78 + -1
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = *I(p.Add(a, v(u(l0))+16))
	l = t + w
	if k != l {
		g = l
		n = f
		goto c
	}
	Fn18106(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, v(u(l0))+4))
	g = y + z
	n = A
c:
	o = 78
	q = base.I32_div_u_s(g, o)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n+q<<2)), 0, 4)))
	c = C + (g-q*o)*52
	e = 0
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = L
	r = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = N
	*J(p.Add(a, v(u(c))+16)) = e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = D
	O = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(c))+16)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = e
	d = 0
	*I(p.Add(a, v(u(l1))+24)) = d
	*J(p.Add(a, v(u(l1))+16)) = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = G
	*I(p.Add(a, v(u(l1))+28)) = d
	*I(p.Add(a, v(u(l1))+32)) = d
	*I(p.Add(a, v(u(l1))+36)) = d
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = P
	s = 48
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(H)
	K = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = K + 1
	return
a:
	k = 0
	goto b
d:
	return
}
func Fn18102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, s, t, g, l, n, o, q, r, w, h, x, d, c, y, e i
	var z, A, C, D, E, F i
	var f, G, H, K, L j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k != 0 {
		g = k
		goto a
	}
	Fn18108(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+16))
	g = t
a:
	l = *I(p.Add(a, v(u(l0))+4))
	n = 78
	o = base.I32_div_u_s(g, n)
	q = l + o<<2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	w = *I(p.Add(a, v(u(l0))+8))
	if w == l {
		goto c
	}
	h = r + (g-o*n)*52
d:
	if h != r {
		d = h
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	d = x + 4056
e:
	c = d + -52
	f = 0
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-44)), 0, 8))) = H
	*J(p.Add(a, v(u(c))+16)) = f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = y
	K = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(c))+16)) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = f
	e = 0
	*I(p.Add(a, v(u(l1))+24)) = e
	*J(p.Add(a, v(u(l1))+16)) = f
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = C
	*I(p.Add(a, v(u(l1))+28)) = e
	*I(p.Add(a, v(u(l1))+32)) = e
	*I(p.Add(a, v(u(l1))+36)) = e
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = L
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))) = b(D)
	E = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = E + -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = F + 1
	return
b:
	return
c:
	h = 0
	goto d
}
func Fn18211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, k, l, c, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if e != 0 {
		goto a
	}
	f = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3384, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3444, 4)))
	j = Fn18212(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		d = 0
		goto c
	}
a:
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		goto d
	}
	c = l0 + 24
e:
	d = c
c:
	return d
b:
	return 0
d:
	c = 0
	goto e
}
func Fn18321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = l2
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn11139(m, l0, f+1, 0)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
	*I(p.Add(c, u(l0))) = g
	*I(p.Add(c, v(u(l0))+4)) = a
	d = g
e:
	if a == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d, l1, a)
	e = d
b:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+a)), 0, 1))) = b(j)
	return l0
c:
	Fn11140(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		e = l0
		goto b
	}
	d = l0
	goto e
a:
	return 0
}
func Fn18913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, h, l, o, n, e, c, f, q, r, s, k, g, t, w, d i
	var E, F, G, x, H, K, y, z i
	var A, C, L j
	D = m.G0
	h = D - 16
	m.G0 = h
	l = l1 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto c
	}
	k = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	w = 1
	d = Fn18926(m, l1+8, w, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	base.MemoryCopy(m, d+16, l3, i(40))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = L
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = F
	*I(p.Add(a, u(g))) = d
	G = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, d)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = K + 1
	y = d
	z = w
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = h + 16
	return
c:
	A = Fn65705(m, l2)
	a = m.M
	e = l
	f = o
	n = e
	c = f
b:
	C = Fn65705(m, c+16)
	a = m.M
	if C <= A {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		n = e
		c = f
		goto b
	}
	k = c
	g = c
	goto a
h:
	k = c
	g = r
	goto a
g:
	if A <= C {
		k = c
		g = n
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		n = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn18935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, e, f, g, h, r, s, t, d, w, b, k, l, n, o i
	var x, y, z, A j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != q {
		d = c
		goto a
	}
	e = 1
	f = c << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	r = Fn18934(m, l0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != 0 {
		o = e
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	d = t
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	w = *I(p.Add(a, v(u(l0))+4))
	b = w + d<<5
	k = 24
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = x
	l = 16
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = y
	n = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = A
	o = 0
e:
	return o
b:
	h = f
	goto c
d:
	return 0
}
func Fn18965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, e, f, g, h, r, s, t, d, w, b, k, l, n, o i
	var x, y, z, A j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != q {
		d = c
		goto a
	}
	e = 1
	f = c << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	r = Fn18964(m, l0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != 0 {
		o = e
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	d = t
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	w = *I(p.Add(a, v(u(l0))+4))
	b = w + d<<5
	k = 24
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = x
	l = 16
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = y
	n = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = A
	o = 0
e:
	return o
b:
	h = f
	goto c
d:
	return 0
}
func Fn18979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, e, f, g, h, r, s, t, d, w, b, k, l, n, o i
	var x, y, z, A j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != q {
		d = c
		goto a
	}
	e = 1
	f = c << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	r = Fn18978(m, l0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != 0 {
		o = e
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	d = t
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	w = *I(p.Add(a, v(u(l0))+4))
	b = w + d<<5
	k = 24
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = x
	l = 16
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = y
	n = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = A
	o = 0
e:
	return o
b:
	h = f
	goto c
d:
	return 0
}
func Fn19074(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, g, a, f, h, k, l, n, o, e i
	var q j
	d = 0
	g = m.G0
	a = g - 32
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 31, 1))) = b(d)
	f = a + 16
	*I(p.Add(c, v(u(a))+12)) = f
	*I(p.Add(c, v(u(a))+8)) = a + 31
	q = *J(p.Add(c, v(u(a))+8))
	*J(p.Add(c, u(a))) = q
	*I(p.Add(c, v(u(a))+16)) = 14814388
	*I(p.Add(c, v(u(a))+24)) = d
	*I(p.Add(c, v(u(a))+20)) = f
	h = Fn19075(m, l0, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		e = d
		goto b
	}
	l = i(*B(p.Add(c, v(u(a))+31)))
	if l != 1 {
		e = l0
		goto b
	}
	n = Fn25244(m, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	m.G0 = a + 32
	return e
a:
	return 0
}
func Fn19095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, k, l, b, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = c, e, k, t
	c = Fn9813(m, l2, 40)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l3&8192 == 0 {
		goto c
	}
	e = Fn28764(m, l2, 1499227, 8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	x = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 372, 4))))
	k = Fn28765(m, l2, x)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	t = Fn9813(m, l2, 41)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if b == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	r = *I(p.Add(a, v(u(l0))+120))
	Fn25513(m, r, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, l, n, o, q, r, s, t, w i
	var x i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if d != 0 {
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 684, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 232, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 1
	}
b:
	return 0
}
func Fn19120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, l, n, o, q, r, s, t, w i
	var x i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if d != 0 {
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 684, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 236, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 1
	}
b:
	return 0
}
func Fn19163(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, h, k j
	var l, n, f, o, q, r, g, s, t, w, x, y, z, A i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	l = *I(p.Add(a, v(u(l0))+120))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 1))))
	if n != 0 {
		e = c
		goto a
	}
	d = c & 2305843009213693952
	*J(p.Add(a, v(u(l0))+144)) = d
	e = d
a:
	*J(p.Add(a, v(u(l0))+136)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 224, 4)))
	m.T0[q].(func(*base.Module, i))(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+164))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	h = m.T0[t].(func(*base.Module, i) j)(m, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = *J(p.Add(a, v(u(l0))+136))
		*J(p.Add(a, v(u(l0))+136)) = h | k
		x = i(*B(p.Add(a, v(u(l0))+111)))
		y = *I(p.Add(a, v(u(l0))+164))
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 111, 1))))
		A = x | z
		*B(p.Add(a, v(u(l0))+111)) = b(A)
		return
	}
b:
	return
}
func Fn19303(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 40)
	a = m.M
	return
a:
	return
}
func Fn19646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, d, h, e i
	var k, f j
	c = Fn19406(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	h = 8
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9876048
	k = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = k * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		e = -1
	} else {
		e = base.I32_wrap_i64(f)
	}
	*I(p.Add(a, v(u(c))+80)) = e
	return c
}
func Fn19647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, g, d, h, e i
	var k, f j
	c = Fn17414(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	h = 8
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9876048
	k = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = k * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		e = -1
	} else {
		e = base.I32_wrap_i64(f)
	}
	*I(p.Add(a, v(u(c))+80)) = e
	return c
}
func Fn20006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, c, q, r, s, d i
	var f j
	_ = r
	g = m.G0
	b = g - 32
	m.G0 = b
	if l3 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	k = *I(p.Add(a, v(u(l3))+24))
	if h == k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = e
c:
	m.G0 = b + 32
	return d
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 136, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	r = Fn12426(m, c, b+16)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = c
		goto c
	}
b:
	return 0
}
func Fn20008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, c, q, r, s, d i
	var f j
	_ = r
	g = m.G0
	b = g - 32
	m.G0 = b
	if l3 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	k = *I(p.Add(a, v(u(l3))+24))
	if h == k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = e
c:
	m.G0 = b + 32
	return d
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 136, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	r = Fn12428(m, c, b+16)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = c
		goto c
	}
b:
	return 0
}
func Fn20624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, d, e, k, l, n, f, o, q, r, s, g i
	var t j
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2 == 64 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto a
	}
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if k == e {
		f = e
		goto b
	}
	l = *I(p.Add(a, v(u(d))+60))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+l2<<2)), 0, 4)))
	f = n
b:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	q = Fn20625(m, f, d, l3, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	g = s
d:
	m.G0 = c + 16
	return g & 1
a:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 8)))
	g = base.B2i32(t&base.I64_extend_i32_u(l4) != 0)
	goto d
c:
	return 0
}
func Fn20642(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, k, l i
	var c j
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(d)
	c = *J(p.Add(a, v(u(l0))+24))
	if c&16384 == 0 {
	} else {
		e = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(e)
	}
	if c&65536 == 0 {
	} else {
		f = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))) = b(f)
	}
	if c&262144 == 0 {
	} else {
		g = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(g)
	}
	if c&524288 == 0 {
	} else {
		h = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(h)
	}
	if c&1048576 == 0 {
	} else {
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))) = b(k)
	}
	if c&2097152 == 0 {
	} else {
		l = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))) = b(l)
	}
	return
}
func Fn20672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, e, j, k, l, n, o, c, q, f, g i
	_ = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = l3
	h = *I(p.Add(a, v(u(l0))+4))
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+92))
	d = *I(p.Add(a, v(u(l0))+112))
	if u(d) < u(b) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+120)) = 0
c:
	k = *I(p.Add(a, v(u(l0))+124))
	*I(p.Add(a, v(u(l0))+124)) = k + l2
	c = b
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	f = c - q
	if u(c) < u(f) {
		goto e
	}
	g = f
f:
	*I(p.Add(a, v(u(l0))+92)) = g
a:
	return
g:
	l = Fn28764(m, l0+128, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	o = *I(p.Add(a, v(u(l0))+92))
	c = o
	goto d
b:
	e = b - d
	*I(p.Add(a, v(u(l0))+120)) = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if u(j) < u(e) {
		goto g
	}
	goto c
h:
	return
e:
	g = 0
	goto f
}
func Fn20821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, h, j, e, k, l, n, o, f i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1030, 1))) = b(d)
	*B(p.Add(a, v(u(c))+1028)) = b(d)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch g + -1 {
	case 0:
		h = 1
		*B(p.Add(a, v(u(c))+1028)) = b(h)
	case 1:
		j = 1
		*B(p.Add(a, v(u(c))+1030)) = b(j)
	case 2:
		e = 1
		*B(p.Add(a, v(u(c))+1030)) = b(e)
		*B(p.Add(a, v(u(c))+1028)) = b(e)
	default:
	}
	k = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 384, 4))) = 3
	l = Fn20800(m, l0, l1, l0+76)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l != 0 {
		f = d
	} else {
		o = *I(p.Add(a, v(u(c))+76))
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 384, 4))) = 0
		f = l0 + 44
	}
	return f
}
func Fn20903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, c, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var e, y, z, b i
	f = m.G0
	d = f - 16
	m.G0 = d
	c = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, d+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = Fn10178(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = Fn21342(m, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e == 0 {
		goto c
	}
	y = Fn10178(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		b = c
		goto b
	}
c:
	b = 0
b:
	m.G0 = d + 16
	return b
a:
	return 0
}
func Fn20906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, c, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var e, y, z, b i
	f = m.G0
	d = f - 16
	m.G0 = d
	c = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, d+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = Fn10178(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = Fn21342(m, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e == 0 {
		goto c
	}
	y = Fn10178(m, e, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		b = c
		goto b
	}
c:
	b = 0
b:
	m.G0 = d + 16
	return b
a:
	return 0
}
func Fn20940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, k, l, n, e, o, q, r, f, g, s, c i
	var t, w, x j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn16390(m, k, 20000, b+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(e))+136)) = t | w
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = Fn10178(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+12))
	g = *I(p.Add(a, v(u(l0))+32))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 8))) = x
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+148)), 0, 4))) = s
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn22070(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, j, k, l, c, d, n, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10265196
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	b = i(u(f) >> 1)
	*I(p.Add(a, v(u(l0))+312)) = b
	*I(p.Add(a, v(u(l0))+308)) = b
	g = *I(p.Add(a, v(u(l0))+204))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+208))
		Fn9058(m, h)
		a = m.M
	}
	j = *I(p.Add(a, v(u(l0))+180))
	if -1 < j {
	} else {
		k = *I(p.Add(a, v(u(l0))+184))
		Fn9058(m, k)
		a = m.M
	}
	l = *I(p.Add(a, v(u(l0))+108))
	c = 1
	d = i(u(l) >> (uint(c) % 32))
	*I(p.Add(a, v(u(l0))+104)) = d
	*I(p.Add(a, v(u(l0))+100)) = d
	n = *I(p.Add(a, v(u(l0))+44))
	e = i(u(n) >> (uint(c) % 32))
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, v(u(l0))+36)) = e
	return l0
}
func Fn22264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, d, h, k, l i
	var n j
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 10267896
	*I(p.Add(a, v(u(l0))+8)) = 13284
	b = Fn9012(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9959752
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = base.I32_div_s(d-c, i(12))
	Fn22263(m, b+8, c, d, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = b
	return l0
a:
	return 0
b:
	l = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn22277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k i
	var l j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 8678
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = 9916788
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, v(u(l1))+8)) = 8678
	*I(p.Add(a, v(u(l1))+12)) = 9916788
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
func Fn22282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o, q, r, s i
	var t, w j
	_ = l
	d = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	t = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	b = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
b:
	c = 16
	l = Fn22292(m, l0+c, l1+c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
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
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto d
}
func Fn22366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, q, e, r, s, f, g, t, w, h, j, x, k, c i
	var y, z, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	d = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		l = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if e != 0 {
		g = e
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	f = 1
	*I(p.Add(a, v(u(l0))+56)) = f
	g = f
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+g)), 0, 1))) = b(w)
	h = *I(p.Add(a, v(u(l0))+60))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	x = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = x + -1
	*I(p.Add(a, v(u(l0))+60)) = h + 1
	k = 34
	if u(j) < u(k) {
		goto d
	}
	c = k
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	y = Fn22363(m, l0, l1, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = y
b:
	return l
a:
	return 0
d:
	c = j
	goto e
}
func Fn22411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, j, d, k, l, n, o, q, c, r, s, t, w, x i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if e != 1 {
		goto c
	}
	f = Fn22396(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
c:
	j = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = j + 1
	d = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if n != 0 {
		goto a
	}
	o = Fn9813(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
b:
	return 0
a:
	c = Fn22387(m, d, 5, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		return 1
	}
	s = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(s)
	t = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(x)
	return 0
}
func Fn22443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, n, o, b, g, q, r, s, h, j, k, c, l, t i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if e == f {
		c = 0
		goto a
	}
	n = *I(p.Add(a, u(l2)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	b = e
	g = 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2+i(u(b)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b&255<<2)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 109, 1))))
	h = 1
	j = g + (s ^ h)
	k = b + h
	if f != k {
		b = k
		g = j
		goto b
	}
	c = j
a:
	if d == c {
		goto c
	}
	l = 0
	Fn52178(m, 1222, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	return base.B2i32(d != c)
d:
	return 0
}
func Fn22498(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, b, c, n, d, o, q, r, s, t, w, f i
	var g, h, x, k, e j
	l = m.G0
	b = l - 16
	m.G0 = b
	g = 1
	if l0 == 0 {
		e = g
		goto a
	}
	c = l0
	h = g
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn14718(m, d, r, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
	e = -1
a:
	m.G0 = b + 16
	return e
e:
	e = k
	goto a
d:
	x = *J(p.Add(a, v(u(b))+8))
	k = x * h
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if f != 0 {
		c = f
		h = k
		goto c
	}
	goto e
b:
	return 0
}
func Fn22502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, c, n, o, q, r, s, t, d, w, x i
	var b i
	var y, z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, v(u(l1))+12))
	k = Fn16213(m, f, g, h, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = 1
		goto b
	}
	c = 0
	if l3 == c {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	y = m.T0[o].(func(*base.Module, i) j)(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if y&-2305843009213693953 != 0 {
		goto c
	}
	r = *I(p.Add(a, u(l3)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	z = m.T0[s].(func(*base.Module, i) j)(m, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return base.B2i32(z == 0)
b:
	return b
a:
	return 0
c:
	if l0 != 0 {
		goto d
	}
	d = 2
e:
	if l4&d != 0 {
		b = c
		goto b
	}
	w = Fn22503(m, l0, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = w
	goto b
d:
	d = 1
	goto e
}
func Fn22849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, h, n, j, d, k, e, f, o, g i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == l2 {
		goto a
	}
	b = l1
b:
	h = b + 16
	Fn22850(m, c+8, l0, l0+4, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto d
	}
	d = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto e
	}
	g = d
f:
	if g != l2 {
		b = g
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	return
d:
	e = b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != o {
		e = f
		goto g
	}
	g = f
	goto f
}
func Fn22865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, t, f, g, h, w, j, x, y, d, k, z, l, n, A i
	var o, e, C, q, r, D, E, F, G, H i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		if s == 0 {
		} else {
			t = *I(p.Add(a, v(u(c))+12))
			Fn22864(m, c, t)
			a = m.M
			f = 0
			*I(p.Add(a, v(u(c))+12)) = f
			g = *I(p.Add(a, v(u(c))+4))
			if g == f {
			} else {
				h = g << 2
				if h == 0 {
				} else {
					w = *I(p.Add(a, u(c)))
					base.MemoryFill(m, w, i(0), h)
				}
			}
			*I(p.Add(a, v(u(c))+20)) = 0
		}
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
	} else {
		Fn9058(m, j)
		a = m.M
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = x
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(y)
	d = *I(p.Add(a, u(l0)))
	k = 0
	*I(p.Add(a, u(l0))) = k
	if d == k {
	} else {
		if d == 0 {
		} else {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
			Fn22864(m, d, z)
			a = m.M
			l = *I(p.Add(a, u(d)))
			n = 0
			*I(p.Add(a, u(d))) = n
			if l == n {
			} else {
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, d, 44)
			a = m.M
		}
	}
	A = *I(p.Add(a, u(l1)))
	o = 0
	*I(p.Add(a, u(l1))) = o
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	if e == o {
	} else {
		if e == 0 {
		} else {
			C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
			Fn22864(m, e, C)
			a = m.M
			q = *I(p.Add(a, u(e)))
			r = 0
			*I(p.Add(a, u(e))) = r
			if q == r {
			} else {
				Fn9058(m, q)
				a = m.M
			}
			Fn9018(m, e, 44)
			a = m.M
		}
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1736, 4)))
	Fn22867(m, l1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return 0
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = i(*B(p.Add(a, v(u(l0))+8)))
	return (base.B2i32(G != 0) | H) & 1
}
func Fn22890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, k, c, l, n, d, e, o, q, r i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 1))))
	if h&1 != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = k & (l2 ^ -1)
	*I(p.Add(a, v(u(l0))+12)) = c
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = 0
	e = l&-2 | base.B2i32((n^c)&-3073 != d)
	*I(p.Add(a, v(u(l0))+8)) = e
	if e == d {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	*J(p.Add(a, u(b))) = f
	m.T0[q].(func(*base.Module, i, i, i))(m, l0, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23068(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, k, d, e, l, n, o i
	var q, r, f, s j
	g = m.G0
	b = Fn9012(m, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	l = m.T0[e].(func(*base.Module, i) i)(m, base.I32_wrap_i64(f))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+16)) = l
b:
	return b
a:
	return 0
c:
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, b, 32)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn23070(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, k, d, e, l, n, o i
	var q, r, f, s j
	g = m.G0
	b = Fn9012(m, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	l = m.T0[e].(func(*base.Module, i) i)(m, base.I32_wrap_i64(f))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+16)) = l
b:
	return b
a:
	return 0
c:
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, b, 32)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn23093(m *base.Module, l0 int32) {
	a := m.M
	var d, b, f, c, j, k, g, l, e, h, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if b == f {
			e = b
			h = d
		} else {
			c = f + -12
			for {
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn9058(m, k)
					a = m.M
				}
				if c != b {
					c = c + -12
					continue
				}
				break
				break
			}
			g = *I(p.Add(a, u(l0)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			e = l
			h = g
		}
		*I(p.Add(a, v(u(d))+4)) = b
		n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return
}
func Fn23143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, e, b, k, l, f, d, g, n, o, q, r, s, t, h i
	var w i
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = 1
	b = Fn23135(m, l0, c+12, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l == 0 {
		goto c
	}
	f = 0
	d = f
	g = f
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6208, 4)))
	Fn52306(m, q, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = g + 1
	w = *I(p.Add(a, v(u(b))+8))
	if u(h) < u(w) {
		d = d + 4
		g = h
		goto d
	}
c:
	Fn9058(m, b)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn23162(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 10274716
	*I(p.Add(a, v(u(l0))+4)) = 10275044
	*I(p.Add(a, u(l0))) = 10274696
	b = l0 + -8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10274676
	c = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+36))
	Fn9058(m, d)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	e = Fn8423(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn8075(m, l0+56)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return b
	}
b:
	return 0
}
func Fn23317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, e, l, n, d, o, q, r, s, g, f, t, w i
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(h)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1352, 4)))
	if u(j) <= u(c) {
		f = c
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+1348))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k+c<<2)), 0, 4)))
	if e == 0 {
		f = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	d = m.T0[n].(func(*base.Module, i, i, i) i)(m, e, l1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+112)) = d
	q = *I(p.Add(a, v(u(l1))+1352))
	if u(q) <= u(d) {
		g = 0
		goto c
	}
	r = *I(p.Add(a, v(u(l1))+1348))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+d<<2)), 0, 4)))
	g = s
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = g
	f = d
a:
	Fn23242(m, l1, f, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		w = *I(p.Add(a, v(u(l0))+28))
		return w + 1
	}
b:
	return 0
}
func Fn23462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, h i
	var e j
	b = Fn9013(m, 48, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn23847(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	return base.B2i32(b == 0)
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = e
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = c
	*I(p.Add(a, u(b))) = 10277556
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+8)) = 10277416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+188)) = d + 1
	h = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d<<2)), 0, 4))) = b
	goto c
a:
	return 0
}
func Fn23463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, f, l, b, c, n, o, q, g, r, s, h, d, t, w i
	var x, j i
	if l1 == 0 {
		goto b
	}
	e = l1
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	f = k + -1
	*I(p.Add(a, v(u(l0))+188)) = f
	l = *I(p.Add(a, v(u(l0))+180))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l+f<<2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if c == 0 {
		d = b
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(b))+40)) = g
	r = *I(p.Add(a, v(u(l0))+180))
	s = *I(p.Add(a, v(u(l0))+188))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<2)), 0, 4)))
	if h == g {
		goto e
	}
	d = h
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	j = e + -1
	if j != 0 {
		e = j
		goto c
	}
b:
	return
a:
	return
}
func Fn23754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, q, r, e, c, s, t, w, x, y, f i
	var g, d, z, A, C, D, E i
	var F j
	_ = k
	h = m.G0
	b = h - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*I(p.Add(a, v(u(b))+4)) = b + 8
	k = Fn23752(m, l0, l1, l2, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6323, 1))))
	if n != 0 {
		f = 1
		goto b
	}
	o = Fn23743(m, b, l1, b+4, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
b:
	g = b + 4
	d = *I(p.Add(a, v(u(b))+8))
	if d == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn18742(m, g, z)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn18742(m, g, A)
	a = m.M
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < C {
		goto d
	}
	D = *I(p.Add(a, v(u(d))+16))
	E = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
d:
	Fn9058(m, d)
	a = m.M
c:
	m.G0 = b + 16
	return f
a:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = b + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn18742(m, e, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn18742(m, e, t)
	a = m.M
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	return 0
}
func Fn23827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, b, e, j, f, k, g, l, n, c, o, q, d i
	_, _ = k, q
	h = m.G0
	b = h - 512
	m.G0 = b
	if l6 == 0 {
		goto c
	}
	e = Fn23826(m, l6, l6, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e != 0 {
		d = e
		goto a
	}
	g = b
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	c = m.T0[n].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, l2, l3, l4, l5, g, l7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l6 != 0 {
		d = c
		goto a
	}
	if c == 0 {
		d = c
		goto a
	}
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17902520), 4))), base.Ui32(i(1))))
	d = c
a:
	m.G0 = b + 512
	return d
c:
	f = 0
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(17902520), 4))), base.Ui32(i(1))))
	g = f
	goto d
b:
	return 0
}
func Fn24182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, J, l, b, g, z, K, s, L, A, B, n, o, N, x, O i
	var C, d, P, h, c, j, D, Q, t, R, E, F, q, r, S, y i
	var T, G, e, U, H, V, W, w i
	f = 0
	J = m.G0
	l = J - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l1
	w = l0 + i(k[18])
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if b == f {
		d = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	z = base.I32_popcnt(b)
	if 1 < u(z) {
		goto h
	}
	s = (b + -1) & g
c:
	L = *I(p.Add(a, u(w)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(L+s<<2)), 0, 4)))
	if A == 0 {
		d = f
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if B == 0 {
		d = f
		goto a
	}
	n = B
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == g {
		goto j
	}
	if 1 < u(z) {
		goto k
	}
	x = o & (b + -1)
d:
	if x != s {
		d = f
		goto a
	}
l:
	C = *I(p.Add(a, u(n)))
	if C != 0 {
		n = C
		goto i
	}
	d = f
a:
	if d == 0 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if P != 0 {
		goto n
	}
	H = 0
o:
	m.G0 = l + 16
	return H
p:
	Fn12960(m, 444521)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn12960(m, 444521)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if u(g) < u(b) {
		s = g
		goto c
	}
	K = base.I32_rem_u_s(g, b)
	s = K
	goto c
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if O != g {
		goto l
	}
	d = n
	goto a
k:
	if u(o) < u(b) {
		x = o
		goto d
	}
	N = base.I32_rem_u_s(o, b)
	x = N
	goto d
n:
	h = 0
	c = *I(p.Add(a, v(u(w))+4))
	if c == h {
		e = h
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	D = base.I32_popcnt(c)
	if 1 < u(D) {
		goto q
	}
	t = (c + -1) & j
f:
	R = *I(p.Add(a, u(w)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(R+t<<2)), 0, 4)))
	if E == 0 {
		e = h
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		e = h
		goto b
	}
	q = F
r:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == j {
		goto s
	}
	if 1 < u(D) {
		goto t
	}
	y = r & (c + -1)
g:
	if y != t {
		e = h
		goto b
	}
u:
	G = *I(p.Add(a, u(q)))
	if G != 0 {
		q = G
		goto r
	}
	e = h
b:
	if e == 0 {
		goto p
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	H = U
	goto o
q:
	if u(j) < u(c) {
		t = j
		goto f
	}
	Q = base.I32_rem_u_s(j, c)
	t = Q
	goto f
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if T != j {
		goto u
	}
	e = q
	goto b
t:
	if u(r) < u(c) {
		y = r
		goto g
	}
	S = base.I32_rem_u_s(r, c)
	y = S
	goto g
e:
	return 0
}
func Fn24222(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, e, b, k, l, n, o, f, g, h, q, r, s i
	_ = n
	j = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		goto b
	}
	e = d
c:
	b = e + -12
	*I(p.Add(a, v(u(l0))+8)) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if c != f {
		e = f
		goto c
	}
b:
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, h+16, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	return l0
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var g, a, e, d, f, k, o, q, r, s, l i
	var n j
	g = l4
	a = Fn12992(m, l0, l1)
	c = m.M
	n = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = n
	e = 1
	*I(p.Add(c, v(u(a))+136)) = e
	*B(p.Add(c, v(u(a))+132)) = b(e)
	*I(p.Add(c, v(u(a))+128)) = e
	d = 0
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = l2
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = n
	f = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = f
	*B(p.Add(c, v(u(a))+216)) = b(f)
	*B(p.Add(c, v(u(a))+212)) = b(f)
	*I(p.Add(c, u(a))) = 10008424
	k = 1
	o = g ^ k
	*B(p.Add(c, v(u(a))+198)) = b(o)
	*B(p.Add(c, v(u(a))+170)) = b(g)
	q = 255
	*B(p.Add(c, v(u(a))+98)) = b(q)
	*I(p.Add(c, v(u(a))+48)) = 2
	*I(p.Add(c, v(u(a))+44)) = 15060140
	r = 31
	*B(p.Add(c, v(u(a))+104)) = b(r)
	*I(p.Add(c, v(u(a))+80)) = 16777216
	s = *I(p.Add(c, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		l = k
	} else {
		l = 3
	}
	*I(p.Add(c, v(u(a))+52)) = l
	return a
}
func Fn24315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10069424
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10060120
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f, x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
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
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	t = 256
	*H(p.Add(a, v(u(l0))+96)) = h(t)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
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
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	y = 5
	*B(p.Add(a, v(u(l0))+98)) = b(y)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9843980
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10059348
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10058576
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+176)) = g
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 10722740
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+176)) = g
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 9867424
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+176)) = g
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 9866604
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+176)) = g
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 10721956
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, k, d j
	var s, l, e, t, w, f, x, n, o, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+176)) = g
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 10721132
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	return l0
}
func Fn24811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, h, f, j, b, k, l, n, o, q, e i
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	if h == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 829202
	f = 0
	Fn52178(m, 1314, f, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 16
	return e
c:
	b = 0
	k = *I(p.Add(a, v(u(d))+76))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = Fn26118(m, k, l1, l, n, b, b, 3, b, b, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		e = b
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = 70
	e = l0 + 28
	goto b
a:
	return 0
}
func Fn24995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, k, l, e, n, o, q, b, r, s, f i
	var g j
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	n = Fn15133(m, l1, 4096, e, d, -1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = 4294967604
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	b = 0
	r = Fn23748(m, l1, e, b, 100948, 5, b, b, b, b, c, b, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
b:
	m.G0 = c + 16
	return f
a:
	return 0
}
func Fn25047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, d, j, k, l, c i
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l1
	Fn25044(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))) = b(g)
	h = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, v(u(l0))+16))
	if u(h-d) < 16 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = d + 16
	c = d
c:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = c
d:
	*I(p.Add(a, v(u(l0))+52)) = c
	return 0
a:
	return 0
b:
	j = Fn52150(m, l0+12, 16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25112(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, j, k, b, l, n, c, f, o, g, q, e, r i
	h = m.G0
	d = h - 16
	m.G0 = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn18321(m, d+4, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if c < 0 {
		f = n
	} else {
		f = c
	}
	switch f {
	case 0:
		e = 0
	case 1:
		o = *I(p.Add(a, u(b)))
		if c < 0 {
			g = o
		} else {
			g = b
		}
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		e = base.B2i32(q&223 != 78)
	default:
		e = 1
	}
	if -1 < c {
	} else {
		r = *I(p.Add(a, u(b)))
		Fn9058(m, r)
		a = m.M
	}
	m.G0 = d + 16
	return e
}
func Fn25125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, h, j, k, l, n, o, c, g, q, r, s, d, t, w i
	var x, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if h != 0 {
		goto d
	}
	j = Fn15143(m, l1, 8, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	b = 1
b:
	return b
c:
	b = 0
	goto b
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	c = 1
	g = 0
	q = Fn15133(m, l1, c, f, g, -1, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+16))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = d
	t = Fn15133(m, l1, 8, o, d, -1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = l
	if t != 0 {
		b = c
		goto b
	}
	goto c
a:
	return 0
}
func Fn25137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, e, b, h, c, l, n, f, o, d, q, r, s, t i
	var w j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 344, 4)))
	if e == 0 {
		goto b
	}
	b = e
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 492, 1))))
	if h != 1 {
		goto d
	}
	c = *I(p.Add(a, v(u(b))+100))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	Fn28157(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn28163(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	f = *I(p.Add(a, v(u(b))+212))
	if f != 0 {
		b = f
		goto c
	}
b:
	o = 0
	w = *J(p.Add(a, base.MemoryEA(m, 0, 14768948, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = w
	d = *I(p.Add(a, v(u(l0))+v(k[19])))
	if d == o {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(s))
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
	return
a:
	return
}
func Fn25178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, n, b, d, o, q, e, f, g, r, c, s, t, w i
	var x j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l != 1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = d + 1
		o = *I(p.Add(a, u(b)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		e = 2
		f = 51
		g = base.I32_div_u_s(d, f)
		r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(e)%32)+g<<(uint(e)%32))), 0, 4)))
		c = r + (d-g*f)*20
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = s
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = t
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = w
		x = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, v(u(l0))+144)) = base.I64_rotl(x, j(32))
	}
	return 0
}
func Fn25275(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, q, h, b, j, k, c, r, s, t, l, e, f, n, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if u(g) <= u(d) {
		o = 0
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+12))
	h = 0
	b = q + d*88
	j = g - d
	k = h
	c = h
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4)))
	switch r + -6 {
	case 0:
		e = 1
		f = c
		goto c
	case 1:
		goto d
	default:
		l = c
	}
e:
	e = k
	f = l
c:
	n = j + -1
	if n != 0 {
		b = b + 88
		j = n
		k = e
		c = f
		goto b
	}
	o = e & f
a:
	return o & 1
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	l = base.B2i32(t != -2) | c
	goto e
}
func Fn25300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, d, o, q, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4))) = c
	g = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, v(u(l1))+228)) = g
	h = *I(p.Add(a, v(u(l0))+244))
	j = 1
	*B(p.Add(a, v(u(l1))+88)) = b(j)
	*I(p.Add(a, v(u(l1))+232)) = h
b:
	f = 0
c:
	return f
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 448, 4)))
	l = Fn25237(m, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		f = 1
		goto c
	}
	d = *I(p.Add(a, v(u(l1))+236))
	*I(p.Add(a, v(u(l0))+248)) = d
	o = *I(p.Add(a, v(u(l1))+228))
	*I(p.Add(a, v(u(l0))+240)) = o
	q = *I(p.Add(a, v(u(l1))+232))
	if d != 0 {
		goto e
	}
	e = l0 + 240
f:
	*I(p.Add(a, v(u(l0))+244)) = e
	goto b
d:
	return 0
e:
	e = q
	goto f
}
func Fn25489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, q, h, f, b, r, j, s, k, t, w, g, l, n i
	var c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if u(l1) < u(e) {
		c = d
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+44))
	if u(o) < u(l1) {
		c = d
		goto a
	}
	if u(l1) <= u(e) {
		c = d
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1736, 4)))
	f = 1
	b = e
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if j == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+44))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, h, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if k == 0 {
		goto b
	}
	g = f
	l = b + k + -1
e:
	n = l + 1
	if u(n) < u(l1) {
		f = g
		b = n
		goto c
	}
	c = g
a:
	return c
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = f + base.B2i32(w == 10)
	l = b
	goto e
d:
	return 0
}
func Fn25556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g, h i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
		d = l1 + 4
		e = l0 + 8
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if f != e {
		} else {
			*I(p.Add(a, v(u(l0))+16)) = d
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
		if l2 == 0 {
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4))) = l1
			g = *I(p.Add(a, v(u(b))+132))
			*I(p.Add(a, u(l1))) = g
			*I(p.Add(a, v(u(b))+132)) = l1
			h = *I(p.Add(a, v(u(b))+128))
			*I(p.Add(a, v(u(b))+128)) = h + 1
		}
	}
	return
}
func Fn25666(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var g, h, k, e, r, b, l, s, n i
	var c, t, o, w, f, d, q j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if u(g) <= u(l2) {
		q = 0
	} else {
		h = *I(p.Add(a, v(u(l0))+16))
		k = 2
		e = h + l2<<(uint(k)%32)
		c = 0
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			b = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
			if b == 0 {
				d = c
			} else {
				t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
				if t&l1 == 0 {
					d = c
				} else {
					o = 0
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
					if l == 0 {
						f = o
					} else {
						s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
						if s != 0 {
							f = o
						} else {
							w = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8)))
							f = w
						}
					}
					d = f | c
				}
			}
			n = e + 4
			if u(n) < u(h+g<<(uint(k)%32)) {
				e = n
				c = d
				continue
			}
			break
			break
		}
		q = d
	}
	return q
}
func Fn26099(m *base.Module, l0 int32) int32 {
	e := m.M
	var f, a, b, c, d i
	if l0 != 21 {
		goto a
	}
	f = m.G1
	a = *I(p.Add(e, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	if a == 0 {
		goto a
	}
	b = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 1968, 4)))
	if b < 2 {
		goto b
	}
	c = 17905004
c:
	if b != 0 {
		goto d
	}
	d = 17905004
e:
	return d
a:
	return l0*12 + 17904752
b:
	c = 17905172
	goto c
d:
	d = c
	goto e
}
func Fn26123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, k, l, n, d, o i
	var q, r, s j
	if l1 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 0 {
		goto b
	}
a:
	c = Fn26130(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if c != 0 {
		g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 117, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 117, 2))) = h(g)
		k = i(*B(p.Add(a, v(u(l1))+24)))
		*B(p.Add(a, v(u(c))+24)) = b(k)
		q = *J(p.Add(a, v(u(l1))+16))
		*J(p.Add(a, v(u(c))+16)) = q
		l = i(*H(p.Add(a, v(u(l1))+25)))
		*H(p.Add(a, v(u(c))+25)) = h(l)
		n = i(*B(p.Add(a, v(u(l1))+116)))
		*B(p.Add(a, v(u(c))+116)) = b(n)
		r = *J(p.Add(a, v(u(l1))+72))
		*J(p.Add(a, v(u(c))+72)) = r
		s = *J(p.Add(a, v(u(l1))+80))
		*J(p.Add(a, v(u(c))+80)) = s
		d = 28
		base.MemoryCopy(m, c+d, l1+d, i(44))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 119, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 119, 1))) = b(o)
		return c
	}
b:
	return l1
c:
	return 0
}
func Fn26227(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	var b, c, d, e, f, g, h, j, k, a, l, n, o, q i
	b = Fn9478(m, l1)
	c = Fn52246(m, l0, l1, b, 2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn52246(m, l0, 1555618, 1, 2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn52246(m, l0, 1021240, 1, 2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn52246(m, l0, 1555618, 1, 2)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	a = 0
	l = Fn26220(m, l0, l2)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn52246(m, l0, 1555618, 1, 2)
	q = m.ExcPending
	if q == 0 {
		return base.B2i32(e != a) + base.B2i32(c != a) + base.B2i32(g != a) + l + base.B2i32(j != 0) + base.B2i32(o != 0)
	}
a:
	return 0
}
func Fn26259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, l, d, e, a, g, n, c, f, o, h i
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 268, 4)))
	k = *I(p.Add(b, v(u(l0))+32))
	l = *I(p.Add(b, v(u(l0))+168))
	d = j
	e = 0
b:
	a = i(u(d+e) >> 1)
	g = Fn26263(m, l+a*k*20, l3, l1, l2)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if g < 1 {
		goto d
	}
	c = d
	f = a + 1
e:
	if u(f) < u(c) {
		d = c
		e = f
		goto b
	}
	h = c
f:
	return h
a:
	return a
g:
	if l2 == 0 {
		goto a
	}
	if l1 != 0 {
		goto a
	}
	o = *I(p.Add(b, v(u(l0))+268))
	h = a + base.B2i32(u(a) < u(o))
	goto f
d:
	if g == 0 {
		goto g
	}
	c = a
	f = e
	goto e
c:
	return 0
}
func Fn26302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, k j
	var r, s, l, n, c, t, d, w, o, x, q i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
	r = base.B2i32(e&(f^-1) != 0)
	if e&(f^-1) != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 524, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == n {
		goto a
	}
	c = l
	b = e
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1060, 4)))
	if t == 0 {
		k = b
		goto c
	}
	d = *I(p.Add(a, v(u(c))+520))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	o = w + 1
	*I(p.Add(a, v(u(d))+60)) = o
	g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, v(u(l0))+16)) = g | b
	x = *I(p.Add(a, v(u(d))+56))
	if x != o {
		goto a
	}
	h = b & (g ^ -1)
	*J(p.Add(a, v(u(l0))+16)) = h
	k = h
c:
	q = *I(p.Add(a, v(u(c))+524))
	if q != n {
		c = q
		b = k
		goto b
	}
a:
	return r
}
func Fn26533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, e, d, f, x, y, z i
	var g, A, h, j, B, b i
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 672, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 8 {
		b = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if w == 0 {
		b = c
		goto a
	}
	e = 0
	d = e
	f = e
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+d)), 0, 4)))
	g = Fn26507(m, x, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = base.B2i32(g != 0)
	if g != 0 {
		b = h
		goto a
	}
	j = f + 1
	B = *I(p.Add(a, v(u(l0))+128))
	if u(j) < u(B) {
		d = d + 4
		f = j
		goto c
	}
	b = h
a:
	return b
b:
	return 0
}
func Fn26534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, e, d, f, x, y, z i
	var g, A, h, j, B, b i
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 672, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 8 {
		b = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if w == 0 {
		b = c
		goto a
	}
	e = 0
	d = e
	f = e
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+d)), 0, 4)))
	g = Fn26507(m, x, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = base.B2i32(g != 0)
	if g != 0 {
		b = h
		goto a
	}
	j = f + 1
	B = *I(p.Add(a, v(u(l0))+128))
	if u(j) < u(B) {
		d = d + 4
		f = j
		goto c
	}
	b = h
a:
	return b
b:
	return 0
}
func Fn26661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, d, k, l, c, n, o, q, e, f, r, s i
	_, _ = h, r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	h = Fn28764(m, l1, 853698, 23)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 800, 4)))
	if d != 0 {
		goto b
	}
	c = 0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 804, 4)))
	if n == 0 {
		e = c
		goto d
	}
	o = Fn26654(m, l1, c, 1021200, 1017055)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = o
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 808, 4)))
	if f == 0 {
		goto e
	}
	r = Fn26654(m, l1, e, 1021069, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	return 1
a:
	return 0
b:
	k = Fn26654(m, l1, 0, 1020967, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto c
}
func Fn26811(m *base.Module, l0 float32) float32 {
	var d, e i
	var a, b, g, c, h, j f
	d = base.I32_reinterpret_f32(l0)
	e = i(u(d)>>23) & 255
	if 149 < u(e) {
		j = l0
		goto a
	}
	if 125 < u(e) {
		goto c
	}
	return base.F32_mul(l0, f(0))
a:
	return j
c:
	a = base.F32_abs(l0)
	b = base.F32_sub(base.F32_add(base.F32_add(a, f(8.388608e+06)), f(-8.388608e+06)), a)
	if base.F32_gt(b, f(0.5)) == 0 {
		goto d
	}
	c = base.F32_add(base.F32_add(a, b), f(-1))
b:
	if d < 0 {
		goto e
	}
	h = c
f:
	j = h
	goto a
d:
	g = base.F32_add(a, b)
	if base.F32_le(b, f(-0.5)) == 0 {
		c = g
		goto b
	}
	c = base.F32_add(g, f(1))
	goto b
e:
	h = base.F32_neg(c)
	goto f
}
func Fn27139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, q, r, g, s, h, j, c, k, d, l, t, w, x, n i
	var y, z, A, b, o, C i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 4)))
	if f == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	r = *I(p.Add(a, v(u(e))+128))
	base.MemoryCopy(m, q, r, f)
b:
	g = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 364, 4)))
	if s == 0 {
		goto c
	}
	h = 0
	j = l1
	c = h
	k = h
	d = g
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 0 {
		b = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x+c)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 107, 1))))
	if y&2 == 0 {
		b = d
		goto a
	}
	Fn10656(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, u(l0)))
	b = A
a:
	o = k + 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 364, 4)))
	if u(o) < u(C) {
		j = l
		c = c + 4
		k = o
		d = b
		goto d
	}
c:
	return
e:
	return
}
func Fn27161(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, c, e, h, l, n, o, q, r, s, f i
	var t j
	g = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))))
	c = 1
	*B(p.Add(a, v(u(l0))+v(k[20]))) = b(c)
	e = i(*B(p.Add(a, v(u(l0))+v(k[21]))))
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(c)
	h = Fn14753(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		f = c
		goto b
	}
	n = Fn28316(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn28313(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = n | q
b:
	*B(p.Add(a, v(u(l0))+v(k[20]))) = b(d)
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(e)
	return f
a:
	s = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(e)
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn27197(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, e, j, f, k, l, n, o, d, q, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn9478(m, l0)
	a = m.M
	if c != 0 {
		goto c
	}
	d = 3119
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	Fn52178(m, d, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = 1
d:
	m.G0 = b + 16
	return g
c:
	e = 1059
	if 192 < u(c) {
		d = e
		goto a
	}
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, l0, l0+c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if u(n) < 65 {
		g = j
		goto d
	}
	d = e
	goto a
b:
	return 0
}
func Fn27205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, d, c, e, n, o, q, r, s, f, g i
	var t j
	h = m.G0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 193, 1))))
	if l&16 != 0 {
		g = 0
		goto b
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))))
	c = 1
	*B(p.Add(a, v(u(l0))+v(k[20]))) = b(c)
	e = i(*B(p.Add(a, v(u(l0))+v(k[21]))))
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(c)
	n = Fn28316(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = c
		goto c
	}
	q = Fn28312(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
c:
	*B(p.Add(a, v(u(l0))+v(k[20]))) = b(d)
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(e)
	g = f
b:
	return g
a:
	s = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(e)
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn27453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, j, k, l, c, d, n, o, q, r, b, s, e, t, w, x i
	var y, f, g, z, A, B i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	c = 2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(c)%32)+l3<<(uint(c)%32))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 368, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = Fn14705(m, h, j, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 120, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, e, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	if x != 0 {
		goto c
	}
	g = 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	m.T0[A].(func(*base.Module, i, i, i))(m, f, b, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	return base.B2i32(b != 0)
a:
	return 0
c:
	g = 1024
	goto d
}
func Fn27782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, d, j, k, l, n i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	c = Fn9646(m, b+4, 9359917)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 824, 4)))
	d = h & 32768
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, k, l&2147483647)
	a = m.M
b:
	if d != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 828239
	Fn52178(m, 1227, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
}
func Fn28345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, j, k, l i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	c = *I(p.Add(a, v(u(l3))+4))
	if u(e-c) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(l3))+4)) = c + 8
	b = c
c:
	if b == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, u(l2))) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = k + 1
	l = *I(p.Add(a, v(u(l0))+4))
	if l != l2 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = b
a:
	return base.B2i32(b == 0)
b:
	f = Fn52150(m, l3, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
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
func Fn28585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, k, f, g, d, l, n, o, q, r, s, t, h, e i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k != c {
		e = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == g {
		goto c
	}
	d = f
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l, n, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		e = c
		goto a
	}
	Fn28586(m, l1, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = d + 4
	if h != g {
		d = h
		goto d
	}
c:
	e = 0
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn28590(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, f, e, k, l, n, o, q, r, g, s, h, c, t i
	_ = o
	j = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == f {
		c = d
		goto a
	}
	e = d
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = e + 4
	if g != f {
		e = g
		goto b
	}
	s = 0
	*B(p.Add(a, u(l0))) = b(s)
	h = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = h
	c = h
a:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, t-c)
	a = m.M
d:
	return l0
c:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn28676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, k, b, c, l, n, f, g, h, j, o i
	d = 0
	e = Fn28611(m, l0, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if u(e+1) < 2 {
		goto b
	}
	b = e
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 7 < u(b) {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l != 254 {
		goto c
	}
	g = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = g
	return 0
b:
	return -1
a:
	return 0
d:
	h = 0
	j = Fn28611(m, l0, h, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 2 <= u(j+1) {
		b = j
		goto e
	}
	goto b
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 1))))
	if n&2 == 0 {
		goto g
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	if f == 27 {
		goto d
	}
	if f == 41 {
		goto d
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = c
	g = b
	goto f
}
func Fn28732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, j, f, k, l, n, d, c, o, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(l1) < u(h) {
		goto b
	}
	e = 1153
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = e
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(j)
	f = 0
	Fn52178(m, e, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901560, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	d = (l1 + 4095) & -4096
	c = Fn52207(m, l, n, d|7, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1041
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(g)
	return g
a:
	return 0
c:
	*I(p.Add(a, v(u(l0))+40)) = d
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+8)) = c + d
	return 0
}
func Fn29001(m *base.Module) {
	a := m.M
	var B, C, g, l, n, D, E, b, o, q, r, s, t, F, G, c i
	var w, x, y, z, A, d, H i
	var h, K, L, N, e, O, P, Q, R, S, T, f, U, V, W, X j
	var Y, Z j
	B = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18366932, 4))) = B
	C = m.G0
	g = C - 32
	l = g + 16
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = h
	n = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = h
	K = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, 18366908, 0, 8))) = K
	L = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, 18366916, 0, 8))) = L
	N = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, 18366924, 0, 8))) = N
	D = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18366984, 4))) = D
	E = m.G0
	b = E - 48
	o = b + 8
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	q = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	r = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	s = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	t = b + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	O = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, 18366936, 0, 8))) = O
	P = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, 18366944, 0, 8))) = P
	Q = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, 18366952, 0, 8))) = Q
	R = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, 18366960, 0, 8))) = R
	S = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, 18366968, 0, 8))) = S
	T = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, 18366976, 0, 8))) = T
	F = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18367036, 4))) = F
	G = m.G0
	c = G - 48
	w = c + 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = f
	x = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = f
	y = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = f
	z = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = f
	A = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	U = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, 18366988, 0, 8))) = U
	V = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, 18366996, 0, 8))) = V
	W = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, 18367004, 0, 8))) = W
	X = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, 18367012, 0, 8))) = X
	Y = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, 18367020, 0, 8))) = Y
	Z = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, 18367028, 0, 8))) = Z
	d = Fn9013(m, 12, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		return
	}
	if d == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
		*I(p.Add(a, v(u(d))+4)) = d
		*I(p.Add(a, u(d))) = d
	}
	*I(p.Add(a, k[13])) = d
	return
}
func Fn29097(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, c, j, k, l, d, n, o, q, r i
	_, _ = k, r
	e = 372316
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(e))
	f = 146
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(f))
	g = 1
	base.AtomicStore32_8(m, l0, i(137), g)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&15 != 0 {
		goto a
	}
	c = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if j == c {
		goto b
	}
a:
	k = Fn9547(m, l0, 0)
	a = m.M
b:
	l = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(l))
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(d))
	base.AtomicStore32_8(m, l0, i(137), d)
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+112)) = 146
	*I(p.Add(a, v(u(l0))+124)) = 372316
	Fn29098(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = 0
		*B(p.Add(a, v(u(l0))+136)) = b(q)
		*I(p.Add(a, v(u(l0))+116)) = 148
		*I(p.Add(a, v(u(l0))+128)) = 372316
		r = Fn9550(m, l0)
		a = m.M
		return
	}
	return
}
func Fn29103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, g, h, b, A, B, k, C, D, E, F, G, H, l, n i
	var c, d, o, q, r, e, s, t, f, K, w i
	var x, L, N j
	_, _ = A, D
	y = m.G0
	Fn29104(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	l = (G-H)>>2 + -1
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	c = l
e:
	d = 2
	o = c + -1
	q = i(u(o) >> 1)
	r = n + q<<(uint(d)%32)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	t = n + c<<(uint(d)%32)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	if K != d {
		goto f
	}
	if s == 2 {
		goto c
	}
a:
	w = 0
g:
	return w
d:
	g = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if g == 0 {
		goto h
	}
	m.ExcPending = 1
b:
	return 0
h:
	h = i(x)
	m.G0 = y
	b = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 10839988
	*I(p.Add(a, u(b))) = 0
	A = Fn9026(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if C != k {
		goto i
	}
	D = Fn9042(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	w = k
	goto g
i:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto b
c:
	*I(p.Add(a, u(r))) = f
	*I(p.Add(a, u(t))) = e
	if 1 < u(o) {
		c = q
		goto e
	}
	goto a
f:
	if s == 2 {
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8)))
	if N < L {
		goto a
	}
	goto c
	goto c
}
func Fn29115(m *base.Module, l0 int32) {
	a := m.M
	var c, b, g, h, d, e, j, n, o, q, k, r, f, l, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == g {
		f = b
		l = c
		goto b
	}
	h = g
c:
	d = h + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = 0
	*I(p.Add(a, u(d))) = j
	if e == j {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	if d != b {
		h = d
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = r
	l = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn9018(m, f, s-f)
	a = m.M
a:
	return
e:
	return
}
func Fn29260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k, l, d i
	var n, o, q, r j
	e = m.G0
	b = e - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 48
	return d
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = g
	h = *I(p.Add(a, v(u(l0))+8))
	k = m.T0[c].(func(*base.Module, i, i, i) i)(m, h, b+8, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = base.B2i32(k != 0)
		goto b
	}
	return 0
}
func Fn29695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn29685(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn29730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 260
			r = a + 420
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn29723(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn29775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, g, n, o, q, r, f, s, h, z, b, A, B, k, t i
	var w, l, c, x i
	var C, E, F, G d
	var H, I j
	y = base.I32_div_s(l2+-2, i(2))
	e = l0
	g = 0
	for {
		n = 1
		o = g << (uint(n) % 32)
		q = o | n
		r = e + g<<4
		f = r + 16
		s = o + 2
		if s < l2 {
			h = r + 32
			z = m.G0
			b = z - 16
			m.G0 = b
			C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
			E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*D(p.Add(a, u(b))) = E
			A = Fn29370(m, b+8, b)
			a = m.M
			if A == 0 {
				F = *D(p.Add(a, v(u(b))+8))
				G = *D(p.Add(a, u(b)))
				k = base.F64_lt(F, G)
			} else {
				B = Fn29770(m, f, h)
				a = m.M
				k = B
			}
			m.G0 = b + 16
			if k != 0 {
				t = h
			} else {
				t = f
			}
			if k != 0 {
				w = s
			} else {
				w = q
			}
			l = w
			c = t
		} else {
			l = q
			c = f
		}
		H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = H
		x = 8
		I = *J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = I
		if l <= y {
			e = c
			g = l
			continue
		}
		break
		break
	}
	return c
}
func Fn29831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, g, n, o, q, r, s, f, t, h, A, b, B, C, k i
	var w, x, l, c, y i
	var E, F, G, H d
	var I, K j
	z = base.I32_div_s(l2+-2, i(2))
	e = l0
	g = 0
	for {
		n = 1
		o = g << (uint(n) % 32)
		q = o | n
		r = 24
		s = e + g*r
		f = s + r
		t = o + 2
		if t < l2 {
			h = s + 48
			A = m.G0
			b = A - 16
			m.G0 = b
			E = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
			F = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			*D(p.Add(a, u(b))) = F
			B = Fn29370(m, b+8, b)
			a = m.M
			if B == 0 {
				G = *D(p.Add(a, v(u(b))+8))
				H = *D(p.Add(a, u(b)))
				k = base.F64_lt(G, H)
			} else {
				C = Fn29595(m, f, h)
				a = m.M
				k = C
			}
			m.G0 = b + 16
			if k != 0 {
				w = h
			} else {
				w = f
			}
			if k != 0 {
				x = t
			} else {
				x = q
			}
			l = x
			c = w
		} else {
			l = q
			c = f
		}
		I = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = I
		y = 16
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = K
		if l <= z {
			e = c
			g = l
			continue
		}
		break
		break
	}
	return c
}
func Fn30134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn30126(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn30168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 260
			r = a + 420
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn30161(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn30243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 144
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 288
			q = a + 180
			r = a + 324
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn30315(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(144))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn30355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 144
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 288
			q = a + 236
			r = a + 380
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn30348(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(144))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn30770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn30761(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn30882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, j, d, k, e, f, l, g i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = base.B2i32(b != 3)
	if b != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 3 {
		goto c
	}
	d = 5
d:
	*I(p.Add(a, u(l0))) = d
e:
	*I(p.Add(a, u(l1))) = 4
	k = *I(p.Add(a, u(l2)))
	e = k
f:
	switch e + -2 {
	case 0:
		goto g
	case 1:
		f = 4
		goto b
	default:
	}
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 8 {
		goto i
	}
	g = 1
	*I(p.Add(a, u(l1))) = g
	*I(p.Add(a, u(l0))) = 4
	*I(p.Add(a, u(l2))) = g
i:
	return
a:
	if b != 3 {
		e = c
		goto f
	}
	goto e
c:
	d = 6
	goto d
b:
	*I(p.Add(a, u(l2))) = f
	goto h
g:
	f = 1
	goto b
}
func Fn31009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, f, g, h, n, o, q, r, c, d, k, s i
	var t, w, x, y j
	_ = s
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != f {
		g = *I(p.Add(a, u(l1)))
		h = *I(p.Add(a, u(l0)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		o = base.I32_div_s(e-n, i(168))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		r = base.I32_div_s(f-q, i(-168))
		c = i(u(g-h)>>2)*24 + o + r
	} else {
		c = 0
	}
	if c < 2 {
	} else {
		d = i(u(c+-2) >> 1)
		for {
			if d < 0 {
				break
			}
			t = *J(p.Add(a, u(l0)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
			k = b + 16
			w = *J(p.Add(a, u(l0)))
			*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = w
			s = Fn31002(m, k, d)
			a = m.M
			x = *J(p.Add(a, v(u(b))+24))
			*J(p.Add(a, v(u(b))+8)) = x
			y = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, u(b))) = y
			Fn31010(m, b+8, l2, c, b)
			a = m.M
			d = d + -1
			continue
			break
		}
	}
	m.G0 = b + 32
	return
}
func Fn31133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn31222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn31270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn31321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, l, n, c, k, d, a, e, o, f, x, q, r, s, t, w i
	var g, h i
	_ = x
	j = l0 + 4
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto c
	}
	g = j
	h = j
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	return h
c:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(b, u(l2)))
	d = j
	e = l
	k = d
	a = e
b:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	f = *I(p.Add(b, v(u(a))+16))
	x = base.B2i32(c == f)
	if c == f {
		goto d
	}
	q = base.B2i32(c < f)
e:
	if q != 1 {
		goto f
	}
	r = *I(p.Add(b, u(a)))
	if r != 0 {
		d = a
		e = r
		k = d
		a = e
		goto b
	}
	g = a
	h = a
	goto a
g:
	g = a
	h = t
	goto a
f:
	if c == f {
		goto h
	}
	s = base.B2i32(f < c)
i:
	if s != 1 {
		g = a
		h = k
		goto a
	}
	t = a + 4
	w = *I(p.Add(b, v(u(a))+4))
	if w != 0 {
		d = t
		e = w
		k = d
		a = e
		goto b
	}
	goto g
d:
	q = base.B2i32(n < o)
	goto e
h:
	s = base.B2i32(o < n)
	goto i
}
func Fn31472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-20))
	d = f + h*20
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn31635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-24))
	d = f + g*24
	Fn31637(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn31703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(24))
		b = r + l1
		if b < 1 {
			g = 169 - b
			h = 170
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*24 + t + 4056
			n = k
		} else {
			d = 170
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*24
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn31737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn31843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(24))
		b = r + l1
		if b < 1 {
			g = 169 - b
			h = 170
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*24 + t + 4056
			n = k
		} else {
			d = 170
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*24
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn31888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-12))
	d = f + h*12
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn31892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, b, t i
	var w i
	_, _ = c, q
	if l2 != 0 {
		goto c
	}
	c = Fn30716(m, l0+8, l1+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	b = l0 + 4
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn31897(m, t, w)
	a = m.M
b:
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 4 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	k = *I(p.Add(a, v(u(l0))+28))
	l = base.I32_div_s(j-k, i(24))
	Fn31895(m, l0+28, l+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+32))
	q = Fn30716(m, o+-20, l1+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+32))
	b = s + -24
	goto d
a:
	return
}
func Fn31903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-24))
	d = f + g*24
	Fn31905(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn32275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-40))
	d = f + h*40
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn32433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn32798(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn33041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, f, g, h, n, o, q, r, c, d, k, s i
	var t, w, x, y j
	_ = s
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != f {
		g = *I(p.Add(a, u(l1)))
		h = *I(p.Add(a, u(l0)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		o = base.I32_div_s(e-n, i(168))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		r = base.I32_div_s(f-q, i(-168))
		c = i(u(g-h)>>2)*24 + o + r
	} else {
		c = 0
	}
	if c < 2 {
	} else {
		d = i(u(c+-2) >> 1)
		for {
			if d < 0 {
				break
			}
			t = *J(p.Add(a, u(l0)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
			k = b + 16
			w = *J(p.Add(a, u(l0)))
			*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = w
			s = Fn33034(m, k, d)
			a = m.M
			x = *J(p.Add(a, v(u(b))+24))
			*J(p.Add(a, v(u(b))+8)) = x
			y = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, u(b))) = y
			Fn33042(m, b+8, l2, c, b)
			a = m.M
			d = d + -1
			continue
			break
		}
	}
	m.G0 = b + 32
	return
}
func Fn33165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-20))
	d = f + h*20
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn33570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-24))
	d = f + g*24
	Fn33572(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn33631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(24))
		b = r + l1
		if b < 1 {
			g = 169 - b
			h = 170
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*24 + t + 4056
			n = k
		} else {
			d = 170
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*24
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn33664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(24))
		b = r + l1
		if b < 1 {
			g = 169 - b
			h = 170
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*24 + t + 4056
			n = k
		} else {
			d = 170
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*24
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn33855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, b, t i
	var w i
	_, _ = c, q
	if l2 != 0 {
		goto c
	}
	c = Fn32755(m, l0+8, l1+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	b = l0 + 4
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn33858(m, t, w)
	a = m.M
b:
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) < 4 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	k = *I(p.Add(a, v(u(l0))+28))
	l = base.I32_div_s(j-k, i(24))
	Fn33856(m, l0+28, l+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+32))
	q = Fn32755(m, o+-20, l1+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+32))
	b = s + -24
	goto d
a:
	return
}
func Fn33864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-24))
	d = f + g*24
	Fn33866(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn34235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-40))
	d = f + h*40
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn34421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn34811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-20))
	d = f + g*20
	Fn35113(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn34821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-20))
	d = f + g*20
	Fn35118(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn34832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-44))
	d = f + g*44
	Fn35123(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn34842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-44))
	d = f + g*44
	Fn35128(m, l0+12, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn35141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, j, k, l, n, o, q, r, s, t i
	var b, w, x, c, e d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	return
c:
	if l1 != 0 {
		goto e
	}
	b = d(0)
	c = b
	e = b
f:
	Fn35143(m, l0, c, e, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
b:
	Fn35142(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	w = m.T0[n].(func(*base.Module, i) d)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 120, 4)))
	x = m.T0[r].(func(*base.Module, i) d)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = w
	e = x
	goto f
}
func Fn35407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, j, d, k, e, f, l, g i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = base.B2i32(b != 3)
	if b != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 3 {
		goto c
	}
	d = 5
d:
	*I(p.Add(a, u(l0))) = d
e:
	*I(p.Add(a, u(l1))) = 4
	k = *I(p.Add(a, u(l2)))
	e = k
f:
	switch e + -2 {
	case 0:
		goto g
	case 1:
		f = 4
		goto b
	default:
	}
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 8 {
		goto i
	}
	g = 1
	*I(p.Add(a, u(l1))) = g
	*I(p.Add(a, u(l0))) = 4
	*I(p.Add(a, u(l2))) = g
i:
	return
a:
	if b != 3 {
		e = c
		goto f
	}
	goto e
c:
	d = 6
	goto d
b:
	*I(p.Add(a, u(l2))) = f
	goto h
g:
	f = 1
	goto b
}
func Fn35550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, g, r, h, j, s, k, c, t, e i
	var w, x, l, y, z, n d
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = *I(p.Add(a, v(u(l3))+36))
	if q*g != -1 {
		e = f
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if r != 2 {
			e = f
		} else {
			w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
			if g == 1 {
				h = l2
			} else {
				h = l1
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			x = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
			l = base.F64_sub(w, x)
			y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			n = base.F64_sub(y, z)
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(l, l), base.F64_mul(n, n))
			*J(p.Add(a, u(b))) = 0
			s = m.G0
			k = 16
			c = s - k
			m.G0 = c
			t = Fn29441(m, b+8, b, c+15)
			a = m.M
			m.G0 = c + k
			e = t
		}
	}
	m.G0 = b + 16
	return e
}
func Fn36317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, c, h, d, e, k, l, n i
	var o, q j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 32
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	d = 8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, e, b+d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = c + 24
		goto a
	}
	return
}
func Fn36491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, c, h, d, e, k, l, n i
	var o, q j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 32
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	d = 8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, e, b+d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = c + 24
		goto a
	}
	return
}
func Fn36646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, k, l, n, e, f, o, d i
	var g j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	g = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(e)
	f = 0
	if e != 0 {
		d = f
		goto b
	}
	if v(g) < 4294967296 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l3
	*I(p.Add(a, u(c))) = 969204
	Fn52178(m, 1690, 0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(g)
	d = f
	goto b
}
func Fn36696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, h, j, e, k, l, n, o, q, r, s, t, d i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = Fn12002(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 105, 1))))
	*B(p.Add(a, v(u(l0))+105)) = b(k)
	l = Fn36697(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = 0
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = 333499
	Fn52178(m, 3064, 0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn37033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n i
	var o j
	_, _ = h, l
	d = m.G0
	a = d - 32
	m.G0 = a
	if l2 != 1 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l3
	*I(p.Add(b, v(u(a))+4)) = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 2199023263771
	*I(p.Add(b, u(a))) = 10277712
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	Fn23634(m, c, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4))) = l3
	l = Fn23508(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = a + 32
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn23508(m, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
}
func Fn37051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, j, c, k, g, b, l, h, n, e, i, o, q d
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = base.F64_sub(f, j)
	k = base.F64_sub(f, c)
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = base.F64_add(base.F64_sub(k, j), base.F64_sub(f, base.F64_add(c, k)))
	g = *D(p.Add(a, u(l1)))
	b = base.F64_add(c, g)
	l = base.F64_sub(b, g)
	h = base.F64_add(base.F64_sub(c, l), base.F64_sub(g, base.F64_sub(b, l)))
	n = *D(p.Add(a, u(l2)))
	e = base.F64_sub(h, n)
	i = base.F64_add(b, e)
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = i
	o = base.F64_sub(h, e)
	*D(p.Add(a, v(u(l0))+8)) = base.F64_add(base.F64_sub(o, n), base.F64_sub(h, base.F64_add(e, o)))
	q = base.F64_sub(i, b)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_add(base.F64_sub(e, q), base.F64_sub(b, base.F64_sub(i, q)))
	return
}
func Fn37248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 144
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 288
			q = a + 180
			r = a + 324
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn37239(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(144))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn37268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 144
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 288
			q = a + 236
			r = a + 380
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn37261(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(144))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, j, d, k, e, f, l, g i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = base.B2i32(b != 3)
	if b != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 3 {
		goto c
	}
	d = 5
d:
	*I(p.Add(a, u(l0))) = d
e:
	*I(p.Add(a, u(l1))) = 4
	k = *I(p.Add(a, u(l2)))
	e = k
f:
	switch e + -2 {
	case 0:
		goto g
	case 1:
		f = 4
		goto b
	default:
	}
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 8 {
		goto i
	}
	g = 1
	*I(p.Add(a, u(l1))) = g
	*I(p.Add(a, u(l0))) = 4
	*I(p.Add(a, u(l2))) = g
i:
	return
a:
	if b != 3 {
		e = c
		goto f
	}
	goto e
c:
	d = 6
	goto d
b:
	*I(p.Add(a, u(l2))) = f
	goto h
g:
	f = 1
	goto b
}
func Fn38141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 204
			r = a + 372
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38135(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var w, e, f, k, l, n, o, q, a, r, c, x, g, y, z, A i
	var B, C, h, s, t, j, d i
	w = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
	for {
		k = 1
		l = f << (uint(k) % 32)
		n = l | k
		o = 168
		q = e + f*o
		a = q + o
		r = l + 2
		if r < l2 {
			c = q + 336
			x = m.G0
			g = x - 16
			m.G0 = g
			y = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4)))
			z = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 104, 4)))
			if y != z {
				B = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 160, 4)))
				C = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 160, 4)))
				h = base.B2i32(B < C)
			} else {
				A = Fn38155(m, g+15, a, c)
				b = m.M
				h = A
			}
			m.G0 = g + 16
			if h != 0 {
				s = c
			} else {
				s = a
			}
			if h != 0 {
				t = r
			} else {
				t = n
			}
			j = t
			d = s
		} else {
			j = n
			d = a
		}
		base.MemoryCopy(m, e, d, i(164))
		if j <= w {
			e = d
			f = j
			continue
		}
		break
		break
	}
	return d
}
func Fn38215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 268
			r = a + 436
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38209(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 204
			r = a + 372
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38442(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var w, e, f, k, l, n, o, q, a, r, c, x, g, y, z, A i
	var B, C, h, s, t, j, d i
	w = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
	for {
		k = 1
		l = f << (uint(k) % 32)
		n = l | k
		o = 168
		q = e + f*o
		a = q + o
		r = l + 2
		if r < l2 {
			c = q + 336
			x = m.G0
			g = x - 16
			m.G0 = g
			y = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4)))
			z = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 104, 4)))
			if y != z {
				B = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 160, 4)))
				C = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 160, 4)))
				h = base.B2i32(B < C)
			} else {
				A = Fn38462(m, g+15, a, c)
				b = m.M
				h = A
			}
			m.G0 = g + 16
			if h != 0 {
				s = c
			} else {
				s = a
			}
			if h != 0 {
				t = r
			} else {
				t = n
			}
			j = t
			d = s
		} else {
			j = n
			d = a
		}
		base.MemoryCopy(m, e, d, i(164))
		if j <= w {
			e = d
			f = j
			continue
		}
		break
		break
	}
	return d
}
func Fn38517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 268
			r = a + 436
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38511(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 204
			r = a + 372
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38727(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var w, e, f, k, l, n, o, q, a, r, c, x, g, y, z, A i
	var B, C, h, s, t, j, d i
	w = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
	for {
		k = 1
		l = f << (uint(k) % 32)
		n = l | k
		o = 168
		q = e + f*o
		a = q + o
		r = l + 2
		if r < l2 {
			c = q + 336
			x = m.G0
			g = x - 16
			m.G0 = g
			y = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4)))
			z = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 104, 4)))
			if y != z {
				B = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 160, 4)))
				C = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 160, 4)))
				h = base.B2i32(B < C)
			} else {
				A = Fn38747(m, g+15, a, c)
				b = m.M
				h = A
			}
			m.G0 = g + 16
			if h != 0 {
				s = c
			} else {
				s = a
			}
			if h != 0 {
				t = r
			} else {
				t = n
			}
			j = t
			d = s
		} else {
			j = n
			d = a
		}
		base.MemoryCopy(m, e, d, i(164))
		if j <= w {
			e = d
			f = j
			continue
		}
		break
		break
	}
	return d
}
func Fn38795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 268
			r = a + 436
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38789(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38825(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 204
			r = a + 372
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn38970(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn38998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var w, e, f, k, l, n, o, q, a, r, c, x, g, y, z, A i
	var B, C, h, s, t, j, d i
	w = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
	for {
		k = 1
		l = f << (uint(k) % 32)
		n = l | k
		o = 168
		q = e + f*o
		a = q + o
		r = l + 2
		if r < l2 {
			c = q + 336
			x = m.G0
			g = x - 16
			m.G0 = g
			y = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4)))
			z = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 104, 4)))
			if y != z {
				B = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 160, 4)))
				C = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 160, 4)))
				h = base.B2i32(B < C)
			} else {
				A = Fn38990(m, g+15, a, c)
				b = m.M
				h = A
			}
			m.G0 = g + 16
			if h != 0 {
				s = c
			} else {
				s = a
			}
			if h != 0 {
				t = r
			} else {
				t = n
			}
			j = t
			d = s
		} else {
			j = n
			d = a
		}
		base.MemoryCopy(m, e, d, i(164))
		if j <= w {
			e = d
			f = j
			continue
		}
		break
		break
	}
	return d
}
func Fn39038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 168
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 336
			q = a + 268
			r = a + 436
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn39032(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(164))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn39082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn39075(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn39264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, c, n, o, d, a, k, q, r, e, s, t, l, w, x, f i
	var g, h i
	j = 0
	c = l0 + 24
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(b, v(u(l1))+4))
	d = j
	a = o
	k = j
d:
	if a == n {
		f = d
		g = k
		goto a
	}
	if d&1 != 0 {
		goto e
	}
	q = Fn39250(m, a, l2, c)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		h = 1
		goto c
	}
	e = 0
	s = Fn35272(m, a, l2, c)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = e
		g = e
		goto a
	}
	h = e
c:
	d = h
	a = a + 24
	k = 1
	goto d
a:
	return f & g & 1
e:
	l = 1
	w = Fn35272(m, a, l2, c)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		h = l
		goto c
	}
	f = l
	g = 0
	goto a
b:
	return 0
}
func Fn39265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, c, n, o, d, a, k, q, r, e, s, t, l, w, x, f i
	var g, h i
	j = 0
	c = l0 + 24
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(b, v(u(l1))+4))
	d = j
	a = o
	k = j
d:
	if a == n {
		f = d
		g = k
		goto a
	}
	if d&1 != 0 {
		goto e
	}
	q = Fn39251(m, a, l2, c)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		h = 1
		goto c
	}
	e = 0
	s = Fn35273(m, a, l2, c)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = e
		g = e
		goto a
	}
	h = e
c:
	d = h
	a = a + 24
	k = 1
	goto d
a:
	return f & g & 1
e:
	l = 1
	w = Fn35273(m, a, l2, c)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		h = l
		goto c
	}
	f = l
	g = 0
	goto a
b:
	return 0
}
func Fn39268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, c, n, o, d, a, k, q, r, e, s, t, l, w, x, f i
	var g, h i
	j = 0
	c = l0 + 24
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(b, v(u(l1))+4))
	d = j
	a = o
	k = j
d:
	if a == n {
		f = d
		g = k
		goto a
	}
	if d&1 != 0 {
		goto e
	}
	q = Fn39254(m, a, l2, c)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		h = 1
		goto c
	}
	e = 0
	s = Fn35275(m, a, l2, c)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = e
		g = e
		goto a
	}
	h = e
c:
	d = h
	a = a + 24
	k = 1
	goto d
a:
	return f & g & 1
e:
	l = 1
	w = Fn35275(m, a, l2, c)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		h = l
		goto c
	}
	f = l
	g = 0
	goto a
b:
	return 0
}
func Fn39269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, c, n, o, d, a, k, q, r, e, s, t, l, w, x, f i
	var g, h i
	j = 0
	c = l0 + 24
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(b, v(u(l1))+4))
	d = j
	a = o
	k = j
d:
	if a == n {
		f = d
		g = k
		goto a
	}
	if d&1 != 0 {
		goto e
	}
	q = Fn39255(m, a, l2, c)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		h = 1
		goto c
	}
	e = 0
	s = Fn35276(m, a, l2, c)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = e
		g = e
		goto a
	}
	h = e
c:
	d = h
	a = a + 24
	k = 1
	goto d
a:
	return f & g & 1
e:
	l = 1
	w = Fn35276(m, a, l2, c)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		h = l
		goto c
	}
	f = l
	g = 0
	goto a
b:
	return 0
}
func Fn39714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 196
			r = a + 356
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn39708(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn39733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var u, d, e, h, j, k, l, a, f, n, o, q, r, v, w, x i
	var b, s, t, g, c i
	u = base.I32_div_s(l2+-2, i(2))
	d = l0
	e = 0
	for {
		h = 1
		j = e << (uint(h) % 32)
		k = j | h
		l = 160
		a = d + e*l
		f = a + l
		n = j + 2
		if n < l2 {
			o = a + 320
			q = a + 260
			r = a + 420
			v = Fn29683(m, q, r)
			if v == 0 {
				w = Fn29684(m, q, r)
				if w != 0 {
					x = Fn39727(m, f, o)
					b = x
				} else {
					b = 0
				}
			} else {
				b = 1
			}
			if b != 0 {
				s = o
			} else {
				s = f
			}
			if b != 0 {
				t = n
			} else {
				t = k
			}
			g = t
			c = s
		} else {
			g = k
			c = f
		}
		base.MemoryCopy(m, d, c, i(160))
		if g <= u {
			d = c
			e = g
			continue
		}
		break
		break
	}
	return c
}
func Fn39769(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, c, e, n, f, g, o, h, j, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, v(u(l0))+12))
	c = l
	for {
		if c == k {
			break
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 1))))
		if n != 1 {
			h = 28
			j = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(d+e*h)), 26, 1))) = b(j)
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4)))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+q*h)), 26, 1))) = b(j)
		} else {
			f = 28
			g = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(d+e*f)), 25, 1))) = b(g)
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4)))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+o*f)), 25, 1))) = b(g)
		}
		c = c + 280
		continue
		break
	}
	return
}
func Fn40303(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != e {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 559030
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(h)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40306(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != e {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 559138
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(h)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40338(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != e {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 550005
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(h)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40345(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != e {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 550113
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(h)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, x, c, e, f, g, b, h, y, q, r i
	var s, j, t, k, w d
	if l2 < 2 {
		goto a
	}
	l = i(u(l2+-2) >> 1)
	n = l0 + l<<4
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = l1 + -16
	j = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if base.F64_lt(s, j) == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	e = o
	g = l
	h = n
	k = s
	c = e
	f = g
	b = h
	t = k
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	if f == 0 {
		goto c
	}
	q = i(u(f+-1) >> 1)
	r = l0 + q<<4
	w = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(w, j) != 0 {
		e = b
		g = q
		h = r
		k = w
		c = e
		f = g
		b = h
		t = k
		goto b
	}
c:
	*I(p.Add(a, v(u(b))+8)) = x
	*D(p.Add(a, u(b))) = j
a:
	return
}
func Fn40661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, x, c, e, f, g, b, h, y, q, r i
	var s, j, t, k, w d
	if l2 < 2 {
		goto a
	}
	l = i(u(l2+-2) >> 1)
	n = l0 + l<<4
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = l1 + -16
	j = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if base.F64_lt(s, j) == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	e = o
	g = l
	h = n
	k = s
	c = e
	f = g
	b = h
	t = k
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	if f == 0 {
		goto c
	}
	q = i(u(f+-1) >> 1)
	r = l0 + q<<4
	w = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(w, j) != 0 {
		e = b
		g = q
		h = r
		k = w
		c = e
		f = g
		b = h
		t = k
		goto b
	}
c:
	*I(p.Add(a, v(u(b))+8)) = x
	*D(p.Add(a, u(b))) = j
a:
	return
}
func Fn40784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, x, c, e, f, g, b, h, y, q, r i
	var s, j, t, k, w d
	if l2 < 2 {
		goto a
	}
	l = i(u(l2+-2) >> 1)
	n = l0 + l<<4
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = l1 + -16
	j = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if base.F64_lt(s, j) == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	e = o
	g = l
	h = n
	k = s
	c = e
	f = g
	b = h
	t = k
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	if f == 0 {
		goto c
	}
	q = i(u(f+-1) >> 1)
	r = l0 + q<<4
	w = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(w, j) != 0 {
		e = b
		g = q
		h = r
		k = w
		c = e
		f = g
		b = h
		t = k
		goto b
	}
c:
	*I(p.Add(a, v(u(b))+8)) = x
	*D(p.Add(a, u(b))) = j
a:
	return
}
func Fn40915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, x, c, e, f, g, b, h, y, q, r i
	var s, j, t, k, w d
	if l2 < 2 {
		goto a
	}
	l = i(u(l2+-2) >> 1)
	n = l0 + l<<4
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = l1 + -16
	j = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if base.F64_lt(s, j) == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	e = o
	g = l
	h = n
	k = s
	c = e
	f = g
	b = h
	t = k
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	if f == 0 {
		goto c
	}
	q = i(u(f+-1) >> 1)
	r = l0 + q<<4
	w = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(w, j) != 0 {
		e = b
		g = q
		h = r
		k = w
		c = e
		f = g
		b = h
		t = k
		goto b
	}
c:
	*I(p.Add(a, v(u(b))+8)) = x
	*D(p.Add(a, u(b))) = j
a:
	return
}
func Fn41353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f i
	var g, h, k, l d
	var n, o j
	e = m.G0
	b = e - 64
	m.G0 = b
	c = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, u(b))) = c
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = h
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = o
	Fn32868(m, b+48, b, b+24, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn41819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, c, l, n, o, q, d, r, s, t i
	var w, x j
	_ = g
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 10891920
	Fn41831(m, b+4, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn7939(m, l0+8, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = b + 4
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
c:
	m.G0 = b + 16
	return l0
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
b:
	k = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 4
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn41886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o i
	var q, r j
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == d {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	e = l1 + 4
	if c&1 == 0 {
		goto b
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	f = 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = g
a:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
	o = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+28)) = o
	return l0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[h].(func(*base.Module, i, i, i))(m, e, l0+4, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
	return 0
}
func Fn42161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, i, k, b, l, n, o, e, f, g, q d
	var h j
	c = d(0)
	i = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = base.F64_div(i, k)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	l = *D(p.Add(a, u(l0)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	e = base.F64_sub(d(1), base.F64_mul(base.F64_mul(o, b), b))
	if base.F64_le(e, c) != 0 {
		f = c
	} else {
		f = base.F64_sqrt(e)
	}
	g = base.F64_mul(l, base.F64_add(n, f))
	if base.F64_ne(g, d(0)) != 0 {
		q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(q, g)
		return
	}
	h = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = h
	*J(p.Add(a, u(l4))) = h
	return
}
func Fn42311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.M
	var f, a, g, h i
	var b, e d
	f = m.G0
	a = f - 16
	m.G0 = a
	b = *D(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_le(base.F64_abs(b), d(0.7109307819790236)) == 0 {
		goto a
	}
	Fn42268(m, l0+296, l2, b, l4, l5)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = a + 16
	return
a:
	if base.F64_ge(b, d(0)) != 0 {
		goto d
	}
	e = d(-0.0528)
e:
	*D(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_add(b, e)
	Fn42312(m, l0+328, l2, a+8, l4, l5)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	return
d:
	e = d(0.0528)
	goto e
}
func Fn42861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, k i
	var l j
	e = m.G0
	d = Fn9012(m, 328)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))) = b(k)
		*J(p.Add(a, v(u(c))+312)) = 4602678819172646912
		*J(p.Add(a, v(u(c))+304)) = 4611686018427387904
		*J(p.Add(a, v(u(c))+296)) = 4607182418800017408
		*J(p.Add(a, v(u(c))+32)) = 0
		*I(p.Add(a, u(c))) = 10970036
		return c
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 328)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, k i
	var l j
	e = m.G0
	d = Fn9012(m, 328)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))) = b(k)
		*J(p.Add(a, v(u(c))+312)) = 4602678819172646912
		*J(p.Add(a, v(u(c))+304)) = 4611686018427387904
		*J(p.Add(a, v(u(c))+296)) = 4607182418800017408
		*J(p.Add(a, v(u(c))+32)) = 0
		*I(p.Add(a, u(c))) = 10971060
		return c
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 328)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn43653(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, k, l, n, o, q, r, s, t, w, b i
	var x, d, y, e j
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if f != 0 {
		b = c
	} else {
		g = *I(p.Add(a, v(u(l0))+168))
		if g != 2 {
			x = *J(p.Add(a, v(u(l0))+80))
			d = x
		} else {
			h = *I(p.Add(a, v(u(l0))+120))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			l = *I(p.Add(a, v(u(l0))+72))
			n = *I(p.Add(a, v(u(l0))+100))
			d = base.I64_extend_i32_s(k + l - n)
		}
		if d != 0 {
			b = c
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
			if o != 0 {
				b = c
			} else {
				q = *I(p.Add(a, v(u(l0))+432))
				if q != 2 {
					y = *J(p.Add(a, v(u(l0))+344))
					e = y
				} else {
					r = *I(p.Add(a, v(u(l0))+384))
					s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
					t = *I(p.Add(a, v(u(l0))+336))
					w = *I(p.Add(a, v(u(l0))+364))
					e = base.I64_extend_i32_s(s + t - w)
				}
				b = base.B2i32(e == 0)
			}
		}
	}
	return b
}
func Fn43718(m *base.Module, l0 int32, l1 int32, l2 int64) {
	c := m.M
	var e, a, f, g, d, h, k, l, n, o, q, r i
	var s j
	_, _ = n, q
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 44, 4)))
	g = *I(p.Add(c, v(u(l0))+40))
	if g < 0 {
		goto b
	}
	d = l0 + 44
c:
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = d + l1<<2 + -4
	h = 0
	*B(p.Add(c, v(u(a))+8)) = b(h)
	*I(p.Add(c, v(u(a))+4)) = l0
	Fn44909(m, l0, a+12, l2, l2+1, a+4)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	q = Fn43801(m, a+4)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 16
	return
b:
	d = f
	goto c
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn43801(m, a+4)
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
}
func Fn43817(m *base.Module, l0 int32) {
	a := m.M
	var c, b, g, h, d, e, j, n, o, q, k, r, f, l, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == g {
		f = b
		l = c
		goto b
	}
	h = g
c:
	d = h + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = 0
	*I(p.Add(a, u(d))) = j
	if e == j {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	if d != b {
		h = d
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = r
	l = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn9018(m, f, s-f)
	a = m.M
a:
	return
e:
	return
}
func Fn43959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var b, g, h, j, k, l, n, c, d, o, q, e, f, r, s i
	_ = r
	b = Fn52065(m, l0+8, l1, l2, base.I32_wrap_i64(l3), 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380704, 1))))
	if h != 1 {
		goto a
	}
	j = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380706, 1))))
	if k&1 == j {
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18380716, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if c < l {
		goto d
	}
	d = c
e:
	if d == 0 {
		goto a
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18380728, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if e < o {
		goto f
	}
	f = e
g:
	if f == 0 {
		goto a
	}
	r = Fn43960(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = l4
c:
	return b
b:
	return 0
d:
	d = n
	goto e
f:
	f = q
	goto g
}
func Fn44022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, d, f, o, q, g, r, s, e, j, t, l, w, x, y i
	_ = w
	if l2 == 0 {
		l = l0 + 2
		w = 0
		x = i(*B(p.Add(a, base.MemoryEA(m, 0, 1500432, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(x)
		y = i(*H(p.Add(a, k[22])))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(y)
		return l
	}
	n = 30768
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(n)
	c = l0 + 2
	d = l1
	f = l2
	for {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>4))), 10108264, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(q)
		g = 1
		r = i(*B(p.Add(a, u(d))))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r&15+i(k[23]))), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(s)
		e = c + 2
		j = f + -1
		if j != 0 {
			c = e
			d = d + g
			f = j
			continue
		}
		break
		break
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(t)
	return e
}
func Fn44324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, h, j, e, c, k, l, n, o, q, r, s, t, f i
	_ = s
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	j = Fn9478(m, h)
	a = m.M
	e = j + 3
	c = Fn52206(m, e, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = 1
c:
	m.G0 = b + 16
	return f
b:
	l = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	n = Fn9423(m, c, e, 202188, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l1, c, n, 15060140)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		Fn9058(m, c)
		a = m.M
		f = 0
		goto c
	}
a:
	return 0
}
func Fn44333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, d i
	var n, o, q, r, s j
	e = m.G0
	c = e - 48
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f == 42 {
		d = 0
		goto a
	}
	g = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 25, 1))) = b(g)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 122, 1))))
	*B(p.Add(a, u(c))) = b(h)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	*J(p.Add(a, v(u(c))+1)) = n
	o = *J(p.Add(a, v(u(l0))+376))
	*J(p.Add(a, v(u(c))+17)) = o
	q = *J(p.Add(a, v(u(l0))+104))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 8))) = q
	r = *J(p.Add(a, v(u(l0))+112))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+432)), 0, 8)))
	*J(p.Add(a, v(u(c))+9)) = s
	k = Fn44031(m, l0+224, l1, c, 42)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	m.G0 = c + 48
	return d
b:
	return 0
}
func Fn44383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, b, f, g, c, j, k, o, q, r, s, l, d i
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f == l2 {
		d = e
		goto a
	}
	g = l0 + 136
	c = f
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = Fn9478(m, j)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(k)
	o = Fn44031(m, g, l1, b+14, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	r = Fn44031(m, g, l1, j, k&65535)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != l2 {
		c = l
		goto d
	}
	d = e
a:
	m.G0 = b + 16
	return d
c:
	d = 1
	goto a
b:
	return 0
}
func Fn44610(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, l, d, e, b, n, o, f, g i
	var q, r, c, s j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if h != 42 {
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
		if q == r {
			d = 49
		} else {
			d = 56
		}
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
		if 251 <= v(c) {
			if 65536 <= v(c) {
				if v(c) < 16777216 {
					e = 4
				} else {
					e = 9
				}
				b = e
			} else {
				b = 3
			}
		} else {
			b = 1
		}
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
		if n == o {
			f = 4
		} else {
			f = 8
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
		if s == 0 {
			g = 0
		} else {
			g = 8
		}
		return b + d + f + g
	}
	k = Fn44338(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn44697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k i
	var l j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 18233
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = 9916788
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, v(u(l1))+8)) = 18233
	*I(p.Add(a, v(u(l1))+12)) = 9916788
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
func Fn44699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k i
	var l j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 18245
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = 9916788
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, v(u(l1))+8)) = 18245
	*I(p.Add(a, v(u(l1))+12)) = 9916788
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
func Fn44722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, g, h, e, k, q, r, b, s, t, w, l i
	var f, n, x j
	o = m.G0
	c = o - 16
	m.G0 = c
	if l2 < 1 {
		goto a
	}
	g = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(l2), d(0.1)))
	h = 1
	if h < g {
		goto c
	}
	e = h
d:
	k = l2
e:
	if l1 == 0 {
		goto f
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+l3<<4+12, i(0), 4)))))
	if u(l1) <= u(q) {
		goto a
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_u(e) * 1000
	r = m.G0
	b = r - 16
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if f < 1 {
		goto b
	}
	n = base.I64_div_u_s(f, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	x = n*3294967296 + f
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(x)
	s = m.G1
g:
	t = Fn9094(m, b, b)
	a = m.M
	if t != -1 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4)))
	if w == 27 {
		goto g
	}
b:
	m.G0 = b + 16
	l = k - e
	if 0 < l {
		k = l
		goto e
	}
a:
	m.G0 = c + 16
	return
c:
	e = g
	goto d
}
func Fn44821(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, h, g, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if d == e {
	} else {
		c = e + -20
		for {
			f = c + 16
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			if h != 1 {
			} else {
				g = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = g
				*B(p.Add(a, u(f))) = b(g)
				j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, j)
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
	}
	*I(p.Add(a, v(u(l0))+528)) = d
	Fn44816(m, l0, l0+524, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn44843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var h, k, d, l, n, o, c, e, f, q i
	var r, g j
	_ = l
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if h != 1 {
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = c
		*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(c)
		e = c
		f = c
		g = 0
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = k
		d = l0 + 56
		l = Fn9465(m, l8, d)
		a = m.M
		n = Fn9478(m, d)
		a = m.M
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1088, 4)))
		r = *J(p.Add(a, v(u(l0))+1080))
		e = o
		f = n
		g = r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = e
	Fn44842(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	return
}
func Fn45258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, h, n, j, d, k, e, f, o, g i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == l2 {
		goto a
	}
	b = l1
b:
	h = b + 16
	Fn22992(m, c+8, l0, l0+4, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto d
	}
	d = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto e
	}
	g = d
f:
	if g != l2 {
		b = g
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	return
d:
	e = b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != o {
		e = f
		goto g
	}
	g = f
	goto f
}
func Fn45325(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+28))
		g = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return
}
func Fn45398(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+48))
		d = *I(p.Add(a, v(u(l0))+56))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+32))
		g = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+16))
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return
}
func Fn45494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b, g, h, j, k, l, n, o, q, r, s i
	_ = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10251
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if e == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if f != 1 {
		goto c
	}
	c = *I(p.Add(a, v(u(l1))+1184))
	if c == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 14236, 4)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 2 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+1184))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 14236, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 141, 1))))
	if o != 0 {
		goto c
	}
a:
	q = Fn25475(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn26107(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn45512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, j, e, k, l, n, f, o, q, r, c, s i
	_, _, _ = j, q, s
	b = l0 + 16
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto c
	}
	d = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if h == d {
		goto d
	}
c:
	j = Fn9547(m, b, 0)
	a = m.M
d:
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if u(k+-1) < 3 {
		c = e
		goto a
	}
	l = Fn61424(m, l1, 0, l0+96, 17704384, 18963, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto e
	}
	f = 0
	Fn52178(m, 1202, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = e
a:
	s = Fn9550(m, b)
	a = m.M
	return c
e:
	*I(p.Add(a, v(u(l0))+100)) = 1
f:
	q = Fn9520(m, l0+44, b, 0)
	a = m.M
	r = *I(p.Add(a, v(u(l0))+100))
	if r < 3 {
		goto f
	}
	c = 0
	goto a
b:
	return 0
}
func Fn45542(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+28))
		g = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return
}
func Fn45650(m *base.Module, l0 int32) {
	a := m.M
	var g, c, t, w, h, x, d, e, j, l, y, f, n, z, A, o i
	var q, C, r, D, E, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8152, 4)))
	if g == 0 {
	} else {
		c = g
		for {
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1196, 1))))
			if t != 1 {
				d = c
			} else {
				w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1224, 4)))
				Fn9058(m, w)
				a = m.M
				h = *I(p.Add(a, v(u(l0))+v(k[24])))
				x = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1196, 1))) = b(x)
				d = h
			}
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1240, 4)))
			if e == 0 {
				r = d
			} else {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 400, 4)))
				if l == 0 {
				} else {
					y = *I(p.Add(a, v(u(j))+124))
					f = y
					n = l << 2
					for {
						z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
						A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						o = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<2)), 0, 4)))
						if o == 0 {
						} else {
							Fn11435(m, o)
							a = m.M
						}
						q = n + -4
						if q != 0 {
							f = f + 4
							n = q
							continue
						}
						break
						break
					}
				}
				C = *I(p.Add(a, v(u(l0))+v(k[24])))
				r = C
			}
			D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
			*I(p.Add(a, v(u(l0))+v(k[24]))) = D
			E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8156, 4)))
			*I(p.Add(a, v(u(l0))+v(k[25]))) = E + -1
			Fn9058(m, c)
			a = m.M
			s = *I(p.Add(a, v(u(l0))+v(k[24])))
			if s != 0 {
				c = s
				continue
			}
			break
			break
		}
	}
	return
}
func Fn45783(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q i
	_, _, _ = c, g, n
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385051, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[26]))
		e = *I(p.Add(a, k[27]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[28])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[29]))
		j = *I(p.Add(a, k[30]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, k[31])))
	if -1 < l {
	} else {
		n = 0
		o = *I(p.Add(a, k[32]))
		q = *I(p.Add(a, k[33]))
		Fn9018(m, o, q&2147483647)
		a = m.M
	}
	return
}
func Fn45784(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q i
	_, _, _ = c, g, n
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385095, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[34]))
		e = *I(p.Add(a, k[35]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[36])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[37]))
		j = *I(p.Add(a, k[38]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, k[39])))
	if -1 < l {
	} else {
		n = 0
		o = *I(p.Add(a, k[40]))
		q = *I(p.Add(a, k[41]))
		Fn9018(m, o, q&2147483647)
		a = m.M
	}
	return
}
func Fn45785(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q i
	_, _, _ = c, g, n
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385139, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[42]))
		e = *I(p.Add(a, k[43]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[44])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[45]))
		j = *I(p.Add(a, k[46]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, k[47])))
	if -1 < l {
	} else {
		n = 0
		o = *I(p.Add(a, k[48]))
		q = *I(p.Add(a, k[49]))
		Fn9018(m, o, q&2147483647)
		a = m.M
	}
	return
}
func Fn45888(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, f, a, e, g, h, j, b i
	d = 0
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	a = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 91 < a {
		goto c
	}
	e = a + -37
	if u(e) <= 14 {
		goto d
	}
e:
	if a == 3 {
		goto a
	}
	if a != 9 {
		b = d
		goto b
	}
a:
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if g != 64 {
		b = d
		goto b
	}
	h = *I(p.Add(c, v(u(l0))+1184))
	j = *I(p.Add(c, base.MemoryEA(m, v(u(h)), 14180, 4)))
	b = base.B2i32(j != 0)
b:
	return b
d:
	if i(1)<<(uint(e)%32)&16709 != 0 {
		goto a
	}
	goto e
c:
	switch a + -103 {
	case 0, 2:
		goto a
	case 1:
		b = d
		goto b
	default:
	}
	if a == 124 {
		goto a
	}
	if a == 92 {
		goto a
	}
	b = d
	goto b
}
func Fn46521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = Fn48400(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 855054)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn48413(m, e, l1, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
c:
	m.G0 = c + 16
	return h
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	Fn9058(m, o)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = Fn48400(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 855122)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn48413(m, e, l1, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
c:
	m.G0 = c + 16
	return h
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	Fn9058(m, o)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = Fn48400(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 855001)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn48413(m, e, l1, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
c:
	m.G0 = c + 16
	return h
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	Fn9058(m, o)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46599(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, b, h, k, l, n, o, q, r i
	var s j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = Fn46585(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	b = Fn11138(m, c+4, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46595(m, e, b, l0, 6, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	Fn9058(m, o)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
e:
	return
a:
	goto e
}
func Fn46662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, e, f, l, c, g, n, o, d, q, r, h i
	var s j
	k = m.G0
	b = k - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	e = l0 + 4
	*I(p.Add(a, u(l0))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	c = l
	g = f << 2
b:
	Fn46663(m, b+8, l0, e, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	h = g + -4
	if h != 0 {
		c = c + 4
		g = h
		goto b
	}
a:
	m.G0 = b + 16
	return l0
c:
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46664(m, l0, q)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46664(m, l0, r)
	a = m.M
	Fn9018(m, d, 20)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return 0
}
func Fn46786(m *base.Module, l0 int32) {
	a := m.M
	var c, b, g, h, d, e, j, n, o, q, k, r, f, l, s i
	c = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8)))
	if b == g {
		f = b
		l = c
		goto b
	}
	h = g
c:
	d = h + -4
	e = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	j = 0
	*I(p.Add(a, u(d))) = j
	if e == j {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA32(m, u(n), 8, 12)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	if d != b {
		h = d
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(k), 0, 4)))
	f = r
	l = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	s = *I(p.Add(a, base.MemoryEA32(m, u(l), 8, 12)))
	Fn9018(m, f, s-f)
	a = m.M
a:
	return
e:
	return
}
func Fn47177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h j
	var b, k, l, n, o, q, c, r, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027536
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = e
	b = l0 + 12
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if k < 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	d = 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = l
b:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = g
	c = 32
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = r
	return l0
a:
	n = *I(p.Add(a, v(u(l1))+12))
	o = *I(p.Add(a, v(u(l1))+16))
	Fn16351(m, b, n, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto b
	}
	return 0
}
func Fn47313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h j
	var b, k, l, n, o, q, c, r, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027536
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = e
	b = l0 + 12
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if k < 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	d = 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = l
b:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = g
	c = 32
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = r
	return l0
a:
	n = *I(p.Add(a, v(u(l1))+12))
	o = *I(p.Add(a, v(u(l1))+16))
	Fn16351(m, b, n, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto b
	}
	return 0
}
func Fn47504(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47485(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47505(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47494(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47490(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47490(m, a+8)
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
	goto a
}
func Fn47539(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47524(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47540(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47533(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47529(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47529(m, a+8)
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
	goto a
}
func Fn47566(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47551(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47567(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47560(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47556(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47556(m, a+8)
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
	goto a
}
func Fn47590(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47575(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47591(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47584(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47580(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47580(m, a+8)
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
	goto a
}
func Fn47617(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47602(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47618(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47611(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47607(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47607(m, a+8)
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
	goto a
}
func Fn47644(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47629(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47645(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47638(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47634(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47634(m, a+8)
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
	goto a
}
func Fn47674(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47659(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47675(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47668(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47664(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47664(m, a+8)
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
	goto a
}
func Fn47701(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47686(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47702(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47695(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47691(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47691(m, a+8)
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
	goto a
}
func Fn47727(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47710(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47728(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47719(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47715(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47715(m, a+8)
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
	goto a
}
func Fn47755(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r i
	var s j
	_, _, _ = e, n, q
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn47740(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = g + -1
	*I(p.Add(b, v(u(l1))+4)) = c
	if c != 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	Fn47756(m, l0+208, a+44)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn47749(m, l0, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	q = Fn47745(m, a+8)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn47745(m, a+8)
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
	goto a
}
func Fn47991(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var k, d, l, n, c, e, o, q, r, s, t, f, w, x, y, z i
	var A, g, C, D, E, F, h i
	k = m.G0
	d = k - 48
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	Fn10633(m, c, 0)
	a = m.M
a:
	if l3 != 0 {
		h = 0
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i, i, j))(m, f, d+8, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A+l1<<2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, g, d+8, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	h = base.B2i32(E != 0)
d:
	m.G0 = d + 48
	return h
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e != 0 {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		r = o & (q ^ -1)
		*B(p.Add(a, u(e))) = b(r)
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if s != 1 {
		goto e
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(t)
e:
	goto a
b:
	return 0
}
func Fn48717(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11060012
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11059776
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, f)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11059660
	*I(p.Add(a, u(b))) = 11059532
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, h)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn48750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, e, f, l, d, g, n, o, b, q, r, s, t, h i
	var w j
	k = m.G0
	c = k - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	e = l0 + 4
	*I(p.Add(a, u(l0))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	d = l
	g = f * 12
b:
	Fn48751(m, c+8, l0, e, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	h = g + -12
	if h != 0 {
		d = d + 12
		g = h
		goto b
	}
a:
	m.G0 = c + 16
	return l0
c:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46572(m, l0, q)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46572(m, l0, r)
	a = m.M
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, t)
	a = m.M
e:
	Fn9018(m, b, 28)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	return 0
}
func Fn48845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, h, n, j, d, k, e, f, o, g i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == l2 {
		goto a
	}
	b = l1
b:
	h = b + 16
	Fn46575(m, c+8, l0, l0+4, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto d
	}
	d = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto e
	}
	g = d
f:
	if g != l2 {
		b = g
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	return
d:
	e = b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != o {
		e = f
		goto g
	}
	g = f
	goto f
}
func Fn48846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, h, n, j, d, k, e, f, o, g i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == l2 {
		goto a
	}
	b = l1
b:
	h = b + 16
	Fn48751(m, c+8, l0, l0+4, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto d
	}
	d = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto e
	}
	g = d
f:
	if g != l2 {
		b = g
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	return
d:
	e = b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != o {
		e = f
		goto g
	}
	g = f
	goto f
}
func Fn48848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, d, k, e, f, l, n, o, q, r, s, g, c, t, w, x i
	var y i
	var z, A j
	h = m.G0
	d = Fn9012(m, 28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	f = d + 16
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < e {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = n
d:
	y = 1
	*B(p.Add(a, v(u(l0))+8)) = b(y)
	return
a:
	return
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn16351(m, f, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = g
	if c == g {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if t != 1 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, x)
	a = m.M
b:
	Fn9018(m, c, 28)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn50242(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, d, k, l, e, n, o, q, b, r i
	var s, t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	s = m.T0[g].(func(*base.Module, i) j)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	e = d + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	t = m.T0[o].(func(*base.Module, i) j)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = Fn9013(m, 40, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = t
	*I(p.Add(a, v(u(b))+24)) = 1
	*J(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 11027600
b:
	return b
a:
	return 0
}
func Fn50696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, l, r, s, n, f, c, g, t, w, x, y, k, h, z i
	var e, G, H, A, K, L, N, C, O, P, o, q, Q, R, D i
	var E j
	_ = R
	F = m.G0
	d = F - 16
	m.G0 = d
	l = l0 + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		goto c
	}
	k = l
	h = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z != 0 {
		D = z
		goto d
	}
	e = Fn9012(m, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = E
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = H
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*J(p.Add(a, u(e))) = E
	*I(p.Add(a, v(u(e))+8)) = L
	*I(p.Add(a, u(h))) = e
	N = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if C == A {
		goto f
	}
	*I(p.Add(a, u(l0))) = C
f:
	O = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, O, e)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P + 1
	o = 0
	*I(p.Add(a, u(d))) = o
	q = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = o
	if q == o {
		goto g
	}
	Q = i(*B(p.Add(a, v(u(d))+8)))
	if Q != 1 {
		goto h
	}
	R = Fn7946(m, q+20)
	a = m.M
h:
	Fn9018(m, q, 32)
	a = m.M
g:
	D = e
d:
	m.G0 = d + 16
	return D + 20
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = l
	g = r
	n = f
	c = g
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if t <= s {
		goto i
	}
	w = *I(p.Add(a, u(c)))
	if w != 0 {
		f = c
		g = w
		n = f
		c = g
		goto b
	}
	k = c
	h = c
	goto a
j:
	k = c
	h = x
	goto a
i:
	if s <= t {
		k = c
		h = n
		goto a
	}
	x = c + 4
	y = *I(p.Add(a, v(u(c))+4))
	if y != 0 {
		f = x
		g = y
		n = f
		c = g
		goto b
	}
	goto j
e:
	return 0
}
func Fn50698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, l, r, s, n, f, c, g, t, w, x, y, k, h, z i
	var e, G, H, A, K, L, N, C, O, P, o, q, Q, R, D i
	var E j
	_ = R
	F = m.G0
	d = F - 16
	m.G0 = d
	l = l0 + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		goto c
	}
	k = l
	h = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z != 0 {
		D = z
		goto d
	}
	e = Fn9012(m, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = E
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = H
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*J(p.Add(a, u(e))) = E
	*I(p.Add(a, v(u(e))+8)) = L
	*I(p.Add(a, u(h))) = e
	N = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if C == A {
		goto f
	}
	*I(p.Add(a, u(l0))) = C
f:
	O = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, O, e)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P + 1
	o = 0
	*I(p.Add(a, u(d))) = o
	q = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = o
	if q == o {
		goto g
	}
	Q = i(*B(p.Add(a, v(u(d))+8)))
	if Q != 1 {
		goto h
	}
	R = Fn7946(m, q+20)
	a = m.M
h:
	Fn9018(m, q, 32)
	a = m.M
g:
	D = e
d:
	m.G0 = d + 16
	return D + 20
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = l
	g = r
	n = f
	c = g
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if t <= s {
		goto i
	}
	w = *I(p.Add(a, u(c)))
	if w != 0 {
		f = c
		g = w
		n = f
		c = g
		goto b
	}
	k = c
	h = c
	goto a
j:
	k = c
	h = x
	goto a
i:
	if s <= t {
		k = c
		h = n
		goto a
	}
	x = c + 4
	y = *I(p.Add(a, v(u(c))+4))
	if y != 0 {
		f = x
		g = y
		n = f
		c = g
		goto b
	}
	goto j
e:
	return 0
}
func Fn50729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A d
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
	if j != 9802 {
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
	b = base.F64_eq(z, A)
a:
	return b
b:
	return 0
}
func Fn50732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A d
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
	if j != 9803 {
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
	b = base.F64_eq(z, A)
a:
	return b
b:
	return 0
}
func Fn50762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A d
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
	if j != 9813 {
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
	b = base.F64_eq(z, A)
a:
	return b
b:
	return 0
}
func Fn50782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A d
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
	if j != 9822 {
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
	b = base.F64_eq(z, A)
a:
	return b
b:
	return 0
}
func Fn50785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A d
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
	if j != 9824 {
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
	b = base.F64_eq(z, A)
a:
	return b
b:
	return 0
}
func Fn51144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, j, k i
	if l2 == 4 {
		c = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(c)
		*I(p.Add(a, u(l1))) = 11089448
		return
	}
	if !(1 < u(l2)) {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
		e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 2))) = h(e)
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(f)
		return
	}
	switch l2 + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(k)
	*I(p.Add(a, u(l1))) = 11089448
a:
	return
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if j == 11089456 {
		*I(p.Add(a, u(l1))) = l0
		return
	}
	*I(p.Add(a, u(l1))) = 0
	return
}
func Fn52005(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, j, d, k, l, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18398240), 4)))))
	if g == -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 22515
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 18398240, b+8, 22516)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 23988284, 4)))
	d = Fn65229(m, j, l0, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	e = 1016608
d:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	e = l
	goto d
}
func Fn52150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, j, k, e i
	f = *I(p.Add(a, base.MemoryEA32(m, u(l0), 12, 16)))
	if u(l1) < u(f) {
		goto c
	}
	b = Fn52149(m, l0, l1, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if c != 0 {
		goto d
	}
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8)))
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = d
e:
	return b + 8
b:
	return 0
c:
	j = Fn52151(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = e + l1
	return e
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4))) = h
	*I(p.Add(a, u(c))) = b
	goto e
}
func Fn52160(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var g, c, a, h, e, k, l, s, n, f, o, t, q, r i
	g = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(l1) {
		c = g
	} else {
		c = l1
	}
	a = i(u(c) >> 3)
	h = *I(p.Add(d, u(l0)))
	if u(c) < 8 {
	} else {
		if a == 0 {
		} else {
			base.MemoryFill(m, h, i(255), a)
		}
	}
	e = h + a
	k = c & 7
	if k == 0 {
		f = a
		o = e
	} else {
		l = -1
		s = i(j(l<<(uint(k)%32)) ^ j(l))
		*B(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 1))) = b(s)
		n = 1
		f = a + n
		o = e + n
	}
	t = *I(p.Add(d, v(u(l0))+4))
	q = i(u(t+7) >> 3)
	if q == f {
	} else {
		r = q - f
		if r == 0 {
		} else {
			base.MemoryFill(m, o, i(0), r)
		}
	}
	return
}
func Fn52182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, c, d, e, f, j, l, n, o, g, q i
	_ = n
	h = m.G0
	a = h - 1040
	m.G0 = a
	if l0 == 2 {
		goto b
	}
	c = 373337
c:
	if l0 == 1 {
		goto d
	}
	d = c
e:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = d
	e = a + 16
	f = Fn9423(m, e, 1024, 1528893, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1<<2+i(k[50]))), 0, 4)))
	n = Fn9444(m, e+f, 1024-f, l, l2)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn52210(m, g, a+16, g)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = a + 1040
	return
b:
	c = 350342
	goto c
d:
	d = 822551
	goto e
a:
	return
}
func Fn52250(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var a, e, f j
	var g, k, l, d i
	a = l1
	if 250 < v(a) {
		if 65535 < v(a) {
			if 16777215 < v(a) {
				*J(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 8))) = a
				l = 254
				*B(p.Add(c, u(l0))) = b(l)
				d = 9
			} else {
				*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(a)
				k = 253
				*B(p.Add(c, u(l0))) = b(k)
				e = j(v(a) >> 16)
				*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(e)
				f = j(v(a) >> 8)
				*B(p.Add(c, v(u(l0))+2)) = b(f)
				d = 4
			}
		} else {
			*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 2))) = h(a)
			g = 252
			*B(p.Add(c, u(l0))) = b(g)
			d = 3
		}
	} else {
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
		d = 1
	}
	return l0 + d
}
func Fn52567(m *base.Module) {
	a := m.M
	var g, c, b, d, h, j, l, e, f, n i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402948, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+12))
				l = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, j, l&2147483647)
				a = m.M
			}
			Fn9018(m, b, 24)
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
	f = *I(p.Add(a, k[51]))
	*I(p.Add(a, k[51])) = e
	if f == e {
	} else {
		n = *I(p.Add(a, k[52]))
		Fn9018(m, f, n<<2)
		a = m.M
	}
	return
}
func Fn52812(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, e, c, d, l, n, o, q i
	var f, g j
	h = Fn52798(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c != 0 {
		goto b
	}
	d = Fn52811(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, u(e))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, v(u(d))+36)) = n & 536870911
	return d
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 500, 4)))
	if o != 91118598 {
		goto c
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	g = 0
	*B(p.Add(a, v(u(c))+226)) = b(base.B2i32(f&134217728 == g))
	*B(p.Add(a, v(u(c))+224)) = b(base.B2i32(f&67108864 == g))
	return c
a:
	return 0
c:
	Fn58989(m, 842074, 518332, 2803)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, k, l, n, o, b, q, r, c, d, s, t, w, e i
	var x i
	var y j
	_ = k
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 1))))
	if f&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 252, 4)))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, l0, 64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	*J(p.Add(a, v(u(l1))+96)) = y
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	b = 0
	Fn54187(m, o, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+504))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+64)) = d
d:
	Fn54319(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+504))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	if e == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+24))
	if x != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+24)) = e
b:
	return
a:
	return
}
func Fn53008(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var c, e, f, g, h, k, b j
	var d, n, l, o, q i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(d+51200015) < 399999 {
		b = c
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
		if d == n {
			b = c
		} else {
			e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			if base.B2i32(d == 0)&base.B2i32(e == -4294967296) != 0 {
				b = c
			} else {
				if 4294967295 < v(e) {
					b = c
				} else {
					f = 0
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
					o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
					g = m.T0[q].(func(*base.Module, i, j) j)(m, l, base.I64_extend_i32_u(d)<<32|e)
					a = m.M
					if f < g {
						h = g
					} else {
						h = f
					}
					if g == 9223372036854775807 {
						k = f
					} else {
						k = h
					}
					b = k
				}
			}
		}
	}
	return b
}
func Fn53121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, k, l, n, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	Fn15659(m, a+14, c, 859068, 23)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	if g != 0 {
		goto b
	}
	Fn15659(m, a+12, c, 859149, 22)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(b, v(u(a))+12)))
	if j != 0 {
		goto b
	}
	*I(p.Add(b, u(a))) = 859042
	Fn52178(m, 1227, 0, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 1
c:
	m.G0 = a + 16
	return d
a:
	return 0
b:
	l = Fn53122(m, l2, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto c
}
func Fn53155(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, g, h, j, k, l, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
			f = c
		} else {
			b = e + -32
			for {
				g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < g {
				} else {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, h, j&2147483647)
					a = m.M
				}
				if b != c {
					b = b + -32
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(l0)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = l
		}
		*I(p.Add(a, v(u(d))+4)) = c
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn53909(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, d, b, c, h, j, l, n, o i
	_ = j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 62, 1))))
	if e&16 == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn53910(m, f+88, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = d
	b = *I(p.Add(a, k[53]))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = c
	if c == d {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = l0
c:
	*I(p.Add(a, v(u(b))+88)) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if h != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+92)) = l0
d:
	j = 96
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(96), 4)))))
	n = l + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(96), 4))), u(n))
	return
b:
	Fn58989(m, 468022, 505635, 1048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53940(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var c, d, b, f, k, g, h, j, a, l i
	c = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = c & 255
	if 16 < u(d) {
		goto b
	}
	b = i(u(c)>>8) & 65535
	f = i(1) << (uint(d) % 32)
	if f&34636 != 0 {
		a = b
		goto a
	}
	if f&88114 != 0 {
		goto c
	}
	if d != 13 {
		goto b
	}
	if l1 == 0 {
		a = b
		goto a
	}
	k = *I(p.Add(e, v(u(l0))+4))
	if k&1024 != 0 {
		a = b
		goto a
	}
	g = i(u(c)>>24) & 31
	h = 5
	j = base.I32_div_u_s(g, h)
	if (g-j*h)&255 == j {
		a = b
		goto a
	}
c:
	a = 0
a:
	return a
b:
	Fn58989(m, 0, 501469, 476)
	e = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn53965(m *base.Module) {
	a := m.M
	var g, h, d, e, j, l, n, b, c, o, q, r, f, s, t i
	g = 0
	h = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if e == g {
		b = d
		goto b
	}
	j = Fn53966(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9058(m, j)
	a = m.M
	n = *I(p.Add(a, k[54]))
	b = n
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if c == 0 {
		f = b
		goto c
	}
	Fn53967(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	Fn9058(m, c)
	a = m.M
	r = *I(p.Add(a, k[54]))
	f = r
c:
	Fn53150(m, f+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *I(p.Add(a, k[54]))
		Fn9058(m, t)
		a = m.M
		return
	}
a:
	return
d:
	m.ExcPending = 0
	m.G0 = h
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
func Fn54056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, o, g, b, d, h, q, e, j, k, r, s, t, w, c i
	var l, x i
	n = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 2))))
	if o == 0 {
		goto b
	}
	g = 0
	b = f
	d = g
	h = g
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = q + d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	if j == -1 {
		c = b
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == 0 {
		c = b
		goto a
	}
	r = Fn59051(m, l1, k, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*I(p.Add(a, u(e))) = r
	w = *I(p.Add(a, v(u(l0))+12))
	c = w
a:
	l = h + 1
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	if u(l) < u(x) {
		b = c
		d = d + 20
		h = l
		goto c
	}
b:
	return
d:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn54274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, h, n, j, d, k, e, f, o, g i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == l2 {
		goto a
	}
	b = l1
b:
	h = b + 16
	Fn54292(m, c+8, l0, l0+4, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto d
	}
	d = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto e
	}
	g = d
f:
	if g != l2 {
		b = g
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	return
d:
	e = b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != o {
		e = f
		goto g
	}
	g = f
	goto f
}
func Fn54290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, d, n, o, q, r, e, c, f, s, g, t i
	var w j
	_ = o
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	d = i(u(l)>>1) & 15
	if d != 0 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, u(l0))) = n&-131072 | i(512)<<(uint(d)%32)&130048
		o = 0
		q = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		e = (q | r<<16) & 131071
		if e != 0 {
			c = e | 131072
		} else {
			c = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
		f = l0 + 6
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		g = 16
		t = i(u(s<<(uint(g)%32)&16515072|c) >> (uint(g) % 32))
		*B(p.Add(a, u(f))) = b(t)
		return
	}
	w = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = w
	return
}
func Fn54296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, a, c, e, f, g, d, h, j i
	b = 5
	a = base.I32_div_u_s(l1, b)
	c = l3 + b
	if 4 < u(c) {
		goto b
	}
	if i(1)<<(uint(c)%32)&25 != 0 {
		goto c
	}
b:
	if l1-a*5 == a {
		goto d
	}
	e = base.I32_rem_u_s(l2, a)
	if e != 0 {
		goto e
	}
	f = Fn53029(m, i(u(l0)>>16)&32767, l2, l3, l4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
e:
	Fn58989(m, 1428135, 514785, 70)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1428232, 514785, 66)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u(l2) < u(l3) {
		goto f
	}
	d = l3
g:
	return d
a:
	return 0
f:
	d = l2
	goto g
}
func Fn54816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = Fn54793(m, g, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
	*I(p.Add(a, v(u(b))+20)) = l1
	o = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = o
	Fn54817(m, f, b+8, k+l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return 0
	}
a:
	return 0
}
func Fn54939(m *base.Module) int32 {
	var v u
	a := m.M
	var w, c, e, j, l, n, o, x, y, f, z, q, A, r, B, s i
	var t, C, E, F i
	var b, g, h d
	_ = x
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if w != 0 {
		goto b
	}
	b = d(0)
c:
	if base.F64_eq(b, d(0)) != 0 {
		goto a
	}
	E = 0
	g = *D(p.Add(a, k[57]))
	h = *D(p.Add(a, k[58]))
	if base.F64_le(g, h) == E {
		goto d
	}
	if base.F64_ne(g, d(0)) != 0 {
		goto e
	}
	if base.F64_ge(b, h) == 0 {
		goto a
	}
	return 100
d:
	Fn58989(m, 96479, 504076, 2432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	c = 0
	e = 8880
	j = c
	l = c
	n = c
	o = c
g:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	x = 0
	y = *I(p.Add(a, k[55]))
	f = y + e
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+136, i(0), 4)))))
	q = z + j
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+72, i(0), 4)))))
	r = A + l
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	s = B + n
	t = o + 1
	C = *I(p.Add(a, k[56]))
	if u(t) < u(C) {
		e = e + 9120
		j = q
		l = r
		n = s
		o = t
		goto g
	}
	b = base.F64_div(base.F64_convert_i32_u(s*100), base.F64_convert_i32_u(q+r+1))
	goto c
e:
	if base.F64_ge(b, g) == 0 {
		goto a
	}
	return base.I32_trunc_sat_f64_u(base.F64_div(base.F64_mul(b, d(100)), base.F64_add(h, d(1))))
f:
	return 0
}
func Fn55250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, j, k, d, b, e, f, l, n, o, q, g, r i
	h = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+c<<2)), 0, 4)))
	d = l1
	b = k
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if e == -1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = Fn59051(m, l, f, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = n
a:
	g = d + -1
	if g != 0 {
		d = g
		b = b + 20
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = r + l2
	return
c:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn55540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	if b == 0 {
		goto b
	}
	c = b + -1
	*I(p.Add(a, v(u(l1))+168)) = c
	if c != 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(l1))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 0, 4))) = 0
	e = *I(p.Add(a, u(l1)))
	if e != 1 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = f + -1
e:
	h = Fn55541(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
c:
	return
b:
	Fn58989(m, 1082571, 340269, 603)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = g + -1
	goto e
a:
	return
}
func Fn55839(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, e, f, j, k, g, b, l, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch h {
	case 0:
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 4, 5, 6:
		goto f
	}
	Fn58989(m, 0, 504523, 321)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn9058(m, l0)
	a = m.M
	return n
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, l)
	a = m.M
	Fn9058(m, b)
	a = m.M
	goto a
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	b = g
	goto c
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto a
	}
	e = d
g:
	f = Fn55839(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f != 0 {
		e = f
		goto g
	}
	goto a
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != 0 {
		b = c
		goto c
	}
	goto a
b:
	return 0
}
func Fn55937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, j, k, c, l, n, d, o, q, r, e, s, t, f, w i
	var x, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 1))))
	if h&1 == 0 {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+28)) = j
b:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = Fn9055(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+84))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 4))) = d
	o = *I(p.Add(a, v(u(b))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 4))) = d
	q = *I(p.Add(a, v(u(b))+4))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 49, 1))))
	if r&128 != 0 {
		goto c
	}
	e = 0
	s = Fn58354(m, c, 1, b, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
d:
	Fn9058(m, c)
	a = m.M
	return g
a:
	return 0
c:
	f = 0
	w = Fn58349(m, c, 1, b, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
	goto d
}
func Fn55938(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, b, j, k, l, d, n, o, q, e, r, s, f, t, w i
	var g i
	h = m.G0
	c = h - 65536
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 1))))
	if j&1 == 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+28)) = k
a:
	l = *I(p.Add(a, v(u(b))+84))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 4))) = d
	n = *I(p.Add(a, v(u(b))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 4))) = d
	o = *I(p.Add(a, v(u(b))+4))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 49, 1))))
	if q&128 != 0 {
		goto b
	}
	e = 1
	r = Fn58354(m, c, e, b, 0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	g = r
d:
	m.G0 = c + 65536
	return g
b:
	f = 1
	t = Fn58349(m, c, f, b, 0, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = t
		goto d
	}
c:
	return 0
}
func Fn56212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, j, d, e, k, l, n, o i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if g&32 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if c&2 != 0 {
		goto c
	}
	if c&4 != 0 {
		goto a
	}
	h = 0
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870612, 1))))
	if j&1 == h {
		goto a
	}
c:
	d = 0
	e = Fn55778(m, l0, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 10 {
		goto a
	}
	l = Fn59013(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	*I(p.Add(a, u(b))) = l1
	Fn25222(m, l2, 1, 1088, 195401, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn56576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, j, b, k, c, d, l, f, n, o, q, r, s, g, h i
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if c < e {
		goto a
	}
	d = c
b:
	if d != 0 {
		goto c
	}
	g = 0
	h = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = h
	m.G0 = b + 16
	return
c:
	l = *I(p.Add(a, u(l3)))
	if c < 0 {
		goto e
	}
	f = l3
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i, i, i))(m, l1, l2, f, d, b+12, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = r
	h = s
	goto d
a:
	d = k
	goto b
e:
	f = l
	goto f
g:
	return
}
func Fn56587(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, b, j, l, n, o, q, r, s, t, w i
	_ = l
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	if d == c {
		goto b
	}
	Fn53150(m, 18410780)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn53150(m, 18410812)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53150(m, 18410844)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[59]))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	l = Fn58607(m, b+472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, k[59]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	Fn54284(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn59042(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, k[59]))
	Fn9058(m, w)
	a = m.M
	*I(p.Add(a, k[59])) = t
b:
	return
a:
	return
}
func Fn56593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, t, c, d, e, f, g, h, k, l, b, n, o, q, r, w i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = base.I32_rem_u_s(s, t&131071)
	d = c << 2 & 4
	e = d | l3
	f = 1
	g = l0 + i(u(c)>>(uint(f)%32))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 94, 1))))
	k = base.I32_rotl(i(-2), e) & h
	l = i(j(f<<(uint(e)%32)) | j(h))
	if l3 != 0 {
		if l4 != 0 {
			q = l
		} else {
			q = k
		}
		r = q
	} else {
		if 1 < u(l4) {
			b = l
		} else {
			b = k
		}
		n = i(2) << (uint(d) % 32)
		if l4&1 != 0 {
			o = i(j(b) | j(n))
		} else {
			o = b & i(j(n)^j(i(-1)))
		}
		r = o
	}
	Fn57541(m, g+94, r, 1, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	return
}
func Fn56698(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, e, r, f, c, s, t, g, b, d, w i
	var x, h i
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	e = i(u(q)>>1) & 15
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if e != 0 {
		goto b
	}
	f = r & 131071
c:
	c = l + f
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-9)), 0, 1))))
	g = s<<8 | t
	if g == 0 {
		goto a
	}
	b = c + -12
	d = j
d:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if w|x != 0 {
		goto e
	}
	return d
a:
	return 65535
b:
	f = i(512) << (uint(e) % 32) & 130048
	goto c
e:
	h = d + 1
	if g != h {
		b = b + -2
		d = h
		goto d
	}
	goto a
	goto a
}
func Fn57356(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n i
	var o j
	_, _, _ = e, g, l
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11178228), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	o = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = o
	e = Fn52780(m, 18411788, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23952, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = 0
		n = *I(p.Add(b, base.MemoryEA(m, 0, 18515244, 4)))
		*I(p.Add(b, k[60])) = n + 6
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn57366(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, g, h, j, k, l, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
			f = c
		} else {
			b = e + -24
			for {
				g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < g {
				} else {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, h, j&2147483647)
					a = m.M
				}
				if b+-24 != c {
					b = b + -48
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(l0)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			f = l
		}
		*I(p.Add(a, v(u(d))+4)) = c
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn57404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, j, c, k, d, l, n, o, q, e, r, s, t i
	var w, x i
	_, _, _, _, _ = f, j, o, s, w
	f = Fn9696(m, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	j = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l1)))
	if b < 0 {
		goto e
	}
	d = l1
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+c+-1)), 0, 1))))
	if l == 47 {
		goto g
	}
d:
	Fn7959(m, l1, 47)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
g:
	o = Fn7953(m, l1, 1259554, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17707676, 4)))
	r = Fn9478(m, e)
	a = m.M
	s = Fn7953(m, l1, e, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn7953(m, l1, 342669, 11)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
b:
	c = h
	goto c
e:
	d = k
	goto f
}
func Fn57659(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n i
	var o j
	_, _, _ = e, g, l
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11179132), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	o = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = o
	e = Fn52780(m, 18424728, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24023, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = 0
		n = *I(p.Add(b, base.MemoryEA(m, 0, 18515244, 4)))
		*I(p.Add(b, k[60])) = n + 3
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn57677(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, k, l i
	var n j
	_, _, _ = e, g, k
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11179232), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	n = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = n
	e = Fn52780(m, 18424840, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24024, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn9255(m, 24025, 0, 1024)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn57773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var g, d, a, e, h, j, k, f, l, n, o i
	_ = j
	g = 0
	d = l0 + 2
	if u(l1) < u(d) {
		f = g
		goto b
	}
	a = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if a == 0 {
		goto a
	}
	e = i(*B(p.Add(c, u(l0))))
	if 94 <= u(a+e) {
		goto a
	}
	h = d + a
	if u(l1) < u(h) {
		f = g
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto a
	}
	j = base.B2i32(a == 0)
	if a == 0 {
		goto d
	}
	base.MemoryCopy(m, l2+e, d, a)
d:
	if a == 0 {
		goto c
	}
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 4)))
	base.MemoryCopy(m, k+e, d, a)
c:
	f = h
b:
	return f
a:
	l = 0
	n = *I(p.Add(c, base.MemoryEA(m, 0, 18416396, 4)))
	o = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(n)), 152, 1))) = b(o)
	return l
}
func Fn57797(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, e, c, f, n, o, q, d, g, r, s, h, t i
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 100
	k = 1
	*B(p.Add(a, v(u(l0))+64)) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if e == j {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = *I(p.Add(a, v(u(c))+4))
	d = q
	g = f
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = Fn9471(m, r, n)
	a = m.M
	if s == 0 {
		goto c
	}
	h = g + -1
	if h != 0 {
		d = d + o
		g = h
		goto b
	}
a:
	Fn58989(m, 1432778, 506371, 951)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return l0
d:
	return 0
}
func Fn57822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, g, h, b, e, j, k, f, l, n, o, q i
	_ = n
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	h = *I(p.Add(a, v(u(c))+4))
	b = h
	e = d
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = Fn9471(m, j, l1)
	a = m.M
	if k == 0 {
		goto c
	}
	f = e + -1
	if f != 0 {
		b = b + g
		e = f
		goto b
	}
a:
	Fn57818(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	n = Fn57867(m, l, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
d:
	return
}
func Fn57823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, g, h, b, e, j, k, f, l, n, o, q i
	_ = n
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	h = *I(p.Add(a, v(u(c))+4))
	b = h
	e = d
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = Fn9471(m, j, l1)
	a = m.M
	if k == 0 {
		goto c
	}
	f = e + -1
	if f != 0 {
		b = b + g
		e = f
		goto b
	}
a:
	Fn57818(m, l0, l1, l2, l3, 1, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	n = Fn57867(m, l, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
d:
	return
}
func Fn57825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, h, j, b, f, k, l, g, d, n, o, q, r i
	_ = o
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = *I(p.Add(a, v(u(c))+4))
	b = j
	f = e
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn9471(m, k, l1)
	a = m.M
	if l == 0 {
		goto c
	}
	g = f + -1
	if g != 0 {
		b = b + h
		f = g
		goto b
	}
a:
	Fn57818(m, l0, l1, l2, 4, 6, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return
c:
	d = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	o = Fn57867(m, n, l2, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
d:
	return
}
func Fn57826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, h, j, b, f, k, l, g, d, n, o, q, r i
	_ = o
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = *I(p.Add(a, v(u(c))+4))
	b = j
	f = e
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn9471(m, k, l1)
	a = m.M
	if l == 0 {
		goto c
	}
	g = f + -1
	if g != 0 {
		b = b + h
		f = g
		goto b
	}
a:
	Fn57818(m, l0, l1, l2, 8, 6, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return
c:
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	o = Fn57867(m, n, l2, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
d:
	return
}
func Fn57919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, b i
	var g, h, j, k, l, n, o, q d
	e = 0
	if u(l1) < 8 {
		b = e
		goto a
	}
	if u(l3) < 8 {
		b = e
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_gt(g, h) != 0 {
		goto b
	}
	c = -1
	if base.F64_gt(h, g) != 0 {
		b = c
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if base.F64_gt(j, k) != 0 {
		goto b
	}
	if base.F64_gt(k, j) != 0 {
		b = c
		goto a
	}
	l = *D(p.Add(a, v(u(l0))+8))
	n = *D(p.Add(a, v(u(l2))+8))
	if base.F64_gt(l, n) != 0 {
		goto b
	}
	if base.F64_gt(n, l) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if base.F64_gt(o, q) != 0 {
		b = 1
		goto a
	}
	if base.F64_gt(q, o) != 0 {
		goto c
	}
	f = 0
d:
	b = f
a:
	return b
b:
	return 1
c:
	f = -1
	goto d
}
func Fn57933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, o, c, q, r, f, g, d, s, t, h, j, k, l i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if u(e) < 65 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		if c&67108864 == 0 {
			if c&33554432 == 0 {
				l = c & 1023
			} else {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
				f = 0
				g = l1
				d = r
				for {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
					h = -1
					j = i(u(t^h)>>8)&1 + f
					k = g + h
					if k != 0 {
						f = j
						g = k
						d = d + 12
						continue
					}
					break
					break
				}
				l = j
			}
			return l
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<2)), 76, 4)))
		return q
	}
	n = 0
	*B(p.Add(a, u(l2))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	return o
}
func Fn58065(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, j, c, d, n, k, e, f, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+12))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	if b != 0 {
		goto b
	}
	h = 0
	e = h
	f = h
a:
	if f&65535 == b {
		goto c
	}
	l = e
d:
	return l
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	c = j
	d = 0
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 1))))
	if n&64 == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+24)) = d + 1
	e = c
	f = d
	goto a
g:
	e = j + (b+-1)&65535*20
	f = b
	goto a
f:
	k = d + 1
	if b != k {
		c = c + 20
		d = k
		goto e
	}
	goto g
c:
	l = 0
	goto d
}
func Fn58229(m *base.Module, l0 int32) {
	a := m.M
	var h, e, c, j, k, b, f, l, d, g, n, o i
	h = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		b = e
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	Fn9058(m, j)
	a = m.M
	*I(p.Add(a, v(u(c))+140)) = 0
	k = *I(p.Add(a, v(u(l0))+12))
	b = k
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	d = f
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+12)) = 0
b:
	return
a:
	m.ExcPending = 0
	m.G0 = h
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
func Fn58239(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n i
	var o j
	_, _, _ = e, g, l
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11195308), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	o = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = o
	e = Fn52780(m, 18426124, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24112, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = 0
		n = *I(p.Add(b, base.MemoryEA(m, 0, 18515244, 4)))
		*I(p.Add(b, k[60])) = n + 1
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn58258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, l, n, h, j, c, a, d, k, s, o, t, q, r, e, f i
	g = l0 + 4
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto e
	}
	e = g
	f = g
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	return f
e:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 20, 4)))
	h = *I(p.Add(b, v(u(l2))+16))
	c = g
	d = l
	j = c
	a = d
b:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4)))
	if u(h) < u(k) {
		goto f
	}
	if h != k {
		goto c
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 4)))
	if u(s) <= u(n) {
		goto c
	}
f:
	o = *I(p.Add(b, u(a)))
	if o != 0 {
		c = a
		d = o
		j = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
d:
	e = a
	f = q
	goto a
c:
	if u(k) < u(h) {
		goto g
	}
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 4)))
	if u(n) <= u(t) {
		e = a
		f = j
		goto a
	}
g:
	q = a + 4
	r = *I(p.Add(b, v(u(a))+4))
	if r != 0 {
		c = q
		d = r
		j = c
		a = d
		goto b
	}
	goto d
	goto d
}
func Fn58270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k i
	var l j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23407
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = 9916788
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, v(u(l1))+8)) = 23407
	*I(p.Add(a, v(u(l1))+12)) = 9916788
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
func Fn58292(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11196480), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18426276, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24143, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		*J(p.Add(b, base.MemoryEA(m, 0, 18426296, 8))) = 4636737291354636288
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn58438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, d, k, c, e, l, f, n, o, g, q, r i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = i(*H(p.Add(a, v(u(l0))+2)))
	d = 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	c = h + j*d + k*d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if e&255 != 0 {
	} else {
		l = i(*B(p.Add(a, v(u(l3))+8)))
		f = l | e
		*I(p.Add(a, v(u(c))+16)) = f
		n = *I(p.Add(a, v(u(l3))+4))
		*I(p.Add(a, v(u(c))+12)) = n
		o = i(*H(p.Add(a, v(u(l3))+9)))
		g = o<<8 | f&-16776961
		*I(p.Add(a, v(u(c))+16)) = g
		q = *I(p.Add(a, v(u(l3))+8))
		*I(p.Add(a, v(u(c))+8)) = l2
		r = 0
		*B(p.Add(a, v(u(c))+4)) = b(r)
		*I(p.Add(a, u(c))) = l1
		*I(p.Add(a, v(u(c))+16)) = g&-520093697 | q&520093696
	}
	return
}
func Fn58553(m *base.Module) {
	b := m.M
	var c, d, e, a, f i
	var g, h, l j
	c = 0
	atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, c, i(18416520), 4))), u(c))
	d = 5
	*I(p.Add(b, base.MemoryEA(m, 0, 18424720, 4))) = d
	e = d
	a = 64
	for {
		switch e + -3 {
		case 0:
			h = 0
			atomic.StoreUint64(V(p.Add(b, base.AtomicEA(m, a+18416520, i(0), 8))), v(h))
		default:
			g = 0
			atomic.StoreUint64(V(p.Add(b, base.AtomicEA(m, a+18416520, i(0), 8))), v(g))
		case 2:
			l = 0
			atomic.StoreUint64(V(p.Add(b, base.AtomicEA(m, a+18416520, i(0), 8))), v(l))
		}
		if a == 8192 {
			break
		}
		f = *I(p.Add(b, k[61]))
		e = f
		a = a + 64
		continue
		break
	}
	return
}
func Fn58588(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, k, l i
	var n j
	_, _, _ = e, g, k
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11198844), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	n = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = n
	e = Fn52780(m, 18515088, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24225, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn9255(m, 24226, 0, 1024)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn58829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, g, h, b, j, k, e, f, l, n i
	c = 0
	d = Fn53298(m, l0, c, 46, c, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if h != 3 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	Fn57541(m, b+24, 21, 2, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 38, 8))) = 1212502866
	k = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = e + -264
	if f == k {
		goto c
	}
	base.MemoryFill(m, b+56, i(255), f)
c:
	Fn57544(m, b+38, e+-46, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	Fn58989(m, 838485, 513647, 1144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58940(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, k, c, l, n i
	var d j
	e = m.G0
	Fn53150(m, l0+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != h {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	Fn9058(m, k)
	a = m.M
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*J(p.Add(a, u(l0))) = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	Fn9058(m, c)
	a = m.M
d:
	return l0
a:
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
c:
	Fn58941(m, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = b + 512
	goto b
e:
	return 0
}
func Fn59064(m *base.Module, l0 int32, l1 int32) {
	var f u
	a := m.M
	var b, g, h, c, j, d, k, e, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	g = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if h == g {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto e
	}
	if l1 < 4 {
		goto c
	}
	Fn8023(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d != 0 {
		goto f
	}
	e = 0
g:
	if l1 <= e {
		goto d
	}
	goto c
e:
	Fn58989(m, 1470704, 517466, 87)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 970372, 517466, 86)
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
d:
	return
f:
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	e = k
	goto g
	goto d
}
func Fn59078(m *base.Module, l0 int32) {
	a := m.M
	var h, j, d, k, e, b, f, l, c, g, n, o i
	if l0 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(468), 4)))))
	if j != 2 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if d == 0 {
		goto b
	}
	Fn54285(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+448))
	if e == 0 {
		goto b
	}
	Fn9058(m, e)
	a = m.M
b:
	b = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	c = f
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto e
	}
d:
	Fn59042(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn59140(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var h, k, l, c, n, d, o, q, r, s, t, e, f, w, x, y i
	var z, g i
	var A j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if h != 0 {
		goto c
	}
	k = Fn59411(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn59262(m, k, 1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+264)) = c
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d < o {
		g = d
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, c, q, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	A = *J(p.Add(a, v(u(l0))+80))
	if l1 < A {
		goto d
	}
	e = 1
	*B(p.Add(a, v(u(l0))+144)) = b(e)
	return e
b:
	return g
a:
	return 0
d:
	f = *I(p.Add(a, v(u(l0))+264))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, f, base.I32_wrap_i64(l1))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto b
}
func Fn59229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, b, n, o, d, q, f, e, g, r, s i
	var t, h j
	Fn59224(m, l0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	if b != n {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+372))
	return o
a:
	return 0
b:
	d = b + -1
	if b < 1 {
		e = d
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(q+d<<3)), 0, 8)))
	if t&4278190080 == 83886080 {
		goto d
	}
	f = d
e:
	e = f
c:
	if l1 == 0 {
		goto f
	}
	g = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 0 < r {
		goto g
	}
	h = 117440512
h:
	Fn60658(m, c, h, e, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	return e
d:
	f = b + -2
	goto e
g:
	h = 0
	goto h
}
func Fn59480(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 0 < c {
		goto b
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525668), 4)))))
	if d == 2 {
		goto c
	}
	e = Fn60174(m, 18525668)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Fn59481(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18525672, 4))) = h
	Fn60175(m, 18525668)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	k = *I(p.Add(a, u(l0)))
	if !(0 < k) {
		l = *I(p.Add(a, base.MemoryEA(m, 0, 18525680, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		return n
	}
b:
	return 9359917
c:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525672, 4)))
	if b < 1 {
		goto d
	}
	*I(p.Add(a, u(l0))) = b
	goto b
a:
	return 0
}
func Fn59565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, d, l, n, o, q, r, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = l1
	h = m.T0[g].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(b))) = k
	d = Fn60056(m, c, b, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n <= -1 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = o
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	e = r
	goto c
}
func Fn59659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, c, j, k, l, n, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch l0 ^ -1 + l1 {
	case 0:
		e = b
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
	}
	Fn9185(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return e
b:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	e = b&31<<6 | n&63
	goto a
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	c = 63
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	return h&c<<12 | b&7<<18 | j&c<<6 | k&c
c:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	d = 63
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	return f&d<<6 | b<<12&61440 | g&d
e:
	return 0
}
func Fn59848(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_, _ = k, n
	c = m.G0
	b = Fn59366(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn60173(m, 18525940)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	h = Fn9471(m, f, g)
	a = m.M
	if h == 0 {
		goto c
	}
	k = Fn59367(m, l0+92, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn59827(m, b, l0+296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn59813(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525964), 4)))))
	Fn8040(m, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return l0 + 296
	}
a:
	return 0
b:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525964), 4)))))
	Fn8040(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn59930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, d, n, e, f, o, b, g, q, h, r, j, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = i(*H(p.Add(a, v(u(l0))+12)))
	if c&2 != 0 {
		d = l0 + 14
	} else {
		d = l
	}
	n = *I(p.Add(a, v(u(l0))+16))
	e = base.I32_extend16_s(c)
	if e < 0 {
		f = n
	} else {
		f = e >> 5
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = o + l1<<3
	g = l1 + -1
	for {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = l2 + 1 + q
		if u(f) <= u(h) {
			j = 65535
		} else {
			r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+h<<1)), 0, 2))))
			j = r
		}
		k = g + 1
		if l3 == j&65535 {
			b = b + 8
			g = k
			continue
		}
		break
		break
	}
	return k
}
func Fn59948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, b, c, k, f, g, h, d, l, n i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < j {
		goto a
	}
	b = e
	c = 11477184
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k < l1 {
		goto c
	}
	h = b
d:
	d = Fn60051(m, 24766, 24767, 0, h, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	n = *I(p.Add(a, u(l2)))
	if 0 < n {
		goto a
	}
	if d != 0 {
		goto f
	}
	*I(p.Add(a, u(l2))) = 7
	return
a:
	return
g:
	h = f
	goto d
c:
	f = 28
	g = b + 1
	if g != f {
		b = g
		c = c + 4
		goto b
	}
	goto g
e:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 24359
	goto a
}
func Fn60009(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, e, g, c, h, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, v(u(l0))+12))
	if b <= f {
		d = 65535
	} else {
		e = b + -1
		*I(p.Add(a, v(u(l0))+8)) = e
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		c = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+e<<1)), 0, 2))))
		if e <= f {
			d = c
		} else {
			if c&64512 != 56320 {
				d = c
			} else {
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+b<<1+-4)), 0, 2))))
				if h&64512 != 55296 {
					d = c
				} else {
					*I(p.Add(a, v(u(l0))+8)) = b + -2
					d = c + h<<10 + -56613888
				}
			}
		}
	}
	return d
}
func Fn60116(m *base.Module, l0 int32) int32 {
	g := m.M
	var h, q, b, j, a, c, r, k, l, d, n, o, e, f i
	h = *I(p.Add(g, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		return 0
	}
	q = *I(p.Add(g, u(l0)))
	b = q
	j = h
	a = 0
c:
	c = i(*B(p.Add(g, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c == 45 {
		goto d
	}
	r = base.B2i32(u((c&223+-65)&255) < 26)
	k = a + r
	if u((c&223+-65)&255) < 26 {
		d = k
		goto a
	}
	e = k
	f = 0
b:
	return f & base.B2i32(u(e+-3) < 6)
e:
	e = d
	f = n
	goto b
a:
	n = 1
	o = j + -1
	if o != 0 {
		b = b + n
		j = o
		a = d
		goto c
	}
	goto e
d:
	l = 0
	if 5 < u(a+-3) {
		e = a
		f = l
		goto b
	}
	d = l
	goto a
}
func Fn60154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, c, k, e, l, n, o, f, q, r, s, t, w, d i
	var x j
	b = 0
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if b < h {
		d = b
		goto b
	}
	c = Fn60392(m, 69684)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = Fn60155(m, c, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	r = *I(p.Add(a, u(l2)))
	if 1 <= r {
		goto e
	}
	return e
b:
	return d
c:
	f = 0
	q = *I(p.Add(a, u(l2)))
	if f < q {
		d = f
		goto b
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
a:
	return 0
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
e:
	s = Fn60156(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn60393(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn60512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, k, l, f, j, g, h i
	if l2 < 1 {
		goto a
	}
	c = l2
	d = 0
b:
	b = i(u(d+c) >> 1)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b<<2)), 0, 4)))
	if e < 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = k + e
d:
	j = Fn9471(m, l3, f)
	a = m.M
	if 0 <= j {
		goto e
	}
	g = b
	h = d
f:
	if h < g {
		c = g
		d = h
		goto b
	}
a:
	return -1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	return b
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = l + e&2147483647
	goto d
e:
	if j == 0 {
		goto g
	}
	g = c
	h = b + 1
	goto f
}
func Fn60537(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, j, l i
	_ = j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11534152
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if b == 11206224 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if b == l0+68 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto c
	}
	f = *I(p.Add(a, k[62]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	j = Fn60353(m, l0+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return l0
c:
	Fn9058(m, b)
	a = m.M
	goto a
d:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn60594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, k, l, n, o, q, r, s i
	var t j
	_ = n
	d = m.G0
	c = Fn60593(m, l0, l1, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < f {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	b = Fn60392(m, 64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(l)
	*I(p.Add(a, u(b))) = 11515044
	n = Fn60348(m, b, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = b
	s = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = s | 40
b:
	return c
a:
	return 0
d:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn60602(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, b, h, c, d, k j
	var l, n, s, o, e, q, r, t, f, w i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if -1 < g {
		k = g
	} else {
		l = *I(p.Add(a, v(u(l0))+60))
		b = *J(p.Add(a, v(u(l0))+16))
		n = base.I32_wrap_i64(b)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+n<<1)), 0, 2))))
		if s == 0 {
			d = b
			f = n
		} else {
			o = base.I32_wrap_i64(b)
			h = b
			e = o<<1 + l + 2
			q = o
			for {
				r = q + 1
				c = h + 1
				t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
				if t != 0 {
					h = c
					e = e + 2
					q = r
					continue
				}
				break
				break
			}
			*J(p.Add(a, v(u(l0))+16)) = c
			d = c
			f = r
		}
		*I(p.Add(a, v(u(l0))+44)) = f
		*J(p.Add(a, v(u(l0))+80)) = d
		*I(p.Add(a, v(u(l0))+28)) = f
		w = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = w & -3
		k = d
	}
	return k
}
func Fn60685(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, j, l, n, o, q, b, r, s, d, e, f, t, w i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12880, 4)))
	h = *I(p.Add(a, v(u(l0))+508))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 688, 4)))
	if g != c {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+v(k[64])))
	f = j
c:
	t = *I(p.Add(a, v(u(l0))+v(k[65])))
	Fn60720(m, t, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[63]))) = c
	l = *I(p.Add(a, v(u(l0))+v(k[64])))
	n = Fn52215(m, l, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+508))
	b = Fn52214(m, q+4, 67108864, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[64]))) = b
	if b != -1 {
		f = b
		goto c
	}
d:
	s = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+496)), 0, 4)))
	if d != 0 {
		goto e
	}
	e = -1
f:
	return e
a:
	return 0
e:
	e = d
	goto f
}
func Fn60947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h, j, k, l, n, o, q, r, s, t i
	_ = o
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = l1 + l2
	h = Fn60908(m, g, b+28, d, b+8, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
c:
	k = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, v(u(l0))+4))
	o = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, k, l, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+8))
	s = Fn60908(m, r, b+28, d, b+8, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	return 0
a:
	return 0
}
func Fn61030(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, g, c, h, d, j, b, e i
	if v(l1+-4294967296) < 18446744069414584321 {
		e = 1
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 564, 4)))
	if g == 67108864 {
		goto b
	}
	c = 3
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	d = Fn7882(m, 0, base.I32_wrap_i64(l1), c, 16385, h, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 460, 4))) = d
	if d != -1 {
		goto e
	}
	*I(p.Add(a, v(u(b))+460)) = 0
	return 1
a:
	return e
b:
	c = 1
	goto c
d:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4))) = 25251
	*I(p.Add(a, v(u(b))+508)) = 25252
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 8))) = l1
	e = 0
	goto a
}
func Fn61106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, av, O, q, aw, h, P, Q, R, S, ax, U, V, W, ay, X i
	var Y, Z, r, az, k, l, aA, g, aB, aC, aD, aE, aF, aa, ab, s i
	var t, ac, ad, w, ae, af, x, n, o, aG, aH, aI, ag, ah, y, c i
	var z, d, ai, A, aj, C, ak, D, al, E, am, an, F, ao, ap, G i
	var aq, J, ar, as, K, e, f, L, at, au i
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N == 0 {
		goto d
	}
	av = *I(p.Add(a, u(l1)))
	O = N + -1
	U = O
	V = av & (i(1) << (uint(O) % 32))
e:
	*I(p.Add(a, v(u(l1))+4)) = U
	if V == 0 {
		goto f
	}
	W = l3 - l2
	if W == 0 {
		goto b
	}
	base.MemoryFill(m, l2, i(0), W)
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(q) < u(aw) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	S = 0
h:
	*I(p.Add(a, u(l1))) = S
	ax = *I(p.Add(a, u(l1)))
	U = 31
	V = ax & -2147483648
	goto e
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = q + 4
	P = 24
	Q = 65280
	R = 8
	S = h<<(uint(P)%32) | h&Q<<(uint(R)%32) | (i(u(h)>>(uint(R)%32))&Q | i(u(h)>>(uint(P)%32)))
	goto h
b:
	return
f:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	X = l3 - ay
	Y = -1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	az = *I(p.Add(a, v(u(l1))+4))
	k = l2
	l = az
i:
	if u(l) < u(r) {
		goto j
	}
	aA = *I(p.Add(a, u(l1)))
	s = l
	t = aA
k:
	ac = *I(p.Add(a, u(Z)))
	ad = s - r
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+i(u(t)>>(uint(ad)%32))&i(j(Y<<(uint(r)%32))^j(Y))<<1)), 0, 2))))
	ae = base.I32_extend16_s(w)
	if -1 < ae {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ae)
	L = s - i(u(w)>>8)&31
m:
	at = k + 1
	if at != X {
		k = at
		l = L
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = L
n:
	au = *I(p.Add(a, v(u(l0))+20))
	if au == 0 {
		goto b
	}
	base.MemoryFill(m, X, i(0), au)
	goto b
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(g) <= u(aB+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto n
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	aE = i(*B(p.Add(a, v(u(g))+1)))
	*I(p.Add(a, v(u(l1))+8)) = g + 3
	aF = *I(p.Add(a, u(l1)))
	aa = 24
	ab = aD | aF<<(uint(aa)%32) | aE<<8 | aC<<16
	*I(p.Add(a, u(l1))) = ab
	s = l + aa
	t = ab
	goto k
l:
	af = ac + w<<1
	x = t
	n = ad
o:
	if u(n) <= 7 {
		goto p
	}
	y = x
	c = n
q:
	z = c + -8
	d = i(u(y) >> (uint(z) % 32))
	ai = af + i(u(d)>>6)&2
	A = i(*T(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if -1 < A {
		goto r
	}
	e = A
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	L = f
	goto m
c:
	e = K
	f = z
	goto a
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = o + 3
	ag = 24
	ah = aH<<8 | (aI | x<<(uint(ag)%32)) | aG<<16
	*I(p.Add(a, u(l1))) = ah
	y = ah
	c = n | ag
	goto q
r:
	aj = ai + A<<1 + i(u(d)>>5)&2
	C = i(*T(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	if !(-1 < C) {
		e = C
		f = c + -2
		goto a
	}
	ak = aj + C<<1 + i(u(d)>>4)&2
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	if !(-1 < D) {
		e = D
		f = c + -3
		goto a
	}
	al = ak + D<<1 + i(u(d)>>3)&2
	E = i(*T(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if !(-1 < E) {
		e = E
		f = c + -4
		goto a
	}
	am = 2
	an = al + E<<1 + i(u(d)>>(uint(am)%32))&am
	F = i(*T(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	if !(-1 < F) {
		e = F
		f = c + -5
		goto a
	}
	ao = 1
	ap = an + F<<(uint(ao)%32) + i(u(d)>>(uint(ao)%32))&2
	G = i(*T(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if !(-1 < G) {
		e = G
		f = c + -6
		goto a
	}
	aq = ap + G<<1 + d&2
	J = i(*T(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))))
	if !(-1 < J) {
		e = J
		f = c + -7
		goto a
	}
	ar = 1
	as = aq + J<<(uint(ar)%32) + d<<(uint(ar)%32)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	if K < 0 {
		goto c
	}
	af = as + K<<1
	x = y
	n = z
	goto o
	goto c
}
func Fn61308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, h, b, q, c, r, j, s, d, t, w, x, k, y i
	var e, l, z, n i
	_ = w
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == o {
		n = f
		goto a
	}
	h = f
	b = g
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = Fn61070(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l1 == 2 {
		goto c
	}
	if c == 0 {
		goto c
	}
	j = b + -16
	s = *I(p.Add(a, u(l0)))
	if u(j) < u(s) {
		goto e
	}
	d = j
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = Fn61070(m, t, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = d + -16
	y = *I(p.Add(a, u(l0)))
	if u(y) <= u(k) {
		d = k
		goto f
	}
e:
	return c
a:
	return n
g:
	n = e
	goto a
b:
	return 0
c:
	if c != 0 {
		goto h
	}
	e = h
i:
	l = b + 16
	z = *I(p.Add(a, v(u(l0))+8))
	if l != z {
		h = e
		b = l
		goto d
	}
	goto g
h:
	e = c
	goto i
}
func Fn61313(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, o, h, c, d, j, q, r, s, t, l, b, n, w, x i
	var y, z, e i
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18527744, 4)))
	if g == f {
		e = f
		goto a
	}
	o = m.G1
	h = o + 496
	c = g
	d = 0
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l0 != 0 {
		b = d
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = Fn61303(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		goto f
	}
	l = d
g:
	b = l
e:
	if j != 0 {
		c = j
		d = b
		goto d
	}
	n = 0
	if l0 == n {
		goto c
	}
	w = 0
	x = *I(p.Add(a, k[66]))
	if x == w {
		goto c
	}
	y = Fn61137(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return y
a:
	return e
b:
	return 0
f:
	l = t
	goto g
c:
	if b == 0 {
		e = n
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = b
	e = b
	goto a
}
func Fn61387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, e, d, g, h, x, k, y, l, c, n, z, o i
	var q, A i
	var r, B j
	var C f
	_ = z
	s = m.G0
	b = s - 16
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = r
	C = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = C
	t = *I(p.Add(a, v(u(l1))+4))
	Fn61388(m, l0, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+8))
	if e == 0 {
		goto b
	}
	d = e
c:
	g = 8
	h = d + g
	Fn61389(m, b+g, l0, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto c
	}
b:
	m.G0 = b + 16
	return l0
a:
	y = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto d
	}
	c = l
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = Fn61377(m, c+12)
	a = m.M
	Fn9018(m, c, 32)
	a = m.M
	if n != 0 {
		c = n
		goto e
	}
d:
	o = *I(p.Add(a, u(l0)))
	q = 0
	*I(p.Add(a, u(l0))) = q
	if o == q {
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, o, A<<2)
	a = m.M
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	return 0
}
func Fn61393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, w, e, d, g, h, x, k, y, l, b, n, z, A i
	var B, o, q, C i
	var r, D j
	var E f
	s = m.G0
	c = s - 16
	m.G0 = c
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = r
	E = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = E
	t = *I(p.Add(a, v(u(l1))+4))
	Fn61394(m, l0, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+8))
	if e == 0 {
		goto b
	}
	d = e
c:
	g = 8
	h = d + g
	Fn61376(m, c+g, l0, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto c
	}
b:
	m.G0 = c + 16
	return l0
a:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto d
	}
	b = l
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, v(u(b))+8))
	B = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, A, B&2147483647)
	a = m.M
f:
	Fn9018(m, b, 24)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
d:
	o = *I(p.Add(a, u(l0)))
	q = 0
	*I(p.Add(a, u(l0))) = q
	if o == q {
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, o, C<<2)
	a = m.M
g:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn61607(m *base.Module, l0 int32) {
	a := m.M
	var A, C, e, D, n, E, F, g, o, G, b, d, c, H, J, K i
	var L, N, O, P, Q, R, q, S, T, V, W, f, h, j, r, X i
	var s, t, w, Y, x, Z, l, y, aa, ab, z, ac, ad, ae i
	_, _, _, _, _ = C, F, Q, ac, ad
	A = base.AtomicLoad32_8u(m, l0, i(4))
	if A != 1 {
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(660), 4)))))
	e = l0 + 664
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if D&15 != 0 {
		goto c
	}
	n = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if E == n {
		goto d
	}
c:
	F = Fn9547(m, e, 0)
	a = m.M
d:
	g = 0
e:
	o = l0 + 148 + g
	G = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if b == G {
		goto f
	}
	d = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	J = *I(p.Add(a, k[67]))
	K = *I(p.Add(a, k[68]))
	L = *I(p.Add(a, k[69]))
	N = *I(p.Add(a, k[70]))
	O = *I(p.Add(a, k[71]))
	P = *I(p.Add(a, k[72]))
	Q = 68
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	Fn61770(m, 18648192, c, 896, R)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4))), u(d))
	q = 32
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	Fn61770(m, 18648448, P*c, q, S)
	a = m.M
	*I(p.Add(a, v(u(b))+80)) = d
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	Fn61770(m, 18648704, O*c, q, T)
	a = m.M
	*I(p.Add(a, v(u(b))+84)) = d
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	Fn61770(m, 18648960, N*c, 216, V)
	a = m.M
	*I(p.Add(a, v(u(b))+88)) = d
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn61770(m, 18649216, L*c, 88, W)
	a = m.M
	*I(p.Add(a, v(u(b))+92)) = d
	if J != 0 {
		goto g
	}
	f = d
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if h == 0 {
		l = h
		goto a
	}
	if f == 0 {
		l = h
		goto a
	}
	j = 0
	r = f
i:
	X = *I(p.Add(a, v(u(b))+96))
	s = X + j
	t = s + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn61770(m, 18649472, Y, 32, w)
	a = m.M
	*I(p.Add(a, u(t))) = 0
j:
	x = r + -1
	if x != 0 {
		j = j + 8
		r = x
		goto i
	}
	Z = *I(p.Add(a, v(u(b))+96))
	l = Z
a:
	Fn61770(m, 18649472, f, 8, l)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(b))+96)) = y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	Fn61770(m, 18649728, H*c, 36, aa)
	a = m.M
	*I(p.Add(a, v(u(b))+100)) = y
	Fn9018(m, b, 104)
	a = m.M
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(ab))
f:
	z = g + 4
	if z != 512 {
		g = z
		goto e
	}
	ac = Fn9550(m, e)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = 0
	base.AtomicStore32_8(m, l0, i(4), ae)
b:
	return
g:
	f = K * c
	goto h
}
func Fn61628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*896
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 896
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 128 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn61774(m *base.Module, l0 int32) {
	a := m.M
	var A, C, e, D, n, E, F, g, o, G, b, d, c, H, J, K i
	var L, N, O, P, Q, R, q, S, T, V, W, f, h, j, r, X i
	var s, t, w, Y, x, Z, l, y, aa, ab, z, ac, ad, ae i
	_, _, _, _, _ = C, F, Q, ac, ad
	A = base.AtomicLoad32_8u(m, l0, i(4))
	if A != 1 {
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(660), 4)))))
	e = l0 + 664
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if D&15 != 0 {
		goto c
	}
	n = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if E == n {
		goto d
	}
c:
	F = Fn9547(m, e, 0)
	a = m.M
d:
	g = 0
e:
	o = l0 + 148 + g
	G = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if b == G {
		goto f
	}
	d = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	J = *I(p.Add(a, k[67]))
	K = *I(p.Add(a, k[68]))
	L = *I(p.Add(a, k[69]))
	N = *I(p.Add(a, k[70]))
	O = *I(p.Add(a, k[71]))
	P = *I(p.Add(a, k[72]))
	Q = 68
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	Fn61770(m, 18651008, c, 768, R)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4))), u(d))
	q = 32
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	Fn61770(m, 18651264, P*c, q, S)
	a = m.M
	*I(p.Add(a, v(u(b))+80)) = d
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	Fn61770(m, 18651520, O*c, q, T)
	a = m.M
	*I(p.Add(a, v(u(b))+84)) = d
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	Fn61770(m, 18651776, N*c, 216, V)
	a = m.M
	*I(p.Add(a, v(u(b))+88)) = d
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn61770(m, 18652032, L*c, 88, W)
	a = m.M
	*I(p.Add(a, v(u(b))+92)) = d
	if J != 0 {
		goto g
	}
	f = d
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if h == 0 {
		l = h
		goto a
	}
	if f == 0 {
		l = h
		goto a
	}
	j = 0
	r = f
i:
	X = *I(p.Add(a, v(u(b))+96))
	s = X + j
	t = s + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn61770(m, 18652288, Y, 32, w)
	a = m.M
	*I(p.Add(a, u(t))) = 0
j:
	x = r + -1
	if x != 0 {
		j = j + 8
		r = x
		goto i
	}
	Z = *I(p.Add(a, v(u(b))+96))
	l = Z
a:
	Fn61770(m, 18652288, f, 8, l)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(b))+96)) = y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	Fn61770(m, 18652544, H*c, 36, aa)
	a = m.M
	*I(p.Add(a, v(u(b))+100)) = y
	Fn9018(m, b, 104)
	a = m.M
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(ab))
f:
	z = g + 4
	if z != 512 {
		g = z
		goto e
	}
	ac = Fn9550(m, e)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = 0
	base.AtomicStore32_8(m, l0, i(4), ae)
b:
	return
g:
	f = K * c
	goto h
}
func Fn61789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*768
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 768
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 128 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn61803(m *base.Module, l0 int32) {
	a := m.M
	var h, j, b, k, e, l, n, c, f, o, d, q, g, r, s, t i
	_, _, _ = n, r, s
	h = base.AtomicLoad32_8u(m, l0, i(4))
	if h != 1 {
		goto a
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1172), 4)))))
	b = l0 + 1176
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if k&15 != 0 {
		goto b
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto c
	}
b:
	n = Fn9547(m, b, 0)
	a = m.M
c:
	c = 0
d:
	f = l0 + 148 + c
	o = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if d == o {
		goto e
	}
	Fn61640(m, j, d)
	a = m.M
	Fn9018(m, d, 144)
	a = m.M
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(q))
e:
	g = c + 4
	if g != 1024 {
		c = g
		goto d
	}
	r = Fn9550(m, b)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = 0
	base.AtomicStore32_8(m, l0, i(4), t)
a:
	return
}
func Fn61919(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, k, c, f, g, l, n, o, h, q, j, d i
	e = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, l0, i(416), 4)))))
	if e != 0 {
		d = e
		goto a
	}
	a = Fn61920(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if a != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 328, 4))) = l0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(b, base.AtomicEA(m, l0, i(416), 4))), base.Ui32(i(0)), base.Ui32(a)))
	if c != 0 {
		goto d
	}
	return a
b:
	return 0
d:
	f = 0
	*I(p.Add(b, v(u(a))+328)) = f
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 332, 4)))
	l = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(0), 4)))))
	n = l & -4
	atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(0), 4))), u(n))
	o = base.AtomicLoad32_8u(m, g, f)
	if o != 1 {
		goto e
	}
	h = 0
	base.AtomicStore32_8(m, g, h, h)
e:
	q = base.AtomicLoad32_8u(m, i(0), i(18592613))
	if q != 1 {
		d = c
		goto a
	}
	j = 0
	base.AtomicStore32_8(m, j, i(18592613), j)
	d = c
	goto a
}
func Fn62052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, j, k, d, l, n, o, q, f, r, g, s, t, w i
	var x, y, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto b
	}
	b = l3 + 4
	c = e
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+i(u(d)>>3))), 0, 1))))
	if i(u(l)>>(uint(d&7)%32))&1 == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	f = m.T0[q].(func(*base.Module, i, i, i) i)(m, n, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		h = f
		goto e
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		b = b + 4
		c = g
		goto c
	}
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	t = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
e:
	return h
a:
	return 0
}
func Fn62135(m *base.Module) {
	var e u
	a := m.M
	var f, d, l, g, n, o, h, c, q, r, j, k i
	_ = l
	f = 0
	for {
		e++
		if e&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
		if d == 0 {
		} else {
			l = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			h = n + o*576
			if u(h) <= u(g) {
			} else {
				c = g
				for {
					e++
					if e&8191 == 0 {
						base.SpinRelax()
					}
					q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
					if q&3 != 2 {
					} else {
						r = 0
						*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(r)
						base.MemoryFill(m, c+40, i(0), i(392))
					}
					j = c + 576
					if u(j) < u(h) {
						c = j
						continue
					}
					break
					break
				}
			}
		}
		k = f + 1
		if k != 128 {
			f = k
			continue
		}
		break
		break
	}
	return
}
func Fn62136(m *base.Module) {
	var e u
	a := m.M
	var f, d, l, g, n, o, h, c, q, r, j, k i
	_ = l
	f = 0
	for {
		e++
		if e&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18542488), 4)))))
		if d == 0 {
		} else {
			l = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			h = n + o*768
			if u(h) <= u(g) {
			} else {
				c = g
				for {
					e++
					if e&8191 == 0 {
						base.SpinRelax()
					}
					q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
					if q&3 != 2 {
					} else {
						r = 0
						*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(r)
						base.MemoryFill(m, c+40, i(0), i(392))
					}
					j = c + 768
					if u(j) < u(h) {
						c = j
						continue
					}
					break
					break
				}
			}
		}
		k = f + 1
		if k != 128 {
			f = k
			continue
		}
		break
		break
	}
	return
}
func Fn62147(m *base.Module, l0 int32) {
	a := m.M
	var A, C, e, D, n, E, F, g, o, G, b, d, c, H, J, K i
	var L, N, O, P, Q, R, q, S, T, V, W, f, h, j, r, X i
	var s, t, w, Y, x, Z, l, y, aa, ab, z, ac, ad, ae i
	_, _, _, _, _ = C, F, Q, ac, ad
	A = base.AtomicLoad32_8u(m, l0, i(4))
	if A != 1 {
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(660), 4)))))
	e = l0 + 664
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if D&15 != 0 {
		goto c
	}
	n = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if E == n {
		goto d
	}
c:
	F = Fn9547(m, e, 0)
	a = m.M
d:
	g = 0
e:
	o = l0 + 148 + g
	G = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if b == G {
		goto f
	}
	d = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	J = *I(p.Add(a, k[67]))
	K = *I(p.Add(a, k[68]))
	L = *I(p.Add(a, k[69]))
	N = *I(p.Add(a, k[70]))
	O = *I(p.Add(a, k[71]))
	P = *I(p.Add(a, k[72]))
	Q = 68
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	Fn61770(m, 18657152, c, 576, R)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4))), u(d))
	q = 32
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	Fn61770(m, 18657408, P*c, q, S)
	a = m.M
	*I(p.Add(a, v(u(b))+80)) = d
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	Fn61770(m, 18657664, O*c, q, T)
	a = m.M
	*I(p.Add(a, v(u(b))+84)) = d
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	Fn61770(m, 18657920, N*c, 216, V)
	a = m.M
	*I(p.Add(a, v(u(b))+88)) = d
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn61770(m, 18658176, L*c, 88, W)
	a = m.M
	*I(p.Add(a, v(u(b))+92)) = d
	if J != 0 {
		goto g
	}
	f = d
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if h == 0 {
		l = h
		goto a
	}
	if f == 0 {
		l = h
		goto a
	}
	j = 0
	r = f
i:
	X = *I(p.Add(a, v(u(b))+96))
	s = X + j
	t = s + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn61770(m, 18658432, Y, 32, w)
	a = m.M
	*I(p.Add(a, u(t))) = 0
j:
	x = r + -1
	if x != 0 {
		j = j + 8
		r = x
		goto i
	}
	Z = *I(p.Add(a, v(u(b))+96))
	l = Z
a:
	Fn61770(m, 18658432, f, 8, l)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(b))+96)) = y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	Fn61770(m, 18658688, H*c, 36, aa)
	a = m.M
	*I(p.Add(a, v(u(b))+100)) = y
	Fn9018(m, b, 104)
	a = m.M
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(ab))
f:
	z = g + 4
	if z != 512 {
		g = z
		goto e
	}
	ac = Fn9550(m, e)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = 0
	base.AtomicStore32_8(m, l0, i(4), ae)
b:
	return
g:
	f = K * c
	goto h
}
func Fn62159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*576
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 576
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 128 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn62249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*9216
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 9216
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 1024 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn62415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, o, d, e, q, f, k i
	var l, n j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*J(p.Add(a, v(u(l0))+8)) = 0
	*B(p.Add(a, v(u(l0))+4)) = b(c)
	*I(p.Add(a, u(l0))) = c
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = g
	h = base.B2i32(base.I32_wrap_i64(l) != c)
	o = *I(p.Add(a, v(u(l0))+24))
	if o != 0 {
		d = h | 2
	} else {
		d = h
	}
	if base.I32_wrap_i64(n) != 0 {
		e = d | 4
	} else {
		e = d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if q != 0 {
		f = e | 8
	} else {
		f = e
	}
	if g != 0 {
		k = f | 16
	} else {
		k = f
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(k))
	return l0
}
func Fn62663(m *base.Module) int32 {
	var o u
	a := m.M
	var P, Q, q, d, R, w, S, T, x, e, V, b, W, X, y, r i
	var z, Y, f, A, Z, C, D, s, g, aa, E, ab, ac, F, c, ad i
	var ae, G, H, K, af, ag, ah, ai, L, t, N, aj, ak, h, O, al i
	var l, n j
	_, _, _ = R, aa, aj
	Fn61713(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Fn61716(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	q = 0
g:
	o++
	if o&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q<<2, i(18541796), 4)))))
	if d == 0 {
		goto d
	}
	R = 68
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	x = S + T*576
	if u(x) <= u(w) {
		goto d
	}
	e = w
h:
	o++
	if o&4095 == 0 {
		base.SpinRelax()
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if V&3 != 2 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if b == 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if W == 0 {
		goto a
	}
	X = *I(p.Add(a, u(b)))
	if X == 0 {
		goto a
	}
	y = 0
	r = y
	z = y
i:
	Y = *I(p.Add(a, v(u(b))+4))
	f = Y + r
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = l
	A = z + 1
	Z = *I(p.Add(a, u(b)))
	if u(A) < u(Z) {
		r = r + 32
		z = A
		goto i
	}
a:
	C = e + 576
	if u(C) < u(x) {
		e = C
		goto h
	}
d:
	D = q + 1
	if D != 128 {
		q = D
		goto g
	}
	s = 0
j:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s<<2, i(18542488), 4)))))
	if g == 0 {
		goto e
	}
	aa = 68
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	F = ab + ac*768
	if u(F) <= u(E) {
		goto e
	}
	c = E
k:
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if ad&3 != 2 {
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	if ae != 1 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if G == 0 {
		goto b
	}
	Fn61871(m, G, 18699968)
	a = m.M
b:
	H = c + 768
	if u(H) < u(F) {
		c = H
		goto k
	}
e:
	K = s + 1
	if K != 128 {
		s = K
		goto j
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18699972, 4)))
	if ag == af {
		goto f
	}
	ah = 0
	ai = *I(p.Add(a, k[73]))
	if ai == ah {
		goto f
	}
	L = 0
	t = L
	N = L
l:
	aj = 0
	ak = *I(p.Add(a, k[74]))
	h = ak + t
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = n
	O = N + 1
	al = *I(p.Add(a, k[73]))
	if u(O) < u(al) {
		t = t + 32
		N = O
		goto l
	}
f:
	return 0
c:
	return 0
}
func Fn62814(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, h, y, c, z, n, b, A, o, e, g, q, r, C, s i
	var E, F, t, G, w j
	var x d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7276, 4)))
	*I(p.Add(a, v(u(l0))+v(k[75]))) = f
	if 449 < u(f) {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7280, 4)))
	h = l + 36
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	c = f
d:
	if y == 0 {
		g = f
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if z != 1 {
		goto f
	}
	b = 1
c:
	A = *I(p.Add(a, v(u(h))+8))
	switch A {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	default:
		o = 0
	}
l:
	e = o
a:
	if e == 0 {
		goto m
	}
	g = c
e:
	q = g << 3
	E = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 18691464, 8)))
	*J(p.Add(a, v(u(l0))+v(k[76]))) = E
	*I(p.Add(a, v(u(l0))+v(k[77]))) = g
	F = *J(p.Add(a, base.MemoryEA(m, v(u(q+i(k[78]))), 0, 8)))
	*J(p.Add(a, v(u(l0))+v(k[79]))) = F
	r = l0 + g<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 8)))
	*J(p.Add(a, v(u(l0))+v(k[80]))) = t
	G = *J(p.Add(a, v(u(r))+24))
	*J(p.Add(a, v(u(l0))+v(k[81]))) = G
	w = *J(p.Add(a, v(u(l0))+v(k[82])))
	if base.B2i32(w == 0) == 0 {
		goto n
	}
	x = d(0)
o:
	*D(p.Add(a, v(u(l0))+v(k[83]))) = x
	C = *I(p.Add(a, v(u(l0))+v(k[75])))
	*I(p.Add(a, v(u(l0))+v(k[84]))) = C + 1
	return 0
b:
	return 137
m:
	s = c + 1
	*I(p.Add(a, v(u(l0))+v(k[75]))) = s
	if u(c) < 449 {
		c = s
		goto d
	}
	goto b
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if u(c) < u(n) {
		b = -1
		goto c
	}
	b = base.B2i32(u(n) < u(c))
	goto c
j:
	o = base.B2i32(0 < b)
	goto l
k:
	e = i(u(b) >> 31)
	goto a
i:
	e = base.B2i32(b < 1)
	goto a
h:
	e = base.B2i32(-1 < b)
	goto a
g:
	e = base.B2i32(b == 0)
	goto a
n:
	x = base.F64_div(base.F64_convert_i64_u(t), base.F64_convert_i64_u(w))
	goto o
}
func Fn63088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, f, k, c, g, d, h, l, n, e, o, q, r, s, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if f == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, f)
b:
	c = 134
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	h = g & 255
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(h) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = n + h*3904
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 3400, 4)))
	if q == 0 {
		b = c
		goto a
	}
	r = Fn63082(m, l0, e+3352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	b = r
a:
	return b
c:
	return 0
}
func Fn63393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, y, z, A, n, C, o, q, f, D, E, r, F, s, t i
	var g, d, G, w, h, j, x, H, J, c, k, b i
	e = l1 + 24
	l = 128
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if y != 0 {
		goto d
	}
	g = l
	d = e
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4)))
	w = l0 + 13
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	j = i(*B(p.Add(a, v(u(l0))+12)))
	x = *I(p.Add(a, v(u(l0))+8))
	if x != 0 {
		goto e
	}
	if j != 0 {
		k = 0 & j
		goto b
	}
	if h == G {
		goto f
	}
	b = 0
a:
	return b
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	A = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	if n != 0 {
		goto g
	}
	o = 0
h:
	q = *I(p.Add(a, v(u(l1))+156))
	if u(o+-1) < u(z) {
		goto i
	}
	f = e
j:
	if q == 0 {
		g = l
		d = f
		goto c
	}
	D = *I(p.Add(a, v(u(l1))+164))
	E = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if r != 0 {
		goto k
	}
	s = 0
l:
	if u(s+-1) < u(D) {
		goto m
	}
	t = 128
n:
	g = t
	d = f
	goto c
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1968, 4)))
	o = C
	goto h
i:
	f = q
	goto j
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1968, 4)))
	s = F
	goto l
m:
	t = 136
	goto n
b:
	b = k
	goto a
e:
	if j == 0 {
		goto o
	}
	c = 1
p:
	switch x + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
		k = 0
		goto b
	}
f:
	H = Fn9479(m, d, w, h)
	a = m.M
	b = base.B2i32(H == 0)
	goto a
o:
	J = Fn9479(m, d, w, h)
	a = m.M
	c = J
	goto p
s:
	k = base.B2i32(0 < c)
	goto b
t:
	b = i(u(c) >> 31)
	goto a
r:
	b = base.B2i32(c < 1)
	goto a
q:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, y, z, A, n, C, o, q, f, D, E, r, F, s, t i
	var g, d, G, w, h, j, x, H, J, c, k, b i
	e = l1 + 24
	l = 128
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if y != 0 {
		goto d
	}
	g = l
	d = e
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4)))
	w = l0 + 13
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	j = i(*B(p.Add(a, v(u(l0))+12)))
	x = *I(p.Add(a, v(u(l0))+8))
	if x != 0 {
		goto e
	}
	if j != 0 {
		k = 0 & j
		goto b
	}
	if h == G {
		goto f
	}
	b = 0
a:
	return b
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	A = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	if n != 0 {
		goto g
	}
	o = 0
h:
	q = *I(p.Add(a, v(u(l1))+156))
	if u(o+-1) < u(z) {
		goto i
	}
	f = e
j:
	if q == 0 {
		g = l
		d = f
		goto c
	}
	D = *I(p.Add(a, v(u(l1))+164))
	E = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if r != 0 {
		goto k
	}
	s = 0
l:
	if u(s+-1) < u(D) {
		goto m
	}
	t = 128
n:
	g = t
	d = f
	goto c
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1968, 4)))
	o = C
	goto h
i:
	f = q
	goto j
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1968, 4)))
	s = F
	goto l
m:
	t = 136
	goto n
b:
	b = k
	goto a
e:
	if j == 0 {
		goto o
	}
	c = 1
p:
	switch x + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
		k = 0
		goto b
	}
f:
	H = Fn9479(m, d, w, h)
	a = m.M
	b = base.B2i32(H == 0)
	goto a
o:
	J = Fn9479(m, d, w, h)
	a = m.M
	c = J
	goto p
s:
	k = base.B2i32(0 < c)
	goto b
t:
	b = i(u(c) >> 31)
	goto a
r:
	b = base.B2i32(c < 1)
	goto a
q:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, j, e, k, l, t, n, f, g, o, w, x, d, h i
	var c, q i
	r = m.G0
	b = r - 224
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto c
	}
	j = l1 + 1516
	e = Fn9478(m, j)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = e
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, b+12, j, e)
d:
	k = 0
	l = b + 12
	t = *I(p.Add(a, v(u(b))+204))
	n = l0 + 49
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	g = i(*B(p.Add(a, v(u(l0))+48)))
	o = *I(p.Add(a, v(u(l0))+44))
	if o != 0 {
		goto e
	}
	if g != 0 {
		h = k & g
		goto b
	}
	if f == t {
		goto f
	}
	c = 0
a:
	if c == 0 {
		q = k
		goto g
	}
c:
	q = 1
g:
	m.G0 = b + 224
	return q
b:
	c = h
	goto a
e:
	if g == 0 {
		goto h
	}
	d = 1
i:
	switch o + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		h = 0
		goto b
	}
f:
	w = Fn9479(m, l, n, f)
	a = m.M
	c = base.B2i32(w == 0)
	goto a
h:
	x = Fn9479(m, l, n, f)
	a = m.M
	d = x
	goto i
l:
	h = base.B2i32(0 < d)
	goto b
m:
	c = i(u(d) >> 31)
	goto a
k:
	c = base.B2i32(d < 1)
	goto a
j:
	c = base.B2i32(-1 < d)
	goto a
}
func Fn64503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k i
	var l j
	_ = g
	c = Fn64500(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = 0
	*I(p.Add(a, u(c))) = 11578368
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4))) = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = d
	if d == 0 {
	} else {
		g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 4))) = 0
	*I(p.Add(a, v(u(c))+400)) = c + 404
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(c))+416)) = l
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	k = (h ^ -1) & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 1))) = b(k)
	*I(p.Add(a, v(u(c))+428)) = c
	return c
}
func Fn64726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, c i
	var q j
	_ = g
	d = m.G0
	if l0 == 0 {
		c = 1
		goto b
	}
	b = Fn52206(m, 20, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = o
	c = 0
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	if f != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	g = Fn9042(m, i(q))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn52473(m, 376549)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 1
	goto b
d:
	return 0
}
func Fn64912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, f, x, y, g, b, z, h, c, j i
	var d, A, B, e i
	_ = B
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988128, 4)))
	q = Fn64897(m, o, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto b
	}
	s = Fn9559(m, 23988144, 0)
	a = m.M
	t = *I(p.Add(a, k[85]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	f = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	B = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn65060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, e, f, k, l, n, o, q, r, s, g, t, c i
	var w j
	_ = q
	b = 0
	d = m.G0
	if l1 == b {
		c = b
		goto b
	}
	if l0 != 0 {
		f = l0
		goto c
	}
	h = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	if e == 0 {
		c = b
		goto b
	}
	f = e
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = Fn24182(m, f, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	g = l
e:
	c = g
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if o != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	q = Fn9042(m, i(w))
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
	g = 0
	goto e
f:
	return 0
}
func Fn65082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, h, l, d, f, n, o, q, r, s, t, w, x, y, g i
	var b i
	var z j
	_, _ = q, t
	c = 0
	e = m.G0
	if l1 == c {
		b = c
		goto a
	}
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18366144, 4)))
	if l == h {
		b = c
		goto a
	}
	d = l0
	f = l1
c:
	n = *I(p.Add(a, k[86]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = Fn28588(m, n, o, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	g = f + -1
	if g != 0 {
		d = d + 4
		f = g
		goto c
	}
	b = 0
a:
	return b
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	if s != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = e
	t = Fn9042(m, i(z))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = 1
	goto a
e:
	return 0
}
func Fn65092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, b, c, j, k, e, f, g, l, n, o i
	h = m.G0
	d = l0 + 1340
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l1) < u(c) {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if u(j+c) <= u(l1) {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+36))
	e = 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+(l1-c)<<(uint(e)%32))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	l = Fn65093(m, f+24, base.B2i32(g&-3 == 0), base.B2i32(u(g+-1) < u(e)), l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	return l
a:
	d = b + 12
	goto b
c:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn65357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, b, l, n, f, o, c, g, h, j, q, d i
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	f = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f < 1 {
		d = e
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if 65535 < u(c) {
			d = e
		} else {
			g = i(u(c)>>5) & 134217720
			h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16054996, 4)))
			if h != 0 {
				j = h + c&255
			} else {
				j = g + 16054992
			}
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			d = q
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	m.G0 = b + 16
	return f
}
func Fn65726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q i
	var b, r j
	_ = h
	c = m.G0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = 14721240
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	d = Fn9646(m, l0+20, 9359917)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, o, q&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn66485(m *base.Module, l0 int32) {
	b := m.M
	var a, e, f, c, g, h, k, l, n, d, r j
	var s, o, q i
	a = Fn66486(m)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		return
	}
	if a < 0 {
		c = 0
		g = c - a
		h = 1000000000
		k = base.I64_div_u_s(g, h)
		l = g - k*h
		n = c - l
		if l == c {
			o = 0
		} else {
			o = base.I32_wrap_i64(n)<<2 + -294967296
		}
		d = n>>61 - k
		q = o
	} else {
		e = 1000000000
		f = base.I64_div_u_s(a, e)
		d = f
		q = base.I32_wrap_i64(a-f*e) << 2
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	*U(p.Add(b, u(l0))) = u(d)
	r = j(v(d) >> 32)
	*U(p.Add(b, v(u(l0))+4)) = u(r)
	return
}
func Fn66507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, j, a, c, e, k, f, g, l, h, n, o i
	d = 0
a:
	j = 0
	a = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, l0, i(0), 4)))))
	if l1 == j {
		goto b
	}
	c = l2
	e = l1
c:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if a == k {
		goto d
	}
	f = e + -1
	if f != 0 {
		c = c + 12
		e = f
		goto c
	}
b:
	g = d + 1
	Fn66505(m, l0, a, g, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	d = g
	goto a
f:
	return a
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if h == a {
		goto g
	}
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(b, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(a), base.Ui32(h)))
	if n != a {
		goto a
	}
g:
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	if o != 1 {
		goto a
	}
	goto f
e:
	return 0
}
func Fn66536(m *base.Module, l0 int32) {
	a := m.M
	var b, l, e, c, n, f, d, o, g, q, j i
	b = 148
	for {
		l = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 2))) = h(l)
		e = b + 4
		if e != 1292 {
			b = e
			continue
		}
		break
		break
	}
	c = 0
	for {
		n = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l0+2440+c)), 0, 2))) = h(n)
		f = c + 4
		if f != 120 {
			c = f
			continue
		}
		break
		break
	}
	d = 0
	for {
		o = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l0+2684+d)), 0, 2))) = h(o)
		g = d + 4
		if g != 76 {
			d = g
			continue
		}
		break
		break
	}
	q = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1172, 2))) = h(q)
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5808, 4))) = j
	*J(p.Add(a, v(u(l0))+v(k[87]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[88]))) = j
	return
}
