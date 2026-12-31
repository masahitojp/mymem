package p193

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p192"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, R, S, b, f, o, T, U, V, c, j, q, r, s, t i
	var w, x, y, W, z, X, A, Y, Z, C, aa, ab, ac, g, D, E i
	var k, F, ad, ae, G, H, J, af, ag, K, L, N, l, n, ah, ai i
	var aj, ak, al, h, am, an, O, ao, ap, P, aq, Q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 676, 4)))
	e = *I(p.Add(a, v(u(l0))+660))
	R = *I(p.Add(a, v(u(l0))+672))
	S = *I(p.Add(a, v(u(l0))+668))
	b = *I(p.Add(a, v(u(l0))+664))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = 4
	T = Fn2798(m, b)
	a = m.M
	if T == 6 {
		c = o
		goto c
	}
	U = Fn2798(m, b)
	a = m.M
	if U == 7 {
		c = o
		goto c
	}
	V = Fn2809(m, b)
	a = m.M
	c = V
c:
	if 0 <= c {
		goto e
	}
	O = 148
f:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 530851, O, 374425)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 80, 786691, P, P)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	Q = 0
h:
	return Q
e:
	if l1 == 33 {
		goto i
	}
	if l1 != 18 {
		goto j
	}
i:
	j = 1
	q = f + d
	t = d << (uint(j) % 32)
	w = (q + c) << (uint(j) % 32)
	x = q << (uint(j) % 32)
	y = e
k:
	W = *I(p.Add(a, v(u(l0))+656))
	if u(w) <= u(W) {
		goto l
	}
	O = 170
	goto f
j:
	r = f + d<<1
	s = c + f + r
	t = r
	w = s + c
	x = s
	y = e + d
	goto k
l:
	z = 16
	if b != 0 {
		goto m
	}
	A = 0
n:
	switch A + -6 {
	case 0:
		g = z
		goto b
	case 1:
		goto o
	default:
	}
	aa = Fn2786(m, b, 1050268)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		g = z
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+676))
	g = ac
b:
	D = *I(p.Add(a, v(u(l0))+220))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2200, 4)))
	if l1&1 == 0 {
		goto p
	}
	k = 0
	if E != 0 {
		goto q
	}
	F = k
r:
	*I(p.Add(a, v(u(l0))+220)) = D&-257 | F
	ad = *I(p.Add(a, v(u(l0))+996))
	ae = *I(p.Add(a, v(u(l0))+604))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 52, 4)))
	H = ad&-2 | i(u(G)>>16)&1
	if G&131072 == 0 {
		goto s
	}
	l = H | 4
	n = k
d:
	*I(p.Add(a, v(u(l0))+996)) = l
	ah = *I(p.Add(a, v(u(l0))+12))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 1))))
	if aj&8 == 0 {
		goto t
	}
	Fn609(m, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
t:
	al = *I(p.Add(a, v(u(l0))+36))
	h = 0
	am = Fn616(m, l0, al, n, 3, h, h, e+t, f, e+x, c, y, d, b, g, R, S, h, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		Q = 1
		goto h
	}
	goto g
o:
	Y = *I(p.Add(a, v(u(l0))+604))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 26, 1))))
	if Z&3 != 0 {
		goto u
	}
	C = 16
v:
	g = C
	goto b
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	A = X & 983047
	goto n
u:
	C = 8
	goto v
a:
	return 0
p:
	if E != 0 {
		goto w
	}
	J = 0
x:
	*I(p.Add(a, v(u(l0))+220)) = D&-1025 | J
	af = *I(p.Add(a, v(u(l0))+996))
	ag = *I(p.Add(a, v(u(l0))+604))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	L = af&-3 | i(u(K)>>15)&2
	if K&131072 == 0 {
		goto y
	}
	N = L | 8
z:
	l = N
	n = 1
	goto d
q:
	F = 256
	goto r
s:
	l = H & -5
	n = k
	goto d
w:
	J = 1024
	goto x
y:
	N = L & -9
	goto z
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var h, c, z, A, B, j, C, D, E, F, G, d, H, J, K, k i
	var L, N, O, l, n, P, o, q, r, Q, R, s, S, e, T, t i
	var U, b, V, W, w, X, Y, Z, f, x, aa, ab, ac, y, ad, ae i
	var af, ag, ah, ai, aj, ak, g i
	h = 0
	c = Fn2821(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < c {
		goto h
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 530835, 366, 43444)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 524294, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
h:
	D = Fn571(m, l0, l1, l5, l7, l8, l6, c, l9, c, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		g = h
		goto b
	}
	F = Fn2786(m, l2, 878768)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 != 855 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	if F == 0 {
		goto c
	}
	d = Fn2821(m, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < d {
		goto i
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 530835, 384, 43444)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return 0
	}
a:
	return 0
b:
	return g
e:
	if u(f) < 17 {
		goto f
	}
	x = Fn3730(m, f, 530835, 433)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = x
	if x != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 530835, 435, 43444)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	Fn863(m, l0, 80, 786688, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return 0
g:
	Z = *I(p.Add(a, u(l13)))
	f = Z
	goto e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 4))) = d
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 676, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = Y
	goto g
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = N
	if l2 != 0 {
		goto j
	}
	l = 0
k:
	if l != 7 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 4))) = 12
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if n != 0 {
		e = n
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 708, 4)))
	if o != 0 {
		e = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1884, 4)))
	if q == 0 {
		goto m
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 708, 4)))
	if r != 0 {
		e = r
		goto d
	}
m:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 530835, 407, 43444)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 80, 524294, s, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4))) = 16
	if l2 != 0 {
		goto n
	}
	b = 0
o:
	if b < 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 4))) = b
	f = b
	goto e
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	l = O & 983047
	goto k
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if T&196608 != 0 {
		goto q
	}
	t = 16
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4))) = t
	goto g
q:
	t = 8
	goto r
p:
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 530835, 425, 43444)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 524294, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	b = U
	goto o
f:
	ae = *I(p.Add(a, u(l11)))
	af = Fn572(m, l0, l1, l9, l10, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		g = h
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	ai = *I(p.Add(a, u(l13)))
	aj = Fn573(m, l0, l1, l9, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto b
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, K, c, x, y, z, L, N, h, e, f, O, P, Q, R, j i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, k, ad, ae, A, l i
	var C, af, ag, n, ah, ai, aj, ak, o, al, q, am, D, r, E, F i
	var s, an, ao, ap, aq, t, G, ar, as, H, at, au, av, aw, ax, ay i
	var J, az, aA, aB, aC, aD, aE, aF, aG, w, aH, aI, d i
	g = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = c + 12
	if y == g {
		h = g
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if z == 0 {
		h = g
		goto g
	}
	L = *I(p.Add(a, v(u(l3))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = L - N
	h = 1
g:
	if h == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if u(e-l1+80) < u(f) {
		goto c
	}
	if u(f) < u(e) {
		goto c
	}
	if u(f) <= u(e) {
		goto h
	}
	O = Fn3770(m, l3, f-e, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
c:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 525115, 1713, 84360)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	Fn654(m, l0, 80, 786691, j, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = j
b:
	m.G0 = c + 16
	return d
h:
	if l1 == 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2584, 4)))
	if T == 0 {
		goto d
	}
	U = Fn3770(m, l3, l1, c+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto j
	}
	W = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l0, l4, W, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
j:
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 525115, 1721, 84360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	Fn654(m, l0, 80, 786691, k, k)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		d = k
		goto b
	}
a:
	return 0
d:
	A = c + 8
	l = 0
	if A == l {
		n = l
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if C == 0 {
		n = l
		goto i
	}
	af = *I(p.Add(a, v(u(l3))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = af - ag
	n = 1
i:
	if n == 0 {
		goto l
	}
	ah = Fn3775(m, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto m
	}
l:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 525115, 1730, 84360)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 0
	Fn654(m, l0, 80, 786691, o, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = o
	goto b
k:
	ae = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l4))+8)) = ae + l1
	goto d
m:
	if x != 0 {
		goto n
	}
	q = 5
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2668, 4)))
	if am == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if D != 0 {
		s = D
		goto p
	}
	r = 0
	E = *I(p.Add(a, u(l3)))
	if E == r {
		t = r
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == 0 {
		t = r
		goto f
	}
	s = F
p:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))))
	if an&1 == 0 {
		goto q
	}
	ao = *I(p.Add(a, v(u(l3))+16))
	ap = *I(p.Add(a, v(u(l3))+8))
	G = s + ao - ap
r:
	ar = *I(p.Add(a, u(l4)))
	as = *I(p.Add(a, v(u(c))+8))
	if x != 0 {
		goto s
	}
	H = -5
t:
	at = *I(p.Add(a, v(u(l0))+2660))
	au = *I(p.Add(a, v(u(l0))+2668))
	m.T0[au].(func(*base.Module, i, i, i, i, i, i))(m, 1, ar, 256, G-as+H, q, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+12))
	if aw != 772 {
		goto e
	}
	ax = *I(p.Add(a, v(u(l0))+2476))
	if ax == 0 {
		goto e
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(ay)
	J = 1
	az = *I(p.Add(a, u(l4)))
	aA = *I(p.Add(a, v(u(l0))+2660))
	aB = *I(p.Add(a, v(u(l0))+2668))
	m.T0[aB].(func(*base.Module, i, i, i, i, i, i))(m, J, az, 257, c+3, J, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	aD = Fn3789(m, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto u
	}
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 525115, 1750, 84360)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = 0
	Fn654(m, l0, 80, 786691, w, w)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = w
	goto b
n:
	q = 13
	goto o
f:
	G = t
	goto r
q:
	aq = *I(p.Add(a, v(u(l3))+8))
	t = s + aq
	goto f
s:
	H = -13
	goto t
u:
	aI = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l4))+8)) = aI + q
	d = 1
	goto b
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, A, C, e, f, D, E, F, g, G, J, K, L, j, N i
	var O, P, Q, R, S, T, k, U, l, n, V, o, q, W, X, Y i
	var r, s, Z, aa, ab, ac, ad, t, ae, w, x, af, y, ag, ah, ai i
	var aj, z, ak, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 1))))
	if C&8 != 0 {
		b = c
		goto b
	}
	if l1&2048 != 0 {
		b = c
		goto b
	}
	e = *I(p.Add(a, u(d)))
	if e < 772 {
		b = c
		goto b
	}
	if e == 65536 {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if f|l2 != 0 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 1))))
	if D&1 != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 523407, 1335, 388105)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 47, 101, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
b:
	return b
e:
	if f == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	if O == 0 {
		goto k
	}
	P = i(*B(p.Add(a, v(u(l0))+221)))
	if P&8 == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2220, 4)))
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+1840))
	if R == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 523407, 1388, 388105)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
i:
	J = *I(p.Add(a, v(u(l0))+936))
	if J != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 523407, 1339, 388105)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 109, 101, j, j)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return 0
	}
a:
	return 0
j:
	if l2 != 0 {
		b = c
		goto b
	}
	y = 0
	ag = Fn576(m, l0, y, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 523407, 1445, 388105)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 80, 786691, z, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = 0
	goto b
c:
	x = 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if af != x {
		b = x
		goto b
	}
	*I(p.Add(a, v(u(l0))+1840)) = 2
	return 1
f:
	w = 1
	*I(p.Add(a, v(u(l0))+1840)) = w
	return w
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if l2 == 0 {
		goto d
	}
	if n != 0 {
		goto d
	}
	if l == 0 {
		goto l
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 1))))
	if V&2 == 0 {
		goto g
	}
l:
	o = i(*H(p.Add(a, v(u(l0))+920)))
	if o == 0 {
		goto d
	}
	q = 1
	*I(p.Add(a, v(u(l0))+1840)) = q
	*H(p.Add(a, v(u(l0))+914)) = h(o)
	return q
m:
	aa = i(*B(p.Add(a, v(u(l0))+221)))
	if aa&8 == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2220, 4)))
	if ab != 0 {
		goto c
	}
	if n == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 523407, 1424, 388105)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 80, 786691, t, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
h:
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 523407, 1412, 388105)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l2 != 0 {
		goto n
	}
	r = 109
o:
	s = 0
	Fn863(m, l0, r, 101, s, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
g:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 1))))
	if W&1 != 0 {
		goto m
	}
	goto h
d:
	if l == 0 {
		goto h
	}
	goto g
n:
	r = 40
	goto o
}
func Fn901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, F, G, H, h, J, K, L, N, O, j, P, k, l, n i
	var c, Q, R, S, T, o, U, d, V, W, q, r, s, X, Y, Z i
	var aa, t, ab, e, w, ac, ad, ae, af, x, ag, y, ah, f, ai, z i
	var aj, ak, A, al, am, B, an, C, ao, ap, D, aq, ar, as, E, at i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn248(m, l0, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 522379, 1399, 373342)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 47, 248, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
g:
	K = Fn531(m, l0, b, 65539, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 522379, 1407, 373342)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 47, 261, j, j)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return 0
	}
a:
	return 0
h:
	if l0 == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if k != 0 {
		c = k
		goto f
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if n != 0 {
		c = n
		goto f
	}
e:
	c = 0
f:
	Q = Fn4789(m, c, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if -1 < Q {
		goto i
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 522379, 1415, 373342)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 47, 261, o, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	q = W & 8
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, u(d)))
	if r < 772 {
		goto b
	}
	if r == 65536 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if s == 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if X == Y {
		goto b
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 522379, 1422, 373342)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 47, 261, t, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 708, 4)))
	if w == 0 {
		goto j
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 712, 4))) = ac
j:
	ad = *I(p.Add(a, v(u(l0))+936))
	if ad == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 712, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ae == af {
		goto c
	}
	if q != 0 {
		goto d
	}
	x = *I(p.Add(a, u(d)))
	if x < 772 {
		goto d
	}
	if x == 65536 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	y = ag & 255
	if 13 < u(y) {
		f = 0
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g+y<<2)), 716, 4)))
	f = ah
k:
	ai = *I(p.Add(a, v(u(l0))+1880))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 708, 4)))
	if z != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 522379, 1438, 373342)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = 0
	Fn863(m, l0, 80, 786691, A, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, v(u(l0))+604)) = b
	return 1
d:
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 522379, 1457, 373342)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn863(m, l0, 47, 197, E, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return 0
l:
	if f == 0 {
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	B = am & 255
	if 13 < u(B) {
		C = 0
		goto n
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+B<<2)), 716, 4)))
	C = an
n:
	if f == C {
		goto c
	}
m:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 522379, 1448, 373342)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	Fn863(m, l0, 47, 218, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, ab, ac, e, aV, G, h, aW, ad, ae, af, q, f, H, J, ag i
	var aX, K, aY, aZ, a0, ah, ai, a1, a2, a3, L, a4, a5, aj, a6, a7 i
	var a8, N, a9, b, ba, bb, c, bc, j, bd, ak, be, bf, l, bg, al i
	var O, r, bh, s, am, an, t, ao, ap, bi, aq, bj, ar, w, P, n i
	var o, as, Q, x, bk, y, at, au, z, av, aw, bl, ax, bm, ay, A i
	var R, bn, bo, bp, bq, br, az, bs, bt, bu, bv, S, bw, T, bx, aA i
	var by, bz, bA, bB, bC, bD, aB, bE, bF, bG, bH, U, bI, g, aC, V i
	var C, bJ, D, aD, aE, E, aF, aG, bK, aH, bL, aI, F, W, aJ, bM i
	var X, bN, aK, bO, bP, bQ, bR, bS, aL, aM, bT, aN, bU, d, aO, bV i
	var aP, bW, Y, aQ, aR, aS, Z, aa, bX, bY, aT, bZ i
	_, _ = aX, bg
	if l0 != 0 {
		goto s
	}
	ab = 0
t:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ac
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == ac {
		goto u
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aV != 0 {
		goto v
	}
u:
	*I(p.Add(a, u(l1))) = 9
w:
	return 1
s:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ab = aU
	goto t
x:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	h = G + -1
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aW&4 == 0 {
		goto y
	}
	ad = *I(p.Add(a, v(u(e))+8))
	ae = 0
	if ae < ad {
		goto z
	}
	af = ae
A:
	q = 0
	f = q
	H = q
	J = q
	ag = q
B:
	if af == f {
		goto C
	}
	aX = base.B2i32(h == f)
	if h == f {
		goto D
	}
	K = ag
E:
	aY = *I(p.Add(a, u(e)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+H)), 0, 4)))
	a0 = Fn1357(m, aZ)
	a = m.M
	if h == f {
		goto F
	}
	ah = 0
G:
	f = f + 1
	H = H + 4
	J = (K^-1)&32 + J + ah
	ag = K
	goto B
v:
	if ab == 0 {
		goto x
	}
	goto w
H:
	a7 = Fn1692(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto I
	}
	return 0
f:
	if L < 32769 {
		goto H
	}
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 526715, 171, 321097)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = 0
	Fn2574(m, 5, 103, aj, aj)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 257
	return 0
y:
	if G != 0 {
		goto J
	}
	L = 0
	goto f
z:
	af = ad
	goto A
C:
	if G != 0 {
		goto K
	}
	ai = 0
L:
	L = ai
	goto f
D:
	K = -1
	goto E
F:
	ah = a0
	goto G
K:
	ai = J
	goto L
J:
	a1 = *I(p.Add(a, u(e)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+h<<2)), 0, 4)))
	a3 = Fn1357(m, a2)
	a = m.M
	L = a3 + h<<5
	goto f
a:
	return 0
I:
	N = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	b = Fn1416(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if b == 0 {
		d = N
		goto b
	}
	Fn1421(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = Fn1423(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	j = Fn1423(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if j == 0 {
		d = N
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+12))
	if ak == 0 {
		goto g
	}
	be = *I(p.Add(a, v(u(l0))+8))
	bf = Fn1388(m, be, ak)
	a = m.M
	if 1 <= bf {
		goto M
	}
	aJ = 32
N:
	bM = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bM | aJ
g:
	X = 0
	bN = *I(p.Add(a, v(u(l0))+8))
	aK = Fn1690(m, bN, b, X)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aK < 0 {
		d = X
		goto b
	}
	if aK == 0 {
		aN = 1
		goto O
	}
	bP = *I(p.Add(a, v(u(l0))+12))
	if bP != 0 {
		goto P
	}
	bQ = *I(p.Add(a, v(u(l0))+8))
	bR = Fn1474(m, c, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		d = X
		goto b
	}
	aL = 0
	aM = Fn1690(m, c, b, aL)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aM < 0 {
		d = aL
		goto b
	}
	if aM != 0 {
		d = 1
		goto b
	}
	aN = 2
O:
	bU = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bU | aN
P:
	d = 1
b:
	if b == 0 {
		goto h
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aO == 0 {
		goto Q
	}
	*I(p.Add(a, v(u(b))+36)) = aO + -1
R:
	Fn1420(m, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	return d
M:
	l = *I(p.Add(a, v(u(l0))+16))
	bg = 9391864
	if l == 0 {
		goto S
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if O != 0 {
		goto T
	}
	r = 1
U:
	bh = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if O != bh {
		w = r
		goto c
	}
	s = *I(p.Add(a, v(u(l))+4))
	am = *I(p.Add(a, k[0]))
	if am < s {
		w = r
		goto c
	}
	if O != 0 {
		goto V
	}
	an = -1
W:
	if s < am {
		goto i
	}
	t = s<<2 + -4
	ao = s + 1
X:
	ap = ao + -1
	if 1 <= ap {
		goto Y
	}
	P = 0
j:
	if P < 1 {
		goto k
	}
	n = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, v(u(l0))+8))
	if n == 0 {
		goto Z
	}
	if o != 0 {
		goto aa
	}
Z:
	if n != 0 {
		goto ab
	}
	as = base.B2i32(o != 0)
ac:
	R = as
l:
	if -1 < R {
		goto k
	}
	bn = *I(p.Add(a, v(u(l0))+16))
	bo = *I(p.Add(a, v(u(l0))+12))
	bp = *I(p.Add(a, v(u(l0))+8))
	bq = Fn1665(m, c, bn, bo, bp, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		d = N
		goto b
	}
	az = 0
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if bs != 1 {
		S = az
		goto m
	}
	bt = *I(p.Add(a, u(c)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if bu != 1 {
		S = az
		goto m
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	S = base.B2i32(bv == 0)
m:
	if S != 0 {
		goto ad
	}
k:
	bw = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bw | 8
ad:
	T = 0
	bx = *I(p.Add(a, v(u(l0))+12))
	aA = Fn1690(m, bx, b, T)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aA < 0 {
		d = T
		goto b
	}
	if aA != 0 {
		goto ae
	}
	bz = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bz | 16
ae:
	bA = *I(p.Add(a, v(u(l0))+8))
	bB = *I(p.Add(a, v(u(l0))+12))
	bC = Fn1434(m, c, j, bA, bB, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		d = T
		goto b
	}
	aB = 0
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if bE != 1 {
		U = aB
		goto n
	}
	bF = *I(p.Add(a, u(j)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	if bG != 1 {
		U = aB
		goto n
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	U = base.B2i32(bH == 0)
n:
	if U != 0 {
		goto af
	}
	bI = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bI | 32
af:
	g = *I(p.Add(a, v(u(l0))+20))
	if g == 0 {
		goto g
	}
	if g == 0 {
		goto ag
	}
	if c != 0 {
		goto ah
	}
ag:
	if g != 0 {
		goto ai
	}
	aC = base.B2i32(c != 0)
aj:
	W = aC
o:
	if W == 0 {
		goto g
	}
	aJ = 64
	goto N
S:
	if l != 0 {
		goto ak
	}
	al = 1
al:
	P = al
	goto j
ak:
	al = -1
	goto al
T:
	r = -1
	goto U
c:
	P = w
	goto j
V:
	an = 1
	goto W
i:
	w = an
	goto c
Y:
	bi = *I(p.Add(a, u(l)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bi+t)), 0, 4)))
	bj = *I(p.Add(a, k[1]))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bj+t)), 0, 4)))
	if u(ar) < u(aq) {
		w = r
		goto c
	}
	if u(ar) <= u(aq) {
		t = t + -4
		ao = ap
		goto X
	}
	goto i
aa:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if Q != 0 {
		goto am
	}
	x = 1
an:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if Q != bk {
		A = x
		goto d
	}
	y = *I(p.Add(a, v(u(n))+4))
	at = *I(p.Add(a, v(u(o))+4))
	if at < y {
		A = x
		goto d
	}
	if Q != 0 {
		goto ao
	}
	au = -1
ap:
	if y < at {
		goto p
	}
	z = y<<2 + -4
	av = y + 1
aq:
	aw = av + -1
	if 1 <= aw {
		goto ar
	}
	R = 0
	goto l
ab:
	as = -1
	goto ac
am:
	x = -1
	goto an
d:
	R = A
	goto l
ao:
	au = 1
	goto ap
p:
	A = au
	goto d
ar:
	bl = *I(p.Add(a, u(n)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bl+z)), 0, 4)))
	bm = *I(p.Add(a, u(o)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bm+z)), 0, 4)))
	if u(ay) < u(ax) {
		A = x
		goto d
	}
	if u(ay) <= u(ax) {
		z = z + -4
		av = aw
		goto aq
	}
	goto p
ah:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if V != 0 {
		goto as
	}
	C = 1
at:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if V != bJ {
		F = C
		goto e
	}
	D = *I(p.Add(a, v(u(g))+4))
	aD = *I(p.Add(a, v(u(c))+4))
	if aD < D {
		F = C
		goto e
	}
	if V != 0 {
		goto au
	}
	aE = -1
av:
	if D < aD {
		goto q
	}
	E = D<<2 + -4
	aF = D + 1
aw:
	aG = aF + -1
	if 1 <= aG {
		goto ax
	}
	W = 0
	goto o
ai:
	aC = -1
	goto aj
as:
	C = -1
	goto at
e:
	W = F
	goto o
au:
	aE = 1
	goto av
q:
	F = aE
	goto e
ax:
	bK = *I(p.Add(a, u(g)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bK+E)), 0, 4)))
	bL = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bL+E)), 0, 4)))
	if u(aI) < u(aH) {
		F = C
		goto e
	}
	if u(aI) <= u(aH) {
		E = E + -4
		aF = aG
		goto aw
	}
	goto q
h:
	goto R
Q:
	bV = *I(p.Add(a, v(u(b))+24))
	aP = bV + -1
	*I(p.Add(a, v(u(b))+24)) = aP
	bW = *I(p.Add(a, v(u(b))+20))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bW+aP<<2)), 0, 4)))
	aQ = *I(p.Add(a, v(u(b))+32))
	if u(aQ) <= u(Y) {
		goto r
	}
	aR = *I(p.Add(a, v(u(b))+12))
	aS = Y - aQ
	*I(p.Add(a, v(u(b))+12)) = aR + aS
	Z = aS
	aa = (aR + -1) & 15
ay:
	if Z == 0 {
		goto r
	}
	if aa != 0 {
		goto az
	}
	bX = *I(p.Add(a, v(u(b))+4))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bY
	aT = 15
aA:
	Z = Z + 1
	aa = aT
	goto ay
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = Y
	goto h
az:
	aT = aa + -1
	goto aA
}
func Fn2180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, P, Q, R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae j
	var af, ag, ah, ai, aj, ak, al, am, an, g, c, h, d, i, b, k j
	var e, ao, f, l, n, o, q, r, ap, s, t, aq, w, x, y, z j
	var A, C, D, E, ar, as, F, G, H, I, at, J, K, au, av, L j
	var N, aw, ax j
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	Q = j(*B(p.Add(a, v(u(l1))+30)))
	R = j(*B(p.Add(a, v(u(l1))+29)))
	S = j(*B(p.Add(a, v(u(l1))+6)))
	T = j(*B(p.Add(a, v(u(l1))+5)))
	V = j(*B(p.Add(a, v(u(l1))+4)))
	W = j(*B(p.Add(a, v(u(l1))+9)))
	X = j(*B(p.Add(a, v(u(l1))+8)))
	Y = j(*B(p.Add(a, v(u(l1))+7)))
	Z = j(*B(p.Add(a, v(u(l1))+12)))
	aa = j(*B(p.Add(a, v(u(l1))+11)))
	ab = j(*B(p.Add(a, v(u(l1))+10)))
	ac = j(*B(p.Add(a, v(u(l1))+15)))
	ad = j(*B(p.Add(a, v(u(l1))+14)))
	ae = j(*B(p.Add(a, v(u(l1))+13)))
	af = j(*B(p.Add(a, v(u(l1))+28)))
	ag = j(*B(p.Add(a, v(u(l1))+27)))
	ah = j(*B(p.Add(a, v(u(l1))+26)))
	ai = j(*B(p.Add(a, v(u(l1))+25)))
	aj = j(*B(p.Add(a, v(u(l1))+24)))
	ak = j(*B(p.Add(a, v(u(l1))+23)))
	al = j(*B(p.Add(a, v(u(l1))+21)))
	am = j(*B(p.Add(a, v(u(l1))+20)))
	an = j(*B(p.Add(a, v(u(l1))+22)))
	g = j(*U(p.Add(a, v(u(l1))+16)))
	c = 16777216
	h = g + c
	d = 25
	i = al<<15 | am<<7 | an<<23 + j(v(h)>>(uint(d)%64))
	b = 33554432
	k = i + b
	e = 4227858432
	ao = i - k&e
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(ao)
	f = 26
	l = 13
	n = 5
	o = 21
	q = aj<<(uint(l)%64) | ak<<(uint(n)%64) | ai<<(uint(o)%64)
	r = q + c
	ap = j(v(k)>>(uint(f)%64)) + q - r&1040187392
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = u(ap)
	s = ag<<12 | ah<<4 | af<<20 + j(v(r)>>(uint(d)%64))
	t = s + b
	aq = s - t&e
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = u(aq)
	w = 10
	x = 2
	y = 18
	z = 19
	A = aa<<11 | ab<<3 | Z<<(uint(z)%64)
	C = A + c
	D = ad<<(uint(w)%64) | ae<<(uint(x)%64) | ac<<(uint(y)%64) + j(v(C)>>(uint(d)%64))
	E = D + b
	ar = g - h&4261412864 + j(v(E)>>(uint(f)%64))
	*U(p.Add(a, v(u(l0))+20)) = u(ar)
	as = D - E&e
	*U(p.Add(a, v(u(l0))+16)) = u(as)
	F = T<<14 | V<<6 | S<<22
	G = F + c
	H = X<<(uint(l)%64) | Y<<(uint(n)%64) | W<<(uint(o)%64) + j(v(G)>>(uint(d)%64))
	I = H + b
	at = H - I&e
	*U(p.Add(a, v(u(l0))+8)) = u(at)
	J = Q<<(uint(w)%64) | R<<(uint(x)%64) | P<<(uint(y)%64)&33292288
	K = J + c
	au = J + j(v(t)>>(uint(f)%64)) - K&b
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(au)
	av = j(v(I)>>(uint(f)%64)) + A - C&234881024
	*U(p.Add(a, v(u(l0))+12)) = u(av)
	L = O + j(v(K)>>(uint(d)%64))*z
	N = L + b
	aw = F - G&2113929216 + j(v(N)>>(uint(f)%64))
	*U(p.Add(a, v(u(l0))+4)) = u(aw)
	ax = L - N&e
	*U(p.Add(a, u(l0))) = u(ax)
	return
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, Q, r, R, S, d, T, s, U, V, y, W, h, z, l i
	var X, A, Y, Z, e, t, C, aa, ab, ac, ad, D, ae, af, ag, n i
	var ah, ai, aj, ak, E, F, al, G, f, H, w, g, am, an, ao, K i
	var ap, L, aq, ar, o, x, as, at, au, av, aw, N, O, ax, ay, q i
	var az, aA, aB j
	_, _ = aj, ar
	P = m.G0
	c = P - 64
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = Fn2368(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	d = Fn3537(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = s
	if r == s {
		goto f
	}
	if d != 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 527519, 356, 334493)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 60, 524550, y, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = s
b:
	m.G0 = c + 64
	return q
a:
	return 0
g:
	if l2 != 0 {
		goto h
	}
	h = 9359917
i:
	z = 1
	if l1 != 0 {
		goto j
	}
	e = 0
	t = z
d:
	C = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 9475180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aa
	az = *J(p.Add(a, k[2]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = az
	aA = *J(p.Add(a, k[3]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aA
	aB = *J(p.Add(a, k[4]))
	*J(p.Add(a, v(u(c))+32)) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	ac = ab & 254
	*B(p.Add(a, v(u(l0))+20)) = b(ac)
	*I(p.Add(a, v(u(c))+28)) = C
	ad = *I(p.Add(a, u(l0)))
	D = Fn3508(m, ad, 21, c+28, C, c+32, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = D
	if D == 0 {
		E = e
		goto e
	}
	if base.B2i32(l1 == 0)|(t^1) != 0 {
		n = e
		goto k
	}
	af = Fn3536(m, d, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = af
k:
	if n != 0 {
		goto l
	}
	F = 0
m:
	al = i(*B(p.Add(a, v(u(l0))+20)))
	if al&1 != 0 {
		goto n
	}
	G = 524556
o:
	f = F
	H = G
p:
	w = *I(p.Add(a, v(u(c))+60))
	if l1|f == 0 {
		q = w
		goto b
	}
	if w != 0 {
		q = w
		goto b
	}
	if l1 != 0 {
		x = l1
		goto q
	}
	g = 0
	if d == g {
		o = g
		goto c
	}
	if f < 1 {
		o = g
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	an = Fn4026(m, am)
	a = m.M
	if an == 0 {
		o = g
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	K = Fn4798(m, ao, f+-1)
	a = m.M
	if K != 0 {
		goto r
	}
	L = 0
s:
	aq = *I(p.Add(a, v(u(d))+8))
	ar = Fn4028(m, aq)
	a = m.M
	o = L
c:
	x = o
q:
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 527519, 414, 334493)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l0)))
	av = Fn3501(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
	N = 1017381
u:
	*I(p.Add(a, v(u(c))+12)) = N
	*I(p.Add(a, v(u(c))+8)) = f
	if x != 0 {
		goto v
	}
	O = 1017381
w:
	*I(p.Add(a, v(u(c))+4)) = O
	*I(p.Add(a, u(c))) = av
	Fn2574(m, 60, H, 1422224, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(c))+60))
	q = ay
	goto b
h:
	h = l2
	goto i
j:
	l = Fn3536(m, d, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l == 0 {
		e = 0
		t = z
		goto d
	}
	A = 0
	Y = Fn4398(m, r, A, l, h, c+60)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = l
		H = 524557
		goto p
	}
	e = l
	t = A
	goto d
e:
	F = E
	goto m
l:
	ah = *I(p.Add(a, v(u(c))+28))
	ai = *I(p.Add(a, v(u(c))+60))
	aj = Fn4399(m, r, ah, n, h, ai, 724, 725)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = n
	goto e
n:
	G = 524557
	goto o
r:
	ap = Fn4798(m, K, g)
	a = m.M
	L = ap
	goto s
t:
	N = l2
	goto u
v:
	O = x
	goto w
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var y, K, c, L, N, O, P, d, z, A, Q, R, S, T, U, V i
	var W, X, e, n, f, Y, Z, aa, ab, o, ac, ad, ae, C, af, ag i
	var ah, ai, aj, ak, al, am, D, an, ao, g, q, r, ap, aq, ar, as i
	var s, at, au, av, E, aw, ax, ay, az, aA, t, aB, F, aC, aD, w i
	var x, G, aE, aF, aG, aH, aI, H, J, h, j, l, aJ, aK i
	_, _, _, _, _, _, _, _ = R, S, Y, ag, an, ap, ax, aC
	y = 0
	K = m.G0
	c = K - 112
	m.G0 = c
	L = Fn4149(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn3088(m, y, L, c+108, c+104, c+96, c+100)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	d = 0
j:
	z = c + 16 + d
	if 79 == d {
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 1))))
	if A != 0 {
		goto l
	}
k:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(Q)
	R = Fn9478(m, 878768+d)
	a = m.M
m:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 529967, 116, 37698)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 16
	Fn2574(m, 6, 121, 173727, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 0
n:
	J = 0
	h = H
	j = J
	l = J
b:
	Fn2711(m, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2603(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.G0 = c + 112
	return j
h:
	if l1 == 0 {
		e = y
		goto c
	}
	if l2 != -1 {
		e = l2
		goto c
	}
	X = Fn9478(m, l1)
	a = m.M
	e = X
c:
	n = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if f == -1 {
		g = n
		q = n
		goto d
	}
	Y = Fn2576(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn4140(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = Fn2718(m, l6, aa, l7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o != 0 {
		D = o
		goto e
	}
	ad = Fn4140(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = Fn3095(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto e
	}
	ag = Fn2580(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 529967, 134, 37698)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn4140(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2574(m, 6, 160, ak, 0)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		H = 0
		goto n
	}
a:
	return 0
i:
	S = Fn1105(m, c+16, 80, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	d = d + 1
	goto j
d:
	r = *I(p.Add(a, v(u(c))+104))
	if r == -1 {
		w = 0
		x = n
		goto f
	}
	ap = Fn2576(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn4140(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = Fn2612(m, l6, ar, l7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if s != 0 {
		F = s
		goto g
	}
	au = Fn4140(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = Fn3098(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if E != 0 {
		F = E
		goto g
	}
	ax = Fn2580(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 529967, 150, 37698)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 161, t, t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = g
	j = 0
	l = t
	goto b
e:
	an = Fn2578(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = o
	q = D
	goto d
f:
	G = *I(p.Add(a, v(u(c))+100))
	if G == 0 {
		goto o
	}
	aE = m.T0[G].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l4, l1, e, l3, q, x, l5, l6, l7)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = g
	j = aE
	l = w
	goto b
g:
	aC = Fn2578(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = s
	x = F
	goto f
o:
	aG = *I(p.Add(a, v(u(c))+96))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l4, l1, e, l3, q, x, l5)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	h = g
	j = aH
	l = w
	goto b
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, Y, c, Z, aa, e, f, g, b, h, ab, E, w, ac, ad, ae i
	var j, af, t, ag, ah, ai, aj, x, ak, k, al, am, an, y, ao, ap i
	var aq, ar, o, q, r, s, as, at, au, av, aw, F, ax, ay, az, aA i
	var aB, l, aC, G, z, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, H, J, aQ, K, A, aR, L, N, O, P, C, Q, aS i
	var R, D, aT, S, T, V, W, aU, aV, aW, aX, X i
	n = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = n
	e = Z
	f = n
	g = n
	b = n
	h = n
k:
	if l6 != 0 {
		goto l
	}
	E = -1
m:
	if E <= g {
		goto n
	}
	w = 0
	if l6 == w {
		j = w
		goto e
	}
	if g < 0 {
		j = w
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if ac <= g {
		j = 0
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+g<<2)), 0, 4)))
	j = ae
e:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	t = Fn5510(m, l0, c+8, c+12, j, aa, l7, l8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if ah != 0 {
		goto h
	}
	if t < e {
		o = e
		q = f
		r = b
		s = h
		goto d
	}
	if t == 0 {
		o = e
		q = f
		r = b
		s = h
		goto d
	}
	if t != e {
		goto f
	}
	if b == 0 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	x = 0
	ak = m.G0
	k = ak - 96
	m.G0 = k
	al = Fn1045(m, ai, k+48)
	a = m.M
	if al == x {
		y = x
		goto i
	}
	am = Fn1045(m, aj, k)
	a = m.M
	if am == 0 {
		y = x
		goto i
	}
	an = Fn3769(m, c+4, c, k+48, k)
	a = m.M
	y = an
i:
	m.G0 = k + 96
	if y == 0 {
		o = e
		q = f
		r = b
		s = h
		goto d
	}
	ao = *I(p.Add(a, v(u(c))+4))
	if 0 < ao {
		goto f
	}
	ap = *I(p.Add(a, u(c)))
	if ap <= 0 {
		o = e
		q = f
		r = b
		s = h
		goto d
	}
f:
	aq = *I(p.Add(a, v(u(c))+12))
	ar = *I(p.Add(a, v(u(c))+8))
	o = t
	q = aq
	r = j
	s = ar
d:
	e = o
	f = q
	g = g + 1
	b = r
	h = s
	goto k
j:
	m.G0 = c + 16
	return X
h:
	X = 0
	goto j
n:
	if b == 0 {
		goto c
	}
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < as) == 0 {
		goto h
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn5583(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*I(p.Add(a, u(l4))) = e
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = f
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn5583(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	F = 0
	*I(p.Add(a, u(l2))) = F
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 21, 1))))
	if ay&32 == F {
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	aA = *I(p.Add(a, v(u(l0))+100))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	if (az|aB)&4096 == 0 {
		goto c
	}
	l = 0
o:
	if l6 != 0 {
		goto p
	}
	G = -1
q:
	if G <= l {
		goto r
	}
	z = 0
	if l6 == z {
		d = z
		goto g
	}
	if l < 0 {
		d = z
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if aD <= l {
		d = 0
		goto g
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+l<<2)), 0, 4)))
	d = aF
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if aG == 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if aH == 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(b))+12))
	aJ = *I(p.Add(a, v(u(d))+12))
	aK = Fn5335(m, aI, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto a
	}
	aM = Fn5491(m, d, b, 90)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		goto a
	}
	aO = Fn5491(m, d, b, 770)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO == 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(d))+96))
	J = *I(p.Add(a, v(u(b))+92))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = 256
	A = aQ & K
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if A == aR&K {
		goto s
	}
	if A != 0 {
		goto t
	}
	L = 1
u:
	P = L
v:
	if 0 < P {
		goto a
	}
	C = *I(p.Add(a, v(u(d))+92))
	if C == 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+92))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	R = 256
	D = aS & R
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if D == aT&R {
		goto w
	}
	if D != 0 {
		goto x
	}
	S = 1
y:
	W = S
z:
	if W < 1 {
		goto a
	}
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
	if 0 < aU {
		goto A
	}
	*I(p.Add(a, u(l2))) = 0
c:
	X = base.B2i32(447 < e)
	goto j
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	E = ab
	goto m
b:
	return 0
r:
	*I(p.Add(a, u(l2))) = 0
	goto c
p:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	G = aC
	goto q
a:
	l = l + 1
	goto o
s:
	N = Fn1076(m, H, J)
	a = m.M
	if A != 0 {
		goto B
	}
	O = N
C:
	P = O
	goto v
t:
	L = -1
	goto u
B:
	O = 0 - N
	goto C
w:
	T = Fn1076(m, C, Q)
	a = m.M
	if D != 0 {
		goto D
	}
	V = T
E:
	W = V
	goto z
x:
	S = -1
	goto y
D:
	V = 0 - T
	goto E
A:
	*I(p.Add(a, u(l2))) = d
	aV = Fn5512(m, l0, d, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto c
	}
	aX = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = aX | 2
	goto c
}
func Fn5876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, d, z, A, C, e, D, o, q, E, F, f, G, H i
	var J, K, g, L, h, N, O, P, j, Q, r, R, S, T, U, k i
	var V, l, W, s, X, Y, Z, aa, t, w, ab, ac, n, ad, b i
	x = m.G0
	c = x - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if y == 0 {
		goto c
	}
	d = Fn3819(m, l1, 356095)
	a = m.M
	if d == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if z == 5 {
		goto f
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531769, 363, 132808)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 103, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
c:
	b = 1
	goto b
d:
	r = Fn3819(m, l1, 294005)
	a = m.M
	if r == 0 {
		goto e
	}
	R = Fn3847(m, r, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 531769, 388, 132808)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 103, k, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = k
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if o != 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(q) < 17 {
		goto i
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 531769, 369, 132808)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 118, f, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = f
		goto b
	}
a:
	return 0
h:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if H&2 == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531769, 375, 132808)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 524550, g, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = g
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4))) = q
	goto d
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4)))
	if h == N {
		goto k
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531769, 379, 132808)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 118, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = j
	goto b
k:
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+796, o, h)
	goto d
e:
	s = Fn3819(m, l1, 293991)
	a = m.M
	if s == 0 {
		goto c
	}
	X = Fn3847(m, s, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto l
	}
	t = 103
	w = 404
m:
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 531769, w, 132808)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, t, n, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = n
	goto b
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(l+-16) < 4294967281 {
		b = 0
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if W == l {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 4))) = 0
	*I(p.Add(a, v(u(l0))+64)) = l
	goto e
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if Z == aa {
		goto c
	}
	t = 105
	w = 408
	goto m
}
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, c, E, g, F, G, H, K, L, N, t, O, w, h i
	var P, x, Q, R, S, T, U, V, y, W, X, Y, f, k, d, Z i
	var l, aa, z, n, ab, o, e, ac, ad, ae, af, q, r, ag, ah, ai i
	var aj, ak, al, A i
	var s, am, an, ao, ap, B, aq, ar j
	_, _, _, _ = R, T, X, ag
	C = m.G0
	b = C - 128
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn5701(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = g
	if c == g {
		A = g
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = l2
	if l2 == 0 {
		goto f
	}
	if l2&1 == 0 {
		goto c
	}
f:
	F = *I(p.Add(a, v(u(l0))+260))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if G == 0 {
		goto c
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = s
	*J(p.Add(a, v(u(b))+32)) = s
	H = Fn3888(m, b+32, l5, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+260))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	t = *I(p.Add(a, u(l0)))
	if t != 0 {
		goto g
	}
	w = 0
h:
	h = m.T0[N].(func(*base.Module, i, i, i, i, i) i)(m, c, 2266, b+32, w, l0+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+124)) = h
	x = Fn2557(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x&-8388608 != 75497472 {
		goto i
	}
	switch x&8388607 + -101 {
	case 0, 3:
		goto j
	default:
	}
i:
	if h != 0 {
		goto k
	}
c:
	T = Fn1260(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 0
	r = 1
d:
	ag = Fn1260(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(b))+124))
	aj = *I(p.Add(a, v(u(l0))+260))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	m.T0[ak].(func(*base.Module, i))(m, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = r
e:
	m.G0 = b + 128
	return A
a:
	return 0
k:
	V = *I(p.Add(a, v(u(l0))+260))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if y == 0 {
		goto l
	}
	m.T0[y].(func(*base.Module, i, i))(m, h, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	X = Fn1260(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 2
	f = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(f))+8)) = b + 28
	*I(p.Add(a, v(u(f))+4)) = 1
	*I(p.Add(a, u(f))) = 392301
	k = 0
	d = b + 8
	Z = *I(p.Add(a, v(u(l0))+260))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if l == k {
		z = k
		goto m
	}
	aa = Fn9478(m, l)
	a = m.M
	z = aa
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = z
	*I(p.Add(a, v(u(d))+8)) = l
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = 390063
	n = b + 24
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = ab
	o = b + 16
	am = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = am
	an = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+52)) = an
	e = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = 4
	*I(p.Add(a, v(u(e))+8)) = b + 124
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 436237
	ac = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = ac
	ao = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ao
	ap = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+72)) = ap
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = B
	ad = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = ad
	aq = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = aq
	ar = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+92)) = ar
	ae = m.T0[l3].(func(*base.Module, i, i) i)(m, b+32, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = k
	r = ae
	goto d
b:
	q = c
	r = 0
	goto d
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = O
	goto h
j:
	R = Fn2580(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, c, S, T, U, V, k, t, W, w, x, X, g, d, y i
	var h, l, n, z, Y, A, Z, j, e, aa, C, ab, ac, ad, ae, D i
	var E, F, o, G, af, ag, ah, q, ai, aj, r, ak, H, al, am, an i
	var K, ao, L, ap, aq, ar, N, O, P, as, Q, s i
	f = l1
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if S == 0 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if T&16 == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(l0))+28))
	V = *I(p.Add(a, v(u(l0))+20))
	y = U
	h = V
h:
	l = *I(p.Add(a, v(u(l0))+24))
	if f != -1 {
		goto i
	}
	j = l
	e = h
j:
	if j == e {
		goto k
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if aa != 1 {
		goto l
	}
	C = j - e
	ab = *I(p.Add(a, v(u(l0))+64))
	ac = Fn9405(m, e, 1, C, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != C {
		s = -1
		goto c
	}
d:
	*I(p.Add(a, v(u(l0))+28)) = y
	*I(p.Add(a, v(u(l0))+20)) = h
	*I(p.Add(a, v(u(l0))+24)) = h
k:
	if f == -1 {
		goto m
	}
	Q = f
n:
	s = Q
c:
	m.G0 = c + 16
	return s
a:
	s = -1
	goto c
g:
	k = 0
	*I(p.Add(a, v(u(l0))+16)) = k
	*J(p.Add(a, v(u(l0))+8)) = 0
	t = *I(p.Add(a, v(u(l0))+52))
	if u(t) < 9 {
		g = k
		d = k
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if W != 1 {
		goto o
	}
	w = *I(p.Add(a, v(u(l0))+32))
	g = w + t + -1
	d = w
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 16
	*I(p.Add(a, v(u(l0))+28)) = g
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	y = g
	h = d
	goto h
o:
	x = *I(p.Add(a, v(u(l0))+56))
	X = *I(p.Add(a, v(u(l0))+60))
	g = x + X + -1
	d = x
	goto e
i:
	if l != 0 {
		z = l
		goto p
	}
	*I(p.Add(a, v(u(l0))+28)) = c + 16
	n = c + 15
	*I(p.Add(a, v(u(l0))+20)) = n
	*I(p.Add(a, v(u(l0))+24)) = n
	z = n
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(f)
	Y = *I(p.Add(a, v(u(l0))+24))
	A = Y + 1
	*I(p.Add(a, v(u(l0))+24)) = A
	Z = *I(p.Add(a, v(u(l0))+20))
	j = A
	e = Z
	goto j
l:
	ae = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ae
	D = *I(p.Add(a, v(u(l0))+68))
	if D == 0 {
		goto f
	}
	E = j
	F = e
	o = D
q:
	G = *I(p.Add(a, v(u(l0))+32))
	af = *I(p.Add(a, v(u(l0))+52))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	q = m.T0[ah].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, o, l0+72, F, E, c+4, G, G+af, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(c))+4))
	r = *I(p.Add(a, v(u(l0))+20))
	if aj == r {
		goto a
	}
	if q != 3 {
		goto r
	}
	ak = *I(p.Add(a, v(u(l0))+24))
	H = ak - r
	al = *I(p.Add(a, v(u(l0))+64))
	am = Fn9405(m, r, 1, H, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != H {
		goto a
	}
	goto d
b:
	return 0
f:
	Fn8163(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto f
r:
	if 1 < u(q) {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+32))
	ao = *I(p.Add(a, v(u(c))+8))
	L = ao - K
	ap = *I(p.Add(a, v(u(l0))+64))
	aq = Fn9405(m, K, 1, L, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != L {
		goto a
	}
	if q != 1 {
		goto d
	}
	N = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l0))+20)) = N
	O = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+28)) = O
	P = *I(p.Add(a, v(u(l0))+68))
	if P != 0 {
		E = O
		F = N
		o = P
		goto q
	}
	goto s
m:
	Q = 0
	goto n
}
func Fn8766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, c, V, W, g, d, o, q, r, s, t, w, x, k, y, z i
	var X, Y, A, Z, aa, C, ab, ac, D, ad, ae, E, af, ag, F, ah i
	var ai, G, aj, ak, al, am, e, an, K, L, N, O, P, Q, l, n i
	var ao, ap, R, T, aq, ar i
	var f, as, at j
	U = m.G0
	c = U - 80
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(V) < 32 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+8))
	g = 0
	d = c + 56
c:
	o = -48
	q = W + g
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+1)), 0, 1))))
	if u(r+o) < 10 {
		goto d
	}
	s = -87
e:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u(t+-48) < 10 {
		goto f
	}
	w = 9
g:
	x = s + r + (w+t)<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(x)
	k = d + 1
	y = g + 2
	if y != 32 {
		g = y
		d = k
		goto c
	}
	z = d + 8
	if u(z) <= u(c+64) {
		goto h
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	*B(p.Add(a, v(u(c))+64)) = b(x)
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(X)
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 65, 1))))
	A = d + 7
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, v(u(c))+65)) = b(Z)
	*B(p.Add(a, u(A))) = b(Y)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 66, 1))))
	C = d + 6
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, v(u(c))+66)) = b(ab)
	*B(p.Add(a, u(C))) = b(aa)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	D = d + 5
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, v(u(c))+67)) = b(ad)
	*B(p.Add(a, u(D))) = b(ac)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	E = d + 4
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, v(u(c))+68)) = b(af)
	*B(p.Add(a, u(E))) = b(ae)
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 1))))
	F = d + 3
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, v(u(c))+69)) = b(ah)
	*B(p.Add(a, u(F))) = b(ag)
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 70, 1))))
	G = d + 2
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, v(u(c))+70)) = b(aj)
	*B(p.Add(a, u(G))) = b(ai)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, v(u(c))+71)) = b(al)
	*B(p.Add(a, u(k))) = b(ak)
h:
	am = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 2))) = h(am)
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	*J(p.Add(a, v(u(c))+16)) = f
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, u(c))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	*J(p.Add(a, v(u(c))+8)) = at
	e = Fn9423(m, c+16, 42, 867410, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = L + e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(N) <= u(O) {
		R = K
		T = L
		goto i
	}
	P = O << 1
	Q = N + 992
	if u(Q) < u(P) {
		goto j
	}
	l = Q
k:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, K, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto l
	}
	ap = *I(p.Add(a, v(u(l1))+4))
	R = n
	T = ap
i:
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, R+T, c+16, e)
m:
	aq = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aq + e
b:
	m.G0 = c + 80
	return
l:
	Fn9185(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = o
	goto e
f:
	w = 0
	goto g
a:
	return
j:
	l = P
	goto k
}
func Fn11974(m *base.Module, l0 float64) float64 {
	a := m.M
	var e, l, n j
	var H, o, q, g, I i
	var r, b, s, t, f, J, K, w, x, y, L, N, O, P, Q, R d
	var S, T, U, z, V, A, B, W, X, Y, c, C, E, F, h, Z d
	var aa, ab, ac, ad, ae, af, G d
	_, _ = H, I
	e = base.I64_reinterpret_f64(l0)
	if !(581272283906047 < v(e+-4606800540372828160)) {
		H = 0
		r = *D(p.Add(a, base.MemoryEA(m, 0, 9823888, 8)))
		b = base.F64_add(l0, d(-1))
		s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
		t = base.F64_mul(r, s)
		f = base.F64_mul(b, b)
		J = *D(p.Add(a, base.MemoryEA(m, 0, 9823960, 8)))
		K = *D(p.Add(a, k[13]))
		w = base.F64_mul(f, base.F64_add(base.F64_mul(b, J), K))
		x = base.F64_add(t, w)
		y = base.F64_mul(f, f)
		L = *D(p.Add(a, base.MemoryEA(m, 0, 9824024, 8)))
		N = *D(p.Add(a, k[14]))
		O = *D(p.Add(a, k[15]))
		P = *D(p.Add(a, k[16]))
		Q = *D(p.Add(a, k[17]))
		R = *D(p.Add(a, k[18]))
		S = *D(p.Add(a, k[19]))
		T = *D(p.Add(a, k[20]))
		U = *D(p.Add(a, k[12]))
		return base.F64_add(x, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(b, L), N)), base.F64_add(base.F64_mul(b, O), P))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(b, Q), R)), base.F64_add(base.F64_mul(b, S), T)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, s), r), base.F64_mul(b, U)), base.F64_add(w, base.F64_sub(t, x)))))
	}
	o = base.I32_wrap_i64(j(v(e) >> 48))
	if 4294934559 < u(o+-32752) {
		l = e
		goto a
	}
	if base.F64_ne(l0, d(0)) != 0 {
		goto c
	}
	return math.Float64frombits(v(0xfff0000000000000))
b:
	return G
a:
	n = l + -4604367669032910848
	g = base.I32_wrap_i64(j(v(n)>>46)) & 63 << 4
	V = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 9824040, 8)))
	A = base.F64_add(V, base.F64_convert_i32_s(base.I32_wrap_i64(n>>52)))
	I = 0
	B = *D(p.Add(a, base.MemoryEA(m, 0, 9823888, 8)))
	W = *D(p.Add(a, v(u(g))+v(k[6])))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 9825056, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 9825064, 8)))
	c = base.F64_mul(W, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(l-n&-4503599627370496), X), Y))
	C = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	E = base.F64_mul(B, C)
	F = base.F64_add(A, E)
	h = base.F64_mul(c, c)
	Z = *D(p.Add(a, base.MemoryEA(m, 0, 9823944, 8)))
	aa = *D(p.Add(a, k[7]))
	ab = *D(p.Add(a, k[8]))
	ac = *D(p.Add(a, k[9]))
	ad = *D(p.Add(a, k[10]))
	ae = *D(p.Add(a, k[11]))
	af = *D(p.Add(a, k[12]))
	G = base.F64_add(F, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(c, Z), aa)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(c, ab), ac)), base.F64_add(base.F64_mul(c, ad), ae)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, C), B), base.F64_mul(af, c)), base.F64_add(E, base.F64_sub(A, F)))))
	goto b
c:
	if e == 9218868437227405312 {
		G = l0
		goto b
	}
	if e < 0 {
		goto d
	}
	q = 32752
	if o&q != q {
		goto e
	}
d:
	z = base.F64_sub(l0, l0)
	return base.F64_div(z, z)
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, d(4.503599627370496e+15))) + -234187180623265792
	goto a
}
func Fn13124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, l, c, z, A, C, e, D, E, n, F, G, K, o, q, L i
	var N, O, P, Q, R, S, T, V, W, X, Y, Z, aa, ab, ac, ad i
	var r, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, d, ap, aq, f i
	var ar, as, at, au, av, aw, s, g, t, w, k, ax, ay, az, aA, aB i
	var aC, aD, x, aE, aF j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = l1
	*I(p.Add(a, v(u(l0))+156)) = l1
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 2))) = h(y)
	l = *I(p.Add(a, v(u(l1))+24))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	*I(p.Add(a, v(u(l0))+152)) = c
	z = *I(p.Add(a, v(u(l1))+12))
	if z != 0 {
		e = 1
		goto c
	}
	A = i(*B(p.Add(a, v(u(l1))+16)))
	if A != 0 {
		e = 1
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1688, 1))))
	e = C
c:
	D = e & 1
	*B(p.Add(a, v(u(l0))+105)) = b(D)
	if c == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(l0))+136)) = E
	n = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l0))+132)) = n
	*I(p.Add(a, v(u(l0))+112)) = n
	F = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+116)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if G == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	if K != 0 {
		goto b
	}
	aC = *J(p.Add(a, v(u(l1))+28))
	*J(p.Add(a, v(u(l0))+112)) = aC
b:
	L = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+120)) = L
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 308, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 324, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 328, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = Y
	*I(p.Add(a, v(u(l0))+48)) = T
	*I(p.Add(a, v(u(l0))+44)) = P
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+98)) = b(ac)
	r = *I(p.Add(a, v(u(l0))+156))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 208, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+104)) = b(ag)
	ai = i(*B(p.Add(a, v(u(l1))+100)))
	aj = i(u(ai)>>5) & 1
	*B(p.Add(a, v(u(l0))+107)) = b(aj)
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 348, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+44))
	aD = j(*U(p.Add(a, base.MemoryEA(m, v(u(ao)), 88, 4))))
	x = base.I64_extend_i32_u(am) * aD
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto f
	}
	d = base.I32_wrap_i64(x)
g:
	*I(p.Add(a, v(u(l0))+80)) = d
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 340, 4)))
	f = m.T0[aq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l1))+100))
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 168, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	switch av + -1 {
	case 0, 1, 2:
		s = f
		goto d
	default:
		g = f
	case 8:
		goto h
	}
i:
	if u(d) < u(g) {
		goto j
	}
	t = d
k:
	*I(p.Add(a, v(u(l0))+80)) = t
	w = *I(p.Add(a, v(u(l0))+156))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 332, 4)))
	if ay != 4 {
		goto l
	}
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))) = b(az)
l:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 209, 1))))
	if aA != 0 {
		goto m
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 8)))
	*J(p.Add(a, v(u(k))+104)) = aE & (aF ^ -1)
m:
	aB = 1
	*B(p.Add(a, v(u(l0))+103)) = b(aB)
	return
e:
	o = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+132)) = o
	*I(p.Add(a, v(u(l0))+112)) = o
	q = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+136)) = q
	*I(p.Add(a, v(u(l0))+116)) = q
	goto b
a:
	return
f:
	d = -1
	goto g
d:
	g = s + as<<26>>31
	goto i
h:
	s = f + 1
	goto d
j:
	t = g
	goto k
}
func Fn13420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, g, w, x, y, z, A, h, C, k, D, E, l, F, G i
	var H, n, K, L, N, O, o, P, Q, R, S, T, U, d, V, W i
	var X, Y, q, Z, aa, ab, ac, r, ad, ae, af, e, ag, ah, f, ai i
	var aj, ak i
	var s, al, am j
	t = m.G0
	c = t - 64
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(g)
	*B(p.Add(a, v(u(c))+36)) = b(g)
	*I(p.Add(a, v(u(c))+32)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 160, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if (y|A)&1 == 0 {
		goto f
	}
	e = 1
e:
	ag = i(*B(p.Add(a, v(u(c))+56)))
	if ag != 1 {
		goto c
	}
	ah = i(*B(p.Add(a, v(u(c))+36)))
	if ah&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+32))
	if f == 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	m.T0[aj].(func(*base.Module, i))(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
c:
	m.G0 = c + 64
	return e
g:
	Y = *I(p.Add(a, v(u(c))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if q == 0 {
		goto h
	}
	Z = *I(p.Add(a, u(c)))
	m.T0[q].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto i
	}
h:
	ac = *I(p.Add(a, v(u(c))+28))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if r == 0 {
		e = l
		goto e
	}
	ad = *I(p.Add(a, v(u(c))+16))
	m.T0[r].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto j
	}
	e = l
	goto e
a:
	S = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if T != 1 {
		goto d
	}
	U = i(*B(p.Add(a, v(u(c))+36)))
	if U&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+32))
	if d == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	m.T0[W].(func(*base.Module, i))(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
b:
	return 0
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if h != 0 {
		goto k
	}
	k = 1016608
l:
	*I(p.Add(a, v(u(c))+28)) = 9780968
	*I(p.Add(a, v(u(c))+24)) = 5071
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = 9781020
	*I(p.Add(a, v(u(c))+8)) = 5072
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 1432, 8)))
	l = Fn28922(m, c+32, c+16, c, l1, i(u(base.I32_wrap_i64(s))>>19)&112|base.I32_wrap_i64(j(v(s)>>30))&4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	goto g
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 140, 4)))
	k = C
	goto l
m:
	G = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if n == 0 {
		goto n
	}
	K = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto o
	}
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if o == 0 {
		goto p
	}
	P = *I(p.Add(a, v(u(c))+16))
	m.T0[o].(func(*base.Module, i))(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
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
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, c, e, a6, B, C, a7, D, a8, al, a9, E, ba, am, bb, l i
	var bc, n, an, ao, ap, F, aq, bd, be, ar, as, bf, G, f, bg, H i
	var bh, at, bi, J, bj, au, bk, o, bl, q, av, aw, ax, K, ay, bm i
	var g, bn, L, bo, az, bp, N, bq, aA, br, r, bs, s, aB, aC, aD i
	var O, aE, bt, P, bu, Q, bv, aF, bw, R, bx, aG, by, t, bz, w i
	var aH, aI, aJ, T, aK, bA, bB, aL, bC, aM, U, ae, af, h, ag, ah i
	var ai, aN, V, W, bD, X, bE, aO, bF, Y, bG, aP, bH, x, bI, y i
	var aQ, aR, aS, Z, aT, b, bJ, k, aj, aU, ak, bK, bL, aa, bM, ab i
	var bN, aV, bO, ac, bP, aW, bQ, z, bR, A, aX, aY, aZ, ad, a0, a1 i
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, a2, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, a3 i
	var a4, d i
	var cm j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, ba, bh, bj, bo, bq, bv, bx, bE, bG, bK, bN, bP, bS
	a5 = m.G0
	c = a5 - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l0
	e = 1
	a6 = base.I32_div_s(l1-l0, i(36))
	switch a6 {
	case 0, 1:
		d = e
		goto a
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
	aL = l0 + 72
	Fn15366(m, l0, l0+36, aL)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	aM = l0 + 108
	if aM == l1 {
		d = e
		goto a
	}
	U = c + 32
	af = aL
	ag = aM
	ai = 0
	ae = af
	h = ag
	ah = ai
o:
	aN = 24
	V = h + aN
	W = ae + aN
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	bE = base.B2i32(X < 0)
	if X < 0 {
		goto p
	}
	aO = V
q:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	bG = base.B2i32(Y < 0)
	if Y < 0 {
		goto r
	}
	aP = W
s:
	bH = *I(p.Add(a, v(u(W))+4))
	if Y < 0 {
		goto t
	}
	x = Y
u:
	bI = *I(p.Add(a, v(u(V))+4))
	if X < 0 {
		goto v
	}
	y = X
w:
	if u(x) < u(y) {
		goto x
	}
	aQ = y
y:
	aR = Fn9463(m, aO, aP, aQ)
	a = m.M
	if aR != 0 {
		Z = aR
		goto c
	}
	if y == x {
		Z = 0
		goto c
	}
	if u(y) < u(x) {
		goto z
	}
	aS = 1
A:
	Z = aS
c:
	aT = 0
	if -1 < base.I32_extend8_s(base.B2i32(aT < Z)-base.B2i32(Z < aT)) {
		a3 = ah
		goto d
	}
	b = Fn15512(m, c+8, h)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	aj = ae
	ak = h
	k = aj
	aU = ak
B:
	bK = Fn15324(m, aU, k)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto e
	}
	if k != l0 {
		goto C
	}
	a1 = l0
D:
	bS = Fn15324(m, a1, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto e
	}
	a2 = ah + 1
	if a2 != 8 {
		goto E
	}
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < b4 {
		goto F
	}
	b5 = *I(p.Add(a, v(u(b))+24))
	b6 = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
F:
	b7 = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < b7 {
		goto G
	}
	b8 = *I(p.Add(a, v(u(b))+12))
	b9 = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
G:
	ca = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ca {
		goto H
	}
	cb = *I(p.Add(a, u(b)))
	cc = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
H:
	d = base.B2i32(h+36 == l1)
a:
	m.G0 = c + 64
	return d
n:
	Fn15367(m, l0, l0+36, l0+72, l0+108, l1+-36)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	d = e
	goto a
m:
	*I(p.Add(a, v(u(c))+8)) = l0
	ar = l0 + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ar
	as = l0 + 72
	*I(p.Add(a, v(u(c))+56)) = as
	*I(p.Add(a, v(u(c))+52)) = l1 + -36
	Fn15366(m, l0, ar, as)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	G = l1 + -12
	f = l0 + 96
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	bh = base.B2i32(H < 0)
	if H < 0 {
		goto I
	}
	at = G
J:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	bj = base.B2i32(J < 0)
	if J < 0 {
		goto K
	}
	au = f
L:
	bk = *I(p.Add(a, v(u(f))+4))
	if J < 0 {
		goto M
	}
	o = J
N:
	bl = *I(p.Add(a, v(u(G))+4))
	if H < 0 {
		goto O
	}
	q = H
P:
	if u(o) < u(q) {
		goto Q
	}
	av = q
R:
	aw = Fn9463(m, at, au, av)
	a = m.M
	if aw != 0 {
		K = aw
		goto f
	}
	if q == o {
		K = 0
		goto f
	}
	if u(q) < u(o) {
		goto S
	}
	ax = 1
T:
	K = ax
f:
	ay = 0
	if -1 < base.I32_extend8_s(base.B2i32(ay < K)-base.B2i32(K < ay)) {
		d = e
		goto a
	}
	Fn15365(m, c+56, c+52)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	g = l0 + 60
	bn = *I(p.Add(a, u(f)))
	L = i(*S(p.Add(a, v(u(f))+11)))
	bo = base.B2i32(L < 0)
	if L < 0 {
		goto U
	}
	az = f
V:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	bq = base.B2i32(N < 0)
	if N < 0 {
		goto W
	}
	aA = g
X:
	br = *I(p.Add(a, v(u(g))+4))
	if N < 0 {
		goto Y
	}
	r = N
Z:
	bs = *I(p.Add(a, v(u(f))+4))
	if L < 0 {
		goto aa
	}
	s = L
ab:
	if u(r) < u(s) {
		goto ac
	}
	aB = s
ad:
	aC = Fn9463(m, az, aA, aB)
	a = m.M
	if aC != 0 {
		O = aC
		goto g
	}
	if s == r {
		O = 0
		goto g
	}
	if u(s) < u(r) {
		goto ae
	}
	aD = 1
af:
	O = aD
g:
	aE = 0
	if -1 < base.I32_extend8_s(base.B2i32(aE < O)-base.B2i32(O < aE)) {
		d = e
		goto a
	}
	Fn15365(m, c+60, c+56)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	P = l0 + 24
	bu = *I(p.Add(a, u(g)))
	Q = i(*S(p.Add(a, v(u(g))+11)))
	bv = base.B2i32(Q < 0)
	if Q < 0 {
		goto ag
	}
	aF = g
ah:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	bx = base.B2i32(R < 0)
	if R < 0 {
		goto ai
	}
	aG = P
aj:
	by = *I(p.Add(a, v(u(P))+4))
	if R < 0 {
		goto ak
	}
	t = R
al:
	bz = *I(p.Add(a, v(u(g))+4))
	if Q < 0 {
		goto am
	}
	w = Q
an:
	if u(t) < u(w) {
		goto ao
	}
	aH = w
ap:
	aI = Fn9463(m, aF, aG, aH)
	a = m.M
	if aI != 0 {
		T = aI
		goto h
	}
	if w == t {
		T = 0
		goto h
	}
	if u(w) < u(t) {
		goto aq
	}
	aJ = 1
ar:
	T = aJ
h:
	aK = 0
	if -1 < base.I32_extend8_s(base.B2i32(aK < T)-base.B2i32(T < aK)) {
		d = e
		goto a
	}
	Fn15365(m, c+8, c+60)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	d = e
	goto a
l:
	Fn15366(m, l0, l0+36, l1+-36)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	d = e
	goto a
k:
	*I(p.Add(a, v(u(c))+44)) = l1 + -36
	B = l1 + -12
	C = l0 + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	a8 = base.B2i32(D < 0)
	if D < 0 {
		goto as
	}
	al = B
at:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	ba = base.B2i32(E < 0)
	if E < 0 {
		goto au
	}
	am = C
av:
	bb = *I(p.Add(a, v(u(C))+4))
	if E < 0 {
		goto aw
	}
	l = E
ax:
	bc = *I(p.Add(a, v(u(B))+4))
	if D < 0 {
		goto ay
	}
	n = D
az:
	if u(l) < u(n) {
		goto aA
	}
	an = n
aB:
	ao = Fn9463(m, al, am, an)
	a = m.M
	if ao != 0 {
		F = ao
		goto i
	}
	if n == l {
		F = 0
		goto i
	}
	if u(n) < u(l) {
		goto aC
	}
	ap = 1
aD:
	F = ap
i:
	aq = 0
	if -1 < base.I32_extend8_s(base.B2i32(aq < F)-base.B2i32(F < aq)) {
		d = e
		goto a
	}
	Fn15365(m, c+48, c+44)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	d = e
	goto a
as:
	al = a7
	goto at
au:
	am = a9
	goto av
aw:
	l = bb
	goto ax
ay:
	n = bc
	goto az
aA:
	an = l
	goto aB
aC:
	ap = -1
	goto aD
b:
	return 0
I:
	at = bg
	goto J
K:
	au = bi
	goto L
M:
	o = bk
	goto N
O:
	q = bl
	goto P
Q:
	av = o
	goto R
S:
	ax = -1
	goto T
U:
	az = bn
	goto V
W:
	aA = bp
	goto X
Y:
	r = br
	goto Z
aa:
	s = bs
	goto ab
ac:
	aB = r
	goto ad
ae:
	aD = -1
	goto af
ag:
	aF = bu
	goto ah
ai:
	aG = bw
	goto aj
ak:
	t = by
	goto al
am:
	w = bz
	goto an
ao:
	aH = t
	goto ap
aq:
	aJ = -1
	goto ar
aE:
	d = 1
	goto a
d:
	a4 = h + 36
	if a4 != l1 {
		af = h
		ag = a4
		ai = a3
		ae = af
		h = ag
		ah = ai
		goto o
	}
	goto aE
p:
	aO = bD
	goto q
r:
	aP = bF
	goto s
t:
	x = bH
	goto u
v:
	y = bI
	goto w
x:
	aQ = x
	goto y
z:
	aS = -1
	goto A
e:
	bU = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bV {
		goto aF
	}
	bW = *I(p.Add(a, v(u(b))+24))
	bX = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
aF:
	bY = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < bY {
		goto aG
	}
	bZ = *I(p.Add(a, v(u(b))+12))
	b0 = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
aG:
	b1 = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < b1 {
		goto aH
	}
	b2 = *I(p.Add(a, u(b)))
	b3 = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
aH:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto b
C:
	aa = k + -12
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	bN = base.B2i32(ab < 0)
	if ab < 0 {
		goto aI
	}
	aV = U
aJ:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	bP = base.B2i32(ac < 0)
	if ac < 0 {
		goto aK
	}
	aW = aa
aL:
	bQ = *I(p.Add(a, v(u(aa))+4))
	if ac < 0 {
		goto aM
	}
	z = ac
aN:
	bR = *I(p.Add(a, v(u(U))+4))
	if ab < 0 {
		goto aO
	}
	A = ab
aP:
	if u(z) < u(A) {
		goto aQ
	}
	aX = A
aR:
	aY = Fn9463(m, aV, aW, aX)
	a = m.M
	if aY != 0 {
		ad = aY
		goto j
	}
	if A == z {
		ad = 0
		goto j
	}
	if u(A) < u(z) {
		goto aS
	}
	aZ = 1
aT:
	ad = aZ
j:
	a0 = 0
	if base.I32_extend8_s(base.B2i32(a0 < ad)-base.B2i32(ad < a0)) < 0 {
		aj = k + -36
		ak = k
		k = aj
		aU = ak
		goto B
	}
	a1 = k
	goto D
aI:
	aV = bM
	goto aJ
aK:
	aW = bO
	goto aL
aM:
	z = bQ
	goto aN
aO:
	A = bR
	goto aP
aQ:
	aX = z
	goto aR
aS:
	aZ = -1
	goto aT
E:
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cd {
		goto aU
	}
	ce = *I(p.Add(a, v(u(b))+24))
	cf = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
aU:
	cg = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < cg {
		goto aV
	}
	ch = *I(p.Add(a, v(u(b))+12))
	ci = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
aV:
	cj = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < cj {
		goto aW
	}
	ck = *I(p.Add(a, u(b)))
	cl = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
aW:
	a3 = a2
	goto d
}
func Fn17382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, n, E, F, G, o, H, J, q, r, K, L, N, O, s i
	var P, Q, R, S, T, t, U, f, V, w, W, X, Y, x, Z, aa i
	var y, ab, g, ac, ad, ae, h, af, ag, ah, ai, aj, ak, al, z, am i
	var an, A, ao, k, ap, aq, ar, C, as, d, at, au, l, av, aw, ax i
	var e i
	var ay, az, aA, aB j
	_ = aj
	D = m.G0
	c = D - 48
	m.G0 = c
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(n)
	*B(p.Add(a, v(u(c))+20)) = b(n)
	*I(p.Add(a, v(u(c))+16)) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	F = Fn17311(m, E, 0, l1, 11181, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto g
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o == 0 {
		goto h
	}
f:
	d = 0
d:
	at = i(*B(p.Add(a, v(u(c))+40)))
	if at != 1 {
		e = d
		goto c
	}
	au = i(*B(p.Add(a, v(u(c))+20)))
	if au&1 != 0 {
		e = d
		goto c
	}
	l = *I(p.Add(a, v(u(c))+16))
	if l == 0 {
		e = d
		goto c
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	m.T0[aw].(func(*base.Module, i))(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 48
	return e
b:
	ac = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if ad != 1 {
		goto e
	}
	ae = i(*B(p.Add(a, v(u(c))+20)))
	if ae&1 != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(c))+16))
	if h == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	m.T0[ag].(func(*base.Module, i))(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	ai = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto i
	}
	m.ExcPending = 1
a:
	return 0
j:
	V = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if w == 0 {
		goto k
	}
	W = *I(p.Add(a, u(c)))
	m.T0[w].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto l
	}
k:
	if K == 0 {
		d = l1
		goto d
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x != 0 {
		goto f
	}
	Z = *I(p.Add(a, v(u(l0))+44))
	aa = i(*B(p.Add(a, v(u(l0))+40)))
	if aa != 1 {
		goto m
	}
	y = 0
	*I(p.Add(a, v(u(l0))+36)) = y
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	ab = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ab)
	a = m.M
m:
	g = 0
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+28)) = g
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = Z
	d = l0 + 24
	goto d
h:
	S = *I(p.Add(a, v(u(l0))+44))
	T = i(*B(p.Add(a, v(u(l0))+40)))
	if T != 1 {
		goto n
	}
	t = 0
	*I(p.Add(a, v(u(l0))+36)) = t
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	U = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, U)
	a = m.M
n:
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = S
	d = l0 + 24
	goto d
g:
	H = *I(p.Add(a, v(u(l0))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 16044356
	*I(p.Add(a, v(u(c))+12)) = 9780912
	*I(p.Add(a, v(u(c))+8)) = 5069
	*I(p.Add(a, u(c))) = 5070
	r = 1
	K = Fn28891(m, c+16, l1, r, r, 11181, 0, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto j
	}
	N = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if s == 0 {
		goto o
	}
	P = *I(p.Add(a, u(c)))
	m.T0[s].(func(*base.Module, i))(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = c
	aj = Fn9042(m, i(aA))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn25232(m, 11181)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto q
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(z)
	if z != 0 {
		C = 0
		goto r
	}
	am = *I(p.Add(a, v(u(l0))+44))
	an = i(*B(p.Add(a, v(u(l0))+40)))
	if an != 1 {
		goto s
	}
	A = 0
	*I(p.Add(a, v(u(l0))+36)) = A
	*B(p.Add(a, v(u(l0))+40)) = b(A)
	ao = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ao)
	a = m.M
s:
	k = 0
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	*I(p.Add(a, v(u(l0))+36)) = k
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = am
	C = l0 + 24
r:
	Fn9043(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = C
	goto c
q:
	ap = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		{
			m.ExcTag = u(ap)
			m.ExcVals[0] = v(aB)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, K, h, L, N, O, P, k, Q, R, l, S, T, n, U, V i
	var W, X, Y, Z, o, q, aa, ab, ac, ad, ae, af, ag, ah, b, d i
	var r, s, ai, aj, ak, al, am, t, an, w, e, ao, ap, x, aq, ar i
	var as, at, au, av, aw, y, ax, ay, az, aA, aB, c, aC, aD, z, f i
	var A, aE, C, D, E, aF, g, F j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if G != 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 102, 1))))
	if K&1 == 0 {
		goto f
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = O
f:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	if A == 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	l = m.T0[R].(func(*base.Module, i, i) i)(m, k, base.I32_wrap_i64(A)<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = l
	T = *I(p.Add(a, v(u(l0))+200))
	n = T << 2
	if n == 0 {
		goto g
	}
	base.MemoryFill(m, l, i(0), n)
g:
	aE = *J(p.Add(a, v(u(l0))+200))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = aE
	U = *I(p.Add(a, v(u(l0))+120))
	if U == 0 {
		goto h
	}
	Fn18089(m, l0, l1, l0+120, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	W = *I(p.Add(a, v(u(l0))+144))
	if W == 0 {
		goto i
	}
	Fn18089(m, l0, l1, l0+144, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	Y = *I(p.Add(a, v(u(l0))+168))
	if Y == 0 {
		goto j
	}
	Fn18089(m, l0, l1, l0+168, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	o = *I(p.Add(a, v(u(l0))+192))
	if o == 0 {
		goto k
	}
	q = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, q, o, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l1))+36))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+af<<2)), 0, 4))) = ac
k:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 267, 1))))
	if ag != 1 {
		goto b
	}
	C = *J(p.Add(a, v(u(l0))+240))
	if C == 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+216))
	b = 32
	D = 0
	d = ah
	E = C
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+b+-4)), 0, 4)))
	if r == 0 {
		w = d
		g = E
		goto m
	}
	s = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, s, r, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l1))+36))
	t = *I(p.Add(a, v(u(l0))+216))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am+an<<2)), 0, 4))) = ak
	aF = *J(p.Add(a, v(u(l0))+240))
	w = t
	g = aF
m:
	F = D + 1
	if v(F) < v(g) {
		b = b + 48
		D = F
		d = w
		E = g
		goto l
	}
b:
	e = 1
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 1))))
	if ao != e {
		goto c
	}
	ap = i(*B(p.Add(a, v(u(l1))+12)))
	if ap&4 == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l1))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 160, 4)))
	m.T0[ar].(func(*base.Module, i))(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = 26
	at = Fn17698(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	if aD&4096 != 0 {
		goto o
	}
	z = aC
p:
	*I(p.Add(a, v(u(l1))+20)) = z
	f = 0
d:
	return f
a:
	return 0
c:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 417, 1))))
	if av != 1 {
		f = e
		goto d
	}
	aw = i(*B(p.Add(a, v(u(l1))+12)))
	if aw&2 == 0 {
		f = e
		goto d
	}
	y = *I(p.Add(a, v(u(l1))+4))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 164, 4)))
	m.T0[ay].(func(*base.Module, i))(m, y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = 27
	aA = Fn17699(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
	goto n
o:
	z = c
	goto p
}
func Fn20621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var E, c, F, q, G, d, r, f, H, s, J, K, l, g, h, e i
	var L, N, k, O, P, Q, R, t, S, T, U, n, V, w, W, X i
	var o, Y, x, Z, aa, y, ab, z, ac, A, ad, ae, af, C, ag, ah i
	var D, ai, aj i
	var ak, al, am j
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	q = *I(p.Add(a, u(l3)))
	G = *I(p.Add(a, v(u(l3))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		l = q
		goto d
	}
	f = m.T0[r].(func(*base.Module, i) i)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *I(p.Add(a, u(d)))
	if s == 0 {
		l = f
		goto d
	}
	J = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		o = f
		goto b
	}
	g = f
	h = J
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 10213856
	*I(p.Add(a, v(u(c))+20)) = 12021
	e = Fn9012(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		n = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = F
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 28
	*I(p.Add(a, v(u(c))+12)) = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if N != 0 {
		goto f
	}
	k = d
g:
	O = Fn22968(m, l1, l2, c+12, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	if O == 0 {
		goto i
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(y)
	z = y
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	ac = *I(p.Add(a, v(u(c))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if A == 0 {
		goto k
	}
	ad = *I(p.Add(a, v(u(c))+12))
	m.T0[A].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if C == 0 {
		goto m
	}
	m.T0[C].(func(*base.Module, i))(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
m:
	D = *I(p.Add(a, v(u(d))+4))
	if D == 0 {
		goto o
	}
	m.T0[D].(func(*base.Module, i))(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
o:
	m.G0 = c + 32
	return
b:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if x == 0 {
		goto q
	}
	m.T0[x].(func(*base.Module, i))(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
a:
	return
d:
	g = l
	h = l
	goto e
c:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w == 0 {
		goto s
	}
	m.T0[w].(func(*base.Module, i))(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	o = g
	goto b
f:
	k = 9916788
	goto g
h:
	Q = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if t == 0 {
		goto u
	}
	S = *I(p.Add(a, v(u(c))+12))
	m.T0[t].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	n = k
	goto c
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		n = k
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		o = g
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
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
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = ab
	z = 1
	goto j
l:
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
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, A, C, D, j, d, E, e, F, t, G, H, w, J, K i
	var L, N, k, O, q, P, Q, R, c, x, S, y, l, T, h, U i
	var V, W, X, n, Y, r, Z, aa, ab, f, ac, ad, ae, s, af, ag i
	var ah, ai, aj, o i
	z = m.G0
	g = z - 16
	m.G0 = g
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = Fn16390(m, A, 20000, g+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		o = 1
		goto b
	}
	j = *I(p.Add(a, v(u(l1))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1024, 4)))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1094, 1))) = b(E)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if F != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4260, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = G
	*I(p.Add(a, u(e))) = t + 100
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if H != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4260, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 820, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = J
	*I(p.Add(a, v(u(e))+8)) = w + 564
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if K == 0 {
		goto e
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(L)
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if N != 1 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
f:
	k = *I(p.Add(a, v(u(j))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	q = *I(p.Add(a, v(u(k))+4))
	if u(O-q) < 24 {
		goto g
	}
	*I(p.Add(a, v(u(k))+4)) = q + 24
	c = q
h:
	x = 1
	if c == 0 {
		o = x
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10272984
	S = i(*B(p.Add(a, v(u(l0))+33)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(S)
	y = i(*B(p.Add(a, v(u(l0))+32)))
	*B(p.Add(a, v(u(c))+16)) = b(y)
	l = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+12)) = l
	T = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+8)) = T
	h = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+4)) = h
	if l == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = l
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))) = b(U)
	V = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, v(u(h))+20)) = V
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 25, 1))) = b(y)
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	r = *I(p.Add(a, v(u(n))+4))
	if u(Y-r) < 8 {
		goto j
	}
	*I(p.Add(a, v(u(n))+4)) = r + 8
	f = r
k:
	if f != 0 {
		goto l
	}
	ac = *I(p.Add(a, v(u(d))+412))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 0
	o = x
b:
	m.G0 = g + 16
	return o
a:
	return 0
g:
	P = Fn52150(m, k, 24)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto h
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = Fn52150(m, n, 8)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		f = Z
		goto k
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = c
	*I(p.Add(a, v(u(d))+4)) = 138
	ad = *I(p.Add(a, v(u(d))+412))
	*I(p.Add(a, v(u(d))+412)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = f
	ae = *I(p.Add(a, v(u(d))+416))
	*I(p.Add(a, v(u(d))+416)) = ae + 1
	s = *I(p.Add(a, v(u(d))+1084))
	if s == 0 {
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(s))+4)) = af | 64
m:
	ag = *I(p.Add(a, v(u(l1))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ai = Fn21342(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
	goto b
}
func Fn20800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aa, f, d, ab, c, ac, ad, ae, l, af, g, ag, h, q, ah i
	var ai, aj, ak, r, al, k, am, an, C, D, E, n, F, ao, G, ap i
	var K, o, L, s, N, O, aq, ar, as, at, P, au, av, Q, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, t, aK, e, w i
	var R, aL, aM, x, y, S, aN, z, aO, T, U, V, W, X, aP, Y i
	var aQ i
	var Z, aR, aS, aT j
	_ = aI
	A = 0
	aa = m.G0
	f = aa - 64
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	c = Fn20689(m, f+16, l1, ab, A, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(d))+4)) = ad
	ae = *I(p.Add(a, v(u(d))+12))
	l = Fn25480(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 1
	if l == 0 {
		e = g
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = 0
	q = Fn26118(m, l, l1, ag, h, h, 2, 3, h, h, h, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q == 0 {
		e = g
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = ae
	ai = *I(p.Add(a, v(u(l0))+24))
	if ai == 0 {
		goto g
	}
	Z = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = Z
	*J(p.Add(a, u(f))) = Z
	aj = Fn25571(m, d, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		e = g
		goto b
	}
g:
	r = 0
	al = m.G0
	k = al - 16
	m.G0 = k
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = am
	an = *I(p.Add(a, v(u(l1))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = an
	C = *I(p.Add(a, v(u(l1))+52))
	if C == r {
		o = r
		goto e
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 648, 2))))
	E = D + -1
	n = C
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 192, 4)))
	if ao != D+7 {
		goto d
	}
	G = *I(p.Add(a, v(u(F))+188))
	ap = Fn9463(m, G, q+655, E)
	a = m.M
	if ap != 0 {
		goto d
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(G+E)), 0, 8)))
	aS = *J(p.Add(a, v(u(k))+8))
	if aR != aS {
		goto d
	}
	o = n
e:
	m.G0 = k + 16
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(o != L))
	if o == L {
		goto i
	}
	s = *I(p.Add(a, v(u(d))+76))
	N = *I(p.Add(a, v(u(l0))+32))
	if N == 0 {
		goto j
	}
	O = l0 + 32
	aq = Fn10068(m, N, c, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		e = g
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 568, 4))) = as
j:
	at = *I(p.Add(a, v(u(l0))+20))
	if at == 13 {
		goto k
	}
	P = 11
l:
	au = Fn26899(m, l1, s, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		e = g
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 164, 1))) = b(aw)
	*I(p.Add(a, v(u(Q))+160)) = l
m:
	e = 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if w == R {
		goto n
	}
	aL = *I(p.Add(a, v(u(c))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	x = w * 40
	y = w
o:
	S = base.I32_div_u_s(y, i(25))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aL+aM<<2+S<<2)), 0, 4)))
	z = aN + (x - S*1000)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 4)))
	T = 1
	U = i(u(aO) >> (uint(T) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+12)), 0, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4))) = U
	V = y + T
	if R != V {
		x = x + 40
		y = V
		goto o
	}
n:
	W = *I(p.Add(a, u(c)))
	X = 0
	*I(p.Add(a, u(c))) = X
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Y = i(u(aP) >> 1)
	*I(p.Add(a, v(u(c))+24)) = Y
	*I(p.Add(a, v(u(c))+20)) = Y
	if W == X {
		goto p
	}
	Fn20692(m, c, W)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
p:
	m.G0 = f + 64
	return e
c:
	return 0
f:
	if t == 0 {
		e = g
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 160, 4))) = l
	goto m
a:
	aH = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aI = Fn20728(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto c
q:
	o = r
	goto e
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if K != 0 {
		n = K
		goto h
	}
	goto q
i:
	ax = *I(p.Add(a, v(u(l0))+20))
	switch ax + -13 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		e = g
		goto b
	}
k:
	P = 10
	goto l
s:
	aD = *I(p.Add(a, v(u(l0))+36))
	aE = *I(p.Add(a, v(u(l0))+32))
	aF = Fn51964(m, l0+4, l1, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	t = aF
	goto f
r:
	ay = *I(p.Add(a, v(u(l0))+36))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	aA = *I(p.Add(a, v(u(l0))+32))
	aB = Fn51963(m, l0+4, l1, ay, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = aB
	goto f
}
func Fn22131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, W, X, Y, d, h, Z, y, k, z, A, l, C, D, aa i
	var ab, E, n, o, ac, ad, ae, F, af, ag, ah, ai, f, aj, q, G i
	var r, ak, al, am, e, s, H, K, L, N, t, O, w, P, an, Q i
	var ao, ap, R, S, T, U, aq, ar, as, at, g i
	var au, x, av, c j
	V = m.G0
	b = V - 32
	m.G0 = b
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if W != 1 {
		goto f
	}
	X = *I(p.Add(a, v(u(l0))+260))
	Y = *I(p.Add(a, v(u(l0))+32))
	d = Y * 20
	h = Fn28304(m, X*d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = h
	if h == 0 {
		goto g
	}
	y = 0
	k = h
	z = y
	A = l0
	l = y
	C = 1
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	o = Fn22132(m, l0, l1, E, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto b
	}
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, k, n, d)
i:
	if C&1 != 0 {
		goto j
	}
	ad = Fn22133(m, z, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if -1 < ad {
		goto c
	}
j:
	F = l + 1
	af = *I(p.Add(a, v(u(l0))+260))
	if u(F) < u(af) {
		k = k + d
		z = n
		A = D
		l = F
		C = 0
		goto h
	}
	g = o
b:
	m.G0 = b + 32
	return g
d:
	g = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e << 3
	Fn52178(m, 1037, 1024, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
g:
	ar = *I(p.Add(a, v(u(l0))+260))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = ar * d
	Fn52178(m, 1037, 1024, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
c:
	U = 0
	Fn52178(m, 1493, U, U)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
f:
	ag = *I(p.Add(a, v(u(l0))+120))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 107, 1))))
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	q = *I(p.Add(a, v(u(f))+4))
	G = *I(p.Add(a, v(u(l0))+260))
	r = G << 3
	if u(aj-q) < u(r) {
		goto l
	}
	*I(p.Add(a, v(u(f))+4)) = q + r
	e = G
	s = q
m:
	*I(p.Add(a, v(u(l0))+168)) = s
	if s == 0 {
		goto k
	}
	H = 1
	if u(H) < u(e) {
		goto n
	}
	K = H
o:
	L = K
	N = l0
	t = e + -1
	O = 1
	w = 0
	x = 0
p:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = i(*B(p.Add(a, v(u(l0))+301)))
	Q = base.B2i32(t == 0) & an
	if Q != 0 {
		c = 9223372036854775807
		goto q
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 40, 8)))
	c = av ^ au<<63
q:
	if O&1 != 0 {
		goto e
	}
	if c < x {
		goto c
	}
	if x != c {
		goto e
	}
	if Q&base.B2i32(c == 9223372036854775807) == 0 {
		goto c
	}
e:
	ap = *I(p.Add(a, v(u(l0))+168))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap+w)), 0, 8))) = c
	R = -1
	S = 0
	T = L + R
	if T != 0 {
		L = T
		N = P
		t = t + R
		O = S
		w = w + 8
		x = c
		goto p
	}
	g = S
	goto b
a:
	return 0
l:
	ak = Fn52150(m, f, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+260))
	e = am
	s = ak
	goto m
n:
	K = e
	goto o
}
func Fn22193(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, f, g, h, w, x, y, c, d, z, A, e, C, k, D i
	var E, F, G, H, K, l, n, o, L, N, O, P, Q, R, q, r i
	var S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, s, am i
	var an, ao, ap, aq, ar, as, at, au j
	t = m.G0
	b = t - 32
	m.G0 = b
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	g = 4
	*I(p.Add(a, v(u(b))+24)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1800, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 292, 4)))
	c = h
	d = l0 + g
h:
	if y != f {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 172, 4)))
	e = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 14 < u(e) {
		goto j
	}
	if i(1)<<(uint(e)%32)&31678 != 0 {
		goto g
	}
j:
	switch e + -246 {
	case 0:
		goto g
	case 1, 2:
		goto k
	default:
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 360, 4)))
	m.T0[T].(func(*base.Module, i, i, i))(m, c, b+28, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		c = s
		d = d + 4
		goto h
	}
	am = *I(p.Add(a, v(u(b))+28))
	m.G0 = b + 32
	return am
d:
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 108, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ar = j(*U(p.Add(a, v(u(b))+28)))
	*J(p.Add(a, v(u(b))+16)) = ar
	as = j(*U(p.Add(a, v(u(b))+24)))
	*J(p.Add(a, v(u(b))+8)) = as
	ai = *I(p.Add(a, v(u(c))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, 112, 15060140, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	m.T0[ak].(func(*base.Module, i, i, i, i, i))(m, 15060140, ai, ag, b+16, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	at = *J(p.Add(a, v(u(b))+16))
	*U(p.Add(a, v(u(b))+28)) = u(at)
	au = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, v(u(b))+24)) = u(au)
	goto b
e:
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 108, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	an = j(*U(p.Add(a, v(u(b))+28)))
	*J(p.Add(a, v(u(b))+16)) = an
	ao = j(*U(p.Add(a, v(u(b))+24)))
	*J(p.Add(a, v(u(b))+8)) = ao
	aa = *I(p.Add(a, v(u(c))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	m.T0[ac].(func(*base.Module, i, i, i, i, i))(m, 15078284, aa, Y, b+16, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ap = *J(p.Add(a, v(u(b))+16))
	*U(p.Add(a, v(u(b))+28)) = u(ap)
	aq = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, v(u(b))+24)) = u(aq)
	goto b
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if o == 0 {
		goto l
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if L&N != 0 {
		goto c
	}
	goto e
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if k == 0 {
		goto m
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if D&E != 0 {
		goto f
	}
	goto d
a:
	return 0
f:
	l = *I(p.Add(a, v(u(b))+28))
	n = 1
	*I(p.Add(a, v(u(b))+28)) = l<<(uint(n)%32) | n ^ l
	goto b
m:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if F != 1 {
		goto n
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if G == 0 {
		goto d
	}
	goto f
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1690, 1))))
	if K != 1 {
		goto d
	}
	goto f
c:
	q = *I(p.Add(a, v(u(b))+28))
	r = 1
	*I(p.Add(a, v(u(b))+28)) = q<<(uint(r)%32) | r ^ q
	goto b
l:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if O != 1 {
		goto o
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if P == 0 {
		goto e
	}
	goto c
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1690, 1))))
	if R != 1 {
		goto e
	}
	goto c
	goto c
}
func Fn22285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, d, U, o, V, D, W, E, s, X, F, q, Y, Z, aa, c i
	var ab, ac, ad, ae, af, ag, h, e, ah, t, G, w, k, f, l, H i
	var ai, K, aj, L, N, r, n, O, g, ak, x, P, al, am, an, ao i
	var Q, ap, aq, y, z, A, ar, R, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var C, a0, a1, a2 j
	_, _, _ = V, ac, as
	T = m.G0
	d = T - 96
	m.G0 = d
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	V = base.B2i32(o < 0)
	if o < 0 {
		goto i
	}
	D = l3
j:
	W = *I(p.Add(a, v(u(l3))+4))
	if o < 0 {
		goto k
	}
	E = o
l:
	s = Fn22986(m, D, E)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if F == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if q == 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, l1, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto a
	}
	c = Fn22292(m, d+16, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn7951(m, c, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l2, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 1))))
	if ag != 1 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = Fn9646(m, d+4, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	t = h + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if G != 0 {
		goto m
	}
	r = t
	n = t
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 4))) = r
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if O != 0 {
		R = O
		goto n
	}
	g = Fn9012(m, 40)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 8))) = C
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = C
	*J(p.Add(a, v(u(g))+16)) = a0
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4))) = x
	P = e + 8
	al = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4))) = h
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 1))) = b(am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	*J(p.Add(a, u(g))) = C
	*I(p.Add(a, v(u(g))+8)) = an
	*I(p.Add(a, u(n))) = g
	ao = *I(p.Add(a, u(h)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if Q == x {
		goto o
	}
	*I(p.Add(a, u(h))) = Q
o:
	ap = *I(p.Add(a, v(u(h))+4))
	Fn13373(m, ap, g)
	a = m.M
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(h))+8)) = aq + 1
	y = 0
	*I(p.Add(a, v(u(d))+80)) = y
	z = d + 80
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = y
	if A == y {
		goto p
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 1))))
	if ar != 1 {
		goto q
	}
	Fn15483(m, A+16)
	a = m.M
q:
	Fn9018(m, A, 40)
	a = m.M
p:
	R = g
n:
	as = Fn9696(m, R+28, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aL {
		goto e
	}
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
e:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < aO {
		goto r
	}
	aP = *I(p.Add(a, v(u(c))+44))
	aQ = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
r:
	aR = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aR {
		goto s
	}
	aS = *I(p.Add(a, v(u(c))+32))
	aT = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
s:
	aU = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aU {
		goto t
	}
	aV = *I(p.Add(a, v(u(c))+12))
	aW = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
t:
	aX = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aX {
		goto a
	}
	aY = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
a:
	m.G0 = d + 96
	return
i:
	D = U
	goto j
k:
	E = W
	goto l
b:
	return
c:
	ay = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < az {
		goto u
	}
	aA = *I(p.Add(a, v(u(c))+44))
	aB = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
u:
	aC = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aC {
		goto v
	}
	aD = *I(p.Add(a, v(u(c))+32))
	aE = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
v:
	aF = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aF {
		goto w
	}
	aG = *I(p.Add(a, v(u(c))+12))
	aH = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
w:
	aI = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aI {
		goto x
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
f:
	au = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < av {
		goto y
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
m:
	k = t
	l = G
	w = k
	f = l
g:
	H = f + 16
	ai = Fn15126(m, e, H)
	a = m.M
	if -1 < base.I32_extend8_s(ai) {
		goto z
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if K != 0 {
		k = f
		l = K
		w = k
		f = l
		goto g
	}
	r = f
	n = f
	goto d
h:
	r = f
	n = L
	goto d
z:
	aj = Fn15126(m, H, e)
	a = m.M
	if -1 < base.I32_extend8_s(aj) {
		r = f
		n = w
		goto d
	}
	L = f + 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if N != 0 {
		k = L
		l = N
		w = k
		f = l
		goto g
	}
	goto h
	goto h
}
func Fn22319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn22320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn22504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, w, x, y, z, A, C, D, o, E, F, G, H, J, f, K i
	var L, N, O, P, Q, R, S, T, e, U, V, W, X, Y, Z, aa i
	var ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, k, ay, az, aA, aB, q, l i
	var r, aC, aD, aE, aF, aG, n, aH, aI, aJ, s, t, c i
	var aK, aL, aM j
	_, _, _, _, _, _ = G, R, aa, al, av, aE
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(d)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 668, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	switch y {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
c:
	c = 1
b:
	return c
g:
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 668, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 116, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 1 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	q = 0
	l = 1
	r = q
h:
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 668, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aG+l<<2)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 188, 4)))
	aM = m.T0[aI].(func(*base.Module, i) j)(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aM&-2305843009213693953 != 0 {
		c = q
		goto b
	}
	s = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+l<<(uint(s)%32))), 0, 4))) = n
	t = 1
	if r&t == 0 {
		l = s
		r = t
		goto h
	}
	goto c
f:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 668, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 116, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 668, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 188, 4)))
	aK = m.T0[ae].(func(*base.Module, i) j)(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if aK&-2305843009213693953 != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = g
	goto c
e:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 668, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	goto c
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if 1 < u(D) {
		c = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = o
	if o != 0 {
		goto c
	}
	c = d
	goto b
a:
	return 0
i:
	ag = *I(p.Add(a, u(e)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 188, 4)))
	aL = m.T0[ah].(func(*base.Module, i) j)(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if aL&-2305843009213693953 != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = e
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 668, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 116, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 1 {
		c = d
		goto b
	}
	as = 1
	*B(p.Add(a, u(l2))) = b(as)
	*I(p.Add(a, u(l1))) = h
	goto c
}
func Fn22868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn22995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var E, c, F, q, G, d, r, f, H, s, J, K, l, g, h, e i
	var L, N, k, O, P, Q, R, t, S, T, U, n, V, w, W, X i
	var o, Y, x, Z, aa, y, ab, z, ac, A, ad, ae, af, C, ag, ah i
	var D, ai, aj i
	var ak, al, am j
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	q = *I(p.Add(a, u(l3)))
	G = *I(p.Add(a, v(u(l3))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		l = q
		goto d
	}
	f = m.T0[r].(func(*base.Module, i) i)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *I(p.Add(a, u(d)))
	if s == 0 {
		l = f
		goto d
	}
	J = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		o = f
		goto b
	}
	g = f
	h = J
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 10273764
	*I(p.Add(a, v(u(c))+20)) = 13554
	e = Fn9012(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		n = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = F
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 28
	*I(p.Add(a, v(u(c))+12)) = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if N != 0 {
		goto f
	}
	k = d
g:
	O = Fn22968(m, l1, l2, c+12, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	if O == 0 {
		goto i
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(y)
	z = y
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	ac = *I(p.Add(a, v(u(c))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if A == 0 {
		goto k
	}
	ad = *I(p.Add(a, v(u(c))+12))
	m.T0[A].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if C == 0 {
		goto m
	}
	m.T0[C].(func(*base.Module, i))(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
m:
	D = *I(p.Add(a, v(u(d))+4))
	if D == 0 {
		goto o
	}
	m.T0[D].(func(*base.Module, i))(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
o:
	m.G0 = c + 32
	return
b:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if x == 0 {
		goto q
	}
	m.T0[x].(func(*base.Module, i))(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
a:
	return
d:
	g = l
	h = l
	goto e
c:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w == 0 {
		goto s
	}
	m.T0[w].(func(*base.Module, i))(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	o = g
	goto b
f:
	k = 9916788
	goto g
h:
	Q = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if t == 0 {
		goto u
	}
	S = *I(p.Add(a, v(u(c))+12))
	m.T0[t].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	n = k
	goto c
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		n = k
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		o = g
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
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
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = ab
	z = 1
	goto j
l:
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
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ao, c, ap, aq, ar, F, as, at, au, G, H, av, K, aw, ax i
	var ay, az, aA, L, N, aB, O, y, P, aC, Q, q, d, R, e, aD i
	var aE, T, aF, z, U, aG, W, r, f, X, g, aH, aI, Y, aJ, A i
	var Z, aK, aL, aa, h, ab, ac, aM, ad, C, ae, s, af, t, k, ag i
	var l, aN, aO, ah, aP, D, ai, aQ, aj, w, n, ak, o, aR, aS, al i
	var aT, E, am, aU i
	var an, aV, aW, aX j
	_ = aX
	x = 0
	ao = m.G0
	c = ao - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l0
	*B(p.Add(a, v(u(c))+91)) = b(x)
	*I(p.Add(a, v(u(c))+84)) = x
	an = 0
	*J(p.Add(a, v(u(c))+76)) = an
	*I(p.Add(a, v(u(c))+72)) = x
	*J(p.Add(a, v(u(c))+64)) = an
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aq = Fn47111(m, ap, l1, c+76)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = 1
	if aq != 0 {
		s = F
		goto b
	}
	as = *I(p.Add(a, v(u(l0))+1028))
	at = Fn47108(m, as, l1, c+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		s = F
		goto b
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(G)
	*J(p.Add(a, v(u(c))+44)) = 0
	*J(p.Add(a, v(u(c))+36)) = 35184372097024
	H = 18399584
	*I(p.Add(a, v(u(c))+32)) = H
	*I(p.Add(a, v(u(c))+28)) = H
	*I(p.Add(a, v(u(c))+24)) = G
	*I(p.Add(a, v(u(c))+56)) = 4192
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17901716, 4)))
	*I(p.Add(a, v(u(c))+60)) = av
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+20)) = c + 91
	*I(p.Add(a, v(u(c))+16)) = c + 24
	*I(p.Add(a, v(u(c))+8)) = c + 92
	K = 1
	aw = Fn23095(m, c+8, 1, c+76)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	if aw != 0 {
		h = K
		goto c
	}
	ay = Fn23095(m, c+8, 2, c+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if ay != 0 {
		h = K
		goto c
	}
	aL = i(*B(p.Add(a, v(u(c))+91)))
	if aL != 1 {
		h = 0
		goto c
	}
	aa = 0
	aX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aa, i(17902208), 8))), base.Ui64(j(1))))
	h = aa
c:
	ab = *I(p.Add(a, v(u(c))+24))
	if ab == 0 {
		s = h
		goto b
	}
	ac = 0
	*I(p.Add(a, v(u(c))+24)) = ac
	aM = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+36)) = aM
	*I(p.Add(a, v(u(c))+48)) = ac
	ad = 18399584
	*I(p.Add(a, v(u(c))+32)) = ad
	*I(p.Add(a, v(u(c))+28)) = ad
	C = ab
e:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	if ae != 0 {
		C = ae
		goto e
	}
	s = h
b:
	*I(p.Add(a, v(u(c))+24)) = c + 64
	af = c + 24
	t = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if k == 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if k == ag {
		D = k
		ai = t
		goto g
	}
	l = ag + -12
h:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if -1 < aN {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aO)
	a = m.M
i:
	if l != k {
		l = l + -12
		goto h
	}
	ah = *I(p.Add(a, u(af)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	D = aP
	ai = ah
g:
	*I(p.Add(a, v(u(t))+4)) = k
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	Fn9018(m, D, aQ-D)
	a = m.M
f:
	*I(p.Add(a, v(u(c))+24)) = c + 76
	aj = c + 24
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == 0 {
		goto j
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if n == ak {
		E = n
		am = w
		goto k
	}
	o = ak + -12
l:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+11)), 0, 1))))
	if -1 < aR {
		goto m
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aS)
	a = m.M
m:
	if o != n {
		o = o + -12
		goto l
	}
	al = *I(p.Add(a, u(aj)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	E = aT
	am = al
k:
	*I(p.Add(a, v(u(w))+4)) = n
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	Fn9018(m, E, aU-E)
	a = m.M
j:
	m.G0 = c + 96
	return s
a:
	aC = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 64
	Q = c + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if d == 0 {
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if d == R {
		z = d
		U = q
		goto o
	}
	e = R + -12
p:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, aE)
	a = m.M
q:
	if e != d {
		e = e + -12
		goto p
	}
	T = *I(p.Add(a, u(Q)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	z = aF
	U = T
o:
	*I(p.Add(a, v(u(q))+4)) = d
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	Fn9018(m, z, aG-z)
	a = m.M
n:
	*I(p.Add(a, v(u(c))+8)) = c + 76
	W = c + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if f == 0 {
		goto r
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if f == X {
		A = f
		Z = r
		goto s
	}
	g = X + -12
t:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	if -1 < aH {
		goto u
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aI)
	a = m.M
u:
	if g != f {
		g = g + -12
		goto t
	}
	Y = *I(p.Add(a, u(W)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	A = aJ
	Z = Y
s:
	*I(p.Add(a, v(u(r))+4)) = f
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	Fn9018(m, A, aK-A)
	a = m.M
r:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	return 0
d:
	aA = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if L == 0 {
		goto v
	}
	N = 0
	*I(p.Add(a, v(u(c))+24)) = N
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+36)) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = N
	O = 18399584
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, v(u(c))+28)) = O
	y = L
w:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if P != 0 {
		y = P
		goto w
	}
v:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
}
func Fn23195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn23204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn24077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn24079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn25399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, X, a5, t, a6, Y, a7, w, a8, Z, a9, b, ba, c, aa, ab i
	var ac, x, ad, bb, y, bc, ae, bd, z, be, af, bf, d, bg, e, ag i
	var ah, ai, A, aj, ak, al, B, bh, am, bi, bj, C, bk, an, bl, D i
	var bm, ao, bn, f, bo, g, ap, aq, ar, E, as, at, bp, bq, au, av i
	var br, aw, bs, ax, ay, bt, F, bu, bv, G, bw, az, bx, H, by, aA i
	var bz, h, bA, k, aB, aC, aD, K, aE, bB, aF, bC, bD, L, bE, aG i
	var bF, N, bG, aH, bH, l, bI, n, aI, aJ, aK, O, aL, aM, P, bJ i
	var aN, bK, bL, Q, bM, aO, bN, R, bO, aP, bP, o, bQ, q, aQ, aR i
	var aS, T, aT, aU, bR, bS, bT, U, bU, aV, bV, V, bW, aW, bX, r i
	var bY, s, aX, aY, aZ, W, a0, a1, a2, bZ, a3, b0 i
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, a8, bc, be, bk, bm, bw, by, bE, bG, bM, bO, bU, bW
	a4 = m.G0
	X = a4 - 128
	m.G0 = X
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	a6 = base.B2i32(t < 0)
	if t < 0 {
		Y = a5
	} else {
		Y = l1
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	a8 = base.B2i32(w < 0)
	if w < 0 {
		Z = a7
	} else {
		Z = l0
	}
	a9 = *I(p.Add(a, v(u(l0))+4))
	if w < 0 {
		b = a9
	} else {
		b = w
	}
	ba = *I(p.Add(a, v(u(l1))+4))
	if t < 0 {
		c = ba
	} else {
		c = t
	}
	if u(b) < u(c) {
		aa = b
	} else {
		aa = c
	}
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		x = ab
	} else {
		if c == b {
			x = 0
		} else {
			if u(c) < u(b) {
				ac = -1
			} else {
				ac = 1
			}
			x = ac
		}
	}
	ad = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	bc = base.B2i32(y < 0)
	if y < 0 {
		ae = bb
	} else {
		ae = l2
	}
	bd = *I(p.Add(a, u(l1)))
	z = i(*S(p.Add(a, v(u(l1))+11)))
	be = base.B2i32(z < 0)
	if z < 0 {
		af = bd
	} else {
		af = l1
	}
	bf = *I(p.Add(a, v(u(l1))+4))
	if z < 0 {
		d = bf
	} else {
		d = z
	}
	bg = *I(p.Add(a, v(u(l2))+4))
	if y < 0 {
		e = bg
	} else {
		e = y
	}
	if u(d) < u(e) {
		ag = d
	} else {
		ag = e
	}
	ah = Fn9463(m, ae, af, ag)
	a = m.M
	if ah != 0 {
		A = ah
	} else {
		if e == d {
			A = 0
		} else {
			if u(e) < u(d) {
				ai = -1
			} else {
				ai = 1
			}
			A = ai
		}
	}
	aj = 0
	ak = base.I32_extend8_s(base.B2i32(aj < A) - base.B2i32(A < aj))
	if base.I32_extend8_s(base.B2i32(ad < x)-base.B2i32(x < ad)) < 0 {
		if -1 < ak {
			b7 = *J(p.Add(a, u(l0)))
			b8 = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = b8
			ax = 8
			ay = l0 + ax
			bt = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
			F = l1 + ax
			bu = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
			*I(p.Add(a, u(ay))) = bu
			*J(p.Add(a, u(l1))) = b7
			*I(p.Add(a, u(F))) = bt
			bv = *I(p.Add(a, u(l2)))
			G = i(*S(p.Add(a, v(u(l2))+11)))
			bw = base.B2i32(G < 0)
			if G < 0 {
				az = bv
			} else {
				az = l2
			}
			bx = *I(p.Add(a, u(l1)))
			H = i(*S(p.Add(a, v(u(l1))+11)))
			by = base.B2i32(H < 0)
			if H < 0 {
				aA = bx
			} else {
				aA = l1
			}
			bz = *I(p.Add(a, v(u(l1))+4))
			if H < 0 {
				h = bz
			} else {
				h = H
			}
			bA = *I(p.Add(a, v(u(l2))+4))
			if G < 0 {
				k = bA
			} else {
				k = G
			}
			if u(h) < u(k) {
				aB = h
			} else {
				aB = k
			}
			aC = Fn9463(m, az, aA, aB)
			a = m.M
			if aC != 0 {
				K = aC
			} else {
				if k == h {
					K = 0
				} else {
					if u(k) < u(h) {
						aD = -1
					} else {
						aD = 1
					}
					K = aD
				}
			}
			aE = 0
			if -1 < base.I32_extend8_s(base.B2i32(aE < K)-base.B2i32(K < aE)) {
			} else {
				b9 = *J(p.Add(a, u(l1)))
				ca = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = ca
				bB = *I(p.Add(a, u(F)))
				aF = l2 + 8
				bC = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
				*I(p.Add(a, u(F))) = bC
				*J(p.Add(a, u(l2))) = b9
				*I(p.Add(a, u(aF))) = bB
			}
		} else {
			b5 = *J(p.Add(a, u(l0)))
			b6 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = b6
			au = 8
			av = l0 + au
			br = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
			aw = l2 + au
			bs = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
			*I(p.Add(a, u(av))) = bs
			*J(p.Add(a, u(l2))) = b5
			*I(p.Add(a, u(aw))) = br
		}
	} else {
		if -1 < ak {
		} else {
			b1 = *J(p.Add(a, u(l1)))
			b2 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = b2
			al = 8
			B = l1 + al
			bh = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
			am = l2 + al
			bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
			*I(p.Add(a, u(B))) = bi
			*J(p.Add(a, u(l2))) = b1
			*I(p.Add(a, u(am))) = bh
			bj = *I(p.Add(a, u(l1)))
			C = i(*S(p.Add(a, v(u(l1))+11)))
			bk = base.B2i32(C < 0)
			if C < 0 {
				an = bj
			} else {
				an = l1
			}
			bl = *I(p.Add(a, u(l0)))
			D = i(*S(p.Add(a, v(u(l0))+11)))
			bm = base.B2i32(D < 0)
			if D < 0 {
				ao = bl
			} else {
				ao = l0
			}
			bn = *I(p.Add(a, v(u(l0))+4))
			if D < 0 {
				f = bn
			} else {
				f = D
			}
			bo = *I(p.Add(a, v(u(l1))+4))
			if C < 0 {
				g = bo
			} else {
				g = C
			}
			if u(f) < u(g) {
				ap = f
			} else {
				ap = g
			}
			aq = Fn9463(m, an, ao, ap)
			a = m.M
			if aq != 0 {
				E = aq
			} else {
				if g == f {
					E = 0
				} else {
					if u(g) < u(f) {
						ar = -1
					} else {
						ar = 1
					}
					E = ar
				}
			}
			as = 0
			if -1 < base.I32_extend8_s(base.B2i32(as < E)-base.B2i32(E < as)) {
			} else {
				b3 = *J(p.Add(a, u(l0)))
				b4 = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = b4
				at = l0 + 8
				bp = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
				bq = *I(p.Add(a, u(B)))
				*I(p.Add(a, u(at))) = bq
				*J(p.Add(a, u(l1))) = b3
				*I(p.Add(a, u(B))) = bp
			}
		}
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	bE = base.B2i32(L < 0)
	if L < 0 {
		aG = bD
	} else {
		aG = l3
	}
	bF = *I(p.Add(a, u(l2)))
	N = i(*S(p.Add(a, v(u(l2))+11)))
	bG = base.B2i32(N < 0)
	if N < 0 {
		aH = bF
	} else {
		aH = l2
	}
	bH = *I(p.Add(a, v(u(l2))+4))
	if N < 0 {
		l = bH
	} else {
		l = N
	}
	bI = *I(p.Add(a, v(u(l3))+4))
	if L < 0 {
		n = bI
	} else {
		n = L
	}
	if u(l) < u(n) {
		aI = l
	} else {
		aI = n
	}
	aJ = Fn9463(m, aG, aH, aI)
	a = m.M
	if aJ != 0 {
		O = aJ
	} else {
		if n == l {
			O = 0
		} else {
			if u(n) < u(l) {
				aK = -1
			} else {
				aK = 1
			}
			O = aK
		}
	}
	aL = 0
	if -1 < base.I32_extend8_s(base.B2i32(aL < O)-base.B2i32(O < aL)) {
	} else {
		cb = *J(p.Add(a, u(l2)))
		cc = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = cc
		aM = 8
		P = l2 + aM
		bJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		aN = l3 + aM
		bK = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
		*I(p.Add(a, u(P))) = bK
		*J(p.Add(a, u(l3))) = cb
		*I(p.Add(a, u(aN))) = bJ
		bL = *I(p.Add(a, u(l2)))
		Q = i(*S(p.Add(a, v(u(l2))+11)))
		bM = base.B2i32(Q < 0)
		if Q < 0 {
			aO = bL
		} else {
			aO = l2
		}
		bN = *I(p.Add(a, u(l1)))
		R = i(*S(p.Add(a, v(u(l1))+11)))
		bO = base.B2i32(R < 0)
		if R < 0 {
			aP = bN
		} else {
			aP = l1
		}
		bP = *I(p.Add(a, v(u(l1))+4))
		if R < 0 {
			o = bP
		} else {
			o = R
		}
		bQ = *I(p.Add(a, v(u(l2))+4))
		if Q < 0 {
			q = bQ
		} else {
			q = Q
		}
		if u(o) < u(q) {
			aQ = o
		} else {
			aQ = q
		}
		aR = Fn9463(m, aO, aP, aQ)
		a = m.M
		if aR != 0 {
			T = aR
		} else {
			if q == o {
				T = 0
			} else {
				if u(q) < u(o) {
					aS = -1
				} else {
					aS = 1
				}
				T = aS
			}
		}
		aT = 0
		if -1 < base.I32_extend8_s(base.B2i32(aT < T)-base.B2i32(T < aT)) {
		} else {
			cd = *J(p.Add(a, u(l1)))
			ce = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = ce
			aU = l1 + 8
			bR = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
			bS = *I(p.Add(a, u(P)))
			*I(p.Add(a, u(aU))) = bS
			*J(p.Add(a, u(l2))) = cd
			*I(p.Add(a, u(P))) = bR
			bT = *I(p.Add(a, u(l1)))
			U = i(*S(p.Add(a, v(u(l1))+11)))
			bU = base.B2i32(U < 0)
			if U < 0 {
				aV = bT
			} else {
				aV = l1
			}
			bV = *I(p.Add(a, u(l0)))
			V = i(*S(p.Add(a, v(u(l0))+11)))
			bW = base.B2i32(V < 0)
			if V < 0 {
				aW = bV
			} else {
				aW = l0
			}
			bX = *I(p.Add(a, v(u(l0))+4))
			if V < 0 {
				r = bX
			} else {
				r = V
			}
			bY = *I(p.Add(a, v(u(l1))+4))
			if U < 0 {
				s = bY
			} else {
				s = U
			}
			if u(r) < u(s) {
				aX = r
			} else {
				aX = s
			}
			aY = Fn9463(m, aV, aW, aX)
			a = m.M
			if aY != 0 {
				W = aY
			} else {
				if s == r {
					W = 0
				} else {
					if u(s) < u(r) {
						aZ = -1
					} else {
						aZ = 1
					}
					W = aZ
				}
			}
			a0 = 0
			if -1 < base.I32_extend8_s(base.B2i32(a0 < W)-base.B2i32(W < a0)) {
			} else {
				cf = *J(p.Add(a, u(l0)))
				cg = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = cg
				a1 = 8
				a2 = l0 + a1
				bZ = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
				a3 = l1 + a1
				b0 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
				*I(p.Add(a, u(a2))) = b0
				*J(p.Add(a, u(l1))) = cf
				*I(p.Add(a, u(a3))) = bZ
			}
		}
	}
	m.G0 = X + 128
	return
}
func Fn25415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c, Z, y, aa, z, ab, ac, ad, ae, af, ag, A, o, ah, C i
	var q, D, E, ai, F, aj, ak, al, G, J, am, an, ao, f, K, ap i
	var aq, r, g, h, d, ar, as, k, s, at, au, L, N, t, av, O i
	var aw, ax, ay, w, e, az, aA, aB, P, aC, aD, Q, aE, aF, l, R i
	var S, aG, aH, T, aI, aJ, aK, U, aL, aM, aN, n, V, aO, x, W i
	var aP, X i
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 364, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = i(u(y+31)>>3) & 536870908
	*I(p.Add(a, v(u(c))+8)) = c + 24
	*I(p.Add(a, u(c))) = c + 28
	ab = Fn52154(m, aa, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ae = *I(p.Add(a, v(u(c))+24))
	af = Fn52159(m, ad, ae, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
c:
	X = 1
e:
	m.G0 = c + 32
	return X
d:
	A = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	o = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 364, 4)))
	if ah == 0 {
		r = o
		g = A
		goto f
	}
	C = 0
	q = C
	D = o
	E = C
g:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ai+q)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 107, 1))))
	if aj&8 == 0 {
		f = D
		goto h
	}
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	G = i(*H(p.Add(a, v(u(F))+104)))
	J = al + i(u(G)>>3)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	an = i(j(am) | j(i(1)<<(uint(G&7)%32)))
	*B(p.Add(a, u(J))) = b(an)
	ao = *I(p.Add(a, u(l1)))
	f = ao
h:
	K = E + 1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 364, 4)))
	if u(K) < u(ap) {
		q = q + 4
		D = f
		E = K
		goto g
	}
	aq = *I(p.Add(a, u(l2)))
	r = f
	g = aq
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if u(d) < u(h) {
		goto i
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	k = h
	s = as
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(k))) = at & (au ^ -1)
	L = 4
	N = k + L
	if u(N) <= u(d) {
		k = N
		s = s + L
		goto j
	}
i:
	if u(d) <= u(h) {
		goto k
	}
	t = h
l:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if av != 0 {
		goto m
	}
	O = t + 4
	if u(O) < u(d) {
		t = O
		goto l
	}
k:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ax = *I(p.Add(a, v(u(g))+8))
	if aw&(ax^-1) == 0 {
		goto b
	}
m:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 364, 4)))
	if ay == 0 {
		goto b
	}
	w = r
	e = 0
n:
	az = *I(p.Add(a, u(l2)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(e)>>3))), 0, 1))))
	if i(u(aB)>>(uint(e&7)%32))&1 == 0 {
		x = w
		goto o
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aD+e<<2)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 140, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	*I(p.Add(a, v(u(P))+52)) = aC | aF
	l = 0
	R = w
p:
	S = i(1) << (uint(l&7) % 32)
	aG = *I(p.Add(a, v(u(Q))+140))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	T = i(u(l) >> 3)
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+T)), 0, 1))))
	if S&aI == 0 {
		n = R
		goto q
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	U = aK + T
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aM = i(j(aL) | j(S))
	*B(p.Add(a, u(U))) = b(aM)
	aN = *I(p.Add(a, u(l1)))
	n = aN
q:
	V = l + 1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 364, 4)))
	if u(V) < u(aO) {
		l = V
		R = n
		goto p
	}
	x = n
o:
	W = e + 1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 364, 4)))
	if u(W) < u(aP) {
		w = x
		e = W
		goto n
	}
b:
	X = 0
	goto e
a:
	return 0
}
func Fn25426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, g, x, y, Z, aa, c, ab, d, z, A, ac, ad, C, D i
	var ae, af, e, h, ag, ah, E, F, G, H, ai, aj, K, L, ak, al i
	var f, k, am, an, N, O, ao, ap, aq, P, ar, as, at, au, Q, l i
	var n, av, aw, ax, o, q, ay, az, aA, aB, aC, R, S, T, r, s i
	var U, V, aD, aE, aF, t, aG, aH, aI, aJ, w i
	var W j
	_, _ = at, az
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 312, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 304, 4)))
	if y == 0 {
		goto g
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	aa = *I(p.Add(a, v(u(x))+128))
	base.MemoryCopy(m, Z, aa, y)
g:
	c = *I(p.Add(a, v(u(l0))+28))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	*I(p.Add(a, v(u(c))+168)) = ab
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4)))
	A = 1
	ac = Fn25103(m, l0+48, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		w = A
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if u(D) < u(C) {
		goto h
	}
	ae = *I(p.Add(a, v(u(l0))+68))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	e = C
	h = af
i:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(e))) = ag | ah
	E = 4
	F = e + E
	if u(F) <= u(D) {
		e = F
		h = h + E
		goto i
	}
h:
	if d != 2 {
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+28))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 344, 4)))
	ai = Fn25103(m, l0+144, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		w = A
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	if u(L) < u(K) {
		goto k
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	f = K
	k = al
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(f))) = am | an
	N = 4
	O = f + N
	if u(O) <= u(L) {
		f = O
		k = k + N
		goto l
	}
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6064, 8))) = 0
e:
	aq = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 260, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, P, 25)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if d != 1 {
		goto m
	}
	Q = 36
	l = *I(p.Add(a, v(u(l0))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 4)))
	if n == 0 {
		o = Q
		q = l
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if av|aw == 0 {
		o = Q
		q = l
		goto b
	}
c:
	aB = *I(p.Add(a, v(u(l0))+28))
	Fn25405(m, l1, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+28))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if T == 0 {
		goto n
	}
	r = T
	s = S + 4
o:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 17, 1))) = b(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if V != 0 {
		r = V
		s = s + 4
		goto o
	}
n:
	aD = *I(p.Add(a, v(u(l1))+64))
	if 2 <= aD {
		goto f
	}
	aE = *I(p.Add(a, v(u(l1))+1024))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 1168, 4)))
	if aF != 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(R))+4))
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = W
	aG = *I(p.Add(a, u(t)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 524, 4)))
	m.T0[aH].(func(*base.Module, i, j))(m, t, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 1
	*B(p.Add(a, v(u(l0))+36)) = b(aJ)
f:
	base.MemoryFill(m, l0+80, i(0), i(48))
	w = 0
d:
	return w
a:
	return 0
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6064, 8))) = 0
	if d != 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(l1))+1024))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 1042, 1))))
	if ap&1 == 0 {
		goto c
	}
	goto e
b:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	az = Fn14790(m, ay, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
m:
	if d != 2 {
		goto c
	}
	ax = *I(p.Add(a, v(u(l0))+28))
	o = 40
	q = ax
	goto b
}
func Fn25504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, W, C, D, X, s, g, l, d, Y, Z, E, F, aa i
	var ab, ac, e, G, ad, ae, af, t, H, ag, K, ah, n, w, x, ai i
	var aj, L, ak, o, al, am, an, ao, ap, aq, q, ar, y, N, f, as i
	var at, O, au, av, aw, r, P, Q, ax, ay, az, aA, aB, aC, aD, h i
	var aE, aF, k, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, c, z, aV, aW, R, aX, A i
	var S, T j
	U = m.G0
	b = U - 32
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	W = *I(p.Add(a, v(u(l0))+140))
	C = 1
	D = (V + W) << (uint(C) % 32)
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 1))))
	if X&C == 0 {
		Q = D
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0 + 32
	s = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	S = 32
	T = base.I64_extend_i32_u(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.I64_extend_i32_u(l)<<(uint(S)%64) | T
	d = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, u(s))) = base.I64_extend_i32_u(d)<<(uint(S)%64) | T
	if d == l {
		goto e
	}
	Y = *I(p.Add(a, u(g)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	E = 2
	F = Y + Z<<(uint(E)%32)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(u(d)>>6)&67108860)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+d&255<<(uint(E)%32))), 0, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 109, 1))))
	if ac != 1 {
		t = d
		goto c
	}
	e = d + 1
h:
	if l == e {
		goto i
	}
	G = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(u(e)>>6)&67108860)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+e&255<<2)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 109, 1))))
	if af != G {
		goto j
	}
	e = e + G
	goto h
d:
	ax = *I(p.Add(a, v(u(l0))+424))
	ay = *I(p.Add(a, v(u(l0))+428))
	az = *I(p.Add(a, v(u(l0))+40))
	aA = *I(p.Add(a, v(u(l0))+36))
	aB = *I(p.Add(a, v(u(l0))+404))
	aC = *I(p.Add(a, v(u(l0))+400))
	aD = *I(p.Add(a, v(u(l0))+432))
	h = ax + Q + ay + az - aA + aB + aC + aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	aF = *I(p.Add(a, v(u(l0))+524))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 112, 4)))
	if k == 0 {
		c = h
		goto a
	}
	aG = i(*B(p.Add(a, v(u(l1))+1394)))
	if aG&64 != 0 {
		goto k
	}
	aH = *I(p.Add(a, v(u(l1))+1024))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 932, 4)))
	if aI == 0 {
		c = h
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9076, 4)))
	if aJ != 2 {
		c = h
		goto a
	}
k:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 672, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 1 {
		goto l
	}
	aO = *I(p.Add(a, u(k)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 672, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 2 {
		c = h
		goto a
	}
l:
	aS = *I(p.Add(a, v(u(l0))+40))
	aT = *I(p.Add(a, v(u(l0))+400))
	aU = *I(p.Add(a, v(u(l0))+36))
	c = aS + h + aT<<1 - aU
a:
	z = 0
	aV = *I(p.Add(a, v(u(l0))+364))
	if aV == z {
		goto m
	}
	aW = *I(p.Add(a, v(u(l0))+368))
	if u(c) <= u(aW) {
		A = z
		goto f
	}
m:
	R = Fn13858(m, aE, c<<2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if R != 0 {
		goto n
	}
	A = 1
f:
	m.G0 = b + 32
	return A
o:
	H = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+28))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	if H == K {
		P = 0
		goto p
	}
	ah = *I(p.Add(a, v(u(b))+12))
	n = 0
	w = H
	x = ah
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	L = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<(uint(L)%32)+i(u(w)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ak+w&255<<(uint(L)%32))), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 103, 1))))
	if al != 1 {
		q = n
		goto g
	}
	am = *I(p.Add(a, u(o)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 116, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 1 {
		q = n
		goto g
	}
	aq = i(*B(p.Add(a, v(u(o))+98)))
	q = n + base.B2i32(aq == 16)
g:
	ar = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, v(u(b))+12))
	N = *I(p.Add(a, v(u(b))+24))
	f = ar + 1
r:
	if N == f {
		r = N
		goto s
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	O = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+at<<(uint(O)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+f&255<<(uint(O)%32))), 0, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 109, 1))))
	if aw != 0 {
		f = f + 1
		goto r
	}
	r = f + 0
s:
	*I(p.Add(a, v(u(b))+16)) = r
	if r != K {
		n = q
		w = r
		x = y
		goto q
	}
	P = q
p:
	Q = P + D
	goto d
e:
	goto o
c:
	*I(p.Add(a, v(u(s))+4)) = t
	goto e
j:
	t = e + 0
	goto c
i:
	t = l
	goto c
b:
	return 0
n:
	*I(p.Add(a, v(u(l0))+368)) = c
	*I(p.Add(a, v(u(l0))+364)) = R
	A = z
	goto f
}
func Fn25589(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, V, f, W, o, h, E, X, w, d, e, g, b, x, Y, Z i
	var y, F, G, aa, H, ab, ac, z, ad, ae, K, A, L, af, N, ag i
	var q, ah, ai, C, aj, ak, O, P, Q, k, R, al, am, an, ao, ap i
	var aq, ar, as, at, au, S, T, av, aw, ax, ay, r, U, s, l, n i
	var t, c i
	var az j
	D = 0
	V = m.G0
	f = V - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = D
	W = *I(p.Add(a, v(u(l0))+28))
	o = W + 1
	*I(p.Add(a, v(u(l0))+44)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	h = 1038
	E = *I(p.Add(a, v(u(l0))+24))
	if u(E) <= u(o) {
		c = h
		goto a
	}
	X = i(*B(p.Add(a, v(u(l0))+8)))
	if X != 0 {
		goto i
	}
	w = 1035
j:
	d = D
	e = o
	g = E
	b = 0
k:
	x = *I(p.Add(a, v(u(l0))+16))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+Y)), 0, 1))))
	switch Z {
	case 0:
		goto l
	default:
	case 6:
		goto m
	case 7:
		c = h
		goto a
	case 9:
		goto n
	case 10:
		goto o
	}
	r = e + 1
d:
	*I(p.Add(a, v(u(l0))+28)) = r
	U = d + 1
	*I(p.Add(a, v(u(l0))+48)) = U
	s = U
	l = r
	n = g
	t = b
c:
	if u(l) < u(n) {
		d = s
		e = l
		g = n
		b = t
		goto k
	}
	c = h
a:
	m.G0 = f + 16
	return c
i:
	w = 1033
	goto j
e:
	c = 1038
	goto a
m:
	C = e + 1
	if u(g) <= u(C) {
		goto f
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+aj)), 0, 1))))
	if ak != 6 {
		goto f
	}
	O = 2
	P = e + O
	*I(p.Add(a, v(u(l0))+28)) = P
	Q = d + O
	*I(p.Add(a, v(u(l0))+48)) = Q
	s = Q
	l = P
	n = g
	t = b + 1
	goto c
l:
	q = e + 1
	if u(g) <= u(q) {
		r = q
		goto d
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+ah)), 0, 1))))
	if ai != 12 {
		r = q
		goto d
	}
	c = h
	goto a
n:
	H = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 108, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	z = m.T0[ac].(func(*base.Module, i, i, i) i)(m, H, e, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+28))
	K = 1
	if u(K) < u(z) {
		goto p
	}
	A = K
q:
	L = ae + A
	*I(p.Add(a, v(u(l0))+28)) = L
	af = *I(p.Add(a, v(u(l0))+48))
	N = af + A
	*I(p.Add(a, v(u(l0))+48)) = N
	if z == 0 {
		c = h
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+24))
	s = N
	l = L
	n = ag
	t = b
	goto c
o:
	y = 1
	F = e + y
	*I(p.Add(a, v(u(l0))+28)) = F
	G = d + y
	*I(p.Add(a, v(u(l0))+48)) = G
	aa = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = aa + y
	s = G
	l = F
	n = g
	t = b
	goto c
b:
	return 0
p:
	A = z
	goto q
f:
	if d == 0 {
		c = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = C
	k = *I(p.Add(a, u(l0)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6332, 1))))
	if R != 1 {
		goto g
	}
	if b != 0 {
		goto g
	}
	al = *I(p.Add(a, v(u(k))+12))
	am = *I(p.Add(a, v(u(l0))+44))
	an = Fn52155(m, al, am, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = an
	c = w
	goto a
g:
	if R != 0 {
		goto r
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ar = *I(p.Add(a, v(u(l0))+44))
	as = *I(p.Add(a, v(u(k))+1736))
	at = Fn24136(m, k, f+8, aq, ar, d, as, ap)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto e
	}
h:
	if b == 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l0))+44))
	ax = *I(p.Add(a, v(u(l0))+48))
	Fn25595(m, l0, f+8, aw, ax, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
s:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(l0))+44)) = az
	c = w
	goto a
r:
	S = d - b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = S
	T = Fn13858(m, k+4, S)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*I(p.Add(a, v(u(f))+8)) = T
	if T == 0 {
		goto e
	}
	goto h
	goto h
}
func Fn26027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, af, g, n, o, d, h, q, r, s, t, w, ag, x, y i
	var z, A, B, ah, k, l, ai, C, D, E, F, G, b, H, aj, K i
	var L, N, O, P, Q, R, ak, S, T, U, V, W, X, Y, al, Z i
	var aa, ab, ac, ad i
	var ae, am, an, ao, c, ap, aq, ar, as, at, au, av, aw, ax j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	n = 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+e*n)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+f*n)), 4, 4)))
	if o == d {
		h = base.B2i32(e < f)
	} else {
		h = base.B2i32(o < d)
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+q*12)), 4, 4)))
	if d == r {
		s = base.B2i32(f < q)
	} else {
		s = base.B2i32(d < r)
	}
	if s != 0 {
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		if h == 0 {
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = aq
			*J(p.Add(a, u(l1))) = c
			k = *I(p.Add(a, u(l2)))
			l = base.I32_wrap_i64(c)
			ai = *I(p.Add(a, u(l4)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
			D = 12
			E = *I(p.Add(a, base.MemoryEA(m, v(u(C+k*D)), 4, 4)))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(C+l*D)), 4, 4)))
			if E == F {
				G = base.B2i32(k < l)
			} else {
				G = base.B2i32(E < F)
			}
			if G != 1 {
				b = k
			} else {
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = ar
				*J(p.Add(a, u(l2))) = c
				b = l
			}
		} else {
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = ap
			*J(p.Add(a, u(l2))) = c
			b = base.I32_wrap_i64(c)
		}
	} else {
		if h == 0 {
			b = e
		} else {
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			am = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = am
			*J(p.Add(a, u(l2))) = ae
			t = *I(p.Add(a, u(l1)))
			w = *I(p.Add(a, u(l0)))
			ag = *I(p.Add(a, u(l4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
			y = 12
			z = *I(p.Add(a, base.MemoryEA(m, v(u(x+t*y)), 4, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(x+w*y)), 4, 4)))
			if z == A {
				B = base.B2i32(t < w)
			} else {
				B = base.B2i32(z < A)
			}
			if B == 1 {
				an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ao = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ao
				*J(p.Add(a, u(l1))) = an
				ah = *I(p.Add(a, u(l2)))
				b = ah
			} else {
				b = base.I32_wrap_i64(ae)
			}
		}
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = *I(p.Add(a, u(l4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	L = 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+H*L)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K+b*L)), 4, 4)))
	if N == O {
		P = base.B2i32(H < b)
	} else {
		P = base.B2i32(N < O)
	}
	if P != 1 {
	} else {
		as = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		at = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = at
		*J(p.Add(a, u(l3))) = as
		Q = *I(p.Add(a, u(l2)))
		R = *I(p.Add(a, u(l1)))
		ak = *I(p.Add(a, u(l4)))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
		T = 12
		U = *I(p.Add(a, base.MemoryEA(m, v(u(S+Q*T)), 4, 4)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(S+R*T)), 4, 4)))
		if U == V {
			W = base.B2i32(Q < R)
		} else {
			W = base.B2i32(U < V)
		}
		if W != 1 {
		} else {
			au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			av = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = av
			*J(p.Add(a, u(l2))) = au
			X = *I(p.Add(a, u(l1)))
			Y = *I(p.Add(a, u(l0)))
			al = *I(p.Add(a, u(l4)))
			Z = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
			aa = 12
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+X*aa)), 4, 4)))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+Y*aa)), 4, 4)))
			if ab == ac {
				ad = base.B2i32(X < Y)
			} else {
				ad = base.B2i32(ab < ac)
			}
			if ad != 1 {
			} else {
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ax = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ax
				*J(p.Add(a, u(l1))) = aw
			}
		}
	}
	return
}
func Fn26193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, d, E, F, e, l, G, n, H, b, J, K, af, L, g, ag i
	var ah, o, N, O, P, q, Q, r, f, s, c, R, h, S, t, ai i
	var j, T, U, V, aj, ak, al, am, an, ao, W, ap, w, x, y, z i
	var X, Y, aq, Z, k, A, aa, ab, ar, ac, ad, C, D i
	ae = m.G0
	d = ae - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	l = E + 4
	G = F
	n = 0
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 100, 4)))
	b = i(u(H)>>18)&1 + n
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if J != 0 {
		l = l + 4
		G = J
		n = b
		goto i
	}
	if u(b) < 17 {
		goto j
	}
	if l1 != 0 {
		goto k
	}
	K = 268357
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	Fn52178(m, 1655, 0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 1
c:
	m.G0 = d + 32
	return D
b:
	D = 0
	goto c
j:
	if b == 0 {
		goto b
	}
	L = b<<2 + 4
	g = Fn28304(m, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g != 0 {
		o = 0
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = L
	Fn52178(m, 1037, 1024, d+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = 1
m:
	N = *I(p.Add(a, v(u(l0))+48))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		C = o
		goto d
	}
	P = n + i(u(H)>>18)&1
	q = o
	Q = N
	r = O
	f = 0
n:
	s = q
	c = r
	R = Q
o:
	h = R + 4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if S&262144 == 0 {
		k = s
		A = f
		goto e
	}
	t = S&-786433 | 524288
	*I(p.Add(a, v(u(c))+100)) = t
	if s != 0 {
		Z = f
		goto f
	}
	if l1 == 0 {
		goto p
	}
	w = f
	x = t
	y = r
	z = q
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+w<<2)), 0, 4))) = y
	X = f + 1
	if x&16 != 0 {
		goto q
	}
	k = z
	A = X
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aa != 0 {
		q = k
		Q = h
		r = aa
		f = A
		goto n
	}
	C = k
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+b<<2)), 0, 4))) = 0
	if l1 != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4))) = b
	*I(p.Add(a, v(u(e))+68)) = g
s:
	D = base.B2i32(C != 0)
	goto c
k:
	K = 268248
	goto l
a:
	return 0
t:
	C = ac
	goto d
h:
	ab = 0
	Fn52178(m, 1488, ab, ab)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ac = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ad != 0 {
		s = ac
		c = ad
		R = h
		goto o
	}
	goto t
f:
	k = 1
	A = Z
	goto e
p:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 308, 1))))
	if ai != 1 {
		w = f
		x = t
		y = c
		z = 0
		goto g
	}
	j = 0
	T = e + 24
u:
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	ak = *I(p.Add(a, v(u(c))+40))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 112, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i) i)(m, U, aj, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto v
	}
	W = j + 1
	if P != W {
		j = W
		T = V
		goto u
	}
	goto h
v:
	if P == j {
		goto h
	}
	ap = *I(p.Add(a, v(u(c))+100))
	w = j
	x = ap
	y = c
	z = 0
	goto g
q:
	Y = 0
	Fn52178(m, 1502, Y, Y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Z = X
	goto f
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4))) = b
	*I(p.Add(a, v(u(e))+72)) = g
	goto s
}
func Fn26372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn26999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, c, d, T, y, U, z, A, V, q, C, e, g, k, h, D i
	var E, W, F, G, H, X, K, L, N, Y, l, n, f, Z, aa, ab i
	var ac, ad, r, O, s, ae, af, o, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, P, aq, ar, t, w, x, as, at, au, av, aw, ax, ay, az i
	var aA i
	var aB, Q, aC, aD, aE, aF j
	_ = ab
	R = m.G0
	c = R - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l1
	d = Fn27000(m, c, c+64, c+60)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	Q = 0
	*J(p.Add(a, u(d))) = Q
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8)))
	*J(p.Add(a, v(u(d))+12)) = Q
	y = d + 8
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = U
	z = 0
	*I(p.Add(a, u(y))) = z
	A = d + 20
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = V
	*I(p.Add(a, v(u(c))+52)) = l4
	*I(p.Add(a, v(u(c))+48)) = l3
	*J(p.Add(a, v(u(c))+24)) = aB
	*J(p.Add(a, v(u(c))+36)) = aC
	q = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if C != 0 {
		goto f
	}
	l = q
	n = q
a:
	f = Fn9012(m, 48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(aa)
	*I(p.Add(a, v(u(c))+72)) = l0
	*I(p.Add(a, v(u(c))+68)) = f
	ab = Fn27002(m, f+16, c+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	aF = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = aF
	*J(p.Add(a, u(f))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	*I(p.Add(a, v(u(f))+8)) = l
	ao = 1
	*B(p.Add(a, v(u(c))+76)) = b(ao)
	ap = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if P == 0 {
		goto h
	}
	*I(p.Add(a, u(l0))) = P
h:
	aq = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, aq, f)
	a = m.M
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = ar + 1
	t = 0
	*I(p.Add(a, v(u(c))+68)) = t
	w = c + 68
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(w))) = t
	if x == t {
		goto d
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))))
	if as != 1 {
		goto i
	}
	Fn25124(m, x+16)
	a = m.M
i:
	Fn9018(m, x, 48)
	a = m.M
d:
	at = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < at {
		goto j
	}
	au = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, au)
	a = m.M
j:
	av = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < av {
		goto k
	}
	aw = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aw)
	a = m.M
k:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < ax {
		goto l
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	Fn9058(m, ay)
	a = m.M
l:
	az = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < az {
		goto m
	}
	aA = *I(p.Add(a, u(d)))
	Fn9058(m, aA)
	a = m.M
m:
	m.G0 = c + 80
	return
b:
	return
c:
	af = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 24
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 23, 1))))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, v(u(o))+12))
	Fn9058(m, ah)
	a = m.M
n:
	ai = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < ai {
		goto o
	}
	aj = *I(p.Add(a, u(o)))
	Fn9058(m, aj)
	a = m.M
o:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < ak {
		goto p
	}
	al = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, al)
	a = m.M
p:
	am = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < am {
		goto q
	}
	an = *I(p.Add(a, u(d)))
	Fn9058(m, an)
	a = m.M
q:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto b
f:
	g = C
	h = q
	e = g
	k = h
e:
	D = e + 16
	E = Fn25398(m, c+24, D)
	a = m.M
	if E&255 != 0 {
		F = E
		goto r
	}
	W = Fn25398(m, c+36, e+28)
	a = m.M
	F = W
r:
	if -1 < base.I32_extend8_s(F) {
		goto s
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if G != 0 {
		g = G
		h = e
		e = g
		k = h
		goto e
	}
	l = e
	n = e
	goto a
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if Y != 0 {
		goto d
	}
	l = e
	n = k
	goto a
s:
	H = Fn25398(m, D, c+24)
	a = m.M
	if H&255 != 0 {
		K = H
		goto u
	}
	X = Fn25398(m, e+28, c+36)
	a = m.M
	K = X
u:
	if -1 < base.I32_extend8_s(K) {
		goto t
	}
	L = e + 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if N != 0 {
		g = N
		h = L
		e = g
		k = h
		goto e
	}
	l = e
	n = L
	goto a
g:
	ad = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = c + 68
	O = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = O
	if s == O {
		goto v
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 1))))
	if ae != 1 {
		goto w
	}
	Fn25124(m, s+16)
	a = m.M
w:
	Fn9018(m, s, 48)
	a = m.M
v:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto c
}
func Fn27638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, c, k, Y, Z, aa, ab, A, ac, ad, C, ae, af, f, ag, D i
	var ah, ai, aj, ak, al, l, am, an, ao, ap, E, aq, F, ar, as, at i
	var n, au, G, av, o, aw, g, J, q, K, ax, r, L, s, ay, az i
	var aA, t, aB, N, aC, O, aD, P, aE, aF, w, Q, aG, x, aH, aI i
	var aJ, aK, d i
	var aL, R, y, e, S, T, U, z, V, W j
	X = m.G0
	c = X - 848
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if k == 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 84, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	A = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4))) = A
	*I(p.Add(a, v(u(c))+544)) = A
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))) = b(ac)
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+548)) = ad
	*I(p.Add(a, v(u(c))+540)) = c + 560
	C = *I(p.Add(a, v(u(l2))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 144, 4)))
	f = m.T0[af].(func(*base.Module, i, i) i)(m, C, c+540)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if f != 0 {
		goto f
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = D
	O = D
g:
	aD = i(*B(p.Add(a, v(u(c))+556)))
	if aD != 1 {
		w = O
		goto h
	}
	P = 0
	*I(p.Add(a, v(u(c))+552)) = P
	*B(p.Add(a, v(u(c))+556)) = b(P)
	aE = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, aE)
	a = m.M
	aF = *I(p.Add(a, v(u(l2))+16))
	w = aF
h:
	if w == 0 {
		goto i
	}
	Q = w
j:
	Fn25230(m, l1, Q, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	x = *I(p.Add(a, v(u(l2))+4))
	if x == 0 {
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 244, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
c:
	m.G0 = c + 848
	return d
d:
	d = 0
	goto c
k:
	t = 1
	aB = i(*B(p.Add(a, v(u(c))+556)))
	if aB != t {
		d = t
		goto c
	}
	N = 0
	*I(p.Add(a, v(u(c))+552)) = N
	*B(p.Add(a, v(u(c))+556)) = b(N)
	aC = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, aC)
	a = m.M
	d = t
	goto c
e:
	F = *I(p.Add(a, v(u(l2))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 132, 4)))
	R = m.T0[as].(func(*base.Module, i) j)(m, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = Fn52007(m, base.I32_wrap_i64(R), 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = n
	if n != 0 {
		Q = n
		goto j
	}
	y = base.I64_extend32_s(R)
	G = c + 560
	av = m.G0
	o = av - 16
	m.G0 = o
	if -1 < y {
		e = y
		g = G
		goto l
	}
	aw = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aw)
	e = 0 - y
	g = c + 561
l:
	J = Fn65655(m, o+15, e)
	a = m.M
	q = g + J
	if J&1 != 0 {
		goto m
	}
	r = q
	U = e
n:
	if u(r) <= u(g) {
		goto o
	}
	L = r
	z = U
p:
	s = L + -2
	V = 100
	W = base.I64_div_u_s(z, V)
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(z-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(ay)
	if u(g) < u(s) {
		L = s
		z = W
		goto p
	}
o:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(az)
	m.G0 = o + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 560
	Fn52178(m, 1273, 0, c+16)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		d = 1
		goto c
	}
a:
	return 0
b:
	ao = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))))
	if ap != 1 {
		goto q
	}
	E = 0
	*I(p.Add(a, v(u(c))+552)) = E
	*B(p.Add(a, v(u(c))+556)) = b(E)
	aq = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, aq)
	a = m.M
q:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ak = Fn25226(m, c+24, 512, ah, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+536)) = ak
	base.MemoryFill(m, c+652, i(0), i(196))
	l = Fn52008(m, c+24, 0, c+652)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l
	if l != 0 {
		O = l
		goto g
	}
	*I(p.Add(a, u(c))) = c + 24
	Fn52178(m, 1273, 0, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto k
m:
	K = q + -1
	S = 10
	T = base.I64_div_u_s(e, S)
	ax = base.I32_wrap_i64(e-T*S) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ax)
	r = K
	U = T
	goto n
}
func Fn27691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var at u
	a := m.M
	var z, au, c, A, av, aw, ax, ay, V, C, az, aA, W, aB, aC, aD i
	var X, aE, aF, D, Y, aG, Z, aH, aI, aa, aJ, aK, d, E, q, ab i
	var r, F, aL, f, ac, ad, aM, aN, s, ae, G, aO, g, af, ag, aP i
	var H, aQ, aR, e, h, l, K, t, ah, ai, n, aj, aS, w, aT, ak i
	var x, o, aU, al, L, am, N, aV, aW, y, aX, O, aY, an, aZ, a0 i
	var a1, a2, ao, a3, ap, a4, a5, a6, P, Q, aq, R, ar, S, T, a7 i
	var as i
	var a8 j
	_, _, _, _, _, _ = aJ, aL, aO, aW, a0, a5
	z = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(z)
	*I(p.Add(a, v(u(c))+24)) = z
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if A == z {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 244, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	V = 1
	if ax != 0 {
		D = V
		goto e
	}
	C = *I(p.Add(a, v(u(l2))+4))
	if C == 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 144, 4)))
	W = m.T0[aA].(func(*base.Module, i, i) i)(m, C, c+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	if W == 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if aF == 0 {
		D = V
		goto e
	}
a:
	D = 0
e:
	Y = 1
	aG = i(*B(p.Add(a, v(u(c))+28)))
	if aG != Y {
		goto i
	}
	Z = 0
	*I(p.Add(a, v(u(c))+24)) = Z
	*B(p.Add(a, v(u(c))+28)) = b(Z)
	aH = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aH)
	a = m.M
i:
	if D != 0 {
		as = Y
		goto j
	}
	aI = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	aJ = Fn9563(m, aa+4, aI)
	a = m.M
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aK)
	d = 0
	E = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if E == d {
		goto b
	}
	q = 18381848
	ab = q
	r = E
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aL = base.B2i32(F < d)
	if F < d {
		goto l
	}
	f = r
m:
	if F < d {
		goto n
	}
	ac = 0
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r+ac)), 0, 4)))
	if ad != 0 {
		ab = f
		r = ad
		goto k
	}
	if f != q {
		goto p
	}
q:
	s = E
	ae = q
r:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aO = base.B2i32(G < d)
	if G < d {
		goto s
	}
	g = s
t:
	if G < d {
		goto u
	}
	af = 0
v:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s+af)), 0, 4)))
	if ag != 0 {
		s = ag
		ae = g
		goto r
	}
	if g == q {
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if d < aP {
		goto b
	}
	H = g + 24
f:
	aQ = 0
	aR = *I(p.Add(a, k[21]))
	e = H
	h = aQ
	l = aR
g:
	K = 18382896
	if l == 0 {
		w = K
		goto c
	}
	t = l
	ah = 18381848
w:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if ai < 0 {
		goto x
	}
	n = t
y:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(ai)>>29)&4)), 0, 4)))
	if aj != 0 {
		t = aj
		ah = n
		goto w
	}
	if n == 18381848 {
		w = K
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if 0 < aS {
		w = K
		goto c
	}
	w = n + 24
c:
	if e != w {
		goto z
	}
	aT = 0
	ak = *I(p.Add(a, k[22]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))) = b(aT)
	x = ak + 4
A:
	at++
	if at&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	al = 0
	L = o & 2147483647
	if L == 1 {
		goto B
	}
	am = o + -1
C:
	if L == 2147483647 {
		goto D
	}
	N = am
E:
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(o), base.Ui32(N)))
	if o != aV {
		goto A
	}
	if N != 0 {
		goto h
	}
	if aU != 0 {
		goto F
	}
	if -1 < o {
		goto h
	}
F:
	aW = Fn9368(m, x, L)
	a = m.M
h:
	as = h
j:
	m.G0 = c + 32
	return as & 1
d:
	aC = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aD != 1 {
		goto G
	}
	X = 0
	*I(p.Add(a, v(u(c))+24)) = X
	*B(p.Add(a, v(u(c))+28)) = b(X)
	aE = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aE)
	a = m.M
G:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
H:
	return 0
b:
	H = 18382896
	goto f
l:
	f = ab
	goto m
n:
	ac = 4
	goto o
p:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if d < aM {
		goto q
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	H = aN
	goto f
s:
	g = ae
	goto t
u:
	af = 4
	goto v
x:
	n = ah
	goto y
z:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if y == 0 {
		P = h
		Q = l
		goto I
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 7988, 4)))
	O = aX + 1168
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aY&15 != 0 {
		goto J
	}
	an = 0
	aZ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4))), base.Ui32(an), base.Ui32(i(10))))
	if aZ == an {
		goto K
	}
J:
	a0 = Fn9547(m, O, 0)
	a = m.M
K:
	a1 = *I(p.Add(a, v(u(y))+v(k[23])))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a1, i(1500), 4)))))
	if a2 == 0 {
		ap = h
		goto L
	}
	ao = 0
	Fn52178(m, 3017, ao, ao)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto H
	}
	ap = 1
L:
	a4 = *I(p.Add(a, v(u(y))+v(k[23])))
	a5 = Fn9550(m, a4+1168)
	a = m.M
	a6 = *I(p.Add(a, k[21]))
	P = ap
	Q = a6
I:
	aq = *I(p.Add(a, v(u(e))+4))
	if aq == 0 {
		goto M
	}
	R = aq
N:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ar != 0 {
		R = ar
		goto N
	}
	e = R
	h = P
	l = Q
	goto g
B:
	am = al
	goto C
D:
	N = al
	goto E
M:
	S = e
O:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if base.B2i32(S == a7) == 0 {
		S = T
		goto O
	}
	e = T
	h = P
	l = Q
	goto g
}
func Fn28513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, c, o, x, d, y, z, A, q, C, D, E, r, F, G i
	var H, K, L, e, N, k, O, l, P, Q, R, T, V, W, n, X i
	var Y, Z, aa, f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, h i
	var al, am, an, ao, ap, aq, ar, as, s i
	var at, au, av, aw, ax j
	_, _, _ = G, R, V
	t = l1
	w = m.G0
	c = w - 48
	m.G0 = c
	o = Fn9013(m, 376, 9685386)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		f = 0
		goto b
	}
	if o == 0 {
		goto f
	}
	d = Fn28322(m, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	q = 36
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4))) = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4))) = 3
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = D + E + 12
	if r == 0 {
		goto i
	}
	base.MemoryCopy(m, d+40, l0, r)
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 1))) = b(t)
	*I(p.Add(a, v(u(d))+212)) = 0
	F = 1
	*B(p.Add(a, v(u(d))+208)) = b(F)
	G = Fn28510(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		f = d
		goto b
	}
	K = *I(p.Add(a, v(u(d))+44))
	L = *I(p.Add(a, v(u(d))+48))
	e = Fn9782(m, c+28, d+44, K+L+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		f = d
		goto b
	}
	k = Fn28515(m, c+20, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		n = d
		goto c
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = 0
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	*J(p.Add(a, v(u(c))+8)) = au
	Fn28516(m, c+40, e, e, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	g = *I(p.Add(a, v(u(c))+12))
	if g == 0 {
		goto d
	}
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if ag != 0 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn7929(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	h = *I(p.Add(a, v(u(k))+4))
	if h == 0 {
		goto e
	}
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if al != 0 {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	m.T0[an].(func(*base.Module, i))(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn7929(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aq {
		goto k
	}
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ar, as&2147483647)
	a = m.M
k:
	s = af ^ 1
l:
	m.G0 = c + 48
	return s & 1
b:
	ab = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto m
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
m:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 376
	Fn52178(m, 1037, 1024, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		f = 0
		goto b
	}
	s = 1
	goto l
g:
	z = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, o)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
c:
	X = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Y {
		goto n
	}
	Z = *I(p.Add(a, u(e)))
	aa = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	f = n
	goto b
j:
	Q = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn28438(m, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		n = l
		goto c
	}
	V = Fn28438(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		n = l
		goto c
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	n = l
	goto c
}
func Fn28534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn33655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bC, c, e, bD, w, n, x, bE, bF, al, y, am, bG, an, f, z i
	var q, r, ao, ap, aq, A, P, ar, bH, Y, as, Q, bI, bJ, bK, at i
	var R, au, av, Z, aw, ax, bL, bM, ay, C, az, bN, g, E, s, t i
	var aA, aB, aC, F, S, aD, bO, aa, aE, T, bP, bQ, bR, aF, U, aG i
	var aH, ab, aI, aJ, bS, V, ac, ad, aK, aL, aM, ae, bT, aN, bU, G i
	var aO, bV, H, bW, aP, bX, aQ, aR, bY, af, aS, h, aT, aU, aV, K i
	var aW, aX, aY, aZ, a0, N, bZ, a1, a2, a3, a4, b0, b1, ag, b2, b3 i
	var ah, b4, a5, b5, b6, b7, a6, k, a7, ai, W, a8, a9, L, o, O i
	var ba, b8, X, b9, bb, bc, bd, ca, be, bf, cb, bg, bh, cc, bi, bj i
	var cd, l, bk, bl, aj, bm, ak, bn i
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct j
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	var cE, cF, bo, cG, cH, bp, cI, cJ, bq, cK, cL, br, cM, cN, bs, cO d
	var cP, bt, bu, cQ, bv, bw, cR, bx, cS, cT, by, bz, cU, bA, cV, bB d
	_, _, _, _ = bZ, b9, ca, cb
	bC = m.G0
	c = bC - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn33289(m, c+160, l0, l1, l3, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 1))))
	if w == 100 {
		l = l5
		goto a
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ce
	*I(p.Add(a, v(u(c))+8)) = 10841392
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = cf
	base.MemoryCopy(m, c+32, l2+24, i(128))
	n = e + 224
	switch w + -105 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	if w == 116 {
		goto e
	}
q:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if w != 99 {
		goto s
	}
	if aN&1 != 0 {
		goto t
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	if bU == 0 {
		goto f
	}
	G = e + 56
	aO = 0
	bV = m.G0
	H = bV - 16
	m.G0 = H
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	aP = *I(p.Add(a, v(u(n))+36))
	if bW*aP != -1 {
		af = aO
		goto j
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if bX != 2 {
		af = aO
		goto j
	}
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	if aP == 1 {
		goto u
	}
	aQ = l0
v:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8)))
	bs = base.F64_sub(cM, cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 8)))
	bt = base.F64_sub(cO, cP)
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.F64_add(base.F64_mul(bs, bs), base.F64_mul(bt, bt))
	*J(p.Add(a, u(H))) = 0
	bY = Fn29370(m, H+8, H)
	a = m.M
	af = bY
j:
	m.G0 = H + 16
	if af != 0 {
		goto w
	}
	aS = 8
	h = c + aS
	aT = e + aS
	aU = Fn32972(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 5
	ak = 24
	aV = G + aU*ak
	co = *J(p.Add(a, base.MemoryEA(m, v(u(aV+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 8))) = co
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(aV+16)), 0, 8)))
	*J(p.Add(a, v(u(h))+8)) = cp
	bn = 88
	K = G + aU*56
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bn)), 0, 8))) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(K+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(K+bn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(K+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = cv
	aW = 1
	aX = *I(p.Add(a, v(u(n))+36))
	aY = Fn33310(m, aT)
	a = m.M
	aZ = Fn33302(m, aT)
	a = m.M
	if aX == aW {
		goto x
	}
	a0 = aZ
y:
	N = aX * a0
	bZ = base.B2i32(N == 1)
	if N == 1 {
		goto z
	}
	a1 = aW
A:
	if N != 0 {
		goto B
	}
	a2 = 4
C:
	*I(p.Add(a, v(u(h))+96)) = a2
	if N == 1 {
		goto D
	}
	a3 = 2
E:
	if N != 0 {
		goto F
	}
	a4 = 4
G:
	*I(p.Add(a, v(u(h))+40)) = a4
	if aY != 0 {
		goto H
	}
	b0 = Fn33194(m, l0)
	a = m.M
	ag = b0
I:
	bu = *D(p.Add(a, v(u(h))+8))
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	bv = base.F64_sub(bu, cQ)
	bw = *D(p.Add(a, v(u(h))+16))
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
	bx = base.F64_sub(bw, cR)
	*D(p.Add(a, v(u(h))+88)) = base.F64_add(base.F64_mul(bv, bv), base.F64_mul(bx, bx))
	if aZ != 0 {
		goto J
	}
	b2 = Fn33194(m, l1)
	a = m.M
	cS = *D(p.Add(a, v(u(h))+16))
	cT = *D(p.Add(a, v(u(h))+8))
	ah = b2
	by = cT
	bz = cS
K:
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	bA = base.F64_sub(by, cU)
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	bB = base.F64_sub(bz, cV)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 8))) = base.F64_add(base.F64_mul(bA, bA), base.F64_mul(bB, bB))
	Fn33661(m, l5, c+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	l = l5
a:
	m.G0 = c + 448
	return l
b:
	return 0
e:
	bi = 8
	bj = c + bi
	Fn33668(m, l0, l1, bj, e+56, n, e+bi, l3)
	a = m.M
	Fn33661(m, l5, bj)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	l = l5
	goto a
p:
	V = c + 8
	ac = 56
	ad = e + ac
	aK = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4))) = aK
	bk = 80
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(e+bk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cg
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	*J(p.Add(a, v(u(V))+8)) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = ci
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bk)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8))) = ck
	bl = 144
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bl)), 0, 8))) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(e+bl)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 120, 8))) = cn
	aL = c + 48
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	ae = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+base.B2i32(aM != ae)*ac)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(aL+base.B2i32(aM == ae)*ac)), 0, 4))) = aK
	Fn33661(m, l5, c+8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	l = l5
	goto a
r:
	x = e + 56
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if bE != 1 {
		goto L
	}
	bF = m.G0
	al = 16
	y = bF - al
	m.G0 = y
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	bo = base.F64_sub(cE, cF)
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	bp = base.F64_sub(cG, cH)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_add(base.F64_mul(bo, bo), base.F64_mul(bp, bp))
	*J(p.Add(a, u(y))) = 0
	bG = Fn29370(m, y+8, y)
	a = m.M
	m.G0 = y + al
	if bG != 0 {
		goto e
	}
	an = 8
	f = c + an
	z = e + an
	Fn33671(m, f, 4, x, n)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	r = Fn33301(m, z)
	a = m.M
	if q != 0-r {
		goto M
	}
	ao = c + 48
	ap = -1
	aq = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+base.B2i32(r == ap)*aq)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+base.B2i32(r != ap)*aq)), 0, 4))) = 1
c:
	Fn33661(m, l5, c+8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	l = l5
	goto a
L:
	bM = m.G0
	ay = 16
	C = bM - ay
	m.G0 = C
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8)))
	bq = base.F64_sub(cI, cJ)
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 8)))
	br = base.F64_sub(cK, cL)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_add(base.F64_mul(bq, bq), base.F64_mul(br, br))
	*J(p.Add(a, u(C))) = 0
	bN = Fn29370(m, C+8, C)
	a = m.M
	m.G0 = C + ay
	if bN != 0 {
		goto e
	}
	g = c + 8
	E = e + 32
	Fn33671(m, g, 4, x, n)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	t = Fn33301(m, E)
	a = m.M
	if s != 0-t {
		goto N
	}
	aA = c + 48
	aB = -1
	aC = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+base.B2i32(t != aB)*aC)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+base.B2i32(t == aB)*aC)), 0, 4))) = 1
d:
	Fn33661(m, l5, c+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	l = l5
	goto a
M:
	A = Fn33302(m, z)
	a = m.M
	P = Fn33303(m, z)
	a = m.M
	if r&q != -1 {
		goto O
	}
	if A == 1 {
		ar = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = ar
		*I(p.Add(a, v(u(f))+40)) = ar
		bH = 1
		*B(p.Add(a, v(u(f))+28)) = b(bH)
		goto c
	}
O:
	if q != 1 {
		goto g
	}
	if r != 1 {
		goto g
	}
	if A != -1 {
		goto g
	}
	Y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = Y
	*B(p.Add(a, v(u(f))+28)) = b(Y)
	if P == -1 {
		goto P
	}
	as = 3
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = as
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
	bI = Fn33299(m, z)
	a = m.M
	bJ = Fn33304(m, z)
	a = m.M
	if bI*bJ != 1 {
		R = Q
		goto l
	}
	bK = Fn33300(m, z)
	a = m.M
	if bK*P == -1 {
		goto R
	}
	at = Q
S:
	R = at
l:
	au = c + 48
	av = 56
	Z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(au+R*av)), 0, 4))) = Z
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))) = b(Z)
	*I(p.Add(a, base.MemoryEA(m, v(u(au+(R^Z)*av)), 0, 4))) = 2
	goto c
P:
	as = Y
	goto Q
k:
	if r != 0 {
		goto T
	}
	if q != A {
		goto U
	}
	Fn33672(m, l0, l1, l3, 1, 2, f)
	a = m.M
	goto c
R:
	at = Q ^ 1
	goto S
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = 8
	goto c
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	aw = 1
	if A == aw {
		goto V
	}
	ax = aw
W:
	*I(p.Add(a, v(u(f))+40)) = ax
	goto c
V:
	ax = 2
	goto W
N:
	F = Fn33302(m, E)
	a = m.M
	S = Fn33303(m, E)
	a = m.M
	if t&s != -1 {
		goto X
	}
	if F == 1 {
		aD = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = aD
		*I(p.Add(a, v(u(g))+40)) = aD
		bO = 1
		*B(p.Add(a, v(u(g))+28)) = b(bO)
		goto d
	}
X:
	if s != 1 {
		goto h
	}
	if t != 1 {
		goto h
	}
	if F != -1 {
		goto h
	}
	aa = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = aa
	*B(p.Add(a, v(u(g))+28)) = b(aa)
	if S == -1 {
		goto Y
	}
	aE = 3
Z:
	*I(p.Add(a, v(u(g))+40)) = aE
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
	bP = Fn33299(m, E)
	a = m.M
	bQ = Fn33304(m, E)
	a = m.M
	if bP*bQ != 1 {
		U = T
		goto n
	}
	bR = Fn33300(m, E)
	a = m.M
	if bR*S == -1 {
		goto aa
	}
	aF = T
ab:
	U = aF
n:
	aG = c + 48
	aH = 56
	ab = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+U*aH)), 0, 4))) = ab
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+(U^ab)*aH)), 0, 4))) = 2
	goto d
Y:
	aE = aa
	goto Z
m:
	if t != 0 {
		goto ac
	}
	if s != F {
		goto ad
	}
	Fn33673(m, l1, l0, l3, 1, 2, g)
	a = m.M
	goto d
aa:
	aF = T ^ 1
	goto ab
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = 8
	goto d
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = 3
	aI = 1
	if F == aI {
		goto ae
	}
	aJ = aI
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = aJ
	goto d
ae:
	aJ = 2
	goto af
f:
	a6 = 8
	k = c + a6
	a7 = 56
	ai = e + a7
	W = e + a6
	a8 = Fn32972(m, ai)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 6
	aj = 24
	a9 = ai + a8*aj
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(a9+aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 8))) = cw
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(a9+16)), 0, 8)))
	*J(p.Add(a, v(u(k))+8)) = cx
	L = ai + a8*a7
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(L+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cz
	bm = 88
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(L+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bm)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 8))) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(L+bm)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(L+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = cD
	o = Fn33309(m, W)
	a = m.M
	O = Fn33310(m, W)
	a = m.M
	ba = Fn33301(m, W)
	a = m.M
	if O != ba {
		goto o
	}
	b8 = Fn33313(m, W)
	a = m.M
	if b8*o != -1 {
		goto ag
	}
	X = 1
	b9 = base.B2i32(o == X)
	if o == X {
		goto ah
	}
	bb = X
ai:
	*I(p.Add(a, v(u(k))+96)) = bb
	if o == X {
		goto aj
	}
	bc = 2
ak:
	*I(p.Add(a, v(u(k))+40)) = bc
i:
	if w != 99 {
		goto al
	}
	*I(p.Add(a, v(u(c))+32)) = 5
al:
	Fn33661(m, l5, c+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	l = l5
	goto a
w:
	b7 = i(*B(p.Add(a, v(u(e))+225)))
	if b7 != 0 {
		l = l5
		goto a
	}
	goto f
s:
	if w != 101 {
		l = l5
		goto a
	}
	if aN&1 == 0 {
		goto f
	}
	l = l5
	goto a
t:
	a5 = 8
	Fn33666(m, l0, l1, c+a5, c+444, e, e+a5)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	b6 = *I(p.Add(a, v(u(c))+444))
	l = b6
	goto a
u:
	aQ = l1
	goto v
x:
	a0 = aY
	goto y
z:
	a1 = 2
	goto A
B:
	a2 = a1
	goto C
D:
	a3 = 1
	goto E
F:
	a4 = a3
	goto G
H:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ag = b1
	goto I
J:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ah = b3
	by = bu
	bz = bw
	goto K
o:
	if ba*O == -1 {
		goto am
	}
	ca = base.B2i32(o == -1)
	if o == -1 {
		goto an
	}
	be = 2
ao:
	*I(p.Add(a, v(u(k))+96)) = be
	if o == -1 {
		goto ap
	}
	bf = 1
aq:
	*I(p.Add(a, v(u(k))+40)) = bf
	goto i
ag:
	if o != 0 {
		goto o
	}
	bd = 2
	Fn33672(m, l0, l1, l3, bd, bd, k)
	a = m.M
	goto i
ah:
	bb = 2
	goto ai
aj:
	bc = 1
	goto ak
am:
	cb = base.B2i32(O == -1)
	if O == -1 {
		goto ar
	}
	bg = 2
as:
	*I(p.Add(a, v(u(k))+96)) = bg
	if O == -1 {
		goto at
	}
	bh = 1
au:
	*I(p.Add(a, v(u(k))+40)) = bh
	goto i
an:
	be = 1
	goto ao
ap:
	bf = 2
	goto aq
ar:
	bg = 1
	goto as
at:
	bh = 2
	goto au
}
func Fn36632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, k, t, w, x, y, l, z, A, C, E, F, e, G, H i
	var J, K, L, N, O, P, Q, R, S, T, c, U, V, W, X, Y i
	var Z, h, aa, ab, ac, ad, f, ae, af, ag, ah, ai, n, aj, ak, al i
	var am, an, ao, ap, o, q, aq, ar, as, at, au, av, aw, ax, g, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(j)
	k = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = k + j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 4))) = x
	l = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = l + 4
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = C
	F = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = F + 4
	e = 0
d:
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(J) <= u(e) {
		goto e
	}
	if e != 0 {
		goto f
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
g:
	U = *I(p.Add(a, v(u(l0))+16))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 44, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = X
	Z = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = Z + 4
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 108, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	f = 0
h:
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u(ag) <= u(f) {
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 68, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, c, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 168, 4)))
	aN = m.T0[ao].(func(*base.Module, i, d) d)(m, n, aM)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = aN
	o = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = o + 8
	q = *I(p.Add(a, v(u(l0))+4))
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 68, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, c, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 8)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 160, 4)))
	aP = m.T0[av].(func(*base.Module, i, d) d)(m, q, aO)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = aP
		ax = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = ax + 8
		f = f + 1
		goto h
	}
a:
	return 0
c:
	e = e + 1
	goto d
b:
	g = 0
i:
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 44, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if u(aA) <= u(g) {
		goto c
	}
	aC = *I(p.Add(a, v(u(l0))+16))
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 68, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, c, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = aQ
	r = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = r + 8
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 68, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, c, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aR
	aL = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = aL + 8
	g = g + 1
	goto i
e:
	return 1
f:
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, l1, e+-1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto g
}
func Fn36675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, e, z, A, C, D, E, o, F, G, h, q, f, H, J i
	var K, L, N, O, P, Q, j, R, r, S, T, k, s, g, U, V i
	var W, X, Y, Z, l, aa, t, ab, ac, ad, w, n, x, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, d i
	y = m.G0
	c = y - 64
	m.G0 = c
	e = 1
	z = Fn18138(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = e
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	switch C + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
e:
	ap = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ap)
	d = 0
b:
	m.G0 = c + 64
	return d
a:
	return 0
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	t = 0
	ab = Fn9863(m, aa, l1, 245, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		d = e
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 98, 1))))
	x = n + -245
	if 8 < u(x) {
		goto l
	}
	if i(1)<<(uint(x)%32)&497 != 0 {
		goto m
	}
l:
	if n == 6 {
		goto e
	}
	if n != 15 {
		goto n
	}
m:
	ae = *I(p.Add(a, v(u(w))+44))
	if ae != 15060140 {
		goto e
	}
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 664, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = ah
	*I(p.Add(a, v(u(c))+48)) = 261925
	Fn52178(m, 3064, 0, c+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = e
	goto b
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	r = 0
	S = Fn9863(m, R, l1, 8, r, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		d = e
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 98, 1))))
	if 15 < u(g) {
		goto o
	}
	if i(1)<<(uint(g)%32)&846 != 0 {
		l = k
		goto c
	}
	if g == 15 {
		goto p
	}
o:
	if 2 <= u(g+-253) {
		goto q
	}
p:
	U = *I(p.Add(a, v(u(s))+44))
	if U != 15060140 {
		l = k
		goto c
	}
q:
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 664, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = X
	*I(p.Add(a, v(u(c))+16)) = 125390
	Fn52178(m, 3064, 0, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = e
	goto b
f:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = O
	*I(p.Add(a, u(c))) = 969204
	Fn52178(m, 3064, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = e
	goto b
g:
	K = *I(p.Add(a, v(u(q))+44))
	if K != 15060140 {
		j = h
		goto d
	}
	goto f
h:
	if 2 <= u(f+-253) {
		goto f
	}
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+116))
	l = J
	goto c
j:
	H = *I(p.Add(a, v(u(l0))+116))
	j = H
	goto d
k:
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	o = 0
	F = Fn9863(m, E, l1, 8, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = e
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 98, 1))))
	if 15 < u(f) {
		goto h
	}
	if i(1)<<(uint(f)%32)&846 != 0 {
		j = h
		goto d
	}
	if f != 15 {
		goto h
	}
	goto g
n:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 664, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = am
	*I(p.Add(a, v(u(c))+32)) = 261925
	Fn52178(m, 3064, 0, c+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn36750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, f, t, L, N, O, w, x, l, y, z, A, d, P, Q i
	var g, n, C, D, R, o, q, r, h, S, k, E, T, U, V, W i
	var X, Y, e, Z, aa, ab, ac, ad, ae, s, af, ag, ah, ai, F, G i
	var aj, ak, al, am, an, H, J i
	var ao, ap, aq j
	_, _, _, _, _, _ = T, W, ab, ad, ag, ak
	K = m.G0
	c = K - 48
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(t) <= u(f) {
		goto c
	}
	L = Fn23507(m, f, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	H = L + 32
	*I(p.Add(a, v(u(l0))+4)) = H
	J = H
e:
	*I(p.Add(a, v(u(l0))+4)) = J
	m.G0 = c + 48
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = f - w
	l = x>>5 + 1
	if 134217728 <= u(l) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	y = t - w
	z = y >> 4
	if u(l) < u(z) {
		goto g
	}
	A = l
h:
	if u(y) < 2147483616 {
		goto i
	}
	d = 134217727
j:
	if d != 0 {
		goto k
	}
	g = 0
l:
	*I(p.Add(a, v(u(c))+4)) = g
	n = g + x
	*I(p.Add(a, v(u(c))+12)) = n
	C = g + d<<5
	*I(p.Add(a, v(u(c))+16)) = C
	*I(p.Add(a, v(u(c))+8)) = n
	D = Fn23507(m, n, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	o = D + 32
	*I(p.Add(a, v(u(c))+12)) = o
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+4))
	h = D + (q - r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = h
	*I(p.Add(a, v(u(c))+40)) = h
	S = 0
	*B(p.Add(a, v(u(c))+36)) = b(S)
	*I(p.Add(a, v(u(c))+24)) = l0
	*I(p.Add(a, v(u(c))+32)) = c + 44
	*I(p.Add(a, v(u(c))+28)) = c + 40
	k = q
	E = h
m:
	if k == r {
		goto n
	}
	T = Fn23507(m, E, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto o
	}
	ai = *I(p.Add(a, v(u(c))+44))
	F = 32
	G = ai + F
	*I(p.Add(a, v(u(c))+44)) = G
	k = k + F
	E = G
	goto m
d:
	O = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
a:
	return
f:
	Fn37055(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9770(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 134217728 <= u(d) {
		goto p
	}
	P = Fn9012(m, d<<5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto l
g:
	A = z
	goto h
i:
	d = A
	goto j
b:
	aj = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn37054(m, c+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
n:
	Y = 1
	*B(p.Add(a, v(u(c))+36)) = b(Y)
	e = q
q:
	if e == r {
		goto r
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = e + 32
	goto q
o:
	V = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn37053(m, c+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto b
r:
	ad = Fn37053(m, c+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = h
	af = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = C
	*I(p.Add(a, v(u(c))+8)) = s
	*I(p.Add(a, v(u(c))+12)) = s
	*I(p.Add(a, v(u(c))+16)) = af
	*I(p.Add(a, v(u(c))+4)) = s
	ag = Fn37054(m, c+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	J = o
	goto e
	goto a
}
func Fn37997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, c, E, F, r, G, H, K, L, N, O, d, P, Q, R, S i
	var T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var s, o, ay, az, aA, aB, aC, t, f, aD, w, g, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, x, q, aU, aV i
	var aW, aX, aY, y, h, aZ, a0, z, k, a1, A, l, a2, C, n i
	var a3, a4, a5 j
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	r = F + -48
	if 22 < u(r) {
		goto e
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(l4))+9)) = b(G)
f:
	L = i(*B(p.Add(a, v(u(l4))+9)))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, v(u(c))+64)) = l4
	Fn37998(m, c+68, l0, l1, c+64, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l4))+9)))
	if O != 0 {
		goto a
	}
	d = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = l2
	*I(p.Add(a, u(d))) = l4
	P = Fn38003(m, l4)
	a = m.M
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = Q | 1
h:
	R = *I(p.Add(a, u(d)))
	S = Fn38006(m, R)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = T | 2
i:
	U = *I(p.Add(a, v(u(c))+68))
	V = *I(p.Add(a, v(u(c))+72))
	Fn38000(m, U, V, l0, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l4))+9)))
	if X != 0 {
		goto a
	}
	e = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = l3
	*I(p.Add(a, u(e))) = l4
	Y = Fn37891(m, l4)
	a = m.M
	if Y != 0 {
		goto j
	}
	Z = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = Z | 1
j:
	aa = *I(p.Add(a, u(e)))
	ab = Fn37893(m, aa)
	a = m.M
	if ab != 0 {
		goto k
	}
	ac = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = ac | 2
k:
	ad = *I(p.Add(a, v(u(c))+68))
	ae = *I(p.Add(a, v(u(c))+72))
	Fn38002(m, ad, ae, l1, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, v(u(l4))+9)))
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+68))
	ai = *I(p.Add(a, v(u(c))+72))
	if ah == ai {
		goto a
	}
	aj = *I(p.Add(a, v(u(l4))+12))
	ak = Fn38036(m, aj, l4)
	a = m.M
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(l4))+12))
	am = Fn38037(m, al, l4)
	a = m.M
	if am != 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(l4))+12))
	ao = Fn38029(m, an, l4)
	a = m.M
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(l4))+12))
	aq = Fn38038(m, ap, l4)
	a = m.M
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, v(u(l4))+12))
	as = Fn38039(m, ar, l4)
	a = m.M
	if as != 0 {
		goto c
	}
	at = *I(p.Add(a, v(u(l4))+12))
	au = Fn38030(m, at, l4)
	a = m.M
	if au == 0 {
		goto l
	}
c:
	av = *I(p.Add(a, v(u(c))+68))
	aw = *I(p.Add(a, v(u(c))+72))
	ax = m.G0
	s = 16
	o = ax - s
	m.G0 = o
	Fn29446(m, av, aw, o+15)
	a = m.M
	m.G0 = o + s
	base.MemoryFill(m, c, i(0), i(37))
	ay = *I(p.Add(a, v(u(c))+68))
	az = *I(p.Add(a, v(u(c))+72))
	Fn38007(m, l4, c, ay, az, l0, l1, l2, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto m
	}
	aD = m.G0
	w = 16
	g = aD - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 8
	Fn29697(m, g+12)
	a = m.M
	m.G0 = g + w
l:
	aE = i(*B(p.Add(a, v(u(l4))+9)))
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l4))+12))
	aG = Fn38036(m, aF, l4)
	a = m.M
	if aG != 0 {
		goto d
	}
	aH = *I(p.Add(a, v(u(l4))+12))
	aI = Fn38038(m, aH, l4)
	a = m.M
	if aI != 0 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(l4))+12))
	aK = Fn37986(m, aJ, l4)
	a = m.M
	if aK != 0 {
		goto d
	}
	aL = *I(p.Add(a, v(u(l4))+12))
	aM = Fn38037(m, aL, l4)
	a = m.M
	if aM != 0 {
		goto d
	}
	aN = *I(p.Add(a, v(u(l4))+12))
	aO = Fn38039(m, aN, l4)
	a = m.M
	if aO != 0 {
		goto d
	}
	aP = *I(p.Add(a, v(u(l4))+12))
	aQ = Fn37987(m, aP, l4)
	a = m.M
	if aQ == 0 {
		goto a
	}
d:
	aR = *I(p.Add(a, v(u(c))+68))
	aS = *I(p.Add(a, v(u(c))+72))
	aT = m.G0
	x = 16
	q = aT - x
	m.G0 = q
	Fn29447(m, aR, aS, q+15)
	a = m.M
	m.G0 = q + x
	base.MemoryFill(m, c, i(0), i(37))
	aU = *I(p.Add(a, v(u(c))+68))
	aV = *I(p.Add(a, v(u(c))+72))
	Fn38008(m, l4, c, aU, aV, l1, l0, l3, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto n
	}
	a1 = m.G0
	A = 16
	l = a1 - A
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 8
	Fn29697(m, l+12)
	a = m.M
	m.G0 = l + A
a:
	a2 = m.G0
	C = 16
	n = a2 - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 68
	Fn29448(m, n+12)
	a = m.M
	m.G0 = n + C
g:
	m.G0 = c + 80
	return
e:
	H = i(*B(p.Add(a, v(u(l4))+8)))
	if 247 < u((H+-58)&255) {
		goto o
	}
	K = 50
	*B(p.Add(a, v(u(l4))+8)) = b(K)
o:
	goto f
b:
	aZ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = m.G0
	z = 16
	k = a0 - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 68
	Fn29448(m, k+12)
	a = m.M
	m.G0 = k + z
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	return
m:
	aB = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = m.G0
	t = 16
	f = aC - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 8
	Fn29697(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
n:
	aX = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = m.G0
	y = 16
	h = aY - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 8
	Fn29697(m, h+12)
	a = m.M
	m.G0 = h + y
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
}
func Fn38322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, c, E, F, r, G, H, K, L, N, O, d, P, Q, R, S i
	var T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var s, o, ay, az, aA, aB, aC, t, f, aD, w, g, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, x, q, aU, aV i
	var aW, aX, aY, y, h, aZ, a0, z, k, a1, A, l, a2, C, n i
	var a3, a4, a5 j
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	r = F + -48
	if 22 < u(r) {
		goto e
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(l4))+9)) = b(G)
f:
	L = i(*B(p.Add(a, v(u(l4))+9)))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, v(u(c))+64)) = l4
	Fn38323(m, c+68, l0, l1, c+64, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l4))+9)))
	if O != 0 {
		goto a
	}
	d = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = l2
	*I(p.Add(a, u(d))) = l4
	P = Fn38003(m, l4)
	a = m.M
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = Q | 1
h:
	R = *I(p.Add(a, u(d)))
	S = Fn38006(m, R)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = T | 2
i:
	U = *I(p.Add(a, v(u(c))+68))
	V = *I(p.Add(a, v(u(c))+72))
	Fn38325(m, U, V, l0, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l4))+9)))
	if X != 0 {
		goto a
	}
	e = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = l3
	*I(p.Add(a, u(e))) = l4
	Y = Fn37891(m, l4)
	a = m.M
	if Y != 0 {
		goto j
	}
	Z = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = Z | 1
j:
	aa = *I(p.Add(a, u(e)))
	ab = Fn37893(m, aa)
	a = m.M
	if ab != 0 {
		goto k
	}
	ac = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = ac | 2
k:
	ad = *I(p.Add(a, v(u(c))+68))
	ae = *I(p.Add(a, v(u(c))+72))
	Fn38327(m, ad, ae, l1, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, v(u(l4))+9)))
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+68))
	ai = *I(p.Add(a, v(u(c))+72))
	if ah == ai {
		goto a
	}
	aj = *I(p.Add(a, v(u(l4))+12))
	ak = Fn38036(m, aj, l4)
	a = m.M
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(l4))+12))
	am = Fn38037(m, al, l4)
	a = m.M
	if am != 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(l4))+12))
	ao = Fn38029(m, an, l4)
	a = m.M
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(l4))+12))
	aq = Fn38038(m, ap, l4)
	a = m.M
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, v(u(l4))+12))
	as = Fn38039(m, ar, l4)
	a = m.M
	if as != 0 {
		goto c
	}
	at = *I(p.Add(a, v(u(l4))+12))
	au = Fn38030(m, at, l4)
	a = m.M
	if au == 0 {
		goto l
	}
c:
	av = *I(p.Add(a, v(u(c))+68))
	aw = *I(p.Add(a, v(u(c))+72))
	ax = m.G0
	s = 16
	o = ax - s
	m.G0 = o
	Fn29846(m, av, aw, o+15)
	a = m.M
	m.G0 = o + s
	base.MemoryFill(m, c, i(0), i(37))
	ay = *I(p.Add(a, v(u(c))+68))
	az = *I(p.Add(a, v(u(c))+72))
	Fn38328(m, l4, c, ay, az, l0, l1, l2, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto m
	}
	aD = m.G0
	w = 16
	g = aD - w
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 8
	Fn30136(m, g+12)
	a = m.M
	m.G0 = g + w
l:
	aE = i(*B(p.Add(a, v(u(l4))+9)))
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l4))+12))
	aG = Fn38036(m, aF, l4)
	a = m.M
	if aG != 0 {
		goto d
	}
	aH = *I(p.Add(a, v(u(l4))+12))
	aI = Fn38038(m, aH, l4)
	a = m.M
	if aI != 0 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(l4))+12))
	aK = Fn37986(m, aJ, l4)
	a = m.M
	if aK != 0 {
		goto d
	}
	aL = *I(p.Add(a, v(u(l4))+12))
	aM = Fn38037(m, aL, l4)
	a = m.M
	if aM != 0 {
		goto d
	}
	aN = *I(p.Add(a, v(u(l4))+12))
	aO = Fn38039(m, aN, l4)
	a = m.M
	if aO != 0 {
		goto d
	}
	aP = *I(p.Add(a, v(u(l4))+12))
	aQ = Fn37987(m, aP, l4)
	a = m.M
	if aQ == 0 {
		goto a
	}
d:
	aR = *I(p.Add(a, v(u(c))+68))
	aS = *I(p.Add(a, v(u(c))+72))
	aT = m.G0
	x = 16
	q = aT - x
	m.G0 = q
	Fn29847(m, aR, aS, q+15)
	a = m.M
	m.G0 = q + x
	base.MemoryFill(m, c, i(0), i(37))
	aU = *I(p.Add(a, v(u(c))+68))
	aV = *I(p.Add(a, v(u(c))+72))
	Fn38329(m, l4, c, aU, aV, l1, l0, l3, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto n
	}
	a1 = m.G0
	A = 16
	l = a1 - A
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 8
	Fn30136(m, l+12)
	a = m.M
	m.G0 = l + A
a:
	a2 = m.G0
	C = 16
	n = a2 - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 68
	Fn29848(m, n+12)
	a = m.M
	m.G0 = n + C
g:
	m.G0 = c + 80
	return
e:
	H = i(*B(p.Add(a, v(u(l4))+8)))
	if 247 < u((H+-58)&255) {
		goto o
	}
	K = 50
	*B(p.Add(a, v(u(l4))+8)) = b(K)
o:
	goto f
b:
	aZ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = m.G0
	z = 16
	k = a0 - z
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 68
	Fn29848(m, k+12)
	a = m.M
	m.G0 = k + z
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	return
m:
	aB = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = m.G0
	t = 16
	f = aC - t
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 8
	Fn30136(m, f+12)
	a = m.M
	m.G0 = f + t
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
n:
	aX = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = m.G0
	y = 16
	h = aY - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 8
	Fn30136(m, h+12)
	a = m.M
	m.G0 = h + y
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
}
func Fn39779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, E, F, G, H, J, K, L, N, O, P, e, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, f i
	var ah, ai, aj, ak, al, am i
	var an d
	var ao j
	g = m.G0
	b = Fn30655(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	switch l {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
	f = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
a:
	aj = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	if b == 0 {
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	m.T0[al].(func(*base.Module, i))(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
o:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto p
	}
	C = *I(p.Add(a, v(u(l0))+8))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if base.F64_lt(an, d(0)) == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 3 {
		goto q
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 6 {
		goto d
	}
q:
	O = Fn30678(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
e:
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	m.T0[af].(func(*base.Module, i))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	return c
f:
	Fn39787(m, l1, b, l0+16, l0+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	Fn39786(m, l1, b, l0+16, l0+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
l:
	Fn39785(m, l1, b, l0+16, l0+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
k:
	Fn39784(m, l1, b, l0+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	Fn39783(m, l1, b, l0+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	Fn39782(m, l1, b, l0+16, l0+32, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	Fn39781(m, l1, b, l0+16, l0+32, l0+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn39780(m, l1, b, l0+16, l0+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
p:
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 1 {
		goto r
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 64, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn39777(m, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto e
d:
	e = Fn9036(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10889880
	Fn9040(m, e, 10755256, 3542)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
r:
	ac = Fn39778(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto e
	goto c
}
func Fn40282(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, G, H, K, o, L i
	var q, c, N, k, O, P, Q, R, S, T, U, V, W, X, r, f i
	var Y, Z, aa, ab, ac, s, g, ad, ae, l, af, ag, ah, ai, n, aj i
	var ak, al, am, an, t, e, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, h d
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT j
	_, _, _, _, _, _, _, _, _, _ = ar, as, at, au, aw, ax, az, aA, aB, aD
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch z {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	n = Fn9036(m, 20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn30681(m, n, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	Fn9040(m, n, 10755152, 16196)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9040(m, k, 10755152, 16196)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9040(m, l, 10755152, 16196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return h
h:
	an = m.G0
	t = 32
	e = an - t
	m.G0 = e
	Fn40289(m, e, l1, e+31)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aR
	*J(p.Add(a, u(b))) = aQ
	m.G0 = e + t
	aS = *J(p.Add(a, u(b)))
	aT = *J(p.Add(a, v(u(b))+8))
	aE = Fn9604(m, aS, aT)
	a = m.M
	h = aE
	goto b
d:
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	switch U + -1 {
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
	case 6:
		goto o
	default:
	}
	l = Fn9036(m, 20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn30681(m, l, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto p
	}
	goto g
c:
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch D + -1 {
	case 0:
		goto q
	case 1:
		goto h
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	default:
	}
	k = Fn9036(m, 20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn30681(m, k, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto w
	}
	goto f
a:
	return d(0)
u:
	aw = Fn40283(m, l1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = b + 16
	L = m.G0
	q = 32
	c = L - q
	m.G0 = c
	Fn40291(m, c, l1, c+31)
	a = m.M
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = aG
	*J(p.Add(a, u(o))) = aF
	m.G0 = c + q
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	av = Fn9604(m, aH, aI)
	a = m.M
	h = av
	goto b
s:
	au = Fn40283(m, l1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = Fn40283(m, l1, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	as = Fn40283(m, l1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ar = Fn40283(m, l1, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Q = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
n:
	aD = Fn40283(m, l1, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ac = m.G0
	s = 16
	g = ac - s
	m.G0 = g
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn40290(m, g, l1, ad)
	a = m.M
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	aC = Fn9604(m, aM, aN)
	a = m.M
	m.G0 = g + s
	h = aC
	goto b
l:
	aB = Fn40283(m, l1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aA = Fn40283(m, l1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	az = Fn40283(m, l1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = m.G0
	r = 16
	f = X - r
	m.G0 = f
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn40288(m, f, l1, Y)
	a = m.M
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	ay = Fn9604(m, aK, aL)
	a = m.M
	m.G0 = f + r
	h = ay
	goto b
i:
	ax = Fn40283(m, l1, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
e:
	al = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn42374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bQ, y, ap, bR, aM, ba, bb, aq, X, ar, bS, Y, aN, bT, G, Z i
	var bc, bU, aa, aO, bV, bW, ab, aP, bX, bY, ac, aQ, bZ, b0, ad, aR i
	var b1, b2, ae, aS, b3, b4, af, aT, b5, ag, b6, ah, aU, b7, ai, b8 i
	var aj, aV, b9, bd, be, ca, ak, aW, cb, H, al, bf, as, cc, cd, ce i
	var cf, cg i
	var bg, bh, bi, bj, e, bk, K, ch, ci, cj, am, ck, aX, f, cl, cm d
	var cn, T, co, cp, cq, cr, at, z, A, l, aY, n, bl, bm, cs, ct d
	var bn, bo, aZ, a0, bp, g, cu, au, av, cv, cw, cx, cy, B, h, cz d
	var aw, ax, cA, cB, cC, cD, L, k, cE, ay, az, cF, cG, cH, cI, N d
	var cJ, aA, aB, cK, cL, cM, cN, O, cO, aC, aD, cP, cQ, cR, cS, P d
	var cT, aE, aF, cU, cV, cW, cX, Q, o, q, bq, b, br, U, bs, bt d
	var an, bu, a1, bv, bw, r, cY, aG, aH, cZ, c0, c1, c2, R, c3, s d
	var t, bx, c, by, V, bz, bA, ao, bB, a2, bC, bD, aI, c4, W, c5 d
	var c6, c7, c8, aJ, C, c9, bE, da, db, bF, dc, aK, aL, dd, de, df d
	var dg, S, bG, bH, dh, E, F, w, a3, x, bI, bJ, di, dj, bK, bL d
	var a4, a5, bM, a6, dk, dl d
	var bN, a7, bO, a8, a9, bP, dm j
	_, _, _ = bR, cf, cg
	bQ = m.G0
	y = bQ - 32
	m.G0 = y
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	bR = base.B2i32(ap == -1)
	if ap == -1 {
		goto x
	}
	bi = bh
y:
	bj = base.F64_convert_i32_s(ap)
	e = base.F64_mul(bi, bj)
	if ap == -1 {
		goto z
	}
	bk = bg
A:
	K = base.F64_mul(bk, bj)
	if base.F64_eq(K, K)&base.F64_eq(e, e) != 0 {
		goto B
	}
	f = base.F64_add(e, K)
a:
	cl = *D(p.Add(a, v(u(l0))+320))
	cm = *D(p.Add(a, v(u(l0))+312))
	cn = Fn9793(m, base.F64_div(cl, base.F64_sqrt(base.F64_add(base.F64_mul(K, K), base.F64_mul(e, e)))), base.F64_div(d(1), cm))
	a = m.M
	T = d(1.470439894805223)
	bS = m.G0
	Y = bS - 16
	m.G0 = Y
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(T))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto C
	}
	if u(aN) < 1044381696 {
		at = T
		goto l
	}
	co = Fn11988(m, T, d(0), 0)
	a = m.M
	at = co
l:
	m.G0 = Y + 16
	z = base.F64_mul(cn, at)
	bO = base.I64_reinterpret_f64(z)
	G = base.I32_wrap_i64(j(v(bO)>>32)) & 2147483647
	if u(G) < 1141899264 {
		goto D
	}
	if base.F64_ne(z, z) != 0 {
		aZ = z
		goto m
	}
	a0 = base.F64_copysign(d(1.5707963267948966), z)
r:
	bp = base.F64_add(a0, d(-0.785398163397448))
	g = base.F64_add(bp, bp)
	bU = m.G0
	aa = bU - 16
	m.G0 = aa
	aO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aO) {
		goto E
	}
	if u(aO) < 1044816030 {
		B = d(1)
		goto b
	}
	cu = Fn11982(m, g, d(0))
	a = m.M
	B = cu
b:
	m.G0 = aa + 16
	h = base.F64_div(f, d(0.9799247046208299))
	bW = m.G0
	ab = bW - 16
	m.G0 = ab
	aP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aP) {
		goto F
	}
	if u(aP) < 1045430272 {
		L = h
		goto c
	}
	cz = Fn11985(m, h, d(0), 0)
	a = m.M
	L = cz
c:
	m.G0 = ab + 16
	k = *D(p.Add(a, v(u(l0))+328))
	bY = m.G0
	ac = bY - 16
	m.G0 = ac
	aQ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aQ) {
		goto G
	}
	if u(aQ) < 1045430272 {
		N = k
		goto d
	}
	cE = Fn11985(m, k, d(0), 0)
	a = m.M
	N = cE
d:
	m.G0 = ac + 16
	b0 = m.G0
	ad = b0 - 16
	m.G0 = ad
	aR = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aR) {
		goto H
	}
	if u(aR) < 1044816030 {
		O = d(1)
		goto e
	}
	cJ = Fn11982(m, h, d(0))
	a = m.M
	O = cJ
e:
	m.G0 = ad + 16
	b2 = m.G0
	ae = b2 - 16
	m.G0 = ae
	aS = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aS) {
		goto I
	}
	if u(aS) < 1045430272 {
		P = g
		goto f
	}
	cO = Fn11985(m, g, d(0), 0)
	a = m.M
	P = cO
f:
	m.G0 = ae + 16
	b4 = m.G0
	af = b4 - 16
	m.G0 = af
	aT = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aT) {
		goto J
	}
	if u(aT) < 1044816030 {
		Q = d(1)
		goto g
	}
	cT = Fn11982(m, k, d(0))
	a = m.M
	Q = cT
g:
	m.G0 = af + 16
	o = base.F64_sub(base.F64_mul(P, Q), base.F64_mul(O, base.F64_mul(N, B)))
	a8 = base.I64_reinterpret_f64(o)
	ag = base.I32_wrap_i64(j(v(a8)>>32)) & 2147483647
	if u(ag) < 1072693248 {
		goto K
	}
	if ag+-1072693248|base.I32_wrap_i64(a8) != 0 {
		goto L
	}
	r = base.F64_add(base.F64_mul(o, d(1.5707963267948966)), d(7.52316384526264e-37))
n:
	b6 = m.G0
	ah = b6 - 16
	m.G0 = ah
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto M
	}
	if u(aU) < 1044816030 {
		R = d(1)
		goto h
	}
	cY = Fn11982(m, r, d(0))
	a = m.M
	R = cY
h:
	m.G0 = ah + 16
	c3 = *D(p.Add(a, v(u(l0))+296))
	s = base.F64_div(base.F64_mul(L, B), R)
	a9 = base.I64_reinterpret_f64(s)
	ai = base.I32_wrap_i64(j(v(a9)>>32)) & 2147483647
	if u(ai) < 1072693248 {
		goto N
	}
	if ai+-1072693248|base.I32_wrap_i64(a9) != 0 {
		goto O
	}
	aI = base.F64_add(base.F64_mul(s, d(1.5707963267948966)), d(7.52316384526264e-37))
o:
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(c4, base.F64_div(aI, c3))
	W = base.F64_add(base.F64_mul(r, d(0.5)), d(0.785398163397448))
	b8 = m.G0
	aj = b8 - 16
	m.G0 = aj
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(W))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto P
	}
	if u(aV) < 1044381696 {
		aJ = W
		goto p
	}
	c5 = Fn11988(m, W, d(0), 0)
	a = m.M
	aJ = c5
p:
	m.G0 = aj + 16
	bd = -101
	C = r
Q:
	be = bd + 1
	if be == 0 {
		goto R
	}
	c9 = *D(p.Add(a, v(u(l0))+304))
	bE = *D(p.Add(a, v(u(l0))+296))
	da = Fn9793(m, c9, base.F64_div(d(-1), bE))
	a = m.M
	db = Fn9793(m, aJ, base.F64_div(d(1), bE))
	a = m.M
	bF = *D(p.Add(a, v(u(l1))+16))
	ca = m.G0
	ak = ca - 16
	m.G0 = ak
	aW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aW) {
		goto S
	}
	if u(aW) < 1045430272 {
		S = C
		goto i
	}
	dc = Fn11985(m, C, d(0), 0)
	a = m.M
	S = dc
i:
	m.G0 = ak + 16
	bG = base.F64_mul(bF, S)
	bH = d(1)
	dh = Fn9793(m, base.F64_div(base.F64_add(bG, bH), base.F64_sub(bH, bG)), base.F64_mul(bF, d(0.5)))
	a = m.M
	E = base.F64_mul(base.F64_mul(da, db), dh)
	bP = base.I64_reinterpret_f64(E)
	H = base.I32_wrap_i64(j(v(bP)>>32)) & 2147483647
	if u(H) < 1141899264 {
		goto T
	}
	if base.F64_ne(E, E) != 0 {
		a4 = E
		goto q
	}
	a5 = base.F64_copysign(d(1.5707963267948966), E)
s:
	bM = base.F64_add(a5, d(-0.785398163397448))
	a6 = base.F64_add(bM, bM)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = a6
	if base.F64_lt(base.F64_abs(base.F64_sub(C, a6)), d(1e-15)) == 0 {
		bd = be
		C = a6
		goto Q
	}
	dk = *D(p.Add(a, u(l4)))
	dl = *D(p.Add(a, v(u(l1))+64))
	*D(p.Add(a, u(l4))) = base.F64_sub(dk, dl)
	m.G0 = y + 32
	return
x:
	bi = bg
	goto y
z:
	bk = bh
	goto A
B:
	bN = base.I64_reinterpret_f64(K)
	aM = base.I32_wrap_i64(j(v(bN) >> 32))
	ba = base.I32_wrap_i64(bN)
	if aM+-1072693248|ba == 0 {
		ch = Fn11980(m, e)
		a = m.M
		f = ch
		goto a
	}
	bb = i(u(aM)>>30) & 2
	a7 = base.I64_reinterpret_f64(e)
	aq = bb | base.I32_wrap_i64(j(v(a7)>>63))
	X = base.I32_wrap_i64(j(v(a7)>>32)) & 2147483647
	if X|base.I32_wrap_i64(a7) != 0 {
		goto U
	}
	switch aq {
	default:
		aX = e
	case 2:
		goto V
	case 3:
		goto W
	}
t:
	f = aX
	goto a
U:
	ar = aM & 2147483647
	if ar|ba != 0 {
		goto X
	}
	f = base.F64_copysign(d(1.5707963267948966), e)
	goto a
W:
	f = d(-3.141592653589793)
	goto a
V:
	f = d(3.141592653589793)
	goto a
X:
	if ar != 2146435072 {
		goto Y
	}
	if X == 2146435072 {
		ci = *D(p.Add(a, base.MemoryEA(m, v(u(aq<<3)), 9826144, 8)))
		f = ci
		goto a
	}
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(aq<<3)), 9826176, 8)))
	aX = ck
	goto t
Y:
	if X == 2146435072 {
		goto Z
	}
	if u(X) <= u(ar+67108864) {
		goto aa
	}
Z:
	f = base.F64_copysign(d(1.5707963267948966), e)
	goto a
aa:
	if bb == 0 {
		goto ab
	}
	if u(X+67108864) < u(ar) {
		am = d(0)
		goto ac
	}
ab:
	cj = Fn11980(m, base.F64_abs(base.F64_div(e, K)))
	a = m.M
	am = cj
ac:
	switch aq {
	default:
		aX = am
		goto t
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
	}
	f = base.F64_add(base.F64_add(am, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ae:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(am, d(-1.2246467991473532e-16)))
	goto a
ad:
	f = base.F64_neg(am)
	goto a
C:
	if !(u(aN) < 2146435072) {
		at = base.F64_sub(T, T)
		goto l
	}
	bT = Fn11984(m, T, Y)
	a = m.M
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	cr = Fn11988(m, cp, cq, bT&1)
	a = m.M
	at = cr
	goto l
m:
	a0 = aZ
	goto r
D:
	if 1071382527 < u(G) {
		goto af
	}
	if 1044381696 <= u(G) {
		l = z
		Z = -1
		goto j
	}
	aZ = z
	goto m
j:
	aY = base.F64_mul(l, l)
	n = base.F64_mul(aY, aY)
	bl = base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bm = base.F64_mul(aY, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(G) {
		goto ag
	}
	a0 = base.F64_sub(l, base.F64_mul(l, base.F64_add(bl, bm)))
	goto r
af:
	A = base.F64_abs(z)
	if 1072889855 < u(G) {
		goto ah
	}
	if 1072037887 < u(G) {
		goto ai
	}
	l = base.F64_div(base.F64_add(base.F64_add(A, A), d(-1)), base.F64_add(A, d(2)))
	Z = 0
	goto j
ah:
	if 1073971199 < u(G) {
		goto aj
	}
	l = base.F64_div(base.F64_add(A, d(-1.5)), base.F64_add(base.F64_mul(A, d(1.5)), d(1)))
	Z = 2
	goto j
ai:
	l = base.F64_div(base.F64_add(A, d(-1)), base.F64_add(A, d(1)))
	Z = 1
	goto j
aj:
	l = base.F64_div(d(-1), A)
	Z = 3
	goto j
ag:
	bc = Z << 3
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(bc)), 9826080, 8)))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(bc)), 9826112, 8)))
	bn = base.F64_sub(cs, base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_add(bl, bm)), ct), l))
	if bO < 0 {
		goto ak
	}
	bo = bn
al:
	aZ = bo
	goto m
ak:
	bo = base.F64_neg(bn)
	goto al
E:
	if !(u(aO) < 2146435072) {
		B = base.F64_sub(g, g)
		goto b
	}
	bV = Fn11984(m, g, aa)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	av = *D(p.Add(a, u(aa)))
	switch bV & 3 {
	default:
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	}
	cv = Fn11982(m, av, au)
	a = m.M
	B = cv
	goto b
ao:
	cy = Fn11985(m, av, au, 1)
	a = m.M
	B = cy
	goto b
an:
	cx = Fn11982(m, av, au)
	a = m.M
	B = base.F64_neg(cx)
	goto b
am:
	cw = Fn11985(m, av, au, 1)
	a = m.M
	B = base.F64_neg(cw)
	goto b
F:
	if !(u(aP) < 2146435072) {
		L = base.F64_sub(h, h)
		goto c
	}
	bX = Fn11984(m, h, ab)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	ax = *D(p.Add(a, u(ab)))
	switch bX & 3 {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	}
	cA = Fn11985(m, ax, aw, 1)
	a = m.M
	L = cA
	goto c
ar:
	cD = Fn11982(m, ax, aw)
	a = m.M
	L = base.F64_neg(cD)
	goto c
aq:
	cC = Fn11985(m, ax, aw, 1)
	a = m.M
	L = base.F64_neg(cC)
	goto c
ap:
	cB = Fn11982(m, ax, aw)
	a = m.M
	L = cB
	goto c
G:
	if !(u(aQ) < 2146435072) {
		N = base.F64_sub(k, k)
		goto d
	}
	bZ = Fn11984(m, k, ac)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	az = *D(p.Add(a, u(ac)))
	switch bZ & 3 {
	default:
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	}
	cF = Fn11985(m, az, ay, 1)
	a = m.M
	N = cF
	goto d
au:
	cI = Fn11982(m, az, ay)
	a = m.M
	N = base.F64_neg(cI)
	goto d
at:
	cH = Fn11985(m, az, ay, 1)
	a = m.M
	N = base.F64_neg(cH)
	goto d
as:
	cG = Fn11982(m, az, ay)
	a = m.M
	N = cG
	goto d
H:
	if !(u(aR) < 2146435072) {
		O = base.F64_sub(h, h)
		goto e
	}
	b1 = Fn11984(m, h, ad)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	aB = *D(p.Add(a, u(ad)))
	switch b1 & 3 {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	}
	cK = Fn11982(m, aB, aA)
	a = m.M
	O = cK
	goto e
ax:
	cN = Fn11985(m, aB, aA, 1)
	a = m.M
	O = cN
	goto e
aw:
	cM = Fn11982(m, aB, aA)
	a = m.M
	O = base.F64_neg(cM)
	goto e
av:
	cL = Fn11985(m, aB, aA, 1)
	a = m.M
	O = base.F64_neg(cL)
	goto e
I:
	if !(u(aS) < 2146435072) {
		P = base.F64_sub(g, g)
		goto f
	}
	b3 = Fn11984(m, g, ae)
	a = m.M
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	aD = *D(p.Add(a, u(ae)))
	switch b3 & 3 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	cP = Fn11985(m, aD, aC, 1)
	a = m.M
	P = cP
	goto f
aA:
	cS = Fn11982(m, aD, aC)
	a = m.M
	P = base.F64_neg(cS)
	goto f
az:
	cR = Fn11985(m, aD, aC, 1)
	a = m.M
	P = base.F64_neg(cR)
	goto f
ay:
	cQ = Fn11982(m, aD, aC)
	a = m.M
	P = cQ
	goto f
J:
	if !(u(aT) < 2146435072) {
		Q = base.F64_sub(k, k)
		goto g
	}
	b5 = Fn11984(m, k, af)
	a = m.M
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	aF = *D(p.Add(a, u(af)))
	switch b5 & 3 {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	}
	cU = Fn11982(m, aF, aE)
	a = m.M
	Q = cU
	goto g
aD:
	cX = Fn11985(m, aF, aE, 1)
	a = m.M
	Q = cX
	goto g
aC:
	cW = Fn11982(m, aF, aE)
	a = m.M
	Q = base.F64_neg(cW)
	goto g
aB:
	cV = Fn11985(m, aF, aE, 1)
	a = m.M
	Q = base.F64_neg(cV)
	goto g
K:
	if 1071644671 < u(ag) {
		goto aE
	}
	if u(ag+-1048576) < 1044381696 {
		bw = o
		goto u
	}
	q = base.F64_mul(o, o)
	r = base.F64_add(base.F64_mul(o, base.F64_div(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), o)
	goto n
L:
	r = base.F64_div(d(0), base.F64_sub(o, o))
	goto n
u:
	r = bw
	goto n
aE:
	bq = d(1)
	b = base.F64_mul(base.F64_sub(bq, base.F64_abs(o)), d(0.5))
	br = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bq))
	U = base.F64_sqrt(b)
	if u(ag) < 1072640819 {
		goto aF
	}
	bs = base.F64_add(base.F64_mul(U, br), U)
	a1 = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bs, bs), d(-6.123233995736766e-17)))
aG:
	if a8 < 0 {
		goto aH
	}
	bv = a1
aI:
	bw = bv
	goto u
aF:
	bt = d(0.7853981633974483)
	an = base.F64_reinterpret_i64(base.I64_reinterpret_f64(U) & -4294967296)
	bu = base.F64_div(base.F64_sub(b, base.F64_mul(an, an)), base.F64_add(U, an))
	a1 = base.F64_add(base.F64_sub(base.F64_sub(bt, base.F64_add(an, an)), base.F64_sub(base.F64_mul(base.F64_add(U, U), br), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bu, bu)))), bt)
	goto aG
aH:
	bv = base.F64_neg(a1)
	goto aI
M:
	if !(u(aU) < 2146435072) {
		R = base.F64_sub(r, r)
		goto h
	}
	b7 = Fn11984(m, r, ah)
	a = m.M
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	aH = *D(p.Add(a, u(ah)))
	switch b7 & 3 {
	default:
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	}
	cZ = Fn11982(m, aH, aG)
	a = m.M
	R = cZ
	goto h
aL:
	c2 = Fn11985(m, aH, aG, 1)
	a = m.M
	R = c2
	goto h
aK:
	c1 = Fn11982(m, aH, aG)
	a = m.M
	R = base.F64_neg(c1)
	goto h
aJ:
	c0 = Fn11985(m, aH, aG, 1)
	a = m.M
	R = base.F64_neg(c0)
	goto h
N:
	if 1071644671 < u(ai) {
		goto aM
	}
	if u(ai+-1048576) < 1044381696 {
		bD = s
		goto v
	}
	t = base.F64_mul(s, s)
	aI = base.F64_add(base.F64_mul(s, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), s)
	goto o
O:
	aI = base.F64_div(d(0), base.F64_sub(s, s))
	goto o
v:
	aI = bD
	goto o
aM:
	bx = d(1)
	c = base.F64_mul(base.F64_sub(bx, base.F64_abs(s)), d(0.5))
	by = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bx))
	V = base.F64_sqrt(c)
	if u(ai) < 1072640819 {
		goto aN
	}
	bz = base.F64_add(base.F64_mul(V, by), V)
	a2 = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bz, bz), d(-6.123233995736766e-17)))
aO:
	if a9 < 0 {
		goto aP
	}
	bC = a2
aQ:
	bD = bC
	goto v
aN:
	bA = d(0.7853981633974483)
	ao = base.F64_reinterpret_i64(base.I64_reinterpret_f64(V) & -4294967296)
	bB = base.F64_div(base.F64_sub(c, base.F64_mul(ao, ao)), base.F64_add(V, ao))
	a2 = base.F64_add(base.F64_sub(base.F64_sub(bA, base.F64_add(ao, ao)), base.F64_sub(base.F64_mul(base.F64_add(V, V), by), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bB, bB)))), bA)
	goto aO
aP:
	bC = base.F64_neg(a2)
	goto aQ
P:
	if !(u(aV) < 2146435072) {
		aJ = base.F64_sub(W, W)
		goto p
	}
	b9 = Fn11984(m, W, aj)
	a = m.M
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	c8 = Fn11988(m, c6, c7, b9&1)
	a = m.M
	aJ = c8
	goto p
R:
	as = Fn41819(m, y+16, -53)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = 390842024108
	*I(p.Add(a, v(u(y))+4)) = 569737
	*I(p.Add(a, u(y))) = 245171
	Fn41820(m, as, y)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if !(u(aW) < 2146435072) {
		S = base.F64_sub(C, C)
		goto i
	}
	cb = Fn11984(m, C, ak)
	a = m.M
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aL = *D(p.Add(a, u(ak)))
	switch cb & 3 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	dd = Fn11985(m, aL, aK, 1)
	a = m.M
	S = dd
	goto i
aU:
	dg = Fn11982(m, aL, aK)
	a = m.M
	S = base.F64_neg(dg)
	goto i
aT:
	df = Fn11985(m, aL, aK, 1)
	a = m.M
	S = base.F64_neg(df)
	goto i
aS:
	de = Fn11982(m, aL, aK)
	a = m.M
	S = de
	goto i
q:
	a5 = a4
	goto s
T:
	if 1071382527 < u(H) {
		goto aV
	}
	if 1044381696 <= u(H) {
		w = E
		al = -1
		goto k
	}
	a4 = E
	goto q
k:
	a3 = base.F64_mul(w, w)
	x = base.F64_mul(a3, a3)
	bI = base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bJ = base.F64_mul(a3, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(H) {
		goto aW
	}
	a5 = base.F64_sub(w, base.F64_mul(w, base.F64_add(bI, bJ)))
	goto s
aV:
	F = base.F64_abs(E)
	if 1072889855 < u(H) {
		goto aX
	}
	if 1072037887 < u(H) {
		goto aY
	}
	w = base.F64_div(base.F64_add(base.F64_add(F, F), d(-1)), base.F64_add(F, d(2)))
	al = 0
	goto k
aX:
	if 1073971199 < u(H) {
		goto aZ
	}
	w = base.F64_div(base.F64_add(F, d(-1.5)), base.F64_add(base.F64_mul(F, d(1.5)), d(1)))
	al = 2
	goto k
aY:
	w = base.F64_div(base.F64_add(F, d(-1)), base.F64_add(F, d(1)))
	al = 1
	goto k
aZ:
	w = base.F64_div(d(-1), F)
	al = 3
	goto k
aW:
	bf = al << 3
	di = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 9826080, 8)))
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 9826112, 8)))
	bK = base.F64_sub(di, base.F64_sub(base.F64_sub(base.F64_mul(w, base.F64_add(bI, bJ)), dj), w))
	if bP < 0 {
		goto a0
	}
	bL = bK
a1:
	a4 = bL
	goto q
a0:
	bL = base.F64_neg(bK)
	goto a1
w:
	return
aR:
	ce = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 10891920
	cf = Fn8971(m, as+8)
	a = m.M
	cg = Fn8959(m, as)
	a = m.M
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto w
}
func Fn43624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, k, F, G, H, l, n, J, K, L, d, N, O, P, Q i
	var g, R, o, q, T, U, V, W, X, Y, Z, aa, ab, ac, e, ad i
	var r, ae, s, h, t, c, af, ag, ah, ai, aj, w, ak, al, x, y i
	var am, an, ao, ap, aq, ar, as, at, au, z, av, aw, A, C, ax, ay i
	var az, aA, D, aB, aC, aD, aE, aF, aG, aH, aI, aJ, f i
	var aK, aL, aM j
	_, _, _, _, _, _, _, _ = R, Z, ad, aj, as, au, aG, aI
	E = m.G0
	b = E - 3600
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if F != 109 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 932, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	if H == 3 {
		f = 0
		goto c
	}
e:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 216, 1))))
	if J != 1 {
		f = l
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L == 3 {
		f = l
		goto c
	}
	d = Fn15420(m, b+3460)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn9639(m, d, 1535594, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l1))+1024))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = base.B2i32(g == 109)
	if g == 109 {
		goto f
	}
	o = 886421
g:
	if g == 109 {
		goto h
	}
	q = 8
i:
	T = Fn9639(m, O, o, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1555618, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn28425(m, V, n+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn8097(m, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15195(m, b+3448, d+4, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3448, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3459, 1))))
	ad = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	r = b + 3448
k:
	ae = *I(p.Add(a, v(u(b))+3452))
	if e < 0 {
		goto l
	}
	s = e
m:
	h = 0
	t = 1
	c = Fn44047(m, b, l1, r, s, h, t, t, h, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	ag = Fn43648(m, l0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto n
	}
	au = 11010312
	z = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = z
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 4))) = aw
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if A == 0 {
		goto o
	}
	Fn9058(m, A)
	a = m.M
o:
	*I(p.Add(a, u(c))) = 11011844
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto p
	}
	ax = i(*B(p.Add(a, v(u(c))+8)))
	if ax != 1 {
		goto q
	}
	Fn9058(m, C)
	a = m.M
q:
	*I(p.Add(a, v(u(c))+4)) = 0
p:
	ay = i(*S(p.Add(a, v(u(b))+3459)))
	if -1 < ay {
		goto r
	}
	az = *I(p.Add(a, v(u(b))+3448))
	aA = *I(p.Add(a, v(u(b))+3456))
	Fn9018(m, az, aA&2147483647)
	a = m.M
r:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aB)), 0, 4))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < aD {
		goto s
	}
	aE = *I(p.Add(a, v(u(d))+36))
	aF = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
s:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	aG = Fn8423(m, d+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = Fn8075(m, d+56)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	f = ag
c:
	m.G0 = b + 3600
	return f
a:
	ar = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn15421(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
b:
	return 0
f:
	o = 781868
	goto g
h:
	q = 6
	goto i
d:
	an = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3459, 1))))
	if -1 < ao {
		goto t
	}
	ap = *I(p.Add(a, v(u(b))+3448))
	aq = *I(p.Add(a, v(u(b))+3456))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
j:
	r = ac
	goto k
l:
	s = ae
	goto m
n:
	ai = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = 11010312
	w = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ak)), 0, 4))) = al
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if x == 0 {
		goto u
	}
	Fn9058(m, x)
	a = m.M
u:
	*I(p.Add(a, u(c))) = 11011844
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto v
	}
	am = i(*B(p.Add(a, v(u(c))+8)))
	if am != 1 {
		goto w
	}
	Fn9058(m, y)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+4)) = 0
v:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto d
}
func Fn43780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, c, aj, ak, w, al, am, g, an, x, ao, ap, y, aq, ar, z i
	var as, at, A, au, av, n, C, D, E, aw, F, ax, ay, az, G, K i
	var d, aA, aB, aC, aD, aE, L, aF, aG, N, O, aH, aI, aJ, P, aK i
	var r, aL, aM, aN, e, Q, R, aO, aP, aQ, aR, S, T, o, V, aS i
	var f, W, X, aT, aU, Y, aV, Z, aW, aa, aX, ab, aY, aZ, a0, a1 i
	var a2, ac, a3, ad, a4, ae, a5, a6, af, ag, a7, s, a8, ah, a9, q i
	var ba, bb, l, bc, t, bd j
	_, _, _, _ = aE, aQ, aS, a4
	ai = m.G0
	c = ai - 3472
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	ak = *I(p.Add(a, v(u(l1))+v(k[24])))
	if ak < 0 {
		goto e
	}
	w = l1 + 4604
f:
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w+am*36)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 540, 1))))
	if an != 1 {
		goto g
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3468, 1))) = b(x)
	*I(p.Add(a, v(u(c))+3464)) = x
	*I(p.Add(a, v(u(c))+3460)) = 15060140
	*J(p.Add(a, v(u(c))+3452)) = 0
	ao = Fn28764(m, c+3452, 1531645, 12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		s = 1
		goto h
	}
	y = *I(p.Add(a, v(u(l1))+1024))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 148, 4)))
	z = 0
	Fn26823(m, l1, c+3452, aq, ar, z, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if at != 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	if au != 3 {
		n = 0
		goto j
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 600, 4)))
	n = av
j:
	C = 0
	if n == 1317 {
		goto k
	}
	D = n
l:
	if n == 1053 {
		goto m
	}
	E = D
n:
	F = E
o:
	ax = Fn11009(m, c+3452)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+3456))
	G = 1
	K = 0
	d = Fn44047(m, c, l1, ax, az, G, K, G, F, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn43648(m, 18376512, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto p
	}
	a4 = 11010312
	ae = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ae
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-12)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+a5)), 0, 4))) = a6
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if af == 0 {
		goto q
	}
	Fn9058(m, af)
	a = m.M
q:
	*I(p.Add(a, u(d))) = 11011844
	ag = *I(p.Add(a, v(u(d))+4))
	if ag == 0 {
		goto r
	}
	a7 = i(*B(p.Add(a, v(u(d))+8)))
	if a7 != 1 {
		goto s
	}
	Fn9058(m, ag)
	a = m.M
s:
	*I(p.Add(a, v(u(d))+4)) = 0
r:
	s = aB
h:
	a8 = i(*B(p.Add(a, v(u(c))+3468)))
	if a8 != 1 {
		q = s
		goto b
	}
	ah = 0
	*I(p.Add(a, v(u(c))+3464)) = ah
	*B(p.Add(a, v(u(c))+3468)) = b(ah)
	a9 = *I(p.Add(a, v(u(c))+3452))
	Fn9058(m, a9)
	a = m.M
	q = s
b:
	m.G0 = c + 3472
	return q
g:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	r = *I(p.Add(a, v(u(g))+528))
	if r == 0 {
		goto t
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 4)))
	m.T0[aM].(func(*base.Module, i))(m, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
t:
	e = g + 280
	Q = 0
	*I(p.Add(a, v(u(g))+528)) = Q
	R = *I(p.Add(a, v(u(g))+324))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, j) i)(m, R, l)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8)))
	if v(bc) < v(l) {
		goto u
	}
	*J(p.Add(a, v(u(g))+544)) = -1
u:
	if l == 0 {
		goto v
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if S == 0 {
		goto c
	}
	T = g + 288
	o = S
	V = T
w:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aS = base.B2i32(v(t) < v(l))
	if v(t) < v(l) {
		goto x
	}
	f = o
y:
	if v(t) < v(l) {
		goto z
	}
	W = 0
A:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o+W)), 0, 4)))
	if X != 0 {
		o = X
		V = f
		goto w
	}
	if f == T {
		goto c
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(l) < v(bd) {
		goto c
	}
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 2))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 25, 1))))
	Y = aT&-33 | aU<<5&32
	*H(p.Add(a, v(u(e))+32)) = h(Y)
	aV = i(*B(p.Add(a, v(u(f))+24)))
	Z = Y&-17 | aV<<4&16
	*H(p.Add(a, v(u(e))+32)) = h(Z)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 26, 1))))
	aa = Z&-65 | aW<<6&64
	*H(p.Add(a, v(u(e))+32)) = h(aa)
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	ab = aa&-129 | aX<<7&128
	*H(p.Add(a, v(u(e))+32)) = h(ab)
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	aZ = ab&65279 | aY<<8
	*H(p.Add(a, v(u(e))+32)) = h(aZ)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	ac = a0
B:
	*I(p.Add(a, v(u(e))+16)) = ac
c:
	a3 = *I(p.Add(a, v(u(l1))+v(k[25])))
	if a3 == 0 {
		q = Q
		goto b
	}
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5188, 4))) = ad
	q = ad
	goto b
e:
	w = aj
	goto f
a:
	aI = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3468, 1))))
	if aJ != 1 {
		goto C
	}
	P = 0
	*I(p.Add(a, v(u(c))+3464)) = P
	*B(p.Add(a, v(u(c))+3468)) = b(P)
	aK = *I(p.Add(a, v(u(c))+3452))
	Fn9058(m, aK)
	a = m.M
C:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
d:
	return 0
i:
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	F = aw
	goto o
k:
	D = C
	goto l
m:
	E = C
	goto n
p:
	aD = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = 11010312
	L = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aF)), 0, 4))) = aG
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if N == 0 {
		goto D
	}
	Fn9058(m, N)
	a = m.M
D:
	*I(p.Add(a, u(d))) = 11011844
	O = *I(p.Add(a, v(u(d))+4))
	if O == 0 {
		goto E
	}
	aH = i(*B(p.Add(a, v(u(d))+8)))
	if aH != 1 {
		goto F
	}
	Fn9058(m, O)
	a = m.M
F:
	*I(p.Add(a, v(u(d))+4)) = 0
E:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
v:
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 2))))
	a2 = a1 & 65039
	*H(p.Add(a, v(u(e))+32)) = h(a2)
	ac = 0
	goto B
x:
	f = V
	goto y
z:
	W = 4
	goto A
}
func Fn44245(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, V, c, r, W, X, Y, Z, aa, ab, E, F, ac, ad, G, ae i
	var af, y, ag, z, ah, ai, d, aj, ak, al, s, am, an, ao, ap, K i
	var aq, L, ar, N, as, A, at, au, av, aw, e, ax, ay, o, az, aA i
	var aB, t, aC, aD, w, aE, f, aF, C, aG, aH, aI, x, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, q, O, P, Q, aR, R, n, S, aS, aT, aU i
	var aV, aW, T, aX i
	var g, aY, aZ, k, a0, a1, l, a2, a3, a4 j
	_, _, _, _, _ = ah, am, aC, aJ, aP
	D = 0
	V = m.G0
	c = V - 1120
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(D)
	*I(p.Add(a, v(u(c))+72)) = 1024
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*I(p.Add(a, v(u(c))+64)) = D
	*I(p.Add(a, v(u(c))+60)) = c + 77
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1372, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, c+32, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(r)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, c+12, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	E = *I(p.Add(a, v(u(c))+36))
	F = *I(p.Add(a, v(u(c))+40))
	ac = *I(p.Add(a, v(u(c))+20))
	if F == ac {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	N = ad
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(as+F<<2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 172, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, A)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 247 {
		goto e
	}
	e = c + 1104
	ax = Fn8999(m, A, 9774000, 9773672, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 160, 4)))
	k = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
	if 250 < v(k) {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
	t = 1
b:
	aC = Fn28764(m, c+60, e, e+t-(c+1104))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = 0
k:
	aE = *I(p.Add(a, u(o)))
	if u(aE) <= u(w) {
		goto e
	}
	f = c + 1104
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	C = w << 2
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(aF+C)), 0, 4))))
	if 250 < v(l) {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	x = 1
c:
	aJ = Fn28764(m, c+60, f, f+x-(c+1104))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(o))+8))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+C)), 0, 4)))
	aN = *I(p.Add(a, v(u(o))+12))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+C)), 0, 4)))
	aP = Fn28764(m, c+60, aM, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		w = w + 1
		goto k
	}
a:
	aV = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aW != 1 {
		goto m
	}
	T = 0
	*I(p.Add(a, v(u(c))+72)) = T
	*B(p.Add(a, v(u(c))+76)) = b(T)
	aX = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aX)
	a = m.M
m:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	return 0
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ae = *I(p.Add(a, v(u(c))+16))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if G != af {
		N = G
		goto i
	}
	y = *I(p.Add(a, v(u(c))+64))
	if y != 0 {
		goto n
	}
	K = 0
o:
	aq = i(*B(p.Add(a, v(u(c))+76)))
	if aq != 1 {
		goto p
	}
	L = 0
	*I(p.Add(a, v(u(c))+72)) = L
	*B(p.Add(a, v(u(c))+76)) = b(L)
	ar = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, ar)
	a = m.M
p:
	m.G0 = c + 1120
	return K
n:
	ag = *I(p.Add(a, v(u(c))+60))
	z = l0 + 328
	ah = Fn9813(m, z, 6)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = c + 32
	g = base.I64_extend_i32_u(y)
	if 250 < v(g) {
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	s = 1
d:
	am = Fn28764(m, z, d, d+s-(c+32))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn28764(m, z, ag, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = ao
	goto o
q:
	if !(65535 < v(g)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(g)
		aj = 252
		*B(p.Add(a, u(d))) = b(aj)
		s = 3
		goto d
	}
	if !(16777215 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(g)
		ak = 253
		*B(p.Add(a, u(d))) = b(ak)
		aY = j(v(g) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(aY)
		aZ = j(v(g) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aZ)
		s = 4
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = g
	al = 254
	*B(p.Add(a, u(d))) = b(al)
	s = 9
	goto d
e:
	q = c + 32
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if P == 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 364, 4)))
	if Q == R {
		goto f
	}
	n = Q + 1
r:
	*I(p.Add(a, v(u(q))+8)) = n
	if R == n {
		goto s
	}
	S = 1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>3)+aS)), 0, 1))))
	if i(u(aT)>>(uint(n&7)%32))&S != 0 {
		n = n + S
		goto r
	}
s:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	*I(p.Add(a, v(u(q))+12)) = aU + 1
f:
	goto g
j:
	if !(65535 < v(k)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(k)
		az = 252
		*B(p.Add(a, u(e))) = b(az)
		t = 3
		goto b
	}
	if !(16777215 < v(k)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(k)
		aA = 253
		*B(p.Add(a, u(e))) = b(aA)
		a0 = j(v(k) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(a0)
		a1 = j(v(k) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(a1)
		t = 4
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = k
	aB = 254
	*B(p.Add(a, u(e))) = b(aB)
	t = 9
	goto b
l:
	if !(65535 < v(l)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(l)
		aG = 252
		*B(p.Add(a, u(f))) = b(aG)
		x = 3
		goto c
	}
	if !(16777215 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(l)
		aH = 253
		*B(p.Add(a, u(f))) = b(aH)
		a2 = j(v(l) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(a2)
		a3 = j(v(l) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(a3)
		x = 4
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = l
	aI = 254
	*B(p.Add(a, u(f))) = b(aI)
	x = 9
	goto c
}
func Fn46029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, q, c, d, r, s, t, w, x, e, y, z, A, C, D, f i
	var E, F, G, H, K, L, N, k, O, P, Q, R, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al i
	var am, an, ao, h, ap, n, aq, ar, o, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO j
	_, _, _ = P, ap, aq
	g = 0
	q = m.G0
	c = q - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(g)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	d = Fn45321(m, c+60, 11)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		l = g
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = Fn9782(m, c+48, t, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	C = *I(p.Add(a, v(u(l1))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	f = Fn9782(m, c+36, A, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	Fn45346(m, c+20, d, e, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = G
	aK = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+112)) = aK
	H = i(*B(p.Add(a, v(u(c))+20)))
	if H != 1 {
		goto e
	}
	K = 1
	*B(p.Add(a, u(l5))) = b(K)
	L = *I(p.Add(a, v(u(c))+112))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if N < 0 {
		goto f
	}
	k = c + 112
g:
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(c))) = 484355
	Fn52178(m, 3200, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	ao = *I(p.Add(a, v(u(c))+112))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	ap = base.B2i32(h < 0)
	if h < 0 {
		goto i
	}
	n = c + 112
j:
	aq = Fn9465(m, l2, n)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+116))
	if h < 0 {
		goto k
	}
	o = h
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < as {
		goto m
	}
	at = *I(p.Add(a, u(f)))
	au = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
m:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < av {
		goto n
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < ay {
		goto o
	}
	az = *I(p.Add(a, v(u(d))+36))
	aA = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, az, aA&2147483647)
	a = m.M
o:
	aB = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < aB {
		goto p
	}
	aC = *I(p.Add(a, v(u(d))+20))
	aD = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
p:
	aE = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < aE {
		goto q
	}
	aF = *I(p.Add(a, v(u(d))+8))
	aG = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
q:
	aH = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < aH {
		goto r
	}
	aI = *I(p.Add(a, v(u(c))+112))
	aJ = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
r:
	m.G0 = c + 128
	return l2
b:
	al = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(l) {
		goto s
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	Fn9018(m, am, an&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	return 0
c:
	aa = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < ab {
		goto t
	}
	ac = *I(p.Add(a, v(u(d))+36))
	ad = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
t:
	ae = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < ae {
		goto u
	}
	af = *I(p.Add(a, v(u(d))+20))
	ag = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, af, ag&2147483647)
	a = m.M
u:
	ah = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < ah {
		goto v
	}
	ai = *I(p.Add(a, v(u(d))+8))
	aj = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
v:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	l = ak
	goto b
d:
	W = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto w
	}
	Y = *I(p.Add(a, u(e)))
	Z = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto c
a:
	R = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < T {
		goto x
	}
	U = *I(p.Add(a, u(f)))
	V = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto d
e:
	P = Fn7950(m, c+112, 1102370, 80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
f:
	k = L
	goto g
i:
	n = ao
	goto j
k:
	o = ar
	goto l
}
func Fn46273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, x, y, z, A, ah, ai, aj, ak, al, B, e, am, h, C i
	var D, E, F, an, ao, ap, aq, G, H, K, L, ar, as, k, at, N i
	var O, P, au, av, aw, Q, ax, R, S, T, l, n, o, d, q, r i
	var s, U, V, W, X, ay, az, t, Y, f, w, aA, Z, aa, ab, aB i
	var aC, ac, ad, ae, af, ag, b i
	var aD j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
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
	Q = l0 + 8
	Fn46271(m, l0, l0+4, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = l0 + 12
	if R == l1 {
		b = c
		goto b
	}
	S = 0
	l = Q
	o = S
	q = R
	s = S
	T = l
	n = o
	d = q
	r = s
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if U != 0 {
		goto i
	}
	V = 0
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if W != 0 {
		goto k
	}
	X = 0
l:
	ay = Fn46270(m, V, X)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		ae = r
		goto c
	}
	t = *I(p.Add(a, u(d)))
	if t != 0 {
		goto m
	}
	Y = 0
n:
	f = n
o:
	w = l0 + f
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4))) = aA
	if f != -8 {
		goto p
	}
	ac = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = t
	ad = r + 1
	if ad != 8 {
		ae = ad
		goto c
	}
	return base.B2i32(d+4 == l1)
b:
	return b
g:
	Fn46272(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 1
f:
	B = l0 + 4
	e = l0 + 8
	Fn46271(m, l0, B, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C != 0 {
		goto r
	}
	D = 0
s:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if E != 0 {
		goto t
	}
	F = 0
u:
	an = Fn46270(m, D, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aq = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = aq
	*I(p.Add(a, u(h))) = ap
	G = *I(p.Add(a, u(e)))
	if G != 0 {
		goto v
	}
	H = 0
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if K != 0 {
		goto x
	}
	L = 0
y:
	ar = Fn46270(m, H, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = at
	*I(p.Add(a, v(u(l0))+4)) = k
	if k != 0 {
		goto z
	}
	N = 0
A:
	O = *I(p.Add(a, u(l0)))
	if O != 0 {
		goto B
	}
	P = 0
C:
	au = Fn46270(m, N, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		b = c
		goto b
	}
	aD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(aD, j(32))
	return 1
e:
	Fn46271(m, l0, l0+4, l1+-4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 1
d:
	g = l1 + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		goto D
	}
	y = 0
E:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != 0 {
		goto F
	}
	A = 0
G:
	ah = Fn46270(m, y, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = c
		goto b
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = ak
	*I(p.Add(a, u(g))) = aj
	return 1
D:
	y = x + 32
	goto E
F:
	A = z + 32
	goto G
a:
	return 0
r:
	D = C + 32
	goto s
t:
	F = E + 32
	goto u
v:
	H = G + 32
	goto w
x:
	L = K + 32
	goto y
z:
	N = k + 32
	goto A
B:
	P = O + 32
	goto C
H:
	b = 1
	goto b
c:
	af = 4
	ag = d + af
	if ag != l1 {
		l = d
		o = n + af
		q = ag
		s = ae
		T = l
		n = o
		d = q
		r = s
		goto h
	}
	goto H
i:
	V = U + 32
	goto j
k:
	X = W + 32
	goto l
m:
	Y = t + 32
	goto n
I:
	ac = l0 + Z + 12
	goto q
p:
	Z = f + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	if aa != 0 {
		goto J
	}
	ab = 0
K:
	aB = Fn46270(m, Y, ab)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		f = Z
		goto o
	}
	goto I
J:
	ab = aa + 32
	goto K
}
func Fn46277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, x, y, z, A, ah, ai, aj, ak, al, B, e, am, h, C i
	var D, E, F, an, ao, ap, aq, G, H, K, L, ar, as, k, at, N i
	var O, P, au, av, aw, Q, ax, R, S, T, l, n, o, d, q, r i
	var s, U, V, W, X, ay, az, t, Y, f, w, aA, Z, aa, ab, aB i
	var aC, ac, ad, ae, af, ag, b i
	var aD j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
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
	Q = l0 + 8
	Fn46275(m, l0, l0+4, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = l0 + 12
	if R == l1 {
		b = c
		goto b
	}
	S = 0
	l = Q
	o = S
	q = R
	s = S
	T = l
	n = o
	d = q
	r = s
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if U != 0 {
		goto i
	}
	V = 0
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if W != 0 {
		goto k
	}
	X = 0
l:
	ay = Fn46274(m, V, X)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		ae = r
		goto c
	}
	t = *I(p.Add(a, u(d)))
	if t != 0 {
		goto m
	}
	Y = 0
n:
	f = n
o:
	w = l0 + f
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4))) = aA
	if f != -8 {
		goto p
	}
	ac = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = t
	ad = r + 1
	if ad != 8 {
		ae = ad
		goto c
	}
	return base.B2i32(d+4 == l1)
b:
	return b
g:
	Fn46276(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 1
f:
	B = l0 + 4
	e = l0 + 8
	Fn46275(m, l0, B, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C != 0 {
		goto r
	}
	D = 0
s:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if E != 0 {
		goto t
	}
	F = 0
u:
	an = Fn46274(m, D, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aq = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = aq
	*I(p.Add(a, u(h))) = ap
	G = *I(p.Add(a, u(e)))
	if G != 0 {
		goto v
	}
	H = 0
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if K != 0 {
		goto x
	}
	L = 0
y:
	ar = Fn46274(m, H, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = at
	*I(p.Add(a, v(u(l0))+4)) = k
	if k != 0 {
		goto z
	}
	N = 0
A:
	O = *I(p.Add(a, u(l0)))
	if O != 0 {
		goto B
	}
	P = 0
C:
	au = Fn46274(m, N, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		b = c
		goto b
	}
	aD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(aD, j(32))
	return 1
e:
	Fn46275(m, l0, l0+4, l1+-4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 1
d:
	g = l1 + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		goto D
	}
	y = 0
E:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != 0 {
		goto F
	}
	A = 0
G:
	ah = Fn46274(m, y, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = c
		goto b
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = ak
	*I(p.Add(a, u(g))) = aj
	return 1
D:
	y = x + 32
	goto E
F:
	A = z + 32
	goto G
a:
	return 0
r:
	D = C + 32
	goto s
t:
	F = E + 32
	goto u
v:
	H = G + 32
	goto w
x:
	L = K + 32
	goto y
z:
	N = k + 32
	goto A
B:
	P = O + 32
	goto C
H:
	b = 1
	goto b
c:
	af = 4
	ag = d + af
	if ag != l1 {
		l = d
		o = n + af
		q = ag
		s = ae
		T = l
		n = o
		d = q
		r = s
		goto h
	}
	goto H
i:
	V = U + 32
	goto j
k:
	X = W + 32
	goto l
m:
	Y = t + 32
	goto n
I:
	ac = l0 + Z + 12
	goto q
p:
	Z = f + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	if aa != 0 {
		goto J
	}
	ab = 0
K:
	aB = Fn46274(m, Y, ab)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		f = Z
		goto o
	}
	goto I
J:
	ab = aa + 32
	goto K
}
func Fn46285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, x, y, z, A, ai, aj, ak, al, am, B, e, an, h, C i
	var D, E, F, ao, ap, aq, ar, G, H, K, L, as, at, k, au, N i
	var O, P, av, aw, ax, Q, ay, R, S, T, l, n, o, d, q, r i
	var s, U, V, W, X, az, aA, t, Y, f, w, aB, Z, aa, ab, ac i
	var aC, aD, ad, ae, af, ag, ah, b i
	var aE j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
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
	Q = l0 + 8
	Fn46283(m, l0, l0+4, Q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = l0 + 12
	if R == l1 {
		b = c
		goto b
	}
	S = 0
	l = Q
	o = S
	q = R
	s = S
	T = l
	n = o
	d = q
	r = s
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if U != 0 {
		goto i
	}
	V = 0
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if W != 0 {
		goto k
	}
	X = 0
l:
	az = Fn46282(m, V, X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		af = r
		goto c
	}
	t = *I(p.Add(a, u(d)))
	if t != 0 {
		goto m
	}
	Y = 0
n:
	f = n
o:
	w = l0 + f
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4))) = aB
	if f != -8 {
		goto p
	}
	ad = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = t
	ae = r + 1
	if ae != 8 {
		af = ae
		goto c
	}
	return base.B2i32(d+4 == l1)
b:
	return b
g:
	Fn46284(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
f:
	B = l0 + 4
	e = l0 + 8
	Fn46283(m, l0, B, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C != 0 {
		goto r
	}
	D = 0
s:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if E != 0 {
		goto t
	}
	F = 0
u:
	ao = Fn46282(m, D, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ar = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = ar
	*I(p.Add(a, u(h))) = aq
	G = *I(p.Add(a, u(e)))
	if G != 0 {
		goto v
	}
	H = 0
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if K != 0 {
		goto x
	}
	L = 0
y:
	as = Fn46282(m, H, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = au
	*I(p.Add(a, v(u(l0))+4)) = k
	if k != 0 {
		goto z
	}
	N = 0
A:
	O = *I(p.Add(a, u(l0)))
	if O != 0 {
		goto B
	}
	P = 0
C:
	av = Fn46282(m, N, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		b = c
		goto b
	}
	aE = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(aE, j(32))
	return 1
e:
	Fn46283(m, l0, l0+4, l1+-4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return 1
d:
	g = l1 + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		goto D
	}
	y = 0
E:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != 0 {
		goto F
	}
	A = 0
G:
	ai = Fn46282(m, y, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = c
		goto b
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = al
	*I(p.Add(a, u(g))) = ak
	return 1
D:
	y = x + 4
	goto E
F:
	A = z + 4
	goto G
a:
	return 0
r:
	D = C + 4
	goto s
t:
	F = E + 4
	goto u
v:
	H = G + 4
	goto w
x:
	L = K + 4
	goto y
z:
	N = k + 4
	goto A
B:
	P = O + 4
	goto C
H:
	b = 1
	goto b
c:
	ag = 4
	ah = d + ag
	if ah != l1 {
		l = d
		o = n + ag
		q = ah
		s = af
		T = l
		n = o
		d = q
		r = s
		goto h
	}
	goto H
i:
	V = U + 4
	goto j
k:
	X = W + 4
	goto l
m:
	Y = t + 4
	goto n
I:
	ad = l0 + Z + 12
	goto q
p:
	Z = f + -4
	aa = 4
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w+aa)), 0, 4)))
	if ab != 0 {
		goto J
	}
	ac = 0
K:
	aC = Fn46282(m, Y, ac)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		f = Z
		goto o
	}
	goto I
J:
	ac = ab + aa
	goto K
}
func Fn46294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, x, y, z, A, ah, ai, aj, ak, al, B, e, am, h, C i
	var D, E, F, an, ao, ap, aq, G, H, K, L, ar, as, k, at, N i
	var O, P, au, av, aw, Q, ax, R, S, T, l, n, o, d, q, r i
	var s, U, V, W, X, ay, az, t, Y, f, w, aA, Z, aa, ab, aB i
	var aC, ac, ad, ae, af, ag, b i
	var aD j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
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
	Q = l0 + 8
	Fn46292(m, l0, l0+4, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = l0 + 12
	if R == l1 {
		b = c
		goto b
	}
	S = 0
	l = Q
	o = S
	q = R
	s = S
	T = l
	n = o
	d = q
	r = s
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if U != 0 {
		goto i
	}
	V = 0
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if W != 0 {
		goto k
	}
	X = 0
l:
	ay = Fn46291(m, V, X)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		ae = r
		goto c
	}
	t = *I(p.Add(a, u(d)))
	if t != 0 {
		goto m
	}
	Y = 0
n:
	f = n
o:
	w = l0 + f
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4))) = aA
	if f != -8 {
		goto p
	}
	ac = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = t
	ad = r + 1
	if ad != 8 {
		ae = ad
		goto c
	}
	return base.B2i32(d+4 == l1)
b:
	return b
g:
	Fn46293(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 1
f:
	B = l0 + 4
	e = l0 + 8
	Fn46292(m, l0, B, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C != 0 {
		goto r
	}
	D = 0
s:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if E != 0 {
		goto t
	}
	F = 0
u:
	an = Fn46291(m, D, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aq = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(e))) = aq
	*I(p.Add(a, u(h))) = ap
	G = *I(p.Add(a, u(e)))
	if G != 0 {
		goto v
	}
	H = 0
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if K != 0 {
		goto x
	}
	L = 0
y:
	ar = Fn46291(m, H, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = at
	*I(p.Add(a, v(u(l0))+4)) = k
	if k != 0 {
		goto z
	}
	N = 0
A:
	O = *I(p.Add(a, u(l0)))
	if O != 0 {
		goto B
	}
	P = 0
C:
	au = Fn46291(m, N, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		b = c
		goto b
	}
	aD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(aD, j(32))
	return 1
e:
	Fn46292(m, l0, l0+4, l1+-4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 1
d:
	g = l1 + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		goto D
	}
	y = 0
E:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != 0 {
		goto F
	}
	A = 0
G:
	ah = Fn46291(m, y, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = c
		goto b
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = ak
	*I(p.Add(a, u(g))) = aj
	return 1
D:
	y = x + 32
	goto E
F:
	A = z + 32
	goto G
a:
	return 0
r:
	D = C + 32
	goto s
t:
	F = E + 32
	goto u
v:
	H = G + 32
	goto w
x:
	L = K + 32
	goto y
z:
	N = k + 32
	goto A
B:
	P = O + 32
	goto C
H:
	b = 1
	goto b
c:
	af = 4
	ag = d + af
	if ag != l1 {
		l = d
		o = n + af
		q = ag
		s = ae
		T = l
		n = o
		d = q
		r = s
		goto h
	}
	goto H
i:
	V = U + 32
	goto j
k:
	X = W + 32
	goto l
m:
	Y = t + 32
	goto n
I:
	ac = l0 + Z + 12
	goto q
p:
	Z = f + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	if aa != 0 {
		goto J
	}
	ab = 0
K:
	aB = Fn46291(m, Y, ab)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		f = Z
		goto o
	}
	goto I
J:
	ab = aa + 32
	goto K
}
func Fn46754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, C, D, E, F, G, n, H, c, K, L, o, N, e i
	var O, P, Q, R, T, U, V, W, X, Y, q, Z, aa, r, ab, ac i
	var k, ad, ae, af, s, ag, ah, ai, aj, ak, t, w, d, al, am, an i
	var x, ao, ap, aq, ar, as, at, au, av, f, l, aw, ax, h, ay, g i
	var y, az, aA, aB, aC j
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 124, 4)))
	y = m.T0[C].(func(*base.Module, i) j)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn46747(m, b+24, F, y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if H != 0 {
		g = n
		goto b
	}
	c = *I(p.Add(a, v(u(b))+24))
	if c == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	o = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = Fn11138(m, b+12, 484980)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, o, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(e)))
	Fn9058(m, Y)
	a = m.M
i:
	if R == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	r = q + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	k = m.T0[ac].(func(*base.Module, i) i)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if af < 0 {
		goto k
	}
	s = k
l:
	*I(p.Add(a, u(b))) = s
	Fn52178(m, 1814, 0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = n
b:
	m.G0 = b + 32
	return g
d:
	g = 0
	goto b
a:
	return 0
h:
	U = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
m:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
j:
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 236, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, c, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	if aj != 0 {
		f = t
		l = 1
		goto f
	}
	w = *I(p.Add(a, v(u(b))+16))
	d = t
n:
	if d == w {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if al != 2 {
		goto o
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	x = c + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aB = m.T0[ap].(func(*base.Module, i) j)(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if aA == aB {
		goto p
	}
o:
	ar = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 248, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, c, 0, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if at != 0 {
		goto g
	}
p:
	d = d + 16
	goto n
k:
	s = ae
	goto l
c:
	ax = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = h
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9018(m, h, ay-h)
	a = m.M
q:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
f:
	if f == 0 {
		g = l
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = f
	aw = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, f, aw-f)
	a = m.M
	g = l
	goto b
g:
	av = *I(p.Add(a, v(u(b))+12))
	f = av
	l = base.B2i32(d != w)
	goto f
}
func Fn46755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, C, D, E, F, G, n, H, c, K, L, o, N, e i
	var O, P, Q, R, T, U, V, W, X, Y, q, Z, aa, r, ab, ac i
	var k, ad, ae, af, s, ag, ah, ai, aj, ak, t, w, d, al, am, an i
	var x, ao, ap, aq, ar, as, at, au, av, f, l, aw, ax, h, ay, g i
	var y, az, aA, aB, aC j
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	y = m.T0[C].(func(*base.Module, i) j)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn46747(m, b+24, F, y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if H != 0 {
		g = n
		goto b
	}
	c = *I(p.Add(a, v(u(b))+24))
	if c == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	o = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = Fn11138(m, b+12, 484980)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, o, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(e)))
	Fn9058(m, Y)
	a = m.M
i:
	if R == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	r = q + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	k = m.T0[ac].(func(*base.Module, i) i)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if af < 0 {
		goto k
	}
	s = k
l:
	*I(p.Add(a, u(b))) = s
	Fn52178(m, 1814, 0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = n
b:
	m.G0 = b + 32
	return g
d:
	g = 0
	goto b
a:
	return 0
h:
	U = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
m:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
j:
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 236, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, c, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	if aj != 0 {
		f = t
		l = 1
		goto f
	}
	w = *I(p.Add(a, v(u(b))+16))
	d = t
n:
	if d == w {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if al != 2 {
		goto o
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	x = c + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aB = m.T0[ap].(func(*base.Module, i) j)(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if aA == aB {
		goto p
	}
o:
	ar = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 248, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, c, 0, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if at != 0 {
		goto g
	}
p:
	d = d + 16
	goto n
k:
	s = ae
	goto l
c:
	ax = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = h
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9018(m, h, ay-h)
	a = m.M
q:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
f:
	if f == 0 {
		g = l
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = f
	aw = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, f, aw-f)
	a = m.M
	g = l
	goto b
g:
	av = *I(p.Add(a, v(u(b))+12))
	f = av
	l = base.B2i32(d != w)
	goto f
}
func Fn46756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, C, D, E, F, G, n, H, c, K, L, o, N, e i
	var O, P, Q, R, T, U, V, W, X, Y, q, Z, aa, r, ab, ac i
	var k, ad, ae, af, s, ag, ah, ai, aj, ak, t, w, d, al, am, an i
	var x, ao, ap, aq, ar, as, at, au, av, f, l, aw, ax, h, ay, g i
	var y, az, aA, aB, aC j
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 124, 4)))
	y = m.T0[C].(func(*base.Module, i) j)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn46747(m, b+24, F, y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if H != 0 {
		g = n
		goto b
	}
	c = *I(p.Add(a, v(u(b))+24))
	if c == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	o = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = Fn11138(m, b+12, 484980)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, o, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(e)))
	Fn9058(m, Y)
	a = m.M
i:
	if R == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	r = q + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	k = m.T0[ac].(func(*base.Module, i) i)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if af < 0 {
		goto k
	}
	s = k
l:
	*I(p.Add(a, u(b))) = s
	Fn52178(m, 1814, 0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = n
b:
	m.G0 = b + 32
	return g
d:
	g = 0
	goto b
a:
	return 0
h:
	U = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
m:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
j:
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 236, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, c, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	if aj != 0 {
		f = t
		l = 1
		goto f
	}
	w = *I(p.Add(a, v(u(b))+16))
	d = t
n:
	if d == w {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if al != 2 {
		goto o
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	x = c + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aB = m.T0[ap].(func(*base.Module, i) j)(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if aA == aB {
		goto p
	}
o:
	ar = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 248, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, c, 0, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if at != 0 {
		goto g
	}
p:
	d = d + 16
	goto n
k:
	s = ae
	goto l
c:
	ax = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = h
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9018(m, h, ay-h)
	a = m.M
q:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
f:
	if f == 0 {
		g = l
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = f
	aw = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, f, aw-f)
	a = m.M
	g = l
	goto b
g:
	av = *I(p.Add(a, v(u(b))+12))
	f = av
	l = base.B2i32(d != w)
	goto f
}
func Fn46757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, C, D, E, F, G, n, H, c, K, L, o, N, e i
	var O, P, Q, R, T, U, V, W, X, Y, q, Z, aa, r, ab, ac i
	var k, ad, ae, af, s, ag, ah, ai, aj, ak, t, w, d, al, am, an i
	var x, ao, ap, aq, ar, as, at, au, av, f, l, aw, ax, h, ay, g i
	var y, az, aA, aB, aC j
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	y = m.T0[C].(func(*base.Module, i) j)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn46747(m, b+24, F, y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if H != 0 {
		g = n
		goto b
	}
	c = *I(p.Add(a, v(u(b))+24))
	if c == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	o = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = Fn11138(m, b+12, 484980)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, o, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(e)))
	Fn9058(m, Y)
	a = m.M
i:
	if R == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	r = q + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	k = m.T0[ac].(func(*base.Module, i) i)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if af < 0 {
		goto k
	}
	s = k
l:
	*I(p.Add(a, u(b))) = s
	Fn52178(m, 1814, 0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = n
b:
	m.G0 = b + 32
	return g
d:
	g = 0
	goto b
a:
	return 0
h:
	U = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
m:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
j:
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 236, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, c, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	if aj != 0 {
		f = t
		l = 1
		goto f
	}
	w = *I(p.Add(a, v(u(b))+16))
	d = t
n:
	if d == w {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if al != 2 {
		goto o
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	x = c + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aB = m.T0[ap].(func(*base.Module, i) j)(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if aA == aB {
		goto p
	}
o:
	ar = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 248, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, c, 0, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if at != 0 {
		goto g
	}
p:
	d = d + 16
	goto n
k:
	s = ae
	goto l
c:
	ax = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = h
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9018(m, h, ay-h)
	a = m.M
q:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
f:
	if f == 0 {
		g = l
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = f
	aw = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, f, aw-f)
	a = m.M
	g = l
	goto b
g:
	av = *I(p.Add(a, v(u(b))+12))
	f = av
	l = base.B2i32(d != w)
	goto f
}
func Fn46783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, c, N, O, f, P, A, Q, R, T, U, V, W, b, X, Y i
	var h, C, Z, l, D, d, E, n, aa, ab, ac, F, e, ad, o, q i
	var ae, af, r, G, g, H, s, K, t, ag, w, x, ah, y, z, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq j
	_, _, _ = ai, al, an
	L = m.G0
	c = L - 32
	m.G0 = c
	N = Fn48400(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	f = Fn11138(m, c+16, 749361)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	A = Fn48411(m, N, l0, f, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto i
	}
	W = *I(p.Add(a, u(f)))
	Fn9058(m, W)
	a = m.M
i:
	if A == 0 {
		goto d
	}
	b = Fn9626(m, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = 0
	C = Fn64572(m, Y, 65536, h, h)
	a = m.M
	if C == h {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
j:
	Z = *I(p.Add(a, u(b)))
	l = 0
	D = Fn64572(m, Z, 2, l, l)
	a = m.M
	if D == l {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 14063
k:
	d = 54
l:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	if E == 47 {
		goto e
	}
	if E == 92 {
		goto e
	}
	d = d + -1
	goto l
h:
	R = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < T {
		goto m
	}
	U = *I(p.Add(a, u(f)))
	Fn9058(m, U)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
a:
	return 0
c:
	goto a
d:
	m.G0 = c + 32
	return A
e:
	n = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&72569914916864 == 0 {
		e = n
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[27]))), 0, 1))))
	if aa != 112 {
		e = n
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[28]))), 0, 1))))
	if ab != 108 {
		e = n
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[29]))), 0, 1))))
	if ac == 95 {
		goto n
	}
	F = 0
o:
	e = F
b:
	if e == 0 {
		goto f
	}
	ad = *I(p.Add(a, u(b)))
	o = 0
	q = Fn64572(m, ad, 512, o, o)
	a = m.M
	if q == o {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = e
	ae = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ae
f:
	af = *I(p.Add(a, u(b)))
	r = 0
	G = Fn64572(m, af, 128, r, r)
	a = m.M
	if G == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 1141
p:
	g = 50
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if H == 47 {
		goto g
	}
	if H == 92 {
		goto g
	}
	s = -1
	K = g + s
	if K != s {
		g = K
		goto q
	}
	t = s
r:
	ag = *I(p.Add(a, u(b)))
	w = 0
	x = Fn64572(m, ag, 64, w, w)
	a = m.M
	if x == w {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 49 - t
	*I(p.Add(a, u(x))) = t + 508394
s:
	ah = *I(p.Add(a, u(b)))
	y = 0
	z = Fn64572(m, ah, 256, y, y)
	a = m.M
	if z == y {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 7
	*I(p.Add(a, u(z))) = 248876
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 749361
	ai = Fn9627(m, b, 14063, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto u
	}
	an = Fn9629(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
n:
	F = 305676
	goto o
u:
	ak = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn9629(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
g:
	t = g
	goto r
}
func Fn47012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, l, n, w, x, y, o, z, A, q, C, D, f, E, F i
	var r, G, H, K, L, N, e, s, g, O, h, P, k, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, d, af, ag, ah, ai i
	var aj, ak, al, am j
	_, _, _, _, _ = L, Z, ab, af, ah
	t = m.G0
	c = t - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(c))+104)) = l
	*I(p.Add(a, v(u(c))+56)) = l0
	base.MemoryFill(m, c+60, i(0), i(40))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+100)) = w
	*I(p.Add(a, v(u(l0))+184)) = c + 56
	*I(p.Add(a, v(u(c))+52)) = n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto g
	}
	o = l1
h:
	z = Fn46334(m, l, o, 2, c+108)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	q = 1
	if z != 0 {
		d = q
		goto b
	}
	C = Fn46840(m, l0, l1, c+52)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		d = q
		goto b
	}
	f = *I(p.Add(a, v(u(c))+52))
	if f != 0 {
		goto i
	}
	d = 0
b:
	af = Fn46843(m, c+56)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = Fn46335(m, c+104)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	m.G0 = c + 112
	return d
a:
	*I(p.Add(a, v(u(e))+1764)) = s
	*I(p.Add(a, v(u(c))+8)) = 11027476
	ad = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ad {
		d = h
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, ae)
	a = m.M
	d = h
	goto b
d:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn46843(m, c+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = Fn46335(m, c+104)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
c:
	return 0
g:
	o = x
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	r = f + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aj = m.T0[H].(func(*base.Module, i) j)(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	*J(p.Add(a, v(u(c))+24)) = aj
	*J(p.Add(a, v(u(c))+12)) = 8589934593
	L = Fn12400(m, c+32, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+132))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4)))
	g = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(e))+1764)) = O
	*I(p.Add(a, v(u(c))+44)) = 16043876
	*I(p.Add(a, v(u(c))+4)) = g
	*B(p.Add(a, v(u(c))+3)) = b(g)
	*B(p.Add(a, v(u(c))+2)) = b(g)
	h = Fn47013(m, l0, c+8, c+4, c+3, c+2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l3))) = k
	Q = i(*B(p.Add(a, v(u(c))+3)))
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(c))+2)))
	if R&1 != 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	Fn47004(m, c+56, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto a
e:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < W {
		goto j
	}
	X = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, X)
	a = m.M
j:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto d
f:
	U = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4))) = s
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto e
}
func Fn49486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, t, w, d, x, y, z, A, B, e, C, D, E, F, G i
	var f, H, K, L, N, O, g, P, Q, R, T, U, k, l, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, n i
	var am, an, ao, ap, aq, ar, as, o, q, r, s i
	var at, au, av, aw, ax, h, ay, az, aA, aB, aC j
	_, _ = X, al
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11069268
	b = Fn48790(m, l0, 11068664, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 11068540
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11068320
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = w
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = at
	d = b + 48
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 59, 1))))
	if x < 0 {
		goto f
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = au
	o = 56
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = y
g:
	e = b + 60
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 71, 1))))
	if C < 0 {
		goto h
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1+60)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = av
	q = 68
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4))) = D
i:
	f = b + 72
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 83, 1))))
	if H < 0 {
		goto j
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aw
	r = 80
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4))) = K
k:
	g = b + 84
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 95, 1))))
	if P < 0 {
		goto l
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1+84)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ax
	s = 92
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4))) = Q
m:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 8))) = h
	*I(p.Add(a, v(u(b))+96)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 8))) = h
	k = 100
	l = b + k
	Fn46219(m, l, l1+k, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto n
	}
	return b
b:
	return 0
c:
	ak = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = 11068664
	n = *I(p.Add(a, base.MemoryEA(m, 11068664, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, 11068664, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+am)), 0, 4))) = an
	ao = *I(p.Add(a, u(b)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-20)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, 11068664, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ap)), 0, 4))) = aq
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, as)
	a = m.M
o:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
f:
	z = *I(p.Add(a, v(u(l1))+48))
	A = *I(p.Add(a, v(u(l1))+52))
	Fn16351(m, d, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto g
d:
	ah = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < ai {
		goto p
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, aj)
	a = m.M
p:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto c
h:
	E = *I(p.Add(a, v(u(l1))+60))
	F = *I(p.Add(a, v(u(l1))+64))
	Fn16351(m, e, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	goto i
e:
	ae = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 71, 1))))
	if -1 < af {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, ag)
	a = m.M
q:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto d
j:
	L = *I(p.Add(a, v(u(l1))+72))
	N = *I(p.Add(a, v(u(l1))+76))
	Fn16351(m, f, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	goto k
a:
	ab = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < ac {
		goto r
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, ad)
	a = m.M
r:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto e
l:
	R = *I(p.Add(a, v(u(l1))+84))
	T = *I(p.Add(a, v(u(l1))+88))
	Fn16351(m, g, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
n:
	W = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn49485(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 95, 1))))
	if -1 < Z {
		goto s
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
}
func Fn52085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, X, g, k, c, Y, Z, aa, z, ab, r, ac, A, ad, ae, C i
	var s, l, af, h, t, n, D, ag, d, ah, ai, o, aj, ak, al, E i
	var am, F, an, ao, ap, G, aq, ar, as, at, H, au, av, K, aw, ax i
	var ay, az, L, aA, N, O, aB, e, aC, aD, aE, aF, aG, aH, aI, P i
	var f i
	var aJ, aK, w, aL, aM, Q, R, S, x, T, V, aN, y, W, aO j
	_, _, _, _, _, _, _, _ = ae, ag, ak, al, ao, aA, aG, aI
	q = 0
	X = m.G0
	g = X - 512
	m.G0 = g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if k == 3 {
		goto i
	}
	c = q
j:
	if k&-2 != 2 {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if Y != -1 {
		goto k
	}
	Z = *I(p.Add(a, v(u(l0))+124))
	aa = *I(p.Add(a, v(u(l0))+128))
	z = Fn52145(m, g, Z, aa, 335577088, 0, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+132)) = z
	if z <= -1 {
		goto d
	}
k:
	if c == 0 {
		goto f
	}
	r = l0 + 56
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ac&15 != 0 {
		goto l
	}
	A = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(A), base.Ui32(i(10))))
	if ad == A {
		goto f
	}
l:
	ae = Fn9547(m, r, 0)
	a = m.M
f:
	C = *I(p.Add(a, v(u(l0))+40))
	s = *I(p.Add(a, v(u(l0))+32))
	if C == s {
		goto e
	}
	l = C - s
	af = *I(p.Add(a, v(u(l0))+84))
	if af == 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l0))+84))
	t = s
	n = l
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	aJ = *J(p.Add(a, u(l0)))
	ag = Fn52089(m, l0, aJ)
	a = m.M
	if u(D) < u(n) {
		goto o
	}
	d = n
p:
	if d == 0 {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 148, 4)))
	base.MemoryCopy(m, ah, t, d)
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 164, 4))) = 0
	aK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(h))+136)) = aK
	ai = *I(p.Add(a, v(u(h))+148))
	*I(p.Add(a, v(u(h))+152)) = ai + d
	o = *I(p.Add(a, v(u(l0))+84))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 4)))
	*I(p.Add(a, v(u(o))+156)) = aj
	ak = Fn9514(m, o+28)
	a = m.M
	al = Fn9550(m, o)
	a = m.M
	E = n - d
	if E != 0 {
		t = t + d
		n = E
		goto n
	}
m:
	w = *J(p.Add(a, u(l0)))
	if k != 3 {
		goto r
	}
	S = base.I64_extend_i32_u(l)
s:
	G = *I(p.Add(a, v(u(l0))+32))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	x = S + w
	*I(p.Add(a, v(u(l0))+44)) = G + aq - base.I32_wrap_i64(x)&4095
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	as = Fn52087(m, l0, G, l, ar|4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if as != 0 {
		goto t
	}
	H = 0
u:
	*I(p.Add(a, v(u(l0))+144)) = H
	if k == 3 {
		goto v
	}
	T = *J(p.Add(a, v(u(l0))+8))
	if v(x) < v(T) {
		goto w
	}
	V = x
x:
	*J(p.Add(a, v(u(l0))+8)) = V
y:
	K = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+40)) = K
	*I(p.Add(a, v(u(l0))+36)) = K
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if aw != 1 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+132))
	ay = Fn52238(m, ax, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		goto z
	}
	L = -1
	if c == 0 {
		f = L
		goto b
	}
	aA = Fn9550(m, l0+56)
	a = m.M
	f = L
b:
	m.G0 = g + 512
	return f
i:
	c = l1
	goto j
d:
	P = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = P
	f = P
	goto b
e:
	if c == 0 {
		f = q
		goto b
	}
	aI = Fn9550(m, l0+56)
	a = m.M
	f = q
	goto b
c:
	return 0
o:
	d = D
	goto p
r:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if am != 1 {
		Q = w
		goto g
	}
	F = 0
	aL = Fn52078(m, l0, w, F, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if aL != -1 {
		goto A
	}
	if c == 0 {
		goto d
	}
	ao = Fn9550(m, l0+56)
	a = m.M
	goto d
g:
	R = base.I64_extend_i32_u(l)
	*J(p.Add(a, u(l0))) = Q + R
	S = R
	goto s
A:
	ap = 0
	*B(p.Add(a, v(u(l0))+140)) = b(ap)
	aM = *J(p.Add(a, u(l0)))
	Q = aM
	goto g
t:
	H = -1
	goto u
v:
	aN = *J(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, v(u(l0))+40))
	av = *I(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, v(u(l0))+8)) = aN + base.I64_extend_i32_s(au-av)
	goto y
w:
	V = T
	goto x
a:
	aF = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, v(u(l0))+112)) = aF + 1
	if c == 0 {
		goto B
	}
	aG = Fn9550(m, l0+56)
	a = m.M
B:
	aH = *I(p.Add(a, v(u(l0))+144))
	f = aH
	goto b
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if N == 0 {
		goto a
	}
	O = N * 1000
	if O == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = base.I64_extend_i32_u(O) * 1000
	aB = m.G0
	e = aB - 16
	m.G0 = e
	y = *J(p.Add(a, u(g)))
	if y < 1 {
		goto h
	}
	W = base.I64_div_u_s(y, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = W
	aO = W*3294967296 + y
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(aO)
	aC = m.G1
C:
	aD = Fn9094(m, e, e)
	a = m.M
	if aD != -1 {
		goto h
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+28)), 0, 4)))
	if aE == 27 {
		goto C
	}
h:
	m.G0 = e + 16
	goto a
	goto a
}
func Fn52165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, c, e, ag, h, ah, j, k, ai, J, f, K, aj, ak, l, al i
	var L, n, o, N, q, O, r, P, Q, R, g, s, S, t, w, T i
	var x, U, y, V, W, am, an, z, A, X, C, Y, D, Z, aa, E i
	var F, ab, G, ac, H, ad, ae, d i
	af = m.G0
	c = af - 16
	e = l1 + 1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(ag) <= u(e) {
		d = -1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = *I(p.Add(a, u(l0)))
	j = i(u(e) >> 5)
	k = ah + j<<2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ai
	J = 3
	f = i(u(e)>>(uint(J)%32)) & J
	if f == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	base.MemoryFill(m, c+8, i(0), f)
c:
	K = c + 8 | f
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ak = aj & (i(255) << (uint(e&7) % 32))
	*B(p.Add(a, u(K))) = b(ak)
	l = *I(p.Add(a, v(u(c))+8))
	if k != h {
		goto d
	}
	al = *I(p.Add(a, v(u(l0))+8))
	L = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l & (al ^ L)
	n = 0
	o = e&-32 + L
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+n)), 0, 1))))
	if N == 0 {
		goto f
	}
	q = 0
	O = o
g:
	r = 1
	P = O + r
	if i(u(N)>>(uint(q)%32))&r == 0 {
		q = q + r
		O = P
		goto g
	}
	d = P
a:
	return d
b:
	d = -1
	goto a
d:
	if l != 0 {
		goto h
	}
	R = k
	g = j<<5 | 31
i:
	s = R + 4
	if u(h) <= u(s) {
		goto j
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if S == 0 {
		R = s
		g = g + 32
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = S
	t = 0
	w = g
k:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+t)), 0, 1))))
	if T == 0 {
		goto l
	}
	x = 0
	U = w
m:
	y = 1
	V = U + y
	if i(u(T)>>(uint(x)%32))&y == 0 {
		x = x + y
		U = V
		goto m
	}
	d = V
	goto a
f:
	Q = n + 1
	if Q != 4 {
		n = Q
		o = o + 8
		goto e
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	E = 0
	F = j<<5 + -1
n:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+E)), 0, 1))))
	if ab == 0 {
		goto o
	}
	G = 0
	ac = F
p:
	H = 1
	ad = ac + H
	if i(u(ab)>>(uint(G)%32))&H == 0 {
		G = G + H
		ac = ad
		goto p
	}
	d = ad
	goto a
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = am & (an ^ -1)
	z = 0
	A = c + 12
q:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if X == 0 {
		goto r
	}
	C = 0
	Y = g - z
s:
	D = 1
	Z = Y + D
	if i(u(X)>>(uint(C)%32))&D == 0 {
		C = C + D
		Y = Z
		goto s
	}
	d = Z
	goto a
l:
	W = t + 1
	if W != 4 {
		t = W
		w = w + 8
		goto k
	}
	goto b
r:
	aa = z + -8
	if aa != -32 {
		z = aa
		A = A + 1
		goto q
	}
	goto b
o:
	ae = E + 1
	if ae != 4 {
		E = ae
		F = F + 8
		goto n
	}
	goto b
	goto b
}
func Fn53016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, g, h, D, E, j, F, k, G, H, d, J, e, c, K i
	var L, l, N, f, O, n, P, o, Q, q, R, S, T, r, U, s i
	var V, t, W, w, X, Y, Z, aa, x, ab, ac, y, ad, ae, af, ag i
	var z, ah, ai, aj i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if g == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if h != 0 {
		j = h
		goto e
	}
d:
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	j = E
e:
	Fn52817(m, l0, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
c:
	switch l1 + -32 {
	case 0:
		goto f
	case 1, 2, 3, 6, 7, 9, 10, 11, 12, 13, 14, 15:
		goto a
	case 4:
		goto g
	case 5:
		goto h
	case 8:
		goto i
	case 16:
		goto j
	case 17:
		goto k
	case 18:
		goto l
	case 19:
		goto m
	default:
	}
	switch l1 + -22 {
	case 0:
		goto n
	case 1, 3:
		goto a
	case 2:
		goto o
	case 4:
		goto p
	default:
	}
	switch l1 + -7 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	return 0
b:
	return 0
m:
	ai = *I(p.Add(a, v(u(l0))+504))
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 282, 1))) = b(aj)
	goto a
l:
	ac = *I(p.Add(a, v(u(l0))+504))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	Fn56212(m, y, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l0))+504))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	*I(p.Add(a, v(u(z))+48)) = ah & -524289
	goto a
k:
	aa = *I(p.Add(a, v(u(l0))+504))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	*I(p.Add(a, v(u(x))+48)) = ab | 524288
	goto a
j:
	Y = *I(p.Add(a, v(u(l0))+504))
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 281, 1))) = b(Z)
	goto a
h:
	w = *I(p.Add(a, v(u(l0))+504))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	*I(p.Add(a, v(u(w))+16)) = X & 2147483647
	goto a
g:
	t = *I(p.Add(a, v(u(l0))+504))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	*I(p.Add(a, v(u(t))+16)) = W | -2147483648
	goto a
p:
	s = *I(p.Add(a, v(u(l0))+504))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, v(u(s))+16)) = V & -1073741825
	goto a
i:
	r = *I(p.Add(a, v(u(l0))+504))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	*I(p.Add(a, v(u(r))+16)) = U | 1073741824
	goto a
f:
	S = *I(p.Add(a, v(u(l0))+504))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 196, 1))) = b(T)
	goto a
q:
	q = *I(p.Add(a, v(u(l0))+504))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = R | 8
	goto a
r:
	o = *I(p.Add(a, v(u(l0))+504))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = Q & -9
	goto a
o:
	d = *I(p.Add(a, v(u(l0))+504))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = J & -9
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 1))) = b(e)
	c = *I(p.Add(a, v(u(l0))+504))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(e)
	*B(p.Add(a, v(u(c))+197)) = b(e)
	K = i(*B(p.Add(a, v(u(c))+228)))
	if K != 1 {
		f = c
		goto s
	}
	L = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = L&-97 | 64
	l = 0
	*I(p.Add(a, v(u(c))+232)) = l
	*B(p.Add(a, v(u(c))+228)) = b(l)
	N = *I(p.Add(a, v(u(l0))+504))
	f = N
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = O & 2147483647
	n = *I(p.Add(a, v(u(l0))+504))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = P & -1073741825
	goto a
n:
	k = *I(p.Add(a, v(u(l0))+504))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	if G == 0 {
		goto a
	}
	Fn58078(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn53176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, K, b, L, s, t, w, N, x, y, c, O, P, Q, d, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, z, ar, h, e, as, f, A, at i
	var C, au, D, k, l, n, E, F, G, H, J, o, q, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, g i
	var aM, aN, aO, aP j
	r = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if s < r {
		goto f
	}
	t = s
g:
	if t == 0 {
		g = r
		goto a
	}
	w = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if x < w {
		goto h
	}
	y = x
i:
	if y == 0 {
		g = w
		goto a
	}
	c = Fn53516(m, b+56, l0, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	Fn53197(m, b+44, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Fn53198(m, b+44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = Fn53516(m, b+20, l1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn53197(m, b+8, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	Fn53198(m, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto k
	}
	z = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if h < z {
		goto l
	}
	e = h
m:
	as = *I(p.Add(a, v(u(b))+12))
	f = i(*S(p.Add(a, v(u(b))+19)))
	if f < 0 {
		goto n
	}
	A = f
o:
	if e != A {
		q = z
		goto p
	}
	at = *I(p.Add(a, v(u(b))+44))
	if h < 0 {
		goto q
	}
	C = b + 44
r:
	au = *I(p.Add(a, v(u(b))+8))
	if f < 0 {
		goto s
	}
	D = b + 8
t:
	k = 0
	if e == k {
		o = k
		goto e
	}
	l = C
	n = D
	E = e
u:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if F != G {
		goto v
	}
	H = 1
	J = E + -1
	if J != 0 {
		l = l + H
		n = n + H
		E = J
		goto u
	}
	o = k
e:
	q = base.B2i32(o == 0)
p:
	if -1 < f {
		goto w
	}
	av = *I(p.Add(a, v(u(b))+8))
	aw = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, av, aw&2147483647)
	a = m.M
w:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < ax {
		goto x
	}
	ay = *I(p.Add(a, v(u(d))+12))
	az = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ay, az&2147483647)
	a = m.M
x:
	aA = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aA {
		goto y
	}
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
y:
	aD = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < aD {
		goto z
	}
	aE = *I(p.Add(a, v(u(b))+44))
	aF = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
z:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aG {
		goto A
	}
	aH = *I(p.Add(a, v(u(c))+12))
	aI = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
A:
	aJ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aJ {
		g = q
		goto a
	}
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
	g = q
a:
	m.G0 = b + 80
	return g
f:
	t = L
	goto g
h:
	y = N
	goto i
c:
	ak = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < al {
		goto B
	}
	am = *I(p.Add(a, v(u(c))+12))
	an = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, am, an&2147483647)
	a = m.M
B:
	ao = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ao {
		goto C
	}
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
j:
	return 0
b:
	ag = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < ah {
		goto D
	}
	ai = *I(p.Add(a, v(u(b))+44))
	aj = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto c
d:
	Z = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < aa {
		goto E
	}
	ab = *I(p.Add(a, v(u(d))+12))
	ac = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
E:
	ad = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ad {
		goto F
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto b
k:
	V = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < W {
		goto G
	}
	X = *I(p.Add(a, v(u(b))+8))
	Y = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, X, Y&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto d
l:
	e = ar
	goto m
n:
	A = as
	goto o
q:
	C = at
	goto r
s:
	D = au
	goto t
v:
	o = F - G
	goto e
}
func Fn53338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, W, X, t, Y, w, Z, aa, ab, x, c, ac, ad, d i
	var ae, f, y, z, A, af, C, l, n, D, ag, ah, E, o, F, G i
	var ai, q, aj, r, g, H, K, ak, al, L, am, an, e, h, N, O i
	var P, Q, R, s, ao, S, T i
	var ap j
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = Fn53374(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 5029
	*I(p.Add(a, v(u(b))+8)) = 509650
	ap = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ap
	t = W + 128
	Fn58611(m, t, 0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = Fn53755(m, l1, 8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 128
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = *I(p.Add(a, u(l0)))
	x = l0 + 4
	c = Fn53296(m, aa, ab, x, l1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l0)))
	d = Fn53314(m, c, ad, x, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	T = 15
c:
	m.G0 = b + 16
	return T
a:
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	y = 24
	z = 65280
	A = 8
	af = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if 4194304 < u(af) {
		goto d
	}
	C = 0
	l = C
	n = C
e:
	D = d + 24 + i(u(n)>>2)
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	Fn57541(m, D, base.I32_rotl(i(-2), l&6)&ag, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = n + 1
	o = *I(p.Add(a, k[30]))
	if u(o) < 32769 {
		goto f
	}
	F = 4194304
g:
	if u(o) < 16385 {
		goto h
	}
	G = F
i:
	ai = base.I32_div_u_s(G, o)
	if u(E) < u(ai) {
		l = l + 2
		n = E
		goto e
	}
d:
	q = d + 8
	if f<<(uint(y)%32)|f&z<<(uint(A)%32)|(i(u(f)>>(uint(A)%32))&z|i(u(f)>>(uint(y)%32))) != 5 {
		goto j
	}
	Fn54504(m, c+28, q, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	H = 24
	K = 65280
	Fn57541(m, c+r, g<<(uint(H)%32)|g&K<<(uint(r)%32)|(i(u(g)>>(uint(r)%32))&K|i(u(g)>>(uint(H)%32)))+-2, 4, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	L = 2
k:
	Fn54500(m, c+44, q, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	e = *I(p.Add(a, k[30]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u((an-e)&d)), 4, 4)))
	N = 24
	O = 65280
	P = 8
	if u(e) < 32769 {
		goto l
	}
	Q = 4194304
m:
	if u(e) < 16385 {
		goto n
	}
	R = Q
o:
	s = base.I32_div_u_s(R, e)
	ao = base.I32_div_u_s((e+-1)&d+-150, i(u(s<<1+7)>>3)+24)
	S = h<<(uint(N)%32) | h&O<<(uint(P)%32) | (i(u(h)>>(uint(P)%32))&O | i(u(h)>>(uint(N)%32))) + ao*s
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = S + s
	*I(p.Add(a, u(l2))) = S + L
	T = 10
	goto c
f:
	F = 2097152
	goto g
h:
	G = 1048576
	goto i
j:
	Fn54504(m, c+12, q, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	L = 0
	goto k
l:
	Q = 2097152
	goto m
n:
	R = 1048576
	goto o
}
func Fn53619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, X, a5, t, a6, Y, a7, w, a8, Z, a9, b, ba, c, aa, ab i
	var ac, x, ad, bb, y, bc, ae, bd, z, be, af, bf, d, bg, e, ag i
	var ah, ai, A, aj, ak, al, B, bh, am, bi, bj, C, bk, an, bl, D i
	var bm, ao, bn, f, bo, g, ap, aq, ar, E, as, at, bp, bq, au, av i
	var br, aw, bs, ax, ay, bt, F, bu, bv, G, bw, az, bx, H, by, aA i
	var bz, h, bA, k, aB, aC, aD, K, aE, bB, aF, bC, bD, L, bE, aG i
	var bF, N, bG, aH, bH, l, bI, n, aI, aJ, aK, O, aL, aM, P, bJ i
	var aN, bK, bL, Q, bM, aO, bN, R, bO, aP, bP, o, bQ, q, aQ, aR i
	var aS, T, aT, aU, bR, bS, bT, U, bU, aV, bV, V, bW, aW, bX, r i
	var bY, s, aX, aY, aZ, W, a0, a1, a2, bZ, a3, b0 i
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, a8, bc, be, bk, bm, bw, by, bE, bG, bM, bO, bU, bW
	a4 = m.G0
	X = a4 - 128
	m.G0 = X
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	a6 = base.B2i32(t < 0)
	if t < 0 {
		Y = a5
	} else {
		Y = l1
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	a8 = base.B2i32(w < 0)
	if w < 0 {
		Z = a7
	} else {
		Z = l0
	}
	a9 = *I(p.Add(a, v(u(l0))+4))
	if w < 0 {
		b = a9
	} else {
		b = w
	}
	ba = *I(p.Add(a, v(u(l1))+4))
	if t < 0 {
		c = ba
	} else {
		c = t
	}
	if u(b) < u(c) {
		aa = b
	} else {
		aa = c
	}
	ab = Fn9463(m, Y, Z, aa)
	a = m.M
	if ab != 0 {
		x = ab
	} else {
		if c == b {
			x = 0
		} else {
			if u(c) < u(b) {
				ac = -1
			} else {
				ac = 1
			}
			x = ac
		}
	}
	ad = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	bc = base.B2i32(y < 0)
	if y < 0 {
		ae = bb
	} else {
		ae = l2
	}
	bd = *I(p.Add(a, u(l1)))
	z = i(*S(p.Add(a, v(u(l1))+11)))
	be = base.B2i32(z < 0)
	if z < 0 {
		af = bd
	} else {
		af = l1
	}
	bf = *I(p.Add(a, v(u(l1))+4))
	if z < 0 {
		d = bf
	} else {
		d = z
	}
	bg = *I(p.Add(a, v(u(l2))+4))
	if y < 0 {
		e = bg
	} else {
		e = y
	}
	if u(d) < u(e) {
		ag = d
	} else {
		ag = e
	}
	ah = Fn9463(m, ae, af, ag)
	a = m.M
	if ah != 0 {
		A = ah
	} else {
		if e == d {
			A = 0
		} else {
			if u(e) < u(d) {
				ai = -1
			} else {
				ai = 1
			}
			A = ai
		}
	}
	aj = 0
	ak = base.I32_extend8_s(base.B2i32(aj < A) - base.B2i32(A < aj))
	if base.I32_extend8_s(base.B2i32(ad < x)-base.B2i32(x < ad)) < 0 {
		if -1 < ak {
			b7 = *J(p.Add(a, u(l0)))
			b8 = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = b8
			ax = 8
			ay = l0 + ax
			bt = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
			F = l1 + ax
			bu = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
			*I(p.Add(a, u(ay))) = bu
			*J(p.Add(a, u(l1))) = b7
			*I(p.Add(a, u(F))) = bt
			bv = *I(p.Add(a, u(l2)))
			G = i(*S(p.Add(a, v(u(l2))+11)))
			bw = base.B2i32(G < 0)
			if G < 0 {
				az = bv
			} else {
				az = l2
			}
			bx = *I(p.Add(a, u(l1)))
			H = i(*S(p.Add(a, v(u(l1))+11)))
			by = base.B2i32(H < 0)
			if H < 0 {
				aA = bx
			} else {
				aA = l1
			}
			bz = *I(p.Add(a, v(u(l1))+4))
			if H < 0 {
				h = bz
			} else {
				h = H
			}
			bA = *I(p.Add(a, v(u(l2))+4))
			if G < 0 {
				k = bA
			} else {
				k = G
			}
			if u(h) < u(k) {
				aB = h
			} else {
				aB = k
			}
			aC = Fn9463(m, az, aA, aB)
			a = m.M
			if aC != 0 {
				K = aC
			} else {
				if k == h {
					K = 0
				} else {
					if u(k) < u(h) {
						aD = -1
					} else {
						aD = 1
					}
					K = aD
				}
			}
			aE = 0
			if -1 < base.I32_extend8_s(base.B2i32(aE < K)-base.B2i32(K < aE)) {
			} else {
				b9 = *J(p.Add(a, u(l1)))
				ca = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = ca
				bB = *I(p.Add(a, u(F)))
				aF = l2 + 8
				bC = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
				*I(p.Add(a, u(F))) = bC
				*J(p.Add(a, u(l2))) = b9
				*I(p.Add(a, u(aF))) = bB
			}
		} else {
			b5 = *J(p.Add(a, u(l0)))
			b6 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = b6
			au = 8
			av = l0 + au
			br = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
			aw = l2 + au
			bs = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
			*I(p.Add(a, u(av))) = bs
			*J(p.Add(a, u(l2))) = b5
			*I(p.Add(a, u(aw))) = br
		}
	} else {
		if -1 < ak {
		} else {
			b1 = *J(p.Add(a, u(l1)))
			b2 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = b2
			al = 8
			B = l1 + al
			bh = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
			am = l2 + al
			bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
			*I(p.Add(a, u(B))) = bi
			*J(p.Add(a, u(l2))) = b1
			*I(p.Add(a, u(am))) = bh
			bj = *I(p.Add(a, u(l1)))
			C = i(*S(p.Add(a, v(u(l1))+11)))
			bk = base.B2i32(C < 0)
			if C < 0 {
				an = bj
			} else {
				an = l1
			}
			bl = *I(p.Add(a, u(l0)))
			D = i(*S(p.Add(a, v(u(l0))+11)))
			bm = base.B2i32(D < 0)
			if D < 0 {
				ao = bl
			} else {
				ao = l0
			}
			bn = *I(p.Add(a, v(u(l0))+4))
			if D < 0 {
				f = bn
			} else {
				f = D
			}
			bo = *I(p.Add(a, v(u(l1))+4))
			if C < 0 {
				g = bo
			} else {
				g = C
			}
			if u(f) < u(g) {
				ap = f
			} else {
				ap = g
			}
			aq = Fn9463(m, an, ao, ap)
			a = m.M
			if aq != 0 {
				E = aq
			} else {
				if g == f {
					E = 0
				} else {
					if u(g) < u(f) {
						ar = -1
					} else {
						ar = 1
					}
					E = ar
				}
			}
			as = 0
			if -1 < base.I32_extend8_s(base.B2i32(as < E)-base.B2i32(E < as)) {
			} else {
				b3 = *J(p.Add(a, u(l0)))
				b4 = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = b4
				at = l0 + 8
				bp = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
				bq = *I(p.Add(a, u(B)))
				*I(p.Add(a, u(at))) = bq
				*J(p.Add(a, u(l1))) = b3
				*I(p.Add(a, u(B))) = bp
			}
		}
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	bE = base.B2i32(L < 0)
	if L < 0 {
		aG = bD
	} else {
		aG = l3
	}
	bF = *I(p.Add(a, u(l2)))
	N = i(*S(p.Add(a, v(u(l2))+11)))
	bG = base.B2i32(N < 0)
	if N < 0 {
		aH = bF
	} else {
		aH = l2
	}
	bH = *I(p.Add(a, v(u(l2))+4))
	if N < 0 {
		l = bH
	} else {
		l = N
	}
	bI = *I(p.Add(a, v(u(l3))+4))
	if L < 0 {
		n = bI
	} else {
		n = L
	}
	if u(l) < u(n) {
		aI = l
	} else {
		aI = n
	}
	aJ = Fn9463(m, aG, aH, aI)
	a = m.M
	if aJ != 0 {
		O = aJ
	} else {
		if n == l {
			O = 0
		} else {
			if u(n) < u(l) {
				aK = -1
			} else {
				aK = 1
			}
			O = aK
		}
	}
	aL = 0
	if -1 < base.I32_extend8_s(base.B2i32(aL < O)-base.B2i32(O < aL)) {
	} else {
		cb = *J(p.Add(a, u(l2)))
		cc = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = cc
		aM = 8
		P = l2 + aM
		bJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		aN = l3 + aM
		bK = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
		*I(p.Add(a, u(P))) = bK
		*J(p.Add(a, u(l3))) = cb
		*I(p.Add(a, u(aN))) = bJ
		bL = *I(p.Add(a, u(l2)))
		Q = i(*S(p.Add(a, v(u(l2))+11)))
		bM = base.B2i32(Q < 0)
		if Q < 0 {
			aO = bL
		} else {
			aO = l2
		}
		bN = *I(p.Add(a, u(l1)))
		R = i(*S(p.Add(a, v(u(l1))+11)))
		bO = base.B2i32(R < 0)
		if R < 0 {
			aP = bN
		} else {
			aP = l1
		}
		bP = *I(p.Add(a, v(u(l1))+4))
		if R < 0 {
			o = bP
		} else {
			o = R
		}
		bQ = *I(p.Add(a, v(u(l2))+4))
		if Q < 0 {
			q = bQ
		} else {
			q = Q
		}
		if u(o) < u(q) {
			aQ = o
		} else {
			aQ = q
		}
		aR = Fn9463(m, aO, aP, aQ)
		a = m.M
		if aR != 0 {
			T = aR
		} else {
			if q == o {
				T = 0
			} else {
				if u(q) < u(o) {
					aS = -1
				} else {
					aS = 1
				}
				T = aS
			}
		}
		aT = 0
		if -1 < base.I32_extend8_s(base.B2i32(aT < T)-base.B2i32(T < aT)) {
		} else {
			cd = *J(p.Add(a, u(l1)))
			ce = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = ce
			aU = l1 + 8
			bR = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
			bS = *I(p.Add(a, u(P)))
			*I(p.Add(a, u(aU))) = bS
			*J(p.Add(a, u(l2))) = cd
			*I(p.Add(a, u(P))) = bR
			bT = *I(p.Add(a, u(l1)))
			U = i(*S(p.Add(a, v(u(l1))+11)))
			bU = base.B2i32(U < 0)
			if U < 0 {
				aV = bT
			} else {
				aV = l1
			}
			bV = *I(p.Add(a, u(l0)))
			V = i(*S(p.Add(a, v(u(l0))+11)))
			bW = base.B2i32(V < 0)
			if V < 0 {
				aW = bV
			} else {
				aW = l0
			}
			bX = *I(p.Add(a, v(u(l0))+4))
			if V < 0 {
				r = bX
			} else {
				r = V
			}
			bY = *I(p.Add(a, v(u(l1))+4))
			if U < 0 {
				s = bY
			} else {
				s = U
			}
			if u(r) < u(s) {
				aX = r
			} else {
				aX = s
			}
			aY = Fn9463(m, aV, aW, aX)
			a = m.M
			if aY != 0 {
				W = aY
			} else {
				if s == r {
					W = 0
				} else {
					if u(s) < u(r) {
						aZ = -1
					} else {
						aZ = 1
					}
					W = aZ
				}
			}
			a0 = 0
			if -1 < base.I32_extend8_s(base.B2i32(a0 < W)-base.B2i32(W < a0)) {
			} else {
				cf = *J(p.Add(a, u(l0)))
				cg = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = cg
				a1 = 8
				a2 = l0 + a1
				bZ = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
				a3 = l1 + a1
				b0 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
				*I(p.Add(a, u(a2))) = b0
				*J(p.Add(a, u(l1))) = cf
				*I(p.Add(a, u(a3))) = bZ
			}
		}
	}
	m.G0 = X + 128
	return
}
func Fn53773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, k, l, n, o, q, r, s, t, w, x, c, y i
	var z, A, e, B, C, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, U, V, W j
	var X, Y, Z, aa, ab, ac, ad, ae d
	_, _, _, _, _, _ = r, w, F, H, L, Q
	f = m.G0
	b = f - 192
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+172)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b+164)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = S
	*I(p.Add(a, v(u(b))+144)) = g
	r = Fn9386(m, l1, 1556347, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	T = *J(p.Add(a, v(u(l0))+44))
	U = *J(p.Add(a, v(u(l0))+52))
	t = *I(p.Add(a, v(u(l0))+60))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	ab = *D(p.Add(a, v(u(l0))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = ab
	*D(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = aa
	*D(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = Z
	*D(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = U
	*J(p.Add(a, v(u(b))+80)) = T
	*D(p.Add(a, v(u(b))+88)) = X
	w = Fn9386(m, l1, 1560713, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+80))
	if c == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	e = 1000
	B = base.I32_div_u_s(A*e, c)
	*I(p.Add(a, v(u(b))+72)) = B
	C = base.I32_div_u_s(z*e, c)
	*I(p.Add(a, v(u(b))+68)) = C
	E = base.I32_div_u_s(y*e, c)
	*I(p.Add(a, v(u(b))+64)) = e - E
	F = Fn9386(m, l1, 9326402, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	ae = *D(p.Add(a, v(u(l0))+144))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = ae
	*D(p.Add(a, v(u(b))+40)) = ad
	*D(p.Add(a, v(u(b))+32)) = ac
	L = Fn9386(m, l1, 1561045, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+8))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8)))
	P = *I(p.Add(a, v(u(l0))+168))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = W
	*I(p.Add(a, v(u(b))+4)) = P
	*J(p.Add(a, v(u(b))+8)) = V
	*I(p.Add(a, u(b))) = O
	Q = Fn9386(m, l1, 1573346, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 192
		return
	}
a:
	return
c:
	H = Fn9391(m, 1558329, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn53956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, z, b, A, C, n, D, E, F, G, J, K, L, N i
	var O, P, Q, o, c, R, S, T, U, V, q, W, X, Y, Z, aa i
	var ab, ac, r, ad, ae, s, af, ag, ah, ai, aj, ak, al, am, an, t i
	var d, ao, ap, aq, ar, as, w, at, au, av, x, aw, ax, ay, e, az i
	var aA, aB, f, aC, aD, aE, g, aF, aG, aH, h, aI, aJ, aK, y, aL i
	var aM i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A, D, F, K, R, X, ag, ai, ao, au, aw, az, aC, aF, aI, aL
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = 47
	l = Fn9470(m, j, k)
	a = m.M
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if z == k {
		goto b
	}
	b = 0
c:
	A = Fn9415(m, 44, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	n = j
e:
	if l3 == 0 {
		goto f
	}
	D = Fn9391(m, 1555617, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = Fn9391(m, 1529653, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn52822(m, l0, l1, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9391(m, 1476776, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn52822(m, l0, l1, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*H(p.Add(a, v(u(l2))+8)))
	if Q&1022 == 0 {
		goto g
	}
	o = 1
	c = 4
h:
	R = Fn9391(m, 1553880, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l2))+24))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+c)), 0, 4)))
	Fn52822(m, l0, l1, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = o + 1
	W = i(*H(p.Add(a, v(u(l2))+8)))
	if u(q) < u(W&1023) {
		o = q
		c = c + 4
		goto h
	}
g:
	X = Fn9391(m, 1529924, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l2))+16))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	ab = Fn53882(m, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l2))+28))
	if ab == 0 {
		s = r
		goto i
	}
	ad = Fn53883(m, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = ad
i:
	Fn59010(m, l0, l1, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9415(m, 32, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9415(m, 40, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	Fn52822(m, l0, l1, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*H(p.Add(a, v(u(l2))+8)))
	if an&1022 == 0 {
		goto j
	}
	t = 1
	d = 4
k:
	ao = Fn9391(m, 1553880, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l2))+40))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+d)), 0, 4)))
	Fn52822(m, l0, l1, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = t + 1
	at = i(*H(p.Add(a, v(u(l2))+8)))
	if u(w) < u(at&1023) {
		t = w
		d = d + 4
		goto k
	}
j:
	au = Fn9415(m, 41, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = i(*H(p.Add(a, v(u(l2))+8)))
	if x&1024 == 0 {
		e = x
		goto l
	}
	aw = Fn9391(m, 949034, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*H(p.Add(a, v(u(l2))+8)))
	e = ay
l:
	if e&2048 == 0 {
		f = e
		goto m
	}
	az = Fn9391(m, 877476, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = i(*H(p.Add(a, v(u(l2))+8)))
	f = aB
m:
	if f&19456 != 0 {
		g = f
		goto n
	}
	aC = Fn9391(m, 786258, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = i(*H(p.Add(a, v(u(l2))+8)))
	g = aE
n:
	if g&4096 == 0 {
		h = g
		goto o
	}
	aF = Fn9391(m, 949053, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = i(*H(p.Add(a, v(u(l2))+8)))
	h = aH
o:
	if h&8192 == 0 {
		y = h
		goto p
	}
	aI = Fn9391(m, 877496, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = i(*H(p.Add(a, v(u(l2))+8)))
	y = aK
p:
	if y&45056 != 0 {
		goto q
	}
	aL = Fn9391(m, 786278, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
q:
	return
b:
	b = l
	goto c
a:
	return
d:
	n = b + 1
	goto e
}
func Fn54081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, P, c, t, w, Q, R, x, S, y, z, T, V, W, o, X i
	var A, q, Y, Z, aa, ab, ac, ad, C, ae, af, ag, D, ah, r, ai i
	var aj, ak, al, E, am, d, s, g, F, G, an, ao, ap, K, L, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, N, l, aC, aD i
	var n, O, aE, aF, f, aG j
	_, _, _, _, _, _ = Q, T, an, aq, aA, aC
	e = 0
	n = 0
	P = m.G0
	c = P - 1152
	m.G0 = c
	t = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = e
	w = c + 36
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = e
	*J(p.Add(a, v(u(c))+548)) = n
	*I(p.Add(a, v(u(c))+20)) = w
	Q = 28
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	x = 1
	S = R + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(S))
	y = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = e
	z = c + 580
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = e
	*J(p.Add(a, v(u(c))+1092)) = n
	*I(p.Add(a, v(u(c))+564)) = z
	T = 572
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	W = V + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(W))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = e
	*B(p.Add(a, v(u(c))+1106)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = e
	*I(p.Add(a, v(u(c))+12)) = e
	o = 0
	Fn54887(m, o, o, c+12, o, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+12))
	if A != -1 {
		goto e
	}
	l = 11
b:
	aC = Fn53157(m, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	m.G0 = c + 1152
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aw != 0 {
		goto g
	}
	N = 11
h:
	l = N
	goto b
a:
	az = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn53157(m, c+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
c:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = A
	q = *I(p.Add(a, v(u(l1))+4))
	Y = *I(p.Add(a, v(u(l1))+8))
	if q != Y {
		goto i
	}
	Fn58989(m, 1464702, 340603, 178)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	ab = Fn57587(m, aa, c+7, c+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		l = 100
		goto b
	}
	ad = i(*B(p.Add(a, v(u(c))+7)))
	if ad != 0 {
		l = 42
		goto b
	}
	C = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18411668, 4)))
	af = *I(p.Add(a, v(u(c))+12))
	ag = *I(p.Add(a, v(u(q))+56))
	D = Fn57175(m, ae, l0, C, af, ag, C, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if D != 10 {
		l = D
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.B2i32(O == 0) == 0 {
		goto j
	}
	r = 7
k:
	ai = *I(p.Add(a, v(u(c))+12))
	aj = *I(p.Add(a, v(u(l1))+16))
	ak = *I(p.Add(a, v(u(q))+56))
	al = *I(p.Add(a, v(u(l1))+28))
	E = Fn53469(m, ai, aj, ak, al, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 10 {
		l = E
		goto b
	}
	d = c + 16
	s = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	F = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	G = c + 580
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(F))) = G
	an = 556
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ap = ao + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ap))
	*J(p.Add(a, u(d))) = f
	K = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	L = c + 36
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	aq = 12
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	as = ar + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(as))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	at = i(*B(p.Add(a, v(u(l1))+29)))
	if at&16 == 0 {
		goto l
	}
	Fn58989(m, 1463154, 518973, 163)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
j:
	aE = j(*U(p.Add(a, k[30])))
	aF = base.I64_div_u_s(O, aE)
	r = base.I32_wrap_i64(aF)
	goto k
l:
	av = *I(p.Add(a, v(u(c))+12))
	aw = Fn53285(m, av, r, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
g:
	N = 10
	goto h
}
func Fn54129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, A, aI, f, bv, bw, s, bx, n, by, W, bz, X, bA, Y, aJ i
	var bB, al, o, g, aK, C, Z, aL, bC, D, aM, E, bD, F, aN, aO i
	var G, bE, H, aP, aQ, aR, J, bF, aS, k, b, c, bG, aa, am, bH i
	var aT, aU, aV, an, ao, ab, t, w, ac, aW, bI, aX, x, ap, aq, ar i
	var aY, aZ, a0, a1, a2, as, a3, a4, a5, a6, K, bJ, bK, bL, bM, bN i
	var ad, a7, bO, L, bP, q, bQ, ae, bR, af, bS, ag, at, au, r, h i
	var a8, N, ah, a9, bT, O, ba, P, bU, Q, bb, bc, R, bV, T, bd i
	var be, bf, U, bW, bg, l, d, e, bX, ai, av, bY, bh, bi, bj, aw i
	var ax, aj, y, z, ak, bk, bZ, bl, V, ay, az, aA, bm, bn, bo, bp i
	var bq, aB, br, bs, aC, bt, aD, b0, b1, aE, aF, b2, b3, aG, aH i
	var b4 j
	_, _, _, _ = bx, bz, bP, bR
	bu = m.G0
	A = bu - 32
	m.G0 = A
	if l1 != 0 {
		goto q
	}
	aI = 11153801
r:
	f = Fn9646(m, A+20, aI)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto h
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	bx = base.B2i32(s < 0)
	if s < 0 {
		goto s
	}
	n = s
t:
	if n != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	aE = s
	aF = 1
i:
	if -1 < base.I32_extend8_s(aE) {
		goto v
	}
	b2 = *I(p.Add(a, u(f)))
	b3 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
v:
	m.G0 = A + 32
	return aF
u:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	bz = base.B2i32(W < 0)
	if W < 0 {
		goto w
	}
	X = W
x:
	if X < n {
		goto e
	}
	bA = *I(p.Add(a, u(l0)))
	if W < 0 {
		goto y
	}
	Y = l0
z:
	aJ = Y + X
	bB = *I(p.Add(a, u(f)))
	if s < 0 {
		goto A
	}
	al = f
B:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	g = Y
	aK = X
C:
	C = aK - n
	Z = C + 1
	aL = 0
	if g&3 == aL {
		goto j
	}
	if Z == 0 {
		goto j
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bC != o&255 {
		goto D
	}
	t = g
	w = Z
c:
	ac = t
	aW = w
E:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if bI != o&255 {
		goto F
	}
	x = ac
G:
	if x == 0 {
		goto e
	}
	ap = 0
	if n == ap {
		as = ap
		goto k
	}
	aq = x
	ar = al
	aY = n
H:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if aZ != a0 {
		goto I
	}
	a1 = 1
	a2 = aY + -1
	if a2 != 0 {
		aq = aq + a1
		ar = ar + a1
		aY = a2
		goto H
	}
	as = ap
k:
	if as == 0 {
		goto J
	}
	a3 = x + 1
	a4 = aJ - a3
	if n <= a4 {
		g = a3
		aK = a4
		goto C
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
K:
	if l1 != 0 {
		goto L
	}
	a6 = 11153810
M:
	K = Fn9646(m, A+8, a6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto N
	}
	ad = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	bP = base.B2i32(L < ad)
	if L < ad {
		goto O
	}
	q = L
P:
	if q == 0 {
		aD = ad
		goto Q
	}
	bQ = *I(p.Add(a, u(l0)))
	ae = i(*S(p.Add(a, v(u(l0))+11)))
	bR = base.B2i32(ae < 0)
	if ae < 0 {
		goto R
	}
	af = l0
S:
	bS = *I(p.Add(a, v(u(l0))+4))
	if ae < 0 {
		goto T
	}
	ag = ae
U:
	at = af + ag
	if ag < q {
		goto l
	}
	if L < ad {
		goto V
	}
	au = K
W:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	h = af
	a8 = ag
X:
	N = a8 - q
	ah = N + 1
	a9 = 0
	if h&3 == a9 {
		goto m
	}
	if ah == 0 {
		goto m
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if bT != r&255 {
		goto Y
	}
	y = h
	z = ah
d:
	ak = y
	bk = z
Z:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if bZ != r&255 {
		goto aa
	}
	V = ak
ab:
	if V == 0 {
		goto l
	}
	ay = 0
	if q == ay {
		aB = ay
		goto n
	}
	az = V
	aA = au
	bm = q
ac:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if bn != bo {
		goto ad
	}
	bp = 1
	bq = bm + -1
	if bq != 0 {
		az = az + bp
		aA = aA + bp
		bm = bq
		goto ac
	}
	aB = ay
n:
	if aB == 0 {
		aC = V
		goto ae
	}
	br = V + 1
	bs = at - br
	if q <= bs {
		h = br
		a8 = bs
		goto X
	}
l:
	aC = at
ae:
	if aC == at {
		goto af
	}
	bt = aC - af
ag:
	aD = bt
Q:
	*I(p.Add(a, u(l2))) = aD
	if -1 < L {
		goto ah
	}
	b0 = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, a7, b0&2147483647)
	a = m.M
ah:
	b1 = i(*B(p.Add(a, v(u(f))+11)))
	aE = b1
	aF = base.B2i32(aD != -1)
	goto i
q:
	aI = 11153805
	goto r
h:
	return 0
s:
	n = bw
	goto t
ai:
	a5 = x - Y
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = a5
	if a5 != -1 {
		aE = s
		aF = 1
		goto i
	}
	goto K
w:
	X = by
	goto x
y:
	Y = bA
	goto z
A:
	al = bB
	goto B
J:
	if x != aJ {
		goto ai
	}
	goto e
f:
	x = 0
	goto G
a:
	if k == 0 {
		goto f
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if bG == o&255 {
		ao = b
		ab = c
		goto o
	}
	if u(c) < 4 {
		ao = b
		ab = c
		goto o
	}
	aa = b
	am = c
aj:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aT = bH ^ o&255*16843009
	aU = -2139062144
	if (16843008-aT|aT)&aU != aU {
		t = aa
		w = am
		goto c
	}
	aV = aa + 4
	an = am + -4
	if 3 < u(an) {
		aa = aV
		am = an
		goto aj
	}
	ao = aV
	ab = an
o:
	if ab == 0 {
		goto f
	}
	t = ao
	w = ab
	goto c
j:
	k = base.B2i32(Z != aL)
	b = g
	c = Z
	goto a
D:
	aG = 0
	D = C + aG
	aM = base.B2i32(D != aG)
	E = g + 1
	if E&3 == aG {
		k = aM
		b = E
		c = D
		goto a
	}
	if D == 0 {
		k = aM
		b = E
		c = D
		goto a
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bD == o&255 {
		t = E
		w = D
		goto c
	}
	F = C + -1
	aN = 0
	aO = base.B2i32(F != aN)
	G = g + 2
	if G&3 == aN {
		k = aO
		b = G
		c = F
		goto a
	}
	if F == 0 {
		k = aO
		b = G
		c = F
		goto a
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if bE == o&255 {
		t = G
		w = F
		goto c
	}
	H = C + -2
	aP = 0
	aQ = base.B2i32(H != aP)
	aR = 3
	J = g + aR
	if J&aR == aP {
		k = aQ
		b = J
		c = H
		goto a
	}
	if H == 0 {
		k = aQ
		b = J
		c = H
		goto a
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if bF == o&255 {
		t = J
		w = H
		goto c
	}
	aS = C + -3
	k = base.B2i32(aS != 0)
	b = g + 4
	c = aS
	goto a
F:
	aX = aW + -1
	if aX != 0 {
		ac = ac + 1
		aW = aX
		goto E
	}
	goto f
I:
	as = aZ - a0
	goto k
N:
	bK = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bL {
		goto ak
	}
	bM = *I(p.Add(a, u(f)))
	bN = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto h
L:
	a6 = 11153814
	goto M
O:
	q = bO
	goto P
R:
	af = bQ
	goto S
T:
	ag = bS
	goto U
V:
	au = a7
	goto W
g:
	V = 0
	goto ab
b:
	if l == 0 {
		goto g
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bX == r&255 {
		ax = d
		aj = e
		goto p
	}
	if u(e) < 4 {
		ax = d
		aj = e
		goto p
	}
	ai = d
	av = e
al:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bh = bY ^ r&255*16843009
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		y = ai
		z = av
		goto d
	}
	bj = ai + 4
	aw = av + -4
	if 3 < u(aw) {
		ai = bj
		av = aw
		goto al
	}
	ax = bj
	aj = aw
p:
	if aj == 0 {
		goto g
	}
	y = ax
	z = aj
	goto d
m:
	l = base.B2i32(ah != a9)
	d = h
	e = ah
	goto b
Y:
	aH = 0
	O = N + aH
	ba = base.B2i32(O != aH)
	P = h + 1
	if P&3 == aH {
		l = ba
		d = P
		e = O
		goto b
	}
	if O == 0 {
		l = ba
		d = P
		e = O
		goto b
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if bU == r&255 {
		y = P
		z = O
		goto d
	}
	Q = N + -1
	bb = 0
	bc = base.B2i32(Q != bb)
	R = h + 2
	if R&3 == bb {
		l = bc
		d = R
		e = Q
		goto b
	}
	if Q == 0 {
		l = bc
		d = R
		e = Q
		goto b
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bV == r&255 {
		y = R
		z = Q
		goto d
	}
	T = N + -2
	bd = 0
	be = base.B2i32(T != bd)
	bf = 3
	U = h + bf
	if U&bf == bd {
		l = be
		d = U
		e = T
		goto b
	}
	if T == 0 {
		l = be
		d = U
		e = T
		goto b
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if bW == r&255 {
		y = U
		z = T
		goto d
	}
	bg = N + -3
	l = base.B2i32(bg != 0)
	d = h + 4
	e = bg
	goto b
aa:
	bl = bk + -1
	if bl != 0 {
		ak = ak + 1
		bk = bl
		goto Z
	}
	goto g
ad:
	aB = bn - bo
	goto n
af:
	bt = -1
	goto ag
}
func Fn54461(m *base.Module, l0 int32) {
	a := m.M
	var ac, c, ad, ae, z, r, af, q, A, ag, C, D, E, F, ah, G i
	var s, K, ai, L, k, N, aj, ak, O, al, P, Q, am, an, ao, d i
	var t, l, R, S, ap, aq, ar, T, V, as, at, au, W, av, X, aw i
	var w, ax, ay, az, aA, aB, e, x, n, Y, Z, aC, aD, aE, aa, ab i
	var aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO i
	var o, f, aP, aQ, g, aR, aS j
	_, _, _, _, _, _, _ = aj, am, ap, as, aC, aF, aN
	ac = m.G0
	c = ac - 1184
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	z = *I(p.Add(a, v(u(l0))+24))
	r = Fn53429(m, ae, z, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	q = c + 1168
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1174)), 0, 1))))
	C = i(u(A)>>6) & 15
	if C != 0 {
		goto d
	}
	D = 16384
e:
	E = D & 130560
	F = ag<<16&-131072 | E
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = i(u(A)>>1) & 15
	if G != 0 {
		goto f
	}
	s = F & 16645632
	K = E
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 2))) = h(s)
	ai = i(u(s) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1174)), 0, 1))) = b(ai)
	*I(p.Add(a, u(q))) = K | ah&-131072
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = ad
	*I(p.Add(a, v(u(c))+1160)) = z
	L = c + 32
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = o
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = k
	N = c + 44
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, v(u(c))+24)) = o
	*I(p.Add(a, v(u(c))+564)) = k
	*J(p.Add(a, v(u(c))+556)) = o
	*I(p.Add(a, v(u(c))+28)) = N
	aj = 36
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	O = 1
	al = ak + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(al))
	P = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = k
	Q = c + 588
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, v(u(c))+568)) = o
	*I(p.Add(a, v(u(c))+1108)) = k
	*J(p.Add(a, v(u(c))+1100)) = o
	*I(p.Add(a, v(u(c))+572)) = Q
	am = 580
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	ao = an + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(ao))
	*I(p.Add(a, v(u(c))+1116)) = k
	*B(p.Add(a, v(u(c))+1114)) = b(k)
	*I(p.Add(a, v(u(c))+1128)) = k
	d = c + 24
	t = 1
	l = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	R = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = f
	S = c + 588
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = l
	*I(p.Add(a, u(R))) = S
	ap = 556
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ar = aq + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ar))
	*J(p.Add(a, u(d))) = f
	T = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = l
	V = c + 44
	*I(p.Add(a, v(u(d))+4)) = V
	*I(p.Add(a, u(T))) = V
	as = 12
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	au = at + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(au))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 1092
	*I(p.Add(a, v(u(c))+1176)) = 507366
	aP = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+16)) = aP
	W = r + 128
	Fn58611(m, W, 0, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	X = Fn53755(m, c+24, 8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 128
	*I(p.Add(a, v(u(c))+1180)) = 1094
	*I(p.Add(a, v(u(c))+1176)) = 507366
	aQ = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+8)) = aQ
	w = 0
	ax = Fn53750(m, c+1160, q, 2, w, w, c+8, c+24, w)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 184, 4)))
	Fn57542(m, az+56, -1, c+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn57561(m, c+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = c + 24
	x = 1
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = g
	Y = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(e))+1084)) = n
	*J(p.Add(a, v(u(e))+1076)) = g
	Z = c + 588
	*I(p.Add(a, v(u(e))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = n
	*I(p.Add(a, u(Y))) = Z
	aC = 556
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	aE = aD + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(aE))
	*J(p.Add(a, u(e))) = g
	aa = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = g
	*I(p.Add(a, v(u(e))+540)) = n
	*J(p.Add(a, v(u(e))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = n
	ab = c + 44
	*I(p.Add(a, v(u(e))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	aF = 12
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	aH = aG + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(aH))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = g
	*H(p.Add(a, v(u(e))+1088)) = h(n)
	*B(p.Add(a, v(u(e))+1090)) = b(n)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*I(p.Add(a, v(u(c))+1180)) = 1108
	*I(p.Add(a, v(u(c))+1176)) = 507366
	aR = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, u(c))) = aR
	y = 0
	aI = Fn53750(m, c+1160, q, 2, y, y, c, c+24, y)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn54459(m, aI, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn58989(m, 0, 515924, 275)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 1184
	return
b:
	return
d:
	D = i(512) << (uint(C) % 32)
	goto e
f:
	s = F | 131072
	K = i(512) << (uint(G) % 32) & 130048
	goto g
a:
	aM = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = Fn53157(m, c+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto b
}
func Fn54581(m *base.Module) int32 {
	var l u
	a := m.M
	var E, c, F, r, e, s, t, G, K, L, N, O, P, Q, R, S i
	var T, V, w, W, X, Y, n, f, b, Z, x, aa, ab, o, y, g i
	var ac, d, ad, ae, q, z, A, B, af, ag, C, ah i
	var D j
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18407724, 4)))
	r = 1
	e = r
e:
	if u(e) < u(i(u(F)>>(uint(r)%32))) {
		e = e << 1
		goto e
	}
	s = 2
	if u(s) < u(e) {
		goto f
	}
	t = s
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t
	G = 0
	K = *I(p.Add(a, k[31]))
	if K == G {
		goto h
	}
	Fn58989(m, 203561, 507107, 2323)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = e
	goto g
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = Fn54578(m, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	*I(p.Add(a, k[31])) = N
	Q = *I(p.Add(a, k[32]))
	if Q == P {
		goto i
	}
	Fn58989(m, 203488, 507107, 2332)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	S = Fn54578(m, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 0
	*I(p.Add(a, k[32])) = S
	w = *I(p.Add(a, k[33]))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18407768, 4)))
	X = *I(p.Add(a, k[34]))
	Y = *I(p.Add(a, k[35]))
	n = i(u(W-X) >> 2)
	f = V
j:
	if u(w) <= u(f) {
		goto k
	}
	b = Fn9055(m, 176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	x = Fn9036(m, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
k:
	m.G0 = c + 16
	return 10
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 8192
	*I(p.Add(a, v(u(b))+4)) = Y
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = o
	*H(p.Add(a, v(u(b))+32)) = h(n)
	*I(p.Add(a, u(b))) = 11155732
	D = base.I64_extend_i32_u(f << 13)
	*J(p.Add(a, v(u(b))+16)) = D
	*J(p.Add(a, v(u(b))+24)) = D + 8192
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(172), 4))), u(o))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = o
	*I(p.Add(a, v(u(c))+8)) = b
	if u(f) < u(i(u(w)>>1)) {
		goto m
	}
	y = 18407720
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
o:
	l++
	if l&8191 == 0 {
		base.SpinRelax()
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(136), 4)))))
	d = ac
p:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	q = ad + ae&d<<3
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if z != d {
		goto q
	}
	A = d + 1
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(136), 4))), base.Ui32(d), base.Ui32(A)))
	if B == d {
		goto r
	}
	d = B
	goto p
c:
	return 0
m:
	y = 18407716
	goto n
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(A))
	Fn54579(m, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 1
	n = n + C
	f = f + C
	goto j
d:
	Fn58989(m, 116002, 507107, 2366)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	if d <= z {
		goto o
	}
	goto d
	goto d
}
func Fn55000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, l, C, D, E, F, G, H, d, K, n i
	var L, g, N, O, P, Q, R, S, T, W, X, o, Y, Z, aa, ab i
	var ac, ad, ae, af, q, r, s, h, ag, ah, t, e, ai, f, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, c i
	var ay, az, aA, aB, aC, aD j
	_, _, _, _, _, _, _, _, _ = G, T, ac, aj, al, an, ar, au, aw
	w = m.G0
	b = w - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 235
	*I(p.Add(a, v(u(b))+8)) = 340505
	ay = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ay
	Fn52839(m, l0+72, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = 0
	}
d:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	n = l0 + 32
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	g = Fn55001(m, K, l0+4, n, l0+40, L, d, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(O))
	P = base.AtomicLoad32_8u(m, l0, i(100))
	if P != 1 {
		c = g
		goto b
	}
	Q = 0
	base.AtomicStore32_8(m, l0, i(100), Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = W + 1
	c = g
b:
	m.G0 = b + 160
	return c
a:
	return 0
e:
	d = 1
	goto d
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if z != 0 {
		d = 0
		goto d
	}
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(A))
	l = 3802
	C = base.AtomicLoad32_8u(m, l0, i(100))
	if C != 1 {
		c = l
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, l0, i(100), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = H + 1
	c = l
	goto b
g:
	if d != 0 {
		goto h
	}
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(l0))+16)) = az
h:
	if l2 == 0 {
		goto i
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = aA
i:
	X = *I(p.Add(a, u(l0)))
	if X == 1 {
		goto j
	}
	*I(p.Add(a, u(l0))) = 1
j:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(o))
	Y = base.AtomicLoad32_8u(m, l0, i(100))
	if Y != 1 {
		goto k
	}
	Z = 0
	base.AtomicStore32_8(m, l0, i(100), Z)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = ad + 1
k:
	ae = i(*B(p.Add(a, v(u(l0))+8)))
	if ae != 0 {
		c = o
		goto b
	}
	Fn53979(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = *I(p.Add(a, k[37]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == s {
		goto l
	}
	h = r
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn53388(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = h + 4
	if t != s {
		h = t
		goto m
	}
l:
	e = Fn52838(m, b+8, 3, 11845)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	f = e + 4
	aj = Fn9639(m, f, 1549699, 36)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	al = Fn8127(m, f, aB)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = Fn9639(m, f, 1549736, 19)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	aC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aq, i(2856), 8)))))
	ar = Fn8127(m, f, aC)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	aw = Fn59015(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = ap
	goto b
c:
	at = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn59015(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
}
func Fn55483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, n, o, q, r, d, h, s, t, k, w, x, y i
	var z, A, l, C, D, E, F, G, H, K, L, N i
	var O, P, Q j
	_, _ = F, L
	e = 0
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = e
	f = 9687676
	*I(p.Add(a, v(u(l0))+108)) = f
	g = *I(p.Add(a, base.MemoryEA(m, 4, 9687684, 4)))
	*I(p.Add(a, u(l0))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 8, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = o
	*I(p.Add(a, v(u(l0))+4)) = e
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	d = l0 + r
	h = l0 + 8
	Fn8070(m, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(t)
	*J(p.Add(a, v(u(d))+72)) = -4294967296
	*I(p.Add(a, v(u(l0))+108)) = f
	*I(p.Add(a, u(l0))) = 9687656
	k = Fn8157(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn8152(m, k, l1, l2|8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto d
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	l = l0 + A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Fn8069(m, l, C|4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
d:
	return l0
b:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn8075(m, l0+108)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
e:
	return 0
a:
	H = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
c:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = Fn8158(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn55535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, L, c, x, g, y, h, e, k, N, O, P, z, A, C, l i
	var f, D, Q, q, r, R, E, S, n, s, F, T, U, V, G, t i
	var W, X, Y, H, Z, aa, ab, ac, J, ad, ae, af, ag, o, ah, ai i
	var aj, ak, al, am, an, ao, K, ap, d i
	var aq, ar j
	_, _, _ = ai, al, an
	w = 0
	L = m.G0
	c = L - 192
	m.G0 = c
	x = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	g = w
	y = 1
	h = w
	e = x
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+h<<2)), 0, 4)))
	if k == 0 {
		goto e
	}
	N = Fn55460(m, k, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l1 != 1 {
		l = g
		f = e
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	z = base.B2i32(N != 0) | base.B2i32(P == 3)
	if z != 0 {
		goto g
	}
	A = g
h:
	if z != 0 {
		goto i
	}
	C = e
j:
	l = A
	f = C
f:
	D = 1
	if y&D != 0 {
		g = l
		y = 0
		h = D
		e = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = f
	Q = *I(p.Add(a, u(l2)))
	if Q == 2 {
		n = l
		s = f
		goto c
	}
	q = l
	r = f
k:
	if l1 != 1 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if R == 1 {
		n = q
		s = r
		goto c
	}
l:
	E = 0
	if l1 != 2 {
		d = E
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if S != 1 {
		d = E
		goto b
	}
	n = q
	s = r
c:
	if n != 0 {
		goto m
	}
	*I(p.Add(a, u(c))) = 1
	F = 3634
	Fn52178(m, F, 0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = F
b:
	m.G0 = c + 192
	return d
e:
	*I(p.Add(a, u(l2))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = e
	q = g
	r = e
	goto k
a:
	return 0
g:
	A = k
	goto h
i:
	C = h
	goto j
m:
	*I(p.Add(a, u(l2))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 4
	U = 0
	*B(p.Add(a, v(u(c))+187)) = b(U)
	*I(p.Add(a, v(u(c))+44)) = 11163208
	*I(p.Add(a, v(u(c))+40)) = 23449
	*I(p.Add(a, v(u(c))+32)) = l0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	*I(p.Add(a, v(u(c))+36)) = c + 188
	G = 32
	t = Fn55003(m, 100, 5, 1, c+G, V+G, c+187)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto n
	}
	ac = *I(p.Add(a, v(u(c))+44))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if J == 0 {
		goto o
	}
	ad = *I(p.Add(a, v(u(c))+32))
	m.T0[J].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
o:
	if t != 0 {
		d = t
		goto b
	}
	ag = i(*B(p.Add(a, v(u(c))+187)))
	if ag&1 == 0 {
		d = t
		goto b
	}
	o = Fn52838(m, c+32, 3, 11975)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	ai = Fn9639(m, o+4, 57608, 37)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	an = Fn59015(m, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 549950
	K = 1815
	Fn52178(m, K, 0, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = K
	goto b
n:
	X = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if H == 0 {
		goto r
	}
	Z = *I(p.Add(a, v(u(c))+32))
	m.T0[H].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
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
q:
	ak = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn59015(m, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
}
func Fn55608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, f, F, x, ac, ad, b, ae, y, l, G, af, z, n, ag, c i
	var ah, A, o, H, ai, B, q, aj, ak, d, al, C, r, K, am, D i
	var s, e, an, E, t, L i
	var ao, ap, N, aq, ar, g, O, as, P, at, Q, au, av, aw, R, ax j
	var ay, h, S, az, T, aA, V, aB, aC, aD, W, aE, aF, k, X, aG j
	var Y, aH, Z, aI, aJ, aK, aa, aL, aM, w j
	ab = m.G0
	f = ab - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = F
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = x
	switch F + -2 {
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
	m.G0 = f + 16
	return
m:
	e = l0 + 376
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	switch an + -1 {
	case 0:
		t = 2
		goto b
	case 1:
		goto n
	default:
	}
o:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = L
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = L
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4))) = x
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 0
	Fn55609(m, l0+312, aj, f+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto i
	}
	d = l0 + 376
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	switch al + -1 {
	case 0:
		r = 2
		goto c
	case 1:
		goto p
	default:
	}
q:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = K
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = K
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	aG = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	Y = X & (k - aG)
	*J(p.Add(a, v(u(l0))+400)) = X - Y
	*J(p.Add(a, v(u(l0))+376)) = j(v(Y) >> 20)
	am = *I(p.Add(a, v(u(d))+40))
	switch am + -1 {
	case 0:
		s = 2
		goto d
	case 1:
		goto r
	default:
	}
s:
	goto a
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = ag
	c = l0 + 376
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	switch ah + -1 {
	case 0:
		o = 2
		goto e
	case 1:
		goto t
	default:
	}
u:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = H
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = H
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	az = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	T = S & (h - az)
	*J(p.Add(a, v(u(l0))+400)) = S - T
	*J(p.Add(a, v(u(l0))+376)) = j(v(T) >> 20)
	ai = *I(p.Add(a, v(u(c))+40))
	switch ai + -1 {
	case 0:
		q = 2
		goto f
	case 1:
		goto v
	default:
	}
w:
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = x
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = ao
	ac = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	Fn55609(m, l0+96, ac, f+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto i
	}
	b = l0 + 376
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	switch ae + -1 {
	case 0:
		l = 2
		goto g
	case 1:
		goto x
	default:
	}
y:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = G
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = G
	O = *J(p.Add(a, v(u(l1))+32))
	as = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	P = O & (g - as)
	*J(p.Add(a, v(u(l0))+400)) = O - P
	*J(p.Add(a, v(u(l0))+376)) = j(v(P) >> 20)
	af = *I(p.Add(a, v(u(b))+40))
	switch af + -1 {
	case 0:
		n = 2
		goto h
	case 1:
		goto z
	default:
	}
A:
	goto a
i:
	return
g:
	*I(p.Add(a, v(u(b))+40)) = l
	goto y
x:
	y = 0
	ap = *J(p.Add(a, v(u(b))+32))
	if ap == 0 {
		l = y
		goto g
	}
	N = *J(p.Add(a, v(u(b))+8))
	aq = *J(p.Add(a, u(b)))
	ar = *J(p.Add(a, v(u(b))+24))
	if v(aq+base.I64_extend_i32_u(base.B2i32(ar != 0))) <= v(N) {
		l = y
		goto g
	}
	*J(p.Add(a, v(u(b))+8)) = N + 1
	l = y
	goto g
h:
	*I(p.Add(a, v(u(b))+40)) = n
	goto A
z:
	z = 0
	at = *J(p.Add(a, v(u(b))+32))
	if at == 0 {
		n = z
		goto h
	}
	Q = *J(p.Add(a, v(u(b))+8))
	au = *J(p.Add(a, u(b)))
	av = *J(p.Add(a, v(u(b))+24))
	if v(au+base.I64_extend_i32_u(base.B2i32(av != 0))) <= v(Q) {
		n = z
		goto h
	}
	*J(p.Add(a, v(u(b))+8)) = Q + 1
	n = z
	goto h
e:
	*I(p.Add(a, v(u(c))+40)) = o
	goto u
t:
	A = 0
	aw = *J(p.Add(a, v(u(c))+32))
	if aw == 0 {
		o = A
		goto e
	}
	R = *J(p.Add(a, v(u(c))+8))
	ax = *J(p.Add(a, u(c)))
	ay = *J(p.Add(a, v(u(c))+24))
	if v(ax+base.I64_extend_i32_u(base.B2i32(ay != 0))) <= v(R) {
		o = A
		goto e
	}
	*J(p.Add(a, v(u(c))+8)) = R + 1
	o = A
	goto e
f:
	*I(p.Add(a, v(u(c))+40)) = q
	goto w
v:
	B = 0
	aA = *J(p.Add(a, v(u(c))+32))
	if aA == 0 {
		q = B
		goto f
	}
	V = *J(p.Add(a, v(u(c))+8))
	aB = *J(p.Add(a, u(c)))
	aC = *J(p.Add(a, v(u(c))+24))
	if v(aB+base.I64_extend_i32_u(base.B2i32(aC != 0))) <= v(V) {
		q = B
		goto f
	}
	*J(p.Add(a, v(u(c))+8)) = V + 1
	q = B
	goto f
c:
	*I(p.Add(a, v(u(d))+40)) = r
	goto q
p:
	C = 0
	aD = *J(p.Add(a, v(u(d))+32))
	if aD == 0 {
		r = C
		goto c
	}
	W = *J(p.Add(a, v(u(d))+8))
	aE = *J(p.Add(a, u(d)))
	aF = *J(p.Add(a, v(u(d))+24))
	if v(aE+base.I64_extend_i32_u(base.B2i32(aF != 0))) <= v(W) {
		r = C
		goto c
	}
	*J(p.Add(a, v(u(d))+8)) = W + 1
	r = C
	goto c
d:
	*I(p.Add(a, v(u(d))+40)) = s
	goto s
r:
	D = 0
	aH = *J(p.Add(a, v(u(d))+32))
	if aH == 0 {
		s = D
		goto d
	}
	Z = *J(p.Add(a, v(u(d))+8))
	aI = *J(p.Add(a, u(d)))
	aJ = *J(p.Add(a, v(u(d))+24))
	if v(aI+base.I64_extend_i32_u(base.B2i32(aJ != 0))) <= v(Z) {
		s = D
		goto d
	}
	*J(p.Add(a, v(u(d))+8)) = Z + 1
	s = D
	goto d
b:
	*I(p.Add(a, v(u(e))+40)) = t
	goto o
n:
	E = 0
	aK = *J(p.Add(a, v(u(e))+32))
	if aK == 0 {
		t = E
		goto b
	}
	aa = *J(p.Add(a, v(u(e))+8))
	aL = *J(p.Add(a, u(e)))
	aM = *J(p.Add(a, v(u(e))+24))
	if v(aL+base.I64_extend_i32_u(base.B2i32(aM != 0))) <= v(aa) {
		t = E
		goto b
	}
	*J(p.Add(a, v(u(e))+8)) = aa + 1
	t = E
	goto b
}
func Fn55815(m *base.Module, l0 int32, l1 int64, l2 float32) int32 {
	a := m.M
	var af, b, ag, ah, ai, N, O, l, c, P, y, z, n, o, q, d i
	var e, Q, A, C, aj, ak, al, am, R, r, S, an, T, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, U, V, s, g, W, D, E, t i
	var w, x, h, k, X, G, H, az, aA, aB, aC, Y, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, Z, aa i
	var ab, aO, aP, ac, aQ j
	var aR, K, ad, L, ae f
	_ = av
	af = m.G0
	b = af - 48
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if ag == 64 {
		aa = 10
		goto g
	}
	ah = *I(p.Add(a, v(u(l0))+132))
	switch ah {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	Fn58989(m, 0, 513946, 1367)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 48
	return aa
b:
	aM = *I(p.Add(a, v(u(l0))+96))
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18408196, 4)))
	if u(aN) < u(aM) {
		goto q
	}
	Z = 10
r:
	aa = Z
	goto g
k:
	Fn55828(m, l0, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	Fn55828(m, l0, l1, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn55827(m, l0, l1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
p:
	Fn55828(m, l0, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn55827(m, l0, l1, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
n:
	Fn55827(m, l0, l1, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l1
	ay = *I(p.Add(a, v(u(l0))+100))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	s = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = -1
	if g == s {
		G = W
		goto c
	}
	if s < g {
		goto s
	}
	h = s
	k = g
t:
	if h != k {
		goto d
	}
	if g <= h {
		goto d
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(V+k<<4)), 0, 8)))
	if l1 != aQ {
		goto u
	}
	H = k
h:
	if -1 < H {
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+120))
	aA = Fn59005(m, az, b+40, b+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+120))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn59003(m, aC, Y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn9058(m, Y)
	a = m.M
	aE = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = aE + -44
	goto b
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l1
	ai = *I(p.Add(a, v(u(l0))+100))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	l = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = -1
	if c == l {
		A = P
		goto e
	}
	if l < c {
		goto v
	}
	d = l
	e = c
w:
	if d != e {
		goto f
	}
	if c <= d {
		goto f
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(O+e<<4)), 0, 8)))
	if l1 != aO {
		goto x
	}
	C = e
i:
	if -1 < C {
		goto b
	}
	aj = *I(p.Add(a, v(u(l0))+120))
	ak = Fn59005(m, aj, b+32, b+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto y
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))))
	if am != 0 {
		goto b
	}
	R = 0
	*I(p.Add(a, v(u(b))+20)) = R
	ae = l2
	T = R
z:
	*F(p.Add(a, v(u(b))+16)) = ae
	aP = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = aP
	ao = *I(p.Add(a, v(u(l0))+124))
	ap = Fn59005(m, ao, b+32, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(b))+20))
	if ar != 0 {
		goto A
	}
	Fn55826(m, l0, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = at + 4
B:
	au = *I(p.Add(a, v(u(l0))+124))
	av = Fn59001(m, au, b+32, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = ax + 44
	goto b
e:
	C = A
	goto i
v:
	y = l
	z = c
C:
	n = (z + y) >> 1
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(O+n<<4)), 0, 8)))
	if v(l1) <= v(ab) {
		goto D
	}
	o = n + 1
	q = z
E:
	if o < q {
		y = o
		z = q
		goto C
	}
	d = o
	e = q
	goto w
D:
	if !(v(l1) < v(ab)) {
		C = n
		goto i
	}
	o = y
	q = n + -1
	goto E
f:
	if d != 0 {
		goto F
	}
	Q = -1
G:
	A = Q
	goto e
x:
	if e == 0 {
		A = P
		goto e
	}
	goto f
F:
	Q = 0 - d
	goto G
y:
	r = *I(p.Add(a, v(u(b))+32))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	if S == 0 {
		goto b
	}
	aR = *F(p.Add(a, v(u(r))+24))
	K = base.F32_add(l2, aR)
	ad = f(1)
	if base.F32_ge(K, ad) != 0 {
		L = ad
		goto j
	}
	if base.F32_le(K, f(-1)) == 0 {
		L = K
		goto j
	}
	L = f(-1)
j:
	*I(p.Add(a, v(u(b))+20)) = S
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	*I(p.Add(a, v(u(b))+24)) = an
	ae = L
	T = r + 16
	goto z
a:
	return 0
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = 0
	goto B
c:
	H = G
	goto h
s:
	D = s
	E = g
H:
	t = (E + D) >> 1
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(V+t<<4)), 0, 8)))
	if v(l1) <= v(ac) {
		goto I
	}
	w = t + 1
	x = E
J:
	if w < x {
		D = w
		E = x
		goto H
	}
	h = w
	k = x
	goto t
I:
	if !(v(l1) < v(ac)) {
		H = t
		goto h
	}
	w = D
	x = t + -1
	goto J
d:
	if h != 0 {
		goto K
	}
	X = -1
L:
	G = X
	goto c
u:
	if k == 0 {
		G = W
		goto c
	}
	goto d
K:
	X = 0 - h
	goto L
q:
	Z = 62
	goto r
}
func Fn55971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, c, k, G, l, b, H, n, K, L, d, N, o, O, P, Q i
	var R, S, T, V, W, X, Y, Z, aa, q, ab, ac, g, ad, ae, af i
	var ag, ah, ai, r, aj, ak, f, al, s, am, e, an, ao, t, w, ap i
	var x, aq, h, y, ar, z, as, at, A, au, B, av, aw, ax, ay, az i
	var aA, aB, aC, aD, C, aE, aF, D, aG, aH, aI, E, aJ i
	var aK j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = O, Q, S, V, X, Z, ae, ag, an, av, ay, aA, aH
	F = m.G0
	c = F - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	k = Fn55972(m, l0, l5, c+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k != 10 {
		E = k
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*I(p.Add(a, v(u(c))+8)) = l3
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	L = *I(p.Add(a, v(u(n))+52))
	d = Fn55959(m, K, i(u(L)>>10)&1023)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	O = Fn55941(m, d, o, l, 4, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn55941(m, d, 1, l+8, 8, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn55941(m, d, 2, c+12, 4, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = Fn55941(m, d, 3, c+8, 4, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aK = j(*U(p.Add(a, v(u(c))+8)))
	X = Fn55941(m, d, 4, l4, aK, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn55964(m, b, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Fn55928(m, b, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if q != 19 {
		D = q
		goto c
	}
	ac = *I(p.Add(a, u(l1)))
	g = Fn55973(m, b, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = 1
	ae = Fn55964(m, b, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn55939(m, b, g, 4, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(b))+40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	ak = *I(p.Add(a, v(u(r))+52))
	f = Fn55959(m, aj, i(u(ak)>>10)&1023)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+40))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, v(u(s))+16)) = am | 1
	e = 0
	an = Fn55936(m, b, f, e, e, e, e, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, v(u(b))+40))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(64), 4)))))
	if u(aq) <= 1 {
		goto d
	}
	h = *I(p.Add(a, v(u(b))+12))
	if h != 0 {
		goto e
	}
	y = Fn58097(m, ap, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = y
	z = y
f:
	as = Fn57815(m, z, x, t, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	*I(p.Add(a, v(u(b))+24)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4))) = 1
	au = *I(p.Add(a, v(u(b))+12))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 64, 4)))
	av = Fn55930(m, b, B, f, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 4)))
	if ax != 0 {
		goto g
	}
	C = 10
h:
	Fn55935(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn55935(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	D = C
c:
	Fn55935(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn55920(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = D
b:
	m.G0 = c + 16
	return E
d:
	Fn58989(m, 1411545, 512983, 1211)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 8))) = 0
	z = h
	goto f
g:
	*I(p.Add(a, v(u(b))+32)) = 1
	ay = Fn55964(m, b, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn55939(m, b, g, 4, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn55929(m, b, f, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = aC
	goto h
}
func Fn56256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, w, d, O, P, x, y, Q, z, A, R, T, V, C, l i
	var D, W, X, Y, n, Z, aa, o, ab, ac, ad, ae, E, q, F, af i
	var ag, ah, r, ai, aj, ak, f, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, G, e, az, aA, g, aB, H, aC, K, h, s i
	var L, t, aD, aE, aF, aG, aH i
	var aI, aJ j
	_, _, _ = T, au, aB
	N = m.G0
	c = N - 32
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if w == 0 {
		goto c
	}
	d = Fn9646(m, c+20, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+20))
	x = 47
	y = Fn9470(m, P, x)
	a = m.M
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if Q == x {
		goto i
	}
	z = 0
j:
	A = z + 1
	R = Fn9478(m, A)
	a = m.M
	T = Fn7953(m, d, A, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	if D == 0 {
		n = l
		goto d
	}
	W = 0
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	if X == W {
		n = l
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = Y + l
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aa < 0 {
		goto k
	}
	o = d
l:
	ab = *I(p.Add(a, v(u(l1))+16))
	ac = Fn9478(m, o)
	a = m.M
	ad = Fn59051(m, ab, o, ac+1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+28)) = ad
	E = *I(p.Add(a, v(u(l1))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	if F == 0 {
		r = q
		goto e
	}
	af = 0
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4)))))
	if ag == af {
		r = q
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = ah + q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10997
	*I(p.Add(a, v(u(c))+12)) = 508076
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	aI = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(c))) = aI
	Fn52839(m, ai, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	f = *I(p.Add(a, k[38]))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	*I(p.Add(a, v(u(f))+48)) = r - n + al
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(ak))
	am = base.AtomicLoad32_8u(m, f, i(28))
	if am != 1 {
		goto m
	}
	an = 0
	base.AtomicStore32_8(m, f, i(28), an)
	ao = *I(p.Add(a, v(u(f))+4))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = av + 1
m:
	aw = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aw {
		goto c
	}
	ax = *I(p.Add(a, u(d)))
	ay = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if G == 0 {
		goto f
	}
	e = Fn9646(m, c+20, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aB = base.B2i32(g < 0)
	if g < 0 {
		goto n
	}
	H = g
o:
	aC = *I(p.Add(a, u(e)))
	if g < 0 {
		goto p
	}
	K = e
q:
	h = H
r:
	if h != 0 {
		goto s
	}
	t = -1
g:
	aD = *I(p.Add(a, v(u(l0))+28))
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aD+t+1)), 0, 1))) = b(aE)
	aF = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aF {
		goto f
	}
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
f:
	m.G0 = c + 32
	return
b:
	return
i:
	z = y
	goto j
a:
	aq = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ar {
		goto t
	}
	as = *I(p.Add(a, u(d)))
	at = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto b
k:
	o = Z
	goto l
n:
	H = aA
	goto o
p:
	K = aC
	goto q
h:
	t = s
	goto g
s:
	s = h + -1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+-1+h)), 0, 1))))
	if L == 92 {
		t = s
		goto g
	}
	if L != 47 {
		h = s
		goto r
	}
	goto h
	goto h
}
func Fn57837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, e, b, E, q, F, r, G, J, K, L, N, c, s, O, j i
	var d, P, k, Q, t, f, w, R, S, x, g, l, T, V, y, W i
	var z, X, Y, Z, aa, h, ab, A, n, ac, ad, ae, af, C, o, ag i
	var ah, ai, aj i
	_, _ = ad, ah
	D = m.G0
	e = D - 16
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	b = l2
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if E != 265 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn57837(m, l0, l1, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r != 0 {
		b = r
		goto e
	}
a:
	m.G0 = e + 16
	return
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	J = Fn57841(m, b, l0, l1+1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	L = Fn57841(m, b, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto a
	}
g:
	c = G + l1*424
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
	if s != 0 {
		goto h
	}
	j = 0
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	if d == 0 {
		goto j
	}
	P = *I(p.Add(a, v(u(c))+172))
	k = 0
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+k<<2)), 0, 4)))
	t = b + 44
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if f == Q {
		goto m
	}
	if f != 0 {
		t = f + 8
		goto l
	}
m:
	if f != 0 {
		goto b
	}
	w = k + 1
	if w != d {
		k = w
		goto k
	}
j:
	if u(j) <= u(d) {
		goto n
	}
	R = *I(p.Add(a, v(u(c))+172))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+j<<2+-4)), 0, 4)))
	x = b + 44
o:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if g == S {
		goto p
	}
	if g != 0 {
		x = g + 8
		goto o
	}
p:
	if g != 0 {
		goto a
	}
n:
	l = *I(p.Add(a, v(u(c))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 47, 1))))
	if V&4 != 0 {
		goto q
	}
	y = 10
r:
	if u(i(u(T)>>(uint(y)%32))&1023) <= u(d) {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	z = 12
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+d*z)), 0, 4)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 2))))
	Z = Fn57840(m, 2, Y&1023, b, l0, l1, e+z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ab = i(*B(p.Add(a, v(u(l0))+52)))
	if ab != 1 {
		goto s
	}
	if h == 60 {
		goto b
	}
	if h == 269 {
		goto b
	}
d:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = C
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4)))
	*I(p.Add(a, v(u(b))+48)) = o
	if o == C {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4))) = b
t:
	*I(p.Add(a, v(u(c))+236)) = b
	ag = *I(p.Add(a, v(u(c))+232))
	if ag != 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+232)) = b
u:
	ah = 240
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(240), 4)))))
	aj = ai + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(240), 4))), u(aj))
	goto a
c:
	return
h:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 2))))
	j = O
	goto i
b:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = A
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	*I(p.Add(a, v(u(b))+48)) = n
	if n == A {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4))) = b
v:
	*I(p.Add(a, v(u(c))+224)) = b
	ac = *I(p.Add(a, v(u(c))+220))
	if ac != 0 {
		goto w
	}
	*I(p.Add(a, v(u(c))+220)) = b
w:
	ad = 228
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(228), 4)))))
	af = ae + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(228), 4))), u(af))
	goto a
q:
	y = 20
	goto r
s:
	if h == 62 {
		goto b
	}
	if h != 268 {
		goto d
	}
	goto b
	goto b
}
func Fn58951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, aa, b, r, c, e, s, t, w, x, ab, ac, y, ad, ae, f i
	var z, A, C, l, af, ag, g, D, E, F, G, ah, K, n, ai, aj i
	var d, h, L, N, O, o, ak, q, al, P, Q, R, S, T, U, V i
	var W, X, Y, am, an, k, ao, ap i
	var aq j
	Z = 0
	aa = m.G0
	b = aa - 48
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = (Z - r) & l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = 24
	t = 65280
	w = 8
	if l1 != e<<(uint(s)%32)|e&t<<(uint(w)%32)|(i(u(e)>>(uint(w)%32))&t|i(u(e)>>(uint(s)%32))) {
		y = 56
		goto d
	}
	x = c + l2
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 18, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 19, 1))))
	y = ab<<8 | ac
d:
	if c+y == l0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-2)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-1)), 0, 1))))
	k = c + ad<<8 + ae
b:
	m.G0 = b + 48
	return k
e:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	z = 24
	A = 65280
	C = 8
	l = f<<(uint(z)%32) | f&A<<(uint(C)%32) | (i(u(f)>>(uint(C)%32))&A | i(u(f)>>(uint(z)%32)))
	if l == -1 {
		goto g
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	if u(af<<8|ag) <= 37 {
		goto f
	}
g:
	if u((r+-1)&(c+44)) <= 37 {
		goto e
	}
	if l == -1 {
		k = 0
		goto b
	}
	g = *I(p.Add(a, v(u(c))+34))
	D = 24
	E = 65280
	F = 8
	G = g<<(uint(D)%32) | g&E<<(uint(F)%32) | (i(u(g)>>(uint(F)%32))&E | i(u(g)>>(uint(D)%32)))
	Fn53413(m, b+28, G, b+39)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l
	*I(p.Add(a, v(u(b))+20)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 181
	*I(p.Add(a, v(u(b))+40)) = 510481
	aq = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = aq
	if l3 != 0 {
		goto h
	}
	K = 2
i:
	n = 0
	ai = Fn53750(m, b+20, b+28, K, n, n, b+8, l4, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 184, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = 24
	N = 65280
	O = 8
	if l1 != h<<(uint(L)%32)|h&N<<(uint(O)%32)|(i(u(h)>>(uint(O)%32))&N|i(u(h)>>(uint(L)%32))) {
		S = 56
		goto j
	}
	o = d + l2
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 18, 1))))
	q = 8
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 19, 1))))
	P = ak<<(uint(q)%32) | al
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 30, 2))))
	R = Q<<(uint(q)%32) | i(u(Q)>>(uint(q)%32))
	if R&65535 != 0 {
		V = P
		W = R
		goto k
	}
	S = P
j:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 2))))
	U = 8
	V = S
	W = T<<(uint(U)%32) | i(u(T)>>(uint(U)%32))
k:
	X = W & 65535
	if V == X {
		k = 0
		goto b
	}
	Y = d + X
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+-2)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+-1)), 0, 1))))
	k = d + am<<8 + an
	goto b
a:
	return 0
h:
	K = 1
	goto i
}
func Fn59326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, O, P, Q, R, S, U, V, W, y, X, r, Y, g i
	var Z, z, aa, A, ab, s, h, B, ac, ad, ae, af, ag, ah, ai, e i
	var l, t, n, aj, ak, al, am, an, ao, c, C, ap, aq, ar, as, at i
	var au, av, D, aw, E, ax, k, ay, az, aA, aB, F, aC, G, aD, o i
	var K, aE, aF, q i
	var aG, w, aH, aI, aJ, f, d, x, aK, aL j
	_, _, _, _, _ = U, ah, ap, aA, aE
	L = m.G0
	b = L - 16
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn60583(m, N, base.I64_extend_i32_s(l1))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+24))
	Q = Fn60582(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 32 {
		goto e
	}
	S = *I(p.Add(a, v(u(l0))+24))
	U = Fn60581(m, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	W = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = X
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aG
	w = -1
	r = -1
f:
	Y = *I(p.Add(a, v(u(l0))+24))
	g = Fn60582(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if g == -1 {
		x = w
		C = r
		goto g
	}
	if g < 65536 {
		A = g
		goto h
	}
	z = 0
	aa = Fn59987(m, b, (i(u(g)>>10)+55232)&65535)
	a = m.M
	if aa&1 == z {
		s = z
		goto i
	}
	A = g&1023 | 56320
h:
	ab = Fn59987(m, b, A)
	a = m.M
	s = ab
i:
	if u(s) < 2 {
		d = w
		c = r
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+24))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	ac = *I(p.Add(a, v(u(h))+28))
	if ac < B {
		goto j
	}
	aH = *J(p.Add(a, v(u(h))+32))
	f = aH + base.I64_extend_i32_s(B)
k:
	e = *I(p.Add(a, v(u(b))+8))
	l = i(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	t = l & 65535
	if -1 < l {
		goto l
	}
	n = t & 32767
	if u(n) < 16384 {
		d = f
		c = n
		goto b
	}
	if n == 32767 {
		goto m
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	d = f
	c = n<<16 | aj + -1073741824
b:
	if s&1 != 0 {
		w = d
		r = c
		goto f
	}
	x = d
	C = c
g:
	ap = Fn59986(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if x < 0 {
		q = 0
		goto c
	}
	switch C + -1 {
	case 0:
		goto n
	case 1:
		q = 1
		goto c
	default:
	}
o:
	q = 0
c:
	m.G0 = b + 16
	return q
a:
	return 0
d:
	ag = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn59986(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	aI = m.T0[ae].(func(*base.Module, i) j)(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	f = aI
	goto k
l:
	if 16447 < u(l) {
		goto p
	}
	d = f
	c = i(u(t)>>6) + -1
	goto b
m:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	d = f
	c = ak<<16 | al
	goto b
p:
	if !(32703 < u(l)) {
		am = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
		d = f
		c = t<<10&33488896 | am + -16842752
		goto b
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	d = f
	c = an<<16 | ao
	goto b
n:
	ar = *I(p.Add(a, v(u(l0))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if as == 0 {
		goto o
	}
	at = *I(p.Add(a, v(u(l0))+24))
	Fn60583(m, at, x)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
	av = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = aw
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = aK
	E = 3
q:
	ax = *I(p.Add(a, v(u(l0))+24))
	k = Fn60581(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto r
	}
	if k == -1 {
		K = E
		goto s
	}
	if k < 65536 {
		G = k
		goto t
	}
	F = 0
	aC = Fn59987(m, b, (i(u(k)>>10)+55232)&65535)
	a = m.M
	if aC&1 == F {
		o = F
		goto u
	}
	G = k&1023 | 56320
t:
	aD = Fn59987(m, b, G)
	a = m.M
	o = aD
u:
	if o&1 != 0 {
		E = o
		goto q
	}
	K = o
s:
	aE = Fn59986(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = base.B2i32(K != 0)
	goto c
r:
	az = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn59986(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
}
func Fn60420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, av, c, S, aw, ax, n, ay, az, T, A, U, V, aA, aB, aC i
	var aD, W, aE, aF, aG, X, d, aH, o, q, aI, Y, f, aJ, g, r i
	var aK, C, D, Z, s, aa, aL, aM, aN, aO, aP, ab, e, aQ, t, w i
	var aR, ac, k, aS, l, x, aT, E, F, ad, y, ae, aU, af, aV, ag i
	var aW, ah, ai, aX, G, K, aY, L, aj, aZ, ak, a0, al, am, N, O i
	var P, an, ao, ap, aq, ar, Q, z, as, a1, a2, a3, a4, at i
	var au, a5 j
	_, _, _, _, _ = aE, aM, aO, a1, a3
	R = 0
	av = m.G0
	c = av - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = R
	S = Fn59626(m, c+172)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(c))+172))
	if 0 < ax {
		at = R
		goto i
	}
	n = c + 114
	ay = 2
	*H(p.Add(a, v(u(c))+112)) = h(ay)
	*I(p.Add(a, v(u(c))+108)) = 11515044
	if 65535 < u(l1) {
		goto j
	}
	T = l1
	A = 34
	U = n
k:
	*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))) = h(T)
	*H(p.Add(a, v(u(c))+112)) = h(A)
	V = i(u(A) >> 5)
l:
	aA = 2
	*H(p.Add(a, v(u(c))+48)) = h(aA)
	*I(p.Add(a, v(u(c))+44)) = 11515044
	au = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = au
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(aB)
	*J(p.Add(a, v(u(c))+16)) = au
	*I(p.Add(a, v(u(c))+8)) = S
	*I(p.Add(a, v(u(c))+12)) = c + 44
	aC = Fn59628(m, c+8, 5, c+172)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	if aC == 0 {
		goto m
	}
	W = 1
	aE = Fn59670(m, S, n, n+V<<(uint(W)%32), 0, W, c+8, c+172)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
m:
	ab = *I(p.Add(a, v(u(c))+16))
	if ab == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+12))
	aQ = *I(p.Add(a, v(u(c))+24))
	t = (aQ - ab) >> 1
	if t < -1 {
		goto b
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	if w&16 == 0 {
		goto b
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ac = w & 2
	if ac != 0 {
		goto n
	}
	k = aR
o:
	if t != -1 {
		goto p
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ac != 0 {
		goto q
	}
	l = aS
r:
	if k < 1 {
		F = l
		goto f
	}
	x = l
s:
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if aT == 0 {
		F = x
		goto f
	}
	E = x + 2
	if u(E) < u(l+k<<1) {
		x = E
		goto s
	}
	F = E
f:
	y = (F - l) >> 1
t:
	if 1023 < y {
		goto u
	}
	ae = y<<5 | w&31
v:
	aU = ae & 65519
	*H(p.Add(a, v(u(e))+4)) = h(aU)
b:
	af = 0
	aV = *I(p.Add(a, v(u(c))+172))
	if af < aV {
		as = af
		goto w
	}
	ag = i(*H(p.Add(a, v(u(c))+48)))
	if ag&1 == 0 {
		goto x
	}
	aW = i(*B(p.Add(a, v(u(c))+112)))
	z = aW & 1
c:
	as = z ^ 1
w:
	a1 = Fn60353(m, c+44)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn60353(m, c+108)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	at = as
i:
	m.G0 = c + 176
	return at
a:
	return 0
j:
	if 1114111 < u(l1) {
		V = 0
		goto l
	}
	az = i(u(l1)>>10) + -10304
	*H(p.Add(a, v(u(c))+114)) = h(az)
	T = l1&1023 | -9216
	A = 66
	U = c + 116
	goto k
e:
	aG = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if X == 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+12))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	o = (aH - X) >> 1
	if o < -1 {
		goto d
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if q&16 == 0 {
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = q & 2
	if Y != 0 {
		goto y
	}
	f = aI
z:
	if o != -1 {
		goto A
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if Y != 0 {
		goto B
	}
	g = aJ
C:
	if f < 1 {
		D = g
		goto g
	}
	r = g
D:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if aK == 0 {
		D = r
		goto g
	}
	C = r + 2
	if u(C) < u(g+f<<1) {
		r = C
		goto D
	}
	D = C
g:
	s = (D - g) >> 1
E:
	if 1023 < s {
		goto F
	}
	aa = s<<5 | q&31
G:
	aL = aa & 65519
	*H(p.Add(a, v(u(d))+4)) = h(aL)
d:
	aM = Fn60353(m, c+44)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn60353(m, c+108)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
y:
	f = 29
	goto z
A:
	if o < f {
		goto H
	}
	Z = f
I:
	s = Z
	goto E
B:
	g = d + 6
	goto C
H:
	Z = o
	goto I
F:
	*I(p.Add(a, v(u(d))+8)) = s
	aa = q | -32
	goto G
n:
	k = 29
	goto o
p:
	if t < k {
		goto J
	}
	ad = k
K:
	y = ad
	goto t
q:
	l = e + 6
	goto r
J:
	ad = t
	goto K
u:
	*I(p.Add(a, v(u(e))+8)) = y
	ae = w | -32
	goto v
x:
	ah = 0
	ai = i(*H(p.Add(a, v(u(c))+112)))
	if ai&1 != 0 {
		z = ah
		goto c
	}
	aX = *I(p.Add(a, v(u(c))+52))
	G = base.I32_extend16_s(ag)
	if G < 0 {
		goto L
	}
	K = G >> 5
M:
	aY = *I(p.Add(a, v(u(c))+116))
	L = base.I32_extend16_s(ai)
	if L < 0 {
		goto N
	}
	aj = L >> 5
O:
	if K != aj {
		z = ah
		goto c
	}
	aZ = *I(p.Add(a, v(u(c))+60))
	if G&2 != 0 {
		goto P
	}
	ak = aZ
Q:
	a0 = *I(p.Add(a, v(u(c))+124))
	if L&2 != 0 {
		goto R
	}
	al = a0
S:
	am = K << 1
	N = 0
	if am == N {
		Q = N
		goto h
	}
	O = ak
	P = al
	an = am
T:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ao != ap {
		goto U
	}
	aq = 1
	ar = an + -1
	if ar != 0 {
		O = O + aq
		P = P + aq
		an = ar
		goto T
	}
	Q = N
h:
	z = base.B2i32(Q == 0)
	goto c
L:
	K = aX
	goto M
N:
	aj = aY
	goto O
P:
	ak = c + 50
	goto Q
R:
	al = n
	goto S
U:
	Q = ao - ap
	goto h
}
func Fn60490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, y, z, g, h, j, A, k, C, l, D, c, n, E, F, o i
	var G, q, H, r, J, d, e, K, s, t, L, N, O, w, P, Q i
	var x, R i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 11533218
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	if l3 < 0 {
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if y != 1 {
		h = 6
		goto i
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if z != 0 {
		goto j
	}
	g = 1
k:
	h = g
i:
	if u(h) <= u(i(u(l3)>>2)) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 3
	j = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto a
	}
	Fn60048(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	return
c:
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))) = b(R)
	return
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	x = *I(p.Add(a, v(u(l2))+8))
	if Q <= x {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = l2 + x<<2
	goto c
a:
	return
e:
	if f&-268435456 == 536870912 {
		goto g
	}
	if f&-536870912 == 1073741824 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 3
	k = *I(p.Add(a, u(l0)))
	if k == 0 {
		goto a
	}
	Fn60048(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	return
j:
	g = 6
	goto k
b:
	return
g:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if l != 1 {
		goto l
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if D == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 65536
		goto c
	}
l:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if 4 < u(c) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 3
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto a
	}
	Fn60048(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	return
m:
	if l3 < 0 {
		goto h
	}
	if u(l3) < u(c<<2+4) {
		goto n
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if F<<2 <= l3 {
		goto h
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 3
	o = *I(p.Add(a, u(l0)))
	if o == 0 {
		goto a
	}
	Fn60048(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	return
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if q <= c+1 {
		r = l
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = q << 2
	H = i(*B(p.Add(a, u(l1))))
	r = H
o:
	if u(r&255) < 3 {
		goto p
	}
	J = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = i(u(J) >> 8)
p:
	if c == 5 {
		goto q
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	e = 1
	K = d & e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(K)
	*I(p.Add(a, v(u(l0))+32)) = i(u(d) >> 16)
	s = i(u(d)>>2) & e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(s)
	t = i(u(d)>>(uint(e)%32)) & e
	*B(p.Add(a, v(u(l0))+37)) = b(t)
	L = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = L | d<<12&251658240
	if t != 0 {
		goto r
	}
	if s == 0 {
		goto s
	}
	if u(c) < 8 {
		goto d
	}
s:
	if u(c) < 7 {
		goto c
	}
	goto f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 3
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto a
	}
	Fn60048(m, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	goto a
r:
	if 7 < u(c) {
		goto f
	}
	goto d
q:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))))
	if N != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))))
	if O == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn60593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, J, o, b, K, L, t, N, w, x, q, O, f, g, P, Q i
	var R, y, z, S, c, h, T, U, V, A, B, W, d, j, X, Y i
	var Z, C, D, aa, e, k, ab, ac, ad, E, F, ae, l, n, af, ag i
	var ah, G, H, ai, r i
	s = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if s < J {
		r = s
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = Fn60588(m, l0, o, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto m
	}
	L = *I(p.Add(a, u(l2)))
	if 0 < L {
		r = b
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	N = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, v(u(b))+12))
	if w < x {
		goto n
	}
	q = x
o:
	if q == 0 {
		goto p
	}
	base.MemoryCopy(m, b, l1, q)
p:
	*I(p.Add(a, v(u(b))+4)) = N
	*I(p.Add(a, v(u(b))+56)) = t
	if o < 1 {
		goto b
	}
	if o == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	base.MemoryCopy(m, t, O, o)
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if u(f) < u(g) {
		goto c
	}
	P = *I(p.Add(a, v(u(l1))+24))
	if u(g+P) <= u(f) {
		goto c
	}
	Q = *I(p.Add(a, v(u(b))+56))
	y = Q
	z = g
q:
	*I(p.Add(a, v(u(b))+60)) = y + (f - z)
	S = *I(p.Add(a, v(u(l1))+56))
	c = S
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if u(h) < u(c) {
		goto e
	}
	T = *I(p.Add(a, v(u(l1))+24))
	if u(c+T) <= u(h) {
		goto e
	}
	U = *I(p.Add(a, v(u(b))+56))
	A = U
	B = c
r:
	*I(p.Add(a, v(u(b))+64)) = A + (h - B)
	W = *I(p.Add(a, v(u(l1))+56))
	d = W
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if u(j) < u(d) {
		goto g
	}
	X = *I(p.Add(a, v(u(l1))+24))
	if u(d+X) <= u(j) {
		goto g
	}
	Y = *I(p.Add(a, v(u(b))+56))
	C = Y
	D = d
s:
	*I(p.Add(a, v(u(b))+68)) = C + (j - D)
	aa = *I(p.Add(a, v(u(l1))+56))
	e = aa
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if u(k) < u(e) {
		goto i
	}
	ab = *I(p.Add(a, v(u(l1))+24))
	if u(e+ab) <= u(k) {
		goto i
	}
	ac = *I(p.Add(a, v(u(b))+56))
	E = ac
	F = e
t:
	*I(p.Add(a, v(u(b))+72)) = E + (k - F)
	ae = *I(p.Add(a, v(u(l1))+56))
	l = ae
j:
	n = *I(p.Add(a, v(u(b))+48))
	if u(n) < u(l) {
		goto k
	}
	af = *I(p.Add(a, v(u(l1))+24))
	if u(l+af) <= u(n) {
		goto k
	}
	ag = *I(p.Add(a, v(u(b))+56))
	G = l
	H = ag
u:
	*I(p.Add(a, v(u(b))+48)) = H + (n - G)
l:
	ai = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = ai & -33
	r = b
a:
	return r
m:
	return 0
n:
	q = w
	goto o
c:
	if u(f) < u(l1) {
		c = g
		goto d
	}
	R = *I(p.Add(a, v(u(l1))+12))
	if u(l1+R) <= u(f) {
		c = g
		goto d
	}
	y = b
	z = l1
	goto q
e:
	if u(h) < u(l1) {
		d = c
		goto f
	}
	V = *I(p.Add(a, v(u(l1))+12))
	if u(l1+V) <= u(h) {
		d = c
		goto f
	}
	A = b
	B = l1
	goto r
g:
	if u(j) < u(l1) {
		e = d
		goto h
	}
	Z = *I(p.Add(a, v(u(l1))+12))
	if u(l1+Z) <= u(j) {
		e = d
		goto h
	}
	C = b
	D = l1
	goto s
i:
	if u(k) < u(l1) {
		l = e
		goto j
	}
	ad = *I(p.Add(a, v(u(l1))+12))
	if u(l1+ad) <= u(k) {
		l = e
		goto j
	}
	E = b
	F = l1
	goto t
k:
	if u(n) < u(l1) {
		goto l
	}
	ah = *I(p.Add(a, v(u(l1))+12))
	if u(l1+ah) <= u(n) {
		goto l
	}
	G = l1
	H = b
	goto u
}
func Fn61203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var dV, dW, fH, fI, K, fJ, fK, dX, dY, fL, bp, dz, fM, fN, dA, fO i
	var dZ, c2, fP, fQ, dB, F, c3, c4, c5, s, t, w, x, y, bz, k i
	var l, d0, g, fR, bA, bB, bC, bD, bE, bF, bG, bH, d1, d2, d3, d4 i
	var d5, d6, d7, d8, d9, ea, eb, L, bI, ec, bJ, ed, bK, ee, bL, ef i
	var N, bM, eg, bN, eh, bO, ei, bP, ej, ek, el, em, en, eo, ep, eq i
	var er, es, et, fS, fT, eu, br, ev, fU, fV, ew, bs, ex, fW, fX, ey i
	var bt, ez, fY, fZ, eA, bu, f0, c6, f1, f2, c7, bQ, f3, f4, f5, bR i
	var f6, f7, f8, bS, f9, ga, gb, bT, c8, O, P, Q, bU, c9, bV, da i
	var bW, db, bX, dc, R, T, V, bY, dd, bZ, de, b0, df, b1, dg, W i
	var X, Y, dh, di, dj, eB, gc, dC, eC, eD, eE, dD, dE, dF, dG, gd i
	var dH, dI, eF, eG, eH, eI, eJ, c, q, eK, ge, z, A, C, D, E i
	var b2, n, o, eL, h, gf, b3, b4, b5, b6, b7, b8, b9, ca, eM, eN i
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, Z, cb, eX, cc, eY, cd, eZ i
	var ce, e0, aa, cf, e1, cg, e2, ch, e3, ci, e4, e5, e6, e7, e8, e9 i
	var fa, fb, fc, fd, fe, gg, gh, ff, bv, fg, gi, gj, fh, bw, fi, gk i
	var gl, fj, bx, fk, gm, gn, fl, by, gp, dk, gq, gr, dl, cj, gs, gt i
	var gu, ck, gv, gw, gx, cl, gy, gz, gA, cm, dm, ab, ac, ad, cn, dn i
	var co, do, cp, dp, cq, dq, ae, af, ag, cr, dr, cs, ds, ct, dt, cu i
	var du, ah, ai, aj, dv, dw, dx, fm, gB, dJ, fn, fo, fp, dK, dL, dM i
	var dN, gC, dO, dP, fq, fr, fs, ft, fu, e, gD, gE, dy, dQ, fv, r i
	var gF, gG, gH, dR, gI, dS, dT, fw, gJ, gK, gL, dU, fx, gM, cv i
	var ak, al, am, an, ao, ap, aq, ar, cw, as, cx, at, cy, au, cz, av j
	var aw, ax, ay, az, aA, aB, aC, cA, aD, cB, aE, cC, aF, cD, aG, aH j
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, gN, gO, gP, gQ, gR, gS, gT j
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 j
	var ha, hb, hc, hd, he, fy, bq, aR, aS, aT, aU, aV, aW, aX, aY, cE j
	var aZ, cF, a0, cG, a1, cH, a2, a3, a4, a5, a6, a7, a8, a9, cI, ba j
	var cJ, bb, cK, bc, cL, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo, fz, fA, fB, fC, fD, fE, fF, hf, hg, hh, hi, hj, hk, hl, hm j
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC j
	var hD, hE, hF, G, hG, fG j
	var cM, cN, cO, cP, cQ, cR, cS, cT f
	var cU, cV, cW, cX, cY, cZ, c0, c1 d
	dV = 0
	dW = m.G0
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	fI = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	K = dW - (fI+15)&131056
	m.G0 = K
	fJ = Fn61133(m, l0, l1, l4, 3, K, dV)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto k
	}
	if fJ == 0 {
		goto l
	}
	dX = *I(p.Add(a, u(l0)))
	dY = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if -1 < dY {
		bp = dV
		goto n
	}
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 300, 4)))
	bp = fL
n:
	dz = fH + l5<<2
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4)))
	if fM < l5 {
		goto o
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4)))
	dA = K + fN
p:
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1, 1))))
	dZ = dY&255<<8&32512 | fO
	c2 = K + dZ
	if u(c2) <= u(dA) {
		goto m
	}
	fP = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 296, 4)))
	dB = fP - fQ
	F = dA
q:
	c3 = *I(p.Add(a, v(u(l0))+312))
	c4 = *I(p.Add(a, v(u(l0))+180))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if bp == 0 {
		goto r
	}
	if c3 < 1 {
		dD = c5
		dE = c4
		dF = F
		goto h
	}
	s = l3 & 4096
	t = l3 & 8192
	w = l3 & 2048
	x = l3 & 512
	y = l3 & 1024
	bz = c5
	k = c4
	l = F
	d0 = c3
s:
	g = 1
	fR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz+20)), 0, 1))))
	switch fR {
	case 0:
		goto t
	default:
		c = g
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
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	}
a:
	if c != 0 {
		dU = bp
		goto i
	}
	q = F - bp
	switch bp + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	default:
		fy = -1
	}
N:
	bq = fy
f:
	eK = Fn61203(m, l0, l1, l2, l3, bq, l5+1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto k
	}
	if eK == 1 {
		goto O
	}
	if eK != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4))) = F - K
	cv = 0
g:
	m.G0 = dW
	return cv
l:
	*J(p.Add(a, v(u(l0))+224)) = -1
	cv = -1
	goto g
k:
	return 0
o:
	dA = K + bp + 2
	goto p
m:
	*J(p.Add(a, v(u(l0))+224)) = -1
	gM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(gM+496)), 0, 4))) = 120
	cv = 1
	goto g
i:
	fx = F + dB + dU
	if u(fx) < u(c2) {
		F = fx
		goto q
	}
	goto m
r:
	if c3 < 1 {
		dK = c5
		dL = c4
		dM = F
		goto j
	}
	z = l2 & 4096
	A = l2 & 8192
	C = l2 & 2048
	D = l2 & 512
	E = l2 & 1024
	b2 = c5
	n = c4
	o = F
	eL = c3
P:
	h = 1
	gf = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2+20)), 0, 1))))
	switch gf {
	case 0:
		goto Q
	default:
		e = h
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 8:
		goto W
	case 9:
		goto X
	case 10:
		goto Y
	case 11:
		goto Z
	case 12:
		goto aa
	case 13:
		goto ab
	case 14:
		goto ac
	}
b:
	if e != 0 {
		goto ad
	}
	gD = *I(p.Add(a, u(l0)))
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(gD)), 296, 4)))
	dy = F + dB + gE
	dQ = *I(p.Add(a, u(l0)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 544, 4)))
	r = dy - (0 + fv)
	switch fv + -2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	default:
		G = 0
	}
e:
	gF = i(*B(p.Add(a, v(u(dQ))+528)))
	if gF&5 != 0 {
		fG = G
		goto al
	}
	hG = j(*U(p.Add(a, v(u(dQ))+272)))
	fG = G * hG
al:
	*J(p.Add(a, v(u(l0))+224)) = fG
	gG = *I(p.Add(a, u(l0)))
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(gG)), 296, 4)))
	dR = gH + dB
	*I(p.Add(a, v(u(l0))+308)) = dR
	if dR == 0 {
		goto am
	}
	gI = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, gI, F, dR)
am:
	*I(p.Add(a, v(u(l0))+616)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4))) = dZ
	if u(c2) <= u(dy) {
		goto an
	}
	dS = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, v(u(l0))+188)) = dS
	dT = c2 - dy
	*I(p.Add(a, v(u(l0))+192)) = dS + dT
	if dT == 0 {
		goto ao
	}
	base.MemoryCopy(m, dS, dy, dT)
ao:
	fw = 0
	*B(p.Add(a, v(u(l0))+564)) = b(fw)
	cv = fw
	goto g
h:
	dG = 0
	if l3&16384 == dG {
		c = dG
		goto a
	}
	gd = i(*H(p.Add(a, base.MemoryEA(m, v(u(dD)), 16, 2))))
	dH = dE
	dI = dF
	eF = gd
ap:
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 1))))
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 1))))
	if eG != eH {
		goto aq
	}
	eI = 1
	eJ = eF + -1
	if eJ != 0 {
		dH = dH + eI
		dI = dI + eI
		eF = eJ
		goto ap
	}
	c = dG
	goto a
t:
	dD = bz
	dE = k
	dF = l
	goto h
c:
	eB = bz + 56
	gc = i(*H(p.Add(a, base.MemoryEA(m, v(u(bz+16)), 0, 2))))
	dC = gc << 1
	eC = k + dC
	eD = l + dC
	eE = d0 - dC
	if 0 < eE {
		bz = eB
		k = eC
		l = eD
		d0 = eE
		goto s
	}
	dD = eB
	dE = eC
	dF = eD
	goto h
y:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	cU = base.F64_reinterpret_i64(aG<<(uint(aH)%64) | aG&aI<<(uint(aJ)%64) | (aG&aK<<(uint(aL)%64) | aG&aM<<(uint(aN)%64)) | (j(v(aG)>>(uint(aN)%64))&aM | j(v(aG)>>(uint(aL)%64))&aK | (j(v(aG)>>(uint(aJ)%64))&aI | j(v(aG)>>(uint(aH)%64)))))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	cV = base.F64_reinterpret_i64(aO<<(uint(aH)%64) | aO&aI<<(uint(aJ)%64) | (aO&aK<<(uint(aL)%64) | aO&aM<<(uint(aN)%64)) | (j(v(aO)>>(uint(aN)%64))&aM | j(v(aO)>>(uint(aL)%64))&aK | (j(v(aO)>>(uint(aJ)%64))&aI | j(v(aO)>>(uint(aH)%64)))))
	aP = *J(p.Add(a, u(k)))
	cW = base.F64_reinterpret_i64(aP<<(uint(aH)%64) | aP&aI<<(uint(aJ)%64) | (aP&aK<<(uint(aL)%64) | aP&aM<<(uint(aN)%64)) | (j(v(aP)>>(uint(aN)%64))&aM | j(v(aP)>>(uint(aL)%64))&aK | (j(v(aP)>>(uint(aJ)%64))&aI | j(v(aP)>>(uint(aH)%64)))))
	aQ = *J(p.Add(a, u(l)))
	cX = base.F64_reinterpret_i64(aQ<<(uint(aH)%64) | aQ&aI<<(uint(aJ)%64) | (aQ&aK<<(uint(aL)%64) | aQ&aM<<(uint(aN)%64)) | (j(v(aQ)>>(uint(aN)%64))&aM | j(v(aQ)>>(uint(aL)%64))&aK | (j(v(aQ)>>(uint(aJ)%64))&aI | j(v(aQ)>>(uint(aH)%64)))))
	if y == 0 {
		goto ar
	}
	if base.F64_gt(cW, cV) != 0 {
		c = g
		goto a
	}
	if base.F64_gt(cX, cU) == 0 {
		goto c
	}
	c = g
	goto a
x:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	W = 24
	X = 65280
	Y = 8
	cM = base.F32_reinterpret_i32(dg<<(uint(W)%32) | dg&X<<(uint(Y)%32) | (i(u(dg)>>(uint(Y)%32))&X | i(u(dg)>>(uint(W)%32))))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	cN = base.F32_reinterpret_i32(dh<<(uint(W)%32) | dh&X<<(uint(Y)%32) | (i(u(dh)>>(uint(Y)%32))&X | i(u(dh)>>(uint(W)%32))))
	di = *I(p.Add(a, u(k)))
	cO = base.F32_reinterpret_i32(di<<(uint(W)%32) | di&X<<(uint(Y)%32) | (i(u(di)>>(uint(Y)%32))&X | i(u(di)>>(uint(W)%32))))
	dj = *I(p.Add(a, u(l)))
	cP = base.F32_reinterpret_i32(dj<<(uint(W)%32) | dj&X<<(uint(Y)%32) | (i(u(dj)>>(uint(Y)%32))&X | i(u(dj)>>(uint(W)%32))))
	if y == 0 {
		goto as
	}
	if base.F32_gt(cO, cN) != 0 {
		c = g
		goto a
	}
	if base.F32_gt(cP, cM) == 0 {
		goto c
	}
	c = g
	goto a
C:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	aw = 56
	ax = 65280
	ay = 40
	az = 16711680
	aA = 24
	aB = 4278190080
	aC = 8
	cA = av<<(uint(aw)%64) | av&ax<<(uint(ay)%64) | (av&az<<(uint(aA)%64) | av&aB<<(uint(aC)%64)) | (j(v(av)>>(uint(aC)%64))&aB | j(v(av)>>(uint(aA)%64))&az | (j(v(av)>>(uint(ay)%64))&ax | j(v(av)>>(uint(aw)%64))))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	cB = aD<<(uint(aw)%64) | aD&ax<<(uint(ay)%64) | (aD&az<<(uint(aA)%64) | aD&aB<<(uint(aC)%64)) | (j(v(aD)>>(uint(aC)%64))&aB | j(v(aD)>>(uint(aA)%64))&az | (j(v(aD)>>(uint(ay)%64))&ax | j(v(aD)>>(uint(aw)%64))))
	aE = *J(p.Add(a, u(k)))
	cC = aE<<(uint(aw)%64) | aE&ax<<(uint(ay)%64) | (aE&az<<(uint(aA)%64) | aE&aB<<(uint(aC)%64)) | (j(v(aE)>>(uint(aC)%64))&aB | j(v(aE)>>(uint(aA)%64))&az | (j(v(aE)>>(uint(ay)%64))&ax | j(v(aE)>>(uint(aw)%64))))
	aF = *J(p.Add(a, u(l)))
	cD = aF<<(uint(aw)%64) | aF&ax<<(uint(ay)%64) | (aF&az<<(uint(aA)%64) | aF&aB<<(uint(aC)%64)) | (j(v(aF)>>(uint(aC)%64))&aB | j(v(aF)>>(uint(aA)%64))&az | (j(v(aF)>>(uint(ay)%64))&ax | j(v(aF)>>(uint(aw)%64))))
	if y == 0 {
		goto at
	}
	if v(cB) < v(cC) {
		c = g
		goto a
	}
	if v(cD) <= v(cA) {
		goto c
	}
	c = g
	goto a
B:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	cw = ak<<(uint(al)%64) | ak&am<<(uint(an)%64) | (ak&ao<<(uint(ap)%64) | ak&aq<<(uint(ar)%64)) | (j(v(ak)>>(uint(ar)%64))&aq | j(v(ak)>>(uint(ap)%64))&ao | (j(v(ak)>>(uint(an)%64))&am | j(v(ak)>>(uint(al)%64))))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	cx = as<<(uint(al)%64) | as&am<<(uint(an)%64) | (as&ao<<(uint(ap)%64) | as&aq<<(uint(ar)%64)) | (j(v(as)>>(uint(ar)%64))&aq | j(v(as)>>(uint(ap)%64))&ao | (j(v(as)>>(uint(an)%64))&am | j(v(as)>>(uint(al)%64))))
	at = *J(p.Add(a, u(k)))
	cy = at<<(uint(al)%64) | at&am<<(uint(an)%64) | (at&ao<<(uint(ap)%64) | at&aq<<(uint(ar)%64)) | (j(v(at)>>(uint(ar)%64))&aq | j(v(at)>>(uint(ap)%64))&ao | (j(v(at)>>(uint(an)%64))&am | j(v(at)>>(uint(al)%64))))
	au = *J(p.Add(a, u(l)))
	cz = au<<(uint(al)%64) | au&am<<(uint(an)%64) | (au&ao<<(uint(ap)%64) | au&aq<<(uint(ar)%64)) | (j(v(au)>>(uint(ar)%64))&aq | j(v(au)>>(uint(ap)%64))&ao | (j(v(au)>>(uint(an)%64))&am | j(v(au)>>(uint(al)%64))))
	if y == 0 {
		goto au
	}
	if cx < cy {
		c = g
		goto a
	}
	if cz <= cw {
		goto c
	}
	c = g
	goto a
A:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	R = 24
	T = 65280
	V = 8
	bY = dc<<(uint(R)%32) | dc&T<<(uint(V)%32) | (i(u(dc)>>(uint(V)%32))&T | i(u(dc)>>(uint(R)%32)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bZ = dd<<(uint(R)%32) | dd&T<<(uint(V)%32) | (i(u(dd)>>(uint(V)%32))&T | i(u(dd)>>(uint(R)%32)))
	de = *I(p.Add(a, u(k)))
	b0 = de<<(uint(R)%32) | de&T<<(uint(V)%32) | (i(u(de)>>(uint(V)%32))&T | i(u(de)>>(uint(R)%32)))
	df = *I(p.Add(a, u(l)))
	b1 = df<<(uint(R)%32) | df&T<<(uint(V)%32) | (i(u(df)>>(uint(V)%32))&T | i(u(df)>>(uint(R)%32)))
	if y == 0 {
		goto av
	}
	if u(bZ) < u(b0) {
		c = g
		goto a
	}
	if u(b1) <= u(bY) {
		goto c
	}
	c = g
	goto a
w:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	O = 24
	P = 65280
	Q = 8
	bU = c8<<(uint(O)%32) | c8&P<<(uint(Q)%32) | (i(u(c8)>>(uint(Q)%32))&P | i(u(c8)>>(uint(O)%32)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bV = c9<<(uint(O)%32) | c9&P<<(uint(Q)%32) | (i(u(c9)>>(uint(Q)%32))&P | i(u(c9)>>(uint(O)%32)))
	da = *I(p.Add(a, u(k)))
	bW = da<<(uint(O)%32) | da&P<<(uint(Q)%32) | (i(u(da)>>(uint(Q)%32))&P | i(u(da)>>(uint(O)%32)))
	db = *I(p.Add(a, u(l)))
	bX = db<<(uint(O)%32) | db&P<<(uint(Q)%32) | (i(u(db)>>(uint(Q)%32))&P | i(u(db)>>(uint(O)%32)))
	if y == 0 {
		goto aw
	}
	if bV < bW {
		c = g
		goto a
	}
	if bX <= bU {
		goto c
	}
	c = g
	goto a
E:
	f0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	c6 = 8
	f1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	f2 = i(*B(p.Add(a, v(u(k))+3)))
	c7 = 16
	bQ = f0<<(uint(c6)%32) | f1 | f2<<(uint(c7)%32)
	f3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	f4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	f5 = i(*B(p.Add(a, v(u(l))+3)))
	bR = f3<<(uint(c6)%32) | f4 | f5<<(uint(c7)%32)
	f6 = i(*B(p.Add(a, v(u(k))+1)))
	f7 = i(*B(p.Add(a, v(u(k))+2)))
	f8 = i(*B(p.Add(a, u(k))))
	bS = f6<<(uint(c6)%32) | f7 | f8<<(uint(c7)%32)
	f9 = i(*B(p.Add(a, v(u(l))+1)))
	ga = i(*B(p.Add(a, v(u(l))+2)))
	gb = i(*B(p.Add(a, u(l))))
	bT = f9<<(uint(c6)%32) | ga | gb<<(uint(c7)%32)
	if y == 0 {
		goto ax
	}
	if u(bQ) < u(bT) {
		c = g
		goto a
	}
	if u(bS) <= u(bR) {
		goto c
	}
	c = g
	goto a
D:
	et = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	fS = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 5, 1))))
	fT = i(*B(p.Add(a, v(u(k))+4)))
	eu = et&255<<16 | fS | fT<<8
	if et < 0 {
		goto ay
	}
	br = eu
az:
	ev = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	fU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	fV = i(*B(p.Add(a, v(u(l))+4)))
	ew = ev&255<<16 | fU | fV<<8
	if ev < 0 {
		goto aA
	}
	bs = ew
aB:
	ex = i(*S(p.Add(a, u(k))))
	fW = i(*B(p.Add(a, v(u(k))+2)))
	fX = i(*B(p.Add(a, v(u(k))+1)))
	ey = ex&255<<16 | fW | fX<<8
	if ex < 0 {
		goto aC
	}
	bt = ey
aD:
	ez = i(*S(p.Add(a, u(l))))
	fY = i(*B(p.Add(a, v(u(l))+2)))
	fZ = i(*B(p.Add(a, v(u(l))+1)))
	eA = ez&255<<16 | fY | fZ<<8
	if ez < 0 {
		goto aE
	}
	bu = eA
aF:
	if y == 0 {
		goto aG
	}
	if bs < bt {
		c = g
		goto a
	}
	if bu <= br {
		goto c
	}
	c = g
	goto a
z:
	ef = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	N = 8
	bM = ef<<(uint(N)%32) | i(u(ef)>>(uint(N)%32))
	eg = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	bN = eg<<(uint(N)%32) | i(u(eg)>>(uint(N)%32))
	eh = i(*H(p.Add(a, u(k))))
	bO = eh<<(uint(N)%32) | i(u(eh)>>(uint(N)%32))
	ei = i(*H(p.Add(a, u(l))))
	bP = ei<<(uint(N)%32) | i(u(ei)>>(uint(N)%32))
	if y == 0 {
		goto aH
	}
	ej = 65535
	if u(bN&ej) < u(bO&ej) {
		c = g
		goto a
	}
	ek = 65535
	if u(bP&ek) <= u(bM&ek) {
		goto c
	}
	c = g
	goto a
v:
	eb = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	L = 8
	bI = base.I32_extend16_s(eb<<(uint(L)%32) | i(u(eb)>>(uint(L)%32)))
	ec = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	bJ = base.I32_extend16_s(ec<<(uint(L)%32) | i(u(ec)>>(uint(L)%32)))
	ed = i(*H(p.Add(a, u(k))))
	bK = base.I32_extend16_s(ed<<(uint(L)%32) | i(u(ed)>>(uint(L)%32)))
	ee = i(*H(p.Add(a, u(l))))
	bL = base.I32_extend16_s(ee<<(uint(L)%32) | i(u(ee)>>(uint(L)%32)))
	if y == 0 {
		goto aI
	}
	if bJ < bK {
		c = g
		goto a
	}
	if bL <= bI {
		goto c
	}
	c = g
	goto a
u:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	bG = i(*B(p.Add(a, u(k))))
	bH = i(*B(p.Add(a, u(l))))
	if y == 0 {
		goto aJ
	}
	d1 = 255
	if u(bF&d1) < u(bG&d1) {
		c = g
		goto a
	}
	d2 = 255
	if u(bH&d2) <= u(bE&d2) {
		goto c
	}
	c = g
	goto a
F:
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	bC = i(*S(p.Add(a, u(k))))
	bD = i(*S(p.Add(a, u(l))))
	if y == 0 {
		goto aK
	}
	if bB < bC {
		c = g
		goto a
	}
	if bD <= bA {
		goto c
	}
	c = g
	goto a
aK:
	if x == 0 {
		goto aL
	}
	if bD < bC {
		c = g
		goto a
	}
	if bB <= bA {
		goto c
	}
	c = g
	goto a
aL:
	if w == 0 {
		goto aM
	}
	if bC < bD {
		c = g
		goto a
	}
	if bA <= bB {
		goto c
	}
	c = g
	goto a
aM:
	if t == 0 {
		goto aN
	}
	if bD != bC {
		c = g
		goto a
	}
	if bB == bA {
		goto c
	}
	c = g
	goto a
aN:
	if s == 0 {
		goto c
	}
	if bB < bC {
		goto c
	}
	if bA < bD {
		goto c
	}
	c = g
	goto a
aJ:
	if x == 0 {
		goto aO
	}
	d3 = 255
	if u(bH&d3) < u(bG&d3) {
		c = g
		goto a
	}
	d4 = 255
	if u(bF&d4) <= u(bE&d4) {
		goto c
	}
	c = g
	goto a
aO:
	if w == 0 {
		goto aP
	}
	d5 = 255
	if u(bG&d5) < u(bH&d5) {
		c = g
		goto a
	}
	d6 = 255
	if u(bE&d6) <= u(bF&d6) {
		goto c
	}
	c = g
	goto a
aP:
	if t == 0 {
		goto aQ
	}
	d7 = 255
	if bH&d7 != bG&d7 {
		c = g
		goto a
	}
	d8 = 255
	if bF&d8 == bE&d8 {
		goto c
	}
	c = g
	goto a
aQ:
	if s == 0 {
		goto c
	}
	d9 = 255
	if u(bF&d9) < u(bG&d9) {
		goto c
	}
	ea = 255
	if u(bE&ea) < u(bH&ea) {
		goto c
	}
	c = g
	goto a
aI:
	if x == 0 {
		goto aR
	}
	if bL < bK {
		c = g
		goto a
	}
	if bJ <= bI {
		goto c
	}
	c = g
	goto a
aR:
	if w == 0 {
		goto aS
	}
	if bK < bL {
		c = g
		goto a
	}
	if bI <= bJ {
		goto c
	}
	c = g
	goto a
aS:
	if t == 0 {
		goto aT
	}
	if bL != bK {
		c = g
		goto a
	}
	if bJ == bI {
		goto c
	}
	c = g
	goto a
aT:
	if s == 0 {
		goto c
	}
	if bJ < bK {
		goto c
	}
	if bI < bL {
		goto c
	}
	c = g
	goto a
aH:
	if x == 0 {
		goto aU
	}
	el = 65535
	if u(bP&el) < u(bO&el) {
		c = g
		goto a
	}
	em = 65535
	if u(bN&em) <= u(bM&em) {
		goto c
	}
	c = g
	goto a
aU:
	if w == 0 {
		goto aV
	}
	en = 65535
	if u(bO&en) < u(bP&en) {
		c = g
		goto a
	}
	eo = 65535
	if u(bM&eo) <= u(bN&eo) {
		goto c
	}
	c = g
	goto a
aV:
	if t == 0 {
		goto aW
	}
	ep = 65535
	if bP&ep != bO&ep {
		c = g
		goto a
	}
	eq = 65535
	if bN&eq == bM&eq {
		goto c
	}
	c = g
	goto a
aW:
	if s == 0 {
		goto c
	}
	er = 65535
	if u(bN&er) < u(bO&er) {
		goto c
	}
	es = 65535
	if u(bM&es) < u(bP&es) {
		goto c
	}
	c = g
	goto a
ay:
	br = eu | -16777216
	goto az
aA:
	bs = ew | -16777216
	goto aB
aC:
	bt = ey | -16777216
	goto aD
aE:
	bu = eA | -16777216
	goto aF
aG:
	if x == 0 {
		goto aX
	}
	if bu < bt {
		c = g
		goto a
	}
	if bs <= br {
		goto c
	}
	c = g
	goto a
aX:
	if w == 0 {
		goto aY
	}
	if bt < bu {
		c = g
		goto a
	}
	if br <= bs {
		goto c
	}
	c = g
	goto a
aY:
	if t == 0 {
		goto aZ
	}
	if bu != bt {
		c = g
		goto a
	}
	if bs == br {
		goto c
	}
	c = g
	goto a
aZ:
	if s == 0 {
		goto c
	}
	if bs < bt {
		goto c
	}
	if br < bu {
		goto c
	}
	c = g
	goto a
ax:
	if x == 0 {
		goto a0
	}
	if u(bT) < u(bS) {
		c = g
		goto a
	}
	if u(bR) <= u(bQ) {
		goto c
	}
	c = g
	goto a
a0:
	if w == 0 {
		goto a1
	}
	if u(bS) < u(bT) {
		c = g
		goto a
	}
	if u(bQ) <= u(bR) {
		goto c
	}
	c = g
	goto a
a1:
	if t == 0 {
		goto a2
	}
	if bT != bS {
		c = g
		goto a
	}
	if bR == bQ {
		goto c
	}
	c = g
	goto a
a2:
	if s == 0 {
		goto c
	}
	if u(bQ) < u(bT) {
		goto c
	}
	if u(bR) < u(bS) {
		goto c
	}
	c = g
	goto a
aw:
	if x == 0 {
		goto a3
	}
	if bX < bW {
		c = g
		goto a
	}
	if bV <= bU {
		goto c
	}
	c = g
	goto a
a3:
	if w == 0 {
		goto a4
	}
	if bW < bX {
		c = g
		goto a
	}
	if bU <= bV {
		goto c
	}
	c = g
	goto a
a4:
	if t == 0 {
		goto a5
	}
	if bX != bW {
		c = g
		goto a
	}
	if bV == bU {
		goto c
	}
	c = g
	goto a
a5:
	if s == 0 {
		goto c
	}
	if bV < bW {
		goto c
	}
	if bU < bX {
		goto c
	}
	c = g
	goto a
av:
	if x == 0 {
		goto a6
	}
	if u(b1) < u(b0) {
		c = g
		goto a
	}
	if u(bZ) <= u(bY) {
		goto c
	}
	c = g
	goto a
a6:
	if w == 0 {
		goto a7
	}
	if u(b0) < u(b1) {
		c = g
		goto a
	}
	if u(bY) <= u(bZ) {
		goto c
	}
	c = g
	goto a
a7:
	if t == 0 {
		goto a8
	}
	if b1 != b0 {
		c = g
		goto a
	}
	if bZ == bY {
		goto c
	}
	c = g
	goto a
a8:
	if s == 0 {
		goto c
	}
	if u(bZ) < u(b0) {
		goto c
	}
	if u(bY) < u(b1) {
		goto c
	}
	c = g
	goto a
au:
	if x == 0 {
		goto a9
	}
	if cz < cy {
		c = g
		goto a
	}
	if cx <= cw {
		goto c
	}
	c = g
	goto a
a9:
	if w == 0 {
		goto ba
	}
	if cy < cz {
		c = g
		goto a
	}
	if cw <= cx {
		goto c
	}
	c = g
	goto a
ba:
	if t == 0 {
		goto bb
	}
	if cz != cy {
		c = g
		goto a
	}
	if cx == cw {
		goto c
	}
	c = g
	goto a
bb:
	if s == 0 {
		goto c
	}
	if cx < cy {
		goto c
	}
	if cw < cz {
		goto c
	}
	c = g
	goto a
at:
	if x == 0 {
		goto bc
	}
	if v(cD) < v(cC) {
		c = g
		goto a
	}
	if v(cB) <= v(cA) {
		goto c
	}
	c = g
	goto a
bc:
	if w == 0 {
		goto bd
	}
	if v(cC) < v(cD) {
		c = g
		goto a
	}
	if v(cA) <= v(cB) {
		goto c
	}
	c = g
	goto a
bd:
	if t == 0 {
		goto be
	}
	if cD != cC {
		c = g
		goto a
	}
	if cB == cA {
		goto c
	}
	c = g
	goto a
be:
	if s == 0 {
		goto c
	}
	if v(cB) < v(cC) {
		goto c
	}
	if v(cA) < v(cD) {
		goto c
	}
	c = g
	goto a
as:
	if x == 0 {
		goto bf
	}
	if base.F32_gt(cO, cP) != 0 {
		c = g
		goto a
	}
	if base.F32_lt(cM, cN) == 0 {
		goto c
	}
	c = g
	goto a
bf:
	if w == 0 {
		goto bg
	}
	if base.F32_gt(cP, cO) != 0 {
		c = g
		goto a
	}
	if base.F32_lt(cN, cM) == 0 {
		goto c
	}
	c = g
	goto a
bg:
	if t == 0 {
		goto bh
	}
	if base.F32_ne(cP, cO) != 0 {
		c = g
		goto a
	}
	if base.F32_eq(cN, cM) != 0 {
		goto c
	}
	c = g
	goto a
bh:
	if s == 0 {
		goto c
	}
	if base.F32_le(cO, cN) == 0 {
		goto c
	}
	if base.F32_le(cP, cM) == 0 {
		goto c
	}
	c = g
	goto a
ar:
	if x == 0 {
		goto bi
	}
	if base.F64_gt(cW, cX) != 0 {
		c = g
		goto a
	}
	if base.F64_lt(cU, cV) == 0 {
		goto c
	}
	c = g
	goto a
bi:
	if w == 0 {
		goto bj
	}
	if base.F64_gt(cX, cW) != 0 {
		c = g
		goto a
	}
	if base.F64_lt(cV, cU) == 0 {
		goto c
	}
	c = g
	goto a
bj:
	if t == 0 {
		goto bk
	}
	if base.F64_ne(cX, cW) != 0 {
		c = g
		goto a
	}
	if base.F64_eq(cV, cU) != 0 {
		goto c
	}
	c = g
	goto a
bk:
	if s == 0 {
		goto c
	}
	if base.F64_le(cW, cV) == 0 {
		goto c
	}
	if base.F64_le(cX, cU) != 0 {
		c = g
		goto a
	}
	goto c
aq:
	c = eG - eH
	goto a
O:
	*I(p.Add(a, v(u(l0))+616)) = l5
	dU = bp
	goto i
G:
	he = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	fy = he << 10
	goto N
H:
	hc = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	hd = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	bq = hc<<18 | hd<<10
	goto f
I:
	g9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	ha = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	hb = j(*B(p.Add(a, u(q))))
	bq = g9<<18 | ha<<10 | hb<<26
	goto f
J:
	g5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	g6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	g7 = j(*B(p.Add(a, v(u(q))+1)))
	g8 = j(*B(p.Add(a, u(q))))
	bq = g5<<18 | g6<<10 | g7<<26 | g8<<34
	goto f
K:
	g0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	g1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	g2 = j(*B(p.Add(a, v(u(q))+2)))
	g3 = j(*B(p.Add(a, v(u(q))+1)))
	g4 = j(*B(p.Add(a, u(q))))
	bq = g0<<18 | g1<<10 | g2<<26 | g3<<34 | g4<<42
	goto f
L:
	gU = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	gV = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))))
	gW = j(*B(p.Add(a, v(u(q))+3)))
	gX = j(*B(p.Add(a, v(u(q))+2)))
	gY = j(*B(p.Add(a, v(u(q))+1)))
	gZ = j(*B(p.Add(a, u(q))))
	bq = gU<<18 | gV<<10 | gW<<26 | gX<<34 | gY<<42 | gZ<<50
	goto f
M:
	gN = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))))
	gO = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	gP = j(*B(p.Add(a, v(u(q))+4)))
	gQ = j(*B(p.Add(a, v(u(q))+3)))
	gR = j(*B(p.Add(a, v(u(q))+2)))
	gS = j(*B(p.Add(a, v(u(q))+1)))
	gT = j(*B(p.Add(a, u(q))))
	bq = gN<<18 | gO<<10 | gP<<26 | gQ<<34 | gR<<42 | gS<<50 | gT<<58
	goto f
ad:
	gK = *I(p.Add(a, u(l0)))
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(gK)), 296, 4)))
	dU = gL
	goto i
j:
	dN = 0
	if l2&16384 == dN {
		e = dN
		goto b
	}
	gC = i(*H(p.Add(a, base.MemoryEA(m, v(u(dK)), 16, 2))))
	dO = dL
	dP = dM
	fq = gC
bl:
	fr = i(*B(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 1))))
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 1))))
	if fr != fs {
		goto bm
	}
	ft = 1
	fu = fq + -1
	if fu != 0 {
		dO = dO + ft
		dP = dP + ft
		fq = fu
		goto bl
	}
	e = dN
	goto b
Q:
	dK = b2
	dL = n
	dM = o
	goto j
d:
	fm = b2 + 56
	gB = i(*H(p.Add(a, base.MemoryEA(m, v(u(b2+16)), 0, 2))))
	dJ = gB << 1
	fn = n + dJ
	fo = o + dJ
	fp = eL - dJ
	if 0 < fp {
		b2 = fm
		n = fn
		o = fo
		eL = fp
		goto P
	}
	dK = fm
	dL = fn
	dM = fo
	goto j
V:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	be = 56
	bf = 65280
	bg = 40
	bh = 16711680
	bi = 24
	bj = 4278190080
	bk = 8
	cY = base.F64_reinterpret_i64(bd<<(uint(be)%64) | bd&bf<<(uint(bg)%64) | (bd&bh<<(uint(bi)%64) | bd&bj<<(uint(bk)%64)) | (j(v(bd)>>(uint(bk)%64))&bj | j(v(bd)>>(uint(bi)%64))&bh | (j(v(bd)>>(uint(bg)%64))&bf | j(v(bd)>>(uint(be)%64)))))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	cZ = base.F64_reinterpret_i64(bl<<(uint(be)%64) | bl&bf<<(uint(bg)%64) | (bl&bh<<(uint(bi)%64) | bl&bj<<(uint(bk)%64)) | (j(v(bl)>>(uint(bk)%64))&bj | j(v(bl)>>(uint(bi)%64))&bh | (j(v(bl)>>(uint(bg)%64))&bf | j(v(bl)>>(uint(be)%64)))))
	bm = *J(p.Add(a, u(n)))
	c0 = base.F64_reinterpret_i64(bm<<(uint(be)%64) | bm&bf<<(uint(bg)%64) | (bm&bh<<(uint(bi)%64) | bm&bj<<(uint(bk)%64)) | (j(v(bm)>>(uint(bk)%64))&bj | j(v(bm)>>(uint(bi)%64))&bh | (j(v(bm)>>(uint(bg)%64))&bf | j(v(bm)>>(uint(be)%64)))))
	bn = *J(p.Add(a, u(o)))
	c1 = base.F64_reinterpret_i64(bn<<(uint(be)%64) | bn&bf<<(uint(bg)%64) | (bn&bh<<(uint(bi)%64) | bn&bj<<(uint(bk)%64)) | (j(v(bn)>>(uint(bk)%64))&bj | j(v(bn)>>(uint(bi)%64))&bh | (j(v(bn)>>(uint(bg)%64))&bf | j(v(bn)>>(uint(be)%64)))))
	if E == 0 {
		goto bn
	}
	if base.F64_gt(c0, cZ) != 0 {
		e = h
		goto b
	}
	if base.F64_gt(c1, cY) == 0 {
		goto d
	}
	e = h
	goto b
U:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ah = 24
	ai = 65280
	aj = 8
	cQ = base.F32_reinterpret_i32(du<<(uint(ah)%32) | du&ai<<(uint(aj)%32) | (i(u(du)>>(uint(aj)%32))&ai | i(u(du)>>(uint(ah)%32))))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	cR = base.F32_reinterpret_i32(dv<<(uint(ah)%32) | dv&ai<<(uint(aj)%32) | (i(u(dv)>>(uint(aj)%32))&ai | i(u(dv)>>(uint(ah)%32))))
	dw = *I(p.Add(a, u(n)))
	cS = base.F32_reinterpret_i32(dw<<(uint(ah)%32) | dw&ai<<(uint(aj)%32) | (i(u(dw)>>(uint(aj)%32))&ai | i(u(dw)>>(uint(ah)%32))))
	dx = *I(p.Add(a, u(o)))
	cT = base.F32_reinterpret_i32(dx<<(uint(ah)%32) | dx&ai<<(uint(aj)%32) | (i(u(dx)>>(uint(aj)%32))&ai | i(u(dx)>>(uint(ah)%32))))
	if E == 0 {
		goto bo
	}
	if base.F32_gt(cS, cR) != 0 {
		e = h
		goto b
	}
	if base.F32_gt(cT, cQ) == 0 {
		goto d
	}
	e = h
	goto b
Z:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	a3 = 56
	a4 = 65280
	a5 = 40
	a6 = 16711680
	a7 = 24
	a8 = 4278190080
	a9 = 8
	cI = a2<<(uint(a3)%64) | a2&a4<<(uint(a5)%64) | (a2&a6<<(uint(a7)%64) | a2&a8<<(uint(a9)%64)) | (j(v(a2)>>(uint(a9)%64))&a8 | j(v(a2)>>(uint(a7)%64))&a6 | (j(v(a2)>>(uint(a5)%64))&a4 | j(v(a2)>>(uint(a3)%64))))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	cJ = ba<<(uint(a3)%64) | ba&a4<<(uint(a5)%64) | (ba&a6<<(uint(a7)%64) | ba&a8<<(uint(a9)%64)) | (j(v(ba)>>(uint(a9)%64))&a8 | j(v(ba)>>(uint(a7)%64))&a6 | (j(v(ba)>>(uint(a5)%64))&a4 | j(v(ba)>>(uint(a3)%64))))
	bb = *J(p.Add(a, u(n)))
	cK = bb<<(uint(a3)%64) | bb&a4<<(uint(a5)%64) | (bb&a6<<(uint(a7)%64) | bb&a8<<(uint(a9)%64)) | (j(v(bb)>>(uint(a9)%64))&a8 | j(v(bb)>>(uint(a7)%64))&a6 | (j(v(bb)>>(uint(a5)%64))&a4 | j(v(bb)>>(uint(a3)%64))))
	bc = *J(p.Add(a, u(o)))
	cL = bc<<(uint(a3)%64) | bc&a4<<(uint(a5)%64) | (bc&a6<<(uint(a7)%64) | bc&a8<<(uint(a9)%64)) | (j(v(bc)>>(uint(a9)%64))&a8 | j(v(bc)>>(uint(a7)%64))&a6 | (j(v(bc)>>(uint(a5)%64))&a4 | j(v(bc)>>(uint(a3)%64))))
	if E == 0 {
		goto bp
	}
	if v(cJ) < v(cK) {
		e = h
		goto b
	}
	if v(cL) <= v(cI) {
		goto d
	}
	e = h
	goto b
Y:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	cE = aR<<(uint(aS)%64) | aR&aT<<(uint(aU)%64) | (aR&aV<<(uint(aW)%64) | aR&aX<<(uint(aY)%64)) | (j(v(aR)>>(uint(aY)%64))&aX | j(v(aR)>>(uint(aW)%64))&aV | (j(v(aR)>>(uint(aU)%64))&aT | j(v(aR)>>(uint(aS)%64))))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	cF = aZ<<(uint(aS)%64) | aZ&aT<<(uint(aU)%64) | (aZ&aV<<(uint(aW)%64) | aZ&aX<<(uint(aY)%64)) | (j(v(aZ)>>(uint(aY)%64))&aX | j(v(aZ)>>(uint(aW)%64))&aV | (j(v(aZ)>>(uint(aU)%64))&aT | j(v(aZ)>>(uint(aS)%64))))
	a0 = *J(p.Add(a, u(n)))
	cG = a0<<(uint(aS)%64) | a0&aT<<(uint(aU)%64) | (a0&aV<<(uint(aW)%64) | a0&aX<<(uint(aY)%64)) | (j(v(a0)>>(uint(aY)%64))&aX | j(v(a0)>>(uint(aW)%64))&aV | (j(v(a0)>>(uint(aU)%64))&aT | j(v(a0)>>(uint(aS)%64))))
	a1 = *J(p.Add(a, u(o)))
	cH = a1<<(uint(aS)%64) | a1&aT<<(uint(aU)%64) | (a1&aV<<(uint(aW)%64) | a1&aX<<(uint(aY)%64)) | (j(v(a1)>>(uint(aY)%64))&aX | j(v(a1)>>(uint(aW)%64))&aV | (j(v(a1)>>(uint(aU)%64))&aT | j(v(a1)>>(uint(aS)%64))))
	if E == 0 {
		goto bq
	}
	if cF < cG {
		e = h
		goto b
	}
	if cH <= cE {
		goto d
	}
	e = h
	goto b
X:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ae = 24
	af = 65280
	ag = 8
	cr = dq<<(uint(ae)%32) | dq&af<<(uint(ag)%32) | (i(u(dq)>>(uint(ag)%32))&af | i(u(dq)>>(uint(ae)%32)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	cs = dr<<(uint(ae)%32) | dr&af<<(uint(ag)%32) | (i(u(dr)>>(uint(ag)%32))&af | i(u(dr)>>(uint(ae)%32)))
	ds = *I(p.Add(a, u(n)))
	ct = ds<<(uint(ae)%32) | ds&af<<(uint(ag)%32) | (i(u(ds)>>(uint(ag)%32))&af | i(u(ds)>>(uint(ae)%32)))
	dt = *I(p.Add(a, u(o)))
	cu = dt<<(uint(ae)%32) | dt&af<<(uint(ag)%32) | (i(u(dt)>>(uint(ag)%32))&af | i(u(dt)>>(uint(ae)%32)))
	if E == 0 {
		goto br
	}
	if u(cs) < u(ct) {
		e = h
		goto b
	}
	if u(cu) <= u(cr) {
		goto d
	}
	e = h
	goto b
T:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ab = 24
	ac = 65280
	ad = 8
	cn = dm<<(uint(ab)%32) | dm&ac<<(uint(ad)%32) | (i(u(dm)>>(uint(ad)%32))&ac | i(u(dm)>>(uint(ab)%32)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	co = dn<<(uint(ab)%32) | dn&ac<<(uint(ad)%32) | (i(u(dn)>>(uint(ad)%32))&ac | i(u(dn)>>(uint(ab)%32)))
	do = *I(p.Add(a, u(n)))
	cp = do<<(uint(ab)%32) | do&ac<<(uint(ad)%32) | (i(u(do)>>(uint(ad)%32))&ac | i(u(do)>>(uint(ab)%32)))
	dp = *I(p.Add(a, u(o)))
	cq = dp<<(uint(ab)%32) | dp&ac<<(uint(ad)%32) | (i(u(dp)>>(uint(ad)%32))&ac | i(u(dp)>>(uint(ab)%32)))
	if E == 0 {
		goto bs
	}
	if co < cp {
		e = h
		goto b
	}
	if cq <= cn {
		goto d
	}
	e = h
	goto b
ab:
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	dk = 8
	gq = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	gr = i(*B(p.Add(a, v(u(n))+3)))
	dl = 16
	cj = gp<<(uint(dk)%32) | gq | gr<<(uint(dl)%32)
	gs = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	gt = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	gu = i(*B(p.Add(a, v(u(o))+3)))
	ck = gs<<(uint(dk)%32) | gt | gu<<(uint(dl)%32)
	gv = i(*B(p.Add(a, v(u(n))+1)))
	gw = i(*B(p.Add(a, v(u(n))+2)))
	gx = i(*B(p.Add(a, u(n))))
	cl = gv<<(uint(dk)%32) | gw | gx<<(uint(dl)%32)
	gy = i(*B(p.Add(a, v(u(o))+1)))
	gz = i(*B(p.Add(a, v(u(o))+2)))
	gA = i(*B(p.Add(a, u(o))))
	cm = gy<<(uint(dk)%32) | gz | gA<<(uint(dl)%32)
	if E == 0 {
		goto bt
	}
	if u(cj) < u(cm) {
		e = h
		goto b
	}
	if u(cl) <= u(ck) {
		goto d
	}
	e = h
	goto b
aa:
	fe = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	gg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	gh = i(*B(p.Add(a, v(u(n))+4)))
	ff = fe&255<<16 | gg | gh<<8
	if fe < 0 {
		goto bu
	}
	bv = ff
bv:
	fg = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	gi = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	gj = i(*B(p.Add(a, v(u(o))+4)))
	fh = fg&255<<16 | gi | gj<<8
	if fg < 0 {
		goto bw
	}
	bw = fh
bx:
	fi = i(*S(p.Add(a, u(n))))
	gk = i(*B(p.Add(a, v(u(n))+2)))
	gl = i(*B(p.Add(a, v(u(n))+1)))
	fj = fi&255<<16 | gk | gl<<8
	if fi < 0 {
		goto by
	}
	bx = fj
bz:
	fk = i(*S(p.Add(a, u(o))))
	gm = i(*B(p.Add(a, v(u(o))+2)))
	gn = i(*B(p.Add(a, v(u(o))+1)))
	fl = fk&255<<16 | gm | gn<<8
	if fk < 0 {
		goto bA
	}
	by = fl
bB:
	if E == 0 {
		goto bC
	}
	if bw < bx {
		e = h
		goto b
	}
	if by <= bv {
		goto d
	}
	e = h
	goto b
W:
	e0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	aa = 8
	cf = e0<<(uint(aa)%32) | i(u(e0)>>(uint(aa)%32))
	e1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))))
	cg = e1<<(uint(aa)%32) | i(u(e1)>>(uint(aa)%32))
	e2 = i(*H(p.Add(a, u(n))))
	ch = e2<<(uint(aa)%32) | i(u(e2)>>(uint(aa)%32))
	e3 = i(*H(p.Add(a, u(o))))
	ci = e3<<(uint(aa)%32) | i(u(e3)>>(uint(aa)%32))
	if E == 0 {
		goto bD
	}
	e4 = 65535
	if u(cg&e4) < u(ch&e4) {
		e = h
		goto b
	}
	e5 = 65535
	if u(ci&e5) <= u(cf&e5) {
		goto d
	}
	e = h
	goto b
S:
	eW = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	Z = 8
	cb = base.I32_extend16_s(eW<<(uint(Z)%32) | i(u(eW)>>(uint(Z)%32)))
	eX = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))))
	cc = base.I32_extend16_s(eX<<(uint(Z)%32) | i(u(eX)>>(uint(Z)%32)))
	eY = i(*H(p.Add(a, u(n))))
	cd = base.I32_extend16_s(eY<<(uint(Z)%32) | i(u(eY)>>(uint(Z)%32)))
	eZ = i(*H(p.Add(a, u(o))))
	ce = base.I32_extend16_s(eZ<<(uint(Z)%32) | i(u(eZ)>>(uint(Z)%32)))
	if E == 0 {
		goto bE
	}
	if cc < cd {
		e = h
		goto b
	}
	if ce <= cb {
		goto d
	}
	e = h
	goto b
R:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	b9 = i(*B(p.Add(a, u(n))))
	ca = i(*B(p.Add(a, u(o))))
	if E == 0 {
		goto bF
	}
	eM = 255
	if u(b8&eM) < u(b9&eM) {
		e = h
		goto b
	}
	eN = 255
	if u(ca&eN) <= u(b7&eN) {
		goto d
	}
	e = h
	goto b
ac:
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	b5 = i(*S(p.Add(a, u(n))))
	b6 = i(*S(p.Add(a, u(o))))
	if E == 0 {
		goto bG
	}
	if b4 < b5 {
		e = h
		goto b
	}
	if b6 <= b3 {
		goto d
	}
	e = h
	goto b
bG:
	if D == 0 {
		goto bH
	}
	if b6 < b5 {
		e = h
		goto b
	}
	if b4 <= b3 {
		goto d
	}
	e = h
	goto b
bH:
	if C == 0 {
		goto bI
	}
	if b5 < b6 {
		e = h
		goto b
	}
	if b3 <= b4 {
		goto d
	}
	e = h
	goto b
bI:
	if A == 0 {
		goto bJ
	}
	if b6 != b5 {
		e = h
		goto b
	}
	if b4 == b3 {
		goto d
	}
	e = h
	goto b
bJ:
	if z == 0 {
		goto d
	}
	if b4 < b5 {
		goto d
	}
	if b3 < b6 {
		goto d
	}
	e = h
	goto b
bF:
	if D == 0 {
		goto bK
	}
	eO = 255
	if u(ca&eO) < u(b9&eO) {
		e = h
		goto b
	}
	eP = 255
	if u(b8&eP) <= u(b7&eP) {
		goto d
	}
	e = h
	goto b
bK:
	if C == 0 {
		goto bL
	}
	eQ = 255
	if u(b9&eQ) < u(ca&eQ) {
		e = h
		goto b
	}
	eR = 255
	if u(b7&eR) <= u(b8&eR) {
		goto d
	}
	e = h
	goto b
bL:
	if A == 0 {
		goto bM
	}
	eS = 255
	if ca&eS != b9&eS {
		e = h
		goto b
	}
	eT = 255
	if b8&eT == b7&eT {
		goto d
	}
	e = h
	goto b
bM:
	if z == 0 {
		goto d
	}
	eU = 255
	if u(b8&eU) < u(b9&eU) {
		goto d
	}
	eV = 255
	if u(b7&eV) < u(ca&eV) {
		goto d
	}
	e = h
	goto b
bE:
	if D == 0 {
		goto bN
	}
	if ce < cd {
		e = h
		goto b
	}
	if cc <= cb {
		goto d
	}
	e = h
	goto b
bN:
	if C == 0 {
		goto bO
	}
	if cd < ce {
		e = h
		goto b
	}
	if cb <= cc {
		goto d
	}
	e = h
	goto b
bO:
	if A == 0 {
		goto bP
	}
	if ce != cd {
		e = h
		goto b
	}
	if cc == cb {
		goto d
	}
	e = h
	goto b
bP:
	if z == 0 {
		goto d
	}
	if cc < cd {
		goto d
	}
	if cb < ce {
		goto d
	}
	e = h
	goto b
bD:
	if D == 0 {
		goto bQ
	}
	e6 = 65535
	if u(ci&e6) < u(ch&e6) {
		e = h
		goto b
	}
	e7 = 65535
	if u(cg&e7) <= u(cf&e7) {
		goto d
	}
	e = h
	goto b
bQ:
	if C == 0 {
		goto bR
	}
	e8 = 65535
	if u(ch&e8) < u(ci&e8) {
		e = h
		goto b
	}
	e9 = 65535
	if u(cf&e9) <= u(cg&e9) {
		goto d
	}
	e = h
	goto b
bR:
	if A == 0 {
		goto bS
	}
	fa = 65535
	if ci&fa != ch&fa {
		e = h
		goto b
	}
	fb = 65535
	if cg&fb == cf&fb {
		goto d
	}
	e = h
	goto b
bS:
	if z == 0 {
		goto d
	}
	fc = 65535
	if u(cg&fc) < u(ch&fc) {
		goto d
	}
	fd = 65535
	if u(cf&fd) < u(ci&fd) {
		goto d
	}
	e = h
	goto b
bu:
	bv = ff | -16777216
	goto bv
bw:
	bw = fh | -16777216
	goto bx
by:
	bx = fj | -16777216
	goto bz
bA:
	by = fl | -16777216
	goto bB
bC:
	if D == 0 {
		goto bT
	}
	if by < bx {
		e = h
		goto b
	}
	if bw <= bv {
		goto d
	}
	e = h
	goto b
bT:
	if C == 0 {
		goto bU
	}
	if bx < by {
		e = h
		goto b
	}
	if bv <= bw {
		goto d
	}
	e = h
	goto b
bU:
	if A == 0 {
		goto bV
	}
	if by != bx {
		e = h
		goto b
	}
	if bw == bv {
		goto d
	}
	e = h
	goto b
bV:
	if z == 0 {
		goto d
	}
	if bw < bx {
		goto d
	}
	if bv < by {
		goto d
	}
	e = h
	goto b
bt:
	if D == 0 {
		goto bW
	}
	if u(cm) < u(cl) {
		e = h
		goto b
	}
	if u(ck) <= u(cj) {
		goto d
	}
	e = h
	goto b
bW:
	if C == 0 {
		goto bX
	}
	if u(cl) < u(cm) {
		e = h
		goto b
	}
	if u(cj) <= u(ck) {
		goto d
	}
	e = h
	goto b
bX:
	if A == 0 {
		goto bY
	}
	if cm != cl {
		e = h
		goto b
	}
	if ck == cj {
		goto d
	}
	e = h
	goto b
bY:
	if z == 0 {
		goto d
	}
	if u(cj) < u(cm) {
		goto d
	}
	if u(ck) < u(cl) {
		goto d
	}
	e = h
	goto b
bs:
	if D == 0 {
		goto bZ
	}
	if cq < cp {
		e = h
		goto b
	}
	if co <= cn {
		goto d
	}
	e = h
	goto b
bZ:
	if C == 0 {
		goto b0
	}
	if cp < cq {
		e = h
		goto b
	}
	if cn <= co {
		goto d
	}
	e = h
	goto b
b0:
	if A == 0 {
		goto b1
	}
	if cq != cp {
		e = h
		goto b
	}
	if co == cn {
		goto d
	}
	e = h
	goto b
b1:
	if z == 0 {
		goto d
	}
	if co < cp {
		goto d
	}
	if cn < cq {
		goto d
	}
	e = h
	goto b
br:
	if D == 0 {
		goto b2
	}
	if u(cu) < u(ct) {
		e = h
		goto b
	}
	if u(cs) <= u(cr) {
		goto d
	}
	e = h
	goto b
b2:
	if C == 0 {
		goto b3
	}
	if u(ct) < u(cu) {
		e = h
		goto b
	}
	if u(cr) <= u(cs) {
		goto d
	}
	e = h
	goto b
b3:
	if A == 0 {
		goto b4
	}
	if cu != ct {
		e = h
		goto b
	}
	if cs == cr {
		goto d
	}
	e = h
	goto b
b4:
	if z == 0 {
		goto d
	}
	if u(cs) < u(ct) {
		goto d
	}
	if u(cr) < u(cu) {
		goto d
	}
	e = h
	goto b
bq:
	if D == 0 {
		goto b5
	}
	if cH < cG {
		e = h
		goto b
	}
	if cF <= cE {
		goto d
	}
	e = h
	goto b
b5:
	if C == 0 {
		goto b6
	}
	if cG < cH {
		e = h
		goto b
	}
	if cE <= cF {
		goto d
	}
	e = h
	goto b
b6:
	if A == 0 {
		goto b7
	}
	if cH != cG {
		e = h
		goto b
	}
	if cF == cE {
		goto d
	}
	e = h
	goto b
b7:
	if z == 0 {
		goto d
	}
	if cF < cG {
		goto d
	}
	if cE < cH {
		goto d
	}
	e = h
	goto b
bp:
	if D == 0 {
		goto b8
	}
	if v(cL) < v(cK) {
		e = h
		goto b
	}
	if v(cJ) <= v(cI) {
		goto d
	}
	e = h
	goto b
b8:
	if C == 0 {
		goto b9
	}
	if v(cK) < v(cL) {
		e = h
		goto b
	}
	if v(cI) <= v(cJ) {
		goto d
	}
	e = h
	goto b
b9:
	if A == 0 {
		goto ca
	}
	if cL != cK {
		e = h
		goto b
	}
	if cJ == cI {
		goto d
	}
	e = h
	goto b
ca:
	if z == 0 {
		goto d
	}
	if v(cJ) < v(cK) {
		goto d
	}
	if v(cI) < v(cL) {
		goto d
	}
	e = h
	goto b
bo:
	if D == 0 {
		goto cb
	}
	if base.F32_gt(cS, cT) != 0 {
		e = h
		goto b
	}
	if base.F32_lt(cQ, cR) == 0 {
		goto d
	}
	e = h
	goto b
cb:
	if C == 0 {
		goto cc
	}
	if base.F32_gt(cT, cS) != 0 {
		e = h
		goto b
	}
	if base.F32_lt(cR, cQ) == 0 {
		goto d
	}
	e = h
	goto b
cc:
	if A == 0 {
		goto cd
	}
	if base.F32_ne(cT, cS) != 0 {
		e = h
		goto b
	}
	if base.F32_eq(cR, cQ) != 0 {
		goto d
	}
	e = h
	goto b
cd:
	if z == 0 {
		goto d
	}
	if base.F32_le(cS, cR) == 0 {
		goto d
	}
	if base.F32_le(cT, cQ) == 0 {
		goto d
	}
	e = h
	goto b
bn:
	if D == 0 {
		goto ce
	}
	if base.F64_gt(c0, c1) != 0 {
		e = h
		goto b
	}
	if base.F64_lt(cY, cZ) == 0 {
		goto d
	}
	e = h
	goto b
ce:
	if C == 0 {
		goto cf
	}
	if base.F64_gt(c1, c0) != 0 {
		e = h
		goto b
	}
	if base.F64_lt(cZ, cY) == 0 {
		goto d
	}
	e = h
	goto b
cf:
	if A == 0 {
		goto cg
	}
	if base.F64_ne(c1, c0) != 0 {
		e = h
		goto b
	}
	if base.F64_eq(cZ, cY) != 0 {
		goto d
	}
	e = h
	goto b
cg:
	if z == 0 {
		goto d
	}
	if base.F64_le(c0, cZ) == 0 {
		goto d
	}
	if base.F64_le(c1, cY) != 0 {
		e = h
		goto b
	}
	goto d
bm:
	e = fr - fs
	goto b
ae:
	hE = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	hF = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	G = hE<<8 | hF
	goto e
af:
	hB = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	hC = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	hD = j(*B(p.Add(a, u(r))))
	G = hB<<8 | hC | hD<<16
	goto e
ag:
	hx = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	hy = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
	hz = j(*B(p.Add(a, v(u(r))+1)))
	hA = j(*B(p.Add(a, u(r))))
	G = hx<<8 | hy | hz<<16 | hA<<24
	goto e
ah:
	hs = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
	ht = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	hu = j(*B(p.Add(a, v(u(r))+2)))
	hv = j(*B(p.Add(a, v(u(r))+1)))
	hw = j(*B(p.Add(a, u(r))))
	G = hs<<8 | ht | hu<<16 | hv<<24 | hw<<32
	goto e
ai:
	hm = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	hn = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	ho = j(*B(p.Add(a, v(u(r))+3)))
	hp = j(*B(p.Add(a, v(u(r))+2)))
	hq = j(*B(p.Add(a, v(u(r))+1)))
	hr = j(*B(p.Add(a, u(r))))
	G = hm<<8 | hn | ho<<16 | hp<<24 | hq<<32 | hr<<40
	goto e
aj:
	hf = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	hg = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	hh = j(*B(p.Add(a, v(u(r))+4)))
	hi = j(*B(p.Add(a, v(u(r))+3)))
	hj = j(*B(p.Add(a, v(u(r))+2)))
	hk = j(*B(p.Add(a, v(u(r))+1)))
	hl = j(*B(p.Add(a, u(r))))
	G = hf<<8 | hg | hh<<16 | hi<<24 | hj<<32 | hk<<40 | hl<<48
	goto e
ak:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	fz = 56
	fA = 65280
	fB = 40
	fC = 16711680
	fD = 24
	fE = 4278190080
	fF = 8
	G = bo<<(uint(fz)%64) | bo&fA<<(uint(fB)%64) | (bo&fC<<(uint(fD)%64) | bo&fE<<(uint(fF)%64)) | (j(v(bo)>>(uint(fF)%64))&fE | j(v(bo)>>(uint(fD)%64))&fC | (j(v(bo)>>(uint(fB)%64))&fA | j(v(bo)>>(uint(fz)%64))))
	goto e
an:
	gJ = 1
	*B(p.Add(a, v(u(l0))+564)) = b(gJ)
	cv = 0
	goto g
}
func Fn61249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, a3, P, Q, f, R, S, g, T, U, V, W, X, Y, Z, h i
	var aa, E, j, ab, ac, ad, ae, af, ag, F, ah, G, ai, aj, ak, k i
	var al, l, n, am, an, ao, ap, aq, ar, H, as, at, e, au, av, o i
	var aw, ax, J, ay, a4, az, aA, aB, aC, aD, aE, q, aF, K, r, aG i
	var aH, aI, aJ, L, aK, a5, aL, aM, aN, aO, N, aP, O, aQ, aR, aS i
	var s, aT, t, w, aU, aV, aW, aX, aY, aZ, a0, a6, a1, c, a2 i
	var x, a7, a8, y, a9, ba, z, bb, bc, A, bd, be, B, bf, bg, C d
	var bh, bi d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + 1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
	*I(p.Add(a, u(l0))) = b + 5
	P = -1
	switch a3 + P {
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
	case 5:
		goto l
	case 6:
		goto m
	default:
		c = P
	}
a:
	return c
b:
	return 0
c:
	return -1
m:
	if l3 == 0 {
		c = -1
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 4)))
	*I(p.Add(a, u(l0))) = b + 9
	if aZ == 0 {
		goto b
	}
	a0 = aZ
n:
	a6 = Fn61249(m, l0, l1, l2, 0)
	a = m.M
	if a6 != 0 {
		c = -1
		goto a
	}
	a1 = a0 + -1
	if a1 == 0 {
		goto b
	}
	a0 = a1
	goto n
l:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 4)))
	*I(p.Add(a, u(l0))) = b + 9
	L = 0
	if aJ == L {
		c = L
		goto a
	}
	aK = aJ
o:
	a5 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = a5 + 5
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = aL + 4
	*I(p.Add(a, u(l0))) = aN
	if aM == 0 {
		goto p
	}
	aO = aM
	N = aN
q:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = N + 4
	*I(p.Add(a, u(l0))) = O
	if aP != 0 {
		goto r
	}
	aV = O
s:
	aW = aO + -1
	if aW != 0 {
		aO = aW
		N = aV
		goto q
	}
p:
	aX = 0
t:
	if aX != 0 {
		goto c
	}
	aY = aK + -1
	if aY == 0 {
		c = L
		goto a
	}
	aK = aY
	goto o
k:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 4)))
	*I(p.Add(a, u(l0))) = b + 9
	J = 0
	if ax == J {
		c = J
		goto a
	}
	ay = ax
u:
	a4 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = a4 + 5
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = az + 4
	*I(p.Add(a, u(l0))) = aB
	if aA == 0 {
		goto d
	}
	aC = aB
	aD = aA
v:
	aE = 0
	q = aC
	aF = 1
w:
	if u(q) <= u(l1+-8) {
		goto x
	}
	aH = -1
y:
	if aH != 0 {
		goto c
	}
	aI = ay + -1
	if aI == 0 {
		c = J
		goto a
	}
	ay = aI
	goto u
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 4)))
	ar = b + 9
	*I(p.Add(a, u(l0))) = ar
	if aq == 0 {
		goto b
	}
	H = ar
	as = aq
z:
	*I(p.Add(a, u(l0))) = H + 5
	at = 0
	e = H + 13
	au = 1
A:
	av = e + -8
	if u(l1+-8) < u(av) {
		goto c
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*I(p.Add(a, u(l0))) = e
	o = l2 + at
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if base.F64_lt(A, bd) == 0 {
		goto B
	}
	*D(p.Add(a, u(o))) = A
B:
	be = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_gt(A, be) == 0 {
		goto C
	}
	*D(p.Add(a, v(u(o))+8)) = A
C:
	if au&1 != 0 {
		at = 16
		e = e + 8
		au = 0
		goto A
	}
	a2 = 0
	aw = as + -1
	if aw == a2 {
		goto b
	}
	H = e + a2
	as = aw
	goto z
i:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = ad + 4
	*I(p.Add(a, u(l0))) = af
	if ae == 0 {
		goto D
	}
	ag = ae
	F = af
E:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = F + 4
	*I(p.Add(a, u(l0))) = G
	if ah != 0 {
		goto F
	}
	an = G
G:
	ao = ag + -1
	if ao != 0 {
		ag = ao
		F = an
		goto E
	}
D:
	ap = 0
H:
	return ap
h:
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = U + 4
	*I(p.Add(a, u(l0))) = W
	if V == 0 {
		goto e
	}
	X = W
	Y = V
I:
	Z = 0
	h = X
	aa = 1
J:
	if u(h) <= u(l1+-8) {
		goto K
	}
	ac = -1
L:
	return ac
g:
	Q = 0
	f = b + 13
	R = 1
M:
	S = f + -8
	if u(l1+-8) < u(S) {
		goto c
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*I(p.Add(a, u(l0))) = f
	g = l2 + Q
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(x, a7) == 0 {
		goto N
	}
	*D(p.Add(a, u(g))) = x
N:
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_gt(x, a8) == 0 {
		goto O
	}
	*D(p.Add(a, v(u(g))+8)) = x
O:
	T = 0
	if R&1 != 0 {
		Q = 16
		f = f + 8
		R = T
		goto M
	}
	c = T
	goto a
e:
	ac = 0
	goto L
P:
	ab = Y + -1
	if ab != 0 {
		X = E
		Y = ab
		goto I
	}
	goto e
K:
	y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	E = h + 8
	*I(p.Add(a, u(l0))) = E
	j = l2 + Z
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	if base.F64_lt(y, a9) == 0 {
		goto Q
	}
	*D(p.Add(a, u(j))) = y
Q:
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_gt(y, ba) == 0 {
		goto R
	}
	*D(p.Add(a, v(u(j))+8)) = y
R:
	if aa&1 != 0 {
		Z = 16
		h = E
		aa = 0
		goto J
	}
	goto P
F:
	ai = G
	aj = ah
S:
	ak = 0
	k = ai
	al = 1
T:
	if u(k) <= u(l1+-8) {
		goto U
	}
	ap = -1
	goto H
V:
	an = l
	goto G
W:
	am = aj + -1
	if am != 0 {
		ai = l
		aj = am
		goto S
	}
	goto V
U:
	z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	l = k + 8
	*I(p.Add(a, u(l0))) = l
	n = l2 + ak
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if base.F64_lt(z, bb) == 0 {
		goto X
	}
	*D(p.Add(a, u(n))) = z
X:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if base.F64_gt(z, bc) == 0 {
		goto Y
	}
	*D(p.Add(a, v(u(n))+8)) = z
Y:
	if al&1 != 0 {
		ak = 16
		k = l
		al = 0
		goto T
	}
	goto W
d:
	aH = 0
	goto y
Z:
	aG = aD + -1
	if aG != 0 {
		aC = K
		aD = aG
		goto v
	}
	goto d
x:
	B = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	K = q + 8
	*I(p.Add(a, u(l0))) = K
	r = l2 + aE
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(B, bf) == 0 {
		goto aa
	}
	*D(p.Add(a, u(r))) = B
aa:
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_gt(B, bg) == 0 {
		goto ab
	}
	*D(p.Add(a, v(u(r))+8)) = B
ab:
	if aF&1 != 0 {
		aE = 16
		q = K
		aF = 0
		goto w
	}
	goto Z
r:
	aQ = O
	aR = aP
ac:
	aS = 0
	s = aQ
	aT = 1
ad:
	if u(s) <= u(l1+-8) {
		goto ae
	}
	aX = -1
	goto t
af:
	aV = t
	goto s
f:
	aU = aR + -1
	if aU != 0 {
		aQ = t
		aR = aU
		goto ac
	}
	goto af
ae:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	t = s + 8
	*I(p.Add(a, u(l0))) = t
	w = l2 + aS
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_lt(C, bh) == 0 {
		goto ag
	}
	*D(p.Add(a, u(w))) = C
ag:
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_gt(C, bi) == 0 {
		goto ah
	}
	*D(p.Add(a, v(u(w))+8)) = C
ah:
	if aT&1 != 0 {
		aS = 16
		s = t
		aT = 0
		goto ad
	}
	goto f
	goto f
}
func Fn61482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, l, o, N, O, P, r, s, g, t, w, x, y, Q, z i
	var A, R, S, T, e, n, V, W, C, D, X, E, F, Y, G, Z i
	var aa, ab, ac, ad, ae, H, af, ag, K, ah i
	var ai, aj, L, ak, h, al, am, f, q, an, ao, ap, aq, ar j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, u(l0)))
	o = l & 1
	if o == 0 {
		am = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = am + 1
		f = 0
	} else {
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = ai + 1
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(d))+40)) = aj - L
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
		h = 0 - L
		if v(ak) <= v(h) {
		} else {
			*J(p.Add(a, v(u(d))+48)) = h
		}
		al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
		if v(h) <= v(al) {
			f = h
		} else {
			*J(p.Add(a, v(u(d))+56)) = h
			f = h
		}
	}
	if l1 != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = c
		N = *I(p.Add(a, v(u(l0))+4))
		switch N + -6 {
		case 0, 3:
		default:
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = 0
		}
	}
	if l&2 == 0 {
	} else {
		O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		if O != 0 {
			z = l
			A = o
		} else {
			P = 0
			r = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if r == P {
				x = l
				y = o
			} else {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				g = s
				for {
					q = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
					t = g + 32
					if u(t) < u(s+r<<5) {
						g = t
						continue
					}
					break
					break
				}
				w = *I(p.Add(a, u(l0)))
				x = w
				y = w & 1
			}
			Q = 1
			*B(p.Add(a, v(u(c))+1)) = b(Q)
			z = x
			A = y
		}
		R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		S = *I(p.Add(a, v(u(d))+24))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
		e = R + T<<5
		an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = an + 1
		if A == 0 {
		} else {
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			*J(p.Add(a, v(u(e))+8)) = ao + f
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
			if v(ap) <= v(f) {
			} else {
				*J(p.Add(a, v(u(e))+16)) = f
			}
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
			if v(f) <= v(aq) {
			} else {
				*J(p.Add(a, v(u(e))+24)) = f
			}
		}
		if z&4 == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = 0
			ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
			*J(p.Add(a, v(u(n))+16)) = ar
			V = i(*B(p.Add(a, v(u(c))+438)))
			if V != 1 {
			} else {
				W = 0
				C = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if C == W {
				} else {
					D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4)))
					X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
					E = 136
					base.MemoryCopy(m, X+D*E, n, E)
					F = D + 1
					if u(F) < u(C) {
						G = F
					} else {
						Y = 1
						*B(p.Add(a, v(u(c))+1360)) = b(Y)
						G = 0
					}
					*I(p.Add(a, v(u(c))+1364)) = G
				}
			}
			Z = i(*B(p.Add(a, v(u(c))+439)))
			if Z != 1 {
			} else {
				aa = 0
				ab = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if ab == aa {
				} else {
					ac = 0
					ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ac, i(18691008), 4))), base.Ui32(i(1))))
					ae = *I(p.Add(a, k[39]))
					H = base.I32_rem_u_s(ad, ae)
					if H != 0 {
					} else {
						af = 1
						*B(p.Add(a, k[40])) = b(af)
					}
					ag = *I(p.Add(a, k[41]))
					K = 136
					base.MemoryCopy(m, ag+H*K, n, K)
				}
			}
			ah = *I(p.Add(a, v(u(c))+448))
			*I(p.Add(a, v(u(c))+448)) = ah + -136
		}
	}
	return
}
func Fn63746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, o, h, e, f, g, C, q, D, E, F, G, r, s, t i
	var H, w, x, l, d, K, y, L, N, O, P, Q, R, S, T, V i
	var W, n, z, X, Y j
	_, _, _ = E, N, T
	A = m.G0
	c = A - 2256
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 1
	*J(p.Add(a, v(u(l0))+232)) = 0
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1512, 4))))
	*J(p.Add(a, v(u(l0))+224)) = W
	o = l1 + 1516
	h = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, v(u(l0))+216)) = h
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+24, o, h)
c:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2228, 1))) = b(e)
	*I(p.Add(a, v(u(c))+2224)) = e
	*J(p.Add(a, v(u(c))+2216)) = 0
	*B(p.Add(a, v(u(c))+1192)) = b(e)
	*I(p.Add(a, v(u(c))+1188)) = e
	*I(p.Add(a, v(u(c))+1136)) = e
	base.MemoryFill(m, c+1144, i(0), i(42))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2248)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2240, 8))) = n
	*I(p.Add(a, v(u(c))+2232)) = 255
	f = 0
	*B(p.Add(a, v(u(c))+1108)) = b(f)
	*I(p.Add(a, v(u(c))+1104)) = f
	*J(p.Add(a, v(u(c))+1096)) = n
	*B(p.Add(a, v(u(c))+72)) = b(f)
	*I(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+16)) = f
	base.MemoryFill(m, c+24, i(0), i(42))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1128)), 0, 8))) = z
	*J(p.Add(a, v(u(c))+1120)) = z
	*I(p.Add(a, v(u(c))+1112)) = 255
	*I(p.Add(a, v(u(c))+12)) = 496
	*I(p.Add(a, v(u(c))+8)) = 508796
	g = l1 + 14824
	*I(p.Add(a, v(u(c))+4)) = g
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[42]))), 0, 1))))
	if C&15 != 0 {
		goto d
	}
	q = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if D == q {
		goto e
	}
d:
	E = Fn9547(m, g, 0)
	a = m.M
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16080, 4)))
	if F != 1 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+1492))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(6932), 4)))))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+240)) = 0
	X = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 504, 8)))
	*J(p.Add(a, v(u(l0))+232)) = X
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 8))) = 0
	*I(p.Add(a, v(u(l0))+1276)) = 0
	s = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(l0))+248)) = s
	t = 1
	H = *I(p.Add(a, v(u(l1))+v(k[43])))
	if H == t {
		goto f
	}
	w = 2
g:
	*I(p.Add(a, v(u(l0))+244)) = w
	if s == 0 {
		goto h
	}
	x = l1 + 36
	l = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, v(u(l0))+1276)) = l
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+252, x, l)
i:
	Y = *J(p.Add(a, v(u(l1))+1128))
	*J(p.Add(a, v(u(l0))+1280)) = Y
h:
	d = *I(p.Add(a, v(u(l1))+v(k[44])))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if K != 0 {
		goto b
	}
	y = 0
	L = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(y), base.Ui32(i(1))))
	if L == y {
		goto b
	}
j:
	N = Fn9073(m)
	a = m.M
	O = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if O != 0 {
		goto j
	}
b:
	P = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, c+1136, P, i(1120))
	Q = *I(p.Add(a, v(u(d))+4))
	base.MemoryCopy(m, c+16, Q, i(1120))
	R = *I(p.Add(a, v(u(d))+8))
	if R != 0 {
		goto k
	}
	S = 0
	base.AtomicStore32_8(m, d, i(12), S)
k:
	T = Fn9550(m, g)
	a = m.M
	Fn63748(m, l0, c+1136, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
	m.G0 = c + 2256
	return
f:
	w = t
	goto g
l:
	return
}
func Fn64583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, c, e, P, h, B, Q, R, x, j, b, y, z, S, C i
	var T, k, l, n, D, U, o, E, d, q, r, s, V, g, t, W i
	var X, Y, Z, aa, w, A, G, H, J, K, ab, ac, L, ad, ae i
	var af f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	af = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(P), af)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	B = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = B
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	z = Fn52206(m, y, 1040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z
	if C == 0 {
		k = z
		goto r
	}
	Fn9058(m, C)
	a = m.M
	T = *I(p.Add(a, u(l0)))
	k = T
r:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, k, i(0), y)
s:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto t
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto b
	}
	d = E
	q = l
	r = o
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto v
	}
	g = s & (b + -1)
f:
	if g != r {
		goto w
	}
	w = d
	A = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = A
		goto u
	}
b:
	return
h:
	N = Fn7927(m, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto c
	}
a:
	return
q:
	L = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto x
	}
	Fn9058(m, H)
	a = m.M
x:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
d:
	Q = Fn7927(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto l
j:
	B = h
	goto k
m:
	j = c
	goto n
t:
	if u(n) < u(b) {
		o = n
		goto e
	}
	U = base.I32_rem_u_s(n, b)
	o = U
	goto e
v:
	if u(s) < u(b) {
		g = s
		goto f
	}
	V = base.I32_rem_u_s(s, b)
	g = V
	goto f
w:
	t = k + g<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		A = g
		goto g
	}
	X = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = X
	Y = *I(p.Add(a, u(t)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = d
	w = q
	A = r
	goto g
}
func Fn64664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, S, e, c, T, V, f, h, t, l, A, n, C, o, q, W i
	var X, Y, D, r, s, Z, aa, ab, ac, E, F, G, H, K, d, L i
	var ad, N, ae, af, ag, g, ah, ai, aj, O, ak, al, P, am, an, ao i
	var ap, w, aq, x i
	var ar, as, at, au, Q, R, y, av j
	_, _, _, _, _ = af, ah, ak, an, aq
	z = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	if l1 == z {
		d = z
		goto a
	}
	c = Fn52206(m, 2120, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if c != 0 {
		goto g
	}
	x = -1
c:
	m.G0 = e + 16
	return x
a:
	ar = *J(p.Add(a, base.MemoryEA(m, 0, 23987736, 8)))
	if ar == 0 {
		goto d
	}
	L = 23987860
	ad = i(*B(p.Add(a, base.MemoryEA(m, 23987860, 0, 1))))
	if ad&15 != 0 {
		goto h
	}
	N = 0
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4))), base.Ui32(N), base.Ui32(i(10))))
	if ae == N {
		goto d
	}
h:
	af = Fn9547(m, L, 0)
	a = m.M
d:
	ag = m.G0
	g = ag - 16
	m.G0 = g
	if e == 0 {
		goto i
	}
	ah = Fn9092(m, 0, g)
	a = m.M
	as = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = as
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aj = base.I32_div_s(ai, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.I64_extend_i32_s(aj)
i:
	m.G0 = g + 16
	O = 0
	if l1 == O {
		w = O
		goto j
	}
	ak = 0
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	Q = at*1000000 + au
	R = *J(p.Add(a, base.MemoryEA(m, 0, 23987848, 8)))
	if v(R) < v(Q) {
		goto k
	}
	y = R + 1
l:
	*J(p.Add(a, k[45])) = y
	if d == 0 {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if 63 < al {
		goto e
	}
	P = 0
	am = Fn64572(m, d, 8388608, P, P)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = y
e:
	an = 0
	ao = *I(p.Add(a, k[46]))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = d
	*I(p.Add(a, k[46])) = d + 2112
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	w = ap
j:
	av = *J(p.Add(a, k[47]))
	if av == 0 {
		x = w
		goto c
	}
	aq = Fn9550(m, 23987860)
	a = m.M
	x = w
	goto c
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2112, 4))) = 0
	base.MemoryCopy(m, c, l1, i(2112))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if V < 1 {
		d = c
		goto a
	}
	f = 0
	h = 1
m:
	t = c + f
	l = t + 80
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	n = l1 + f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n+64)), 0, 4)))
	o = Fn9478(m, C)
	a = m.M
	q = Fn52206(m, o+1, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if q != 0 {
		goto n
	}
	E = 8
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+E+f+56)), 0, 4))) = 0
	*I(p.Add(a, v(u(c))+48)) = h
	F = *I(p.Add(a, v(u(c))+48))
	if F < 1 {
		goto p
	}
	G = F
q:
	H = G + -1
	*I(p.Add(a, v(u(c))+48)) = H
	Fn64568(m, c+56+H<<5)
	a = m.M
	K = *I(p.Add(a, v(u(c))+48))
	if 0 < K {
		G = K
		goto q
	}
p:
	*J(p.Add(a, u(c))) = 0
	d = c
	goto a
b:
	return 0
n:
	if o == 0 {
		goto r
	}
	base.MemoryCopy(m, q, C, o)
r:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+o)), 0, 1))) = b(X)
	*I(p.Add(a, u(l))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+64)), 0, 4))) = q
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n+60)), 0, 4)))
	switch Y + -1 {
	case 0, 3:
		goto s
	default:
	}
f:
	ac = *I(p.Add(a, v(u(l1))+48))
	if h < ac {
		f = f + 32
		h = h + 1
		goto m
	}
	d = c
	goto a
s:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n+72)), 0, 4)))
	if D == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n+76)), 0, 4)))
	s = Fn52206(m, r+1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if s == 0 {
		E = 16
		goto o
	}
	if r == 0 {
		goto t
	}
	base.MemoryCopy(m, s, D, r)
t:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+r)), 0, 1))) = b(aa)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+72)), 0, 4))) = s
	ab = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ab | 2
	goto f
k:
	y = Q
	goto l
}
func Fn65609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, n, C, V, o, f, k, q, D, t, E, w, F, G, r, K i
	var L, g, l, W, X, N, Y, O, Z, h, P, Q i
	var aa, ab, b, c, R, T, x, s, U, y, z, ac, ad, d, e j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	n = l1 + l2
d:
	if u(n) <= u(l1) {
		goto e
	}
	C = n + -1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if V == 32 {
		n = C
		goto d
	}
	o = n + 0
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = l1
	b = aa
	c = ab
f:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	q = k & 255
	if k <= -1 {
		goto g
	}
	g = q
	l = 1
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(W) < u(g) {
		h = 65533
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(u(g)>>6)&32764)), 0, 4)))
	if N != 0 {
		goto h
	}
	h = g
c:
	R = 63
	P = 255
	T = 8
	x = (c&R+b)*base.I64_extend_i32_u(h&P) + c<<(uint(T)%64) ^ c
	s = (b+x&R+3)*base.I64_extend_i32_u(i(u(h)>>8)&P) + x<<(uint(T)%64) ^ x
	U = b + 6
	if 65536 <= u(h) {
		goto i
	}
	y = U
	z = s
j:
	Q = f + l
	if u(Q) < u(o) {
		f = Q
		b = y
		c = z
		goto f
	}
	d = y
	e = z
a:
	*J(p.Add(a, u(l3))) = e
	*J(p.Add(a, u(l4))) = d
	return
e:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	d = ac
	e = ad
	goto a
g:
	if 4294967263 < u(k) {
		goto k
	}
	if u(k) < 4294967234 {
		d = b
		e = c
		goto a
	}
	if u(o) < u(f+2) {
		d = b
		e = c
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if D&192 != 128 {
		d = b
		e = c
		goto a
	}
	g = D&63 | q<<6&1984
	l = 2
	goto b
k:
	if 4294967279 < u(k) {
		goto l
	}
	if u(o) < u(f+3) {
		d = b
		e = c
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	if t&49344 != 32896 {
		d = b
		e = c
		goto a
	}
	E = q << 12 & 61440
	w = E | t<<6&4032
	if u(w) < 2048 {
		d = b
		e = c
		goto a
	}
	F = w | i(u(t)>>8)&63
	G = 3
	if u(w) < 55296 {
		g = F
		l = G
		goto b
	}
	if 57344 <= u(E) {
		g = F
		l = G
		goto b
	}
	d = b
	e = c
	goto a
l:
	if u(o) < u(f+4) {
		d = b
		e = c
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r&-1061109512 != -2139062032 {
		d = b
		e = c
		goto a
	}
	K = 4
	L = r<<(uint(K)%32)&258048 | q<<18&1835008
	if u(L+-1114112) < 4293918720 {
		d = b
		e = c
		goto a
	}
	g = i(u(r)>>10)&4032 | i(u(r)>>24)&63 | L
	l = K
	goto b
h:
	Y = *I(p.Add(a, v(u(l0))+12))
	if Y&32768 != 0 {
		goto m
	}
	O = 8
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(N+g&255*12+O)), 0, 4)))
	h = Z
	goto c
m:
	O = 4
	goto n
i:
	y = b + 9
	z = (s&63+U)*base.I64_extend_i32_u(i(u(h)>>16)&255) + s<<8 ^ s
	goto j
}
