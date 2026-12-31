package p188

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p187"
	"sync/atomic"
	p "unsafe"
)

func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, K, t, c, L, w, N, h, O, P, b, Q, R, S, x, T i
	var d, U, V, W, j, X, Y, Z, aa, y, ab, ac, ad, ae, af, k i
	var ag, l, n, ah, ai, aj, o, ak, al, am, an, ao, ap, aq, ar, as i
	var z, at, A, au, B, av, aw, ax, ay, az, C, D, aA, aB, aC, E i
	var aD, F, G, e, aE, aF, aG, H, aH, J, aI, aJ, aK, q, aL, f i
	var aM, aN, g, aO, r i
	_, _, _ = an, av, ay
	if l1 == 0 {
		goto h
	}
	s = 0
	if l1 != 0 {
		goto i
	}
	t = -1
j:
	if l2 != 0 {
		r = s
		goto b
	}
	if t == 0 {
		r = s
		goto b
	}
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 64, 4)))
	if w != 0 {
		h = w
		goto l
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	h = N
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 4)))
	b = Fn5496(m, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 522226, 452, 312974)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 20, 524299, x, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
b:
	return r
h:
	if l2 != 0 {
		goto k
	}
	return 0
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = K
	goto j
m:
	if l1 == 0 {
		goto n
	}
	d = 0
	if l1 == d {
		j = d
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if U <= d {
		j = 0
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+0)), 0, 4)))
	j = W
e:
	X = Fn5501(m, b, h, j, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 522226, 459, 312974)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 20, 524299, y, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = d
c:
	Fn5498(m, b)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		r = g
		goto b
	}
a:
	return 0
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = 0
	if l0 == n {
		o = n
		goto g
	}
	ah = *I(p.Add(a, u(l0)))
	if ah != 0 {
		o = n
		goto g
	}
	ai = *I(p.Add(a, v(u(l0))+1768))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 4)))
	o = aj
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = o
	ak = *I(p.Add(a, v(u(l0))+1768))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	am = *I(p.Add(a, v(u(b))+16))
	an = Fn5531(m, am, al&196608)
	a = m.M
	ao = Fn180(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+32))
	ar = Fn5492(m, b, ao, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto o
	}
	g = 0
	goto c
n:
	ac = Fn5500(m, b, h, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 522226, 464, 312974)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, 524299, k, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = k
	goto c
o:
	z = *I(p.Add(a, v(u(l0))+948))
	if z != 0 {
		goto p
	}
	A = -1
q:
	if !(A < 1) {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = l0 + 944
	}
	au = *I(p.Add(a, v(u(l0))+60))
	if au != 0 {
		goto r
	}
	B = 216579
s:
	av = Fn5509(m, b, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+940))
	ay = Fn5530(m, l, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1940, 4)))
	if C != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = C
	}
	D = *I(p.Add(a, v(u(c))+116))
	if D == 0 {
		goto t
	}
	aA = *I(p.Add(a, v(u(c))+120))
	aB = m.T0[D].(func(*base.Module, i, i) i)(m, b, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = aB
u:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1968, 4))) = aE
	aF = *I(p.Add(a, v(u(l0))+1964))
	Fn4942(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 0
	*I(p.Add(a, v(u(l0))+1964)) = H
	if l1 == H {
		f = e
		goto d
	}
	aH = *I(p.Add(a, v(u(b))+80))
	if aH == 0 {
		f = e
		goto d
	}
	J = Fn5495(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1964)) = J
	if J != 0 {
		f = e
		goto d
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 522226, 519, 312974)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 20, 524299, q, q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = q
d:
	aM = *I(p.Add(a, v(u(l0))+940))
	Fn5535(m, aM, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = f
	goto c
p:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = at
	goto q
r:
	B = 82654
	goto s
t:
	E = Fn5483(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	F = 0
	if F < E {
		goto v
	}
	G = F
w:
	e = G
	goto u
v:
	G = E
	goto w
}
func Fn690(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, H, q, h, r, b, s, f, J, t, K, w, L, N, x, O i
	var P, e, Q, y, R, S, z, j, T, U, g, A, k, V, W, X i
	var Y, Z, aa, ab, ac, ad, C, ae, c, af, ag, l, n, ah, ai, aj i
	var D, ak, al, am, E, an, ao, F, ap, aq, ar, as, at, d, G, au i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if u(H) <= u(o) {
		d = 1
		goto b
	}
	q = m.G4
	h = o
e:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = r
	b = l0 + 60 + h*28
	s = *I(p.Add(a, v(u(l0))+40))
	if s == r {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 68, 4)))
	if t == 0 {
		x = s
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w != 1 {
		d = w
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+40))
	x = N
h:
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+12))
	e = Fn1274(m, x, O+P, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e < 0 {
		goto i
	}
	y = 1
	if e != 0 {
		j = y
		goto f
	}
	if f == 0 {
		j = y
		goto f
	}
	R = *I(p.Add(a, v(u(l0))+40))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	if S&8 != 0 {
		goto j
	}
	z = -2
k:
	j = z
f:
	if e != f {
		goto l
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	T = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = T + f
	U = *I(p.Add(a, v(u(l0))+984))
	g = U + 1
	*I(p.Add(a, v(u(l0))+984)) = g
	A = *I(p.Add(a, v(u(l0))+988))
	if u(g) < u(A) {
		h = g
		goto e
	}
	k = 1
	if g != A {
		d = k
		goto b
	}
	V = i(*B(p.Add(a, v(u(l0))+56)))
	if V&16 == 0 {
		d = k
		goto b
	}
	G = k
m:
	Fn676(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return G
b:
	return d
n:
	ar = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = ar + e
	as = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = as - e
	at = *I(p.Add(a, v(u(l0))+984))
	h = at
	goto e
c:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if af == 0 {
		goto d
	}
	ag = i(*B(p.Add(a, v(u(l0))+56)))
	if ag&2 == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(b))+16))
	n = Fn3730(m, l, 525115, 2000)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if n != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 525115, 2002, 163103)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = 0
	Fn654(m, l0, 80, 786691, D, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return -2
l:
	if e != 0 {
		goto n
	}
	c = j
	goto c
g:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 525115, 1967, 163103)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = 0
	Fn654(m, l0, 80, 128, C, C)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		c = -2
		goto c
	}
a:
	return 0
i:
	W = *I(p.Add(a, v(u(l0))+40))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	if X&8 != 0 {
		c = 0
		goto c
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 525115, 1961, 163103)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(q)))
	Fn2574(m, 2, aa, 385797, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = -2
	goto c
j:
	z = 0
	goto k
d:
	an = *I(p.Add(a, v(u(l0))+8))
	if an == 0 {
		d = c
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	ao = *I(p.Add(a, v(u(l0))+984))
	F = ao + 1
	*I(p.Add(a, v(u(l0))+984)) = F
	ap = *I(p.Add(a, v(u(l0))+988))
	if F != ap {
		d = c
		goto b
	}
	aq = i(*B(p.Add(a, v(u(l0))+56)))
	if aq&16 != 0 {
		G = c
		goto m
	}
	d = c
	goto b
o:
	if l == 0 {
		goto p
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, v(u(b))+12))
	base.MemoryCopy(m, n, al+am, l)
p:
	E = 0
	*I(p.Add(a, v(u(b))+20)) = E
	*I(p.Add(a, v(u(b))+12)) = E
	*I(p.Add(a, u(b))) = n
	goto d
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, z, f, A, C, D, E, F, G, J, K, L, g, N, j, O i
	var P, k, Q, R, b, S, c, T, V, l, W, n, X, Y, o, q i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, r, s, am i
	var t, an, d, ao, w, ap, aq, x, ar, as, at, au, y i
	_, _, _, _ = Y, ab, ag, ai
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if l2 == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 1))))
	if D&8 != 0 {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Fn1490(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = 0
j:
	G = Fn274(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 531317, 1460, 420556)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 1))))
	if P&8 != 0 {
		goto b
	}
	k = *I(p.Add(a, u(j)))
	if k < 772 {
		goto b
	}
	if k == 65536 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+60))
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if R != 4 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+2284)) = 1
b:
	if f == 0 {
		goto g
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4))) = b
	*I(p.Add(a, v(u(l0))+136)) = b
	*I(p.Add(a, v(u(l0))+64)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4))) = b
	Fn135(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	l = V & 8
	W = *I(p.Add(a, v(u(l0))+60))
	if W == 0 {
		goto l
	}
	if l != 0 {
		goto h
	}
	n = *I(p.Add(a, u(c)))
	if n < 772 {
		goto h
	}
	if n != 65536 {
		goto m
	}
h:
	Fn336(m, l0, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(88), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l0))+56)) = 16
n:
	aj = *I(p.Add(a, v(u(l0))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 1))))
	if al&8 == 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+924))
	s = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 268, 2))) = h(s)
	*I(p.Add(a, v(u(r))+264)) = s
	Fn94(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1944, 4)))
	if t != 0 {
		d = t
		goto o
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 4)))
	d = an
o:
	Fn860(m, l0, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	if f != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 1))))
	if aq&8 != 0 {
		goto c
	}
	x = *I(p.Add(a, u(w)))
	if x < 772 {
		goto c
	}
	if x == 65536 {
		goto c
	}
	ar = *I(p.Add(a, v(u(l0))+460))
	if ar == 0 {
		goto c
	}
	as = *I(p.Add(a, v(u(l0))+592))
	if as != 0 {
		goto i
	}
c:
	m.T0[d].(func(*base.Module, i, i, i))(m, z, 32, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	if l3 != 0 {
		y = 1
		goto p
	}
	Fn860(m, l0, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 2
p:
	return y
a:
	return 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = 0
	goto f
l:
	if l != 0 {
		goto d
	}
	o = *I(p.Add(a, u(c)))
	if o < 772 {
		goto d
	}
	if o == 65536 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+2264))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 1))))
	if Z&1 == 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+1880))
	ab = Fn467(m, q, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ae = *I(p.Add(a, v(u(l0))+936))
	if ae == 0 {
		goto q
	}
	af = *I(p.Add(a, v(u(l0))+2264))
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, af, i(104), 4))), base.Ui32(i(1))))
q:
	*I(p.Add(a, v(u(l0))+56)) = 17
	ah = *I(p.Add(a, v(u(l0))+2264))
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ah, i(76), 4))), base.Ui32(i(1))))
	goto n
d:
	Fn336(m, l0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, D, b, E, f, F, G, H, J, K, L, N, O, P i
	var Q, g, R, S, T, l, n, U, V, W, X, h, Y, Z, aa, o i
	var ab, ac, j, ad, k, ae, af, ag, q, r, ah, ai, aj, d, ak, s i
	var al, am, an, ao, ap, t, w, aq, ar, as, at, au, av, aw, ax, x i
	var y, z, e i
	A = m.G0
	c = A - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	f = E
f:
	if 3 < u(f) {
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, c+15, b+f, 4-f, 0, c+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < H {
		goto h
	}
	*I(p.Add(a, v(u(l0))+52)) = 3
	e = 0
b:
	m.G0 = c + 16
	return e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d & 255
	ak = i(*B(p.Add(a, u(b))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4))) = ak
	s = l0 + 2312
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 116, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 1))))
	if ao&8 != 0 {
		t = 0
		goto j
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	t = base.B2i32(ap == 2)
j:
	if t == 0 {
		goto k
	}
	w = 4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2428, 4)))
	ar = *I(p.Add(a, v(u(l0))+168))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	x = as
	y = aq + w
	z = w
l:
	*I(p.Add(a, v(u(l0))+176)) = z
	*I(p.Add(a, v(u(l0))+172)) = x
	*I(p.Add(a, v(u(l0))+596)) = y
	e = 1
	goto b
g:
	ab = *I(p.Add(a, v(u(l0))+60))
	if ab == 0 {
		goto m
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = ac
c:
	goto i
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	switch K + -20 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 531317, 1603, 235871)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 10, 133, h, h)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		e = h
		goto b
	}
a:
	return 0
o:
	Z = *I(p.Add(a, v(u(l0))+176))
	aa = *I(p.Add(a, v(u(c))+8))
	o = Z + aa
	*I(p.Add(a, v(u(l0))+176)) = o
	f = o
	goto f
n:
	L = *I(p.Add(a, v(u(l0))+176))
	if L != 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+8))
	if N != 1 {
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if O == 1 {
		goto p
	}
e:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531317, 1582, 235871)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 10, 103, g, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = g
	goto b
p:
	S = *I(p.Add(a, v(u(l0))+116))
	if S != 0 {
		goto q
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if T&8 != 0 {
		e = 0
		goto b
	}
q:
	l = 257
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	*I(p.Add(a, v(u(l0))+176)) = 0
	n = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4))) = l
	U = *I(p.Add(a, v(u(l0))+168))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*I(p.Add(a, v(u(l0))+172)) = V
	e = n
	goto b
m:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	ad = *I(p.Add(a, v(u(l0))+116))
	if ad == 1 {
		d = j
		goto c
	}
	if j&255 != 0 {
		d = j
		goto c
	}
	k = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if ae != 0 {
		d = k
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if af != 0 {
		d = k
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if ag != 0 {
		d = k
		goto c
	}
	q = 0
	*I(p.Add(a, v(u(l0))+176)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if r == q {
		goto d
	}
	ah = *I(p.Add(a, v(u(l0))+36))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i, i, i, i))(m, 0, ah, 22, b, 4, C, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
k:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	au = i(*B(p.Add(a, v(u(b))+1)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aw = *I(p.Add(a, v(u(l0))+168))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	x = ax + 4
	y = at<<8 | au<<16 | av
	z = 0
	goto l
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, h, b, A, s, n, ar, as, C, o, at, au, av, D, E, F i
	var G, H, J, t, f, aw, ax, ay, az, K, w, L, N, x, O, P i
	var j, k, c, aA, Q, R, aB, g, aC, aD, aE, S, T, U, V, W i
	var X, aF, aG, Y, aH, Z, aI, aJ, aK, aL, aa, y, aM, aN, aO, ab i
	var ac, ad, ae, af, l, q, r, e, ag, aP, aQ, aR, ah, ai, aj, ak i
	var al, am, an, aS, aT, aU, aV, aW, aX, ao, z, ap, d i
	aq = m.G0
	h = aq - 16
	m.G0 = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2012, 4))) = b
	A = 9375136
	s = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if n == 65536 {
		t = A
		goto c
	}
	if n == 131071 {
		goto l
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 1))))
	if as&8 != 0 {
		goto e
	}
	if n < 772 {
		goto e
	}
	if n != 65536 {
		t = A
		goto c
	}
e:
	C = 0
	o = *I(p.Add(a, v(u(l0))+36))
	if b == o {
		H = C
		goto f
	}
	at = *I(p.Add(a, v(u(l0))+12))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 116, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 1))))
	if av&8 != 0 {
		goto m
	}
	if b < o {
		goto n
	}
	D = 1
o:
	J = D
p:
	if 0 <= J {
		goto q
	}
	d = 266
a:
	m.G0 = h + 16
	return d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 464, 4)))
	if aw != 0 {
		goto r
	}
	ax = *I(p.Add(a, v(u(l0))+1840))
	if ax == 0 {
		goto g
	}
s:
	d = 258
	goto a
l:
	t = 9375216
	goto c
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = C
	goto a
f:
	J = H
	goto p
m:
	if b == 256 {
		goto t
	}
	E = b
u:
	if o == 256 {
		goto v
	}
	F = o
w:
	if F < E {
		goto x
	}
	G = 1
y:
	H = G
	goto f
n:
	D = -1
	goto o
t:
	E = 65280
	goto u
v:
	F = 65280
	goto w
x:
	G = -1
	goto y
g:
	y = 772
	if b == y {
		ae = 0
		goto h
	}
	aM = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 116, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 1))))
	if aO&8 != 0 {
		goto z
	}
	if b < y {
		goto A
	}
	ab = 1
B:
	af = ab
C:
	if -1 < af {
		goto D
	}
	l = b
E:
	q = t
	r = 0
F:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if e == 0 {
		goto G
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	if ag == 0 {
		z = r
		goto d
	}
	if l == e {
		al = 0
		goto i
	}
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 116, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 40, 1))))
	if aR&8 != 0 {
		goto H
	}
	if l < e {
		goto I
	}
	ah = 1
J:
	am = ah
K:
	if am < 0 {
		z = r
		goto d
	}
	an = m.T0[ag].(func(*base.Module) i)(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = Fn935(m, l0, an)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 0 {
		z = 1
		goto d
	}
	Fn962(m, l0, e, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = an
	*I(p.Add(a, v(u(l0))+36)) = e
	aW = Fn626(m, l0, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto L
	}
	ao = 786691
M:
	d = ao
	goto a
r:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 1))))
	if az&8 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 468, 4))) = 1
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = K
	w = 159
	L = *I(p.Add(a, v(u(f))+460))
	if L == K {
		d = w
		goto a
	}
	N = *I(p.Add(a, v(u(f))+456))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if L+-1 != x {
		d = w
		goto a
	}
	O = 0
	*I(p.Add(a, v(u(f))+460)) = O
	P = N + 1
	*I(p.Add(a, v(u(f))+456)) = P + x
	if !(769 <= b) {
		d = 292
		goto a
	}
	j = x
	k = P
	c = O
j:
	if u(j) < 2 {
		goto N
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	Q = j + -2
	R = k + 2
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+1)), 0, 1))))
	g = aA<<8 | aB
	if g == c {
		W = 0
		goto k
	}
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 116, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 40, 1))))
	if aE&8 != 0 {
		goto O
	}
	if g < c {
		goto P
	}
	S = 1
Q:
	X = S
R:
	if X < 1 {
		j = Q
		k = R
		goto j
	}
	aF = Fn958(m, l0, g, h+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto S
	}
	Y = c
T:
	j = Q
	k = R
	c = Y
	goto j
N:
	if j != 0 {
		d = w
		goto a
	}
	if c == 0 {
		goto s
	}
	aH = *I(p.Add(a, v(u(l0))+1840))
	if aH == 0 {
		goto U
	}
	if c == 772 {
		goto V
	}
	Z = 258
W:
	d = Z
	goto a
k:
	X = W
	goto R
O:
	if g == 256 {
		goto X
	}
	T = g
Y:
	if c == 256 {
		goto Z
	}
	U = c
aa:
	if U < T {
		goto ab
	}
	V = 1
ac:
	W = V
	goto k
P:
	S = -1
	goto Q
X:
	T = 65280
	goto Y
Z:
	U = 65280
	goto aa
ab:
	V = -1
	goto ac
b:
	return 0
S:
	Y = g
	goto T
U:
	Fn962(m, l0, c, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+36)) = c
	aJ = *I(p.Add(a, v(u(h))+12))
	*I(p.Add(a, v(u(l0))+12)) = aJ
	aK = Fn626(m, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto ad
	}
	aa = 786691
ae:
	d = aa
	goto a
V:
	Z = 0
	goto W
ad:
	aa = 0
	goto ae
h:
	af = ae
	goto C
z:
	if b == 256 {
		goto af
	}
	ac = b
ag:
	if y < ac {
		goto ah
	}
	ad = 1
ai:
	ae = ad
	goto h
A:
	ab = -1
	goto B
af:
	ac = 65280
	goto ag
ah:
	ad = -1
	goto ai
D:
	l = 771
	goto E
G:
	if r != 0 {
		goto aj
	}
	ap = 396
ak:
	d = ap
	goto a
d:
	q = q + 12
	r = z
	goto F
i:
	am = al
	goto K
H:
	if l == 256 {
		goto al
	}
	ai = l
am:
	if e == 256 {
		goto an
	}
	aj = e
ao:
	if aj < ai {
		goto ap
	}
	ak = 1
aq:
	al = ak
	goto i
I:
	ah = -1
	goto J
al:
	ai = 65280
	goto am
an:
	aj = 65280
	goto ao
ap:
	ak = -1
	goto aq
L:
	ao = 0
	goto M
aj:
	ap = 258
	goto ak
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, c, C, D, l, E, n, F, G, o, H, q, d, r, e, s i
	var J, K, L, N, t, O, w, f, P, Q, R, S, T, g, x, U i
	var V, y, W, X, Y, h, Z, aa, ab, j, ac, ad, ae, af, z, ag i
	var ah, ai, aj, k, ak, b i
	A = m.G0
	c = A - 32
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 529337, 999, 292118)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 786690, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = -1
b:
	m.G0 = c + 32
	return b
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 16 {
		goto c
	}
	if n == 16384 {
		goto c
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 529337, 1005, 292118)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 151, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = -1
		goto b
	}
a:
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == 0 {
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if r != 0 {
		goto g
	}
	e = 9359917
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if s != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 529337, 1015, 292118)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	*I(p.Add(a, u(c))) = L
	Fn2574(m, 6, 237, 174561, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = -2
	goto b
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if g == 0 {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if x != 0 {
		goto k
	}
j:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 529337, 1029, 292118)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 6, 150, y, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = -2
	goto b
g:
	e = r
	goto h
i:
	t = 0
	if l1 == t {
		w = t
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = O
l:
	f = m.T0[s].(func(*base.Module, i, i, i, i, i, i) i)(m, q, l1, l2, w, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 < f {
		b = f
		goto b
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 529337, 1023, 292118)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = S
	Fn2574(m, 6, 234, 174561, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = f
	goto b
k:
	X = i(*B(p.Add(a, v(u(g))+4)))
	if X&2 == 0 {
		z = x
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	h = Fn3275(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 529337, 1033, 292118)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 163, j, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = j
	goto b
n:
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 529337, 1033, 292118)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 155, k, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = k
	goto b
d:
	ag = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
	goto b
m:
	if l1 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
		b = 1
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(ad) < u(h) {
		goto n
	}
	ae = *I(p.Add(a, v(u(l0))+64))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	z = af
	goto d
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, e, y, b, z, A, f, B, C, E, F, G, H, g, K i
	var L, N, O, h, P, Q, k, R, S, T, l, V, W, X, Y, n i
	var Z, aa, o, ab, ac, ad, q, ae, af, ag, r, ah i
	var s, t j
	var c d
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 523578, 395, 1065855)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 786690, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 523578, 400, 1065855)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 786690, f, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
e:
	C = *I(p.Add(a, v(u(l0))+4))
	switch C + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 523578, 468, 1065855)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 15, 129, r, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if Y != 8 {
		goto i
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_ge(c, d(-2.147483648e+09)) == 0 {
		goto b
	}
	if base.F64_le(c, d(2.147483647e+09)) == 0 {
		goto b
	}
	n = base.I32_trunc_sat_f64_s(c)
	if base.F64_ne(c, base.F64_convert_i32_s(n)) != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
	return 1
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch O + -4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	W = Fn3824(m, l0, l1, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return W
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch E + -4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	L = Fn3824(m, l0, l1, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
m:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if 4294967295 < v(s+2147483648) {
		goto n
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(s)
	return 1
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = F
	return 1
n:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 523578, 418, 1065855)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 15, 126, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
k:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if 2147483647 < v(t) {
		goto o
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(t)
	return 1
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if !(h < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
		return 1
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 523578, 436, 1065855)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 126, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
o:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 523578, 444, 1065855)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 126, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
i:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 523578, 464, 1065855)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 15, 130, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
b:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 523578, 461, 1065855)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 126, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
}
func Fn4492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, h, x, e, ar, as, f, at, au, av, y, aw, g, c, ax, U i
	var z, ay, az, aA, b, aB, k, A, aC, C, aD, V, W, aE, X, aF i
	var aG, aH, aI, l, D, aJ, E, aK, Y, Z, aL, aa, aM, aN, aO, aP i
	var n, F, aQ, G, aR, ab, ac, aS, ad, aT, aU, aV, aW, o, H, aX i
	var K, aY, ae, af, aZ, ag, a0, a1, a2, a3, q, L, a4, N, a5, ah i
	var ai, a6, aj, a7, a8, a9, ba, r, O, bb, P, bc, ak, al, bd, am i
	var be, bf, bg, bh, s, Q, bi, R, bj, an, ao, bk, ap, bl, t, bm i
	var bn, bo, bp, bq, T, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var d, w i
	var bC j
	_, _ = bs, bu
	aq = m.G0
	h = aq - 16
	m.G0 = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = Fn4476(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn1530(m, l1, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 531579, 995, 85843)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 15, 119, y, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = y
d:
	m.G0 = h + 16
	return w
a:
	return 0
f:
	if e == 0 {
		goto b
	}
	g = 0
	c = 1
g:
	if f != 0 {
		goto h
	}
	U = -1
i:
	if U <= g {
		w = c
		goto d
	}
	z = 0
	if f == z {
		b = z
		goto e
	}
	if g < 0 {
		b = z
		goto e
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ay <= g {
		b = 0
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+g<<2)), 0, 4)))
	b = aA
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = aB
	A = 299522
j:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	C = Fn3556(m, aC)
	a = m.M
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	V = Fn3556(m, aD)
	a = m.M
	if C != V {
		X = V
		goto k
	}
	W = 1
	aE = i(*B(p.Add(a, u(k))))
	if aE != 0 {
		k = k + W
		A = A + W
		goto j
	}
	X = C
k:
	if C-X != 0 {
		goto l
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aG = Fn4494(m, e+28, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	d = c
c:
	g = g + 1
	c = d
	goto g
b:
	w = 0
	goto d
h:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = ax
	goto i
l:
	aI = *I(p.Add(a, v(u(b))+4))
	l = aI
	D = 232944
m:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	E = Fn3556(m, aJ)
	a = m.M
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	Y = Fn3556(m, aK)
	a = m.M
	if E != Y {
		aa = Y
		goto n
	}
	Z = 1
	aL = i(*B(p.Add(a, u(l))))
	if aL != 0 {
		l = l + Z
		D = D + Z
		goto m
	}
	aa = E
n:
	if E-aa != 0 {
		goto o
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aN = Fn4494(m, e+32, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	d = c
	goto c
o:
	aP = *I(p.Add(a, v(u(b))+4))
	n = aP
	F = 66308
p:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	G = Fn3556(m, aQ)
	a = m.M
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ab = Fn3556(m, aR)
	a = m.M
	if G != ab {
		ad = ab
		goto q
	}
	ac = 1
	aS = i(*B(p.Add(a, u(n))))
	if aS != 0 {
		n = n + ac
		F = F + ac
		goto p
	}
	ad = G
q:
	if G-ad != 0 {
		goto r
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aU = Fn4494(m, e+36, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	d = c
	goto c
r:
	aW = *I(p.Add(a, v(u(b))+4))
	o = aW
	H = 155499
s:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	K = Fn3556(m, aX)
	a = m.M
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	ae = Fn3556(m, aY)
	a = m.M
	if K != ae {
		ag = ae
		goto t
	}
	af = 1
	aZ = i(*B(p.Add(a, u(o))))
	if aZ != 0 {
		o = o + af
		H = H + af
		goto s
	}
	ag = K
t:
	if K-ag != 0 {
		goto u
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	a1 = Fn4494(m, e+40, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto b
	}
	d = c
	goto c
u:
	a3 = *I(p.Add(a, v(u(b))+4))
	q = a3
	L = 484675
v:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	N = Fn3556(m, a4)
	a = m.M
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	ah = Fn3556(m, a5)
	a = m.M
	if N != ah {
		aj = ah
		goto w
	}
	ai = 1
	a6 = i(*B(p.Add(a, u(q))))
	if a6 != 0 {
		q = q + ai
		L = L + ai
		goto v
	}
	aj = N
w:
	if N-aj != 0 {
		goto x
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	a8 = Fn4494(m, e+44, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	d = c
	goto c
x:
	ba = *I(p.Add(a, v(u(b))+4))
	r = ba
	O = 155330
y:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	P = Fn3556(m, bb)
	a = m.M
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	ak = Fn3556(m, bc)
	a = m.M
	if P != ak {
		am = ak
		goto z
	}
	al = 1
	bd = i(*B(p.Add(a, u(r))))
	if bd != 0 {
		r = r + al
		O = O + al
		goto y
	}
	am = P
z:
	if P-am != 0 {
		goto A
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	bf = Fn4494(m, e+48, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto b
	}
	d = c
	goto c
A:
	bh = *I(p.Add(a, v(u(b))+4))
	s = bh
	Q = 235518
B:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	R = Fn3556(m, bi)
	a = m.M
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	an = Fn3556(m, bj)
	a = m.M
	if R != an {
		ap = an
		goto C
	}
	ao = 1
	bk = i(*B(p.Add(a, u(s))))
	if bk != 0 {
		s = s + ao
		Q = Q + ao
		goto B
	}
	ap = R
C:
	if R-ap != 0 {
		goto D
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = Fn3936(m, x, bl, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if t == 0 {
		goto E
	}
	bn = Fn4495(m, x, t)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto F
	}
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 531579, 1028, 85843)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 15, 786691, T, T)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn3900(m, t)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	w = T
	goto d
D:
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 531579, 1048, 85843)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = bC
	Fn2574(m, 15, 120, 173452, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = 0
	goto c
E:
	bw = *I(p.Add(a, v(u(b))+8))
	bx = Fn4496(m, e, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto b
	}
	d = c
	goto c
F:
	bu = Fn3900(m, t)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = c
	goto c
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aK, H, h, l, b, j, c, r, aj, aL, J, ak, al, s, K, L i
	var am, aM, aN, aO, aP, an, ao, aQ, ap, N, aq, O, ar, t, w, x i
	var P, aR, d, aS, aT, Q, R, T, n, y, as, at, au, z, g, k i
	var U, aU, e, aV, aW, V, W, X, o, A, av, aw, ax, C, ay, az i
	var Y, aX, f, aY, aZ, Z, aa, ab, q, D, aA, aB, aC, E, a0, aD i
	var F, ac, ad, aE, a1, a2, a3, a4, aF, aG, a5, aH, ae, af, ag, a6 i
	var ah, ai, G, aI, aJ i
	if u(l3) < 2 {
		goto o
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aK == 46 {
		goto a
	}
o:
	H = 0
	h = l0
	l = l1
	b = 1
	j = H
	c = H
p:
	if l == 0 {
		goto q
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != 42 {
		goto r
	}
	aj = 1
	if l == aj {
		J = aj
		goto s
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+1)), 0, 1))))
	J = base.B2i32(aL == 46)
s:
	if c != 0 {
		goto a
	}
	if b&8|j != 0 {
		goto a
	}
	ak = 1
	al = base.B2i32(b&ak != 0)
	if base.B2i32(l4&4 == H)|al&J != ak {
		goto a
	}
	if (al|J)&1 == 0 {
		goto a
	}
	t = b & -10
	w = 0
	x = h
d:
	h = h + 1
	l = l + -1
	b = t
	j = w
	c = x
	goto p
k:
	return aJ
t:
	g = c ^ -1 + (l0 + l1)
	k = c - l0
	if u(l3) < u(g+k) {
		goto b
	}
	U = 0
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0
	Fn5325(m, e+12, e+8, k, l4)
	a = m.M
	aV = *I(p.Add(a, v(u(e))+8))
	if aV != k {
		C = U
		goto e
	}
	aW = *I(p.Add(a, v(u(e))+12))
	V = aW
	W = l2
	X = k
u:
	if X != 0 {
		goto v
	}
	C = 1
e:
	m.G0 = e + 16
	if C == 0 {
		goto b
	}
	ay = l2 + (l3 - g)
	az = c + 1
	Y = 0
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ay
	Fn5325(m, f+12, f+8, g, l4)
	a = m.M
	aY = *I(p.Add(a, v(u(f))+8))
	if aY != g {
		E = Y
		goto f
	}
	aZ = *I(p.Add(a, v(u(f))+12))
	Z = aZ
	aa = az
	ab = g
w:
	if ab != 0 {
		goto x
	}
	E = 1
f:
	m.G0 = f + 16
	if E == 0 {
		goto b
	}
	if c != l0 {
		goto l
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if a0 != 46 {
		goto l
	}
	if l3 == g {
		goto b
	}
	af = i(u(l4&8) >> 3)
m:
	ag = l2 + k
	if ay != ag+1 {
		goto y
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if a6 == 42 {
		goto n
	}
y:
	ah = ag
	ai = l3 - l1 + 1
z:
	if ai == 0 {
		goto n
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if u((G+-48)&255) < 10 {
		goto c
	}
	if u((G+-65)&255) < 26 {
		goto c
	}
	aI = G & 255
	if af&base.B2i32(aI == 46) != 0 {
		goto c
	}
	if aI == 45 {
		goto c
	}
	if 25 < u((G+-97)&255) {
		goto b
	}
c:
	ah = ah + 1
	ai = ai + -1
	goto z
a:
	P = 0
	aR = m.G0
	d = aR - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	Fn5325(m, d+12, d+8, l3, l4)
	a = m.M
	aS = *I(p.Add(a, v(u(d))+8))
	if aS != l3 {
		z = P
		goto g
	}
	aT = *I(p.Add(a, v(u(d))+12))
	Q = aT
	R = l2
	T = l3
A:
	if T != 0 {
		goto B
	}
	z = 1
g:
	m.G0 = d + 16
	aJ = z
	goto k
q:
	if b&5 != 0 {
		goto a
	}
	if j < 2 {
		goto a
	}
	if c != 0 {
		goto t
	}
	goto a
r:
	if u((r+-48)&255) < 10 {
		goto C
	}
	if 25 < u((r&223+-65)&255) {
		goto D
	}
C:
	if u(l) < 4 {
		O = b
		goto h
	}
	if b&1 == 0 {
		O = b
		goto h
	}
	s = h
	K = 1409295
	L = 4
E:
	am = 0
	if L == am {
		N = am
		goto i
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aN = Fn3556(m, aM)
	a = m.M
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	aP = Fn3556(m, aO)
	a = m.M
	an = aN - aP
	if an != 0 {
		N = an
		goto i
	}
	ao = 0
	aQ = i(*B(p.Add(a, u(s))))
	if aQ == ao {
		N = ao
		goto i
	}
	ap = 1
	s = s + ap
	K = K + ap
	L = L + -1
	goto E
D:
	switch r + -45 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		goto a
	}
h:
	t = O & -6
	w = j
	x = c
	goto d
H:
	if N != 0 {
		goto I
	}
	aq = 8
J:
	O = aq
	goto h
i:
	goto H
I:
	aq = b
	goto J
F:
	if b&1 != 0 {
		goto a
	}
	t = b | 4
	w = j
	x = c
	goto d
G:
	if b&5 != 0 {
		goto a
	}
	ar = 1
	t = ar
	w = j + ar
	x = c
	goto d
B:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if n == 0 {
		z = P
		goto g
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if n == y&255 {
		goto K
	}
	if u((n+-65)&255) < 26 {
		goto L
	}
	as = n
M:
	if u((y+-65)&255) < 26 {
		goto N
	}
	at = y
O:
	if as != at&255 {
		z = P
		goto g
	}
K:
	au = 1
	Q = Q + au
	R = R + au
	T = T + -1
	goto A
L:
	as = n | 32
	goto M
N:
	at = y | 32
	goto O
b:
	return 0
v:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if o == 0 {
		C = U
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if o == A&255 {
		goto P
	}
	if u((o+-65)&255) < 26 {
		goto Q
	}
	av = o
R:
	if u((A+-65)&255) < 26 {
		goto S
	}
	aw = A
T:
	if av != aw&255 {
		C = U
		goto e
	}
P:
	ax = 1
	V = V + ax
	W = W + ax
	X = X + -1
	goto u
Q:
	av = o | 32
	goto R
S:
	aw = A | 32
	goto T
x:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if q == 0 {
		E = Y
		goto f
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if q == D&255 {
		goto U
	}
	if u((q+-65)&255) < 26 {
		goto V
	}
	aA = q
W:
	if u((D+-65)&255) < 26 {
		goto X
	}
	aB = D
Y:
	if aA != aB&255 {
		E = Y
		goto f
	}
U:
	aC = 1
	Z = Z + aC
	aa = aa + aC
	ab = ab + -1
	goto w
V:
	aA = q | 32
	goto W
X:
	aB = D | 32
	goto Y
l:
	if u(l3) < 4 {
		af = 0
		goto m
	}
	aD = 0
	F = l2
	ac = 1409295
	ad = 4
Z:
	aE = 0
	if ad == aE {
		ae = aE
		goto j
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	a2 = Fn3556(m, a1)
	a = m.M
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	a4 = Fn3556(m, a3)
	a = m.M
	aF = a2 - a4
	if aF != 0 {
		ae = aF
		goto j
	}
	aG = 0
	a5 = i(*B(p.Add(a, u(F))))
	if a5 == aG {
		ae = aG
		goto j
	}
	aH = 1
	F = F + aH
	ac = ac + aH
	ad = ad + -1
	goto Z
aa:
	if ae == 0 {
		aJ = aD
		goto k
	}
	af = aD
	goto m
j:
	goto aa
n:
	return 1
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, f, o, L, N, k, O, P, Q, R, S, T, q, g, r, U i
	var s, V, W, X, Y, Z, t, aa, w, x, h, y, ab, z, l, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, A, al, am, an, C, ao, ap, aq i
	var ar, as, D, at, au, av, n, E, c, F, G, d, e i
	var aw, H j
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if K == -1 {
		goto h
	}
	f = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if o&4 == 0 {
		c = f
		goto b
	}
	if l1 != l3 {
		c = f
		goto b
	}
	if u(l4) < 24 {
		c = f
		goto b
	}
	if o&1 == 0 {
		goto i
	}
	aw = *J(p.Add(a, v(u(l0))+24))
	H = aw + 1
	*J(p.Add(a, v(u(l0))+24)) = H
	if H != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 525803, 574, 232511)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 126, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = k
b:
	F = c
	G = 0
k:
	*I(p.Add(a, v(u(l0))+20)) = -1
	*I(p.Add(a, v(u(l0))+48)) = 3
	d = F
	e = G
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	return d
h:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if x&4 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	y = 0
	ab = *I(p.Add(a, v(u(l0))+48))
	switch ab {
	case 0:
		goto l
	case 1:
		goto f
	default:
	case 3:
		d = y
		e = y
		goto c
	}
m:
	if l3 == 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	A = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, l0, l3, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		n = l4
		goto e
	}
	d = A
	e = A
	goto c
g:
	T = *I(p.Add(a, v(u(l0))+20))
	q = 8
	g = l4 + -24
	r = l1 + q
	U = i(*B(p.Add(a, v(u(l0))+52)))
	if U&1 != 0 {
		goto p
	}
	s = l3
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, l0+181, T, l3+q, g, r, g+s+8, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*B(p.Add(a, v(u(l0))+52)))
	t = Z & 1
	if X != 0 {
		goto r
	}
	if t != 0 {
		c = f
		goto b
	}
	Fn3737(m, r, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = f
	goto b
i:
	R = Fn6086(m, l0, l1, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = f
		goto b
	}
	goto g
j:
	P = Fn6085(m, l0, l1, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = f
		goto b
	}
	goto g
a:
	return 0
p:
	s = l1
	goto q
r:
	if t != 0 {
		goto s
	}
	w = g
t:
	F = 1
	G = w
	goto k
s:
	w = l4
	goto t
d:
	E = 0
	d = E
	e = E
	goto c
f:
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, l0, l0+53, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+48)) = 2
	goto m
l:
	if x&1 == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+8))
	if z < 12 {
		goto d
	}
	l = 0
	ac = *I(p.Add(a, v(u(l0))+200))
	ad = Fn4483(m, ac, l0+53, z, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 1 {
		d = l
		e = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+48)) = 1
	af = i(*B(p.Add(a, v(u(l0))+52)))
	ag = af | 8
	*B(p.Add(a, v(u(l0))+52)) = b(ag)
	goto f
e:
	d = 1
	e = n
	goto c
n:
	ar = i(*B(p.Add(a, v(u(l0))+52)))
	if ar&1 != 0 {
		goto u
	}
	as = *I(p.Add(a, v(u(l0))+12))
	if as == -1 {
		goto d
	}
u:
	D = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, l0, l0+181)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		d = D
		e = D
		goto c
	}
	*I(p.Add(a, v(u(l0))+48)) = 3
	n = 0
	goto e
o:
	C = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, l0, l3, l4, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		n = l4
		goto e
	}
	d = C
	e = C
	goto c
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, x, l, L, e, N, d, f, g, y, n, z, q, A, O i
	var P, Q, C, D, E, F, R, G, H, T, r, o, U, k, V, s i
	var W, h, J, t, X, Y, Z, aa, ab, ac, ad, ae, af, ag, w, ah i
	var ai i
	var aj j
	_, _ = L, V
	K = m.G0
	c = K - 16
	m.G0 = c
	if l2 == l1 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = i(*S(p.Add(a, v(u(l0))+11)))
	L = base.B2i32(l < 0)
	if l < 0 {
		goto d
	}
	e = 1
e:
	N = *I(p.Add(a, v(u(l0))+4))
	if l < 0 {
		goto f
	}
	d = l
g:
	f = l2 - l1
	g = f >> 2
	y = *I(p.Add(a, u(l0)))
	if l < 0 {
		goto h
	}
	n = l0
i:
	if u(l1) < u(n) {
		goto j
	}
	z = n + d<<2
	if u(l1) < u(z+4) {
		goto k
	}
j:
	q = d + g
	if u(e-d) < u(g) {
		goto l
	}
	C = i(u(x) >> 24)
	D = y
m:
	if base.I32_extend8_s(C) < 0 {
		goto n
	}
	E = l0
o:
	F = E + d<<2
	if f == 0 {
		goto p
	}
	base.MemoryCopy(m, F, l1, f)
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(F+f)), 0, 4))) = 0
	R = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < R {
		goto q
	}
	*I(p.Add(a, v(u(l0))+4)) = q
a:
	m.G0 = c + 16
	return l0
d:
	e = x&2147483647 + -1
	goto e
f:
	d = N
	goto g
b:
	if -1 < base.I32_extend8_s(w) {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+4))
	ai = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, ah, ai<<2)
	a = m.M
	goto a
r:
	ag = i(*B(p.Add(a, v(u(c))+15)))
	w = ag
	goto b
s:
	Fn7970(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ae = q & 127
	*B(p.Add(a, v(u(l0))+11)) = b(ae)
	goto a
k:
	if 1073741816 <= u(g) {
		goto s
	}
	if 1 < u(g) {
		goto t
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(g)
	r = c + 4
u:
	if f == 0 {
		goto v
	}
	base.MemoryCopy(m, r, l1, f)
v:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 4))) = o
	U = *I(p.Add(a, v(u(c))+4))
	k = i(*S(p.Add(a, v(u(c))+15)))
	V = base.B2i32(k < o)
	if k < o {
		goto w
	}
	s = c + 4
x:
	W = *I(p.Add(a, v(u(c))+8))
	if k < o {
		goto y
	}
	h = k
z:
	if u(e-d) < u(h) {
		goto A
	}
	if h == 0 {
		w = k
		goto b
	}
	J = h << 2
	if J == 0 {
		goto B
	}
	base.MemoryCopy(m, z, s, J)
B:
	t = h + d
	X = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < X {
		goto C
	}
	*I(p.Add(a, v(u(l0))+4)) = t
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(n+t<<2)), 0, 4))) = 0
	w = k
	goto b
h:
	n = y
	goto i
l:
	A = 0
	Fn7971(m, l0, e, q-e, d, d, A, A)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*I(p.Add(a, v(u(l0))+4)) = d
		P = *I(p.Add(a, u(l0)))
		Q = i(*B(p.Add(a, v(u(l0))+11)))
		C = Q
		D = P
		goto m
	}
c:
	return 0
n:
	E = D
	goto o
t:
	G = g | 1
	H = Fn9012(m, G<<2+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G + -2147483647
	*I(p.Add(a, v(u(c))+4)) = H
	*I(p.Add(a, v(u(c))+8)) = g
	r = H
	goto u
w:
	s = U
	goto x
A:
	Fn7969(m, l0, e, d-e+h, d, d, 0, h, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto E
	}
	goto r
y:
	h = W
	goto z
C:
	Y = t & 127
	*B(p.Add(a, v(u(l0))+11)) = b(Y)
	goto D
E:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < ab {
		goto F
	}
	ac = *I(p.Add(a, v(u(c))+4))
	ad = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, ac, ad<<2)
	a = m.M
F:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
}
func Fn8663(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, q, r, ag, E, d, s, c, F, G, f, J, ah, K, t, w i
	var L, N, O, P, Q, R, T, U, x, V, g, ai, W, y, X, j i
	var aj, Y, Z, z, aa, ab, l, n, A, C, ac, e, ad, ae, af, ak i
	var al, o, am i
	D = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, u(l0)))
	if q == r {
		o = D
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if u((ag+-58)&255) < 246 {
		o = D
		goto a
	}
	E = r + 1
	d = E
	s = 0
	c = E
g:
	*I(p.Add(a, u(l0))) = c
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	G = s*10 + F
	f = G + -48
	if c == q {
		goto h
	}
	J = 1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u((ah+-48)&255) <= 9 {
		d = d + J
		s = f
		c = c + J
		goto g
	}
h:
	if u(q-d) <= u(G+-49) {
		o = 0
		goto a
	}
	K = 10
	*I(p.Add(a, u(l0))) = c + (s*K + F) + -48
	if u(f) < u(K) {
		goto c
	}
	t = c
	w = 842003
	L = 10
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if N != O {
		goto j
	}
	P = 1
	Q = L + -1
	if Q != 0 {
		t = t + P
		w = w + P
		L = Q
		goto i
	}
	R = 0
k:
	if R != 0 {
		goto c
	}
	T = 21
	U = 1436339
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if u(V+-4072) <= 4294963207 {
		goto l
	}
	l = V
	n = x
	A = T
	C = U
d:
	ac = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = l + ac
	e = n + l
	ad = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(e+ac)), 0, 4))) = C
	ae = e + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = 9696300
	af = e + 13
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))))
	al = ak&61440 | 1344
	*H(p.Add(a, u(af))) = h(al)
	o = ae
a:
	return o
e:
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, v(u(l0))+v(k[0]))) = z
	l = Z
	n = z
	A = aa
	C = ab
	goto d
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if u(X+-4072) <= 4294963207 {
		goto m
	}
	l = X
	n = y
	A = f
	C = d
	goto d
j:
	R = N - O
	goto k
l:
	g = Fn9055(m, 4096)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = W
	*I(p.Add(a, u(g))) = x
	Z = W
	z = g
	aa = T
	ab = U
	goto f
b:
	return 0
m:
	j = Fn9055(m, 4096)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = Y
	*I(p.Add(a, u(j))) = y
	Z = Y
	z = j
	aa = f
	ab = d
	goto f
}
func Fn8942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, d, W, X, Y, c, Z, aa, ab, ac, ad, ae, af, ag, r, f i
	var s, t, w, g, h, ah, ai, x, y, aj, ak, z, al, am, an, ao i
	var ap, A, aq, ar, as, at, au, av, C, k, D, E, F, l, n, aw i
	var ax, G, J, ay, az, K, L, e, N, O, P, Q, R, o, q, aA i
	var aB, S, T, U, aC, aD, aE i
	var aF j
	V = m.G0
	d = V - 16
	m.G0 = d
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if W != 0 {
		goto h
	}
	X = 1
	*B(p.Add(a, v(u(l0))+16)) = b(X)
	Fn8943(m, d+8, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if c == 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	switch ac & 3 {
	case 0:
		goto e
	default:
	case 2:
		goto j
	}
f:
	z = i(*H(p.Add(a, v(u(c))+5)))
	switch i(u(z)>>8) & 3 {
	case 0:
		goto b
	default:
		A = i(u(z) >> 10)
	case 2:
		goto k
	}
l:
	switch A & 3 {
	case 0:
		goto b
	default:
	case 2:
		goto m
	}
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, v(u(d))+8))
	if L != 0 {
		goto n
	}
	e = 1
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = e + N
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(O) <= u(P) {
		S = K
		T = N
		goto p
	}
	Q = P << 1
	R = O + 992
	if u(R) < u(Q) {
		goto q
	}
	o = R
r:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, K, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto d
	}
	aB = *I(p.Add(a, v(u(l1))+4))
	S = q
	T = aB
p:
	if e == 0 {
		goto s
	}
	if L != 0 {
		goto t
	}
	U = 1498880
u:
	base.MemoryCopy(m, S+T, U, e)
s:
	aC = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aC + e
i:
	aD = 0
	*B(p.Add(a, v(u(l0))+16)) = b(aD)
h:
	m.G0 = d + 16
	return
d:
	Fn9185(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k+1) <= u(D) {
		G = C
		J = k
		goto v
	}
	E = D << 1
	F = k + 993
	if u(F) < u(E) {
		goto w
	}
	l = F
x:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, C, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto d
	}
	ax = *I(p.Add(a, v(u(l1))+4))
	G = n
	J = ax
v:
	ay = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(G+J)), 0, 1))) = b(ay)
	az = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = az + 1
	goto g
y:
	if as == 0 {
		goto g
	}
	goto b
a:
	au = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(av)
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
c:
	return
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+1) <= u(s) {
		x = r
		y = f
		goto z
	}
	t = s << 1
	w = f + 993
	if u(w) < u(t) {
		goto A
	}
	g = w
B:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, r, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(l1))+4))
	x = h
	y = ai
z:
	aj = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 1))) = b(aj)
	ak = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ak + 1
	goto f
j:
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto f
	}
	goto e
A:
	g = t
	goto B
k:
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	ap = i(*H(p.Add(a, v(u(c))+5)))
	A = i(u(ap) >> 10)
	goto l
m:
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto y
w:
	l = E
	goto x
n:
	e = 2
	goto o
q:
	o = Q
	goto r
t:
	U = 1498876
	goto u
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aq, h, ar, w, as, x, at, y, au, z, av, A, C, D, E, aw i
	var j, F, G, H, J, ax, d, K, L, ay, N, O, P, Q, R, T i
	var o, az, U, V, e, aA, W, aB, X, k, q, r, Y, aC, aD, c i
	var aE, aF, aG, aH, Z, aa, ab, aI, l, n, f, ac, aJ, ad, ae, af i
	var ag, ah, ai, aj, ak, al, aK, aL, aM, aN, aO, am, s, aP, aQ, an i
	var ao, t, g, ap, aR, aS, aT i
	aq = m.G0
	h = aq - 16
	m.G0 = h
	ar = 1
	w = h + 12
	as = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(as+376)), 0, 4)))
	if w == 0 {
		goto h
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = at
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 1))) = b(ar)
	y = Fn9409(m, l2, l3, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if y < 0 {
		goto c
	}
	z = y
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av+z+-1)), 0, 1))) = b(A)
	C = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = C
	D = 58
	E = Fn9470(m, C+1, D)
	a = m.M
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aw == D {
		goto j
	}
	j = A
k:
	if j == 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(F)
	G = j + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = G
	H = 58
	J = Fn9470(m, G, H)
	a = m.M
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if ax == H {
		goto l
	}
	d = F
m:
	if d == 0 {
		goto b
	}
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(K)
	L = d + 1
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	N = ay + -48
	if 9 < u(N) {
		V = K
		e = L
		goto n
	}
	O = 0
	P = N
	Q = L
o:
	R = 10
	T = O*R + P
	o = Q + 1
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	U = az + -48
	if u(U) < u(R) {
		O = T
		P = U
		Q = o
		goto o
	}
	V = T
	e = o
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = V
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aA != 58 {
		goto b
	}
	W = 0
	*B(p.Add(a, u(e))) = b(W)
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	X = base.B2i32(aB != W)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = X
	k = e + 1
	q = X
	r = k
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Y == 44 {
		goto q
	}
	if Y != 0 {
		ab = q
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
	aD = *I(p.Add(a, u(l5)))
	c = Fn9060(m, 4, aD+1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = c
	if c != 0 {
		goto r
	}
	aF = m.G1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+28)), 0, 4)))
	aH = *I(p.Add(a, u(l2)))
	Fn9058(m, aH)
	a = m.M
	Z = 0
	*I(p.Add(a, u(l2))) = Z
	t = Z
	g = aG
e:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if 2 < u(ap) {
		goto s
	}
	aR = m.G1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 36, 1))) = b(ap)
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = t
	if g == 0 {
		goto t
	}
	aT = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+28)), 0, 4))) = g
t:
	m.G0 = h + 16
	return g
c:
	aL = m.G1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < aM {
		goto u
	}
	aN = *I(p.Add(a, u(l0)))
	s = aN
f:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aL+28)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn9058(m, aQ)
	a = m.M
	an = 0
	*I(p.Add(a, u(l2))) = an
	if i(u(s)>>5)&1 != 0 {
		goto v
	}
	ao = an
w:
	t = 0
	g = ao
	goto e
a:
	return 0
b:
	al = Fn9409(m, l2, l3, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= al {
		z = al
		goto i
	}
	goto c
j:
	j = E
	goto k
l:
	d = J
	goto m
r:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aI == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	l = c
	n = 0
	f = k
y:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ac == 44 {
		goto z
	}
	if ac != 0 {
		ah = l
		ai = n
		aj = f
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l+n<<2+4)), 0, 4))) = 0
	ak = l
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = ak
	t = l1
	g = 0
	goto e
d:
	q = ab
	r = r + 1
	goto p
q:
	aa = q + 1
	*I(p.Add(a, u(l5))) = aa
	ab = aa
	goto d
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	ak = c
	goto A
g:
	l = ah
	n = ai
	f = aj + 1
	goto y
z:
	aJ = 0
	*B(p.Add(a, u(f))) = b(aJ)
	ad = *I(p.Add(a, u(l4)))
	ae = 1
	af = n + ae
	ag = f + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+af<<2)), 0, 4))) = ag
	ah = ad
	ai = af
	aj = ag
	goto g
u:
	aO = Fn9369(m, l0)
	a = m.M
	am = *I(p.Add(a, u(l0)))
	if aO == 0 {
		s = am
		goto f
	}
	Fn9370(m, l0)
	a = m.M
	s = am
	goto f
v:
	ao = aP
	goto w
}
func Fn9956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ad, h, ae, j, af, ag, b, c, E, k, l, n, F, ah, G i
	var o, H, J, K, ai, L, q, r, N, aj, s, t, ak, al, am, an i
	var d, O, w, P, Q, R, S, f, x, T, U, ao, ap, y, V, g i
	var aq, ar, W, X, Y, as, z, Z, A, at, aa, au, ab, C, D, av i
	var aw, ax, ay, ac i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	j = (ae<<2 + 11) & -8
	if u(ad-h) < u(j) {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = h + j
	b = h
e:
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, v(u(l0))+196))
	if u(E) < 2 {
		goto f
	}
	k = i(u(E) >> 1)
	l = c
	n = b
	F = k
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = ah
	G = F + -1
	if G != 0 {
		l = l + 8
		n = n + 4
		F = G
		goto g
	}
	o = l0 + 116
	H = *I(p.Add(a, v(u(l0))+160))
	if H == -1 {
		goto h
	}
	L = H
	q = k
	r = o
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = b
	N = 2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+L<<(uint(N)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+q<<(uint(N)%32))), 0, 4))) = aj
	s = q + 1
	t = r
j:
	ak = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, v(u(l0))+128)) = s
	al = Fn12008(m, l1, s, b, 15)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	d = an
	O = t
	w = ak
	P = l0 + 128
k:
	*I(p.Add(a, v(u(l0))+128)) = w
	*I(p.Add(a, v(u(l0))+116)) = c
	Q = *I(p.Add(a, v(u(l0))+196))
	if u(Q) < 2 {
		goto l
	}
	R = 1
	S = c + 4
	f = i(u(Q) >> (uint(R) % 32))
	x = S
	T = R
	U = f
m:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 98, 1))))
	y = base.B2i32(ap == 243) & T
	V = U + -1
	if V != 0 {
		x = x + 8
		T = y
		U = V
		goto m
	}
	g = *I(p.Add(a, v(u(l0))+164))
	if g == -1 {
		goto n
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c+g<<2)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 98, 1))))
	if base.B2i32(ar == 243)&y != 0 {
		goto c
	}
o:
	z = d
	Z = f
	A = S
p:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = at
	aa = Z + -1
	if aa != 0 {
		z = z + 4
		Z = aa
		A = A + 8
		goto p
	}
	if g == -1 {
		D = f
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c+g<<2)), 0, 4)))
	ab = au
	C = f
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+C<<2)), 0, 4))) = ab
	D = C + 1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = d
	av = Fn12008(m, l1, D, d, 15)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+128)) = w
	*I(p.Add(a, v(u(l0))+116)) = c
	ax = Fn9957(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	ac = ax
s:
	return ac
d:
	af = Fn52150(m, e, j)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		b = af
		goto e
	}
b:
	return 0
a:
	return 1
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	s = k
	t = o
	goto j
f:
	J = l0 + 116
	K = *I(p.Add(a, v(u(l0))+160))
	if K != -1 {
		L = K
		q = 0
		r = J
		goto i
	}
	*I(p.Add(a, v(u(l0))+116)) = b
	ai = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, v(u(l0))+128)) = 0
	d = b
	O = J
	w = ai
	P = l0 + 128
	goto k
c:
	return 0
n:
	if y != 0 {
		goto c
	}
	goto o
l:
	W = *I(p.Add(a, v(u(l0))+164))
	if W == -1 {
		goto c
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+W<<2)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 98, 1))))
	if as != 243 {
		ab = Y
		C = X
		goto r
	}
	ac = X
	goto s
}
func Fn10133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, y, c, q, z, r, A, k, d, l, C, D, E, f, F, n i
	var G, K, L, e, N, O, P, s, Q i
	var t, R, w, x, o j
	g = 0
	y = m.G0
	t = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = t
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = t
	R = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = R * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto a
	}
	r = base.I32_wrap_i64(w)
b:
	*I(p.Add(a, v(u(c))+80)) = r
	A = 8
	*B(p.Add(a, v(u(c))+98)) = b(A)
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(k)
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = k
	*I(p.Add(a, u(c))) = 9731780
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = x
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, v(u(c))+168)) = c + 164
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = x
	base.MemoryFill(m, c+176, i(0), i(34))
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 2))) = h(d)
	*I(p.Add(a, v(u(c))+300)) = -1
	o = 0
	*J(p.Add(a, v(u(c))+292)) = o
	*B(p.Add(a, v(u(c))+288)) = b(d)
	*I(p.Add(a, v(u(c))+284)) = d
	l = 15060140
	*I(p.Add(a, v(u(c))+280)) = l
	*J(p.Add(a, v(u(c))+272)) = o
	*B(p.Add(a, v(u(c))+268)) = b(d)
	*I(p.Add(a, v(u(c))+264)) = d
	*I(p.Add(a, v(u(c))+260)) = l
	*J(p.Add(a, v(u(c))+252)) = o
	*J(p.Add(a, v(u(c))+244)) = 12884901889
	*I(p.Add(a, v(u(c))+240)) = l
	*I(p.Add(a, v(u(c))+236)) = d
	C = 1
	*B(p.Add(a, v(u(c))+232)) = b(C)
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	n = *I(p.Add(a, v(u(f))+4))
	if u(F-n) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = n + 8
	e = n
d:
	if e != 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 0
f:
	*I(p.Add(a, v(u(c))+176)) = l1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	Q = base.B2i32(u(s) < 19) & i(base.Ui32(i(414848))>>(uint(s)%32))
	*B(p.Add(a, v(u(c))+305)) = b(Q)
	return c
a:
	r = -1
	goto b
c:
	G = Fn52150(m, f, 8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		e = G
		goto d
	}
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l2
	O = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = e
	P = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = P + 1
	goto f
}
func Fn12274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, K, L, N, O, c, P, Q, R, S, q, T, g, r, V, s i
	var W, X, Y, Z, aa, ab, ac, ad, ae, t, w, x, af, h, y, z i
	var A, ag, C, ah, k, ai, aj, ak, al, am, an, ao, D, ap, aq, ar i
	var l, d, e, E, n, f, F i
	var as, G, at, H j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = Fn12008(m, l1, o, K, 15)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		F = 1
		goto l
	}
k:
	*I(p.Add(a, v(u(l0))+48)) = 2
	O = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	*B(p.Add(a, v(u(l0))+105)) = b(P)
	Q = *I(p.Add(a, v(u(c))+48))
	if Q != 5 {
		goto m
	}
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	q = S + 1752
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = T
	g = i(*B(p.Add(a, v(u(c))+98)))
	switch g {
	case 0:
		goto e
	case 1, 2, 3, 8, 9, 13, 16:
		goto f
	case 4, 5:
		goto o
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto g
	default:
	}
	switch g + -244 {
	case 0:
		goto f
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto g
	case 2:
		goto e
	default:
	}
	d = 6
b:
	*B(p.Add(a, v(u(l0))+98)) = b(d)
	e = d
c:
	E = 2
	switch e {
	case 0:
		goto h
	case 1, 2, 3, 8, 9, 13, 16:
		n = E
		goto i
	case 4, 5:
		goto p
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto j
	default:
	}
	switch e + -244 {
	case 0:
		n = E
		goto i
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto j
	case 2:
		goto h
	default:
	}
	n = -1
i:
	f = n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	F = 0
l:
	return F
a:
	return 0
m:
	q = c + 44
	goto n
g:
	ah = *I(p.Add(a, v(u(c))+80))
	if g == 5 {
		goto q
	}
	k = ah
r:
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 84, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		D = k
		goto s
	}
	am = *I(p.Add(a, v(u(c))+44))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 88, 4)))
	ao = base.I32_div_u_s(k, an)
	D = ao
s:
	ap = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ap)
	aq = *I(p.Add(a, v(u(l0))+44))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 88, 4)))
	l = ar * D
	*I(p.Add(a, v(u(l0))+80)) = l
	if 65535 < u(l) {
		goto t
	}
	d = 15
	goto b
o:
	ag = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ag)
	C = 5
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	e = C
	goto c
e:
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 208, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 246
	*B(p.Add(a, v(u(l0))+98)) = b(ac)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	ad = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(t)
	w = aa & 255
	x = 0
	af = i(*B(p.Add(a, v(u(l0))+107)))
	h = 1
	y = w + base.B2i32(t != x) + base.B2i32(w != x)&(af^h)
	if u(h) < u(y) {
		goto u
	}
	z = h
v:
	at = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	H = base.I64_extend_i32_u(z) * at
	if base.I32_wrap_i64(j(v(H)>>32)) != 0 {
		goto w
	}
	A = base.I32_wrap_i64(H)
x:
	*I(p.Add(a, v(u(l0))+80)) = A
	e = 246
	goto c
f:
	as = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	G = as * 21
	if base.I32_wrap_i64(j(v(G)>>32)) != 0 {
		goto y
	}
	r = base.I32_wrap_i64(G)
z:
	*I(p.Add(a, v(u(l0))+80)) = r
	V = 0
	*B(p.Add(a, v(u(l0))+104)) = b(V)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	s = 8
	*B(p.Add(a, v(u(l0))+98)) = b(s)
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(W)
	X = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = X
	e = s
	goto c
y:
	r = -1
	goto z
u:
	z = y
	goto v
w:
	A = -1
	goto x
q:
	k = 22
	goto r
t:
	if !(16777215 < u(l)) {
		d = 250
		goto b
	}
	d = 251
	goto b
j:
	f = 0
	goto d
p:
	f = 1
	goto d
h:
	f = 4
	goto d
}
func Fn12326(m *base.Module, l0 int32) float64 {
	a := m.M
	var C, c, E, g, F, l, e, G, H, K, L, N, n, O, o, P i
	var Q, R, S, T, U, V, q, W, f, X, h, Y, Z, aa, ab, r i
	var ac, ad, ae, af, ag, ah, ai, s, aj, ak, al, am, an i
	var t, w, ao, ap, aq j
	var ar, x, y, z, as, A, k d
	_, _ = ag, am
	C = m.G0
	c = C - 48
	m.G0 = c
	E = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	F = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(F)
	*I(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, v(u(c))+16)) = l0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if e != 0 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))) = b(base.B2i32(l == 2))
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 9913072
	*I(p.Add(a, v(u(c))+32)) = 6323
	f = Fn9012(m, 20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 9913328
	*I(p.Add(a, v(u(f))+8)) = 6324
	*I(p.Add(a, v(u(f))+4)) = g
	*I(p.Add(a, u(f))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 40
	*I(p.Add(a, v(u(c))+24)) = f
	h = 0
	Y = Fn22968(m, l0+220, g, c+24, h, h, h, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	ai = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if s == 0 {
		goto g
	}
	aj = *I(p.Add(a, v(u(c))+24))
	m.T0[s].(func(*base.Module, i))(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
g:
	if Y != 0 {
		goto i
	}
	A = as
j:
	k = A
b:
	am = Fn12320(m, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	m.G0 = c + 48
	return k
a:
	af = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = Fn12320(m, c+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
c:
	return d(0)
e:
	t = *J(p.Add(a, v(u(l0))+208))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 6184, 8)))
	G = base.B2i32(t != w)
	H = base.B2i32(l == 2) & G
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))) = b(H)
	if t != w {
		goto d
	}
	if e&2 != 0 {
		K = i(*B(p.Add(a, v(u(l0))+204)))
		*B(p.Add(a, v(u(l0))+106)) = b(K)
		ar = *D(p.Add(a, v(u(l0))+176))
		k = ar
		goto b
	}
	if e&1 != 0 {
		L = i(*B(p.Add(a, v(u(l0))+204)))
		*B(p.Add(a, v(u(l0))+106)) = b(L)
		N = e | 2
		*B(p.Add(a, v(u(l0))+216)) = b(N)
		ao = *J(p.Add(a, v(u(l0))+168))
		x = base.F64_convert_i64_s(ao)
		*D(p.Add(a, v(u(l0))+176)) = x
		k = x
		goto b
	}
	if e&4 == 0 {
		goto d
	}
	n = i(*B(p.Add(a, v(u(l0))+204)))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(l0))+192))
	o = l0 + 184
	P = Fn9694(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9694(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+188))
	y = Fn13009(m, O, P, R+T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*D(p.Add(a, v(u(l0))+176)) = y
	V = i(*B(p.Add(a, v(u(l0))+216)))
	q = V
	z = y
l:
	W = q | 2
	*B(p.Add(a, v(u(l0))+216)) = b(W)
	k = z
	goto b
k:
	*J(p.Add(a, v(u(l0))+176)) = 0
	q = e
	z = d(0)
	goto l
f:
	aa = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if r == 0 {
		goto m
	}
	ac = *I(p.Add(a, v(u(c))+24))
	m.T0[r].(func(*base.Module, i))(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
n:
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
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = d(0)
	goto j
}
func Fn13059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, K, c, L, r, N, l, O, s, P, t, Q, f, d, R, S i
	var T, w, U, x, V, W, X, n, o, y, Y, Z, k, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, z, aj, ak, al, A, am, an, C, ao, ap i
	var D, E, aq, ar, F, as i
	var e, G, q, at, au j
	g = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = e
	L = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	r = 15060140
	*I(p.Add(a, v(u(l0))+44)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+32)) = r
	*I(p.Add(a, v(u(l0))+28)) = g
	*J(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(l0))) = 9948048
	N = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(N)
	*H(p.Add(a, v(u(l0))+96)) = h(g)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	l = 1
	*B(p.Add(a, v(u(l0))+76)) = b(l)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(l)
	*J(p.Add(a, v(u(l0))+56)) = e
	O = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if O&4096 != 0 {
		goto f
	}
	s = 3
g:
	*I(p.Add(a, v(u(l0))+52)) = s
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = G
	P = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = Q
	*I(p.Add(a, v(u(t))+8)) = l0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = q
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	d = 0
	*I(p.Add(a, v(u(l0))+112)) = d
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = -1
	*B(p.Add(a, v(u(l0))+192)) = b(d)
	*B(p.Add(a, v(u(l0))+188)) = b(d)
	*I(p.Add(a, v(u(l0))+184)) = d
	*I(p.Add(a, v(u(l0))+180)) = 15060140
	*I(p.Add(a, v(u(l0))+176)) = d
	*J(p.Add(a, v(u(l0))+168)) = q
	*I(p.Add(a, v(u(l0))+164)) = l3
	*B(p.Add(a, v(u(l0))+160)) = b(d)
	*I(p.Add(a, u(l0))) = 10105944
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(R)
	if l4 == 0 {
		x = l2
		goto h
	}
	S = Fn13053(m, l2, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+116))
	if S != 0 {
		goto i
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = U
h:
	V = 0
	*B(p.Add(a, v(u(l0))+192)) = b(V)
	if l3 == 15060140 {
		n = f
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	if W == 15060140 {
		n = f
		goto b
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	n = i(u(X) >> 7)
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))) = b(n)
c:
	m.G0 = c + 32
	return l0
f:
	s = l
	goto g
d:
	D = 0
	*I(p.Add(a, v(u(l0))+36)) = D
	E = 1
	*B(p.Add(a, v(u(l0))+192)) = b(E)
	aq = *I(p.Add(a, v(u(c))+28))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))) = b(base.B2i32(aq == D))
	ar = i(*B(p.Add(a, v(u(c))+24)))
	if ar != E {
		goto c
	}
	F = 0
	*I(p.Add(a, v(u(c))+20)) = F
	*B(p.Add(a, v(u(c))+24)) = b(F)
	as = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, as)
	a = m.M
	goto c
e:
	ap = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ap)
	goto d
j:
	if af == 0 {
		goto d
	}
	goto e
a:
	ak = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if al != 1 {
		goto k
	}
	A = 0
	*I(p.Add(a, v(u(l0))+184)) = A
	*B(p.Add(a, v(u(l0))+188)) = b(A)
	am = *I(p.Add(a, v(u(l0))+172))
	Fn9058(m, am)
	a = m.M
	*J(p.Add(a, v(u(l0))+172)) = 0
k:
	*I(p.Add(a, u(l0))) = 9948048
	an = i(*B(p.Add(a, v(u(l0))+40)))
	if an != 1 {
		goto l
	}
	C = 0
	*I(p.Add(a, v(u(l0))+36)) = C
	*B(p.Add(a, v(u(l0))+40)) = b(C)
	ao = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ao)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
l:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	return 0
i:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	*B(p.Add(a, v(u(c))+24)) = b(o)
	*I(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4)))
	k = m.T0[Z].(func(*base.Module, i, i) i)(m, y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	if k == 0 {
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ae = *I(p.Add(a, v(u(l0))+164))
	af = Fn28755(m, l0+24, ab, ac, ad, ae, c+28)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto j
	}
m:
	ah = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ai != 1 {
		goto n
	}
	z = 0
	*I(p.Add(a, v(u(c))+20)) = z
	*B(p.Add(a, v(u(c))+24)) = b(z)
	aj = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aj)
	a = m.M
n:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
}
func Fn15712(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, O, b, l, P, t, Q, c, n, e, R, g, T, w, U, x i
	var o, V, q, W, y, X, Y, Z, aa, ab, ac, h, f, ad, ae, af i
	var ag, z, A, B, C, ah, D, d, ai, E, aj, F, r, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, G, H, ax, ay, az, aA i
	var aB, aC, J, aD, aE, aF, aG, aH, aI, K, L, N, aJ, k i
	var aK, aL j
	s = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l == s {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if P == 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l))+8))
	if t == 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+84))
	c = t
	n = Q
	e = s
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if R&n == 0 {
		A = n
		B = e
		goto g
	}
	g = 0
	T = *I(p.Add(a, v(u(c))+8))
	w = c + 8
	U = i(*S(p.Add(a, v(u(c))+19)))
	if U < g {
		goto h
	}
	x = w
i:
	o = Fn9646(m, b+20, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if q == 0 {
		h = g
		f = e
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if W == 0 {
		h = g
		f = e
		goto c
	}
	y = Fn15680(m, q, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
	if y == 0 {
		h = g
		f = e
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	h = 1
	f = ac
c:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	af = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, ae, af&2147483647)
	a = m.M
k:
	if h == 0 {
		goto d
	}
	ag = *I(p.Add(a, v(u(c))+20))
	z = *I(p.Add(a, v(u(l0))+84))
	if ag&(f^-1)&z != 0 {
		goto d
	}
	A = z
	B = f
g:
	C = *I(p.Add(a, u(c)))
	if C != 0 {
		c = C
		n = A
		e = B
		goto f
	}
b:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	D = ah + 8
l:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if d != 0 {
		goto m
	}
	k = 2
e:
	*I(p.Add(a, v(u(l0))+88)) = k
	m.G0 = b + 32
	return k
d:
	J = 0
	aD = *I(p.Add(a, v(u(l0))+4))
	aE = i(*S(p.Add(a, v(u(l0))+15)))
	aF = *I(p.Add(a, v(u(l0))+16))
	aG = i(*S(p.Add(a, v(u(l0))+27)))
	aH = *I(p.Add(a, v(u(c))+8))
	aI = i(*S(p.Add(a, v(u(c))+19)))
	if aI < J {
		goto n
	}
	K = w
o:
	*I(p.Add(a, v(u(b))+8)) = K
	if aG < 0 {
		goto p
	}
	L = l0 + 16
q:
	*I(p.Add(a, v(u(b))+4)) = L
	if aE < 0 {
		goto r
	}
	N = l0 + 4
s:
	*I(p.Add(a, u(b))) = N
	Fn52178(m, 3879, 0, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = J
	goto e
h:
	x = T
	goto i
a:
	return 0
j:
	Y = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < Z {
		goto t
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ab = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
u:
	k = 0
	goto e
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	E = d + 8
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if aj < 0 {
		goto v
	}
	F = E
w:
	r = Fn9646(m, b+20, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn15705(m, l0, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto x
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < ar {
		goto y
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	at = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, as, at&2147483647)
	a = m.M
y:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	av = *I(p.Add(a, v(u(d))+8))
	aw = i(*S(p.Add(a, v(u(d))+19)))
	if aw < 0 {
		goto z
	}
	G = E
A:
	H = Fn9646(m, b+20, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn15703(m, l0, al, au, H)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < aA {
		goto B
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aC = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
B:
	if ay == 0 {
		D = d
		goto l
	}
	goto u
x:
	an = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < ao {
		goto C
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aq = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
v:
	F = ai
	goto w
z:
	G = av
	goto A
n:
	K = aH
	goto o
p:
	L = aF
	goto q
r:
	N = aD
	goto s
}
func Fn15955(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, c, R, S, T, U, V, W, d, X, Y, n, G, Z, o, H i
	var aa, q, r, ab, s, K, g, L, t, N, w, ac, x, y, ad, z i
	var A, ae, af, ag, ah, ai, h, aj, ak, al, am, f, an, l, C, D i
	var E, ao, ap, O, aq, F, P, ar, as, at, e i
	var au j
	_, _, _, _ = ae, ah, ap, as
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if T != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if W != 0 {
		goto c
	}
	d = Fn9626(m, c+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	G = Fn64572(m, Y, 65536, n, n)
	a = m.M
	if G == n {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 3
f:
	Z = *I(p.Add(a, u(d)))
	o = 0
	H = Fn64572(m, Z, 2, o, o)
	a = m.M
	if H == o {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 10287
g:
	aa = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, aa, 1024, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 15
	*I(p.Add(a, u(r))) = 441699
h:
	ab = *I(p.Add(a, u(d)))
	s = 0
	K = Fn64572(m, ab, 128, s, s)
	a = m.M
	if K == s {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 1487
i:
	g = 43
j:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 1))))
	if L == 47 {
		goto d
	}
	if L == 92 {
		goto d
	}
	t = -1
	N = g + t
	if N != t {
		g = N
		goto j
	}
	w = t
k:
	ac = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, ac, 64, x, x)
	a = m.M
	if y == x {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 42 - w
	*I(p.Add(a, u(y))) = w + 510906
l:
	ad = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, ad, 256, z, z)
	a = m.M
	if A == z {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 13
	*I(p.Add(a, u(A))) = 101049
m:
	ae = Fn9627(m, d, 10287, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto n
	}
	as = Fn9629(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 32
	return e
c:
	h = 1
	aj = Fn15952(m, l0, c+8, h, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		e = h
		goto b
	}
	al = Fn15952(m, l0, c+28, 0, c+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+8))
	if al == 0 {
		goto o
	}
	if f == 0 {
		e = h
		goto b
	}
	Fn3229(m, f)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		e = h
		goto b
	}
a:
	return 0
d:
	w = g
	goto k
n:
	ag = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn9629(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if f == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(c))+24))
	D = Fn9478(m, C)
	a = m.M
	E = Fn9014(m, D+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = E
	ap = Fn9466(m, E, C, D)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, u(l0))) = l
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+D)), 0, 1))) = b(O)
	Fn9016(m, C)
	a = m.M
	e = O
	goto b
e:
	if f == 0 {
		goto p
	}
	Fn3229(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
p:
	F = 0
	if l == F {
		e = F
		goto b
	}
	P = *I(p.Add(a, v(u(c))+24))
	if P != 0 {
		Fn9016(m, P)
		a = m.M
	}
	Fn3229(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = F
	goto b
}
func Fn15988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, c, N, O, h, A, P, l, C, n, D, Q, o, q, R i
	var r, E, g, F, s, G, t, S, w, x, T, y, z, U, V, W i
	var X, Y, Z, aa, f, ab, ac, ad, ae, af, H, d, ag, ah, ai, aj i
	var ak, K, e i
	var al j
	_, _, _, _ = U, X, Z, ai
	L = m.G0
	b = L - 48
	m.G0 = b
	c = Fn9626(m, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	A = Fn64572(m, O, 65536, h, h)
	a = m.M
	if A == h {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 2
e:
	P = *I(p.Add(a, u(c)))
	l = 0
	C = Fn64572(m, P, 2, l, l)
	a = m.M
	if C == l {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 13360
f:
	n = 510948
g:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if D == 47 {
		goto c
	}
	if D == 92 {
		goto c
	}
	n = n + -1
	goto g
a:
	return 0
c:
	Q = *I(p.Add(a, u(c)))
	o = 0
	q = Fn64572(m, Q, 1024, o, o)
	a = m.M
	if q == o {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 22
	*I(p.Add(a, u(q))) = 441692
h:
	R = *I(p.Add(a, u(c)))
	r = 0
	E = Fn64572(m, R, 128, r, r)
	a = m.M
	if E == r {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4471
i:
	g = 43
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 1))))
	if F == 47 {
		goto d
	}
	if F == 92 {
		goto d
	}
	s = -1
	G = g + s
	if G != s {
		g = G
		goto j
	}
	t = s
k:
	S = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, S, 64, w, w)
	a = m.M
	if x == w {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 42 - t
	*I(p.Add(a, u(x))) = t + 510906
l:
	T = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, T, 256, y, y)
	a = m.M
	if z == y {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 24
	*I(p.Add(a, u(z))) = 441667
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 441722
	*I(p.Add(a, u(b))) = 441699
	U = Fn15986(m, c, 13360, 465089, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto n
	}
	Z = Fn9629(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 1
	if 256 < u(l3) {
		e = f
		goto b
	}
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 4276, 1))))
	if ad != 0 {
		goto o
	}
	ae = Fn16277(m, l2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		e = f
		goto b
	}
o:
	if l3 != 0 {
		goto p
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = H
	e = H
b:
	m.G0 = b + 48
	return e
d:
	t = g
	goto k
n:
	W = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn9629(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
p:
	d = Fn52206(m, 80, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	Fn52328(m, b+16, 21)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn52327(m, d, 79, l2, l3, b+16, f, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, d, i(79))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = Fn9478(m, d)
	a = m.M
	if !(u(K) <= u(ak)) {
		Fn9058(m, d)
		a = m.M
		e = f
		goto b
	}
	*I(p.Add(a, u(l1))) = K
	Fn9058(m, d)
	a = m.M
	e = 0
	goto b
}
func Fn16590(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var bk, b, S, T, c, V, W, X, Y, Z, A, l, aa, ab, n, ac i
	var ad, ae, af, C, ag, ah, ai, aj i
	var bl, ak, bm, bn, bo, al, am, bp, bq, br, D, an, ao, ap, bs, E j
	var aq, bt, F, d, ar, as, o, at, au, av, aw, ax, bu, G, ay, bv j
	var H, e, az, aA, q, aB, aC, aD, aE, aF, bw, I, aG, bx, K, f j
	var aH, aI, r, aJ, aK, aL, aM, aN, by, bz, aO, bA, bB, aP, bC, bD j
	var aQ, aR, aS, aT, bE, L, aU, bF, N, g, aV, aW, s, aX, aY, aZ j
	var a0, a1, bG, bH, a2, a3, bI, bJ, t, w, x, O, a4, P, h, a5 j
	var a6, y, a7, a8, a9, ba, bb, bK, bL, Q, bc, R, k, bd, be, z j
	var bf, bg, bh, bi, bj, bM, bN j
	bk = m.G0
	b = bk - 96
	m.G0 = b
	if 16 < u(l1) {
		goto b
	}
	if u(l1) < 4 {
		goto c
	}
	S = l0 + l1 + -4
	bl = j(*U(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))))
	ak = 32
	T = i(u(l1)>>1) & 12
	bm = j(*U(p.Add(a, base.MemoryEA(m, v(u(S-T)), 0, 4))))
	bn = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))))
	bo = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 4))))
	t = bl<<(uint(ak)%64) | bm
	w = bn<<(uint(ak)%64) | bo
	x = -6884282663029611473
a:
	aj = b + 16
	O = t ^ x
	a4 = 0
	P = w ^ -1800455987208640293
	h = 32
	a5 = j(v(P) >> (uint(h) % 64))
	a6 = j(v(O) >> (uint(h) % 64))
	y = 4294967295
	a7 = P & y
	a8 = O & y
	a9 = a7 * a8
	ba = j(v(a9)>>(uint(h)%64)) + a7*a6
	bb = ba&y + a5*a8
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8))) = a4*O + a4*P + a5*a6 + j(v(ba)>>(uint(h)%64)) + j(v(bb)>>(uint(h)%64))
	*J(p.Add(a, u(aj))) = bb<<(uint(h)%64) | a9&y
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	bL = *J(p.Add(a, v(u(b))+16))
	Q = bK ^ bL
	bc = 0
	R = base.I64_extend_i32_u(l1) ^ -1800455987208640293
	k = 32
	bd = j(v(R) >> (uint(k) % 64))
	be = j(v(Q) >> (uint(k) % 64))
	z = 4294967295
	bf = R & z
	bg = Q & z
	bh = bf * bg
	bi = j(v(bh)>>(uint(k)%64)) + bf*be
	bj = bi&z + bd*bg
	*J(p.Add(a, v(u(b))+8)) = bc*Q + bc*R + bd*be + j(v(bi)>>(uint(k)%64)) + j(v(bj)>>(uint(k)%64))
	*J(p.Add(a, u(b))) = bj<<(uint(k)%64) | bh&z
	bM = *J(p.Add(a, u(b)))
	bN = *J(p.Add(a, v(u(b))+8))
	m.G0 = b + 96
	return bN ^ bM
b:
	if 49 <= u(l1) {
		goto d
	}
	aa = l0
	ab = l1
	aS = -6884282663029611473
e:
	n = aa
	ac = ab
	aT = aS
f:
	ad = b + 32
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	L = bE ^ aT
	aU = 0
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	N = bF ^ -1800455987208640293
	g = 32
	aV = j(v(N) >> (uint(g) % 64))
	aW = j(v(L) >> (uint(g) % 64))
	s = 4294967295
	aX = N & s
	aY = L & s
	aZ = aX * aY
	a0 = j(v(aZ)>>(uint(g)%64)) + aX*aW
	a1 = a0&s + aV*aY
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = aU*L + aU*N + aV*aW + j(v(a0)>>(uint(g)%64)) + j(v(a1)>>(uint(g)%64))
	*J(p.Add(a, u(ad))) = a1<<(uint(g)%64) | aZ&s
	ae = 16
	af = n + ae
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	bH = *J(p.Add(a, v(u(b))+32))
	a2 = bG ^ bH
	C = ac + -16
	if u(ae) < u(C) {
		n = af
		ac = C
		aT = a2
		goto f
	}
	ag = af
	ah = C
	a3 = a2
g:
	ai = ag + ah
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(ai+-8)), 0, 8)))
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(ai+-16)), 0, 8)))
	t = bI
	w = bJ
	x = a3
	goto a
c:
	al = 0
	am = -6884282663029611473
	if l1 == 0 {
		t = al
		w = 0
		x = am
		goto a
	}
	bp = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(u(l1)>>1))), 0, 1))))
	bq = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	br = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1+-1)), 0, 1))))
	t = al
	w = bp<<8 | bq<<16 | br
	x = am
	goto a
d:
	D = -6884282663029611473
	c = l0
	V = l1
	an = D
	ao = D
	ap = D
h:
	W = b + 80
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	E = bs ^ ap
	aq = 0
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	F = bt ^ -1800455987208640293
	d = 32
	ar = j(v(F) >> (uint(d) % 64))
	as = j(v(E) >> (uint(d) % 64))
	o = 4294967295
	at = F & o
	au = E & o
	av = at * au
	aw = j(v(av)>>(uint(d)%64)) + at*as
	ax = aw&o + ar*au
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = aq*E + aq*F + ar*as + j(v(aw)>>(uint(d)%64)) + j(v(ax)>>(uint(d)%64))
	*J(p.Add(a, u(W))) = ax<<(uint(d)%64) | av&o
	X = b + 64
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	G = bu ^ an
	ay = 0
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	H = bv ^ -8161530843051276573
	e = 32
	az = j(v(H) >> (uint(e) % 64))
	aA = j(v(G) >> (uint(e) % 64))
	q = 4294967295
	aB = H & q
	aC = G & q
	aD = aB * aC
	aE = j(v(aD)>>(uint(e)%64)) + aB*aA
	aF = aE&q + az*aC
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ay*G + ay*H + az*aA + j(v(aE)>>(uint(e)%64)) + j(v(aF)>>(uint(e)%64))
	*J(p.Add(a, u(X))) = aF<<(uint(e)%64) | aD&q
	Y = b + 48
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	I = bw ^ ao
	aG = 0
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	K = bx ^ 6384245875588680899
	f = 32
	aH = j(v(K) >> (uint(f) % 64))
	aI = j(v(I) >> (uint(f) % 64))
	r = 4294967295
	aJ = K & r
	aK = I & r
	aL = aJ * aK
	aM = j(v(aL)>>(uint(f)%64)) + aJ*aI
	aN = aM&r + aH*aK
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = aG*I + aG*K + aH*aI + j(v(aM)>>(uint(f)%64)) + j(v(aN)>>(uint(f)%64))
	*J(p.Add(a, u(Y))) = aN<<(uint(f)%64) | aL&r
	Z = 48
	A = c + Z
	by = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	bz = *J(p.Add(a, v(u(b))+48))
	aO = by ^ bz
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	bB = *J(p.Add(a, v(u(b))+64))
	aP = bA ^ bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	bD = *J(p.Add(a, v(u(b))+80))
	aQ = bC ^ bD
	l = V + -48
	if u(Z) < u(l) {
		c = A
		V = l
		an = aP
		ao = aO
		ap = aQ
		goto h
	}
	aR = aP ^ aQ ^ aO
	if u(l) < 17 {
		ag = A
		ah = l
		a3 = aR
		goto g
	}
	aa = A
	ab = l
	aS = aR
	goto e
}
func Fn17704(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, ba, b, bb, bc, bd, be, bf, bg, bh, aa, bi, t, bj, ab, L i
	var bk, bl, N, ac, ad, ae, bm, bn, af, bo, w, bp, ag, O, bq, br i
	var P, bs, bt, bu, c, ah, ai, bv, f, aj, bw, e, bx, x, ak, al i
	var am, an, by, y, ao, bz, bA, ap, bB, aq, bC, bD, z, bE, bF, Q i
	var bG, n, ar, bH, bI, R, as, bJ, T, at, bK, g, o, bL, A, au i
	var av, aw, ax, bM, C, ay, bN, bO, az, bP, aA, bQ, bR, D, bS, bT i
	var U, bU, q, bV, V, aB, bW, aC, bX, W, aD, bY, l, bZ, E, aE i
	var aF, aG, aH, b0, F, aI, b1, b2, aJ, b3, aK, b4, b5, G, b6, b7 i
	var X, b8, r, aL, s, aM, aN, aO i
	var aP, aQ, b9, aR, ca, aS, aT, cb, cc, cd, aU, ce, aV, aW, aX, Y j
	var aY, cf, aZ, cg, a0, a1, ch, ci, cj, ck, cl, cm, a2, a3, Z, a4 j
	var a5, a6, cn, a7, co, a8, a9, cp, cq, cr j
	var cs, ct, cu, cv, cw, cx d
	K = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	bb = base.AtomicLoad32_8u(m, K, i(17825632))
	if bb&1 != 0 {
		goto i
	}
	bc = Fn8947(m, 17825632)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	if bc == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 17825624, 8))) = 4
	Fn8949(m, 17825632)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto e
	}
i:
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if bf != 3 {
		s = K
		goto d
	}
	bg = Fn17939(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+16))
	bi = *I(p.Add(a, u(l0)))
	if bi == 0 {
		N = aa
		goto j
	}
	t = aa
o:
	bj = Fn17640(m, bg, t)
	a = m.M
	if bj != 0 {
		N = t
		goto j
	}
	ab = 48
	L = t + ab
	bk = *I(p.Add(a, v(u(l0))+16))
	bl = *I(p.Add(a, u(l0)))
	if L != bk+bl*ab {
		t = L
		goto o
	}
	N = L
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = N
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	ad = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, u(l0)))
	if ac != ad+ae*48 {
		c = ac
		ah = ad
		ai = ae
		goto p
	}
	bm = Fn17940(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	af = *I(p.Add(a, v(u(l0))+16))
	bo = *I(p.Add(a, u(l0)))
	if bo == 0 {
		P = af
		goto k
	}
	w = af
q:
	bp = Fn17640(m, bm, w)
	a = m.M
	if bp != 0 {
		P = w
		goto k
	}
	ag = 48
	O = w + ag
	bq = *I(p.Add(a, v(u(l0))+16))
	br = *I(p.Add(a, u(l0)))
	if O != bq+br*ag {
		w = O
		goto q
	}
	P = O
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = P
	bs = *I(p.Add(a, v(u(b))+72))
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, v(u(l0))+16))
	c = bs
	ah = bu
	ai = bt
p:
	if c == ah+ai*48 {
		s = K
		goto d
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if bv&4 == 0 {
		s = -1
		goto d
	}
	f = b + 72
	aj = b + 88
	aP = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = aP
	*I(p.Add(a, u(aj))) = 10040581
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aP
	*J(p.Add(a, v(u(b))+72)) = 3
	bw = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 94, 2))) = h(bw)
	e = c + 24
	bx = m.G0
	x = bx - 16
	m.G0 = x
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	al = 7
	am = ak & al
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if am != an&al {
		goto f
	}
	switch am + -3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		n = 1
	}
a:
	m.G0 = x + 16
	if n != 0 {
		s = 2
		goto d
	}
	ar = b + 64
	aU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = aU
	*I(p.Add(a, u(ar))) = 10040585
	*J(p.Add(a, v(u(b))+56)) = aU
	*J(p.Add(a, v(u(b))+48)) = 4
	bH = 1029
	*H(p.Add(a, v(u(b))+70)) = h(bH)
	ce = j(*S(p.Add(a, v(u(c))+45)))
	aV = 21 - ce
	aW = *J(p.Add(a, v(u(c))+24))
	bI = i(*H(p.Add(a, v(u(c))+46)))
	R = bI & 4096
	if R != 0 {
		goto v
	}
	aX = aW
w:
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 17825624, 8)))
	if v(aX) <= v(Y) {
		V = R
		a2 = aV
		a3 = aW
		Z = Y
		goto x
	}
	as = b + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 0
	bJ = *I(p.Add(a, v(u(c))+40))
	if R != 0 {
		goto y
	}
	T = bJ
z:
	if T != 0 {
		goto A
	}
	at = 10036784
B:
	*I(p.Add(a, u(as))) = at
	*J(p.Add(a, v(u(b))+32)) = 0
	*J(p.Add(a, v(u(b))+24)) = Y & 4294967295
	bK = 1029
	*H(p.Add(a, v(u(b))+46)) = h(bK)
	g = b + 48
	o = b + 24
	bL = m.G0
	A = bL - 16
	m.G0 = A
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))))
	av = 7
	aw = au & av
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 22, 2))))
	if aw != ax&av {
		goto g
	}
	switch aw + -3 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		q = 1
	}
b:
	m.G0 = A + 16
	if q != 0 {
		s = 3
		goto d
	}
	ck = j(*S(p.Add(a, v(u(c))+45)))
	bV = i(*H(p.Add(a, v(u(c))+46)))
	cl = *J(p.Add(a, k[2]))
	cm = *J(p.Add(a, v(u(c))+24))
	V = bV & 4096
	a2 = 21 - ck
	a3 = cm
	Z = cl
x:
	aB = b + 40
	a4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = a4
	*I(p.Add(a, u(aB))) = 10040590
	*J(p.Add(a, v(u(b))+32)) = a4
	*J(p.Add(a, v(u(b))+24)) = 4
	bW = 1029
	*H(p.Add(a, v(u(b))+46)) = h(bW)
	if V != 0 {
		goto G
	}
	a5 = a3
H:
	if v(a5) <= v(Z) {
		s = -1
		goto d
	}
	aC = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 0
	bX = *I(p.Add(a, v(u(c))+40))
	if V != 0 {
		goto I
	}
	W = bX
J:
	if W != 0 {
		goto K
	}
	aD = 10036784
L:
	*I(p.Add(a, u(aC))) = aD
	*J(p.Add(a, v(u(b))+8)) = 0
	*J(p.Add(a, u(b))) = Z & 4294967295
	bY = 1029
	*H(p.Add(a, v(u(b))+22)) = h(bY)
	l = b + 24
	bZ = m.G0
	E = bZ - 16
	m.G0 = E
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 2))))
	aF = 7
	aG = aE & aF
	aH = i(*H(p.Add(a, v(u(b))+22)))
	if aG != aH&aF {
		goto h
	}
	switch aG + -3 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
		r = 1
	}
c:
	m.G0 = E + 16
	if r != 0 {
		goto Q
	}
	aL = -1
R:
	s = aL
d:
	m.G0 = b + 96
	return s
e:
	return 0
f:
	n = 0
	goto a
l:
	n = 1
	goto a
u:
	if (an|ak)&512 == 0 {
		goto S
	}
	cs = Fn17696(m, f)
	a = m.M
	ct = Fn17696(m, e)
	a = m.M
	n = base.F64_eq(cs, ct)
	goto a
t:
	bG = Fn17640(m, f, e)
	a = m.M
	n = bG
	goto a
s:
	aR = *J(p.Add(a, u(f)))
	ca = *J(p.Add(a, u(e)))
	if aR != ca {
		n = 0
		goto a
	}
	if aR == 0 {
		n = 1
		goto a
	}
	z = 0
	aS = 0
T:
	bE = *I(p.Add(a, v(u(f))+16))
	bF = *I(p.Add(a, v(u(e))+16))
	Q = Fn17714(m, bE+z, bF+z)
	a = m.M
	if Q == 0 {
		n = Q
		goto a
	}
	aT = aS + 1
	cb = *J(p.Add(a, u(f)))
	if v(cb) <= v(aT) {
		n = Q
		goto a
	}
	z = z + 24
	aS = aT
	goto T
r:
	aQ = *J(p.Add(a, u(f)))
	b9 = *J(p.Add(a, u(e)))
	if aQ != b9 {
		goto f
	}
	if base.I32_wrap_i64(aQ) == 0 {
		goto l
	}
	by = *I(p.Add(a, v(u(f))+16))
	y = by
U:
	Fn17639(m, x+12, e, y)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	bz = *I(p.Add(a, v(u(e))+16))
	bA = *I(p.Add(a, u(e)))
	if ao == bz+bA*48 {
		goto f
	}
	ap = 24
	bB = Fn17714(m, y+ap, ao+ap)
	a = m.M
	if bB == 0 {
		goto f
	}
	aM = 48
	aq = y + aM
	bC = *I(p.Add(a, v(u(f))+16))
	bD = *I(p.Add(a, u(f)))
	if aq == bC+bD*aM {
		goto l
	}
	y = aq
	goto U
S:
	cc = *J(p.Add(a, u(f)))
	cd = *J(p.Add(a, u(e)))
	n = base.B2i32(cc == cd)
	goto a
v:
	aX = aV
	goto w
y:
	T = e
	goto z
A:
	at = T
	goto B
g:
	q = 0
	goto b
m:
	q = 1
	goto b
F:
	if (ax|au)&512 == 0 {
		goto V
	}
	cu = Fn17696(m, g)
	a = m.M
	cv = Fn17696(m, o)
	a = m.M
	q = base.F64_eq(cu, cv)
	goto b
E:
	bU = Fn17640(m, g, o)
	a = m.M
	q = bU
	goto b
D:
	aZ = *J(p.Add(a, u(g)))
	cg = *J(p.Add(a, u(o)))
	if aZ != cg {
		q = 0
		goto b
	}
	if aZ == 0 {
		q = 1
		goto b
	}
	D = 0
	a0 = 0
W:
	bS = *I(p.Add(a, v(u(g))+16))
	bT = *I(p.Add(a, v(u(o))+16))
	U = Fn17714(m, bS+D, bT+D)
	a = m.M
	if U == 0 {
		q = U
		goto b
	}
	a1 = a0 + 1
	ch = *J(p.Add(a, u(g)))
	if v(ch) <= v(a1) {
		q = U
		goto b
	}
	D = D + 24
	a0 = a1
	goto W
C:
	aY = *J(p.Add(a, u(g)))
	cf = *J(p.Add(a, u(o)))
	if aY != cf {
		goto g
	}
	if base.I32_wrap_i64(aY) == 0 {
		goto m
	}
	bM = *I(p.Add(a, v(u(g))+16))
	C = bM
X:
	Fn17639(m, A+12, o, C)
	a = m.M
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	bN = *I(p.Add(a, v(u(o))+16))
	bO = *I(p.Add(a, u(o)))
	if ay == bN+bO*48 {
		goto g
	}
	az = 24
	bP = Fn17714(m, C+az, ay+az)
	a = m.M
	if bP == 0 {
		goto g
	}
	aN = 48
	aA = C + aN
	bQ = *I(p.Add(a, v(u(g))+16))
	bR = *I(p.Add(a, u(g)))
	if aA == bQ+bR*aN {
		goto m
	}
	C = aA
	goto X
V:
	ci = *J(p.Add(a, u(g)))
	cj = *J(p.Add(a, u(o)))
	q = base.B2i32(ci == cj)
	goto b
G:
	a5 = a2
	goto H
I:
	W = e
	goto J
K:
	aD = W
	goto L
h:
	r = 0
	goto c
n:
	r = 1
	goto c
P:
	if (aH|aE)&512 == 0 {
		goto Y
	}
	cw = Fn17696(m, l)
	a = m.M
	cx = Fn17696(m, b)
	a = m.M
	r = base.F64_eq(cw, cx)
	goto c
O:
	b8 = Fn17640(m, l, b)
	a = m.M
	r = b8
	goto c
N:
	a7 = *J(p.Add(a, u(l)))
	co = *J(p.Add(a, u(b)))
	if a7 != co {
		r = 0
		goto c
	}
	if a7 == 0 {
		r = 1
		goto c
	}
	G = 0
	a8 = 0
Z:
	b6 = *I(p.Add(a, v(u(l))+16))
	b7 = *I(p.Add(a, v(u(b))+16))
	X = Fn17714(m, b6+G, b7+G)
	a = m.M
	if X == 0 {
		r = X
		goto c
	}
	a9 = a8 + 1
	cp = *J(p.Add(a, u(l)))
	if v(cp) <= v(a9) {
		r = X
		goto c
	}
	G = G + 24
	a8 = a9
	goto Z
M:
	a6 = *J(p.Add(a, u(l)))
	cn = *J(p.Add(a, u(b)))
	if a6 != cn {
		goto h
	}
	if base.I32_wrap_i64(a6) == 0 {
		goto n
	}
	b0 = *I(p.Add(a, v(u(l))+16))
	F = b0
aa:
	Fn17639(m, E+12, b, F)
	a = m.M
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	b1 = *I(p.Add(a, v(u(b))+16))
	b2 = *I(p.Add(a, u(b)))
	if aI == b1+b2*48 {
		goto h
	}
	aJ = 24
	b3 = Fn17714(m, F+aJ, aI+aJ)
	a = m.M
	if b3 == 0 {
		goto h
	}
	aO = 48
	aK = F + aO
	b4 = *I(p.Add(a, v(u(l))+16))
	b5 = *I(p.Add(a, u(l)))
	if aK == b4+b5*aO {
		goto n
	}
	F = aK
	goto aa
Y:
	cq = *J(p.Add(a, u(l)))
	cr = *J(p.Add(a, u(b)))
	r = base.B2i32(cq == cr)
	goto c
Q:
	aL = 4
	goto R
}
func Fn18128(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var N, O, P, Q, b, R, S, T, o, c, q, r, s, U, V, W i
	var X, d, e, Y, Z, aa, t, w, ab, ac, ad, ae, af, f, g, ag i
	var ah, ai, x, aj, ak, h, y, z, al, am, an, ao, k, l, ap, aq i
	var ar, A, as, at, C, D, E, au, av, aw, n, ax, ay, az, F, aA i
	var aB i
	var G, K, L, aC, aD j
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if N&96 != 0 {
		goto h
	}
	O = Fn17719(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn18086(m, l0, l1, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 20
	b = Fn17657(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if T&4096 != 0 {
		goto i
	}
	o = S
j:
	*I(p.Add(a, v(u(l1))+20)) = o
b:
	return 0
h:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 350, 2))))
	if c == 0 {
		goto d
	}
	q = l0 + 328
	if c&128 == 0 {
		goto k
	}
	G = *J(p.Add(a, v(u(l0))+328))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 1))))
	if r != 1 {
		goto l
	}
	if l2 <= G {
		goto f
	}
d:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 374, 2))))
	if h == 0 {
		goto c
	}
	if h&128 == 0 {
		goto m
	}
	K = *J(p.Add(a, v(u(l0))+352))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 401, 1))))
	if y != 1 {
		goto n
	}
	if K <= l2 {
		goto g
	}
c:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 398, 2))))
	if C == 0 {
		goto e
	}
	if C&256 == 0 {
		goto o
	}
	L = l2 >> 63
	D = l0 + 376
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	aD = base.I64_rem_u_s(l2^L-L, aC)
	if aD == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	m.T0[av].(func(*base.Module, i, j, i))(m, E, l2, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	n = Fn17695(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 2))))
	if az&4096 != 0 {
		goto p
	}
	F = ay
q:
	*I(p.Add(a, v(u(l1))+20)) = F
	goto b
a:
	return 0
i:
	o = b
	goto j
k:
	if c&256 == 0 {
		goto r
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 1))))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	m.T0[ad].(func(*base.Module, i, j, i, i))(m, w, l2, q, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = i(*B(p.Add(a, v(u(l0))+400)))
	if af != 0 {
		goto s
	}
	f = 4
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = f
	g = Fn18062(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))))
	if ai&4096 != 0 {
		goto u
	}
	x = ah
v:
	*I(p.Add(a, v(u(l1))+20)) = x
	goto b
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 32, 4)))
	m.T0[V].(func(*base.Module, i, j, i, i))(m, s, l2, q, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(l0))+400)))
	if X != 0 {
		goto w
	}
	d = 4
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = d
	e = Fn18062(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if aa&4096 != 0 {
		goto y
	}
	t = Z
z:
	*I(p.Add(a, v(u(l1))+20)) = t
	goto b
l:
	if G <= l2 {
		goto d
	}
	goto f
w:
	d = 5
	goto x
y:
	t = e
	goto z
r:
	aj = Fn18132(m, l0, l1, base.F64_convert_i64_s(l2))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	goto d
s:
	f = 5
	goto t
u:
	x = g
	goto v
m:
	if h&256 != 0 {
		goto c
	}
	as = Fn18133(m, l0, l1, base.F64_convert_i64_s(l2))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto c
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	m.T0[am].(func(*base.Module, i, j, i, i))(m, z, l2, l0+352, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = i(*B(p.Add(a, v(u(l0))+401)))
	if ao != 0 {
		goto A
	}
	k = 2
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = k
	l = Fn18062(m, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 2))))
	if ar&4096 != 0 {
		goto C
	}
	A = aq
D:
	*I(p.Add(a, v(u(l1))+20)) = A
	goto b
n:
	if l2 <= K {
		goto c
	}
	goto g
A:
	k = 3
	goto B
C:
	A = l
	goto D
e:
	return 1
o:
	aA = Fn18134(m, l0, l1, base.F64_convert_i64_s(l2))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto e
p:
	F = n
	goto q
}
func Fn18235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, t, Q, R, S, w, T, U, x, y, V, W, c, X, z, Y i
	var Z, A, aa, ab, ac, e, ad, C, ae, D, af, ag, ah, d, ai, E i
	var F, aj, k, ak, al, am, an, ao, G, ap, aq, l, ar, as, at, g i
	var au, av, n, H, aw, ax, J, ay, o, h, az, q, aA, r i
	var f, K, s, L, N, O j
	_ = au
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 132, 4)))
	f = m.T0[R].(func(*base.Module, i) j)(m, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 106, 1))))
	if U != 1 {
		goto h
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x == 0 {
		goto b
	}
c:
	return 0
a:
	return 0
d:
	return r
f:
	L = s + -1
	if L == 0 {
		goto i
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = az + e
	N = L
j:
	if e == 0 {
		goto k
	}
	aA = *I(p.Add(a, u(h)))
	base.MemoryCopy(m, q, aA, e)
k:
	O = N + -1
	if O != 0 {
		q = q + e
		N = O
		goto j
	}
i:
	r = h
	goto d
l:
	*I(p.Add(a, v(u(l0))+164)) = d
	h = k
	goto f
b:
	aw = *I(p.Add(a, v(u(l0))+44))
	ax = i(*B(p.Add(a, v(u(l0))+40)))
	if ax != 1 {
		goto m
	}
	J = 0
	*I(p.Add(a, v(u(l0))+36)) = J
	*B(p.Add(a, v(u(l0))+40)) = b(J)
	ay = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ay)
	a = m.M
m:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aw
	return l0 + 24
h:
	y = *I(p.Add(a, u(w)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 144, 4)))
	c = m.T0[W].(func(*base.Module, i, i) i)(m, y, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 106, 1))))
	if Z != 1 {
		goto n
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A != 0 {
		goto c
	}
	goto b
n:
	aa = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if 0 < f {
		goto o
	}
	if f == 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 107, 1))))
	if ac == 0 {
		goto b
	}
o:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == 0 {
		r = c
		goto d
	}
	if f == 1 {
		r = c
		goto d
	}
	K = 2147483647
	if v(f) < v(K) {
		goto p
	}
	s = K
q:
	ad = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1504, 4)))
	D = base.I32_wrap_i64(s)
	af = base.I32_div_u_s(ae, D)
	if u(af) < u(e) {
		goto r
	}
	d = D * e
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if ai != 1 {
		goto e
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, u(l1)))
	if u(E) < u(F) {
		goto e
	}
	aj = *I(p.Add(a, v(u(l1))+4))
	if u(F+aj) <= u(E) {
		goto e
	}
	k = l0 + 160
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(d) < u(ak) {
		goto s
	}
	al = Fn28750(m, k, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto t
	}
s:
	an = Fn28758(m, k, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto l
	}
t:
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		goto c
	}
	goto b
p:
	s = f
	goto q
r:
	ag = Fn18164(m, l0, C, 100291)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return ag
e:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(ap) < u(d) {
		goto u
	}
	n = c
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = d
	h = n
	goto f
w:
	H = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H != 0 {
		goto c
	}
	goto b
u:
	aq = *I(p.Add(a, v(u(l1))+12))
	if u(d) <= u(aq) {
		g = l1
		goto g
	}
	l = l0 + 160
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(d) < u(ar) {
		g = l
		goto g
	}
	as = Fn28750(m, l, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto w
	}
	g = l
g:
	au = Fn28758(m, g, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = g
	goto v
}
func Fn18587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, c, E, F, y, n, d, ah, e, ai, aj, f, G, K, ak, s i
	var o, L, N, O, al, am, an, ao, P, z, ap, Q, R, aq, ar, S i
	var T, A, as, at, au, av, V, aw, ax, t, ay, W, az, l, q, X i
	var Y, Z, aa, C, ab, aA, aB, ac, aC, aD, ad, ae, aE, aF, af, D i
	var aG, w, aH, g, r, aI, x i
	var aJ, aK j
	ag = m.G0
	c = ag - 32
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
	d = Fn16235(m, 424, l4, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	e = d + 20
	ai = 3
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(ai)
	f = 0
h:
	G = e + f
	if f == 192 {
		goto i
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+f)), 0, 1))))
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
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[3]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		s = s + O
		o = o + O
		goto k
	}
m:
	am = o + -5
	*H(p.Add(a, u(e))) = h(am)
	an = i(*H(p.Add(a, v(u(e))+2)))
	ao = o - an + -8
	*H(p.Add(a, v(u(e))+4)) = h(ao)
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
	ap = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+24)) = ap + 2
	Q = y + 4
	if Q != F {
		y = Q
		goto g
	}
f:
	R = 1
	aJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aq = Fn15020(m, l0+776, c+24, aJ)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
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
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = Fn25108(m, l0, at, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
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
	aw = Fn18585(m, l0, l1, l2, l4, c+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+12))
	if aw == 0 {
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
	aI = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, g, aI-g)
	a = m.M
	x = r
b:
	m.G0 = c + 32
	return x
a:
	return 0
i:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+7)), 0, 1))) = b(ak)
	goto j
l:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(al)
	goto m
d:
	aG = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = w
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn9018(m, w, aH-w)
	a = m.M
r:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
q:
	ay = *I(p.Add(a, v(u(c))+16))
	if t == ay {
		g = t
		r = 0
		goto c
	}
	W = *I(p.Add(a, v(u(l3))+4))
	az = *I(p.Add(a, u(l3)))
	l = t
	q = az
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
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	aB = Fn9471(m, aa, aA)
	a = m.M
	if aB != 0 {
		goto u
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	aD = Fn9471(m, ac, aC)
	a = m.M
	if aD == 0 {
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
	ae = 0
	aE = Fn46399(m, l0, aa, ac, ae, ae)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(c))+12))
	if aE != 0 {
		g = af
		r = X
		goto c
	}
	D = af
	goto e
}
func Fn20052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, e, af, C, ag, D, ah, ai, E, F, G, H, aj, ak, f, al i
	var am, an, K, L, ao, ap, d, s, N, aq, O, ar, as, n, P, t i
	var Q, R, at, S, au, w, T, av, aw, c, V, ax, W, ay, az, l i
	var x, o, y, z, aA, A, aB, X, aC, aD, Y, aE, aF, h, aG, aH i
	var aI, Z, g i
	var q, aJ, aa, r, aK, ab, ac, aL, ad j
	ae = m.G0
	e = ae - 48
	m.G0 = e
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if af != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+v(k[4])))
	if C == 512 {
		goto b
	}
	if C == 1024 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = ag
	D = 0
	Fn52178(m, 3566, D, e+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	g = D
a:
	m.G0 = e + 48
	return g
b:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E == F {
		goto d
	}
	G = E - F
	if u(G) < 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ai
	H = 0
	Fn52178(m, 1582, H, e)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		g = H
		goto a
	}
c:
	return 0
e:
	ak = *I(p.Add(a, v(u(l1))+12))
	f = Fn9693(m, 160, ak, 9685386)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	switch G + -1 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	if f == 0 {
		g = f
		goto a
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = q
	am = *I(p.Add(a, v(u(l3))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	K = 2
	L = *I(p.Add(a, v(u(l3))+24))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+an<<(uint(K)%32)+i(u(L)>>6)&67108860)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+L&255<<(uint(K)%32))), 0, 4)))
	d = Fn12992(m, f, e+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = q
	s = 1
	*I(p.Add(a, v(u(d))+136)) = s
	*B(p.Add(a, v(u(d))+132)) = b(s)
	*I(p.Add(a, v(u(d))+128)) = s
	N = 0
	*I(p.Add(a, v(u(d))+112)) = N
	*I(p.Add(a, v(u(d))+120)) = ap
	aq = 8
	*B(p.Add(a, v(u(d))+98)) = b(aq)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(N)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = q
	aJ = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aa = aJ * 21
	if base.I32_wrap_i64(j(v(aa)>>32)) != 0 {
		goto h
	}
	O = base.I32_wrap_i64(aa)
i:
	*I(p.Add(a, v(u(d))+80)) = O
	*I(p.Add(a, u(d))) = 9884656
	g = f
	goto a
g:
	if f == 0 {
		g = f
		goto a
	}
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = ac
	ay = *I(p.Add(a, v(u(l3))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	x = ay + az<<(uint(l)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	y = 6
	z = 67108860
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(o)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+o&A<<(uint(l)%32))), 0, 4)))
	X = o + 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(X)>>(uint(y)%32))&z)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+X&A<<(uint(l)%32))), 0, 4)))
	Y = o + l
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(Y)>>(uint(y)%32))&z)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+Y&A<<(uint(l)%32))), 0, 4)))
	h = Fn19406(m, f, e+32, aB, aD, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 1))) = b(aH)
	*J(p.Add(a, v(u(h))+48)) = 4294967301
	*I(p.Add(a, v(u(h))+44)) = 15078284
	aI = 8
	*B(p.Add(a, v(u(h))+98)) = b(aI)
	*I(p.Add(a, u(h))) = 9884656
	aL = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ad = aL * 21
	if base.I32_wrap_i64(j(v(ad)>>32)) != 0 {
		goto j
	}
	Z = base.I32_wrap_i64(ad)
k:
	*I(p.Add(a, v(u(h))+80)) = Z
	g = f
	goto a
f:
	if f == 0 {
		g = f
		goto a
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = r
	ar = *I(p.Add(a, v(u(l3))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	n = 2
	P = ar + as<<(uint(n)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	Q = 6
	R = 67108860
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(t)>>(uint(Q)%32))&R)), 0, 4)))
	S = 255
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+t&S<<(uint(n)%32))), 0, 4)))
	w = 1
	T = t + w
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(T)>>(uint(Q)%32))&R)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+T&S<<(uint(n)%32))), 0, 4)))
	c = Fn12992(m, f, e+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	*I(p.Add(a, v(u(c))+128)) = n
	V = 0
	*I(p.Add(a, v(u(c))+112)) = V
	*I(p.Add(a, v(u(c))+124)) = aw
	*I(p.Add(a, v(u(c))+120)) = au
	ax = 8
	*B(p.Add(a, v(u(c))+98)) = b(ax)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(V)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
	aK = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ab = aK * 21
	if base.I32_wrap_i64(j(v(ab)>>32)) != 0 {
		goto l
	}
	W = base.I32_wrap_i64(ab)
m:
	*I(p.Add(a, v(u(c))+80)) = W
	*I(p.Add(a, u(c))) = 9884656
	g = f
	goto a
h:
	O = -1
	goto i
l:
	W = -1
	goto m
j:
	Z = -1
	goto k
}
func Fn20374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, Q, t, R, S, T, V, f, W, w, X, Y, x, Z i
	var aa, ab, ac, y, ad, ae, g, h, e, z, l, af, A, ag, C, D i
	var ah, ai, aj, ak, al, am, an, ao, ap, E, aq, F, ar, as, d, n i
	var G, o, at, q, H, J, au, av, K, r, aw, ax, ay, L, az, s i
	var N, aA j
	_ = aw
	O = m.G0
	c = O - 288
	m.G0 = c
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	N = m.T0[S].(func(*base.Module, i) j)(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if W != 0 {
		s = 0
		goto c
	}
	if v(N) < 4294967296 {
		goto e
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(w)
	*I(p.Add(a, v(u(c))+24)) = 256
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = X
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+12)) = c + 32
	Y = m.G1
	x = Y + 384
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 220, 4)))
	m.T0[ab].(func(*base.Module, i, i, i, i))(m, f, Z, c+12, 1024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = *I(p.Add(a, u(x)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1756, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 52, 4)))
	g = 1411
	h = 0
	e = -40
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if g < l {
		goto d
	}
	if z+l <= g {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	A = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+(g-l)<<(uint(A)%32)+h<<(uint(A)%32))), 0, 4)))
	D = ag
g:
	ah = Fn11009(m, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 664, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = al
	*I(p.Add(a, v(u(c))+4)) = ah
	*I(p.Add(a, u(c))) = 233789
	Fn25222(m, y, 1, 1411, D, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ay = i(*B(p.Add(a, v(u(c))+28)))
	if ay != 1 {
		goto h
	}
	L = 0
	*I(p.Add(a, v(u(c))+24)) = L
	*B(p.Add(a, v(u(c))+28)) = b(L)
	az = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, az)
	a = m.M
h:
	s = 0
c:
	m.G0 = c + 288
	return s
b:
	return 0
e:
	F = 0
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = F
	ar = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = ar
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = u(N)
	as = 46
	*B(p.Add(a, v(u(c))+15)) = b(as)
	d = c + 32 | 3
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	G = base.I32_div_u_s(n, i(100))
	o = 48
	at = G | o
	*B(p.Add(a, v(u(c))+12)) = b(at)
	q = n + G*-100
	H = 10
	J = base.I32_div_u_s(q, H)
	au = J + o
	*B(p.Add(a, v(u(c))+13)) = b(au)
	av = J*246 + q + o
	*B(p.Add(a, v(u(c))+14)) = b(av)
	if u(q) < u(H) {
		goto j
	}
	K = 3
k:
	if u(n) < 100 {
		goto l
	}
	r = 4
m:
	aw = Fn28767(m, l1, c+16-r, r-base.B2i32(u(d) <= u(c+32)), 15078284)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if u(c+32) < u(d) {
		d = d + -1
		goto i
	}
	s = l1
	goto c
a:
	ao = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ap != 1 {
		goto n
	}
	E = 0
	*I(p.Add(a, v(u(c))+24)) = E
	*B(p.Add(a, v(u(c))+28)) = b(E)
	aq = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aq)
	a = m.M
n:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
o:
	D = 433701
	goto g
d:
	C = e + 4
	if C != 0 {
		h = z + h
		e = C
		goto f
	}
	goto o
j:
	K = 2
	goto k
l:
	r = K
	goto m
}
func Fn20875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, g, k, z, o, A, C, D, c, d, l, s, q, t, E, F i
	var G, e, n, r, K, L, N, O, w i
	var f, x j
	_ = E
	y = m.G0
	g = y - 16
	m.G0 = g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *I(p.Add(a, v(u(k))+4))
	if u(z-o) < 336 {
		goto b
	}
	*I(p.Add(a, v(u(k))+4)) = o + 336
	c = o
c:
	if c == 0 {
		goto d
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	*B(p.Add(a, v(u(c))+40)) = b(d)
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+12)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*B(p.Add(a, v(u(c))+100)) = b(d)
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*I(p.Add(a, v(u(c))+48)) = 14814388
	f = 0
	*J(p.Add(a, v(u(c))+80)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = f
	l = 1
	*B(p.Add(a, v(u(c))+216)) = b(l)
	*B(p.Add(a, v(u(c))+196)) = b(l)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+184)) = d
	*B(p.Add(a, v(u(c))+176)) = b(l)
	*B(p.Add(a, v(u(c))+156)) = b(l)
	*I(p.Add(a, v(u(c))+152)) = d
	*I(p.Add(a, v(u(c))+144)) = d
	*J(p.Add(a, v(u(c))+136)) = 844437815033856
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+52)) = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(c+85)), 0, 8))) = f
	x = *J(p.Add(a, base.MemoryEA(m, 0, 10214672, 8)))
	*J(p.Add(a, v(u(c))+120)) = x
	*J(p.Add(a, v(u(c))+112)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4))) = d
	s = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 8))) = 1099511628032
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+324)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = -1
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+232)) = q
	*I(p.Add(a, v(u(c))+308)) = q
	*I(p.Add(a, v(u(c))+312)) = q
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	if t == 0 {
		e = c
		goto e
	}
	E = Fn28249(m, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+20))
	e = G
e:
	if e != 0 {
		goto f
	}
	w = 1
g:
	m.G0 = g + 16
	return w
b:
	A = Fn52150(m, k, 336)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = A
		goto c
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4))) = 10
	*I(p.Add(a, v(u(e))+28)) = 8
	n = 0
	*I(p.Add(a, v(u(e))+96)) = n
	r = 1
	*B(p.Add(a, v(u(e))+92)) = b(r)
	*J(p.Add(a, v(u(e))+84)) = 8
	*B(p.Add(a, v(u(e))+82)) = b(r)
	*H(p.Add(a, v(u(e))+80)) = h(r)
	*I(p.Add(a, v(u(e))+68)) = n
	*I(p.Add(a, v(u(e))+60)) = 15060140
	*I(p.Add(a, v(u(e))+44)) = n
	*B(p.Add(a, v(u(e))+40)) = b(n)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(e))+4)) = K
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn16390(m, L, 20000, g+15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
	goto g
}
func Fn26056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, b, k, au, z, A, B, C, D, O, l, e, P, av, n, E i
	var f, F, Q, c, R, aw, ax, d, ay, S, T, U, V, o, W, X i
	var Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, G, r, g i
	var s, az, H, ak, K i
	var L, al, aA, am, N, an, h, aB, aC, ao, t, ap, aq, w, ar, x j
	var y, aD, as, aE, aF j
	at = m.G0
	b = at - 1248
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if k == 0 {
		goto g
	}
	au = *I(p.Add(a, v(u(l0))+288))
	z = au + 40
	L = 0
	A = b
	B = 0
	C = b + 496
	D = b + 752
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = B
	al = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = al << (uint(L) % 64)
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = aA
	O = 8
	am = L + al
	if base.I64_extend_i32_u(k) != am {
		z = z + 48
		L = am
		A = A + O
		B = B + 1
		C = C + 4
		D = D + O
		goto h
	}
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l != 0 {
		goto i
	}
	K = 1
c:
	m.G0 = b + 1248
	return base.B2i32(K == k)
i:
	e = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	av = *I(p.Add(a, v(u(l0))+20))
	n = e
	E = 0
	f = 1
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Q = av + F<<5
	N = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+496+base.I32_wrap_i64(base.I64_ctz(N))<<2)), 0, 4)))
	if c < 0 {
		goto a
	}
	R = c << 3
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b+752+R)), 0, 8)))
	if an&N != N {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	if an&h != 0 {
		goto a
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(b+R)), 0, 8)))
	if aB&h == 0 {
		goto j
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P+F*56)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ax&-5 != 0 {
		goto a
	}
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+496+base.I32_wrap_i64(base.I64_ctz(h))<<2)), 0, 4)))
	if d < 0 {
		goto a
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(b+752+d<<3)), 0, 8)))
	if aC&h != h {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P+F*56)), 0, 4)))
	S = ay + 144
	T = b + 496
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	if U == 0 {
		goto k
	}
	V = *I(p.Add(a, v(u(S))+4))
	o = V
l:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if ao == 0 {
		goto b
	}
	t = ao
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(base.I64_ctz(t))<<2)), 0, 4)))
	if W == c {
		goto e
	}
	if W == d {
		goto e
	}
	ap = (t + -1) & t
	if base.B2i32(ap == 0) == 0 {
		t = ap
		goto m
	}
b:
	Y = o + 16
	if Y != V+U<<4 {
		o = Y
		goto l
	}
k:
	Z = 0
n:
	if Z != 0 {
		goto a
	}
	if u(d) < u(c) {
		goto o
	}
	q = c
p:
	if u(c) < u(d) {
		goto q
	}
	aa = c
r:
	ab = aa << 3
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+752+ab)), 0, 8)))
	ac = base.I32_wrap_i64(base.I64_popcnt(x))
	if base.B2i32(x == 0) == 0 {
		goto s
	}
	af = 0
t:
	ag = q << 3
	ah = b + 752 + ag
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	as = aD | x
	*J(p.Add(a, u(ah))) = as
	ai = b + ag
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(b+ab)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, u(ai))) = (aE | aF) & (as ^ -1)
	aj = 1
	if q != 0 {
		r = aj
		g = f
		goto f
	}
	G = af + f
	if G == k {
		K = G
		goto c
	}
	r = aj
	g = G
f:
	s = n + 4
	az = base.B2i32(s != e+l<<2)
	if s != e+l<<2 {
		goto u
	}
	H = e
v:
	ak = az & r
	if s != e+l<<2 {
		n = H
		E = ak
		f = g
		goto d
	}
	if r&1 != 0 {
		n = H
		E = ak
		f = g
		goto d
	}
	K = g
	goto c
a:
	r = E
	g = f
	goto f
e:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if aq == 0 {
		goto b
	}
	w = aq
w:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(base.I64_ctz(w))<<2)), 0, 4)))
	if X == c {
		goto x
	}
	if X != d {
		Z = 1
		goto n
	}
x:
	ar = (w + -1) & w
	if ar != 0 {
		w = ar
		goto w
	}
	goto b
o:
	q = d
	goto p
q:
	aa = d
	goto r
s:
	y = x
	ad = ac
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+496+base.I32_wrap_i64(base.I64_ctz(y))<<2)), 0, 4))) = q
	ae = ad + -1
	if ae != 0 {
		y = (y + -1) & y
		ad = ae
		goto y
	}
	af = ac
	goto t
u:
	H = s
	goto v
}
func Fn26788(m *base.Module, l0 int32) int32 {
	var Y u
	a := m.M
	var Z, c, aa, G, h, ab, ac, H, ad, ae, K, af, ag, b, ah, ai i
	var l, L, aj, n, N, d, O, o, ak, al, am, P, e, an, q, r i
	var ao, ap, s, Q, g, R, t, S, w, aq, x, y, ar, z, A, as i
	var at, au, av, aw, ax, ay, T, az, aA, aB, aC, C, aD, aE, aF, aG i
	var aH, aI, D, V, f, aJ, W, E, X, F, aK, aL i
	var aM j
	_, _, _, _, _ = aa, at, aw, aH, aL
	Z = m.G0
	c = Z - 1232
	m.G0 = c
	aa = Fn9563(m, 17906760, 0)
	a = m.M
	G = 305464
	h = 118652
	ab = Fn9478(m, G)
	a = m.M
	ac = Fn9478(m, h)
	a = m.M
	H = Fn15140(m, c+32, G, ab, h, ac, h, 2)
	a = m.M
	ad = Fn24007(m, l0, H)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
	K = 1
	af = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8964, 8968)))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(af), 72, 76)))
	if ag != 3 {
		D = K
		goto b
	}
	b = Fn9626(m, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	l = 0
	L = Fn64572(m, ai, 65536, l, l)
	a = m.M
	if L == l {
		goto j
	}
	*J(p.Add(a, base.MemoryEA32(m, u(L), 0, 8))) = 1
j:
	aj = *I(p.Add(a, u(b)))
	n = 0
	N = Fn64572(m, aj, 2, n, n)
	a = m.M
	if N == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA32(m, u(N), 0, 8))) = 10353
k:
	d = 31
l:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 1))))
	if O == 47 {
		goto d
	}
	if O == 92 {
		goto d
	}
	d = d + -1
	goto l
b:
	V = 17906760
m:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA32(m, 17906760, 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA32(m, 17906760, 4, 8)))
	W = 0
	E = f & 2147483647
	if E == 1 {
		goto n
	}
	X = f + -1
o:
	if E == 2147483647 {
		goto p
	}
	F = X
q:
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(f), base.Ui32(F)))
	if f != aK {
		goto m
	}
	if F != 0 {
		goto e
	}
	if aJ != 0 {
		goto r
	}
	if -1 < f {
		goto e
	}
r:
	aL = Fn9368(m, V, E)
	a = m.M
e:
	m.G0 = c + 1232
	return D
s:
	aH = Fn9629(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = K
	goto b
i:
	ay = *I(p.Add(a, base.MemoryEA32(m, u(H), 100, 104)))
	T = Fn26789(m, l0, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if T == 0 {
		goto f
	}
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA32(m, 0, 17906796, 17906800)))
	if aB == aA {
		goto f
	}
	Fn52153(m, 17906720)
	a = m.M
	aC = *I(p.Add(a, k[8]))
	Fn26791(m, aC)
	a = m.M
f:
	C = *I(p.Add(a, base.MemoryEA32(m, u(l0), 5848, 5852)))
	aD = *I(p.Add(a, base.MemoryEA32(m, u(C), 12, 16)))
	aE = *I(p.Add(a, u(C)))
	aF = *I(p.Add(a, base.MemoryEA32(m, u(aE), 4, 8)))
	m.T0[aF].(func(*base.Module, i))(m, C)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		*I(p.Add(a, v(u(l0))+v(k[9]))) = aD
		D = T
		goto b
	}
a:
	return 0
d:
	o = 0
	switch d + -22 {
	case 0, 3:
		goto t
	default:
		e = o
	}
c:
	if e == 0 {
		goto g
	}
	an = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, an, 512, q, q)
	a = m.M
	if r == q {
		goto g
	}
	*I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4))) = e
	ao = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(r), 4, 8))) = ao
g:
	ap = *I(p.Add(a, u(b)))
	s = 0
	Q = Fn64572(m, ap, 128, s, s)
	a = m.M
	if Q == s {
		goto u
	}
	*J(p.Add(a, base.MemoryEA32(m, u(Q), 0, 8))) = 300
u:
	g = 31
v:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 1))))
	if R == 47 {
		goto h
	}
	if R == 92 {
		goto h
	}
	t = -1
	S = g + t
	if S != t {
		g = S
		goto v
	}
	w = t
w:
	aq = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, aq, 64, x, x)
	a = m.M
	if y == x {
		goto x
	}
	*I(p.Add(a, base.MemoryEA32(m, u(y), 4, 8))) = 30 - w
	*I(p.Add(a, u(y))) = w + 506265
x:
	ar = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, ar, 256, z, z)
	a = m.M
	if A == z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA32(m, u(A), 4, 8))) = 14
	*I(p.Add(a, u(A))) = 488141
y:
	as = *I(p.Add(a, v(u(l0))+v(k[10])))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4))) = as + 76
	at = Fn9627(m, b, 10353, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto z
	}
	goto s
t:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 1))))
	if ak != 112 {
		e = o
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 1))))
	if al != 108 {
		e = o
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if am == 95 {
		goto A
	}
	P = 0
B:
	e = P
	goto c
A:
	P = 305676
	goto B
z:
	av = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn9629(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
h:
	w = g
	goto w
n:
	X = W
	goto o
p:
	F = W
	goto q
}
func Fn27646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, c, z, A, C, h, D, E, F, G, H, K, L, N, O i
	var P, Q, l, n, o, q, r, d, R, s, T, g, U, t, V, e i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, w i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, x i
	var ax, ay, az, aA, aB j
	_ = z
	f = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	z = 17902200
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	C = *I(p.Add(a, v(u(l2))+28))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	D = *I(p.Add(a, v(u(l2))+44))
	E = *I(p.Add(a, v(u(l2))+68))
	F = *I(p.Add(a, v(u(l2))+36))
	ax = *J(p.Add(a, v(u(l2))+72))
	G = *I(p.Add(a, v(u(l2))+112))
	H = *I(p.Add(a, v(u(l2))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 4)))
	N = *I(p.Add(a, v(u(l2))+8))
	O = *I(p.Add(a, v(u(l2))+32))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+132)) = N
	*I(p.Add(a, v(u(l0))+128)) = L
	*I(p.Add(a, v(u(l0))+124)) = f
	*I(p.Add(a, v(u(l0))+120)) = K
	*I(p.Add(a, v(u(l0))+116)) = h
	*I(p.Add(a, v(u(l0))+112)) = G
	*I(p.Add(a, v(u(l0))+36)) = F
	*I(p.Add(a, v(u(l0))+32)) = O
	*I(p.Add(a, v(u(l0))+28)) = C
	*I(p.Add(a, v(u(l0))+24)) = H
	*B(p.Add(a, v(u(l0))+20)) = b(P)
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	Q = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = Q
	l = 56
	base.MemoryFill(m, l0+l, i(0), l)
	*I(p.Add(a, v(u(l0))+68)) = E
	*I(p.Add(a, v(u(l0))+48)) = A
	*I(p.Add(a, v(u(l0))+44)) = D
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = ax
	*I(p.Add(a, v(u(l0))+52)) = h + 17709728
	n = 0
	*B(p.Add(a, v(u(l0))+689)) = b(n)
	*B(p.Add(a, v(u(l0))+656)) = b(n)
	o = l0 + 140
	base.MemoryFill(m, o, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = o
	if l2 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l2))+16)) = l0
c:
	q = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if q == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = l0
e:
	*I(p.Add(a, k[15])) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4))) = l2
	*I(p.Add(a, u(l0))) = 10825128
	r = l2 + 40
	base.MemoryCopy(m, l0+40, r, i(72))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 8))) = 0
	*I(p.Add(a, u(l0))) = 10824920
	*I(p.Add(a, v(u(l0))+40)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+972)), 0, 4))) = 0
	d = Fn9646(m, c+4, 1521703)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = Fn9478(m, s)
	a = m.M
	g = Fn7953(m, d, s, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	t = g + 8
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = V
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	*J(p.Add(a, u(g))) = 0
	*I(p.Add(a, u(t))) = 0
	e = Fn7953(m, c+16, 1340691, 9)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ak = *I(p.Add(a, u(e)))
	*J(p.Add(a, u(e))) = 0
	w = e + 8
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(w))) = 0
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 975, 1))))
	if -1 < am {
		goto g
	}
	an = *I(p.Add(a, v(u(l0))+964))
	ao = *I(p.Add(a, v(u(l0))+972))
	Fn9018(m, an, ao&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(l0))+972)) = al
	*I(p.Add(a, v(u(l0))+968)) = aj
	*I(p.Add(a, v(u(l0))+964)) = ak
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ap {
		goto h
	}
	aq = *I(p.Add(a, v(u(c))+16))
	ar = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
h:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < as {
		goto i
	}
	at = *I(p.Add(a, u(d)))
	au = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
i:
	av = *I(p.Add(a, v(u(l0))+964))
	aw = i(*S(p.Add(a, v(u(l0))+975)))
	if aw < 0 {
		goto j
	}
	x = l0 + 964
k:
	*I(p.Add(a, v(u(l0))+48)) = x
	m.G0 = c + 32
	return l0
d:
	*I(p.Add(a, k[14])) = l0
	goto e
a:
	af = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 975, 1))))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, v(u(l0))+964))
	ai = *I(p.Add(a, v(u(l0))+972))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	return 0
b:
	ab = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto m
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
f:
	X = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < Y {
		goto n
	}
	Z = *I(p.Add(a, v(u(c))+16))
	aa = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
j:
	x = av
	goto k
}
func Fn27753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, l, af, ag, ah, ai, A, aj, ak, al, C, n, D, am, o i
	var an, k, E, q, F, ao, r, G, s, ap, aq, ar, t, as, at, au i
	var av, J, K, aw, L, ax, ay, e, az, aA, aB, N, aC, aD, aE, aF i
	var aG, aH, O, aI, aJ, aK, P, aL, w, x, Q, aM, R, aN, f, S i
	var aO, aP, T, aQ, V, aR, aS, W, aT, aU, aV, aW, X, aX, aY, aZ i
	var d i
	var Y, y, g, Z, aa, ab, z, ac, ad, a0 j
	_, _, _ = aS, aY, aZ
	ae = m.G0
	c = ae - 656
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l != 0 {
		goto g
	}
	d = 0
b:
	m.G0 = c + 656
	return d
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 84, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 2 {
		goto h
	}
	A = *I(p.Add(a, v(u(l2))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	Y = m.T0[ak].(func(*base.Module, i) j)(m, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = base.I32_wrap_i64(Y)
	if 110 < u(C) {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C<<2)), 14824640, 4)))
	if n != 0 {
		goto j
	}
i:
	y = base.I64_extend32_s(Y)
	D = c + 576
	am = m.G0
	o = am - 16
	m.G0 = o
	if -1 < y {
		g = y
		k = D
		goto k
	}
	an = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(an)
	g = 0 - y
	k = c + 577
k:
	E = Fn65655(m, o+15, g)
	a = m.M
	q = k + E
	if E&1 != 0 {
		goto l
	}
	r = q
	ab = g
m:
	if u(r) <= u(k) {
		goto n
	}
	G = r
	z = ab
o:
	s = G + -2
	ac = 100
	ad = base.I64_div_u_s(z, ac)
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(z-ad*ac)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(ap)
	if u(k) < u(s) {
		G = s
		z = ad
		goto o
	}
n:
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aq)
	m.G0 = o + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 576
	Fn52178(m, 1649, 0, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 1
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = f
	S = 0
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	if aP != 0 {
		d = S
		goto b
	}
	T = 17708452
	aQ = i(*B(p.Add(a, base.MemoryEA(m, 17708452, 0, 1))))
	if aQ&15 != 0 {
		goto p
	}
	V = 0
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(V), base.Ui32(i(10))))
	if aR == V {
		goto q
	}
p:
	aS = Fn9547(m, T, 0)
	a = m.M
q:
	W = *I(p.Add(a, v(u(f))+52))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if aT != 0 {
		goto e
	}
	aU = Fn11509(m, W)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto e
	}
	aW = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aW
	X = 1
	Fn25222(m, l1, X, 1105, 1488872, c+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9550(m, 17708452)
	a = m.M
	d = X
	goto b
h:
	J = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4))) = J
	*I(p.Add(a, v(u(c))+560)) = J
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 1))) = b(K)
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+564)) = aw
	*I(p.Add(a, v(u(c))+556)) = c + 576
	L = *I(p.Add(a, v(u(l2))+4))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 144, 4)))
	e = m.T0[ay].(func(*base.Module, i, i) i)(m, L, c+556)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if e != 0 {
		goto r
	}
	w = 0
	x = K
f:
	Q = 1
	aM = i(*B(p.Add(a, v(u(c))+572)))
	if aM != Q {
		goto s
	}
	R = 0
	*I(p.Add(a, v(u(c))+568)) = R
	*B(p.Add(a, v(u(c))+572)) = b(R)
	aN = *I(p.Add(a, v(u(c))+556))
	Fn9058(m, aN)
	a = m.M
s:
	if x == 0 {
		d = Q
		goto b
	}
	f = w
	goto d
a:
	return 0
j:
	t = *I(p.Add(a, v(u(l2))+4))
	if t == 0 {
		f = n
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 244, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		f = n
		goto d
	}
	d = 1
	goto b
l:
	F = q + -1
	Z = 10
	aa = base.I64_div_u_s(g, Z)
	ao = base.I32_wrap_i64(g-aa*Z) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ao)
	r = F
	ab = aa
	goto m
t:
	w = O
	x = 0
	goto f
c:
	aJ = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 1))))
	if aK != 1 {
		goto u
	}
	P = 0
	*I(p.Add(a, v(u(c))+568)) = P
	*B(p.Add(a, v(u(c))+572)) = b(P)
	aL = *I(p.Add(a, v(u(c))+556))
	Fn9058(m, aL)
	a = m.M
u:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
r:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	N = Fn25632(m, l1, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if N != 0 {
		w = N
		x = 1
		goto f
	}
	aD = *I(p.Add(a, u(e)))
	aE = *I(p.Add(a, v(u(e))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aG = Fn25226(m, c+40, 512, aD, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+552)) = aG
	*I(p.Add(a, v(u(c))+32)) = c + 40
	O = 0
	Fn52178(m, 1649, O, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto t
e:
	aZ = Fn9550(m, 17708452)
	a = m.M
	d = S
	goto b
}
func Fn28067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, k, X, e, Y, c, z, Z, g, aa, A, C, ab, n, o, ac i
	var t, ad, D, q, d, ae, af, w, ag, E, ah, G, H, J, ai, aj i
	var ak, K, L, h, al, l, r, N, O, x, am, P, s, Q, an, y i
	var ao, R, ap, S, T i
	var U, V f
	var aq j
	W = m.G0
	k = W - 16
	m.G0 = k
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = Fn28072(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto i
	}
	q = 0
a:
	d = Fn28073(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	w = 0
	*I(p.Add(a, u(l4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, u(d))) = w
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1 + 16
	U = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(E)
	ah = *I(p.Add(a, v(u(l1))+20))
	V = base.F32_convert_i32_u(ah + E)
	if c == w {
		goto j
	}
	if base.F32_lt(base.F32_mul(U, base.F32_convert_i32_u(c)), V) == 0 {
		l = c
		r = q
		goto c
	}
j:
	G = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	H = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(V, U)))
	if u(H) < u(G) {
		goto k
	}
	J = H
l:
	Fn24086(m, l1, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	l = h
	r = (h + -1) & e
c:
	N = *I(p.Add(a, u(l1)))
	O = N + r<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x != 0 {
		goto o
	}
	am = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = am
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(O))) = l1 + 12
	P = *I(p.Add(a, u(d)))
	if P == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = l + -1
	if l&Q != 0 {
		goto p
	}
	y = s & Q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+y<<2)), 0, 4))) = d
d:
	R = 1
	ap = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ap + R
	S = R
	T = d
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(S)
	*I(p.Add(a, u(l0))) = T
	m.G0 = k + 16
	return
b:
	return
i:
	z = base.I32_popcnt(c)
	if 1 < u(z) {
		goto r
	}
	g = (c + -1) & e
f:
	aa = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	if A == 0 {
		q = g
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		q = g
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	n = C
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto t
	}
	if 1 < u(z) {
		goto u
	}
	t = o & (c + -1)
g:
	if t != g {
		q = g
		goto a
	}
v:
	D = *I(p.Add(a, u(n)))
	if D != 0 {
		n = D
		goto s
	}
	q = g
	goto a
r:
	if u(e) < u(c) {
		g = e
		goto f
	}
	Z = base.I32_rem_u_s(e, c)
	g = Z
	goto f
t:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ad != ab {
		goto v
	}
	S = 0
	T = n
	goto q
u:
	if u(o) < u(c) {
		t = o
		goto g
	}
	ac = base.I32_rem_u_s(o, c)
	t = ac
	goto g
m:
	aj = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+8)), 4, 1))))
	if ak != 1 {
		goto w
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = 0
	*I(p.Add(a, v(u(d))+12)) = L
	if K == L {
		goto h
	}
	Fn9058(m, K)
	a = m.M
h:
	Fn9058(m, d)
	a = m.M
x:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto b
k:
	J = G
	goto l
w:
	if d == 0 {
		goto x
	}
	goto h
n:
	if !(u(h) <= u(e)) {
		l = h
		r = e
		goto c
	}
	al = base.I32_rem_u_s(e, h)
	l = h
	r = al
	goto c
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(d))) = ao
	*I(p.Add(a, u(x))) = d
	goto d
p:
	if u(s) < u(l) {
		y = s
		goto e
	}
	an = base.I32_rem_u_s(s, l)
	y = an
	goto e
}
func Fn28613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var w, d, g, x, y, z, A, C, e, D, E, F, j, G, K, L i
	var N, O, P, Q, R, S, T, f, U, V, W, X, l, Y, Z, aa i
	var ab, ac, ad, n, o, ae, af, ag, ah, ai, aj, q, ak, r, al, am i
	var an, ao, ap, aq, ar, as, s, at, au, av, aw, ax, t, ay, c, az i
	var aA, aB, aC, aD i
	_, _, _, _, _, _, _, _, _, _, _ = K, Q, R, af, ag, ai, au, av, ax, aA, aB
	if l7 != 0 {
		goto g
	}
	d = 0
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto i
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if x != 2 {
		e = g
		goto j
	}
i:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 857, 1))))
	if y != 1 {
		goto e
	}
	z = Fn28614(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if (z|d)&1 != 0 {
		goto e
	}
	C = *I(p.Add(a, u(l0)))
	e = C
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	j = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 328, 4)))
	K = m.T0[G].(func(*base.Module, i, i) i)(m, j, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if N != 0 {
		goto l
	}
	O = i(*B(p.Add(a, v(u(l0))+708)))
	if O&8 == 0 {
		goto m
	}
l:
	*I(p.Add(a, v(u(l0))+80)) = 2014
	P = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	Q = Fn9465(m, l0+85, P)
	a = m.M
	R = 0
	S = i(*H(p.Add(a, k[16])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(S)
	T = *I(p.Add(a, k[17]))
	*I(p.Add(a, v(u(l0))+597)) = T
	return 1
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 108, 4)))
	d = base.B2i32(w != 1)
	goto h
e:
	*I(p.Add(a, v(u(l0))+80)) = 2013
	az = *I(p.Add(a, base.MemoryEA(m, 0, 14841876, 4)))
	aA = Fn9465(m, l0+85, az)
	a = m.M
	aB = 0
	aC = i(*H(p.Add(a, k[16])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aC)
	aD = *I(p.Add(a, k[17]))
	*I(p.Add(a, v(u(l0))+597)) = aD
	return 1
a:
	return 0
m:
	f = 0
	*B(p.Add(a, v(u(l0))+85)) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = f
	*J(p.Add(a, v(u(l0))+656)) = -1
	*I(p.Add(a, v(u(l0))+636)) = f
	*J(p.Add(a, v(u(l0))+48)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 1081420, 4)))
	*I(p.Add(a, v(u(l0))+597)) = U
	V = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081424, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(V)
	W = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+12)) = W
	if l1 == 1 {
		goto d
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 857, 1))))
	if X != 1 {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto d
	}
	ab = 2
	*B(p.Add(a, v(u(l0))+84)) = b(ab)
d:
	ac = Fn28740(m, l0, l1&255, l2, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(l0))+80))
	if n == 1160 {
		goto n
	}
	if n != 1153 {
		goto b
	}
	o = 2020
	if l0 == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+80)) = o
	ae = *I(p.Add(a, base.MemoryEA(m, 14841904, 0, 4)))
	af = Fn9472(m, l0+85, ae)
	a = m.M
	ag = Fn9472(m, l0+597, 1081172)
	a = m.M
p:
	return 1
c:
	return c
f:
	if l6 != 0 {
		c = 0
		goto c
	}
	t = Fn28611(m, l0, 1, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+684)) = t
	c = base.B2i32(t == -1)
	goto c
b:
	Fn28610(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn28614(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if (ap|d)&1 != 0 {
		c = 1
		goto c
	}
	ar = Fn28740(m, l0, l1&255, l2, l3, l4, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto f
	}
	s = 2006
	if l0 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+80)) = s
	at = *I(p.Add(a, base.MemoryEA(m, 14841848, 0, 4)))
	au = Fn9472(m, l0+85, at)
	a = m.M
	av = Fn9472(m, l0+597, 1081172)
	a = m.M
r:
	return 1
n:
	aj = *I(p.Add(a, u(l0)))
	if aj == 0 {
		goto b
	}
	q = 1
	Fn28746(m, l0, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 0
	al = Fn28611(m, l0, r, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != -1 {
		goto b
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 857, 1))))
	if an != 1 {
		c = q
		goto c
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = o
	ah = *I(p.Add(a, base.MemoryEA(m, 14841904, 0, 4)))
	ai = Fn9472(m, 18366176, ah)
	a = m.M
	goto p
q:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = s
	aw = *I(p.Add(a, base.MemoryEA(m, 14841848, 0, 4)))
	ax = Fn9472(m, 18366176, aw)
	a = m.M
	goto r
}
func Fn28713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, N, c, O, y, P, Q, R, h, S, T, n, z, A, U, V i
	var o, C, W, X, Y, Z, k, aa, ab, ac, ad, ae, q, af, ag, ah i
	var ai, D, aj, ak, E, al, r, F, am, an, ao, ap, f, g, aq, G i
	var l, s, t, H, ar, as, at, au, w, K, x, av, L, aw, ax, ay i
	var az, aA, aB, d i
	var aC, aD j
	_ = an
	e = 0
	N = m.G0
	c = N - 1600
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 620, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, c+540)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 21 {
		d = e
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))))
	if S != 0 {
		d = e
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = T
	aC = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = aD
	n = 0
	z = *I(p.Add(a, u(l1)))
	if z == n {
		o = n
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 208, 4)))
	if A == 0 {
		o = n
		goto f
	}
	U = Fn344(m, A)
	a = m.M
	V = Fn246(m, U)
	a = m.M
	o = V
f:
	if o == 0 {
		goto i
	}
	if y&255 == 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(l1))+620))
	W = Fn9478(m, C)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, l0, C, W+1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	d = e
b:
	m.G0 = c + 1600
	return d
a:
	return 0
c:
	d = -1
	goto b
j:
	ae = *I(p.Add(a, v(u(l1))+620))
	q = Fn9478(m, ae)
	a = m.M
	if k != 0 {
		f = k
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, l0, 14842644, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = e
		goto b
	}
	ai = *I(p.Add(a, u(l0)))
	D = m.T0[ai].(func(*base.Module, i, i) i)(m, l0, c+576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if D == -1 {
		d = e
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
	E = Fn1324(m, ak, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = 0
	F = Fn4227(m, E, r, r, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn1260(m, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if F != 0 {
		f = F
		goto h
	}
	Fn2549(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = e
	goto b
g:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, l0, 10836852, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	d = e
	goto b
i:
	k = Fn28714(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y&255 != 0 {
		goto j
	}
	goto g
h:
	g = q + 1
	if 512 < u(g) {
		goto d
	}
	if g == 0 {
		goto k
	}
	aq = *I(p.Add(a, v(u(l1))+620))
	base.MemoryCopy(m, c+16, aq, g)
k:
	G = 0
	if q < G {
		goto l
	}
	l = c + 16
	s = G
	t = c + 544
	H = g
m:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	as = base.I32_div_u_s(s, i(20))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+as*-20)), 0, 1))))
	au = ar ^ at
	*B(p.Add(a, u(l))) = b(au)
	w = 1
	K = H + -1
	if K != 0 {
		l = l + w
		s = s + w
		t = t + w
		H = K
		goto m
	}
l:
	x = Fn3275(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 1024 < x {
		goto d
	}
	if u(x) <= u(q+42) {
		goto d
	}
	*I(p.Add(a, v(u(c))+12)) = 1024
	L = Fn28715(m, c+16, g, c+576, c+12, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if k != 0 {
		goto n
	}
	if L == 0 {
		goto o
	}
n:
	if L == 0 {
		goto e
	}
d:
	if k != 0 {
		d = e
		goto b
	}
	Fn3229(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = e
	goto b
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, l0, c+576, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		d = 0
		goto b
	}
	goto c
o:
	Fn3229(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn29795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, c, k, n, aF, I, K, aG, L, N, aH, q, O, P, Q, R i
	var S, T, g, h, z, aI, U, aJ, r, V, s, W, t, X, aK, Y i
	var Z, aa, aL, ab, ac, ad, ae, af, ag, ah, ai, b, A, l, B, C i
	var E, F, G, aM, aj, ak, al, aN, am, an, ao, aO, w, ap, aq, ar i
	var as, at, au, x, e, av, H, aP, aw, ax, aQ, ay, az, aR, y, o i
	var aA, aB, aC, aD, f i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 d
	var a8, a9, ba, bb, bc, bd, be, bf d
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv j
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL j
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX j
	aE = m.G0
	c = aE - 64
	m.G0 = c
	k = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		f = k
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	ah = l0 + 64
	Fn29794(m, l0, l0+32, ah)
	a = m.M
	ai = 0
	A = l0 + 96
	B = ah
	E = ai
	G = ai
	b = A
	l = B
	C = E
	F = G
k:
	if b == l1 {
		f = 1
		goto a
	}
	aM = Fn29370(m, b, l)
	a = m.M
	if aM == 0 {
		goto l
	}
	aj = 8
	ak = b + aj
	al = l + aj
	aN = Fn29370(m, ak, al)
	a = m.M
	if aN == 0 {
		goto m
	}
	am = 16
	an = b + am
	ao = l + am
	aO = Fn29370(m, an, ao)
	a = m.M
	if aO == 0 {
		goto n
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	w = base.F64_lt(a0, a1)
b:
	if w == 0 {
		aC = F
		goto f
	}
	ap = 24
	aq = c + ap
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(b+ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = bM
	ar = 16
	as = c + ar
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(b+ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = bN
	at = 8
	au = c + at
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(b+at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bP
	x = C
o:
	e = l0 + x
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = bT
	if x != -64 {
		goto p
	}
	o = l0
q:
	bU = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bU
	bV = *J(p.Add(a, u(aq)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = bV
	bW = *J(p.Add(a, u(as)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = bW
	aA = 8
	bX = *J(p.Add(a, u(au)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+aA)), 0, 8))) = bX
	aB = F + 1
	if aB != aA {
		aC = aB
		goto f
	}
	f = base.B2i32(b+32 == l1)
a:
	m.G0 = c + 64
	return f
h:
	Fn29794(m, l0, l0+32, l1+-32)
	a = m.M
	f = k
	goto a
j:
	Fn29792(m, l0, l0+32, l0+64, l0+96, l1+-32)
	a = m.M
	f = k
	goto a
i:
	g = l0 + 32
	h = l0 + 64
	z = l1 + -32
	aI = m.G0
	U = aI - 96
	m.G0 = U
	Fn29794(m, l0, g, h)
	a = m.M
	aJ = Fn29790(m, z, h)
	a = m.M
	if aJ == 0 {
		goto c
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(h))) = bp
	r = l0 + 88
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	V = l1 + -8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, u(r))) = br
	s = l0 + 80
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	W = l1 + -16
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(s))) = bt
	t = l0 + 72
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	X = l1 + -24
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(t))) = bv
	*J(p.Add(a, u(z))) = bo
	*J(p.Add(a, u(V))) = bq
	*J(p.Add(a, u(W))) = bs
	*J(p.Add(a, u(X))) = bu
	aK = Fn29790(m, h, g)
	a = m.M
	if aK == 0 {
		goto c
	}
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	bx = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(g))) = bx
	Y = l0 + 56
	by = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	bz = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(Y))) = bz
	Z = l0 + 48
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	bB = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(Z))) = bB
	aa = l0 + 40
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	bD = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(aa))) = bD
	*J(p.Add(a, u(h))) = bw
	*J(p.Add(a, u(r))) = by
	*J(p.Add(a, u(s))) = bA
	*J(p.Add(a, u(t))) = bC
	aL = Fn29790(m, g, l0)
	a = m.M
	if aL == 0 {
		goto c
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bF = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(l0))) = bF
	ab = l0 + 24
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = l0 + 56
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = bH
	ad = l0 + 16
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	ae = l0 + 48
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(ad))) = bJ
	af = l0 + 8
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	ag = l0 + 40
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(af))) = bL
	*J(p.Add(a, u(g))) = bE
	*J(p.Add(a, u(ac))) = bG
	*J(p.Add(a, u(ae))) = bI
	*J(p.Add(a, u(ag))) = bK
c:
	m.G0 = U + 96
	f = k
	goto a
g:
	n = l1 + -32
	aF = Fn29370(m, n, l0)
	a = m.M
	if aF == 0 {
		goto r
	}
	I = l1 + -24
	K = l0 + 8
	aG = Fn29370(m, I, K)
	a = m.M
	if aG == 0 {
		goto s
	}
	L = l1 + -16
	N = l0 + 16
	aH = Fn29370(m, L, N)
	a = m.M
	if aH == 0 {
		goto t
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = base.F64_lt(aS, aT)
d:
	if q == 0 {
		f = k
		goto a
	}
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l0))) = bh
	O = l0 + 24
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	P = l1 + -8
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = bj
	Q = l0 + 16
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	R = l1 + -16
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(Q))) = bl
	S = l0 + 8
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	T = l1 + -24
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(S))) = bn
	*J(p.Add(a, u(n))) = bg
	*J(p.Add(a, u(P))) = bi
	*J(p.Add(a, u(R))) = bk
	*J(p.Add(a, u(T))) = bm
	f = k
	goto a
r:
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	q = base.F64_lt(aY, aZ)
	goto d
s:
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	q = base.F64_lt(aW, aX)
	goto d
t:
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	q = base.F64_lt(aU, aV)
	goto d
f:
	aD = 32
	A = b + aD
	B = b
	E = C + aD
	G = aC
	b = A
	l = B
	C = E
	F = G
	goto k
l:
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	w = base.F64_lt(a6, a7)
	goto b
m:
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	w = base.F64_lt(a4, a5)
	goto b
n:
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	w = base.F64_lt(a2, a3)
	goto b
u:
	o = l0 + av + 96
	goto q
p:
	av = x + -32
	H = e + 32
	aP = Fn29370(m, c, H)
	a = m.M
	if aP == 0 {
		goto v
	}
	aw = c + 8
	ax = e + 40
	aQ = Fn29370(m, aw, ax)
	a = m.M
	if aQ == 0 {
		goto w
	}
	ay = c + 16
	az = e + 48
	aR = Fn29370(m, ay, az)
	a = m.M
	if aR == 0 {
		goto x
	}
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	y = base.F64_lt(a8, a9)
e:
	if y != 0 {
		x = av
		goto o
	}
	goto u
v:
	be = *D(p.Add(a, u(c)))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	y = base.F64_lt(be, bf)
	goto e
w:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	y = base.F64_lt(bc, bd)
	goto e
x:
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	y = base.F64_lt(ba, bb)
	goto e
}
func Fn31066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn31297(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn31929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn31976(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn32403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn32469(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn32592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn32617(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn33100(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn33317(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn33155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bH, c, e, bI, w, f, am, Y, an, bJ, bK, bL, bM, Z, ao, ap i
	var bN, x, bO, bP, aq, y, ar, bQ, as, g, z, q, r, at, au, av i
	var A, P, aw, bR, aa, ax, Q, bS, bT, bU, ay, R, az, aA, ab, aB i
	var aC, bV, bW, aD, C, aE, bX, h, E, s, t, aF, aG, aH, F, S i
	var aI, bY, ac, aJ, T, bZ, b0, b1, aK, U, aL, aM, ad, aN, aO, b2 i
	var V, ae, aP, aQ, aR, af, aS, b3, aT, aU, b4, aV, b5, G, aW, b6 i
	var H, b7, aX, b8, aY, aZ, b9, ag, a0, k, a1, a2, a3, K, a4, a5 i
	var a6, a7, a8, N, ca, a9, ba, bb, bc, cb, cc, ah, cd, ce, ai, cf i
	var bd, cg, ch, ci, be, n, bf, aj, W, bg, bh, L, o, O, bi, cj i
	var X, ck, bj, bk, bl, cl, bm, bn, cm, bo, bp, cn, l, bq, ak, br i
	var al, bs i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, bt, cQ, cR, bu, cS, cT, bv, cU, cV, bw, cW, cX, bx, cY d
	var cZ, by, bz, c0, bA, bB, c1, bC, c2, c3, bD, bE, c4, bF, c5, bG d
	_, _, _, _ = ca, ck, cl, cm
	bH = m.G0
	c = bH - 544
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = l5
	e = Fn33156(m, c+256, l0, l1, l3, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 1))))
	if w == 100 {
		l = l5
		goto a
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = co
	*I(p.Add(a, v(u(c))+8)) = 10841392
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = cp
	base.MemoryCopy(m, c+32, l2+24, i(224))
	f = e + 224
	switch w + -105 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	switch w + -115 {
	case 0:
		goto s
	case 1:
		goto e
	default:
	}
q:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if w != 99 {
		goto t
	}
	if aV&1 != 0 {
		goto u
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	if b5 == 0 {
		goto f
	}
	G = e + 56
	aW = 0
	b6 = m.G0
	H = b6 - 16
	m.G0 = H
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aX = *I(p.Add(a, v(u(f))+36))
	if b7*aX != -1 {
		ag = aW
		goto j
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if b8 != 2 {
		ag = aW
		goto j
	}
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	if aX == 1 {
		goto v
	}
	aY = l0
w:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	bx = base.F64_sub(cW, cX)
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	by = base.F64_sub(cY, cZ)
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_add(base.F64_mul(bx, bx), base.F64_mul(by, by))
	*J(p.Add(a, u(H))) = 0
	b9 = Fn29370(m, H+8, H)
	a = m.M
	ag = b9
j:
	m.G0 = H + 16
	if ag != 0 {
		goto x
	}
	a0 = 8
	k = c + a0
	a1 = e + a0
	a2 = Fn32972(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 5
	al = 24
	a3 = G + a2*al
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(a3+al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(a3+16)), 0, 8)))
	*J(p.Add(a, v(u(k))+8)) = cz
	bs = 88
	K = G + a2*56
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bs)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(K+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(K+bs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cD
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 8))) = cE
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(K+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cF
	a4 = 1
	a5 = *I(p.Add(a, v(u(f))+36))
	a6 = Fn33191(m, a1)
	a = m.M
	a7 = Fn33177(m, a1)
	a = m.M
	if a5 == a4 {
		goto y
	}
	a8 = a7
z:
	N = a5 * a8
	ca = base.B2i32(N == 1)
	if N == 1 {
		goto A
	}
	a9 = a4
B:
	if N != 0 {
		goto C
	}
	ba = 4
D:
	*I(p.Add(a, v(u(k))+144)) = ba
	if N == 1 {
		goto E
	}
	bb = 2
F:
	if N != 0 {
		goto G
	}
	bc = 4
H:
	*I(p.Add(a, v(u(k))+40)) = bc
	if a6 != 0 {
		goto I
	}
	cb = Fn32953(m, l0)
	a = m.M
	ah = cb
J:
	bz = *D(p.Add(a, v(u(k))+8))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	bA = base.F64_sub(bz, c0)
	bB = *D(p.Add(a, v(u(k))+16))
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	bC = base.F64_sub(bB, c1)
	*D(p.Add(a, v(u(k))+88)) = base.F64_add(base.F64_mul(bA, bA), base.F64_mul(bC, bC))
	if a7 != 0 {
		goto K
	}
	cd = Fn33194(m, l1)
	a = m.M
	c2 = *D(p.Add(a, v(u(k))+16))
	c3 = *D(p.Add(a, v(u(k))+8))
	ai = cd
	bD = c3
	bE = c2
L:
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	bF = base.F64_sub(bD, c4)
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	bG = base.F64_sub(bE, c5)
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 8))) = base.F64_add(base.F64_mul(bF, bF), base.F64_mul(bG, bG))
	Fn33158(m, l5, c+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	l = l5
a:
	m.G0 = c + 544
	return l
b:
	return 0
e:
	aT = 8
	aU = c + aT
	Fn33164(m, l0, l1, aU, e+56, f, e+aT, l3)
	a = m.M
	Fn33158(m, l5, aU)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	l = l5
	goto a
p:
	V = c + 8
	ae = e + 56
	aP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4))) = aP
	bq = 80
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(e+bq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*J(p.Add(a, v(u(V))+8)) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bq)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(e+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 168, 8))) = cx
	aQ = c + 48
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	af = 1
	aS = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR != af)*aS)), 0, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR == af)*aS)), 0, 4))) = aP
	Fn33158(m, l5, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	l = l5
	goto a
r:
	x = e + 56
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if bO != 1 {
		goto M
	}
	bP = m.G0
	aq = 16
	y = bP - aq
	m.G0 = y
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	bt = base.F64_sub(cO, cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	bu = base.F64_sub(cQ, cR)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_add(base.F64_mul(bt, bt), base.F64_mul(bu, bu))
	*J(p.Add(a, u(y))) = 0
	bQ = Fn29370(m, y+8, y)
	a = m.M
	m.G0 = y + aq
	if bQ != 0 {
		goto e
	}
	as = 8
	g = c + as
	z = e + as
	Fn33175(m, g, 4, x, f)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	r = Fn33176(m, z)
	a = m.M
	if q != 0-r {
		goto N
	}
	at = c + 48
	au = -1
	av = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r == au)*av)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r != au)*av)), 0, 4))) = 1
c:
	Fn33158(m, l5, c+8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	l = l5
	goto a
s:
	am = 8
	Y = c + am
	an = e + am
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bJ != -1 {
		goto O
	}
	bK = Fn33173(m, an)
	a = m.M
	Z = base.B2i32(bK == -1)
P:
	if Z != 0 {
		goto Q
	}
	ao = 1
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4))) = ao
	if Z != 0 {
		goto S
	}
	ap = 2
T:
	*I(p.Add(a, v(u(Y))+40)) = ap
U:
	Fn33175(m, Y, 7, e+56, f)
	a = m.M
	Fn33158(m, l5, c+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	l = l5
	goto a
O:
	bL = *I(p.Add(a, v(u(f))+4))
	if bL != -1 {
		goto U
	}
	bM = Fn33174(m, an)
	a = m.M
	Z = base.B2i32(bM == 1)
	goto P
Q:
	ao = 2
	goto R
S:
	ap = 1
	goto T
M:
	bW = m.G0
	aD = 16
	C = bW - aD
	m.G0 = C
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	bv = base.F64_sub(cS, cT)
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	bw = base.F64_sub(cU, cV)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_add(base.F64_mul(bv, bv), base.F64_mul(bw, bw))
	*J(p.Add(a, u(C))) = 0
	bX = Fn29370(m, C+8, C)
	a = m.M
	m.G0 = C + aD
	if bX != 0 {
		goto e
	}
	h = c + 8
	E = e + 32
	Fn33175(m, h, 4, x, f)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = Fn33181(m, E)
	a = m.M
	if s != 0-t {
		goto V
	}
	aF = c + 48
	aG = -1
	aH = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t != aG)*aH)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t == aG)*aH)), 0, 4))) = 1
d:
	Fn33158(m, l5, c+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	l = l5
	goto a
N:
	A = Fn33177(m, z)
	a = m.M
	P = Fn33178(m, z)
	a = m.M
	if r&q != -1 {
		goto W
	}
	if A == 1 {
		aw = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = aw
		*I(p.Add(a, v(u(g))+40)) = aw
		bR = 1
		*B(p.Add(a, v(u(g))+28)) = b(bR)
		goto c
	}
W:
	if q != 1 {
		goto g
	}
	if r != 1 {
		goto g
	}
	if A != -1 {
		goto g
	}
	aa = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aa
	*B(p.Add(a, v(u(g))+28)) = b(aa)
	if P == -1 {
		goto X
	}
	ax = 3
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = ax
	goto c
g:
	if q != r {
		goto k
	}
	if q != A {
		goto k
	}
	Q = base.B2i32(A == 1) ^ base.B2i32(P == 0)
	if P*q != -1 {
		R = Q
		goto l
	}
	bS = Fn33173(m, z)
	a = m.M
	bT = Fn33179(m, z)
	a = m.M
	if bS*bT != 1 {
		R = Q
		goto l
	}
	bU = Fn33174(m, z)
	a = m.M
	if bU*P == -1 {
		goto Z
	}
	ay = Q
aa:
	R = ay
l:
	az = c + 48
	aA = 104
	ab = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(az+R*aA)), 0, 4))) = ab
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(az+(R^ab)*aA)), 0, 4))) = 2
	goto c
X:
	ax = aa
	goto Y
k:
	if r != 0 {
		goto ab
	}
	if q != A {
		goto ac
	}
	Fn33180(m, l0, l1, l3, 1, 2, g)
	a = m.M
	goto c
Z:
	ay = Q ^ 1
	goto aa
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = 8
	goto c
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = 3
	aB = 1
	if A == aB {
		goto ad
	}
	aC = aB
ae:
	*I(p.Add(a, v(u(g))+40)) = aC
	goto c
ad:
	aC = 2
	goto ae
V:
	F = Fn33182(m, E)
	a = m.M
	S = Fn33183(m, E)
	a = m.M
	if t&s != -1 {
		goto af
	}
	if F == 1 {
		aI = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aI
		*I(p.Add(a, v(u(h))+40)) = aI
		bY = 1
		*B(p.Add(a, v(u(h))+28)) = b(bY)
		goto d
	}
af:
	if s != 1 {
		goto h
	}
	if t != 1 {
		goto h
	}
	if F != -1 {
		goto h
	}
	ac = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = ac
	*B(p.Add(a, v(u(h))+28)) = b(ac)
	if S == -1 {
		goto ag
	}
	aJ = 3
ah:
	*I(p.Add(a, v(u(h))+40)) = aJ
	goto d
h:
	if s != t {
		goto m
	}
	if s != F {
		goto m
	}
	T = base.B2i32(F == 1) ^ base.B2i32(S != 0)
	if S*s != -1 {
		U = T
		goto n
	}
	bZ = Fn33184(m, E)
	a = m.M
	b0 = Fn33185(m, E)
	a = m.M
	if bZ*b0 != 1 {
		U = T
		goto n
	}
	b1 = Fn33186(m, E)
	a = m.M
	if b1*S == -1 {
		goto ai
	}
	aK = T
aj:
	U = aK
n:
	aL = c + 48
	aM = 104
	ad = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+U*aM)), 0, 4))) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+(U^ad)*aM)), 0, 4))) = 2
	goto d
ag:
	aJ = ac
	goto ah
m:
	if t != 0 {
		goto ak
	}
	if s != F {
		goto al
	}
	Fn33187(m, l1, l0, l3, 1, 2, h)
	a = m.M
	goto d
ai:
	aK = T ^ 1
	goto aj
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 8
	goto d
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = 3
	aN = 1
	if F == aN {
		goto am
	}
	aO = aN
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aO
	goto d
am:
	aO = 2
	goto an
f:
	be = 8
	n = c + be
	bf = 56
	aj = e + bf
	W = e + be
	bg = Fn32972(m, aj)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 6
	ak = 24
	bh = aj + bg*ak
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(bh+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 8))) = cG
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(bh+16)), 0, 8)))
	*J(p.Add(a, v(u(n))+8)) = cH
	L = aj + bg*bf
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(L+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cJ
	br = 88
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(L+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+br)), 0, 8))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 8))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(L+br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cM
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(L+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cN
	o = Fn33190(m, W)
	a = m.M
	O = Fn33191(m, W)
	a = m.M
	bi = Fn33176(m, W)
	a = m.M
	if O != bi {
		goto o
	}
	cj = Fn33197(m, W)
	a = m.M
	if cj*o != -1 {
		goto ao
	}
	X = 1
	ck = base.B2i32(o == X)
	if o == X {
		goto ap
	}
	bj = X
aq:
	*I(p.Add(a, v(u(n))+144)) = bj
	if o == X {
		goto ar
	}
	bk = 2
as:
	*I(p.Add(a, v(u(n))+40)) = bk
i:
	if w != 99 {
		goto at
	}
	*I(p.Add(a, v(u(c))+32)) = 5
at:
	Fn33158(m, l5, c+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	l = l5
	goto a
x:
	ci = i(*B(p.Add(a, v(u(e))+225)))
	if ci != 0 {
		l = l5
		goto a
	}
	goto f
t:
	if w != 101 {
		l = l5
		goto a
	}
	if aV&1 == 0 {
		goto f
	}
	l = l5
	goto a
u:
	bd = 8
	Fn33167(m, l0, l1, c+bd, c+540, e, e+bd)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ch = *I(p.Add(a, v(u(c))+540))
	l = ch
	goto a
v:
	aY = l1
	goto w
y:
	a8 = a6
	goto z
A:
	a9 = 2
	goto B
C:
	ba = a9
	goto D
E:
	bb = 1
	goto F
G:
	bc = bb
	goto H
I:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = cc
	goto J
K:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ai = ce
	bD = bz
	bE = bB
	goto L
o:
	if bi*O == -1 {
		goto au
	}
	cl = base.B2i32(o == -1)
	if o == -1 {
		goto av
	}
	bm = 2
aw:
	*I(p.Add(a, v(u(n))+144)) = bm
	if o == -1 {
		goto ax
	}
	bn = 1
ay:
	*I(p.Add(a, v(u(n))+40)) = bn
	goto i
ao:
	if o != 0 {
		goto o
	}
	bl = 2
	Fn33180(m, l0, l1, l3, bl, bl, n)
	a = m.M
	goto i
ap:
	bj = 2
	goto aq
ar:
	bk = 1
	goto as
au:
	cm = base.B2i32(O == -1)
	if O == -1 {
		goto az
	}
	bo = 2
aA:
	*I(p.Add(a, v(u(n))+144)) = bo
	if O == -1 {
		goto aB
	}
	bp = 1
aC:
	*I(p.Add(a, v(u(n))+40)) = bp
	goto i
av:
	bm = 1
	goto aw
ax:
	bn = 2
	goto ay
az:
	bo = 1
	goto aA
aB:
	bp = 2
	goto aC
}
func Fn33243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bH, c, e, bI, w, f, am, Y, an, bJ, bK, bL, bM, Z, ao, ap i
	var bN, x, bO, bP, aq, y, ar, bQ, as, g, z, q, r, at, au, av i
	var A, P, aw, bR, aa, ax, Q, bS, bT, bU, ay, R, az, aA, ab, aB i
	var aC, bV, bW, aD, C, aE, bX, h, E, s, t, aF, aG, aH, F, S i
	var aI, bY, ac, aJ, T, bZ, b0, b1, aK, U, aL, aM, ad, aN, aO, b2 i
	var V, ae, aP, aQ, aR, af, aS, b3, aT, aU, b4, aV, b5, G, aW, b6 i
	var H, b7, aX, b8, aY, aZ, b9, ag, a0, k, a1, a2, a3, K, a4, a5 i
	var a6, a7, a8, N, ca, a9, ba, bb, bc, cb, cc, ah, cd, ce, ai, cf i
	var bd, cg, ch, ci, be, n, bf, aj, W, bg, bh, L, o, O, bi, cj i
	var X, ck, bj, bk, bl, cl, bm, bn, cm, bo, bp, cn, l, bq, ak, br i
	var al, bs i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, bt, cQ, cR, bu, cS, cT, bv, cU, cV, bw, cW, cX, bx, cY d
	var cZ, by, bz, c0, bA, bB, c1, bC, c2, c3, bD, bE, c4, bF, c5, bG d
	_, _, _, _ = ca, ck, cl, cm
	bH = m.G0
	c = bH - 544
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = l5
	e = Fn33244(m, c+256, l0, l1, l3, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 1))))
	if w == 100 {
		l = l5
		goto a
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = co
	*I(p.Add(a, v(u(c))+8)) = 10841392
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = cp
	base.MemoryCopy(m, c+32, l2+24, i(224))
	f = e + 224
	switch w + -105 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	switch w + -115 {
	case 0:
		goto s
	case 1:
		goto e
	default:
	}
q:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if w != 99 {
		goto t
	}
	if aV&1 != 0 {
		goto u
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	if b5 == 0 {
		goto f
	}
	G = e + 56
	aW = 0
	b6 = m.G0
	H = b6 - 16
	m.G0 = H
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aX = *I(p.Add(a, v(u(f))+36))
	if b7*aX != -1 {
		ag = aW
		goto j
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if b8 != 2 {
		ag = aW
		goto j
	}
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	if aX == 1 {
		goto v
	}
	aY = l0
w:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	bx = base.F64_sub(cW, cX)
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	by = base.F64_sub(cY, cZ)
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_add(base.F64_mul(bx, bx), base.F64_mul(by, by))
	*J(p.Add(a, u(H))) = 0
	b9 = Fn29370(m, H+8, H)
	a = m.M
	ag = b9
j:
	m.G0 = H + 16
	if ag != 0 {
		goto x
	}
	a0 = 8
	k = c + a0
	a1 = e + a0
	a2 = Fn32972(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 5
	al = 24
	a3 = G + a2*al
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(a3+al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(a3+16)), 0, 8)))
	*J(p.Add(a, v(u(k))+8)) = cz
	bs = 88
	K = G + a2*56
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bs)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(K+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(K+bs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cD
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 8))) = cE
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(K+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cF
	a4 = 1
	a5 = *I(p.Add(a, v(u(f))+36))
	a6 = Fn33264(m, a1)
	a = m.M
	a7 = Fn33257(m, a1)
	a = m.M
	if a5 == a4 {
		goto y
	}
	a8 = a7
z:
	N = a5 * a8
	ca = base.B2i32(N == 1)
	if N == 1 {
		goto A
	}
	a9 = a4
B:
	if N != 0 {
		goto C
	}
	ba = 4
D:
	*I(p.Add(a, v(u(k))+144)) = ba
	if N == 1 {
		goto E
	}
	bb = 2
F:
	if N != 0 {
		goto G
	}
	bc = 4
H:
	*I(p.Add(a, v(u(k))+40)) = bc
	if a6 != 0 {
		goto I
	}
	cb = Fn32953(m, l0)
	a = m.M
	ah = cb
J:
	bz = *D(p.Add(a, v(u(k))+8))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	bA = base.F64_sub(bz, c0)
	bB = *D(p.Add(a, v(u(k))+16))
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	bC = base.F64_sub(bB, c1)
	*D(p.Add(a, v(u(k))+88)) = base.F64_add(base.F64_mul(bA, bA), base.F64_mul(bC, bC))
	if a7 != 0 {
		goto K
	}
	cd = Fn32953(m, l1)
	a = m.M
	c2 = *D(p.Add(a, v(u(k))+16))
	c3 = *D(p.Add(a, v(u(k))+8))
	ai = cd
	bD = c3
	bE = c2
L:
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	bF = base.F64_sub(bD, c4)
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	bG = base.F64_sub(bE, c5)
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 8))) = base.F64_add(base.F64_mul(bF, bF), base.F64_mul(bG, bG))
	Fn33158(m, l5, c+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	l = l5
a:
	m.G0 = c + 544
	return l
b:
	return 0
e:
	aT = 8
	aU = c + aT
	Fn33248(m, l0, l1, aU, e+56, f, e+aT, l3)
	a = m.M
	Fn33158(m, l5, aU)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	l = l5
	goto a
p:
	V = c + 8
	ae = e + 56
	aP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4))) = aP
	bq = 80
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(e+bq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*J(p.Add(a, v(u(V))+8)) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bq)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(e+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 168, 8))) = cx
	aQ = c + 48
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	af = 1
	aS = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR != af)*aS)), 0, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR == af)*aS)), 0, 4))) = aP
	Fn33158(m, l5, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	l = l5
	goto a
r:
	x = e + 56
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if bO != 1 {
		goto M
	}
	bP = m.G0
	aq = 16
	y = bP - aq
	m.G0 = y
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	bt = base.F64_sub(cO, cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	bu = base.F64_sub(cQ, cR)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_add(base.F64_mul(bt, bt), base.F64_mul(bu, bu))
	*J(p.Add(a, u(y))) = 0
	bQ = Fn29370(m, y+8, y)
	a = m.M
	m.G0 = y + aq
	if bQ != 0 {
		goto e
	}
	as = 8
	g = c + as
	z = e + as
	Fn33175(m, g, 4, x, f)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	r = Fn33256(m, z)
	a = m.M
	if q != 0-r {
		goto N
	}
	at = c + 48
	au = -1
	av = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r == au)*av)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r != au)*av)), 0, 4))) = 1
c:
	Fn33158(m, l5, c+8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	l = l5
	goto a
s:
	am = 8
	Y = c + am
	an = e + am
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bJ != -1 {
		goto O
	}
	bK = Fn33254(m, an)
	a = m.M
	Z = base.B2i32(bK == -1)
P:
	if Z != 0 {
		goto Q
	}
	ao = 1
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4))) = ao
	if Z != 0 {
		goto S
	}
	ap = 2
T:
	*I(p.Add(a, v(u(Y))+40)) = ap
U:
	Fn33175(m, Y, 7, e+56, f)
	a = m.M
	Fn33158(m, l5, c+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	l = l5
	goto a
O:
	bL = *I(p.Add(a, v(u(f))+4))
	if bL != -1 {
		goto U
	}
	bM = Fn33255(m, an)
	a = m.M
	Z = base.B2i32(bM == 1)
	goto P
Q:
	ao = 2
	goto R
S:
	ap = 1
	goto T
M:
	bW = m.G0
	aD = 16
	C = bW - aD
	m.G0 = C
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	bv = base.F64_sub(cS, cT)
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	bw = base.F64_sub(cU, cV)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_add(base.F64_mul(bv, bv), base.F64_mul(bw, bw))
	*J(p.Add(a, u(C))) = 0
	bX = Fn29370(m, C+8, C)
	a = m.M
	m.G0 = C + aD
	if bX != 0 {
		goto e
	}
	h = c + 8
	E = e + 32
	Fn33175(m, h, 4, x, f)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = Fn33256(m, E)
	a = m.M
	if s != 0-t {
		goto V
	}
	aF = c + 48
	aG = -1
	aH = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t != aG)*aH)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t == aG)*aH)), 0, 4))) = 1
d:
	Fn33158(m, l5, c+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	l = l5
	goto a
N:
	A = Fn33257(m, z)
	a = m.M
	P = Fn33258(m, z)
	a = m.M
	if r&q != -1 {
		goto W
	}
	if A == 1 {
		aw = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = aw
		*I(p.Add(a, v(u(g))+40)) = aw
		bR = 1
		*B(p.Add(a, v(u(g))+28)) = b(bR)
		goto c
	}
W:
	if q != 1 {
		goto g
	}
	if r != 1 {
		goto g
	}
	if A != -1 {
		goto g
	}
	aa = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aa
	*B(p.Add(a, v(u(g))+28)) = b(aa)
	if P == -1 {
		goto X
	}
	ax = 3
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = ax
	goto c
g:
	if q != r {
		goto k
	}
	if q != A {
		goto k
	}
	Q = base.B2i32(A == 1) ^ base.B2i32(P == 0)
	if P*q != -1 {
		R = Q
		goto l
	}
	bS = Fn33254(m, z)
	a = m.M
	bT = Fn33259(m, z)
	a = m.M
	if bS*bT != 1 {
		R = Q
		goto l
	}
	bU = Fn33255(m, z)
	a = m.M
	if bU*P == -1 {
		goto Z
	}
	ay = Q
aa:
	R = ay
l:
	az = c + 48
	aA = 104
	ab = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(az+R*aA)), 0, 4))) = ab
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(az+(R^ab)*aA)), 0, 4))) = 2
	goto c
X:
	ax = aa
	goto Y
k:
	if r != 0 {
		goto ab
	}
	if q != A {
		goto ac
	}
	Fn33260(m, l0, l1, l3, 1, 2, g)
	a = m.M
	goto c
Z:
	ay = Q ^ 1
	goto aa
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = 8
	goto c
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = 3
	aB = 1
	if A == aB {
		goto ad
	}
	aC = aB
ae:
	*I(p.Add(a, v(u(g))+40)) = aC
	goto c
ad:
	aC = 2
	goto ae
V:
	F = Fn33257(m, E)
	a = m.M
	S = Fn33258(m, E)
	a = m.M
	if t&s != -1 {
		goto af
	}
	if F == 1 {
		aI = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aI
		*I(p.Add(a, v(u(h))+40)) = aI
		bY = 1
		*B(p.Add(a, v(u(h))+28)) = b(bY)
		goto d
	}
af:
	if s != 1 {
		goto h
	}
	if t != 1 {
		goto h
	}
	if F != -1 {
		goto h
	}
	ac = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = ac
	*B(p.Add(a, v(u(h))+28)) = b(ac)
	if S == -1 {
		goto ag
	}
	aJ = 3
ah:
	*I(p.Add(a, v(u(h))+40)) = aJ
	goto d
h:
	if s != t {
		goto m
	}
	if s != F {
		goto m
	}
	T = base.B2i32(F == 1) ^ base.B2i32(S != 0)
	if S*s != -1 {
		U = T
		goto n
	}
	bZ = Fn33254(m, E)
	a = m.M
	b0 = Fn33259(m, E)
	a = m.M
	if bZ*b0 != 1 {
		U = T
		goto n
	}
	b1 = Fn33255(m, E)
	a = m.M
	if b1*S == -1 {
		goto ai
	}
	aK = T
aj:
	U = aK
n:
	aL = c + 48
	aM = 104
	ad = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+U*aM)), 0, 4))) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+(U^ad)*aM)), 0, 4))) = 2
	goto d
ag:
	aJ = ac
	goto ah
m:
	if t != 0 {
		goto ak
	}
	if s != F {
		goto al
	}
	Fn33261(m, l1, l0, l3, 1, 2, h)
	a = m.M
	goto d
ai:
	aK = T ^ 1
	goto aj
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 8
	goto d
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = 3
	aN = 1
	if F == aN {
		goto am
	}
	aO = aN
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aO
	goto d
am:
	aO = 2
	goto an
f:
	be = 8
	n = c + be
	bf = 56
	aj = e + bf
	W = e + be
	bg = Fn32972(m, aj)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 6
	ak = 24
	bh = aj + bg*ak
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(bh+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 8))) = cG
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(bh+16)), 0, 8)))
	*J(p.Add(a, v(u(n))+8)) = cH
	L = aj + bg*bf
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(L+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cJ
	br = 88
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(L+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+br)), 0, 8))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 8))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(L+br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cM
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(L+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cN
	o = Fn33263(m, W)
	a = m.M
	O = Fn33264(m, W)
	a = m.M
	bi = Fn33256(m, W)
	a = m.M
	if O != bi {
		goto o
	}
	cj = Fn33267(m, W)
	a = m.M
	if cj*o != -1 {
		goto ao
	}
	X = 1
	ck = base.B2i32(o == X)
	if o == X {
		goto ap
	}
	bj = X
aq:
	*I(p.Add(a, v(u(n))+144)) = bj
	if o == X {
		goto ar
	}
	bk = 2
as:
	*I(p.Add(a, v(u(n))+40)) = bk
i:
	if w != 99 {
		goto at
	}
	*I(p.Add(a, v(u(c))+32)) = 5
at:
	Fn33158(m, l5, c+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	l = l5
	goto a
x:
	ci = i(*B(p.Add(a, v(u(e))+225)))
	if ci != 0 {
		l = l5
		goto a
	}
	goto f
t:
	if w != 101 {
		l = l5
		goto a
	}
	if aV&1 == 0 {
		goto f
	}
	l = l5
	goto a
u:
	bd = 8
	Fn33251(m, l0, l1, c+bd, c+540, e, e+bd)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ch = *I(p.Add(a, v(u(c))+540))
	l = ch
	goto a
v:
	aY = l1
	goto w
y:
	a8 = a6
	goto z
A:
	a9 = 2
	goto B
C:
	ba = a9
	goto D
E:
	bb = 1
	goto F
G:
	bc = bb
	goto H
I:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = cc
	goto J
K:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ai = ce
	bD = bz
	bE = bB
	goto L
o:
	if bi*O == -1 {
		goto au
	}
	cl = base.B2i32(o == -1)
	if o == -1 {
		goto av
	}
	bm = 2
aw:
	*I(p.Add(a, v(u(n))+144)) = bm
	if o == -1 {
		goto ax
	}
	bn = 1
ay:
	*I(p.Add(a, v(u(n))+40)) = bn
	goto i
ao:
	if o != 0 {
		goto o
	}
	bl = 2
	Fn33260(m, l0, l1, l3, bl, bl, n)
	a = m.M
	goto i
ap:
	bj = 2
	goto aq
ar:
	bk = 1
	goto as
au:
	cm = base.B2i32(O == -1)
	if O == -1 {
		goto az
	}
	bo = 2
aA:
	*I(p.Add(a, v(u(n))+144)) = bo
	if O == -1 {
		goto aB
	}
	bp = 1
aC:
	*I(p.Add(a, v(u(n))+40)) = bp
	goto i
av:
	bm = 1
	goto aw
ax:
	bn = 2
	goto ay
az:
	bo = 1
	goto aA
aB:
	bp = 2
	goto aC
}
func Fn33288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bH, c, e, bI, w, f, am, Y, an, bJ, bK, bL, bM, Z, ao, ap i
	var bN, x, bO, bP, aq, y, ar, bQ, as, g, z, q, r, at, au, av i
	var A, P, aw, bR, aa, ax, Q, bS, bT, bU, ay, R, az, aA, ab, aB i
	var aC, bV, bW, aD, C, aE, bX, h, E, s, t, aF, aG, aH, F, S i
	var aI, bY, ac, aJ, T, bZ, b0, b1, aK, U, aL, aM, ad, aN, aO, b2 i
	var V, ae, aP, aQ, aR, af, aS, b3, aT, aU, b4, aV, b5, G, aW, b6 i
	var H, b7, aX, b8, aY, aZ, b9, ag, a0, k, a1, a2, a3, K, a4, a5 i
	var a6, a7, a8, N, ca, a9, ba, bb, bc, cb, cc, ah, cd, ce, ai, cf i
	var bd, cg, ch, ci, be, n, bf, aj, W, bg, bh, L, o, O, bi, cj i
	var X, ck, bj, bk, bl, cl, bm, bn, cm, bo, bp, cn, l, bq, ak, br i
	var al, bs i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, bt, cQ, cR, bu, cS, cT, bv, cU, cV, bw, cW, cX, bx, cY d
	var cZ, by, bz, c0, bA, bB, c1, bC, c2, c3, bD, bE, c4, bF, c5, bG d
	_, _, _, _ = ca, ck, cl, cm
	bH = m.G0
	c = bH - 544
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = l5
	e = Fn33289(m, c+256, l0, l1, l3, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 1))))
	if w == 100 {
		l = l5
		goto a
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = co
	*I(p.Add(a, v(u(c))+8)) = 10841392
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = cp
	base.MemoryCopy(m, c+32, l2+24, i(224))
	f = e + 224
	switch w + -105 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	switch w + -115 {
	case 0:
		goto s
	case 1:
		goto e
	default:
	}
q:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if w != 99 {
		goto t
	}
	if aV&1 != 0 {
		goto u
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	if b5 == 0 {
		goto f
	}
	G = e + 56
	aW = 0
	b6 = m.G0
	H = b6 - 16
	m.G0 = H
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aX = *I(p.Add(a, v(u(f))+36))
	if b7*aX != -1 {
		ag = aW
		goto j
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if b8 != 2 {
		ag = aW
		goto j
	}
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	if aX == 1 {
		goto v
	}
	aY = l0
w:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	bx = base.F64_sub(cW, cX)
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	by = base.F64_sub(cY, cZ)
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_add(base.F64_mul(bx, bx), base.F64_mul(by, by))
	*J(p.Add(a, u(H))) = 0
	b9 = Fn29370(m, H+8, H)
	a = m.M
	ag = b9
j:
	m.G0 = H + 16
	if ag != 0 {
		goto x
	}
	a0 = 8
	k = c + a0
	a1 = e + a0
	a2 = Fn32972(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 5
	al = 24
	a3 = G + a2*al
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(a3+al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(a3+16)), 0, 8)))
	*J(p.Add(a, v(u(k))+8)) = cz
	bs = 88
	K = G + a2*56
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bs)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(K+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(K+bs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cD
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 8))) = cE
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(K+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cF
	a4 = 1
	a5 = *I(p.Add(a, v(u(f))+36))
	a6 = Fn33310(m, a1)
	a = m.M
	a7 = Fn33302(m, a1)
	a = m.M
	if a5 == a4 {
		goto y
	}
	a8 = a7
z:
	N = a5 * a8
	ca = base.B2i32(N == 1)
	if N == 1 {
		goto A
	}
	a9 = a4
B:
	if N != 0 {
		goto C
	}
	ba = 4
D:
	*I(p.Add(a, v(u(k))+144)) = ba
	if N == 1 {
		goto E
	}
	bb = 2
F:
	if N != 0 {
		goto G
	}
	bc = 4
H:
	*I(p.Add(a, v(u(k))+40)) = bc
	if a6 != 0 {
		goto I
	}
	cb = Fn33194(m, l0)
	a = m.M
	ah = cb
J:
	bz = *D(p.Add(a, v(u(k))+8))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	bA = base.F64_sub(bz, c0)
	bB = *D(p.Add(a, v(u(k))+16))
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	bC = base.F64_sub(bB, c1)
	*D(p.Add(a, v(u(k))+88)) = base.F64_add(base.F64_mul(bA, bA), base.F64_mul(bC, bC))
	if a7 != 0 {
		goto K
	}
	cd = Fn33194(m, l1)
	a = m.M
	c2 = *D(p.Add(a, v(u(k))+16))
	c3 = *D(p.Add(a, v(u(k))+8))
	ai = cd
	bD = c3
	bE = c2
L:
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	bF = base.F64_sub(bD, c4)
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	bG = base.F64_sub(bE, c5)
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 8))) = base.F64_add(base.F64_mul(bF, bF), base.F64_mul(bG, bG))
	Fn33158(m, l5, c+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	l = l5
a:
	m.G0 = c + 544
	return l
b:
	return 0
e:
	aT = 8
	aU = c + aT
	Fn33293(m, l0, l1, aU, e+56, f, e+aT, l3)
	a = m.M
	Fn33158(m, l5, aU)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	l = l5
	goto a
p:
	V = c + 8
	ae = e + 56
	aP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4))) = aP
	bq = 80
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(e+bq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*J(p.Add(a, v(u(V))+8)) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bq)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(e+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 168, 8))) = cx
	aQ = c + 48
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	af = 1
	aS = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR != af)*aS)), 0, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR == af)*aS)), 0, 4))) = aP
	Fn33158(m, l5, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	l = l5
	goto a
r:
	x = e + 56
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if bO != 1 {
		goto M
	}
	bP = m.G0
	aq = 16
	y = bP - aq
	m.G0 = y
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	bt = base.F64_sub(cO, cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	bu = base.F64_sub(cQ, cR)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_add(base.F64_mul(bt, bt), base.F64_mul(bu, bu))
	*J(p.Add(a, u(y))) = 0
	bQ = Fn29370(m, y+8, y)
	a = m.M
	m.G0 = y + aq
	if bQ != 0 {
		goto e
	}
	as = 8
	g = c + as
	z = e + as
	Fn33175(m, g, 4, x, f)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	r = Fn33301(m, z)
	a = m.M
	if q != 0-r {
		goto N
	}
	at = c + 48
	au = -1
	av = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r == au)*av)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r != au)*av)), 0, 4))) = 1
c:
	Fn33158(m, l5, c+8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	l = l5
	goto a
s:
	am = 8
	Y = c + am
	an = e + am
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bJ != -1 {
		goto O
	}
	bK = Fn33299(m, an)
	a = m.M
	Z = base.B2i32(bK == -1)
P:
	if Z != 0 {
		goto Q
	}
	ao = 1
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4))) = ao
	if Z != 0 {
		goto S
	}
	ap = 2
T:
	*I(p.Add(a, v(u(Y))+40)) = ap
U:
	Fn33175(m, Y, 7, e+56, f)
	a = m.M
	Fn33158(m, l5, c+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	l = l5
	goto a
O:
	bL = *I(p.Add(a, v(u(f))+4))
	if bL != -1 {
		goto U
	}
	bM = Fn33300(m, an)
	a = m.M
	Z = base.B2i32(bM == 1)
	goto P
Q:
	ao = 2
	goto R
S:
	ap = 1
	goto T
M:
	bW = m.G0
	aD = 16
	C = bW - aD
	m.G0 = C
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	bv = base.F64_sub(cS, cT)
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	bw = base.F64_sub(cU, cV)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_add(base.F64_mul(bv, bv), base.F64_mul(bw, bw))
	*J(p.Add(a, u(C))) = 0
	bX = Fn29370(m, C+8, C)
	a = m.M
	m.G0 = C + aD
	if bX != 0 {
		goto e
	}
	h = c + 8
	E = e + 32
	Fn33175(m, h, 4, x, f)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = Fn33301(m, E)
	a = m.M
	if s != 0-t {
		goto V
	}
	aF = c + 48
	aG = -1
	aH = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t != aG)*aH)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t == aG)*aH)), 0, 4))) = 1
d:
	Fn33158(m, l5, c+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	l = l5
	goto a
N:
	A = Fn33302(m, z)
	a = m.M
	P = Fn33303(m, z)
	a = m.M
	if r&q != -1 {
		goto W
	}
	if A == 1 {
		aw = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = aw
		*I(p.Add(a, v(u(g))+40)) = aw
		bR = 1
		*B(p.Add(a, v(u(g))+28)) = b(bR)
		goto c
	}
W:
	if q != 1 {
		goto g
	}
	if r != 1 {
		goto g
	}
	if A != -1 {
		goto g
	}
	aa = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aa
	*B(p.Add(a, v(u(g))+28)) = b(aa)
	if P == -1 {
		goto X
	}
	ax = 3
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = ax
	goto c
g:
	if q != r {
		goto k
	}
	if q != A {
		goto k
	}
	Q = base.B2i32(A == 1) ^ base.B2i32(P == 0)
	if P*q != -1 {
		R = Q
		goto l
	}
	bS = Fn33299(m, z)
	a = m.M
	bT = Fn33304(m, z)
	a = m.M
	if bS*bT != 1 {
		R = Q
		goto l
	}
	bU = Fn33300(m, z)
	a = m.M
	if bU*P == -1 {
		goto Z
	}
	ay = Q
aa:
	R = ay
l:
	az = c + 48
	aA = 104
	ab = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(az+R*aA)), 0, 4))) = ab
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(az+(R^ab)*aA)), 0, 4))) = 2
	goto c
X:
	ax = aa
	goto Y
k:
	if r != 0 {
		goto ab
	}
	if q != A {
		goto ac
	}
	Fn33305(m, l0, l1, l3, 1, 2, g)
	a = m.M
	goto c
Z:
	ay = Q ^ 1
	goto aa
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = 8
	goto c
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = 3
	aB = 1
	if A == aB {
		goto ad
	}
	aC = aB
ae:
	*I(p.Add(a, v(u(g))+40)) = aC
	goto c
ad:
	aC = 2
	goto ae
V:
	F = Fn33302(m, E)
	a = m.M
	S = Fn33303(m, E)
	a = m.M
	if t&s != -1 {
		goto af
	}
	if F == 1 {
		aI = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aI
		*I(p.Add(a, v(u(h))+40)) = aI
		bY = 1
		*B(p.Add(a, v(u(h))+28)) = b(bY)
		goto d
	}
af:
	if s != 1 {
		goto h
	}
	if t != 1 {
		goto h
	}
	if F != -1 {
		goto h
	}
	ac = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = ac
	*B(p.Add(a, v(u(h))+28)) = b(ac)
	if S == -1 {
		goto ag
	}
	aJ = 3
ah:
	*I(p.Add(a, v(u(h))+40)) = aJ
	goto d
h:
	if s != t {
		goto m
	}
	if s != F {
		goto m
	}
	T = base.B2i32(F == 1) ^ base.B2i32(S != 0)
	if S*s != -1 {
		U = T
		goto n
	}
	bZ = Fn33299(m, E)
	a = m.M
	b0 = Fn33304(m, E)
	a = m.M
	if bZ*b0 != 1 {
		U = T
		goto n
	}
	b1 = Fn33300(m, E)
	a = m.M
	if b1*S == -1 {
		goto ai
	}
	aK = T
aj:
	U = aK
n:
	aL = c + 48
	aM = 104
	ad = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+U*aM)), 0, 4))) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+(U^ad)*aM)), 0, 4))) = 2
	goto d
ag:
	aJ = ac
	goto ah
m:
	if t != 0 {
		goto ak
	}
	if s != F {
		goto al
	}
	Fn33306(m, l1, l0, l3, 1, 2, h)
	a = m.M
	goto d
ai:
	aK = T ^ 1
	goto aj
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 8
	goto d
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = 3
	aN = 1
	if F == aN {
		goto am
	}
	aO = aN
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aO
	goto d
am:
	aO = 2
	goto an
f:
	be = 8
	n = c + be
	bf = 56
	aj = e + bf
	W = e + be
	bg = Fn32972(m, aj)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 6
	ak = 24
	bh = aj + bg*ak
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(bh+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 8))) = cG
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(bh+16)), 0, 8)))
	*J(p.Add(a, v(u(n))+8)) = cH
	L = aj + bg*bf
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(L+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cJ
	br = 88
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(L+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+br)), 0, 8))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 8))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(L+br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cM
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(L+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cN
	o = Fn33309(m, W)
	a = m.M
	O = Fn33310(m, W)
	a = m.M
	bi = Fn33301(m, W)
	a = m.M
	if O != bi {
		goto o
	}
	cj = Fn33313(m, W)
	a = m.M
	if cj*o != -1 {
		goto ao
	}
	X = 1
	ck = base.B2i32(o == X)
	if o == X {
		goto ap
	}
	bj = X
aq:
	*I(p.Add(a, v(u(n))+144)) = bj
	if o == X {
		goto ar
	}
	bk = 2
as:
	*I(p.Add(a, v(u(n))+40)) = bk
i:
	if w != 99 {
		goto at
	}
	*I(p.Add(a, v(u(c))+32)) = 5
at:
	Fn33158(m, l5, c+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	l = l5
	goto a
x:
	ci = i(*B(p.Add(a, v(u(e))+225)))
	if ci != 0 {
		l = l5
		goto a
	}
	goto f
t:
	if w != 101 {
		l = l5
		goto a
	}
	if aV&1 == 0 {
		goto f
	}
	l = l5
	goto a
u:
	bd = 8
	Fn33296(m, l0, l1, c+bd, c+540, e, e+bd)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ch = *I(p.Add(a, v(u(c))+540))
	l = ch
	goto a
v:
	aY = l1
	goto w
y:
	a8 = a6
	goto z
A:
	a9 = 2
	goto B
C:
	ba = a9
	goto D
E:
	bb = 1
	goto F
G:
	bc = bb
	goto H
I:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = cc
	goto J
K:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ai = ce
	bD = bz
	bE = bB
	goto L
o:
	if bi*O == -1 {
		goto au
	}
	cl = base.B2i32(o == -1)
	if o == -1 {
		goto av
	}
	bm = 2
aw:
	*I(p.Add(a, v(u(n))+144)) = bm
	if o == -1 {
		goto ax
	}
	bn = 1
ay:
	*I(p.Add(a, v(u(n))+40)) = bn
	goto i
ao:
	if o != 0 {
		goto o
	}
	bl = 2
	Fn33305(m, l0, l1, l3, bl, bl, n)
	a = m.M
	goto i
ap:
	bj = 2
	goto aq
ar:
	bk = 1
	goto as
au:
	cm = base.B2i32(O == -1)
	if O == -1 {
		goto az
	}
	bo = 2
aA:
	*I(p.Add(a, v(u(n))+144)) = bo
	if O == -1 {
		goto aB
	}
	bp = 1
aC:
	*I(p.Add(a, v(u(n))+40)) = bp
	goto i
av:
	bm = 1
	goto aw
ax:
	bn = 2
	goto ay
az:
	bo = 1
	goto aA
aB:
	bp = 2
	goto aC
}
func Fn33879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn33926(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn34391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn34453(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn34415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bH, c, e, bI, w, f, am, Y, an, bJ, bK, bL, bM, Z, ao, ap i
	var bN, x, bO, bP, aq, y, ar, bQ, as, g, z, q, r, at, au, av i
	var A, P, aw, bR, aa, ax, Q, bS, bT, bU, ay, R, az, aA, ab, aB i
	var aC, bV, bW, aD, C, aE, bX, h, E, s, t, aF, aG, aH, F, S i
	var aI, bY, ac, aJ, T, bZ, b0, b1, aK, U, aL, aM, ad, aN, aO, b2 i
	var V, ae, aP, aQ, aR, af, aS, b3, aT, aU, b4, aV, b5, G, aW, b6 i
	var H, b7, aX, b8, aY, aZ, b9, ag, a0, k, a1, a2, a3, K, a4, a5 i
	var a6, a7, a8, N, ca, a9, ba, bb, bc, cb, cc, ah, cd, ce, ai, cf i
	var bd, cg, ch, ci, be, n, bf, aj, W, bg, bh, L, o, O, bi, cj i
	var X, ck, bj, bk, bl, cl, bm, bn, cm, bo, bp, cn, l, bq, ak, br i
	var al, bs i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, bt, cQ, cR, bu, cS, cT, bv, cU, cV, bw, cW, cX, bx, cY d
	var cZ, by, bz, c0, bA, bB, c1, bC, c2, c3, bD, bE, c4, bF, c5, bG d
	_, _, _, _ = ca, ck, cl, cm
	bH = m.G0
	c = bH - 544
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = l5
	e = Fn34416(m, c+256, l0, l1, l3, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 1))))
	if w == 100 {
		l = l5
		goto a
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = co
	*I(p.Add(a, v(u(c))+8)) = 10841392
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = cp
	base.MemoryCopy(m, c+32, l2+24, i(224))
	f = e + 224
	switch w + -105 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	switch w + -115 {
	case 0:
		goto s
	case 1:
		goto e
	default:
	}
q:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if w != 99 {
		goto t
	}
	if aV&1 != 0 {
		goto u
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	if b5 == 0 {
		goto f
	}
	G = e + 56
	aW = 0
	b6 = m.G0
	H = b6 - 16
	m.G0 = H
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aX = *I(p.Add(a, v(u(f))+36))
	if b7*aX != -1 {
		ag = aW
		goto j
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if b8 != 2 {
		ag = aW
		goto j
	}
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	if aX == 1 {
		goto v
	}
	aY = l0
w:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	bx = base.F64_sub(cW, cX)
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	by = base.F64_sub(cY, cZ)
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_add(base.F64_mul(bx, bx), base.F64_mul(by, by))
	*J(p.Add(a, u(H))) = 0
	b9 = Fn29370(m, H+8, H)
	a = m.M
	ag = b9
j:
	m.G0 = H + 16
	if ag != 0 {
		goto x
	}
	a0 = 8
	k = c + a0
	a1 = e + a0
	a2 = Fn32972(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 5
	al = 24
	a3 = G + a2*al
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(a3+al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(a3+16)), 0, 8)))
	*J(p.Add(a, v(u(k))+8)) = cz
	bs = 88
	K = G + a2*56
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bs)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(K+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(K+bs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cD
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 8))) = cE
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(K+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cF
	a4 = 1
	a5 = *I(p.Add(a, v(u(f))+36))
	a6 = Fn34431(m, a1)
	a = m.M
	a7 = Fn33182(m, a1)
	a = m.M
	if a5 == a4 {
		goto y
	}
	a8 = a7
z:
	N = a5 * a8
	ca = base.B2i32(N == 1)
	if N == 1 {
		goto A
	}
	a9 = a4
B:
	if N != 0 {
		goto C
	}
	ba = 4
D:
	*I(p.Add(a, v(u(k))+144)) = ba
	if N == 1 {
		goto E
	}
	bb = 2
F:
	if N != 0 {
		goto G
	}
	bc = 4
H:
	*I(p.Add(a, v(u(k))+40)) = bc
	if a6 != 0 {
		goto I
	}
	cb = Fn33194(m, l0)
	a = m.M
	ah = cb
J:
	bz = *D(p.Add(a, v(u(k))+8))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	bA = base.F64_sub(bz, c0)
	bB = *D(p.Add(a, v(u(k))+16))
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	bC = base.F64_sub(bB, c1)
	*D(p.Add(a, v(u(k))+88)) = base.F64_add(base.F64_mul(bA, bA), base.F64_mul(bC, bC))
	if a7 != 0 {
		goto K
	}
	cd = Fn32953(m, l1)
	a = m.M
	c2 = *D(p.Add(a, v(u(k))+16))
	c3 = *D(p.Add(a, v(u(k))+8))
	ai = cd
	bD = c3
	bE = c2
L:
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	bF = base.F64_sub(bD, c4)
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	bG = base.F64_sub(bE, c5)
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 8))) = base.F64_add(base.F64_mul(bF, bF), base.F64_mul(bG, bG))
	Fn33158(m, l5, c+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	l = l5
a:
	m.G0 = c + 544
	return l
b:
	return 0
e:
	aT = 8
	aU = c + aT
	Fn34420(m, l0, l1, aU, e+56, f, e+aT, l3)
	a = m.M
	Fn33158(m, l5, aU)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	l = l5
	goto a
p:
	V = c + 8
	ae = e + 56
	aP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4))) = aP
	bq = 80
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(e+bq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*J(p.Add(a, v(u(V))+8)) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bq)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(e+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 168, 8))) = cx
	aQ = c + 48
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	af = 1
	aS = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR != af)*aS)), 0, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+base.B2i32(aR == af)*aS)), 0, 4))) = aP
	Fn33158(m, l5, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	l = l5
	goto a
r:
	x = e + 56
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if bO != 1 {
		goto M
	}
	bP = m.G0
	aq = 16
	y = bP - aq
	m.G0 = y
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	bt = base.F64_sub(cO, cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	bu = base.F64_sub(cQ, cR)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_add(base.F64_mul(bt, bt), base.F64_mul(bu, bu))
	*J(p.Add(a, u(y))) = 0
	bQ = Fn29370(m, y+8, y)
	a = m.M
	m.G0 = y + aq
	if bQ != 0 {
		goto e
	}
	as = 8
	g = c + as
	z = e + as
	Fn33175(m, g, 4, x, f)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	r = Fn33181(m, z)
	a = m.M
	if q != 0-r {
		goto N
	}
	at = c + 48
	au = -1
	av = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r == au)*av)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(r != au)*av)), 0, 4))) = 1
c:
	Fn33158(m, l5, c+8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	l = l5
	goto a
s:
	am = 8
	Y = c + am
	an = e + am
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bJ != -1 {
		goto O
	}
	bK = Fn33184(m, an)
	a = m.M
	Z = base.B2i32(bK == -1)
P:
	if Z != 0 {
		goto Q
	}
	ao = 1
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4))) = ao
	if Z != 0 {
		goto S
	}
	ap = 2
T:
	*I(p.Add(a, v(u(Y))+40)) = ap
U:
	Fn33175(m, Y, 7, e+56, f)
	a = m.M
	Fn33158(m, l5, c+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	l = l5
	goto a
O:
	bL = *I(p.Add(a, v(u(f))+4))
	if bL != -1 {
		goto U
	}
	bM = Fn33186(m, an)
	a = m.M
	Z = base.B2i32(bM == 1)
	goto P
Q:
	ao = 2
	goto R
S:
	ap = 1
	goto T
M:
	bW = m.G0
	aD = 16
	C = bW - aD
	m.G0 = C
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	bv = base.F64_sub(cS, cT)
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	bw = base.F64_sub(cU, cV)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_add(base.F64_mul(bv, bv), base.F64_mul(bw, bw))
	*J(p.Add(a, u(C))) = 0
	bX = Fn29370(m, C+8, C)
	a = m.M
	m.G0 = C + aD
	if bX != 0 {
		goto e
	}
	h = c + 8
	E = e + 32
	Fn33175(m, h, 4, x, f)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = Fn33176(m, E)
	a = m.M
	if s != 0-t {
		goto V
	}
	aF = c + 48
	aG = -1
	aH = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t != aG)*aH)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(t == aG)*aH)), 0, 4))) = 1
d:
	Fn33158(m, l5, c+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	l = l5
	goto a
N:
	A = Fn33182(m, z)
	a = m.M
	P = Fn33183(m, z)
	a = m.M
	if r&q != -1 {
		goto W
	}
	if A == 1 {
		aw = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = aw
		*I(p.Add(a, v(u(g))+40)) = aw
		bR = 1
		*B(p.Add(a, v(u(g))+28)) = b(bR)
		goto c
	}
W:
	if q != 1 {
		goto g
	}
	if r != 1 {
		goto g
	}
	if A != -1 {
		goto g
	}
	aa = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aa
	*B(p.Add(a, v(u(g))+28)) = b(aa)
	if P == -1 {
		goto X
	}
	ax = 3
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = ax
	goto c
g:
	if q != r {
		goto k
	}
	if q != A {
		goto k
	}
	Q = base.B2i32(A == 1) ^ base.B2i32(P == 0)
	if P*q != -1 {
		R = Q
		goto l
	}
	bS = Fn33184(m, z)
	a = m.M
	bT = Fn33185(m, z)
	a = m.M
	if bS*bT != 1 {
		R = Q
		goto l
	}
	bU = Fn33186(m, z)
	a = m.M
	if bU*P == -1 {
		goto Z
	}
	ay = Q
aa:
	R = ay
l:
	az = c + 48
	aA = 104
	ab = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(az+R*aA)), 0, 4))) = ab
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(az+(R^ab)*aA)), 0, 4))) = 2
	goto c
X:
	ax = aa
	goto Y
k:
	if r != 0 {
		goto ab
	}
	if q != A {
		goto ac
	}
	Fn34426(m, l0, l1, l3, 1, 2, g)
	a = m.M
	goto c
Z:
	ay = Q ^ 1
	goto aa
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = 8
	goto c
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = 3
	aB = 1
	if A == aB {
		goto ad
	}
	aC = aB
ae:
	*I(p.Add(a, v(u(g))+40)) = aC
	goto c
ad:
	aC = 2
	goto ae
V:
	F = Fn33177(m, E)
	a = m.M
	S = Fn33178(m, E)
	a = m.M
	if t&s != -1 {
		goto af
	}
	if F == 1 {
		aI = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aI
		*I(p.Add(a, v(u(h))+40)) = aI
		bY = 1
		*B(p.Add(a, v(u(h))+28)) = b(bY)
		goto d
	}
af:
	if s != 1 {
		goto h
	}
	if t != 1 {
		goto h
	}
	if F != -1 {
		goto h
	}
	ac = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = ac
	*B(p.Add(a, v(u(h))+28)) = b(ac)
	if S == -1 {
		goto ag
	}
	aJ = 3
ah:
	*I(p.Add(a, v(u(h))+40)) = aJ
	goto d
h:
	if s != t {
		goto m
	}
	if s != F {
		goto m
	}
	T = base.B2i32(F == 1) ^ base.B2i32(S != 0)
	if S*s != -1 {
		U = T
		goto n
	}
	bZ = Fn33173(m, E)
	a = m.M
	b0 = Fn33179(m, E)
	a = m.M
	if bZ*b0 != 1 {
		U = T
		goto n
	}
	b1 = Fn33174(m, E)
	a = m.M
	if b1*S == -1 {
		goto ai
	}
	aK = T
aj:
	U = aK
n:
	aL = c + 48
	aM = 104
	ad = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+U*aM)), 0, 4))) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+(U^ad)*aM)), 0, 4))) = 2
	goto d
ag:
	aJ = ac
	goto ah
m:
	if t != 0 {
		goto ak
	}
	if s != F {
		goto al
	}
	Fn34427(m, l1, l0, l3, 1, 2, h)
	a = m.M
	goto d
ai:
	aK = T ^ 1
	goto aj
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 8
	goto d
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = 3
	aN = 1
	if F == aN {
		goto am
	}
	aO = aN
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4))) = aO
	goto d
am:
	aO = 2
	goto an
f:
	be = 8
	n = c + be
	bf = 56
	aj = e + bf
	W = e + be
	bg = Fn32972(m, aj)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 6
	ak = 24
	bh = aj + bg*ak
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(bh+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 8))) = cG
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(bh+16)), 0, 8)))
	*J(p.Add(a, v(u(n))+8)) = cH
	L = aj + bg*bf
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(L+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cJ
	br = 88
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(L+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+br)), 0, 8))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 8))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(L+br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cM
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(L+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cN
	o = Fn34430(m, W)
	a = m.M
	O = Fn34431(m, W)
	a = m.M
	bi = Fn33181(m, W)
	a = m.M
	if O != bi {
		goto o
	}
	cj = Fn34434(m, W)
	a = m.M
	if cj*o != -1 {
		goto ao
	}
	X = 1
	ck = base.B2i32(o == X)
	if o == X {
		goto ap
	}
	bj = X
aq:
	*I(p.Add(a, v(u(n))+144)) = bj
	if o == X {
		goto ar
	}
	bk = 2
as:
	*I(p.Add(a, v(u(n))+40)) = bk
i:
	if w != 99 {
		goto at
	}
	*I(p.Add(a, v(u(c))+32)) = 5
at:
	Fn33158(m, l5, c+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	l = l5
	goto a
x:
	ci = i(*B(p.Add(a, v(u(e))+225)))
	if ci != 0 {
		l = l5
		goto a
	}
	goto f
t:
	if w != 101 {
		l = l5
		goto a
	}
	if aV&1 == 0 {
		goto f
	}
	l = l5
	goto a
u:
	bd = 8
	Fn34423(m, l0, l1, c+bd, c+540, e, e+bd)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ch = *I(p.Add(a, v(u(c))+540))
	l = ch
	goto a
v:
	aY = l1
	goto w
y:
	a8 = a6
	goto z
A:
	a9 = 2
	goto B
C:
	ba = a9
	goto D
E:
	bb = 1
	goto F
G:
	bc = bb
	goto H
I:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = cc
	goto J
K:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ai = ce
	bD = bz
	bE = bB
	goto L
o:
	if bi*O == -1 {
		goto au
	}
	cl = base.B2i32(o == -1)
	if o == -1 {
		goto av
	}
	bm = 2
aw:
	*I(p.Add(a, v(u(n))+144)) = bm
	if o == -1 {
		goto ax
	}
	bn = 1
ay:
	*I(p.Add(a, v(u(n))+40)) = bn
	goto i
ao:
	if o != 0 {
		goto o
	}
	bl = 2
	Fn34426(m, l0, l1, l3, bl, bl, n)
	a = m.M
	goto i
ap:
	bj = 2
	goto aq
ar:
	bk = 1
	goto as
au:
	cm = base.B2i32(O == -1)
	if O == -1 {
		goto az
	}
	bo = 2
aA:
	*I(p.Add(a, v(u(n))+144)) = bo
	if O == -1 {
		goto aB
	}
	bp = 1
aC:
	*I(p.Add(a, v(u(n))+40)) = bp
	goto i
av:
	bm = 1
	goto aw
ax:
	bn = 2
	goto ay
az:
	bo = 1
	goto aA
aB:
	bp = 2
	goto aC
}
func Fn34576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, am, c, A, C, D, E, F, an, ao, G, H, K, ap, aq, L i
	var N, ar, as, O, at, n, e, au, P, Q, R, S, av, aw, T, U i
	var V, ax, ay, W, X, az, aA, Y, aB, d, aC, Z, g, aa, o, aD i
	var q, h, aE, aF, ab, ac, ad, k, aG, aH, f, aI, aJ, aK, ae, aL i
	var aM, aN, aO, aP, aQ, af, aR, aS, aT, r, s, aU, t, aV, ag, ah i
	var aW, aX, l, aY, aZ, a0, a1, a2, a3, ai, aj, w, x, y, a4, ak i
	var a5, al, a6 i
	var a7, a8, a9 j
	_ = a0
	z = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	A = c + 40
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = z
	C = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = D + i(u(E)>>2)&1073741820
	an = *I(p.Add(a, v(u(l0))+8))
	if an != D {
		goto g
	}
	G = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = G
	*I(p.Add(a, u(C))) = F
	H = c + 16
	K = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(l0))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = ap + aq
	N = K + i(u(L)>>2)&1073741820
	ar = *I(p.Add(a, v(u(l0))+8))
	if ar != K {
		goto i
	}
	O = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	at = *I(p.Add(a, v(u(c))+28))
	n = z
	e = at
c:
	au = *I(p.Add(a, v(u(c))+20))
	if e != au {
		goto k
	}
	P = c + 24
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+16))
	S = Q + i(u(R)>>2)&1073741820
	av = *I(p.Add(a, v(u(l0))+8))
	if av != Q {
		goto l
	}
	T = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	*I(p.Add(a, u(P))) = S
	U = c + 16
	V = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, v(u(l0))+20))
	W = ax + ay
	X = V + i(u(W)>>2)&1073741820
	az = *I(p.Add(a, v(u(l0))+8))
	if az != V {
		goto n
	}
	Y = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = Y
	*I(p.Add(a, u(U))) = X
	aB = *I(p.Add(a, v(u(c))+28))
	d = aB
d:
	aC = *I(p.Add(a, v(u(c))+20))
	if d == aC {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 2 {
		r = d
		goto a
	}
	if Z == 7 {
		r = d
		goto a
	}
	g = 40
q:
	if g == 248 {
		goto r
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a7
	aa = c + 36
	o = c + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	q = c + 40
	h = Fn31337(m, aa, o, aD, q)
	a = m.M
	if h == q {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, v(u(h))+16))
	if ab == ac {
		goto t
	}
	ad = base.B2i32(ab < ac)
u:
	if ad != 1 {
		k = h
		goto v
	}
s:
	k = q
v:
	if k == A {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	aH = *I(p.Add(a, v(u(k))+24))
	f = aH
w:
	if f == aG {
		goto e
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(ae)>>2)&1073741820)), 0, 4)))
	aM = Fn34601(m, d, aL+ae&15*248, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, u(f)))
	af = aP + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aO+i(u(af)>>2)&1073741820)), 0, 4)))
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+af&15*248)), 36, 1))) = b(aS)
x:
	f = f + 4
	goto w
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ao + E&15*248
	goto h
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = as + L&15*248
	goto j
b:
	a5 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = c + 36
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn31341(m, al, a6)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	return
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aX != 7 {
		ai = n
		aj = e
		goto f
	}
	l = 40
y:
	if l == 248 {
		goto z
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = a8
	aY = Fn31299(m, c+36, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn31300(m, aY, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	l = l + 104
	goto y
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = aw + R&15*248
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aA + W&15*248
	goto o
p:
	ah = c + 36
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31341(m, ah, aW)
	a = m.M
	m.G0 = c + 48
	return
a:
	s = r + 248
	*I(p.Add(a, v(u(c))+28)) = s
	aU = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = aU + 1
	t = *I(p.Add(a, v(u(c))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-aV != 3968 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = t + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ag
	d = ag
	goto d
r:
	aT = *I(p.Add(a, v(u(c))+28))
	r = aT
	goto a
t:
	ad = base.B2i32(aE < aF)
	goto u
e:
	g = g + 104
	goto q
f:
	w = aj + 248
	*I(p.Add(a, v(u(c))+28)) = w
	x = ai + 1
	*I(p.Add(a, v(u(c))+32)) = x
	y = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if w-a4 != 3968 {
		n = x
		e = w
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = y + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+28)) = ak
	n = x
	e = ak
	goto c
z:
	a2 = *I(p.Add(a, v(u(c))+28))
	a3 = *I(p.Add(a, v(u(c))+32))
	ai = a3
	aj = a2
	goto f
}
func Fn38188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, d, e, b, n, C, j, s, D, f, t, E, o, k, q, F i
	var G, w, g, c, x, l, y, H, z, h, A, J, r i
	B = m.G0
	d = B - 336
	m.G0 = d
	base.MemoryCopy(m, d+64, l0, i(104))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	b = *I(p.Add(a, v(u(l0))+104))
	base.MemoryCopy(m, d+8, l0+112, i(56))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if b < n {
		goto i
	}
	if b != n {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if C <= e {
		goto b
	}
i:
	j = l0 + 276
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	if b < s {
		goto c
	}
	if b != s {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e < D {
		goto c
	}
k:
	j = j + 168
	goto j
d:
	if u(l1) <= u(o) {
		w = l1
		goto e
	}
	k = l1 + -232
	q = n
l:
	if b < q {
		goto m
	}
	if b != q {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+172)), 0, 4)))
	if F <= e {
		goto f
	}
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	k = k + -168
	q = G
	goto l
b:
	f = l0 + 276
n:
	if u(l1) <= u(f+-108) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if b < t {
		goto a
	}
	if b != t {
		goto o
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e < E {
		goto a
	}
o:
	f = f + 168
	goto n
c:
	o = j + -108
	goto d
a:
	o = f + -108
	goto d
e:
	g = w
	c = o
g:
	if u(g) <= u(c) {
		goto p
	}
	x = 168
	base.MemoryCopy(m, d+x, c, x)
	base.MemoryCopy(m, c, g, i(164))
	base.MemoryCopy(m, g, d+168, i(164))
	l = c + 276
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	if b < y {
		goto h
	}
	if b != y {
		goto r
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e < H {
		goto h
	}
r:
	l = l + 168
	goto q
f:
	w = k + 64
	goto e
p:
	r = c + -168
	if l0 == r {
		goto s
	}
	base.MemoryCopy(m, l0, r, i(164))
s:
	base.MemoryCopy(m, r, d+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-60)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 4))) = b
	base.MemoryCopy(m, c+-56, d+8, i(52))
	m.G0 = d + 336
	return c
h:
	z = l + -108
	h = g + -168
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if b < A {
		goto u
	}
	if b != A {
		g = h
		c = z
		goto g
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if J <= e {
		g = h
		c = z
		goto g
	}
u:
	h = h + -168
	goto t
}
func Fn38190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, s, w, aF, R, S, aG, aH, T, k, l, B, aI, t, aJ, U i
	var V, aK, aL, W, X, aM, aN, Y, Z, aO, aP, n, o, q, C, aQ i
	var h, aa, ab, aR, aS, ac, ad, aT, aU, ae, af, aV, aW, ag, ah, aX i
	var aY, b, d, aZ, e, x, ai, a0, a1, aj, a2, a3, ak, al, a4, a5 i
	var am, a6, a7, an, ao, a8, a9, ap, j, H, D, J, K, L, E, N i
	var A, aq, ba, ar, bb, O, F, P, G, as, at, bc, au, y, av, Q i
	var aw, c, f, bd, g, z, ax, be, bf, ay, bg, bh, az, aA, bi, bj i
	var aB, bk, bl, aC, aD, bm, bn, r i
	_ = aJ
	aE = m.G0
	s = aE - 224
	m.G0 = s
	w = 1
	aF = base.I32_div_s(l1-l0, i(168))
	switch aF {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	b = l0 + 168
	d = l0 + 336
	aZ = m.G0
	e = aZ - 176
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < ai {
		goto g
	}
	if x != ai {
		goto p
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a0 < a1 {
		goto g
	}
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if aj < x {
		goto q
	}
	if aj != x {
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a3 <= a2 {
		goto b
	}
q:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	ak = *I(p.Add(a, v(u(b))+104))
	al = *I(p.Add(a, v(u(l0))+104))
	if ak < al {
		goto r
	}
	if ak != al {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a5 <= a4 {
		goto b
	}
r:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
b:
	m.G0 = e + 176
	ap = 0
	H = l0 + 504
	J = d
	L = ap
	N = ap
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if aq <= A {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = ba
u:
	base.MemoryCopy(m, s+56, j, i(104))
	base.MemoryCopy(m, s, j+112, i(56))
	F = K
	P = D
v:
	G = l0 + F
	as = G + 336
	base.MemoryCopy(m, G+504, as, i(164))
	if F != -336 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(52))
	av = E + 1
	if av != 8 {
		Q = av
		goto f
	}
	r = base.B2i32(j+168 == l1)
a:
	m.G0 = s + 224
	return r
m:
	c = l0 + 168
	f = l1 + -168
	bd = m.G0
	g = bd - 176
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < ax {
		goto i
	}
	if z != ax {
		goto x
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if be < bf {
		goto i
	}
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay < z {
		goto y
	}
	if ay != z {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bh <= bg {
		goto c
	}
y:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	az = *I(p.Add(a, v(u(c))+104))
	aA = *I(p.Add(a, v(u(l0))+104))
	if az < aA {
		goto z
	}
	if az != aA {
		goto c
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bj <= bi {
		goto c
	}
z:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
c:
	m.G0 = g + 176
	r = w
	goto a
o:
	n = l0 + 168
	o = l0 + 336
	q = l0 + 504
	C = l1 + -168
	aQ = m.G0
	h = aQ - 176
	m.G0 = h
	Fn38183(m, l0, n, o, q, l2)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if aa < ab {
		goto A
	}
	if aa != ab {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aS <= aR {
		goto d
	}
A:
	base.MemoryCopy(m, h+8, q, i(168))
	base.MemoryCopy(m, q, C, i(164))
	base.MemoryCopy(m, C, h+8, i(164))
	ac = *I(p.Add(a, v(u(q))+104))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ac < ad {
		goto B
	}
	if ac != ad {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aU <= aT {
		goto d
	}
B:
	base.MemoryCopy(m, h+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, h+8, i(164))
	ae = *I(p.Add(a, v(u(o))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ae < af {
		goto C
	}
	if ae != af {
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aW <= aV {
		goto d
	}
C:
	base.MemoryCopy(m, h+8, n, i(168))
	base.MemoryCopy(m, n, o, i(164))
	base.MemoryCopy(m, o, h+8, i(164))
	ag = *I(p.Add(a, v(u(n))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag < ah {
		goto D
	}
	if ag != ah {
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aY <= aX {
		goto d
	}
D:
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, n, i(164))
	base.MemoryCopy(m, n, h+8, i(164))
d:
	m.G0 = h + 176
	r = w
	goto a
n:
	k = l0 + 168
	l = l0 + 336
	B = l1 + -168
	aI = m.G0
	t = aI - 176
	m.G0 = t
	aJ = Fn38182(m, l0, k, l, l2)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if U < V {
		goto E
	}
	if U != V {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aL <= aK {
		goto e
	}
E:
	base.MemoryCopy(m, t+8, l, i(168))
	base.MemoryCopy(m, l, B, i(164))
	base.MemoryCopy(m, B, t+8, i(164))
	W = *I(p.Add(a, v(u(l))+104))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if W < X {
		goto F
	}
	if W != X {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aN <= aM {
		goto e
	}
F:
	base.MemoryCopy(m, t+8, k, i(168))
	base.MemoryCopy(m, k, l, i(164))
	base.MemoryCopy(m, l, t+8, i(164))
	Y = *I(p.Add(a, v(u(k))+104))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Y < Z {
		goto G
	}
	if Y != Z {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aP <= aO {
		goto e
	}
G:
	base.MemoryCopy(m, t+8, l0, i(168))
	base.MemoryCopy(m, l0, k, i(164))
	base.MemoryCopy(m, k, t+8, i(164))
e:
	m.G0 = t + 176
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH <= aG {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+56, l0, i(168))
	T = l1 + -168
	base.MemoryCopy(m, l0, T, i(164))
	base.MemoryCopy(m, T, s+56, i(164))
	r = w
	goto a
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto I
	}
	if am != x {
		goto j
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a7 <= a6 {
		goto j
	}
I:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
j:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
	an = *I(p.Add(a, v(u(d))+104))
	ao = *I(p.Add(a, v(u(b))+104))
	if an < ao {
		goto J
	}
	if an != ao {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a9 <= a8 {
		goto b
	}
J:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
f:
	aw = 168
	H = j + aw
	J = j
	L = K + aw
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != aq {
		Q = E
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if bb <= ar {
		Q = E
		goto f
	}
	O = ar
	goto u
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G+272)), 0, 4)))
	if A < at {
		goto K
	}
	if A != at {
		y = as
		goto h
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(G+276)), 0, 4)))
	if !(O < bc) {
		y = P
		goto h
	}
K:
	au = -168
	F = F + au
	P = P + au
	goto v
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aB < z {
		goto L
	}
	if aB != z {
		goto k
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bl <= bk {
		goto k
	}
L:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
k:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
	aC = *I(p.Add(a, v(u(f))+104))
	aD = *I(p.Add(a, v(u(c))+104))
	if aC < aD {
		goto M
	}
	if aC != aD {
		goto c
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bn <= bm {
		goto c
	}
M:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
}
func Fn38490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, d, e, b, n, C, j, s, D, f, t, E, o, k, q, F i
	var G, w, g, c, x, l, y, H, z, h, A, J, r i
	B = m.G0
	d = B - 336
	m.G0 = d
	base.MemoryCopy(m, d+64, l0, i(104))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	b = *I(p.Add(a, v(u(l0))+104))
	base.MemoryCopy(m, d+8, l0+112, i(56))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if b < n {
		goto i
	}
	if b != n {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if C <= e {
		goto b
	}
i:
	j = l0 + 276
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	if b < s {
		goto c
	}
	if b != s {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e < D {
		goto c
	}
k:
	j = j + 168
	goto j
d:
	if u(l1) <= u(o) {
		w = l1
		goto e
	}
	k = l1 + -232
	q = n
l:
	if b < q {
		goto m
	}
	if b != q {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+172)), 0, 4)))
	if F <= e {
		goto f
	}
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	k = k + -168
	q = G
	goto l
b:
	f = l0 + 276
n:
	if u(l1) <= u(f+-108) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if b < t {
		goto a
	}
	if b != t {
		goto o
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e < E {
		goto a
	}
o:
	f = f + 168
	goto n
c:
	o = j + -108
	goto d
a:
	o = f + -108
	goto d
e:
	g = w
	c = o
g:
	if u(g) <= u(c) {
		goto p
	}
	x = 168
	base.MemoryCopy(m, d+x, c, x)
	base.MemoryCopy(m, c, g, i(164))
	base.MemoryCopy(m, g, d+168, i(164))
	l = c + 276
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	if b < y {
		goto h
	}
	if b != y {
		goto r
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e < H {
		goto h
	}
r:
	l = l + 168
	goto q
f:
	w = k + 64
	goto e
p:
	r = c + -168
	if l0 == r {
		goto s
	}
	base.MemoryCopy(m, l0, r, i(164))
s:
	base.MemoryCopy(m, r, d+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-60)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 4))) = b
	base.MemoryCopy(m, c+-56, d+8, i(52))
	m.G0 = d + 336
	return c
h:
	z = l + -108
	h = g + -168
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if b < A {
		goto u
	}
	if b != A {
		g = h
		c = z
		goto g
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if J <= e {
		g = h
		c = z
		goto g
	}
u:
	h = h + -168
	goto t
}
func Fn38492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, s, w, aF, R, S, aG, aH, T, k, l, B, aI, t, aJ, U i
	var V, aK, aL, W, X, aM, aN, Y, Z, aO, aP, n, o, q, C, aQ i
	var h, aa, ab, aR, aS, ac, ad, aT, aU, ae, af, aV, aW, ag, ah, aX i
	var aY, b, d, aZ, e, x, ai, a0, a1, aj, a2, a3, ak, al, a4, a5 i
	var am, a6, a7, an, ao, a8, a9, ap, j, H, D, J, K, L, E, N i
	var A, aq, ba, ar, bb, O, F, P, G, as, at, bc, au, y, av, Q i
	var aw, c, f, bd, g, z, ax, be, bf, ay, bg, bh, az, aA, bi, bj i
	var aB, bk, bl, aC, aD, bm, bn, r i
	_ = aJ
	aE = m.G0
	s = aE - 224
	m.G0 = s
	w = 1
	aF = base.I32_div_s(l1-l0, i(168))
	switch aF {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	b = l0 + 168
	d = l0 + 336
	aZ = m.G0
	e = aZ - 176
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < ai {
		goto g
	}
	if x != ai {
		goto p
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a0 < a1 {
		goto g
	}
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if aj < x {
		goto q
	}
	if aj != x {
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a3 <= a2 {
		goto b
	}
q:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	ak = *I(p.Add(a, v(u(b))+104))
	al = *I(p.Add(a, v(u(l0))+104))
	if ak < al {
		goto r
	}
	if ak != al {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a5 <= a4 {
		goto b
	}
r:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
b:
	m.G0 = e + 176
	ap = 0
	H = l0 + 504
	J = d
	L = ap
	N = ap
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if aq <= A {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = ba
u:
	base.MemoryCopy(m, s+56, j, i(104))
	base.MemoryCopy(m, s, j+112, i(56))
	F = K
	P = D
v:
	G = l0 + F
	as = G + 336
	base.MemoryCopy(m, G+504, as, i(164))
	if F != -336 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(52))
	av = E + 1
	if av != 8 {
		Q = av
		goto f
	}
	r = base.B2i32(j+168 == l1)
a:
	m.G0 = s + 224
	return r
m:
	c = l0 + 168
	f = l1 + -168
	bd = m.G0
	g = bd - 176
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < ax {
		goto i
	}
	if z != ax {
		goto x
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if be < bf {
		goto i
	}
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay < z {
		goto y
	}
	if ay != z {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bh <= bg {
		goto c
	}
y:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	az = *I(p.Add(a, v(u(c))+104))
	aA = *I(p.Add(a, v(u(l0))+104))
	if az < aA {
		goto z
	}
	if az != aA {
		goto c
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bj <= bi {
		goto c
	}
z:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
c:
	m.G0 = g + 176
	r = w
	goto a
o:
	n = l0 + 168
	o = l0 + 336
	q = l0 + 504
	C = l1 + -168
	aQ = m.G0
	h = aQ - 176
	m.G0 = h
	Fn38485(m, l0, n, o, q, l2)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if aa < ab {
		goto A
	}
	if aa != ab {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aS <= aR {
		goto d
	}
A:
	base.MemoryCopy(m, h+8, q, i(168))
	base.MemoryCopy(m, q, C, i(164))
	base.MemoryCopy(m, C, h+8, i(164))
	ac = *I(p.Add(a, v(u(q))+104))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ac < ad {
		goto B
	}
	if ac != ad {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aU <= aT {
		goto d
	}
B:
	base.MemoryCopy(m, h+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, h+8, i(164))
	ae = *I(p.Add(a, v(u(o))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ae < af {
		goto C
	}
	if ae != af {
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aW <= aV {
		goto d
	}
C:
	base.MemoryCopy(m, h+8, n, i(168))
	base.MemoryCopy(m, n, o, i(164))
	base.MemoryCopy(m, o, h+8, i(164))
	ag = *I(p.Add(a, v(u(n))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag < ah {
		goto D
	}
	if ag != ah {
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aY <= aX {
		goto d
	}
D:
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, n, i(164))
	base.MemoryCopy(m, n, h+8, i(164))
d:
	m.G0 = h + 176
	r = w
	goto a
n:
	k = l0 + 168
	l = l0 + 336
	B = l1 + -168
	aI = m.G0
	t = aI - 176
	m.G0 = t
	aJ = Fn38484(m, l0, k, l, l2)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if U < V {
		goto E
	}
	if U != V {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aL <= aK {
		goto e
	}
E:
	base.MemoryCopy(m, t+8, l, i(168))
	base.MemoryCopy(m, l, B, i(164))
	base.MemoryCopy(m, B, t+8, i(164))
	W = *I(p.Add(a, v(u(l))+104))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if W < X {
		goto F
	}
	if W != X {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aN <= aM {
		goto e
	}
F:
	base.MemoryCopy(m, t+8, k, i(168))
	base.MemoryCopy(m, k, l, i(164))
	base.MemoryCopy(m, l, t+8, i(164))
	Y = *I(p.Add(a, v(u(k))+104))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Y < Z {
		goto G
	}
	if Y != Z {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aP <= aO {
		goto e
	}
G:
	base.MemoryCopy(m, t+8, l0, i(168))
	base.MemoryCopy(m, l0, k, i(164))
	base.MemoryCopy(m, k, t+8, i(164))
e:
	m.G0 = t + 176
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH <= aG {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+56, l0, i(168))
	T = l1 + -168
	base.MemoryCopy(m, l0, T, i(164))
	base.MemoryCopy(m, T, s+56, i(164))
	r = w
	goto a
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto I
	}
	if am != x {
		goto j
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a7 <= a6 {
		goto j
	}
I:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
j:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
	an = *I(p.Add(a, v(u(d))+104))
	ao = *I(p.Add(a, v(u(b))+104))
	if an < ao {
		goto J
	}
	if an != ao {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a9 <= a8 {
		goto b
	}
J:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
f:
	aw = 168
	H = j + aw
	J = j
	L = K + aw
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != aq {
		Q = E
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if bb <= ar {
		Q = E
		goto f
	}
	O = ar
	goto u
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G+272)), 0, 4)))
	if A < at {
		goto K
	}
	if A != at {
		y = as
		goto h
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(G+276)), 0, 4)))
	if !(O < bc) {
		y = P
		goto h
	}
K:
	au = -168
	F = F + au
	P = P + au
	goto v
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aB < z {
		goto L
	}
	if aB != z {
		goto k
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bl <= bk {
		goto k
	}
L:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
k:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
	aC = *I(p.Add(a, v(u(f))+104))
	aD = *I(p.Add(a, v(u(c))+104))
	if aC < aD {
		goto M
	}
	if aC != aD {
		goto c
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bn <= bm {
		goto c
	}
M:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
}
func Fn38768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, d, e, b, n, C, j, s, D, f, t, E, o, k, q, F i
	var G, w, g, c, x, l, y, H, z, h, A, J, r i
	B = m.G0
	d = B - 336
	m.G0 = d
	base.MemoryCopy(m, d+64, l0, i(104))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	b = *I(p.Add(a, v(u(l0))+104))
	base.MemoryCopy(m, d+8, l0+112, i(56))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if b < n {
		goto i
	}
	if b != n {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if C <= e {
		goto b
	}
i:
	j = l0 + 276
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	if b < s {
		goto c
	}
	if b != s {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e < D {
		goto c
	}
k:
	j = j + 168
	goto j
d:
	if u(l1) <= u(o) {
		w = l1
		goto e
	}
	k = l1 + -232
	q = n
l:
	if b < q {
		goto m
	}
	if b != q {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+172)), 0, 4)))
	if F <= e {
		goto f
	}
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	k = k + -168
	q = G
	goto l
b:
	f = l0 + 276
n:
	if u(l1) <= u(f+-108) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if b < t {
		goto a
	}
	if b != t {
		goto o
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e < E {
		goto a
	}
o:
	f = f + 168
	goto n
c:
	o = j + -108
	goto d
a:
	o = f + -108
	goto d
e:
	g = w
	c = o
g:
	if u(g) <= u(c) {
		goto p
	}
	x = 168
	base.MemoryCopy(m, d+x, c, x)
	base.MemoryCopy(m, c, g, i(164))
	base.MemoryCopy(m, g, d+168, i(164))
	l = c + 276
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	if b < y {
		goto h
	}
	if b != y {
		goto r
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e < H {
		goto h
	}
r:
	l = l + 168
	goto q
f:
	w = k + 64
	goto e
p:
	r = c + -168
	if l0 == r {
		goto s
	}
	base.MemoryCopy(m, l0, r, i(164))
s:
	base.MemoryCopy(m, r, d+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-60)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 4))) = b
	base.MemoryCopy(m, c+-56, d+8, i(52))
	m.G0 = d + 336
	return c
h:
	z = l + -108
	h = g + -168
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if b < A {
		goto u
	}
	if b != A {
		g = h
		c = z
		goto g
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if J <= e {
		g = h
		c = z
		goto g
	}
u:
	h = h + -168
	goto t
}
func Fn38770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, s, w, aF, R, S, aG, aH, T, k, l, B, aI, t, aJ, U i
	var V, aK, aL, W, X, aM, aN, Y, Z, aO, aP, n, o, q, C, aQ i
	var h, aa, ab, aR, aS, ac, ad, aT, aU, ae, af, aV, aW, ag, ah, aX i
	var aY, b, d, aZ, e, x, ai, a0, a1, aj, a2, a3, ak, al, a4, a5 i
	var am, a6, a7, an, ao, a8, a9, ap, j, H, D, J, K, L, E, N i
	var A, aq, ba, ar, bb, O, F, P, G, as, at, bc, au, y, av, Q i
	var aw, c, f, bd, g, z, ax, be, bf, ay, bg, bh, az, aA, bi, bj i
	var aB, bk, bl, aC, aD, bm, bn, r i
	_ = aJ
	aE = m.G0
	s = aE - 224
	m.G0 = s
	w = 1
	aF = base.I32_div_s(l1-l0, i(168))
	switch aF {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	b = l0 + 168
	d = l0 + 336
	aZ = m.G0
	e = aZ - 176
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < ai {
		goto g
	}
	if x != ai {
		goto p
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a0 < a1 {
		goto g
	}
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if aj < x {
		goto q
	}
	if aj != x {
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a3 <= a2 {
		goto b
	}
q:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	ak = *I(p.Add(a, v(u(b))+104))
	al = *I(p.Add(a, v(u(l0))+104))
	if ak < al {
		goto r
	}
	if ak != al {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a5 <= a4 {
		goto b
	}
r:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
b:
	m.G0 = e + 176
	ap = 0
	H = l0 + 504
	J = d
	L = ap
	N = ap
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if aq <= A {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = ba
u:
	base.MemoryCopy(m, s+56, j, i(104))
	base.MemoryCopy(m, s, j+112, i(56))
	F = K
	P = D
v:
	G = l0 + F
	as = G + 336
	base.MemoryCopy(m, G+504, as, i(164))
	if F != -336 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(52))
	av = E + 1
	if av != 8 {
		Q = av
		goto f
	}
	r = base.B2i32(j+168 == l1)
a:
	m.G0 = s + 224
	return r
m:
	c = l0 + 168
	f = l1 + -168
	bd = m.G0
	g = bd - 176
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < ax {
		goto i
	}
	if z != ax {
		goto x
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if be < bf {
		goto i
	}
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay < z {
		goto y
	}
	if ay != z {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bh <= bg {
		goto c
	}
y:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	az = *I(p.Add(a, v(u(c))+104))
	aA = *I(p.Add(a, v(u(l0))+104))
	if az < aA {
		goto z
	}
	if az != aA {
		goto c
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bj <= bi {
		goto c
	}
z:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
c:
	m.G0 = g + 176
	r = w
	goto a
o:
	n = l0 + 168
	o = l0 + 336
	q = l0 + 504
	C = l1 + -168
	aQ = m.G0
	h = aQ - 176
	m.G0 = h
	Fn38763(m, l0, n, o, q, l2)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if aa < ab {
		goto A
	}
	if aa != ab {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aS <= aR {
		goto d
	}
A:
	base.MemoryCopy(m, h+8, q, i(168))
	base.MemoryCopy(m, q, C, i(164))
	base.MemoryCopy(m, C, h+8, i(164))
	ac = *I(p.Add(a, v(u(q))+104))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ac < ad {
		goto B
	}
	if ac != ad {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aU <= aT {
		goto d
	}
B:
	base.MemoryCopy(m, h+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, h+8, i(164))
	ae = *I(p.Add(a, v(u(o))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ae < af {
		goto C
	}
	if ae != af {
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aW <= aV {
		goto d
	}
C:
	base.MemoryCopy(m, h+8, n, i(168))
	base.MemoryCopy(m, n, o, i(164))
	base.MemoryCopy(m, o, h+8, i(164))
	ag = *I(p.Add(a, v(u(n))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag < ah {
		goto D
	}
	if ag != ah {
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aY <= aX {
		goto d
	}
D:
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, n, i(164))
	base.MemoryCopy(m, n, h+8, i(164))
d:
	m.G0 = h + 176
	r = w
	goto a
n:
	k = l0 + 168
	l = l0 + 336
	B = l1 + -168
	aI = m.G0
	t = aI - 176
	m.G0 = t
	aJ = Fn38762(m, l0, k, l, l2)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if U < V {
		goto E
	}
	if U != V {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aL <= aK {
		goto e
	}
E:
	base.MemoryCopy(m, t+8, l, i(168))
	base.MemoryCopy(m, l, B, i(164))
	base.MemoryCopy(m, B, t+8, i(164))
	W = *I(p.Add(a, v(u(l))+104))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if W < X {
		goto F
	}
	if W != X {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aN <= aM {
		goto e
	}
F:
	base.MemoryCopy(m, t+8, k, i(168))
	base.MemoryCopy(m, k, l, i(164))
	base.MemoryCopy(m, l, t+8, i(164))
	Y = *I(p.Add(a, v(u(k))+104))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Y < Z {
		goto G
	}
	if Y != Z {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aP <= aO {
		goto e
	}
G:
	base.MemoryCopy(m, t+8, l0, i(168))
	base.MemoryCopy(m, l0, k, i(164))
	base.MemoryCopy(m, k, t+8, i(164))
e:
	m.G0 = t + 176
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH <= aG {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+56, l0, i(168))
	T = l1 + -168
	base.MemoryCopy(m, l0, T, i(164))
	base.MemoryCopy(m, T, s+56, i(164))
	r = w
	goto a
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto I
	}
	if am != x {
		goto j
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a7 <= a6 {
		goto j
	}
I:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
j:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
	an = *I(p.Add(a, v(u(d))+104))
	ao = *I(p.Add(a, v(u(b))+104))
	if an < ao {
		goto J
	}
	if an != ao {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a9 <= a8 {
		goto b
	}
J:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
f:
	aw = 168
	H = j + aw
	J = j
	L = K + aw
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != aq {
		Q = E
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if bb <= ar {
		Q = E
		goto f
	}
	O = ar
	goto u
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G+272)), 0, 4)))
	if A < at {
		goto K
	}
	if A != at {
		y = as
		goto h
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(G+276)), 0, 4)))
	if !(O < bc) {
		y = P
		goto h
	}
K:
	au = -168
	F = F + au
	P = P + au
	goto v
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aB < z {
		goto L
	}
	if aB != z {
		goto k
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bl <= bk {
		goto k
	}
L:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
k:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
	aC = *I(p.Add(a, v(u(f))+104))
	aD = *I(p.Add(a, v(u(c))+104))
	if aC < aD {
		goto M
	}
	if aC != aD {
		goto c
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bn <= bm {
		goto c
	}
M:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
}
func Fn39011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, d, e, b, n, C, j, s, D, f, t, E, o, k, q, F i
	var G, w, g, c, x, l, y, H, z, h, A, J, r i
	B = m.G0
	d = B - 336
	m.G0 = d
	base.MemoryCopy(m, d+64, l0, i(104))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	b = *I(p.Add(a, v(u(l0))+104))
	base.MemoryCopy(m, d+8, l0+112, i(56))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	if b < n {
		goto i
	}
	if b != n {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	if C <= e {
		goto b
	}
i:
	j = l0 + 276
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	if b < s {
		goto c
	}
	if b != s {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e < D {
		goto c
	}
k:
	j = j + 168
	goto j
d:
	if u(l1) <= u(o) {
		w = l1
		goto e
	}
	k = l1 + -232
	q = n
l:
	if b < q {
		goto m
	}
	if b != q {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k+172)), 0, 4)))
	if F <= e {
		goto f
	}
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	k = k + -168
	q = G
	goto l
b:
	f = l0 + 276
n:
	if u(l1) <= u(f+-108) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if b < t {
		goto a
	}
	if b != t {
		goto o
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e < E {
		goto a
	}
o:
	f = f + 168
	goto n
c:
	o = j + -108
	goto d
a:
	o = f + -108
	goto d
e:
	g = w
	c = o
g:
	if u(g) <= u(c) {
		goto p
	}
	x = 168
	base.MemoryCopy(m, d+x, c, x)
	base.MemoryCopy(m, c, g, i(164))
	base.MemoryCopy(m, g, d+168, i(164))
	l = c + 276
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	if b < y {
		goto h
	}
	if b != y {
		goto r
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e < H {
		goto h
	}
r:
	l = l + 168
	goto q
f:
	w = k + 64
	goto e
p:
	r = c + -168
	if l0 == r {
		goto s
	}
	base.MemoryCopy(m, l0, r, i(164))
s:
	base.MemoryCopy(m, r, d+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-60)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 4))) = b
	base.MemoryCopy(m, c+-56, d+8, i(52))
	m.G0 = d + 336
	return c
h:
	z = l + -108
	h = g + -168
t:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if b < A {
		goto u
	}
	if b != A {
		g = h
		c = z
		goto g
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if J <= e {
		g = h
		c = z
		goto g
	}
u:
	h = h + -168
	goto t
}
func Fn39013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, s, w, aF, R, S, aG, aH, T, k, l, B, aI, t, aJ, U i
	var V, aK, aL, W, X, aM, aN, Y, Z, aO, aP, n, o, q, C, aQ i
	var h, aa, ab, aR, aS, ac, ad, aT, aU, ae, af, aV, aW, ag, ah, aX i
	var aY, b, d, aZ, e, x, ai, a0, a1, aj, a2, a3, ak, al, a4, a5 i
	var am, a6, a7, an, ao, a8, a9, ap, j, H, D, J, K, L, E, N i
	var A, aq, ba, ar, bb, O, F, P, G, as, at, bc, au, y, av, Q i
	var aw, c, f, bd, g, z, ax, be, bf, ay, bg, bh, az, aA, bi, bj i
	var aB, bk, bl, aC, aD, bm, bn, r i
	_ = aJ
	aE = m.G0
	s = aE - 224
	m.G0 = s
	w = 1
	aF = base.I32_div_s(l1-l0, i(168))
	switch aF {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	b = l0 + 168
	d = l0 + 336
	aZ = m.G0
	e = aZ - 176
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < ai {
		goto g
	}
	if x != ai {
		goto p
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a0 < a1 {
		goto g
	}
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if aj < x {
		goto q
	}
	if aj != x {
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a3 <= a2 {
		goto b
	}
q:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	ak = *I(p.Add(a, v(u(b))+104))
	al = *I(p.Add(a, v(u(l0))+104))
	if ak < al {
		goto r
	}
	if ak != al {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a5 <= a4 {
		goto b
	}
r:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
b:
	m.G0 = e + 176
	ap = 0
	H = l0 + 504
	J = d
	L = ap
	N = ap
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if aq <= A {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = ba
u:
	base.MemoryCopy(m, s+56, j, i(104))
	base.MemoryCopy(m, s, j+112, i(56))
	F = K
	P = D
v:
	G = l0 + F
	as = G + 336
	base.MemoryCopy(m, G+504, as, i(164))
	if F != -336 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(52))
	av = E + 1
	if av != 8 {
		Q = av
		goto f
	}
	r = base.B2i32(j+168 == l1)
a:
	m.G0 = s + 224
	return r
m:
	c = l0 + 168
	f = l1 + -168
	bd = m.G0
	g = bd - 176
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < ax {
		goto i
	}
	if z != ax {
		goto x
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if be < bf {
		goto i
	}
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay < z {
		goto y
	}
	if ay != z {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bh <= bg {
		goto c
	}
y:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	az = *I(p.Add(a, v(u(c))+104))
	aA = *I(p.Add(a, v(u(l0))+104))
	if az < aA {
		goto z
	}
	if az != aA {
		goto c
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bj <= bi {
		goto c
	}
z:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
c:
	m.G0 = g + 176
	r = w
	goto a
o:
	n = l0 + 168
	o = l0 + 336
	q = l0 + 504
	C = l1 + -168
	aQ = m.G0
	h = aQ - 176
	m.G0 = h
	Fn39006(m, l0, n, o, q, l2)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if aa < ab {
		goto A
	}
	if aa != ab {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aS <= aR {
		goto d
	}
A:
	base.MemoryCopy(m, h+8, q, i(168))
	base.MemoryCopy(m, q, C, i(164))
	base.MemoryCopy(m, C, h+8, i(164))
	ac = *I(p.Add(a, v(u(q))+104))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ac < ad {
		goto B
	}
	if ac != ad {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aU <= aT {
		goto d
	}
B:
	base.MemoryCopy(m, h+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, h+8, i(164))
	ae = *I(p.Add(a, v(u(o))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ae < af {
		goto C
	}
	if ae != af {
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aW <= aV {
		goto d
	}
C:
	base.MemoryCopy(m, h+8, n, i(168))
	base.MemoryCopy(m, n, o, i(164))
	base.MemoryCopy(m, o, h+8, i(164))
	ag = *I(p.Add(a, v(u(n))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag < ah {
		goto D
	}
	if ag != ah {
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aY <= aX {
		goto d
	}
D:
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, n, i(164))
	base.MemoryCopy(m, n, h+8, i(164))
d:
	m.G0 = h + 176
	r = w
	goto a
n:
	k = l0 + 168
	l = l0 + 336
	B = l1 + -168
	aI = m.G0
	t = aI - 176
	m.G0 = t
	aJ = Fn39005(m, l0, k, l, l2)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if U < V {
		goto E
	}
	if U != V {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aL <= aK {
		goto e
	}
E:
	base.MemoryCopy(m, t+8, l, i(168))
	base.MemoryCopy(m, l, B, i(164))
	base.MemoryCopy(m, B, t+8, i(164))
	W = *I(p.Add(a, v(u(l))+104))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if W < X {
		goto F
	}
	if W != X {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aN <= aM {
		goto e
	}
F:
	base.MemoryCopy(m, t+8, k, i(168))
	base.MemoryCopy(m, k, l, i(164))
	base.MemoryCopy(m, l, t+8, i(164))
	Y = *I(p.Add(a, v(u(k))+104))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Y < Z {
		goto G
	}
	if Y != Z {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aP <= aO {
		goto e
	}
G:
	base.MemoryCopy(m, t+8, l0, i(168))
	base.MemoryCopy(m, l0, k, i(164))
	base.MemoryCopy(m, k, t+8, i(164))
e:
	m.G0 = t + 176
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH <= aG {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+56, l0, i(168))
	T = l1 + -168
	base.MemoryCopy(m, l0, T, i(164))
	base.MemoryCopy(m, T, s+56, i(164))
	r = w
	goto a
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto I
	}
	if am != x {
		goto j
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a7 <= a6 {
		goto j
	}
I:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
j:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
	an = *I(p.Add(a, v(u(d))+104))
	ao = *I(p.Add(a, v(u(b))+104))
	if an < ao {
		goto J
	}
	if an != ao {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a9 <= a8 {
		goto b
	}
J:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
f:
	aw = 168
	H = j + aw
	J = j
	L = K + aw
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != aq {
		Q = E
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if bb <= ar {
		Q = E
		goto f
	}
	O = ar
	goto u
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G+272)), 0, 4)))
	if A < at {
		goto K
	}
	if A != at {
		y = as
		goto h
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(G+276)), 0, 4)))
	if !(O < bc) {
		y = P
		goto h
	}
K:
	au = -168
	F = F + au
	P = P + au
	goto v
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aB < z {
		goto L
	}
	if aB != z {
		goto k
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bl <= bk {
		goto k
	}
L:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
k:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
	aC = *I(p.Add(a, v(u(f))+104))
	aD = *I(p.Add(a, v(u(c))+104))
	if aC < aD {
		goto M
	}
	if aC != aD {
		goto c
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bn <= bm {
		goto c
	}
M:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
}
func Fn41037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, F, b, G, c, e, d, s, H, K, t, w, L, N, x, n i
	var o, q, O, P, Q, f, y, R, S, z, T, U, V, g, W, A i
	var C, D, h, k, X, Y, r, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap i
	var E, aq, ar, as, at, au, av j
	_, _ = am, ao
	l = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843052
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l
	*J(p.Add(a, v(u(b))+32)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = G
	E = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = E
	*J(p.Add(a, v(u(b))+12)) = E
	*I(p.Add(a, v(u(b))+8)) = l
	c = l2
	e = l
	d = l
h:
	if c != l3 {
		goto i
	}
	if e == 0 {
		goto j
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aq
	s = 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = H
k:
	ao = Fn30511(m, b+28)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	m.G0 = b + 64
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = Y
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = Z
	goto k
a:
	al = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn30511(m, b+28)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
e:
	return
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	r = *I(p.Add(a, v(u(l4))+4))
	Z = *I(p.Add(a, u(l4)))
	if d&1 == 0 {
		goto l
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, u(l1)))
	ac = base.I32_div_s(aa-ab, i(24))
	Fn41083(m, l1, b+8, ac+-1, l5, b+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ae = *I(p.Add(a, v(u(b))+28))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, b+28)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u(ag) < 2 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, r, b+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = K
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ar
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = *I(p.Add(a, v(u(c))+16))
	if 1 < u(w+-3) {
		goto g
	}
	if t != 2 {
		goto g
	}
	if e != 0 {
		goto m
	}
	Fn32811(m, b+28, c, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = N
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, v(u(b))+8)) = at
m:
	x = 1
	h = e + x
	k = x
b:
	au = *J(p.Add(a, v(u(b))+48))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = X
	*J(p.Add(a, u(l4))) = au
	c = c + 160
	e = h
	d = k
	goto h
g:
	n = c + 32
	o = d & 1
	q = 0
	if o == q {
		f = q
		goto c
	}
	O = *I(p.Add(a, v(u(c))+16))
	if 3 < u(O+-3) {
		f = q
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	switch P + -1 {
	case 0:
		goto n
	default:
	case 2:
		f = 1
		goto c
	}
	f = 0
c:
	if f&1 == 0 {
		goto o
	}
	y = e + -1
	if y != 0 {
		h = y
		k = d
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn41085(m, b+28, l1, b+8, R, c, l5, b+48|4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	k = 0
	goto b
o:
	if o != 0 {
		g = 0
		goto d
	}
	z = 1
	T = *I(p.Add(a, v(u(c))+16))
	switch T {
	case 0, 2:
		g = z
		goto d
	default:
	case 3, 4:
		goto p
	}
q:
	g = 0
d:
	if g&1 == 0 {
		goto r
	}
	Fn41087(m, c, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = e
	k = d
	goto b
n:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 1))))
	f = Q
	goto c
r:
	if t == 4 {
		goto s
	}
	A = d
t:
	if o != 0 {
		goto u
	}
	C = d
v:
	if u(w+-5) < 2 {
		goto w
	}
	D = d
x:
	h = e
	k = D
	goto b
y:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 1))))
	g = V ^ 1
	goto d
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	switch U + -1 {
	case 0:
		goto y
	default:
		goto q
	case 2:
		g = z
		goto d
	}
s:
	A = 1
	goto t
u:
	C = A
	goto v
w:
	D = C
	goto x
}
func Fn41121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, F, b, G, c, e, d, s, H, K, t, w, L, N, x, n i
	var o, q, O, P, Q, f, y, R, S, z, T, U, V, g, W, A i
	var C, D, h, k, X, Y, r, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap i
	var E, aq, ar, as, at, au, av j
	_, _ = am, ao
	l = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10842864
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l
	*J(p.Add(a, v(u(b))+32)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = G
	E = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = E
	*J(p.Add(a, v(u(b))+12)) = E
	*I(p.Add(a, v(u(b))+8)) = l
	c = l2
	e = l
	d = l
h:
	if c != l3 {
		goto i
	}
	if e == 0 {
		goto j
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aq
	s = 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = H
k:
	ao = Fn30458(m, b+28)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	m.G0 = b + 64
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = Y
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = Z
	goto k
a:
	al = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn30458(m, b+28)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
e:
	return
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	r = *I(p.Add(a, v(u(l4))+4))
	Z = *I(p.Add(a, u(l4)))
	if d&1 == 0 {
		goto l
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, u(l1)))
	ac = base.I32_div_s(aa-ab, i(24))
	Fn41168(m, l1, b+8, ac+-1, l5, b+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ae = *I(p.Add(a, v(u(b))+28))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, b+28)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u(ag) < 2 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, r, b+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = K
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ar
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = *I(p.Add(a, v(u(c))+16))
	if 1 < u(w+-3) {
		goto g
	}
	if t != 2 {
		goto g
	}
	if e != 0 {
		goto m
	}
	Fn30774(m, b+28, c, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = N
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, v(u(b))+8)) = at
m:
	x = 1
	h = e + x
	k = x
b:
	au = *J(p.Add(a, v(u(b))+48))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = X
	*J(p.Add(a, u(l4))) = au
	c = c + 160
	e = h
	d = k
	goto h
g:
	n = c + 32
	o = d & 1
	q = 0
	if o == q {
		f = q
		goto c
	}
	O = *I(p.Add(a, v(u(c))+16))
	if 3 < u(O+-3) {
		f = q
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	switch P + -1 {
	case 0:
		goto n
	default:
	case 2:
		f = 1
		goto c
	}
	f = 0
c:
	if f&1 == 0 {
		goto o
	}
	y = e + -1
	if y != 0 {
		h = y
		k = d
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn41170(m, b+28, l1, b+8, R, c, l5, b+48|4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	k = 0
	goto b
o:
	if o != 0 {
		g = 0
		goto d
	}
	z = 1
	T = *I(p.Add(a, v(u(c))+16))
	switch T {
	case 0, 2:
		g = z
		goto d
	default:
	case 3, 4:
		goto p
	}
q:
	g = 0
d:
	if g&1 == 0 {
		goto r
	}
	Fn41172(m, c, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = e
	k = d
	goto b
n:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 1))))
	f = Q
	goto c
r:
	if t == 4 {
		goto s
	}
	A = d
t:
	if o != 0 {
		goto u
	}
	C = d
v:
	if u(w+-5) < 2 {
		goto w
	}
	D = d
x:
	h = e
	k = D
	goto b
y:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 1))))
	g = V ^ 1
	goto d
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	switch U + -1 {
	case 0:
		goto y
	default:
		goto q
	case 2:
		g = z
		goto d
	}
s:
	A = 1
	goto t
u:
	C = A
	goto v
w:
	D = C
	goto x
}
func Fn42425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, c, an, ao, ap, aq, ar, L, aa, ab, ac, ad, ae, as, l, N i
	var at, au, n, O, av, aw, o, P, ax, ay, q, Q, az i
	var b, af, aA, ag, ah, R, s, S, T, t, aB, aC, r, w, U, V d
	var ai, aj, x, e, aD, y, z, aE, aF, aG, aH, f, A, W, X, B d
	var aI, aJ, ak, Y, al, aK, aL, C, E, aM, aN, aO, aP, g, Z, aQ d
	var F, G, aR, aS, aT, aU, h, aV, H, K, aW, aX, aY, aZ, k d
	var a0, a1, a2 j
	am = m.G0
	c = am - 32
	m.G0 = c
	an = base.AtomicLoad32_8u(m, i(0), i(18374560))
	if an&1 != 0 {
		goto f
	}
	ao = Fn8947(m, 18374560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto g
	}
	if ao == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374552, 8))) = 4609753056924675352
	Fn8949(m, 18374560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
f:
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	af = base.F64_abs(b)
	ar = 0
	aA = *D(p.Add(a, base.MemoryEA(m, 0, 18374552, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(af, aA)), d(1e-10)) == ar {
		goto h
	}
	L = base.F64_lt(b, d(0))
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = L
	ag = *D(p.Add(a, v(u(l0))+24))
	if base.F64_eq(ag, d(0)) != 0 {
		goto e
	}
	R = ag
	ab = L
	ac = l0 + 24
j:
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sqrt(R)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 4607182418800017408
	ad = l0 + 16
	ae = l0 + 32
	s = *D(p.Add(a, u(c)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	if base.F64_ge(S, d(1e-07)) == 0 {
		goto k
	}
	T = d(1)
	t = base.F64_mul(S, s)
	aB = Fn9283(m, base.F64_div(base.F64_sub(T, t), base.F64_add(t, T)))
	a = m.M
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	r = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), S), aB), base.F64_div(s, base.F64_sub(T, base.F64_mul(t, t)))), aC)
l:
	*D(p.Add(a, v(u(l1))+40)) = r
	*D(p.Add(a, v(u(l1))+32)) = base.F64_div(d(0.5), base.F64_sub(d(1), R))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	U = base.F64_mul(w, w)
	V = base.F64_mul(w, U)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_mul(V, d(0.016415012942191543))
	*D(p.Add(a, v(u(c))+8)) = base.F64_add(base.F64_mul(V, d(0.0664021164021164)), base.F64_mul(U, d(0.06388888888888888)))
	*D(p.Add(a, u(c))) = base.F64_add(base.F64_mul(V, d(0.10257936507936508)), base.F64_add(base.F64_mul(U, d(0.17222222222222222)), base.F64_mul(w, d(0.3333333333333333))))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = a1
	a2 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l1))+64)) = a2
	switch ab {
	default:
	case 2:
		goto m
	case 3:
		goto n
	}
	*J(p.Add(a, v(u(l1))+48)) = 4607182418800017408
e:
	m.G0 = c + 32
	return
g:
	return
o:
	aw = m.G0
	o = aw - 16
	m.G0 = o
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto p
	}
	if u(P) < 1044816030 {
		h = d(1)
		goto a
	}
	aQ = Fn11982(m, b, d(0))
	a = m.M
	h = aQ
a:
	m.G0 = o + 16
	*D(p.Add(a, v(u(l1))+8)) = h
	ay = m.G0
	q = ay - 16
	m.G0 = q
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto q
	}
	if u(Q) < 1045430272 {
		k = b
		goto b
	}
	aV = Fn11985(m, b, d(0), 0)
	a = m.M
	k = aV
b:
	m.G0 = q + 16
	*D(p.Add(a, u(l1))) = k
	goto e
r:
	aa = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = aa
	ah = *D(p.Add(a, v(u(l0))+24))
	if base.F64_eq(ah, d(0)) != 0 {
		goto o
	}
	R = ah
	ab = aa
	ac = l0 + 24
	goto j
h:
	if base.F64_lt(af, d(1e-10)) == 0 {
		goto r
	}
	L = 2
	goto i
k:
	r = base.F64_add(s, s)
	goto l
n:
	x = base.F64_sqrt(base.F64_mul(r, d(0.5)))
	*D(p.Add(a, v(u(l1))+56)) = x
	e = *D(p.Add(a, v(u(l0))+72))
	as = m.G0
	l = as - 16
	m.G0 = l
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto s
	}
	if u(N) < 1045430272 {
		f = e
		goto c
	}
	aD = Fn11985(m, e, d(0), 0)
	a = m.M
	f = aD
c:
	m.G0 = l + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	W = *D(p.Add(a, u(ad)))
	if base.F64_ge(W, d(1e-07)) == 0 {
		goto t
	}
	X = d(1)
	B = base.F64_mul(W, A)
	aI = Fn9283(m, base.F64_div(base.F64_sub(X, B), base.F64_add(B, X)))
	a = m.M
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	ak = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), W), aI), base.F64_div(A, base.F64_sub(X, base.F64_mul(B, B)))), aJ)
u:
	Y = base.F64_div(ak, r)
	*D(p.Add(a, u(l1))) = Y
	al = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(Y, Y)))
	*D(p.Add(a, v(u(l1))+8)) = al
	aK = *D(p.Add(a, v(u(l0))+24))
	au = m.G0
	n = au - 16
	m.G0 = n
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto v
	}
	if u(O) < 1044816030 {
		g = d(1)
		goto d
	}
	aL = Fn11982(m, e, d(0))
	a = m.M
	g = aL
d:
	m.G0 = n + 16
	Z = base.F64_div(g, base.F64_mul(al, base.F64_mul(x, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(f, base.F64_mul(aK, f)))))))
	*D(p.Add(a, v(u(l1))+48)) = Z
	*D(p.Add(a, v(u(l1))+24)) = base.F64_div(x, Z)
	*D(p.Add(a, v(u(l1))+16)) = base.F64_mul(x, Z)
	goto e
m:
	*J(p.Add(a, v(u(l1))+16)) = 4607182418800017408
	ai = base.F64_mul(r, d(0.5))
	*D(p.Add(a, v(u(l1))+24)) = ai
	aj = base.F64_sqrt(ai)
	*D(p.Add(a, v(u(l1))+56)) = aj
	*D(p.Add(a, v(u(l1))+48)) = base.F64_div(d(1), aj)
	goto e
s:
	if !(u(N) < 2146435072) {
		f = base.F64_sub(e, e)
		goto c
	}
	at = Fn11984(m, e, l)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	z = *D(p.Add(a, u(l)))
	switch at & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aE = Fn11985(m, z, y, 1)
	a = m.M
	f = aE
	goto c
y:
	aH = Fn11982(m, z, y)
	a = m.M
	f = base.F64_neg(aH)
	goto c
x:
	aG = Fn11985(m, z, y, 1)
	a = m.M
	f = base.F64_neg(aG)
	goto c
w:
	aF = Fn11982(m, z, y)
	a = m.M
	f = aF
	goto c
t:
	ak = base.F64_add(A, A)
	goto u
v:
	if !(u(O) < 2146435072) {
		g = base.F64_sub(e, e)
		goto d
	}
	av = Fn11984(m, e, n)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	E = *D(p.Add(a, u(n)))
	switch av & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aM = Fn11982(m, E, C)
	a = m.M
	g = aM
	goto d
B:
	aP = Fn11985(m, E, C, 1)
	a = m.M
	g = aP
	goto d
A:
	aO = Fn11982(m, E, C)
	a = m.M
	g = base.F64_neg(aO)
	goto d
z:
	aN = Fn11985(m, E, C, 1)
	a = m.M
	g = base.F64_neg(aN)
	goto d
p:
	if !(u(P) < 2146435072) {
		h = base.F64_sub(b, b)
		goto a
	}
	ax = Fn11984(m, b, o)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	G = *D(p.Add(a, u(o)))
	switch ax & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	aR = Fn11982(m, G, F)
	a = m.M
	h = aR
	goto a
E:
	aU = Fn11985(m, G, F, 1)
	a = m.M
	h = aU
	goto a
D:
	aT = Fn11982(m, G, F)
	a = m.M
	h = base.F64_neg(aT)
	goto a
C:
	aS = Fn11985(m, G, F, 1)
	a = m.M
	h = base.F64_neg(aS)
	goto a
q:
	if !(u(Q) < 2146435072) {
		k = base.F64_sub(b, b)
		goto b
	}
	az = Fn11984(m, b, q)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	K = *D(p.Add(a, u(q)))
	switch az & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	aW = Fn11985(m, K, H, 1)
	a = m.M
	k = aW
	goto b
H:
	aZ = Fn11982(m, K, H)
	a = m.M
	k = base.F64_neg(aZ)
	goto b
G:
	aY = Fn11985(m, K, H, 1)
	a = m.M
	k = base.F64_neg(aY)
	goto b
F:
	aX = Fn11982(m, K, H)
	a = m.M
	k = aX
	goto b
}
func Fn44888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var X u
	a := m.M
	var f, Y, c, Z, aa, ab, x, y, ac, ad, ae, d, l, g, af, z i
	var r, A, s, ag, ah, C, n, o, ai, D, E, F, G, t, q, H i
	var K, L, aj, ak, N, w, O, P, al, e, am, an, ao, ap, aq, ar i
	var Q, as, h, at, R, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, T, aG, aH, aI, V, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var W, aR, aS, aT, aU j
	_, _ = ab, ah
	f = 0
	Y = m.G0
	c = Y - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = l1
	*I(p.Add(a, v(u(c))+104)) = f
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+76)) = f
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+16)) = 11013200
	*J(p.Add(a, v(u(c))+32)) = W
	*B(p.Add(a, v(u(c))+96)) = b(f)
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	ab = Fn9559(m, aa+4, Z)
	a = m.M
	x = 0
	y = *I(p.Add(a, k[18]))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(x)
	ac = *I(p.Add(a, k[19]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<2+-4)), 0, 4)))
	l = y + 4
e:
	X++
	if X&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	z = 0
	r = g & 2147483647
	if r == 1 {
		goto f
	}
	A = g + -1
g:
	if r == 2147483647 {
		goto h
	}
	s = A
i:
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(g), base.Ui32(s)))
	if g != ag {
		goto e
	}
	if s != 0 {
		goto a
	}
	if af != 0 {
		goto j
	}
	if -1 < g {
		goto a
	}
j:
	ah = Fn9368(m, l, r)
	a = m.M
a:
	C = d
	n = c + 112
	o = 0
k:
	if o == 0 {
		D = n
		goto l
	}
	ai = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ai)
	D = n + 1
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 14721328, 4)))
	F = 1
	if F < E {
		goto m
	}
	G = F
n:
	t = C
	q = D
	H = G
o:
	K = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(L&15)), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+K)), 0, 1))) = b(aj)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(L)>>4))), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ak)
	N = t + K
	w = q + 2
	O = H + -1
	if O != 0 {
		t = N
		q = w
		H = O
		goto o
	}
	P = o + 1
	if P != 5 {
		C = N
		n = w
		o = P
		goto k
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(al)
	e = Fn9646(m, c+4, c+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		T = x
		goto b
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if an < 0 {
		goto p
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = ao
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = aR
q:
	Q = Fn44886(m, c+16, c+108, c+104, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(c))+108))
	if Q != 0 {
		R = 1
		goto r
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6588, 4)))
	*I(p.Add(a, v(u(h))+v(k[20]))) = at | 20
	R = 0
r:
	au = *I(p.Add(a, v(u(c))+104))
	av = Fn44887(m, c+16, h, au, Q, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av == 0 {
		V = R
		goto s
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6588, 4)))
	*I(p.Add(a, v(u(h))+v(k[20]))) = aI & -21
	V = -1
s:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < aJ {
		goto t
	}
	aK = *I(p.Add(a, v(u(c))+112))
	aL = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
t:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aM {
		goto u
	}
	aN = *I(p.Add(a, u(e)))
	aO = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(c))+16)) = 11013200
	aP = *I(p.Add(a, v(u(c))+36))
	if -1 < aP {
		goto v
	}
	aQ = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aQ)
	a = m.M
v:
	m.G0 = c + 160
	return V
b:
	aG = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11013200
	if -1 < T {
		goto w
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, aH)
	a = m.M
w:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	return 0
f:
	A = z
	goto g
h:
	s = z
	goto i
m:
	G = E
	goto n
d:
	aB = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto x
	}
	aD = *I(p.Add(a, u(e)))
	aE = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
x:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	T = aF
	goto b
p:
	ap = *I(p.Add(a, v(u(d))+16))
	aq = *I(p.Add(a, v(u(d))+20))
	Fn7948(m, c+112, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	goto q
c:
	ax = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < ay {
		goto y
	}
	az = *I(p.Add(a, v(u(c))+112))
	aA = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, az, aA&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto d
}
func Fn44898(m *base.Module, l0 int32, l1 int32) int32 {
	var o u
	a := m.M
	var f, W, c, X, Y, Z, aa, e, A, C, n, ab, ac, D, ad, E i
	var F, ae, af, G, ag, ah, H, ai, aj, ak, al, am, K, L, an, ao i
	var ap, aq, ar, as, at, au, av, N, O, d, g, aw, P, q, Q, r i
	var ax, ay, h, az, R, s, T, t, aA, aB, w, l, x, aC, aD, aE i
	var aF, y, z, aG, aH, aI, aJ, aK, aL, aM, aN i
	var V, aO, aP j
	_, _, _, _, _ = ai, ay, aB, aE, aH
	f = 0
	W = m.G0
	c = W - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 108, 112))) = f
	V = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+40), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA32(m, u(c+48), 0, 4))) = f
	*I(p.Add(a, v(u(c))+76)) = f
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+16)) = 11013200
	*J(p.Add(a, v(u(c))+32)) = V
	*B(p.Add(a, v(u(c))+96)) = b(f)
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA32(m, u(X+384), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = Y
	Z = Fn44886(m, c+16, c+12, c+108, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+108))
	A = 1
	if Z != 0 {
		y = A
		z = A
		goto b
	}
	C = 1
	n = *I(p.Add(a, base.MemoryEA32(m, u(e), 4, 8)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(ab), 476, 480)))
	D = m.T0[ac].(func(*base.Module, i, i) i)(m, n, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, base.MemoryEA32(m, u(n), 260, 264))) = E
	if D != 0 {
		goto f
	}
	F = 2
g:
	*I(p.Add(a, base.MemoryEA32(m, u(n), 288, 292))) = F
	if D != 0 {
		y = C
		z = -1
		goto b
	}
h:
	ae = *I(p.Add(a, v(u(e))+4))
	af = *I(p.Add(a, base.MemoryEA32(m, u(e), 56, 60)))
	G = Fn14704(m, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	ah = 0
	H = *I(p.Add(a, base.MemoryEA32(m, 0, 17818740, 17818744)))
	ai = Fn9563(m, H+4, ah)
	a = m.M
	aj = 1
	*B(p.Add(a, base.MemoryEA32(m, u(H), 0, 1))) = b(aj)
	Fn44897(m, c, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(c)))
	am = i(*S(p.Add(a, v(u(c))+11)))
	if am < 0 {
		goto j
	}
	K = c
k:
	L = 0
	an = Fn44906(m, l1, K, L, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto l
	}
	at = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < at {
		goto m
	}
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
m:
	N = 0
	O = *I(p.Add(a, k[18]))
	*B(p.Add(a, base.MemoryEA32(m, u(O), 0, 1))) = b(N)
	d = O + 4
	if an == N {
		goto c
	}
n:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(d), 4, 8)))
	P = 0
	q = g & 2147483647
	if q == 1 {
		goto o
	}
	Q = g + -1
p:
	if q == 2147483647 {
		goto q
	}
	r = Q
r:
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(g), base.Ui32(r)))
	if g != ax {
		goto n
	}
	if r != 0 {
		goto d
	}
	if aw != 0 {
		goto s
	}
	if -1 < g {
		goto d
	}
s:
	ay = Fn9368(m, d, q)
	a = m.M
d:
	w = 1
t:
	l = *I(p.Add(a, v(u(e))+4))
	x = 0
	*I(p.Add(a, base.MemoryEA32(m, u(l), 288, 292))) = x
	*I(p.Add(a, v(u(l))+260)) = x
	*I(p.Add(a, v(u(l))+220)) = x
	aC = *I(p.Add(a, u(l)))
	aD = *I(p.Add(a, base.MemoryEA32(m, u(aC), 480, 484)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = w
	z = 0 - w
b:
	aG = *I(p.Add(a, v(u(c))+12))
	aH = Fn44887(m, c+16, aG, e, y, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 11013200
	aM = *I(p.Add(a, v(u(c))+36))
	if -1 < aM {
		goto u
	}
	aN = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aN)
	a = m.M
u:
	m.G0 = c + 112
	return z
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 16, 20))) = 11013200
	aK = *I(p.Add(a, base.MemoryEA32(m, u(c), 36, 40)))
	if -1 < aK {
		goto v
	}
	aL = *I(p.Add(a, base.MemoryEA32(m, u(c), 40, 44)))
	Fn9058(m, aL)
	a = m.M
v:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
f:
	F = E
	goto g
i:
	w = base.B2i32(G != 137)
	goto t
l:
	ap = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 11, 12))))
	if -1 < aq {
		goto w
	}
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ar, as&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
j:
	K = al
	goto k
c:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(d), 4, 8)))
	R = 0
	s = h & 2147483647
	if s == 1 {
		goto x
	}
	T = h + -1
y:
	if s == 2147483647 {
		goto z
	}
	t = T
A:
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(h), base.Ui32(t)))
	if h != aA {
		goto c
	}
	if t != 0 {
		goto e
	}
	if az != 0 {
		goto B
	}
	if -1 < h {
		goto e
	}
B:
	aB = Fn9368(m, d, s)
	a = m.M
e:
	goto h
o:
	Q = P
	goto p
q:
	r = P
	goto r
x:
	T = R
	goto y
z:
	t = R
	goto A
}
func Fn45605(m *base.Module, l0 int32) int32 {
	var ae u
	a := m.M
	var af, h, ag, ah, N, O, f, ai, aj, ak, al, am, an, c, ao, ap i
	var o, P, aq, q, Q, d, R, r, ar, as, at, S, e, au, s, t i
	var av, aw, w, T, l, V, x, W, y, ax, z, A, ay, C, D, az i
	var aA, aB, aC, aD, X, E, Y, F, G, aE, H, Z, aa, n, g, aF i
	var ab, K, ac, L, aG, aH, aI, aJ, ad i
	var aK j
	_, _, _, _, _ = ah, az, aC, aH, aI
	af = m.G0
	h = af - 16
	m.G0 = h
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ah = Fn9559(m, ag+4, 0)
	a = m.M
	N = *I(p.Add(a, u(l0)))
	O = l0 + 4
	if N == O {
		goto c
	}
	f = N
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	aj = Fn44773(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto j
	}
	al = *I(p.Add(a, v(u(f))+28))
	am = Fn44774(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto k
	}
j:
	c = Fn9626(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	P = Fn64572(m, ap, 65536, o, o)
	a = m.M
	if P == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 1
l:
	aq = *I(p.Add(a, u(c)))
	q = 0
	Q = Fn64572(m, aq, 2, q, q)
	a = m.M
	if Q == q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 11033
m:
	d = 27
n:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[21]))), 0, 1))))
	if R == 47 {
		goto d
	}
	if R == 92 {
		goto d
	}
	d = d + -1
	goto n
e:
	m.G0 = h + 16
	return ad
o:
	aI = Fn9629(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ad = 1
	goto e
c:
	Z = 0
	aa = *I(p.Add(a, v(u(l0))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(Z)
	n = aa + 4
p:
	ae++
	if ae&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ab = 0
	K = g & 2147483647
	if K == 1 {
		goto q
	}
	ac = g + -1
r:
	if K == 2147483647 {
		goto s
	}
	L = ac
t:
	aG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(g), base.Ui32(L)))
	if g != aG {
		goto p
	}
	if L != 0 {
		goto f
	}
	if aF != 0 {
		goto u
	}
	if -1 < g {
		goto f
	}
u:
	aH = Fn9368(m, n, K)
	a = m.M
f:
	ad = Z
	goto e
k:
	X = *I(p.Add(a, v(u(f))+4))
	if X == 0 {
		goto v
	}
	E = X
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if Y != 0 {
		E = Y
		goto w
	}
	H = E
x:
	if H != O {
		f = H
		goto i
	}
	goto c
a:
	return 0
d:
	r = 0
	if d == 22 {
		goto y
	}
	if d != 16 {
		e = r
		goto b
	}
y:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[22]))), 0, 1))))
	if ar != 112 {
		e = r
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[23]))), 0, 1))))
	if as != 108 {
		e = r
		goto b
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 1))))
	if at == 95 {
		goto z
	}
	S = 0
A:
	e = S
b:
	if e == 0 {
		goto g
	}
	au = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, au, 512, s, s)
	a = m.M
	if t == s {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	av = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(c)))
	w = 0
	T = Fn64572(m, aw, 128, w, w)
	a = m.M
	if T == w {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 406
B:
	l = 27
C:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[21]))), 0, 1))))
	if V == 47 {
		goto h
	}
	if V == 92 {
		goto h
	}
	x = -1
	W = l + x
	if W != x {
		l = W
		goto C
	}
	y = x
D:
	ax = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, ax, 64, z, z)
	a = m.M
	if A == z {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 26 - y
	*I(p.Add(a, u(A))) = y + 507412
E:
	ay = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, ay, 256, C, C)
	a = m.M
	if D == C {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 32
	*I(p.Add(a, u(D))) = 157101
F:
	az = Fn9627(m, c, 11033, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto G
	}
	goto o
z:
	S = 305676
	goto A
G:
	aB = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	aC = Fn9629(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
h:
	y = l
	goto D
v:
	F = f
H:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != aE {
		F = G
		goto H
	}
	H = G
	goto x
q:
	ac = ab
	goto r
s:
	L = ab
	goto t
}
func Fn45770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var q u
	a := m.M
	var ak, c, F, e, G, al, f, am, r, an, H, s, K, L, ao, N i
	var O, ap, g, P, aq, ar, t, as, at, au, av, w, aw, Q, ax, ay i
	var h, az, x, aA, R, y, S, T, aB, V, aC, W, l, z, A, aD i
	var n, X, aE, aF, Y, d, C, aG, aH, aI, aJ, aK, aL, o, aM, aN i
	var aO, aP, aQ, aR, aS i
	var Z, aa, ab, aT, aU, aV, aW, aX, D, ac, ad, ae, af, ag, aY, aZ j
	var a0, ah, a1, E, ai, aj, a2, a3 j
	_, _ = am, az
	ak = m.G0
	c = ak - 16
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8556, 4)))
	if F != 0 {
		o = F
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+1492))
	G = l1 + 8272
	al = *I(p.Add(a, v(u(l1))+v(k[25])))
	f = *I(p.Add(a, v(u(l1))+v(k[26])))
	am = base.B2i32(f < 0)
	if f < 0 {
		goto f
	}
	r = f
g:
	if r == 0 {
		goto h
	}
	an = *I(p.Add(a, v(u(l1))+v(k[27])))
	if f < 0 {
		goto i
	}
	H = G
j:
	s = H
	K = r << 2
k:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(14804), 4)))))
	if ao == 0 {
		d = L
		goto b
	}
	N = K + -4
	if N != 0 {
		s = s + 4
		K = N
		goto k
	}
h:
	O = 0
	ap = m.G0
	g = ap - 16
	m.G0 = g
	P = Fn9115(m, O, 1, g+8)
	a = m.M
	if P == O {
		goto l
	}
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = P
m:
	m.G0 = g + 16
	aU = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	aV = *J(p.Add(a, u(c)))
	ar = 0
	aW = *J(p.Add(a, base.MemoryEA(m, 0, 14769140, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4316, 8))) = aW
	aX = base.I64_div_u_s(aU, j(100))
	D = 10000000
	ac = aX + aV*D
	ad = base.I64_div_u_s(ac, D)
	t = *I(p.Add(a, v(u(e))+v(k[28])))
	if t == ar {
		goto n
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 108, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(3300), 4))), u(au))
n:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6096, 4))) = w
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	if aw != 0 {
		l = w
		z = w
		goto d
	}
o:
	Q = Fn9143(m)
	a = m.M
	if Q != 0 {
		goto p
	}
q:
	ay = *I(p.Add(a, v(u(l1))+v(k[25])))
	h = *I(p.Add(a, v(u(l1))+v(k[26])))
	az = base.B2i32(h < 0)
	if h < 0 {
		goto r
	}
	x = h
s:
	if x == 0 {
		goto e
	}
	aA = *I(p.Add(a, v(u(l1))+v(k[27])))
	if h < 0 {
		goto t
	}
	R = G
u:
	y = R
	S = x << 2
v:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(14804), 4)))))
	if aB == 0 {
		goto w
	}
	V = S + -4
	if V == 0 {
		goto e
	}
	y = y + 4
	S = V
	goto v
a:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO != 2 {
		goto x
	}
	aQ = *I(p.Add(a, u(l3)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+-12)), 0, 4)))
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+aR)), 204, 1))) = b(aS)
x:
	m.G0 = c + 16
	return o
b:
	if d == 0 {
		o = d
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14180, 4)))
	if C == 0 {
		o = d
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14932, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG+aH*56)), 20, 4)))
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aI, i(0), 4))), u(aJ))
	aK = *I(p.Add(a, v(u(d))+v(k[29])))
	Fn45915(m, C+16, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	o = d
	goto a
f:
	r = al
	goto g
i:
	H = an
	goto j
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	aa = 1000000000
	ab = base.I64_div_u_s(Z, aa)
	*J(p.Add(a, u(c))) = ab
	aT = Z - ab*aa
	*U(p.Add(a, v(u(c))+8)) = u(aT)
	goto m
c:
	return 0
d:
	A = 0
	*I(p.Add(a, v(u(e))+v(k[30]))) = A
	aD = m.G0
	n = aD - 16
	m.G0 = n
	X = Fn9115(m, A, 1, n+8)
	a = m.M
	if X == A {
		goto y
	}
	aE = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+28)), 0, 4))) = X
z:
	m.G0 = n + 16
	aZ = j(*I(p.Add(a, v(u(c))+8)))
	a0 = *J(p.Add(a, u(c)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 13008, 4)))
	*I(p.Add(a, v(u(l1))+v(k[31]))) = aF + 1
	ah = 100
	a1 = base.I64_div_u_s(aZ, ah)
	E = 10000000
	ai = a1 + a0*E
	aj = base.I64_div_u_s(ai, E)
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 13024, 8)))
	*J(p.Add(a, v(u(l1))+v(k[32]))) = (aj-ad)*1000000000 + a2 + (ai-aj*E-(ac-ad*D))*ah
	if z != 0 {
		d = l
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+1492))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 1440, 8)))
	*J(p.Add(a, v(u(Y))+1440)) = a3 & -1048577
	d = l
	goto b
A:
	W = 0
	l = W
	z = W
	goto d
p:
	ax = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+28)), 0, 4))) = Q
	goto q
e:
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	if aC == 0 {
		goto o
	}
	goto A
r:
	x = ay
	goto s
t:
	R = aA
	goto u
w:
	l = T
	z = 1
	goto d
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	af = 1000000000
	ag = base.I64_div_u_s(ae, af)
	*J(p.Add(a, u(c))) = ag
	aY = ae - ag*af
	*U(p.Add(a, v(u(c))+8)) = u(aY)
	goto z
}
func Fn46073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, c, A, C, D, n, h, d, E, F, o, q, G, H, K, L i
	var e, f, N, O, P, Q, R, S, T, U, V, k, l, r, s, W i
	var t, X, Y, Z, w, aa, ab, ac, ad, ae, af, ag, ah, ai, g, x i
	var y, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at j
	z = m.G0
	c = z - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12))) = 0
	A = Fn48002(m, l3, l4, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		g = 1
		goto c
	}
	D = *I(p.Add(a, v(u(c))+8))
	n = *I(p.Add(a, base.MemoryEA32(m, u(D), 8, 12)))
	*I(p.Add(a, v(u(c))+4)) = n
	h = n
d:
	if h == 0 {
		goto e
	}
	d = Fn52206(m, 32, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	t = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 28, 32))) = t
	*I(p.Add(a, v(u(d))+24)) = l1
	*B(p.Add(a, v(u(d))+20)) = b(t)
	*I(p.Add(a, v(u(d))+16)) = 2
	*J(p.Add(a, v(u(d))+8)) = -4294967296
	*I(p.Add(a, v(u(d))+4)) = 11072748
	*I(p.Add(a, u(d))) = 11072604
g:
	X = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	Y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(d), 8, 12))) = (X-Y)>>2 + 1
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = d
	Fn46076(m, l0, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(c))+12))
	aa = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa), 24, 28)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, w, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(c))+8))
	af = Fn47997(m, ae, c+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
h:
	Fn46074(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = 1
c:
	x = *I(p.Add(a, v(u(c))+8))
	y = 0
	*I(p.Add(a, v(u(c))+8)) = y
	if x == y {
		goto j
	}
	aj = Fn47998(m, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9018(m, aj, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	al = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA32(m, u(al), 12, 16)))
	m.T0[am].(func(*base.Module, i))(m, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
k:
	m.G0 = c + 16
	return g
a:
	ao = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+8, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA32(m, u(aq), 12, 16)))
	m.T0[ar].(func(*base.Module, i))(m, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
b:
	return 0
e:
	o = *I(p.Add(a, v(u(c))+8))
	q = 0
	*I(p.Add(a, v(u(c))+8)) = q
	if o == q {
		goto m
	}
	G = Fn47998(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9018(m, G, 12)
	a = m.M
m:
	K = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	L = *I(p.Add(a, u(l0)))
	e = L
n:
	if e == K {
		goto o
	}
	f = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA32(m, u(N), 32, 36)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, f, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto p
	}
	R = *I(p.Add(a, u(f)))
	S = *I(p.Add(a, base.MemoryEA32(m, u(R), 16, 20)))
	T = m.T0[S].(func(*base.Module, i) i)(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		e = e + 4
		goto n
	}
p:
	Fn46074(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = l5
	r = 0
	if k == l {
		goto q
	}
	s = 62 - base.I32_clz((k-l)>>2)<<1
r:
	Fn46075(m, l, k, c+12, s, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = r
	goto c
q:
	s = r
	goto r
i:
	ai = *I(p.Add(a, v(u(c))+4))
	h = ai
	goto d
	goto b
}
func Fn46773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, P, c, Q, R, g, T, U, V, W, X, Y, Z, aa, ab, d i
	var ac, ad, l, C, ae, n, D, e, E, o, af, ag, ah, F, f, ai i
	var q, r, aj, ak, s, G, h, H, t, K, w, al, x, y, am, z i
	var A, an, ao, ap, aq, ar, as, at, L, N i
	var au, av j
	_, _, _ = an, aq, as
	O = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(O)
	Q = Fn48400(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	g = Fn11138(m, c+12, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = Fn48412(m, Q, l0, g, l2, c+31)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	Z = i(*B(p.Add(a, v(u(c))+31)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aa {
		goto k
	}
	ab = *I(p.Add(a, u(g)))
	Fn9058(m, ab)
	a = m.M
k:
	if (U|(Z^1))&1 == 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	C = Fn64572(m, ad, 65536, l, l)
	a = m.M
	if C == l {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = base.I64_extend_i32_u(l4)
l:
	ae = *I(p.Add(a, u(d)))
	n = 0
	D = Fn64572(m, ae, 2, n, n)
	a = m.M
	if D == n {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 14062
m:
	e = 54
n:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[33]))), 0, 1))))
	if E == 47 {
		goto f
	}
	if E == 92 {
		goto f
	}
	e = e + -1
	goto n
j:
	W = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < X {
		goto o
	}
	Y = *I(p.Add(a, u(g)))
	Fn9058(m, Y)
	a = m.M
o:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
a:
	return 0
c:
	goto a
g:
	m.G0 = c + 32
	return N
d:
	N = 0
	goto g
e:
	L = 1
	if l4 == L {
		N = L
		goto g
	}
	goto d
f:
	o = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&72569914916864 == 0 {
		f = o
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[34]))), 0, 1))))
	if af != 112 {
		f = o
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[35]))), 0, 1))))
	if ag != 108 {
		f = o
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[36]))), 0, 1))))
	if ah == 95 {
		goto p
	}
	F = 0
q:
	f = F
b:
	if f == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ai, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = f
	aj = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(d)))
	s = 0
	G = Fn64572(m, ak, 128, s, s)
	a = m.M
	if G == s {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 1107
r:
	h = 50
s:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[36]))), 0, 1))))
	if H == 47 {
		goto i
	}
	if H == 92 {
		goto i
	}
	t = -1
	K = h + t
	if K != t {
		h = K
		goto s
	}
	w = t
t:
	al = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, al, 64, x, x)
	a = m.M
	if y == x {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 49 - w
	*I(p.Add(a, u(y))) = w + 508394
u:
	am = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, am, 256, z, z)
	a = m.M
	if A == z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 7
	*I(p.Add(a, u(A))) = 248884
v:
	*I(p.Add(a, u(c))) = l1
	an = Fn9627(m, d, 14062, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto w
	}
	as = Fn9629(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
p:
	F = 305676
	goto q
w:
	ap = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = Fn9629(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
i:
	w = h
	goto t
}
func Fn46864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn46847(m, l0, l1, c+28, c+27)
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
	o = *I(p.Add(a, v(u(l0))+12))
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
	Fn46847(m, l0, c, c+28, c+27)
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
	af = Fn47816(m, ac, ae, l1, c+20)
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
	Fn46847(m, l0, c, c+28, c+27)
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
	Fn47506(m, ap, ar)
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
	Fn46848(m, l0+12, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn46848(m, av+4, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn50284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, n, e, o, q, r, s, f, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, T, U, V i
	var W, X, d, Y, g, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, k, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ j
	_, _, _, _, _, _ = Y, aq, as, aw, aD, aF
	l = m.G0
	c = l - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = b + 8
	o = Fn9639(m, e, 1509632, 26)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9639(m, o, 1547737, 19)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4)))
	aH = m.T0[w].(func(*base.Module, i) j)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn8127(m, r, aH)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, y, 1536637, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9639(m, A, 1541123, 12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = Fn8119(m, D, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1536772, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9639(m, K, 1541136, 14)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Q = Fn8119(m, N, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1536772, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1548436, 14)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+20))
	d = i(*S(p.Add(a, v(u(l0))+31)))
	Y = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	g = l0 + 20
d:
	Z = *I(p.Add(a, v(u(l0))+24))
	if d < 0 {
		goto e
	}
	h = d
f:
	aa = Fn9639(m, V, g, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9639(m, aa, 1536772, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9639(m, ac, 1543321, 13)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(l0))+8)))
	ah = Fn8113(m, ae, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9639(m, ah, 1536772, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9639(m, aj, 1543335, 14)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*B(p.Add(a, v(u(l0))+9)))
	ao = Fn8113(m, al, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9639(m, ao, 1536772, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9639(m, e, 10484, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 12
	Fn23159(m, c+k, b+k, c+175)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ay {
		goto g
	}
	az = *I(p.Add(a, u(l1)))
	Fn9058(m, az)
	a = m.M
g:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = aJ
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	aB = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < aB {
		goto h
	}
	aC = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, aC)
	a = m.M
h:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	aD = Fn8423(m, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn8075(m, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	av = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn23160(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
b:
	return
c:
	g = X
	goto d
e:
	h = Z
	goto f
}
func Fn51279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, K, L, N, e, h, O, P, Q, R, T, V, W, X, f, g i
	var Y, Z, aa, ab, ac, ad, ae, l, n, af, ag, ah, o, q, ai, aj i
	var d, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, r, s, aD, aE, aF, t, w, aG, aH, aI, aJ, aK i
	var aL, aM, x, y, aN, aO, aP, z, A, aQ, aR, aS, aT, c i
	var aU, aV, C, aW, aX, D, E, F, G j
	H = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if H != 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(K) < 80013 {
		goto c
	}
e:
	aU = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 136, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if h == 0 {
		goto f
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	Q = O & (P ^ -1)
	*B(p.Add(a, u(h))) = b(Q)
	R = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 136, 4)))
	f = V
d:
	g = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, f, aU, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = g
		goto b
	}
	ac = i(*B(p.Add(a, k[37])))
	if ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(ad) < 80021 {
		goto c
	}
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 207, 1))))
	if l < 0 {
		goto h
	}
	n = l
i:
	af = Fn47988(m, l1, 35, l0+196, base.B2i32(n == 0))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		c = g
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 219, 1))))
	if o < 0 {
		goto j
	}
	q = o
k:
	ai = Fn47988(m, l1, 36, l0+208, base.B2i32(q == 0))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		c = g
		goto b
	}
c:
	d = 1
	ak = Fn48762(m, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		c = d
		goto b
	}
	am = Fn47988(m, l1, 4, l0+136, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		c = d
		goto b
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	ao = Fn47987(m, l1, 7, aV)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		c = d
		goto b
	}
	aq = Fn47988(m, l1, 8, l0+148, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		c = d
		goto b
	}
	as = Fn47990(m, l1, 11, l0+164)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		c = d
		goto b
	}
	C = *J(p.Add(a, v(u(l0))+128))
	au = Fn47985(m, l1, 12, C, base.B2i32(C == -1))
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		c = d
		goto b
	}
	aW = j(*I(p.Add(a, v(u(l0))+220)))
	aw = Fn47989(m, l1, 6, aW, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		c = d
		goto b
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	ay = Fn47987(m, l1, 13, aX)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		c = d
		goto b
	}
	D = j(*I(p.Add(a, v(u(l0))+228)))
	aA = Fn47989(m, l1, 14, D, base.B2i32(D == 0))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		c = d
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+236))
	r = i(*S(p.Add(a, v(u(l0))+243)))
	if r < 0 {
		goto l
	}
	s = r
m:
	aD = Fn47988(m, l1, 15, l0+232, base.B2i32(s == 0))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		c = d
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+248))
	t = i(*S(p.Add(a, v(u(l0))+255)))
	if t < 0 {
		goto n
	}
	w = t
o:
	aG = Fn47988(m, l1, 16, l0+244, base.B2i32(w == 0))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		c = d
		goto b
	}
	E = j(*I(p.Add(a, v(u(l0))+256)))
	aI = Fn47989(m, l1, 17, E, base.B2i32(E == 0))
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		c = d
		goto b
	}
	F = j(*I(p.Add(a, v(u(l0))+260)))
	aK = Fn47989(m, l1, 18, F, base.B2i32(F == 0))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		c = d
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+268))
	x = i(*S(p.Add(a, v(u(l0))+275)))
	if x < 0 {
		goto p
	}
	y = x
q:
	aN = Fn47988(m, l1, 19, l0+264, base.B2i32(y == 0))
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		c = d
		goto b
	}
	aP = *I(p.Add(a, v(u(l0))+280))
	z = i(*S(p.Add(a, v(u(l0))+287)))
	if z < 0 {
		goto r
	}
	A = z
s:
	aQ = Fn47988(m, l1, 20, l0+276, base.B2i32(A == 0))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		c = d
		goto b
	}
	G = j(*I(p.Add(a, v(u(l0))+288)))
	aS = Fn47989(m, l1, 21, G, base.B2i32(G == 0))
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = aS
b:
	return c
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if W != 1 {
		f = e
		goto d
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(X)
	f = e
	goto d
a:
	return 0
h:
	n = ae
	goto i
j:
	q = ah
	goto k
l:
	s = aC
	goto m
n:
	w = aF
	goto o
p:
	y = aM
	goto q
r:
	A = aP
	goto s
}
func Fn51546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, e, q, r, s, t, w, x, y, z, f, A, C i
	var D, E, F, G, H, K, L, N, O, P, Q, R, T, U, V, W i
	var X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, d, ai, aj, ak i
	var al, am, h, an, ao, ap, k, aq, ar i
	var as, at, au, av, aw, ax, ay j
	_, _ = H, V
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	as = m.T0[r].(func(*base.Module, i) j)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = as
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn47992(m, c+20, l1, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = l0 + 36
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < A {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, C)
	a = m.M
c:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = at
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = D
	Fn47992(m, c+20, l1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l0, c+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < P {
		goto e
	}
	Q = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, Q)
	a = m.M
e:
	Fn47992(m, c+20, l1, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 124, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l0, c+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	aa = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aa {
		goto g
	}
	ab = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, ab)
	a = m.M
g:
	Fn47992(m, c+20, l1, 5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = l0 + 112
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	if -1 < ad {
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, ae)
	a = m.M
h:
	aw = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aw
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 4))) = af
	ag = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if ag != 0 {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(ah) < 80021 {
		goto b
	}
i:
	d = Fn11138(m, c+8, 9359917)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 6, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto j
	}
	h = l0 + 124
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 135, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, ao)
	a = m.M
k:
	ay = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = ay
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 4))) = ap
	k = 0
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*B(p.Add(a, v(u(c))+31)) = b(k)
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aq {
		goto b
	}
	ar = *I(p.Add(a, u(d)))
	Fn9058(m, ar)
	a = m.M
b:
	m.G0 = c + 32
	return 0
a:
	return 0
d:
	L = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < N {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, O)
	a = m.M
l:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
f:
	X = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < Y {
		goto m
	}
	Z = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, Z)
	a = m.M
m:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
j:
	ak = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < al {
		goto n
	}
	am = *I(p.Add(a, u(d)))
	Fn9058(m, am)
	a = m.M
n:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn51878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, C, ab, ac, ad, D, ae, l, E, f, F, af, G i
	var e, H, ag, n, ah, K, ai, aj, d, ak, al, am, g, c, an, ao i
	var o, L, ap, q, N, aq, r, O, h, P, s, Q, t, ar, w, x i
	var as, y, z, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, R i
	var aF, aG, aH, S, aI, aJ, aK, A, T, U, V, W, X, aL, aM, aN i
	var aO, aP j
	_, _, _ = at, aw, aI
	Y = m.G0
	b = Y - 32
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	C = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	D = m.T0[ad].(func(*base.Module, i) i)(m, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = l1 + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if E == 0 {
		goto c
	}
	f = E
	F = l
f:
	af = Fn25398(m, f+16, D)
	a = m.M
	G = base.I32_extend8_s(af)
	if G < 0 {
		goto g
	}
	e = f
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		f = H
		F = e
		goto f
	}
	if e == l {
		goto c
	}
	ag = Fn25398(m, D, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ag) {
		n = e
		goto i
	}
c:
	n = l
i:
	if n == l1+16 {
		K = 0
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	K = ah
j:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	d = m.T0[aj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	al = Fn48000(m, K, d, b+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+28))
	if al != 0 {
		A = g
		goto k
	}
	if g != 0 {
		goto l
	}
	c = Fn9626(m, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	L = Fn64572(m, ao, 65536, o, o)
	a = m.M
	if L == o {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 1
m:
	ap = *I(p.Add(a, u(c)))
	q = 0
	N = Fn64572(m, ap, 2, q, q)
	a = m.M
	if N == q {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 10030
n:
	aq = *I(p.Add(a, u(c)))
	r = 0
	O = Fn64572(m, aq, 128, r, r)
	a = m.M
	if O == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 203
o:
	h = 50
p:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[38]))), 0, 1))))
	if P == 47 {
		goto d
	}
	if P == 92 {
		goto d
	}
	s = -1
	Q = h + s
	if Q != s {
		h = Q
		goto p
	}
	t = s
q:
	ar = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, ar, 64, w, w)
	a = m.M
	if x == w {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 49 - t
	*I(p.Add(a, u(x))) = t + 511820
r:
	as = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, as, 256, y, y)
	a = m.M
	if z == y {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 4
	*I(p.Add(a, u(z))) = 248892
s:
	at = Fn9627(m, c, 10030, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto t
	}
	aI = Fn9629(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(b))+28))
	A = aK
k:
	T = 0
	*I(p.Add(a, v(u(b))+28)) = T
	U = 1
	if A == T {
		X = U
		goto u
	}
	V = U
	W = A
v:
	Fn9018(m, W, 4)
	a = m.M
	X = V
u:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	m.T0[aM].(func(*base.Module, i))(m, d)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		m.G0 = b + 32
		return X
	}
a:
	return 0
g:
	e = F
	goto h
e:
	*I(p.Add(a, v(u(b))+28)) = 0
	V = S
	W = g
	goto v
b:
	aE = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if R == 0 {
		goto w
	}
	Fn9018(m, R, 4)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	m.T0[aG].(func(*base.Module, i))(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
l:
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		S = 1
		goto e
	}
	aC = Fn47983(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	S = aC
	goto e
d:
	t = h
	goto q
t:
	av = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn9629(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
}
func Fn52080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, x, s, n, h, c, V, E, W, X, Y, Z, F, aa, ab, ac i
	var y, G, ad, o, ae, af, H, K, q, L, d, ag, ah, ai, e, aj i
	var ak, al, t, f, am, N, k, g, an, O, z, ao, P, ap, aq, Q i
	var ar, A i
	var as, l, at, au, R, r, av, S, T, C, w, aw j
	_, _, _, _, _, _ = X, ab, af, ak, aq, ar
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	x = *I(p.Add(a, v(u(l0))+16))
	if D != x {
		goto e
	}
	n = l1
	h = l2
f:
	c = l0 + 56
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if V&15 != 0 {
		goto g
	}
	E = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if W == E {
		goto h
	}
g:
	X = Fn9547(m, c, 0)
	a = m.M
h:
	as = *J(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+20))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = as + base.I64_extend_i32_u(Y-Z)
	at = *J(p.Add(a, v(u(l0))+8))
	if v(at) <= v(l) {
		t = n
		f = h
		w = l
		goto a
	}
	F = 0
	au = Fn52078(m, l0, l, F, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if au != -1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = -1
	ab = Fn9550(m, c)
	a = m.M
	return 1
e:
	s = D - x
	if s == 0 {
		goto j
	}
	base.MemoryCopy(m, l1, x, s)
j:
	n = l1 + s
	h = l2 - s
	goto f
c:
	ar = Fn9550(m, c)
	a = m.M
	*J(p.Add(a, u(l0))) = r
	A = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+20)) = A + Q
	*I(p.Add(a, v(u(l0))+16)) = A + d
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, q, A, d)
k:
	return 0
a:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	N = *I(p.Add(a, v(u(l0))+36))
	k = am - N
	if u(k) < u(f) {
		goto l
	}
	g = f
m:
	if g == 0 {
		goto n
	}
	base.MemoryCopy(m, t, N, g)
n:
	an = *I(p.Add(a, v(u(l0))+36))
	O = an + g
	*I(p.Add(a, v(u(l0))+36)) = O
	if u(f) <= u(k) {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l2 - f + g
o:
	z = k - g
	if z == 0 {
		goto p
	}
	ao = *I(p.Add(a, v(u(l0))+24))
	base.MemoryCopy(m, ao, O, z)
p:
	*J(p.Add(a, u(l0))) = w + base.I64_extend_i32_u(g)
	P = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+16)) = P
	ap = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+36)) = ap
	*I(p.Add(a, v(u(l0))+20)) = P + z
	aw = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aw + base.I64_extend_i32_u(k)
	aq = Fn9550(m, c)
	a = m.M
	return base.B2i32(u(k) < u(f))
i:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(ac)
	y = base.I32_wrap_i64(l) & 4095
	if u(h) < u(8192-y) {
		q = n
		L = y
		d = h
		r = l
		goto d
	}
	G = h&-4096 - y
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	o = Fn52088(m, l0, n, G, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if o != -1 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+144)) = -1
	af = Fn9550(m, c)
	a = m.M
	return 1
b:
	return 0
d:
	av = *J(p.Add(a, v(u(l0))+8))
	S = av - r
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	T = base.I64_extend_i32_u(ag - L)
	if v(S) < v(T) {
		goto r
	}
	C = T
s:
	if C != 0 {
		goto t
	}
	if d != 0 {
		t = q
		f = d
		w = r
		goto a
	}
	Q = 0
	goto c
q:
	H = n + o
	K = h - o
	R = l + base.I64_extend_i32_u(o)
	if o != G {
		t = H
		f = K
		w = R
		goto a
	}
	q = H
	L = 0
	d = K
	r = R
	goto d
t:
	ah = *I(p.Add(a, v(u(l0))+24))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = Fn52088(m, l0, ah, base.I32_wrap_i64(C), ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if e != -1 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+144)) = -1
	ak = Fn9550(m, c)
	a = m.M
	return 1
r:
	C = S
	goto s
u:
	if u(d) <= u(e) {
		Q = e
		goto c
	}
	if e == 0 {
		goto v
	}
	al = *I(p.Add(a, v(u(l0))+24))
	base.MemoryCopy(m, q, al, e)
v:
	t = q + e
	f = d - e
	w = r + base.I64_extend_i32_u(e)
	goto a
l:
	g = k
	goto m
}
func Fn52565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var O, e, f, q, g, r, s, t, w, h, P, x, Q, y, z, A i
	var j, R, S, C, D, E, F, G, J, l, T, U, K, V, L, W i
	var N, c, n, a, d, o i
	O = m.G0
	e = O - 16
	switch l0 {
	case 0, 4, 5:
		a = l2
		goto a
	case 1, 13:
		goto i
	case 2:
		goto j
	case 3, 7:
		goto k
	case 6:
		d = 0
		goto b
	case 8, 12:
		goto l
	case 9, 10, 11, 14:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	default:
	}
	f = l0 + -245
	if 10 < u(f) {
		goto e
	}
	q = i(1) << (uint(f) % 32)
	if q&1265 != 0 {
		goto s
	}
	if q&524 != 0 {
		goto t
	}
	if f != 1 {
		goto e
	}
	g = l2 & 255
	r = i(u(l2)>>8) - g
	s = 9
	t = base.I32_div_s(r, s)
	w = -9
	h = 2
	P = *I(p.Add(b, base.MemoryEA(m, v(u((t*w+r)<<(uint(h)%32)+i(k[39]))), 0, 4)))
	x = base.I32_div_u_s(g, s)
	Q = *I(p.Add(b, base.MemoryEA(m, v(u((x*w+g)<<(uint(h)%32)+i(k[39]))), 0, 4)))
	a = P + (t+x)<<(uint(h)%32) + Q
a:
	if l4 != 0 {
		goto u
	}
	d = a
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 4))) = d
	o = 0
f:
	return o
c:
	return 1
d:
	a = n + l2
	goto a
g:
	if l4 == 0 {
		n = c
		goto d
	}
	if u(l2^-1) < u(c) {
		goto c
	}
	n = c
	goto d
h:
	return 2
i:
	a = 1
	goto a
e:
	if l4 != 0 {
		goto h
	}
	d = -1
	goto b
s:
	if 3 < u(l2+-1) {
		goto v
	}
	if l4 == 0 {
		goto w
	}
	if u(l3) < u(l2) {
		goto c
	}
w:
	if l2 != 1 {
		goto x
	}
	V = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	c = V
	goto g
n:
	J = 1
	if u(l2) < 256 {
		goto y
	}
	l = 2
z:
	if l4 == 0 {
		goto A
	}
	if u(l3) < u(l) {
		o = J
		goto f
	}
A:
	if 255 < u(l2) {
		goto B
	}
	T = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	K = T
C:
	a = K + l
	goto a
o:
	G = 255
	a = i(u(l2)>>8)&G + base.B2i32(l2&G != 0)
	goto a
q:
	F = 1
	a = i(u(l2+F)>>(uint(F)%32)) + 5
	goto a
p:
	E = 1
	a = i(u(l2+E)>>(uint(E)%32)) + 4
	goto a
r:
	D = 1
	a = i(u(l2+D)>>(uint(D)%32)) + 3
	goto a
l:
	a = 8
	goto a
k:
	a = 4
	goto a
m:
	a = 3
	goto a
j:
	a = 2
	goto a
t:
	y = 1
	if !(u(y) < u(i(u(l2)>>8)&255+-247)) {
		a = l2 & 255
		goto a
	}
	z = 12288
	A = l2 & z
	if A == z {
		goto D
	}
	j = 2
E:
	if l4 == 0 {
		goto F
	}
	if u(l3) < u(j) {
		o = y
		goto f
	}
F:
	if A != 12288 {
		goto G
	}
	R = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	C = R
H:
	a = C + j
	goto a
D:
	j = 1
	goto E
G:
	S = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 2))))
	C = S
	goto H
y:
	l = J
	goto z
B:
	U = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 2))))
	K = U
	goto C
v:
	N = 0
	if l4 == N {
		n = N
		goto d
	}
	goto h
x:
	L = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = L
	if l2 == L {
		goto I
	}
	base.MemoryCopy(m, e+12, l1, l2)
I:
	W = *I(p.Add(b, v(u(e))+12))
	c = W
	goto g
u:
	if u(l3) < u(a) {
		goto c
	}
	d = a
	goto b
}
func Fn52720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, c, g, w, x, y, n, Z, z, A, o, B, d, q, e i
	var C, D, r, E, aa, F, G, s, H, J, K, L, N, O, ab, t i
	var ac, P, Q, R, S, h, ad, ae, k, f, T, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, U, l, V, W, X i
	var aq, ar j
	_, _, _ = ah, ak, ao
	Y = m.G0
	b = Y - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if w != -1 {
		B = w
		goto c
	}
	x = 0
	if g == c {
		o = x
		goto d
	}
	y = x
	n = g
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	z = Z + y
	A = n + 12
	if A != c {
		y = z
		n = A
		goto e
	}
	o = z
d:
	*I(p.Add(a, v(u(l0))+32)) = o
	B = o
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if c != d {
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+16))
	if C != -1 {
		H = C
		goto g
	}
	D = 0
	if e == q {
		s = D
		goto h
	}
	r = e
	E = D
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	F = aa + E
	G = r + 12
	if G != q {
		r = G
		E = F
		goto i
	}
	s = F
h:
	*I(p.Add(a, v(u(l0))+16)) = s
	H = s
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if u(J) <= u(c) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l2
	*I(p.Add(a, v(u(d))+4)) = l1
	*I(p.Add(a, u(d))) = 10283884
	K = d + 12
	*I(p.Add(a, v(u(l0))+100)) = K
	U = K
k:
	*I(p.Add(a, v(u(l0))+100)) = U
	*I(p.Add(a, v(u(l0))+16)) = H
	l = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+12)) = l + (q - e)
	V = l + (c - e)
	W = l + (g - e)
l:
	*I(p.Add(a, v(u(l0))+24)) = W
	*I(p.Add(a, v(u(l0))+32)) = B + l2
	*I(p.Add(a, v(u(l0))+28)) = V + 12
	X = 0
m:
	m.G0 = b + 32
	return X
n:
	an = *I(p.Add(a, v(u(l0))+100))
	ao = Fn24222(m, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	U = an
	goto k
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	V = c
	W = g
	goto l
j:
	L = l0 + 96
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = c - N
	ab = base.I32_div_s(O, i(12))
	t = ab + 1
	if u(t) < 357913942 {
		goto o
	}
	Fn24223(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	if aj == 0 {
		goto p
	}
	m.ExcPending = 1
b:
	return 0
o:
	P = l0 + 108
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = P
	Q = base.I32_div_s(J-N, i(12))
	R = Q << 1
	if u(t) < u(R) {
		goto q
	}
	S = t
r:
	if u(Q) < 178956970 {
		goto s
	}
	h = 357913941
t:
	if h != 0 {
		goto u
	}
	k = 0
v:
	*I(p.Add(a, v(u(b))+12)) = k
	f = k + O
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l2
	*I(p.Add(a, v(u(f))+4)) = l1
	*I(p.Add(a, u(f))) = 10283884
	T = 12
	*I(p.Add(a, v(u(b))+24)) = k + h*T
	*I(p.Add(a, v(u(b))+16)) = f
	*I(p.Add(a, v(u(b))+20)) = f + T
	Fn24221(m, L, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto w
	}
	goto n
u:
	ad = Fn24220(m, P, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = ad
	goto v
q:
	S = R
	goto r
s:
	h = S
	goto t
w:
	ag = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn24222(m, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
p:
	m.G0 = b
	ak = Fn9042(m, i(ar))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	X = 1
	goto m
}
func Fn53325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, b, H, K, L, N, O, h, P, o, d, q, r, s, Q, R i
	var S, T, U, V, W, k, X, t, e, w, x, y, Y, Z, aa, ab i
	var ac, ad, ae, l, af, z, f, A, C, D, ag, g, c, n, ah, ai i
	var aj, E, ak, al, am, an i
	var F, ao j
	G = m.G0
	b = G - 32
	m.G0 = b
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	K = i(*B(p.Add(a, v(u(l0))+44)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 46, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if H|K|L|N == 0 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	h = 8
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 53, 1))))
	o = O<<(uint(h)%32) | P
	d = *I(p.Add(a, v(u(l0))+48))
	q = 24
	r = 65280
	s = d<<(uint(q)%32) | d&r<<(uint(h)%32) | (i(u(d)>>(uint(h)%32))&r | i(u(d)>>(uint(q)%32)))
	if s == -1 {
		goto d
	}
	if u(o) <= 37 {
		goto e
	}
d:
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if 37 < u((Q+-1)&(l0+48)) {
		g = o
		c = s
		goto b
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if c != -1 {
		goto i
	}
	E = 0
j:
	m.G0 = b + 32
	return E
c:
	S = i(*B(p.Add(a, v(u(l0))+29)))
	T = i(*B(p.Add(a, v(u(l0))+28)))
	U = i(*B(p.Add(a, v(u(l0))+30)))
	V = i(*B(p.Add(a, v(u(l0))+31)))
	if S|T|U|V == 0 {
		goto k
	}
	W = i(*B(p.Add(a, v(u(l0))+36)))
	k = 8
	X = i(*B(p.Add(a, v(u(l0))+37)))
	t = W<<(uint(k)%32) | X
	e = *I(p.Add(a, v(u(l0))+32))
	w = 24
	x = 65280
	y = e<<(uint(w)%32) | e&x<<(uint(k)%32) | (i(u(e)>>(uint(k)%32))&x | i(u(e)>>(uint(w)%32)))
	if y == -1 {
		goto l
	}
	if u(t) <= 37 {
		goto h
	}
l:
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if 37 < u((Y+-1)&(l0+32)) {
		g = t
		c = y
		goto b
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	aa = i(*B(p.Add(a, v(u(l0))+13)))
	ab = i(*B(p.Add(a, v(u(l0))+12)))
	ac = i(*B(p.Add(a, v(u(l0))+14)))
	ad = i(*B(p.Add(a, v(u(l0))+15)))
	if aa|ab|ac|ad == 0 {
		F = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
		g = base.I32_wrap_i64(j(v(F) >> 32))
		c = base.I32_wrap_i64(F)
		goto b
	}
	ae = i(*B(p.Add(a, v(u(l0))+20)))
	l = 8
	af = i(*B(p.Add(a, v(u(l0))+21)))
	z = ae<<(uint(l)%32) | af
	f = *I(p.Add(a, v(u(l0))+16))
	A = 24
	C = 65280
	D = f<<(uint(A)%32) | f&C<<(uint(l)%32) | (i(u(f)>>(uint(l)%32))&C | i(u(f)>>(uint(A)%32)))
	if D == -1 {
		goto m
	}
	if u(z) <= 37 {
		goto g
	}
m:
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((ag+-1)&(l0+16)) <= 37 {
		goto f
	}
	g = z
	c = D
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	*I(p.Add(a, v(u(b))+16)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 57
	*I(p.Add(a, v(u(b))+24)) = 500576
	ao = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = ao
	n = 0
	ah = Fn53750(m, b+16, l2, 4, n, n, b+8, l3, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	E = aj + g + -8
	goto j
}
func Fn55462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, b, e, E, c, F, s, G, f, t, H, K, L, N, d, O i
	var P, g, Q, R, S, T, V, W, w, X, Y, x, y, Z, z, A i
	var aa, q, ab, ac, r, h, ad, B, ae, af, ag, ah, ai, aj, ak, al i
	var am, C, an, l, ao, ap, aq, ar, as, n, at, au, av, aw, ax, ay i
	var o i
	var az, aA, aB j
	_, _, _, _, _, _ = V, ae, ag, aj, al, ax
	D = m.G0
	b = D - 208
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4))) = l0
	if l2 == 0 {
		goto d
	}
	e = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	F = Fn55512(m, c+4, l2, l3)
	a = m.M
	if F == e {
		f = e
		goto b
	}
	if u(l3) < 34 {
		f = e
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(s) < 34 {
		f = e
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = base.B2i32(u(s) <= u(l3)) & base.B2i32(G == 1)
b:
	m.G0 = c + 16
	if f != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 209510
	t = 3863
	Fn52178(m, t, 0, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = t
c:
	m.G0 = b + 208
	return o
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = 578
	*I(p.Add(a, v(u(b))+200)) = 513028
	az = *J(p.Add(a, v(u(b))+200))
	*J(p.Add(a, v(u(b))+24)) = az
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	Fn52839(m, K+32, b+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, k[40]))
	d = Fn55534(m, N, l2, l3, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	g = *I(p.Add(a, k[40]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, g, i(60))
	if Q != 1 {
		goto h
	}
	R = 0
	base.AtomicStore32_8(m, g, i(60), R)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = W + 1
h:
	if d != 0 {
		goto i
	}
	*I(p.Add(a, u(b))) = 393432
	w = 1815
	Fn52178(m, w, 0, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		o = w
		goto c
	}
a:
	return 0
i:
	if l1 != 0 {
		y = l1
		goto j
	}
	Y = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if x == 0 {
		goto e
	}
	y = x
j:
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(6288), 4)))))
	if Z == 0 {
		goto e
	}
	z = 1317
	A = 0
	Fn52178(m, z, A, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = z
k:
	h = Fn52838(m, b+48, 3, 13458)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	B = h + 4
	ae = Fn9639(m, B, 1547454, 21)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = Fn8117(m, B, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	al = Fn59015(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	Fn55461(m, d+180, r, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = C
g:
	*I(p.Add(a, v(u(b))+44)) = 612
	*I(p.Add(a, v(u(b))+40)) = 513028
	aB = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = aB
	ao = *I(p.Add(a, k[40]))
	Fn52839(m, ao+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, k[40]))
	Fn55540(m, aq, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	n = *I(p.Add(a, k[40]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(32), 4))), u(as))
	at = base.AtomicLoad32_8u(m, n, i(60))
	if at != 1 {
		o = l
		goto c
	}
	au = 0
	base.AtomicStore32_8(m, n, i(60), au)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	Fn57688(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = ay + 1
	o = l
	goto c
e:
	if l5 != 0 {
		r = l5
		goto k
	}
	q = Fn55668(m, d, l1, l4, l6)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if q == 0 {
		l = 0
		goto g
	}
	Fn55461(m, d+180, q, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = q
	goto g
f:
	ai = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn59015(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
}
func Fn56285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, L, aI, aJ, N, aK, aL, aM, O, aN, aO, k, aP, aQ, aR, P i
	var aS, aT, aU, Q, aV, aW, l, aX, aY, n, aZ, R, a0, o, a1, T i
	var a2, b, a3, c, U, V, W, q, X, Y, Z, a4, a5, aa, a6, a7 i
	var a8, ab, a9, ba, r, bb, bc, bd, ac, be, bf, bg, ad, bh, bi, s i
	var bj, bk, t, bl, ae, bm, w, bn, af, bo, d, bp, e, ag, ah, ai i
	var x, aj, ak, bq, br, al, am, bs, bt, an, bu, bv, bw, ao, bx, by i
	var y, bz, bA, bB, ap, bC, bD, bE, aq, bF, bG, z, bH, bI, A, bJ i
	var ar, bK, B, bL, as, bM, f, bN, g, at, au, av, C, aw, bO, bP i
	var D, bQ, bR, ax, bS, bT, ay, bU, bV, bW, az, bX, bY, E, bZ, b0 i
	var b1, aA, b2, b3, b4, aB, b5, b6, F, b7, b8, G, b9, aC, ca, H i
	var cb, aD, cc, h, cd, j, aE, aF, aG, J, aH, ce, cf i
	_, _, _, _, _, _, _, _ = aZ, a1, bl, bn, bJ, bL, b9, cb
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	N = m.T0[aJ].(func(*base.Module, i) i)(m, L)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-48)), 0, 4)))
	O = N + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	k = m.T0[aO].(func(*base.Module, i) i)(m, O)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	P = m.T0[aR].(func(*base.Module, i) i)(m, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	Q = P + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	l = m.T0[aW].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	aZ = base.B2i32(n < 0)
	if n < 0 {
		goto g
	}
	R = k
h:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	a1 = base.B2i32(o < 0)
	if o < 0 {
		goto i
	}
	T = l
j:
	a2 = *I(p.Add(a, v(u(l))+4))
	if o < 0 {
		goto k
	}
	b = o
l:
	a3 = *I(p.Add(a, v(u(k))+4))
	if n < 0 {
		goto m
	}
	c = n
n:
	if u(b) < u(c) {
		goto o
	}
	U = c
p:
	V = Fn9463(m, R, T, U)
	a = m.M
	if V != 0 {
		q = V
		goto c
	}
	if c == b {
		q = 0
		goto c
	}
	if u(c) < u(b) {
		goto q
	}
	W = 1
r:
	q = W
c:
	X = 0
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	aa = m.T0[a5].(func(*base.Module, i) i)(m, Z)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+-48)), 0, 4)))
	ab = aa + a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 20, 4)))
	r = m.T0[ba].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 20, 4)))
	ac = m.T0[bd].(func(*base.Module, i) i)(m, Y)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+-48)), 0, 4)))
	ad = ac + bg
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 20, 4)))
	s = m.T0[bi].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	bl = base.B2i32(t < 0)
	if t < 0 {
		goto s
	}
	ae = r
t:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	bn = base.B2i32(w < 0)
	if w < 0 {
		goto u
	}
	af = s
v:
	bo = *I(p.Add(a, v(u(s))+4))
	if w < 0 {
		goto w
	}
	d = w
x:
	bp = *I(p.Add(a, v(u(r))+4))
	if t < 0 {
		goto y
	}
	e = t
z:
	if u(d) < u(e) {
		goto A
	}
	ag = e
B:
	ah = Fn9463(m, ae, af, ag)
	a = m.M
	if ah != 0 {
		x = ah
		goto d
	}
	if e == d {
		x = 0
		goto d
	}
	if u(e) < u(d) {
		goto C
	}
	ai = 1
D:
	x = ai
d:
	aj = 0
	ak = base.I32_extend8_s(base.B2i32(aj < x) - base.B2i32(x < aj))
	if base.I32_extend8_s(base.B2i32(X < q)-base.B2i32(q < X)) < 0 {
		goto E
	}
	if -1 < ak {
		goto b
	}
	bq = *I(p.Add(a, u(l1)))
	br = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = br
	*I(p.Add(a, u(l2))) = bq
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l1)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 20, 4)))
	an = m.T0[bt].(func(*base.Module, i) i)(m, am)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+-48)), 0, 4)))
	ao = an + bw
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	y = m.T0[by].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 20, 4)))
	ap = m.T0[bB].(func(*base.Module, i) i)(m, al)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+-48)), 0, 4)))
	aq = ap + bE
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 20, 4)))
	z = m.T0[bG].(func(*base.Module, i) i)(m, aq)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	bJ = base.B2i32(A < 0)
	if A < 0 {
		goto F
	}
	ar = y
G:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	bL = base.B2i32(B < 0)
	if B < 0 {
		goto H
	}
	as = z
I:
	bM = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto J
	}
	f = B
K:
	bN = *I(p.Add(a, v(u(y))+4))
	if A < 0 {
		goto L
	}
	g = A
M:
	if u(f) < u(g) {
		goto N
	}
	at = g
O:
	au = Fn9463(m, ar, as, at)
	a = m.M
	if au != 0 {
		C = au
		goto e
	}
	if g == f {
		C = 0
		goto e
	}
	if u(g) < u(f) {
		goto P
	}
	av = 1
Q:
	C = av
e:
	aw = 0
	if -1 < base.I32_extend8_s(base.B2i32(aw < C)-base.B2i32(C < aw)) {
		goto b
	}
	bO = *I(p.Add(a, u(l0)))
	bP = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = bP
	*I(p.Add(a, u(l1))) = bO
	return
a:
	return
g:
	R = aY
	goto h
i:
	T = a0
	goto j
k:
	b = a2
	goto l
m:
	c = a3
	goto n
o:
	U = b
	goto p
q:
	W = -1
	goto r
s:
	ae = bk
	goto t
u:
	af = bm
	goto v
w:
	d = bo
	goto x
y:
	e = bp
	goto z
A:
	ag = d
	goto B
C:
	ai = -1
	goto D
b:
	return
E:
	D = *I(p.Add(a, u(l0)))
	if -1 < ak {
		goto R
	}
	bQ = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l0))) = bQ
	*I(p.Add(a, u(l2))) = D
	return
F:
	ar = bI
	goto G
H:
	as = bK
	goto I
J:
	f = bM
	goto K
L:
	g = bN
	goto M
N:
	at = f
	goto O
P:
	av = -1
	goto Q
R:
	bR = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = bR
	*I(p.Add(a, u(l1))) = D
	ax = *I(p.Add(a, u(l2)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 20, 4)))
	ay = m.T0[bT].(func(*base.Module, i) i)(m, ax)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV+-48)), 0, 4)))
	az = ay + bW
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 20, 4)))
	E = m.T0[bY].(func(*base.Module, i) i)(m, az)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 20, 4)))
	aA = m.T0[b1].(func(*base.Module, i) i)(m, D)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+-48)), 0, 4)))
	aB = aA + b4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 20, 4)))
	F = m.T0[b6].(func(*base.Module, i) i)(m, aB)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	b9 = base.B2i32(G < 0)
	if G < 0 {
		goto S
	}
	aC = E
T:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	cb = base.B2i32(H < 0)
	if H < 0 {
		goto U
	}
	aD = F
V:
	cc = *I(p.Add(a, v(u(F))+4))
	if H < 0 {
		goto W
	}
	h = H
X:
	cd = *I(p.Add(a, v(u(E))+4))
	if G < 0 {
		goto Y
	}
	j = G
Z:
	if u(h) < u(j) {
		goto aa
	}
	aE = j
ab:
	aF = Fn9463(m, aC, aD, aE)
	a = m.M
	if aF != 0 {
		J = aF
		goto f
	}
	if j == h {
		J = 0
		goto f
	}
	if u(j) < u(h) {
		goto ac
	}
	aG = 1
ad:
	J = aG
f:
	aH = 0
	if -1 < base.I32_extend8_s(base.B2i32(aH < J)-base.B2i32(J < aH)) {
		goto b
	}
	ce = *I(p.Add(a, u(l1)))
	cf = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = cf
	*I(p.Add(a, u(l2))) = ce
	goto b
S:
	aC = b8
	goto T
U:
	aD = ca
	goto V
W:
	h = cc
	goto X
Y:
	j = cd
	goto Z
aa:
	aE = h
	goto ab
ac:
	aG = -1
	goto ad
}
func Fn56565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, q, r, s, t, w, d, x, g, y, h, z, A, B i
	var C, D, E, F, G, H, K, c, L, N, O, P, k, Q, R, S i
	var T, l, U, V, W, X, Y, Z, aa, ab i
	var e, f, ac, ad, ae, af, ag, ah, ai j
	_, _, _ = B, E, X
	n = m.G0
	b = n - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l1, 1008265, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = e
	*J(p.Add(a, v(u(b))+24)) = e
	t = Fn58678(m, l4, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+20)) = b + 24
	*I(p.Add(a, v(u(b))+16)) = b + 76
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = f
	d = Fn58678(m, l2, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+124)) = d
	if d == 0 {
		goto b
	}
	if d != 32 {
		goto d
	}
	*I(p.Add(a, v(u(b))+112)) = 166
	*I(p.Add(a, v(u(b))+108)) = 506972
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
	*J(p.Add(a, v(u(b))+80)) = ac
	ad = *J(p.Add(a, v(u(b))+108))
	*J(p.Add(a, v(u(b))+8)) = ad
	g = Fn54415(m, b+116, b+8, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ae = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, v(u(b))+96)) = ae
	af = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, u(b))) = af
	h = Fn56960(m, b, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if h == 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(b))+76))
	B = Fn56566(m, A, h, 1, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
e:
	X = Fn56864(m, g+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, Z+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
b:
	m.G0 = b + 176
	return
a:
	return
d:
	*I(p.Add(a, v(u(b))+92)) = 11173724
	*I(p.Add(a, v(u(b))+88)) = 23831
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	c = Fn9012(m, 12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b + 124
	*I(p.Add(a, v(u(c))+4)) = b + 16
	*I(p.Add(a, u(c))) = b + 128
	*I(p.Add(a, v(u(b))+80)) = c
	Fn56884(m, ah, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	T = *I(p.Add(a, v(u(b))+92))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if l == 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(b))+80))
	m.T0[l].(func(*base.Module, i))(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto h
	}
	goto b
c:
	D = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn56864(m, g+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, G+64)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		{
			m.ExcTag = u(D)
			m.ExcVals[0] = v(ag)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if k == 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(b))+80))
	m.T0[k].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
j:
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
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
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
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, d, h, L, k, ab, ac, l, n, c, o, N, q, ad, ae, r i
	var s, t, O, P, Q, R, f, w, S, x, af, ag, y, z, A, C i
	var g, D, T, E, ah, ai, F, G, H, V, W, X, aj, K, ak, e i
	var al, Y, am, an, ao, ap, aq, Z i
	var ar, as, at, au j
	aa = m.G0
	d = aa - 16
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	ar = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(L)+88) <= v(ar) {
		l = h
		n = L
		goto b
	}
	k = Fn59052(m, l2, 88)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	c = 0
e:
	base.MemoryFill(m, c, i(0), i(88))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 28
	*I(p.Add(a, v(u(c))+2)) = 196611
	o = *I(p.Add(a, v(u(l2))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	as = j(*U(p.Add(a, v(u(o))+28)))
	if v(base.I64_extend_i32_u(N)+8) <= v(as) {
		r = o
		s = N
		goto c
	}
	q = Fn59052(m, l2, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	t = 0
g:
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l0<<(uint(O)%32) | l0&P<<(uint(Q)%32) | (i(u(l0)>>(uint(Q)%32))&P | i(u(l0)>>(uint(O)%32)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	*I(p.Add(a, v(u(c))+36)) = 4
	R = 0
	*B(p.Add(a, v(u(c))+32)) = b(R)
	*I(p.Add(a, v(u(c))+28)) = t
	f = *I(p.Add(a, v(u(c))+8))
	w = *I(p.Add(a, v(u(l2))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	at = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(S)+8) <= v(at) {
		y = w
		z = S
		goto h
	}
	x = Fn59052(m, l2, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if x == 0 {
		A = R
		goto i
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = ag
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + 8
	A = y + z
i:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = 0
	*I(p.Add(a, v(u(f))+28)) = 1
	*B(p.Add(a, v(u(f))+24)) = b(C)
	*I(p.Add(a, v(u(f))+20)) = A
	g = *I(p.Add(a, v(u(c))+8))
	D = *I(p.Add(a, v(u(l2))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	au = j(*U(p.Add(a, v(u(D))+28)))
	if v(base.I64_extend_i32_u(T)+8) <= v(au) {
		F = D
		G = T
		goto j
	}
	E = Fn59052(m, l2, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if E == 0 {
		H = C
		goto k
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	F = E
	G = ai
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = G + 8
	H = F + G
k:
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = l1<<(uint(V)%32) | l1&W<<(uint(X)%32) | (i(u(l1)>>(uint(X)%32))&W | i(u(l1)>>(uint(V)%32)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 8))) = 0
	*I(p.Add(a, v(u(g))+48)) = 4
	aj = 0
	*B(p.Add(a, v(u(g))+44)) = b(aj)
	*I(p.Add(a, v(u(g))+40)) = H
	K = 16
l:
	ak = *I(p.Add(a, v(u(c))+8))
	e = ak + K
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	*I(p.Add(a, u(e))) = al<<24 | 4
	Y = e + -4
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(Y))) = am & 16384
	Fn52803(m, 0, d+12, d+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aq = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = (ao*5+ap)<<24&520093696 | aq&-520093697
	Z = K + 20
	if Z != 76 {
		K = Z
		goto l
	}
	m.G0 = d + 16
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + 88
	c = l + n
	goto e
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = k
	n = ac
	goto b
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = s + 8
	t = r + s
	goto g
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = q
	s = ae
	goto c
}
func Fn57088(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var T, d, z, U, e, b, W, g, A, f, B, X, C, c, D, Y i
	var h, E, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, l i
	var F, am, G, an, H, ao, K, ap i
	var n, o, q, aq, r, s, L, ar, N, O, P, as, Q, R, at, au j
	var t, av, w, x, y j
	_, _, _ = am, an, ao
	T = m.G0
	d = T - 16
	m.G0 = d
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	o = j(v(n)>>9) * 496
	z = base.I32_wrap_i64(n) & 511
	if u(z) < 12 {
		q = o
		goto c
	}
	if u(z) < 509 {
		goto i
	}
	q = o + 496
c:
	U = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == U {
		goto d
	}
	b = Fn9646(m, d+4, 412548)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	g = e + 100
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if A == 0 {
		goto e
	}
	f = A
	B = g
j:
	X = Fn15126(m, f+16, b)
	a = m.M
	C = base.I32_extend8_s(X)
	if C < 0 {
		goto k
	}
	c = f
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		f = D
		B = c
		goto j
	}
	if c == g {
		goto e
	}
	Y = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(Y) {
		h = c
		goto m
	}
e:
	h = g
m:
	if h == e+100 {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	m.T0[aa].(func(*base.Module, i))(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
n:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ag {
		goto d
	}
	ah = *I(p.Add(a, u(b)))
	ai = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
d:
	r = l1 + 512
	s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(136), 8)))))
	if v(r) <= v(s+q) {
		goto f
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18471152, 4)))
	*I(p.Add(a, k[42])) = ak + 1
	L = r - s
	ar = base.I64_div_u_s(L, j(496))
	N = Fn57512(m, l0, L+ar<<4+12, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	l = *I(p.Add(a, k[43]))
	if N != 0 {
		goto p
	}
	if l&1024 == 0 {
		goto a
	}
	F = 0
	am = 18449560
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, F, i(18449560), 8)))))
	P = O + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, F, i(18449560), 8))), v(P))
	as = *J(p.Add(a, k[46]))
	if O < as {
		goto a
	}
	*J(p.Add(a, k[46])) = P
a:
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	x = j(v(w)>>9) * 496
	K = base.I32_wrap_i64(w) & 511
	if u(K) < 12 {
		y = x
		goto g
	}
	if u(K) < 509 {
		goto q
	}
	y = x + 496
g:
	if v(r) <= v(y+s) {
		goto f
	}
	Fn58989(m, 261299, 513793, 856)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = n&511 + o + -12
	goto c
o:
	ac = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ad {
		goto r
	}
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
b:
	return
k:
	c = B
	goto l
f:
	m.G0 = d + 16
	return
p:
	if l&2048 == 0 {
		goto h
	}
	G = 0
	an = 18449656
	Q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, G, i(18449656), 8)))))
	R = Q + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, G, i(18449656), 8))), v(R))
	at = *J(p.Add(a, k[44]))
	if Q < at {
		goto h
	}
	*J(p.Add(a, k[44])) = R
h:
	if l&4096 == 0 {
		goto a
	}
	H = 0
	ao = 18449752
	au = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(18449752), 8)))))
	t = au + N
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, H, i(18449752), 8))), v(t))
	av = *J(p.Add(a, k[45]))
	if t <= av {
		goto a
	}
	*J(p.Add(a, k[45])) = t
	goto a
q:
	y = w&511 + x + -12
	goto g
}
func Fn57225(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, D, e, f, o, g, k, E, h, q, r, F, G, d, s, t i
	var w, l, n, c, H, K, x, L, N, O, P, Q, R, S, T, V i
	var y, W, X i
	var Y, z, A j
	_ = E
	C = l4
	D = l5
	if v(l3+-1) <= 8190 {
		goto f
	}
	if 9223372036854775807 <= v(l3) {
		goto g
	}
	if base.B2i32(l3&511 == 0) == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	e = l0 + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto c
	}
	o = e
	g = f
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	E = base.B2i32(u(k) < u(l1))
	if u(k) < u(l1) {
		goto k
	}
	h = g
l:
	if u(k) < u(l1) {
		goto m
	}
	q = 0
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+q)), 0, 4)))
	if r != 0 {
		o = h
		g = r
		goto j
	}
	if h == e {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if u(F) <= u(l1) {
		goto o
	}
c:
	if base.B2i32(l3 == 0) == 0 {
		goto p
	}
	A = 0
q:
	G = *I(p.Add(a, u(l0)))
	if f == 0 {
		l = e
		n = e
		goto d
	}
	d = f
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(s) <= u(l1) {
		goto r
	}
	t = *I(p.Add(a, u(d)))
	if t != 0 {
		d = t
		goto e
	}
	l = d
	n = d
d:
	c = Fn9055(m, 72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l6
	*J(p.Add(a, v(u(c))+56)) = A
	*J(p.Add(a, v(u(c))+48)) = l3
	*J(p.Add(a, v(u(c))+40)) = l2
	*B(p.Add(a, v(u(c))+33)) = b(C)
	*B(p.Add(a, v(u(c))+32)) = b(D)
	*I(p.Add(a, v(u(c))+28)) = l1
	*I(p.Add(a, v(u(c))+24)) = G
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+8)) = n
	K = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if x == 0 {
		goto t
	}
	*I(p.Add(a, v(u(l0))+4)) = x
t:
	L = *I(p.Add(a, v(u(l0))+8))
	Fn13373(m, L, c)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = N + 1
u:
	return
s:
	y = Fn9036(m, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9706628
	Fn9040(m, y, 9706744, 3542)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 1086615, 505583, 126)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 116002, 505583, 122)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1470603, 505583, 116)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1083010, 505583, 115)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1086370, 505583, 114)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 763471, 505583, 113)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 259816, 505583, 112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = o
	goto l
m:
	q = 4
	goto n
p:
	if v(l2) < 2048 {
		goto b
	}
	Y = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	if v(l2) < v(Y) {
		goto b
	}
	if 9223372036854767613 < v(l3+-8192) {
		goto b
	}
	z = l2 + -2048
	if v(9223372036854775806-l3) <= v(z) {
		goto b
	}
	if base.B2i32(l2&511 == 0) == 0 {
		goto v
	}
	A = z + l3
	goto q
w:
	l = d + 4
	n = d
	goto d
r:
	if u(l1) <= u(s) {
		goto u
	}
	w = *I(p.Add(a, v(u(d))+4))
	if w != 0 {
		d = w
		goto e
	}
	goto w
a:
	return
}
func Fn57562(m *base.Module, l0 int32) {
	a := m.M
	var H, c, d, K, L, N, q, O, r, P, Q, R, S, T, g, U i
	var n, V, W, X, Y, Z, aa, s, e, h, ab, t, ac, ad, ae, w i
	var af, ag, ah, ai, x, y, aj, ak, z, al, am, an, ao, A, ap, C i
	var aq, ar, as, at, au, av, aw, ax, ay i
	var D, o, l, f, E, F, az, G, aA, aB, aC j
	_ = aq
	H = m.G0
	c = H - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1100, 4)))
	if K != 0 {
		n = d
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if L != 1 {
		goto d
	}
	N = i(*B(p.Add(a, k[47])))
	if N&255 != 0 {
		goto e
	}
d:
	q = *I(p.Add(a, v(u(d))+560))
	O = *I(p.Add(a, v(u(d))+1096))
	if 1 < u(O) {
		goto f
	}
	r = *I(p.Add(a, v(u(d))+548))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Q = P | 128
	*B(p.Add(a, u(r))) = b(Q)
	g = q
g:
	if g != 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+4))
	n = U
c:
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = D
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = V
	*I(p.Add(a, u(c))) = c + 24
	Fn57564(m, n, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+4))
	C = X
i:
	*I(p.Add(a, v(u(c))+24)) = c
	aq = Fn57563(m, C, c+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 1
	as = *I(p.Add(a, v(u(l0))+4))
	Fn53192(m, as+544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+4))
	Fn53192(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 1104, 4))) = 34676
	*I(p.Add(a, v(u(l0))+4)) = 0
	m.G0 = c + 48
	return
j:
	Fn58989(m, 908080, 507321, 518)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 128745, 507321, 777)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = *I(p.Add(a, k[48]))
	Fn57086(m, c, Y, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aa = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 548, 4)))
	if s == 0 {
		G = o
		goto k
	}
	e = s
	h = g
	l = o
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	t = ab & -16777217
	if t == 0 {
		x = h
		F = l
		goto m
	}
	ac = *I(p.Add(a, k[48]))
	f = Fn57090(m, ac, e, t, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = 508
	if f&E == E {
		goto j
	}
	ae = *I(p.Add(a, v(u(e))+520))
	w = ae & -16777217
	if h != w {
		goto b
	}
	if v(f^o) < 512 {
		goto b
	}
	af = *I(p.Add(a, k[48]))
	Fn57096(m, af, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *I(p.Add(a, k[48]))
	Fn57091(m, ah, l, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = h - w
	F = f
m:
	y = *I(p.Add(a, v(u(e))+516))
	if y != 0 {
		e = y
		h = x
		l = F
		goto l
	}
	az = *J(p.Add(a, u(c)))
	G = az
k:
	aj = *I(p.Add(a, k[48]))
	Fn57094(m, aj, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	aB = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aB
	*J(p.Add(a, v(u(c))+24)) = aA
	z = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = al
	*I(p.Add(a, v(u(c))+20)) = c + 24
	Fn57564(m, z, c+20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, k[48]))
	Fn57095(m, an, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1112, 4)))
	aC = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 1120, 8))) = aC
	C = A
	goto i
f:
	R = Fn54481(m, d+544, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(T)
		g = q + 1
		goto g
	}
a:
	return
}
func Fn58286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, as, c, z, A, at, au, C, av, D, E, aw, ax, ay, d, q i
	var g, F, G, az, aA, aB, K, L, aC, aD, aE, N, aF, O, aG, aH i
	var aI, aJ, aK, P, Q, aL, r, l, R, aM, aN, aO, S, T, V, n i
	var W, X, Y, s, Z, aa, ab, t, w, x, ac, ad, ae, af, ag, aP i
	var ah, ai, aj, ak, aQ, al, y, am, aR, an, o, aS, ao, aT, aU, aV i
	var aW, ap, aX, aY, aZ, a0, a1, a2, a3, aq, a4, a5, a6, a7, a8 i
	var k, e, a9, ar, ba, bb j
	_, _, _, _, _, _, _ = at, aw, az, aC, aM, a1, a7
	f = 0
	as = m.G0
	c = as - 1200
	m.G0 = c
	z = c + 72
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = f
	A = c + 84
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = f
	*J(p.Add(a, v(u(c))+596)) = k
	*I(p.Add(a, v(u(c))+68)) = A
	at = 76
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	C = 1
	av = au + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(av))
	D = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = f
	E = c + 628
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = f
	*J(p.Add(a, v(u(c))+1140)) = k
	*I(p.Add(a, v(u(c))+612)) = E
	aw = 620
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	ay = ax + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(ay))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = f
	*B(p.Add(a, v(u(c))+1154)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4))) = f
	d = c + 64
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	F = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	G = c + 628
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = g
	*I(p.Add(a, u(F))) = G
	az = 556
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aB = aA + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aB))
	*J(p.Add(a, u(d))) = e
	K = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = g
	L = c + 84
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	aC = 12
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aE = aD + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aE))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+36)) = 145
	*I(p.Add(a, v(u(c))+32)) = 511506
	a9 = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = a9
	N = l2 + 472
	Fn58614(m, N, 0, c+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = Fn53755(m, c+64, 8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 256
	aH = Fn54445(m, l2, c+64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn57561(m, c+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+40)) = l2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 48, 4)))
	Q = 1
	aL = P & Q
	*B(p.Add(a, v(u(c))+44)) = b(aL)
	r = c + 48
	l = P & 255
	R = i(u(l)>>(uint(Q)%32)) & 15
	if R != 0 {
		goto c
	}
	ar = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	V = base.I32_wrap_i64(ar) & 131071
	n = base.I32_wrap_i64(j(v(ar) >> 32))
d:
	W = l & 32
	if l&128 != 0 {
		goto e
	}
	X = i(u(W) >> 5)
f:
	Y = n & 131071
	if Y == 16384 {
		t = 0
		goto g
	}
	s = 10
	Z = 0
h:
	aa = Z + 64
	ab = 1
	if u(ab<<(uint(s)%32)) < u(Y) {
		s = s + ab
		Z = aa
		goto h
	}
	t = aa
g:
	if X != 0 {
		goto i
	}
	w = t
j:
	if n&131072 == 0 {
		af = w
		goto k
	}
	x = 10
	ac = 0
l:
	ad = ac + 2
	ae = 1
	if u(ae<<(uint(x)%32)) < u(V) {
		x = x + ae
		ac = ad
		goto l
	}
	af = ad | w
k:
	ag = af | l<<4&3072
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+54)), 0, 1))))
	ah = i(u(ag)>>6) & 15
	if ah != 0 {
		goto m
	}
	ai = 16384
n:
	aj = ai & 130560
	ak = aP<<16&-131072 | aj
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	al = i(u(ag)>>1) & 15
	if al != 0 {
		goto o
	}
	y = ak & 16645632
	am = aj
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(y)
	aR = i(u(y) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+54)), 0, 1))) = b(aR)
	*I(p.Add(a, u(r))) = am | aQ&-131072
	*I(p.Add(a, v(u(c))+60)) = -1
	an = base.B2i32(aH != 0)
	*I(p.Add(a, v(u(c))+56)) = an
	*I(p.Add(a, v(u(c))+28)) = 11196736
	*I(p.Add(a, v(u(c))+24)) = 24142
	o = Fn9012(m, 12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = l3
	*I(p.Add(a, v(u(o))+4)) = an
	*I(p.Add(a, u(o))) = l0
	*I(p.Add(a, v(u(c))+16)) = o
	ao = 16
	aT = Fn58223(m, l0+ao, l1, c+32, c+ao)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto q
	}
	a3 = *I(p.Add(a, v(u(c))+28))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if aq == 0 {
		goto r
	}
	a4 = *I(p.Add(a, v(u(c))+16))
	m.T0[aq].(func(*base.Module, i))(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto s
	}
r:
	a7 = Fn53157(m, c+64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	m.G0 = c + 1200
	return base.B2i32(aT == 10)
a:
	a0 = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn53157(m, c+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
b:
	return 0
c:
	aM = 0
	aN = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	S = (aN | aO<<16) & 131071
	if S != 0 {
		goto t
	}
	T = 147456
u:
	V = i(512) << (uint(R) % 32) & 130048
	n = T
	goto d
t:
	T = S | 131072
	goto u
e:
	X = base.B2i32(W != 0) & i(u(n&131072)>>17)
	goto f
i:
	w = t | 33
	goto j
m:
	ai = i(512) << (uint(ah) % 32)
	goto n
o:
	y = ak | 131072
	am = i(512) << (uint(al) % 32) & 130048
	goto p
q:
	aV = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if ap == 0 {
		goto v
	}
	aX = *I(p.Add(a, v(u(c))+16))
	m.T0[ap].(func(*base.Module, i))(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ak, d, K, L, al, am, an, N, f, ao, O, l, n, P, Q, R i
	var S, ap, aq, o, q, c, ar, T, as, V, at, r, s, W, X, Y i
	var t, au, av, w, x, Z, y, z, A, aw, ax, aa, e, C, ay, D i
	var E, F, ab, ac, ad, ae, af, ag, ah, g, az, aA, k, ai, aj, aB i
	var G, aC, aD j
	_ = al
	ak = m.G0
	d = ak - 16
	m.G0 = d
	K = i(u(l3)>>1) & 15
	if K != 0 {
		goto e
	}
	G = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = G
	O = base.I32_wrap_i64(G) & 131071
	l = base.I32_wrap_i64(j(v(G)>>32)) & 262143
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	Q = l1 << 2
	R = (Q + 35) & -8
	aC = j(*U(p.Add(a, v(u(n))+28)))
	if v(base.I64_extend_i32_u(P)+base.I64_extend_i32_u(R)) <= v(aC) {
		o = n
		q = P
		goto g
	}
	S = Fn59052(m, l5, Q+28)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	o = S
	q = aq
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + R
	c = o + q
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 2))) = h(l)
	ar = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = ar&-131072 | O
	T = c + 26
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	V = 16
	at = i(u(as<<(uint(V)%32)&16515072|l) >> (uint(V) % 32))
	*B(p.Add(a, u(T))) = b(at)
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = l0
	if l3&32 != 0 {
		goto h
	}
	r = 767
i:
	*I(p.Add(a, v(u(c))+16)) = r
	s = *I(p.Add(a, v(u(l5))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	X = r * l1
	Y = (X + 7) & -8
	aD = j(*U(p.Add(a, v(u(s))+28)))
	if v(base.I64_extend_i32_u(W)+base.I64_extend_i32_u(Y)) <= v(aD) {
		w = s
		x = W
		goto c
	}
	t = Fn59052(m, l5, X)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	Z = 0
k:
	*I(p.Add(a, v(u(c))+12)) = Z
	if l1 == 0 {
		goto l
	}
	y = l2
	z = c + 28
	A = 0
m:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = aw + ax*20
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	if u(e) <= 19 {
		goto n
	}
	C = *I(p.Add(a, v(u(c))+16))
	ay = *I(p.Add(a, v(u(c))+12))
	D = *I(p.Add(a, u(aa)))
	E = 11179840
	F = D + e + -20
	ab = 20
o:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ac != ad {
		goto p
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		E = E + ae
		F = F + ae
		ab = af
		goto o
	}
	ag = 0
q:
	if ag != 0 {
		goto r
	}
	k = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = k
	ai = 4
	aj = A + 1
	if l1 != aj {
		y = y + ai
		z = z + ai
		A = aj
		goto m
	}
l:
	m.G0 = d + 16
	return c
e:
	L = i(512) << (uint(K) % 32) & 130048
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = L
	al = 0
	am = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	an = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	N = (am | an<<16) & 131071
	if N != 0 {
		goto s
	}
	f = 147456
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(f)
	ao = i(u(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(ao)
	O = L
	l = f
	goto f
s:
	f = N | 131072
	goto t
a:
	return 0
h:
	r = 3072
	goto i
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = x + Y
	Z = w + x
	goto k
j:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	w = t
	x = av
	goto c
n:
	Fn58989(m, 909212, 504121, 61)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ah = ay + C*A
	if e == 20 {
		goto d
	}
	if C != 3072 {
		goto d
	}
	g = e + -20
	if g == 0 {
		k = g
		goto b
	}
	base.MemoryCopy(m, ah, D, g)
	k = g
	goto b
p:
	ag = ac - ad
	goto q
d:
	az = Fn56663(m, 0, l0, ah, C, d+8, D, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = az
	goto b
}
func Fn58471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, f, r, g, h, s, B, l, C, D, E, F, G i
	var H, K, L, N, O, P, Q, R, c, S, T, V, W, X, Y, Z i
	var d, aa, n, ab, ac, t, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, e, at, o, au, av, w, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, q, x, aN, aO, aP j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, F, H, N, P, Y, ab, ae, ag, aj, am, ar, au, ax, az, aC
	_ = aE
	y = m.G0
	b = y - 8160
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if z == 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	if A == 2 {
		goto g
	}
	f = b + 4164
	r = 0
	g = r
	h = r
h:
	s = 60
	B = base.I32_div_u_s(h, s)
	if g+B*s != 0 {
		goto i
	}
	l = Fn52838(m, b+4160, 2, 12848)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150336
	D = Fn9639(m, f, 1520542, 23)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn54262(m, f, l0+20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn9639(m, f, 373943, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	P = Fn59015(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4160, 8))) = 1000000000
	R = m.G0
	c = R - 16
	m.G0 = c
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[49]))), 0, 8)))
	if q < 1 {
		goto e
	}
	x = base.I64_div_u_s(q, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = x
	aN = x*3294967296 + q
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(aN)
	S = m.G1
j:
	T = Fn9094(m, c, c)
	a = m.M
	if T != -1 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(S+28)), 0, 4)))
	if V == 27 {
		goto j
	}
e:
	m.G0 = c + 16
	W = *I(p.Add(a, v(u(l0))+324))
	if W != 2 {
		g = g + -1
		h = h + 1
		goto h
	}
g:
	Fn54191(m, l0, 0, b+4160, 4000)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn57601(m, b+4160, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Fn52838(m, b+160, 3, 12849)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	n = d + 4
	ab = Fn9639(m, n, 1497618, 29)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	t = b + 4160
	ad = Fn9478(m, t)
	a = m.M
	ae = Fn9639(m, n, t, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn9639(m, n, 1498852, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	am = Fn59015(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn54230(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto k
	}
	Fn58564(m, l0, b+160, 4000)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn57601(m, b+160, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = Fn52838(m, b+8, 3, 12850)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	o = e + 4
	au = Fn9639(m, o, 1497618, 29)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	w = b + 160
	aw = Fn9478(m, w)
	a = m.M
	ax = Fn9639(m, o, w, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = Fn9639(m, o, 1498852, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	aE = Fn59015(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
k:
	aG = Fn58715(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 4 {
		goto l
	}
	Fn58717(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	aJ = Fn58468(m, l0, 0, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 10 {
		goto m
	}
	m.G0 = b + 8160
	return
f:
	Fn58989(m, 207009, 516241, 989)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	L = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn59015(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn59015(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
d:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn59015(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
m:
	Fn58989(m, 795263, 516241, 1034)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, d, D, E, o, F, s, c, g, q, l, G, n, H, K, t i
	var L, N, O, P, Q, R, S, T, w, V, W, x, X, Y, Z, y i
	var z, e, h, A, aa, f, r, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao i
	var ap j
	_ = ag
	C = m.G0
	d = C - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 1039
	*I(p.Add(a, v(u(d))+8)) = 503904
	ap = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = ap
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	Fn52839(m, D+44, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, k[50]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4)))
	if F != 0 {
		goto e
	}
	f = o
	r = 0
d:
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(44), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, f, i(72))
	if ac != 1 {
		goto f
	}
	ad = 0
	base.AtomicStore32_8(m, f, i(72), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = ah + 1
f:
	m.G0 = d + 16
	return r
a:
	return 0
g:
	Fn58989(m, 1076942, 503904, 1070)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1076182, 503904, 1069)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1083177, 503904, 1064)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 773597, 503904, 1063)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1076436, 503904, 1062)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 773548, 503904, 1055)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1076436, 503904, 1054)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	c = o
	g = s
	q = 32
	l = s
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	n = G + q
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-28)), 0, 1))))
	if H != 1 {
		e = c
		h = g
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n+-32)), 0, 4)))
	if K != l0 {
		e = c
		h = g
		goto b
	}
	t = n + -27
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if L != 1 {
		e = c
		h = g
		goto b
	}
	switch l0 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
c:
	W = 0
	*B(p.Add(a, u(t))) = b(W)
	x = c + l0<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 84, 4)))
	*I(p.Add(a, v(u(x))+84)) = X + 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn57688(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *I(p.Add(a, k[50]))
	z = g + 1
	if z != l1 {
		e = y
		h = z
		goto b
	}
	f = y
	r = l1
	goto d
s:
	f = e
	r = h
	goto d
b:
	A = l + 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	if u(A) < u(aa) {
		c = e
		g = h
		q = q + 40
		l = A
		goto n
	}
	goto s
p:
	w = *I(p.Add(a, k[51]))
	if u(w) <= 1 {
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(w+-1) <= u(V) {
		goto g
	}
	goto c
q:
	if l1 != 1 {
		goto k
	}
	if l != 1 {
		goto j
	}
	Q = 0
	R = *I(p.Add(a, k[51]))
	if R == Q {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if S == 0 {
		goto c
	}
	Fn58989(m, 1086191, 503904, 1065)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if l1 != 1 {
		goto m
	}
	if l != 0 {
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if O == 0 {
		goto c
	}
	Fn58989(m, 1086191, 503904, 1056)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 0, 503904, 1049)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58919(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, w, x, y, z, A, h, C, e, l, d, g, D i
	var E, F, n, G, H, f, K, L, N, O, P, Q, R, S, o, c i
	var T, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao i
	var ap, q, aq, ar, as j
	_, _, _, _ = E, P, ae, an
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 2 < u(s) {
		goto b
	}
	Fn58893(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 599
	*I(p.Add(a, v(u(b))+24)) = 338297
	ap = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = ap
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, w+440, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, k[52]))
	q = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, y, i(184), 8))), base.Ui64(j(1))))
	if q&255 != 0 {
		goto d
	}
	Fn58833(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = q
	A = *I(p.Add(a, k[52]))
	h = l0 + 48
	Fn55791(m, A+624, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if e == 1 {
		goto e
	}
	if e == 0 {
		goto c
	}
	if e&1 != 0 {
		goto c
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aq
c:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = l
	d = *I(p.Add(a, k[52]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = g
	if g == l {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = l0
f:
	*I(p.Add(a, v(u(d))+536)) = l0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 540, 4)))
	if D != 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+540)) = l0
g:
	E = 544
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(544), 4)))))
	n = 1
	G = F + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(544), 4))), u(G))
	H = 0
	f = *I(p.Add(a, k[52]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(440), 4))), u(H))
	K = base.AtomicLoad32_8u(m, f, i(468))
	if K != n {
		goto h
	}
	L = 0
	base.AtomicStore32_8(m, f, i(468), L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 444, 4)))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = Q + 1
h:
	R = *I(p.Add(a, k[52]))
	S = i(*B(p.Add(a, v(u(l0))+48)))
	*I(p.Add(a, v(u(b))+28)) = 309
	*I(p.Add(a, v(u(b))+24)) = 500776
	ar = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = ar
	o = R + S*192
	c = o + 704
	Fn52839(m, c, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn58891(m, o+800, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	ah = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(ah))
	ai = base.AtomicLoad32_8u(m, c, i(28))
	if ai != 1 {
		goto b
	}
	aj = 0
	base.AtomicStore32_8(m, c, i(28), aj)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto j
	}
	an = 0
	ao = *I(p.Add(a, k[41]))
	*I(p.Add(a, k[41])) = ao + 1
b:
	m.G0 = b + 32
	return
a:
	return
e:
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(Y))
	Z = base.AtomicLoad32_8u(m, c, i(28))
	if Z != 1 {
		goto k
	}
	aa = 0
	base.AtomicStore32_8(m, c, i(28), aa)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[41])) = af + 1
k:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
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
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, ae, d, C, c, e, D, af, ag, ah, ai, E, aj, ak, g, al i
	var am, an, f, ao, F, n, ap, aq, ar, G, as, K, at, au, av, L i
	var o, N, O, P, Q, R, S, q, r, s, t, w, T, x, W, y i
	var X, Y, Z, aw, aa, ab, ax, ay, ac, az, aA i
	var k, aB, ad, z, A j
	_ = aB
	if l1 == 0 {
		goto c
	}
	l = l0 + 12
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = ae
	C = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l0
	c = d + 8
	base.MemoryFill(m, c, i(0), i(504))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4))) = d + 488
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 453, 1))) = b(e)
	*J(p.Add(a, v(u(c))+56)) = -1
	k = 0
	*J(p.Add(a, v(u(c))+48)) = k
	D = 1
	*B(p.Add(a, v(u(c))+226)) = b(D)
	*B(p.Add(a, v(u(c))+224)) = b(D)
	*I(p.Add(a, v(u(c))+220)) = 2
	*I(p.Add(a, v(u(c))+216)) = 9359917
	*B(p.Add(a, v(u(c))+208)) = b(e)
	*B(p.Add(a, v(u(c))+68)) = b(e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(192), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(112), 4))), u(e))
	*I(p.Add(a, v(u(c))+428)) = e
	*H(p.Add(a, v(u(c))+424)) = h(e)
	*I(p.Add(a, v(u(c))+396)) = e
	*I(p.Add(a, v(u(c))+384)) = e
	*J(p.Add(a, v(u(c))+360)) = k
	*I(p.Add(a, v(u(c))+304)) = -1
	*I(p.Add(a, v(u(c))+296)) = 10
	*B(p.Add(a, v(u(c))+236)) = b(e)
	*I(p.Add(a, v(u(c))+232)) = e
	base.AtomicStore32_8(m, c, i(196), e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 500, 4))) = 91118598
	*B(p.Add(a, v(u(c))+238)) = b(e)
	*B(p.Add(a, v(u(c))+452)) = b(e)
	*J(p.Add(a, v(u(c))+376)) = k
	*I(p.Add(a, v(u(c))+100)) = e
	*I(p.Add(a, v(u(c))+300)) = e
	*J(p.Add(a, v(u(c))+164)) = k
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4)))))
	ag = Fn9565(m)
	a = m.M
	if af == ag {
		goto e
	}
	ah = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), u(ah))
	ai = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+36)) = ai & 536870911
e:
	*I(p.Add(a, v(u(c))+496)) = 0
	aB = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(464), 8))), base.Ui64(j(1))))
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4))), u(E))
	*I(p.Add(a, v(u(d))+252)) = E
	aj = *I(p.Add(a, v(u(d))+44))
	if aj != 0 {
		goto f
	}
	ak = *I(p.Add(a, v(u(d))+40))
	if ak != 0 {
		goto g
	}
	g = Fn9055(m, 140)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = -1
	base.MemoryFill(m, g+4, i(0), i(136))
	*I(p.Add(a, v(u(d))+480)) = g
	am = Fn9060(m, 1, 256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 500, 4))) = am
	f = Fn59055(m, 0, 1024, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	F = f + 16
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ad
	n = f + 24
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = ap
	*I(p.Add(a, u(F))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	ar = aq + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ar))
i:
	G = 0
	*B(p.Add(a, v(u(d))+36)) = b(G)
	*I(p.Add(a, v(u(d))+32)) = G
	*I(p.Add(a, v(u(d))+180)) = f
	z = 0
	*J(p.Add(a, u(c))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d+21)), 0, 8))) = z
	Fn53123(m, c, 77, 503479, 283)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = 0
	*B(p.Add(a, v(u(d))+364)) = b(K)
	*I(p.Add(a, v(u(d))+360)) = K
	A = 0
	*J(p.Add(a, v(u(d))+336)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+344)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+349)), 0, 8))) = A
	Fn53123(m, d+336, 73, 503479, 284)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn57035(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn58928(m, l0+16, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, v(u(l0))+16))
	N = 2
	O = (L - o) >> (uint(N) % 32)
	if O < N {
		goto b
	}
	P = i(u(O+-2) >> 1)
	Q = o + P<<2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = L + -4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if u(R) <= u(q) {
		goto b
	}
	s = P
	w = Q
	x = R
	y = S
	r = s
	t = w
	T = x
	W = y
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = T
	if r == 0 {
		goto k
	}
	X = i(u(r+-1) >> 1)
	Y = o + X<<2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if u(q) < u(Z) {
		s = X
		w = Y
		x = Z
		y = t
		r = s
		t = w
		T = x
		W = y
		goto j
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = q
b:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aa = aw + 512
	*I(p.Add(a, u(l))) = aa
	ab = C + 1
	if ab != l1 {
		d = aa
		C = ab
		goto d
	}
c:
	return
h:
	ac = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 9706628
	Fn9040(m, ac, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1085626, 503479, 273)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1086128, 503479, 272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn61052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, ai, O, P, Q, aj, b, d, e, R, f, t, g, c, w, ak i
	var al, am, an, ao, h, S, C, D, E, T, U, V, W, X, F, o i
	var x, Y, ap, y, aq, G, z, A, j, Z, aa, ar, ab, as, ac, ad i
	var q, ae, af, at, k, l, n, r, ag, J, ah, K, au, L, av, aw i
	var N i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 316, 4)))
	O = l2 + ai
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	Q = *I(p.Add(a, v(u(s))+288))
	if Q != 0 {
		goto j
	}
	J = O
	ah = P
	K = 1
k:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 500, 4)))
	if l3 != J-l2+base.B2i32(au != 0) {
		goto a
	}
	if K == 1 {
		goto l
	}
	if ah&(0-K) != 0 {
		goto a
	}
l:
	L = 0
	if l4 == L {
		N = L
		goto f
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 1))))
	if av == aw {
		N = L
		goto f
	}
a:
	N = 1
f:
	return N
j:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 424, 4)))
	b = l1
	d = O
	e = P
	R = Q
	f = 1
	t = aj
	g = l2
m:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 2))))
	w = i(*H(p.Add(a, u(t))))
	switch w {
	case 0:
		goto g
	default:
	case 3:
		goto n
	case 4:
		goto o
	}
	if 2 < u(w) {
		goto p
	}
	o = b + c
	if w == 1 {
		goto q
	}
	if c != 0 {
		goto r
	}
	z = b
	A = o
d:
	j = A - z
	Z = base.B2i32(255 < u(c)) & base.B2i32(127 < u(j))
	if u(c) <= u(j+Z+1) {
		goto h
	}
	if f&e == 0 {
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Z == 0 {
		goto s
	}
	if j&127|128 != aa {
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if ar != i(u(j)>>7)&255 {
		goto a
	}
	ab = 2
t:
	q = d + ab + j
e:
	ae = f << 1
	if u(ae) < 256 {
		k = q
		l = e
		n = ae
		r = g
		goto b
	}
	af = 1
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	k = q
	l = at
	n = af
	r = g + af
b:
	ag = R + -1
	if ag != 0 {
		b = b + c
		d = k
		e = l
		R = ag
		f = n
		t = t + 32
		g = r
		goto m
	}
	J = k
	ah = l
	K = n
	goto k
g:
	k = d + c
	l = e
	n = f
	r = g
	goto b
h:
	q = d + c
	goto e
n:
	C = 0
	if c == C {
		F = C
		goto i
	}
	D = b
	E = 18527600
	T = c
u:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if U != V {
		goto v
	}
	W = 1
	X = T + -1
	if X != 0 {
		D = D + W
		E = E + W
		T = X
		goto u
	}
	F = C
i:
	if F != 0 {
		goto h
	}
	if f&e != 0 {
		q = d
		goto e
	}
	goto a
o:
	switch c + -9 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
		h = 0
	}
c:
	if h|f&e == 0 {
		goto a
	}
	if h != 0 {
		goto A
	}
	S = d
B:
	q = S
	goto e
z:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = ao
	goto c
y:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	h = am | an<<16
	goto c
x:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	h = al
	goto c
w:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = ak
	goto c
A:
	S = d + c + h + -8
	goto B
v:
	F = U - V
	goto i
p:
	if w != 8 {
		goto g
	}
	if 256 < u(c) {
		goto C
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	k = d + as + 1
	l = e
	n = f
	r = g
	goto b
r:
	y = b
D:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aq != 32 {
		z = y
		A = o
		goto d
	}
	G = y + 1
	if u(G) < u(o) {
		y = G
		goto D
	}
	z = G
	A = o
	goto d
q:
	x = o
E:
	if u(x) <= u(b) {
		goto F
	}
	Y = x + -1
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if ap == 32 {
		x = Y
		goto E
	}
F:
	z = b
	A = x
	goto d
s:
	if aa != j&255 {
		goto a
	}
	ab = 1
	goto t
C:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if 254 < u(ac) {
		goto G
	}
	ad = 1
H:
	k = d + ad + ac
	l = e
	n = f
	r = g
	goto b
G:
	ad = 3
	goto H
}
func Fn63725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, K, g, L, r, N, O, s, h, P, Q, R, S, T, t i
	var V, W, X, w, Y, l, Z, x, aa, ab, y, n, z, A, o, C i
	var D, ac, e, f, ad, d, ae, E, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as i
	var at, au, q, F, av, G j
	_, _, _, _, _ = O, ab, ac, ag, an
	H = m.G0
	c = H - 2240
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	g = K + 1140
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if L&15 != 0 {
		goto d
	}
	r = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if N == r {
		goto e
	}
d:
	O = Fn9547(m, g, 0)
	a = m.M
e:
	s = l1 + 1516
	h = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = h
	if h == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+24, s, h)
f:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))) = b(P)
	*J(p.Add(a, v(u(l0))+224)) = 0
	Q = *I(p.Add(a, v(u(l1))+v(k[53])))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(1500), 4)))))
	if R == 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l1))+v(k[53])))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 1492, 4)))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(6932), 4)))))
	if t == 0 {
		goto a
	}
	V = 0
	*B(p.Add(a, v(u(l0))+232)) = b(V)
	at = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 504, 8)))
	*J(p.Add(a, v(u(l0))+224)) = at
a:
	W = *I(p.Add(a, v(u(l1))+v(k[53])))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(1500), 4)))))
	if X != 0 {
		goto g
	}
	w = 2
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = w
	Y = *I(p.Add(a, v(u(l1))+v(k[53])))
	l = Y + 4
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if Z&15 != 0 {
		goto i
	}
	x = 0
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if aa == x {
		goto j
	}
i:
	ab = Fn9547(m, l, 0)
	a = m.M
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1272, 8))) = 0
	y = 0
	*I(p.Add(a, v(u(l0))+1268)) = y
	n = *I(p.Add(a, v(u(l1))+v(k[53])))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	*I(p.Add(a, v(u(l0))+240)) = z
	if z == y {
		D = n
		goto k
	}
	A = n + 36
	o = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, v(u(l0))+1268)) = o
	if o == 0 {
		goto l
	}
	base.MemoryCopy(m, l0+244, A, o)
l:
	C = *I(p.Add(a, v(u(l1))+v(k[53])))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 1128, 8)))
	*J(p.Add(a, v(u(l0))+1272)) = au
	D = C
k:
	ac = Fn9550(m, D+4)
	a = m.M
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2212, 1))) = b(e)
	*I(p.Add(a, v(u(c))+2208)) = e
	*J(p.Add(a, v(u(c))+2200)) = 0
	*B(p.Add(a, v(u(c))+1176)) = b(e)
	*I(p.Add(a, v(u(c))+1172)) = e
	*I(p.Add(a, v(u(c))+1120)) = e
	base.MemoryFill(m, c+1128, i(0), i(42))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2232)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2224, 8))) = q
	*I(p.Add(a, v(u(c))+2216)) = 255
	f = 0
	*B(p.Add(a, v(u(c))+1092)) = b(f)
	*I(p.Add(a, v(u(c))+1088)) = f
	*J(p.Add(a, v(u(c))+1080)) = q
	*B(p.Add(a, v(u(c))+56)) = b(f)
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, u(c))) = f
	base.MemoryFill(m, c+8, i(0), i(42))
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 8))) = F
	*J(p.Add(a, v(u(c))+1104)) = F
	*I(p.Add(a, v(u(c))+1096)) = 255
	ad = *I(p.Add(a, v(u(l1))+v(k[53])))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 6896, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if ae != 0 {
		goto b
	}
	E = 0
	af = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(E), base.Ui32(i(1))))
	if af == E {
		goto b
	}
m:
	ag = Fn9073(m)
	a = m.M
	ah = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if ah != 0 {
		goto m
	}
b:
	ai = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, c, ai, i(1120))
	aj = *I(p.Add(a, v(u(d))+4))
	base.MemoryCopy(m, c+1120, aj, i(1120))
	ak = *I(p.Add(a, v(u(d))+8))
	if ak != 0 {
		goto n
	}
	al = 0
	base.AtomicStore32_8(m, d, i(12), al)
n:
	am = *I(p.Add(a, v(u(l1))+v(k[53])))
	an = Fn9550(m, am+1140)
	a = m.M
	av = *J(p.Add(a, v(u(c))+1160))
	ao = i(*B(p.Add(a, v(u(c))+1169)))
	if ao != 0 {
		goto o
	}
	G = 0
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 8))) = G
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	Fn44842(m, c+1120, ap, l0+1280, l0+1372, l0+1376, l0+1384, l0+1392)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, k[19]))
	Fn44842(m, c, ar, l0+1408, l0+1500, l0+1504, l0+1512, l0+1520)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	m.G0 = c + 2240
	return
g:
	w = 1
	goto h
o:
	G = av
	goto p
c:
	return
}
func Fn64129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, C, D, g, E, r, F, G, K, c, x, L, N, O, k, P i
	var s, Q, R, S, d, y, z, T, U, V, l, W, t, X, Y, Z i
	var e, A, aa, f i
	var n, w, o j
	q = m.G0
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
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = f
	return 0
e:
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	t = *I(p.Add(a, v(u(l))+4))
	if u(W-t) < 64 {
		goto f
	}
	*I(p.Add(a, v(u(l))+4)) = t + 64
	e = t
g:
	A = 0
	if e == A {
		f = A
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = o
	*I(p.Add(a, v(u(e))+12)) = 0
	*J(p.Add(a, v(u(e))+4)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = o
	aa = 1
	*B(p.Add(a, v(u(e))+52)) = b(aa)
	*I(p.Add(a, v(u(e))+44)) = 967065
	*I(p.Add(a, u(e))) = 11573192
	*I(p.Add(a, v(u(e))+40)) = 11549156
	*I(p.Add(a, v(u(e))+16)) = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = o
	f = e
	goto a
d:
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	s = *I(p.Add(a, v(u(k))+4))
	if u(P-s) < 696 {
		goto h
	}
	*I(p.Add(a, v(u(k))+4)) = s + 696
	d = s
i:
	y = 0
	if d == y {
		f = y
		goto a
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = w
	z = 0
	*I(p.Add(a, v(u(d))+12)) = z
	*J(p.Add(a, v(u(d))+4)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 692, 4))) = z
	*I(p.Add(a, v(u(d))+40)) = 931491
	*I(p.Add(a, u(d))) = 11573120
	T = 1
	*H(p.Add(a, v(u(d))+48)) = h(T)
	*I(p.Add(a, v(u(d))+36)) = 11552320
	*I(p.Add(a, v(u(d))+16)) = d + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = w
	f = d
	goto a
c:
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	r = *I(p.Add(a, v(u(g))+4))
	if u(E-r) < 64 {
		goto j
	}
	*I(p.Add(a, v(u(g))+4)) = r + 64
	c = r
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
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(L)
	*I(p.Add(a, v(u(c))+44)) = 860351
	*I(p.Add(a, u(c))) = 11573004
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = n
	*I(p.Add(a, v(u(c))+40)) = 11559060
	*I(p.Add(a, v(u(c))+16)) = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = n
	f = c
	goto a
j:
	F = Fn52150(m, g, 64)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto k
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	Q = Fn52150(m, k, 696)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		d = Q
		goto i
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = Fn52150(m, l, 64)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		e = X
		goto g
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, C, D, g, E, r, F, G, K, c, x, L, N, O, k, P i
	var s, Q, R, S, d, y, z, T, U, V, l, W, t, X, Y, Z i
	var e, A, aa, f i
	var n, w, o j
	q = m.G0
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
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = f
	return 0
e:
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	t = *I(p.Add(a, v(u(l))+4))
	if u(W-t) < 64 {
		goto f
	}
	*I(p.Add(a, v(u(l))+4)) = t + 64
	e = t
g:
	A = 0
	if e == A {
		f = A
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = o
	*I(p.Add(a, v(u(e))+12)) = 0
	*J(p.Add(a, v(u(e))+4)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = o
	aa = 1
	*B(p.Add(a, v(u(e))+52)) = b(aa)
	*I(p.Add(a, v(u(e))+44)) = 967059
	*I(p.Add(a, u(e))) = 11573472
	*I(p.Add(a, v(u(e))+40)) = 11549156
	*I(p.Add(a, v(u(e))+16)) = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = o
	f = e
	goto a
d:
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	s = *I(p.Add(a, v(u(k))+4))
	if u(P-s) < 696 {
		goto h
	}
	*I(p.Add(a, v(u(k))+4)) = s + 696
	d = s
i:
	y = 0
	if d == y {
		f = y
		goto a
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = w
	z = 0
	*I(p.Add(a, v(u(d))+12)) = z
	*J(p.Add(a, v(u(d))+4)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 692, 4))) = z
	*I(p.Add(a, v(u(d))+40)) = 931491
	*I(p.Add(a, u(d))) = 11573396
	T = 1
	*H(p.Add(a, v(u(d))+48)) = h(T)
	*I(p.Add(a, v(u(d))+36)) = 11552320
	*I(p.Add(a, v(u(d))+16)) = d + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = w
	f = d
	goto a
c:
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	r = *I(p.Add(a, v(u(g))+4))
	if u(E-r) < 64 {
		goto j
	}
	*I(p.Add(a, v(u(g))+4)) = r + 64
	c = r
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
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(L)
	*I(p.Add(a, v(u(c))+44)) = 860351
	*I(p.Add(a, u(c))) = 11573272
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = n
	*I(p.Add(a, v(u(c))+40)) = 11559060
	*I(p.Add(a, v(u(c))+16)) = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = n
	f = c
	goto a
j:
	F = Fn52150(m, g, 64)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto k
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	Q = Fn52150(m, k, 696)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		d = Q
		goto i
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = Fn52150(m, l, 64)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		e = X
		goto g
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, aM, aN, aO, s, aP, aQ, aR, U, o, t, V, aS, W, q i
	var w, X, aT, Y, Z, x, y, aU, z, aa, A, ab, ac, aV, ad, ae i
	var aW, aX, aY, af, aZ, d, a0, a1, ag, C, a2, a3, a4, a5, ah, ai i
	var aj, D, E, ak, a6, F, al, e, a7, a8, G, am, a9, ba, bb, an i
	var bc, g, ao, k, bd, be, bf, ap, aq, bg, bh, ar, bi, K, bj, as i
	var bk, at, bl, L, bm, bn, bo, bp, au, av, aw, N, O, ax, bq, P i
	var ay, f, br, bs, Q, az, bt, bu, bv, aA, bw, l, aB, n, bx, by i
	var bz, aC, aD, bA, bB, aE, bC, R, bD, aF, bE, aG, bF, aH, S, T i
	var bG, bH, aI, bI, bJ, bK, bL, bM, bN, bO, bP, aJ, bQ, r i
	var bR, aK j
	_, _ = bG, bM
	aL = m.G0
	c = aL - 32
	m.G0 = c
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 64, 4)))
	aO = *I(p.Add(a, v(u(l0))+276))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aN+aO<<3)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	m.T0[aQ].(func(*base.Module, i, i))(m, c+20, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = l0 + 492
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if o != 0 {
		goto l
	}
	t = 4
m:
	V = U + t
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+20+t)), 0, 4)))
	if aS == W {
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	w = *I(p.Add(a, v(u(l0))+496))
	if o != 0 {
		goto n
	}
	X = w + 8
o:
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bR
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	*B(p.Add(a, v(u(c))+9)) = b(aT)
	if o != 0 {
		goto p
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(l0))+496)) = Y
	ab = q
	ac = Y
q:
	aV = *I(p.Add(a, u(V)))
	if aV == W {
		goto i
	}
	if l2&1 == 0 {
		af = o
		goto r
	}
	ad = 8
	if o != 0 {
		goto s
	}
	ae = ac + ad
t:
	aW = Fn64455(m, c+ad, ae, s)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto i
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	af = aY
r:
	aZ = *I(p.Add(a, v(u(l0))+472))
	d = aZ + 120
	a0 = *I(p.Add(a, v(u(l0))+8))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 368, 4)))
	if af&255 != 0 {
		goto u
	}
	C = *I(p.Add(a, v(u(l0))+496))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	switch a2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	Fn52199(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	return r
d:
	r = 0
	goto c
k:
	if ag == 0 {
		goto d
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	base.MemoryCopy(m, l1, bQ, ag)
	goto d
w:
	aJ = C + 12
	goto k
i:
	bP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 493, 1))) = b(bP)
	r = 137
	goto c
a:
	aH = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	if aH == 0 {
		goto y
	}
	m.ExcPending = 1
b:
	return 0
l:
	t = 8
	goto m
n:
	X = q + 16
	goto o
p:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if Z != 0 {
		goto z
	}
	x = q
A:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x != aU {
		x = y
		goto A
	}
	A = y
B:
	*I(p.Add(a, v(u(l0))+500)) = A
	ab = A
	ac = w
	goto q
z:
	z = Z
C:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa != 0 {
		z = aa
		goto C
	}
	A = z
	goto B
s:
	ae = ab + 16
	goto t
u:
	L = *I(p.Add(a, v(u(l0))+500))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 1))))
	switch bm {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	Fn52199(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto j
x:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ah = *I(p.Add(a, u(d)))
	if a5 == ah {
		goto G
	}
	ai = 0
	aj = ah
	D = ai
	E = 12
	ak = ai
H:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	F = a6 + E
	al = F + -8
	e = aj + D
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a7 != 1 {
		goto I
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	G = l1 + a8
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if a9 != 1 {
		goto J
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	an = ba | am
K:
	*B(p.Add(a, u(G))) = b(an)
I:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	g = l1 + bc
	ao = F + -4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	switch bd + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
e:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aq = 1
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+aq)), 0, 1))))
	if bg != aq {
		goto P
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	ar = l1 + bh
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bi != 1 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 0
f:
	as = ak + 1
	bk = *I(p.Add(a, v(u(d))+4))
	at = *I(p.Add(a, u(d)))
	if u(as) < u((bk-at)>>4) {
		aj = at
		D = D + 16
		E = E + 12
		ak = as
		goto H
	}
G:
	goto d
v:
	Fn52199(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
J:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	an = bb & (am ^ -1)
	goto K
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = k
	goto e
N:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(k)
	be = i(u(k) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(be)
	bf = i(u(k) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(bf)
	goto e
M:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(k)
	goto e
L:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(k)
	goto e
P:
	K = *I(p.Add(a, u(ao)))
	if K == 0 {
		goto f
	}
	if K == 0 {
		goto f
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	base.MemoryCopy(m, l1+bj, ap, K)
	goto f
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = ap
	goto f
F:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	au = *I(p.Add(a, u(d)))
	if bp == au {
		goto R
	}
	av = 0
	aw = au
	N = av
	O = 12
	ax = av
S:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	P = bq + O
	ay = P + -8
	f = aw + N
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if br != 1 {
		goto T
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	Q = l1 + bs
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bt != 1 {
		goto U
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aA = bu | az
V:
	*B(p.Add(a, u(Q))) = b(aA)
T:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	l = l1 + bw
	aB = P + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	switch bx + -1 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	default:
	}
g:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aD = 1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aD)), 0, 1))))
	if bA != aD {
		goto aa
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	aE = l1 + bB
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bC != 1 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = 0
h:
	aF = ax + 1
	bE = *I(p.Add(a, v(u(d))+4))
	aG = *I(p.Add(a, u(d)))
	if u(aF) < u((bE-aG)>>4) {
		aw = aG
		N = N + 16
		O = O + 12
		ax = aF
		goto S
	}
R:
	goto d
E:
	aJ = L + 20
	goto k
D:
	Fn52199(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto j
U:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aA = bv & (az ^ -1)
	goto V
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	goto g
Y:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	by = i(u(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(by)
	bz = i(u(n) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(bz)
	goto g
X:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(n)
	goto g
W:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	goto g
aa:
	R = *I(p.Add(a, u(aB)))
	if R == 0 {
		goto h
	}
	if R == 0 {
		goto h
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	base.MemoryCopy(m, l1+bD, aC, R)
	goto h
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = aC
	goto h
y:
	S = i(aK)
	m.G0 = c
	T = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 11577276
	*I(p.Add(a, u(T))) = 0
	bG = Fn9026(m, S)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if aI != 2 {
		goto ac
	}
	bI = Fn9042(m, S)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	Fn9043(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	r = bK
	goto c
ac:
	if aI != 1 {
		goto ad
	}
	bM = Fn9042(m, S)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	r = 128
	goto c
ad:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
}
func Fn65805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.M
	var k, s, t, Y, Z, w, d, l, x, e, n, a, F, G, aB, aa i
	var b, ab, y, I, ac, ad, ae, af, J, o, z, ag, K, L, ah, ai i
	var aj, ak, al, q, am, N, A, O, B, f, an, P, ao, c, ap, aq i
	var ar, as, Q, R, at, au, av, S, aw, ax, U, C, D, E, ay, az i
	var V, W, r, X, aC, aA i
	k = l3 + 1
	if k == 0 {
		goto b
	}
	s = 1
	t = l0 + l1 + -2
	Y = s << (uint(l4) % 32)
	Z = s
	w = l4 + s
	d = Y
	l = l4 + -5
	x = i(j(Y) | j(s))
	e = 4
	n = l0
	a = 0
f:
	if Z&1 == 0 {
		goto g
	}
	A = a
	O = l
	B = e
	f = n
c:
	an = 1
	P = i(*T(p.Add(g, base.MemoryEA(m, v(u(l2+A<<(uint(an)%32))), 0, 2))))
	ao = P >> 31
	c = x + (ao - (P ^ ao))
	if c < an {
		aA = -1
		goto h
	}
	ap = 1
	aq = d<<(uint(ap)%32) + (x ^ -1)
	ar = P + ap
	if ar < d {
		goto i
	}
	as = aq
j:
	Q = as + ar
	R = B + w - base.B2i32(Q < aq)
	if d <= c {
		aw = w
		ax = d
		goto k
	}
	at = w
	au = d
l:
	av = at + -1
	S = i(u(au) >> 1)
	if u(c) < u(S) {
		at = av
		au = S
		goto l
	}
	aw = av
	ax = S
k:
	U = i(j(Q<<(uint(B)%32)) + j(O))
	if 17 <= R {
		goto m
	}
	C = U
	D = R
	E = f
n:
	ay = A + 1
	if u(k) <= u(ay) {
		V = C
		W = D
		r = E
		X = c
		goto d
	}
	az = 1
	if c != az {
		Z = base.B2i32(Q != az)
		w = aw
		d = ax
		l = C
		x = c
		e = D
		n = E
		a = ay
		goto f
	}
	V = C
	W = D
	r = E
	X = c
d:
	aC = base.I32_div_s(W+7, i(8))
	if X != 1 {
		goto b
	}
	if l5 != 0 {
		goto o
	}
	if u(t) < u(r) {
		goto a
	}
o:
	*H(p.Add(g, base.MemoryEA(m, v(u(r)), 0, 2))) = h(V)
	aA = r + aC - l0
h:
	return aA
b:
	return -1
a:
	return -70
g:
	if u(k) <= u(a) {
		b = a
		goto e
	}
	F = a
	G = l2 + a<<1
p:
	aB = i(*H(p.Add(g, base.MemoryEA(m, v(u(G)), 0, 2))))
	if aB != 0 {
		b = F
		goto e
	}
	aa = F + 1
	if k != aa {
		F = aa
		G = G + 2
		goto p
	}
q:
	V = l
	W = e
	r = n
	X = x
	goto d
r:
	if u(a+24) <= u(b) {
		goto s
	}
	J = l
	o = n
	z = a
t:
	if u(b) < u(z+3) {
		al = J
		q = e
		am = z
		goto u
	}
	ag = J
	K = e
	L = z
v:
	ah = 3
	ai = i(j(ah<<(uint(K)%32)) + j(ag))
	aj = L + ah
	ak = K + 2
	if u(L+6) <= u(b) {
		ag = ai
		K = ak
		L = aj
		goto v
	}
	al = ai
	q = ak
	am = aj
u:
	N = i(j((b-am)<<(uint(q)%32)) + j(al))
	if 15 <= q {
		goto w
	}
	A = b
	O = N
	B = q + 2
	f = o
	goto c
e:
	if b != k {
		goto r
	}
	goto q
s:
	ab = l
	y = n
	I = a
x:
	if l5 != 0 {
		goto y
	}
	if u(t) < u(y) {
		goto a
	}
y:
	ac = i(j(ab) + j(i(65535)<<(uint(e)%32)))
	*H(p.Add(g, base.MemoryEA(m, v(u(y)), 0, 2))) = h(ac)
	ad = y + 2
	ae = i(u(ac) >> 16)
	af = I + 24
	if u(I+48) <= u(b) {
		ab = ae
		y = ad
		I = af
		goto x
	}
	J = ae
	o = ad
	z = af
	goto t
w:
	if l5 != 0 {
		goto z
	}
	if u(t) < u(o) {
		goto a
	}
z:
	*H(p.Add(g, base.MemoryEA(m, v(u(o)), 0, 2))) = h(N)
	A = b
	O = i(u(N) >> 16)
	B = q + -14
	f = o + 2
	goto c
i:
	as = 0
	goto j
m:
	if l5 != 0 {
		goto A
	}
	if u(t) < u(f) {
		goto a
	}
A:
	*H(p.Add(g, base.MemoryEA(m, v(u(f)), 0, 2))) = h(U)
	C = i(u(U) >> 16)
	D = R + -16
	E = f + 2
	goto n
}
func Fn65968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, ax, C, ay, D, E, e, F, f, az, G, aA, H, J, K, g i
	var h, l, L, n, aB, N, aC, O, P, o, Q, R, q, S, T, V i
	var W, X, Y, aD, Z, r, b, c, aE, aF, s, t, w, aa, x, y i
	var aG, aH, ab, aI, aJ, ac i
	var ad, ae, af, aK, aL, ag, ah, ai, aj, aM, aN, ak, al, z, am, aO j
	var aP, an, ao, A, ap, aq, ar, as, at, aQ, aR, au, av, aw j
	if l2 != 0 {
		goto c
	}
	base.MemoryFill(m, l3, i(0), i(8200))
	d = 0
d:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))))
	C = l3 + ax<<2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = 1
	*I(p.Add(a, u(C))) = ay + D
	E = d + D
	if E != 512 {
		d = E
		goto d
	}
	e = l3 + 4100
	F = l0 + l1
	f = F + -512
e:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	G = e + az<<2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = 1
	*I(p.Add(a, u(G))) = aA + H
	J = f + H
	if u(J) < u(F) {
		f = J
		goto e
	}
	K = 512
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4096, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8196, 4))) = K
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 4096, 4))))
	ae = j(*U(p.Add(a, v(u(l3))+v(k[54]))))
	g = l3
	h = e
	af = 0
	l = 1
f:
	aK = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	aL = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
	ag = aK*ad - aL*ae
	ah = ag >> 63
	ai = ag ^ ah - ah + af
	L = 4
	if i(u(l)>>8) == 0 {
		g = g + L
		h = h + L
		af = ai
		l = l + 1
		goto f
	}
	if base.B2i32(v(j(v(ae*base.I64_extend_i32_s(i(14))*ad)>>4)) <= v(ai)) == 0 {
		goto a
	}
	n = -256
g:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(u(l1)>>1)+n)), 0, 1))))
	N = l3 + 2048 + aB<<2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = 1
	*I(p.Add(a, u(N))) = aC + O
	P = n + O
	if P != 256 {
		n = P
		goto g
	}
	*I(p.Add(a, v(u(l3))+v(k[55]))) = 512
	o = 0
	aj = 0
h:
	Q = l3 + o
	aM = j(*U(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))))
	aN = j(*U(p.Add(a, base.MemoryEA(m, v(u(Q+2048)), 0, 4))))
	ak = (aM - aN) << 9
	al = ak >> 63
	z = ak ^ al - al + aj
	R = o + 4
	if R != 1024 {
		o = R
		aj = z
		goto h
	}
	q = 2048
	am = 0
i:
	S = l3 + q
	aO = j(*U(p.Add(a, base.MemoryEA(m, v(u(S+2052)), 0, 4))))
	aP = j(*U(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))))
	an = (aO - aP) << 9
	ao = an >> 63
	A = an ^ ao - ao + am
	T = q + 4
	if T != 3072 {
		q = T
		am = A
		goto i
	}
	if v(A) < v(z) {
		goto j
	}
	V = 98304
k:
	ap = z - A
	aq = ap >> 63
	if v(ap^aq-aq) < 87381 {
		goto l
	}
	W = V
m:
	return W
a:
	return l1
c:
	base.MemoryFill(m, l3, i(0), i(8200))
	X = (l2 + -1) << 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(k[56]))), 0, 4)))
	m.T0[Y].(func(*base.Module, i, i, i))(m, l3, l0, 8192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	Z = l1 + -8192
	if u(Z) < 8192 {
		goto a
	}
	r = l3 + 4100
	b = 3
	c = 8192
n:
	m.T0[Y].(func(*base.Module, i, i, i))(m, r, l0+c, 8192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(k[57]))), 0, 4)))
	ar = j(*U(p.Add(a, base.MemoryEA(m, v(u(r)), 4096, 4))))
	as = j(*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 4096, 4))))
	s = l3
	t = r
	at = 0
	w = 1
o:
	aQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
	aR = j(*U(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
	au = aQ*ar - aR*as
	av = au >> 63
	aw = au ^ av - av + at
	aa = 4
	if i(u(w)>>(uint(aF)%32)) == 0 {
		s = s + aa
		t = t + aa
		at = aw
		w = w + 1
		goto o
	}
	if base.B2i32(v(j(v(as*base.I64_extend_i32_s(b+14)*ar)>>4)) <= v(aw)) == 0 {
		goto p
	}
	return c
j:
	V = 32768
	goto k
l:
	W = 65536
	goto m
b:
	return 0
p:
	x = 0
q:
	y = l3 + x
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[58]))), 0, 4)))
	*I(p.Add(a, u(y))) = aG + aH
	ab = x + 4
	if ab != 4096 {
		x = ab
		goto q
	}
	aI = *I(p.Add(a, v(u(l3))+v(k[54])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8196, 4)))
	*I(p.Add(a, v(u(l3))+v(k[54]))) = aI + aJ
	ac = c + 8192
	if u(ac) <= u(Z) {
		b = b - base.B2i32(0 < b)
		c = ac
		goto n
	}
	goto a
	goto a
}
func Fn66275(m *base.Module, l0 int32) {
	a := m.M
	var L, c, e, N, O, P, Q, R, T, f, U, V, W, r, X, s i
	var t, Y, g, Z, w, aa, x, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, h, ar, y, as, z, A, C, at, d i
	var au, av, D, aw, k, E, F, l, n, G, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, H, o, q, K, aM, aN, aO j
	_, _, _, _, _ = X, Z, ar, aA, aF
	L = m.G0
	c = L - 128
	m.G0 = c
	e = Fn66335(m, c+40, 514409, 127)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, c+60, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	T = *I(p.Add(a, v(u(c))+60))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c+48, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	r = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = r
	*I(p.Add(a, v(u(c))+108)) = 41
	*I(p.Add(a, v(u(c))+104)) = 1538886
	*I(p.Add(a, v(u(c))+92)) = 18
	*I(p.Add(a, v(u(c))+88)) = 1500581
	*I(p.Add(a, v(u(c))+84)) = 5
	*I(p.Add(a, v(u(c))+80)) = 382592
	*I(p.Add(a, v(u(c))+76)) = r
	*I(p.Add(a, v(u(c))+72)) = 1512439
	X = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	s = f
f:
	*I(p.Add(a, v(u(c))+100)) = s
	if f < 0 {
		goto g
	}
	t = c + 60
h:
	*I(p.Add(a, v(u(c))+96)) = t
	Y = *I(p.Add(a, v(u(c))+52))
	g = i(*S(p.Add(a, v(u(c))+59)))
	Z = base.B2i32(g < 0)
	if g < 0 {
		goto i
	}
	w = g
j:
	*I(p.Add(a, v(u(c))+116)) = w
	aa = *I(p.Add(a, v(u(c))+48))
	if g < 0 {
		goto k
	}
	x = c + 48
l:
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, v(u(c))+120)) = c + 72
	aH = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+16)) = aH
	Fn66493(m, c+28, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto m
	}
	ak = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < ak {
		goto n
	}
	al = *I(p.Add(a, v(u(c))+48))
	am = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, al, am&2147483647)
	a = m.M
n:
	an = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < an {
		goto o
	}
	ao = *I(p.Add(a, v(u(c))+60))
	ap = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
o:
	aq = *I(p.Add(a, v(u(c))+32))
	h = i(*S(p.Add(a, v(u(c))+39)))
	ar = base.B2i32(h < 0)
	if h < 0 {
		goto p
	}
	y = h
q:
	*I(p.Add(a, v(u(c))+76)) = y
	as = *I(p.Add(a, v(u(c))+28))
	if h < 0 {
		goto r
	}
	z = c + 28
s:
	*I(p.Add(a, v(u(c))+72)) = z
	aK = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = aK
	A = 8
	C = c + A
	at = m.G0
	d = at - 32
	m.G0 = d
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aL
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = d + 16
	Fn66351(m, d+A, 7, base.I64_extend_i32_u(av+20), D)
	a = m.M
	H = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(d))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = H
	aw = Fn66350(m, 1, d, D)
	a = m.M
	if aw == 0 {
		goto t
	}
	o = *J(p.Add(a, v(u(d))+8))
	k = base.I32_wrap_i64(o)
	if k == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(d))+16))
	if u(E) < u(k) {
		goto b
	}
	if v(o) < 4294967296 {
		goto b
	}
	F = base.I32_wrap_i64(j(v(o) >> 32))
	l = k
	q = base.I64_extend_i32_s(E - (k + F))
	n = F
u:
	if n == 1 {
		goto v
	}
	K = 128
w:
	aM = K | q&127
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aM)
	G = n + -1
	if G != 0 {
		l = l + 1
		q = j(v(q) >> 7)
		n = G
		goto u
	}
b:
	ax = *I(p.Add(a, v(u(e))+4))
	aN = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 15244, 8))) = aN
x:
	m.G0 = d + 32
	aC = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < aC {
		goto y
	}
	aD = *I(p.Add(a, v(u(c))+28))
	aE = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
y:
	aF = Fn66336(m, e)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = c + 128
		return
	}
a:
	return
c:
	az = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn66336(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
d:
	ag = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	if -1 < ah {
		goto z
	}
	ai = *I(p.Add(a, v(u(c))+60))
	aj = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto c
e:
	s = R
	goto f
g:
	t = T
	goto h
i:
	w = Y
	goto j
k:
	x = aa
	goto l
m:
	ac = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ad {
		goto A
	}
	ae = *I(p.Add(a, v(u(c))+48))
	af = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ae, af&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto d
p:
	y = aq
	goto q
r:
	z = as
	goto s
t:
	ay = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 15248, 4))) = 0
	goto x
v:
	K = 0
	goto w
}
