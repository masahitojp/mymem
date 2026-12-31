package p187

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p186"
	"sync/atomic"
	p "unsafe"
)

func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, d, z, A, f, C, D, r, c, E, F, G, H, g, J, K i
	var L, N, O, h, P, j, e, Q, R, S, s, T, U, V, k, W i
	var l, X, Y, Z, aa, n, ab, t, ac, ad, ae, af, o, ag, ah, ai i
	var w, aj, ak, al, q, am, x, an, ao, b i
	y = m.G0
	d = y - 16
	m.G0 = d
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 526206, 230, 348899)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 38, 786690, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = f
b:
	m.G0 = d + 16
	return b
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if D == 0 {
		goto e
	}
	r = 0
	c = Fn2419(m, l0, 13, r, l1, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < c {
		goto f
	}
e:
	if l3 == 0 {
		goto g
	}
	Fn2549(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = 1
		goto b
	}
a:
	return 0
f:
	K = Fn2420(m, l0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 526206, 253, 348899)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 38, 134, h, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = h
	goto b
g:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 526206, 249, 348899)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 38, 137, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = g
	goto b
h:
	j = 0
	e = Fn2419(m, l0, 18, c, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if -1 < e {
		goto i
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 526206, 263, 348899)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 38, 110, s, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = j
	goto b
i:
	if e&4 == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 526206, 271, 348899)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 38, 136, k, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = k
	goto b
j:
	if l2 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 526206, 286, 348899)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 38, 135, n, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = n
	goto b
k:
	l = 0
	X = Fn2419(m, l0, c, l, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = base.B2i32(0 < X)
	goto b
l:
	if e&2 == 0 {
		goto m
	}
	t = 0
	ac = Fn2419(m, l0, c, t, l2, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = base.B2i32(0 < ac)
	goto b
m:
	if e&1 != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 526206, 303, 348899)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 38, 110, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = o
	goto b
n:
	ah = Fn9461(m, l2, d+12, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l2 == w {
		goto o
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aj == 0 {
		goto p
	}
o:
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 526206, 308, 348899)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 38, 133, q, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = q
	goto b
p:
	x = 0
	an = Fn2419(m, l0, c, ah, x, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = base.B2i32(0 < an)
	goto b
}
func Fn7103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, K, g, L, N, d, q, O, e, h, P, j, Q, r, s, R i
	var t, w, T, U, x, V, y, W, X, z, Y, Z, A, aa, ab, f i
	var ac, l, C, ad, ae, af, D, ag, E, ah, ai, F, aj, ak, n, al i
	var am, an, ao, G, ap, o, aq, ar, as, at, H, au, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K == 0 {
		goto c
	}
	g = Fn3819(m, l1, 392301)
	a = m.M
	if g == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if L != 4 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	d = -32
g:
	q = d + 8
	if q == 0 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	e = O
	h = N
h:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = Fn3556(m, P)
	a = m.M
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	r = Fn3556(m, Q)
	a = m.M
	if j != r {
		t = r
		goto i
	}
	s = 1
	R = i(*B(p.Add(a, u(e))))
	if R != 0 {
		e = e + s
		h = h + s
		goto h
	}
	t = j
i:
	if j-t != 0 {
		d = q
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	if w != -1 {
		goto j
	}
f:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 522735, 482, 133404)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 524550, x, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	c = 1
	goto b
e:
	y = Fn3819(m, l1, 35251)
	a = m.M
	if y == 0 {
		goto k
	}
	W = Fn3822(m, y, l0+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = b
		goto b
	}
k:
	z = Fn3819(m, l1, 226495)
	a = m.M
	if z == 0 {
		goto l
	}
	Y = Fn3822(m, z, l0+36)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = b
		goto b
	}
l:
	A = Fn3819(m, l1, 35244)
	a = m.M
	if A == 0 {
		goto m
	}
	aa = Fn3822(m, A, l0+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = b
		goto b
	}
m:
	f = Fn3819(m, l1, 484675)
	a = m.M
	if f == 0 {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ac != 5 {
		c = b
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	C = *I(p.Add(a, v(u(f))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3736(m, ad, ae, 522735, 451)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+20)) = 0
	if C == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	D = Fn3750(m, C, l, 522735, 455)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = D
	if D == 0 {
		c = b
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = l
d:
	E = Fn3819(m, l1, 111941)
	a = m.M
	if E == 0 {
		goto n
	}
	ah = Fn3847(m, E, l0+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = b
		goto b
	}
n:
	F = Fn3819(m, l1, 111935)
	a = m.M
	if F == 0 {
		goto o
	}
	aj = Fn3847(m, F, l0+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = b
		goto b
	}
o:
	n = Fn3819(m, l1, 66308)
	a = m.M
	if n == 0 {
		goto p
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if al != 4 {
		c = b
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3734(m, am, 522735, 521)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	G = Fn3747(m, ao, 522735, 522)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = G
	if G == 0 {
		c = b
		goto b
	}
p:
	o = Fn3819(m, l1, 155499)
	a = m.M
	if o == 0 {
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if aq != 4 {
		c = b
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn3734(m, ar, 522735, 530)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	H = Fn3747(m, at, 522735, 531)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = H
	if H == 0 {
		c = b
		goto b
	}
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = w
	goto e
a:
	return 0
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, C, c, D, E, F, G, H, J, K, L, d, N, O, P, l i
	var Q, R, S, T, n, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, e, aq, ar, as i
	var q, at, au, av, aw, ax, ay, r, az, aA, aB, s, aC, t, aD, f i
	var g, h, w, x, y, z, A, j, b i
	k = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if D == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	switch E + -1 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 528226, 1113, 23813)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 168, 461383, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = q
b:
	m.G0 = c + 16
	return b
c:
	if t != l4 {
		b = 0
		goto b
	}
	aD = *I(p.Add(a, v(u(l0))+164))
	f = 0
	if l4 == f {
		j = f
		goto d
	}
	g = l3
	h = aD
	w = l4
i:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if x != y {
		goto j
	}
	z = 1
	A = w + -1
	if A != 0 {
		g = g + z
		h = h + z
		w = A
		goto i
	}
	j = f
d:
	b = base.B2i32(j == 0)
	goto b
e:
	au = Fn7659(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		b = k
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ax = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, v(u(l0))+84))
	r = Fn4594(m, l2, l1, aw, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 < r {
		t = r
		goto c
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 528226, 1125, 23813)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 524292, s, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = 0
	goto b
h:
	n = Fn7739(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l4 == n {
		goto k
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 528226, 1083, 23813)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l4
	*I(p.Add(a, u(c))) = n
	Fn2574(m, 57, 166, 494260, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	b = 0
	goto b
g:
	O = Fn7659(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = k
		goto b
	}
	l = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	R = Fn7658(m, l0, Q, c+12, l, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		b = l
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	t = T
	goto c
f:
	F = *I(p.Add(a, v(u(l0))+28))
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn4722(m, F, l3, l4, l1, l2, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 528226, 1060, 23813)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 524292, d, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = d
		goto b
	}
a:
	return 0
m:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = Fn4594(m, l2, l1, aa, ab, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < ac {
		goto n
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 528226, 1094, 23813)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 524292, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = 0
	goto b
k:
	Y = Fn7659(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto m
	}
	goto l
n:
	ah = *I(p.Add(a, v(u(l0))+148))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ah
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = *I(p.Add(a, v(u(l0))+20))
	ak = *I(p.Add(a, v(u(l0))+88))
	al = *I(p.Add(a, v(u(l0))+164))
	am = Fn4699(m, ai, l3, aj, ak, al, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if !(am <= 0) {
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 528226, 1103, 23813)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 524292, e, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = e
	goto b
j:
	j = x - y
	goto d
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var r u
	a := m.M
	var aX, aY, aZ, a0, Q, ai, s, aj, a1, ak, al, am, j, an, a2, ao i
	var a3, ap, R, aq, t, a4, ar, S, T, a5, a6, a7, a8, as, at, a9 i
	var au, av, k, w, l, c, aw, f, ax, ba, x, ay, az, y, bb, z i
	var aA, aB, A, bc, C, aC, aD, aE, D, bd, aF, g, d, e, be, H i
	var V, bf, aG, aH, aI, W, X, J, n, o, K, aJ, bg, aK, L, aL i
	var E, Y, h, F, aM, aN, aO, aP, bh, aQ, bi, Z, bj, bk, bl, aR i
	var aa, ab, bm, bn, bo, bp, ac, ad, bq, aS, q, N, br, O, bs, bt i
	var aT, bu, bv, aU, P, ae, bw, aV, G, bx, aW, af, ag, by, bz, bA i
	var ah i
	_, _, _ = a7, bo, bA
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 4)))
	if 0 <= aX {
		goto n
	}
	t = 1
o:
	if l0 == 0 {
		goto p
	}
	if l1 != 0 {
		goto q
	}
p:
	a4 = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = a4 | 32
	ar = *I(p.Add(a, v(u(l3))+68))
	*I(p.Add(a, v(u(l3))+68)) = ar + -1 | ar
	if t != 0 {
		goto e
	}
	S = l3 + 72
r:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a5 = 0
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(T), base.Ui32(a5)))
	if T != a6 {
		goto r
	}
	if T&1073741824 == 0 {
		goto e
	}
	a7 = Fn9368(m, S, 1)
	a = m.M
e:
	a8 = m.G1
	as = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(a8+as)), 0, 4))) = as
	return -1
n:
	aY = *I(p.Add(a, v(u(l3))+72))
	aZ = m.G1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+376)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	if aY&-1073741825 != Q {
		goto s
	}
	aq = 0
t:
	t = base.B2i32(aq == 0)
	goto o
s:
	ai = 1
	s = l3 + 72
	aj = 0
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(aj), base.Ui32(Q)))
	if a1 == aj {
		R = ai
		goto f
	}
	ak = 0
	al = Q | 1073741824
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(ak), base.Ui32(al)))
	if am == ak {
		R = ai
		goto f
	}
	j = am
u:
	if j&1073741824 == 0 {
		goto v
	}
	ao = j
w:
	Fn9503(m, s, 0, ao, 1)
	a = m.M
x:
	a3 = 0
	ap = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(a3), base.Ui32(al)))
	if ap != 0 {
		j = ap
		goto u
	}
	R = 1
f:
	aq = R
	goto t
v:
	an = j | 1073741824
	a2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(j), base.Ui32(an)))
	if a2 != j {
		goto x
	}
	ao = an
	goto w
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if at == 0 {
		goto y
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = a9
z:
	k = at
	w = av
	l = 0
g:
	c = *I(p.Add(a, v(u(l3))+4))
	aw = *I(p.Add(a, v(u(l3))+8))
	if c == aw {
		E = 0
		Y = 1
		goto A
	}
	f = aw - c
	ax = 0
	if c&3 == ax {
		goto h
	}
	if f == 0 {
		goto h
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ba != l2&255 {
		goto B
	}
	n = c
	o = f
b:
	K = n
	aJ = o
C:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bg != l2&255 {
		goto D
	}
	L = K
E:
	if L != 0 {
		goto F
	}
	aL = f
G:
	E = aL
	Y = base.B2i32(L == 0)
A:
	h = E + l
	if u(w) <= u(h) {
		goto H
	}
	aS = c
	q = k
	N = w
I:
	if E == 0 {
		goto J
	}
	base.MemoryCopy(m, q+l, aS, E)
J:
	br = *I(p.Add(a, v(u(l3))+4))
	O = br + E
	*I(p.Add(a, v(u(l3))+4)) = O
	if Y != 0 {
		goto K
	}
	G = h
i:
	bx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 1))) = b(bx)
	if t != 0 {
		ah = G
		goto j
	}
	aW = G
L:
	af = l3 + 72
M:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	by = 0
	bz = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4))), base.Ui32(ag), base.Ui32(by)))
	if ag != bz {
		goto M
	}
	if ag&1073741824 == 0 {
		goto N
	}
	bA = Fn9368(m, af, 1)
	a = m.M
N:
	ah = aW
j:
	return ah
y:
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = au
	av = au
	goto z
c:
	L = 0
	goto E
a:
	if g == 0 {
		goto c
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if be == l2&255 {
		X = d
		J = e
		goto k
	}
	if u(e) < 4 {
		X = d
		J = e
		goto k
	}
	H = d
	V = e
O:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aG = bf ^ l2&255*16843009
	aH = -2139062144
	if (16843008-aG|aG)&aH != aH {
		n = H
		o = V
		goto b
	}
	aI = H + 4
	W = V + -4
	if 3 < u(W) {
		H = aI
		V = W
		goto O
	}
	X = aI
	J = W
k:
	if J == 0 {
		goto c
	}
	n = X
	o = J
	goto b
h:
	g = base.B2i32(f != ax)
	d = c
	e = f
	goto a
B:
	x = f + -1
	ay = 0
	az = base.B2i32(x != ay)
	y = c + 1
	if y&3 == ay {
		g = az
		d = y
		e = x
		goto a
	}
	if x == 0 {
		g = az
		d = y
		e = x
		goto a
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bb == l2&255 {
		n = y
		o = x
		goto b
	}
	z = f + -2
	aA = 0
	aB = base.B2i32(z != aA)
	A = c + 2
	if A&3 == aA {
		g = aB
		d = A
		e = z
		goto a
	}
	if z == 0 {
		g = aB
		d = A
		e = z
		goto a
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if bc == l2&255 {
		n = A
		o = z
		goto b
	}
	C = f + -3
	aC = 0
	aD = base.B2i32(C != aC)
	aE = 3
	D = c + aE
	if D&aE == aC {
		g = aD
		d = D
		e = C
		goto a
	}
	if C == 0 {
		g = aD
		d = D
		e = C
		goto a
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if bd == l2&255 {
		n = D
		o = C
		goto b
	}
	aF = f + -4
	g = base.B2i32(aF != 0)
	d = c + 4
	e = aF
	goto a
D:
	aK = aJ + -1
	if aK != 0 {
		K = K + 1
		aJ = aK
		goto C
	}
	goto c
F:
	aL = L - c + 1
	goto G
H:
	F = h + 2
	if u(F) < 1073741823 {
		goto P
	}
	aM = 0
Q:
	if Y != 0 {
		goto R
	}
	aN = 0
S:
	aO = aN + F
	aP = Fn9061(m, k, aO)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	if aP != 0 {
		ac = aP
		ad = aO
		goto l
	}
	aQ = Fn9061(m, k, F)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	if aQ != 0 {
		ac = aQ
		ad = F
		goto l
	}
	Z = w - l
	if Z == 0 {
		goto T
	}
	bj = *I(p.Add(a, v(u(l3))+4))
	base.MemoryCopy(m, k+l, bj, Z)
T:
	bk = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(l3))+4)) = bk + Z
	bl = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = bl | 32
	aR = *I(p.Add(a, v(u(l3))+68))
	*I(p.Add(a, v(u(l3))+68)) = aR + -1 | aR
	if t != 0 {
		goto m
	}
	aa = l3 + 72
U:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bm = 0
	bn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), base.Ui32(ab), base.Ui32(bm)))
	if ab != bn {
		goto U
	}
	if ab&1073741824 == 0 {
		goto m
	}
	bo = Fn9368(m, aa, 1)
	a = m.M
m:
	bp = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bp+28)), 0, 4))) = 48
	return -1
l:
	*I(p.Add(a, u(l1))) = ad
	*I(p.Add(a, u(l0))) = ac
	bq = *I(p.Add(a, v(u(l3))+4))
	aS = bq
	q = ac
	N = ad
	goto I
P:
	aM = i(u(F) >> 1)
	goto Q
R:
	aN = aM
	goto S
d:
	return 0
K:
	bs = *I(p.Add(a, v(u(l3))+8))
	if O == bs {
		goto V
	}
	*I(p.Add(a, v(u(l3))+4)) = O + 1
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	P = bt
W:
	ae = h + 1
	if u(ae) < u(N) {
		goto X
	}
	bw = *I(p.Add(a, v(u(l3))+4))
	aV = bw + -1
	*I(p.Add(a, v(u(l3))+4)) = aV
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))) = b(P)
	k = q
	w = N
	l = h
	goto g
V:
	aT = Fn9379(m, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	if aT != -1 {
		P = aT
		goto W
	}
	if h == 0 {
		goto Y
	}
	bv = i(*B(p.Add(a, u(l3))))
	if bv&16 != 0 {
		G = h
		goto i
	}
Y:
	aU = -1
	if t == 0 {
		aW = aU
		goto L
	}
	ah = aU
	goto j
X:
	*B(p.Add(a, base.MemoryEA(m, v(u(q+h)), 0, 1))) = b(P)
	if base.I32_extend8_s(P) != l2 {
		k = q
		w = N
		l = ae
		goto g
	}
	G = ae
	goto i
}
func Fn11026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, s, d, t, Q, R, S, T, U, h, V, W, X, Y, Z i
	var aa, ab, k, w, e, x, l, y, ac, ad, ae, af, ag, z, A, ah i
	var C, n, D, f, o, E, g, F, q, G, ai, aj, ak, al, am, H i
	var K, an, L, r, N i
	var O, ao, ap j
	P = m.G0
	c = P - 80
	m.G0 = c
	s = 65536
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))) = b(d)
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 8))) = O
	*I(p.Add(a, v(u(c))+56)) = s
	*I(p.Add(a, v(u(c))+52)) = s
	t = 18399584
	*I(p.Add(a, v(u(c))+48)) = t
	*I(p.Add(a, v(u(c))+44)) = t
	*I(p.Add(a, v(u(c))+40)) = d
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17901588, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = Q
	*I(p.Add(a, v(u(c))+72)) = 4192
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+28)) = d
	*J(p.Add(a, v(u(c))+20)) = O
	*I(p.Add(a, v(u(c))+32)) = c + 40
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	T = Fn28831(m, c+20, l1, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	h = 1
	if T != 0 {
		f = h
		goto c
	}
	V = Fn17269(m, l0, c+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	switch V + -1 {
	case 0:
		f = h
		goto c
	case 1:
		goto f
	default:
	}
	f = 0
c:
	o = *I(p.Add(a, v(u(c))+20))
	if o == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(c))+24))
	if o == E {
		goto d
	}
	g = E + -92
g:
	F = g + 88
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = 0
	*I(p.Add(a, u(F))) = G
	if q == G {
		goto h
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	m.T0[aj].(func(*base.Module, i))(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	al = Fn17281(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if o != al {
		g = g + -92
		goto g
	}
d:
	H = *I(p.Add(a, v(u(c))+40))
	if H == 0 {
		goto i
	}
	K = 0
	*I(p.Add(a, v(u(c))+40)) = K
	an = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+52)) = an
	*I(p.Add(a, v(u(c))+64)) = K
	L = 18399584
	*I(p.Add(a, v(u(c))+48)) = L
	*I(p.Add(a, v(u(c))+44)) = L
	r = H
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if N != 0 {
		r = N
		goto j
	}
i:
	m.G0 = c + 80
	return f
b:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if k == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if k == w {
		goto e
	}
	e = w + -92
k:
	x = e + 88
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = 0
	*I(p.Add(a, u(x))) = y
	if l == y {
		goto l
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	af = Fn17281(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if k != af {
		e = e + -92
		goto k
	}
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if z == 0 {
		goto m
	}
	A = 0
	*I(p.Add(a, v(u(c))+40)) = A
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(c))+52)) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = A
	C = 18399584
	*I(p.Add(a, v(u(c))+48)) = C
	*I(p.Add(a, v(u(c))+44)) = C
	n = z
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, n)
	a = m.M
	if D != 0 {
		n = D
		goto n
	}
m:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
a:
	return 0
f:
	X = *I(p.Add(a, v(u(l0))+24))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 204, 8)))
	Z = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(c))+8)) = Z
	*J(p.Add(a, u(c))) = base.I64_rotl(ao, j(32))
	Fn52178(m, 3648, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = h
	goto c
}
func Fn14679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, r, s, t, g, w, h, x, c, d, l, n, o, q, y i
	var z, A, C i
	var D j
	if l1 == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
		f = 1
		*I(p.Add(a, v(u(l0))+v(k[2]))) = e | f
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6232, 1))))
		if r != f {
		} else {
			*I(p.Add(a, v(u(l0))+v(k[2]))) = e | 8193
		}
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	t = *I(p.Add(a, v(u(l0))+v(k[3])))
	if t < 0 {
		g = s
	} else {
		g = l0 + 4604
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	h = g + w*36 + l1*12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if x != 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
		d = h + 8
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(l)
		*I(p.Add(a, v(u(d))+4)) = l2
		if l1 != 0 {
			n = 16
		} else {
			n = l
		}
		o = c + n + 16
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		if q == d {
		} else {
			*I(p.Add(a, u(d))) = q
		}
		*I(p.Add(a, u(o))) = d
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
		if y != 0 {
		} else {
			z = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c+l1<<4)), 8, 1))) = b(z)
		}
		A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
		if A != -1 {
		} else {
			*I(p.Add(a, v(u(c))+40)) = 1
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = 20
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = 7235411361152596301
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = D
			C = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
			*I(p.Add(a, v(u(c))+60)) = C
		}
	}
	return
}
func Fn15668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, l, n, F, h, G, d, H, K, o, L, f, N, q, O i
	var P, Q, R, T, U, V, W, X, Y, r, Z, aa, ab, ac, s, t i
	var e, ad, ae, af, ag, ah, ai, aj, g, ak, w, al, x, y, am, an i
	var ao, ap, aq, ar, as, at, z, A, C, D, k i
	var au, av, aw j
	_ = ak
	E = m.G0
	c = E - 1232
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 196, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 200, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	G = Fn9478(m, h)
	a = m.M
	d = Fn12388(m, c+24)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 480, 4))) = F
	*I(p.Add(a, v(u(d))+12)) = n
	*I(p.Add(a, v(u(d))+100)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4))) = G
	*I(p.Add(a, v(u(d))+16)) = h
	*I(p.Add(a, v(u(d))+452)) = -2147483648
	H = Fn15666(m, l0, l1, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		k = 0
		goto b
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(o)
	*I(p.Add(a, v(u(c))+12)) = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4)))
	*I(p.Add(a, v(u(c))+8)) = L
	f = Fn15792(m, c+8, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if f == 0 {
		r = o
		goto e
	}
	q = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	P = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, v(u(l0))+40))
	R = Fn15137(m, O, P, Q, n, l0+100, h, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	r = base.B2i32(R != 0)
e:
	Z = i(*B(p.Add(a, v(u(c))+16)))
	if Z != 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = 9969724
	aa = *I(p.Add(a, v(u(c))+8))
	Fn15035(m, aa+776, c+1228)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
f:
	if r == 0 {
		k = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if s != t {
		goto h
	}
	C = 1
	D = f
i:
	k = C | D
b:
	m.G0 = c + 1232
	return k
a:
	return 0
c:
	U = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if V != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = 9969724
	W = *I(p.Add(a, v(u(c))+8))
	Fn15035(m, W+776, c+1228)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
k:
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
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = s
l:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if ad < 0 {
		goto m
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ae
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = av
n:
	ai = *I(p.Add(a, v(u(l0))+872))
	aj = *I(p.Add(a, v(u(c))+8))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	ak = base.B2i32(g < 0)
	if g < 0 {
		goto o
	}
	w = c + 8
p:
	al = *I(p.Add(a, v(u(c))+12))
	if g < 0 {
		goto q
	}
	x = g
r:
	y = Fn15188(m, ai, d, w, x, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto s
	}
	ar = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ar {
		goto t
	}
	as = *I(p.Add(a, v(u(c))+8))
	at = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, as, at&2147483647)
	a = m.M
t:
	if y != 0 {
		goto d
	}
	z = e + 12
	if z != t {
		e = z
		goto l
	}
	A = f
u:
	C = y ^ 1
	D = A
	goto i
d:
	A = 0
	goto u
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	Fn7948(m, c+8, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
s:
	an = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ao {
		goto v
	}
	ap = *I(p.Add(a, v(u(c))+8))
	aq = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
o:
	w = aj
	goto p
q:
	x = al
	goto r
	goto d
}
func Fn18590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var af, c, E, F, y, n, d, ag, e, ah, ai, f, G, K, aj, s i
	var o, L, N, O, ak, al, am, an, P, z, ao, Q, R, ap, aq, S i
	var T, A, ar, as, at, au, V, av, aw, t, ax, W, ay, l, q, X i
	var Y, Z, aa, C, ab, az, aA, ac, aB, aC, ad, aD, aE, ae, D, aF i
	var w, aG, g, r, aH, x i
	var aI, aJ j
	af = m.G0
	c = af - 32
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if E == F {
		goto f
	}
	y = E
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	d = Fn16235(m, 424, l6, 9685386)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	e = d + 20
	ah = 3
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(ah)
	f = 0
h:
	G = e + f
	if f == 192 {
		goto i
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G+7)), 0, 1))) = b(K)
	if K != 0 {
		f = f + 1
		goto h
	}
j:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	s = 0
	o = f + 8
k:
	L = e + o
	if s == 192 {
		goto l
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[4]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		s = s + O
		o = o + O
		goto k
	}
m:
	al = o + -5
	*H(p.Add(a, u(e))) = h(al)
	am = i(*H(p.Add(a, v(u(e))+2)))
	an = o - am + -8
	*H(p.Add(a, v(u(e))+4)) = h(an)
	*I(p.Add(a, v(u(d))+420)) = 376
	*I(p.Add(a, v(u(d))+416)) = 503841
	P = 0
	*I(p.Add(a, v(u(d))+16)) = P
	*J(p.Add(a, u(d))) = 0
	z = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+8)) = z
	if z == P {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = d + 8
n:
	*I(p.Add(a, v(u(d))+12)) = n + 636
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 636, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 640, 4))) = c + 28
	*I(p.Add(a, v(u(c))+28)) = n + 628
	ao = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+24)) = ao + 2
	Q = y + 4
	if Q != F {
		y = Q
		goto g
	}
f:
	R = 1
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ap = Fn15020(m, l0+776, c+24, aI)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		x = R
		goto b
	}
	S = *I(p.Add(a, u(l3)))
	T = *I(p.Add(a, v(u(l3))+4))
	if S == T {
		goto o
	}
	A = S
p:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn25108(m, l0, as, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		x = R
		goto b
	}
	V = A + 4
	if V != T {
		A = V
		goto p
	}
o:
	*I(p.Add(a, v(u(c))+20)) = 0
	*J(p.Add(a, v(u(c))+12)) = 0
	av = Fn18589(m, l0, l1, l2, l4, l6, c+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+12))
	if av == 0 {
		goto q
	}
	g = t
	r = 1
c:
	if g == 0 {
		x = r
		goto b
	}
	*I(p.Add(a, v(u(c))+16)) = g
	aH = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, g, aH-g)
	a = m.M
	x = r
b:
	m.G0 = c + 32
	return x
a:
	return 0
i:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+7)), 0, 1))) = b(aj)
	goto j
l:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ak)
	goto m
d:
	aF = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = w
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn9018(m, w, aG-w)
	a = m.M
r:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
q:
	ax = *I(p.Add(a, v(u(c))+16))
	if t == ax {
		g = t
		r = 0
		goto c
	}
	W = *I(p.Add(a, v(u(l3))+4))
	ay = *I(p.Add(a, u(l3)))
	l = t
	q = ay
s:
	X = base.B2i32(q != W)
	if q == W {
		g = l
		r = X
		goto c
	}
	Y = *I(p.Add(a, v(u(c))+16))
	if l == Y {
		D = l
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	C = l
t:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	aA = Fn9471(m, aa, az)
	a = m.M
	if aA != 0 {
		goto u
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	aC = Fn9471(m, ac, aB)
	a = m.M
	if aC == 0 {
		goto v
	}
u:
	ad = C + 4
	if ad != Y {
		C = ad
		goto t
	}
	D = l
e:
	l = D
	q = q + 4
	goto s
v:
	aD = Fn46399(m, l0, aa, ac, 0, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(c))+12))
	if aD != 0 {
		g = ae
		r = X
		goto c
	}
	D = ae
	goto e
}
func Fn22095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, d, Z, aa, ab, C, ac, ad, D, c, ae, af, ag, ah, f, E i
	var ai, F, aj, ak, l, al, am, an, G, ao, g, ap, aq, ar, n, H i
	var as, at, au, av, o, q, h, K, r, aw, L, ax, N, O, P, ay i
	var az, aA, aB, s, e, t, Q, aC, aD, w, x, R, aE, y, aF, S i
	var T, U, V, W, aG, X, aH, z i
	var A, aI j
	_ = aA
	Y = m.G0
	d = Y - 112
	m.G0 = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aa = Fn16390(m, Z, 20000, d+36)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		z = 1
		goto d
	}
	C = *I(p.Add(a, v(u(l1))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1024, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 76, 4)))
	D = 0
	c = Fn20689(m, d+36, C, ad, D, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = A
	*I(p.Add(a, v(u(c))+48)) = l0 + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+65)), 0, 8))) = A
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ag = Fn20850(m, af, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = 1
	if ag != 0 {
		e = f
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if E == 0 {
		goto g
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 353, 1))) = b(ai)
	*I(p.Add(a, v(u(l0))+316)) = E
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if F == 0 {
		goto h
	}
	aj = Fn20850(m, F, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		e = f
		goto a
	}
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l != 0 {
		goto i
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	switch al + -1 {
	case 0:
		goto j
	default:
		e = 0
	case 2:
		goto k
	}
a:
	t = *I(p.Add(a, v(u(c))+20))
	Q = *I(p.Add(a, v(u(c))+24))
	if t == Q {
		goto l
	}
	aC = *I(p.Add(a, v(u(c))+16))
	aD = *I(p.Add(a, v(u(c))+36))
	w = t
	x = t * 40
m:
	R = base.I32_div_u_s(w, i(25))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+aD<<2+R<<2)), 0, 4)))
	y = aE + (x - R*1000)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 4)))
	S = 1
	T = i(u(aF) >> (uint(S) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4))) = T
	U = w + S
	if Q != U {
		w = U
		x = x + 40
		goto m
	}
l:
	V = *I(p.Add(a, u(c)))
	W = 0
	*I(p.Add(a, u(c))) = W
	aG = *I(p.Add(a, v(u(c))+28))
	X = i(u(aG) >> 1)
	*I(p.Add(a, v(u(c))+24)) = X
	*I(p.Add(a, v(u(c))+20)) = X
	if V == W {
		z = e
		goto d
	}
	Fn20692(m, c, V)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	z = e
d:
	m.G0 = d + 112
	return z
c:
	return 0
n:
	s = 0
	if n == s {
		e = s
		goto a
	}
	*I(p.Add(a, v(u(l0))+316)) = n
	e = s
	goto a
b:
	az = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aA = Fn20728(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto c
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	g = G
o:
	if g == G+ao<<2 {
		goto p
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = Fn20850(m, ap, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == 0 {
		g = g + 4
		goto o
	}
	e = f
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 769997
	Fn52178(m, 1492, 0, d+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = 1
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 945106
	Fn52178(m, 1492, 0, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	e = 1
	goto a
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if H == 0 {
		goto n
	}
	if H == n {
		e = 0
		goto a
	}
	as = *I(p.Add(a, v(u(c))+4))
	at = *I(p.Add(a, v(u(l1))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 1756, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	o = 1484
	q = 0
	h = -40
q:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[6]))), 0, 4)))
	if o < r {
		goto e
	}
	if K+r <= o {
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	L = 2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+(o-r)<<(uint(L)%32)+q<<(uint(L)%32))), 0, 4)))
	O = ax
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = O
	P = 32
	Fn24162(m, as, l0+P, 202486, d+P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	e = f
	goto a
f:
	O = 433701
	goto r
e:
	N = h + 4
	if N != 0 {
		q = K + q
		h = N
		goto q
	}
	goto f
	goto f
}
func Fn25271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, U, V, W, l, X, t, Y, Z, aa, c, g, ab, ac, ad, ae i
	var af, ag, ah, L, N, n, ai, w, aj, ak, al, f, am, e, k, an i
	var O, P, o, q, ao, x, y, ap, aq, r, z, ar, Q, A, C, as i
	var R, S, s, at i
	var E, F, T, G j
	var au, av d
	K = m.G0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 232, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	t = *I(p.Add(a, v(u(l))+4))
	if u(X-t) < 136 {
		goto c
	}
	*I(p.Add(a, v(u(l))+4)) = t + 136
	c = t
d:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = g
	E = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = E
	F = 0
	*J(p.Add(a, v(u(c))+80)) = F
	*J(p.Add(a, v(u(c))+72)) = E
	*J(p.Add(a, v(u(c))+64)) = E
	T = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = T
	*I(p.Add(a, v(u(c))+48)) = g
	*J(p.Add(a, v(u(c))+40)) = F
	G = 1
	*J(p.Add(a, v(u(c))+32)) = G
	*J(p.Add(a, v(u(c))+24)) = G
	*J(p.Add(a, v(u(c))+16)) = T
	*J(p.Add(a, v(u(c))+4)) = F
	ab = 255
	*B(p.Add(a, v(u(c))+3)) = b(ab)
	*I(p.Add(a, v(u(c))+104)) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(g)
	ac = i(*B(p.Add(a, v(u(c))+2)))
	ad = ac & 252
	*B(p.Add(a, v(u(c))+2)) = b(ad)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = G
	*I(p.Add(a, v(u(c))+96)) = l1
	*I(p.Add(a, v(u(c))+100)) = W
	ae = 43
	*B(p.Add(a, u(c))) = b(ae)
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = au
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*D(p.Add(a, v(u(c))+64)) = av
	af = *I(p.Add(a, u(l2)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	L = ah + l3*88
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 4)))
	if N != 0 {
		e = N
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+12))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(ai-w) < 16 {
		goto f
	}
	*I(p.Add(a, v(u(n))+4)) = w + 16
	f = w
g:
	if f == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*J(p.Add(a, v(u(f))+4)) = 0
	am = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(f))) = am
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(L+80)), 0, 4))) = f
	e = f
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if k != an {
		s = k
		goto b
	}
	O = k << 1
	P = 20
	if u(P) < u(O) {
		goto i
	}
	o = P
j:
	if u(o) <= u(k) {
		s = k
		goto b
	}
	q = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	x = *I(p.Add(a, v(u(q))+4))
	y = o << 2
	if u(ao-x) < u(y) {
		goto k
	}
	*I(p.Add(a, v(u(q))+4)) = x + y
	r = x
l:
	if r == 0 {
		goto m
	}
	z = *I(p.Add(a, v(u(e))+8))
	if z == 0 {
		goto n
	}
	ar = *I(p.Add(a, v(u(e))+4))
	Q = z
	A = ar
	C = r
o:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = as
	R = 4
	S = Q + -1
	if S != 0 {
		Q = S
		A = A + R
		C = C + R
		goto o
	}
n:
	*I(p.Add(a, v(u(e))+12)) = o
	*I(p.Add(a, v(u(e))+4)) = r
	s = z
b:
	*I(p.Add(a, v(u(e))+8)) = s + 1
	at = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(at+s<<2)), 0, 4))) = c
m:
	return c
c:
	Y = Fn52150(m, l, 136)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		c = Y
		goto d
	}
	m.ExcPending = 0
	m.G0 = K
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	aj = Fn52150(m, n, 16)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		f = aj
		goto g
	}
	m.ExcPending = 0
	m.G0 = K
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = O
	goto j
k:
	ap = Fn52150(m, q, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
	goto l
}
func Fn25701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, e, aa, n, ab, x, ac, c, r, y, ad, ae, z, af, h, A i
	var ag, ah, ai, C, aj, D, ak, al, am, an, ao, ap, E, o, g, k i
	var aq, ar, as, F, at, G, au, H, av, aw, ax, ay, q, az, K, aA i
	var d, s, L, aB, aC, N, aD, l, O, aE, aF, aG, P, aH, Q, aI i
	var aJ, aK, aL, aM, aN, R, f i
	var aO, S, aP, T, t, V, aQ, w, W, X, aR, Y j
	_ = at
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	n = Fn25697(m, aa, l3, aO, 0, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l4 != 0 {
		C = n
		goto e
	}
	x = Fn9798(m, 184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	S = 0
	c = Fn12990(m, x)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = S
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+120)) = n
	ad = 8
	*B(p.Add(a, v(u(c))+98)) = b(ad)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(y)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(ae)
	aP = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	T = aP * 21
	if base.I32_wrap_i64(j(v(T)>>32)) != 0 {
		goto f
	}
	z = base.I32_wrap_i64(T)
g:
	*I(p.Add(a, v(u(c))+80)) = z
	af = 8
	*B(p.Add(a, v(u(c))+98)) = b(af)
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(h)
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	A = 1
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = h
	*I(p.Add(a, v(u(c))+172)) = l1
	*I(p.Add(a, v(u(c))+168)) = l0
	*I(p.Add(a, v(u(c))+164)) = h
	*I(p.Add(a, u(c))) = 9759024
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn10363(m, c, ag, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = A
		goto b
	}
	C = c
e:
	aj = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aj+l1<<2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = al
	am = Fn26731(m, e+8, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	ao = *I(p.Add(a, u(D)))
	ap = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 120, 4))) = ap
d:
	if l2 < l1 {
		f = 0
		goto b
	}
	if l4 != 0 {
		goto h
	}
	E = l1
i:
	o = l1 - l2
	g = 0
	k = l1 << 2
j:
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, v(u(l0))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+k)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 152, 8)))
	at = base.B2i32(o == g)
	if o == g {
		goto k
	}
	V = t
l:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 8)))
	if g != 0 {
		goto m
	}
	w = t
n:
	if o == g {
		goto o
	}
	W = w
p:
	G = Fn25697(m, aq, l3, V, W, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G == 0 {
		goto q
	}
	H = 1
	av = *I(p.Add(a, v(u(l0))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+k)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 28, 4)))
	q = Fn25699(m, l0, ay, G, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if q == 0 {
		f = H
		goto b
	}
	if l4 != 0 {
		P = q
		goto r
	}
	K = Fn9798(m, 184)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K == 0 {
		f = H
		goto b
	}
	X = 0
	d = Fn12990(m, K)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = X
	s = 1
	*I(p.Add(a, v(u(d))+136)) = s
	*B(p.Add(a, v(u(d))+132)) = b(s)
	*I(p.Add(a, v(u(d))+128)) = s
	L = 0
	*I(p.Add(a, v(u(d))+112)) = L
	*I(p.Add(a, v(u(d))+120)) = q
	aB = 8
	*B(p.Add(a, v(u(d))+98)) = b(aB)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(L)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(aC)
	aR = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Y = aR * 21
	if base.I32_wrap_i64(j(v(Y)>>32)) != 0 {
		goto s
	}
	N = base.I32_wrap_i64(Y)
t:
	*I(p.Add(a, v(u(d))+80)) = N
	aD = 8
	*B(p.Add(a, v(u(d))+98)) = b(aD)
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(l)
	*B(p.Add(a, v(u(d))+104)) = b(l)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	O = 1
	*I(p.Add(a, v(u(d))+80)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4))) = l
	*I(p.Add(a, v(u(d))+172)) = l1
	*I(p.Add(a, v(u(d))+168)) = l0
	*I(p.Add(a, v(u(d))+164)) = l
	*I(p.Add(a, u(d))) = 9759024
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = Fn10363(m, d, aE, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		f = O
		goto b
	}
	P = d
r:
	aH = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aH+k)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aJ
	aK = Fn26731(m, e+12, P)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
	aM = *I(p.Add(a, u(Q)))
	aN = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 120, 4))) = aN
q:
	R = g + -1
	if o+-1 != R {
		g = R
		k = k + 4
		goto j
	}
	f = 0
b:
	m.G0 = e + 16
	return f
c:
	f = 1
	goto b
a:
	return 0
f:
	z = -1
	goto g
h:
	E = -2
	goto i
k:
	V = t | j(-9223372036854775807-1)
	goto l
m:
	w = aQ
	goto n
o:
	W = w | j(-9223372036854775807-1)
	goto p
s:
	N = -1
	goto t
}
func Fn25832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64, l9 int32) {
	a := m.M
	var E, b, F, G, H, K, n, o, L, N, q, r, s, O, h, P i
	var Q, R, c, t, S, T, w, k, x, U, V, W, X, Y, Z i
	var aa, ab d
	var f, ac, l, e, ad, g, y, z, A, C j
	E = m.G0
	b = E - 128
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 8))) = 0
	aa = *D(p.Add(a, v(u(l3))+64))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 8))) = aa
	ab = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(l3))+16)) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = 1
	if 63 < u(l6) {
		goto e
	}
	*J(p.Add(a, v(u(b))+112)) = 1
f:
	*J(p.Add(a, v(u(b))+104)) = 0
	if u(l6) <= u(l7) {
		goto g
	}
	f = *J(p.Add(a, v(u(b))+120))
	if f&1 == 0 {
		goto h
	}
	l = f | j(1)<<(uint(base.I64_extend_i32_u(l7+1))%64)
i:
	e = *J(p.Add(a, v(u(b))+112))
	if l9 != 0 {
		g = e
		goto b
	}
	if e&1 == 0 {
		goto j
	}
	g = e | j(1)<<(uint(base.I64_extend_i32_u(l7+1))%64)
b:
	*J(p.Add(a, v(u(b))+88)) = g
	*J(p.Add(a, v(u(b))+96)) = l
	*J(p.Add(a, v(u(b))+32)) = l
	*J(p.Add(a, v(u(b))+24)) = g
	Fn25807(m, l0, l1, b+32, b+24, 0, l3, b+104)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = r * 20
	O = i(*B(p.Add(a, u(l3))))
	h = *I(p.Add(a, v(u(q))+4))
	if r == 0 {
		k = h
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P+Q<<2)), 0, 4)))
	c = h
	t = s
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if S != l4 {
		goto m
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if T == R {
		k = c
		goto c
	}
m:
	w = t + -20
	if w != 0 {
		c = c + 20
		t = w
		goto l
	}
d:
	if O&255 != 16 {
		goto n
	}
	*D(p.Add(a, v(u(l3))+56)) = l8
n:
	A = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+64)) = A
	C = 0
	*J(p.Add(a, v(u(b))+56)) = C
	*J(p.Add(a, v(u(b))+16)) = A
	*J(p.Add(a, v(u(b))+8)) = C
	Fn25808(m, l0, j(1)<<(uint(base.I64_extend_i32_u(l1))%64), b+16, b+8, l3, 297760)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.G0 = b + 128
	return
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	Fn19048(m, b+120, F, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+112)) = 1
	H = *I(p.Add(a, v(u(l2))+20))
	Fn19048(m, b+112, H, l6)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto f
	}
a:
	return
g:
	y = *J(p.Add(a, v(u(b))+112))
	*J(p.Add(a, v(u(b))+72)) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(b))+80)) = z
	*J(p.Add(a, v(u(b))+48)) = z
	*J(p.Add(a, v(u(b))+40)) = y
	Fn25807(m, l0, l1, b+48, b+40, 0, l3, b+104)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
h:
	n = base.I32_wrap_i64(f) + i(u(l7)>>3)&536870904
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(n))+8)) = ac | j(1)<<(uint(base.I64_extend_i32_u(l7&63))%64)
	l = f
	goto i
j:
	o = base.I32_wrap_i64(e) + i(u(l7)>>3)&536870904
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = ad | j(1)<<(uint(base.I64_extend_i32_u(l7&63))%64)
	g = e
	goto b
c:
	if k == h+s {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+48))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(U+X*40)), 32, 4)))
	*I(p.Add(a, v(u(l3))+4)) = Y
	goto d
}
func Fn26167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aP, d, l, aQ, aa, aR, ab, ac, x, ad, ae, y, n, z, A, C i
	var af, aS, ag, aT, ah, ai, D, aj, ak, al, aU, E, am, F, an, aV i
	var o, ao, ap, aq, G, aW, H, q, r, aX, ar, aY, as, at, J, au i
	var av, K, s, L, N, O, aw, aZ, ax, a0, ay, az, P, aA, aB, aC i
	var a1, Q, aD, R, aE, a2, t, aF, aG, aH, S, a3, T, w, aI, a4 i
	var c, aJ, e, a5, a6, a7, a8, U, aK, f, a9, ba, bb, bc, V, W i
	var aL, bd, be, bf, aM, bg, aN, aO, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, bq, br, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, bC, g i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, X, bU, bV, bW, bX, Y, bY, bZ, b0, b1, b2, b3, Z i
	var b4, b5 j
	_, _, _, _, _, _, _ = be, bj, br, bF, bN, bZ, b2
	aP = m.G0
	d = aP - 16
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14839972, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = aQ + 52
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aR != 0 {
		goto j
	}
	q = 0
b:
	if q < 1 {
		goto k
	}
	r = *I(p.Add(a, k[7]))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = aX + 52
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if aY != 0 {
		goto l
	}
	w = 0
c:
	if 0 < w {
		goto m
	}
k:
	aI = 0
	Fn52178(m, 1244, aI, aI)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = -1
d:
	m.G0 = d + 16
	return Z
m:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 140, 4)))
	aJ = *I(p.Add(a, v(u(l3))+128))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 468, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i, i) i)(m, e, q+-1, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		V = e
		goto n
	}
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = U
	*B(p.Add(a, v(u(e))+177)) = b(U)
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4))) = aK
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 468, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i, i) i)(m, f, w+-1, aK)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto o
	}
	V = f
n:
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 260, 4))) = W
	*B(p.Add(a, v(u(V))+177)) = b(W)
	aL = *I(p.Add(a, v(u(l1))+4))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 288, 4)))
	if bd == W {
		goto p
	}
	be = Fn14703(m, aL)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
p:
	aM = 0
	Fn52178(m, 1244, aM, aM)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Z = -1
	goto d
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac != 0 {
		goto q
	}
	aq = 0
r:
	G = 0
	if aq == G {
		H = G
		goto e
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aW == 0 {
		H = G
		goto e
	}
	H = -1
e:
	q = H
	goto b
q:
	x = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = ac
	n = x
	z = x
s:
	if ae&255 != 0 {
		goto t
	}
	ak = l
	al = y
u:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	E = ak
	am = aU
v:
	if am&255 != 0 {
		goto w
	}
	F = E
x:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if an == 32 {
		goto y
	}
	if an == 0 {
		goto z
	}
	o = n
f:
	ao = z + 1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ao<<2)), 0, 4)))
	if ap != 0 {
		y = ap
		n = o
		z = ao
		goto s
	}
	aq = o
	goto r
t:
	A = l
	C = y
	af = ae
A:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+af&255)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+ag)), 0, 1))))
	if aS != aT {
		E = A
		am = ag
		goto v
	}
	ah = 1
	ai = C + ah
	D = A + ah
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aj != 0 {
		A = D
		C = ai
		af = aj
		goto A
	}
	ak = D
	al = ai
	goto u
w:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aV != 0 {
		o = n
		goto f
	}
	o = n + x
	goto f
y:
	F = F + 1
	goto x
z:
	q = z + 1
	goto b
l:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if at != 0 {
		goto B
	}
	aH = 0
C:
	S = 0
	if aH == S {
		T = S
		goto g
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if a3 == 0 {
		T = S
		goto g
	}
	T = -1
g:
	w = T
	goto c
B:
	J = 0
	au = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	K = at
	s = J
	L = J
D:
	if av&255 != 0 {
		goto E
	}
	aB = r
	aC = K
F:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	Q = aB
	aD = a1
G:
	if aD&255 != 0 {
		goto H
	}
	R = Q
I:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if aE == 32 {
		goto J
	}
	if aE == 0 {
		goto K
	}
	t = s
h:
	aF = L + 1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(as+aF<<2)), 0, 4)))
	if aG != 0 {
		K = aG
		s = t
		L = aF
		goto D
	}
	aH = t
	goto C
E:
	N = r
	O = K
	aw = av
L:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+aw&255)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+ax)), 0, 1))))
	if aZ != a0 {
		Q = N
		aD = ax
		goto G
	}
	ay = 1
	az = O + ay
	P = N + ay
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aA != 0 {
		N = P
		O = az
		aw = aA
		goto L
	}
	aB = P
	aC = az
	goto F
H:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if a2 != 0 {
		t = s
		goto h
	}
	t = s + J
	goto h
J:
	R = R + 1
	goto I
K:
	w = L + 1
	goto c
a:
	return 0
o:
	aN = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = aN
	*B(p.Add(a, v(u(f))+177)) = b(aN)
	aO = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = aO
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 32, 4)))
	bj = m.T0[bi].(func(*base.Module, i, j, i) i)(m, c, base.I64_extend_i32_s(l4), aO)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 108, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, u(c)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 268, 4)))
	br = m.T0[bq].(func(*base.Module, i, i, i, i) i)(m, c, d+8, bn, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(l2))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	bv = Fn14719(m, bt, bu, d+8, 1, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		Y = U
		goto i
	}
	h = 0
M:
	bx = *I(p.Add(a, u(c)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 52, 4)))
	b4 = m.T0[by].(func(*base.Module, i) j)(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if base.I32_extend16_s(base.I32_wrap_i64(b4)) != l4 {
		Y = h
		goto i
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 52, 4)))
	b5 = m.T0[bB].(func(*base.Module, i) j)(m, aJ)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l3))+8))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	bF = m.T0[bE].(func(*base.Module, i, j, i) i)(m, g, b5, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, u(g)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 108, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, u(g)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 268, 4)))
	bN = m.T0[bM].(func(*base.Module, i, i, i, i) i)(m, g, d, bJ, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, v(u(l1))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	bR = Fn14719(m, bP, bQ, d, 1, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		X = h
		goto N
	}
	Fn26174(m, l0, h, l3, l5, l6, l7, l8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	X = h + 1
N:
	bU = *I(p.Add(a, v(u(l2))+4))
	bV = *I(p.Add(a, v(u(l2))+56))
	bW = Fn14717(m, bU, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		h = X
		goto M
	}
	Y = X
i:
	bY = *I(p.Add(a, v(u(l1))+4))
	bZ = Fn14703(m, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, v(u(l2))+4))
	b2 = Fn14703(m, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Z = Y
	goto d
}
func Fn26331(m *base.Module) int32 {
	a := m.M
	var n, R, d, x, y, S, T, U, V, z, W, X, Y, Z, aa, ab i
	var g, A, C, ac, ad, h, D, E, ae, af, l, F, G, e, ag, f i
	var ah, ai, aj, o, c, ak, q, H, al, am, an, ao, K, ap, L, N i
	var O i
	var aq, ar, r, as, at, au, s, av, aw, ax, t, ay, az, aA, P, Q j
	var w, aB j
	n = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, 0, 17906072, 8))) = 0
	*J(p.Add(a, k[8])) = 17592186048512
	x = 18399584
	*I(p.Add(a, k[9])) = x
	*I(p.Add(a, k[10])) = x
	*I(p.Add(a, base.MemoryEA(m, 0, 17906084, 4))) = 4192
	*I(p.Add(a, k[11])) = n
	*B(p.Add(a, k[12])) = b(n)
	*I(p.Add(a, base.MemoryEA(m, 0, 17906088, 4))) = n
	y = Fn9012(m, 28)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	T = Fn26334(m, y, d+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17906092, 4))) = T
	z = Fn9012(m, 28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	X = Fn26334(m, z, d+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17906164, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, 0, 17906716, 4))) = aa
	ab = m.G0
	g = ab - 32
	A = g + 16
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = r
	C = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = r
	as = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, 17906692, 0, 8))) = as
	at = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, 17906700, 0, 8))) = at
	au = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, 17906708, 0, 8))) = au
	ac = 0
	*I(p.Add(a, k[13])) = ac
	ad = m.G0
	h = ad - 32
	D = h + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = s
	E = h + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = s
	av = *J(p.Add(a, v(u(h))+8))
	*J(p.Add(a, base.MemoryEA(m, 17905996, 0, 8))) = av
	aw = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, 17906004, 0, 8))) = aw
	ax = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, 17906012, 0, 8))) = ax
	ae = 0
	*I(p.Add(a, k[14])) = ae
	af = m.G0
	l = af - 32
	F = l + 16
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = t
	G = l + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = t
	ay = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, base.MemoryEA(m, 17906024, 0, 8))) = ay
	az = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, 17906032, 0, 8))) = az
	aA = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, 17906040, 0, 8))) = aA
	e = Fn9013(m, 72, 9685386)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = P
d:
	*I(p.Add(a, k[15])) = e
	f = Fn9013(m, 72, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	ai = 0
	*I(p.Add(a, k[16])) = ai
f:
	O = 1
g:
	m.G0 = d + 16
	return O
a:
	return 0
b:
	V = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, y, 28)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
c:
	Z = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, z, 28)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
h:
	o = -48
i:
	c = Fn9012(m, 44)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1065353216
	q = *I(p.Add(a, k[17]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	am = *I(p.Add(a, v(u(H))+12))
	w = 0
	*J(p.Add(a, u(c))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = am
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+28)) = al
	*I(p.Add(a, v(u(c))+24)) = q
	Fn26335(m, c, 10)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[15]))), 0, 4))) = c
	N = o + 4
	if N != 0 {
		o = N
		goto i
	}
	O = 0
	goto g
e:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = Q
	aj = 0
	*I(p.Add(a, k[16])) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = Q
	if e != 0 {
		goto h
	}
	goto f
j:
	ao = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	K = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn26354(m, ap)
	a = m.M
	L = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = K
	if L == K {
		goto k
	}
	Fn9058(m, L)
	a = m.M
k:
	Fn9018(m, c, 44)
	a = m.M
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
}
func Fn26467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, D, c, E, r, F, G, K, L, N, O, f, P, Q, R, S i
	var T, g, U, l, W, X, Y, Z, s, t, aa, w, n, x, y, z i
	var ab, A, o, C i
	var ac, q, ad, e, ae j
	_, _, _, _ = N, R, X, ad
	d = 0
	D = m.G0
	c = D - 672
	m.G0 = c
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 8)))
	q = 1
	*J(p.Add(a, v(u(l0))+2328)) = ac + q
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	ad = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, E&63*1680, i(17711272), 8))), base.Ui64(q)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))) = b(d)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = e
	*J(p.Add(a, v(u(c))+32)) = 8796093024256
	r = 18399584
	*I(p.Add(a, v(u(c))+28)) = r
	*I(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8))) = e
	*I(p.Add(a, v(u(c))+616)) = d
	*I(p.Add(a, v(u(c))+88)) = d
	*B(p.Add(a, v(u(c))+86)) = b(d)
	*H(p.Add(a, v(u(c))+84)) = h(d)
	*I(p.Add(a, v(u(c))+76)) = c + 72
	*I(p.Add(a, v(u(c))+72)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c+656)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4))) = d
	*J(p.Add(a, v(u(c))+660)) = q
	*I(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+64)) = c + 68
	*J(p.Add(a, v(u(c))+648)) = e
	*I(p.Add(a, v(u(c))+604)) = d
	*B(p.Add(a, v(u(c))+92)) = b(d)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	Fn25221(m, F, l0, c+16, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[18]))) = c + 16
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+l2<<2)), 0, 4)))
	N = Fn13196(m, L, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+v(k[18])))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if P != 3 {
		g = f
		goto b
	}
	*I(p.Add(a, v(u(l1))+20)) = -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = Q
	*I(p.Add(a, v(u(c))+4)) = f + 76
	*I(p.Add(a, u(c))) = 511
	R = Fn9423(m, l1+44, 512, 172435, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+v(k[18])))
	g = T
b:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(l0))+v(k[18]))) = U
	l = 0
	*I(p.Add(a, u(g))) = l
	W = *I(p.Add(a, v(u(l0))+v(k[19])))
	X = Fn16042(m, 17823484, l0, W, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+20))
	if y == 0 {
		goto c
	}
	z = 0
	*I(p.Add(a, v(u(c))+20)) = z
	ab = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+32)) = ab
	*I(p.Add(a, v(u(c))+44)) = z
	A = 18399584
	*I(p.Add(a, v(u(c))+28)) = A
	*I(p.Add(a, v(u(c))+24)) = A
	o = y
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if C != 0 {
		o = C
		goto d
	}
c:
	m.G0 = c + 672
	return
a:
	Z = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if s == 0 {
		goto e
	}
	t = 0
	*I(p.Add(a, v(u(c))+20)) = t
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = t
	w = 18399584
	*I(p.Add(a, v(u(c))+28)) = w
	*I(p.Add(a, v(u(c))+24)) = w
	n = s
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, n)
	a = m.M
	if x != 0 {
		n = x
		goto f
	}
e:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return
}
func Fn26541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, E, d, f, F, G, H, q, K, L, N, O, P, Q, R, S i
	var T, U, V, r, e, W, X, Y, Z, aa, ab, ac, ad, ae, af, k i
	var s, ag, ah, t, c, ai, w, l, aj, x, ak, al, am, an, ao, ap i
	var aq, ar, as, at, g, au, n, av, y, aw, ax, ay, z, az, aA, aB i
	var aC, aD, aE, A, aF, aG, aH, aI, h i
	var C, D j
	o = 0
	E = m.G0
	d = E - 64
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	if F&1 == o {
		h = o
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = l0
	*I(p.Add(a, v(u(d))+52)) = l0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 21, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 1))) = b(G)
	H = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(d))+44)) = H
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<2)), 0, 4)))
	*I(p.Add(a, v(u(d))+48)) = N
	O = *I(p.Add(a, u(f)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 116, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 2 {
		r = 0
		goto g
	}
	S = *I(p.Add(a, u(f)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 672, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = base.B2i32(U == 54)
g:
	e = *I(p.Add(a, u(l4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 2 {
		k = e
		goto d
	}
	aa = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 672, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 54 {
		k = e
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	k = af
d:
	s = *I(p.Add(a, u(l4)))
	C = 4294967864
	*J(p.Add(a, v(u(d))+36)) = C
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 304, 4)))
	*J(p.Add(a, v(u(d))+16)) = C
	t = 1
	c = m.T0[ah].(func(*base.Module, i, i, i) i)(m, s, d+16, d+44)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		h = t
		goto b
	}
	w = *I(p.Add(a, u(l4)))
	if w == c {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	if l != 0 {
		goto i
	}
	x = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = x
	*I(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, u(l4))) = c
c:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 224, 4)))
	m.T0[ax].(func(*base.Module, i))(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if z&4 == 0 {
		A = z
		goto k
	}
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 116, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 3 {
		goto e
	}
	aD = i(*B(p.Add(a, v(u(c))+108)))
	if aD != 0 {
		goto e
	}
	aE = i(*B(p.Add(a, v(u(c))+111)))
	A = aE
k:
	if A&8 == 0 {
		goto l
	}
e:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 8)))
	*J(p.Add(a, v(u(d))+24)) = D
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 228, 4)))
	*J(p.Add(a, v(u(d))+8)) = D
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, c, l1, d+8, l0+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		h = t
		goto b
	}
l:
	h = 0
b:
	m.G0 = d + 64
	return h
a:
	return 0
h:
	if r == 0 {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 116, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 2 {
		g = c
		goto f
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 672, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 54 {
		g = c
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	g = at
f:
	if g == k {
		goto c
	}
	au = *I(p.Add(a, u(l4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 56, 4)))
	if n != 0 {
		goto m
	}
	y = 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = y
	*I(p.Add(a, v(u(g))+56)) = n
	goto c
i:
	aj = Fn9478(m, l)
	a = m.M
	x = aj
	goto j
m:
	av = Fn9478(m, n)
	a = m.M
	y = av
	goto n
}
func Fn26900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, e, S, d, q, T, U, V, W, X, r, Y, Z, aa, s i
	var t, ab, ac, w, ad, x, y, f, z, A, ae, af, ag, ah, ai, C i
	var l, D, aj, ak, al, E, F, am, G, n, K, L, an, N, O, ao i
	var P, o, Q i
	var g, ap j
	_, _ = ah, ak
	R = m.G0
	c = R - 656
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if S == 3 {
		L = 1
		goto b
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(d)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = g
	*J(p.Add(a, v(u(c))+16)) = 8796093024256
	q = 18399584
	*I(p.Add(a, v(u(c))+12)) = q
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+36)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = g
	*I(p.Add(a, v(u(c))+600)) = d
	*I(p.Add(a, v(u(c))+72)) = d
	T = 1
	*B(p.Add(a, v(u(c))+70)) = b(T)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+60)) = c + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 8))) = 1
	*J(p.Add(a, v(u(c))+632)) = g
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+588)) = d
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[18]))) = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+v(k[18])))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = 0
	*I(p.Add(a, v(u(l0))+v(k[18]))) = Y
	Z = *I(p.Add(a, v(u(c))+72))
	if Z != 3 {
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+600))
	s = c + 76
	t = c + 592
	ab = *I(p.Add(a, v(u(e))+72))
	if ab == 4 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = aa
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(e))+592)) = ac
	w = 596
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 1))) = b(ad)
	x = 0
	*B(p.Add(a, v(u(e))+597)) = b(x)
	y = e + 76
	f = x
e:
	z = y + f
	if f == 511 {
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	if A != 0 {
		f = f + 1
		goto e
	}
g:
	af = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, v(u(e))+72)) = 3
	*I(p.Add(a, v(u(e))+588)) = af
d:
	ag = *I(p.Add(a, v(u(c))+600))
	ah = Fn25216(m, e, l0, ag, t, 2, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	C = *I(p.Add(a, v(u(c))+52))
	if C == 0 {
		goto h
	}
	l = C
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 236, 4)))
	aj = *I(p.Add(a, v(u(l))+232))
	if aj == 2 {
		goto j
	}
	ak = Fn25215(m, e, l0, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	if D != 0 {
		l = D
		goto i
	}
h:
	E = *I(p.Add(a, v(u(c))+4))
	if E == 0 {
		goto k
	}
	F = 0
	*I(p.Add(a, v(u(c))+4)) = F
	am = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+16)) = am
	*I(p.Add(a, v(u(c))+28)) = F
	G = 18399584
	*I(p.Add(a, v(u(c))+12)) = G
	*I(p.Add(a, v(u(c))+8)) = G
	n = E
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, n)
	a = m.M
	if K != 0 {
		n = K
		goto l
	}
k:
	L = base.B2i32(W != 0)
b:
	m.G0 = c + 656
	return L
a:
	an = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if N == 0 {
		goto m
	}
	O = 0
	*I(p.Add(a, v(u(c))+4)) = O
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(c))+16)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = O
	P = 18399584
	*I(p.Add(a, v(u(c))+12)) = P
	*I(p.Add(a, v(u(c))+8)) = P
	o = N
n:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if Q != 0 {
		o = Q
		goto n
	}
m:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	return 0
f:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ae)
	goto g
}
func Fn27240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, c, x, y, z, A, C, D, o, E, F, d, k, G, H i
	var K, L, N, O, P, g, q, Q, R, S, T, U, h, r, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, ai, f, aj, l i
	var ak, e, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, t j
	_, _ = ah, al
	n = 0
	w = m.G0
	c = w - 144
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = n
	*B(p.Add(a, v(u(c))+136)) = b(n)
	*I(p.Add(a, v(u(c))+132)) = l1
	x = Fn15245(m, l1, 268435456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+128)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	C = Fn27201(m, l1, z+80, A, 834090, c+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 1
	if C != 0 {
		e = o
		goto b
	}
	an = *J(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, v(u(c))+120)) = an
	ao = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+8)) = ao
	E = Fn27202(m, l1, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = o
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+36))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	aq = *J(p.Add(a, v(u(d))+16))
	ar = *J(p.Add(a, v(u(d))+8))
	as = *J(p.Add(a, u(d)))
	k = 0
	*B(p.Add(a, v(u(c))+72)) = b(k)
	*J(p.Add(a, v(u(c))+28)) = 4294967295
	*I(p.Add(a, v(u(c))+16)) = k
	*B(p.Add(a, v(u(c))+80)) = b(k)
	G = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+36)) = G
	at = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(c))+20)) = base.I64_rotl(at, j(32))
	*J(p.Add(a, v(u(c))+40)) = as
	*J(p.Add(a, v(u(c))+48)) = ar
	*J(p.Add(a, v(u(c))+56)) = aq
	*J(p.Add(a, v(u(c))+64)) = ap
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	*J(p.Add(a, v(u(c))+88)) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, v(u(c))+96)) = av
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, v(u(c))+104)) = H
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 1))))
	*B(p.Add(a, v(u(c))+108)) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(c))+112)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	*I(p.Add(a, v(u(c))+116)) = N
	O = i(*B(p.Add(a, v(u(d))+40)))
	if O != 1 {
		goto e
	}
	aw = *J(p.Add(a, v(u(d))+32))
	P = 1
	*B(p.Add(a, v(u(c))+80)) = b(P)
	*J(p.Add(a, v(u(c))+72)) = aw
e:
	g = *I(p.Add(a, v(u(c))+128))
	q = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, g, l1, c+16, q, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn27207(m, R, 834090, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = 1
	if T != 0 {
		e = h
		goto b
	}
	r = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1032, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1036, 4)))
	X = Fn26993(m, l1, r, V, W, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		e = h
		goto b
	}
	Z = Fn28316(m, l1, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		e = h
		goto b
	}
	ab = Fn28312(m, l1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = h
		goto b
	}
	ad = 1
	*B(p.Add(a, v(u(c))+136)) = b(ad)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 193, 1))))
	if ae&16 == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 308, 4)))
	if s == 0 {
		goto c
	}
	m.T0[s].(func(*base.Module, i))(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if u(aj+-3) < 2 {
		e = 0
		goto b
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = t
	l = 0
	*I(p.Add(a, v(u(f))+588)) = l
	*B(p.Add(a, v(u(f))+76)) = b(l)
	*I(p.Add(a, v(u(f))+72)) = 1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 4)))
	*I(p.Add(a, v(u(f))+624)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = t
	e = l
b:
	al = Fn27209(m, c+132)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	m.G0 = c + 144
	return e
a:
	ag = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn27209(m, c+132)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn27321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, T, c, e, s, U, t, w, x, V, W, y, z, n, o, X i
	var Y, Z, aa, A, ab, ac, ad, ae, af, C, D, E, ag, ah, ai, F i
	var aj, G, K, L, ak, N, al, am, an, ao, q, ap, aq, ar, as, at i
	var au, r, O, P, av, aw, ax, f, ay, Q, az, R, aA, g i
	var S, d, aB j
	l = 0
	T = m.G0
	c = T - 224
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l
	S = 0
	*J(p.Add(a, v(u(c))+80)) = S
	*J(p.Add(a, v(u(c))+16)) = S
	base.MemoryFill(m, c+28, i(0), i(49))
	base.MemoryFill(m, c+96, i(0), i(60))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = d
	s = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 2))) = h(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = d
	*I(p.Add(a, v(u(c))+156)) = c + 152
	*J(p.Add(a, v(u(c))+160)) = d
	*J(p.Add(a, v(u(c))+188)) = d
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(U)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	if t == s {
		x = l
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	*I(p.Add(a, v(u(c))+160)) = w
	x = w
e:
	*I(p.Add(a, v(u(c))+172)) = 9
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 324, 4)))
	*I(p.Add(a, v(u(c))+164)) = V
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17818896, 4)))
	if x != W {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto b
	}
	n = z
	o = y
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 168, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 254 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 164, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u(ad) < 1025 {
		goto d
	}
	*I(p.Add(a, u(c))) = 1024
	Fn52178(m, 1071, 0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = c + 224
	return g
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = *I(p.Add(a, v(u(e))+204))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 608, 4)))
	F = m.T0[ai].(func(*base.Module, i, i, i, i, i) i)(m, E, ag, l1, c+16, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if F != 135 {
		r = F
		goto g
	}
	G = 0
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 320, 4)))
	if L == G {
		N = G
		goto h
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	N = ak
h:
	al = *I(p.Add(a, k[20]))
	if N != al {
		O = 135
		goto i
	}
	am = 0
	an = *I(p.Add(a, v(u(e))+48))
	ao = *I(p.Add(a, k[21]))
	q = Fn14665(m, K, am, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = q
	aq = *I(p.Add(a, v(u(e))+204))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 608, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i, i) i)(m, q, aq, l1, c+16, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
g:
	if r == 0 {
		goto j
	}
	O = r
i:
	P = *I(p.Add(a, v(u(l1))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 48, 4)))
	m.T0[aw].(func(*base.Module, i, i, i))(m, P, O, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1676, 4))) = 0
	g = 1
	goto c
d:
	C = o + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D != 0 {
		n = D
		o = C
		goto f
	}
	goto b
a:
	return 0
j:
	f = 0
	ay = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 320, 4)))
	if Q == f {
		R = f
		goto k
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	R = az
k:
	aA = *I(p.Add(a, k[20]))
	if R == aA {
		g = f
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2024, 8)))
	*J(p.Add(a, v(u(l0))+2024)) = aB + 1
	g = f
	goto c
}
func Fn28113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, av, aw, j, N, ax, O, ay, az, aA, l, aB, n, o i
	var P, Q, R, S, T, V, aC, W, aD, aE, aF, aG, aH, aI, aJ, aK i
	var e, f, X, Y, q, r, aL, s, t, Z, aa, ab, w, aM, x, y i
	var ac, ad, ae, af, ag, ah, g, c, ai, aj, ak, al, z, A, aN, C i
	var D, am, an, ao, ap, aq, E, F, aO, aP, aQ, ar, as, G, H, aR i
	var aS, aT, aU, aV, J, aW, aX, aY, K, aZ, a0, a1, a2, L, at, a3 i
	var au, a4 i
	_, _, _, _, _, _ = ax, az, aE, aG, a1, a3
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = h + 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 0 {
		goto l
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if aw == av {
		goto m
	}
	j = 18362016
	N = 0
n:
	ax = Fn9546(m, j)
	a = m.M
	O = N + 1
	ay = *I(p.Add(a, k[22]))
	if u(O) < u(ay) {
		j = j + 56
		N = O
		goto n
	}
m:
	az = Fn9546(m, 17903192)
	a = m.M
l:
	aA = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if l != 0 {
		goto o
	}
	S = 0
p:
	T = S
	V = 0
q:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aC&15 != 0 {
		goto r
	}
	W = 0
	aD = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aD == W {
		goto s
	}
r:
	aE = Fn9547(m, b, 0)
	a = m.M
s:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	aG = Fn9550(m, b)
	a = m.M
	if aF != 0 {
		K = aA
		goto b
	}
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		K = 1
		goto b
	}
	e = T
	f = V
t:
	if f == 0 {
		goto u
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if X != 0 {
		G = e
		H = X
		goto c
	}
	Y = 0
	q = e + 1
	r = *I(p.Add(a, k[22]))
	if u(r) <= u(q) {
		ar = q
		as = Y
		goto v
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	s = aL + e<<2 + 4
	t = q
w:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Z == 0 {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aa == 0 {
		goto d
	}
	ar = t
	as = aa
v:
	G = ar
	H = as
c:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	aS = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, l1, aR+776)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		e = G
		f = H
		goto t
	}
	J = 1
e:
	aW = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	m.T0[aX].(func(*base.Module, i, i))(m, l1, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	K = J
b:
	aZ = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aZ + -1
	if h != 0 {
		goto f
	}
	a0 = 0
	a1 = Fn9550(m, 17903192)
	a = m.M
	a2 = *I(p.Add(a, k[22]))
	if a2 == a0 {
		goto f
	}
	L = 18362016
	at = 0
x:
	a3 = Fn9550(m, L)
	a = m.M
	au = at + 1
	a4 = *I(p.Add(a, k[22]))
	if u(au) < u(a4) {
		L = L + 56
		at = au
		goto x
	}
f:
	return K
o:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	n = aB
	o = 0
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if P == 0 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == 0 {
		goto g
	}
	T = o
	V = Q
	goto q
z:
	S = l
	goto p
g:
	R = o + 1
	if l != R {
		n = n + 4
		o = R
		goto y
	}
	goto z
a:
	return 0
u:
	w = *I(p.Add(a, k[22]))
	if w != 0 {
		goto A
	}
	af = 0
B:
	ag = af
	ah = 0
C:
	g = ag
	c = ah
D:
	ai = 0
	aj = base.B2i32(c != ai)
	if c == ai {
		J = aj
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if ak != 0 {
		E = g
		F = ak
		goto h
	}
	al = 0
	z = g + 1
	A = *I(p.Add(a, k[22]))
	if u(A) <= u(z) {
		ap = z
		aq = al
		goto E
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	C = aN + g<<2 + 4
	D = z
F:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if am == 0 {
		goto i
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if an == 0 {
		goto i
	}
	ap = D
	aq = an
E:
	E = ap
	F = aq
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	aP = Fn15019(m, aO+776, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		g = E
		c = F
		goto D
	}
	J = aj
	goto e
G:
	G = r
	H = Y
	goto c
d:
	ab = t + 1
	if r != ab {
		s = s + 4
		t = ab
		goto w
	}
	goto G
A:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	x = aM
	y = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ac == 0 {
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		goto j
	}
	ag = y
	ah = ad
	goto C
I:
	af = w
	goto B
j:
	ae = y + 1
	if w != ae {
		x = x + 4
		y = ae
		goto H
	}
	goto I
k:
	E = A
	F = al
	goto h
i:
	ao = D + 1
	if A != ao {
		C = C + 4
		D = ao
		goto F
	}
	goto k
	goto k
}
func Fn28137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, z, l, Q, R, S, A, T, n, o, C, D, E, q, U, V i
	var W, e, f, c, g, r, X, Y, w, s, x, F, G, Z, d, aa i
	var H, ab, K, L, ac, ad, ae, y, t, af, ag, N, ah, ai, aj, ak i
	var O, al, am, an, ao, ap, aq, h i
	var ar, as, at, au j
	P = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if z == 0 {
		goto i
	}
	l = z
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 172, 4)))
	if Q == 0 {
		goto k
	}
	R = Fn28137(m, l, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
k:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto j
	}
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 542, 1))))
	if T != 0 {
		goto c
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if C == 3 {
		e = n
		f = n
		c = n
		g = n
		goto f
	}
	D = *I(p.Add(a, v(u(l1))+12))
	E = *I(p.Add(a, v(u(o))+8))
	if D != E {
		goto l
	}
	q = 0
	e = q
	f = q
	c = q
	g = q
f:
	r = l0 + 224
	X = Fn28136(m, l1, l0, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if X != 0 {
		goto g
	}
	w = l0 + 184
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if s == 0 {
		goto m
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 224, 4)))
	if x == 0 {
		w = s
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if F == 0 {
		K = x
		goto n
	}
	G = Fn9798(m, 200)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if G == 0 {
		goto o
	}
	d = Fn10092(m, G, F, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = H
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+184)) = H
	*I(p.Add(a, v(u(d))+192)) = d + 188
	ab = 1
	*B(p.Add(a, v(u(d))+176)) = b(ab)
	K = d
n:
	*I(p.Add(a, u(r))) = K
	w = s
	goto h
e:
	return 1
a:
	return 0
b:
	return h
d:
	ap = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = P
	if c == 0 {
		goto p
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = au
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aq
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+20)) = e
	*I(p.Add(a, v(u(l1))+12)) = f
p:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
c:
	y = 0
	t = *I(p.Add(a, v(u(l0))+224))
	if t == y {
		h = y
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 103, 1))))
	if af != 0 {
		h = y
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	*I(p.Add(a, v(u(l1))+v(k[23]))) = 227259
	N = l0 + 224
	ah = *I(p.Add(a, u(t)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 44, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, t, l1, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 544, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, O, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		h = 1
		goto b
	}
	*I(p.Add(a, v(u(l1))+v(k[23]))) = ag
	return 0
l:
	*I(p.Add(a, v(u(l1))+12)) = E
	U = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, v(u(l1))+8)) = V
	W = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = C
	e = W
	f = D
	c = o
	g = U
	goto f
m:
	ad = 1
	*B(p.Add(a, v(u(l0))+542)) = b(ad)
	if c == 0 {
		goto c
	}
	as = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = as
	ae = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ae
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+20)) = e
	*I(p.Add(a, v(u(l1))+12)) = f
	goto c
g:
	L = 1
	if c == 0 {
		h = L
		goto b
	}
	ar = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ar
	ac = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ac
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+20)) = e
	*I(p.Add(a, v(u(l1))+12)) = f
	h = L
	goto b
o:
	*I(p.Add(a, u(r))) = 0
	goto g
	goto a
}
func Fn28316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, f, g, V, W, X, H, Y, Z, aa, ab, n, ac, ad, ae, af i
	var o, K, ag, ah, ai, aj, ak, c, al, am, q, L, an, r, N, d i
	var O, s, ao, ap, aq, P, e, ar, t, w, as, at, x, Q, h, R i
	var y, S, z, au, A, C, av, D, E, T, aw, ax, ay, az, aA, aB i
	var aC, l, F, G i
	var aD j
	_, _, _ = aw, az, aB
	U = m.G0
	f = U - 16
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	W = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+36)) = V | W
	X = *I(p.Add(a, v(u(g))+16))
	if X == 0 {
		goto h
	}
	H = Fn14682(m, l0, 0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 1))))
	if Z&1 != 0 {
		o = H
		goto d
	}
	Fn28309(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = H
d:
	if o != 0 {
		l = 1
		goto b
	}
i:
	K = 0
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 1))))
	if ag&1 != 0 {
		l = K
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6608, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, l0+6608, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		l = K
		goto b
	}
	c = Fn9626(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	L = Fn64572(m, am, 65536, q, q)
	a = m.M
	if L == q {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 2
j:
	an = *I(p.Add(a, u(c)))
	r = 0
	N = Fn64572(m, an, 2, r, r)
	a = m.M
	if N == r {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 10233
k:
	d = 0
l:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
	}
	d = d + -1
	goto l
b:
	F = *I(p.Add(a, v(u(l0))+v(k[25])))
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4))) = G
	*I(p.Add(a, v(u(F))+12)) = G
	*B(p.Add(a, v(u(F))+8)) = b(G)
	m.G0 = f + 16
	return l
h:
	ab = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if n == ab {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, n, l0, 0)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		o = ae
		goto d
	}
a:
	return 0
e:
	s = 0
	if d != -14 {
		e = s
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	if ao != 112 {
		e = s
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[27]))), 0, 1))))
	if ap != 108 {
		e = s
		goto c
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[28]))), 0, 1))))
	if aq == 95 {
		goto m
	}
	P = 0
n:
	e = P
c:
	if e == 0 {
		goto f
	}
	ar = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, ar, 512, t, t)
	a = m.M
	if w == t {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	as = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = as
f:
	at = *I(p.Add(a, u(c)))
	x = 0
	Q = Fn64572(m, at, 128, x, x)
	a = m.M
	if Q == x {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 541
o:
	h = 31
p:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[29]))), 0, 1))))
	if R == 47 {
		goto g
	}
	if R == 92 {
		goto g
	}
	y = -1
	S = h + y
	if S != y {
		h = S
		goto p
	}
	z = y
q:
	au = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, au, 64, A, A)
	a = m.M
	if C == A {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 30 - z
	*I(p.Add(a, u(C))) = z + 510761
r:
	av = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, av, 256, D, D)
	a = m.M
	if E == D {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 17
	*I(p.Add(a, u(E))) = 83885
s:
	T = 0
	aw = Fn9627(m, c, 10233, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto t
	}
	aB = Fn9629(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = T
	goto b
m:
	P = 305676
	goto n
t:
	ay = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	az = Fn9629(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
g:
	z = h
	goto q
}
func Fn31010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, b, K, L, N, O, aP, aQ, aR, aS, k, P, Q, R, S, l i
	var aT, T, U, c, aU, n, aV, aW, d, V, W, X, aX, Y, Z, aa i
	var ab, aY, ac, ad, ae, af, ag, ah, aZ, a0, a1, o, a2, ai, q, a3 i
	var a4, r, aj, ak, al, am, an, a5, a6, a7, s, t, ao, w, x, y i
	var ap, aq, ar, as, at, au, a8, z, A, e, a9, B, ba, bb, f, av i
	var aw, ax, bc, ay, az, aA, aB, bd, aC, aD, aE, aF, aG, aH, be, bf i
	var bg, C, aI, D, E, bh, aJ, aK, F, g, aL, aM, bi, bj, bk, G i
	var bl, h i
	var bm, bn, bo, bp, bq, br, aN, bs, H, bt, bu j
	_, _ = aT, a8
	aO = m.G0
	b = aO - 192
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if K != L {
		goto i
	}
	k = 0
j:
	if l2 < 2 {
		goto a
	}
	P = i(u(l2+-2) >> 1)
	if P < k {
		goto a
	}
	Q = b + 184
	R = 1
	S = k << (uint(R) % 32)
	l = S | R
	bm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = bm
	aT = Fn31002(m, Q, l)
	a = m.M
	T = S + 2
	if l2 <= T {
		r = l
		goto b
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, v(u(b))+16)) = bn
	U = *I(p.Add(a, v(u(b))+188))
	c = b + 16
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aW = base.I32_div_s(aU-aV, i(168))
	d = aW + 1
	if d < 1 {
		goto k
	}
	V = 24
	W = base.I32_div_u_s(d, V)
	X = n + W<<2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ac = aX + (d-W*V)*168
	ad = X
l:
	*I(p.Add(a, v(u(c))+4)) = ac
	*I(p.Add(a, u(c))) = ad
	ae = *I(p.Add(a, v(u(b))+20))
	af = 44
	ag = U + af
	ah = ae + af
	aZ = Fn29683(m, ag, ah)
	a = m.M
	if aZ == 0 {
		goto m
	}
	o = 1
c:
	if o == 0 {
		r = l
		goto b
	}
	a2 = *I(p.Add(a, v(u(b))+188))
	ai = a2 + 168
	*I(p.Add(a, v(u(b))+188)) = ai
	q = *I(p.Add(a, v(u(b))+184))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ai-a3 != 4032 {
		goto n
	}
	*I(p.Add(a, v(u(b))+184)) = q + 4
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(b))+188)) = a4
n:
	r = T
b:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	ak = *I(p.Add(a, v(u(l3))+4))
	al = 44
	am = aj + al
	an = ak + al
	a5 = Fn29683(m, am, an)
	a = m.M
	if a5 == 0 {
		goto o
	}
	s = 1
d:
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l3))+4))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = bo
	*I(p.Add(a, v(u(b))+16)) = 10841320
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(b))+24)) = bp
	ao = b + 40
	base.MemoryCopy(m, ao, t+24, i(144))
	w = r
p:
	x = *I(p.Add(a, v(u(l3))+4))
	y = *I(p.Add(a, v(u(b))+188))
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = bq
	ap = 16
	br = *J(p.Add(a, base.MemoryEA(m, v(u(y+ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+ap)), 0, 8))) = br
	aq = 24
	base.MemoryCopy(m, x+aq, y+aq, i(144))
	aN = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(l3))) = aN
	if P < w {
		goto q
	}
	ar = b + 8
	as = 1
	at = w << (uint(as) % 32)
	au = at | as
	bs = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bs
	a8 = Fn31002(m, ar, au)
	a = m.M
	H = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+184)) = H
	z = base.I32_wrap_i64(j(v(H) >> 32))
	A = at + 2
	if l2 <= A {
		aK = z
		goto e
	}
	*J(p.Add(a, v(u(b))+8)) = H
	e = b + 8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	B = *I(p.Add(a, u(e)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bb = base.I32_div_s(a9-ba, i(168))
	f = bb + 1
	if f < 1 {
		goto r
	}
	av = 24
	aw = base.I32_div_u_s(f, av)
	ax = B + aw<<2
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	aC = bc + (f-aw*av)*168
	aD = ax
s:
	*I(p.Add(a, v(u(e))+4)) = aC
	*I(p.Add(a, u(e))) = aD
	aE = *I(p.Add(a, v(u(b))+12))
	aF = 44
	aG = z + aF
	aH = aE + aF
	be = Fn29683(m, aG, aH)
	a = m.M
	if be == 0 {
		goto t
	}
	C = 1
f:
	aI = *I(p.Add(a, v(u(b))+188))
	if C == 0 {
		aK = aI
		goto e
	}
	D = aI + 168
	*I(p.Add(a, v(u(b))+188)) = D
	E = *I(p.Add(a, v(u(b))+184))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D-bh != 4032 {
		F = A
		g = D
		goto g
	}
	*I(p.Add(a, v(u(b))+184)) = E + 4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(b))+188)) = aJ
	F = A
	g = aJ
g:
	aL = g + 44
	aM = b + 60
	bi = Fn29683(m, aL, aM)
	a = m.M
	if bi == 0 {
		goto u
	}
	G = 1
h:
	if G == 0 {
		w = F
		goto p
	}
	bl = *I(p.Add(a, v(u(l3))+4))
	h = bl
v:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = bu
	base.MemoryCopy(m, h+24, ao, i(144))
a:
	m.G0 = b + 192
	return
i:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aQ = base.I32_div_s(K-aP, i(168))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aS = base.I32_div_s(L-aR, i(-168))
	k = i(u(N-O)>>2)*24 + aQ + aS
	goto j
k:
	Y = 23 - d
	Z = 24
	aa = base.I32_div_u_s(Y, Z)
	ab = n - aa<<2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = (aa*Z-Y)*168 + aY + 3864
	ad = ab
	goto l
m:
	a0 = Fn29684(m, ag, ah)
	a = m.M
	if a0 == 0 {
		o = 0
		goto c
	}
	a1 = Fn31003(m, U, ae)
	a = m.M
	o = a1
	goto c
o:
	a6 = Fn29684(m, am, an)
	a = m.M
	if a6 == 0 {
		s = 0
		goto d
	}
	a7 = Fn31003(m, aj, ak)
	a = m.M
	s = a7
	goto d
q:
	h = base.I32_wrap_i64(j(v(aN) >> 32))
	goto v
e:
	F = au
	g = aK
	goto g
r:
	ay = 23 - f
	az = 24
	aA = base.I32_div_u_s(ay, az)
	aB = B - aA<<2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = (aA*az-ay)*168 + bd + 3864
	aD = aB
	goto s
t:
	bf = Fn29684(m, aG, aH)
	a = m.M
	if bf == 0 {
		C = 0
		goto f
	}
	bg = Fn31003(m, z, aE)
	a = m.M
	C = bg
	goto f
u:
	bj = Fn29684(m, aL, aM)
	a = m.M
	if bj == 0 {
		G = 0
		goto h
	}
	bk = Fn31003(m, g, b+16)
	a = m.M
	G = bk
	goto h
}
func Fn33042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, b, K, L, N, O, aP, aQ, aR, aS, k, P, Q, R, S, l i
	var aT, T, U, c, aU, n, aV, aW, d, V, W, X, aX, Y, Z, aa i
	var ab, aY, ac, ad, ae, af, ag, ah, aZ, a0, a1, o, a2, ai, q, a3 i
	var a4, r, aj, ak, al, am, an, a5, a6, a7, s, t, ao, w, x, y i
	var ap, aq, ar, as, at, au, a8, z, A, e, a9, B, ba, bb, f, av i
	var aw, ax, bc, ay, az, aA, aB, bd, aC, aD, aE, aF, aG, aH, be, bf i
	var bg, C, aI, D, E, bh, aJ, aK, F, g, aL, aM, bi, bj, bk, G i
	var bl, h i
	var bm, bn, bo, bp, bq, br, aN, bs, H, bt, bu j
	_, _ = aT, a8
	aO = m.G0
	b = aO - 192
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if K != L {
		goto i
	}
	k = 0
j:
	if l2 < 2 {
		goto a
	}
	P = i(u(l2+-2) >> 1)
	if P < k {
		goto a
	}
	Q = b + 184
	R = 1
	S = k << (uint(R) % 32)
	l = S | R
	bm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = bm
	aT = Fn33034(m, Q, l)
	a = m.M
	T = S + 2
	if l2 <= T {
		r = l
		goto b
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, v(u(b))+16)) = bn
	U = *I(p.Add(a, v(u(b))+188))
	c = b + 16
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aW = base.I32_div_s(aU-aV, i(168))
	d = aW + 1
	if d < 1 {
		goto k
	}
	V = 24
	W = base.I32_div_u_s(d, V)
	X = n + W<<2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ac = aX + (d-W*V)*168
	ad = X
l:
	*I(p.Add(a, v(u(c))+4)) = ac
	*I(p.Add(a, u(c))) = ad
	ae = *I(p.Add(a, v(u(b))+20))
	af = 44
	ag = U + af
	ah = ae + af
	aZ = Fn29683(m, ag, ah)
	a = m.M
	if aZ == 0 {
		goto m
	}
	o = 1
c:
	if o == 0 {
		r = l
		goto b
	}
	a2 = *I(p.Add(a, v(u(b))+188))
	ai = a2 + 168
	*I(p.Add(a, v(u(b))+188)) = ai
	q = *I(p.Add(a, v(u(b))+184))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ai-a3 != 4032 {
		goto n
	}
	*I(p.Add(a, v(u(b))+184)) = q + 4
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(b))+188)) = a4
n:
	r = T
b:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	ak = *I(p.Add(a, v(u(l3))+4))
	al = 44
	am = aj + al
	an = ak + al
	a5 = Fn29683(m, am, an)
	a = m.M
	if a5 == 0 {
		goto o
	}
	s = 1
d:
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l3))+4))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = bo
	*I(p.Add(a, v(u(b))+16)) = 10841392
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(b))+24)) = bp
	ao = b + 40
	base.MemoryCopy(m, ao, t+24, i(144))
	w = r
p:
	x = *I(p.Add(a, v(u(l3))+4))
	y = *I(p.Add(a, v(u(b))+188))
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = bq
	ap = 16
	br = *J(p.Add(a, base.MemoryEA(m, v(u(y+ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+ap)), 0, 8))) = br
	aq = 24
	base.MemoryCopy(m, x+aq, y+aq, i(144))
	aN = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(l3))) = aN
	if P < w {
		goto q
	}
	ar = b + 8
	as = 1
	at = w << (uint(as) % 32)
	au = at | as
	bs = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bs
	a8 = Fn33034(m, ar, au)
	a = m.M
	H = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+184)) = H
	z = base.I32_wrap_i64(j(v(H) >> 32))
	A = at + 2
	if l2 <= A {
		aK = z
		goto e
	}
	*J(p.Add(a, v(u(b))+8)) = H
	e = b + 8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	B = *I(p.Add(a, u(e)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bb = base.I32_div_s(a9-ba, i(168))
	f = bb + 1
	if f < 1 {
		goto r
	}
	av = 24
	aw = base.I32_div_u_s(f, av)
	ax = B + aw<<2
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	aC = bc + (f-aw*av)*168
	aD = ax
s:
	*I(p.Add(a, v(u(e))+4)) = aC
	*I(p.Add(a, u(e))) = aD
	aE = *I(p.Add(a, v(u(b))+12))
	aF = 44
	aG = z + aF
	aH = aE + aF
	be = Fn29683(m, aG, aH)
	a = m.M
	if be == 0 {
		goto t
	}
	C = 1
f:
	aI = *I(p.Add(a, v(u(b))+188))
	if C == 0 {
		aK = aI
		goto e
	}
	D = aI + 168
	*I(p.Add(a, v(u(b))+188)) = D
	E = *I(p.Add(a, v(u(b))+184))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D-bh != 4032 {
		F = A
		g = D
		goto g
	}
	*I(p.Add(a, v(u(b))+184)) = E + 4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(b))+188)) = aJ
	F = A
	g = aJ
g:
	aL = g + 44
	aM = b + 60
	bi = Fn29683(m, aL, aM)
	a = m.M
	if bi == 0 {
		goto u
	}
	G = 1
h:
	if G == 0 {
		w = F
		goto p
	}
	bl = *I(p.Add(a, v(u(l3))+4))
	h = bl
v:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = bu
	base.MemoryCopy(m, h+24, ao, i(144))
a:
	m.G0 = b + 192
	return
i:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aQ = base.I32_div_s(K-aP, i(168))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aS = base.I32_div_s(L-aR, i(-168))
	k = i(u(N-O)>>2)*24 + aQ + aS
	goto j
k:
	Y = 23 - d
	Z = 24
	aa = base.I32_div_u_s(Y, Z)
	ab = n - aa<<2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = (aa*Z-Y)*168 + aY + 3864
	ad = ab
	goto l
m:
	a0 = Fn29684(m, ag, ah)
	a = m.M
	if a0 == 0 {
		o = 0
		goto c
	}
	a1 = Fn33035(m, U, ae)
	a = m.M
	o = a1
	goto c
o:
	a6 = Fn29684(m, am, an)
	a = m.M
	if a6 == 0 {
		s = 0
		goto d
	}
	a7 = Fn33035(m, aj, ak)
	a = m.M
	s = a7
	goto d
q:
	h = base.I32_wrap_i64(j(v(aN) >> 32))
	goto v
e:
	F = au
	g = aK
	goto g
r:
	ay = 23 - f
	az = 24
	aA = base.I32_div_u_s(ay, az)
	aB = B - aA<<2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = (aA*az-ay)*168 + bd + 3864
	aD = aB
	goto s
t:
	bf = Fn29684(m, aG, aH)
	a = m.M
	if bf == 0 {
		C = 0
		goto f
	}
	bg = Fn33035(m, z, aE)
	a = m.M
	C = bg
	goto f
u:
	bj = Fn29684(m, aL, aM)
	a = m.M
	if bj == 0 {
		G = 0
		goto h
	}
	bk = Fn33035(m, g, b+16)
	a = m.M
	G = bk
	goto h
}
func Fn36773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, aA, c, aB, T, aC, aD, n, aE, aF, aG, aH, aI, aJ, aK, L i
	var aL, aM, U, aN, V, W, aO, aP, aQ, X, Y, aR, aS, Z, aT, aa i
	var aU, aV, aW, aX, ab, aY, N, aZ, a0, a1, a2, a3, a4, a5, a6, ac i
	var a7, ad, a8, ae, a9, ba, O, x, af, ag, bb, bc, f, ah, ai, y i
	var P, z, aj, ak, bd, be, bf, bg, bh, bi, bj, al, bk, am, bl, o i
	var bm, an, bn, bo, Q, bp, bq, br, ao, ap, bs, bt, aq, bu, bv, bw i
	var bx, by, ar, as, bz, bA, e, q, bB, at, bC i
	var au, bD j
	var av, aw, ax, ay, A, g, h, r, s, az, t, w, k, l, C, E d
	var F, G, H, K, bE, bF, bG, bH d
	R = 0
	aA = m.G0
	c = aA - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(R)
	*I(p.Add(a, v(u(c))+72)) = R
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 148, 4)))
	n = m.T0[aD].(func(*base.Module, i, i) i)(m, T, c+60)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+56)) = 0
	aF = *I(p.Add(a, v(u(l0))+116))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 664, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = l0 + 106
	aL = Fn36646(m, aG, c+56, L, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto f
	}
	U = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	if U != 0 {
		V = 0
		goto g
	}
	aN = Fn9923(m, l0)
	a = m.M
	V = aN
g:
	e = V
b:
	q = c + 60
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bB != 1 {
		goto h
	}
	at = 0
	*I(p.Add(a, v(u(q))+12)) = at
	*B(p.Add(a, v(u(q))+16)) = b(at)
	bC = *I(p.Add(a, u(q)))
	Fn9058(m, bC)
	a = m.M
	*J(p.Add(a, u(q))) = 0
h:
	m.G0 = c + 80
	return e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	Q = 1
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp+bq)), 0, 4))) = Y
	br = *I(p.Add(a, v(u(l1))+4))
	ao = 4
	ap = br + ao
	*I(p.Add(a, v(u(l1))+4)) = ap
	bs = *I(p.Add(a, u(l1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bs+ap)), 0, 1))) = b(Q)
	bt = *I(p.Add(a, v(u(l1))+4))
	aq = bt + Q
	*I(p.Add(a, v(u(l1))+4)) = aq
	bu = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bu+aq)), 0, 4))) = Q
	bv = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bv + ao
	bw = *I(p.Add(a, u(l1)))
	bx = *I(p.Add(a, v(u(l1))+4))
	bG = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(bw+bx)), 0, 8))) = bG
	by = *I(p.Add(a, v(u(l1))+4))
	ar = 8
	as = by + ar
	*I(p.Add(a, v(u(l1))+4)) = as
	bz = *I(p.Add(a, u(l1)))
	bH = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(bz+as)), 0, 8))) = bH
	bA = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bA + ar
	e = l1
	goto b
j:
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(bo)
	e = 0
	goto b
a:
	bl = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 60
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bm != 1 {
		goto k
	}
	an = 0
	*I(p.Add(a, v(u(o))+12)) = an
	*B(p.Add(a, v(u(o))+16)) = b(an)
	bn = *I(p.Add(a, u(o)))
	Fn9058(m, bn)
	a = m.M
	*J(p.Add(a, u(o))) = 0
k:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	return 0
f:
	W = *I(p.Add(a, v(u(l0))+116))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 106, 1))))
	if aP != 0 {
		goto j
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(X)
	if X != 0 {
		e = 0
		goto b
	}
	Y = *I(p.Add(a, v(u(c))+56))
	aR = Fn36655(m, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto l
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	if Z != 0 {
		aa = 0
		goto m
	}
	aT = Fn9923(m, l0)
	a = m.M
	aa = aT
m:
	e = aa
	goto b
l:
	aU = Fn28751(m, l1, 25, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto n
	}
	aW = *I(p.Add(a, v(u(l0))+44))
	aX = i(*B(p.Add(a, v(u(l0))+40)))
	if aX != 1 {
		goto o
	}
	ab = 0
	*I(p.Add(a, v(u(l0))+36)) = ab
	*B(p.Add(a, v(u(l0))+40)) = b(ab)
	aY = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aY)
	a = m.M
o:
	N = 0
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	*I(p.Add(a, v(u(l0))+36)) = N
	*I(p.Add(a, v(u(l0))+28)) = N
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aW
	e = l0 + 24
	goto b
n:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aZ != 0 {
		goto p
	}
	a0 = Fn11009(m, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 664, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = a4
	*I(p.Add(a, v(u(c))+4)) = a0
	*I(p.Add(a, u(c))) = 333499
	Fn52178(m, 1411, 0, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		ad = 0
		goto q
	}
	a7 = Fn9923(m, l0)
	a = m.M
	ad = a7
q:
	e = ad
	goto b
p:
	au = 0
	*J(p.Add(a, v(u(c))+48)) = au
	*J(p.Add(a, v(u(c))+40)) = au
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	a8 = 40
	ae = 0
	A = d(0.5)
	a9 = *I(p.Add(a, base.MemoryEA(m, 40, 15078284, 4)))
	ba = *I(p.Add(a, v(u(n))+4))
	g = base.F64_mul(base.F64_sub(av, aw), A)
	h = base.F64_mul(base.F64_sub(ax, ay), A)
	r = base.F64_mul(base.F64_add(ax, ay), A)
	s = base.F64_mul(base.F64_add(av, aw), A)
	O = ae
	x = ae
r:
	az = d(0)
	af = base.F64_gt(g, az) & base.F64_gt(h, az) & base.B2i32(u(x) < u(ba))
	if af != 1 {
		goto s
	}
	ag = -48
	bb = *I(p.Add(a, u(n)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb+x)), 0, 1))))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(a9+bc)), 0, 1))))
	if u((f+ag)&255) < 10 {
		y = ag
		goto c
	}
	if 24 < u((f+-98)&255) {
		goto d
	}
	ah = f&255 + -105
	if 6 < u(ah) {
		goto t
	}
	if i(1)<<(uint(ah)%32)&73 != 0 {
		goto d
	}
t:
	if u(f) <= 111 {
		goto u
	}
	y = -91
c:
	t = g
	w = h
	k = r
	l = s
	P = O
	z = 4
v:
	if z == -1 {
		goto w
	}
	aj = 1
	ak = aj << (uint(z) % 32) & (y + f)
	if P&aj != 0 {
		goto x
	}
	C = base.F64_mul(w, d(0.5))
	if ak == 0 {
		goto y
	}
	F = t
	G = C
	H = base.F64_add(C, k)
	K = l
e:
	t = F
	w = G
	k = H
	l = K
	P = P + 1
	z = z + -1
	goto v
z:
	if af == 0 {
		goto i
	}
	bd = Fn11009(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 664, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = bh
	*I(p.Add(a, v(u(c))+20)) = bd
	*I(p.Add(a, v(u(c))+16)) = 333499
	Fn52178(m, 1411, 0, c+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(al)
	if al != 0 {
		am = 0
		goto A
	}
	bk = Fn9923(m, l0)
	a = m.M
	am = bk
A:
	e = am
	goto b
d:
	goto z
s:
	bE = Fn36699(m, s, base.F64_add(g, g), base.F64_sub(s, g), base.F64_add(s, g))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bE
	bF = Fn36699(m, r, base.F64_add(h, h), base.F64_sub(r, h), base.F64_add(h, r))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+a8)), 0, 8))) = bF
	goto d
u:
	if !(u(f) <= 108) {
		y = -90
		goto c
	}
	if 105 < u(f) {
		goto B
	}
	ai = -88
C:
	y = ai
	goto c
B:
	ai = -89
	goto C
w:
	g = t
	h = w
	r = k
	s = l
	O = O + 5
	x = x + 1
	goto r
x:
	E = base.F64_mul(t, d(0.5))
	if ak == 0 {
		goto D
	}
	F = E
	G = w
	H = k
	K = base.F64_add(l, E)
	goto e
y:
	F = t
	G = C
	H = base.F64_sub(k, C)
	K = l
	goto e
D:
	F = E
	G = w
	H = k
	K = base.F64_sub(l, E)
	goto e
}
func Fn37089(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, av, c, aw, ax, R, g, ay, az, aA, aB, aC, S, l, T, aD i
	var h, aE, U, aF, aG, V, y, z, W, X, aH, A, Y, aI, C, Z i
	var aa, aJ, aK, aL, ab, ac, aM, ad, ae, aN, k, n, af, aO, o, ag i
	var aP, aQ, aR, aS, ah, aT, D, E, aU, ai, aV, aW, d, aX, aY, F i
	var q, aj, aZ, a0, ak, a1, al, r, a2, a3, G, a4, am, a5, H, K i
	var a6, an, e, a7, a8, L, s, ao, a9, ba, ap, bb, aq, t, bc, bd i
	var N, be, bf, bg, bh, f, bi, bj, O, w, ar, bk, bl, as, bm, at i
	var x, bn, bo, P, bp, bq, br i
	var bs, Q, bt j
	_, _, _, _ = bf, bg, bq, br
	au = 0
	av = m.G0
	c = av - 64
	m.G0 = c
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ax = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(au)
	R = aw + ax
	g = Fn13838(m, c+8, R, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = -1
	az = Fn37278(m, g+12, R, c+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto h
	}
	T = l0 + 12
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = aD
i:
	if h == T {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+i(u(U)>>3)&536870908)), 0, 4)))
	if i(u(aF)>>(uint(U)%32))&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = h
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = Q
	*J(p.Add(a, v(u(c))+32)) = Q
	Fn37434(m, c+32, c+60)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
j:
	V = *I(p.Add(a, v(u(c))+52))
	if V == 0 {
		goto k
	}
	y = *I(p.Add(a, v(u(c))+36))
	z = *I(p.Add(a, v(u(c))+40))
	W = -1
	X = V + W
	*I(p.Add(a, v(u(c))+52)) = X
	aH = *I(p.Add(a, v(u(c))+48))
	A = aH + X
	Y = 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(A)>>(uint(Y)%32))&16777212)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aI+A&1023<<2)), 0, 4)))
	if z == y {
		goto l
	}
	Z = (z-y)<<(uint(Y)%32) + W
m:
	if u(Z-A) < 2048 {
		goto n
	}
	aa = -4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z+aa)), 0, 4)))
	Fn9018(m, aJ, 4096)
	a = m.M
	aK = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+40)) = aK + aa
n:
	aL = *I(p.Add(a, u(g)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	ac = aL + i(u(ab)>>3)&536870908
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = i(j(aM) | j(i(1)<<(uint(ab)%32)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ae = *I(p.Add(a, v(u(C))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae*12)), 0, 4)))
	k = aN
	n = ae
	af = ad
o:
	if k == af+n*12+4 {
		goto j
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ag+n<<2)), 0, 4)))
	if o == aP {
		goto p
	}
	aQ = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+i(u(o)>>3)&536870908)), 0, 4)))
	if i(u(aR)>>(uint(o)%32))&1 != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+o<<2)), 0, 4))) = n
	Fn37434(m, c+32, k+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
p:
	ah = *I(p.Add(a, v(u(k))+4))
	if ah == 0 {
		goto r
	}
	aT = Fn31424(m, ah)
	a = m.M
	ai = aT
s:
	aV = *I(p.Add(a, v(u(l0))+20))
	aW = *I(p.Add(a, v(u(C))+16))
	k = ai
	n = aW
	af = aV
	goto o
a:
	return 0
h:
	aB = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = m.G0
	S = 16
	l = aC - S
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = g
	Fn29780(m, l+12)
	a = m.M
	m.G0 = l + S
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
d:
	bh = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 0
	bi = *I(p.Add(a, v(u(f))+8))
	bj = *I(p.Add(a, v(u(f))+4))
	O = bi
	w = bj
t:
	ar = (O - w) >> 2
	if u(ar) < 3 {
		goto u
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9018(m, bk, 4096)
	a = m.M
	bl = *I(p.Add(a, v(u(f))+4))
	as = bl + 4
	*I(p.Add(a, v(u(f))+4)) = as
	bm = *I(p.Add(a, v(u(f))+8))
	O = bm
	w = as
	goto t
b:
	bf = Fn37286(m, g+12)
	a = m.M
	bg = Fn29311(m, g)
	a = m.M
	m.G0 = c + 64
	return base.B2i32(h != T)
q:
	e = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 0
	a7 = *I(p.Add(a, v(u(e))+8))
	a8 = *I(p.Add(a, v(u(e))+4))
	L = a7
	s = a8
v:
	ao = (L - s) >> 2
	if u(ao) < 3 {
		goto w
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9018(m, a9, 4096)
	a = m.M
	ba = *I(p.Add(a, v(u(e))+4))
	ap = ba + 4
	*I(p.Add(a, v(u(e))+4)) = ap
	bb = *I(p.Add(a, v(u(e))+8))
	L = bb
	s = ap
	goto v
c:
	am = *I(p.Add(a, v(u(h))+4))
	if am == 0 {
		goto x
	}
	a5 = Fn31424(m, am)
	a = m.M
	an = a5
y:
	h = an
	goto i
k:
	d = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	aX = *I(p.Add(a, v(u(d))+8))
	aY = *I(p.Add(a, v(u(d))+4))
	F = aX
	q = aY
z:
	aj = (F - q) >> 2
	if u(aj) < 3 {
		goto A
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, aZ, 4096)
	a = m.M
	a0 = *I(p.Add(a, v(u(d))+4))
	ak = a0 + 4
	*I(p.Add(a, v(u(d))+4)) = ak
	a1 = *I(p.Add(a, v(u(d))+8))
	F = a1
	q = ak
	goto z
l:
	Z = 0
	goto m
r:
	D = k
B:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != aU {
		D = E
		goto B
	}
	ai = E
	goto s
A:
	switch aj + -1 {
	case 0:
		al = 512
		goto e
	case 1:
		goto C
	default:
	}
D:
	r = q
E:
	if r == F {
		goto F
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9018(m, a2, 4096)
	a = m.M
	r = r + 4
	goto E
e:
	*I(p.Add(a, v(u(d))+16)) = al
	goto D
C:
	al = 1024
	goto e
F:
	a3 = *I(p.Add(a, v(u(d))+4))
	Fn37448(m, d, a3)
	a = m.M
	G = *I(p.Add(a, u(d)))
	if G == 0 {
		goto G
	}
	a4 = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, G, a4-G)
	a = m.M
G:
	goto c
x:
	H = h
H:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != a6 {
		H = K
		goto H
	}
	an = K
	goto y
w:
	switch ao + -1 {
	case 0:
		aq = 512
		goto f
	case 1:
		goto I
	default:
	}
J:
	t = s
K:
	if t == L {
		goto L
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9018(m, bc, 4096)
	a = m.M
	t = t + 4
	goto K
f:
	*I(p.Add(a, v(u(e))+16)) = aq
	goto J
I:
	aq = 1024
	goto f
L:
	bd = *I(p.Add(a, v(u(e))+4))
	Fn37448(m, e, bd)
	a = m.M
	N = *I(p.Add(a, u(e)))
	if N == 0 {
		goto M
	}
	be = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, N, be-N)
	a = m.M
M:
	goto b
N:
	bq = Fn37286(m, g+12)
	a = m.M
	br = Fn29311(m, g)
	a = m.M
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
u:
	switch ar + -1 {
	case 0:
		at = 512
		goto g
	case 1:
		goto O
	default:
	}
P:
	x = w
Q:
	if x == O {
		goto R
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9018(m, bn, 4096)
	a = m.M
	x = x + 4
	goto Q
g:
	*I(p.Add(a, v(u(f))+16)) = at
	goto P
O:
	at = 1024
	goto g
R:
	bo = *I(p.Add(a, v(u(f))+4))
	Fn37448(m, f, bo)
	a = m.M
	P = *I(p.Add(a, u(f)))
	if P == 0 {
		goto S
	}
	bp = *I(p.Add(a, v(u(f))+12))
	Fn9018(m, P, bp-P)
	a = m.M
S:
	goto N
}
func Fn37119(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, av, c, aw, ax, R, g, ay, az, aA, aB, aC, S, l, T, aD i
	var h, aE, U, aF, aG, V, y, z, W, X, aH, A, Y, aI, C, Z i
	var aa, aJ, aK, aL, ab, ac, aM, ad, ae, aN, k, n, af, aO, o, ag i
	var aP, aQ, aR, aS, ah, aT, D, E, aU, ai, aV, aW, d, aX, aY, F i
	var q, aj, aZ, a0, ak, a1, al, r, a2, a3, G, a4, am, a5, H, K i
	var a6, an, e, a7, a8, L, s, ao, a9, ba, ap, bb, aq, t, bc, bd i
	var N, be, bf, bg, bh, f, bi, bj, O, w, ar, bk, bl, as, bm, at i
	var x, bn, bo, P, bp, bq, br i
	var bs, Q, bt j
	_, _, _, _ = bf, bg, bq, br
	au = 0
	av = m.G0
	c = av - 64
	m.G0 = c
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ax = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(au)
	R = aw + ax
	g = Fn13838(m, c+8, R, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = -1
	az = Fn37278(m, g+12, R, c+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto h
	}
	T = l0 + 12
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = aD
i:
	if h == T {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+i(u(U)>>3)&536870908)), 0, 4)))
	if i(u(aF)>>(uint(U)%32))&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = h
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = Q
	*J(p.Add(a, v(u(c))+32)) = Q
	Fn37279(m, c+32, c+60)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
j:
	V = *I(p.Add(a, v(u(c))+52))
	if V == 0 {
		goto k
	}
	y = *I(p.Add(a, v(u(c))+36))
	z = *I(p.Add(a, v(u(c))+40))
	W = -1
	X = V + W
	*I(p.Add(a, v(u(c))+52)) = X
	aH = *I(p.Add(a, v(u(c))+48))
	A = aH + X
	Y = 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(A)>>(uint(Y)%32))&16777212)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aI+A&1023<<2)), 0, 4)))
	if z == y {
		goto l
	}
	Z = (z-y)<<(uint(Y)%32) + W
m:
	if u(Z-A) < 2048 {
		goto n
	}
	aa = -4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z+aa)), 0, 4)))
	Fn9018(m, aJ, 4096)
	a = m.M
	aK = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+40)) = aK + aa
n:
	aL = *I(p.Add(a, u(g)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	ac = aL + i(u(ab)>>3)&536870908
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = i(j(aM) | j(i(1)<<(uint(ab)%32)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ae = *I(p.Add(a, v(u(C))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae*12)), 0, 4)))
	k = aN
	n = ae
	af = ad
o:
	if k == af+n*12+4 {
		goto j
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ag+n<<2)), 0, 4)))
	if o == aP {
		goto p
	}
	aQ = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+i(u(o)>>3)&536870908)), 0, 4)))
	if i(u(aR)>>(uint(o)%32))&1 != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+o<<2)), 0, 4))) = n
	Fn37279(m, c+32, k+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
p:
	ah = *I(p.Add(a, v(u(k))+4))
	if ah == 0 {
		goto r
	}
	aT = Fn31424(m, ah)
	a = m.M
	ai = aT
s:
	aV = *I(p.Add(a, v(u(l0))+20))
	aW = *I(p.Add(a, v(u(C))+16))
	k = ai
	n = aW
	af = aV
	goto o
a:
	return 0
h:
	aB = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = m.G0
	S = 16
	l = aC - S
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = g
	Fn29780(m, l+12)
	a = m.M
	m.G0 = l + S
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
d:
	bh = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 0
	bi = *I(p.Add(a, v(u(f))+8))
	bj = *I(p.Add(a, v(u(f))+4))
	O = bi
	w = bj
t:
	ar = (O - w) >> 2
	if u(ar) < 3 {
		goto u
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9018(m, bk, 4096)
	a = m.M
	bl = *I(p.Add(a, v(u(f))+4))
	as = bl + 4
	*I(p.Add(a, v(u(f))+4)) = as
	bm = *I(p.Add(a, v(u(f))+8))
	O = bm
	w = as
	goto t
b:
	bf = Fn37286(m, g+12)
	a = m.M
	bg = Fn29311(m, g)
	a = m.M
	m.G0 = c + 64
	return base.B2i32(h != T)
q:
	e = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 0
	a7 = *I(p.Add(a, v(u(e))+8))
	a8 = *I(p.Add(a, v(u(e))+4))
	L = a7
	s = a8
v:
	ao = (L - s) >> 2
	if u(ao) < 3 {
		goto w
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9018(m, a9, 4096)
	a = m.M
	ba = *I(p.Add(a, v(u(e))+4))
	ap = ba + 4
	*I(p.Add(a, v(u(e))+4)) = ap
	bb = *I(p.Add(a, v(u(e))+8))
	L = bb
	s = ap
	goto v
c:
	am = *I(p.Add(a, v(u(h))+4))
	if am == 0 {
		goto x
	}
	a5 = Fn31424(m, am)
	a = m.M
	an = a5
y:
	h = an
	goto i
k:
	d = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	aX = *I(p.Add(a, v(u(d))+8))
	aY = *I(p.Add(a, v(u(d))+4))
	F = aX
	q = aY
z:
	aj = (F - q) >> 2
	if u(aj) < 3 {
		goto A
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, aZ, 4096)
	a = m.M
	a0 = *I(p.Add(a, v(u(d))+4))
	ak = a0 + 4
	*I(p.Add(a, v(u(d))+4)) = ak
	a1 = *I(p.Add(a, v(u(d))+8))
	F = a1
	q = ak
	goto z
l:
	Z = 0
	goto m
r:
	D = k
B:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != aU {
		D = E
		goto B
	}
	ai = E
	goto s
A:
	switch aj + -1 {
	case 0:
		al = 512
		goto e
	case 1:
		goto C
	default:
	}
D:
	r = q
E:
	if r == F {
		goto F
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9018(m, a2, 4096)
	a = m.M
	r = r + 4
	goto E
e:
	*I(p.Add(a, v(u(d))+16)) = al
	goto D
C:
	al = 1024
	goto e
F:
	a3 = *I(p.Add(a, v(u(d))+4))
	Fn37297(m, d, a3)
	a = m.M
	G = *I(p.Add(a, u(d)))
	if G == 0 {
		goto G
	}
	a4 = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, G, a4-G)
	a = m.M
G:
	goto c
x:
	H = h
H:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != a6 {
		H = K
		goto H
	}
	an = K
	goto y
w:
	switch ao + -1 {
	case 0:
		aq = 512
		goto f
	case 1:
		goto I
	default:
	}
J:
	t = s
K:
	if t == L {
		goto L
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9018(m, bc, 4096)
	a = m.M
	t = t + 4
	goto K
f:
	*I(p.Add(a, v(u(e))+16)) = aq
	goto J
I:
	aq = 1024
	goto f
L:
	bd = *I(p.Add(a, v(u(e))+4))
	Fn37297(m, e, bd)
	a = m.M
	N = *I(p.Add(a, u(e)))
	if N == 0 {
		goto M
	}
	be = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, N, be-N)
	a = m.M
M:
	goto b
N:
	bq = Fn37286(m, g+12)
	a = m.M
	br = Fn29311(m, g)
	a = m.M
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
u:
	switch ar + -1 {
	case 0:
		at = 512
		goto g
	case 1:
		goto O
	default:
	}
P:
	x = w
Q:
	if x == O {
		goto R
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9018(m, bn, 4096)
	a = m.M
	x = x + 4
	goto Q
g:
	*I(p.Add(a, v(u(f))+16)) = at
	goto P
O:
	at = 1024
	goto g
R:
	bo = *I(p.Add(a, v(u(f))+4))
	Fn37297(m, f, bo)
	a = m.M
	P = *I(p.Add(a, u(f)))
	if P == 0 {
		goto S
	}
	bp = *I(p.Add(a, v(u(f))+12))
	Fn9018(m, P, bp-P)
	a = m.M
S:
	goto N
}
func Fn37341(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, c, X, w, x, y, f, Y, Z, z, aa, ab, ac, g, ad, A i
	var C, E, F, e, k, G, l, h, t, ae, af, H, n, K, o, ag i
	var q, r, ah, ai, aj, ak, L, N, s, O, P, al, am, an, ao, Q j
	var R, ap, aq, ar, as j
	var S, T, U, V d
	W = m.G0
	c = W - 160
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if X != 0 {
	} else {
		q = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
		*J(p.Add(a, v(u(c))+8)) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
		*J(p.Add(a, v(u(c))+32)) = q
		w = 10841320
		*I(p.Add(a, u(c))) = w
		*I(p.Add(a, v(u(c))+24)) = w
		x = c + 32
		y = c + 8
		f = *I(p.Add(a, u(l0)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		if Y != Z {
			H = f + 4
			n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
			if n != K {
				U = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
				*D(p.Add(a, v(u(c))+8)) = U
				V = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
				*D(p.Add(a, v(u(c))+16)) = V
				*D(p.Add(a, v(u(c))+40)) = V
				*D(p.Add(a, v(u(c))+32)) = U
				o = n + 24
				for {
					if o == K {
						break
					}
					Fn30812(m, c, o)
					a = m.M
					o = o + 24
					continue
					break
				}
			} else {
				Q = -4503599627370497
				*J(p.Add(a, v(u(c))+32)) = Q
				R = 9218868437227405311
				*J(p.Add(a, v(u(c))+8)) = R
				*J(p.Add(a, v(u(c))+40)) = Q
				*J(p.Add(a, v(u(c))+16)) = R
			}
		} else {
			r = 9221120237041090560
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = r
			*J(p.Add(a, v(u(c))+104)) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = r
			*J(p.Add(a, v(u(c))+128)) = r
			z = 10841320
			*I(p.Add(a, v(u(c))+96)) = z
			aa = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(aa)
			*I(p.Add(a, v(u(c))+120)) = z
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
			g = ab
			for {
				if g != ac {
					A = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
					C = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
					if A == C {
					} else {
						s = 9221120237041090560
						*J(p.Add(a, v(u(c))+64)) = s
						*J(p.Add(a, v(u(c))+56)) = s
						*J(p.Add(a, v(u(c))+88)) = s
						*J(p.Add(a, v(u(c))+80)) = s
						E = 10841320
						*I(p.Add(a, v(u(c))+48)) = E
						*I(p.Add(a, v(u(c))+72)) = E
						*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = C
						*I(p.Add(a, v(u(c))+152)) = A
						F = c + 152
						e = c + 48
						k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
						G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
						if k != G {
							S = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
							*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = S
							T = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
							*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = T
							*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = T
							*D(p.Add(a, v(u(e))+32)) = S
							l = k + 24
							for {
								if l == G {
									break
								}
								Fn30812(m, e, l)
								a = m.M
								l = l + 24
								continue
								break
							}
						} else {
							O = -4503599627370497
							*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = O
							P = 9218868437227405311
							*J(p.Add(a, v(u(e))+8)) = P
							*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = O
							*J(p.Add(a, v(u(e))+16)) = P
						}
						h = c + 96
						t = c + 48
						ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 1))))
						if ae != 0 {
							Fn30839(m, h, t)
							a = m.M
						} else {
							al = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
							*J(p.Add(a, v(u(h))+8)) = al
							am = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
							*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = am
							an = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 8)))
							*J(p.Add(a, v(u(h))+32)) = an
							ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
							*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = ao
							af = 1
							*B(p.Add(a, v(u(h))+48)) = b(af)
						}
					}
					g = g + 24
					continue
				}
				break
				break
			}
			ad = i(*B(p.Add(a, v(u(c))+144)))
			if ad != 1 {
				L = -4503599627370497
				*J(p.Add(a, v(u(c))+32)) = L
				N = 9218868437227405311
				*J(p.Add(a, v(u(c))+8)) = N
				*J(p.Add(a, v(u(c))+40)) = L
				*J(p.Add(a, v(u(c))+16)) = N
			} else {
				ah = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ah
				ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ai
				aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aj
				ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ak
			}
		}
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		*J(p.Add(a, v(u(l0))+16)) = ap
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, v(u(l0))+40)) = aq
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ar
		as = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = as
		ag = 1
		*B(p.Add(a, v(u(l0))+56)) = b(ag)
	}
	m.G0 = c + 160
	return l0 + 8
}
func Fn39814(m *base.Module, l0 int32) {
	a := m.M
	var V, c, E, F, G, W, X, Y, Z, H, K, L, aa, N, e, ab i
	var f, ac, ad, g, ae, af, h, ag, O, P, Q, ah, ai, aj, x, l i
	var ak, y, n, al, z, o, am, q, an, ao, A, r, ap, C, s, aq i
	var ar, R, as, k, S, at, T, au i
	var U, t, av j
	var w, aw, ax, ay d
	V = m.G0
	c = V - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 124
	E = l0 + 12
	*I(p.Add(a, v(u(c))+8)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = *I(p.Add(a, v(u(l0))+12))
	W = base.I32_div_s(F-G, i(280))
	if u(W) < 17 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Y = *I(p.Add(a, v(u(l0))+44))
	Z = base.I32_div_s(X-Y, i(80))
	if u(Z) < 17 {
		goto d
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = H
	U = 0
	*J(p.Add(a, v(u(c))+80)) = U
	*I(p.Add(a, v(u(c))+76)) = H
	*J(p.Add(a, v(u(c))+68)) = U
	t = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, v(u(c))+56)) = t
	*J(p.Add(a, v(u(c))+48)) = t
	K = 10841320
	*I(p.Add(a, v(u(c))+16)) = K
	*I(p.Add(a, v(u(c))+40)) = K
	L = 16
	aa = m.G0
	N = 32
	e = aa - N
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(e))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + L
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = e
	*I(p.Add(a, v(u(e))+20)) = e + 8
	Fn30816(m, e+L)
	a = m.M
	m.G0 = e + N
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	f = ab
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = f
	ac = *I(p.Add(a, v(u(l0))+16))
	if f == ac {
		goto g
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 268, 1))))
	if ad != 1 {
		goto h
	}
	g = c + 16
	w = *D(p.Add(a, v(u(f))+8))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(w, aw) == 0 {
		goto i
	}
	*D(p.Add(a, v(u(g))+8)) = w
i:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	if base.F64_gt(w, ax) == 0 {
		goto j
	}
	*D(p.Add(a, v(u(g))+32)) = w
j:
	Fn30828(m, g, f)
	a = m.M
	Fn39857(m, c+80, c+92)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	f = f + 280
	goto f
e:
	as = *I(p.Add(a, v(u(l0))+12))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	k = as
k:
	if k == R {
		goto l
	}
	S = k + 268
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if at != 1 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k+272)), 0, 4)))
	if base.F64_lt(ay, d(0)) == 0 {
		goto m
	}
	if T < 1 {
		goto c
	}
b:
	k = k + 280
	goto k
n:
	A = c + 68
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if r == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = r
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn9018(m, r, ap-r)
	a = m.M
o:
	C = c + 80
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if s == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = s
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn9018(m, s, aq-s)
	a = m.M
p:
	ar = *I(p.Add(a, v(u(l0))+16))
	R = ar
	goto e
d:
	z = F
	o = G
q:
	if o == z {
		R = z
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	q = am
r:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if q == an {
		goto s
	}
	Fn40059(m, c+8, o, q)
	a = m.M
	q = q + 80
	goto r
a:
	aj = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = c + 68
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if l == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = l
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9018(m, l, ak-l)
	a = m.M
t:
	y = c + 80
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if n == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = n
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, n, al-n)
	a = m.M
u:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	return
g:
	af = *I(p.Add(a, v(u(l0))+44))
	h = af
v:
	*I(p.Add(a, v(u(c))+92)) = h
	ag = *I(p.Add(a, v(u(l0))+48))
	if h == ag {
		goto w
	}
	O = 16
	P = c + O
	Q = h + O
	Fn30850(m, P, Q)
	a = m.M
	Fn30851(m, P, Q)
	a = m.M
	Fn40056(m, c+68, c+92)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = h + 80
	goto v
w:
	Fn40057(m, c+16, c+80, c+68, 0, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto n
s:
	ao = *I(p.Add(a, v(u(l0))+16))
	z = ao
	o = o + 280
	goto q
l:
	m.G0 = c + 96
	return
c:
	au = 0
	*B(p.Add(a, u(S))) = b(au)
	goto b
m:
	if T < 1 {
		goto b
	}
	goto c
	goto c
}
func Fn39828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, c, aq, ar, as, at, au, av, O, z, aw, ax, e, ay, az, t i
	var aA, aB, U, V, aC, aD, k, aE, aF, W, aG, aH, aI, aJ, aK, aL i
	var aM, w, aN, aO, aP, aQ, aR, aS, aT, P, A, aU, aV, n, X, aW i
	var Y, Z, aX, aa, ab, aY, ac, aZ, a0, x, a1, a2, a3, C, a4, a5 i
	var a6, r, a7, a8, a9, E, F, ba, ad, ae, bb, bc, bd, be, G, bf i
	var bg, o, bh, bi, bj, bk, bl, bm, y, bn, bo, K, bp, q, bq, br i
	var g, bs, bt, bu, Q, af, bv, f, l, bw, bx, by, ag, ah, bz, ai i
	var R, S, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM i
	var L, bN, bO, bP, bQ, N, aj, ak, T, al, am, bR j
	var bS, bT, bU, an, bV, ao, bW d
	_, _, _ = bG, bJ, bL
	ap = m.G0
	c = ap - 208
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	m.T0[ar].(func(*base.Module, i))(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = Fn31944(m, at, au)
	a = m.M
	if av != 0 {
		goto e
	}
	O = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = O
	z = c + 16
	aw = 0
	ax = m.G0
	e = ax - 112
	m.G0 = e
	L = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = L
	*J(p.Add(a, v(u(e))+64)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = L
	*J(p.Add(a, v(u(e))+88)) = L
	*I(p.Add(a, v(u(e))+56)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(aw)
	*I(p.Add(a, v(u(e))+80)) = O
	ay = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, v(u(l0))+8))
	t = ay
m:
	if t != az {
		goto n
	}
	aA = i(*B(p.Add(a, v(u(e))+104)))
	if aA != 1 {
		goto o
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = bQ
p:
	m.G0 = e + 112
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = T
	aC = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aC)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	al = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = al
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = am
	*J(p.Add(a, v(u(c))+168)) = am
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = bS
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	aD = *I(p.Add(a, v(u(l0))+4))
	k = aD
q:
	aE = *I(p.Add(a, v(u(l0))+8))
	if k == aE {
		goto r
	}
	bT = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bT, d(0)))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = k + 4
	aG = Fn39820(m, W, c+64, l2, l3, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	aJ = *I(p.Add(a, v(u(k))+28))
	Fn39813(m, c+64, aG, W, 0, base.B2i32(aI != aJ))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(k))+32))
	aM = *I(p.Add(a, v(u(k))+28))
	w = aM
s:
	if w == aL {
		goto t
	}
	bU = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bU, d(0))^1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn39820(m, w, c+64, l2, l3, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn39813(m, c+64, aO, w, 1, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = w + 24
	goto s
d:
	return
e:
	m.G0 = c + 208
	return
o:
	aj = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8))) = aj
	ak = 9218868437227405311
	*J(p.Add(a, v(u(z))+8)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8))) = aj
	*J(p.Add(a, v(u(z))+16)) = ak
	goto p
n:
	aB = Fn30618(m, t)
	a = m.M
	if aB != 0 {
		goto u
	}
	N = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = N
	*J(p.Add(a, v(u(e))+16)) = N
	*J(p.Add(a, v(u(e))+48)) = N
	*J(p.Add(a, v(u(e))+40)) = N
	U = 10841320
	*I(p.Add(a, v(u(e))+8)) = U
	*I(p.Add(a, v(u(e))+32)) = U
	V = e + 8
	Fn40055(m, t, V)
	a = m.M
	Fn37343(m, e+56, V)
	a = m.M
u:
	t = t + 44
	goto m
v:
	bL = Fn39775(m, c+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto d
	}
	goto e
a:
	bI = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn39775(m, c+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
r:
	Fn39767(m, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39814(m, c+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	aU = *I(p.Add(a, v(u(P))+16))
	aV = *I(p.Add(a, v(u(P))+12))
	n = aV
w:
	if n == aU {
		goto x
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+268)), 0, 1))))
	if aW != 1 {
		goto y
	}
	Y = 28
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*Y)), 25, 1))) = b(Z)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aX*Y)), 25, 1))) = b(Z)
z:
	n = n + 280
	goto w
t:
	k = k + 44
	goto q
x:
	ac = c + 64
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	a0 = *I(p.Add(a, v(u(ac))+12))
	x = a0
A:
	if x == aZ {
		goto B
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+268)), 0, 1))))
	if a1 != 0 {
		goto C
	}
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x+36)), 0, 1))) = b(a2)
C:
	x = x + 280
	goto A
y:
	aa = 28
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*aa)), 26, 1))) = b(ab)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aY*aa)), 26, 1))) = b(ab)
	goto z
B:
	Fn39771(m, c+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = c + 64
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 29, 1))))
	if a4 != 1 {
		goto f
	}
	a5 = *I(p.Add(a, v(u(C))+16))
	a6 = *I(p.Add(a, v(u(C))+12))
	r = a6
D:
	if r == a5 {
		goto f
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 268, 1))))
	if a7 != 1 {
		goto g
	}
	a8 = *I(p.Add(a, u(C)))
	a9 = *I(p.Add(a, v(u(r))+264))
	E = 0
E:
	if E == 224 {
		goto g
	}
	F = r + E
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F+100)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F+104)), 0, 4)))
	if ad == -1 {
		goto F
	}
	ae = ad
G:
	if ae != a9 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F+60)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+bb*240)), 46, 1))))
	if bc != 1 {
		goto h
	}
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+108)), 0, 1))) = b(bd)
h:
	E = E + 112
	goto E
H:
	Fn39772(m, c+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *D(p.Add(a, u(l2)))
	if base.F64_lt(an, d(0)) != 0 {
		ao = an
		goto i
	}
	G = c + 64
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	bg = *I(p.Add(a, v(u(G))+32))
	o = bg
I:
	if o != bf {
		goto J
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	bi = *I(p.Add(a, v(u(G))+68))
	y = bi
K:
	if y == bh {
		goto L
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	Fn31897(m, bn, bo)
	a = m.M
	y = y + 24
	goto K
f:
	goto H
g:
	r = r + 280
	goto D
F:
	ae = ba
	goto G
i:
	if base.F64_lt(ao, d(0)) == 0 {
		goto j
	}
	K = c + 64
	bp = m.G0
	q = bp - 16
	m.G0 = q
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	br = *I(p.Add(a, v(u(K))+32))
	g = br
M:
	if g == bq {
		goto N
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 26, 1))))
	if bs != 0 {
		goto b
	}
	bt = i(*B(p.Add(a, v(u(g))+25)))
	if bt&1 != 0 {
		goto b
	}
	bu = *I(p.Add(a, v(u(g))+8))
	Q = *I(p.Add(a, v(u(g))+4))
	if bu == Q {
		goto b
	}
	bW = Fn39883(m, g)
	a = m.M
	if base.F64_lt(bW, d(0)) == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	bv = *I(p.Add(a, v(u(K))+44))
	f = bv
	l = 0
O:
	if f == af {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if bw == bx {
		s = l
		goto c
	}
	by = Fn31858(m, Q, f+16)
	a = m.M
	if by == 0 {
		s = l
		goto c
	}
	ag = *I(p.Add(a, v(u(f))+4))
	ah = *I(p.Add(a, u(f)))
	bz = base.I32_div_s(ag-ah, i(24))
	if u(bz) < 4 {
		s = l
		goto c
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))) = b(ai)
	*I(p.Add(a, v(u(q))+8)) = ai
	R = ah
P:
	S = R + 24
	if S == ag {
		goto Q
	}
	bA = Fn30696(m, Q, R, S, q+8)
	a = m.M
	if bA != 0 {
		R = S
		goto P
	}
Q:
	bB = i(*B(p.Add(a, v(u(q))+12)))
	if bB != 0 {
		goto R
	}
	bC = *I(p.Add(a, v(u(q))+8))
	if bC == 0 {
		s = l
		goto c
	}
R:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 1))))
	if bD != 1 {
		goto S
	}
	s = l + -1
c:
	f = f + 80
	l = s
	goto O
L:
	bV = *D(p.Add(a, u(l2)))
	ao = bV
	goto i
J:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+26)), 0, 1))))
	if bj != 0 {
		goto l
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+25)), 0, 1))))
	if bk&1 != 0 {
		goto l
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn31897(m, bl, bm)
	a = m.M
l:
	o = o + 28
	goto I
j:
	bG = Fn39774(m, c+64, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto v
N:
	m.G0 = q + 16
	goto j
b:
	g = g + 28
	goto M
k:
	if f != af {
		goto b
	}
	if 0 < l {
		goto b
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))) = b(bF)
	goto b
S:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 77, 1))))
	if bE != 1 {
		goto k
	}
	s = l + 1
	goto c
}
func Fn39829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, c, aq, ar, as, at, au, av, O, z, aw, ax, e, ay, az, t i
	var aA, aB, U, V, aC, aD, k, aE, aF, W, aG, aH, aI, aJ, aK, aL i
	var aM, w, aN, aO, aP, aQ, aR, aS, aT, P, A, aU, aV, n, X, aW i
	var Y, Z, aX, aa, ab, aY, ac, aZ, a0, x, a1, a2, a3, C, a4, a5 i
	var a6, r, a7, a8, a9, E, F, ba, ad, ae, bb, bc, bd, be, G, bf i
	var bg, o, bh, bi, bj, bk, bl, bm, y, bn, bo, K, bp, q, bq, br i
	var g, bs, bt, bu, Q, af, bv, f, l, bw, bx, by, ag, ah, bz, ai i
	var R, S, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM i
	var L, bN, bO, bP, bQ, N, aj, ak, T, al, am, bR j
	var bS, bT, bU, an, bV, ao, bW d
	_, _, _ = bG, bJ, bL
	ap = m.G0
	c = ap - 208
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	m.T0[ar].(func(*base.Module, i))(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = Fn31944(m, at, au)
	a = m.M
	if av != 0 {
		goto e
	}
	O = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = O
	z = c + 16
	aw = 0
	ax = m.G0
	e = ax - 112
	m.G0 = e
	L = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = L
	*J(p.Add(a, v(u(e))+64)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = L
	*J(p.Add(a, v(u(e))+88)) = L
	*I(p.Add(a, v(u(e))+56)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(aw)
	*I(p.Add(a, v(u(e))+80)) = O
	ay = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, v(u(l0))+8))
	t = ay
m:
	if t != az {
		goto n
	}
	aA = i(*B(p.Add(a, v(u(e))+104)))
	if aA != 1 {
		goto o
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = bQ
p:
	m.G0 = e + 112
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = T
	aC = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aC)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	al = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = al
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = am
	*J(p.Add(a, v(u(c))+168)) = am
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = bS
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	aD = *I(p.Add(a, v(u(l0))+4))
	k = aD
q:
	aE = *I(p.Add(a, v(u(l0))+8))
	if k == aE {
		goto r
	}
	bT = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bT, d(0)))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = k + 4
	aG = Fn39819(m, W, c+64, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	aJ = *I(p.Add(a, v(u(k))+28))
	Fn39813(m, c+64, aG, W, 0, base.B2i32(aI != aJ))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(k))+32))
	aM = *I(p.Add(a, v(u(k))+28))
	w = aM
s:
	if w == aL {
		goto t
	}
	bU = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bU, d(0))^1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn39819(m, w, c+64, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn39813(m, c+64, aO, w, 1, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = w + 24
	goto s
d:
	return
e:
	m.G0 = c + 208
	return
o:
	aj = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8))) = aj
	ak = 9218868437227405311
	*J(p.Add(a, v(u(z))+8)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8))) = aj
	*J(p.Add(a, v(u(z))+16)) = ak
	goto p
n:
	aB = Fn30618(m, t)
	a = m.M
	if aB != 0 {
		goto u
	}
	N = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = N
	*J(p.Add(a, v(u(e))+16)) = N
	*J(p.Add(a, v(u(e))+48)) = N
	*J(p.Add(a, v(u(e))+40)) = N
	U = 10841320
	*I(p.Add(a, v(u(e))+8)) = U
	*I(p.Add(a, v(u(e))+32)) = U
	V = e + 8
	Fn40055(m, t, V)
	a = m.M
	Fn37343(m, e+56, V)
	a = m.M
u:
	t = t + 44
	goto m
v:
	bL = Fn39775(m, c+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto d
	}
	goto e
a:
	bI = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn39775(m, c+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
r:
	Fn39767(m, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39814(m, c+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	aU = *I(p.Add(a, v(u(P))+16))
	aV = *I(p.Add(a, v(u(P))+12))
	n = aV
w:
	if n == aU {
		goto x
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+268)), 0, 1))))
	if aW != 1 {
		goto y
	}
	Y = 28
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*Y)), 25, 1))) = b(Z)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aX*Y)), 25, 1))) = b(Z)
z:
	n = n + 280
	goto w
t:
	k = k + 44
	goto q
x:
	ac = c + 64
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	a0 = *I(p.Add(a, v(u(ac))+12))
	x = a0
A:
	if x == aZ {
		goto B
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+268)), 0, 1))))
	if a1 != 0 {
		goto C
	}
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x+36)), 0, 1))) = b(a2)
C:
	x = x + 280
	goto A
y:
	aa = 28
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*aa)), 26, 1))) = b(ab)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aY*aa)), 26, 1))) = b(ab)
	goto z
B:
	Fn39771(m, c+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = c + 64
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 29, 1))))
	if a4 != 1 {
		goto f
	}
	a5 = *I(p.Add(a, v(u(C))+16))
	a6 = *I(p.Add(a, v(u(C))+12))
	r = a6
D:
	if r == a5 {
		goto f
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 268, 1))))
	if a7 != 1 {
		goto g
	}
	a8 = *I(p.Add(a, u(C)))
	a9 = *I(p.Add(a, v(u(r))+264))
	E = 0
E:
	if E == 224 {
		goto g
	}
	F = r + E
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F+100)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F+104)), 0, 4)))
	if ad == -1 {
		goto F
	}
	ae = ad
G:
	if ae != a9 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F+60)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+bb*240)), 46, 1))))
	if bc != 1 {
		goto h
	}
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+108)), 0, 1))) = b(bd)
h:
	E = E + 112
	goto E
H:
	Fn39772(m, c+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *D(p.Add(a, u(l2)))
	if base.F64_lt(an, d(0)) != 0 {
		ao = an
		goto i
	}
	G = c + 64
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	bg = *I(p.Add(a, v(u(G))+32))
	o = bg
I:
	if o != bf {
		goto J
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	bi = *I(p.Add(a, v(u(G))+68))
	y = bi
K:
	if y == bh {
		goto L
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	Fn31897(m, bn, bo)
	a = m.M
	y = y + 24
	goto K
f:
	goto H
g:
	r = r + 280
	goto D
F:
	ae = ba
	goto G
i:
	if base.F64_lt(ao, d(0)) == 0 {
		goto j
	}
	K = c + 64
	bp = m.G0
	q = bp - 16
	m.G0 = q
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	br = *I(p.Add(a, v(u(K))+32))
	g = br
M:
	if g == bq {
		goto N
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 26, 1))))
	if bs != 0 {
		goto b
	}
	bt = i(*B(p.Add(a, v(u(g))+25)))
	if bt&1 != 0 {
		goto b
	}
	bu = *I(p.Add(a, v(u(g))+8))
	Q = *I(p.Add(a, v(u(g))+4))
	if bu == Q {
		goto b
	}
	bW = Fn39883(m, g)
	a = m.M
	if base.F64_lt(bW, d(0)) == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	bv = *I(p.Add(a, v(u(K))+44))
	f = bv
	l = 0
O:
	if f == af {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if bw == bx {
		s = l
		goto c
	}
	by = Fn31858(m, Q, f+16)
	a = m.M
	if by == 0 {
		s = l
		goto c
	}
	ag = *I(p.Add(a, v(u(f))+4))
	ah = *I(p.Add(a, u(f)))
	bz = base.I32_div_s(ag-ah, i(24))
	if u(bz) < 4 {
		s = l
		goto c
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))) = b(ai)
	*I(p.Add(a, v(u(q))+8)) = ai
	R = ah
P:
	S = R + 24
	if S == ag {
		goto Q
	}
	bA = Fn30696(m, Q, R, S, q+8)
	a = m.M
	if bA != 0 {
		R = S
		goto P
	}
Q:
	bB = i(*B(p.Add(a, v(u(q))+12)))
	if bB != 0 {
		goto R
	}
	bC = *I(p.Add(a, v(u(q))+8))
	if bC == 0 {
		s = l
		goto c
	}
R:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 1))))
	if bD != 1 {
		goto S
	}
	s = l + -1
c:
	f = f + 80
	l = s
	goto O
L:
	bV = *D(p.Add(a, u(l2)))
	ao = bV
	goto i
J:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+26)), 0, 1))))
	if bj != 0 {
		goto l
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+25)), 0, 1))))
	if bk&1 != 0 {
		goto l
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn31897(m, bl, bm)
	a = m.M
l:
	o = o + 28
	goto I
j:
	bG = Fn39774(m, c+64, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto v
N:
	m.G0 = q + 16
	goto j
b:
	g = g + 28
	goto M
k:
	if f != af {
		goto b
	}
	if 0 < l {
		goto b
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))) = b(bF)
	goto b
S:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 77, 1))))
	if bE != 1 {
		goto k
	}
	s = l + 1
	goto c
}
func Fn39830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, c, aq, ar, as, at, au, av, O, z, aw, ax, e, ay, az, t i
	var aA, aB, U, V, aC, aD, k, aE, aF, W, aG, aH, aI, aJ, aK, aL i
	var aM, w, aN, aO, aP, aQ, aR, aS, aT, P, A, aU, aV, n, X, aW i
	var Y, Z, aX, aa, ab, aY, ac, aZ, a0, x, a1, a2, a3, C, a4, a5 i
	var a6, r, a7, a8, a9, E, F, ba, ad, ae, bb, bc, bd, be, G, bf i
	var bg, o, bh, bi, bj, bk, bl, bm, y, bn, bo, K, bp, q, bq, br i
	var g, bs, bt, bu, Q, af, bv, f, l, bw, bx, by, ag, ah, bz, ai i
	var R, S, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM i
	var L, bN, bO, bP, bQ, N, aj, ak, T, al, am, bR j
	var bS, bT, bU, an, bV, ao, bW d
	_, _, _ = bG, bJ, bL
	ap = m.G0
	c = ap - 208
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	m.T0[ar].(func(*base.Module, i))(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = Fn31944(m, at, au)
	a = m.M
	if av != 0 {
		goto e
	}
	O = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = O
	z = c + 16
	aw = 0
	ax = m.G0
	e = ax - 112
	m.G0 = e
	L = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = L
	*J(p.Add(a, v(u(e))+64)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = L
	*J(p.Add(a, v(u(e))+88)) = L
	*I(p.Add(a, v(u(e))+56)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(aw)
	*I(p.Add(a, v(u(e))+80)) = O
	ay = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, v(u(l0))+8))
	t = ay
m:
	if t != az {
		goto n
	}
	aA = i(*B(p.Add(a, v(u(e))+104)))
	if aA != 1 {
		goto o
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = bQ
p:
	m.G0 = e + 112
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = T
	aC = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aC)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	al = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = al
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = am
	*J(p.Add(a, v(u(c))+168)) = am
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = bS
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	aD = *I(p.Add(a, v(u(l0))+4))
	k = aD
q:
	aE = *I(p.Add(a, v(u(l0))+8))
	if k == aE {
		goto r
	}
	bT = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bT, d(0)))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = k + 4
	aG = Fn39818(m, W, c+64, l2, l3, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	aJ = *I(p.Add(a, v(u(k))+28))
	Fn39813(m, c+64, aG, W, 0, base.B2i32(aI != aJ))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(k))+32))
	aM = *I(p.Add(a, v(u(k))+28))
	w = aM
s:
	if w == aL {
		goto t
	}
	bU = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bU, d(0))^1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn39818(m, w, c+64, l2, l3, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn39813(m, c+64, aO, w, 1, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = w + 24
	goto s
d:
	return
e:
	m.G0 = c + 208
	return
o:
	aj = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8))) = aj
	ak = 9218868437227405311
	*J(p.Add(a, v(u(z))+8)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8))) = aj
	*J(p.Add(a, v(u(z))+16)) = ak
	goto p
n:
	aB = Fn30618(m, t)
	a = m.M
	if aB != 0 {
		goto u
	}
	N = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = N
	*J(p.Add(a, v(u(e))+16)) = N
	*J(p.Add(a, v(u(e))+48)) = N
	*J(p.Add(a, v(u(e))+40)) = N
	U = 10841320
	*I(p.Add(a, v(u(e))+8)) = U
	*I(p.Add(a, v(u(e))+32)) = U
	V = e + 8
	Fn40055(m, t, V)
	a = m.M
	Fn37343(m, e+56, V)
	a = m.M
u:
	t = t + 44
	goto m
v:
	bL = Fn39775(m, c+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto d
	}
	goto e
a:
	bI = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn39775(m, c+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
r:
	Fn39767(m, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39814(m, c+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	aU = *I(p.Add(a, v(u(P))+16))
	aV = *I(p.Add(a, v(u(P))+12))
	n = aV
w:
	if n == aU {
		goto x
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+268)), 0, 1))))
	if aW != 1 {
		goto y
	}
	Y = 28
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*Y)), 25, 1))) = b(Z)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aX*Y)), 25, 1))) = b(Z)
z:
	n = n + 280
	goto w
t:
	k = k + 44
	goto q
x:
	ac = c + 64
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	a0 = *I(p.Add(a, v(u(ac))+12))
	x = a0
A:
	if x == aZ {
		goto B
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+268)), 0, 1))))
	if a1 != 0 {
		goto C
	}
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x+36)), 0, 1))) = b(a2)
C:
	x = x + 280
	goto A
y:
	aa = 28
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*aa)), 26, 1))) = b(ab)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aY*aa)), 26, 1))) = b(ab)
	goto z
B:
	Fn39771(m, c+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = c + 64
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 29, 1))))
	if a4 != 1 {
		goto f
	}
	a5 = *I(p.Add(a, v(u(C))+16))
	a6 = *I(p.Add(a, v(u(C))+12))
	r = a6
D:
	if r == a5 {
		goto f
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 268, 1))))
	if a7 != 1 {
		goto g
	}
	a8 = *I(p.Add(a, u(C)))
	a9 = *I(p.Add(a, v(u(r))+264))
	E = 0
E:
	if E == 224 {
		goto g
	}
	F = r + E
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F+100)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F+104)), 0, 4)))
	if ad == -1 {
		goto F
	}
	ae = ad
G:
	if ae != a9 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F+60)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+bb*240)), 46, 1))))
	if bc != 1 {
		goto h
	}
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+108)), 0, 1))) = b(bd)
h:
	E = E + 112
	goto E
H:
	Fn39772(m, c+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *D(p.Add(a, u(l2)))
	if base.F64_lt(an, d(0)) != 0 {
		ao = an
		goto i
	}
	G = c + 64
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	bg = *I(p.Add(a, v(u(G))+32))
	o = bg
I:
	if o != bf {
		goto J
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	bi = *I(p.Add(a, v(u(G))+68))
	y = bi
K:
	if y == bh {
		goto L
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	Fn31897(m, bn, bo)
	a = m.M
	y = y + 24
	goto K
f:
	goto H
g:
	r = r + 280
	goto D
F:
	ae = ba
	goto G
i:
	if base.F64_lt(ao, d(0)) == 0 {
		goto j
	}
	K = c + 64
	bp = m.G0
	q = bp - 16
	m.G0 = q
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	br = *I(p.Add(a, v(u(K))+32))
	g = br
M:
	if g == bq {
		goto N
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 26, 1))))
	if bs != 0 {
		goto b
	}
	bt = i(*B(p.Add(a, v(u(g))+25)))
	if bt&1 != 0 {
		goto b
	}
	bu = *I(p.Add(a, v(u(g))+8))
	Q = *I(p.Add(a, v(u(g))+4))
	if bu == Q {
		goto b
	}
	bW = Fn39883(m, g)
	a = m.M
	if base.F64_lt(bW, d(0)) == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	bv = *I(p.Add(a, v(u(K))+44))
	f = bv
	l = 0
O:
	if f == af {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if bw == bx {
		s = l
		goto c
	}
	by = Fn31858(m, Q, f+16)
	a = m.M
	if by == 0 {
		s = l
		goto c
	}
	ag = *I(p.Add(a, v(u(f))+4))
	ah = *I(p.Add(a, u(f)))
	bz = base.I32_div_s(ag-ah, i(24))
	if u(bz) < 4 {
		s = l
		goto c
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))) = b(ai)
	*I(p.Add(a, v(u(q))+8)) = ai
	R = ah
P:
	S = R + 24
	if S == ag {
		goto Q
	}
	bA = Fn30696(m, Q, R, S, q+8)
	a = m.M
	if bA != 0 {
		R = S
		goto P
	}
Q:
	bB = i(*B(p.Add(a, v(u(q))+12)))
	if bB != 0 {
		goto R
	}
	bC = *I(p.Add(a, v(u(q))+8))
	if bC == 0 {
		s = l
		goto c
	}
R:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 1))))
	if bD != 1 {
		goto S
	}
	s = l + -1
c:
	f = f + 80
	l = s
	goto O
L:
	bV = *D(p.Add(a, u(l2)))
	ao = bV
	goto i
J:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+26)), 0, 1))))
	if bj != 0 {
		goto l
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+25)), 0, 1))))
	if bk&1 != 0 {
		goto l
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn31897(m, bl, bm)
	a = m.M
l:
	o = o + 28
	goto I
j:
	bG = Fn39774(m, c+64, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto v
N:
	m.G0 = q + 16
	goto j
b:
	g = g + 28
	goto M
k:
	if f != af {
		goto b
	}
	if 0 < l {
		goto b
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))) = b(bF)
	goto b
S:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 77, 1))))
	if bE != 1 {
		goto k
	}
	s = l + 1
	goto c
}
func Fn39831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, c, aq, ar, as, at, au, av, O, z, aw, ax, e, ay, az, t i
	var aA, aB, U, V, aC, aD, k, aE, aF, W, aG, aH, aI, aJ, aK, aL i
	var aM, w, aN, aO, aP, aQ, aR, aS, aT, P, A, aU, aV, n, X, aW i
	var Y, Z, aX, aa, ab, aY, ac, aZ, a0, x, a1, a2, a3, C, a4, a5 i
	var a6, r, a7, a8, a9, E, F, ba, ad, ae, bb, bc, bd, be, G, bf i
	var bg, o, bh, bi, bj, bk, bl, bm, y, bn, bo, K, bp, q, bq, br i
	var g, bs, bt, bu, Q, af, bv, f, l, bw, bx, by, ag, ah, bz, ai i
	var R, S, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM i
	var L, bN, bO, bP, bQ, N, aj, ak, T, al, am, bR j
	var bS, bT, bU, an, bV, ao, bW d
	_, _, _ = bG, bJ, bL
	ap = m.G0
	c = ap - 208
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	m.T0[ar].(func(*base.Module, i))(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = Fn31944(m, at, au)
	a = m.M
	if av != 0 {
		goto e
	}
	O = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = O
	z = c + 16
	aw = 0
	ax = m.G0
	e = ax - 112
	m.G0 = e
	L = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = L
	*J(p.Add(a, v(u(e))+64)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = L
	*J(p.Add(a, v(u(e))+88)) = L
	*I(p.Add(a, v(u(e))+56)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(aw)
	*I(p.Add(a, v(u(e))+80)) = O
	ay = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, v(u(l0))+8))
	t = ay
m:
	if t != az {
		goto n
	}
	aA = i(*B(p.Add(a, v(u(e))+104)))
	if aA != 1 {
		goto o
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = bQ
p:
	m.G0 = e + 112
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = T
	aC = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aC)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	al = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = al
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = am
	*J(p.Add(a, v(u(c))+168)) = am
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = bS
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	aD = *I(p.Add(a, v(u(l0))+4))
	k = aD
q:
	aE = *I(p.Add(a, v(u(l0))+8))
	if k == aE {
		goto r
	}
	bT = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bT, d(0)))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = k + 4
	aG = Fn39817(m, W, c+64, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	aJ = *I(p.Add(a, v(u(k))+28))
	Fn39813(m, c+64, aG, W, 0, base.B2i32(aI != aJ))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(k))+32))
	aM = *I(p.Add(a, v(u(k))+28))
	w = aM
s:
	if w == aL {
		goto t
	}
	bU = *D(p.Add(a, u(l2)))
	Fn39791(m, c+64, base.F64_lt(bU, d(0))^1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn39817(m, w, c+64, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn39813(m, c+64, aO, w, 1, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = w + 24
	goto s
d:
	return
e:
	m.G0 = c + 208
	return
o:
	aj = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8))) = aj
	ak = 9218868437227405311
	*J(p.Add(a, v(u(z))+8)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8))) = aj
	*J(p.Add(a, v(u(z))+16)) = ak
	goto p
n:
	aB = Fn30618(m, t)
	a = m.M
	if aB != 0 {
		goto u
	}
	N = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = N
	*J(p.Add(a, v(u(e))+16)) = N
	*J(p.Add(a, v(u(e))+48)) = N
	*J(p.Add(a, v(u(e))+40)) = N
	U = 10841320
	*I(p.Add(a, v(u(e))+8)) = U
	*I(p.Add(a, v(u(e))+32)) = U
	V = e + 8
	Fn40055(m, t, V)
	a = m.M
	Fn37343(m, e+56, V)
	a = m.M
u:
	t = t + 44
	goto m
v:
	bL = Fn39775(m, c+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto d
	}
	goto e
a:
	bI = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn39775(m, c+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
r:
	Fn39767(m, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39814(m, c+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = c + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	aU = *I(p.Add(a, v(u(P))+16))
	aV = *I(p.Add(a, v(u(P))+12))
	n = aV
w:
	if n == aU {
		goto x
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+268)), 0, 1))))
	if aW != 1 {
		goto y
	}
	Y = 28
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*Y)), 25, 1))) = b(Z)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aX*Y)), 25, 1))) = b(Z)
z:
	n = n + 280
	goto w
t:
	k = k + 44
	goto q
x:
	ac = c + 64
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	a0 = *I(p.Add(a, v(u(ac))+12))
	x = a0
A:
	if x == aZ {
		goto B
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+268)), 0, 1))))
	if a1 != 0 {
		goto C
	}
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x+36)), 0, 1))) = b(a2)
C:
	x = x + 280
	goto A
y:
	aa = 28
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+X*aa)), 26, 1))) = b(ab)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+aY*aa)), 26, 1))) = b(ab)
	goto z
B:
	Fn39771(m, c+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = c + 64
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 29, 1))))
	if a4 != 1 {
		goto f
	}
	a5 = *I(p.Add(a, v(u(C))+16))
	a6 = *I(p.Add(a, v(u(C))+12))
	r = a6
D:
	if r == a5 {
		goto f
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 268, 1))))
	if a7 != 1 {
		goto g
	}
	a8 = *I(p.Add(a, u(C)))
	a9 = *I(p.Add(a, v(u(r))+264))
	E = 0
E:
	if E == 224 {
		goto g
	}
	F = r + E
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F+100)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F+104)), 0, 4)))
	if ad == -1 {
		goto F
	}
	ae = ad
G:
	if ae != a9 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F+60)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+bb*240)), 46, 1))))
	if bc != 1 {
		goto h
	}
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+108)), 0, 1))) = b(bd)
h:
	E = E + 112
	goto E
H:
	Fn39772(m, c+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *D(p.Add(a, u(l2)))
	if base.F64_lt(an, d(0)) != 0 {
		ao = an
		goto i
	}
	G = c + 64
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	bg = *I(p.Add(a, v(u(G))+32))
	o = bg
I:
	if o != bf {
		goto J
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	bi = *I(p.Add(a, v(u(G))+68))
	y = bi
K:
	if y == bh {
		goto L
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	Fn31897(m, bn, bo)
	a = m.M
	y = y + 24
	goto K
f:
	goto H
g:
	r = r + 280
	goto D
F:
	ae = ba
	goto G
i:
	if base.F64_lt(ao, d(0)) == 0 {
		goto j
	}
	K = c + 64
	bp = m.G0
	q = bp - 16
	m.G0 = q
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4)))
	br = *I(p.Add(a, v(u(K))+32))
	g = br
M:
	if g == bq {
		goto N
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 26, 1))))
	if bs != 0 {
		goto b
	}
	bt = i(*B(p.Add(a, v(u(g))+25)))
	if bt&1 != 0 {
		goto b
	}
	bu = *I(p.Add(a, v(u(g))+8))
	Q = *I(p.Add(a, v(u(g))+4))
	if bu == Q {
		goto b
	}
	bW = Fn39883(m, g)
	a = m.M
	if base.F64_lt(bW, d(0)) == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	bv = *I(p.Add(a, v(u(K))+44))
	f = bv
	l = 0
O:
	if f == af {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if bw == bx {
		s = l
		goto c
	}
	by = Fn31858(m, Q, f+16)
	a = m.M
	if by == 0 {
		s = l
		goto c
	}
	ag = *I(p.Add(a, v(u(f))+4))
	ah = *I(p.Add(a, u(f)))
	bz = base.I32_div_s(ag-ah, i(24))
	if u(bz) < 4 {
		s = l
		goto c
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))) = b(ai)
	*I(p.Add(a, v(u(q))+8)) = ai
	R = ah
P:
	S = R + 24
	if S == ag {
		goto Q
	}
	bA = Fn30696(m, Q, R, S, q+8)
	a = m.M
	if bA != 0 {
		R = S
		goto P
	}
Q:
	bB = i(*B(p.Add(a, v(u(q))+12)))
	if bB != 0 {
		goto R
	}
	bC = *I(p.Add(a, v(u(q))+8))
	if bC == 0 {
		s = l
		goto c
	}
R:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 1))))
	if bD != 1 {
		goto S
	}
	s = l + -1
c:
	f = f + 80
	l = s
	goto O
L:
	bV = *D(p.Add(a, u(l2)))
	ao = bV
	goto i
J:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+26)), 0, 1))))
	if bj != 0 {
		goto l
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+25)), 0, 1))))
	if bk&1 != 0 {
		goto l
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	Fn31897(m, bl, bm)
	a = m.M
l:
	o = o + 28
	goto I
j:
	bG = Fn39774(m, c+64, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto v
N:
	m.G0 = q + 16
	goto j
b:
	g = g + 28
	goto M
k:
	if f != af {
		goto b
	}
	if 0 < l {
		goto b
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))) = b(bF)
	goto b
S:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 77, 1))))
	if bE != 1 {
		goto k
	}
	s = l + 1
	goto c
}
func Fn40932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, c, x, e, h, W, X, Y, Z, aa, y, z, A, ab, C, ac i
	var k, ad, E, ae, f, l, af, n, F, ag, G, ah, H, K, ai, o i
	var L, aj, ak, al, N, am, g, q, r, s, t, w, O, an, ao, ap i
	var aq, P, Q, ar, as, R, S, at, T i
	var au, av, aw j
	var ax, ay, az, aA, U d
	_ = af
	V = m.G0
	c = V - 160
	m.G0 = c
	base.MemoryCopy(m, c+104, l0, i(56))
	base.MemoryCopy(m, c+8, l1, i(56))
	x = 0
	e = x
	h = x
c:
	W = Fn40749(m, c+104, c+8)
	a = m.M
	if W^1 == 0 {
		goto d
	}
	Fn40747(m, c+104)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = e + 1
	h = h + 72
	goto c
d:
	if e != 0 {
		goto e
	}
	T = 0
f:
	m.G0 = c + 160
	return T
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
	*J(p.Add(a, v(u(c))+88)) = 0
	if u(e) < 29826162 {
		goto g
	}
	Fn40532(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = *I(p.Add(a, v(u(c))+40))
	R = c + 88
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if S == 0 {
		goto i
	}
	at = *I(p.Add(a, u(R)))
	Fn9018(m, at, S*72)
	a = m.M
i:
	T = as
	goto f
a:
	aq = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = c + 88
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		goto j
	}
	ar = *I(p.Add(a, u(P)))
	Fn9018(m, ar, Q*72)
	a = m.M
j:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto b
g:
	Z = Fn9012(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = e
	y = 0
	*I(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, v(u(c))+96)) = e
	*I(p.Add(a, v(u(c))+88)) = Z
	*I(p.Add(a, v(u(c))+12)) = c + 88
	z = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == y {
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, A, ab*72)
	a = m.M
k:
	C = 8
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l4+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = au
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))) = b(ac)
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(c))+136)) = av
	k = l0 + C
l:
	ad = Fn40749(m, l0, l1)
	a = m.M
	if ad^1 == 0 {
		goto m
	}
	E = c + 80
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	f = *I(p.Add(a, u(k)))
	l = *I(p.Add(a, v(u(k))+8))
	af = base.B2i32(f == l)
	if f == l {
		goto n
	}
	n = f
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = n
	if f == l {
		goto p
	}
	F = l0 + 12
q:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ag&1 != 0 {
		goto r
	}
	G = 24
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = n + G
	Fn40789(m, c+104, c+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+84))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	K = *I(p.Add(a, v(u(c))+80))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	U = d(0.5)
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(base.F64_add(az, aA), U)
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(base.F64_add(ay, ax), U)
	base.MemoryCopy(m, c+24, l0, i(56))
	ai = *I(p.Add(a, v(u(c))+88))
	o = *I(p.Add(a, v(u(c))+92))
	L = ai + o*72
	aj = *I(p.Add(a, v(u(c))+96))
	if o == aj {
		goto t
	}
	base.MemoryCopy(m, L, c+8, i(72))
	*I(p.Add(a, v(u(c))+92)) = o + 1
u:
	Fn40747(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto l
m:
	N = c + 80
	am = *I(p.Add(a, u(l2)))
	q = 8
	s = 0
	w = 1
	g = q
	r = s
	t = w
v:
	if u(am) <= u(g) {
		goto w
	}
	q = g << 3
	s = r + 1
	w = g
	g = q
	r = s
	t = w
	goto v
n:
	n = ae
	goto o
p:
	F = l0 + 52
	goto q
r:
	G = 0
	goto s
t:
	Fn40938(m, c+100, c+88, L, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto u
x:
	O = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+4)) = O
	an = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, u(c))) = O + an*72
	ao = *I(p.Add(a, u(l2)))
	Fn40939(m, c+8, c+4, c, c+104, ao, c+80, l4, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = i(u(t) >> 2)
	goto x
}
func Fn41391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, b, Q, R, S, T, a1, a2, a3, a4, y, U, V, W, X, z i
	var a5, Y, e, f, a6, A, a7, a8, g, Z, aa, ab, a9, ac, ad, ae i
	var af, ba, ag, ah, h, ai, aj, ak, bb, bc, al, am, an, bd, be, bf i
	var bg, k, bh, ao, B, bi, bj, C, l, n, ap, aq, ar, bk, bl, as i
	var at, au, bm, bn, bo, bp, o, D, av, E, F, G, aw, ax, ay, az i
	var aA, aB, bq, d, H, q, br, K, bs, bt, r, aC, aD, aE, bu, aF i
	var aG, aH, aI, bv, aJ, aK, s, aL, aM, aN, bw, bx, aO, aP, aQ, by i
	var bz, bA, bB, t, aR, L, N, bC, aS, aT, O, c, aU, aV, aW, bD i
	var bE, aX, aY, bF, bG, bH, bI, w, bJ, x i
	var bK, bL, bM, bN, bO, bP, aZ, bQ, P, bR, bS j
	_, _ = a5, bq
	a0 = m.G0
	b = a0 - 192
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Q != R {
		goto i
	}
	y = 0
j:
	if l1 < 2 {
		goto a
	}
	U = i(u(l1+-2) >> 1)
	if U < y {
		goto a
	}
	V = b + 184
	W = 1
	X = y << (uint(W) % 32)
	z = X | W
	bK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bK
	a5 = Fn33034(m, V, z)
	a = m.M
	Y = X + 2
	if l1 <= Y {
		C = z
		goto f
	}
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, v(u(b))+16)) = bL
	e = *I(p.Add(a, v(u(b))+188))
	f = b + 16
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, u(f)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a8 = base.I32_div_s(a6-a7, i(168))
	g = a8 + 1
	if g < 1 {
		goto k
	}
	Z = 24
	aa = base.I32_div_u_s(g, Z)
	ab = A + aa<<2
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = a9 + (g-aa*Z)*168
	ah = ab
l:
	*I(p.Add(a, v(u(f))+4)) = ag
	*I(p.Add(a, u(f))) = ah
	h = *I(p.Add(a, v(u(b))+20))
	ai = 44
	aj = e + ai
	ak = h + ai
	bb = Fn29683(m, aj, ak)
	a = m.M
	if bb == 0 {
		goto m
	}
	k = 1
b:
	if k == 0 {
		C = z
		goto f
	}
	bh = *I(p.Add(a, v(u(b))+188))
	ao = bh + 168
	*I(p.Add(a, v(u(b))+188)) = ao
	B = *I(p.Add(a, v(u(b))+184))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ao-bi != 4032 {
		goto n
	}
	*I(p.Add(a, v(u(b))+184)) = B + 4
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	*I(p.Add(a, v(u(b))+188)) = bj
n:
	C = Y
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	n = *I(p.Add(a, v(u(l2))+4))
	ap = 44
	aq = l + ap
	ar = n + ap
	bk = Fn29683(m, aq, ar)
	a = m.M
	if bk == 0 {
		goto o
	}
	o = 1
c:
	if o != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l2))+4))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(D+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = bM
	*I(p.Add(a, v(u(b))+16)) = 10841392
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(b))+24)) = bN
	av = b + 40
	base.MemoryCopy(m, av, D+24, i(144))
	E = C
p:
	F = *I(p.Add(a, v(u(l2))+4))
	G = *I(p.Add(a, v(u(b))+188))
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = bO
	aw = 16
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(G+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+aw)), 0, 8))) = bP
	ax = 24
	base.MemoryCopy(m, F+ax, G+ax, i(144))
	aZ = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(l2))) = aZ
	if U < E {
		goto q
	}
	ay = b + 8
	az = 1
	aA = E << (uint(az) % 32)
	aB = aA | az
	bQ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = bQ
	bq = Fn33034(m, ay, aB)
	a = m.M
	P = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+184)) = P
	d = base.I32_wrap_i64(j(v(P) >> 32))
	H = aA + 2
	if l1 <= H {
		aT = d
		goto g
	}
	*J(p.Add(a, v(u(b))+8)) = P
	q = b + 8
	br = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, u(q)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bt = base.I32_div_s(br-bs, i(168))
	r = bt + 1
	if r < 1 {
		goto r
	}
	aC = 24
	aD = base.I32_div_u_s(r, aC)
	aE = K + aD<<2
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aJ = bu + (r-aD*aC)*168
	aK = aE
s:
	*I(p.Add(a, v(u(q))+4)) = aJ
	*I(p.Add(a, u(q))) = aK
	s = *I(p.Add(a, v(u(b))+12))
	aL = 44
	aM = d + aL
	aN = s + aL
	bw = Fn29683(m, aM, aN)
	a = m.M
	if bw == 0 {
		goto t
	}
	t = 1
d:
	aR = *I(p.Add(a, v(u(b))+188))
	if t == 0 {
		aT = aR
		goto g
	}
	L = aR + 168
	*I(p.Add(a, v(u(b))+188)) = L
	N = *I(p.Add(a, v(u(b))+184))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L-bC != 4032 {
		O = H
		c = L
		goto h
	}
	*I(p.Add(a, v(u(b))+184)) = N + 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(b))+188)) = aS
	O = H
	c = aS
h:
	aU = b + 16
	aV = c + 44
	aW = b + 60
	bD = Fn29683(m, aV, aW)
	a = m.M
	if bD == 0 {
		goto u
	}
	w = 1
e:
	if w == 0 {
		E = O
		goto p
	}
	bJ = *I(p.Add(a, v(u(l2))+4))
	x = bJ
v:
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = bS
	base.MemoryCopy(m, x+24, av, i(144))
a:
	m.G0 = b + 192
	return
i:
	S = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a2 = base.I32_div_s(Q-a1, i(168))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a4 = base.I32_div_s(R-a3, i(-168))
	y = i(u(S-T)>>2)*24 + a2 + a4
	goto j
k:
	ac = 23 - g
	ad = 24
	ae = base.I32_div_u_s(ac, ad)
	af = A - ae<<2
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = (ae*ad-ac)*168 + ba + 3864
	ah = af
	goto l
m:
	bc = Fn29684(m, aj, ak)
	a = m.M
	if bc == 0 {
		k = 0
		goto b
	}
	al = 64
	am = e + al
	an = h + al
	bd = Fn29687(m, am, an)
	a = m.M
	if bd == 0 {
		goto w
	}
	be = Fn29296(m, e, h)
	a = m.M
	if be != 0 {
		bf = Fn33038(m, 18368308, e, h)
		a = m.M
		k = bf
		goto b
	}
w:
	bg = Fn29606(m, am, an)
	a = m.M
	k = bg
	goto b
o:
	bl = Fn29684(m, aq, ar)
	a = m.M
	if bl == 0 {
		o = 0
		goto c
	}
	as = 64
	at = l + as
	au = n + as
	bm = Fn29687(m, at, au)
	a = m.M
	if bm == 0 {
		goto x
	}
	bn = Fn29296(m, l, n)
	a = m.M
	if bn != 0 {
		bo = Fn33038(m, 18368308, l, n)
		a = m.M
		o = bo
		goto c
	}
x:
	bp = Fn29606(m, at, au)
	a = m.M
	o = bp
	goto c
q:
	x = base.I32_wrap_i64(j(v(aZ) >> 32))
	goto v
g:
	O = aB
	c = aT
	goto h
r:
	aF = 23 - r
	aG = 24
	aH = base.I32_div_u_s(aF, aG)
	aI = K - aH<<2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = (aH*aG-aF)*168 + bv + 3864
	aK = aI
	goto s
t:
	bx = Fn29684(m, aM, aN)
	a = m.M
	if bx == 0 {
		t = 0
		goto d
	}
	aO = 64
	aP = d + aO
	aQ = s + aO
	by = Fn29687(m, aP, aQ)
	a = m.M
	if by == 0 {
		goto y
	}
	bz = Fn29296(m, d, s)
	a = m.M
	if bz != 0 {
		bA = Fn33038(m, 18368308, d, s)
		a = m.M
		t = bA
		goto d
	}
y:
	bB = Fn29606(m, aP, aQ)
	a = m.M
	t = bB
	goto d
u:
	bE = Fn29684(m, aV, aW)
	a = m.M
	if bE == 0 {
		w = 0
		goto e
	}
	aX = c + 64
	aY = b + 80
	bF = Fn29687(m, aX, aY)
	a = m.M
	if bF == 0 {
		goto z
	}
	bG = Fn29296(m, c, aU)
	a = m.M
	if bG != 0 {
		bH = Fn33038(m, 18368308, c, aU)
		a = m.M
		w = bH
		goto e
	}
z:
	bI = Fn29606(m, aX, aY)
	a = m.M
	w = bI
	goto e
}
func Fn42824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aY, aZ, a0, a1, a2, a3, a4, a5, aA, aB, am, a6, C, an, a7, a8 i
	var E, ao, a9, ba, F, ap, bb, bc, r, G, aC, bd, H, aq, be, bf i
	var K, ar, bg, bh, L, as, bi, bj, N, at, bk, bl, O, au, bm, bn i
	var P, av, bo, bp, Q, aw, bq i
	var c, f, b, aD, ax, br, aE, aF, aG, bs, aH, bt, aI, bu, S, T d
	var bv, bw, bx, by, l, bz, aJ, aK, aL, aM, bA, bB, bC, U, V, bD d
	var bE, bF, bG, s, bH, aN, bI, W, X, bJ, bK, bL, bM, n, o, q d
	var g, ay, h, aO, aP, bN, bO, aQ, aR, az, Y, bP, e, bQ, Z, aa d
	var bR, bS, bT, bU, t, bV, ab, ac, bW, bX, bY, bZ, w, aS, R, b0 d
	var ad, ae, b1, b2, b3, b4, x, b5, aT, b6, af, ag, b7, b8, b9, ca d
	var y, cb, ah, ai, cc, cd, ce, cf, z, aU, cg, B, ch, ci, cj, ck d
	var aj, cl, ak, al, cm, cn, co, cp, A, aV, aW d
	var aX j
	aY = base.AtomicLoad32_8u(m, i(0), i(18375920))
	if aY&1 != 0 {
		goto n
	}
	aZ = Fn8947(m, 18375920)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto j
	}
	if aZ == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375912, 8))) = 4605249457297304856
	Fn8949(m, 18375920)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto j
	}
n:
	a2 = base.AtomicLoad32_8u(m, i(0), i(18375936))
	if a2&1 != 0 {
		goto o
	}
	a3 = Fn8947(m, 18375936)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto j
	}
	if a3 == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375928, 8))) = 4609753056924675352
	Fn8949(m, 18375936)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto j
	}
o:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = base.F64_abs(c)
	*D(p.Add(a, u(l1))) = f
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	aD = base.F64_abs(b)
	if base.F64_gt(aD, d(1e-10)) != 0 {
		goto r
	}
	aA = 3
s:
	ax = *D(p.Add(a, base.MemoryEA(m, 0, 18375928, 8)))
	aB = base.F64_lt(base.F64_abs(base.F64_sub(aD, ax)), d(1e-10))
	if aB != 0 {
		goto t
	}
	am = aA
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = am
	br = *D(p.Add(a, v(u(l0))+24))
	if base.F64_eq(br, d(0)) != 0 {
		goto v
	}
	if aB == 0 {
		goto w
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(f, ax)), d(1e-10)) == 0 {
		goto x
	}
	aE = *D(p.Add(a, v(u(l0))+16))
	aF = d(1)
	aG = base.F64_add(aE, aF)
	bs = Fn9793(m, aG, aG)
	a = m.M
	aH = base.F64_sub(aF, aE)
	bt = Fn9793(m, aH, aH)
	a = m.M
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*D(p.Add(a, v(u(l1))+24)) = base.F64_div(base.F64_add(aI, aI), base.F64_sqrt(base.F64_mul(bs, bt)))
	return
j:
	return
r:
	aA = 2
	goto s
t:
	am = base.F64_lt(b, d(0)) ^ 1
	goto u
v:
	switch am {
	default:
	case 2:
		goto y
	case 3:
		goto p
	}
	if base.F64_ge(base.F64_abs(base.F64_sub(f, ax)), d(1e-10)) == 0 {
		goto z
	}
	cg = *D(p.Add(a, k[30]))
	B = base.F64_add(base.F64_mul(f, d(-0.5)), cg)
	bn = m.G0
	P = bn - 16
	m.G0 = P
	av = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(av) {
		goto A
	}
	if u(av) < 1044381696 {
		aj = B
		goto l
	}
	ch = Fn11988(m, B, d(0), 0)
	a = m.M
	aj = ch
l:
	m.G0 = P + 16
	bp = m.G0
	Q = bp - 16
	m.G0 = Q
	aw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aw) {
		goto B
	}
	if u(aw) < 1044816030 {
		A = d(1)
		goto a
	}
	cl = Fn11982(m, c, d(0))
	a = m.M
	A = cl
a:
	m.G0 = Q + 16
	aW = base.F64_div(A, aj)
C:
	*D(p.Add(a, v(u(l1))+24)) = aW
	return
w:
	ba = m.G0
	F = ba - 16
	m.G0 = F
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto D
	}
	if u(ap) < 1045430272 {
		n = b
		goto b
	}
	bI = Fn11985(m, b, d(0), 0)
	a = m.M
	n = bI
b:
	m.G0 = F + 16
	o = Fn42825(m, l0+72, n, l0+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto j
	}
	aX = base.I64_reinterpret_f64(o)
	r = base.I32_wrap_i64(j(v(aX)>>32)) & 2147483647
	if u(r) < 1141899264 {
		goto E
	}
	if base.F64_ne(o, o) != 0 {
		az = o
		goto m
	}
	Y = base.F64_copysign(d(1.5707963267948966), o)
q:
	bP = *D(p.Add(a, k[31]))
	e = base.F64_sub(base.F64_add(Y, Y), bP)
	bd = m.G0
	H = bd - 16
	m.G0 = H
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto F
	}
	if u(aq) < 1044816030 {
		t = d(1)
		goto c
	}
	bQ = Fn11982(m, e, d(0))
	a = m.M
	t = bQ
c:
	m.G0 = H + 16
	*D(p.Add(a, v(u(l1))+16)) = t
	bf = m.G0
	K = bf - 16
	m.G0 = K
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto G
	}
	if u(ar) < 1045430272 {
		w = e
		goto d
	}
	bV = Fn11985(m, e, d(0), 0)
	a = m.M
	w = bV
d:
	m.G0 = K + 16
	*D(p.Add(a, v(u(l1))+8)) = w
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	R = *D(p.Add(a, v(u(l0))+72))
	bh = m.G0
	L = bh - 16
	m.G0 = L
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(R))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto H
	}
	if u(as) < 1044816030 {
		x = d(1)
		goto e
	}
	b0 = Fn11982(m, R, d(0))
	a = m.M
	x = b0
e:
	m.G0 = L + 16
	b5 = *D(p.Add(a, v(u(l0))+16))
	aT = base.F64_mul(n, b5)
	*D(p.Add(a, v(u(l1))+24)) = base.F64_div(base.F64_mul(base.F64_add(aS, aS), x), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(aT, aT))))
	return
x:
	a6 = m.G0
	C = a6 - 16
	m.G0 = C
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto I
	}
	if u(an) < 1045430272 {
		l = f
		goto f
	}
	bu = Fn11985(m, f, d(0), 0)
	a = m.M
	l = bu
f:
	m.G0 = C + 16
	bz = *D(p.Add(a, u(l1)))
	aJ = d(1)
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	aL = base.F64_mul(l, aK)
	aM = d(0.5)
	bA = Fn9793(m, base.F64_div(base.F64_sub(aJ, aL), base.F64_add(aL, aJ)), base.F64_mul(aK, aM))
	a = m.M
	bB = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), bz), aM))
	a = m.M
	a8 = m.G0
	E = a8 - 16
	m.G0 = E
	ao = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ao) {
		goto J
	}
	if u(ao) < 1044816030 {
		s = d(1)
		goto g
	}
	bC = Fn11982(m, c, d(0))
	a = m.M
	s = bC
g:
	m.G0 = E + 16
	bH = *D(p.Add(a, v(u(l0))+16))
	aN = base.F64_mul(l, bH)
	*D(p.Add(a, v(u(l1))+24)) = base.F64_div(base.F64_div(s, base.F64_div(bB, bA)), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(aN, aN))))
	return
I:
	if !(u(an) < 2146435072) {
		l = base.F64_sub(f, f)
		goto f
	}
	a7 = Fn11984(m, f, C)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	T = *D(p.Add(a, u(C)))
	switch a7 & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	bv = Fn11985(m, T, S, 1)
	a = m.M
	l = bv
	goto f
M:
	by = Fn11982(m, T, S)
	a = m.M
	l = base.F64_neg(by)
	goto f
L:
	bx = Fn11985(m, T, S, 1)
	a = m.M
	l = base.F64_neg(bx)
	goto f
K:
	bw = Fn11982(m, T, S)
	a = m.M
	l = bw
	goto f
J:
	if !(u(ao) < 2146435072) {
		s = base.F64_sub(c, c)
		goto g
	}
	a9 = Fn11984(m, c, E)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	V = *D(p.Add(a, u(E)))
	switch a9 & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bD = Fn11982(m, V, U)
	a = m.M
	s = bD
	goto g
P:
	bG = Fn11985(m, V, U, 1)
	a = m.M
	s = bG
	goto g
O:
	bF = Fn11982(m, V, U)
	a = m.M
	s = base.F64_neg(bF)
	goto g
N:
	bE = Fn11985(m, V, U, 1)
	a = m.M
	s = base.F64_neg(bE)
	goto g
D:
	if !(u(ap) < 2146435072) {
		n = base.F64_sub(b, b)
		goto b
	}
	bb = Fn11984(m, b, F)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	X = *D(p.Add(a, u(F)))
	switch bb & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	bJ = Fn11985(m, X, W, 1)
	a = m.M
	n = bJ
	goto b
S:
	bM = Fn11982(m, X, W)
	a = m.M
	n = base.F64_neg(bM)
	goto b
R:
	bL = Fn11985(m, X, W, 1)
	a = m.M
	n = base.F64_neg(bL)
	goto b
Q:
	bK = Fn11982(m, X, W)
	a = m.M
	n = bK
	goto b
m:
	Y = az
	goto q
E:
	if 1071382527 < u(r) {
		goto T
	}
	if 1044381696 <= u(r) {
		g = o
		G = -1
		goto k
	}
	az = o
	goto m
k:
	ay = base.F64_mul(g, g)
	h = base.F64_mul(ay, ay)
	aO = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aP = base.F64_mul(ay, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(r) {
		goto U
	}
	Y = base.F64_sub(g, base.F64_mul(g, base.F64_add(aO, aP)))
	goto q
T:
	q = base.F64_abs(o)
	if 1072889855 < u(r) {
		goto V
	}
	if 1072037887 < u(r) {
		goto W
	}
	g = base.F64_div(base.F64_add(base.F64_add(q, q), d(-1)), base.F64_add(q, d(2)))
	G = 0
	goto k
V:
	if 1073971199 < u(r) {
		goto X
	}
	g = base.F64_div(base.F64_add(q, d(-1.5)), base.F64_add(base.F64_mul(q, d(1.5)), d(1)))
	G = 2
	goto k
W:
	g = base.F64_div(base.F64_add(q, d(-1)), base.F64_add(q, d(1)))
	G = 1
	goto k
X:
	g = base.F64_div(d(-1), q)
	G = 3
	goto k
U:
	aC = G << 3
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 9826080, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 9826112, 8)))
	aQ = base.F64_sub(bN, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(aO, aP)), bO), g))
	if aX < 0 {
		goto Y
	}
	aR = aQ
Z:
	az = aR
	goto m
Y:
	aR = base.F64_neg(aQ)
	goto Z
F:
	if !(u(aq) < 2146435072) {
		t = base.F64_sub(e, e)
		goto c
	}
	be = Fn11984(m, e, H)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	aa = *D(p.Add(a, u(H)))
	switch be & 3 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	bR = Fn11982(m, aa, Z)
	a = m.M
	t = bR
	goto c
ac:
	bU = Fn11985(m, aa, Z, 1)
	a = m.M
	t = bU
	goto c
ab:
	bT = Fn11982(m, aa, Z)
	a = m.M
	t = base.F64_neg(bT)
	goto c
aa:
	bS = Fn11985(m, aa, Z, 1)
	a = m.M
	t = base.F64_neg(bS)
	goto c
G:
	if !(u(ar) < 2146435072) {
		w = base.F64_sub(e, e)
		goto d
	}
	bg = Fn11984(m, e, K)
	a = m.M
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ac = *D(p.Add(a, u(K)))
	switch bg & 3 {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	}
	bW = Fn11985(m, ac, ab, 1)
	a = m.M
	w = bW
	goto d
af:
	bZ = Fn11982(m, ac, ab)
	a = m.M
	w = base.F64_neg(bZ)
	goto d
ae:
	bY = Fn11985(m, ac, ab, 1)
	a = m.M
	w = base.F64_neg(bY)
	goto d
ad:
	bX = Fn11982(m, ac, ab)
	a = m.M
	w = bX
	goto d
H:
	if !(u(as) < 2146435072) {
		x = base.F64_sub(R, R)
		goto e
	}
	bi = Fn11984(m, R, L)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ae = *D(p.Add(a, u(L)))
	switch bi & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	b1 = Fn11982(m, ae, ad)
	a = m.M
	x = b1
	goto e
ai:
	b4 = Fn11985(m, ae, ad, 1)
	a = m.M
	x = b4
	goto e
ah:
	b3 = Fn11982(m, ae, ad)
	a = m.M
	x = base.F64_neg(b3)
	goto e
ag:
	b2 = Fn11985(m, ae, ad, 1)
	a = m.M
	x = base.F64_neg(b2)
	goto e
p:
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*D(p.Add(a, v(u(l1))+24)) = base.F64_add(aU, aU)
	return
y:
	bj = m.G0
	N = bj - 16
	m.G0 = N
	at = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(at) {
		goto aj
	}
	if u(at) < 1044816030 {
		y = d(1)
		goto h
	}
	b6 = Fn11982(m, b, d(0))
	a = m.M
	y = b6
h:
	m.G0 = N + 16
	*D(p.Add(a, v(u(l1))+16)) = y
	bl = m.G0
	O = bl - 16
	m.G0 = O
	au = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(au) {
		goto ak
	}
	if u(au) < 1045430272 {
		z = b
		goto i
	}
	cb = Fn11985(m, b, d(0), 0)
	a = m.M
	z = cb
i:
	m.G0 = O + 16
	*D(p.Add(a, v(u(l1))+8)) = z
	goto p
aj:
	if !(u(at) < 2146435072) {
		y = base.F64_sub(b, b)
		goto h
	}
	bk = Fn11984(m, b, N)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ag = *D(p.Add(a, u(N)))
	switch bk & 3 {
	default:
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	}
	b7 = Fn11982(m, ag, af)
	a = m.M
	y = b7
	goto h
an:
	ca = Fn11985(m, ag, af, 1)
	a = m.M
	y = ca
	goto h
am:
	b9 = Fn11982(m, ag, af)
	a = m.M
	y = base.F64_neg(b9)
	goto h
al:
	b8 = Fn11985(m, ag, af, 1)
	a = m.M
	y = base.F64_neg(b8)
	goto h
ak:
	if !(u(au) < 2146435072) {
		z = base.F64_sub(b, b)
		goto i
	}
	bm = Fn11984(m, b, O)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	ai = *D(p.Add(a, u(O)))
	switch bm & 3 {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	}
	cc = Fn11985(m, ai, ah, 1)
	a = m.M
	z = cc
	goto i
aq:
	cf = Fn11982(m, ai, ah)
	a = m.M
	z = base.F64_neg(cf)
	goto i
ap:
	ce = Fn11985(m, ai, ah, 1)
	a = m.M
	z = base.F64_neg(ce)
	goto i
ao:
	cd = Fn11982(m, ai, ah)
	a = m.M
	z = cd
	goto i
z:
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	aW = base.F64_add(aV, aV)
	goto C
A:
	if !(u(av) < 2146435072) {
		aj = base.F64_sub(B, B)
		goto l
	}
	bo = Fn11984(m, B, P)
	a = m.M
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ck = Fn11988(m, ci, cj, bo&1)
	a = m.M
	aj = ck
	goto l
B:
	if !(u(aw) < 2146435072) {
		A = base.F64_sub(c, c)
		goto a
	}
	bq = Fn11984(m, c, Q)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	al = *D(p.Add(a, u(Q)))
	switch bq & 3 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	}
	cm = Fn11982(m, al, ak)
	a = m.M
	A = cm
	goto a
at:
	cp = Fn11985(m, al, ak, 1)
	a = m.M
	A = cp
	goto a
as:
	co = Fn11982(m, al, ak)
	a = m.M
	A = base.F64_neg(co)
	goto a
ar:
	cn = Fn11985(m, al, ak, 1)
	a = m.M
	A = base.F64_neg(cn)
	goto a
}
func Fn42850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aX, r, aY, ah, ay, az, T, C, U, aZ, E, ai, a0, a1, F, aj i
	var a2, G, ak, aA, aB, V, H, W, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, K, al, bc, am, bd, L, an, be, y, N, aC, X, bf, bg, bh i
	var bi, bj i
	var bk, aD, aE, bl, ao, b, O, bm, bn, bo, P, bp, ap, c, bq, f d
	var br, Y, Z, bs, bt, bu, bv, s, bw, aa, ab, bx, by, bz, bA, o d
	var bB, h, k, aF, e, aG, A, aH, aI, Q, aJ, aq, aK, aL, ac, q d
	var bC, bD, R, bE, bF, bG, S, bH, ar, g, bI, aM, bJ, bK, bL, bM d
	var aN, bN, B, bO, bP, bQ, bR, ad, bS, bT, t, aO, bU, ae, af, bV d
	var bW, bX, bY, z, aP, bZ, w, x, l, as, n, aQ, aR, b0, b1, aS d
	var aT, at, ag, au d
	var aU, av, aw, aV, ax, aW, b2 j
	_, _ = bi, bj
	aX = m.G0
	r = aX - 32
	m.G0 = r
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	aE = base.F64_div(bk, aD)
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ao = base.F64_div(bl, aD)
	b = Fn33775(m, aE, ao)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	if base.F64_eq(b, d(0)) != 0 {
		goto q
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	if base.F64_eq(O, O)&base.F64_eq(b, b) != 0 {
		goto r
	}
	c = base.F64_add(b, O)
a:
	bq = *D(p.Add(a, v(u(l0))+312))
	f = base.F64_add(c, c)
	aZ = m.G0
	E = aZ - 16
	m.G0 = E
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto s
	}
	if u(ai) < 1044816030 {
		s = d(1)
		goto d
	}
	br = Fn11982(m, f, d(0))
	a = m.M
	s = br
d:
	m.G0 = E + 16
	a1 = m.G0
	F = a1 - 16
	m.G0 = F
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto t
	}
	if u(aj) < 1045430272 {
		o = f
		goto e
	}
	bw = Fn11985(m, f, d(0), 0)
	a = m.M
	o = bw
e:
	m.G0 = F + 16
	bB = *D(p.Add(a, v(u(l0))+304))
	h = base.F64_add(base.F64_mul(s, bq), base.F64_div(base.F64_mul(bB, base.F64_mul(ao, o)), b))
	aw = base.I64_reinterpret_f64(h)
	G = base.I32_wrap_i64(j(v(aw)>>32)) & 2147483647
	if u(G) < 1072693248 {
		goto u
	}
	if G+-1072693248|base.I32_wrap_i64(aw) != 0 {
		goto v
	}
	ac = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ac
	q = base.F64_mul(aE, o)
	bC = *D(p.Add(a, v(u(l0))+304))
	bD = *D(p.Add(a, v(u(l0))+312))
	R = base.F64_sub(base.F64_mul(s, base.F64_mul(b, bC)), base.F64_mul(o, base.F64_mul(ao, bD)))
	if base.F64_eq(R, R)&base.F64_eq(q, q) != 0 {
		goto w
	}
	g = base.F64_add(q, R)
b:
	aM = g
x:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aM
	a3 = base.AtomicLoad32_8u(m, i(0), i(18376096))
	if a3&1 != 0 {
		goto k
	}
	a4 = Fn8947(m, 18376096)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	if a4 == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376088, 8))) = 4605249457297304856
	Fn8949(m, 18376096)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
k:
	a7 = base.AtomicLoad32_8u(m, i(0), i(18376112))
	if a7&1 != 0 {
		goto l
	}
	a8 = Fn8947(m, 18376112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if a8 == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376104, 8))) = 4609753056924675352
	Fn8949(m, 18376112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
l:
	bJ = *D(p.Add(a, u(l4)))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	*D(p.Add(a, u(l4))) = base.F64_div(bJ, bK)
	bL = *D(p.Add(a, v(u(l0))+328))
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	aN = *D(p.Add(a, u(l5)))
	bN = *D(p.Add(a, base.MemoryEA(m, 0, 18376088, 8)))
	B = base.F64_add(base.F64_mul(aN, d(0.5)), bN)
	bb = m.G0
	K = bb - 16
	m.G0 = K
	al = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(al) {
		goto y
	}
	if u(al) < 1044381696 {
		ad = B
		goto i
	}
	bO = Fn11988(m, B, d(0), 0)
	a = m.M
	ad = bO
i:
	m.G0 = K + 16
	bS = *D(p.Add(a, base.MemoryEA(m, 0, 18376104, 8)))
	bT = Fn9793(m, base.F64_div(ad, bM), base.F64_div(d(1), bL))
	a = m.M
	am = -20
	t = aN
z:
	if am == 0 {
		goto A
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	bd = m.G0
	L = bd - 16
	m.G0 = L
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto B
	}
	if u(an) < 1045430272 {
		z = t
		goto f
	}
	bU = Fn11985(m, t, d(0), 0)
	a = m.M
	z = bU
f:
	m.G0 = L + 16
	aP = base.F64_mul(aO, z)
	bZ = Fn9793(m, base.F64_div(base.F64_sub(d(1), aP), base.F64_add(aP, d(1))), base.F64_mul(aO, d(-0.5)))
	a = m.M
	w = base.F64_mul(bT, bZ)
	aW = base.I64_reinterpret_f64(w)
	y = base.I32_wrap_i64(j(v(aW)>>32)) & 2147483647
	if u(y) < 1141899264 {
		goto C
	}
	if base.F64_ne(w, w) != 0 {
		at = w
		goto j
	}
	ag = base.F64_copysign(d(1.5707963267948966), w)
m:
	au = base.F64_add(base.F64_add(ag, ag), base.F64_neg(bS))
	if base.F64_lt(base.F64_abs(base.F64_sub(au, t)), d(1e-14)) != 0 {
		goto D
	}
	*D(p.Add(a, u(l5))) = au
	am = am + 1
	t = au
	goto z
q:
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bI
	aM = d(0)
	goto x
c:
	return
r:
	aU = base.I64_reinterpret_f64(O)
	ah = base.I32_wrap_i64(j(v(aU) >> 32))
	ay = base.I32_wrap_i64(aU)
	if ah+-1072693248|ay == 0 {
		bm = Fn11980(m, b)
		a = m.M
		c = bm
		goto a
	}
	az = i(u(ah)>>30) & 2
	av = base.I64_reinterpret_f64(b)
	T = az | base.I32_wrap_i64(j(v(av)>>63))
	C = base.I32_wrap_i64(j(v(av)>>32)) & 2147483647
	if C|base.I32_wrap_i64(av) != 0 {
		goto E
	}
	switch T {
	default:
		ap = b
	case 2:
		goto F
	case 3:
		goto G
	}
n:
	c = ap
	goto a
E:
	U = ah & 2147483647
	if U|ay != 0 {
		goto H
	}
	c = base.F64_copysign(d(1.5707963267948966), b)
	goto a
G:
	c = d(-3.141592653589793)
	goto a
F:
	c = d(3.141592653589793)
	goto a
H:
	if U != 2146435072 {
		goto I
	}
	if C == 2146435072 {
		bn = *D(p.Add(a, base.MemoryEA(m, v(u(T<<3)), 9826144, 8)))
		c = bn
		goto a
	}
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(T<<3)), 9826176, 8)))
	ap = bp
	goto n
I:
	if C == 2146435072 {
		goto J
	}
	if u(C) <= u(U+67108864) {
		goto K
	}
J:
	c = base.F64_copysign(d(1.5707963267948966), b)
	goto a
K:
	if az == 0 {
		goto L
	}
	if u(C+67108864) < u(U) {
		P = d(0)
		goto M
	}
L:
	bo = Fn11980(m, base.F64_abs(base.F64_div(b, O)))
	a = m.M
	P = bo
M:
	switch T {
	default:
		ap = P
		goto n
	case 1:
		goto N
	case 2:
		goto O
	case 3:
	}
	c = base.F64_add(base.F64_add(P, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
O:
	c = base.F64_sub(d(3.141592653589793), base.F64_add(P, d(-1.2246467991473532e-16)))
	goto a
N:
	c = base.F64_neg(P)
	goto a
s:
	if !(u(ai) < 2146435072) {
		s = base.F64_sub(f, f)
		goto d
	}
	a0 = Fn11984(m, f, E)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	Z = *D(p.Add(a, u(E)))
	switch a0 & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	bs = Fn11982(m, Z, Y)
	a = m.M
	s = bs
	goto d
R:
	bv = Fn11985(m, Z, Y, 1)
	a = m.M
	s = bv
	goto d
Q:
	bu = Fn11982(m, Z, Y)
	a = m.M
	s = base.F64_neg(bu)
	goto d
P:
	bt = Fn11985(m, Z, Y, 1)
	a = m.M
	s = base.F64_neg(bt)
	goto d
t:
	if !(u(aj) < 2146435072) {
		o = base.F64_sub(f, f)
		goto e
	}
	a2 = Fn11984(m, f, F)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ab = *D(p.Add(a, u(F)))
	switch a2 & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	bx = Fn11985(m, ab, aa, 1)
	a = m.M
	o = bx
	goto e
U:
	bA = Fn11982(m, ab, aa)
	a = m.M
	o = base.F64_neg(bA)
	goto e
T:
	bz = Fn11985(m, ab, aa, 1)
	a = m.M
	o = base.F64_neg(bz)
	goto e
S:
	by = Fn11982(m, ab, aa)
	a = m.M
	o = by
	goto e
u:
	if 1071644671 < u(G) {
		goto V
	}
	if u(G+-1048576) < 1044381696 {
		aL = h
		goto o
	}
	k = base.F64_mul(h, h)
	ac = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto h
v:
	ac = base.F64_div(d(0), base.F64_sub(h, h))
	goto h
o:
	ac = aL
	goto h
V:
	aF = d(1)
	e = base.F64_mul(base.F64_sub(aF, base.F64_abs(h)), d(0.5))
	aG = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aF))
	A = base.F64_sqrt(e)
	if u(G) < 1072640819 {
		goto W
	}
	aH = base.F64_add(base.F64_mul(A, aG), A)
	aq = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aH, aH), d(-6.123233995736766e-17)))
X:
	if aw < 0 {
		goto Y
	}
	aK = aq
Z:
	aL = aK
	goto o
W:
	aI = d(0.7853981633974483)
	Q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(A) & -4294967296)
	aJ = base.F64_div(base.F64_sub(e, base.F64_mul(Q, Q)), base.F64_add(A, Q))
	aq = base.F64_add(base.F64_sub(base.F64_sub(aI, base.F64_add(Q, Q)), base.F64_sub(base.F64_mul(base.F64_add(A, A), aG), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aJ, aJ)))), aI)
	goto X
Y:
	aK = base.F64_neg(aq)
	goto Z
w:
	aV = base.I64_reinterpret_f64(R)
	ak = base.I32_wrap_i64(j(v(aV) >> 32))
	aA = base.I32_wrap_i64(aV)
	if ak+-1072693248|aA == 0 {
		bE = Fn11980(m, q)
		a = m.M
		g = bE
		goto b
	}
	aB = i(u(ak)>>30) & 2
	ax = base.I64_reinterpret_f64(q)
	V = aB | base.I32_wrap_i64(j(v(ax)>>63))
	H = base.I32_wrap_i64(j(v(ax)>>32)) & 2147483647
	if H|base.I32_wrap_i64(ax) != 0 {
		goto aa
	}
	switch V {
	default:
		ar = q
	case 2:
		goto ab
	case 3:
		goto ac
	}
p:
	g = ar
	goto b
aa:
	W = ak & 2147483647
	if W|aA != 0 {
		goto ad
	}
	g = base.F64_copysign(d(1.5707963267948966), q)
	goto b
ac:
	g = d(-3.141592653589793)
	goto b
ab:
	g = d(3.141592653589793)
	goto b
ad:
	if W != 2146435072 {
		goto ae
	}
	if H == 2146435072 {
		bF = *D(p.Add(a, base.MemoryEA(m, v(u(V<<3)), 9826144, 8)))
		g = bF
		goto b
	}
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(V<<3)), 9826176, 8)))
	ar = bH
	goto p
ae:
	if H == 2146435072 {
		goto af
	}
	if u(H) <= u(W+67108864) {
		goto ag
	}
af:
	g = base.F64_copysign(d(1.5707963267948966), q)
	goto b
ag:
	if aB == 0 {
		goto ah
	}
	if u(H+67108864) < u(W) {
		S = d(0)
		goto ai
	}
ah:
	bG = Fn11980(m, base.F64_abs(base.F64_div(q, R)))
	a = m.M
	S = bG
ai:
	switch V {
	default:
		ar = S
		goto p
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
	}
	g = base.F64_add(base.F64_add(S, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
ak:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(S, d(-1.2246467991473532e-16)))
	goto b
aj:
	g = base.F64_neg(S)
	goto b
y:
	if !(u(al) < 2146435072) {
		ad = base.F64_sub(B, B)
		goto i
	}
	bc = Fn11984(m, B, K)
	a = m.M
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	bR = Fn11988(m, bP, bQ, bc&1)
	a = m.M
	ad = bR
	goto i
al:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = r + 32
	return
A:
	X = Fn41819(m, r+16, -17)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = 356482285705
	*I(p.Add(a, v(u(r))+4)) = 560963
	*I(p.Add(a, u(r))) = 242854
	Fn41820(m, X, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto am
	}
	goto al
B:
	if !(u(an) < 2146435072) {
		z = base.F64_sub(t, t)
		goto f
	}
	be = Fn11984(m, t, L)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	af = *D(p.Add(a, u(L)))
	switch be & 3 {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	}
	bV = Fn11985(m, af, ae, 1)
	a = m.M
	z = bV
	goto f
ap:
	bY = Fn11982(m, af, ae)
	a = m.M
	z = base.F64_neg(bY)
	goto f
ao:
	bX = Fn11985(m, af, ae, 1)
	a = m.M
	z = base.F64_neg(bX)
	goto f
an:
	bW = Fn11982(m, af, ae)
	a = m.M
	z = bW
	goto f
j:
	ag = at
	goto m
C:
	if 1071382527 < u(y) {
		goto aq
	}
	if 1044381696 <= u(y) {
		l = w
		N = -1
		goto g
	}
	at = w
	goto j
g:
	as = base.F64_mul(l, l)
	n = base.F64_mul(as, as)
	aQ = base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aR = base.F64_mul(as, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(y) {
		goto ar
	}
	ag = base.F64_sub(l, base.F64_mul(l, base.F64_add(aQ, aR)))
	goto m
aq:
	x = base.F64_abs(w)
	if 1072889855 < u(y) {
		goto as
	}
	if 1072037887 < u(y) {
		goto at
	}
	l = base.F64_div(base.F64_add(base.F64_add(x, x), d(-1)), base.F64_add(x, d(2)))
	N = 0
	goto g
as:
	if 1073971199 < u(y) {
		goto au
	}
	l = base.F64_div(base.F64_add(x, d(-1.5)), base.F64_add(base.F64_mul(x, d(1.5)), d(1)))
	N = 2
	goto g
at:
	l = base.F64_div(base.F64_add(x, d(-1)), base.F64_add(x, d(1)))
	N = 1
	goto g
au:
	l = base.F64_div(d(-1), x)
	N = 3
	goto g
ar:
	aC = N << 3
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 9826080, 8)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 9826112, 8)))
	aS = base.F64_sub(b0, base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_add(aQ, aR)), b1), l))
	if aW < 0 {
		goto av
	}
	aT = aS
aw:
	at = aT
	goto j
av:
	aT = base.F64_neg(aS)
	goto aw
am:
	bh = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 10891920
	bi = Fn8971(m, X+8)
	a = m.M
	bj = Fn8959(m, X)
	a = m.M
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto c
}
func Fn42895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, y, am, an, ao, ap, aq, ar, o, P, as i
	var at, q, Q, au, z, av, aw, ax, ay, az, aA, r, R, aB, A, aC i
	var aD, aE, aF, aG, B i
	var h, T, s, aH, C, E, aI, aJ, aK, aL, k, aM, F, G, aN, aO d
	var aP, aQ, l, t, aR, U, aS, w, aT, H, K, aU, aV, aW, aX, n d
	var V, e, W, X, g, Y, f, Z, aa, ab, c, S, L, ac, ad, x d
	var N, aY, ae, af, aZ, a0 d
	var ag, a1, a2, a3, O j
	_, _, _, _, _, _ = ap, aq, ay, az, aF, aG
	ah = m.G0
	b = ah - 32
	m.G0 = b
	ai = base.AtomicLoad32_8u(m, i(0), i(18376128))
	if ai&1 != 0 {
		goto f
	}
	aj = Fn8947(m, 18376128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376120, 8))) = 4609753056924675352
	Fn8949(m, 18376128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, 0, 18376120, 8)))
	if base.F64_lt(h, base.F64_neg(T)) != 0 {
		goto j
	}
	if base.F64_gt(h, T) == 0 {
		goto k
	}
j:
	ag = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ag
	y = Fn41819(m, b+16, -14)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860907
	*I(p.Add(a, v(u(b))+4)) = 583108
	*I(p.Add(a, u(b))) = 246348
	Fn41820(m, y, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto l
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ar = m.G0
	o = ar - 16
	m.G0 = o
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto m
	}
	if u(P) < 1044816030 {
		k = d(1)
		goto b
	}
	aH = Fn11982(m, s, d(0))
	a = m.M
	k = aH
b:
	m.G0 = o + 16
	at = m.G0
	q = at - 16
	m.G0 = q
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto n
	}
	if u(Q) < 1045430272 {
		l = h
		goto c
	}
	aM = Fn11985(m, h, d(0), 0)
	a = m.M
	l = aM
c:
	m.G0 = q + 16
	t = base.F64_mul(k, l)
	if base.F64_le(base.F64_abs(base.F64_add(base.F64_abs(t), d(-1))), d(1e-10)) == 0 {
		goto o
	}
	z = Fn41819(m, b+16, -20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 395136991730
	*I(p.Add(a, v(u(b))+4)) = 583108
	*I(p.Add(a, u(b))) = 246348
	Fn41820(m, z, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
	goto g
l:
	ao = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10891920
	ap = Fn8971(m, y+8)
	a = m.M
	aq = Fn8959(m, y)
	a = m.M
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
o:
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	U = d(1)
	aS = Fn9283(m, base.F64_div(base.F64_add(t, U), base.F64_sub(U, t)))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aR, aS)
	w = *D(p.Add(a, u(l2)))
	aA = m.G0
	r = aA - 16
	m.G0 = r
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto q
	}
	if u(R) < 1044816030 {
		n = d(1)
		goto d
	}
	aT = Fn11982(m, w, d(0))
	a = m.M
	n = aT
d:
	m.G0 = r + 16
	V = d(1)
	e = base.F64_div(base.F64_mul(k, n), base.F64_sqrt(base.F64_sub(V, base.F64_mul(t, t))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	W = base.F64_abs(e)
	if base.F64_ge(W, V) == 0 {
		goto r
	}
	if base.F64_gt(base.F64_add(W, d(-1)), d(1e-10)) == 0 {
		N = d(0)
		goto h
	}
	A = Fn41819(m, b+16, -20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860922
	*I(p.Add(a, v(u(b))+4)) = 583108
	*I(p.Add(a, u(b))) = 246348
	Fn41820(m, A, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto s
	}
	goto g
m:
	if !(u(P) < 2146435072) {
		k = base.F64_sub(s, s)
		goto b
	}
	as = Fn11984(m, s, o)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	E = *D(p.Add(a, u(o)))
	switch as & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aI = Fn11982(m, E, C)
	a = m.M
	k = aI
	goto b
v:
	aL = Fn11985(m, E, C, 1)
	a = m.M
	k = aL
	goto b
u:
	aK = Fn11982(m, E, C)
	a = m.M
	k = base.F64_neg(aK)
	goto b
t:
	aJ = Fn11985(m, E, C, 1)
	a = m.M
	k = base.F64_neg(aJ)
	goto b
n:
	if !(u(Q) < 2146435072) {
		l = base.F64_sub(h, h)
		goto c
	}
	au = Fn11984(m, h, q)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	G = *D(p.Add(a, u(q)))
	switch au & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aN = Fn11985(m, G, F, 1)
	a = m.M
	l = aN
	goto c
y:
	aQ = Fn11982(m, G, F)
	a = m.M
	l = base.F64_neg(aQ)
	goto c
x:
	aP = Fn11985(m, G, F, 1)
	a = m.M
	l = base.F64_neg(aP)
	goto c
w:
	aO = Fn11982(m, G, F)
	a = m.M
	l = aO
	goto c
p:
	ax = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10891920
	ay = Fn8971(m, z+8)
	a = m.M
	az = Fn8959(m, z)
	a = m.M
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
q:
	if !(u(R) < 2146435072) {
		n = base.F64_sub(w, w)
		goto d
	}
	aB = Fn11984(m, w, r)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	K = *D(p.Add(a, u(r)))
	switch aB & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aU = Fn11982(m, K, H)
	a = m.M
	n = aU
	goto d
B:
	aX = Fn11985(m, K, H, 1)
	a = m.M
	n = aX
	goto d
A:
	aW = Fn11982(m, K, H)
	a = m.M
	n = base.F64_neg(aW)
	goto d
z:
	aV = Fn11985(m, K, H, 1)
	a = m.M
	n = base.F64_neg(aV)
	goto d
h:
	*D(p.Add(a, u(l5))) = N
	aY = *D(p.Add(a, u(l3)))
	if base.F64_lt(aY, d(0)) == 0 {
		af = N
		goto C
	}
	ae = base.F64_neg(N)
	*D(p.Add(a, u(l5))) = ae
	af = ae
C:
	aZ = *D(p.Add(a, v(u(l0))+296))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, u(l5))) = base.F64_mul(aZ, base.F64_sub(af, a0))
	m.G0 = b + 32
	return
r:
	O = base.I64_reinterpret_f64(e)
	B = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if u(B) < 1072693248 {
		goto D
	}
	if B+-1072693248|base.I32_wrap_i64(O) != 0 {
		goto E
	}
	if -1 < O {
		goto F
	}
	X = d(3.141592653589793)
G:
	x = X
e:
	N = x
	goto h
s:
	aE = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 10891920
	aF = Fn8971(m, A+8)
	a = m.M
	aG = Fn8959(m, A)
	a = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
D:
	if 1071644671 < u(B) {
		goto H
	}
	if u(B) < 1012924417 {
		ad = d(1.5707963267948966)
		goto i
	}
	g = base.F64_mul(e, e)
	x = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), e), d(1.5707963267948966))
	goto e
E:
	x = base.F64_div(d(0), base.F64_sub(e, e))
	goto e
F:
	X = d(0)
	goto G
i:
	x = ad
	goto e
H:
	if !(-1 < O) {
		Y = d(1)
		f = base.F64_mul(base.F64_add(e, Y), d(0.5))
		Z = base.F64_sqrt(f)
		aa = base.F64_sub(d(1.5707963267948966), base.F64_add(Z, base.F64_add(base.F64_mul(Z, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Y))), d(-6.123233995736766e-17))))
		x = base.F64_add(aa, aa)
		goto e
	}
	ab = d(1)
	c = base.F64_mul(base.F64_sub(ab, e), d(0.5))
	S = base.F64_sqrt(c)
	L = base.F64_reinterpret_i64(base.I64_reinterpret_f64(S) & -4294967296)
	ac = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ab)), S), base.F64_div(base.F64_sub(c, base.F64_mul(L, L)), base.F64_add(S, L))), L)
	ad = base.F64_add(ac, ac)
	goto i
}
func Fn43237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, N, O, k, s, P, t, w, Q, x, R, S, y, T, d i
	var U, h, V, W, X, Y, Z, aa, ab, ac, ad, ae, e, f, af, j i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, g, l, n, o, z, A i
	var aq, C, D, ar, as, at, E, au, av, F, G, H, aw, ax, ay, J i
	var az, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, K, aK, aL, aM i
	var aN, L, aO, aP i
	_, _, _, _ = U, af, aA, aP
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto n
	}
	k = 1
o:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	s = -4
	if u(s) < u(c+s) {
		goto p
	}
	if c != 4 {
		goto b
	}
	P = *I(p.Add(a, v(u(l2))+16))
	if P != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto q
	}
	x = 1
r:
	if x == 0 {
		goto b
	}
	Fn43250(m, l0, l1, l2, l3, l4, l5, l6, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if S != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	k = base.B2i32(N != O)
	goto o
b:
	return
p:
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = y
	T = *I(p.Add(a, u(l0)))
	switch T + -1 {
	case 0:
		goto s
	default:
		n = y
	case 2:
		goto t
	}
i:
	if c != 2 {
		goto u
	}
	o = n
v:
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, v(u(l0))+8))
	Fn29386(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto h
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))) = b(C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if D != C {
		goto w
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if ar != 0 {
		goto c
	}
	if o|base.B2i32(A != z) == 0 {
		goto j
	}
c:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(at)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto b
q:
	Q = Fn29698(m, t, w, l2+100)
	a = m.M
	x = Q
	goto r
h:
	return
u:
	switch c + -1 {
	case 0, 2:
		goto x
	default:
		goto a
	}
f:
	*I(p.Add(a, u(l0))) = 0
	n = l
	goto i
t:
	switch c + -2 {
	case 0:
		goto y
	case 1:
		goto b
	default:
		l = 0
		goto f
	}
s:
	d = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	h = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if V != W {
		e = h
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if X != Y {
		e = h
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if Z == aa {
		goto z
	}
	ab = Fn29699(m, l2+56)
	a = m.M
	if ab == 0 {
		e = h
		goto d
	}
	ac = *I(p.Add(a, v(u(d))+48))
	ad = *I(p.Add(a, v(u(l2))+48))
	if ac+1 != ad {
		e = h
		goto d
	}
z:
	ae = Fn29651(m, d, l2)
	a = m.M
	e = ae
d:
	if e == 0 {
		l = 0
		goto f
	}
	if c != 2 {
		n = 0
		goto i
	}
	*I(p.Add(a, u(l0))) = 0
	o = 1
	goto v
y:
	f = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	j = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if ag != ah {
		g = j
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if ai != aj {
		g = j
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if ak == al {
		goto A
	}
	am = Fn29699(m, l2+56)
	a = m.M
	if am == 0 {
		g = j
		goto e
	}
	an = *I(p.Add(a, v(u(f))+48))
	ao = *I(p.Add(a, v(u(l2))+48))
	if an+1 != ao {
		g = j
		goto e
	}
A:
	ap = Fn29651(m, f, l2)
	a = m.M
	g = ap
e:
	l = g
	goto f
j:
	if D == 1 {
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if as&1 != 0 {
		goto c
	}
	goto c
w:
	if o|base.B2i32(A != z) != 0 {
		goto c
	}
	goto j
x:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	au = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, v(u(l0))+12))
	if au != av {
		goto B
	}
	F = *I(p.Add(a, u(l0)))
	G = base.B2i32(F == 0)
	if F == 0 {
		q = G
		goto k
	}
	if E&1 != 0 {
		goto l
	}
	q = G
k:
	aF = *I(p.Add(a, v(u(l2))+16))
	if aF != 2 {
		goto C
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((aG+-58)&255) {
		goto a
	}
	aH = 48
	*B(p.Add(a, u(l1))) = b(aH)
	goto a
l:
	aw = *I(p.Add(a, v(u(l2))+32))
	ax = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, v(u(l0))+12))
	J = Fn29701(m, ax, ay, l2+100)
	a = m.M
	az = *I(p.Add(a, v(u(l0))+12))
	if J == az {
		goto m
	}
	aA = Fn29702(m, l0+8, J)
	a = m.M
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = *I(p.Add(a, v(u(l0))+12))
	if aB != aC {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = aw
m:
	aD = *I(p.Add(a, v(u(l2))+88))
	if aD == 2 {
		goto a
	}
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(aE)
	goto a
B:
	H = 0
	if E&1 == H {
		q = H
		goto k
	}
	goto l
C:
	aI = *I(p.Add(a, v(u(l2))+88))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	K = base.B2i32(u(aI+-1) < 2) & aJ
	if K != 0 {
		goto g
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if base.B2i32(u(aK+-1) < 2)&aL != 0 {
		goto g
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((aM+-58)&255) {
		goto g
	}
	aN = 48
	*B(p.Add(a, u(l1))) = b(aN)
g:
	if k == 0 {
		goto a
	}
	L = 1
	if q&(base.B2i32(c == 3)|(K^L)) != L {
		goto a
	}
	aO = *I(p.Add(a, v(u(l2))+88))
	if aO == 1 {
		goto a
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	goto a
}
func Fn44720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var S u
	a := m.M
	var T, c, V, w, W, g, x, y, h, X, z, Y, Z, j, A, aa i
	var C, D, k, E, F, ab, ac, ad, ae, G, af, ag, ah, ai, H, aj i
	var ak, al, l, n, am, an, J, ao, K, ap, d, aq, L, ar, as, at i
	var N, au, av, aw, O, ax, ay, P, o, az, Q, aA, aB, aC, aD, aE i
	var aF, q, aG, aH, aI, r, s, aJ, aK, aL, aM, e, aN, R, aO, aP i
	var aQ, aR, aS, f, aT, t i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ab, ac, ag, ak, an, ap, as, au, ay, aB, aD, aH, aK, aM, aP
	_, _ = aR, aT
	T = m.G0
	c = T - 32
	m.G0 = c
	Fn45219(m, l2+6848)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	Fn44718(m, l0, l2, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 11012412
	*I(p.Add(a, v(u(c))+24)) = 18758
	*I(p.Add(a, v(u(c))+20)) = l0
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = 10831568
	g = l0 + 16
	x = l1 << 4
	y = g + x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if X&15 != 0 {
		goto h
	}
	z = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Y == z {
		goto i
	}
h:
	Z = Fn9547(m, h, 0)
	a = m.M
i:
	j = l0 + x
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = l2
	C = j + 4
	D = w
	k = l2
j:
	E = D + 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 6272, 4)))
	if F != 0 {
		D = E
		k = F
		goto j
	}
	ab = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, C, i(8), 4))), base.Ui32(E)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = k + 6272
	ac = Fn28279(m, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	switch l1 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
k:
	H = base.B2i32(A == 0)
	aj = *I(p.Add(a, u(y)))
	ak = Fn9550(m, aj)
	a = m.M
	switch l1 {
	case 0, 4:
		J = H
		goto d
	default:
		K = H
	}
n:
	if l3 == 0 {
		goto o
	}
	ap = Fn9550(m, l3)
	a = m.M
o:
	if K != 0 {
		goto p
	}
	d = l0 + 240
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aq&15 != 0 {
		goto q
	}
	L = 0
	ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if ar == L {
		goto r
	}
q:
	as = Fn9547(m, d, 0)
	a = m.M
r:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1188, 1))))
	if at != 1 {
		f = d
		goto b
	}
	if l1 == 4 {
		goto s
	}
	N = 136
e:
	au = Fn9520(m, l0+N, d, 0)
	a = m.M
	av = i(*B(p.Add(a, v(u(l2))+1188)))
	if av != 0 {
		goto e
	}
	f = d
b:
	aT = Fn9550(m, f)
	a = m.M
	t = 0
f:
	m.G0 = c + 32
	return t
a:
	return 0
d:
	Fn45886(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = J
	goto n
c:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	an = Fn9550(m, am)
	a = m.M
	J = l
	goto d
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = base.B2i32(al == 0)
	n = l0 + 80
	goto c
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if ae == 0 {
		l = 1
		n = g
		goto c
	}
	G = 1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1188, 1))))
	if af != G {
		goto t
	}
u:
	ag = Fn9520(m, l0+84, l0+268, 0)
	a = m.M
	ah = i(*B(p.Add(a, v(u(l2))+1188)))
	if ah != 0 {
		goto u
	}
t:
	ai = 1
	*B(p.Add(a, v(u(l2))+1188)) = b(ai)
	l = G
	n = g
	goto c
p:
	if l4 == 0 {
		goto g
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if aw&15 != 0 {
		goto v
	}
	O = 0
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l4, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if ax == O {
		goto g
	}
v:
	ay = Fn9547(m, l4, 0)
	a = m.M
g:
	P = 1
	if l1 != 4 {
		t = P
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if az&15 != 0 {
		goto w
	}
	Q = 0
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if aA == Q {
		goto x
	}
w:
	aB = Fn9547(m, o, 0)
	a = m.M
x:
	aC = *I(p.Add(a, v(u(l0))+4))
	if aC == 0 {
		t = P
		goto f
	}
	aD = Fn9550(m, l4)
	a = m.M
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 1188, 1))) = b(aF)
	q = l0 + 84
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != 0 {
		goto y
	}
	aH = Fn9521(m, q, 1)
	a = m.M
z:
	aL = *I(p.Add(a, v(u(l0))+80))
	aM = Fn9550(m, aL)
	a = m.M
	e = l0 + 240
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aN&15 != 0 {
		goto A
	}
	R = 0
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(R), base.Ui32(i(10))))
	if aO == R {
		goto B
	}
A:
	aP = Fn9547(m, e, 0)
	a = m.M
B:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1188, 1))))
	if aQ != 1 {
		f = e
		goto b
	}
C:
	aR = Fn9520(m, l0+188, e, 0)
	a = m.M
	aS = i(*B(p.Add(a, v(u(l2))+1188)))
	if aS != 0 {
		goto C
	}
	f = e
	goto b
s:
	N = 188
	goto e
y:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if aI == 0 {
		goto D
	}
	r = l0 + 92
E:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(s), base.Ui32(s+1)))
	if s != aJ {
		goto E
	}
	aK = Fn9368(m, r, 1)
	a = m.M
D:
	goto z
}
func Fn45306(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, z, P, Q, R, S, T, A, U, c, V, W, g, C, X i
	var h, D, d, E, l, Y, Z, aa, ab, F, e, ac, n, o, ad, ae i
	var q, G, f, H, r, K, s, af, t, w, ag, x, y, ah, ai, aj i
	var ak, al, am, L, an, ao, ap, aq, ar, as, at, N, au, av, aw, ax i
	var ay i
	var az, aA j
	_, _, _, _, _, _ = Q, ah, ak, ap, as, aw
	O = m.G0
	b = O - 32
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = z
	P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, 275229, b+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+24))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	A = m.T0[T].(func(*base.Module, i, i) i)(m, 274781, 11015640)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if A == 0 {
		goto d
	}
	c = Fn9626(m, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 0
	C = Fn64572(m, W, 65536, g, g)
	a = m.M
	if C == g {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
h:
	X = *I(p.Add(a, u(c)))
	h = 0
	D = Fn64572(m, X, 2, h, h)
	a = m.M
	if D == h {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 13787
i:
	d = 510908
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	if E == 47 {
		goto e
	}
	if E == 92 {
		goto e
	}
	d = d + -1
	goto j
a:
	return 0
d:
	N = *I(p.Add(a, v(u(b))+24))
	if N == 0 {
		goto k
	}
	au = *I(p.Add(a, v(u(b))+28))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto l
	}
k:
	m.G0 = b + 32
	return base.B2i32(A != 0)
m:
	as = Fn9629(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
b:
	am = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if L == 0 {
		goto n
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
e:
	l = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-3)), 0, 1))))
	if Y != 114 {
		e = l
		goto c
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))))
	if Z != 112 {
		e = l
		goto c
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if aa != 108 {
		e = l
		goto c
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ab == 95 {
		goto p
	}
	F = 0
q:
	e = F
c:
	if e == 0 {
		goto f
	}
	ac = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, ac, 512, n, n)
	a = m.M
	if o == n {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	ad = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = ad
f:
	ae = *I(p.Add(a, u(c)))
	q = 0
	G = Fn64572(m, ae, 128, q, q)
	a = m.M
	if G == q {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 294
r:
	f = 69
s:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[32]))), 0, 1))))
	if H == 47 {
		goto g
	}
	if H == 92 {
		goto g
	}
	r = -1
	K = f + r
	if K != r {
		f = K
		goto s
	}
	s = r
t:
	af = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, af, 64, t, t)
	a = m.M
	if w == t {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 68 - s
	*I(p.Add(a, u(w))) = s + 510836
u:
	ag = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ag, 256, x, x)
	a = m.M
	if y == x {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 4
	*I(p.Add(a, u(y))) = 86181
v:
	ah = Fn9627(m, c, 13787, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto w
	}
	goto m
p:
	F = 305676
	goto q
w:
	aj = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn9629(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
g:
	s = f
	goto t
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, g, f, r, s, t, w, x, y, z, A, C, h, k, c i
	var D, E, F, G, H, J, K, L, N, O, P, Q, R, T, l, U i
	var V, W, X, n, Y, Z, aa, ab, o, e i
	var ac j
	q = m.G0
	d = q - 32
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 2 < u(g) {
		goto e
	}
	base.MemoryCopy(m, l2, i(1142480), i(62))
a:
	e = 1
c:
	m.G0 = d + 32
	return e
e:
	if !(u(g) < 5) {
		base.MemoryCopy(m, l2, i(1142787), i(51))
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r != 0 {
		base.MemoryCopy(m, l2, i(1278261), i(51))
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if s != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if w != 0 {
		goto g
	}
f:
	base.MemoryCopy(m, l2, i(1277161), i(47))
	goto a
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if x != 2 {
		goto h
	}
	y = *I(p.Add(a, v(u(l1))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z != 0 {
		goto i
	}
h:
	base.MemoryCopy(m, l2, i(1118886), i(53))
	goto a
i:
	if g == 3 {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if A != 0 {
		base.MemoryCopy(m, l2, i(1302481), i(75))
		goto a
	}
j:
	C = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	if h == 0 {
		base.MemoryCopy(m, l2, i(1185512), i(90))
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4260, 4)))
	c = Fn9646(m, d+20, 9359917)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 825, 1))))
	if E&128 != 0 {
		goto k
	}
	Fn15659(m, d+18, k, 859448, 23)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 18, 1))))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto m
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
m:
	l = 1
	if P&l != 0 {
		goto d
	}
	*I(p.Add(a, u(d))) = 859439
	Fn52178(m, 1227, 0, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		e = l
		goto c
	}
b:
	return 0
d:
	V = *I(p.Add(a, v(u(h))+64))
	if V == 0 {
		goto n
	}
	base.MemoryCopy(m, l2, i(1162721), i(73))
	goto a
k:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto d
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
	goto d
l:
	G = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto o
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
n:
	W = Fn23824(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		base.MemoryCopy(m, l2, i(1193392), i(75))
		goto a
	}
	n = 1
	Y = Fn46041(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		e = n
		goto c
	}
	aa = Fn46042(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		e = n
		goto c
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(o)
	e = o
	goto c
}
func Fn46850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, l, n, y, z, A, o, B, C, q, D, E, f, F, G i
	var r, H, K, L, N, O, P, s, d, t, Q, R, g, T, h, U i
	var V, e, W, X, Y, w, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, c, al, am, an, ao i
	var ap, aq, ar, as j
	_, _, _, _, _ = O, af, ah, al, an
	x = m.G0
	b = x - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+100)) = l
	*I(p.Add(a, v(u(b))+52)) = l0
	base.MemoryFill(m, b+56, i(0), i(40))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(b))+96)) = y
	*I(p.Add(a, v(u(l0))+184)) = b + 52
	*I(p.Add(a, v(u(b))+48)) = n
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if A < 0 {
		goto g
	}
	o = l1
h:
	B = Fn46334(m, l, o, 2, b+104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	q = 1
	if B != 0 {
		c = q
		goto a
	}
	D = Fn46840(m, l0, l1, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		c = q
		goto a
	}
	f = *I(p.Add(a, v(u(b))+48))
	if f != 0 {
		goto i
	}
	c = 0
a:
	al = Fn46843(m, b+52)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn46335(m, b+100)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.G0 = b + 112
	return c
d:
	*I(p.Add(a, v(u(d))+1764)) = t
	*I(p.Add(a, v(u(b))+8)) = 11027476
	aj = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aj {
		c = g
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, ak)
	a = m.M
	c = g
	goto a
c:
	ae = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn46843(m, b+52)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = Fn46335(m, b+100)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
b:
	return 0
g:
	o = z
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, v(u(b))+8)) = 11027476
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-48)), 0, 4)))
	r = f + G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ap = m.T0[K].(func(*base.Module, i) j)(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+24)) = ap
	*J(p.Add(a, v(u(b))+12)) = 8589934593
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	O = Fn12400(m, b+32, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if N != 0 {
		goto j
	}
	s = 16044116
k:
	*I(p.Add(a, v(u(b))+44)) = s
	d = *I(p.Add(a, v(u(l0))+132))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	Q = 0
	*I(p.Add(a, v(u(b))+4)) = Q
	R = *I(p.Add(a, k[33]))
	*I(p.Add(a, v(u(d))+1764)) = R
	g = Fn46841(m, l0, b+8, b+4, b+3, b+2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if g != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(b))+4))
	if h != 0 {
		goto l
	}
	*I(p.Add(a, u(l3))) = 0
	goto d
e:
	ab = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11027476
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ac {
		goto m
	}
	ad = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, ad)
	a = m.M
m:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto c
j:
	s = 16043996
	goto k
f:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = t
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto e
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 124, 4)))
	e = m.T0[V].(func(*base.Module, i) i)(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	*I(p.Add(a, u(l3))) = e
	if e != 0 {
		goto n
	}
	w = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = w
	Fn46851(m, l0, b+108)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	goto d
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-48)), 0, 4)))
	w = e + Y
	goto o
}
func Fn46867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn46869(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+16))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn46869(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47818(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn46869(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47541(m, ap+240, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn46870(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46870(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn46885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn46887(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+20))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn46887(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47819(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn46887(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47568(m, ap+480, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn46888(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46888(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn46899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn46877(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+40))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn46877(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47824(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn46877(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47676(m, ap+1680, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn46878(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46878(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn46917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn46919(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+44))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn46919(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47826(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn46919(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47703(m, ap+1920, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn46920(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46920(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn46942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn46938(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+24))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn46938(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47827(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn46938(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47592(m, ap+720, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn46939(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46939(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn46957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, n, o, z, A, C, q, D, E, r, F, G, f, H, K i
	var s, L, N, O, P, Q, R, e, t, T, w, g, h, U, l, x i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, d i
	var ak, al, am, an i
	var ao, ap, aq, ar j
	_, _, _, _, _ = Q, ae, ag, ak, am
	y = m.G0
	c = y - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 108, 112))) = 0
	n = *I(p.Add(a, base.MemoryEA32(m, u(l0), 132, 136)))
	*I(p.Add(a, v(u(c))+104)) = n
	*I(p.Add(a, v(u(c))+56)) = l0
	base.MemoryFill(m, c+60, i(0), i(40))
	o = 0
	*I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4))) = o
	z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 184, 188)))
	*I(p.Add(a, v(u(c))+100)) = z
	*I(p.Add(a, v(u(l0))+184)) = c + 56
	*I(p.Add(a, v(u(c))+52)) = o
	A = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	if C < 0 {
		goto g
	}
	q = l1
h:
	D = Fn46334(m, n, q, 2, c+108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	r = 1
	if D != 0 {
		d = r
		goto b
	}
	F = Fn46840(m, l0, l1, c+52)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F != 0 {
		d = r
		goto b
	}
	f = *I(p.Add(a, v(u(c))+52))
	if f != 0 {
		goto i
	}
	d = 0
b:
	ak = Fn46843(m, c+56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = Fn46335(m, c+104)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	m.G0 = c + 112
	return d
a:
	*I(p.Add(a, v(u(e))+1764)) = t
	*I(p.Add(a, v(u(c))+8)) = 11027476
	ai = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ai {
		d = h
		goto b
	}
	aj = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aj)
	a = m.M
	d = h
	goto b
d:
	ad = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn46843(m, c+56)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn46335(m, c+104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
c:
	return 0
g:
	q = A
	goto h
i:
	*I(p.Add(a, base.MemoryEA32(m, u(c+40), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	H = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA32(m, u(H+-48), 0, 4)))
	s = f + K
	L = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA32(m, u(L), 12, 16)))
	ao = m.T0[N].(func(*base.Module, i) j)(m, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	*J(p.Add(a, v(u(c))+24)) = ao
	*J(p.Add(a, v(u(c))+12)) = 8589934593
	P = *I(p.Add(a, base.MemoryEA32(m, 0, 17820812, 17820816)))
	Q = Fn12400(m, c+32, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+132))
	t = *I(p.Add(a, base.MemoryEA32(m, u(e), 1764, 1768)))
	T = *I(p.Add(a, k[33]))
	*I(p.Add(a, v(u(e))+1764)) = T
	if P != 0 {
		goto j
	}
	w = 16044116
k:
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*B(p.Add(a, v(u(c))+3)) = b(g)
	*B(p.Add(a, v(u(c))+2)) = b(g)
	h = Fn46841(m, l0, c+8, c+4, c+3, c+2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		goto l
	}
	*I(p.Add(a, u(l3))) = 0
	goto a
e:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12))) = 11027476
	ab = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 43, 44))))
	if -1 < ab {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, ac)
	a = m.M
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
j:
	w = 16043996
	goto k
f:
	Z = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(e), 1764, 1768))) = t
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto e
l:
	x = Fn8999(m, l, 10282704, 10282752, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	*I(p.Add(a, u(l3))) = x
	W = i(*B(p.Add(a, v(u(c))+3)))
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(c))+2)))
	if X&1 != 0 {
		goto a
	}
	if x == 0 {
		goto a
	}
	Fn46842(m, c+56, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn46976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn46971(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+48))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn46971(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47829(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn46971(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47729(m, ap+2160, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn46972(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46972(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn46993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, n, o, z, A, C, q, D, E, r, F, G, f, H, K i
	var s, L, N, O, P, Q, R, e, t, T, w, g, h, U, l, x i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, d i
	var ak, al, am, an i
	var ao, ap, aq, ar j
	_, _, _, _, _ = Q, ae, ag, ak, am
	y = m.G0
	c = y - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(c))+104)) = n
	*I(p.Add(a, v(u(c))+56)) = l0
	base.MemoryFill(m, c+60, i(0), i(40))
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+100)) = z
	*I(p.Add(a, v(u(l0))+184)) = c + 56
	*I(p.Add(a, v(u(c))+52)) = o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if C < 0 {
		goto g
	}
	q = l1
h:
	D = Fn46334(m, n, q, 2, c+108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	r = 1
	if D != 0 {
		d = r
		goto b
	}
	F = Fn46840(m, l0, l1, c+52)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F != 0 {
		d = r
		goto b
	}
	f = *I(p.Add(a, v(u(c))+52))
	if f != 0 {
		goto i
	}
	d = 0
b:
	ak = Fn46843(m, c+56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = Fn46335(m, c+104)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	m.G0 = c + 112
	return d
a:
	*I(p.Add(a, v(u(e))+1764)) = t
	*I(p.Add(a, v(u(c))+8)) = 11027476
	ai = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ai {
		d = h
		goto b
	}
	aj = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aj)
	a = m.M
	d = h
	goto b
d:
	ad = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn46843(m, c+56)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn46335(m, c+104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
c:
	return 0
g:
	q = A
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+-48)), 0, 4)))
	s = f + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	ao = m.T0[N].(func(*base.Module, i) j)(m, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	*J(p.Add(a, v(u(c))+24)) = ao
	*J(p.Add(a, v(u(c))+12)) = 8589934593
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	Q = Fn12400(m, c+32, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+132))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4)))
	T = *I(p.Add(a, k[33]))
	*I(p.Add(a, v(u(e))+1764)) = T
	if P != 0 {
		goto j
	}
	w = 16044116
k:
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*B(p.Add(a, v(u(c))+3)) = b(g)
	*B(p.Add(a, v(u(c))+2)) = b(g)
	h = Fn46841(m, l0, c+8, c+4, c+3, c+2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		goto l
	}
	*I(p.Add(a, u(l3))) = 0
	goto a
e:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ab {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, ac)
	a = m.M
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
j:
	w = 16043996
	goto k
f:
	Z = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4))) = t
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto e
l:
	x = Fn8999(m, l, 10282704, 10282788, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	*I(p.Add(a, u(l3))) = x
	W = i(*B(p.Add(a, v(u(c))+3)))
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(c))+2)))
	if X&1 != 0 {
		goto a
	}
	if x == 0 {
		goto a
	}
	Fn46842(m, c+56, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn47003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn47005(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+28))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn47005(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47820(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn47005(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47619(m, ap+960, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn47006(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn47006(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn47025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn47026(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+36))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn47026(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47822(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn47026(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47646(m, ap+1440, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn47027(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn47027(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn47074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, K, c, f, r, L, N, s, O, t, P, w, o, x, y, z i
	var g, Q, e, A, C, h, D, R, S, E, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, k, F, G, ah, ai, H, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var d i
	var l, q, aB, aC, aD, aE j
	_ = Q
	n = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(f))+1764)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*B(p.Add(a, v(u(c))+27)) = b(n)
	Fn47058(m, l0, l1, c+28, c+27)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+28))
	if s != 0 {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+27)))
	if O&1 == 0 {
		goto h
	}
g:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
	*I(p.Add(a, u(l2))) = s
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(P)
	d = t
b:
	*I(p.Add(a, v(u(f))+1764)) = r
	m.G0 = c + 32
	return d
d:
	az = *I(p.Add(a, v(u(c))+20))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(l2))) = aA
	d = k
	goto b
a:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4))) = r
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return 0
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	o = *I(p.Add(a, v(u(l0))+32))
	if o == w {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if x == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = o + 36
	z = y
	g = x
i:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Q = base.B2i32(v(q) < v(l))
	if v(q) < v(l) {
		goto j
	}
	e = g
k:
	if v(q) < v(l) {
		goto l
	}
	A = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	if C != 0 {
		z = e
		g = C
		goto i
	}
	if e == y {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(l) < v(aB) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	E = D + S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	aC = m.T0[U].(func(*base.Module, i) j)(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = 11027292
	Fn47058(m, l0, c, c+28, c+27)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+28))
	if X != 0 {
		goto f
	}
	Y = i(*B(p.Add(a, v(u(c))+27)))
	if Y&1 != 0 {
		goto f
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l2))) = aa
f:
	d = 0
	goto b
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ab)
	ac = Fn47833(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+132))
	af = Fn47831(m, ac, ae, l1, c+20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = 1
		goto b
	}
	k = 0
	F = *I(p.Add(a, v(u(c))+20))
	if F == k {
		d = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	H = G + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aD = m.T0[ak].(func(*base.Module, i) j)(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = aD
	*I(p.Add(a, u(c))) = 11027292
	Fn47058(m, l0, c, c+28, c+27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+28))
	if an != 0 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(c))+27)))
	if ao&1 == 0 {
		goto o
	}
n:
	ap = Fn47833(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn47757(m, ap+1200, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = k
	goto b
c:
	*I(p.Add(a, v(u(c))+20)) = 0
	goto e
j:
	e = z
	goto k
l:
	A = 4
	goto m
o:
	at = *I(p.Add(a, v(u(c))+20))
	Fn47059(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn47059(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn50133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, ax, E, ay, az, aA, F, aB, G, K, aC, aD, aE, L, aF, aG i
	var N, aH, aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var P, aV, Q, b, aW, R, aX, aY, aZ, a0, S, a1, c, a2, T, a3 i
	var U, a4, a5, o, V, k, a6, W, a7, q, r, a8, a9, X, ba, bb i
	var bc, bd, be, Y, bf, Z, d, bg, aa, bh, bi, bj, bk, ab, bl, e i
	var bm, ac, bn, ad, bo, bp, s, ae, l, bq, af, br, t, w, bs, bt i
	var ag, bu, bv, bw, bx, by, ah, bz, ai, f, bA, aj, bB, bC, bD, bE i
	var ak, bF, g, bG, al, bH, am, bI, bJ, x, an, n, bK, ao, bL, y i
	var z, bM, bN, ap, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, aq, ar, A, as, at, C, au, av, D j
	_, _, _, _, _, _ = aw, aL, aN, aP, aR, aT
	aw = Fn48773(m, l0+16, l2, 406314)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 454657
	ay = Fn17637(m, l2, E)
	a = m.M
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aA = *I(p.Add(a, u(l2)))
	if ay != az+aA*48 {
		goto f
	}
g:
	G = 48
	K = 237356
	aC = Fn17637(m, l2, K)
	a = m.M
	aD = *I(p.Add(a, v(u(l2))+16))
	aE = *I(p.Add(a, u(l2)))
	if aC == aD+aE*G {
		goto e
	}
	L = Fn25611(m, l2, K)
	a = m.M
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 22, 1))))
	if aF&64 == 0 {
		goto e
	}
	aG = *I(p.Add(a, u(L)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4))) = aG
e:
	N = 456059
	aH = Fn17637(m, l2, N)
	a = m.M
	aI = *I(p.Add(a, v(u(l2))+16))
	aJ = *I(p.Add(a, u(l2)))
	if aH != aI+aJ*48 {
		goto h
	}
i:
	aL = Fn48773(m, l0+64, l2, 1031756)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn48773(m, l0+76, l2, 396023)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn48773(m, l0+88, l2, 81146)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn48776(m, l0+100, l2, 125390)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn48776(m, l0+132, l2, 537621)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = 142261
	aV = m.G0
	Q = 32
	b = aV - Q
	m.G0 = b
	aW = Fn9478(m, P)
	a = m.M
	R = b + 24
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = aq
	*I(p.Add(a, u(R))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aq
	aX = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(aX)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(aW)
	Fn17639(m, b+4, l2, b+8)
	a = m.M
	aY = *I(p.Add(a, v(u(b))+4))
	m.G0 = b + Q
	aZ = *I(p.Add(a, v(u(l2))+16))
	a0 = *I(p.Add(a, u(l2)))
	if aY == aZ+a0*48 {
		goto b
	}
	S = 142261
	a1 = m.G0
	c = a1 - 32
	m.G0 = c
	a2 = Fn9478(m, S)
	a = m.M
	T = c + 16
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = ar
	*I(p.Add(a, u(T))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ar
	a3 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(a3)
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(a2)
	Fn17639(m, c+28, l2, c)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	a4 = *I(p.Add(a, v(u(l2))+16))
	a5 = *I(p.Add(a, u(l2)))
	if U == a4+a5*48 {
		goto j
	}
	k = U + 24
k:
	m.G0 = c + 32
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 2))))
	if a6 != 4 {
		goto b
	}
	W = *I(p.Add(a, u(k)))
	if W == 0 {
		goto b
	}
	a7 = *I(p.Add(a, v(u(k))+16))
	q = a7
	r = W*24 + -24
l:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 200, 4)))
	X = m.T0[a9].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 64, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i) i)(m, X, l1, q)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto b
	}
	if r != 0 {
		q = q + 24
		r = r + -24
		goto l
	}
b:
	Y = 141830
	bf = m.G0
	Z = 32
	d = bf - Z
	m.G0 = d
	bg = Fn9478(m, Y)
	a = m.M
	aa = d + 24
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = as
	*I(p.Add(a, u(aa))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = as
	bh = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 2))) = h(bh)
	*J(p.Add(a, v(u(d))+8)) = base.I64_extend_i32_u(bg)
	Fn17639(m, d+4, l2, d+8)
	a = m.M
	bi = *I(p.Add(a, v(u(d))+4))
	m.G0 = d + Z
	bj = *I(p.Add(a, v(u(l2))+16))
	bk = *I(p.Add(a, u(l2)))
	if bi == bj+bk*48 {
		goto c
	}
	ab = 141830
	bl = m.G0
	e = bl - 32
	m.G0 = e
	bm = Fn9478(m, ab)
	a = m.M
	ac = e + 16
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = at
	*I(p.Add(a, u(ac))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = at
	bn = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))) = h(bn)
	*J(p.Add(a, u(e))) = base.I64_extend_i32_u(bm)
	Fn17639(m, e+28, l2, e)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	bo = *I(p.Add(a, v(u(l2))+16))
	bp = *I(p.Add(a, u(l2)))
	if ad == bo+bp*48 {
		goto m
	}
	l = ad + 24
n:
	m.G0 = e + 32
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 2))))
	if bq != 4 {
		goto c
	}
	af = *I(p.Add(a, u(l)))
	if af == 0 {
		goto c
	}
	br = *I(p.Add(a, v(u(l))+16))
	t = br
	w = af*24 + -24
o:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 208, 4)))
	ag = m.T0[bt].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 72, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i) i)(m, ag, l1, t)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto c
	}
	if w != 0 {
		t = t + 24
		w = w + -24
		goto o
	}
c:
	ah = 125497
	bz = m.G0
	ai = 32
	f = bz - ai
	m.G0 = f
	bA = Fn9478(m, ah)
	a = m.M
	aj = f + 24
	au = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = au
	*I(p.Add(a, u(aj))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = au
	bB = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 2))) = h(bB)
	*J(p.Add(a, v(u(f))+8)) = base.I64_extend_i32_u(bA)
	Fn17639(m, f+4, l2, f+8)
	a = m.M
	bC = *I(p.Add(a, v(u(f))+4))
	m.G0 = f + ai
	bD = *I(p.Add(a, v(u(l2))+16))
	bE = *I(p.Add(a, u(l2)))
	if bC == bD+bE*48 {
		goto d
	}
	ak = 125497
	bF = m.G0
	g = bF - 32
	m.G0 = g
	bG = Fn9478(m, ak)
	a = m.M
	al = g + 16
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = av
	*I(p.Add(a, u(al))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = av
	bH = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))) = h(bH)
	*J(p.Add(a, u(g))) = base.I64_extend_i32_u(bG)
	Fn17639(m, g+28, l2, g)
	a = m.M
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	bI = *I(p.Add(a, v(u(l2))+16))
	bJ = *I(p.Add(a, u(l2)))
	if am == bI+bJ*48 {
		goto p
	}
	n = am + 24
q:
	m.G0 = g + 32
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 2))))
	if bK != 4 {
		goto d
	}
	ao = *I(p.Add(a, u(n)))
	if ao == 0 {
		goto d
	}
	bL = *I(p.Add(a, v(u(n))+16))
	y = bL
	z = ao*24 + -24
r:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 220, 4)))
	ap = m.T0[bN].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 176, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i, i) i)(m, ap, l1, y)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto d
	}
	if z != 0 {
		y = y + 24
		z = z + -24
		goto r
	}
d:
	bT = Fn49856(m, l1, l0+248, l2, 358378)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		return bT
	}
a:
	return 0
f:
	F = Fn25611(m, l2, E)
	a = m.M
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 23, 1))))
	if aB&1 == 0 {
		goto s
	}
	bV = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = bV
s:
	goto g
h:
	O = Fn25611(m, l2, N)
	a = m.M
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 23, 1))))
	if aK&1 == 0 {
		goto t
	}
	bW = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = bW
t:
	goto i
j:
	o = m.G1
	V = o + 400
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(o+416)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(o+408)), 0, 8))) = A
	k = V
	goto k
m:
	s = m.G1
	ae = s + 400
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(s+416)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(s+408)), 0, 8))) = C
	l = ae
	goto n
p:
	x = m.G1
	an = x + 400
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(x+416)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(x+408)), 0, 8))) = D
	n = an
	goto q
}
func Fn52077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, ag, ah, ai, aj, L, N, f, ak, al, s, c, t, h, k, O i
	var w, P, am, Q, x, an, R, S, l, n, ao, T, y, ap, z, A i
	var aq, U, g, e, C, ar, o, V, W, as, D, E, F, q, at, X i
	var Y, Z, au, aa, ab, ac i
	var ad, G, r, ae, H, af, K, av, aw, ax j
	_ = au
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = l7
	*I(p.Add(a, v(u(l0))+132)) = l1
	*I(p.Add(a, v(u(l0))+96)) = d
	*J(p.Add(a, u(l0))) = l4
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+116)) = d
	*I(p.Add(a, v(u(l0))+108)) = d
	*J(p.Add(a, v(u(l0))+100)) = 0
	*B(p.Add(a, v(u(l0))+140)) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = d
	if l1 < d {
		goto f
	}
	ad = Fn52221(m, l1, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+496)), 0, 4)))
	aj = base.B2i32(l4 != ad) & (base.B2i32(ad != -1) | base.B2i32(ai != 70))
	*B(p.Add(a, v(u(l0))+140)) = b(aj)
f:
	L = 0
	*I(p.Add(a, v(u(l0))+84)) = L
	*I(p.Add(a, v(u(l0))+112)) = L
	if l2 != 0 {
		f = l2
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14844656, 4)))
	if N != 0 {
		f = N
		goto c
	}
	return 1
a:
	return 0
c:
	switch l3 + -1 {
	case 0, 2:
		goto g
	default:
	}
	if u(l3+-7) < 4294967294 {
		goto d
	}
	al = *I(p.Add(a, v(u(l0))+24))
	g = f
	e = al
	af = -1
h:
	*I(p.Add(a, v(u(l0))+152)) = g
	*I(p.Add(a, v(u(l0))+148)) = g
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, v(u(l0))+156)) = l6 & -135
	if l3 != 3 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
	C = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+40)) = C
	*I(p.Add(a, v(u(l0))+36)) = C
	*I(p.Add(a, v(u(l0))+44)) = C + g
	ar = m.G0
	o = ar - 32
	V = o + 16
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = K
	W = o + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = K
	av = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = av
	aw = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = aw
	ax = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = ax
	as = *I(p.Add(a, v(u(l0))+24))
	D = 20
	E = as
e:
	F = 0
	*I(p.Add(a, v(u(l0))+144)) = F
	*J(p.Add(a, v(u(l0))+8)) = af
	*I(p.Add(a, v(u(l0))+96)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 4))) = E
	q = *I(p.Add(a, v(u(l0))+96))
	switch q + -3 {
	case 0:
		Y = F
		Z = 22526
		goto j
	default:
	case 2:
		goto k
	}
	at = *I(p.Add(a, v(u(l0))+84))
	if at != 0 {
		goto l
	}
	X = 22528
m:
	Y = 22529
	Z = X
j:
	*I(p.Add(a, v(u(l0))+92)) = Y
	*I(p.Add(a, v(u(l0))+88)) = Z
k:
	au = base.B2i32(q == 2)
	if q == 2 {
		goto n
	}
	aa = 20
o:
	*I(p.Add(a, v(u(l0))+52)) = l0 + aa
	if q == 2 {
		goto p
	}
	ab = 16
q:
	*I(p.Add(a, v(u(l0))+48)) = l0 + ab
	ac = F
r:
	return ac
b:
	if l5 != 0 {
		goto s
	}
	c = 8192
t:
	if l5 != 0 {
		goto u
	}
	t = -8192
v:
	h = (c + s + -1) & t
	if u(c) < u(h) {
		goto w
	}
	k = c
x:
	O = base.B2i32(l3 == 3)
	w = l6 & -177
	P = w | 16
	am = base.B2i32(u(c) < u(h))
	if u(c) < u(h) {
		goto y
	}
	Q = P
z:
	x = Fn52206(m, k<<(uint(O)%32), Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = x
	if x != 0 {
		z = k
		A = x
		goto A
	}
	R = k
	S = am
B:
	if S&1 == 0 {
		ac = 2
		goto r
	}
	l = i(u(R*3)>>2) & t
	if u(c) < u(l) {
		goto C
	}
	n = c
D:
	ao = base.B2i32(u(c) < u(l))
	if u(c) < u(l) {
		goto E
	}
	T = P
F:
	y = Fn52206(m, n<<(uint(O)%32), T)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = y
	if y == 0 {
		R = n
		S = ao
		goto B
	}
	z = n
	A = y
A:
	aq = 1
	*B(p.Add(a, v(u(l0))+160)) = b(aq)
	if l3 == 3 {
		goto G
	}
	U = 0
H:
	*I(p.Add(a, v(u(l0))+32)) = A + U
	g = z
	e = A
	af = H
	goto h
d:
	s = f
	H = -1
	goto b
g:
	if l6&128 != 0 {
		goto d
	}
	G = Fn52078(m, l0, 0, 2, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+140)) = b(base.B2i32(G != l4))
	if v(l4) < v(G) {
		goto I
	}
	r = l4
J:
	ae = r - l4
	if v(base.I64_extend_i32_u(f)) <= v(ae+8191) {
		s = f
		H = r
		goto b
	}
	s = base.I32_wrap_i64(ae) + 8191
	H = r
	goto b
I:
	r = G
	goto J
s:
	c = 16384
	goto t
u:
	t = -16384
	goto v
w:
	k = h
	goto x
y:
	Q = w
	goto z
C:
	n = l
	goto D
E:
	T = w
	goto F
G:
	U = z
	goto H
i:
	if l3 != 2 {
		D = 20
		E = e
		goto e
	}
	D = 44
	E = e + g - base.I32_wrap_i64(l4)&4095
	goto e
l:
	X = 22527
	goto m
n:
	aa = 44
	goto o
p:
	ab = 40
	goto q
}
func Fn52111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	var l u
	a := m.M
	var aD, s, aE, e, aF, Y, aG, aH, Z, aI, aJ, aK, x, y, n, z i
	var h, A, aL, aM, aN, aa, b, aO, C, d, aP, ab, aQ, D, E, aR i
	var aS, aT, aU, ac, aV, aW, aX, F, aY, f, aZ, a0, a1, G, H, a2 i
	var a3, a4, ad, a5, ae, o, a6, a7, a8, K, L, a9, ba, bb, bc, af i
	var ag, bd, ah, ai, aj, ak, al, am, be, N, c, O, t, bf, bg, P i
	var bh, an, bi, ao, ap, bj, aq, bk, bl, bm, bn, bo, ar, as, Q, w i
	var bp, bq, br, bs, at, au, R, bt, av, bu, bv, bw, S, bx, q, by i
	var bz, k, bA, aw, T, bB, g, bC, bD, bE, V, W, bF, bG, bH, r i
	var bI, ax i
	var bJ, bK, ay, X, bL, az, bM, aA, bN, aB, aC, bO, bP j
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aS, aW, a0, a3, a7, ba, bl, by, bD, bG, bI
	aD = m.G0
	s = aD - 16
	m.G0 = s
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aE != 1 {
		ax = 0
		goto m
	}
	e = l0 + 112
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aF&15 != 0 {
		goto n
	}
	Y = 0
	aG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if aG == Y {
		goto o
	}
n:
	aH = Fn9547(m, e, 0)
	a = m.M
o:
	Z = 0
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if aI != 1 {
		r = Z
		goto b
	}
	aJ = i(*B(p.Add(a, v(u(l0))+1)))
	if aJ != 0 {
		r = Z
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = aK + 1
	bJ = j(*U(p.Add(a, v(u(l0))+8)))
	bK = base.I64_rem_u_s(l3, bJ)
	X = l3
	y = l5
	z = l6
	A = base.I32_wrap_i64(bK)
	ay = X
	x = y
	n = z
	h = A
p:
	aL = i(*B(p.Add(a, v(u(l0))+3)))
	if aL != 1 {
		goto g
	}
	aM = i(*B(p.Add(a, v(u(l0))+1)))
	if aM != 0 {
		goto g
	}
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1248, 8)))
	az = 1
	*J(p.Add(a, v(u(l0))+1248)) = bL + az
	bM = *J(p.Add(a, v(u(l0))+1240))
	*J(p.Add(a, v(u(l0))+1240)) = bM + az
	aN = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	aA = ay - base.I64_extend_i32_u(h)
	b = Fn52102(m, l0, l1, l2, aA, l4, aa, s+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto h
	}
	if b == 0 {
		k = aa
		goto d
	}
	C = aN - h
	if u(C) < u(n) {
		goto q
	}
	d = n
r:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 1))))
	if aP&1 != 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	switch ab + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
c:
	ad = *I(p.Add(a, v(u(b))+16))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	ae = a5 + -1
	*I(p.Add(a, v(u(ad))+24)) = ae
	if ae != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if o == 0 {
		goto e
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if a6 != 0 {
		goto u
	}
	a7 = Fn9521(m, o, 1)
	a = m.M
e:
	bb = i(*B(p.Add(a, v(u(b))+44)))
	if bb&1 != 0 {
		goto v
	}
	bc = *I(p.Add(a, v(u(b))+28))
	af = bc + -1
	*I(p.Add(a, v(u(b))+28)) = af
	if af != 0 {
		goto a
	}
	ag = 1
	bd = i(*B(p.Add(a, v(u(b))+44)))
	if bd&ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if ah == 0 {
		aj = ag
		goto w
	}
	ai = ah + -1
	*I(p.Add(a, v(u(b))+52)) = ai
	aj = base.B2i32(ai == 0)
w:
	ak = 0
	if aj == ak {
		N = ak
		goto i
	}
	bN = *J(p.Add(a, v(u(l0))+16))
	al = *I(p.Add(a, v(u(l0))+68))
	if v(base.I64_extend_i32_u(al)) <= v(bN) {
		N = 0
		goto i
	}
	am = 1
	be = *I(p.Add(a, v(u(b))+48))
	if be != am {
		goto x
	}
	*I(p.Add(a, v(u(l0))+68)) = al + -1
x:
	*I(p.Add(a, v(u(b))+48)) = 2
	N = am
i:
	Fn52110(m, l0, b, N, 1)
	a = m.M
	aB = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = aB
	aC = aB + 1
	*J(p.Add(a, v(u(l0))+32)) = aC
	c = *I(p.Add(a, v(u(l0))+108))
	if c == 0 {
		goto a
	}
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	bP = *J(p.Add(a, v(u(l0))+24))
	if v(aC-bO) <= v(bP) {
		goto a
	}
	O = *I(p.Add(a, u(c)))
	if O != c {
		goto y
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
j:
	P = 0
	*I(p.Add(a, u(c))) = P
	Fn52110(m, l0, c, P, P)
	a = m.M
	bh = *I(p.Add(a, v(u(c))+48))
	if bh == 1 {
		goto a
	}
	an = 1
	*I(p.Add(a, v(u(c))+48)) = an
	bi = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = bi + an
a:
	ao = 0
	if u(C) < u(n) {
		X = aA + base.I64_extend_i32_u(d+h)
		y = x + d
		z = n - d
		A = ao
		ay = X
		x = y
		n = z
		h = A
		goto p
	}
	k = ao
d:
	bA = *I(p.Add(a, v(u(l0))+72))
	aw = bA + -1
	*I(p.Add(a, v(u(l0))+72)) = aw
	if aw != 0 {
		r = k
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if T == 0 {
		r = k
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	g = bB
z:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bC != 0 {
		goto A
	}
	bD = Fn9521(m, g, 1)
	a = m.M
B:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	*I(p.Add(a, v(u(g))+52)) = 0
	if g != T {
		g = bH
		goto z
	}
	*I(p.Add(a, v(u(l0))+144)) = 0
	r = k
b:
	bI = Fn9550(m, e)
	a = m.M
	ax = r
m:
	m.G0 = s + 16
	return ax
g:
	k = 0
	goto d
v:
	ap = *I(p.Add(a, v(u(b))+16))
	if ap == 0 {
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	aq = bj | 8
	*I(p.Add(a, v(u(b))+44)) = aq
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	if bk == 0 {
		ar = aq
		goto D
	}
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l1
	bl = Fn9522(m, l1, l0+112)
	a = m.M
	*I(p.Add(a, v(u(b))+64)) = 0
	bm = *I(p.Add(a, v(u(b))+16))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 24, 4)))
	if bn != 0 {
		goto E
	}
	bo = *I(p.Add(a, v(u(b))+44))
	ar = bo
D:
	*I(p.Add(a, v(u(b))+44)) = ar & -9
C:
	Fn52104(m, l0, b, 0)
	a = m.M
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if as&128 != 0 {
		goto k
	}
	if as&1 != 0 {
		goto F
	}
	Q = *I(p.Add(a, u(b)))
	if Q != b {
		goto G
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
l:
	*I(p.Add(a, u(b))) = 0
F:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if br != 1 {
		goto H
	}
	bs = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = bs + -1
H:
	at = 0
	*I(p.Add(a, v(u(b))+48)) = at
	au = *I(p.Add(a, v(u(b))+12))
	R = *I(p.Add(a, v(u(b))+8))
	if R == at {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = au
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = R
	bt = *I(p.Add(a, v(u(b))+16))
	Fn52107(m, l0, bt)
	a = m.M
	av = 0
	*I(p.Add(a, v(u(b))+16)) = av
	*J(p.Add(a, v(u(b))+40)) = 0
	bu = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+36)) = bu
	bv = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, u(b))) = bv
	bw = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = bw + 1
	S = *I(p.Add(a, v(u(b))+24))
	if S == av {
		goto k
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	q = bx
J:
	by = Fn9517(m, q)
	a = m.M
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	*I(p.Add(a, v(u(q))+52)) = 0
	if q != S {
		q = bz
		goto J
	}
	*I(p.Add(a, v(u(b))+24)) = 0
k:
	k = 1
	goto d
h:
	return 0
q:
	d = C
	goto r
K:
	aS = Fn9550(m, e)
	a = m.M
	if d == 0 {
		goto L
	}
	aT = *I(p.Add(a, v(u(b))+32))
	base.MemoryCopy(m, aT, x, d)
L:
	aU = i(*B(p.Add(a, u(e))))
	if aU&15 != 0 {
		goto M
	}
	ac = 0
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(ac), base.Ui32(i(10))))
	if aV == ac {
		goto N
	}
M:
	aW = Fn9547(m, e, 0)
	a = m.M
N:
	*I(p.Add(a, v(u(b))+40)) = d
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	*I(p.Add(a, v(u(b))+44)) = aX | 2
	F = *I(p.Add(a, v(u(b))+20))
	if F == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	f = aY
O:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aZ != 0 {
		goto P
	}
	a0 = Fn9521(m, f, 1)
	a = m.M
Q:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*I(p.Add(a, v(u(f))+52)) = 0
	if f != F {
		f = a4
		goto O
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	goto c
f:
	Fn52103(m, l0, l1, b, E, d+h, base.B2i32(ab == 1))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
	goto c
s:
	D = *I(p.Add(a, v(u(l0))+8))
	if h != 0 {
		E = D
		goto f
	}
	if u(D) <= u(d) {
		goto K
	}
	E = D
	goto f
t:
	aQ = *I(p.Add(a, v(u(l0))+8))
	E = aQ
	goto f
P:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if a1 == 0 {
		goto R
	}
	G = f + 8
S:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(H), base.Ui32(H+1)))
	if H != a2 {
		goto S
	}
	a3 = Fn9368(m, G, 1)
	a = m.M
R:
	goto Q
u:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if a8 == 0 {
		goto T
	}
	K = o + 8
U:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), base.Ui32(L), base.Ui32(L+1)))
	if L != a9 {
		goto U
	}
	ba = Fn9368(m, K, 1)
	a = m.M
T:
	goto e
y:
	t = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = t
	bf = *I(p.Add(a, v(u(l0))+104))
	if bf != c {
		goto V
	}
	*I(p.Add(a, v(u(l0))+104)) = t
V:
	bg = *I(p.Add(a, v(u(l0))+108))
	if bg != c {
		goto j
	}
	*I(p.Add(a, v(u(l0))+108)) = t
	goto j
G:
	w = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = w
	bp = *I(p.Add(a, v(u(l0))+104))
	if bp != b {
		goto W
	}
	*I(p.Add(a, v(u(l0))+104)) = w
W:
	bq = *I(p.Add(a, v(u(l0))+108))
	if bq != b {
		goto l
	}
	*I(p.Add(a, v(u(l0))+108)) = w
	goto l
A:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if bE == 0 {
		goto X
	}
	V = g + 8
Y:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(W), base.Ui32(W+1)))
	if W != bF {
		goto Y
	}
	bG = Fn9368(m, V, 1)
	a = m.M
X:
	goto B
}
func Fn53551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var as, c, at, au, L, N, O, h, P, Q, R, d, D, T, U, av i
	var aw, ax, ay, V, az, aA, aB, W, aC, n, X, Y, o, aD, q, Z i
	var aa, r, aE, s, ab, ac, t, aF, ad, g, e, f, aG, w, E, aH i
	var ae, af, ag, F, G, x, k, l, y, ah, aI, ai, aj, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, ak, aY, aZ, a0 i
	var al, a1, am, an, a2, a3, a4, z, a5, K, a6, ao, ap, A, a7, a8 i
	var aq, C, ar i
	var a9, ba, bb j
	_, _, _ = aA, aJ, a5
	as = m.G0
	c = as - 32
	m.G0 = c
	if l0 == 0 {
		goto i
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if -1 < at {
		goto j
	}
	au = *I(p.Add(a, u(l4)))
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(L)
	*I(p.Add(a, v(u(l4))+4)) = L
k:
	O = 0
	h = l0 + 2
	if u(l1) <= u(h) {
		C = O
		goto e
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	Q = 8
	R = P<<(uint(Q)%32) | i(u(P)>>(uint(Q)%32))
	d = R & 65535
	D = h + d
	if u(l1) < u(D) {
		C = O
		goto e
	}
	if d != 0 {
		goto l
	}
	T = 0
m:
	U = Fn9782(m, c+20, h, T)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aw {
		goto n
	}
	ax = *I(p.Add(a, u(l3)))
	ay = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
n:
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, u(l3))) = a9
	V = 8
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+V)), 0, 4))) = az
	if 4 < u(R&65535) {
		goto o
	}
	aA = Fn7950(m, l4, 1371229, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
c:
	al = 0
	a1 = *I(p.Add(a, v(u(l4))+4))
	am = i(*S(p.Add(a, v(u(l4))+11)))
	if am < al {
		goto p
	}
	an = am
q:
	if an == 0 {
		goto r
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	a3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 152, 1))) = b(a3)
	C = al
e:
	m.G0 = c + 32
	return C
s:
	aU = i(*S(p.Add(a, v(u(l4))+11)))
	if -1 < aU {
		goto t
	}
	aV = *I(p.Add(a, u(l4)))
	aW = *I(p.Add(a, v(u(l4))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
t:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, u(l4))) = bb
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4))) = aX
	ak = 0
	*B(p.Add(a, v(u(c))+20)) = b(ak)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(ak)
	aY = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aY {
		goto c
	}
	aZ = *I(p.Add(a, v(u(c))+8))
	a0 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
	goto c
i:
	Fn58989(m, 205648, 512239, 10295)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = 0
	*B(p.Add(a, v(u(l4))+11)) = b(N)
	*B(p.Add(a, u(l4))) = b(N)
	goto k
l:
	T = d + -1
	goto m
b:
	return 0
o:
	W = 0
	if h&3 == W {
		goto g
	}
	if d == 0 {
		goto g
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aC != 0 {
		goto u
	}
	k = h
	l = d
d:
	y = k
	ah = l
v:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aI != 0 {
		goto w
	}
	aj = y
x:
	if aj == D+-1 {
		goto y
	}
	aJ = Fn7950(m, l4, 1310546, 32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
y:
	if l2 == 0 {
		goto c
	}
	aL = Fn53182(m, 1, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto c
	}
	Fn7974(m, c+8, 1498852, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	Fn14737(m, c+20, c+8, 1405775)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto z
	}
	goto s
f:
	aj = 0
	goto x
a:
	if g == 0 {
		goto f
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aG == 0 {
		G = e
		x = f
		goto h
	}
	if u(f) < 4 {
		G = e
		x = f
		goto h
	}
	w = e
	E = f
A:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ae = aH ^ 0
	af = -2139062144
	if (16843008-ae|ae)&af != af {
		k = w
		l = E
		goto d
	}
	ag = w + 4
	F = E + -4
	if 3 < u(F) {
		w = ag
		E = F
		goto A
	}
	G = ag
	x = F
h:
	if x == 0 {
		goto f
	}
	k = G
	l = x
	goto d
g:
	g = base.B2i32(d != W)
	e = h
	f = d
	goto a
u:
	n = d + -1
	X = 0
	Y = base.B2i32(n != X)
	ar = 3
	o = l0 + ar
	if o&ar == X {
		g = Y
		e = o
		f = n
		goto a
	}
	if n == 0 {
		g = Y
		e = o
		f = n
		goto a
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aD == 0 {
		k = o
		l = n
		goto d
	}
	q = d + -2
	Z = 0
	aa = base.B2i32(q != Z)
	r = l0 + 4
	if r&3 == Z {
		g = aa
		e = r
		f = q
		goto a
	}
	if q == 0 {
		g = aa
		e = r
		f = q
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aE == 0 {
		k = r
		l = q
		goto d
	}
	s = d + -3
	ab = 0
	ac = base.B2i32(s != ab)
	t = l0 + 5
	if t&3 == ab {
		g = ac
		e = t
		f = s
		goto a
	}
	if s == 0 {
		g = ac
		e = t
		f = s
		goto a
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aF == 0 {
		k = t
		l = s
		goto d
	}
	ad = d + -4
	g = base.B2i32(ad != 0)
	e = l0 + 6
	f = ad
	goto a
w:
	ai = ah + -1
	if ai != 0 {
		y = y + 1
		ah = ai
		goto v
	}
	goto f
z:
	aP = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aQ {
		goto B
	}
	aR = *I(p.Add(a, v(u(c))+8))
	aS = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto b
r:
	a4 = *I(p.Add(a, v(u(l3))+4))
	z = i(*S(p.Add(a, v(u(l3))+11)))
	a5 = base.B2i32(z < 0)
	if z < 0 {
		goto C
	}
	K = z
D:
	if K == 0 {
		goto E
	}
	a6 = *I(p.Add(a, u(l3)))
	if z < 0 {
		goto F
	}
	ao = l3
G:
	ap = K
	A = ao
H:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if a7 != 92 {
		goto I
	}
	a8 = 47
	*B(p.Add(a, u(A))) = b(a8)
I:
	aq = ap + -1
	if aq != 0 {
		ap = aq
		A = A + 1
		goto H
	}
E:
	C = D
	goto e
p:
	an = a1
	goto q
C:
	K = a4
	goto D
F:
	ao = a6
	goto G
}
func Fn54238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, O, c, P, Q, R, T, U, z, l, V, n, o, A, d, W i
	var C, e, X, D, Y, h, Z, q, aa, f, ab, k, r, s, t, w i
	var E, F, G, H, K, x, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, L, au, av, N, aw, ax, ay, az i
	var aA, aB, aC, aD i
	var y, aE, aF j
	_, _, _, _ = R, X, Z, ac
	g = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = g
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	*J(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	*J(p.Add(a, v(u(c))+16)) = y
	*B(p.Add(a, v(u(c))+15)) = b(g)
	Fn54124(m, l0, c+48, c+32, c+16, c+15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(c))+15)))
	if Q != 1 {
		goto d
	}
	R = Fn7953(m, c+16, 11153819, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if z < 0 {
		goto e
	}
	l = z
f:
	V = *I(p.Add(a, v(u(c))+20))
	n = i(*S(p.Add(a, v(u(c))+27)))
	if n < 0 {
		goto g
	}
	o = n
h:
	if u(l) <= u(o) {
		N = n
		goto i
	}
	A = l - o
	d = Fn7955(m, c, l1, A, -1, c+63)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	X = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	D = d
k:
	Y = *I(p.Add(a, v(u(c))+16))
	h = i(*S(p.Add(a, v(u(c))+27)))
	Z = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	q = c + 16
m:
	aa = *I(p.Add(a, v(u(c))+20))
	if h < 0 {
		goto n
	}
	f = h
o:
	ab = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto p
	}
	k = e
q:
	if u(f) < u(k) {
		goto r
	}
	r = k
s:
	s = 0
	if r == s {
		x = s
		goto b
	}
	t = D
	w = q
	E = r
t:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if F != G {
		goto u
	}
	H = 1
	K = E + -1
	if K != 0 {
		t = t + H
		w = w + H
		E = K
		goto t
	}
	x = s
b:
	if k != f {
		goto v
	}
	if x == 0 {
		goto w
	}
v:
	ac = Fn7943(m, l1, A, -1, q, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto x
	}
	as = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < as {
		goto c
	}
	at = *I(p.Add(a, u(d)))
	L = at
y:
	au = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, L, au&2147483647)
	a = m.M
c:
	av = i(*B(p.Add(a, v(u(c))+27)))
	N = av
i:
	if -1 < base.I32_extend8_s(N) {
		goto z
	}
	aw = *I(p.Add(a, v(u(c))+16))
	ax = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
z:
	ay = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ay {
		goto A
	}
	az = *I(p.Add(a, v(u(c))+32))
	aA = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, az, aA&2147483647)
	a = m.M
A:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aB {
		goto B
	}
	aC = *I(p.Add(a, v(u(c))+48))
	aD = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
B:
	m.G0 = c + 64
	return
w:
	if -1 < e {
		goto c
	}
	L = C
	goto y
a:
	ai = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aj {
		goto C
	}
	ak = *I(p.Add(a, v(u(c))+16))
	al = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ak, al&2147483647)
	a = m.M
C:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < am {
		goto D
	}
	an = *I(p.Add(a, v(u(c))+32))
	ao = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, an, ao&2147483647)
	a = m.M
D:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ap {
		goto E
	}
	aq = *I(p.Add(a, v(u(c))+48))
	ar = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	return
e:
	l = U
	goto f
g:
	o = V
	goto h
j:
	D = C
	goto k
l:
	q = Y
	goto m
n:
	f = aa
	goto o
p:
	k = ab
	goto q
r:
	r = f
	goto s
u:
	x = F - G
	goto b
x:
	ae = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < af {
		goto F
	}
	ag = *I(p.Add(a, u(d)))
	ah = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
}
func Fn54318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, c, l, n, o, q, r, s, t, w, x, y, z, d, A i
	var C, e, D, g, E, F, G, H, J, K, L, N, O, P, Q, R i
	var T, U, V, W, X, f, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, h, am, an, ao i
	var ap, aq, ar, as j
	k = m.G0
	b = k - 32
	m.G0 = b
	c = Fn9646(m, b+20, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn53182(m, 1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	if n != 0 {
		goto g
	}
	Fn58989(m, 1429509, 517262, 2085)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto h
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
a:
	return
g:
	d = Fn9646(m, b+20, 9359917)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = Fn9646(m, b+8, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	g = Fn53440(m, d, e, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto j
	}
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
j:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto k
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
k:
	if g == 0 {
		goto d
	}
	W = Fn9471(m, l1, g)
	a = m.M
	if W == 0 {
		goto b
	}
	X = Fn9478(m, l1)
	a = m.M
	if 4000 <= u(X) {
		goto l
	}
	f = Fn9646(m, b+20, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn53182(m, 1, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, u(f)))
	ai = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
n:
	if Z != 0 {
		goto o
	}
	Fn58989(m, 1429509, 517262, 2099)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < L {
		goto p
	}
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
i:
	F = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto q
	}
	H = *I(p.Add(a, u(e)))
	J = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto c
d:
	m.G0 = b + 32
	return
b:
	Fn9058(m, g)
	a = m.M
	goto d
l:
	Fn58989(m, 888492, 517262, 2098)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto r
	}
	ad = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
o:
	ak = *I(p.Add(a, v(u(l0))+16))
	al = Fn9478(m, l1)
	a = m.M
	h = Fn59051(m, ak, l1, al+1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn53461(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ao == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = h
	goto b
}
func Fn54809(m *base.Module, l0 int32) {
	a := m.M
	var ab, d, E, o, F, q, G, ac, ad, H, K, ae, af, g, L, ag i
	var r, N, s, e, f, ah, O, P, Q, ai, t, R, aj, S, T, U i
	var h, ak, al, w, V, x, c, am, an, ao, k, ap, aq, ar, as, W i
	var X, at, y, l, au, av, z, Y, b, Z, aw, A, n, ax, B, aa i
	var ay, az i
	var C, D j
	_ = am
	ab = m.G0
	d = ab - 16
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if F == 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if G == 0 {
		goto i
	}
	ac = *I(p.Add(a, v(u(o))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	H = -1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad*(F+H))), 4, 4)))
	ae = *I(p.Add(a, v(u(q))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ae+af*(G+H))), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	r = 0
	N = ag
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if s != L {
		r = s
		N = s
		goto j
	}
	if r == 0 {
		goto d
	}
	e = L
	f = r
e:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	P = *I(p.Add(a, u(K)))
	if O == P {
		b = e
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	t = O
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	if v(C) <= v(D) {
		goto l
	}
	S = 8
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t+S)), 0, 4)))
	if T != P {
		t = T
		goto k
	}
	if C != D {
		b = e
		goto c
	}
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = 0
	V = al
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if x != ak {
		w = x
		V = x
		goto o
	}
	if w == 0 {
		b = e
		goto c
	}
	c = w
f:
	am = Fn59005(m, U, d+8, c+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if ao != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(d))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	switch ap {
	case 0:
		goto g
	case 1, 3:
		goto b
	case 2:
		goto p
	default:
	}
	Fn58989(m, 0, 505868, 5729)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 16
	return
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if Z != b {
		goto q
	}
	aw = *I(p.Add(a, v(u(g))+4))
	A = f
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if n == aw {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if A == ax {
		A = n
		goto r
	}
	e = b
	f = n
	goto e
l:
	if v(D) <= v(C) {
		goto n
	}
	S = 4
	goto m
a:
	return
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	X = *I(p.Add(a, u(h)))
	if W != X {
		goto s
	}
	at = *I(p.Add(a, v(u(h))+4))
	y = c
t:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if l == at {
		goto u
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if base.B2i32(y == au) == 0 {
		c = l
		goto f
	}
	y = l
	goto t
v:
	*I(p.Add(a, v(u(k))+24)) = 0
	goto b
g:
	Fn59003(m, U, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9058(m, k)
	a = m.M
	goto b
p:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	switch aq + -2 {
	case 0:
		goto g
	case 1:
		goto v
	default:
		goto b
	}
s:
	z = W
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if Y != X {
		z = Y
		goto w
	}
	c = z
	goto f
u:
	av = *I(p.Add(a, u(g)))
	b = av
	goto c
q:
	B = Z
x:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if aa != b {
		B = aa
		goto x
	}
	e = b
	f = B
	goto e
}
func Fn54993(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, b, R, S, z, q, r, s, A, C, D, T, h, f, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, l, an, E, ao, ap, aq, ar, d i
	var as, at, t, au, w, g, n, o, c, F, G, H, K, L, N, O j
	var e, x, y j
	_, _, _ = Z, al, aq
	P = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = 32
	*J(p.Add(a, v(u(l3))+8)) = 0
	*J(p.Add(a, u(l3))) = 9223372036854775807
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 1641
	*I(p.Add(a, v(u(b))+16)) = 339915
	as = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = as
	Fn52839(m, R+88, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	q = *I(p.Add(a, v(u(l0))+80))
	if z == q {
		goto d
	}
	r = -1
	s = q
	A = -2043
e:
	C = A + 2043
	D = r + 1
	at = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if v(l2) <= v(at) {
		goto f
	}
	if u(r+2) < u((z-q)>>3) {
		r = D
		s = s + 8
		A = C
		goto e
	}
f:
	T = 0
	h = *I(p.Add(a, k[34]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(88), 4))), u(T))
	f = 1
	V = base.AtomicLoad32_8u(m, h, i(116))
	if V != f {
		goto g
	}
	W = 0
	base.AtomicStore32_8(m, h, i(116), W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	Fn57688(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = aa + 1
g:
	t = base.I64_extend_i32_u(C)
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ab = *I(p.Add(a, v(u(l0))+84))
	ac = *I(p.Add(a, v(u(l0))+80))
	if u(D) < u((ab-ac)>>3+-1) {
		goto h
	}
	w = au
i:
	if v(w) < v(t) {
		d = f
		goto a
	}
	g = t
	n = w
j:
	o = j(v(n-g)>>1) + g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = o
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = ad
	ae = *I(p.Add(a, k[34]))
	af = Fn54994(m, ae, l1, b+48, 32, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	ah = Fn54995(m, l1, b+48, 32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto c
	}
	d = 0
a:
	m.G0 = b + 64
	return d
b:
	return 0
d:
	am = 0
	l = *I(p.Add(a, k[34]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(88), 4))), u(am))
	an = base.AtomicLoad32_8u(m, l, i(116))
	if an != 1 {
		d = P
		goto a
	}
	E = 0
	base.AtomicStore32_8(m, l, i(116), E)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4)))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = ar + 1
	d = E
	goto a
h:
	w = t + 2042
	goto i
c:
	c = *J(p.Add(a, v(u(b))+24))
	F = 56
	G = 65280
	H = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	e = c<<(uint(F)%64) | c&G<<(uint(H)%64) | (c&K<<(uint(L)%64) | c&N<<(uint(O)%64)) | (j(v(c)>>(uint(O)%64))&N | j(v(c)>>(uint(L)%64))&K | (j(v(c)>>(uint(H)%64))&G | j(v(c)>>(uint(F)%64))))
	if v(e) < v(l2) {
		goto k
	}
	*J(p.Add(a, v(u(l3))+8)) = o
	*J(p.Add(a, u(l3))) = e
	aj = i(*B(p.Add(a, v(u(b))+22)))
	ak = i(*B(p.Add(a, v(u(b))+23)))
	*I(p.Add(a, v(u(l3))+16)) = aj<<8 | ak + 32
k:
	if n == g {
		d = f
		goto a
	}
	if e == l2 {
		d = f
		goto a
	}
	al = base.B2i32(v(l2) < v(e))
	if v(l2) < v(e) {
		goto l
	}
	x = o + 1
m:
	if v(l2) < v(e) {
		goto n
	}
	y = n
o:
	if v(x) <= v(y) {
		g = x
		n = y
		goto j
	}
	d = f
	goto a
l:
	x = g
	goto m
n:
	y = o + -1
	goto o
}
func Fn55466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, A, C, D, n, E, o, q, F, G, H, J, e, K i
	var L, N, O, P, Q, R, f, S, T, V, W, X, Y, Z, aa, ab i
	var r, g, ac, ad, ae, af, ag, ah, ai, h, aj, ak, al, am, an, ao i
	var l, k, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var s, t, aD, aE, aF, w, x, aG, d i
	var aH, aI, aJ, aK, aL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, P, T, X, ad, ag, ak, an, aq, at, av, ax, az, aB, aE
	y = m.G0
	c = y - 160
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(C != 2))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if n != 0 {
		q = n
		goto c
	}
	E = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if o == 0 {
		goto d
	}
	q = o
c:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(6288), 4)))))
	if F != 0 {
		goto e
	}
d:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 6936, 4)))
	if J != 1317 {
		goto f
	}
e:
	e = Fn52838(m, c+8, 3, 13459)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	L = Fn9639(m, e+4, 466812, 45)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	aE = Fn59015(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = 1317
	x = 0
	Fn52178(m, w, x, x)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = w
b:
	m.G0 = c + 160
	return d
f:
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18409552), 4)))))
	if R != 2 {
		goto h
	}
	f = Fn52838(m, c+8, 3, 13459)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	T = Fn9639(m, f+4, 881894, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aB = Fn59015(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = 3633
	t = 0
	Fn52178(m, s, t, t)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		d = s
		goto b
	}
a:
	return 0
g:
	O = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn59015(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
h:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if ab != 4 {
		goto j
	}
	r = 0
	*B(p.Add(a, u(l2))) = b(r)
	g = Fn52838(m, c+8, 3, 13459)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	ad = Fn9639(m, g+4, 393128, 61)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	az = Fn59015(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = r
	goto b
i:
	W = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn59015(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
j:
	ai = i(*B(p.Add(a, u(l2))))
	if ai != 0 {
		goto l
	}
	h = Fn52838(m, c+8, 3, 13459)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	ak = Fn9639(m, h+4, 385492, 67)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto m
	}
	ax = Fn59015(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = 0
	goto b
k:
	af = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = Fn59015(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
l:
	l = 0
	if l1 == l {
		d = l
		goto b
	}
	k = Fn52838(m, c+8, 3, 13459)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	aq = Fn9639(m, k+4, 69199, 38)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	av = Fn59015(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = l
	goto b
m:
	am = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = Fn59015(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
n:
	as = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn59015(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
}
func Fn55783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, g, h, z, l, A, e, C, n, D, E, o, F, G, H i
	var K, L, N, O, q, P, Q, c, R, S, T, V, W, r, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, s, d, aj, ak, t, w i
	var al, am, x, an, ao, ap, f, aq i
	var ar j
	_, _, _, _, _, _, _ = Q, aa, ad, ah, ai, al, ao
	y = m.G0
	b = y - 864
	m.G0 = b
	g = 47
	h = Fn9470(m, l0, g)
	a = m.M
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if z == g {
		goto d
	}
	l = 0
e:
	if l != 0 {
		goto f
	}
	f = 10
c:
	m.G0 = b + 864
	return f
g:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn53983(m, l0, b+656, 193, b+64, 584)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn57816(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = b + 656
	D = Fn9478(m, n)
	a = m.M
	Fn57818(m, e, 404334, n, D, 1, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = b + 64
	F = Fn9478(m, o)
	a = m.M
	Fn57818(m, e, 404565, o, F, 1, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9478(m, l1)
	a = m.M
	Fn57818(m, e, 399420, l1, H, 1, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18406892, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 860, 4))) = 3033
	*I(p.Add(a, v(u(b))+856)) = 506096
	ar = *J(p.Add(a, v(u(b))+856))
	*J(p.Add(a, v(u(b))+56)) = ar
	Fn58611(m, N, L, b+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = Fn55774(m, e, 1977171, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	c = *I(p.Add(a, k[36]))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if R != 0 {
		goto h
	}
	S = 0
	base.AtomicStore32_8(m, c, i(5), S)
h:
	T = 0
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if V == T {
		goto i
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if W != -268435456 {
		goto j
	}
i:
	r = 536870912
	X = 0
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(r)))
	if Y+r <= X {
		goto g
	}
	Z = base.AtomicLoad32_8u(m, c, i(4))
	if Z != 1 {
		goto b
	}
	aa = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = ae + 1
b:
	s = 10
	if q == 50 {
		goto k
	}
	d = q
l:
	if d == 10 {
		f = s
		goto c
	}
	aj = Fn59013(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = l1
	t = 114175
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = b + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = b + 656
	*I(p.Add(a, v(u(b))+28)) = aj
	*I(p.Add(a, v(u(b))+20)) = t
	*I(p.Add(a, v(u(b))+16)) = l1
	if d == 35 {
		goto m
	}
	w = 9359917
n:
	*I(p.Add(a, v(u(b))+24)) = w
	al = Fn9423(m, l2, l3, 1025770, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = *I(p.Add(a, k[37]))
	Fn59098(m, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = l2
	ao = Fn9386(m, x, 1562823, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = d
	goto c
d:
	l = h
	goto e
a:
	return 0
j:
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if af == -536870912 {
		goto o
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ag != -805306368 {
		goto p
	}
o:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
p:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
k:
	d = s
	goto l
m:
	w = 482208
	goto n
}
func Fn56046(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, ba, c, aj, ak, al, bb, bc, am, bd, be, h, bf, bg, bh, bi i
	var t, an, bj, ao, j, bk, ap, bl, bm, bn, w, aq, bo, n, ar, x i
	var as, y, z, at, A, C, au, E, av, F, aw, ax, ay, az, aA, bp i
	var bq, aB, G, H, aC, J, aD, K, aE, aF, o, br, L, bs, bt, aG i
	var bu, aH, aI, bv, bw, aJ, bx, by, bz, aK, bA, bB, bC, bD, bE, k i
	var bF, e, l, bG, N, bH, O, P, bI, aL, q, aM, bJ, bK, Q, bL i
	var aN, R, S, aO, T, aP, V, aQ, aR, aS, r, W, aT, X, Y, aU i
	var Z, aV, aa, aW, aX, bM, bN, ab, ac, aY, ad, aZ, ae, a0, a1, af i
	var ag, a2, ah, a3, ai, a4, a5, g, bO, bP, a6, bQ, a7, a8, bR, bS i
	var a9, bT, bU, f i
	_ = bh
	s = 0
	ba = m.G0
	c = ba - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l3
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l2
	*I(p.Add(a, v(u(c))+16)) = l4
	if base.F64_le(l2, d(0)) != 0 {
		f = s
		goto b
	}
	if base.F64_gt(l2, d(100)) != 0 {
		f = s
		goto b
	}
	if l4 != 0 {
		f = s
		goto b
	}
	aj = 0
	if l5 == aj {
		t = aj
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ak == 0 {
		goto k
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 44, 4)))
	if al != 0 {
		am = al
		goto l
	}
k:
	bb = m.G1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+384)), 0, 4)))
	am = bc
l:
	Fn52817(m, l0, am)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 12, 4)))
	Fn58913(m, h, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	if bg < 1 {
		t = h
		goto e
	}
	bh = Fn58901(m, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	t = h
e:
	an = Fn58187(m, 1, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = an
	ao = 208
	if an == 0 {
		f = ao
		goto b
	}
	j = Fn52921(m, 0, c+12, c+20, c+24, c+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
	ap = *I(p.Add(a, v(u(c))+12))
	bl = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426144), 4))), base.Ui32(ap)))
	if u(bl) < u(ap) {
		goto n
	}
	f = 128
b:
	m.G0 = c + 32
	return f
a:
	return 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	w = bn + 132
	aq = 0
	bo = m.G0
	n = bo - 16
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if u(x) <= u(ar) {
		aA = aq
		goto f
	}
	as = 0
	y = ar
	z = -1
o:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if at == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = at
	A = 0
	C = n + 8
q:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if au == 0 {
		goto r
	}
	E = 0
	av = z - A
s:
	F = 1
	aw = av + F
	if i(u(au)>>(uint(E)%32))&F == 0 {
		E = E + F
		av = aw
		goto s
	}
	o = aw
g:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(br) <= u(o) {
		goto h
	}
	L = o
t:
	Fn56006(m, l0, L)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(l0))+504))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 49, 1))))
	if bu&32 == 0 {
		goto u
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	if aH == 0 {
		goto v
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 44, 4)))
	if aI != 0 {
		aJ = aI
		goto w
	}
v:
	bv = m.G1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+384)), 0, 4)))
	aJ = bw
w:
	bx = *I(p.Add(a, v(u(aG))+20))
	*I(p.Add(a, u(c))) = bx
	Fn52877(m, aJ, 2, 1814, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = 155
	goto b
n:
	Fn58989(m, 165435, 340653, 306)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	a6 = Fn58221(m, j+16, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if a6 != 10 {
		goto x
	}
	f = 0
	goto b
i:
	o = -1
	goto g
f:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bq = *I(p.Add(a, v(u(w))+8))
	aB = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = bp & (bq ^ aB)
	G = aq
	H = aA + aB
y:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+12+G)), 0, 1))))
	if aC == 0 {
		goto z
	}
	J = 0
	aD = H
A:
	K = 1
	aE = aD + K
	if i(u(aC)>>(uint(J)%32))&K == 0 {
		J = J + K
		aD = aE
		goto A
	}
	o = aE
	goto g
B:
	aA = ay << 5
	goto f
p:
	ay = as + 1
	az = y + 4
	if u(az) < u(x) {
		as = ay
		y = az
		z = z + 32
		goto o
	}
	goto B
r:
	ax = A + -8
	if ax != -32 {
		A = ax
		C = C + 1
		goto q
	}
	goto i
z:
	aF = G + 1
	if aF != 4 {
		G = aF
		H = H + 8
		goto y
	}
	goto i
u:
	Fn52891(m, l0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+504))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 100, 4)))
	bC = Fn58286(m, j, t, bB, aK)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		f = ao
		goto b
	}
	bE = *I(p.Add(a, v(u(l0))+564))
	k = bE + 132
	bF = m.G0
	e = bF - 16
	l = L + 1
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if u(bG) <= u(l) {
		g = -1
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	bH = *I(p.Add(a, u(k)))
	O = i(u(l) >> 5)
	P = bH + O<<2
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = bI
	aL = 3
	q = i(u(l)>>(uint(aL)%32)) & aL
	if q == 0 {
		goto j
	}
	if q == 0 {
		goto j
	}
	base.MemoryFill(m, e+8, i(0), q)
j:
	aM = e + 8 | q
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	bK = bJ & (i(255) << (uint(l&7) % 32))
	*B(p.Add(a, u(aM))) = b(bK)
	Q = *I(p.Add(a, v(u(e))+8))
	if P != N {
		goto C
	}
	bL = *I(p.Add(a, v(u(k))+8))
	aN = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = Q & (bL ^ aN)
	R = 0
	S = l&-32 + aN
D:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+R)), 0, 1))))
	if aO == 0 {
		goto E
	}
	T = 0
	aP = S
F:
	V = 1
	aQ = aP + V
	if i(u(aO)>>(uint(T)%32))&V == 0 {
		T = T + V
		aP = aQ
		goto F
	}
	g = aQ
c:
	bO = *I(p.Add(a, v(u(l0))+572))
	if u(g) < u(bO) {
		L = g
		goto t
	}
	goto h
d:
	g = -1
	goto c
C:
	if Q != 0 {
		goto G
	}
	aS = P
	r = O<<5 | 31
H:
	W = aS + 4
	if u(N) <= u(W) {
		goto I
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aT == 0 {
		aS = W
		r = r + 32
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aT
	X = 0
	Y = r
J:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+X)), 0, 1))))
	if aU == 0 {
		goto K
	}
	Z = 0
	aV = Y
L:
	aa = 1
	aW = aV + aa
	if i(u(aU)>>(uint(Z)%32))&aa == 0 {
		Z = Z + aa
		aV = aW
		goto L
	}
	g = aW
	goto c
E:
	aR = R + 1
	if aR != 4 {
		R = aR
		S = S + 8
		goto D
	}
	goto d
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = Q
	af = 0
	ag = O<<5 + -1
M:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+af)), 0, 1))))
	if a2 == 0 {
		goto N
	}
	ah = 0
	a3 = ag
O:
	ai = 1
	a4 = a3 + ai
	if i(u(a2)>>(uint(ah)%32))&ai == 0 {
		ah = ah + ai
		a3 = a4
		goto O
	}
	g = a4
	goto c
I:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bN = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bM & (bN ^ -1)
	ab = 0
	ac = e + 12
P:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if aY == 0 {
		goto Q
	}
	ad = 0
	aZ = r - ab
R:
	ae = 1
	a0 = aZ + ae
	if i(u(aY)>>(uint(ad)%32))&ae == 0 {
		ad = ad + ae
		aZ = a0
		goto R
	}
	g = a0
	goto c
K:
	aX = X + 1
	if aX != 4 {
		X = aX
		Y = Y + 8
		goto J
	}
	goto d
Q:
	a1 = ab + -8
	if a1 != -32 {
		ab = a1
		ac = ac + 1
		goto P
	}
	goto d
N:
	a5 = af + 1
	if a5 != 4 {
		af = a5
		ag = ag + 8
		goto M
	}
	goto d
x:
	a7 = *I(p.Add(a, v(u(l0))+8))
	if a7 == 0 {
		goto S
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 44, 4)))
	if a8 != 0 {
		a9 = a8
		goto T
	}
S:
	bR = m.G1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+384)), 0, 4)))
	a9 = bS
T:
	bT = Fn52799(m, a6, 0, a9)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = bT
	goto b
}
func Fn56566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, k, z, c, l, f, n, A, C, D, E, F, G, H, K, L i
	var g, N, o, q, O, P, Q, R, d, S, T, U, V, W, r, X i
	var Y, Z, aa, s, ab, ac, ad, ae, e i
	var t, h, w, x, af j
	_ = T
	y = l2
	k = 0
	z = m.G0
	c = z - 400
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 391, 1))) = b(y)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if l&256 == k {
		e = k
		goto b
	}
	f = 0
	*I(p.Add(a, v(u(c))+40)) = f
	n = *I(p.Add(a, u(l1)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	if t == 0 {
		goto d
	}
	h = t
e:
	*J(p.Add(a, v(u(c))+32)) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	D = m.T0[C].(func(*base.Module, i, j) i)(m, l0, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = f
		goto b
	}
	w = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(c))+376)) = w
	x = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(c))+368)) = x
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	H = m.T0[G].(func(*base.Module, i, j, j) i)(m, l0, w, x)
	a = m.M
	if H == 0 {
		e = f
		goto b
	}
	if l&240 != 32 {
		g = -1
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4))) = l1 + 56
	K = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = i(u(K) >> 3)
	L = Fn56943(m, c+392, 0)
	a = m.M
	g = L
f:
	*I(p.Add(a, v(u(c))+28)) = g
	Fn56568(m, l1, g, c+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = c + 224
	q = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, v(u(c))+220)) = q
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, l0, o, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = 11173892
	*I(p.Add(a, v(u(c))+20)) = 23832
	*I(p.Add(a, v(u(c))+364)) = l1
	d = Fn9012(m, 68)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	*I(p.Add(a, v(u(d))+4)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = c + 40
	*I(p.Add(a, v(u(d))+60)) = c + 364
	*I(p.Add(a, v(u(d))+56)) = c + 368
	*I(p.Add(a, v(u(d))+52)) = c + 376
	*I(p.Add(a, v(u(d))+48)) = c + 32
	*I(p.Add(a, v(u(d))+44)) = c + 220
	*I(p.Add(a, v(u(d))+40)) = c + 224
	*I(p.Add(a, v(u(d))+36)) = c + 44
	*I(p.Add(a, v(u(d))+32)) = c + 48
	*I(p.Add(a, v(u(d))+28)) = c + 28
	*I(p.Add(a, v(u(d))+24)) = c + 188
	*I(p.Add(a, v(u(d))+20)) = c + 192
	*I(p.Add(a, v(u(d))+16)) = c + 200
	*I(p.Add(a, v(u(d))+8)) = c + 208
	*I(p.Add(a, u(d))) = c + 391
	*I(p.Add(a, v(u(c))+12)) = d
	T = Fn56887(m, l1, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto g
	}
	aa = *I(p.Add(a, v(u(c))+24))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if s == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(c))+12))
	m.T0[s].(func(*base.Module, i))(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
c:
	ae = *I(p.Add(a, v(u(c))+40))
	e = ae
b:
	m.G0 = c + 400
	return e
d:
	h = base.I64_extend_i32_u(n) | 281474976710656
	goto e
a:
	return 0
g:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if r == 0 {
		goto i
	}
	X = *I(p.Add(a, v(u(c))+12))
	m.T0[r].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, c, f, Y, A, Z, aa, ab, ac, ad, ae, C, e, D, g, E i
	var l, n, o, F, G, K, L, N, q, r, af, d, ag, ah, ai, aj i
	var ak, al, am, s, t, an, ao, O, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, P, w, x, y, Q, R, T i
	var V, W, z, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ j
	_, _, _, _ = ad, an, ap, as
	X = m.G0
	c = X - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	switch aa {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	Fn58989(m, 0, 510431, 760)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	return
c:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aI {
		goto b
	}
	aJ = *I(p.Add(a, v(u(c))+16))
	aK = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
	goto b
j:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aD {
		goto k
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
k:
	P = *I(p.Add(a, v(u(c))+12))
	if P+E != D {
		goto c
	}
	w = 0
	if g == w {
		z = w
		goto d
	}
	x = r + P
	y = A
	Q = g
l:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if R != T {
		goto m
	}
	V = 1
	W = Q + -1
	if W != 0 {
		x = x + V
		y = y + V
		Q = W
		goto l
	}
	z = w
d:
	if z != 0 {
		goto c
	}
	*U(p.Add(a, u(c))) = u(aM)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn53938(m, aG, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto n
	}
	goto b
a:
	az = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aA {
		goto o
	}
	aB = *I(p.Add(a, v(u(c))+16))
	aC = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
n:
	return
e:
	D = Fn9478(m, l2)
	a = m.M
	g = Fn9478(m, A)
	a = m.M
	E = g + e
	if u(D) <= u(E) {
		goto b
	}
	l = 0
	if e == l {
		q = l
		goto f
	}
	n = c + 16
	o = l2
	F = e
p:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if G != K {
		goto q
	}
	L = 1
	N = F + -1
	if N != 0 {
		n = n + L
		o = o + L
		F = N
		goto p
	}
	q = l
f:
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	r = l2 + e
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if 9 < u(af+-48) {
		goto c
	}
	d = Fn9646(m, c, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	aM = Fn7979(m, d, c+12, 10)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto r
	}
	goto j
h:
	ad = 0
	ae = i(*H(p.Add(a, base.MemoryEA(m, 0, 408025, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 2))) = h(ae)
	C = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(C)
	aL = *J(p.Add(a, k[38]))
	*J(p.Add(a, v(u(c))+16)) = aL
	e = C
	goto e
i:
	*J(p.Add(a, v(u(c))+16)) = 8026651977782028579
	ab = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(ab)
	e = 8
	goto e
q:
	q = G - K
	goto f
g:
	am = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	if am == 0 {
		goto s
	}
	m.ExcPending = 1
	goto a
r:
	ai = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(d)))
	al = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto g
s:
	s = i(aO)
	m.G0 = c
	t = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 11178044
	*I(p.Add(a, u(t))) = 0
	an = Fn9026(m, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if O != 3 {
		goto u
	}
	ap = Fn9042(m, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
u:
	as = Fn9042(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if O != 2 {
		goto v
	}
	Fn9043(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
v:
	Fn58989(m, 0, 510431, 793)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aw = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		{
			m.ExcTag = u(aw)
			m.ExcVals[0] = v(aP)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = R - T
	goto d
}
func Fn57331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, C, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T, W, X, Y, c, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, g, ai, e, h, aj, f, ak, al, am, an j
	var l, ao, n, o, ap, aq, ar, q, as, r, at, au, s, av j
	var t, w d
	_, _, _, _, _, _ = H, R, T, W, Z, aa
	x = m.G0
	b = x - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = 1159
	*I(p.Add(a, v(u(b))+136)) = 513418
	ac = *J(p.Add(a, v(u(b))+136))
	*J(p.Add(a, v(u(b))+120)) = ac
	Fn52839(m, l0+1600, b+120)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	ae = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	af = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	ag = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	ah = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < g {
		e = g
		goto b
	}
	ai = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	e = ai
b:
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < h {
		f = h
		goto c
	}
	aj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	f = aj
c:
	*I(p.Add(a, v(u(b))+132)) = 1171
	*I(p.Add(a, v(u(b))+128)) = 513418
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1652, 4)))
	al = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4))))
	am = *J(p.Add(a, v(u(b))+128))
	*J(p.Add(a, v(u(b))+112)) = am
	Fn52839(m, l0+2688, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2720, 8)))
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(B))
	C = base.AtomicLoad32_8u(m, l0, i(2716))
	if C != 1 {
		goto d
	}
	E = 0
	base.AtomicStore32_8(m, l0, i(2716), E)
	F = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = K + 1
d:
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(L))
	N = base.AtomicLoad32_8u(m, l0, i(1628))
	if N != 1 {
		goto e
	}
	O = 0
	base.AtomicStore32_8(m, l0, i(1628), O)
	P = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = S + 1
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = ak
	l = 496
	ao = base.I64_div_u_s(f, l)
	n = 4
	o = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f + ao<<(uint(n)%64) + o
	ap = base.I64_div_u_s(e, l)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = e + ap<<(uint(n)%64) + o
	T = 0
	aq = *J(p.Add(a, base.MemoryEA(m, 0, 18469328, 8)))
	*J(p.Add(a, v(u(b))+16)) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, 0, 18469336, 8)))
	*J(p.Add(a, v(u(b))+24)) = ar
	W = Fn9386(m, l1, 1556849, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = m.G0
	c = Y - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	q = 1000000000
	Z = Fn9115(m, 0, q, c+8)
	a = m.M
	as = *J(p.Add(a, v(u(c))+8))
	r = base.I64_div_u_s(as, q)
	m.G0 = c + 16
	at = *J(p.Add(a, v(u(l0))+2592))
	t = base.F64_convert_i64_s(r - at)
	au = *J(p.Add(a, v(u(l0))+2584))
	s = *J(p.Add(a, v(u(l0))+1216))
	*J(p.Add(a, u(b))) = s
	if base.F64_le(t, d(0)) != 0 {
		goto f
	}
	w = t
g:
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(base.F64_convert_i64_u(s-au), w)
	aa = Fn9386(m, l1, 1572256, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*J(p.Add(a, v(u(l0))+2592)) = r
		av = *J(p.Add(a, v(u(l0))+1216))
		*J(p.Add(a, v(u(l0))+2584)) = av
		m.G0 = b + 144
		return
	}
a:
	return
f:
	w = d(1)
	goto g
}
func Fn57430(m *base.Module, l0 int64) {
	a := m.M
	var H, c, e, J, n, K, s, L, g, o, q, t, w, N, O, P i
	var Q, f, x, R, y, T, d, U, V, W, r, X, h, Y, z, Z i
	var A, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, C, D, at, au, av, aw, l, ax, E, ay, F, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, G, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX j
	_, _, _, _, _, _, _, _, _ = O, Y, ap, at, ax, az, aG, aS, aU
	H = m.G0
	c = H - 304
	m.G0 = c
	e = c + 160
	J = m.G4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(K)
	s = n + -120
	if 89 < u(s) {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11141184, 4)))
	g = e
	o = L
	q = 127
f:
	if q == 0 {
		goto g
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		g = g + w
		o = o + w
		q = q + -1
		goto f
	}
c:
	P = i(*B(p.Add(a, u(e))))
	if P == 0 {
		goto h
	}
	Q = Fn9471(m, e, 276951)
	a = m.M
	if Q != 0 {
		goto d
	}
h:
	f = 0
i:
	x = e + f
	if 127 == f {
		goto j
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[39]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	y = f + 1
	if y != 14 {
		f = y
		goto i
	}
d:
	d = Fn15194(m, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn9639(m, d+8, 1497367, 22)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18411988, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, 0, 18411999, 1))))
	Y = base.B2i32(h < r)
	if h < r {
		goto k
	}
	z = 18411988
l:
	Z = *I(p.Add(a, k[40]))
	if h < r {
		goto m
	}
	A = h
n:
	aa = Fn9639(m, V, z, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9639(m, aa, 1512036, 12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn8127(m, ac, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1540250, 12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn8117(m, ag, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9639(m, ai, 1553613, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9478(m, e)
	a = m.M
	an = Fn9639(m, ak, e, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9639(m, an, 1475708, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *I(p.Add(a, k[41]))
	C = i(*S(p.Add(a, k[42])))
	if C < ar {
		goto o
	}
	D = C
p:
	if D == 0 {
		goto q
	}
	at = Fn7953(m, 18411976, 1536772, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
q:
	Fn15195(m, c, d+12, c+303)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ax = base.B2i32(l < 0)
	if l < 0 {
		goto r
	}
	E = c
s:
	ay = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto t
	}
	F = l
u:
	az = Fn7953(m, 18411976, E, F)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto v
	}
	aI = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aI {
		goto w
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
w:
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18416181, 1))) = b(aL)
	G = *I(p.Add(a, k[43]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+-12)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aM)), 0, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 9686584
	aO = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = aO
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < aP {
		goto x
	}
	aQ = *I(p.Add(a, v(u(d))+44))
	aR = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
x:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	aS = Fn8423(m, d+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = Fn8075(m, d+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.G0 = c + 304
	return
e:
	O = Fn9475(m, n, e, 128)
	a = m.M
	goto c
g:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(N)
	goto c
j:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(T)
	goto d
a:
	aF = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn15197(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
b:
	return
k:
	z = X
	goto l
m:
	A = Z
	goto n
o:
	D = as
	goto p
v:
	aB = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aC {
		goto y
	}
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
r:
	E = aw
	goto s
t:
	F = ay
	goto u
}
func Fn57444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, d, c, T, l, g, C, n, D, o, E, q, r, V, s i
	var F, h, G, W, X, H, Y, t, Z, e, K, w, f, aa, ab, ac i
	var L, x, N, y, z, ad, A, O, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, P, ao, ap, aq, ar, as, at, au i
	var av, Q, aw, ax, ay, az j
	_, _ = am, at
	R = 0
	S = m.G0
	d = S - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 146
	*I(p.Add(a, v(u(d))+8)) = 506742
	av = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = av
	Fn52839(m, c+1600, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1652, 4)))
	g = c + 1656
	if l == g {
		h = R
		goto c
	}
	C = 0
	n = l
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if D == 0 {
		goto e
	}
	o = D
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if E != 0 {
		o = E
		goto f
	}
	s = o
g:
	F = C + 1
	if s != g {
		C = F
		n = s
		goto d
	}
	h = F
c:
	Q = base.I64_extend_i32_u(h+1) * 40
	if base.I32_wrap_i64(j(v(Q)>>32)) != 0 {
		goto h
	}
	G = base.I32_wrap_i64(Q)
i:
	W = Fn9014(m, G)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = W
	if H == 0 {
		t = l
		goto j
	}
	Fn9016(m, H)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+1652))
	t = Y
j:
	if t != g {
		goto k
	}
	O = 0
l:
	if O == h {
		goto m
	}
	Fn58989(m, 151030, 506742, 160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	q = n
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != V {
		q = r
		goto n
	}
	s = r
	goto g
m:
	P = 0
	*I(p.Add(a, v(u(l0))+4)) = P
	*I(p.Add(a, u(l0))) = h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(P))
	ao = base.AtomicLoad32_8u(m, c, i(1628))
	if ao != 1 {
		goto o
	}
	ap = 0
	base.AtomicStore32_8(m, c, i(1628), ap)
	aq = *I(p.Add(a, v(u(c))+1604))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto p
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = au + 1
o:
	m.G0 = d + 16
	return 0
b:
	af = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ag = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(ag))
	ah = base.AtomicLoad32_8u(m, c, i(1628))
	if ah != 1 {
		goto q
	}
	ai = 0
	base.AtomicStore32_8(m, c, i(1628), ai)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = an + 1
q:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
h:
	G = -1
	goto i
k:
	Z = *I(p.Add(a, v(u(l0))+8))
	e = t
	K = 0
s:
	w = K + 1
	f = Z + w*40
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))) = aa
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	*B(p.Add(a, v(u(f))+32)) = b(ab)
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	ay = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(f))+24)) = ay
	*J(p.Add(a, v(u(f))+16)) = ax
	*J(p.Add(a, v(u(f))+8)) = aw
	ac = *I(p.Add(a, v(u(e))+28))
	*I(p.Add(a, u(f))) = ac
	L = *I(p.Add(a, v(u(e))+4))
	if L == 0 {
		goto t
	}
	x = L
u:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if N != 0 {
		x = N
		goto u
	}
	A = x
v:
	if A != g {
		e = A
		K = w
		goto s
	}
	O = w
	goto l
t:
	y = e
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != ad {
		y = z
		goto w
	}
	A = z
	goto v
r:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, D, O, am, P, Q, R, an, ao, ap, S, T, U, V, aq, ar i
	var W, X, d, as, C, l, x, Y, z, Z, E, n, aa, F, g, G i
	var y, A, J, o, K, j, ab, ac, ad, ae, q, L, at, au, av, aw i
	var ax, af, ay, az, r, s, f, aA, aB, aC, aD, aE, ag, aF, aG, t i
	var aH, e, aI, ah, ai, aJ, aj, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, w, N, a0, ak, a1, al i
	c = l1
	D = l2
	switch D + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	}
	Fn58989(m, 0, 513326, 275)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l3 == 0 {
		goto f
	}
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1089, 1))) = b(ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	S = -3
	if u(S) < u(ap+S) {
		goto f
	}
	T = *I(p.Add(a, v(u(l3))+552))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 520, 4)))
	if u(U+18) < 513 {
		W = T
		X = U
		goto j
	}
	V = Fn53450(m, l3+544)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 520, 4)))
	W = V
	X = ar
j:
	d = W + X
	as = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = (as - C) & l0
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	Y = 16
	z = i(*B(p.Add(a, v(u(l))+4)))
	Z = 24
	E = x<<(uint(Y)%32) | z<<(uint(Z)%32)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))))
	aa = 8
	F = E | n<<(uint(aa)%32)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	G = F | g
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 35, 1))))
	A = i(*B(p.Add(a, v(u(l))+34)))
	J = y<<(uint(Y)%32) | A<<(uint(Z)%32)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 1))))
	K = J | o<<(uint(aa)%32)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 37, 1))))
	ab = K | j
	if ab != 0 {
		goto k
	}
	if u(C) < 32769 {
		goto l
	}
	ac = 4194304
m:
	if u(C) < 16385 {
		goto n
	}
	ad = ac
o:
	ae = base.I32_div_u_s(ad, C)
	if u(G) < u(ae) {
		goto p
	}
	if u(G) < u(ae*3) {
		e = d
		goto q
	}
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	L = d + 1
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(j)
	r = L
	s = 1
a:
	f = r + s
	if 127 < u(G) {
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	t = 1
b:
	aH = *I(p.Add(a, v(u(l3))+1096))
	*I(p.Add(a, v(u(l3))+1096)) = aH + 1
	e = f + t
q:
	aI = *I(p.Add(a, k[44]))
	ah = (aI + -1) & l0
	ai = 8
	aJ = ah<<(uint(ai)%32) | i(u(ah&65280)>>(uint(ai)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(aJ)
	aj = e + 2
	if 127 < u(c) {
		goto t
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(c)
	w = 1
c:
	N = *I(p.Add(a, v(u(l3))+552))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 520, 4)))
	ak = aj + w - N
	*I(p.Add(a, v(u(N))+520)) = ak
	a1 = *I(p.Add(a, v(u(l3))+560))
	al = -16777217
	*I(p.Add(a, v(u(l3))+560)) = a1 - a0&al + ak&al
f:
	return
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(c)
	goto d
i:
	P = 24
	Q = 65280
	R = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c<<(uint(P)%32) | c&Q<<(uint(R)%32) | (i(u(c)>>(uint(R)%32))&Q | i(u(c)>>(uint(P)%32)))
	goto d
h:
	O = 8
	am = c<<(uint(O)%32) | i(u(c&65280)>>(uint(O)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(am)
	goto d
e:
	return
u:
	if 16383 < u(K) {
		goto v
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(j)
	at = o | 128
	*B(p.Add(a, v(u(d))+1)) = b(at)
	r = q
	s = 2
	goto a
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	q = d + 1
	if 127 < u(ab) {
		goto u
	}
	L = q
	goto r
l:
	ac = 2097152
	goto m
n:
	ad = 1048576
	goto o
v:
	if !(2097151 < u(J)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(j)
		*B(p.Add(a, v(u(d))+2)) = b(o)
		au = y | 192
		*B(p.Add(a, v(u(d))+1)) = b(au)
		r = q
		s = 3
		goto a
	}
	if !(15 < u(A&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(j)
		*B(p.Add(a, v(u(d))+3)) = b(o)
		*B(p.Add(a, v(u(d))+2)) = b(y)
		av = A | 224
		*B(p.Add(a, v(u(d))+1)) = b(av)
		r = q
		s = 4
		goto a
	}
	if !(u(K) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(j)
		aw = o & 251
		*B(p.Add(a, v(u(d))+1)) = b(aw)
		r = q
		s = 2
		goto a
	}
	if !(u(J) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(j)
		*B(p.Add(a, v(u(d))+2)) = b(o)
		ax = y & 253
		*B(p.Add(a, v(u(d))+1)) = b(ax)
		r = q
		s = 3
		goto a
	}
	af = 255
	if A&af == af {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(j)
		*B(p.Add(a, v(u(d))+3)) = b(o)
		*B(p.Add(a, v(u(d))+2)) = b(y)
		ay = 254
		*B(p.Add(a, v(u(d))+1)) = b(ay)
		r = q
		s = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(j)
	*B(p.Add(a, v(u(d))+4)) = b(o)
	*B(p.Add(a, v(u(d))+3)) = b(y)
	*B(p.Add(a, v(u(d))+2)) = b(A)
	az = 240
	*B(p.Add(a, v(u(d))+1)) = b(az)
	r = q
	s = 5
	goto a
s:
	if !(16383 < u(F)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(g)
		aA = n | 128
		*B(p.Add(a, u(f))) = b(aA)
		t = 2
		goto b
	}
	if !(2097151 < u(E)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(g)
		*B(p.Add(a, v(u(f))+1)) = b(n)
		aB = x | 192
		*B(p.Add(a, u(f))) = b(aB)
		t = 3
		goto b
	}
	if !(15 < u(z&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(g)
		*B(p.Add(a, v(u(f))+2)) = b(n)
		*B(p.Add(a, v(u(f))+1)) = b(x)
		aC = z | 224
		*B(p.Add(a, u(f))) = b(aC)
		t = 4
		goto b
	}
	if !(u(F) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(g)
		aD = n & 251
		*B(p.Add(a, u(f))) = b(aD)
		t = 2
		goto b
	}
	if !(u(E) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(g)
		*B(p.Add(a, v(u(f))+1)) = b(n)
		aE = x & 253
		*B(p.Add(a, u(f))) = b(aE)
		t = 3
		goto b
	}
	ag = 255
	if z&ag == ag {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(g)
		*B(p.Add(a, v(u(f))+2)) = b(n)
		*B(p.Add(a, v(u(f))+1)) = b(x)
		aF = 254
		*B(p.Add(a, u(f))) = b(aF)
		t = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(g)
	*B(p.Add(a, v(u(f))+3)) = b(n)
	*B(p.Add(a, v(u(f))+2)) = b(x)
	*B(p.Add(a, v(u(f))+1)) = b(z)
	aG = 240
	*B(p.Add(a, u(f))) = b(aG)
	t = 5
	goto b
t:
	if !(16383 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(c)
		aK = i(u(c)>>8) | 128
		*B(p.Add(a, v(u(e))+2)) = b(aK)
		w = 2
		goto c
	}
	if !(2097151 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
		aL = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+3)) = b(aL)
		aM = i(u(c)>>16) | 192
		*B(p.Add(a, v(u(e))+2)) = b(aM)
		w = 3
		goto c
	}
	if !(268435455 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(c)
		aN = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+4)) = b(aN)
		aO = i(u(c) >> 16)
		*B(p.Add(a, v(u(e))+3)) = b(aO)
		aP = i(u(c)>>24) | 224
		*B(p.Add(a, v(u(e))+2)) = b(aP)
		w = 4
		goto c
	}
	if !(u(c) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(c)
		aQ = i(u(c)>>8) & 251
		*B(p.Add(a, v(u(e))+2)) = b(aQ)
		w = 2
		goto c
	}
	if !(u(c) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
		aR = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+3)) = b(aR)
		aS = i(u(c)>>16) & 253
		*B(p.Add(a, v(u(e))+2)) = b(aS)
		w = 3
		goto c
	}
	if !(u(c) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(c)
		aT = 254
		*B(p.Add(a, v(u(e))+2)) = b(aT)
		aU = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+4)) = b(aU)
		aV = i(u(c) >> 16)
		*B(p.Add(a, v(u(e))+3)) = b(aV)
		w = 4
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(c)
	aW = 240
	*B(p.Add(a, v(u(e))+2)) = b(aW)
	aX = i(u(c) >> 8)
	*B(p.Add(a, v(u(e))+5)) = b(aX)
	aY = i(u(c) >> 16)
	*B(p.Add(a, v(u(e))+4)) = b(aY)
	aZ = i(u(c) >> 24)
	*B(p.Add(a, v(u(e))+3)) = b(aZ)
	w = 5
	goto c
}
func Fn57974(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var O, c, g, G, o, q, r, l, P, n, D, s, E, Q, R, S i
	var J, T, U, V, W, X, K, Y, L, Z, aa, ab, ac, t, ad, w i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, N i
	var x, at, y, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var z, d, e, f, A, C, aH, aI, aJ, aK, aL, F i
	var aM, aN, aO j
	_, _, _, _, _, _, _, _, _, _, _, _ = ae, ah, aj, am, ap, ar, au, aw, ay, aB, aE, aK
	O = m.G0
	c = O - 160
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	G = g + 54
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = 24
	r = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = o<<(uint(q)%32) | o&r<<(uint(l)%32) | (i(u(o)>>(uint(l)%32))&r | i(u(o)>>(uint(q)%32)))
	P = m.G0
	n = 16
	D = P - n
	m.G0 = D
	s = *I(p.Add(a, u(G)))
	E = Fn52942(m, D+l, s<<(uint(q)%32)|s&r<<(uint(l)%32)|(i(u(s)>>(uint(l)%32))&r|i(u(s)>>(uint(q)%32))))
	a = m.M
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 2))))
	*H(p.Add(a, v(u(l0))+8)) = h(Q)
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(E)))
	*I(p.Add(a, v(u(l0))+4)) = R&-131072 | S&131071
	J = l0 + 10
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+6)), 0, 1))))
	V = i(u(T<<(uint(n)%32)&16515072|U<<(uint(n)%32)&196608) >> (uint(n) % 32))
	*B(p.Add(a, u(J))) = b(V)
	m.G0 = D + n
	W = i(*H(p.Add(a, v(u(l0))+8)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+10)), 0, 1))))
	K = W | X<<16
	if K&131072 == 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	N = Y
f:
	aN = base.I64_rem_u_s(l1, base.I64_extend_i32_u(N&131071))
	if aN == 0 {
		goto g
	}
	x = Fn52838(m, c+8, 1, 12761)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	y = x + 4
	au = Fn9639(m, y, 1520732, 10)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = Fn8127(m, y, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = Fn9639(m, y, 1520831, 36)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = Fn8123(m, y, aA&131071)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aK = Fn59015(m, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 39
d:
	m.G0 = c + 160
	return F
e:
	L = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if (L^Z)&131071 != 0 {
		goto h
	}
	aa = 0
	ab = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	if (ab|ac<<16^K)&262143 == aa {
		N = L
		goto f
	}
h:
	t = Fn52838(m, c+8, 1, 12760)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	w = t + 4
	ae = Fn9639(m, w, 1520868, 10)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn8123(m, w, ag&131071)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = Fn9639(m, w, 1520777, 53)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, k[45]))
	am = Fn8123(m, w, al&131071)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ar = Fn59015(m, t)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		F = 39
		goto d
	}
a:
	return 0
c:
	ao = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn59015(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
g:
	aG = *I(p.Add(a, v(u(l0))+24))
	if aG != -1 {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	d = 24
	e = 65280
	f = 8
	*I(p.Add(a, v(u(l0))+32)) = z<<(uint(d)%32) | z&e<<(uint(f)%32) | (i(u(z)>>(uint(f)%32))&e | i(u(z)>>(uint(d)%32)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(l0))+28)) = A<<(uint(d)%32) | A&e<<(uint(f)%32) | (i(u(A)>>(uint(f)%32))&e | i(u(A)>>(uint(d)%32)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+38)), 0, 4)))
	*I(p.Add(a, v(u(l0))+24)) = C<<(uint(d)%32) | C&e<<(uint(f)%32) | (i(u(C)>>(uint(f)%32))&e | i(u(C)>>(uint(d)%32)))
	aH = Fn57975(m, l0, 0, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = aH
	goto d
b:
	aD = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn59015(m, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
i:
	Fn58989(m, 842565, 504628, 667)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, c, t, h, e, an, ao, ap, aq, ar, as, w, l, at, au, av i
	var x, aw, ax, y, z, ay, az, A, aA, C, aB, D, aC, n, aD, aE i
	var E, F, aF, aG, G, aH, H, aI, K, aJ, aK, aL, L, N, aM, aN i
	var O, aO, P, aP, Q, aQ, aR, aS, R, S, T, o, V, q, f, W i
	var aT, aU, X, Y, Z, aa, aV, aW, ab, ac, aX, ad, aY, aZ, a0, a1 i
	var a2, ae, r, g, a3, af, a4, ag, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd i
	var d, be, bf, ah, s, ai, bg, aj, ak, bh, bi, bj, bk, al j
	_, _ = as, a5
	am = m.G0
	c = am - 32
	m.G0 = c
	t = m.G1
	h = t + 528
	d = 0
h:
	e = 0
i:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ap = Fn58612(m, l0, l1, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto j
	}
	if d == 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = ar + base.I32_wrap_i64(d)
b:
	m.G0 = c + 32
	return
k:
	Fn58989(m, 206055, 500973, 69)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto k
l:
	Fn58598(m, r, c+20)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = d + 1
	goto h
m:
	W = Fn9143(m)
	a = m.M
	if W != 0 {
		goto n
	}
o:
	aU = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if X == aU {
		goto c
	}
	al = *J(p.Add(a, u(l2)))
	Y = 0
	Z = base.B2i32(X == 1)
p:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if Z&1 != 0 {
		ae = aa
		goto q
	}
	aV = m.G1
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV+504)), 0, 1))))
	if aW != 0 {
		goto d
	}
	ab = m.G1
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+504)), 0, 1))) = b(ac)
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+512)), 0, 1))))
	if aX&ac != 0 {
		goto d
	}
	ad = m.G1
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+512)), 0, 1))) = b(aY)
	aZ = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+508)), 0, 4))) = aZ
d:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(t+508)), 0, 4)))
	a1 = *I(p.Add(a, k[46]))
	a2 = base.I32_rem_u_s(a0, a1)
	ae = aa + a2<<2
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = al
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*J(p.Add(a, v(u(c))+8)) = al
	g = Fn58592(m, r, l0, 5, c+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = Y + 1
	a4 = *I(p.Add(a, k[46]))
	if u(a4) <= u(af) {
		goto r
	}
	ag = 0
	if g == ag {
		Y = af
		Z = ag
		goto p
	}
	*I(p.Add(a, v(u(c))+20)) = g
e:
	a5 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(4), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	a6 = *I(p.Add(a, u(l2)))
	a7 = *I(p.Add(a, v(u(l2))+4))
	a8 = Fn58612(m, l0, l1, a6, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	Fn58593(m, r, c+20)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = bb + base.I32_wrap_i64(d)
	goto b
j:
	as = base.AtomicFence(m)
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870652, 4)))
	if u(w) <= u(e) {
		q = w
		f = e
		goto f
	}
	l = e
s:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if at < 268435457 {
		goto t
	}
	au = *I(p.Add(a, k[47]))
	q = au
	f = l
f:
	if u(f) < u(q) {
		e = f
		goto i
	}
	goto m
a:
	return
u:
	q = V
	f = o
	goto f
t:
	av = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	if x == av {
		goto g
	}
	aw = m.G1
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+536)), 0, 1))))
	if ax != 0 {
		goto v
	}
	y = m.G1
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y+536)), 0, 1))) = b(z)
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+512)), 0, 1))))
	if ay&z == 0 {
		goto w
	}
	az = m.G1
	D = az + 508
x:
	aC = m.G1
	Fn53267(m)
	a = m.M
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC+528)), 0, 8))) = be
v:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ah = 0
	n = 14870720
	s = ah
	ai = ah
y:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(bf)>>(uint(s)%64)))&255<<6)), 0, 8)))
	aj = bg ^ ai
	ak = s + 8
	if ak != 64 {
		n = n + 8
		s = ak
		ai = aj
		goto y
	}
	aD = m.G1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+536)), 0, 1))))
	if aE != 0 {
		goto z
	}
	E = m.G1
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E+536)), 0, 1))) = b(F)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+512)), 0, 1))))
	if aF&F == 0 {
		goto A
	}
	aG = m.G1
	K = aG + 508
B:
	aJ = m.G1
	Fn53267(m)
	a = m.M
	bh = j(*U(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ+528)), 0, 8))) = bh
z:
	*J(p.Add(a, u(h))) = aj
	aK = m.G1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+536)), 0, 1))))
	if aL != 0 {
		goto C
	}
	L = m.G1
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L+536)), 0, 1))) = b(N)
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+512)), 0, 1))))
	if aM&N == 0 {
		goto D
	}
	aN = m.G1
	Q = aN + 508
E:
	aQ = m.G1
	Fn53267(m)
	a = m.M
	bi = j(*U(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ+528)), 0, 8))) = bi
C:
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	bj = *J(p.Add(a, u(h)))
	bk = base.I64_rem_u_s(bj, base.I64_extend_i32_u(x))
	R = aS * base.I32_wrap_i64(bk)
	if R == aR {
		goto g
	}
	S = R
F:
	T = S + -1
	if T != 0 {
		S = T
		goto F
	}
g:
	o = l + 1
	V = *I(p.Add(a, k[47]))
	if u(o) < u(V) {
		l = o
		goto s
	}
	goto u
w:
	A = m.G1
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A+512)), 0, 1))) = b(aA)
	C = A + 508
	aB = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aB
	D = C
	goto x
A:
	G = m.G1
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G+512)), 0, 1))) = b(aH)
	H = G + 508
	aI = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aI
	K = H
	goto B
D:
	O = m.G1
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O+512)), 0, 1))) = b(aO)
	P = O + 508
	aP = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aP
	Q = P
	goto E
n:
	aT = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+28)), 0, 4))) = W
	goto o
r:
	*I(p.Add(a, v(u(c))+20)) = g
	if g == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn58693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, z, c, d, e, A, C, D, g, E, o, F, f, G, q, H i
	var K, L, N, O, P, Q, R, S, T, r, U, h, s, t, w, W i
	var X, l, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap i
	var aq, ar, x, y, as, at, au, av, aw, ax, ay j
	_, _, _, _, _, _, _, _ = H, N, P, U, Z, ab, ao, at
	n = 0
	z = m.G0
	c = z - 176
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = aq
	*I(p.Add(a, v(u(c))+12)) = 52
	*I(p.Add(a, v(u(c))+8)) = 501370
	ar = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ar
	A = Fn53750(m, c+168, e+44, 2, n, n, c, l5, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	E = *I(p.Add(a, v(u(d))+8))
	if E == 2 {
		goto b
	}
	o = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(o) < u(i(u(F)>>4)) {
		goto f
	}
	f = Fn52838(m, c+8, 1, 12990)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 348
	*I(p.Add(a, v(u(f))+152)) = 515630
	*I(p.Add(a, u(f))) = 11200404
	q = f + 4
	H = Fn9639(m, q, 1513292, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, u(d)))
	N = Fn8123(m, q, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	ao = Fn59017(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	l = l2 + D
	Fn54503(m, g+46, l+34, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	ab = 112
	at = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aa, i(112), 8))), base.Ui64(base.I64_extend_i32_u(l4))))
	ac = *I(p.Add(a, k[48]))
	au = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ac, i(112), 8)))))
	ad = *I(p.Add(a, k[49]))
	ae = *I(p.Add(a, k[50]))
	if v(au) <= v(base.I64_extend_i32_u(ad*ae)) {
		goto d
	}
	Fn58505(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	Fn57542(m, g+38+i(u(ag)>>2)&1073741820+34, av, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aw = *J(p.Add(a, v(u(l0))+56))
	Fn57542(m, l+8, aw, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*B(p.Add(a, v(u(d))+12)))
	if aj != 0 {
		goto g
	}
	Fn57541(m, l+16, 0, 2, l5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	Fn58965(m, l0, l, d, l5, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if am != -1 {
		goto h
	}
	ax = *J(p.Add(a, v(u(d))+192))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 8))) = ax
	ay = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = ay
	an = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 1))) = b(an)
h:
	m.G0 = c + 176
	return
f:
	Fn57541(m, g+o<<2+72, -1, 4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427041, 1))))
	if T&1 == S {
		goto e
	}
	r = 0
	U = 18443224
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(18443224), 8)))))
	y = x + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, r, i(18443224), 8))), v(y))
	as = *J(p.Add(a, base.MemoryEA(m, 0, 18443240, 8)))
	if as < x {
		goto e
	}
	*J(p.Add(a, k[51])) = y
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 4)))
	s = 24
	t = 65280
	w = 8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	Fn57541(m, g+42, h<<(uint(s)%32)|h&t<<(uint(w)%32)|(i(u(h)>>(uint(w)%32))&t|i(u(h)>>(uint(s)%32)))+W, 4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
c:
	m.ExcPending = 0
	m.G0 = c
	P = Fn59017(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58717(m *base.Module) {
	a := m.M
	var g, x, c, y, z, A, C, D, d, h, l, n, o, e, E, F i
	var G, H, K, L, N, O, P, Q, R, q, f, S, T, r, W, b i
	var X, Y, Z, aa, s, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an i
	var ao, ap, t, w, aq j
	_, _, _, _, _, _, _, _ = F, K, Q, W, ad, ag, ak, al
	g = 0
	x = m.G0
	c = x - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 9916788
	*I(p.Add(a, v(u(c))+168)) = 22829
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	Fn55720(m, y+80, g, g, c+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	*I(p.Add(a, v(u(c))+12)) = 2556
	*I(p.Add(a, v(u(c))+8)) = 515630
	ao = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ao
	Fn58611(m, C+8, A, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, k[52]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	if 4 < u(h) {
		goto d
	}
	if i(1)<<(uint(h)%32)&25 != 0 {
		goto e
	}
d:
	l = *I(p.Add(a, v(u(d))+92))
	n = *I(p.Add(a, v(u(d))+84))
	if n == 0 {
		goto f
	}
	if l != 2 {
		goto g
	}
	o = n + -1
	*I(p.Add(a, v(u(d))+84)) = o
	if o != 0 {
		f = d
		goto h
	}
	e = Fn52838(m, c+8, 3, 13008)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	F = Fn9639(m, e+4, 423050, 14)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	Q = Fn59015(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = *I(p.Add(a, k[52]))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 92, 4))) = 1
	f = q
h:
	S = 0
	T = i(*B(p.Add(a, k[53])))
	if T&4 == S {
		b = f
		goto b
	}
	r = 0
	W = 18444184
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(18444184), 8)))))
	w = t + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, r, i(18444184), 8))), v(w))
	aq = *J(p.Add(a, k[54]))
	if t < aq {
		b = f
		goto b
	}
	*J(p.Add(a, k[54])) = w
	b = f
b:
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if X != 0 {
		goto j
	}
	Y = 0
	base.AtomicStore32_8(m, b, i(13), Y)
j:
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if Z == 0 {
		goto k
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if aa != -268435456 {
		goto l
	}
k:
	s = 536870912
	ab = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(s)))
	if ab+s <= 0 {
		goto m
	}
	ac = base.AtomicLoad32_8u(m, b, i(12))
	if ac != 1 {
		goto c
	}
	ad = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(12), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, k[35]))
	*I(p.Add(a, k[35])) = ah + 1
c:
	Fn58523(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = c + 176
		return
	}
a:
	return
f:
	if l == 1 {
		b = d
		goto b
	}
	Fn58989(m, 843593, 515630, 2582)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 0, 515630, 2562)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 835733, 515630, 2570)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59015(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if ai == -536870912 {
		goto n
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if aj != -805306368 {
		goto o
	}
n:
	ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(i(536870912))))
	goto c
o:
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(i(1))))
	goto c
}
func Fn59112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, q, C, D, ab, E, g, k, ac, F, ad, r, s, e, f, G i
	var K, L, N, O, ae, w, af, ag, ah, l, t, P, ai, x, n, y i
	var Q, R, z, S, aj, ak, al, am, b, T, U, V, an, ao, ap, W i
	var aq, c, d, o i
	var A, ar, X, Y, Z, as j
	aa = m.G0
	q = aa - 16
	m.G0 = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = base.B2i32(l2 == 0) | base.B2i32(C != 15)
	if D != 0 {
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ab != 0 {
		o = 0
		goto b
	}
	*I(p.Add(a, u(l3))) = 0
h:
	g = 0
	k = 1
	if l0 == g {
		c = k
		d = g
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ac != 1919252592 {
		c = k
		d = g
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if F != 0 {
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if ad != 0 {
		goto d
	}
	c = 66306
	d = g
a:
	*I(p.Add(a, u(l3))) = c
	o = d
b:
	m.G0 = q + 16
	return o
g:
	E = 0
	if E < C {
		o = E
		goto b
	}
	goto h
d:
	if l1 == 0 {
		c = k
		d = g
		goto a
	}
	if l2 == 0 {
		c = k
		d = g
		goto a
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if base.B2i32(s == r)&base.B2i32(r < e) != 0 {
		c = k
		d = r
		goto a
	}
	if e < 0 {
		c = k
		d = r
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if F == 0 {
		goto i
	}
	K = 0
	if G&255 != 0 {
		goto j
	}
	L = 128
k:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8)))
	if A == -1 {
		l = K
		goto e
	}
	N = *I(p.Add(a, v(u(f))+16))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	if ae != 0 {
		goto l
	}
	l = base.I32_wrap_i64(A)
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if t == l {
		b = K
		goto c
	}
	P = t - l
	ai = *I(p.Add(a, v(u(l0))+24))
	x = ai + l<<1
	n = 0
	y = s
m:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if t != -1 {
		goto f
	}
	if Q&65535 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+28)) = l + n
	b = n
c:
	if b < e {
		goto n
	}
	if b == e {
		goto o
	}
	T = 15
p:
	*I(p.Add(a, u(l3))) = T
	U = *I(p.Add(a, u(l1)))
	if U == 0 {
		goto q
	}
	*I(p.Add(a, u(l1))) = U + e<<1
	W = 0
r:
	*I(p.Add(a, u(l2))) = W
q:
	if D != 0 {
		o = b
		goto b
	}
	aq = *I(p.Add(a, u(l3)))
	if 0 < aq {
		o = b
		goto b
	}
	c = 15
	d = b
	goto a
i:
	if G&255 == 0 {
		goto s
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8)))
	Z = ar
t:
	S = *I(p.Add(a, v(u(f))+16))
	as = *J(p.Add(a, v(u(f))+24))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	al = m.T0[ak].(func(*base.Module, i, j, j, i, i, i) i)(m, S, Z, as, s, e, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto u
	}
	b = al
	goto c
j:
	L = 120
	goto k
l:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = w
	af = *I(p.Add(a, v(u(O))+28))
	ag = m.T0[af].(func(*base.Module, i, j, j, i, i, i) i)(m, N, 0, A, w, w, q+12)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		l = ag
		goto e
	}
u:
	return 0
f:
	if e <= n {
		goto v
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(Q)
w:
	R = 2
	z = n + 1
	if P != z {
		x = x + R
		n = z
		y = y + R
		goto m
	}
	b = z
	goto c
v:
	if t < 1 {
		goto w
	}
	b = P
	goto c
s:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
	if X == -1 {
		goto x
	}
	Y = X
y:
	Z = Y
	goto t
x:
	Y = 0
	goto y
n:
	V = b << 1
	an = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(s+V)), 0, 2))) = h(an)
	ao = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ao + V
	ap = *I(p.Add(a, u(l2)))
	W = ap - b
	goto r
o:
	T = -124
	goto p
}
func Fn60016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, q, r, b, x, V, y, z, c, W, A, k, B, X, s, t i
	var d, C, Y, D, E, e, Z, F, l, G, J, K, aa, h, L, f i
	var ab, ac, N, n, O, P, Q, R, j, S, g, ad, ae, T, o, U i
	var af i
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	return af
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P
	if -1 < l1 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	R = *I(p.Add(a, v(u(l0))+12))
	j = P
	S = 1 - l1
i:
	if j <= R {
		goto a
	}
	g = j + -1
	*I(p.Add(a, v(u(l0))+8)) = g
	if g <= R {
		o = g
		goto b
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+g<<1)), 0, 2))))
	if ad&-1024&65535 != 56320 {
		o = g
		goto b
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+-4+j<<1)), 0, 2))))
	if ae&64512 != 55296 {
		o = g
		goto b
	}
	T = j + -2
	*I(p.Add(a, v(u(l0))+8)) = T
	o = T
b:
	U = S + -1
	if 1 < U {
		j = o
		S = U
		goto i
	}
	goto a
g:
	if l1 < 1 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, v(u(l0))+16))
	d = X
	C = l1 + 1
k:
	if t <= d {
		goto l
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+d<<1)), 0, 2))))
	E = Y
m:
	e = d + 1
	*I(p.Add(a, v(u(l0))+8)) = e
	if E&64512 != 55296 {
		l = e
		goto c
	}
	if e == t {
		l = e
		goto c
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+e<<1)), 0, 2))))
	if Z&64512 != 56320 {
		l = e
		goto c
	}
	F = d + 2
	*I(p.Add(a, v(u(l0))+8)) = F
	l = F
c:
	G = C + -1
	if 1 < G {
		d = l
		C = G
		goto k
	}
	goto a
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w
	if l1 < 1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, v(u(l0))+16))
	b = w
	x = l1 + 1
n:
	if r <= b {
		goto o
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+b<<1)), 0, 2))))
	z = V
p:
	c = b + 1
	*I(p.Add(a, v(u(l0))+8)) = c
	if z&64512 != 55296 {
		k = c
		goto d
	}
	if c == r {
		k = c
		goto d
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+c<<1)), 0, 2))))
	if W&64512 != 56320 {
		k = c
		goto d
	}
	A = b + 2
	*I(p.Add(a, v(u(l0))+8)) = A
	k = A
d:
	B = x + -1
	if 1 < B {
		b = k
		x = B
		goto n
	}
	goto a
o:
	if -1 < r {
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+b<<1)), 0, 2))))
	if y == 0 {
		goto a
	}
	z = y
	goto p
j:
	if -1 < l1 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	K = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, v(u(l0))+8))
	h = aa
	L = 1 - l1
q:
	if h <= K {
		goto a
	}
	f = h + -1
	*I(p.Add(a, v(u(l0))+8)) = f
	if f <= K {
		n = f
		goto e
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+f<<1)), 0, 2))))
	if ab&-1024&65535 != 56320 {
		n = f
		goto e
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+-4+h<<1)), 0, 2))))
	if ac&64512 != 55296 {
		n = f
		goto e
	}
	N = h + -2
	*I(p.Add(a, v(u(l0))+8)) = N
	n = N
e:
	O = L + -1
	if 1 < O {
		h = n
		L = O
		goto q
	}
	goto a
l:
	if -1 < t {
		goto a
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+d<<1)), 0, 2))))
	if D == 0 {
		goto a
	}
	E = D
	goto m
}
func Fn60308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, ao, ap, aq, d, g, e, h, j, l, b, a7, a8, a9, ar, as i
	var at, au, t, n, ab, ba, bb, av, z, aw, ax, ac, bc, A, C, ay i
	var D, az, aA, aB, ad, bd, be, aC, E, aD, aE, ae, bf, F, G, aF i
	var J, aG, x, af, bg, bh, aH, K, aI, aJ, ag, bi, L, N, aK, O i
	var aL, o, k, q, c, bj, bk, bl, aM, aN, aO, aP, w, r, ah, bm i
	var bn, aQ, P, aR, aS, ai, bo, Q, R, aT, S, aU, aV, aW, aj, bp i
	var bq, aX, T, aY, aZ, ak, br, U, V, a0, W, a1, y, al, bs, bt i
	var a2, X, a3, a4, am, bu, Y, Z, a5, aa, a6, s, f i
	_, _, _, _, _, _ = bc, bf, bi, bo, br, bu
	an = l0 + 4
	ao = l0 + 264
	ap = l0 + 776
	aq = l0 + 520
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 832, 4)))
	g = *I(p.Add(a, v(u(l0))+828))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	h = *I(p.Add(a, v(u(l0))+840))
	if l3 != 0 {
		goto m
	}
	j = l2
n:
	l = j + -2
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if 255 < u(b) {
		goto o
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+b)), 0, 1))))
	if a7 == 0 {
		o = l
		goto b
	}
	f = j
a:
	return f
j:
	f = l1
	goto a
m:
	k = l2
p:
	q = k + -2
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if 255 < u(c) {
		goto q
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+c)), 0, 1))))
	if bj != 0 {
		s = q
		goto c
	}
	f = k
	goto a
b:
	if l1 != o {
		j = o
		goto n
	}
	goto j
o:
	if 2047 < u(b) {
		goto r
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ao+b&63<<2)), 0, 4)))
	if i(u(a8)>>(uint(i(u(b)>>6))%32))&1 == 0 {
		o = l
		goto b
	}
	f = j
	goto a
r:
	if 63487 < u((b+8192)&65535) {
		goto s
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(b)>>4)&252)), 0, 4)))
	ar = i(u(b) >> 12)
	as = i(u(a9)>>(uint(ar)%32)) & 65537
	if 1 < u(as) {
		goto t
	}
	if as == 0 {
		o = l
		goto b
	}
	f = j
	goto a
s:
	if u(b) < 56320 {
		goto k
	}
	if l1 == l {
		goto k
	}
	aA = j + -4
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if 64511 < u((aB+9216)&65535) {
		goto u
	}
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad+g<<2)), 0, 4)))
	if bd <= b {
		goto v
	}
	aG = g
w:
	if aG&1 == 0 {
		o = l
		goto b
	}
	f = j
	goto a
t:
	at = 2
	au = ap + ar<<(uint(at)%32)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au+4)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ab+t<<(uint(at)%32))), 0, 4)))
	if ba <= b {
		goto x
	}
	az = t
y:
	if az&1 == 0 {
		o = l
		goto b
	}
	f = j
	goto a
x:
	if n <= t {
		D = n
		goto d
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ab+n<<2+-4)), 0, 4)))
	if bb <= b {
		D = n
		goto d
	}
	av = (n + t) >> 1
	if av == t {
		D = n
		goto d
	}
	z = av
	aw = t
	ax = n
z:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+z<<2)), 0, 4)))
	bc = base.B2i32(b < ac)
	if b < ac {
		goto A
	}
	A = z
B:
	if b < ac {
		goto C
	}
	C = ax
D:
	ay = (A + C) >> 1
	if A != ay {
		z = ay
		aw = A
		ax = C
		goto z
	}
	D = C
d:
	az = D
	goto y
A:
	A = aw
	goto B
C:
	C = z
	goto D
u:
	x = b + aB<<10 + -56613888
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(af+h<<2)), 0, 4)))
	if bg <= x {
		goto E
	}
	aL = h
F:
	if aL&1 != 0 {
		f = j
		goto a
	}
	o = aA
	goto b
v:
	if d <= g {
		J = d
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad+d<<2+-4)), 0, 4)))
	if be <= b {
		J = d
		goto e
	}
	aC = (d + g) >> 1
	if aC == g {
		J = d
		goto e
	}
	E = aC
	aD = g
	aE = d
G:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+E<<2)), 0, 4)))
	bf = base.B2i32(b < ae)
	if b < ae {
		goto H
	}
	F = E
I:
	if b < ae {
		goto J
	}
	G = aE
K:
	aF = (F + G) >> 1
	if F != aF {
		E = aF
		aD = F
		aE = G
		goto G
	}
	J = G
e:
	aG = J
	goto w
H:
	F = aD
	goto I
J:
	G = E
	goto K
E:
	if e <= h {
		O = e
		goto f
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(af+e<<2+-4)), 0, 4)))
	if bh <= x {
		O = e
		goto f
	}
	aH = (e + h) >> 1
	if aH == h {
		O = e
		goto f
	}
	K = aH
	aI = h
	aJ = e
L:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+K<<2)), 0, 4)))
	bi = base.B2i32(x < ag)
	if x < ag {
		goto M
	}
	L = K
N:
	if x < ag {
		goto O
	}
	N = aJ
P:
	aK = (L + N) >> 1
	if L != aK {
		K = aK
		aI = L
		aJ = N
		goto L
	}
	O = N
f:
	aL = O
	goto F
M:
	L = aI
	goto N
O:
	N = K
	goto P
c:
	if l1 != s {
		k = s
		goto p
	}
	goto j
q:
	if 2047 < u(c) {
		goto Q
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ao+c&63<<2)), 0, 4)))
	if i(u(bk)>>(uint(i(u(c)>>6))%32))&1 != 0 {
		s = q
		goto c
	}
	f = k
	goto a
Q:
	if 63487 < u((c+8192)&65535) {
		goto R
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(c)>>4)&252)), 0, 4)))
	aM = i(u(c) >> 12)
	aN = i(u(bl)>>(uint(aM)%32)) & 65537
	if 1 < u(aN) {
		goto S
	}
	if aN != 0 {
		s = q
		goto c
	}
	f = k
	goto a
R:
	if u(c) < 56320 {
		goto l
	}
	if l1 == q {
		goto l
	}
	aV = k + -4
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 2))))
	if 64511 < u((aW+9216)&65535) {
		goto T
	}
l:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aj+g<<2)), 0, 4)))
	if bp <= c {
		goto U
	}
	a1 = g
V:
	if a1&1 != 0 {
		s = q
		goto c
	}
	f = k
	goto a
S:
	aO = 2
	aP = ap + aM<<(uint(aO)%32)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aP+4)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ah+w<<(uint(aO)%32))), 0, 4)))
	if bm <= c {
		goto W
	}
	aU = w
X:
	if aU&1 != 0 {
		s = q
		goto c
	}
	f = k
	goto a
W:
	if r <= w {
		S = r
		goto g
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ah+r<<2+-4)), 0, 4)))
	if bn <= c {
		S = r
		goto g
	}
	aQ = (r + w) >> 1
	if aQ == w {
		S = r
		goto g
	}
	P = aQ
	aR = w
	aS = r
Y:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+P<<2)), 0, 4)))
	bo = base.B2i32(c < ai)
	if c < ai {
		goto Z
	}
	Q = P
aa:
	if c < ai {
		goto ab
	}
	R = aS
ac:
	aT = (Q + R) >> 1
	if Q != aT {
		P = aT
		aR = Q
		aS = R
		goto Y
	}
	S = R
g:
	aU = S
	goto X
Z:
	Q = aR
	goto aa
ab:
	R = P
	goto ac
T:
	y = c + aW<<10 + -56613888
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(al+h<<2)), 0, 4)))
	if bs <= y {
		goto ad
	}
	a6 = h
ae:
	if a6&1 == 0 {
		f = k
		goto a
	}
	s = aV
	goto c
U:
	if d <= g {
		W = d
		goto h
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aj+d<<2+-4)), 0, 4)))
	if bq <= c {
		W = d
		goto h
	}
	aX = (d + g) >> 1
	if aX == g {
		W = d
		goto h
	}
	T = aX
	aY = g
	aZ = d
af:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+T<<2)), 0, 4)))
	br = base.B2i32(c < ak)
	if c < ak {
		goto ag
	}
	U = T
ah:
	if c < ak {
		goto ai
	}
	V = aZ
aj:
	a0 = (U + V) >> 1
	if U != a0 {
		T = a0
		aY = U
		aZ = V
		goto af
	}
	W = V
h:
	a1 = W
	goto V
ag:
	U = aY
	goto ah
ai:
	V = T
	goto aj
ad:
	if e <= h {
		aa = e
		goto i
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(al+e<<2+-4)), 0, 4)))
	if bt <= y {
		aa = e
		goto i
	}
	a2 = (e + h) >> 1
	if a2 == h {
		aa = e
		goto i
	}
	X = a2
	a3 = h
	a4 = e
ak:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+X<<2)), 0, 4)))
	bu = base.B2i32(y < am)
	if y < am {
		goto al
	}
	Y = X
am:
	if y < am {
		goto an
	}
	Z = a4
ao:
	a5 = (Y + Z) >> 1
	if Y != a5 {
		X = a5
		a3 = Y
		a4 = Z
		goto ak
	}
	aa = Z
i:
	a6 = aa
	goto ae
al:
	Y = a3
	goto am
an:
	Z = X
	goto ao
}
func Fn60612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, b, n, o, q, H, r, l, g, c, k, J, f, s, t i
	var w, x, y, K, z, A, C, L, D, E, d, F, G, e i
	if l3&192 != 128 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if h <= l1 {
		goto a
	}
	j = h + -1
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+j)), 0, 1))))
	if 50 < u((b+62)&255) {
		goto d
	}
	if 223 < u(b) {
		goto e
	}
	*I(p.Add(a, u(l2))) = j
	return b<<6 | l3&63 + -12288
b:
	return e
c:
	if l4 == -3 {
		goto f
	}
	G = -1
g:
	e = G
	goto b
a:
	if l4 <= -1 {
		goto c
	}
	return 21
d:
	if j <= l1 {
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		goto a
	}
	l = l3 & 63
	g = h + -2
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 1))))
	if 20 < u((c+32)&255) {
		goto h
	}
	if 239 < u(c) {
		goto i
	}
	k = c & 15
	if l4 == -2 {
		goto j
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1081431, 1))))
	if i(u(J)>>(uint(i(u(b)>>5))%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = g
	f = k<<12 | b<<6&4032 | l
	if l4 < 1 {
		e = f
		goto b
	}
	if u(f) < 64976 {
		e = f
		goto b
	}
	s = 65535
	t = 65534
	if f&t == t {
		goto k
	}
	w = f
l:
	if u(f) < 65008 {
		goto m
	}
	x = w
n:
	return x
e:
	if 239 < u(b) {
		goto o
	}
	n = 5
	o = i(u(l3)>>(uint(n)%32)) & n
	q = b&15 + 1081431
p:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if i(u(H)>>(uint(o)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = j
	if l4 <= -1 {
		goto q
	}
	return 159
o:
	o = b & 7
	q = i(u(l3)>>4)&11 + 11534732
	goto p
q:
	if l4 == -3 {
		goto r
	}
	r = -1
s:
	return r
r:
	r = 65533
	goto s
h:
	if g <= l1 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	A = h + -3
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 1))))
	if 4 < u((C+16)&255) {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4))), 11534732, 1))))
	D = C & 7
	if i(u(L)>>(uint(D)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = A
	E = D<<18 | c<<12&258048
	d = b<<6&4032 | l | E
	if l4 < 1 {
		e = d
		goto b
	}
	if u(d) < 64976 {
		e = d
		goto b
	}
	if u(d) < 65008 {
		goto t
	}
	F = 65534
	if d&F != F {
		e = d
		goto b
	}
	if 1114111 < u(E) {
		e = d
		goto b
	}
t:
	return 1114111
i:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4))), 11534732, 1))))
	if i(u(K)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = g
	if l4 <= -1 {
		goto u
	}
	return 65535
j:
	y = b & 63
	if k != 0 {
		goto v
	}
	if u(y) < 32 {
		goto c
	}
v:
	*I(p.Add(a, u(l2))) = g
	return k<<12 | y<<6 | l
k:
	w = s
	goto l
m:
	x = s
	goto n
u:
	if l4 == -3 {
		goto w
	}
	z = -1
x:
	return z
w:
	z = 65533
	goto x
f:
	G = 65533
	goto g
}
func Fn60861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, ak, al, am, an, s, ao, ap, aq, f, ar, o, as, q, at i
	var t, au, av, w, aw, x, y, ax, z, A, ay, az, aA, aB, aC, aD i
	var aE, aF, C, aG, aH, aI, aJ, aK, D, aL, aM, e, aN, g, E, F i
	var G, k, K, L, N, l, O, P, Q, n, R, S, T, V, W, aO i
	var X, Y, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, r, Z, aa, aZ, ab, a0, d j
	var ac, ad, ae, af, ag, ah, ai, a1, a2, a3, a4, a5, a6, a7, a8, a9 j
	_, _, _, _, _ = al, av, ax, aE, aJ
	aj = m.G0
	c = aj - 688
	m.G0 = c
	base.MemoryFill(m, c+512, i(0), i(132))
	base.MemoryFill(m, c+648, i(0), i(36))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	al = Fn61060(m, ak, c+512, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if l1&16 == 0 {
		goto e
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 8)))
	*J(p.Add(a, v(u(l0))+96)) = aQ
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 8)))
	*J(p.Add(a, v(u(l0))+104)) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8)))
	*J(p.Add(a, v(u(l0))+64)) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 8)))
	*J(p.Add(a, v(u(l0))+80)) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 656, 8)))
	*U(p.Add(a, v(u(l0))+128)) = u(aV)
	an = *I(p.Add(a, v(u(c))+596))
	*I(p.Add(a, v(u(l0))+112)) = an
e:
	if l1&8 == 0 {
		goto c
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8)))
	*J(p.Add(a, v(u(l0))+56)) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 8)))
	*J(p.Add(a, v(u(l0))+72)) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8)))
	*J(p.Add(a, v(u(l0))+120)) = aY
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 672, 4)))
	*I(p.Add(a, v(u(l0))+280)) = s
	*I(p.Add(a, v(u(l0))+140)) = s + 8
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14890228, 4)))
	*I(p.Add(a, v(u(l0))+136)) = ap
	aq = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = *I(p.Add(a, v(u(c))+628))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 436, 4))) = ar
	o = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 332, 4)))
	if as != 0 {
		x = ao
		y = o
		goto f
	}
	q = o + 72
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if at&15 != 0 {
		goto g
	}
	t = 0
	au = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if au == t {
		goto h
	}
g:
	av = Fn9547(m, q, 0)
	a = m.M
h:
	w = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 332, 4)))
	x = base.B2i32(aw == 0)
	y = w
f:
	r = -1
	Z = j(*U(p.Add(a, v(u(f))+372)))
	if v(Z) < 64 {
		goto i
	}
	aa = r
j:
	aZ = *J(p.Add(a, v(u(c))+608))
	ab = aa & aZ
	*J(p.Add(a, v(u(f))+256)) = ab
	a0 = *J(p.Add(a, v(u(f))+272))
	*J(p.Add(a, v(u(f))+272)) = ab & a0
	if x == 0 {
		goto k
	}
	ax = Fn9550(m, y+72)
	a = m.M
k:
	z = *I(p.Add(a, v(u(f))+376))
	if z == 0 {
		goto d
	}
	A = z << 2
	if A == 0 {
		goto d
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 160, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 60, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 680, 4)))
	base.MemoryCopy(m, aA, aB, A)
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 8))) = 0
	aC = *I(p.Add(a, v(u(l0))+472))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 160, 4)))
	aE = Fn52070(m, c, aD, 9359917, 954014, 260)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+616))
	aG = Fn9471(m, c, C)
	a = m.M
	if aG == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+488)) = C
l:
	aH = *I(p.Add(a, v(u(l0))+472))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 160, 4)))
	aJ = Fn52070(m, c, aI, 9359917, 886735, 260)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(c))+620))
	aL = Fn9471(m, c, D)
	a = m.M
	if aL == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+492)) = D
c:
	if l1&32 == 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 4)))
	*I(p.Add(a, v(u(l0))+268)) = aM
	e = *I(p.Add(a, v(u(l0))+40))
	aN = *I(p.Add(a, v(u(l0))+280))
	d = *J(p.Add(a, v(u(c))+544))
	switch aN + -1 {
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
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	default:
	}
a:
	if l1&4 == 0 {
		goto u
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 664, 8)))
	*U(p.Add(a, v(u(l0))+132)) = u(a8)
u:
	if l1&64 == 0 {
		goto v
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 8)))
	*J(p.Add(a, v(u(l0))+88)) = a9
v:
	m.G0 = c + 688
	return 0
b:
	return 0
i:
	aa = r<<(uint(Z)%64) ^ r
	goto j
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(d)
	goto a
n:
	X = base.I32_wrap_i64(d)
	Y = 8
	aP = X<<(uint(Y)%32) | i(u(X&65280)>>(uint(Y)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(aP)
	goto a
o:
	a7 = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(a7)
	V = base.I32_wrap_i64(d)
	W = 8
	aO = V<<(uint(W)%32) | i(u(V&65280)>>(uint(W)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(aO)
	goto a
p:
	n = base.I32_wrap_i64(d)
	R = 24
	S = 65280
	T = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n<<(uint(R)%32) | n&S<<(uint(T)%32) | (i(u(n)>>(uint(T)%32))&S | i(u(n)>>(uint(R)%32)))
	goto a
q:
	a6 = j(v(d) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(a6)
	l = base.I32_wrap_i64(d)
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4))) = l<<(uint(O)%32) | l&P<<(uint(Q)%32) | (i(u(l)>>(uint(Q)%32))&P | i(u(l)>>(uint(O)%32)))
	goto a
r:
	a4 = j(v(d) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(a4)
	a5 = j(v(d) >> 40)
	*B(p.Add(a, u(e))) = b(a5)
	k = base.I32_wrap_i64(d)
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 4))) = k<<(uint(K)%32) | k&L<<(uint(N)%32) | (i(u(k)>>(uint(N)%32))&L | i(u(k)>>(uint(K)%32)))
	goto a
s:
	a1 = j(v(d) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(a1)
	a2 = j(v(d) >> 40)
	*B(p.Add(a, v(u(e))+1)) = b(a2)
	a3 = j(v(d) >> 48)
	*B(p.Add(a, u(e))) = b(a3)
	g = base.I32_wrap_i64(d)
	E = 24
	F = 65280
	G = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 4))) = g<<(uint(E)%32) | g&F<<(uint(G)%32) | (i(u(g)>>(uint(G)%32))&F | i(u(g)>>(uint(E)%32)))
	goto a
t:
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d<<(uint(ac)%64) | d&ad<<(uint(ae)%64) | (d&af<<(uint(ag)%64) | d&ah<<(uint(ai)%64)) | (j(v(d)>>(uint(ai)%64))&ah | j(v(d)>>(uint(ag)%64))&af | (j(v(d)>>(uint(ae)%64))&ad | j(v(d)>>(uint(ac)%64))))
	goto a
}
func Fn61110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, L, o, ai, h, k, aj, g, ak, al, am, an, ao, N, O, q i
	var r, P, Q, s, R, S, t, l, n, ap, aq, ar, U, V, w, c i
	var x, d, W, y, X, z, Y, A, Z, C, aa, ab, D, ac, ad, E i
	var ae, F, af, ag, G, e, f, J, ah i
	K = -1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = l2
	k = ai
c:
	if u(k) < u(o) {
		goto d
	}
	aj = *I(p.Add(a, u(l1)))
	q = k
	r = aj
e:
	P = *I(p.Add(a, u(L)))
	Q = q - o
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+i(u(r)>>(uint(Q)%32))&i(j(K<<(uint(o)%32))^j(K))<<1)), 0, 2))))
	R = base.I32_extend16_s(s)
	if -1 < R {
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(R)
	J = q - i(u(s)>>8)&31
g:
	ah = h + 1
	if ah != l3 {
		h = ah
		k = J
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = J
	return
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(g) <= u(ak+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		return
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	an = i(*B(p.Add(a, v(u(g))+1)))
	*I(p.Add(a, v(u(l1))+8)) = g + 3
	ao = *I(p.Add(a, u(l1)))
	N = 24
	O = am | ao<<(uint(N)%32) | an<<8 | al<<16
	*I(p.Add(a, u(l1))) = O
	q = k + N
	r = O
	goto e
f:
	S = P + s<<1
	t = r
	l = Q
h:
	if u(l) <= 7 {
		goto i
	}
	w = t
	c = l
j:
	x = c + -8
	d = i(u(w) >> (uint(x) % 32))
	W = S + i(u(d)>>6)&2
	y = i(*T(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	if -1 < y {
		goto k
	}
	e = y
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(e)
	J = f
	goto g
b:
	e = G
	f = x
	goto a
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = n + 3
	U = 24
	V = aq<<8 | (ar | t<<(uint(U)%32)) | ap<<16
	*I(p.Add(a, u(l1))) = V
	w = V
	c = l | U
	goto j
k:
	X = W + y<<1 + i(u(d)>>5)&2
	z = i(*T(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	if !(-1 < z) {
		e = z
		f = c + -2
		goto a
	}
	Y = X + z<<1 + i(u(d)>>4)&2
	A = i(*T(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	if !(-1 < A) {
		e = A
		f = c + -3
		goto a
	}
	Z = Y + A<<1 + i(u(d)>>3)&2
	C = i(*T(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if !(-1 < C) {
		e = C
		f = c + -4
		goto a
	}
	aa = 2
	ab = Z + C<<1 + i(u(d)>>(uint(aa)%32))&aa
	D = i(*T(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	if !(-1 < D) {
		e = D
		f = c + -5
		goto a
	}
	ac = 1
	ad = ab + D<<(uint(ac)%32) + i(u(d)>>(uint(ac)%32))&2
	E = i(*T(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	if !(-1 < E) {
		e = E
		f = c + -6
		goto a
	}
	ae = ad + E<<1 + d&2
	F = i(*T(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	if !(-1 < F) {
		e = F
		f = c + -7
		goto a
	}
	af = 1
	ag = ae + F<<(uint(af)%32) + d<<(uint(af)%32)&2
	G = i(*T(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	if G < 0 {
		goto b
	}
	S = ag + G<<1
	t = w
	l = x
	goto h
	goto b
}
func Fn61198(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var e, w, G, K, q, k, l, Z, aa, f, d, x, ab, L, N, y i
	var ac, z, O, A, P, r, g, C, ad, ae, c, h, Q, R, af, S i
	var ag, ah, D, T, s i
	var V, t, n, ai, aj, W, o, X, E, F, Y j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 4)))
	if w == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	K = 0
	V = 0
	q = G + 18
	k = K
	t = V
	n = V
	l = K
e:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 1))))
	if Z&1 != 0 {
		f = k
		o = n
		d = l
		goto b
	}
	ai = j(*U(p.Add(a, v(u(e))+308)))
	if t+1 == ai {
		f = k
		o = n
		d = l
		goto b
	}
	aj = *J(p.Add(a, v(u(e))+152))
	W = j(1) << (uint(t) % 64)
	if aj&W == 0 {
		f = k
		o = n
		d = l
		goto b
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	f = k + aa + 16
	o = n | W
	d = l + 1
b:
	X = t + 1
	if base.I64_extend_i32_u(w) != X {
		q = q + 68
		k = f
		t = X
		n = o
		l = d
		goto e
	}
	x = 0
	if d == x {
		s = x
		goto a
	}
	if u(l1) < u(d<<14) {
		s = x
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if v(base.I64_extend_i32_u(l1)) <= v(l2*base.I64_extend_i32_u(f)) {
		goto d
	}
	L = base.I32_wrap_i64(l2)
f:
	N = 0
	y = Fn52206(m, d<<3+w*352, N)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = y
	if y != 0 {
		goto h
	}
	return 128
a:
	return s
c:
	s = 0
	goto a
d:
	ab = base.I32_div_u_s(l1, f<<4)
	L = ab
	goto f
g:
	return 0
h:
	z = *I(p.Add(a, v(u(e))+304))
	if z == 0 {
		s = N
		goto a
	}
	O = 0
	A = O
	P = z
	r = O
	E = 0
	g = y + z*352
	C = G + 18
i:
	if j(v(o)>>(uint(E)%64))&1 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = A
	*I(p.Add(a, u(g))) = l0
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	ae = *I(p.Add(a, v(u(l0))+96))
	c = ae + r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = -2147483648
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+348)), 0, 4))) = h
	Q = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 4))) = Q
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+292)), 0, 4))) = 25318
	R = c + Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 4))) = 25319
	*I(p.Add(a, base.MemoryEA(m, v(u(c+284)), 0, 4))) = L * ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = F
	*B(p.Add(a, base.MemoryEA(m, v(u(c+340)), 0, 1))) = b(h)
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18399624, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = F
	*B(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 4))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = 35184372097024
	*I(p.Add(a, base.MemoryEA(m, v(u(c+332)), 0, 4))) = h
	S = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(c+308)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 4))) = h
	ag = *I(p.Add(a, v(u(e))+304))
	D = ag
	T = g + 8
k:
	Y = E + 1
	if v(Y) < v(base.I64_extend_i32_u(D)) {
		A = A + 1
		P = D
		r = r + 352
		E = Y
		g = T
		C = C + 68
		goto i
	}
	goto c
j:
	ah = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+r)), 0, 4))) = 0
	D = P
	T = g
	goto k
}
func Fn62154(m *base.Module, l0 int32) {
	a := m.M
	var R, w, x, g, y, S, z, A, h, C, T, D, E, k, F, c i
	var l, V, W, G, q, H, X, n, K, Y, Z, L, N, d, e, O i
	var aa i
	var r, s, P, f, Q, o, t j
	R = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if w == R {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		g = x
		for {
			r = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
			y = g + 32
			if u(y) < u(x+w<<5) {
				g = y
				continue
			}
			break
			break
		}
	}
	S = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if z == S {
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		h = A
		for {
			s = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = s
			*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = s
			*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = s
			*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
			C = h + 32
			if u(C) < u(A+z<<5) {
				h = C
				continue
			}
			break
			break
		}
	}
	T = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if D == T {
	} else {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		k = E
		for {
			P = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = P
			*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = P
			*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = -1
			base.MemoryFill(m, k+24, i(0), i(192))
			F = k + 216
			if u(F) < u(E+D*216) {
				k = F
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
	} else {
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
		Q = -1
		*J(p.Add(a, v(u(c))+16)) = Q
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = f
		*J(p.Add(a, v(u(c))+48)) = Q
		*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == 0 {
	} else {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
		if V == 0 {
		} else {
			W = *I(p.Add(a, u(l)))
			if W == 0 {
			} else {
				G = 0
				q = G
				H = G
				for {
					X = *I(p.Add(a, v(u(l))+4))
					n = X + q
					o = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = o
					K = H + 1
					Y = *I(p.Add(a, u(l)))
					if u(K) < u(Y) {
						q = q + 32
						H = K
						continue
					}
					break
					break
				}
			}
		}
	}
	Z = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if L == Z {
	} else {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
		d = N
		for {
			e = 0
			base.AtomicStore32_8(m, d, e, e)
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+8, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+12, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+16, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+20, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+24, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+28, i(0), 4))), u(e))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+32, i(0), 4))), u(e))
			O = d + 36
			if u(O) < u(N+L*36) {
				d = O
				continue
			}
			break
			break
		}
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(aa)
	base.MemoryFill(m, l0+40, i(0), i(392))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+552)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = t
	return
}
func Fn62171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, c, D, n, E, o, F, G, H, J, K, L, f, N, d i
	var O, g, P, Q, q, h, r, R, l, S, T, V, W, s, X, Y i
	var Z, t, aa, ab, w, ac, ad, ae, x, af, y, ag, ah, ai, z, aj i
	var A, ak i
	var al, am j
	_, _, _, _, _, _, _ = G, O, S, aa, ah, aj, ak
	e = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918442, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l0))+8)) = l1
	D = *I(p.Add(a, v(u(l0))+36))
	if D < e {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 200
	*I(p.Add(a, v(u(c))+24)) = 515311
	*I(p.Add(a, v(u(c))+20)) = 17905996
	n = 17905996
	E = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if E&15 != 0 {
		goto f
	}
	o = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if F == o {
		goto g
	}
f:
	G = Fn9547(m, n, 0)
	a = m.M
g:
	H = i(*B(p.Add(a, v(u(l0))+v(k[55]))))
	if H != 0 {
		goto h
	}
	Fn62166(m, l0, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	if l1 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	A = 1
k:
	ak = Fn9550(m, 17905996)
	a = m.M
	m.G0 = c + 32
	return A
d:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto e
b:
	A = 0
	goto k
c:
	aj = Fn9550(m, z+3128)
	a = m.M
	goto b
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn12971(m, c+20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto l
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
l:
	return 0
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 921664, 4)))
	d = *I(p.Add(a, v(u(l0))+v(k[56])))
	O = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	g = d
o:
	if g != 0 {
		goto p
	}
	P = 1
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(P)
	z = f
	goto c
i:
	*I(p.Add(a, v(u(l0))+28)) = l1
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+16, K, l0+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+4)) = f
	if f != 0 {
		goto m
	}
	goto j
p:
	Q = *I(p.Add(a, v(u(l0))+v(k[58])))
	if d < 0 {
		goto q
	}
	q = l0 + 921660
r:
	h = q
	r = g * 408
s:
	*I(p.Add(a, v(u(c))+12)) = 11544588
	*I(p.Add(a, v(u(c))+8)) = 25792
	*I(p.Add(a, u(c))) = l0
	R = *I(p.Add(a, v(u(l0))+12))
	l = 0
	S = Fn22968(m, h, R, c, 1, l, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto t
	}
	ab = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if w == 0 {
		goto u
	}
	ac = *I(p.Add(a, u(c)))
	m.T0[w].(func(*base.Module, i))(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto v
	}
u:
	x = r + -408
	if x != 0 {
		h = h + 408
		r = x
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(af)
	y = *I(p.Add(a, v(u(c))+16))
	if y != 0 {
		z = y
		goto c
	}
	goto b
n:
	g = N
	goto o
q:
	q = Q
	goto r
t:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if s == 0 {
		goto w
	}
	X = *I(p.Add(a, u(c)))
	m.T0[s].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto x
	}
w:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if t == 0 {
		goto y
	}
	aa = Fn9550(m, t+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 0
y:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn62178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, D, c, E, n, F, o, G, H, J, q, K, L, N, f, O i
	var d, P, g, Q, R, r, h, s, S, l, T, V, W, X, t, Y i
	var Z, aa, w, ab, ac, x, ad, ae, af, y, ag, z, ah, ai, aj, A i
	var ak, C, al i
	var am, an j
	_, _, _, _, _, _, _ = H, P, T, ab, ai, ak, al
	e = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918442, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l0))+8)) = l1
	E = *I(p.Add(a, v(u(l0))+36))
	if E < e {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 402
	*I(p.Add(a, v(u(c))+24)) = 515311
	*I(p.Add(a, v(u(c))+20)) = 17905996
	n = 17905996
	F = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if F&15 != 0 {
		goto f
	}
	o = 0
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if G == o {
		goto g
	}
f:
	H = Fn9547(m, n, 0)
	a = m.M
g:
	J = i(*B(p.Add(a, v(u(l0))+v(k[55]))))
	if J != 0 {
		goto h
	}
	q = 1
	Fn62166(m, l0, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	if l1 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	C = 1
k:
	al = Fn9550(m, 17905996)
	a = m.M
	m.G0 = c + 32
	return C
d:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto e
b:
	C = 0
	goto k
c:
	ak = Fn9550(m, A+3128)
	a = m.M
	goto b
a:
	ah = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn12971(m, c+20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto l
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
l:
	return 0
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 921664, 4)))
	d = *I(p.Add(a, v(u(l0))+v(k[56])))
	P = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	g = d
o:
	if g != 0 {
		goto p
	}
	Q = 1
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(Q)
	A = f
	goto c
i:
	*I(p.Add(a, v(u(l0))+28)) = l1
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+16, L, l0+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+4)) = f
	if f != 0 {
		goto m
	}
	goto j
p:
	R = *I(p.Add(a, v(u(l0))+v(k[58])))
	if d < 0 {
		goto q
	}
	r = l0 + 921660
r:
	h = r
	s = g * 408
s:
	*I(p.Add(a, v(u(c))+12)) = 11544876
	*I(p.Add(a, v(u(c))+8)) = 25795
	*I(p.Add(a, u(c))) = l0
	S = *I(p.Add(a, v(u(l0))+12))
	l = 0
	T = Fn22968(m, h, S, c, 1, l, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto t
	}
	ac = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if x == 0 {
		goto u
	}
	ad = *I(p.Add(a, u(c)))
	m.T0[x].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto v
	}
u:
	y = s + -408
	if y != 0 {
		h = h + 408
		s = y
		goto s
	}
	ag = 1
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(ag)
	z = *I(p.Add(a, v(u(c))+16))
	if z != 0 {
		A = z
		goto c
	}
	goto b
n:
	g = O
	goto o
q:
	r = R
	goto r
t:
	W = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if t == 0 {
		goto w
	}
	Y = *I(p.Add(a, u(c)))
	m.T0[t].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto x
	}
w:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w == 0 {
		goto y
	}
	ab = Fn9550(m, w+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 0
y:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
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
func Fn62180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, C, c, D, n, E, o, F, G, H, J, K, L, f, N, d i
	var O, g, P, Q, q, h, r, R, l, S, T, V, W, s, X, Y i
	var Z, t, aa, ab, w, ac, ad, ae, x, af, y, ag, ah, ai, z, aj i
	var A, ak i
	var al, am j
	_, _, _, _, _, _, _ = G, O, S, aa, ah, aj, ak
	e = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918442, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l0))+8)) = l1
	D = *I(p.Add(a, v(u(l0))+36))
	if D < e {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 460
	*I(p.Add(a, v(u(c))+24)) = 515311
	*I(p.Add(a, v(u(c))+20)) = 17905996
	n = 17905996
	E = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if E&15 != 0 {
		goto f
	}
	o = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if F == o {
		goto g
	}
f:
	G = Fn9547(m, n, 0)
	a = m.M
g:
	H = i(*B(p.Add(a, v(u(l0))+v(k[55]))))
	if H != 0 {
		goto h
	}
	Fn62166(m, l0, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	if l1 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	A = 1
k:
	ak = Fn9550(m, 17905996)
	a = m.M
	m.G0 = c + 32
	return A
d:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto e
b:
	A = 0
	goto k
c:
	aj = Fn9550(m, z+3128)
	a = m.M
	goto b
a:
	ag = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn12971(m, c+20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto l
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
l:
	return 0
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 921664, 4)))
	d = *I(p.Add(a, v(u(l0))+v(k[56])))
	O = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	g = d
o:
	if g != 0 {
		goto p
	}
	P = 1
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(P)
	z = f
	goto c
i:
	*I(p.Add(a, v(u(l0))+28)) = l1
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+16, K, l0+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+4)) = f
	if f != 0 {
		goto m
	}
	goto j
p:
	Q = *I(p.Add(a, v(u(l0))+v(k[58])))
	if d < 0 {
		goto q
	}
	q = l0 + 921660
r:
	h = q
	r = g * 408
s:
	*I(p.Add(a, v(u(c))+12)) = 11544968
	*I(p.Add(a, v(u(c))+8)) = 25796
	*I(p.Add(a, u(c))) = l0
	R = *I(p.Add(a, v(u(l0))+12))
	l = 0
	S = Fn22968(m, h, R, c, 1, l, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto t
	}
	ab = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if w == 0 {
		goto u
	}
	ac = *I(p.Add(a, u(c)))
	m.T0[w].(func(*base.Module, i))(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto v
	}
u:
	x = r + -408
	if x != 0 {
		h = h + 408
		r = x
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(af)
	y = *I(p.Add(a, v(u(c))+16))
	if y != 0 {
		z = y
		goto c
	}
	goto b
n:
	g = N
	goto o
q:
	q = Q
	goto r
t:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if s == 0 {
		goto w
	}
	X = *I(p.Add(a, u(c)))
	m.T0[s].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto x
	}
w:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if t == 0 {
		goto y
	}
	aa = Fn9550(m, t+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 0
y:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, U, V, W, X, c i
	_ = U
	d = m.G0
	b = d - 128
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	if u(f) <= u(e+-1) {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 18, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 25, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 26, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 29, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 30, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 37, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 38, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = J
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*I(p.Add(a, v(u(b))+8)) = j
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(b))) = g
	U = Fn9424(m, l0+388, 39853, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = 64
	Fn25202(m, l1, l0+460)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	if X != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+456)) = 0
b:
	m.G0 = b + 128
	return
c:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4))) = c
	*I(p.Add(a, v(u(l0))+456)) = c
	goto b
a:
	return
}
func Fn63209(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var e, G, f, g, y, H, K, z, L, A, c, h, N, O, k, P i
	var Q, l, R, S, n, T, V, B, C, o, W, X, b, D, Y, Z i
	var aa, E, q, r, s, ab, ac, ad, ae, t, F, w, af, x, ag, ah i
	var ai j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+80)) = e
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, v(u(l0))+84)) = ai
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(G) <= u(e) {
		goto c
	}
	f = e
h:
	d++
	if d&1023 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if g == 0 {
		goto c
	}
	y = f & 255
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(H) <= u(y) {
		goto c
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	z = K + y*3904
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(464), 4)))))
	if L&3 != 2 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+84))
	if 8 < u(A) {
		goto e
	}
	c = A
i:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	switch c + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
		t = 0
	}
f:
	F = 1
	*I(p.Add(a, v(u(l0))+88)) = F
	w = t + F
	*I(p.Add(a, v(u(l0))+84)) = w
	if u(w) < 9 {
		c = w
		goto i
	}
e:
	*J(p.Add(a, v(u(l0))+84)) = 4294967297
	af = *I(p.Add(a, v(u(l0))+80))
	x = af + 1
	*I(p.Add(a, v(u(l0))+80)) = x
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(x) < u(ag) {
		f = x
		goto h
	}
c:
	*J(p.Add(a, v(u(l0))+84)) = 4294967297
	ah = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = ah + 1
	return 137
a:
	ae = *I(p.Add(a, v(u(l0))+84))
	t = ae
	goto f
d:
	*I(p.Add(a, v(u(l0))+100)) = s
	*I(p.Add(a, v(u(l0))+96)) = q
	ab = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+92)) = ab
	ac = Fn63210(m, l0, z, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto r
	}
	return ac
g:
	q = c
	r = E
	s = 2
	goto d
q:
	aa = *I(p.Add(a, v(u(l0))+88))
	if aa != 1 {
		goto a
	}
	E = 18700608
	goto g
p:
	Z = *I(p.Add(a, v(u(l0))+88))
	if Z != 1 {
		goto a
	}
	E = 18700416
	goto g
b:
	D = *I(p.Add(a, v(u(l0))+84))
	if b == 0 {
		t = D
		goto f
	}
	Y = *I(p.Add(a, v(u(l0))+88))
	q = D
	r = b
	s = Y + 1
	goto d
o:
	o = *I(p.Add(a, v(u(l0))+88))
	if o == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(W) < u(o) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = X + o*320 + -320
	goto b
n:
	B = *I(p.Add(a, v(u(l0))+88))
	if B == 1 {
		goto s
	}
	if B == 2 {
		goto t
	}
	C = 0
u:
	b = C
	goto b
m:
	n = *I(p.Add(a, v(u(l0))+88))
	if n == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(T) < u(n) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = V + n*320 + -320
	goto b
l:
	l = *I(p.Add(a, v(u(l0))+88))
	if l == 0 {
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(R) < u(l) {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = S + l<<8 + -256
	goto b
k:
	k = *I(p.Add(a, v(u(l0))+88))
	if k == 0 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(P) < u(k) {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = Q + k<<8 + -256
	goto b
j:
	h = *I(p.Add(a, v(u(l0))+88))
	if h == 0 {
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(N) < u(h) {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = O + h<<8 + -256
	goto b
s:
	q = c
	r = 18700032
	s = 2
	goto d
t:
	C = 18700224
	goto u
r:
	return 0
}
func Fn63299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, D, E, g, F, q, G, K, L, c, x, N, O, P, k, Q i
	var r, R, S, T, d, y, z, U, V, W, l, X, s, Y, Z, aa i
	var e, A, C, ab, f i
	var n, t, w j
	o = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		f = 0
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 760, 4))) = f
	return 0
e:
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	if u(X-s) < 696 {
		goto f
	}
	*I(p.Add(a, v(u(l))+4)) = s + 696
	e = s
g:
	A = 0
	if e == A {
		f = A
		goto a
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = w
	C = 0
	*I(p.Add(a, v(u(e))+12)) = C
	*J(p.Add(a, v(u(e))+4)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 692, 4))) = C
	*I(p.Add(a, v(u(e))+40)) = 928361
	*I(p.Add(a, u(e))) = 11561096
	ab = 1
	*H(p.Add(a, v(u(e))+48)) = h(ab)
	*I(p.Add(a, v(u(e))+36)) = 11552320
	*I(p.Add(a, v(u(e))+16)) = e + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = w
	f = e
	goto a
d:
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	r = *I(p.Add(a, v(u(k))+4))
	if u(Q-r) < 6808 {
		goto h
	}
	*I(p.Add(a, v(u(k))+4)) = r + 6808
	d = r
i:
	y = 0
	if d == y {
		f = y
		goto a
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = t
	z = 0
	*I(p.Add(a, v(u(d))+12)) = z
	*J(p.Add(a, v(u(d))+4)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6800, 4))) = z
	*I(p.Add(a, v(u(d))+40)) = 930334
	*I(p.Add(a, u(d))) = 11561008
	U = 1
	*H(p.Add(a, v(u(d))+48)) = h(U)
	*I(p.Add(a, v(u(d))+36)) = 11560504
	*I(p.Add(a, v(u(d))+16)) = d + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = t
	f = d
	goto a
c:
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = *I(p.Add(a, v(u(g))+4))
	if u(F-q) < 64 {
		goto j
	}
	*I(p.Add(a, v(u(g))+4)) = q + 64
	c = q
k:
	x = 0
	if c == x {
		f = x
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = n
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = n
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(N)
	*I(p.Add(a, v(u(c))+44)) = 860351
	*I(p.Add(a, u(c))) = 11560868
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = n
	*I(p.Add(a, v(u(c))+40)) = 11559060
	*I(p.Add(a, v(u(c))+16)) = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = n
	f = c
	goto a
j:
	G = Fn52150(m, g, 64)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = G
		goto k
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	R = Fn52150(m, k, 6808)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		d = R
		goto i
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = Fn52150(m, l, 696)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		e = Y
		goto g
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, f, r, s, t, w, x, y, z, A, C, D, E, F, G i
	var H, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, j, k, l, g, h, n, o, ae, af, c, e i
	var d i
	_ = ac
	q = m.G0
	b = q - 208
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 241, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 242, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 243, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 245, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 246, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 247, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 249, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 250, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 251, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 252, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 253, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 254, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 255, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 257, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 258, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 259, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 261, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 262, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 263, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 265, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 266, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 267, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 268, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 269, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 270, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 271, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = J
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+4)) = s
	*I(p.Add(a, u(b))) = r
	ac = Fn9424(m, b+128, 39853, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	j = base.B2i32(f == 0)
	k = b + 128
	l = l0 + 13
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 15376, 4)))
	h = i(*B(p.Add(a, v(u(l0))+12)))
	n = *I(p.Add(a, v(u(l0))+8))
	if n != 0 {
		goto e
	}
	o = j & h
	if f == 0 {
		e = o
		goto b
	}
	if h != 0 {
		e = o
		goto b
	}
	if g == 64 {
		goto f
	}
	d = 0
a:
	m.G0 = b + 208
	return d
d:
	return 0
b:
	d = e
	goto a
e:
	if h == 0 {
		goto g
	}
	c = j ^ 1
c:
	switch n + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		e = 0
		goto b
	}
f:
	ae = Fn9479(m, k, l, g)
	a = m.M
	d = base.B2i32(ae == 0)
	goto a
g:
	if f == 0 {
		c = -1
		goto c
	}
	af = Fn9479(m, k, l, g)
	a = m.M
	c = af
	goto c
j:
	e = base.B2i32(0 < c)
	goto b
k:
	d = i(u(c) >> 31)
	goto a
i:
	d = base.B2i32(c < 1)
	goto a
h:
	d = base.B2i32(-1 < c)
	goto a
}
func Fn64791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, l, n, o, q, r, s, t, w, x, y, z, A, C i
	var D, g, E, F, G, H, K, L, N, f, O, P, Q, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, h, ad, ae, af, c i
	var ag, ah, ai, aj, ak, al, am j
	_ = X
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	if l2 == d {
		c = d
		goto a
	}
	l = Fn9471(m, l1, 228499)
	a = m.M
	if l != 0 {
		goto e
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ag
	c = d
a:
	m.G0 = e + 16
	return c
e:
	n = Fn9471(m, l1, 61394)
	a = m.M
	if n == 0 {
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ah
		c = d
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if o != 105 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if q != 112 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if r == 0 {
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ai
		c = d
		goto a
	}
d:
	s = Fn9471(m, l1, 250568)
	a = m.M
	if s == 0 {
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = aj
		c = d
		goto a
	}
	t = Fn9471(m, l1, 227986)
	a = m.M
	if t == 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = w
		*I(p.Add(a, u(l2))) = l0 + 100
		c = d
		goto a
	}
	x = Fn9471(m, l1, 61064)
	a = m.M
	if x == 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = y
		*I(p.Add(a, u(l2))) = l0 + 564
		c = d
		goto a
	}
	z = Fn9471(m, l1, 227951)
	a = m.M
	if z == 0 {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = A
		*I(p.Add(a, u(l2))) = l0 + 200
		c = d
		goto a
	}
	C = Fn9471(m, l1, 228128)
	a = m.M
	if C == 0 {
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ak
		c = d
		goto a
	}
	D = Fn9471(m, l1, 228752)
	a = m.M
	if D != 0 {
		goto f
	}
	g = Fn9646(m, e+4, 9359917)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 824, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(g)))
	K = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
g:
	L = i(u(F)>>15) & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(L)
	c = d
	goto a
h:
	if P != 262144 {
		h = 0
		goto i
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 826, 1))))
	h = i(u(ac&4) >> 2)
i:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ad {
		goto j
	}
	ae = *I(p.Add(a, u(f)))
	af = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	c = 0
	goto a
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto h
c:
	W = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	if W == 0 {
		goto m
	}
	m.ExcPending = 1
	goto b
f:
	N = Fn9471(m, l1, 372789)
	a = m.M
	if N != 0 {
		c = 1
		goto a
	}
	f = Fn9646(m, e+4, 9359917)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = Fn15645(m, l0, 262144, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto l
	}
	R = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < T {
		goto n
	}
	U = *I(p.Add(a, u(f)))
	V = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto c
m:
	m.G0 = e
	X = Fn9042(m, i(am))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn52473(m, 95242)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = 1
	goto a
k:
	return 0
}
func Fn65503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var Y, b, n, Z, aa, y, ab, e, F, c, z, ac, ad, A, ae, o i
	var B, af, ag, C, ah, G, H, q, h, k, J, f, K, r, ai, aj i
	var D, ak, L, N, O, P, E, Q, s, t, R, S, T i
	var U, w, d, x, V, g, W, X, l j
	Y = m.G0
	b = Y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	n = l1 + l2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	y = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y < 1 {
		L = l1
		N = y
		goto d
	}
	e = l1
	F = y
	c = 0
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	switch z + -43 {
	case 0:
		o = c
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if z == 9 {
		o = c
		goto b
	}
	if z == 32 {
		o = c
		goto b
	}
i:
	U = base.I64_extend_i32_u(l3)
	w = base.I64_div_u_s(j(-1), U)
	ac = *I(p.Add(a, v(u(l0))+108))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	A = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, e, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 1 <= A {
		goto k
	}
	P = A
	E = e
	V = 0
	Q = 0
l:
	if P == 0 {
		goto m
	}
	s = E
	g = V
	t = Q
e:
	if l4 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = s
n:
	if s != e {
		goto o
	}
	*I(p.Add(a, u(l5))) = 18
	l = 0
c:
	m.G0 = b + 16
	return l
o:
	if 9223372036854775808 < v(g) {
		goto p
	}
	R = t
q:
	if g < 0 {
		goto r
	}
	S = t
s:
	if c != 0 {
		goto t
	}
	T = S
u:
	if T == 0 {
		goto v
	}
	*I(p.Add(a, u(l5))) = 68
	if c != 0 {
		goto w
	}
	W = 9223372036854775807
x:
	l = W
	goto c
m:
	if l4 == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = E
y:
	*I(p.Add(a, u(l5))) = 25
	l = 0
	goto c
d:
	if l4 == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = L
z:
	if N != 0 {
		goto A
	}
	O = 25
B:
	*I(p.Add(a, u(l5))) = O
	l = 0
	goto c
a:
	return 0
k:
	G = A
	H = e
	d = 0
	q = 0
C:
	h = H + G
	k = *I(p.Add(a, v(u(b))+12))
	J = k + -48
	if u(J) < 10 {
		f = J
		goto f
	}
	if 25 < u(k+-65) {
		goto D
	}
	f = k + -55
f:
	*I(p.Add(a, v(u(b))+12)) = f
	if l3 <= f {
		s = h
		g = d
		t = q
		goto e
	}
	K = 1
	if v(d) <= v(w) {
		goto E
	}
	x = d
	r = K
g:
	ai = *I(p.Add(a, v(u(l0))+108))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	D = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, h, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D <= 0 {
		P = D
		E = h
		V = x
		Q = r
		goto l
	}
	G = D
	H = h
	d = x
	q = r
	goto C
b:
	B = e + F
	af = *I(p.Add(a, v(u(l0))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	C = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, B, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < C {
		e = B
		F = C
		c = o
		goto h
	}
	L = B
	N = C
	goto d
j:
	o = base.B2i32(c == 0)
	goto b
D:
	if 25 < u(k+-97) {
		s = h
		g = d
		t = q
		goto e
	}
	f = k + -87
	goto f
E:
	if d != w {
		goto F
	}
	if u(base.I32_wrap_i64(w*U)^-1) < u(f) {
		x = w
		r = K
		goto g
	}
F:
	x = d*base.I64_extend_i32_s(l3) + base.I64_extend_i32_u(f)
	r = q
	goto g
A:
	O = 18
	goto B
v:
	if c != 0 {
		goto G
	}
	X = g
H:
	l = X
	goto c
p:
	R = 1
	goto q
r:
	S = 1
	goto s
t:
	T = R
	goto u
w:
	W = j(-9223372036854775807 - 1)
	goto x
G:
	X = 0 - g
	goto H
}
func Fn65999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, n, ab, z, A, C, ac, ad, ae, af, D, ag, E, ah, ai i
	var F, G, c, d, o, H, q, r, K, L, N, e, f, O, P, Q i
	var R, s, t, S, T, U, g, h, V, W, X, w, Y, x, y, aj i
	var Z, aa i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay j
	k = l0 + l3
	if 7 < l3 {
		goto e
	}
	if l3 < 1 {
		goto a
	}
	l = l0
	n = l2
f:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ab)
	z = 1
	A = l + z
	if u(A) < u(k) {
		l = A
		n = n + z
		goto f
	}
a:
	return
e:
	if l4 == 0 {
		c = l0
		d = l2
		o = l3
		goto g
	}
	C = l0 - l2
	if 7 < u(C) {
		goto h
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(ac)
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(ad)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(ae)
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(af)
	D = C << 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 14733328, 4)))
	E = l2 + ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 14733360, 4)))
	F = E - ai
i:
	G = 8
	c = l0 + G
	d = F + G
	o = l3 + -8
g:
	if u(l1) < u(k) {
		goto j
	}
	H = c + o
	if l4 == 0 {
		goto c
	}
	if 15 < c-d {
		goto c
	}
	q = c
	r = d
k:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = al
	K = 8
	L = q + K
	if u(L) < u(H) {
		q = L
		r = r + K
		goto k
	}
	goto a
h:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ak
	F = l2
	goto i
j:
	if u(c) <= u(l1) {
		goto l
	}
	w = c
	Y = d
m:
	if u(k) <= u(w) {
		goto a
	}
	x = w
	y = Y
n:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aj)
	Z = 1
	aa = x + Z
	if u(aa) < u(k) {
		x = aa
		y = y + Z
		goto n
	}
	goto a
c:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	N = 8
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = am
	if u(o) < 17 {
		goto a
	}
	e = d + 32
	f = c + 16
o:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8)))
	O = 8
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ao
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = aq
	P = 32
	Q = f + P
	if u(Q) < u(H) {
		e = e + P
		f = Q
		goto o
	}
	goto a
l:
	R = l1 - c
	if l4 == 0 {
		goto d
	}
	if 15 < c-d {
		goto d
	}
	s = c
	t = d
p:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = as
	S = 8
	T = s + S
	if u(T) < u(l1) {
		s = T
		t = t + S
		goto p
	}
b:
	w = l1
	Y = d + R
	goto m
d:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	U = 8
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = at
	if R < 17 {
		goto b
	}
	g = c + 16
	h = d + 32
q:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(h+-16)), 0, 8)))
	V = 8
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(h+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = av
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = ax
	W = 32
	X = g + W
	if u(X) < u(l1) {
		g = X
		h = h + W
		goto q
	}
	goto b
	goto b
}
func Fn66415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, P, d, Q, w, x, av, n, R, y, z, S, T, g, o, A j
	var C, V, W, aw, X, Y, Z, aa, ax, ay, az, aA j
	var aB, c, ab, ac, h, D, E, e, f, ad, aC, ae, af, aD, q, ag i
	var k, ah, r, F, ai, G, H, K, l, aj, s, ak, al, am, an, aE i
	var ao, ap, L, aF, N, aq, t, ar, as, at, aG, aH, au, aI i
	O = 0
	aB = m.G0
	c = aB - 128
	m.G0 = c
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ab = 32
	ac = c + ab
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	E = base.I32_div_s(D, ab)
	e = D - E<<5
	if e&64 == 0 {
		if e == 0 {
			w = d
			x = O
		} else {
			Q = base.I64_extend_i32_u(e)
			w = d << (uint(Q) % 64)
			x = j(v(d)>>(uint(base.I64_extend_i32_u(64-e))%64)) | O<<(uint(Q)%64)
		}
	} else {
		w = 0
		x = d << (uint(base.I64_extend_i32_u(e+-64)) % 64)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = x
	f = base.I32_wrap_i64(P)
	ad = f + E<<2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = aC
	av = j(v(P) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = u(av)
	*I(p.Add(a, v(u(c))+80)) = f
	ae = 0
	*I(p.Add(a, v(u(c))+76)) = ae
	af = 32
	aD = base.I32_div_s(D+159, af)
	q = base.I32_div_s(aD*11, i(10))
	*I(p.Add(a, v(u(c))+60)) = q
	ag = c + 16
	n = *J(p.Add(a, v(u(h))+24))
	k = af - e
	if k&64 == ae {
		if k == 0 {
			y = d
			z = n
		} else {
			R = base.I64_extend_i32_u(k)
			y = n<<(uint(base.I64_extend_i32_u(64-k))%64) | j(v(d)>>(uint(R)%64))
			z = j(v(n) >> (uint(R) % 64))
		}
	} else {
		y = j(v(n) >> (uint(base.I64_extend_i32_u(k+-64)) % 64))
		z = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = z
	ah = E + 1
	S = *J(p.Add(a, v(u(c))+16))
	T = *J(p.Add(a, v(u(c))+24))
	if S|T == 0 {
		H = ah
	} else {
		r = ad + 4
		g = T
		o = S
		F = ah
		for {
			*U(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = u(o)
			A = 32
			C = j(v(o)>>(uint(A)%64)) | g<<(uint(A)%64)
			ai = r + 4
			G = F + 1
			V = j(v(g) >> (uint(A) % 64))
			if 4294967295 < v(g) {
				r = ai
				g = V
				o = C
				F = G
				continue
			}
			if C != 0 {
				r = ai
				g = V
				o = C
				F = G
				continue
			}
			break
			break
		}
		H = G
	}
	if H == 0 {
		aF = *I(p.Add(a, base.MemoryEA(m, v(u(f+q<<2)), 0, 4)))
		N = aF
		aq = q + 1
	} else {
		K = q
		l = H
		for {
			aj = l
			s = f + -4 + l<<2
			W = 0
			for {
				aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
				X = W<<32 | aw
				Y = 1000000000
				Z = base.I64_div_u_s(X, Y)
				*U(p.Add(a, u(s))) = u(Z)
				aa = X - Z*Y
				ak = aj + -1
				if ak != 0 {
					aj = ak
					s = s + -4
					W = aa
					continue
				}
				break
				break
			}
			al = -1
			am = l + al
			an = 2
			aE = *I(p.Add(a, base.MemoryEA(m, v(u(f+am<<(uint(an)%32))), 0, 4)))
			ao = K + al
			ap = base.I32_wrap_i64(aa)
			*I(p.Add(a, base.MemoryEA(m, v(u(f+ao<<(uint(an)%32))), 0, 4))) = ap
			if aE != 0 {
				L = l
			} else {
				L = am
			}
			if L != 0 {
				K = ao
				l = L
				continue
			}
			break
			break
		}
		N = ap
		aq = K
	}
	*I(p.Add(a, v(u(c))+56)) = aq
	if N == 0 {
	} else {
		t = N
		for {
			ar = *I(p.Add(a, v(u(c))+76))
			*I(p.Add(a, v(u(c))+76)) = ar + 1
			as = 10
			at = base.I32_div_u_s(t, as)
			aG = t - at*as | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(c+64-ar+8)), 0, 1))) = b(aG)
			if 9 < u(t) {
				t = at
				continue
			}
			break
			break
		}
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = az
	aA = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aA
	aH = *I(p.Add(a, v(u(h))+4))
	au = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(c))+12)) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = au
	m.T0[aH].(func(*base.Module, i, i))(m, c+12, c+88)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		return
	}
	m.G0 = c + 128
	return
}
func Fn66416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, c, d, e, g, z, A, Z, C, h, k, l, aa, ab, D, n i
	var o, E, F, G, q, r, s, ac, ad, t, H, ae, af, ag, K, ah i
	var ai, aj, ak, al, L, am, w, an, ao, x, y, N, O, ap, P, Q i
	var aq, ar, as, R, at, f, au, T, av, aw, ax, ay, U, az, V, W i
	var aA, aB, aC, aD, aE i
	var aF, aG, aH, X, aI, aJ j
	Y = m.G0
	c = Y - 64
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aH
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = X
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	z = *I(p.Add(a, v(u(e))+4))
	if z != 0 {
		goto d
	}
	A = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if Z&8 == A {
		C = A
		goto e
	}
d:
	C = z + 1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l < k {
		goto b
	}
	aa = *I(p.Add(a, v(u(c))+28))
	ab = i(*B(p.Add(a, u(e))))
	D = (aa-base.I32_wrap_i64(X))*9 + h + C + base.B2i32(ab != 0)
	if u(l) <= u(D) {
		goto b
	}
	n = l - D
	o = i(*B(p.Add(a, v(u(g))+1)))
	if o&1 == 0 {
		goto f
	}
	q = 0
	r = k
	s = n
c:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn66403(m, ac, q, 32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *I(p.Add(a, u(d)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if H == 0 {
		K = t
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn66403(m, ae, 1, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(d)))
	K = ag
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	Fn66403(m, ah, r, 48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = h
	*I(p.Add(a, v(u(c))+56)) = c + 24 - h + 17
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	aI = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = aI
	Fn66401(m, ak, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+24))
	am = *I(p.Add(a, v(u(c))+28))
	if u(am) <= u(L) {
		goto h
	}
	w = L
i:
	*I(p.Add(a, v(u(c))+24)) = w + 1
	an = *I(p.Add(a, v(u(c))+48))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+w<<2)), 0, 4)))
	x = 16
	y = ao
j:
	N = 10
	O = base.I32_div_u_s(y, N)
	ap = y - O*N | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24+x)), 0, 1))) = b(ap)
	P = x + -1
	if P != 7 {
		x = P
		y = O
		goto j
	}
	Q = 9
	*I(p.Add(a, v(u(c))+60)) = Q
	*I(p.Add(a, v(u(c))+56)) = c + 32
	*I(p.Add(a, v(u(c))+44)) = Q
	aq = *I(p.Add(a, u(d)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	aJ = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = aJ
	Fn66401(m, ar, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+24))
	at = *I(p.Add(a, v(u(c))+28))
	if u(R) < u(at) {
		w = R
		goto i
	}
h:
	f = *I(p.Add(a, u(d)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if au != 0 {
		goto k
	}
	T = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	if aw&8 == T {
		V = T
		W = f
		goto l
	}
k:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn66403(m, ax, 1, 46)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	V = az
	W = U
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Fn66403(m, aA, V, 48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	Fn66403(m, aD, s, 32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.G0 = c + 64
	return
b:
	G = 0
	q = G
	r = k
	s = G
	goto c
f:
	E = 0
	if o&16 != 0 {
		goto m
	}
	F = n
n:
	q = F
	r = o << 27 >> 31 & n
	s = E
	goto c
m:
	F = E
	goto n
a:
	return
}
func Fn66489(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var aP, b, T, F, U, V, W, X, Y, Z, aa, G, ab, ac, H, y i
	var aQ, ad, l, ae, af, z, n, o, q, r i
	var e, s, K, ag, t, ah, L, ai, aj, ak, al, am, c, aR, an, d j
	var w, N, f, ao, ap, A, aq, ar, as, at, au, av, g, aw, ax, B j
	var ay, az, aA, aB, aC, aS, aD, aT, aE, aF, h, aG, aH, C, aI, aJ j
	var aK, aL, aM, O, x, D, P, aN, aO, aU, aV, Q, R, S, E, k j
	aP = m.G0
	b = aP - 80
	m.G0 = b
	T = -1
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if F != T {
		goto f
	}
	U = base.I32_wrap_i64((e ^ l1) >> 63)
	o = T
	q = U ^ -1
	r = U ^ 2147483647
a:
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = q
	m.G0 = b + 80
	return l0
f:
	s = 0
	V = b + 64
	K = e>>63 ^ e
	ag = 4000000000
	t = 32
	ah = j(v(K) >> (uint(t) % 64))
	L = 4294967295
	ai = K & L
	aj = ag * ai
	ak = j(v(aj)>>(uint(t)%64)) + ag*ah
	al = ak&L + s*ai
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = s*K + s + s*ah + j(v(ak)>>(uint(t)%64)) + j(v(al)>>(uint(t)%64))
	*J(p.Add(a, u(V))) = al<<(uint(t)%64) | aj&L
	am = 63
	c = l1>>(uint(am)%64) ^ l1 + j(v(l1)>>(uint(am)%64))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	an = *J(p.Add(a, v(u(b))+64))
	if e < 0 {
		goto g
	}
	W = F
h:
	d = an + base.I64_extend_i32_u(W)
	w = aR + base.I64_extend_i32_u(base.B2i32(v(d) < v(an)))
	if w != 0 {
		goto i
	}
	if 4294967295 < v(c|d) {
		goto j
	}
	R = c * d
k:
	S = base.I64_div_u_s(R, j(4000000000))
	af = base.I32_wrap_i64(S*294967296 + R)
	if 0 <= e^l1 {
		n = af
		k = S
		goto b
	}
	z = af
	E = S
c:
	if z != 0 {
		goto l
	}
	n = 0
	k = 0 - E
b:
	o = n
	q = base.I32_wrap_i64(k)
	r = base.I32_wrap_i64(j(v(k) >> 32))
	goto a
m:
	aQ = m.G0
	ad = 16
	l = aQ - ad
	m.G0 = l
	Fn9612(m, l, x, D, 4000000000, 0, 0)
	a = m.M
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aV = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(b))) = aV
	*J(p.Add(a, v(u(b))+8)) = aU
	m.G0 = l + ad
	Q = *J(p.Add(a, u(b)))
	ae = base.I32_wrap_i64(Q*294967296 + x)
	if -1 < O {
		n = ae
		k = Q
		goto b
	}
	z = ae
	E = Q
	goto c
d:
	ab = base.B2i32(aN == 0) & base.B2i32(aO == 2000000000)
	ac = G & ab
	if ac != 0 {
		goto n
	}
	H = 2147483647
o:
	y = ac + -1
	if ab == 0 {
		goto p
	}
	o = y
	q = y
	r = H
	goto a
e:
	Z = b + 16
	h = 32
	aG = j(v(c) >> (uint(h) % 64))
	aH = j(v(d) >> (uint(h) % 64))
	C = 4294967295
	aI = c & C
	aJ = d & C
	aK = aI * aJ
	aL = j(v(aK)>>(uint(h)%64)) + aI*aH
	aM = aL&C + aG*aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8))) = aF*d + w*c + aG*aH + j(v(aL)>>(uint(h)%64)) + j(v(aM)>>(uint(h)%64))
	*J(p.Add(a, u(Z))) = aM<<(uint(h)%64) | aK&C
	O = e ^ l1
	x = *J(p.Add(a, v(u(b))+16))
	D = *J(p.Add(a, v(u(b))+24))
	if D != 0 {
		goto q
	}
	P = base.I64_div_u_s(x, j(4000000000))
	aa = base.I32_wrap_i64(P*294967296 + x)
	if O < 0 {
		z = aa
		E = P
		goto c
	}
	n = aa
	k = P
	goto b
j:
	aF = 0
	goto e
i:
	if c == 0 {
		R = s
		goto k
	}
	N = 0
	X = b + 32
	f = 32
	ao = j(v(c) >> (uint(f) % 64))
	ap = j(v(w) >> (uint(f) % 64))
	A = 4294967295
	aq = c & A
	ar = w & A
	as = aq * ar
	at = j(v(as)>>(uint(f)%64)) + aq*ap
	au = at&A + ao*ar
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = N*w + N*c + ao*ap + j(v(at)>>(uint(f)%64)) + j(v(au)>>(uint(f)%64))
	*J(p.Add(a, u(X))) = au<<(uint(f)%64) | as&A
	Y = b + 48
	av = 0
	g = 32
	aw = j(v(d) >> (uint(g) % 64))
	ax = j(v(c) >> (uint(g) % 64))
	B = 4294967295
	ay = d & B
	az = c & B
	aA = ay * az
	aB = j(v(aA)>>(uint(g)%64)) + ay*ax
	aC = aB&B + aw*az
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = av*c + av*d + aw*ax + j(v(aB)>>(uint(g)%64)) + j(v(aC)>>(uint(g)%64))
	*J(p.Add(a, u(Y))) = aC<<(uint(g)%64) | aA&B
	aS = *J(p.Add(a, v(u(b))+40))
	aD = *J(p.Add(a, v(u(b))+56))
	aT = *J(p.Add(a, v(u(b))+32))
	if base.B2i32(aS != 0)|base.B2i32(v(aD+aT) < v(aD)) != 1 {
		aF = N
		goto e
	}
	aE = -1
	aN = aE
	aO = aE
	G = base.I32_wrap_i64(j(v(e^l1) >> 63))
	goto d
g:
	W = -294967296 - F
	goto h
q:
	if v(D) < 2000000000 {
		goto m
	}
	aN = x
	aO = D
	G = base.I32_wrap_i64(j(v(O) >> 63))
	goto d
n:
	H = -2147483648
	goto o
p:
	if G == 0 {
		o = y
		q = y
		r = H
		goto a
	}
	o = -1
	q = 0
	r = -2147483648
	goto a
l:
	n = -294967296 - z
	k = E ^ -1
	goto b
}
