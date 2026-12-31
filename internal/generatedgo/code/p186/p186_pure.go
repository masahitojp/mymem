package p186

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p185"
	"sync/atomic"
	p "unsafe"
)

func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, f, n, C, D, E, g, F, o, q, G, r, H, K, L i
	var N, d, s, O, P, Q, R, h, T, j, U, t, V, b, k, w i
	var x, W, X, y, Y, Z, l, aa, ab, ac, ad, ae, af, ag, ah, z i
	var ai, aj, ak, e i
	A = m.G0
	c = A - 32
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	if l2 < 1 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		goto d
	}
	n = -1
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+l2+n)), 0, 1))))
	if n < C {
		goto g
	}
d:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 523129, 252, 788014)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 13, 216, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = g
b:
	m.G0 = c + 32
	return e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = f
	o = 0
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	*I(p.Add(a, v(u(c))+20)) = l2
	q = Fn4149(m, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	d = 0
i:
	if l2 == d {
		goto j
	}
	s = f + d
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if O != 128 {
		goto k
	}
	if d == 0 {
		goto e
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+-1)), 0, 1))))
	if 0 <= P {
		goto e
	}
k:
	d = d + 1
	goto i
a:
	return 0
h:
	r = Fn4136(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l0 == 0 {
		goto l
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1109(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = r
l:
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = N + l2
	e = r
	goto b
j:
	if l0 == 0 {
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 0 {
		goto f
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 1))))
	if U&1 != 0 {
		b = j
		goto m
	}
f:
	t = Fn1110(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	b = t
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	w = *I(p.Add(a, u(l1)))
	x = 0
	*I(p.Add(a, v(u(b))+16)) = x
	if k == x {
		goto n
	}
	W = *I(p.Add(a, v(u(b))+12))
	if l2 <= W {
		l = k
		goto o
	}
n:
	*I(p.Add(a, v(u(b))+12)) = 0
	Fn3734(m, k, 523129, 301)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = Fn3730(m, l2, 523129, 302)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y == 0 {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, v(u(b))+20)) = Z | 8
	l = y
o:
	if l2 == 0 {
		goto q
	}
	base.MemoryCopy(m, l, w, l2)
q:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 1))))
	if aa&4 == 0 {
		goto r
	}
	ab = *I(p.Add(a, u(b)))
	Fn3734(m, ab, 523129, 310)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, ad, 523129, 311)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, v(u(b))+20)) = af & -5
r:
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, u(b))) = 0
	if l0 == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
s:
	*I(p.Add(a, u(l1))) = w + l2
	e = b
	goto b
t:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 523129, 282, 788014)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 216, h, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = h
	goto b
e:
	goto t
c:
	e = 0
	goto b
p:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 523129, 327, 788014)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 13, l2, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l0 == 0 {
		goto u
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aj == b {
		goto c
	}
u:
	Fn1109(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, e, d, f, F, G, H, J, K, o, h, L, N, O, j, P i
	var Q, q, r, s, t, k, g, w, x, y, R, S, z, T, U, V i
	var W, X, Y, Z, aa, l, ab, A, ac, ad, ae, af, ag, ah, C, ai i
	var aj, ak, al, am, D, an, ao, ap, n, aq, c i
	_, _, _ = N, P, S
	E = m.G0
	e = E - 16
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = 1
	switch l1 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto c
	case 3, 4, 5, 6, 9:
		goto d
	case 7:
		goto i
	case 8:
		goto j
	case 10:
		goto k
	case 11:
		c = f
		goto b
	default:
	}
	switch l1 + -106 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if l1 == 133 {
		goto c
	}
	if l1 != 128 {
		goto d
	}
g:
	F = Fn9399(m, d, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
b:
	m.G0 = e + 16
	return c
o:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 529692, 284, 304936)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 32, 101, n, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = n
	goto b
d:
	c = 0
	goto b
k:
	ae = Fn9376(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		c = f
		goto b
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 529692, 335, 304936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	ai = m.G4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	Fn2574(m, 2, aj, 1468479, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 529692, 337, 304936)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 32, 524290, D, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = C
	goto b
j:
	*I(p.Add(a, v(u(l0))+24)) = l2
	c = f
	goto b
i:
	ad = *I(p.Add(a, v(u(l0))+24))
	c = ad
	goto b
m:
	if l3 == 0 {
		c = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	c = f
	goto b
n:
	P = Fn1320(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = l2 & 1
	if l2&8 == 0 {
		goto p
	}
	if l2&2 != 0 {
		goto q
	}
	q = 544487
r:
	k = q
e:
	g = 0
s:
	w = k + g
	x = e + 12 + g
	if 3 == g {
		goto t
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if y != 0 {
		goto u
	}
t:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	S = Fn9478(m, w)
	a = m.M
	z = Fn3746(m, l3, e+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 529692, 299, 304936)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = e + 12
	W = m.G4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn2574(m, 2, X, 1425404, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 529692, 302, 304936)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 32, 524290, l, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = l
	goto b
l:
	N = Fn1320(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = l3
	j = 1
	*I(p.Add(a, v(u(l0))+24)) = l2 & j
	*I(p.Add(a, v(u(l0))+20)) = j
	c = j
	goto b
c:
	L = Fn9401(m, d)
	a = m.M
	c = L
	goto b
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if -1 < H {
		goto w
	}
	J = *I(p.Add(a, u(d)))
	h = J
f:
	c = i(u(h)>>4) & 1
	goto b
a:
	return 0
w:
	K = Fn9369(m, d)
	a = m.M
	o = *I(p.Add(a, u(d)))
	if K == 0 {
		h = o
		goto f
	}
	Fn9370(m, d)
	a = m.M
	h = o
	goto f
p:
	r = 6
	s = l2 & r
	if s == r {
		k = 1409946
		goto e
	}
	if s == 0 {
		goto o
	}
	if l2&4 != 0 {
		goto x
	}
	t = 238545
y:
	k = t
	goto e
q:
	q = 1409949
	goto r
x:
	t = 42272
	goto y
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	g = g + 1
	goto s
v:
	A = 1
	*I(p.Add(a, v(u(l0))+20)) = A
	*I(p.Add(a, v(u(l0))+40)) = z
	ac = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = ac & -1
	c = A
	goto b
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, L, N, O, r, P, d, Q, j, R, b, s, S, t, T, e i
	var U, f, V, h, W, w, X, x, Y, Z, g, y, aa, ab, ac, ad i
	var k, z, A, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, l, ax, B, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, C, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, c, D, aW, E, aX, n, F, G, H, o, q, aY, aZ, J i
	var a0 i
	K = Fn2069(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 526294, 511, 144688)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 16, 106, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
i:
	d = 0
	if l4 != 0 {
		b = l4
		s = d
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	j = Fn1416(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if j != 0 {
		b = j
		s = j
		goto d
	}
	return 0
a:
	return 0
d:
	Fn1421(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = Fn1423(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = Fn1423(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = Fn1423(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 148, 4)))
	if x != 0 {
		goto j
	}
	g = w
k:
	y = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aa != 1 {
		k = y
		goto e
	}
	ab = *I(p.Add(a, u(g)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac != 1 {
		k = y
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	k = base.B2i32(ad == 0)
e:
	z = *I(p.Add(a, u(l0)))
	if k == 0 {
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 148, 4)))
	if A == 0 {
		goto m
	}
	if l2 == 0 {
		goto n
	}
	ae = *I(p.Add(a, v(u(l1))+8))
	af = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, l2, ae, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		c = d
		goto b
	}
n:
	if l3 == 0 {
		goto c
	}
	ah = *I(p.Add(a, v(u(l1))+12))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 148, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l0, l3, ah, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	c = d
b:
	if b == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if D == 0 {
		goto o
	}
	*I(p.Add(a, v(u(b))+36)) = D + -1
p:
	Fn1420(m, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return c
j:
	Y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, t, w, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = d
		goto b
	}
	g = t
	goto k
c:
	c = 1
	goto b
l:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 140, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i) i)(m, l0, e, g, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 526294, 561, 144688)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 16, 524291, l, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = l
	goto b
m:
	if l2 == 0 {
		goto r
	}
	am = *I(p.Add(a, v(u(l1))+8))
	an = Fn1369(m, l2, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = d
		goto b
	}
r:
	if l3 == 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(l1))+12))
	aq = Fn1369(m, l3, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto c
	}
	c = d
	goto b
q:
	B = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 144, 4)))
	if ay != 0 {
		goto s
	}
	az = *I(p.Add(a, v(u(B))+132))
	aA = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, l0, f, e, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		c = d
		goto b
	}
t:
	if l2 == 0 {
		goto u
	}
	aF = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 128, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i, i) i)(m, l0, l2, aF, f, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = d
		goto b
	}
u:
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	if aK != 0 {
		goto v
	}
	aL = *I(p.Add(a, v(u(C))+128))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i, i) i)(m, l0, h, f, e, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto g
	}
	c = d
	goto b
s:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aD = Fn1448(m, f, e, aC, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = d
		goto b
	}
	goto t
g:
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = *I(p.Add(a, u(l0)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 128, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i, i, i) i)(m, l0, l3, aR, h, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		c = d
		goto b
	}
	goto c
v:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aP = Fn1447(m, h, f, e, aO, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = d
		goto b
	}
	goto g
f:
	goto p
o:
	aW = *I(p.Add(a, v(u(b))+24))
	E = aW + -1
	*I(p.Add(a, v(u(b))+24)) = E
	aX = *I(p.Add(a, v(u(b))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aX+E<<2)), 0, 4)))
	F = *I(p.Add(a, v(u(b))+32))
	if u(F) <= u(n) {
		goto h
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = n - F
	*I(p.Add(a, v(u(b))+12)) = G + H
	o = H
	q = (G + -1) & 15
w:
	if o == 0 {
		goto h
	}
	if q != 0 {
		goto x
	}
	aY = *I(p.Add(a, v(u(b))+4))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = aZ
	J = 15
y:
	o = o + 1
	q = J
	goto w
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = n
	goto f
x:
	J = q + -1
	goto y
}
func Fn4663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, F, q, aT, ai, aj, ak, z, j, G, H, al, aU, J, aV, aW i
	var aX, am, an, aY, aZ, a0, K, a1, a2, ao, a3, a4, a5, a6, a7, a8 i
	var ap, a9, r, L, s, ba, aq, ar, as, A, k, N, O, at, bb, P i
	var bc, bd, be, au, av, bf, bg, bh, Q, t, R, w, bi, aw, ax, ay i
	var C, l, S, T, az, bj, U, bk, bl, bm, aA, aB, bn, bo, bp, V i
	var bq, br, aC, bs, W, bt, b, bu, aD, bv, X, bw, Y, bx, x, Z i
	var y, by, aE, aF, aG, D, n, aa, ab, aH, bz, ac, bA, bB, bC, aI i
	var aJ, bD, bE, bF, ad, c, d, bG, h, bH, E, bI, bJ, bK, bL, bM i
	var bN, aK, bO, bP, bQ, bR, ae, bS, bT, bU, bV, bW, bX, aL, bY, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aM, e, f, g i
	var aN, cc, aO, cd, af, aP, aQ, aR, ag, ah, ce, cf, aS, cg, ch i
	_, _, _, _ = aU, bb, bj, bz
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = F + -1
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if aT&4 == 0 {
		goto k
	}
	ai = *I(p.Add(a, v(u(o))+8))
	aj = 0
	if aj < ai {
		goto l
	}
	ak = aj
m:
	z = 0
	j = z
	G = z
	H = z
	al = z
n:
	if ak == j {
		goto o
	}
	aU = base.B2i32(q == j)
	if q == j {
		goto p
	}
	J = al
q:
	aV = *I(p.Add(a, u(o)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+G)), 0, 4)))
	aX = Fn1357(m, aW)
	a = m.M
	if q == j {
		goto r
	}
	am = 0
s:
	j = j + 1
	G = G + 4
	H = (J^-1)&32 + H + am
	al = J
	goto n
t:
	a4 = *I(p.Add(a, v(u(l3))+20))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	a6 = Fn1388(m, a4, a5)
	a = m.M
	if 0 < a6 {
		goto u
	}
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 526095, 113, 70367)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ap = 0
	Fn2574(m, 4, 101, ap, ap)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return -1
c:
	if K < 16385 {
		goto t
	}
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 526095, 108, 70367)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ao = 0
	Fn2574(m, 4, 105, ao, ao)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return -1
k:
	if F != 0 {
		goto v
	}
	K = 0
	goto c
l:
	ak = ai
	goto m
o:
	if F != 0 {
		goto w
	}
	an = 0
x:
	K = an
	goto c
p:
	J = -1
	goto q
r:
	am = aX
	goto s
w:
	an = H
	goto x
v:
	aY = *I(p.Add(a, u(o)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+q<<2)), 0, 4)))
	a0 = Fn1357(m, aZ)
	a = m.M
	K = a0 + q<<5
	goto c
a:
	return 0
u:
	r = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = L + -1
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if ba&4 == 0 {
		goto y
	}
	aq = *I(p.Add(a, v(u(r))+8))
	ar = 0
	if ar < aq {
		goto z
	}
	as = ar
A:
	A = 0
	k = A
	N = A
	O = A
	at = A
B:
	if as == k {
		goto C
	}
	bb = base.B2i32(s == k)
	if s == k {
		goto D
	}
	P = at
E:
	bc = *I(p.Add(a, u(r)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+N)), 0, 4)))
	be = Fn1357(m, bd)
	a = m.M
	if s == k {
		goto F
	}
	au = 0
G:
	k = k + 1
	N = N + 4
	O = (P^-1)&32 + O + au
	at = P
	goto B
h:
	W = -1
	bt = *I(p.Add(a, v(u(l3))+4))
	b = Fn1416(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if b != 0 {
		goto H
	}
	aD = 0
	e = W
	f = aD
	g = aD
b:
	if b == 0 {
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aN == 0 {
		goto I
	}
	*I(p.Add(a, v(u(b))+36)) = aN + -1
J:
	Fn1420(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn3736(m, g, f, 526095, 214)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	return e
d:
	if Q < 3073 {
		goto h
	}
	t = *I(p.Add(a, v(u(l3))+24))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = R + -1
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if bi&4 == 0 {
		goto K
	}
	aw = *I(p.Add(a, v(u(t))+8))
	ax = 0
	if ax < aw {
		goto L
	}
	ay = ax
M:
	C = 0
	l = C
	S = C
	T = C
	az = C
N:
	if ay == l {
		goto O
	}
	bj = base.B2i32(w == l)
	if w == l {
		goto P
	}
	U = az
Q:
	bk = *I(p.Add(a, u(t)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+S)), 0, 4)))
	bm = Fn1357(m, bl)
	a = m.M
	if w == l {
		goto R
	}
	aA = 0
S:
	l = l + 1
	S = S + 4
	T = (U^-1)&32 + T + aA
	az = U
	goto N
y:
	if L != 0 {
		goto T
	}
	Q = 0
	goto d
z:
	as = aq
	goto A
C:
	if L != 0 {
		goto U
	}
	av = 0
V:
	Q = av
	goto d
D:
	P = -1
	goto E
F:
	au = be
	goto G
U:
	av = O
	goto V
T:
	bf = *I(p.Add(a, u(r)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+s<<2)), 0, 4)))
	bh = Fn1357(m, bg)
	a = m.M
	Q = bh + s<<5
	goto d
e:
	if V < 65 {
		goto h
	}
	Fn2571(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2573(m, 526095, 120, 70367)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aC = 0
	Fn2574(m, 4, 101, aC, aC)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	return -1
K:
	if R != 0 {
		goto W
	}
	V = 0
	goto e
L:
	ay = aw
	goto M
O:
	if R != 0 {
		goto X
	}
	aB = 0
Y:
	V = aB
	goto e
P:
	U = -1
	goto Q
R:
	aA = bm
	goto S
X:
	aB = T
	goto Y
W:
	bn = *I(p.Add(a, u(t)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+w<<2)), 0, 4)))
	bp = Fn1357(m, bo)
	a = m.M
	V = bp + w<<5
	goto e
H:
	Fn1421(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	X = Fn1423(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Y = Fn1423(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l3))+20))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Z + -1
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if by&4 == 0 {
		goto Z
	}
	aE = *I(p.Add(a, v(u(x))+8))
	aF = 0
	if aF < aE {
		goto aa
	}
	aG = aF
ab:
	D = 0
	n = D
	aa = D
	ab = D
	aH = D
ac:
	if aG == n {
		goto ad
	}
	bz = base.B2i32(y == n)
	if y == n {
		goto ae
	}
	ac = aH
af:
	bA = *I(p.Add(a, u(x)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+aa)), 0, 4)))
	bC = Fn1357(m, bB)
	a = m.M
	if y == n {
		goto ag
	}
	aI = 0
ah:
	n = n + 1
	aa = aa + 4
	ab = (ac^-1)&32 + ab + aI
	aH = ac
	goto ac
f:
	c = base.I32_div_s(ad+7, i(8))
	d = Fn3730(m, c, 526095, 131)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if Y == 0 {
		e = W
		f = c
		g = d
		goto b
	}
	if d == 0 {
		e = W
		f = c
		g = d
		goto b
	}
	h = -1
	switch l4 + h {
	case 0:
		goto ai
	default:
	case 2:
		goto aj
	case 3:
		goto ak
	}
	Fn2571(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn2573(m, 526095, 149, 70367)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aK = 0
	Fn2574(m, 4, 118, aK, aK)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	e = h
	f = c
	g = d
	goto b
Z:
	if Z != 0 {
		goto al
	}
	ad = 0
	goto f
aa:
	aG = aE
	goto ab
ad:
	if Z != 0 {
		goto am
	}
	aJ = 0
an:
	ad = aJ
	goto f
ae:
	ac = -1
	goto af
ag:
	aI = bC
	goto ah
am:
	aJ = ab
	goto an
al:
	bD = *I(p.Add(a, u(x)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+y<<2)), 0, 4)))
	bF = Fn1357(m, bE)
	a = m.M
	ad = bF + y<<5
	goto f
g:
	if ae < 1 {
		e = h
		f = c
		g = d
		goto b
	}
	bS = Fn1374(m, d, c, X)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		e = h
		f = c
		g = d
		goto b
	}
	bU = *I(p.Add(a, v(u(l3))+20))
	bV = Fn1388(m, X, bU)
	a = m.M
	if bV < 0 {
		goto ao
	}
	Fn2571(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn2573(m, 526095, 192, 70367)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = 0
	Fn2574(m, 4, 132, aL, aL)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = h
	f = c
	g = d
	goto b
ai:
	bP = *I(p.Add(a, v(u(l3))+4))
	bQ = Fn4675(m, bP, d, c, l1, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ae = bQ
	goto g
aj:
	bK = Fn4660(m, d, c, l1, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ae = bK
	goto g
ak:
	bH = *I(p.Add(a, v(u(l3))+4))
	E = 0
	bI = Fn4653(m, bH, d, c, l1, l0, E, E, E, E)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ae = bI
	goto g
ao:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 1))))
	if bZ&2 == 0 {
		goto ap
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	b1 = *I(p.Add(a, v(u(l3))+20))
	b2 = Fn1466(m, l3+96, b0, b1, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		e = h
		f = c
		g = d
		goto b
	}
ap:
	b4 = *I(p.Add(a, v(u(l3))+24))
	b5 = *I(p.Add(a, v(u(l3))+20))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	b7 = *I(p.Add(a, v(u(l3))+12))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 24, 4)))
	b9 = m.T0[b8].(func(*base.Module, i, i, i, i, i, i) i)(m, Y, X, b4, b5, b, b6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		e = h
		f = c
		g = d
		goto b
	}
	if 0 <= c {
		goto aq
	}
	aM = -1
ar:
	e = aM
	f = c
	g = d
	goto b
aq:
	cb = Fn1378(m, Y, l2, c, 0, 1)
	a = m.M
	aM = cb
	goto ar
i:
	goto J
I:
	cc = *I(p.Add(a, v(u(b))+24))
	aO = cc + -1
	*I(p.Add(a, v(u(b))+24)) = aO
	cd = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(cd+aO<<2)), 0, 4)))
	aP = *I(p.Add(a, v(u(b))+32))
	if u(aP) <= u(af) {
		goto j
	}
	aQ = *I(p.Add(a, v(u(b))+12))
	aR = af - aP
	*I(p.Add(a, v(u(b))+12)) = aQ + aR
	ag = aR
	ah = (aQ + -1) & 15
as:
	if ag == 0 {
		goto j
	}
	if ah != 0 {
		goto at
	}
	ce = *I(p.Add(a, v(u(b))+4))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = cf
	aS = 15
au:
	ag = ag + 1
	ah = aS
	goto as
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = af
	goto i
at:
	aS = ah + -1
	goto au
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, h, c, D, r, E, F, j, G, H, J, d, K, L, N i
	var s, O, P, Q, R, S, T, k, f, t, U, V, W, X, w, Y i
	var x, y, z, Z, aa, e, A, ab, B, l, n, ac, ad, ae, g, af i
	var ag, ah, ai, o, aj, ak, al, am, an, ao, ap, q, aq, ar, as, at i
	var au, av, aw, ax, ay i
	_, _, _, _, _, _, _, _, _, _, _, _ = E, Q, S, W, Z, af, ah, ak, ao, as, au, ax
	C = m.G0
	b = C - 96
	m.G0 = b
	h = l2 + 2
	c = 0
g:
	if l1 != 0 {
		goto h
	}
	r = -1
i:
	if r <= c {
		goto j
	}
	if c == 0 {
		goto k
	}
	E = Fn1278(m, l0, 9359890)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
k:
	j = 0
	if l1 == j {
		d = j
		goto c
	}
	if c < 0 {
		d = j
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if G <= c {
		d = 0
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+c<<2)), 0, 4)))
	d = J
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = Fn4149(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch L + -164 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = h
	au = Fn1302(m, l0, 1539840, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, u(d)))
	ax = Fn1106(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	c = c + 1
	goto g
j:
	m.G0 = b + 96
	return
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = D
	goto i
a:
	return
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = 9359917
	*I(p.Add(a, v(u(b))+80)) = l2
	S = Fn1302(m, l0, 9325824, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(b))+76)) = V
	*I(p.Add(a, v(u(b))+72)) = U
	*I(p.Add(a, v(u(b))+68)) = 9359917
	*I(p.Add(a, v(u(b))+64)) = h
	W = Fn1302(m, l0, 1561149, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if w != 0 {
		goto n
	}
	x = -1
o:
	y = 9359917
	*I(p.Add(a, v(u(b))+52)) = y
	*I(p.Add(a, v(u(b))+48)) = h
	if 1 < x {
		goto p
	}
	z = y
q:
	*I(p.Add(a, v(u(b))+56)) = z
	Z = Fn1302(m, l0, 1538986, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 0
r:
	A = *I(p.Add(a, v(u(f))+4))
	if A != 0 {
		goto s
	}
	B = -1
t:
	if B <= e {
		goto u
	}
	l = *I(p.Add(a, v(u(f))+4))
	n = 0
	if l == n {
		g = n
		goto e
	}
	if e < 0 {
		g = n
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ac <= e {
		g = 0
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+e<<2)), 0, 4)))
	g = ae
e:
	if e == 0 {
		goto v
	}
	af = Fn1278(m, l0, 1553880)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
v:
	if g != 0 {
		goto w
	}
	ah = Fn1278(m, l0, 1428874)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	e = e + 1
	goto r
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = P
	*I(p.Add(a, v(u(b))+24)) = O
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l2
	Q = Fn1302(m, l0, 172419, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if q == 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(b))+44)) = ar
	*I(p.Add(a, v(u(b))+40)) = aq
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = h
	as = Fn1302(m, l0, 172396, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = Y
	goto o
p:
	z = 202487
	goto q
u:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if an == 0 {
		goto d
	}
	ao = Fn1278(m, l0, 9359890)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
s:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	B = ab
	goto t
w:
	o = Fn5298(m, 0, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	ak = Fn1278(m, l0, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn3734(m, o, 523695, 488)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8616(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, q, l, H, r, d, y, z, K, L, N, A, B, s i
	var O, P, Q, R, S, T, c, h, k, t, n, U, w, e, C, D i
	var V, W, X, E, F, x, Y, Z, aa, ab, ac, o, G i
	var ad, ae j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = b + 344
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 332, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = l0 + 16
	if q != l {
		goto c
	}
	if g != f {
		goto d
	}
	r = g
	d = q
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != d {
		goto f
	}
	A = r
	B = d
	s = d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4))) = A + (B - s)
	*I(p.Add(a, v(u(l0))+8)) = s
	O = *I(p.Add(a, u(l0)))
	c = O
a:
	h = c + 300
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = l0 + 44
	if t != n {
		goto h
	}
	if k != h {
		goto i
	}
	w = k
	e = t
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if C != e {
		goto k
	}
	E = w
	F = e
	x = e
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = E + (F - x)
	o = x
m:
	*I(p.Add(a, v(u(l0))+36)) = o
	if o == n {
		goto b
	}
	Fn9058(m, o)
	a = m.M
b:
	G = *I(p.Add(a, v(u(l0))+4))
	if G == l {
		goto n
	}
	Fn9058(m, G)
	a = m.M
n:
	return l0
c:
	*I(p.Add(a, v(u(b))+332)) = q
	if g != f {
		goto o
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 8))) = ad
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l0))+12)) = l0 + 32
	*I(p.Add(a, v(u(l0))+8)) = l
	c = b
	goto a
d:
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(b))+332)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4))) = b + 360
	*I(p.Add(a, v(u(b))+336)) = f
	H = *I(p.Add(a, v(u(l0))+4))
	r = f
	d = H
	goto e
f:
	z = y - d
	if z == 0 {
		goto p
	}
	base.MemoryCopy(m, r, d, z)
p:
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, v(u(b))+332))
	A = N
	B = L
	s = K
	goto g
o:
	*I(p.Add(a, v(u(l0))+4)) = g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(b))+336)) = Q
	*I(p.Add(a, v(u(l0))+8)) = P
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+340)) = S
	*I(p.Add(a, v(u(l0))+12)) = R
	T = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = T
	c = b
	goto a
h:
	*I(p.Add(a, v(u(c))+288)) = t
	if k != h {
		goto q
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 8))) = ae
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+40)) = l0 + 76
	*I(p.Add(a, v(u(l0))+36)) = n
	goto b
i:
	Fn9058(m, k)
	a = m.M
	*I(p.Add(a, v(u(c))+288)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = c + 332
	*I(p.Add(a, v(u(c))+292)) = h
	U = *I(p.Add(a, v(u(l0))+32))
	w = h
	e = U
	goto j
k:
	D = C - e
	if D == 0 {
		goto r
	}
	base.MemoryCopy(m, w, e, D)
r:
	V = *I(p.Add(a, v(u(l0))+32))
	W = *I(p.Add(a, v(u(l0))+36))
	X = *I(p.Add(a, v(u(c))+288))
	E = X
	F = W
	x = V
	goto l
q:
	*I(p.Add(a, v(u(l0))+32)) = k
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(c))+292)) = Z
	*I(p.Add(a, v(u(l0))+36)) = Y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(c))+296)) = ab
	*I(p.Add(a, v(u(l0))+40)) = aa
	ac = *I(p.Add(a, v(u(l0))+32))
	o = ac
	goto m
}
func Fn9068(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, g, az, W, X, E, Y, Z, aA, L, f, c, l, N, n, O i
	var aB, o, P, aC, aa, aD, s, t, ab, aE, w, ac, ad, x, aF, y i
	var ae, af, z, aG, A, ag, ah, C, aH, ai, h, d, e, aI, F, Q i
	var aJ, aj, ak, al, R, S, G, q, r, H, am, aK, an, ao, ap, aq i
	var aL, D, aM, T, aN, k, ar, as, at, K, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, au, aX, av, U, aY, aZ, aw i
	var a0, ax, a1, a2, V j
	ay = m.G0
	g = ay - 160
	m.G0 = g
	az = m.G1
	W = az + 28
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	Y = X - E
	if 23 < u(Y) {
		goto l
	}
	Z = *I(p.Add(a, v(u(l0))+24))
	if u(X) < u(Z) {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+16))
	o = Z
	P = aA
i:
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+20)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = o
	aC = *I(p.Add(a, u(l0)))
	a0 = *J(p.Add(a, v(u(l0))+8))
	aa = Fn9129(m, aC, P, o, a0, g+12)
	a = m.M
	aD = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, v(u(l0))+28)) = aD
	if aa == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = aa
b:
	aw = 0
n:
	m.G0 = g + 160
	return aw
o:
	aZ = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aZ + l
	goto d
m:
	*I(p.Add(a, v(u(l0))+20)) = 0
	goto d
e:
	*B(p.Add(a, v(u(k))+8)) = b(U)
	*J(p.Add(a, u(k))) = V
	*J(p.Add(a, v(u(l0))+8)) = a1
	aY = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aY + l
	aw = k
	goto n
p:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	au = base.I32_rotl(aW&57344+-8192, i(19))
	if 6 < u(au) {
		av = 0
		goto q
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(au<<2)), 9708272, 4)))
	av = aX
q:
	U = av
	V = a2
	goto e
r:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))))
	ax = *J(p.Add(a, v(u(f))+8))
	a1 = *J(p.Add(a, u(f)))
	t = f + 24
	ab = 0
	if t&3 == ab {
		goto j
	}
	if c == 0 {
		goto j
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aE != 0 {
		goto s
	}
	q = t
	r = c
c:
	H = q
	am = r
t:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if aK != 0 {
		goto u
	}
	ao = H
v:
	if ao == 0 {
		goto w
	}
	*I(p.Add(a, v(u(l0))+20)) = l + E
	goto d
l:
	L = *I(p.Add(a, v(u(l0))+16))
	f = L + E
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	l = c + 24
	if c == 0 {
		*I(p.Add(a, v(u(l0))+20)) = l + E
		goto d
	}
	if u(l) <= u(Y) {
		goto r
	}
	N = *I(p.Add(a, v(u(l0))+24))
	if !(u(N) < u(l)) {
		o = N
		P = L
		goto i
	}
	n = N
x:
	if u(n) < u(l) {
		n = n << 1
		goto x
	}
	O = Fn9061(m, L, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	if O == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = n
	*I(p.Add(a, v(u(l0))+16)) = O
	o = n
	P = O
	goto i
f:
	return 0
w:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aq = c + 10
	if u(ap) < u(aq) {
		goto y
	}
	aL = *I(p.Add(a, v(u(l0))+32))
	k = aL
z:
	ar = (s + -5) & 255
	if i(base.Ui32(i(27))>>(uint(ar)%32))&1 != 0 {
		goto A
	}
	as = s
B:
	if u(ar) < 5 {
		goto C
	}
	at = s
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))) = b(at)
	K = k + 9
	if c == 0 {
		goto E
	}
	base.MemoryCopy(m, K, t, c)
E:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+c)), 0, 1))) = b(aO)
	if ax != 0 {
		U = s
		V = ax
		goto e
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aP != 46 {
		goto g
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 10, 1))))
	if aQ != 46 {
		goto g
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if aR != 0 {
		goto g
	}
	U = s
	V = 0
	goto e
h:
	ao = 0
	goto v
a:
	if h == 0 {
		goto h
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aI == 0 {
		S = d
		G = e
		goto k
	}
	if u(e) < 4 {
		S = d
		G = e
		goto k
	}
	F = d
	Q = e
F:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aj = aJ ^ 0
	ak = -2139062144
	if (16843008-aj|aj)&ak != ak {
		q = F
		r = Q
		goto c
	}
	al = F + 4
	R = Q + -4
	if 3 < u(R) {
		F = al
		Q = R
		goto F
	}
	S = al
	G = R
k:
	if G == 0 {
		goto h
	}
	q = S
	r = G
	goto c
j:
	h = base.B2i32(c != ab)
	d = t
	e = c
	goto a
s:
	w = c + -1
	ac = 0
	ad = base.B2i32(w != ac)
	x = f + 25
	if x&3 == ac {
		h = ad
		d = x
		e = w
		goto a
	}
	if w == 0 {
		h = ad
		d = x
		e = w
		goto a
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aF == 0 {
		q = x
		r = w
		goto c
	}
	y = c + -2
	ae = 0
	af = base.B2i32(y != ae)
	z = f + 26
	if z&3 == ae {
		h = af
		d = z
		e = y
		goto a
	}
	if y == 0 {
		h = af
		d = z
		e = y
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aG == 0 {
		q = z
		r = y
		goto c
	}
	A = c + -3
	ag = 0
	ah = base.B2i32(A != ag)
	C = f + 27
	if C&3 == ag {
		h = ah
		d = C
		e = A
		goto a
	}
	if A == 0 {
		h = ah
		d = C
		e = A
		goto a
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aH == 0 {
		q = C
		r = A
		goto c
	}
	ai = c + -4
	h = base.B2i32(ai != 0)
	d = f + 28
	e = ai
	goto a
u:
	an = am + -1
	if an != 0 {
		H = H + 1
		am = an
		goto t
	}
	goto h
y:
	D = ap
G:
	if u(D) < u(aq) {
		D = D << 1
		goto G
	}
	aM = *I(p.Add(a, v(u(l0))+32))
	T = Fn9061(m, aM, D)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	if T == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+36)) = D
	*I(p.Add(a, v(u(l0))+32)) = T
	k = T
	goto z
A:
	as = -1
	goto B
C:
	at = as
	goto D
g:
	aS = *I(p.Add(a, u(l0)))
	aT = Fn9198(m, aS, K, g+16, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto f
	}
	if aT == 0 {
		goto p
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aV == 44 {
		goto o
	}
	goto b
	goto b
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	if m.Threads != nil {
		m.Threads.RelpathMu.Lock()
		defer m.Threads.RelpathMu.Unlock()
	}
	a := m.M
	var am, c, an, ao, ap, aq, w, ar, as, at, au, av, aw, O, ax, ay i
	var P, e, az, Q, x, q, aA, R, S, y, aB, z, aC, aD, aE, T i
	var U, aF, V, W, aG, A, aH, aI, X, aJ, f, C, Y, D, aK, aL i
	var Z, E, aa, aM, F, g, j, G, r, l, J, aN, s, aO, ab, ac i
	var ad, aP, t, aQ, aR, ae, af, n, d, ag, aS, ah, aT, ai, K, aU i
	var aj, aV, L, aW, aX, aY, N, aZ, a0, a1, ak, al, a2, o i
	_, _, _, _, _, _, _ = as, aw, az, aD, aF, aI, a2
	am = m.G0
	c = am - 256
	m.G0 = c
	an = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643132, 1))))
	if an != 0 {
		goto j
	}
	ao = Fn9204(m, c, 256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto g
	}
	aq = Fn9478(m, c)
	a = m.M
	w = Fn9055(m, aq+1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if w != 0 {
		as = Fn9465(m, w, c)
		a = m.M
	}
	Fn9501(m, 17643144)
	a = m.M
	at = 0
	au = *I(p.Add(a, k[0]))
	*I(p.Add(a, k[0])) = w
	av = i(*B(p.Add(a, k[1])))
	if av == at {
		goto k
	}
	Fn9058(m, au)
	a = m.M
k:
	aw = 0
	O = 1
	*B(p.Add(a, k[1])) = b(O)
	*B(p.Add(a, k[2])) = b(O)
	Fn9502(m, 17643144)
	a = m.M
j:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch ax + -46 {
	case 0:
		goto l
	case 1:
		f = l0
		goto d
	default:
		e = l0
	}
m:
	Fn9501(m, 17643144)
	a = m.M
	az = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17643136, 4)))
	x = *I(p.Add(a, k[0]))
	q = Fn9478(m, x)
	a = m.M
	aA = Fn9478(m, e)
	a = m.M
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+q+-1)), 0, 1))))
	S = base.B2i32(R != 47)
	y = q + aA + S + 1
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17643140, 4)))
	if u(y) <= u(aB) {
		T = Q
		U = x
		goto h
	}
	z = Fn9061(m, Q, y)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if z != 0 {
		goto n
	}
	Fn9502(m, 17643144)
	a = m.M
g:
	aJ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+28)), 0, 4))) = 48
	o = -1
b:
	m.G0 = c + 256
	return o
d:
	C = -1
o:
	Y = 1
	D = C + Y
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+C+Y)), 0, 1))))
	if aK == 47 {
		C = D
		goto o
	}
	Fn9501(m, 17643148)
	a = m.M
	aL = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17643152, 4)))
	if Z != 0 {
		goto p
	}
	Fn9502(m, 17643148)
	a = m.M
q:
	aS = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 4))) = 44
	K = -1
r:
	if K != -1 {
		goto s
	}
	o = -1
	goto b
a:
	return 0
l:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if ay == 47 {
		goto t
	}
	P = 0
u:
	e = l0 + P
	goto m
t:
	P = 2
	goto u
h:
	aF = Fn9465(m, T, U)
	a = m.M
	Fn9502(m, 17643144)
	a = m.M
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if V == 0 {
		goto e
	}
	if V != 46 {
		goto i
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if W == 0 {
		goto e
	}
	if W != 47 {
		goto i
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if aG == 0 {
		goto e
	}
i:
	A = *I(p.Add(a, k[3]))
	if R == 47 {
		goto v
	}
	aH = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(A+q)), 0, 2))) = h(aH)
v:
	aI = Fn9465(m, A+q+S, e)
	a = m.M
	f = A
	goto d
n:
	aD = 0
	*I(p.Add(a, k[4])) = y
	*I(p.Add(a, k[3])) = z
	aE = *I(p.Add(a, k[0]))
	T = z
	U = aE
	goto h
e:
	X = *I(p.Add(a, k[3]))
	if X != 0 {
		f = X
		goto d
	}
	goto g
s:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aV = Fn9478(m, aj)
	a = m.M
	L = aV + 1
	if u(aU) < u(L) {
		goto w
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = aj
	al = aW
x:
	a2 = Fn9465(m, al, ak)
	a = m.M
	o = K
	goto b
y:
	ah = f + n
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if aT != 0 {
		goto z
	}
	ai = 1409169
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ai
	K = d
	goto r
p:
	E = f + D
	aa = -1
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17643156, 4)))
	F = Z
	g = aL
	j = aa
B:
	G = aM + F<<3
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G+-8)), 0, 4)))
	l = Fn9478(m, r)
	a = m.M
	if j == -1 {
		goto C
	}
	if u(l) <= u(g) {
		n = g
		d = j
		goto c
	}
C:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if l != 0 {
		goto D
	}
	if J != 47 {
		goto f
	}
D:
	aN = Fn9463(m, E, r, l)
	a = m.M
	if aN != 0 {
		n = g
		d = j
		goto c
	}
	if l == 0 {
		goto E
	}
	s = l
F:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+-1+s)), 0, 1))))
	if aO != 47 {
		ac = s
		goto G
	}
	ab = s + -1
	if ab != 0 {
		s = ab
		goto F
	}
	ac = 0
G:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+ac)), 0, 1))))
	if ad == 0 {
		goto H
	}
	if ad != 47 {
		n = g
		d = j
		goto c
	}
H:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(G+-4)), 0, 4)))
	t = D + l + 1
I:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aa+t)), 0, 1))))
	if aQ == 47 {
		t = t + 1
		goto I
	}
	ae = t + -1
	af = aP
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = r
	n = ae
	d = af
c:
	ag = F + -1
	if ag != 0 {
		F = ag
		g = n
		j = d
		goto B
	}
	Fn9502(m, 17643148)
	a = m.M
	if d != -1 {
		goto y
	}
	goto q
f:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(G+-4)), 0, 4)))
	ae = 0
	af = aR
	goto J
E:
	if J == 0 {
		goto f
	}
	if J != 47 {
		n = g
		d = j
		goto c
	}
	goto f
z:
	ai = ah
	goto A
w:
	if l4 == 0 {
		aX = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aX+28)), 0, 4))) = 68
		o = -1
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	N = Fn9061(m, aY, L)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if N == 0 {
		a0 = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(a0+28)), 0, 4))) = 48
		o = -1
		goto b
	}
	*I(p.Add(a, u(l3))) = L
	*I(p.Add(a, u(l2))) = N
	a1 = *I(p.Add(a, u(c)))
	ak = a1
	al = N
	goto x
}
func Fn10584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cF, f, o, cG, e, bn, bo, cH, ai, aj, cI, cJ, cK, bp, bq, br i
	var Q, R, bs, bt, aO, cL, A, cM, ak, r, aP, aQ, cN, C, cO, al i
	var aR, s, aS, D, bu, cP, aT, E, bv, cQ, am, aU, cR, bw, bx, S i
	var by, T, bz, an, ao, ap, U, cS, bA, bB, cT, aV, bC, cU, bD, bE i
	var bF, cV, cW, bG, aq, cX, bH, V, cY, cZ, ar, c0, bI, k, l, as i
	var c1, d, bJ, bK, c2, bL, c3, c4, bM, bN, c5, bO, c6, c7, bP, bQ i
	var c8, bR, c9, da, bS, bT, bU, aW, c, aX, g, aY, aZ, a0, a1, a2 i
	var at, a3, bV, bW, db, au, av, dc, dd, de, bX, bY, bZ, W, X, b0 i
	var b1, a4, df, F, dg, aw, t, a5, a6, dh, G, di, ax, a7, w, a8 i
	var H, b2, dj, a9, K, b3, dk, ay, ba, dl, b4, b5, Y, b6, Z, b7 i
	var az, aA, aB, aa, dm, b8, b9, dn, bb, ca, do, cb, cc, dp, dq, cd i
	var aC, dr, ce, bc, bd, aD, q, x, cf, cg, ab, aE, ds, aF, dt, du i
	var dv, ch, ci, cj, ac, ad, ck, cl, be, dw, L, dx, aG, y, bf, bg i
	var dy, N, dz, aH, bh, z, bi, O, cm, dA, bj, P, cn, dB, aI, bk i
	var dC, co, cp, ae, cq, af, cr, aJ, aK, aL, ag, dD, cs, ct, dE, bl i
	var cu, dF, cv, cw, dG, dH, aM, dI, cx, cy, n, ah, dJ, dK, cz, aN i
	var dL, cA, cB, bm, cC, cD, cE, h i
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 j
	_, _, _, _, _, _ = c3, c4, c6, c7, c9, da
	cF = m.G0
	f = cF - 64
	m.G0 = f
	o = 1
	cG = base.I32_div_s(l1-l0, i(56))
	switch cG {
	case 0, 1:
		h = o
		goto a
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	}
	bS = l0 + 112
	Fn10583(m, l0, l0+56, bS)
	a = m.M
	bT = l0 + 168
	if bT == l1 {
		h = o
		goto a
	}
	bU = f + 28
	aW = 0
	aX = bT
	aY = bS
	a0 = aW
	a2 = aW
	a3 = aW
	c = aX
	g = aY
	aZ = a0
	a1 = a2
	at = a3
B:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if bV == bW {
		goto C
	}
	if u(bW) < u(bV) {
		goto f
	}
	bm = at
g:
	cC = 56
	cD = 1
	cE = c + cC
	if cE != l1 {
		aX = cE
		aY = c
		a0 = aZ + cC
		a2 = a1 + cD
		a3 = bm
		c = aX
		g = aY
		aZ = a0
		a1 = a2
		at = a3
		goto B
	}
	h = cD
a:
	m.G0 = f + 64
	return h
A:
	Fn10582(m, l0, l0+56, l0+112, l0+168, l1+-56)
	a = m.M
	h = o
	goto a
z:
	k = l0 + 56
	l = l0 + 112
	as = l1 + -56
	c1 = m.G0
	d = c1 - 64
	m.G0 = d
	Fn10583(m, l0, k, l)
	a = m.M
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bJ == bK {
		goto D
	}
	if u(bK) < u(bJ) {
		goto h
	}
b:
	m.G0 = d + 64
	h = o
	goto a
y:
	Fn10583(m, l0, l0+56, l1+-56)
	a = m.M
	h = o
	goto a
x:
	e = l1 + -56
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-44)), 0, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if bn == bo {
		goto E
	}
	if !(u(bo) < u(bn)) {
		h = o
		goto a
	}
F:
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = dM
	dN = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = dN
	bF = f + 28
	base.MemoryCopy(m, bF, l0+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = bF
	if l0 == e {
		goto G
	}
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l0))) = dO
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = cV
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	*B(p.Add(a, v(u(l0))+12)) = b(cW)
	bG = 20
	aq = bG
H:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(e+aq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 0, 4))) = cX
	bH = aq + 4
	if bH != 56 {
		aq = bH
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + bG
G:
	V = f + 8
	if e == V {
		goto I
	}
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = dP
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = cY
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(cZ)
	ar = 20
J:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(V+ar)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+ar)), 0, 4))) = c0
	bI = ar + 4
	if bI != 56 {
		ar = bI
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = l1 + -36
I:
	h = o
	goto a
E:
	cH = *I(p.Add(a, v(u(l0))+4))
	ai = 8
	aj = 9
	cI = base.I32_div_s(cH+ai, aj)
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	cK = base.I32_div_s(cJ+ai, aj)
	bp = *I(p.Add(a, u(l0)))
	bq = base.I32_div_s(bp+ai, aj)
	br = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bs = *I(p.Add(a, u(e)))
	bt = base.I32_div_s(bs+ai, aj)
	aO = R + bt<<(uint(br)%32)
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if cL != 0 {
		r = R
		aP = bt
		goto K
	}
	if bs < 1 {
		ak = R
		goto i
	}
	A = R + 4
L:
	if u(aO) <= u(A) {
		ak = A
		goto i
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if cM == 0 {
		A = A + 4
		goto L
	}
	ak = A
i:
	r = ak
	aP = (aO - ak) >> 2
K:
	aQ = Q + bq<<(uint(br)%32)
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if cN != 0 {
		aR = bq
		s = Q
		goto M
	}
	if bp < 1 {
		al = Q
		goto j
	}
	C = Q + 4
N:
	if u(aQ) <= u(C) {
		al = C
		goto j
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if cO == 0 {
		C = C + 4
		goto N
	}
	al = C
j:
	aR = (aQ - al) >> 2
	s = al
M:
	if aR <= aP {
		goto O
	}
	aV = 1
k:
	bC = aV
P:
	cU = i(*B(p.Add(a, v(u(e))+12)))
	if cU == bC {
		goto Q
	}
	bD = -1
R:
	bE = bD
S:
	if -1 < bE {
		h = o
		goto a
	}
	goto F
O:
	if aR != aP {
		goto l
	}
	aS = cK<<2 + -4
T:
	D = aO + aS
	bu = base.B2i32(u(D) < u(r))
	if u(D) < u(r) {
		goto U
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if cP == 0 {
		aS = aS + -4
		goto T
	}
U:
	aT = cI<<2 + -4
V:
	E = aQ + aT
	bv = base.B2i32(u(E) < u(s))
	if u(E) < u(s) {
		goto W
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if cQ == 0 {
		aT = aT + -4
		goto V
	}
W:
	if u(r) <= u(D) {
		goto X
	}
	an = r
	ao = s
	ap = bu
	U = bv
c:
	if ap != 0 {
		goto Y
	}
	if U != 0 {
		goto l
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bA = an
	bB = cS
Z:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	aV = base.B2i32(cT < bB)
	goto k
l:
	bC = 0
	goto P
Y:
	if U != 0 {
		goto aa
	}
	aV = 1
	goto k
X:
	if u(E) < u(s) {
		an = r
		ao = s
		ap = bu
		U = bv
		goto c
	}
	am = r
	aU = s
ab:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if cR != bw {
		bA = am
		bB = bw
		goto Z
	}
	bx = 4
	S = aU + bx
	by = base.B2i32(u(E) < u(S))
	T = am + bx
	bz = base.B2i32(u(D) < u(T))
	if u(D) < u(T) {
		an = T
		ao = S
		ap = bz
		U = by
		goto c
	}
	if u(S) <= u(E) {
		am = T
		aU = S
		goto ab
	}
	an = T
	ao = S
	ap = bz
	U = by
	goto c
aa:
	bE = 0
	goto S
Q:
	bD = 1
	goto R
h:
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = dQ
	dR = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = dR
	bL = d + 28
	base.MemoryCopy(m, bL, l0+132, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = bL
	c3 = Fn9901(m, l, as)
	a = m.M
	c4 = Fn9901(m, as, d+8)
	a = m.M
	bM = i(*B(p.Add(a, v(u(l))+12)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bM == bN {
		goto ac
	}
	if u(bN) < u(bM) {
		goto m
	}
	goto b
D:
	c2 = Fn52037(m, as, l, 0)
	a = m.M
	if -1 < c2 {
		goto b
	}
	goto h
m:
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = dS
	dT = *J(p.Add(a, u(k)))
	*J(p.Add(a, v(u(d))+8)) = dT
	bO = d + 28
	base.MemoryCopy(m, bO, l0+76, i(36))
	*I(p.Add(a, v(u(d))+24)) = bO
	c6 = Fn9901(m, k, l)
	a = m.M
	c7 = Fn9901(m, l, d+8)
	a = m.M
	bP = i(*B(p.Add(a, v(u(k))+12)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if bP == bQ {
		goto ad
	}
	if u(bQ) < u(bP) {
		goto n
	}
	goto b
ac:
	c5 = Fn52037(m, l, k, 0)
	a = m.M
	if -1 < c5 {
		goto b
	}
	goto m
n:
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = dU
	dV = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(d))+8)) = dV
	bR = d + 28
	base.MemoryCopy(m, bR, l0+20, i(36))
	*I(p.Add(a, v(u(d))+24)) = bR
	c9 = Fn9901(m, l0, k)
	a = m.M
	da = Fn9901(m, k, d+8)
	a = m.M
	goto b
ad:
	c8 = Fn52037(m, k, l0, 0)
	a = m.M
	if -1 < c8 {
		goto b
	}
	goto n
f:
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = dW
	dX = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = dX
	base.MemoryCopy(m, bU, l0+188+a1*56, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = bU
	if c == g {
		goto ae
	}
	dY = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(c))) = dY
	dp = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(c))+8)) = dp
	dq = i(*B(p.Add(a, v(u(g))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(dq)
	cd = 20
	aC = cd
af:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(g+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 4))) = dr
	ce = aC + 4
	if ce != 56 {
		aC = ce
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + cd
ae:
	bc = aZ
	bd = g
ag:
	aD = l0 + bc
	q = aD + 56
	x = aD + 112
	cf = i(*B(p.Add(a, v(u(f))+20)))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+68)), 0, 1))))
	if cf != cg {
		goto ah
	}
	ab = 8
	aE = f + ab
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aF = 9
	dt = base.I32_div_s(ds+ab, aF)
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	dv = base.I32_div_s(du+ab, aF)
	ch = *I(p.Add(a, u(q)))
	ci = base.I32_div_s(ch+ab, aF)
	cj = 2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	ck = *I(p.Add(a, u(aE)))
	cl = base.I32_div_s(ck+ab, aF)
	be = ad + cl<<(uint(cj)%32)
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if dw != 0 {
		y = ad
		bf = cl
		goto ai
	}
	if ck < 1 {
		aG = ad
		goto o
	}
	L = ad + 4
aj:
	if u(be) <= u(L) {
		aG = L
		goto o
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if dx == 0 {
		L = L + 4
		goto aj
	}
	aG = L
o:
	y = aG
	bf = (be - aG) >> 2
ai:
	bg = ac + ci<<(uint(cj)%32)
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if dy != 0 {
		bh = ci
		z = ac
		goto ak
	}
	if ch < 1 {
		aH = ac
		goto p
	}
	N = ac + 4
al:
	if u(bg) <= u(N) {
		aH = N
		goto p
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if dz == 0 {
		N = N + 4
		goto al
	}
	aH = N
p:
	bh = (bg - aH) >> 2
	z = aH
ak:
	if bh <= bf {
		goto am
	}
	bl = 1
q:
	cu = bl
an:
	dF = i(*B(p.Add(a, v(u(aE))+12)))
	if dF == cu {
		goto ao
	}
	cv = -1
ap:
	cw = cv
aq:
	if -1 < cw {
		n = x
		goto r
	}
ar:
	if x == q {
		goto as
	}
	dZ = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = dZ
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = dG
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))) = b(dH)
	aM = 20
at:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(q+aM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+aM)), 0, 4))) = dI
	cx = aM + 4
	if cx != 56 {
		aM = cx
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = aD + 132
as:
	cy = bc + -56
	if cy != -112 {
		bc = cy
		bd = bd + -56
		goto ag
	}
	n = l0
r:
	ah = f + 8
	if n == ah {
		goto au
	}
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d0
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = dJ
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))) = b(dK)
	cz = 20
	aN = cz
av:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(ah+aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+aN)), 0, 4))) = dL
	cA = aN + 4
	if cA != 56 {
		aN = cA
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = n + cz
au:
	cB = at + 1
	if cB != 8 {
		bm = cB
		goto g
	}
	h = base.B2i32(c+56 == l1)
	goto a
C:
	db = *I(p.Add(a, v(u(g))+4))
	au = 8
	av = 9
	dc = base.I32_div_s(db+au, av)
	dd = *I(p.Add(a, v(u(c))+4))
	de = base.I32_div_s(dd+au, av)
	bX = *I(p.Add(a, u(g)))
	bY = base.I32_div_s(bX+au, av)
	bZ = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	b0 = *I(p.Add(a, u(c)))
	b1 = base.I32_div_s(b0+au, av)
	a4 = X + b1<<(uint(bZ)%32)
	df = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if df != 0 {
		t = X
		a5 = b1
		goto aw
	}
	if b0 < 1 {
		aw = X
		goto s
	}
	F = X + 4
ax:
	if u(a4) <= u(F) {
		aw = F
		goto s
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if dg == 0 {
		F = F + 4
		goto ax
	}
	aw = F
s:
	t = aw
	a5 = (a4 - aw) >> 2
aw:
	a6 = W + bY<<(uint(bZ)%32)
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if dh != 0 {
		a7 = bY
		w = W
		goto ay
	}
	if bX < 1 {
		ax = W
		goto t
	}
	G = W + 4
az:
	if u(a6) <= u(G) {
		ax = G
		goto t
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if di == 0 {
		G = G + 4
		goto az
	}
	ax = G
t:
	a7 = (a6 - ax) >> 2
	w = ax
ay:
	if a7 <= a5 {
		goto aA
	}
	bb = 1
u:
	ca = bb
aB:
	do = i(*B(p.Add(a, v(u(c))+12)))
	if do == ca {
		goto aC
	}
	cb = -1
aD:
	cc = cb
aE:
	if -1 < cc {
		bm = at
		goto g
	}
	goto f
aA:
	if a7 != a5 {
		goto v
	}
	a8 = de<<2 + -4
aF:
	H = a4 + a8
	b2 = base.B2i32(u(H) < u(t))
	if u(H) < u(t) {
		goto aG
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if dj == 0 {
		a8 = a8 + -4
		goto aF
	}
aG:
	a9 = dc<<2 + -4
aH:
	K = a6 + a9
	b3 = base.B2i32(u(K) < u(w))
	if u(K) < u(w) {
		goto aI
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if dk == 0 {
		a9 = a9 + -4
		goto aH
	}
aI:
	if u(t) <= u(H) {
		goto aJ
	}
	az = t
	aA = w
	aB = b2
	aa = b3
d:
	if aB != 0 {
		goto aK
	}
	if aa != 0 {
		goto v
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	b8 = az
	b9 = dm
aL:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	bb = base.B2i32(dn < b9)
	goto u
v:
	ca = 0
	goto aB
aK:
	if aa != 0 {
		goto aM
	}
	bb = 1
	goto u
aJ:
	if u(K) < u(w) {
		az = t
		aA = w
		aB = b2
		aa = b3
		goto d
	}
	ay = t
	ba = w
aN:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if dl != b4 {
		b8 = ay
		b9 = b4
		goto aL
	}
	b5 = 4
	Y = ba + b5
	b6 = base.B2i32(u(K) < u(Y))
	Z = ay + b5
	b7 = base.B2i32(u(H) < u(Z))
	if u(H) < u(Z) {
		az = Z
		aA = Y
		aB = b7
		aa = b6
		goto d
	}
	if u(Y) <= u(K) {
		ay = Z
		ba = Y
		goto aN
	}
	az = Z
	aA = Y
	aB = b7
	aa = b6
	goto d
aM:
	cc = 0
	goto aE
aC:
	cb = 1
	goto aD
ah:
	if u(cg) < u(cf) {
		goto ar
	}
	n = bd
	goto r
am:
	if bh != bf {
		goto w
	}
	bi = dv<<2 + -4
aO:
	O = be + bi
	cm = base.B2i32(u(O) < u(y))
	if u(O) < u(y) {
		goto aP
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if dA == 0 {
		bi = bi + -4
		goto aO
	}
aP:
	bj = dt<<2 + -4
aQ:
	P = bg + bj
	cn = base.B2i32(u(P) < u(z))
	if u(P) < u(z) {
		goto aR
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if dB == 0 {
		bj = bj + -4
		goto aQ
	}
aR:
	if u(y) <= u(O) {
		goto aS
	}
	aJ = y
	aK = z
	aL = cm
	ag = cn
e:
	if aL != 0 {
		goto aT
	}
	if ag != 0 {
		goto w
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cs = aJ
	ct = dD
aU:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4)))
	bl = base.B2i32(dE < ct)
	goto q
w:
	cu = 0
	goto an
aT:
	if ag != 0 {
		goto aV
	}
	bl = 1
	goto q
aS:
	if u(P) < u(z) {
		aJ = y
		aK = z
		aL = cm
		ag = cn
		goto e
	}
	aI = y
	bk = z
aW:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if dC != co {
		cs = aI
		ct = co
		goto aU
	}
	cp = 4
	ae = bk + cp
	cq = base.B2i32(u(P) < u(ae))
	af = aI + cp
	cr = base.B2i32(u(O) < u(af))
	if u(O) < u(af) {
		aJ = af
		aK = ae
		aL = cr
		ag = cq
		goto e
	}
	if u(ae) <= u(P) {
		aI = af
		bk = ae
		goto aW
	}
	aJ = af
	aK = ae
	aL = cr
	ag = cq
	goto e
aV:
	cw = 0
	goto aq
ao:
	cv = 1
	goto ap
}
func Fn11005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, y, z, A, C, g, h, k, D, E, F, G, H, J, K i
	var d, L, N, O, l, P, Q, R, S, n, T, U, V, W, o, X i
	var Y, Z, aa, q, ab, ac, ad, ae, r, af, ag, s, t, w, ah, ai i
	var aj, ak, al, am, an, ao, ap, e, aq, ar, as, f i
	var at, au j
	_ = A
	x = m.G0
	c = x - 80
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))) = b(g)
	*I(p.Add(a, v(u(c))+64)) = g
	*I(p.Add(a, v(u(c))+60)) = l3
	*I(p.Add(a, v(u(c))+56)) = l2
	*I(p.Add(a, v(u(c))+52)) = l1
	h = 7
	k = l0 + 160
	D = Fn17267(m, c+52, k, c+76, c+72, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = h
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+48)) = 9773928
	*I(p.Add(a, v(u(c))+44)) = 5068
	*I(p.Add(a, v(u(c))+40)) = H
	*I(p.Add(a, v(u(c))+36)) = G
	*I(p.Add(a, v(u(c))+32)) = 9780912
	*I(p.Add(a, v(u(c))+28)) = 5069
	*I(p.Add(a, v(u(c))+20)) = 5070
	d = Fn28847(m, K, J, c+36, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	W = *I(p.Add(a, v(u(c))+32))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if o == 0 {
		goto f
	}
	X = *I(p.Add(a, v(u(c))+20))
	m.T0[o].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
f:
	aa = *I(p.Add(a, v(u(c))+48))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if q == 0 {
		goto h
	}
	ab = *I(p.Add(a, v(u(c))+36))
	m.T0[q].(func(*base.Module, i))(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
h:
	if d == 0 {
		f = h
		goto c
	}
	ae = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = 10839184
	af = Fn28785(m, d, c+36, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	s = 7
	if af != 0 {
		e = s
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1504, 4)))
	if u(t) <= u(w) {
		goto j
	}
	*I(p.Add(a, v(u(c))+4)) = w
	*I(p.Add(a, u(c))) = 367165
	Fn52178(m, 1301, 0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = s
d:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	m.T0[ar].(func(*base.Module, i))(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = e
c:
	m.G0 = c + 80
	return f
a:
	return 0
e:
	N = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if l == 0 {
		goto k
	}
	P = *I(p.Add(a, v(u(c))+20))
	m.T0[l].(func(*base.Module, i))(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto l
	}
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if n == 0 {
		goto m
	}
	T = *I(p.Add(a, v(u(c))+36))
	m.T0[n].(func(*base.Module, i))(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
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
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
b:
	am = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	m.T0[ao].(func(*base.Module, i))(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
j:
	ai = *I(p.Add(a, v(u(l0))+160))
	aj = *I(p.Add(a, v(u(l0))+144))
	ak = Fn10965(m, l0, ai, t, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = ak
	goto d
}
func Fn12385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, x, c, g, y, z, A, C, D, r, E, h, F, n, G, H i
	var K, d, L, N, O, o, s, P, Q, R, S, k, T, q, U, V i
	var W, e, X, Y, Z, aa, t, w, ab, ac, ad, f i
	var ae j
	_, _ = P, ab
	l = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if y != 110 {
		f = l
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if z != 100 {
		f = l
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if A != 98 {
		f = l
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	*I(p.Add(a, v(u(c))+28)) = c + 24
	*I(p.Add(a, v(u(c))+16)) = g
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+20)) = C
	D = m.G1
	r = D + 380
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	n = *I(p.Add(a, v(u(h))+4))
	if u(F-n) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(h))+4)) = n + 8
	d = n
d:
	if d != 0 {
		goto e
	}
	L = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 0
f:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(o)
	s = 0
	*I(p.Add(a, v(u(c))+44)) = s
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = s
	*I(p.Add(a, v(u(c))+56)) = 6327
	P = Fn26360(m, l0, c+56, o, 8, c+36)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(c))+32))
	if R == 0 {
		f = o
		goto a
	}
	if l2 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+24)) = 14814388
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+28)) = c + 24
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ae
	S = *I(p.Add(a, u(r)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	q = *I(p.Add(a, v(u(k))+4))
	if u(T-q) < 8 {
		goto h
	}
	*I(p.Add(a, v(u(k))+4)) = q + 8
	e = q
i:
	if e != 0 {
		goto j
	}
	X = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 0
k:
	aa = *I(p.Add(a, u(l1)))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))) = b(t)
	*J(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+36)) = aa
	*I(p.Add(a, v(u(c))+52)) = c + 24
	*I(p.Add(a, v(u(c))+60)) = t
	*I(p.Add(a, v(u(c))+56)) = 6327
	w = 1
	ab = Fn26360(m, l0, c+56, w, 8, c+36)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(c))+32))
	if ad == 0 {
		f = w
		goto a
	}
g:
	f = 0
a:
	m.G0 = c + 64
	return f
c:
	G = Fn52150(m, h, 8)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = G
		goto d
	}
	m.ExcPending = 0
	m.G0 = c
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
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	N = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c + 16
	*I(p.Add(a, v(u(c))+28)) = d
	O = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = O + 1
	goto f
h:
	U = Fn52150(m, k, 8)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = U
		goto i
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	Y = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c + 8
	*I(p.Add(a, v(u(c))+28)) = e
	Z = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = Z + 1
	goto k
}
func Fn13197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, e, q, A, r, C, E, l, F, G, s, H, n, K, t i
	var w, L, N, O, P, Q, R, S, T, U, V, g, W, X, h, Y i
	var x, y, k, f i
	var Z d
	var o, aa j
	z = m.G0
	c = z - 96
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 233, 1))))
	if q != 0 {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	n = A
e:
	switch n {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 4:
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 6
o:
	y = 1
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	k = y
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = k
p:
	f = 0
a:
	m.G0 = c + 96
	return f
f:
	*J(p.Add(a, v(u(l0))+192)) = o
	k = 2
	goto c
n:
	g = l0 + 136
	if g == e {
		goto q
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aa
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = W
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(X)
	h = 20
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4))) = Y
	x = h + 4
	if x != 56 {
		h = x
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = l0 + 156
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 246
	k = 7
	goto c
k:
	T = *I(p.Add(a, v(u(l2))+4))
	U = Fn13195(m, l0, e, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto p
	}
	f = 1
	goto a
g:
	w = q & t
	o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 1))))
	if L != 1 {
		goto s
	}
	if w == 0 {
		goto h
	}
	N = i(*B(p.Add(a, v(u(l0))+107)))
	if N != 0 {
		goto h
	}
	if o < 0 {
		goto t
	}
h:
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))) = b(O)
	*I(p.Add(a, v(u(l0))+240)) = 8
	goto f
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch s + -2 {
	case 0, 2:
		n = s
		goto e
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 913888
	Fn52178(m, 1210, 0, c+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = 1
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 6
	goto o
j:
	r = i(*B(p.Add(a, v(u(l0))+98)))
	switch r + -5 {
	case 0:
		goto v
	case 1, 2:
		goto w
	case 3:
		goto x
	default:
	}
	if r == 246 {
		goto u
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 913888
	Fn52178(m, 1210, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = 1
	goto a
v:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 4 < u(l) {
		goto y
	}
	if i(1)<<(uint(l)%32)&22 != 0 {
		n = l
		goto e
	}
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 913888
	Fn52178(m, 1210, 0, c+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = 1
	goto a
x:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if C == 2 {
		t = 1
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 913888
	Fn52178(m, 1210, 0, c+48)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = 1
		goto a
	}
b:
	return 0
m:
	K = i(*B(p.Add(a, v(u(l0))+98)))
	t = base.B2i32(K == 8)
	goto g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 5
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, v(u(l0))+192)) = Z
	k = 3
	goto c
s:
	if w == 0 {
		goto i
	}
	Q = i(*B(p.Add(a, v(u(l0))+107)))
	if Q != 1 {
		goto i
	}
	if o < 0 {
		goto z
	}
i:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))) = b(R)
	*I(p.Add(a, v(u(l0))+240)) = 8
	goto f
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 913888
	*I(p.Add(a, v(u(c))+16)) = 233782
	Fn52178(m, 1690, 0, c+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = 1
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 913888
	*I(p.Add(a, v(u(c))+32)) = 233780
	Fn52178(m, 1690, 0, c+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = 1
	goto a
}
func Fn15020(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Z, b, r, aa, ab, ac, ad, ae, af, e, g, s, h, ag, k, ah i
	var t, ai, l, D, E, F, G, H, n, d, w, K, x, aj, L, ak i
	var N, al, am, an, O, ao, ap, aq, P, Q, o, y, ar, R, as, at i
	var au, av, c, z, aw, ax, S, T, ay, az, aA, aB, aC, aD, aE, A i
	var U, aF, V, B, W, aG, X, f, q, aH, C i
	var Y, aI j
	_, _, _ = ah, aj, ax
	Z = m.G0
	b = Z - 80
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r != 0 {
		goto d
	}
	C = 0
c:
	m.G0 = b + 80
	return C
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ab = *I(p.Add(a, v(u(l0))+92))
	ac = *I(p.Add(a, v(u(l0))+84))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = Y
	ae = Fn15021(m, b+8, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	e = b + 16
	g = ad
	s = 0
f:
	if u(s) < u(r) {
		goto g
	}
	h = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	k = *I(p.Add(a, v(u(b))+12))
	ah = base.B2i32(k < h)
	if k < h {
		goto h
	}
	t = e
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if k < h {
		goto j
	}
	l = k
k:
	if l != 0 {
		goto l
	}
	D = 0
m:
	Fn15022(m, t, t+l<<2, D, 1)
	a = m.M
	E = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, v(u(b))+12))
	if F < 0 {
		goto n
	}
	G = e
o:
	H = 0
	n = G
	d = F
	w = H
	K = E
	x = H
p:
	aj = base.B2i32(d < 0)
	if d < 0 {
		goto q
	}
	L = e
r:
	ak = *I(p.Add(a, v(u(b))+20))
	if d < 0 {
		goto s
	}
	N = d
t:
	if n == L+N<<2 {
		f = h
		q = d
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = Fn15017(m, l0, al, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto u
	}
	O = 4
	ao = *I(p.Add(a, v(u(b))+16))
	ap = *I(p.Add(a, v(u(b))+12))
	n = n + O
	d = ap
	w = w + O
	K = ao
	x = x + 1
	goto p
b:
	if -1 < q {
		C = f
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, aH)
	a = m.M
	C = f
	goto c
v:
	A = *I(p.Add(a, v(u(b))+12))
	U = 1
	if x == 0 {
		f = U
		q = A
		goto b
	}
	aF = *I(p.Add(a, v(u(b))+16))
	if A < 0 {
		goto w
	}
	V = e
x:
	B = V
	W = w
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 16, 4))) = 0
	X = W + -4
	if X != 0 {
		B = B + 4
		W = X
		goto y
	}
	f = U
	q = A
	goto b
e:
	aE = *I(p.Add(a, v(u(b))+12))
	f = 1
	q = aE
	goto b
a:
	aB = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < aC {
		goto z
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, aD)
	a = m.M
z:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	return 0
u:
	Fn15023(m, l0, 0, ac)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15023(m, l0, 1, ab)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15023(m, l0, 2, aa)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto v
g:
	if g != 0 {
		goto A
	}
	P = 0
B:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = *I(p.Add(a, v(u(b))+12))
	if o < 0 {
		goto C
	}
	y = o
D:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if -1 < o {
		goto E
	}
	R = ar
F:
	if y != R {
		c = o
		z = Q
		goto G
	}
	as = Fn15021(m, b+8, y<<1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto H
	}
	au = *I(p.Add(a, v(u(b))+20))
	av = *I(p.Add(a, v(u(b))+12))
	c = av
	z = au
G:
	aw = *I(p.Add(a, v(u(b))+16))
	ax = base.B2i32(c < 0)
	if c < 0 {
		goto I
	}
	S = e
J:
	if c < 0 {
		goto K
	}
	T = c
L:
	if c < 0 {
		goto M
	}
	*I(p.Add(a, v(u(b))+12)) = c + 1
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(S+T<<2)), 0, 4))) = g
H:
	g = P
	s = s + 1
	goto f
h:
	t = ag
	goto i
j:
	l = ai
	goto k
l:
	D = 62 - base.I32_clz(l)<<1
	goto m
n:
	G = E
	goto o
q:
	L = K
	goto r
s:
	N = ak
	goto t
A:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	P = aq
	goto B
C:
	y = Q
	goto D
E:
	R = 16
	goto F
I:
	S = aw
	goto J
K:
	T = z
	goto L
M:
	*I(p.Add(a, v(u(b))+20)) = z + 1
	goto N
w:
	V = aF
	goto x
}
func Fn15076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, k, e, ai, d, G, aj, g, ak, H, K, n, o, al, x, r i
	var L, am, y, z, an, A, N, ao, O, ap, P, aq, Q, R, q, c i
	var ar, s, C, T, as, U, at, V, W, X, au, av, aw, ax, ay, az i
	var h, aA, l, t, Y, Z, D, aB, aa, w, ab, aC, E, aD, ac, aE i
	var ad, ae i
	var aF, aG j
	var af, ag f
	ah = m.G0
	k = ah - 16
	m.G0 = k
	e = Fn12247(m, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto i
	}
	q = 0
a:
	c = Fn9012(m, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	s = 0
	*I(p.Add(a, u(c))) = s
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aF
	T = C + 8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = as
	*I(p.Add(a, u(T))) = s
	*J(p.Add(a, u(C))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(U)
	at = *I(p.Add(a, v(u(l1))+12))
	ag = base.F32_convert_i32_u(at + U)
	if d == s {
		goto j
	}
	if base.F32_lt(base.F32_mul(af, base.F32_convert_i32_u(d)), ag) == 0 {
		l = d
		t = q
		goto c
	}
j:
	V = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	W = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ag, af)))
	if u(W) < u(V) {
		goto k
	}
	X = W
l:
	Fn15078(m, l1, X)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	l = h
	t = (h + -1) & e
c:
	Y = *I(p.Add(a, u(l1)))
	Z = Y + t<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if D != 0 {
		goto o
	}
	aB = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(c))) = aB
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, u(Z))) = l1 + 8
	aa = *I(p.Add(a, u(c)))
	if aa == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = l + -1
	if l&ab != 0 {
		goto p
	}
	E = w & ab
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+E<<2)), 0, 4))) = c
d:
	ac = 1
	aE = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aE + ac
	ad = ac
	ae = c
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ad)
	*I(p.Add(a, u(l0))) = ae
	m.G0 = k + 16
	return
b:
	return
i:
	G = base.I32_popcnt(d)
	if 1 < u(G) {
		goto r
	}
	g = (d + -1) & e
f:
	ak = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ak+g<<2)), 0, 4)))
	if H == 0 {
		q = g
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if K == 0 {
		q = g
		goto a
	}
	n = K
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto t
	}
	if 1 < u(G) {
		goto u
	}
	x = o & (d + -1)
g:
	if x != g {
		q = g
		goto a
	}
v:
	R = *I(p.Add(a, u(n)))
	if R != 0 {
		n = R
		goto s
	}
	q = g
	goto a
r:
	if u(e) < u(d) {
		g = e
		goto f
	}
	aj = base.I32_rem_u_s(e, d)
	g = aj
	goto f
t:
	r = n + 8
	L = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if y < L {
		goto w
	}
	z = y
x:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if A < 0 {
		goto y
	}
	N = A
z:
	if z != N {
		Q = L
		goto A
	}
	ao = *I(p.Add(a, u(r)))
	if y < 0 {
		goto B
	}
	O = r
C:
	ap = *I(p.Add(a, u(l2)))
	if A < 0 {
		goto D
	}
	P = l2
E:
	aq = Fn9463(m, O, P, z)
	a = m.M
	Q = base.B2i32(aq == 0)
A:
	if Q == 0 {
		goto v
	}
	ad = 0
	ae = n
	goto q
u:
	if u(o) < u(d) {
		x = o
		goto g
	}
	al = base.I32_rem_u_s(o, d)
	x = al
	goto g
w:
	z = am
	goto x
y:
	N = an
	goto z
B:
	O = ao
	goto C
D:
	P = ap
	goto E
m:
	av = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+8)), 4, 1))))
	if aw != 1 {
		goto F
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ax {
		goto h
	}
	ay = *I(p.Add(a, v(u(c))+8))
	az = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ay, az&2147483647)
	a = m.M
h:
	Fn9018(m, c, 24)
	a = m.M
G:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
k:
	X = V
	goto l
F:
	if c == 0 {
		goto G
	}
	goto h
n:
	if !(u(h) <= u(e)) {
		l = h
		t = e
		goto c
	}
	aA = base.I32_rem_u_s(e, h)
	l = h
	t = aA
	goto c
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(c))) = aD
	*I(p.Add(a, u(D))) = c
	goto d
p:
	if u(w) < u(l) {
		E = w
		goto e
	}
	aC = base.I32_rem_u_s(w, l)
	E = aC
	goto e
}
func Fn15080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, k, e, ah, d, E, ai, g, aj, G, H, n, o, ak, w, r i
	var K, al, x, y, am, z, L, an, N, ao, O, ap, P, Q, q, c i
	var aq, R, A, T, ar, U, V, W, as, at, au, av, aw, ax, h, ay i
	var l, s, X, Y, C, az, Z, t, aa, aA, D, aB, ab, aC, ac, ad i
	var aD, aE, aF j
	var ae, af f
	ag = m.G0
	k = ag - 16
	m.G0 = k
	e = Fn12247(m, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto i
	}
	q = 0
a:
	c = Fn9012(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(l3))) = 0
	R = l3 + 8
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	A = 0
	*I(p.Add(a, u(R))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	*I(p.Add(a, u(c))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1
	ae = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(T)
	ar = *I(p.Add(a, v(u(l1))+12))
	af = base.F32_convert_i32_u(ar + T)
	if d == A {
		goto j
	}
	if base.F32_lt(base.F32_mul(ae, base.F32_convert_i32_u(d)), af) == 0 {
		l = d
		s = q
		goto c
	}
j:
	U = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	V = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(af, ae)))
	if u(V) < u(U) {
		goto k
	}
	W = V
l:
	Fn15078(m, l1, W)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	l = h
	s = (h + -1) & e
c:
	X = *I(p.Add(a, u(l1)))
	Y = X + s<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if C != 0 {
		goto o
	}
	az = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(c))) = az
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, u(Y))) = l1 + 8
	Z = *I(p.Add(a, u(c)))
	if Z == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = l + -1
	if l&aa != 0 {
		goto p
	}
	D = t & aa
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+D<<2)), 0, 4))) = c
d:
	ab = 1
	aC = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aC + ab
	ac = ab
	ad = c
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ac)
	*I(p.Add(a, u(l0))) = ad
	m.G0 = k + 16
	return
b:
	return
i:
	E = base.I32_popcnt(d)
	if 1 < u(E) {
		goto r
	}
	g = (d + -1) & e
f:
	aj = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aj+g<<2)), 0, 4)))
	if G == 0 {
		q = g
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		q = g
		goto a
	}
	n = H
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto t
	}
	if 1 < u(E) {
		goto u
	}
	w = o & (d + -1)
g:
	if w != g {
		q = g
		goto a
	}
v:
	Q = *I(p.Add(a, u(n)))
	if Q != 0 {
		n = Q
		goto s
	}
	q = g
	goto a
r:
	if u(e) < u(d) {
		g = e
		goto f
	}
	ai = base.I32_rem_u_s(e, d)
	g = ai
	goto f
t:
	r = n + 8
	K = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if x < K {
		goto w
	}
	y = x
x:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if z < 0 {
		goto y
	}
	L = z
z:
	if y != L {
		P = K
		goto A
	}
	an = *I(p.Add(a, u(r)))
	if x < 0 {
		goto B
	}
	N = r
C:
	ao = *I(p.Add(a, u(l2)))
	if z < 0 {
		goto D
	}
	O = l2
E:
	ap = Fn9463(m, N, O, y)
	a = m.M
	P = base.B2i32(ap == 0)
A:
	if P == 0 {
		goto v
	}
	ac = 0
	ad = n
	goto q
u:
	if u(o) < u(d) {
		w = o
		goto g
	}
	ak = base.I32_rem_u_s(o, d)
	w = ak
	goto g
w:
	y = al
	goto x
y:
	L = am
	goto z
B:
	N = an
	goto C
D:
	O = ao
	goto E
m:
	at = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+8)), 4, 1))))
	if au != 1 {
		goto F
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < av {
		goto h
	}
	aw = *I(p.Add(a, v(u(c))+8))
	ax = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
h:
	Fn9018(m, c, 24)
	a = m.M
G:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
k:
	W = U
	goto l
F:
	if c == 0 {
		goto G
	}
	goto h
n:
	if !(u(h) <= u(e)) {
		l = h
		s = e
		goto c
	}
	ay = base.I32_rem_u_s(e, h)
	l = h
	s = ay
	goto c
o:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(c))) = aB
	*I(p.Add(a, u(C))) = c
	goto d
p:
	if u(t) < u(l) {
		D = t
		goto e
	}
	aA = base.I32_rem_u_s(t, l)
	D = aA
	goto e
}
func Fn15211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, k, e, ah, d, E, ai, g, aj, G, H, n, o, ak, w, r i
	var K, al, x, y, am, z, L, an, N, ao, O, ap, P, Q, q, c i
	var aq, R, ar, A, T, as, U, V, W, at, au, av, aw, ax, ay, h i
	var az, l, s, X, Y, C, aA, Z, t, aa, aB, D, aC, ab, aD, ac i
	var ad i
	var aE, aF j
	var ae, af f
	ag = m.G0
	k = ag - 16
	m.G0 = k
	e = Fn12247(m, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto i
	}
	q = 0
a:
	c = Fn9012(m, 20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(l3))) = 0
	R = l3 + 8
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	A = 0
	*I(p.Add(a, u(R))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	*I(p.Add(a, u(c))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1
	ae = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(T)
	as = *I(p.Add(a, v(u(l1))+12))
	af = base.F32_convert_i32_u(as + T)
	if d == A {
		goto j
	}
	if base.F32_lt(base.F32_mul(ae, base.F32_convert_i32_u(d)), af) == 0 {
		l = d
		s = q
		goto c
	}
j:
	U = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	V = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(af, ae)))
	if u(V) < u(U) {
		goto k
	}
	W = V
l:
	Fn15406(m, l1, W)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	l = h
	s = (h + -1) & e
c:
	X = *I(p.Add(a, u(l1)))
	Y = X + s<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if C != 0 {
		goto o
	}
	aA = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(c))) = aA
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, u(Y))) = l1 + 8
	Z = *I(p.Add(a, u(c)))
	if Z == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = l + -1
	if l&aa != 0 {
		goto p
	}
	D = t & aa
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+D<<2)), 0, 4))) = c
d:
	ab = 1
	aD = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aD + ab
	ac = ab
	ad = c
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ac)
	*I(p.Add(a, u(l0))) = ad
	m.G0 = k + 16
	return
b:
	return
i:
	E = base.I32_popcnt(d)
	if 1 < u(E) {
		goto r
	}
	g = (d + -1) & e
f:
	aj = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aj+g<<2)), 0, 4)))
	if G == 0 {
		q = g
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		q = g
		goto a
	}
	n = H
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto t
	}
	if 1 < u(E) {
		goto u
	}
	w = o & (d + -1)
g:
	if w != g {
		q = g
		goto a
	}
v:
	Q = *I(p.Add(a, u(n)))
	if Q != 0 {
		n = Q
		goto s
	}
	q = g
	goto a
r:
	if u(e) < u(d) {
		g = e
		goto f
	}
	ai = base.I32_rem_u_s(e, d)
	g = ai
	goto f
t:
	r = n + 8
	K = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if x < K {
		goto w
	}
	y = x
x:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if z < 0 {
		goto y
	}
	L = z
z:
	if y != L {
		P = K
		goto A
	}
	an = *I(p.Add(a, u(r)))
	if x < 0 {
		goto B
	}
	N = r
C:
	ao = *I(p.Add(a, u(l2)))
	if z < 0 {
		goto D
	}
	O = l2
E:
	ap = Fn9463(m, N, O, y)
	a = m.M
	P = base.B2i32(ap == 0)
A:
	if P == 0 {
		goto v
	}
	ac = 0
	ad = n
	goto q
u:
	if u(o) < u(d) {
		w = o
		goto g
	}
	ak = base.I32_rem_u_s(o, d)
	w = ak
	goto g
w:
	y = al
	goto x
y:
	L = am
	goto z
B:
	N = an
	goto C
D:
	O = ao
	goto E
m:
	au = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+8)), 4, 1))))
	if av != 1 {
		goto F
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aw {
		goto h
	}
	ax = *I(p.Add(a, v(u(c))+8))
	ay = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
h:
	Fn9018(m, c, 20)
	a = m.M
G:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
k:
	W = U
	goto l
F:
	if c == 0 {
		goto G
	}
	goto h
n:
	if !(u(h) <= u(e)) {
		l = h
		s = e
		goto c
	}
	az = base.I32_rem_u_s(e, h)
	l = h
	s = az
	goto c
o:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(c))) = aC
	*I(p.Add(a, u(C))) = c
	goto d
p:
	if u(t) < u(l) {
		D = t
		goto e
	}
	aB = base.I32_rem_u_s(t, l)
	D = aB
	goto e
}
func Fn15286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, c, l, n, d, o, q, r, s, t, w, x, y, z, A i
	var e, C, D, E, F, f, G, H, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an i
	var ao, ap, aq, ar j
	h = 0
	k = m.G0
	c = k - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l0
	*B(p.Add(a, v(u(c))+59)) = b(h)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn9782(m, c+44, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, v(u(c))+40)) = b(q)
	*I(p.Add(a, v(u(c))+36)) = 1
	*I(p.Add(a, v(u(c))+32)) = l0
	r = Fn15792(m, c+32, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto e
	}
	t = 1
	*B(p.Add(a, v(u(c))+59)) = b(t)
d:
	ag = i(*B(p.Add(a, v(u(c))+59)))
	ah = i(*B(p.Add(a, v(u(c))+40)))
	if ah != 1 {
		goto f
	}
	*I(p.Add(a, u(c))) = 9969724
	ai = *I(p.Add(a, v(u(c))+32))
	Fn15035(m, ai+776, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
f:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < al {
		goto h
	}
	am = *I(p.Add(a, u(d)))
	an = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
h:
	m.G0 = c + 64
	return ag & 1
a:
	return 0
i:
	Z = *I(p.Add(a, v(u(c))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if g == 0 {
		goto j
	}
	aa = *I(p.Add(a, u(c)))
	m.T0[g].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto k
	}
j:
	ad = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ad {
		goto d
	}
	ae = *I(p.Add(a, v(u(c))+16))
	af = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ae, af&2147483647)
	a = m.M
	goto d
b:
	Q = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if R != 1 {
		goto l
	}
	*I(p.Add(a, u(c))) = 9969724
	T = *I(p.Add(a, v(u(c))+32))
	Fn15035(m, T+776, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto m
	}
l:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
e:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if w < 0 {
		goto o
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = x
	ao = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(c))+16)) = ao
p:
	*I(p.Add(a, v(u(c))+12)) = 9967848
	*I(p.Add(a, v(u(c))+8)) = 8677
	e = Fn9012(m, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l1
	*I(p.Add(a, v(u(e))+4)) = c + 59
	*I(p.Add(a, u(e))) = c + 60
	*I(p.Add(a, u(c))) = e
	Fn15065(m, c+16, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto q
	}
	goto i
o:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto p
c:
	L = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, v(u(c))+16))
	P = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto b
q:
	E = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if f == 0 {
		goto s
	}
	G = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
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
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32 {
	var an u
	a := m.M
	var r, ao, c, ap, aq, ar, as, e, at, au, av, aw, ax, ay, F, G i
	var H, K, L, az, s, N, aA, f, n, t, O, P, Q, R, o, aB i
	var w, aC, g, aD, aE, aF, T, V, W, X, h, aG, q, aH, Y, aI i
	var Z, aa, ab, x, aJ, aK, aL, aM, aN, ac, aO, aP, ad, y, ae, z i
	var aQ, aR, aS, aT, af, ag, ah, l, aU, ai, A, aj, C, aV, aW, d i
	var aX, aY, aZ, ak, al, am, a0, D, E, a1, a2 j
	_, _, _, _ = aD, aH, aP, aW
	r = 0
	ao = m.G0
	c = ao - 576
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6335, 1))))
	if ap != 1 {
		d = r
		goto a
	}
	aq = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	if ar&1 == aq {
		d = r
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if as == 0 {
		d = r
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[5])))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	aw = *I(p.Add(a, v(u(e))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	ay = *I(p.Add(a, v(u(e))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 747386
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 747483
	if ax != 0 {
		goto g
	}
	F = 9359917
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 1535624
	*I(p.Add(a, u(c))) = 747484
	if av != 0 {
		goto i
	}
	G = 9359917
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G
	if at != 0 {
		goto k
	}
	H = 9359917
l:
	*I(p.Add(a, v(u(c))+4)) = H
	K = c + 32
	L = e + 100
	az = m.G0
	s = az - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = c
	if L == 0 {
		o = K
		goto b
	}
	N = c + 544
	aA = *I(p.Add(a, v(u(s))+12))
	f = K
	n = L
	t = aA
c:
	if f != N {
		goto m
	}
	o = N
b:
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(aB)
	w = c + 560
	aC = m.G0
	g = aC - 16
	m.G0 = g
	if w == 0 {
		goto n
	}
	aD = Fn9092(m, 0, g)
	a = m.M
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aX
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aF = base.I32_div_s(aE, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.I64_extend_i32_s(aF)
n:
	m.G0 = g + 16
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8)))
	ak = aY*1000000 + aZ
	if l4 != 0 {
		D = l5
		E = l6
		goto d
	}
	al = *J(p.Add(a, v(u(l1))+v(k[6])))
	if base.B2i32(al == 0) == 0 {
		goto o
	}
	am = 0
	D = am
	E = am
d:
	if l2 != 0 {
		aa = l3
		ab = l2
		goto p
	}
	T = *I(p.Add(a, v(u(l1))+v(k[7])))
	if T == 21 {
		goto q
	}
	h = T*12 + 17904752
r:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	aH = base.B2i32(q < 0)
	if q < 0 {
		goto s
	}
	Y = q
t:
	aI = *I(p.Add(a, u(h)))
	if q < 0 {
		goto u
	}
	Z = h
v:
	aa = Y
	ab = Z
p:
	x = 0
	aJ = i(*B(p.Add(a, v(u(l1))+v(k[8]))))
	if aJ != 1 {
		d = x
		goto a
	}
	aK = 0
	aL = i(*B(p.Add(a, k[9])))
	if aL&1 == aK {
		d = x
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+48))
	if aM == 0 {
		d = x
		goto a
	}
	a1 = *J(p.Add(a, v(u(l1))+v(k[10])))
	a2 = *J(p.Add(a, v(u(l1))+v(k[11])))
	aN = i(*B(p.Add(a, v(u(l1))+v(k[12]))))
	if aN != 1 {
		goto w
	}
	ac = 0
	aO = i(*B(p.Add(a, k[13])))
	if aO&1 == ac {
		d = ac
		goto a
	}
w:
	aP = Fn9559(m, l0, 0)
	a = m.M
	ad = *I(p.Add(a, v(u(l0))+48))
	if ad != 0 {
		goto x
	}
	ah = 0
e:
	an++
	if an&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, v(u(l0))+4))
	ai = 0
	A = l & 2147483647
	if A == 1 {
		goto y
	}
	aj = l + -1
z:
	if A == 2147483647 {
		goto A
	}
	C = aj
B:
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(l), base.Ui32(C)))
	if l != aV {
		goto e
	}
	if C != 0 {
		goto f
	}
	if aU != 0 {
		goto C
	}
	if -1 < l {
		goto f
	}
C:
	aW = Fn9368(m, l0, A)
	a = m.M
f:
	d = ah
a:
	m.G0 = c + 576
	return d & 1
g:
	F = ay
	goto h
i:
	G = aw
	goto j
k:
	H = au
	goto l
D:
	o = f
	goto b
m:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(O)
	if O != 0 {
		P = 1
		f = f + P
		n = n + P
		goto c
	}
	Q = t + 4
	*I(p.Add(a, v(u(s))+12)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if R != 0 {
		n = R
		t = Q
		goto c
	}
	goto D
o:
	a0 = *J(p.Add(a, v(u(l1))+v(k[14])))
	D = a0
	E = ak - al
	goto d
q:
	V = *I(p.Add(a, k[15]))
	if V < 2 {
		goto E
	}
	W = 17905004
F:
	if V != 0 {
		goto G
	}
	X = 17905004
H:
	h = X
	goto r
E:
	W = 17905172
	goto F
G:
	X = W
	goto H
s:
	Y = aG
	goto t
u:
	Z = aI
	goto v
x:
	y = l0 + 52
	ae = 0
	z = ad
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, j, j, i, i, j, j, i, i, i) i)(m, z, l1, ak, a1*1000000+a2, c+32, o-(c+32), E, D, base.B2i32(l2 == 0), ab, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto J
	}
	af = ae | aS
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ag != 0 {
		y = y + 4
		ae = af
		z = ag
		goto I
	}
	ah = af
	goto e
J:
	return 0
y:
	aj = ai
	goto z
A:
	C = ai
	goto B
}
func Fn16064(m *base.Module) int32 {
	a := m.M
	var T, b, f, V, W, g, X, Y, h, l, d, D, n, Z, E, aa i
	var F, G, ab, c, ac, ad, o, H, ae, q, K, r, L, af, s, N i
	var e, O, t, P, w, ag, x, y, ah, z, A, ai, aj, ak, al, am i
	var an, ao, Q, ap, R, aq, S, ar, as, at, au, av, aw, ax, ay, az i
	var aA, C i
	var aB j
	_, _, _, _, _ = ai, al, an, as, ax
	T = m.G0
	b = T - 64
	m.G0 = b
	f = Fn64580(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if -1 < f {
		goto b
	}
	W = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	if g != 0 {
		goto g
	}
h:
	c = Fn9626(m, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	H = Fn64572(m, ad, 65536, o, o)
	a = m.M
	if H == o {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 1
i:
	ae = *I(p.Add(a, u(c)))
	q = 0
	K = Fn64572(m, ae, 2, q, q)
	a = m.M
	if K == q {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 13768
j:
	r = 513486
k:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L == 47 {
		goto c
	}
	if L == 92 {
		goto c
	}
	r = r + -1
	goto k
b:
	Q = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17823480, 4)))
	if ap == Q {
		C = Q
		goto d
	}
	R = 17823448
	aq = i(*B(p.Add(a, base.MemoryEA(m, 17823448, 0, 1))))
	if aq&15 != 0 {
		goto l
	}
	S = 0
	ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(4), 4))), base.Ui32(S), base.Ui32(i(10))))
	if ar == S {
		goto m
	}
l:
	as = Fn9547(m, R, 0)
	a = m.M
m:
	at = 0
	au = *I(p.Add(a, k[16]))
	av = Fn16062(m, au, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9550(m, 17823448)
	a = m.M
	if av == 0 {
		C = at
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1409169
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9359917
	ay = 0
	az = *I(p.Add(a, k[16]))
	*I(p.Add(a, u(b))) = az
	Fn52178(m, 4004, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 1
d:
	m.G0 = b + 64
	return C
a:
	return 0
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	h = 4046
	l = 0
	d = -40
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[17]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 4)))
	if h < n {
		goto e
	}
	if D+n <= h {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(h-n)<<(uint(E)%32)+l<<(uint(E)%32))), 0, 4)))
	G = aa
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 0 - f
	Fn25222(m, g, 1, 4046, G, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
p:
	G = 433701
	goto o
e:
	F = d + 4
	if F != 0 {
		l = D + l
		d = F
		goto n
	}
	goto p
c:
	af = *I(p.Add(a, u(c)))
	s = 0
	N = Fn64572(m, af, 128, s, s)
	a = m.M
	if N == s {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 2161
q:
	e = 23
r:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
	if O == 47 {
		goto f
	}
	if O == 92 {
		goto f
	}
	t = -1
	P = e + t
	if P != t {
		e = P
		goto r
	}
	w = t
s:
	ag = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ag, 64, x, x)
	a = m.M
	if y == x {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 22 - w
	*I(p.Add(a, u(y))) = w + 513464
t:
	ah = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, ah, 256, z, z)
	a = m.M
	if A == z {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 16
	*I(p.Add(a, u(A))) = 342403
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0 - f
	ai = Fn9627(m, c, 13768, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto v
	}
	an = Fn9629(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
f:
	w = e
	goto s
v:
	ak = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn9629(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
}
func Fn16233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, c, g, l, d, P, Q, o, q, R, S, T, r, s, t, U i
	var V, W, X, w, x, y, z, Y, A, C, D, E, F, Z, G, e i
	var n, f, K, L, N i
	var aa, ab, ac j
	O = m.G0
	c = O - 1200
	m.G0 = c
	g = 0
	l = 9974944
a:
	d = l0 + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = Fn15821(m, c, 305464, P, l1, l2)
	a = m.M
	base.MemoryCopy(m, d, Q, i(252))
	base.MemoryCopy(m, d+252, c+252, i(128))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+388)), 0, 4))) = o
	q = d + 380
	R = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = R
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+392)), 0, 1))) = b(S)
	T = *I(p.Add(a, v(u(c))+384))
	if o != 0 {
		goto b
	}
	r = q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4))) = r
	base.MemoryCopy(m, d+400, c+400, i(210))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+620)), 0, 4))) = s
	t = d + 612
	U = *I(p.Add(a, v(u(c))+612))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = U
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 2))) = h(V)
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+628)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+628)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+636)), 0, 8))) = ab
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+644)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+644)), 0, 4))) = W
	X = *I(p.Add(a, v(u(c))+616))
	if s != 0 {
		goto d
	}
	w = t
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 4))) = w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 654, 1))))
	if u(x+-5) < 4 {
		goto f
	}
	if x != 15 {
		goto g
	}
f:
	y = i(*H(p.Add(a, v(u(c))+648)))
	z = i(*H(p.Add(a, v(u(c))+652)))
	C = y
	D = z
	E = y + z + 1
h:
	F = E & 65535
	if F == 0 {
		goto i
	}
	base.MemoryCopy(m, d+654, c+654, F)
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(d+648)), 0, 2))) = h(C)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+652)), 0, 2))) = h(D)
	Z = i(*H(p.Add(a, v(u(c))+650)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+650)), 0, 2))) = h(Z)
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1044)), 0, 8))) = ac
	base.MemoryCopy(m, d+1052, c+1052, i(144))
	G = g + 1200
	if G != 12000 {
		g = G
		l = l + 4
		goto a
	}
	if 5 < u(l1) {
		goto j
	}
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 10172, 4))) = e
	*I(p.Add(a, v(u(l0))+v(k[20]))) = e
	*I(p.Add(a, v(u(l0))+v(k[21]))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 11372, 4))) = e
j:
	n = 0
k:
	f = l0 + n
	*I(p.Add(a, base.MemoryEA(m, v(u(f+536)), 0, 4))) = 2
	K = 1200
	L = f + K
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4))) = L
	N = n + K
	if N != 10800 {
		n = N
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 11336, 4))) = 2
	*I(p.Add(a, v(u(l0))+v(k[22]))) = 0
	m.G0 = c + 1200
	return
b:
	r = T
	goto c
d:
	w = X
	goto e
g:
	Y = i(*H(p.Add(a, v(u(c))+652)))
	A = i(*H(p.Add(a, v(u(c))+648)))
	C = A
	D = Y
	E = A
	goto h
}
func Fn16295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, c, D, d, E, e, F, G, H, K, L, N, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, n i
	var ah, ai, o, aj, q, r, f, g, s, t, w, x, y, z, A, h i
	var ak, al, k, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var l, ay, az j
	C = m.G0
	b = C - 80
	m.G0 = b
	c = Fn9782(m, b+68, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn9782(m, b+56, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = e
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = e
	*J(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = e
	*J(p.Add(a, v(u(b))+8)) = l
	if 256 < u(l3) {
		goto e
	}
	F = Fn16287(m, c, b+4, b+40, b+24, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
e:
	k = -1
d:
	am = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < am {
		goto g
	}
	an = *I(p.Add(a, v(u(b))+24))
	ao = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, an, ao&2147483647)
	a = m.M
g:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < ap {
		goto h
	}
	aq = *I(p.Add(a, v(u(b))+40))
	ar = *I(p.Add(a, v(u(b))+48))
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
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < av {
		goto j
	}
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
j:
	m.G0 = b + 80
	return k
a:
	return 0
k:
	if L == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	ag = i(*B(p.Add(a, v(u(b))+19)))
	A = ag
	h = -1
m:
	if -1 < base.I32_extend8_s(A) {
		k = h
		goto d
	}
	ak = *I(p.Add(a, v(u(b))+8))
	al = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ak, al&2147483647)
	a = m.M
	k = h
	goto d
b:
	ac = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ad {
		goto n
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
c:
	O = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < P {
		goto o
	}
	Q = *I(p.Add(a, v(u(b))+8))
	R = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, Q, R&2147483647)
	a = m.M
o:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < T {
		goto p
	}
	U = *I(p.Add(a, v(u(b))+24))
	V = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, U, V&2147483647)
	a = m.M
p:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, v(u(b))+40))
	Y = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto r
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
f:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	K = *I(p.Add(a, u(b)))
	L = Fn16288(m, H, d, b+40, b+8, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto k
l:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = n
	ah = *I(p.Add(a, v(u(b))+24))
	ai = i(*S(p.Add(a, v(u(b))+35)))
	if ai < n {
		goto s
	}
	o = b + 24
t:
	aj = *I(p.Add(a, v(u(b))+8))
	q = i(*S(p.Add(a, v(u(b))+19)))
	if q < 0 {
		goto u
	}
	r = b + 8
v:
	f = o
	g = r
	s = 43
w:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if t != w {
		goto x
	}
	x = 1
	y = s + -1
	if y != 0 {
		f = f + x
		g = g + x
		s = y
		goto w
	}
	z = 0
y:
	A = q
	h = z
	goto m
s:
	o = ah
	goto t
u:
	r = aj
	goto v
x:
	z = t - w
	goto y
}
func Fn16403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, d, A, C, g, q j
	var n, e, r, s, t, o, w, x, y, c, f, D, z i
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = l
	*I(p.Add(a, v(u(l0))+20)) = l3
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+12)) = l1
	n = 0
	*I(p.Add(a, v(u(l0))+8)) = n
	*J(p.Add(a, u(l0))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = l
	*B(p.Add(a, v(u(l0))+76)) = b(n)
	*I(p.Add(a, v(u(l0))+72)) = n
	*J(p.Add(a, v(u(l0))+64)) = l
	*B(p.Add(a, v(u(l0))+60)) = b(n)
	*I(p.Add(a, v(u(l0))+56)) = n
	*J(p.Add(a, v(u(l0))+48)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 1))) = b(n)
	base.MemoryFill(m, l0+92, i(0), i(73))
	base.MemoryFill(m, l0+168, i(0), i(84))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 8))) = d
	e = 0
	A = *J(p.Add(a, base.MemoryEA(m, 0, 9976280, 8)))
	*J(p.Add(a, v(u(l0))+324)) = A
	r = l0 + 340
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = l0 + 348
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	t = l0 + 356
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+364)) = o
	w = l0 + 376
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4))) = e
	x = l0 + 380
	*I(p.Add(a, v(u(l0))+384)) = x
	y = 14814388
	*I(p.Add(a, v(u(l0))+380)) = y
	c = l0 + 252
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(e)
	*J(p.Add(a, u(c))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = e
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*B(p.Add(a, v(u(c))+30)) = b(o)
	*I(p.Add(a, v(u(c))+60)) = e
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+32)) = d
	*B(p.Add(a, v(u(c))+64)) = b(e)
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+260)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+275)), 0, 4))) = e
	C = *J(p.Add(a, k[23]))
	*J(p.Add(a, v(u(c))+72)) = C
	*J(p.Add(a, u(r))) = d
	*J(p.Add(a, u(s))) = d
	*J(p.Add(a, u(t))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = d
	*I(p.Add(a, v(u(c))+112)) = o
	*I(p.Add(a, u(w))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = e
	*I(p.Add(a, v(u(c))+128)) = y
	*I(p.Add(a, v(u(c))+132)) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(e)
	base.MemoryFill(m, l0+400, i(0), i(36))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = g
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = f
	*B(p.Add(a, v(u(l0))+464)) = b(f)
	*I(p.Add(a, v(u(l0))+460)) = f
	*I(p.Add(a, v(u(l0))+436)) = 2
	*J(p.Add(a, v(u(l0))+440)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4))) = f
	*I(p.Add(a, v(u(l0))+484)) = l4
	*I(p.Add(a, v(u(l0))+480)) = l2
	*I(p.Add(a, v(u(l0))+476)) = f
	*H(p.Add(a, v(u(l0))+472)) = h(f)
	*J(p.Add(a, v(u(l0))+488)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(l0))+504)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+512)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+520)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+525)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+452)) = -2147483648
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+539)), 0, 4))) = f
	*I(p.Add(a, v(u(l0))+536)) = f
	*J(p.Add(a, v(u(l0))+544)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+552)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 1))) = b(f)
	base.MemoryFill(m, l0+572, i(0), i(38))
	D = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 2))) = h(D)
	*I(p.Add(a, v(u(l0))+616)) = l0 + 612
	*I(p.Add(a, v(u(l0))+612)) = 14814388
	base.MemoryFill(m, l0+628, i(0), i(413))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 8))) = q
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4))) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1052)), 0, 1))) = b(z)
	*J(p.Add(a, v(u(l0))+1056)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1063)), 0, 8))) = q
	base.MemoryFill(m, l0+1080, i(0), i(116))
	return l0
}
func Fn18135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, Y, Z, g, h, aa, j, k, ab, l, n, ac, o, q i
	var r, ad, s, t, ae, w, x, af, y, z, ag, A, C, ah, D, E i
	var F, ai, G, H, aj, J, K, ak, c, L, N, al, O, P, am, Q i
	var R, an, T, U, ao, V, W, ap, X, d i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = f + e
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	Fn18136(m, l1, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if -1 < b {
		d = e
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&255)), 10036800, 1))))
	switch Z + -2 {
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
		d = 0
	case 8:
		goto h
	case 9:
		goto i
	}
b:
	return d
a:
	return 0
i:
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = Q + 1
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	Fn18136(m, l1, R)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = T + 1
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	Fn18136(m, l1, U)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = V + 1
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	Fn18136(m, l1, W)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	X = -64
	d = base.B2i32(U < X) & base.B2i32(W < X) & base.B2i32(u((R+112)&255) < 48)
	goto b
h:
	L = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = L + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	Fn18136(m, l1, base.I32_extend8_s(N))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = O + 1
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	Fn18136(m, l1, P)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return base.B2i32(N&224 == 160) & base.B2i32(P < -64)
g:
	E = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = E + 1
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Fn18136(m, l1, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = G + 1
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	Fn18136(m, l1, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = J + 1
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	Fn18136(m, l1, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = -64
	return base.B2i32(F < c) & base.B2i32(H < c) & base.B2i32(K < c)
f:
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 1
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Fn18136(m, l1, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = y + 1
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	Fn18136(m, l1, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A + 1
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	Fn18136(m, l1, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = -64
	return base.B2i32(x < -112) & base.B2i32(z < D) & base.B2i32(C < D)
e:
	q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = q + 1
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	Fn18136(m, l1, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = s + 1
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	Fn18136(m, l1, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return base.B2i32(r < -96) & base.B2i32(t < -64)
d:
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j + 1
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	Fn18136(m, l1, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l + 1
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	Fn18136(m, l1, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = -64
	return base.B2i32(k < o) & base.B2i32(n < o)
c:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g + 1
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	Fn18136(m, l1, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return base.B2i32(h < -64)
}
func Fn18200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, ac, s, ad, t, ae, af, c, ag, w, ah, x, ai, aj, ak, y i
	var z, al, am, an, A, ao, C, ap, aq, ar, D, E, as, at, au, F i
	var av, G, aw, H, h, ax, J, K, L, ay, az, aA, aB, aC, N, O i
	var P, aD, aE, aF, aG, aH, e, l, aI, aJ, Q, aK, n, R, S, aL i
	var aM, aN, aO, aP, T, d, aQ, o, aR, U, aS, aT, V, W i
	var f, g, X, Y, q, Z, aa, r j
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ab)
	ac = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 144, 4)))
	c = m.T0[af].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if c != 0 {
		goto f
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w == 0 {
		goto a
	}
c:
	return 0
g:
	if h != 0 {
		goto h
	}
	T = l
	q = 0
i:
	Z = base.I64_extend_i32_u(T)
	aa = Z - base.I64_extend_i32_u(e)
	if aa < q {
		goto j
	}
	r = q
k:
	if e != 0 {
		goto d
	}
	if r != Z {
		goto d
	}
	return c
a:
	aI = *I(p.Add(a, v(u(l0))+44))
	aJ = i(*B(p.Add(a, v(u(l0))+40)))
	if aJ != 1 {
		goto l
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	aK = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aK)
	a = m.M
l:
	n = 0
	*B(p.Add(a, v(u(l0))+40)) = b(n)
	*I(p.Add(a, v(u(l0))+36)) = n
	*I(p.Add(a, v(u(l0))+28)) = n
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aI
	return l0 + 24
f:
	ah = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 132, 4)))
	f = m.T0[aj].(func(*base.Module, i) j)(m, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if al != 0 {
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 72, 4)))
	if an != 3 {
		goto n
	}
m:
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A != 0 {
		goto c
	}
	goto a
b:
	return 0
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(ao) < 3 {
		H = z
		h = 2147483647
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 132, 4)))
	g = m.T0[aq].(func(*base.Module, i) j)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	if as != 0 {
		goto o
	}
	at = *I(p.Add(a, v(u(s))+v(k[24])))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 72, 4)))
	if au != 3 {
		goto p
	}
o:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		goto c
	}
	goto a
e:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 107, 1))))
	if ax != 0 {
		goto q
	}
	J = base.B2i32(v(f+-2147483648) < 18446744069414584320)
r:
	if J == 1 {
		goto a
	}
	X = -1
	if X < f {
		Y = X
		goto s
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	L = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, v(u(c))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i) i)(m, K, L, L+ay)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Y = base.I64_extend_i32_u(aB)
s:
	N = base.I32_wrap_i64(Y + f)
	if N != 0 {
		goto t
	}
	e = 0
u:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(e) < u(l) {
		goto g
	}
	goto a
p:
	if 0 < g {
		goto v
	}
	if g == 0 {
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 107, 1))))
	if av == 0 {
		goto a
	}
v:
	if v(g+-2147483648) < 18446744071562067969 {
		goto w
	}
	G = base.I32_wrap_i64(g)
x:
	aw = *I(p.Add(a, v(u(D))+4))
	H = aw
	h = G
	goto e
w:
	G = 2147483647
	goto x
q:
	J = base.B2i32(2147483647 < v(f))
	goto r
t:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, v(u(c))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, O, P, P+aD, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	e = aG
	goto u
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	S = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, R, S+e, S+l, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(c))+4))
	T = aP
	q = base.I64_extend_i32_u(aN)
	goto i
j:
	r = aa
	goto k
d:
	d = l0 + 160
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aQ != 1 {
		goto y
	}
	o = 0
	*I(p.Add(a, v(u(d))+12)) = o
	*B(p.Add(a, v(u(d))+16)) = b(o)
	aR = *I(p.Add(a, u(d)))
	Fn9058(m, aR)
	a = m.M
	*I(p.Add(a, u(d))) = o
y:
	U = 0
	*B(p.Add(a, v(u(d))+16)) = b(U)
	*I(p.Add(a, v(u(d))+4)) = base.I32_wrap_i64(r)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = aS
	aT = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(d))) = aT + e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if V != 0 {
		goto z
	}
	W = U
A:
	*I(p.Add(a, v(u(d))+12)) = W
	return d
z:
	W = V - e
	goto A
}
func Fn19741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, d, ac, ad, ae, F, G, af, ag, k, ah, ai, aj, l, H, y i
	var K, L, ak, N, al, z, O, am, an, c, P, ao, Q, R, ap, n i
	var aq, ar, as, g, A, o, C, D, at, E, au, S, av, aw, T, ax i
	var ay, az, aA, aB, q, aC, aD, aE, f, r, h, s, t, aF, w, aG i
	var V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, e i
	var x, aP, Y, Z, aa j
	_, _ = az, aN
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	ae = *I(p.Add(a, v(u(l3))+24))
	F = ad - ae
	if 4294967292 < u(F+-5) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ac
	G = 0
	Fn52178(m, 1582, G, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	e = G
a:
	m.G0 = d + 32
	return e
d:
	switch F + -2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		e = 0
		goto a
	}
b:
	return 0
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = Fn9693(m, 184, aB, 9685386)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if q == 0 {
		e = q
		goto a
	}
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aa
	aD = *I(p.Add(a, v(u(l3))+20))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	r = aD + aE<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(h)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+h&w<<(uint(f)%32))), 0, 4)))
	V = h + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(V)>>(uint(s)%32))&t)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+V&w<<(uint(f)%32))), 0, 4)))
	W = h + f
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(W)>>(uint(s)%32))&t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+W&w<<(uint(f)%32))), 0, 4)))
	X = h + 3
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(X)>>(uint(s)%32))&t)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+X&w<<(uint(f)%32))), 0, 4)))
	aN = Fn19647(m, q, d+16, aG, aI, aK, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	e = q
	goto a
f:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = Fn9693(m, 184, ap, 9685386)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if n == 0 {
		e = n
		goto a
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = Z
	ar = *I(p.Add(a, v(u(l3))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	A = ar + as<<(uint(g)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	C = 6
	D = 67108860
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(o)>>(uint(C)%32))&D)), 0, 4)))
	E = 255
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+o&E<<(uint(g)%32))), 0, 4)))
	S = o + 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(S)>>(uint(C)%32))&D)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+S&E<<(uint(g)%32))), 0, 4)))
	T = o + g
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(T)>>(uint(C)%32))&D)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+T&E<<(uint(g)%32))), 0, 4)))
	az = Fn19646(m, n, d+16, au, aw, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	e = n
	goto a
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = Fn9693(m, 184, ag, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if k == 0 {
		e = k
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = x
	ai = *I(p.Add(a, v(u(l3))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	H = ai + aj<<(uint(l)%32)
	y = *I(p.Add(a, v(u(l3))+24))
	K = 6
	L = 67108860
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(y)>>(uint(K)%32))&L)), 0, 4)))
	N = 255
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+y&N<<(uint(l)%32))), 0, 4)))
	z = 1
	O = y + z
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(O)>>(uint(K)%32))&L)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+O&N<<(uint(l)%32))), 0, 4)))
	c = Fn12992(m, k, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	*I(p.Add(a, v(u(c))+136)) = z
	*B(p.Add(a, v(u(c))+132)) = b(z)
	*I(p.Add(a, v(u(c))+128)) = l
	P = 0
	*I(p.Add(a, v(u(c))+112)) = P
	*I(p.Add(a, v(u(c))+124)) = an
	*I(p.Add(a, v(u(c))+120)) = al
	ao = 8
	*B(p.Add(a, v(u(c))+98)) = b(ao)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(P)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	aP = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Y = aP * 21
	if base.I32_wrap_i64(j(v(Y)>>32)) != 0 {
		goto h
	}
	Q = base.I32_wrap_i64(Y)
i:
	*I(p.Add(a, v(u(c))+80)) = Q
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(R)
	*I(p.Add(a, v(u(c))+172)) = R
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9876048
	e = k
	goto a
h:
	Q = -1
	goto i
}
func Fn20346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, G, n, H, J, K, L, N, o, q, O, P, r, Q, h i
	var e, s, R, S, T, U, V, W, g, X, t, Y, Z, j i
	var k, w, aa, x, ab, y, ac, z, ad, A, ae, C, af, E, ag, f d
	var l d
	F = m.G0
	c = F - 64
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 128, 4)))
	k = m.T0[J].(func(*base.Module, i) d)(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 1 {
		goto e
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		j = 0
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+44))
	P = i(*B(p.Add(a, v(u(l0))+40)))
	if P != 1 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	Q = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, Q)
	a = m.M
f:
	h = 0
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = O
	j = l0 + 24
c:
	m.G0 = c + 64
	return j
b:
	return 0
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = base.F64_abs(k)
	w = d(8.64e+16)
	aa = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(aa, w) == 0 {
		goto g
	}
	e = 497850
	f = w
a:
	s = l0 + 180
	l = base.F64_div(k, f)
	if base.F64_ge(base.F64_abs(l), d(100000)) == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+40)) = e
	*D(p.Add(a, v(u(c))+32)) = l
	R = Fn9424(m, s, 184173, c+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	g = R
d:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if X != 1 {
		goto i
	}
	t = 0
	*I(p.Add(a, v(u(l0))+172)) = t
	*B(p.Add(a, v(u(l0))+176)) = b(t)
	Y = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, Y)
	a = m.M
i:
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+160)) = l0 + 180
	Z = 0
	*B(p.Add(a, v(u(l0))+176)) = b(Z)
	*I(p.Add(a, v(u(l0))+164)) = g
	*I(p.Add(a, v(u(l0))+168)) = 16043876
	j = l0 + 160
	goto c
j:
	*I(p.Add(a, v(u(c))+4)) = 124109
	*I(p.Add(a, u(c))) = base.I32_trunc_sat_f64_s(k)
	V = Fn9424(m, l0+180, 184377, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	g = V
	goto d
g:
	x = d(3.6e+15)
	ab = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ab, x) != 0 {
		e = 341085
		f = x
		goto a
	}
	y = d(6e+13)
	ac = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ac, y) != 0 {
		e = 287893
		f = y
		goto a
	}
	z = d(1e+12)
	ad = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ad, z) != 0 {
		e = 202487
		f = z
		goto a
	}
	A = d(1e+09)
	ae = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ae, A) != 0 {
		e = 133940
		f = A
		goto a
	}
	C = d(1e+06)
	af = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(af, C) != 0 {
		e = 104169
		f = C
		goto a
	}
	E = d(1000)
	ag = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ag, E) == 0 {
		goto j
	}
	e = 131533
	f = E
	goto a
h:
	*I(p.Add(a, v(u(c))+24)) = e
	*D(p.Add(a, v(u(c))+16)) = l
	T = Fn9424(m, s, 182971, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	g = T
	goto d
}
func Fn21971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, K, w, o, L, x, N, O, P, Q, R, y, S, T, U i
	var V, W, l, X, Y, Z, s, z, A, aa, ab, ac, C, ad, D, ae i
	var e, n, c, af, E, g, ag, ah, ai, q, aj, r, ak, al, am, f i
	var t, F j
	G = m.G0
	d = G - 48
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1084, 4)))
	if o == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if L != 3 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, x, N, 764914)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto h
	}
	y = *I(p.Add(a, k[25]))
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, y, S, 963669)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
h:
	l = 1
	X = Fn13023(m, l0, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		f = l
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	z = s & 223
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1280, 4)))
	if A != 0 {
		goto i
	}
	if s|32 == 110 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 771466
	*I(p.Add(a, u(d))) = 963669
	Fn52178(m, 1363, 0, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = l
b:
	m.G0 = d + 48
	return f
e:
	f = 0
	goto b
c:
	al = Fn21970(m, l0, l1, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		f = 1
		goto b
	}
	goto e
a:
	return 0
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	D = Fn9693(m, 248, ad, 9685386)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D == 0 {
		f = l
		goto b
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = t
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	c = Fn12992(m, D, d+24)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = t
	*I(p.Add(a, v(u(c))+140)) = n
	*I(p.Add(a, v(u(c))+136)) = e
	*I(p.Add(a, v(u(c))+132)) = e
	*B(p.Add(a, v(u(c))+124)) = b(e)
	*I(p.Add(a, v(u(c))+120)) = n
	*I(p.Add(a, v(u(c))+116)) = e
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, u(c))) = 9927408
	if n == e {
		E = e
		goto j
	}
	af = Fn9478(m, n)
	a = m.M
	E = af
j:
	*I(p.Add(a, v(u(c))+60)) = E
	*I(p.Add(a, v(u(c))+56)) = n
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = F
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(g)
	*I(p.Add(a, v(u(c))+204)) = g
	*B(p.Add(a, v(u(c))+200)) = b(g)
	*I(p.Add(a, v(u(c))+196)) = g
	ag = 65535
	*H(p.Add(a, v(u(c))+192)) = h(ag)
	*I(p.Add(a, v(u(c))+188)) = g
	*B(p.Add(a, v(u(c))+184)) = b(g)
	*J(p.Add(a, v(u(c))+176)) = 4294967295
	*I(p.Add(a, v(u(c))+48)) = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))) = b(C)
	*J(p.Add(a, v(u(c))+236)) = 1
	*I(p.Add(a, v(u(c))+228)) = -1
	*I(p.Add(a, v(u(c))+216)) = base.B2i32(z == 78)
	*I(p.Add(a, v(u(c))+212)) = 9933540
	*I(p.Add(a, u(c))) = 9932856
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = -4294967296
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = c
	ah = Fn10068(m, c, l1, d+44)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = l
		goto b
	}
	q = *I(p.Add(a, v(u(w))+1084))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1272, 4)))
	r = *I(p.Add(a, v(u(d))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = r
	*I(p.Add(a, v(u(q))+1272)) = r + 220
	ak = *I(p.Add(a, v(u(q))+1264))
	*I(p.Add(a, v(u(q))+1264)) = ak + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4))) = 0
	goto e
d:
	ac = *I(p.Add(a, v(u(o))+1276))
	C = base.B2i32(ac != 0)
	goto f
i:
	if z != 78 {
		goto g
	}
	if A != 2 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 915668
	*I(p.Add(a, v(u(d))+16)) = 764914
	Fn52178(m, 1363, 0, d+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = l
	goto b
g:
	if s|32 == 110 {
		goto d
	}
	C = 1
	goto f
}
func Fn22158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, k, e, ai, d, E, aj, g, ak, G, H, n, o, al, w, r i
	var K, am, x, y, an, z, L, ao, N, ap, O, aq, P, Q, q, R i
	var c, ar, A, T, as, U, at, V, W, X, au, av, aw, ax, ay, az i
	var h, aA, l, s, Y, Z, C, aB, aa, t, ab, aC, D, aD, ac, aE i
	var ad, ae i
	var aF, aG j
	var af, ag f
	ah = m.G0
	k = ah - 16
	m.G0 = k
	e = Fn12247(m, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto i
	}
	q = 0
a:
	R = l1 + 16
	c = Fn22165(m, R, 1, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	A = 0
	*I(p.Add(a, u(c))) = A
	T = l3 + 8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = as
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aF
	*J(p.Add(a, u(l3))) = 0
	*I(p.Add(a, u(T))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = R
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(U)
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	at = *I(p.Add(a, v(u(l1))+20))
	ag = base.F32_convert_i32_u(at + U)
	if d == A {
		goto j
	}
	if base.F32_lt(base.F32_mul(af, base.F32_convert_i32_u(d)), ag) == 0 {
		l = d
		s = q
		goto c
	}
j:
	V = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	W = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ag, af)))
	if u(W) < u(V) {
		goto k
	}
	X = W
l:
	Fn22167(m, l1, X)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	l = h
	s = (h + -1) & e
c:
	Y = *I(p.Add(a, u(l1)))
	Z = Y + s<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if C != 0 {
		goto o
	}
	aB = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(c))) = aB
	*I(p.Add(a, v(u(l1))+12)) = c
	*I(p.Add(a, u(Z))) = l1 + 12
	aa = *I(p.Add(a, u(c)))
	if aa == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = l + -1
	if l&ab != 0 {
		goto p
	}
	D = t & ab
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+D<<2)), 0, 4))) = c
d:
	ac = 1
	aE = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aE + ac
	ad = ac
	ae = c
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ad)
	*I(p.Add(a, u(l0))) = ae
	m.G0 = k + 16
	return
b:
	return
i:
	E = base.I32_popcnt(d)
	if 1 < u(E) {
		goto r
	}
	g = (d + -1) & e
f:
	ak = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ak+g<<2)), 0, 4)))
	if G == 0 {
		q = g
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		q = g
		goto a
	}
	n = H
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto t
	}
	if 1 < u(E) {
		goto u
	}
	w = o & (d + -1)
g:
	if w != g {
		q = g
		goto a
	}
v:
	Q = *I(p.Add(a, u(n)))
	if Q != 0 {
		n = Q
		goto s
	}
	q = g
	goto a
r:
	if u(e) < u(d) {
		g = e
		goto f
	}
	aj = base.I32_rem_u_s(e, d)
	g = aj
	goto f
t:
	r = n + 8
	K = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if x < K {
		goto w
	}
	y = x
x:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if z < 0 {
		goto y
	}
	L = z
z:
	if y != L {
		P = K
		goto A
	}
	ao = *I(p.Add(a, u(r)))
	if x < 0 {
		goto B
	}
	N = r
C:
	ap = *I(p.Add(a, u(l2)))
	if z < 0 {
		goto D
	}
	O = l2
E:
	aq = Fn9463(m, N, O, y)
	a = m.M
	P = base.B2i32(aq == 0)
A:
	if P == 0 {
		goto v
	}
	ad = 0
	ae = n
	goto q
u:
	if u(o) < u(d) {
		w = o
		goto g
	}
	al = base.I32_rem_u_s(o, d)
	w = al
	goto g
w:
	y = am
	goto x
y:
	L = an
	goto z
B:
	N = ao
	goto C
D:
	O = ap
	goto E
m:
	av = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+8)), 4, 1))))
	if aw != 1 {
		goto F
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ax {
		goto h
	}
	ay = *I(p.Add(a, v(u(c))+8))
	az = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ay, az&2147483647)
	a = m.M
h:
	Fn9058(m, c)
	a = m.M
G:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
k:
	X = V
	goto l
F:
	if c == 0 {
		goto G
	}
	goto h
n:
	if !(u(h) <= u(e)) {
		l = h
		s = e
		goto c
	}
	aA = base.I32_rem_u_s(e, h)
	l = h
	s = aA
	goto c
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(c))) = aD
	*I(p.Add(a, u(C))) = c
	goto d
p:
	if u(t) < u(l) {
		D = t
		goto e
	}
	aC = base.I32_rem_u_s(t, l)
	D = aC
	goto e
}
func Fn22585(m *base.Module, l0 int32) int32 {
	a := m.M
	var ap, e, aq, h, y, z, A, ar, as, at, au, av, aw, ax, ay, o i
	var az, aA, aB, C, aC, D, E, aD, d, f, F, aE, G, k, c, aF i
	var aG, K, aH, L, g, aI, aJ, aK, N, O, P, Q, R, S, n, T i
	var U, aL, V, aM, W, aN, X, Y, aO, Z, aP, aQ, q, aa, ab, ac i
	var ad, ae, aR, aS, af, r, s, aT, ag, aU, ah, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, t, ai, aj, ak, a4, a5, a6, al, a7, a8, w, am i
	var a9, ba, bb, bc, bd, be, an, x, l, ao i
	var bf, bg, bh j
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	h = aq
i:
	if h == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	A = *I(p.Add(a, v(u(y))+4))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if ar&32 == 0 {
		goto g
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if as&1 != 0 {
		goto g
	}
	at = *I(p.Add(a, u(h)))
	au = i(*H(p.Add(a, v(u(h))+8)))
	av = Fn14724(m, A, z, at, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = av
j:
	if o != 0 {
		goto k
	}
	az = *I(p.Add(a, v(u(l0))+76))
	aA = Fn22586(m, l0, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto d
	}
e:
	x = *I(p.Add(a, v(u(l0))+24))
	if x == 0 {
		goto l
	}
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(x))) = bh + 1
l:
	l = 0
b:
	m.G0 = e + 16
	return l
c:
	ao = 0
	*I(p.Add(a, v(u(l0))+76)) = ao
	h = ao
	goto i
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if D != 0 {
		goto m
	}
	l = -1
	goto b
g:
	ax = Fn14722(m, A, z)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		o = ax
		goto j
	}
a:
	return 0
k:
	C = Fn18612(m, l0, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if C != -1 {
		l = C
		goto b
	}
	goto d
m:
	E = D + -1
	*I(p.Add(a, v(u(l0))+80)) = E
	aD = *I(p.Add(a, v(u(l0))+56))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aD+E<<2)), 0, 4)))
	*I(p.Add(a, v(u(l0))+76)) = d
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))))
	F = 0
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	G = base.B2i32(f&32 == F) | aE
	k = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	if aF == F {
		goto n
	}
	if G&1 == 0 {
		goto o
	}
	aG = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aG
	K = i(*H(p.Add(a, v(u(d))+8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = K
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = aH
	if f&4 != 0 {
		goto p
	}
	L = i(u(f^-1)>>5) & 1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = L
	if K != 0 {
		goto r
	}
	g = 0
s:
	if g == 0 {
		goto t
	}
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(c))+224)) = bf
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bg
	*I(p.Add(a, v(u(c))+260)) = c + 224
	aI = *I(p.Add(a, v(u(c))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 160, 4)))
	aK = *I(p.Add(a, v(u(c))+276))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aK*112)), 52, 4)))
	*I(p.Add(a, v(u(c))+252)) = N
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if P == 3 {
		goto u
	}
	Q = O
v:
	if P == 4 {
		goto w
	}
	R = Q
x:
	*I(p.Add(a, v(u(c))+244)) = R
	S = *I(p.Add(a, v(u(g))+4))
	if S == 0 {
		Y = O
		goto y
	}
	n = N
	T = 0
z:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 132, 4)))
	V = 0
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 136, 1))))
	W = base.B2i32(aL == V) | aM
	if W&1 == V {
		goto A
	}
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+14)), 0, 2))))
	X = T + aN
	if u(X) < u(S) {
		n = n + 24
		T = X
		goto z
	}
A:
	Y = W ^ 1
y:
	aO = Y & 1
	*B(p.Add(a, v(u(c))+264)) = b(aO)
B:
	Z = *I(p.Add(a, v(u(c))+220))
	if Z == 0 {
		goto C
	}
	aP = 1
	*B(p.Add(a, v(u(c))+257)) = b(aP)
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 1))) = b(aQ)
C:
	*I(p.Add(a, v(u(c))+240)) = 1
	q = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ab = *I(p.Add(a, v(u(l0))+76))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 2))))
	if ac&2 != 0 {
		r = aa
		s = q
		goto f
	}
	t = ab
	ai = aa
	aj = ac
	ak = q
D:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 56, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aj&8 != 0 {
		goto E
	}
	al = 7
F:
	a7 = Fn14719(m, ai, a4, a5, a6, al)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = a7
G:
	if w == 0 {
		goto H
	}
	am = Fn18612(m, l0, w)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if am == -1 {
		goto c
	}
	l = am
	goto b
h:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	a0 = *I(p.Add(a, v(u(d))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	a2 = Fn14719(m, c, aZ, a0, a1, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	w = a2
	goto G
f:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	ag = Fn14723(m, r, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ag == 0 {
		goto I
	}
	ah = Fn18612(m, l0, ag)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ah != -1 {
		l = ah
		goto b
	}
	goto c
o:
	ad = 0
	*I(p.Add(a, v(u(c))+260)) = ad
	ae = *I(p.Add(a, v(u(c))+220))
	if ae == ad {
		goto J
	}
	aR = 1
	*B(p.Add(a, v(u(c))+257)) = b(aR)
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 1))) = b(aS)
J:
	af = 0
	*I(p.Add(a, v(u(c))+240)) = af
	if f&2 == af {
		goto h
	}
	r = c
	s = k
	goto f
n:
	if f&2 != 0 {
		r = c
		s = k
		goto f
	}
	if G&1 != 0 {
		t = d
		ai = c
		aj = f
		ak = k
		goto D
	}
	goto h
p:
	L = 3
	goto q
r:
	g = e
	goto s
t:
	*I(p.Add(a, v(u(c))+260)) = 0
	goto B
u:
	Q = -1
	goto v
w:
	R = 1
	goto x
I:
	aW = *I(p.Add(a, v(u(l0))+76))
	aX = Fn22586(m, l0, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto c
	}
	goto e
E:
	al = 4
	goto F
H:
	ba = *I(p.Add(a, v(u(l0))+76))
	bb = Fn22586(m, l0, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto c
	}
	bd = *I(p.Add(a, v(u(l0))+76))
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 12, 2))))
	an = 48
	if be&an != an {
		goto e
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
	goto e
}
func Fn25006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, w, c, n, e, x, y, z, g, A, o, C, q, D, E, F i
	var G, K, L, N, O, P, Q, R, T, U, k, V, r, W, l, s i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var f, am, t, an, ao j
	_, _, _, _, _, _ = A, D, Q, V, af, ak
	d = 0
	w = m.G0
	c = w - 704
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))) = b(d)
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = f
	*J(p.Add(a, v(u(c))+32)) = 8796093024256
	n = 18399584
	*I(p.Add(a, v(u(c))+28)) = n
	*I(p.Add(a, v(u(c))+24)) = n
	*J(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8))) = f
	*I(p.Add(a, v(u(c))+616)) = d
	*I(p.Add(a, v(u(c))+88)) = d
	*B(p.Add(a, v(u(c))+86)) = b(d)
	*H(p.Add(a, v(u(c))+84)) = h(d)
	*I(p.Add(a, v(u(c))+72)) = 14814388
	*I(p.Add(a, v(u(c))+76)) = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(c+656)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4))) = d
	*J(p.Add(a, v(u(c))+660)) = 1
	*I(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+64)) = c + 68
	*J(p.Add(a, v(u(c))+648)) = f
	*I(p.Add(a, v(u(c))+604)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 672, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 676, 8))) = f
	*B(p.Add(a, v(u(c))+92)) = b(d)
	e = Fn9646(m, c+4, 1020181)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn7985(m, c+692, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 703, 1))))
	A = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	o = c + 692
e:
	C = *I(p.Add(a, v(u(c))+696))
	if g < 0 {
		goto f
	}
	q = g
g:
	D = Fn7953(m, e, o, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	N = i(*S(p.Add(a, v(u(c))+703)))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, v(u(c))+692))
	P = *I(p.Add(a, v(u(c))+700))
	Fn9018(m, O, P&2147483647)
	a = m.M
i:
	Q = Fn7953(m, e, 1025740, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	V = base.B2i32(k < 0)
	if k < 0 {
		goto j
	}
	r = e
k:
	W = *I(p.Add(a, v(u(e))+4))
	if k < 0 {
		goto l
	}
	l = k
m:
	s = Fn52155(m, T, r, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+692)) = 10271696
	if s != 0 {
		goto n
	}
	t = 0
o:
	*J(p.Add(a, v(u(c))+696)) = t | base.I64_extend_i32_u(s)
	Y = Fn25018(m, c+16, c+692)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < ah {
		goto p
	}
	ai = *I(p.Add(a, u(e)))
	aj = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
p:
	ak = Fn25010(m, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	m.G0 = c + 704
	return Y
b:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn25010(m, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
c:
	return 0
a:
	aa = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ab {
		goto q
	}
	ac = *I(p.Add(a, u(e)))
	ad = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto b
h:
	F = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 703, 1))))
	if -1 < G {
		goto r
	}
	K = *I(p.Add(a, v(u(c))+692))
	L = *I(p.Add(a, v(u(c))+700))
	Fn9018(m, K, L&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
d:
	o = z
	goto e
f:
	q = C
	goto g
j:
	r = U
	goto k
l:
	l = W
	goto m
n:
	t = base.I64_extend_i32_u(l) << 32
	goto o
}
func Fn25093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, n, x, y, z, A, e, C, k, D, E, F, c, o, d, G i
	var K, L, N, O, P, q, Q, R, S, r, T, U, V, f, W, X i
	var s, Y, Z, aa, t i
	var l, g, ab j
	_ = Y
	w = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, n, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		t = 1
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *I(p.Add(a, v(u(e))+4))
	if u(C-k) < 272 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = k + 272
	c = k
d:
	if c != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+132)) = 0
	return 1
b:
	return t
a:
	return 0
c:
	D = Fn52150(m, e, 272)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto d
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 4398046512128
	o = 18399584
	*I(p.Add(a, v(u(c))+12)) = o
	*I(p.Add(a, v(u(c))+8)) = o
	d = 0
	*I(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = d
	*B(p.Add(a, v(u(c))+56)) = b(d)
	*I(p.Add(a, v(u(c))+48)) = d
	*I(p.Add(a, v(u(c))+44)) = 9761244
	*I(p.Add(a, v(u(c))+36)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = d
	*I(p.Add(a, u(c))) = 10739540
	G = *I(p.Add(a, v(u(l0))+136))
	*J(p.Add(a, v(u(c))+24)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(d)
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17901596, 4)))
	*I(p.Add(a, v(u(c))+40)) = K
	*I(p.Add(a, v(u(c))+64)) = G
	*I(p.Add(a, v(u(c))+52)) = c + 4
	base.MemoryFill(m, c+72, i(0), i(57))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = -1
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	P = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 2))) = h(P)
	*I(p.Add(a, v(u(c))+164)) = O
	base.MemoryFill(m, c+176, i(0), i(33))
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = q
	*I(p.Add(a, v(u(c))+92)) = q
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+380)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 8))) = g
	r = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(c))+256)) = S
	*I(p.Add(a, v(u(l0))+132)) = c
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn27391(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 0
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	W = Fn27387(m, l0, l1, U, f, ab|4096, 9359917, f, f, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+132))
	if W == 0 {
		goto f
	}
	Y = Fn25090(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 1
f:
	aa = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 224, 4))) = aa
	t = 0
	goto b
}
func Fn25641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, d, c, l, S, T, n, o, U, q, V, r, W, X, Y, Z i
	var aa, s, ab, ac, t, w, ad, e, x, y, ae, z, A, C, af, f i
	var D, ag, E, F, G, ah, g, H, ai, K, L, N, aj, h, O, ak i
	var P, k, al i
	var am, Q, an j
	R = m.G0
	d = R - 32
	m.G0 = d
	c = l0
e:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l == 31 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if T == 0 {
		r = l
		goto d
	}
a:
	m.G0 = d + 32
	return
c:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	c = al
	goto e
b:
	k = 100
	goto c
d:
	switch r&255 + -13 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		goto a
	case 12:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		k = 96
		goto c
	case 19:
		goto n
	case 21:
		goto o
	case 22:
		goto p
	case 29:
		goto b
	}
f:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = Q
	*I(p.Add(a, v(u(d))+4)) = d + 8
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))) = b(n)
	*I(p.Add(a, v(u(d))+24)) = d + 31
	*I(p.Add(a, v(u(d))+20)) = d + 4
	Fn13914(m, c, d+20)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	an = *J(p.Add(a, v(u(d))+8))
	q = U | base.B2i32(am&an != Q)
	*B(p.Add(a, u(o))) = b(q)
	if q&n != 0 {
		goto a
	}
	V = i(*B(p.Add(a, u(c))))
	r = V
	goto d
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if N == 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(L))+4))
	h = aj
	O = N << 2
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25641(m, ak, l1, l2)
	a = m.M
	P = O + -4
	if P != 0 {
		h = h + 4
		O = P
		goto q
	}
	goto a
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(F))+4))
	g = ah
	H = G << 2
r:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25641(m, ai, l1, l2)
	a = m.M
	K = H + -4
	if K != 0 {
		g = g + 4
		H = K
		goto r
	}
	goto a
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(A))+4))
	f = af
	D = C << 2
s:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25641(m, ag, l1, l2)
	a = m.M
	E = D + -4
	if E != 0 {
		f = f + 4
		D = E
		goto s
	}
	goto a
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25641(m, ac, l1, l2)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if w == 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(t))+4))
	e = ad
	x = w * 36
t:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	if y != l1 {
		goto u
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25642(m, ae, y, l2)
	a = m.M
u:
	z = x + -36
	if z != 0 {
		e = e + 36
		x = z
		goto t
	}
	goto a
o:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if s != l1 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+96))
	Fn25642(m, ab, s, l2)
	a = m.M
	goto a
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25641(m, aa, l1, l2)
	a = m.M
	k = 108
	goto c
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25641(m, Z, l1, l2)
	a = m.M
	goto b
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25641(m, Y, l1, l2)
	a = m.M
	goto b
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25641(m, X, l1, l2)
	a = m.M
	goto b
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25641(m, W, l1, l2)
	a = m.M
	goto b
}
func Fn25672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, F, d, s, G, H, b, J, K, L, N, O, P, Q, y, R i
	var S, T, U, V, W, X, Y, Z, n, aa, t, ab, ac, ad, c, z i
	var ae, af, o, ag, w, ah, ai, aj, e, ak, al, am, g, h, j, f i
	var A, B, q, an, ao, C, ap, r, D, aq, ar, as, at, E, au, x i
	var k i
	l = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	if l1 != 0 {
		goto f
	}
	h = l3
	j = l
	f = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = j
	if l4 == 0 {
		x = f
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A == B {
		x = f
		goto d
	}
	q = A
g:
	an = *I(p.Add(a, u(l4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	C = 2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(C)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ap+q&255<<(uint(C)%32))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1060, 4)))
	if D == 0 {
		goto h
	}
	aq = *I(p.Add(a, v(u(r))+520))
	ar = Fn25672(m, l0, D, d+8, h, aq, r+1064)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto i
	}
	at = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(r))+1060)) = at
h:
	E = q + 1
	if B != E {
		q = E
		goto g
	}
	au = *I(p.Add(a, v(u(d))+12))
	x = au
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	k = 0
c:
	m.G0 = d + 16
	return k
f:
	s = 1
	G = Fn25731(m, l0, l1, d+12, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		k = s
		goto c
	}
	b = *I(p.Add(a, v(u(d))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 224, 4)))
	m.T0[K].(func(*base.Module, i))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if O == 3 {
		k = s
		goto c
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	y = m.T0[Q].(func(*base.Module, i) i)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y == 2 {
		goto j
	}
	if y != 12 {
		h = l3
		j = l
		f = b
		goto b
	}
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 672, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 14 {
		h = l3
		j = l
		f = b
		goto b
	}
	g = b + 180
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l3
	h = g
	j = g
	f = b
	goto b
a:
	return 0
j:
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 672, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 19 {
		h = l3
		j = l
		f = b
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, v(u(n))+4))
	if u(aa-t) < 24 {
		goto k
	}
	*I(p.Add(a, v(u(n))+4)) = t + 24
	c = t
l:
	if c == 0 {
		k = s
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 14814388
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = z
	*I(p.Add(a, v(u(c))+4)) = z
	*I(p.Add(a, v(u(c))+12)) = c + 8
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	w = *I(p.Add(a, v(u(o))+4))
	if u(ag-w) < 8 {
		goto m
	}
	*I(p.Add(a, v(u(o))+4)) = w + 8
	e = w
n:
	if e != 0 {
		goto o
	}
	ak = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 0
	g = c
	goto e
k:
	ab = Fn52150(m, n, 24)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		c = ab
		goto l
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ah = Fn52150(m, o, 8)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		e = ah
		goto n
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = b
	al = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = e
	am = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = am + 1
	g = c
	goto e
i:
	k = 1
	goto c
}
func Fn25927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, e, aH, aI, C, aJ, W, aK, aL, aM, l, aN, X, Y, D, q i
	var r, E, F, aO, s, t, G, aP, Z, aa, n, ab, c, ac, aQ, aR i
	var w, ad, ae, af, aS, aT, ag, ah, aU, b, ai, aV, aW, aj, o, ak i
	var al, aX, aY, am, an, aZ, d, ao, ap, a0, H, aq, K, L, ar, a1 i
	var N, as, x, at, au, av, O, y, P, aw, ax, f, a2, g, Q, ay i
	var R, a3, az, aA, S, z, T, a4, U, a5, aB, h, a6, a7, V, aC i
	var A, a8, aD, k i
	var a9, aE, aF j
	aG = m.G0
	e = aG - 48
	m.G0 = e
	switch l2 + -2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if aM < l2 {
		goto g
	}
	l = *I(p.Add(a, u(l3)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aN
	X = 4
	Y = l + X
	D = l0 + X
	if D == l1 {
		goto h
	}
	q = l0
	r = Y
	E = D
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 111, 1))))
	if aO&1 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = F
	s = q + 4
	t = r
k:
	G = E + 4
	if G != l1 {
		q = s
		r = t
		E = G
		goto i
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aP
	Z = s + 4
	if u(t) <= u(l) {
		k = Z
		goto a
	}
	V = Z
	aC = t
l:
	A = 0
m:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V+A)), 0, 4))) = a8
	aD = A + 4
	if u(l+aD) < u(aC) {
		A = aD
		goto m
	}
	k = V
a:
	m.G0 = e + 48
	return k
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 111, 1))))
	if aJ&1 != 0 {
		goto n
	}
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = W
	*I(p.Add(a, u(l0))) = C
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aK
	*I(p.Add(a, u(l1))) = W
	k = l1
	goto a
e:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = aI
	*I(p.Add(a, u(l1))) = aH
	k = l1
	goto a
n:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aL
	*I(p.Add(a, u(l1))) = C
	a9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(a9, j(32))
	k = l0 + 4
	goto a
h:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, u(l0))) = a7
	V = D
	aC = Y
	goto l
g:
	aa = 2
	n = base.I32_div_s(l2, aa)
	ab = n << (uint(aa) % 32)
	c = l0 + ab
	ac = c + -4
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 111, 1))))
	if aR&1 == 0 {
		ag = n
		ah = ac
		goto c
	}
	w = ab
	ad = n
o:
	if w != 4 {
		goto p
	}
	b = l0
q:
	ai = l2 - n
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 111, 1))))
	if aW&1 == 0 {
		goto r
	}
	am = c
	an = ai
s:
	aF = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = aF
	*J(p.Add(a, v(u(e))+8)) = aF
	aZ = Fn25927(m, am, l1, an, e+8)
	a = m.M
	d = aZ
t:
	ao = e + 24
	if b == c {
		h = d
		goto b
	}
	if c != d {
		goto u
	}
	h = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = d
	*I(p.Add(a, u(ao))) = h
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	k = a6
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = F
	s = q
	t = r + 4
	goto k
c:
	aE = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = aE
	*J(p.Add(a, v(u(e))+16)) = aE
	aU = Fn25927(m, l0, ah, ag, e+16)
	a = m.M
	b = aU
	goto q
v:
	ag = ae
	ah = l0 + af + -4
	goto c
p:
	ae = ad + -1
	af = w + -4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0+w+-8)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 111, 1))))
	if aT&1 != 0 {
		w = af
		ad = ae
		goto o
	}
	goto v
r:
	aj = 4
	o = n<<2 + l0 + aj
	ak = ai
w:
	if o == l1 {
		d = l1 + aj
		goto t
	}
	al = ak + -1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 111, 1))))
	if aY&1 == 0 {
		o = o + 4
		ak = al
		goto w
	}
	am = o + 0
	an = al
	goto s
u:
	ap = b + 4
	if ap != c {
		goto x
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	H = d - c
	if H == 0 {
		goto y
	}
	base.MemoryCopy(m, b, ap, H)
y:
	aq = b + H
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = a0
	h = aq
	goto b
x:
	if c+4 != d {
		goto z
	}
	K = d + -4
	L = K - b
	ar = d - L
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if K == b {
		goto d
	}
	if L == 0 {
		goto d
	}
	base.MemoryCopy(m, ar, b, L)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = a1
	h = ar
	goto b
z:
	N = c - b
	as = 2
	x = N >> (uint(as) % 32)
	at = d - c
	au = at >> (uint(as) % 32)
	if x == au {
		goto A
	}
	O = x
	P = au
	av = O
	y = P
B:
	aw = base.I32_rem_s(av, y)
	if aw != 0 {
		O = y
		P = aw
		av = O
		y = P
		goto B
	}
	ax = b + y<<2
C:
	f = ax + -4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = f + N
	R = f
	g = Q
	ay = R
D:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = a3
	az = 2
	aA = (d - g) >> (uint(az) % 32)
	if x < aA {
		goto E
	}
	S = b + (x-aA)<<(uint(az)%32)
F:
	if S != f {
		Q = S
		R = g
		g = Q
		ay = R
		goto D
	}
	*I(p.Add(a, u(g))) = a2
	if f != b {
		ax = f
		goto C
	}
	h = b + at
	goto b
A:
	z = 0
G:
	T = b + z
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = c + z
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(T))) = a5
	*I(p.Add(a, u(U))) = a4
	if T+4 == c {
		goto H
	}
	aB = 4
	if U+aB != d {
		z = z + aB
		goto G
	}
H:
	h = c
	goto b
E:
	S = g + N
	goto F
}
func Fn27184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, E, c, F, G, t, w, H, K, L, N, O, P, Q, R i
	var S, T, x, U, V, W, X, Y, n, f, Z, o, aa, ab, ac, d i
	var ad, ae, af, ag, q, y, z, A, g, r, ah, B, ai, aj, h, ak i
	var s, al, am, an, e, ao, ap, aq, ar, as, at, au, av, k, C, l i
	var aw, ax, ay, az, aA, aB, aC, aD j
	_, _ = af, as
	D = m.G0
	b = D - 32
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	c = Fn27178(m, l2, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	t = 4
	w = 0
i:
	H = *I(p.Add(a, u(l4)))
	K = Fn27179(m, l3, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 136, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = (ay^-1)&4194304 | az
	if c != 0 {
		goto d
	}
	O = *I(p.Add(a, u(l4)))
	P = Fn27180(m, l2, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		x = 1
		goto e
	}
	n = 2
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	o = *I(p.Add(a, v(u(f))+4))
	if u(Z-o) < 8 {
		goto k
	}
	*I(p.Add(a, v(u(f))+4)) = o + 8
	d = o
l:
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	ad = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(d))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	af = Fn23849(m, ae, b+28)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = 0
	if c == q {
		l = q
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if y == 0 {
		l = q
		goto c
	}
	z = 0
	A = z
	g = z
	r = y
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ah+g)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	if ai != 3 {
		k = r
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 132, 4)))
	if aj == 0 {
		k = r
		goto g
	}
	h = *I(p.Add(a, v(u(l1))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = *I(p.Add(a, v(u(h))+4))
	if u(ak-s) < 8 {
		goto n
	}
	*I(p.Add(a, v(u(h))+4)) = s + 8
	e = s
o:
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 1
	ao = *I(p.Add(a, v(u(c))+52))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+g)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4)))
	*I(p.Add(a, u(e))) = aq
	*I(p.Add(a, v(u(b))+24)) = e
	ar = *I(p.Add(a, v(u(l0))+4))
	as = Fn23849(m, ar, b+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+4))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 136, 8)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = (aC^-1)&2 | aD
	av = *I(p.Add(a, v(u(c))+12))
	k = av
g:
	C = A + 1
	if u(C) < u(k) {
		A = C
		g = g + 24
		r = k
		goto m
	}
	l = 0
c:
	m.G0 = b + 32
	return l
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 136, 8)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = (aw^-1)&16 | ax
	t = 0
	w = 1
	goto i
a:
	return 0
b:
	l = 1
	goto c
d:
	X = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 835893
	*I(p.Add(a, u(b))) = X
	Fn52178(m, 3939, 0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
p:
	if c != 0 {
		n = t
		goto f
	}
	V = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = V
	Fn52178(m, 3940, 0, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 136, 8)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = (aA^-1)&8589934592 | aB
	if x != 0 {
		goto d
	}
	n = 3
	goto f
j:
	R = *I(p.Add(a, u(l4)))
	S = Fn27180(m, l2, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	x = w
	goto e
k:
	aa = Fn52150(m, f, 8)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = aa
		goto l
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	al = Fn52150(m, h, 8)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		e = al
		goto o
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28248(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, C, c, f, D, r, h, E, F, G, s, H, K, t, l, g i
	var L, N, w, O, x, n, o, y, P, Q, R, S, T, U, V, W i
	var X, Y, q, z, Z, aa i
	var e, A, ab j
	_, _ = X, Z
	d = 0
	e = 0
	C = m.G0
	c = C - 352
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+101)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = d
	*B(p.Add(a, v(u(c))+56)) = b(d)
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+28)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(d)
	*B(p.Add(a, v(u(c))+120)) = b(d)
	*B(p.Add(a, v(u(c))+116)) = b(d)
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+84)) = d
	*B(p.Add(a, v(u(c))+80)) = b(d)
	*I(p.Add(a, v(u(c))+64)) = 14814388
	*J(p.Add(a, v(u(c))+96)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4))) = d
	f = 1
	*B(p.Add(a, v(u(c))+232)) = b(f)
	*B(p.Add(a, v(u(c))+212)) = b(f)
	*I(p.Add(a, v(u(c))+208)) = d
	*I(p.Add(a, v(u(c))+200)) = d
	*B(p.Add(a, v(u(c))+192)) = b(f)
	*B(p.Add(a, v(u(c))+172)) = b(f)
	*I(p.Add(a, v(u(c))+168)) = d
	*I(p.Add(a, v(u(c))+160)) = d
	*J(p.Add(a, v(u(c))+152)) = 844437815033859
	*B(p.Add(a, v(u(c))+148)) = b(d)
	*I(p.Add(a, v(u(c))+144)) = d
	*I(p.Add(a, v(u(c))+68)) = c + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9116, 4)))
	*I(p.Add(a, v(u(c))+240)) = D
	A = *J(p.Add(a, base.MemoryEA(m, 0, 10831072, 8)))
	*J(p.Add(a, v(u(c))+136)) = A
	*J(p.Add(a, v(u(c))+128)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+260)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+316)), 0, 1))) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+340)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = d
	r = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 8))) = 1099511628032
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4))) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = -1
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+248)) = h
	*I(p.Add(a, v(u(c))+324)) = h
	*I(p.Add(a, v(u(c))+328)) = h
	E = *I(p.Add(a, v(u(l0))+v(k[26])))
	if E != 0 {
		z = d
		goto f
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	F = Fn28245(m, l0, c+12, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 1
	if F != 0 {
		q = s
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+v(k[27])))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	t = l0 + 9104
	l = t
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g != K {
		goto g
	}
	q = 0
b:
	z = q
f:
	Z = Fn28249(m, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	m.G0 = c + 352
	return z
a:
	W = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn28249(m, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
d:
	return 0
e:
	U = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, u(c))) = U
	Fn52178(m, 1060, 0, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = s
	goto b
g:
	L = *I(p.Add(a, v(u(l0))+v(k[27])))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = t
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if n == N {
		l = g
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w == o {
		l = g
		goto c
	}
	y = *I(p.Add(a, k[25]))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, y, O, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		x = n
		goto h
	}
	goto e
	goto e
}
func Fn28327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ac, b, e, ad, ae, af, ag, s, t, ah, w, x, ai, y, d i
	var z, g, aj, A, B, ak, C, D, h, al, E, F, G, H, k, am i
	var K, L, N, an, O, l, ao, P, Q, R, ap, aq, S, ar, T, n i
	var as, U, V, W, at, X, o, au, q, Y, Z, av, aa, aw, ax, ab i
	var ay, az, c i
	var aA, aB, f, aC j
	r = 0
	ac = m.G0
	b = ac - 112
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = r
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 196, 4)))
	af = Fn25107(m, l0, ae, b+84)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		c = r
		goto b
	}
	s = *I(p.Add(a, v(u(b))+84))
	if s != 0 {
		x = s
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1744, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	if t != 0 {
		goto d
	}
	w = ah
e:
	x = w
c:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	d = l1 + 1724
	z = Fn9478(m, y)
	a = m.M
	g = Fn52155(m, d, y, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = g
	A = 0
	if g != 0 {
		goto f
	}
	B = A
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = B
	if g == 0 {
		c = A
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1752, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	D = Fn9478(m, C)
	a = m.M
	h = Fn52155(m, d, C, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+96)) = h
	E = 0
	if h != 0 {
		goto h
	}
	F = E
i:
	*I(p.Add(a, v(u(b))+100)) = F
	if h == 0 {
		c = E
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	H = Fn9478(m, G)
	a = m.M
	k = Fn52155(m, d, G, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+88)) = k
	K = 0
	if k != 0 {
		goto j
	}
	L = K
k:
	*I(p.Add(a, v(u(b))+92)) = L
	if k == 0 {
		c = K
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1088, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	l = Fn52155(m, d, an, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+76)) = l
	P = 0
	if l != 0 {
		goto l
	}
	Q = P
m:
	*I(p.Add(a, v(u(b))+80)) = Q
	if l == 0 {
		c = P
		goto b
	}
	R = *I(p.Add(a, v(u(e))+328))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*J(p.Add(a, v(u(b))+56)) = aB
	ap = Fn28326(m, l0, l2, b+64, b+56)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = 0
		goto b
	}
	S = *I(p.Add(a, v(u(e))+1084))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 276, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 280, 4)))
	n = Fn52155(m, d, ar, T)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+48)) = n
	U = 0
	if n != 0 {
		goto n
	}
	V = U
o:
	*I(p.Add(a, v(u(b))+52)) = V
	if n == 0 {
		c = U
		goto b
	}
	W = *I(p.Add(a, v(u(e))+1084))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 284, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 288, 4)))
	o = Fn52155(m, d, at, X)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = o
	q = 0
	if o != 0 {
		goto p
	}
	Y = q
q:
	*I(p.Add(a, v(u(b))+44)) = Y
	if o == 0 {
		c = q
		goto b
	}
	Z = Fn9898(m, 696, d, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if Z == 0 {
		c = q
		goto b
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	aC = *J(p.Add(a, v(u(l0))+1432))
	aa = *I(p.Add(a, v(u(e))+1084))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1276, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1280, 4)))
	ab = *I(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, v(u(b))+24)) = f
	*J(p.Add(a, v(u(b))+8)) = f
	ay = Fn28328(m, Z, b+76, d, ab+196, ab+204, b+48, b+40, aC, b+64, b+56, b+104, b+96, b+88, ax, aw, 0, b+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = ay
b:
	m.G0 = b + 112
	return c
a:
	return 0
d:
	w = t
	goto e
f:
	B = z
	goto g
h:
	F = D
	goto i
j:
	L = H
	goto k
l:
	Q = O
	goto m
n:
	V = T
	goto o
p:
	Y = X
	goto q
}
func Fn30089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, b, ai, aj, o, N, ak, al, O, am, P, an, ao, U, Q, ap i
	var n, aq, H, I, ar, as, at, au, c, av, V, W, aw, X, Y, q d
	var K, Z, aa, ab, ac, ax, e, ay, f, ad, ae, R, h, g, L, r d
	var az, s, t, aA, w, x, aB, S, y, aC, k, z, aD, A, C, aE d
	var E, F, aF, G, T, l, af, ag d
	ah = m.G0
	b = ah - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 117, 1))))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	aj = m.G0
	o = aj - 16
	m.G0 = o
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(N) {
		if u(N) < 2146435072 {
			ak = Fn11984(m, n, o)
			a = m.M
			H = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			I = *D(p.Add(a, u(o)))
			switch ak & 3 {
			default:
				ar = Fn11985(m, I, H, 1)
				a = m.M
				c = ar
			case 1:
				as = Fn11982(m, I, H)
				a = m.M
				c = as
			case 2:
				at = Fn11985(m, I, H, 1)
				a = m.M
				c = base.F64_neg(at)
			case 3:
				au = Fn11982(m, I, H)
				a = m.M
				c = base.F64_neg(au)
			}
		} else {
			c = base.F64_sub(n, n)
		}
	} else {
		if u(N) < 1045430272 {
			c = n
		} else {
			aq = Fn11985(m, n, d(0), 0)
			a = m.M
			c = aq
		}
	}
	m.G0 = o + 16
	if ai != 1 {
		al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 117, 1))))
		if al != 1 {
			q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
			K = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 120, 8)))
			Z = base.F64_add(base.F64_mul(q, q), base.F64_mul(K, K))
			aa = base.F64_mul(base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, c))), base.F64_mul(base.F64_add(q, q), K))
			*D(p.Add(a, v(u(b))+16)) = base.F64_sqrt(base.F64_add(Z, aa))
			*D(p.Add(a, v(u(b))+8)) = base.F64_sqrt(base.F64_sub(Z, aa))
			ab = base.F64_mul(K, base.F64_mul(c, q))
			ac = d(0)
			O = 16
			am = m.G0
			P = am - O
			m.G0 = P
			an = Fn29441(m, b+O, b+24, P+15)
			a = m.M
			m.G0 = P + O
			if an != 0 {
				e = ac
			} else {
				ax = *D(p.Add(a, v(u(b))+16))
				e = base.F64_div(ab, ax)
			}
			ao = m.G0
			U = 16
			Q = ao - U
			m.G0 = Q
			ap = Fn29441(m, b+8, b+24, Q+15)
			a = m.M
			m.G0 = Q + U
			if ap != 0 {
				f = ac
			} else {
				ay = *D(p.Add(a, v(u(b))+8))
				f = base.F64_div(ab, ay)
			}
			ad = base.F64_abs(f)
			ae = base.F64_abs(e)
			if base.F64_lt(ae, ad) != 0 {
				R = ad
			} else {
				R = ae
			}
			*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_neg(R)
			*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = R
			h = base.F64_neg(f)
			g = base.F64_neg(e)
			L = *D(p.Add(a, u(l4)))
			r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			if base.F64_lt(L, r) == 0 {
				k = r
			} else {
				if base.F64_gt(e, L) == 0 {
					s = L
					t = r
				} else {
					if base.F64_lt(e, r) == 0 {
						s = L
						t = r
					} else {
						*D(p.Add(a, u(l4))) = e
						az = *D(p.Add(a, u(l0)))
						s = e
						t = az
					}
				}
				if base.F64_lt(f, t) == 0 {
					w = s
					x = t
				} else {
					if base.F64_gt(f, s) == 0 {
						w = s
						x = t
					} else {
						*D(p.Add(a, u(l4))) = f
						aA = *D(p.Add(a, u(l0)))
						w = f
						x = aA
					}
				}
				if base.F64_gt(x, g) == 0 {
					S = w
					y = x
				} else {
					if base.F64_lt(w, g) == 0 {
						S = w
						y = x
					} else {
						*D(p.Add(a, u(l4))) = g
						aB = *D(p.Add(a, u(l0)))
						S = g
						y = aB
					}
				}
				if base.F64_gt(y, h) == 0 {
					k = y
				} else {
					if base.F64_lt(S, h) == 0 {
						k = y
					} else {
						*D(p.Add(a, u(l4))) = h
						aC = *D(p.Add(a, u(l0)))
						k = aC
					}
				}
			}
			z = *D(p.Add(a, u(l5)))
			if base.F64_gt(z, k) == 0 {
				l = z
			} else {
				if base.F64_gt(e, k) == 0 {
					A = z
					C = k
				} else {
					if base.F64_lt(e, z) == 0 {
						A = z
						C = k
					} else {
						*D(p.Add(a, u(l5))) = e
						aD = *D(p.Add(a, u(l0)))
						A = e
						C = aD
					}
				}
				if base.F64_gt(f, C) == 0 {
					E = A
					F = C
				} else {
					if base.F64_lt(f, A) == 0 {
						E = A
						F = C
					} else {
						*D(p.Add(a, u(l5))) = f
						aE = *D(p.Add(a, u(l0)))
						E = f
						F = aE
					}
				}
				if base.F64_lt(F, g) == 0 {
					G = E
					T = F
				} else {
					if base.F64_gt(E, g) == 0 {
						G = E
						T = F
					} else {
						*D(p.Add(a, u(l5))) = g
						aF = *D(p.Add(a, u(l0)))
						G = g
						T = aF
					}
				}
				if base.F64_lt(T, h) == 0 {
					l = G
				} else {
					if base.F64_gt(G, h) == 0 {
						l = G
					} else {
						*D(p.Add(a, u(l5))) = h
						l = h
					}
				}
			}
		} else {
			aw = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
			X = base.F64_mul(aw, base.F64_neg(c))
			*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = X
			Y = base.F64_neg(X)
			*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = Y
			l = Y
		}
	} else {
		av = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 120, 8)))
		V = base.F64_mul(c, av)
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = V
		W = base.F64_neg(V)
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = W
		l = W
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ag = *D(p.Add(a, u(l4)))
	if base.F64_lt(base.F64_abs(base.F64_sub(af, l)), base.F64_abs(base.F64_sub(af, ag))) == 0 {
	} else {
		*D(p.Add(a, u(l5))) = ag
		*D(p.Add(a, u(l4))) = l
	}
	m.G0 = b + 32
	return
}
func Fn30247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aG, e, g, o, aH, G, H, K, L, N, x, O, P, Q, aI, aJ i
	var aK, h, k, R, aL, aM, aN, S, aO, aP, aQ, c, aR, aS, aT, aU i
	var aV, aW, aX, s, T, aY, aZ, a0, y, U, a1, a2, a3, f, l, V i
	var a4, n, W, X, a5, a6, a7, a8, a9, ba, Y, Z, aa, ab, ac, t i
	var bb, ad, ae, af, ag, q, bc, ah, ai, aj, z, bd, ak, al, A, am i
	var an, ao, be, ap, bf, bg, bh, C, bi, bj, bk, aq, ar, E, F, bl i
	var bm, bn, bo, as, at, r, bp, au, av, w, bq, aw, ax, ay, az i
	var br, bs, aA, bt, bu, bv, bw, bx, by, bz, bA, bB j
	var bC, bD, aB, bE, bF, aC, bG, bH, aD, bI, bJ, aE, aF, bK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aR, aS, aT, a4, a5, a6, a7, a8, a9, ba, bb, bc, bi
	_, _, _, _ = bj, bk, bp, bq
	aG = m.G0
	e = aG - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = bs
	g = l2 + 56
	o = 0
j:
	if o == 8 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch aH + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if o != 0 {
		goto n
	}
	N = 40
o:
	x = l3 + N
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bz
	O = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = bA
	P = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = bB
b:
	g = g + 56
	o = o + 4
	goto j
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aK = Fn30271(m, l5)
	a = m.M
	h = Fn30039(m, l5, aI, aJ, aK)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	R = 0
	if k != 0 {
		goto q
	}
	aL = Fn30268(m, l0, R)
	a = m.M
	aM = Fn30268(m, l0, 1)
	a = m.M
	aN = Fn30268(m, l1, R)
	a = m.M
q:
	S = *I(p.Add(a, v(u(l5))+16))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn30270(m, l5)
	a = m.M
	c = Fn30039(m, l5, aO, aP, aQ)
	a = m.M
	if c != 0 {
		goto r
	}
	aR = Fn30268(m, l0, 0)
	a = m.M
	aS = Fn30268(m, l0, 1)
	a = m.M
	aT = Fn30268(m, l1, 2)
	a = m.M
r:
	if k*c == -1 {
		goto s
	}
	aU = *I(p.Add(a, v(u(l5))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	aW = Fn30270(m, l5)
	a = m.M
	aX = Fn30271(m, l5)
	a = m.M
	s = Fn30039(m, l5, aV, aW, aX)
	a = m.M
	T = *I(p.Add(a, v(u(l5))+16))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	a0 = Fn30271(m, l5)
	a = m.M
	y = Fn30039(m, l5, aY, aZ, a0)
	a = m.M
	U = *I(p.Add(a, v(u(l5))+20))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a3 = Fn30270(m, l5)
	a = m.M
	f = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if y == k {
		goto c
	}
	if y == c {
		goto c
	}
	if c|k != 0 {
		goto d
	}
	if y == -1 {
		goto d
	}
c:
	if c|h != 0 {
		goto e
	}
	switch s + 1 {
	case 0:
		V = l1
		goto f
	default:
	case 2:
		goto t
	}
e:
	if base.B2i32(s != 0)|l != 0 {
		goto u
	}
	n = 2
	W = Fn30268(m, l0, n)
	a = m.M
	bC = *D(p.Add(a, u(l2)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aB = base.F64_sub(bC, bD)
	bE = *D(p.Add(a, v(u(l2))+8))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	aC = base.F64_sub(bE, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8))) = base.F64_add(base.F64_mul(aB, aB), base.F64_mul(aC, aC))
	X = Fn30268(m, l1, n)
	a = m.M
	bG = *D(p.Add(a, u(l2)))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aD = base.F64_sub(bG, bH)
	bI = *D(p.Add(a, v(u(l2))+8))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	aE = base.F64_sub(bI, bJ)
	aF = base.F64_add(base.F64_mul(aD, aD), base.F64_mul(aE, aE))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = aF
	bK = *D(p.Add(a, v(u(l2))+80))
	if base.F64_lt(bK, aF) == 0 {
		goto v
	}
	a5 = Fn30268(m, l1, 1)
	a = m.M
	a6 = Fn30268(m, l1, n)
	a = m.M
	a7 = Fn30268(m, l0, n)
	a = m.M
w:
	Y = 4
	*I(p.Add(a, v(u(l2))+88)) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
k:
	m.G0 = e + 32
	goto p
l:
	K = 8
	ay = 16
	L = e + ay
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+K)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 8))) = bw
	bx = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = bx
	by = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = by
	goto b
m:
	G = 8
	az = 16
	H = e + az
	aA = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aA
	Fn29578(m, e+G)
	a = m.M
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+az)), 0, 8))) = bt
	bu = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bv
	goto b
n:
	N = 64
	goto o
a:
	return
s:
	ap = *I(p.Add(a, v(u(l5))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	bh = Fn30271(m, l5)
	a = m.M
	C = Fn30039(m, l5, bf, bg, bh)
	a = m.M
	if C != 0 {
		goto x
	}
	bi = Fn30268(m, l0, 0)
	a = m.M
	bj = Fn30268(m, l0, 1)
	a = m.M
	bk = Fn30268(m, l0, 2)
	a = m.M
x:
	if C != k {
		goto g
	}
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	aq = 1
	if c == aq {
		goto z
	}
	ar = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = ar
	return
d:
	ak = 1
	if f == ak {
		goto B
	}
	al = ak
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = al
	A = 1
	if c == A {
		goto D
	}
	am = 2
E:
	if k == 1 {
		goto F
	}
	an = am
G:
	if l != 0 {
		goto H
	}
	ao = an
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = ao
	if l != 0 {
		goto a
	}
	be = 1
	*B(p.Add(a, v(u(l2))+20)) = b(be)
	return
f:
	a4 = Fn30263(m, V)
	a = m.M
	goto e
t:
	V = l0
	goto f
u:
	if h != 0 {
		goto J
	}
	Z = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Z
	aa = 1
	if f == aa {
		goto K
	}
	ab = aa
L:
	if l != 0 {
		goto M
	}
	ac = ab
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = ac
	return
v:
	a8 = Fn30268(m, l0, 1)
	a = m.M
	a9 = Fn30268(m, l0, n)
	a = m.M
	ba = Fn30268(m, l1, n)
	a = m.M
	goto w
J:
	if h != s {
		goto h
	}
	if f*h == -1 {
		goto h
	}
	t = 1
	bb = base.B2i32(f == t)
	if f == t {
		goto O
	}
	ad = 2
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ad
	if f == t {
		goto Q
	}
	ae = 1
R:
	if l != 0 {
		goto S
	}
	af = ae
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = af
	return
K:
	ab = 2
	goto L
M:
	ac = Z
	goto N
h:
	ag = 0 - f
	if s != ag {
		goto U
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	bc = base.B2i32(f == q)
	if f == q {
		goto V
	}
	ah = 2
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = ah
	if f == q {
		goto X
	}
	ai = 1
Y:
	*I(p.Add(a, v(u(l2))+32)) = ai
	return
O:
	ad = t
	goto P
Q:
	ae = 2
	goto R
S:
	af = 3
	goto T
U:
	if h != ag {
		goto a
	}
	aj = 1
	if f == aj {
		goto Z
	}
	z = aj
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = z
	*I(p.Add(a, v(u(l2))+32)) = z
	if l == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l2))+88)) = 3
	return
V:
	ah = q
	goto W
X:
	ai = 2
	goto Y
Z:
	z = 2
	goto aa
ab:
	bd = 1
	*B(p.Add(a, v(u(l2))+20)) = b(bd)
	return
B:
	al = 2
	goto C
D:
	am = A
	goto E
F:
	an = A
	goto G
H:
	ao = 3
	goto I
g:
	if C != c {
		goto i
	}
	bl = *I(p.Add(a, v(u(l5))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	bn = Fn30270(m, l5)
	a = m.M
	bo = Fn30271(m, l5)
	a = m.M
	as = Fn30039(m, l5, bm, bn, bo)
	a = m.M
	if as != 0 {
		goto ac
	}
	at = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = at
	*I(p.Add(a, v(u(l2))+32)) = at
	return
y:
	if h != c {
		goto g
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(E)
	if c == E {
		goto ad
	}
	F = 2
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = F
	*I(p.Add(a, v(u(l2))+32)) = F
	return
z:
	ar = aq
	goto A
ad:
	F = E
	goto ae
i:
	w = 1
	bq = base.B2i32(c == w)
	if c == w {
		goto af
	}
	aw = 2
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aw
	if c == w {
		goto ah
	}
	ax = 1
ai:
	*I(p.Add(a, v(u(l2))+32)) = ax
	goto a
ac:
	if as != c {
		goto i
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	bp = base.B2i32(c == r)
	if c == r {
		goto aj
	}
	au = r
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = au
	if c == r {
		goto al
	}
	av = 2
am:
	*I(p.Add(a, v(u(l2))+32)) = av
	return
aj:
	au = 2
	goto ak
al:
	av = 1
	goto am
af:
	aw = w
	goto ag
ah:
	ax = 2
	goto ai
}
func Fn31538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, c, q, aq, e, ar, r, as, at, w, au, av, x, aw, ax, P i
	var ay, az, Q, aA, aB, aC, aD, aE, aF, aG, aH, D, aI, aJ, R, aK i
	var f, S, T, U, V, W, X, Y, aL, Z, aa, ab, b, E, d, F i
	var G, H, K, L, aM, s, aN, aO, y, aP, aQ, z, aR, aS, ac, aT i
	var aU, ad, aV, aW, aX, aY, aZ, a0, a1, a2, N, a3, a4, ae, a5, g i
	var af, A, o, ag, ah, ai, h, k, a6, t, a7, a8, B, a9, ba, C i
	var bb, bc, aj, bd, be, ak, bf, bg, bh, bi, bj, bk, bl, bm, O, bn i
	var bo, al, bp, l, am, an, ao, bq, n i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC j
	_, _ = aL, bq
	ap = m.G0
	c = ap - 112
	m.G0 = c
	q = 1
	aq = base.I32_div_s(l1-l0, i(80))
	switch aq {
	case 0, 1:
		n = q
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	Y = l0 + 160
	aL = Fn31530(m, l0, l0+80, Y, l2)
	a = m.M
	Z = c + 32
	aa = c + 16
	ab = 0
	E = l0 + 240
	F = Y
	H = ab
	L = ab
	b = E
	d = F
	G = H
	K = L
m:
	if b == l1 {
		n = 1
		goto a
	}
	aM = m.G0
	s = aM - 16
	m.G0 = s
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = Fn29558(m, aN, aO, b)
	a = m.M
	aP = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, v(u(l2))+4))
	z = Fn29558(m, aP, aQ, d)
	a = m.M
	if y|z != 0 {
		goto n
	}
	aR = *I(p.Add(a, u(l2)))
	aS = *I(p.Add(a, v(u(l2))+4))
	ac = Fn29555(m, aR, aS, b)
	a = m.M
	aT = *I(p.Add(a, u(l2)))
	aU = *I(p.Add(a, v(u(l2))+4))
	ad = Fn29555(m, aT, aU, d)
	a = m.M
	if ac == ad {
		goto o
	}
	g = base.B2i32(ac < ad)
b:
	m.G0 = s + 16
	if g == 0 {
		an = K
		goto e
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = bx
	af = c + 24
	by = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = by
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841320
	base.MemoryCopy(m, Z, b+24, i(52))
	A = G
p:
	o = l0 + A
	ag = o + 176
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+256)), 0, 8))) = bz
	ah = o + 168
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+248)), 0, 8))) = bA
	ai = o + 184
	base.MemoryCopy(m, o+264, ai, i(52))
	if A == -160 {
		goto q
	}
	h = c + 8
	k = o + 80
	a6 = m.G0
	t = a6 - 16
	m.G0 = t
	a7 = *I(p.Add(a, u(l2)))
	a8 = *I(p.Add(a, v(u(l2))+4))
	B = Fn29558(m, a7, a8, h)
	a = m.M
	a9 = *I(p.Add(a, u(l2)))
	ba = *I(p.Add(a, v(u(l2))+4))
	C = Fn29558(m, a9, ba, k)
	a = m.M
	if B|C != 0 {
		goto r
	}
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, v(u(l2))+4))
	aj = Fn29555(m, bb, bc, h)
	a = m.M
	bd = *I(p.Add(a, u(l2)))
	be = *I(p.Add(a, v(u(l2))+4))
	ak = Fn29555(m, bd, be, k)
	a = m.M
	if aj == ak {
		goto s
	}
	l = base.B2i32(aj < ak)
c:
	m.G0 = t + 16
	if l != 0 {
		A = A + -80
		goto p
	}
q:
	bB = *J(p.Add(a, u(af)))
	*J(p.Add(a, u(ag))) = bB
	bC = *J(p.Add(a, u(aa)))
	*J(p.Add(a, u(ah))) = bC
	base.MemoryCopy(m, ai, Z, i(52))
	am = K + 1
	if am != 8 {
		an = am
		goto e
	}
	n = base.B2i32(b+80 == l1)
a:
	m.G0 = c + 112
	return n
j:
	bq = Fn31530(m, l0, l0+80, l1+-80, l2)
	a = m.M
	n = q
	goto a
l:
	Fn31532(m, l0, l0+80, l0+160, l0+240, l1+-80, l2)
	a = m.M
	n = q
	goto a
k:
	Fn31531(m, l0, l0+80, l0+160, l1+-80, l2)
	a = m.M
	n = q
	goto a
i:
	e = l1 + -80
	ar = m.G0
	r = ar - 16
	m.G0 = r
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	w = Fn29558(m, as, at, e)
	a = m.M
	au = *I(p.Add(a, u(l2)))
	av = *I(p.Add(a, v(u(l2))+4))
	x = Fn29558(m, au, av, l0)
	a = m.M
	if w|x != 0 {
		goto t
	}
	aw = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, v(u(l2))+4))
	P = Fn29555(m, aw, ax, e)
	a = m.M
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, v(u(l2))+4))
	Q = Fn29555(m, ay, az, l0)
	a = m.M
	if P == Q {
		goto u
	}
	f = base.B2i32(P < Q)
d:
	m.G0 = r + 16
	if f == 0 {
		n = q
		goto a
	}
	S = c + 104
	T = l0 + 16
	br = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bs
	U = l0 + 24
	base.MemoryCopy(m, c+8, U, i(52))
	V = l1 + -72
	W = l1 + -64
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(T))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bu
	X = l1 + -56
	base.MemoryCopy(m, U, X, i(52))
	bv = *J(p.Add(a, u(S)))
	*J(p.Add(a, u(W))) = bv
	bw = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, u(V))) = bw
	base.MemoryCopy(m, X, c+8, i(52))
	n = q
	goto a
t:
	if w != 0 {
		goto f
	}
	aB = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, v(u(l2))+4))
	aD = Fn29555(m, aB, aC, e)
	a = m.M
	if aD != -1 {
		goto f
	}
	f = 1
	goto d
u:
	aA = Fn31539(m, r+15, e, l0)
	a = m.M
	f = aA
	goto d
f:
	if x != 0 {
		goto v
	}
	aE = *I(p.Add(a, u(l2)))
	aF = *I(p.Add(a, v(u(l2))+4))
	aG = Fn29555(m, aE, aF, l0)
	a = m.M
	if aG == -1 {
		f = 0
		goto d
	}
v:
	if w != x {
		f = base.B2i32(w < x)
		goto d
	}
	aH = *I(p.Add(a, v(u(l2))+4))
	D = Fn29558(m, aH, e, l0)
	a = m.M
	if D == 0 {
		aI = Fn31539(m, r+15, e, l0)
		a = m.M
		f = aI
		goto d
	}
	aJ = *I(p.Add(a, v(u(l2))+4))
	R = Fn29558(m, aJ, l0, e)
	a = m.M
	if D != 0-R {
		aK = Fn31539(m, r+15, e, l0)
		a = m.M
		f = aK
		goto d
	}
	f = base.B2i32(R < D)
	goto d
e:
	ao = 80
	E = b + ao
	F = b
	H = G + ao
	L = an
	b = E
	d = F
	G = H
	K = L
	goto m
n:
	if y != 0 {
		goto g
	}
	aW = *I(p.Add(a, u(l2)))
	aX = *I(p.Add(a, v(u(l2))+4))
	aY = Fn29555(m, aW, aX, b)
	a = m.M
	if aY != -1 {
		goto g
	}
	g = 1
	goto b
o:
	aV = Fn31539(m, s+15, b, d)
	a = m.M
	g = aV
	goto b
g:
	if z != 0 {
		goto w
	}
	aZ = *I(p.Add(a, u(l2)))
	a0 = *I(p.Add(a, v(u(l2))+4))
	a1 = Fn29555(m, aZ, a0, d)
	a = m.M
	if a1 == -1 {
		g = 0
		goto b
	}
w:
	if y != z {
		g = base.B2i32(y < z)
		goto b
	}
	a2 = *I(p.Add(a, v(u(l2))+4))
	N = Fn29558(m, a2, b, d)
	a = m.M
	if N == 0 {
		a3 = Fn31539(m, s+15, b, d)
		a = m.M
		g = a3
		goto b
	}
	a4 = *I(p.Add(a, v(u(l2))+4))
	ae = Fn29558(m, a4, d, b)
	a = m.M
	if N != 0-ae {
		a5 = Fn31539(m, s+15, b, d)
		a = m.M
		g = a5
		goto b
	}
	g = base.B2i32(ae < N)
	goto b
r:
	if B != 0 {
		goto h
	}
	bg = *I(p.Add(a, u(l2)))
	bh = *I(p.Add(a, v(u(l2))+4))
	bi = Fn29555(m, bg, bh, h)
	a = m.M
	if bi != -1 {
		goto h
	}
	l = 1
	goto c
s:
	bf = Fn31539(m, t+15, h, k)
	a = m.M
	l = bf
	goto c
h:
	if C != 0 {
		goto x
	}
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, v(u(l2))+4))
	bl = Fn29555(m, bj, bk, k)
	a = m.M
	if bl == -1 {
		l = 0
		goto c
	}
x:
	if B != C {
		l = base.B2i32(B < C)
		goto c
	}
	bm = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, bm, h, k)
	a = m.M
	if O == 0 {
		bn = Fn31539(m, t+15, h, k)
		a = m.M
		l = bn
		goto c
	}
	bo = *I(p.Add(a, v(u(l2))+4))
	al = Fn29558(m, bo, k, h)
	a = m.M
	if O != 0-al {
		bp = Fn31539(m, t+15, h, k)
		a = m.M
		l = bp
		goto c
	}
	l = base.B2i32(al < O)
	goto c
}
func Fn31741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, e, g, o, bd, N, O, P, Q, R, z, S, T, U, be, bf i
	var bg, h, V, W, X, bh, bi, bj, Y, Z, k, aa, bk, bl, bm, ab i
	var ac, bn, bo, bp, ad, ae, c, bq, br, bs, bt, t, af, bu, bv, bw i
	var A, ag, bx, by, bz, f, l, C, bA, q, ah, bB, bC, ai, aj, ak i
	var w, n, al, am, an, bD, bE, bF, ao, ap, bG, bH, bI, aq, ar, E i
	var as, at, au, av, aw, ax, x, bJ, ay, az, aA, aB, r, bK, aC, aD i
	var aE, F, bL, aF, aG, G, aH, aI, aJ, bM, aK, bN, bO, bP, aL, aM i
	var bQ, bR, bS, aN, aO, H, aP, aQ, K, L, bT, bU, bV, bW, aR, aS i
	var s, bX, aT, aU, y, bY, aV, aW, aX, aY i
	var bZ, b0, aZ, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var a0, a1, ca, cb, a2, cc, cd, a3, ce, cf, a4, cg, ch, a5, a6, ci d
	var a7, a8, a9, ba, bb d
	_, _, _, _ = bJ, bK, bX, bY
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = b0
	g = l2 + 64
	o = 0
k:
	if o == 8 {
		goto l
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch bd + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if o != 0 {
		goto o
	}
	R = 56
p:
	z = l3 + R
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b7
	S = 16
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+S)), 0, 8))) = b8
	T = 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 8))) = b9
c:
	g = g + 56
	o = o + 4
	goto k
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	bg = Fn31294(m, l5)
	a = m.M
	h = Fn29558(m, be, bf, bg)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	W = 0
	if V != 0 {
		k = V
		goto r
	}
	X = 1
	bh = Fn31170(m, l0, W)
	a = m.M
	bi = Fn31170(m, l0, X)
	a = m.M
	bj = Fn31170(m, l1, W)
	a = m.M
	a0 = Fn30739(m, bh, bi, bj, l6)
	a = m.M
	if base.F64_gt(a0, d(0)) != 0 {
		goto s
	}
	Y = -1
t:
	if base.F64_eq(a0, d(0)) != 0 {
		goto u
	}
	Z = Y
v:
	k = Z
r:
	aa = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	bm = Fn31293(m, l5)
	a = m.M
	ab = Fn29558(m, bk, bl, bm)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	ac = 1
	bn = Fn31170(m, l0, 0)
	a = m.M
	bo = Fn31170(m, l0, ac)
	a = m.M
	bp = Fn31170(m, l1, 2)
	a = m.M
	a1 = Fn30739(m, bn, bo, bp, l6)
	a = m.M
	if base.F64_gt(a1, d(0)) != 0 {
		goto x
	}
	ad = -1
y:
	if base.F64_eq(a1, d(0)) != 0 {
		goto z
	}
	ae = ad
A:
	c = ae
w:
	if k*c == -1 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l5))+8))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = Fn31293(m, l5)
	a = m.M
	bt = Fn31294(m, l5)
	a = m.M
	t = Fn29558(m, br, bs, bt)
	a = m.M
	af = *I(p.Add(a, v(u(l5))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	bw = Fn31294(m, l5)
	a = m.M
	A = Fn29558(m, bu, bv, bw)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bz = Fn31293(m, l5)
	a = m.M
	f = Fn29558(m, bx, by, bz)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if A == k {
		goto d
	}
	if A == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if A == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto C
	}
	C = 0
	bA = m.G0
	q = bA - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = l6
	ah = 1
	switch t + ah {
	case 0:
		goto D
	default:
		w = C
	case 2:
		goto E
	}
b:
	m.G0 = q + 16
	if w != 0 {
		goto a
	}
C:
	if base.B2i32(t != 0)|l != 0 {
		goto F
	}
	n = 2
	al = Fn31170(m, l0, n)
	a = m.M
	ca = *D(p.Add(a, v(u(l2))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	a2 = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, v(u(l2))+16))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	a3 = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(a2, a2), base.F64_mul(a3, a3))
	am = Fn31170(m, l1, n)
	a = m.M
	ce = *D(p.Add(a, v(u(l2))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a4 = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, v(u(l2))+16))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	a5 = base.F64_sub(cg, ch)
	a6 = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = a6
	ci = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(ci, a6) == 0 {
		goto G
	}
	an = 1
	bD = Fn31170(m, l1, an)
	a = m.M
	bE = Fn31170(m, l1, n)
	a = m.M
	bF = Fn31170(m, l0, n)
	a = m.M
	a7 = Fn30739(m, bD, bE, bF, l6)
	a = m.M
	a8 = d(0)
	ao = base.F64_gt(a7, a8)
	if ao|base.F64_lt(a7, a8) != an {
		goto f
	}
	E = ao
H:
	if E != 0 {
		goto I
	}
	as = 1
J:
	*I(p.Add(a, v(u(l2))+96)) = as
	if E != 0 {
		goto K
	}
	at = 2
L:
	*I(p.Add(a, v(u(l2))+40)) = at
M:
	return
l:
	m.G0 = e + 32
	goto q
m:
	P = 8
	aX = 16
	Q = e + aX
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+P)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aX)), 0, 8))) = b4
	b5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = b5
	b6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b6
	goto c
n:
	N = 8
	aY = 16
	O = e + aY
	aZ = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
	Fn29578(m, e+N)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aY)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8))) = b2
	b3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b3
	goto c
o:
	R = 80
	goto p
a:
	return
B:
	aK = *I(p.Add(a, v(u(l5))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	bP = Fn31294(m, l5)
	a = m.M
	aL = Fn29558(m, bN, bO, bP)
	a = m.M
	if aL != 0 {
		H = aL
		goto N
	}
	aM = 1
	bQ = Fn31170(m, l0, 0)
	a = m.M
	bR = Fn31170(m, l0, aM)
	a = m.M
	bS = Fn31170(m, l0, 2)
	a = m.M
	bb = Fn30739(m, bQ, bR, bS, l6)
	a = m.M
	if base.F64_gt(bb, d(0)) != 0 {
		goto O
	}
	aN = -1
P:
	if base.F64_eq(bb, d(0)) != 0 {
		goto Q
	}
	aO = aN
R:
	H = aO
N:
	if H != k {
		goto g
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aP = 1
	if c == aP {
		goto T
	}
	aQ = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aQ
	return
s:
	Y = X
	goto t
u:
	Z = 0
	goto v
x:
	ad = ac
	goto y
z:
	ae = 0
	goto A
e:
	aF = 1
	if f == aF {
		goto V
	}
	aG = aF
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = aG
	G = 1
	if c == G {
		goto X
	}
	aH = 2
Y:
	if k == 1 {
		goto Z
	}
	aI = aH
aa:
	if l != 0 {
		goto ab
	}
	aJ = aI
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aJ
	if l != 0 {
		goto a
	}
	bM = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bM)
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ai
	*I(p.Add(a, v(u(l2))+40)) = aj
	ak = 1
	*B(p.Add(a, v(u(l2))+28)) = b(ak)
	w = ak
	goto b
E:
	bC = Fn31769(m, q+12, l1, l0)
	a = m.M
	if bC == 0 {
		w = C
		goto b
	}
	ai = 3
	aj = ah
	goto h
D:
	bB = Fn31769(m, q+12, l0, l1)
	a = m.M
	if bB == 0 {
		w = C
		goto b
	}
	ai = 1
	aj = 3
	goto h
F:
	if h != 0 {
		goto ad
	}
	au = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = au
	av = 1
	if f == av {
		goto ae
	}
	aw = av
af:
	if l != 0 {
		goto ag
	}
	ax = aw
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ax
	return
f:
	ar = 4
	*I(p.Add(a, v(u(l2))+96)) = ar
	*I(p.Add(a, v(u(l2))+40)) = ar
	goto M
G:
	ap = 1
	bG = Fn31170(m, l0, ap)
	a = m.M
	bH = Fn31170(m, l0, n)
	a = m.M
	bI = Fn31170(m, l1, n)
	a = m.M
	a9 = Fn30739(m, bG, bH, bI, l6)
	a = m.M
	ba = d(0)
	aq = base.F64_lt(a9, ba)
	if base.F64_gt(a9, ba)|aq == ap {
		E = aq
		goto H
	}
	goto f
I:
	as = 2
	goto J
K:
	at = 1
	goto L
ad:
	if h != t {
		goto i
	}
	if f*h == -1 {
		goto i
	}
	x = 1
	bJ = base.B2i32(f == x)
	if f == x {
		goto ai
	}
	ay = 2
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ay
	if f == x {
		goto ak
	}
	az = 1
al:
	if l != 0 {
		goto am
	}
	aA = az
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aA
	return
ae:
	aw = 2
	goto af
ag:
	ax = au
	goto ah
i:
	aB = 0 - f
	if t != aB {
		goto ao
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bK = base.B2i32(f == r)
	if f == r {
		goto ap
	}
	aC = 2
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aC
	if f == r {
		goto ar
	}
	aD = 1
as:
	*I(p.Add(a, v(u(l2))+40)) = aD
	return
ai:
	ay = x
	goto aj
ak:
	az = 2
	goto al
am:
	aA = 3
	goto an
ao:
	if h != aB {
		goto a
	}
	aE = 1
	if f == aE {
		goto at
	}
	F = aE
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	if l == 0 {
		goto av
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
ap:
	aC = r
	goto aq
ar:
	aD = 2
	goto as
at:
	F = 2
	goto au
av:
	bL = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bL)
	return
V:
	aG = 2
	goto W
X:
	aH = G
	goto Y
Z:
	aI = G
	goto aa
ab:
	aJ = 3
	goto ac
g:
	if H != c {
		goto j
	}
	bT = *I(p.Add(a, v(u(l5))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = Fn31293(m, l5)
	a = m.M
	bW = Fn31294(m, l5)
	a = m.M
	aR = Fn29558(m, bU, bV, bW)
	a = m.M
	if aR != 0 {
		goto aw
	}
	aS = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aS
	*I(p.Add(a, v(u(l2))+40)) = aS
	return
O:
	aN = aM
	goto P
Q:
	aO = 0
	goto R
S:
	if h != c {
		goto g
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(K)
	if c == K {
		goto ax
	}
	L = 2
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = L
	*I(p.Add(a, v(u(l2))+40)) = L
	return
T:
	aQ = aP
	goto U
ax:
	L = K
	goto ay
j:
	y = 1
	bY = base.B2i32(c == y)
	if c == y {
		goto az
	}
	aV = 2
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aV
	if c == y {
		goto aB
	}
	aW = 1
aC:
	*I(p.Add(a, v(u(l2))+40)) = aW
	goto a
aw:
	if aR != c {
		goto j
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(s)
	bX = base.B2i32(c == s)
	if c == s {
		goto aD
	}
	aT = s
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aT
	if c == s {
		goto aF
	}
	aU = 2
aG:
	*I(p.Add(a, v(u(l2))+40)) = aU
	return
aD:
	aT = 2
	goto aE
aF:
	aU = 1
	goto aG
az:
	aV = y
	goto aA
aB:
	aW = 2
	goto aC
}
func Fn33478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, f, P, Q, R, r, s, t, w, x, y, S, T, z, U i
	var V, A, B, C, c, h, D, k, l, n, o, q, W, X, E, g i
	var e, F, G, H, Y, Z, K, L, N, aa, ab, d i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an j
	_, _ = U, aa
	O = m.G0
	b = O - 112
	m.G0 = b
	f = 1
	P = base.I32_div_s(l1-l0, i(80))
	switch P {
	case 0, 1:
		d = f
		goto a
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
	z = l0 + 160
	U = Fn33470(m, l0, l0+80, z, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	A = b + 32
	B = b + 16
	C = 0
	h = l0 + 240
	k = z
	n = C
	q = C
	c = h
	D = k
	l = n
	o = q
h:
	if c == l1 {
		d = 1
		goto a
	}
	W = Fn33469(m, l2, c, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		L = o
		goto c
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ai
	E = b + 24
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	base.MemoryCopy(m, A, c+24, i(52))
	g = l
i:
	e = l0 + g
	F = e + 176
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+256)), 0, 8))) = ak
	G = e + 168
	al = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+248)), 0, 8))) = al
	H = e + 184
	base.MemoryCopy(m, e+264, H, i(52))
	if g == -160 {
		goto j
	}
	Y = Fn33469(m, l2, b+8, e+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		g = g + -80
		goto i
	}
j:
	am = *J(p.Add(a, u(E)))
	*J(p.Add(a, u(F))) = am
	an = *J(p.Add(a, u(B)))
	*J(p.Add(a, u(G))) = an
	base.MemoryCopy(m, H, A, i(52))
	K = o + 1
	if K != 8 {
		L = K
		goto c
	}
	d = base.B2i32(c+80 == l1)
a:
	m.G0 = b + 112
	return d
e:
	aa = Fn33470(m, l0, l0+80, l1+-80, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	d = f
	goto a
g:
	Fn33472(m, l0, l0+80, l0+160, l0+240, l1+-80, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = f
	goto a
f:
	Fn33471(m, l0, l0+80, l0+160, l1+-80, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	d = f
	goto a
d:
	Q = Fn33469(m, l2, l1+-80, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		d = f
		goto a
	}
	r = b + 104
	s = l0 + 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = ad
	t = l0 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	w = l1 + -72
	x = l1 + -64
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(s))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = af
	y = l1 + -56
	base.MemoryCopy(m, t, y, i(52))
	ag = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(x))) = ag
	ah = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, u(w))) = ah
	base.MemoryCopy(m, y, b+8, i(52))
	d = f
	goto a
b:
	return 0
c:
	N = 80
	h = c + N
	k = c
	n = l + N
	q = L
	c = h
	D = k
	l = n
	o = q
	goto h
}
func Fn33668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aG, e, g, o, aH, G, H, K, L, N, x, O, P, Q, aI, aJ i
	var aK, h, k, R, aL, aM, aN, S, aO, aP, aQ, c, aR, aS, aT, aU i
	var aV, aW, aX, s, T, aY, aZ, a0, y, U, a1, a2, a3, f, l, V i
	var a4, n, W, X, a5, a6, a7, a8, a9, ba, Y, Z, aa, ab, ac, t i
	var bb, ad, ae, af, ag, q, bc, ah, ai, aj, z, bd, ak, al, A, am i
	var an, ao, be, ap, bf, bg, bh, C, bi, bj, bk, aq, ar, E, F, bl i
	var bm, bn, bo, as, at, r, bp, au, av, w, bq, aw, ax, ay, az i
	var br, bs, aA, bt, bu, bv, bw, bx, by, bz, bA, bB j
	var bC, bD, aB, bE, bF, aC, bG, bH, aD, bI, bJ, aE, aF, bK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aR, aS, aT, a4, a5, a6, a7, a8, a9, ba, bb, bc, bi
	_, _, _, _ = bj, bk, bp, bq
	aG = m.G0
	e = aG - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = bs
	g = l2 + 64
	o = 0
j:
	if o == 8 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch aH + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if o != 0 {
		goto n
	}
	N = 56
o:
	x = l3 + N
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bz
	O = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(x+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 8))) = bA
	P = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = bB
b:
	g = g + 56
	o = o + 4
	goto j
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aK = Fn33316(m, l5)
	a = m.M
	h = Fn30039(m, l5, aI, aJ, aK)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	R = 0
	if k != 0 {
		goto q
	}
	aL = Fn33199(m, l0, R)
	a = m.M
	aM = Fn33199(m, l0, 1)
	a = m.M
	aN = Fn33199(m, l1, R)
	a = m.M
q:
	S = *I(p.Add(a, v(u(l5))+16))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aQ = Fn33315(m, l5)
	a = m.M
	c = Fn30039(m, l5, aO, aP, aQ)
	a = m.M
	if c != 0 {
		goto r
	}
	aR = Fn33199(m, l0, 0)
	a = m.M
	aS = Fn33199(m, l0, 1)
	a = m.M
	aT = Fn33199(m, l1, 2)
	a = m.M
r:
	if k*c == -1 {
		goto s
	}
	aU = *I(p.Add(a, v(u(l5))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	aW = Fn33315(m, l5)
	a = m.M
	aX = Fn33316(m, l5)
	a = m.M
	s = Fn30039(m, l5, aV, aW, aX)
	a = m.M
	T = *I(p.Add(a, v(u(l5))+16))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	a0 = Fn33316(m, l5)
	a = m.M
	y = Fn30039(m, l5, aY, aZ, a0)
	a = m.M
	U = *I(p.Add(a, v(u(l5))+20))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a3 = Fn33315(m, l5)
	a = m.M
	f = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if y == k {
		goto c
	}
	if y == c {
		goto c
	}
	if c|k != 0 {
		goto d
	}
	if y == -1 {
		goto d
	}
c:
	if c|h != 0 {
		goto e
	}
	switch s + 1 {
	case 0:
		V = l1
		goto f
	default:
	case 2:
		goto t
	}
e:
	if base.B2i32(s != 0)|l != 0 {
		goto u
	}
	n = 2
	W = Fn33199(m, l0, n)
	a = m.M
	bC = *D(p.Add(a, v(u(l2))+8))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aB = base.F64_sub(bC, bD)
	bE = *D(p.Add(a, v(u(l2))+16))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	aC = base.F64_sub(bE, bF)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8))) = base.F64_add(base.F64_mul(aB, aB), base.F64_mul(aC, aC))
	X = Fn33199(m, l1, n)
	a = m.M
	bG = *D(p.Add(a, v(u(l2))+8))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aD = base.F64_sub(bG, bH)
	bI = *D(p.Add(a, v(u(l2))+16))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	aE = base.F64_sub(bI, bJ)
	aF = base.F64_add(base.F64_mul(aD, aD), base.F64_mul(aE, aE))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8))) = aF
	bK = *D(p.Add(a, v(u(l2))+88))
	if base.F64_lt(bK, aF) == 0 {
		goto v
	}
	a5 = Fn33199(m, l1, 1)
	a = m.M
	a6 = Fn33199(m, l1, n)
	a = m.M
	a7 = Fn33199(m, l0, n)
	a = m.M
w:
	Y = 4
	*I(p.Add(a, v(u(l2))+96)) = Y
	*I(p.Add(a, v(u(l2))+40)) = Y
	return
k:
	m.G0 = e + 32
	goto p
l:
	K = 8
	ay = 16
	L = e + ay
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+K)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 8))) = bw
	bx = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = bx
	by = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = by
	goto b
m:
	G = 8
	az = 16
	H = e + az
	aA = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aA
	Fn29578(m, e+G)
	a = m.M
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+az)), 0, 8))) = bt
	bu = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+G)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bv
	goto b
n:
	N = 80
	goto o
a:
	return
s:
	ap = *I(p.Add(a, v(u(l5))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	bh = Fn33316(m, l5)
	a = m.M
	C = Fn30039(m, l5, bf, bg, bh)
	a = m.M
	if C != 0 {
		goto x
	}
	bi = Fn33199(m, l0, 0)
	a = m.M
	bj = Fn33199(m, l0, 1)
	a = m.M
	bk = Fn33199(m, l0, 2)
	a = m.M
x:
	if C != k {
		goto g
	}
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	aq = 1
	if c == aq {
		goto z
	}
	ar = 2
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	return
d:
	ak = 1
	if f == ak {
		goto B
	}
	al = ak
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = al
	A = 1
	if c == A {
		goto D
	}
	am = 2
E:
	if k == 1 {
		goto F
	}
	an = am
G:
	if l != 0 {
		goto H
	}
	ao = an
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	if l != 0 {
		goto a
	}
	be = 1
	*B(p.Add(a, v(u(l2))+28)) = b(be)
	return
f:
	a4 = Fn33194(m, V)
	a = m.M
	goto e
t:
	V = l0
	goto f
u:
	if h != 0 {
		goto J
	}
	Z = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Z
	aa = 1
	if f == aa {
		goto K
	}
	ab = aa
L:
	if l != 0 {
		goto M
	}
	ac = ab
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	return
v:
	a8 = Fn33199(m, l0, 1)
	a = m.M
	a9 = Fn33199(m, l0, n)
	a = m.M
	ba = Fn33199(m, l1, n)
	a = m.M
	goto w
J:
	if h != s {
		goto h
	}
	if f*h == -1 {
		goto h
	}
	t = 1
	bb = base.B2i32(f == t)
	if f == t {
		goto O
	}
	ad = 2
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ad
	if f == t {
		goto Q
	}
	ae = 1
R:
	if l != 0 {
		goto S
	}
	af = ae
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = af
	return
K:
	ab = 2
	goto L
M:
	ac = Z
	goto N
h:
	ag = 0 - f
	if s != ag {
		goto U
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	bc = base.B2i32(f == q)
	if f == q {
		goto V
	}
	ah = 2
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ah
	if f == q {
		goto X
	}
	ai = 1
Y:
	*I(p.Add(a, v(u(l2))+40)) = ai
	return
O:
	ad = t
	goto P
Q:
	ae = 2
	goto R
S:
	af = 3
	goto T
U:
	if h != ag {
		goto a
	}
	aj = 1
	if f == aj {
		goto Z
	}
	z = aj
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = z
	*I(p.Add(a, v(u(l2))+40)) = z
	if l == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
V:
	ah = q
	goto W
X:
	ai = 2
	goto Y
Z:
	z = 2
	goto aa
ab:
	bd = 1
	*B(p.Add(a, v(u(l2))+28)) = b(bd)
	return
B:
	al = 2
	goto C
D:
	am = A
	goto E
F:
	an = A
	goto G
H:
	ao = 3
	goto I
g:
	if C != c {
		goto i
	}
	bl = *I(p.Add(a, v(u(l5))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	bn = Fn33315(m, l5)
	a = m.M
	bo = Fn33316(m, l5)
	a = m.M
	as = Fn30039(m, l5, bm, bn, bo)
	a = m.M
	if as != 0 {
		goto ac
	}
	at = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = at
	*I(p.Add(a, v(u(l2))+40)) = at
	return
y:
	if h != c {
		goto g
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(E)
	if c == E {
		goto ad
	}
	F = 2
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = F
	*I(p.Add(a, v(u(l2))+40)) = F
	return
z:
	ar = aq
	goto A
ad:
	F = E
	goto ae
i:
	w = 1
	bq = base.B2i32(c == w)
	if c == w {
		goto af
	}
	aw = 2
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aw
	if c == w {
		goto ah
	}
	ax = 1
ai:
	*I(p.Add(a, v(u(l2))+40)) = ax
	goto a
ac:
	if as != c {
		goto i
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(r)
	bp = base.B2i32(c == r)
	if c == r {
		goto aj
	}
	au = r
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = au
	if c == r {
		goto al
	}
	av = 2
am:
	*I(p.Add(a, v(u(l2))+40)) = av
	return
aj:
	au = 2
	goto ak
al:
	av = 1
	goto am
af:
	aw = w
	goto ag
ah:
	ax = 2
	goto ai
}
func Fn35553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, e, g, o, bd, N, O, P, Q, R, z, S, T, U, be, bf i
	var bg, h, V, W, X, bh, bi, bj, Y, Z, k, aa, bk, bl, bm, ab i
	var ac, bn, bo, bp, ad, ae, c, bq, br, bs, bt, t, af, bu, bv, bw i
	var A, ag, bx, by, bz, f, l, C, bA, q, ah, bB, bC, ai, aj, ak i
	var w, n, al, am, an, bD, bE, bF, ao, ap, bG, bH, bI, aq, ar, E i
	var as, at, au, av, aw, ax, x, bJ, ay, az, aA, aB, r, bK, aC, aD i
	var aE, F, bL, aF, aG, G, aH, aI, aJ, bM, aK, bN, bO, bP, aL, aM i
	var bQ, bR, bS, aN, aO, H, aP, aQ, K, L, bT, bU, bV, bW, aR, aS i
	var s, bX, aT, aU, y, bY, aV, aW, aX, aY i
	var bZ, b0, aZ, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var a0, a1, ca, cb, a2, cc, cd, a3, ce, cf, a4, cg, ch, a5, a6, ci d
	var a7, a8, a9, ba, bb d
	_, _, _, _ = bJ, bK, bX, bY
	bc = m.G0
	e = bc - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = b0
	g = l2 + 56
	o = 0
k:
	if o == 8 {
		goto l
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+o)), 0, 4)))
	switch bd + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if o != 0 {
		goto o
	}
	R = 40
p:
	z = l3 + R
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b7
	S = 16
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(z+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+S)), 0, 8))) = b8
	T = 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 8))) = b9
c:
	g = g + 56
	o = o + 4
	goto k
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	bg = Fn35580(m, l5)
	a = m.M
	h = Fn29558(m, be, bf, bg)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	W = 0
	if V != 0 {
		k = V
		goto r
	}
	X = 1
	bh = Fn35445(m, l0, W)
	a = m.M
	bi = Fn35445(m, l0, X)
	a = m.M
	bj = Fn35445(m, l1, W)
	a = m.M
	a0 = Fn30739(m, bh, bi, bj, l6)
	a = m.M
	if base.F64_gt(a0, d(0)) != 0 {
		goto s
	}
	Y = -1
t:
	if base.F64_eq(a0, d(0)) != 0 {
		goto u
	}
	Z = Y
v:
	k = Z
r:
	aa = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	bm = Fn35579(m, l5)
	a = m.M
	ab = Fn29558(m, bk, bl, bm)
	a = m.M
	if ab != 0 {
		c = ab
		goto w
	}
	ac = 1
	bn = Fn35445(m, l0, 0)
	a = m.M
	bo = Fn35445(m, l0, ac)
	a = m.M
	bp = Fn35445(m, l1, 2)
	a = m.M
	a1 = Fn30739(m, bn, bo, bp, l6)
	a = m.M
	if base.F64_gt(a1, d(0)) != 0 {
		goto x
	}
	ad = -1
y:
	if base.F64_eq(a1, d(0)) != 0 {
		goto z
	}
	ae = ad
A:
	c = ae
w:
	if k*c == -1 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l5))+8))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = Fn35579(m, l5)
	a = m.M
	bt = Fn35580(m, l5)
	a = m.M
	t = Fn29558(m, br, bs, bt)
	a = m.M
	af = *I(p.Add(a, v(u(l5))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	bw = Fn35580(m, l5)
	a = m.M
	A = Fn29558(m, bu, bv, bw)
	a = m.M
	ag = *I(p.Add(a, v(u(l5))+8))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bz = Fn35579(m, l5)
	a = m.M
	f = Fn29558(m, bx, by, bz)
	a = m.M
	l = base.B2i32(c == 0) & base.B2i32(f*k != 1)
	if A == k {
		goto d
	}
	if A == c {
		goto d
	}
	if c|k != 0 {
		goto e
	}
	if A == -1 {
		goto e
	}
d:
	if c|h != 0 {
		goto C
	}
	C = 0
	bA = m.G0
	q = bA - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = l6
	ah = 1
	switch t + ah {
	case 0:
		goto D
	default:
		w = C
	case 2:
		goto E
	}
b:
	m.G0 = q + 16
	if w != 0 {
		goto a
	}
C:
	if base.B2i32(t != 0)|l != 0 {
		goto F
	}
	n = 2
	al = Fn35445(m, l0, n)
	a = m.M
	ca = *D(p.Add(a, u(l2)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	a2 = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, v(u(l2))+8))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	a3 = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8))) = base.F64_add(base.F64_mul(a2, a2), base.F64_mul(a3, a3))
	am = Fn35445(m, l1, n)
	a = m.M
	ce = *D(p.Add(a, u(l2)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a4 = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, v(u(l2))+8))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	a5 = base.F64_sub(cg, ch)
	a6 = base.F64_add(base.F64_mul(a4, a4), base.F64_mul(a5, a5))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = a6
	ci = *D(p.Add(a, v(u(l2))+80))
	if base.F64_lt(ci, a6) == 0 {
		goto G
	}
	an = 1
	bD = Fn35445(m, l1, an)
	a = m.M
	bE = Fn35445(m, l1, n)
	a = m.M
	bF = Fn35445(m, l0, n)
	a = m.M
	a7 = Fn30739(m, bD, bE, bF, l6)
	a = m.M
	a8 = d(0)
	ao = base.F64_gt(a7, a8)
	if ao|base.F64_lt(a7, a8) != an {
		goto f
	}
	E = ao
H:
	if E != 0 {
		goto I
	}
	as = 1
J:
	*I(p.Add(a, v(u(l2))+88)) = as
	if E != 0 {
		goto K
	}
	at = 2
L:
	*I(p.Add(a, v(u(l2))+32)) = at
M:
	return
l:
	m.G0 = e + 32
	goto q
m:
	P = 8
	aX = 16
	Q = e + aX
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	Fn29578(m, e+P)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aX)), 0, 8))) = b4
	b5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = b5
	b6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b6
	goto c
n:
	N = 8
	aY = 16
	O = e + aY
	aZ = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
	Fn29578(m, e+N)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aY)), 0, 8))) = b1
	b2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8))) = b2
	b3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b3
	goto c
o:
	R = 64
	goto p
a:
	return
B:
	aK = *I(p.Add(a, v(u(l5))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	bP = Fn35580(m, l5)
	a = m.M
	aL = Fn29558(m, bN, bO, bP)
	a = m.M
	if aL != 0 {
		H = aL
		goto N
	}
	aM = 1
	bQ = Fn35445(m, l0, 0)
	a = m.M
	bR = Fn35445(m, l0, aM)
	a = m.M
	bS = Fn35445(m, l0, 2)
	a = m.M
	bb = Fn30739(m, bQ, bR, bS, l6)
	a = m.M
	if base.F64_gt(bb, d(0)) != 0 {
		goto O
	}
	aN = -1
P:
	if base.F64_eq(bb, d(0)) != 0 {
		goto Q
	}
	aO = aN
R:
	H = aO
N:
	if H != k {
		goto g
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	aP = 1
	if c == aP {
		goto T
	}
	aQ = 2
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aQ
	return
s:
	Y = X
	goto t
u:
	Z = 0
	goto v
x:
	ad = ac
	goto y
z:
	ae = 0
	goto A
e:
	aF = 1
	if f == aF {
		goto V
	}
	aG = aF
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = aG
	G = 1
	if c == G {
		goto X
	}
	aH = 2
Y:
	if k == 1 {
		goto Z
	}
	aI = aH
aa:
	if l != 0 {
		goto ab
	}
	aJ = aI
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aJ
	if l != 0 {
		goto a
	}
	bM = 1
	*B(p.Add(a, v(u(l2))+20)) = b(bM)
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = ai
	*I(p.Add(a, v(u(l2))+32)) = aj
	ak = 1
	*B(p.Add(a, v(u(l2))+20)) = b(ak)
	w = ak
	goto b
E:
	bC = Fn35599(m, q+12, l1, l0)
	a = m.M
	if bC == 0 {
		w = C
		goto b
	}
	ai = 3
	aj = ah
	goto h
D:
	bB = Fn35599(m, q+12, l0, l1)
	a = m.M
	if bB == 0 {
		w = C
		goto b
	}
	ai = 1
	aj = 3
	goto h
F:
	if h != 0 {
		goto ad
	}
	au = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = au
	av = 1
	if f == av {
		goto ae
	}
	aw = av
af:
	if l != 0 {
		goto ag
	}
	ax = aw
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = ax
	return
f:
	ar = 4
	*I(p.Add(a, v(u(l2))+88)) = ar
	*I(p.Add(a, v(u(l2))+32)) = ar
	goto M
G:
	ap = 1
	bG = Fn35445(m, l0, ap)
	a = m.M
	bH = Fn35445(m, l0, n)
	a = m.M
	bI = Fn35445(m, l1, n)
	a = m.M
	a9 = Fn30739(m, bG, bH, bI, l6)
	a = m.M
	ba = d(0)
	aq = base.F64_lt(a9, ba)
	if base.F64_gt(a9, ba)|aq == ap {
		E = aq
		goto H
	}
	goto f
I:
	as = 2
	goto J
K:
	at = 1
	goto L
ad:
	if h != t {
		goto i
	}
	if f*h == -1 {
		goto i
	}
	x = 1
	bJ = base.B2i32(f == x)
	if f == x {
		goto ai
	}
	ay = 2
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ay
	if f == x {
		goto ak
	}
	az = 1
al:
	if l != 0 {
		goto am
	}
	aA = az
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aA
	return
ae:
	aw = 2
	goto af
ag:
	ax = au
	goto ah
i:
	aB = 0 - f
	if t != aB {
		goto ao
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(r)
	bK = base.B2i32(f == r)
	if f == r {
		goto ap
	}
	aC = 2
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aC
	if f == r {
		goto ar
	}
	aD = 1
as:
	*I(p.Add(a, v(u(l2))+32)) = aD
	return
ai:
	ay = x
	goto aj
ak:
	az = 2
	goto al
am:
	aA = 3
	goto an
ao:
	if h != aB {
		goto a
	}
	aE = 1
	if f == aE {
		goto at
	}
	F = aE
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = F
	*I(p.Add(a, v(u(l2))+32)) = F
	if l == 0 {
		goto av
	}
	*I(p.Add(a, v(u(l2))+88)) = 3
	return
ap:
	aC = r
	goto aq
ar:
	aD = 2
	goto as
at:
	F = 2
	goto au
av:
	bL = 1
	*B(p.Add(a, v(u(l2))+20)) = b(bL)
	return
V:
	aG = 2
	goto W
X:
	aH = G
	goto Y
Z:
	aI = G
	goto aa
ab:
	aJ = 3
	goto ac
g:
	if H != c {
		goto j
	}
	bT = *I(p.Add(a, v(u(l5))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = Fn35579(m, l5)
	a = m.M
	bW = Fn35580(m, l5)
	a = m.M
	aR = Fn29558(m, bU, bV, bW)
	a = m.M
	if aR != 0 {
		goto aw
	}
	aS = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aS
	*I(p.Add(a, v(u(l2))+32)) = aS
	return
O:
	aN = aM
	goto P
Q:
	aO = 0
	goto R
S:
	if h != c {
		goto g
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(K)
	if c == K {
		goto ax
	}
	L = 2
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = L
	*I(p.Add(a, v(u(l2))+32)) = L
	return
T:
	aQ = aP
	goto U
ax:
	L = K
	goto ay
j:
	y = 1
	bY = base.B2i32(c == y)
	if c == y {
		goto az
	}
	aV = 2
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aV
	if c == y {
		goto aB
	}
	aW = 1
aC:
	*I(p.Add(a, v(u(l2))+32)) = aW
	goto a
aw:
	if aR != c {
		goto j
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(s)
	bX = base.B2i32(c == s)
	if c == s {
		goto aD
	}
	aT = s
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = aT
	if c == s {
		goto aF
	}
	aU = 2
aG:
	*I(p.Add(a, v(u(l2))+32)) = aU
	return
aD:
	aT = 2
	goto aE
aF:
	aU = 1
	goto aG
az:
	aV = y
	goto aA
aB:
	aW = 2
	goto aC
}
func Fn36255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, c, q, aq, e, ar, r, as, at, w, au, av, x, aw, ax, P i
	var ay, az, Q, aA, aB, aC, aD, aE, aF, aG, aH, D, aI, aJ, R, aK i
	var f, S, T, U, V, W, X, Y, aL, Z, aa, ab, b, E, d, F i
	var G, H, K, L, aM, s, aN, aO, y, aP, aQ, z, aR, aS, ac, aT i
	var aU, ad, aV, aW, aX, aY, aZ, a0, a1, a2, N, a3, a4, ae, a5, g i
	var af, A, o, ag, ah, ai, h, k, a6, t, a7, a8, B, a9, ba, C i
	var bb, bc, aj, bd, be, ak, bf, bg, bh, bi, bj, bk, bl, bm, O, bn i
	var bo, al, bp, l, am, an, ao, bq, n i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC j
	_, _ = aL, bq
	ap = m.G0
	c = ap - 112
	m.G0 = c
	q = 1
	aq = base.I32_div_s(l1-l0, i(80))
	switch aq {
	case 0, 1:
		n = q
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	Y = l0 + 160
	aL = Fn36247(m, l0, l0+80, Y, l2)
	a = m.M
	Z = c + 32
	aa = c + 16
	ab = 0
	E = l0 + 240
	F = Y
	H = ab
	L = ab
	b = E
	d = F
	G = H
	K = L
m:
	if b == l1 {
		n = 1
		goto a
	}
	aM = m.G0
	s = aM - 16
	m.G0 = s
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = Fn29558(m, aN, aO, b)
	a = m.M
	aP = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, v(u(l2))+4))
	z = Fn29558(m, aP, aQ, d)
	a = m.M
	if y|z != 0 {
		goto n
	}
	aR = *I(p.Add(a, u(l2)))
	aS = *I(p.Add(a, v(u(l2))+4))
	ac = Fn29555(m, aR, aS, b)
	a = m.M
	aT = *I(p.Add(a, u(l2)))
	aU = *I(p.Add(a, v(u(l2))+4))
	ad = Fn29555(m, aT, aU, d)
	a = m.M
	if ac == ad {
		goto o
	}
	g = base.B2i32(ac < ad)
b:
	m.G0 = s + 16
	if g == 0 {
		an = K
		goto e
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = bx
	af = c + 24
	by = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = by
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841320
	base.MemoryCopy(m, Z, b+24, i(52))
	A = G
p:
	o = l0 + A
	ag = o + 176
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+256)), 0, 8))) = bz
	ah = o + 168
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+248)), 0, 8))) = bA
	ai = o + 184
	base.MemoryCopy(m, o+264, ai, i(52))
	if A == -160 {
		goto q
	}
	h = c + 8
	k = o + 80
	a6 = m.G0
	t = a6 - 16
	m.G0 = t
	a7 = *I(p.Add(a, u(l2)))
	a8 = *I(p.Add(a, v(u(l2))+4))
	B = Fn29558(m, a7, a8, h)
	a = m.M
	a9 = *I(p.Add(a, u(l2)))
	ba = *I(p.Add(a, v(u(l2))+4))
	C = Fn29558(m, a9, ba, k)
	a = m.M
	if B|C != 0 {
		goto r
	}
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, v(u(l2))+4))
	aj = Fn29555(m, bb, bc, h)
	a = m.M
	bd = *I(p.Add(a, u(l2)))
	be = *I(p.Add(a, v(u(l2))+4))
	ak = Fn29555(m, bd, be, k)
	a = m.M
	if aj == ak {
		goto s
	}
	l = base.B2i32(aj < ak)
c:
	m.G0 = t + 16
	if l != 0 {
		A = A + -80
		goto p
	}
q:
	bB = *J(p.Add(a, u(af)))
	*J(p.Add(a, u(ag))) = bB
	bC = *J(p.Add(a, u(aa)))
	*J(p.Add(a, u(ah))) = bC
	base.MemoryCopy(m, ai, Z, i(52))
	am = K + 1
	if am != 8 {
		an = am
		goto e
	}
	n = base.B2i32(b+80 == l1)
a:
	m.G0 = c + 112
	return n
j:
	bq = Fn36247(m, l0, l0+80, l1+-80, l2)
	a = m.M
	n = q
	goto a
l:
	Fn36249(m, l0, l0+80, l0+160, l0+240, l1+-80, l2)
	a = m.M
	n = q
	goto a
k:
	Fn36248(m, l0, l0+80, l0+160, l1+-80, l2)
	a = m.M
	n = q
	goto a
i:
	e = l1 + -80
	ar = m.G0
	r = ar - 16
	m.G0 = r
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	w = Fn29558(m, as, at, e)
	a = m.M
	au = *I(p.Add(a, u(l2)))
	av = *I(p.Add(a, v(u(l2))+4))
	x = Fn29558(m, au, av, l0)
	a = m.M
	if w|x != 0 {
		goto t
	}
	aw = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, v(u(l2))+4))
	P = Fn29555(m, aw, ax, e)
	a = m.M
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, v(u(l2))+4))
	Q = Fn29555(m, ay, az, l0)
	a = m.M
	if P == Q {
		goto u
	}
	f = base.B2i32(P < Q)
d:
	m.G0 = r + 16
	if f == 0 {
		n = q
		goto a
	}
	S = c + 104
	T = l0 + 16
	br = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = bs
	U = l0 + 24
	base.MemoryCopy(m, c+8, U, i(52))
	V = l1 + -72
	W = l1 + -64
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(T))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bu
	X = l1 + -56
	base.MemoryCopy(m, U, X, i(52))
	bv = *J(p.Add(a, u(S)))
	*J(p.Add(a, u(W))) = bv
	bw = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, u(V))) = bw
	base.MemoryCopy(m, X, c+8, i(52))
	n = q
	goto a
t:
	if w != 0 {
		goto f
	}
	aB = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, v(u(l2))+4))
	aD = Fn29555(m, aB, aC, e)
	a = m.M
	if aD != -1 {
		goto f
	}
	f = 1
	goto d
u:
	aA = Fn31539(m, r+15, e, l0)
	a = m.M
	f = aA
	goto d
f:
	if x != 0 {
		goto v
	}
	aE = *I(p.Add(a, u(l2)))
	aF = *I(p.Add(a, v(u(l2))+4))
	aG = Fn29555(m, aE, aF, l0)
	a = m.M
	if aG == -1 {
		f = 0
		goto d
	}
v:
	if w != x {
		f = base.B2i32(x < w)
		goto d
	}
	aH = *I(p.Add(a, v(u(l2))+4))
	D = Fn29558(m, aH, e, l0)
	a = m.M
	if D == 0 {
		aI = Fn31539(m, r+15, e, l0)
		a = m.M
		f = aI
		goto d
	}
	aJ = *I(p.Add(a, v(u(l2))+4))
	R = Fn29558(m, aJ, l0, e)
	a = m.M
	if D != 0-R {
		aK = Fn31539(m, r+15, e, l0)
		a = m.M
		f = aK
		goto d
	}
	f = base.B2i32(D < R)
	goto d
e:
	ao = 80
	E = b + ao
	F = b
	H = G + ao
	L = an
	b = E
	d = F
	G = H
	K = L
	goto m
n:
	if y != 0 {
		goto g
	}
	aW = *I(p.Add(a, u(l2)))
	aX = *I(p.Add(a, v(u(l2))+4))
	aY = Fn29555(m, aW, aX, b)
	a = m.M
	if aY != -1 {
		goto g
	}
	g = 1
	goto b
o:
	aV = Fn31539(m, s+15, b, d)
	a = m.M
	g = aV
	goto b
g:
	if z != 0 {
		goto w
	}
	aZ = *I(p.Add(a, u(l2)))
	a0 = *I(p.Add(a, v(u(l2))+4))
	a1 = Fn29555(m, aZ, a0, d)
	a = m.M
	if a1 == -1 {
		g = 0
		goto b
	}
w:
	if y != z {
		g = base.B2i32(z < y)
		goto b
	}
	a2 = *I(p.Add(a, v(u(l2))+4))
	N = Fn29558(m, a2, b, d)
	a = m.M
	if N == 0 {
		a3 = Fn31539(m, s+15, b, d)
		a = m.M
		g = a3
		goto b
	}
	a4 = *I(p.Add(a, v(u(l2))+4))
	ae = Fn29558(m, a4, d, b)
	a = m.M
	if N != 0-ae {
		a5 = Fn31539(m, s+15, b, d)
		a = m.M
		g = a5
		goto b
	}
	g = base.B2i32(N < ae)
	goto b
r:
	if B != 0 {
		goto h
	}
	bg = *I(p.Add(a, u(l2)))
	bh = *I(p.Add(a, v(u(l2))+4))
	bi = Fn29555(m, bg, bh, h)
	a = m.M
	if bi != -1 {
		goto h
	}
	l = 1
	goto c
s:
	bf = Fn31539(m, t+15, h, k)
	a = m.M
	l = bf
	goto c
h:
	if C != 0 {
		goto x
	}
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, v(u(l2))+4))
	bl = Fn29555(m, bj, bk, k)
	a = m.M
	if bl == -1 {
		l = 0
		goto c
	}
x:
	if B != C {
		l = base.B2i32(C < B)
		goto c
	}
	bm = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, bm, h, k)
	a = m.M
	if O == 0 {
		bn = Fn31539(m, t+15, h, k)
		a = m.M
		l = bn
		goto c
	}
	bo = *I(p.Add(a, v(u(l2))+4))
	al = Fn29558(m, bo, k, h)
	a = m.M
	if O != 0-al {
		bp = Fn31539(m, t+15, h, k)
		a = m.M
		l = bp
		goto c
	}
	l = base.B2i32(O < al)
	goto c
}
func Fn36429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, f, P, Q, R, r, s, t, w, x, y, S, T, z, U i
	var V, A, B, C, c, h, D, k, l, n, o, q, W, X, E, g i
	var e, F, G, H, Y, Z, K, L, N, aa, ab, d i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an j
	_, _ = U, aa
	O = m.G0
	b = O - 112
	m.G0 = b
	f = 1
	P = base.I32_div_s(l1-l0, i(80))
	switch P {
	case 0, 1:
		d = f
		goto a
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
	z = l0 + 160
	U = Fn36421(m, l0, l0+80, z, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	A = b + 32
	B = b + 16
	C = 0
	h = l0 + 240
	k = z
	n = C
	q = C
	c = h
	D = k
	l = n
	o = q
h:
	if c == l1 {
		d = 1
		goto a
	}
	W = Fn36420(m, l2, c, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		L = o
		goto c
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ai
	E = b + 24
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	base.MemoryCopy(m, A, c+24, i(52))
	g = l
i:
	e = l0 + g
	F = e + 176
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+256)), 0, 8))) = ak
	G = e + 168
	al = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+248)), 0, 8))) = al
	H = e + 184
	base.MemoryCopy(m, e+264, H, i(52))
	if g == -160 {
		goto j
	}
	Y = Fn36420(m, l2, b+8, e+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		g = g + -80
		goto i
	}
j:
	am = *J(p.Add(a, u(E)))
	*J(p.Add(a, u(F))) = am
	an = *J(p.Add(a, u(B)))
	*J(p.Add(a, u(G))) = an
	base.MemoryCopy(m, H, A, i(52))
	K = o + 1
	if K != 8 {
		L = K
		goto c
	}
	d = base.B2i32(c+80 == l1)
a:
	m.G0 = b + 112
	return d
e:
	aa = Fn36421(m, l0, l0+80, l1+-80, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	d = f
	goto a
g:
	Fn36423(m, l0, l0+80, l0+160, l0+240, l1+-80, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = f
	goto a
f:
	Fn36422(m, l0, l0+80, l0+160, l1+-80, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	d = f
	goto a
d:
	Q = Fn36420(m, l2, l1+-80, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		d = f
		goto a
	}
	r = b + 104
	s = l0 + 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = ad
	t = l0 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	w = l1 + -72
	x = l1 + -64
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(s))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = af
	y = l1 + -56
	base.MemoryCopy(m, t, y, i(52))
	ag = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(x))) = ag
	ah = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, u(w))) = ah
	base.MemoryCopy(m, y, b+8, i(52))
	d = f
	goto a
b:
	return 0
c:
	N = 80
	h = c + N
	k = c
	n = l + N
	q = L
	c = h
	D = k
	l = n
	o = q
	goto h
}
func Fn36779(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, y, c, z, q, A, C, r, D, E, F, G, H, K, L, N i
	var O, P, Q, R, S, T, U, V, d, W, X, Y, h, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, k, s i
	var aq, ar, as, at, au, av, e, aw, t, ax, ay, az, aA, l, w, aB i
	var aC, aD, aE, aF, f, aG, x, aH i
	var aI, aJ, aK, n, g j
	_, _ = at, aE
	o = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(o)
	*I(p.Add(a, v(u(c))+40)) = o
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	r = m.T0[C].(func(*base.Module, i, i) i)(m, q, c+28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	if H != 3 {
		goto f
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	g = 0
c:
	f = c + 28
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aG != 1 {
		goto g
	}
	x = 0
	*I(p.Add(a, v(u(f))+12)) = x
	*B(p.Add(a, v(u(f))+16)) = b(x)
	aH = *I(p.Add(a, u(f)))
	Fn9058(m, aH)
	a = m.M
	*J(p.Add(a, u(f))) = 0
g:
	m.G0 = c + 48
	return g
d:
	l = *I(p.Add(a, v(u(c))+16))
	w = 0
	*I(p.Add(a, v(u(c))+16)) = w
	if l == w {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	m.T0[aC].(func(*base.Module, i))(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
h:
	aE = Fn35208(m, c+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	g = n
	goto c
i:
	ay = Fn37586(m, ak, aj, an, c+15, l0+106)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto j
	}
	aA = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aA)
	n = 0
	goto d
a:
	av = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 28
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aw != 1 {
		goto k
	}
	t = 0
	*I(p.Add(a, v(u(e))+12)) = t
	*B(p.Add(a, v(u(e))+16)) = b(t)
	ax = *I(p.Add(a, u(e)))
	Fn9058(m, ax)
	a = m.M
	*J(p.Add(a, u(e))) = 0
k:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
b:
	return 0
f:
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	if O == 1 {
		P = 1
		*B(p.Add(a, v(u(l0))+106)) = b(P)
		g = 0
		goto c
	}
	if r != 0 {
		goto l
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 664, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = S
	Fn52178(m, 3037, 0, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	g = 0
	goto c
l:
	d = Fn9012(m, 48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
	base.MemoryFill(m, d+4, i(0), i(40))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = Z
	*I(p.Add(a, v(u(h))+184)) = d
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+16)) = 0
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 664, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	ag = Fn36553(m, ab, ae, r, c+20, c+16, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	if ag == 0 {
		goto m
	}
	ai = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	n = 0
	goto d
e:
	ap = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	s = 0
	*I(p.Add(a, v(u(c))+16)) = s
	if k == s {
		goto n
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	m.T0[ar].(func(*base.Module, i))(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
n:
	at = Fn35208(m, c+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
m:
	aj = *I(p.Add(a, v(u(c))+16))
	ak = *I(p.Add(a, v(u(c))+20))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 664, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	goto i
j:
	aK = j(*B(p.Add(a, v(u(c))+15)))
	n = aK
	goto d
}
func Fn36800(m *base.Module, l0 int32) float64 {
	a := m.M
	var E, c, F, w, G, H, x, J, K, L, y, N, O, P, Q, R i
	var S, n, f, T, U, V, k, W, X, Y, Z, aa, o, ab, ac, ad i
	var ae, af, ag, q, ah, ai, aj, ak, al, am, an, r, ao, ap, aq, ar i
	var as, at, g, au, av, aw, ax, h, ay, z, az, aA, aB, aC, aD, aE i
	var aF, s, A, aG, aH, aI i
	var C, t, aJ, e, l d
	var aK, aL j
	_, _ = av, aE
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	x = m.T0[H].(func(*base.Module, i, i) i)(m, w, l0+160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	C = d(0)
	if y != 0 {
		l = C
		goto d
	}
	if x != 0 {
		goto g
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 664, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = P
	Fn52178(m, 3037, 0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	l = C
d:
	m.G0 = c + 32
	return l
a:
	return d(0)
g:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	*I(p.Add(a, v(u(c))+24)) = n
	f = Fn9012(m, 48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		h = n
		goto e
	}
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
	base.MemoryFill(m, f+4, i(0), i(40))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = W
	*I(p.Add(a, v(u(k))+184)) = f
	*I(p.Add(a, v(u(c))+20)) = f
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 664, 4)))
	o = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		g = k
		goto b
	}
	ac = Fn36553(m, Y, o, x, c+28, c+24, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		g = o
		goto b
	}
	if ac == 0 {
		goto h
	}
	ae = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ae)
	e = d(0)
c:
	aE = Fn35208(m, c+20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+24))
	A = 0
	*I(p.Add(a, v(u(c))+24)) = A
	if s == A {
		l = e
		goto d
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	m.T0[aH].(func(*base.Module, i))(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = e
	goto d
f:
	aJ = *D(p.Add(a, v(u(c))+8))
	e = aJ
	goto c
i:
	switch as {
	default:
	case 1:
		goto j
	case 2:
		goto f
	}
	aC = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aC)
	e = t
	goto c
e:
	ay = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z
	if h == z {
		goto k
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	m.T0[aA].(func(*base.Module, i))(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
k:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
b:
	au = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn35208(m, c+20)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		h = g
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	h = ax
	goto e
h:
	af = *I(p.Add(a, v(u(c))+28))
	ag = *I(p.Add(a, v(u(c))+24))
	q = l0 + 106
	ah = Fn40292(m, af, ag, c+8, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		g = o
		goto b
	}
	if ah != 0 {
		aj = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(aj)
		e = d(0)
		goto c
	}
	t = d(0)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ak != 0 {
		e = t
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if al != 2 {
		goto f
	}
	am = *I(p.Add(a, v(u(l0))+116))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	r = *I(p.Add(a, v(u(c))+28))
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 664, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		g = r
		goto b
	}
	as = Fn36801(m, an, r, aq, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		g = r
		goto b
	}
	goto i
j:
	aD = 1
	*B(p.Add(a, u(q))) = b(aD)
	e = t
	goto c
}
func Fn39802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39839(m, c+56, as, at, l2, l3, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39840(m, c+56, av, aw, l2, l3, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39766(m, aB, c+56, l2, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39841(m, c+56, as, at, l2, l3, l4, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39842(m, c+56, av, aw, l2, l3, l4, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39766(m, aB, c+56, l2, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39843(m, c+56, as, at, l2, l3, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39844(m, c+56, av, aw, l2, l3, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39766(m, aB, c+56, l2, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39836(m, c+56, as, at, l2, l3, l4, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39837(m, c+56, av, aw, l2, l3, l4, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39776(m, aB, c+56, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39839(m, c+56, as, at, l2, l3, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39840(m, c+56, av, aw, l2, l3, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39776(m, aB, c+56, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39841(m, c+56, as, at, l2, l3, l4, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39842(m, c+56, av, aw, l2, l3, l4, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39776(m, aB, c+56, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39843(m, c+56, as, at, l2, l3, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39844(m, c+56, av, aw, l2, l3, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39776(m, aB, c+56, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, c, Z, aa, ab, ac, ad, ae, o, af, ag, e, A, ah, ai, k i
	var aj, ak, al, C, E, am, an, q, ao, ap, F, G, aq, ar, as, at i
	var K, au, av, aw, ax, ay, x, az, aA, L, aB, aC, aD, aE, aF, aG i
	var aH, y, r, aI, aJ, f, N, aK, O, P, aL, Q, R, aM, S, aN i
	var aO, l, aP, aQ, aR, aS, s, aT, aU, g, aV, aW, aX, aY, aZ, a0 i
	var n, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var t, bc, bd, be, bf, w, T, U, z, V, W, X, bg, bh j
	var bi d
	_, _, _, _, _, _ = az, aE, a3, a6, a8, ba
	Y = m.G0
	c = Y - 240
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn40082(m, ac, ad)
	a = m.M
	if ae != 0 {
		goto d
	}
	o = c + 8
	af = 0
	ag = m.G0
	e = ag - 112
	m.G0 = e
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = t
	*J(p.Add(a, v(u(e))+64)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	*J(p.Add(a, v(u(e))+88)) = t
	A = 10841320
	*I(p.Add(a, v(u(e))+56)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))) = b(af)
	*I(p.Add(a, v(u(e))+80)) = A
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, v(u(l0))+8))
	k = ah
g:
	if k != ai {
		goto h
	}
	aj = i(*B(p.Add(a, v(u(e))+104)))
	if aj != 1 {
		goto i
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bc
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bf
j:
	m.G0 = e + 112
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = z
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(am)
	*I(p.Add(a, v(u(c))+80)) = -1
	base.MemoryFill(m, c+88, i(0), i(48))
	V = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = V
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = W
	*J(p.Add(a, v(u(c))+160)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bi
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = c + 7
	an = *I(p.Add(a, v(u(l0))+4))
	q = an
k:
	ao = *I(p.Add(a, v(u(l0))+8))
	if q == ao {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	*J(p.Add(a, v(u(c))+228)) = 0
	Fn39790(m, q, l2, c+228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+232))
	G = *I(p.Add(a, v(u(c))+228))
	aq = base.I32_div_s(F-G, i(24))
	if u(aq) < 2 {
		L = 1
		goto m
	}
	Fn39791(m, c+56, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	X = 9221120237041090560
	*J(p.Add(a, v(u(c))+216)) = X
	*J(p.Add(a, v(u(c))+208)) = X
	*I(p.Add(a, v(u(c))+200)) = 10841320
	as = *I(p.Add(a, v(u(c))+228))
	at = *I(p.Add(a, v(u(c))+232))
	K = Fn39836(m, c+56, as, at, l2, l3, l4, c+200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if K != 0 {
		x = K
		goto n
	}
	av = *I(p.Add(a, v(u(c))+232))
	aw = *I(p.Add(a, v(u(c))+228))
	ax = Fn39837(m, c+56, av, aw, l2, l3, l4, c+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = ax
n:
	az = Fn39794(m, c+56, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	L = base.B2i32(x == 2)
m:
	if F == G {
		goto e
	}
	if L == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(c))+228))
	Fn39766(m, aB, c+56, l2, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ba = Fn29799(m, c+228)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		q = q + 20
		goto k
	}
c:
	return
d:
	m.G0 = c + 240
	return
i:
	T = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = T
	U = 9218868437227405311
	*J(p.Add(a, v(u(o))+8)) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = T
	*J(p.Add(a, v(u(o))+16)) = U
	goto j
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ak == al {
		goto o
	}
	w = 9221120237041090560
	*J(p.Add(a, v(u(e))+24)) = w
	*J(p.Add(a, v(u(e))+16)) = w
	*J(p.Add(a, v(u(e))+48)) = w
	*J(p.Add(a, v(u(e))+40)) = w
	C = 10841320
	*I(p.Add(a, v(u(e))+8)) = C
	*I(p.Add(a, v(u(e))+32)) = C
	E = e + 8
	Fn39789(m, k, E)
	a = m.M
	Fn37343(m, e+56, E)
	a = m.M
o:
	k = k + 20
	goto g
p:
	a8 = Fn39775(m, c+56)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto d
a:
	a5 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn39775(m, c+56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
l:
	Fn39767(m, c+56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39768(m, c+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = c + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aI = *I(p.Add(a, v(u(y))+16))
	aJ = *I(p.Add(a, v(u(y))+12))
	f = aJ
q:
	if f == aI {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if aK != 1 {
		goto s
	}
	O = 28
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*O)), 25, 1))) = b(P)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aL*O)), 25, 1))) = b(P)
t:
	f = f + 280
	goto q
b:
	aD = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn29799(m, c+228)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	S = c + 56
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	aO = *I(p.Add(a, v(u(S))+12))
	l = aO
u:
	if l == aN {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+268)), 0, 1))))
	if aP != 0 {
		goto w
	}
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 1))) = b(aQ)
w:
	l = l + 280
	goto u
s:
	Q = 28
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+N*Q)), 26, 1))) = b(R)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aM*Q)), 26, 1))) = b(R)
	goto t
v:
	Fn39771(m, c+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn39772(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = c + 56
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	aU = *I(p.Add(a, v(u(s))+32))
	g = aU
x:
	if g != aT {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	aW = *I(p.Add(a, v(u(s))+68))
	n = aW
z:
	if n != aV {
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
		Fn31897(m, a1, a2)
		a = m.M
		n = n + 24
		goto z
	}
A:
	a3 = Fn39774(m, c+56, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if aX != 0 {
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aY&1 != 0 {
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, aZ, a0)
	a = m.M
f:
	g = g + 28
	goto x
	goto A
}
func Fn39825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aG = Fn39823(m, W, c+64, l2, l3, l4)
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
	aO = Fn39823(m, w, c+64, l2, l3, l4)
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
func Fn39826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aG = Fn39822(m, W, c+64, l2, l3, l4, l5)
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
	aO = Fn39822(m, w, c+64, l2, l3, l4, l5)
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
func Fn39827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aG = Fn39821(m, W, c+64, l2, l3, l4)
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
	aO = Fn39821(m, w, c+64, l2, l3, l4)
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
func Fn39832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aG = Fn39812(m, W, c+64, l2, l3, l4, l5)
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
	aO = Fn39812(m, w, c+64, l2, l3, l4, l5)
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
func Fn40663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, n, f, Y, Z, aa, ab, C, E, F, ac, ad, G, ae, h i
	var af, H, o, k, K, q, ag, e, ah, ai, L, N, O, aj, r, g i
	var ak, al, am, P, an, l, s, t, w, x, y, Q, ao, ap, aq, ar i
	var R, S, as, at, T, U, au, V i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF j
	var z, A, aG, aH, aI, aJ, aK, aL, W d
	X = m.G0
	c = X - 144
	m.G0 = c
	n = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(c))) = ay
	f = Fn32244(m, c+16, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if 1 <= f {
		goto c
	}
	V = 0
d:
	m.G0 = c + 144
	return V
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = 0
	*J(p.Add(a, v(u(c))+128)) = 0
	if u(f) < 67108864 {
		goto e
	}
	Fn40532(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	at = *I(p.Add(a, v(u(c))+72))
	T = c + 128
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if U == 0 {
		goto g
	}
	au = *I(p.Add(a, u(T)))
	Fn9018(m, au, U<<5)
	a = m.M
g:
	V = at
	goto d
a:
	ar = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = c + 128
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if S == 0 {
		goto h
	}
	as = *I(p.Add(a, u(R)))
	Fn9018(m, as, S<<5)
	a = m.M
h:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
e:
	aa = Fn9012(m, f<<5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = f
	C = 0
	*I(p.Add(a, v(u(c))+88)) = C
	*I(p.Add(a, v(u(c))+136)) = f
	*I(p.Add(a, v(u(c))+128)) = aa
	*I(p.Add(a, v(u(c))+92)) = c + 128
	E = c + 88
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == C {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, F, ac<<5)
	a = m.M
i:
	ad = 0
	*B(p.Add(a, v(u(c))+121)) = b(ad)
	G = c + 56
j:
	ae = Fn32243(m, l0, l1)
	a = m.M
	if ae^1 == 0 {
		goto k
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+80)) = h
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if af != 0 {
		goto l
	}
	H = 24
m:
	o = h + H
	*I(p.Add(a, v(u(c))+84)) = o
	k = c + 88
	K = 80
	q = c + K
	ag = m.G0
	e = ag - K
	m.G0 = e
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 33, 1))))
	if ah != 0 {
		goto n
	}
	Fn40539(m, q, k)
	a = m.M
	ai = 1
	*B(p.Add(a, v(u(k))+33)) = b(ai)
o:
	m.G0 = e + 80
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	az = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aA
	W = d(0.5)
	*D(p.Add(a, v(u(c))+48)) = base.F64_mul(base.F64_add(aL, aK), W)
	*D(p.Add(a, v(u(c))+40)) = base.F64_mul(base.F64_add(aJ, aI), W)
	aj = *I(p.Add(a, v(u(c))+128))
	r = *I(p.Add(a, v(u(c))+132))
	g = aj + r<<5
	ak = *I(p.Add(a, v(u(c))+136))
	if r == ak {
		goto p
	}
	aB = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = aC
	aD = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = aE
	*I(p.Add(a, v(u(c))+132)) = r + 1
q:
	Fn32230(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
k:
	P = c + 80
	an = *I(p.Add(a, u(l2)))
	s = 8
	w = 0
	y = 1
	l = s
	t = w
	x = y
r:
	if u(an) <= u(l) {
		goto s
	}
	s = l << 3
	w = t + 1
	y = l
	l = s
	t = w
	x = y
	goto r
l:
	H = 0
	goto m
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = A
	N = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = N
	*I(p.Add(a, v(u(e))+32)) = N
	*D(p.Add(a, u(e))) = z
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = z
	*D(p.Add(a, v(u(e))+24)) = A
	*D(p.Add(a, v(u(e))+8)) = A
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = aH
	Fn32292(m, e, e+56)
	a = m.M
	Fn29477(m, k, e)
	a = m.M
	goto o
p:
	Fn40667(m, c+140, c+128, g, c+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto q
t:
	Q = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+36)) = Q
	ao = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(c))+32)) = Q + ao<<5
	ap = *I(p.Add(a, u(l2)))
	Fn40668(m, c+40, c+36, c+32, c+88, ap, c+80, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = i(u(x) >> 2)
	goto t
}
func Fn40757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, V, c, y, z, l, A, f, W, X, Y, C, E, F, Z, G i
	var H, e, n, aa, ab, o, g, ac, K, ad, h, q, r, s, t, w i
	var L, ae, af, ag, N, O, ah, ai, P, Q, aj, R, S, T i
	var x, ak, al, am, an, ao, ap j
	var aq, ar, as, at, U d
	k = 0
	V = m.G0
	c = V - 128
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(x)
	l = y - z
	A = 24
	f = base.I32_div_u_s(l, A)
	if u(l) < u(A) {
		R = k
		S = k
		T = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = 0
	*J(p.Add(a, v(u(c))+112)) = 0
	if u(l) < 2147483664 {
		goto d
	}
	Fn40532(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = R
	*I(p.Add(a, v(u(l0))+16)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = T
	m.G0 = c + 128
	return
c:
	ai = *I(p.Add(a, v(u(c))+40))
	P = c + 112
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		goto e
	}
	aj = *I(p.Add(a, u(P)))
	Fn9018(m, aj, Q*24)
	a = m.M
e:
	R = r
	S = f
	T = ai
	goto b
a:
	ag = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = c + 112
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if O == 0 {
		goto f
	}
	ah = *I(p.Add(a, u(N)))
	Fn9018(m, ah, O*24)
	a = m.M
f:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	return
d:
	X = Fn40787(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = f
	C = 0
	*I(p.Add(a, v(u(c))+56)) = C
	*I(p.Add(a, v(u(c))+120)) = f
	*I(p.Add(a, v(u(c))+112)) = X
	*I(p.Add(a, v(u(c))+60)) = c + 112
	E = c + 56
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == C {
		goto g
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, F, Z*24)
	a = m.M
g:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = ak
	G = 0
	*B(p.Add(a, v(u(c))+104)) = b(G)
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(c))+88)) = al
	if x&4294967296 == 0 {
		goto h
	}
	H = G
i:
	e = z
j:
	if e == y {
		goto k
	}
	*I(p.Add(a, v(u(c))+48)) = e
	n = e + H
	*I(p.Add(a, v(u(c))+52)) = n
	Fn40789(m, c+56, c+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(c))+24)) = x&-4294967296 | base.I64_extend_i32_u(e)
	U = d(0.5)
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(base.F64_add(at, as), U)
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(base.F64_add(ar, aq), U)
	ab = *I(p.Add(a, v(u(c))+112))
	o = *I(p.Add(a, v(u(c))+116))
	g = ab + o*24
	ac = *I(p.Add(a, v(u(c))+120))
	if o == ac {
		goto l
	}
	am = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = am
	K = 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = ao
	*I(p.Add(a, v(u(c))+116)) = o + 1
m:
	e = e + 24
	goto j
h:
	H = 24
	goto i
k:
	q = 8
	s = 0
	w = 1
	h = q
	r = s
	t = w
n:
	if u(f) <= u(h) {
		goto o
	}
	q = h << 3
	s = r + 1
	w = h
	h = q
	r = s
	t = w
	goto n
l:
	Fn40790(m, c+124, c+112, g, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto m
o:
	*I(p.Add(a, v(u(c))+48)) = t
	*I(p.Add(a, v(u(c))+52)) = i(u(t) >> 2)
	L = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = L
	ae = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+4)) = L + ae*24
	Fn40791(m, c+8, c+124, c+4, c+56, f, c+48, l0, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn40832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var T, c, w, e, h, U, V, W, X, Y, x, y, z, Z, aa, ab i
	var A, ac, f, k, ad, l, C, ae, E, af, F, G, ag, n, H, ah i
	var ai, aj, K, ak, g, o, q, r, s, t, L, al, am, an, ao, N i
	var O, ap, aq, P, Q, ar, R i
	var as, at, au j
	var av, aw, ax, ay, S d
	_ = ad
	T = m.G0
	c = T - 160
	m.G0 = c
	base.MemoryCopy(m, c+88, l0, i(48))
	base.MemoryCopy(m, c+16, l1, i(48))
	w = 0
	e = w
	h = w
c:
	U = Fn40752(m, c+88, c+16)
	a = m.M
	if U^1 == 0 {
		goto d
	}
	Fn40751(m, c+88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = e + 1
	h = h + 64
	goto c
d:
	if e != 0 {
		goto e
	}
	R = 0
f:
	m.G0 = c + 160
	return R
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = 0
	*J(p.Add(a, v(u(c))+144)) = 0
	if u(e) < 33554432 {
		goto g
	}
	Fn40532(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = *I(p.Add(a, v(u(c))+48))
	P = c + 144
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		goto i
	}
	ar = *I(p.Add(a, u(P)))
	Fn9018(m, ar, Q<<6)
	a = m.M
i:
	R = aq
	goto f
a:
	ao = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = c + 144
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if O == 0 {
		goto j
	}
	ap = *I(p.Add(a, u(N)))
	Fn9018(m, ap, O<<6)
	a = m.M
j:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto b
g:
	X = Fn9012(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = e
	x = 0
	*I(p.Add(a, v(u(c))+16)) = x
	*I(p.Add(a, v(u(c))+152)) = e
	*I(p.Add(a, v(u(c))+144)) = X
	*I(p.Add(a, v(u(c))+20)) = c + 144
	y = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == x {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, z, Z<<6)
	a = m.M
k:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = as
	aa = 0
	*B(p.Add(a, v(u(c))+136)) = b(aa)
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(c))+120)) = at
l:
	ab = Fn40752(m, l0, l1)
	a = m.M
	if ab^1 == 0 {
		goto m
	}
	A = c + 80
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+8))
	ad = base.B2i32(f == k)
	if f == k {
		goto n
	}
	l = f
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = l
	if f == k {
		goto p
	}
	C = l0 + 4
q:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if ae&1 != 0 {
		goto r
	}
	E = 24
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = l + E
	Fn40789(m, c+88, c+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+84))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	G = *I(p.Add(a, v(u(c))+80))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	S = d(0.5)
	*D(p.Add(a, v(u(c))+24)) = base.F64_mul(base.F64_add(ax, ay), S)
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(base.F64_add(aw, av), S)
	base.MemoryCopy(m, c+32, l0, i(48))
	ag = *I(p.Add(a, v(u(c))+144))
	n = *I(p.Add(a, v(u(c))+148))
	H = ag + n<<6
	ah = *I(p.Add(a, v(u(c))+152))
	if n == ah {
		goto t
	}
	base.MemoryCopy(m, H, c+16, i(64))
	*I(p.Add(a, v(u(c))+148)) = n + 1
u:
	Fn40751(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto l
m:
	K = c + 80
	ak = *I(p.Add(a, u(l2)))
	o = 8
	r = 0
	t = 1
	g = o
	q = r
	s = t
v:
	if u(ak) <= u(g) {
		goto w
	}
	o = g << 3
	r = q + 1
	t = g
	g = o
	q = r
	s = t
	goto v
n:
	l = ac
	goto o
p:
	C = l0 + 44
	goto q
r:
	E = 0
	goto s
t:
	Fn40874(m, c+156, c+144, H, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto u
x:
	L = *I(p.Add(a, v(u(c))+144))
	*I(p.Add(a, v(u(c))+12)) = L
	al = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, v(u(c))+8)) = L + al<<6
	am = *I(p.Add(a, u(l2)))
	Fn40875(m, c+16, c+12, c+8, c+88, am, c+80, l4, l5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = i(u(s) >> 2)
	goto x
}
func Fn40918(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var aj, c, ak, al, q, am, an, f, ao, r, L, N, x, y, k, z i
	var O, ap, P, aq, e, Q, R, A, l, S, s, g, T, U, C, E i
	var V, W, ar, t, as, at, n, X, au, Y, Z, w, av, aw, aa, ab i
	var ac, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, ad, aG, aH, aI, aJ, aK j
	var aL, aM, aN, aO, h, aP, aQ, F, aR, G, ae, H, o, K, af, ag d
	var ah, ai d
	_, _ = ay, aB
	aj = m.G0
	c = aj - 128
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	al = *I(p.Add(a, v(u(l1))+4))
	q = al
g:
	if q == ak {
		goto h
	}
	am = Fn40761(m, q, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		q = q + 20
		goto g
	}
	ai = d(0)
i:
	m.G0 = c + 128
	return ai
b:
	aA = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn30377(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
a:
	return d(0)
h:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = aE
	f = Fn40762(m, c+84)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aL
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = aM
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 8))) = aN
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8))) = aO
	x = c + 112
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = 0
	aF = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, u(x))) = aF
	Fn40919(m, x)
	a = m.M
	y = 1
	h = d(0)
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	z = *I(p.Add(a, v(u(c))+112))
	O = *I(p.Add(a, v(u(l1))+8))
	if z == O {
		goto j
	}
	ap = *I(p.Add(a, u(f)))
	e = ap
k:
	Q = c + 40
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = c + 96
	l = c + 56
	S = e + 24
	if S != R {
		goto l
	}
	aP = Fn40730(m, A, k, e, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aP
	C = e
	E = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = E
	*I(p.Add(a, u(Q))) = C
	G = *D(p.Add(a, v(u(c))+56))
	if base.F64_lt(G, h) != 0 {
		goto m
	}
	ae = h
n:
	if y&1 != 0 {
		goto o
	}
	H = ae
p:
	V = k + 24
	*I(p.Add(a, v(u(c))+120)) = V
	W = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if V != ar {
		y = W
		h = H
		goto c
	}
	*I(p.Add(a, v(u(c))+112)) = z + 20
	t = c + 112
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	n = as
q:
	if n == at {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	if X != au {
		goto r
	}
	Y = n + 20
	*I(p.Add(a, u(t))) = Y
	n = Y
	goto q
f:
	Z = 1
	w = P
	o = d(0)
s:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if w == av {
		goto t
	}
	Fn34223(m, c+40, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+8))
	ab = c + 120
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ac
	ad = 0
	*J(p.Add(a, v(u(c))+56)) = ad
	*J(p.Add(a, v(u(c))+61)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+116)) = aa
	*I(p.Add(a, v(u(c))+112)) = aa
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aH
	aI = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = aI
	aJ = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+8)) = aJ
	Fn40740(m, w, c+24, c+8, c+96, c+56, c+72)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	K = *D(p.Add(a, v(u(c))+72))
	if base.F64_lt(K, o) != 0 {
		goto u
	}
	af = o
v:
	if Z&1 != 0 {
		goto w
	}
	ag = af
x:
	Z = 0
	w = w + 24
	o = ag
	goto s
j:
	P = *I(p.Add(a, u(f)))
	aq = *I(p.Add(a, v(u(c))+116))
	if O == aq {
		goto f
	}
	if k == 0 {
		goto f
	}
	e = P
	goto k
l:
	aQ = Fn40730(m, A, k, e, S)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aQ
	s = e
	g = e + 48
y:
	if g == R {
		goto z
	}
	T = g + -24
	F = Fn40730(m, A, k, T, g)
	a = m.M
	if base.F64_eq(F, d(0)) != 0 {
		goto A
	}
	aR = *D(p.Add(a, u(l)))
	if base.F64_lt(F, aR) == 0 {
		U = s
		goto B
	}
	*D(p.Add(a, u(l))) = F
	U = T
B:
	s = U
	g = g + 24
	goto y
A:
	*J(p.Add(a, u(l))) = 0
	C = g + -24
	E = g
	goto d
z:
	C = s
	E = s + 24
	goto d
m:
	ae = G
	goto n
o:
	H = G
	goto p
C:
	y = W
	h = H
	goto c
e:
	goto C
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = X
	goto e
t:
	ay = Fn30377(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if base.F64_lt(o, h) != 0 {
		goto D
	}
	ah = h
E:
	ai = ah
	goto i
u:
	af = K
	goto v
w:
	ag = K
	goto x
D:
	ah = o
	goto E
}
func Fn41048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, F, b, G, c, e, d, s, H, K, t, w, L, N, x, f i
	var o, q, O, P, Q, g, y, R, S, z, T, U, V, h, W, A i
	var C, D, k, l, X, Y, r, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq i
	var E, ar, as, at, au, av, aw j
	_, _ = an, ap
	n = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843052
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = n
	*J(p.Add(a, v(u(b))+32)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = G
	E = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = E
	*J(p.Add(a, v(u(b))+12)) = E
	*I(p.Add(a, v(u(b))+8)) = n
	c = l2
	e = n
	d = n
h:
	if c != l3 {
		goto i
	}
	if e == 0 {
		goto j
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ar
	s = 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = H
k:
	ap = Fn30511(m, b+28)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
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
	am = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn30511(m, b+28)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aw)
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
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn32812(m, l1, b+8, ac+-1, l5, b+48, b+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	af = *I(p.Add(a, v(u(b))+28))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, b+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if u(ah) < 2 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, r, b+28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = K
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = as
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
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, v(u(b))+8)) = au
m:
	x = 1
	k = e + x
	l = x
b:
	av = *J(p.Add(a, v(u(b))+48))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = X
	*J(p.Add(a, u(l4))) = av
	c = c + 160
	e = k
	d = l
	goto h
g:
	f = c + 32
	o = d & 1
	q = 0
	if o == q {
		g = q
		goto c
	}
	O = *I(p.Add(a, v(u(c))+16))
	if 3 < u(O+-3) {
		g = q
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch P + -1 {
	case 0:
		goto n
	default:
	case 2:
		g = 1
		goto c
	}
	g = 0
c:
	if g&1 == 0 {
		goto o
	}
	y = e + -1
	if y != 0 {
		k = y
		l = d
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn32809(m, b+28, l1, b+8, R, c, f, l5, b+63, b+48|4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	l = 0
	goto b
o:
	if o != 0 {
		h = 0
		goto d
	}
	z = 1
	T = *I(p.Add(a, v(u(c))+16))
	switch T {
	case 0, 2:
		h = z
		goto d
	default:
	case 3, 4:
		goto p
	}
q:
	h = 0
d:
	if h&1 == 0 {
		goto r
	}
	Fn41087(m, c, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = e
	l = d
	goto b
n:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))))
	g = Q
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
	k = e
	l = D
	goto b
y:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))))
	h = V ^ 1
	goto d
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch U + -1 {
	case 0:
		goto y
	default:
		goto q
	case 2:
		h = z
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
func Fn41132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, F, b, G, c, e, d, s, H, K, t, w, L, N, x, f i
	var o, q, O, P, Q, g, y, R, S, z, T, U, V, h, W, A i
	var C, D, k, l, X, Y, r, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq i
	var E, ar, as, at, au, av, aw j
	_, _ = an, ap
	n = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10842864
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = n
	*J(p.Add(a, v(u(b))+32)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = G
	E = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = E
	*J(p.Add(a, v(u(b))+12)) = E
	*I(p.Add(a, v(u(b))+8)) = n
	c = l2
	e = n
	d = n
h:
	if c != l3 {
		goto i
	}
	if e == 0 {
		goto j
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ar
	s = 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = H
k:
	ap = Fn30458(m, b+28)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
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
	am = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn30458(m, b+28)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aw)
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
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn30775(m, l1, b+8, ac+-1, l5, b+48, b+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	af = *I(p.Add(a, v(u(b))+28))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, b+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if u(ah) < 2 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, r, b+28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = K
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = as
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
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, v(u(b))+8)) = au
m:
	x = 1
	k = e + x
	l = x
b:
	av = *J(p.Add(a, v(u(b))+48))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = X
	*J(p.Add(a, u(l4))) = av
	c = c + 160
	e = k
	d = l
	goto h
g:
	f = c + 32
	o = d & 1
	q = 0
	if o == q {
		g = q
		goto c
	}
	O = *I(p.Add(a, v(u(c))+16))
	if 3 < u(O+-3) {
		g = q
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch P + -1 {
	case 0:
		goto n
	default:
	case 2:
		g = 1
		goto c
	}
	g = 0
c:
	if g&1 == 0 {
		goto o
	}
	y = e + -1
	if y != 0 {
		k = y
		l = d
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn30772(m, b+28, l1, b+8, R, c, f, l5, b+63, b+48|4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	l = 0
	goto b
o:
	if o != 0 {
		h = 0
		goto d
	}
	z = 1
	T = *I(p.Add(a, v(u(c))+16))
	switch T {
	case 0, 2:
		h = z
		goto d
	default:
	case 3, 4:
		goto p
	}
q:
	h = 0
d:
	if h&1 == 0 {
		goto r
	}
	Fn41172(m, c, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = e
	l = d
	goto b
n:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))))
	g = Q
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
	k = e
	l = D
	goto b
y:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))))
	h = V ^ 1
	goto d
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch U + -1 {
	case 0:
		goto y
	default:
		goto q
	case 2:
		h = z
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
func Fn42427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, e, Z, aa, ab, ac, ad, q, H, ae, t, af, r, K, ag, ah i
	var s, L, ai, w, aj, ak, al, am, an i
	var f, ao, x, y, ap, aq, ar, as, h, z, N, O, A, at, au, k d
	var b, av, B, C, aw, ax, ay, az, g, aA, E, F, aB, aC, aD, aE d
	var c, R, aF, P, l, G, aG, aH, aI, aJ, aK, aL, n, o, S, aM d
	var aN, aO, T, aP, U, V, aQ, Q, W d
	var aR, X j
	_, _ = am, an
	Y = m.G0
	e = Y - 48
	m.G0 = e
	Z = base.AtomicLoad32_8u(m, i(0), i(18374576))
	if Z&1 != 0 {
		goto g
	}
	aa = Fn8947(m, 18374576)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if aa == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374568, 8))) = 4609753056924675352
	Fn8949(m, 18374576)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
g:
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ad = m.G0
	q = ad - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto i
	}
	if u(H) < 1045430272 {
		h = f
		goto a
	}
	ao = Fn11985(m, f, d(0), 0)
	a = m.M
	h = ao
a:
	m.G0 = q + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = h
	z = *D(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	if base.F64_ge(N, d(1e-07)) == 0 {
		goto j
	}
	O = d(1)
	A = base.F64_mul(N, z)
	at = Fn9283(m, base.F64_div(base.F64_sub(O, A), base.F64_add(A, O)))
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	k = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), N), at), base.F64_div(z, base.F64_sub(O, base.F64_mul(A, A)))), au)
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	af = m.G0
	r = af - 16
	m.G0 = r
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto l
	}
	if u(K) < 1045430272 {
		g = b
		goto b
	}
	av = Fn11985(m, b, d(0), 0)
	a = m.M
	g = av
b:
	m.G0 = r + 16
	ah = m.G0
	s = ah - 16
	m.G0 = s
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto m
	}
	if u(L) < 1044816030 {
		c = d(1)
		goto c
	}
	aA = Fn11982(m, b, d(0))
	a = m.M
	c = aA
c:
	m.G0 = s + 16
	R = d(0)
	if t&-2 != 2 {
		l = R
		G = R
		goto n
	}
	aF = *D(p.Add(a, v(u(l0))+336))
	P = base.F64_div(k, aF)
	l = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(P, P)))
	G = P
n:
	switch t {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
		n = k
		o = d(0)
	}
e:
	if base.F64_lt(base.F64_abs(o), d(1e-10)) == 0 {
		goto s
	}
	w = Fn41819(m, e+24, -20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	*J(p.Add(a, v(u(e))+16)) = 412316860542
	*I(p.Add(a, v(u(e))+12)) = 581244
	*I(p.Add(a, v(u(e))+8)) = 247699
	Fn41820(m, w, e+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
i:
	if !(u(H) < 2146435072) {
		h = base.F64_sub(f, f)
		goto a
	}
	ae = Fn11984(m, f, q)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	y = *D(p.Add(a, u(q)))
	switch ae & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	ap = Fn11985(m, y, x, 1)
	a = m.M
	h = ap
	goto a
w:
	as = Fn11982(m, y, x)
	a = m.M
	h = base.F64_neg(as)
	goto a
v:
	ar = Fn11985(m, y, x, 1)
	a = m.M
	h = base.F64_neg(ar)
	goto a
u:
	aq = Fn11982(m, y, x)
	a = m.M
	h = aq
	goto a
j:
	k = base.F64_add(z, z)
	goto k
l:
	if !(u(K) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	ag = Fn11984(m, b, r)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	C = *D(p.Add(a, u(r)))
	switch ag & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aw = Fn11985(m, C, B, 1)
	a = m.M
	g = aw
	goto b
z:
	az = Fn11982(m, C, B)
	a = m.M
	g = base.F64_neg(az)
	goto b
y:
	ay = Fn11985(m, C, B, 1)
	a = m.M
	g = base.F64_neg(ay)
	goto b
x:
	ax = Fn11982(m, C, B)
	a = m.M
	g = ax
	goto b
m:
	if !(u(L) < 2146435072) {
		c = base.F64_sub(b, b)
		goto c
	}
	ai = Fn11984(m, b, s)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	F = *D(p.Add(a, u(s)))
	switch ai & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aB = Fn11982(m, F, E)
	a = m.M
	c = aB
	goto c
C:
	aE = Fn11985(m, F, E, 1)
	a = m.M
	c = aE
	goto c
B:
	aD = Fn11982(m, F, E)
	a = m.M
	c = base.F64_neg(aD)
	goto c
A:
	aC = Fn11985(m, F, E, 1)
	a = m.M
	c = base.F64_neg(aC)
	goto c
p:
	aK = *D(p.Add(a, v(u(l0))+336))
	aL = *D(p.Add(a, base.MemoryEA(m, 0, 18374568, 8)))
	n = base.F64_add(k, aK)
	o = base.F64_sub(f, aL)
	goto e
o:
	aI = *D(p.Add(a, v(u(l0))+336))
	aJ = *D(p.Add(a, base.MemoryEA(m, 0, 18374568, 8)))
	n = base.F64_sub(aI, k)
	o = base.F64_add(f, aJ)
	goto e
q:
	n = k
	o = base.F64_add(base.F64_mul(l, c), d(1))
	goto e
r:
	aG = *D(p.Add(a, v(u(l0))+304))
	aH = *D(p.Add(a, v(u(l0))+296))
	n = k
	o = base.F64_add(base.F64_mul(base.F64_mul(l, aG), c), base.F64_add(base.F64_mul(aH, G), d(1)))
	goto e
s:
	switch t {
	case 0, 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
	}
f:
	m.G0 = e + 48
	return
t:
	al = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	am = Fn8971(m, w+8)
	a = m.M
	an = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto d
D:
	if base.F64_ge(n, d(0)) == 0 {
		goto G
	}
	Q = base.F64_sqrt(n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, Q)
	if t == 1 {
		goto H
	}
	W = base.F64_neg(Q)
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(c, W)
	goto f
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = U
	aQ = *D(p.Add(a, v(u(l0))+312))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, base.F64_mul(l, base.F64_mul(V, aQ)))
	goto f
E:
	T = base.F64_sqrt(base.F64_div(d(2), base.F64_add(base.F64_mul(l, c), d(1))))
	aP = *D(p.Add(a, v(u(l0))+320))
	U = base.F64_mul(base.F64_mul(G, T), aP)
	V = T
	goto h
F:
	S = base.F64_sqrt(base.F64_div(d(2), o))
	aM = *D(p.Add(a, v(u(l0))+320))
	aN = *D(p.Add(a, v(u(l0))+304))
	aO = *D(p.Add(a, v(u(l0))+296))
	U = base.F64_mul(base.F64_mul(S, aM), base.F64_sub(base.F64_mul(aN, G), base.F64_mul(base.F64_mul(l, aO), c)))
	V = S
	goto h
G:
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = X
	goto f
H:
	W = Q
	goto I
}
func Fn43238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, N, O, k, s, P, t, w, Q, x, R, S, y, T, d i
	var U, h, V, W, X, Y, Z, aa, ab, ac, ad, ae, e, f, af, j i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, g, l, n, o, z, A i
	var aq, C, D, ar, as, at, E, au, av, F, G, H, aw, ax, ay, J i
	var az, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, K, aK, aL, aM i
	var aN, L, aO, aP i
	_, _, _, _ = U, af, aA, aP
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto n
	}
	k = 1
o:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 100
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
	Fn43251(m, l0, l1, l2, l3, l4, l5, l6, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if S != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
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
	Fn29393(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto h
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))) = b(C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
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
	Q = Fn29698(m, t, w, l2+36)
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
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if V != W {
		e = h
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if X != Y {
		e = h
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if Z == aa {
		goto z
	}
	ab = Fn29699(m, l2+120)
	a = m.M
	if ab == 0 {
		e = h
		goto d
	}
	ac = *I(p.Add(a, v(u(d))+112))
	ad = *I(p.Add(a, v(u(l2))+112))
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
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if ag != ah {
		g = j
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ai != aj {
		g = j
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ak == al {
		goto A
	}
	am = Fn29699(m, l2+120)
	a = m.M
	if am == 0 {
		g = j
		goto e
	}
	an = *I(p.Add(a, v(u(f))+112))
	ao = *I(p.Add(a, v(u(l2))+112))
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
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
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
	aw = *I(p.Add(a, v(u(l2))+96))
	ax = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, v(u(l0))+12))
	J = Fn29701(m, ax, ay, l2+36)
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
	aD = *I(p.Add(a, v(u(l2))+152))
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
	aI = *I(p.Add(a, v(u(l2))+152))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	K = base.B2i32(u(aI+-1) < 2) & aJ
	if K != 0 {
		goto g
	}
	aK = *I(p.Add(a, v(u(l2))+88))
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
	aO = *I(p.Add(a, v(u(l2))+152))
	if aO == 1 {
		goto a
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	goto a
}
func Fn44977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) int32 {
	a := m.M
	var ae, c, w, af, f, ag, ah, x, ai, aj, g, ak, al, h, K, L i
	var am, an, ao, N, O, P, y, ap, aq, Q, z, e, ar, R, l, as i
	var n, S, at, o, au, T, av, V, aw, ax, ay, W, A, az, X, aA i
	var aB, aC, aD, q, aE, Y, aF, Z, aG, aH, aI, aJ, aK, aL, aM, C i
	var D, aN, aO, E, aP, aQ, aa, aR, aS, F, aT, r, aU, aV, aW, aX i
	var aY i
	var G, aZ, a0, a1, H, s, ab, a2, a3, ac, ad, a4, t, a5 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ah, al, ao, ap, as, au, aB, aE, aL, aS, aU, aX
	ae = m.G0
	c = ae - 2512
	m.G0 = c
	if base.F64_gt(l3, d(0)) == 0 {
		goto f
	}
	w = c + 2496
	G = base.I64_trunc_sat_f64_u(base.F64_mul(l3, d(1e+09)))
	af = m.G0
	f = af - 16
	m.G0 = f
	if G != -2 {
		goto g
	}
	ag = 0
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2504)), 0, 8))) = aZ
	a0 = *J(p.Add(a, k[28]))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = a0
h:
	m.G0 = f + 16
f:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2448)), 0, 8))) = t
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2484)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2428, 4))) = x
	*I(p.Add(a, v(u(c))+2400)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2440, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2488, 8))) = t
	*J(p.Add(a, v(u(c))+2476)) = t
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	*I(p.Add(a, v(u(c))+2432)) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+2436)) = aj
	g = c + 2400
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ak == 0 {
		goto i
	}
	al = Fn9546(m, c+2404)
	a = m.M
i:
	h = c + 16
	K = 99
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = h + 8
	L = K + -1
	if L != 0 {
		h = h + 24
		K = L
		goto j
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2376)), 16, 4))) = am
	*I(p.Add(a, v(u(g))+76)) = c
	an = *I(p.Add(a, u(g)))
	if an == 0 {
		goto k
	}
	ao = Fn9550(m, c+2404)
	a = m.M
k:
	N = l0 + 40
	if base.F64_gt(l3, d(0)) != 0 {
		goto l
	}
	O = 0
m:
	P = c + 2444
	y = 0
n:
	if y&1 != 0 {
		goto o
	}
	ap = Fn44920(m, c+2400, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = 1
	z = Q
	e = Q
p:
	ar = *I(p.Add(a, v(u(c))+2448))
	R = *I(p.Add(a, v(u(c))+2440))
	if R < 0 {
		goto q
	}
	l = R
r:
	as = base.B2i32(l < e)
	if l < e {
		r = z
		goto b
	}
	n = e << 2
	S = z
s:
	at = *I(p.Add(a, v(u(c))+2448))
	o = *I(p.Add(a, v(u(c))+2440))
	au = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	T = o
u:
	if T < e {
		goto c
	}
	av = *I(p.Add(a, v(u(c))+2444))
	if o < 0 {
		goto v
	}
	V = P
w:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(V+n+-4)), 0, 4)))
	if aw == 0 {
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ay = *I(p.Add(a, v(u(l0))+36))
	if ay < 0 {
		goto x
	}
	W = N
y:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(W+n)), 0, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if az&15 != 0 {
		goto z
	}
	X = 0
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(X), base.Ui32(i(10))))
	if aA == X {
		goto A
	}
z:
	aB = Fn9547(m, A, 0)
	a = m.M
A:
	Fn44919(m, c+2400, l0+168, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(c))+2448))
	q = *I(p.Add(a, v(u(c))+2440))
	aE = base.B2i32(q < 0)
	if q < 0 {
		goto B
	}
	Y = q
C:
	if Y < e {
		goto d
	}
	aF = *I(p.Add(a, v(u(c))+2444))
	if q < 0 {
		goto D
	}
	Z = P
E:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z+n+-4)), 0, 4)))
	if aG == 0 {
		goto d
	}
	aH = Fn44976(m, l0, l1, e, O, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *I(p.Add(a, k[29]))
	aL = Fn9559(m, aK+4, aJ)
	a = m.M
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if aM == 0 {
		goto F
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if C == 1053 {
		goto e
	}
	if C == 3024 {
		goto e
	}
	if C != 1317 {
		goto G
	}
e:
	D = 0
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	Fn52178(m, aN, D, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = D
b:
	if l < e {
		y = r
		goto n
	}
o:
	aU = Fn44910(m, c+2400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = c + 2512
	return (y ^ -1) & 1
g:
	ah = Fn9092(m, 0, f)
	a = m.M
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	H = 10000000
	s = 100
	ab = base.I64_div_u_s(G, s)
	a2 = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))))
	a3 = base.I64_div_u_s(a2, s)
	ac = a1*H + ab + a3
	ad = base.I64_div_u_s(ac, H)
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = ad
	a4 = (ac-ad*H)*s + (G - ab*s)
	*U(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = u(a4)
	goto h
a:
	aW = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn44910(m, c+2400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto H
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
H:
	return 0
l:
	O = c + 2496
	goto m
G:
	F = 0
	Fn52178(m, 1317, F, F)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = F
	goto b
q:
	l = ar
	goto r
c:
	z = S
	e = e + 1
	goto p
I:
	aP = *I(p.Add(a, v(u(l0))+40))
	aQ = *I(p.Add(a, v(u(l0))+36))
	if aQ < 0 {
		goto J
	}
	aa = N
K:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa+n)), 0, 4)))
	aS = Fn9550(m, aR)
	a = m.M
	goto c
t:
	T = at
	goto u
v:
	V = av
	goto w
x:
	W = ax
	goto y
d:
	goto I
B:
	Y = aD
	goto C
D:
	Z = aF
	goto E
F:
	E = 0
	if aH == E {
		S = E
		goto s
	}
	r = E
	goto b
J:
	aa = aP
	goto K
}
func Fn45407(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, e, T, U, V, W, h, X, Y, Z, aa, l, E, F, ab, ac i
	var G, n, ad, ae, af, ag, H, c, ah, ai, o, K, aj, q, L, d i
	var N, r, ak, al, am, O, f, an, s, t, ao, ap, w, P, g, Q i
	var x, R, y, aq, z, A, ar, C, D, as, at, au, av, aw, ax, ay i
	var az, aA, aB i
	var aC j
	_, _, _, _ = ab, au, ax, aA
	S = m.G0
	e = S - 32
	m.G0 = e
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if V != 1 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if h == 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i))(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if l == 0 {
		goto i
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1508, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 9708, 4)))
	ab = Fn9563(m, F+4, E)
	a = m.M
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ac)
	G = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if n == 0 {
		H = G
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	m.T0[ae].(func(*base.Module, i))(m, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	ag = *I(p.Add(a, v(u(l0))+12))
	H = ag
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
i:
	c = Fn9626(m, e+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	K = Fn64572(m, ai, 65536, o, o)
	a = m.M
	if K == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 1
l:
	aj = *I(p.Add(a, u(c)))
	q = 0
	L = Fn64572(m, aj, 2, q, q)
	a = m.M
	if L == q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 10415
m:
	d = 36
n:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[30]))), 0, 1))))
	if N == 47 {
		goto e
	}
	if N == 92 {
		goto e
	}
	d = d + -1
	goto n
b:
	m.G0 = e + 32
	return l0
a:
	return 0
o:
	aA = Fn9629(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto a
e:
	r = 0
	if d == 30 {
		goto p
	}
	if d != 16 {
		f = r
		goto d
	}
p:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[31]))), 0, 1))))
	if ak != 112 {
		f = r
		goto d
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[32]))), 0, 1))))
	if al != 108 {
		f = r
		goto d
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[33]))), 0, 1))))
	if am == 95 {
		goto q
	}
	O = 0
r:
	f = O
d:
	if f == 0 {
		goto f
	}
	an = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, an, 512, s, s)
	a = m.M
	if t == s {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = f
	ao = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = ao
f:
	ap = *I(p.Add(a, u(c)))
	w = 0
	P = Fn64572(m, ap, 128, w, w)
	a = m.M
	if P == w {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 102
s:
	g = 36
t:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[30]))), 0, 1))))
	if Q == 47 {
		goto g
	}
	if Q == 92 {
		goto g
	}
	x = -1
	R = g + x
	if R != x {
		g = R
		goto t
	}
	y = x
u:
	aq = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, aq, 64, z, z)
	a = m.M
	if A == z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 35 - y
	*I(p.Add(a, u(A))) = y + 503060
v:
	ar = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, ar, 256, C, C)
	a = m.M
	if D == C {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 10
	*I(p.Add(a, u(D))) = 1466707
w:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = at
	au = Fn9627(m, c, 10415, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto x
	}
	goto o
q:
	O = 305676
	goto r
x:
	aw = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ax = Fn9629(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
g:
	y = g
	goto u
}
func Fn46055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, c, D, E, F, o, h, d, G, H, q, r, K, L, N, O i
	var e, f, P, Q, R, S, T, U, V, W, X, s, k, l, t, Y i
	var w, x, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, g, z, A i
	var aj, ak, al, am, an, ao, ap, aq, ar, as i
	var n, at j
	C = m.G0
	c = C - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	D = Fn48002(m, l3, l4, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = 1
		goto c
	}
	F = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = o
	h = o
d:
	if h == 0 {
		goto e
	}
	d = Fn52206(m, 128, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	*J(p.Add(a, v(u(d))+8)) = -1
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = w
	*J(p.Add(a, v(u(d))+36)) = 4294967297
	*I(p.Add(a, v(u(d))+32)) = 11068540
	*I(p.Add(a, u(d))) = 11068320
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = 0
	x = 48
	base.MemoryFill(m, d+x, i(0), x)
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 8))) = n
	*I(p.Add(a, v(u(d))+96)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(d+108)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+116)), 0, 8))) = n
g:
	*I(p.Add(a, v(u(c))+4)) = d
	Fn46058(m, l0, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, y, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(c))+12))
	af = Fn47997(m, ae, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
h:
	Fn46056(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = 1
c:
	z = *I(p.Add(a, v(u(c))+12))
	A = 0
	*I(p.Add(a, v(u(c))+12)) = A
	if z == A {
		goto j
	}
	aj = Fn47998(m, z)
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
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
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
	Fn46049(m, c+12, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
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
	q = *I(p.Add(a, v(u(c))+12))
	r = 0
	*I(p.Add(a, v(u(c))+12)) = r
	if q == r {
		goto m
	}
	K = Fn47998(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9018(m, K, 12)
	a = m.M
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, u(l0)))
	e = O
n:
	if e == N {
		goto o
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, f, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto p
	}
	T = *I(p.Add(a, u(f)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		e = e + 4
		goto n
	}
p:
	Fn46056(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = 0
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	if l == k {
		goto q
	}
	t = 62 - base.I32_clz((l-k)>>2)<<1
r:
	Fn46057(m, k, l, t, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = s
	goto c
q:
	t = s
	goto r
i:
	ai = *I(p.Add(a, v(u(c))+8))
	h = ai
	goto d
	goto b
}
func Fn46131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, c, C, D, E, q, k, d, F, G, r, s, H, K, L, N i
	var f, g, O, P, Q, R, S, T, U, V, W, t, l, n, w, X i
	var Y, o, Z, x, aa, ab, ac, ad, ae, af, ag, ah, ai, h, y, z i
	var aj, ak, al, am, an, ao, ap, aq, ar, as i
	var e, at j
	A = m.G0
	c = A - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	C = Fn48002(m, l3, l4, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		h = 1
		goto c
	}
	E = *I(p.Add(a, v(u(c))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = q
	k = q
d:
	if k == 0 {
		goto e
	}
	d = Fn52206(m, 96, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	*J(p.Add(a, v(u(d))+8)) = -1
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(Y)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 8))) = e
	*I(p.Add(a, v(u(d))+36)) = 2
	*I(p.Add(a, v(u(d))+32)) = 11061292
	*I(p.Add(a, u(d))) = 11061100
	*J(p.Add(a, v(u(d))+40)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = l1
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+76)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 1))) = b(o)
g:
	*I(p.Add(a, v(u(c))+4)) = d
	Fn46134(m, l0, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(c))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, x, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(c))+12))
	af = Fn47997(m, ae, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
h:
	Fn46132(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 1
c:
	y = *I(p.Add(a, v(u(c))+12))
	z = 0
	*I(p.Add(a, v(u(c))+12)) = z
	if y == z {
		goto j
	}
	aj = Fn47998(m, y)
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
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	m.T0[am].(func(*base.Module, i))(m, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
k:
	m.G0 = c + 16
	return h
a:
	ao = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+12, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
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
	r = *I(p.Add(a, v(u(c))+12))
	s = 0
	*I(p.Add(a, v(u(c))+12)) = s
	if r == s {
		goto m
	}
	H = Fn47998(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9018(m, H, 12)
	a = m.M
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = *I(p.Add(a, u(l0)))
	f = N
n:
	if f == L {
		goto o
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, g, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto p
	}
	S = *I(p.Add(a, u(g)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		f = f + 4
		goto n
	}
p:
	Fn46132(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 1
	goto c
f:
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
o:
	t = 0
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	if n == l {
		goto q
	}
	w = 62 - base.I32_clz((n-l)>>2)<<1
r:
	Fn46133(m, l, n, w, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = t
	goto c
q:
	w = t
	goto r
i:
	ai = *I(p.Add(a, v(u(c))+8))
	k = ai
	goto d
	goto b
}
func Fn46339(m *base.Module, l0 int32) int32 {
	b := m.M
	var A, d, c, C, D, f, t, E, g, w, F, h, x, e, y, l i
	var z, n, G, o, q, H, r, s, K, L, N, O, P, Q, R, a i
	var S j
	_, _, _ = K, O, Q
	A = m.G0
	d = A - 32
	m.G0 = d
	switch l0 {
	case 0:
		a = 1
		goto a
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto c
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	default:
	}
	switch l0 + -243 {
	case 0, 1:
		goto c
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	default:
	}
	c = Fn9626(m, d+16)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = 0
	t = Fn64572(m, D, 65536, f, f)
	b = m.M
	if t == f {
		goto H
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8))) = 1
H:
	E = *I(p.Add(b, u(c)))
	g = 0
	w = Fn64572(m, E, 2, g, g)
	b = m.M
	if w == g {
		goto I
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(w)), 0, 8))) = 10004
I:
	F = *I(p.Add(b, u(c)))
	h = 0
	x = Fn64572(m, F, 128, h, h)
	b = m.M
	if x == h {
		goto J
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 8))) = 226
J:
	e = 31
K:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(e+i(k[34]))), 0, 1))))
	if y == 47 {
		goto d
	}
	if y == 92 {
		goto d
	}
	l = -1
	z = e + l
	if z != l {
		e = z
		goto K
	}
	n = l
L:
	G = *I(p.Add(b, u(c)))
	o = 0
	q = Fn64572(m, G, 64, o, o)
	b = m.M
	if q == o {
		goto M
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4))) = 30 - n
	*I(p.Add(b, u(q))) = n + 515254
M:
	H = *I(p.Add(b, u(c)))
	r = 0
	s = Fn64572(m, H, 256, r, r)
	b = m.M
	if s == r {
		goto N
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4))) = 18
	*I(p.Add(b, u(s))) = 389845
N:
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = 1274085
	K = Fn9627(m, c, 10004, d)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto O
	}
	Q = Fn9629(m, c)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	a = 4
a:
	m.G0 = d + 32
	return a
e:
	a = 2
	goto a
w:
	a = 31
	goto a
G:
	a = 30
	goto a
F:
	a = 29
	goto a
E:
	a = 28
	goto a
D:
	a = 27
	goto a
C:
	a = 26
	goto a
B:
	a = 25
	goto a
A:
	a = 24
	goto a
z:
	a = 23
	goto a
y:
	a = 22
	goto a
x:
	a = 21
	goto a
v:
	a = 20
	goto a
u:
	a = 19
	goto a
t:
	a = 18
	goto a
s:
	a = 17
	goto a
r:
	a = 16
	goto a
q:
	a = 15
	goto a
p:
	a = 14
	goto a
o:
	a = 13
	goto a
n:
	a = 12
	goto a
m:
	a = 11
	goto a
l:
	a = 10
	goto a
k:
	a = 9
	goto a
j:
	a = 8
	goto a
c:
	a = 7
	goto a
i:
	a = 6
	goto a
h:
	a = 5
	goto a
f:
	a = 3
	goto a
b:
	return 0
d:
	n = e
	goto L
O:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	O = Fn9629(m, c)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
}
func Fn51978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, A, c, C, r, s, t, d, D, E, F, G, K, L, N, e i
	var O, w, P, g, Q, x, R, k, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, y, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, n, aw, ax, ay, o i
	var z, f, az, aA, aB, aC, aD j
	q = 0
	A = m.G0
	c = A - 240
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = q
	z = 0
	*J(p.Add(a, v(u(c))+96)) = z
	*J(p.Add(a, v(u(c))+32)) = z
	base.MemoryFill(m, c+44, i(0), i(49))
	base.MemoryFill(m, c+112, i(0), i(60))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = f
	C = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 2))) = h(C)
	r = 212
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = f
	*I(p.Add(a, v(u(c))+172)) = c + 168
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 252, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, d, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		o = s
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 300, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, d, c+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = Fn46437(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+12))
	P = Fn9478(m, w)
	a = m.M
	g = Fn18321(m, c+20, w, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+20))
	R = Fn9478(m, x)
	a = m.M
	k = Fn18321(m, c+8, x, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 360, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 172, 4)))
	Fn51979(m, l0, e, g, k, d+48, base.I64_extend_i32_u(W), base.I32_wrap_i64(j(v(az&16777216)>>24)), base.B2i32(Y != 0))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ag {
		goto f
	}
	ah = *I(p.Add(a, u(k)))
	Fn9058(m, ah)
	a = m.M
f:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ai {
		goto g
	}
	aj = *I(p.Add(a, u(g)))
	Fn9058(m, aj)
	a = m.M
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4)))
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(l))+1764)) = am
	an = Fn47919(m, l, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l))+1764)) = y
	if an == 0 {
		n = al
		goto i
	}
	aq = Fn51980(m, l0, 418209)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	n = aq
i:
	if e == 0 {
		o = n
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	m.T0[ax].(func(*base.Module, i))(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = n
c:
	m.G0 = c + 240
	return o
a:
	return 0
b:
	as = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	m.T0[au].(func(*base.Module, i))(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
d:
	ad = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, u(g)))
	Fn9058(m, af)
	a = m.M
k:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
e:
	aa = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ab {
		goto l
	}
	ac = *I(p.Add(a, u(k)))
	Fn9058(m, ac)
	a = m.M
l:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto d
h:
	ap = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4))) = y
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
}
func Fn52781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, e, c, x, U, g, V, y, z, l, n, W, s, X, A, o i
	var d, Y, C, Z, aa, D, E, G, ab, ac, h, ad, k, q, H, K i
	var t, ae, L, r, N, af, w, ag, O, ah, P, Q i
	var ai, aj j
	var R, S f
	T = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	d = Fn9012(m, 20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	C = 0
	*I(p.Add(a, u(d))) = C
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ai
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = Z
	R = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aa = *I(p.Add(a, v(u(l1))+12))
	S = base.F32_convert_i32_u(aa + 1)
	if c == C {
		goto i
	}
	if base.F32_lt(base.F32_mul(R, base.F32_convert_i32_u(c)), S) == 0 {
		k = c
		q = o
		goto b
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(S, R)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn53248(m, l1, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto m
	}
	k = h
	q = (h + -1) & e
b:
	H = *I(p.Add(a, u(l1)))
	K = H + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if t != 0 {
		goto n
	}
	ae = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = ae
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(K))) = l1 + 8
	L = *I(p.Add(a, u(d)))
	if L == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = k + -1
	if k&N != 0 {
		goto o
	}
	w = r & N
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+w<<2)), 0, 4))) = d
d:
	O = 1
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ah + O
	P = d
	Q = O
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = P
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto q
	}
	g = (c + -1) & e
f:
	V = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	l = z
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto s
	}
	if 1 < u(x) {
		goto t
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
u:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto r
	}
	o = g
	goto a
q:
	if u(e) < u(c) {
		g = e
		goto f
	}
	U = base.I32_rem_u_s(e, c&255)
	g = U
	goto f
s:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	if X != e {
		goto u
	}
	P = l
	Q = 0
	goto p
t:
	if u(n) < u(c) {
		s = n
		goto g
	}
	W = base.I32_rem_u_s(n, c)
	s = W
	goto g
c:
	return
l:
	ac = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = T
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
j:
	G = D
	goto k
m:
	if !(u(h) <= u(e)) {
		k = h
		q = e
		goto b
	}
	ad = base.I32_rem_u_s(e, h)
	k = h
	q = ad
	goto b
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(d))) = ag
	*I(p.Add(a, u(t))) = d
	goto d
o:
	if u(r) < u(k) {
		w = r
		goto e
	}
	af = base.I32_rem_u_s(r, k)
	w = af
	goto e
}
func Fn54077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, w, c, x, d, y, z, A, C, D, E, F, G, H, K, l i
	var L, N, n, e, O, P, Q, o, f, R, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, q, ah, r, s, ai, g, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var t, az, aA, aB, aC j
	_ = ah
	h = 0
	w = m.G0
	c = w - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = h
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = h
	*J(p.Add(a, v(u(c))+32)) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = Fn9646(m, c+20, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn54115(m, d, c+48, c+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(d)))
	H = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	K = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	L = *I(p.Add(a, v(u(c))+48))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if N < K {
		goto f
	}
	n = c + 48
g:
	e = Fn11138(m, c+20, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+32))
	Q = i(*S(p.Add(a, v(u(c))+43)))
	if Q < 0 {
		goto h
	}
	o = c + 32
i:
	f = Fn11138(m, c+8, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, l, e, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto j
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, u(f)))
	Fn9058(m, ae)
	a = m.M
k:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < af {
		goto l
	}
	ag = *I(p.Add(a, u(e)))
	Fn9058(m, ag)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 1))) = b(q)
	ah = 0
	r = *I(p.Add(a, k[35]))
	*J(p.Add(a, v(u(l0))+8)) = base.I64_extend_i32_u(r)
	*I(p.Add(a, k[35])) = r + q
b:
	ak = Fn54078(m, l0, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	at = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < at {
		goto n
	}
	au = *I(p.Add(a, v(u(c))+32))
	av = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, au, av&2147483647)
	a = m.M
n:
	aw = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aw {
		goto o
	}
	ax = *I(p.Add(a, v(u(c))+48))
	ay = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
o:
	m.G0 = c + 64
	return ak
a:
	am = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < an {
		goto p
	}
	ao = *I(p.Add(a, v(u(c))+32))
	ap = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
p:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aq {
		goto q
	}
	ar = *I(p.Add(a, v(u(c))+48))
	as = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ar, as&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	return 0
d:
	A = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto r
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
f:
	n = L
	goto g
c:
	aa = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ab {
		goto s
	}
	ac = *I(p.Add(a, u(e)))
	Fn9058(m, ac)
	a = m.M
s:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
h:
	o = P
	goto i
j:
	X = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto t
	}
	Z = *I(p.Add(a, u(f)))
	Fn9058(m, Z)
	a = m.M
t:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto c
m:
	s = l0 + 8
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if ai&128 != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967295
		goto b
	}
	g = 0
	Fn54887(m, s, g, g, l0, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, d, P, Q, R, T, U, V, W, X, Y, Z, e, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, q, aj, h, r, s, z, A, ak, C i
	var al, am, D, t, an, l, n, w, E, F, ao, x, G, ap, H, J i
	var y, aq, ar, as, at, K, L, au, av, aw, f, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, N, g, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var o i
	var aQ, aR, aS, aT j
	_, _ = ab, aI
	O = m.G0
	c = O - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	if l1 != -1 {
		q = l1
		goto h
	}
	d = Fn11138(m, c+16, 459957)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	T = m.T0[R].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto j
	}
	Z = *I(p.Add(a, u(d)))
	Fn9058(m, Z)
	a = m.M
j:
	if T == 0 {
		o = 6
		goto b
	}
	e = Fn11138(m, c+16, 459957)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn46405(m, l0, e, c+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, u(e)))
	Fn9058(m, ah)
	a = m.M
l:
	ai = *I(p.Add(a, v(u(c))+28))
	q = ai
h:
	if u(q+50800016) < 50800000 {
		goto m
	}
	aj = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if h == aj {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	s = *I(p.Add(a, u(h)))
	if r != s {
		goto n
	}
	C = 0
o:
	if C == 0 {
		goto c
	}
m:
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	Fn52827(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *I(p.Add(a, k[36]))
	t = *I(p.Add(a, v(u(c))+28))
	if 50799999 < u(t+50800016) {
		l = t
		goto p
	}
	an = base.I32_rem_u_s(-17-t, i(127))
	l = an + 1
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if n == w {
		goto d
	}
	E = l + -1
	if u((w-n)>>2) <= u(E) {
		goto q
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+E<<2)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if ao == l {
		J = F
		goto e
	}
q:
	x = n
r:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if ap == l {
		J = G
		goto e
	}
	H = x + 4
	if H == w {
		goto d
	}
	x = H
	goto r
b:
	m.G0 = c + 32
	return o
i:
	V = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto s
	}
	X = *I(p.Add(a, u(d)))
	Fn9058(m, X)
	a = m.M
s:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
a:
	return 0
k:
	ad = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto t
	}
	af = *I(p.Add(a, u(e)))
	Fn9058(m, af)
	a = m.M
t:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
c:
	aw = 0
	*B(p.Add(a, v(u(c))+15)) = b(aw)
	f = Fn11138(m, c+16, 443252)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto u
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aF {
		goto v
	}
	aG = *I(p.Add(a, u(f)))
	Fn9058(m, aG)
	a = m.M
v:
	N = 0
	if aA == N {
		o = N
		goto b
	}
	g = Fn11138(m, c+16, 443252)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn46402(m, l0, g, c+15)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto w
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aN {
		goto x
	}
	aO = *I(p.Add(a, u(g)))
	Fn9058(m, aO)
	a = m.M
x:
	aP = i(*B(p.Add(a, v(u(c))+15)))
	o = aP
	goto b
n:
	z = Fn9494(m, s, q, (r-s)>>2)
	a = m.M
	if z != 0 {
		goto y
	}
	A = r
z:
	ak = *I(p.Add(a, v(u(h))+4))
	C = base.B2i32(A != ak)
	goto o
y:
	A = z
	goto z
f:
	au = *I(p.Add(a, k[36]))
	Fn52836(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = L
	goto b
g:
	aq = Fn53145(m, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		L = 3
		goto f
	}
	as = Fn52829(m, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto A
	}
	K = 4
B:
	L = K
	goto f
d:
	y = 0
	goto g
e:
	y = J
	goto g
A:
	K = 5
	goto B
u:
	aC = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aD {
		goto C
	}
	aE = *I(p.Add(a, u(f)))
	Fn9058(m, aE)
	a = m.M
C:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
w:
	aK = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aL {
		goto D
	}
	aM = *I(p.Add(a, u(g)))
	Fn9058(m, aM)
	a = m.M
D:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, P, b, D, Q, E, c, q, g, R, S, h, j, F, T, U i
	var r, V, s, W, t, X, Y, Z, aa, k, d, e, ab, ac, ad, ae i
	var af, ag, G, w, l, H, ah, ai, J, aj, K, x, ak, al, L, am i
	var n, f, an, ao, N, y, ap, z, aq, ar, A, O, as, at, au, av i
	var o, aw, B, ax, ay, az i
	_ = ak
	C = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4))) = l2
	*I(p.Add(a, v(u(D))+12)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = C
	Q = *I(p.Add(a, u(l0)))
	if Q != 0 {
		B = C
		goto b
	}
	E = 0
	c = E
	q = E
f:
	g = *I(p.Add(a, v(u(l0))+28))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if R == 0 {
		B = c
		goto b
	}
	S = *I(p.Add(a, v(u(g))+4))
	if S != 0 {
		w = g
		l = q
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, v(u(l0))+20))
	if j != 0 {
		goto g
	}
	k = h
	d = g
	e = 0
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if u(e) < u(ab) {
		goto i
	}
	w = d
	l = 4
d:
	H = Fn66532(m, w, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = H
	switch H + 5 {
	case 0:
		goto j
	default:
	case 5:
		goto k
	case 6:
		goto l
	}
	Fn58989(m, 0, 504776, 634)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 470030, 501720, 148)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 470030, 501720, 148)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn54527(m, 124286, b+8, 1021275, 1418893, b+4, 504776, 585)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return B & 1
p:
	B = o
	goto b
g:
	*I(p.Add(a, v(u(b))+8)) = j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = F
	if u(F) <= u(j) {
		goto o
	}
	T = *I(p.Add(a, v(u(h))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	r = j + -1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+U*r)), 0, 4)))
	Fn9058(m, V)
	a = m.M
	s = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if u(W) <= u(r) {
		goto n
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if t == 0 {
		goto q
	}
	X = *I(p.Add(a, v(u(s))+4))
	base.MemoryCopy(m, X+t*r, b+12, t)
q:
	Y = *I(p.Add(a, v(u(l0))+28))
	Z = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, v(u(l0))+20))
	k = Z
	d = Y
	e = aa
	goto h
i:
	ac = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad*e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+24))
	if u(af) < u(e) {
		G = 336
		goto r
	}
	ag = *I(p.Add(a, v(u(l0))+8))
	G = ag
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = G
	*I(p.Add(a, v(u(l0))+20)) = e + 1
	w = d
	l = q
	goto d
a:
	return 0
c:
	aw = *I(p.Add(a, u(l0)))
	if aw == 0 {
		c = o
		q = l
		goto f
	}
	goto p
k:
	au = *I(p.Add(a, v(u(l0))+28))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	o = base.B2i32(av == 0) | c
	goto c
e:
	ak = Fn66533(m, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if am == 0 {
		o = x
		goto c
	}
	n = L
	f = 0
s:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao*f)), 0, 4)))
	if N == 0 {
		A = n
		goto t
	}
	Fn9058(m, N)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if u(ap) <= u(f) {
		goto m
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if z == 0 {
		goto u
	}
	aq = *I(p.Add(a, v(u(y))+4))
	base.MemoryCopy(m, aq+z*f, b+12, z)
u:
	ar = *I(p.Add(a, v(u(l0))+12))
	A = ar
t:
	O = f + 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if u(O) < u(as) {
		n = A
		f = O
		goto s
	}
	o = x
	goto c
l:
	J = *I(p.Add(a, v(u(l0))+28))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	K = J
	x = base.B2i32(aj == 0) | c
	goto e
j:
	ai = *I(p.Add(a, v(u(l0))+28))
	K = ai
	x = c
	goto e
}
func Fn54787(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, o, h, d, A, e, C, k, D, E, F, G, J, K i
	var L, N, O, P, Q, R, S, f, T, l, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, q, r, g, ae, n, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, s, t, aq, c, ar, w, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, x i
	var aG, aH, aI j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, G, K, O, U, X, Z, ac, af, ai, ak, an, as, au, aw, ay
	_, _, _ = aA, aC, aE
	y = m.G0
	b = y - 176
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	z = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	h = 0
	d = Fn54127(m, o, b+12, l0, h, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	e = Fn52838(m, b+16, 1, 12306)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	k = e + 4
	D = Fn9639(m, k, 1524745, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = Fn9478(m, l0)
	a = m.M
	G = Fn9639(m, k, l0, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = Fn9639(m, k, 1117928, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	aE = Fn59015(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	x = 0
i:
	m.G0 = b + 176
	return x
h:
	Fn54131(m, d, o, b+12, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	S = Fn9471(m, R, 372189)
	a = m.M
	if S == 0 {
		goto j
	}
	f = Fn52838(m, b+16, 1, 12307)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	l = f + 4
	U = Fn9639(m, l, 1524705, 39)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	W = Fn9478(m, l0)
	a = m.M
	X = Fn9639(m, l, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	Z = Fn9639(m, l, 1405447, 44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	aC = Fn59015(m, f)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	return 0
c:
	N = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn59015(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
j:
	q = *I(p.Add(a, v(u(d))+64))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))))
	if r == 1 {
		goto f
	}
	if r == 12 {
		goto f
	}
	g = Fn52838(m, b+16, 1, 12308)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	n = g + 4
	af = Fn9639(m, n, 1524665, 39)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	ah = Fn9478(m, l0)
	a = m.M
	ai = Fn9639(m, n, l0, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	ak = Fn9639(m, n, 390895, 42)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	aA = Fn59015(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
d:
	ab = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn59015(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
f:
	ap = i(*H(p.Add(a, v(u(q))+6)))
	s = ap & 32767
	t = Fn52007(m, s, 16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if t != 0 {
		x = t
		goto i
	}
	c = Fn52838(m, b+16, 1, 12286)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 295
	*I(p.Add(a, v(u(c))+152)) = 505868
	*I(p.Add(a, u(c))) = 11200404
	w = c + 4
	as = Fn9639(m, w, 1516771, 33)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	au = Fn8119(m, w, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	ay = Fn59017(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn59015(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = b
	aw = Fn59017(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, y, Q, k, z, A, R, S, D, c, T, h, U, l, g i
	var n, E, F, V, W, X, G, Y, H, Z, aa, ab, K, ac, ad, ae i
	var af, ag, L, ah, ai, aj, ak, al, am, an, ao, ap, aq, N, C, ar i
	var O i
	var e, o, q, r, s, t, w, x, f j
	_, _, _, _, _, _ = aa, ad, af, aj, al, ao
	P = m.G0
	d = P - 176
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if Q == 0 {
		O = y
		goto c
	}
	k = d + 12
	z = y
	A = 0
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	T = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = T
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(h)
	U = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = U
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	*B(p.Add(a, v(u(c))+24)) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l
	*B(p.Add(a, v(u(c))+84)) = b(h)
	g = R + S*A
	e = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	o = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	w = 4278190080
	x = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = e<<(uint(o)%64) | e&q<<(uint(r)%64) | (e&s<<(uint(t)%64) | e&w<<(uint(x)%64)) | (j(v(e)>>(uint(x)%64))&w | j(v(e)>>(uint(t)%64))&s | (j(v(e)>>(uint(r)%64))&q | j(v(e)>>(uint(o)%64))))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = f<<(uint(o)%64) | f&q<<(uint(r)%64) | (f&s<<(uint(t)%64) | f&w<<(uint(x)%64)) | (j(v(f)>>(uint(x)%64))&w | j(v(f)>>(uint(t)%64))&s | (j(v(f)>>(uint(r)%64))&q | j(v(f)>>(uint(o)%64))))
	*I(p.Add(a, v(u(c))+20)) = d + 160
	*I(p.Add(a, v(u(c))+80)) = d + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	E = 24
	F = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4))) = n<<(uint(E)%32) | n&F<<(uint(l)%32) | (i(u(n)>>(uint(l)%32))&F | i(u(n)>>(uint(E)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 4
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*I(p.Add(a, v(u(c))+100)) = d + 172
	V = *I(p.Add(a, v(u(g))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = W
	*B(p.Add(a, v(u(c))+124)) = b(h)
	*I(p.Add(a, v(u(c))+120)) = V
	X = *I(p.Add(a, v(u(l0))+12))
	G = Fn55278(m, X, D, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if G == 10 {
		goto e
	}
	H = Fn52838(m, d+8, 1, 12756)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 11150416
	aa = Fn9639(m, k, 1526977, 21)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	ac = Fn9478(m, K)
	a = m.M
	ad = Fn9639(m, k, K, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9639(m, k, 1476435, 38)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = Fn59013(m, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9478(m, L)
	a = m.M
	aj = Fn9639(m, k, L, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9639(m, k, 1475708, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ao = Fn59015(m, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
e:
	aq = *I(p.Add(a, v(u(g))+16))
	Fn9058(m, aq)
	a = m.M
	*I(p.Add(a, v(u(g))+16)) = 0
	N = A + 1
	C = *I(p.Add(a, v(u(l1))+12))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if u(N) < u(ar) {
		z = C
		A = N
		goto d
	}
	O = C
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4))) = 0
	m.G0 = d + 176
	return
b:
	return
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55281(m *base.Module, l0 int32) {
	a := m.M
	var N, d, c, k, g, n, o, O, P, Q, q, r, R, S, T, s i
	var V, W, t, X, w, Y, e, x, Z, aa, ab, y, ac, ad, z, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, A, ao, ap, aq, C, ar, as i
	var at, D, l, au, E, av, aw, ax, F, G, ay, K, az, aA, aB, aC i
	var aD, aE, L, aF, aG, aH, aI i
	var f, aJ, aK, aL, aM j
	_, _, _, _, _ = O, R, ar, az, aA
	N = m.G0
	d = N - 48
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = f
	n = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(c))+1084)) = g
	*J(p.Add(a, v(u(c))+1076)) = f
	o = c + 564
	*I(p.Add(a, v(u(c))+548)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = g
	*I(p.Add(a, u(n))) = o
	O = 556
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	Q = P + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(Q))
	*J(p.Add(a, u(c))) = f
	q = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+540)) = g
	*J(p.Add(a, v(u(c))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = g
	r = c + 20
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(q))) = r
	R = 12
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	T = S + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(T))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = f
	*H(p.Add(a, v(u(c))+1088)) = h(g)
	*B(p.Add(a, v(u(c))+1090)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	s = *I(p.Add(a, v(u(l0))+4))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 46, 1))))
	if V&192 != 0 {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 831
	*I(p.Add(a, v(u(d))+40)) = 517310
	aJ = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, v(u(d))+16)) = aJ
	t = s + 472
	Fn58611(m, t, 0, d+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = Fn53755(m, W, 8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 128
d:
	e = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1100, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 14862258, 1))))
	if Z != 1 {
		goto e
	}
	*I(p.Add(a, v(u(e))+1100)) = 2
e:
	if x != 2 {
		z = e
		goto f
	}
	aa = i(*B(p.Add(a, v(u(e))+1090)))
	if aa != 1 {
		goto b
	}
	ab = *I(p.Add(a, v(u(e))+1092))
	Fn57557(m, 18416520, ab)
	a = m.M
	y = 0
	*I(p.Add(a, v(u(e))+1092)) = y
	*B(p.Add(a, v(u(e))+1090)) = b(y)
	ac = *I(p.Add(a, v(u(e))+1100))
	if ac != 2 {
		goto b
	}
	*I(p.Add(a, v(u(e))+1100)) = 0
b:
	*I(p.Add(a, v(u(e))+1100)) = 2
	ad = *I(p.Add(a, v(u(l0))+8))
	z = ad
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 1108, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+24))
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(16), 4)))))
	if ag != 0 {
		goto g
	}
	Fn58989(m, 1082486, 517310, 837)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 48
	return
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = *I(p.Add(a, v(u(l0))+24))
	aK = *J(p.Add(a, v(u(l0))+72))
	aj = *I(p.Add(a, v(u(l0))+8))
	ak = Fn53756(m, 2, ai, aK, 0, 517310, 848, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto j
	}
	am = *I(p.Add(a, v(u(l0))+24))
	K = am
k:
	az = 16
	aA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, K, i(16), 4))), base.Ui32(i(1))))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l0))+96)) = aB + -1
	aC = *I(p.Add(a, v(u(l0))+24))
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aC, i(16), 4)))))
	if aD != 0 {
		goto l
	}
	Fn58989(m, 1082486, 517310, 883)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
j:
	an = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = an
	A = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	*I(p.Add(a, v(u(d))+40)) = ao
	ap = *I(p.Add(a, v(u(A))+20))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	C = i(u(aq)>>1) & 15
	if C != 0 {
		goto m
	}
	aL = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(d))+32)) = aL
n:
	*I(p.Add(a, v(u(d))+28)) = 856
	*I(p.Add(a, v(u(d))+24)) = 517310
	aw = *I(p.Add(a, v(u(l0))+24))
	ax = *I(p.Add(a, v(u(l0))+8))
	aM = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(d))+8)) = aM
	F = 2
	G = Fn53750(m, d+40, d+32, F, aw, F, d+8, ax, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = G
	K = G
	goto k
m:
	*I(p.Add(a, v(u(d))+32)) = i(512) << (uint(C) % 32) & 130048
	ar = 0
	as = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	at = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	D = (as | at<<16) & 131071
	if D != 0 {
		goto o
	}
	l = 147456
p:
	*H(p.Add(a, v(u(d))+36)) = h(l)
	au = i(*B(p.Add(a, v(u(d))+38)))
	E = 16
	av = i(u(au<<(uint(E)%32)&16515072|l) >> (uint(E) % 32))
	*B(p.Add(a, v(u(d))+38)) = b(av)
	goto n
o:
	l = D | 131072
	goto p
l:
	L = *I(p.Add(a, v(u(l0))+36))
	aF = *I(p.Add(a, v(u(l0))+28))
	if u(L) <= u(aF) {
		goto q
	}
	aG = *I(p.Add(a, v(u(l0))+52))
	if u(L) < u(aG) {
		goto h
	}
q:
	Fn58989(m, 248722, 517310, 884)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
i:
	return
}
func Fn55931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, o, h, f, K, L, N, e, O, P, Q, R, S, c, T i
	var V, q, W, X, Y, l, Z, aa, ab, n, ac, ad, ae, af, ag, ah i
	var ai, r, s, aj, t, ak, al, am, w, x, an, y, ao, ap, aq, ar i
	var as, z, A, at, C, au, av, aw, D, E, ax, F, ay, g, az, aA i
	var aB i
	var aC, aD, G j
	_ = X
	H = m.G0
	d = H - 16
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(64), 4)))))
	if u(K) <= 1 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 1))))
	if N&64 == 0 {
		goto h
	}
	e = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	Fn54334(m, O, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(e))+56))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 4)))
	if R != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4))) = 2
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aC
	S = *I(p.Add(a, v(u(l0))+24))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 60, 4)))
	Fn57890(m, c, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	W = *I(p.Add(a, v(u(e))+60))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = e
	*I(p.Add(a, v(u(c))+56)) = e
	X = Fn58447(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 296, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l
	if l == 10 {
		goto k
	}
	Fn57889(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l == 1500 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 1
	aa = Fn55983(m, d+12, q, c, d, base.B2i32(18446744069414584319 < v(aD)))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = 0
	if aa != 0 {
		goto j
	}
	n = *I(p.Add(a, v(u(d))+12))
	if n == 1500 {
		goto c
	}
	if n != 10 {
		g = n
		goto b
	}
k:
	Fn57891(m, c, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = i(*B(p.Add(a, v(u(e))+36)))
	if ad != 1 {
		goto l
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 212, 1))))
	if ae&1 == 0 {
		goto d
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 240, 8)))
	if G == 0 {
		goto d
	}
	*J(p.Add(a, v(u(h))+240)) = G + -1
d:
	af = m.G1
	ag = i(*B(p.Add(a, v(u(h))+84)))
	ah = m.G1
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+504)), 0, 1))))
	if ai != 0 {
		goto e
	}
	r = m.G1
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+504)), 0, 1))) = b(s)
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+512)), 0, 1))))
	if aj&s != 0 {
		goto e
	}
	t = m.G1
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t+512)), 0, 1))) = b(ak)
	al = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t+508)), 0, 4))) = al
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(af+508)), 0, 4)))
	w = am<<4&1008 + 16
	if ag != 1 {
		goto m
	}
	x = w << 2
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 18497532, 4)))
	*I(p.Add(a, v(u(x))+v(k[37]))) = an + 1
	g = 10
b:
	*I(p.Add(a, v(u(f))+216)) = 9359917
	m.G0 = d + 16
	return g
i:
	Fn58989(m, 844613, 512983, 1386)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1470977, 512983, 1383)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1411545, 512983, 1379)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*I(p.Add(a, v(u(f))+296)) = 10
	g = 1500
	goto b
l:
	ap = m.G1
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 1))))
	ar = m.G1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar+504)), 0, 1))))
	if as != 0 {
		goto f
	}
	z = m.G1
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z+504)), 0, 1))) = b(A)
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+512)), 0, 1))))
	if at&A != 0 {
		goto f
	}
	C = m.G1
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C+512)), 0, 1))) = b(au)
	av = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C+508)), 0, 4))) = av
f:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(ap+508)), 0, 4)))
	D = aw<<4&1008 + 16
	if aq != 1 {
		goto n
	}
	E = D << 2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 18493368, 4)))
	*I(p.Add(a, v(u(E))+v(k[38]))) = ax + 1
	g = 10
	goto b
m:
	y = w << 2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 18480876, 4)))
	*I(p.Add(a, v(u(y))+v(k[39]))) = ao + 1
	g = 10
	goto b
n:
	F = D << 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 18476712, 4)))
	*I(p.Add(a, v(u(F))+v(k[40]))) = ay + 1
	g = 10
	goto b
}
func Fn57633(m *base.Module) {
	a := m.M
	var s, t, b, w, n, x, y, z, A, C, D, E, F, o, G, H i
	var J, c, K, L, N, O, P, Q, R, f, S, T, V, g, W, X i
	var Y, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, l, al i
	var am, q, an, ao, ap, h, aq, ar, as, at, au, av, aw, ax, e, ay i
	var az, aA, aB, aC, aD, aE, r, aF, aG i
	var aH, aI, aJ j
	_, _, _, _, _, _, _, _, _, _ = C, E, H, Q, aa, ac, aj, au, aw, aD
	s = 0
	t = m.G0
	b = t - 176
	m.G0 = b
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if w != 0 {
		goto e
	}
	n = 0
	x = *I(p.Add(a, k[41]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = n
	Fn57634(m, b+164, x, n, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn59063(m, b+164)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if c == 0 {
		goto b
	}
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = Fn8033(m, b+164)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
g:
	S = 0
	T = *I(p.Add(a, k[42]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 56, 4)))
	if V == S {
		q = f
		goto h
	}
	g = 1
i:
	W = *I(p.Add(a, k[43]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = f + g + -1
	Fn57634(m, b+164, W, g, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn59063(m, b+164)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if d == 0 {
		goto c
	}
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if ae != 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	m.T0[ag].(func(*base.Module, i))(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = Fn8033(m, b+164)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = g + 1
	al = *I(p.Add(a, k[42]))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 56, 4)))
	if u(l) <= u(am) {
		g = l
		goto i
	}
	q = f + l + -1
h:
	an = 0
	ao = *I(p.Add(a, k[44]))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4)))
	if ap == an {
		goto k
	}
	h = 1
l:
	aq = *I(p.Add(a, k[45]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = q + h + -1
	Fn57634(m, b+164, aq, h, b+160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn59063(m, b+164)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto m
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if e == 0 {
		goto d
	}
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if ay != 0 {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	m.T0[aA].(func(*base.Module, i))(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aD = Fn8033(m, b+164)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	r = h + 1
	aF = *I(p.Add(a, k[44]))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 56, 4)))
	if u(r) <= u(aG) {
		h = r
		goto l
	}
k:
	m.G0 = b + 176
	return
e:
	o = Fn52838(m, b+8, 3, 12953)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	H = Fn59015(m, o)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		f = s
		goto g
	}
a:
	return
f:
	A = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn53173(m, b+168)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8033(m, b+164)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
j:
	Z = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn53173(m, b+168)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn8033(m, b+164)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
m:
	at = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn53173(m, b+168)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn8033(m, b+164)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
}
func Fn57739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, z, b, A, C, D, E, F, G, J, K, e, L, c, N, O i
	var P, Q, R, T, U, h, l, V, W, X, Y, Z, aa, n, o, q i
	var r, ab, ac, ad, ae, af, f, ag, d, ah, ai, aj, ak, al, am, an i
	var s, t, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, w, x, y, aF, aG, aH, aI, aJ, aK i
	var aL, aM j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, Q, T, V, X, ab, ae, ah, ak, am, ao, aq, au, ax, aA, aC
	_ = aH
	g = 0
	z = m.G0
	b = z - 160
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u((g-A)&l0)), 42, 1))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if base.B2i32(C < g) != base.B2i32(D < g) {
		goto d
	}
	E = *I(p.Add(a, k[46]))
	Fn57947(m, E, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	J = *I(p.Add(a, k[47]))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u((G-J)&l0)), 42, 1))))
	if -1 < K {
		goto e
	}
	e = Fn52838(m, b+8, 3, 12688)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	c = e + 4
	N = Fn9639(m, c, 1546632, 9)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	Q = Fn8123(m, c, P&15)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	T = Fn9639(m, c, 1540307, 11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 2))))
	l = 8
	V = Fn8115(m, c, i(u((h<<(uint(l)%32)|i(u(h)>>(uint(l)%32)))&65528)>>3))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = Fn9639(m, c, 1546886, 12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = 0
	aa = *I(p.Add(a, k[47]))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 2))))
	o = 8
	q = (n<<(uint(o)%32) | i(u(n)>>(uint(o)%32))) & 65535
	if q != 0 {
		goto f
	}
	r = Z
g:
	ab = Fn8123(m, c, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	aC = Fn59015(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	aE = 0
	w = *I(p.Add(a, k[47]))
	x = (w + -1) & l0
	y = (aE - w) & l0
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 41, 1))))
	if u(aF<<8|aG) < u(x) {
		goto i
	}
	if u(x) <= 93 {
		goto j
	}
	aH = Fn57943(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.G0 = b + 160
	return
k:
	aA = Fn59015(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
d:
	Fn58989(m, 1417427, 515924, 1528)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	f = Fn52838(m, b+8, 3, 12689)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	d = f + 4
	ah = Fn9639(m, d, 1546632, 9)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	ak = Fn8123(m, d, aj&15)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = Fn9639(m, d, 1540307, 11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 2))))
	t = 8
	ao = Fn8115(m, d, i(u((s<<(uint(t)%32)|i(u(s)>>(uint(t)%32)))&65528)>>3))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = Fn9639(m, d, 1546886, 12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-1)), 0, 1))))
	au = Fn8123(m, d, as<<8|at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	goto k
b:
	ad = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn59015(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
f:
	r = (aa + -1) & (l0 + q)
	goto g
c:
	aw = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn59015(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
j:
	Fn58989(m, 1009880, 501520, 535)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1447301, 501520, 534)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, O, e, z, l, A, P, Q, n, C, R, S, D, d, E, q i
	var F, r, T, V, s, t, c, g, W, X, G, Y, w, Z, aa, ab i
	var h, k, x, H, ac, K, ad, ae, af, ag, L, N, o, ah, ai, y i
	var aj, ak, al, am, an, ao i
	var ap j
	_ = ak
	f = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == f {
		d = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if l == 0 {
		d = f
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if A == 0 {
		d = f
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Q = *I(p.Add(a, v(u(l))+4))
	n = Q
	C = A
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = Fn9471(m, R, l1)
	a = m.M
	if S == 0 {
		goto f
	}
	D = C + -1
	if D == 0 {
		d = f
		goto b
	}
	n = n + P
	C = D
	goto e
g:
	Fn58989(m, 1083641, 511242, 231)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 87324, 511242, 195)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if d == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	ap = j(*U(p.Add(a, v(u(q))+28)))
	if v(base.I64_extend_i32_u(F)+120) <= v(ap) {
		s = q
		t = F
		goto d
	}
	r = Fn59052(m, E, 120)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	c = 0
k:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = g
	*J(p.Add(a, u(c))) = 14
	*I(p.Add(a, v(u(c))+68)) = 93
	W = 1
	*B(p.Add(a, v(u(c))+64)) = b(W)
	*I(p.Add(a, v(u(c))+36)) = g
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	switch X + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 4:
		h = g
		k = 262
		goto c
	case 5:
		goto o
	}
	Fn58989(m, 0, 511242, 239)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto i
f:
	d = n
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + 120
	c = s + t
	goto k
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	s = r
	t = V
	goto d
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	x = i(*B(p.Add(a, v(u(d))+12)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(c))+24)) = H
	ac = i(*B(p.Add(a, v(u(c))+31)))
	K = x | h<<8&16776960 | ac<<24
	*I(p.Add(a, v(u(c))+28)) = K
	if u(x) < 6 {
		goto p
	}
	if 1 < u(x+-12) {
		L = K
		N = g
		goto q
	}
p:
	Fn52803(m, i(u(H)>>16)&32767, e+12, e+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ag = *I(p.Add(a, v(u(c))+28))
	L = ag
	N = (ae*5 + af) << 24 & 520093696
q:
	*I(p.Add(a, v(u(c))+28)) = L&-520093697 | N
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = o
	*J(p.Add(a, v(u(c))+88)) = 0
	*I(p.Add(a, v(u(c))+32)) = o
	*B(p.Add(a, v(u(c))+16)) = b(o)
	ah = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(c))+20)) = ah
	ai = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(c))+12)) = ai
	y = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+104)) = y
	if y == o {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = c
r:
	*I(p.Add(a, v(u(l0))+24)) = c
	aj = *I(p.Add(a, v(u(l0))+20))
	if aj != 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+20)) = c
s:
	ak = 28
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	am = al + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(am))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = c
	*I(p.Add(a, v(u(c))+100)) = l0
	m.G0 = e + 16
	return c
n:
	ab = *I(p.Add(a, v(u(d))+8))
	h = ab
	k = 261
	goto c
o:
	w = *I(p.Add(a, v(u(d))+8))
	if w == 0 {
		goto g
	}
	if 9 <= u(w) {
		goto t
	}
	h = w
	k = 258
	goto c
m:
	G = *I(p.Add(a, v(u(d))+8))
	if G == 0 {
		goto u
	}
	h = G
	k = 260
	goto c
l:
	h = 0
	k = 260
	goto c
u:
	Fn58989(m, 1083641, 511242, 224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 1036522, 511242, 232)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, o, c, d, g, q, Q, R, w, S, T, h, r, x, f i
	var V, y, W, e, X, z, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, s, ak, A, al, am, C, D, an, ao, E, ap, F, G, aq i
	var H, k, l, K, ar, t, L, as, n, at, au i
	var N, O, av, aw, ax, ay, az j
	P = m.G0
	b = P - 432
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(g) < u(q) {
		goto g
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	O = base.I64_extend_i32_u(g - q)
	if v(N) < v(O) {
		goto h
	}
	if g == q {
		goto i
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 1))))
	if Q&1 != 0 {
		goto j
	}
i:
	if g == 0 {
		goto b
	}
	av = base.I64_rem_u_s(base.I64_extend_i32_u(g), N)
	if av != 0 {
		goto b
	}
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	w = Fn58277(m, l0, o, R, O)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w != 10 {
		n = w
		goto c
	}
	if d == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	h = d + T
	r = 0
	x = *I(p.Add(a, v(u(d))+20))
	if x == r {
		e = r
		goto e
	}
	f = x
k:
	if u(h) < u(f) {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if u(f+V) < u(h) {
		goto f
	}
	e = f
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if h == e+X {
		goto d
	}
	z = h - e
	*I(p.Add(a, v(u(e))+40)) = z
	if d == e {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if z != Y {
		goto d
	}
	Fn59057(m, d, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	Fn59059(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+424)) = 0
	*I(p.Add(a, v(u(b))+12)) = 208
	*I(p.Add(a, v(u(b))+8)) = 507991
	*I(p.Add(a, v(u(b))+16)) = 100
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	ac = *I(p.Add(a, v(u(l1))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	aw = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aw
	ae = Fn59087(m, ab, ad, b+16, -1, b, b+424)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ax = j(*U(p.Add(a, u(c))))
	ay = *J(p.Add(a, v(u(l0))+56))
	az = base.I64_rem_u_s(ax, ay)
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	aj = *I(p.Add(a, v(u(l1))+36))
	s = 0
	ak = *I(p.Add(a, v(u(l1))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	al = Fn58339(m, ag+ah*base.I32_wrap_i64(az), ai, aj, s, 1, A, A, ae, s, s, b+428)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		k = 11
		goto l
	}
	C = *I(p.Add(a, v(u(l1))+24))
	D = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, v(u(c))+4))
	if D != an {
		goto m
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	F = ao
n:
	*I(p.Add(a, v(u(c))+8)) = F
	*I(p.Add(a, u(c))) = D + 1
	G = 10
o:
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(236), 4)))))
	if aq == 10 {
		goto p
	}
	H = 11
q:
	k = H
l:
	l = *I(p.Add(a, v(u(b))+424))
	if l == 0 {
		n = k
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Fn59059(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if K == 0 {
		n = k
		goto c
	}
	t = K
r:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn59057(m, l, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if L != 0 {
		t = L
		goto r
	}
	n = k
c:
	m.G0 = b + 432
	return n
h:
	Fn58989(m, 361380, 507991, 179)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 79679, 507991, 178)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
s:
	e = r
	goto e
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, d, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		f = y
		goto k
	}
	goto s
m:
	E = *I(p.Add(a, v(u(c))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if E != ap {
		G = 11
		goto o
	}
	F = E
	goto n
p:
	H = G
	goto q
}
func Fn58845(m *base.Module) {
	a := m.M
	var D, E, b, n, F, o, G, d, H, e, J, K, L, N, O, P i
	var Q, R, S, T, V, W, X, Y, Z, aa, q, r, ab, ac, ad, ae i
	var af, ag, ah, s, t, ai, aj, ak, w, al, am, an, ao, ap, aq, f i
	var c, x, g, y, z, A, ar, as, at, B, au, av, aw, ax, ay, h i
	var l, az, C, aA, aB, aC, aD i
	var aE j
	_, _, _, _, _, _, _ = J, L, O, R, T, ac, af
	D = 0
	E = m.G0
	b = E - 160
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	if n == D {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	o = Fn57912(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	d = Fn52838(m, b+8, 1, 13026)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	e = d + 4
	J = Fn9639(m, e, 1540471, 48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn8123(m, e, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn9639(m, e, 293840, 16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	T = Fn59015(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18516796, 4)))
	Fn58986(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	*I(p.Add(a, k[48])) = Y
	Fn58692(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = 0
	q = *I(p.Add(a, k[49]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 536, 4)))
	if r == aa {
		goto f
	}
	Fn58880(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
g:
	Fn58989(m, 1087230, 505796, 643)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1087273, 505796, 644)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1087451, 505796, 645)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 160
	return
a:
	return
b:
	Q = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn59015(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
f:
	ac = Fn52850(m, q+68)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, k[49]))
	af = Fn52850(m, ae+88)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	s = *I(p.Add(a, k[49]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	if t == ah {
		w = s
		goto j
	}
	ai = Fn57907(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9058(m, ai)
	a = m.M
	ak = *I(p.Add(a, k[49]))
	w = ak
j:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(544), 4)))))
	if al != 0 {
		goto g
	}
	am = *I(p.Add(a, k[49]))
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, am, i(620), 4)))))
	if an != 0 {
		goto h
	}
	ao = *I(p.Add(a, k[49]))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ao, i(296), 4)))))
	if ap != 0 {
		goto i
	}
	aq = *I(p.Add(a, k[49]))
	f = 704
k:
	c = aq + f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if x == 0 {
		goto l
	}
	g = x
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, g, 24)
	a = m.M
	if y != 0 {
		g = y
		goto m
	}
l:
	z = *I(p.Add(a, v(u(c))+96))
	A = 0
	*I(p.Add(a, v(u(c))+96)) = A
	if z == A {
		goto n
	}
	ar = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, z, ar<<2)
	a = m.M
n:
	Fn53150(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto o
	}
	B = f + 192
	if B != 49856 {
		f = B
		goto k
	}
	au = *I(p.Add(a, k[49]))
	Fn53150(m, au+256)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, k[49]))
	Fn53150(m, aw+440)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	h = *I(p.Add(a, k[49]))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 624, 4)))
	if l == ay {
		C = h
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 628, 4))) = l
	Fn9058(m, l)
	a = m.M
	az = *I(p.Add(a, k[49]))
	C = az
p:
	Fn9058(m, C)
	a = m.M
	aA = 0
	*I(p.Add(a, k[49])) = aA
	goto c
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, q, J, d, f, g, K, L, e, r, s, N, t, O, P, Q i
	var R, w, S, T, U, c, j, V, W, x, y, z, X, Y, k, b i
	var Z, A, B, aa, C, D, E, ab, F, ac, l, n, o, ad i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 0 < G {
		goto a
	}
	q = l2 | l1
	if -1 < q {
		goto j
	}
	*I(p.Add(a, v(u(l0))+20)) = 1
	return
a:
	return
j:
	if q == 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = J + 1
	if l2 == l1 {
		goto k
	}
	d = *I(p.Add(a, v(u(l0))+12))
	f = l2 - l1
	if f < 1 {
		goto l
	}
	if d < 0 {
		goto b
	}
	if u(d^2147483647) < u(f) {
		goto d
	}
b:
	*I(p.Add(a, v(u(l0))+12)) = d + f
k:
	if 5 < u(l1+-1) {
		goto e
	}
	if 7 < l2 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if 1 <= g {
		goto m
	}
	e = 65535
n:
	r = l2<<9 | l1<<12
	s = 511
	if e&s == s {
		goto c
	}
	if u(e+-28671) < 4294942721 {
		goto c
	}
	if e&32256 != r {
		goto c
	}
	N = *I(p.Add(a, u(l0)))
	t = 1
	O = e + t
	*H(p.Add(a, base.MemoryEA(m, v(u(N+g<<(uint(t)%32)+-2)), 0, 2))) = h(O)
	return
d:
	*I(p.Add(a, v(u(l0))+20)) = 8
	return
l:
	if -1 < d {
		goto b
	}
	if -2147483648-d <= f {
		goto b
	}
	goto d
e:
	if 60 < l1 {
		goto f
	}
	if 60 < l2 {
		goto f
	}
	Fn59313(m, l0, l1<<6|l2|28672)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	return
m:
	K = *I(p.Add(a, u(l0)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+g<<1+-2)), 0, 2))))
	e = L
	goto n
c:
	Fn59313(m, l0, r)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return
	}
g:
	return
f:
	R = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	if 4 < R-w {
		c = w
		goto o
	}
	S = Fn59314(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	if S == 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+8))
	c = U
o:
	j = c + 1
	if 60 < l1 {
		goto p
	}
	k = l1<<6 | 28672
	b = j
h:
	if 60 < l2 {
		goto q
	}
	Z = *I(p.Add(a, u(l0)))
	l = l2
	n = b
	o = Z
i:
	*I(p.Add(a, v(u(l0))+8)) = n
	ad = l | k
	*H(p.Add(a, base.MemoryEA(m, v(u(o+c<<1)), 0, 2))) = h(ad)
	goto a
p:
	if !(32767 < u(l1)) {
		V = *I(p.Add(a, u(l0)))
		W = l1 | 32768
		*H(p.Add(a, base.MemoryEA(m, v(u(V+j<<1)), 0, 2))) = h(W)
		k = 32576
		b = c + 2
		goto h
	}
	x = *I(p.Add(a, u(l0)))
	y = 1
	z = 32768
	X = i(u(l1)>>15) | z
	*H(p.Add(a, base.MemoryEA(m, v(u(x+j<<(uint(y)%32))), 0, 2))) = h(X)
	Y = l1 | z
	*H(p.Add(a, base.MemoryEA(m, v(u(x+c<<(uint(y)%32)+4)), 0, 2))) = h(Y)
	k = i(u(l1)>>24)&64 | 32640
	b = c + 3
	goto h
q:
	if !(32767 < u(l2)) {
		A = *I(p.Add(a, u(l0)))
		B = 1
		aa = l2 | 32768
		*H(p.Add(a, base.MemoryEA(m, v(u(A+b<<(uint(B)%32))), 0, 2))) = h(aa)
		l = 61
		n = b + B
		o = A
		goto i
	}
	C = *I(p.Add(a, u(l0)))
	D = C + b<<1
	E = 32768
	ab = i(u(l2)>>15) | E
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(ab)
	F = 2
	ac = l2 | E
	*H(p.Add(a, base.MemoryEA(m, v(u(D+F)), 0, 2))) = h(ac)
	l = i(u(l2)>>30) | 62
	n = b + F
	o = C
	goto i
}
func Fn60795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, o, c, Q, ah, ai, R, S, e, T, U, V, k, aj, s i
	var t, ak, W, X, al, w, Y, am, an, x, y, z, l, A, ao, C i
	var ap, aq, ar, as, E, g, Z, at, G, aa, J, K, ab, au, ac, av i
	var aw, ax, L, ay, q, n, ad, az, aA, aB, r, aC, aD, j, ae, N i
	var af f
	var ag d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if O == 0 {
		N = l1
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = l1
	c = P
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if Q == 0 {
		e = o
		goto i
	}
	ah = *I(p.Add(a, v(u(c))+8))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+ah)), 0, 1))))
	R = ai & Q
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(base.B2i32(R == 0))
	S = o + 1
	if R != 0 {
		j = S
		goto a
	}
	e = S
i:
	T = i(*H(p.Add(a, v(u(c))+14)))
	if T&64 == 0 {
		goto j
	}
	U = *I(p.Add(a, v(u(c))+4))
	V = l2 + U
	k = i(*H(p.Add(a, v(u(c))+16)))
	aj = i(*B(p.Add(a, v(u(c))+20)))
	switch aj + -5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
d:
	if k == 0 {
		j = e
		goto a
	}
	s = k
	t = e
m:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+-1+U+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ak)
	W = t + 1
	X = s + -1
	if X != 0 {
		s = X
		t = W
		goto m
	}
	j = W
a:
	ae = c + 28
	if u(ae) < u(P+O*28) {
		o = j
		c = ae
		goto h
	}
	N = j
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = l3
	return N - l1
b:
	j = e + k
	goto a
e:
	base.MemoryFill(m, e, i(0), k)
	goto b
j:
	if T&40 == 0 {
		goto n
	}
	al = *I(p.Add(a, v(u(c))+4))
	w = l2 + al
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if Y != 1 {
		goto o
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	x = am
p:
	y = w + Y
	z = i(*H(p.Add(a, v(u(c))+16)))
	if u(x) < u(z) {
		goto q
	}
	l = z
r:
	A = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 88, 4)))
	C = base.I32_div_u_s(z, ao)
	if u(l) <= u(C) {
		E = C
		goto s
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 108, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, A, y, y+l, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	E = ar
s:
	if u(l) < u(E) {
		goto t
	}
	g = E
u:
	if 255 <= u(g) {
		goto v
	}
	G = e + 1
	aa = g
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aa)
	if g == 0 {
		goto x
	}
	base.MemoryCopy(m, G, y, g)
x:
	j = G + g
	goto a
l:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	if base.F64_eq(ag, ag) != 0 {
		goto d
	}
	if k != 0 {
		goto e
	}
	goto b
k:
	af = *F(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if base.F32_eq(af, af) != 0 {
		goto d
	}
	if k == 0 {
		goto b
	}
	goto e
n:
	J = i(*H(p.Add(a, v(u(c))+16)))
	K = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	if u(ab) < 2 {
		r = J
		goto f
	}
	au = *I(p.Add(a, v(u(c))+4))
	ac = l2 + au
	av = base.I32_div_u_s(J, ab)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	L = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, K, ac, ac+J, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	q = i(*H(p.Add(a, v(u(c))+16)))
	if u(L) < u(q) {
		goto y
	}
	n = q
z:
	if u(q) <= u(L) {
		r = n
		goto f
	}
	ad = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 108, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 72, 4)))
	m.T0[aA].(func(*base.Module, i, i, i, i))(m, ad, e+n, q-n, 32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	r = n
f:
	if r == 0 {
		goto A
	}
	aC = *I(p.Add(a, v(u(c))+4))
	base.MemoryCopy(m, e, l2+aC, r)
A:
	aD = i(*H(p.Add(a, v(u(c))+16)))
	j = e + aD
	goto a
o:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	x = an
	goto p
q:
	l = x
	goto r
c:
	return 0
v:
	Z = 8
	at = g<<(uint(Z)%32) | i(u(g&65280)>>(uint(Z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(at)
	G = e + 3
	aa = 255
	goto w
t:
	g = l
	goto u
y:
	n = L
	goto z
}
func Fn61389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, d, g, c, H, ae, h, af, J, K, n, o, ag, t, ah, L i
	var q, e, ai, N, aj, ak, al, am, w, O, x, an, ao, P, ap, Q i
	var R, S, aq, ar, y, T, z, as, at, k, au, l, r, U, V, A i
	var av, W, s, X, aw, C, ax, Y, ay, D, E, G, az, aA, Z, aa i
	var aB, aC j
	var ab, ac f
	_, _, _, _ = ak, ao, at, aA
	ad = m.G0
	d = ad - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	q = 0
a:
	e = Fn9012(m, 32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	N = 0
	*I(p.Add(a, u(e))) = N
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(N)
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+4)) = e
	ak = Fn61393(m, e+12, l3+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto i
	}
	ab = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	P = 1
	*B(p.Add(a, v(u(d))+12)) = b(P)
	ap = *I(p.Add(a, v(u(l1))+12))
	ac = base.F32_convert_i32_u(ap + P)
	if c == 0 {
		goto j
	}
	if base.F32_lt(base.F32_mul(ab, base.F32_convert_i32_u(c)), ac) == 0 {
		l = c
		r = q
		goto c
	}
j:
	Q = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	R = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ac, ab)))
	if u(R) < u(Q) {
		goto k
	}
	S = R
l:
	Fn61388(m, l1, S)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	k = *I(p.Add(a, v(u(l1))+4))
	if k&(k+-1) != 0 {
		goto n
	}
	l = k
	r = (k + -1) & g
c:
	U = *I(p.Add(a, u(l1)))
	V = U + r<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if A != 0 {
		goto o
	}
	av = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(e))) = av
	*I(p.Add(a, v(u(l1))+8)) = e
	*I(p.Add(a, u(V))) = l1 + 8
	W = *I(p.Add(a, u(e)))
	if W == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = l + -1
	if l&X != 0 {
		goto p
	}
	C = s & X
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(U+C<<2)), 0, 4))) = e
d:
	Y = 1
	ay = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ay + Y
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	E = d + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = D
	if G == D {
		goto q
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	if az != 1 {
		goto r
	}
	aA = Fn61377(m, G+12)
	a = m.M
r:
	Fn9018(m, G, 32)
	a = m.M
q:
	Z = e
	aa = Y
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aa)
	*I(p.Add(a, u(l0))) = Z
	m.G0 = d + 16
	return
h:
	H = base.I32_popcnt(c)
	if 1 < u(H) {
		goto t
	}
	h = (c + -1) & g
f:
	af = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(af+h<<2)), 0, 4)))
	if J == 0 {
		q = h
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		q = h
		goto a
	}
	n = K
u:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == g {
		goto v
	}
	if 1 < u(H) {
		goto w
	}
	t = o & (c + -1)
g:
	if t != h {
		q = h
		goto a
	}
x:
	L = *I(p.Add(a, u(n)))
	if L != 0 {
		n = L
		goto u
	}
	q = h
	goto a
t:
	if u(g) < u(c) {
		h = g
		goto f
	}
	ae = base.I32_rem_u_s(g, c)
	h = ae
	goto f
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ah != g {
		goto x
	}
	Z = n
	aa = 0
	goto s
w:
	if u(o) < u(c) {
		t = o
		goto g
	}
	ag = base.I32_rem_u_s(o, c)
	t = ag
	goto g
b:
	return
i:
	am = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	w = d + 4
	O = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(w))) = O
	if x == O {
		goto y
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))))
	if an != 1 {
		goto z
	}
	ao = Fn61377(m, x+12)
	a = m.M
z:
	Fn9018(m, x, 32)
	a = m.M
y:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
m:
	ar = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = d + 4
	T = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = T
	if z == T {
		goto A
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 1))))
	if as != 1 {
		goto B
	}
	at = Fn61377(m, z+12)
	a = m.M
B:
	Fn9018(m, z, 32)
	a = m.M
A:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
k:
	S = Q
	goto l
n:
	if !(u(k) <= u(g)) {
		l = k
		r = g
		goto c
	}
	au = base.I32_rem_u_s(g, k)
	l = k
	r = au
	goto c
o:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(e))) = ax
	*I(p.Add(a, u(A))) = e
	goto d
p:
	if u(s) < u(l) {
		C = s
		goto e
	}
	aw = base.I32_rem_u_s(s, l)
	C = aw
	goto e
}
func Fn64889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, d, O, s, P, f, g, h, l, n, Q, t, R, S, T i
	var U, V, w, W, X, o, x, Y, y, Z, z, aa, ab, ac, A, ad i
	var ae, af, ag, ah, ai, aj, ak, C, D, E, al, F, am, an, ao, ap i
	var aq, ar, G, as, at, e, q, au, r, H, K, L i
	var av j
	N = m.G0
	c = N - 224
	m.G0 = c
	d = Fn9012(m, 12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = s
	if l0 == s {
		goto h
	}
	*I(p.Add(a, u(d))) = l0
	g = l0
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 9124, 4)))
	if h == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(g))+v(k[50])))
	if l == 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = l
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = n
	if l1 == n {
		goto e
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if Q == 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(t)
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	R = Fn9478(m, l1)
	a = m.M
	base.MemoryFill(m, c+28, i(0), i(196))
	S = Fn52009(m, 1050896, 32, 0, c+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 1736, 4)))
	w = Fn28755(m, c+8, l1, R, S, V, c+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(d))+8))
	o = X
j:
	x = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 9124, 4)))
	if u(Y) <= u(o) {
		goto c
	}
	y = *I(p.Add(a, v(u(d))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if Z == 0 {
		C = o
		D = y
		goto k
	}
	z = *I(p.Add(a, v(u(x))+1736))
	aa = Fn9694(m, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(c))+12))
	A = *I(p.Add(a, v(u(d))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i, i, i) i)(m, z, aa, ac, ad, ae, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto c
	}
	aj = *I(p.Add(a, v(u(d))+4))
	ak = *I(p.Add(a, v(u(d))+8))
	C = ak
	D = aj
k:
	*I(p.Add(a, v(u(d))+4)) = D + 28
	E = C + 1
	*I(p.Add(a, v(u(d))+8)) = E
	o = E
	goto j
f:
	m.G0 = c + 224
	return L
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	L = 0
	goto f
a:
	Fn9018(m, d, 12)
	a = m.M
	L = 1
	goto f
g:
	if u(K) < u(H) {
		goto l
	}
	goto a
e:
	e = l + 28
	q = n
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	if au != 0 {
		H = h
		K = q
		goto g
	}
	*I(p.Add(a, v(u(d))+4)) = e
	r = q + 1
	*I(p.Add(a, v(u(d))+8)) = r
	if h != r {
		e = e + 28
		q = r
		goto m
	}
	goto a
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	*I(p.Add(a, u(d))) = f
	if f == 0 {
		goto a
	}
	g = f
	goto i
b:
	aq = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ar != 1 {
		goto o
	}
	G = 0
	*I(p.Add(a, v(u(c))+20)) = G
	*B(p.Add(a, v(u(c))+24)) = b(G)
	as = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, as)
	a = m.M
o:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto d
c:
	al = i(*B(p.Add(a, v(u(c))+24)))
	if al != 1 {
		goto p
	}
	F = 0
	*I(p.Add(a, v(u(c))+20)) = F
	*B(p.Add(a, v(u(c))+24)) = b(F)
	am = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, am)
	a = m.M
p:
	if w != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(d))+8))
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 9124, 4)))
	H = ap
	K = an
	goto g
n:
	return 0
}
func Fn65349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, q, r, t, g, h, am, an, ao, w, ap, aq, R, ar, T, o i
	var x, k, s, U, c, e, V, as, at, au, av, aw, W, y, z, ax i
	var X, A, C, ay, Y, D, E, az, Z, aa, ab, F, G, ac, ad, d i
	var f, ae, aA, aB, aC, aD, aE, aF, af, H, J, aG, ag, K, L, aH i
	var ah, N, O, aI, ai, aj, ak, P, Q, al, l, n, aJ, aK i
	j = l4 + l5
	q = l1 + l2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if u(l2) < u(l5) {
		goto h
	}
	if u(l5) <= u(l3) {
		goto i
	}
h:
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	t = l3
	g = l4
	h = l1
j:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	w = m.T0[ao].(func(*base.Module, i, i, i) i)(m, l0, g, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if w != 0 {
		goto l
	}
k:
	if r == 0 {
		R = g
		goto m
	}
	aq = i(*B(p.Add(a, u(g))))
	R = r + aq
m:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ar)
	T = 1
	x = g + T
	k = h + T
n:
	s = t + -1
	if u(j) <= u(x) {
		l = s
		n = k
		goto a
	}
	if t == 1 {
		l = s
		n = k
		goto a
	}
	if u(k) < u(q) {
		t = s
		g = x
		h = k
		goto j
	}
	l = s
	n = k
a:
	aJ = Fn65360(m, l0, l1, n, q, l, l6)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	return aJ
b:
	l = l3
	n = l1
	goto a
i:
	if r == 0 {
		goto o
	}
	if l5 != 0 {
		goto p
	}
	goto b
l:
	if u(q) < u(h+w) {
		goto q
	}
	o = w
r:
	if o == 0 {
		goto s
	}
	base.MemoryCopy(m, h, g, o)
s:
	x = g + o
	k = h + o
	goto n
c:
	return 0
q:
	o = q - h
	goto r
p:
	ad = l3
	d = l4
	f = l1
t:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ae < 0 {
		goto u
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aA)
	ai = d
	aj = f
v:
	ak = 1
	P = ai + ak
	Q = aj + ak
w:
	al = ad + -1
	if u(P) < u(j) {
		ad = al
		d = P
		f = Q
		goto t
	}
	l = al
	n = Q
	goto a
o:
	if l5 == 0 {
		goto b
	}
	U = l3
	c = l4
	e = l1
x:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if V < 0 {
		goto y
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(V)
	Z = c
	aa = e
z:
	ab = 1
	F = Z + ab
	G = aa + ab
A:
	ac = U + -1
	if u(F) < u(j) {
		U = ac
		c = F
		e = G
		goto x
	}
	l = ac
	n = G
	goto a
y:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, l0, c, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	switch au {
	case 0:
		D = c
		E = e
	default:
		F = c
		G = e
		goto A
	case 2:
		A = c
		C = e
		goto d
	case 3:
		y = c
		z = e
		goto e
	case 4:
		goto B
	}
C:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(az)
	Z = D
	aa = E
	goto z
d:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ay)
	Y = 1
	D = A + Y
	E = C + Y
	goto C
e:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ax)
	X = 1
	A = y + X
	C = z + X
	goto d
B:
	aw = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aw)
	W = 1
	y = c + W
	z = e + W
	goto e
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i) i)(m, l0, d, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	switch aD {
	case 0:
		N = d
		O = f
	default:
		P = d
		Q = f
		goto w
	case 2:
		K = d
		L = f
		goto f
	case 3:
		H = d
		J = f
		goto g
	case 4:
		goto D
	}
E:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aI)
	ai = N
	aj = O
	goto v
f:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aH)
	ah = 1
	N = K + ah
	O = L + ah
	goto E
g:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(aG)
	ag = 1
	K = H + ag
	L = J + ag
	goto f
D:
	aF = i(*B(p.Add(a, u(d))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aF)
	af = 1
	H = d + af
	J = f + af
	goto g
}
func Fn65439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var S, T, b, x, U, V, W, d, y, X, h, z, A, f, B, C i
	var D, Y, j, E, F, Z, G, aa, ab, H, J, ac, g, q, K, ad i
	var e, r, L, ae, N, O, af, s, k, l, n, ag, ah, ai, aj, t i
	var o, w, P, Q, ak, R, c i
	S = 0
	T = m.G0
	b = T - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, 0, 23988280, 4)))
	if x == S {
		goto i
	}
	U = m.T0[x].(func(*base.Module, i) i)(m, l8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		c = -1
		goto a
	}
i:
	if l3 == l4 {
		R = l1
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	y = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l3, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if y < 1 {
		c = 1
		goto a
	}
	h = l1
	z = l3
	A = y
j:
	f = z + A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if B == l7 {
		goto k
	}
	C = base.B2i32(B != l5) | base.B2i32(u(l4) <= u(f))
	if C != 0 {
		j = f
		goto l
	}
	D = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, f, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if D < 1 {
		c = 1
		goto a
	}
	j = f + D
l:
	E = 1
	F = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, h, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if F < 1 {
		c = E
		goto a
	}
	G = *I(p.Add(a, v(u(b))+12))
	if C&base.B2i32(G == l6) != 0 {
		goto m
	}
	aa = *I(p.Add(a, v(u(b))+8))
	ab = Fn65482(m, l0, aa, G)
	a = m.M
	if ab != 0 {
		c = E
		goto a
	}
m:
	H = h + F
	if j == l4 {
		R = H
		goto c
	}
	J = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, j, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 1 <= J {
		h = H
		z = j
		A = J
		goto j
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	return 0
d:
	c = 0
	goto a
e:
	c = -1
	goto a
c:
	c = base.B2i32(R != l2)
	goto a
k:
	if f == l4 {
		goto d
	}
	g = h
	q = f
n:
	K = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, q, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if K < 1 {
		c = 1
		goto a
	}
	e = q + K
	r = *I(p.Add(a, v(u(b))+12))
	if r == l7 {
		N = g
		goto o
	}
	if r != l6 {
		goto p
	}
	L = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, g, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if L < 1 {
		c = 1
		goto a
	}
	N = g + L
o:
	if e == l4 {
		goto d
	}
	g = N
	q = e
	goto n
p:
	if g == l2 {
		goto e
	}
	if r != l5 {
		s = e
		goto f
	}
	if u(l4) <= u(e) {
		s = e
		goto f
	}
	O = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, e, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if O < 1 {
		c = 1
		goto a
	}
	s = e + O
f:
	k = g
q:
	if k != l2 {
		goto r
	}
	o = k
	w = 0
g:
	if o == l2 {
		goto e
	}
	P = o + w
	Q = Fn65439(m, l0, P, l2, s, l4, l5, l6, l7, l8+1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if 0 < Q {
		k = P
		goto q
	}
	c = Q
	goto a
r:
	l = k
s:
	n = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, l, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if 0 < n {
		goto t
	}
	c = 1
	goto a
h:
	o = t
	w = n
	goto g
t:
	ah = *I(p.Add(a, v(u(b))+8))
	ai = *I(p.Add(a, v(u(b))+12))
	aj = Fn65482(m, l0, ah, ai)
	a = m.M
	if aj == 0 {
		o = l
		w = n
		goto g
	}
	t = l + n
	if t != l2 {
		l = t
		goto s
	}
	goto h
	goto h
}
func Fn65977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, c, K, L, N, t, w, O, k, l, P, Q, x, n, y i
	var h, r, s, e, z, R, S, T, o, f, A, b i
	var V, C, D, W, X, Y, Z, g, q, E, F j
	_ = K
	G = m.G0
	d = G - 16
	m.G0 = d
	if l1 != 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	b = -1
a:
	m.G0 = d + 16
	return b
d:
	if l3 != 0 {
		goto g
	}
	c = 5
h:
	if u(c) <= u(l2) {
		goto i
	}
	if l2 == 0 {
		b = c
		goto a
	}
	if l3 == 1 {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = -47205080
	K = base.B2i32(l2 == 0)
	if l2 == 0 {
		goto j
	}
	base.MemoryCopy(m, d+12, l1, l2)
j:
	L = *I(p.Add(a, v(u(d))+12))
	if L == -47205080 {
		b = c
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = 407710288
	if l2 == 0 {
		goto k
	}
	base.MemoryCopy(m, d+12, l1, l2)
k:
	N = *I(p.Add(a, v(u(d))+12))
	if N&-16 == 407710288 {
		b = c
		goto a
	}
l:
	b = -10
	goto a
i:
	base.MemoryFill(m, l0, i(0), i(48))
	if l3 == 1 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t == -47205080 {
		goto e
	}
	if t&-16 != 407710288 {
		goto l
	}
	w = 8
	if u(l2) < u(w) {
		b = w
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 1
	O = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = O + -407710288
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	*J(p.Add(a, u(l0))) = V
	b = 0
	goto a
g:
	c = 1
	goto h
e:
	if l3 != 0 {
		goto m
	}
	k = 5
n:
	if u(l2) < u(k) {
		n = -72
		goto o
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+k+-1)), 0, 1))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l&3<<2)), 14731184, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>4)&12)), 14731200, 4)))
	x = l & 32
	n = P + k + Q + base.B2i32(x == 0) + base.B2i32(u(l) < 64)&i(u(x)>>5)
o:
	if !(u(n) <= u(l2)) {
		b = n
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	y = l1 + c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))))
	if h&8 == 0 {
		goto p
	}
	b = -14
	goto a
m:
	k = 1
	goto n
p:
	r = h & 32
	if r != 0 {
		e = c
		D = 0
		goto f
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if u(s) <= 167 {
		goto q
	}
	b = -16
	goto a
f:
	z = h & 3
	switch z {
	default:
		o = z
		f = e
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
c:
	switch i(u(h) >> 6) {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	if r == 0 {
		g = -1
		goto b
	}
	W = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	g = W
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = i(u(h)>>2) & 1
	*I(p.Add(a, v(u(l0))+28)) = o
	*J(p.Add(a, u(l0))) = g
	A = 0
	*I(p.Add(a, v(u(l0))+20)) = A
	if r != 0 {
		goto x
	}
	q = D
y:
	*J(p.Add(a, v(u(l0))+8)) = q
	E = 131072
	if v(q) < v(E) {
		goto z
	}
	F = E
A:
	*U(p.Add(a, v(u(l0))+16)) = u(F)
	b = A
	goto a
q:
	C = j(1) << (uint(base.I64_extend_i32_u(i(u(s)>>3)+10)) % 64)
	e = c + 1
	D = j(v(C)>>3)*base.I64_extend_i32_u(s&7) + C
	goto f
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	o = T
	f = e + 4
	goto c
s:
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 2))))
	o = S
	f = e + 2
	goto c
r:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	o = R
	f = e + 1
	goto c
w:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	g = Z
	goto b
v:
	Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4))))
	g = Y
	goto b
u:
	X = j(*H(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 2))))
	g = X + 256
	goto b
x:
	q = g
	goto y
z:
	F = q
	goto A
}
