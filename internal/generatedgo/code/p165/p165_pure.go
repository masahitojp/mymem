package p165

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p164"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, Y, b, Z, aa, ab, ac, y, ad, z, A, C, ae, af, j, ag i
	var ah, ai, aj, k, ak, al, am, D, an, ao, ap, aq, E, ar, F, as i
	var at, G, au, av, H, aw, K, ax, l, ay, d, az, L, N, aA, aB i
	var aC, n, aD, O, P, aE, aF, o, aG, Q, R, g, h, S, e, T i
	var U, V, aH, aI, q, r, s, t, aJ, aK, W, aL, aM, aN, aO, aP i
	var aQ, aR, aS, w, aT, aU, aV, X, aW, aX, aY, x, aZ, c i
	f = 0
	Y = m.G0
	b = Y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = f
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if aa != 1 {
		A = f
		goto l
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = Fn167(m, l0)
	a = m.M
	y = ac & 255
	if 13 < u(y) {
		z = 0
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+y<<2)), 716, 4)))
	z = ad
m:
	A = z
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1960, 4)))
	if C == 0 {
		goto c
	}
	ae = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, Z, A, b+12, b+8, b+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+4))
	if ae == 0 {
		goto n
	}
	if j == 0 {
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if ag == 772 {
		goto c
	}
n:
	Fn456(m, j)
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
	Fn2573(m, 522350, 839, 537075)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 219, k, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 16
	return c
c:
	al = *I(p.Add(a, v(u(l0))+1884))
	Fn456(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+1884)) = D
	if D == 0 {
		goto e
	}
	an = *I(p.Add(a, v(u(l0))+1888))
	Fn3734(m, an, 522350, 895)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(b))+12))
	aq = *I(p.Add(a, v(u(b))+8))
	E = Fn3750(m, ap, aq, 522350, 896)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1888)) = E
	if E != 0 {
		goto o
	}
	F = 0
	*I(p.Add(a, v(u(l0))+1892)) = F
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 522350, 899, 537075)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 80, 786691, G, G)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		c = F
		goto b
	}
a:
	return 0
e:
	H = 2
	aw = *I(p.Add(a, v(u(l0))+164))
	if aw != H {
		goto f
	}
	K = *I(p.Add(a, v(u(l0))+1880))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 748, 4)))
	if ax != 0 {
		d = K
		goto g
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto f
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 748, 4)))
	if ay != 0 {
		d = l
		goto g
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4))) = 0
	c = H
	goto b
o:
	av = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+1892)) = av
	goto e
g:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 748, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4))) = az
	L = *I(p.Add(a, v(u(d))+728))
	if L == 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(l0))+2068))
	if N == 0 {
		goto p
	}
	aA = Fn9471(m, N, L)
	a = m.M
	if aA == 0 {
		goto h
	}
p:
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 522350, 919, 537075)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 80, 231, n, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = n
	goto b
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 752, 4)))
	P = *I(p.Add(a, v(u(l0))+2180))
	if P != 0 {
		goto q
	}
	if O == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 522350, 925, 537075)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 80, 222, o, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = o
	goto b
i:
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 522350, 950, 537075)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = 0
	Fn863(m, l0, 80, 222, x, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = x
	goto b
r:
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 522350, 938, 537075)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	X = 0
	Fn863(m, l0, 80, 786691, X, X)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = Q
	goto b
d:
	aL = Fn3788(m, l1, 42, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto j
	}
	aN = Fn3774(m, l1, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto j
	}
	aP = Fn3775(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto s
	}
j:
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 522350, 958, 537075)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 80, 786691, w, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = w
	goto b
q:
	if O == 0 {
		goto d
	}
	Q = 0
	R = *I(p.Add(a, v(u(l0))+2184))
	if R < Q {
		goto r
	}
	g = P
	h = R
k:
	if h == 0 {
		goto i
	}
	S = h + -1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u(S) < u(e) {
		goto i
	}
	T = S - e
	U = g + 1
	V = U + e
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 756, 4)))
	if aH != e {
		g = V
		h = T
		goto k
	}
	aI = *I(p.Add(a, v(u(d))+752))
	q = U
	r = aI
	s = e
	t = 0
t:
	if s != 0 {
		aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
		aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
		W = 1
		q = q + W
		r = r + W
		s = s + -1
		t = aJ ^ aK | t
		goto t
	}
	if t&255 != 0 {
		g = V
		h = T
		goto k
	}
	goto d
s:
	*J(p.Add(a, v(u(l0))+2204)) = 4294967297
	c = 1
	goto b
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, G, H, V, aG, A, aH, aI, B, D, aJ, W, Q, X, R, C i
	var g, e, aK, Y, Z, E, aa, c, aL, ab, F, d, aM, aN, ac, aO i
	var ad, aP, b, h, aQ, S, ae, af, f, aR, T, j, aS, aT, aU, ag i
	var z, aV, ah, ai, aj, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, a5 i
	var ak, a6, K, L, N, O, P, al, am, an, ao, ap, aq, ar, as, at i
	var au, l, n, o, q, r, s, t, w, x, y, a7, a8, av, a9, ba i
	var aw, ax, ay, az, aA, aB, aC, aD, bb, bc, bd, be, bf, bg, bh, bi i
	var U, bj, bk, bl, bm, bn, aE i
	aF = m.G0
	G = aF - 16
	m.G0 = G
	if l2 < 1 {
		goto d
	}
	H = -1312
g:
	V = H + 16
	if V == 0 {
		goto d
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[0]))), 0, 4)))
	if aG != l2 {
		H = V
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[1]))), 0, 4)))
	if A != 0 {
		goto h
	}
	aH = Fn2030(m, l0, l1, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	U = aH
i:
	if U != 0 {
		aE = U
		goto j
	}
d:
	Fn2571(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn2573(m, 529121, 3027, 38334)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn4140(m, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = bl
	Fn2574(m, 16, 129, 173533, G)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aE = 0
j:
	m.G0 = G + 16
	return aE
h:
	B = 524291
	D = Fn1416(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if D != 0 {
		goto k
	}
	Y = 0
	Z = 2876
l:
	E = 0
	am = E
	an = E
	ao = Y
	ap = B
	aq = Z
	ar = E
	as = E
	at = E
m:
	au = 0
	l = am
	n = an
	o = ao
	q = ap
	r = aq
	s = ar
	t = as
	w = at
	x = au
	y = au
b:
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 529121, r, 537529)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	av = 0
	Fn2574(m, 16, q, av, av)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn2032(m, x)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aw = l
	ax = n
	ay = 0
	az = o
	aA = s
	aB = t
	aC = w
	aD = y
n:
	Fn2033(m, aD)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn1420(m, D)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn1363(m, ax)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn1363(m, az)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn1363(m, aw)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn1363(m, aC)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn1363(m, aA)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn1363(m, aB)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		U = ay
		goto i
	}
a:
	return 0
o:
	aa = 0
	c = Fn1374(m, C+g, g, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
	ab = 0
	K = aa
	L = ab
	N = B
	O = Q
	P = ab
c:
	al = 0
	am = K
	an = e
	ao = L
	ap = N
	aq = O
	ar = P
	as = al
	at = al
	goto m
k:
	W = 0
	Q = 2907
	X = A + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = X + R
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	e = Fn1374(m, C, g, W)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	Y = W
	Z = Q
	goto l
p:
	F = 0
	d = Fn1374(m, C+g<<1, g, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d == 0 {
		K = 0
		L = c
		N = B
		O = Q
		P = F
		goto c
	}
	aN = *I(p.Add(a, u(A)))
	if aN != 406 {
		goto q
	}
	ac = Fn1983(m, e, c, d, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ac != 0 {
		b = ac
		goto e
	}
	K = d
	L = c
	N = 524304
	O = 2918
	P = F
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = base.B2i32(l2 != 0)
	h = Fn2036(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
	S = 0
	l = d
	n = e
	o = c
	q = 524304
	r = 2936
	s = F
	t = S
	w = S
	x = b
	y = S
	goto b
q:
	ad = Fn1984(m, e, c, d, D)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if ad != 0 {
		b = ad
		goto e
	}
	K = d
	L = c
	N = 524304
	O = 2927
	P = F
	goto c
r:
	ae = 0
	af = 2942
	f = Fn1374(m, C+g*3, g, ae)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if f != 0 {
		goto s
	}
	ah = af
	ai = 0
	aj = ae
t:
	l = d
	n = e
	o = c
	q = B
	r = ah
	s = ai
	t = aj
	w = 0
	x = b
	y = h
	goto b
u:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	aX = Fn1373(m, f, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		l = d
		n = e
		o = c
		q = B
		r = ag
		s = f
		t = j
		w = z
		x = b
		y = h
		goto b
	}
	aZ = Fn2039(m, b, h, z, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto v
	}
	l = d
	n = e
	o = c
	q = 524304
	r = 2955
	s = f
	t = j
	w = z
	x = b
	y = h
	goto b
s:
	T = 0
	j = Fn1374(m, C+g<<2, g, T)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if j == 0 {
		l = d
		n = e
		o = c
		q = B
		r = af
		s = f
		t = 0
		w = T
		x = b
		y = h
		goto b
	}
	aT = Fn2066(m, b, h, f, j, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		l = d
		n = e
		o = c
		q = 524304
		r = 2946
		s = f
		t = j
		w = T
		x = b
		y = h
		goto b
	}
	ag = 2951
	z = Fn1374(m, C+g*5, g, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if z != 0 {
		goto u
	}
	ah = ag
	ai = f
	aj = j
	goto t
v:
	if R == 0 {
		goto w
	}
	a1 = Fn2053(m, b, X, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		l = d
		n = e
		o = c
		q = 524304
		r = 2960
		s = f
		t = j
		w = z
		x = b
		y = h
		goto b
	}
w:
	a3 = *I(p.Add(a, v(u(b))+20))
	if a3 != 1 {
		goto f
	}
	J = Fn4136(m, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if J != 0 {
		goto x
	}
	l = d
	n = e
	o = c
	q = 524296
	r = 2982
	s = f
	t = j
	w = z
	x = b
	y = h
	goto b
f:
	aw = d
	ax = e
	ay = b
	az = c
	aA = f
	aB = j
	aC = z
	aD = h
	goto n
x:
	if J != 0 {
		goto y
	}
	ak = 0
z:
	if ak == 0 {
		*I(p.Add(a, v(u(b))+20)) = 0
	}
	Fn1109(m, J)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
y:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	ak = a5
	goto z
}
func Fn2621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, l, P, b, Q, R, n, S, T, V, W, X, Y, o, Z i
	var aa, q, ab, ac, ad, ae, af, r, ag, ah, ai, aj, e, c, ak, al i
	var am, s, an, f, t, ao, ap, w, aq, ar, as, x, at, y, au, av i
	var aw, z, ax, ay, az, d, aA, aB, aC, aD, aE, g, h, aF, aG, aH i
	var j, A, aI, aJ, C, D, aK, aL, aM, aN, E, aO, aP, aQ, aR, F i
	var aS, aT, G, H, K, aU, aV, aW, L, aX, aY, aZ, k i
	_, _, _, _, _, _ = Q, ak, am, aA, aL, aY
	if l1 != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 522186, 598, 37333)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 786690, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
j:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != 0 {
		goto k
	}
	Q = Fn2604(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if n == 0 {
		goto l
	}
	Fn2603(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	base.MemoryCopy(m, l0, l1, i(36))
b:
	aT = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = aT & -1025
	G = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if H == 0 {
		k = G
		goto c
	}
	K = Fn3358(m, H)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = K
	if K != 0 {
		k = G
		goto c
	}
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 522186, 660, 37333)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 6, 190, L, L)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn2604(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		return 0
	}
a:
	return 0
c:
	return k
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if T == 0 {
		goto f
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	if V&1 != 0 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if W != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 522186, 616, 37333)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 190, o, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if y == 0 {
		z = b
		goto n
	}
	au = Fn2429(m, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto o
	}
	aw = *I(p.Add(a, v(u(l1))+4))
	z = aw
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ax != z {
		d = 0
		goto p
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	az = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = az | 4
	d = ay
p:
	aA = Fn2604(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, i(36))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aC & -1025
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if aD == 0 {
		goto d
	}
	aE = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 44, 4)))
	if g == 0 {
		goto d
	}
	if d == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+16)) = d
	j = g
	A = d
r:
	if j == 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(l1))+16))
	base.MemoryCopy(m, A, aI, j)
d:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = aJ
	C = *I(p.Add(a, v(u(l1))+20))
	if C == 0 {
		goto g
	}
	D = Fn3358(m, C)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = D
	if D != 0 {
		goto g
	}
	aL = Fn2604(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
s:
	return 0
m:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aa != b {
		goto h
	}
	q = *I(p.Add(a, v(u(b))+100))
	if q == 0 {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+20))
	Fn3351(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, v(u(l0))+20)) = r
	Fn2602(m, l0, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = ah
	ai = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+24)) = ai
	goto b
h:
	Fn2605(m, l0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ak = base.B2i32(e == c)
	if e == c {
		goto e
	}
	if c == 0 {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if al != 0 {
		goto e
	}
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), base.Ui32(i(1))))
e:
	if e == c {
		goto i
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s == 0 {
		goto i
	}
	Fn2603(m, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	base.MemoryCopy(m, l0, l1, i(36))
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+20)) = f
	t = *I(p.Add(a, v(u(l1))+28))
	if t == f {
		goto b
	}
	ao = *I(p.Add(a, v(u(l1))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 104, 4)))
	w = m.T0[ap].(func(*base.Module, i) i)(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = w
	if w != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 522186, 647, 37333)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 6, 190, x, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return 0
o:
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 522186, 674, 37333)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 6, 524326, F, F)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return 0
q:
	h = Fn3730(m, g, 522186, 701)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = h
	if h == 0 {
		goto s
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 44, 4)))
	j = aH
	A = h
	goto r
g:
	aN = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	if E == 0 {
		return 1
	}
	aO = m.T0[E].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = aO
	goto c
}
func Fn2802(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, H, b, f, g, d, K, e, h, L, k, N, l, O, n, P i
	var o, Q, q, R, r, S, T, z, U, V, W, X, s, Y, A, t i
	var Z, B, w, aa, C, x, ab, D, y, ac, E, F, ad, ae, af, ag i
	var ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax j
	var G, ay, az j
	c = 0
	H = m.G0
	b = H - 272
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4))) = c
	*I(p.Add(a, v(u(b))+264)) = c
	*I(p.Add(a, v(u(b))+260)) = c
	*I(p.Add(a, v(u(b))+256)) = c
	*I(p.Add(a, v(u(b))+252)) = c
	*I(p.Add(a, v(u(b))+248)) = c
	*I(p.Add(a, v(u(b))+244)) = c
	*I(p.Add(a, v(u(b))+240)) = c
	*I(p.Add(a, v(u(b))+236)) = c
	f = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(f))+8)) = b + 244
	*I(p.Add(a, v(u(f))+4)) = 2
	*I(p.Add(a, u(f))) = 359435
	g = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(g))+8)) = b + 248
	*I(p.Add(a, v(u(g))+4)) = 2
	*I(p.Add(a, u(g))) = 294005
	d = b + 28
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = K
	e = b + 20
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = ai
	aj = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = aj
	h = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(h))+8)) = b + 240
	*I(p.Add(a, v(u(h))+4)) = 2
	*I(p.Add(a, u(h))) = 293991
	L = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = L
	ak = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ak
	al = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = al
	k = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(k))+8)) = b + 236
	*I(p.Add(a, v(u(k))+4)) = 2
	*I(p.Add(a, u(k))) = 429435
	N = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = N
	am = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = am
	an = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+92)) = an
	l = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l))+8)) = b + 268
	*I(p.Add(a, v(u(l))+4)) = 1
	*I(p.Add(a, u(l))) = 492689
	O = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 4))) = O
	ao = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = ao
	ap = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+112)) = ap
	n = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(n))+8)) = b + 264
	*I(p.Add(a, v(u(n))+4)) = 1
	*I(p.Add(a, u(n))) = 43489
	P = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 4))) = P
	aq = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 8))) = aq
	ar = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+132)) = ar
	o = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(o))+8)) = b + 260
	*I(p.Add(a, v(u(o))+4)) = 1
	*I(p.Add(a, u(o))) = 114146
	Q = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = Q
	as = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = as
	at = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+152)) = at
	q = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(q))+8)) = b + 256
	*I(p.Add(a, v(u(q))+4)) = 1
	*I(p.Add(a, u(q))) = 323064
	R = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+188)), 0, 4))) = R
	au = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+180)), 0, 8))) = au
	av = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+172)) = av
	r = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(r))+8)) = b + 252
	*I(p.Add(a, v(u(r))+4)) = 1
	*I(p.Add(a, u(r))) = 26902
	S = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 4))) = S
	aw = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 8))) = aw
	ax = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+192)) = ax
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = G
	T = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+228)), 0, 4))) = T
	ay = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+220)), 0, 8))) = ay
	az = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+212)) = az
	z = Fn2907(m, l0, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if z < 1 {
		goto b
	}
	V = *I(p.Add(a, v(u(b))+244))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = V
	W = *I(p.Add(a, v(u(b))+248))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = W
	X = *I(p.Add(a, v(u(b))+240))
	*I(p.Add(a, v(u(l0))+8)) = X
	s = *I(p.Add(a, v(u(b))+236))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
	Y = *I(p.Add(a, v(u(b))+268))
	if Y == 0 {
		t = s
		goto c
	}
	A = s | 2097152
	*I(p.Add(a, v(u(l0))+16)) = A
	t = A
c:
	Z = *I(p.Add(a, v(u(b))+264))
	if Z == 0 {
		w = t
		goto d
	}
	B = t | 16
	*I(p.Add(a, v(u(l0))+16)) = B
	w = B
d:
	aa = *I(p.Add(a, v(u(b))+260))
	if aa == 0 {
		x = w
		goto e
	}
	C = w | 16384
	*I(p.Add(a, v(u(l0))+16)) = C
	x = C
e:
	ab = *I(p.Add(a, v(u(b))+256))
	if ab == 0 {
		y = x
		goto f
	}
	D = x | 4194304
	*I(p.Add(a, v(u(l0))+16)) = D
	y = D
f:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if ac == 0 {
		F = y
		goto g
	}
	E = y | 1048576
	*I(p.Add(a, v(u(l0))+16)) = E
	F = E
g:
	ad = *I(p.Add(a, v(u(b))+252))
	if ad == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+16)) = F | 512
h:
	ae = Fn2743(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn3819(m, ae, 133796)
	a = m.M
	if ag == 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = ah | 16777216
b:
	m.G0 = b + 272
	return base.B2i32(0 < z)
a:
	return 0
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ap, A, aq, C, ar j
	var x, as, at, au, av, D, E, c, n, F, G, g, d, H, K, aw i
	var ax, L, N, O, ay, az, aA, aB, y, P, Q, o, R, S, T, U i
	var V, W, e, f, q, h, aC, k, X, Y, Z, aD, aE, aa, ab, ac i
	var aF, l, ad, ae, af, aG, aH, z, ag, aI, aJ, r, ah, ai, aj, ak i
	var s, t, w, aK, aL, al, am, an, ao i
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	A = ap + base.I64_extend_i32_u(l3)
	if 68719476704 < v(A) {
		ao = -1
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	*J(p.Add(a, v(u(l0))+56)) = A
	as = *I(p.Add(a, v(u(l0))+368))
	if as != 0 {
		goto h
	}
	at = *I(p.Add(a, v(u(l0))+364))
	c = at
i:
	n = *I(p.Add(a, v(u(l0))+12))
	F = c & 15
	if F == 0 {
		goto j
	}
	G = l0 + 380
	g = F
	d = 0
k:
	H = l1 + d
	K = l2 + d
	if g == 0 {
		goto c
	}
	if l3 == d {
		goto c
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+16+g)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	L = aw ^ ax
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	*B(p.Add(a, base.MemoryEA(m, v(u(G+c+d)), 0, 1))) = b(L)
	N = 1
	g = (g + N) & 15
	d = d + N
	goto k
b:
	return ao
h:
	if l3 != 0 {
		goto l
	}
	au = *I(p.Add(a, v(u(l0))+360))
	m.T0[au].(func(*base.Module, i, i))(m, l0+64, l0+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(l0))+368)) = D
	return D
l:
	*I(p.Add(a, v(u(l0))+368)) = 0
	aq = *J(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 8))) = aq
	C = 0
	*J(p.Add(a, v(u(l0))+64)) = C
	E = l0 + 72
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+388)), 0, 8))) = ar
	*J(p.Add(a, u(E))) = C
	c = 16
	goto i
a:
	return 0
d:
	ao = 0
	goto b
e:
	S = 24
	T = 65280
	U = 8
	V = l0 + 96
	W = l0 + 64
	e = P
	f = Q
	q = n<<(uint(S)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(S)%32)))
	h = R
m:
	if u(e) < 3072 {
		goto n
	}
	m.T0[l4].(func(*base.Module, i, i, i, i, i))(m, h, f, 192, x, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = q + 192
	X = 24
	Y = 65280
	Z = 8
	*I(p.Add(a, v(u(l0))+12)) = k<<(uint(X)%32) | k&Y<<(uint(Z)%32) | (i(u(k)>>(uint(Z)%32))&Y | i(u(k)>>(uint(X)%32)))
	aD = *I(p.Add(a, v(u(l0))+356))
	m.T0[aD].(func(*base.Module, i, i, i, i))(m, W, V, f, 3072)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aa = 3072
	e = e + -3072
	f = f + aa
	q = k
	h = h + aa
	goto m
j:
	if u(l3) < 16 {
		y = c
		goto f
	}
	if c == 0 {
		y = c
		goto f
	}
	aA = *I(p.Add(a, v(u(l0))+356))
	m.T0[aA].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, l0+380, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = 0
f:
	P = l3
	Q = l2
	o = y
	R = l1
	goto e
c:
	O = c + d
	if g != 0 {
		goto o
	}
	ay = *I(p.Add(a, v(u(l0))+356))
	m.T0[ay].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, G, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = l3 - d
	Q = K
	o = 0
	R = H
	goto e
o:
	*I(p.Add(a, v(u(l0))+364)) = O
	goto d
n:
	ab = e & 4080
	if ab != 0 {
		goto p
	}
	z = e
	ag = q
q:
	if z == 0 {
		an = o
		goto g
	}
	aI = *I(p.Add(a, v(u(l0))+372))
	m.T0[aI].(func(*base.Module, i, i, i))(m, l0, l0+16, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = ag + 1
	ah = 24
	ai = 65280
	aj = 8
	*I(p.Add(a, v(u(l0))+12)) = r<<(uint(ah)%32) | r&ai<<(uint(aj)%32) | (i(u(r)>>(uint(aj)%32))&ai | i(u(r)>>(uint(ah)%32)))
	ak = 0
	s = l0 + 380
	t = ak
	w = e & 4080
r:
	if ak-z == t {
		goto s
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-364)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 1))))
	al = aK ^ aL
	*B(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 1))) = b(al)
	*B(p.Add(a, base.MemoryEA(m, v(u(s+o)), 0, 1))) = b(al)
	am = 1
	s = s + am
	t = t + -1
	w = w + am
	goto r
p:
	ac = i(u(e) >> 4)
	m.T0[l4].(func(*base.Module, i, i, i, i, i))(m, h, f, ac, x, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = q + ac
	ad = 24
	ae = 65280
	af = 8
	*I(p.Add(a, v(u(l0))+12)) = l<<(uint(ad)%32) | l&ae<<(uint(af)%32) | (i(u(l)>>(uint(af)%32))&ae | i(u(l)>>(uint(ad)%32)))
	aG = *I(p.Add(a, v(u(l0))+356))
	m.T0[aG].(func(*base.Module, i, i, i, i))(m, W, V, f, ab)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = e & 15
	ag = l
	goto q
g:
	*I(p.Add(a, v(u(l0))+364)) = an
	goto d
s:
	an = o - t
	goto g
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ap, A, aq, C, ar j
	var x, as, at, au, av, D, E, c, n, F, G, g, d, H, K, L i
	var aw, ax, N, O, ay, az, aA, aB, y, P, Q, o, R, S, T, U i
	var V, W, e, f, q, h, aC, aD, aE, k, X, Y, Z, aa, ab, aF i
	var aG, ac, aH, l, ad, ae, af, z, ag, aI, aJ, r, ah, ai, aj, ak i
	var s, t, w, al, aK, aL, am, an, ao i
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	A = ap + base.I64_extend_i32_u(l3)
	if 68719476704 < v(A) {
		ao = -1
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	*J(p.Add(a, v(u(l0))+56)) = A
	as = *I(p.Add(a, v(u(l0))+368))
	if as != 0 {
		goto h
	}
	at = *I(p.Add(a, v(u(l0))+364))
	c = at
i:
	n = *I(p.Add(a, v(u(l0))+12))
	F = c & 15
	if F == 0 {
		goto j
	}
	G = l0 + 380
	g = F
	d = 0
k:
	H = l1 + d
	K = l2 + d
	if g == 0 {
		goto c
	}
	if l3 == d {
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G+c+d)), 0, 1))) = b(L)
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+16+g)), 0, 1))))
	ax = L ^ aw
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ax)
	N = 1
	g = (g + N) & 15
	d = d + N
	goto k
b:
	return ao
h:
	if l3 != 0 {
		goto l
	}
	au = *I(p.Add(a, v(u(l0))+360))
	m.T0[au].(func(*base.Module, i, i))(m, l0+64, l0+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(l0))+368)) = D
	return D
l:
	*I(p.Add(a, v(u(l0))+368)) = 0
	aq = *J(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 8))) = aq
	C = 0
	*J(p.Add(a, v(u(l0))+64)) = C
	E = l0 + 72
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+388)), 0, 8))) = ar
	*J(p.Add(a, u(E))) = C
	c = 16
	goto i
a:
	return 0
d:
	ao = 0
	goto b
e:
	S = 24
	T = 65280
	U = 8
	V = l0 + 96
	W = l0 + 64
	e = P
	f = Q
	q = n<<(uint(S)%32) | n&T<<(uint(U)%32) | (i(u(n)>>(uint(U)%32))&T | i(u(n)>>(uint(S)%32)))
	h = R
m:
	if u(e) < 3072 {
		goto n
	}
	aC = *I(p.Add(a, v(u(l0))+356))
	m.T0[aC].(func(*base.Module, i, i, i, i))(m, W, V, f, 3072)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.T0[l4].(func(*base.Module, i, i, i, i, i))(m, f, h, 192, x, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = q + 192
	X = 24
	Y = 65280
	Z = 8
	*I(p.Add(a, v(u(l0))+12)) = k<<(uint(X)%32) | k&Y<<(uint(Z)%32) | (i(u(k)>>(uint(Z)%32))&Y | i(u(k)>>(uint(X)%32)))
	aa = 3072
	e = e + -3072
	f = f + aa
	q = k
	h = h + aa
	goto m
j:
	if u(l3) < 16 {
		y = c
		goto f
	}
	if c == 0 {
		y = c
		goto f
	}
	aA = *I(p.Add(a, v(u(l0))+356))
	m.T0[aA].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, l0+380, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = 0
f:
	P = l3
	Q = l1
	o = y
	R = l2
	goto e
c:
	O = c + d
	if g != 0 {
		goto o
	}
	ay = *I(p.Add(a, v(u(l0))+356))
	m.T0[ay].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, G, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = l3 - d
	Q = H
	o = 0
	R = K
	goto e
o:
	*I(p.Add(a, v(u(l0))+364)) = O
	goto d
n:
	ab = e & 4080
	if ab != 0 {
		goto p
	}
	z = e
	ag = q
q:
	if z == 0 {
		an = o
		goto g
	}
	aI = *I(p.Add(a, v(u(l0))+372))
	m.T0[aI].(func(*base.Module, i, i, i))(m, l0, l0+16, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = ag + 1
	ah = 24
	ai = 65280
	aj = 8
	*I(p.Add(a, v(u(l0))+12)) = r<<(uint(ah)%32) | r&ai<<(uint(aj)%32) | (i(u(r)>>(uint(aj)%32))&ai | i(u(r)>>(uint(ah)%32)))
	ak = 0
	s = l0 + 380
	t = ak
	w = e & 4080
r:
	if ak-z == t {
		goto s
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+o)), 0, 1))) = b(al)
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-364)), 0, 1))))
	aL = al ^ aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h+w)), 0, 1))) = b(aL)
	am = 1
	s = s + am
	t = t + -1
	w = w + am
	goto r
p:
	aF = *I(p.Add(a, v(u(l0))+356))
	m.T0[aF].(func(*base.Module, i, i, i, i))(m, W, V, f, ab)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = i(u(e) >> 4)
	m.T0[l4].(func(*base.Module, i, i, i, i, i))(m, f, h, ac, x, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = q + ac
	ad = 24
	ae = 65280
	af = 8
	*I(p.Add(a, v(u(l0))+12)) = l<<(uint(ad)%32) | l&ae<<(uint(af)%32) | (i(u(l)>>(uint(af)%32))&ae | i(u(l)>>(uint(ad)%32)))
	z = e & 15
	ag = l
	goto q
g:
	*I(p.Add(a, v(u(l0))+364)) = an
	goto d
s:
	an = o - t
	goto g
}
func Fn7358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, k, d, O, am, o, P, Q, an, ao, R, ap, q, r, aq, ar i
	var s, g, t, as, T, w, l, x, at, y, au, U, V, av, W, aw i
	var ax, z, ay, az, n, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, A, aP, b, X, aQ, aR, C, aS, D, Y, Z, aT i
	var E, aU, aa, aV, ab, ac, ad, ae, af, ag, aW, F, aX, aY, aZ, a0 i
	var G, a1, a2, a3, ah, H, a4, ai, a5, aj, a6, a7, e, f, a8, a9 i
	var K, ba, bb, bc, bd, be, L, bf, N, bg, bh, h, bi, bj, c i
	var ak j
	al = m.G0
	k = al - 16
	m.G0 = k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	O = *I(p.Add(a, v(u(l0))+4))
	if O != 0 {
		goto j
	}
	o = 0
k:
	P = 1
	Q = Fn3819(m, l1, 267850)
	a = m.M
	if Q == 0 {
		q = P
		goto d
	}
	an = Fn3822(m, Q, k+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		q = P
		goto d
	}
	R = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = base.B2i32(ap != R)
	q = R
d:
	r = Fn3819(m, l1, 155499)
	a = m.M
	if r != 0 {
		goto l
	}
	s = 84423
m:
	g = Fn3819(m, l1, 232944)
	a = m.M
	if g == 0 {
		goto n
	}
	t = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if as != 4 {
		c = t
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if u(T) < 3 {
		c = t
		goto b
	}
	w = *I(p.Add(a, v(u(g))+8))
	l = 810871
	x = w + T + -3
o:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = Fn3556(m, at)
	a = m.M
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	U = Fn3556(m, au)
	a = m.M
	if y != U {
		W = U
		goto p
	}
	V = 1
	av = i(*B(p.Add(a, u(l))))
	if av != 0 {
		l = l + V
		x = x + V
		goto o
	}
	W = y
p:
	if y-W == 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 524063, 764, 481964)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 206, z, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = z
b:
	m.G0 = k + 16
	return c
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	o = am
	goto k
a:
	return 0
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if aq != 4 {
		c = 0
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	s = ar
	goto m
e:
	bi = Fn7348(m, l0, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
	goto b
f:
	b = *I(p.Add(a, v(u(l0))+140))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if X != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 524063, 567, 85577)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 57, 155, C, C)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = C
	goto b
n:
	if q != 0 {
		goto e
	}
	goto f
q:
	az = *I(p.Add(a, v(u(g))+12))
	n = Fn3748(m, w, az, 524063, 767)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if n == 0 {
		c = t
		goto b
	}
	aB = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+aB+-3)), 0, 4))) = 4342597
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn2711(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn2711(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*J(p.Add(a, v(u(d))+12)) = 0
	aG = Fn2718(m, o, w, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = aG
	aI = Fn2718(m, o, n, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = aI
	Fn3734(m, n, 524063, 781)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(d))+16))
	if aL == 0 {
		goto s
	}
	aM = *I(p.Add(a, v(u(d))+12))
	if aM != 0 {
		goto f
	}
s:
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 524063, 783, 481964)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 207, A, A)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = A
	goto b
r:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = D
	Y = *I(p.Add(a, u(b)))
	if Y != 0 {
		E = Y
		goto t
	}
	Z = Fn2713(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = Z
	E = Z
t:
	aU = *I(p.Add(a, v(u(b))+4))
	if aU != 0 {
		goto u
	}
	aa = Fn2713(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = aa
	ab = 524294
	ac = 576
	ad = *I(p.Add(a, u(b)))
	if ad == 0 {
		e = ac
		f = ab
		goto c
	}
	if aa == 0 {
		e = ac
		f = ab
		goto c
	}
	ae = ad
v:
	af = 208
	ag = 584
	aW = *I(p.Add(a, v(u(b))+12))
	F = 0
	aX = Fn2723(m, ae, aW, F, F, F, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		e = ag
		f = af
		goto c
	}
	aZ = *I(p.Add(a, v(u(b))+4))
	a0 = *I(p.Add(a, v(u(b))+16))
	G = 0
	a1 = Fn2723(m, aZ, a0, G, G, G, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		e = ag
		f = af
		goto c
	}
	*I(p.Add(a, v(u(l0))+132)) = D + 16
	*I(p.Add(a, v(u(l0))+64)) = D << 3
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if a3 == 0 {
		goto g
	}
	ah = *I(p.Add(a, v(u(b))+8))
	if ah != 0 {
		ai = ah
		goto h
	}
	H = Fn2713(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = H
	if H != 0 {
		ai = H
		goto h
	}
	e = 615
	f = 524294
c:
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 524063, e, 85577)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 57, f, K, K)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, u(b)))
	Fn2714(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(b))+4))
	Fn2714(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*J(p.Add(a, u(b))) = 0
	c = K
	goto b
g:
	*I(p.Add(a, v(u(l0))+68)) = 65536
	L = *I(p.Add(a, v(u(l0))+140))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if bf == 0 {
		goto w
	}
	*J(p.Add(a, v(u(l0))+88)) = 9223372034707292159
	ak = 9223372032559808512
	*J(p.Add(a, v(u(l0))+80)) = ak
	*J(p.Add(a, v(u(l0))+72)) = ak
	N = *I(p.Add(a, v(u(L))+20))
	if N == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+72)) = N
	*I(p.Add(a, v(u(l0))+80)) = i(u(N) >> 1)
x:
	goto e
u:
	if E != 0 {
		ae = E
		goto v
	}
	e = 576
	f = 524294
	goto c
h:
	a5 = *I(p.Add(a, v(u(b))+12))
	aj = 0
	a6 = Fn2723(m, ai, a5, aj, 9670656, aj, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto g
	}
	e = 621
	f = 205
	goto c
i:
	goto x
w:
	bg = *I(p.Add(a, v(u(L))+20))
	if bg != 0 {
		goto y
	}
	h = 2147483647
z:
	*I(p.Add(a, v(u(l0))+92)) = h
	*I(p.Add(a, v(u(l0))+88)) = h
	*J(p.Add(a, v(u(l0))+80)) = 0
	*I(p.Add(a, v(u(l0))+76)) = h
	*I(p.Add(a, v(u(l0))+72)) = h
	goto i
y:
	bh = *I(p.Add(a, v(u(l0))+132))
	h = bh
	goto z
}
func Fn7917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, al, f, am, an, ao, ap, g, aq, ar, as, at, au, b, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, x, c, y, z i
	var A, B, C, h, aJ, aK, aL, aM, aN, aO, aP, j i
	var aQ, aR, E, F, aS, aT, G, H, aU, I, J, aV, bn, aW, K, L d
	var aX, aY, N, O, aZ, k, P, a0, a1, Q, R, a2, l, S, a3, a4 d
	var T, U, a5, a6, V, W, a7, a8, X, Y, a9, Z, aa, ba, bo, bb d
	var ab, ac, bc, e, n, ad, o, bd, ae, af, be, q, ag, bf, bg, r d
	var ah, ai, s, bh, t, aj, bi, bj, ak, bk, bl, bm d
	w = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		j = w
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
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ai = *D(p.Add(a, v(u(l0))+8))
	aD = base.F64_lt(ai, ah)
	if aD != 0 {
		goto h
	}
	s = ai
i:
	aE = base.F64_lt(s, r)
	if aE != 0 {
		goto j
	}
	bh = s
k:
	*D(p.Add(a, v(u(l0))+16)) = bh
	if aD != 0 {
		goto l
	}
	t = ah
m:
	if aE != 0 {
		goto n
	}
	aj = r
o:
	aF = base.F64_lt(aj, t)
	if aF != 0 {
		goto p
	}
	bi = aj
q:
	*D(p.Add(a, v(u(l0))+8)) = bi
	if aF != 0 {
		goto r
	}
	bj = t
s:
	*D(p.Add(a, u(l0))) = bj
	aG = l0 + 24
	if aG == l1 {
		j = w
		goto a
	}
	aH = 16
	x = l0 + aH
	y = aG
	A = aH
	C = 0
	aI = x
	c = y
	z = A
	B = C
t:
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	if base.F64_lt(ak, bk) == 0 {
		aN = B
		goto b
	}
	h = z
	bl = bk
u:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0+h+8)), 0, 8))) = bl
	if h != 0 {
		goto v
	}
	aL = l0
w:
	*D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = ak
	aM = B + 1
	if aM != 8 {
		aN = aM
		goto b
	}
	return base.B2i32(c+8 == l1)
a:
	return j
g:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	U = *D(p.Add(a, u(l0)))
	au = base.F64_lt(U, T)
	if au != 0 {
		goto x
	}
	a5 = U
y:
	*D(p.Add(a, v(u(l0))+8)) = a5
	if au != 0 {
		goto z
	}
	a6 = T
A:
	*D(p.Add(a, u(l0))) = a6
	b = l1 + -8
	V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	av = base.F64_lt(W, V)
	if av != 0 {
		goto B
	}
	a7 = W
C:
	*D(p.Add(a, u(b))) = a7
	if av != 0 {
		goto D
	}
	a8 = V
E:
	*D(p.Add(a, v(u(l0))+24)) = a8
	X = *D(p.Add(a, v(u(l0))+16))
	Y = *D(p.Add(a, u(b)))
	aw = base.F64_lt(Y, X)
	if aw != 0 {
		goto F
	}
	a9 = Y
G:
	*D(p.Add(a, u(b))) = a9
	Z = *D(p.Add(a, v(u(l0))+24))
	if aw != 0 {
		goto H
	}
	aa = X
I:
	ax = base.F64_lt(aa, Z)
	if ax != 0 {
		goto J
	}
	ba = aa
K:
	*D(p.Add(a, v(u(l0))+24)) = ba
	bo = *D(p.Add(a, v(u(l0))+16))
	if ax != 0 {
		goto L
	}
	bb = Z
M:
	*D(p.Add(a, v(u(l0))+16)) = bb
	ab = *D(p.Add(a, u(b)))
	ac = *D(p.Add(a, v(u(l0))+8))
	ay = base.F64_lt(ac, ab)
	if ay != 0 {
		goto N
	}
	bc = ac
O:
	*D(p.Add(a, u(b))) = bc
	if ay != 0 {
		goto P
	}
	e = ab
Q:
	n = *D(p.Add(a, u(l0)))
	ad = *D(p.Add(a, v(u(l0))+24))
	az = base.F64_lt(ad, n)
	if az != 0 {
		goto R
	}
	o = ad
S:
	aA = base.F64_lt(o, e)
	if aA != 0 {
		goto T
	}
	bd = o
U:
	*D(p.Add(a, v(u(l0))+24)) = bd
	ae = *D(p.Add(a, v(u(l0))+16))
	if az != 0 {
		goto V
	}
	af = n
W:
	aB = base.F64_lt(af, ae)
	if aB != 0 {
		goto X
	}
	be = ae
Y:
	*D(p.Add(a, u(l0))) = be
	if aB != 0 {
		goto Z
	}
	q = af
aa:
	if aA != 0 {
		goto ab
	}
	ag = e
ac:
	aC = base.F64_lt(ag, q)
	if aC != 0 {
		goto ad
	}
	bf = ag
ae:
	*D(p.Add(a, v(u(l0))+16)) = bf
	if aC != 0 {
		goto af
	}
	bg = q
ag:
	*D(p.Add(a, v(u(l0))+8)) = bg
	return 1
f:
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	L = *D(p.Add(a, u(l0)))
	ap = base.F64_lt(L, K)
	if ap != 0 {
		goto ah
	}
	aX = L
ai:
	*D(p.Add(a, v(u(l0))+16)) = aX
	if ap != 0 {
		goto aj
	}
	aY = K
ak:
	*D(p.Add(a, u(l0))) = aY
	g = l1 + -8
	N = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	O = *D(p.Add(a, v(u(l0))+8))
	aq = base.F64_lt(O, N)
	if aq != 0 {
		goto al
	}
	aZ = O
am:
	*D(p.Add(a, u(g))) = aZ
	if aq != 0 {
		goto an
	}
	k = N
ao:
	P = *D(p.Add(a, u(l0)))
	ar = base.F64_lt(P, k)
	if ar != 0 {
		goto ap
	}
	a0 = P
aq:
	*D(p.Add(a, v(u(l0))+8)) = a0
	if ar != 0 {
		goto ar
	}
	a1 = k
as:
	*D(p.Add(a, u(l0))) = a1
	Q = *D(p.Add(a, u(g)))
	R = *D(p.Add(a, v(u(l0))+16))
	as = base.F64_lt(R, Q)
	if as != 0 {
		goto at
	}
	a2 = R
au:
	*D(p.Add(a, u(g))) = a2
	if as != 0 {
		goto av
	}
	l = Q
aw:
	S = *D(p.Add(a, v(u(l0))+8))
	at = base.F64_lt(S, l)
	if at != 0 {
		goto ax
	}
	a3 = S
ay:
	*D(p.Add(a, v(u(l0))+16)) = a3
	if at != 0 {
		goto az
	}
	a4 = l
aA:
	*D(p.Add(a, v(u(l0))+8)) = a4
	return 1
e:
	f = l1 + -8
	E = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	am = base.F64_lt(F, E)
	if am != 0 {
		goto aB
	}
	aS = F
aC:
	*D(p.Add(a, u(f))) = aS
	if am != 0 {
		goto aD
	}
	aT = E
aE:
	*D(p.Add(a, v(u(l0))+8)) = aT
	G = *D(p.Add(a, u(l0)))
	H = *D(p.Add(a, u(f)))
	an = base.F64_lt(H, G)
	if an != 0 {
		goto aF
	}
	aU = H
aG:
	*D(p.Add(a, u(f))) = aU
	I = *D(p.Add(a, v(u(l0))+8))
	if an != 0 {
		goto aH
	}
	J = G
aI:
	ao = base.F64_lt(J, I)
	if ao != 0 {
		goto aJ
	}
	aV = J
aK:
	*D(p.Add(a, v(u(l0))+8)) = aV
	bn = *D(p.Add(a, u(l0)))
	if ao != 0 {
		goto aL
	}
	aW = I
aM:
	*D(p.Add(a, u(l0))) = aW
	return 1
d:
	al = l1 + -8
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(aQ, aR) == 0 {
		j = w
		goto a
	}
	*D(p.Add(a, u(l0))) = aQ
	*D(p.Add(a, u(al))) = aR
	return 1
aB:
	aS = E
	goto aC
aD:
	aT = F
	goto aE
aF:
	aU = G
	goto aG
aH:
	J = H
	goto aI
aJ:
	aV = I
	goto aK
aL:
	aW = bn
	goto aM
ah:
	aX = K
	goto ai
aj:
	aY = L
	goto ak
al:
	aZ = N
	goto am
an:
	k = O
	goto ao
ap:
	a0 = k
	goto aq
ar:
	a1 = P
	goto as
at:
	a2 = Q
	goto au
av:
	l = R
	goto aw
ax:
	a3 = l
	goto ay
az:
	a4 = S
	goto aA
x:
	a5 = T
	goto y
z:
	a6 = U
	goto A
B:
	a7 = V
	goto C
D:
	a8 = W
	goto E
F:
	a9 = X
	goto G
H:
	aa = Y
	goto I
J:
	ba = Z
	goto K
L:
	bb = bo
	goto M
N:
	bc = ab
	goto O
P:
	e = ac
	goto Q
R:
	o = n
	goto S
T:
	bd = e
	goto U
V:
	af = ad
	goto W
X:
	be = n
	goto Y
Z:
	q = ae
	goto aa
ab:
	ag = o
	goto ac
ad:
	bf = q
	goto ae
af:
	bg = e
	goto ag
h:
	s = ah
	goto i
j:
	bh = r
	goto k
l:
	t = ai
	goto m
n:
	aj = s
	goto o
p:
	bi = t
	goto q
r:
	bj = r
	goto s
aN:
	j = 1
	goto a
b:
	aO = 8
	aP = c + aO
	if aP != l1 {
		x = c
		y = aP
		A = z + aO
		C = aN
		aI = x
		c = y
		z = A
		B = C
		goto t
	}
	goto aN
c:
	aL = aK + 8
	goto w
v:
	aJ = h + -8
	aK = aJ + l0
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
	if base.F64_lt(ak, bm) != 0 {
		h = aJ
		bl = bm
		goto u
	}
	goto c
	goto c
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, Q, R, S, T, U, V, W, f, X, Y, Z, aa, C, ab, ac i
	var D, t, r, E, ad, ae, af, ag, ah, ai, w, x, F, G, aj, ak i
	var al, am, an, ao, n, H, ap, aq, ar, as, at, c, y, J, o, au i
	var av, aw, ax, ay, az, aA, s, aB, aC, aD, aE, K, aF, aG, L, d i
	var z, e, b, N, aH, aI, aJ, aK, aL, aM, A, O, aN, aO, aP, aQ i
	var aR, aS, q, P, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var g, a5, a6, a7, a8, a9, ba, h, j, bb, k i
	_, _ = as, aW
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l == 0 {
		f = 1
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if Q != R {
		f = 0
		goto e
	}
	S = *I(p.Add(a, u(l)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 36, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto k
	}
	W = *I(p.Add(a, u(l0)))
	f = base.B2i32(W == 0)
e:
	if l1 != 0 {
		goto l
	}
	if f != 0 {
		goto m
	}
	t = 0
h:
	r = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if E != ad {
		goto n
	}
	ae = *I(p.Add(a, u(r)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 36, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = ag
o:
	x = 0
	F = 4
	G = base.I32_extend8_s(w)
	if G < x {
		h = F
		j = x
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+w&255<<2)), 0, 1))))
	if ak&64 == 0 {
		h = F
		j = x
		goto b
	}
	al = *I(p.Add(a, u(l3)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 36, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i) i)(m, l3, G, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if H != ap {
		goto p
	}
	aq = *I(p.Add(a, u(n)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
q:
	c = t
	y = l4
	J = an
r:
	o = *I(p.Add(a, u(l0)))
	if o == 0 {
		s = 1
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if au != av {
		s = 0
		goto f
	}
	aw = *I(p.Add(a, u(o)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 36, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto s
	}
	aA = *I(p.Add(a, u(l0)))
	s = base.B2i32(aA == 0)
f:
	if c != 0 {
		goto t
	}
	d = 0
	z = 1
i:
	e = J + -48
	b = *I(p.Add(a, u(l0)))
	if s == z {
		goto j
	}
	if y < 2 {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if N != aH {
		goto u
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 36, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = aK
v:
	O = base.I32_extend8_s(A)
	if O < 0 {
		k = e
		goto c
	}
	aN = *I(p.Add(a, v(u(l3))+8))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+A&255<<2)), 0, 1))))
	if aO&64 == 0 {
		k = e
		goto c
	}
	aP = *I(p.Add(a, u(l3)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 36, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, l3, O, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if P != aT {
		goto w
	}
	aU = *I(p.Add(a, u(q)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
x:
	c = d
	y = y + -1
	J = e*10 + aR
	goto r
k:
	*I(p.Add(a, u(l0))) = 0
	f = 1
	goto e
a:
	return 0
c:
	return k
b:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = bb | h
	k = j
	goto c
y:
	h = 6
	j = 0
	goto b
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if X == Y {
		goto z
	}
	if f != 0 {
		t = l1
		goto h
	}
	h = 6
	j = 0
	goto b
m:
	h = 6
	j = 0
	goto b
z:
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	C = m.T0[aa].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = base.B2i32(C == -1)
	if f == ac {
		goto y
	}
	if C == -1 {
		goto A
	}
	D = l1
B:
	t = D
	goto h
A:
	D = 0
	goto B
n:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	w = ai
	goto o
p:
	*I(p.Add(a, v(u(n))+12)) = H + 1
	goto q
s:
	*I(p.Add(a, u(l0))) = 0
	s = 1
	goto f
t:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if aB != aC {
		d = c
		z = 0
		goto i
	}
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 36, 4)))
	K = m.T0[aE].(func(*base.Module, i) i)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = base.B2i32(K == -1)
	if K == -1 {
		goto C
	}
	L = c
D:
	d = L
	z = aG
	goto i
C:
	L = 0
	goto D
j:
	if b == 0 {
		g = 1
		goto g
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if aY != aZ {
		g = 0
		goto g
	}
	a0 = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 36, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto E
	}
	a4 = *I(p.Add(a, u(l0)))
	g = base.B2i32(a4 == 0)
g:
	if d != 0 {
		goto F
	}
	if g != 0 {
		goto d
	}
	k = e
	goto c
u:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	A = aM
	goto v
w:
	*I(p.Add(a, v(u(q))+12)) = P + 1
	goto x
E:
	*I(p.Add(a, u(l0))) = 0
	g = 1
	goto g
d:
	h = 2
	j = e
	goto b
F:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if a5 == a6 {
		goto G
	}
	if g == 0 {
		goto d
	}
	k = e
	goto c
G:
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 36, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if g^base.B2i32(a9 == -1) != 0 {
		k = e
		goto c
	}
	goto d
	goto d
}
func Fn9680(m *base.Module) int32 {
	a := m.M
	var P, b, Q, R, S, T, U, c, V, D, h, W, X, Y, d, Z i
	var aa, l, E, ab, n, F, ac, o, q, ad, r, G, g, H, s, K i
	var t, ae, w, x, af, y, z, ag, ah, ai, aj, ak, al, am, an, ao i
	var L, ap, N, f, A, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, O, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, e, aS, aT, aU, aV i
	var C, aW, aX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, ag, aj, ar, av, ay, aB, aE, aH, aK, aO, aQ, aS, aU
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 14776256, 4)))
	if Q == -1 {
		goto e
	}
	R = Fn9639(m, 17902020, 1559423, 45)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn22860(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
e:
	Fn65050(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10213084
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 0
	c = Fn27255(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6944, 4)))
	if D == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+72)) = D
f:
	C = *J(p.Add(a, v(u(c))+1440))
	*J(p.Add(a, v(u(c))+1440)) = C&-524545 | 524288
	*I(p.Add(a, v(u(c))+v(k[2]))) = b + 68
	h = *I(p.Add(a, v(u(c))+1028))
	*I(p.Add(a, v(u(b))+20)) = h
	base.MemoryFill(m, b+24, i(0), i(40))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(b))+64)) = W
	*I(p.Add(a, v(u(h))+184)) = b + 20
	X = Fn64677(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto g
	}
	d = Fn9626(m, b+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	E = Fn64572(m, aa, 65536, l, l)
	a = m.M
	if E == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 1
h:
	ab = *I(p.Add(a, u(d)))
	n = 0
	F = Fn64572(m, ab, 2, n, n)
	a = m.M
	if F == n {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10066
i:
	ac = *I(p.Add(a, u(d)))
	o = 0
	q = Fn64572(m, ac, 512, o, o)
	a = m.M
	if q == o {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 6
	*I(p.Add(a, u(q))) = 224781
j:
	ad = *I(p.Add(a, u(d)))
	r = 0
	G = Fn64572(m, ad, 128, r, r)
	a = m.M
	if G == r {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 2137
k:
	g = 26
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if H == 47 {
		goto d
	}
	if H == 92 {
		goto d
	}
	s = -1
	K = g + s
	if K != s {
		g = K
		goto l
	}
	t = s
m:
	ae = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, ae, 64, w, w)
	a = m.M
	if x == w {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 25 - t
	*I(p.Add(a, u(x))) = t + 517038
n:
	af = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, af, 256, y, y)
	a = m.M
	if z == y {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 35
	*I(p.Add(a, u(z))) = 85877
o:
	ag = Fn9627(m, d, 10066, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto p
	}
	aB = Fn9629(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(b))+76))
	aE = Fn28317(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(b))+76))
	aH = Fn28314(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	O = 1
	aJ = *I(p.Add(a, k[4]))
	if aJ == -1 {
		e = O
		goto c
	}
	aK = Fn9639(m, 17902020, 1563298, 46)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = O
c:
	aS = Fn46843(m, b+20)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+1440)) = C
	aU = Fn20532(m, b+68)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		m.G0 = b + 80
		return e
	}
b:
	return 0
a:
	aN = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = Fn46843(m, b+20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1440, 8))) = C
	aQ = Fn20532(m, b+68)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto b
g:
	al = *I(p.Add(a, v(u(b))+76))
	am = Fn28316(m, al, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto q
	}
	f = 1
	A = 304506
r:
	aq = *I(p.Add(a, k[4]))
	if aq == -1 {
		e = f
		goto c
	}
	ar = Fn9639(m, 17902020, 1516592, 33)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, k[4]))
	if at == -1 {
		e = f
		goto c
	}
	au = Fn9478(m, A)
	a = m.M
	av = Fn9639(m, 17902020, A, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, k[4]))
	if ax == -1 {
		e = f
		goto c
	}
	ay = Fn9639(m, 17902020, 9359890, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = f
	goto c
d:
	t = g
	goto m
p:
	ai = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn9629(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
q:
	ao = *I(p.Add(a, v(u(b))+76))
	L = Fn28312(m, ao, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if L != 0 {
		goto s
	}
	N = 304564
t:
	f = L
	A = N
	goto r
s:
	N = 304506
	goto t
}
func Fn12333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, d, ab, y, ac, k, z, ad, ae, af, ag, ah, o, ai, aj, ak i
	var al, am, an, ao, A, q, C, ap, aq, ar, D, as, c, at, l, au i
	var E, av, r, aw, F, ax, G, ay, K, az, aA, aB, aC, L, aD, n i
	var aE, aF, aG, s, aH, aI, aJ, aK, N, O, aL, aM, P, aN, aO, aP i
	var Q, aQ, t, g, R, S, T, aR, aS, aT, aU, U, aV, V, aW, W i
	var aX, aY, aZ, a0, w, a1, X, a2, a3, a4, a5, e i
	var x, f, Y, Z, a6 j
	_, _, _, _, _ = ak, am, aq, az, aT
	aa = m.G0
	d = aa - 48
	m.G0 = d
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if ab != 1 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	ac = *I(p.Add(a, v(u(l0))+192))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 100, 4)))
	z = *I(p.Add(a, v(u(l0))+188))
	if z == 0 {
		goto d
	}
	if y != 0 {
		goto d
	}
	ad = i(*B(p.Add(a, v(u(l0))+172)))
	if ad != 1 {
		e = 0
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 284, 4))) = z
c:
	e = 0
b:
	m.G0 = d + 48
	return e
d:
	af = *I(p.Add(a, v(u(l0))+164))
	if af != -1 {
		s = y
		goto f
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = x
	ag = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 2))) = h(ag)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = x
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = ah
	o = Fn9798(m, 128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	aj = *I(p.Add(a, v(u(l0))+176))
	ak = Fn11994(m, o, 1555618, 1, aj, 4, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(d))+12)) = o
	am = Fn12334(m, d+16, d+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+128))
	if ao == 0 {
		goto h
	}
	A = 0
	q = A
	C = A
i:
	ap = *I(p.Add(a, v(u(l0))+116))
	aq = Fn12335(m, d+16, ap+q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = C + 1
	as = *I(p.Add(a, v(u(l0))+128))
	if u(D) < u(as) {
		q = q + 4
		C = D
		goto i
	}
h:
	c = Fn9798(m, 184)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	l = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	au = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+au)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	E = 15060140
	*I(p.Add(a, v(u(c))+44)) = E
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	av = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(av)
	*H(p.Add(a, v(u(c))+96)) = h(l)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = f
	aw = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aw&4096 != 0 {
		goto k
	}
	F = 3
l:
	*I(p.Add(a, v(u(c))+52)) = F
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = Y
	ax = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = ay
	*I(p.Add(a, v(u(G))+8)) = c
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Z
	K = 1
	*I(p.Add(a, v(u(c))+136)) = K
	*B(p.Add(a, v(u(c))+132)) = b(K)
	*I(p.Add(a, u(c))) = 9915788
	*I(p.Add(a, v(u(c))+112)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = Z
	az = Fn11997(m, c, d+16, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto m
	}
	*I(p.Add(a, u(c))) = 10106684
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(n)
	*I(p.Add(a, v(u(c))+172)) = n
	*I(p.Add(a, v(u(c))+164)) = n
	*I(p.Add(a, v(u(c))+160)) = 9359917
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = c
	aE = 1
	*B(p.Add(a, v(u(c))+103)) = b(aE)
	aF = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+168)) = aF
	aG = *I(p.Add(a, v(u(l0))+196))
	s = aG
f:
	if s == 0 {
		goto n
	}
	aH = Fn12333(m, s, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		e = 1
		goto b
	}
	aJ = *I(p.Add(a, v(u(l0))+196))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 188, 4)))
	*I(p.Add(a, v(u(l0))+188)) = aK
	goto c
e:
	e = 1
	goto b
a:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 0
	goto e
k:
	F = r
	goto l
m:
	aB = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if aC != 1 {
		goto o
	}
	L = 0
	*I(p.Add(a, v(u(c))+36)) = L
	*B(p.Add(a, v(u(c))+40)) = b(L)
	aD = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aD)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
o:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
n:
	N = *I(p.Add(a, v(u(l0))+160))
	O = l0 + 204
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 144, 4)))
	P = m.T0[aM].(func(*base.Module, i, i) i)(m, N, O)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if P != 0 {
		g = P
		goto p
	}
	aO = *I(p.Add(a, v(u(l0))+176))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if aP != 1 {
		goto q
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+216)) = Q
	*B(p.Add(a, v(u(l0))+220)) = b(Q)
	aQ = *I(p.Add(a, v(u(l0))+204))
	Fn9058(m, aQ)
	a = m.M
q:
	t = 0
	*B(p.Add(a, v(u(l0))+220)) = b(t)
	*I(p.Add(a, v(u(l0))+216)) = t
	*I(p.Add(a, v(u(l0))+208)) = t
	*I(p.Add(a, v(u(l0))+204)) = 9359917
	*I(p.Add(a, v(u(l0))+212)) = aO
	g = O
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	S = *I(p.Add(a, v(u(l0))+176))
	if R != S {
		goto r
	}
	U = g
s:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1706, 1))))
	if aV != 0 {
		goto t
	}
	V = 0
	Fn52178(m, 3018, V, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
r:
	T = l0 + 224
	aR = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, v(u(g))+4))
	aT = Fn28755(m, T, aR, aS, R, S, d+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	U = T
	goto s
t:
	W = *I(p.Add(a, v(u(k))+4))
	aX = *I(p.Add(a, v(u(l0))+164))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 224, 4)))
	w = m.T0[a0].(func(*base.Module, i, i, i, i) i)(m, W, aX, U, aY)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+188)) = w
	X = 1
	if w == 0 {
		e = X
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 72, 4)))
	if a3 == 3 {
		e = X
		goto b
	}
	a4 = i(*B(p.Add(a, v(u(l0))+172)))
	if a4 != 1 {
		goto c
	}
	a5 = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 284, 4))) = w
	goto c
}
func Fn12343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, b, k, ao, q, ap, aq, ar, as, H, at, l, w, K, au, av i
	var L, x, y, g, aw, ax, N, c, z, ay, A, az, d, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, C, aO, O, aP i
	var P, Q, R, S, D, T, aQ, aR, aS, aT, aU, aV, aW, U, V, W i
	var X, Y, Z, e, aa, s, n, t, aX, ab, ac, ad, aY, h, o, ae i
	var af, E, aZ, ag, a0, ah, a1, F, ai, a2, a3, a4, a5, aj, a6, f i
	var G, ak, a7, a8, a9, al, am j
	an = m.G0
	b = an - 512
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if k == 0 {
		goto c
	}
	ao = i(*B(p.Add(a, v(u(l0))+103)))
	if ao != 0 {
		goto l
	}
	q = 0
	ap = i(*B(p.Add(a, v(u(l0))+168)))
	if ap&1 == q {
		f = q
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 1))))
	if as&128 != 0 {
		f = q
		goto a
	}
	*I(p.Add(a, v(u(l0))+164)) = -1
	f = q
a:
	m.G0 = b + 512
	return f
c:
	aj = 0
	Fn52178(m, 1191, aj, aj)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	f = 1
	goto a
l:
	H = 0
	at = *I(p.Add(a, v(u(l0))+164))
	if at == -1 {
		f = H
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 372, 4)))
	if K == 0 {
		ai = k
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	av = *I(p.Add(a, v(u(l0))+168))
	L = 0
	x = L
	y = au + 4
	G = 0
	g = L
m:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aw&128 == 0 {
		c = g
		goto d
	}
	ak = j(1) << (uint(G) % 64)
	if av&1 == 0 {
		goto n
	}
	a7 = *J(p.Add(a, v(u(l))+136))
	if base.B2i32(a7&ak == 0) == 0 {
		goto g
	}
	c = g
d:
	am = G + 1
	if base.I64_extend_i32_u(K) != am {
		x = x + 1
		y = y + 112
		G = am
		g = c
		goto m
	}
	if c == 0 {
		F = k
		goto h
	}
	z = 0
	ay = *I(p.Add(a, v(u(l0))+128))
	if ay == z {
		Y = z
		goto o
	}
	A = 0
p:
	az = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(az+A<<2)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 116, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 2 {
		r = d
		goto i
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 672, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 54 {
		r = d
		goto i
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	r = aJ
i:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 280, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	C = 0
q:
	aO = *I(p.Add(a, v(u(l))+160))
	O = C << 2
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b+256+O)), 0, 4)))
	P = aO + aP*112
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if Q == 0 {
		goto r
	}
	R = b + O
	S = Q
	D = 0
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 156, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+D)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 100, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, T, aR)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		goto t
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aW + 1
t:
	U = S + -1
	if U != 0 {
		S = U
		D = D + 24
		goto s
	}
r:
	V = C + 1
	if V != c {
		C = V
		goto q
	}
	W = A + 1
	X = *I(p.Add(a, v(u(l0))+128))
	if u(W) < u(X) {
		A = W
		goto p
	}
	Y = X
o:
	Z = 0
	e = Z
	aa = c
	s = Z
	n = z
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4)))
	if u(t) <= u(e) {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b+256+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 4))) = aX
	h = t
	o = 0
e:
	ae = aa + -1
	if ae != 0 {
		e = h
		aa = ae
		s = o
		n = n + 4
		goto u
	}
	af = 0
	E = b + 256
w:
	if u(h) < u(Y) {
		goto j
	}
	aZ = *I(p.Add(a, v(u(l))+160))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+ag*112)), 12, 4)))
	if u(h) < u(a0) {
		goto j
	}
	*I(p.Add(a, v(u(l0))+164)) = ag
	f = 0
	goto a
f:
	a2 = i(*B(p.Add(a, v(u(l0))+168)))
	if a2&1 == 0 {
		goto c
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 100, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 1))))
	if a5&128 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+164)) = -1
	f = H
	goto a
g:
	N = g << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+256+N)), 0, 4))) = x
	c = g + 1
	goto d
n:
	a8 = *J(p.Add(a, v(u(w))+256))
	a9 = *J(p.Add(a, v(u(w))+264))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1394, 1))))
	if ax&8 != 0 {
		goto x
	}
	al = a9
y:
	if a8&al&ak == 0 {
		c = g
		goto d
	}
	goto g
x:
	al = -1
	goto y
h:
	if F == 0 {
		goto c
	}
	ai = F
	goto f
b:
	return 0
v:
	if e == 0 {
		h = 0
		o = s
		goto e
	}
	if t != e {
		h = e
		o = s
		goto e
	}
	ab = s + 1
	ac = ab << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ac)), 0, 4))) = e
	ad = b + 256
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+ac)), 0, 4))) = aY
	h = e
	o = ab
	goto e
k:
	a1 = *I(p.Add(a, v(u(l0))+192))
	F = a1
	goto h
j:
	ah = af + 1
	if u(ah) <= u(o) {
		af = ah
		E = E + 4
		goto w
	}
	goto k
	goto k
}
func Fn13898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, k, an, ao i
	var ap, aq, l, n, ar, d, o, q, as, at, r, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, s, t, aI, f, w, aJ, aK i
	var x, y, z, aL, g, A, aM, aN, C, D, E, aO, h, F, aP, aQ i
	var G, aR, aS, aT, aU, aV, H, e, aW, aX, aY, aZ, a0, a1, a2, c i
	var a3, J, a4, a5, a6, a7, a8, a9 i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch j + -13 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		H = j
	case 12:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	case 23:
		goto r
	case 25:
		goto s
	case 26:
		goto t
	case 27:
		goto u
	case 28:
		goto v
	case 29:
		goto w
	case 30:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	}
A:
	if H&255 != 29 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aW != 29 {
		goto c
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if aX != aY {
		goto c
	}
	aZ = Fn9798(m, 200)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(e))+100))
	a2 = *I(p.Add(a, v(u(l0))+100))
	c = Fn10092(m, aZ, a1, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = J
	*I(p.Add(a, u(c))) = 9761284
	*I(p.Add(a, v(u(c))+188)) = 14814388
	*I(p.Add(a, v(u(c))+184)) = J
	a4 = 1
	*B(p.Add(a, v(u(c))+103)) = b(a4)
	*I(p.Add(a, v(u(c))+192)) = c + 188
	Fn10081(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 248, 4)))
	m.T0[a7].(func(*base.Module, i))(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+100)) = c
	a9 = *I(p.Add(a, v(u(e))+96))
	*I(p.Add(a, v(u(l0))+96)) = a9
c:
	return
b:
	aV = i(*B(p.Add(a, u(l0))))
	H = aV
	goto A
z:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, aT, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
y:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, aR, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E == 0 {
		goto b
	}
	aO = *I(p.Add(a, v(u(D))+4))
	h = aO
	F = E << 2
B:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13898(m, aP, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = F + -4
	if G != 0 {
		h = h + 4
		F = G
		goto B
	}
	goto b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(y))+4))
	g = aL
	A = z << 2
C:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13898(m, aM, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = A + -4
	if C != 0 {
		g = g + 4
		A = C
		goto C
	}
	goto b
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(s))+4))
	f = aI
	w = t << 2
D:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13898(m, aJ, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		f = f + 4
		w = x
		goto D
	}
	goto b
x:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, aG, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
w:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13898(m, aE, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
v:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, aC, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
u:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, aA, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
t:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, ay, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, aw, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
r:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, au, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, ap, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(l))+4))
	d = ar
	o = n * 36
E:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if q != l1 {
		goto F
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn13898(m, as, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
F:
	r = o + -36
	if r != 0 {
		d = d + 36
		o = r
		goto E
	}
	goto b
p:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if k != l1 {
		goto b
	}
	an = *I(p.Add(a, v(u(l0))+96))
	Fn13898(m, an, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
o:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, al, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, ah, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn13898(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, af, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, ab, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, X, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13898(m, Z, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, T, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13898(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, P, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13898(m, R, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13898(m, K, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13898(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
}
func Fn15065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, R, q, T, y, U, z, d, V, t, w, r, g, h, f i
	var W, s, X, A, Y, C, e, D, E, F, G, H, J, Z, aa, ab i
	var ac, ad, ae, af, ag, k, l, n, o, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, x, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, K, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, L, N, O, P i
	var aT, aU, aV, aW j
	_, _, _, _, _, _, _ = T, X, ah, al, aE, aM, aO
	Q = m.G0
	c = Q - 192
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	T = base.B2i32(q < 0)
	if q < 0 {
		goto i
	}
	y = q
j:
	if y == 0 {
		goto f
	}
	U = *I(p.Add(a, u(l0)))
	if q < 0 {
		goto k
	}
	z = l0
l:
	d = Fn15194(m, c+44)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	t = d + 12
	w = 0
	r = z
	g = w
	h = w
	f = w
m:
	W = *I(p.Add(a, u(l0)))
	s = i(*S(p.Add(a, v(u(l0))+11)))
	X = base.B2i32(s < 0)
	if s < 0 {
		goto n
	}
	A = l0
o:
	Y = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto p
	}
	C = s
q:
	if r == A+C {
		goto r
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if (h|f)&1 != 0 {
		goto g
	}
	if e != 96 {
		goto g
	}
	D = 0
	k = 96
	l = g ^ 1
	n = D
	o = D
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(k)
	ah = Fn9639(m, d+8, c+20, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = l
	O = n
	P = o
s:
	r = r + 1
	g = N
	h = O
	f = P
	goto m
f:
	m.G0 = c + 192
	return
i:
	y = R
	goto j
k:
	z = U
	goto l
b:
	return
d:
	L = 0
	N = H
	O = L
	P = L
	goto s
t:
	aQ = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aQ {
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aS = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
	goto d
e:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(K+-12)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aG)), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 9686584
	aI = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = aI
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < aJ {
		goto u
	}
	aK = *I(p.Add(a, v(u(d))+44))
	aL = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	aM = Fn8423(m, d+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn8075(m, d+64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto f
a:
	aD = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn15197(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
v:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < au {
		goto w
	}
	av = *I(p.Add(a, v(u(c))+32))
	aw = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, av, aw&2147483647)
	a = m.M
w:
	if ab != 0 {
		goto e
	}
	x = Fn9646(m, c+20, 9359917)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15196(m, t, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto x
	}
	goto t
r:
	Fn15195(m, c+8, t, c+20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, l1, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto y
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ar {
		goto e
	}
	as = *I(p.Add(a, v(u(c))+8))
	at = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, as, at&2147483647)
	a = m.M
	goto e
n:
	A = W
	goto o
p:
	C = Y
	goto q
g:
	if (g|f)&1 != 0 {
		goto z
	}
	if e == 39 {
		E = 0
		k = 39
		l = E
		n = h ^ 1
		o = E
		goto c
	}
z:
	F = g | h
	if F&1 != 0 {
		goto h
	}
	if e != 39 {
		goto A
	}
	G = 0
	k = 39
	l = G
	n = G
	o = f ^ 1
	goto c
h:
	k = e
	l = g
	n = h
	o = F ^ 1 | f
	goto c
A:
	if f&1 != 0 {
		goto h
	}
	H = 0
	if e == 32 {
		goto d
	}
	if e != 44 {
		J = 0
		k = e
		l = H
		n = J
		o = J
		goto c
	}
	Fn15195(m, c+32, t, c+20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto v
	}
	ad = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ae {
		goto B
	}
	af = *I(p.Add(a, v(u(c))+32))
	ag = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, af, ag&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
y:
	an = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ao {
		goto C
	}
	ap = *I(p.Add(a, v(u(c))+8))
	aq = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
x:
	az = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aA {
		goto D
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aC = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
}
func Fn15175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, G, H, K, L, d, N, O, P, Q, R, f, T, U, V i
	var W, X, Y, Z, aa, ab, ac, n, ad, ae, af, ag, ah, ai, g, aj i
	var ak, al, am, an, ao, ap, aq, ar, e, as, o, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, q, r, s, t, w, aV, h, l, aW i
	var aX, aY, aZ, x, y, z, A, C, D, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, E i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA j
	_, _, _ = Z, aA, bl
	F = m.G0
	c = F - 128
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn15509(m, c+88, G, H, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	Fn15124(m, c+24, O, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	R = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 0
	*J(p.Add(a, v(u(c))+76)) = 0
	f = R
h:
	if f == Q {
		goto i
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	if T < 0 {
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = U
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = bo
k:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	if Y == 0 {
		goto l
	}
	h = 4
	l = 1
d:
	aW = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aW {
		goto m
	}
	aX = *I(p.Add(a, v(u(c))+8))
	aY = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
m:
	switch h {
	case 0, 4:
		goto n
	default:
		x = l
	}
o:
	*I(p.Add(a, v(u(c))+24)) = c + 76
	y = c + 24
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		goto p
	}
	Fn14958(m, z, A)
	a = m.M
	C = *I(p.Add(a, u(y)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn9018(m, D, a0-D)
	a = m.M
p:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < a1 {
		goto q
	}
	a2 = *I(p.Add(a, v(u(d))+24))
	a3 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
q:
	a4 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < a4 {
		goto r
	}
	a5 = *I(p.Add(a, v(u(d))+12))
	a6 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
r:
	a7 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a7 {
		goto s
	}
	a8 = *I(p.Add(a, u(d)))
	a9 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
s:
	E = x
t:
	m.G0 = c + 128
	return E
b:
	bk = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	if bk == 0 {
		goto u
	}
	m.ExcPending = 1
e:
	return 0
c:
	ba = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bb {
		goto v
	}
	bc = *I(p.Add(a, v(u(d))+24))
	bd = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
v:
	be = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < be {
		goto w
	}
	bf = *I(p.Add(a, v(u(d))+12))
	bg = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
w:
	bh = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bh {
		goto x
	}
	bi = *I(p.Add(a, u(d)))
	bj = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto b
a:
	aU = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = c + 76
	q = c + 124
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		goto y
	}
	Fn14958(m, r, s)
	a = m.M
	t = *I(p.Add(a, u(q)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9018(m, w, aV-w)
	a = m.M
y:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto c
i:
	ai = *I(p.Add(a, v(u(c))+76))
	g = ai
z:
	aj = *I(p.Add(a, v(u(c))+80))
	if g == aj {
		x = 0
		goto o
	}
	ak = 0
	al = *I(p.Add(a, k[5]))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if am < ak {
		goto A
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = an
	bu = *J(p.Add(a, u(g)))
	*J(p.Add(a, v(u(c))+8)) = bu
B:
	ar = 1
	*B(p.Add(a, v(u(c))+20)) = b(ar)
	e = Fn15512(m, c+24, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	bv = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = bv
	o = c + 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = at
	*I(p.Add(a, u(o))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	au = i(*B(p.Add(a, v(u(c))+20)))
	*B(p.Add(a, v(u(c))+72)) = b(au)
	Fn15180(m, al, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto C
	}
	aF = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < aF {
		goto D
	}
	aG = *I(p.Add(a, v(u(c))+60))
	aH = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
D:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < aI {
		goto E
	}
	aJ = *I(p.Add(a, v(u(e))+24))
	aK = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
E:
	aL = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < aL {
		goto F
	}
	aM = *I(p.Add(a, v(u(e))+12))
	aN = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
F:
	aO = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aO {
		goto G
	}
	aP = *I(p.Add(a, u(e)))
	aQ = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
G:
	aR = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aR {
		goto H
	}
	aS = *I(p.Add(a, v(u(c))+8))
	aT = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
H:
	g = g + 12
	goto z
j:
	V = *I(p.Add(a, v(u(f))+44))
	W = *I(p.Add(a, v(u(f))+48))
	Fn7948(m, c+8, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+24)) = bp
	bq = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+32)) = bq
	Z = Fn15177(m, l2, c+8, c+24, 0, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+24)) = br
	bs = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+32)) = bs
	ab = Fn15177(m, l2, c+8, c+24, 1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	n = 1
	if ab != 0 {
		h = n
		l = n
		goto d
	}
	Fn15182(m, c+76, c+8)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		h = 0
		l = 0
		goto d
	}
g:
	ae = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < af {
		goto I
	}
	ag = *I(p.Add(a, v(u(c))+8))
	ah = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
A:
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, c+8, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto B
f:
	aB = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aC {
		goto J
	}
	aD = *I(p.Add(a, v(u(c))+8))
	aE = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
C:
	aw = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < ax {
		goto K
	}
	ay = *I(p.Add(a, v(u(e))+36))
	az = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, ay, az&2147483647)
	a = m.M
K:
	aA = Fn15513(m, e)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto f
n:
	aZ = *I(p.Add(a, u(f)))
	f = aZ
	goto h
u:
	m.G0 = c
	bl = Fn9042(m, i(bA))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto e
	}
	Fn9043(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	E = 1
	goto t
}
func Fn16443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ck, i7, i8, eK, eL, eM, i9, h, an, ao, eN, ja, cl, eO, ap i
	var cm, cn, jb, eP, aq, ar, eQ, jc, jd, eR, co, je, cp, eS, eT, cq i
	var cr, cs, F, as, eU, eV, jf, at, au, eW, eX, eY, eZ, jg, e0, aa i
	var jh, ji, jj, jk, e1, e2, e3, jl, k, av, aw, e4, jm, ct, e5, ax i
	var cu, cv, jn, e6, ay, az, e7, jo, jp, e8, cw, jq, cx, e9, fa, cy i
	var cz, cA, G, aA, fb, fc, jr, aB, aC, fd, fe, ff, fg, js, fh, ab i
	var l, jt, ju, fi, fj, fk, jv, n, aD, aE, fl, jw, cB, fm, aF, cC i
	var cD, jx, fn, aG, aH, fo, jy, jz, fp, cE, jA, cF, fq, fr, cG, cH i
	var cI, H, aI, fs, ft, jB, aJ, aK, fu, fv, fw, fx, jC, fy, K, jD i
	var jE, jF, jG, fz, fA, fB, jH, o, aL, aM, fC, jI, cJ, fD, aN, cK i
	var cL, jJ, fE, aO, aP, fF, jK, jL, fG, cM, jM, cN, fH, fI, cO, cP i
	var cQ, L, aQ, fJ, fK, jN, aR, aS, fL, fM, fN, fO, jO, fP, ac, cR i
	var jP, jQ, jR, fQ, fR, fS, jS, q, aT, aU, fT, jT, cS, fU, aV, cT i
	var cU, jU, fV, aW, aX, fW, jV, jW, fX, cV, jX, cW, fY, fZ, cX, cY i
	var cZ, N, aY, f0, f1, jY, aZ, a0, f2, f3, f4, f5, jZ, f6, ad, j0 i
	var j1, c, e, c0, j2, j3, j4, j5, j6, f7, j7, j8, j9, ka, kb, kc i
	var kd, c1, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr i
	var ks, kt, ku, kv, kw, kx, ky, b, d, r, kz, kA, kB, kC, kD, f8 i
	var kE, kF, kG, kH, kI, kJ, kK, c2, kL, kM, kN, kO, kP, kQ, kR, kS i
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, c3, k6, k7 i
	var f9, ga, gb, k8, s, a1, a2, gc, k9, c4, gd, a3, c5, c6, la, ge i
	var a4, a5, gf, lb, lc, gg, c7, ld, c8, gh, gi, c9, da, db, O, a6 i
	var gj, gk, le, a7, a8, gl, gm, gn, gp, lf, gq, ae, lg, lh, li, lj i
	var gr, gs, gt, lk, t, a9, ba, gu, ll, dc, gv, bb, dd, de, lm, gw i
	var bc, bd, gx, ln, lo, gy, df, lp, dg, gz, gA, dh, di, dj, P, be i
	var gB, gC, lq, bf, bg, gD, gE, gF, gG, lr, gH, af, ls, gI, lt, gJ i
	var gK, gL, lu, w, bh, bi, gM, lv, dk, gN, bj, dl, dm, lw, gO, bk i
	var bl, gP, lx, ly, gQ, dn, lz, do, gR, gS, dp, dq, dr, Q, bm, gT i
	var gU, lA, bn, bo, gV, gW, gX, gY, lB, gZ, ag, g0, lC, lD, g1, g2 i
	var g3, lE, x, bp, bq, g4, lF, ds, g5, br, dt, du, lG, g6, bs, bt i
	var g7, lH, lI, g8, dv, lJ, dw, g9, ha, dx, dy, dz, R, bu, hb, hc i
	var lK, bv, bw, hd, he, hf, hg, lL, hh, ah, lM, lN, hi, hj, hk, lO i
	var y, bx, by, hl, lP, dA, hm, bz, dB, dC, lQ, hn, bA, bB, ho, lR i
	var lS, hp, dD, lT, dE, hq, hr, dF, dG, dH, S, bC, hs, ht, lU, bD i
	var bE, hu, hv, hw, hx, lV, hy, ai, lW, lX, hz, hA, hB, lY, z, bF i
	var bG, hC, lZ, dI, hD, bH, dJ, dK, l3, hE, bI, bJ, hF, l4, l5, hG i
	var dL, l6, dM, hH, hI, dN, dO, dP, T, bK, hJ, hK, l7, bL, bM, hL i
	var hM, hN, hO, l8, hP, U, hQ, l9, ma, hR, hS, hT, mb, A, bN, bO i
	var hU, mc, dQ, hV, bP, dR, dS, md, hW, bQ, bR, hX, me, mf, hY, dT i
	var mg, dU, hZ, h0, dV, dW, dX, V, bS, h1, h2, mh, bT, bU, h3, h4 i
	var h5, h6, mi, h7, aj, dY, mj, mk, ml, h8, h9, ia, mm, C, bV, bW i
	var ib, mn, dZ, ic, bX, d0, d1, mo, id, bY, bZ, ie, mp, mq, ig, d2 i
	var mr, d3, ih, ii, d4, d5, d6, W, b0, ij, ik, ms, b1, b2, il, im i
	var in, io, mt, ip, ak, iq, ir, is, d7, X, d8, d9, ea, eb, ec, mu i
	var mv, it, iu, iv, mw, D, b3, b4, iw, mx, ed, ix, b5, ee, ef, my i
	var iy, b6, b7, iz, mz, mA, iA, eg, mB, eh, iB, iC, ei, ej, ek, Y i
	var b8, iD, iE, mC, b9, ca, iF, iG, iH, iI, mD, iJ, al, iK, cb, el i
	var mE, iL, em, mF, iM, iN, mG, E, cc, cd, iO, mH, en, iP, ce, eo i
	var ep, mI, iQ, cf, cg, iR, mJ, mK, iS, eq, mL, er, iT, iU, es, et i
	var eu, Z, ch, iV, iW, mM, ci, cj, iX, iY, iZ, i0, mN, i1, am, i2 i
	var i3, i4, i5, i6, f i
	var ev, ew, ex, ey, mO, ez, eA, eB, eC, eD, mP, eE, eF, eG, mQ, eH j
	var mR, eI, eJ j
	g = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		f = g
		goto a
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	default:
	}
	lM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	lN = *I(p.Add(a, u(l0)))
	hi = 4
	hj = lN + hi
	hk = lM + hi
	lO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	eE = *J(p.Add(a, u(l2)))
	if v(eE) < 4294967296 {
		hv = hk
		hw = hj
		goto ae
	}
	y = base.I32_wrap_i64(eE) + 16
	bx = hk
	by = hj
	hl = base.I32_wrap_i64(j(v(eE)>>32)) * 20
af:
	lP = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+2)), 0, 1))))
	if lP != 1 {
		bA = bx
		bB = by
		goto v
	}
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	hm = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	if dA != hm {
		goto ag
	}
	bz = 1
	dB = by + bz
	dC = bx + bz
	if u(bz) < u((dA+bz)&255) {
		bA = dC
		bB = dB
		goto v
	}
	lQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+1)), 0, 1))))
	if lQ != 0 {
		bD = dC
		bE = dB
		goto w
	}
	hn = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	bD = dC + hn
	bE = dB + hn
w:
	hu = hl + -20
	if hu != 0 {
		y = y + 20
		bx = bD
		by = bE
		hl = hu
		goto af
	}
	hv = bD
	hw = bE
ae:
	hx = 0
	if lO&1 == hx {
		hy = hx
		goto ah
	}
	lV = Fn9463(m, hv, hw, 8)
	a = m.M
	hy = i(u(lV) >> 31)
ah:
	ai = hy
e:
	lW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	lX = *I(p.Add(a, v(u(l0))+4))
	hz = 4
	hA = lX + hz
	hB = lW + hz
	lY = i(*B(p.Add(a, v(u(l2))+8)))
	eF = *J(p.Add(a, u(l2)))
	if v(eF) < 4294967296 {
		hM = hB
		hN = hA
		goto ai
	}
	z = base.I32_wrap_i64(eF) + 16
	bF = hB
	bG = hA
	hC = base.I32_wrap_i64(j(v(eF)>>32)) * 20
aj:
	lZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+2)), 0, 1))))
	if lZ != 1 {
		bI = bF
		bJ = bG
		goto x
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	hD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	if dI != hD {
		goto ak
	}
	bH = 1
	dJ = bG + bH
	dK = bF + bH
	if u(bH) < u((dI+bH)&255) {
		bI = dK
		bJ = dJ
		goto x
	}
	l3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1)), 0, 1))))
	if l3 != 0 {
		bL = dK
		bM = dJ
		goto y
	}
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	bL = dK + hE
	bM = dJ + hE
y:
	hL = hC + -20
	if hL != 0 {
		z = z + 20
		bF = bL
		bG = bM
		hC = hL
		goto aj
	}
	hM = bL
	hN = bM
ai:
	hO = 0
	if lY&1 == hO {
		hP = hO
		goto al
	}
	l8 = Fn9463(m, hM, hN, 8)
	a = m.M
	hP = i(u(l8) >> 31)
al:
	U = hP
f:
	if ai != 0 {
		goto am
	}
	if U == 0 {
		goto b
	}
	hQ = *I(p.Add(a, v(u(l0))+8))
	l9 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = l9
	*I(p.Add(a, v(u(l0))+4)) = hQ
	ma = *I(p.Add(a, u(l0)))
	hR = 4
	hS = ma + hR
	hT = hQ + hR
	mb = i(*B(p.Add(a, v(u(l2))+8)))
	eG = *J(p.Add(a, u(l2)))
	if v(eG) < 4294967296 {
		h4 = hT
		h5 = hS
		goto an
	}
	A = base.I32_wrap_i64(eG) + 16
	bN = hT
	bO = hS
	hU = base.I32_wrap_i64(j(v(eG)>>32)) * 20
ao:
	mc = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+2)), 0, 1))))
	if mc != 1 {
		bQ = bN
		bR = bO
		goto z
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))))
	hV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 1))))
	if dQ != hV {
		goto ap
	}
	bP = 1
	dR = bO + bP
	dS = bN + bP
	if u(bP) < u((dQ+bP)&255) {
		bQ = dS
		bR = dR
		goto z
	}
	md = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+1)), 0, 1))))
	if md != 0 {
		bT = dS
		bU = dR
		goto A
	}
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(A+-12)), 0, 4)))
	bT = dS + hW
	bU = dR + hW
A:
	h3 = hU + -20
	if h3 != 0 {
		A = A + 20
		bN = bT
		bO = bU
		hU = h3
		goto ao
	}
	h4 = bT
	h5 = bU
an:
	h6 = 0
	if mb&1 == h6 {
		h7 = h6
		goto aq
	}
	mi = Fn9463(m, h4, h5, 8)
	a = m.M
	h7 = i(u(mi) >> 31)
aq:
	aj = h7
g:
	if aj == 0 {
		goto b
	}
	mQ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(mQ, j(32))
b:
	iq = l0 + 12
	if iq == l1 {
		f = g
		goto a
	}
	ir = 0
	d7 = l0 + 8
	d8 = iq
	ea = ir
	ec = ir
	is = d7
	X = d8
	d9 = ea
	eb = ec
ar:
	mu = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	mv = *I(p.Add(a, base.MemoryEA(m, v(u(is)), 0, 4)))
	it = 4
	iu = mv + it
	iv = mu + it
	mw = i(*B(p.Add(a, v(u(l2))+8)))
	eI = *J(p.Add(a, u(l2)))
	if v(eI) < 4294967296 {
		iG = iv
		iH = iu
		goto as
	}
	D = base.I32_wrap_i64(eI) + 16
	b3 = iv
	b4 = iu
	iw = base.I32_wrap_i64(j(v(eI)>>32)) * 20
at:
	mx = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+2)), 0, 1))))
	if mx != 1 {
		b6 = b3
		b7 = b4
		goto B
	}
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 1))))
	ix = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	if ed != ix {
		goto au
	}
	b5 = 1
	ee = b4 + b5
	ef = b3 + b5
	if u(b5) < u((ed+b5)&255) {
		b6 = ef
		b7 = ee
		goto B
	}
	my = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+1)), 0, 1))))
	if my != 0 {
		b9 = ef
		ca = ee
		goto C
	}
	iy = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	b9 = ef + iy
	ca = ee + iy
C:
	iF = iw + -20
	if iF != 0 {
		D = D + 20
		b3 = b9
		b4 = ca
		iw = iF
		goto at
	}
	iG = b9
	iH = ca
as:
	iI = 0
	if mw&1 == iI {
		iJ = iI
		goto av
	}
	mD = Fn9463(m, iG, iH, 8)
	a = m.M
	iJ = i(u(mD) >> 31)
av:
	al = iJ
h:
	if al == 0 {
		i4 = eb
		goto D
	}
	iK = *I(p.Add(a, u(X)))
	cb = d9
aw:
	el = l0 + cb
	mE = *I(p.Add(a, base.MemoryEA(m, v(u(el+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(el+12)), 0, 4))) = mE
	if cb != -8 {
		goto ax
	}
	i2 = l0
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(i2)), 0, 4))) = iK
	i3 = eb + 1
	if i3 != 8 {
		i4 = i3
		goto D
	}
	return base.B2i32(X+4 == l1)
a:
	return f
ad:
	b = l0 + 4
	d = l0 + 8
	r = l0 + 12
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	kB = Fn16414(m, l2, kz, kA)
	a = m.M
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	kD = *I(p.Add(a, u(b)))
	f8 = Fn16414(m, l2, kC, kD)
	a = m.M
	if kB != 0 {
		goto az
	}
	if f8 == 0 {
		goto c
	}
	kE = *I(p.Add(a, u(b)))
	kF = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = kF
	*I(p.Add(a, u(d))) = kE
	kG = *I(p.Add(a, u(b)))
	kH = *I(p.Add(a, u(l0)))
	kI = Fn16414(m, l2, kG, kH)
	a = m.M
	if kI == 0 {
		goto c
	}
	kJ = *I(p.Add(a, u(l0)))
	kK = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l0))) = kK
	*I(p.Add(a, u(b))) = kJ
c:
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	kS = *I(p.Add(a, u(d)))
	kT = Fn16414(m, l2, kR, kS)
	a = m.M
	if kT == 0 {
		goto t
	}
	kU = *I(p.Add(a, u(d)))
	kV = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(d))) = kV
	*I(p.Add(a, u(r))) = kU
	kW = *I(p.Add(a, u(d)))
	kX = *I(p.Add(a, u(b)))
	kY = Fn16414(m, l2, kW, kX)
	a = m.M
	if kY == 0 {
		goto t
	}
	kZ = *I(p.Add(a, u(b)))
	k0 = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = k0
	*I(p.Add(a, u(d))) = kZ
	k1 = *I(p.Add(a, u(b)))
	k2 = *I(p.Add(a, u(l0)))
	k3 = Fn16414(m, l2, k1, k2)
	a = m.M
	if k3 == 0 {
		goto t
	}
	k4 = *I(p.Add(a, u(l0)))
	k5 = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l0))) = k5
	*I(p.Add(a, u(b))) = k4
t:
	c3 = l1 + -4
	k6 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	k7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f9 = 4
	ga = k7 + f9
	gb = k6 + f9
	k8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	eA = *J(p.Add(a, u(l2)))
	if v(eA) < 4294967296 {
		gm = gb
		gn = ga
		goto aA
	}
	s = base.I32_wrap_i64(eA) + 16
	a1 = gb
	a2 = ga
	gc = base.I32_wrap_i64(j(v(eA)>>32)) * 20
aB:
	k9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+2)), 0, 1))))
	if k9 != 1 {
		a4 = a1
		a5 = a2
		goto E
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	if c4 != gd {
		goto aC
	}
	a3 = 1
	c5 = a2 + a3
	c6 = a1 + a3
	if u(a3) < u((c4+a3)&255) {
		a4 = c6
		a5 = c5
		goto E
	}
	la = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+1)), 0, 1))))
	if la != 0 {
		a7 = c6
		a8 = c5
		goto F
	}
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	a7 = c6 + ge
	a8 = c5 + ge
F:
	gl = gc + -20
	if gl != 0 {
		s = s + 20
		a1 = a7
		a2 = a8
		gc = gl
		goto aB
	}
	gm = a7
	gn = a8
aA:
	gp = 0
	if k8&1 == gp {
		gq = gp
		goto aD
	}
	lf = Fn9463(m, gm, gn, 8)
	a = m.M
	gq = i(u(lf) >> 31)
aD:
	ae = gq
i:
	if ae == 0 {
		f = g
		goto a
	}
	lg = *I(p.Add(a, u(r)))
	lh = *I(p.Add(a, u(c3)))
	*I(p.Add(a, u(r))) = lh
	*I(p.Add(a, u(c3))) = lg
	li = *I(p.Add(a, u(r)))
	lj = *I(p.Add(a, u(d)))
	gr = 4
	gs = lj + gr
	gt = li + gr
	lk = i(*B(p.Add(a, v(u(l2))+8)))
	eB = *J(p.Add(a, u(l2)))
	if v(eB) < 4294967296 {
		gE = gt
		gF = gs
		goto aE
	}
	t = base.I32_wrap_i64(eB) + 16
	a9 = gt
	ba = gs
	gu = base.I32_wrap_i64(j(v(eB)>>32)) * 20
aF:
	ll = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+2)), 0, 1))))
	if ll != 1 {
		bc = a9
		bd = ba
		goto G
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	gv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	if dc != gv {
		goto aG
	}
	bb = 1
	dd = ba + bb
	de = a9 + bb
	if u(bb) < u((dc+bb)&255) {
		bc = de
		bd = dd
		goto G
	}
	lm = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+1)), 0, 1))))
	if lm != 0 {
		bf = de
		bg = dd
		goto H
	}
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	bf = de + gw
	bg = dd + gw
H:
	gD = gu + -20
	if gD != 0 {
		t = t + 20
		a9 = bf
		ba = bg
		gu = gD
		goto aF
	}
	gE = bf
	gF = bg
aE:
	gG = 0
	if lk&1 == gG {
		gH = gG
		goto aH
	}
	lr = Fn9463(m, gE, gF, 8)
	a = m.M
	gH = i(u(lr) >> 31)
aH:
	af = gH
j:
	if af == 0 {
		f = g
		goto a
	}
	ls = *I(p.Add(a, u(d)))
	gI = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(d))) = gI
	*I(p.Add(a, u(r))) = ls
	lt = *I(p.Add(a, u(b)))
	gJ = 4
	gK = lt + gJ
	gL = gI + gJ
	lu = i(*B(p.Add(a, v(u(l2))+8)))
	eC = *J(p.Add(a, u(l2)))
	if v(eC) < 4294967296 {
		gW = gL
		gX = gK
		goto aI
	}
	w = base.I32_wrap_i64(eC) + 16
	bh = gL
	bi = gK
	gM = base.I32_wrap_i64(j(v(eC)>>32)) * 20
aJ:
	lv = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+2)), 0, 1))))
	if lv != 1 {
		bk = bh
		bl = bi
		goto I
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	gN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	if dk != gN {
		goto aK
	}
	bj = 1
	dl = bi + bj
	dm = bh + bj
	if u(bj) < u((dk+bj)&255) {
		bk = dm
		bl = dl
		goto I
	}
	lw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+1)), 0, 1))))
	if lw != 0 {
		bn = dm
		bo = dl
		goto J
	}
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	bn = dm + gO
	bo = dl + gO
J:
	gV = gM + -20
	if gV != 0 {
		w = w + 20
		bh = bn
		bi = bo
		gM = gV
		goto aJ
	}
	gW = bn
	gX = bo
aI:
	gY = 0
	if lu&1 == gY {
		gZ = gY
		goto aL
	}
	lB = Fn9463(m, gW, gX, 8)
	a = m.M
	gZ = i(u(lB) >> 31)
aL:
	ag = gZ
k:
	if ag == 0 {
		f = g
		goto a
	}
	g0 = *I(p.Add(a, v(u(l0))+8))
	lC = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = lC
	*I(p.Add(a, v(u(l0))+4)) = g0
	lD = *I(p.Add(a, u(l0)))
	g1 = 4
	g2 = lD + g1
	g3 = g0 + g1
	lE = i(*B(p.Add(a, v(u(l2))+8)))
	eD = *J(p.Add(a, u(l2)))
	if v(eD) < 4294967296 {
		he = g3
		hf = g2
		goto aM
	}
	x = base.I32_wrap_i64(eD) + 16
	bp = g3
	bq = g2
	g4 = base.I32_wrap_i64(j(v(eD)>>32)) * 20
aN:
	lF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+2)), 0, 1))))
	if lF != 1 {
		bs = bp
		bt = bq
		goto K
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	g5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	if ds != g5 {
		goto aO
	}
	br = 1
	dt = bq + br
	du = bp + br
	if u(br) < u((ds+br)&255) {
		bs = du
		bt = dt
		goto K
	}
	lG = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+1)), 0, 1))))
	if lG != 0 {
		bv = du
		bw = dt
		goto L
	}
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	bv = du + g6
	bw = dt + g6
L:
	hd = g4 + -20
	if hd != 0 {
		x = x + 20
		bp = bv
		bq = bw
		g4 = hd
		goto aN
	}
	he = bv
	hf = bw
aM:
	hg = 0
	if lE&1 == hg {
		hh = hg
		goto aP
	}
	lL = Fn9463(m, he, hf, 8)
	a = m.M
	hh = i(u(lL) >> 31)
aP:
	ah = hh
l:
	if ah == 0 {
		f = g
		goto a
	}
	mP = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(mP, j(32))
	return 1
ac:
	c = l0 + 4
	e = l0 + 8
	c0 = l1 + -4
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j4 = Fn16414(m, l2, j2, j3)
	a = m.M
	j5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j6 = *I(p.Add(a, u(c)))
	f7 = Fn16414(m, l2, j5, j6)
	a = m.M
	if j4 != 0 {
		goto aQ
	}
	if f7 == 0 {
		goto d
	}
	j7 = *I(p.Add(a, u(c)))
	j8 = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = j8
	*I(p.Add(a, u(e))) = j7
	j9 = *I(p.Add(a, u(c)))
	ka = *I(p.Add(a, u(l0)))
	kb = Fn16414(m, l2, j9, ka)
	a = m.M
	if kb == 0 {
		goto d
	}
	kc = *I(p.Add(a, u(l0)))
	kd = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = kd
	*I(p.Add(a, u(c))) = kc
d:
	kk = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	kl = *I(p.Add(a, u(e)))
	km = Fn16414(m, l2, kk, kl)
	a = m.M
	if km == 0 {
		goto u
	}
	kn = *I(p.Add(a, u(e)))
	ko = *I(p.Add(a, u(c0)))
	*I(p.Add(a, u(e))) = ko
	*I(p.Add(a, u(c0))) = kn
	kp = *I(p.Add(a, u(e)))
	kq = *I(p.Add(a, u(c)))
	kr = Fn16414(m, l2, kp, kq)
	a = m.M
	if kr == 0 {
		goto u
	}
	ks = *I(p.Add(a, u(c)))
	kt = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = kt
	*I(p.Add(a, u(e))) = ks
	ku = *I(p.Add(a, u(c)))
	kv = *I(p.Add(a, u(l0)))
	kw = Fn16414(m, l2, ku, kv)
	a = m.M
	if kw == 0 {
		goto u
	}
	kx = *I(p.Add(a, u(l0)))
	ky = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = ky
	*I(p.Add(a, u(c))) = kx
u:
	return 1
ab:
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	jk = *I(p.Add(a, u(l0)))
	e1 = 4
	e2 = jk + e1
	e3 = jj + e1
	jl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	ew = *J(p.Add(a, u(l2)))
	if v(ew) < 4294967296 {
		fe = e3
		ff = e2
		goto aR
	}
	k = base.I32_wrap_i64(ew) + 16
	av = e3
	aw = e2
	e4 = base.I32_wrap_i64(j(v(ew)>>32)) * 20
aS:
	jm = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+2)), 0, 1))))
	if jm != 1 {
		ay = av
		az = aw
		goto M
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if ct != e5 {
		goto aT
	}
	ax = 1
	cu = aw + ax
	cv = av + ax
	if u(ax) < u((ct+ax)&255) {
		ay = cv
		az = cu
		goto M
	}
	jn = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+1)), 0, 1))))
	if jn != 0 {
		aB = cv
		aC = cu
		goto N
	}
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	aB = cv + e6
	aC = cu + e6
N:
	fd = e4 + -20
	if fd != 0 {
		k = k + 20
		av = aB
		aw = aC
		e4 = fd
		goto aS
	}
	fe = aB
	ff = aC
aR:
	fg = 0
	if jl&1 == fg {
		fh = fg
		goto aU
	}
	js = Fn9463(m, fe, ff, 8)
	a = m.M
	fh = i(u(js) >> 31)
aU:
	ab = fh
m:
	l = l1 + -4
	jt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ju = *I(p.Add(a, v(u(l0))+4))
	fi = 4
	fj = ju + fi
	fk = jt + fi
	jv = i(*B(p.Add(a, v(u(l2))+8)))
	ex = *J(p.Add(a, u(l2)))
	if v(ex) < 4294967296 {
		fv = fk
		fw = fj
		goto aV
	}
	n = base.I32_wrap_i64(ex) + 16
	aD = fk
	aE = fj
	fl = base.I32_wrap_i64(j(v(ex)>>32)) * 20
aW:
	jw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 1))))
	if jw != 1 {
		aG = aD
		aH = aE
		goto O
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	fm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if cB != fm {
		goto aX
	}
	aF = 1
	cC = aE + aF
	cD = aD + aF
	if u(aF) < u((cB+aF)&255) {
		aG = cD
		aH = cC
		goto O
	}
	jx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1)), 0, 1))))
	if jx != 0 {
		aJ = cD
		aK = cC
		goto P
	}
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	aJ = cD + fn
	aK = cC + fn
P:
	fu = fl + -20
	if fu != 0 {
		n = n + 20
		aD = aJ
		aE = aK
		fl = fu
		goto aW
	}
	fv = aJ
	fw = aK
aV:
	fx = 0
	if jv&1 == fx {
		fy = fx
		goto aY
	}
	jC = Fn9463(m, fv, fw, 8)
	a = m.M
	fy = i(u(jC) >> 31)
aY:
	K = fy
n:
	if ab != 0 {
		goto aZ
	}
	if K == 0 {
		f = g
		goto a
	}
	jD = *I(p.Add(a, v(u(l0))+4))
	jE = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(l0))+4)) = jE
	*I(p.Add(a, u(l))) = jD
	jF = *I(p.Add(a, v(u(l0))+4))
	jG = *I(p.Add(a, u(l0)))
	fz = 4
	fA = jG + fz
	fB = jF + fz
	jH = i(*B(p.Add(a, v(u(l2))+8)))
	ey = *J(p.Add(a, u(l2)))
	if v(ey) < 4294967296 {
		fM = fB
		fN = fA
		goto a0
	}
	o = base.I32_wrap_i64(ey) + 16
	aL = fB
	aM = fA
	fC = base.I32_wrap_i64(j(v(ey)>>32)) * 20
a1:
	jI = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))))
	if jI != 1 {
		aO = aL
		aP = aM
		goto Q
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	fD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if cJ != fD {
		goto a2
	}
	aN = 1
	cK = aM + aN
	cL = aL + aN
	if u(aN) < u((cJ+aN)&255) {
		aO = cL
		aP = cK
		goto Q
	}
	jJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+1)), 0, 1))))
	if jJ != 0 {
		aR = cL
		aS = cK
		goto R
	}
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	aR = cL + fE
	aS = cK + fE
R:
	fL = fC + -20
	if fL != 0 {
		o = o + 20
		aL = aR
		aM = aS
		fC = fL
		goto a1
	}
	fM = aR
	fN = aS
a0:
	fO = 0
	if jH&1 == fO {
		fP = fO
		goto a3
	}
	jO = Fn9463(m, fM, fN, 8)
	a = m.M
	fP = i(u(jO) >> 31)
a3:
	ac = fP
o:
	if ac == 0 {
		f = g
		goto a
	}
	mO = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(mO, j(32))
	return 1
aa:
	ck = l1 + -4
	i7 = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	eK = 4
	eL = i8 + eK
	eM = i7 + eK
	i9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	ev = *J(p.Add(a, u(l2)))
	if v(ev) < 4294967296 {
		eX = eM
		eY = eL
		goto a4
	}
	h = base.I32_wrap_i64(ev) + 16
	an = eM
	ao = eL
	eN = base.I32_wrap_i64(j(v(ev)>>32)) * 20
a5:
	ja = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+2)), 0, 1))))
	if ja != 1 {
		aq = an
		ar = ao
		goto S
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if cl != eO {
		goto a6
	}
	ap = 1
	cm = ao + ap
	cn = an + ap
	if u(ap) < u((cl+ap)&255) {
		aq = cn
		ar = cm
		goto S
	}
	jb = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+1)), 0, 1))))
	if jb != 0 {
		at = cn
		au = cm
		goto T
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	at = cn + eP
	au = cm + eP
T:
	eW = eN + -20
	if eW != 0 {
		h = h + 20
		an = at
		ao = au
		eN = eW
		goto a5
	}
	eX = at
	eY = au
a4:
	eZ = 0
	if i9&1 == eZ {
		e0 = eZ
		goto a7
	}
	jg = Fn9463(m, eX, eY, 8)
	a = m.M
	e0 = i(u(jg) >> 31)
a7:
	aa = e0
p:
	if aa == 0 {
		f = g
		goto a
	}
	jh = *I(p.Add(a, u(l0)))
	ji = *I(p.Add(a, u(ck)))
	*I(p.Add(a, u(l0))) = ji
	*I(p.Add(a, u(ck))) = jh
	return 1
a8:
	at = cr + F
	au = cs + F
	goto T
a6:
	aa = base.B2i32(u(cl) < u(eO))
	goto p
S:
	eQ = 1
	jc = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+eQ)), 0, 1))))
	if jc != eQ {
		goto a9
	}
	jd = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	eR = -4
	co = jd + eR
	je = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cp = je + eR
	if u(co) < u(cp) {
		goto ba
	}
	eS = cp
bb:
	eT = 4
	cr = aq + eT
	cs = ar + eT
	F = cp
	as = co
	eU = eS
bc:
	eV = Fn9463(m, cr, cs, eU)
	a = m.M
	if eV == 0 {
		goto bd
	}
	aa = i(u(eV) >> 31)
	goto p
a9:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	cr = aq
	cs = ar
	F = cq
	as = cq
	eU = cq
	goto bc
ba:
	eS = co
	goto bb
bd:
	if F == as {
		goto a8
	}
	jf = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if jf == 1 {
		aa = base.B2i32(u(as) < u(F))
		goto p
	}
	aa = base.B2i32(u(F) < u(as))
	goto p
be:
	aB = cz + G
	aC = cA + G
	goto N
aT:
	ab = base.B2i32(u(ct) < u(e5))
	goto m
M:
	e7 = 1
	jo = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+e7)), 0, 1))))
	if jo != e7 {
		goto bf
	}
	jp = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	e8 = -4
	cw = jp + e8
	jq = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	cx = jq + e8
	if u(cw) < u(cx) {
		goto bg
	}
	e9 = cx
bh:
	fa = 4
	cz = ay + fa
	cA = az + fa
	G = cx
	aA = cw
	fb = e9
bi:
	fc = Fn9463(m, cz, cA, fb)
	a = m.M
	if fc == 0 {
		goto bj
	}
	ab = i(u(fc) >> 31)
	goto m
bf:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	cz = ay
	cA = az
	G = cy
	aA = cy
	fb = cy
	goto bi
bg:
	e9 = cw
	goto bh
bj:
	if G == aA {
		goto be
	}
	jr = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if jr == 1 {
		ab = base.B2i32(u(aA) < u(G))
		goto m
	}
	ab = base.B2i32(u(G) < u(aA))
	goto m
bk:
	aJ = cH + H
	aK = cI + H
	goto P
aX:
	K = base.B2i32(u(cB) < u(fm))
	goto n
O:
	fo = 1
	jy = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+fo)), 0, 1))))
	if jy != fo {
		goto bl
	}
	jz = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	fp = -4
	cE = jz + fp
	jA = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	cF = jA + fp
	if u(cE) < u(cF) {
		goto bm
	}
	fq = cF
bn:
	fr = 4
	cH = aG + fr
	cI = aH + fr
	H = cF
	aI = cE
	fs = fq
bo:
	ft = Fn9463(m, cH, cI, fs)
	a = m.M
	if ft == 0 {
		goto bp
	}
	K = i(u(ft) >> 31)
	goto n
bl:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	cH = aG
	cI = aH
	H = cG
	aI = cG
	fs = cG
	goto bo
bm:
	fq = cE
	goto bn
bp:
	if H == aI {
		goto bk
	}
	jB = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if jB == 1 {
		K = base.B2i32(u(aI) < u(H))
		goto n
	}
	K = base.B2i32(u(H) < u(aI))
	goto n
aZ:
	cR = *I(p.Add(a, u(l0)))
	if K == 0 {
		goto bq
	}
	jP = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l0))) = jP
	*I(p.Add(a, u(l))) = cR
	return 1
br:
	aR = cP + L
	aS = cQ + L
	goto R
a2:
	ac = base.B2i32(u(cJ) < u(fD))
	goto o
Q:
	fF = 1
	jK = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+fF)), 0, 1))))
	if jK != fF {
		goto bs
	}
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	fG = -4
	cM = jL + fG
	jM = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cN = jM + fG
	if u(cM) < u(cN) {
		goto bt
	}
	fH = cN
bu:
	fI = 4
	cP = aO + fI
	cQ = aP + fI
	L = cN
	aQ = cM
	fJ = fH
bv:
	fK = Fn9463(m, cP, cQ, fJ)
	a = m.M
	if fK == 0 {
		goto bw
	}
	ac = i(u(fK) >> 31)
	goto o
bs:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	cP = aO
	cQ = aP
	L = cO
	aQ = cO
	fJ = cO
	goto bv
bt:
	fH = cM
	goto bu
bw:
	if L == aQ {
		goto br
	}
	jN = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if jN == 1 {
		ac = base.B2i32(u(aQ) < u(L))
		goto o
	}
	ac = base.B2i32(u(L) < u(aQ))
	goto o
bq:
	jQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = cR
	*I(p.Add(a, u(l0))) = jQ
	jR = *I(p.Add(a, u(l)))
	fQ = 4
	fR = cR + fQ
	fS = jR + fQ
	jS = i(*B(p.Add(a, v(u(l2))+8)))
	ez = *J(p.Add(a, u(l2)))
	if v(ez) < 4294967296 {
		f3 = fS
		f4 = fR
		goto bx
	}
	q = base.I32_wrap_i64(ez) + 16
	aT = fS
	aU = fR
	fT = base.I32_wrap_i64(j(v(ez)>>32)) * 20
by:
	jT = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+2)), 0, 1))))
	if jT != 1 {
		aW = aT
		aX = aU
		goto U
	}
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	fU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if cS != fU {
		goto bz
	}
	aV = 1
	cT = aU + aV
	cU = aT + aV
	if u(aV) < u((cS+aV)&255) {
		aW = cU
		aX = cT
		goto U
	}
	jU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+1)), 0, 1))))
	if jU != 0 {
		aZ = cU
		a0 = cT
		goto V
	}
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	aZ = cU + fV
	a0 = cT + fV
V:
	f2 = fT + -20
	if f2 != 0 {
		q = q + 20
		aT = aZ
		aU = a0
		fT = f2
		goto by
	}
	f3 = aZ
	f4 = a0
bx:
	f5 = 0
	if jS&1 == f5 {
		f6 = f5
		goto bA
	}
	jZ = Fn9463(m, f3, f4, 8)
	a = m.M
	f6 = i(u(jZ) >> 31)
bA:
	ad = f6
q:
	if ad == 0 {
		f = g
		goto a
	}
	j0 = *I(p.Add(a, v(u(l0))+4))
	j1 = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(l0))+4)) = j1
	*I(p.Add(a, u(l))) = j0
	return 1
bB:
	aZ = cY + N
	a0 = cZ + N
	goto V
bz:
	ad = base.B2i32(u(cS) < u(fU))
	goto q
U:
	fW = 1
	jV = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+fW)), 0, 1))))
	if jV != fW {
		goto bC
	}
	jW = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	fX = -4
	cV = jW + fX
	jX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cW = jX + fX
	if u(cV) < u(cW) {
		goto bD
	}
	fY = cW
bE:
	fZ = 4
	cY = aW + fZ
	cZ = aX + fZ
	N = cW
	aY = cV
	f0 = fY
bF:
	f1 = Fn9463(m, cY, cZ, f0)
	a = m.M
	if f1 == 0 {
		goto bG
	}
	ad = i(u(f1) >> 31)
	goto q
bC:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	cY = aW
	cZ = aX
	N = cX
	aY = cX
	f0 = cX
	goto bF
bD:
	fY = cV
	goto bE
bG:
	if N == aY {
		goto bB
	}
	jY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if jY == 1 {
		ad = base.B2i32(u(aY) < u(N))
		goto q
	}
	ad = base.B2i32(u(N) < u(aY))
	goto q
aQ:
	c1 = *I(p.Add(a, u(l0)))
	if f7 != 0 {
		ke = *I(p.Add(a, u(e)))
		*I(p.Add(a, u(l0))) = ke
		*I(p.Add(a, u(e))) = c1
		goto d
	}
	kf = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = kf
	*I(p.Add(a, u(c))) = c1
	kg = *I(p.Add(a, u(e)))
	kh = Fn16414(m, l2, kg, c1)
	a = m.M
	if kh == 0 {
		goto d
	}
	ki = *I(p.Add(a, u(c)))
	kj = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = kj
	*I(p.Add(a, u(e))) = ki
	goto d
az:
	c2 = *I(p.Add(a, u(l0)))
	if f8 != 0 {
		kL = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = kL
		*I(p.Add(a, u(d))) = c2
		goto c
	}
	kM = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l0))) = kM
	*I(p.Add(a, u(b))) = c2
	kN = *I(p.Add(a, u(d)))
	kO = Fn16414(m, l2, kN, c2)
	a = m.M
	if kO == 0 {
		goto c
	}
	kP = *I(p.Add(a, u(b)))
	kQ = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = kQ
	*I(p.Add(a, u(d))) = kP
	goto c
bH:
	a7 = da + O
	a8 = db + O
	goto F
aC:
	ae = base.B2i32(u(c4) < u(gd))
	goto i
E:
	gf = 1
	lb = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+gf)), 0, 1))))
	if lb != gf {
		goto bI
	}
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	gg = -4
	c7 = lc + gg
	ld = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	c8 = ld + gg
	if u(c7) < u(c8) {
		goto bJ
	}
	gh = c8
bK:
	gi = 4
	da = a4 + gi
	db = a5 + gi
	O = c8
	a6 = c7
	gj = gh
bL:
	gk = Fn9463(m, da, db, gj)
	a = m.M
	if gk == 0 {
		goto bM
	}
	ae = i(u(gk) >> 31)
	goto i
bI:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	da = a4
	db = a5
	O = c9
	a6 = c9
	gj = c9
	goto bL
bJ:
	gh = c7
	goto bK
bM:
	if O == a6 {
		goto bH
	}
	le = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if le == 1 {
		ae = base.B2i32(u(a6) < u(O))
		goto i
	}
	ae = base.B2i32(u(O) < u(a6))
	goto i
bN:
	bf = di + P
	bg = dj + P
	goto H
aG:
	af = base.B2i32(u(dc) < u(gv))
	goto j
G:
	gx = 1
	ln = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+gx)), 0, 1))))
	if ln != gx {
		goto bO
	}
	lo = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	gy = -4
	df = lo + gy
	lp = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	dg = lp + gy
	if u(df) < u(dg) {
		goto bP
	}
	gz = dg
bQ:
	gA = 4
	di = bc + gA
	dj = bd + gA
	P = dg
	be = df
	gB = gz
bR:
	gC = Fn9463(m, di, dj, gB)
	a = m.M
	if gC == 0 {
		goto bS
	}
	af = i(u(gC) >> 31)
	goto j
bO:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	di = bc
	dj = bd
	P = dh
	be = dh
	gB = dh
	goto bR
bP:
	gz = df
	goto bQ
bS:
	if P == be {
		goto bN
	}
	lq = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if lq == 1 {
		af = base.B2i32(u(be) < u(P))
		goto j
	}
	af = base.B2i32(u(P) < u(be))
	goto j
bT:
	bn = dq + Q
	bo = dr + Q
	goto J
aK:
	ag = base.B2i32(u(dk) < u(gN))
	goto k
I:
	gP = 1
	lx = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+gP)), 0, 1))))
	if lx != gP {
		goto bU
	}
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	gQ = -4
	dn = ly + gQ
	lz = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	do = lz + gQ
	if u(dn) < u(do) {
		goto bV
	}
	gR = do
bW:
	gS = 4
	dq = bk + gS
	dr = bl + gS
	Q = do
	bm = dn
	gT = gR
bX:
	gU = Fn9463(m, dq, dr, gT)
	a = m.M
	if gU == 0 {
		goto bY
	}
	ag = i(u(gU) >> 31)
	goto k
bU:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	dq = bk
	dr = bl
	Q = dp
	bm = dp
	gT = dp
	goto bX
bV:
	gR = dn
	goto bW
bY:
	if Q == bm {
		goto bT
	}
	lA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if lA == 1 {
		ag = base.B2i32(u(bm) < u(Q))
		goto k
	}
	ag = base.B2i32(u(Q) < u(bm))
	goto k
bZ:
	bv = dy + R
	bw = dz + R
	goto L
aO:
	ah = base.B2i32(u(ds) < u(g5))
	goto l
K:
	g7 = 1
	lH = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+g7)), 0, 1))))
	if lH != g7 {
		goto b0
	}
	lI = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	g8 = -4
	dv = lI + g8
	lJ = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	dw = lJ + g8
	if u(dv) < u(dw) {
		goto b1
	}
	g9 = dw
b2:
	ha = 4
	dy = bs + ha
	dz = bt + ha
	R = dw
	bu = dv
	hb = g9
b3:
	hc = Fn9463(m, dy, dz, hb)
	a = m.M
	if hc == 0 {
		goto b4
	}
	ah = i(u(hc) >> 31)
	goto l
b0:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	dy = bs
	dz = bt
	R = dx
	bu = dx
	hb = dx
	goto b3
b1:
	g9 = dv
	goto b2
b4:
	if R == bu {
		goto bZ
	}
	lK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if lK == 1 {
		ah = base.B2i32(u(bu) < u(R))
		goto l
	}
	ah = base.B2i32(u(R) < u(bu))
	goto l
b5:
	bD = dG + S
	bE = dH + S
	goto w
ag:
	ai = base.B2i32(u(dA) < u(hm))
	goto e
v:
	ho = 1
	lR = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+ho)), 0, 1))))
	if lR != ho {
		goto b6
	}
	lS = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	hp = -4
	dD = lS + hp
	lT = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	dE = lT + hp
	if u(dD) < u(dE) {
		goto b7
	}
	hq = dE
b8:
	hr = 4
	dG = bA + hr
	dH = bB + hr
	S = dE
	bC = dD
	hs = hq
b9:
	ht = Fn9463(m, dG, dH, hs)
	a = m.M
	if ht == 0 {
		goto ca
	}
	ai = i(u(ht) >> 31)
	goto e
b6:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	dG = bA
	dH = bB
	S = dF
	bC = dF
	hs = dF
	goto b9
b7:
	hq = dD
	goto b8
ca:
	if S == bC {
		goto b5
	}
	lU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if lU == 1 {
		ai = base.B2i32(u(bC) < u(S))
		goto e
	}
	ai = base.B2i32(u(S) < u(bC))
	goto e
cb:
	bL = dO + T
	bM = dP + T
	goto y
ak:
	U = base.B2i32(u(dI) < u(hD))
	goto f
x:
	hF = 1
	l4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+hF)), 0, 1))))
	if l4 != hF {
		goto cc
	}
	l5 = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	hG = -4
	dL = l5 + hG
	l6 = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	dM = l6 + hG
	if u(dL) < u(dM) {
		goto cd
	}
	hH = dM
ce:
	hI = 4
	dO = bI + hI
	dP = bJ + hI
	T = dM
	bK = dL
	hJ = hH
cf:
	hK = Fn9463(m, dO, dP, hJ)
	a = m.M
	if hK == 0 {
		goto cg
	}
	U = i(u(hK) >> 31)
	goto f
cc:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	dO = bI
	dP = bJ
	T = dN
	bK = dN
	hJ = dN
	goto cf
cd:
	hH = dL
	goto ce
cg:
	if T == bK {
		goto cb
	}
	l7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if l7 == 1 {
		U = base.B2i32(u(bK) < u(T))
		goto f
	}
	U = base.B2i32(u(T) < u(bK))
	goto f
am:
	dY = *I(p.Add(a, u(l0)))
	if U == 0 {
		goto ch
	}
	mj = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = dY
	*I(p.Add(a, u(l0))) = mj
	goto b
ci:
	bT = dW + V
	bU = dX + V
	goto A
ap:
	aj = base.B2i32(u(dQ) < u(hV))
	goto g
z:
	hX = 1
	me = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+hX)), 0, 1))))
	if me != hX {
		goto cj
	}
	mf = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	hY = -4
	dT = mf + hY
	mg = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	dU = mg + hY
	if u(dT) < u(dU) {
		goto ck
	}
	hZ = dU
cl:
	h0 = 4
	dW = bQ + h0
	dX = bR + h0
	V = dU
	bS = dT
	h1 = hZ
cm:
	h2 = Fn9463(m, dW, dX, h1)
	a = m.M
	if h2 == 0 {
		goto cn
	}
	aj = i(u(h2) >> 31)
	goto g
cj:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(A+-12)), 0, 4)))
	dW = bQ
	dX = bR
	V = dV
	bS = dV
	h1 = dV
	goto cm
ck:
	hZ = dT
	goto cl
cn:
	if V == bS {
		goto ci
	}
	mh = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if mh == 1 {
		aj = base.B2i32(u(bS) < u(V))
		goto g
	}
	aj = base.B2i32(u(V) < u(bS))
	goto g
ch:
	mk = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = dY
	*I(p.Add(a, u(l0))) = mk
	ml = *I(p.Add(a, v(u(l0))+8))
	h8 = 4
	h9 = dY + h8
	ia = ml + h8
	mm = i(*B(p.Add(a, v(u(l2))+8)))
	eH = *J(p.Add(a, u(l2)))
	if v(eH) < 4294967296 {
		im = ia
		in = h9
		goto co
	}
	C = base.I32_wrap_i64(eH) + 16
	bV = ia
	bW = h9
	ib = base.I32_wrap_i64(j(v(eH)>>32)) * 20
cp:
	mn = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+2)), 0, 1))))
	if mn != 1 {
		bY = bV
		bZ = bW
		goto W
	}
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	ic = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))))
	if dZ != ic {
		goto cq
	}
	bX = 1
	d0 = bW + bX
	d1 = bV + bX
	if u(bX) < u((dZ+bX)&255) {
		bY = d1
		bZ = d0
		goto W
	}
	mo = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+1)), 0, 1))))
	if mo != 0 {
		b1 = d1
		b2 = d0
		goto X
	}
	id = *I(p.Add(a, base.MemoryEA(m, v(u(C+-12)), 0, 4)))
	b1 = d1 + id
	b2 = d0 + id
X:
	il = ib + -20
	if il != 0 {
		C = C + 20
		bV = b1
		bW = b2
		ib = il
		goto cp
	}
	im = b1
	in = b2
co:
	io = 0
	if mm&1 == io {
		ip = io
		goto cr
	}
	mt = Fn9463(m, im, in, 8)
	a = m.M
	ip = i(u(mt) >> 31)
cr:
	ak = ip
r:
	if ak == 0 {
		goto b
	}
	mR = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(mR, j(32))
	goto b
cs:
	b1 = d5 + W
	b2 = d6 + W
	goto X
cq:
	ak = base.B2i32(u(dZ) < u(ic))
	goto r
W:
	ie = 1
	mp = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+ie)), 0, 1))))
	if mp != ie {
		goto ct
	}
	mq = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	ig = -4
	d2 = mq + ig
	mr = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	d3 = mr + ig
	if u(d2) < u(d3) {
		goto cu
	}
	ih = d3
cv:
	ii = 4
	d5 = bY + ii
	d6 = bZ + ii
	W = d3
	b0 = d2
	ij = ih
cw:
	ik = Fn9463(m, d5, d6, ij)
	a = m.M
	if ik == 0 {
		goto cx
	}
	ak = i(u(ik) >> 31)
	goto r
ct:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-12)), 0, 4)))
	d5 = bY
	d6 = bZ
	W = d4
	b0 = d4
	ij = d4
	goto cw
cu:
	ih = d2
	goto cv
cx:
	if W == b0 {
		goto cs
	}
	ms = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if ms == 1 {
		ak = base.B2i32(u(b0) < u(W))
		goto r
	}
	ak = base.B2i32(u(W) < u(b0))
	goto r
cy:
	f = 1
	goto a
D:
	i5 = 4
	i6 = X + i5
	if i6 != l1 {
		d7 = X
		d8 = i6
		ea = d9 + i5
		ec = i4
		is = d7
		X = d8
		d9 = ea
		eb = ec
		goto ar
	}
	goto cy
cz:
	b9 = ej + Y
	ca = ek + Y
	goto C
au:
	al = base.B2i32(u(ed) < u(ix))
	goto h
B:
	iz = 1
	mz = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+iz)), 0, 1))))
	if mz != iz {
		goto cA
	}
	mA = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	iA = -4
	eg = mA + iA
	mB = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	eh = mB + iA
	if u(eg) < u(eh) {
		goto cB
	}
	iB = eh
cC:
	iC = 4
	ej = b6 + iC
	ek = b7 + iC
	Y = eh
	b8 = eg
	iD = iB
cD:
	iE = Fn9463(m, ej, ek, iD)
	a = m.M
	if iE == 0 {
		goto cE
	}
	al = i(u(iE) >> 31)
	goto h
cA:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	ej = b6
	ek = b7
	Y = ei
	b8 = ei
	iD = ei
	goto cD
cB:
	iB = eg
	goto cC
cE:
	if Y == b8 {
		goto cz
	}
	mC = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if mC == 1 {
		al = base.B2i32(u(b8) < u(Y))
		goto h
	}
	al = base.B2i32(u(Y) < u(b8))
	goto h
cF:
	i2 = l0 + iL + 12
	goto ay
ax:
	iL = cb + -4
	em = 4
	mF = *I(p.Add(a, base.MemoryEA(m, v(u(el+em)), 0, 4)))
	iM = mF + em
	iN = iK + em
	mG = i(*B(p.Add(a, v(u(l2))+8)))
	eJ = *J(p.Add(a, u(l2)))
	if v(eJ) < 4294967296 {
		iY = iN
		iZ = iM
		goto cG
	}
	E = base.I32_wrap_i64(eJ) + 16
	cc = iN
	cd = iM
	iO = base.I32_wrap_i64(j(v(eJ)>>32)) * 20
cH:
	mH = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+2)), 0, 1))))
	if mH != 1 {
		cf = cc
		cg = cd
		goto Y
	}
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	iP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 1))))
	if en != iP {
		goto cI
	}
	ce = 1
	eo = cd + ce
	ep = cc + ce
	if u(ce) < u((en+ce)&255) {
		cf = ep
		cg = eo
		goto Y
	}
	mI = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+1)), 0, 1))))
	if mI != 0 {
		ci = ep
		cj = eo
		goto Z
	}
	iQ = *I(p.Add(a, base.MemoryEA(m, v(u(E+-12)), 0, 4)))
	ci = ep + iQ
	cj = eo + iQ
Z:
	iX = iO + -20
	if iX != 0 {
		E = E + 20
		cc = ci
		cd = cj
		iO = iX
		goto cH
	}
	iY = ci
	iZ = cj
cG:
	i0 = 0
	if mG&1 == i0 {
		i1 = i0
		goto cJ
	}
	mN = Fn9463(m, iY, iZ, 8)
	a = m.M
	i1 = i(u(mN) >> 31)
cJ:
	am = i1
s:
	if am != 0 {
		cb = iL
		goto aw
	}
	goto cF
cK:
	ci = et + Z
	cj = eu + Z
	goto Z
cI:
	am = base.B2i32(u(en) < u(iP))
	goto s
Y:
	iR = 1
	mJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+iR)), 0, 1))))
	if mJ != iR {
		goto cL
	}
	mK = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	iS = -4
	eq = mK + iS
	mL = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	er = mL + iS
	if u(eq) < u(er) {
		goto cM
	}
	iT = er
cN:
	iU = 4
	et = cf + iU
	eu = cg + iU
	Z = er
	ch = eq
	iV = iT
cO:
	iW = Fn9463(m, et, eu, iV)
	a = m.M
	if iW == 0 {
		goto cP
	}
	am = i(u(iW) >> 31)
	goto s
cL:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(E+-12)), 0, 4)))
	et = cf
	eu = cg
	Z = es
	ch = es
	iV = es
	goto cO
cM:
	iT = eq
	goto cN
cP:
	if Z == ch {
		goto cK
	}
	mM = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if mM == 1 {
		am = base.B2i32(u(ch) < u(Z))
		goto s
	}
	am = base.B2i32(u(Z) < u(ch))
	goto s
}
func Fn16448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ao, y, z, aA, aB, aC, aD, aE, aF, aG, aH, aI, cW, cX, A i
	var cY, cZ, C, D, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, c0, c1, E i
	var h, F, G, aS, aT, aU, aV, aW, aX, aY, aZ, a0, c2, c3, o, c4 i
	var c5, H, K, a1, a2, a3, a4, a5, a6, a7, a8, a9, c6, c7, L, l i
	var c8, c9, N, ba, bb, bc, bd, be, bf, bg, bh, bi, da, db, O, dc i
	var dd, c, e, ap, de, df, dg, dh, di, bj, dj, dk, dl, dm, dn, do i
	var dp, aq, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD i
	var dE, dF, dG, dH, dI, dJ, dK, b, d, k, dL, dM, dN, dO, dP, bk i
	var dQ, dR, dS, dT, dU, dV, dW, ar, dX, dY, dZ, d0, d1, d2, d3, d4 i
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, as, P, Q i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, ei, ej, R, ek, el, S, T i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, em, en, U, eo, q, V, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, ep, eq, W, r, er, X, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, es, et, Y, Z, aa, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, eu, ev, ab, ac, ad, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, ew, ex, s, t, ey, ae, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, ez, eA, af, n, eB, eC, ag, cm, cn, co, cp, cq, cr, cs i
	var ct, cu, eD, eE, ah, cv, cw, cx, at, w, au, av, aw, ax, ay, ai i
	var aj, cy, cz, cA, cB, cC, cD, cE, cF, cG, eF, eG, ak, x, an, az i
	var eH, cH, al, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, eI, eJ, am, cR i
	var cS, cT, cU, cV, f i
	var eK, eL, eM, eN j
	g = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		f = g
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if bV == bW {
		goto A
	}
	ab = base.B2i32(u(bV) < u(bW))
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if b4 == b5 {
		goto B
	}
	s = base.B2i32(u(b4) < u(b5))
f:
	if ab != 0 {
		goto C
	}
	if s == 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	ey = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = ey
	*I(p.Add(a, v(u(l0))+4)) = t
	ae = *I(p.Add(a, u(l0)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if cd == ce {
		goto D
	}
	af = base.B2i32(u(cd) < u(ce))
g:
	if af == 0 {
		goto b
	}
	eM = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(eM, j(32))
b:
	cv = l0 + 12
	if cv == l1 {
		f = g
		goto a
	}
	cw = 0
	at = l0 + 8
	au = cv
	aw = cw
	ay = cw
	cx = at
	w = au
	av = aw
	ax = ay
E:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if cy == cz {
		goto F
	}
	ak = base.B2i32(u(cy) < u(cz))
h:
	if ak == 0 {
		cT = ax
		goto v
	}
	x = *I(p.Add(a, u(w)))
	an = av
G:
	az = l0 + an
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(az+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az+12)), 0, 4))) = eH
	if an != -8 {
		goto H
	}
	cR = l0
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4))) = x
	cS = ax + 1
	if cS != 8 {
		cT = cS
		goto v
	}
	return base.B2i32(w+4 == l1)
a:
	return f
z:
	b = l0 + 4
	d = l0 + 8
	k = l0 + 12
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	dN = Fn16426(m, l2, dL, dM)
	a = m.M
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	dP = *I(p.Add(a, u(b)))
	bk = Fn16426(m, l2, dO, dP)
	a = m.M
	if dN != 0 {
		goto J
	}
	if bk == 0 {
		goto c
	}
	dQ = *I(p.Add(a, u(b)))
	dR = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = dR
	*I(p.Add(a, u(d))) = dQ
	dS = *I(p.Add(a, u(b)))
	dT = *I(p.Add(a, u(l0)))
	dU = Fn16426(m, l2, dS, dT)
	a = m.M
	if dU == 0 {
		goto c
	}
	dV = *I(p.Add(a, u(l0)))
	dW = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l0))) = dW
	*I(p.Add(a, u(b))) = dV
c:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d4 = *I(p.Add(a, u(d)))
	d5 = Fn16426(m, l2, d3, d4)
	a = m.M
	if d5 == 0 {
		goto t
	}
	d6 = *I(p.Add(a, u(d)))
	d7 = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(d))) = d7
	*I(p.Add(a, u(k))) = d6
	d8 = *I(p.Add(a, u(d)))
	d9 = *I(p.Add(a, u(b)))
	ea = Fn16426(m, l2, d8, d9)
	a = m.M
	if ea == 0 {
		goto t
	}
	eb = *I(p.Add(a, u(b)))
	ec = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = ec
	*I(p.Add(a, u(d))) = eb
	ed = *I(p.Add(a, u(b)))
	ee = *I(p.Add(a, u(l0)))
	ef = Fn16426(m, l2, ed, ee)
	a = m.M
	if ef == 0 {
		goto t
	}
	eg = *I(p.Add(a, u(l0)))
	eh = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l0))) = eh
	*I(p.Add(a, u(b))) = eg
t:
	as = l1 + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if bl == bm {
		goto K
	}
	R = base.B2i32(u(bl) < u(bm))
i:
	if R == 0 {
		f = g
		goto a
	}
	ek = *I(p.Add(a, u(k)))
	el = *I(p.Add(a, u(as)))
	*I(p.Add(a, u(k))) = el
	*I(p.Add(a, u(as))) = ek
	S = *I(p.Add(a, u(k)))
	T = *I(p.Add(a, u(d)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bu == bv {
		goto L
	}
	U = base.B2i32(u(bu) < u(bv))
j:
	if U == 0 {
		f = g
		goto a
	}
	eo = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(d))) = q
	*I(p.Add(a, u(k))) = eo
	V = *I(p.Add(a, u(b)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if bD == bE {
		goto M
	}
	W = base.B2i32(u(bD) < u(bE))
k:
	if W == 0 {
		f = g
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+8))
	er = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = er
	*I(p.Add(a, v(u(l0))+4)) = r
	X = *I(p.Add(a, u(l0)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if bM == bN {
		goto N
	}
	Y = base.B2i32(u(bM) < u(bN))
l:
	if Y == 0 {
		f = g
		goto a
	}
	eL = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(eL, j(32))
	return 1
y:
	c = l0 + 4
	e = l0 + 8
	ap = l1 + -4
	de = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	dg = Fn16426(m, l2, de, df)
	a = m.M
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	di = *I(p.Add(a, u(c)))
	bj = Fn16426(m, l2, dh, di)
	a = m.M
	if dg != 0 {
		goto O
	}
	if bj == 0 {
		goto d
	}
	dj = *I(p.Add(a, u(c)))
	dk = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = dk
	*I(p.Add(a, u(e))) = dj
	dl = *I(p.Add(a, u(c)))
	dm = *I(p.Add(a, u(l0)))
	dn = Fn16426(m, l2, dl, dm)
	a = m.M
	if dn == 0 {
		goto d
	}
	do = *I(p.Add(a, u(l0)))
	dp = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = dp
	*I(p.Add(a, u(c))) = do
d:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	dx = *I(p.Add(a, u(e)))
	dy = Fn16426(m, l2, dw, dx)
	a = m.M
	if dy == 0 {
		goto u
	}
	dz = *I(p.Add(a, u(e)))
	dA = *I(p.Add(a, u(ap)))
	*I(p.Add(a, u(e))) = dA
	*I(p.Add(a, u(ap))) = dz
	dB = *I(p.Add(a, u(e)))
	dC = *I(p.Add(a, u(c)))
	dD = Fn16426(m, l2, dB, dC)
	a = m.M
	if dD == 0 {
		goto u
	}
	dE = *I(p.Add(a, u(c)))
	dF = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = dF
	*I(p.Add(a, u(e))) = dE
	dG = *I(p.Add(a, u(c)))
	dH = *I(p.Add(a, u(l0)))
	dI = Fn16426(m, l2, dG, dH)
	a = m.M
	if dI == 0 {
		goto u
	}
	dJ = *I(p.Add(a, u(l0)))
	dK = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = dK
	*I(p.Add(a, u(c))) = dJ
u:
	return 1
x:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, u(l0)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aJ == aK {
		goto P
	}
	E = base.B2i32(u(aJ) < u(aK))
m:
	h = l1 + -4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, v(u(l0))+4))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aS == aT {
		goto Q
	}
	o = base.B2i32(u(aS) < u(aT))
n:
	if E != 0 {
		goto R
	}
	if o == 0 {
		f = g
		goto a
	}
	c4 = *I(p.Add(a, v(u(l0))+4))
	c5 = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(l0))+4)) = c5
	*I(p.Add(a, u(h))) = c4
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, u(l0)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if a1 == a2 {
		goto S
	}
	L = base.B2i32(u(a1) < u(a2))
o:
	if L == 0 {
		f = g
		goto a
	}
	eK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(eK, j(32))
	return 1
w:
	ao = l1 + -4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aA == aB {
		goto T
	}
	A = base.B2i32(u(aA) < u(aB))
p:
	if A == 0 {
		f = g
		goto a
	}
	cY = *I(p.Add(a, u(l0)))
	cZ = *I(p.Add(a, u(ao)))
	*I(p.Add(a, u(l0))) = cZ
	*I(p.Add(a, u(ao))) = cY
	return 1
T:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
	if aC != aD {
		A = base.B2i32(u(aC) < u(aD))
		goto p
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 2, 1))))
	if aE != aF {
		A = base.B2i32(u(aE) < u(aF))
		goto p
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 3, 1))))
	if aG != aH {
		A = base.B2i32(u(aG) < u(aH))
		goto p
	}
	aI = 4
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cX = Fn9463(m, y+aI, z+aI, cW+-4)
	a = m.M
	A = i(u(cX) >> 31)
	goto p
P:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	if aL != aM {
		E = base.B2i32(u(aL) < u(aM))
		goto m
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 1))))
	if aN != aO {
		E = base.B2i32(u(aN) < u(aO))
		goto m
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 3, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 3, 1))))
	if aP != aQ {
		E = base.B2i32(u(aP) < u(aQ))
		goto m
	}
	aR = 4
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c1 = Fn9463(m, C+aR, D+aR, c0+-4)
	a = m.M
	E = i(u(c1) >> 31)
	goto m
Q:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1, 1))))
	if aU != aV {
		o = base.B2i32(u(aU) < u(aV))
		goto n
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))))
	if aW != aX {
		o = base.B2i32(u(aW) < u(aX))
		goto n
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 3, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))))
	if aY != aZ {
		o = base.B2i32(u(aY) < u(aZ))
		goto n
	}
	a0 = 4
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c3 = Fn9463(m, F+a0, G+a0, c2+-4)
	a = m.M
	o = i(u(c3) >> 31)
	goto n
R:
	l = *I(p.Add(a, u(l0)))
	if o == 0 {
		goto U
	}
	c8 = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(l0))) = c8
	*I(p.Add(a, u(h))) = l
	return 1
S:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1, 1))))
	if a3 != a4 {
		L = base.B2i32(u(a3) < u(a4))
		goto o
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 2, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if a5 != a6 {
		L = base.B2i32(u(a5) < u(a6))
		goto o
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 3, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 3, 1))))
	if a7 != a8 {
		L = base.B2i32(u(a7) < u(a8))
		goto o
	}
	a9 = 4
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c7 = Fn9463(m, H+a9, K+a9, c6+-4)
	a = m.M
	L = i(u(c7) >> 31)
	goto o
U:
	c9 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = c9
	N = *I(p.Add(a, u(h)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ba == bb {
		goto V
	}
	O = base.B2i32(u(ba) < u(bb))
q:
	if O == 0 {
		f = g
		goto a
	}
	dc = *I(p.Add(a, v(u(l0))+4))
	dd = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(l0))+4)) = dd
	*I(p.Add(a, u(h))) = dc
	return 1
V:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if bc != bd {
		O = base.B2i32(u(bc) < u(bd))
		goto q
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 1))))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	if be != bf {
		O = base.B2i32(u(be) < u(bf))
		goto q
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 3, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	if bg != bh {
		O = base.B2i32(u(bg) < u(bh))
		goto q
	}
	bi = 4
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	db = Fn9463(m, N+bi, l+bi, da+-4)
	a = m.M
	O = i(u(db) >> 31)
	goto q
O:
	aq = *I(p.Add(a, u(l0)))
	if bj != 0 {
		dq = *I(p.Add(a, u(e)))
		*I(p.Add(a, u(l0))) = dq
		*I(p.Add(a, u(e))) = aq
		goto d
	}
	dr = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l0))) = dr
	*I(p.Add(a, u(c))) = aq
	ds = *I(p.Add(a, u(e)))
	dt = Fn16426(m, l2, ds, aq)
	a = m.M
	if dt == 0 {
		goto d
	}
	du = *I(p.Add(a, u(c)))
	dv = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(c))) = dv
	*I(p.Add(a, u(e))) = du
	goto d
J:
	ar = *I(p.Add(a, u(l0)))
	if bk != 0 {
		dX = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = dX
		*I(p.Add(a, u(d))) = ar
		goto c
	}
	dY = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(l0))) = dY
	*I(p.Add(a, u(b))) = ar
	dZ = *I(p.Add(a, u(d)))
	d0 = Fn16426(m, l2, dZ, ar)
	a = m.M
	if d0 == 0 {
		goto c
	}
	d1 = *I(p.Add(a, u(b)))
	d2 = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = d2
	*I(p.Add(a, u(d))) = d1
	goto c
K:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 1, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1, 1))))
	if bn != bo {
		R = base.B2i32(u(bn) < u(bo))
		goto i
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 2, 1))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 2, 1))))
	if bp != bq {
		R = base.B2i32(u(bp) < u(bq))
		goto i
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	if br != bs {
		R = base.B2i32(u(br) < u(bs))
		goto i
	}
	bt = 4
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ej = Fn9463(m, P+bt, Q+bt, ei+-4)
	a = m.M
	R = i(u(ej) >> 31)
	goto i
L:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 1, 1))))
	if bw != bx {
		U = base.B2i32(u(bw) < u(bx))
		goto j
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 2, 1))))
	if by != bz {
		U = base.B2i32(u(by) < u(bz))
		goto j
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 3, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 3, 1))))
	if bA != bB {
		U = base.B2i32(u(bA) < u(bB))
		goto j
	}
	bC = 4
	em = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	en = Fn9463(m, S+bC, T+bC, em+-4)
	a = m.M
	U = i(u(en) >> 31)
	goto j
M:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	if bF != bG {
		W = base.B2i32(u(bF) < u(bG))
		goto k
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	if bH != bI {
		W = base.B2i32(u(bH) < u(bI))
		goto k
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 3, 1))))
	if bJ != bK {
		W = base.B2i32(u(bJ) < u(bK))
		goto k
	}
	bL = 4
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	eq = Fn9463(m, q+bL, V+bL, ep+-4)
	a = m.M
	W = i(u(eq) >> 31)
	goto k
N:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	if bO != bP {
		Y = base.B2i32(u(bO) < u(bP))
		goto l
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 2, 1))))
	if bQ != bR {
		Y = base.B2i32(u(bQ) < u(bR))
		goto l
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 3, 1))))
	if bS != bT {
		Y = base.B2i32(u(bS) < u(bT))
		goto l
	}
	bU = 4
	es = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	et = Fn9463(m, r+bU, X+bU, es+-4)
	a = m.M
	Y = i(u(et) >> 31)
	goto l
A:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 1, 1))))
	if bX != bY {
		ab = base.B2i32(u(bX) < u(bY))
		goto e
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 2, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	if bZ != b0 {
		ab = base.B2i32(u(bZ) < u(b0))
		goto e
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 3, 1))))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 3, 1))))
	if b1 != b2 {
		ab = base.B2i32(u(b1) < u(b2))
		goto e
	}
	b3 = 4
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ev = Fn9463(m, Z+b3, aa+b3, eu+-4)
	a = m.M
	ab = i(u(ev) >> 31)
	goto e
B:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 1, 1))))
	if b6 != b7 {
		s = base.B2i32(u(b6) < u(b7))
		goto f
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 2, 1))))
	if b8 != b9 {
		s = base.B2i32(u(b8) < u(b9))
		goto f
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 3, 1))))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 3, 1))))
	if ca != cb {
		s = base.B2i32(u(ca) < u(cb))
		goto f
	}
	cc = 4
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ex = Fn9463(m, ac+cc, ad+cc, ew+-4)
	a = m.M
	s = i(u(ex) >> 31)
	goto f
C:
	n = *I(p.Add(a, u(l0)))
	if s == 0 {
		goto W
	}
	eB = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, u(l0))) = eB
	goto b
D:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 1, 1))))
	if cf != cg {
		af = base.B2i32(u(cf) < u(cg))
		goto g
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 2, 1))))
	if ch != ci {
		af = base.B2i32(u(ch) < u(ci))
		goto g
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 3, 1))))
	if cj != ck {
		af = base.B2i32(u(cj) < u(ck))
		goto g
	}
	cl = 4
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	eA = Fn9463(m, t+cl, ae+cl, ez+-4)
	a = m.M
	af = i(u(eA) >> 31)
	goto g
W:
	eC = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = n
	*I(p.Add(a, u(l0))) = eC
	ag = *I(p.Add(a, v(u(l0))+8))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cm == cn {
		goto X
	}
	ah = base.B2i32(u(cm) < u(cn))
r:
	if ah == 0 {
		goto b
	}
	eN = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(eN, j(32))
	goto b
X:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if co != cp {
		ah = base.B2i32(u(co) < u(cp))
		goto r
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 2, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if cq != cr {
		ah = base.B2i32(u(cq) < u(cr))
		goto r
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	if cs != ct {
		ah = base.B2i32(u(cs) < u(ct))
		goto r
	}
	cu = 4
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	eE = Fn9463(m, ag+cu, n+cu, eD+-4)
	a = m.M
	ah = i(u(eE) >> 31)
	goto r
Y:
	f = 1
	goto a
v:
	cU = 4
	cV = w + cU
	if cV != l1 {
		at = w
		au = cV
		aw = av + cU
		ay = cT
		cx = at
		w = au
		av = aw
		ax = ay
		goto E
	}
	goto Y
F:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 1, 1))))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1, 1))))
	if cA != cB {
		ak = base.B2i32(u(cA) < u(cB))
		goto h
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 2, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 2, 1))))
	if cC != cD {
		ak = base.B2i32(u(cC) < u(cD))
		goto h
	}
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 3, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 3, 1))))
	if cE != cF {
		ak = base.B2i32(u(cE) < u(cF))
		goto h
	}
	cG = 4
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	eG = Fn9463(m, ai+cG, aj+cG, eF+-4)
	a = m.M
	ak = i(u(eG) >> 31)
	goto h
Z:
	cR = l0 + cH + 12
	goto I
H:
	cH = an + -4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(az+4)), 0, 4)))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if cI == cJ {
		goto aa
	}
	am = base.B2i32(u(cI) < u(cJ))
s:
	if am != 0 {
		an = cH
		goto G
	}
	goto Z
aa:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 1, 1))))
	if cK != cL {
		am = base.B2i32(u(cK) < u(cL))
		goto s
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 2, 1))))
	if cM != cN {
		am = base.B2i32(u(cM) < u(cN))
		goto s
	}
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 3, 1))))
	if cO != cP {
		am = base.B2i32(u(cO) < u(cP))
		goto s
	}
	cQ = 4
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	eJ = Fn9463(m, x+cQ, al+cQ, eI+-4)
	a = m.M
	am = i(u(eJ) >> 31)
	goto s
}
func Fn16704(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var af, f, ag, G, c, d, ah, ai, aj, ak, al, am, an, g, ao, H i
	var ap, w, aq, K, ar, as, at, au, L, N, av, aw, ax, ay, az, aA i
	var aB, l, O, P, x, q, Q, aC, aD, aE, R, n, S, T, y, r i
	var U, aF, aG, aH, V, o, W, X, z, s, Y, aI, aJ, aK, Z, aL i
	var e, h, A, aM, aN, aO, C, D, aP, t, E, aa, ab, ac, ad, k i
	var aQ, aR, aS, aT, aU, aV, aW, aX, ae, aY, F, aZ, a0 j
	af = m.G0
	f = af - 32
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = l2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if ag != 0 {
		goto f
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	ah = i(*B(p.Add(a, v(u(l0))+108)))
	if ah != 1 {
		goto d
	}
	if G&1 != 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(l0))+284))
	if u(c) <= u(i(u(ai)>>3)) {
		goto d
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 664, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*I(p.Add(a, v(u(f))+16)) = al
	Fn52178(m, 3514, 0, f+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	k = 1
b:
	m.G0 = f + 32
	return k
g:
	ad = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ad)
	k = ad
	goto b
a:
	A = 0
	aM = i(*B(p.Add(a, v(u(l0))+108)))
	if aM != 1 {
		k = A
		goto b
	}
	aN = i(*B(p.Add(a, v(u(l0))+288)))
	if aN&1 != 0 {
		k = A
		goto b
	}
	if e == 0 {
		k = A
		goto b
	}
	aO = *I(p.Add(a, v(u(l0))+280))
	C = aO
	D = 0
h:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 1))))
	t = C
	E = 0
i:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	a0 = *J(p.Add(a, v(u(l0))+216))
	*J(p.Add(a, u(t))) = aZ + base.I64_extend_i32_u(base.B2i32(a0 != 0)^i(u(aP)>>(uint(E)%32)))&1
	aa = 8
	ab = E + 1
	if ab != aa {
		t = t + aa
		E = ab
		goto i
	}
	ac = D + 1
	if ac != e {
		C = C + 64
		D = ac
		goto h
	}
	k = 0
	goto b
f:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 1))))
	if aL != 1 {
		goto j
	}
	aX = *J(p.Add(a, v(u(l0))+224))
	F = aX ^ l2
e:
	*J(p.Add(a, v(u(l0))+224)) = F
	e = 8
	h = f + 24
	goto a
d:
	g = *I(p.Add(a, v(u(l0))+232))
	ao = *I(p.Add(a, v(u(l0))+236))
	H = ao + -1
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 1))))
	if ap != 0 {
		goto k
	}
	w = c + 1
	aq = *I(p.Add(a, v(u(l0))+244))
	if u(w) < u(aq) {
		L = g
		N = d
		goto l
	}
	K = l0 + 232
	ar = Fn28750(m, K, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if ar != 0 {
		goto g
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = au
	N = at
l:
	*I(p.Add(a, v(u(l0))+236)) = w
	if c == 0 {
		goto m
	}
	base.MemoryCopy(m, L, N, c)
m:
	av = *I(p.Add(a, v(u(l0))+232))
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(av+c)), 0, 1))) = b(aw)
	e = c
	h = d
	goto a
c:
	return 0
k:
	if H == c {
		goto n
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 664, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*I(p.Add(a, u(f))) = az
	Fn52178(m, 3513, 0, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	k = 1
	goto b
n:
	if G&1 == 0 {
		goto o
	}
	if u(c) < 8 {
		x = 0
		goto p
	}
	l = 0
q:
	O = g + l
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8)))
	*J(p.Add(a, u(O))) = aQ ^ aR
	P = l + 8
	if u(l+16) <= u(c) {
		l = P
		goto q
	}
	x = P
p:
	if u(c) <= u(x) {
		e = c
		h = d
		goto a
	}
	q = x
r:
	Q = g + q
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 1))))
	aE = aC ^ aD
	*B(p.Add(a, u(Q))) = b(aE)
	R = q + 1
	if c != R {
		q = R
		goto r
	}
	e = c
	h = d
	goto a
o:
	aS = *J(p.Add(a, v(u(l0))+216))
	if aS == 0 {
		goto s
	}
	if u(c) < 8 {
		y = 0
		goto t
	}
	n = 0
u:
	S = g + n
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, u(S))) = aT & aU
	T = n + 8
	if u(n+16) <= u(c) {
		n = T
		goto u
	}
	y = T
t:
	if u(c) <= u(y) {
		e = c
		h = d
		goto a
	}
	r = y
v:
	U = g + r
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 1))))
	aH = aF & aG
	*B(p.Add(a, u(U))) = b(aH)
	V = r + 1
	if c != V {
		r = V
		goto v
	}
	e = c
	h = d
	goto a
s:
	if u(c) < 8 {
		z = 0
		goto w
	}
	o = 0
x:
	W = g + o
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8)))
	*J(p.Add(a, u(W))) = aV | aW
	X = o + 8
	if u(o+16) <= u(c) {
		o = X
		goto x
	}
	z = X
w:
	if u(c) <= u(z) {
		e = c
		h = d
		goto a
	}
	s = z
y:
	Y = g + s
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 1))))
	aK = aI | aJ
	*B(p.Add(a, u(Y))) = b(aK)
	Z = s + 1
	if c != Z {
		s = Z
		goto y
	}
	e = c
	h = d
	goto a
j:
	ae = *J(p.Add(a, v(u(l0))+224))
	aY = *J(p.Add(a, v(u(l0))+216))
	if aY != 0 {
		F = ae & l2
		goto e
	}
	F = ae | l2
	goto e
}
func Fn16705(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, aj, c, z, ak, t, A, al, am, an, ao, ap, aq, e, ar, as i
	var at, au, av, aw, C, ax, ay, az, aA, D, aB, aC, aD, aE, aF, E i
	var aG, aH, F, G, H, K, g, h, L, N, k, l, n, O, w, P i
	var Q, o, q, r, R, x, S, T, U, V, aI, aJ, aK, aL, W, aM i
	var X, aN, Y, aO, aP, d, aQ, Z, aR i
	var aS, f, aT, aU, aa, aV, ab, aW, ac, aX, ad, ae, af, aY, ag, ah j
	var aZ, a0, ai, s, a1, a2 j
	_ = aC
	y = 0
	aj = m.G0
	c = aj - 560
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(y)
	z = 511
	*I(p.Add(a, v(u(c))+24)) = z
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, v(u(c))+12)) = c + 32
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if al != 0 {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, t, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = an
	f = 0
f:
	ar = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+384)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8964, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 72, 4)))
	if au == 3 {
		d = 1
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 106, 1))))
	ax = i(*B(p.Add(a, v(u(l0))+108)))
	if ax != 0 {
		goto g
	}
	if C&1 == 0 {
		goto h
	}
	d = 0
a:
	aQ = i(*B(p.Add(a, v(u(c))+28)))
	if aQ != 1 {
		goto i
	}
	Z = 0
	*I(p.Add(a, v(u(c))+24)) = Z
	*B(p.Add(a, v(u(c))+28)) = b(Z)
	aR = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aR)
	a = m.M
i:
	m.G0 = c + 560
	return d
c:
	X = 0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8)))
	if s != a1 {
		d = X
		goto a
	}
	aN = *I(p.Add(a, v(u(l0))+252))
	if aN != 0 {
		goto j
	}
	Y = 0
	aO = *I(p.Add(a, v(u(l0))+232))
	aP = *I(p.Add(a, v(u(l0))+236))
	*B(p.Add(a, base.MemoryEA(m, v(u(aO+aP+-1)), 0, 1))) = b(Y)
	d = Y
	goto a
k:
	if aI == 0 {
		goto l
	}
	d = 1
	goto a
m:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	if D&1 == 0 {
		goto n
	}
	ae = -1
	af = ad + ae
	*J(p.Add(a, v(u(l0))+264)) = af
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8)))
	*J(p.Add(a, v(u(l0))+272)) = aY + ae
	s = af
	goto c
b:
	aK = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aL != 1 {
		goto o
	}
	W = 0
	*I(p.Add(a, v(u(c))+24)) = W
	*B(p.Add(a, v(u(c))+28)) = b(W)
	aM = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aM)
	a = m.M
o:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	return 0
e:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	aS = m.T0[ap].(func(*base.Module, i) j)(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	e = y
	f = aS
	goto f
g:
	aA = *I(p.Add(a, v(u(l0))+164))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 370, 1))))
	if C&1 != 0 {
		goto m
	}
	if D&1 == 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = f
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 1))))
	if aB != 1 {
		goto q
	}
	aC = Fn16704(m, l0, e, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
d:
	aW = *J(p.Add(a, v(u(l0))+264))
	ac = aW + -1
	*J(p.Add(a, v(u(l0))+264)) = ac
	s = ac
	goto c
h:
	ay = Fn16704(m, l0, e, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	d = ay
	goto a
p:
	aI = Fn16704(m, l0, e, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto k
q:
	aE = *I(p.Add(a, v(u(l0))+252))
	if aE == 0 {
		goto r
	}
	F = l0 + 224
	G = c + 552
	H = 8
s:
	K = 0
	g = K
	h = K
t:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+h)), 0, 1))))
	N = *I(p.Add(a, v(u(l0))+280))
	aT = *J(p.Add(a, v(u(l0))+216))
	if aT == 0 {
		goto u
	}
	k = 0
	l = L
	n = N + g
v:
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	O = i(1) << (uint(k) % 32)
	aa = aU - base.I64_extend_i32_u(base.B2i32(O&l == 0))
	*J(p.Add(a, u(n))) = aa
	if aa == 0 {
		goto w
	}
	w = l & base.I32_rotl(i(-2), k)
x:
	P = 8
	Q = k + 1
	if Q != P {
		k = Q
		l = w
		n = n + P
		goto v
	}
	U = w
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(F+h)), 0, 1))) = b(U)
	V = h + 1
	if V != H {
		g = g + 64
		h = V
		goto t
	}
	goto d
r:
	aF = *I(p.Add(a, v(u(l0))+236))
	E = aF + -1
	if E == 0 {
		goto d
	}
	aG = *I(p.Add(a, v(u(l0))+232))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = aG
	G = aH
	H = E
	goto s
u:
	o = 0
	q = L
	r = N + g
z:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	R = i(1) << (uint(o) % 32)
	ab = aV - base.I64_extend_i32_u(base.B2i32(R&q != 0))
	*J(p.Add(a, u(r))) = ab
	if ab == 0 {
		goto A
	}
	x = i(j(R) | j(q))
B:
	S = 8
	T = o + 1
	if T != S {
		o = T
		q = x
		r = r + S
		goto z
	}
	U = x
	goto y
w:
	w = i(j(O) | j(l))
	goto x
A:
	x = q & base.I32_rotl(i(-2), o)
	goto B
n:
	ag = 1
	ah = ad + ag
	*J(p.Add(a, v(u(l0))+264)) = ah
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8)))
	*J(p.Add(a, v(u(l0))+272)) = aZ + ag
	s = ah
	goto c
l:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	ai = a0 + 1
	*J(p.Add(a, v(u(l0))+264)) = ai
	s = ai
	goto c
j:
	a2 = *J(p.Add(a, v(u(l0))+216))
	*J(p.Add(a, v(u(l0))+224)) = a2
	d = X
	goto a
}
func Fn17945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, aI, b, aJ, aK, aL, X, aM, aN, aO, aP, aQ, aR, Y, aS, g i
	var aT, Z, n, aU, aV, o, q, aW, aX, aY, aZ, d, a0, a1, a2, a3 i
	var a4, a5, r, aa, ab, a6, ac, ad, ae, e, s, a7, a8, a9, ba, af i
	var bb, bc, t, bd, be, ag, w, bf, bg, ah, bh, ai, x, aj, ak, al i
	var am, y, z, h, k, A, an, C, D, l, bi, ao, ap, aq, E, F i
	var bj, G, ar, bk, bl, as, c, K, bm, bn, bo, bp, bq, at, au, br i
	var av, bs, bt, L, bu, bv, aw, N, bw, bx, ax, by, ay, bz, O, az i
	var aA, bA, P, aB, aC, f, Q, aD, aE, R, aF, aG i
	var T, U, bB, bC, V, bD, bE, bF, aH, bG, bH, bI j
	_, _, _, _ = aK, aN, a3, bk
	W = 0
	T = 0
	aI = m.G0
	b = aI - 160
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = W
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(b))+148)) = aJ
	aK = Fn17602(m, b+120, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = U
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = X
	*J(p.Add(a, v(u(b))+80)) = U
	*I(p.Add(a, v(u(b))+112)) = X
	aM = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+108)) = aM
	aN = Fn17602(m, b+80, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	switch aP&7 + -3 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		f = 0
	}
b:
	Q = b + 80
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if aD == 0 {
		goto m
	}
	Fn9058(m, aD)
	a = m.M
	*I(p.Add(a, v(u(Q))+8)) = 0
m:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	if aE == 0 {
		goto n
	}
	Fn9018(m, aE, 1)
	a = m.M
n:
	R = b + 120
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if aF == 0 {
		goto o
	}
	Fn9058(m, aF)
	a = m.M
	*I(p.Add(a, v(u(R))+8)) = 0
o:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	if aG == 0 {
		goto p
	}
	Fn9018(m, aG, 1)
	a = m.M
p:
	m.G0 = b + 160
	return f
d:
	return 0
f:
	f = 0
	goto b
e:
	bA = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = b + 120
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if aB == 0 {
		goto q
	}
	Fn9058(m, aB)
	a = m.M
	*I(p.Add(a, v(u(P))+8)) = 0
q:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	if aC == 0 {
		goto r
	}
	Fn9018(m, aC, 1)
	a = m.M
r:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto d
a:
	bz = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = b + 80
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if az == 0 {
		goto s
	}
	Fn9058(m, az)
	a = m.M
	*I(p.Add(a, v(u(O))+8)) = 0
s:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	if aA == 0 {
		goto t
	}
	Fn9018(m, aA, 1)
	a = m.M
t:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto e
c:
	y = 0
	if l5 != 0 {
		goto u
	}
	z = 4
v:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+80+z)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+z)), 0, 4)))
	if h != k {
		goto w
	}
	ar = 1
x:
	if ar == 0 {
		goto y
	}
	bk = Fn17592(m, l3, l6)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = l1
	goto b
z:
	x = b + 44
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if aj == 0 {
		goto A
	}
	Fn9058(m, aj)
	a = m.M
	*I(p.Add(a, v(u(x))+8)) = 0
A:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if ak == 0 {
		goto B
	}
	Fn9018(m, ak, 1)
	a = m.M
B:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if al == 0 {
		goto C
	}
	Fn9058(m, al)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
C:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if am == 0 {
		goto D
	}
	Fn9018(m, am, 1)
	a = m.M
D:
	goto c
l:
	ae = *I(p.Add(a, v(u(l1))+16))
	e = ae
	s = ae
	V = 0
E:
	a7 = *I(p.Add(a, u(l1)))
	if e == s+a7*24 {
		goto f
	}
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if 1 < u(a8&7+-3) {
		ai = s
		goto F
	}
	a9 = *I(p.Add(a, v(u(l0))+4))
	Fn17681(m, b+44, l6, V, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = Fn17945(m, l0, e, l2, l3, b+80, l5, b+44)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto G
	}
	w = b + 44
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if bf == 0 {
		goto H
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	Fn9058(m, bg)
	a = m.M
H:
	ah = *I(p.Add(a, v(u(w))+4))
	if ah == 0 {
		goto I
	}
	Fn9018(m, ah, 1)
	a = m.M
I:
	if af != 0 {
		f = af
		goto b
	}
	bh = *I(p.Add(a, v(u(l1))+16))
	ai = bh
F:
	e = e + 24
	s = ai
	V = V + 1
	goto E
k:
	aQ = Fn17654(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l1))+16))
	aS = *I(p.Add(a, u(l1)))
	if aS == 0 {
		o = Y
		goto g
	}
	g = Y
J:
	aT = Fn17640(m, aQ, g)
	a = m.M
	if aT != 0 {
		o = g
		goto g
	}
	Z = 48
	n = g + Z
	aU = *I(p.Add(a, v(u(l1))+16))
	aV = *I(p.Add(a, u(l1)))
	if n != aU+aV*Z {
		g = n
		goto J
	}
	o = n
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = o
	q = *I(p.Add(a, v(u(b))+44))
	aW = *I(p.Add(a, v(u(l1))+16))
	aX = *I(p.Add(a, u(l1)))
	if q == aW+aX*48 {
		goto c
	}
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 46, 2))))
	if aY&7 != 5 {
		goto c
	}
	aZ = *I(p.Add(a, v(u(l0))+4))
	d = Fn17655(m, b+8, q+24, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l0))+4))
	Fn17656(m, b+44, d, l4, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto h
	}
	a3 = Fn17602(m, b+80, b+44)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto K
	}
	goto z
h:
	a6 = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if ac == 0 {
		goto L
	}
	Fn9058(m, ac)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
L:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if ad == 0 {
		goto M
	}
	Fn9018(m, ad, 1)
	a = m.M
M:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
K:
	a5 = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = b + 44
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aa == 0 {
		goto N
	}
	Fn9058(m, aa)
	a = m.M
	*I(p.Add(a, v(u(r))+8)) = 0
N:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if ab == 0 {
		goto O
	}
	Fn9018(m, ab, 1)
	a = m.M
O:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto h
G:
	bc = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = b + 44
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if bd == 0 {
		goto P
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn9058(m, be)
	a = m.M
P:
	ag = *I(p.Add(a, v(u(t))+4))
	if ag == 0 {
		goto Q
	}
	Fn9018(m, ag, 1)
	a = m.M
Q:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
w:
	if k == 0 {
		G = y
		goto i
	}
	if h == 0 {
		G = y
		goto i
	}
	A = 0
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if an == A {
		E = k
		F = A
		goto j
	}
	C = h + 1
	D = an
	l = k
R:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if D&255 == bi {
		goto S
	}
	E = l
	F = D
j:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	G = base.B2i32(F&255 == bj)
i:
	ar = G
	goto x
u:
	z = y
	goto v
T:
	E = ap
	F = A
	goto j
S:
	ao = 1
	ap = l + ao
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aq != 0 {
		C = C + ao
		D = aq
		l = ap
		goto R
	}
	goto T
y:
	as = *I(p.Add(a, v(u(l1))+16))
	c = as
	K = as
U:
	bm = *I(p.Add(a, u(l1)))
	if c == K+bm*48 {
		goto f
	}
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 2))))
	if 1 < u(bn&7+-3) {
		ay = K
		goto V
	}
	bo = *I(p.Add(a, v(u(l0))+4))
	bp = *I(p.Add(a, v(u(c))+16))
	bE = *J(p.Add(a, u(c)))
	bF = j(*S(p.Add(a, v(u(c))+21)))
	bq = i(*H(p.Add(a, v(u(c))+22)))
	*J(p.Add(a, v(u(b))+24)) = -1
	at = bq & 4096
	if at != 0 {
		goto W
	}
	aH = bE
X:
	*J(p.Add(a, v(u(b))+16)) = aH
	if at != 0 {
		goto Y
	}
	au = bp
Z:
	*I(p.Add(a, v(u(b))+8)) = au
	Fn17725(m, b+44, l6, b+8, bo)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	av = Fn17945(m, l0, c+24, l2, l3, b+80, l5, b+44)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto aa
	}
	N = b + 44
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if bw == 0 {
		goto ab
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	Fn9058(m, bx)
	a = m.M
ab:
	ax = *I(p.Add(a, v(u(N))+4))
	if ax == 0 {
		goto ac
	}
	Fn9018(m, ax, 1)
	a = m.M
ac:
	if av != 0 {
		f = av
		goto b
	}
	by = *I(p.Add(a, v(u(l1))+16))
	ay = by
V:
	c = c + 48
	K = ay
	goto U
W:
	aH = 21 - bF
	goto X
Y:
	au = c
	goto Z
aa:
	bt = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = b + 44
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if bu == 0 {
		goto ad
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	Fn9058(m, bv)
	a = m.M
ad:
	aw = *I(p.Add(a, v(u(L))+4))
	if aw == 0 {
		goto ae
	}
	Fn9018(m, aw, 1)
	a = m.M
ae:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
}
func Fn18255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, c, as, G, at, au, d, av, H, aw, K, L, N, ax, ay, az i
	var O, aA, P, Q, R, aB, aC, aD, S, aE, aF, T, f, e, U, V i
	var W, aG, X, aH, h, aI, aJ, aK, aL, aM, aN, aO, r, aP, aQ, aR i
	var Y, aS, aT, aU, Z, aV, aW, aX, s, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, aa, ba, bb, t, w, l, ab, x, bc, ac, bd i
	var ad, ae, be, y, bf, bg, af, z, ag, ah, ai, A, bh, n, aj, bi i
	var C, bj, bk, bl, bm, bn, ak, bo, bp, al, bq, D, o i
	var br, bs, bt, E, am, an, g, ao, ap, F, q, aq j
	_ = a1
	ar = m.G0
	c = ar - 544
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 144, 4)))
	d = m.T0[au].(func(*base.Module, i, i) i)(m, G, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 1 {
		goto i
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L == 0 {
		goto b
	}
d:
	o = 0
e:
	m.G0 = c + 544
	return o
a:
	return 0
b:
	bo = *I(p.Add(a, v(u(l0))+44))
	bp = i(*B(p.Add(a, v(u(l0))+40)))
	if bp != 1 {
		goto j
	}
	al = 0
	*I(p.Add(a, v(u(l0))+36)) = al
	*B(p.Add(a, v(u(l0))+40)) = b(al)
	bq = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bq)
	a = m.M
j:
	D = 0
	*B(p.Add(a, v(u(l0))+40)) = b(D)
	*I(p.Add(a, v(u(l0))+36)) = D
	*I(p.Add(a, v(u(l0))+28)) = D
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bo
	o = l0 + 24
	goto e
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 132, 4)))
	br = m.T0[ay].(func(*base.Module, i) j)(m, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+116))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 1 {
		goto k
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		goto d
	}
	goto b
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 132, 4)))
	bs = m.T0[aC].(func(*base.Module, i) j)(m, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+116))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 106, 1))))
	if aF != 1 {
		goto l
	}
	T = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	if T != 0 {
		goto d
	}
	goto b
l:
	f = base.I32_wrap_i64(br)
	if f == -2147483648 {
		goto c
	}
	e = base.I32_wrap_i64(bs)
	if e == -2147483648 {
		goto c
	}
	U = e >> 31
	if u(e^U-U+-37) < 4294967261 {
		goto c
	}
	V = f >> 31
	W = f ^ V - V
	if u(W+-37) < 4294967261 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aG != 0 {
		goto m
	}
c:
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	if X != 0 {
		goto d
	}
	goto b
m:
	aH = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aH)
	*B(p.Add(a, v(u(l0))+107)) = b(base.B2i32(-1 < f))
	h = *I(p.Add(a, u(S)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 98, 1))))
	if aI == 16 {
		r = h
		goto n
	}
	aJ = *I(p.Add(a, u(h)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 116, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 10 {
		goto o
	}
	aN = *I(p.Add(a, v(u(l0))+116))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	r = aO
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 132, 4)))
	bt = m.T0[aQ].(func(*base.Module, i) j)(m, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = bt
f:
	y = c + 16
	bf = m.G0
	if -1 < e {
		goto p
	}
	if u(e+1) < 4294967261 {
		goto g
	}
	if -1 < g {
		ao = g
		af = y
		goto q
	}
	bg = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(bg)
	ao = 0 - g
	af = c + 17
q:
	ap = ao
	z = af
	ag = 0 - e
r:
	F = base.I64_extend_i32_u(ag)
	q = ap
	ah = 0
	ai = bf - 80 + 65
s:
	A = ai + -1
	aq = base.I64_div_u_s(q, F)
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(q-aq*F)+i(k[6]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bh)
	n = ah + 1
	if v(F) <= v(q) {
		q = aq
		ah = n
		ai = A
		goto s
	}
	if n == 0 {
		goto t
	}
	base.MemoryCopy(m, z, A, n)
t:
	aj = z + n
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(bi)
	C = aj
u:
	if C == 0 {
		goto v
	}
	bj = m.G1
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+384)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 1752, 4)))
	bm = Fn28756(m, l1, c+16, C-(c+16), bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		o = l1
		goto e
	}
v:
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	if ak != 0 {
		o = 0
		goto e
	}
	goto b
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aS = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, v(u(d))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	if -1 < f {
		goto w
	}
	Z = 84
x:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+Z)), 0, 4)))
	E = m.T0[aV].(func(*base.Module, i, i, i, i, i, i) j)(m, Y, aS, aT, W, c+540, c+536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if aX == 0 {
		g = E
		goto f
	}
	if f < 1 {
		an = E
		goto y
	}
	s = 0
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+24)) = 9
	*B(p.Add(a, v(u(c))+28)) = b(s)
	*J(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, v(u(d))+4))
	a0 = *I(p.Add(a, v(u(d))+8))
	a1 = Fn28815(m, s, aY, aZ, a0, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = i(*B(p.Add(a, v(u(c))+28)))
	if a3 != 0 {
		goto z
	}
	am = E
A:
	an = am
y:
	a4 = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, v(u(d))+4))
	a6 = *I(p.Add(a, v(u(d))+8))
	a7 = Fn25226(m, c+16, 512, a4, a5, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+528)) = a7
	a9 = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a9+384)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1756, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 52, 4)))
	t = 1292
	w = 0
	l = -40
B:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[7]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[8]))), 0, 4)))
	if t < x {
		goto h
	}
	if ab+x <= t {
		goto h
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	ac = 2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+(t-x)<<(uint(ac)%32)+w<<(uint(ac)%32))), 0, 4)))
	ae = bd
C:
	*I(p.Add(a, u(c))) = 882979
	*I(p.Add(a, v(u(c))+4)) = c + 16
	Fn25222(m, aa, 1, 1292, ae, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = an
	goto f
w:
	Z = 88
	goto x
z:
	am = 0
	goto A
D:
	ae = 433701
	goto C
h:
	ad = l + 4
	if ad != 0 {
		w = ab + w
		l = ad
		goto B
	}
	goto D
g:
	C = 0
	goto u
p:
	if u(e+-37) < 4294967261 {
		goto g
	}
	ap = g
	z = y
	ag = e
	goto r
}
func Fn19371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, c, T, q, U, r, V, d, W, k, X, Y, s, Z, t, aa i
	var w, ab, x, ac, e, ad, l, ae, af, y, ag, z, ah, A, ai, C i
	var aj, f, ak, n, al, am, D, an, E, ao, F, ap, G, aq, g, ar i
	var o, as, at, H, au, K, av, L, aw, h i
	var N, O, P, Q, R j
	S = m.G0
	c = S - 32
	m.G0 = c
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = N
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch T {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		goto g
	}
	*I(p.Add(a, u(c))) = 390974
	L = 0
	Fn52178(m, 1235, L, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = L
b:
	m.G0 = c + 32
	return h
c:
	h = 0
	goto b
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if ap != 1 {
		goto h
	}
	G = Fn9693(m, 272, F, 9685386)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	g = Fn11999(m, G, c+16, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 8))) = R
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 236, 4))) = o
	*I(p.Add(a, v(u(g))+164)) = o
	*I(p.Add(a, v(u(g))+160)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 264, 1))) = b(o)
	as = 1
	*B(p.Add(a, v(u(g))+256)) = b(as)
	*J(p.Add(a, v(u(g))+248)) = R
	*I(p.Add(a, v(u(g))+240)) = 15060140
	*B(p.Add(a, v(u(g))+132)) = b(o)
	*I(p.Add(a, u(g))) = 9872160
	at = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(g))+244)) = at
	h = g
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if ai != 1 {
		goto i
	}
	C = Fn9693(m, 272, A, 9685386)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	f = Fn11999(m, C, c+16, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 224, 8))) = Q
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4))) = n
	*I(p.Add(a, v(u(f))+164)) = n
	*I(p.Add(a, v(u(f))+160)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 264, 1))) = b(n)
	al = 1
	*B(p.Add(a, v(u(f))+256)) = b(al)
	*J(p.Add(a, v(u(f))+248)) = Q
	*I(p.Add(a, v(u(f))+240)) = 15060140
	*B(p.Add(a, v(u(f))+132)) = b(n)
	*I(p.Add(a, u(f))) = 9871388
	am = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(f))+244)) = am
	h = f
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if ab != 1 {
		goto j
	}
	x = Fn9693(m, 272, w, 9685386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	e = Fn11999(m, x, c+16, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 8))) = P
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4))) = l
	*I(p.Add(a, v(u(e))+164)) = l
	*I(p.Add(a, v(u(e))+160)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 1))) = b(l)
	ae = 1
	*B(p.Add(a, v(u(e))+256)) = b(ae)
	*J(p.Add(a, v(u(e))+248)) = P
	*I(p.Add(a, v(u(e))+240)) = 15060140
	*B(p.Add(a, v(u(e))+132)) = b(l)
	*I(p.Add(a, u(e))) = 9870612
	af = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(e))+244)) = af
	h = e
	goto b
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if U != 1 {
		goto k
	}
	r = Fn9693(m, 272, q, 9685386)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	d = Fn11999(m, r, c+16, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 8))) = O
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4))) = k
	*I(p.Add(a, v(u(d))+164)) = k
	*I(p.Add(a, v(u(d))+160)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 1))) = b(k)
	X = 1
	*B(p.Add(a, v(u(d))+256)) = b(X)
	*J(p.Add(a, v(u(d))+248)) = O
	*I(p.Add(a, v(u(d))+240)) = 15060140
	*B(p.Add(a, v(u(d))+132)) = b(k)
	*I(p.Add(a, u(d))) = 9872936
	Y = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(d))+244)) = Y
	h = d
	goto b
k:
	s = Fn9693(m, 320, q, 9685386)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	t = Fn19372(m, s, c+16, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9998940
		h = t
		goto b
	}
a:
	return 0
j:
	y = Fn9693(m, 320, w, 9685386)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	z = Fn19372(m, y, c+16, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9997216
	h = z
	goto b
i:
	D = Fn9693(m, 320, A, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	E = Fn19372(m, D, c+16, l2, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9998080
	h = E
	goto b
h:
	H = Fn9693(m, 320, F, 9685386)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	K = Fn19372(m, H, c+16, l2, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9999800
	h = K
	goto b
}
func Fn21492(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, c, n, aj, ak, al, am, an, ao, ap, e, t, aq, ar, g, as i
	var at, w, au, av, x, aw, ax, y, ay, az, z, aA, aB, A, aC, aD i
	var aE, aF, aG, aH, C, E, aI, aJ, G, aK, aL, aM, aN, aO, H, aP i
	var aQ, K, aR, aS, aT, L, aU, aV, N, aW, O, aX, aY, P, aZ, a0 i
	var Q, a1, a2, R, a3, a4, T, a5, a6, U, a7, V, a8, a9, ba, bb i
	var bc, o, q, r, bd, be, bf, bg, bh, bi, W, bj, bk, bl, bm, X i
	var bn, bo, bp i
	var bq, br, h, Y, Z, bs, aa, ab, ac, ad, ae, af, bt, s, ag, j d
	var l d
	var bu, ah f
	_, _, _, _ = aG, bd, bh, bo
	ai = m.G0
	c = ai - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if n == 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 156, 4)))
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 1024, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))))
	ap = *I(p.Add(a, u(n)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	t = *I(p.Add(a, v(u(l0))+20))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	g = m.T0[ar].(func(*base.Module, i) i)(m, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if an != 135 {
		goto c
	}
	if ao&1 == 0 {
		goto c
	}
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 216, 1))) = b(at)
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 8))) = 0
	w = *I(p.Add(a, v(u(l0))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	x = m.T0[av].(func(*base.Module, i) i)(m, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 1))) = b(ax)
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 192, 8))) = 0
	y = *I(p.Add(a, v(u(l0))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	z = m.T0[az].(func(*base.Module, i) i)(m, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 200, 1))) = b(aB)
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 208, 8))) = 0
	A = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, A)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn21516(m, aE+232, 1089314, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return 0
a:
	return 0
c:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 1))) = b(C)
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = base.I64_trunc_sat_f64_u(bq)
	E = *I(p.Add(a, v(u(l0))+20))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	G = m.T0[aJ].(func(*base.Module, i) i)(m, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	br = *D(p.Add(a, u(e)))
	if base.F64_ne(br, d(0)) != 0 {
		goto f
	}
	ah = f(0)
g:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 1))) = b(aO)
	*F(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4))) = ah
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	H = *I(p.Add(a, v(u(l0))+20))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	K = m.T0[aQ].(func(*base.Module, i) i)(m, H)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 168, 1))) = b(aS)
	Y = d(1.844674407370955e+19)
	if base.F64_gt(h, Y) != 0 {
		goto h
	}
	Z = h
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 176, 8))) = base.I64_trunc_sat_f64_u(Z)
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1024, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 97, 1))))
	if aV != 0 {
		goto j
	}
	N = 8988
k:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(L+N)), 8, 4)))
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	O = *I(p.Add(a, v(u(l0))+20))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	P = m.T0[aY].(func(*base.Module, i) i)(m, O)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 216, 1))) = b(a0)
	aa = d(0)
	ab = base.F64_mul(h, bs)
	if base.F64_lt(ab, aa) != 0 {
		goto l
	}
	ac = ab
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 224, 8))) = ac
	Q = *I(p.Add(a, v(u(l0))+20))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 32, 4)))
	R = m.T0[a2].(func(*base.Module, i) i)(m, Q)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 184, 1))) = b(a4)
	ad = d(0)
	ae = *D(p.Add(a, v(u(e))+8))
	if base.F64_lt(ae, ad) != 0 {
		goto n
	}
	af = ae
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 192, 8))) = af
	T = *I(p.Add(a, v(u(l0))+20))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	U = m.T0[a6].(func(*base.Module, i) i)(m, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 200, 1))) = b(V)
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(U)), 208, 8))) = bt
	a8 = *I(p.Add(a, v(u(l0))+32))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 368, 4)))
	s = base.F64_mul(h, base.F64_convert_i32_u(bc))
	if base.F64_gt(s, d(1024)) == V {
		r = C
		l = s
		goto d
	}
	o = 0
	ag = s
p:
	q = o + 1
	j = base.F64_mul(ag, d(0.0009765625))
	if base.F64_gt(j, d(1024)) == 0 {
		r = q
		l = j
		goto d
	}
	if u(o) < 7 {
		o = q
		ag = j
		goto p
	}
	r = q
	l = j
d:
	if base.F64_gt(l, d(1.844674407370955e+19)) == 0 {
		goto q
	}
	bd = 0
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 904178, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(be)
	bf = *I(p.Add(a, k[9]))
	*I(p.Add(a, v(u(c))+16)) = bf
e:
	W = *I(p.Add(a, v(u(l0))+20))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 32, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, W)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	X = c + 16
	bn = Fn9478(m, X)
	a = m.M
	bo = Fn21516(m, bl+232, X, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
f:
	aL = *I(p.Add(a, v(u(l0))+32))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	bu = *F(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	ah = base.F32_mul(bu, f(100))
	goto g
h:
	Z = Y
	goto i
j:
	N = 9000
	goto k
l:
	ac = aa
	goto m
n:
	af = ad
	goto o
q:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 10230354, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bg
	*J(p.Add(a, u(c))) = base.I64_trunc_sat_f64_u(l)
	bh = Fn9423(m, c+16, 32, 532479, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, l, am, an, Q, ao, ap, y, z, r, R, A, aq, S, ar i
	var T, U, as, s, at, C, au, av, aw, c, V, f, n, W, ax, ay i
	var az, aA, aB, X, t, aC, D, Y, aD, aE, aF, aG, Z, aH, aI, E i
	var aJ, aK, aL, aa, aM, aN, d, aO, F, ab, aP, w, aQ, aR, aS, ac i
	var o, aT, aU, aV, aW, aX, x, aY, G, aZ, a0, a1, g, a2, a3, a4 i
	var K, L, ad, a5, a6, N, O, ae, a7, P, a8, af, ag, ah, ai, aj i
	var a9, ak, ba, q i
	var bb, bc, bd, be j
	_ = aU
	al = m.G0
	e = al - 96
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 298, 1))))
	if am != 1 {
		goto d
	}
	an = *I(p.Add(a, v(u(l))+8))
	if u(an) < 2 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l1))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1756, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 52, 4)))
	y = 1485
	z = 0
	r = -40
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[7]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[8]))), 0, 4)))
	if y < A {
		goto e
	}
	if R+A <= y {
		goto e
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	S = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+(y-A)<<(uint(S)%32)+z<<(uint(S)%32))), 0, 4)))
	U = ar
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = U
	Fn24162(m, Q, l0+20, 202486, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = 1
b:
	m.G0 = e + 96
	return q
d:
	s = *I(p.Add(a, v(u(l1))+8))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	C = *I(p.Add(a, v(u(s))+4))
	if u(at-C) < 88 {
		goto h
	}
	*I(p.Add(a, v(u(s))+4)) = C + 88
	c = C
i:
	V = 1
	if c == 0 {
		q = V
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	W = 14814388
	*I(p.Add(a, u(c))) = W
	*I(p.Add(a, v(u(c))+8)) = n
	*I(p.Add(a, v(u(c))+12)) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = n
	*J(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+16)) = c + 12
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, v(u(c))+24)) = bb
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = bc
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = ax
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = bd
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ay
	*I(p.Add(a, v(u(c))+4)) = c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = aA
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(n)
	*H(p.Add(a, v(u(c))+78)) = h(n)
	*H(p.Add(a, v(u(c))+76)) = h(aB)
	X = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if t == X {
		D = X
		goto j
	}
	aC = Fn9478(m, t)
	a = m.M
	D = aC
j:
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i, i) i)(m, Y, t, t+D, 64, e+20)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+36))
	if D != aF {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if aH == 0 {
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = Z
	Fn52178(m, 1059, 0, e+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = V
	goto b
m:
	U = 433701
	goto g
e:
	T = r + 4
	if T != 0 {
		z = R + z
		r = T
		goto f
	}
	goto m
a:
	return 0
h:
	au = Fn52150(m, s, 88)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		c = au
		goto i
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 298, 2))) = h(E)
	*I(p.Add(a, v(u(c))+48)) = Z
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, v(u(l1))+68)) = aJ + 1
	aK = *I(p.Add(a, v(u(l1))+52))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	aa = *I(p.Add(a, v(u(l1))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1024, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 76, 4)))
	d = Fn20689(m, e+20, aa, aN, E, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 1))) = b(aL)
	*I(p.Add(a, v(u(d))+68)) = 0
	*J(p.Add(a, v(u(d))+60)) = 0
	*I(p.Add(a, v(u(d))+56)) = c
	*I(p.Add(a, v(u(d))+52)) = aK
	*I(p.Add(a, v(u(d))+48)) = l
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if F == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	w = ab
n:
	if w == ab+aP<<2 {
		goto o
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aR = Fn20850(m, aQ, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto p
	}
	if aR == 0 {
		w = w + 4
		goto n
	}
q:
	K = 1
r:
	L = *I(p.Add(a, v(u(d))+20))
	ad = *I(p.Add(a, v(u(d))+24))
	if L == ad {
		goto s
	}
	a5 = *I(p.Add(a, v(u(d))+16))
	a6 = *I(p.Add(a, v(u(d))+36))
	N = L * 40
	O = L
t:
	ae = base.I32_div_u_s(O, i(25))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+a6<<2+ae<<2)), 0, 4)))
	P = a7 + (N - ae*1000)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(P+16)), 0, 4)))
	af = 1
	ag = i(u(a8) >> (uint(af) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+12)), 0, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 4))) = ag
	ah = O + af
	if ad != ah {
		N = N + 40
		O = ah
		goto t
	}
s:
	ai = *I(p.Add(a, u(d)))
	aj = 0
	*I(p.Add(a, u(d))) = aj
	a9 = *I(p.Add(a, v(u(d))+28))
	ak = i(u(a9) >> 1)
	*I(p.Add(a, v(u(d))+24)) = ak
	*I(p.Add(a, v(u(d))+20)) = ak
	if ai == aj {
		q = K
		goto b
	}
	Fn20692(m, d, ai)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = K
	goto b
u:
	aW = m.G1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+380)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	G = *I(p.Add(a, v(u(x))+4))
	if u(aY-G) < 8 {
		goto v
	}
	*I(p.Add(a, v(u(x))+4)) = G + 8
	g = G
w:
	if g != 0 {
		goto x
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = 0
	goto q
p:
	aT = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aU = Fn20728(m, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
c:
	o = *I(p.Add(a, v(u(l1))+52))
	goto u
o:
	ac = *I(p.Add(a, v(u(c))+68))
	if ac == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l))+240)) = ac
	goto c
v:
	aZ = Fn52150(m, x, 8)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		g = aZ
		goto w
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(o))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = g
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = a4 + 1
	K = 0
	goto r
}
func Fn22236(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, d, U, c, V, W, h, X, Y, l, Z, aa, n, ab, ac, o i
	var ad, ae, q, af, ag, r, ah, ai, s, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, y, at, z, au, A, av, C, aw, D, ax, E, ay, F i
	var az, G, aA, H, aB, K, aC, L, aD, N, aE, O, aF, P, aG, Q i
	var aH, R, f, g, t, w i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, e, x j
	_ = am
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17901692, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = U
	c = Fn22237(m, l0, d+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, k[10]))
	*I(p.Add(a, v(u(d))+12)) = W
	h = Fn22237(m, c+28, d+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, k[10]))
	*I(p.Add(a, v(u(d))+12)) = Y
	l = Fn22237(m, c+56, d+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17901696, 4)))
	*I(p.Add(a, v(u(d))+12)) = aa
	n = Fn22238(m, c+84, d+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ac = *I(p.Add(a, k[11]))
	*I(p.Add(a, v(u(d))+12)) = ac
	o = Fn22238(m, c+112, d+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	ae = *I(p.Add(a, k[11]))
	*I(p.Add(a, v(u(d))+12)) = ae
	q = Fn22238(m, c+140, d+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, k[11]))
	*I(p.Add(a, v(u(d))+12)) = ag
	r = Fn22238(m, c+168, d+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	ai = *I(p.Add(a, k[11]))
	*I(p.Add(a, v(u(d))+12)) = ai
	s = Fn22238(m, c+196, d+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto h
	}
	ak = Fn9646(m, c+224, 27338)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto i
	}
	am = Fn9646(m, c+236, 807329)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto j
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = f
	*I(p.Add(a, v(u(c))+248)) = 32
	e = 0
	*J(p.Add(a, v(u(c))+252)) = e
	*J(p.Add(a, v(u(c))+280)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 8))) = e
	x = 2199023256064
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = x
	g = 18399584
	*I(p.Add(a, v(u(c))+396)) = g
	*I(p.Add(a, v(u(c))+392)) = g
	*J(p.Add(a, v(u(c))+384)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+260)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8))) = e
	t = *I(p.Add(a, k[12]))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 4))) = t
	w = 4192
	*I(p.Add(a, v(u(c))+420)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+456)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 4))) = t
	*I(p.Add(a, v(u(c))+460)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 480, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c+496)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = 2
	*I(p.Add(a, v(u(c))+504)) = t
	*I(p.Add(a, v(u(c))+500)) = w
	m.G0 = d + 16
	return c
a:
	return 0
b:
	aG = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Q = 0
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9622(m, c, aH)
	a = m.M
	R = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = Q
	if R == Q {
		goto k
	}
	Fn9058(m, R)
	a = m.M
k:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
c:
	aE = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	O = 0
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9622(m, h, aF)
	a = m.M
	P = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = O
	if P == O {
		goto l
	}
	Fn9058(m, P)
	a = m.M
l:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
d:
	aC = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	L = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9622(m, l, aD)
	a = m.M
	N = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = L
	if N == L {
		goto m
	}
	Fn9058(m, N)
	a = m.M
m:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto c
e:
	aA = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	Fn9621(m, n, aB)
	a = m.M
	K = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = H
	if K == H {
		goto n
	}
	Fn9058(m, K)
	a = m.M
n:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto d
f:
	ay = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	F = 0
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	Fn9621(m, o, az)
	a = m.M
	G = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = F
	if G == F {
		goto o
	}
	Fn9058(m, G)
	a = m.M
o:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto e
g:
	aw = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Fn9621(m, q, ax)
	a = m.M
	E = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = D
	if E == D {
		goto p
	}
	Fn9058(m, E)
	a = m.M
p:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto f
h:
	au = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	A = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	Fn9621(m, r, av)
	a = m.M
	C = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = A
	if C == A {
		goto q
	}
	Fn9058(m, C)
	a = m.M
q:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto g
i:
	as = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	Fn9621(m, s, at)
	a = m.M
	z = *I(p.Add(a, u(s)))
	*I(p.Add(a, u(s))) = y
	if z == y {
		goto r
	}
	Fn9058(m, z)
	a = m.M
r:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto h
j:
	ao = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 235, 1))))
	if -1 < ap {
		goto s
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ar = *I(p.Add(a, v(u(c))+232))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto i
}
func Fn22275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, w, ag, G, g, c, H, ah, h, ai, J, K, n, o, aj, x i
	var r, L, ak, y, z, al, A, N, am, O, an, P, ao, Q, R, q i
	var d, ap, e, aq, ar, as, at, au, av, T, aw, ax, ay, az, U, V i
	var W, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, k i
	var aO, l, s, X, Y, C, aP, Z, t, aa, aQ, D, aR, ab, aS, ac i
	var ad i
	var aT, aU, aV j
	var ae, af f
	_, _ = aq, at
	E = 0
	w = m.G0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if G < E {
		goto j
	}
	g = G
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto l
	}
	q = E
a:
	d = Fn52206(m, 72, 1040)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto m
	}
	if d == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	*I(p.Add(a, u(d))) = 0
	e = d + 8
	aq = Fn22292(m, e, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto o
	}
p:
	ae = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	az = *I(p.Add(a, v(u(l1))+20))
	af = base.F32_convert_i32_u(az + 1)
	if c == 0 {
		goto q
	}
	if base.F32_lt(base.F32_mul(ae, base.F32_convert_i32_u(c)), af) == 0 {
		l = c
		s = q
		goto b
	}
q:
	U = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	V = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(af, ae)))
	if u(V) < u(U) {
		goto r
	}
	W = V
s:
	Fn22320(m, l1, W)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto t
	}
	k = *I(p.Add(a, v(u(l1))+4))
	if k&(k+-1) != 0 {
		goto u
	}
	l = k
	s = (k + -1) & g
b:
	X = *I(p.Add(a, u(l1)))
	Y = X + s<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if C != 0 {
		goto v
	}
	aP = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aP
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(Y))) = l1 + 12
	Z = *I(p.Add(a, u(d)))
	if Z == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = l + -1
	if l&aa != 0 {
		goto w
	}
	D = t & aa
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+D<<2)), 0, 4))) = d
e:
	ab = 1
	aS = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aS + ab
	ac = d
	ad = ab
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ad)
	*I(p.Add(a, u(l0))) = ac
	return
j:
	g = ag
	goto k
l:
	H = base.I32_popcnt(c)
	if 1 < u(H) {
		goto y
	}
	h = (c + -1) & g
g:
	ai = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ai+h<<2)), 0, 4)))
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
z:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == g {
		goto A
	}
	if 1 < u(H) {
		goto B
	}
	x = o & (c + -1)
h:
	if x != h {
		q = h
		goto a
	}
C:
	R = *I(p.Add(a, u(n)))
	if R != 0 {
		n = R
		goto z
	}
	q = h
	goto a
y:
	if u(g) < u(c) {
		h = g
		goto g
	}
	ah = base.I32_rem_u_s(g, c)
	h = ah
	goto g
A:
	r = n + 8
	L = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if y < L {
		goto D
	}
	z = y
E:
	al = *I(p.Add(a, v(u(l2))+4))
	A = i(*S(p.Add(a, v(u(l2))+11)))
	if A < 0 {
		goto F
	}
	N = A
G:
	if z != N {
		Q = L
		goto H
	}
	am = *I(p.Add(a, u(r)))
	if y < 0 {
		goto I
	}
	O = r
J:
	an = *I(p.Add(a, u(l2)))
	if A < 0 {
		goto K
	}
	P = l2
L:
	ao = Fn9463(m, O, P, z)
	a = m.M
	Q = base.B2i32(ao == 0)
H:
	if Q == 0 {
		goto C
	}
	ac = n
	ad = 0
	goto x
B:
	if u(o) < u(c) {
		x = o
		goto h
	}
	aj = base.I32_rem_u_s(o, c)
	x = aj
	goto h
D:
	z = ak
	goto E
F:
	N = al
	goto G
I:
	O = am
	goto J
K:
	P = an
	goto L
c:
	ay = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
d:
	return
n:
	T = Fn9036(m, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9706628
	Fn9040(m, T, 9706744, 3542)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto d
o:
	as = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	if as != 0 {
		m.ExcPending = 1
		goto c
	}
	m.G0 = w
	at = Fn9042(m, i(aT))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	goto p
i:
	goto d
t:
	aB = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < aC {
		goto M
	}
	aD = *I(p.Add(a, v(u(e))+44))
	aE = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
M:
	aF = i(*S(p.Add(a, v(u(e))+43)))
	if -1 < aF {
		goto N
	}
	aG = *I(p.Add(a, v(u(e))+32))
	aH = *I(p.Add(a, v(u(e))+40))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
N:
	aI = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < aI {
		goto O
	}
	aJ = *I(p.Add(a, v(u(e))+12))
	aK = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
O:
	aL = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aL {
		goto P
	}
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
P:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto d
r:
	W = U
	goto s
u:
	if !(u(k) <= u(g)) {
		l = k
		s = g
		goto b
	}
	aO = base.I32_rem_u_s(g, k)
	l = k
	s = aO
	goto b
v:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aR
	*I(p.Add(a, u(C))) = d
	goto e
w:
	if u(t) < u(l) {
		D = t
		goto f
	}
	aQ = base.I32_rem_u_s(t, l)
	D = aQ
	goto f
}
func Fn22481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, c, e, R, T, U, V, W, X, l, Y, Z, aa, ab, ac, ad i
	var n, ae, af, ag, ah, f, o, ai, aj, ak, al, am, an, g, q, ao i
	var ap, aq, ar, as, at, r, au, av, s, aw, ax, t, ay, az, aA, aB i
	var aC, w, x, y, z, aD, aE, aF, A, h, aG, aH, aI, aJ, aK, aL i
	var aM, C, aN, aO, aP, aQ, aR, aS, E, aT, aU, aV, F, G, aW, aX i
	var H, K, aY, L, aZ, a0, a1, N, a2, a3, a4, a5, O, a6, a7, a8 i
	var a9, ba, bb, P, bc, bd, be i
	var bf, bg d
	var bh, bi j
	_, _, _, _, _, _ = W, aa, aA, aI, aL, a3
	Q = m.G0
	c = Q - 48
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	R = Fn14572(m, l3, 392301, 239549)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 56, 4)))
	W = Fn21535(m, R, 37170, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(e))+36))
	if l == 0 {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	aa = Fn21535(m, l3, 372859, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if af != 1 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ah = *I(p.Add(a, v(u(e))+8))
	f = 0
	o = base.B2i32(ah != f) << 3
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 10214256, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 10214260, 4)))
	Fn20661(m, ag, 376434, ai, aj, f, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*B(p.Add(a, u(l3))))
	if al != 1 {
		goto b
	}
	am = *I(p.Add(a, v(u(l3))+4))
	an = *I(p.Add(a, v(u(e))+24))
	g = 0
	q = base.B2i32(an != g) << 3
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10214256, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10214260, 4)))
	Fn20661(m, am, 376393, ao, ap, g, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = i(*B(p.Add(a, u(l3))))
	if ar != 1 {
		goto b
	}
	as = *I(p.Add(a, v(u(l3))+4))
	at = i(*B(p.Add(a, v(u(e))+32)))
	r = at << 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 10214256, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 10214260, 4)))
	s = 0
	Fn20661(m, as, 376415, au, av, s, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, u(l3))))
	if ax != 1 {
		goto b
	}
	bf = *D(p.Add(a, v(u(l1))+56))
	t = Fn20668(m, l3, 102480, bf)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if az != 1 {
		goto b
	}
	bg = *D(p.Add(a, v(u(l1))+64))
	aA = Fn20668(m, t, 61765, bg)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *I(p.Add(a, v(u(e))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 52, 4)))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	y = l0 + 6936
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if z == x {
		goto d
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aD == 0 {
		goto d
	}
	Fn20658(m, c+8, y, 0, 116054, 128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	aF = *I(p.Add(a, v(u(l1))+104))
	if aF == 0 {
		goto h
	}
	A = 0
	h = w
i:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 4)))
	aI = Fn17265(m, c+8, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto j
	}
	C = A + 1
	aN = *I(p.Add(a, v(u(l1))+104))
	if u(C) < u(aN) {
		A = C
		h = h + 24
		goto i
	}
h:
	aO = i(*B(p.Add(a, v(u(c))+8)))
	if aO&1 == 0 {
		goto k
	}
	aP = *I(p.Add(a, v(u(c))+12))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aR = i(*B(p.Add(a, v(u(c))+10)))
	aS = i(*B(p.Add(a, v(u(c))+9)))
	if aS != 0 {
		goto l
	}
	E = 2
m:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 10214465, 1))))
	Fn20663(m, aP, aQ, aR, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto n
	}
k:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[13]))), 0, 4)))
	if G == F {
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aW == 0 {
		goto e
	}
	Fn20658(m, c+32, y, 0, 157819, 128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if H == 0 {
		goto f
	}
	K = 0
	*B(p.Add(a, v(u(c))+24)) = b(K)
	*I(p.Add(a, v(u(c))+20)) = K
	*J(p.Add(a, v(u(c))+8)) = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+16)) = aY
	L = 0
	Fn22562(m, c+32, L, c+8, H, w, L)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto o
	}
	a5 = i(*B(p.Add(a, v(u(c))+24)))
	if a5 != 1 {
		goto f
	}
	O = 0
	*I(p.Add(a, v(u(c))+20)) = O
	*B(p.Add(a, v(u(c))+24)) = b(O)
	a6 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a6)
	a = m.M
f:
	a7 = i(*B(p.Add(a, v(u(c))+32)))
	if a7&1 == 0 {
		goto p
	}
	a8 = *I(p.Add(a, v(u(c))+36))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ba = i(*B(p.Add(a, v(u(c))+34)))
	bb = i(*B(p.Add(a, v(u(c))+33)))
	if bb != 0 {
		goto q
	}
	P = 2
r:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 10214465, 1))))
	Fn20663(m, a8, a9, ba, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto s
	}
p:
	m.G0 = c + 48
	return
a:
	return
g:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if ac != 1 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	n = 0
	Fn20661(m, ad, 372859, 308417, 4, n, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
j:
	aK = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn10058(m, c+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = 3
	goto m
o:
	a0 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if a1 != 1 {
		goto t
	}
	N = 0
	*I(p.Add(a, v(u(c))+20)) = N
	*B(p.Add(a, v(u(c))+24)) = b(N)
	a2 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a2)
	a = m.M
t:
	a3 = Fn10058(m, c+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = 3
	goto r
}
func Fn25847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, F, G, H, h, c, j, J, K, L, k, N, O i
	var P, Q, R, S, T, U, V, l, n, W, o, d, X, Y, q, r i
	var s, Z, t, e, aa, ab, w, x, y, ac, z, f, ad, ae, A, g i
	var af, ag i
	_ = K
	C = m.G0
	b = C - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch D {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18:
		goto d
	case 12:
		goto e
	default:
		h = 0
	}
f:
	c = h
g:
	if c == 0 {
		goto h
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4)))
	J = Fn9478(m, j)
	a = m.M
	K = Fn7953(m, l1, j, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	k = i(*B(p.Add(a, u(l0))))
	if 3 < u((k+-25)&255) {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	O = *I(p.Add(a, v(u(l0))+96))
	Fn7959(m, l1, 40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn25847(m, O, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn7959(m, l1, 44)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn25847(m, N, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn7959(m, l1, 41)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	h = H
	goto f
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	c = G
	goto g
a:
	return
i:
	switch k + -13 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		goto b
	case 16, 17, 18, 20, 22, 23, 25, 26, 27, 28, 30, 31, 32:
		goto m
	case 19:
		goto n
	case 29:
		g = 100
	}
c:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4)))
	Fn25848(m, af, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	g = 96
	goto c
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if y == 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(x))+4))
	z = y << 2
	f = ac
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25848(m, ad, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = z + -4
	if A != 0 {
		z = A
		f = f + 4
		goto o
	}
	goto b
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if s == 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(r))+4))
	t = s << 2
	e = Z
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25848(m, aa, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = t + -4
	if w != 0 {
		t = w
		e = e + 4
		goto p
	}
	goto b
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n == 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l))+4))
	o = n << 2
	d = W
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn25848(m, X, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = o + -4
	if q != 0 {
		o = q
		d = d + 4
		goto q
	}
	goto b
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn25848(m, U, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 108
	goto c
}
func Fn25848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, J, K, L, k, d, b, l, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, n, o, ac, e, q, ad, ae, r i
	var s, t, af, f, w, ag, ah, x, y, z, ai, g, A, aj, ak, C i
	var h, al, c, am, an, ao, ap, aq, D, j, E, F, ar, as, at, au i
	_ = at
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch G {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18:
		goto f
	case 12:
		goto g
	default:
		k = 0
	}
h:
	d = k
i:
	if d != 0 {
		E = d
		goto d
	}
	b = l0
j:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 3 < u((l+-25)&255) {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	O = *I(p.Add(a, v(u(b))+96))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn7959(m, P, 40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	Fn25847(m, O, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l1)))
	Fn7959(m, T, 44)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l1)))
	Fn25847(m, N, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l1)))
	Fn7959(m, X, 41)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 232, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	as = Fn9478(m, F)
	a = m.M
	at = Fn7953(m, ar, F, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = L
	goto h
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 24, 4)))
	d = K
	goto i
l:
	E = j
	goto d
k:
	switch l + -13 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		h = 96
		goto c
	case 19:
		goto p
	case 22:
		goto q
	case 29:
		goto r
	}
b:
	return
a:
	return
e:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch am {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18:
		goto s
	case 12:
		goto t
	default:
		D = 0
	}
u:
	j = D
v:
	if j == 0 {
		b = c
		goto j
	}
	goto l
c:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	c = al
	goto e
o:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(y))+4))
	g = ai
	A = z << 2
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25848(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = A + -4
	if C != 0 {
		g = g + 4
		A = C
		goto w
	}
	goto b
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(s))+4))
	f = af
	w = t << 2
x:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25848(m, ag, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		f = f + 4
		w = x
		goto x
	}
	goto b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(n))+4))
	e = ac
	q = o << 2
y:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25848(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = q + -4
	if r != 0 {
		e = e + 4
		q = r
		goto y
	}
	goto b
r:
	h = 100
	goto c
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	c = ab
	goto e
p:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn25848(m, Z, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = 108
	goto c
s:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	D = aq
	goto u
t:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	j = ap
	goto v
}
func Fn25977(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, Y, Z, y, z, aa, d, A, r i
	var ab, C, ac, ad, D, e, ae, af, ag, ah, ai, aj, ak, al, E, am i
	var F, an, s, G, ao, ap, aq, n, ar, t, as, at, au, f, av, aw i
	var ax, K, ay, az, aA, aB, o, aC, w, aD, aE, aF, g, aG, aH, aI i
	var aJ, L, aK, aL, aM, q, aN, x, aO, aP, aQ, k, aR, aS, aT, aU i
	var aV, l i
	var N, aW, O, P j
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 116, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 12 {
		l = l0
		goto b
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 672, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 15 {
		l = l0
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if y != 14814388 {
		goto g
	}
	z = Fn9798(m, 168)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	l = 0
b:
	m.G0 = c + 16
	return l
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = c + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 116, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 12 {
		goto d
	}
	ai = *I(p.Add(a, u(e)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 672, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 14 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if E == F {
		goto c
	}
	an = m.G1
	s = E
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ao = Fn25978(m, l0, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto e
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(an+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, v(u(n))+4))
	if u(ar-t) < 8 {
		goto j
	}
	*I(p.Add(a, v(u(n))+4)) = t + 8
	f = t
k:
	if f != 0 {
		goto l
	}
	av = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 0
e:
	K = *I(p.Add(a, u(s)))
	if K != F {
		s = K
		goto i
	}
c:
	aJ = *I(p.Add(a, v(u(c))+4))
	if aJ == 14814388 {
		l = l0
		goto b
	}
	L = Fn25979(m, l0, c+4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	aL = m.G1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	x = *I(p.Add(a, v(u(q))+4))
	if u(aN-x) < 8 {
		goto m
	}
	*I(p.Add(a, v(u(q))+4)) = x + 8
	k = x
n:
	if k != 0 {
		goto o
	}
	aR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = 0
f:
	aU = Fn25244(m, c+4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = aU
	goto b
h:
	N = 0
	d = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = N
	A = 1
	*I(p.Add(a, v(u(d))+136)) = A
	*B(p.Add(a, v(u(d))+132)) = b(A)
	r = 0
	*I(p.Add(a, v(u(d))+128)) = r
	*I(p.Add(a, v(u(d))+112)) = r
	ab = 8
	*B(p.Add(a, v(u(d))+98)) = b(ab)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(r)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = N
	aW = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	O = aW * 21
	if base.I32_wrap_i64(j(v(O)>>32)) != 0 {
		goto p
	}
	C = base.I32_wrap_i64(O)
q:
	*I(p.Add(a, v(u(d))+80)) = C
	ac = 8
	*B(p.Add(a, v(u(d))+98)) = b(ac)
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(ad)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	P = 0
	*J(p.Add(a, v(u(d))+144)) = P
	D = 1
	*I(p.Add(a, v(u(d))+80)) = D
	*H(p.Add(a, v(u(d))+103)) = h(D)
	*I(p.Add(a, u(d))) = 9756752
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = P
	l = d
	goto b
p:
	C = -1
	goto q
d:
	ay = Fn25978(m, l0, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto c
	}
	aA = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	w = *I(p.Add(a, v(u(o))+4))
	if u(aC-w) < 8 {
		goto r
	}
	*I(p.Add(a, v(u(o))+4)) = w + 8
	g = w
s:
	if g != 0 {
		goto t
	}
	aG = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = 0
	goto c
j:
	as = Fn52150(m, n, 8)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		f = as
		goto k
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = G
	aw = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f
	ax = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = ax + 1
	goto e
r:
	aD = Fn52150(m, o, 8)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		g = aD
		goto s
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
	aH = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = g
	aI = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = aI + 1
	goto c
m:
	aO = Fn52150(m, q, 8)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		k = aO
		goto n
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = L
	aS = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = k
	*I(p.Add(a, v(u(c))+8)) = k
	aT = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = aT + 1
	goto f
}
func Fn27039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, j, at, au, r, av, E, F, G, g, c, d, s, b, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, H, aM i
	var aN, J, aO, K, L, N, aP, aQ, O, aR, aS, aT, t, P, aU, aV i
	var w, aW, Q, R, x, h, T, k, aX, aY, aZ, a0, U, y, z, V i
	var a1, a2, W, a3, a4, a5, X, a6, a7, A, a8, a9, ba, Y, bb, bc i
	var bd, be, bf, Z, bg, bh, aa, bi, bj, bk, ab, bl, bm, B, bn, bo i
	var bp, ac, bq, br, bs, bt, ad, ae, bu, bv, bw, bx, C, af, l, by i
	var ag, ah, ai, aj, bz, bA, ak, bB, bC, bD, D, n, bE, bF, al, am i
	var bG, bH, an, bI, bJ, bK, ao, bL, bM, f, e, ap, o, bN, aq, ar i
	var q i
	_, _, _ = by, bF, bN
	as = m.G0
	j = as - 16
	m.G0 = j
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 304, 4)))
	r = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if E != F {
		goto d
	}
	q = 0
c:
	m.G0 = j + 16
	return q
d:
	G = 0
	g = E
	c = G
	d = G
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = s + 32
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 116, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 4 {
		f = c
		e = d
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 116, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 5 {
		f = c
		e = d
		goto b
	}
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 52, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		f = c
		e = d
		goto b
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 124, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	if aK != 4 {
		goto f
	}
	if H&2 == 0 {
		f = c
		e = d
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 104, 4)))
	J = m.T0[aN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = *I(p.Add(a, u(J)))
	N = K - L
	aP = *I(p.Add(a, u(b)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 168, 4)))
	O = m.T0[aQ].(func(*base.Module, i) i)(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	aT = *I(p.Add(a, u(O)))
	if u(aS-aT) < u(N) {
		f = c
		e = d
		goto b
	}
	t = N >> 2
	P = 0
	aU = *I(p.Add(a, u(b)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 168, 4)))
	w = m.T0[aV].(func(*base.Module, i) i)(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if Q == R {
		ai = P
		goto g
	}
	x = P
	h = Q
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = T + 4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 56, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, k)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		C = x
		goto i
	}
	if K != L {
		goto j
	}
	ae = 0
k:
	if ae == t {
		f = c
		e = d
		goto b
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 72, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, k)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		f = c
		e = d
		goto b
	}
	C = x + 1
i:
	af = h + 4
	l = *I(p.Add(a, v(u(w))+4))
	by = base.B2i32(h == l)
	if h == l {
		goto l
	}
	ag = af
m:
	if h == l {
		goto n
	}
	ah = af
o:
	if ah != R {
		x = C
		h = ag
		goto h
	}
	ai = C
g:
	if ai != t {
		f = c
		e = d
		goto b
	}
	if s != 0 {
		goto p
	}
	aj = 0
q:
	q = aj
	goto c
a:
	return 0
r:
	q = e
	goto c
b:
	ap = g + 4
	o = *I(p.Add(a, v(u(r))+4))
	bN = base.B2i32(g == o)
	if g == o {
		goto s
	}
	aq = ap
t:
	if g == o {
		goto u
	}
	ar = ap
v:
	if ar != F {
		g = aq
		c = f
		d = e
		goto e
	}
	goto r
f:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 104, 4)))
	ak = m.T0[bA].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	bD = *I(p.Add(a, u(ak)))
	D = bC - bD
	if H&4 == 0 {
		goto w
	}
	n = Fn27041(m, D>>2, j+12, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = base.B2i32(u(c) < u(n))
	if u(c) < u(n) {
		goto x
	}
	al = c
y:
	if u(c) < u(n) {
		goto z
	}
	am = d
A:
	f = al
	e = am
	goto b
j:
	U = 0
	y = U
	z = U
B:
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 20, 4)))
	W = m.T0[a2].(func(*base.Module, i) i)(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+-48)), 0, 4)))
	X = W + a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	A = m.T0[a7].(func(*base.Module, i) i)(m, X)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if ba < 0 {
		goto C
	}
	Y = A
D:
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 104, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bf+y)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	aa = m.T0[bh].(func(*base.Module, i) i)(m, Z+4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+-48)), 0, 4)))
	ab = aa + bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 20, 4)))
	B = m.T0[bm].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if bp < 0 {
		goto E
	}
	ac = B
F:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 112, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 32, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i) i)(m, V, Y, ac)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		ae = z
		goto k
	}
	ad = z + 1
	if t != ad {
		y = y + 4
		z = ad
		goto B
	}
	f = c
	e = d
	goto b
C:
	Y = a9
	goto D
E:
	ac = bo
	goto F
l:
	ag = h
	goto m
n:
	ah = l
	goto o
p:
	aj = b
	goto q
w:
	bG = *I(p.Add(a, u(b)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 168, 4)))
	an = m.T0[bH].(func(*base.Module, i) i)(m, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	bK = *I(p.Add(a, u(an)))
	if u(bJ-bK) < u(D) {
		f = c
		e = d
		goto b
	}
	ao = D >> 2
	bL = Fn27041(m, ao, j+12, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == ao {
		q = b
		goto c
	}
	f = c
	e = d
	goto b
x:
	al = n
	goto y
z:
	am = b
	goto A
s:
	aq = g
	goto t
u:
	ar = o
	goto v
}
func Fn27271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, T, c, r, V, W, X, Y, Z, aa, ab, y, ac, ad, ae, af i
	var ag, ah, z, ai, aj, ak, al, am, an, A, ao, ap, aq, ar, as, at i
	var au, av, g, aw, C, ax, ay, az, s, aA, D, E, F, aB, aC, e i
	var t, aD, h, G, aE, H, K, aF, aG, aH, aI, aJ, aK, l, w, aL i
	var aM, aN, aO, d, f, L, n, N, aP, O, aQ, o, q, P, aR, aS i
	var aT, x, aU, aV, Q, aW, aX, aY, R, aZ i
	var a0, a1, a2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = X, aa, ad, ag, aj, am, ap, ar, au, ay, aB, aF, aH
	S = 0
	T = m.G0
	c = T - 304
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = l3
	*B(p.Add(a, v(u(c))+296)) = b(S)
	*I(p.Add(a, v(u(c))+292)) = l2
	*I(p.Add(a, v(u(c))+288)) = 15078284
	*I(p.Add(a, v(u(c))+280)) = l1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4320, 4)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6204, 8)))
	a1 = *J(p.Add(a, v(u(l0))+v(k[14])))
	*U(p.Add(a, v(u(c))+8)) = u(a1)
	*J(p.Add(a, u(c))) = base.I64_rotl(a0, j(32))
	V = Fn9423(m, c+16, 256, 49648, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+284)) = 0
	X = Fn28764(m, c+280, c+16, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+3408))
	if Z == 0 {
		goto e
	}
	aa = Fn9813(m, c+280, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+3404))
	ac = Fn9478(m, y)
	a = m.M
	ad = Fn28764(m, c+280, y, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	af = *I(p.Add(a, v(u(l0))+3428))
	if af == 0 {
		goto f
	}
	ag = Fn9813(m, c+280, 32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+3424))
	ai = Fn9478(m, z)
	a = m.M
	aj = Fn28764(m, c+280, z, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	al = *I(p.Add(a, v(u(l0))+3384))
	if al == 0 {
		goto g
	}
	am = Fn9813(m, c+280, 32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+3384))
	ao = Fn9478(m, A)
	a = m.M
	ap = Fn28764(m, c+280, A, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	if r == 0 {
		goto h
	}
	ar = Fn9813(m, c+280, 32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9478(m, r)
	a = m.M
	au = Fn28764(m, c+280, r, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	g = l0 + 3156
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aw&15 != 0 {
		goto i
	}
	C = 0
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if ax == C {
		goto j
	}
i:
	ay = Fn9547(m, g, 0)
	a = m.M
j:
	az = *I(p.Add(a, v(u(l0))+1032))
	if az == 0 {
		goto k
	}
	s = l0 + 1036
	if l3 == 0 {
		E = s
		goto l
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(l3) < u(aA) {
		goto m
	}
	D = s
n:
	E = D
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aB = Fn9813(m, c+280, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+1032))
	t = *I(p.Add(a, v(u(l0))+1036))
	if u(t) <= u(F) {
		K = t
		goto o
	}
	aD = *I(p.Add(a, v(u(l0))+1736))
	h = e
p:
	G = Fn65626(m, aD, h, e+t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if G == 0 {
		goto q
	}
	H = h + G
	if u(H-e) <= u(F) {
		h = H
		goto p
	}
q:
	K = h - e
o:
	aF = Fn28764(m, c+280, e, K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	aH = Fn9550(m, g)
	a = m.M
	aI = Fn11009(m, c+280)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == l1 {
		goto r
	}
	aK = *I(p.Add(a, v(u(l0))+1736))
	l = *I(p.Add(a, v(u(c))+284))
	w = *I(p.Add(a, v(u(c))+280))
	if w != 0 {
		goto s
	}
	d = 0
	f = l
c:
	L = l2 + -1
	if u(f) <= u(L) {
		o = d
		q = f
		goto t
	}
	n = d
u:
	N = Fn65626(m, aK, n, d+f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if N == 0 {
		goto v
	}
	O = n + N
	if u(O-d) <= u(L) {
		n = O
		goto u
	}
v:
	aQ = *I(p.Add(a, v(u(c))+280))
	o = aQ
	q = n - d
t:
	if o != 0 {
		goto w
	}
	x = 0
d:
	if q == 0 {
		goto x
	}
	base.MemoryCopy(m, l1, x, q)
x:
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))) = b(aU)
r:
	aV = i(*B(p.Add(a, v(u(c))+296)))
	if aV != 1 {
		goto y
	}
	Q = 0
	*I(p.Add(a, v(u(c))+292)) = Q
	*B(p.Add(a, v(u(c))+296)) = b(Q)
	aW = *I(p.Add(a, v(u(c))+280))
	Fn9058(m, aW)
	a = m.M
y:
	m.G0 = c + 304
	return l1
b:
	return 0
a:
	aX = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))))
	if aY != 1 {
		goto z
	}
	R = 0
	*I(p.Add(a, v(u(c))+292)) = R
	*B(p.Add(a, v(u(c))+296)) = b(R)
	aZ = *I(p.Add(a, v(u(c))+280))
	Fn9058(m, aZ)
	a = m.M
z:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
m:
	D = c + 300
	goto n
s:
	aL = *I(p.Add(a, v(u(c))+292))
	if u(aL) <= u(l) {
		d = w
		f = l
		goto c
	}
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+l)), 0, 1))) = b(aM)
	aN = *I(p.Add(a, v(u(c))+284))
	aO = *I(p.Add(a, v(u(c))+280))
	d = aO
	f = aN
	goto c
w:
	P = *I(p.Add(a, v(u(c))+284))
	aR = *I(p.Add(a, v(u(c))+292))
	if u(aR) <= u(P) {
		x = o
		goto d
	}
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+P)), 0, 1))) = b(aS)
	aT = *I(p.Add(a, v(u(c))+280))
	x = aT
	goto d
}
func Fn27323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, L, b, c, h, N, O, l, P, d, Q, R, T, V, W, X i
	var Y, Z, aa, n, e, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak i
	var al, am, q, an, ao, ap, aq, ar, r, as, at, s, au, av, t, aw i
	var ax, ay, az, f, w, aA, aB, aC, aD, aE, aF, x, aG, aH, y, aI i
	var z, A, aJ, C, aK, aL, aM, aN, aO, aP, aQ, aR, D, aS, E, aT i
	var F, aU, aV, aW, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, H, a9, ba, bb i
	var bc, bd, be, bf, K, bg, bh j
	_, _, _, _, _, _, _, _, _, _, _, _ = V, X, Z, ad, ai, ao, aL, aO, aQ, aV, aZ, a2
	g = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h == g {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if N == 0 {
		goto g
	}
	Fn20658(m, b, l0, 1, 255926, 128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if P == 0 {
		goto j
	}
	d = *I(p.Add(a, v(u(l1))+220))
	if d == 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R == 0 {
		goto h
	}
	T = i(*B(p.Add(a, u(b))))
	if T&1 == 0 {
		goto e
	}
	V = Fn20670(m, b, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1712, 4)))
	if n == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if e == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ab == 0 {
		goto c
	}
	ac = i(*B(p.Add(a, u(b))))
	if ac&1 == 0 {
		goto c
	}
	bc = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))))
	ad = Fn20666(m, b, 265187, bc)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = i(*B(p.Add(a, u(b))))
	if af&1 == 0 {
		goto i
	}
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))))
	o = Fn20667(m, b, 131001, bd)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ah != 1 {
		goto i
	}
	be = j(*U(p.Add(a, v(u(c))+304)))
	ai = Fn20667(m, o, 329737, be)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 372, 4)))
	if al != 0 {
		goto k
	}
	K = 0
l:
	q = 1
	an = i(*B(p.Add(a, u(b))))
	if an&q == 0 {
		goto m
	}
	ao = Fn20667(m, b, 329646, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	aq = *I(p.Add(a, v(u(l1))+200))
	if aq != 0 {
		r = q
		goto n
	}
	ar = *I(p.Add(a, v(u(l1))+184))
	r = base.B2i32(ar != 0)
n:
	as = i(*B(p.Add(a, u(b))))
	if as&1 == 0 {
		goto f
	}
	at = *I(p.Add(a, v(u(b))+4))
	s = r << 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 10214256, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 10214260, 4)))
	t = 0
	Fn20661(m, at, 76966, au, av, t, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, u(b))))
	if ax&1 == 0 {
		goto f
	}
	ay = *I(p.Add(a, v(u(b))+4))
	az = *I(p.Add(a, v(u(l1))+228))
	f = 0
	w = base.B2i32(az != f) << 3
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 10214256, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 10214260, 4)))
	Fn20661(m, ay, 101819, aA, aB, f, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*B(p.Add(a, u(b))))
	if aD&1 == 0 {
		goto f
	}
	aE = *I(p.Add(a, v(u(b))+4))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 1))))
	x = aF << 3
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 10214256, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 10214260, 4)))
	y = 0
	Fn20661(m, aE, 145667, aG, aH, y, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	if A == z {
		C = z
		goto o
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = aJ
o:
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17818896, 4)))
	if C != aK {
		goto p
	}
	aL = Fn14572(m, b, 278844, 1452408)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 1))))
	if aN&1 == 0 {
		goto q
	}
	aO = Fn14572(m, b, 99314, 482280)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	a4 = i(*B(p.Add(a, u(b))))
	if a4&1 == 0 {
		goto r
	}
	a5 = *I(p.Add(a, v(u(b))+4))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	a7 = i(*B(p.Add(a, v(u(b))+2)))
	a8 = i(*B(p.Add(a, v(u(b))+1)))
	if a8 != 0 {
		goto s
	}
	H = 2
t:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 10214465, 1))))
	Fn20663(m, a5, a6, a7, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto u
	}
r:
	m.G0 = b + 16
	return
b:
	return
a:
	a1 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn10058(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto b
j:
	Z = Fn14572(m, b, 418209, 414202)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
h:
	X = Fn14572(m, b, 418209, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
k:
	am = *I(p.Add(a, v(u(l1))+160))
	bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))))
	K = bf
	goto l
p:
	D = 0
	aS = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 320, 4)))
	if E == D {
		F = D
		goto v
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	F = aT
v:
	aU = *I(p.Add(a, k[15]))
	if F != aU {
		goto w
	}
	aV = Fn14572(m, b, 278844, 420272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
q:
	aQ = Fn14572(m, b, 99314, 460706)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
w:
	G = Fn14572(m, b, 278844, 1426478)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aY != 1 {
		goto d
	}
	bg = *J(p.Add(a, v(u(c))+288))
	aZ = Fn20667(m, G, 375786, bg)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = 3
	goto t
}
func Fn27711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, l, X, Y, Z, aa, G, ab, ac, H, ad, ae, n, af, ag i
	var ah, ai, aj, ak, al, am, an, o, ao, K, q, ap, L, aq, ar, d i
	var as, at, r, N, au, s, O, e, P, t, av, aw, ax, Q, f, ay i
	var w, x, az, aA, y, R, g, S, z, T, A, aB, C, D, aC, E i
	var F, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var U, aS, aT, V, aU, h i
	var aV, aW, aX j
	_, _, _ = aF, aI, aK
	W = m.G0
	c = W - 176
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l == 0 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 244, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if Z != 0 {
		h = 1
		goto b
	}
j:
	G = 0
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if ab != 0 {
		h = G
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 17820752, 1))))
	if ac&1 != 0 {
		h = G
		goto b
	}
	H = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = H
	*I(p.Add(a, v(u(c))+80)) = H
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(ad)
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+84)) = ae
	*I(p.Add(a, v(u(c))+76)) = c + 96
	n = *I(p.Add(a, v(u(l2))+4))
	if n == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 144, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, n, c+76)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	o = aj
l:
	*I(p.Add(a, v(u(c))+68)) = o
	ao = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = ao
	K = 0
	q = Fn14657(m, K, c+68, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	aq = Fn14661(m, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto f
	}
	d = Fn9626(m, c+44)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	N = Fn64572(m, at, 65536, r, r)
	a = m.M
	if N == r {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 2
m:
	au = *I(p.Add(a, u(d)))
	s = 0
	O = Fn64572(m, au, 2, s, s)
	a = m.M
	if O == s {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 10036
n:
	e = 0
o:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[16]))), 0, 1))))
	if P == 47 {
		goto g
	}
	if P == 92 {
		goto g
	}
	e = e + -1
	goto o
b:
	m.G0 = c + 176
	return h
d:
	return 0
e:
	aT = i(*B(p.Add(a, v(u(c))+92)))
	if aT != 1 {
		goto p
	}
	V = 0
	*I(p.Add(a, v(u(c))+88)) = V
	*B(p.Add(a, v(u(c))+92)) = b(V)
	aU = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aU)
	a = m.M
p:
	h = 0
	goto b
a:
	aQ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if aR != 1 {
		goto q
	}
	U = 0
	*I(p.Add(a, v(u(c))+88)) = U
	*B(p.Add(a, v(u(c))+92)) = b(U)
	aS = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aS)
	a = m.M
q:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto d
k:
	*J(p.Add(a, v(u(c))+60)) = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 128, 4)))
	aV = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(c))+32)) = aV
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, l0, l1, c+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = am
	goto l
f:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 195, 1))))
	if aM&1 == 0 {
		goto r
	}
	aN = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, u(c))) = aN
	Fn52178(m, 6122, 0, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	Fn26325(m, 0, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
g:
	t = 0
	if e != -6 {
		f = t
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[17]))), 0, 1))))
	if av != 112 {
		f = t
		goto c
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[18]))), 0, 1))))
	if aw != 108 {
		f = t
		goto c
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
	if ax == 95 {
		goto s
	}
	Q = 0
t:
	f = Q
c:
	if f == 0 {
		goto h
	}
	ay = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, ay, 512, w, w)
	a = m.M
	if x == w {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = f
	az = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = az
h:
	aA = *I(p.Add(a, u(d)))
	y = 0
	R = Fn64572(m, aA, 128, y, y)
	a = m.M
	if R == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 1783
u:
	g = 28
v:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[20]))), 0, 1))))
	if S == 47 {
		goto i
	}
	if S == 92 {
		goto i
	}
	z = -1
	T = g + z
	if T != z {
		g = T
		goto v
	}
	A = z
w:
	aB = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aB, 64, C, C)
	a = m.M
	if D == C {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 27 - A
	*I(p.Add(a, u(D))) = A + 506343
x:
	aC = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, aC, 256, E, E)
	a = m.M
	if F == E {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 20
	*I(p.Add(a, u(F))) = 394860
y:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aE = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+20)) = aE
	*I(p.Add(a, v(u(c))+16)) = aD
	aF = Fn9627(m, d, 10036, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto z
	}
	aK = Fn9629(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
s:
	Q = 305676
	goto t
z:
	aH = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn9629(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
i:
	A = g
	goto w
}
func Fn28850(m *base.Module, l0 int32) int32 {
	a := m.M
	var av, c, g, aw, ax, T, U, ay, d, V, e, C, az, D, aA, W i
	var r, aB, s, aC, f, k, X, aD, Y, l, t, Z, aa, aE, ab, ac i
	var w, E, ad, aF, ae, aG, n, af, aH, F, aI, o, G, ag, ah, K i
	var ai, aj, ak, L, aJ, aK, al, q, am, an, ao, ap, N, aL, aM, O i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, aq i
	var x, P, a2, ar, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, h, Q i
	var bd, be, as, at, y, bf, au, z, R, bg, bh, bi, bj, bk, bl, A i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx j
	_, _ = az, be
	av = m.G0
	c = av - 624
	m.G0 = c
	g = Fn28851(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if g != 0 {
		goto j
	}
	A = 0
c:
	m.G0 = c + 624
	return A
j:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if u(ax) <= 1 {
		goto k
	}
	A = g
	goto c
b:
	return 0
k:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = bn
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = T
	*I(p.Add(a, v(u(c))+112)) = g
	U = 1
	*I(p.Add(a, v(u(c))+108)) = U
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+104)) = ay
	bo = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = bo
	d = c + 80
	V = c + 112
	e = U
	C = T
l:
	az = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	D = e
n:
	if D != 0 {
		goto o
	}
	au = e
	z = 0
	R = g
p:
	if -1 < au {
		goto q
	}
	bg = *I(p.Add(a, v(u(c))+112))
	Fn9058(m, bg)
	a = m.M
q:
	if z == 0 {
		A = R
		goto c
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	m.T0[bi].(func(*base.Module, i))(m, z)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	A = R
	goto c
r:
	bk = *I(p.Add(a, v(u(c))+116))
	bl = *I(p.Add(a, v(u(c))+108))
	e = bl
	C = bk
	goto l
o:
	aA = *I(p.Add(a, v(u(c))+112))
	if e < 0 {
		goto s
	}
	W = V
t:
	r = W + D<<5
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(r+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bq
	br = *J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(r+-32)), 0, 8)))
	*J(p.Add(a, v(u(c))+72)) = bs
	if e < 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+108)) = e + -1
v:
	aB = *I(p.Add(a, v(u(c))+88))
	s = *I(p.Add(a, v(u(c))+72))
	aC = i(*B(p.Add(a, v(u(c))+100)))
	f = 0
w:
	if u(aB) <= u(f) {
		goto r
	}
	k = c + 48
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(f) < u(X) {
		goto x
	}
	aD = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aD)
	*I(p.Add(a, u(k))) = 0
d:
	F = Fn28851(m, c+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aC&255 != 0 {
		goto y
	}
	o = c + 8
	G = *I(p.Add(a, v(u(d))+8))
	if u(f) < u(G) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	N = 10
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 1))) = b(N)
	aL = *I(p.Add(a, v(u(c))+8))
	aM = *I(p.Add(a, v(u(c))+20))
	O = Fn9782(m, c+36, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn28845(m, s, O, F)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto A
	}
	aY = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < aY {
		goto B
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a0 = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
B:
	if aO != 0 {
		goto e
	}
C:
	a1 = i(*B(p.Add(a, v(u(c))+68)))
	if 1 < u(a1) {
		goto D
	}
	aq = *I(p.Add(a, v(u(c))+116))
	x = *I(p.Add(a, v(u(c))+108))
	if x < 0 {
		goto E
	}
	P = x
F:
	a2 = *I(p.Add(a, v(u(c))+120))
	if -1 < x {
		goto G
	}
	ar = a2
H:
	if P != ar {
		h = x
		Q = aq
		goto I
	}
	a3 = Fn28852(m, c+104, P<<1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto e
	}
	bb = *I(p.Add(a, v(u(c))+116))
	bc = *I(p.Add(a, v(u(c))+108))
	h = bc
	Q = bb
I:
	bd = *I(p.Add(a, v(u(c))+112))
	be = base.B2i32(h < 0)
	if h < 0 {
		goto J
	}
	as = V
K:
	if h < 0 {
		goto L
	}
	at = h
M:
	y = as + at<<5
	if h < 0 {
		goto N
	}
	*I(p.Add(a, v(u(c))+108)) = h + 1
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = F
	bv = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = bv
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = bw
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = bx
D:
	f = f + 1
	goto w
m:
	D = C
	goto n
s:
	W = aA
	goto t
u:
	*I(p.Add(a, v(u(c))+116)) = C + -1
	goto v
P:
	bf = *I(p.Add(a, v(u(c))+108))
	au = bf
	z = g
	R = 0
	goto p
x:
	Y = *I(p.Add(a, u(d)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if l != 0 {
		goto Q
	}
	t = 3
R:
	if l != 0 {
		goto S
	}
	Z = 4
T:
	if l != 0 {
		goto U
	}
	aa = 4
V:
	aE = i(*B(p.Add(a, v(u(d))+20)))
	if aE != 0 {
		goto W
	}
	ab = aa * X
X:
	ac = t*f + Z + ab
	w = Y + ac
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	switch E + -4 {
	case 0, 1, 2:
		goto g
	case 3, 4:
		goto Y
	default:
	}
	ad = w + 1
	if l == 0 {
		ae = ad
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	n = aF
Z:
	af = *I(p.Add(a, v(u(d))+12))
	if u(af) < u(n) {
		goto aa
	}
	if u(ac+t) <= u(n) {
		goto ab
	}
aa:
	aH = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aH)
	*I(p.Add(a, u(k))) = 0
	goto d
h:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	n = aG
	goto Z
g:
	Fn28795(m, k, E, w+1, t+-1)
	a = m.M
	goto d
Y:
	if l != 0 {
		goto g
	}
	ae = w + 1
	goto h
Q:
	t = 5
	goto R
S:
	Z = 8
	goto T
U:
	aa = 6
	goto V
W:
	ab = 0
	goto X
ab:
	Fn28796(m, k, E, Y+n, af-n)
	a = m.M
	goto d
e:
	goto P
a:
	a5 = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if -1 < a6 {
		goto ac
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	Fn9058(m, a7)
	a = m.M
ac:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	m.T0[a9].(func(*base.Module, i))(m, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto b
y:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aV = *I(p.Add(a, v(u(s))+8))
	aW = Fn28843(m, s, (aU-aV)>>2, F)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto e
	}
	goto C
z:
	ag = 6
	ah = *I(p.Add(a, u(d)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if K != 0 {
		goto ad
	}
	ai = 4
ae:
	if K != 0 {
		goto af
	}
	aj = 4
ag:
	ak = ai*f + aj
	L = ah + ak
	if K == 0 {
		goto ah
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	al = ag
	q = aJ
	am = 4
	an = 5
ai:
	if u(q) < u(an*G+ak+al*(G-f)) {
		goto i
	}
	ao = *I(p.Add(a, v(u(d))+12))
	if u(ao) < u(q) {
		goto i
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+am)), 0, 2))))
	if u(ap) <= u(ao-q) {
		goto aj
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	N = 10
	goto f
ad:
	ai = ag
	goto ae
af:
	aj = 8
	goto ag
ah:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	al = 4
	q = aK
	am = 2
	an = 3
	goto ai
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = ap
	*I(p.Add(a, u(o))) = ah + q
	N = 2
	goto f
A:
	aQ = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < aR {
		goto ak
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aT = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
E:
	P = aq
	goto F
G:
	ar = 16
	goto H
J:
	as = bd
	goto K
L:
	at = Q
	goto M
N:
	*I(p.Add(a, v(u(c))+116)) = Q + 1
	goto O
}
func Fn28963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, d, ac, ad, z i
	var ae, af, ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, ar, as i
	var A, g, e, at, n, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D i
	var aS, E, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, F, G, H, q i
	var f, r, s, t, w, x, a2, a3, a4, a5, K, h, y, a6, L, a7 i
	var a8, a9, N, O, P, Q, R, b i
	var ba, bb, bc, bd j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *I(p.Add(a, u(l0)))
	aO = Fn28961(m, l2, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aR = *I(p.Add(a, v(u(l0))+4))
	D = Fn28961(m, l2, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	aT = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aT
	*I(p.Add(a, v(u(l0))+4)) = E
	aU = *I(p.Add(a, u(l0)))
	aV = Fn28961(m, l2, E, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	bc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bc, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a4 = Fn28961(m, l2, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = a6
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn28962(m, l0, A, g, e, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l1 + -4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aw = Fn28961(m, l2, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = az
	*I(p.Add(a, u(n))) = ay
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aC = Fn28961(m, l2, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aG = Fn28961(m, l2, B, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = C
	aJ = *I(p.Add(a, u(l0)))
	aK = Fn28961(m, l2, C, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = c
		goto b
	}
	bb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bb, j(32))
	return 1
h:
	Fn28962(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, u(l0)))
	aa = Fn28961(m, l2, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = l1 + -4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	z = Fn28961(m, l2, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ag
	*I(p.Add(a, u(d))) = af
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, u(l0)))
	aj = Fn28961(m, l2, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		b = c
		goto b
	}
	ba = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(ba, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = Fn28961(m, l2, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		b = c
		goto b
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(k))) = W
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		al = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = al
		*I(p.Add(a, u(d))) = l
		return 1
	}
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = am
	an = *I(p.Add(a, u(d)))
	ao = Fn28961(m, l2, an, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(d))) = aq
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		aX = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = aX
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = aY
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = Fn28961(m, l2, aZ, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	bd = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bd, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	a8 = Fn28961(m, l2, K, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn33730(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var g, h, N, ac, s, k, O, ad, ae, af, ag, ah, y, l, P, ai j
	var z, n, Q, aj, ak, c, t, o, R, al, w, q, S, am, aW, aX j
	var aY, aZ, a0, a1, a2, a3, a4, a5, an, ao, a6, a7, a8, a9, ba, bb j
	var bc, bd, be, bf, bg, bh, bi, bj, x, r, T, ap, bk, bl, bm, bn j
	var bo, bp, bq, br, e, f j
	var bs, b, aq, ar, as, at, A, bt, bu, U, au, av, aw, G, V, bv i
	var bw, ax, ay, bx, by, az, aA, aB, aC, B, bz, bA, W, aD, aE, aF i
	var H, X, bB, bC, Y, aG, aH, aI, K, Z, aJ, aK, aL, aM, C, bD i
	var bE, aN, bF, aO, D, aP, bG, aQ, E, aR, bH, aS, F, aa, aT, aU i
	var aV, L, ab i
	var bI, bJ d
	g = 0
	bs = m.G0
	b = bs - 224
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8))) = l2
	*J(p.Add(a, v(u(b))+208)) = l1
	h = -4611967493404098560
	N = l2 & 9223372036854775807
	ac = 9223090561878065152
	if N == ac {
		goto q
	}
	aq = base.B2i32(v(ac) < v(N))
r:
	if aq != 0 {
		at = 1
		goto j
	}
	if base.B2i32(g|l1|(4611404543450677248|N) == 0) == 0 {
		goto s
	}
	A = 0
c:
	if -1 < A {
		goto t
	}
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 14842848, 4)))
	Fn33732(m, bt, 1407524, b+208)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = 9223231299366420480
	f = g
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	m.G0 = b + 224
	return
t:
	s = 0
	k = 4611404543450677248
	U = -1
	O = l2 & 9223372036854775807
	ad = 9223090561878065152
	if O == ad {
		goto u
	}
	au = base.B2i32(v(ad) < v(O))
v:
	if au != 0 {
		G = U
		goto d
	}
	if base.B2i32(s|l1|(4611404543450677248|O) == 0) == 0 {
		goto w
	}
	V = 0
k:
	if V < 1 {
		goto x
	}
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 14842848, 4)))
	Fn33732(m, bv, 1407565, b+208)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
y:
	e = 9223231299366420480
	f = 0
	goto b
j:
	A = at
	goto c
q:
	aq = base.B2i32(l1 != g)
	goto r
s:
	if h&l2 < 0 {
		goto z
	}
	if l2 == h {
		goto A
	}
	ar = base.B2i32(l2 < h)
B:
	if ar == 0 {
		goto C
	}
	A = -1
	goto c
z:
	if l2 == h {
		goto D
	}
	as = base.B2i32(h < l2)
E:
	if as == 0 {
		goto F
	}
	A = -1
	goto c
C:
	A = base.B2i32(l1^g|(l2^h) != 0)
	goto c
A:
	ar = base.B2i32(v(l1) < v(g))
	goto B
F:
	at = base.B2i32(l1^g|(l2^h) != 0)
	goto j
D:
	as = base.B2i32(v(g) < v(l1))
	goto E
a:
	return
x:
	ae = l2 & 9223372036854775807
	af = 9223090561878065152
	if ae == af {
		goto G
	}
	ax = base.B2i32(v(af) < v(ae))
H:
	ag = l2 & 9223372036854775807
	ah = 9223090561878065152
	if ag == ah {
		goto I
	}
	ay = base.B2i32(v(ah) < v(ag))
J:
	if ax|ay == 0 {
		goto K
	}
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 14842848, 4)))
	Fn33732(m, bx, 1407605, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto y
d:
	V = G
	goto k
u:
	au = base.B2i32(l1 != s)
	goto v
w:
	if k&l2 < 0 {
		goto L
	}
	if l2 == k {
		goto M
	}
	av = base.B2i32(l2 < k)
N:
	if av != 0 {
		G = U
		goto d
	}
	V = base.B2i32(l1^s|(l2^k) != 0)
	goto k
L:
	if l2 == k {
		goto O
	}
	aw = base.B2i32(k < l2)
P:
	if aw != 0 {
		G = U
		goto d
	}
	G = base.B2i32(l1^s|(l2^k) != 0)
	goto d
M:
	av = base.B2i32(v(l1) < v(s))
	goto N
O:
	aw = base.B2i32(v(s) < v(l1))
	goto P
K:
	y = -2
	l = -4611967493404098561
	P = l2 & 9223372036854775807
	ai = 9223090561878065152
	if P == ai {
		goto Q
	}
	az = base.B2i32(v(ai) < v(P))
R:
	if az != 0 {
		aC = 1
		goto l
	}
	if base.B2i32(y|l1|(4611404543450677247|P) == 0) == 0 {
		goto S
	}
	B = 0
e:
	if -1 < B {
		goto T
	}
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 14842848, 4)))
	Fn33733(m, bz, 213920)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = -281474976710656
	f = 0
	goto b
G:
	ax = base.B2i32(l1 != 0)
	goto H
I:
	ay = base.B2i32(l1 != 0)
	goto J
T:
	z = -2
	n = 4611404543450677247
	W = -1
	Q = l2 & 9223372036854775807
	aj = 9223090561878065152
	if Q == aj {
		goto U
	}
	aD = base.B2i32(v(aj) < v(Q))
V:
	if aD != 0 {
		H = W
		goto f
	}
	if base.B2i32(z|l1|(4611404543450677247|Q) == 0) == 0 {
		goto W
	}
	X = 0
m:
	if X < 1 {
		goto X
	}
	bB = *I(p.Add(a, base.MemoryEA(m, 0, 14842848, 4)))
	Fn33733(m, bB, 213920)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	e = 9223090561878065152
	f = 0
	goto b
l:
	B = aC
	goto e
Q:
	az = base.B2i32(l1 != 0)
	goto R
S:
	if l&l2 < 0 {
		goto Y
	}
	if l2 == l {
		goto Z
	}
	aA = base.B2i32(l2 < l)
aa:
	if aA == 0 {
		goto ab
	}
	B = -1
	goto e
Y:
	if l2 == l {
		goto ac
	}
	aB = base.B2i32(l < l2)
ad:
	if aB == 0 {
		goto ae
	}
	B = -1
	goto e
ab:
	B = base.B2i32(l1^y|(l2^l) != 0)
	goto e
Z:
	aA = base.B2i32(v(l1) < v(y))
	goto aa
ae:
	aC = base.B2i32(l1^y|(l2^l) != 0)
	goto l
ac:
	aB = base.B2i32(v(y) < v(l1))
	goto ad
X:
	ak = 9223372036854775807
	c = l2 & ak
	t = 0
	o = 4603523244102778880
	Y = -1
	R = c & ak
	al = 9223090561878065152
	if R == al {
		goto af
	}
	aG = base.B2i32(v(al) < v(R))
ag:
	if aG != 0 {
		K = Y
		goto g
	}
	if base.B2i32(t|l1|(4603523244102778880|R) == 0) == 0 {
		goto ah
	}
	Z = 0
n:
	if Z < 0 {
		goto ai
	}
	w = 0
	q = 4611123068473966592
	S = c & 9223372036854775807
	am = 9223090561878065152
	if S == am {
		goto aj
	}
	aJ = base.B2i32(v(am) < v(S))
ak:
	if aJ != 0 {
		aM = 1
		goto o
	}
	if base.B2i32(w|l1|(4611123068473966592|S) == 0) == 0 {
		goto al
	}
	C = 0
h:
	if -1 < C {
		goto am
	}
	Fn33734(m, b+112, l1, l2, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aW = *J(p.Add(a, v(u(b))+120))
	aX = *J(p.Add(a, v(u(b))+112))
	Fn33734(m, b+96, l1, l2^j(-9223372036854775807-1), l3)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aN = b + 80
	aY = *J(p.Add(a, v(u(b))+96))
	aZ = *J(p.Add(a, v(u(b))+104))
	bF = m.G0
	aO = 16
	D = bF - aO
	m.G0 = D
	Fn9591(m, D, aX, aW, aY, aZ^j(-9223372036854775807-1))
	a = m.M
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	a1 = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = a1
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8))) = a0
	m.G0 = D + aO
	a2 = *J(p.Add(a, v(u(b))+80))
	a3 = *J(p.Add(a, v(u(b))+88))
	Fn9602(m, b+64, a2, a3, 0, 4611123068473966592)
	a = m.M
	a4 = *J(p.Add(a, v(u(b))+72))
	a5 = *J(p.Add(a, v(u(b))+64))
	e = a4
	f = a5
	goto b
f:
	X = H
	goto m
U:
	aD = base.B2i32(l1 != 0)
	goto V
W:
	if n&l2 < 0 {
		goto an
	}
	if l2 == n {
		goto ao
	}
	aE = base.B2i32(l2 < n)
ap:
	if aE != 0 {
		H = W
		goto f
	}
	X = base.B2i32(l1^z|(l2^n) != 0)
	goto m
an:
	if l2 == n {
		goto aq
	}
	aF = base.B2i32(n < l2)
ar:
	if aF != 0 {
		H = W
		goto f
	}
	H = base.B2i32(l1^z|(l2^n) != 0)
	goto f
ao:
	aE = base.B2i32(v(l1) < v(z))
	goto ap
aq:
	aF = base.B2i32(v(z) < v(l1))
	goto ar
ai:
	x = 0
	r = 4595641944754880512
	aa = -1
	T = c & 9223372036854775807
	ap = 9223090561878065152
	if T == ap {
		goto as
	}
	aT = base.B2i32(v(ap) < v(T))
at:
	if aT != 0 {
		L = aa
		goto i
	}
	if base.B2i32(x|l1|(4595641944754880512|T) == 0) == 0 {
		goto au
	}
	ab = 0
p:
	if 0 <= ab {
		goto av
	}
	e = l2
	f = l1
	goto b
g:
	Z = K
	goto n
af:
	aG = base.B2i32(l1 != t)
	goto ag
ah:
	if o&c < 0 {
		goto aw
	}
	if c == o {
		goto ax
	}
	aH = base.B2i32(c < o)
ay:
	if aH != 0 {
		K = Y
		goto g
	}
	Z = base.B2i32(l1^t|(c^o) != 0)
	goto n
aw:
	if c == o {
		goto az
	}
	aI = base.B2i32(o < c)
aA:
	if aI != 0 {
		K = Y
		goto g
	}
	K = base.B2i32(l1^t|(c^o) != 0)
	goto g
ax:
	aH = base.B2i32(v(l1) < v(t))
	goto ay
az:
	aI = base.B2i32(v(t) < v(l1))
	goto aA
am:
	an = 0
	ao = 4611404543450677248
	Fn9591(m, b+192, l1, l2, an, ao)
	a = m.M
	aP = b + 176
	bG = m.G0
	aQ = 16
	E = bG - aQ
	m.G0 = E
	Fn9591(m, E, an, ao, l1, l2^j(-9223372036854775807-1))
	a = m.M
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	a7 = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = a7
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8))) = a6
	m.G0 = E + aQ
	a8 = *J(p.Add(a, v(u(b))+192))
	a9 = *J(p.Add(a, v(u(b))+200))
	ba = *J(p.Add(a, v(u(b))+176))
	bb = *J(p.Add(a, v(u(b))+184))
	Fn9595(m, b+160, a8, a9, ba, bb)
	a = m.M
	aR = b + 144
	bc = *J(p.Add(a, v(u(b))+160))
	bd = *J(p.Add(a, v(u(b))+168))
	bH = m.G0
	aS = 16
	F = bH - aS
	m.G0 = F
	bI = Fn9604(m, bc, bd)
	a = m.M
	bJ = Fn9283(m, bI)
	a = m.M
	Fn9596(m, F, bJ)
	a = m.M
	be = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8))) = be
	bf = *J(p.Add(a, u(F)))
	*J(p.Add(a, u(aR))) = bf
	m.G0 = F + aS
	bg = *J(p.Add(a, v(u(b))+144))
	bh = *J(p.Add(a, v(u(b))+152))
	Fn9602(m, b+128, bg, bh, 0, 4611123068473966592)
	a = m.M
	bi = *J(p.Add(a, v(u(b))+136))
	bj = *J(p.Add(a, v(u(b))+128))
	e = bi
	f = bj
	goto b
o:
	C = aM
	goto h
aj:
	aJ = base.B2i32(l1 != w)
	goto ak
al:
	if q&c < 0 {
		goto aB
	}
	if c == q {
		goto aC
	}
	aK = base.B2i32(c < q)
aD:
	if aK == 0 {
		goto aE
	}
	C = -1
	goto h
aB:
	if c == q {
		goto aF
	}
	aL = base.B2i32(q < c)
aG:
	if aL == 0 {
		goto aH
	}
	C = -1
	goto h
aE:
	C = base.B2i32(l1^w|(c^q) != 0)
	goto h
aC:
	aK = base.B2i32(v(l1) < v(w))
	goto aD
aH:
	aM = base.B2i32(l1^w|(c^q) != 0)
	goto o
aF:
	aL = base.B2i32(v(w) < v(l1))
	goto aG
av:
	Fn9602(m, b+48, l1, l2, l1, l2)
	a = m.M
	bk = *J(p.Add(a, v(u(b))+48))
	bl = *J(p.Add(a, v(u(b))+56))
	Fn9602(m, b+32, l1, l2, bk, bl)
	a = m.M
	bm = *J(p.Add(a, v(u(b))+32))
	bn = *J(p.Add(a, v(u(b))+40))
	Fn9595(m, b+16, bm, bn, 0, 4611826755915743232)
	a = m.M
	bo = *J(p.Add(a, v(u(b))+16))
	bp = *J(p.Add(a, v(u(b))+24))
	Fn9591(m, b, l1, l2, bo, bp)
	a = m.M
	bq = *J(p.Add(a, v(u(b))+8))
	br = *J(p.Add(a, u(b)))
	e = bq
	f = br
	goto b
i:
	ab = L
	goto p
as:
	aT = base.B2i32(l1 != x)
	goto at
au:
	if r&c < 0 {
		goto aI
	}
	if c == r {
		goto aJ
	}
	aU = base.B2i32(c < r)
aK:
	if aU != 0 {
		L = aa
		goto i
	}
	ab = base.B2i32(l1^x|(c^r) != 0)
	goto p
aI:
	if c == r {
		goto aL
	}
	aV = base.B2i32(r < c)
aM:
	if aV != 0 {
		L = aa
		goto i
	}
	L = base.B2i32(l1^x|(c^r) != 0)
	goto i
aJ:
	aU = base.B2i32(v(l1) < v(x))
	goto aK
aL:
	aV = base.B2i32(v(x) < v(l1))
	goto aM
}
func Fn36553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var T, b, s, U, t, g, k, w, V, W, x, X, Y, y, z, A i
	var C, Z, l, aa, ab, ac, ad, E, ae, n, af, ag, ah, ai, F, aj i
	var ak, al, G, am, an, ao, c, ap, K, aq, ar, as, at, L, au, av i
	var o, aw, N, ax, ay, az, aA, aB, O, aC, aD, aE, P, aF, aG, aH i
	var aI, aJ, Q, aK, aL, aM, R, aN, aO, aP, aQ, aR, aS, aT, f, aU i
	var e i
	var S, aV, aW, q, r, aX, aY, aZ, a0, a1, a2 d
	var a3 j
	_, _, _ = as, aS, aU
	T = m.G0
	b = T - 160
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if 3 < u(s) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn52178(m, 3037, 0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 1
c:
	m.G0 = b + 160
	return e
g:
	t = *I(p.Add(a, u(l2)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = l0
	if g == k {
		y = s
		z = t
		A = k
		goto h
	}
	w = 1
	V = Fn43026(m, b+156, g, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		e = w
		goto c
	}
	x = *I(p.Add(a, u(l3)))
	if l5 != 0 {
		goto i
	}
	if x == 0 {
		goto j
	}
i:
	X = *I(p.Add(a, v(u(l2))+4))
	Y = *I(p.Add(a, u(l2)))
	y = X
	z = Y
	A = x
h:
	C = Fn36530(m, l0, A, z+4, y+-4, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = C
	if l == 0 {
		E = C
		goto k
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l4)))
	E = ad
k:
	if E != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn52178(m, 3037, 0, b+16)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		e = 1
		goto c
	}
a:
	return 0
d:
	*I(p.Add(a, u(c))) = 10845544
	aU = Fn36556(m, c+4)
	a = m.M
	e = f
	goto c
e:
	f = 1
	goto d
j:
	*I(p.Add(a, v(u(b))+112)) = g
	Fn52178(m, 3548, 0, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = w
	goto c
l:
	S = d(1)
	n = *I(p.Add(a, u(l3)))
	if n != 0 {
		goto m
	}
	q = S
	r = d(1)
f:
	c = Fn36554(m, b+144, q, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, K, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	L = 1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if au != L {
		goto n
	}
	*I(p.Add(a, v(u(b))+32)) = l1
	Fn52178(m, 3037, 0, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	f = L
	goto d
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 108, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		q = S
		r = d(1)
		goto f
	}
	F = *I(p.Add(a, u(l3)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	aV = m.T0[ak].(func(*base.Module, i) d)(m, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l3)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 120, 4)))
	aW = m.T0[an].(func(*base.Module, i) d)(m, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = aV
	r = aW
	goto f
b:
	aR = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10845544
	aS = Fn36556(m, c+4)
	a = m.M
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
n:
	*I(p.Add(a, v(u(b))+120)) = 10845264
	*J(p.Add(a, v(u(b))+136)) = 0
	o = 0
	*H(p.Add(a, v(u(b))+128)) = h(o)
	aw = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(b))+124)) = aw
	N = *I(p.Add(a, u(l4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	az = m.T0[ay].(func(*base.Module, i, i) i)(m, N, b+120)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		f = o
		goto d
	}
	aB = i(*B(p.Add(a, v(u(b))+128)))
	if aB != 1 {
		goto o
	}
	aX = *D(p.Add(a, v(u(b))+136))
	O = *I(p.Add(a, u(l3)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 152, 4)))
	aY = m.T0[aD].(func(*base.Module, i, d) d)(m, O, d(-3.141592653589793))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	P = *I(p.Add(a, u(l3)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 152, 4)))
	aZ = m.T0[aG].(func(*base.Module, i, d) d)(m, P, d(3.141592653589793))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = aZ
	*D(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = aY
	*D(p.Add(a, v(u(b))+56)) = aX
	*I(p.Add(a, v(u(b))+48)) = l1
	Fn52178(m, 3731, 0, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto e
o:
	aJ = i(*B(p.Add(a, v(u(b))+129)))
	if aJ != 1 {
		f = o
		goto d
	}
	a0 = *D(p.Add(a, v(u(b))+136))
	Q = *I(p.Add(a, u(l3)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 152, 4)))
	a1 = m.T0[aL].(func(*base.Module, i, d) d)(m, Q, d(-1.5707963267948966))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	R = *I(p.Add(a, u(l3)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 152, 4)))
	a2 = m.T0[aO].(func(*base.Module, i, d) d)(m, R, d(1.5707963267948966))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = a2
	*D(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = a1
	*D(p.Add(a, v(u(b))+88)) = a0
	*I(p.Add(a, v(u(b))+80)) = l1
	Fn52178(m, 3732, 0, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn40444(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var F, ar, G, s, t, as, at, au, av, H, aw, K, L, N, O, P d
	var Q, ax, ay, az, aA, aB, k d
	var aC, c, R, S, l, aD, aE, n, w, aF, aG, T, U, V, h, x i
	var aH, W, aI, aJ, o, y, aK, q, X, aL, Y, Z, aa, aM, ab, aN i
	var ac, f, ad, ae, af, ag, z, aO, ah, aP, aQ, aR, ai, A, aS, aT i
	var aU, aV, aW, aX, aY, r, C, aZ, aj, a0, a1, E, ak, al, a2, am i
	var g, an, ao, ap i
	var e, a3, a4, a5, a6, aq, a7 j
	_, _, _, _, _ = aK, aQ, aV, aX, aZ
	F = d(0)
	aC = m.G0
	c = aC - 304
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if R == S {
		k = F
		goto b
	}
	l = R
f:
	if l == S {
		goto g
	}
	aD = Fn40489(m, l, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		l = l + 24
		goto f
	}
	k = F
b:
	m.G0 = c + 304
	return k
g:
	n = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	if n == w {
		goto c
	}
	if n+24 != w {
		goto c
	}
	ar = Fn40372(m, n, l1)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		k = ar
		goto b
	}
a:
	return d(0)
c:
	Fn40452(m, c+8, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = c + 176
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = e
	U = c + 160
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 8))) = e
	*J(p.Add(a, v(u(c))+155)) = e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+125)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+141)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+120)) = e
	h = 0
	*B(p.Add(a, v(u(c))+116)) = b(h)
	*I(p.Add(a, v(u(c))+112)) = h
	*J(p.Add(a, v(u(c))+136)) = e
	*J(p.Add(a, v(u(c))+96)) = e
	*J(p.Add(a, v(u(c))+101)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(h)
	*I(p.Add(a, v(u(c))+200)) = h
	*B(p.Add(a, v(u(c))+196)) = b(h)
	*I(p.Add(a, v(u(c))+192)) = h
	*I(p.Add(a, v(u(c))+188)) = V
	*I(p.Add(a, v(u(c))+184)) = V
	a3 = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+213)), 0, 8))) = a3
	a4 = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 205, 8))) = a4
	a5 = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+229)), 0, 8))) = a5
	a6 = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 221, 8))) = a6
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = e
	*J(p.Add(a, v(u(c))+88)) = e
	x = Fn40461(m, c+284, n, w)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aq = 9221120237041090560
	*J(p.Add(a, v(u(c))+272)) = aq
	*J(p.Add(a, v(u(c))+264)) = aq
	*I(p.Add(a, v(u(c))+256)) = 10841320
	G = math.Float64frombits(v(0x7ff8000000000000))
	W = 1
	s = G
	t = G
h:
	aI = Fn40496(m, c+8, c+184)
	a = m.M
	if aI^1 == 0 {
		P = s
		Q = t
		goto d
	}
	aJ = *I(p.Add(a, v(u(c))+56))
	o = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, v(u(c))+24))
	aK = base.B2i32(o == y)
	if o == y {
		goto i
	}
	q = o
j:
	*I(p.Add(a, v(u(c))+244)) = q
	if o == y {
		goto k
	}
	X = c + 20
l:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Y = 1
	*I(p.Add(a, v(u(c))+252)) = Y
	if aL&Y != 0 {
		goto m
	}
	Z = 24
n:
	aa = q + Z
	*I(p.Add(a, v(u(c))+248)) = aa
	Fn40635(m, x, c+244, c+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+248)) = aa
	*I(p.Add(a, v(u(c))+244)) = q
	ab = c + 244
	aN = m.G0
	ac = 48
	f = aN - ac
	m.G0 = f
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = at
	ae = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = ae
	*I(p.Add(a, u(f))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = au
	av = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = av
	H = Fn40483(m, c+256, f, f+24)
	a = m.M
	m.G0 = f + ac
	aw = *D(p.Add(a, v(u(c))+88))
	if (W|base.F64_lt(H, aw))&1 == 0 {
		N = s
		O = t
		goto o
	}
	*D(p.Add(a, v(u(c))+88)) = H
	K = *D(p.Add(a, v(u(c))+264))
	L = *D(p.Add(a, v(u(c))+272))
	ag = c + 96
	z = c + 8
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = aO
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = ah
	aP = *I(p.Add(a, u(z)))
	if ah == aP {
		goto p
	}
	aQ = Fn40497(m, c+104, c+16)
	a = m.M
p:
	aR = m.G0
	ai = 16
	A = aR - ai
	m.G0 = A
	aS = Fn29441(m, c+88, c+296, A+15)
	a = m.M
	m.G0 = A + ai
	if aS != 0 {
		P = K
		Q = L
		goto d
	}
	N = K
	O = L
o:
	Fn40494(m, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	W = 0
	s = N
	t = O
	goto h
d:
	aX = Fn40475(m, x)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+24)) = Q
	*D(p.Add(a, v(u(c))+16)) = P
	*I(p.Add(a, v(u(c))+8)) = 10841320
	base.MemoryCopy(m, c+32, c+96, i(56))
	r = *I(p.Add(a, v(u(c))+40))
	C = *I(p.Add(a, v(u(c))+48))
	aZ = base.B2i32(r == C)
	if r == C {
		goto q
	}
	aj = c + 44
r:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	a1 = *I(p.Add(a, v(u(c))+80))
	if r == C {
		goto s
	}
	E = r
t:
	*I(p.Add(a, v(u(c))+184)) = E
	if a0&1 != 0 {
		goto u
	}
	ak = 24
v:
	*I(p.Add(a, v(u(c))+188)) = E + ak
	al = c + 184
	a2 = m.G0
	am = 48
	g = a2 - am
	m.G0 = g
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = ay
	ao = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = ao
	*I(p.Add(a, u(g))) = ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = aA
	aB = Fn40483(m, c+8, g, g+24)
	a = m.M
	m.G0 = g + am
	k = aB
	goto b
e:
	aU = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn40475(m, x)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
i:
	q = aJ
	goto j
k:
	X = c + 60
	goto l
m:
	Z = 0
	goto n
q:
	aj = c + 84
	goto r
s:
	E = a1
	goto t
u:
	ak = 0
	goto v
}
func Fn41356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, c, t, l, F, e, G, K, L, aq, ar, N, O, as, P, n i
	var w, f, x, q, at, au, av, aw, ax, Q, ay, az, y, aA, R, aB i
	var S, aC, aD, T, z, U, aE, g, aF, aG, V, W, X, aH, A, Y i
	var aI, k, aJ, aK, aL, aM, Z, o, aa, aN, aO, aP, aQ, aR, aS, aT i
	var aU, C, aV, aW, ab, ac, ad, aX, aY, aZ, ae, a0, a1, af, a2, ag i
	var a3, ah, ai, E, aj, a4 i
	var r, ak, al, s, am, an, a5, a6, a7, a8, a9, ba, bb, bc, bd, be j
	var bf, bg, bh j
	var bi, bj, bk, bl, bm, bn, ao, bo, bp d
	_, _ = ay, aV
	ap = m.G0
	c = ap - 272
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = base.I32_div_s(t-l, i(-24))
	if u(F) < 2 {
		goto a
	}
	if t == l {
		goto a
	}
	e = c + 168
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = r
	*J(p.Add(a, v(u(e))+32)) = r
	G = -1
	*I(p.Add(a, v(u(e))+16)) = G
	ak = -1
	*J(p.Add(a, v(u(e))+8)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = r
	*J(p.Add(a, v(u(e))+56)) = r
	K = 10841392
	*I(p.Add(a, v(u(e))+24)) = K
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = al
	*J(p.Add(a, v(u(e))+72)) = ak
	*I(p.Add(a, v(u(e))+48)) = K
	L = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 2))) = h(L)
	*I(p.Add(a, v(u(e))+92)) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(L)
	Fn32850(m, c+192)
	a = m.M
	*J(p.Add(a, u(e))) = al
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 10841392
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bi
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 8)))
	*D(p.Add(a, v(u(c))+152)) = bj
	N = c + 176
	O = c + 192
	as = base.I32_div_s(ar-aq, i(104))
	P = 0
	n = l + -40
	w = P
	f = as
	x = P
	q = 1
f:
	if n+16 != t {
		goto g
	}
	at = *I(p.Add(a, v(u(e))+80))
	if at == 0 {
		y = f
		goto h
	}
	au = i(*B(p.Add(a, v(u(e))+88)))
	if au != 0 {
		Q = f
		goto i
	}
	av = *I(p.Add(a, v(u(l1))+4))
	aw = *I(p.Add(a, u(l1)))
	ax = base.I32_div_s(av-aw, i(104))
	Q = ax
i:
	ay = Fn32845(m, l1, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	y = Q
h:
	aA = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, u(l1)))
	aB = base.I32_div_s(aA-R, i(104))
	if u(aB) <= u(y) {
		goto a
	}
	S = R + y*104
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 88, 1))))
	if aC != 0 {
		goto a
	}
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 97, 1))) = b(aD)
a:
	m.G0 = c + 272
	return
g:
	*I(p.Add(a, v(u(c))+120)) = 10841392
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, v(u(c))+128)) = bk
	T = 8
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(n+T)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = bl
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+112)) = c + 144
	*J(p.Add(a, v(u(c))+104)) = 0
	z = c + 112
	U = c + 104
	aE = m.G0
	g = aE - 16
	m.G0 = g
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bm
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	*D(p.Add(a, u(g))) = bn
	ao = Fn29860(m, g+T, g)
	a = m.M
	if base.F64_lt(ao, d(0)) != 0 {
		goto j
	}
	V = 0
k:
	if base.F64_gt(ao, d(0)) != 0 {
		goto l
	}
	W = V
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = W
	Fn32851(m, z, U)
	a = m.M
	m.G0 = g + 16
	X = 0
	aH = *I(p.Add(a, v(u(c))+104))
	if aH != 0 {
		o = X
		goto c
	}
	A = c + 112
	Y = 0
	aI = m.G0
	k = aI - 16
	m.G0 = k
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bo
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	*D(p.Add(a, u(k))) = bp
	aL = Fn29370(m, k+8, k)
	a = m.M
	if aL == Y {
		Z = Y
		goto n
	}
	aM = Fn32852(m, A)
	a = m.M
	Z = aM
n:
	m.G0 = k + 16
	if Z == 0 {
		o = X
		goto c
	}
	*J(p.Add(a, v(u(c))+104)) = -420906795107
	o = 1
c:
	aa = *I(p.Add(a, v(u(e))+80))
	if aa == 0 {
		ae = f
		goto o
	}
	aN = *I(p.Add(a, v(u(c))+104))
	aO = *I(p.Add(a, u(e)))
	if aN != aO {
		goto d
	}
	if 10 < u(aa) {
		goto d
	}
	aP = *I(p.Add(a, v(u(c))+108))
	aQ = *I(p.Add(a, v(u(e))+4))
	if aP == aQ {
		ag = f
		goto e
	}
d:
	aR = i(*B(p.Add(a, v(u(e))+88)))
	if aR != 0 {
		C = f
		goto p
	}
	aS = *I(p.Add(a, v(u(l1))+4))
	aT = *I(p.Add(a, u(l1)))
	aU = base.I32_div_s(aS-aT, i(104))
	C = aU
p:
	aV = Fn32845(m, l1, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	s = 9221120237041090560
	*J(p.Add(a, v(u(c))+40)) = s
	*J(p.Add(a, v(u(c))+32)) = s
	ab = -1
	*I(p.Add(a, v(u(c))+16)) = ab
	am = -1
	*J(p.Add(a, v(u(c))+8)) = am
	*J(p.Add(a, v(u(c))+64)) = s
	*J(p.Add(a, v(u(c))+56)) = s
	ac = 10841392
	*I(p.Add(a, v(u(c))+24)) = ac
	an = 0
	*J(p.Add(a, v(u(c))+80)) = an
	*J(p.Add(a, v(u(c))+72)) = am
	*I(p.Add(a, v(u(c))+48)) = ac
	ad = 0
	*H(p.Add(a, v(u(c))+96)) = h(ad)
	*I(p.Add(a, v(u(c))+92)) = ab
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(ad)
	Fn32850(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = an
	a5 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = bb
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = bc
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 2))) = h(aX)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aY
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = bd
	aZ = *I(p.Add(a, v(u(e))+80))
	if aZ != 0 {
		ag = C
		goto e
	}
	ae = C
o:
	*I(p.Add(a, v(u(e))+72)) = w
	*I(p.Add(a, v(u(e))+92)) = x
	*B(p.Add(a, v(u(e))+88)) = b(o)
	*I(p.Add(a, v(u(e))+84)) = F
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = be
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = a0
	if (o|(q^-1))&1 != 0 {
		af = q
		goto q
	}
	a1 = 1
	*B(p.Add(a, v(u(e))+96)) = b(a1)
	af = 0
q:
	bf = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(e))) = bf
	Fn41353(m, O, c+144, c+120, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	ah = ae
	ai = af
r:
	E = 1
	aj = w + E
	*I(p.Add(a, v(u(e))+76)) = aj
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bg
	a4 = *I(p.Add(a, v(u(e))+80))
	*I(p.Add(a, v(u(e))+80)) = a4 + E
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bh
	n = n + -24
	w = aj
	f = ah
	x = x + (o ^ E)
	q = ai
	goto f
b:
	return
j:
	V = -1
	goto k
l:
	W = 1
	goto m
e:
	Fn41354(m, O, c+144, c+120, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ah = ag
	ai = q
	goto r
}
func Fn41752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, a6, b, a7, aa, n, a8, o, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, q, ab, ac, ad, r, s, ae, af, ag, ah, ai, aj, ak, al i
	var bj, bk, t, am, an, ao, ap, bl, aq, bm, ar, as, bn, at, bo, au i
	var av, aw, ax, ay, az, K, aA, bp, aB, aC, L, aD, aE, bq, N, br i
	var bs, f, aF, aG, bt, aH, aI, bu, bv, aJ, aK, aL, aM, bw, bx, aN i
	var aO, aP, aQ, by, bz, aR, aS, C, O, P, Q, bA, g, bB, bC, bD i
	var bE, w, E, R, aT, S, T, bF, h, bG, bH, bI, bJ, x, F, U i
	var aU, V, W, bK, k, bL, bM, bN, bO, y, G, aV, X, Y, Z, bP i
	var l, bQ, bR, bS, bT, z, bU, bV, aW, H, aX, aY, aZ, a0, a1, A i
	var a2, a3, e i
	var bW, bX, a4, a5, bY, bZ, b0, b1, b2, b3, b4, b5 d
	var c, b6, b7 j
	_, _, _ = bv, bx, bz
	B = 0
	a6 = m.G0
	b = a6 - 160
	m.G0 = b
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aa = 4
	n = a7 + aa
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = a8 + aa
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if a9 != ba {
		q = B
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if bb != bc {
		q = B
		goto b
	}
	bd = *I(p.Add(a, v(u(n))+8))
	be = *I(p.Add(a, v(u(o))+8))
	if bd != be {
		q = B
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if bf != bg {
		q = B
		goto b
	}
	bh = *I(p.Add(a, v(u(n))+4))
	bi = *I(p.Add(a, v(u(o))+4))
	q = base.B2i32(bh == bi)
b:
	ab = *I(p.Add(a, v(u(l2))+16))
	ac = *I(p.Add(a, v(u(l1))+16))
	if q != 0 {
		goto j
	}
	ad = 4
	r = ac + ad
	s = ab + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ae == af {
		goto k
	}
	t = base.B2i32(ae < af)
c:
	e = t
a:
	m.G0 = b + 160
	return e
j:
	am = 24
	an = ac + am
	ao = ab + am
	ap = 0
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(bW, bX)), d(50)) == ap {
		aq = ap
		goto l
	}
	bl = Fn29690(m, an, ao)
	a = m.M
	aq = bl
l:
	if aq != 0 {
		goto m
	}
	bm = *I(p.Add(a, v(u(l1))+16))
	ar = 24
	as = bm + ar
	bn = *I(p.Add(a, v(u(l2))+16))
	at = bn + ar
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(a4, a5)), d(50)) == 0 {
		goto n
	}
	bo = Fn29607(m, as, at)
	a = m.M
	au = bo
o:
	e = au
	goto a
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if ag != ah {
		t = base.B2i32(ag < ah)
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if ai != aj {
		t = base.B2i32(ai < aj)
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if ak != al {
		t = base.B2i32(ak < al)
		goto c
	}
	bj = *I(p.Add(a, v(u(r))+12))
	bk = *I(p.Add(a, v(u(s))+12))
	t = base.B2i32(bj < bk)
	goto c
m:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	ax = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	az = ax + ay
	K = 2
	aA = 1073741820
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aw+i(u(az)>>(uint(K)%32))&aA)), 0, 4)))
	aB = 15
	aC = 248
	L = bp + az&aB*aC
	aD = *I(p.Add(a, u(l1)))
	aE = ay + aD
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aw+i(u(aE)>>(uint(K)%32))&aA)), 0, 4)))
	N = bq + aE&aB*aC
	br = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	if br != K {
		goto h
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if bs != 2 {
		goto h
	}
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = c
	*J(p.Add(a, v(u(b))+144)) = c
	f = 10841392
	*I(p.Add(a, v(u(b))+136)) = f
	*J(p.Add(a, v(u(b))+128)) = c
	*J(p.Add(a, v(u(b))+120)) = c
	*I(p.Add(a, v(u(b))+112)) = f
	*J(p.Add(a, v(u(b))+104)) = c
	*J(p.Add(a, v(u(b))+96)) = c
	*I(p.Add(a, v(u(b))+88)) = f
	*J(p.Add(a, v(u(b))+80)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*I(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = c
	*J(p.Add(a, v(u(b))+48)) = c
	*I(p.Add(a, v(u(b))+40)) = f
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+16)) = f
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bt = *I(p.Add(a, v(u(l1))+16))
	aH = bt + 4
	aI = 0
	bu = Fn41759(m, aF, aG, aH, aI, b+136)
	a = m.M
	if bu == aI {
		goto p
	}
	bv = Fn41759(m, aF, aG, aH, 1, b+112)
	a = m.M
p:
	aJ = *I(p.Add(a, v(u(l0))+4))
	aK = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, v(u(l1))+12))
	aM = 0
	bw = Fn41759(m, aJ, aK, aL, aM, b+88)
	a = m.M
	if bw == aM {
		goto q
	}
	bx = Fn41759(m, aJ, aK, aL, 1, b+64)
	a = m.M
q:
	aN = *I(p.Add(a, v(u(l0))+4))
	aO = *I(p.Add(a, v(u(l0))+8))
	aP = *I(p.Add(a, v(u(l2))+12))
	aQ = 0
	by = Fn41759(m, aN, aO, aP, aQ, b+40)
	a = m.M
	if by == aQ {
		goto r
	}
	bz = Fn41759(m, aN, aO, aP, 1, b+16)
	a = m.M
r:
	aR = 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(aS+aR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+aR)), 0, 8))) = b6
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	*J(p.Add(a, u(b))) = b7
	C = b + 136
	O = b + 112
	P = b + 64
	Q = 0
	bA = m.G0
	g = bA - 16
	m.G0 = g
	bB = Fn29296(m, P, C)
	a = m.M
	if bB != 0 {
		w = Q
		goto d
	}
	bC = Fn29296(m, P, O)
	a = m.M
	if bC != 0 {
		w = Q
		goto d
	}
	bD = Fn29296(m, C, O)
	a = m.M
	if bD != 0 {
		w = Q
		goto d
	}
	bY = Fn30095(m, C, P, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bY
	bZ = Fn30095(m, C, O, b)
	a = m.M
	*D(p.Add(a, u(g))) = bZ
	bE = Fn30049(m, g+8, g)
	a = m.M
	w = bE
d:
	m.G0 = g + 16
	E = b + 136
	R = b + 112
	aT = 16
	S = b + aT
	T = 0
	bF = m.G0
	h = bF - aT
	m.G0 = h
	bG = Fn29296(m, S, E)
	a = m.M
	if bG != 0 {
		x = T
		goto e
	}
	bH = Fn29296(m, S, R)
	a = m.M
	if bH != 0 {
		x = T
		goto e
	}
	bI = Fn29296(m, E, R)
	a = m.M
	if bI != 0 {
		x = T
		goto e
	}
	b0 = Fn30095(m, E, S, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = b0
	b1 = Fn30095(m, E, R, b)
	a = m.M
	*D(p.Add(a, u(h))) = b1
	bJ = Fn30049(m, h+8, h)
	a = m.M
	x = bJ
e:
	m.G0 = h + 16
	if w == x {
		goto s
	}
	e = base.B2i32(w < x)
	goto a
n:
	au = base.F64_lt(a4, a5)
	goto o
h:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	H = 3
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	aY = base.B2i32(aW == H) & base.B2i32(aX == H)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	a1 = base.B2i32(aZ != H) | base.B2i32(a0 != H)
	if a1 != 0 {
		goto i
	}
	if aY != 0 {
		goto i
	}
	e = 1
	goto a
s:
	F = b + 88
	U = b + 64
	aU = 16
	V = b + aU
	W = 0
	bK = m.G0
	k = bK - aU
	m.G0 = k
	bL = Fn29296(m, V, F)
	a = m.M
	if bL != 0 {
		y = W
		goto f
	}
	bM = Fn29296(m, V, U)
	a = m.M
	if bM != 0 {
		y = W
		goto f
	}
	bN = Fn29296(m, F, U)
	a = m.M
	if bN != 0 {
		y = W
		goto f
	}
	b2 = Fn30095(m, F, V, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = b2
	b3 = Fn30095(m, F, U, b)
	a = m.M
	*D(p.Add(a, u(k))) = b3
	bO = Fn30049(m, k+8, k)
	a = m.M
	y = bO
f:
	m.G0 = k + 16
	G = b + 40
	aV = 16
	X = b + aV
	Y = b + 64
	Z = 0
	bP = m.G0
	l = bP - aV
	m.G0 = l
	bQ = Fn29296(m, Y, G)
	a = m.M
	if bQ != 0 {
		z = Z
		goto g
	}
	bR = Fn29296(m, Y, X)
	a = m.M
	if bR != 0 {
		z = Z
		goto g
	}
	bS = Fn29296(m, G, X)
	a = m.M
	if bS != 0 {
		z = Z
		goto g
	}
	b4 = Fn30095(m, G, Y, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = b4
	b5 = Fn30095(m, G, X, b)
	a = m.M
	*D(p.Add(a, u(l))) = b5
	bT = Fn30049(m, l+8, l)
	a = m.M
	z = bT
g:
	m.G0 = l + 16
	if y != z {
		e = base.B2i32(z < y)
		goto a
	}
	bU = *I(p.Add(a, u(l1)))
	bV = *I(p.Add(a, u(l2)))
	e = base.B2i32(u(bU) < u(bV))
	goto a
i:
	if a1&aY != 0 {
		e = 0
		goto a
	}
	A = 1
	a2 = base.B2i32(aW == A) & base.B2i32(aX == A)
	a3 = base.B2i32(aZ != A) | base.B2i32(a0 != A)
	if a3 != 0 {
		goto t
	}
	if a2 == 0 {
		e = A
		goto a
	}
t:
	e = base.B2i32(u(aD) < u(ax)) & (a3&a2 ^ 1)
	goto a
}
func Fn41867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, c, d, at, n, au, av, aw, ax, N, ay, O, P, q, az, r i
	var aA, Q, aB, R, aC, x, aD, s, y, aE, aF, aG, aH, T, z, aI i
	var aJ, aK, aL, aM, e, aN, h, aO, aP, aQ, aR, aS, f, U, A, V i
	var aT, W, aU, X, t, C, aV, D, aW, Y, Z, aa, w, aX, ab, aY i
	var aZ, a0, a1, a2, E, a3, a4, a5, a6, a7, a8, k, F, ac, a9, ad i
	var ae, ba, bb, af, g, l, o, bc, bd, ag, G, H, be, ah, ai, bf i
	var aj, ak, al, bg, am, an, ao, K, bh, bi, L, bj, bk, bl, bm, bn i
	var bo i
	var bp, bq, br, bs, bt, ap, bu, bv, bw, aq, bx, by, ar, bz j
	_, _, _, _, _, _, _, _ = aA, aL, a0, a1, bc, bd, bh, bi
	as = m.G0
	c = as - 64
	m.G0 = c
	d = Fn29655(m, c+28, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1409996
	*I(p.Add(a, v(u(c))+40)) = 1409995
	n = Fn41881(m, c+4, c+40)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn41863(m, d, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto h
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if u(ay) < 9 {
		goto c
	}
	O = *I(p.Add(a, u(n)))
	if O == 0 {
		goto c
	}
	Fn9019(m, O)
	a = m.M
c:
	P = 1021240
	q = 0
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aA = base.B2i32(r < q)
	if r < q {
		goto i
	}
	Q = d
j:
	aB = *I(p.Add(a, v(u(d))+4))
	if r < q {
		goto k
	}
	R = r
l:
	aC = Fn9478(m, P)
	a = m.M
	x = Fn33742(m, Q, R, P, q, aC)
	a = m.M
	if x == -1 {
		goto m
	}
	Fn41865(m, c+40, d, x+1, -1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	s = c + 16
	y = c + 40
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aE {
		goto n
	}
	aF = *I(p.Add(a, u(s)))
	aG = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
n:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(s))) = bq
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aH
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))) = b(T)
	*B(p.Add(a, u(y))) = b(T)
	z = c + 40
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < aI {
		goto o
	}
	aJ = *I(p.Add(a, u(z)))
	aK = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
o:
	aL = Fn16251(m, d, x, -1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	e = Fn29655(m, c+40, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = Fn29655(m, e+12, c+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto p
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(U) <= u(f) {
		goto q
	}
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bs
	A = 8
	V = e + A
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+A)), 0, 4))) = aT
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = bt
	W = h + A
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = aU
	ap = 0
	*J(p.Add(a, u(e))) = ap
	X = 0
	*I(p.Add(a, u(V))) = X
	*I(p.Add(a, u(W))) = X
	*J(p.Add(a, u(h))) = ap
	K = f + 24
d:
	*I(p.Add(a, v(u(l0))+4)) = K
	bh = Fn7946(m, e+12)
	a = m.M
	bi = Fn7946(m, e)
	a = m.M
	L = c + 16
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < bj {
		goto r
	}
	bk = *I(p.Add(a, u(L)))
	bl = *I(p.Add(a, v(u(L))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
r:
	bm = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bm {
		goto s
	}
	bn = *I(p.Add(a, u(d)))
	bo = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
s:
	m.G0 = c + 64
	return
b:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k = ab + C
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = bw
	aq = 0
	*J(p.Add(a, u(e))) = aq
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(h))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8))) = bx
	F = 8
	ac = e + F
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+F)), 0, 4))) = a9
	ad = 0
	*I(p.Add(a, u(ac))) = ad
	ae = h + F
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(k+20)), 0, 4))) = ba
	bb = base.I32_div_s(C, i(-24))
	af = k + bb*24
	g = t
	l = af
u:
	if g != f {
		goto v
	}
	o = t
w:
	if o == f {
		goto x
	}
	bc = Fn7946(m, o+12)
	a = m.M
	bd = Fn7946(m, o)
	a = m.M
	o = o + 24
	goto w
a:
	a2 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = c + 16
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < a3 {
		goto y
	}
	a4 = *I(p.Add(a, u(E)))
	a5 = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
y:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a6 {
		goto z
	}
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto b
h:
	aw = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if u(ax) < 9 {
		goto f
	}
	N = *I(p.Add(a, u(n)))
	if N == 0 {
		goto f
	}
	Fn9019(m, N)
	a = m.M
f:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
i:
	Q = az
	goto j
k:
	R = aB
	goto l
p:
	aP = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aQ {
		goto A
	}
	aR = *I(p.Add(a, u(e)))
	aS = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
q:
	t = *I(p.Add(a, u(l0)))
	C = f - t
	aV = base.I32_div_s(C, i(24))
	D = aV + 1
	if u(D) < 178956971 {
		goto B
	}
	Fn42997(m)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		goto e
	}
g:
	aZ = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn7946(m, e+12)
	a = m.M
	a1 = Fn7946(m, e)
	a = m.M
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
B:
	Y = base.I32_div_s(U-t, i(24))
	Z = Y << 1
	if u(D) < u(Z) {
		goto C
	}
	aa = D
D:
	if u(Y) < 89478485 {
		goto E
	}
	w = 178956970
F:
	if u(w) < 178956971 {
		goto G
	}
	Fn9770(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	goto e
G:
	ab = Fn9012(m, w*24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	goto t
C:
	aa = Z
	goto D
E:
	w = aa
	goto F
v:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = by
	ah = 8
	ai = g + ah
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+ah)), 0, 4))) = bf
	ar = 0
	*J(p.Add(a, u(g))) = ar
	aj = 0
	*I(p.Add(a, u(ai))) = aj
	ak = 20
	al = g + ak
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+ak)), 0, 4))) = bg
	am = 12
	an = g + am
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+am)), 0, 8))) = bz
	*J(p.Add(a, u(an))) = ar
	*I(p.Add(a, u(al))) = aj
	ao = 24
	g = g + ao
	l = l + ao
	goto u
x:
	ag = 24
	G = k + ag
	*I(p.Add(a, v(u(l0))+4)) = G
	H = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = af
	be = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = ab + w*ag
	if H == 0 {
		K = G
		goto d
	}
	Fn9018(m, H, be-H)
	a = m.M
	K = G
	goto d
}
func Fn43639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, r, h, E, F, G, H, K, L, s, t, N, O, P, Q i
	var R, S, w, T, U, V, x, W, X, e, d, Y, Z, aa, ab, f i
	var ac, ad, ae, af, ag, ah, y, ai, aj, z, ak, al, am, an, l, ao i
	var ap, aq, ar, g, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, n, aG, aH, aI, aJ, o, aK, aL, A i
	var q, C, aM, aN, aO j
	_, _ = E, ai
	D = m.G0
	c = D - 208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10999728
	r = c + 16
	base.MemoryFill(m, r, i(0), i(56))
	base.MemoryFill(m, c+96, i(0), i(52))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = q
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+188)), 0, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = h
	*B(p.Add(a, v(u(c))+156)) = b(h)
	*J(p.Add(a, v(u(c))+148)) = 4294967295
	*J(p.Add(a, v(u(c))+160)) = q
	*J(p.Add(a, v(u(c))+180)) = q
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17708584, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17709704, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18376508, 4)))
	K = Fn43923(m, c+8, F, G, l1, 144, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		g = 0
		goto b
	}
	if K != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(c))+32))
	t = s + 4
	N = *I(p.Add(a, v(u(c))+36))
	if u(N) < u(t) {
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = O
e:
	w = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	U = *I(p.Add(a, k[21]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != V {
		goto i
	}
	x = Fn45023(m, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		g = 0
		goto b
	}
	if x == 0 {
		goto c
	}
	e = x
j:
	d = Fn9012(m, 32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		g = e
		goto b
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = C
	*I(p.Add(a, u(d))) = 10996940
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = C
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))) = b(Z)
	aa = Fn43640(m, d, l0, l1, 16, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		l = e
		goto d
	}
	if aa != 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	f = Fn9012(m, 16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		l = e
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11000396
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*J(p.Add(a, v(u(f))+4)) = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		z = e
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = af
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	y = 0
	*I(p.Add(a, v(u(d))+20)) = y
	ai = Fn43975(m, f, ah, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		z = y
		goto f
	}
	n = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = f
	if n == 0 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	m.T0[aH].(func(*base.Module, i))(m, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	aJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(aJ)
l:
	o = d
g:
	*I(p.Add(a, v(u(c))+8)) = 10999728
	Fn43921(m, c+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto n
	}
	A = o
o:
	m.G0 = c + 208
	return A
c:
	o = 0
	goto g
k:
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 10999728
	Fn43921(m, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto p
	}
	if e == 0 {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	m.T0[aE].(func(*base.Module, i))(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
q:
	A = 0
	goto o
b:
	as = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10999728
	Fn43921(m, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto r
	}
	if g == 0 {
		goto s
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	m.T0[aw].(func(*base.Module, i))(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
s:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
a:
	return 0
h:
	P = *I(p.Add(a, v(u(c))+104))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, r, c+204, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		g = 0
		goto b
	}
	if Q == 0 {
		goto e
	}
	S = *I(p.Add(a, v(u(c))+160))
	if S != 4 {
		goto c
	}
	goto e
i:
	X = *I(p.Add(a, v(u(c))+204))
	if X != 1852400382 {
		o = w
		goto g
	}
	e = w
	goto j
d:
	ao = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	m.T0[aq].(func(*base.Module, i))(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	g = l
	goto b
f:
	ak = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	m.T0[am].(func(*base.Module, i))(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	l = z
	goto d
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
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
	aC = m.ExcPending
	if aC != 0 {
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
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, W, b, H, X, K, c, Y, Z, aa, g, ab, ac, ad, ae, af i
	var L, o, q, ag, ah, ai, aj, ak, al, d, am, an, r, N, ao, s i
	var O, e, P, t, ap, aq, ar, Q, f, as, w, x, at, au, y, R i
	var h, S, z, T, A, av, C, D, aw, E, F, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, G, l, U, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT i
	var V, aU, aV, aW, aX, aY, aZ, a0, a1 j
	_, _, _ = az, aC, aE
	n = 0
	V = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = n
	*J(p.Add(a, v(u(b))+64)) = V
	*I(p.Add(a, v(u(b))+108)) = n
	H = Fn9012(m, 84)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	K = 0
	c = Fn45451(m, H, l0, l1, l2, K, K, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	g = Fn45500(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aV = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(b))+56)) = aV
	aW = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(b))+48)) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 1432, 8)))
	ac = *I(p.Add(a, v(u(c))+76))
	ad = *I(p.Add(a, v(u(c))+8))
	aY = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = aY
	aZ = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = aZ
	ae = Fn45044(m, ac, g, b+24, b+16, ad, 2, b+124, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 0
	o = *I(p.Add(a, v(u(b))+124))
	if ae != 0 {
		G = o
		l = L
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 128, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, q, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn14718(m, q, ai, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		G = o
		l = L
		goto b
	}
	d = Fn9626(m, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	N = Fn64572(m, an, 65536, r, r)
	a = m.M
	if N == r {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 2
h:
	ao = *I(p.Add(a, u(d)))
	s = 0
	O = Fn64572(m, ao, 2, s, s)
	a = m.M
	if O == s {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 10406
i:
	e = 0
j:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[22]))), 0, 1))))
	if P == 47 {
		goto d
	}
	if P == 92 {
		goto d
	}
	e = e + -1
	goto j
k:
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto l
	}
	aS = *I(p.Add(a, v(u(b))+68))
	if -1 < aS {
		goto m
	}
	aT = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aT)
	a = m.M
m:
	m.G0 = b + 128
	return l | aI
a:
	aM = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if -1 < aN {
		goto n
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	Fn9058(m, aO)
	a = m.M
n:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
l:
	return 0
g:
	Z = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, H, 84)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
b:
	U = *I(p.Add(a, v(u(c))+76))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 1))))
	aI = Fn45046(m, U, g, G, b+64, l, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*J(p.Add(a, v(u(g))+1432)) = aX
	aK = *I(p.Add(a, v(u(c))+76))
	Fn45501(m, aK, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto k
d:
	t = 0
	if e != -18 {
		f = t
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[23]))), 0, 1))))
	if ap != 112 {
		f = t
		goto c
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[24]))), 0, 1))))
	if aq != 108 {
		f = t
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[25]))), 0, 1))))
	if ar == 95 {
		goto o
	}
	Q = 0
p:
	f = Q
c:
	if f == 0 {
		goto e
	}
	as = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, as, 512, w, w)
	a = m.M
	if x == w {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = f
	at = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = at
e:
	au = *I(p.Add(a, u(d)))
	y = 0
	R = Fn64572(m, au, 128, y, y)
	a = m.M
	if R == y {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 572
q:
	h = 34
r:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[26]))), 0, 1))))
	if S == 47 {
		goto f
	}
	if S == 92 {
		goto f
	}
	z = -1
	T = h + z
	if T != z {
		h = T
		goto r
	}
	A = z
s:
	av = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, av, 64, C, C)
	a = m.M
	if D == C {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 33 - A
	*I(p.Add(a, u(D))) = A + 515140
t:
	aw = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, aw, 256, E, E)
	a = m.M
	if F == E {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 13
	*I(p.Add(a, u(F))) = 255644
u:
	ax = *I(p.Add(a, v(u(c))+48))
	ay = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(b))+4)) = ay
	*I(p.Add(a, u(b))) = ax
	az = Fn9627(m, d, 10406, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto v
	}
	aE = Fn9629(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(b))+124))
	G = aG
	l = 1
	goto b
o:
	Q = 305676
	goto p
v:
	aB = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
f:
	A = h
	goto s
}
func Fn46539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, H, c, K, t, L, N, O, n, w, P, g, Q, x, R, T i
	var W, f, X, Y, o, Z, y, aa, d, ab, ac, h, ad, z, ae, A i
	var q, af, C, ag, D, e, ah, ai, l, aj, E, ak, F, r, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, G, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 j
	_, _, _, _, _ = L, T, W, ad, aj
	s = 0
	H = m.G0
	c = H - 96
	m.G0 = c
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(14844664), 4)))))
	if K == 4207 {
		n = s
		goto f
	}
	t = 0
	L = 14844664
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(14844664), 4)))))
	O = 19132
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(14844664), 4))), u(O))
	n = N
f:
	w = 0
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 14844160, 1))))
	*B(p.Add(a, k[27])) = b(w)
	aW = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, w, i(14770832), 8))), base.Ui64(j(1))))
	g = l0 + 3128
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Q&15 != 0 {
		goto g
	}
	x = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if R == x {
		goto h
	}
g:
	T = Fn9547(m, g, 0)
	a = m.M
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8))) = aW + 1
	W = Fn9550(m, g)
	a = m.M
	f = Fn11138(m, c+36, 1535023)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9478(m, l1)
	a = m.M
	o = Fn12956(m, f, l1, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	y = o + 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aa
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aX
	*J(p.Add(a, u(o))) = 0
	*I(p.Add(a, u(y))) = 0
	d = Fn11138(m, c+24, 1536488)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ad = base.B2i32(h < 0)
	if h < 0 {
		goto i
	}
	z = d
j:
	ae = *I(p.Add(a, v(u(d))+4))
	if h < 0 {
		goto k
	}
	A = h
l:
	q = Fn12956(m, c+48, z, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	C = q + 8
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = ag
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aY
	*J(p.Add(a, u(q))) = 0
	*I(p.Add(a, u(C))) = 0
	if l2 != 0 {
		goto m
	}
	D = 1493669
n:
	e = Fn11138(m, c+12, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aj = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	E = e
p:
	ak = *I(p.Add(a, v(u(e))+4))
	if l < 0 {
		goto q
	}
	F = l
r:
	r = Fn12956(m, c+64, E, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto s
	}
	G = r + 8
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = aB
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = a4
	*J(p.Add(a, u(r))) = 0
	*I(p.Add(a, u(G))) = 0
	aC = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aC {
		goto t
	}
	aD = *I(p.Add(a, u(e)))
	Fn9058(m, aD)
	a = m.M
t:
	aE = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aF)
	a = m.M
u:
	aG = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aG {
		goto v
	}
	aH = *I(p.Add(a, u(d)))
	Fn9058(m, aH)
	a = m.M
v:
	aI = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aI {
		goto w
	}
	aJ = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aJ)
	a = m.M
w:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aK {
		goto x
	}
	aL = *I(p.Add(a, u(f)))
	Fn9058(m, aL)
	a = m.M
x:
	aM = Fn46667(m, l0, c+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto y
	}
	*B(p.Add(a, k[27])) = b(P)
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < aT {
		goto z
	}
	aU = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, aU)
	a = m.M
z:
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	if aV != 19132 {
		goto A
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(n))
A:
	m.G0 = c + 96
	return aM
a:
	aR = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	if aS != 19132 {
		goto B
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(n))
B:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return 0
b:
	ay = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto C
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
C:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
c:
	av = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aw {
		goto D
	}
	ax = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, ax)
	a = m.M
D:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
d:
	as = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < at {
		goto E
	}
	au = *I(p.Add(a, u(d)))
	Fn9058(m, au)
	a = m.M
E:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
i:
	z = ac
	goto j
k:
	A = ae
	goto l
e:
	ap = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aq {
		goto F
	}
	ar = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, ar)
	a = m.M
F:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto d
m:
	D = 1493252
	goto n
s:
	am = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < an {
		goto G
	}
	ao = *I(p.Add(a, u(e)))
	Fn9058(m, ao)
	a = m.M
G:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto e
o:
	E = ai
	goto p
q:
	F = ak
	goto r
y:
	aO = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < aP {
		goto H
	}
	aQ = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, aQ)
	a = m.M
H:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn46766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, c, k, ai, f, aj, h, ak, P, al, am, d, an, y, Q, e i
	var l, r, n, R, T, ao, U, V, W, ap, X, Y, Z, aq, s, t i
	var g, ar, as, z, at, au, av, A, aa, C, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, ab, aF, aG, D, E, F, aH, aI, aJ, aK, aL, w, ac i
	var o, x, ad, G, aM, H, ae, af, q, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, K, L, ag, N, O, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8 j
	_ = at
	ah = m.G0
	c = ah - 80
	m.G0 = c
	k = Fn11138(m, c+4, 9359917)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto k
	}
	f = Fn46380(m, c+44, k, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	h = Fn9013(m, 32, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	P = Fn46614(m, h, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4))) = l2
	*I(p.Add(a, v(u(P))+24)) = l3
l:
	d = Fn46614(m, c+16, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = h
	y = l0 + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if Q != 0 {
		goto n
	}
	s = y
	t = y
b:
	g = Fn9012(m, 44)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(as)
	z = l0 + 12
	*I(p.Add(a, v(u(c))+72)) = z
	*I(p.Add(a, v(u(c))+68)) = g
	at = Fn46614(m, g+16, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = s
	aC = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aC
	aD = 1
	*B(p.Add(a, v(u(c))+76)) = b(aD)
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if ab == 0 {
		goto p
	}
	*I(p.Add(a, u(z))) = ab
p:
	aF = *I(p.Add(a, v(u(l0))+16))
	Fn13373(m, aF, g)
	a = m.M
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = aG + 1
	D = 0
	*I(p.Add(a, v(u(c))+68)) = D
	E = c + 68
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = D
	if F == D {
		goto e
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	if aH != 1 {
		goto q
	}
	Fn46613(m, F+16)
	a = m.M
q:
	Fn9018(m, F, 44)
	a = m.M
e:
	aI = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aI {
		goto r
	}
	aJ = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, aJ)
	a = m.M
r:
	aK = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, u(d)))
	Fn9058(m, aL)
	a = m.M
s:
	w = *I(p.Add(a, v(u(l0))+4))
	ac = *I(p.Add(a, v(u(l0))+8))
	if u(ac) <= u(w) {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = h
	O = w + 4
f:
	*I(p.Add(a, v(u(l0))+4)) = O
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < aY {
		goto u
	}
	aZ = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, aZ)
	a = m.M
u:
	a0 = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < a0 {
		goto v
	}
	a1 = *I(p.Add(a, u(f)))
	Fn9058(m, a1)
	a = m.M
v:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < a2 {
		goto w
	}
	a3 = *I(p.Add(a, u(k)))
	Fn9058(m, a3)
	a = m.M
w:
	m.G0 = c + 80
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = K + x
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = h
	ag = L - ad<<2
	if x == 0 {
		goto x
	}
	base.MemoryCopy(m, ag, o, x)
x:
	*I(p.Add(a, v(u(l0))+8)) = K + q<<2
	N = L + 4
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, u(l0))) = ag
	if o == 0 {
		O = N
		goto f
	}
	Fn9018(m, o, H)
	a = m.M
	O = N
	goto f
c:
	aV = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aW {
		goto y
	}
	aX = *I(p.Add(a, u(k)))
	Fn9058(m, aX)
	a = m.M
y:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
k:
	return
i:
	K = aO
	goto h
a:
	aQ = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < aR {
		goto z
	}
	aS = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, aS)
	a = m.M
z:
	aT = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < aT {
		goto A
	}
	aU = *I(p.Add(a, u(f)))
	Fn9058(m, aU)
	a = m.M
A:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto c
m:
	am = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, h)
	a = m.M
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
d:
	ax = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < ay {
		goto B
	}
	az = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, az)
	a = m.M
B:
	aA = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aA {
		goto C
	}
	aB = *I(p.Add(a, u(d)))
	Fn9058(m, aB)
	a = m.M
C:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
n:
	l = Q
	n = y
	e = l
	r = n
j:
	R = e + 16
	T = Fn25398(m, d, R)
	a = m.M
	if T&255 != 0 {
		U = T
		goto D
	}
	ao = Fn25398(m, d+12, e+28)
	a = m.M
	U = ao
D:
	if -1 < base.I32_extend8_s(U) {
		goto E
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if V != 0 {
		l = V
		n = e
		e = l
		r = n
		goto j
	}
	s = e
	t = e
	goto b
F:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aq != 0 {
		goto e
	}
	s = e
	t = r
	goto b
E:
	W = Fn25398(m, R, d)
	a = m.M
	if W&255 != 0 {
		X = W
		goto G
	}
	ap = Fn25398(m, e+28, d+12)
	a = m.M
	X = ap
G:
	if -1 < base.I32_extend8_s(X) {
		goto F
	}
	Y = e + 4
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if Z != 0 {
		l = Z
		n = Y
		e = l
		r = n
		goto j
	}
	s = e
	t = Y
	goto b
o:
	av = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = c + 68
	aa = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = aa
	if C == aa {
		goto H
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))))
	if aw != 1 {
		goto I
	}
	Fn46613(m, C+16)
	a = m.M
I:
	Fn9018(m, C, 44)
	a = m.M
H:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto d
t:
	o = *I(p.Add(a, u(l0)))
	x = w - o
	ad = x >> 2
	G = ad + 1
	if u(G) < 1073741824 {
		goto J
	}
	Fn46769(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
J:
	H = ac - o
	ae = H >> 1
	if u(G) < u(ae) {
		goto K
	}
	af = G
L:
	if u(H) < 2147483644 {
		goto M
	}
	q = 1073741823
N:
	if q == 0 {
		K = 0
		goto h
	}
	if u(q) < 1073741824 {
		goto O
	}
	Fn9770(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
K:
	af = ae
	goto L
M:
	q = af
	goto N
O:
	aO = Fn9012(m, q<<2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn47001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, c, U, f, V, W, z, X, Y, Z, A, aa, q, C, l, D i
	var ab, E, h, F, ac, r, ad, G, ae, af, ag, ah, k, ai, d, aj i
	var ak, n, al, H, am, K, s, an, L, ao, ap, aq, e, ar, as, o i
	var at, N, au, O, t, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, P, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g, aR, w, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, x, Q, a4, R, a5 i
	var a6, a7, a8, a9, ba, bb, y, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm j
	_, _, _, _ = al, at, a2, bc
	T = m.G0
	c = T - 128
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	f = Fn46828(m, c+80, U, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn51702(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = Fn48549(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	A = m.T0[Z].(func(*base.Module, i) i)(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = f + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 4, 4)))
	if C == 0 {
		goto d
	}
	l = C
	D = q
j:
	ab = Fn25398(m, l+16, A)
	a = m.M
	E = base.I32_extend8_s(ab)
	if E < 0 {
		goto k
	}
	h = l
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(E)>>29)&4)), 0, 4)))
	if F != 0 {
		l = F
		D = h
		goto j
	}
	if h == q {
		goto d
	}
	ac = Fn25398(m, A, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(ac) {
		r = h
		goto m
	}
d:
	r = q
m:
	if r != f+16 {
		goto n
	}
	G = 0
o:
	ae = Fn47146(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		y = 1
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn18321(m, c+36, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = Fn11138(m, c+24, 1015363)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	al = base.B2i32(n < 0)
	if n < 0 {
		goto p
	}
	H = d
q:
	am = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto r
	}
	K = n
s:
	s = Fn12956(m, k, H, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto g
	}
	L = s + 8
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ao
	be = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = be
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, u(L))) = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn18321(m, c+12, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	at = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	N = e
u:
	au = *I(p.Add(a, v(u(e))+4))
	if o < 0 {
		goto v
	}
	O = o
w:
	t = Fn12956(m, c+48, N, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto x
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(t))) = 0
	P = t + 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bj
	aJ = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aJ {
		goto y
	}
	aK = *I(p.Add(a, u(e)))
	Fn9058(m, aK)
	a = m.M
y:
	aL = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aL {
		goto z
	}
	aM = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aM)
	a = m.M
z:
	aN = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aN {
		goto A
	}
	aO = *I(p.Add(a, u(d)))
	Fn9058(m, aO)
	a = m.M
A:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aP {
		goto B
	}
	aQ = *I(p.Add(a, u(k)))
	Fn9058(m, aQ)
	a = m.M
B:
	g = Fn48553(m, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+48)) = 0
	w = Fn48002(m, G, g, c+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto C
	}
	x = *I(p.Add(a, v(u(c))+48))
	if w != 0 {
		goto D
	}
	Q = 0
	*I(p.Add(a, v(u(c))+48)) = Q
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(a4 != Q))
i:
	a5 = Fn47998(m, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	Fn9018(m, a5, 12)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	m.T0[a8].(func(*base.Module, i))(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
F:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < ba {
		y = w
		goto e
	}
	bb = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bb)
	a = m.M
	y = w
e:
	bc = Fn46829(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	m.G0 = c + 128
	return y
a:
	a1 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn46829(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
b:
	return 0
k:
	h = D
	goto l
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	G = ad
	goto o
f:
	aF = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto G
	}
	aH = *I(p.Add(a, u(k)))
	Fn9058(m, aH)
	a = m.M
G:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
g:
	aC = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aD {
		goto H
	}
	aE = *I(p.Add(a, u(d)))
	Fn9058(m, aE)
	a = m.M
H:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto f
p:
	H = ak
	goto q
r:
	K = am
	goto s
h:
	az = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aA {
		goto I
	}
	aB = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aB)
	a = m.M
I:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto g
x:
	aw = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ax {
		goto J
	}
	ay = *I(p.Add(a, u(e)))
	Fn9058(m, ay)
	a = m.M
J:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto h
t:
	N = as
	goto u
v:
	O = au
	goto w
c:
	aY = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aZ {
		goto K
	}
	a0 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, a0)
	a = m.M
K:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
C:
	aT = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+48, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if g == 0 {
		goto L
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	m.T0[aW].(func(*base.Module, i))(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
L:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto c
D:
	R = 0
	*I(p.Add(a, v(u(c))+48)) = R
	if x == R {
		goto E
	}
	goto i
	goto i
}
func Fn47049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, c, U, f, V, W, z, X, Y, Z, A, aa, q, C, l, D i
	var ab, E, h, F, ac, r, ad, G, ae, af, ag, ah, k, ai, d, aj i
	var ak, n, al, H, am, K, s, an, L, ao, ap, aq, e, ar, as, o i
	var at, N, au, O, t, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, P, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g, aR, w, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, x, Q, a4, R, a5 i
	var a6, a7, a8, a9, ba, bb, y, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm j
	_, _, _, _ = al, at, a2, bc
	T = m.G0
	c = T - 128
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	f = Fn46828(m, c+80, U, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn50490(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = Fn48497(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	A = m.T0[Z].(func(*base.Module, i) i)(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = f + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 4, 4)))
	if C == 0 {
		goto d
	}
	l = C
	D = q
j:
	ab = Fn25398(m, l+16, A)
	a = m.M
	E = base.I32_extend8_s(ab)
	if E < 0 {
		goto k
	}
	h = l
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(E)>>29)&4)), 0, 4)))
	if F != 0 {
		l = F
		D = h
		goto j
	}
	if h == q {
		goto d
	}
	ac = Fn25398(m, A, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(ac) {
		r = h
		goto m
	}
d:
	r = q
m:
	if r != f+16 {
		goto n
	}
	G = 0
o:
	ae = Fn47146(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		y = 1
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn18321(m, c+36, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = Fn11138(m, c+24, 1015363)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	al = base.B2i32(n < 0)
	if n < 0 {
		goto p
	}
	H = d
q:
	am = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto r
	}
	K = n
s:
	s = Fn12956(m, k, H, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto g
	}
	L = s + 8
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ao
	be = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = be
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, u(L))) = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn18321(m, c+12, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	at = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	N = e
u:
	au = *I(p.Add(a, v(u(e))+4))
	if o < 0 {
		goto v
	}
	O = o
w:
	t = Fn12956(m, c+48, N, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto x
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(t))) = 0
	P = t + 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bj
	aJ = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aJ {
		goto y
	}
	aK = *I(p.Add(a, u(e)))
	Fn9058(m, aK)
	a = m.M
y:
	aL = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aL {
		goto z
	}
	aM = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aM)
	a = m.M
z:
	aN = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aN {
		goto A
	}
	aO = *I(p.Add(a, u(d)))
	Fn9058(m, aO)
	a = m.M
A:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aP {
		goto B
	}
	aQ = *I(p.Add(a, u(k)))
	Fn9058(m, aQ)
	a = m.M
B:
	g = Fn48502(m, c+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+48)) = 0
	w = Fn48002(m, G, g, c+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto C
	}
	x = *I(p.Add(a, v(u(c))+48))
	if w != 0 {
		goto D
	}
	Q = 0
	*I(p.Add(a, v(u(c))+48)) = Q
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(a4 != Q))
i:
	a5 = Fn47998(m, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	Fn9018(m, a5, 12)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	m.T0[a8].(func(*base.Module, i))(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
F:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < ba {
		y = w
		goto e
	}
	bb = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bb)
	a = m.M
	y = w
e:
	bc = Fn46829(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	m.G0 = c + 128
	return y
a:
	a1 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn46829(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
b:
	return 0
k:
	h = D
	goto l
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	G = ad
	goto o
f:
	aF = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto G
	}
	aH = *I(p.Add(a, u(k)))
	Fn9058(m, aH)
	a = m.M
G:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
g:
	aC = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aD {
		goto H
	}
	aE = *I(p.Add(a, u(d)))
	Fn9058(m, aE)
	a = m.M
H:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto f
p:
	H = ak
	goto q
r:
	K = am
	goto s
h:
	az = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aA {
		goto I
	}
	aB = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aB)
	a = m.M
I:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto g
x:
	aw = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ax {
		goto J
	}
	ay = *I(p.Add(a, u(e)))
	Fn9058(m, ay)
	a = m.M
J:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto h
t:
	N = as
	goto u
v:
	O = au
	goto w
c:
	aY = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aZ {
		goto K
	}
	a0 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, a0)
	a = m.M
K:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
C:
	aT = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+48, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if g == 0 {
		goto L
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	m.T0[aW].(func(*base.Module, i))(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
L:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto c
D:
	R = 0
	*I(p.Add(a, v(u(c))+48)) = R
	if x == R {
		goto E
	}
	goto i
	goto i
}
func Fn53021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var L u
	a := m.M
	var N, d, c, O, P, f, Q, q, R, S, T, r, V, W, X, Y i
	var Z, g, s, l, t, w, aa, ab, ac, ad, ae, x, af, y, ag, ah i
	var ai, z, A, aj, ak, al, am, an, ao, ap, aq, C, ar, as, at, au i
	var av, D, aw, E, ax, F, ay, az, aA, aB, aC, aD, aE, aF, G, n i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, o, aQ, H, aR, h, aS i
	var e, aT, aU i
	var K, aV, aW j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, aa, ah, ai, ak, ao, ap, au, az, aA, aE, aH, aI, aS
	N = m.G0
	d = N - 64
	m.G0 = d
	c = Fn52812(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if l2 != 0 {
		f = 1
		goto j
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	f = base.B2i32(P&24 == 0)
j:
	Fn52818(m, c, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if q == 0 {
		goto f
	}
	if q == 1 {
		goto k
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if R&1 == 0 {
		goto f
	}
k:
	S = Fn52900(m, c, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 149
	if l1 == 0 {
		e = r
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if V == 0 {
		goto l
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6325, 1))) = b(W)
l:
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6324, 1))) = b(X)
	e = r
c:
	Fn52819(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto m
	}
	m.G0 = d + 64
	return e
b:
	return 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	o = 0
	*I(p.Add(a, v(u(c))+420)) = o
	aQ = i(*B(p.Add(a, v(u(c))+239)))
	if aQ != 1 {
		e = o
		goto c
	}
	H = *I(p.Add(a, v(u(c))+264))
	if H == 0 {
		goto n
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 6321, 1))))
	if aR != 0 {
		e = o
		goto c
	}
n:
	h = 0
	*B(p.Add(a, v(u(c))+239)) = b(h)
	*I(p.Add(a, v(u(c))+240)) = h
	aS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18426988), 4))), base.Ui32(i(1))))
	e = h
	goto c
o:
	aP = 0
	*B(p.Add(a, v(u(c))+225)) = b(aP)
	goto d
a:
	aM = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto p
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
f:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 225, 1))))
	if Y != 0 {
		goto g
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if u(Z) < 2 {
		goto g
	}
	g = 50
q:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if s == 47 {
		goto h
	}
	if s == 92 {
		goto h
	}
	l = -1
	t = g + l
	if t != l {
		g = t
		goto q
	}
	w = l
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = 10876
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4))) = w + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = 6059
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*I(p.Add(a, u(d))) = 65536
	aa = Fn16056(m, 1, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 1))))
	if ac != 0 {
		goto s
	}
	K = *J(p.Add(a, v(u(c))+48))
	if f == 0 {
		goto t
	}
	if K == 0 {
		goto i
	}
u:
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18404844, 4)))
	if ae == ad {
		goto v
	}
	x = 18404848
	af = i(*B(p.Add(a, base.MemoryEA(m, 18404848, 0, 1))))
	if af&15 != 0 {
		goto w
	}
	y = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(y), base.Ui32(i(10))))
	if ag == y {
		goto x
	}
w:
	ah = Fn9547(m, x, 0)
	a = m.M
x:
	ai = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18404876, 4)))
	A = z + 1
	*I(p.Add(a, k[29])) = A
	aj = *I(p.Add(a, k[30]))
	if u(aj) < u(A) {
		goto y
	}
	ak = Fn9550(m, 18404848)
	a = m.M
v:
	al = 1
	*B(p.Add(a, v(u(c))+227)) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5196, 4)))
	*I(p.Add(a, v(u(c))+268)) = am
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 5208, 8)))
	*J(p.Add(a, v(u(c))+272)) = aV
	C = 0
z:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 1))))
	if ar&16 == 0 {
		goto A
	}
	Fn58918(m, c, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
A:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if u(at) < 2 {
		goto B
	}
	au = Fn58906(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = 0
	if C != 0 {
		goto o
	}
	D = 0
	*B(p.Add(a, v(u(c))+227)) = b(D)
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18404844, 4)))
	if aw == D {
		goto C
	}
	E = 18404848
	ax = i(*B(p.Add(a, base.MemoryEA(m, 18404848, 0, 1))))
	if ax&15 != 0 {
		goto D
	}
	F = 0
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(4), 4))), base.Ui32(F), base.Ui32(i(10))))
	if ay == F {
		goto E
	}
D:
	az = Fn9547(m, E, 0)
	a = m.M
E:
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18404876, 4)))
	*I(p.Add(a, k[29])) = aB + -1
	aC = 18404880
	aD = *I(p.Add(a, base.MemoryEA(m, 18404880, 0, 4)))
	if aD != 0 {
		goto F
	}
	aE = Fn9521(m, aC, 1)
	a = m.M
G:
	aI = Fn9550(m, 18404848)
	a = m.M
C:
	aJ = 0
	*B(p.Add(a, v(u(c))+225)) = b(aJ)
	Fn58907(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
h:
	w = g
	goto r
e:
	Fn58908(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
i:
	C = 1
	goto z
s:
	if f == 0 {
		goto e
	}
	goto i
t:
	if K == 0 {
		goto e
	}
	Fn57027(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
y:
	an = 0
	*I(p.Add(a, k[29])) = z
	ao = Fn9520(m, 18404880, 18404848, an)
	a = m.M
	ap = Fn9550(m, 18404848)
	a = m.M
	goto u
F:
	aF = *I(p.Add(a, base.MemoryEA(m, 18404880, 12, 4)))
	if aF == 0 {
		goto H
	}
	G = 18404888
I:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, 18404888, 0, 4)))
	aG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != aG {
		goto I
	}
	aH = Fn9368(m, G, 1)
	a = m.M
H:
	goto G
p:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53095(m *base.Module) {
	a := m.M
	var z, b, A, C, D, E, F, g, G, H, h, K, L, N, O, l i
	var n, P, Q, R, S, o, T, V, W, X, Y, Z, aa, ab, e, ac i
	var ad, ae, af, ag, q, ah, ai, aj, ak, r, al, am, an, ao, s, ap i
	var t, w, x, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var f, aC, aD, y, c, aE, d j
	_, _, _, _, _, _ = V, Z, ac, ai, am, aq
	z = m.G0
	b = z - 768
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	C = base.I32_rem_u_s(i(1048576), A)
	if C != 0 {
		goto c
	}
	D = 0
	f = *J(p.Add(a, base.MemoryEA(m, 0, 18469328, 8)))
	if base.B2i32(f&1048575 == 0) == D {
		goto d
	}
	if f == 0 {
		goto e
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18469336, 8))) = f
	F = *I(p.Add(a, k[31]))
	if F == E {
		goto f
	}
	g = Fn52852(m, 362325)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	h = *I(p.Add(a, k[31]))
	if h == H {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, 239646, 25, b+152)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	O = 0
	l = *I(p.Add(a, k[31]))
	if l == O {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, 13366, 24, b+152)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto j
	}
	S = *I(p.Add(a, v(u(b))+152))
	if S == 1 {
		goto k
	}
	if g == 0 {
		goto l
	}
	o = Fn52838(m, b+616, 2, 13869)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150336
	V = Fn59015(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	if n == 1 {
		goto m
	}
	X = Fn52838(m, b+464, 2, 13870)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	ac = Fn59015(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	ae = 0
	af = i(*B(p.Add(a, k[32])))
	if af == ae {
		goto o
	}
	ag = 0
	y = *J(p.Add(a, k[33]))
	if base.B2i32(y&1048575 == 0) == ag {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = j(v(y) >> 20)
	q = Fn53203(m, b+160, 2, 13906, b+152)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150336
	ai = Fn59015(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ak != 1 {
		goto b
	}
	r = Fn52838(m, b, 2, 13991)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150336
	am = Fn59015(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	aE = *J(p.Add(a, k[33]))
	d = aE
q:
	if v(d) <= 8388607 {
		goto r
	}
	if 549755813889 <= v(d) {
		goto s
	}
	if base.B2i32(d&1048575 == 0) == 0 {
		goto t
	}
f:
	m.G0 = b + 768
	return
t:
	Fn58989(m, 1087151, 518332, 4707)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 763139, 518332, 4706)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 469793, 518332, 4705)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 1087151, 518332, 4695)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 84122, 518332, 4537)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 207055, 518332, 4535)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 84122, 518332, 4537)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 207055, 518332, 4535)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1082197, 518332, 4656)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1087099, 518332, 4655)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1087074, 518332, 4654)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
u:
	ao = i(*B(p.Add(a, k[32])))
	if ao != 1 {
		goto b
	}
	s = Fn8051(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = i(u(s) >> 1)
	w = 16
	if u(t) < u(w) {
		goto v
	}
	x = w
w:
	if u(s) < 2 {
		goto x
	}
	c = base.I64_extend_i32_u(x) << 30
y:
	*J(p.Add(a, k[33])) = c
	aq = 0
	*J(p.Add(a, k[34])) = c
	*J(p.Add(a, k[35])) = c
	d = c
	goto q
k:
	if (g^-1)&base.B2i32(n == 1) != 0 {
		goto u
	}
	Z = 0
	aC = *J(p.Add(a, k[36]))
	aD = j(*U(p.Add(a, k[37])))
	*J(p.Add(a, k[33])) = aC * aD
	aa = Fn53202(m, b+312, 2, 13907, 18469336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
	goto n
v:
	x = t
	goto w
x:
	c = 8388608
	goto y
}
func Fn53210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, X, b, Y, Z, n, aa, ab, B, ac, ad, ae, o, q, e, C i
	var r, af, D, ag, E, F, ah, ai, aj, G, ak, al, am, an, ao, s i
	var H, f, t, K, c, L, ap, aq, ar, as, w, x, g, N, y, at i
	var O, au, P, Q, av, aw, ax, R, ay, az, aA, aB, aC, z, aD, aE i
	var aF, aG, aH, h, aI, l, T, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, V, a2, a3 i
	var d, a4, W, a5, a6 j
	_, _, _, _, _, _, _, _, _ = ab, aq, aD, aK, aM, aO, aQ, aT, aV
	A = 0
	X = m.G0
	b = X - 192
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(18406544), 4)))))
	if Y == A {
		goto i
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18406544), 4)))))
	if Z != 7 {
		goto j
	}
i:
	base.MemoryCopy(m, i(18467960), i(1233486), i(33))
	n = 0
	aa = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18406544), 4))), u(aa))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18406548), 4))), u(n))
	ab = base.AtomicFence(m)
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if 1073741823 < d {
		goto d
	}
	if u(B) < 2 {
		goto d
	}
	Fn25222(m, l0, 1, 1210, 1372273, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	base.MemoryCopy(m, i(18467960), i(1258296), i(47))
	V = 0
	a2 = 7
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V, i(18406544), 4))), u(a2))
	a3 = 100
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V, i(18406548), 4))), u(a3))
f:
	m.G0 = b + 192
	return
k:
	aZ = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < aZ {
		goto e
	}
	a0 = *I(p.Add(a, v(u(b))+40))
	a1 = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
	goto e
b:
	h = Fn52838(m, b+40, 3, 12398)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	l = h + 4
	T = 18467960
	aJ = Fn9478(m, T)
	a = m.M
	aK = Fn9639(m, l, T, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = Fn9639(m, l, 1543159, 12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = Fn8123(m, l, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = Fn9639(m, l, 1419363, 7)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aV = Fn59015(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18514316, 4)))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = base.I64_extend_i32_u(c)
	goto f
l:
	aF = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < aF {
		goto b
	}
	aG = *I(p.Add(a, v(u(b))+40))
	aH = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
	goto b
j:
	z = 0
	aD = Fn24115(m, l0, 3166, z, 1, z, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
d:
	if d < 4294967296 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 52, 4)))
	o = 1231
	q = 0
	e = -40
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if o < r {
		goto g
	}
	if C+r <= o {
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	D = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+(o-r)<<(uint(D)%32)+q<<(uint(D)%32))), 0, 4)))
	F = ag
o:
	Fn7984(m, b+40, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	*I(p.Add(a, u(b))) = 361013
	if aj < 0 {
		goto p
	}
	G = b + 40
q:
	*I(p.Add(a, v(u(b))+4)) = G
	Fn25222(m, l0, 1, 1231, F, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	goto k
a:
	return
m:
	s = base.I32_wrap_i64(d)
	H = 5242880
	if u(H) < u(s) {
		goto s
	}
	f = H
t:
	W = *J(p.Add(a, k[38]))
	t = B * base.I32_wrap_i64(W)
	K = base.I32_div_u_s(f, t)
	if f-K*t != 0 {
		goto u
	}
	c = f
v:
	L = *I(p.Add(a, k[39]))
	if L == s {
		goto b
	}
	if L != c {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = W
	Fn25222(m, l0, 1, 1210, 1156824, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
x:
	F = 433701
	goto o
g:
	E = e + 4
	if E != 0 {
		q = C + q
		e = E
		goto n
	}
	goto x
p:
	G = ai
	goto q
r:
	al = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < am {
		goto y
	}
	an = *I(p.Add(a, v(u(b))+40))
	ao = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, an, ao&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
s:
	f = s
	goto t
u:
	c = (K + 1) * t
	goto v
w:
	*I(p.Add(a, k[39])) = c
	aq = base.AtomicFence(m)
	if d == base.I64_extend_i32_u(c) {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 52, 4)))
	w = 1292
	x = 0
	g = -40
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if w < y {
		goto h
	}
	if N+y <= w {
		goto h
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	O = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+(w-y)<<(uint(O)%32)+x<<(uint(O)%32))), 0, 4)))
	Q = au
A:
	Fn7984(m, b+40, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	*I(p.Add(a, v(u(b))+32)) = 361013
	if ax < 0 {
		goto B
	}
	R = b + 40
C:
	*I(p.Add(a, v(u(b))+36)) = R
	Fn25222(m, l0, 1, 1292, Q, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto D
	}
	goto l
E:
	Q = 433701
	goto A
h:
	P = g + 4
	if P != 0 {
		x = N + x
		g = P
		goto z
	}
	goto E
B:
	R = aw
	goto C
D:
	az = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aA {
		goto F
	}
	aB = *I(p.Add(a, v(u(b))+40))
	aC = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
c:
	aS = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = Fn59015(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
}
func Fn53970(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var az, c, e, x, L, N, aA, aB, aC, O, P, aD, aE, aF, aG, q i
	var Q, d, y, l, R, S, aH, aI, aJ, T, V, aK, aL, aM, aN, W i
	var aO, aP, aQ, aR, aS, n, aT, aU, aV, X, aW, z, r, s, Y, Z i
	var aa, ab, ac, ad, A, o, C, ae, D, aX, aY, t, aZ, af, E, F i
	var a0, ag, ah, ai, aj, G, K, a1, a2, w, a3, a4, a5, a6, a7, a8 i
	var f, ak, al, am, an, ao, ap, aq, g, k, ar, as, at, au, av, aw j
	var ax, a9, ay, ba, bb j
	_, _, _, _, _, _ = aA, aD, aH, aK, a5, a7
	az = m.G0
	c = az - 1264
	m.G0 = c
	base.MemoryFill(m, c+1176, i(0), i(63))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1248)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1240, 8))) = f
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = e
	x = 1
	*B(p.Add(a, v(u(c))+1256)) = b(x)
	L = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = e
	N = c + 60
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, v(u(c))+40)) = f
	*I(p.Add(a, v(u(c))+580)) = e
	*J(p.Add(a, v(u(c))+572)) = f
	*I(p.Add(a, v(u(c))+44)) = N
	aA = 52
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4)))))
	aC = aB + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4))), u(aC))
	O = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = e
	P = c + 604
	*I(p.Add(a, u(O))) = P
	*J(p.Add(a, v(u(c))+584)) = f
	*I(p.Add(a, v(u(c))+1124)) = e
	*J(p.Add(a, v(u(c))+1116)) = f
	*I(p.Add(a, v(u(c))+588)) = P
	aD = 596
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4)))))
	aF = aE + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4))), u(aF))
	*I(p.Add(a, v(u(c))+1132)) = e
	*B(p.Add(a, v(u(c))+1130)) = b(e)
	*I(p.Add(a, v(u(c))+1144)) = e
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = l2<<(uint(ak)%64) | l2&al<<(uint(am)%64) | (l2&an<<(uint(ao)%64) | l2&ap<<(uint(aq)%64)) | (j(v(l2)>>(uint(aq)%64))&ap | j(v(l2)>>(uint(ao)%64))&an | (j(v(l2)>>(uint(am)%64))&al | j(v(l2)>>(uint(ak)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = 8
	*B(p.Add(a, v(u(q))+4)) = b(e)
	*I(p.Add(a, u(q))) = Q
	d = c + 40
	y = 1
	l = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	R = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(y)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = g
	S = c + 604
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = l
	*I(p.Add(a, u(R))) = S
	aH = 556
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aJ = aI + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aJ))
	*J(p.Add(a, u(d))) = g
	T = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = l
	V = c + 60
	*I(p.Add(a, v(u(d))+4)) = V
	*I(p.Add(a, u(T))) = V
	aK = 12
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aM = aL + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aM))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aN = *I(p.Add(a, u(l1)))
	W = 0
	aO = *I(p.Add(a, v(u(l1))+16))
	Fn54348(m, aN, W, aO, 4, 1, c+1176, W, 505635, 5587, c+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+1224))
	aR = *I(p.Add(a, v(u(l1))+16))
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aR)), 2, 2))))
	if aQ != aS {
		goto e
	}
	*J(p.Add(a, u(c))) = 21474836488
	n = *I(p.Add(a, v(u(c))+1184))
	aT = *I(p.Add(a, u(l1)))
	Fn53973(m, n, 0, aT, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(c))+20))
	X = 268435455
	k = *J(p.Add(a, base.MemoryEA(m, v(u(n+aV&X)), 0, 8)))
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = k<<(uint(ar)%64) | k&as<<(uint(at)%64) | (k&au<<(uint(av)%64) | k&aw<<(uint(ax)%64)) | (j(v(k)>>(uint(ax)%64))&aw | j(v(k)>>(uint(av)%64))&au | (j(v(k)>>(uint(at)%64))&as | j(v(k)>>(uint(ar)%64))))
	aW = *I(p.Add(a, v(u(c))+24))
	z = aW & X
	r = *I(p.Add(a, v(u(c))+28))
	if 0 <= r {
		goto f
	}
	s = -1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
	Y = n + z
	A = Y
	o = l0 + 4
	C = Y + s
	ae = s
	D = l0 + 8
g:
	Fn43584(m, l0, ae)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if A == C {
		aj = af
		goto i
	}
	E = A
	F = af
j:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(a0)
	ag = 1
	ah = F + ag
	ai = E + ag
	if ai != C {
		E = ai
		F = ah
		goto j
	}
	aj = ah
i:
	*I(p.Add(a, u(o))) = aj
	G = o
	K = D
c:
	Fn57561(m, c+40)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto k
	}
	a7 = Fn53157(m, c+40)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	m.G0 = c + 1264
	return
a:
	a4 = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn53157(m, c+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
d:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	ay = 0
	*J(p.Add(a, u(l0))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = ay
	G = l0 + 4
	K = l0 + 8
	goto c
l:
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = Z
	*J(p.Add(a, u(l0))) = 0
	aa = l0 + 8
	ab = l0 + 4
	ac = r & 268435455
	ad = ac - z
	if ad == Z {
		G = ab
		K = aa
		goto c
	}
	A = n + z
	o = ab
	C = n + ac
	ae = ad
	D = aa
	goto g
f:
	if r&536870912 != 0 {
		s = -2
		goto b
	}
	if r&268435456 == 0 {
		goto l
	}
	s = -5
	goto b
h:
	aY = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = t
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9018(m, t, aZ-t)
	a = m.M
m:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
k:
	a2 = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = w
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9018(m, w, a3-w)
	a = m.M
n:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
}
func Fn54563(m *base.Module) {
	var A u
	a := m.M
	var ar, as, b, B, R, T, C, r, at, au, av, aw, V, D, ax, W i
	var ay, az, aA, aB, aC, aD, aE, E, X, Y, F, s, aF, aG, aH, aI i
	var Z, G, aJ, aa, aK, aL, aM, aN, aO, aP, aQ, aR, aS, t, aT, H i
	var ab, e, aU, aV, aW, aX, aY, aZ, w, a0, K, ac, f, a1, a2, a3 i
	var a4, a5, a6, a7, a8, c, a9, g, ba, bb, L, l, N, ad, bc, bd i
	var be, bf, ae, x, bg, bh, bi, bj, bk, d, bl, h, bm, bn, O, n i
	var P, af, bo, bp, bq, br, Q, ag, bs, bt, o, y, bu, bv, q, z i
	var bw, ah, ai, bx, by, aj, bz, bA, bB i
	var ak, al, bC, am, an, ao, bD, ap, aq j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = av, ay, aA, aC, aH, aK, aM, aO, aQ, aT, aX, a0, bi, bx, bz
	ar = 0
	as = m.G0
	b = as - 160
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18407776, 4)))
	if B == ar {
		goto c
	}
	ak = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if R == T {
		an = ak
		goto j
	}
	al = ak
	C = R
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 8)))
	at = *I(p.Add(a, u(r)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	Fn9058(m, r)
	a = m.M
	am = bC + al
	V = C + 4
	if V != T {
		al = am
		C = V
		goto k
	}
	an = am
j:
	D = Fn52838(m, b+8, 3, 13854)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150376
	W = D + 4
	ay = Fn9639(m, W, 1548755, 37)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn8127(m, W, an)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn59015(m, D)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18407784, 4)))
	if E == aE {
		goto l
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if X != Y {
		goto m
	}
	aq = 0
n:
	G = Fn52838(m, b+8, 3, 13855)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11150376
	aa = G + 4
	aK = Fn9639(m, aa, 1548793, 42)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn8127(m, aa, aq)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn59015(m, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
l:
	aQ = 0
	aR = *I(p.Add(a, k[40]))
	aS = *I(p.Add(a, k[41]))
	t = aS
o:
	if t != aR {
		goto p
	}
	aT = 18407728
	H = *I(p.Add(a, k[41]))
	ab = *I(p.Add(a, base.MemoryEA(m, 18407728, 4, 4)))
	if H == ab {
		goto q
	}
	e = ab + -16
r:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if -1 < aU {
		goto s
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
s:
	if e+-4 != H {
		e = e + -20
		goto r
	}
q:
	*I(p.Add(a, k[40])) = H
	aX = 0
	aY = *I(p.Add(a, k[42]))
	aZ = *I(p.Add(a, k[43]))
	w = aZ
t:
	if w != aY {
		goto u
	}
	a0 = 18407740
	K = *I(p.Add(a, k[43]))
	ac = *I(p.Add(a, base.MemoryEA(m, 18407740, 4, 4)))
	if K == ac {
		goto v
	}
	f = ac + -16
w:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
	if -1 < a1 {
		goto x
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
x:
	if f+-4 != K {
		f = f + -20
		goto w
	}
v:
	*I(p.Add(a, k[42])) = K
	Fn54562(m, 18407756)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn54562(m, 18407760)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn54562(m, 18407716)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn54562(m, 18407720)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	c = *I(p.Add(a, k[44]))
	if c == a8 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	g = a9
e:
	A++
	if A&8191 == 0 {
		base.SpinRelax()
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	L = ba + bb&g<<3
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4)))))
	N = g + 1
	if l != N {
		goto y
	}
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4))), base.Ui32(g), base.Ui32(l)))
	if ad == g {
		goto z
	}
	g = ad
	goto e
c:
	m.G0 = b + 160
	return
b:
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ao = 0
	F = X
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 8)))
	aF = *I(p.Add(a, u(s)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn9058(m, s)
	a = m.M
	ap = bD + ao
	Z = F + 4
	if Z != Y {
		ao = ap
		F = Z
		goto A
	}
	aq = ap
	goto n
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aj == -1 {
		goto B
	}
	bz = Fn57604(m, aj)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
B:
	t = t + 20
	goto o
u:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if ai == -1 {
		goto C
	}
	bx = Fn57604(m, ai)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
C:
	w = w + 20
	goto t
d:
	bt = 0
	o = *I(p.Add(a, k[45]))
	if o == bt {
		goto D
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if y == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = y
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn9018(m, y, bu-y)
	a = m.M
E:
	Fn9058(m, o)
	a = m.M
D:
	bv = 0
	q = *I(p.Add(a, k[46]))
	if q == bv {
		goto F
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if z == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = z
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn9018(m, z, bw-z)
	a = m.M
G:
	Fn9058(m, q)
	a = m.M
F:
	ah = 0
	*I(p.Add(a, k[46])) = ah
	*I(p.Add(a, k[45])) = ah
	goto c
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 4)))
	if ag == 0 {
		goto H
	}
	Fn9058(m, ag+-16)
	a = m.M
H:
	Fn9058(m, Q)
	a = m.M
	bs = 0
	*I(p.Add(a, k[44])) = bs
	goto d
I:
	if base.B2i32(l == N) == 0 {
		Q = c
		goto f
	}
	ae = c
J:
	x = *I(p.Add(a, v(u(b))+8))
	if x == 0 {
		d = ae
		goto K
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, x)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	Fn9058(m, x)
	a = m.M
	bk = *I(p.Add(a, k[44]))
	d = bk
K:
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(204), 4)))))
	h = bl
g:
	A++
	if A&8191 == 0 {
		base.SpinRelax()
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	O = bm + bn&h<<3
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	P = h + 1
	if n != P {
		goto L
	}
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(204), 4))), base.Ui32(h), base.Ui32(n)))
	if af == h {
		goto M
	}
	h = af
	goto g
h:
	goto I
z:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = bd
	be = *I(p.Add(a, v(u(c))+68))
	bf = be + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(bf))
	goto h
y:
	if l < N {
		goto h
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	g = bc
	goto e
N:
	Q = d
	goto f
O:
	if n == P {
		ae = d
		goto J
	}
	goto N
i:
	goto O
M:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = bp
	bq = *I(p.Add(a, v(u(d))+68))
	br = bq + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), u(br))
	goto i
L:
	if n < P {
		goto i
	}
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(204), 4)))))
	h = bo
	goto g
}
func Fn54950(m *base.Module) int32 {
	a := m.M
	var ac, d, ad, ae, e, A, o, C, af, n, q, ag, D, c, r, E i
	var ah, ai, aj, ak, al, g, am, F, an, h, ao, ap, aq, ar, as, at i
	var au, av, G, aw, ax, ay, az, aA, H, K, s, L, N, t, O, P i
	var aB, aC, aD, aE, aF, w, aG, Q, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, x, R, S, aQ, aR, f, T, V, aS, aT, aU, aV, W, X, aW i
	var aX, Y, aY, l, y, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, z, a8, a9, ba, bb, bc, bd, Z, be, bf, aa, ab, bg, bh j
	_, _, _, _, _ = at, aw, aB, a4, a7
	ac = m.G0
	d = ac - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 2883
	*I(p.Add(a, v(u(d))+36)) = 504076
	a6 = *J(p.Add(a, v(u(d))+36))
	*J(p.Add(a, v(u(d))+16)) = a6
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18408732, 4)))
	Fn52839(m, ad, d+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = *I(p.Add(a, k[47]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if A != 0 {
		goto e
	}
	l = e
	y = 0
b:
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, l, i(28))
	if a0 != 1 {
		goto f
	}
	a1 = 0
	base.AtomicStore32_8(m, l, i(28), a1)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[48])) = a5 + 1
f:
	m.G0 = d + 48
	return y
a:
	return 0
e:
	o = *I(p.Add(a, v(u(e))+56))
	if o != 0 {
		goto g
	}
	C = 0
	c = C
	r = C
h:
	if u(o) <= u(r) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 2
	E = A + -1
	*I(p.Add(a, v(u(e))+60)) = E
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	*I(p.Add(a, v(u(e))+64)) = ah + 1
	ai = *I(p.Add(a, k[49]))
	if E != 0 {
		g = e
		goto i
	}
	aj = *I(p.Add(a, v(u(e))+32))
	a7 = Fn57690(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, k[47]))
	g = al
i:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 1))))
	if am != 0 {
		goto j
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	F = 0
	f = g
	T = F
	V = F
	aa = z
	ab = z
k:
	*I(p.Add(a, u(c))) = 3
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	*I(p.Add(a, v(u(f))+68)) = aS + 1
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, v(u(c))+24)) = bg + ab
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = bh + aa
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+40)) = aT + V
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, v(u(c))+44)) = aU + T
	aV = *I(p.Add(a, v(u(f))+64))
	W = aV + -1
	*I(p.Add(a, v(u(f))+64)) = W
	X = *I(p.Add(a, v(u(f))+60))
	if X|W != 0 {
		l = f
		y = X
		goto b
	}
	aW = *I(p.Add(a, v(u(f))+36))
	Fn57688(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = *I(p.Add(a, k[47]))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 60, 4)))
	l = Y
	y = aY
	goto b
j:
	h = ai + r*9120
	ao = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(ao))
	ap = base.AtomicLoad32_8u(m, g, i(28))
	if ap != 1 {
		goto l
	}
	aq = 0
	base.AtomicStore32_8(m, g, i(28), aq)
	ar = *I(p.Add(a, v(u(g))+4))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[48])) = au + 1
l:
	a8 = Fn7923(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 0
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(9016), 4)))))
	aw = base.AtomicFence(m)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 240, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 244, 4)))
	if u(ax) < u(ay) {
		goto m
	}
	az = *I(p.Add(a, k[50]))
	t = az
n:
	O = 0
	if u(G) < u(t) {
		goto o
	}
	P = t
p:
	aB = Fn54935(m, h, O, P, 0, d+44)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(d))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aD
	a9 = Fn7923(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	w = *I(p.Add(a, k[47]))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 1))))
	if aG == aF {
		x = O
		goto d
	}
	Q = 1
	aH = i(*B(p.Add(a, v(u(w))+40)))
	if aH != Q {
		goto q
	}
	ba = Fn7923(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(c))+4))
	aK = *I(p.Add(a, k[47]))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 48, 8)))
	aL = Fn54935(m, h, 1, aJ, bb, c+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(aL)
	bc = Fn7923(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bd = base.I64_div_s(bc-ba, j(1000000))
	aO = *I(p.Add(a, k[47]))
	R = aO
	S = Q
	Z = bd
r:
	*I(p.Add(a, v(u(d))+32)) = 2943
	*I(p.Add(a, v(u(d))+28)) = 504076
	be = *J(p.Add(a, v(u(d))+28))
	*J(p.Add(a, v(u(d))+8)) = be
	Fn52839(m, R, d+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bf = base.I64_div_s(a9-a8, j(1000000))
	aR = *I(p.Add(a, k[47]))
	f = aR
	T = S
	V = 1
	aa = Z
	ab = bf
	goto k
c:
	Fn58989(m, 106201, 504076, 2899)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	n = af
	q = 0
s:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ag == 1 {
		c = n
		r = q
		goto h
	}
	D = q + 1
	if o != D {
		n = n + 48
		q = D
		goto s
	}
	goto c
m:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(8964), 4)))))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8968, 4)))
	K = H - aA
	if u(H) < u(K) {
		goto t
	}
	s = K
u:
	L = *I(p.Add(a, k[50]))
	if u(L) < u(s) {
		goto v
	}
	N = L
w:
	t = N
	goto n
t:
	s = 0
	goto u
v:
	N = s
	goto w
o:
	P = G
	goto p
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	R = w
	S = x
	Z = 0
	goto r
q:
	aP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(aP)
	x = 0
	goto d
}
func Fn55696(m *base.Module) int32 {
	a := m.M
	var T, c, W, X, Y, Z, aa, ab, q, D, ac, E, ad, F, h, ae i
	var G, f, d, l, H, af, r, ag, K, L, n, o, ah, x, N, e i
	var ai, O, aj, ak, al, am, an, ao, ap, aq, ar, y, as, at, au, P i
	var av, aw, ax, ay, Q, az, aA, aB, aC, z, aD, aE, aF, aG, aH, aI i
	var aJ, aK, R, aL, g, A, s, aM, C, aN, t, aO i
	var w, aP, aQ, S, aR, aS, aT, aU j
	_, _, _, _ = ap, aE, aH, aJ
	T = m.G0
	c = T - 208
	m.G0 = c
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if W != 1 {
		C = 0
		goto d
	}
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	Fn58835(m, c+20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(c))+24))
	ab = *I(p.Add(a, v(u(c))+20))
	q = ab
g:
	if q != aa {
		goto h
	}
	A = 0
i:
	s = *I(p.Add(a, v(u(c))+20))
	if s == 0 {
		C = A
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = s
	aM = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, s, aM-s)
	a = m.M
	C = A
d:
	m.G0 = c + 208
	return C
a:
	aN = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if t == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = t
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn9018(m, t, aO-t)
	a = m.M
j:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	return 0
k:
	A = g
	goto i
h:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = Y
	*J(p.Add(a, v(u(c))+192)) = w
	D = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	E = base.I32_wrap_i64(w) & 255 * 192
	aP = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ac+E+824, i(0), 8)))))
	if v(w) < v(aP) {
		g = D
		goto c
	}
	ad = *I(p.Add(a, k[51]))
	*I(p.Add(a, v(u(c))+36)) = 226
	*I(p.Add(a, v(u(c))+32)) = 500776
	aQ = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = aQ
	F = ad + E
	h = F + 704
	Fn52839(m, h, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+32)) = w
	G = F + 800
	f = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if d == f {
		e = f
		goto b
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	l = base.I32_wrap_i64(j(v(S) >> 8))
	H = base.I32_popcnt(d)
	if 1 < u(H) {
		goto l
	}
	r = (d + -1) & l
e:
	ag = *I(p.Add(a, u(G)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ag+r<<2)), 0, 4)))
	if K == 0 {
		e = f
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		e = f
		goto b
	}
	n = L
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == l {
		goto n
	}
	if 1 < u(H) {
		goto o
	}
	x = o & (d + -1)
f:
	if x != r {
		e = f
		goto b
	}
p:
	N = *I(p.Add(a, u(n)))
	if N != 0 {
		n = N
		goto m
	}
	e = f
b:
	if e != 0 {
		goto q
	}
	O = 1
r:
	aj = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(aj))
	ak = base.AtomicLoad32_8u(m, h, i(28))
	if ak != 1 {
		goto s
	}
	al = 0
	base.AtomicStore32_8(m, h, i(28), al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto t
	}
	ap = 0
	aq = *I(p.Add(a, k[48]))
	*I(p.Add(a, k[48])) = aq + 1
s:
	if O != 0 {
		g = D
		goto c
	}
	ar = 0
	*B(p.Add(a, v(u(c))+191)) = b(ar)
	*I(p.Add(a, v(u(c))+44)) = 11165040
	*I(p.Add(a, v(u(c))+40)) = 23483
	*I(p.Add(a, v(u(c))+36)) = c + 204
	*I(p.Add(a, v(u(c))+32)) = c + 192
	y = Fn55003(m, 10, 300, 5, c+32, 0, c+191)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto u
	}
	ay = *I(p.Add(a, v(u(c))+44))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if Q == 0 {
		goto v
	}
	az = *I(p.Add(a, v(u(c))+32))
	m.T0[Q].(func(*base.Module, i))(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto w
	}
v:
	if y != 0 {
		g = y
		goto c
	}
	aC = i(*B(p.Add(a, v(u(c))+191)))
	if aC&1 == 0 {
		g = y
		goto c
	}
	z = Fn52838(m, c+32, 3, 11975)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150376
	aE = Fn9639(m, c+36, 57976, 45)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto x
	}
	aJ = Fn59015(m, z)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 1815
	*I(p.Add(a, u(c))) = 1116530
	Fn52178(m, R, 0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = R
c:
	if g == 0 {
		q = q + 8
		goto g
	}
	goto k
l:
	if u(l) < u(d) {
		r = l
		goto e
	}
	af = base.I32_rem_u_s(l, d)
	r = af
	goto e
n:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if aR != S {
		goto p
	}
	e = n
	goto b
o:
	if u(o) < u(d) {
		x = o
		goto f
	}
	ah = base.I32_rem_u_s(o, d)
	x = ah
	goto f
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	O = base.B2i32(ai == 0)
	goto r
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	at = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if P == 0 {
		goto y
	}
	av = *I(p.Add(a, v(u(c))+32))
	m.T0[P].(func(*base.Module, i))(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto z
	}
y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aG = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = Fn59015(m, z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
}
func Fn56438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, d, ac, ad, z i
	var ae, af, ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, ar, as i
	var A, g, e, at, n, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D i
	var aS, E, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, F, G, H, q i
	var f, r, s, t, w, x, a2, a3, a4, a5, K, h, y, a6, L, a7 i
	var a8, a9, N, O, P, Q, R, b i
	var ba, bb, bc, bd j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *I(p.Add(a, u(l0)))
	aO = Fn56411(m, l2, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aR = *I(p.Add(a, v(u(l0))+4))
	D = Fn56411(m, l2, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	aT = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aT
	*I(p.Add(a, v(u(l0))+4)) = E
	aU = *I(p.Add(a, u(l0)))
	aV = Fn56411(m, l2, E, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	bc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bc, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a4 = Fn56411(m, l2, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = a6
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn56437(m, l0, A, g, e, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l1 + -4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aw = Fn56411(m, l2, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = az
	*I(p.Add(a, u(n))) = ay
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aC = Fn56411(m, l2, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aG = Fn56411(m, l2, B, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = C
	aJ = *I(p.Add(a, u(l0)))
	aK = Fn56411(m, l2, C, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = c
		goto b
	}
	bb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bb, j(32))
	return 1
h:
	Fn56437(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, u(l0)))
	aa = Fn56411(m, l2, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = l1 + -4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	z = Fn56411(m, l2, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ag
	*I(p.Add(a, u(d))) = af
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, u(l0)))
	aj = Fn56411(m, l2, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		b = c
		goto b
	}
	ba = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(ba, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = Fn56411(m, l2, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		b = c
		goto b
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(k))) = W
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		al = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = al
		*I(p.Add(a, u(d))) = l
		return 1
	}
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = am
	an = *I(p.Add(a, u(d)))
	ao = Fn56411(m, l2, an, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(d))) = aq
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		aX = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = aX
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = aY
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = Fn56411(m, l2, aZ, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	bd = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bd, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	a8 = Fn56411(m, l2, K, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn56612(m *base.Module) {
	a := m.M
	var W, c, X, Y, y, f, z, Z, aa, A, ab, C, D, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, d, r, g, E, F, al, am, an, G, K i
	var ao, ap, aq, ar, l, as, s, at, au, L, av, N, aw, t, ax, ay i
	var az, w, O, aA, aB, aC, aD, q, P, Q, R, S, aE, T, V, aF i
	var n, aG, aH, aI, aJ, aK, aL, aM i
	var x, o, e, aN, aO, aP j
	_, _, _, _, _, _, _ = Z, ac, al, ao, ax, aJ, aL
	W = m.G0
	c = W - 1328
	m.G0 = c
	base.MemoryFill(m, c+1152, i(0), i(63))
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1224)), 0, 8))) = x
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1244)), 0, 1))) = b(X)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1216, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1236, 8))) = x
	Y = 1
	*B(p.Add(a, v(u(c))+1232)) = b(Y)
	base.MemoryFill(m, c+1248, i(0), i(60))
	y = c + 24
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = o
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	z = c + 36
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, v(u(c))+556)) = f
	*J(p.Add(a, v(u(c))+548)) = o
	*I(p.Add(a, v(u(c))+20)) = z
	Z = 28
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	A = 1
	ab = aa + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(ab))
	C = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	D = c + 580
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, v(u(c))+560)) = o
	*I(p.Add(a, v(u(c))+1100)) = f
	*J(p.Add(a, v(u(c))+1092)) = o
	*I(p.Add(a, v(u(c))+564)) = D
	ac = 572
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	ae = ad + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(ae))
	*I(p.Add(a, v(u(c))+1108)) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, v(u(c))+1120)) = f
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 1))))
	if aj&1 == af {
		goto d
	}
	Fn58989(m, 1433881, 513745, 2823)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = Fn53157(m, c+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	m.G0 = c + 1328
	return
a:
	aI = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn53157(m, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
b:
	return
d:
	d = c + 16
	r = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	E = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(r)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	F = c + 580
	*I(p.Add(a, v(u(d))+548)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(E))) = F
	al = 556
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	an = am + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(an))
	*J(p.Add(a, u(d))) = e
	G = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	K = c + 36
	*I(p.Add(a, v(u(d))+4)) = K
	*I(p.Add(a, u(G))) = K
	ao = 12
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aq = ap + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aq))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ar = 1
	*B(p.Add(a, v(u(c))+1104)) = b(ar)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1284, 4))) = 3
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 4))) = l
	*B(p.Add(a, v(u(c))+1244)) = b(l)
	*J(p.Add(a, v(u(c))+1236)) = 4294967296
	*I(p.Add(a, v(u(c))+1248)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1300, 8))) = 0
	*I(p.Add(a, v(u(c))+1228)) = l
	*I(p.Add(a, v(u(c))+1260)) = l
	as = *I(p.Add(a, k[52]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 24, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 49, 1))))
	if au&128 == l {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = 565
	*I(p.Add(a, v(u(c))+1320)) = 338747
	aN = *J(p.Add(a, v(u(c))+1320))
	*J(p.Add(a, v(u(c))+8)) = aN
	L = 0
	Fn54362(m, L, s, c+1152, L, c+8, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	t = 0
	*I(p.Add(a, v(u(c))+1288)) = t
	*B(p.Add(a, v(u(c))+1244)) = b(t)
	*I(p.Add(a, v(u(c))+1280)) = 3
	ax = Fn54338(m, c+1152, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, k[53]))
	w = *I(p.Add(a, v(u(c))+1160))
	switch (az+-1)&w + -99 {
	case 0, 2:
		S = t
		goto c
	default:
	}
	O = 0
	aA = Fn57956(m, O, w, O, c+1316)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(c))+1316))
	if aC == 4 {
		goto i
	}
	Fn58989(m, 1056917, 513745, 2842)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = 568
	*I(p.Add(a, v(u(c))+1320)) = 338747
	aO = *J(p.Add(a, v(u(c))+1320))
	*J(p.Add(a, u(c))) = aO
	N = 0
	Fn54360(m, N, s, 1, c+1152, N, c, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto h
c:
	aE = *I(p.Add(a, v(u(c))+1292))
	Fn9058(m, aE)
	a = m.M
	T = 0
	*I(p.Add(a, v(u(c))+1292)) = T
	V = *I(p.Add(a, v(u(c))+1228))
	if V == T {
		goto j
	}
	Fn54401(m, V, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1228)) = 0
j:
	n = 0
	*I(p.Add(a, v(u(c))+1248)) = n
	*I(p.Add(a, v(u(c))+1168)) = n
	*I(p.Add(a, v(u(c))+1160)) = n
	*B(p.Add(a, v(u(c))+1244)) = b(n)
	*I(p.Add(a, v(u(c))+1288)) = n
	*I(p.Add(a, v(u(c))+1280)) = n
	*I(p.Add(a, v(u(c))+1240)) = 8
	Fn57561(m, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn53424(m, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(w+aA)), 0, 4)))
	P = 24
	Q = 65280
	R = 8
	S = q<<(uint(P)%32) | q&Q<<(uint(R)%32) | (i(u(q)>>(uint(R)%32))&Q | i(u(q)>>(uint(P)%32)))
	goto c
}
func Fn57160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, x, y, z, A, B, C, D, E, F i
	var G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, b i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am i
	var an, d, ao, ap, aq, ar, as, at, au, av, e, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, aM, aN, g, aO i
	var aP, h, aQ, aR, aS, aT, aU, aV, aW, k, aX, aY, l, aZ, a0, a1 i
	var a2, a3 i
	var a4, a5, a6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, r, t, x, z, B, D, F, H, L, S, V, ab, ae, ak, am
	_, _, _, _, _, _, _, _, _, _ = aq, at, az, aC, aI, aL, aR, aU, a0, a2
	n = Fn9639(m, l1, 1546117, 13)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch q + -1 {
	case 0:
		goto d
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
		goto j
	case 7:
		goto k
	default:
	}
b:
	L = Fn9639(m, l1, 1409934, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	if O == -1 {
		goto l
	}
	P = Fn9639(m, l1, 1019493, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	S = Fn8123(m, P, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if U == -1 {
		goto m
	}
	V = Fn9639(m, l1, 1409934, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = l0 + 8
n:
	Y = Fn9639(m, l1, 1019481, 11)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ab = Fn8123(m, Y, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ad == -1 {
		goto o
	}
	ae = Fn9639(m, l1, 1409934, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = l0 + 12
p:
	ah = Fn9639(m, l1, 1019470, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ak = Fn8119(m, ah, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if a4 == 4294967295 {
		goto q
	}
	am = Fn9639(m, l1, 1409934, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = l0 + 24
r:
	ao = Fn9639(m, l1, 1019421, 10)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aq = Fn8127(m, ao, a6)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
q:
	as = *I(p.Add(a, v(u(l0))+20))
	if as == -1 {
		goto s
	}
	at = Fn9639(m, l1, 1409934, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = l0 + 20
t:
	aw = Fn9639(m, l1, 1019370, 10)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = Fn8123(m, aw, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
s:
	aB = *I(p.Add(a, v(u(l0))+16))
	if aB == -1 {
		goto u
	}
	aC = Fn9639(m, l1, 1409934, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = l0 + 16
v:
	aF = Fn9639(m, l1, 1018753, 9)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aI = Fn8119(m, aF, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aK == 0 {
		goto w
	}
	aL = Fn9639(m, l1, 1409934, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = l0 + 32
x:
	aO = Fn9639(m, l1, 1018841, 15)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aQ = Fn9478(m, h)
	a = m.M
	aR = Fn9639(m, aO, h, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
w:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aT == 0 {
		goto c
	}
	aU = Fn9639(m, l1, 1409934, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	k = l0 + 36
y:
	aX = Fn9639(m, l1, 1018825, 15)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aZ = Fn9478(m, l)
	a = m.M
	a0 = Fn9639(m, aX, l, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
c:
	a2 = Fn9639(m, l1, 747386, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		return l1
	}
a:
	return 0
k:
	H = Fn9639(m, l1, 952816, 26)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	F = Fn9639(m, l1, 952843, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	D = Fn9639(m, l1, 943676, 12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	B = Fn9639(m, l1, 941430, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	z = Fn9639(m, l1, 835893, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	x = Fn9639(m, l1, 953023, 12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	t = Fn9639(m, l1, 953010, 12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	r = Fn9639(m, l1, 947058, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
z:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aW == 0 {
		goto c
	}
	k = l0 + 36
	goto y
A:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aN == 0 {
		goto z
	}
	g = l0 + 32
	goto x
B:
	aE = *I(p.Add(a, v(u(l0))+16))
	if aE == -1 {
		goto A
	}
	f = l0 + 16
	goto v
C:
	av = *I(p.Add(a, v(u(l0))+20))
	if av == -1 {
		goto B
	}
	e = l0 + 20
	goto t
D:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if a5 == 4294967295 {
		goto C
	}
	d = l0 + 24
	goto r
E:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ag == -1 {
		goto D
	}
	c = l0 + 12
	goto p
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if X == -1 {
		goto E
	}
	b = l0 + 8
	goto n
}
func Fn57245(m *base.Module, l0 int32) {
	a := m.M
	var ar, g, as, at, au, X, c, x, h, av, Y, e, r, Z, y, aw i
	var b, aa, ab, ax, ay, az, aA, aB, z, ac, k, ad, A, ae, C, D i
	var aC, s, af, n, E, ag, l, ah, F, ai, G, H, aD, t, aj, o i
	var ak, K, al, L, N, aE, q, w, aF, am, O, an, P, Q, aG, R i
	var aH, aI, ao, S, ap, T, U, aJ, W, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, d, a0, f, a1, a2, a3, a4, a5, aq, a6, a7, a8, a9 j
	_, _, _ = as, aw, aA
	ar = m.G0
	g = ar - 16
	m.G0 = g
	as = Fn57140(m, l0, g+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	Fn57236(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1652, 4)))
	c = l0 + 1656
	if X == c {
		goto g
	}
	x = l0 + 1648
	h = X
h:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))))
	if av != 0 {
		goto c
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if v(aX) < v(aY) {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Y == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(h))+28))
	r = Y
	Z = c
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aw = base.B2i32(u(y) < u(e))
	if u(y) < u(e) {
		goto j
	}
	b = r
k:
	if u(y) < u(e) {
		goto l
	}
	aa = 0
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r+aa)), 0, 4)))
	if ab != 0 {
		r = ab
		Z = b
		goto i
	}
	if b == c {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(e) < u(ax) {
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if ay != e {
		goto n
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if az == 1 {
		goto o
	}
	aA = Fn57140(m, l0, g+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	d = *J(p.Add(a, v(u(g))+8))
	if v(d) < v(aZ) {
		goto p
	}
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if v(d) < v(a0) {
		goto q
	}
p:
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	a1 = *J(p.Add(a, v(u(b))+48))
	if v(f) < v(a1) {
		goto r
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if v(f) < v(a2) {
		goto s
	}
r:
	if v(d) <= 8191 {
		goto t
	}
	if v(f) < v(d) {
		goto u
	}
	if d == f {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ac = l0 + 1656
	if z == ac {
		af = z
		goto e
	}
	k = z
v:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	if v(d) < v(a3) {
		goto w
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	if v(d) < v(a4) {
		af = k
		goto e
	}
w:
	ad = *I(p.Add(a, v(u(k))+4))
	if ad == 0 {
		goto x
	}
	A = ad
y:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ae != 0 {
		A = ae
		goto y
	}
	s = A
z:
	if s != ac {
		k = s
		goto v
	}
	n = s
A:
	if n == c {
		goto B
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	if v(d) < v(a5) {
		goto C
	}
	aq = f + -1
	E = *I(p.Add(a, v(u(x))+4))
	ag = l0 + 1656
	if E == ag {
		aj = E
		goto f
	}
	l = E
D:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	if v(aq) < v(a6) {
		goto E
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
	if v(aq) < v(a7) {
		aj = l
		goto f
	}
E:
	ah = *I(p.Add(a, v(u(l))+4))
	if ah == 0 {
		goto F
	}
	F = ah
G:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ai != 0 {
		F = ai
		goto G
	}
	t = F
H:
	if t != ag {
		l = t
		goto D
	}
	o = t
I:
	if o == c {
		goto J
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8)))
	if v(a8) < v(f) {
		goto K
	}
	ak = *I(p.Add(a, v(u(o))+4))
	if ak == 0 {
		goto L
	}
	K = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if al != 0 {
		K = al
		goto M
	}
	q = K
N:
	if q == c {
		goto O
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	if v(a9) < v(f) {
		goto P
	}
O:
	if n == q {
		goto d
	}
	w = n
Q:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	if aF == e {
		goto R
	}
	am = *I(p.Add(a, v(u(w))+4))
	if am == 0 {
		goto S
	}
	O = am
T:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if an != 0 {
		O = an
		goto T
	}
	R = O
U:
	if R != q {
		w = R
		goto Q
	}
d:
	Fn57226(m, x, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn57240(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	ao = *I(p.Add(a, v(u(h))+4))
	if ao == 0 {
		goto V
	}
	S = ao
W:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if ap != 0 {
		S = ap
		goto W
	}
	W = S
X:
	if W != c {
		h = W
		goto h
	}
g:
	m.G0 = g + 16
	return
a:
	return
R:
	Fn58989(m, 456284, 507661, 745)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn58989(m, 259370, 338192, 207)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn58989(m, 260838, 338192, 204)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn58989(m, 1470584, 338192, 203)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn58989(m, 259784, 338192, 200)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 1470563, 338192, 199)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 260922, 338192, 193)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 843754, 338192, 192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1426814, 507661, 741)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 1426871, 507661, 736)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 475430, 507661, 732)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 456165, 507661, 731)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1470454, 507661, 730)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b = Z
	goto k
l:
	aa = 4
	goto m
e:
	n = af
	goto A
x:
	C = k
Y:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aC {
		C = D
		goto Y
	}
	s = D
	goto z
f:
	o = aj
	goto I
F:
	G = l
Z:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aD {
		G = H
		goto Z
	}
	t = H
	goto H
L:
	L = o
aa:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aE {
		L = N
		goto aa
	}
	q = N
	goto N
S:
	P = w
ab:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != aG {
		P = Q
		goto ab
	}
	R = Q
	goto U
V:
	T = h
ac:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != aJ {
		T = U
		goto ac
	}
	W = U
	goto X
}
func Fn57301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, B, b, o, C, D, E, c, F, G, H, K, d, L, N, O i
	var P, Q, R, T, U, e, V, q, W, f, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, r, s, an, t, w, ao i
	var ap, aq, ar, x, y, z, as, at, g, h, k, l i
	var A, au, av, aw, ax, ay j
	n = 0
	B = m.G0
	b = B - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n
	A = 0
	*J(p.Add(a, v(u(b))+36)) = A
	*I(p.Add(a, v(u(b))+32)) = n
	*J(p.Add(a, v(u(b))+24)) = A
	o = Fn57294(m, l1, 249589, b+36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 10 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = o
b:
	k = *I(p.Add(a, v(u(b))+24))
	if k == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+28)) = k
	Fn9058(m, k)
	a = m.M
f:
	l = *I(p.Add(a, v(u(b))+36))
	if l == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+40)) = l
	Fn9058(m, l)
	a = m.M
g:
	m.G0 = b + 64
	return
a:
	at = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	Fn9058(m, g)
	a = m.M
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if h == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = h
	Fn9058(m, h)
	a = m.M
i:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	return
e:
	D = *I(p.Add(a, v(u(b))+40))
	E = *I(p.Add(a, v(u(b))+36))
	c = E
j:
	if c == D {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = F
	Fn53938(m, b+24, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn57274(m, b+48, l1, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn57300(m, b+48, 13902)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < ap {
		goto m
	}
	aq = *I(p.Add(a, v(u(b))+48))
	ar = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
m:
	if d == 10 {
		goto n
	}
	if d != 1504 {
		x = d
		goto o
	}
	x = 11
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+24))
	z = *I(p.Add(a, v(u(b))+28))
	Fn57302(m, l0+4, y, z, (z-y)>>2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 0 < R {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 101
	Fn57073(m, b+24, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn57278(m, b+12, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = Fn7953(m, b+12, 1074826, 13)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	q = e + 8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = W
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = av
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, u(q))) = 0
	f = Fn57300(m, b+48, 13902)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < ag {
		goto q
	}
	ah = *I(p.Add(a, v(u(b))+48))
	ai = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
q:
	aj = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < aj {
		goto r
	}
	ak = *I(p.Add(a, v(u(b))+12))
	al = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ak, al&2147483647)
	a = m.M
r:
	if f == 10 {
		goto c
	}
	if f != 1504 {
		goto s
	}
	am = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = am + -4
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*J(p.Add(a, u(l0))) = 10
	r = *I(p.Add(a, v(u(b))+24))
	s = *I(p.Add(a, v(u(b))+28))
	Fn57302(m, l0+4, r, s, (s-r)>>2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	N = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < O {
		goto t
	}
	P = *I(p.Add(a, v(u(b))+48))
	Q = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, P, Q&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = f
	t = *I(p.Add(a, v(u(b))+24))
	w = *I(p.Add(a, v(u(b))+28))
	Fn57302(m, l0+4, t, w, (w-t)>>2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	ac = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ad {
		goto u
	}
	ae = *I(p.Add(a, v(u(b))+12))
	af = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ae, af&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
p:
	Y = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < Z {
		goto v
	}
	aa = *I(p.Add(a, v(u(b))+48))
	ab = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto d
n:
	c = c + 4
	goto j
}
func Fn58484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, d, x, y, z, A, n, B, q, T, f, h, r, b, s, C i
	var D, t, c, E, o, F, U, w, W, X, Y, G, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, H, aj, K, L, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, e, N, av, aw, l i
	var ax, ay, az, O, P, aA, g, Q, R, aB j
	_, _, _, _, _, _ = X, aa, ac, af, ao, at
	S = m.G0
	d = S - 160
	m.G0 = d
	if 338 <= l0 {
		goto h
	}
	x = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0*24)), 14862396, 4)))
	if y&x == 0 {
		goto i
	}
	if l0 == 336 {
		n = x
		B = 0
		goto j
	}
	z = y & 16
	A = l0 + base.B2i32(z == 0)
	if 336 < u(A) {
		goto e
	}
	n = A
	B = i(u(z) >> 4)
j:
	q = d + 12
	T = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	f = n
	h = n*24 + 14862384
	r = B
	b = n*96 + 18427072
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	C = s & 1
	D = base.B2i32(C == 0) & r
	if C != 0 {
		goto l
	}
	c = D
f:
	E = 1
	o = E << (uint(f) % 32)
	F = i(u(f)>>3) & 536870908
	if l1 != E {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 18427020, 4)))
	if U&o == 0 {
		goto g
	}
	w = Fn52838(m, d+8, 3, 12870)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150376
	X = Fn9639(m, q, 1495928, 9)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = Fn9478(m, G)
	a = m.M
	aa = Fn9639(m, q, G, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = Fn9639(m, q, 1330229, 21)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	at = Fn59015(m, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = c
b:
	N = f + 1
	if N != 337 {
		f = N
		h = h + 24
		r = e
		b = b + 96
		goto k
	}
e:
	m.G0 = d + 160
	return
h:
	Fn58989(m, 811819, 510573, 1484)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 931647, 510573, 1488)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r&1 != 0 {
		c = D
		goto f
	}
	if l0 != 336 {
		goto e
	}
	t = 0
	if s&16 == t {
		e = t
		goto b
	}
	c = t
	goto f
g:
	if s&2 == 0 {
		goto m
	}
	Fn58485(m, f, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
m:
	l = F + i(k[54])
	switch l1 + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	Fn58989(m, 0, 510573, 1568)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	ae = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	af = Fn59015(m, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = ar & i(j(o)^j(i(-1)))
	aB = Fn7920(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = aB
	e = c
	goto b
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if am&o == 0 {
		goto r
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = an
	ao = Fn9386(m, T, 9326981, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = c
	goto b
p:
	Fn58486(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = c
	goto b
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = i(j(ai) | j(o))
	H = b + 88
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aj != 0 {
		goto d
	}
	K = b + 40
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if ay != 0 {
		goto d
	}
	L = b + 32
	az = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if az != 0 {
		goto d
	}
	O = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = O
	*J(p.Add(a, u(K))) = O
	P = j(-9223372036854775807 - 1)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = P
	*J(p.Add(a, u(L))) = P
d:
	*I(p.Add(a, u(H))) = 1
	aA = Fn7920(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aA
	e = c
	goto b
r:
	g = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, b+24, i(0), 8))), v(g))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = g
	Q = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = Q
	R = j(-9223372036854775807 - 1)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	e = c
	goto b
}
func Fn58739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, n, ab, E, F, G, H, d, ac, ad, K, k, r, ae, af, ag i
	var ah, ai, aj, y, L, N, O, s, x, ak, al, am, an, ao, ap, C i
	var D, P, aq, Q, f, c, g, ar, as, e, l, t, at, au, av, aw i
	var ax, ay, z, R, T, U, az, aA, aB, aC, aD, aE, V, o, q, W i
	var A, aF, aG, aH, X, Y, aI, Z i
	var w, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX j
	var aY, h, aZ j
	aa = m.G0
	n = aa - 16
	m.G0 = n
	if l2 != 0 {
		goto h
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if ab != 0 {
		d = l1
		goto e
	}
	Y = l1
i:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = aI + -1023
	Z = Y
j:
	m.G0 = n + 16
	return Z
e:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ad = i(*B(p.Add(a, u(d))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = -1
	K = d + 2
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	r = k & 255
	if k < 0 {
		goto k
	}
	s = r
	x = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = K + x
	if s != 0 {
		P = s
		goto f
	}
d:
	Z = d + ad<<8 + ac
	goto j
h:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	F = 241
	G = base.B2i32(E == F)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(G)
	H = l1 + G
	if E != F {
		Y = H
		goto i
	}
	d = H
	goto e
f:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Q = 0
l:
	f = n + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = base.I64_extend_i32_u(g) & 255
	if g < 0 {
		goto m
	}
	*I(p.Add(a, u(f))) = c + 1
	h = w
a:
	e = *I(p.Add(a, v(u(n))+12))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	t = l & 255
	if l < 0 {
		goto n
	}
	o = 1
	q = t
b:
	*I(p.Add(a, v(u(n))+12)) = e + o
	W = aq
o:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 348, 4)))
	if A == 0 {
		goto p
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if aZ != h {
		W = A
		goto o
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+q*12)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	*I(p.Add(a, u(l4))) = aH
	goto d
q:
	if 4294967291 < u(k) {
		goto r
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	C = r<<8 | ak | -1024
	D = 2
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = K + D
	P = C
	goto f
k:
	if !(4294967231 < u(k)) {
		ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		s = r<<8&16128 | ae
		x = 2
		goto c
	}
	if !(4294967263 < u(k)) {
		af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
		s = af<<8 | r<<16&2031616 | ag
		x = 3
		goto c
	}
	if !(4294967279 < u(k)) {
		ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
		aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
		s = ah<<16 | r<<24&251658240 | ai<<8 | aj
		x = 4
		goto c
	}
	if 4294967287 < u(k) {
		goto q
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 4)))
	L = 24
	N = 65280
	O = 8
	s = y<<(uint(L)%32) | y&N<<(uint(O)%32) | (i(u(y)>>(uint(O)%32))&N | i(u(y)>>(uint(L)%32)))
	x = 5
	goto c
r:
	if !(4294967293 < u(k)) {
		al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
		am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
		C = r<<16 | al<<8 | am | -131072
		D = 3
		goto g
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	C = an<<16 | ao<<8 | ap | -16777216
	D = 4
	goto g
m:
	if !(4294967231 < u(g)) {
		aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		*I(p.Add(a, u(f))) = c + 2
		h = aJ | w<<8&16128
		goto a
	}
	if !(4294967263 < u(g)) {
		aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		aL = j(*B(p.Add(a, v(u(c))+1)))
		*I(p.Add(a, u(f))) = c + 3
		h = aK | (aL<<8 | w<<16&2031616)
		goto a
	}
	if !(4294967279 < u(g)) {
		aM = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		aN = j(*B(p.Add(a, v(u(c))+2)))
		aO = j(*B(p.Add(a, v(u(c))+1)))
		*I(p.Add(a, u(f))) = c + 4
		h = aM | (aO<<16 | w<<24&251658240 | aN<<8)
		goto a
	}
	if !(4294967287 < u(g)) {
		aP = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
		aQ = j(*B(p.Add(a, v(u(c))+3)))
		aR = j(*B(p.Add(a, v(u(c))+2)))
		aS = j(*B(p.Add(a, v(u(c))+1)))
		*I(p.Add(a, u(f))) = c + 5
		h = aP | (aR<<16 | aS<<24 | aQ<<8)
		goto a
	}
	if !(4294967291 < u(g)) {
		aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		*I(p.Add(a, u(f))) = c + 2
		h = aT | w<<8 | 4294966272
		goto a
	}
	if !(4294967293 < u(g)) {
		aU = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		aV = j(*B(p.Add(a, v(u(c))+1)))
		*I(p.Add(a, u(f))) = c + 3
		h = aU | (w<<16 | aV<<8) | 4294836224
		goto a
	}
	if g == -2 {
		aW = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		aX = j(*B(p.Add(a, v(u(c))+1)))
		aY = j(*B(p.Add(a, v(u(c))+2)))
		*I(p.Add(a, u(f))) = c + 4
		h = aW | (aX<<16 | aY<<8) | 4278190080
		goto a
	}
	*I(p.Add(a, u(f))) = c + 1
	ar = Fn58742(m, f)
	a = m.M
	as = Fn58742(m, f)
	a = m.M
	h = base.I64_extend_i32_u(ar)<<32 | base.I64_extend_i32_u(as)
	goto a
n:
	if !(4294967231 < u(l)) {
		at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		o = 2
		q = t<<8&16128 | at
		goto b
	}
	if !(4294967263 < u(l)) {
		au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		o = 3
		q = au<<8 | t<<16&2031616 | av
		goto b
	}
	if 4294967279 < u(l) {
		goto s
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	V = aw<<16 | t<<24&251658240 | ax<<8 | ay
t:
	o = 4
	q = V
	goto b
s:
	if !(4294967287 < u(l)) {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
		R = 24
		T = 65280
		U = 8
		o = 5
		q = z<<(uint(R)%32) | z&T<<(uint(U)%32) | (i(u(z)>>(uint(U)%32))&T | i(u(z)>>(uint(R)%32)))
		goto b
	}
	if !(4294967291 < u(l)) {
		az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		o = 2
		q = t<<8 | az | -1024
		goto b
	}
	if !(4294967293 < u(l)) {
		aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		o = 3
		q = t<<16 | aA<<8 | aB | -131072
		goto b
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	V = aC<<16 | aD<<8 | aE | -16777216
	goto t
p:
	X = Q + 1
	if X != P {
		Q = X
		goto l
	}
	goto d
	goto d
}
func Fn58756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, S, z, T, e, A, U, g, C, D, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, r, E, F, G, x i
	var d, f, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, o, l, n, aB, aC, aD, aE, aF, aG, aH, s, q, k, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, t i
	var K, L, aY, y, N, O, aZ, P i
	var c, a0, a1, a2, a3, a4, a5, a6, a7, a8, w, a9, ba, bb, bc, bd j
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq j
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	z = S + l2*40
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if l4 != 0 {
		A = 8
	} else {
		A = 7
	}
	if u(l0-l3+R+-18) < u(e<<4|A) {
		P = Q
	} else {
		if l4 == 0 {
			g = l3
		} else {
			U = 241
			*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(U)
			g = l3 + 1
		}
		C = z + 36
		D = g + 2
		if 127 < u(e) {
			if 16383 < u(e) {
				if 2097151 < u(e) {
					if 268435455 < u(e) {
						if u(e) < 4294966272 {
							if u(e) < 4294836224 {
								if u(e) < 4278190080 {
									*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(e)
									ah = 240
									*B(p.Add(a, v(u(g))+2)) = b(ah)
									ai = i(u(e) >> 8)
									*B(p.Add(a, v(u(g))+5)) = b(ai)
									aj = i(u(e) >> 16)
									*B(p.Add(a, v(u(g))+4)) = b(aj)
									ak = i(u(e) >> 24)
									*B(p.Add(a, v(u(g))+3)) = b(ak)
									r = 5
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))) = b(e)
									ae = 254
									*B(p.Add(a, v(u(g))+2)) = b(ae)
									af = i(u(e) >> 8)
									*B(p.Add(a, v(u(g))+4)) = b(af)
									ag = i(u(e) >> 16)
									*B(p.Add(a, v(u(g))+3)) = b(ag)
									r = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(e)
								ac = i(u(e) >> 8)
								*B(p.Add(a, v(u(g))+3)) = b(ac)
								ad = i(u(e)>>16) & 253
								*B(p.Add(a, v(u(g))+2)) = b(ad)
								r = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(e)
							ab = i(u(e)>>8) & 251
							*B(p.Add(a, v(u(g))+2)) = b(ab)
							r = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))) = b(e)
						Y = i(u(e) >> 8)
						*B(p.Add(a, v(u(g))+4)) = b(Y)
						Z = i(u(e) >> 16)
						*B(p.Add(a, v(u(g))+3)) = b(Z)
						aa = i(u(e)>>24) | 224
						*B(p.Add(a, v(u(g))+2)) = b(aa)
						r = 4
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(e)
					W = i(u(e) >> 8)
					*B(p.Add(a, v(u(g))+3)) = b(W)
					X = i(u(e)>>16) | 192
					*B(p.Add(a, v(u(g))+2)) = b(X)
					r = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(e)
				V = i(u(e)>>8) | 128
				*B(p.Add(a, v(u(g))+2)) = b(V)
				r = 2
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(e)
			r = 1
		}
		E = D + r
		F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
		if G == F {
			y = E
		} else {
			x = G
			d = E
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
				al = *I(p.Add(a, v(u(x))+8))
				c = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
				if 4294967295 < v(c) {
					at = 255
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(at)
					w = j(v(c) >> 32)
					if 549755813887 < v(c) {
						if 70368744177663 < v(c) {
							if 9007199254740991 < v(c) {
								if 1152921504606846975 < v(c) {
									if v(c) < 18446739675663040512 {
										if v(c) < 18446181123756130304 {
											if v(c) < 18374686479671623680 {
												*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(w)
												aA = 240
												*B(p.Add(a, v(u(d))+1)) = b(aA)
												bf = j(v(c) >> 40)
												*B(p.Add(a, v(u(d))+4)) = b(bf)
												bg = j(v(c) >> 48)
												*B(p.Add(a, v(u(d))+3)) = b(bg)
												bh = j(v(c) >> 56)
												*B(p.Add(a, v(u(d))+2)) = b(bh)
												o = 6
											} else {
												*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(w)
												az = 254
												*B(p.Add(a, v(u(d))+1)) = b(az)
												bd = j(v(c) >> 40)
												*B(p.Add(a, v(u(d))+3)) = b(bd)
												be = j(v(c) >> 48)
												*B(p.Add(a, v(u(d))+2)) = b(be)
												o = 5
											}
										} else {
											*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(w)
											bc = j(v(c) >> 40)
											*B(p.Add(a, v(u(d))+2)) = b(bc)
											ay = base.I32_wrap_i64(j(v(c)>>48)) & 253
											*B(p.Add(a, v(u(d))+1)) = b(ay)
											o = 4
										}
									} else {
										*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(w)
										ax = base.I32_wrap_i64(j(v(c)>>40)) & 251
										*B(p.Add(a, v(u(d))+1)) = b(ax)
										o = 3
									}
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(w)
									ba = j(v(c) >> 40)
									*B(p.Add(a, v(u(d))+3)) = b(ba)
									bb = j(v(c) >> 48)
									*B(p.Add(a, v(u(d))+2)) = b(bb)
									aw = base.I32_wrap_i64(j(v(c)>>56)) | 224
									*B(p.Add(a, v(u(d))+1)) = b(aw)
									o = 5
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(w)
								a9 = j(v(c) >> 40)
								*B(p.Add(a, v(u(d))+2)) = b(a9)
								av = base.I32_wrap_i64(j(v(c)>>48)) | 192
								*B(p.Add(a, v(u(d))+1)) = b(av)
								o = 4
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(w)
							au = base.I32_wrap_i64(j(v(c)>>40)) | 128
							*B(p.Add(a, v(u(d))+1)) = b(au)
							o = 3
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(w)
						o = 2
					}
					l = d + o
					n = base.I32_wrap_i64(c)
					if 127 < u(n) {
						if 16383 < u(n) {
							if 2097151 < u(n) {
								if 268435455 < u(n) {
									if u(n) < 4294966272 {
										if u(n) < 4294836224 {
											if u(n) < 4278190080 {
												*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))) = b(c)
												aH = 240
												*B(p.Add(a, u(l))) = b(aH)
												bo = j(v(c) >> 8)
												*B(p.Add(a, v(u(l))+3)) = b(bo)
												bp = j(v(c) >> 16)
												*B(p.Add(a, v(u(l))+2)) = b(bp)
												bq = j(v(c) >> 24)
												*B(p.Add(a, v(u(l))+1)) = b(bq)
												s = 5
											} else {
												*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))) = b(c)
												aG = 254
												*B(p.Add(a, u(l))) = b(aG)
												bm = j(v(c) >> 8)
												*B(p.Add(a, v(u(l))+2)) = b(bm)
												bn = j(v(c) >> 16)
												*B(p.Add(a, v(u(l))+1)) = b(bn)
												s = 4
											}
										} else {
											*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(c)
											bl = j(v(c) >> 8)
											*B(p.Add(a, v(u(l))+1)) = b(bl)
											aF = i(u(n)>>16) & 253
											*B(p.Add(a, u(l))) = b(aF)
											s = 3
										}
									} else {
										*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(c)
										aE = i(u(n)>>8) & 251
										*B(p.Add(a, u(l))) = b(aE)
										s = 2
									}
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))) = b(c)
									bj = j(v(c) >> 8)
									*B(p.Add(a, v(u(l))+2)) = b(bj)
									bk = j(v(c) >> 16)
									*B(p.Add(a, v(u(l))+1)) = b(bk)
									aD = i(u(n)>>24) | 224
									*B(p.Add(a, u(l))) = b(aD)
									s = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(c)
								bi = j(v(c) >> 8)
								*B(p.Add(a, v(u(l))+1)) = b(bi)
								aC = i(u(n)>>16) | 192
								*B(p.Add(a, u(l))) = b(aC)
								s = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(c)
							aB = i(u(n)>>8) | 128
							*B(p.Add(a, u(l))) = b(aB)
							s = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(c)
						s = 1
					}
					q = s + o
				} else {
					if 127 < v(c) {
						if 16383 < v(c) {
							if 2097151 < v(c) {
								if 268435455 < v(c) {
									if v(c) < 4294966272 {
										if v(c) < 4294836224 {
											if v(c) < 4278190080 {
												*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
												as = 240
												*B(p.Add(a, u(d))) = b(as)
												a6 = j(v(c) >> 8)
												*B(p.Add(a, v(u(d))+3)) = b(a6)
												a7 = j(v(c) >> 16)
												*B(p.Add(a, v(u(d))+2)) = b(a7)
												a8 = j(v(c) >> 24)
												*B(p.Add(a, v(u(d))+1)) = b(a8)
												q = 5
											} else {
												*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
												ar = 254
												*B(p.Add(a, u(d))) = b(ar)
												a4 = j(v(c) >> 8)
												*B(p.Add(a, v(u(d))+2)) = b(a4)
												a5 = j(v(c) >> 16)
												*B(p.Add(a, v(u(d))+1)) = b(a5)
												q = 4
											}
										} else {
											*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
											a3 = j(v(c) >> 8)
											*B(p.Add(a, v(u(d))+1)) = b(a3)
											aq = i(u(base.I32_wrap_i64(c))>>16) & 253
											*B(p.Add(a, u(d))) = b(aq)
											q = 3
										}
									} else {
										*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
										ap = i(u(base.I32_wrap_i64(c))>>8) & 251
										*B(p.Add(a, u(d))) = b(ap)
										q = 2
									}
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
									a1 = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+2)) = b(a1)
									a2 = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+1)) = b(a2)
									ao = i(u(base.I32_wrap_i64(c))>>24) | 224
									*B(p.Add(a, u(d))) = b(ao)
									q = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
								a0 = j(v(c) >> 8)
								*B(p.Add(a, v(u(d))+1)) = b(a0)
								an = i(u(base.I32_wrap_i64(c))>>16) | 192
								*B(p.Add(a, u(d))) = b(an)
								q = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
							am = i(u(base.I32_wrap_i64(c))>>8) | 128
							*B(p.Add(a, u(d))) = b(am)
							q = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
						q = 1
					}
				}
				k = d + q
				if 127 < u(f) {
					if 16383 < u(f) {
						if 2097151 < u(f) {
							if 268435455 < u(f) {
								if u(f) < 4294966272 {
									if u(f) < 4294836224 {
										if u(f) < 4278190080 {
											*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))) = b(f)
											aU = 240
											*B(p.Add(a, u(k))) = b(aU)
											aV = i(u(f) >> 8)
											*B(p.Add(a, v(u(k))+3)) = b(aV)
											aW = i(u(f) >> 16)
											*B(p.Add(a, v(u(k))+2)) = b(aW)
											aX = i(u(f) >> 24)
											*B(p.Add(a, v(u(k))+1)) = b(aX)
											t = 5
										} else {
											*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))) = b(f)
											aR = 254
											*B(p.Add(a, u(k))) = b(aR)
											aS = i(u(f) >> 8)
											*B(p.Add(a, v(u(k))+2)) = b(aS)
											aT = i(u(f) >> 16)
											*B(p.Add(a, v(u(k))+1)) = b(aT)
											t = 4
										}
									} else {
										*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(f)
										aP = i(u(f) >> 8)
										*B(p.Add(a, v(u(k))+1)) = b(aP)
										aQ = i(u(f)>>16) & 253
										*B(p.Add(a, u(k))) = b(aQ)
										t = 3
									}
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(f)
									aO = i(u(f)>>8) & 251
									*B(p.Add(a, u(k))) = b(aO)
									t = 2
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))) = b(f)
								aL = i(u(f) >> 8)
								*B(p.Add(a, v(u(k))+2)) = b(aL)
								aM = i(u(f) >> 16)
								*B(p.Add(a, v(u(k))+1)) = b(aM)
								aN = i(u(f)>>24) | 224
								*B(p.Add(a, u(k))) = b(aN)
								t = 4
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(f)
							aJ = i(u(f) >> 8)
							*B(p.Add(a, v(u(k))+1)) = b(aJ)
							aK = i(u(f)>>16) | 192
							*B(p.Add(a, u(k))) = b(aK)
							t = 3
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(f)
						aI = i(u(f)>>8) | 128
						*B(p.Add(a, u(k))) = b(aI)
						t = 2
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(f)
					t = 1
				}
				K = k + t
				L = *I(p.Add(a, v(u(x))+4))
				aY = *I(p.Add(a, u(C)))
				if L != aY {
					x = L
					d = K
					continue
				}
				break
				break
			}
			y = K
		}
		N = y - g
		O = 8
		aZ = N<<(uint(O)%32) | i(u(N&65280)>>(uint(O)%32))
		*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(aZ)
		P = y
	}
	return P
}
func Fn60724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, at, e, f, au, A, P, Q, av, R, S, T, l, aw, ax, ay i
	var V, s, t, C, D, n, w, o, az, g, E, aA, W, aB, aC, aD i
	var aE, x, F, d, k, y, z, aF, X, c, aG, aH, Y, aI, Z, aJ i
	var aa, aK, aL, aM, ab, aN, aO, aP, aQ, aR, aS, aT, aU, aV, G, ac i
	var ad, aW, aX, aY, ae, af, aZ, a0, a1, a2, a3, a4, a5, q, r, ag i
	var ah, ai, K, L, aj, ak, al, am, a6, a7, an, a8, a9, ao, ba, bb i
	var bc i
	var bd, ap, N, O, aq, ar j
	as = l1
	at = l2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 372, 4)))
	base.MemoryFill(m, l3, i(0), i(56))
	if f == 0 {
		T = 0
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	A = au + 12
	P = 0
	Q = f
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	R = av + P
	S = Q + -1
	if S != 0 {
		A = A + 112
		P = R
		Q = S
		goto g
	}
	T = R * 28
f:
	l = Fn52206(m, T+f*480, 16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l == 0 {
		ax = m.G1
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+496)), 0, 4)))
		return ay
	}
	if f != 0 {
		goto h
	}
	V = 0
	aj = 4
	ak = V
	al = V
i:
	am = *I(p.Add(a, v(u(e))+304))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if a6 == 0 {
		ao = 0
		goto j
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 448, 4)))
	an = l + a7*480
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = a8 | 16
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 452, 4)))
	ao = base.B2i32(a9 == 0)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = ak
	*I(p.Add(a, v(u(l3))+12)) = al
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 50, 1))) = b(at)
	*B(p.Add(a, v(u(l3))+49)) = b(as)
	*B(p.Add(a, v(u(l3))+48)) = b(ao)
	*I(p.Add(a, v(u(l3))+24)) = am
	*I(p.Add(a, u(l3))) = l
	bd = *J(p.Add(a, v(u(e))+280))
	*U(p.Add(a, v(u(l3))+8)) = u(bd)
	ba = *I(p.Add(a, v(u(e))+372))
	*I(p.Add(a, v(u(l3))+20)) = ba
	bb = m.G1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+384)), 0, 4)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 1360, 8)))
	*J(p.Add(a, v(u(l3))+32)) = ap
	N = base.I64_div_u_s(ap, base.I64_extend_i32_u(am&-4+aj))
	O = *J(p.Add(a, v(u(e))+288))
	if v(O) < v(N) {
		goto k
	}
	aq = N
l:
	if O == 0 {
		goto m
	}
	ar = aq
n:
	*U(p.Add(a, v(u(l3))+4)) = u(ar)
	return 0
a:
	return 0
h:
	s = 0
	t = l + f*480
	C = s
	D = s
	n = s
	w = s
o:
	o = l + n*480
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = t
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = az + n*112
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(o))+4)) = E
	aA = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, u(o))) = aA & 2049
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	aB = *I(p.Add(a, v(u(g))+32))
	switch aB + -1 {
	case 0:
		goto p
	default:
		x = w
	case 2:
		goto q
	}
d:
	F = n + 1
	if E == 0 {
		ai = t
		K = C
		L = D
		goto r
	}
	d = t
	k = W
	y = C
	z = D
s:
	aF = *I(p.Add(a, v(u(g))+32))
	X = d + 20
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 160, 4)))
	Y = m.T0[aH].(func(*base.Module, i) i)(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(Y)
	if aF == 1 {
		goto b
	}
	Z = Y & 255
	if u(Z+-15) < 4 {
		goto b
	}
	if Z == 1 {
		goto b
	}
	aJ = 2
	*B(p.Add(a, u(X))) = b(aJ)
b:
	aa = 4
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k+aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 4))) = aK
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 2))) = h(aL)
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+18)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 2))) = h(aM)
	ab = 15060140
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 101, 1))))
	if aN&9 != 0 {
		G = ab
		goto e
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 152, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		G = ab
		goto e
	}
	aS = *I(p.Add(a, u(c)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 308, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = aU
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	ac = *I(p.Add(a, v(u(c))+12))
	if ac != 0 {
		goto t
	}
	ad = 0
	ae = ad
	af = ad
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = af
	*B(p.Add(a, base.MemoryEA(m, v(u(d+21)), 0, 1))) = b(ae)
	aZ = i(*B(p.Add(a, v(u(c))+101)))
	if aZ&2 == 0 {
		q = y
		r = z
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if a0 == 0 {
		q = y
		r = z
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 448, 4)))
	if n != a1 {
		q = y
		r = z
		goto c
	}
	a2 = *I(p.Add(a, u(c)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 160, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = a4
	r = F
c:
	ag = d + 28
	ah = k + 24
	if ah != W+E*24 {
		d = ag
		k = ah
		y = q
		z = r
		goto s
	}
	ai = ag
	K = q
	L = r
r:
	if F != f {
		t = ai
		C = K
		D = L
		n = F
		w = x
		goto o
	}
	aj = x + 4
	ak = K
	al = L
	goto i
p:
	aD = 1
	*B(p.Add(a, v(u(o))+12)) = b(aD)
	aE = *I(p.Add(a, u(g)))
	x = w + aE + 16
	goto d
q:
	aC = 3
	*B(p.Add(a, v(u(o))+12)) = b(aC)
	x = w + 12
	goto d
t:
	aW = *I(p.Add(a, v(u(c))+24))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 56, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ae = aY
	af = ac - aX
	goto u
k:
	aq = O
	goto l
m:
	ar = N
	goto n
}
func Fn62174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, S, c, T, t, V, w, W, X, Y, Z, x, h, aa, l, ab i
	var y, z, ac, ad, A, d, ae, e, af, n, ag, C, o, D, ah, q i
	var ai, aj, ak, al, E, am, an, ao, ap, F, aq, ar, as, G, at, H i
	var au, av, f, K, L, N, aw, r, O, ax, P, ay, az, aA, aB, aC i
	var aD, Q, R, aE, aF, g i
	var aG, aH, aI j
	_, _, _, _, _, _, _ = X, af, ai, ay, aA, aE, aF
	s = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918442, 1))) = b(s)
	*I(p.Add(a, v(u(l0))+16)) = l1
	T = *I(p.Add(a, v(u(l0))+36))
	if T < s {
		goto e
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 294
	*I(p.Add(a, v(u(c))+24)) = 515311
	*I(p.Add(a, v(u(c))+20)) = 17905996
	t = 17905996
	V = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if V&15 != 0 {
		goto g
	}
	w = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if W == w {
		goto h
	}
g:
	X = Fn9547(m, t, 0)
	a = m.M
h:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003276, 1))))
	if Y != 1 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003328, 4)))
	if Z != 0 {
		goto j
	}
	*J(p.Add(a, v(u(l0))+v(k[55]))) = 0
	*J(p.Add(a, v(u(l0))+v(k[56]))) = 17592186048512
	x = 18399584
	*I(p.Add(a, v(u(l0))+v(k[57]))) = x
	*I(p.Add(a, v(u(l0))+v(k[58]))) = x
	h = 0
	*I(p.Add(a, v(u(l0))+v(k[59]))) = h
	*I(p.Add(a, v(u(l0))+v(k[60]))) = h
	*I(p.Add(a, v(u(l0))+v(k[61]))) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[62]))), 0, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+v(k[63]))) = l0 + 1003280
j:
	aa = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aa+380)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+v(k[64]))) = ab
	*I(p.Add(a, v(u(l0))+v(k[65]))) = l
	*I(p.Add(a, u(l))) = l0 + 1003280
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3752, 4)))
	if y != 0 {
		goto k
	}
	z = 0
	*I(p.Add(a, v(u(l0))+4)) = z
	*I(p.Add(a, v(u(c))+16)) = z
l:
	H = 1
m:
	au = i(*B(p.Add(a, v(u(l0))+v(k[66]))))
	if au != 1 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003328, 4)))
	if av == 0 {
		goto b
	}
	g = l0 + i(k[59])
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f == 0 {
		goto c
	}
	K = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = 0
	*I(p.Add(a, u(f))) = N
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = aw - K
	if L == N {
		goto c
	}
	r = L
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if O != 0 {
		r = O
		goto n
	}
c:
	aC = *I(p.Add(a, v(u(l0))+v(k[65])))
	aD = *I(p.Add(a, v(u(l0))+v(k[64])))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = aD
	Q = 0
	*I(p.Add(a, v(u(l0))+v(k[65]))) = Q
	*I(p.Add(a, v(u(l0))+v(k[64]))) = Q
b:
	R = *I(p.Add(a, v(u(c))+16))
	if R == 0 {
		goto o
	}
	aE = Fn9550(m, R+3128)
	a = m.M
o:
	aF = Fn9550(m, 17905996)
	a = m.M
	m.G0 = c + 32
	return H
e:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto f
d:
	az = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn12971(m, c+20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto p
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
p:
	return 0
a:
	ax = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if P == 0 {
		goto q
	}
	ay = Fn9550(m, P+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 0
q:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto d
r:
	d = 0
	ae = *I(p.Add(a, v(u(l0))+v(k[67])))
	e = *I(p.Add(a, v(u(l0))+v(k[68])))
	af = base.B2i32(e < d)
	if e < d {
		goto s
	}
	n = e
t:
	if n == 0 {
		goto u
	}
	ag = *I(p.Add(a, v(u(l0))+v(k[69])))
	if e < d {
		goto v
	}
	C = l0 + 921660
w:
	o = C
	D = n * 408
x:
	*I(p.Add(a, v(u(c))+12)) = 11544676
	*I(p.Add(a, v(u(c))+8)) = 25793
	*I(p.Add(a, u(c))) = l0
	ah = *I(p.Add(a, v(u(l0))+12))
	q = 0
	ai = Fn22968(m, o, ah, c, 1, q, q, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto y
	}
	ap = *I(p.Add(a, v(u(c))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if F == 0 {
		goto z
	}
	aq = *I(p.Add(a, u(c)))
	m.T0[F].(func(*base.Module, i))(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto A
	}
z:
	G = D + -408
	if G != 0 {
		o = o + 408
		D = G
		goto x
	}
u:
	at = 1
	*B(p.Add(a, v(u(l0))+v(k[70]))) = b(at)
	H = d
	goto m
k:
	*I(p.Add(a, v(u(l0))+28)) = y
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+16, ac, l0+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l0))+4)) = A
	if A != 0 {
		goto r
	}
	goto l
s:
	n = ae
	goto t
v:
	C = ag
	goto w
y:
	ak = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if E == 0 {
		goto B
	}
	am = *I(p.Add(a, u(c)))
	m.T0[E].(func(*base.Module, i))(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto C
	}
B:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.ExcPending = 0
	m.G0 = c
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
func Fn62841(m *base.Module, l0 int32, l1 int32) {
	var l u
	a := m.M
	var Z, aa, n, D, E, e, F, ab, f, ac, ad, ae, af, ag, ah, ai j
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay j
	var G, az, c, H, o, K, aA, q, L, aB, aC, N, aD, g, aE, aF j
	var aG, aH, aI, aJ j
	var aK, aL, O, aM, P, r, Q, b, d, s, t, w, x, R, S, T i
	var U, y, W, z, X, A, h, Y, C, aN, aO, aP, aQ, aR, aS, aT i
	var aU i
	_ = aK
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 552, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = aa
	aK = Fn63358(m, l0+24, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = l0 + 312
	n = *J(p.Add(a, v(u(l1))+288))
	if n == 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = n
	D = *J(p.Add(a, v(u(l1))+304))
	E = *J(p.Add(a, v(u(l1))+312))
	if v(E) < v(D) {
		goto c
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 8)))
	*J(p.Add(a, v(u(l0))+344)) = e * E
	*J(p.Add(a, v(u(l0))+328)) = e * D
	F = *J(p.Add(a, v(u(l1))+296))
	*J(p.Add(a, v(u(l0))+320)) = e * F
	ab = base.I64_div_u_s(F, n)
	*J(p.Add(a, v(u(l0))+336)) = e * ab
d:
	ac = *J(p.Add(a, v(u(l1))+320))
	*J(p.Add(a, v(u(l0))+352)) = ac
	ad = *J(p.Add(a, v(u(l1))+328))
	*J(p.Add(a, v(u(l0))+360)) = ad
	ae = *J(p.Add(a, v(u(l1))+336))
	*J(p.Add(a, v(u(l0))+368)) = ae
	af = *J(p.Add(a, v(u(l1))+352))
	*J(p.Add(a, v(u(l0))+384)) = af
	ag = *J(p.Add(a, v(u(l1))+360))
	*J(p.Add(a, v(u(l0))+392)) = ag
	ah = *J(p.Add(a, v(u(l1))+368))
	*J(p.Add(a, v(u(l0))+400)) = ah
	ai = *J(p.Add(a, v(u(l1))+376))
	*J(p.Add(a, v(u(l0))+408)) = ai
	aj = *J(p.Add(a, v(u(l1))+384))
	*J(p.Add(a, v(u(l0))+416)) = aj
	ak = *J(p.Add(a, v(u(l1))+344))
	*J(p.Add(a, v(u(l0))+376)) = ak * 1000000
	al = *J(p.Add(a, v(u(l1))+392))
	*J(p.Add(a, v(u(l0))+424)) = al
	am = *J(p.Add(a, v(u(l1))+400))
	*J(p.Add(a, v(u(l0))+432)) = am
	an = *J(p.Add(a, v(u(l1))+408))
	*J(p.Add(a, v(u(l0))+440)) = an
	ao = *J(p.Add(a, v(u(l1))+416))
	*J(p.Add(a, v(u(l0))+448)) = ao
	ap = *J(p.Add(a, v(u(l1))+424))
	*J(p.Add(a, v(u(l0))+456)) = ap
	aq = *J(p.Add(a, v(u(l1))+432))
	*J(p.Add(a, v(u(l0))+464)) = aq
	ar = *J(p.Add(a, v(u(l1))+440))
	*J(p.Add(a, v(u(l0))+472)) = ar
	as = *J(p.Add(a, v(u(l1))+448))
	*J(p.Add(a, v(u(l0))+480)) = as
	at = *J(p.Add(a, v(u(l1))+456))
	*J(p.Add(a, v(u(l0))+488)) = at
	au = *J(p.Add(a, v(u(l1))+464))
	*J(p.Add(a, v(u(l0))+496)) = au
	av = *J(p.Add(a, v(u(l1))+472))
	*J(p.Add(a, v(u(l0))+504)) = av * 1000
	aw = *J(p.Add(a, v(u(l1))+480))
	*J(p.Add(a, v(u(l0))+512)) = aw
	ax = *J(p.Add(a, v(u(l1))+488))
	*J(p.Add(a, v(u(l0))+520)) = ax
	ay = *J(p.Add(a, v(u(l1))+496))
	*J(p.Add(a, v(u(l0))+528)) = ay
e:
	P = l1 + 560
	r = 0
	G = 0
f:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	az = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, P+r, i(0), 8)))))
	c = az + G
	Q = r + 8
	if Q != 3600 {
		r = Q
		G = c
		goto f
	}
	H = 0
	if c != H {
		goto g
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = o
h:
	aN = *I(p.Add(a, v(u(l1))+504))
	aO = *I(p.Add(a, v(u(l1))+508))
	aP = *I(p.Add(a, v(u(l1))+516))
	aQ = Fn52007(m, aP, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = i(*B(p.Add(a, v(u(l1))+512)))
	Fn63354(m, aN, aO, aQ, aS, l0+576)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		aH = *J(p.Add(a, v(u(l1))+520))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 8))) = aH
		aU = *I(p.Add(a, v(u(l0))+12))
		aI = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(528), 8)))))
		aJ = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8))) = aI * aJ
		return
	}
a:
	return
b:
	base.MemoryFill(m, O, i(0), i(224))
	goto e
c:
	f = 0
	*J(p.Add(a, v(u(l0))+320)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+344)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+336)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 8))) = f
	goto d
g:
	K = 999
	aA = base.I64_div_u_s(c*K+K, j(1000))
	q = 99
	L = 100
	aB = base.I64_div_u_s(c*q+q, L)
	aC = base.I64_div_u_s(c*95+q, L)
	b = 0
	d = b
	N = H
	s = P
	t = b
	w = b
	x = b
	R = b
	S = b
	T = b
i:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	aD = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8)))))
	g = aD + N
	U = base.B2i32(v(g) < v(aA)) | t
	if U&1 != 0 {
		goto j
	}
	y = d
k:
	W = base.B2i32(v(g) < v(aB)) | w
	if W&1 != 0 {
		goto l
	}
	z = d
m:
	X = base.B2i32(v(g) < v(aC)) | x
	if X&1 != 0 {
		goto n
	}
	A = d
o:
	h = 1
	Y = d + h
	if Y != 450 {
		d = Y
		N = g
		s = s + 8
		t = U ^ h | t
		w = W ^ h | w
		x = X ^ h | x
		R = y
		S = z
		T = A
		goto i
	}
	C = 3
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(C)%32)+i(k[71]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(z<<(uint(C)%32)+i(k[71]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(y<<(uint(C)%32)+i(k[71]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 8))) = aG
	goto h
j:
	y = R
	goto k
l:
	z = S
	goto m
n:
	A = T
	goto o
}
func Fn63729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, aa, d, n, c, f, ab, ac, ad, g, ae, o, af, ag, ah, ai i
	var aj, ak, al, am, q, r, s, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, t i
	var bd, e, be, bf, bg, w, x, y, z, A, C, D, E, F, G, K j
	var L, N, O, P, Q, R, S, T, V, W, X, Y, Z j
	_, _, _, _, _, _ = ag, al, aC, aH, aN, a2
	l = 0
	aa = m.G0
	d = aa - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == l {
		goto d
	}
	c = n
	f = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = ab
g:
	switch o & 65535 {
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
	default:
	}
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != 0 {
		c = t
		f = f + 4
		goto e
	}
d:
	m.G0 = d + 16
	return 0
f:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+i(u(g)>>3))), 0, 1))))
	if i(u(ae)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	o = g
	goto g
v:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 8)))
	Y = 1000000
	Z = base.I64_div_u_s(X, Y)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = X - Z*Y
	ba = *I(p.Add(a, u(c)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 144, 4)))
	m.T0[bb].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto a
u:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1512, 8)))
	V = 1000000
	W = base.I64_div_u_s(T, V)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = T - W*V
	a7 = *I(p.Add(a, u(c)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 144, 4)))
	m.T0[a8].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto a
t:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1504, 8)))
	R = 1000000
	S = base.I64_div_u_s(Q, R)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = Q - S*R
	a4 = *I(p.Add(a, u(c)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 144, 4)))
	m.T0[a5].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
s:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	a2 = Fn10906(m, c, l0+1408, a1, 16044356)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
r:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 8)))
	O = 1000000
	P = base.I64_div_u_s(N, O)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = N - P*O
	aY = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 144, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto a
q:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 8)))
	K = 1000000
	L = base.I64_div_u_s(G, K)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = G - L*K
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 144, 4)))
	m.T0[aW].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	goto a
p:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1384, 8)))
	E = 1000000
	F = base.I64_div_u_s(D, E)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D - F*E
	aS = *I(p.Add(a, u(c)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 144, 4)))
	m.T0[aT].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
o:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1376, 8)))
	A = 1000000
	C = base.I64_div_u_s(z, A)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z - C*A
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 144, 4)))
	m.T0[aQ].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto a
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1372, 4)))
	aN = Fn10906(m, c, l0+1280, aM, 16044356)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
m:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1272, 8)))
	x = 1000000
	y = base.I64_div_u_s(w, x)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = w - y*x
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 144, 4)))
	m.T0[aK].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1268, 4)))
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, c, l0+244, aE, 16044356)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto a
k:
	bg = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))))
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aC = m.T0[aB].(func(*base.Module, i, j, i) i)(m, c, bg, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
j:
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch av + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	case 7:
		goto A
	}
c:
	goto a
i:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))))
	if ai != 0 {
		goto B
	}
	bd = *J(p.Add(a, v(u(l0))+224))
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, j, i) i)(m, c, bd, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
h:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	ag = Fn10906(m, c, l0+24, af, 16044356)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto a
	}
b:
	return 0
B:
	q = 0
	r = *I(p.Add(a, v(u(c))+12))
	if r == q {
		goto C
	}
	s = r + q
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ap = an | ao
	*B(p.Add(a, u(s))) = b(ap)
D:
	goto a
C:
	aq = i(*B(p.Add(a, v(u(c))+16)))
	if aq != 1 {
		goto E
	}
	ar = 1
	*B(p.Add(a, v(u(c))+17)) = b(ar)
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = au
E:
	goto D
A:
	az = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = e
	goto c
z:
	ay = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = u(e)
	goto c
y:
	k = *I(p.Add(a, v(u(c))+4))
	be = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(be)
	bf = j(v(e) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(bf)
	*B(p.Add(a, u(k))) = b(e)
	goto c
x:
	ax = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))) = h(e)
	goto c
w:
	aw = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(e)
	goto c
}
func Fn64776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ae, c, f, C, D, af, E, F, ag, G, K, ah, g, ai, L i
	var n, q, r, aj, d, ak, N, al, O, am, an, P, ao, Q, ap, aq i
	var ar, as, at, au, av, aw, R, ax, ay, s, e, az, aA, S, T, aB i
	var t, w, aC, aD, U, aE, aF, aG, aH, aI, V, aJ, aK, x, W, aL i
	var X, aM, aN, aO, Y, aP, aQ, aR, aS, Z, aa, k, aT, y, ab, aU i
	var aV, ac, z, aW, l, ad, aX, o, aY i
	A = 0
	ae = m.G0
	c = ae - 544
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 372, 4)))
	if C == 0 {
		o = A
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 444, 4)))
	if u(C) <= u(D) {
		o = A
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 8))) = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	E = af + D*112
	F = 0
	if l2 == F {
		G = F
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = ag
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 8))) = 8589934592
	*J(p.Add(a, v(u(l3))+20)) = 0
	K = *I(p.Add(a, v(u(f))+364))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = K
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(ah)
	g = Fn13838(m, c+532, K, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = 1
	n = 0
	q = L
	r = L
g:
	aj = *I(p.Add(a, v(u(l3))+28))
	if u(n) < u(aj) {
		goto h
	}
	if l2&q == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l3))+36)) = (r ^ -1) & 1
i:
	d = 0
j:
	ak = *I(p.Add(a, v(u(f))+364))
	if u(ak) <= u(d) {
		goto k
	}
	N = 0
	al = *I(p.Add(a, v(u(f))+112))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(al+d<<2)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 132, 4)))
	if am != 0 {
		l = N
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = i(u(d)>>5) << 2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+P)), 0, 4)))
	Q = i(1) << (uint(d) % 32)
	if ao&Q != 0 {
		goto l
	}
	Fn64777(m, O, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 2))))
	*I(p.Add(a, v(u(l3))+44)) = aq + ar
	as = d & 7
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 2))) = h(as)
	at = i(u(d) >> 3)
	*H(p.Add(a, v(u(c))+38)) = h(at)
	if d&520192 != 0 {
		l = N
		goto c
	}
	Fn64778(m, l3, c+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l3))+32))
	*I(p.Add(a, v(u(l3))+32)) = av + 1
	aw = *I(p.Add(a, u(g)))
	R = aw + P
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = i(j(ax) | j(Q))
l:
	d = d + 1
	goto j
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 544
	return o
c:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ad == 0 {
		o = l
		goto b
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn9018(m, ad, aX<<2)
	a = m.M
	o = l
	goto b
k:
	if l2 != 0 {
		goto n
	}
	aS = *I(p.Add(a, v(u(l3))+16))
	z = aS
d:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	*I(p.Add(a, v(u(l3))+44)) = aW + z
	l = 1
	goto c
h:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	s = ay + n*24
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn64777(m, e, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))) = h(aA)
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 18, 2))))
	T = S & 128
	aB = i(u(T) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))) = b(aB)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if S&4 == 0 {
		goto o
	}
	w = i(*H(p.Add(a, v(u(s))+12)))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 2))) = h(w)
	*H(p.Add(a, v(u(c))+32)) = h(w)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 168, 4)))
	U = m.T0[aD].(func(*base.Module, i) i)(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if U == 254 {
		goto p
	}
	if U != 15 {
		goto e
	}
p:
	aF = *I(p.Add(a, u(e)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 308, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 88, 4)))
	if V == 0 {
		goto e
	}
	aJ = base.I32_div_u_s(w, V)
	*H(p.Add(a, v(u(c))+32)) = h(aJ)
e:
	aK = 1
	*B(p.Add(a, v(u(c))+19)) = b(aK)
q:
	Fn64778(m, l3, c+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = i(*H(p.Add(a, v(u(c))+32)))
	aP = base.B2i32(u(t) < 2)
	if u(t) < 2 {
		goto r
	}
	aQ = *I(p.Add(a, v(u(l3))+24))
	*I(p.Add(a, v(u(l3))+24)) = aQ + Y
r:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	*I(p.Add(a, v(u(l3))+44)) = aR + Y
	n = n + 1
	q = aP & q
	r = base.B2i32(T|t == 0) & r
	goto g
o:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 2))))
	W = i(u(x) >> 3)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 38, 2))) = h(W)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	X = aL + W&8188
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = i(j(i(1)<<(uint(x)%32)) | j(aM))
	aN = x & 7
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 2))) = h(aN)
	goto q
n:
	Z = 0
	aa = *I(p.Add(a, v(u(l3))+40))
	k = i(u(aa)>>3) + base.B2i32(aa&7 != Z)
	if 512 < u(k) {
		l = Z
		goto c
	}
	*I(p.Add(a, v(u(l3))+12)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = k
	if k == 0 {
		goto s
	}
	base.MemoryFill(m, c+12, i(0), k)
s:
	aT = *I(p.Add(a, v(u(c))+524))
	y = aT + 4
	*I(p.Add(a, v(u(l3))+16)) = y
	ab = *I(p.Add(a, u(l3)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 1))))
	if aU != 0 {
		z = y
		goto d
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 18, 1))))
	if aV != 0 {
		goto t
	}
	ac = 2
u:
	*I(p.Add(a, v(u(l3))+20)) = ac
	z = y
	goto d
t:
	ac = 1
	goto u
m:
	return 0
}
func Fn65831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, s, Y, t, q, E, r, F, G, H, w, x, b, y, Z, f i
	var K, z, L, h, aa, g, N, ab, O, P, Q, R, S, A, B, c i
	var C, ac, k, T, U, D, l, ad, n, V, ae, W, X i
	var d, af, ag, ah, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, as j
	var at, au j
	o = l1 + -6
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	t = s + Y
	q = t + 3
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	r = *I(p.Add(a, v(u(l0))+92))
	if l3 != 1 {
		if u(o) <= u(q) {
		} else {
			Q = *I(p.Add(a, v(u(l0))+192))
			R = 32 - Q
			e = base.I64_extend_i32_u(64 - Q)
			S = E + -5
			B = q
			C = t
			A = B
			c = C
			for {
				switch S {
				case 0:
					an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					k = base.I32_wrap_i64(j(v(an*-3523014627271114752) >> (uint(e) % 64)))
				case 1:
					ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					k = base.I32_wrap_i64(j(v(ao*-3523014627193847808) >> (uint(e) % 64)))
				case 2:
					ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					k = base.I32_wrap_i64(j(v(ap*-3523014627193167104) >> (uint(e) % 64)))
				case 3:
					aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					k = base.I32_wrap_i64(j(v(aq*-3523014627327384477) >> (uint(e) % 64)))
				default:
					ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					k = i(u(ac*-1640531535) >> (uint(R) % 32))
				}
				T = c - s
				*I(p.Add(a, base.MemoryEA(m, v(u(r+k<<2)), 0, 4))) = T
				if l2 == 0 {
				} else {
					U = 0
					D = 1
					for {
						l = c + D
						switch S {
						case 0:
							ar = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
							n = base.I32_wrap_i64(j(v(ar*-3523014627271114752) >> (uint(e) % 64)))
						case 1:
							as = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
							n = base.I32_wrap_i64(j(v(as*-3523014627193847808) >> (uint(e) % 64)))
						case 2:
							at = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
							n = base.I32_wrap_i64(j(v(at*-3523014627193167104) >> (uint(e) % 64)))
						case 3:
							au = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
							n = base.I32_wrap_i64(j(v(au*-3523014627327384477) >> (uint(e) % 64)))
						default:
							ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
							n = i(u(ad*-1640531535) >> (uint(R) % 32))
						}
						V = r + n<<2
						ae = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
						if ae != 0 {
						} else {
							*I(p.Add(a, u(V))) = D + T
						}
						W = 1
						if U&W == 0 {
							U = W
							D = 2
							continue
						}
						break
						break
					}
				}
				X = A + 3
				if u(X) < u(o) {
					B = X
					C = A
					A = B
					c = C
					continue
				}
				break
				break
			}
		}
	} else {
		if u(o) <= u(q) {
		} else {
			F = *I(p.Add(a, v(u(l0))+192))
			G = 24 - F
			d = base.I64_extend_i32_u(56 - F)
			H = E + -5
			x = q
			y = t
			w = x
			b = y
			for {
				switch H {
				case 0:
					af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					f = base.I32_wrap_i64(j(v(af*-3523014627271114752) >> (uint(d) % 64)))
				case 1:
					ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					f = base.I32_wrap_i64(j(v(ag*-3523014627193847808) >> (uint(d) % 64)))
				case 2:
					ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					f = base.I32_wrap_i64(j(v(ah*-3523014627193167104) >> (uint(d) % 64)))
				case 3:
					ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					f = base.I32_wrap_i64(j(v(ai*-3523014627327384477) >> (uint(d) % 64)))
				default:
					Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					f = i(u(Z*-1640531535) >> (uint(G) % 32))
				}
				K = b - s
				*I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(f)>>6)&67108860)), 0, 4))) = f&255 | K<<8
				if l2 == 0 {
				} else {
					z = 1
					L = 0
					for {
						h = b + z
						switch H {
						case 0:
							aj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
							g = base.I32_wrap_i64(j(v(aj*-3523014627271114752) >> (uint(d) % 64)))
						case 1:
							ak = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
							g = base.I32_wrap_i64(j(v(ak*-3523014627193847808) >> (uint(d) % 64)))
						case 2:
							al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
							g = base.I32_wrap_i64(j(v(al*-3523014627193167104) >> (uint(d) % 64)))
						case 3:
							am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
							g = base.I32_wrap_i64(j(v(am*-3523014627327384477) >> (uint(d) % 64)))
						default:
							aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
							g = i(u(aa*-1640531535) >> (uint(G) % 32))
						}
						N = r + i(u(g)>>6)&67108860
						ab = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
						if ab != 0 {
						} else {
							*I(p.Add(a, u(N))) = g&255 | (z+K)<<8
						}
						O = 1
						if L&O == 0 {
							z = 2
							L = O
							continue
						}
						break
						break
					}
				}
				P = w + 3
				if u(P) < u(o) {
					x = P
					y = w
					w = x
					b = y
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn66003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, ah, K, aS, ai, aT, aj, ak, al, aU, f, L, g, w, am, an i
	var A, N, ao, o, q, ap, j, O, P, C, aq, ar, as, at, x, au i
	var Q, aV, aW, av, aX, aw, R, aY, aZ, ax, a0, S, T, ay, a1, az i
	var U, aA, a2, c, k, d, e, V, aB, aC, r, l, s, aD, W, a3 i
	var X, aE, aF, D, Y, E, Z, a4, a5, aG, a6, aa, t, y, z, F i
	var ab, ac, ad, a7, a8, aH, a9, ae, aI, aJ, af, aK, n, aL, G, ba i
	var bb, bc, bd, aM, aN, aO, J, aP, aQ, aR i
	if l3 == 0 {
		return -72
	}
	if u(l3) < 4 {
		goto h
	}
	ag = -1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+l3+ag)), 0, 1))))
	if ah == 0 {
		aR = ag
		goto d
	}
	if u(l3) <= 4294967176 {
		goto i
	}
	return l3
d:
	return aR
e:
	w = l4 + 4
	am = 0
	if am < l1 {
		goto j
	}
	an = am
k:
	A = l0 + an
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 2))))
	if l1 < 4 {
		goto l
	}
	ao = (0 - N) & 31
	o = l0
	q = f
	ap = L
	j = g
m:
	if j < 4 {
		goto n
	}
	C = q & 7
	aq = 1
	ar = i(u(q) >> 3)
o:
	as = j - ar
	at = l2 + as
	x = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if u(A+-3) <= u(o) {
		goto f
	}
	if aq == 0 {
		goto f
	}
	au = 2
	Q = w + i(u(x<<(uint(C)%32))>>(uint(ao)%32))<<(uint(au)%32)
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(aV)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	av = o + aW
	aX = i(*B(p.Add(a, v(u(Q))+2)))
	aw = C + aX
	R = w + i(u(x<<(uint(aw)%32))>>(uint(ao)%32))<<(uint(au)%32)
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))) = h(aY)
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	ax = av + aZ
	a0 = i(*B(p.Add(a, v(u(R))+2)))
	S = aw + a0
	if u(S) <= 32 {
		o = ax
		q = S
		ap = x
		j = as
		goto m
	}
	c = ax
	k = 14733648
	d = S
	e = x
a:
	if u(A-c) < 2 {
		af = c
		aK = k
		n = d
		aL = e
		goto p
	}
	V = A + -2
	aB = (0 - N) & 31
	aC = 14733648
	if 32 < u(d) {
		t = c
		y = d
		z = e
		F = aC
		goto b
	}
	r = c
	l = k
	s = d
	aD = e
q:
	if u(l) < u(l2+4) {
		goto r
	}
	aE = 1
	aF = i(u(s) >> 3)
	D = s & 7
s:
	Y = l - aF
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if u(V) < u(r) {
		goto t
	}
	if aE != 0 {
		goto u
	}
t:
	t = r
	y = D
	z = E
	F = Y
b:
	if u(V) < u(t) {
		aI = t
		aJ = y
		goto v
	}
	ab = t
	ac = y
w:
	ad = w + i(u(z<<(uint(ac)%32))>>(uint(aB)%32))<<2
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))) = h(a7)
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 2, 1))))
	aH = ac + a8
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 3, 1))))
	ae = ab + a9
	if u(ae) <= u(V) {
		ab = ae
		ac = aH
		goto w
	}
	aI = ae
	aJ = aH
v:
	af = aI
	aK = F
	n = aJ
	aL = z
p:
	if u(A) <= u(af) {
		J = n
		goto c
	}
	G = w + i(u(aL<<(uint(n)%32))>>(uint(0-N)%32))<<2
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(ba)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))))
	if bb != 1 {
		goto x
	}
	bc = i(*B(p.Add(a, v(u(G))+2)))
	J = n + bc
c:
	if J == 32 {
		goto y
	}
	aP = -20
z:
	if aK == l2 {
		goto A
	}
	aQ = -20
B:
	aR = aQ
	goto d
i:
	al = l3 + -4
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2+al)), 0, 4)))
	f = 8 - (base.I32_clz(ah) ^ 31)
	L = aU
	g = al
	goto e
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	switch l3 + -2 {
	case 0:
		ai = K
		goto g
	case 1:
		goto C
	default:
		aj = K
	}
D:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+l3+-1)), 0, 1))))
	if ak != 0 {
		goto E
	}
	return -20
g:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	aj = aT<<8 + ai
	goto D
C:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	ai = aS<<16 | K
	goto g
E:
	f = base.I32_clz(ak) - l3<<3 + 9
	L = aj
	g = 0
	goto e
j:
	an = l1
	goto k
f:
	c = o
	k = at
	d = C
	e = x
	goto a
l:
	T = l2 + g
	if g < 4 {
		goto F
	}
	ay = T - i(u(f)>>3)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	c = l0
	k = ay
	d = f & 7
	e = a1
	goto a
n:
	if j == 0 {
		c = o
		k = l2
		d = q
		e = ap
		goto a
	}
	O = i(u(q) >> 3)
	if j < O {
		goto G
	}
	P = O
H:
	C = q - P<<3
	aq = base.B2i32(O <= j)
	ar = P
	goto o
G:
	P = j
	goto H
F:
	if g == 0 {
		c = l0
		k = T
		d = f
		e = L
		goto a
	}
	az = i(u(f) >> 3)
	if g < az {
		goto I
	}
	U = az
J:
	aA = T - U
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	c = l0
	k = aA
	d = f - U<<3
	e = a2
	goto a
I:
	U = g
	goto J
K:
	t = aG
	y = aa
	z = E
	F = aC
	goto b
r:
	if l == l2 {
		t = r
		y = s
		z = aD
		F = l2
		goto b
	}
	W = i(u(s) >> 3)
	a3 = base.B2i32(u(l2) <= u(l-W))
	if u(l2) <= u(l-W) {
		goto L
	}
	X = l - l2
M:
	aE = a3
	aF = X
	D = s - X<<3
	goto s
L:
	X = W
	goto M
u:
	Z = w + i(u(E<<(uint(D)%32))>>(uint(aB)%32))<<2
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(a4)
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 3, 1))))
	aG = r + a5
	a6 = i(*B(p.Add(a, v(u(Z))+2)))
	aa = D + a6
	if u(aa) <= 32 {
		r = aG
		l = Y
		s = aa
		aD = E
		goto q
	}
	goto K
x:
	if 31 < u(n) {
		J = n
		goto c
	}
	bd = i(*B(p.Add(a, v(u(G))+2)))
	aM = n + bd
	aN = 32
	if u(aM) < u(aN) {
		goto N
	}
	aO = aN
O:
	J = aO
	goto c
N:
	aO = aM
	goto O
y:
	aP = l1
	goto z
A:
	aQ = aP
	goto B
}
