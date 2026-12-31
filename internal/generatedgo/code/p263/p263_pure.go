package p263

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p262"
	"sync/atomic"
	p "unsafe"
)

func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, q, k, f, r, s, t, g, w, h, x, y, z, l i
	var e, c, j, A, C, D, d, E, F, G, H, J, K, L, N, O i
	var P, Q, R i
	_, _ = y, K
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = Fn4777(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
h:
	if b != 0 {
		goto i
	}
	k = -1
j:
	if k < 1 {
		goto e
	}
	f = 0
	if b == f {
		g = f
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if r <= f {
		g = 0
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+0)), 0, 4)))
	g = t
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if w != 772 {
		goto e
	}
	h = 0
	if b == h {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x <= h {
		goto g
	}
	y = Fn4787(m, b, h)
	a = m.M
g:
	goto h
d:
	return 0
a:
	return 0
e:
	if l3 != 0 {
		goto k
	}
	l = -1
l:
	e = l
b:
	if e < 1 {
		goto m
	}
	c = e + -1
	j = 0
	if l3 == j {
		d = j
		goto c
	}
	if c < 0 {
		d = j
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if A <= c {
		d = 0
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c<<2)), 0, 4)))
	d = D
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if E&F != 0 {
		e = c
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 1))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H<<3)), 9361952, 4)))
	if G&J != 0 {
		e = c
		goto b
	}
	K = Fn4793(m, b, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c
	goto b
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = q
	goto j
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = z
	goto l
m:
	N = Fn237(m, l2, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
	Fn4778(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
n:
	Q = *I(p.Add(a, u(l1)))
	Fn4778(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = b
	return 1
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, q, r, c, s, d, t, w, x, y, z i
	var e, A, B, g i
	var h, C, D j
	_, _ = n, A
	k = m.G0
	b = k - 80
	m.G0 = b
	f = Fn589(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto c
	}
	n = Fn2576(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn4140(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn2718(m, l0, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	d = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 28
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 24531
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = t
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = C
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = D
	w = Fn2741(m, c, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = c
		goto b
	}
	y = *I(p.Add(a, v(u(b))+28))
	if y == 0 {
		e = c
		goto b
	}
	Fn2711(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	e = 0
b:
	A = Fn2578(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = e
c:
	m.G0 = b + 80
	return g
a:
	return 0
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, C, D, E, F, G, H, J, K, j, e, h, L, N, O, k i
	var d, f, P, Q, R, l, n, o, q, r, s, g, S, T, U, t i
	var w, x, y, z, A, V, W, X, b i
	c = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 736, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if C&D != 0 {
		b = c
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 740, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if E&F != 0 {
		b = c
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 748, 4)))
	if G == 0 {
		b = c
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 116, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 40, 4)))
	j = l1 + K&8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	h = *I(p.Add(a, v(u(j))+32))
	L = i(*B(p.Add(a, v(u(l0))+221)))
	if L&64 == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(l1))+12))
	if 2 < u(N+-50336513) {
		b = c
		goto a
	}
e:
	if l3 == 0 {
		d = h
		goto b
	}
	if h != 769 {
		d = h
		goto b
	}
	O = i(*B(p.Add(a, v(u(l1))+16)))
	if O&132 != 0 {
		goto f
	}
	k = 769
g:
	d = k
b:
	f = *I(p.Add(a, v(u(l0))+748))
	if d == f {
		r = 0
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 1))))
	if R&8 != 0 {
		goto h
	}
	if d < f {
		goto i
	}
	l = 1
j:
	s = l
k:
	if 0 < s {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+744))
	if e == g {
		z = 0
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 116, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 1))))
	if U&8 != 0 {
		goto l
	}
	if e < g {
		goto m
	}
	t = 1
n:
	A = t
o:
	if A < 0 {
		b = c
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	W = Fn218(m, l0, l2, V, 0, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	b = base.B2i32(W == 0)
a:
	return b
f:
	k = 768
	goto g
c:
	s = r
	goto k
h:
	if d == 256 {
		goto q
	}
	n = d
r:
	if f == 256 {
		goto s
	}
	o = f
t:
	if o < n {
		goto u
	}
	q = 1
v:
	r = q
	goto c
i:
	l = -1
	goto j
q:
	n = 65280
	goto r
s:
	o = 65280
	goto t
u:
	q = -1
	goto v
d:
	A = z
	goto o
l:
	if e == 256 {
		goto w
	}
	w = e
x:
	if g == 256 {
		goto y
	}
	x = g
z:
	if x < w {
		goto A
	}
	y = 1
B:
	z = y
	goto d
m:
	t = -1
	goto n
w:
	w = 65280
	goto x
y:
	x = 65280
	goto z
A:
	y = -1
	goto B
p:
	return 0
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, q, r, s, t, f, w, d, x, y, z i
	var A, B, C, b, D, E, e, F, g i
	var G j
	if l2 != 8192 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if h != 0 {
		goto f
	}
	return 2
c:
	return 1
d:
	return g
b:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 523925, b, 537210)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = e
	goto d
e:
	f = 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2204, 4)))
	if w != f {
		g = f
		goto d
	}
	d = 2269
	x = Fn3788(m, l1, 42, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	z = Fn3774(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = d
		goto b
	}
	B = Fn3775(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	b = d
	goto b
f:
	c = 2256
	k = Fn3788(m, l1, 42, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	n = Fn3774(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto b
	}
	G = j(*U(p.Add(a, v(u(l0))+3708)))
	q = Fn3788(m, l1, G, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	s = Fn3775(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = c
		goto b
	}
	goto c
a:
	return 0
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch b + -22 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 9, 12:
		goto c
	case 8:
		goto d
	case 10:
		goto e
	case 11:
		goto f
	case 13:
		goto g
	case 14:
		goto h
	default:
	}
	if b == 48 {
		goto i
	}
	if b == 53 {
		goto j
	}
c:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523954, 1287, 425908)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
i:
	z = Fn943(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
h:
	x = Fn946(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
g:
	t = Fn945(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
f:
	r = Fn938(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
e:
	o = Fn997(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
d:
	l = Fn996(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
j:
	j = Fn995(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	g = Fn994(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, k, l, e, n, d, o, q, f, r, g, b, s, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l5 != 0 {
		goto b
	}
	if c == -1 {
		goto b
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 525462, 475, 239183)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 179, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4)))
	if d != 20 {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 525462, 480, 239183)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 174, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, v(u(l0))+420)) = d + 1
	g = 20
	b = l0 + d*g + g
	if c == -1 {
		h = l1
		j = l2
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, u(l0))) = -1
	h = c
	j = s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	*I(p.Add(a, v(u(b))+8)) = l3
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(b))) = h
	return 1
}
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, d, k, b, l, n, c, e, o, q, r, s, t, w i
	var x, y, z, f, A, B, C i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if g != 0 {
		d = 1
		goto f
	}
	h = Fn1718(m, l0)
	a = m.M
	j = Fn1708(m)
	a = m.M
	d = base.B2i32(h != j)
f:
	if d != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	b = Fn1722(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = n
	c = l1 & 4
	if c == 0 {
		goto g
	}
	e = 8
	o = Fn3424(m, b+e, l0+e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
g:
	r = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = r
	if l1&2 == 0 {
		goto h
	}
	if c == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+68))
	t = Fn1657(m, b+68, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	if l1&1 != 0 {
		goto d
	}
e:
	f = 88
	A = Fn3574(m, 6, b+f, l0+f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn1721(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
d:
	x = *I(p.Add(a, v(u(l0))+72))
	y = Fn1657(m, b+72, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	goto e
h:
	if l1&1 == 0 {
		goto e
	}
	if c == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, l, n, c, o, q, r, d, e, f, b, s, t, g, w i
	var x, y, z, A, h, B, C, D, E, F i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	if k != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531602, 915, 144785)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q != r {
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531602, 919, 144785)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 101, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
d:
	x = Fn2069(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531602, 923, 144785)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 106, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
e:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 68, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, j, k, l, d, n, o, q, r, e, s, b, t, w i
	var x, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	c = Fn3240(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527405, 811, 1030721)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 116, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	if l1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 64
d:
	f = 1
e:
	return f
a:
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 63 < u(o) {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 527405, 820, 1030721)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 100, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	b = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	w = Fn2164(m, l1, l3, l4, c+9, t, b, b, b, b, b, b, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = b
		goto e
	}
	*I(p.Add(a, u(l2))) = 64
	goto d
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, j, k, l, d, n, o, q, r, e, s, c, t, w i
	var x, y, z, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	b = Fn3240(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527405, 841, 1034489)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 116, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	if l1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 114
d:
	f = 1
e:
	return f
a:
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 113 < u(o) {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 527405, 850, 1034489)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 100, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	x = *I(p.Add(a, v(u(b))+4))
	y = Fn2251(m, t, l1, l3, l4, b+9, w, c, c, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = c
		goto e
	}
	*I(p.Add(a, u(l2))) = 114
	goto d
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, t, b, g, w, x, h, y, e, j, k, z, f, A, l, n i
	var C, o, D, q, E, r, F, G, H, J, s, c i
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if g != 0 {
		o = g
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if w == 0 {
		c = d
		goto a
	}
	x = *I(p.Add(a, u(l2)))
	h = Fn3537(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l2))+8))
	j = 58
	k = Fn9470(m, e, j)
	a = m.M
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z == j {
		goto e
	}
	f = 0
f:
	if f != 0 {
		goto g
	}
	A = Fn9478(m, e)
	a = m.M
	l = A
h:
	if h == 0 {
		c = d
		goto a
	}
	n = Fn3542(m, h, e, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	o = n
d:
	if l0 != 0 {
		r = l0
		goto c
	}
	D = *I(p.Add(a, u(l2)))
	q = Fn2368(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if q != 0 {
		r = q
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
g:
	l = f - e
	goto h
e:
	f = k
	goto f
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = Fn4395(m, r, o, F, l1, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(b))+12))
	if G != 0 {
		goto i
	}
	s = 0
j:
	c = s
	goto a
i:
	s = J
	goto j
}
func Fn2422(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u i
	if l1&64 == 0 {
		goto c
	}
	a = Fn2488(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
c:
	if l1&128 == 0 {
		goto d
	}
	c = Fn2499(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
d:
	if l1&1 == 0 {
		goto e
	}
	e = Fn2529(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
e:
	if l1&2 == 0 {
		goto f
	}
	g = Fn2505(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
f:
	if l1&4 == 0 {
		goto g
	}
	j = Fn2493(m, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
g:
	if l1&2048 == 0 {
		goto h
	}
	l = Fn2511(m, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
h:
	if l1&8 == 0 {
		goto i
	}
	o = Fn2523(m, l0)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
i:
	if l1&512 == 0 {
		goto j
	}
	r = Fn2517(m, l0)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
j:
	if l1&1024 == 0 {
		goto k
	}
	t = Fn2480(m, l0)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
k:
	return 1
b:
	return 0
a:
	return 0
}
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, c, am, aM, e, t, f, g, h, w, x, Q, y, R, z, S i
	var an, T, U, k, r, V, aN, aO, ao, aP, aQ, aR, W, aS, ap, aT i
	var aq, ar, A, C, D, E, F, as, G, at, au, av, aw, n, X, l i
	var Y, aU, aV, aW, aX, aY, Z, aa, ab, ac, aZ, ax, ay, H, K, L i
	var N, O, az, P, aA, aB, aC, aD, o, ad, d, ae, a0, a1, a2, a3 i
	var a4, af, ag, ah, q, ai, a5, a6, a7, a8, a9, aE, ba, aF, bb, aG i
	var aH, s, bc, bd, aI, be, bf, aJ, aK, aj, bg, bh, aL, bi i
	var ak j
	al = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1|l2 == 0 {
		aj = al
		goto d
	}
	if l1 == 0 {
		goto f
	}
	am = Fn2814(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if am < 1 {
		goto g
	}
	e = am << 3
	if l1 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if e == 128 {
		goto c
	}
	if e == 256 {
		goto c
	}
	if e == 192 {
		goto c
	}
h:
	s = c + 280
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	bd = *I(p.Add(a, v(u(c))+264))
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4))) = c
	*I(p.Add(a, v(u(s))+40)) = 793
	*J(p.Add(a, v(u(s))+32)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ak
	aI = 56
	be = (bd+-1)&7 | (bc<<2+aI)&aI
	*B(p.Add(a, u(s))) = b(be)
	*I(p.Add(a, v(u(c))+248)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = 0
f:
	if l2 == 0 {
		aj = al
		goto d
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	aJ = 15 - bf
	if aJ == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+32, l2, aJ)
i:
	aK = 1
	*I(p.Add(a, v(u(c))+252)) = aK
	aj = aK
d:
	return aj
g:
	Fn2571(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	Fn2573(m, 523884, 3493, 27288)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	aL = 0
	Fn2574(m, 6, 130, aL, aL)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		return 0
	}
b:
	return 0
a:
	goto h
c:
	if e != 128 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 10
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 24
	g = 65280
	h = 8
	w = t<<(uint(f)%32) | t&g<<(uint(h)%32) | (i(u(t)>>(uint(h)%32))&g | i(u(t)>>(uint(f)%32)))
	*I(p.Add(a, u(c))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = x<<(uint(f)%32) | x&g<<(uint(h)%32) | (i(u(x)>>(uint(h)%32))&g | i(u(x)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+4)) = Q
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = y<<(uint(f)%32) | y&g<<(uint(h)%32) | (i(u(y)>>(uint(h)%32))&g | i(u(y)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+8)) = R
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = z<<(uint(f)%32) | z&g<<(uint(h)%32) | (i(u(z)>>(uint(h)%32))&g | i(u(z)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+12)) = S
	if e != 128 {
		goto k
	}
	an = w
	T = 9479440
	U = -160
l:
	k = c + U
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k+172)), 0, 4)))
	V = 1020
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>14)&V)), 9475347, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>6)&V)), 9476370, 1))))
	ao = 16
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(r&255<<2)), 9477393, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>22)&V)), 9478416, 1))))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	W = aN<<24 ^ an ^ aO<<(uint(ao)%32) ^ aP<<8 ^ aQ ^ aR
	*I(p.Add(a, base.MemoryEA(m, v(u(k+176)), 0, 4))) = W
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k+164)), 0, 4)))
	ap = aS ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(k+180)), 0, 4))) = ap
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(k+168)), 0, 4)))
	aq = aT ^ ap
	*I(p.Add(a, base.MemoryEA(m, v(u(k+184)), 0, 4))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(k+188)), 0, 4))) = aq ^ r
	ar = U + ao
	if ar != 0 {
		an = W
		T = T + 4
		U = ar
		goto l
	}
m:
	goto a
j:
	if e == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 12
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 14
	goto e
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = 24
	D = 65280
	E = 8
	*I(p.Add(a, v(u(c))+16)) = A<<(uint(C)%32) | A&D<<(uint(E)%32) | (i(u(A)>>(uint(E)%32))&D | i(u(A)>>(uint(C)%32)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	as = F<<(uint(C)%32) | F&D<<(uint(E)%32) | (i(u(F)>>(uint(E)%32))&D | i(u(F)>>(uint(C)%32)))
	*I(p.Add(a, v(u(c))+20)) = as
	if e != 192 {
		goto n
	}
	G = -168
	at = w
	au = S
	av = Q
	aw = R
	n = as
	X = 9479440
o:
	l = c + G
	Y = 1020
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&Y)), 9475347, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&Y)), 9476370, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9477393, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&Y)), 9478416, 1))))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = aU<<24 ^ at ^ aV<<16 ^ aW<<8 ^ aX ^ aY
	*I(p.Add(a, base.MemoryEA(m, v(u(l+192)), 0, 4))) = Z
	aa = av ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l+196)), 0, 4))) = aa
	ab = aw ^ aa
	*I(p.Add(a, base.MemoryEA(m, v(u(l+200)), 0, 4))) = ab
	ac = au ^ ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l+204)), 0, 4))) = ac
	if G == 0 {
		goto m
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l+184)), 0, 4)))
	ax = aZ ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(l+208)), 0, 4))) = ax
	ay = ax ^ n
	*I(p.Add(a, base.MemoryEA(m, v(u(l+212)), 0, 4))) = ay
	G = G + 24
	at = Z
	au = ac
	av = aa
	aw = ab
	n = ay
	X = X + 4
	goto o
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, v(u(c))+24)) = H<<(uint(K)%32) | H&L<<(uint(N)%32) | (i(u(H)>>(uint(N)%32))&L | i(u(H)>>(uint(K)%32)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	az = O<<(uint(K)%32) | O&L<<(uint(N)%32) | (i(u(O)>>(uint(N)%32))&L | i(u(O)>>(uint(K)%32)))
	*I(p.Add(a, v(u(c))+28)) = az
	if e != 256 {
		goto a
	}
	P = -192
	aA = w
	aB = S
	aC = Q
	aD = R
	o = az
	ad = 9479440
p:
	d = c + P
	ae = 1020
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&ae)), 9475347, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&ae)), 9476370, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&ae)), 9478416, 1))))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = a0<<24 ^ aA ^ a1<<16 ^ a2<<8 ^ a3 ^ a4
	*I(p.Add(a, base.MemoryEA(m, v(u(d+224)), 0, 4))) = af
	ag = aC ^ af
	*I(p.Add(a, base.MemoryEA(m, v(u(d+228)), 0, 4))) = ag
	ah = aD ^ ag
	*I(p.Add(a, base.MemoryEA(m, v(u(d+232)), 0, 4))) = ah
	q = aB ^ ah
	*I(p.Add(a, base.MemoryEA(m, v(u(d+236)), 0, 4))) = q
	if P == 0 {
		goto a
	}
	ai = 1020
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>22)&ai)), 9475347, 1))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>14)&ai)), 9476370, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>6)&ai)), 9477393, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&255<<2)), 9478416, 1))))
	aE = a5<<24 ^ a6 ^ a7<<16 ^ a8<<8 ^ a9
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = aE
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d+212)), 0, 4)))
	aF = ba ^ aE
	*I(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 4))) = aF
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 4)))
	aG = bb ^ aF
	*I(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 4))) = aG
	aH = aG ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+252)), 0, 4))) = aH
	P = P + 32
	aA = af
	aB = q
	aC = ag
	aD = ah
	o = aH
	ad = ad + 4
	goto p
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, t, b, g, w, x, h, y, e, j, k, z, f, A, l, n i
	var C, o, D, q, E, r, F, G, H, J, s, c i
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if g != 0 {
		o = g
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if w == 0 {
		c = d
		goto a
	}
	x = *I(p.Add(a, u(l2)))
	h = Fn3537(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l2))+8))
	j = 58
	k = Fn9470(m, e, j)
	a = m.M
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z == j {
		goto e
	}
	f = 0
f:
	if f != 0 {
		goto g
	}
	A = Fn9478(m, e)
	a = m.M
	l = A
h:
	if h == 0 {
		c = d
		goto a
	}
	n = Fn3542(m, h, e, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	o = n
d:
	if l0 != 0 {
		r = l0
		goto c
	}
	D = *I(p.Add(a, u(l2)))
	q = Fn2871(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if q != 0 {
		r = q
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
g:
	l = f - e
	goto h
e:
	f = k
	goto f
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = Fn4395(m, r, o, F, l1, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(b))+12))
	if G != 0 {
		goto i
	}
	s = 0
j:
	c = s
	goto a
i:
	s = J
	goto j
}
func Fn3281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, c, n, d, o, q, r, e, s, t, f, g, w, x i
	var y, z, h, A, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 526690, 98, 474963)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 154, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	d = Fn3280(m, l0, 132, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != -1 {
		j = d
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+64))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 124, 4)))
	if e == 0 {
		goto e
	}
	s = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
c:
	return j
b:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 526690, 124, 474963)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 150, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = -2
	goto c
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	if g == 0 {
		goto b
	}
	w = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
}
func Fn3335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, q, c, d, g, h, r, s, j, k, t, w, x, y, l i
	var z, n, A, C, e i
	f = 0
	o = Fn3334(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		e = f
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto d
	}
	h = Fn2038(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	if h == 0 {
		e = f
		goto b
	}
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = s
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if j == 0 {
		goto e
	}
	k = Fn1988(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = k
	if k == 0 {
		e = f
		goto b
	}
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = y
	l = *I(p.Add(a, v(u(d))+20))
	if l == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(d))+24))
	n = Fn3750(m, l, z, 527170, 83)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = n
	if n != 0 {
		goto c
	}
	e = f
b:
	return e
a:
	return 0
c:
	C = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(c))+24)) = C
	e = 1
	goto b
f:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto c
}
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, f, c, n, o, l, aF, aG, aH, J, aI, w, d, aJ, K, L i
	var N, O, P, Q, R, S, T, U, V, W, x, y, z, X, q, g i
	var h, r, Y, Z, aa, ab, ac, ad, aK, aL, aM, A, ae, aN, af, aO i
	var ag, aP, aQ, aR, aS, aT, aU, aV, ah, aW, aX, aY, C, ai, aZ, D i
	var e, a0, aj, ak, al, am, an, ao, ap, aq, ar, as, at, E, F, G i
	var au, s, j, k, t, av, aw, ax, ay, az, aA, a1, a2, a3, H, aB i
	var a4, aC, a5, aD, a6, a7, a8, a9, ba, bb, bc i
	_, _ = aU, bb
	aE = m.G0
	f = aE - 16
	m.G0 = f
	c = l0 + 32
	n = l1
	o = l2
	l = l3
c:
	if u(l) < 1073741824 {
		goto d
	}
	aF = Fn2811(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aF
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	J = f + 12
	aI = m.G0
	w = 16
	d = aI - w
	m.G0 = d
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(K)
	L = i(*B(p.Add(a, v(u(c))+6)))
	*B(p.Add(a, v(u(d))+14)) = b(L)
	N = i(*B(p.Add(a, v(u(c))+5)))
	*B(p.Add(a, v(u(d))+13)) = b(N)
	O = i(*B(p.Add(a, v(u(c))+4)))
	*B(p.Add(a, v(u(d))+12)) = b(O)
	P = i(*B(p.Add(a, v(u(c))+3)))
	*B(p.Add(a, v(u(d))+11)) = b(P)
	Q = i(*B(p.Add(a, v(u(c))+2)))
	*B(p.Add(a, v(u(d))+10)) = b(Q)
	R = i(*B(p.Add(a, v(u(c))+1)))
	*B(p.Add(a, v(u(d))+9)) = b(R)
	S = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, v(u(d))+8)) = b(S)
	T = 8
	U = 24
	V = O | N<<(uint(T)%32) | L<<(uint(w)%32) | K<<(uint(U)%32)
	*I(p.Add(a, v(u(d))+4)) = V
	W = S | R<<(uint(T)%32) | Q<<(uint(w)%32) | P<<(uint(U)%32)
	*I(p.Add(a, u(d))) = W
	x = o
	y = n
	z = 1073741824
	X = aJ
	q = 0
	g = V
	h = W
e:
	r = X & 7
	if z == 0 {
		goto f
	}
	if r != 0 {
		ab = q
		ac = g
		ad = h
		goto g
	}
	Y = 1
	Fn3606(m, d, aH, Y)
	a = m.M
	Z = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(d))+8)) = Z
	aa = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+12)) = aa
	ab = q + Y
	ac = aa
	ad = Z
g:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8+r)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aM = aK ^ aL
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aM)
	A = 1
	x = x + A
	y = y + A
	z = z + -1
	X = r + A
	q = ab
	g = ac
	h = ad
	goto e
d:
	if l == 0 {
		goto b
	}
	aW = Fn2811(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = aW
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	C = 8
	ai = f + C
	aZ = m.G0
	D = 16
	e = aZ - D
	m.G0 = e
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(aj)
	ak = i(*B(p.Add(a, v(u(c))+6)))
	*B(p.Add(a, v(u(e))+14)) = b(ak)
	al = i(*B(p.Add(a, v(u(c))+5)))
	*B(p.Add(a, v(u(e))+13)) = b(al)
	am = i(*B(p.Add(a, v(u(c))+4)))
	*B(p.Add(a, v(u(e))+12)) = b(am)
	an = i(*B(p.Add(a, v(u(c))+3)))
	*B(p.Add(a, v(u(e))+11)) = b(an)
	ao = i(*B(p.Add(a, v(u(c))+2)))
	*B(p.Add(a, v(u(e))+10)) = b(ao)
	ap = i(*B(p.Add(a, v(u(c))+1)))
	*B(p.Add(a, v(u(e))+9)) = b(ap)
	aq = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, v(u(e))+8)) = b(aq)
	ar = 24
	as = am | al<<(uint(C)%32) | ak<<(uint(D)%32) | aj<<(uint(ar)%32)
	*I(p.Add(a, v(u(e))+4)) = as
	at = aq | ap<<(uint(C)%32) | ao<<(uint(D)%32) | an<<(uint(ar)%32)
	*I(p.Add(a, u(e))) = at
	E = o
	F = n
	G = l
	au = a0
	s = 0
	j = as
	k = at
h:
	t = au & 7
	if G == 0 {
		goto i
	}
	if t != 0 {
		ay = s
		az = j
		aA = k
		goto j
	}
	av = 1
	Fn3606(m, e, aY, av)
	a = m.M
	aw = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(e))+8)) = aw
	ax = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(e))+12)) = ax
	ay = s + av
	az = ax
	aA = aw
j:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8+t)), 0, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	a3 = a1 ^ a2
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(a3)
	H = 1
	E = E + H
	F = F + H
	G = G + -1
	au = t + H
	s = ay
	j = az
	k = aA
	goto h
a:
	return 0
k:
	aT = *I(p.Add(a, v(u(f))+12))
	aU = Fn2812(m, l0, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = 1073741824
	n = n + ah
	o = o + ah
	l = l + -1073741824
	goto c
f:
	if q == 0 {
		goto l
	}
	*B(p.Add(a, v(u(c))+4)) = b(g)
	*B(p.Add(a, u(c))) = b(h)
	ae = 24
	aN = i(u(g) >> (uint(ae) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(aN)
	af = 16
	aO = i(u(g) >> (uint(af) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(aO)
	ag = 8
	aP = i(u(g) >> (uint(ag) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(aP)
	aQ = i(u(h) >> (uint(ae) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(aQ)
	aR = i(u(h) >> (uint(af) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(aR)
	aS = i(u(h) >> (uint(ag) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(aS)
l:
	*I(p.Add(a, u(J))) = r
	m.G0 = d + 16
	goto k
b:
	m.G0 = f + 16
	return 1
m:
	ba = *I(p.Add(a, v(u(f))+8))
	bb = Fn2812(m, l0, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
i:
	if s == 0 {
		goto n
	}
	*B(p.Add(a, v(u(c))+4)) = b(j)
	*B(p.Add(a, u(c))) = b(k)
	aB = 24
	a4 = i(u(j) >> (uint(aB) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(a4)
	aC = 16
	a5 = i(u(j) >> (uint(aC) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(a5)
	aD = 8
	a6 = i(u(j) >> (uint(aD) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(a6)
	a7 = i(u(k) >> (uint(aB) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(a7)
	a8 = i(u(k) >> (uint(aC) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(a8)
	a9 = i(u(k) >> (uint(aD) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(a9)
n:
	*I(p.Add(a, u(ai))) = t
	m.G0 = e + 16
	goto m
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, s, h, t, e, w, j, x, k, l, n, y, z, d i
	var o, q, r, A, C, D i
	_ = C
	c = m.G4
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 28
b:
	return 0
e:
	z = *I(p.Add(a, u(l0)))
	d = 0
f:
	o = n + 9 + d
	q = z + 4 + d
	if 4096 == d {
		goto g
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if r != 0 {
		goto h
	}
g:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(A)
	C = Fn9478(m, o)
	a = m.M
	D = *I(p.Add(a, u(l0)))
	return D + 4
d:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == f {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = s
j:
	n = Fn9068(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	goto b
i:
	h = Fn9060(m, 1, 4104)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = h
	if h != 0 {
		goto k
	}
	*I(p.Add(a, u(c))) = 48
	goto b
a:
	return 0
k:
	e = Fn9223(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = e
	if e != 0 {
		l = e
		goto j
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, j)
	a = m.M
	*I(p.Add(a, u(c))) = x
	k = 0
	*I(p.Add(a, u(l0))) = k
	return k
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	d = d + 1
	goto f
}
func Fn4243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var h, b, c, j, k, l, n, e, f, o, q, r, s, t, w, x i
	var d, y, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	e = c
	f = c
c:
	o = Fn4242(m, f, e, l2, l3, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	s = *I(p.Add(a, v(u(b))+8))
	Fn3736(m, r, s, 520731, 67)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = o
d:
	m.G0 = b + 16
	return g
e:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 520731, 62, 38533)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 35, 524323, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = d
	goto d
b:
	j = Fn4267(m, l0, l1, b+12, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = l
	f = n
	goto c
a:
	return 0
}
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, g, h, j, e, c, w, q, k, f, r, x, s, y, l i
	var d, t i
	if l1 != -1 {
		g = l1
		goto b
	}
	n = 0
	o = Fn9478(m, l0)
	a = m.M
	if o < n {
		d = n
		goto a
	}
	g = o
b:
	h = 0
	if 1073741823 < u(g) {
		d = h
		goto a
	}
	j = g << 1
	e = j + 2
	if e < j {
		d = h
		goto a
	}
	c = Fn3730(m, e, 526049, 41)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if c == 0 {
		d = h
		goto a
	}
	t = 0
	q = j + t
	k = l0
	f = t
d:
	if q <= f {
		goto e
	}
	r = c + f
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(x)
	s = 1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(y)
	k = k + s
	f = f + 2
	goto d
a:
	return d
c:
	return 0
e:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 1))) = b(l)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e+-1)), 0, 1))) = b(l)
	if l3 == l {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
f:
	if l2 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
g:
	d = c
	goto a
}
func Fn4777(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, c, e, n, f, o, g, q, d, r, s, h, t, w, k i
	var x, y j
	b = Fn3730(m, 20, 526813, 52)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l0 != 0 {
		goto e
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = c
c:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+4)) = g
	return b
d:
	return k
b:
	Fn4778(m, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = 0
		goto d
	}
a:
	return 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn3730(m, q<<2, 526813, 72)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = d
	if d == 0 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	h = s << 2
	if h == 0 {
		k = b
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, d, t, h)
	return b
e:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	e = 16
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = n
	f = 8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = y
	o = *I(p.Add(a, u(l0)))
	if o != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn4799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, e, l, n, o, q, r, f, s, t, d i
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 526813, 467, 91027)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
c:
	e = 0
	if l1 < e {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 < l {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 526813, 471, 91027)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn2574(m, 15, 524550, 493468, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = e
		goto b
	}
a:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = l1 << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+f)), 0, 4)))
	d = t
	goto b
}
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, c, s, k, g, t, w, x, e, y, l, h, z, n i
	var d, j, A, B, C, o, D, E, F, f, G i
	b = Fn5303(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r != 0 {
		goto d
	}
	c = 0
e:
	if b != 0 {
		goto f
	}
	k = -1
g:
	if c < k {
		goto h
	}
	f = 1
b:
	Fn4796(m, b, 459)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return f
	}
a:
	return 0
d:
	f = 0
	goto b
h:
	g = 0
	if b == g {
		e = g
		goto c
	}
	if c < 0 {
		e = g
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t <= c {
		e = 0
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c<<2)), 0, 4)))
	e = x
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		n = l
		goto i
	}
	h = Fn1156(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = h
	if h == 0 {
		goto d
	}
	n = h
i:
	d = 9593184
j:
	j = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if A == j {
		f = j
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	C = Fn9471(m, B, y)
	a = m.M
	if C != 0 {
		goto k
	}
	o = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = Fn1102(m, n, D, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = c + o
		goto e
	}
	f = j
	goto b
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = s
	goto g
k:
	d = d + 12
	goto j
}
func Fn5282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, f, n, o, g, q, r, h, s, t, w, x, d i
	var e, y, k, z, A j
	c = 0
	e = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
	*J(p.Add(a, v(u(b))+32)) = e
	*J(p.Add(a, v(u(b))+24)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == c {
		d = c
		goto a
	}
	n = Fn1017(m, b+40, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto c
	}
	q = Fn1017(m, b+32, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = c
		goto a
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 0 {
		goto d
	}
	k = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = k
	z = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = z
	A = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = A
	w = Fn1302(m, l1, 448350, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = base.B2i32(0 < w)
a:
	m.G0 = b + 48
	return d
b:
	return 0
d:
	s = Fn1017(m, b+24, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		d = c
		goto a
	}
	y = *J(p.Add(a, v(u(b))+24))
	k = y
	goto e
}
func Fn5825(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, b, k, c, f, l, g, n, o, q, r, s, t, h, w i
	var x, y, d i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		d = e
		goto b
	}
	b = Fn3750(m, l0, 416, 521775, 67)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, u(b))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == c {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = Fn3750(m, f, (l+15)&-16, 521775, 75)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = g
	if g == 0 {
		h = c
		goto c
	}
d:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	return b
b:
	return d
a:
	return 0
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn3736(m, h, w, 521775, 85)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3734(m, b, 521775, 86)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
e:
	t = *I(p.Add(a, v(u(b))+8))
	h = t
	goto c
}
func Fn6391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, a, j, k, l, n, c, o i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1480, 431075)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2284, l5, l6, 2294, 2295)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&132 == 0 {
		goto d
	}
	a = 0
	j = Fn6368(m, l0, l1, l2, 408, 796254, a, 2284, a, a, a, 2296)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520283, 1480, 431075)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, a, j, k, l, n, c, o i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1499, 432662)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2297, l5, l6, 2294, 2295)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&132 == 0 {
		goto d
	}
	a = 0
	j = Fn6368(m, l0, l1, l2, 408, 796254, a, 2299, a, a, a, 2296)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520283, 1499, 432662)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, a, j, k, l, n, c, o i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1708, 431155)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2284, l5, l6, 2294, 2295)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&132 == 0 {
		goto d
	}
	a = 0
	j = Fn6368(m, l0, l1, l2, 408, 796254, a, 2284, a, a, a, 2296)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520283, 1708, 431155)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, a, j, k, l, n, c, o i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1709, 432742)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2297, l5, l6, 2294, 2295)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&132 == 0 {
		goto d
	}
	a = 0
	j = Fn6368(m, l0, l1, l2, 408, 796254, a, 2299, a, a, a, 2296)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520283, 1709, 432742)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, a, j, k, l, n, c, o i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1728, 431242)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2284, l5, l6, 2294, 2295)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&132 == 0 {
		goto d
	}
	a = 0
	j = Fn6368(m, l0, l1, l2, 408, 796254, a, 2284, a, a, a, 2296)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520283, 1728, 431242)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, a, j, k, l, n, c, o i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1729, 432829)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 408, 757146, 0, 2297, l5, l6, 2294, 2295)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&132 == 0 {
		goto d
	}
	a = 0
	j = Fn6368(m, l0, l1, l2, 408, 796254, a, 2299, a, a, a, 2296)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520283, 1729, 432829)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, o, g, q, z, h, r, j, k, l, n, A, C, s i
	var b, t, w, D, x, y, E, F, G, H, d i
	e = 1
	if l2&e == 0 {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != 0 {
		goto f
	}
	if f != 0 {
		b = 0
		goto a
	}
	o = 0
g:
	g = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if q != z {
		b = g
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if r != 0 {
		goto h
	}
	if h != 0 {
		b = g
		goto a
	}
	if c != 0 {
		goto c
	}
	d = e
b:
	return d
d:
	E = Fn2799(m, x)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = Fn2786(m, y, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	d = base.B2i32(G != 0)
	goto b
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if t != 0 {
		goto i
	}
	return b
f:
	if f != 0 {
		o = f
		goto g
	}
	b = 0
	goto a
c:
	j = c
	k = o
	l = q
	n = 0
j:
	if l == 0 {
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	s = 1
	j = j + s
	k = k + s
	l = l + -1
	n = A ^ C | n
	goto j
h:
	if h == 0 {
		b = g
		goto a
	}
	if c == 0 {
		x = h
		y = r
		goto d
	}
	goto c
k:
	b = base.B2i32(n&255 == 0)
	goto a
i:
	w = 0
	if b == w {
		d = w
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = D
	y = t
	goto d
e:
	return 0
}
func Fn8649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, d, s, l, f, g, n, t, w, c, o, x, q, r, y i
	var z, A i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 2))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g + f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = n
	o = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(o)
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = w
	q = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9706468
	r = c + o
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	z = t&192 | y&61440 | 1280
	*H(p.Add(a, u(r))) = h(z)
	return q
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn9109(m *base.Module) int32 {
	a := m.M
	var f, b, g, h, e, j, c, k, d, l, n, o, q, r, s, t i
	var w, x, y i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn9112(m, b+8, b+12)
	a = m.M
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12)))
	e = h + 1
	if e == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16)))
	c = Fn9055(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = Fn9060(m, e, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	n = Fn9111(m, d, c)
	a = m.M
	if n != 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(b))+8))
	q = Fn9614(m, o, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 16
	return q
f:
	Fn9058(m, c)
	a = m.M
	Fn9058(m, d)
	a = m.M
	Fn9074(m, 71)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9058(m, c)
	a = m.M
	Fn9074(m, 70)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9074(m, 70)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9074(m, 70)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9074(m, 71)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn9398(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var D u
	a := m.M
	var E, F, G, H, d, l, c, n, K, o, q, r, b, s, L, t i
	var N, w, e, x, y, z, O, P, Q, A, R, S, T, V, B, W i
	var X, f, g, h, Y, Z, aa i
	var k, C, ab j
	_, _ = S, aa
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if E < 0 {
		y = 1
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+72))
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if F&-1073741825 != d {
		goto g
	}
	x = 0
h:
	y = base.B2i32(x == 0)
f:
	if l2 != 1 {
		k = l1
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	if z == 0 {
		k = l1
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+4))
	k = l1 - base.I64_extend_i32_s(z-O)
a:
	P = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, v(u(l0))+24))
	if P == Q {
		goto b
	}
	A = 0
	R = *I(p.Add(a, v(u(l0))+32))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, l0, A, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l0))+20))
	if V != 0 {
		goto b
	}
	f = -1
c:
	if y != 0 {
		goto d
	}
	g = l0 + 72
j:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(Y)))
	if h != Z {
		goto j
	}
	if h&1073741824 == 0 {
		goto d
	}
	aa = Fn9368(m, g, 1)
	a = m.M
d:
	return f
g:
	l = 1
	c = l0 + 72
	n = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(n), base.Ui32(d)))
	if K == n {
		e = l
		goto e
	}
	o = 0
	q = d | 1073741824
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(o), base.Ui32(q)))
	if r == o {
		e = l
		goto e
	}
	b = r
k:
	if b&1073741824 == 0 {
		goto l
	}
	t = b
m:
	Fn9503(m, c, 0, t, 1)
	a = m.M
n:
	N = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(N), base.Ui32(q)))
	if w != 0 {
		b = w
		goto k
	}
	e = 1
e:
	x = e
	goto h
l:
	s = b | 1073741824
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(s)))
	if L != b {
		goto n
	}
	t = s
	goto m
b:
	B = 0
	*I(p.Add(a, v(u(l0))+24)) = B
	C = 0
	*J(p.Add(a, v(u(l0))+16)) = C
	W = *I(p.Add(a, v(u(l0))+36))
	ab = m.T0[W].(func(*base.Module, i, j, i) j)(m, l0, k, l2)
	a = m.M
	if C <= ab {
		goto o
	}
	f = -1
	goto c
i:
	return 0
o:
	*J(p.Add(a, v(u(l0))+4)) = 0
	X = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = X & -17
	f = B
	goto c
}
func Fn9401(m *base.Module, l0 int32) int32 {
	var J u
	a := m.M
	var l, K, L, N, O, f, n, c, o, P, q, r, s, b, t, Q i
	var w, R, x, g, y, z, S, T, V, W, A, C, D, E, F, G i
	var X, h, k, Y, Z, aa, ab i
	var H, d, e j
	_ = aa
	l = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if K < 0 {
		z = l
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+72))
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if L&-1073741825 != f {
		goto e
	}
	y = 0
f:
	z = base.B2i32(y == 0)
d:
	S = *I(p.Add(a, v(u(l0))+36))
	T = i(*B(p.Add(a, u(l0))))
	if T&128 == 0 {
		C = l
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+20))
	W = *I(p.Add(a, v(u(l0))+24))
	if V == W {
		goto h
	}
	A = 2
i:
	C = A
g:
	H = 0
	d = m.T0[S].(func(*base.Module, i, j, i) j)(m, l0, H, C)
	a = m.M
	if d < H {
		e = d
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	if D == 0 {
		goto j
	}
	F = D
	G = 4
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4)))
	e = d + base.I64_extend_i32_s(X-F)
a:
	if z != 0 {
		goto b
	}
	h = l0 + 72
l:
	J++
	if J&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(k), base.Ui32(Y)))
	if k != Z {
		goto l
	}
	if k&1073741824 == 0 {
		goto b
	}
	aa = Fn9368(m, h, 1)
	a = m.M
b:
	if e < 2147483648 {
		goto m
	}
	ab = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+28)), 0, 4))) = 61
	return -1
e:
	n = 1
	c = l0 + 72
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(o), base.Ui32(f)))
	if P == o {
		g = n
		goto c
	}
	q = 0
	r = f | 1073741824
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(q), base.Ui32(r)))
	if s == q {
		g = n
		goto c
	}
	b = s
n:
	if b&1073741824 == 0 {
		goto o
	}
	w = b
p:
	Fn9503(m, c, 0, w, 1)
	a = m.M
q:
	R = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(R), base.Ui32(r)))
	if x != 0 {
		b = x
		goto n
	}
	g = 1
c:
	y = g
	goto f
o:
	t = b | 1073741824
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(t)))
	if Q != b {
		goto q
	}
	w = t
	goto p
h:
	A = 1
	goto i
j:
	E = *I(p.Add(a, v(u(l0))+24))
	if E == 0 {
		e = d
		goto a
	}
	F = E
	G = 20
	goto k
m:
	return base.I32_wrap_i64(e)
}
func Fn9672(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if c == d {
	} else {
		e = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1034, 1))) = b(e)
		f = *I(p.Add(a, u(c)))
		if f == e {
		} else {
			base.MemoryFill(m, i(17820240), i(0), i(512))
			g = c + 8
			h = Fn9478(m, g)
			a = m.M
			if h == 0 {
			} else {
				base.MemoryCopy(m, i(17820240), g, h)
			}
			Fn9058(m, f)
			a = m.M
		}
		j = *I(p.Add(a, v(u(c))+4))
		if j == 0 {
		} else {
			base.MemoryFill(m, i(17906176), i(0), i(512))
			k = c + 521
			l = Fn9478(m, k)
			a = m.M
			if l == 0 {
			} else {
				base.MemoryCopy(m, i(17906176), k, l)
			}
			Fn9058(m, j)
			a = m.M
		}
		Fn9018(m, c, 1036)
		a = m.M
	}
	return
}
func Fn9945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, l, n, j, o, q, r, s, t, w, x, y, k i
	var z, A, C, D, E, F, G, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	f = 1
	g = l0 + e>>(uint(f)%32) + 168
	h = *I(p.Add(a, v(u(l0))+176))
	if e&f == 0 {
		j = h
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 4)))
	j = n
c:
	o = m.T0[j].(func(*base.Module, i) i)(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	c = 1
	d = x
b:
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	return c
a:
	return 0
d:
	if o == 0 {
		c = 0
		d = 1
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))))
	c = C
	d = G
	goto b
}
func Fn10043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, h, k, l, n, o, q, r, s, c, d i
	var t, w, e, x j
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 1))))
	*I(p.Add(b, v(u(a))+4)) = a + 12
	if g != 1 {
		goto a
	}
	h = m.G1
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	l = *I(p.Add(b, v(u(l0))+16))
	t = Fn9826(m, k, a+4, a, l, a+11)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = t
c:
	q = i(*B(p.Add(b, v(u(l0))+4)))
	if q != 0 {
		d = -1
		goto d
	}
	x = *J(p.Add(b, v(u(l0))+8))
	r = *I(p.Add(b, v(u(a))+12))
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(r)), 106, 1))))
	if s != 0 {
		goto e
	}
	c = base.B2i32(x != e)
f:
	d = c
d:
	m.G0 = a + 16
	return d
a:
	w = Fn9828(m, a, a+4, a, a, a+11)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		e = w
		goto c
	}
b:
	return 0
e:
	c = -1
	goto f
}
func Fn10049(m *base.Module, l0 int32) {
	a := m.M
	var h, e, j, k, l, n, o, b, q, r, s, t, d, w, x, f i
	var y, z, A, c, B, C, D, E, F, G, H, J, K, g, L, N i
	var O, P i
	_ = J
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 16 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 532, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	d = 0
c:
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 536, 4)))
	f = m.T0[x].(func(*base.Module, i, i) i)(m, b, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 280, 4)))
	c = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 116, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 1 {
		goto d
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 472, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	g = d + 1
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 532, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(g) < u(O) {
		d = g
		goto c
	}
b:
	return
a:
	return
}
func Fn10145(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, c j
	var z, h, k, l, A, n, e, o, C, D, E, q, r, s, t, f i
	var F, G, H, w, J, K, g, L, N, x, y i
	d = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))))
	if z != 0 {
		c = d
		goto a
	}
	h = l0 + 164
	k = *I(p.Add(a, v(u(l0))+176))
	if k != 0 {
		n = h
		e = k
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = l
	e = A
c:
	o = *I(p.Add(a, v(u(l0))+180))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, o, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == 0 {
		goto d
	}
	t = r
	f = s
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1695, 1))))
	if H != 1 {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+180))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	g = m.T0[K].(func(*base.Module, i, i) i)(m, w, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if g == 1 {
		c = d
		goto a
	}
	N = base.B2i32(g == -1)
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if g == -1 {
		c = d
		goto a
	}
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 0 {
		t = x
		f = y
		goto e
	}
d:
	c = 1
a:
	return c
b:
	return 0
}
func Fn10146(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, d, n, o, e, q, r, f, s i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+180)) = 0
a:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 1))))
	if l != 1 {
		goto c
	}
	d = 0
	*I(p.Add(a, v(u(l0))+284)) = d
	*B(p.Add(a, v(u(l0))+288)) = b(d)
	n = *I(p.Add(a, v(u(l0))+272))
	Fn9058(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+272)) = 0
c:
	o = i(*B(p.Add(a, v(u(l0))+268)))
	if o != 1 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(l0))+264)) = e
	*B(p.Add(a, v(u(l0))+268)) = b(e)
	q = *I(p.Add(a, v(u(l0))+252))
	Fn9058(m, q)
	a = m.M
	*J(p.Add(a, v(u(l0))+252)) = 0
d:
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
		goto e
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	s = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, s)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
e:
	return l0
b:
	return 0
}
func Fn10154(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, g, b, h, C, k, l, e, n, D, o, c, E, q, F, G i
	var r, s, f, t, H, K, w i
	var x, L, y, z, N, A, B j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if d != 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		if g == 0 {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
			E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			q = E + c<<2
			F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
			if r < c {
				s = c
			} else {
				s = r
			}
			f = q
			t = s - c + 1
			z = 0
			for {
				H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
				N = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 8)))
				A = N | z
				w = t + -1
				if w != 0 {
					f = f + 4
					t = w
					z = A
					continue
				}
				break
				break
			}
			B = A
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
			h = g + b*88
			C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
			if k < b {
				l = b
			} else {
				l = k
			}
			e = h + 4
			n = l - b + 1
			x = 0
			for {
				D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				L = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 8)))
				y = L | x
				o = n + -1
				if o != 0 {
					e = e + 88
					n = o
					x = y
					continue
				}
				break
				break
			}
			B = y
		}
		return B
	}
	return 0
}
func Fn10170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, z, l, e, A, C, f, D, n, c, g, E, o, q, F, r i
	var s, t i
	var d, G, K, w, x, L, y j
	k = l4
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = G
	z = 12
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	A = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(A)
	C = 256
	*H(p.Add(a, v(u(l0))+96)) = h(C)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	D = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if D&4096 != 0 {
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = w
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = x
	c = 1
	*I(p.Add(a, v(u(l0))+136)) = c
	*B(p.Add(a, v(u(l0))+132)) = b(c)
	*I(p.Add(a, v(u(l0))+128)) = c
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, v(u(l0))+120)) = l2
	E = 246
	*B(p.Add(a, v(u(l0))+98)) = b(E)
	*I(p.Add(a, u(l0))) = 9915048
	*B(p.Add(a, v(u(l0))+104)) = b(k)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = x
	o = 255
	q = l3 & o
	F = i(*B(p.Add(a, v(u(l0))+107)))
	r = q + base.B2i32(k&o != g) + base.B2i32(q != g)&(F^c)
	if u(c) < u(r) {
		s = r
	} else {
		s = c
	}
	L = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = base.I64_extend_i32_u(s) * L
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		t = -1
	} else {
		t = base.I32_wrap_i64(y)
	}
	*I(p.Add(a, v(u(l0))+80)) = t
	return l0
}
func Fn10704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, d, b, l, n, o, e, q, f, r, g, s, t, w i
	var x, y, h, z, A i
	_ = n
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = j + 1
	k = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	d = k * 5
	if u(d) < u(c) {
		goto b
	}
	b = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(b) < u(l) {
		goto d
	}
	n = Fn28750(m, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	e = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if s != 1 {
		goto e
	}
	t = m.T0[f].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, e, b, 10, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = t
f:
	*I(p.Add(a, v(u(l1))+4)) = h
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if z != 1 {
		goto g
	}
	Fn10624(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
b:
	b = c
	goto c
a:
	return 0
e:
	x = m.T0[f].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, e, b, -10, base.I32_extend8_s(g))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, d, b, l, n, o, e, q, f, r, g, s, t, w i
	var x, y, h, z, A i
	_ = n
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = j + 1
	k = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	d = k * 7
	if u(d) < u(c) {
		goto b
	}
	b = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(b) < u(l) {
		goto d
	}
	n = Fn28750(m, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	e = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if s != 1 {
		goto e
	}
	t = m.T0[f].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, e, b, 10, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = t
f:
	*I(p.Add(a, v(u(l1))+4)) = h
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if z != 1 {
		goto g
	}
	Fn10624(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
b:
	b = c
	goto c
a:
	return 0
e:
	x = m.T0[f].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, e, b, -10, base.I32_extend16_s(g))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn10731(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.M
	var a d
	var l, g, h, n, o, c, j, k, q, r, e, f, s i
	_, _ = n, q
	a = base.F64_nearest(l1)
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if l != 1 {
		goto d
	}
	if base.F64_lt(a, d(0)) == 0 {
		goto e
	}
	c = 0
a:
	j = 1
	k = 0
	q = Fn10626(m, l0, j, 1264, j, k, k)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = c
	f = 3
c:
	s = *I(p.Add(b, v(u(l0))+4))
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	return f
f:
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a))
	f = 0
	goto c
d:
	if base.F64_lt(a, d(-2.147483648e+09)) == 0 {
		goto g
	}
	c = -2147483648
	goto a
e:
	if base.F64_gt(a, d(4.294967295e+09)) == 0 {
		goto h
	}
	g = 1
	h = 0
	n = Fn10626(m, l0, g, 1264, g, h, h)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = -1
	goto a
h:
	e = base.I32_trunc_sat_f64_u(a)
	f = 0
	goto c
b:
	return 0
g:
	if base.F64_gt(a, d(2.147483647e+09)) == 0 {
		goto f
	}
	c = 2147483647
	goto a
}
func Fn10887(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var N, a, O, d, s, t, g, P, l, w, Q, n, R, f, x, k i
	var y, S, o, z, q, T, U, V, W, A, C i
	var D, e, E, F, G, r, K, L j
	N = m.G0
	a = N - 560
	m.G0 = a
	D = Fn10792(m, l0, l1, a+520, a+516)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 516, 4)))
	if D != -1 {
		goto d
	}
	l = 7
e:
	if d == 0 {
		C = l
		goto f
	}
	if l2 != 0 {
		goto g
	}
	w = -10
h:
	Q = m.G0
	n = Q - 16
	m.G0 = n
	if -1 < l1 {
		e = l1
		f = a
		goto c
	}
	if -1 < w {
		e = l1
		f = a
		goto c
	}
	R = 45
	*B(p.Add(c, u(a))) = b(R)
	e = 0 - l1
	f = a + 1
c:
	x = Fn65655(m, n+15, e)
	c = m.M
	k = f + x
	if x&1 != 0 {
		goto i
	}
	o = k
	G = e
j:
	if u(o) <= u(f) {
		goto k
	}
	z = o
	r = G
l:
	q = z + -2
	K = 100
	L = base.I64_div_u_s(r, K)
	T = i(*H(p.Add(c, base.MemoryEA(m, v(u(base.I32_wrap_i64(r-L*K)<<1)), 11140344, 2))))
	*H(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 2))) = h(T)
	if u(f) < u(q) {
		z = q
		r = L
		goto l
	}
k:
	U = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))) = b(U)
	m.G0 = n + 16
	*I(p.Add(c, v(u(a))+512)) = k - a
	V = Fn10785(m, l0, a, d)
	c = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto m
	}
	A = l
n:
	C = A
f:
	m.G0 = a + 560
	return C
b:
	return 0
d:
	if d&16 == 0 {
		goto o
	}
	g = 1
a:
	P = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(c, base.MemoryEA(m, v(u(P)), 0, 8))) = D
	l = g
	goto e
o:
	s = 2
	if d&s != 0 {
		g = 3
		goto a
	}
	if d&1 != 0 {
		g = s
		goto a
	}
	if d&40 != 0 {
		goto p
	}
	t = 0
q:
	g = t
	goto a
p:
	t = 7
	goto q
g:
	w = 10
	goto h
i:
	y = k + -1
	E = 10
	F = base.I64_div_u_s(e, E)
	S = base.I32_wrap_i64(e-F*E) | 48
	*B(p.Add(c, base.MemoryEA(m, v(u(y)), 0, 1))) = b(S)
	o = y
	G = F
	goto j
m:
	A = 7
	goto n
}
func Fn10970(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, d, k, l, e, n, o, f, q, b, r, s, t, w, x, y i
	var c, z, A, C i
	var D, g j
	h = m.G0
	d = h - 16
	m.G0 = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 4)))
	if e != 0 {
		goto b
	}
	g = 0
c:
	m.G0 = d + 16
	return g
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	b = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+156))
	switch r + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		c = 0
	}
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	D = m.T0[A].(func(*base.Module, i, i, i, i, i, i) j)(m, f, e, c, 10, 0, d+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		g = D
		goto c
	}
d:
	return 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = y
	goto a
g:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	c = w | x<<16
	goto a
f:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = t
	goto a
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = s
	goto a
}
func Fn11031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, c, g, l, n, o, q, r, s, t, d, w, x, y, h i
	var z, A, e, C, D, E i
	var F j
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(g)
	*B(p.Add(a, v(u(c))+4)) = b(g)
	*I(p.Add(a, u(c))) = f
	l = Fn11016(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l != 0 {
		h = f
		goto e
	}
	o = Fn28924(m, c, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	h = o
e:
	z = i(*B(p.Add(a, v(u(c))+24)))
	if z != 1 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+4)))
	if A&1 != 0 {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
a:
	m.G0 = c + 32
	return h
c:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if s != 1 {
		goto b
	}
	t = i(*B(p.Add(a, v(u(c))+4)))
	if t&1 != 0 {
		goto b
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
b:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn11249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, q, c, e, r, f, s, g, t i
	var w j
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(l-d) < 160 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 160
	c = d
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	e = 4
	base.MemoryCopy(m, c+e, l0+e, i(140))
	*I(p.Add(a, u(c))) = 9766520
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 2))) = h(r)
	f = 146
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(s)
	*I(p.Add(a, u(c))) = 9767732
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 8))) = w
	g = 155
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(t)
c:
	return c
a:
	n = Fn52150(m, l1, 160)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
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
	return 0
}
func Fn12011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, n, e, o, b, f, g, q, r, s, h, t, c, j, k, w i
	var x, y, l, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == 0 {
		goto c
	}
	switch l3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	return
c:
	m.T0[l1].(func(*base.Module, i, i))(m, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	t = *I(p.Add(a, v(u(l0))+116))
	c = t
	j = d << 2
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 312, 4)))
	m.T0[x].(func(*base.Module, i, i, i, i))(m, k, l1, l2, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = j + -4
	if l != 0 {
		c = c + 4
		j = l
		goto f
	}
	goto c
e:
	m.T0[l1].(func(*base.Module, i, i))(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+128))
	if e == 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	b = o
	f = e << 2
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 312, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, g, l1, l2, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = f + -4
	if h != 0 {
		b = b + 4
		f = h
		goto g
	}
	goto b
a:
	return
}
func Fn12357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, c, h, f, d, s, t, w, x, y, z, j, A, k i
	var g, e, C, D, E, F, G, H, l, n, J i
	_ = G
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if o != 1 {
		l = 0
		goto c
	}
	q = Fn12001(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto b
	}
	h = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(h)
	s = *I(p.Add(a, v(u(d))+448))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(l0))+160)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w != 0 {
		j = c
		goto d
	}
	x = Fn25541(m, d, c, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+164))
	j = z
d:
	Fn23200(m, j, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 4
	g = 0
	e = *I(p.Add(a, v(u(l0))+164))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	G = Fn23103(m, d+k, f+k, g, C, D, E, F, g, 2, 1, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = h
c:
	return l
b:
	return 1
e:
	n = 0
	Fn52178(m, 1046, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return 0
}
func Fn12992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, f j
	var o, g, d, q, r, e, s, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = l
	o = 12
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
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
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = f
	return l0
}
func Fn13006(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C i
	var D, d, e, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1432, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 232, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, l0, c+8, i(u(l)>>19)&112|1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	if q == 0 {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		w = *I(p.Add(a, v(u(c))+20))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		y = *I(p.Add(a, v(u(c))+8))
		z = *I(p.Add(a, v(u(c))+12))
		A = *I(p.Add(a, v(u(c))+16))
		D = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
		d = base.I64_extend_i32_u(t<<6|w<<12|x)<<24 | base.I64_extend_i32_u((y*13+z)<<5|A)<<41 + D
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
		if C != 0 {
			e = 0 - d
		} else {
			e = d
		}
		f = e
	} else {
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(s)
		f = 0
	}
	m.G0 = c + 48
	return f
}
func Fn13129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, o, d, q, r, s, t, w, x, f, e, g, y i
	var z, A, C, D j
	c = Fn12991(m, l0, l1, l2)
	a = m.M
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 8))) = z
	*I(p.Add(a, u(c))) = 9927408
	k = *I(p.Add(a, v(u(l2))+112))
	*I(p.Add(a, v(u(c))+112)) = k
	A = *J(p.Add(a, v(u(l2))+116))
	*J(p.Add(a, v(u(c))+116)) = A
	l = i(*B(p.Add(a, v(u(l2))+124)))
	*B(p.Add(a, v(u(c))+124)) = b(l)
	n = *I(p.Add(a, v(u(l2))+128))
	*I(p.Add(a, v(u(c))+128)) = n
	C = *J(p.Add(a, v(u(l2))+132))
	*J(p.Add(a, v(u(c))+132)) = C
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = -1
	*J(p.Add(a, v(u(c))+164)) = 0
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 8)))
	*J(p.Add(a, v(u(c))+156)) = D
	*I(p.Add(a, u(c))) = 9921212
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = d
	q = *I(p.Add(a, v(u(l2))+152))
	*I(p.Add(a, v(u(c))+152)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 188, 4)))
	*I(p.Add(a, v(u(c))+188)) = r
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 2))))
	*H(p.Add(a, v(u(c))+192)) = h(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 200, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 208, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 209, 1))) = b(d)
	*B(p.Add(a, v(u(c))+208)) = b(x)
	*I(p.Add(a, v(u(c))+48)) = 2
	f = *I(p.Add(a, v(u(l2))+180))
	if f != 0 {
		e = f
	} else {
		e = l2
	}
	if e != 0 {
		g = e
	} else {
		g = l2
	}
	*I(p.Add(a, v(u(c))+180)) = g
	y = *I(p.Add(a, v(u(l2))+116))
	*I(p.Add(a, v(u(c))+116)) = y
	return c
}
func Fn13304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, f, q, e, r, g, s, k, t, w, x, y, l, z i
	var c, n, A j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	o = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	s = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = t
	*I(p.Add(a, v(u(k))+8)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = l1
	*I(p.Add(a, u(l0))) = 9923980
	*J(p.Add(a, v(u(l0))+112)) = 0
	w = 245
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*I(p.Add(a, v(u(l0))+48)) = 2
	*I(p.Add(a, v(u(l0))+44)) = 16044356
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	*I(p.Add(a, v(u(l0))+80)) = -1
	y = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if y&4096 != 0 {
		l = 1
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(l0))+56)) = A
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 1))) = b(z)
	return l0
}
func Fn13410(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, c, o, q, r, s, t, f, w, x, y, z, b, A, C, D i
	var E, F, g, G, H, K, L, N i
	var h, O, k, l, P, Q, e, R, d j
	n = m.G0
	c = n - 48
	m.G0 = c
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if o != 0 {
		goto f
	}
	h = 0
	q = Fn13402(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		d = h
		goto a
	}
	s = i(*B(p.Add(a, v(u(l0))+106)))
	if s&1 == 0 {
		goto d
	}
	d = h
a:
	m.G0 = c + 48
	return d
d:
	f = i(*B(p.Add(a, v(u(l0))+98)))
	if 18 < u(f) {
		goto e
	}
	if i(1)<<(uint(f)%32)&414848 == 0 {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 232, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, l0, c+8, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		d = 0
		goto a
	}
	base.MemoryFill(m, c+8, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 2
	b = c + 8
	A = i(*B(p.Add(a, v(u(l0))+98)))
	switch A + -7 {
	case 0, 5:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
	Q = Fn65705(m, b)
	a = m.M
	e = Q
b:
	d = e
	goto a
f:
	t = i(*B(p.Add(a, v(u(l0))+106)))
	if t != 0 {
		d = 0
		goto a
	}
	goto d
c:
	return 0
e:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	d = R
	goto a
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = base.I64_extend_i32_u((K*13+L)<<5|N) << 41
	goto b
g:
	P = Fn65699(m, b)
	a = m.M
	e = P
	goto b
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	D = *I(p.Add(a, v(u(b))+16))
	E = *I(p.Add(a, v(u(b))+8))
	F = *I(p.Add(a, v(u(b))+4))
	if F != 0 {
		goto j
	}
	g = E * 24
k:
	G = *I(p.Add(a, v(u(b))+12))
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	k = base.I64_extend_i32_s(C|D<<6|(g+G)<<12)<<24 + O
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if H != 0 {
		goto l
	}
	l = k
m:
	e = l
	goto b
j:
	g = 0
	goto k
l:
	l = 0 - k
	goto m
}
func Fn13473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, d, f, j, k, l, n, g, o, q, r, s, t, c i
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != l0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = 0
c:
	d = 0
	if e != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 416, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	switch l {
	case 0:
		goto d
	case 1:
		c = d
		goto a
	default:
	}
	g = 1
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = Fn23985(m, q, l0, f+32, b+4, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		c = g
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if t != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = l0
	c = g
a:
	m.G0 = b + 16
	return c
d:
	*I(p.Add(a, u(l1))) = l0
	c = d
	goto a
b:
	return 0
e:
	*I(p.Add(a, u(l1))) = l0
	c = 0
	goto a
}
func Fn14716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, f, q, g, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, h, c, d, j, N i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(l != 0))
	e = 2
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 192, 4)))
	f = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		c = e
		d = f
		goto b
	}
	g = 1
	r = i(*B(p.Add(a, v(u(l0))+464)))
	if r != g {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+276))
	w = Fn28181(m, l1, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, v(u(l0))+464)) = b(y)
	if w != 0 {
		c = e
		d = g
		goto b
	}
d:
	z = i(*B(p.Add(a, v(u(l0))+177)))
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if A == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 248, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+468))
	J = *I(p.Add(a, v(u(l0))+36))
	K = Fn28417(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = e
		d = 120
		goto b
	}
c:
	h = 0
	c = h
	d = h
b:
	j = *I(p.Add(a, v(u(l0))+8))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))) = b(N)
	*B(p.Add(a, v(u(j))+1689)) = b(c)
	return d
a:
	return 0
}
func Fn14717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, f, q, g, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, h, c, d, j, N i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(l != 0))
	e = 2
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	f = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		c = e
		d = f
		goto b
	}
	g = 1
	r = i(*B(p.Add(a, v(u(l0))+464)))
	if r != g {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+276))
	w = Fn28181(m, l1, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, v(u(l0))+464)) = b(y)
	if w != 0 {
		c = e
		d = g
		goto b
	}
d:
	z = i(*B(p.Add(a, v(u(l0))+177)))
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if A == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 248, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+468))
	J = *I(p.Add(a, v(u(l0))+36))
	K = Fn28417(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = e
		d = 120
		goto b
	}
c:
	h = 0
	c = h
	d = h
b:
	j = *I(p.Add(a, v(u(l0))+8))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))) = b(N)
	*B(p.Add(a, v(u(j))+1689)) = b(c)
	return d
a:
	return 0
}
func Fn14722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, f, q, g, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, h, c, d, j, N i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(l != 0))
	e = 2
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	f = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		c = e
		d = f
		goto b
	}
	g = 1
	r = i(*B(p.Add(a, v(u(l0))+464)))
	if r != g {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+276))
	w = Fn28181(m, l1, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, v(u(l0))+464)) = b(y)
	if w != 0 {
		c = e
		d = g
		goto b
	}
d:
	z = i(*B(p.Add(a, v(u(l0))+177)))
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if A == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 248, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+468))
	J = *I(p.Add(a, v(u(l0))+36))
	K = Fn28417(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = e
		d = 120
		goto b
	}
c:
	h = 0
	c = h
	d = h
b:
	j = *I(p.Add(a, v(u(l0))+8))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))) = b(N)
	*B(p.Add(a, v(u(j))+1689)) = b(c)
	return d
a:
	return 0
}
func Fn14744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, s, c, t, g, n, w, h, o, j, k, x, y, z, A, l i
	var d, b, q, r, e i
	_ = x
	f = 0
	s = m.G0
	c = s - 512
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 252, 4)))
	if g == f {
		e = f
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if n == 0 {
		e = f
		goto a
	}
	w = m.G1
	h = g + 4
	o = n
	j = 44
	k = 0
d:
	x = Fn52070(m, c, l1, 9359917, o, 260)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn52231(m, c, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto e
	}
	d = 0
	b = k
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if q != 0 {
		h = h + 4
		o = q
		j = d
		k = b
		goto d
	}
	if b != 0 {
		goto f
	}
	r = d
g:
	e = r
a:
	m.G0 = c + 512
	return e
b:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w+496)), 0, 4)))
	if l == 44 {
		d = j
		b = k
		goto c
	}
	if j != 0 {
		e = l
		goto a
	}
	d = 0
	b = l
	goto c
f:
	r = b
	goto g
}
func Fn15250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, b, n, o, d, q, f, r, g, s, e, t, h, w, k i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, T, U, V, W, X i
	var Y, Z, aa j
	_, _, _ = q, t, z
	l = m.G0
	c = l - 80
	m.G0 = c
	b = Fn15512(m, c+28, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	q = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	f = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = f
	r = *I(p.Add(a, u(b)))
	if d < 0 {
		goto d
	}
	g = b
e:
	*I(p.Add(a, v(u(c))+72)) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	t = base.B2i32(e < 0)
	if e < 0 {
		goto f
	}
	h = e
g:
	*I(p.Add(a, v(u(c))+68)) = h
	w = *I(p.Add(a, v(u(b))+12))
	if e < 0 {
		goto h
	}
	k = b + 12
i:
	*I(p.Add(a, v(u(c))+64)) = k
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+16)) = Y
	Z = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = Z
	z = Fn15646(m, y, c+16, c+8, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < O {
		goto k
	}
	P = *I(p.Add(a, v(u(b))+24))
	Q = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, P, Q&2147483647)
	a = m.M
k:
	R = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < R {
		goto l
	}
	T = *I(p.Add(a, v(u(b))+12))
	U = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, T, U&2147483647)
	a = m.M
l:
	V = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
m:
	m.G0 = c + 80
	return
a:
	return
b:
	f = o
	goto c
d:
	g = r
	goto e
f:
	h = s
	goto g
h:
	k = w
	goto i
j:
	B = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < C {
		goto n
	}
	D = *I(p.Add(a, v(u(b))+24))
	E = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, D, E&2147483647)
	a = m.M
n:
	F = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < F {
		goto o
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, G, H&2147483647)
	a = m.M
o:
	K = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < K {
		goto p
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn15752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, f, z, q, g, A, b, k, C, D, h, l, E, F, G, j i
	var n, H, J, K, r, o, s, L, N, c, O, P, Q, R, e, S i
	var T, U, t, w, V, W, x, X, d i
	y = m.G0
	f = y - 16
	m.G0 = f
	if l2 == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 0 {
		goto c
	}
	q = 12
	g = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	k = Fn52295(m, l2, 10, g, 255, b+q)
	a = m.M
	if k == g {
		c = g
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if C != 46 {
		c = g
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = D << 24
	h = 0
	l = Fn52295(m, k+1, 10, h, 255, b+8)
	a = m.M
	if l == h {
		c = h
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if E != 46 {
		c = h
		goto a
	}
	F = *I(p.Add(a, v(u(b))+12))
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+12)) = F + G<<16
	j = 0
	n = Fn52295(m, l+1, 10, j, 255, b+8)
	a = m.M
	if n == j {
		c = j
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if H != 46 {
		c = j
		goto a
	}
	J = *I(p.Add(a, v(u(b))+12))
	K = *I(p.Add(a, v(u(b))+8))
	r = 8
	*I(p.Add(a, v(u(b))+12)) = J + K<<(uint(r)%32)
	o = 0
	s = Fn52295(m, n+1, 10, o, 255, b+r)
	a = m.M
	if s == o {
		c = o
		goto a
	}
	L = *I(p.Add(a, v(u(b))+8))
	N = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4))) = L + N
	c = s
a:
	m.G0 = b + 16
	if c == 0 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	R = *I(p.Add(a, v(u(l0))+8))
	d = base.B2i32(P&Q == R)
b:
	m.G0 = f + 16
	return d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		d = 1
		goto b
	}
	if l1 == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	T = Fn9478(m, l1)
	a = m.M
	U = Fn9478(m, e)
	a = m.M
	t = Fn15754(m, S, l1, T, e, U)
	a = m.M
	w = base.B2i32(t == 0)
	if t == 0 {
		d = w
		goto b
	}
	if l2 == 0 {
		d = w
		goto b
	}
e:
	V = Fn9478(m, l2)
	a = m.M
	W = Fn9478(m, e)
	a = m.M
	x = 0
	X = Fn52146(m, l2, V, e, W, x, 92, 95, 37)
	a = m.M
	d = base.B2i32(X == x)
	goto b
d:
	if l2 != 0 {
		goto e
	}
	d = 0
	goto b
}
func Fn15935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*232, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 10
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(232))
	j = g + -1
	if j != 0 {
		c = c + 232
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn16335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn16336(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = Fn16337(m, l0, l1, l2, e)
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
	Fn14958(m, g, h)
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
func Fn16361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, o, f, h, c, q, j, k, r, e, l, g, s, t, w i
	_ = o
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	o = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if u(f) < u(l2) {
		goto e
	}
	h = f - l2
	if u(h) < u(l3) {
		goto f
	}
	c = l3
g:
	if 2147483640 <= u(c) {
		goto h
	}
	q = *I(p.Add(a, u(l1)))
	if u(c) < 11 {
		goto i
	}
	j = c | 7
	k = Fn11139(m, l0, j+1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = j + -2147483647
	*I(p.Add(a, u(l0))) = k
	*I(p.Add(a, v(u(l0))+4)) = c
	e = k
j:
	if c == 0 {
		g = e
		goto b
	}
	if d < 0 {
		goto k
	}
	l = l1
l:
	base.MemoryCopy(m, e, l+l2, c)
	g = e
b:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 1))) = b(s)
	return l0
h:
	Fn11140(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = n
	goto d
f:
	c = h
	goto g
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	if c == 0 {
		g = l0
		goto b
	}
	e = l0
	goto j
a:
	return 0
k:
	l = q
	goto l
}
func Fn16892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, d i
	var F, G j
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	F = m.T0[h].(func(*base.Module, i) j)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if F&-2305843009213693953 != 0 {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 2 {
		goto b
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	G = m.T0[s].(func(*base.Module, i) j)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if G < 1 {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 244, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = 0
		goto c
	}
b:
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 664, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	Fn52178(m, 1210, 0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 1
c:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn17865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, j, c, k, f, l, n, o, q, g, r, s, t, w, x i
	var h, y, z, A i
	d = l1
	e = l2
	j = m.G0
	c = j - 16
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	if k != 1 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(t)
	*B(p.Add(a, v(u(c))+14)) = b(o)
	Fn17876(m, l0+56, c+14)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	h = l0 + 56
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 90, 1))))
	if y != 1 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(e)
	*B(p.Add(a, v(u(c))+12)) = b(d)
	Fn17876(m, h, c+12)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(e)
	*B(p.Add(a, v(u(c))+10)) = b(d)
	Fn17876(m, h, c+10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, c, o, q, r, s, d, t, e, f, w, x, y, g i
	var h, j, z i
	k = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(k)
	l = *I(p.Add(a, v(u(l0))+44))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	c = n * 288
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto c
	}
	o = 15
	*B(p.Add(a, v(u(l0))+98)) = b(o)
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if d != 0 {
		goto d
	}
	return 0
c:
	if !(16777215 < u(c)) {
		q = 250
		*B(p.Add(a, v(u(l0))+98)) = b(q)
		goto a
	}
	r = 251
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	goto a
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	f = Fn52155(m, t, d+100, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = e
	*I(p.Add(a, v(u(l0))+168)) = f
	if f != 0 {
		goto e
	}
	return 1
b:
	return 0
e:
	x = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, v(u(l0))+164))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 820, 4)))
	j = Fn52155(m, x, g+564, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = h
	*I(p.Add(a, v(u(l0))+176)) = j
	return base.B2i32(j == 0)
}
func Fn18653(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, j, z, e, k, l, A, C, c, n, o, q, D, g, r, d i
	var s, t, w, E, h, x, F, G, f, H i
	_ = F
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 1))))
	if y != 1 {
	} else {
		j = 0
		*I(p.Add(a, v(u(l0))+464)) = j
		*B(p.Add(a, v(u(l0))+468)) = b(j)
		z = *I(p.Add(a, v(u(l0))+452))
		Fn9058(m, z)
		a = m.M
		*J(p.Add(a, v(u(l0))+452)) = 0
	}
	e = *I(p.Add(a, v(u(l0))+448))
	k = 0
	*I(p.Add(a, v(u(l0))+448)) = k
	if e == k {
	} else {
		if e == 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
			if l == 0 {
			} else {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
				Fn9018(m, l, A<<3)
				a = m.M
			}
			C = Fn16576(m, e)
			a = m.M
			Fn9018(m, C, 36)
			a = m.M
		}
	}
	c = l0 + 408
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == 0 {
	} else {
		o = 0
		*I(p.Add(a, u(c))) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = o
		q = 18399584
		*I(p.Add(a, v(u(c))+8)) = q
		*I(p.Add(a, v(u(c))+4)) = q
		D = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = D
		g = n
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			Fn9058(m, g)
			a = m.M
			if r != 0 {
				g = r
				continue
			}
			break
			break
		}
	}
	d = l0 + 368
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s == 0 {
	} else {
		t = 0
		*I(p.Add(a, u(d))) = t
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = t
		w = 18399584
		*I(p.Add(a, v(u(d))+8)) = w
		*I(p.Add(a, v(u(d))+4)) = w
		E = *I(p.Add(a, v(u(d))+16))
		*I(p.Add(a, v(u(d))+12)) = E
		h = s
		for {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			Fn9058(m, h)
			a = m.M
			if x != 0 {
				h = x
				continue
			}
			break
			break
		}
	}
	F = Fn13942(m, l0+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = f
		H = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, H-f)
		a = m.M
	}
	return l0
}
func Fn19073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, c, n, o, q, r, f, s, t, w, x, g, y, h, z i
	var A, C, D, E, j, k, F, G, H, K, L, N, O, P, Q, R i
	var S, e i
	d = Fn9798(m, 128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(i(1))
	*I(p.Add(a, u(c))) = 9948728
	n = 8
	*B(p.Add(a, v(u(c))+98)) = b(n)
	*I(p.Add(a, v(u(c))+80)) = 11
	o = i(*B(p.Add(a, v(u(c))+107)))
	if o&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+80)) = 12
d:
	q = 1
	*B(p.Add(a, v(u(c))+103)) = b(q)
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 352, 4))) = d
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
e:
	g = 1
	y = *I(p.Add(a, v(u(l0))+120))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 499, 1))) = b(E)
	j = *I(p.Add(a, v(u(l0))+120))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn25543(m, j, l1, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = g
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+120))
	P = Fn27403(m, O, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = 6
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 300, 4)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 573, 1))) = b(S)
	e = 0
b:
	return e
}
func Fn19319(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, g, r, s, t, w, c, h, j, k, x, d, l, e, n, y i
	var z, A, C, f, o, D, E, F, G i
	_, _, _ = s, A, F
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 1))))
	if q != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(l0))+444)) = g
	*B(p.Add(a, v(u(l0))+448)) = b(g)
	r = *I(p.Add(a, v(u(l0))+432))
	Fn9058(m, r)
	a = m.M
	*J(p.Add(a, v(u(l0))+432)) = 0
b:
	s = Fn13942(m, l0+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+68))
	if w == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
c:
	c = l0 + 20
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto d
	}
	j = 0
	*I(p.Add(a, u(c))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = j
	k = 18399584
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = k
	x = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = x
	d = h
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if l != 0 {
		d = l
		goto e
	}
d:
	e = *I(p.Add(a, v(u(l0))+16))
	n = 0
	*I(p.Add(a, v(u(l0))+16)) = n
	if e == n {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	f = *I(p.Add(a, v(u(l0))+12))
	o = 0
	*I(p.Add(a, v(u(l0))+12)) = o
	if f == o {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	return l0
a:
	return 0
}
func Fn19559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, g, r, s, e, t, d, w, h, f i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 960, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	d = Fn17305(m, e, l1, c+8, c+28)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(h)
		*I(p.Add(a, v(u(d))+952)) = h
		*I(p.Add(a, v(u(d))+948)) = 15060140
		*J(p.Add(a, v(u(d))+940)) = 0
		*I(p.Add(a, u(d))) = 10019576
		f = e
		goto b
	}
a:
	return 0
}
func Fn19584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, g, r, s, e, t, d, w, h, f i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 960, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = k
	*J(p.Add(a, v(u(c))+8)) = k
	d = Fn19572(m, e, l1, c+8, c+28)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(h)
		*I(p.Add(a, v(u(d))+952)) = h
		*I(p.Add(a, v(u(d))+948)) = 15060140
		*J(p.Add(a, v(u(d))+940)) = 0
		*I(p.Add(a, u(d))) = 10033768
		f = e
		goto b
	}
a:
	return 0
}
func Fn19592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, g, h, k, r, s, e, t, d, w, l, f i
	var n j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	h = *I(p.Add(a, v(u(l3))+24))
	if g == h {
		goto a
	}
	if u(g-h) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
	k = 0
	Fn52178(m, 1582, k, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = k
c:
	m.G0 = c + 32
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
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(l)
		*I(p.Add(a, v(u(d))+172)) = l
		*I(p.Add(a, v(u(d))+168)) = 15060140
		*J(p.Add(a, v(u(d))+160)) = 0
		*I(p.Add(a, u(d))) = 10025864
		f = e
		goto c
	}
b:
	return 0
}
func Fn19783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, g, r, s, e, t, d, w, x, y, f i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if (o-q)&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 5
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(x)
		*I(p.Add(a, v(u(d))+80)) = 23
		*J(p.Add(a, v(u(d))+48)) = 4294967301
		*I(p.Add(a, v(u(d))+44)) = 15078284
		y = 287
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))) = h(y)
		*I(p.Add(a, u(d))) = 10878308
		f = e
		goto b
	}
a:
	return 0
}
func Fn19998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, z, A, l, C, D, c, E, n, F, o, f, G, K i
	var g, L, q, r, s, k i
	var e, N, O, t, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if y == z {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	l = 0
	Fn52178(m, 1582, l, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = l
c:
	m.G0 = d + 32
	return k
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, D, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if c == 0 {
		k = c
		goto c
	}
	n = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = N
	F = 12
	O = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	o = 15060140
	*I(p.Add(a, v(u(c))+44)) = o
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	G = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(G)
	K = 256
	*H(p.Add(a, v(u(c))+96)) = h(K)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	L = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if L&4096 != 0 {
		goto d
	}
	q = 3
e:
	*I(p.Add(a, v(u(c))+52)) = q
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = t
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	s = 0
	*I(p.Add(a, v(u(c))+128)) = s
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, u(c))) = 10107424
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = w
	k = c
	goto c
b:
	return 0
d:
	q = g
	goto e
}
func Fn20141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, h, n, e, j, k, f, o, l, d, q, g, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			e = c
		} else {
			n = base.I32_rem_u_s(c, b)
			e = n
		}
	} else {
		e = (b + -1) & c
	}
	j = *I(p.Add(a, u(l0)))
	k = j + e<<2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, u(l1))) = r
		*I(p.Add(a, u(f))) = l1
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, u(l1))) = o
		*I(p.Add(a, v(u(l0))+8)) = l1
		*I(p.Add(a, u(k))) = l0 + 8
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(d) < u(b) {
					g = d
				} else {
					q = base.I32_rem_u_s(d, b)
					g = q
				}
			} else {
				g = d & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(j+g<<2)), 0, 4))) = l1
		}
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = s + 1
	return
}
func Fn20467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, f, g, l, h, d, e, n, j, o i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if 2147483640 <= u(c) {
		goto c
	}
	k = *I(p.Add(a, u(l2)))
	if u(c) < 11 {
		goto d
	}
	f = c | 7
	g = Fn9012(m, f+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f + -2147483647
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+12)) = c
	d = g
e:
	if c == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d, k, c)
	e = d
b:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 1))) = b(n)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l0
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l3
	*I(p.Add(a, v(u(l0))+4)) = l1 + 4
	*I(p.Add(a, v(u(l1))+4)) = l0 + 4
	return l0
c:
	Fn9654(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = l0 + 8
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))) = b(c)
	if c == 0 {
		e = h
		goto b
	}
	d = h
	goto e
a:
	return 0
}
func Fn20954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, c, o, q, f, r, s, g, t, w, x, y, h, j, z i
	var e, k, A, C, l, D, b i
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn21347(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		b = d
		goto b
	}
	f = l0 + 36
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(r) < 65 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
	g = 0
	Fn52178(m, 1059, g, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
a:
	return 0
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))))
	if w != 1 {
		goto d
	}
	x = Fn21346(m, l1, l0+52, f, l0+44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = d
		goto b
	}
d:
	h = *I(p.Add(a, v(u(l0))+48))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j == 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(h))+4))
	e = z
	k = j << 3
f:
	A = Fn21345(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		b = d
		goto b
	}
	l = k + -8
	if l != 0 {
		e = e + 8
		k = l
		goto f
	}
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 149
	b = l0 + 20
	goto b
}
func Fn21364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, c, d, k, l, n, o, q, r, e, s, t, w i
	var x i
	var y, z j
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	Fn21362(m, l2, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+4))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if c < 0 {
		goto c
	}
	d = c
d:
	if d != 0 {
		goto e
	}
	k = Fn9646(m, l0, 9359917)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < t {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
b:
	m.G0 = b + 16
	return
e:
	z = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = z
	e = 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = s
	goto b
a:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
c:
	d = h
	goto d
}
func Fn21403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 8, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9755556
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
c:
	l = Fn28845(m, f, b, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return l
a:
	return 0
b:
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
d:
	o = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto f
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn21523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, l, x, y, z, c, A, g, C, n, E, k, G, o, K i
	var q, L, N, O, P, Q, r i
	var R f
	var e, s, t j
	_, _ = y, P
	w = m.G0
	d = w - 16
	m.G0 = d
	l = 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if x != l {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	y = Fn12334(m, l0, d+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	r = 0
d:
	m.G0 = d + 16
	return r
b:
	c = Fn9798(m, 136)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		r = l
		goto d
	}
	R = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	C = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(c))+44)) = n
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	E = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(E)
	*H(p.Add(a, v(u(c))+96)) = h(g)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	G = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if G&4096 != 0 {
		goto e
	}
	o = 3
f:
	*I(p.Add(a, v(u(c))+52)) = o
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = s
	K = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = L
	*I(p.Add(a, v(u(q))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = t
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = base.F64_promote_f32(R)
	*J(p.Add(a, v(u(c))+120)) = t
	*I(p.Add(a, u(c))) = 9950068
	N = 5
	*B(p.Add(a, v(u(c))+98)) = b(N)
	O = 513
	*H(p.Add(a, v(u(c))+103)) = h(O)
	*I(p.Add(a, v(u(c))+80)) = 19
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	P = Fn12334(m, l0, d+8)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	return 0
e:
	o = k
	goto f
}
func Fn21560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, e, C, D, E i
	var F j
	_ = s
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == c {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn20658(m, b, l1, 1, h, 128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	w = i(*B(p.Add(a, u(b))))
	if w&1 == 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	z = i(*B(p.Add(a, v(u(b))+2)))
	A = i(*B(p.Add(a, v(u(b))+1)))
	if A != 0 {
		goto e
	}
	e = 2
f:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 10214465, 1))))
	Fn20663(m, x, y, z, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
d:
	m.G0 = b + 16
	return o
a:
	return 0
c:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn10058(m, b)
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
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 3
	goto f
}
func Fn21958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, k, l, b, n, o, c, f, q, r, s, t, w, x, y i
	var z, g, A, B, C, D, E, h, F, G, H, J, K, d i
	e = 1
	j = Fn13023(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = e
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	b = l0 + 112
	n = Fn10068(m, l, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = e
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+112))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if f == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13056(m, c+56, f, q, s, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = K
	d = 0
c:
	return d
a:
	return 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 13 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+112))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1736, 4)))
	Fn13055(m, E+56, h, F-h, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, Q, e, ap, aq, j, ar, as, at, R, au, av, f, aw, c, g i
	var ax, q, ay, r, s, az, S, k, T, aA, aB, t, aC, U, w, x i
	var V, y, W, z, X, Y, Z, l, A, aa, C, D, ab, E, ac, F i
	var ad, ae, aD, aE, G, H, af, J, ag, K, ah, ai, L, N, aj, O i
	var ak, P, al, am, d, aF, aG, aH, an, aI, n, o, ao i
	h = -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Q == h {
		goto e
	}
	e = Q
f:
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 68, 4)))
	j = m.T0[aq].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if j == 134 {
		goto f
	}
	if j == 137 {
		goto h
	}
	if j != 0 {
		ao = j
		goto i
	}
	*I(p.Add(a, v(u(l0))+24)) = e
	n = e
	o = 0
d:
	*I(p.Add(a, v(u(l0))+36)) = n
	ao = o
i:
	return ao
e:
	n = h
	o = 137
	goto d
c:
	return 0
h:
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 72, 4)))
	R = m.T0[at].(func(*base.Module, i, i, i) i)(m, l0, e, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if R != 0 {
		n = h
		o = R
		goto d
	}
	av = *I(p.Add(a, v(u(l0))+12))
	f = av + 132
	aw = m.G0
	c = aw - 16
	g = e + 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(ax) <= u(g) {
		d = -1
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ay = *I(p.Add(a, u(f)))
	r = i(u(g) >> 5)
	s = ay + r<<2
	az = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = az
	S = 3
	k = i(u(g)>>(uint(S)%32)) & S
	if k == 0 {
		goto g
	}
	if k == 0 {
		goto g
	}
	base.MemoryFill(m, c+8, i(0), k)
g:
	T = c + 8 | k
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aB = aA & (i(255) << (uint(g&7) % 32))
	*B(p.Add(a, u(T))) = b(aB)
	t = *I(p.Add(a, v(u(c))+8))
	if s != q {
		goto j
	}
	aC = *I(p.Add(a, v(u(f))+8))
	U = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t & (aC ^ U)
	w = 0
	x = g&-32 + U
k:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+w)), 0, 1))))
	if V == 0 {
		goto l
	}
	y = 0
	W = x
m:
	z = 1
	X = W + z
	if i(u(V)>>(uint(y)%32))&z == 0 {
		y = y + z
		W = X
		goto m
	}
	d = X
a:
	aF = *I(p.Add(a, v(u(l0))+20))
	if u(aF) <= u(d) {
		goto e
	}
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 4)))
	an = m.T0[aH].(func(*base.Module, i, i, i) i)(m, l0, d, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if an == 0 {
		e = d
		goto f
	}
	n = h
	o = an
	goto d
b:
	d = -1
	goto a
j:
	if t != 0 {
		goto n
	}
	Z = s
	l = r<<5 | 31
o:
	A = Z + 4
	if u(q) <= u(A) {
		goto p
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aa == 0 {
		Z = A
		l = l + 32
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aa
	C = 0
	D = l
q:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+C)), 0, 1))))
	if ab == 0 {
		goto r
	}
	E = 0
	ac = D
s:
	F = 1
	ad = ac + F
	if i(u(ab)>>(uint(E)%32))&F == 0 {
		E = E + F
		ac = ad
		goto s
	}
	d = ad
	goto a
l:
	Y = w + 1
	if Y != 4 {
		w = Y
		x = x + 8
		goto k
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t
	L = 0
	N = r<<5 + -1
t:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+L)), 0, 1))))
	if aj == 0 {
		goto u
	}
	O = 0
	ak = N
v:
	P = 1
	al = ak + P
	if i(u(aj)>>(uint(O)%32))&P == 0 {
		O = O + P
		ak = al
		goto v
	}
	d = al
	goto a
p:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aE = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aD & (aE ^ -1)
	G = 0
	H = c + 12
w:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if af == 0 {
		goto x
	}
	J = 0
	ag = l - G
y:
	K = 1
	ah = ag + K
	if i(u(af)>>(uint(J)%32))&K == 0 {
		J = J + K
		ag = ah
		goto y
	}
	d = ah
	goto a
r:
	ae = C + 1
	if ae != 4 {
		C = ae
		D = D + 8
		goto q
	}
	goto b
x:
	ai = G + -8
	if ai != -32 {
		G = ai
		H = H + 1
		goto w
	}
	goto b
u:
	am = L + 1
	if am != 4 {
		L = am
		N = N + 8
		goto t
	}
	goto b
	goto b
}
func Fn23216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, n, o, q, r, g, s, t, w, h, x, j, k, y, z, A i
	var e, C, l, D, c, E, F, G, H, J, K, L, f i
	d = l0 + 12
	n = Fn16374(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		g = l2
		goto d
	}
	q = Fn16374(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	if l3 != 0 {
		j = l3
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	h = Fn52155(m, s, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		j = h
		goto b
	}
	return 0
a:
	return 0
b:
	k = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = Fn16375(m, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn11118(m, y, z+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4))) = e
	if e == 0 {
		f = k
		goto c
	}
	l = 0
	D = *I(p.Add(a, u(l4)))
	c = Fn11099(m, d, D, j, g, e+1, e, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		f = l
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = G
	H = i(*B(p.Add(a, v(u(l0))+104)))
	*B(p.Add(a, v(u(c))+136)) = b(H)
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 336, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, c, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = c
c:
	return f
}
func Fn23544(m *base.Module, l0 int32) {
	a := m.M
	var h, b, k, l, c, n, o, q, d, r, s, t, f i
	var e, g j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = Fn23494(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+8)) = k
	e = *J(p.Add(a, v(u(l0))+16))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if base.I32_wrap_i64(j(v(e)>>9))&1073741823 == f {
		g = e
		goto d
	}
	g = base.I64_extend_i32_u(f&1073741823)<<9 | e&-4947802324481
d:
	*I(p.Add(a, v(u(l0))+28)) = 0
	*J(p.Add(a, v(u(l0))+16)) = g&-19791209299977 | 17592186044416
	m.G0 = b + 16
	return
a:
	return
}
func Fn24359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, e, l, f, n, o i
	var q, g, d j
	c = Fn11999(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	l = 8
	*B(p.Add(a, v(u(c))+98)) = b(l)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(e)
	q = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	g = q * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		f = -1
	} else {
		f = base.I32_wrap_i64(g)
	}
	*I(p.Add(a, v(u(c))+80)) = f
	if l3 == 0 {
	} else {
		n = 1
		*B(p.Add(a, v(u(c))+160)) = b(n)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = 12884901889
	*I(p.Add(a, v(u(c))+204)) = 15060140
	o = 256
	*H(p.Add(a, v(u(c))+172)) = h(o)
	*J(p.Add(a, v(u(c))+164)) = 281474976710656
	*I(p.Add(a, u(c))) = 9750204
	d = 0
	*J(p.Add(a, v(u(c))+180)) = d
	*I(p.Add(a, v(u(c))+136)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+188)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 8))) = d
	return c
}
func Fn25362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, f, c, d, b, n, o, h, q, r, s, t, w, x, y, z i
	var A, C, D, E, j, e, k, l i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4344, 4)))
	if g != 0 {
		goto d
	}
	l = 0
e:
	return l
d:
	f = g
	c = 0
f:
	if l1 == 0 {
		e = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	b = l1
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if n == 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if o == 0 {
		goto b
	}
h:
	h = *I(p.Add(a, v(u(b))+12))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if q == 0 {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, 15078284, r, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto b
	}
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = *I(p.Add(a, v(u(b))+16))
	A = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, 15078284, y, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		goto j
	}
b:
	j = *I(p.Add(a, u(b)))
	if j != 0 {
		b = j
		goto g
	}
	e = c
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if k != 0 {
		f = k
		c = e
		goto f
	}
	l = e
	goto e
j:
	*I(p.Add(a, u(d))) = c
	e = d
	goto a
c:
	return 0
}
func Fn25503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, d, k, e, l, n, o, b, q, r, s, f i
	g = m.G0
	if l1 == 0 {
		f = 1
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(k-e) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
c:
	if b != 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
	return 1
a:
	return f
b:
	l = Fn52150(m, d, 8)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto c
	}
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
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = s + 1
	f = 0
	goto a
}
func Fn25507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, h, j, k, l, n, o, q, r, f, s, t, w, x i
	var c, y, z, A, C, D, g, E, F, G i
	_, _ = w, C
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(d))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != l0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 672, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = -4
	if u(f) < u(q+f) {
		goto b
	}
c:
	s = *I(p.Add(a, v(u(l0))+352))
	if s == 0 {
		goto b
	}
	t = i(*B(p.Add(a, v(u(l0))+499)))
	if t&1 != 0 {
		goto b
	}
	w = Fn28764(m, l2, 1511911, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+356))
	if c == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 220, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn9813(m, l2, 44)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	g = *I(p.Add(a, v(u(l0))+352))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 220, 4)))
	m.T0[F].(func(*base.Module, i, i, i, i))(m, g, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn26386(m *base.Module) {
	a := m.M
	var c, d, e, f i
	_ = e
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17905976, 4))) = 17905972
	*I(p.Add(a, k[1])) = 17905976
	*I(p.Add(a, base.MemoryEA(m, 0, 17905988, 4))) = 17905984
	*I(p.Add(a, k[2])) = 17905988
	*J(p.Add(a, base.MemoryEA(m, 0, 17906072, 8))) = 0
	*J(p.Add(a, k[3])) = 2199023256064
	d = 18399584
	*I(p.Add(a, k[4])) = d
	*I(p.Add(a, k[5])) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 17906084, 4))) = 4192
	*I(p.Add(a, k[6])) = c
	*I(p.Add(a, k[7])) = c
	*I(p.Add(a, k[8])) = c
	*B(p.Add(a, k[9])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 17906088, 4))) = c
	e = Fn9255(m, 14973, c, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn26500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, K, f, g, L, z, N, d, k, O, P, Q, l, A, R i
	var n, c, C, D, E, S, h, j, T, F, U, e, o, V, W, X i
	var q, G, Y, r, s, Z, t, H, aa, w, J i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == y {
		goto g
	}
	K = *I(p.Add(a, u(l0)))
	f = x
	g = K
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+L<<(uint(z)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(N+f&255<<(uint(z)%32))), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if k == 0 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1688, 1))))
	if O != 0 {
		goto a
	}
	if l1 != 0 {
		goto i
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 1))))
	if P != 1 {
		goto j
	}
i:
	Q = 1
	*B(p.Add(a, v(u(k))+1688)) = b(Q)
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if l == 0 {
		w = g
		goto b
	}
	if l1 == 0 {
		goto k
	}
	n = 1
	c = l
c:
	C = n & 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if D == E {
		goto l
	}
	S = *I(p.Add(a, u(c)))
	h = D
	j = S
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	F = 2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j+T<<(uint(F)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(U+h&255<<(uint(F)%32))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if o == 0 {
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1688, 1))))
	if V != 0 {
		goto d
	}
	if C != 0 {
		goto n
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 472, 1))))
	if W != 1 {
		goto o
	}
n:
	X = 1
	*B(p.Add(a, v(u(o))+1688)) = b(X)
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if q == 0 {
		t = j
		goto e
	}
	if C == 0 {
		goto p
	}
	r = 1
	s = q
f:
	Fn26500(m, s, r&1)
	a = m.M
	Z = *I(p.Add(a, u(c)))
	t = Z
e:
	H = h + 1
	if E != H {
		h = H
		j = t
		goto m
	}
l:
	aa = *I(p.Add(a, u(l0)))
	w = aa
b:
	J = f + 1
	if y != J {
		f = J
		g = w
		goto h
	}
g:
	return
k:
	R = i(*B(p.Add(a, v(u(d))+472)))
	n = R
	c = l
	goto c
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if A == 0 {
		w = g
		goto b
	}
	n = 0
	c = A
	goto c
p:
	Y = i(*B(p.Add(a, v(u(e))+472)))
	r = Y
	s = q
	goto f
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if G == 0 {
		t = j
		goto e
	}
	r = 0
	s = G
	goto f
}
func Fn26869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, e, s, t, w, x, y, z, A, f, C, g, D, h, E i
	var F, G, c, l, H, K, L, d, N, O, P, n, Q, o, q i
	var R, S, T j
	_, _, _ = F, G, Q
	r = m.G0
	b = r - 1056
	m.G0 = b
	e = l1 + 2024
	base.MemoryCopy(m, b, e, i(1056))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3084, 4))) = b
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		f = 1
		goto b
	}
	z = Fn26689(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
	*I(p.Add(a, v(u(l1))+v(k[10]))) = C & -49
	g = 17820884
	D = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if D&15 != 0 {
		goto c
	}
	h = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if E == h {
		goto d
	}
c:
	F = Fn9547(m, g, 0)
	a = m.M
d:
	G = 17704448
	c = 0
e:
	o = c + i(k[11])
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 8)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(o))) = R - S + T
	l = c + 8
	if l != 392 {
		c = l
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 392, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 392, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 17704448, 392, 4)))
	*I(p.Add(a, k[12])) = H - K + L
	d = 0
f:
	q = d + i(k[13])
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1+2420+d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+396+d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = N - O + P
	n = d + 4
	if n != 640 {
		d = n
		goto f
	}
	base.MemoryCopy(m, e, b, i(1056))
	*I(p.Add(a, v(u(l1))+3084)) = 0
	Q = Fn9550(m, 17820884)
	a = m.M
	m.G0 = b + 1056
	return f
a:
	return 0
}
func Fn27138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, e, t, f, b, g, w, h, j, x, y, c, z, k, l, n i
	var A, d, B, o, C, q, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 364, 4)))
	if e == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		f = e
		b = t
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
			*I(p.Add(a, v(u(g))+100)) = w & -1048577
			h = f + -1
			if h != 0 {
				f = h
				b = b + 4
				continue
			}
			break
			break
		}
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if j == 0 {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		y = *I(p.Add(a, v(u(l0))+12))
		c = 0
		for {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(x+c<<2)), 0, 4)))
			k = y + z*112
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
			if l == 0 {
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
				A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
				d = n
				for {
					B = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 2))))
					o = *I(p.Add(a, base.MemoryEA(m, v(u(A+B<<2)), 0, 4)))
					C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
					*I(p.Add(a, v(u(o))+100)) = C | 1048576
					q = d + 24
					if u(q) < u(n+l*24) {
						d = q
						continue
					}
					break
					break
				}
			}
			r = c + 1
			if r != j {
				c = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn27208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, t, w, x, y, z, g, A, c i
	var C, f, D, d i
	var h j
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	o = Fn26993(m, l0, 0, k, l, i(u(n&4096)>>12))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = Fn28316(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	t = Fn28312(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(y)
	z = i(*B(p.Add(a, v(u(l1))+193)))
	if z&16 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(C+-3) < 2 {
		d = 0
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = h
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = h
	d = f
b:
	return d
a:
	return 0
}
func Fn27213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, t, w, x, y, z, g, A, c i
	var C, f, D, d i
	var h j
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	o = Fn26993(m, l0, 0, k, l, i(u(n&4096)>>12))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = Fn28316(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	t = Fn28312(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(y)
	z = i(*B(p.Add(a, v(u(l1))+193)))
	if z&16 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(C+-3) < 2 {
		d = 0
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = h
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = h
	d = f
b:
	return d
a:
	return 0
}
func Fn27217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, t, w, x, y, z, g, A, c i
	var C, f, D, d i
	var h j
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	o = Fn26993(m, l0, 0, k, l, i(u(n&4096)>>12))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = Fn28316(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	t = Fn28312(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(y)
	z = i(*B(p.Add(a, v(u(l1))+193)))
	if z&16 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(C+-3) < 2 {
		d = 0
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = h
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = h
	d = f
b:
	return d
a:
	return 0
}
func Fn27224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, t, w, x, y, z, g, A, c i
	var C, f, D, d i
	var h j
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	o = Fn26993(m, l0, 0, k, l, i(u(n&4096)>>12))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = Fn28316(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	t = Fn28312(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(y)
	z = i(*B(p.Add(a, v(u(l1))+193)))
	if z&16 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(C+-3) < 2 {
		d = 0
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = h
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = h
	d = f
b:
	return d
a:
	return 0
}
func Fn27226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, t, w, x, y, z, g, A, c i
	var C, f, D, d i
	var h j
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	o = Fn26993(m, l0, 0, k, l, i(u(n&4096)>>12))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = Fn28316(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	t = Fn28312(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(y)
	z = i(*B(p.Add(a, v(u(l1))+193)))
	if z&16 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(C+-3) < 2 {
		d = 0
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = h
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = h
	d = f
b:
	return d
a:
	return 0
}
func Fn27613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var s, t, w, e, c, x, f, g, h, j, y, l, n, o, d, z i
	var q, r i
	_ = s
	s = 17902200
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	e = 2
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = l14
	*I(p.Add(a, v(u(l0))+128)) = l13
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l12
	*I(p.Add(a, v(u(l0))+116)) = l4
	*I(p.Add(a, v(u(l0))+112)) = l10
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = l11
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	x = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = x
	f = 56
	base.MemoryFill(m, l0+f, i(0), f)
	*I(p.Add(a, v(u(l0))+68)) = w
	*I(p.Add(a, v(u(l0))+48)) = l2
	*I(p.Add(a, v(u(l0))+44)) = t
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = base.I64_extend_i32_u(l8)
	*I(p.Add(a, v(u(l0))+52)) = l4 + 17709728
	g = 0
	*B(p.Add(a, v(u(l0))+689)) = b(g)
	*B(p.Add(a, v(u(l0))+656)) = b(g)
	h = l0 + 140
	base.MemoryFill(m, h, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = h
	j = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if j == 0 {
		*I(p.Add(a, k[14])) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = l0
	}
	*I(p.Add(a, k[15])) = l0
	*I(p.Add(a, v(u(l0))+100)) = l9
	*I(p.Add(a, v(u(l0))+64)) = 4
	*I(p.Add(a, u(l0))) = 10826064
	y = base.I32_rem_u_s(l7, l9)
	*J(p.Add(a, v(u(l0))+88)) = base.I64_extend_i32_u(l7 - y)
	l = 255
	n = base.I32_rem_u_s(l6&l, l9&l)
	if n != 0 {
		o = l9 - n
	} else {
		o = 0
	}
	*J(p.Add(a, v(u(l0))+80)) = base.I64_extend_i32_u(o + l6)
	d = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, v(u(l0))+28))
	q = z & 1023
	if q == 2 {
		r = d + 17706392
	} else {
		r = 0
	}
	*I(p.Add(a, v(u(l0))+56)) = r
	if q != 2 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 4))) = l7
	}
	if d < 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 17709728, 4))) = l8
	}
	return l0
}
func Fn28066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, c, q, g, r, s, h, k, l, d, t, e i
	var w j
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != 0 {
		goto c
	}
	e = 0
a:
	m.G0 = b + 16
	return e
c:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901604, 4)))
	c = Fn52209(m, o, f, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		e = 1
		goto a
	}
	*I(p.Add(a, u(b))) = c
	g = b + 4
	Fn28067(m, b+8, l0, g, g, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	l = *I(p.Add(a, u(b)))
	d = 0
	*I(p.Add(a, u(b))) = d
	if l == d {
		goto e
	}
	Fn9058(m, l)
	a = m.M
e:
	t = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = c
	e = d
	goto a
b:
	return 0
d:
	s = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = 0
	*I(p.Add(a, u(b))) = k
	if h == k {
		goto f
	}
	Fn9058(m, h)
	a = m.M
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
}
func Fn28469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, k, l, n, c, o, q, r, s, d, t, w i
	var x i
	var y j
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if g == f {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10833184
	*I(p.Add(a, v(u(b))+8)) = 15932
	*I(p.Add(a, u(b))) = l2
	h = Fn28468(m, l1+6912, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(b))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if d == 0 {
		goto a
	}
	t = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
a:
	m.G0 = b + 16
	return
d:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if c == 0 {
		goto f
	}
	o = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
b:
	return
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, j, k, e, d, f, l, n, g, o, q, r, s, t, c i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = Fn28608(m, l0, 0, b+11, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 1 {
		c = 1
		goto a
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4))) = e
	d = 0
	if e == -1 {
		c = d
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+16))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l == 0 {
		goto c
	}
	n = i(*B(p.Add(a, v(u(b))+11)))
	if n&1 != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	if g&512 == 0 {
		c = d
		goto a
	}
	if g&16777216 == 0 {
		goto e
	}
	Fn28604(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 16
	return c
b:
	return 0
f:
	c = 1
	goto a
c:
	s = Fn28608(m, l0, 0, b+11, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 1 {
		goto d
	}
	goto f
e:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = q
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = r
	c = d
	goto a
}
func Fn28705(m *base.Module) {
	a := m.M
	var g, x, y, d, h, c, z, l, A, C, D, n, o, e, E, q i
	var r, s, F, f, t, G i
	var w j
	_, _, _ = A, E, G
	g = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18366772, 1))))
	if x == g {
		goto a
	}
	y = m.G4
	d = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 18366752, 4)))
	if h == 0 {
		goto c
	}
	c = h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	if l == 0 {
		goto e
	}
	A = m.T0[l].(func(*base.Module) i)(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
e:
	D = *I(p.Add(a, v(u(c))+4))
	if D == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 52
g:
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto d
	}
c:
	o = d + 1
	if o != 5 {
		d = o
		goto b
	}
	e = 0
	w = 0
	*J(p.Add(a, k[17])) = w
	*J(p.Add(a, k[18])) = w
	*I(p.Add(a, k[19])) = e
	*B(p.Add(a, k[20])) = b(e)
	E = 18366704
	q = *I(p.Add(a, base.MemoryEA(m, 18366704, 0, 4)))
	if q == e {
		goto h
	}
	r = 0
	*I(p.Add(a, k[21])) = r
	*I(p.Add(a, base.MemoryEA(m, 18366704, 24, 4))) = r
	s = 18399584
	*I(p.Add(a, k[22])) = s
	*I(p.Add(a, k[23])) = s
	F = *I(p.Add(a, k[24]))
	*I(p.Add(a, k[25])) = F
	f = q
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if t != 0 {
		f = t
		goto i
	}
h:
	G = *I(p.Add(a, base.MemoryEA(m, 18366776, 0, 4)))
a:
	return
f:
	return
}
func Fn28764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, f, j, k, l, g, d, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, b i
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2 == e {
		b = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	if u(j) < 2 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	g = l * l2
	d = Fn28751(m, l0, k+g, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	s = Fn65624(m, o+q, g, r, l1, l2, 15078284, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s + w
	b = d
a:
	m.G0 = c + 16
	return b
c:
	x = *I(p.Add(a, v(u(l0))+4))
	y = Fn28752(m, l0, x+l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		b = 1
		goto a
	}
	if l2 == 0 {
		goto d
	}
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, A+B, l1, l2)
d:
	C = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = C + l2
	b = 0
	goto a
b:
	return 0
}
func Fn28810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, q, r, s, t, L, N, b, c, g, h, k, l, w, x i
	var y, z, A, e, C, E, n i
	var F, G j
	var H, K d
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if f == o {
		goto d
	}
	if u(f) < u(o) {
		goto e
	}
	q = 1
f:
	return q
d:
	switch f + -2 {
	case 0:
		goto a
	case 1, 2:
		goto g
	case 3:
		goto h
	case 4, 5, 6:
		n = 0
		goto b
	case 7:
		goto i
	default:
	}
j:
	n = -1
b:
	return n
e:
	q = -1
	goto f
h:
	H = *D(p.Add(a, u(l0)))
	K = *D(p.Add(a, u(l1)))
	if base.F64_lt(H, K) != 0 {
		goto k
	}
	C = 1
l:
	if base.F64_eq(H, K) != 0 {
		goto m
	}
	E = C
n:
	return E
g:
	F = *J(p.Add(a, u(l0)))
	G = *J(p.Add(a, u(l1)))
	return base.B2i32(G < F) - base.B2i32(F < G)
a:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, v(u(l1))+12))
	c = *I(p.Add(a, v(u(l0))+12))
	if u(b) < u(c) {
		goto o
	}
	g = c
p:
	h = 0
	if g == h {
		e = h
		goto c
	}
	k = L
	l = N
	w = g
q:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if x != y {
		goto r
	}
	z = 1
	A = w + -1
	if A != 0 {
		k = k + z
		l = l + z
		w = A
		goto q
	}
	e = h
c:
	if e != 0 {
		n = e
		goto b
	}
	if u(c) < u(b) {
		goto j
	}
	return base.B2i32(c != b)
i:
	r = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, v(u(l1))+16))
	if r == s {
		goto a
	}
	if r < s {
		goto s
	}
	t = 1
t:
	return t
s:
	t = -1
	goto t
o:
	g = b
	goto p
r:
	e = x - y
	goto c
k:
	C = -1
	goto l
m:
	E = 0
	goto n
}
func Fn28911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, k, e, g, y, l, n, z, A, C, D, h, d, E, F i
	var o, q, f, r, s, t, w i
	var G, H, K j
	_ = F
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 9, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 10, 1))) = b(x)
	c = *I(p.Add(a, v(u(l3))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if e < 0 {
		goto a
	}
	g = e
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if -1 < e {
		goto c
	}
	l = y
d:
	if g != l {
		h = k
		d = e
		goto e
	}
	n = 1
	z = Fn28909(m, c, g<<(uint(n)%32))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if z != 0 {
		w = n
		goto g
	}
	C = *I(p.Add(a, v(u(c))+12))
	D = *I(p.Add(a, v(u(c))+4))
	h = C
	d = D
e:
	E = *I(p.Add(a, v(u(c))+8))
	F = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	o = c + 8
i:
	if d < 0 {
		goto j
	}
	q = d
k:
	f = o + q<<5
	if d < 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+4)) = d + 1
m:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = G
	r = 16
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 8))) = H
	s = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 8))) = K
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))) = b(t)
	w = t
g:
	return w
a:
	g = k
	goto b
c:
	l = 16
	goto d
f:
	return 0
h:
	o = E
	goto i
j:
	q = h
	goto k
l:
	*I(p.Add(a, v(u(c))+12)) = h + 1
	goto m
}
func Fn29076(m *base.Module, l0 int32) int32 {
	a := m.M
	var c j
	var e, d, f, g, k i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	*J(p.Add(a, v(u(l0))+16)) = 1099511628032
	e = 18399584
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+8)) = e
	d = 0
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = d
	*I(p.Add(a, v(u(l0))+36)) = 4192
	*J(p.Add(a, v(u(l0))+44)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = c
	*J(p.Add(a, v(u(l0))+72)) = 4294967297
	*I(p.Add(a, u(l0))) = 10839732
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 1))) = b(d)
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18367196, 4)))
	*I(p.Add(a, v(u(l0))+40)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = d
	*B(p.Add(a, v(u(l0))+140)) = b(d)
	*J(p.Add(a, v(u(l0))+128)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+122)) = b(g)
	k = 257
	*H(p.Add(a, v(u(l0))+120)) = h(k)
	return l0
}
func Fn29107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, k, c, l, d, f, n, e, z, A, g, h, o, q i
	var B, C, D, E, r, F, s i
	var t, w j
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	k = *I(p.Add(a, v(u(l0))+80))
	if y == k {
		goto a
	}
	c = l0 + 80
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = 0
	d = l
	f = l
	n = k
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = w
	*J(p.Add(a, v(u(b))+16)) = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 4)))
	*J(p.Add(a, v(u(b))+8)) = w
	*J(p.Add(a, u(b))) = t
	z = Fn29088(m, b+8, b, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = *I(p.Add(a, u(c)))
	o = (g-h)>>2 + -1
	if d != o {
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = g + -4
f:
	if e == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	r = d + 1
	F = *I(p.Add(a, v(u(l0))+84))
	s = *I(p.Add(a, v(u(l0))+80))
	if u(r) < u((F-s)>>2) {
		d = r
		f = f + 4
		n = s
		goto c
	}
	goto a
b:
	return
e:
	*I(p.Add(a, v(u(c))+4)) = g + -4
	q = 2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h+o<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d<<(uint(q)%32))), 0, 4))) = B
	Fn29110(m, c, d)
	a = m.M
	goto f
}
func Fn29132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, q, e, r, s, f, t, w, x, y, z, g, h, A, j i
	var c, k, C, D, E, F, G, l, d, n, H, J, K i
	_, _ = D, J
	o = m.G0
	b = o - 32
	m.G0 = b
	q = base.AtomicLoad32_8u(m, i(0), i(18367221))
	if q == 1 {
		goto b
	}
	e = 0
	r = 1
	base.AtomicStore32_8(m, e, i(18367221), r)
	s = base.AtomicLoad32_8u(m, e, i(18367222))
	if s != 0 {
		goto c
	}
	Fn29133(m, l0, l1)
	a = m.M
c:
	f = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18367212), 4)))))
	if t == f {
		goto d
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18367212), 4)))))
	m.T0[w].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708377, 1))))
	if z&1 == y {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 1571424
	g = 16
	h = b + g
	A = m.G0
	j = 528
	c = A - j
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	k = c + g
	C = Fn52292(m, k, 512, 202486, h)
	a = m.M
	D = Fn9108(m, 2, k, C)
	a = m.M
	m.G0 = c + j
	Fn52289(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	Fn9074(m, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	G = m.G0
	l = 528
	d = G - l
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	n = d + 16
	H = Fn52292(m, n, 512, 1570492, b)
	a = m.M
	J = Fn9108(m, 2, n, H)
	a = m.M
	m.G0 = d + l
	Fn9074(m, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn29146(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, h, j, d, k, e, l, n, o, q, r, s, t i
	_, _, _, _ = h, n, r, t
	f = m.G0
	b = f - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if c == 0 {
		goto a
	}
	h = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	base.MemoryFill(m, b, i(0), i(52))
	d = 18367284
	k = i(*B(p.Add(a, base.MemoryEA(m, 18367284, 0, 1))))
	if k&15 != 0 {
		goto c
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto d
	}
c:
	n = Fn9547(m, d, 0)
	a = m.M
d:
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*I(p.Add(a, v(u(b))+56)) = 16119
	r = Fn26360(m, q, b+56, 5, 8, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		base.MemoryCopy(m, i(18367232), b, i(52))
		t = Fn9550(m, 18367284)
		a = m.M
		m.G0 = b + 64
		return 0
	}
b:
	return 0
}
func Fn30290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, k, C, l, E, r, F, s, f, G, c, H, K, g, t i
	var n, o, L, e, N, O, P, Q, h, w i
	var R, S, x, y, z, T, A, j, U, V, q, W, X, Y d
	B = m.G0
	b = B - 64
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = S
	k = 16
	C = m.G0
	l = C - k
	m.G0 = l
	E = Fn29441(m, b+40, b+k, l+15)
	a = m.M
	m.G0 = l + k
	if E != 0 {
		w = 0
		goto d
	}
	r = 10841392
	*I(p.Add(a, v(u(b))+40)) = r
	*I(p.Add(a, v(u(b))+16)) = r
	x = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = x
	y = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+48)) = y
	*D(p.Add(a, v(u(b))+32)) = x
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto e
	}
	z = d(-0.017453292519943295)
f:
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(y, z)
	s = 8
	f = b + s
	G = m.G0
	c = G - 16
	m.G0 = c
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(T)
	*J(p.Add(a, u(c))) = 4614256656552045848
	H = Fn29370(m, c+s, c)
	a = m.M
	if H != 0 {
		q = d(3.141592653589793)
		goto a
	}
	A = d(3.141592653589793)
	j = *D(p.Add(a, u(f)))
	if base.F64_gt(j, A) == 0 {
		goto g
	}
	U = Fn11973(m, base.F64_add(j, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(f))) = base.F64_add(U, d(-3.141592653589793))
	*J(p.Add(a, v(u(c))+8)) = -4609115380302729960
	K = Fn29370(m, f, c+8)
	a = m.M
	if K != 0 {
		q = A
		goto a
	}
c:
	m.G0 = c + 16
	W = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(b))+24)) = W
	g = b + 40
	t = 16
	n = b + t
	o = 0
	L = m.G0
	e = L - t
	m.G0 = e
	N = Fn30294(m, l1, g)
	a = m.M
	if N != 0 {
		h = o
		goto b
	}
	O = Fn30294(m, l1, n)
	a = m.M
	if O != 0 {
		h = o
		goto b
	}
	P = Fn29296(m, g, n)
	a = m.M
	if P != 0 {
		h = o
		goto b
	}
	X = Fn30295(m, g, l1, l0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = X
	Y = Fn30095(m, g, n, l0)
	a = m.M
	*D(p.Add(a, u(e))) = Y
	Q = Fn30049(m, e+8, e)
	a = m.M
	h = Q
b:
	m.G0 = e + 16
	w = h
d:
	m.G0 = b + 64
	return w
e:
	z = d(0.017453292519943295)
	goto f
a:
	*D(p.Add(a, u(f))) = q
	goto c
g:
	if base.F64_lt(j, d(-3.141592653589793)) == 0 {
		goto c
	}
	V = Fn11973(m, base.F64_add(j, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	q = base.F64_add(V, d(3.141592653589793))
	goto a
}
func Fn30301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, k, C, l, E, r, F, s, f, G, c, H, K, g, t i
	var n, o, L, e, N, O, P, Q, h, w i
	var R, S, x, y, z, T, A, j, U, V, q, W, X, Y d
	B = m.G0
	b = B - 64
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = S
	k = 16
	C = m.G0
	l = C - k
	m.G0 = l
	E = Fn29441(m, b+40, b+k, l+15)
	a = m.M
	m.G0 = l + k
	if E != 0 {
		w = 0
		goto d
	}
	r = 10841392
	*I(p.Add(a, v(u(b))+40)) = r
	*I(p.Add(a, v(u(b))+16)) = r
	x = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = x
	y = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+48)) = y
	*D(p.Add(a, v(u(b))+32)) = x
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto e
	}
	z = d(-0.017453292519943295)
f:
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(y, z)
	s = 8
	f = b + s
	G = m.G0
	c = G - 16
	m.G0 = c
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(T)
	*J(p.Add(a, u(c))) = 4614256656552045848
	H = Fn29370(m, c+s, c)
	a = m.M
	if H != 0 {
		q = d(3.141592653589793)
		goto a
	}
	A = d(3.141592653589793)
	j = *D(p.Add(a, u(f)))
	if base.F64_gt(j, A) == 0 {
		goto g
	}
	U = Fn11973(m, base.F64_add(j, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(f))) = base.F64_add(U, d(-3.141592653589793))
	*J(p.Add(a, v(u(c))+8)) = -4609115380302729960
	K = Fn29370(m, f, c+8)
	a = m.M
	if K != 0 {
		q = A
		goto a
	}
c:
	m.G0 = c + 16
	W = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(b))+24)) = W
	g = b + 40
	t = 16
	n = b + t
	o = 0
	L = m.G0
	e = L - t
	m.G0 = e
	N = Fn29296(m, l1, g)
	a = m.M
	if N != 0 {
		h = o
		goto b
	}
	O = Fn29296(m, l1, n)
	a = m.M
	if O != 0 {
		h = o
		goto b
	}
	P = Fn29296(m, g, n)
	a = m.M
	if P != 0 {
		h = o
		goto b
	}
	X = Fn30095(m, g, l1, l0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = X
	Y = Fn30095(m, g, n, l0)
	a = m.M
	*D(p.Add(a, u(e))) = Y
	Q = Fn30049(m, e+8, e)
	a = m.M
	h = Q
b:
	m.G0 = e + 16
	w = h
d:
	m.G0 = b + 64
	return w
e:
	z = d(0.017453292519943295)
	goto f
a:
	*D(p.Add(a, u(f))) = q
	goto c
g:
	if base.F64_lt(j, d(-3.141592653589793)) == 0 {
		goto c
	}
	V = Fn11973(m, base.F64_add(j, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	q = base.F64_add(V, d(3.141592653589793))
	goto a
}
func Fn30424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, r, s, t, c, w, e, x, y, z i
	var A, B, C, E, F, G, H, h, f, J, K, L, g i
	var N, O, P, Q d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = N
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = O
	c = 16
	w = m.G0
	e = w - c
	m.G0 = e
	x = Fn29441(m, b+24, b+c, e+15)
	a = m.M
	m.G0 = e + c
	if x == 0 {
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = P
	C = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*D(p.Add(a, u(b))) = Q
	H = m.G0
	h = 16
	f = H - h
	m.G0 = f
	J = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + h
	if J == 0 {
		g = 0
		goto b
	}
	K = Fn30425(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
b:
	m.G0 = b + 32
	return g
a:
	return 0
c:
	g = 0
	goto b
}
func Fn30426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, r, s, t, c, w, e, x, y, z i
	var A, B, C, E, F, G, H, h, f, J, K, L, g i
	var N, O, P, Q d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = N
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = O
	c = 16
	w = m.G0
	e = w - c
	m.G0 = e
	x = Fn29441(m, b+24, b+c, e+15)
	a = m.M
	m.G0 = e + c
	if x == 0 {
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = P
	C = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*D(p.Add(a, u(b))) = Q
	H = m.G0
	h = 16
	f = H - h
	m.G0 = f
	J = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + h
	if J == 0 {
		g = 0
		goto b
	}
	K = Fn30427(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
b:
	m.G0 = b + 32
	return g
a:
	return 0
c:
	g = 0
	goto b
}
func Fn30992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, g, c, z, aj, ak, al, A, am, an, ao, ap, aq, ar, B i
	var C, D, E, F, as, at, au, r, av, d, h, G, k, H, K, L i
	var N, O, P, Q, R, S, aw, ax, ay, s, az, e, l, T, n, U i
	var V, W, X, Y, Z, aa, ab, ac, aA, aB, aC, t, aD, f, o, ad i
	var q, ae, af, ag, ah i
	var w, x, y, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	var aR, aS, aT, aU, aV j
	ai = m.G0
	b = ai - 48
	m.G0 = b
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = y
	*J(p.Add(a, v(u(b))+16)) = w
	*J(p.Add(a, u(b))) = x
	*J(p.Add(a, v(u(b))+32)) = y
	*J(p.Add(a, v(u(b))+24)) = x
	g = b + 16
	c = b + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ak = Fn30988(m, l4, z, aj)
	a = m.M
	al = *I(p.Add(a, v(u(b))+4))
	A = Fn30988(m, l4, al, z)
	a = m.M
	if ak != 0 {
		goto g
	}
	if A == 0 {
		goto a
	}
	Fn30989(m, c, b)
	a = m.M
	am = *I(p.Add(a, v(u(c))+4))
	an = *I(p.Add(a, v(u(g))+4))
	ao = Fn30988(m, l4, am, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	Fn30989(m, g, c)
	a = m.M
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	C = base.I32_wrap_i64(j(v(x) >> 32))
	D = 44
	E = B + D
	F = C + D
	as = Fn29683(m, E, F)
	a = m.M
	if as == 0 {
		goto h
	}
	r = 1
c:
	if r == 0 {
		goto d
	}
	av = m.G0
	d = av - 176
	m.G0 = d
	h = *I(p.Add(a, v(u(l3))+4))
	G = d + 168
	k = *I(p.Add(a, v(u(l2))+4))
	H = k + 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = aF
	K = k + 24
	base.MemoryCopy(m, d+8, K, i(144))
	L = h + 16
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(H))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(k))+8)) = aH
	N = h + 24
	base.MemoryCopy(m, K, N, i(144))
	aI = *J(p.Add(a, u(G)))
	*J(p.Add(a, u(L))) = aI
	aJ = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(h))+8)) = aJ
	base.MemoryCopy(m, N, d+8, i(144))
	m.G0 = d + 176
	O = *I(p.Add(a, v(u(l2))+4))
	P = base.I32_wrap_i64(j(v(y) >> 32))
	Q = 44
	R = O + Q
	S = P + Q
	aw = Fn29683(m, R, S)
	a = m.M
	if aw == 0 {
		goto i
	}
	s = 1
e:
	if s == 0 {
		goto d
	}
	az = m.G0
	e = az - 176
	m.G0 = e
	l = *I(p.Add(a, v(u(l2))+4))
	T = e + 168
	n = *I(p.Add(a, v(u(l1))+4))
	U = n + 16
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = aL
	V = n + 24
	base.MemoryCopy(m, e+8, V, i(144))
	W = l + 16
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(U))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(n))+8)) = aN
	X = l + 24
	base.MemoryCopy(m, V, X, i(144))
	aO = *J(p.Add(a, u(T)))
	*J(p.Add(a, u(W))) = aO
	aP = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(l))+8)) = aP
	base.MemoryCopy(m, X, e+8, i(144))
	m.G0 = e + 176
	Y = *I(p.Add(a, v(u(l1))+4))
	Z = base.I32_wrap_i64(j(v(w) >> 32))
	aa = 44
	ab = Y + aa
	ac = Z + aa
	aA = Fn29683(m, ab, ac)
	a = m.M
	if aA == 0 {
		goto j
	}
	t = 1
f:
	if t != 0 {
		aD = m.G0
		f = aD - 176
		m.G0 = f
		o = *I(p.Add(a, v(u(l1))+4))
		ad = f + 168
		q = *I(p.Add(a, v(u(l0))+4))
		ae = q + 16
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = aQ
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = aR
		af = q + 24
		base.MemoryCopy(m, f+8, af, i(144))
		ag = o + 16
		aS = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
		*J(p.Add(a, u(ae))) = aS
		aT = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
		*J(p.Add(a, v(u(q))+8)) = aT
		ah = o + 24
		base.MemoryCopy(m, af, ah, i(144))
		aU = *J(p.Add(a, u(ad)))
		*J(p.Add(a, u(ag))) = aU
		aV = *J(p.Add(a, v(u(f))+160))
		*J(p.Add(a, v(u(o))+8)) = aV
		base.MemoryCopy(m, ah, f+8, i(144))
		m.G0 = f + 176
	}
d:
	m.G0 = b + 48
	return
a:
	goto b
g:
	if A != 0 {
		Fn30989(m, g, b)
		a = m.M
		goto b
	}
	Fn30989(m, g, c)
	a = m.M
	ap = *I(p.Add(a, v(u(b))+4))
	aq = *I(p.Add(a, v(u(c))+4))
	ar = Fn30988(m, l4, ap, aq)
	a = m.M
	if ar == 0 {
		goto a
	}
	Fn30989(m, c, b)
	a = m.M
	goto a
h:
	at = Fn29684(m, E, F)
	a = m.M
	if at == 0 {
		r = 0
		goto c
	}
	au = Fn31003(m, B, C)
	a = m.M
	r = au
	goto c
i:
	ax = Fn29684(m, R, S)
	a = m.M
	if ax == 0 {
		s = 0
		goto e
	}
	ay = Fn31003(m, O, P)
	a = m.M
	s = ay
	goto e
j:
	aB = Fn29684(m, ab, ac)
	a = m.M
	if aB == 0 {
		t = 0
		goto f
	}
	aC = Fn31003(m, Y, Z)
	a = m.M
	t = aC
	goto f
}
func Fn31081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn31563(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn31563(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn31305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn31306(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn31644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn31936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn32018(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn32018(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn31977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn31978(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn32076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn32410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn32509(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn32509(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn32470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn32471(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn32566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn32599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn32655(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn32655(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn32618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn32619(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn32711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn33024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, g, c, z, aj, ak, al, A, am, an, ao, ap, aq, ar, B i
	var C, D, E, F, as, at, au, r, av, d, h, G, k, H, K, L i
	var N, O, P, Q, R, S, aw, ax, ay, s, az, e, l, T, n, U i
	var V, W, X, Y, Z, aa, ab, ac, aA, aB, aC, t, aD, f, o, ad i
	var q, ae, af, ag, ah i
	var w, x, y, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	var aR, aS, aT, aU, aV j
	ai = m.G0
	b = ai - 48
	m.G0 = b
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = y
	*J(p.Add(a, v(u(b))+16)) = w
	*J(p.Add(a, u(b))) = x
	*J(p.Add(a, v(u(b))+32)) = y
	*J(p.Add(a, v(u(b))+24)) = x
	g = b + 16
	c = b + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ak = Fn33020(m, l4, z, aj)
	a = m.M
	al = *I(p.Add(a, v(u(b))+4))
	A = Fn33020(m, l4, al, z)
	a = m.M
	if ak != 0 {
		goto g
	}
	if A == 0 {
		goto a
	}
	Fn33021(m, c, b)
	a = m.M
	am = *I(p.Add(a, v(u(c))+4))
	an = *I(p.Add(a, v(u(g))+4))
	ao = Fn33020(m, l4, am, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	Fn33021(m, g, c)
	a = m.M
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	C = base.I32_wrap_i64(j(v(x) >> 32))
	D = 44
	E = B + D
	F = C + D
	as = Fn29683(m, E, F)
	a = m.M
	if as == 0 {
		goto h
	}
	r = 1
c:
	if r == 0 {
		goto d
	}
	av = m.G0
	d = av - 176
	m.G0 = d
	h = *I(p.Add(a, v(u(l3))+4))
	G = d + 168
	k = *I(p.Add(a, v(u(l2))+4))
	H = k + 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = aF
	K = k + 24
	base.MemoryCopy(m, d+8, K, i(144))
	L = h + 16
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(H))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(k))+8)) = aH
	N = h + 24
	base.MemoryCopy(m, K, N, i(144))
	aI = *J(p.Add(a, u(G)))
	*J(p.Add(a, u(L))) = aI
	aJ = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(h))+8)) = aJ
	base.MemoryCopy(m, N, d+8, i(144))
	m.G0 = d + 176
	O = *I(p.Add(a, v(u(l2))+4))
	P = base.I32_wrap_i64(j(v(y) >> 32))
	Q = 44
	R = O + Q
	S = P + Q
	aw = Fn29683(m, R, S)
	a = m.M
	if aw == 0 {
		goto i
	}
	s = 1
e:
	if s == 0 {
		goto d
	}
	az = m.G0
	e = az - 176
	m.G0 = e
	l = *I(p.Add(a, v(u(l2))+4))
	T = e + 168
	n = *I(p.Add(a, v(u(l1))+4))
	U = n + 16
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = aL
	V = n + 24
	base.MemoryCopy(m, e+8, V, i(144))
	W = l + 16
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(U))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(n))+8)) = aN
	X = l + 24
	base.MemoryCopy(m, V, X, i(144))
	aO = *J(p.Add(a, u(T)))
	*J(p.Add(a, u(W))) = aO
	aP = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(l))+8)) = aP
	base.MemoryCopy(m, X, e+8, i(144))
	m.G0 = e + 176
	Y = *I(p.Add(a, v(u(l1))+4))
	Z = base.I32_wrap_i64(j(v(w) >> 32))
	aa = 44
	ab = Y + aa
	ac = Z + aa
	aA = Fn29683(m, ab, ac)
	a = m.M
	if aA == 0 {
		goto j
	}
	t = 1
f:
	if t != 0 {
		aD = m.G0
		f = aD - 176
		m.G0 = f
		o = *I(p.Add(a, v(u(l1))+4))
		ad = f + 168
		q = *I(p.Add(a, v(u(l0))+4))
		ae = q + 16
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = aQ
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = aR
		af = q + 24
		base.MemoryCopy(m, f+8, af, i(144))
		ag = o + 16
		aS = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
		*J(p.Add(a, u(ae))) = aS
		aT = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
		*J(p.Add(a, v(u(q))+8)) = aT
		ah = o + 24
		base.MemoryCopy(m, af, ah, i(144))
		aU = *J(p.Add(a, u(ad)))
		*J(p.Add(a, u(ag))) = aU
		aV = *J(p.Add(a, v(u(f))+160))
		*J(p.Add(a, v(u(o))+8)) = aV
		base.MemoryCopy(m, ah, f+8, i(144))
		m.G0 = f + 176
	}
d:
	m.G0 = b + 48
	return
a:
	goto b
g:
	if A != 0 {
		Fn33021(m, g, b)
		a = m.M
		goto b
	}
	Fn33021(m, g, c)
	a = m.M
	ap = *I(p.Add(a, v(u(b))+4))
	aq = *I(p.Add(a, v(u(c))+4))
	ar = Fn33020(m, l4, ap, aq)
	a = m.M
	if ar == 0 {
		goto a
	}
	Fn33021(m, c, b)
	a = m.M
	goto a
h:
	at = Fn29684(m, E, F)
	a = m.M
	if at == 0 {
		r = 0
		goto c
	}
	au = Fn33035(m, B, C)
	a = m.M
	r = au
	goto c
i:
	ax = Fn29684(m, R, S)
	a = m.M
	if ax == 0 {
		s = 0
		goto e
	}
	ay = Fn33035(m, O, P)
	a = m.M
	s = ay
	goto e
j:
	aB = Fn29684(m, ab, ac)
	a = m.M
	if aB == 0 {
		t = 0
		goto f
	}
	aC = Fn33035(m, Y, Z)
	a = m.M
	t = aC
	goto f
}
func Fn33114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn33501(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn33501(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn33322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn33323(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn33579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn33807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, c, k, G, l, H, o, K, q, g, L, e, N, O, r, s i
	var t, h, P, b, Q, R, S, T, w, x, f, y i
	var U, V, z, A, B, W, C, j, X, Y, n, Z, aa, ab, ac, ad d
	var ae, af, E, ag d
	F = m.G0
	c = F - 64
	m.G0 = c
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = V
	k = 16
	G = m.G0
	l = G - k
	m.G0 = l
	H = Fn29441(m, c+40, c+k, l+15)
	a = m.M
	m.G0 = l + k
	if H != 0 {
		y = 0
		goto d
	}
	o = 10841392
	*I(p.Add(a, v(u(c))+40)) = o
	*I(p.Add(a, v(u(c))+16)) = o
	z = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	A = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(c))+48)) = A
	*D(p.Add(a, v(u(c))+32)) = z
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < K {
		goto e
	}
	B = d(-0.017453292519943295)
f:
	*D(p.Add(a, v(u(c))+8)) = base.F64_add(A, B)
	q = 8
	g = c + q
	L = m.G0
	e = L - 16
	m.G0 = e
	W = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_abs(W)
	*J(p.Add(a, u(e))) = 4614256656552045848
	N = Fn29370(m, e+q, e)
	a = m.M
	if N != 0 {
		n = d(3.141592653589793)
		goto b
	}
	C = d(3.141592653589793)
	j = *D(p.Add(a, u(g)))
	if base.F64_gt(j, C) == 0 {
		goto g
	}
	X = Fn11973(m, base.F64_add(j, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(g))) = base.F64_add(X, d(-3.141592653589793))
	*J(p.Add(a, v(u(e))+8)) = -4609115380302729960
	O = Fn29370(m, g, e+8)
	a = m.M
	if O != 0 {
		n = C
		goto b
	}
c:
	m.G0 = e + 16
	Z = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, v(u(c))+24)) = Z
	r = 40
	s = c + r
	t = c + 16
	h = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	*J(p.Add(a, v(u(b))+48)) = 4614256656552045848
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+40)) = aa
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = ab
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, v(u(b))+24)) = ac
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = ad
	ae = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(b))+8)) = ae
	af = Fn29860(m, b+r, b+24)
	a = m.M
	*D(p.Add(a, u(b))) = af
	Q = Fn29370(m, b, b+56)
	a = m.M
	if Q != 0 {
		f = h
		goto a
	}
	R = Fn29370(m, b, b+48)
	a = m.M
	if R != 0 {
		f = h
		goto a
	}
	S = Fn29370(m, b+8, b+32)
	a = m.M
	if S != 0 {
		f = h
		goto a
	}
	T = Fn29370(m, b+8, b+16)
	a = m.M
	if T != 0 {
		f = h
		goto a
	}
	E = *D(p.Add(a, u(b)))
	ag = *D(p.Add(a, v(u(b))+8))
	if base.F64_ge(ag, d(0)) == 0 {
		goto h
	}
	if base.F64_lt(E, d(0)) != 0 {
		goto i
	}
	w = 1
j:
	f = w
a:
	m.G0 = b + 64
	y = f
d:
	m.G0 = c + 64
	return y
e:
	B = d(0.017453292519943295)
	goto f
b:
	*D(p.Add(a, u(g))) = n
	goto c
g:
	if base.F64_lt(j, d(-3.141592653589793)) == 0 {
		goto c
	}
	Y = Fn11973(m, base.F64_add(j, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	n = base.F64_add(Y, d(3.141592653589793))
	goto b
h:
	if base.F64_gt(E, d(0)) != 0 {
		goto k
	}
	x = 1
l:
	f = x
	goto a
i:
	w = -1
	goto j
k:
	x = -1
	goto l
}
func Fn33886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn33968(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn33968(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn33927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn33928(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn34026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn34398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn34493(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn34493(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn34454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn34455(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn34550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn34583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, k, l, n, g, o, b, q, h, j, e, r, s i
	var t, w d
	c = 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(k) <= u(c) {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = *I(p.Add(a, v(u(f))+16))
	g = n + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>2)&1073741820)), 0, 4)))
	b = o + g&15*248
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	j = *I(p.Add(a, v(u(b))+40))
	if j != 3 {
		goto d
	}
	if h == 3 {
		goto a
	}
d:
	if j != 4 {
		goto e
	}
	if h == 4 {
		goto f
	}
e:
	e = 0
g:
	if e == 2 {
		goto a
	}
	Fn34639(m, l0, b, c, e, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	e = e + 1
	goto g
c:
	return
a:
	c = c + 1
	goto b
f:
	t = *D(p.Add(a, v(u(b))+88))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	Fn34639(m, l0, b, c, base.F64_le(t, w)^1, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
h:
	return
}
func Fn34602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, C, D, E, f, g, F, d, o, G, H, J, q, K, r i
	var L, N, O, h, P, Q, R, S, s, T, U, V, W, e, X, Y i
	var Z, t, aa, ab, w, ac, j, k, ad, x, y, ae, l, n, af, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
c:
	if c == l1+4 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+16))
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = D
	g = Fn31452(m, l1, f+12)
	a = m.M
	if g != l1+4 {
		goto e
	}
	h = 0
b:
	m.G0 = f + 16
	if h == 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(c))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	s = Q + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>2)&1073741820)), 0, 4)))
	U = Fn34603(m, T+s&15*248, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+20))
	e = W
g:
	if e == c+24 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = Y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(t)>>2)&1073741820)), 0, 4)))
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+t&15*248)), 36, 1))) = b(ab)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto h
	}
	ac = Fn31424(m, w)
	a = m.M
	x = ac
i:
	e = x
	goto g
d:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto j
	}
	ae = Fn31424(m, y)
	a = m.M
	z = ae
k:
	c = z
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = F
l:
	o = base.B2i32(d == g+24)
	if d == g+24 {
		h = o
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = H + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
	r = K + q&15*248
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	if L != N {
		h = o
		goto b
	}
	O = Fn31077(m, d)
	a = m.M
	d = O
	goto l
f:
	return
h:
	j = e
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != ad {
		j = k
		goto m
	}
	x = k
	goto i
j:
	l = c
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != af {
		l = n
		goto n
	}
	z = n
	goto k
}
func Fn34695(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, e, l, x, f, g, y, z, h, A, b, n, B, C, D i
	var o, E, d, q, F, j, k, G, r, s, t, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = c + 12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = e + 4
	g = Fn31453(m, e, l, x, f)
	a = m.M
	if g == f {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if z <= y {
		h = g
		goto c
	}
b:
	h = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	b = A
d:
	if b == h+24 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = C + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(B+i(u(o)>>2)&1073741820)), 0, 4)))
	d = 0
f:
	if d != 208 {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto h
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
i:
	b = r
	goto d
e:
	m.G0 = c + 16
	return
g:
	s = E + o&15*248 + d
	t = s + 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s+120)), 0, 4)))
	if J != l2 {
		goto a
	}
	*I(p.Add(a, u(t))) = 2
a:
	d = d + 104
	goto f
h:
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != G {
		j = k
		goto j
	}
	r = k
	goto i
}
func Fn34722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 24
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(24))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 68, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 24
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, d, e, f, w, x, y i
	var g, z, A, B, C, D, h, E, F, G, H, J, K, L, N, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if o == c {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = 1
		goto c
	}
	d = 24
	e = 0
d:
	f = e + 1
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(w-x, i(24))
	if u(y) <= u(f) {
		goto b
	}
	g = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 68, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = g
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	h = D + d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = d + 24
		e = f
		goto d
	}
	b = g
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn35186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z i
	var A, B, C, E, F, G, H, J d
	c = m.G0
	b = c - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = A
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = B
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = C
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	*D(p.Add(a, u(b))) = E
	Fn29900(m, b+24, b+16, b+8, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		F = *D(p.Add(a, v(u(b))+24))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = F
		G = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = G
		H = *D(p.Add(a, v(u(b))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = H
		J = *D(p.Add(a, u(b)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = J
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn37764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37756(m, c, l2, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn37772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37760(m, c, l2, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn37789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37759(m, c, l2, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn37796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37757(m, c, l2, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn38130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 204
			j = c + 36
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38135(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 44
					l = a + 36
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38135(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38138(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38125(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38125(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38125(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38125(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38135(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38140(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, e, f, c, o, g, q, r, s, t, w, k, b, h, x i
	var j, y, z, A, B, C, l i
	n = m.G0
	d = n - 176
	m.G0 = d
	if l0 == l1 {
	} else {
		e = l0
		f = l0 + -168
		for {
			c = e + 168
			if c == l1 {
				break
			}
			o = m.G0
			g = o - 16
			m.G0 = g
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
			if q != r {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
				k = base.B2i32(t < w)
			} else {
				s = Fn38155(m, g+15, c, e)
				a = m.M
				k = s
			}
			m.G0 = g + 16
			if k == 0 {
			} else {
				base.MemoryCopy(m, d+8, c, i(168))
				b = f
				for {
					base.MemoryCopy(m, b+336, b+168, i(164))
					h = d + 8
					x = m.G0
					j = x - 16
					m.G0 = j
					y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
					if y != z {
						B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
						C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
						l = base.B2i32(B < C)
					} else {
						A = Fn38155(m, j+15, h, b)
						a = m.M
						l = A
					}
					m.G0 = j + 16
					if l != 0 {
						b = b + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, b+168, d+8, i(164))
			}
			e = c
			f = f + 168
			continue
			break
		}
	}
	m.G0 = d + 176
	return
}
func Fn38156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, A, B, C, k, l, e, b, ab, n, ac, ad, ae, af, ag i
	var D, ah, c, E, F, G, H, o, f, J, K, L, N, O, q, P i
	var ai, Q, r, g, s, t, w, R, S, x, h, T, U, V, W, X i
	var y, Y, aj, ak, z, j, Z i
	aa = m.G0
	d = aa - 176
	m.G0 = d
	if l0 != l1 {
		goto c
	}
	Z = l2
d:
	m.G0 = d + 176
	return Z
c:
	A = l1 - l0
	B = base.I32_div_s(A, i(168))
	if A < 169 {
		goto b
	}
	C = i(u(B+-2) >> 1)
	k = C
	l = l0 + C*168
e:
	if k < 0 {
		goto b
	}
	Fn38161(m, l0, l3, B, l)
	a = m.M
	k = k + -1
	l = l + -168
	goto e
f:
	e = base.I32_div_s(l1-l0, i(168))
	b = l1
g:
	if b == l2 {
		goto h
	}
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38155(m, n+15, b, l0)
	a = m.M
	D = ae
j:
	m.G0 = n + 16
	if D == 0 {
		goto k
	}
	base.MemoryCopy(m, d+8, b, i(168))
	base.MemoryCopy(m, b, l0, i(164))
	base.MemoryCopy(m, l0, d+8, i(164))
	ah = m.G0
	c = ah - 176
	m.G0 = c
	E = base.I32_div_s(l0-l0, i(168))
	if e < 2 {
		goto a
	}
	F = i(u(e+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	o = H | G
	f = l0 + o*168
	J = H + 2
	if e <= J {
		q = f
		P = o
		goto l
	}
	K = f + 168
	L = Fn38145(m, l3, f, K)
	a = m.M
	if L != 0 {
		goto m
	}
	N = f
n:
	if L != 0 {
		goto o
	}
	O = o
p:
	q = N
	P = O
l:
	ai = Fn38145(m, l3, q, l0)
	a = m.M
	if ai != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	r = l0
	s = q
	w = P
	Q = r
	g = s
	t = w
q:
	base.MemoryCopy(m, Q, g, i(164))
	if F < t {
		goto r
	}
	R = 1
	S = t << (uint(R) % 32)
	x = S | R
	h = l0 + x*168
	T = S + 2
	if e <= T {
		y = h
		Y = x
		goto s
	}
	U = h + 168
	V = Fn38145(m, l3, h, U)
	a = m.M
	if V != 0 {
		goto t
	}
	W = h
u:
	if V != 0 {
		goto v
	}
	X = x
w:
	y = W
	Y = X
s:
	aj = Fn38145(m, l3, y, c+8)
	a = m.M
	if aj == 0 {
		r = g
		s = y
		w = Y
		Q = r
		g = s
		t = w
		goto q
	}
r:
	base.MemoryCopy(m, g, c+8, i(164))
a:
	m.G0 = c + 176
k:
	b = b + 168
	goto g
b:
	goto f
h:
	ak = base.I32_div_s(l1-l0, i(168))
	z = l1
	j = ak
x:
	if 1 < j {
		goto y
	}
	Z = b
	goto d
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	D = base.B2i32(af < ag)
	goto j
m:
	N = K
	goto n
o:
	O = J
	goto p
t:
	W = U
	goto u
v:
	X = T
	goto w
y:
	Fn38163(m, l0, z, l3, j)
	a = m.M
	z = z + -168
	j = j + -1
	goto x
}
func Fn38204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 268
			j = c + 100
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38209(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 108
					l = a + 100
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38209(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38212(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38199(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38199(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38199(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38199(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38209(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38214(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 204
			j = c + 36
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38442(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 44
					l = a + 36
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38442(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38445(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38432(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38432(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38432(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38432(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38442(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38447(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, e, f, c, o, g, q, r, s, t, w, k, b, h, x i
	var j, y, z, A, B, C, l i
	n = m.G0
	d = n - 176
	m.G0 = d
	if l0 == l1 {
	} else {
		e = l0
		f = l0 + -168
		for {
			c = e + 168
			if c == l1 {
				break
			}
			o = m.G0
			g = o - 16
			m.G0 = g
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
			if q != r {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
				k = base.B2i32(t < w)
			} else {
				s = Fn38462(m, g+15, c, e)
				a = m.M
				k = s
			}
			m.G0 = g + 16
			if k == 0 {
			} else {
				base.MemoryCopy(m, d+8, c, i(168))
				b = f
				for {
					base.MemoryCopy(m, b+336, b+168, i(164))
					h = d + 8
					x = m.G0
					j = x - 16
					m.G0 = j
					y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
					if y != z {
						B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
						C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
						l = base.B2i32(B < C)
					} else {
						A = Fn38462(m, j+15, h, b)
						a = m.M
						l = A
					}
					m.G0 = j + 16
					if l != 0 {
						b = b + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, b+168, d+8, i(164))
			}
			e = c
			f = f + 168
			continue
			break
		}
	}
	m.G0 = d + 176
	return
}
func Fn38463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, A, B, C, k, l, e, b, ab, n, ac, ad, ae, af, ag i
	var D, ah, c, E, F, G, H, o, f, J, K, L, N, O, q, P i
	var ai, Q, r, g, s, t, w, R, S, x, h, T, U, V, W, X i
	var y, Y, aj, ak, z, j, Z i
	aa = m.G0
	d = aa - 176
	m.G0 = d
	if l0 != l1 {
		goto c
	}
	Z = l2
d:
	m.G0 = d + 176
	return Z
c:
	A = l1 - l0
	B = base.I32_div_s(A, i(168))
	if A < 169 {
		goto b
	}
	C = i(u(B+-2) >> 1)
	k = C
	l = l0 + C*168
e:
	if k < 0 {
		goto b
	}
	Fn38468(m, l0, l3, B, l)
	a = m.M
	k = k + -1
	l = l + -168
	goto e
f:
	e = base.I32_div_s(l1-l0, i(168))
	b = l1
g:
	if b == l2 {
		goto h
	}
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38462(m, n+15, b, l0)
	a = m.M
	D = ae
j:
	m.G0 = n + 16
	if D == 0 {
		goto k
	}
	base.MemoryCopy(m, d+8, b, i(168))
	base.MemoryCopy(m, b, l0, i(164))
	base.MemoryCopy(m, l0, d+8, i(164))
	ah = m.G0
	c = ah - 176
	m.G0 = c
	E = base.I32_div_s(l0-l0, i(168))
	if e < 2 {
		goto a
	}
	F = i(u(e+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	o = H | G
	f = l0 + o*168
	J = H + 2
	if e <= J {
		q = f
		P = o
		goto l
	}
	K = f + 168
	L = Fn38452(m, l3, f, K)
	a = m.M
	if L != 0 {
		goto m
	}
	N = f
n:
	if L != 0 {
		goto o
	}
	O = o
p:
	q = N
	P = O
l:
	ai = Fn38452(m, l3, q, l0)
	a = m.M
	if ai != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	r = l0
	s = q
	w = P
	Q = r
	g = s
	t = w
q:
	base.MemoryCopy(m, Q, g, i(164))
	if F < t {
		goto r
	}
	R = 1
	S = t << (uint(R) % 32)
	x = S | R
	h = l0 + x*168
	T = S + 2
	if e <= T {
		y = h
		Y = x
		goto s
	}
	U = h + 168
	V = Fn38452(m, l3, h, U)
	a = m.M
	if V != 0 {
		goto t
	}
	W = h
u:
	if V != 0 {
		goto v
	}
	X = x
w:
	y = W
	Y = X
s:
	aj = Fn38452(m, l3, y, c+8)
	a = m.M
	if aj == 0 {
		r = g
		s = y
		w = Y
		Q = r
		g = s
		t = w
		goto q
	}
r:
	base.MemoryCopy(m, g, c+8, i(164))
a:
	m.G0 = c + 176
k:
	b = b + 168
	goto g
b:
	goto f
h:
	ak = base.I32_div_s(l1-l0, i(168))
	z = l1
	j = ak
x:
	if 1 < j {
		goto y
	}
	Z = b
	goto d
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	D = base.B2i32(af < ag)
	goto j
m:
	N = K
	goto n
o:
	O = J
	goto p
t:
	W = U
	goto u
v:
	X = T
	goto w
y:
	Fn38470(m, l0, z, l3, j)
	a = m.M
	z = z + -168
	j = j + -1
	goto x
}
func Fn38506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 268
			j = c + 100
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38511(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 108
					l = a + 100
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38511(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38514(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38501(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38501(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38501(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38501(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38511(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38516(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 204
			j = c + 36
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38727(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 44
					l = a + 36
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38727(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38730(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38717(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38717(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38717(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38717(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38727(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38732(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, e, f, c, o, g, q, r, s, t, w, k, b, h, x i
	var j, y, z, A, B, C, l i
	n = m.G0
	d = n - 176
	m.G0 = d
	if l0 == l1 {
	} else {
		e = l0
		f = l0 + -168
		for {
			c = e + 168
			if c == l1 {
				break
			}
			o = m.G0
			g = o - 16
			m.G0 = g
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
			if q != r {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
				k = base.B2i32(t < w)
			} else {
				s = Fn38747(m, g+15, c, e)
				a = m.M
				k = s
			}
			m.G0 = g + 16
			if k == 0 {
			} else {
				base.MemoryCopy(m, d+8, c, i(168))
				b = f
				for {
					base.MemoryCopy(m, b+336, b+168, i(164))
					h = d + 8
					x = m.G0
					j = x - 16
					m.G0 = j
					y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
					if y != z {
						B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
						C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
						l = base.B2i32(B < C)
					} else {
						A = Fn38747(m, j+15, h, b)
						a = m.M
						l = A
					}
					m.G0 = j + 16
					if l != 0 {
						b = b + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, b+168, d+8, i(164))
			}
			e = c
			f = f + 168
			continue
			break
		}
	}
	m.G0 = d + 176
	return
}
func Fn38748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, A, B, C, k, l, e, b, ab, n, ac, ad, ae, af, ag i
	var D, ah, c, E, F, G, H, o, f, J, K, L, N, O, q, P i
	var ai, Q, r, g, s, t, w, R, S, x, h, T, U, V, W, X i
	var y, Y, aj, ak, z, j, Z i
	aa = m.G0
	d = aa - 176
	m.G0 = d
	if l0 != l1 {
		goto c
	}
	Z = l2
d:
	m.G0 = d + 176
	return Z
c:
	A = l1 - l0
	B = base.I32_div_s(A, i(168))
	if A < 169 {
		goto b
	}
	C = i(u(B+-2) >> 1)
	k = C
	l = l0 + C*168
e:
	if k < 0 {
		goto b
	}
	Fn38752(m, l0, l3, B, l)
	a = m.M
	k = k + -1
	l = l + -168
	goto e
f:
	e = base.I32_div_s(l1-l0, i(168))
	b = l1
g:
	if b == l2 {
		goto h
	}
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38747(m, n+15, b, l0)
	a = m.M
	D = ae
j:
	m.G0 = n + 16
	if D == 0 {
		goto k
	}
	base.MemoryCopy(m, d+8, b, i(168))
	base.MemoryCopy(m, b, l0, i(164))
	base.MemoryCopy(m, l0, d+8, i(164))
	ah = m.G0
	c = ah - 176
	m.G0 = c
	E = base.I32_div_s(l0-l0, i(168))
	if e < 2 {
		goto a
	}
	F = i(u(e+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	o = H | G
	f = l0 + o*168
	J = H + 2
	if e <= J {
		q = f
		P = o
		goto l
	}
	K = f + 168
	L = Fn38737(m, l3, f, K)
	a = m.M
	if L != 0 {
		goto m
	}
	N = f
n:
	if L != 0 {
		goto o
	}
	O = o
p:
	q = N
	P = O
l:
	ai = Fn38737(m, l3, q, l0)
	a = m.M
	if ai != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	r = l0
	s = q
	w = P
	Q = r
	g = s
	t = w
q:
	base.MemoryCopy(m, Q, g, i(164))
	if F < t {
		goto r
	}
	R = 1
	S = t << (uint(R) % 32)
	x = S | R
	h = l0 + x*168
	T = S + 2
	if e <= T {
		y = h
		Y = x
		goto s
	}
	U = h + 168
	V = Fn38737(m, l3, h, U)
	a = m.M
	if V != 0 {
		goto t
	}
	W = h
u:
	if V != 0 {
		goto v
	}
	X = x
w:
	y = W
	Y = X
s:
	aj = Fn38737(m, l3, y, c+8)
	a = m.M
	if aj == 0 {
		r = g
		s = y
		w = Y
		Q = r
		g = s
		t = w
		goto q
	}
r:
	base.MemoryCopy(m, g, c+8, i(164))
a:
	m.G0 = c + 176
k:
	b = b + 168
	goto g
b:
	goto f
h:
	ak = base.I32_div_s(l1-l0, i(168))
	z = l1
	j = ak
x:
	if 1 < j {
		goto y
	}
	Z = b
	goto d
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	D = base.B2i32(af < ag)
	goto j
m:
	N = K
	goto n
o:
	O = J
	goto p
t:
	W = U
	goto u
v:
	X = T
	goto w
y:
	Fn38754(m, l0, z, l3, j)
	a = m.M
	z = z + -168
	j = j + -1
	goto x
}
func Fn38784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 268
			j = c + 100
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38789(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 108
					l = a + 100
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38789(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38792(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38779(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38779(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38779(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38779(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38789(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38794(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 204
			j = c + 36
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn38970(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 44
					l = a + 36
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn38970(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn38971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn38973(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn38960(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn38960(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn38960(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn38960(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn38970(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn38975(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn38985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, e, f, c, o, g, q, r, s, t, w, k, b, h, x i
	var j, y, z, A, B, C, l i
	n = m.G0
	d = n - 176
	m.G0 = d
	if l0 == l1 {
	} else {
		e = l0
		f = l0 + -168
		for {
			c = e + 168
			if c == l1 {
				break
			}
			o = m.G0
			g = o - 16
			m.G0 = g
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
			if q != r {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
				k = base.B2i32(t < w)
			} else {
				s = Fn38990(m, g+15, c, e)
				a = m.M
				k = s
			}
			m.G0 = g + 16
			if k == 0 {
			} else {
				base.MemoryCopy(m, d+8, c, i(168))
				b = f
				for {
					base.MemoryCopy(m, b+336, b+168, i(164))
					h = d + 8
					x = m.G0
					j = x - 16
					m.G0 = j
					y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
					if y != z {
						B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
						C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
						l = base.B2i32(B < C)
					} else {
						A = Fn38990(m, j+15, h, b)
						a = m.M
						l = A
					}
					m.G0 = j + 16
					if l != 0 {
						b = b + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, b+168, d+8, i(164))
			}
			e = c
			f = f + 168
			continue
			break
		}
	}
	m.G0 = d + 176
	return
}
func Fn38991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, A, B, C, k, l, e, b, ab, n, ac, ad, ae, af, ag i
	var D, ah, c, E, F, G, H, o, f, J, K, L, N, O, q, P i
	var ai, Q, r, g, s, t, w, R, S, x, h, T, U, V, W, X i
	var y, Y, aj, ak, z, j, Z i
	aa = m.G0
	d = aa - 176
	m.G0 = d
	if l0 != l1 {
		goto c
	}
	Z = l2
d:
	m.G0 = d + 176
	return Z
c:
	A = l1 - l0
	B = base.I32_div_s(A, i(168))
	if A < 169 {
		goto b
	}
	C = i(u(B+-2) >> 1)
	k = C
	l = l0 + C*168
e:
	if k < 0 {
		goto b
	}
	Fn38995(m, l0, l3, B, l)
	a = m.M
	k = k + -1
	l = l + -168
	goto e
f:
	e = base.I32_div_s(l1-l0, i(168))
	b = l1
g:
	if b == l2 {
		goto h
	}
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38990(m, n+15, b, l0)
	a = m.M
	D = ae
j:
	m.G0 = n + 16
	if D == 0 {
		goto k
	}
	base.MemoryCopy(m, d+8, b, i(168))
	base.MemoryCopy(m, b, l0, i(164))
	base.MemoryCopy(m, l0, d+8, i(164))
	ah = m.G0
	c = ah - 176
	m.G0 = c
	E = base.I32_div_s(l0-l0, i(168))
	if e < 2 {
		goto a
	}
	F = i(u(e+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	o = H | G
	f = l0 + o*168
	J = H + 2
	if e <= J {
		q = f
		P = o
		goto l
	}
	K = f + 168
	L = Fn38980(m, l3, f, K)
	a = m.M
	if L != 0 {
		goto m
	}
	N = f
n:
	if L != 0 {
		goto o
	}
	O = o
p:
	q = N
	P = O
l:
	ai = Fn38980(m, l3, q, l0)
	a = m.M
	if ai != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	r = l0
	s = q
	w = P
	Q = r
	g = s
	t = w
q:
	base.MemoryCopy(m, Q, g, i(164))
	if F < t {
		goto r
	}
	R = 1
	S = t << (uint(R) % 32)
	x = S | R
	h = l0 + x*168
	T = S + 2
	if e <= T {
		y = h
		Y = x
		goto s
	}
	U = h + 168
	V = Fn38980(m, l3, h, U)
	a = m.M
	if V != 0 {
		goto t
	}
	W = h
u:
	if V != 0 {
		goto v
	}
	X = x
w:
	y = W
	Y = X
s:
	aj = Fn38980(m, l3, y, c+8)
	a = m.M
	if aj == 0 {
		r = g
		s = y
		w = Y
		Q = r
		g = s
		t = w
		goto q
	}
r:
	base.MemoryCopy(m, g, c+8, i(164))
a:
	m.G0 = c + 176
k:
	b = b + 168
	goto g
b:
	goto f
h:
	ak = base.I32_div_s(l1-l0, i(168))
	z = l1
	j = ak
x:
	if 1 < j {
		goto y
	}
	Z = b
	goto d
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	D = base.B2i32(af < ag)
	goto j
m:
	N = K
	goto n
o:
	O = J
	goto p
t:
	W = U
	goto u
v:
	X = T
	goto w
y:
	Fn38997(m, l0, z, l3, j)
	a = m.M
	z = z + -168
	j = j + -1
	goto x
}
func Fn39027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n, b, c, e, d, h, j, o, q, r, f, a, k, l, s, t i
	var u, g i
	n = m.G0
	b = n - 176
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -168
		for {
			d = c + 168
			if d == l1 {
				break
			}
			h = c + 268
			j = c + 100
			o = Fn29683(m, h, j)
			if o == 0 {
				q = Fn29684(m, h, j)
				if q != 0 {
					r = Fn39032(m, d, c)
					f = r
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, d, i(168))
				a = e
				for {
					base.MemoryCopy(m, a+336, a+168, i(164))
					k = b + 108
					l = a + 100
					s = Fn29683(m, k, l)
					if s == 0 {
						t = Fn29684(m, k, l)
						if t != 0 {
							u = Fn39032(m, b+8, a)
							g = u
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -168
						continue
					}
					break
					break
				}
				base.MemoryCopy(m, a+168, b+8, i(164))
			}
			c = d
			e = e + 168
			continue
			break
		}
	}
	m.G0 = b + 176
	return
}
func Fn39033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Y, c, y, z, A, j, k, d, a, B, C, D, Z, aa, ab, l i
	var ac, b, E, F, G, H, n, e, I, J, K, L, M, o, N, ad i
	var O, q, f, r, s, t, P, Q, v, g, R, S, T, U, V, w i
	var W, ae, af, x, h, X i
	Y = m.G0
	c = Y - 176
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	X = l2
e:
	m.G0 = c + 176
	return X
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(168))
	if y < 169 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*168
f:
	if j < 0 {
		goto b
	}
	Fn39035(m, l0, l3, z, k)
	j = j + -1
	k = k + -168
	goto f
g:
	d = base.I32_div_s(l1-l0, i(168))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	Z = Fn29683(m, C, D)
	if Z == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	ac = m.G0
	b = ac - 176
	m.G0 = b
	E = base.I32_div_s(l0-l0, i(168))
	if d < 2 {
		goto a
	}
	F = i(u(d+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	n = H | G
	e = l0 + n*168
	I = H + 2
	if d <= I {
		o = e
		N = n
		goto l
	}
	J = e + 168
	K = Fn39022(m, l3, e, J)
	if K != 0 {
		goto m
	}
	L = e
n:
	if K != 0 {
		goto o
	}
	M = n
p:
	o = L
	N = M
l:
	ad = Fn39022(m, l3, o, l0)
	if ad != 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	q = l0
	r = o
	t = N
	O = q
	f = r
	s = t
q:
	base.MemoryCopy(m, O, f, i(164))
	if F < s {
		goto r
	}
	P = 1
	Q = s << (uint(P) % 32)
	v = Q | P
	g = l0 + v*168
	R = Q + 2
	if d <= R {
		w = g
		W = v
		goto s
	}
	S = g + 168
	T = Fn39022(m, l3, g, S)
	if T != 0 {
		goto t
	}
	U = g
u:
	if T != 0 {
		goto v
	}
	V = v
w:
	w = U
	W = V
s:
	ae = Fn39022(m, l3, w, b+8)
	if ae == 0 {
		q = f
		r = w
		t = W
		O = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b+8, i(164))
a:
	m.G0 = b + 176
k:
	a = a + 168
	goto h
b:
	goto g
i:
	af = base.I32_div_s(l1-l0, i(168))
	x = l1
	h = af
x:
	if 1 < h {
		goto y
	}
	X = a
	goto e
j:
	aa = Fn29684(m, C, D)
	if aa == 0 {
		l = 0
		goto c
	}
	ab = Fn39032(m, a, l0)
	l = ab
	goto c
m:
	L = J
	goto n
o:
	M = I
	goto p
t:
	U = S
	goto u
v:
	V = R
	goto w
y:
	Fn39037(m, l0, x, l3, h)
	x = x + -168
	h = h + -1
	goto x
}
func Fn40733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, y, z, A, C, D, e, g, E, d, F, h, G i
	var k, H, l, n, K, o, q, f, r i
	var L, N, s j
	t = m.G0
	c = t - 48
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if u(y) < 4 {
		r = -1
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = N
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(D)
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	e = C + -48
f:
	g = e + 24
	if g == A {
		goto g
	}
	E = Fn40735(m, c+8, l0, g, e, c+24)
	a = m.M
	if E != 0 {
		e = e + -24
		goto f
	}
g:
	d = c + 24
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if F != 0 {
		q = 0
		goto a
	}
	h = *I(p.Add(a, v(u(d))+8))
	if h == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(d))+12))
	if G == 0 {
		goto b
	}
	k = *I(p.Add(a, u(d)))
	if h < 1 {
		goto h
	}
	H = *I(p.Add(a, v(u(d))+4))
	if k == 0-H {
		goto i
	}
	l = 1
j:
	f = l
c:
	r = f
e:
	m.G0 = c + 48
	return r
d:
	return 0
a:
	f = q
	goto c
b:
	K = *I(p.Add(a, u(d)))
	if K != 0 {
		goto k
	}
	o = -1
l:
	q = o
	goto a
h:
	if k != 0 {
		goto m
	}
	n = -1
n:
	f = n
	goto c
i:
	l = -1
	goto j
m:
	n = 1
	goto n
k:
	o = 1
	goto l
}
func Fn41641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, k, w, e, x, l, y, z, A, f, B, d, n, C, D i
	var E, o, F, G, H, g, K, q, L, r, s, N, h i
	var c j
	t = m.G0
	b = t - 80
	m.G0 = b
	k = Fn41625(m, l0, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		h = k
		goto b
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(b))+44)) = e
	*I(p.Add(a, v(u(b))+40)) = e
	x = *I(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	Fn32112(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if l == y {
		goto f
	}
	f = 0
c:
	if f != 0 {
		goto d
	}
g:
	B = m.G0
	d = B - 32
	m.G0 = d
	n = b + 8
	Fn31801(m, n)
	a = m.M
	C = *I(p.Add(a, u(b)))
	Fn31798(m, d, C)
	a = m.M
	D = Fn31800(m, n, d)
	a = m.M
	if D == 0 {
		goto h
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = E + 44
	Fn32112(m, b)
	a = m.M
h:
	m.G0 = d + 32
	o = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if o == F {
		goto i
	}
	g = 0
e:
	if g != 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(b))+36))
	q = *I(p.Add(a, v(u(b))+8))
	L = *I(p.Add(a, v(u(b))+12))
	if q == L {
		goto j
	}
	r = q
k:
	s = Fn41625(m, r, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	h = s
b:
	m.G0 = b + 80
	return h
a:
	return 0
d:
	h = 0
	goto b
f:
	z = *I(p.Add(a, v(u(b))+4))
	if l == z {
		f = 1
		goto c
	}
	A = Fn31800(m, b+8, b+48)
	a = m.M
	f = A
	goto c
i:
	G = *I(p.Add(a, v(u(b))+4))
	if o == G {
		g = 1
		goto e
	}
	H = Fn31800(m, b+8, b+48)
	a = m.M
	g = H
	goto e
j:
	r = K
	goto k
}
func Fn41730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, k, w, e, x, l, y, z, A, f, B, d, n, C, D i
	var E, o, F, G, H, g, K, q, L, r, s, N, h i
	var c j
	t = m.G0
	b = t - 80
	m.G0 = b
	k = Fn41714(m, l0, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		h = k
		goto b
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(b))+44)) = e
	*I(p.Add(a, v(u(b))+40)) = e
	x = *I(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	Fn34062(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if l == y {
		goto f
	}
	f = 0
c:
	if f != 0 {
		goto d
	}
g:
	B = m.G0
	d = B - 32
	m.G0 = d
	n = b + 8
	Fn33715(m, n)
	a = m.M
	C = *I(p.Add(a, u(b)))
	Fn33712(m, d, C)
	a = m.M
	D = Fn33714(m, n, d)
	a = m.M
	if D == 0 {
		goto h
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = E + 44
	Fn34062(m, b)
	a = m.M
h:
	m.G0 = d + 32
	o = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if o == F {
		goto i
	}
	g = 0
e:
	if g != 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(b))+36))
	q = *I(p.Add(a, v(u(b))+8))
	L = *I(p.Add(a, v(u(b))+12))
	if q == L {
		goto j
	}
	r = q
k:
	s = Fn41714(m, r, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	h = s
b:
	m.G0 = b + 80
	return h
a:
	return 0
d:
	h = 0
	goto b
f:
	z = *I(p.Add(a, v(u(b))+4))
	if l == z {
		f = 1
		goto c
	}
	A = Fn33714(m, b+8, b+48)
	a = m.M
	f = A
	goto c
i:
	G = *I(p.Add(a, v(u(b))+4))
	if o == G {
		g = 1
		goto e
	}
	H = Fn33714(m, b+8, b+48)
	a = m.M
	g = H
	goto e
j:
	r = K
	goto k
}
func Fn42215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, d, f, l, c, g, n, o, e, q, r, s, t, w i
	var x j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = k
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == f {
		c = f
		goto d
	}
	l = Fn41846(m, d, l1)
	a = m.M
	if l == 0 {
		goto e
	}
	c = d
d:
	g = *I(p.Add(a, v(u(l0))+4))
	if c == g {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if o < 0 {
		goto f
	}
	e = c + 12
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	q = Fn9461(m, e, b+28, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+28))
	if s != e {
		goto h
	}
	*I(p.Add(a, v(u(b))+24)) = 10892660
	*J(p.Add(a, v(u(b))+16)) = 219043332219
	*I(p.Add(a, v(u(b))+12)) = 550222
	*I(p.Add(a, v(u(b))+8)) = 242334
	Fn41929(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return base.B2i32(c != g)
e:
	d = d + 24
	goto c
f:
	e = n
	goto g
b:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	goto a
i:
	w = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto b
}
func Fn42268(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var E, g, F, h, w, G, H, k, x, I, z, J, K, l, y, L i
	var N, b, A, O, n, o, P, Q, R, S, c, T, B, U, q, r d
	var V, W, X, Y, e, Z, C, aa, ab, s, t, ac, ad, ae, af, f d
	var ag, ah d
	E = m.G0
	g = E - 16
	m.G0 = g
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	b = base.F64_div(l2, N)
	A = *D(p.Add(a, u(l0)))
	if base.F64_eq(A, d(0)) != 0 {
		goto d
	}
	F = m.G0
	h = F - 16
	m.G0 = h
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto e
	}
	if u(w) < 1045430272 {
		c = b
		goto a
	}
	O = Fn11985(m, b, d(0), 0)
	a = m.M
	c = O
a:
	m.G0 = h + 16
	T = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_div(base.F64_add(base.F64_mul(A, b), c), T)
	z = g + 8
f:
	Z = Fn42012(m, z)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	C = Z
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = C
	aa = *D(p.Add(a, u(l0)))
	K = m.G0
	l = K - 16
	m.G0 = l
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto i
	}
	if u(y) < 1044816030 {
		f = d(1)
		goto b
	}
	ab = Fn11982(m, b, d(0))
	a = m.M
	f = ab
b:
	m.G0 = l + 16
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ah = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(ag, base.F64_mul(ah, base.F64_add(f, aa)))
	m.G0 = g + 16
	return
d:
	B = *D(p.Add(a, v(u(l0))+8))
	if base.F64_eq(B, d(1)) != 0 {
		C = b
		goto h
	}
	H = m.G0
	k = H - 16
	m.G0 = k
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(x) {
		goto j
	}
	if u(x) < 1045430272 {
		e = b
		goto c
	}
	U = Fn11985(m, b, d(0), 0)
	a = m.M
	e = U
c:
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_div(e, B)
	z = g + 8
	goto f
e:
	if !(u(w) < 2146435072) {
		c = base.F64_sub(b, b)
		goto a
	}
	G = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch G & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	P = Fn11985(m, o, n, 1)
	a = m.M
	c = P
	goto a
m:
	S = Fn11982(m, o, n)
	a = m.M
	c = base.F64_neg(S)
	goto a
l:
	R = Fn11985(m, o, n, 1)
	a = m.M
	c = base.F64_neg(R)
	goto a
k:
	Q = Fn11982(m, o, n)
	a = m.M
	c = Q
	goto a
j:
	if !(u(x) < 2146435072) {
		e = base.F64_sub(b, b)
		goto c
	}
	I = Fn11984(m, b, k)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	r = *D(p.Add(a, u(k)))
	switch I & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	V = Fn11985(m, r, q, 1)
	a = m.M
	e = V
	goto c
p:
	Y = Fn11982(m, r, q)
	a = m.M
	e = base.F64_neg(Y)
	goto c
o:
	X = Fn11985(m, r, q, 1)
	a = m.M
	e = base.F64_neg(X)
	goto c
n:
	W = Fn11982(m, r, q)
	a = m.M
	e = W
	goto c
g:
	return
i:
	if !(u(y) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	L = Fn11984(m, b, l)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	t = *D(p.Add(a, u(l)))
	switch L & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ac = Fn11982(m, t, s)
	a = m.M
	f = ac
	goto b
s:
	af = Fn11985(m, t, s, 1)
	a = m.M
	f = af
	goto b
r:
	ae = Fn11982(m, t, s)
	a = m.M
	f = base.F64_neg(ae)
	goto b
q:
	ad = Fn11985(m, t, s, 1)
	a = m.M
	f = base.F64_neg(ad)
	goto b
}
func Fn42660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, s, x, c, y, z, A, g, q, B, C, h, r, E i
	var F j
	var b, t, G, k, l, H, K, L, N, e, O, n, o, P, Q, R d
	var S, f d
	w = m.G0
	s = Fn9012(m, 320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	c = Fn41958(m, s, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	t = base.F64_abs(b)
	if base.F64_le(base.F64_abs(base.F64_add(t, d(-1.5707963267948966))), d(1e-10)) == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = base.F64_lt(b, d(0))
c:
	*I(p.Add(a, u(c))) = 10951876
	*J(p.Add(a, v(u(c))+32)) = 0
	return c
e:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9018(m, s, 320)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
d:
	return 0
f:
	if base.F64_gt(t, d(1e-10)) == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 3
	A = m.G0
	g = A - 16
	m.G0 = g
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(q) {
		goto h
	}
	if u(q) < 1044816030 {
		e = d(1)
		goto a
	}
	G = Fn11982(m, b, d(0))
	a = m.M
	e = G
a:
	m.G0 = g + 16
	*D(p.Add(a, v(u(c))+304)) = e
	C = m.G0
	h = C - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto i
	}
	if u(r) < 1045430272 {
		f = b
		goto b
	}
	O = Fn11985(m, b, d(0), 0)
	a = m.M
	f = O
b:
	m.G0 = h + 16
	*D(p.Add(a, v(u(c))+296)) = f
	goto c
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 2
	goto c
h:
	if !(u(q) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	B = Fn11984(m, b, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch B & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	H = Fn11982(m, l, k)
	a = m.M
	e = H
	goto a
l:
	N = Fn11985(m, l, k, 1)
	a = m.M
	e = N
	goto a
k:
	L = Fn11982(m, l, k)
	a = m.M
	e = base.F64_neg(L)
	goto a
j:
	K = Fn11985(m, l, k, 1)
	a = m.M
	e = base.F64_neg(K)
	goto a
i:
	if !(u(r) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	E = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch E & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	P = Fn11985(m, o, n, 1)
	a = m.M
	f = P
	goto b
o:
	S = Fn11982(m, o, n)
	a = m.M
	f = base.F64_neg(S)
	goto b
n:
	R = Fn11985(m, o, n, 1)
	a = m.M
	f = base.F64_neg(R)
	goto b
m:
	Q = Fn11982(m, o, n)
	a = m.M
	f = Q
	goto b
}
func Fn42677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, c, K, L, r, s, N, O, P, Q, f, R, t, w, S, T d
	var U, V, b, W, B, e, X, x, y, Y, Z, aa, ab, g, ac, z d
	var A, ad, ae, af, ag, h, ah, ai, C, aj, ak, al, am, an, J d
	var ao, k, E, ap, aq, l, F, ar, as, n, G, at, au, o, H, av i
	var q i
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_le(base.F64_abs(c), d(1e-10)) == 0 {
		ao = m.G0
		k = ao - 16
		m.G0 = k
		E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if 1072243195 < u(E) {
			if u(E) < 2146435072 {
				ap = Fn11984(m, c, k)
				a = m.M
				r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				s = *D(p.Add(a, u(k)))
				switch ap & 3 {
				default:
					N = Fn11982(m, s, r)
					a = m.M
					f = N
				case 1:
					O = Fn11985(m, s, r, 1)
					a = m.M
					f = base.F64_neg(O)
				case 2:
					P = Fn11982(m, s, r)
					a = m.M
					f = base.F64_neg(P)
				case 3:
					Q = Fn11985(m, s, r, 1)
					a = m.M
					f = Q
				}
			} else {
				f = base.F64_sub(c, c)
			}
		} else {
			if u(E) < 1044816030 {
				f = d(1)
			} else {
				L = Fn11982(m, c, d(0))
				a = m.M
				f = L
			}
		}
		m.G0 = k + 16
		aq = m.G0
		l = aq - 16
		m.G0 = l
		F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if 1072243195 < u(F) {
			if u(F) < 2146435072 {
				ar = Fn11984(m, c, l)
				a = m.M
				t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
				w = *D(p.Add(a, u(l)))
				switch ar & 3 {
				default:
					S = Fn11985(m, w, t, 1)
					a = m.M
					b = S
				case 1:
					T = Fn11982(m, w, t)
					a = m.M
					b = T
				case 2:
					U = Fn11985(m, w, t, 1)
					a = m.M
					b = base.F64_neg(U)
				case 3:
					V = Fn11982(m, w, t)
					a = m.M
					b = base.F64_neg(V)
				}
			} else {
				b = base.F64_sub(c, c)
			}
		} else {
			if u(F) < 1045430272 {
				b = c
			} else {
				R = Fn11985(m, c, d(0), 0)
				a = m.M
				b = R
			}
		}
		m.G0 = l + 16
		if base.F64_gt(base.F64_abs(f), d(1e-10)) == 0 {
			B = d(0)
		} else {
			W = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
			B = base.F64_div(base.F64_div(f, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(base.F64_mul(W, b), b)))), b)
		}
		e = base.F64_mul(I, b)
		as = m.G0
		n = as - 16
		m.G0 = n
		G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
		if 1072243195 < u(G) {
			if u(G) < 2146435072 {
				at = Fn11984(m, e, n)
				a = m.M
				x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
				y = *D(p.Add(a, u(n)))
				switch at & 3 {
				default:
					Y = Fn11985(m, y, x, 1)
					a = m.M
					g = Y
				case 1:
					Z = Fn11982(m, y, x)
					a = m.M
					g = Z
				case 2:
					aa = Fn11985(m, y, x, 1)
					a = m.M
					g = base.F64_neg(aa)
				case 3:
					ab = Fn11982(m, y, x)
					a = m.M
					g = base.F64_neg(ab)
				}
			} else {
				g = base.F64_sub(e, e)
			}
		} else {
			if u(G) < 1045430272 {
				g = e
			} else {
				X = Fn11985(m, e, d(0), 0)
				a = m.M
				g = X
			}
		}
		m.G0 = n + 16
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, B)
		au = m.G0
		o = au - 16
		m.G0 = o
		H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
		if 1072243195 < u(H) {
			if u(H) < 2146435072 {
				av = Fn11984(m, e, o)
				a = m.M
				z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
				A = *D(p.Add(a, u(o)))
				switch av & 3 {
				default:
					ad = Fn11982(m, A, z)
					a = m.M
					h = ad
				case 1:
					ae = Fn11985(m, A, z, 1)
					a = m.M
					h = base.F64_neg(ae)
				case 2:
					af = Fn11982(m, A, z)
					a = m.M
					h = base.F64_neg(af)
				case 3:
					ag = Fn11985(m, A, z, 1)
					a = m.M
					h = ag
				}
			} else {
				h = base.F64_sub(e, e)
			}
		} else {
			if u(H) < 1044816030 {
				h = d(1)
			} else {
				ac = Fn11982(m, e, d(0))
				a = m.M
				h = ac
			}
		}
		m.G0 = o + 16
		q = l0 + 304
		ah = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		ai = *D(p.Add(a, u(l3)))
		C = base.F64_mul(b, b)
		aj = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
		ak = *D(p.Add(a, v(u(q))+24))
		al = *D(p.Add(a, v(u(q))+16))
		am = *D(p.Add(a, v(u(q))+8))
		an = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
		J = base.F64_add(base.F64_mul(B, base.F64_sub(d(1), h)), base.F64_sub(base.F64_sub(base.F64_mul(ah, ai), base.F64_mul(base.F64_mul(b, f), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, aj), ak)), al)), am))), an))
	} else {
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = I
		K = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
		J = base.F64_neg(K)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = J
	return
}
func Fn43215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, l, n, e, o, q, f, r, s, t, w, x, y, z i
	var g, A, C, D, E, F, h i
	var G, H j
	k = m.G0
	c = k - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	e = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 32
	return h
b:
	q = i(*B(p.Add(a, u(l0))))
	if q != 0 {
		goto d
	}
	f = l0 + 4
	Fn30178(m, f, e<<1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	Fn43221(m, s, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn43222(m, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 1
	*B(p.Add(a, u(l0))) = b(z)
d:
	g = 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = H
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn43223(m, c+g, A, C, c+16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *I(p.Add(a, v(u(c))+12))
		F = *I(p.Add(a, v(u(c))+8))
		h = i(u((E-F)&16) >> 4)
		goto c
	}
a:
	return 0
}
func Fn43841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, k, f, d, l, c, n, o, g, q, r, s, t, w, x i
	var y, z i
	var e, A, B, C, D j
	_, _ = r, z
	h = m.G0
	b = Fn9646(m, l0, 9359917)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = e
	if l2 == 1 {
		goto b
	}
	f = 40
c:
	d = l1 + f
d:
	l = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if c == l {
		goto e
	}
	n = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(n)))
	if o == c {
		goto f
	}
e:
	g = Fn9143(m)
	a = m.M
	if g != 0 {
		goto g
	}
h:
	goto d
a:
	return
b:
	f = 44
	goto c
i:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = D
	z = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c)))
	return
j:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto k
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
f:
	r = Fn9696(m, b, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	goto i
g:
	q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = g
	goto h
}
func Fn44004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, e, n, f, o, q, c, g, r, s, t, d, h, w i
	var x, y, z, A i
	var B j
	_ = z
	k = m.G0
	b = k - 16
	m.G0 = b
	if 2 < u(l1) {
		f = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 11000836, 4)))
	e = Fn9012(m, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l
	f = e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	Fn44005(m, l0+68, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(b))+12))
	h = 0
	*I(p.Add(a, v(u(b))+12)) = h
	if d == h {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = Fn43822(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
c:
	q = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = 0
	*I(p.Add(a, v(u(b))+12)) = g
	if c == g {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn44037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, l, d, n, o, q, c, r, s, t, w, x, y, z i
	var A, B, C, D, e, E, F, f, G, b i
	var H, K j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 15 {
		goto d
	}
	d = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if n == o {
		b = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
	if H == 0 {
		b = d
		goto a
	}
d:
	c = 1
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 35 {
		b = c
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 4 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if B == C {
		b = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 8)))
	if K == 0 {
		b = c
		goto a
	}
c:
	e = 0
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	f = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 26 < u(f) {
		b = e
		goto a
	}
	if i(1)<<(uint(f)%32)&67141784 == 0 {
		b = e
		goto a
	}
	b = 2
a:
	return b
b:
	return 0
}
func Fn44312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, o, bo, an, bp, ao, G, ap, H, bq, br, aq, ar, J, r, q i
	var K, L, N, O, P, bs, bt, Q, as, R, S, s, z, A, T, at i
	var C, D, au, av, aw, ax, ay, az, g, bu, aA, t, w, bv, bw, aB i
	var bx, by, aC, bz, bA, aD, bB, bC, aE, bD, h, l, aF, aG, aH, aI i
	var aJ, x, y, bE, U, bF, V, bG, W, bH, X, bI, Y, aK, aL, n i
	var aM, aN, aO, aP, aQ, bJ, Z, aR, bK, aS, aT, bL, aa, aU, bM, aV i
	var aW, bN, ab, aX, bO, aY, aZ, bP, ac, a0, bQ, a1, a2, bR, a3, ad i
	var bS, a4, a5, ae, E, af, c, a6, ag, bT, f, d, bU, e, a7, bV i
	var bW, a8, bX, bY, a9, bZ, b0, ba, b1, b2, bb, b3, b4, bc, b5, b6 i
	var bd, be, b7, b8, bf, bg, ah, bh, ai, aj, ak, bi, al, b9, ca, bj i
	var bk, bl, bm, cb, F, cc, cd, ce, cf, cg, ch, ci, cj, ck, am i
	bn = m.G0
	o = bn - 16
	m.G0 = o
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 14, 1))) = b(bo)
	an = 1
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	ao = o + 14
	if ao != 0 {
		goto d
	}
	J = 0
e:
	*I(p.Add(a, v(u(l0))+136)) = J
	r = *I(p.Add(a, v(u(l0))+100))
	if r != 0 {
		goto f
	}
	F = 0
g:
	cc = *I(p.Add(a, v(u(l0))+96))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 15, 1))) = b(F)
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	cf = m.T0[ce].(func(*base.Module, i, i, j) i)(m, l1, o+15, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		am = an
		goto b
	}
	if F != 0 {
		goto h
	}
	am = 0
b:
	m.G0 = o + 16
	return am
d:
	G = ao
	ap = an
	H = bp ^ -1
i:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	br = *I(p.Add(a, base.MemoryEA(m, v(u((bq^H)&255<<2)), 14736624, 4)))
	aq = br ^ i(u(H)>>8)
	ar = ap + -1
	if ar != 0 {
		G = G + 1
		ap = ar
		H = aq
		goto i
	}
	J = aq ^ -1
	goto e
f:
	q = *I(p.Add(a, v(u(l0))+96))
	if q != 0 {
		goto j
	}
	bm = 0
k:
	*I(p.Add(a, v(u(l0))+136)) = bm
	cb = *I(p.Add(a, v(u(l0))+100))
	F = cb
	goto g
j:
	K = J ^ -1
	if u(r) < 23 {
		ae = q
		E = r
		af = K
		goto l
	}
	if q&3 != 0 {
		goto m
	}
	s = q
	z = K
	A = r
c:
	T = base.I32_div_u_s(A, i(20))
	at = T + -1
	if at != 0 {
		goto n
	}
	C = 0
	n = s
	aM = z
	aN = C
	aO = C
	aP = C
	aQ = C
o:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = bJ ^ aM
	aR = 4
p:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(Z&255<<2)), 14736624, 4)))
	aS = bK ^ i(u(Z)>>8)
	aT = aR + -1
	if aT != 0 {
		Z = aS
		aR = aT
		goto p
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aa = aO ^ bL ^ aS
	aU = 4
q:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aa&255<<2)), 14736624, 4)))
	aV = bM ^ i(u(aa)>>8)
	aW = aU + -1
	if aW != 0 {
		aa = aV
		aU = aW
		goto q
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ab = aN ^ bN ^ aV
	aX = 4
r:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ab&255<<2)), 14736624, 4)))
	aY = bO ^ i(u(ab)>>8)
	aZ = aX + -1
	if aZ != 0 {
		ab = aY
		aX = aZ
		goto r
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ac = aP ^ bP ^ aY
	a0 = 4
s:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac&255<<2)), 14736624, 4)))
	a1 = bQ ^ i(u(ac)>>8)
	a2 = a0 + -1
	if a2 != 0 {
		ac = a1
		a0 = a2
		goto s
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a3 = 4
	ad = aQ ^ bR ^ a1
t:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ad&255<<2)), 14736624, 4)))
	a4 = bS ^ i(u(ad)>>8)
	a5 = a3 + -1
	if a5 != 0 {
		a3 = a5
		ad = a4
		goto t
	}
	ae = n + 20
	E = T*-20 + A
	af = a4
l:
	if u(E) < 8 {
		bh = ae
		ai = E
		aj = af
		goto u
	}
	c = ae
	a6 = E
	ag = af
v:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = 255
	d = 2
	bU = *I(p.Add(a, base.MemoryEA(m, v(u((bT^ag)&f<<(uint(d)%32))), 14736624, 4)))
	e = 8
	a7 = bU ^ i(u(ag)>>(uint(e)%32))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u((bV^a7)&f<<(uint(d)%32))), 14736624, 4)))
	a8 = i(u(a7)>>(uint(e)%32)) ^ bW
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u((bX^a8)&f<<(uint(d)%32))), 14736624, 4)))
	a9 = i(u(a8)>>(uint(e)%32)) ^ bY
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u((bZ^a9)&f<<(uint(d)%32))), 14736624, 4)))
	ba = i(u(a9)>>(uint(e)%32)) ^ b0
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u((b1^ba)&f<<(uint(d)%32))), 14736624, 4)))
	bb = i(u(ba)>>(uint(e)%32)) ^ b2
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u((b3^bb)&f<<(uint(d)%32))), 14736624, 4)))
	bc = i(u(bb)>>(uint(e)%32)) ^ b4
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u((b5^bc)&f<<(uint(d)%32))), 14736624, 4)))
	bd = i(u(bc)>>(uint(e)%32)) ^ b6
	be = 7
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+be)), 0, 1))))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u((b7^bd)&f<<(uint(d)%32))), 14736624, 4)))
	bf = i(u(bd)>>(uint(e)%32)) ^ b8
	bg = c + e
	ah = a6 + -8
	if u(be) < u(ah) {
		c = bg
		a6 = ah
		ag = bf
		goto v
	}
	bh = bg
	ai = ah
	aj = bf
u:
	if ai == 0 {
		bl = aj
		goto w
	}
	ak = bh
	bi = ai
	al = aj
x:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u((b9^al)&255<<2)), 14736624, 4)))
	bj = ca ^ i(u(al)>>8)
	bk = bi + -1
	if bk != 0 {
		ak = ak + 1
		bi = bk
		al = bj
		goto x
	}
	bl = bj
w:
	bm = bl ^ -1
	goto k
m:
	L = q + 1
	N = q
	O = r
	P = K
y:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u((bs^P)&255<<2)), 14736624, 4)))
	Q = bt ^ i(u(P)>>8)
	as = 1
	R = N + as
	S = O + -1
	if O == as {
		s = R
		z = Q
		A = S
		goto c
	}
	if L&3 != 0 {
		L = L + 1
		N = R
		O = S
		P = Q
		goto y
	}
	s = R
	z = Q
	A = S
	goto c
n:
	D = 0
	au = z
	av = D
	aw = at
	ax = D
	ay = D
	az = D
	g = s
z:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aA = bu ^ az
	t = 255
	w = 2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aA&t<<(uint(w)%32))), 14737648, 4)))
	bw = *I(p.Add(a, v(u(g))+12))
	aB = bw ^ ay
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aB&t<<(uint(w)%32))), 14737648, 4)))
	by = *I(p.Add(a, v(u(g))+8))
	aC = by ^ av
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aC&t<<(uint(w)%32))), 14737648, 4)))
	bA = *I(p.Add(a, v(u(g))+4))
	aD = bA ^ ax
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aD&t<<(uint(w)%32))), 14737648, 4)))
	bC = *I(p.Add(a, u(g)))
	aE = bC ^ au
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aE&t<<(uint(w)%32))), 14737648, 4)))
	h = 0
	l = 8
	aF = bD
	aG = bz
	aH = bB
	aI = bx
	aJ = bv
A:
	x = 255
	y = 2
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aA)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[26]))), 0, 4)))
	U = bE ^ aJ
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aB)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[26]))), 0, 4)))
	V = bF ^ aI
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aC)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[26]))), 0, 4)))
	W = bG ^ aG
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aD)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[26]))), 0, 4)))
	X = bH ^ aH
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aE)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[26]))), 0, 4)))
	Y = bI ^ aF
	aK = h + 1024
	if aK != 3072 {
		h = aK
		l = l + 8
		aF = Y
		aG = W
		aH = X
		aI = V
		aJ = U
		goto A
	}
	aL = aw + -1
	if aL != 0 {
		au = Y
		av = W
		aw = aL
		ax = X
		ay = V
		az = U
		g = g + 20
		goto z
	}
	n = s + T*20 + -20
	aM = Y
	aN = W
	aO = X
	aP = V
	aQ = U
	goto o
a:
	return 0
h:
	ch = *I(p.Add(a, u(l1)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	cj = m.T0[ci].(func(*base.Module, i, i, j) i)(m, l1, cc, base.I64_extend_i32_u(F))
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	am = cj
	goto b
}
func Fn44322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, g, q, r, d, h, e, s, t, w, x, y, f, z, A i
	var l, C, D, E, F, G, n, H i
	var K j
	_ = r
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	g = Fn52576(m, l0+144, c+12, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10997232
	r = 11011548
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, 11011548, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	e = -12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, 11011548, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = t
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+e)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	y = 1
	*B(p.Add(a, v(u(l0))+8)) = b(y)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 11011844
	f = l0 + x
	*I(p.Add(a, v(u(l0))+44)) = f + 88
	*I(p.Add(a, v(u(l0))+40)) = f + 40
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	*I(p.Add(a, v(u(l0))+16)) = z & A
	l = *I(p.Add(a, k[27]))
	*I(p.Add(a, u(l0))) = l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 4)))
	D = *I(p.Add(a, k[28]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+C)), 0, 4))) = D
	E = Fn52681(m, l0+132, 11011556, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, u(g))) = 11011536
	*I(p.Add(a, u(l0))) = 11011420
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11011516
	m.G0 = c + 16
	return l0
a:
	return 0
b:
	G = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if H != 1 {
		goto d
	}
	Fn9058(m, n)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+4)) = 0
c:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn44761(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013056
	Fn44762(m, l0)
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
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
		if b == 0 {
		} else {
			Fn9018(m, b, 40)
			a = m.M
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
		if -1 < f {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
			Fn9058(m, g)
			a = m.M
		}
		h = *I(p.Add(a, v(u(l0))+340))
		if -1 < h {
		} else {
			j = *I(p.Add(a, v(u(l0))+344))
			Fn9058(m, j)
			a = m.M
		}
		k = *I(p.Add(a, v(u(l0))+268))
		if -1 < k {
		} else {
			l = *I(p.Add(a, v(u(l0))+272))
			Fn9058(m, l)
			a = m.M
		}
		n = *I(p.Add(a, v(u(l0))+196))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l0))+200))
			Fn9058(m, o)
			a = m.M
		}
		return l0
	}
}
func Fn44772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, l, f, g, h, t, n, o, w, j, d, b, x, k, q i
	var y, z, A, r, e i
	s = m.G0
	c = s - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l == 0 {
		goto a
	}
	f = 1
	g = l
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = 46
	o = Fn9470(m, t, n)
	a = m.M
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if w == n {
		goto e
	}
	j = 0
f:
	if j == 0 {
		e = f
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	b = Fn52206(m, d+12, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	if b == 0 {
		e = f
		goto b
	}
	k = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	q = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(b))+4)) = k + (j - q) + 1
	if d == 0 {
		goto g
	}
	base.MemoryCopy(m, k, q, d)
g:
	y = Fn44780(m, l0, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
	e = f
b:
	m.G0 = c + 16
	return e
a:
	e = 0
	goto b
e:
	j = o
	goto f
c:
	return 0
h:
	r = *I(p.Add(a, u(g)))
	if r != 0 {
		g = r
		goto d
	}
	goto a
	goto a
}
func Fn45561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, j, k, l, n, o, e, q i
	_, _, _ = j, o, q
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 267
	*I(p.Add(a, v(u(b))+8)) = 513077
	c = l0 + 3268
	*I(p.Add(a, v(u(b))+4)) = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	d = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if h == d {
		goto b
	}
a:
	j = Fn9547(m, c, 0)
	a = m.M
b:
	k = 1
	base.AtomicStore32_8(m, l0, i(3348), k)
c:
	l = base.AtomicLoad32_8u(m, l0, i(3348))
	if l != 1 {
		goto d
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if n == 0 {
		o = Fn9520(m, l0+3296, c, 0)
		a = m.M
		goto c
	}
d:
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto e
	}
	q = Fn9550(m, e)
	a = m.M
e:
	m.G0 = b + 16
	return
}
func Fn46385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, q, d, r, e, s, h, k, t, w, x i
	var y, f, z, A i
	var B j
	_ = r
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	n = Fn46386(m, l0, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 1
	if n != 0 {
		f = g
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	q = *I(p.Add(a, v(u(b))+4))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	r = base.B2i32(d < c)
	if d < c {
		goto c
	}
	e = d
d:
	if e == 0 {
		goto e
	}
	s = *I(p.Add(a, u(b)))
	if d < c {
		goto f
	}
	h = b
g:
	k = Fn52155(m, l3, h, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = k
	if k == 0 {
		f = g
		goto b
	}
e:
	f = 0
b:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(b)))
	Fn9058(m, A)
	a = m.M
h:
	m.G0 = b + 16
	return f
a:
	w = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, u(b)))
	Fn9058(m, y)
	a = m.M
i:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	return 0
c:
	e = q
	goto d
f:
	h = s
	goto g
}
func Fn46387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, q, d, r, e, s, h, k, t, w, x i
	var y, f, z, A i
	var B j
	_ = r
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	n = Fn46388(m, l0, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 1
	if n != 0 {
		f = g
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	q = *I(p.Add(a, v(u(b))+4))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	r = base.B2i32(d < c)
	if d < c {
		goto c
	}
	e = d
d:
	if e == 0 {
		goto e
	}
	s = *I(p.Add(a, u(b)))
	if d < c {
		goto f
	}
	h = b
g:
	k = Fn52155(m, l3, h, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = k
	if k == 0 {
		f = g
		goto b
	}
e:
	f = 0
b:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(b)))
	Fn9058(m, A)
	a = m.M
h:
	m.G0 = b + 16
	return f
a:
	w = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, u(b)))
	Fn9058(m, y)
	a = m.M
i:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	return 0
c:
	e = q
	goto d
f:
	h = s
	goto g
}
func Fn46546(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, b, o, q, r, d, s, e, h, k, t, f, w, x, y i
	var g i
	var l j
	_ = s
	n = m.G0
	c = n - 16
	m.G0 = c
	b = Fn9013(m, 32, 9685386)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = 0
	*J(p.Add(a, base.MemoryEA32(m, u(b), 8, 16))) = l
	*I(p.Add(a, u(b))) = 11021644
	*J(p.Add(a, base.MemoryEA32(m, u(b), 20, 28))) = l
	*I(p.Add(a, base.MemoryEA32(m, u(b), 28, 32))) = 0
	*I(p.Add(a, v(u(b))+4)) = b + 8
	*I(p.Add(a, v(u(b))+16)) = b + 20
c:
	q = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	r = *I(p.Add(a, u(l0)))
	d = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 11, 12))))
	s = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = l0
e:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = e
	if d < 0 {
		goto f
	}
	h = d
g:
	k = Fn46673(m, c+12, e+h, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	f = b
i:
	if b == 0 {
		g = f
		goto b
	}
	if k == 0 {
		g = f
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA32(m, u(w), 64, 68)))
	m.T0[x].(func(*base.Module, i))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = c + 16
	return g
a:
	return 0
d:
	e = r
	goto e
f:
	h = q
	goto g
h:
	f = 0
	goto i
}
func Fn47994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, e, o, q, f, r, g, s, t, h, w, j, x, c, y i
	var z, k, l, A, C i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(u(n+31)>>3) & 536870908
	if e == 0 {
	} else {
		o = *I(p.Add(a, u(d)))
		base.MemoryFill(m, o, i(255), e)
	}
	q = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 344, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = i(u(r+31)>>3) & 536870908
	if g == 0 {
	} else {
		s = *I(p.Add(a, u(f)))
		base.MemoryFill(m, s, i(255), g)
	}
	t = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(u(w+31)>>3) & 536870908
	if j == 0 {
	} else {
		x = *I(p.Add(a, u(h)))
		base.MemoryFill(m, x, i(255), j)
	}
	c = *I(p.Add(a, u(l0)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(y)
	z = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+168)) = z
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 4)))
	if l == 0 {
	} else {
		A = *I(p.Add(a, v(u(c))+56))
		C = *I(p.Add(a, v(u(k))+128))
		base.MemoryCopy(m, A, C, l)
	}
	return l0
}
func Fn48763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q i
	var r j
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	Fn48764(m, l2, l0+c, 406314, 4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn48765(m, l2, l0+32, 455618, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn48766(m, l2, l0+40, 469094, 7)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn48766(m, l2, l0+48, 472638, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	Fn48766(m, l2, b+8, 296120, 6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn48767(m, l2, l0+60, 125390, 7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn48768(m, l1, l2, l0+92, 131001, 7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	Fn48764(m, l2, o, 358393, 10)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn49438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, d, x, y i
	var z, A, B, C, e, D, f i
	var E, F, G, H j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = Fn47993(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn51879(m, l0, h, E)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = 1
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	F = m.T0[s].(func(*base.Module, i) j)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = u(F)
	Fn47992(m, b+4, l1, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = l0 + 20
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < x {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, y)
	a = m.M
c:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = G
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 96, 4)))
	H = Fn47993(m, l1, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn48784(m, B, H)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	f = base.B2i32(e == 0)
b:
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn50448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, s, d, e, f, l, t, N, n, o, w, g, q, x, y i
	var z, r, O, A, B, C, h, k, D, E, F, c, G, P, H, J i
	var Q, K i
	L = m.G0
	b = L - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	s = l0 + 56
	*I(p.Add(a, v(u(b))+8)) = s
	d = b + 8
	e = 1024
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l != 0 {
		goto d
	}
	g = e
	q = f
e:
	x = i(u(g) >> 5)
	if u(g) < 32 {
		goto a
	}
	y = x << 2
	if y == 0 {
		goto a
	}
	base.MemoryFill(m, q, i(0), y)
a:
	z = g & 31
	if z == 0 {
		goto f
	}
	r = q + x<<2
	*I(p.Add(a, u(d))) = r
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	A = -1
	*I(p.Add(a, u(r))) = O & (i(u(A)>>(uint(32-z)%32)) ^ A)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if B == C {
		goto b
	}
	h = B
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if u(D) < u(k) {
		goto c
	}
	E = 1024
	if u(E) < u(k) {
		goto h
	}
	F = E
i:
	c = k
j:
	if F == c {
		goto k
	}
	G = s + i(u(c)>>3)&536870908
	P = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = 1
	*I(p.Add(a, u(G))) = i(j(P) | j(H<<(uint(c)%32)))
	J = c + H
	if D+1 == J {
		goto c
	}
	c = J
	goto j
d:
	t = f + 4
	*I(p.Add(a, u(d))) = t
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = 32 - l
	if u(e) < u(n) {
		goto l
	}
	o = n
m:
	w = -1
	*I(p.Add(a, u(f))) = N & (i(base.Ui32(i(-1))>>(uint(n-o)%32))&(w<<(uint(l)%32)) ^ w)
	g = e - o
	q = t
	goto e
l:
	o = e
	goto m
b:
	m.G0 = b + 16
	return
c:
	K = h + 8
	if K != C {
		h = K
		goto g
	}
	goto b
h:
	F = k
	goto i
k:
	Fn12960(m, 424179)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return
}
func Fn50506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, x, y, d i
	var z, A, B, C, D, e, E, F, G, H, K, L, N i
	var O, P, f, Q j
	g = m.G0
	b = Fn46430(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-220)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	O = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + l
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	m.T0[s].(func(*base.Module, i, j))(m, c, O)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	f = Fn46674(m, P)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-220)), 0, 4)))
	d = b + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 168, 4)))
	m.T0[A].(func(*base.Module, i, j))(m, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-220)), 0, 4)))
	e = b + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 176, 4)))
	m.T0[F].(func(*base.Module, i, j))(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return b
b:
	return 0
a:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
}
func Fn50508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, x, y, d i
	var z, A, B, C, D, e, E, F, G, H, K, L, N i
	var O, P, f, Q j
	g = m.G0
	b = Fn46432(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-220)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	O = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + l
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	m.T0[s].(func(*base.Module, i, j))(m, c, O)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	f = Fn46674(m, P)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-220)), 0, 4)))
	d = b + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 168, 4)))
	m.T0[A].(func(*base.Module, i, j))(m, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-220)), 0, 4)))
	e = b + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 176, 4)))
	m.T0[F].(func(*base.Module, i, j))(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return b
b:
	return 0
a:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
}
func Fn50512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, x, y, d i
	var z, A, B, C, D, e, E, F, G, H, K, L, N i
	var O, P, f, Q j
	g = m.G0
	b = Fn46439(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-148)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	O = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + l
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	m.T0[s].(func(*base.Module, i, j))(m, c, O)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	f = Fn46674(m, P)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-148)), 0, 4)))
	d = b + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 80, 4)))
	m.T0[A].(func(*base.Module, i, j))(m, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-148)), 0, 4)))
	e = b + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 88, 4)))
	m.T0[F].(func(*base.Module, i, j))(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return b
b:
	return 0
a:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
}
func Fn50990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51131(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn50997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51130(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn50999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51129(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51127(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51126(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51125(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51124(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51123(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51122(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51121(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51120(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51119(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51118(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51117(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51132(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51128(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y j
	_ = n
	c = m.G0
	if l1 == l0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	d = l1 + 4
	if b&1 == 0 {
		goto e
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
f:
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
c:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return
d:
	Fn51116(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, d, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	goto f
g:
	m.G0 = c
	n = Fn9042(m, i(x))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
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
func Fn51303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, f, s, j, k, b, d, g, t, w, c, x, y, z, A i
	var B, C, D, E, F, G, H, h, l, e, J, n, o i
	_ = J
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 412, 4)))
	f = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == k {
		goto c
	}
	b = j
	d = 1
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		goto e
	}
	c = 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != l1 {
		h = d
		goto b
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != l2 {
		h = d
		goto b
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 64, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = d + 1
b:
	l = b + 4
	e = *I(p.Add(a, v(u(f))+4))
	J = base.B2i32(b == e)
	if b == e {
		goto g
	}
	n = l
h:
	if b == e {
		goto i
	}
	o = l
j:
	if o != k {
		b = n
		d = h
		goto d
	}
c:
	return
a:
	return
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-164)), 0, 4)))
	c = g + w
	goto f
g:
	n = b
	goto h
i:
	o = e
	goto j
}
func Fn51572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, g, A, h, k, l, n, o, q, C, r, s, t, D i
	var w, x, e, E, F, G, H, y i
	var K, L, z, N, O j
	if l0 == l1 {
	} else {
		c = l2
		d = l0
		for {
			K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
			f = 16
			g = d + f
			A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = A
			h = 8
			k = d + h
			L = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = L
			l = 0
			*I(p.Add(a, u(g))) = l
			z = 0
			*J(p.Add(a, u(k))) = z
			n = 24
			N = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = N
			o = 40
			q = d + o
			C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4))) = C
			r = 32
			s = d + r
			O = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = O
			*J(p.Add(a, u(s))) = z
			*I(p.Add(a, u(q))) = l
			t = 44
			D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))) = b(D)
			w = 48
			x = d + w
			if x != l1 {
				c = c + w
				d = x
				continue
			}
			break
			break
		}
		e = l0
		for {
			E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
			if -1 < E {
			} else {
				F = *I(p.Add(a, v(u(e))+32))
				Fn9058(m, F)
				a = m.M
			}
			G = i(*S(p.Add(a, v(u(e))+19)))
			if -1 < G {
			} else {
				H = *I(p.Add(a, v(u(e))+8))
				Fn9058(m, H)
				a = m.M
			}
			y = e + 48
			if y != l1 {
				e = y
				continue
			}
			break
			break
		}
	}
	return
}
func Fn51687(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, h i
	var e, f j
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 128, 4))) = 11110144
	a = Fn48753(m, l0, 11108680)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*I(p.Add(c, v(u(l0))+128)) = 11108428
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 11108004
	d = 2
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 148, 4))) = d
	*J(p.Add(c, v(u(a))+140)) = 4294967297
	h = 0
	*B(p.Add(c, v(u(a))+136)) = b(h)
	*I(p.Add(c, v(u(a))+132)) = d
	base.MemoryFill(m, a+152, i(0), i(48))
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 208, 8))) = e
	*I(p.Add(c, v(u(a))+200)) = 11021644
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 8))) = e
	*I(p.Add(c, v(u(a))+204)) = a + 208
	*I(p.Add(c, v(u(a))+216)) = a + 220
	base.MemoryFill(m, a+228, i(0), i(52))
	f = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a+288)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 280, 8))) = f
	return a
}
func Fn52013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, k, l, c, d, n, g, o, q, r, s, t, w, e i
	var x j
	_ = s
	f = 0
	h = m.G0
	b = h - 144
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(144))
	k = Fn52202(m, l1, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		e = f
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if 1048576 < u(c) {
		e = f
		goto a
	}
	d = Fn9055(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		e = f
		goto a
	}
	g = Fn52214(m, l1, 67108864, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if g < 0 {
		goto d
	}
	q = Fn52218(m, g, d, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = Fn52215(m, g, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if q != c {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = d
a:
	m.G0 = b + 144
	return e
b:
	return 0
d:
	Fn9058(m, d)
	a = m.M
	e = 0
	goto a
c:
	w = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto b
}
func Fn52028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, h, k, c, l, n, o, q, r, s, d, t, A, w, e i
	var b, x, C, f, y, g j
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if z != 0 {
		g = 0
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, u(l0)))
	if 1 <= k {
		goto c
	}
	q = h
	y = 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = y
	r = 0
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 1 {
		e = r
		goto b
	}
	d = q
	t = s + 9
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if A == 0 {
		goto f
	}
	return 1
b:
	return e
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
	e = 2
	goto b
c:
	c = h
	l = k + 9
	b = 0
g:
	x = -1
	if 18446744073 < v(b) {
		g = x
		goto a
	}
	C = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	f = b*1000000000 + C
	if v(f) < v(b) {
		g = x
		goto a
	}
	n = c + 4
	o = l + -9
	if 9 < o {
		c = n
		l = o
		b = f
		goto g
	}
	q = n
	y = f
	goto d
f:
	w = t + -9
	if 9 < w {
		d = d + 4
		t = w
		goto e
	}
	e = r
	goto b
}
func Fn52071(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, h, k, d j
	var r, s, t, e, w, x, y, z, A, f, C, l, g i
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = n + base.I64_extend_i32_u(r-s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if t != 1 {
		goto b
	}
	e = 0
	o = Fn52078(m, l0, c, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o == -1 {
		g = e
		goto c
	}
	x = 0
	*B(p.Add(a, v(u(l0))+140)) = b(x)
b:
	q = *J(p.Add(a, v(u(l0))+8))
	h = q - c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	k = base.I64_extend_i32_u(y - base.I32_wrap_i64(c)&4095)
	if v(h) < v(k) {
		goto d
	}
	d = k
e:
	if d != 0 {
		goto f
	}
	g = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = g
	return g
a:
	return 0
f:
	z = *I(p.Add(a, v(u(l0))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	f = Fn52088(m, l0, z, base.I32_wrap_i64(d), A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != -1 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+144)) = -1
	return 0
d:
	d = h
	goto e
g:
	*J(p.Add(a, u(l0))) = c
	l = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+16)) = l
	*I(p.Add(a, v(u(l0))+20)) = l + f
	return f
}
func Fn52242(m *base.Module) int32 {
	a := m.M
	var P, Q, R, S, c, x, y, T, U, d, z, A, V, W, e, C i
	var D, X, Y, f, E, F, Z, aa, g, G, H, ab, ac, h, K, L i
	var ad, ae, l, N, O i
	var n, af, ag, ah, o, ai, aj, ak, q, al, am, an, r, ao, ap, aq j
	var s, ar, as, at, t, au, av, aw, w, ax, ay, az j
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))))
	if P != 0 {
	} else {
		Q = 0
		R = 1
		*B(p.Add(a, k[29])) = b(R)
		*I(p.Add(a, k[30])) = Q
		S = m.G0
		c = S - 32
		x = c + 16
		n = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = n
		y = c + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
		af = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400788, 0, 8))) = af
		ag = *J(p.Add(a, u(x)))
		*J(p.Add(a, base.MemoryEA(m, 18400796, 0, 8))) = ag
		ah = *J(p.Add(a, u(y)))
		*J(p.Add(a, base.MemoryEA(m, 18400804, 0, 8))) = ah
		T = 0
		*I(p.Add(a, k[31])) = T
		U = m.G0
		d = U - 32
		z = d + 16
		o = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = o
		A = d + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = o
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = o
		ai = *J(p.Add(a, v(u(d))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400816, 0, 8))) = ai
		aj = *J(p.Add(a, u(z)))
		*J(p.Add(a, base.MemoryEA(m, 18400824, 0, 8))) = aj
		ak = *J(p.Add(a, u(A)))
		*J(p.Add(a, base.MemoryEA(m, 18400832, 0, 8))) = ak
		V = 0
		*I(p.Add(a, k[32])) = V
		W = m.G0
		e = W - 32
		C = e + 16
		q = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = q
		D = e + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = q
		al = *J(p.Add(a, v(u(e))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400844, 0, 8))) = al
		am = *J(p.Add(a, u(C)))
		*J(p.Add(a, base.MemoryEA(m, 18400852, 0, 8))) = am
		an = *J(p.Add(a, u(D)))
		*J(p.Add(a, base.MemoryEA(m, 18400860, 0, 8))) = an
		X = 0
		*I(p.Add(a, k[33])) = X
		Y = m.G0
		f = Y - 32
		E = f + 16
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = r
		F = f + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = r
		ao = *J(p.Add(a, v(u(f))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400732, 0, 8))) = ao
		ap = *J(p.Add(a, u(E)))
		*J(p.Add(a, base.MemoryEA(m, 18400740, 0, 8))) = ap
		aq = *J(p.Add(a, u(F)))
		*J(p.Add(a, base.MemoryEA(m, 18400748, 0, 8))) = aq
		Z = 0
		*I(p.Add(a, k[34])) = Z
		aa = m.G0
		g = aa - 32
		G = g + 16
		s = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = s
		H = g + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = s
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = s
		ar = *J(p.Add(a, v(u(g))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400704, 0, 8))) = ar
		as = *J(p.Add(a, u(G)))
		*J(p.Add(a, base.MemoryEA(m, 18400712, 0, 8))) = as
		at = *J(p.Add(a, u(H)))
		*J(p.Add(a, base.MemoryEA(m, 18400720, 0, 8))) = at
		ab = 0
		*I(p.Add(a, k[35])) = ab
		ac = m.G0
		h = ac - 32
		K = h + 16
		t = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = t
		L = h + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = t
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = t
		au = *J(p.Add(a, v(u(h))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400760, 0, 8))) = au
		av = *J(p.Add(a, u(K)))
		*J(p.Add(a, base.MemoryEA(m, 18400768, 0, 8))) = av
		aw = *J(p.Add(a, u(L)))
		*J(p.Add(a, base.MemoryEA(m, 18400776, 0, 8))) = aw
		ad = 0
		*I(p.Add(a, k[36])) = ad
		ae = m.G0
		l = ae - 32
		N = l + 16
		w = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = w
		O = l + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = w
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = w
		ax = *J(p.Add(a, v(u(l))+8))
		*J(p.Add(a, base.MemoryEA(m, 18400872, 0, 8))) = ax
		ay = *J(p.Add(a, u(N)))
		*J(p.Add(a, base.MemoryEA(m, 18400880, 0, 8))) = ay
		az = *J(p.Add(a, u(O)))
		*J(p.Add(a, base.MemoryEA(m, 18400888, 0, 8))) = az
	}
	return 0
}
func Fn52302(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, k, g, l, n, d, f, h, o, q, j, r, s, t i
	var w, x i
	_, _ = n, x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = *I(p.Add(a, v(u(l0))+12))
	c = b + 12
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k&15 != 0 {
		goto d
	}
	g = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if l == g {
		goto e
	}
d:
	n = Fn9547(m, c, 0)
	a = m.M
e:
	d = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = d
g:
	if e < 8 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if h == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[h].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
	Fn52301(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn9550(m, c)
	a = m.M
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if j == 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[j].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
h:
	if e != 5 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, v(u(b))+76)) = t + -1
	goto a
f:
	if !(5 < e) {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = d
	goto g
b:
	return
}
func Fn52349(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, n, b, o, q, r, s, e, f, t, w, x, g, y i
	var z, A, B, h i
	var d j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u(k-c) < 32 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 32
	b = c
c:
	if b != 0 {
		goto d
	}
	return 0
b:
	l = Fn52150(m, l0, 32)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto c
	}
a:
	return 0
d:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = d
	o = Fn52350(m, l0, 1089402, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn52350(m, l0, 1089382, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = o + r
	f = Fn9252(m, 927166)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		g = e
		goto e
	}
	w = Fn52350(m, l0, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w + e
e:
	y = Fn52350(m, l0, 9359917, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn52350(m, l0, 1089316, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if y+g|A != 0 {
		goto f
	}
	h = b
g:
	return h
f:
	h = 0
	goto g
}
func Fn52670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, c, o, q, e, k, l, f, g, h i
	var r j
	n = m.G0
	d = n - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, u(c))) = 11147436
	q = i(*B(p.Add(a, v(u(c))+82)))
	if q != 1 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, v(u(c))+8))
	if u(e) < u(k) {
		goto d
	}
	r = *J(p.Add(a, v(u(c))+24))
	if 3 < v(r-base.I64_extend_i32_s(e-k)) {
		goto e
	}
d:
	*I(p.Add(a, v(u(c))+92)) = 0
	g = 163899
f:
	*I(p.Add(a, v(u(c))+32)) = g
	h = g
a:
	*B(p.Add(a, v(u(c))+82)) = b(base.B2i32(h == 0))
c:
	m.G0 = d + 16
	return c
b:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = e + 4
	*I(p.Add(a, v(u(c))+92)) = l
	f = *I(p.Add(a, v(u(c))+32))
	if l != 0 {
		h = f
		goto a
	}
	if f != 0 {
		h = f
		goto a
	}
	g = 456149
	goto f
}
func Fn52892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, f, g, h, t, w, j, x, y, z, A, k, c, d, l, n i
	var C, o, D, E, q, e, F, r, b i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+l6<<2)), 0, 4)))
	if l0 != 0 {
		goto d
	}
	g = 0
	if l1 == g {
		goto c
	}
	b = g
a:
	return b
b:
	b = f
	goto a
c:
	h = i(1) << (uint(l6&7) % 32)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	j = i(u(l6) >> 3)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+j)), 0, 1))))
	if h&x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 344, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+j)), 0, 1))))
	k = h & A
	if k != 0 {
		goto e
	}
	c = 0
f:
	if l3 == 0 {
		b = c
		goto a
	}
	if k != 0 {
		b = c
		goto a
	}
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	o = i(u(C)>>13) & 1023
	if o == d {
		b = d
		goto a
	}
	D = *I(p.Add(a, v(u(l))+64))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	q = o
	e = E
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if D+(l6-l7)*24 == F {
		goto b
	}
	r = q + -1
	if r == 0 {
		b = d
		goto a
	}
	q = r
	e = e + 12
	goto g
d:
	if l2 != 0 {
		goto b
	}
	goto c
e:
	c = f
	goto f
}
func Fn52964(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, t, w, x, g, c, f, y, h, j, k, z, l, n, o i
	var A, C, D, e, E, q, F, G, H, J, K, L, N, O, P, Q i
	var R, S, r i
	_ = C
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 4)))
	if s == 0 {
		c = d
		goto b
	}
	t = *I(p.Add(a, v(u(d))+96))
	if t != 0 {
		c = d
		goto b
	}
	w = Fn53981(m, d, 762230, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = w
	c = g
b:
	f = *I(p.Add(a, v(u(l0))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	if y&1 != 0 {
		k = 4
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if h&4096 != 0 {
		goto d
	}
	j = i(u(h)>>11) & 4
e:
	k = j
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	if l == 1 {
		goto f
	}
	n = 0
g:
	if l == 2 {
		goto h
	}
	o = n
i:
	*I(p.Add(a, v(u(c))+228)) = o
	A = *I(p.Add(a, v(u(l0))+28))
	C = Fn55778(m, A, 2, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+28))
	Fn53886(m, e, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	if q&1 == 0 {
		goto j
	}
	F = q & 254
	*B(p.Add(a, v(u(e))+212)) = b(F)
j:
	Fn53889(m, e, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if H&4 == 0 {
		goto k
	}
	J = *I(p.Add(a, v(u(l0))+28))
	K = *I(p.Add(a, u(l0)))
	L = Fn52946(m, J, 0, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		r = -1
		goto l
	}
k:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, v(u(l0))+28))
	Q = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn52950(m, O, P, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
l:
	return r
a:
	return 0
d:
	j = 2
	goto e
f:
	n = 2
	goto g
h:
	o = 4
	goto i
}
func Fn53520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, c, q, f, g, h, r, k, l, b, s, n, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, d i
	var K j
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < e {
		goto c
	}
	g = f
d:
	if g == 0 {
		d = e
		goto a
	}
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if k < h {
		goto e
	}
	l = k
f:
	if l == 0 {
		d = h
		goto a
	}
	b = Fn53516(m, c+8, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	n = Fn53519(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	G = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < G {
		d = n
		goto a
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
	d = n
a:
	m.G0 = c + 32
	return d
c:
	g = q
	goto d
e:
	l = r
	goto f
g:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, y, z&2147483647)
	a = m.M
i:
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
b:
	return 0
	goto b
}
func Fn53524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, c, q, f, g, h, r, k, l, b, s, n, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, d i
	var K j
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < e {
		goto c
	}
	g = f
d:
	if g == 0 {
		d = e
		goto a
	}
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if k < h {
		goto e
	}
	l = k
f:
	if l == 0 {
		d = h
		goto a
	}
	b = Fn53516(m, c+8, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	n = Fn53523(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	G = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < G {
		d = n
		goto a
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
	d = n
a:
	m.G0 = c + 32
	return d
c:
	g = q
	goto d
e:
	l = r
	goto f
g:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, y, z&2147483647)
	a = m.M
i:
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
b:
	return 0
	goto b
}
func Fn53568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, e, g, h, w, x, j, k, y, z, l, n, o, b, c i
	var q, A, d, B, r i
	var C f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if s == 0 {
	} else {
		t = *I(p.Add(a, v(u(l0))+8))
		Fn53617(m, l0, t)
		a = m.M
		e = 0
		*I(p.Add(a, v(u(l0))+8)) = e
		g = *I(p.Add(a, v(u(l0))+4))
		if g == e {
		} else {
			h = g << 2
			if h == 0 {
			} else {
				w = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, w, i(0), h)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = 0
	*I(p.Add(a, u(l1))) = j
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = x
	if k == j {
	} else {
		y = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, k, y<<2)
		a = m.M
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = z
	l = 0
	*I(p.Add(a, v(u(l1))+4)) = l
	C = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = C
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = n
	o = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = o
	if o == l {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
		c = *I(p.Add(a, v(u(l0))+4))
		q = c + -1
		if c&q != 0 {
			if u(b) < u(c) {
				d = b
			} else {
				A = base.I32_rem_u_s(b, c)
				d = A
			}
		} else {
			d = q & b
		}
		B = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(B+d<<2)), 0, 4))) = l0 + 8
		r = 0
		*I(p.Add(a, v(u(l1))+12)) = r
		*I(p.Add(a, v(u(l1))+8)) = r
	}
	return
}
func Fn53601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, l, b i
	var n, o, q, r, s, t, w, x j
	_, _ = d, l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 1 {
		goto b
	}
	d = 0
	n = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = n
	o = *J(p.Add(a, k[40]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = o
	q = *J(p.Add(a, k[41]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = q
	r = *J(p.Add(a, k[42]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = r
a:
	b = 1
c:
	return b
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		base.MemoryCopy(m, l2, i(1234024), i(33))
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 2 {
		b = 0
		goto c
	}
	l = 0
	s = *J(p.Add(a, base.MemoryEA(m, 0, 1273726, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = s
	t = *J(p.Add(a, k[37]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = t
	w = *J(p.Add(a, k[38]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = w
	x = *J(p.Add(a, k[39]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = x
	goto a
}
func Fn53820(m *base.Module) int32 {
	a := m.M
	var g, h, b, l, n, o, q, c, r, d, s, f, t, w, x, y i
	var e i
	var z j
	_, _ = l, x
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	l = base.AtomicFence(m)
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18459572, 4)))
	o = *I(p.Add(a, k[43]))
	if n != o {
		e = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 367
	*I(p.Add(a, v(u(b))+8)) = 518928
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	Fn52839(m, 18406572, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = i(*B(p.Add(a, k[44])))
	if c != 1 {
		goto c
	}
	r = 1
	base.AtomicStore32_8(m, i(0), i(14853744), r)
c:
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18406572), 4))), u(d))
	s = base.AtomicLoad32_8u(m, d, i(18406600))
	if s != 1 {
		e = c
		goto a
	}
	f = 0
	base.AtomicStore32_8(m, f, i(18406600), f)
	t = *I(p.Add(a, k[45]))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = y + 1
	e = c
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn53980(m *base.Module) {
	a := m.M
	var c, b, r, d, f, g, h, s, j, l, t, n, o, q, w, x i
	var y, e, z i
	c = 0
	b = Fn59044(m, 1071561, c, 1, c, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	f = 1
	g = 1023
	*I(p.Add(a, v(u(b))+52)) = (d+f)&g | d&-1024
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(b))+56)) = (h+1024)&1047552 | h&-1047553
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	j = d & g
	l = 255
	Fn59047(m, s+j*24, j, 2, 260, 8, f, -1, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = 0
	o = 1071561
	q = Fn59045(m, o, o, n, n, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18406840, 4))) = q
	x = *I(p.Add(a, v(u(b))+64))
	Fn59038(m, q, b, x, 0, 1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = *I(p.Add(a, k[47]))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = b
		z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
		*I(p.Add(a, v(u(e))+44)) = z | 1048576
		return
	}
a:
	return
}
func Fn54097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, t, d, j, e, f, w, k, l, n, o, q, x, r i
	var y, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g+-16)
		a = m.M
	}
	c = i(u(l2) >> 1)
	h = Fn9055(m, c+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
	d = h + 16
	if 1 < u(l2) {
		j = 0
		if c == j {
		} else {
			base.MemoryFill(m, d, i(0), c)
		}
		*I(p.Add(a, u(l0))) = d
		e = l1
		f = j
		for {
			w = *I(p.Add(a, u(l0)))
			k = -48
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
			if u(l+k) < 10 {
				n = k
			} else {
				n = -87
			}
			o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if u(o+-48) < 10 {
				q = 0
			} else {
				q = 9
			}
			x = n + l + (q+o)<<4
			*B(p.Add(a, base.MemoryEA(m, v(u(w+f)), 0, 1))) = b(x)
			r = f + 1
			if c != r {
				e = e + 2
				f = r
				continue
			}
			break
			break
		}
		y = *I(p.Add(a, u(l0)))
		s = y
	} else {
		*I(p.Add(a, u(l0))) = d
		s = d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	return s
}
func Fn54268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, g, b, h, s, k, l, c, t, w, d, e, f, n, x i
	var y, o, z, A, B, C, D, E i
	var F j
	_, _ = y, C
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if q != 2 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = r
e:
	x = *I(p.Add(a, v(u(l0))+12))
	y = Fn9465(m, n, x)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, o, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = E
	return
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn9478(m, s)
	a = m.M
	l = k&-8 + 8
	F = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(l)) <= v(F) {
		d = b
		e = h
		goto b
	}
	c = Fn59052(m, g, k+1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	f = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	n = f
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + l
	f = d + e
	goto g
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = w
	goto b
a:
	return
}
func Fn54269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, g, b, h, s, k, l, c, t, w, d, e, f, n, x i
	var y, o, z, A, B, C, D, E i
	var F j
	_, _ = y, C
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if q != 2 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = r
e:
	x = *I(p.Add(a, v(u(l0))+28))
	y = Fn9465(m, n, x)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = *I(p.Add(a, v(u(l0))+32))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, o, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = E
	return
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = Fn9478(m, s)
	a = m.M
	l = k&-8 + 8
	F = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(l)) <= v(F) {
		d = b
		e = h
		goto b
	}
	c = Fn59052(m, g, k+1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	f = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	n = f
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + l
	f = d + e
	goto g
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = w
	goto b
a:
	return
}
func Fn54287(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var l, t, b, n, o, w, q, x, d, r, e, s, f, y, z, g i
	var h, c, k, A, C i
	var D j
	_ = A
	l = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	n = 47
	o = Fn9470(m, l1, n)
	a = m.M
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if w == n {
		goto b
	}
	q = l
c:
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18407324), 4))), base.Ui32(i(1))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = q - l1
	s = (e + 47) & -8
	D = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(r)+base.I64_extend_i32_u(s)) <= v(D) {
		g = d
		h = r
		goto d
	}
	f = Fn59052(m, l0, e+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		c = l
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	g = f
	h = z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = h + s
	c = g + h
e:
	k = e + 1
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, c, l1, k)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = x + 1
	*J(p.Add(a, u(b))) = l2
	A = Fn9423(m, c+k, 39, 51131, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = b + 16
	return c
b:
	q = o
	goto c
a:
	return 0
}
func Fn55070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, q, f, r, g, s, h, t, d i
	var w, x, y, k, e, z, l, A j
	n = m.G0
	c = n - 48
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = Fn57619(m, o, w, q, x, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 10 {
		d = f
		goto b
	}
	y = *J(p.Add(a, v(u(l1))+40))
	k = base.I64_extend_i32_u(l3)
	*J(p.Add(a, v(u(l1))+40)) = y + k
	l = k
d:
	A = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+40)) = A + l
	d = 10
b:
	m.G0 = c + 48
	return d
c:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = e
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = g
	*J(p.Add(a, v(u(c))+36)) = e
	*B(p.Add(a, v(u(c))+16)) = b(g)
	*J(p.Add(a, v(u(c))+8)) = 2207613190656
	*J(p.Add(a, v(u(c))+20)) = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	h = Fn57613(m, c+8, 410541, s, l2, z, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 10 {
		d = h
		goto b
	}
	l = base.I64_extend_i32_u(l3)
	goto d
a:
	return 0
}
func Fn55117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, l, d, n, o, e, c, q, f, r, s, t, w, x i
	var y, z, A, B i
	var C, g, D, E, F, G, H j
	_, _, _, _ = r, t, y, A
	h = m.G0
	b = h - 160
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 16
	n = Fn55118(m, k, l, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 2
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	g = -512
	e = *I(p.Add(a, v(u(l0))+4))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	F = base.I64_rem_u_s(C&g-D&g, E+-2048)
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = F + 2048
	c = Fn52838(m, b+8, 3, 11841)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	f = c + 4
	r = Fn9639(m, f, 1549773, 33)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	t = Fn8127(m, f, G)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = Fn59015(m, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 160
		return n
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = Fn59015(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn55201(m *base.Module, l0 int32, l1 int32) {
	var e u
	a := m.M
	var d, y, f, h, z, g, j, A, b, k, C, D, E, l, n, F i
	var G, H, J, o, q, K, L, N, r, O, P, Q, R, S, c, s i
	var T, V, W, t, X, Y, Z, aa, ab, w, ac, x, ad i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	g = h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto d
	}
c:
	if l1 != 10 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 792, 4)))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(204), 4)))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C+k&D<<3, i(0), 4)))))
	l = E + (k ^ -1)
	if l < 1 {
		q = l
		goto f
	}
g:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(204), 4)))))
	F = *I(p.Add(a, v(u(b))+64))
	G = *I(p.Add(a, v(u(b))+68))
	H = 0
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F+n&G<<3, i(0), 4)))))
	o = J + (n ^ -1)
	if H < o {
		goto g
	}
	q = o
f:
	if q != 0 {
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 816, 1))))
	if K == 3 {
		goto b
	}
	Fn58989(m, 771109, 505913, 892)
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
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = ab
h:
	Fn55198(m, d, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ad != 0 {
		w = x
		goto h
	}
	return
e:
	N = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	P = *I(p.Add(a, u(r)))
	Fn55203(m, O, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 664, 4)))
	Fn55204(m, R, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 792, 4)))
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T+s&V<<3, i(0), 4)))))
	if W+(s^-1) < 1 {
		goto i
	}
j:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	X = *I(p.Add(a, v(u(c))+64))
	Y = *I(p.Add(a, v(u(c))+68))
	Z = 0
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X+t&Y<<3, i(0), 4)))))
	if Z < aa+(t^-1) {
		goto j
	}
i:
	goto b
	goto b
}
func Fn55229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, e, d, f, o, j, k, g, q, r, l, s, h, t i
	var w, x, y, z i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = n + (b - c)
	if b == c {
		h = b
		goto a
	}
	d = b
	f = e
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
	*I(p.Add(a, u(d))) = 0
	j = 4
	k = d + j
	if k != c {
		d = k
		f = f + j
		goto b
	}
	g = b
c:
	q = Fn8048(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	l = 4
	if q+l != c {
		g = g + l
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	h = s
a:
	*I(p.Add(a, v(u(l1))+4)) = e
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l1))+4)) = h
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, v(u(l1))+8)) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y
	*I(p.Add(a, v(u(l1))+12)) = x
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = z
	return
d:
	return
}
func Fn55255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, k, c, d, l, n, o, q i
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	b = i(u(f)>>13) & 1023
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	if l3 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
d:
	if l2 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l1 == n {
		goto a
	}
	Fn58989(m, 35671, 340212, 52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	if j&67108864 != 0 {
		goto g
	}
	c = 10
h:
	d = i(u(h)>>(uint(c)%32)) & 1023
	*I(p.Add(a, v(u(l0))+8)) = d
	if u(b) <= u(d) {
		goto d
	}
	Fn58989(m, 164822, 340212, 51)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto e
g:
	c = 20
	goto h
f:
	return 0
}
func Fn55342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, h, e, j, k, l, f, n, o, q, r, s, t, w, x, y i
	var z, A, b, C, D, E, d, F, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if h != 1 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+28))
	j = *I(p.Add(a, v(u(c))+32))
	if e == j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 356, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if f == 10 {
		goto b
	}
	n = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 304, 4))) = 0
	o = Fn55336(m, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 33, 1))))
	if s&16 == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = 10
		goto d
	}
	z = Fn55339(m, l0, l2, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return z
	}
a:
	return 0
d:
	return g
e:
	b = Fn55340(m, l0, l1, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 10 {
		d = b
		goto c
	}
	if b == 1001 {
		d = b
		goto c
	}
	if b == 1502 {
		d = b
		goto c
	}
	D = Fn55336(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
c:
	Fn55300(m, l0+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = d
	goto d
}
func Fn55728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, e, w, h, f, x, g, y, j, c, z, A, C, l, D i
	var n, o, E, F, d, G, H, J, K, L, N, O, q, r, P i
	_ = F
	s = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = w
	h = e + 8
	f = e + 15
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(s)
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x != 3 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	y = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	*I(p.Add(a, u(h))) = j
	c = j
d:
	if c == 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 452, 1))))
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5848, 4)))
	if A != 0 {
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6588, 1))))
	if C&16 != 0 {
		goto e
	}
	l = i(*B(p.Add(a, v(u(c))+v(k[48]))))
	D = i(*B(p.Add(a, v(u(c))+v(k[49]))))
	if D == 0 {
		goto f
	}
	o = l
g:
	*B(p.Add(a, u(f))) = b(o)
h:
	d = *I(p.Add(a, v(u(e))+8))
	if d == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5848, 4)))
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 452, 1))))
	if H != 0 {
		goto a
	}
	if l2 != 0 {
		goto i
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 453, 1))) = b(J)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6588, 4)))
	*I(p.Add(a, v(u(d))+v(k[50]))) = K & -21
a:
	m.G0 = e + 16
	return
b:
	goto h
e:
	E = 1
	*B(p.Add(a, u(f))) = b(E)
	F = *I(p.Add(a, v(u(c))+v(k[51])))
	goto b
f:
	n = 1
	if l&n == 0 {
		goto e
	}
	o = n
	goto g
i:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if L != 1 {
		goto a
	}
	N = *I(p.Add(a, v(u(d))+v(k[52])))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 204, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6588, 4)))
	if O|q&4 != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(d))+1792))
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if P != 1 {
		goto j
	}
	if r == 2 {
		goto a
	}
c:
	*I(p.Add(a, v(u(d))+v(k[50]))) = q | 4
	goto a
j:
	if r != 1 {
		goto a
	}
	goto c
	goto c
}
func Fn56174(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, h, k, l, d, n, o, q, r, e, s, t, w, x i
	var y j
	f = m.G0
	a = f - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4))) = 11171452
	*I(p.Add(c, v(u(a))+20)) = 23705
	g = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 31, 1))) = b(g)
	*I(p.Add(c, v(u(a))+12)) = a + 31
	Fn54149(m, l0, l1, a+12)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(c, v(u(a))+24))
	e = *I(p.Add(c, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(c, v(u(a))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	x = i(*B(p.Add(c, v(u(a))+31)))
	m.G0 = a + 32
	return x
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	l = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4)))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto e
	}
	n = *I(p.Add(c, v(u(a))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56302(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, l, n, o, q, r, s, t, w i
	var x, y, z i
	_, _, _, _ = n, r, x, y
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if c != 0 {
		goto c
	}
	d = 0
	base.AtomicStore32_8(m, l0, i(5), d)
c:
	e = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if f == e {
		goto d
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if g != -268435456 {
		goto e
	}
d:
	b = 536870912
	h = 0
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b)))
	if j+b <= h {
		goto f
	}
	l = base.AtomicLoad32_8u(m, l0, i(4))
	if l != 1 {
		goto a
	}
	n = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = s + 1
	return
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if t == -536870912 {
		goto g
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if w != -805306368 {
		goto h
	}
g:
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(536870912))))
	return
b:
	return
h:
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn56380(m *base.Module, l0 int32) {
	a := m.M
	var f, h, g, b, l, j, d, n, e, o, k, q, c, r i
	if l0 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == h {
		c = f
		goto b
	}
	g = f
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn56375(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = -1
	*J(p.Add(a, u(b))) = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if d == j {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9018(m, d, n-d)
	a = m.M
e:
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+16)) = e
	o = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, e, o-e)
	a = m.M
f:
	Fn9058(m, b)
	a = m.M
	k = g + 4
	if k != h {
		g = k
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+4))
	c = q
b:
	if c == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, r-c)
	a = m.M
g:
	Fn9058(m, l0)
	a = m.M
a:
	return
d:
	return
}
func Fn57504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, k, l, c, n, o, q, f, g, d, w, x, y, z, r, A i
	var C, s, t i
	var e j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l1 + 4
	f = k
	g = k
a:
	d = Fn9012(m, 56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = e
	*I(p.Add(a, v(u(d))+16)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = e
	*J(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(d))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = d
	z = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	A = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, A, d)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = C + 1
	s = d
	t = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = h
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(n) <= u(l) {
		goto g
	}
	o = *I(p.Add(a, u(c)))
	if o != 0 {
		c = o
		goto b
	}
	f = c
	g = c
	goto a
h:
	f = c
	g = c + 4
	goto a
g:
	if !(u(n) < u(l)) {
		s = c
		t = 0
		goto f
	}
	q = *I(p.Add(a, v(u(c))+4))
	if q != 0 {
		c = q
		goto b
	}
	goto h
d:
	return
}
func Fn57683(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var g, b, h, k, d, l, e, n, o, q, c, r, s i
	var t, f, w j
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 9223372036854775807 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 9223372036854775807
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 999999999
e:
	d = l0 + 16
	Fn53125(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if l2 == 0 {
		goto f
	}
	f = l2
b:
	e = 0
	n = i(*B(p.Add(a, u(l0))))
	if n != 0 {
		c = e
		goto c
	}
	w = *J(p.Add(a, v(u(l0))+8))
	if w != f {
		c = e
		goto c
	}
	o = Fn57678(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	c = 1
c:
	Fn53127(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 16
	return c
g:
	Fn58989(m, 1029054, 505084, 477)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn57681(m, b, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if 1000000000 <= k {
		goto g
	}
	goto e
a:
	return 0
f:
	f = t
	goto b
}
func Fn57997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, g, b, n, o, q, r, s, t, h, w i
	var x, d i
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	k = Fn54492(m, e, 0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	f = 10
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	if g == 0 {
		d = f
		goto b
	}
	b = g
f:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	if n&4 != 0 {
		goto c
	}
	o = Fn54492(m, b, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	Fn52998(m, l1, 1, 1817, 1319238, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn53974(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if h != 0 {
		b = h
		goto f
	}
	d = f
b:
	m.G0 = c + 16
	return d
e:
	if l2 == 0 {
		goto g
	}
	Fn52998(m, l1, 2, 1808, 1315853, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	d = 39
	goto b
a:
	return 0
g:
	Fn52998(m, l1, 2, 1817, 1204442, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn58054(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, n, o, g, q, k, l, r, s, t i
	var d j
	_, _ = n, r
	c = 0
	e = l0 + 16
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4))) = c
	*J(p.Add(a, v(u(l0))+540)) = d
	*J(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = c
	f = l0 + 28
	*I(p.Add(a, u(e))) = f
	*I(p.Add(a, v(u(l0))+12)) = f
	n = 20
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	g = 1
	q = o + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(q))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = d
	k = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4))) = c
	*J(p.Add(a, v(u(l0))+1084)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = c
	l = l0 + 572
	*I(p.Add(a, v(u(l0))+556)) = l
	*I(p.Add(a, u(k))) = l
	r = 564
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(564), 4)))))
	t = s + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(564), 4))), u(t))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1144, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+1100)) = c
	*B(p.Add(a, v(u(l0))+1098)) = b(c)
	*I(p.Add(a, v(u(l0))+1112)) = c
	return l0
}
func Fn58487(m *base.Module, l0 int32) int64 {
	b := m.M
	var f, a, c, g, h, k, d, l, e, n, o, q i
	var r, s j
	f = m.G0
	a = f - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	*I(p.Add(b, v(u(a))+20)) = 11152768
	*I(p.Add(b, v(u(a))+16)) = 23100
	*I(p.Add(b, v(u(a))+8)) = a + 24
	c = 0
b:
	r = j(atomic.LoadUint64(V(p.Add(b, base.AtomicEA(m, l0+56+c, i(0), 8)))))
	g = *I(p.Add(b, v(u(a))+16))
	m.T0[g].(func(*base.Module, i, j))(m, a+8, r)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = c + 64
	if d != 4096 {
		c = d
		goto b
	}
	l = *I(p.Add(b, v(u(a))+20))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto d
	}
	n = *I(p.Add(b, v(u(a))+8))
	m.T0[e].(func(*base.Module, i))(m, n)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	s = *J(p.Add(b, v(u(a))+24))
	m.G0 = a + 32
	return s
c:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, l, n, o, e, f, b, g, d, h, q, x, r, s, t i
	var y i
	var z, k, A, B, C, D, E, F j
	w = m.G0
	c = w - 16
	if l3 < 2 {
		goto a
	}
	l = i(u(l3+-2) >> 1)
	n = l0 + l*24
	z = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = l1 + -24
	k = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if v(z) <= v(k) {
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = B
	f = l
	g = n
	h = o
	e = f
	b = g
	d = h
b:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = C
	q = 16
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4))) = x
	r = 8
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8))) = D
	if e == 0 {
		goto c
	}
	s = i(u(e+-1) >> 1)
	t = l0 + s*24
	E = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if v(k) < v(E) {
		f = s
		g = t
		h = b
		e = f
		b = g
		d = h
		goto b
	}
c:
	*J(p.Add(a, u(b))) = k
	F = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = F
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = y
a:
	return
}
func Fn58924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, b, g, h, l, c, n, o, e, q, r, s, t, w, x i
	var y i
	var z j
	_ = x
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 409
	*I(p.Add(a, v(u(b))+8)) = 503479
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	Fn52839(m, l0+d, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	if u(l1) < u((h-l)>>2) {
		e = 1
		goto b
	}
	c = Fn58926(m, 0, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = c
	if c == 0 {
		goto c
	}
	Fn58927(m, l0+4, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = base.B2i32(c != 0)
b:
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(q))
	r = base.AtomicLoad32_8u(m, l0, i(44))
	if r != 1 {
		goto d
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(44), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = y + 1
d:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn59052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, d, h, j, r, k, e, l, f, n, b, s, g, t i
	var w, x i
	_ = t
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h == o {
		goto c
	}
	j = d&-8 + -56
	if u(l1) <= u(j) {
		e = j
		goto a
	}
	Fn58989(m, 903624, 503096, 377)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = q << 1
	if u(l) < u(e) {
		goto d
	}
	f = e
e:
	if u(l1) < u(f) {
		goto f
	}
	n = l1
g:
	b = Fn59055(m, l0, n, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if b == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	g = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	if g == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = b
j:
	*I(p.Add(a, v(u(c))+12)) = b
	t = 24
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	x = w + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), u(x))
h:
	return b
c:
	if 16383 < u(d) {
		goto k
	}
	k = d&-8 + -56
l:
	e = k
	goto a
b:
	return 0
k:
	k = 8000
	goto l
d:
	f = l
	goto e
f:
	n = f
	goto g
i:
	*I(p.Add(a, v(u(l0))+20)) = b
	goto j
}
func Fn59095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, e, c, q, r, s, f, t, w, d, g, h, j i
	var x, y, k, z, A, C, D i
	_, _, _, _, _, _ = n, r, t, x, z, C
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	n = Fn9386(m, l0, 1510351, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = l2
	c = l1
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*I(p.Add(a, u(b))) = q
	r = Fn9386(m, l0, 34453, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		c = c + 1
		goto c
	}
	t = Fn9391(m, 1528542, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = l1
	g = l2
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(h+-32) < 95 {
		goto e
	}
	j = 32
f:
	x = Fn9415(m, j, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = g + -1
	if k != 0 {
		d = d + 1
		g = k
		goto d
	}
g:
	C = Fn9415(m, 59, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	z = Fn9391(m, 1528542, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
e:
	j = h
	goto f
}
func Fn59309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, j, l, n, o, q, d, r, s, t, e, u, v i
	var w, x, y, f i
	b = 11206224
	if l0 != b {
		goto c
	}
	if l1 == 0 {
		f = b
		goto b
	}
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if c == g {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	j = m.T0[c].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return j
b:
	return f
c:
	if l1 != 0 {
		goto e
	}
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == q {
		goto f
	}
	r = *I(p.Add(a, k[53]))
	m.T0[d].(func(*base.Module, i, i))(m, r, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 11206224
d:
	n = Fn9055(m, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
e:
	t = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525568, 4)))
	if e == t {
		goto g
	}
	u = *I(p.Add(a, k[53]))
	v = m.T0[e].(func(*base.Module, i, i, i) i)(m, u, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return v
f:
	Fn9058(m, l0)
	a = m.M
	return 11206224
g:
	x = Fn9061(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto b
}
func Fn59508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, b, c, n, o, q, r, s, t, w, x, e, y, z, A i
	var C, D, E, F, G, f, g i
	var H, h, K, L, k j
	l = m.G0
	d = 16
	b = l - d
	m.G0 = b
	c = l0 + d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	H = m.T0[o].(func(*base.Module, i) j)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = base.I64_extend_i32_s(l1)
	if h <= H {
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = t
c:
	m.G0 = b + 16
	return g
b:
	Fn60583(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+56))
	y = *I(p.Add(a, v(u(l0))+44))
	if y < e {
		goto d
	}
	K = *J(p.Add(a, v(u(l0))+48))
	k = K + base.I64_extend_i32_u(e)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	Fn59531(m, D, base.I32_wrap_i64(k), b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+136))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if G != 0 {
		goto f
	}
	f = F
g:
	g = f
	goto c
a:
	return 0
d:
	z = *I(p.Add(a, v(u(l0))+68))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	L = m.T0[A].(func(*base.Module, i) j)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = L
	goto e
f:
	f = -1
	goto g
}
func Fn59624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, r, d, s, t, e, f, g, w, h, x, y, j, k i
	var l, z, n, A, B, o i
	b = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b < q {
		o = b
		goto b
	}
	switch l0 + -2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
	}
	A = Fn59699(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = A
b:
	return o
g:
	l = Fn59703(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	n = 0
i:
	return n
f:
	Fn59620(m, 18525844, 24594, 499481, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525832, 4)))
	if j != 0 {
		goto j
	}
	k = y
k:
	return k
e:
	g = Fn59703(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	h = 0
m:
	return h
d:
	Fn59620(m, 18525844, 24594, 499481, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525832, 4)))
	if e != 0 {
		goto n
	}
	f = t
o:
	return f
c:
	c = Fn59703(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
	d = 0
q:
	return d
a:
	return 0
p:
	d = c + 16
	goto q
n:
	f = e + 16
	goto o
l:
	h = g + 4
	goto m
j:
	k = j + 4
	goto k
h:
	n = l + 24
	goto i
}
func Fn59905(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h i
	if 159 < u(l0) {
		if 55295 < u(l0) {
			if 65535 < u(l0) {
				if 1114111 < u(l0) {
					b = 4876
				} else {
					f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
					g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+f<<1)), 11355840, 2))))
					b = g<<2 + l0&31
				}
			} else {
				if u(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11355840, 2))))
				b = e<<2 + l0&31
			}
		} else {
			d = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
			b = d<<2 + l0&31
		}
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
		return base.B2i32(h&31 == 12)
	}
	return base.B2i32(l0 == 9) | base.B2i32(l0 == 32)
}
func Fn59906(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, k, l, n, b, e, o, q, f, r, s, t, c, g, w i
	var h i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 4876
			} else {
				l = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
				n = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+l<<1)), 11355840, 2))))
				b = n<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				d = 640
			} else {
				d = 0
			}
			k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l0)>>4)&268435454)), 11355840, 2))))
			b = k<<2 + l0&31
		}
	} else {
		j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
		b = j<<2 + l0&31
	}
	e = 1
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(e)%32))), 11355840, 2))))
	if o&31 == 12 {
		h = e
	} else {
		if 55295 < u(l0) {
			if 65535 < u(l0) {
				if 1114111 < u(l0) {
					c = 4876
				} else {
					s = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
					t = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+s<<1)), 11355840, 2))))
					c = t<<2 + l0&31
				}
			} else {
				if u(l0) < 56320 {
					f = 640
				} else {
					f = 0
				}
				r = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+i(u(l0)>>4)&268435454)), 11355840, 2))))
				c = r<<2 + l0&31
			}
		} else {
			q = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
			c = q<<2 + l0&31
		}
		g = 1
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<(uint(g)%32))), 11355840, 2))))
		h = i(base.Ui32(i(-323586))>>(uint(w)%32)) & g
	}
	return h
}
func Fn59988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, j, q, d, e, af, K, L, N, k, r, l, ag, s, t, O i
	var w, b, P, ah, n, ai, aj, ak, x, y, z, Q, f, h, R, S i
	var U, c, al, V, o, W, am, an, ao, A, B, X, C, Y, D, E i
	var ap, Z, g, aa, aq, ab, ac, ad, F, ae, G i
	J = l1 + 2
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if u(j) < 48 {
		r = j
		l = J
		goto c
	}
	q = j & 63
	d = j
	e = J
l:
	if 63 < u(d) {
		goto m
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if l2 != af {
		goto d
	}
	K = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d + -49
	L = 1
	if d != 48 {
		G = L
		goto a
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if u(N) < 64 {
		G = L
		goto a
	}
	return i(u(N)>>15) ^ 3
a:
	return G
d:
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ae
	G = ae
	goto a
c:
	if r == 0 {
		goto n
	}
	s = r
	t = l
o:
	O = s + 1
	if s < 5 {
		R = O
		S = t
		goto p
	}
	w = O
	b = t
q:
	P = i(u(w) >> 1)
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if ah <= l2 {
		goto r
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	if 64512 <= u(n) {
		goto s
	}
	x = n
	y = b + 4
e:
	f = P
	h = y + x<<1
b:
	if 5 < f {
		w = f
		b = h
		goto q
	}
	R = f
	S = h
p:
	U = R + 1
	c = S
t:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if l2 != al {
		goto u
	}
	V = c + 2
	o = i(*T(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if 0 <= o {
		goto v
	}
	D = V
	E = 2
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = D
	F = E
g:
	return F
w:
	r = q
	l = k
	goto c
m:
	if 32767 < u(d) {
		goto d
	}
	if u(d) < 16448 {
		k = e
		goto h
	}
	if 32703 < u(d) {
		goto x
	}
	k = e + 2
h:
	if base.B2i32(u(q) < 48) == 0 {
		d = q
		e = k
		goto l
	}
	goto w
x:
	k = e + 4
	goto h
n:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	s = ag
	t = l + 2
	goto o
r:
	z = w - P
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	if 64512 <= u(Q) {
		goto y
	}
	f = z
	h = b + 4
	goto b
s:
	if n == 65535 {
		ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
		aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 2))))
		x = ai<<16 | aj
		y = b + 8
		goto e
	}
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	x = n<<16 | ak + 67108864
	y = b + 6
	goto e
y:
	if Q == 65535 {
		f = z
		h = b + 8
		goto b
	}
	f = z
	h = b + 6
	goto b
z:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if l2 != aq {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g + 2
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	if u(ab) < 64 {
		ad = 1
		goto i
	}
	F = i(u(ab)>>15) ^ 3
	goto g
u:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	Z = ap & 32767
	if 16384 <= u(Z) {
		goto B
	}
	g = c + 4
j:
	aa = U + -1
	if 2 < aa {
		U = aa
		c = g
		goto t
	}
	goto z
v:
	W = o & 65535
	if 16384 <= u(o) {
		goto C
	}
	A = W
	B = c + 4
k:
	X = 1
	C = B + A<<(uint(X)%32)
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if u(Y) < 64 {
		D = C
		E = X
		goto f
	}
	D = C
	E = i(u(Y)>>15) ^ 3
	goto f
C:
	if o != 32767 {
		am = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
		A = W<<16 | am + -1073741824
		B = c + 6
		goto k
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))))
	A = an<<16 | ao
	B = c + 8
	goto k
B:
	if Z != 32767 {
		g = c + 6
		goto j
	}
	g = c + 8
	goto j
i:
	F = ad
	goto g
A:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ac
	ad = ac
	goto i
}
func Fn60023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, e, g, V, q, h, r, f, j, k, c, x, y, z, W, A i
	var l, d, C, X, Y, D, E, Z, F, s, b, aa, G, ab, ac, ad i
	var ae, n, af, J, ag, K, L, t, N, O, ah, w, P, Q, ai, R i
	var aj, S, ak, o i
	_ = V
	U = m.G0
	e = U - 16
	m.G0 = e
	g = l3 - l2
	V = base.B2i32(g < 8)
	if g < 8 {
		goto e
	}
	q = 7
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = q
	if g < 8 {
		goto g
	}
	h = l3 + -7
h:
	r = 0
	f = e + 12
	if l1&192 != 128 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if j <= r {
		goto a
	}
	k = j + -1
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 1))))
	if 50 < u((c+62)&255) {
		goto i
	}
	if 223 < u(c) {
		goto j
	}
	*I(p.Add(a, u(f))) = k
	b = c<<6 | l1&63 + -12288
b:
	aa = *I(p.Add(a, v(u(e))+12))
	G = q - aa
	*I(p.Add(a, v(u(e))+12)) = G
	if 65535 < u(b) {
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(b)>>5)&134217726)), 0, 2))))
	o = b&63 + ac
c:
	m.G0 = e + 16
	return o<<3 | G
e:
	q = g
	goto f
g:
	h = l2
	goto h
d:
	b = s
	goto b
l:
	s = -1
	goto d
a:
	goto l
i:
	if k <= r {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	A = l1 & 63
	l = j + -2
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 1))))
	if 20 < u((d+32)&255) {
		goto m
	}
	if 239 < u(d) {
		goto n
	}
	C = d & 15
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1081431, 1))))
	if i(u(X)>>(uint(i(u(c)>>5))%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = l
	s = C<<12 | c<<6&4032 | A
	goto d
j:
	if 239 < u(c) {
		goto o
	}
	x = 5
	y = i(u(l1)>>(uint(x)%32)) & x
	z = c&15 + 1081431
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if i(u(W)>>(uint(y)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = k
	b = -1
	goto b
o:
	y = c & 7
	z = i(u(l1)>>4)&11 + 11534732
	goto p
m:
	if l <= r {
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		goto a
	}
	D = j + -3
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 1))))
	if 4 < u((E+16)&255) {
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4))), 11534732, 1))))
	F = E & 7
	if i(u(Z)>>(uint(F)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = D
	s = c<<6&4032 | A | (F<<18 | d<<12&258048)
	goto d
n:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4))), 11534732, 1))))
	if i(u(Y)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = l
	b = -1
	goto b
k:
	if 1114111 < u(b) {
		goto q
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b < ad {
		goto r
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	o = ae + -2
	goto c
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = ak + -1
	goto c
r:
	n = *I(p.Add(a, u(l0)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))))
	if af != 0 {
		goto s
	}
	J = 2040
t:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+b>>14<<1+J)), 0, 2))))
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(n+i(u(b)>>8)&62+ag<<1)), 0, 2))))
	L = K & 65535
	t = i(u(b) >> 4)
	N = t & 31
	if K < 0 {
		goto u
	}
	O = 1
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+N<<(uint(O)%32)+L<<(uint(O)%32))), 0, 2))))
	S = ah
v:
	o = S + b&15
	goto c
s:
	J = 128
	goto t
u:
	w = 1
	P = 2
	Q = n + L&32767<<(uint(w)%32) + t&24<<(uint(w)%32) + i(u(N)>>(uint(P)%32))&6
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	R = t & 7 << (uint(w) % 32)
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 2, 2))))
	S = ai<<(uint(R+P)%32)&196608 | aj
	goto v
}
func Fn60051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, l, n, e, o, q, r, s, t, c, w, x, f, y, g, h i
	var z, A, j i
	_ = w
	d = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if d < l {
		j = d
		goto b
	}
	n = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if e == n {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	q = m.T0[e].(func(*base.Module, i, i) i)(m, o, 52)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	if c != 0 {
		goto e
	}
	*I(p.Add(a, u(l4))) = 7
f:
	return 0
b:
	return j
c:
	s = Fn9055(m, 52)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto d
	}
a:
	return 0
g:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == g {
		goto h
	}
	z = *I(p.Add(a, k[53]))
	m.T0[h].(func(*base.Module, i, i))(m, z, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
e:
	w = Fn60052(m, c, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))) = b(f)
	y = *I(p.Add(a, u(l4)))
	if !(f <= y) {
		return c
	}
	if c != 11206224 {
		goto g
	}
	goto f
h:
	Fn9058(m, c)
	a = m.M
	j = g
	goto b
}
func Fn60153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, d, s, t, w, h, f, x, k, l, n, e, y, o, z i
	var b i
	var g, q j
	c = 0
	r = m.G0
	d = r - 144
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < s {
		b = c
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = g
	t = Fn9213(m, l1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		b = c
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	if q < 1 {
		b = c
		goto a
	}
	h = 0
	f = Fn9209(m, l1, 67108864, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if f == -1 {
		b = h
		goto a
	}
	k = 0
	l = base.I32_wrap_i64(q)
	n = 1
	e = Fn7882(m, k, l, n, n, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	o = Fn9118(m, f)
	a = m.M
	if o != 0 {
		goto c
	}
d:
	if e == -1 {
		b = k
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l0))+20)) = e + l
	b = 1
a:
	m.G0 = d + 144
	return b
b:
	return 0
c:
	z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(z+28)), 0, 4))) = o
	goto d
}
func Fn60391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, b, f, h, k, l, n, o, q, r, s, c, t, w, x i
	var d, y, z, A i
	var B j
	_ = q
	e = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = e
	f = Fn60577(m, l2, 9359917, l3, l1, b+12, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	Fn60339(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
e:
	m.G0 = b + 16
	return l0
a:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
c:
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 196, 4)))
	n = Fn60536(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn60337(m, l0, n, l3, f, 24915)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn60926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, k, l, b, n, c, h, q, r, s, t, w, x, y i
	var z d
	var o j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = g + 1
	if k < e {
		goto a
	}
	l = k
b:
	b = *I(p.Add(a, v(u(l0))+4))
	n = g
	c = g<<4 + l0 + 40
c:
	h = n + 1
	if e <= h {
		goto d
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if base.F32_eq(base.F32_demote_f64(z), f(0)) != 0 {
		n = h
		c = c + 16
		goto c
	}
	*I(p.Add(a, v(u(l0))+12)) = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = q & 1025
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, v(u(b))+224)) = o
	r = *I(p.Add(a, v(u(b))+204))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, b, o, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if s != 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(b))+300))
	*I(p.Add(a, v(u(b))+300)) = w | 2
	return 0
a:
	l = e
	goto b
d:
	*I(p.Add(a, v(u(l0))+12)) = l
	return 137
f:
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4)))
	return y
e:
	return 0
}
func Fn61143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var c i
	_, _, _, _ = e, g, l, o
	d = m.G0
	a = d - 1024
	m.G0 = a
	e = Fn52070(m, a+512, l0, 9359917, 886735, 260)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn52070(m, a, l1, 9359917, 886735, 260)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn52232(m, a+512, a, 16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = Fn52070(m, a+512, l0, 9359917, 954014, 260)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn52070(m, a, l1, 9359917, 954014, 260)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn52232(m, a+512, a, 16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	c = 0
c:
	m.G0 = a + 1024
	return c
a:
	return 0
b:
	t = m.G1
	w = *I(p.Add(b, base.MemoryEA(m, v(u(t+496)), 0, 4)))
	c = w
	goto c
}
func Fn61183(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d, e, f, g, c, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C i
	var D j
	_, _ = r, A
	if l1 == -1 {
		goto d
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if d&16 == 0 {
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8)))
	if v(l1) < v(D) {
		goto b
	}
	e = Fn52085(m, l0+368, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
b:
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(g)
	c = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, j, i) i)(m, l0, l2, h, l1, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 580, 4)))
	if q != 0 {
		goto e
	}
	r = Fn61078(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	if l != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if t != 0 {
		goto f
	}
	w = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(w+496)), 0, 4))) = 134
	return 1
c:
	return -1
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 580, 4)))
	if z != 0 {
		goto g
	}
	A = Fn61078(m, l0, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	return -1
a:
	return 0
f:
	x = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = x | 2
	return 0
}
func Fn61593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, b, s, t, c, w, x, d, f, e, y, l, z, A, B i
	var n, C, D, o, g, q, E, F, h, j i
	_, _, _, _ = t, w, A, D
	k = 0
	r = 1
	base.AtomicStore32_8(m, l0, k, r)
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == k {
		goto c
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	if u(s) < u(b) {
		goto d
	}
	t = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(b)))
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto e
	}
f:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = j
	*I(p.Add(a, u(l2))) = h
	return l2
b:
	E = 0
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(E))
	h = q
	j = o - F
	goto a
e:
	B = 28
	n = l0 + B
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	if u(C) < u(c) {
		o = c
		g = n
		q = 0
		goto b
	}
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(c)))
	goto f
d:
	w = 20
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(d))
	f = b - x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == d {
		h = f
		j = d
		goto a
	}
	y = 28
	l = l0 + y
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	if u(z) < u(e) {
		o = e
		g = l
		q = f
		goto b
	}
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(e)))
	h = f
	j = d
	goto a
}
func Fn61594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, b, s, t, c, w, x, d, f, e, y, l, z, A, B i
	var n, C, D, o, g, q, E, F, h, j i
	_, _, _, _ = t, w, A, D
	k = 0
	r = 1
	base.AtomicStore32_8(m, l0, k, r)
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == k {
		goto c
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	if u(s) < u(b) {
		goto d
	}
	t = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(b)))
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto e
	}
f:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = j
	*I(p.Add(a, u(l2))) = h
	return l2
b:
	E = 0
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(E))
	h = q
	j = o - F
	goto a
e:
	B = 32
	n = l0 + B
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
	if u(C) < u(c) {
		o = c
		g = n
		q = 0
		goto b
	}
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(c)))
	goto f
d:
	w = 24
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), u(d))
	f = b - x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == d {
		h = f
		j = d
		goto a
	}
	y = 32
	l = l0 + y
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
	if u(z) < u(e) {
		o = e
		g = l
		q = f
		goto b
	}
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(e)))
	h = f
	j = d
	goto a
}
func Fn61719(m *base.Module) {
	var g u
	a := m.M
	var h, c, w, l, x, y, n, d, z, b, A, B, o, k, q, C i
	var e, r, D, s, t i
	var f j
	_ = w
	h = 0
	for {
		g++
		if g&4095 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h<<2, i(18541796), 4)))))
		if c == 0 {
		} else {
			w = 68
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			n = x + y*576
			if u(n) <= u(l) {
			} else {
				d = l
				for {
					g++
					if g&4095 == 0 {
						base.SpinRelax()
					}
					z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
					if z&3 != 2 {
					} else {
						b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
						if b == 0 {
						} else {
							A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
							if A == 0 {
							} else {
								B = *I(p.Add(a, u(b)))
								if B == 0 {
								} else {
									o = 0
									k = o
									q = o
									for {
										C = *I(p.Add(a, v(u(b))+4))
										e = C + k
										f = 0
										*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
										*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = f
										*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = f
										*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = f
										r = q + 1
										D = *I(p.Add(a, u(b)))
										if u(r) < u(D) {
											k = k + 32
											q = r
											continue
										}
										break
										break
									}
								}
							}
						}
					}
					s = d + 576
					if u(s) < u(n) {
						d = s
						continue
					}
					break
					break
				}
			}
		}
		t = h + 1
		if t != 128 {
			h = t
			continue
		}
		break
		break
	}
	return
}
func Fn61847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, h, e, W, X, Y, Z, l, c, aa, ab, o, ac, q, ad i
	var d, ae, af, f i
	var r, ag, ah, ai, aj, s, ak, t, w, al, am, an, ao, x, ap, y j
	var z, aq, ar, as, at, A, au, C, D, av, aw, ax, ay, E, az, F j
	var G, aA, aB, aC, aD, H, aE, K, L, aF, aG, aH, aI, N, aJ, O j
	var P, aK, aL, aM, aN, Q, aO, R, S, aP, aQ, aR, aS, T, aT, V j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 404, 4)))
	if 63 < u(n+-1) {
		goto j
	}
	g = l2 + 420
	h = 0
	e = l1
k:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if W != 1 {
		goto a
	}
	if l0 == 0 {
		goto l
	}
	X = Fn61922(m, l2, l0, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	l = X
m:
	if l == 0 {
		goto a
	}
	c = l + 200
	aa = i(*B(p.Add(a, u(e))))
	if aa != 1 {
		goto a
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ab)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if r == 0 {
		goto d
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = ag + r
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = ah + ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(aj) <= v(s) {
		goto n
	}
	*J(p.Add(a, v(u(c))+24)) = s
n:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	if v(t) <= v(ak) {
		goto d
	}
	*J(p.Add(a, v(u(c))+32)) = t
d:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if w == 0 {
		goto e
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, v(u(c))+40)) = al + w
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*J(p.Add(a, v(u(c))+48)) = am + an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	if v(ao) <= v(x) {
		goto o
	}
	*J(p.Add(a, v(u(c))+56)) = x
o:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	if v(y) <= v(ap) {
		goto e
	}
	*J(p.Add(a, v(u(c))+64)) = y
e:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	if z == 0 {
		goto f
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = aq + z
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	*J(p.Add(a, v(u(c))+80)) = ar + as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8)))
	if v(at) <= v(A) {
		goto p
	}
	*J(p.Add(a, v(u(c))+88)) = A
p:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8)))
	if v(C) <= v(au) {
		goto f
	}
	*J(p.Add(a, v(u(c))+96)) = C
f:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8)))
	if D == 0 {
		goto a
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, v(u(c))+104)) = av + D
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
	*J(p.Add(a, v(u(c))+112)) = aw + ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8)))
	if v(ay) <= v(E) {
		goto q
	}
	*J(p.Add(a, v(u(c))+120)) = E
q:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if v(F) <= v(az) {
		goto a
	}
	*J(p.Add(a, v(u(c))+128)) = F
a:
	o = h + 1
	if n != o {
		g = g + 4
		h = o
		e = e + 136
		goto k
	}
j:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8704, 1))))
	if ac != 1 {
		goto b
	}
	q = Fn61922(m, l2, 0, 64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if q == 0 {
		goto b
	}
	d = q + 200
	f = l1 + i(k[54])
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ae != 1 {
		goto b
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(af)
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if G == 0 {
		goto g
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = aA + G
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(d))+16)) = aB + aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aD) <= v(H) {
		goto r
	}
	*J(p.Add(a, v(u(d))+24)) = H
r:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if v(K) <= v(aE) {
		goto g
	}
	*J(p.Add(a, v(u(d))+32)) = K
g:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if L == 0 {
		goto h
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(d))+40)) = aF + L
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	*J(p.Add(a, v(u(d))+48)) = aG + aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	if v(aI) <= v(N) {
		goto s
	}
	*J(p.Add(a, v(u(d))+56)) = N
s:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	if v(O) <= v(aJ) {
		goto h
	}
	*J(p.Add(a, v(u(d))+64)) = O
h:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	if P == 0 {
		goto i
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	*J(p.Add(a, v(u(d))+72)) = aK + P
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, v(u(d))+80)) = aL + aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8)))
	if v(aN) <= v(Q) {
		goto t
	}
	*J(p.Add(a, v(u(d))+88)) = Q
t:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 8)))
	if v(R) <= v(aO) {
		goto i
	}
	*J(p.Add(a, v(u(d))+96)) = R
i:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
	if S == 0 {
		goto b
	}
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	*J(p.Add(a, v(u(d))+104)) = aP + S
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8)))
	*J(p.Add(a, v(u(d))+112)) = aQ + aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8)))
	if v(aS) <= v(T) {
		goto u
	}
	*J(p.Add(a, v(u(d))+120)) = T
u:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
	if v(V) <= v(aT) {
		goto b
	}
	*J(p.Add(a, v(u(d))+128)) = V
b:
	base.MemoryCopy(m, l1, i(18701832), i(8840))
	return
l:
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	l = Z
	goto m
c:
	return
}
func Fn61848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, c, d, f, g, h, l, n i
	var o, t, w, x, y, q, z, r j
	e = Fn61919(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return
	}
	if e == 0 {
	} else {
		b = -32
		for {
			c = l0 + b
			o = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[55]))), 0, 8)))
			if o == 0 {
			} else {
				d = e + b
				f = d + 40
				t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
				*J(p.Add(a, u(f))) = t + o
				g = d + 48
				w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				x = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 8)))
				*J(p.Add(a, u(g))) = w + x
				h = d + 56
				y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				q = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 8)))
				if v(y) <= v(q) {
				} else {
					*J(p.Add(a, u(h))) = q
				}
				l = d + 64
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[58]))), 0, 8)))
				if v(r) <= v(z) {
				} else {
					*J(p.Add(a, u(l))) = r
				}
			}
			n = b + 32
			if u(n) < 288 {
				b = n
				continue
			}
			break
			break
		}
	}
	base.MemoryCopy(m, l0+8840, i(18710672), i(320))
	return
}
func Fn61910(m *base.Module) {
	a := m.M
	var z, o, e, s, d, t, A, b, B, C, D, w, f, E, F, g i
	var G, H, K, L, N, O, P, q, x, y, r, h, c, j, Q, R i
	var l, S, T, V, W, X, Y, n i
	_, _, _, _, _, _, _, _, _, _, _ = E, F, G, H, L, P, Q, R, S, T, W
	z = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18699140, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4)))
	if e == z {
		r = o
		h = e
	} else {
		if o == 0 {
			r = o
			h = e
		} else {
			s = e
			d = 204
			t = 0
			for {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(s+d+-36)), 0, 4)))
				Fn9058(m, A)
				a = m.M
				b = 18664576
				B = 0
				C = *I(p.Add(a, k[59]))
				D = *I(p.Add(a, k[60]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(D+d+-4)), 0, 4)))
				if w == B {
				} else {
					Fn9058(m, w)
					a = m.M
					f = 1
					base.AtomicStore32_8(m, b, i(192), f)
					E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(f)))
					F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(f)))
					g = 4 * C
					G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(g)))
					H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(g)))
					K = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(f)))
					if K != 0 {
					} else {
						L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
					}
					N = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(g)))
					if u(g) <= u(N) {
					} else {
						O = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(O))
					}
				}
				P = 0
				q = *I(p.Add(a, k[60]))
				*J(p.Add(a, base.MemoryEA(m, v(u(q+d+-4)), 0, 8))) = 0
				x = t + 1
				y = *I(p.Add(a, k[61]))
				if u(x) < u(y) {
					s = q
					d = d + 256
					t = x
					continue
				}
				break
				break
			}
			r = y
			h = q
		}
	}
	c = 18664576
	if h == 0 {
	} else {
		Fn9058(m, h)
		a = m.M
		j = 1
		base.AtomicStore32_8(m, c, i(192), j)
		Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(j)))
		R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(j)))
		l = 256 * r
		S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(l)))
		T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(l)))
		V = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(j)))
		if V != 0 {
		} else {
			W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		X = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(l)))
		if u(l) <= u(X) {
		} else {
			Y = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(Y))
		}
	}
	n = 0
	*I(p.Add(a, k[60])) = n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18701384), 4))), u(n))
	*I(p.Add(a, k[61])) = n
	return
}
func Fn62167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*4592, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 200
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(4592))
	j = g + -1
	if j != 0 {
		c = c + 4592
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn62199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*1056, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 200
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(1056))
	j = g + -1
	if j != 0 {
		c = c + 1056
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn62638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, f, r, s, g, t, w, c, h, x, e i
	var y, d, k, l, z, A, C, n, o, D, E, F, G, H j
	q = m.G0
	b = q - 48
	m.G0 = b
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = y
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = r
	s = i(*B(p.Add(a, v(u(l1))+5)))
	if s != 1 {
	} else {
		g = *I(p.Add(a, v(u(l1))+24))
		if g == 0 {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
			w = *I(p.Add(a, v(u(b))+8))
			c = t + w<<5
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			if k|l == 0 {
			} else {
				z = *J(p.Add(a, v(u(b))+16))
				*J(p.Add(a, v(u(b))+16)) = z + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				*J(p.Add(a, v(u(b))+24)) = A + l
				C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
				if v(C+-1) < v(n) {
				} else {
					*J(p.Add(a, v(u(b))+32)) = n
				}
				o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
				D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
				if v(o) <= v(D) {
				} else {
					*J(p.Add(a, v(u(b))+40)) = o
				}
			}
		}
	}
	h = 134
	if f&3 != 2 {
		e = h
	} else {
		x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
		if f != x {
			e = h
		} else {
			E = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = E
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l2
			F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l0))+40)) = F
			G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = G
			H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = H
			e = 0
		}
	}
	m.G0 = b + 48
	return e
}
func Fn63342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, s, e, t, f, g, w, x, h i
	var y j
	_, _ = o, w
	d = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, 0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
		if s != 1 {
		} else {
			e = 0
			*I(p.Add(a, v(u(c))+24)) = e
			*B(p.Add(a, v(u(c))+28)) = b(e)
			t = *I(p.Add(a, v(u(c))+12))
			Fn9058(m, t)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	g = *I(p.Add(a, v(u(c))+12))
	w = Fn9466(m, l1, g, f)
	a = m.M
	x = i(*B(p.Add(a, v(u(c))+28)))
	if x != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(c))+24)) = h
		*B(p.Add(a, v(u(c))+28)) = b(h)
		Fn9058(m, g)
		a = m.M
	}
	m.G0 = c + 32
	return l1
}
func Fn63343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, s, e, t, f, g, w, x, h i
	var y j
	_, _ = o, w
	d = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, 0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
		if s != 1 {
		} else {
			e = 0
			*I(p.Add(a, v(u(c))+24)) = e
			*B(p.Add(a, v(u(c))+28)) = b(e)
			t = *I(p.Add(a, v(u(c))+12))
			Fn9058(m, t)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	g = *I(p.Add(a, v(u(c))+12))
	w = Fn9466(m, l1, g, f)
	a = m.M
	x = i(*B(p.Add(a, v(u(c))+28)))
	if x != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(c))+24)) = h
		*B(p.Add(a, v(u(c))+28)) = b(h)
		Fn9058(m, g)
		a = m.M
	}
	m.G0 = c + 32
	return l1
}
func Fn63346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, s, e, t, f, g, w, x, h i
	var y j
	_, _ = o, w
	d = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c+12, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
		if s != 1 {
		} else {
			e = 0
			*I(p.Add(a, v(u(c))+24)) = e
			*B(p.Add(a, v(u(c))+28)) = b(e)
			t = *I(p.Add(a, v(u(c))+12))
			Fn9058(m, t)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	g = *I(p.Add(a, v(u(c))+12))
	w = Fn9466(m, l1, g, f)
	a = m.M
	x = i(*B(p.Add(a, v(u(c))+28)))
	if x != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(c))+24)) = h
		*B(p.Add(a, v(u(c))+28)) = b(h)
		Fn9058(m, g)
		a = m.M
	}
	m.G0 = c + 32
	return l1
}
func Fn63347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, s, e, t, f, g, w, x, h i
	var y j
	_, _ = o, w
	d = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c+12, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
		if s != 1 {
		} else {
			e = 0
			*I(p.Add(a, v(u(c))+24)) = e
			*B(p.Add(a, v(u(c))+28)) = b(e)
			t = *I(p.Add(a, v(u(c))+12))
			Fn9058(m, t)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	g = *I(p.Add(a, v(u(c))+12))
	w = Fn9466(m, l1, g, f)
	a = m.M
	x = i(*B(p.Add(a, v(u(c))+28)))
	if x != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(c))+24)) = h
		*B(p.Add(a, v(u(c))+28)) = b(h)
		Fn9058(m, g)
		a = m.M
	}
	m.G0 = c + 32
	return l1
}
func Fn63488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var o, q, r, s, D, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1048575 < u(f) {
		goto a
	}
	h = f & 1023
	b = i(u(f) >> 10)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 9
	k = h << (uint(j) % 32)
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B<<(uint(j)%32)
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	o = g>>9 + b<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = D
	w = 0
	goto f
b:
	s = b + 1
	if s != 1024 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 512
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn63677(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, A, C, d, o, g, h, e, D, q, E, F, r, G, H, s i
	var j, J, t, f, c, K, w, l, x, n, L, N i
	_, _ = C, N
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	C = Fn9559(m, A+4, z)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	*I(p.Add(a, v(u(l0))+272)) = d
	o = 137
	if 255 < u(d) {
		j = o
		goto a
	}
	g = d<<2 + 18381868
	h = d + -1
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1710, 1))))
	if D != 0 {
		goto e
	}
	q = e + 1516
	E = Fn9471(m, q, 230721)
	a = m.M
	if E != 0 {
		goto f
	}
	r = 1
g:
	if r == 0 {
		goto b
	}
e:
	Fn63678(m, l0, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(l0))+272))
	*I(p.Add(a, v(u(l0))+276)) = H + 1
	j = 0
a:
	J = 0
	t = *I(p.Add(a, k[62]))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(J)
	f = t + 4
i:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = 0
	l = c & 2147483647
	if l == 1 {
		goto j
	}
	x = c + -1
k:
	if l == 2147483647 {
		goto l
	}
	n = x
m:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(n)))
	if c != L {
		goto i
	}
	if n != 0 {
		goto c
	}
	if K != 0 {
		goto n
	}
	if -1 < c {
		goto c
	}
n:
	N = Fn9368(m, f, l)
	a = m.M
c:
	return j
o:
	j = o
	goto a
b:
	*I(p.Add(a, v(u(l0))+272)) = h + 2
	s = h + 1
	if u(s) < 255 {
		g = g + 4
		h = s
		goto d
	}
	goto o
f:
	F = Fn9471(m, q, 20821)
	a = m.M
	r = base.B2i32(F == 0)
	goto g
h:
	return 0
j:
	x = w
	goto k
l:
	n = w
	goto m
}
func Fn63709(m *base.Module, l0 int32) int32 {
	var T u
	a := m.M
	var V, W, X, e, s, g, h, c, Y, t, Z, aa, w, x, l, ab i
	var ac, y, z, ad, A, ae, C, D, af, ag, ah, ai, aj, E, F, ak i
	var G, H, K, al, n, L, am, an, ao, ap, N, o, aq, O, f, d i
	var ar, P, q, Q, r, as, at i
	var R, S j
	_, _, _, _, _, _, _, _ = X, ac, ae, af, ah, an, ao, at
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	X = Fn9559(m, W+4, V)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	*I(p.Add(a, v(u(l0))+232)) = e
	s = 137
	if 255 < u(e) {
		o = s
		goto a
	}
	g = e<<2 + 18381868
	h = e + -1
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == 0 {
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1710, 1))))
	if Y != 0 {
		goto e
	}
	t = c + 1516
	Z = Fn9471(m, t, 230721)
	a = m.M
	if Z != 0 {
		goto f
	}
	w = 1
g:
	if w == 0 {
		goto b
	}
e:
	x = c + 1516
	l = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, v(u(l0))+212)) = l
	if l == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+20, x, l)
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 7988, 4)))
	ac = Fn9546(m, ab+1224)
	a = m.M
	y = *I(p.Add(a, v(u(c))+v(k[63])))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1492, 4)))
	if z != 0 {
		goto i
	}
	A = 9359917
j:
	ae = Fn9550(m, y+1224)
	a = m.M
	C = 1140
	D = c + C
	af = Fn9546(m, D)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+v(k[63])))
	ah = Fn9546(m, ag+C)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+v(k[63])))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ai, i(1500), 4)))))
	*I(p.Add(a, v(u(l0))+220)) = 0
	E = 1
	if aj != 0 {
		goto k
	}
	F = 2
l:
	*I(p.Add(a, v(u(l0))+216)) = F
	ak = *I(p.Add(a, k[64]))
	if A != ak {
		goto m
	}
	G = 0
	R = Fn9095(m, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+v(k[63])))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 14192, 8)))
	if R < S {
		goto n
	}
	K = G
o:
	*I(p.Add(a, v(u(l0))+220)) = K
	n = H
	L = E
p:
	*B(p.Add(a, v(u(l0))+224)) = b(L)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 7088, 4)))
	*I(p.Add(a, v(u(l0))+228)) = am
	an = Fn9550(m, n+1140)
	a = m.M
	ao = Fn9550(m, D)
	a = m.M
	ap = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+236)) = ap + 1
	o = 0
a:
	aq = 0
	O = *I(p.Add(a, k[62]))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aq)
	f = O + 4
q:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	P = 0
	q = d & 2147483647
	if q == 1 {
		goto r
	}
	Q = d + -1
s:
	if q == 2147483647 {
		goto t
	}
	r = Q
u:
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(r)))
	if d != as {
		goto q
	}
	if r != 0 {
		goto c
	}
	if ar != 0 {
		goto v
	}
	if -1 < d {
		goto c
	}
v:
	at = Fn9368(m, f, q)
	a = m.M
c:
	return o
w:
	o = s
	goto a
b:
	*I(p.Add(a, v(u(l0))+232)) = h + 2
	N = h + 1
	if u(N) < 255 {
		g = g + 4
		h = N
		goto d
	}
	goto w
f:
	aa = Fn9471(m, t, 20821)
	a = m.M
	w = base.B2i32(aa == 0)
	goto g
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4320, 4)))
	A = ad
	goto j
k:
	F = E
	goto l
m:
	al = *I(p.Add(a, v(u(c))+v(k[63])))
	n = al
	L = 0
	goto p
n:
	K = base.I32_wrap_i64(S - R)
	goto o
r:
	Q = P
	goto s
t:
	r = P
	goto u
}
func Fn63765(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, A, C, d, o, g, h, e, D, q, E, F, r, G, H, s i
	var j, J, t, f, c, K, w, l, x, n, L, N i
	_, _ = C, N
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	C = Fn9559(m, A+4, z)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5860, 4)))
	*I(p.Add(a, v(u(l0))+v(k[65]))) = d
	o = 137
	if 255 < u(d) {
		j = o
		goto a
	}
	g = d<<2 + 18381868
	h = d + -1
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1710, 1))))
	if D != 0 {
		goto e
	}
	q = e + 1516
	E = Fn9471(m, q, 230721)
	a = m.M
	if E != 0 {
		goto f
	}
	r = 1
g:
	if r == 0 {
		goto b
	}
e:
	Fn63766(m, l0, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(l0))+v(k[65])))
	*I(p.Add(a, v(u(l0))+v(k[66]))) = H + 1
	j = 0
a:
	J = 0
	t = *I(p.Add(a, k[62]))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(J)
	f = t + 4
i:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = 0
	l = c & 2147483647
	if l == 1 {
		goto j
	}
	x = c + -1
k:
	if l == 2147483647 {
		goto l
	}
	n = x
m:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(n)))
	if c != L {
		goto i
	}
	if n != 0 {
		goto c
	}
	if K != 0 {
		goto n
	}
	if -1 < c {
		goto c
	}
n:
	N = Fn9368(m, f, l)
	a = m.M
c:
	return j
o:
	j = o
	goto a
b:
	*I(p.Add(a, v(u(l0))+v(k[65]))) = h + 2
	s = h + 1
	if u(s) < 255 {
		g = g + 4
		h = s
		goto d
	}
	goto o
f:
	F = Fn9471(m, q, 20821)
	a = m.M
	r = base.B2i32(F == 0)
	goto g
h:
	return 0
j:
	x = w
	goto k
l:
	n = w
	goto m
}
func Fn63780(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, A, C, d, o, g, h, e, D, q, E, F, r, G, H, J i
	var s, j, K, t, f, c, L, w, l, x, n, N, O i
	_, _, _ = C, G, O
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	C = Fn9559(m, A+4, z)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1636, 4)))
	*I(p.Add(a, v(u(l0))+1632)) = d
	o = 137
	if 255 < u(d) {
		j = o
		goto a
	}
	g = d<<2 + 18381868
	h = d + -1
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1710, 1))))
	if D != 0 {
		goto e
	}
	q = e + 1516
	E = Fn9471(m, q, 230721)
	a = m.M
	if E != 0 {
		goto f
	}
	r = 1
g:
	if r == 0 {
		goto b
	}
e:
	G = Fn63781(m, l0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	J = *I(p.Add(a, v(u(l0))+1632))
	*I(p.Add(a, v(u(l0))+1636)) = J + 1
	j = 0
a:
	K = 0
	t = *I(p.Add(a, k[62]))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(K)
	f = t + 4
i:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = 0
	l = c & 2147483647
	if l == 1 {
		goto j
	}
	x = c + -1
k:
	if l == 2147483647 {
		goto l
	}
	n = x
m:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(n)))
	if c != N {
		goto i
	}
	if n != 0 {
		goto c
	}
	if L != 0 {
		goto n
	}
	if -1 < c {
		goto c
	}
n:
	O = Fn9368(m, f, l)
	a = m.M
c:
	return j
o:
	j = o
	goto a
b:
	*I(p.Add(a, v(u(l0))+1632)) = h + 2
	s = h + 1
	if u(s) < 255 {
		g = g + 4
		h = s
		goto d
	}
	goto o
f:
	F = Fn9471(m, q, 20821)
	a = m.M
	r = base.B2i32(F == 0)
	goto g
h:
	return 0
j:
	x = w
	goto k
l:
	n = w
	goto m
}
func Fn63891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var o, q, r, s, D, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 131071 < u(f) {
		goto a
	}
	h = f & 127
	b = i(u(f) >> 7)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 9
	k = h << (uint(j) % 32)
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B<<(uint(j)%32)
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	o = g>>9 + b<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = D
	w = 0
	goto f
b:
	s = b + 1
	if s != 1024 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 512
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn64059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, l, n, d, o, q, e, c, r, h, s, z, A, t, w, C i
	var f, D, x, y, g i
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	g = l0 + i(k[67])
	l = l0 + 296112
	n = l1 + 440
	if l == n {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, l, n, d)
			}
		}
	}
	o = l0 + 296212
	q = l1 + 540
	if o == q {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
		if 254 < u(e+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 356, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 356, 4))) = e
			if e == 0 {
			} else {
				base.MemoryCopy(m, o, q, e)
			}
		}
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = 64
	if u(c) < u(r) {
		h = c
	} else {
		h = r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296540, 4))) = h
	s = l0 + 296472
	if c == 0 {
		t = h
	} else {
		if c == 0 {
		} else {
			z = *I(p.Add(a, u(l2)))
			base.MemoryCopy(m, s, z, c)
		}
		A = *I(p.Add(a, v(u(l0))+v(k[68])))
		t = A
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))) = b(w)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1048, 4)))
	f = *I(p.Add(a, v(u(l2))+1036))
	if f == w {
	} else {
		if f == 0 {
		} else {
			base.MemoryCopy(m, l0+296544, l2+8, f)
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297572, 4))) = C
	*I(p.Add(a, v(u(l0))+v(k[69]))) = f
	if j&3 != 2 {
		y = 134
	} else {
		D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if j == D {
			x = 0
		} else {
			x = 134
		}
		y = x
	}
	return y
}
func Fn64087(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, n, f, o, q, g, r, s, t i
	var e, h j
	c = Fn9012(m, 297248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15053888
	*I(p.Add(a, u(c))) = 11572408
	*I(p.Add(a, v(u(c))+8)) = c + 297224
	d = c + 24
	n = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544424
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 211240, 1))) = b(f)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 211244, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[70]))) = b(f)
	*B(p.Add(a, v(u(d))+v(k[71]))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 214452, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296064, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[72]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[73]))), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[74]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[75]))), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[76]))), 0, 8))) = e
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = q
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296104, 4))) = g
	*I(p.Add(a, u(d))) = 11543960
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296188, 4))) = g
	r = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 297216, 8))) = h
	*B(p.Add(a, v(u(c))+v(k[77]))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[78]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[79]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[80]))), 0, 4))) = g
	*B(p.Add(a, v(u(c))+v(k[81]))) = b(base.B2i32(t == 16))
	return c
}
func Fn64227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, P, c, h, Q, z, A, k, C, D, l, r, s, n, R, T i
	var E, F, d, U, G, j, t, H, J, V, K, w, x, L, N, W i
	var X, f, o, g, y, O, Y, Z, aa, ab, q i
	e = 0
	P = m.G0
	c = P - 400
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = e
	*B(p.Add(a, v(u(c))+8)) = b(e)
	*I(p.Add(a, v(u(c))+200)) = e
	*B(p.Add(a, v(u(c))+204)) = b(e)
	h = c + 4
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Q)
	z = c + 8
	A = l1 + 12
	if z == A {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	if 191 < u(k+-1) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 196, 4))) = k
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, z, A, k)
d:
	C = c + 204
	D = l1 + 208
	if C == D {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	if 191 < u(l+-1) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 392, 4))) = l
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, C, D, l)
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto f
	}
	s = l0 + 36
	n = i(*S(p.Add(a, v(u(c))+4)))
	R = base.B2i32(n == 0)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 1))))
	if T != 1 {
		goto l
	}
	d = R ^ 1
g:
	U = *I(p.Add(a, v(u(s))+8))
	switch U {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		G = 0
	}
r:
	j = G
b:
	if j == 0 {
		q = e
		goto h
	}
	if r == 1 {
		goto f
	}
	t = *I(p.Add(a, v(u(c))+396))
	H = base.B2i32(t == 0)
	J = c + 8
	V = *I(p.Add(a, v(u(c))+200))
	K = l0 + 65
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	x = i(*B(p.Add(a, v(u(l0))+64)))
	L = *I(p.Add(a, v(u(l0))+60))
	if L != 0 {
		goto s
	}
	N = H & x
	if t == 0 {
		o = N
		goto c
	}
	if x != 0 {
		o = N
		goto c
	}
	if w == V {
		goto t
	}
	g = 0
a:
	if g == 0 {
		q = e
		goto h
	}
	if u(r) < 3 {
		goto f
	}
	y = l0 + 392
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 392, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 336, 4)))
	Z = i(*B(p.Add(a, v(u(y))+12)))
	aa = *I(p.Add(a, v(u(y))+8))
	ab = Fn63386(m, base.B2i32(O == 0), c+204, O, l0+405, Y, Z, aa)
	a = m.M
	if ab == 0 {
		q = e
		goto h
	}
f:
	q = 1
h:
	m.G0 = c + 400
	return q
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 196, 4))) = 0
	goto d
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 392, 4))) = 0
	goto e
l:
	E = -1
	if n == 0 {
		d = E
		goto g
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 13, 1))))
	if n < F {
		d = E
		goto g
	}
	d = base.B2i32(F < n)
	goto g
p:
	G = base.B2i32(0 < d)
	goto r
q:
	j = i(u(d) >> 31)
	goto b
o:
	j = base.B2i32(d < 1)
	goto b
n:
	j = base.B2i32(-1 < d)
	goto b
m:
	j = base.B2i32(d == 0)
	goto b
c:
	g = o
	goto a
s:
	if x == 0 {
		goto u
	}
	f = H ^ 1
i:
	switch L + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		o = 0
		goto c
	}
t:
	W = Fn9479(m, J, K, w)
	a = m.M
	g = base.B2i32(W == 0)
	goto a
u:
	if t == 0 {
		f = -1
		goto i
	}
	X = Fn9479(m, J, K, w)
	a = m.M
	f = X
	goto i
x:
	o = base.B2i32(0 < f)
	goto c
y:
	g = i(u(f) >> 31)
	goto a
w:
	g = base.B2i32(f < 1)
	goto a
v:
	g = base.B2i32(-1 < f)
	goto a
}
func Fn64631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, b, e, n, c, f, o, h, q, r, s, t, w, j, x i
	var y, k, z, A, C, D, E, F, d i
	_, _, _, _ = r, t, A, E
	g = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	e = -30
	if l0 == g {
		d = e
		goto a
	}
	if l1 == 0 {
		d = e
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n&255 == 0 {
		d = e
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		d = e
		goto a
	}
	f = c + 4
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	h = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if q == h {
		goto d
	}
c:
	r = Fn9547(m, f, 0)
	a = m.M
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = Fn9376(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = Fn64626(m, l0, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if j != 0 {
		goto e
	}
	y = *I(p.Add(a, u(c)))
	k = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(c))) = z
	*I(p.Add(a, u(k))) = y
	A = Fn64629(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
e:
	E = Fn9550(m, f)
	a = m.M
	d = j
a:
	m.G0 = b + 16
	return d
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
}
func Fn64745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, g, h, c, j, k, r, s, l, t, w, x, y, n i
	var z, A, e, o, f i
	d = 0
	q = m.G0
	b = q - 208
	m.G0 = b
	if l0 == d {
		f = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == h {
		f = d
		goto a
	}
	c = g
	j = 0
c:
	k = c + 11
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	base.MemoryFill(m, b+12, i(0), i(196))
	if r < 0 {
		goto d
	}
	l = c
e:
	t = Fn52008(m, l, 0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		e = j
		goto f
	}
	x = *I(p.Add(a, u(c)))
	y = i(*S(p.Add(a, u(k))))
	if y < 0 {
		goto g
	}
	n = c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	Fn52178(m, 3867, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = 3867
f:
	o = c + 12
	if o != h {
		c = o
		j = e
		goto c
	}
	f = e
a:
	m.G0 = b + 208
	return f
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = s
	goto e
g:
	n = x
	goto h
i:
	return 0
}
func Fn64886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, c, j, l, n, o, d, q, r, s, t, e, w, x i
	var y, z, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, c, 11581624, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	e = 16
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	f = 0
d:
	m.G0 = b + 16
	return f
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn52178(m, 3938, 0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 1
	goto d
b:
	d = *I(p.Add(a, k[82]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, d, 11581636, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	e = 20
	goto c
e:
	return 0
}
func Fn65086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, k, l, n, o, q, e, f, r, c i
	var s, t j
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		c = d
		goto a
	}
	g = Fn9471(m, l1, 227977)
	a = m.M
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h == 0 {
		c = d
		goto a
	}
	s = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = s
b:
	c = 0
a:
	return c
c:
	k = Fn9471(m, l1, 61055)
	a = m.M
	if k != 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if l == 0 {
		c = d
		goto a
	}
	t = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = t
	goto b
d:
	n = Fn9471(m, l1, 407493)
	a = m.M
	if n == 0 {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(o)
		goto b
	}
	q = Fn9471(m, l1, 72560)
	a = m.M
	if q != 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, v(u(l0))+16))
	if e == f {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = (e - f) >> 2
	goto b
e:
	r = Fn9471(m, l1, 255977)
	a = m.M
	if r != 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	goto b
}
func Fn65654(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	c := m.M
	var z, o, A, d, C, e, D, E, g, f, q, F, k, r, l, G i
	var I i
	var a, s, t, w, n, x, y j
	z = m.G0
	o = z - 16
	m.G0 = o
	if -1 < l0 {
		a = l0
		d = l1
	} else {
		if -1 < l2 {
			a = l0
			d = l1
		} else {
			A = 45
			*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(A)
			a = 0 - l0
			d = l1 + 1
		}
	}
	C = m.G0
	e = C - 16
	m.G0 = e
	if 9999999999 < v(a) {
		E = Fn65657(m, e+14, a)
		c = m.M
		g = E
	} else {
		D = Fn65656(m, e+15, a)
		c = m.M
		g = D
	}
	m.G0 = e + 16
	f = d + g
	if g&1 != 0 {
		q = f + -1
		s = 10
		t = base.I64_div_u_s(a, s)
		F = base.I32_wrap_i64(a-t*s) | 48
		*B(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 1))) = b(F)
		k = q
		w = t
	} else {
		k = f
		w = a
	}
	if u(k) <= u(d) {
	} else {
		r = k
		n = w
		for {
			l = r + -2
			x = 100
			y = base.I64_div_u_s(n, x)
			G = i(*H(p.Add(c, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-y*x)<<1)), 11140344, 2))))
			*H(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 2))) = h(G)
			if u(d) < u(l) {
				r = l
				n = y
				continue
			}
			break
			break
		}
	}
	I = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))) = b(I)
	m.G0 = o + 16
	return f
}
func Fn65666(m *base.Module, l0 int32) int32 {
	var a i
	if 59 < l0 {
		goto c
	}
	if l0 == 33 {
		goto d
	}
	if l0 != 47 {
		goto a
	}
	return 1494181
e:
	return 1010098
b:
	return a
a:
	a = 295590
	goto b
f:
	if l0 == 256 {
		goto e
	}
	goto a
d:
	return 1494760
c:
	switch l0 + -60 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
	case 4, 5, 6, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto a
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		a = 767075
		goto b
	case 13:
		goto l
	case 23:
		goto m
	case 24:
		goto n
	default:
		goto f
	}
	return 1493825
n:
	return 766960
j:
	return 777354
i:
	return 1493887
g:
	return 1494099
h:
	return 1494095
k:
	return 1010111
l:
	return 779042
m:
	return 899512
}
func Fn65692(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, o, q, r, f, s, t, b, g, w, x, d, y, h i
	var k, z, A, B, C, D, E i
	var e j
	l = m.G0
	c = l - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if 499999 < u(n) {
		f = *I(p.Add(a, v(u(l0))+20))
		if 58 < u(f) {
			base.MemoryCopy(m, c+4, l0, i(40))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
			b = c + 4
			g = c + 44
			w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
			x = base.I32_div_u_s(i(500000500), i(1000))
			d = w + x
			*I(p.Add(a, v(u(b))+24)) = d
			if u(d) < 1000000 {
			} else {
				y = base.I32_rem_u_s(d, i(1000000))
				*I(p.Add(a, v(u(b))+24)) = y
				h = *I(p.Add(a, v(u(b))+20))
				if 58 < u(h) {
					*I(p.Add(a, v(u(b))+20)) = 0
					k = *I(p.Add(a, v(u(b))+16))
					if 58 < u(k) {
						*I(p.Add(a, v(u(b))+16)) = 0
						z = *I(p.Add(a, v(u(b))+12))
						*I(p.Add(a, v(u(b))+12)) = z + 1
					} else {
						*I(p.Add(a, v(u(b))+16)) = k + 1
					}
				} else {
					*I(p.Add(a, v(u(b))+20)) = h + 1
				}
			}
			A = Fn65671(m, b)
			a = m.M
			if A == 0 {
			} else {
				*J(p.Add(a, v(u(b))+16)) = 253403070523
				*J(p.Add(a, v(u(b))+8)) = 3599182594048
				*I(p.Add(a, v(u(b))+24)) = 0
				B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				*I(p.Add(a, u(g))) = B | 2
			}
			C = *I(p.Add(a, v(u(c))+20))
			D = *I(p.Add(a, v(u(c))+16))
			E = *I(p.Add(a, v(u(c))+24))
			e = base.I64_extend_i32_u(C*100 + D*10000 + E)
		} else {
			s = *I(p.Add(a, v(u(l0))+12))
			t = *I(p.Add(a, v(u(l0))+16))
			e = base.I64_extend_i32_u(s*10000+f+t*100) + 1
		}
	} else {
		o = *I(p.Add(a, v(u(l0))+16))
		q = *I(p.Add(a, v(u(l0))+12))
		r = *I(p.Add(a, v(u(l0))+20))
		e = base.I64_extend_i32_u(o*100 + q*10000 + r)
	}
	m.G0 = c + 48
	return e
}
func Fn65801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, f, b, l, n, c, o, g, q, d, h, e, j, r i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	b = k + f
	*I(p.Add(a, v(u(l1))+4)) = b
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14725872, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = i(u(l)>>(uint(0-b)%32)) & n
	if u(b) < 33 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if u(c) < u(o) {
			d = *I(p.Add(a, v(u(l1))+12))
			if c == d {
			} else {
				h = i(u(b) >> 3)
				if u(c-h) < u(d) {
					e = c - d
				} else {
					e = h
				}
				*I(p.Add(a, v(u(l1))+4)) = b - e<<3
				j = c - e
				*I(p.Add(a, v(u(l1))+8)) = j
				r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
				*I(p.Add(a, u(l1))) = r
			}
		} else {
			*I(p.Add(a, v(u(l1))+4)) = b & 7
			g = c - i(u(b)>>3)
			*I(p.Add(a, v(u(l1))+8)) = g
			q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			*I(p.Add(a, u(l1))) = q
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 14726000
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2 + 4
	return
}
func Fn65994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, f, b, l, n, c, o, g, q, d, h, e, j, r i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = k + f
	*I(p.Add(a, v(u(l1))+4)) = b
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14733184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = i(u(l)>>(uint(0-b)%32)) & n
	if u(b) < 33 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if u(c) < u(o) {
			d = *I(p.Add(a, v(u(l1))+12))
			if c == d {
			} else {
				h = i(u(b) >> 3)
				if u(c-h) < u(d) {
					e = c - d
				} else {
					e = h
				}
				*I(p.Add(a, v(u(l1))+4)) = b - e<<3
				j = c - e
				*I(p.Add(a, v(u(l1))+8)) = j
				r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
				*I(p.Add(a, u(l1))) = r
			}
		} else {
			*I(p.Add(a, v(u(l1))+4)) = b & 7
			g = c - i(u(b)>>3)
			*I(p.Add(a, v(u(l1))+8)) = g
			q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			*I(p.Add(a, u(l1))) = q
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 14733312
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2 + 8
	return
}
func Fn66150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var o, q, b, r, c, e, f, s, t, w, x, d, g, h, y, k i
	var l, z i
	var n j
	if l3&255 == 0 {
		goto b
	}
	o = Fn66141(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b&1 == 0 {
		c = b
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b&-2)), 0, 4)))
	c = r
c:
	e = l1 + 1
	f = l0 + base.I32_wrap_i64(j(v(l3)>>48))
	if c == 0 {
		goto d
	}
	s = Fn66131(m, l2, e, f, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
e:
	n = j(1)<<(uint(j(v(l3)>>16)&255)%64) | l5
	if d != 0 {
		goto f
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if g == 0 {
		goto g
	}
	h = l0 + g
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = y | base.I32_wrap_i64(n)
g:
	return 0
a:
	return 0
d:
	w = Fn66151(m, e, l2, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto e
f:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if k == 0 {
		goto h
	}
	l = l0 + k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = z | base.I32_wrap_i64(n)
h:
	return d
}
func Fn66250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, c, X, Y, Z, d, aa, ab, ac, l, x, ad, ae, y, z, af i
	var ag, A, C, ah, ai, D, E, e, aj, g, q, f, F, n, r, G i
	var ak, s, H, K, L, N, O, t, h, k, P, Q, R, S, T, o i
	var al, U, am, an, ao, ap, aq, ar i
	var w, as, at, au, av, aw, ax, V j
	_ = ap
	W = m.G0
	c = W - 32
	m.G0 = c
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+l1<<2)), 0, 4)))
	d = Z + -1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if X != ab {
		goto b
	}
	ac = *I(p.Add(a, v(u(l2))+4))
	if ac == 0 {
		goto c
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = w
	l = c + 24
	x = -1
d:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 7, 1))))
	if ae == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(l))+4)) = y + -1
	if 0 < y {
		goto f
	}
e:
	Fn66259(m, l)
	a = m.M
f:
	z = x + 1
	if z != 0 {
		x = z
		goto d
	}
	af = *I(p.Add(a, v(u(c))+24))
	ag = i(*B(p.Add(a, v(u(c))+28)))
	A = 24
	C = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag*A+A)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(C))) = ai
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = w
	D = 16
	E = c + D
	e = c + 8
	aj = m.G0
	g = aj - D
	m.G0 = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = *I(p.Add(a, u(e)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))))
	if F != 0 {
		goto g
	}
	Fn66259(m, e)
	a = m.M
	n = 24
	r = f + q*n
	G = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, v(u(e))+4))
	s = G + ak*n
	as = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = as
	H = 16
	at = *J(p.Add(a, base.MemoryEA(m, v(u(s+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+H)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(s+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+n)), 0, 8))) = au
	o = G
a:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6, 1))))
	U = -1
	am = al + U
	*B(p.Add(a, v(u(o))+6)) = b(am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = an + U
	V = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = V
	*J(p.Add(a, u(g))) = V
	Fn66265(m, E, d, g)
	a = m.M
	if F != 0 {
		goto h
	}
	Fn66257(m, E)
	a = m.M
h:
	m.G0 = g + 16
	ao = *I(p.Add(a, v(u(d))+12))
	if ao != 0 {
		goto i
	}
	ap = Fn66248(m, l0, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto j
	}
	ar = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+l1<<2)), 0, 4))) = 0
i:
	m.G0 = c + 32
	return
g:
	K = i(*B(p.Add(a, v(u(f))+6)))
	L = q + 1
	N = L & 255
	if K == N {
		o = f
		goto a
	}
	O = f + 8
	t = 24
	h = O + q*t
	k = O + N*t
	P = (K - L) & 255 * t
k:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = av
	Q = 16
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(k+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+Q)), 0, 8))) = aw
	R = 8
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(k+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+R)), 0, 8))) = ax
	S = 24
	T = P + -24
	if T != 0 {
		h = h + S
		k = k + S
		P = T
		goto k
	}
	o = f
	goto a
j:
	return
}
func Fn66513(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, r, b, D, e, s, f, t, g, E, l, F, w, x, n, c i
	var G, y, K, o, z, A, q, L, d, N, O, P, Q i
	var B j
	C = Fn66514(m, l0)
	a = m.M
	if C != 0 {
		n = -2
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 2
		r = 0
		*I(p.Add(a, v(u(l0))+8)) = r
		*J(p.Add(a, v(u(l0))+20)) = 0
		b = *I(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = r
		D = *I(p.Add(a, v(u(b))+8))
		*I(p.Add(a, v(u(b))+16)) = D
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		if -1 < e {
			f = e
		} else {
			s = 0 - e
			*I(p.Add(a, v(u(b))+24)) = s
			f = s
		}
		if f == 2 {
			t = 57
		} else {
			t = 42
		}
		*I(p.Add(a, v(u(b))+4)) = t
		if f != 2 {
			l = 0
			F = Fn66508(m, l, l, l)
			a = m.M
			w = F
		} else {
			g = 0
			E = Fn66510(m, g, g, g)
			a = m.M
			w = E
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 5820, 8))) = 0
		x = 0
		*H(p.Add(a, v(u(b))+v(k[83]))) = h(x)
		*I(p.Add(a, v(u(b))+2872)) = 14745160
		*I(p.Add(a, v(u(b))+2860)) = 14745140
		*I(p.Add(a, v(u(b))+2848)) = 14745120
		*I(p.Add(a, v(u(b))+40)) = -2
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = w
		*I(p.Add(a, v(u(b))+2864)) = b + 2684
		*I(p.Add(a, v(u(b))+2852)) = b + 2440
		*I(p.Add(a, v(u(b))+2840)) = b + 148
		Fn66536(m, b)
		a = m.M
		n = x
	}
	if n != 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		y = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = G << (uint(y) % 32)
		K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
		o = K<<(uint(y)%32) + -2
		z = *I(p.Add(a, v(u(c))+68))
		A = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 2))) = h(A)
		if o == A {
		} else {
			base.MemoryFill(m, z, i(0), o)
		}
		q = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 5832, 4))) = q
		*I(p.Add(a, v(u(c))+v(k[84]))) = q
		B = 8589934592
		*J(p.Add(a, v(u(c))+116)) = B
		*J(p.Add(a, v(u(c))+104)) = 0
		*J(p.Add(a, v(u(c))+92)) = B
		*I(p.Add(a, v(u(c))+72)) = q
		L = *I(p.Add(a, v(u(c))+132))
		d = L * 12
		N = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(k[85]))), 0, 2))))
		*I(p.Add(a, v(u(c))+144)) = N
		O = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(k[86]))), 0, 2))))
		*I(p.Add(a, v(u(c))+140)) = O
		P = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(k[87]))), 0, 2))))
		*I(p.Add(a, v(u(c))+128)) = P
		Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(k[88]))), 0, 2))))
		*I(p.Add(a, v(u(c))+124)) = Q
	}
	return n
}
