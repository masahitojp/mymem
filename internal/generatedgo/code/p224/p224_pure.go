package p224

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p223"
	"sync/atomic"
	p "unsafe"
)

func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, o, y, z, A, e, h, j, k, B, C, D, q, l, f, E i
	var F, G, r, b, s, H, t, n, w, d, J, K, x, L, N, O i
	var P, Q, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 708, 4)))
	if c == 0 {
		goto b
	}
	if l6 == 0 {
		goto j
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = o
	if l2|l3 == o {
		g = 1
		goto d
	}
j:
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	y = Fn225(m, l0, c, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = Fn226(m, 9361952, 14, A)
	a = m.M
	if e != -1 {
		goto k
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
	if l4 == h {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
l:
	if l5 != 0 {
		q = h
		goto f
	}
g:
	l = 1
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l != 0 {
		goto m
	}
	Fn261(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	return 0
d:
	return g
c:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = q
	goto g
k:
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<2+716)), 0, 4)))
	if k == j {
		l = j
		goto h
	}
	B = Fn378(m, k)
	a = m.M
	if B == 0 {
		l = j
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	if l4 == 0 {
		goto n
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<2+564)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
n:
	if l5 == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<2+772)), 0, 4)))
	q = D
	goto f
m:
	if f == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if F != 0 {
		goto o
	}
	if f != 0 {
		goto p
	}
	r = 0
q:
	if r&2097152 == 0 {
		goto b
	}
o:
	b = *I(p.Add(a, v(u(c))+28))
	if l4 == 0 {
		goto i
	}
	if b == 64 {
		goto i
	}
	s = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if H == s {
		g = s
		goto d
	}
i:
	if l7 != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l1)))
	if t < 769 {
		goto a
	}
	if t&-256 != 768 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+24))
	if n == 128 {
		goto r
	}
	if n == 64 {
		goto s
	}
	if n != 4 {
		goto a
	}
	w = 1
	if b != w {
		g = w
		goto d
	}
	d = 915
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	x = Fn376(m, J, d, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if x == 0 {
		goto a
	}
	N = *I(p.Add(a, u(l2)))
	Fn261(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, u(l3)))
	Fn260(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, u(l3))) = 0
	*I(p.Add(a, u(l2))) = x
a:
	g = 1
	goto d
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	r = G
	goto q
r:
	if b != 2 {
		goto t
	}
	d = 918
	goto e
s:
	if b == 2 {
		d = 916
		goto e
	}
	if b != 16 {
		goto a
	}
	d = 948
	goto e
t:
	if b != 16 {
		goto a
	}
	d = 950
	goto e
}
func Fn336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, x, g, y, z, b, e, h, A, k, C, D, l, n, E i
	var F, o, G, H, K, L, N, O, P, f, Q, R, S, T, V, W i
	var X, Y, Z, aa, ab, q, r, ac, s, ad, c, ae, af i
	var t, ag, ah j
	_, _ = N, ae
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 584, 4)))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 656, 4)))
	if x != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+60))
	if g == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(d))+620))
	if y != 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 1))))
	if z&1 != 0 {
		goto b
	}
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = e & l1
	if h == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+936))
	if A == 0 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 1))))
	if D&8 != 0 {
		goto a
	}
	l = *I(p.Add(a, u(k)))
	if l < 772 {
		goto a
	}
	if l == 65536 {
		goto a
	}
g:
	if e&512 != 0 {
		f = b
		goto f
	}
	n = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 1))))
	if F&8 != 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	o = *I(p.Add(a, u(n)))
	if o < 772 {
		goto c
	}
	if o == 65536 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if G == 0 {
		goto h
	}
	H = i(*B(p.Add(a, v(u(l0))+1987)))
	if H&1 == 0 {
		goto c
	}
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if K != 0 {
		goto c
	}
	L = i(*B(p.Add(a, v(u(l0))+1985)))
	if L&64 == 0 {
		f = b
		goto f
	}
c:
	N = Fn462(m, b, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+2264))
	f = P
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	if Q == 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+1880))
	S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, R, i(788), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < S) == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+32))
	V = *I(p.Add(a, v(u(l0))+1880))
	W = *I(p.Add(a, v(u(l0))+2264))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, T, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if Y != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
a:
	if e&128 != 0 {
		goto b
	}
	if h != l1 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+2264))
	if l1&1 != 0 {
		goto i
	}
	r = 88
j:
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+r, i(0), 4)))))
	s = 255
	if ac&s != s {
		goto b
	}
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	t = 1000000000
	ae = Fn9115(m, 0, t, c+8)
	a = m.M
	ag = *J(p.Add(a, v(u(c))+8))
	ah = base.I64_div_u_s(ag, t)
	m.G0 = c + 16
	Fn475(m, q, ah)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
b:
	return
d:
	return
i:
	r = 76
	goto j
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, o, q, r, s, e, t, w, f, x, g, h, j, y, z i
	var A, k, C, D, E, l, F, G, H, J, K, n, L, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l2 != 8192 {
		goto c
	}
	if u(c) < 4 {
		goto d
	}
	b = *I(p.Add(a, u(l1)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	q = i(*B(p.Add(a, v(u(b))+2)))
	r = i(*B(p.Add(a, v(u(b))+1)))
	s = i(*B(p.Add(a, u(b))))
	e = c + -4
	*I(p.Add(a, v(u(l1))+4)) = e
	*I(p.Add(a, u(l1))) = b + 4
	if e == 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 522350, 2073, 537240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 50, 174, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	return d
c:
	if c == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 522350, 2099, 537240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 50, 110, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	h = r<<16 | s<<24 | q<<8 | o
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 748, 4))) = h
	j = 1
	y = i(*B(p.Add(a, v(u(l0))+221)))
	if y&32 == 0 {
		d = j
		goto b
	}
	if h == -1 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(g))+748)) = 1
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 522350, 2091, 537240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 47, 174, k, k)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4)))
	if G == 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+936))
	if H != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 522350, 2110, 537240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 47, 110, n, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
h:
	*I(p.Add(a, v(u(l0))+2204)) = 2
	d = 1
	goto b
}
func Fn905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, l, n, z, o, A, C, f, D, g, E, e, F, q, G i
	var r, H, J, s, K, b, L, N, h, O, j, P, t, Q, R, w i
	var S, T, U, V, W, x, X, Y, k, Z, c i
	y = m.G0
	d = y - 16
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, u(l1)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*I(p.Add(a, v(u(l1))+4)) = l + -1
	o = 1
	*I(p.Add(a, u(l1))) = n + o
	if z == o {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522379, 2928, 30727)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 50, 329, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 16
	return c
d:
	g = d + 12
	E = *I(p.Add(a, v(u(l1))+4))
	if u(E) < 3 {
		s = 0
		goto e
	}
	e = *I(p.Add(a, u(l1)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = F << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = q
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	r = G<<8 | q
	*I(p.Add(a, u(g))) = r
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	*I(p.Add(a, u(g))) = r | H
	*I(p.Add(a, u(l1))) = e + 3
	J = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = J + -3
	s = 1
e:
	if s == 0 {
		goto f
	}
	K = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if K == b {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 522379, 2933, 30727)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 50, 159, h, h)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = h
		goto b
	}
a:
	return 0
g:
	j = Fn3730(m, b, 522379, 2936)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2096, 4))) = j
	if j != 0 {
		goto h
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2100, 4))) = t
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 522379, 2939, 30727)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 524303, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = t
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2100, 4))) = b
	T = *I(p.Add(a, v(u(l1))+4))
	if u(T) < u(b) {
		x = 0
		goto i
	}
	if b == 0 {
		goto j
	}
	U = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, j, U, b)
j:
	V = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = V + b
	W = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = W - b
	x = 1
i:
	if x != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 522379, 2944, 30727)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 50, 159, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, n, o, e, q, k, r, s, f, t, w, x, y, z, A i
	var B, g, C, D, E, h, F, b i
	var c j
	l = m.G0
	d = l - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 522427, 335, 1054273)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 786690, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = e
b:
	m.G0 = d + 16
	return b
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k&-257 == l2 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 522427, 339, 1054273)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 225, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = f
		goto b
	}
a:
	return 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = *I(p.Add(a, u(l1)))
	y = Fn1019(m, d+8, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = 0
		goto b
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if k&256 == 0 {
		goto e
	}
	if c < 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0 - c
	b = 1
	goto b
e:
	if c < 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	b = 1
	goto b
f:
	if c == j(-9223372036854775807-1) {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = j(-9223372036854775807 - 1)
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522427, 275, 1054316)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 13, 224, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = g
	goto b
g:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 522427, 282, 1054316)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 223, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ep, D, e, a8, eq, er, es, k, B, C, et, L, eu, ev, s, f i
	var a9, ba, bb, N, O, bc, bd, P, Q, R, be, bf, S, T, bg, bh i
	var V, bi, g, b, bj, bk, bl, W, X, bm, bn, Y, Z, aa, bo, bp i
	var ab, ac, ad, ae, bq, br, af, ag, ah, ai, aj, bs, bt, ak, al, am i
	var an, ao, ap, bu, bv, aq, ar, as, at, au, av, aw, bw, bx, ax, ay i
	var az, aA, aB, aC, by, bz, aD, aE, aF, aG, aH, bA, bB, aI, aJ, aK i
	var aL, bC, bD, aM, aN, aO, bE, bF, aP, aQ, bG, bH, aR, bI, n, E i
	var bJ, bK, bL, ew, ex, aS, bM, bN, aT, aU, F, aV, bO, bP, ey, ez i
	var eA, eB, eC, bQ, bR, y, eD, bS, z, eE, bT, A, eF, bU, bV, bW i
	var eG, eH, t, w, l, q, G, bX, eI, eJ, bY, aW, aX, bZ, aY, b0 i
	var eK, aZ, eL, a0, eM, b1, b2, b3, b4, b5, H, eN, b6, eO, eP, o i
	var J, b7, b8, b9, ca, eQ, eR, a1, cb, cc, a2, a3, K, a4, cd, ce i
	var eS, eT, eU, eV, cf, eW, eX, x, cg, eY, ch, eZ, a5, ci, cj, ck i
	var a6, a7, e0, e1, cl, cm i
	var cn, co, e2, e3, cp, h, cq, r, cr, cs, ct, e4, e5, cu, cv, cw j
	var e6, e7, cx, cy, cz, e8, e9, cA, cB, cC, cD, cE, fa, fb, cF, cG j
	var cH, fc, fd, cI, cJ, cK, cL, cM, cN, cO, fe, ff, cP, c, cQ, d j
	var cR, cS, cT, fg, fh, cU, cV, cW, fi, fj, cX, cY, cZ, fk, fl, c0 j
	var c1, c2, c3, c4, fm, fn, c5, c6, c7, fo, fp, c8, c9, da, fq, fr j
	var db, dc, dd, fs, ft, de, df, dg, fu, fv, dh, di, dj, dk, dl, fw j
	var fx, dm, dn, do, fy, fz, dp, dq, dr, fA, fB, ds, dt, du, fC, fD j
	var dv, dw, dx, fE, fF, dy, dz, dA, fG, fH, dB, dC, dD, fI, fJ, dE j
	var dF, dG, dH, dI, fK, fL, dJ, dK, dL, fM, fN, dM, dN, dO, fO, fP j
	var dP, dQ, dR, fQ, fR, dS, dT, dU, fS, fT, dV, dW, dX, fU, fV, dY j
	var dZ, d0, d1, d2, fW, fX, d3, d4, d5, fY, fZ, d6, d7, d8, f0, f1 j
	var d9, ea, eb, f2, f3, ec, ed, ee, ef, eg, f4, f5, eh, ei, ej, f6 j
	var f7, ek, el, em, en, eo j
	_, _, _, _, _, _, _, _, _, _ = eA, eB, eC, eD, eE, eF, eI, eJ, eU, eV
	ep = m.G0
	D = ep - 128
	m.G0 = D
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 0 < e {
		goto h
	}
	a8 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = a8
	*I(p.Add(a, v(u(l0))+4)) = a8
	cm = 1
i:
	m.G0 = D + 128
	return cm
h:
	Fn1421(m, l2)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if l1 != l0 {
		k = l0
		goto j
	}
	er = Fn1423(m, l2)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	k = er
j:
	B = 0
	C = Fn1423(m, l2)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if k == 0 {
		x = B
		goto b
	}
	if C == 0 {
		x = B
		goto b
	}
	L = e << 1
	eu = Fn1370(m, k, L)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		x = B
		goto b
	}
	switch e + -4 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if 15 < u(e) {
		goto m
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	E = *I(p.Add(a, u(l1)))
	bJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bJ
	*I(p.Add(a, base.MemoryEA(m, v(u(n+e<<3+-4)), 0, 4))) = bJ
	bK = n + 4
	if 2 <= e {
		goto n
	}
	aS = bK
	bM = E
o:
	bN = e << 1
	aT = aS
	aU = bM
	F = e + -2
	aV = e<<2 + aS + -8
p:
	if F < 1 {
		goto q
	}
	bO = 4
	bP = aU + bO
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	ez = Fn1425(m, aT, bP, F, ey)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = ez
	aT = aT + 8
	aU = bP
	F = F + -1
	aV = aV + bO
	goto p
a:
	return 0
b:
	if l2 == 0 {
		goto e
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if cg == 0 {
		goto r
	}
	*I(p.Add(a, v(u(l2))+36)) = cg + -1
s:
	cm = x
	goto i
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = L
	cf = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = cf
	if l0 == k {
		goto t
	}
	eW = Fn1369(m, l0, k)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		x = cf
		goto b
	}
t:
	x = 1
	goto b
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	b = *I(p.Add(a, u(l1)))
	cN = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	cO = cN * cN
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = u(cO)
	fe = j(*U(p.Add(a, u(b))))
	ff = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))))
	cP = fe * ff
	c = 32
	cQ = cP + j(v(cO)>>(uint(c)%64))
	d = 4294967295
	cR = cQ&d + cP
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = u(cR)
	cS = j(*U(p.Add(a, v(u(b))+4)))
	bj = base.I32_wrap_i64(j(v(cR) >> (uint(c) % 64)))
	bk = bj + base.I32_wrap_i64(j(v(cQ)>>(uint(c)%64)))
	cT = cS*cS + base.I64_extend_i32_u(bk)
	fg = j(*U(p.Add(a, u(b))))
	fh = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
	cU = fg * fh
	cV = cT&d + cU
	cW = cV&d + cU
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = u(cW)
	fi = j(*U(p.Add(a, u(b))))
	fj = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	cX = fi * fj
	bl = base.I32_wrap_i64(j(v(cT) >> (uint(c) % 64)))
	W = bl + base.B2i32(u(bk) < u(bj))
	X = W + base.I32_wrap_i64(j(v(cV)>>(uint(c)%64)))
	bm = X + base.I32_wrap_i64(j(v(cW)>>(uint(c)%64)))
	cY = cX + base.I64_extend_i32_u(bm)
	cZ = cY&d + cX
	fk = j(*U(p.Add(a, v(u(b))+4)))
	fl = j(*U(p.Add(a, v(u(b))+8)))
	c0 = fk * fl
	c1 = cZ&d + c0
	c2 = c1&d + c0
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = u(c2)
	c3 = j(*U(p.Add(a, v(u(b))+8)))
	bn = base.B2i32(u(X) < u(W)) + base.B2i32(u(W) < u(bl)) + base.B2i32(u(bm) < u(X))
	Y = bn + base.I32_wrap_i64(j(v(cY)>>(uint(c)%64)))
	Z = Y + base.I32_wrap_i64(j(v(cZ)>>(uint(c)%64)))
	aa = Z + base.I32_wrap_i64(j(v(c1)>>(uint(c)%64)))
	bo = aa + base.I32_wrap_i64(j(v(c2)>>(uint(c)%64)))
	c4 = c3*c3 + base.I64_extend_i32_u(bo)
	fm = j(*U(p.Add(a, v(u(b))+4)))
	fn = j(*U(p.Add(a, v(u(b))+12)))
	c5 = fm * fn
	c6 = c4&d + c5
	c7 = c6&d + c5
	fo = j(*U(p.Add(a, u(b))))
	fp = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))))
	c8 = fo * fp
	c9 = c7&d + c8
	da = c9&d + c8
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = u(da)
	fq = j(*U(p.Add(a, u(b))))
	fr = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))))
	db = fq * fr
	bp = base.B2i32(u(Z) < u(Y)) + base.B2i32(u(Y) < u(bn)) + base.B2i32(u(aa) < u(Z)) + base.B2i32(u(bo) < u(aa))
	ab = bp + base.I32_wrap_i64(j(v(c4)>>(uint(c)%64)))
	ac = ab + base.I32_wrap_i64(j(v(c6)>>(uint(c)%64)))
	ad = ac + base.I32_wrap_i64(j(v(c7)>>(uint(c)%64)))
	ae = ad + base.I32_wrap_i64(j(v(c9)>>(uint(c)%64)))
	bq = ae + base.I32_wrap_i64(j(v(da)>>(uint(c)%64)))
	dc = db + base.I64_extend_i32_u(bq)
	dd = dc&d + db
	fs = j(*U(p.Add(a, v(u(b))+4)))
	ft = j(*U(p.Add(a, v(u(b))+16)))
	de = fs * ft
	df = dd&d + de
	dg = df&d + de
	fu = j(*U(p.Add(a, v(u(b))+8)))
	fv = j(*U(p.Add(a, v(u(b))+12)))
	dh = fu * fv
	di = dg&d + dh
	dj = di&d + dh
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = u(dj)
	dk = j(*U(p.Add(a, v(u(b))+12)))
	br = base.B2i32(u(ac) < u(ab)) + base.B2i32(u(ab) < u(bp)) + base.B2i32(u(ad) < u(ac)) + base.B2i32(u(ae) < u(ad)) + base.B2i32(u(bq) < u(ae))
	af = br + base.I32_wrap_i64(j(v(dc)>>(uint(c)%64)))
	ag = af + base.I32_wrap_i64(j(v(dd)>>(uint(c)%64)))
	ah = ag + base.I32_wrap_i64(j(v(df)>>(uint(c)%64)))
	ai = ah + base.I32_wrap_i64(j(v(dg)>>(uint(c)%64)))
	aj = ai + base.I32_wrap_i64(j(v(di)>>(uint(c)%64)))
	bs = aj + base.I32_wrap_i64(j(v(dj)>>(uint(c)%64)))
	dl = dk*dk + base.I64_extend_i32_u(bs)
	fw = j(*U(p.Add(a, v(u(b))+8)))
	fx = j(*U(p.Add(a, v(u(b))+16)))
	dm = fw * fx
	dn = dl&d + dm
	do = dn&d + dm
	fy = j(*U(p.Add(a, v(u(b))+4)))
	fz = j(*U(p.Add(a, v(u(b))+20)))
	dp = fy * fz
	dq = do&d + dp
	dr = dq&d + dp
	fA = j(*U(p.Add(a, u(b))))
	fB = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	ds = fA * fB
	dt = dr&d + ds
	du = dt&d + ds
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = u(du)
	fC = j(*U(p.Add(a, u(b))))
	fD = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))))
	dv = fC * fD
	bt = base.B2i32(u(ag) < u(af)) + base.B2i32(u(af) < u(br)) + base.B2i32(u(ah) < u(ag)) + base.B2i32(u(ai) < u(ah)) + base.B2i32(u(aj) < u(ai)) + base.B2i32(u(bs) < u(aj))
	ak = bt + base.I32_wrap_i64(j(v(dl)>>(uint(c)%64)))
	al = ak + base.I32_wrap_i64(j(v(dn)>>(uint(c)%64)))
	am = al + base.I32_wrap_i64(j(v(do)>>(uint(c)%64)))
	an = am + base.I32_wrap_i64(j(v(dq)>>(uint(c)%64)))
	ao = an + base.I32_wrap_i64(j(v(dr)>>(uint(c)%64)))
	ap = ao + base.I32_wrap_i64(j(v(dt)>>(uint(c)%64)))
	bu = ap + base.I32_wrap_i64(j(v(du)>>(uint(c)%64)))
	dw = dv + base.I64_extend_i32_u(bu)
	dx = dw&d + dv
	fE = j(*U(p.Add(a, v(u(b))+4)))
	fF = j(*U(p.Add(a, v(u(b))+24)))
	dy = fE * fF
	dz = dx&d + dy
	dA = dz&d + dy
	fG = j(*U(p.Add(a, v(u(b))+8)))
	fH = j(*U(p.Add(a, v(u(b))+20)))
	dB = fG * fH
	dC = dA&d + dB
	dD = dC&d + dB
	fI = j(*U(p.Add(a, v(u(b))+12)))
	fJ = j(*U(p.Add(a, v(u(b))+16)))
	dE = fI * fJ
	dF = dD&d + dE
	dG = dF&d + dE
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = u(dG)
	dH = j(*U(p.Add(a, v(u(b))+16)))
	bv = base.B2i32(u(al) < u(ak)) + base.B2i32(u(ak) < u(bt)) + base.B2i32(u(am) < u(al)) + base.B2i32(u(an) < u(am)) + base.B2i32(u(ao) < u(an)) + base.B2i32(u(ap) < u(ao)) + base.B2i32(u(bu) < u(ap))
	aq = bv + base.I32_wrap_i64(j(v(dw)>>(uint(c)%64)))
	ar = aq + base.I32_wrap_i64(j(v(dx)>>(uint(c)%64)))
	as = ar + base.I32_wrap_i64(j(v(dz)>>(uint(c)%64)))
	at = as + base.I32_wrap_i64(j(v(dA)>>(uint(c)%64)))
	au = at + base.I32_wrap_i64(j(v(dC)>>(uint(c)%64)))
	av = au + base.I32_wrap_i64(j(v(dD)>>(uint(c)%64)))
	aw = av + base.I32_wrap_i64(j(v(dF)>>(uint(c)%64)))
	bw = aw + base.I32_wrap_i64(j(v(dG)>>(uint(c)%64)))
	dI = dH*dH + base.I64_extend_i32_u(bw)
	fK = j(*U(p.Add(a, v(u(b))+12)))
	fL = j(*U(p.Add(a, v(u(b))+20)))
	dJ = fK * fL
	dK = dI&d + dJ
	dL = dK&d + dJ
	fM = j(*U(p.Add(a, v(u(b))+8)))
	fN = j(*U(p.Add(a, v(u(b))+24)))
	dM = fM * fN
	dN = dL&d + dM
	dO = dN&d + dM
	fO = j(*U(p.Add(a, v(u(b))+4)))
	fP = j(*U(p.Add(a, v(u(b))+28)))
	dP = fO * fP
	dQ = dO&d + dP
	dR = dQ&d + dP
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = u(dR)
	fQ = j(*U(p.Add(a, v(u(b))+8)))
	fR = j(*U(p.Add(a, v(u(b))+28)))
	dS = fQ * fR
	bx = base.B2i32(u(ar) < u(aq)) + base.B2i32(u(aq) < u(bv)) + base.B2i32(u(as) < u(ar)) + base.B2i32(u(at) < u(as)) + base.B2i32(u(au) < u(at)) + base.B2i32(u(av) < u(au)) + base.B2i32(u(aw) < u(av)) + base.B2i32(u(bw) < u(aw))
	ax = bx + base.I32_wrap_i64(j(v(dI)>>(uint(c)%64)))
	ay = ax + base.I32_wrap_i64(j(v(dK)>>(uint(c)%64)))
	az = ay + base.I32_wrap_i64(j(v(dL)>>(uint(c)%64)))
	aA = az + base.I32_wrap_i64(j(v(dN)>>(uint(c)%64)))
	aB = aA + base.I32_wrap_i64(j(v(dO)>>(uint(c)%64)))
	aC = aB + base.I32_wrap_i64(j(v(dQ)>>(uint(c)%64)))
	by = aC + base.I32_wrap_i64(j(v(dR)>>(uint(c)%64)))
	dT = dS + base.I64_extend_i32_u(by)
	dU = dT&d + dS
	fS = j(*U(p.Add(a, v(u(b))+12)))
	fT = j(*U(p.Add(a, v(u(b))+24)))
	dV = fS * fT
	dW = dU&d + dV
	dX = dW&d + dV
	fU = j(*U(p.Add(a, v(u(b))+16)))
	fV = j(*U(p.Add(a, v(u(b))+20)))
	dY = fU * fV
	dZ = dX&d + dY
	d0 = dZ&d + dY
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = u(d0)
	d1 = j(*U(p.Add(a, v(u(b))+20)))
	bz = base.B2i32(u(ay) < u(ax)) + base.B2i32(u(ax) < u(bx)) + base.B2i32(u(az) < u(ay)) + base.B2i32(u(aA) < u(az)) + base.B2i32(u(aB) < u(aA)) + base.B2i32(u(aC) < u(aB)) + base.B2i32(u(by) < u(aC))
	aD = bz + base.I32_wrap_i64(j(v(dT)>>(uint(c)%64)))
	aE = aD + base.I32_wrap_i64(j(v(dU)>>(uint(c)%64)))
	aF = aE + base.I32_wrap_i64(j(v(dW)>>(uint(c)%64)))
	aG = aF + base.I32_wrap_i64(j(v(dX)>>(uint(c)%64)))
	aH = aG + base.I32_wrap_i64(j(v(dZ)>>(uint(c)%64)))
	bA = aH + base.I32_wrap_i64(j(v(d0)>>(uint(c)%64)))
	d2 = d1*d1 + base.I64_extend_i32_u(bA)
	fW = j(*U(p.Add(a, v(u(b))+16)))
	fX = j(*U(p.Add(a, v(u(b))+24)))
	d3 = fW * fX
	d4 = d2&d + d3
	d5 = d4&d + d3
	fY = j(*U(p.Add(a, v(u(b))+12)))
	fZ = j(*U(p.Add(a, v(u(b))+28)))
	d6 = fY * fZ
	d7 = d5&d + d6
	d8 = d7&d + d6
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = u(d8)
	f0 = j(*U(p.Add(a, v(u(b))+16)))
	f1 = j(*U(p.Add(a, v(u(b))+28)))
	d9 = f0 * f1
	bB = base.B2i32(u(aE) < u(aD)) + base.B2i32(u(aD) < u(bz)) + base.B2i32(u(aF) < u(aE)) + base.B2i32(u(aG) < u(aF)) + base.B2i32(u(aH) < u(aG)) + base.B2i32(u(bA) < u(aH))
	aI = bB + base.I32_wrap_i64(j(v(d2)>>(uint(c)%64)))
	aJ = aI + base.I32_wrap_i64(j(v(d4)>>(uint(c)%64)))
	aK = aJ + base.I32_wrap_i64(j(v(d5)>>(uint(c)%64)))
	aL = aK + base.I32_wrap_i64(j(v(d7)>>(uint(c)%64)))
	bC = aL + base.I32_wrap_i64(j(v(d8)>>(uint(c)%64)))
	ea = d9 + base.I64_extend_i32_u(bC)
	eb = ea&d + d9
	f2 = j(*U(p.Add(a, v(u(b))+20)))
	f3 = j(*U(p.Add(a, v(u(b))+24)))
	ec = f2 * f3
	ed = eb&d + ec
	ee = ed&d + ec
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = u(ee)
	ef = j(*U(p.Add(a, v(u(b))+24)))
	bD = base.B2i32(u(aJ) < u(aI)) + base.B2i32(u(aI) < u(bB)) + base.B2i32(u(aK) < u(aJ)) + base.B2i32(u(aL) < u(aK)) + base.B2i32(u(bC) < u(aL))
	aM = bD + base.I32_wrap_i64(j(v(ea)>>(uint(c)%64)))
	aN = aM + base.I32_wrap_i64(j(v(eb)>>(uint(c)%64)))
	aO = aN + base.I32_wrap_i64(j(v(ed)>>(uint(c)%64)))
	bE = aO + base.I32_wrap_i64(j(v(ee)>>(uint(c)%64)))
	eg = ef*ef + base.I64_extend_i32_u(bE)
	f4 = j(*U(p.Add(a, v(u(b))+20)))
	f5 = j(*U(p.Add(a, v(u(b))+28)))
	eh = f4 * f5
	ei = eg&d + eh
	ej = ei&d + eh
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = u(ej)
	f6 = j(*U(p.Add(a, v(u(b))+24)))
	f7 = j(*U(p.Add(a, v(u(b))+28)))
	ek = f6 * f7
	bF = base.B2i32(u(aN) < u(aM)) + base.B2i32(u(aM) < u(bD)) + base.B2i32(u(aO) < u(aN)) + base.B2i32(u(bE) < u(aO))
	aP = bF + base.I32_wrap_i64(j(v(eg)>>(uint(c)%64)))
	aQ = aP + base.I32_wrap_i64(j(v(ei)>>(uint(c)%64)))
	bG = aQ + base.I32_wrap_i64(j(v(ej)>>(uint(c)%64)))
	el = ek + base.I64_extend_i32_u(bG)
	em = el&d + ek
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4))) = u(em)
	en = j(*U(p.Add(a, v(u(b))+28)))
	bH = base.B2i32(u(aQ) < u(aP)) + base.B2i32(u(aP) < u(bF)) + base.B2i32(u(bG) < u(aQ))
	aR = bH + base.I32_wrap_i64(j(v(el)>>(uint(c)%64)))
	bI = aR + base.I32_wrap_i64(j(v(em)>>(uint(c)%64)))
	eo = en*en + base.I64_extend_i32_u(bI)
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4))) = u(eo)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = base.B2i32(u(bI) < u(aR)) + base.B2i32(u(aR) < u(bH)) + base.I32_wrap_i64(j(v(eo)>>(uint(c)%64)))
	goto c
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = *I(p.Add(a, u(l1)))
	cn = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))))
	co = cn * cn
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = u(co)
	e2 = j(*U(p.Add(a, u(f))))
	e3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))))
	cp = e2 * e3
	h = 32
	cq = cp + j(v(co)>>(uint(h)%64))
	r = 4294967295
	cr = cq&r + cp
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = u(cr)
	cs = j(*U(p.Add(a, v(u(f))+4)))
	a9 = base.I32_wrap_i64(j(v(cr) >> (uint(h) % 64)))
	ba = a9 + base.I32_wrap_i64(j(v(cq)>>(uint(h)%64)))
	ct = cs*cs + base.I64_extend_i32_u(ba)
	e4 = j(*U(p.Add(a, u(f))))
	e5 = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))))
	cu = e4 * e5
	cv = ct&r + cu
	cw = cv&r + cu
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = u(cw)
	e6 = j(*U(p.Add(a, u(f))))
	e7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))))
	cx = e6 * e7
	bb = base.I32_wrap_i64(j(v(ct) >> (uint(h) % 64)))
	N = bb + base.B2i32(u(ba) < u(a9))
	O = N + base.I32_wrap_i64(j(v(cv)>>(uint(h)%64)))
	bc = O + base.I32_wrap_i64(j(v(cw)>>(uint(h)%64)))
	cy = cx + base.I64_extend_i32_u(bc)
	cz = cy&r + cx
	e8 = j(*U(p.Add(a, v(u(f))+4)))
	e9 = j(*U(p.Add(a, v(u(f))+8)))
	cA = e8 * e9
	cB = cz&r + cA
	cC = cB&r + cA
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = u(cC)
	cD = j(*U(p.Add(a, v(u(f))+8)))
	bd = base.B2i32(u(O) < u(N)) + base.B2i32(u(N) < u(bb)) + base.B2i32(u(bc) < u(O))
	P = bd + base.I32_wrap_i64(j(v(cy)>>(uint(h)%64)))
	Q = P + base.I32_wrap_i64(j(v(cz)>>(uint(h)%64)))
	R = Q + base.I32_wrap_i64(j(v(cB)>>(uint(h)%64)))
	be = R + base.I32_wrap_i64(j(v(cC)>>(uint(h)%64)))
	cE = cD*cD + base.I64_extend_i32_u(be)
	fa = j(*U(p.Add(a, v(u(f))+4)))
	fb = j(*U(p.Add(a, v(u(f))+12)))
	cF = fa * fb
	cG = cE&r + cF
	cH = cG&r + cF
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = u(cH)
	fc = j(*U(p.Add(a, v(u(f))+8)))
	fd = j(*U(p.Add(a, v(u(f))+12)))
	cI = fc * fd
	bf = base.B2i32(u(Q) < u(P)) + base.B2i32(u(P) < u(bd)) + base.B2i32(u(R) < u(Q)) + base.B2i32(u(be) < u(R))
	S = bf + base.I32_wrap_i64(j(v(cE)>>(uint(h)%64)))
	T = S + base.I32_wrap_i64(j(v(cG)>>(uint(h)%64)))
	bg = T + base.I32_wrap_i64(j(v(cH)>>(uint(h)%64)))
	cJ = cI + base.I64_extend_i32_u(bg)
	cK = cJ&r + cI
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = u(cK)
	cL = j(*U(p.Add(a, v(u(f))+12)))
	bh = base.B2i32(u(T) < u(S)) + base.B2i32(u(S) < u(bf)) + base.B2i32(u(bg) < u(T))
	V = bh + base.I32_wrap_i64(j(v(cJ)>>(uint(h)%64)))
	bi = V + base.I32_wrap_i64(j(v(cK)>>(uint(h)%64)))
	cM = cL*cL + base.I64_extend_i32_u(bi)
	*U(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = u(cM)
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4))) = base.B2i32(u(bi) < u(V)) + base.B2i32(u(V) < u(bh)) + base.I32_wrap_i64(j(v(cM)>>(uint(h)%64)))
	goto c
m:
	eC = base.B2i32(65535 < u(e))
	if 65535 < u(e) {
		goto u
	}
	bQ = 0
v:
	bR = 0
	if 65535 < u(e) {
		goto w
	}
	y = e
x:
	eD = base.B2i32(255 < u(y))
	if 255 < u(y) {
		goto y
	}
	bS = bR
z:
	if 255 < u(y) {
		goto A
	}
	z = y
B:
	eE = base.B2i32(15 < u(z))
	if 15 < u(z) {
		goto C
	}
	bT = 0
D:
	if 15 < u(z) {
		goto E
	}
	A = z
F:
	eF = base.B2i32(3 < u(A))
	if 3 < u(A) {
		goto G
	}
	bU = 0
H:
	if 3 < u(A) {
		goto I
	}
	bV = A
J:
	bW = bQ | base.B2i32(e != bR) | bS | bT | bU + base.B2i32(1 < u(bV)) + -1
	if e != i(1)<<(uint(bW)%32) {
		goto K
	}
	eG = Fn1370(m, C, i(4)<<(uint(bW)%32))
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		x = B
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	q = base.I32_div_s(e, i(2))
	switch e + -4 {
	case 0:
		goto L
	default:
	case 4:
		goto M
	}
	if 15 < e {
		goto N
	}
	Fn1481(m, t, w, e, l)
	a = m.M
d:
	goto c
n:
	bL = E + 4
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ex = Fn1426(m, bK, bL, e+-1, ew)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n+e<<2)), 0, 4))) = ex
	aS = n + 12
	bM = bL
	goto o
q:
	eA = Fn1429(m, n, n, n, bN)
	a = m.M
	Fn1427(m, D, E, e)
	a = m.M
	eB = Fn1429(m, n, n, D, bN)
	a = m.M
	goto c
K:
	eO = Fn1370(m, C, L)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		x = B
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, u(l1)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	b8 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b8
	*I(p.Add(a, base.MemoryEA(m, v(u(o+e<<3+-4)), 0, 4))) = b8
	b9 = o + 4
	if 2 <= e {
		goto O
	}
	a1 = b9
	cb = J
P:
	cc = e << 1
	a2 = a1
	a3 = cb
	K = e + -2
	a4 = e<<2 + a1 + -8
Q:
	if K < 1 {
		goto R
	}
	cd = 4
	ce = a3 + cd
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	eT = Fn1425(m, a2, ce, K, eS)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = eT
	a2 = a2 + 8
	a3 = ce
	K = K + -1
	a4 = a4 + cd
	goto Q
u:
	bQ = 16
	goto v
w:
	y = i(u(e) >> 16)
	goto x
y:
	bS = 8
	goto z
A:
	z = i(u(y) >> 8)
	goto B
C:
	bT = 4
	goto D
E:
	A = i(u(z) >> 4)
	goto F
G:
	bU = 2
	goto H
I:
	bV = i(u(A) >> 2)
	goto J
M:
	Fn1432(m, t, w)
	a = m.M
	goto d
L:
	Fn1433(m, t, w)
	a = m.M
	goto d
N:
	G = w + q<<2
	bX = Fn1397(m, w, G, q)
	a = m.M
	if bX < 1 {
		goto S
	}
	eI = Fn1430(m, l, w, G, q)
	a = m.M
T:
	bY = l + e<<3
	Fn1482(m, l+e<<2, l, q, bY)
	a = m.M
	aX = bY
U:
	Fn1482(m, t, w, q, aX)
	a = m.M
	bZ = 2
	aY = e << (uint(bZ) % 32)
	b0 = t + aY
	Fn1482(m, b0, G, q, aX)
	a = m.M
	eK = Fn1429(m, l, t, b0, e)
	a = m.M
	aZ = l + aY
	eL = Fn1430(m, aZ, l, aZ, e)
	a = m.M
	a0 = t + q<<(uint(bZ)%32)
	eM = Fn1429(m, a0, a0, aZ, e)
	a = m.M
	b1 = eK - eL + eM
	if b1 == 0 {
		goto f
	}
	b2 = a0 + aY
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b4 = b3 + b1
	*I(p.Add(a, u(b2))) = b4
	if u(b3) <= u(b4) {
		goto f
	}
	b5 = 2
	H = q<<(uint(b5)%32) + e<<(uint(b5)%32) + t + 4
V:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	b6 = eN + 1
	*I(p.Add(a, u(H))) = b6
	if b6 == 0 {
		H = H + 4
		goto V
	}
f:
	goto d
W:
	aW = e << 2
	if aW == 0 {
		goto X
	}
	base.MemoryFill(m, l+aW, i(0), aW)
X:
	aX = l + e<<3
	goto U
S:
	if -1 < bX {
		goto W
	}
	eJ = Fn1430(m, l, G, w, q)
	a = m.M
	goto T
O:
	ca = J + 4
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	eR = Fn1426(m, b9, ca, e+-1, eQ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o+e<<2)), 0, 4))) = eR
	a1 = o + 12
	cb = ca
	goto P
R:
	eU = Fn1429(m, o, o, o, cc)
	a = m.M
	Fn1427(m, b7, J, e)
	a = m.M
	eV = Fn1429(m, o, o, b7, cc)
	a = m.M
	goto c
e:
	goto s
r:
	eY = *I(p.Add(a, v(u(l2))+24))
	ch = eY + -1
	*I(p.Add(a, v(u(l2))+24)) = ch
	eZ = *I(p.Add(a, v(u(l2))+20))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ+ch<<2)), 0, 4)))
	ci = *I(p.Add(a, v(u(l2))+32))
	if u(ci) <= u(a5) {
		goto g
	}
	cj = *I(p.Add(a, v(u(l2))+12))
	ck = a5 - ci
	*I(p.Add(a, v(u(l2))+12)) = cj + ck
	a6 = ck
	a7 = (cj + -1) & 15
Y:
	if a6 == 0 {
		goto g
	}
	if a7 != 0 {
		goto Z
	}
	e0 = *I(p.Add(a, v(u(l2))+4))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 320, 4)))
	*I(p.Add(a, v(u(l2))+4)) = e1
	cl = 15
aa:
	a6 = a6 + 1
	a7 = cl
	goto Y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
	*I(p.Add(a, v(u(l2))+32)) = a5
	goto e
Z:
	cl = a7 + -1
	goto aa
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, b, k, l, n, o, q, f, g, r, s, t, w, x, d i
	var e, c i
	h = 1
	if !(h <= l1) {
		return 0
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	b = j & 255
	if -1 < j {
		d = h
		e = b
		goto b
	}
	if b&224 != 192 {
		goto f
	}
	if l1 == 1 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if k&192 == 128 {
		goto g
	}
	return -3
c:
	return -1
d:
	return -4
a:
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	c = d
	goto a
f:
	if b&240 != 224 {
		goto h
	}
	if u(l1) < 3 {
		goto c
	}
	n = -3
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if o&192 != 128 {
		c = n
		goto a
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if -65 < q {
		c = n
		goto a
	}
	f = o<<6&4032 | b<<12&61440
	if u(f) < 2048 {
		goto d
	}
	if f&63488 == 55296 {
		goto e
	}
	d = 3
	e = f | q&63
	goto b
g:
	l = b << 6 & 1984
	if u(l) < 128 {
		goto d
	}
	d = 2
	e = k&63 | l
	goto b
i:
	if u(l1) < 4 {
		goto c
	}
	g = -3
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if r&192 != 128 {
		c = g
		goto a
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if -65 < s {
		c = g
		goto a
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if -65 < t {
		c = g
		goto a
	}
	w = r<<12&258048 | b<<18&1835008
	if u(w+-1114112) < 4293918720 {
		goto d
	}
	x = 63
	d = 4
	e = s&x<<6 | t&x | w
	goto b
e:
	return -2
h:
	if b&248 == 240 {
		goto i
	}
	goto e
	goto e
}
func Fn1720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, h, t, w, x, j, y, z, A, k, B, C, D, d, E i
	var F, l, e, n, G, H, J, c, o, K, q, L, N, f, g, O i
	var P, r, Q, R i
	b = Fn3731(m, 116, 531467, 76)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = Fn4025(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = h
	if h != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531467, 83, 261538)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 5, 524303, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3734(m, b, 531467, 84)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	return b
b:
	return 0
a:
	return 0
g:
	A = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(84), 4))), u(A))
	*I(p.Add(a, v(u(b))+100)) = l1
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14758296, 4)))
	*I(p.Add(a, v(u(b))+104)) = k
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	*I(p.Add(a, v(u(b))+76)) = B
	if l0 == 0 {
		goto h
	}
	C = Fn2429(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	f = 524326
	g = 100
d:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531467, g, 261538)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 5, f, r, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	Fn1721(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	*I(p.Add(a, v(u(b))+76)) = G
	H = Fn3573(m, 6, b, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	c = b + 8
	base.MemoryFill(m, c, i(0), i(56))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 3
	o = -1
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+24)) = o
	K = *I(p.Add(a, v(u(b))+104))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if q == 0 {
		goto c
	}
	L = m.T0[q].(func(*base.Module, i) i)(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	f = 786693
	g = 125
	goto d
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(b))+104)) = e
	if e != 0 {
		n = e
		goto e
	}
	f = 524326
	g = 109
	goto d
i:
	*I(p.Add(a, v(u(b))+96)) = l0
	l = l0
	goto f
h:
	d = Fn2494(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+96)) = d
	if d != 0 {
		l = d
		goto f
	}
	F = *I(p.Add(a, v(u(b))+104))
	n = F
	goto e
}
func Fn2866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, g, h, c, j, x, e, y, f, z, A, B, C, D, l i
	var E, F, G, H, J, n, K, L, o, N, O, P, q, Q, R, r i
	var S, T, s, t, U, V, d i
	w = m.G0
	b = w - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if g == 0 {
		goto d
	}
	h = 0
	c = h
e:
	j = c + 28
	if j == 420 {
		e = h
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	if x != g {
		c = j
		goto e
	}
	e = c + 9499808
f:
	if e != 0 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = f
	z = Fn1302(m, l0, 1562763, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z < 1 {
		goto a
	}
	d = 1
c:
	m.G0 = b + 64
	return d
a:
	d = 0
	goto c
d:
	B = *I(p.Add(a, u(l1)))
	C = Fn2864(m, l0, 1555477, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l == 0 {
		goto i
	}
	E = Fn2864(m, l0, 1555471, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto a
	}
i:
	G = *I(p.Add(a, v(u(l1))+8))
	H = Fn2864(m, l0, 1555489, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+12))
	if n == 0 {
		goto j
	}
	K = Fn2864(m, l0, 1555483, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto a
	}
j:
	o = *I(p.Add(a, v(u(l1))+16))
	if o == 0 {
		goto k
	}
	N = *I(p.Add(a, v(u(l1))+20))
	O = Fn2865(m, l0, 1028502, o, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto a
	}
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if q == -1 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = q
	Q = Fn1302(m, l0, 1573233, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q < 1 {
		goto a
	}
l:
	r = *I(p.Add(a, v(u(l1))+24))
	if r == -1 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = r
	S = Fn1302(m, l0, 1573287, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S < 1 {
		goto a
	}
m:
	s = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if t == 0 {
		d = s
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	U = Fn1302(m, l0, 1573301, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 0 < U {
		d = s
		goto c
	}
	goto a
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = y
	goto h
b:
	return 0
}
func Fn3149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, h, k, l, n, o, q, c, y, r, s, z, t, e, A i
	var f, B, C, D, E, F, d, G, H, w, K i
	var g j
	x = m.G0
	b = x - 192
	m.G0 = b
	h = 96
	base.MemoryFill(m, b+h, i(0), h)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = g
	k = b + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = g
	base.MemoryFill(m, b, i(0), i(40))
	*I(p.Add(a, u(k))) = l1
	l = 2
	*I(p.Add(a, v(u(b))+48)) = l
	*I(p.Add(a, v(u(b))+68)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(b))+56)) = n
	*I(p.Add(a, v(u(b))+52)) = n
	o = *I(p.Add(a, u(l0)))
	if o != 0 {
		goto c
	}
	q = -1
d:
	*I(p.Add(a, v(u(b))+60)) = q
	c = Fn3148(m, b+48, 9493872, 86)
	a = m.M
	if c != 0 {
		goto e
	}
	t = l
	e = 923
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = l1
	*I(p.Add(a, v(u(b))+92)) = t
	A = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = l2
	*I(p.Add(a, v(u(b))+108)) = A
	*I(p.Add(a, v(u(b))+88)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = b
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, 4, c, b+88)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f < 1 {
		d = f
		goto b
	}
	C = *I(p.Add(a, v(u(b))+92))
	if C != 2 {
		d = f
		goto b
	}
	D = *I(p.Add(a, v(u(b))+120))
	E = Fn3365(m, l0, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
b:
	if d < 1 {
		w = d
		goto g
	}
	G = m.T0[e].(func(*base.Module, i, i, i) i)(m, 5, c, b+88)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = G
g:
	Fn3146(m, b+88)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = b + 192
	return w
c:
	q = o
	goto d
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = base.B2i32(y != 0)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if r != 0 {
		goto h
	}
	s = 923
i:
	z = *I(p.Add(a, u(c)))
	t = z
	e = s
	goto f
h:
	s = r
	goto i
a:
	return 0
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, g, l, n, N, o, q, e, r, s, O, P, t, w, x, y i
	var z i
	var Q, R, h, k, S, A, c, T, d, V, f, W, C, X, Y, D j
	var Z, E, aa, F, ab, G, ac, H, ad, I, ae, K, af, ag, ah, ai j
	var aj, ak, al, am j
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	g = l2
	l = l3
	n = L
	for {
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))))
		o = N ^ n&255
		q = l1 + o&15<<4
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
		R = *J(p.Add(a, u(q)))
		e = 14
		r = o
		h = Q
		k = R
		for {
			s = l1 + r&-16
			S = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
			A = 4
			c = S ^ (k<<60 | j(v(h)>>(uint(A)%64)))
			T = *J(p.Add(a, u(s)))
			d = T ^ j(v(k)>>(uint(A)%64))
			V = j(*U(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(h)&15<<2)), 9518000, 4))))
			f = d ^ V<<32
			if e == -1 {
				break
			}
			O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 1))))
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
			t = O ^ P
			w = 15
			x = l1 + t&w<<4
			W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
			C = 4
			X = *J(p.Add(a, u(x)))
			Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(c)&w<<2)), 9518000, 4))))
			e = e + -1
			r = t
			h = W ^ (d<<60 | j(v(c)>>(uint(C)%64)))
			k = X ^ j(v(f)>>(uint(C)%64)) ^ Y<<32
			continue
			break
		}
		*B(p.Add(a, v(u(l0))+7)) = b(d)
		y = base.I32_wrap_i64(c)
		*B(p.Add(a, v(u(l0))+15)) = b(y)
		D = 8
		Z = j(v(c) >> (uint(D) % 64))
		*B(p.Add(a, v(u(l0))+14)) = b(Z)
		E = 16
		aa = j(v(c) >> (uint(E) % 64))
		*B(p.Add(a, v(u(l0))+13)) = b(aa)
		F = 24
		ab = j(v(c) >> (uint(F) % 64))
		*B(p.Add(a, v(u(l0))+12)) = b(ab)
		G = 32
		ac = j(v(c) >> (uint(G) % 64))
		*B(p.Add(a, v(u(l0))+11)) = b(ac)
		H = 40
		ad = j(v(c) >> (uint(H) % 64))
		*B(p.Add(a, v(u(l0))+10)) = b(ad)
		I = 48
		ae = j(v(c) >> (uint(I) % 64))
		*B(p.Add(a, v(u(l0))+9)) = b(ae)
		K = 56
		af = j(v(c) >> (uint(K) % 64))
		*B(p.Add(a, v(u(l0))+8)) = b(af)
		ag = j(v(d) >> (uint(D) % 64))
		*B(p.Add(a, v(u(l0))+6)) = b(ag)
		ah = j(v(d) >> (uint(E) % 64))
		*B(p.Add(a, v(u(l0))+5)) = b(ah)
		ai = j(v(d) >> (uint(F) % 64))
		*B(p.Add(a, v(u(l0))+4)) = b(ai)
		aj = j(v(f) >> (uint(G) % 64))
		*B(p.Add(a, v(u(l0))+3)) = b(aj)
		ak = j(v(f) >> (uint(H) % 64))
		*B(p.Add(a, v(u(l0))+2)) = b(ak)
		al = j(v(f) >> (uint(I) % 64))
		*B(p.Add(a, v(u(l0))+1)) = b(al)
		am = j(v(f) >> (uint(K) % 64))
		*B(p.Add(a, u(l0))) = b(am)
		z = l + -16
		if z != 0 {
			g = g + 16
			l = z
			n = y
			continue
		}
		break
		break
	}
	return
}
func Fn4601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, g, r, s, t, h, w, x, y, j, z, A, B, c, C i
	var D, k, d, l, E, F, G, H, n, J, K, e, f, L, N, o i
	var O, P i
	b = Fn3731(m, 124, 531642, 77)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = Fn4025(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = g
	if g != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531642, 84, 261552)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 4, 524303, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3734(m, b, 531642, 85)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
c:
	return b
b:
	return 0
a:
	return 0
g:
	y = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(y))
	*I(p.Add(a, v(u(b))+4)) = l1
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14759368, 4)))
	*I(p.Add(a, v(u(b))+12)) = j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	*I(p.Add(a, v(u(b))+92)) = z & -1025
	if l0 == 0 {
		goto h
	}
	A = Fn2429(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	e = 524326
	f = 101
d:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 531642, f, 261552)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 4, e, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	Fn4602(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	*I(p.Add(a, v(u(b))+92)) = E & -1025
	F = Fn3573(m, 9, b, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	H = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	if n == 0 {
		goto c
	}
	J = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	e = 786693
	f = 125
	goto d
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = d
	if d != 0 {
		l = d
		goto e
	}
	e = 524326
	f = 111
	goto d
i:
	*I(p.Add(a, v(u(b))+16)) = l0
	k = l0
	goto f
h:
	c = Fn2530(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = c
	if c != 0 {
		k = c
		goto f
	}
	D = *I(p.Add(a, v(u(b))+12))
	l = D
	goto e
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, s, t, k, w, e, f, d, b, l, x, y, z, n, A, g i
	var o, C, D, q, E, c, h, F, G, H, r, I i
	if l4 != l3 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if j&254 == 106 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 532440, 87, 1073630)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 137, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return -1
c:
	if j != 107 {
		goto d
	}
	e = 0
	f = l4 + -3
	if e < f {
		goto e
	}
	d = e
f:
	b = e
g:
	if d != b {
		goto h
	}
	g = d
	o = l2 + d + 1
i:
	if g == 0 {
		goto j
	}
	c = f - g
	h = o
k:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+c)), 0, 1))))
	if F == 204 {
		goto l
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 532440, 115, 1073630)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 139, r, r)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return -1
	}
a:
	return 0
d:
	c = l4 + -2
	h = l2 + 1
	goto k
e:
	d = f
	goto f
m:
	g = b
	o = l + 2
	goto i
h:
	l = l2 + b
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+1)), 0, 1))))
	switch x + -186 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 532440, 98, 1073630)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 4, 138, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return -1
n:
	b = b + 1
	goto g
j:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 532440, 106, 1073630)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 4, 138, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
l:
	if c == 0 {
		goto o
	}
	base.MemoryCopy(m, l0, h, c)
o:
	return c
}
func Fn5906(m *base.Module, l0 int32) {
	n := m.M
	var a, b, o, c, g, d, h, e, i, q, r, s, t, w, f, x j
	var y, k, z, A, B, C, D, E, F, l j
	a = *J(p.Add(n, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = 56
	o = a << (uint(b) % 64)
	c = 65280
	g = 40
	d = 16711680
	h = 24
	e = 4278190080
	i = 8
	q = a&d<<(uint(h)%64) | a&e<<(uint(i)%64)
	r = o | a&c<<(uint(g)%64) | q
	s = r | (j(v(a)>>(uint(i)%64))&e | j(v(a)>>(uint(h)%64))&d | (j(v(a)>>(uint(g)%64))&c | j(v(a)>>(uint(b)%64))))
	t = 1
	w = s << (uint(t) % 64)
	f = *J(p.Add(n, u(l0)))
	x = f << (uint(b) % 64)
	y = 63
	k = w ^ x>>(uint(y)%64)&135
	z = 7
	A = 23
	B = 39
	*J(p.Add(n, v(u(l0))+8)) = k<<(uint(b)%64) | k&c<<(uint(g)%64) | (k&d<<(uint(h)%64) | k&e<<(uint(i)%64)) | (j(v(s)>>(uint(z)%64))&e | j(v(q)>>(uint(A)%64))&d | (j(v(r)>>(uint(B)%64))&c | j(v(w)>>(uint(b)%64))))
	C = f&d<<(uint(h)%64) | f&e<<(uint(i)%64)
	D = x | f&c<<(uint(g)%64) | C
	E = D | (j(v(f)>>(uint(i)%64))&e | j(v(f)>>(uint(h)%64))&d | (j(v(f)>>(uint(g)%64))&c | j(v(f)>>(uint(b)%64))))
	F = E << (uint(t) % 64)
	l = F | j(v(o)>>(uint(y)%64))
	*J(p.Add(n, u(l0))) = l<<(uint(b)%64) | l&c<<(uint(g)%64) | (l&d<<(uint(h)%64) | l&e<<(uint(i)%64)) | (j(v(E)>>(uint(z)%64))&e | j(v(C)>>(uint(A)%64))&d | (j(v(D)>>(uint(B)%64))&c | j(v(F)>>(uint(b)%64))))
	return
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, y, c, z, A, f, B, g, C, D, E, h, j, d, F, G i
	var H, b, J, K, L, N, t, O, e, P, Q, R, S, w, T, U i
	var V, x, k, l, n, o, q, r, W, X, Y i
	s = 0
	y = m.G0
	c = y - 80
	m.G0 = c
	z = Fn3072(m, l0, l1, l2, s)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		k = s
		goto b
	}
	f = Fn3070(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	g = Fn3068(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if l3 == 0 {
		goto g
	}
	D = Fn3073(m, g, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		x = g
		goto e
	}
g:
	h = g
	j = l5
	d = l6
h:
	F = Fn3074(m, h, c+16, c+12, 64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		x = h
		goto e
	}
	Fn3067(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = Fn3068(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	L = Fn3073(m, b, c+16, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		k = b
		goto b
	}
	if u(d) <= u(f) {
		e = 0
		goto i
	}
	t = Fn3068(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		k = b
		goto b
	}
	e = t
i:
	if l3 == 0 {
		goto j
	}
	P = Fn3073(m, b, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		l = e
		n = b
		goto c
	}
j:
	if u(f) < u(d) {
		goto k
	}
	R = Fn3074(m, b, c+16, c+12, 64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		l = e
		n = b
		goto c
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, j, c+16, d)
l:
	o = e
	q = b
	r = 1
f:
	Fn3067(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn3067(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn3737(m, c+16, 64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = c + 80
	return r
c:
	o = l
	q = n
	r = 0
	goto f
b:
	l = 0
	n = k
	goto c
a:
	return 0
d:
	k = 0
	goto b
e:
	l = x
	n = 0
	goto c
k:
	w = 0
	T = Fn3074(m, b, j, w, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		o = e
		q = b
		r = w
		goto f
	}
	Fn3067(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = e
	j = j + f
	d = d - f
	goto h
}
func Fn8894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, q, r, d, e, T, U, s, t, f, w, V, x, y i
	var z, A, C, g, h, W, D, E, F, G, X, Y, Z, aa, H, j i
	var K, L, N, O, k, l, ab, P, Q, R, S, ac, ad i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+8) <= u(o) {
		s = n
		t = c
		goto c
	}
	q = o << 1
	r = c + 1000
	if u(r) < u(q) {
		goto d
	}
	d = r
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, n, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l1))+4))
	s = e
	t = U
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 8))) = 8390317583687315310
	f = *I(p.Add(a, v(u(l1))+4))
	w = f + 8
	*I(p.Add(a, v(u(l1))+4)) = w
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = V + 1
	x = *I(p.Add(a, u(l1)))
	y = f + 9
	z = *I(p.Add(a, v(u(l1))+8))
	if u(y) <= u(z) {
		E = x
		F = w
		G = y
		goto f
	}
	A = z << 1
	C = f + 1001
	if u(C) < u(A) {
		goto g
	}
	g = C
h:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, x, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+4))
	E = h
	F = D
	G = D + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = G
	X = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn8730(m, Y, l1, 19, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aa + -1
	H = *I(p.Add(a, u(l1)))
	j = *I(p.Add(a, v(u(l1))+4))
	K = j + 1
	L = *I(p.Add(a, v(u(l1))+8))
	if u(K) <= u(L) {
		Q = H
		R = j
		S = K
		goto i
	}
	N = L << 1
	O = j + 993
	if u(O) < u(N) {
		goto j
	}
	k = O
k:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, H, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+4))
	Q = l
	R = P
	S = P + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = S
	ac = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 0, 1))) = b(ac)
	return
b:
	Fn9185(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = q
	goto e
a:
	return
g:
	g = A
	goto h
j:
	k = N
	goto k
}
func Fn11021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, g, q, r, s, h, t, k, w, x, y, l, z, A, C i
	var D, E, F, d, G, H, K, L, n, N, O, P, e, Q, R, f i
	var S, T, U i
	var V, W j
	o = m.G0
	c = o - 48
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 0
	q = Fn11016(m, l0, c+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = h
	*B(p.Add(a, v(u(l1))+12)) = b(h)
	*J(p.Add(a, u(l1))) = 1
	e = l1
e:
	Q = i(*B(p.Add(a, v(u(c))+40)))
	if Q != 1 {
		goto b
	}
	R = i(*B(p.Add(a, v(u(c))+20)))
	if R&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	m.T0[T].(func(*base.Module, i))(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
b:
	m.G0 = c + 48
	return e
g:
	L = *I(p.Add(a, v(u(c))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if n == 0 {
		e = k
		goto e
	}
	N = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	e = k
	goto e
a:
	D = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if E != 1 {
		goto d
	}
	F = i(*B(p.Add(a, v(u(c))+20)))
	if F&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+16))
	if d == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
c:
	return 0
f:
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, u(c))) = t
	k = Fn28921(m, c+16, c, l1, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto g
	}
	x = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if l == 0 {
		goto i
	}
	z = *I(p.Add(a, u(c)))
	m.T0[l].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
j:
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
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12285(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, f, l, n, o, q, r, s, t, w, x, y, g, z, A, C i
	var D, E, F, b, c, G, H, J, K, h, L, N, O, j, d, P i
	var Q, R, S, T, U, V, e i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if k != 0 {
		goto c
	}
	f = 1
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = Fn12267(m, l0, n, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = f
		goto b
	}
c:
	r = *I(p.Add(a, v(u(l0))+160))
	switch r {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = 0
	case 4:
		goto g
	}
b:
	return e
a:
	return 0
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if j != 0 {
		goto h
	}
	d = 0
	P = Fn12278(m, l0, d, d, 4, 15060140, 2, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if b != 0 {
		goto i
	}
	c = 0
	G = Fn12278(m, l0, c, c, c, 15060140, 2, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
f:
	g = 2
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1752, 4)))
	D = i(*B(p.Add(a, v(u(l0))+107)))
	E = Fn12278(m, l0, l0+248, 8, g, C, g, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
e:
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1752, 4)))
	x = Fn12278(m, l0, l0+248, 8, 1, w, 2, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	N = Fn12278(m, l0, J, K, h, L, 2, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
h:
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 1752, 4)))
	U = Fn12278(m, l0, j, 56, 4, T, 2, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
	goto b
}
func Fn13063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, t, c, h, w, x, g, y, z, A, C, D, E, e, F, G i
	var H, k, l, K, n, L, N, O, o, P, Q, R, S, T, q, U i
	var f, V, W, X, r, Y i
	var s, Z j
	_ = D
	d = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(d)
	*I(p.Add(a, v(u(c))+36)) = d
	h = 15060140
	*I(p.Add(a, v(u(c))+32)) = h
	s = 0
	*J(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = h
	*J(p.Add(a, v(u(c))+4)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	g = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	D = Fn28755(m, c+4, z, A, C, l2, c+44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	if l3 == e {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if F != 0 {
		f = e
		goto b
	}
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, v(u(c))+4))
	k = *I(p.Add(a, v(u(c))+8))
	l = Fn52155(m, G, H, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		f = e
		goto b
	}
	n = Fn9798(m, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		f = e
		goto b
	}
	N = *I(p.Add(a, v(u(c))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	o = Fn11994(m, n, l, k, N, O, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = 0
	f = o
b:
	V = i(*B(p.Add(a, v(u(c))+20)))
	if V != 1 {
		goto d
	}
	W = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, W)
	a = m.M
d:
	X = i(*B(p.Add(a, v(u(c))+40)))
	if X != 1 {
		goto e
	}
	r = 0
	*I(p.Add(a, v(u(c))+36)) = r
	*B(p.Add(a, v(u(c))+40)) = b(r)
	Y = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, Y)
	a = m.M
e:
	m.G0 = c + 48
	return f
a:
	Q = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if R != 1 {
		goto f
	}
	S = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, S)
	a = m.M
f:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if T != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(c))+36)) = q
	*B(p.Add(a, v(u(c))+40)) = b(q)
	U = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, U)
	a = m.M
g:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	return 0
}
func Fn13175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, d, z, A, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R i
	_, _, _, _, _, _, _, _ = f, j, o, r, A, D, F, Q
	e = m.G0
	b = e - 528
	m.G0 = b
	if l3&512 == 0 {
		goto f
	}
	f = Fn28764(m, l2, 1016608, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
g:
	m.G0 = b + 528
	return
f:
	if l3&4 != 0 {
		goto h
	}
	if l3&2 != 0 {
		goto i
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
	if h != 1 {
		goto j
	}
h:
	j = Fn9813(m, l2, 95)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	n = Fn9478(m, c)
	a = m.M
	o = Fn28764(m, l2, c, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9813(m, l2, 39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l3&1 == 0 {
		goto k
	}
	t = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, v(u(l0))+28))
	x = Fn25226(m, b+12, 512, t, w, 15060140)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = x
	d = b + 12
	z = Fn9478(m, d)
	a = m.M
	A = Fn28764(m, l2, d, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	Q = Fn9813(m, l2, 39)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto g
	}
a:
	return
c:
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13176(m, l0+24, l2, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	L = *I(p.Add(a, v(u(l0))+44))
	Fn13176(m, l0+24, l2, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	Fn28778(m, l0+24, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	if l3&64 != 0 {
		goto l
	}
	goto d
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn13176(m, l0+24, l2, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	if l3&64 == 0 {
		goto d
	}
	goto e
i:
	F = Fn9813(m, l2, 39)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3&1 != 0 {
		goto c
	}
	if l3&64 != 0 {
		goto e
	}
	goto d
j:
	D = Fn9813(m, l2, 39)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l3&1 == 0 {
		goto m
	}
	goto c
	goto c
}
func Fn13361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, C, D, E, F, n, G, H, J, K, o, L, N, c, O i
	var P, d, e, Q, q, f, R, r, g, h, S, s, j, T, t, w i
	var x, y, z, U, A i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if k == 0 {
		n = l0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 280, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = E
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if n == G {
		goto c
	}
	return l0
a:
	return 0
c:
	H = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	o = Fn9693(m, 212, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o == 0 {
		return 0
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn13131(m, o, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+72))
	if P == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, v(u(l0))+68))
	if e == d {
		q = d
		goto e
	}
	Q = Fn9478(m, e)
	a = m.M
	q = Q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = q
	f = *I(p.Add(a, v(u(l0))+68))
	if f == 0 {
		r = d
		goto f
	}
	R = Fn9478(m, f)
	a = m.M
	r = R
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = f
	w = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = w
	x = *I(p.Add(a, v(u(l1))+4))
	y = *I(p.Add(a, u(l1)))
	if x == y {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if z != 0 {
		A = z
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = y
	*I(p.Add(a, v(u(l1))+16)) = c
	*I(p.Add(a, v(u(c))+128)) = x + 256
	U = i(*B(p.Add(a, v(u(l0))+109)))
	*B(p.Add(a, v(u(c))+109)) = b(U)
h:
	A = c
i:
	return A
d:
	g = 0
	h = *I(p.Add(a, v(u(l0))+56))
	if h == g {
		s = g
		goto j
	}
	S = Fn9478(m, h)
	a = m.M
	s = S
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = s
	j = *I(p.Add(a, v(u(l0))+56))
	if j == 0 {
		t = g
		goto k
	}
	T = Fn9478(m, j)
	a = m.M
	t = T
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = j
	w = t
	goto g
}
func Fn13379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, o, y, z, e, f, q, r, s, g, A, C, D, h, k i
	var c, l, E, F, G, H, K, L, N, O, P, t, w, Q, R, S i
	var T, U, V, n i
	var W, X, Y j
	x = m.G0
	d = 1
	o = Fn23119(m, l1, d, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o == 0 {
		n = d
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if z != 0 {
		goto d
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if q == 3 {
		h = e
		k = e
		c = e
		l = e
		goto c
	}
	r = *I(p.Add(a, v(u(l1))+12))
	s = *I(p.Add(a, v(u(f))+8))
	if r != s {
		goto e
	}
	g = 0
	h = g
	k = g
	c = g
	l = g
c:
	E = Fn13380(m, l0, l1, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	Y = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Y
	P = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = P
	*I(p.Add(a, v(u(l1))+8)) = l
	*I(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, v(u(l1))+12)) = k
g:
	if E != 0 {
		n = d
		goto b
	}
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1691, 1))))
	R = 1
	*B(p.Add(a, v(u(w))+1691)) = b(R)
	S = Fn13080(m, o, t, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+156))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1691, 1))) = b(Q)
	n = i(u(S) >> 31)
b:
	return n
a:
	return 0
d:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		n = d
		goto b
	}
	goto h
e:
	*I(p.Add(a, v(u(l1))+12)) = s
	A = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(l1))+8)) = C
	D = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = q
	h = D
	k = r
	c = f
	l = A
	goto c
f:
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	if c == 0 {
		goto i
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = X
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = H
	*I(p.Add(a, v(u(l1))+8)) = l
	*I(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, v(u(l1))+12)) = k
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn14791(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, d, e, k, D, E, F, f, G, l, H, K, L, N, O i
	var n, o, P, Q, R, S, T, g, U, V, W, q, h, X, Y, r i
	var s, Z, aa, t, w, ab, x, y, ac, ad, z, ae, af, A i
	var ag j
	C = m.G0
	c = C - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	e = *I(p.Add(a, v(u(l0))+4))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1697, 1))))
	D = 1
	*B(p.Add(a, v(u(e))+1697)) = b(D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(E) <= u(d) {
		r = d
		s = e
		goto b
	}
c:
	F = *I(p.Add(a, v(u(l0))+8))
	f = Fn14787(m, F, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 56, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 248, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, l, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 280, 4)))
	if o == 0 {
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, v(u(n))+36))
	base.MemoryCopy(m, P, Q, o)
e:
	R = *I(p.Add(a, v(u(l0))+16))
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 280, 4)))
	g = R + T
	*I(p.Add(a, v(u(l0))+16)) = g
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 29, 1))))
	if U != 1 {
		h = g
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	W = *I(p.Add(a, v(u(l0))+16))
	q = W + 4
	*I(p.Add(a, v(u(l0))+16)) = q
	h = q
f:
	X = *I(p.Add(a, v(u(l0))+24))
	if u(h) < u(X) {
		goto c
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	r = h
	s = Y
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1697, 1))) = b(k)
	t = r
	w = 0
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(w)
	ab = m.G1
	x = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+388)), 0, 4))) = x
	y = *I(p.Add(a, v(u(l0))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 280, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 29, 1))))
	z = ac + ad<<2&4
	ae = base.I32_div_u_s(t-y, z)
	Fn9451(m, y, ae, z, 8484)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *J(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, v(u(l0))+16)) = ag
	A = 0
h:
	m.G0 = c + 16
	return A
d:
	Z = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1697, 1))) = b(k)
	if f != 137 {
		A = f
		goto h
	}
	aa = *I(p.Add(a, v(u(l0))+16))
	t = aa
	w = 1
	goto g
a:
	return 0
}
func Fn15011(m *base.Module, l0 int32) {
	var G u
	a := m.M
	var l, s, t, w, g, K, x, e, n, f, o, L, y, d, N, O i
	var c, P, Q, R, S, T, U, W, q, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, z, ah, ai, aj, ak, A, C, al, am, an i
	var D, r, E, k, F j
	_, _, _, _, _, _ = P, S, ab, af, ai, aj
	l = 0
c:
	s = l << 3
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+88+s)), 0, 4)))
	w = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+84+s)), 0, 4)))
	if g == w {
		x = w
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = K
d:
	if g == t {
		goto e
	}
	n = g
	o = x
	e = n
	f = o
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if L != 1 {
		goto g
	}
	y = 0
	*B(p.Add(a, v(u(e))+32)) = b(y)
	d = *I(p.Add(a, v(u(e))+28))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	O = *I(p.Add(a, v(u(e))+20))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(N+O<<3)), 112, 8)))
	c = d + 396
	P = Fn9546(m, c)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if Q == y {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = R + 1
i:
	S = Fn9522(m, d+420, c)
	a = m.M
	T = *I(p.Add(a, v(u(c))+72))
	if T != 0 {
		goto i
	}
	U = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = U + -1
h:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(W)
	q = *I(p.Add(a, v(u(d))+488))
	*I(p.Add(a, v(u(e))+16)) = q
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(e))+12)) = X
	*I(p.Add(a, v(u(d))+488)) = e + 12
	*I(p.Add(a, u(q))) = e
	Y = i(*H(p.Add(a, v(u(d))+496)))
	Z = *I(p.Add(a, v(u(e))+20))
	aa = i(j(Y) | j(i(1)<<(uint(Z)%32)))
	*H(p.Add(a, v(u(d))+496)) = h(aa)
	ab = 528
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(528), 8)))))
	E = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, d, i(528), 8))), base.Ui64(r), base.Ui64(r-D|1152921504606846976)))
	if r == E {
		goto j
	}
	k = E
k:
	G++
	if G&16383 == 0 {
		base.SpinRelax()
	}
	F = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, d, i(528), 8))), base.Ui64(k), base.Ui64(k-D|1152921504606846976)))
	if F != k {
		k = F
		goto k
	}
j:
	ac = i(*B(p.Add(a, v(u(c))+80)))
	if ac != 1 {
		goto l
	}
	ad = 0
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	ae = *I(p.Add(a, v(u(c))+76))
	if ae != 0 {
		goto b
	}
a:
	aj = Fn9550(m, c)
	a = m.M
g:
	if f != 0 {
		goto m
	}
	A = 0
n:
	if base.B2i32(f == t) == 0 {
		n = f
		o = A
		e = n
		f = o
		goto f
	}
e:
	C = l + 1
	if C != 3 {
		l = C
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = an
	return
b:
	ai = Fn9517(m, d+420)
	a = m.M
	goto a
l:
	af = Fn9546(m, c)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+72))
	z = ag + -1
	*I(p.Add(a, v(u(c))+72)) = z
	if z != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+76))
	if ah == 0 {
		goto a
	}
	goto b
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = ak
	goto n
}
func Fn16312(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, P, w, g, e, f, h, x, Q, R, S, T, U, y, V i
	var W, X, Y, Z, aa, z, ab, ac, ad, ae, af, A, ag, j, k, l i
	var C, ah, ai, aj, n, D, E, ak, al, am, F, an, ao, ap, aq, ar i
	var G, as, at, au, av, aw, ax, H, o, q, r, J, K, L, N, O i
	var s, c i
	t = m.G0
	d = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if P != 0 {
		c = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = (w + 15) & -16
	e = t - g
	m.G0 = e
	f = e - g
	m.G0 = f
	h = f - g
	m.G0 = h
	x = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, x, Q, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+20))
	V = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, y, V, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		c = d
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+20))
	ab = *I(p.Add(a, v(u(l0))+24))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, z, h, ab)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		c = d
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+24))
	if A == 0 {
		goto d
	}
	ag = *I(p.Add(a, u(l0)))
	j = h
	k = e
	l = ag
	C = A
e:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aj = ah ^ ai
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(aj)
	n = 1
	D = C + -1
	if D != 0 {
		j = j + n
		k = k + n
		l = l + n
		C = D
		goto e
	}
d:
	E = *I(p.Add(a, v(u(l0))+20))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	m.T0[al].(func(*base.Module, i))(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+20))
	an = *I(p.Add(a, v(u(l0))+24))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, F, e, an)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		c = d
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+20))
	as = *I(p.Add(a, v(u(l0))+24))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i) i)(m, G, f, as)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		c = d
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+24))
	o = 0
	if H == o {
		s = o
		goto c
	}
	q = ax
	r = f
	J = H
f:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != L {
		goto g
	}
	N = 1
	O = J + -1
	if O != 0 {
		q = q + N
		r = r + N
		J = O
		goto f
	}
	s = o
c:
	c = base.B2i32(s != 0)
a:
	m.G0 = t
	return c
b:
	return 0
g:
	s = K - L
	goto c
}
func Fn16844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, O, P, y, e, Q, R, f, S, k, T, V, W, l, X i
	var Y, Z, z, A, d, c, n, aa, C, o, ab, ac, g, ad, q, ae i
	var af, ag, r, ah, ai, s, aj, D, E, F, t, G, ak, h, al, am i
	var an i
	var ao, H, K, L, N j
	w = m.G0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ao = j(*U(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4))))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 636, 4)))
	P = *I(p.Add(a, v(u(x))+84))
	y = base.I32_div_u_s(O, P)
	H = ao * base.I64_extend_i32_u(y)
	K = 4294967295
	if v(H) < v(K) {
		goto d
	}
	L = K
e:
	e = base.I32_wrap_i64(L)
	if u(y) < 513 {
		goto f
	}
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(S-k) < 224 {
		goto g
	}
	*I(p.Add(a, v(u(f))+4)) = k + 224
	l = k
h:
	if l == 0 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l0))+105)))
	Y = *I(p.Add(a, v(u(l0))+56))
	Z = *I(p.Add(a, v(u(l0))+44))
	z = 0
	if X != 0 {
		goto i
	}
	A = z
j:
	d = 0
	c = Fn10646(m, l, z, e, A, d, d, Y, Z)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	n = 15060140
	*I(p.Add(a, v(u(c))+212)) = n
	N = 0
	*J(p.Add(a, v(u(c))+204)) = N
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = n
	*J(p.Add(a, v(u(c))+180)) = N
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = n
	*I(p.Add(a, v(u(c))+164)) = d
	*J(p.Add(a, v(u(c))+156)) = 4
	*I(p.Add(a, u(c))) = 9774432
	aa = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = aa | 16
	if 256 <= u(e) {
		goto k
	}
	o = 1
c:
	*I(p.Add(a, v(u(c))+156)) = o
	h = c
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 336, 4)))
	m.T0[am].(func(*base.Module, i, i))(m, h, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return h
d:
	L = H
	goto e
b:
	return 0
f:
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, v(u(g))+4))
	if u(ad-q) < 160 {
		goto m
	}
	*I(p.Add(a, v(u(g))+4)) = q + 160
	r = q
n:
	if r == 0 {
		goto b
	}
	ah = i(*B(p.Add(a, v(u(l0))+105)))
	ai = *I(p.Add(a, v(u(l0))+56))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, v(u(l0))+44))
	D = 0
	if ah != 0 {
		goto o
	}
	E = D
p:
	F = 0
	t = Fn10646(m, r, D, e, E, F, F, ai, aj)
	a = m.M
	if u(e) < 256 {
		goto q
	}
	G = 2
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4))) = G
	*I(p.Add(a, u(t))) = 9770204
	if s == 0 {
		goto s
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 404, 4)))
	*I(p.Add(a, v(u(s))+404)) = ak + 1
s:
	h = t
	goto l
g:
	T = Fn52150(m, f, 224)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		l = T
		goto h
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	A = 14770904
	goto j
k:
	if !(65536 <= u(e)) {
		o = 2
		goto c
	}
	if u(e) < 16777216 {
		goto t
	}
	C = 4
u:
	o = C
	goto c
t:
	C = 3
	goto u
m:
	ae = Fn52150(m, g, 160)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		r = ae
		goto n
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = 14770904
	goto p
q:
	G = 1
	goto r
}
func Fn16946(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, c, q, e, r, s, t, w, x, y, z, A, C, D, E, F i
	var f, G, H, J, K, L, N, g, O, P, Q, h, R, S, T, U i
	var V, k, W, X, Y i
	var l, n, Z, d j
	o = m.G0
	c = o - 16
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if q != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 369, 1))))
	if r != 0 {
		goto e
	}
	s = i(*B(p.Add(a, v(u(e))+272)))
	if s != 1 {
		goto d
	}
	t = i(*B(p.Add(a, v(u(e))+57)))
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 776, 4)))
	m.T0[x].(func(*base.Module, i))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 780, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
f:
	d = 0
b:
	m.G0 = c + 16
	return d
g:
	V = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if k == 0 {
		d = n
		goto b
	}
	W = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	d = n
	goto b
e:
	U = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	goto f
c:
	l = 0
	F = i(*B(p.Add(a, v(u(l0))+106)))
	if F != 0 {
		d = l
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if G != 1 {
		goto i
	}
	H = *I(p.Add(a, u(f)))
	if H == 0 {
		d = l
		goto b
	}
i:
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 664, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = L
	g = 0
	n = Fn28919(m, f, c, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	goto g
a:
	return 0
j:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if h == 0 {
		goto k
	}
	R = *I(p.Add(a, u(c)))
	m.T0[h].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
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
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, e, d, q, r, s, t, w, x, f, y, z, A, g i
	var C, D, E, F, h, G, H, J, K, k, L, N, O, P, l, Q i
	var R, S, c i
	var T j
	n = m.G0
	b = n - 32
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if o != 0 {
		c = 1
		goto b
	}
	e = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if q != e {
		goto c
	}
	r = *I(p.Add(a, u(d)))
	if r == 0 {
		c = e
		goto b
	}
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 664, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 9780968
	*I(p.Add(a, v(u(b))+24)) = 5071
	*I(p.Add(a, v(u(b))+16)) = w
	*I(p.Add(a, v(u(b))+12)) = 9781020
	*I(p.Add(a, v(u(b))+8)) = 5072
	f = Fn28923(m, d, b+16, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(b))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if k == 0 {
		goto e
	}
	L = *I(p.Add(a, u(b)))
	m.T0[k].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
e:
	P = *I(p.Add(a, v(u(b))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if l == 0 {
		c = f
		goto b
	}
	Q = *I(p.Add(a, v(u(b))+16))
	m.T0[l].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	c = f
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	z = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if g == 0 {
		goto h
	}
	C = *I(p.Add(a, u(b)))
	m.T0[g].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if h == 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(b))+16))
	m.T0[h].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
i:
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
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
func Fn17398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, c, l, n, d, o, q, r, e, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, g, K, L, N, O, P, h, Q i
	var R, T, U j
	_, _ = w, z
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	Fn17397(m, l, l0, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = Fn9646(m, c, 388902)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+16))
	r = *I(p.Add(a, v(u(c))+12))
	e = Fn52206(m, 20, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	w = Fn9782(m, e+8, r, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	z = Fn28845(m, l1, d, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto f
	}
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
f:
	P = i(*B(p.Add(a, v(u(c))+28)))
	if P != 1 {
		goto g
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	Q = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Q)
	a = m.M
g:
	m.G0 = c + 32
	return
a:
	G = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if H != 1 {
		goto h
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
h:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	return
c:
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
b:
	C = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto i
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
e:
	y = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto b
}
func Fn17560(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, g, b, z, h, A, B, C, D, k, l, c, E, F, G, H i
	var n, K, d, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, e, aa, ab, o, f, q, r, ac, ad i
	var ae, s, t, af, ag, w, x, ah j
	_, _, _, _, _, _, _, _ = B, F, L, O, R, T, V, ac
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn9058(m, y)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if g == 0 {
		goto b
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	if ae == 0 {
		k = g
		goto c
	}
	b = 0
	s = 0
d:
	z = *I(p.Add(a, v(u(l0))+216))
	h = z + b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+40)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	B = Fn17561(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	t = s + 1
	af = *J(p.Add(a, v(u(l0))+240))
	if v(t) < v(af) {
		b = b + 48
		s = t
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+216))
	k = D
c:
	Fn9058(m, k)
	a = m.M
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if l == 0 {
		goto e
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	if ag == 0 {
		n = l
		goto f
	}
	c = 0
	w = 0
g:
	E = *I(p.Add(a, v(u(l0))+224))
	F = Fn17565(m, E+c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	x = w + 1
	ah = *J(p.Add(a, v(u(l0))+232))
	if v(x) < v(ah) {
		c = c + 8
		w = x
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+224))
	n = H
f:
	Fn9058(m, n)
	a = m.M
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	Fn9058(m, K)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if d == 0 {
		goto h
	}
	L = Fn17566(m, d+28)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn8423(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+308))
	Fn9058(m, Q)
	a = m.M
h:
	R = Fn17561(m, l0+376)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn17561(m, l0+352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn17561(m, l0+328)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+168))
	Fn9058(m, X)
	a = m.M
	Y = *I(p.Add(a, v(u(l0))+144))
	Fn9058(m, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(l0))+120))
	Fn9058(m, Z)
	a = m.M
	e = l0 + 76
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aa == 0 {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9058(m, ab)
	a = m.M
i:
	o = *I(p.Add(a, v(u(e))+4))
	if o == 0 {
		goto j
	}
	Fn9018(m, o, 1)
	a = m.M
j:
	f = l0 + 32
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if q == 0 {
		goto k
	}
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = 0
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if r == 0 {
		goto l
	}
	Fn9018(m, r, 1)
	a = m.M
l:
	ac = Fn17561(m, l0+8)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return l0
	}
a:
	return 0
}
func Fn18269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, y, z, A, c, C, e, D, j, E, F, G, H, J, k i
	var l, n, o, K, L, N, O, q, P, Q, R, S, T, U, r, V i
	var s, t, W, X, d, Y, Z, aa, w, x, f, ab, ac, ad, ae i
	g = 1
	h = Fn12006(m, l0, l1, 0, g, g, 15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	*I(p.Add(a, v(u(l0))+180)) = z & 128
	A = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = C
	e = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	D = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if D&4096 != 0 {
		goto f
	}
	j = 3
g:
	*I(p.Add(a, v(u(l0))+52)) = j
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 1 {
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))))
	if 19 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&949376 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = k
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if n == 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
c:
	Y = 31
	*B(p.Add(a, v(u(l0))+104)) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+44))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 88, 4)))
	w = 8
	if u(w) < u(d) {
		goto i
	}
	x = w
j:
	f = aa * x
	*I(p.Add(a, v(u(l0))+80)) = f
	if 65535 < u(f) {
		goto k
	}
	ab = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ab)
d:
	ae = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ae)
e:
	return h
a:
	return 0
f:
	j = 1
	goto g
h:
	q = *I(p.Add(a, v(u(l0))+184))
	if q != 0 {
		d = q
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	R = *I(p.Add(a, v(u(e))+88))
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = *I(p.Add(a, v(u(l0))+44))
	r = Fn18181(m, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if u(s) < u(r) {
		goto l
	}
	t = s
m:
	W = m.T0[Q].(func(*base.Module, i, i) i)(m, e, R*t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto c
l:
	t = r
	goto m
i:
	x = d
	goto j
k:
	if !(16777215 < u(f)) {
		ac = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ac)
		goto d
	}
	ad = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ad)
	goto d
}
func Fn19043(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var ao, b, E, F, ap, aq, c, ar, as, at, au, av, aw, ax, ay, G i
	var az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, H, aJ, aK, f, aL i
	var aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, k, g, L, aV, q, aW i
	var aX, aY, aZ, a0, a1, N, a2, a3, a4, a5, a6, a7, r, s, a8, O i
	var a9, P, ba, bb, bc, bd, be, l, h, bf, t, bg, bh, bi, bj, bk i
	var bl, Q, bm, bn, bo, bp, bq, br, w, x, bs, R, bt, S, bu, bv i
	var bw, bx, by i
	var n, bz, bA, T, V, W, y, bB, bC, X, Y, Z, o, bD, bE, aa j
	var ab, ac, z, ad, A, bF, bG, ae, af, ag, ah, bH, bI, ai, C, bJ j
	var bK, aj, ak, al, am, bL, bM j
	var an, D d
	ao = m.G0
	b = ao - 160
	m.G0 = b
	base.MemoryCopy(m, b+120, l0, i(40))
	E = 40
	base.MemoryCopy(m, b+80, l0+E, E)
	F = 40
	base.MemoryCopy(m, b+F, l1, F)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if ap == 0 {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aq != 0 {
		goto h
	}
g:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 8))) = n
	*J(p.Add(a, v(u(b))+132)) = n
	*J(p.Add(a, v(u(b))+92)) = n
	*J(p.Add(a, v(u(b))+52)) = n
	*J(p.Add(a, v(u(b))+100)) = n
	*J(p.Add(a, v(u(b))+60)) = n
h:
	c = b + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	switch ar {
	case 0:
		goto i
	case 1, 3:
		goto j
	case 2:
		goto k
	default:
		W = 0
	}
l:
	y = W
a:
	e = b + 120
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch aB {
	case 0:
		goto m
	case 1, 3:
		goto n
	case 2:
		goto o
	default:
		Z = 0
	}
p:
	o = Z
b:
	if o <= y {
		goto q
	}
	D = d(0)
c:
	m.G0 = b + 160
	return D
q:
	f = b + 80
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	switch aL {
	case 0:
		goto r
	case 1, 3:
		goto s
	case 2:
		goto t
	default:
		ac = 0
	}
u:
	z = ac
d:
	if z != o {
		goto v
	}
	D = d(1)
	goto c
k:
	av = *I(p.Add(a, v(u(c))+20))
	aw = *I(p.Add(a, v(u(c))+16))
	ax = *I(p.Add(a, v(u(c))+8))
	ay = *I(p.Add(a, v(u(c))+4))
	if ay != 0 {
		goto w
	}
	G = ax * 24
x:
	az = *I(p.Add(a, v(u(c))+12))
	bA = j(*U(p.Add(a, v(u(c))+24)))
	T = base.I64_extend_i32_s(av|aw<<6|(G+az)<<12)<<24 + bA
	aA = i(*B(p.Add(a, v(u(c))+28)))
	if aA != 0 {
		goto y
	}
	V = T
z:
	W = V
	goto l
j:
	bz = Fn65699(m, c)
	a = m.M
	y = bz
	goto a
i:
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, v(u(c))+4))
	au = *I(p.Add(a, v(u(c))+8))
	y = base.I64_extend_i32_u((as*13+at)<<5|au) << 41
	goto a
w:
	G = 0
	goto x
y:
	V = 0 - T
	goto z
o:
	aF = *I(p.Add(a, v(u(e))+20))
	aG = *I(p.Add(a, v(u(e))+16))
	aH = *I(p.Add(a, v(u(e))+8))
	aI = *I(p.Add(a, v(u(e))+4))
	if aI != 0 {
		goto A
	}
	H = aH * 24
B:
	aJ = *I(p.Add(a, v(u(e))+12))
	bC = j(*U(p.Add(a, v(u(e))+24)))
	X = base.I64_extend_i32_s(aF|aG<<6|(H+aJ)<<12)<<24 + bC
	aK = i(*B(p.Add(a, v(u(e))+28)))
	if aK != 0 {
		goto C
	}
	Y = X
D:
	Z = Y
	goto p
n:
	bB = Fn65699(m, e)
	a = m.M
	o = bB
	goto b
m:
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, v(u(e))+4))
	aE = *I(p.Add(a, v(u(e))+8))
	o = base.I64_extend_i32_u((aC*13+aD)<<5|aE) << 41
	goto b
A:
	H = 0
	goto B
C:
	Y = 0 - X
	goto D
v:
	k = b + 120
	g = b + 80
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 1))))
	aV = i(*B(p.Add(a, v(u(b))+108)))
	if L == aV {
		goto E
	}
	q = -1
F:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	if aW != 2 {
		goto G
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aY = *I(p.Add(a, v(u(k))+8))
	r = aX
	s = aY
e:
	a8 = *I(p.Add(a, v(u(k))+16))
	O = 60
	a9 = *I(p.Add(a, v(u(k))+12))
	P = 3600
	ba = *I(p.Add(a, v(u(k))+20))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	bc = *I(p.Add(a, v(u(g))+12))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	ad = base.I64_extend_i32_s(q)
	A = 1000000
	bF = j(*U(p.Add(a, v(u(k))+24)))
	bG = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))))
	ae = (base.I64_extend_i32_s(s-r*q)*86400+base.I64_extend_i32_u(a8*O+a9*P+ba)-base.I64_extend_i32_u(bb*O+bc*P+bd)*ad)*A + (bF - bG*ad)
	af = ae >> 63
	ag = ae ^ af - af
	ah = base.I64_div_u_s(ag, A)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ah
	bH = ag - ah*A
	*U(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = u(bH)
	bI = *J(p.Add(a, v(u(b))+32))
	be = *I(p.Add(a, v(u(b))+28))
	l = b + 120
	h = b + 40
	bf = i(*B(p.Add(a, v(u(b))+68)))
	if L == bf {
		goto H
	}
	t = -1
I:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if bg != 2 {
		goto J
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	bi = *I(p.Add(a, v(u(l))+8))
	w = bh
	x = bi
f:
	bs = *I(p.Add(a, v(u(l))+16))
	R = 60
	bt = *I(p.Add(a, v(u(l))+12))
	S = 3600
	bu = *I(p.Add(a, v(u(l))+20))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bw = *I(p.Add(a, v(u(h))+12))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ai = base.I64_extend_i32_s(t)
	C = 1000000
	bJ = j(*U(p.Add(a, v(u(l))+24)))
	bK = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))))
	aj = (base.I64_extend_i32_s(x-w*t)*86400+base.I64_extend_i32_u(bs*R+bt*S+bu)-base.I64_extend_i32_u(bv*R+bw*S+bx)*ai)*C + (bJ - bK*ai)
	ak = aj >> 63
	al = aj ^ ak - ak
	am = base.I64_div_u_s(al, C)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = am
	bL = al - am*C
	*U(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = u(bL)
	by = *I(p.Add(a, v(u(b))+12))
	an = d(1e+06)
	bM = *J(p.Add(a, v(u(b))+16))
	D = base.F64_div(base.F64_add(base.F64_div(base.F64_convert_i32_s(by), an), base.F64_convert_i64_s(bM)), base.F64_add(base.F64_div(base.F64_convert_i32_s(be), an), base.F64_convert_i64_s(bI)))
	goto c
t:
	aP = *I(p.Add(a, v(u(f))+20))
	aQ = *I(p.Add(a, v(u(f))+16))
	aR = *I(p.Add(a, v(u(f))+8))
	aS = *I(p.Add(a, v(u(f))+4))
	if aS != 0 {
		goto K
	}
	K = aR * 24
L:
	aT = *I(p.Add(a, v(u(f))+12))
	bE = j(*U(p.Add(a, v(u(f))+24)))
	aa = base.I64_extend_i32_s(aP|aQ<<6|(K+aT)<<12)<<24 + bE
	aU = i(*B(p.Add(a, v(u(f))+28)))
	if aU != 0 {
		goto M
	}
	ab = aa
N:
	ac = ab
	goto u
s:
	bD = Fn65699(m, f)
	a = m.M
	z = bD
	goto d
r:
	aM = *I(p.Add(a, u(f)))
	aN = *I(p.Add(a, v(u(f))+4))
	aO = *I(p.Add(a, v(u(f))+8))
	z = base.I64_extend_i32_u((aM*13+aN)<<5|aO) << 41
	goto d
K:
	K = 0
	goto L
M:
	ab = 0 - aa
	goto N
E:
	q = 1
	goto F
G:
	aZ = *I(p.Add(a, u(k)))
	a0 = *I(p.Add(a, v(u(k))+4))
	a1 = *I(p.Add(a, v(u(k))+8))
	N = Fn65681(m, aZ, a0, a1)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if a2 == 2 {
		a3 = *I(p.Add(a, v(u(g))+8))
		r = a3
		s = N
		goto e
	}
	a4 = *I(p.Add(a, u(g)))
	a5 = *I(p.Add(a, v(u(g))+4))
	a6 = *I(p.Add(a, v(u(g))+8))
	a7 = Fn65681(m, a4, a5, a6)
	a = m.M
	r = a7
	s = N
	goto e
H:
	t = 1
	goto I
J:
	bj = *I(p.Add(a, u(l)))
	bk = *I(p.Add(a, v(u(l))+4))
	bl = *I(p.Add(a, v(u(l))+8))
	Q = Fn65681(m, bj, bk, bl)
	a = m.M
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if bm == 2 {
		bn = *I(p.Add(a, v(u(h))+8))
		w = bn
		x = Q
		goto f
	}
	bo = *I(p.Add(a, u(h)))
	bp = *I(p.Add(a, v(u(h))+4))
	bq = *I(p.Add(a, v(u(h))+8))
	br = Fn65681(m, bo, bp, bq)
	a = m.M
	w = br
	x = Q
	goto f
}
func Fn19273(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, k, d, l, D, E, F, G, K, L, N, O, P, Q, R, S i
	var e, n, o, T, U, q, f, V, r, W, X, Y, Z, s, aa, ab i
	var t, w, ac, ad, ae, af, c, ag, x, ah, y, z, g, ai, aj, ak i
	var al, A i
	var am j
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if C != 1 {
		goto g
	}
	k = 0
h:
	d = k
b:
	switch d {
	case 0:
		goto i
	default:
	}
	e = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if n != 0 {
		q = 1
		f = n
		goto j
	}
	o = -1
	T = *I(p.Add(a, v(u(e))+4))
	U = *I(p.Add(a, v(u(e))+16))
	q = i(j(o<<(uint(T)%32)) ^ j(o))
	f = U
j:
	V = i(*B(p.Add(a, v(u(l0))+17)))
	if V != 0 {
		goto k
	}
l:
	r = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	Y = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	s = Fn14724(m, W, X, f, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s != 120 {
		c = s
		goto c
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if ab != 0 {
		goto l
	}
d:
	ag = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ah != 0 {
		goto m
	}
	y = 1
	*B(p.Add(a, u(x))) = b(y)
	*B(p.Add(a, v(u(l0))+17)) = b(y)
	d = 0
	goto b
g:
	k = 1
	goto h
i:
	l = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if E != 0 {
		goto e
	}
	F = Fn19251(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, v(u(l0))+12))
	O = Fn25299(m, K, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
n:
	Q = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(S)
e:
	d = 1
	goto b
a:
	return 0
f:
	return A
o:
	ak = Fn18612(m, l0, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = ak
	goto f
m:
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 1689, 2))) = h(aj)
	return -1
p:
	if c != 0 {
		goto o
	}
	z = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == z {
		A = z
		goto f
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = am + 1
	return 0
c:
	if c == 120 {
		goto d
	}
	if c != 137 {
		goto p
	}
	goto d
k:
	t = 0
	*B(p.Add(a, v(u(l0))+17)) = b(t)
	w = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	ae = Fn14719(m, ac, ad, f, q, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
	goto c
}
func Fn20564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, J, s, t, f, K, w, L, N, c, x, y, d, O, g i
	var z, n, h, P, Q, R, S, T, o, A, V, W, X, q, e, C i
	var D, Y, E, F, l, r, Z, G, aa, ab, ac, ad, ae, af, ag, ah i
	var ai i
	var aj j
	_, _, _, _, _, _, _ = N, O, Y, ab, ad, ag, ai
	H = m.G0
	b = H - 16
	m.G0 = b
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 356
	*I(p.Add(a, v(u(b))+8)) = 509096
	s = J & 7
	t = l1 + s*28
	f = t + 6408
	*I(p.Add(a, v(u(b))+4)) = f
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[1]))), 0, 1))))
	if K&15 != 0 {
		goto c
	}
	w = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if L == w {
		goto d
	}
c:
	N = Fn9547(m, f, 0)
	a = m.M
d:
	c = l1 + s*248
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = c + 8
	d = *I(p.Add(a, v(u(c))+4))
	O = base.B2i32(d < 0)
	if d < 0 {
		goto e
	}
	g = y
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d < 0 {
		goto g
	}
	n = d
h:
	if n == 0 {
		q = g
		e = d
		C = x
		D = z
		goto i
	}
	h = g
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = *I(p.Add(a, u(l2)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, l2, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	if S != 0 {
		A = h
		goto l
	}
	o = h + 4
	if o != g+n<<2 {
		h = o
		goto j
	}
	A = o
l:
	V = *I(p.Add(a, v(u(c))+12))
	W = *I(p.Add(a, v(u(c))+8))
	X = *I(p.Add(a, v(u(c))+4))
	q = A
	e = X
	C = W
	D = V
i:
	Y = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	E = y
n:
	if e < 0 {
		goto o
	}
	F = e
p:
	if q == E+F<<2 {
		goto q
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l
	if l == 0 {
		goto a
	}
	r = l + 3128
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Z&15 != 0 {
		goto r
	}
	G = 0
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if aa == G {
		goto a
	}
r:
	ab = Fn9547(m, r, 0)
	a = m.M
a:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6536, 4)))
	if af < 2 {
		goto s
	}
	ag = Fn20563(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
s:
	ai = Fn9550(m, f)
	a = m.M
	m.G0 = b + 16
	return
e:
	g = x
	goto f
k:
	ac = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = Fn12971(m, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
b:
	return
g:
	n = z
	goto h
m:
	E = C
	goto n
o:
	F = D
	goto p
}
func Fn20853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, g, l, t, w, x, n, y, z, c, A, C, q, D, E, e i
	var F, G, h, H, o, K, L, N, d, O, P, Q, r, R, S, T i
	var f, U, V, k i
	var W, X j
	s = m.G0
	g = s - 16
	m.G0 = g
	l = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = Fn16390(m, t, 20000, g+15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		k = l
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 172, 4))) = y
	W = *J(p.Add(a, v(u(n))+136))
	X = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(n))+136)) = W | X
	z = *I(p.Add(a, v(u(l1))+8))
	c = Fn16850(m, 20, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		k = l
		goto b
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(C)
	q = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+12)) = q
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+8)) = D
	*I(p.Add(a, v(u(c))+4)) = q
	E = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, u(c))) = E
	e = *I(p.Add(a, v(u(l1))+52))
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+380)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	if u(H-o) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(h))+4)) = o + 8
	d = o
d:
	if d != 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 0
	k = l
b:
	m.G0 = g + 16
	return k
a:
	return 0
c:
	K = Fn52150(m, h, 8)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = K
		goto d
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	*I(p.Add(a, v(u(e))+152)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = d
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	r = 1
	*I(p.Add(a, v(u(e))+156)) = Q + r
	R = *I(p.Add(a, v(u(l1))+12))
	S = *I(p.Add(a, v(u(l1))+4))
	T = *I(p.Add(a, v(u(l0))+40))
	f = 0
	U = Fn26118(m, R, S, T, f, r, 5, 8, f, f, f, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = base.B2i32(U == 0)
	goto b
}
func Fn21457(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, x, c, y, f, g, j, z, A, k, l, C, D, E, F, n i
	var o, G, J, K, L, N, O, q, P, Q, R, S, T, U, V, W i
	var X, Y, r, Z, aa, ab, ac, ad, s, ae, af, ag, ah, t, ai, w i
	var aj, ak, al, am, d i
	e = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		goto e
	}
	f = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	if g != 0 {
		goto f
	}
	j = f
g:
	*B(p.Add(a, v(u(c))+9)) = b(j)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if z != 0 {
		goto d
	}
	A = i(*B(p.Add(a, v(u(l0))+88)))
	if A&1 == 0 {
		goto d
	}
	if g != 0 {
		goto h
	}
	k = 9
i:
	*B(p.Add(a, v(u(c))+9)) = b(k)
d:
	l = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l, 17, 0, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = f
		goto b
	}
e:
	n = *I(p.Add(a, v(u(l0))+20))
	o = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, n, 8, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	N = Fn21436(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 56, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
	X = *I(p.Add(a, v(u(l0))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 568, 4)))
	r = *I(p.Add(a, v(u(l0))+20))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn21437(m, l0, Y, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	s = *I(p.Add(a, v(u(l0))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, s, 8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = 1
		goto b
	}
	t = 1
	ai = i(*B(p.Add(a, v(u(l0))+28)))
	if ai != t {
		goto k
	}
	w = *I(p.Add(a, v(u(l0))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, w, 17)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		d = t
		goto b
	}
k:
	d = 0
b:
	m.G0 = c + 16
	return d
f:
	j = 5
	goto g
h:
	k = 13
	goto i
a:
	return 0
c:
	d = 1
	goto b
}
func Fn21626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, d, l, f, n, o, q, b, r, s, t, w, x, e i
	var y, g, z, A, B, c, C, D, E i
	h = m.G0
	switch l1 + -5 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
d:
	return 0
b:
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(y-g) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	c = g
f:
	if c != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 0
	return 1
c:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(l-f) < 8 {
		goto h
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	b = f
i:
	if b != 0 {
		goto j
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	return 1
h:
	n = Fn52150(m, d, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto i
	}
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
a:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	*I(p.Add(a, v(u(l0))+128)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(l0))+132)) = t + 1
	return 0
e:
	z = Fn52150(m, e, 8)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto f
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, v(u(l0))+140)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, v(u(l0))+144)) = E + 1
	goto d
}
func Fn22157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, k, l, e, n, f, t, c, w, x, y, z, A, C, D i
	var E, F, G, g, o, h, H, d, J, K, L, N, O, P, Q, R i
	var T, U, q, r i
	var V, W j
	s = m.G0
	b = s - 32
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		goto b
	}
	e = l
	n = k
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if f == 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t == 0 {
		goto c
	}
	c = Fn9646(m, b+12, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn22158(m, b+24, l1, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < D {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
c:
	G = *I(p.Add(a, u(e)))
	g = G
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if o == 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	if h == 0 {
		goto d
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if H == 0 {
		goto d
	}
	d = Fn9646(m, b+12, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn22158(m, b+24, l1, d, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < Q {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, R, T&2147483647)
	a = m.M
d:
	U = *I(p.Add(a, u(g)))
	g = U
	goto g
b:
	m.G0 = b + 32
	return 0
f:
	y = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, A, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
a:
	return 0
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r != 0 {
		e = r
		n = q
		goto e
	}
	goto b
i:
	L = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < N {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, O, P&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn22201(m *base.Module, l0 int32) {
	a := m.M
	var V, W, w, g, h, x, c, k, y, l, X, n, o, Y, Z, z i
	var A, aa, ab, C, ac, ad, ae, D, af, E, F, ag, q, d, ah, ai i
	var G, J, K, L, r, e, aj, ak, al, am, N, an, s, O, t, f i
	var ao, ap, P, Q, R, aq, ar, S, as, at, au, T, av, aw, U i
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 456, 4)))
	if W != 1 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 340, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = x + 88
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 344, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(l) <= u(y) {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = y
	o = X
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if Y&Z == 0 {
		goto g
	}
	D = 1
h:
	if D == 0 {
		goto i
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	E = i(u(af+31)>>3) & 536870908
	if E == 0 {
		goto b
	}
	base.MemoryFill(m, h, i(255), E)
b:
	an = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 176, 4)))
	if s == 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if O == 0 {
		goto a
	}
	t = s + 4
	f = O
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4)))
	if ao == 0 {
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	if ap&1 != 0 {
		goto c
	}
	P = i(*H(p.Add(a, v(u(f))+104)))
	Q = i(1) << (uint(P&7) % 32)
	R = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 340, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	S = i(u(P) >> 3)
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar+S)), 0, 1))))
	if Q&as == 0 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 344, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	T = au + S
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aw = i(j(av) | j(Q))
	*B(p.Add(a, u(T))) = b(aw)
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if U != 0 {
		t = t + 4
		f = U
		goto j
	}
a:
	return
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if u(F) < u(h) {
		goto k
	}
	ag = *I(p.Add(a, u(c)))
	q = ag
	d = h
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(d))) = ah | ai
	G = 4
	J = d + G
	if u(J) <= u(F) {
		q = q + G
		d = J
		goto l
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 84, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		goto b
	}
	r = K + 4
	e = L
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if aj == 0 {
		goto e
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 1))))
	if ak&1 != 0 {
		goto e
	}
	al = *I(p.Add(a, v(u(l0))+8))
	Fn28160(m, al, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if N != 0 {
		r = r + 4
		e = N
		goto m
	}
	goto b
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ab = *I(p.Add(a, v(u(c))+8))
	C = -1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, v(u(k))+8))
	D = base.B2i32(aa&(ab^C)&ad&(ae^C) != 0)
	goto h
g:
	z = 4
	A = n + z
	if u(A) < u(l) {
		n = A
		o = o + z
		goto f
	}
	goto d
n:
	return
}
func Fn22210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, aH, j, bI, c, k, bJ, y, bK, z, A, bL, aI, o, aJ, bM i
	var bN, C, bO, aK, D, E, aL, F, aM, G, aN, aO, aP, q, H, aQ i
	var J, K, aR, L, aS, N, aT, aU, bP, bQ, O, P, aV, Q, aW, R i
	var aX, aY, S, T, aZ, U, a0, V, a1, a2, h, W, a3, bR, r, a4 i
	var X, a5, Y, Z, a6, aa, ab, a7, ac, a8, ad, a9, ba, bb, bc, bd i
	var bS, bT, be, ae, af, bf, ag, bg, ah, bh, bi, ai, aj, bU, e, bj i
	var bV, bk, bW, bl, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ak, ce, cf, cg, ch, ci, cj, f, bm, s, ck i
	var l, cl, d, n, cm, al, cn, am, an, co, bn, t, bo, cp, cq, ao i
	var cr, bp, ap, aq, bq, ar, br, as, bs, bt, bu, w, at, bv, au, av i
	var bw, aw, bx, ax, by, bz, cs, ct, ay, az, bA, aA, bB, aB, bC, bD i
	var aC, aD, bE, aE, bF, aF, bG, bH, g, cu, x i
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aH == 0 {
		goto o
	}
	j = aG + 132
	bI = m.G0
	c = bI - 16
	k = aH + 0
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if u(bJ) <= u(k) {
		h = -1
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	bK = *I(p.Add(a, u(j)))
	z = i(u(k) >> 5)
	A = bK + z<<2
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bL
	aI = 3
	o = i(u(k)>>(uint(aI)%32)) & aI
	if o == 0 {
		goto h
	}
	if o == 0 {
		goto h
	}
	base.MemoryFill(m, c+8, i(0), o)
h:
	aJ = c + 8 | o
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	bN = bM & (i(255) << (uint(k&7) % 32))
	*B(p.Add(a, u(aJ))) = b(bN)
	C = *I(p.Add(a, v(u(c))+8))
	if A != y {
		goto p
	}
	bO = *I(p.Add(a, v(u(j))+8))
	aK = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C & (bO ^ aK)
	D = 0
	E = k&-32 + aK
q:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+D)), 0, 1))))
	if aL == 0 {
		goto r
	}
	F = 0
	aM = E
s:
	G = 1
	aN = aM + G
	if i(u(aL)>>(uint(F)%32))&G == 0 {
		F = F + G
		aM = aN
		goto s
	}
	h = aN
a:
	aj = h
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(bU) < u(aj) {
		goto i
	}
	e = aj
	bj = 137
u:
	*I(p.Add(a, v(u(l0))+36)) = e
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	switch bV + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		x = 122
	case 5:
		goto y
	}
g:
	return x
o:
	W = aG + 132
	a3 = 0
	bR = m.G0
	r = bR - 16
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	if u(X) <= u(a4) {
		bd = a3
		goto j
	}
	a5 = 0
	Y = a4
	Z = -1
z:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if a6 == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = a6
	aa = 0
	ab = r + 8
B:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if a7 == 0 {
		goto C
	}
	ac = 0
	a8 = Z - aa
D:
	ad = 1
	a9 = a8 + ad
	if i(u(a7)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		a8 = a9
		goto D
	}
	ai = a9
k:
	aj = ai
	goto t
d:
	h = -1
	goto a
p:
	if C != 0 {
		goto E
	}
	aP = A
	q = z<<5 | 31
F:
	H = aP + 4
	if u(y) <= u(H) {
		goto G
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aQ == 0 {
		aP = H
		q = q + 32
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aQ
	J = 0
	K = q
H:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+J)), 0, 1))))
	if aR == 0 {
		goto I
	}
	L = 0
	aS = K
J:
	N = 1
	aT = aS + N
	if i(u(aR)>>(uint(L)%32))&N == 0 {
		L = L + N
		aS = aT
		goto J
	}
	h = aT
	goto a
r:
	aO = D + 1
	if aO != 4 {
		D = aO
		E = E + 8
		goto q
	}
	goto d
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	S = 0
	T = z<<5 + -1
K:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+S)), 0, 1))))
	if aZ == 0 {
		goto L
	}
	U = 0
	a0 = T
M:
	V = 1
	a1 = a0 + V
	if i(u(aZ)>>(uint(U)%32))&V == 0 {
		U = U + V
		a0 = a1
		goto M
	}
	h = a1
	goto a
G:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bQ = *I(p.Add(a, v(u(j))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bP & (bQ ^ -1)
	O = 0
	P = c + 12
N:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aV == 0 {
		goto O
	}
	Q = 0
	aW = q - O
P:
	R = 1
	aX = aW + R
	if i(u(aV)>>(uint(Q)%32))&R == 0 {
		Q = Q + R
		aW = aX
		goto P
	}
	h = aX
	goto a
I:
	aU = J + 1
	if aU != 4 {
		J = aU
		K = K + 8
		goto H
	}
	goto d
O:
	aY = O + -8
	if aY != -32 {
		O = aY
		P = P + 1
		goto N
	}
	goto d
L:
	a2 = S + 1
	if a2 != 4 {
		S = a2
		T = T + 8
		goto K
	}
	goto d
l:
	ai = -1
	goto k
j:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bT = *I(p.Add(a, v(u(W))+8))
	be = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = bS & (bT ^ be)
	ae = a3
	af = bd + be
Q:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+12+ae)), 0, 1))))
	if bf == 0 {
		goto R
	}
	ag = 0
	bg = af
S:
	ah = 1
	bh = bg + ah
	if i(u(bf)>>(uint(ag)%32))&ah == 0 {
		ag = ag + ah
		bg = bh
		goto S
	}
	ai = bh
	goto k
T:
	bd = bb << 5
	goto j
A:
	bb = a5 + 1
	bc = Y + 4
	if u(bc) < u(X) {
		a5 = bb
		Y = bc
		Z = Z + 32
		goto z
	}
	goto T
C:
	ba = aa + -8
	if ba != -32 {
		aa = ba
		ab = ab + 1
		goto B
	}
	goto l
R:
	bi = ae + 1
	if bi != 4 {
		ae = bi
		af = af + 8
		goto Q
	}
	goto l
i:
	*I(p.Add(a, v(u(l0))+36)) = -1
	x = 137
	goto g
U:
	if s != 137 {
		x = s
		goto g
	}
	goto i
e:
	if f == 120 {
		goto m
	}
	if f == 137 {
		goto m
	}
	if f != 0 {
		x = f
		goto g
	}
	*I(p.Add(a, v(u(l0))+24)) = e
	return 0
x:
	ak = 0
	ce = *I(p.Add(a, v(u(l0))+4))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 260, 4)))
	cg = *I(p.Add(a, u(l0)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 108, 4)))
	ci = m.T0[ch].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, e, ak, ak, cf, ak)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	f = ci
	goto e
w:
	ca = *I(p.Add(a, u(l0)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 80, 4)))
	cc = m.T0[cb].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto f
	}
	f = cc
	goto e
v:
	b3 = *I(p.Add(a, v(u(l0))+48))
	b4 = *I(p.Add(a, v(u(l0))+56))
	b5 = *I(p.Add(a, v(u(l0))+60))
	b6 = *I(p.Add(a, u(l0)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 100, 4)))
	b8 = m.T0[b7].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, e, l1, b3, b4, b5)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto f
	}
	f = b8
	goto e
y:
	bk = 0
	bW = *I(p.Add(a, v(u(l0))+48))
	if bW != 0 {
		goto V
	}
	bl = bk
W:
	bX = *I(p.Add(a, v(u(l0))+4))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 260, 4)))
	bZ = *I(p.Add(a, u(l0)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 108, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, e, bk, bl, bY, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto f
	}
	f = b1
	goto e
V:
	bl = l0 + 48
	goto W
f:
	return 0
m:
	bm = 120
	if bj == bm {
		goto X
	}
	s = f
Y:
	ck = *I(p.Add(a, v(u(l0))+12))
	l = ck + 132
	cl = m.G0
	d = cl - 16
	n = e + 1
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if u(cm) <= u(n) {
		g = -1
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	cn = *I(p.Add(a, u(l)))
	am = i(u(n) >> 5)
	an = cn + am<<2
	co = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = co
	bn = 3
	t = i(u(n)>>(uint(bn)%32)) & bn
	if t == 0 {
		goto n
	}
	if t == 0 {
		goto n
	}
	base.MemoryFill(m, d+8, i(0), t)
n:
	bo = d + 8 | t
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	cq = cp & (i(255) << (uint(n&7) % 32))
	*B(p.Add(a, u(bo))) = b(cq)
	ao = *I(p.Add(a, v(u(d))+8))
	if an != al {
		goto Z
	}
	cr = *I(p.Add(a, v(u(l))+8))
	bp = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ao & (cr ^ bp)
	ap = 0
	aq = n&-32 + bp
aa:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+ap)), 0, 1))))
	if bq == 0 {
		goto ab
	}
	ar = 0
	br = aq
ac:
	as = 1
	bs = br + as
	if i(u(bq)>>(uint(ar)%32))&as == 0 {
		ar = ar + as
		br = bs
		goto ac
	}
	g = bs
b:
	cu = *I(p.Add(a, v(u(l0))+40))
	if u(g) <= u(cu) {
		e = g
		bj = s
		goto u
	}
	goto U
X:
	s = bm
	goto Y
c:
	g = -1
	goto b
Z:
	if ao != 0 {
		goto ad
	}
	bu = an
	w = am<<5 | 31
ae:
	at = bu + 4
	if u(al) <= u(at) {
		goto af
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bv == 0 {
		bu = at
		w = w + 32
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = bv
	au = 0
	av = w
ag:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+au)), 0, 1))))
	if bw == 0 {
		goto ah
	}
	aw = 0
	bx = av
ai:
	ax = 1
	by = bx + ax
	if i(u(bw)>>(uint(aw)%32))&ax == 0 {
		aw = aw + ax
		bx = by
		goto ai
	}
	g = by
	goto b
ab:
	bt = ap + 1
	if bt != 4 {
		ap = bt
		aq = aq + 8
		goto aa
	}
	goto c
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ao
	aC = 0
	aD = am<<5 + -1
aj:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aC)), 0, 1))))
	if bE == 0 {
		goto ak
	}
	aE = 0
	bF = aD
al:
	aF = 1
	bG = bF + aF
	if i(u(bE)>>(uint(aE)%32))&aF == 0 {
		aE = aE + aF
		bF = bG
		goto al
	}
	g = bG
	goto b
af:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ct = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = cs & (ct ^ -1)
	ay = 0
	az = d + 12
am:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bA == 0 {
		goto an
	}
	aA = 0
	bB = w - ay
ao:
	aB = 1
	bC = bB + aB
	if i(u(bA)>>(uint(aA)%32))&aB == 0 {
		aA = aA + aB
		bB = bC
		goto ao
	}
	g = bC
	goto b
ah:
	bz = au + 1
	if bz != 4 {
		au = bz
		av = av + 8
		goto ag
	}
	goto c
an:
	bD = ay + -8
	if bD != -32 {
		ay = bD
		az = az + 1
		goto am
	}
	goto c
ak:
	bH = aC + 1
	if bH != 4 {
		aC = bH
		aD = aD + 8
		goto aj
	}
	goto c
	goto c
}
func Fn23141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, x, n, y, h, c, z, N, O, d, j, A, o, B, P, Q i
	var C, e, q, f, r, k, D, E, R, S, s, b, F, T, U, G i
	var H, J, t, K, l, w, V, L i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = 0
	y = g
	h = x
	c = x
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if N < 7 {
		d = n
		j = c
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = z
	*I(p.Add(a, u(h))) = O
	d = n + 1
	j = c + 4
e:
	A = y + -1
	if A != 0 {
		n = d
		y = A
		h = h + 4
		c = j
		goto d
	}
	if g == d {
		goto a
	}
	o = j
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	if P == 0 {
		goto g
	}
	Fn52302(m, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
g:
	C = o + 4
	if u(C) < u(j+(g-d)<<2) {
		o = C
		goto f
	}
	*I(p.Add(a, v(u(l1))+8)) = d
a:
	e = *I(p.Add(a, v(u(l1))+4))
	if e == 0 {
		goto c
	}
	q = *I(p.Add(a, u(l1)))
	f = q
	r = 0
	k = q
	D = e
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1716, 4)))
	if u(R) < 7 {
		s = f
		b = r
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = E
	*I(p.Add(a, u(k))) = S
	s = f + 4
	b = r + 1
i:
	F = D + -1
	if F != 0 {
		f = s
		r = b
		k = k + 4
		D = F
		goto h
	}
	if e != b {
		goto j
	}
	G = q
	H = e
k:
	J = 0
	t = J
	K = H
	l = J
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 1668, 4))) = t
	*I(p.Add(a, v(u(w))+1664)) = l >> 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1672, 4)))
	L = K + -1
	if L != 0 {
		t = V + t
		K = L
		l = l + 4
		goto l
	}
c:
	return
b:
	return
j:
	Fn23138(m, l0, s, e-b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = b
	if b == 0 {
		goto c
	}
	U = *I(p.Add(a, u(l1)))
	G = U
	H = b
	goto k
}
func Fn23273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, X, c, g, Y, w, Z, k, aa, x, l, y, ab, z, A, ac i
	var ad, ae, C, af, D, ag, ah, E, ai, aj, n, F, G, ak, al, am i
	var J, an, ao, ap, K, L, aq, o, ar, q, N, d, O, as, r, P i
	var s, at, au, av, aw, ax, Q, ay, az, aA i
	var e, R, S, T, t, V, W j
	_ = ag
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	X = *I(p.Add(a, v(u(l0))+32))
	c = X
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(f) < u(g) {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if u(f) < u(Y+g) {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+12))
	if w != 0 {
		c = w
		goto b
	}
e:
	x = 14
	l = 0
	y = 1
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	z = *I(p.Add(a, v(u(l2))+4))
	A = z + x
	if u(A) <= u(ab) {
		C = z
		goto g
	}
	ac = Fn28751(m, l2, A, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(l2))+4))
	C = ae
g:
	af = *I(p.Add(a, u(l2)))
	D = af + C
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 1512228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ah
	E = 4
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 1512232, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 1))) = b(ai)
	aj = *I(p.Add(a, v(u(l2))+4))
	n = aj + E
	*I(p.Add(a, v(u(l2))+4)) = n
	if y != 0 {
		L = n
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	G = F + 1
	if G == 0 {
		goto j
	}
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, u(l)))
	base.MemoryCopy(m, ak+n, al, G)
j:
	am = *I(p.Add(a, v(u(l2))+4))
	J = am + F
	*I(p.Add(a, v(u(l2))+4)) = J
	an = *I(p.Add(a, u(l2)))
	ao = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(an+J)), 0, 1))) = b(ao)
	ap = *I(p.Add(a, v(u(l2))+4))
	K = ap + 1
	*I(p.Add(a, v(u(l2))+4)) = K
	L = K
i:
	e = j(*U(p.Add(a, v(u(l0))+104)))
	aq = *I(p.Add(a, u(l2)))
	o = aq + L
	ar = m.G0
	q = ar - 16
	m.G0 = q
	if !(-1 < e) {
	}
	N = Fn65655(m, q+15, e)
	a = m.M
	d = o + N
	if N&1 != 0 {
		goto k
	}
	r = d
	T = e
l:
	if u(r) <= u(o) {
		goto m
	}
	P = r
	t = T
n:
	s = P + -2
	V = 100
	W = base.I64_div_u_s(t, V)
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(t-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(at)
	if u(o) < u(s) {
		P = s
		t = W
		goto n
	}
m:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(au)
	m.G0 = q + 16
	av = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - av
	aw = 32
	*B(p.Add(a, u(d))) = b(aw)
	ax = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = ax + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 220, 4)))
	m.T0[az].(func(*base.Module, i, i, i, i))(m, Q, l1, l2, 64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	return
d:
	Z = *I(p.Add(a, v(u(c))+36))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(f-g)<<2)), 0, 4)))
	if k == 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	x = aa + 14
	l = k
	y = 0
	goto f
a:
	return
k:
	O = d + -1
	R = 10
	S = base.I64_div_u_s(e, R)
	as = base.I32_wrap_i64(e-S*R) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(as)
	r = O
	T = S
	goto l
}
func Fn23491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, C, n, D, h, o, E, b, F, G, q, r, H, K i
	var s, L, t, w, x, d i
	var k, l, e, y, z, A j
	c = 0
	if l3 != 0 {
		goto d
	}
	f = c
e:
	if u(l2) < u(f|9) {
		d = c
		goto a
	}
	g = l1 + f
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if C == 1 {
		goto f
	}
	n = 0
	Fn52178(m, 3055, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return 0
a:
	return d
d:
	f = 4
	goto e
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 4)))
	if u(h+-32) < 4294967265 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 17902240, 4)))
	if o == 0 {
		d = c
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	b = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	if l3 == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = G
g:
	if h != 1 {
		goto h
	}
	if l3 != 0 {
		goto i
	}
	q = 0
j:
	if u(l2+q+-5) < 16 {
		d = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g + 5
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if k&549755813376 == 8192 {
		e = k
		goto c
	}
	e = k&-4947802324481 | 8192
c:
	if l3 != 0 {
		goto k
	}
	y = 0
l:
	z = e&-35184372088833 | y
	if e&496 == 48 {
		goto m
	}
	A = z
n:
	*J(p.Add(a, v(u(b))+16)) = A
	H = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	s = m.T0[K].(func(*base.Module, i) i)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if s == -1 {
		d = c
		goto a
	}
	if l3 != 0 {
		goto o
	}
	t = 5
p:
	if s+t != l2 {
		goto q
	}
	w = b
r:
	if l3 != 0 {
		goto s
	}
	x = b
t:
	d = x
	goto a
b:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g + 5
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	r = l2 - f + -5
	if base.I32_wrap_i64(j(v(l)>>9))&1073741823 == r {
		e = l
		goto c
	}
	e = l&-4947802324481 | base.I64_extend_i32_u(r&1073741823)<<9
	goto c
i:
	q = -4
	goto j
k:
	y = 35184372088832
	goto l
m:
	A = z | 17592186044416
	goto n
o:
	t = 9
	goto p
q:
	w = 0
	goto r
s:
	x = w
	goto t
}
func Fn23767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, k, f, d, C, l, n, o, q, g, r, D, E i
	var s, t, F, G, K, w i
	var x, e j
	y = m.G0
	c = y - 208
	m.G0 = c
	z = Fn15245(m, l1, 570425344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		w = 1
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = k
	x = 0
	*J(p.Add(a, v(u(c))+64)) = x
	*J(p.Add(a, u(c))) = x
	base.MemoryFill(m, c+12, i(0), i(49))
	base.MemoryFill(m, c+80, i(0), i(60))
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 2))) = h(f)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = e
	*J(p.Add(a, v(u(c))+144)) = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = e
	*I(p.Add(a, v(u(c))+140)) = c + 136
	*J(p.Add(a, v(u(d))+116)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = 16842752
	C = 257
	*H(p.Add(a, v(u(d))+156)) = h(C)
	l = 1
	*B(p.Add(a, v(u(d))+158)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 968, 4))) = -1
	*I(p.Add(a, v(u(d))+196)) = f
	*I(p.Add(a, v(u(d))+180)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(l)
	*I(p.Add(a, v(u(d))+188)) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == f {
		goto c
	}
	g = q
	r = o
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 16842752
	D = 1
	*B(p.Add(a, v(u(g))+30)) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4))) = 0
	*J(p.Add(a, v(u(g))+80)) = 0
	E = 257
	*H(p.Add(a, v(u(g))+28)) = h(E)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 0 {
		g = t
		r = s
		goto d
	}
c:
	F = i(*B(p.Add(a, v(u(l0))+16)))
	G = Fn16143(m, l1, n, F, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = G
b:
	m.G0 = c + 208
	return w
a:
	return 0
}
func Fn23998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, R, g, o, x, S, e, y, T, U, z, V, A, C, q, r i
	var D, s, W, t, w, X, Y, E, F, Z, aa, G, ab, ac, ad, K i
	var L, f, ae, af, ag, ah, ai, aj, ak, N, al, am, O, an, c, d i
	var P, ao, ap, l i
	var Q j
	n = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1684, 4)))
	if o == n {
		l = n
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if x == 0 {
		l = n
		goto a
	}
	S = *I(p.Add(a, v(u(o))+4))
	e = S
	y = x * 28
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 1))))
	if T != 1 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if z == 4 {
		goto c
	}
	if z == 75 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4)))
	L = V
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 110, 1))) = b(ae)
	af = *I(p.Add(a, u(f)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 156, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	if ah != 0 {
		goto j
	}
	aj = 0
	*B(p.Add(a, v(u(f))+110)) = b(aj)
	ak = i(*B(p.Add(a, v(u(f))+106)))
	if ak != 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if al == 3 {
		c = N
		goto f
	}
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ao
	Fn52178(m, 3819, 0, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	l = 1
a:
	m.G0 = g + 16
	return l
l:
	l = 0
	goto a
b:
	P = y + -28
	if P != 0 {
		e = e + 28
		y = P
		goto h
	}
	goto l
c:
	A = 20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 4)))
	q = C + A
	r = *I(p.Add(a, v(u(l1))+344))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if u(s) <= u(D) {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = D
	w = W
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if X&Y == 0 {
		goto n
	}
	K = 1
o:
	if K == 0 {
		goto b
	}
	L = C
	goto i
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, v(u(q))+8))
	G = -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = *I(p.Add(a, v(u(r))+8))
	K = base.B2i32(Z&(aa^G)&ac&(ad^G) != 0)
	goto o
n:
	E = 4
	F = t + E
	if u(F) < u(s) {
		t = F
		w = w + E
		goto m
	}
	goto g
f:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(d)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+600)) = d
	*I(p.Add(a, v(u(c))+588)) = d
	*I(p.Add(a, v(u(c))+72)) = d
	*B(p.Add(a, v(u(l0))+v(k[2]))) = b(d)
	goto k
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 4)))
	if an != 3 {
		goto b
	}
	c = O
	goto f
j:
	am = 0
	*B(p.Add(a, v(u(f))+110)) = b(am)
	goto e
d:
	return 0
}
func Fn24188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, h, d, K, c, e, k, w, L, x, y, N, z, A, l, b i
	var O, n, o, f, B, q, r, C, P, D, E, F, Q, R, S, G i
	var s, t, T, U, g, V i
	var W j
	H = m.G0
	h = H - 32
	m.G0 = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != K {
		g = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	k = d - c
	w = 2
	L = base.I32_div_s((c-e)>>(uint(w)%32)+1, i(-2))
	x = L << (uint(w) % 32)
	y = c + x
	if d == c {
		z = c
		goto c
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, y, c, k)
d:
	N = *I(p.Add(a, v(u(l0))+4))
	z = N
c:
	*I(p.Add(a, v(u(l0))+4)) = z + x
	g = y + k
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = V
	m.G0 = h + 32
	return
b:
	A = 1
	if d == e {
		goto e
	}
	l = (d - e) >> (uint(A) % 32)
f:
	b = Fn24189(m, h+12, l, i(u(l)>>2), l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	if o == f {
		F = n
		goto h
	}
	B = o - f
	q = n
	r = f
	C = B
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	D = 4
	E = C + -4
	if E != 0 {
		q = q + D
		r = r + D
		C = E
		goto i
	}
	F = n + B
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+8)) = o
	W = *J(p.Add(a, u(b)))
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = Q
	*I(p.Add(a, v(u(b))+4)) = f
	*J(p.Add(a, u(l0))) = W
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S
	*I(p.Add(a, v(u(b))+12)) = R
	G = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if G == s {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = s + (G-s+3)&-4
j:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, T-t)
	a = m.M
k:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
	goto a
e:
	l = A
	goto f
g:
	return
}
func Fn24362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, o, q, r, s, t, w, x, g, b, y, z, A, B, C i
	var D, E, F, c, G, h, j, H, J, K, L, N, k, O, d, P i
	var l, f, Q, R i
	_, _ = L, Q
	e = 0
	if l2 == e {
		f = e
		goto b
	}
	if l3 == 0 {
		f = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 12 {
		b = 0
		goto f
	}
	s = *I(p.Add(a, u(l2)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 672, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 14 {
		goto g
	}
	g = 0
h:
	b = g
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 12 {
		goto i
	}
	C = *I(p.Add(a, u(l3)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 672, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 14 {
		goto j
	}
	c = 0
k:
	if b == 0 {
		goto l
	}
	if c == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if G == 14814388 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	if j != 14814388 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 168, 4))) = h
m:
	H = *I(p.Add(a, v(u(b))+164))
	*I(p.Add(a, v(u(c))+164)) = H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	*I(p.Add(a, v(u(c))+172)) = J + K
d:
	return l3
c:
	Q = Fn19079(m, b, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return l2
b:
	return f
a:
	return 0
g:
	g = l2
	goto h
e:
	k = Fn9693(m, 200, l0, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto n
	}
	return 0
i:
	if b != 0 {
		goto c
	}
	goto e
j:
	c = l3
	goto k
l:
	if c == 0 {
		goto e
	}
	L = Fn24404(m, l3, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
n:
	d = Fn24405(m, k, l1, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = l
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+184)) = l
	*I(p.Add(a, v(u(d))+192)) = d + 188
	f = d
	goto b
}
func Fn24449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, h, r, s, t, w, x, y, e, z, A, B, C, D, j i
	var E, F, G, H, k, K, L, N, O, l, P, Q, R, S, n, T i
	var U, V, W, o, X, Y, Z, aa, ab, d, ac, f, ad, ae, af, b i
	var ag, ah, g i
	q = m.G0
	c = q - 16
	m.G0 = c
	h = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = Fn16390(m, r, 20000, c+15)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		g = h
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	x = Fn10178(m, w, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = h
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+100))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = z
	A = *I(p.Add(a, u(e)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = C
	j = *I(p.Add(a, v(u(l0))+100))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = G
	k = *I(p.Add(a, v(u(l0))+100))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = N
	l = *I(p.Add(a, v(u(l0))+100))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = R
	n = *I(p.Add(a, v(u(l0))+100))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = V
	o = *I(p.Add(a, v(u(l0))+100))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = Z
	ab = *I(p.Add(a, v(u(l1))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(ac-f) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = f + 16
	b = f
d:
	if b == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	ag = *I(p.Add(a, v(u(l1))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	*I(p.Add(a, u(b))) = ah
e:
	*I(p.Add(a, v(u(l0))+96)) = b
	g = base.B2i32(b == 0)
b:
	m.G0 = c + 16
	return g
a:
	return 0
c:
	ad = Fn52150(m, d, 16)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		b = ad
		goto d
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, w, n, x, o, y, z, q, A, e, C, g, D, E, F i
	var G, H, K, L, N, O, P, r, Q, f, R, h, T, U, V, c i
	var W, k, X, Y, Z, l i
	var aa, s j
	_ = R
	t = m.G0
	d = t - 32
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if w == 0 {
		goto d
	}
	n = 0
	Fn52178(m, 1192, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	l = 1
c:
	m.G0 = d + 32
	return l
d:
	o = l1 + 4332
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 68, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	e = Fn9646(m, d+20, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = Fn25357(m, o, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
f:
	if g == 0 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn25358(m, l1, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	R = *I(p.Add(a, u(g)))
	Fn25378(m, f+4, o, g)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = r
	if h == r {
		goto h
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if T != 1 {
		goto i
	}
	Fn24229(m, h+8)
	a = m.M
i:
	Fn9058(m, h)
	a = m.M
h:
	m.G0 = f + 16
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4352, 4)))
	if U != 0 {
		goto j
	}
	V = 0
	*B(p.Add(a, v(u(l1))+904)) = b(V)
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(W+-3) < 2 {
		l = 0
		goto c
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = s
	k = 0
	*I(p.Add(a, v(u(c))+588)) = k
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*I(p.Add(a, v(u(c))+72)) = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = s
	l = k
	goto c
a:
	return 0
e:
	E = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < F {
		goto k
	}
	G = *I(p.Add(a, u(e)))
	H = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
g:
	Y = *I(p.Add(a, v(u(q))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 829202
	*I(p.Add(a, u(d))) = Y
	Fn52178(m, 1109, 0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, k, e, f, c, O, P, q, r, Q, R, S, d, s, T i
	var U, V, l, t, W, w, X, n, g, x, y, Y, Z, z, aa, ab i
	var h, ac, ad, ae, A, C, af, D, o, E, ag, ah, ai, F, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, G, at, H, au i
	var K, L j
	_, _ = aj, ao
	N = m.G0
	b = N - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	k = b + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	K = 32
	L = base.I64_extend_i32_u(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.I64_extend_i32_u(f)<<(uint(K)%64) | L
	c = *I(p.Add(a, v(u(e))+4))
	*J(p.Add(a, u(k))) = base.I64_extend_i32_u(c)<<(uint(K)%64) | L
	if c == f {
		goto d
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	q = 2
	r = O + P<<(uint(q)%32)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(c)>>6)&67108860)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+c&255<<(uint(q)%32))), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 109, 1))))
	if S != 1 {
		l = c
		goto b
	}
	d = c + 1
e:
	if f == d {
		goto f
	}
	s = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(d)>>6)&67108860)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+d&255<<2)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 109, 1))))
	if V != s {
		goto g
	}
	d = d + s
	goto e
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if t == W {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if w == X {
		goto c
	}
	n = t
	g = w
	x = 1
i:
	y = *I(p.Add(a, v(u(b))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = Y + Z<<2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
j:
	ab = *I(p.Add(a, v(u(b))+20))
	h = ab + 1
	*I(p.Add(a, v(u(b))+20)) = h
	if h == aa {
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(h)>>6)&67108860)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+h&255<<2)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 109, 1))))
	if ae != 0 {
		goto j
	}
k:
	A = 6
	C = 67108860
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(n)>>(uint(A)%32))&C)), 0, 4)))
	D = 255
	o = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(af+n&D<<(uint(o)%32))), 0, 4)))
	ag = *I(p.Add(a, u(l5)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ah<<(uint(o)%32)+i(u(g)>>(uint(A)%32))&C)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ai+g&D<<(uint(o)%32))), 0, 4)))
	if x&1 != 0 {
		goto l
	}
	aj = Fn9813(m, l2, 44)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 220, 4)))
	m.T0[am].(func(*base.Module, i, i, i, i))(m, E, l1, l2, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn28764(m, l2, 1536612, 3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 220, 4)))
	m.T0[ar].(func(*base.Module, i, i, i, i))(m, F, l1, l2, l3&-1025)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+20))
	at = *I(p.Add(a, v(u(l4))+8))
	if G == at {
		goto c
	}
	H = g + 1
	au = *I(p.Add(a, v(u(l5))+8))
	if H != au {
		n = G
		g = H
		x = 0
		goto i
	}
c:
	m.G0 = b + 32
	return
d:
	goto h
b:
	*I(p.Add(a, v(u(k))+4)) = l
	goto d
g:
	l = d + 0
	goto b
f:
	l = f
	goto b
a:
	return
}
func Fn25772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, H, r, s, f, g, K, o, q, L, N, h, O, t, k, w i
	var d, P, b, x, l, Q, y, z, R, A, B, C, n, S, e, D i
	var T, E i
	var U, V, F, W, X, Y, Z, G, aa, ab j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != H {
		n = c
		goto a
	}
	r = c << 1
	s = 20
	if u(s) < u(r) {
		goto b
	}
	f = s
c:
	if u(f) <= u(c) {
		n = c
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	o = *I(p.Add(a, v(u(g))+4))
	q = f << 5
	if u(K-o) < u(q) {
		goto d
	}
	*I(p.Add(a, v(u(g))+4)) = o + q
	h = o
e:
	if h == 0 {
		goto f
	}
	O = *I(p.Add(a, v(u(l0))+8))
	if O != 0 {
		goto g
	}
	C = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = f
	*I(p.Add(a, v(u(l0))+4)) = h
	n = C
a:
	*I(p.Add(a, v(u(l0))+8)) = n + 1
	S = *I(p.Add(a, v(u(l0))+4))
	e = S + n<<5
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Y
	D = l1 + 8
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = Z
	G = 0
	*J(p.Add(a, u(D))) = G
	*J(p.Add(a, u(l1))) = G
	T = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l1))) = T
	E = 24
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ab
f:
	return
b:
	f = r
	goto c
d:
	L = Fn52150(m, g, q)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		h = L
		goto e
	}
	return
g:
	t = 0
	k = t
	w = t
i:
	d = h + k
	P = *I(p.Add(a, v(u(l0))+4))
	b = P + k
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
	x = 8
	l = b + x
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 8))) = V
	F = 0
	*J(p.Add(a, u(l))) = F
	*J(p.Add(a, u(b))) = F
	Q = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = Q
	y = 24
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = W
	z = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = X
	R = *I(p.Add(a, u(l)))
	if R == 0 {
		goto j
	}
	*I(p.Add(a, u(l))) = 0
j:
	A = w + 1
	B = *I(p.Add(a, v(u(l0))+8))
	if u(A) < u(B) {
		k = k + 32
		w = A
		goto i
	}
	C = B
	goto h
}
func Fn25815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, c, d, g, E, q, F, r, G, H, K, k, L, s, N i
	var O, h, e, f, P, Q, R, t, S, T, U, l, V, w, W i
	var x, y, n, X, z, A, B, o, Y, C j
	D = m.G0
	b = D - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	d = base.I32_wrap_i64(x)
	if d&1 != 0 {
		h = c
		goto a
	}
	if c == 0 {
		h = c
		goto a
	}
	g = c
e:
	if u(d) < u(g) {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if u(d) < u(E) {
		goto g
	}
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q != 0 {
		g = q
		goto e
	}
	h = c
a:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	e = base.I32_wrap_i64(A)
	if e&1 != 0 {
		goto b
	}
	f = h
h:
	if f == 0 {
		goto b
	}
	if u(e) < u(f) {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(e) < u(P) {
		goto c
	}
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	f = Q
	goto h
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = F << 6
	if r == 0 {
		n = x
		k = d
		goto j
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	Fn19048(m, b+8, H, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	y = *J(p.Add(a, v(u(l1))+24))
	n = y
	k = base.I32_wrap_i64(y)
j:
	if base.I32_wrap_i64(n)&1 != 0 {
		z = n
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = L<<3 | 4
	if s == 0 {
		goto l
	}
	N = *I(p.Add(a, v(u(b))+8))
	base.MemoryCopy(m, N, k, s)
l:
	X = *J(p.Add(a, v(u(b))+8))
	z = X
k:
	*J(p.Add(a, v(u(l1))+24)) = z
	O = *I(p.Add(a, v(u(l0))+144))
	h = O
	goto a
d:
	return
b:
	m.G0 = b + 16
	return
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = R << 6
	if t == 0 {
		o = A
		l = e
		goto m
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	Fn19048(m, b+8, T, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	B = *J(p.Add(a, v(u(l1))+32))
	o = B
	l = base.I32_wrap_i64(B)
m:
	if base.I32_wrap_i64(o)&1 != 0 {
		C = o
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = V<<3 | 4
	if w == 0 {
		goto o
	}
	W = *I(p.Add(a, v(u(b))+8))
	base.MemoryCopy(m, W, l, w)
o:
	Y = *J(p.Add(a, v(u(b))+8))
	C = Y
n:
	*J(p.Add(a, v(u(l1))+32)) = C
	goto b
	goto c
}
func Fn25868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, d, c, k, l, n, K, o, q, e, r, s, t, w, x, b i
	var L, y, z, A, N, B, O, C, P, Q, D, f, R, E, g, F i
	var S, T, U, h, V, G, W i
	var X, Y j
	H = m.G0
	d = H - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = X
	l = 8
	n = l1 + l
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = K
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, u(n))) = 0
	G = c + 12
c:
	*I(p.Add(a, v(u(l0))+4)) = G
	m.G0 = d + 32
	return
d:
	Fn14965(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = base.I32_div_s(c-o, i(12))
	e = q + 1
	if 357913942 <= u(e) {
		goto d
	}
	r = 12
	s = base.I32_div_s(k-o, r)
	t = s << 1
	if u(e) < u(t) {
		goto e
	}
	w = e
f:
	if u(s) < 178956970 {
		goto g
	}
	x = 357913941
h:
	b = Fn14963(m, d+r, x, q, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = Y
	z = 8
	A = l1 + z
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 4))) = N
	*J(p.Add(a, u(l1))) = 0
	B = 0
	*I(p.Add(a, u(A))) = B
	O = *I(p.Add(a, v(u(b))+8))
	C = 12
	*I(p.Add(a, v(u(b))+8)) = O + C
	P = *I(p.Add(a, v(u(b))+4))
	Q = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, u(l0)))
	f = Q - D
	R = base.I32_div_s(f, i(-12))
	E = P + R*C
	if f == B {
		goto i
	}
	base.MemoryCopy(m, E, D, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = E
	F = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = F
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = T
	*I(p.Add(a, v(u(b))+12)) = S
	*I(p.Add(a, u(b))) = g
	U = *I(p.Add(a, v(u(b))+4))
	Fn14966(m, b, U)
	a = m.M
	h = *I(p.Add(a, u(b)))
	if h == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, h, V-h)
	a = m.M
j:
	G = F
	goto c
e:
	w = t
	goto f
g:
	x = w
	goto h
a:
	return
}
func Fn25883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, n, o, H, K, e, L, t, f, w, c, g, x, y i
	var N, b, O, q, z, A, B, C, r, P, s, D, h, Q, k, R i
	var E, S i
	var l, T, U j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(F) {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = *I(p.Add(a, v(u(d))+4))
	o = l1 << 6
	if u(G-n) < u(o) {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = n + o
	e = n
c:
	if e != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	H = Fn52150(m, d, o)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		e = H
		goto c
	}
	return 0
d:
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		goto e
	}
	t = 0
	f = t
	w = t
f:
	c = e + f
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	x = 4
	y = c + x
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = l
	N = *I(p.Add(a, v(u(l0))+4))
	b = N + f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(c))) = O
	q = b + x
	T = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(y))) = T
	*I(p.Add(a, u(b))) = g
	*J(p.Add(a, u(q))) = l
	z = 12
	A = c + z
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = g
	B = 16
	C = c + B
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	r = b + z
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(A))) = P
	s = b + B
	U = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(C))) = U
	*I(p.Add(a, u(r))) = g
	*J(p.Add(a, u(s))) = l
	D = 24
	base.MemoryCopy(m, c+D, b+D, i(40))
	h = *I(p.Add(a, u(r)))
	if h == 0 {
		goto g
	}
	*I(p.Add(a, u(s))) = h
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	Fn9018(m, h, Q-h)
	a = m.M
g:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto h
	}
	*I(p.Add(a, u(q))) = k
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	Fn9018(m, k, R-k)
	a = m.M
h:
	E = w + 1
	S = *I(p.Add(a, v(u(l0))+8))
	if u(E) < u(S) {
		f = f + 64
		w = E
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	goto a
}
func Fn26131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, A, B, b, l, n, o, f, q, g, C, r, s, D, h, E i
	var F, G, t, H, J, K, L, j, N, c, w, O, P, x, Q, R i
	var y, S, T, U, z, V, W, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	A = m.G1
	if 31999 < u(e) {
		d = 1
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 6384, 4)))
	l = 1
	n = e << (uint(l) % 32)
	o = 1000
	if u(o) < u(n) {
		goto c
	}
	f = o
d:
	q = 32000
	if u(f) < u(q) {
		goto e
	}
	g = q
f:
	*I(p.Add(a, u(l3))) = g
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17901644, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	s = Fn52207(m, C, r, g<<5, 192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+140)) = s
	if s == 0 {
		d = l
		goto a
	}
	h = 1
	E = *I(p.Add(a, k[3]))
	F = *I(p.Add(a, v(u(b))+136))
	G = *I(p.Add(a, u(l3)))
	t = Fn52207(m, E, F, G<<(uint(h)%32), 192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+136)) = t
	if t == 0 {
		d = h
		goto a
	}
	J = *I(p.Add(a, k[3]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	L = *I(p.Add(a, u(l3)))
	j = Fn52207(m, J, K, L<<4, 192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+144)) = j
	if j == 0 {
		d = h
		goto a
	}
	if r != 0 {
		goto g
	}
	c = e
h:
	if c == 0 {
		z = j
		goto i
	}
	w = c << 1
	if w == 0 {
		goto j
	}
	O = *I(p.Add(a, v(u(b))+136))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	base.MemoryCopy(m, O, P, w)
j:
	x = c << 5
	if x == 0 {
		goto k
	}
	Q = *I(p.Add(a, v(u(b))+140))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	base.MemoryCopy(m, Q, R, x)
k:
	y = c << 4
	if y == 0 {
		goto l
	}
	S = *I(p.Add(a, v(u(b))+144))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	base.MemoryCopy(m, S, T, y)
l:
	U = *I(p.Add(a, v(u(b))+144))
	z = U
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
	V = *I(p.Add(a, v(u(b))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = V
	W = *I(p.Add(a, v(u(b))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = W
	d = 0
a:
	return d
c:
	f = n
	goto d
e:
	g = f
	goto f
b:
	return 0
g:
	c = 0
	goto h
}
func Fn26168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, k, r, s, t, w, x, y, f, z, c, A, l, C, D, E i
	var F, G, K, L, e, N, g, O, P, Q, d, R, S, T, n, U i
	var V, W, X, o i
	var Y j
	_ = D
	q = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		o = 0
		goto c
	}
	y = m.G1
	f = 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16850(m, 20, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(l)
	*I(p.Add(a, v(u(c))+12)) = l
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*J(p.Add(a, u(c))) = 0
e:
	C = *I(p.Add(a, v(u(l0))+12))
	D = Fn28106(m, C, r, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if f != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	Y = m.T0[G].(func(*base.Module, i) j)(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))) = h(Y)
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(N-g) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	d = g
g:
	if d != 0 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 0
i:
	n = f + -1
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		f = n
		goto d
	}
	o = 0 - n
c:
	return o
a:
	return 0
f:
	O = Fn52150(m, e, 8)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		d = O
		goto g
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(l3))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = d
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, v(u(l3))+8)) = T + 1
	goto i
}
func Fn26364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, L, d, N, j, t, O, w, l, x, n, P, o, Q, q i
	var y, z, R, b, S, r, T, U, c, A, e, V, W, C, X, Y i
	var Z, D, aa, ab, ac, f, ad, ae, E, af, F, s, g, ag, h, ah i
	var G, ai, H i
	_ = ah
	J = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906097, 1))))
	if K == J {
		goto c
	}
	L = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17906100, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, v(u(d))+4))
	if j < L {
		goto e
	}
	t = j
f:
	if t == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(d))+8))
	if j < 0 {
		goto g
	}
	w = d + 8
h:
	l = w
i:
	x = 216
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	if o == 0 {
		b = x
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if Q == 0 {
		b = x
		goto d
	}
	q = o + 4
	y = 216
j:
	z = y + 144
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if R != 0 {
		q = q + 4
		y = z
		goto j
	}
	b = z
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = *I(p.Add(a, v(u(l1))+4))
	if u(S-r) < u(b) {
		goto k
	}
	*I(p.Add(a, v(u(l1))+4)) = r + b
	c = r
l:
	if c == 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	base.MemoryFill(m, c, i(0), b)
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	if A == 0 {
		goto n
	}
	e = A
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	C = m.T0[W].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 968, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 972, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = Z
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if D != 0 {
		e = D
		goto o
	}
n:
	aa = Fn26345(m, l1, n, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ac == 0 {
		goto a
	}
	f = c
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	if ad == 0 {
		goto q
	}
	Fn9651(m, l0, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
q:
	E = f + 72
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if af != 0 {
		f = E
		goto p
	}
a:
	F = l + 4
	s = 0
	g = *I(p.Add(a, k[4]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, v(u(g))+4))
	ah = base.B2i32(h < s)
	if h < s {
		goto r
	}
	G = g + 8
s:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if h < s {
		goto t
	}
	H = h
u:
	if F != G+H<<2 {
		l = F
		goto i
	}
c:
	return
e:
	t = N
	goto f
g:
	w = O
	goto h
k:
	T = Fn52150(m, l1, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = T
		goto l
	}
b:
	return
r:
	G = ag
	goto s
t:
	H = ai
	goto u
}
func Fn26959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, q, f, k, r, s, t, w, x, y, K, L, l, n, o i
	var z, N, A, O, e, P, d, Q, R, S, T, g, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, C, D, E, ae i
	var F j
	_ = aa
	G = m.G0
	c = G - 80
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 992, 4)))
	k = f & 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = k
	*I(p.Add(a, v(u(c))+64)) = k
	*I(p.Add(a, v(u(c))+60)) = k
	*I(p.Add(a, v(u(c))+56)) = f & 64
	r = f & 16
	*I(p.Add(a, v(u(c))+52)) = r
	*I(p.Add(a, v(u(c))+48)) = r
	s = f & 32
	*I(p.Add(a, v(u(c))+44)) = s
	*I(p.Add(a, v(u(c))+40)) = s
	t = f & 4
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(c))+32)) = t
	w = f & 8
	*I(p.Add(a, v(u(c))+28)) = w
	*I(p.Add(a, v(u(c))+24)) = w
	x = f & 1
	*I(p.Add(a, v(u(c))+20)) = x
	*I(p.Add(a, v(u(c))+16)) = x
	*J(p.Add(a, v(u(c))+8)) = 4294967297
	*J(p.Add(a, u(c))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if K == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(q))+68))
	l = 28
	n = c
	o = y
	z = 0
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if N == 0 {
		goto b
	}
	A = Fn9798(m, 212)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	e = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d = Fn13123(m, A, L+256, e, e, P)
	a = m.M
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8))) = F
	*I(p.Add(a, u(d))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 2))) = h(e)
	*I(p.Add(a, v(u(d))+204)) = e
	*B(p.Add(a, v(u(d))+200)) = b(e)
	*I(p.Add(a, v(u(d))+196)) = e
	Q = 65535
	*H(p.Add(a, v(u(d))+192)) = h(Q)
	*I(p.Add(a, v(u(d))+188)) = e
	*B(p.Add(a, v(u(d))+184)) = b(e)
	*I(p.Add(a, v(u(d))+180)) = e
	*J(p.Add(a, v(u(d))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d+168)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+48)) = 2
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 76, 4)))
	if g == 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4)))
	if u(U+-15) < 2 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 400, 4)))
	*I(p.Add(a, v(u(g))+400)) = V + 1
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Fn26898(m, d+56, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+1024))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = d
	aa = Fn12335(m, Z+32, c+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+76))
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 109, 1))) = b(ad)
b:
	C = 28
	D = *I(p.Add(a, v(u(l1))+4))
	E = z + 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D+l)), 0, 4)))
	if ae != 0 {
		l = l + C
		n = n + 4
		o = D + E*C
		z = E
		goto e
	}
d:
	m.G0 = c + 80
	return 0
a:
	return 0
}
func Fn27076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var r, e, f, s, c, t, w, x, y, z, A, n, g, h, C, D i
	var E, o, F, G, q, k, H, J, K, L, N, O, P, Q, R, T i
	var l, U, V, W, X, Y, Z, d i
	var aa, ab j
	_ = K
	r = m.G0
	e = r - 16
	m.G0 = e
	f = Fn11138(m, e+4, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn46359(m, l0, l2, f, l5, l6, l8, l7, l9, l10, l11)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(f)))
	Fn9058(m, A)
	a = m.M
e:
	n = 1
	if c == 0 {
		d = n
		goto b
	}
	if l12 == 0 {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4)))
	*I(p.Add(a, u(l14))) = c
	h = 0
	if g == h {
		d = h
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	m.T0[D].(func(*base.Module, i))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = h
b:
	m.G0 = e + 16
	return d
d:
	w = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < x {
		goto g
	}
	y = *I(p.Add(a, u(f)))
	Fn9058(m, y)
	a = m.M
g:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
a:
	return 0
f:
	o = 0
	F = Fn14755(m, l0, l1, l3, l4, l5, o, o, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto h
	}
	q = 1
	k = Fn23980(m, l0, l1, l3, l4, q, q, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if k != 0 {
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 144, 4)))
	K = Fn23928(m, l0, J, l1, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	m.T0[Y].(func(*base.Module, i))(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = n
	goto b
i:
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6331, 1))) = b(R)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 544, 4))) = c
	l = 0
	if l13 == l {
		d = l
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 1))))
	W = (V ^ -1) & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 1))) = b(W)
	d = l
	goto b
c:
	N = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn27149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, z, e, A, k, l, c, f, g, n, B, C, o, D i
	var E, F, G, H, K, L, N, O, q, h, P, Q, R, T, V, W i
	var X, Y, Z, r, d, aa, s, t, ab, ac, w i
	var ad, ae, af j
	_, _ = G, aa
	x = m.G0
	b = x - 80
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 408, 4)))
	e = m.T0[z].(func(*base.Module, i) i)(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if k == l {
		goto b
	}
	c = k
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = f + 32
	if f != 0 {
		goto d
	}
	n = 0
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+-48)), 0, 4)))
	o = n + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	ad = m.T0[E].(func(*base.Module, i) j)(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, u(b))) = ad
	G = Fn9423(m, b+32, 25, 45610, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn27012(m, l0, l1, b+32, b+72)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	q = g + O
	h = Fn11138(m, b+20, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, q, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	Y = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < Y {
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
h:
	r = c + 4
	d = *I(p.Add(a, v(u(e))+4))
	aa = base.B2i32(c == d)
	if c == d {
		goto i
	}
	s = r
j:
	if c == d {
		goto k
	}
	t = r
l:
	if t != l {
		c = s
		goto c
	}
b:
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ab = Fn15020(m, l0+776, b+72, af)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = ab
m:
	m.G0 = b + 80
	return w
a:
	return 0
d:
	n = g
	goto e
f:
	w = 1
	goto m
g:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, X)
	a = m.M
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
i:
	s = c
	goto j
k:
	t = d
	goto l
}
func Fn27189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, o, g, q, r, s, t, w, x, y, z, A, k, C, D i
	var E, F, e, G, h, H, K, L, d, N, O, P, Q, R, f i
	var S, l, T j
	_ = Q
	n = m.G0
	c = n - 48
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = Fn27180(m, l2, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	if r != 0 {
		goto d
	}
	l = 34359738368
e:
	s = *I(p.Add(a, v(u(l0))+4))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 136, 8)))
	*J(p.Add(a, v(u(l0))+8)) = S | l&(T^-1)
c:
	t = *I(p.Add(a, u(l4)))
	w = Fn27178(m, l2, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	y = *I(p.Add(a, u(l4)))
	z = Fn27179(m, l3, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
f:
	k = *I(p.Add(a, u(l4)))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 826343
	*I(p.Add(a, u(c))) = k
	Fn52178(m, 3939, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = c + 48
	return f
a:
	return 0
d:
	l = 17179869184
	goto e
g:
	if g != 0 {
		goto i
	}
	E = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = E
	Fn52178(m, 3940, 0, c+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 1
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = k
	Fn52178(m, 3941, 0, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 1
	goto b
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	if u(G-h) < 16 {
		goto j
	}
	*I(p.Add(a, v(u(e))+4)) = h + 16
	d = h
k:
	if d == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(N)
	O = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(d))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = Fn23853(m, P+80, c+44)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	f = base.B2i32(d == 0)
	goto b
j:
	H = Fn52150(m, e, 16)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		d = H
		goto k
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27295(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var aa, c, ab, ac, x, y, z, A, C, D, k, l, e, ad, n, E i
	var F, G, H, K, L, N, O, ae, af, ag, P, o, f, ah, q, Q i
	var R i
	var g, S, h, T, V, r, s, ai, t, W, aj, X, ak, Y, d, w j
	var Z, al j
	_, _ = ab, ae
	aa = m.G0
	c = aa - 48
	m.G0 = c
	switch l1 + -7 {
	case 0, 5:
		goto b
	default:
	case 3:
		goto c
	case 4:
		goto d
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(ag)
	P = 1
	*I(p.Add(a, v(u(l0))+4)) = 0
	o = *I(p.Add(a, v(u(l0))+8))
	if P < o {
		goto e
	}
	f = o
f:
	*I(p.Add(a, u(l0))) = f * 9
	if o == 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = 0
	q = f<<2 + ah + -4
	Q = f
g:
	Z = base.I64_div_u_s(w, j(1000000000))
	al = Z*3294967296 + w
	*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = u(al)
	R = Q + -1
	if R != 0 {
		w = Z
		q = q + -4
		Q = R
		goto g
	}
a:
	m.G0 = c + 48
	return l0
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 1
	X = 63
	ak = j(v(l2) >> (uint(X) % 64))
	*B(p.Add(a, v(u(c))+36)) = b(ak)
	Y = l2 >> (uint(X) % 64)
	d = l2 ^ Y - Y
	*I(p.Add(a, v(u(c))+32)) = base.I32_wrap_i64(d) & 16777215
	G = 31
	*I(p.Add(a, v(u(c))+16)) = base.I32_wrap_i64(j(v(d)>>41)) & G
	H = base.I32_wrap_i64(j(v(d) >> 24))
	K = 63
	*I(p.Add(a, v(u(c))+28)) = H & K
	*I(p.Add(a, v(u(c))+20)) = base.I32_wrap_i64(j(v(d)>>36)) & G
	*I(p.Add(a, v(u(c))+24)) = i(u(H)>>6) & K
	L = base.I32_wrap_i64(j(v(d) >> 46))
	N = 13
	O = base.I32_div_u_s(L, N)
	*I(p.Add(a, v(u(c))+8)) = O
	*I(p.Add(a, v(u(c))+12)) = L - O*N
	ae = Fn28816(m, c+8, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto h
	}
	goto a
c:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(x)
	T = l2 >> 63
	V = l2 ^ T - T
	y = base.I32_wrap_i64(j(v(V) >> 46))
	z = 13
	A = base.I32_div_u_s(y, z)
	r = base.I64_extend_i32_u(A*10000 + base.I32_wrap_i64(j(v(V)>>41))&31 + (y-A*z)*100)
	if base.B2i32(r == 0) == x {
		goto i
	}
	k = 1
j:
	*I(p.Add(a, v(u(l0))+4)) = 0
	l = *I(p.Add(a, v(u(l0))+8))
	if k < l {
		goto k
	}
	e = l
l:
	*I(p.Add(a, u(l0))) = e * 9
	if l == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = r
	n = e<<2 + ad + -4
	E = e
n:
	W = base.I64_div_u_s(t, j(1000000000))
	aj = W*3294967296 + t
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = u(aj)
	F = E + -1
	if F != 0 {
		t = W
		n = n + -4
		E = F
		goto n
	}
m:
	goto a
d:
	g = 63
	S = l2 >> (uint(g) % 64)
	h = l2 ^ S - S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h & 16777215 * 1000
	*J(p.Add(a, v(u(c))+8)) = j(v(h)>>36)&1023*10000 + j(v(h)>>24)&g + j(v(h)>>30)&g*100
	ab = Fn28817(m, c+8, base.I32_wrap_i64(j(v(l2)>>(uint(g)%64))), l0)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto a
	}
h:
	return 0
i:
	C = 0
	s = r
o:
	D = C + 1
	ai = base.I64_div_u_s(s, j(1000000000))
	if 999999999 < v(s) {
		C = D
		s = ai
		goto o
	}
	k = D
	goto j
k:
	e = k
	goto l
e:
	f = P
	goto f
}
func Fn27740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ap u
	a := m.M
	var aq, ar, as, P, at, au, c, z, n, Q, o, A, av, g, R, S i
	var aw, ax, q, T, C, ay, h, V, W, az, D, aA, d, e, E, r i
	var X, Y, j, Z, aB, s, aa, aC, aD, t, ab, aE, aF, G, w, ac i
	var H, aG, ad, aH, ae, af, aI, aJ, aK, x, ag, J, ah, K, L, aL i
	var aM, ai, y, l, aN, aj, N, ak, O, aO, aP, al, aQ, am, aR, aS i
	var an, aT, ao, aU, aV i
	var aW f
	_, _, _, _, _, _, _, _, _ = ar, as, at, av, ay, aI, aP, aS, aV
	aq = 0
	ar = Fn9550(m, 17708084)
	a = m.M
	as = Fn9550(m, 17820852)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	at = Fn9563(m, P+4, aq)
	a = m.M
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(au)
	c = 0
	z = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if z == c {
		goto a
	}
	n = 18381848
	Q = n
	o = z
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	av = base.B2i32(A < c)
	if A < c {
		goto i
	}
	g = o
j:
	if A < c {
		goto k
	}
	R = 0
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o+R)), 0, 4)))
	if S != 0 {
		Q = g
		o = S
		goto h
	}
	if g != n {
		goto m
	}
n:
	q = z
	T = n
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ay = base.B2i32(C < c)
	if C < c {
		goto p
	}
	h = q
q:
	if C < c {
		goto r
	}
	V = 0
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q+V)), 0, 4)))
	if W != 0 {
		q = W
		T = h
		goto o
	}
	if h == n {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if c < az {
		goto a
	}
	D = h + 24
c:
	aA = *I(p.Add(a, k[5]))
	d = D
	e = aA
d:
	E = 18382896
	if e == 0 {
		s = E
		goto b
	}
	r = e
	X = 18381848
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if Y < 0 {
		goto u
	}
	j = r
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		r = Z
		X = j
		goto t
	}
	if j == 18381848 {
		s = E
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if 0 < aB {
		s = E
		goto b
	}
	s = j + 24
b:
	if d == s {
		goto w
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if aa == 0 {
		x = e
		goto e
	}
	aW = *F(p.Add(a, base.MemoryEA(m, v(u(aa)), 8004, 4)))
	aC = 0
	aD = *I(p.Add(a, k[6]))
	if base.F32_gt(aW, base.F32_convert_i32_u(aD)) == aC {
		x = e
		goto e
	}
	t = 1704
	ab = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 52, 4)))
	G = ab
	w = -40
x:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[7]))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[8]))), 0, 4)))
	if t < H {
		goto f
	}
	if ac+H <= t {
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	ad = 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+(t-H)<<(uint(ad)%32)+G<<(uint(ad)%32))), 0, 4)))
	af = aH
y:
	aI = Fn24115(m, l1, t, ab, 1, af, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto z
	}
	aK = *I(p.Add(a, k[5]))
	x = aK
e:
	ag = *I(p.Add(a, v(u(d))+4))
	if ag == 0 {
		goto A
	}
	J = ag
B:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if ah != 0 {
		J = ah
		goto B
	}
	d = J
	e = x
	goto d
a:
	D = 18382896
	goto c
i:
	g = Q
	goto j
k:
	R = 4
	goto l
m:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if c < aw {
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	D = ax
	goto c
p:
	h = T
	goto q
r:
	V = 4
	goto s
w:
	aM = 0
	ai = *I(p.Add(a, k[9]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aM)
	y = ai + 4
C:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aj = 0
	N = l & 2147483647
	if N == 1 {
		goto D
	}
	ak = l + -1
E:
	if N == 2147483647 {
		goto F
	}
	O = ak
G:
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(l), base.Ui32(O)))
	if l != aO {
		goto C
	}
	if O != 0 {
		goto g
	}
	if aN != 0 {
		goto H
	}
	if -1 < l {
		goto g
	}
H:
	aP = Fn9368(m, y, N)
	a = m.M
g:
	al = 17820852
	aQ = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if aQ&15 != 0 {
		goto I
	}
	am = 0
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, al, i(4), 4))), base.Ui32(am), base.Ui32(i(10))))
	if aR == am {
		goto J
	}
I:
	aS = Fn9547(m, al, 0)
	a = m.M
J:
	an = 17708084
	aT = i(*B(p.Add(a, base.MemoryEA(m, 17708084, 0, 1))))
	if aT&15 != 0 {
		goto K
	}
	ao = 0
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, an, i(4), 4))), base.Ui32(ao), base.Ui32(i(10))))
	if aU == ao {
		goto L
	}
K:
	aV = Fn9547(m, an, 0)
	a = m.M
L:
	return 0
u:
	j = X
	goto v
M:
	af = 433701
	goto y
f:
	ae = w + 4
	if ae != 0 {
		G = ac + G
		w = ae
		goto x
	}
	goto M
z:
	return 0
A:
	K = d
N:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if base.B2i32(K == aL) == 0 {
		K = L
		goto N
	}
	d = L
	e = x
	goto d
D:
	ak = aj
	goto E
F:
	O = aj
	goto G
}
func Fn27954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, f, r, g, s, t, d, w, h, x, y, z, A, e i
	var C, D, E, F, G, H, K, L, N, k, O, l, P, n, Q i
	var R, S j
	o = 0
	q = m.G0
	c = q - 640
	m.G0 = c
	f = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4))) = f
	*I(p.Add(a, v(u(c))+544)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))) = b(o)
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+548)) = r
	*I(p.Add(a, v(u(c))+540)) = c + 560
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	d = m.T0[t].(func(*base.Module, i, i) i)(m, g, c+540)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		l = 1
		goto c
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(c))+532)) = R
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	if h != 1 {
		goto d
	}
	x = Fn14657(m, l1, c+532, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
e:
	if e != 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(l0))+960))
	if C != 1 {
		goto b
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	G = Fn25226(m, c+16, 512, D, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+528)) = G
	*I(p.Add(a, u(c))) = c + 16
	Fn52178(m, 1286, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	l = base.B2i32(e == 0)
c:
	P = i(*B(p.Add(a, v(u(c))+556)))
	if P != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(c))+552)) = n
	*B(p.Add(a, v(u(c))+556)) = b(n)
	Q = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, Q)
	a = m.M
g:
	m.G0 = c + 640
	return l
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = e
	goto b
a:
	L = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))))
	if N != 1 {
		goto h
	}
	k = 0
	*I(p.Add(a, v(u(c))+552)) = k
	*B(p.Add(a, v(u(c))+556)) = b(k)
	O = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, O)
	a = m.M
h:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	return 0
d:
	z = Fn26321(m, l1, c+532, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto e
}
func Fn28115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var aa u
	a := m.M
	var ab, d, e, o, y, ac, z, ad, ae, A, af, ag, q, C, D, E i
	var l, ah, F, f, r, k, s, ai, aj, g, ak, al, G, am, t, an i
	var ao, ap, aq, ar, as, at, K, L, au, av, aw, c, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, N, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, O, a1, a2, a3, P i
	var a4, Q, a5, a6, R, w, a7, a8, a9, S, ba, T, bb, W i
	var X, x, Y, n, Z j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, af, ag, am, ar, as, ax, aA, aH, aK, aL, aP, aS, aZ, a2, a3
	_ = a6
	ab = m.G0
	d = ab - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = l3
	*I(p.Add(a, v(u(d))+16)) = l0
	*I(p.Add(a, v(u(d))+8)) = 10830376
	e = l1 + 776
	*I(p.Add(a, v(u(d))+12)) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = o
	y = l0 + 536
	if o == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = d + 24
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = d + 8
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ac&15 != 0 {
		goto i
	}
	z = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if ad == z {
		goto j
	}
i:
	ae = Fn9547(m, e, 0)
	a = m.M
j:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 856, 4))) = A
	af = Fn9550(m, e)
	a = m.M
	ag = Fn9550(m, 17903192)
	a = m.M
	q = A
k:
	C = q << 3
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+864+C)), 0, 4)))
	E = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+860+C)), 0, 4)))
	if l == E {
		F = E
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	F = ah
l:
	if l == D {
		goto m
	}
	r = l
	s = F
	f = r
	k = s
n:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if ai != 1 {
		goto o
	}
	aj = 0
	*B(p.Add(a, v(u(f))+32)) = b(aj)
	g = *I(p.Add(a, v(u(f))+28))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 536, 4)))
	al = *I(p.Add(a, v(u(f))+20))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(ak+al<<3)), 112, 8)))
	G = g + 396
	am = Fn52307(m, G)
	a = m.M
	t = *I(p.Add(a, v(u(g))+488))
	*I(p.Add(a, v(u(f))+16)) = t
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(f))+12)) = an
	*I(p.Add(a, v(u(g))+488)) = f + 12
	*I(p.Add(a, u(t))) = f
	ao = i(*H(p.Add(a, v(u(g))+496)))
	ap = *I(p.Add(a, v(u(f))+20))
	aq = i(j(ao) | j(i(1)<<(uint(ap)%32)))
	*H(p.Add(a, v(u(g))+496)) = h(aq)
	ar = 528
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8)))))
	Y = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8))), base.Ui64(x), base.Ui64(x-X|1152921504606846976)))
	if x == Y {
		goto p
	}
	n = Y
q:
	aa++
	if aa&16383 == 0 {
		base.SpinRelax()
	}
	Z = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8))), base.Ui64(n), base.Ui64(n-X|1152921504606846976)))
	if Z != n {
		n = Z
		goto q
	}
p:
	as = Fn52308(m, G)
	a = m.M
o:
	if k != 0 {
		goto r
	}
	K = 0
s:
	if base.B2i32(k == D) == 0 {
		r = k
		s = K
		f = r
		k = s
		goto n
	}
m:
	L = q + 1
	if L != 3 {
		q = L
		goto k
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4))) = au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = aw
	c = l1 + 908
	ax = Fn9546(m, c)
	a = m.M
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if ay == 0 {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = az + 1
u:
	aA = Fn9522(m, l1+932, c)
	a = m.M
	aB = *I(p.Add(a, v(u(c))+72))
	if aB != 0 {
		goto u
	}
	aC = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = aC + -1
t:
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(aD)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1000, 4))) = d + 8
	aE = i(*B(p.Add(a, v(u(c))+80)))
	if aE != 1 {
		goto v
	}
	aF = 0
	*B(p.Add(a, v(u(c))+80)) = b(aF)
	aG = *I(p.Add(a, v(u(c))+76))
	if aG != 0 {
		goto e
	}
b:
	aL = Fn9550(m, c)
	a = m.M
	Fn15018(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn14992(m, e, l1, l2, 1, 14770612)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn9546(m, c)
	a = m.M
	aQ = *I(p.Add(a, v(u(c))+72))
	if aQ == 0 {
		goto w
	}
	aR = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = aR + 1
x:
	aS = Fn9522(m, l1+932, c)
	a = m.M
	aT = *I(p.Add(a, v(u(c))+72))
	if aT != 0 {
		goto x
	}
	aU = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = aU + -1
w:
	aV = 1
	*B(p.Add(a, v(u(c))+80)) = b(aV)
	*I(p.Add(a, v(u(l1))+1000)) = 0
	aW = i(*B(p.Add(a, v(u(c))+80)))
	if aW != 1 {
		goto y
	}
	aX = 0
	*B(p.Add(a, v(u(c))+80)) = b(aX)
	aY = *I(p.Add(a, v(u(c))+76))
	if aY != 0 {
		goto f
	}
c:
	a3 = Fn9550(m, c)
	a = m.M
	P = 17903192
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if a4&15 != 0 {
		goto z
	}
	Q = 0
	a5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if a5 == Q {
		goto A
	}
z:
	a6 = Fn9547(m, P, 0)
	a = m.M
A:
	R = *I(p.Add(a, v(u(d))+28))
	w = *I(p.Add(a, v(u(d))+24))
	if w == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4))) = R
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = w
	a7 = *I(p.Add(a, v(u(l0))+536))
	if a7 != 0 {
		goto g
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 4)))
	if a8 != 0 {
		goto g
	}
	Fn28088(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
g:
	switch aN + -1 {
	case 0:
		W = 0
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
d:
	W = 1
C:
	m.G0 = d + 32
	return W
r:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	K = at
	goto s
e:
	aK = Fn9517(m, l1+932)
	a = m.M
	goto b
v:
	aH = Fn9546(m, c)
	a = m.M
	aI = *I(p.Add(a, v(u(c))+72))
	N = aI + -1
	*I(p.Add(a, v(u(c))+72)) = N
	if N != 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(c))+76))
	if aJ == 0 {
		goto b
	}
	goto e
a:
	return 0
f:
	a2 = Fn9517(m, l1+932)
	a = m.M
	goto c
y:
	aZ = Fn9546(m, c)
	a = m.M
	a0 = *I(p.Add(a, v(u(c))+72))
	O = a0 + -1
	*I(p.Add(a, v(u(c))+72)) = O
	if O != 0 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(c))+76))
	if a1 == 0 {
		goto c
	}
	goto f
E:
	T = 0
	Fn52178(m, 1205, T, T)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto d
D:
	S = 0
	Fn52178(m, 1213, S, S)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn28133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, C, e, f, g, q, r, s, h, D, E, F, k, l, c i
	var n, t, w, G, d, H, K, L, x, N, o, y, O i
	var P, Q, R j
	z = m.G0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 568, 4)))
	if e == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = e
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if q == 3 {
		k = f
		l = f
		c = f
		n = f
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+12))
	s = *I(p.Add(a, v(u(g))+8))
	if r != s {
		goto d
	}
	h = 0
	k = h
	l = h
	c = h
	n = h
a:
	t = *I(p.Add(a, v(u(l0))+56))
	if t == 0 {
		o = e
		goto b
	}
	w = Fn9798(m, 200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if w != 0 {
		goto e
	}
	o = 0
b:
	*I(p.Add(a, v(u(l0))+56)) = o
	y = 0
	if c == y {
		goto f
	}
	R = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = R
	O = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = O
	*I(p.Add(a, v(u(l1))+8)) = n
	*I(p.Add(a, v(u(l1))+20)) = k
	*I(p.Add(a, v(u(l1))+12)) = l
f:
	return base.B2i32(o == y)
d:
	*I(p.Add(a, v(u(l1))+12)) = s
	D = *I(p.Add(a, v(u(l1))+8))
	E = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(l1))+8)) = E
	F = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = q
	k = F
	l = r
	c = g
	n = D
	goto a
e:
	d = Fn10092(m, w, t, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = x
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+184)) = x
	*I(p.Add(a, v(u(d))+192)) = d + 188
	N = 1
	*B(p.Add(a, v(u(d))+176)) = b(N)
	o = d
	goto b
c:
	return 0
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	if c == 0 {
		goto h
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Q
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = L
	*I(p.Add(a, v(u(l1))+8)) = n
	*I(p.Add(a, v(u(l1))+20)) = k
	*I(p.Add(a, v(u(l1))+12)) = l
h:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn28625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, e, H, o, q, n, K, b, r, c, L, d, N, s, h i
	var O, k, P, f, Q, g, t, l, w, R, x, S, y, T, U, z i
	var A, B, C, D i
	var E j
	_, _ = L, Q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if F == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	q = G
f:
	n = Fn52209(m, q, l1, 16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+44))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	L = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	d = c
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if -1 < c {
		goto i
	}
	s = N
j:
	if d != s {
		goto c
	}
	if d < 1 {
		goto c
	}
	h = Fn52206(m, d<<3, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = 0
	P = *I(p.Add(a, v(u(b))+12))
	f = *I(p.Add(a, v(u(b))+4))
	Q = base.B2i32(f < k)
	if f < k {
		goto k
	}
	g = f
l:
	if g == 0 {
		goto m
	}
	t = b + 8
	l = k
	w = g
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if f < k {
		goto o
	}
	x = t
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 4))) = S
	y = w + -1
	if y != 0 {
		l = l + 4
		w = y
		goto n
	}
m:
	if -1 < f {
		goto q
	}
	T = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, T)
	a = m.M
q:
	*I(p.Add(a, v(u(b))+16)) = d << 1
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(b))+4)) = -1
	B = h + g<<2
	C = g
r:
	*I(p.Add(a, v(u(b))+12)) = C + 1
	D = B
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = n
	return
d:
	return
e:
	e = Fn52206(m, 28, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = E
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	*I(p.Add(a, u(e))) = o
	*I(p.Add(a, v(u(l0))+44)) = e
	q = o
	goto f
a:
	return
b:
	Fn9058(m, n)
	a = m.M
	goto d
c:
	U = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto t
	}
	z = b + 8
u:
	A = z + d<<2
	if c < 0 {
		B = A
		C = r
		goto r
	}
	*I(p.Add(a, v(u(b))+4)) = c + 1
	D = A
	goto s
g:
	d = r
	goto h
i:
	s = 5
	goto j
k:
	g = P
	goto l
o:
	x = R
	goto p
t:
	z = U
	goto u
}
func Fn28658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, d, o, q, f, r, s, t, w, x, y i
	var z, A, B, g, e, C, D, E, F, G, H, J, K, L, N, c i
	var O i
	h = m.G0
	b = h - 32
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if j != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if k == 0 {
		goto e
	}
	l = Fn28699(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	O = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = O + 1
	m.G0 = b + 32
	return c
d:
	e = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 888, 4)))
	if C != 0 {
		goto c
	}
	D = Fn28736(m, e, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	F = Fn28733(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = 0
		goto b
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	J = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 277218
	K = m.G4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = L
	Fn28603(m, J, 2013, 1081172, H, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 1
	goto b
e:
	d = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	o = Fn28700(m, l0, l1, l2, b+28, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = 1
		goto b
	}
	f = *I(p.Add(a, v(u(b))+28))
	r = *I(p.Add(a, v(u(b))+24))
	s = Fn28736(m, d, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	w = Fn28733(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = 0
		goto g
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	*I(p.Add(a, u(b))) = 277218
	z = m.G4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = A
	Fn28603(m, d, 2013, 1081172, y, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 1
g:
	Fn9058(m, f)
	a = m.M
	c = g
	goto b
a:
	return 0
}
func Fn29171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, c, D, E, e, s, F, f, t, G, g, w, d, x, h i
	var y, l, H, n, o, K, q, r, z, A, L, N, O, P, Q, R i
	var S i
	var T j
	_, _, _ = L, P, R
	C = m.G0
	b = C - 32
	m.G0 = b
	c = Fn9626(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	s = Fn64572(m, E, 65536, e, e)
	a = m.M
	if s == e {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 2
c:
	F = *I(p.Add(a, u(c)))
	f = 0
	t = Fn64572(m, F, 2, f, f)
	a = m.M
	if t == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 10893
d:
	G = *I(p.Add(a, u(c)))
	g = 0
	w = Fn64572(m, G, 128, g, g)
	a = m.M
	if w == g {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 159
e:
	d = 29
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 1))))
	if x == 47 {
		goto b
	}
	if x == 92 {
		goto b
	}
	h = -1
	y = d + h
	if y != h {
		d = y
		goto f
	}
	l = h
g:
	H = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, H, 64, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 28 - l
	*I(p.Add(a, u(o))) = l + 505343
h:
	K = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, K, 256, q, q)
	a = m.M
	if r == q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 13
	*I(p.Add(a, u(r))) = 350184
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	*I(p.Add(a, u(b))) = l1
	if l4 != 0 {
		goto j
	}
	z = 1018019
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	if l3 != 0 {
		goto l
	}
	A = 1018008
m:
	*I(p.Add(a, v(u(b))+8)) = A
	L = Fn9627(m, c, 10893, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	R = Fn9629(m, c)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	l = d
	goto g
j:
	z = l4
	goto k
l:
	A = l3
	goto m
n:
	O = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn9629(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn29246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, f, r, s, t, w, x, y, g, z, A, C, D, E i
	var F, G, h, H, J, e, K, L, N, O, P, Q, k, R, S, T i
	var l, U, V, n, W, d i
	var X j
	o = m.G0
	c = o - 784
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	switch q + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = 1
	}
a:
	m.G0 = c + 784
	return d
b:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(h)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = c + 17
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 76, 4)))
	e = m.T0[J].(func(*base.Module, i, i, i) i)(m, l1, c, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	k = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, l0, L, N, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	V = i(*B(p.Add(a, v(u(c))+16)))
	if V != 1 {
		d = k
		goto a
	}
	n = 0
	*I(p.Add(a, v(u(c))+12)) = n
	*B(p.Add(a, v(u(c))+16)) = b(n)
	W = *I(p.Add(a, u(c)))
	Fn9058(m, W)
	a = m.M
	d = k
	goto a
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 276, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	d = F
	goto a
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f == 0 {
		goto h
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r&s == 0 {
		goto b
	}
e:
	g = *I(p.Add(a, v(u(l0))+40))
	if g != 0 {
		goto i
	}
	d = 0
	goto a
h:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if t != 1 {
		goto j
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	if w == 0 {
		goto b
	}
	goto e
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1690, 1))))
	if y != 1 {
		goto b
	}
	goto e
i:
	z = *I(p.Add(a, v(u(l0))+8))
	A = m.T0[g].(func(*base.Module, i) i)(m, z)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = base.B2i32(A != 0)
		goto a
	}
d:
	return 0
c:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if T != 1 {
		goto k
	}
	l = 0
	*I(p.Add(a, v(u(c))+12)) = l
	*B(p.Add(a, v(u(c))+16)) = b(l)
	U = *I(p.Add(a, u(c)))
	Fn9058(m, U)
	a = m.M
k:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto d
}
func Fn30241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aT
	e = l2 + 56
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 40
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 56
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn30270(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 32
	K = -1
	L = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 64
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn30270(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30270(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = O
		*I(p.Add(a, v(u(l2))+32)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+20)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = r
	*B(p.Add(a, v(u(l2))+20)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, v(u(l2))+32)) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn30271(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 32
	U = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn30268(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, u(l2)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+8))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn30268(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, u(l2)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+8))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, v(u(l2))+80)) = ah
	bb = *D(p.Add(a, v(u(l2))+136))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn30268(m, l1, 1)
	a = m.M
	aN = Fn30268(m, l1, w)
	a = m.M
	aO = Fn30268(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+88)) = X
	*I(p.Add(a, v(u(l2))+32)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = Z
	return
t:
	aP = Fn30268(m, l0, 0)
	a = m.M
	aQ = Fn30268(m, l0, t)
	a = m.M
	aR = Fn30268(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn31128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 104
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31189(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31189(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31189(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l == 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31190(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 104
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn30929(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn31170(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 8))) = an
	bl = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn31170(m, l1, Y)
	a = m.M
	aX = Fn31170(m, l1, w)
	a = m.M
	aY = Fn30929(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+144)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+40)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, v(u(l2))+40)) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+144)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn30929(m, l0, 0)
	a = m.M
	a0 = Fn30929(m, l0, t)
	a = m.M
	a1 = Fn31170(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn31498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn31489(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn31489(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn31489(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn31489(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn31735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a3
	e = l2 + 64
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 56
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 56
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn31293(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 40
	L = -1
	N = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 80
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn31293(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn31293(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
		*I(p.Add(a, v(u(l2))+40)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+28)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, v(u(l2))+40)) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn31294(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 40
	V = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn31170(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, v(u(l2))+8))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+16))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn31170(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, v(u(l2))+8))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+16))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, v(u(l2))+88)) = an
	bl = *D(p.Add(a, v(u(l2))+144))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn31170(m, l1, Y)
	a = m.M
	aX = Fn31170(m, l1, w)
	a = m.M
	aY = Fn31170(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+40)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+96)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+96)) = ab
	*I(p.Add(a, v(u(l2))+40)) = ab
	goto A
u:
	aZ = Fn31170(m, l0, 0)
	a = m.M
	a0 = Fn31170(m, l0, t)
	a = m.M
	a1 = Fn31170(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn32002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn31996(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn31996(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn31996(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn31996(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn32493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn32487(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn32487(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn32487(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn32487(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn32639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn32634(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn32634(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn32634(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn32634(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn33662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, c, e, k, aj, x, y, z, A, C, q, E, F, f, G, ak i
	var al, am, g, H, K, L, N, an, ao, ap, h, aq, ar, as, at, au i
	var l, O, av, r, P, n, Q, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, R, aH, aI, aJ, aK, aL, S, o, T, U, s, t, w, V i
	var W, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, ab i
	var aS, aT, ac, aU, aV, aW, aX, aY, aZ, a0, a1, a2 j
	var a3, a4, ad, a5, a6, ae, a7, a8, af, a9, ba, ag, ah, bb d
	_, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR
	ai = m.G0
	c = ai - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 4
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = aT
	e = l2 + 64
	k = 0
e:
	if k == 8 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch aj + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if k != 0 {
		goto i
	}
	C = 56
j:
	q = l3 + C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a0
	E = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = a1
	F = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = a2
b:
	e = e + 56
	k = k + 4
	goto e
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	am = Fn33315(m, l5)
	a = m.M
	g = Fn30039(m, l5, ak, al, am)
	a = m.M
	if f != 0-g {
		goto l
	}
	H = l2 + 40
	K = -1
	L = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g != K)*L)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(H+base.B2i32(g == K)*L)), 0, 4))) = 1
	return
f:
	m.G0 = c + 32
	goto k
g:
	z = 8
	aa = 16
	A = c + aa
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+z)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8))) = aX
	aY = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aZ
	goto b
h:
	x = 8
	ab = 16
	y = c + ab
	ac = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ac
	Fn29578(m, c+x)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 8))) = aU
	aV = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = aV
	aW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	goto b
i:
	C = 80
	goto j
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ap = Fn33315(m, l5)
	a = m.M
	h = Fn30039(m, l5, an, ao, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn33315(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	l = Fn30039(m, l5, ar, as, au)
	a = m.M
	if g&f != -1 {
		goto m
	}
	if h == 1 {
		O = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = O
		*I(p.Add(a, v(u(l2))+40)) = O
		av = 1
		*B(p.Add(a, v(u(l2))+28)) = b(av)
		return
	}
m:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = r
	*B(p.Add(a, v(u(l2))+28)) = b(r)
	if l == -1 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, v(u(l2))+40)) = P
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l5))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ay = *I(p.Add(a, v(u(l5))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn33316(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto p
	}
	S = n
q:
	o = S
d:
	T = l2 + 40
	U = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+o*U)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+(o^s)*U)), 0, 4))) = 2
	return
n:
	P = r
	goto o
c:
	if g != 0 {
		goto r
	}
	if f != h {
		goto s
	}
	t = 1
	w = 2
	V = Fn33199(m, l0, t)
	a = m.M
	a3 = *D(p.Add(a, v(u(l2))+8))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	ad = base.F64_sub(a3, a4)
	a5 = *D(p.Add(a, v(u(l2))+16))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	ae = base.F64_sub(a5, a6)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = base.F64_add(base.F64_mul(ad, ad), base.F64_mul(ae, ae))
	W = Fn33199(m, l1, w)
	a = m.M
	a7 = *D(p.Add(a, v(u(l2))+8))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	af = base.F64_sub(a7, a8)
	a9 = *D(p.Add(a, v(u(l2))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ag = base.F64_sub(a9, ba)
	ah = base.F64_add(base.F64_mul(af, af), base.F64_mul(ag, ag))
	*D(p.Add(a, v(u(l2))+88)) = ah
	bb = *D(p.Add(a, v(u(l2))+144))
	if base.F64_lt(bb, ah) == 0 {
		goto t
	}
	aM = Fn33199(m, l1, 1)
	a = m.M
	aN = Fn33199(m, l1, w)
	a = m.M
	aO = Fn33199(m, l0, t)
	a = m.M
u:
	X = 4
	*I(p.Add(a, v(u(l2))+96)) = X
	*I(p.Add(a, v(u(l2))+40)) = X
	return
p:
	S = n ^ 1
	goto q
r:
	*I(p.Add(a, v(u(l2))+24)) = 8
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	Y = 1
	if h == Y {
		goto v
	}
	Z = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Z
	return
t:
	aP = Fn33199(m, l0, 0)
	a = m.M
	aQ = Fn33199(m, l0, t)
	a = m.M
	aR = Fn33199(m, l1, w)
	a = m.M
	goto u
v:
	Z = 2
	goto w
}
func Fn34066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, z, A, k, b, C, E, g, F, l, n, G, H, K, L i
	var o, q, N, O, P, Q, e, R, S, r, T, s, c, t, U, V i
	var h, w, W d
	var X, f j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	h = *D(p.Add(a, v(u(l2))+48))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	k = l1 * 80
	b = A + k
	X = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = X
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = f
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+48)) = f
	*J(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+24)) = base.F64_abs(h)
	if y != 0 {
		goto b
	}
	w = h
c:
	*D(p.Add(a, v(u(b))+16)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = x
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g = E + k
	F = *I(p.Add(a, u(l2)))
	switch F {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	r = g + 32
	T = m.G0
	s = 16
	c = T - s
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	Fn33815(m, c+12)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = r
	Fn33816(m, c+8)
	a = m.M
	m.G0 = c + s
	W = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(W, d(0)) == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = U + 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = l1
h:
	return
b:
	w = base.F64_neg(h)
	goto c
a:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn33795(m, e, g+32, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	goto g
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = *I(p.Add(a, v(u(l2))+4))
	Q = Fn33797(m, O, P)
	a = m.M
	e = Q
	goto a
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	L = *I(p.Add(a, v(u(l2))+4))
	o = K + L*44
	q = *I(p.Add(a, v(u(l2))+8))
	if -1 < q {
		goto j
	}
	e = o + 4
	goto a
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < n) {
		e = l + 4
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	e = G + n*24
	goto a
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	e = N + q*24
	goto a
i:
	return
}
func Fn34560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, z, A, k, b, C, E, g, F, G, H, K, l, n, L i
	var o, q, N, O, P, Q, e, R, S, r, T, s, c, t, U, V i
	var h, w, W d
	var X, f j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	h = *D(p.Add(a, v(u(l2))+48))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	k = l1 * 80
	b = A + k
	X = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = X
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = f
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+48)) = f
	*J(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+24)) = base.F64_abs(h)
	if y != 0 {
		goto b
	}
	w = h
c:
	*D(p.Add(a, v(u(b))+16)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = x
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g = E + k
	F = *I(p.Add(a, u(l2)))
	switch F {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	r = g + 32
	T = m.G0
	s = 16
	c = T - s
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	Fn33815(m, c+12)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = r
	Fn33816(m, c+8)
	a = m.M
	m.G0 = c + s
	W = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(W, d(0)) == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = U + 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = l1
h:
	return
b:
	w = base.F64_neg(h)
	goto c
a:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn33795(m, e, g+32, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	goto g
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = *I(p.Add(a, v(u(l2))+4))
	Q = Fn33797(m, O, P)
	a = m.M
	e = Q
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, v(u(l2))+8))
	if -1 < q {
		goto j
	}
	e = o + 4
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = *I(p.Add(a, v(u(l2))+4))
	l = H + K*44
	n = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < n) {
		e = l + 4
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	e = L + n*24
	goto a
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	e = N + q*24
	goto a
i:
	return
}
func Fn34772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, w, x, y, z, c, A, k, B, C, e, D, l, E, F i
	var G, d, H, n, K, o, L, N, O, P, Q, R, S, T, U, f i
	var V, q, W, X, Y, g, Z, r, aa, ab, ac, h, ad, s, ae, af i
	var ag i
	var ah, ai j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = B, E, F, K, L, N, T, W, X, aa, ab, ae, af
	t = m.G0
	b = t - 16
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	switch y + -1 {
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
	case 5:
		goto h
	case 6:
		goto i
	default:
	}
b:
	m.G0 = b + 16
	return
h:
	h = Fn9012(m, 20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10844680
	s = 4
	ae = Fn34781(m, h+s, l1+s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	af = Fn34766(m, l0+4, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
g:
	g = Fn9012(m, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10844356
	r = 4
	aa = Fn34780(m, g+r, l1+r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	ab = Fn34766(m, l0+4, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	f = Fn9012(m, 20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10844076
	q = 4
	W = Fn31910(m, f+q, l1+q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	X = Fn34766(m, l0+4, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	P = Fn9012(m, 20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn34774(m, P, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = R
	T = Fn34766(m, l0+4, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	d = Fn9012(m, 44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10843676
	n = 4
	K = Fn31907(m, d+n, l1+n)
	a = m.M
	o = 28
	L = Fn34778(m, d+o, l1+o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	N = Fn34766(m, l0+4, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	e = Fn9012(m, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10842864
	l = 4
	E = Fn31910(m, e+l, l1+l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	F = Fn34766(m, l0+4, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	c = Fn9012(m, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	k = 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	B = Fn34766(m, l0+4, b+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return
}
func Fn34787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, w, x, y, z, c, A, k, B, C, e, D, l, E, F i
	var G, d, H, n, K, o, L, N, O, P, Q, R, S, T, U, f i
	var V, q, W, X, Y, g, Z, r, aa, ab, ac, h, ad, s, ae, af i
	var ag i
	var ah, ai j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = B, E, F, K, L, N, T, W, X, aa, ab, ae, af
	t = m.G0
	b = t - 16
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	switch y + -1 {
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
	case 5:
		goto h
	case 6:
		goto i
	default:
	}
b:
	m.G0 = b + 16
	return
h:
	h = Fn9012(m, 20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10844876
	s = 4
	ae = Fn34795(m, h+s, l1+s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	af = Fn34766(m, l0+4, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
g:
	g = Fn9012(m, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10844552
	r = 4
	aa = Fn34794(m, g+r, l1+r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	ab = Fn34766(m, l0+4, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	f = Fn9012(m, 20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10844232
	q = 4
	W = Fn33871(m, f+q, l1+q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	X = Fn34766(m, l0+4, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	P = Fn9012(m, 20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn34789(m, P, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = R
	T = Fn34766(m, l0+4, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	d = Fn9012(m, 44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10843832
	n = 4
	K = Fn33868(m, d+n, l1+n)
	a = m.M
	o = 28
	L = Fn34793(m, d+o, l1+o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	N = Fn34766(m, l0+4, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	e = Fn9012(m, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10843052
	l = 4
	E = Fn33871(m, e+l, l1+l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	F = Fn34766(m, l0+4, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	c = Fn9012(m, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841392
	k = 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	B = Fn34766(m, l0+4, b+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return
}
func Fn35548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, c, e, k, at, y, z, A, C, E, q, F, G, f, H, au i
	var av, aw, g, K, L, N, O, ax, ay, az, h, aA, aB, aC, aD, aE i
	var l, P, aF, r, Q, n, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, S, aR, aS, aT, aU, aV, T, o, U, V, s, t, w, W i
	var X, Y, aW, aX, aY, Z, aZ, a0, a1, aa, ab, x, ac, ad, ae, af i
	var ag, ah i
	var a2, a3, ai, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, aj, bf, bg, ak, bh, bi, al, bj, bk, am, an, bl, ao, ap d
	var aq, ar d
	as = m.G0
	c = as - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a3
	e = l2 + 56
	k = 0
f:
	if k == 8 {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+k)), 0, 4)))
	switch at + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if k != 0 {
		goto j
	}
	E = 40
k:
	q = l3 + E
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ba
	F = 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = bb
	G = 8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = bc
b:
	e = e + 56
	k = k + 4
	goto f
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aw = Fn35579(m, l5)
	a = m.M
	g = Fn29558(m, au, av, aw)
	a = m.M
	if f != 0-g {
		goto m
	}
	K = l2 + 32
	L = -1
	N = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g != L)*N)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(g == L)*N)), 0, 4))) = 1
	return
g:
	m.G0 = c + 32
	goto l
h:
	A = 8
	ag = 16
	C = c + ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8))) = a8
	a9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a9
	goto b
i:
	y = 8
	ah = 16
	z = c + ah
	ai = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ai
	Fn29578(m, c+y)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = a6
	goto b
j:
	E = 64
	goto k
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	az = Fn35579(m, l5)
	a = m.M
	h = Fn29558(m, ax, ay, az)
	a = m.M
	aA = *I(p.Add(a, v(u(l5))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn35579(m, l5)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	l = Fn29558(m, aB, aC, aE)
	a = m.M
	if g&f != -1 {
		goto n
	}
	if h == 1 {
		P = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = P
		*I(p.Add(a, v(u(l2))+32)) = P
		aF = 1
		*B(p.Add(a, v(u(l2))+20)) = b(aF)
		return
	}
n:
	if f != 1 {
		goto a
	}
	if g != 1 {
		goto a
	}
	if h != -1 {
		goto a
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = r
	*B(p.Add(a, v(u(l2))+20)) = b(r)
	if l == -1 {
		goto o
	}
	Q = 3
p:
	*I(p.Add(a, v(u(l2))+32)) = Q
	return
a:
	if f != g {
		goto c
	}
	if f != h {
		goto c
	}
	n = base.B2i32(h == 1) ^ base.B2i32(l != 0)
	if l*f != -1 {
		o = n
		goto d
	}
	R = *I(p.Add(a, v(u(l5))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aI = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = Fn29558(m, aG, aH, aJ)
	a = m.M
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn35580(m, l5)
	a = m.M
	aO = *I(p.Add(a, v(u(l5))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = Fn29558(m, aM, aN, aP)
	a = m.M
	if aK*aQ != 1 {
		o = n
		goto d
	}
	S = *I(p.Add(a, v(u(l5))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aT = *I(p.Add(a, v(u(l5))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aV = Fn29558(m, aR, aS, aU)
	a = m.M
	if aV*l == -1 {
		goto q
	}
	T = n
r:
	o = T
d:
	U = l2 + 32
	V = 56
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+o*V)), 0, 4))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(U+(o^s)*V)), 0, 4))) = 2
	return
o:
	Q = r
	goto p
c:
	if g != 0 {
		goto s
	}
	if f != h {
		goto t
	}
	t = 1
	w = 2
	W = Fn35445(m, l0, t)
	a = m.M
	bd = *D(p.Add(a, u(l2)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aj = base.F64_sub(bd, be)
	bf = *D(p.Add(a, v(u(l2))+8))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	ak = base.F64_sub(bf, bg)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = base.F64_add(base.F64_mul(aj, aj), base.F64_mul(ak, ak))
	X = Fn35445(m, l1, w)
	a = m.M
	bh = *D(p.Add(a, u(l2)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	al = base.F64_sub(bh, bi)
	bj = *D(p.Add(a, v(u(l2))+8))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	am = base.F64_sub(bj, bk)
	an = base.F64_add(base.F64_mul(al, al), base.F64_mul(am, am))
	*D(p.Add(a, v(u(l2))+80)) = an
	bl = *D(p.Add(a, v(u(l2))+136))
	if base.F64_lt(bl, an) == 0 {
		goto u
	}
	Y = 1
	aW = Fn35445(m, l1, Y)
	a = m.M
	aX = Fn35445(m, l1, w)
	a = m.M
	aY = Fn35445(m, l0, t)
	a = m.M
	ao = Fn30739(m, aW, aX, aY, l6)
	a = m.M
	ap = d(0)
	Z = base.F64_gt(ao, ap)
	if Z|base.F64_lt(ao, ap) != Y {
		goto e
	}
	x = Z
v:
	if x != 0 {
		goto w
	}
	ac = 1
x:
	*I(p.Add(a, v(u(l2))+32)) = ac
	if x != 0 {
		goto y
	}
	ad = 2
z:
	*I(p.Add(a, v(u(l2))+88)) = ad
A:
	return
q:
	T = n ^ 1
	goto r
s:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	ae = 1
	if h == ae {
		goto B
	}
	af = ae
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = af
	return
e:
	ab = 4
	*I(p.Add(a, v(u(l2))+88)) = ab
	*I(p.Add(a, v(u(l2))+32)) = ab
	goto A
u:
	aZ = Fn35445(m, l0, 0)
	a = m.M
	a0 = Fn35445(m, l0, t)
	a = m.M
	a1 = Fn35445(m, l1, w)
	a = m.M
	aq = Fn30739(m, aZ, a0, a1, l6)
	a = m.M
	ar = d(0)
	aa = base.F64_lt(aq, ar)
	if base.F64_gt(aq, ar)|aa == 1 {
		x = aa
		goto v
	}
	goto e
w:
	ac = 2
	goto x
y:
	ad = 1
	goto z
B:
	af = 2
	goto C
}
func Fn36212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn36207(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn36207(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn36207(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn36207(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn36303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn36298(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn36298(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn36298(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn36298(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn36344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn36339(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn36339(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn36339(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn36339(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn36386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn36381(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn36381(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn36381(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn36381(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn36477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn36472(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn36472(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn36472(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn36472(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn36518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, Y, Z, aa, ab, D, c, ac, l, b3, ad, b4, b5, ae, af i
	var ag, b6, ah, b7, b8, ai, b9, ca, aj, ak, al, am, an, E, ao, cb i
	var ap, aq, F, ar, as, cc, G, cd, ce, cf, at, y, au, av, aw, ax i
	var ay, r, az, aA, aB, f, aC, aD, g, aE, cg, aF, ch, ci, aG, aH i
	var aI, cj, aJ, ck, cl, aK, cm, cn, aL, aM, aN, aO, aP, H, aQ, co i
	var aR, aS, K, aT, aU, cp, L, cq, cr, cs, aV, z, aW, aX, aY, aZ i
	var a0, s, a1, a2, a3, n, a4, ct, A, N, d, O, P, Q, a5, cu i
	var a6, a7, a8, R, e, a9, o, cv, ba, cw, cx, bb, bc, bd, cy, be i
	var cz, cA, bf, cB, cC, bg, bh, bi, bj, bk, S, bl, cD, bm, bn, T i
	var bo, bp, cE, U, cF, cG, cH, bq, B, br, bs, bt, bu, bv, t, bw i
	var bx, by, h, bz, bA, k, bB, w, cI, bC, cJ, cK, bD, bE, bF, cL i
	var bG, cM, cN, bH, cO, cP, bI, bJ, bK, bL, bM, V, bN, cQ, bO, bP i
	var W, bQ, bR, cR, X, cS, cT, cU, bS, C, bT, bU, bV, bW, bX, x i
	var bY, bZ, b0, q, b1, cV i
	var cW, cX, cY, cZ, c0, c1 j
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	Y = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto e
	}
	Z = i(u(l2+-2) >> 1)
	if Z < Y {
		goto e
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	D = ab | aa
	c = l0 + D*20
	ac = ab + 2
	if l2 <= ac {
		g = c
		aE = D
		goto f
	}
	l = c + 20
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ad = 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	b5 = Fn29684(m, b3+ad, b4+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(l))+16))
	af = *I(p.Add(a, v(u(c))+16))
	if b5 != 0 {
		goto g
	}
	ag = 4
	b6 = Fn29683(m, af+ag, ae+ag)
	a = m.M
	f = b6
a:
	if f != 0 {
		goto h
	}
	aC = c
i:
	if f != 0 {
		goto j
	}
	aD = D
k:
	g = aC
	aE = aD
f:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aF = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ci = Fn29684(m, cg+aF, ch+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l3))+16))
	aH = *I(p.Add(a, v(u(g))+16))
	if ci != 0 {
		goto l
	}
	aI = 4
	cj = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	n = cj
b:
	if n != 0 {
		goto e
	}
	a4 = 16
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ct
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+a4)), 0, 8))) = cW
	cX = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cX
	N = l3
	O = g
	Q = aE
	A = N
	d = O
	P = Q
m:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cY
	a5 = 16
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+a5)), 0, 4))) = cu
	a6 = 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+a6)), 0, 8))) = cZ
	if Z < P {
		goto n
	}
	a7 = 1
	a8 = P << (uint(a7) % 32)
	R = a8 | a7
	e = l0 + R*20
	a9 = a8 + 2
	if l2 <= a9 {
		k = e
		bB = R
		goto o
	}
	o = e + 20
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ba = 4
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cx = Fn29684(m, cv+ba, cw+ba)
	a = m.M
	bb = *I(p.Add(a, v(u(o))+16))
	bc = *I(p.Add(a, v(u(e))+16))
	if cx != 0 {
		goto p
	}
	bd = 4
	cy = Fn29683(m, bc+bd, bb+bd)
	a = m.M
	h = cy
c:
	if h != 0 {
		goto q
	}
	bz = e
r:
	if h != 0 {
		goto s
	}
	bA = R
t:
	k = bz
	bB = bA
o:
	w = b + 8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bC = 4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cK = Fn29684(m, cI+bC, cJ+bC)
	a = m.M
	bD = *I(p.Add(a, v(u(w))+16))
	bE = *I(p.Add(a, v(u(k))+16))
	if cK != 0 {
		goto u
	}
	bF = 4
	cL = Fn29683(m, bE+bF, bD+bF)
	a = m.M
	q = cL
d:
	if q == 0 {
		N = d
		O = k
		Q = bB
		A = N
		d = O
		P = Q
		goto m
	}
n:
	c0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(d))) = c0
	b1 = 16
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+b1)), 0, 4))) = cV
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = c1
e:
	m.G0 = b + 32
	return
g:
	ah = 24
	b7 = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if b7 == 0 {
		b8 = *I(p.Add(a, v(u(c))+16))
		ai = 24
		b9 = *I(p.Add(a, v(u(l))+16))
		ca = Fn29606(m, b8+ai, b9+ai)
		a = m.M
		f = ca
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(l)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	E = 2
	ao = 1073741820
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(E)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	F = cb + an&ap*aq
	ar = *I(p.Add(a, u(c)))
	as = am + ar
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(E)%32))&ao)), 0, 4)))
	G = cc + as&ap*aq
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if cd != E {
		goto v
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ce == 2 {
		cf = Fn36513(m, l1, c, l)
		a = m.M
		f = cf
		goto a
	}
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	av = base.B2i32(at == y) & base.B2i32(au == y)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	ay = base.B2i32(aw != y) | base.B2i32(ax != y)
	if ay != 0 {
		goto w
	}
	if av == 0 {
		f = 1
		goto a
	}
w:
	if ay&av != 0 {
		f = 0
		goto a
	}
	r = 1
	az = base.B2i32(at == r) & base.B2i32(au == r)
	aA = base.B2i32(aw != r) | base.B2i32(ax != r)
	if aA != 0 {
		goto x
	}
	if az == 0 {
		aB = r
		goto y
	}
x:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
y:
	f = aB
	goto a
h:
	aC = l
	goto i
j:
	aD = ac
	goto k
l:
	aJ = 24
	ck = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if ck == 0 {
		cl = *I(p.Add(a, v(u(g))+16))
		aK = 24
		cm = *I(p.Add(a, v(u(l3))+16))
		cn = Fn29606(m, cl+aK, cm+aK)
		a = m.M
		n = cn
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aP = aN + aO
	H = 2
	aQ = 1073741820
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aP)>>(uint(H)%32))&aQ)), 0, 4)))
	aR = 15
	aS = 248
	K = co + aP&aR*aS
	aT = *I(p.Add(a, u(g)))
	aU = aO + aT
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(aU)>>(uint(H)%32))&aQ)), 0, 4)))
	L = cp + aU&aR*aS
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cq != H {
		goto z
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if cr == 2 {
		cs = Fn36513(m, l1, g, l3)
		a = m.M
		n = cs
		goto b
	}
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	z = 3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	aX = base.B2i32(aV == z) & base.B2i32(aW == z)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	a0 = base.B2i32(aY != z) | base.B2i32(aZ != z)
	if a0 != 0 {
		goto A
	}
	if aX == 0 {
		n = 1
		goto b
	}
A:
	if a0&aX != 0 {
		n = 0
		goto b
	}
	s = 1
	a1 = base.B2i32(aV == s) & base.B2i32(aW == s)
	a2 = base.B2i32(aY != s) | base.B2i32(aZ != s)
	if a2 != 0 {
		goto B
	}
	if a1 == 0 {
		a3 = s
		goto C
	}
B:
	a3 = base.B2i32(u(aT) < u(aN)) & (a2&a1 ^ 1)
C:
	n = a3
	goto b
p:
	be = 24
	cz = Fn29687(m, bc+be, bb+be)
	a = m.M
	if cz == 0 {
		cA = *I(p.Add(a, v(u(e))+16))
		bf = 24
		cB = *I(p.Add(a, v(u(o))+16))
		cC = Fn29606(m, cA+bf, cB+bf)
		a = m.M
		h = cC
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bk = bi + bj
	S = 2
	bl = 1073741820
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bk)>>(uint(S)%32))&bl)), 0, 4)))
	bm = 15
	bn = 248
	T = cD + bk&bm*bn
	bo = *I(p.Add(a, u(e)))
	bp = bj + bo
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bp)>>(uint(S)%32))&bl)), 0, 4)))
	U = cE + bp&bm*bn
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	if cF != S {
		goto D
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if cG == 2 {
		cH = Fn36513(m, l1, e, o)
		a = m.M
		h = cH
		goto c
	}
D:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	B = 3
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	bs = base.B2i32(bq == B) & base.B2i32(br == B)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 144, 4)))
	bv = base.B2i32(bt != B) | base.B2i32(bu != B)
	if bv != 0 {
		goto E
	}
	if bs == 0 {
		h = 1
		goto c
	}
E:
	if bv&bs != 0 {
		h = 0
		goto c
	}
	t = 1
	bw = base.B2i32(bq == t) & base.B2i32(br == t)
	bx = base.B2i32(bt != t) | base.B2i32(bu != t)
	if bx != 0 {
		goto F
	}
	if bw == 0 {
		by = t
		goto G
	}
F:
	by = base.B2i32(u(bo) < u(bi)) & (bx&bw ^ 1)
G:
	h = by
	goto c
q:
	bz = o
	goto r
s:
	bA = a9
	goto t
u:
	bG = 24
	cM = Fn29687(m, bE+bG, bD+bG)
	a = m.M
	if cM == 0 {
		cN = *I(p.Add(a, v(u(k))+16))
		bH = 24
		cO = *I(p.Add(a, v(u(w))+16))
		cP = Fn29606(m, cN+bH, cO+bH)
		a = m.M
		q = cP
		goto d
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bK = *I(p.Add(a, u(w)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 16, 4)))
	bM = bK + bL
	V = 2
	bN = 1073741820
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bM)>>(uint(V)%32))&bN)), 0, 4)))
	bO = 15
	bP = 248
	W = cQ + bM&bO*bP
	bQ = *I(p.Add(a, u(k)))
	bR = bL + bQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+i(u(bR)>>(uint(V)%32))&bN)), 0, 4)))
	X = cR + bR&bO*bP
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if cS != V {
		goto H
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	if cT == 2 {
		cU = Fn36513(m, l1, k, w)
		a = m.M
		q = cU
		goto d
	}
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	C = 3
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	bU = base.B2i32(bS == C) & base.B2i32(bT == C)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	bX = base.B2i32(bV != C) | base.B2i32(bW != C)
	if bX != 0 {
		goto I
	}
	if bU == 0 {
		q = 1
		goto d
	}
I:
	if bX&bU != 0 {
		q = 0
		goto d
	}
	x = 1
	bY = base.B2i32(bS == x) & base.B2i32(bT == x)
	bZ = base.B2i32(bV != x) | base.B2i32(bW != x)
	if bZ != 0 {
		goto J
	}
	if bY == 0 {
		b0 = x
		goto K
	}
J:
	b0 = base.B2i32(u(bQ) < u(bK)) & (bZ&bY ^ 1)
K:
	q = b0
	goto d
}
func Fn36685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, r, s, h, t, w, x, y, z, A, C, j, D, E, k i
	var F, l, f, G, H, J, K, n, L, o, g, N, e, O, P, Q i
	var R, S, c i
	q = m.G0
	d = q - 16
	m.G0 = d
	r = Fn12002(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = 1
		goto b
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(h)
	t = Fn36686(m, l0, l1, 0, h, 255)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = h
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = Fn36687(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = 13983
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(C) < 2 {
		goto d
	}
	j = 1
	D = Fn36686(m, l0, l1, j, 2, 8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = j
		goto b
	}
	k = 111883
	F = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	if 15 < u(f) {
		goto e
	}
	if i(1)<<(uint(f)%32)&846 != 0 {
		goto f
	}
	if f == 15 {
		goto g
	}
e:
	if 2 <= u(f+-253) {
		e = k
		goto c
	}
g:
	G = *I(p.Add(a, v(u(l))+44))
	if G == 15060140 {
		e = k
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+128))
	if u(H) < 3 {
		goto d
	}
	J = Fn36686(m, l0, l1, 2, 3, 8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		c = j
		goto b
	}
	n = 125390
	L = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 98, 1))))
	if 15 < u(g) {
		goto h
	}
	if i(1)<<(uint(g)%32)&846 != 0 {
		goto d
	}
	if g == 15 {
		goto i
	}
h:
	if 2 <= u(g+-253) {
		e = n
		goto c
	}
i:
	N = *I(p.Add(a, v(u(o))+44))
	if N != 15060140 {
		c = 0
		goto b
	}
	e = n
c:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 664, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = Q
	*I(p.Add(a, u(d))) = e
	Fn52178(m, 3064, 0, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = d + 16
	return c
a:
	return 0
d:
	c = 0
	goto b
}
func Fn37060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, n, k, g, E, F, G, H, K, ao, ap, aq, ar, L, as, b i
	var o, e, q, r, s, N, O, P, Q, R, c, at, l, t, S, w i
	var au, av, h, T, U, V, W, X, Y, aw, ax, ay, az, aA, aB, aC i
	var Z, aa, f i
	var ab, aD, x, aE, y, ac, aF, ad, aG, ae, af, aH, z, aI, A, ag d
	var aJ, ah, aK, ai, aj, aL, B, aM, C, ak, aN, al, aO, am d
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 j
	_, _, _, _ = au, aw, az, aB
	an = m.G0
	n = an - 32
	m.G0 = n
	k = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		f = k
		goto b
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
	L = l0 + 64
	Fn37058(m, l0, l0+32, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = l0 + 96
	q = L
	s = 0
	b = o
	e = q
	r = s
h:
	if b == l1 {
		f = 1
		goto b
	}
	af = d(0)
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = aT | 2199023255552
	N = *I(p.Add(a, v(u(b))+8))
	if N == 0 {
		z = af
		goto i
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	z = aH
i:
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = aU | 2199023255552
	O = *I(p.Add(a, v(u(e))+8))
	if O == 0 {
		A = af
		goto j
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	A = aI
j:
	if base.F64_ne(z, A) != 0 {
		goto k
	}
	aV = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = aV | 2199023255552
	ag = d(0)
	P = *I(p.Add(a, v(u(b))+8))
	if P == 0 {
		ah = ag
		goto l
	}
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ah = aJ
l:
	aW = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = aW | 2199023255552
	Q = *I(p.Add(a, v(u(e))+8))
	if Q == 0 {
		ai = ag
		goto m
	}
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ai = aK
m:
	R = base.F64_lt(ah, ai)
n:
	if R == 0 {
		aa = r
		goto o
	}
	c = Fn23507(m, n, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = e
	w = b
	l = t
	S = w
p:
	au = Fn23509(m, S, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if l != l0 {
		goto q
	}
	Y = l0
r:
	aw = Fn23509(m, Y, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	aB = Fn23508(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = r + 1
	if Z == 8 {
		goto s
	}
	aa = Z
o:
	o = b + 32
	q = b
	s = aa
	b = o
	e = q
	r = s
	goto h
b:
	m.G0 = n + 32
	return f
g:
	Fn37057(m, l0, l0+32, l0+64, l0+96, l1+-32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = k
	goto b
f:
	Fn37056(m, l0, l0+32, l0+64, l1+-32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = k
	goto b
e:
	Fn37058(m, l0, l0+32, l1+-32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = k
	goto b
d:
	g = l1 + -32
	ab = d(0)
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = aP | 2199023255552
	E = *I(p.Add(a, v(u(g))+8))
	if E == 0 {
		x = ab
		goto t
	}
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	x = aD
t:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aQ | 2199023255552
	F = *I(p.Add(a, v(u(l0))+8))
	if F == 0 {
		y = ab
		goto u
	}
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	y = aE
u:
	if base.F64_ne(x, y) != 0 {
		goto v
	}
	aR = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = aR | 2199023255552
	ac = d(0)
	G = *I(p.Add(a, v(u(g))+8))
	if G == 0 {
		ad = ac
		goto w
	}
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ad = aF
w:
	aS = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = aS | 2199023255552
	H = *I(p.Add(a, v(u(l0))+8))
	if H == 0 {
		ae = ac
		goto x
	}
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ae = aG
x:
	K = base.F64_lt(ad, ae)
y:
	if K == 0 {
		f = k
		goto b
	}
	Fn37046(m, l0, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = k
	goto b
v:
	K = base.F64_lt(x, y)
	goto y
a:
	return 0
s:
	f = base.B2i32(b+32 == l1)
	goto b
k:
	R = base.F64_lt(z, A)
	goto n
c:
	ay = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	az = Fn23508(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
q:
	h = l + -32
	aj = d(0)
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = aX | 2199023255552
	T = *I(p.Add(a, v(u(c))+8))
	if T == 0 {
		B = aj
		goto z
	}
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	B = aL
z:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = aY | 2199023255552
	U = *I(p.Add(a, v(u(h))+8))
	if U == 0 {
		C = aj
		goto A
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	C = aM
A:
	if base.F64_ne(B, C) != 0 {
		goto B
	}
	aZ = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aZ | 2199023255552
	ak = d(0)
	V = *I(p.Add(a, v(u(c))+8))
	if V == 0 {
		al = ak
		goto C
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	al = aN
C:
	a0 = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = a0 | 2199023255552
	W = *I(p.Add(a, v(u(h))+8))
	if W == 0 {
		am = ak
		goto D
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	am = aO
D:
	X = base.F64_lt(al, am)
E:
	if X != 0 {
		t = h
		w = l
		l = t
		S = w
		goto p
	}
	Y = l
	goto r
B:
	X = base.F64_lt(B, C)
	goto E
}
func Fn39982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, s, t, w, x, g, d, y, z, A, B, C, h, D, U i
	var E, V, e, k, c, l, n, o, F, W, G, H, K, q, f, L i
	var N, O, P, Q, r, R, X, S, Y i
	var Z, aa, ab, ac, ad, ae j
	T = m.G0
	b = T - 32
	m.G0 = b
	s = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto a
	}
	t = i(u(l2+-2) >> 1)
	if t < s {
		goto a
	}
	w = 1
	x = s << (uint(w) % 32)
	g = x | w
	d = l0 + g*20
	y = x + 2
	if l2 <= y {
		h = d
		D = g
		goto b
	}
	z = d + 20
	A = Fn39979(m, l1, d, z)
	a = m.M
	if A != 0 {
		goto c
	}
	B = d
d:
	if A != 0 {
		goto e
	}
	C = g
f:
	h = B
	D = C
b:
	U = Fn39979(m, l1, h, l3)
	a = m.M
	if U != 0 {
		goto a
	}
	E = 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = V
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aa
	k = l3
	l = h
	o = D
	e = k
	c = l
	n = o
g:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ab
	F = 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 4))) = W
	G = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ac
	if t < n {
		goto h
	}
	H = 1
	K = n << (uint(H) % 32)
	q = K | H
	f = l0 + q*20
	L = K + 2
	if l2 <= L {
		r = f
		R = q
		goto i
	}
	N = f + 20
	O = Fn39979(m, l1, f, N)
	a = m.M
	if O != 0 {
		goto j
	}
	P = f
k:
	if O != 0 {
		goto l
	}
	Q = q
m:
	r = P
	R = Q
i:
	X = Fn39979(m, l1, r, b+8)
	a = m.M
	if X == 0 {
		k = c
		l = r
		o = R
		e = k
		c = l
		n = o
		goto g
	}
h:
	ad = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = ad
	S = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 4))) = Y
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ae
a:
	m.G0 = b + 32
	return
c:
	B = z
	goto d
e:
	C = y
	goto f
j:
	P = N
	goto k
l:
	Q = L
	goto m
}
func Fn40237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, s, t, w, x, g, d, y, z, A, B, C, h, D, U i
	var E, V, e, k, c, l, n, o, F, W, G, H, K, q, f, L i
	var N, O, P, Q, r, R, X, S, Y i
	var Z, aa, ab, ac, ad, ae j
	T = m.G0
	b = T - 32
	m.G0 = b
	s = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto a
	}
	t = i(u(l2+-2) >> 1)
	if t < s {
		goto a
	}
	w = 1
	x = s << (uint(w) % 32)
	g = x | w
	d = l0 + g*20
	y = x + 2
	if l2 <= y {
		h = d
		D = g
		goto b
	}
	z = d + 20
	A = Fn40234(m, l1, d, z)
	a = m.M
	if A != 0 {
		goto c
	}
	B = d
d:
	if A != 0 {
		goto e
	}
	C = g
f:
	h = B
	D = C
b:
	U = Fn40234(m, l1, h, l3)
	a = m.M
	if U != 0 {
		goto a
	}
	E = 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = V
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aa
	k = l3
	l = h
	o = D
	e = k
	c = l
	n = o
g:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ab
	F = 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 4))) = W
	G = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ac
	if t < n {
		goto h
	}
	H = 1
	K = n << (uint(H) % 32)
	q = K | H
	f = l0 + q*20
	L = K + 2
	if l2 <= L {
		r = f
		R = q
		goto i
	}
	N = f + 20
	O = Fn40234(m, l1, f, N)
	a = m.M
	if O != 0 {
		goto j
	}
	P = f
k:
	if O != 0 {
		goto l
	}
	Q = q
m:
	r = P
	R = Q
i:
	X = Fn40234(m, l1, r, b+8)
	a = m.M
	if X == 0 {
		k = c
		l = r
		o = R
		e = k
		c = l
		n = o
		goto g
	}
h:
	ad = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = ad
	S = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 4))) = Y
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ae
a:
	m.G0 = b + 32
	return
c:
	B = z
	goto d
e:
	C = y
	goto f
j:
	P = N
	goto k
l:
	Q = L
	goto m
}
func Fn40611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, k, l, n, d, o, D, f, E, F, G, H, K, L, N, q i
	var O, P, Q, R, c, b, r, s, S, T, U, g, V, W, X, Y i
	var Z, e, aa, t, w, x, ab, y, z, ac, A, C i
	var ad, ae, af, ag, ah, ai, aj, ak j
	_, _, _ = aa, ab, ac
	h = Fn29606(m, l2+64, l2+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 6
	k = l2 + h<<4
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(l1))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = ae
	l = 72
	n = 56
	d = l2 + h*n
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = ak
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 81, 1))))
	if D != 1 {
		goto c
	}
	f = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, v(u(o))+60))
	if F <= E+1 {
		c = f
		b = f
		r = f
		goto d
	}
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	K = Fn40618(m, l3)
	a = m.M
	L = Fn40617(m, l3)
	a = m.M
	N = Fn29558(m, H, K, L)
	a = m.M
	q = *I(p.Add(a, v(u(l3))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Q = Fn40617(m, l3)
	a = m.M
	R = Fn29558(m, O, P, Q)
	a = m.M
	c = R
	b = N
	r = 1
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	U = Fn40618(m, l3)
	a = m.M
	g = Fn29558(m, S, T, U)
	a = m.M
	if r == 0 {
		goto a
	}
	if c != g {
		goto a
	}
	V = *I(p.Add(a, v(u(l3))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = Fn40617(m, l3)
	a = m.M
	Y = Fn40618(m, l3)
	a = m.M
	Z = Fn29558(m, W, X, Y)
	a = m.M
	if Z*b != -1 {
		goto a
	}
	e = 1
	aa = base.B2i32(b == e)
	if b == e {
		goto e
	}
	t = e
f:
	*I(p.Add(a, v(u(l1))+96)) = t
	if b == e {
		goto g
	}
	w = 2
h:
	*I(p.Add(a, v(u(l1))+32)) = w
	return
a:
	if b != 0 {
		goto b
	}
	if c != g {
		goto b
	}
	x = 4
	*I(p.Add(a, v(u(l1))+96)) = x
	*I(p.Add(a, v(u(l1))+32)) = x
	return
e:
	t = 2
	goto f
g:
	w = 1
	goto h
b:
	if g*c == -1 {
		goto i
	}
	ab = base.B2i32(b == -1)
	if b == -1 {
		goto j
	}
	y = 2
k:
	*I(p.Add(a, v(u(l1))+96)) = y
	if b == -1 {
		goto l
	}
	z = 1
m:
	*I(p.Add(a, v(u(l1))+32)) = z
	return
i:
	ac = base.B2i32(c == -1)
	if c == -1 {
		goto n
	}
	A = 2
o:
	*I(p.Add(a, v(u(l1))+96)) = A
	if c == -1 {
		goto p
	}
	C = 1
q:
	*I(p.Add(a, v(u(l1))+32)) = C
	return
j:
	y = 1
	goto k
l:
	z = 2
	goto m
n:
	A = 1
	goto o
p:
	C = 2
	goto q
}
func Fn40765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, k, c, l, n, o, q, r, e, f, g, s, t, h, w i
	var x, E, F i
	var G, H, y, z, K, L, A, B d
	var N, O j
	C = m.G0
	b = C - 320
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 4))) = l0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, v(u(b))+256)) = G
	c = 10841392
	*I(p.Add(a, v(u(b))+272)) = c
	*I(p.Add(a, v(u(b))+248)) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, v(u(b))+280)) = H
	y = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(b))+264)) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, v(u(b))+288)) = z
	*I(p.Add(a, v(u(b))+240)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(b))+200)) = K
	*I(p.Add(a, v(u(b))+216)) = c
	*I(p.Add(a, v(u(b))+192)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(b))+224)) = L
	A = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(b))+208)) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, v(u(b))+232)) = B
	q = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = O
	r = b + 248
	e = b + 272
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = e
	*I(p.Add(a, v(u(b))+312)) = r
	f = b + 216
	*I(p.Add(a, v(u(b))+308)) = f
	*I(p.Add(a, v(u(b))+304)) = b + 192
	g = base.F64_gt(y, z)
	if g != 0 {
		s = e
	} else {
		s = r
	}
	if g != 0 {
		t = b + 248
	} else {
		t = e
	}
	h = base.F64_gt(A, B)
	if h != 0 {
		w = f
	} else {
		w = b + 192
	}
	if h != 0 {
		x = b + 192
	} else {
		x = f
	}
	Fn40766(m, b+24, b+q, b+312, b+304, s, t, w, x, g, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return 0
	}
	F = *I(p.Add(a, v(u(b))+24))
	m.G0 = b + 320
	return base.B2i32(F == 0)
}
func Fn40861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, k, l, n, d, o, D, f, E, F, G, H, K, L, N, q i
	var O, P, Q, R, c, b, r, s, S, T, U, g, V, W, X, Y i
	var Z, e, aa, t, w, x, ab, y, z, ac, A, C i
	var ad, ae, af, ag, ah, ai, aj, ak j
	_, _, _ = aa, ab, ac
	h = Fn29606(m, l2+64, l2+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 6
	k = l2 + h<<4
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(l1))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = ae
	l = 72
	n = 56
	d = l2 + h*n
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+136)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+128)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = ak
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 81, 1))))
	if D != 1 {
		goto c
	}
	f = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, v(u(o))+60))
	if F <= E+1 {
		c = f
		b = f
		r = f
		goto d
	}
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	K = Fn40868(m, l3)
	a = m.M
	L = Fn40867(m, l3)
	a = m.M
	N = Fn40738(m, l3, H, K, L)
	a = m.M
	q = *I(p.Add(a, v(u(l3))+16))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Q = Fn40867(m, l3)
	a = m.M
	R = Fn40738(m, l3, O, P, Q)
	a = m.M
	c = R
	b = N
	r = 1
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	U = Fn40868(m, l3)
	a = m.M
	g = Fn40738(m, l3, S, T, U)
	a = m.M
	if r == 0 {
		goto a
	}
	if c != g {
		goto a
	}
	V = *I(p.Add(a, v(u(l3))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = Fn40867(m, l3)
	a = m.M
	Y = Fn40868(m, l3)
	a = m.M
	Z = Fn40738(m, l3, W, X, Y)
	a = m.M
	if Z*b != -1 {
		goto a
	}
	e = 1
	aa = base.B2i32(b == e)
	if b == e {
		goto e
	}
	t = e
f:
	*I(p.Add(a, v(u(l1))+96)) = t
	if b == e {
		goto g
	}
	w = 2
h:
	*I(p.Add(a, v(u(l1))+32)) = w
	return
a:
	if b != 0 {
		goto b
	}
	if c != g {
		goto b
	}
	x = 4
	*I(p.Add(a, v(u(l1))+96)) = x
	*I(p.Add(a, v(u(l1))+32)) = x
	return
e:
	t = 2
	goto f
g:
	w = 1
	goto h
b:
	if g*c == -1 {
		goto i
	}
	ab = base.B2i32(b == -1)
	if b == -1 {
		goto j
	}
	y = 2
k:
	*I(p.Add(a, v(u(l1))+96)) = y
	if b == -1 {
		goto l
	}
	z = 1
m:
	*I(p.Add(a, v(u(l1))+32)) = z
	return
i:
	ac = base.B2i32(c == -1)
	if c == -1 {
		goto n
	}
	A = 2
o:
	*I(p.Add(a, v(u(l1))+96)) = A
	if c == -1 {
		goto p
	}
	C = 1
q:
	*I(p.Add(a, v(u(l1))+32)) = C
	return
j:
	y = 1
	goto k
l:
	z = 2
	goto m
n:
	A = 1
	goto o
p:
	C = 2
	goto q
}
func Fn41666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, s, t, w, x, g, d, y, z, A, B, C, h, D, U i
	var E, V, e, k, c, l, n, o, F, W, G, H, K, q, f, L i
	var N, O, P, Q, r, R, X, S, Y i
	var Z, aa, ab, ac, ad, ae j
	T = m.G0
	b = T - 32
	m.G0 = b
	s = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto a
	}
	t = i(u(l2+-2) >> 1)
	if t < s {
		goto a
	}
	w = 1
	x = s << (uint(w) % 32)
	g = x | w
	d = l0 + g*20
	y = x + 2
	if l2 <= y {
		h = d
		D = g
		goto b
	}
	z = d + 20
	A = Fn41663(m, l1, d, z)
	a = m.M
	if A != 0 {
		goto c
	}
	B = d
d:
	if A != 0 {
		goto e
	}
	C = g
f:
	h = B
	D = C
b:
	U = Fn41663(m, l1, h, l3)
	a = m.M
	if U != 0 {
		goto a
	}
	E = 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = V
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aa
	k = l3
	l = h
	o = D
	e = k
	c = l
	n = o
g:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ab
	F = 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 4))) = W
	G = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ac
	if t < n {
		goto h
	}
	H = 1
	K = n << (uint(H) % 32)
	q = K | H
	f = l0 + q*20
	L = K + 2
	if l2 <= L {
		r = f
		R = q
		goto i
	}
	N = f + 20
	O = Fn41663(m, l1, f, N)
	a = m.M
	if O != 0 {
		goto j
	}
	P = f
k:
	if O != 0 {
		goto l
	}
	Q = q
m:
	r = P
	R = Q
i:
	X = Fn41663(m, l1, r, b+8)
	a = m.M
	if X == 0 {
		k = c
		l = r
		o = R
		e = k
		c = l
		n = o
		goto g
	}
h:
	ad = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = ad
	S = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 4))) = Y
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ae
a:
	m.G0 = b + 32
	return
c:
	B = z
	goto d
e:
	C = y
	goto f
j:
	P = N
	goto k
l:
	Q = L
	goto m
}
func Fn41755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, s, t, w, x, g, d, y, z, A, B, C, h, D, U i
	var E, V, e, k, c, l, n, o, F, W, G, H, K, q, f, L i
	var N, O, P, Q, r, R, X, S, Y i
	var Z, aa, ab, ac, ad, ae j
	T = m.G0
	b = T - 32
	m.G0 = b
	s = base.I32_div_s(l3-l0, i(20))
	if l2 < 2 {
		goto a
	}
	t = i(u(l2+-2) >> 1)
	if t < s {
		goto a
	}
	w = 1
	x = s << (uint(w) % 32)
	g = x | w
	d = l0 + g*20
	y = x + 2
	if l2 <= y {
		h = d
		D = g
		goto b
	}
	z = d + 20
	A = Fn41752(m, l1, d, z)
	a = m.M
	if A != 0 {
		goto c
	}
	B = d
d:
	if A != 0 {
		goto e
	}
	C = g
f:
	h = B
	D = C
b:
	U = Fn41752(m, l1, h, l3)
	a = m.M
	if U != 0 {
		goto a
	}
	E = 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = V
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aa
	k = l3
	l = h
	o = D
	e = k
	c = l
	n = o
g:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ab
	F = 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 4))) = W
	G = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ac
	if t < n {
		goto h
	}
	H = 1
	K = n << (uint(H) % 32)
	q = K | H
	f = l0 + q*20
	L = K + 2
	if l2 <= L {
		r = f
		R = q
		goto i
	}
	N = f + 20
	O = Fn41752(m, l1, f, N)
	a = m.M
	if O != 0 {
		goto j
	}
	P = f
k:
	if O != 0 {
		goto l
	}
	Q = q
m:
	r = P
	R = Q
i:
	X = Fn41752(m, l1, r, b+8)
	a = m.M
	if X == 0 {
		k = c
		l = r
		o = R
		e = k
		c = l
		n = o
		goto g
	}
h:
	ad = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = ad
	S = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 4))) = Y
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ae
a:
	m.G0 = b + 32
	return
c:
	B = z
	goto d
e:
	C = y
	goto f
j:
	P = N
	goto k
l:
	Q = L
	goto m
}
func Fn41825(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var R, S, T, U, V, W, X, Y, Z, K, L, N, aa, ab, l, C i
	var ac, ad, n, E, ae, af, o, F, ag, ah, q, G, ai, H i
	var r, O, b, I, aj, ak, s, t, al, am, an, ao, e, ap, aq, w d
	var x, ar, as, at, au, f, c, av, y, z, aw, ax, ay, az, g, P d
	var Q, aA, A, B, aB, aC, aD, aE, h, aF d
	R = base.AtomicLoad32_8u(m, i(0), i(18369936))
	if R&1 != 0 {
		goto f
	}
	S = Fn8947(m, 18369936)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if S == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18369928, 8))) = 4614256656552045848
	Fn8949(m, 18369936)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
f:
	V = base.AtomicLoad32_8u(m, i(0), i(18369952))
	if V&1 != 0 {
		goto g
	}
	W = Fn8947(m, 18369952)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	if W == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18369944, 8))) = 4609753056924675352
	Fn8949(m, 18369952)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
g:
	Z = 0
	r = *D(p.Add(a, base.MemoryEA(m, 0, 18369944, 8)))
	O = base.F64_neg(r)
	K = base.F64_lt(l2, O)
	if K == Z {
		goto j
	}
	if base.F64_gt(l2, base.F64_mul(r, d(-1.001))) != 0 {
		b = O
		goto h
	}
j:
	L = base.F64_gt(l2, r)
	if L == 0 {
		goto k
	}
	if base.F64_lt(l2, base.F64_mul(r, d(1.001))) != 0 {
		b = r
		goto h
	}
k:
	N = 1
	if K != 0 {
		H = N
		goto i
	}
	if L != 0 {
		H = N
		goto i
	}
	b = l2
h:
	aa = 0
	I = *D(p.Add(a, k[11]))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	ab = m.G0
	l = ab - 16
	m.G0 = l
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto l
	}
	if u(C) < 1045430272 {
		e = b
		goto a
	}
	ak = Fn11985(m, b, d(0), 0)
	a = m.M
	e = ak
a:
	m.G0 = l + 16
	ap = *D(p.Add(a, u(l0)))
	ad = m.G0
	n = ad - 16
	m.G0 = n
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto m
	}
	if u(E) < 1044816030 {
		f = d(1)
		goto b
	}
	aq = Fn11982(m, b, d(0))
	a = m.M
	f = aq
b:
	m.G0 = n + 16
	if base.F64_gt(l1, I) != 0 {
		goto n
	}
	c = l1
o:
	af = m.G0
	o = af - 16
	m.G0 = o
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto p
	}
	if u(F) < 1044816030 {
		g = d(1)
		goto c
	}
	av = Fn11982(m, c, d(0))
	a = m.M
	g = av
c:
	m.G0 = o + 16
	P = base.F64_div(ap, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(aj, base.F64_mul(e, e)))))
	Q = base.F64_mul(f, base.F64_add(l3, P))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, Q)
	ah = m.G0
	q = ah - 16
	m.G0 = q
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto q
	}
	if u(G) < 1045430272 {
		h = c
		goto d
	}
	aA = Fn11985(m, c, d(0), 0)
	a = m.M
	h = aA
d:
	m.G0 = q + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(h, Q)
	aF = *D(p.Add(a, v(u(l0))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = base.F64_mul(e, base.F64_add(base.F64_mul(P, base.F64_sub(d(1), aF)), l3))
	H = aa
i:
	return H
e:
	return 0
l:
	if !(u(C) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	ac = Fn11984(m, b, l)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	t = *D(p.Add(a, u(l)))
	switch ac & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	al = Fn11985(m, t, s, 1)
	a = m.M
	e = al
	goto a
t:
	ao = Fn11982(m, t, s)
	a = m.M
	e = base.F64_neg(ao)
	goto a
s:
	an = Fn11985(m, t, s, 1)
	a = m.M
	e = base.F64_neg(an)
	goto a
r:
	am = Fn11982(m, t, s)
	a = m.M
	e = am
	goto a
m:
	if !(u(E) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	ae = Fn11984(m, b, n)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	x = *D(p.Add(a, u(n)))
	switch ae & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	ar = Fn11982(m, x, w)
	a = m.M
	f = ar
	goto b
w:
	au = Fn11985(m, x, w, 1)
	a = m.M
	f = au
	goto b
v:
	at = Fn11982(m, x, w)
	a = m.M
	f = base.F64_neg(at)
	goto b
u:
	as = Fn11985(m, x, w, 1)
	a = m.M
	f = base.F64_neg(as)
	goto b
n:
	c = base.F64_sub(l1, base.F64_add(I, I))
	goto o
p:
	if !(u(F) < 2146435072) {
		g = base.F64_sub(c, c)
		goto c
	}
	ag = Fn11984(m, c, o)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	z = *D(p.Add(a, u(o)))
	switch ag & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aw = Fn11982(m, z, y)
	a = m.M
	g = aw
	goto c
z:
	az = Fn11985(m, z, y, 1)
	a = m.M
	g = az
	goto c
y:
	ay = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(ay)
	goto c
x:
	ax = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(ax)
	goto c
q:
	if !(u(G) < 2146435072) {
		h = base.F64_sub(c, c)
		goto d
	}
	ai = Fn11984(m, c, q)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	B = *D(p.Add(a, u(q)))
	switch ai & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aB = Fn11985(m, B, A, 1)
	a = m.M
	h = aB
	goto d
C:
	aE = Fn11982(m, B, A)
	a = m.M
	h = base.F64_neg(aE)
	goto d
B:
	aD = Fn11985(m, B, A, 1)
	a = m.M
	h = base.F64_neg(aD)
	goto d
A:
	aC = Fn11982(m, B, A)
	a = m.M
	h = aC
	goto d
}
func Fn42891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bD, f, U, bE, bF, bG, bH, bI, F, aS, bJ, aT, aU, bK, G, am i
	var bL, bM, H, an, bN, aV, V, ao, bO, K, ap, bP, bQ, aW, bR, L i
	var aq, bS, ar, aX, aY, W, N, X, Y, as, at, aZ, a0, Z, O, aa i
	var bT, a1, ab, ac, bU, bV, bW, a2, a3, a4, bX, bY, P, au, bZ, b0 d
	var b1, b2, b3, a5, b4, a6, r, b5, b6, av, g, b7, ad, ae, b8, b9 d
	var ca, cb, s, cc, af, ag, cd, ce, cf, cg, q, a7, a8, a9, ba, bb d
	var aw, bc, bd, ch, z, ax, be, ay, A, az, bf, aA, ci, bg, bh, cj d
	var ck, h, cl, ah, ai, cm, cn, co, cp, e, aB, aj, aC, t, cq, bi d
	var c, B, C, E, w, bj, bk, x, y, aD, bl, bm, bn, bo, Q, aE d
	var bp, R, aF, bq, l, cr, ak, al, cs, ct, cu, cv, b, cw, cx, cy d
	var S, cz, aG, n, br, bs, bt, cA, bu, aH, aI, aJ, bv, aK, cB, bw d
	var cC, cD, cE, T, cF, aL, o d
	var cG, aM, aN, cH, bx, aO, aP, by, bz, bA, bB, aQ, bC, aR j
	_, _, _, _ = bH, bI, bJ, bQ
	bD = m.G0
	f = bD - 32
	m.G0 = f
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	ab = base.F64_div(bT, a1)
	if base.F64_le(base.F64_abs(ab), d(2.623395162778)) != 0 {
		goto p
	}
	U = Fn41819(m, f+16, -20)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 395136991692
	*I(p.Add(a, v(u(f))+4)) = 575601
	*I(p.Add(a, u(f))) = 246348
	Fn41820(m, U, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = base.F64_add(ab, ab)
	aM = base.I64_reinterpret_f64(ac)
	F = base.I32_wrap_i64(j(v(aM)>>52)) & 2047
	if 63 <= u(F+-969) {
		goto r
	}
	aS = F
s:
	bJ = 0
	bW = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	a2 = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	a3 = base.F64_add(base.F64_mul(ac, bW), a2)
	a4 = base.F64_sub(a3, a2)
	bX = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	bY = *D(p.Add(a, k[12]))
	P = base.F64_add(base.F64_mul(a4, bX), base.F64_add(base.F64_mul(a4, bY), ac))
	au = base.F64_mul(P, P)
	bZ = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	b0 = *D(p.Add(a, k[13]))
	b1 = *D(p.Add(a, k[14]))
	b2 = *D(p.Add(a, k[15]))
	aN = base.I64_reinterpret_f64(a3)
	aT = base.I32_wrap_i64(aN) << 4 & 2032
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 9729496, 8)))
	a5 = base.F64_add(base.F64_mul(base.F64_mul(au, au), base.F64_add(base.F64_mul(P, bZ), b0)), base.F64_add(base.F64_mul(au, base.F64_add(base.F64_mul(P, b1), b2)), base.F64_add(b3, P)))
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(aT+i(k[16]))), 0, 8)))
	bx = cH + aN<<45
	if aS != 0 {
		goto t
	}
	b4 = Fn11977(m, a5, bx, aN)
	a = m.M
	r = b4
c:
	aU = l0 + 408
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	av = base.F64_div(base.F64_sub(b5, b6), a1)
	g = base.F64_add(av, av)
	bK = m.G0
	G = bK - 16
	m.G0 = G
	am = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(am) {
		goto u
	}
	if u(am) < 1045430272 {
		s = g
		goto d
	}
	b7 = Fn11985(m, g, d(0), 0)
	a = m.M
	s = b7
d:
	m.G0 = G + 16
	bM = m.G0
	H = bM - 16
	m.G0 = H
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto v
	}
	if u(an) < 1044816030 {
		q = d(1)
		goto e
	}
	cc = Fn11982(m, g, d(0))
	a = m.M
	q = cc
e:
	m.G0 = H + 16
	a7 = d(0.5)
	a8 = base.F64_mul(r, a7)
	a9 = base.F64_div(a7, r)
	ba = base.F64_sub(a8, a9)
	bb = base.F64_add(a8, a9)
	aV = f + 16
	aw = d(0)
	bc = base.F64_mul(base.F64_add(q, q), bb)
	bd = base.F64_mul(base.F64_mul(s, d(-2)), ba)
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 8)))
	ax = ch
	ay = aw
	ao = 32
	az = aw
	aA = aw
	z = ax
	be = ay
	V = ao
	A = az
	bf = aA
w:
	if V == -8 {
		goto x
	}
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(aU+V)), 0, 8)))
	ax = base.F64_add(base.F64_add(base.F64_mul(base.F64_neg(bd), A), base.F64_sub(base.F64_mul(bc, z), be)), ci)
	ay = z
	ao = V + -8
	az = base.F64_add(base.F64_mul(bc, A), base.F64_sub(base.F64_mul(bd, z), bf))
	aA = A
	z = ax
	be = ay
	V = ao
	A = az
	bf = aA
	goto w
i:
	return
q:
	bG = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 10891920
	bH = Fn8971(m, U+8)
	a = m.M
	bI = Fn8959(m, U)
	a = m.M
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto i
r:
	if !(969 <= u(F)) {
		r = d(1)
		goto c
	}
	if u(F) < 1033 {
		aS = 0
		goto s
	}
	if aM == -4503599627370496 {
		r = d(0)
		goto c
	}
	if F == 2047 {
		r = base.F64_add(ac, d(1))
		goto c
	}
	if !(-1 < aM) {
		bU = Fn9792(m, 0)
		a = m.M
		r = bU
		goto c
	}
	bV = Fn9791(m, 0)
	a = m.M
	r = bV
	goto c
t:
	a6 = base.F64_reinterpret_i64(bx)
	r = base.F64_add(base.F64_mul(a6, a5), a6)
	goto c
u:
	if !(u(am) < 2146435072) {
		s = base.F64_sub(g, g)
		goto d
	}
	bL = Fn11984(m, g, G)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ae = *D(p.Add(a, u(G)))
	switch bL & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	b8 = Fn11985(m, ae, ad, 1)
	a = m.M
	s = b8
	goto d
A:
	cb = Fn11982(m, ae, ad)
	a = m.M
	s = base.F64_neg(cb)
	goto d
z:
	ca = Fn11985(m, ae, ad, 1)
	a = m.M
	s = base.F64_neg(ca)
	goto d
y:
	b9 = Fn11982(m, ae, ad)
	a = m.M
	s = b9
	goto d
v:
	if !(u(an) < 2146435072) {
		q = base.F64_sub(g, g)
		goto e
	}
	bN = Fn11984(m, g, H)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ag = *D(p.Add(a, u(H)))
	switch bN & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	cd = Fn11982(m, ag, af)
	a = m.M
	q = cd
	goto e
D:
	cg = Fn11985(m, ag, af, 1)
	a = m.M
	q = cg
	goto e
C:
	cf = Fn11982(m, ag, af)
	a = m.M
	q = base.F64_neg(cf)
	goto e
B:
	ce = Fn11985(m, ag, af, 1)
	a = m.M
	q = base.F64_neg(ce)
	goto e
E:
	ck = *D(p.Add(a, u(f)))
	h = base.F64_add(av, cj)
	bO = m.G0
	K = bO - 16
	m.G0 = K
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto F
	}
	if u(ap) < 1044816030 {
		e = d(1)
		goto f
	}
	cl = Fn11982(m, h, d(0))
	a = m.M
	e = cl
f:
	m.G0 = K + 16
	aB = base.F64_add(ab, ck)
	aj = base.F64_copysign(d(0.5), aB)
	aC = base.F64_abs(aB)
	aO = base.I64_reinterpret_f64(aC)
	if 4649454526309335039 < v(aO) {
		goto G
	}
	t = Fn41793(m, aC)
	a = m.M
	if 4607182418800017407 < v(aO) {
		goto H
	}
	if v(aO) < 4490088828488384512 {
		bi = aB
		goto j
	}
	c = base.F64_mul(aj, base.F64_sub(base.F64_add(t, t), base.F64_div(base.F64_mul(t, t), base.F64_add(t, d(1)))))
k:
	B = base.F64_abs(c)
	C = base.F64_abs(e)
	bQ = base.B2i32(v(base.I64_reinterpret_f64(B)) < v(base.I64_reinterpret_f64(C)))
	if v(base.I64_reinterpret_f64(B)) < v(base.I64_reinterpret_f64(C)) {
		goto I
	}
	E = C
J:
	aP = base.I64_reinterpret_f64(E)
	by = j(v(aP) >> 52)
	if by == 2047 {
		bq = E
		goto l
	}
	if v(base.I64_reinterpret_f64(B)) < v(base.I64_reinterpret_f64(C)) {
		goto K
	}
	w = B
L:
	if base.B2i32(aP == 0) == 0 {
		goto M
	}
	l = w
h:
	aW = l0 + 312
	bR = m.G0
	L = bR - 16
	m.G0 = L
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto N
	}
	if u(aq) < 1045430272 {
		b = h
		goto g
	}
	cr = Fn11985(m, h, d(0), 0)
	a = m.M
	b = cr
g:
	m.G0 = L + 16
	if base.F64_eq(l, l)&base.F64_eq(b, b) != 0 {
		goto O
	}
	n = base.F64_add(b, l)
a:
	br = base.F64_div(base.F64_add(l, l), base.F64_add(base.F64_mul(c, c), d(1)))
	bs = base.F64_add(base.F64_mul(l, br), d(-1))
	bt = d(0)
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 40, 8)))
	aH = bt
	aJ = cA
	as = 32
	aK = bt
	bu = aH
	aI = aJ
	Y = as
	bv = aK
P:
	if Y == -8 {
		goto Q
	}
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(aW+Y)), 0, 8)))
	bw = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(bs, bs), aI), bu), cB)
	aH = aI
	aJ = bw
	as = Y + -8
	aK = bw
	bu = aH
	aI = aJ
	Y = as
	bv = aK
	goto P
x:
	bg = base.F64_mul(s, bb)
	bh = base.F64_mul(q, ba)
	*D(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = base.F64_sub(base.F64_mul(bg, z), base.F64_mul(bh, A))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = base.F64_add(base.F64_mul(bg, A), base.F64_mul(bh, z))
	cj = *D(p.Add(a, u(aV)))
	goto E
F:
	if !(u(ap) < 2146435072) {
		e = base.F64_sub(h, h)
		goto f
	}
	bP = Fn11984(m, h, K)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ai = *D(p.Add(a, u(K)))
	switch bP & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	cm = Fn11982(m, ai, ah)
	a = m.M
	e = cm
	goto f
T:
	cp = Fn11985(m, ai, ah, 1)
	a = m.M
	e = cp
	goto f
S:
	co = Fn11982(m, ai, ah)
	a = m.M
	e = base.F64_neg(co)
	goto f
R:
	cn = Fn11985(m, ai, ah, 1)
	a = m.M
	e = base.F64_neg(cn)
	goto f
j:
	c = bi
	goto k
G:
	cq = Fn41794(m, aC)
	a = m.M
	bi = base.F64_mul(base.F64_add(aj, aj), cq)
	goto j
H:
	c = base.F64_mul(aj, base.F64_add(t, base.F64_div(t, base.F64_add(t, d(1)))))
	goto k
l:
	l = bq
	goto h
I:
	E = B
	goto J
K:
	w = C
	goto L
M:
	bz = base.I64_reinterpret_f64(w)
	bA = j(v(bz) >> 52)
	if bA == 2047 {
		l = w
		goto h
	}
	if !(base.I32_wrap_i64(bA)-base.I32_wrap_i64(by) < 65) {
		l = base.F64_add(B, C)
		goto h
	}
	if v(bz) < 6908521828386340864 {
		goto U
	}
	bj = d(1.90109156629516e-211)
	x = base.F64_mul(E, bj)
	y = base.F64_mul(w, bj)
	aD = d(5.260135901548374e+210)
m:
	bl = base.F64_mul(y, y)
	bm = base.F64_mul(x, x)
	bn = d(1.34217729e+08)
	bo = base.F64_mul(x, bn)
	Q = base.F64_add(bo, base.F64_sub(x, bo))
	aE = base.F64_sub(x, Q)
	bp = base.F64_mul(y, bn)
	R = base.F64_add(bp, base.F64_sub(y, bp))
	aF = base.F64_sub(y, R)
	bq = base.F64_mul(aD, base.F64_sqrt(base.F64_add(bl, base.F64_add(bm, base.F64_add(base.F64_add(base.F64_mul(aE, aE), base.F64_add(base.F64_mul(base.F64_add(Q, Q), aE), base.F64_sub(base.F64_mul(Q, Q), bm))), base.F64_add(base.F64_mul(aF, aF), base.F64_add(base.F64_mul(base.F64_add(R, R), aF), base.F64_sub(base.F64_mul(R, R), bl))))))))
	goto l
U:
	if 2580562586483294207 < v(aP) {
		x = E
		y = w
		aD = d(1)
		goto m
	}
	bk = d(5.260135901548374e+210)
	x = base.F64_mul(E, bk)
	y = base.F64_mul(w, bk)
	aD = d(1.90109156629516e-211)
	goto m
N:
	if !(u(aq) < 2146435072) {
		b = base.F64_sub(h, h)
		goto g
	}
	bS = Fn11984(m, h, L)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	al = *D(p.Add(a, u(L)))
	switch bS & 3 {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	}
	cs = Fn11985(m, al, ak, 1)
	a = m.M
	b = cs
	goto g
X:
	cv = Fn11982(m, al, ak)
	a = m.M
	b = base.F64_neg(cv)
	goto g
W:
	cu = Fn11985(m, al, ak, 1)
	a = m.M
	b = base.F64_neg(cu)
	goto g
V:
	ct = Fn11982(m, al, ak)
	a = m.M
	b = ct
	goto g
O:
	bB = base.I64_reinterpret_f64(l)
	ar = base.I32_wrap_i64(j(v(bB) >> 32))
	aX = base.I32_wrap_i64(bB)
	if ar+-1072693248|aX == 0 {
		cw = Fn11980(m, b)
		a = m.M
		n = cw
		goto a
	}
	aY = i(u(ar)>>30) & 2
	aQ = base.I64_reinterpret_f64(b)
	W = aY | base.I32_wrap_i64(j(v(aQ)>>63))
	N = base.I32_wrap_i64(j(v(aQ)>>32)) & 2147483647
	if N|base.I32_wrap_i64(aQ) != 0 {
		goto Y
	}
	switch W {
	default:
		aG = b
	case 2:
		goto Z
	case 3:
		goto aa
	}
n:
	n = aG
	goto a
Y:
	X = ar & 2147483647
	if X|aX != 0 {
		goto ab
	}
	n = base.F64_copysign(d(1.5707963267948966), b)
	goto a
aa:
	n = d(-3.141592653589793)
	goto a
Z:
	n = d(3.141592653589793)
	goto a
ab:
	if X != 2146435072 {
		goto ac
	}
	if N == 2146435072 {
		cx = *D(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 9826144, 8)))
		n = cx
		goto a
	}
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 9826176, 8)))
	aG = cz
	goto n
ac:
	if N == 2146435072 {
		goto ad
	}
	if u(N) <= u(X+67108864) {
		goto ae
	}
ad:
	n = base.F64_copysign(d(1.5707963267948966), b)
	goto a
ae:
	if aY == 0 {
		goto af
	}
	if u(N+67108864) < u(X) {
		S = d(0)
		goto ag
	}
af:
	cy = Fn11980(m, base.F64_abs(base.F64_div(b, l)))
	a = m.M
	S = cy
ag:
	switch W {
	default:
		aG = S
		goto n
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
	}
	n = base.F64_add(base.F64_add(S, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ai:
	n = base.F64_sub(d(3.141592653589793), base.F64_add(S, d(-1.2246467991473532e-16)))
	goto a
ah:
	n = base.F64_neg(S)
	goto a
Q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(bv, base.F64_mul(b, br)), n)
	if base.F64_eq(e, e)&base.F64_eq(c, c) != 0 {
		goto aj
	}
	o = base.F64_add(c, e)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = o
	m.G0 = f + 32
	return
aj:
	bC = base.I64_reinterpret_f64(e)
	at = base.I32_wrap_i64(j(v(bC) >> 32))
	aZ = base.I32_wrap_i64(bC)
	if at+-1072693248|aZ == 0 {
		cC = Fn11980(m, c)
		a = m.M
		o = cC
		goto b
	}
	a0 = i(u(at)>>30) & 2
	aR = base.I64_reinterpret_f64(c)
	Z = a0 | base.I32_wrap_i64(j(v(aR)>>63))
	O = base.I32_wrap_i64(j(v(aR)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aR) != 0 {
		goto ak
	}
	switch Z {
	default:
		aL = c
	case 2:
		goto al
	case 3:
		goto am
	}
o:
	o = aL
	goto b
ak:
	aa = at & 2147483647
	if aa|aZ != 0 {
		goto an
	}
	o = base.F64_copysign(d(1.5707963267948966), c)
	goto b
am:
	o = d(-3.141592653589793)
	goto b
al:
	o = d(3.141592653589793)
	goto b
an:
	if aa != 2146435072 {
		goto ao
	}
	if O == 2146435072 {
		cD = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826144, 8)))
		o = cD
		goto b
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826176, 8)))
	aL = cF
	goto o
ao:
	if O == 2146435072 {
		goto ap
	}
	if u(O) <= u(aa+67108864) {
		goto aq
	}
ap:
	o = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aq:
	if a0 == 0 {
		goto ar
	}
	if u(O+67108864) < u(aa) {
		T = d(0)
		goto as
	}
ar:
	cE = Fn11980(m, base.F64_abs(base.F64_div(c, e)))
	a = m.M
	T = cE
as:
	switch Z {
	default:
		aL = T
		goto o
	case 1:
		goto at
	case 2:
		goto au
	case 3:
	}
	o = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
au:
	o = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto b
at:
	o = base.F64_neg(T)
	goto b
}
func Fn43480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, x, y, k, z, l, A, C, E, F, G i
	var H, J, K, L, n, f, N, O, P, Q, R, S, T, U, V, W i
	var X, e i
	var o, Y, Z, g, h d
	var aa j
	_, _ = N, Q
	q = m.G0
	c = q - 48
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	k = m.T0[y].(func(*base.Module, i) i)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(k)
	l = 0
	if k != 0 {
		e = l
		goto c
	}
	if l0 != 0 {
		goto e
	}
	o = d(0)
	g = o
	h = o
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	*D(p.Add(a, v(u(c))+32)) = g
	*D(p.Add(a, v(u(c))+24)) = h
	*D(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+8)) = 10996060
	J = Fn43303(m, c+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(J)
	e = l
c:
	m.G0 = c + 48
	return e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(W)
	e = 0
	goto c
b:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto h
	}
	m.ExcPending = 1
	goto a
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	Y = m.T0[C].(func(*base.Module, i) d)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 120, 4)))
	Z = m.T0[G].(func(*base.Module, i) d)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = Y
	h = Z
	goto f
h:
	n = i(aa)
	m.G0 = c
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10996032
	*I(p.Add(a, u(f))) = 0
	N = Fn9026(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Q = Fn9042(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if P != 2 {
		goto i
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(S)
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	goto c
i:
	Fn25233(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 1
	goto c
g:
	return 0
}
func Fn45003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, k, l, n, d, o, e, q, f, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, g, L, N, O i
	var P, Q, R, T, U, V i
	var W, X j
	_, _, _, _, _ = o, x, J, R, U
	h = m.G0
	b = h - 160
	m.G0 = b
	c = Fn15420(m, b+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn45010(m, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	o = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = b + 8
e:
	q = *I(p.Add(a, v(u(b))+12))
	if d < 0 {
		goto f
	}
	f = d
g:
	r = Fn9639(m, c, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = Fn9639(m, r, 545311, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn8119(m, t, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	D = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+8))
	F = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	Fn15195(m, l0, c+4, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < O {
		goto i
	}
	P = *I(p.Add(a, v(u(c))+36))
	Q = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, P, Q&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	R = Fn8423(m, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn8075(m, c+56)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 160
		return
	}
a:
	return
b:
	H = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = Fn15421(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
c:
	z = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, B, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto b
d:
	e = n
	goto e
f:
	f = q
	goto g
}
func Fn45270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, J, c, h, K, L, n, N, o, O, P, Q, R, S, q, T i
	var U, j, r, k, s, t, w, l, V, W, x, y, z, e i
	var A f
	var C, D, E, F, G, H d
	_ = T
	g = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = g
	K = *I(p.Add(a, u(h)))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(g)
	L = *I(p.Add(a, v(u(h))+4))
	n = 1
	*I(p.Add(a, v(u(h))+4)) = L + n
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 1))))
	if N != n {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18380752, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if O == 14814388 {
		goto b
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l0))+4))
	R = Fn45142(m, o, P, 0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 1492160
	*I(p.Add(a, u(c))) = 511
	q = l0 + 1272
	T = Fn9423(m, q, 512, 172435, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1784)) = q
	x = 1788
	y = 1
	z = 1105
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = z
	e = y
a:
	m.G0 = c + 16
	return e
d:
	e = 1
	goto a
b:
	if l1 == 0 {
		e = g
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if u(r^-1) < u(l1) {
		goto d
	}
	k = r + l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if u(k) <= u(s) {
		e = g
		goto a
	}
	A = base.F32_convert_i32_u(s)
	C = base.F64_promote_f32(base.F32_add(A, A))
	D = d(4.294967295e+09)
	if base.F64_lt(C, D) != 0 {
		goto f
	}
	E = D
g:
	t = base.I32_trunc_sat_f64_u(E)
	if u(t) < u(k) {
		goto h
	}
	w = t
i:
	l = (w + 7) & -8
	if l == 0 {
		goto d
	}
	V = Fn28751(m, j, l, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		e = 1
		goto a
	}
	F = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_u(l), f(0.5)))
	G = d(4096)
	if base.F64_gt(F, G) != 0 {
		goto j
	}
	H = G
k:
	x = 2324
	y = 0
	z = (base.I32_trunc_sat_f64_u(H) + 7) & -8
	goto e
c:
	return 0
f:
	E = C
	goto g
h:
	w = k
	goto i
j:
	H = F
	goto k
}
func Fn45304(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, c, q, r, s, t, w, x, y, z, d, A, B, C, D i
	var E, F, e, G, H, J, K, L, N, O, P, Q, R, T, U, V i
	var W, X, Y, f, g, h, k, l, n, Z i
	var aa j
	_, _, _, _, _ = r, x, C, J, N
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11015632
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, 275229, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, 274781)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(b))+8))
	if e == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
d:
	N = Fn45292(m, l0+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < P {
		goto f
	}
	Q = *I(p.Add(a, v(u(l0))+44))
	R = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, Q, R&2147483647)
	a = m.M
f:
	T = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < T {
		goto g
	}
	U = *I(p.Add(a, v(u(l0))+28))
	V = *I(p.Add(a, v(u(l0))+36))
	Fn9018(m, U, V&2147483647)
	a = m.M
g:
	W = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < W {
		goto h
	}
	X = *I(p.Add(a, v(u(l0))+16))
	Y = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, X, Y&2147483647)
	a = m.M
h:
	f = 4
	*I(p.Add(a, v(u(b))+4)) = l0 + f
	g = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto i
	}
	Fn14958(m, h, k)
	a = m.M
	l = *I(p.Add(a, u(g)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn9018(m, n, Z-n)
	a = m.M
i:
	m.G0 = b + 16
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d == 0 {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
k:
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
b:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45674(m *base.Module, l0 int32, l1 int32) {
	var y u
	a := m.M
	var d, z, A, C, D, c, E, q, F, G, e, g, r, H, s, f i
	var h, t, K, L, w, N, O, P, Q, R, S, T, V, W, x, X i
	var Y, Z, aa, ab, ac, l, ad, ae, af, n, o, ag, ah, ai i
	var aj, ak j
	_, _, _, _, _, _ = G, L, Y, ae, ah, ai
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 4)))
	if l1 == 0 {
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6588, 1))))
	if z&2 != 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(d))+v(k[17])))
	if A != 0 {
		goto a
	}
e:
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44975(m, C, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
a:
	return
d:
	c = l0 + 1140
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if E&15 != 0 {
		goto f
	}
	q = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if F == q {
		goto g
	}
f:
	G = Fn9547(m, c, 0)
	a = m.M
g:
	e = 6368
h:
	g = l0 + e
	if e == 6879 {
		goto i
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[18]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	if r != 0 {
		e = e + 1
		goto h
	}
j:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 1))) = b(s)
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 13632, 8)))
	*J(p.Add(a, v(u(l0))+v(k[19]))) = aj
	f = s
k:
	h = l0 + f
	if f == 511 {
		goto l
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[20]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[21]))), 0, 1))) = b(t)
	if t != 0 {
		f = f + 1
		goto k
	}
m:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 14152, 8)))
	*J(p.Add(a, v(u(l0))+v(k[22]))) = ak
	L = Fn9550(m, c)
	a = m.M
	w = *I(p.Add(a, v(u(l0))+1508))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 108, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6588, 1))))
	if R&2 != 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(d))+v(k[17])))
	if S == 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14236, 4)))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 141, 1))) = b(V)
c:
	W = i(*B(p.Add(a, u(c))))
	if W&15 != 0 {
		goto n
	}
	x = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if X == x {
		goto o
	}
n:
	Y = Fn9547(m, c, 0)
	a = m.M
o:
	Z = i(*B(p.Add(a, v(u(l0))+v(k[23]))))
	if Z != 1 {
		goto p
	}
	aa = 0
	*B(p.Add(a, v(u(l0))+v(k[23]))) = b(aa)
p:
	ab = *I(p.Add(a, v(u(l0))+v(k[24])))
	if ab != 1 {
		goto q
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = -2
q:
	l = l0 + 1252
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ad != 0 {
		goto r
	}
	ae = Fn9521(m, l, -1)
	a = m.M
s:
	ai = Fn9550(m, c)
	a = m.M
	goto a
b:
	return
i:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(H)
	goto j
l:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[21]))), 0, 1))) = b(K)
	goto m
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if af == 0 {
		goto t
	}
	n = l0 + 1260
u:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
	if o != ag {
		goto u
	}
	ah = Fn9368(m, n, 2147483647)
	a = m.M
t:
	goto s
}
func Fn46154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, h, k, s, t, c, l, w, x, y, z, A, B, n, o i
	var d, C, D, E, F, G, H, J, f, g, q, K, L, e, N, O i
	var P, Q, R, S, T, U, V i
	var W, X j
	r = m.G0
	b = r - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != t {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i))(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
c:
	return 0
a:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	A = Fn48002(m, l2, l3, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		f = n
		g = 1
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o
	d = o
l:
	if d == 0 {
		goto e
	}
	C = Fn47983(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn47997(m, E, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+8))
	d = H
	goto l
g:
	q = 0
	*I(p.Add(a, v(u(b))+12)) = q
	if f == q {
		e = g
		goto b
	}
	K = Fn47998(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
	e = g
	goto b
e:
	J = *I(p.Add(a, v(u(b))+12))
	f = J
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, d, c, o, q, r, R, s, t, e, w, x, y, z, A, b i
	var T, B, C, D, U, E, V, F, W, X, G, f, Y, H, g, K i
	var Z, aa, L, N, h, k, O, ab, ac, ad, l, n, ae, P, af i
	var ag, ah j
	Q = m.G0
	d = Q - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(c) {
		goto b
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ag
	q = 8
	r = l1 + q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4))) = R
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, u(r))) = 0
	P = c + 12
c:
	*I(p.Add(a, v(u(l0))+4)) = P
	m.G0 = d + 32
	return
d:
	Fn25383(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(c-s, i(12))
	e = t + 1
	if 357913942 <= u(e) {
		goto d
	}
	w = 12
	x = base.I32_div_s(o-s, w)
	y = x << 1
	if u(e) < u(y) {
		goto e
	}
	z = e
f:
	if u(x) < 178956970 {
		goto g
	}
	A = 357913941
h:
	b = Fn25384(m, d+w, A, t, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ah
	C = 8
	D = l1 + C
	U = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+C)), 0, 4))) = U
	*J(p.Add(a, u(l1))) = 0
	E = 0
	*I(p.Add(a, u(D))) = E
	V = *I(p.Add(a, v(u(b))+8))
	F = 12
	*I(p.Add(a, v(u(b))+8)) = V + F
	W = *I(p.Add(a, v(u(b))+4))
	X = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	f = X - G
	Y = base.I32_div_s(f, i(-12))
	H = W + Y*F
	if f == E {
		goto i
	}
	base.MemoryCopy(m, H, G, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = H
	K = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = K
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(b))+12)) = Z
	*I(p.Add(a, u(b))) = g
	L = *I(p.Add(a, v(u(b))+4))
	N = *I(p.Add(a, v(u(b))+8))
	if L == N {
		goto j
	}
	h = N
k:
	k = h + -12
	*I(p.Add(a, v(u(b))+8)) = k
	O = -1
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+O)), 0, 1))))
	if ab <= O {
		goto l
	}
	l = k
m:
	if L != l {
		h = l
		goto k
	}
j:
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto n
	}
	ae = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, ae-n)
	a = m.M
n:
	P = K
	goto c
e:
	z = y
	goto f
g:
	A = z
	goto h
a:
	return
l:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, ac)
	a = m.M
	ad = *I(p.Add(a, v(u(b))+8))
	l = ad
	goto m
}
func Fn46833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, c, G, H, r, J, K, L, s, N, g, t, e, w, O i
	var x, d, y, P, h, Q, z, R, S, A, T, U, B, k, C, V i
	var l, W, X, Y, Z, D, f, aa, n, o, E, ab, ac, q, ad, ae i
	var af, ag, ah, ai, aj i
	var ak, al j
	_, _ = ad, ai
	F = m.G0
	b = F - 64
	m.G0 = b
	c = Fn46828(m, b+16, l0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	Fn51272(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = Fn48549(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	s = m.T0[L].(func(*base.Module, i) i)(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = c + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if t == 0 {
		goto e
	}
	e = t
	w = g
h:
	O = Fn25398(m, e+16, s)
	a = m.M
	x = base.I32_extend8_s(O)
	if x < 0 {
		goto i
	}
	d = e
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(u(x)>>29)&4)), 0, 4)))
	if y != 0 {
		e = y
		w = d
		goto h
	}
	if d == g {
		goto e
	}
	P = Fn25398(m, s, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(P) {
		h = d
		goto k
	}
e:
	h = g
k:
	if h != c+16 {
		goto l
	}
	z = 0
m:
	R = Fn47146(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		q = 1
		goto f
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	T = Fn48002(m, z, A, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(b))+12))
	if T != 0 {
		n = 1
		o = B
		goto n
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = k
	if k != 0 {
		goto o
	}
	f = 0
c:
	aa = *I(p.Add(a, v(u(b))+12))
	n = f
	o = aa
n:
	E = 0
	*I(p.Add(a, v(u(b))+12)) = E
	if o == E {
		q = n
		goto f
	}
	ab = Fn47998(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn9018(m, ab, 12)
	a = m.M
	q = n
f:
	ad = Fn46829(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.G0 = b + 64
	return q
a:
	ah = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn46829(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
d:
	return 0
i:
	d = w
	goto j
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	z = Q
	goto m
b:
	af = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
o:
	C = k
p:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = m.T0[V].(func(*base.Module, i, i) i)(m, l1, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if l != 0 {
		f = l
		goto c
	}
	X = *I(p.Add(a, v(u(b))+12))
	Y = Fn47997(m, X, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+8))
	if D == 0 {
		f = l
		goto c
	}
	C = D
	goto p
g:
	f = 1
	goto c
	goto g
}
func Fn47501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, c, q, r, d, s, t, h, k, e, H, w, x, K, L, N i
	var O, P, Q, l, y, f, R, T, U, z, V, A, W, X, n, o i
	var g, Y, Z, aa, C, D i
	var E, F, ab, ac, ad j
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto f
	}
	r = l1 + 4
	h = r
	k = r
a:
	e = Fn9012(m, 40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	*I(p.Add(a, v(u(c))+4)) = e
	w = e + 24
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(x)
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 19, 1))))
	if K < x {
		goto g
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = ac
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4))) = L
h:
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+8)) = h
	z = 1
	*B(p.Add(a, v(u(c))+12)) = b(z)
	V = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if A == 0 {
		goto i
	}
	*I(p.Add(a, u(l1))) = A
i:
	W = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, W, e)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = X + 1
	n = 0
	*I(p.Add(a, v(u(c))+4)) = n
	o = c + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = n
	if g == n {
		goto j
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))))
	if Y != 1 {
		goto c
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < Z {
		goto c
	}
	aa = *I(p.Add(a, v(u(g))+24))
	Fn9058(m, aa)
	a = m.M
c:
	Fn9018(m, g, 40)
	a = m.M
j:
	C = e
	D = z
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	*I(p.Add(a, u(l0))) = C
	m.G0 = c + 16
	return
f:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	d = q
d:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(F) <= v(E) {
		goto l
	}
	s = *I(p.Add(a, u(d)))
	if s != 0 {
		d = s
		goto d
	}
	h = d
	k = d
	goto a
m:
	h = d
	k = d + 4
	goto a
l:
	if !(v(F) < v(E)) {
		C = d
		D = 0
		goto k
	}
	t = *I(p.Add(a, v(u(d))+4))
	if t != 0 {
		d = t
		goto d
	}
	goto m
b:
	return
g:
	N = *I(p.Add(a, v(u(l3))+8))
	O = *I(p.Add(a, v(u(l3))+12))
	Fn16351(m, w, N, O)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto h
	}
	Q = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 4
	y = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = y
	if f == y {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	if R != 1 {
		goto e
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < T {
		goto e
	}
	U = *I(p.Add(a, v(u(f))+24))
	Fn9058(m, U)
	a = m.M
e:
	Fn9018(m, f, 40)
	a = m.M
n:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
}
func Fn48410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, c, x, V, y, o, z, g, A, W, C, d, D, X, q, h i
	var E, Y, Z, aa, ab, k, ac, F, ad, G, r, s, H, J, K, L i
	var N, O, l, ae, t, P, n, Q, af, R, e, T, ag, w, ah, ai i
	var aj, f, ak, al, am, an, ao, ap, aq, ar i
	var as j
	_, _, _ = Y, ac, al
	U = m.G0
	c = U - 16
	m.G0 = c
	x = Fn48408(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if x != 0 {
		goto a
	}
	y = l0 + 316
	o = l0 + 320
	z = *I(p.Add(a, base.MemoryEA32(m, u(y), 4, 8)))
	if z == 0 {
		goto c
	}
	g = z
	A = o
f:
	W = Fn25398(m, g+16, l2)
	a = m.M
	C = base.I32_extend8_s(W)
	if C < 0 {
		goto g
	}
	d = g
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		g = D
		A = d
		goto f
	}
	if d == o {
		goto c
	}
	X = Fn25398(m, l2, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(X) {
		q = d
		goto i
	}
c:
	q = o
i:
	h = l0 + 320
	*B(p.Add(a, base.MemoryEA32(m, u(l4), 0, 1))) = b(base.B2i32(q != h))
	E = l0 + 312
	if q == h {
		goto j
	}
	Y = Fn46550(m, E, l2, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = i(*B(p.Add(a, u(l4))))
	if aa != 0 {
		goto a
	}
j:
	ab = *I(p.Add(a, base.MemoryEA32(m, u(l2), 4, 8)))
	k = i(*S(p.Add(a, base.MemoryEA32(m, u(l2), 11, 12))))
	ac = base.B2i32(k < 0)
	if k < 0 {
		goto k
	}
	F = k
l:
	if F != 10 {
		goto a
	}
	ad = *I(p.Add(a, u(l2)))
	if k < 0 {
		goto m
	}
	G = l2
n:
	r = G
	s = 855457
	H = 10
o:
	J = i(*B(p.Add(a, base.MemoryEA32(m, u(r), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 0, 1))))
	if J != K {
		goto p
	}
	L = 1
	N = H + -1
	if N != 0 {
		r = r + L
		s = s + L
		H = N
		goto o
	}
	O = 0
q:
	if O != 0 {
		goto a
	}
	l = Fn11138(m, c+4, 283428)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = l0 + 320
	P = *I(p.Add(a, v(u(y))+4))
	if P == 0 {
		goto d
	}
	n = P
	Q = t
r:
	af = Fn25398(m, n+16, l)
	a = m.M
	R = base.I32_extend8_s(af)
	if R < 0 {
		goto s
	}
	e = n
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(R)>>29)&4)), 0, 4)))
	if T != 0 {
		n = T
		Q = e
		goto r
	}
	if e == t {
		goto d
	}
	ag = Fn25398(m, l, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ag) {
		w = e
		goto u
	}
d:
	w = t
u:
	*B(p.Add(a, u(l4))) = b(base.B2i32(w != h))
	ah = i(*S(p.Add(a, base.MemoryEA32(m, u(l), 11, 12))))
	if -1 < ah {
		goto v
	}
	ai = *I(p.Add(a, u(l)))
	Fn9058(m, ai)
	a = m.M
	aj = i(*B(p.Add(a, u(l4))))
	if aj != 0 {
		goto e
	}
a:
	m.G0 = c + 16
	return x
b:
	return 0
g:
	d = A
	goto h
k:
	F = ab
	goto l
m:
	G = ad
	goto n
p:
	O = J - K
	goto q
s:
	e = Q
	goto t
e:
	f = Fn11138(m, c+4, 283428)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn46550(m, E, f, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	aq = i(*S(p.Add(a, base.MemoryEA32(m, u(f), 11, 12))))
	if -1 < aq {
		goto a
	}
	ar = *I(p.Add(a, u(f)))
	Fn9058(m, ar)
	a = m.M
	goto a
v:
	if w == h {
		goto a
	}
	goto e
w:
	an = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA32(m, u(f), 11, 12))))
	if -1 < ao {
		goto x
	}
	ap = *I(p.Add(a, u(f)))
	Fn9058(m, ap)
	a = m.M
x:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto b
	goto b
}
func Fn50278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, e, t, w, x, f, y, z, A, C, D, g, E i
	var F, G, H, K, d, h, L, N, O, P, Q, R, T, V, W, k i
	var l, X, Y, n, Z, aa, ab, ac, ad, o, ae, af, ag i
	var ah, ai, aj, ak, al j
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ah = Fn47993(m, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = Fn51879(m, l0, r, ah)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	ai = m.T0[z].(func(*base.Module, i) j)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+12)) = u(ai)
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	aj = m.T0[F].(func(*base.Module, i) j)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+16)) = u(aj)
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if h == 0 {
		goto f
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if L&N != 0 {
		goto b
	}
c:
	X = 0
	*B(p.Add(a, v(u(l0))+9)) = b(X)
	Fn47992(m, c+4, l1, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = l0 + 20
	Z = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < Z {
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
g:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ak
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = ab
d:
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 52, 4)))
	al = m.T0[af].(func(*base.Module, i) j)(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(al != 0))
e:
	m.G0 = c + 16
	return e
a:
	return 0
b:
	T = 1
	*B(p.Add(a, v(u(l0))+9)) = b(T)
	V = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < V {
		goto h
	}
	W = *I(p.Add(a, v(u(l0))+20))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+24)) = k
	goto d
f:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if O != 1 {
		goto i
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	if P == 0 {
		goto c
	}
	goto b
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1690, 1))))
	if R != 1 {
		goto c
	}
	goto b
h:
	l = 0
	*B(p.Add(a, v(u(l0))+31)) = b(l)
	*B(p.Add(a, v(u(l0))+20)) = b(l)
	goto d
}
func Fn53061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, K, L, n, N, O, o, d, P, Q, q i
	var R, S, T, V, W, e, X, Y, Z, aa, ab, ac i
	var ad, f, h, r, c, s, t, g, w, x, y, z, A, l, ae, B j
	var C j
	_, _ = E, ab
	D = m.G0
	b = D - 592
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l1
	E = Fn9423(m, b+48, 512, 175013, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 3993
	*I(p.Add(a, v(u(b))+40)) = 518332
	ad = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+24)) = ad
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, G, b+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = Fn52870(m, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, k[25]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	Fn52871(m, b+568, n+16, b+591)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 576, 8)))
	r = 0
	c = 32
	s = j(v(f) >> (uint(c) % 64))
	t = j(v(h) >> (uint(c) % 64))
	g = 4294967295
	w = f & g
	x = h & g
	y = w * x
	z = j(v(y)>>(uint(c)%64)) + w*t
	A = z&g + s*x
	*J(p.Add(a, v(u(b))+8)) = r*h + r*f + s*t + j(v(z)>>(uint(c)%64)) + j(v(A)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = A<<(uint(c)%64) | y&g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	l = *J(p.Add(a, v(u(b))+568))
	ae = *J(p.Add(a, v(u(b))+8))
	B = f - l*ae
	if v(B) < v(l) {
		goto c
	}
	C = l
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O+base.I32_wrap_i64(B-C)<<2)), 0, 4)))
	if o == 0 {
		goto e
	}
	d = o
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Q = Fn9471(m, P, b+48)
	a = m.M
	if Q == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if q != 0 {
		d = q
		goto f
	}
e:
	R = Fn9471(m, l0, 305464)
	a = m.M
	if R == 0 {
		goto b
	}
	Fn53932(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	W = 0
	e = *I(p.Add(a, k[25]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(W))
	X = base.AtomicLoad32_8u(m, e, i(28))
	if X != 1 {
		goto h
	}
	Y = 0
	base.AtomicStore32_8(m, e, i(28), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[26])) = ac + 1
h:
	m.G0 = b + 592
	return
a:
	return
g:
	Fn53842(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn53918(m, d, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	C = 0
	goto d
}
func Fn53519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, J, b, K, q, r, s, L, t, w, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, x, aa, c, d, ab, e, y, ac, z, ad i
	var A, g, h, k, C, D, E, F, G, l, n, ae, af, ag, H, ah i
	var ai, f i
	var aj, ak j
	o = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if q < o {
		goto e
	}
	r = q
f:
	if r == 0 {
		f = o
		goto a
	}
	s = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if t < s {
		goto g
	}
	w = t
h:
	if w == 0 {
		f = s
		goto a
	}
	Fn53197(m, b+20, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	Fn53198(m, b+20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn53197(m, b+8, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn53198(m, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	x = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if c < x {
		goto j
	}
	d = c
k:
	ab = *I(p.Add(a, v(u(b))+12))
	e = i(*S(p.Add(a, v(u(b))+19)))
	if e < 0 {
		goto l
	}
	y = e
m:
	if d != y {
		n = x
		goto n
	}
	ac = *I(p.Add(a, v(u(b))+20))
	if c < 0 {
		goto o
	}
	z = b + 20
p:
	ad = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto q
	}
	A = b + 8
r:
	g = 0
	if d == g {
		l = g
		goto d
	}
	h = z
	k = A
	C = d
s:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if D != E {
		goto t
	}
	F = 1
	G = C + -1
	if G != 0 {
		h = h + F
		k = k + F
		C = G
		goto s
	}
	l = g
d:
	n = base.B2i32(l == 0)
n:
	if -1 < e {
		H = c
		goto u
	}
	ae = *I(p.Add(a, v(u(b))+8))
	af = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ae, af&2147483647)
	a = m.M
	ag = i(*B(p.Add(a, v(u(b))+31)))
	H = ag
u:
	if -1 < base.I32_extend8_s(H) {
		f = n
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+20))
	ai = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
	f = n
a:
	m.G0 = b + 32
	return f
e:
	r = K
	goto f
g:
	w = L
	goto h
c:
	return 0
b:
	W = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < X {
		goto v
	}
	Y = *I(p.Add(a, v(u(b))+20))
	Z = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto c
i:
	R = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < T {
		goto w
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, U, V&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
j:
	d = aa
	goto k
l:
	y = ab
	goto m
o:
	z = ac
	goto p
q:
	A = ad
	goto r
t:
	l = D - E
	goto d
}
func Fn54805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, D, E, e, g, r, s, F, G, t, h, k, l, c, w, x i
	var y, H, K, L, n, o, z, d, N, O, P, Q, R i
	var f, A, S, C j
	_ = P
	q = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = f
	*B(p.Add(a, v(u(l0))+28)) = b(q)
	*I(p.Add(a, v(u(l0))+24)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = l2
	*I(p.Add(a, v(u(l0))+48)) = -1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 320, 4)))
	if D != 0 {
		goto b
	}
	Fn53123(m, l0, 21, 505868, 5480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+56))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	A = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(r)+16) <= v(A) {
		h = g
		k = g
		l = r
		C = A
		goto c
	}
	s = Fn59052(m, e, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = *I(p.Add(a, v(u(e))+20))
	S = j(*U(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4))))
	h = t
	k = s
	l = G
	C = S
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + 16
	c = k + l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = 23251
	*I(p.Add(a, v(u(c))+8)) = 23252
	w = 23253
	*I(p.Add(a, u(c))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if v(base.I64_extend_i32_u(x)+24) <= v(C) {
		n = h
		o = x
		z = w
		goto d
	}
	y = Fn59052(m, e, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	L = *I(p.Add(a, u(c)))
	n = y
	o = K
	z = L
d:
	d = n + o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 17179869184
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = o + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 4
	*I(p.Add(a, u(d))) = c
	N = m.T0[z].(func(*base.Module, i, i) i)(m, c, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = d
	*I(p.Add(a, v(u(d))+4)) = N
	P = Fn53903(m, l1, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return l0
b:
	Fn58989(m, 203624, 505868, 5478)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54978(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, k, f, z, A, B, C, D, W, E, X, F, c, G i
	var d, g, Y, Z, l, H, J, K, L, n, aa, ab, h, e, o, N i
	var O, ac, ad, j, P, Q, R, q, r, S, T, s, ae, U, V, t i
	var w, af i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if x != b {
		goto c
	}
	h = b
	e = b
	o = l0 + 20
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	N = (h - e) >> 2
	if u(N) < 3 {
		q = h
		r = e
		S = N
		goto d
	}
	O = e
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9018(m, ac, 4096)
	a = m.M
	ad = *I(p.Add(a, v(u(l0))+4))
	j = ad + 4
	*I(p.Add(a, v(u(l0))+4)) = j
	P = *I(p.Add(a, v(u(l0))+8))
	Q = 2
	R = (P - j) >> (uint(Q) % 32)
	if u(Q) < u(R) {
		O = j
		goto e
	}
	q = P
	r = j
	S = R
d:
	switch S + -1 {
	case 0:
		T = 64
		goto b
	case 1:
		goto f
	default:
	}
g:
	if r == q {
		goto h
	}
	s = r
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9018(m, ae, 4096)
	a = m.M
	U = s + 4
	if U != q {
		s = U
		goto i
	}
h:
	V = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+8))
	if V == t {
		goto j
	}
	*I(p.Add(a, v(u(l0))+8)) = t + (V-t+3)&-4
j:
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, w, af-w)
	a = m.M
k:
	return l0
c:
	y = l0 + 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = 5
	z = 134217724
	A = b + i(u(k)>>(uint(f)%32))&z
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = 127
	D = B + k&C<<(uint(f)%32)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = W + k
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(E)>>(uint(f)%32))&z)), 0, 4)))
	F = X + E&C<<(uint(f)%32)
	if D == F {
		h = x
		e = b
		o = y
		goto a
	}
	c = A
	G = B
	d = D
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if g == 0 {
		l = G
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = g
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn9018(m, g, Y-g)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = Z
m:
	H = d + 32
	if H-l != 4096 {
		K = c
		L = l
		n = H
		goto n
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = c + 4
	L = J
	n = J
n:
	if n != F {
		c = K
		G = L
		d = n
		goto l
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, v(u(l0))+8))
	h = ab
	e = aa
	o = y
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = T
	goto g
f:
	T = 128
	goto b
}
func Fn55567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, K, L, N, O, P, h, Q, R, r, S, s, e, f, t i
	var g, w, l, T, b, x, y, V, z, n, o, W, q, A, C, X i
	var Y, Z, D, d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var E, am, an i
	var ao, ap, F, aq, G, ar j
	_, _ = T, aj
	H = m.G0
	c = H - 16
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if L == N {
		E = 0
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1284
	*I(p.Add(a, v(u(c))+8)) = 514833
	ao = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ao
	Fn52839(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l2))+4))
	h = P + -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(Q) <= u(h) {
		goto e
	}
	R = *I(p.Add(a, v(u(l0))+32))
	r = R + i(u(h)>>3)&536870908
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(S) | j(i(1)<<(uint(h)%32)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if s == 0 {
		goto b
	}
	e = l0 + 44
	f = *I(p.Add(a, v(u(l2))+4))
	t = l0 + 48
	g = s
	w = t
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	T = base.B2i32(u(l) < u(f))
	if u(l) < u(f) {
		goto g
	}
	b = g
h:
	if u(l) < u(f) {
		goto i
	}
	x = 0
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 4)))
	if y != 0 {
		g = y
		w = b
		goto f
	}
	if b == t {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(f) < u(V) {
		goto b
	}
	z = *I(p.Add(a, v(u(b))+4))
	if z != 0 {
		goto k
	}
	n = b
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != W {
		n = o
		goto l
	}
	C = o
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if X != b {
		goto n
	}
	*I(p.Add(a, u(e))) = C
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = Y + -1
	Z = *I(p.Add(a, v(u(e))+4))
	Fn15374(m, Z, b)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if D == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 4)))
	if aa == 0 {
		goto c
	}
	ap = *J(p.Add(a, v(u(d))+408))
	F = ap + base.I64_extend_i32_u(D)
	aq = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 420, 4))))
	G = F & (0 - aq)
	*J(p.Add(a, v(u(d))+408)) = F - G
	ar = *J(p.Add(a, v(u(d))+384))
	*J(p.Add(a, v(u(d))+384)) = j(v(G)>>20) + ar
c:
	*I(p.Add(a, v(u(l1))+48)) = 0
	ab = i(*B(p.Add(a, v(u(l1))+38)))
	ac = Fn55555(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ae))
	af = base.AtomicLoad32_8u(m, l0, i(28))
	if af != 1 {
		goto o
	}
	ag = 0
	base.AtomicStore32_8(m, l0, i(28), ag)
	ah = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[26])) = ak + 1
o:
	al = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l1))+4)) = al
	E = ac
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = am
	m.G0 = c + 16
	return E
e:
	Fn58989(m, 112113, 340753, 261)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	b = w
	goto h
i:
	x = 4
	goto j
k:
	q = z
p:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if A != 0 {
		q = A
		goto p
	}
	C = q
	goto m
}
func Fn55674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, c, q, r, s, t, d, e, w, x, y, z, A, C i
	var D, f, E, F, g, G, h, H, J, j, l, K, L, N, O, P i
	var Q, R i
	_, _, _, _, _ = w, A, H, N, P
	n = 0
	o = m.G0
	b = o - 1072
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18514196, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 47
	r = *I(p.Add(a, k[27]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = r
	s = *I(p.Add(a, k[28]))
	t = i(*S(p.Add(a, k[29])))
	if t < n {
		goto c
	}
	d = 18405948
d:
	if q != 0 {
		goto e
	}
	e = d
f:
	*I(p.Add(a, v(u(b))+32)) = e
	w = Fn9423(m, b+560, 512, 172942, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn57620(m, b+560)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	if u(l1) <= 511 {
		goto h
	}
	A = Fn52236(m, l0, b+560, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 1072
	return
c:
	d = s
	goto d
e:
	e = c
	goto f
a:
	return
h:
	Fn58989(m, 861886, 509718, 206)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = 0
	f = *I(p.Add(a, k[30]))
	E = *I(p.Add(a, k[28]))
	F = i(*S(p.Add(a, k[29])))
	if F < D {
		goto i
	}
	g = 18405948
j:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if G != 0 {
		goto k
	}
	h = g
l:
	H = Fn52236(m, b+48, h, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *I(p.Add(a, k[27]))
	l = b + 48
	K = Fn9478(m, l)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+l+-1)), 0, 1))))
	if L != 47 {
		goto m
	}
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(b))) = b + 48
	N = Fn9423(m, l0, l1, 172730, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	g = E
	goto j
k:
	h = f
	goto l
m:
	*I(p.Add(a, v(u(b))+24)) = j
	*I(p.Add(a, v(u(b))+20)) = 47
	*I(p.Add(a, v(u(b))+16)) = b + 48
	P = Fn9423(m, l0, l1, 172942, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn56541(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, g, w, x, y, z, A, C, D, E, h, F, G, J, K, L i
	var k, N, O, P, Q, R, l, S, T, U, V, W, n, X, Y, Z i
	var aa, ab, o, ac, ad, ae, af, ag, f, ah, q, ai, aj, ak, al, am i
	var an, ao, ap, aq, e, r, s, t, ar, as, at, au, av, aw, ax, ay i
	var az, aA i
	_ = az
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, g, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	C = Fn56519(m, A, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 5, 1))))
	if E&32 == 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 2))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	K = m.T0[J].(func(*base.Module, i, j, i) i)(m, h, base.I64_extend_i32_u(l4<<16|F&1023+65536), 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
b:
	return
a:
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	S = i(*B(p.Add(a, v(u(l3))+8)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	V = m.T0[U].(func(*base.Module, i, d) i)(m, l, base.F64_convert_i32_u(S))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	X = *I(p.Add(a, v(u(l3))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	aa = m.T0[Z].(func(*base.Module, i, d) i)(m, n, base.F64_convert_i32_u(X))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	ac = i(*H(p.Add(a, v(u(l3))+9)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	af = m.T0[ae].(func(*base.Module, i, d) i)(m, o, base.F64_convert_i32_u(ac))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	ai = *I(p.Add(a, u(l3)))
	if ai == 0 {
		goto f
	}
	aj = m.T0[q].(func(*base.Module, i, d) i)(m, f, d(1))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	am = *I(p.Add(a, u(l3)))
	an = Fn56542(m, al, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto d
	}
	goto b
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 2))))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, j, i) i)(m, k, base.I64_extend_i32_u(N&1023), 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	goto c
d:
	az = Fn26892(m, l0, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
f:
	ap = m.T0[q].(func(*base.Module, i, d) i)(m, f, d(0))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if s == r {
		goto g
	}
	t = s + r
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	at = ar | as
	*B(p.Add(a, u(t))) = b(at)
h:
	goto d
g:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if au != 1 {
		goto i
	}
	av = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(av)
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = ay
i:
	goto h
}
func Fn56804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, G, c, r, s, K, L, t, N, w, x, O, P, Q, y, d i
	var o, g, z, A, R, S, T, C, D, V, W, X, l, E, Y, Z i
	var q, aa, F, ab, ac, ad, ae, af, ag, ah, n, ai, aj i
	var k, e, ak j
	_, _, _, _, _, _ = K, O, R, V, ag, ai
	f = 0
	G = m.G0
	c = G - 1152
	m.G0 = c
	r = c + 16
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	s = c + 28
	*I(p.Add(a, u(r))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = k
	*I(p.Add(a, v(u(c))+12)) = s
	K = 20
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	t = 1
	N = L + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(N))
	w = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	x = c + 572
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = k
	*I(p.Add(a, v(u(c))+556)) = x
	O = 564
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	Q = P + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(Q))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l3 == 0 {
		l = l1
		goto d
	}
	d = c + 8
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	z = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	A = c + 572
	*I(p.Add(a, v(u(d))+548)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(z))) = A
	R = 556
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	T = S + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(T))
	*J(p.Add(a, u(d))) = e
	C = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	D = c + 28
	*I(p.Add(a, v(u(d))+4)) = D
	*I(p.Add(a, u(C))) = D
	V = 12
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	X = W + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(X))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	l = d
d:
	E = 1
	Y = Fn53299(m, c+1148, y, E, 3, l, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	q = 0
	if l3 == q {
		n = q
		goto b
	}
	Fn57561(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = q
b:
	ai = Fn53157(m, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	m.G0 = c + 1152
	return n
a:
	af = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = Fn53157(m, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
c:
	return 0
e:
	F = Fn54450(m, l0, l2, 113, 0, l, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4)))
	Fn53483(m, y, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l3 == 0 {
		n = F
		goto b
	}
	Fn57561(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = F
	goto b
}
func Fn56941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, C, D, b, E, F, n, o, q, r, e, s, G, g, t i
	var H, w, h, x, J, y, z, j, l, K, L, N, O, A, P, Q i
	var c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d&240 != 32 {
		goto e
	}
	f = *I(p.Add(a, u(l0)))
	if d&24576 == 0 {
		goto f
	}
	C = Fn56891(m, f, d, l0+60, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	return C
a:
	return c
e:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if N != O {
		goto g
	}
	return 0
f:
	b = 0
	E = *I(p.Add(a, v(u(l0))+28))
	if u(E) < 2 {
		n = b
		goto h
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	n = i(u(F&2) >> 1)
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == o {
		c = b
		goto a
	}
	q = 15
	r = d & q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	s = e & q
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(r*5+s)), 11176384, 1))))
	if G != 0 {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 264, 4)))
	if g == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6240, 4)))
	if t != 0 {
		w = t
		goto i
	}
	H = *I(p.Add(a, v(u(g))+v(k[31])))
	w = H
i:
	if e&256 == 0 {
		goto c
	}
	if w < 1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 264, 4)))
	if h == 0 {
		c = b
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6240, 4)))
	if x != 0 {
		y = x
		goto j
	}
	J = *I(p.Add(a, v(u(h))+v(k[31])))
	y = J
j:
	if y < 1 {
		c = b
		goto a
	}
c:
	z = d & 512
	j = d & 2048
	if j != 0 {
		goto k
	}
	if i(u(z)>>9)|n != 0 {
		c = b
		goto a
	}
k:
	if j != 0 {
		goto l
	}
	if e&512 != 0 {
		c = b
		goto a
	}
l:
	if e&2048 != 0 {
		c = b
		goto a
	}
	l = 0
	if base.B2i32(e&1024 == l)|base.B2i32(z == l) == l {
		c = b
		goto a
	}
	if j != 0 {
		goto b
	}
	if e&256 == 0 {
		goto b
	}
	if r != 3 {
		goto b
	}
	if s != 3 {
		goto b
	}
	K = Fn56942(m, l2, f, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		c = b
		goto a
	}
b:
	return 1
d:
	return 0
g:
	A = 15
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d&A*5+P&A)), 11176384, 1))))
	c = base.B2i32(Q == 0)
	goto a
}
func Fn57210(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, r, f, s, t, w, x, g, y, z, A, B, C, D i
	var E i
	var c, F, e, G, h, d, k, H, K, l, n j
	_, _ = t, z
	o = m.G0
	b = o - 320
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, 0, 18469336, 8)))
	if c == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if F == c {
		goto b
	}
	Fn57214(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if r != 0 {
		goto c
	}
	e = *J(p.Add(a, v(u(l0))+40))
	G = *J(p.Add(a, v(u(l0))+48))
	if e != G {
		goto d
	}
	if c == e {
		goto b
	}
	*J(p.Add(a, v(u(l0))+48)) = c
	h = 20
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = j(v(e) >> (uint(h) % 64))
	*J(p.Add(a, v(u(b))+152)) = j(v(c) >> (uint(h) % 64))
	f = Fn57215(m, b+168, 3, 13885, b+160, b+152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	t = Fn59015(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *J(p.Add(a, v(u(l0))+48))
	k = *J(p.Add(a, v(u(l0))+40))
	if v(k) <= v(d) {
		goto e
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
	l = d
	n = k
f:
	if v(n) < v(l) {
		goto g
	}
b:
	m.G0 = b + 320
	return
g:
	Fn58989(m, 13065, 502953, 270)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 925306, 502953, 263)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 13176, 502953, 246)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 925306, 502953, 245)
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
e:
	x = *I(p.Add(a, v(u(l0))+56))
	if x != 0 {
		goto h
	}
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, v(u(b))+160)) = j(v(d) >> 20)
	g = Fn53203(m, b, 3, 13887, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	z = Fn59015(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	H = *J(p.Add(a, v(u(l0))+40))
	K = *J(p.Add(a, v(u(l0))+48))
	l = K
	n = H
	goto f
}
func Fn57587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, g, k, l, n, d, o, e, q, r, s, t, h, f i
	_ = q
	j = m.G0
	c = j - 144
	m.G0 = c
	g = Fn9213(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if l1 != 0 {
		goto f
	}
	if g != 0 {
		goto d
	}
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = t & 57344
	if h == 40960 {
		goto h
	}
	if h == 32768 {
		goto i
	}
	if h != 16384 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 6
a:
	f = 1
b:
	m.G0 = c + 144
	return f
c:
	return 0
k:
	s = 1
	*B(p.Add(a, u(l1))) = b(s)
	goto g
d:
	n = m.G4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if d == 37 {
		goto l
	}
	if d == 44 {
		goto e
	}
	if d == 54 {
		goto e
	}
	if d != 2 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2
	f = 0
	goto b
f:
	l = base.B2i32(g == 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(l)
	if g == 0 {
		goto k
	}
	goto d
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
	f = 0
	goto b
e:
	if l1 == 0 {
		goto n
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(o)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 3
	goto a
m:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	q = Fn57589(m, l0, 98885, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = e
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 5
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 7
	goto a
}
func Fn57722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, s, c, g, t, w, x, y, l, n, o, z, A, C, D i
	var E, q, F, G, K, L i
	var d, N, r, O, P, Q, R, S, T, U, V, W, X j
	e = l2
	d = l3
	f = 0
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	*J(p.Add(a, v(u(l0))+232)) = N + 1
	s = *I(p.Add(a, v(u(l0))+64))
	c = *I(p.Add(a, v(u(l0))+184))
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 38, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 8))) = r
	g = 8
	t = l5<<(uint(g)%32) | i(u(l5)>>(uint(g)%32))
	*H(p.Add(a, v(u(c))+24)) = h(t)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+54)), 0, 2))) = h(f)
	O = *J(p.Add(a, base.MemoryEA(m, 0, 11179680, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 94, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, 0, 11179688, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, 0, 11179696, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 8))) = Q
	w = i(*H(p.Add(a, base.MemoryEA(m, 0, 11179704, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+118)), 0, 2))) = h(w)
	x = 32888
	*H(p.Add(a, v(u(c))+41)) = h(x)
	y = 5
	*B(p.Add(a, v(u(c))+51)) = b(y)
	l = 2
	*B(p.Add(a, v(u(c))+39)) = b(l)
	*B(p.Add(a, v(u(c))+43)) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	o = n + -128
	if o == f {
		goto b
	}
	base.MemoryFill(m, c+120, i(0), o)
b:
	z = 112
	*B(p.Add(a, base.MemoryEA(m, v(u(c+n+-11)), 0, 1))) = b(z)
	A = 0
	C = *I(p.Add(a, k[32]))
	D = 99
	*B(p.Add(a, base.MemoryEA(m, v(u(c+C+-9)), 0, 1))) = b(D)
	*B(p.Add(a, v(u(c))+65)) = b(e)
	E = i(u(e) >> 8)
	*B(p.Add(a, v(u(c))+64)) = b(E)
	*B(p.Add(a, v(u(c))+63)) = b(d)
	R = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+62)) = b(R)
	S = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+61)) = b(S)
	T = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+60)) = b(T)
	U = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+59)) = b(U)
	V = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+58)) = b(V)
	W = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+57)) = b(W)
	X = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+56)) = b(X)
	if s != 0 {
		goto c
	}
	q = A
d:
	F = *I(p.Add(a, k[33]))
	G = Fn57753(m, q, c, l1, F, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	Fn58989(m, 0, 515924, 419)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return c
c:
	q = l0 + 64
	goto d
a:
	return 0
}
func Fn57956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, U, V, o, q, r, s, W, t, X, c, Y, e, w, x, Z i
	var aa, y, z, A, C, f, b, ab, D, ac, d, E, ad, g, F, G i
	var h, J, K, L, ae, af, j, N, O, P, Q, ag, k, R, l, n i
	var ah, ai i
	if l0 == 0 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if T&4 == 0 {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-6)), 0, 1))))
	if U&64 == 0 {
		o = 255
		goto f
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-7)), 0, 1))))
	o = V
f:
	q = o & 255
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	s = r + l2*12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 2))))
	if X&4095 != 0 {
		goto g
	}
	c = t & 32767
h:
	if q != 255 {
		goto i
	}
	f = c
b:
	b = f & 65535
j:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	if u(i(u(ab<<8|D)>>1)&1023) <= u(b) {
		goto k
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-6)), 0, 1))))
	d = ac & 64
	if D&1 == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	g = 0
n:
	if d != 0 {
		goto o
	}
	F = -7
p:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1+(F-b))), 0, 1))))
	if -1 < G {
		k = g
		R = G
		goto c
	}
	l = g
	n = -1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	return l
k:
	Fn58989(m, 1444319, 340853, 147)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 502297, 340853, 146)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l1 == 0 {
		goto q
	}
	b = l2
	goto j
g:
	c = i(u(t) >> 16)
	goto h
i:
	if c == 0 {
		f = 0
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	e = Y
	w = c
	x = c
r:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r+Z*12)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 21, 1))))
	z = -1
	A = x - base.B2i32(u(y) <= u(q))&base.B2i32(u((y+z)&255) < 254)
	C = w + z
	if C != 0 {
		e = e + 2
		w = C
		x = A
		goto r
	}
	f = A
	goto b
c:
	l = k
	n = R - k
	goto d
l:
	h = 0
	if b == h {
		j = h
		N = h
		goto s
	}
	if d != 0 {
		goto t
	}
	J = -6
u:
	K = b << 1
	L = l1 + (J - K)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))))
	j = ae<<8&16128 | af
	N = K
s:
	if d != 0 {
		goto v
	}
	O = -6
w:
	P = l1 + (O - N)
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(P+-2)), 0, 1))))
	if 0 <= Q {
		goto x
	}
	l = j
	n = -1
	goto d
m:
	if d != 0 {
		goto y
	}
	E = -6
z:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+(E-b))), 0, 1))))
	g = ad & 127
	goto n
y:
	E = -7
	goto z
o:
	F = -8
	goto p
t:
	J = -7
	goto u
x:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+-1)), 0, 1))))
	k = j
	R = Q<<8&16128 | ag
	goto c
v:
	O = -7
	goto w
e:
	return 0
}
func Fn58508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, c, r, d, s, t, w, g, h, x, y, z, j, A, B i
	var C, D, k, E, F, G, H, J, K, f, L, N, O, l, n, o i
	var P, Q, R, e i
	_, _, _ = y, F, Q
	q = m.G0
	b = q - 656
	m.G0 = b
	c = Fn53374(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 508, 4))) = d
	*I(p.Add(a, v(u(b))+472)) = d
	Fn57676(m, 1, d, d, b+472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.MemoryFill(m, b+544, i(0), i(111))
	t = Fn57668(m, b+472, 1, b+544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	g = 1
	h = Fn53384(m, b+320, g, 12877, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	y = Fn59015(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = g
b:
	m.G0 = b + 656
	return e
a:
	return 0
c:
	j = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	C = Fn53282(m, A, B|8192, b+544, 1, j, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	k = Fn53384(m, b+168, 1, 12878, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150416
	F = Fn59015(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 1
	goto b
d:
	H = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(c))+112)) = H | 8192
	J = *I(p.Add(a, v(u(c))+20))
	K = *I(p.Add(a, v(u(b))+472))
	f = Fn53471(m, J, K, b+476, b+512)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 10 {
		e = j
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = f
	N = Fn59013(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = N
	l = 1
	n = 16
	o = Fn58509(m, b+n, l, 12879, c+n, b+12, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	Q = Fn59015(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = l
	goto b
}
func Fn58807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, A, C, D, E, F, G, n, K, o, d, q, e, f, r i
	var s, L, t, g, w, x, N, y, O i
	var l j
	c = Fn9060(m, 1, 136)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l1
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l2
	A = 0
	C = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 2))) = h(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	E = D & 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c+50)), 0, 1))) = b(E)
	F = *I(p.Add(a, k[34]))
	*I(p.Add(a, v(u(c))+44)) = F & 131071
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), u(A))
	if u(l1+51200015) < 399999 {
		goto d
	}
	G = *I(p.Add(a, k[35]))
	if l1 != G {
		goto e
	}
d:
	n = 0
	*B(p.Add(a, v(u(c))+32)) = b(n)
	*I(p.Add(a, v(u(c))+28)) = n
	Fn53123(m, c+4, 60, 513647, 234)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	base.MemoryFill(m, c+60, i(0), i(48))
	return c
a:
	return 0
e:
	if 50799999 < u(l1+50800016) {
		goto f
	}
	o = 0
	*B(p.Add(a, v(u(c))+32)) = b(o)
	*I(p.Add(a, v(u(c))+28)) = o
	x = c + 4
g:
	Fn53123(m, x, 61, 513647, 236)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
c:
	Fn53123(m, y, 62, 513647, 238)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if d == 0 {
		q = 0
		*B(p.Add(a, v(u(c))+32)) = b(q)
		*I(p.Add(a, v(u(c))+28)) = q
		y = c + 4
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, u(d)))
	if e != f {
		goto h
	}
	t = 0
i:
	g = 0
	*B(p.Add(a, v(u(c))+32)) = b(g)
	*I(p.Add(a, v(u(c))+28)) = g
	l = 0
	*J(p.Add(a, v(u(c))+4)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+17)), 0, 8))) = l
	w = c + 4
	if t == g {
		y = w
		goto c
	}
	x = w
	goto g
h:
	r = Fn9494(m, f, l1, (e-f)>>2)
	a = m.M
	if r != 0 {
		goto j
	}
	s = e
k:
	L = *I(p.Add(a, v(u(d))+4))
	t = base.B2i32(s != L)
	goto i
j:
	s = r
	goto k
}
func Fn58971(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var W, G, J, X, Y, Z, Q, aL, R, aM, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, aN, ak, aO, aP, T, aQ, al, b, d, aR, aS, aT i
	var aU, aV, aW, K, am, an, ao, aX, aY, aZ, a0, a1, a2, h, ap, k i
	var t, e, l, z, a3, a4, a5, a6, a7, a8, L, aq, ar, as, a9, ba i
	var bb, bc, bd, be, n, A, F, N, at, au, av, aw, bf, bg, ax, bh i
	var bi, U, bj, ay, c, f, bk, bl, bm, bn, bo, bp, O, az, aA, aB i
	var bq, br, bs, bt, bu, bv, o, aC, q, w, g, r, C, bw, bx, by i
	var bz, bA, bB, P, aD, aE, aF, bC, bD, bE, bF, bG, bH, s, bI, V i
	var bJ, aG i
	var D, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	var bZ, aH, x, aI, E, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca j
	var cb, cc, cd, ce, cf, aJ, y, aK j
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	G = *I(p.Add(a, v(u(l0))+192))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	X = 24
	Y = 65280
	Z = 8
	if G != J<<(uint(X)%32)|J&Y<<(uint(Z)%32)|(i(u(J)>>(uint(Z)%32))&Y|i(u(J)>>(uint(X)%32))) {
		ad = 56
		goto j
	}
	Q = l1 + W
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 18, 1))))
	R = 8
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 19, 1))))
	aa = aL<<(uint(R)%32) | aM
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 30, 2))))
	ac = ab<<(uint(R)%32) | i(u(ab)>>(uint(R)%32))
	if ac&65535 != 0 {
		ag = aa
		ah = ac
		goto k
	}
	ad = aa
j:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 42, 2))))
	af = 8
	ag = ad
	ah = ae<<(uint(af)%32) | i(u(ae)>>(uint(af)%32))
k:
	ai = ah & 65535
	if ag == ai {
		goto l
	}
	aj = -1
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ak = l1 + ai
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-2)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+aj)), 0, 1))))
	T = l1 + aO<<8 + aP
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 2, 1))))
	if aQ&64 != 0 {
		goto m
	}
	al = 3
n:
	b = T + al
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d == 255 {
		goto o
	}
	if -1 < base.I32_extend8_s(d) {
		h = d
		goto a
	}
	if 191 < u(d) {
		goto p
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	h = d<<8&16128 | aR
a:
	aI = base.I64_extend_i32_u(h)
q:
	if v(aI) < v(l2) {
		V = aj
		goto g
	}
	A = T
r:
	F = A & (0 - aN)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	at = 24
	au = 65280
	av = 8
	if G != N<<(uint(at)%32)|N&au<<(uint(av)%32)|(i(u(N)>>(uint(av)%32))&au|i(u(N)>>(uint(at)%32))) {
		ax = 56
		goto s
	}
	aw = F + W
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 18, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 19, 1))))
	ax = bf<<8 | bg
s:
	if F+ax == A {
		goto h
	}
	if F == 0 {
		goto h
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-2)), 0, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+-1)), 0, 1))))
	U = F + bh<<8 + bi
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 2, 1))))
	if bj&64 != 0 {
		goto t
	}
	ay = 3
u:
	c = U + ay
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f == 255 {
		goto v
	}
	if -1 < base.I32_extend8_s(f) {
		o = f
		goto b
	}
	if 191 < u(f) {
		goto w
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	o = f<<8&16128 | bk
b:
	aK = base.I64_extend_i32_u(o)
x:
	if v(aK) < v(l2) {
		goto i
	}
	A = U
	goto r
l:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if bJ == G {
		goto y
	}
	aG = 0
z:
	return aG
g:
	return V
o:
	ap = 1
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	D = base.I64_extend_i32_u(k) & 255
	if 0 <= k {
		t = ap
		x = D
		goto e
	}
	if 4294967231 < u(k) {
		goto A
	}
	bK = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	t = 2
	x = D<<8&16128 | bK
e:
	e = b + ap + t
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	z = l & 255
	if -1 < l {
		n = z
		goto c
	}
	if 4294967231 < u(l) {
		goto B
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	n = z<<8&16128 | a3
c:
	aI = x<<32 | base.I64_extend_i32_u(n)
	goto q
m:
	al = 4
	goto n
p:
	if !(223 < u(d)) {
		aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		h = aS<<8 | d<<16&2031616 | aT
		goto a
	}
	if !(239 < u(d)) {
		aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		h = aU<<16 | d<<24&251658240 | aV<<8 | aW
		goto a
	}
	if !(247 < u(d)) {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
		am = 24
		an = 65280
		ao = 8
		h = K<<(uint(am)%32) | K&an<<(uint(ao)%32) | (i(u(K)>>(uint(ao)%32))&an | i(u(K)>>(uint(am)%32)))
		goto a
	}
	if !(251 < u(d)) {
		aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		h = d<<8 | aX | -1024
		goto a
	}
	if d != 254 {
		aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		h = d<<16 | aY<<8 | aZ | -131072
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	h = a0<<16 | a1<<8 | a2 | -16777216
	goto a
A:
	if !(4294967263 < u(k)) {
		bL = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		bM = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		t = 3
		x = bL<<8 | D<<16&2031616 | bM
		goto e
	}
	if 4294967279 < u(k) {
		goto C
	}
	bN = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	bO = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	bP = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	aH = bN<<16 | D<<24&251658240 | bO<<8 | bP
D:
	t = 4
	x = aH
	goto e
C:
	if !(4294967287 < u(k)) {
		bQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		bR = j(*B(p.Add(a, v(u(b))+2)))
		bS = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		bT = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
		t = 5
		x = bQ<<16 | bR<<24 | bS<<8 | bT
		goto e
	}
	if !(4294967291 < u(k)) {
		bU = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		t = 2
		x = D<<8 | bU | 4294966272
		goto e
	}
	if !(4294967293 < u(k)) {
		bV = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		bW = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		t = 3
		x = D<<16 | bV<<8 | bW | 4294836224
		goto e
	}
	bX = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	bY = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	bZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	aH = bX<<16 | bY<<8 | bZ | 4278190080
	goto D
B:
	if !(4294967263 < u(l)) {
		a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		n = a4<<8 | z<<16&2031616 | a5
		goto c
	}
	if !(4294967279 < u(l)) {
		a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		n = a6<<16 | z<<24&251658240 | a7<<8 | a8
		goto c
	}
	if !(4294967287 < u(l)) {
		L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
		aq = 24
		ar = 65280
		as = 8
		n = L<<(uint(aq)%32) | L&ar<<(uint(as)%32) | (i(u(L)>>(uint(as)%32))&ar | i(u(L)>>(uint(aq)%32)))
		goto c
	}
	if !(4294967291 < u(l)) {
		a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		n = z<<8 | a9 | -1024
		goto c
	}
	if !(4294967293 < u(l)) {
		ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		n = z<<16 | ba<<8 | bb | -131072
		goto c
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	n = bc<<16 | bd<<8 | be | -16777216
	goto c
i:
	V = A - l1
	goto g
E:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if bI != G {
		V = 0
		goto g
	}
	goto i
h:
	goto E
v:
	aC = 1
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	E = base.I64_extend_i32_u(q) & 255
	if 0 <= q {
		w = aC
		y = E
		goto f
	}
	if 4294967231 < u(q) {
		goto F
	}
	b0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	w = 2
	y = E<<8&16128 | b0
f:
	g = c + aC + w
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = r & 255
	if -1 < r {
		s = C
		goto d
	}
	if 4294967231 < u(r) {
		goto G
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	s = C<<8&16128 | bw
d:
	aK = y<<32 | base.I64_extend_i32_u(s)
	goto x
t:
	ay = 4
	goto u
w:
	if !(223 < u(f)) {
		bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		o = bl<<8 | f<<16&2031616 | bm
		goto b
	}
	if !(239 < u(f)) {
		bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		o = bn<<16 | f<<24&251658240 | bo<<8 | bp
		goto b
	}
	if !(247 < u(f)) {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
		az = 24
		aA = 65280
		aB = 8
		o = O<<(uint(az)%32) | O&aA<<(uint(aB)%32) | (i(u(O)>>(uint(aB)%32))&aA | i(u(O)>>(uint(az)%32)))
		goto b
	}
	if !(251 < u(f)) {
		bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		o = f<<8 | bq | -1024
		goto b
	}
	if f != 254 {
		br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		o = f<<16 | br<<8 | bs | -131072
		goto b
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	o = bt<<16 | bu<<8 | bv | -16777216
	goto b
F:
	if !(4294967263 < u(q)) {
		b1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		b2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		w = 3
		y = b1<<8 | E<<16&2031616 | b2
		goto f
	}
	if 4294967279 < u(q) {
		goto H
	}
	b3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	b4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	b5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aJ = b3<<16 | E<<24&251658240 | b4<<8 | b5
I:
	w = 4
	y = aJ
	goto f
H:
	if !(4294967287 < u(q)) {
		b6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		b7 = j(*B(p.Add(a, v(u(c))+2)))
		b8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
		b9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
		w = 5
		y = b6<<16 | b7<<24 | b8<<8 | b9
		goto f
	}
	if !(4294967291 < u(q)) {
		ca = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		w = 2
		y = E<<8 | ca | 4294966272
		goto f
	}
	if !(4294967293 < u(q)) {
		cb = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		cc = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		w = 3
		y = E<<16 | cb<<8 | cc | 4294836224
		goto f
	}
	cd = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	ce = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	cf = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aJ = cd<<16 | ce<<8 | cf | 4278190080
	goto I
G:
	if !(4294967263 < u(r)) {
		bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		by = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		s = bx<<8 | C<<16&2031616 | by
		goto d
	}
	if !(4294967279 < u(r)) {
		bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
		s = bz<<16 | C<<24&251658240 | bA<<8 | bB
		goto d
	}
	if !(4294967287 < u(r)) {
		P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 4)))
		aD = 24
		aE = 65280
		aF = 8
		s = P<<(uint(aD)%32) | P&aE<<(uint(aF)%32) | (i(u(P)>>(uint(aF)%32))&aE | i(u(P)>>(uint(aD)%32)))
		goto d
	}
	if !(4294967291 < u(r)) {
		bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		s = C<<8 | bC | -1024
		goto d
	}
	if !(4294967293 < u(r)) {
		bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		s = C<<16 | bD<<8 | bE | -131072
		goto d
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	s = bF<<16 | bG<<8 | bH | -16777216
	goto d
y:
	aG = -1
	goto z
}
func Fn59401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, P, b, Q, r, e, s, k, t, g, R, S, c, T, w, U i
	var V, W, X, Y, Z, l, aa, ab, x, ac, ad, y, n, d, ae, af i
	var ag, o, z, ah, A, ai, B, C, q, aj, D, E, ak, F, al, G i
	var H, h, J, am, K, L, an, N, O, f i
	j = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j < Q {
		f = j
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r < 1 {
		f = j
		goto a
	}
	e = l0 + 16
	s = 0
	k = s
	t = r
	g = s
g:
	if t <= g {
		c = 0
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k)), 0, 4)))
	c = S
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = c
	V = m.T0[U].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(b))) = X
	Y = Fn60056(m, w, b, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if l == 0 {
		goto d
	}
	if c == 0 {
		goto i
	}
	aa = Fn9471(m, c, l)
	a = m.M
	if aa == 0 {
		goto d
	}
i:
	Fn60633(m, e, l, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	x = 1
	ac = Fn9471(m, c, 498523)
	a = m.M
	if ac != 0 {
		f = x
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+20))
	if ad < 1 {
		f = x
		goto a
	}
	y = 0
	n = y
	d = y
j:
	ae = *I(p.Add(a, v(u(l0))+28))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+n)), 0, 4)))
	ag = Fn9471(m, af, 261508)
	a = m.M
	if ag != 0 {
		goto c
	}
	o = 0
	if d < o {
		h = o
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if z <= d {
		h = o
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	A = d << 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+A)), 0, 4)))
	B = z + -1
	if u(B) <= u(d) {
		H = B
		goto k
	}
	C = d
	q = A
l:
	aj = *I(p.Add(a, v(u(e))+12))
	D = aj + q
	E = 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ak
	F = C + 1
	al = *I(p.Add(a, v(u(e))+4))
	G = al + -1
	if F < G {
		C = F
		q = q + E
		goto l
	}
	H = G
k:
	*I(p.Add(a, v(u(e))+4)) = H
	h = ai
e:
	if h == 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l0))+32))
	if J == 0 {
		goto c
	}
	m.T0[J].(func(*base.Module, i))(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
c:
	K = 1
	L = d + K
	an = *I(p.Add(a, v(u(l0))+20))
	if L < an {
		n = n + 4
		d = L
		goto j
	}
	f = K
a:
	m.G0 = b + 16
	return f
f:
	f = 0
	goto a
b:
	return 0
d:
	N = g + 1
	O = *I(p.Add(a, v(u(l0))+20))
	if N < O {
		k = k + 4
		t = O
		g = N
		goto g
	}
	goto f
	goto f
}
func Fn59547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, x, y, k, z, A, B, C, l, D, E, n, F, G, H, K i
	var d, o, L, N, O, P, Q, R, b, e, f, S, T, U, q, V i
	var W, r, X, Y, Z, s, aa, t, ab, ac, ad, c i
	var ae, af, w, ag, ah, g j
	_, _ = Q, T
	h = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if h < x {
		c = h
		goto b
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	z = *I(p.Add(a, v(u(l1))+28))
	if z < k {
		goto d
	}
	ae = *J(p.Add(a, v(u(l1))+32))
	w = ae + base.I64_extend_i32_u(k)
e:
	l = base.I32_wrap_i64(w)
f:
	D = Fn60585(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+40))
	F = *I(p.Add(a, v(u(l1))+28))
	if F < n {
		goto g
	}
	ag = *J(p.Add(a, v(u(l1))+32))
	g = ag + base.I64_extend_i32_u(n)
h:
	d = base.I32_wrap_i64(g)
	if l3 <= d {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, o, D)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn60581(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
b:
	return c
a:
	return 0
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	af = m.T0[B].(func(*base.Module, i) j)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	w = af
	goto e
i:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	e = d - l + 1
	f = b + e
	if f < 0 {
		goto j
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if f <= S {
		goto k
	}
j:
	T = Fn60648(m, l4, f, l6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	q = 0
	V = *I(p.Add(a, u(l6)))
	if q < V {
		c = q
		goto b
	}
	Fn60649(m, l4, b<<1+e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	s = m.T0[Z].(func(*base.Module, i, i, i, i, i, i, i) i)(m, r, l1, l, d, X+b<<2, e, l6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
	ab = *I(p.Add(a, u(l6)))
	if t < ab {
		c = t
		goto b
	}
	Fn60649(m, l4, s+b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn60583(m, l1, base.I64_extend32_s(g))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = s
	goto b
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ah = m.T0[H].(func(*base.Module, i) j)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = ah
	goto h
c:
	goto i
}
func Fn60109(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, d, e, f, y, n, z, A, C, D, E, g, h, o, j, q i
	var r, F, G, l, H, s, J, K, L, c, N, O, t, P, w, Q i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x != d {
		goto e
	}
	if d == 8 {
		goto f
	}
	e = d << 1
g:
	if e < 1 {
		goto c
	}
	f = e << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if d < 1 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if d < o {
		goto j
	}
	j = o
k:
	if j < e {
		goto l
	}
	q = e
m:
	r = q << 2
	if r == 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, F, r)
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if G == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 11206224 {
		goto a
	}
	H = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == H {
		goto n
	}
	J = *I(p.Add(a, k[36]))
	m.T0[s].(func(*base.Module, i, i))(m, J, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	L = 1
	*B(p.Add(a, v(u(l0))+12)) = b(L)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	c = Fn60392(m, 56)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if c == 0 {
		goto o
	}
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = t
	P = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(t)
o:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 1
	Q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+w<<2)), 0, 4))) = c
	return c
c:
	return 0
f:
	e = 32
	goto g
h:
	y = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if n == y {
		goto p
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	A = m.T0[n].(func(*base.Module, i, i) i)(m, z, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = A
q:
	if g == 0 {
		goto c
	}
	h = g
	goto i
p:
	D = Fn9055(m, f)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = D
		goto q
	}
b:
	return 0
j:
	j = d
	goto k
l:
	q = j
	goto m
n:
	Fn9058(m, l)
	a = m.M
	goto a
}
func Fn60964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, h, d, y, z, A, C, D, E, k, l, F, n, e, o i
	var q, r, s, G, t, f, w i
	var g, H j
	x = m.G0
	c = x - 352
	m.G0 = c
	base.MemoryFill(m, c, i(0), i(304))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+340)), 0, 1))) = b(h)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8))) = g
	*I(p.Add(a, v(u(c))+316)) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = g
	*J(p.Add(a, v(u(c))+332)) = g
	d = Fn60914(m, l0, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	base.MemoryFill(m, c, i(0), i(352))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 0
	z = Fn60963(m, c, l0, l1, l2, d, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	C = Fn60904(m, c, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = C
c:
	r = *I(p.Add(a, v(u(c))+300))
	if r == 0 {
		goto d
	}
	s = 0
	*I(p.Add(a, v(u(c))+300)) = s
	G = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+312)) = G
	*I(p.Add(a, v(u(c))+324)) = s
	t = 18399584
	*I(p.Add(a, v(u(c))+308)) = t
	*I(p.Add(a, v(u(c))+304)) = t
	f = r
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if w != 0 {
		f = w
		goto e
	}
d:
	m.G0 = c + 352
	return q
b:
	q = 0
	goto c
a:
	E = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	if k == 0 {
		goto f
	}
	l = 0
	*I(p.Add(a, v(u(c))+300)) = l
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	*I(p.Add(a, v(u(c))+312)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4))) = l
	n = 18399584
	*I(p.Add(a, v(u(c))+308)) = n
	*I(p.Add(a, v(u(c))+304)) = n
	e = k
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if o != 0 {
		e = o
		goto g
	}
f:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
}
func Fn61155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, w, c, o, x, d, y, z, g, h, A, C, e, D, E, F i
	var j, q, r, G, H, J, f, K, s, k, l, L, t i
	n = 0
	w = m.G0
	c = w - 1152
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	d = l2 + o<<8&32512 + x
	if -1 < o {
		g = n
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4)))
	g = z
e:
	h = l2 + g + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = h
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = h
	if u(d) <= u(h) {
		k = n
		goto c
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	e = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, l1, g, c+1148, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(c))+1148))
	if u(E) <= u(d) {
		goto h
	}
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 456, 4)))
	q = Fn9478(m, j)
	a = m.M
	if 64 < u(q) {
		goto i
	}
	r = j
j:
	*I(p.Add(a, u(c))) = r
	Fn52178(m, 126, 64, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(H+496)), 0, 4))) = 126
	t = 32738
k:
	m.G0 = c + 1152
	return t
b:
	L = *I(p.Add(a, v(u(c))+1148))
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(base.B2i32(L == d))
	t = l
	goto k
c:
	if k == 0 {
		goto l
	}
	base.MemoryCopy(m, l7, c+16, k)
l:
	l = 0
	goto b
d:
	if f != 0 {
		l = f
		goto b
	}
	k = e
	goto c
h:
	J = *I(p.Add(a, v(u(l1))+32))
	f = Fn55796(m, J, c+16, l3, l4, l5, c+1140)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if -1 < f {
		goto d
	}
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, l7, c+16, e)
m:
	s = *I(p.Add(a, v(u(c))+1148))
	*I(p.Add(a, u(l6))) = s
	if u(s) < u(d) {
		goto f
	}
	l = f
	goto b
a:
	return 0
i:
	r = j + q + -64
	goto j
	goto d
}
func Fn61852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, e, o, k, c, q, g, r, s, t, w, l, f, x, y, z i
	var A, h, d j
	n = m.G0
	e = n - 16
	m.G0 = e
	if l1 != 0 {
		goto d
	}
	k = 0
e:
	c = Fn61853(m, 18569360, e+12, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l0
	*I(p.Add(a, v(u(c))+28)) = k
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = A
	g = 0
	*B(p.Add(a, v(u(c))+84)) = b(g)
	h = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = h
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	d = 0
	*J(p.Add(a, v(u(c))+96)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = d
	*B(p.Add(a, v(u(c))+8)) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	w = r & t
	*B(p.Add(a, u(c))) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+152)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+192)) = h
	*I(p.Add(a, v(u(c))+24)) = g
	if l2 == g {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	l = 48
	if u(l3) < u(l) {
		goto g
	}
	f = l
h:
	*I(p.Add(a, v(u(c))+80)) = f
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c+32, l2, f)
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	y = x&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(y))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if z&1 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = c
a:
	m.G0 = e + 16
	return c
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = o
	goto e
f:
	return 0
b:
	*I(p.Add(a, v(u(c))+80)) = 0
	goto c
g:
	f = l3
	goto h
}
func Fn61950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var S u
	a := m.M
	var T, V, f, g, w, x, h, o, W, X, Y, y, Z, z, A, aa i
	var C, ab, ac, ad, D, ae, E, af, F, q, G, r, c, s, e, H i
	var J, K, L, j, l, N, O, ag, P, ah, ai, n, aj, ak, d, al i
	var am, an, ao, ap, aq, Q, R, ar, as, at, au, av, t i
	_ = ar
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if V == T {
		goto d
	}
	f = 164
	g = 1
e:
	S++
	if S&2047 == 0 {
		base.SpinRelax()
	}
	w = 0
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(18701436), 4)))))
	h = x + f
	o = h + -8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W == w {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if y != 0 {
		goto g
	}
	z = 0
h:
	if u(z+-1) < u(X) {
		A = 136
		goto i
	}
f:
	A = 128
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x+A+f+-140)), 0, 4)))
	if aa != l1 {
		goto j
	}
	C = h + -140
	ab = *I(p.Add(a, u(o)))
	if ab == 0 {
		q = C
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if D != 0 {
		goto l
	}
	E = 0
m:
	af = *I(p.Add(a, u(o)))
	if u(E+-1) < u(ac) {
		goto n
	}
	F = C
o:
	q = F
k:
	if l1 != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		t = g
		goto a
	}
j:
	ah = *I(p.Add(a, k[37]))
	if u(g) < u(ah) {
		f = f + 192
		g = g + 1
		goto e
	}
d:
	ai = 0
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(18701432), 4))), base.Ui32(i(1))))
	aj = *I(p.Add(a, k[37]))
	if u(aj) <= u(n) {
		goto r
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	d = ak + n*192
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn61902(m, d, l0, l1, al, am, an, 13)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = n
	ap = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = ap & 4260
	Fn61903(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	Q = 0
	*B(p.Add(a, v(u(d))+5)) = b(Q)
	R = 1
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Q, i(18701428), 4))), base.Ui32(R)))
	return n + R
a:
	return t
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = Z
	goto h
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1968, 4)))
	E = ae
	goto m
n:
	F = af
	goto o
p:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if G != 0 {
		goto s
	}
	N = l0
	O = 0
t:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	P = O - ag
	goto q
s:
	r = q + 1
	c = l0
	s = l1 + -1
	e = G
u:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != H {
		j = c
		l = e
		goto b
	}
	if H == 0 {
		j = c
		l = e
		goto b
	}
	if s == 0 {
		j = c
		l = e
		goto b
	}
	J = 1
	K = c + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L != 0 {
		r = r + J
		c = K
		s = s + -1
		e = L
		goto u
	}
	j = K
	l = 0
b:
	N = j
	O = l & 255
	goto t
r:
	as = 0
	at = i(*B(p.Add(a, k[38])))
	if at != 1 {
		t = as
		goto a
	}
	au = 0
	av = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = av + 1
	t = au
	goto a
c:
	return 0
}
func Fn62795(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, D, t, E, X, c, F, w, h, d, G, r, H, K, L, x i
	var y, N, O, Y, Z, e, s, f, P, aa, ab, ac, ad, l, n, z i
	var Q, ae, g, af, R, b, ag, S, o, T, ah, ai, aj, U, q, V i
	var ak, A, al, C i
	var am j
	W = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if D == W {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7568, 4)))
	*I(p.Add(a, v(u(l0))+v(k[40]))) = t
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7572, 4)))
	*I(p.Add(a, v(u(l0))+v(k[41]))) = E
	X = *I(p.Add(a, k[42]))
	if u(X) <= u(t) {
		goto e
	}
	c = D
	F = t
	w = E
j:
	h = c + F*4160
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 544, 8)))
	if am == 0 {
		q = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7576, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if G != 0 {
		goto k
	}
	l = c
	n = w
	z = 1
f:
	if z == 0 {
		q = l
		goto a
	}
	if 449 < u(n) {
		q = l
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[43])))
	C = Q + i(k[44])
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	g = n
l:
	if u(ae) < 3 {
		T = n
		goto m
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 1))))
	if af != 1 {
		goto n
	}
	b = 1
g:
	ag = *I(p.Add(a, v(u(C))+8))
	switch ag {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		S = 0
	}
t:
	o = S
c:
	if o == 0 {
		goto u
	}
	T = g
m:
	Fn62792(m, l0, h, T)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	ai = *I(p.Add(a, v(u(l0))+v(k[40])))
	*I(p.Add(a, v(u(l0))+v(k[45]))) = ai
	aj = *I(p.Add(a, v(u(l0))+v(k[41])))
	*I(p.Add(a, v(u(l0))+v(k[46]))) = aj + 1
	return 0
e:
	return 137
a:
	V = 0
	*I(p.Add(a, v(u(l0))+v(k[41]))) = V
	ak = *I(p.Add(a, v(u(l0))+v(k[40])))
	A = ak + 1
	*I(p.Add(a, v(u(l0))+v(k[40]))) = A
	al = *I(p.Add(a, k[42]))
	if u(A) < u(al) {
		c = q
		F = A
		w = V
		goto j
	}
	goto e
k:
	r = *I(p.Add(a, v(u(h))+196))
	H = base.B2i32(r == 0)
	K = h + 4
	L = d + 49
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 4)))
	y = i(*B(p.Add(a, v(u(d))+48)))
	N = *I(p.Add(a, v(u(d))+44))
	if N != 0 {
		goto v
	}
	O = H & y
	if r == 0 {
		s = O
		goto d
	}
	if y != 0 {
		s = O
		goto d
	}
	if x == r {
		goto w
	}
	f = 0
b:
	if f == 0 {
		q = c
		goto a
	}
	P = 1
	if G == P {
		l = c
		n = w
		z = P
		goto f
	}
	aa = Fn63403(m, d+376, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(l0))+v(k[41])))
	ad = *I(p.Add(a, k[47]))
	l = ad
	n = ac
	z = aa
	goto f
d:
	f = s
	goto b
v:
	if y == 0 {
		goto x
	}
	e = H ^ 1
i:
	switch N + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		s = 0
		goto d
	}
w:
	Y = Fn9479(m, K, L, x)
	a = m.M
	f = base.B2i32(Y == 0)
	goto b
x:
	if r == 0 {
		e = -1
		goto i
	}
	Z = Fn9479(m, K, L, x)
	a = m.M
	e = Z
	goto i
A:
	s = base.B2i32(0 < e)
	goto d
B:
	f = i(u(e) >> 31)
	goto b
z:
	f = base.B2i32(e < 1)
	goto b
y:
	f = base.B2i32(-1 < e)
	goto b
h:
	return 0
C:
	q = l
	goto a
u:
	U = g + 1
	*I(p.Add(a, v(u(l0))+v(k[41]))) = U
	if u(g) < 449 {
		g = U
		goto l
	}
	goto C
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	if u(g) < u(R) {
		b = -1
		goto g
	}
	b = base.B2i32(u(R) < u(g))
	goto g
r:
	S = base.B2i32(0 < b)
	goto t
s:
	o = i(u(b) >> 31)
	goto c
q:
	o = base.B2i32(b < 1)
	goto c
p:
	o = base.B2i32(-1 < b)
	goto c
o:
	o = base.B2i32(b == 0)
	goto c
}
func Fn63512(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, c, d, k, y, z, e, A, l, C, D, E, F, n i
	var f, G, o, H, q, g, J, r, K, L, N, O, P, Q, R, h i
	var s, S, j, T, V, W, t, X i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	*I(p.Add(a, v(u(l0))+444)) = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	*I(p.Add(a, v(u(l0))+448)) = w
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(x) <= u(b) {
		goto b
	}
	c = b
e:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(y) <= u(k) {
		goto b
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = z + k*896
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if A&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+448))
	if n == 0 {
		goto a
	}
	f = n
f:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(G) < u(f) {
		goto a
	}
	o = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701436), 4)))))
	q = H + f*192
	g = q + -192
	if g == o {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+-184)), 0, 1))))
	if J&128 != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+460))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, r, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		goto d
	}
	P = Fn63509(m, l0, e, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto g
	}
d:
	R = *I(p.Add(a, v(u(l0))+448))
	h = R + 1
	*I(p.Add(a, v(u(l0))+448)) = h
	if h != 0 {
		f = h
		goto f
	}
a:
	s = 1
	*I(p.Add(a, v(u(l0))+448)) = s
	S = *I(p.Add(a, v(u(l0))+444))
	j = S + s
	*I(p.Add(a, v(u(l0))+444)) = j
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(T) <= u(j)) {
		c = j
		goto e
	}
b:
	t = 1
	*I(p.Add(a, v(u(l0))+448)) = t
	X = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+444)) = X + t
	return 137
g:
	V = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+452)) = V
	W = *I(p.Add(a, v(u(l0))+448))
	*I(p.Add(a, v(u(l0))+456)) = W + 1
	return 0
c:
	return 0
}
func Fn63527(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, c, d, k, y, z, e, A, l, C, D, E, F, n i
	var f, G, o, H, q, g, J, r, K, L, N, O, P, Q, R, h i
	var s, S, j, T, V, W, t, X i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	*I(p.Add(a, v(u(l0))+344)) = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	*I(p.Add(a, v(u(l0))+348)) = w
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(x) <= u(b) {
		goto b
	}
	c = b
e:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(y) <= u(k) {
		goto b
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = z + k*768
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if A&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+348))
	if n == 0 {
		goto a
	}
	f = n
f:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(G) < u(f) {
		goto a
	}
	o = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701436), 4)))))
	q = H + f*192
	g = q + -192
	if g == o {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+-184)), 0, 1))))
	if J&128 != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+360))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, r, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		goto d
	}
	P = Fn63524(m, l0, e, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto g
	}
d:
	R = *I(p.Add(a, v(u(l0))+348))
	h = R + 1
	*I(p.Add(a, v(u(l0))+348)) = h
	if h != 0 {
		f = h
		goto f
	}
a:
	s = 1
	*I(p.Add(a, v(u(l0))+348)) = s
	S = *I(p.Add(a, v(u(l0))+344))
	j = S + s
	*I(p.Add(a, v(u(l0))+344)) = j
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(T) <= u(j)) {
		c = j
		goto e
	}
b:
	t = 1
	*I(p.Add(a, v(u(l0))+348)) = t
	X = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, v(u(l0))+344)) = X + t
	return 137
g:
	V = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, v(u(l0))+352)) = V
	W = *I(p.Add(a, v(u(l0))+348))
	*I(p.Add(a, v(u(l0))+356)) = W + 1
	return 0
c:
	return 0
}
func Fn63540(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, aj, ak, l, n, G, al, am, e, an, H, ao, o, ap, aq, K i
	var d, ar, L, f, N, q, as, O, at, g, c, au, r, av, s, t i
	var P, aw, ax, ay, Q, w, az, aA, R, x, y, aB, aC, aD, aE, aF i
	var aG, b, S, z, aH, aI, aJ, T, V, aK, aL, W, aM, aN, X, Y i
	var aO, aP, aQ, aR, Z, aS, aT, aU, aa, ab, ac, aV, ad, A, ae, aW i
	var af, C, D, aX, E, ag, aY, F, aZ, a0, a1, ah, a2 i
	var h, ai, a3 j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, v(u(l0))+96)) = k
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+100)) = aj
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(ak) <= u(k) {
		goto c
	}
	l = k
i:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(l)>>6)&67108860, i(18574988), 4)))))
	if n == 0 {
		goto c
	}
	G = l & 255
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(al) <= u(G) {
		goto c
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	e = am + G*3904
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	if an&3 != 2 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if ao == 0 {
		goto j
	}
	o = H + 40
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	ap = base.B2i32(h == 0)
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if aq != 1 {
		goto k
	}
	d = ap ^ 1
d:
	ar = *I(p.Add(a, v(u(o))+8))
	switch ar {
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
		L = 0
	}
q:
	f = L
b:
	if f == 0 {
		goto a
	}
j:
	N = *I(p.Add(a, v(u(l0))+100))
	if N == 0 {
		goto a
	}
	q = N
r:
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(as) < u(q) {
		goto a
	}
	O = 0
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(18701436), 4)))))
	g = at + q*192
	c = g + -192
	if c == O {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-184)), 0, 1))))
	if au&128 != 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+112))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if u(av) < 2 {
		goto s
	}
	s = r + 64
	t = g + -168
	P = 128
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if aw != 0 {
		goto t
	}
	x = P
	y = t
f:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t+x)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 656, 4)))
	aD = i(*B(p.Add(a, v(u(s))+12)))
	aE = *I(p.Add(a, v(u(s))+8))
	aF = Fn63386(m, 0, y, aB, r+77, aC, aD, aE)
	a = m.M
	if aF == 0 {
		goto e
	}
s:
	aG = m.G0
	b = aG - 64
	m.G0 = b
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = a3
	z = g + -168
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if aH != 0 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+32)) = z
g:
	W = 128
v:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(z+W)), 0, 4)))
	*I(p.Add(a, v(u(l0))+36)) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11545308
	aN = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = aN
	X = b + 8
	base.MemoryFill(m, X, i(0), i(56))
	Fn62298(m, b, e)
	a = m.M
	Y = 134
	if S&3 != 2 {
		D = Y
		goto h
	}
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(464), 4)))))
	if S != aO {
		D = Y
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aQ = *I(p.Add(a, v(u(b))+8))
	aR = *I(p.Add(a, v(u(b))+12))
	Z = aQ - aR
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = aP + Z
	aS = *I(p.Add(a, v(u(b))+32))
	aT = *I(p.Add(a, v(u(b))+16))
	aU = *I(p.Add(a, v(u(b))+20))
	aa = aT - aU
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = aS + aa
	ab = 0
	ac = *I(p.Add(a, v(u(b))+28))
	aV = *I(p.Add(a, v(u(b))+40))
	ad = ac - aV
	if u(ac) < u(ad) {
		goto w
	}
	A = ad
x:
	*I(p.Add(a, v(u(b))+28)) = A
	*I(p.Add(a, v(u(b))+48)) = Z - A
	ae = *I(p.Add(a, v(u(b))+36))
	aW = *I(p.Add(a, v(u(b))+44))
	af = ae - aW
	if u(ae) < u(af) {
		goto y
	}
	C = af
z:
	*I(p.Add(a, v(u(b))+36)) = C
	*I(p.Add(a, v(u(b))+56)) = aa - C
	base.MemoryCopy(m, l0+40, X, i(56))
	D = ab
h:
	m.G0 = b + 64
	if D == 0 {
		goto A
	}
e:
	aX = *I(p.Add(a, v(u(l0))+100))
	E = aX + 1
	*I(p.Add(a, v(u(l0))+100)) = E
	if E != 0 {
		q = E
		goto r
	}
a:
	ag = 1
	*I(p.Add(a, v(u(l0))+100)) = ag
	aY = *I(p.Add(a, v(u(l0))+96))
	F = aY + ag
	*I(p.Add(a, v(u(l0))+96)) = F
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(aZ) <= u(F)) {
		l = F
		goto i
	}
c:
	ah = 1
	*I(p.Add(a, v(u(l0))+100)) = ah
	a2 = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = a2 + ah
	return 137
A:
	a0 = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+104)) = a0
	a1 = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+108)) = a1 + 1
	return 0
k:
	K = -1
	if h == 0 {
		d = K
		goto d
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	if v(h) < v(ai) {
		d = K
		goto d
	}
	d = base.B2i32(v(ai) < v(h))
	goto d
o:
	L = base.B2i32(0 < d)
	goto q
p:
	f = i(u(d) >> 31)
	goto b
n:
	f = base.B2i32(d < 1)
	goto b
m:
	f = base.B2i32(-1 < d)
	goto b
l:
	f = base.B2i32(d == 0)
	goto b
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	ay = Fn27273(m)
	a = m.M
	Q = *I(p.Add(a, v(u(c))+156))
	if u(ay+-1) < u(ax) {
		goto B
	}
	w = t
C:
	if Q == 0 {
		x = P
		y = w
		goto f
	}
	az = *I(p.Add(a, v(u(c))+164))
	aA = Fn27273(m)
	a = m.M
	if u(aA+-1) < u(az) {
		goto D
	}
	R = 128
E:
	x = R
	y = w
	goto f
B:
	w = Q
	goto C
D:
	R = 136
	goto E
u:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aJ = Fn27273(m)
	a = m.M
	T = *I(p.Add(a, v(u(c))+156))
	if u(aJ+-1) < u(aI) {
		goto F
	}
	V = z
G:
	*I(p.Add(a, v(u(l0))+32)) = V
	if T == 0 {
		goto g
	}
	aK = *I(p.Add(a, v(u(c))+164))
	aL = Fn27273(m)
	a = m.M
	if u(aL+-1) < u(aK) {
		W = 136
		goto v
	}
	goto g
F:
	V = T
	goto G
w:
	A = ab
	goto x
y:
	C = 0
	goto z
}
func Fn63555(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, x, c, d, k, y, z, e, A, l, C, D, E, F, n i
	var f, G, o, H, q, g, J, r, K, L, N, O, P, Q, R, h i
	var s, S, j, T, V, W, t, X i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, v(u(l0))+184)) = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+188)) = w
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(x) <= u(b) {
		goto b
	}
	c = b
e:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto b
	}
	k = c & 127
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(y) <= u(k) {
		goto b
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = z + k*576
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if A&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+188))
	if n == 0 {
		goto a
	}
	f = n
f:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(G) < u(f) {
		goto a
	}
	o = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701436), 4)))))
	q = H + f*192
	g = q + -192
	if g == o {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+-184)), 0, 1))))
	if J&128 != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+200))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, r, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		goto d
	}
	P = Fn63552(m, l0, e, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto g
	}
d:
	R = *I(p.Add(a, v(u(l0))+188))
	h = R + 1
	*I(p.Add(a, v(u(l0))+188)) = h
	if h != 0 {
		f = h
		goto f
	}
a:
	s = 1
	*I(p.Add(a, v(u(l0))+188)) = s
	S = *I(p.Add(a, v(u(l0))+184))
	j = S + s
	*I(p.Add(a, v(u(l0))+184)) = j
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(T) <= u(j)) {
		c = j
		goto e
	}
b:
	t = 1
	*I(p.Add(a, v(u(l0))+188)) = t
	X = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = X + t
	return 137
g:
	V = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+192)) = V
	W = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(l0))+196)) = W + 1
	return 0
c:
	return 0
}
func Fn63749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, s, N, t, O, h, w, d, x, P, e, Q, y, R i
	var S, b, T, V, z, A, W, X, n, Y, C, l, Z, D, aa, o i
	var E, ab, F, G, H, q, J, ac, f, ad, ae, af, ag, ah, ai, r i
	var aj, g, ak, al i
	var am j
	_, _, _, _, _ = S, af, ah, aj, ak
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	if s == 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, N, l1, s)
f:
	t = Fn63744(m, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 134
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3632, 4)))
	if 255 < u(w) {
		g = h
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 18381868, 4)))
	if d == 0 {
		g = h
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 7988, 4)))
	if x == 0 {
		g = h
		goto b
	}
	P = i(*B(p.Add(a, v(u(d))+1710)))
	if P == 0 {
		g = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 308
	*I(p.Add(a, v(u(c))+4)) = 508796
	e = x + 1140
	*I(p.Add(a, u(c))) = e
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if Q&15 != 0 {
		goto g
	}
	y = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(y), base.Ui32(i(10))))
	if R == y {
		goto h
	}
g:
	S = Fn9547(m, e, 0)
	a = m.M
h:
	b = *I(p.Add(a, v(u(d))+v(k[48])))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8412, 1))))
	if T != 1 {
		goto i
	}
	V = *I(p.Add(a, v(u(b))+v(k[49])))
	z = *I(p.Add(a, v(u(b))+v(k[50])))
	if z < 0 {
		goto j
	}
	A = z
k:
	n = A
l:
	if n != 0 {
		goto m
	}
	Fn63745(m, l0, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
n:
	r = 0
e:
	aj = Fn9550(m, e)
	a = m.M
	g = r
b:
	ak = Fn28279(m, t)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = c + 32
		return g
	}
a:
	return 0
i:
	W = *I(p.Add(a, v(u(b))+v(k[51])))
	X = *I(p.Add(a, v(u(b))+v(k[52])))
	n = (W - X) >> 2
	goto l
j:
	A = V
	goto k
d:
	ae = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn12971(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn28279(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
m:
	C = 134
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3636, 4)))
	if u(n) <= u(l) {
		r = C
		goto e
	}
	Z = i(*B(p.Add(a, v(u(b))+v(k[53]))))
	if Z != 1 {
		goto o
	}
	D = 0
	aa = *I(p.Add(a, v(u(b))+v(k[49])))
	o = *I(p.Add(a, v(u(b))+v(k[50])))
	if o < D {
		goto p
	}
	E = o
q:
	if u(E) <= u(l) {
		f = D
		goto c
	}
	ab = *I(p.Add(a, v(u(b))+v(k[54])))
	if o < 0 {
		goto r
	}
	F = b + 8272
s:
	J = F
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(J+l<<2)), 0, 4)))
	f = ac
c:
	if f == 0 {
		r = C
		goto e
	}
	Fn63746(m, l0, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	goto n
o:
	G = 0
	H = *I(p.Add(a, v(u(b))+v(k[51])))
	q = *I(p.Add(a, v(u(b))+v(k[52])))
	if H == q {
		f = G
		goto c
	}
	if u((H-q)>>2) <= u(l) {
		f = G
		goto c
	}
	J = q
	goto t
p:
	E = aa
	goto q
r:
	F = ab
	goto s
}
func Fn64008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, e, t, w, x, f, y, n, z, A, C, D, E, F i
	var G, K, L, N, O, P, Q, R, S, o, q, r, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, g, as, at, s i
	var au, av, aw, ax, d, ay, az j
	_, _, _, _, _, _ = E, L, R, ae, aj, an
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
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	n = t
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
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s != 0 {
		c = s
		e = e + 4
		goto e
	}
d:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(f)>>3))), 0, 1))))
	if i(u(y)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	n = f
	goto g
n:
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch ap + -1 {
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
m:
	ax = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))))
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, j, i) i)(m, c, ax, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto a
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, i) i)(m, c, l0+56, ag, 16044356)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto a
k:
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))))
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ae = m.T0[ad].(func(*base.Module, i, j, i) i)(m, c, aw, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	goto a
j:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if O != 1 {
		goto t
	}
	av = *J(p.Add(a, v(u(l0))+40))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, c, av, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto a
i:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	G = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, c, au, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, c, z, A, 16044356)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto a
	}
c:
	return 0
t:
	o = 0
	q = *I(p.Add(a, v(u(c))+12))
	if q == o {
		goto u
	}
	r = q + o
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	W = T | V
	*B(p.Add(a, u(r))) = b(W)
v:
	goto a
u:
	X = i(*B(p.Add(a, v(u(c))+16)))
	if X != 1 {
		goto w
	}
	Y = 1
	*B(p.Add(a, v(u(c))+17)) = b(Y)
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = ab
w:
	goto v
s:
	at = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = d
	goto b
r:
	as = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = u(d)
	goto b
q:
	g = *I(p.Add(a, v(u(c))+4))
	ay = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(ay)
	az = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(az)
	*B(p.Add(a, u(g))) = b(d)
	goto b
p:
	ar = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))) = h(d)
	goto b
o:
	aq = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(d)
	goto b
}
func Fn64465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, n, o, q, f, g, r, F, j, s, c, G, J, k, t, K i
	var L, N, w, O, d, x, e, P, Q, R, y, z, S, T, A, U i
	var l, V, C, W, D i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	if E == n {
	} else {
		o = 0
		q = n
		f = o
		g = 12
		r = o
		for {
			F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			j = F + g
			s = j + -8
			c = q + f
			G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			if G != 1 {
			} else {
				J = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
				k = l2 + J
				t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
				if K != 1 {
					N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
					w = N & (t ^ -1)
				} else {
					L = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
					w = L | t
				}
				*B(p.Add(a, u(k))) = b(w)
			}
			O = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
			d = l2 + O
			x = j + -4
			e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
			switch P + -1 {
			case 0:
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
			case 1:
				*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(e)
			case 2:
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
				Q = i(u(e) >> 16)
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(Q)
				R = i(u(e) >> 8)
				*B(p.Add(a, v(u(d))+1)) = b(R)
			case 3:
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
			default:
			}
			y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			z = 1
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))))
			if S != z {
				l = *I(p.Add(a, u(x)))
				if l == 0 {
				} else {
					if l == 0 {
					} else {
						V = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
						base.MemoryCopy(m, l2+V, y, l)
					}
				}
			} else {
				T = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
				A = l2 + T
				U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
				if U != 1 {
					*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = y
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
				}
			}
			C = r + 1
			W = *I(p.Add(a, v(u(l1))+4))
			D = *I(p.Add(a, u(l1)))
			if u(C) < u((W-D)>>4) {
				q = D
				f = f + 16
				g = g + 12
				r = C
				continue
			}
			break
			break
		}
	}
	return
}
func Fn64550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, B, s, C, D, E, d, t, e, f, w, F, g, x, h i
	var b, j, k, G, c, l, H, J, K, L, N, n, o, y, z, A i
	var O, P i
	if l1 == 0 {
		goto f
	}
	q = l0 + 8
	r = Fn64549(m, q, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn64547(m, q, s, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	d = E
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	t = l1 << 2
	if t == 0 {
		goto h
	}
	base.MemoryFill(m, d, i(0), t)
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = base.I32_popcnt(l1)
	if 1 < u(w) {
		goto i
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 24
	x = *I(p.Add(a, u(e)))
	if x == 0 {
		goto b
	}
	h = e
	b = x
	j = g
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(w) {
		goto k
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto l
	}
	n = b
	o = j
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if y != 0 {
		h = n
		b = y
		j = o
		goto j
	}
b:
	return
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = 0
	*I(p.Add(a, u(l0))) = A
	if z == A {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn64547(m, l0+8, z, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto b
a:
	return
i:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	F = base.I32_rem_u_s(f, l1)
	g = F
	goto c
k:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	G = base.I32_rem_u_s(k, l1)
	c = G
	goto d
l:
	l = d + c<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if H == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto e
	}
	J = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = J
	K = *I(p.Add(a, u(l)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(b))) = L
	N = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = b
	n = h
	o = j
	goto e
}
func Fn64561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, A, f, g, C, D, k, E, l, F, G, n, H, o, q i
	var J, K, r, L, s, N, O, h, d, P, e, Q, R, S, t, T i
	var w, x, y i
	var V j
	_, _ = G, R
	z = m.G0
	c = z - 384
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 4))) = 17
	*I(p.Add(a, v(u(c))+372)) = l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = 17820852
	E = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if E&15 != 0 {
		goto b
	}
	l = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if F == l {
		goto c
	}
b:
	G = Fn9547(m, k, 0)
	a = m.M
c:
	if u(D) < 342 {
		goto d
	}
	n = f
e:
	H = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	q = 0
	J = Fn26889(m, o, o, c+368, 2, 17, q, c+364, n, c+12, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, base.MemoryEA(m, 88, 16044356, 4)))
	s = *I(p.Add(a, v(u(c))+364))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 84, 4)))
	O = base.I32_div_u_s(r*L, N)
	h = O + 1
	d = Fn9014(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	base.MemoryFill(m, d, i(0), h)
f:
	e = Fn65624(m, d, h, 16044356, J, r, s, c+360)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = Fn9550(m, 17820852)
	a = m.M
	t = 1
	T = *I(p.Add(a, u(g)))
	w = e + t
	if u(w) <= u(T) {
		goto h
	}
	*I(p.Add(a, u(g))) = w
	y = t
i:
	Fn9016(m, d)
	a = m.M
	m.G0 = c + 384
	return y
d:
	n = c + 16
	goto e
a:
	return 0
g:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, d)
	a = m.M
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
h:
	*I(p.Add(a, u(g))) = e
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, f, d, e)
j:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 1))) = b(x)
	y = base.B2i32(f == x)
	goto i
}
func Fn64690(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, c, d, O, n, e, y, aj, z, P, A, B, ak, C, o, al i
	var q, am, Q, an, r, ao, R, ap, g, aq, h, T, U, V, s, W i
	var ar, X, D, E, Y, F, k, b, l, Z, as, aa, at, ab, ac, t i
	var w, G, au, av, ad, ae, aw, ax, f, ay, az, aA, aB, aC, x, aD i
	var af, aE, aF, ag, H, ah, K, L, aG, N i
	var aH j
	_, _ = am, ao
	ai = m.G0
	c = ai - 16
	m.G0 = c
	d = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 23988032, 4)))
	if O == 23988036 {
		goto d
	}
	n = O
e:
	e = n + 16
	y = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(l0)))
	if d != aj {
		goto f
	}
	X = y
	D = d
g:
	if X == 0 {
		ad = d
		ae = d
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = D
	G = D + 4
i:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if au != 0 {
		goto j
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ad = G
	ae = av
h:
	Fn64693(m, c, l0, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto k
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = x
	aD = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if af == 0 {
		goto l
	}
	*I(p.Add(a, u(l0))) = af
l:
	aE = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, aE, x)
	a = m.M
	aF = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = aF + 1
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if ag == 0 {
		goto m
	}
	H = ag
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if ah != 0 {
		H = ah
		goto n
	}
	N = H
o:
	if N != 23988036 {
		n = N
		goto e
	}
d:
	m.G0 = c + 16
	return l0
p:
	E = l0 + 4
	Y = *I(p.Add(a, v(u(l0))+4))
	if Y != 0 {
		goto q
	}
	t = E
	w = E
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = t
	G = w
	goto i
f:
	if y == 0 {
		goto r
	}
	z = y
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if P != 0 {
		z = P
		goto s
	}
	C = z
t:
	o = C + 16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	am = base.B2i32(q < 0)
	if q < 0 {
		goto u
	}
	Q = o
v:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ao = base.B2i32(r < 0)
	if r < 0 {
		goto w
	}
	R = e
x:
	ap = *I(p.Add(a, v(u(e))+4))
	if r < 0 {
		goto y
	}
	g = r
z:
	aq = *I(p.Add(a, v(u(o))+4))
	if q < 0 {
		goto A
	}
	h = q
B:
	if u(g) < u(h) {
		goto C
	}
	T = h
D:
	U = Fn9463(m, Q, R, T)
	a = m.M
	if U != 0 {
		s = U
		goto b
	}
	if h == g {
		s = 0
		goto b
	}
	if u(h) < u(g) {
		goto E
	}
	V = 1
F:
	s = V
b:
	W = 0
	if -1 < base.I32_extend8_s(base.B2i32(W < s)-base.B2i32(s < W)) {
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = ar
	D = C
	goto g
r:
	A = d
G:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A == ak {
		A = B
		goto G
	}
	C = B
	goto t
u:
	Q = al
	goto v
w:
	R = an
	goto x
y:
	g = ap
	goto z
A:
	h = aq
	goto B
C:
	T = g
	goto D
E:
	V = -1
	goto F
q:
	k = E
	l = Y
	F = k
	b = l
c:
	Z = b + 16
	as = Fn15126(m, e, Z)
	a = m.M
	if -1 < base.I32_extend8_s(as) {
		goto H
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aa != 0 {
		k = b
		l = aa
		F = k
		b = l
		goto c
	}
	t = b
	w = b
	goto a
I:
	t = b
	w = ab
	goto a
H:
	at = Fn15126(m, Z, e)
	a = m.M
	if -1 < base.I32_extend8_s(at) {
		t = b
		w = F
		goto a
	}
	ab = b + 4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if ac != 0 {
		k = ab
		l = ac
		F = k
		b = l
		goto c
	}
	goto I
k:
	ax = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == 0 {
		goto J
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn64686(m, l0, ay)
	a = m.M
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn64686(m, l0, az)
	a = m.M
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < aA {
		goto K
	}
	aB = *I(p.Add(a, v(u(f))+16))
	aC = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
K:
	Fn9018(m, f, 40)
	a = m.M
J:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return 0
m:
	K = n
L:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K != aG {
		K = L
		goto L
	}
	N = L
	goto o
}
func Fn64883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, c, q, d, e, r, s, t, w, f, x, y, z i
	var g, A, B, C, D, h, E, F, G, H, J, j i
	l = m.G0
	b = l - 240
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+l2<<2)), 0, 4)))
	if o == 0 {
		goto d
	}
	c = 0
	Fn52178(m, 3951, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 1
e:
	m.G0 = b + 240
	return j
c:
	j = 0
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, e, 11581624, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	base.MemoryFill(m, b+44, i(0), i(196))
	f = Fn52009(m, l3, 32, 0, b+44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+l2<<2)), 0, 4))) = f
	if f != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l3
	Fn52178(m, 3936, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	g = *I(p.Add(a, k[55]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i) i)(m, g, 11581636, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	base.MemoryFill(m, b+44, i(0), i(196))
	h = Fn52008(m, l3, 0, b+44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+l2<<2)), 0, 4))) = h
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l3
	Fn52178(m, 3937, 0, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l1
	Fn52178(m, 3938, 0, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	return 0
}
func Fn65326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, f, b, c, g, w, N, d, h, j, x, y, z, l, A i
	var n, C, D, O, E, P, e, F, G, J, o, q, r, K, L i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == 0 {
		K = s
		L = t
		goto b
	}
	f = l2
	b = s
	c = t
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = f + -1
	if w == 0 {
		goto d
	}
	if 129 < u((g+1)&255) {
		goto e
	}
d:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = N
a:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 13262736, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e&255)), 13262736, 1))))
	if F != G {
		goto f
	}
	J = 1
	o = w
	q = b + J
	r = c + J
g:
	if o != 0 {
		f = o
		b = q
		c = r
		goto c
	}
	K = q
	L = r
b:
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, u(l1))) = K
	return 0
f:
	return F - G
e:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if base.B2i32(-2 < h)&base.B2i32(u((h+-127)&255) < 193) != 0 {
		e = d
		goto a
	}
	if u((d+1)&255) < 130 {
		e = d
		goto a
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if j < -1 {
		goto h
	}
	if u((j+-127)&255) < 193 {
		e = d
		goto a
	}
h:
	x = 8
	y = 255
	z = h & y
	l = g<<(uint(x)%32) | z
	A = j & y
	n = d<<(uint(x)%32) | A
	if l == n {
		C = 2
		o = f + -2
		q = b + C
		r = c + C
		goto g
	}
	if l&128 != 0 {
		goto i
	}
	D = -64
j:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u((z+D+i(u(l)>>8)*190)<<1+i(k[56]))), 0, 2))))
	if n&128 != 0 {
		goto k
	}
	E = -64
l:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u((A+E+i(u(n)>>8)*190)<<1+i(k[56]))), 0, 2))))
	return (O+-32512)&65535 - (P+-32512)&65535
i:
	D = -65
	goto j
k:
	E = -65
	goto l
}
func Fn65760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var d j
	var f, q, r, k, s, t, l, w, x, C, y, z, D, n, E, F i
	var g, A, G, e, c, K, o i
	d = l3
	f = l4
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if r == q {
		k = q
		goto c
	}
	k = base.B2i32(255 < v(d)) + base.B2i32(65791 < v(d)) + base.B2i32(4294967294 < v(d))
c:
	if u(l1) < 18 {
		o = -70
		goto a
	}
	s = 0
	t = *I(p.Add(a, v(u(l2))+4))
	l = base.B2i32(r != s) & base.B2i32(v(d) <= v(base.I64_extend_i32_u(i(1)<<(uint(t)%32))))
	if l != 0 {
		goto d
	}
	w = s
e:
	x = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if x < C {
		goto f
	}
	y = x
g:
	z = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if D != 0 {
		goto h
	}
	n = base.B2i32(f != z) + base.B2i32(255 < u(f)) + base.B2i32(65535 < u(f))
i:
	E = k<<6 | (w | (y + n))
	F = *I(p.Add(a, u(l2)))
	if F != 0 {
		g = 0
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = -47205080
	g = 4
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 1))) = b(E)
	A = g | 1
	if l != 0 {
		e = A
		goto k
	}
	G = t<<3 + -80
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 1))) = b(G)
	e = g | 2
k:
	switch n + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		c = e
	}
b:
	switch k + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	if l == 0 {
		o = c
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(d)
	return c + 1
a:
	return o
d:
	w = 32
	goto e
f:
	y = 4
	goto g
h:
	n = z
	goto i
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = f
	c = e + 4
	goto b
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 2))) = h(f)
	c = e + 2
	goto b
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))) = b(f)
	c = e + 1
	goto b
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = d
	o = c + 8
	goto a
p:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = u(d)
	return c + 4
o:
	K = base.I32_wrap_i64(d) + -256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 2))) = h(K)
	return c + 2
}
func Fn65789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, d, ae, D, aI, E, n, af, aJ, ag, ah, c, ai, F, aj i
	var G, e, k, ak, H, aK, K, o, al, aL, am, an, f, ao, L, ap i
	var N, O, P, q, Q, aq, aM, ar, r, z, aN, as, at, R, S, g i
	var l, au, T, aO, U, s, av, aP, aw, ax, h, ay, V, az, W, X i
	var Y, t, Z, aA, aQ, aB, w, A, aR, aC, aD, aa, ab, ac, x, ad i
	var aE, aS, aF, y, B, aT, aG, aH i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	C = l2 - l1
	if C < 8 {
		goto d
	}
	b = l1
	d = l2
e:
	ae = 3
	D = l0 + d<<(uint(ae)%32)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = b + -1
	n = l0 + b<<(uint(ae)%32)
	af = d
f:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(aJ) <= u(aI) {
		c = E
		goto g
	}
	ag = E + 1
	ah = l0 + ag<<3
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(ah))) = aV
	*J(p.Add(a, u(n))) = aU
	c = ag
g:
	ai = af + -1
	if b != ai {
		E = c
		n = n + 8
		af = ai
		goto f
	}
	F = c + 1
	aj = l0 + F<<3
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, u(aj))) = aX
	*J(p.Add(a, u(D))) = aW
	if d-F <= F-b {
		goto h
	}
	G = c - b
	if G < 8 {
		goto i
	}
	e = b
	k = c
j:
	ak = 3
	H = l0 + k<<(uint(ak)%32)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = e + -1
	o = l0 + e<<(uint(ak)%32)
	al = k
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(aL) <= u(aK) {
		f = K
		goto l
	}
	am = K + 1
	an = l0 + am<<3
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(an))) = aZ
	*J(p.Add(a, u(o))) = aY
	f = am
l:
	ao = al + -1
	if e != ao {
		K = f
		o = o + 8
		al = ao
		goto k
	}
	L = f + 1
	ap = l0 + L<<3
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(ap))) = a1
	*J(p.Add(a, u(H))) = a0
	if k-L <= L-e {
		goto m
	}
	Fn65789(m, l0, e, f)
	a = m.M
	N = f + 2
	O = k
n:
	if N < O {
		e = N
		k = O
		goto j
	}
a:
	aa = c + 2
	ab = d
o:
	if aa < ab {
		b = aa
		d = ab
		goto e
	}
b:
	return
d:
	if C < 1 {
		goto b
	}
	ac = l0 + l1<<3
	x = 1
	ad = ac
p:
	aE = ac + x<<3
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aF = *I(p.Add(a, u(aE)))
	y = ad
	B = x
q:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(aF) <= u(aT) {
		aG = B
		goto r
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = a8
	if 1 < B+0 {
		y = y + -8
		B = B + -1
		goto q
	}
	aG = 0
r:
	aH = ac + aG<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4))) = aS
	*I(p.Add(a, u(aH))) = aF
	if x != C {
		x = x + 1
		ad = ad + 8
		goto p
	}
	goto b
h:
	R = c + 2
	S = d - R
	if S < 8 {
		goto s
	}
	g = R
	l = d
t:
	au = 3
	T = l0 + l<<(uint(au)%32)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = g + -1
	s = l0 + g<<(uint(au)%32)
	av = l
u:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(aP) <= u(aO) {
		h = U
		goto v
	}
	aw = U + 1
	ax = l0 + aw<<3
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(ax))) = a4
	*J(p.Add(a, u(s))) = a3
	h = aw
v:
	ay = av + -1
	if g != ay {
		U = h
		s = s + 8
		av = ay
		goto u
	}
	V = h + 1
	az = l0 + V<<3
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(az))) = a6
	*J(p.Add(a, u(T))) = a5
	if l-V <= V-g {
		goto w
	}
	Fn65789(m, l0, g, h)
	a = m.M
	W = h + 2
	X = l
x:
	if W < X {
		g = W
		l = X
		goto t
	}
c:
	aa = b
	ab = c
	goto o
i:
	if G < 1 {
		goto a
	}
	P = l0 + b<<3
	q = 1
	Q = P
y:
	aq = P + q<<3
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = *I(p.Add(a, u(aq)))
	r = Q
	z = q
z:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(ar) <= u(aN) {
		as = z
		goto A
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8))) = a2
	if 1 < z+0 {
		r = r + -8
		z = z + -1
		goto z
	}
	as = 0
A:
	at = P + as<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = aM
	*I(p.Add(a, u(at))) = ar
	if q != G {
		q = q + 1
		Q = Q + 8
		goto y
	}
	goto a
m:
	Fn65789(m, l0, f+2, k)
	a = m.M
	N = e
	O = f
	goto n
s:
	if S < 1 {
		goto c
	}
	Y = l0 + R<<3
	t = 1
	Z = Y
B:
	aA = Y + t<<3
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	aB = *I(p.Add(a, u(aA)))
	w = Z
	A = t
C:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(aB) <= u(aR) {
		aC = A
		goto D
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = a7
	if 1 < A+0 {
		w = w + -8
		A = A + -1
		goto C
	}
	aC = 0
D:
	aD = Y + aC<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = aQ
	*I(p.Add(a, u(aD))) = aB
	if t != S {
		t = t + 1
		Z = Z + 8
		goto B
	}
	goto c
w:
	Fn65789(m, l0, h+2, l)
	a = m.M
	W = g
	X = h
	goto x
}
func Fn66329(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, r, H, K, s, L, N, O, P, t, w, Q, x, e, R, c i
	var y, f, g, z, d, A, C, h, k, D, S, T, U i
	var l, n, E, V, o, q, F, W, X j
	_ = T
	G = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+-12)), 0, 4)))
	s = r + 156 + K
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = 0
	Fn8069(m, s, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if O != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 15248, 4))) = 0
c:
	*I(p.Add(a, u(l0))) = 9686480
	T = Fn8423(m, l0+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	return l0
e:
	m.ExcPending = 0
	m.G0 = G
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
f:
	t = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, v(u(l0))+20))
	if t == w {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+36))
	x = t - w
	e = Q + x
	*I(p.Add(a, v(u(l0))+36)) = e
	R = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = R - x
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8)))
	c = base.I32_wrap_i64(l)
	if c == 0 {
		goto a
	}
	if u(e) < u(c) {
		goto a
	}
	if v(l) < 4294967296 {
		goto a
	}
	y = base.I32_wrap_i64(j(v(l) >> 32))
	f = y
	g = c
	n = base.I64_extend_i32_s(e - (c + y))
g:
	if f == 1 {
		goto h
	}
	E = 128
i:
	V = E | n&127
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(V)
	z = f + -1
	if z != 0 {
		f = z
		g = g + 1
		n = j(v(n) >> 7)
		goto g
	}
a:
	o = *J(p.Add(a, v(u(l0))+44))
	d = base.I32_wrap_i64(o)
	if d == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+36))
	if u(A) < u(d) {
		goto b
	}
	if v(o) < 4294967296 {
		goto b
	}
	C = base.I32_wrap_i64(j(v(o) >> 32))
	h = C
	k = d
	q = base.I64_extend_i32_s(A - (d + C))
j:
	if h == 1 {
		goto k
	}
	F = 128
l:
	W = F | q&127
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(W)
	D = h + -1
	if D != 0 {
		h = D
		k = k + 1
		q = j(v(q) >> 7)
		goto j
	}
b:
	S = *I(p.Add(a, v(u(l0))+32))
	X = *J(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 15244, 8))) = X
	goto c
h:
	E = 0
	goto i
k:
	F = 0
	goto l
}
func Fn66523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, h, x, j, c, Q, R, k, S, d, y, b, l, z i
	var A, e, B, C, D, T, E, f, U, V, n, F, W, o, G, X i
	var q, Y, H, g, J, K, Z, r, L, N, O, P i
	s = 7
	t = l1 + s
	w = t + i(u(l1)>>5) + i(u(l1)>>(uint(s)%32)) + i(u(l1)>>11)
	if u(w) < u(l1) {
		goto d
	}
	h = w
e:
	x = l1 + i(u(l1)>>3) + i(u(l1)>>8) + i(u(l1)>>9) + 4
	if u(x) < u(l1) {
		goto f
	}
	j = x
g:
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if Q == 0 {
		b = c
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if R == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+28))
	if k == 0 {
		b = c
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if S != l0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if 90 < d {
		goto h
	}
	switch d + -69 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		b = c
		goto a
	default:
	}
	if d == 42 {
		goto b
	}
	if d == 57 {
		goto b
	}
	b = c
a:
	if b == 0 {
		goto i
	}
	if u(h) < u(j) {
		goto j
	}
	l = h
k:
	z = l + 18
	if u(z) < u(l) {
		goto l
	}
	A = z
m:
	return A
d:
	h = -1
	goto e
f:
	j = -1
	goto g
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	C = B >> 31
	D = B ^ C - C
	switch D {
	case 0:
		g = D
		goto c
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
p:
	g = 18
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	K = *I(p.Add(a, v(u(e))+48))
	if K != 15 {
		goto q
	}
	if J == 15 {
		goto r
	}
q:
	if u(J) < u(K) {
		goto s
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if Z != 0 {
		r = j
		goto t
	}
s:
	r = h
t:
	L = r + g
	if u(L) < u(r) {
		goto u
	}
	N = L
v:
	return N
b:
	b = 0
	goto a
h:
	y = d + -91
	if 22 < u(y) {
		goto w
	}
	if i(1)<<(uint(y)%32)&4198401 != 0 {
		goto b
	}
w:
	if d != 666 {
		b = c
		goto a
	}
	goto b
j:
	l = j
	goto k
l:
	A = -1
	goto m
o:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if f == 0 {
		goto p
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if U != 0 {
		goto x
	}
	n = 18
y:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if F == 0 {
		o = n
		goto z
	}
	W = Fn9478(m, F)
	a = m.M
	o = n + W + 1
z:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if G == 0 {
		q = o
		goto A
	}
	X = Fn9478(m, G)
	a = m.M
	q = o + X + 1
A:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if Y != 0 {
		goto B
	}
	H = q
C:
	g = H
	goto c
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if T != 0 {
		goto D
	}
	E = 6
E:
	g = E
	goto c
D:
	E = 10
	goto E
x:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	n = V + 20
	goto y
B:
	H = q + 2
	goto C
r:
	O = t + i(u(l1)>>12) + i(u(l1)>>14) + i(u(l1)>>25) + g
	if u(O) < u(l1) {
		goto F
	}
	P = O
G:
	return P
u:
	N = -1
	goto v
F:
	P = -1
	goto G
}
