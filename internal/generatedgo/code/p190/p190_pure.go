package p190

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p189"
	"sync/atomic"
	p "unsafe"
)

func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, w, N, e, O, b, P, d, Q, R, S, T, x, U, V, W i
	var y, z, X, Y, h, Z, aa, ab, ac, ad, ae, f, af, j, ag, k i
	var ah, l, ai, n, aj, ak, al, am, A, an, ao, C, D, ap, g, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, o, aE, aF i
	var aG, aH, aI, aJ, aK, aL, q, aM, aN, aO, c, E, aP, F, aQ, r i
	var G, H, J, s, t, aR, aS, K i
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if L == 0 {
		w = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = w
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = w
		return 1
	}
	Fn1421(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = Fn1423(m, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = Fn1423(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = Fn1423(m, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	R = Fn1939(m, e, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if base.B2i32(T == 0) == 0 {
		goto g
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = x
	c = 1
b:
	if l3 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if E == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l3))+36)) = E + -1
i:
	return c
a:
	return 0
c:
	c = 0
	goto b
g:
	U = i(*B(p.Add(a, u(l2))))
	if U&1 == 0 {
		goto j
	}
	V = Fn1369(m, b, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	y = 0
k:
	z = y + 1
	X = *I(p.Add(a, u(l2)))
	Y = base.I32_div_s(X+-1, i(2))
	if Y < z {
		goto e
	}
	h = 0
	Z = Fn1943(m, b, b, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = h
		goto b
	}
	ab = Fn1943(m, b, b, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		c = h
		goto b
	}
	ad = Fn1938(m, b, b, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		y = z
		goto k
	}
	c = h
	goto b
e:
	aF = Fn1943(m, d, b, l2, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto c
	}
	aH = Fn1938(m, d, b, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = 0
		goto b
	}
	aJ = Fn1388(m, d, e)
	a = m.M
	if aJ == 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 525960, 1075, 207912)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 3, 116, q, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = q
	goto b
j:
	f = Fn1423(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = Fn1423(m, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = Fn1423(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	l = 0
m:
	ai = *I(p.Add(a, u(l2)))
	n = 0
	aj = Fn1677(m, f, ai, n, n, n, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	al = Fn1939(m, f, f, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	an = Fn1369(m, d, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = 0
n:
	D = C + 1
	ap = *I(p.Add(a, u(l2)))
	if ap <= D {
		goto o
	}
	g = 0
	aq = Fn1943(m, b, b, l2, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		c = g
		goto b
	}
	as = Fn1943(m, j, d, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		c = g
		goto b
	}
	au = Fn1942(m, k, j, e, l2, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = g
		goto b
	}
	aw = Fn1938(m, b, b, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = g
		goto b
	}
	ay = Fn1938(m, d, j, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		C = D
		goto n
	}
	c = g
	goto b
p:
	aB = *I(p.Add(a, v(u(d))+4))
	if base.B2i32(aB == 0) == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 525960, 1065, 207912)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 3, 113, o, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = o
	goto b
o:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if base.B2i32(aA == 0) == 0 {
		goto q
	}
	if u(l) < 49 {
		l = l + 1
		goto m
	}
q:
	goto p
l:
	aN = Fn1369(m, l0, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = base.B2i32(aN != 0)
	goto b
d:
	goto i
h:
	aP = *I(p.Add(a, v(u(l3))+24))
	F = aP + -1
	*I(p.Add(a, v(u(l3))+24)) = F
	aQ = *I(p.Add(a, v(u(l3))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+F<<2)), 0, 4)))
	G = *I(p.Add(a, v(u(l3))+32))
	if u(G) <= u(r) {
		goto f
	}
	H = *I(p.Add(a, v(u(l3))+12))
	J = r - G
	*I(p.Add(a, v(u(l3))+12)) = H + J
	s = J
	t = (H + -1) & 15
r:
	if s == 0 {
		goto f
	}
	if t != 0 {
		goto s
	}
	aR = *I(p.Add(a, v(u(l3))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = aS
	K = 15
t:
	s = s + 1
	t = K
	goto r
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = r
	goto d
s:
	K = t + -1
	goto t
}
func Fn2857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, z, g, A, o, B, C, D, E, h, F, b, G, H i
	var q, J, K, d, j, L, N, O, P, Q, R, S, r, T, V, W i
	var X, Y, Z, aa, ab, s, ac, ad, ae, t, k, af, ag, ah, l, ai i
	var w, aj, ak, f, e, al, am, an, n i
	_ = H
	x = m.G0
	c = x - 32
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531123, 315, 235219)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 59, 786690, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = g
c:
	m.G0 = c + 32
	return n
f:
	o = 0
	B = Fn2876(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn3953(m, B)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	h = m.T0[E].(func(*base.Module, i) i)(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		f = o
		e = o
		goto b
	}
	b = Fn3731(m, 16, 531123, 224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(i(1))))
	q = Fn2876(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	d = 0
i:
	j = Fn2878(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 531123, 236, 41705)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = P
	Fn2574(m, 60, 524558, 179578, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	Fn2856(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	f = 0
	e = h
b:
	Fn2856(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[am].(func(*base.Module, i))(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
l:
	n = 0
	goto c
a:
	return 0
m:
	s = Fn4421(m, j, d, 384846)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s == 0 {
		goto n
	}
	ad = Fn4423(m, d, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ad
n:
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(b))) = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if t != 0 {
		w = t
		goto d
	}
	k = Fn4780(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = k
	if k != 0 {
		w = k
		goto d
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531123, 287, 61821)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 59, 524303, l, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = b
	e = l
	goto b
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	d = K
	goto i
j:
	R = Fn4421(m, j, d, 56808)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = Fn4423(m, d, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = r
	if r != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 531123, 246, 41705)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l1))+8))
	Y = Fn2877(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = Y
	*I(p.Add(a, v(u(c))+16)) = X
	Fn2574(m, 60, 524558, 1422603, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
d:
	aj = Fn4792(m, w, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 < aj {
		n = 1
		goto c
	}
	f = b
	e = 0
	goto b
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, L, N, aa, ab, t, ac, ad, w, O, ae, af, ag, ah, ai i
	var aj, ak, f, g, x, h, al, am, P, an, ao, ap, aq, Q, R, y i
	var e, ar, as, at, au, k, z, l, av, aw, S, n, A, o, ax, ay i
	var T, U, C, q, az, r, D, s, aA, aB, V, aC, aD, W, aE, aF i
	var aG, aH, E, F, G, H, aI, aJ, X, Y, K, aK, aL, aM, aN, aO i
	var d i
	var aP, aQ j
	_, _, _, _, _, _, _ = aj, an, ap, ar, at, aC, aE
	Z = m.G0
	c = Z - 48
	m.G0 = c
	if l3&-1073741817 != 0 {
		d = -1
		goto b
	}
	L = 0
	N = l1 - l2
	if base.B2i32(l1 != l2)&base.B2i32(L < l3)&(base.B2i32(u(N) < u(l3))|base.B2i32(u(L-l3) < u(N))) == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 532100, 397, 232559)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 162, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = t
b:
	m.G0 = c + 48
	return d
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ad == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	d = l3 + 16
	goto b
a:
	return 0
f:
	if u(l3) < 24 {
		d = -1
		goto b
	}
	if l1 != 0 {
		goto h
	}
	d = l3 + -16
	goto b
g:
	w = l1 + 8
	if l3 == 0 {
		goto i
	}
	base.MemoryCopy(m, w, l2, l3)
i:
	O = -1
	ae = Fn4739(m, l2, l3, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = O
		goto b
	}
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+l3)), 8, 8))) = aP
	Fn3737(m, c, 20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn4485(m, l0+32, 8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 1 {
		d = O
		goto b
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = aQ
	aj = Fn3646(m, l0, w, w, l3+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = l3 + 16
	g = l1
	x = i(u(f) >> 1)
	h = f + l1 + -1
j:
	if x != 0 {
		al = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
		am = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		*B(p.Add(a, u(h))) = b(am)
		*B(p.Add(a, u(g))) = b(al)
		P = -1
		g = g + 1
		x = x + P
		h = h + P
		goto j
	}
	*J(p.Add(a, v(u(l0))+32)) = 369832251558649162
	an = Fn3646(m, l0, l1, l1, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = f
	goto b
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 369832251558649162
	ap = Fn3646(m, l0, c+40, l2, 8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = l0 + 32
	if l1 != l2 {
		y = l2
		goto k
	}
	R = l3 + -8
	if R == 0 {
		goto l
	}
	base.MemoryCopy(m, l1, l1+8, R)
l:
	y = l2 + -8
k:
	e = l3 + -16
	ar = Fn3646(m, l0, l1, y+8, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn3646(m, l0, c+32, y+l3+-8, 8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = c + 40
	z = 4
	l = c + 47
m:
	if z != 0 {
		av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
		*B(p.Add(a, u(l))) = b(aw)
		*B(p.Add(a, u(k))) = b(av)
		S = -1
		k = k + 1
		z = z + S
		l = l + S
		goto m
	}
	n = l1
	A = i(u(e) >> 1)
	o = e + l1 + -1
n:
	if A != 0 {
		ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
		ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
		*B(p.Add(a, u(o))) = b(ay)
		*B(p.Add(a, u(n))) = b(ax)
		T = -1
		n = n + 1
		A = A + T
		o = o + T
		goto n
	}
	U = c + 32
	if U == 0 {
		goto o
	}
	C = U
	q = 8
p:
	if q == 0 {
		goto c
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+31+q)), 0, 1))) = b(az)
	C = C + 1
	q = q + -1
	goto p
q:
	aC = Fn3646(m, l0, l1, l1, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = c + 40
	aE = Fn3646(m, l0, W, W, 8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn4739(m, l1, e, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		K = -1
		goto d
	}
	E = c
	F = c + 40
	G = 8
	H = 0
r:
	if G == 0 {
		goto s
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	X = 1
	E = E + X
	F = F + X
	G = G + -1
	H = aI ^ aJ | H
	goto r
c:
	goto q
o:
	r = Q
	D = 4
	s = l0 + 39
t:
	if D == 0 {
		goto c
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, u(s))) = b(aB)
	*B(p.Add(a, u(r))) = b(aA)
	V = -1
	r = r + 1
	D = D + V
	s = s + V
	goto t
d:
	Fn3737(m, c+40, 8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn3737(m, c, 20)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn3737(m, c+32, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn3737(m, Q, 8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if K != -1 {
		d = K
		goto b
	}
	Fn3737(m, l1, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = -1
	goto b
s:
	if H&255 != 0 {
		goto u
	}
	Y = e
v:
	K = Y
	goto d
u:
	Y = -1
	goto v
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, d, e, s, L, x, y, n, t, z, N, O, P, Q, o i
	var f, k, g, R, S, q, A, T, C, D, l, E, U, V, W, X i
	var Y, h, Z, aa, ab, r, ac, ad, w i
	var ae, af, F, G, ag, H, ah, ai, aj, ak, al, am, an j
	K = m.G0
	c = K - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, v(u(l0))+40))
	s = i(*B(p.Add(a, u(l0))))
	if s&64 != 0 {
		goto d
	}
	m.T0[e].(func(*base.Module, i, i, i))(m, l0, l0+16, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ae = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = ae + 1
d:
	x = s & 7
	*B(p.Add(a, u(l0))) = b(x)
	y = x ^ 15
	n = y
	t = 0
e:
	if n == 15 {
		goto f
	}
	z = l0 + n
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	O = 0
	*B(p.Add(a, u(z))) = b(O)
	n = n + 1
	t = (t | N) << 8
	goto e
a:
	return 0
f:
	P = i(*B(p.Add(a, v(u(l0))+15)))
	Q = 1
	*B(p.Add(a, v(u(l0))+15)) = b(Q)
	if t|P == l3 {
		goto g
	}
	w = -1
b:
	m.G0 = c + 16
	return w
g:
	af = *J(p.Add(a, v(u(l0))+32))
	F = af + base.I64_extend_i32_u(i(u(l3+15)>>3)|1)
	*J(p.Add(a, v(u(l0))+32)) = F
	if !(v(F) <= 2305843009213693952) {
		w = -2
		goto b
	}
	o = l0 + 16
	f = l1
	k = l2
	g = l3
h:
	if u(g) < 16 {
		goto i
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	ag = *J(p.Add(a, v(u(l0))+16))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ag ^ H
	ah = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+24)) = G ^ ah
	m.T0[e].(func(*base.Module, i, i, i))(m, o, o, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.T0[e].(func(*base.Module, i, i, i))(m, l0, c, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 15
j:
	A = l0 + q
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	C = T + 1
	*B(p.Add(a, u(A))) = b(C)
	if q == 8 {
		goto k
	}
	if C&255 == 0 {
		q = q + -1
		goto j
	}
k:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = G ^ ai
	aj = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = H ^ aj
	D = 16
	f = f + D
	k = k + D
	g = g + -16
	goto h
i:
	if g == 0 {
		goto c
	}
	l = 0
l:
	if u(g) <= u(l) {
		goto m
	}
	E = l0 + l + 16
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 1))))
	W = U ^ V
	*B(p.Add(a, u(E))) = b(W)
	l = l + 1
	goto l
c:
	r = y
n:
	if r == 16 {
		goto o
	}
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 1))) = b(ac)
	r = r + 1
	goto n
m:
	m.T0[e].(func(*base.Module, i, i, i))(m, o, o, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.T0[e].(func(*base.Module, i, i, i))(m, l0, c, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 0
p:
	if u(g) <= u(h) {
		goto c
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))))
	ab = Z ^ aa
	*B(p.Add(a, base.MemoryEA(m, v(u(k+h)), 0, 1))) = b(ab)
	h = h + 1
	goto p
o:
	m.T0[e].(func(*base.Module, i, i, i))(m, l0, c, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*B(p.Add(a, u(l0))) = b(s)
	ak = *J(p.Add(a, v(u(l0))+16))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ak ^ al
	am = *J(p.Add(a, v(u(l0))+24))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+24)) = am ^ an
	w = 0
	goto b
}
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, D, c, E, U, k, l, F, V, W, d, e, n, o, X, G i
	var q, Y, Z, aa, H, ab, ac, ad, ae, af, K, L, r, f, ag, ah i
	var ai, s, t, w, x, aj, ak, al, y, N, am, O i
	var P, g, h, z, an, ao, Q, ap, aq, R, ar, as, at, au, av, A j
	var aw, ax, ay, C, az, aA, aB, aC, S, aD, aE, aF, aG j
	T = m.G0
	D = 16
	c = T - D
	m.G0 = c
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	E = i(u(l3) >> 4)
	g = P + base.I64_extend_i32_u(E)
	if u(l3) < u(D) {
		goto b
	}
	if 4294967295 < v(g) {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+16))
	if U == 0 {
		goto b
	}
	k = base.I32_wrap_i64(g)
	l = 0
h:
	if u(k) < 2 {
		goto i
	}
	F = 1
	k = i(u(k) >> (uint(F) % 32))
	l = l + F
	goto h
c:
	m.G0 = c + 16
	return O
d:
	O = 0
	goto c
e:
	f = l3 & 15
	if f == 0 {
		goto f
	}
	az = *J(p.Add(a, v(u(l0))+32))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	*J(p.Add(a, v(u(l0))+120)) = az ^ aA
	aB = *J(p.Add(a, v(u(l0))+40))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = aB ^ aC
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, u(l0)))
	m.T0[ah].(func(*base.Module, i, i, i))(m, l0+120, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = L
	t = c
	w = f
	x = r
j:
	if w == 0 {
		goto g
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	al = aj ^ ak
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(al)
	y = 1
	s = s + y
	t = t + y
	w = w + -1
	x = x + y
	goto j
k:
	ab = *I(p.Add(a, v(u(l0))+12))
	ac = *I(p.Add(a, v(u(l0))+80))
	ad = *I(p.Add(a, v(u(l0))+64))
	ae = *I(p.Add(a, v(u(l0))+16))
	m.T0[ae].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, l2, E, ab, ac+1, l0+120, ad, l0+136)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	K = l3 & -16
	L = l1 + K
	r = l2 + K
	goto e
b:
	d = l1
	e = l2
	h = P + 1
l:
	if v(g) < v(h) {
		L = d
		r = e
		goto e
	}
	z = h
	n = 0
m:
	if base.I32_wrap_i64(z)&1 != 0 {
		goto n
	}
	z = j(v(z) >> 1)
	n = n + 1
	goto m
i:
	V = Fn4100(m, l0, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto k
	}
	goto d
a:
	return 0
n:
	o = Fn4100(m, l0, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	Q = an ^ ao
	*J(p.Add(a, v(u(l0))+120)) = Q
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	R = ap ^ aq
	*J(p.Add(a, v(u(l0))+128)) = R
	G = 8
	q = c + G
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = ar ^ R
	as = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = as ^ Q
	Y = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, v(u(l0))+4))
	m.T0[Z].(func(*base.Module, i, i, i))(m, c, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	au = *J(p.Add(a, u(c)))
	av = *J(p.Add(a, v(u(l0))+120))
	A = au ^ av
	*J(p.Add(a, v(u(l0))+136)) = at ^ A
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	ax = *J(p.Add(a, u(q)))
	ay = *J(p.Add(a, v(u(l0))+128))
	C = ax ^ ay
	*J(p.Add(a, v(u(l0))+144)) = aw ^ C
	*J(p.Add(a, u(q))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = A
	*J(p.Add(a, u(c))) = A
	H = 16
	d = d + H
	e = e + H
	h = h + 1
	goto l
f:
	*J(p.Add(a, v(u(l0))+80)) = g
	O = 1
	goto c
g:
	N = c + 8
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
	if f == 0 {
		goto o
	}
	base.MemoryCopy(m, c, r, f)
o:
	am = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(am)
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	aE = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+136)) = aD ^ aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	aG = *J(p.Add(a, u(N)))
	*J(p.Add(a, v(u(l0))+144)) = aF ^ aG
	goto f
	goto g
}
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var T, f, n, c, U, V, W, D, X, E, s, F, G, Y, Z, t i
	var aa, ab, ac, w, ad, o, H, g, ae, af, I, J, K, L, x, ag i
	var ah, d, e, ai, N, y, aj, ak, z, O, h, P, al, am, an, ao i
	var ap, q, A, C, aq, ar, as, Q, R, S, j, k, l, at, au, r i
	T = m.G0
	f = T - 64
	m.G0 = f
	if l7 != 0 {
		n = l7
		goto e
	}
	n = 9490808
e:
	c = Fn2821(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 < c {
		goto f
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 524674, 93, 38621)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 4, 181, D, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
c:
	m.G0 = f + 64
	return r
f:
	E = -1
	s = l2 + E
	F = c << 1
	G = F ^ E
	if l4 <= s+G {
		goto g
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 524674, 99, 38621)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 110, t, t)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		r = t
		goto c
	}
a:
	return 0
g:
	if F|1 < l2 {
		goto h
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 524674, 104, 38621)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 4, 120, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = w
	goto c
h:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(o)
	H = l1 + c
	g = H + 1
	ae = Fn2624(m, l5, l6, g, o, n, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		R = o
		goto d
	}
	I = 0
	J = s - l4
	K = J + G
	if K == I {
		goto i
	}
	base.MemoryFill(m, g+c, i(0), K)
i:
	L = 1
	x = l1 + L
	*B(p.Add(a, base.MemoryEA(m, v(u(g+J+(c^-1))), 0, 1))) = b(L)
	if l4 == 0 {
		goto j
	}
	base.MemoryCopy(m, H+l2-l4-c, l3, l4)
j:
	ag = Fn4483(m, l0, x, c, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 1 {
		R = I
		goto d
	}
	d = s - c
	e = Fn3730(m, d, 524674, 126)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	N = 0
	j = N
	k = d
	l = N
b:
	Fn3737(m, f, 64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn3736(m, j, k, 524674, 147)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = l
	goto c
d:
	S = 0
	j = S
	k = S
	l = R
	goto b
k:
	if l8 != 0 {
		goto l
	}
	y = n
m:
	aj = Fn4654(m, e, d, x, c, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		j = e
		k = d
		l = 0
		goto b
	}
	z = 0
	if z < d {
		goto n
	}
	O = z
o:
	h = z
p:
	if O == h {
		goto q
	}
	P = g + h
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))))
	an = al ^ am
	*B(p.Add(a, u(P))) = b(an)
	h = h + 1
	goto p
l:
	y = l8
	goto m
n:
	O = d
	goto o
q:
	ao = Fn4654(m, f, c, g, d, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		j = e
		k = d
		l = 0
		goto b
	}
	q = x
	A = f
	C = c
r:
	if C == 0 {
		j = e
		k = d
		l = 1
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	as = aq ^ ar
	*B(p.Add(a, u(q))) = b(as)
	Q = 1
	q = q + Q
	A = A + Q
	C = C + -1
	goto r
}
func Fn4688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, g, c, z, e, A, k, l, C, D, E, n, F, G, H, o i
	var J, K, L, N, q, O, P, h, Q, R, S, T, U, V, r, W i
	var X, Y, Z, aa, s, ab, ac, ad, t, w, j, ae, af, ag, ah, ai i
	var aj, x, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, f, d i
	y = m.G0
	g = y - 16
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	z = *I(p.Add(a, v(u(l0))+72))
	e = Fn3127(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if k == 0 {
		goto e
	}
	l = Fn2821(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < l {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 527191, 151, 292104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 4, 143, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = g + 16
	return d
a:
	return 0
c:
	if f < 0 {
		d = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	d = 1
	goto b
e:
	aA = *I(p.Add(a, v(u(c))+20))
	aB = Fn4592(m, l4, l3, l1, e, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = aB
	goto c
f:
	if l4 == l {
		goto g
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 527191, 156, 292104)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 4, 143, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = -1
	goto b
g:
	K = *I(p.Add(a, v(u(c))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L != 95 {
		goto h
	}
	N = *I(p.Add(a, v(u(c))+20))
	if N != 1 {
		d = -1
		goto b
	}
	q = Fn4714(m, 0, l3, l4, l1, g+12, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q <= 0 {
		d = q
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	f = P
	goto c
h:
	h = -1
	Q = *I(p.Add(a, v(u(c))+20))
	switch Q + h {
	case 0:
		goto i
	default:
		d = h
		goto b
	case 4:
		goto j
	case 5:
	}
	am = Fn4689(m, c, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = h
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ap = *I(p.Add(a, v(u(c))+24))
	aq = *I(p.Add(a, v(u(c))+28))
	ar = *I(p.Add(a, v(u(c))+32))
	as = Fn4700(m, e, ao, l3, ap, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = h
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	av = Fn1358(m, au)
	a = m.M
	aw = base.I32_div_s(av+7, i(8))
	ax = *I(p.Add(a, v(u(c))+40))
	ay = Fn4592(m, aw, ax, l1, e, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = ay
	goto c
i:
	ai = *I(p.Add(a, v(u(c))+24))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	x = Fn4719(m, aj, l3, l4, l1, g+8, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if x <= 0 {
		d = x
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	f = al
	goto c
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	S = Fn1358(m, R)
	a = m.M
	T = base.I32_div_s(S+7, i(8))
	if u(l4) < u(T) {
		goto k
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 527191, 171, 292104)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 120, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = h
	goto b
k:
	X = Fn4689(m, c, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 527191, 175, 292104)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 4, 524292, s, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = h
	goto b
l:
	if l4 == 0 {
		goto m
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	base.MemoryCopy(m, ac, l3, l4)
m:
	ad = *I(p.Add(a, v(u(c))+24))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	switch t + -672 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	if t == 64 {
		w = 51
		goto q
	}
	w = -1
q:
	j = w
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+l4)), 0, 1))) = b(j)
	af = *I(p.Add(a, v(u(c))+40))
	ag = Fn4592(m, l4+1, af, l1, e, 5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = ag
	goto c
p:
	j = 53
	goto d
o:
	j = 54
	goto d
n:
	j = 52
	goto d
}
func Fn5064(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, c, n, a3, am, w, a4, a5, a6, j, a7, a8, an, a9, q, x i
	var y, ba, bb, bc, o, e, bd, ao, ap, d, k, be, aq, z, bf, bg i
	var bh, g, l, A, bi, bj, bk, h, ar, C, bl, D, bm, bn, E, bo i
	var bp, bq, br, as, bs, bt, r, at, F, bu, G, bv, bw, H, bx, by i
	var bz, bA, au, bB, bC, s, J, K, L, av, aw, ax, ay, az, N, O i
	var P, Q, aA, aB, aC, aD, aE, R, S, T, U, aF, aG, aH, aI, aJ i
	var V, W, aK, aL, aM, aN, bD, X, Y, Z, aO, aP, aQ, aR, aS, aa i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aT, ab, ac, bO, bP, bQ i
	var f, bR, aU, ad, bS, ae, bT, bU, af, bV, bW, bX, bY, aV, bZ, b0 i
	var t, ag, ah, ai, aW, aX, aY, aZ, a0, aj, a1, b1, b2, b3, b4, b5 i
	var ak, b6, al i
	_, _ = bH, bK
	a2 = m.G0
	c = a2 - 80
	m.G0 = c
	if l0 == 0 {
		goto w
	}
	n = 0
x:
	if l0 != 0 {
		goto y
	}
	am = -1
z:
	if am <= n {
		goto A
	}
	w = 0
	if l0 == w {
		j = w
		goto h
	}
	if n < 0 {
		j = w
		goto h
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a4 <= n {
		j = 0
		goto h
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+n<<2)), 0, 4)))
	j = a6
h:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a8&-2 != 2 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if a9 != 1 {
		goto c
	}
	q = 0
	if j == q {
		o = q
		goto d
	}
	x = *I(p.Add(a, u(j)))
	if x == 0 {
		o = q
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if y == 0 {
		o = q
		goto d
	}
	ba = *I(p.Add(a, u(x)))
	if ba < 2 {
		o = q
		goto d
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	o = bb<<8 | bc
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	Fn4800(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	ao = 0
	if o == 2 {
		goto B
	}
	ap = ao
C:
	if o == 1 {
		goto D
	}
	d = ap
E:
	k = ao
n:
	if e != 0 {
		goto F
	}
	aq = -1
G:
	if aq+-1 <= k {
		goto H
	}
	z = 0
	if e == z {
		g = z
		goto i
	}
	if k < 0 {
		g = z
		goto i
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bf <= k {
		g = 0
		goto i
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+k<<2)), 0, 4)))
	g = bh
i:
	l = k + 1
	A = 0
	if e == A {
		h = A
		goto j
	}
	if l < 0 {
		h = A
		goto j
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bi <= l {
		h = 0
		goto j
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+l<<2)), 0, 4)))
	h = bk
j:
	ar = c + 64
	C = 0
	if g == C {
		r = C
		goto e
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch bl {
	case 0:
		goto I
	case 1:
		goto J
	default:
		r = C
	}
e:
	if r == 0 {
		goto a
	}
	at = c + 32
	F = 0
	if h == F {
		s = F
		goto f
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch bu {
	case 0:
		goto K
	case 1:
		goto L
	default:
		s = F
	}
f:
	if s == 0 {
		goto a
	}
	J = 0
	if d == J {
		N = J
		goto o
	}
	K = c + 64
	L = c + 48
	av = d
M:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aw != ax {
		goto N
	}
	ay = 1
	az = av + -1
	if az != 0 {
		K = K + ay
		L = L + ay
		av = az
		goto M
	}
	N = J
o:
	if 0 < N {
		goto a
	}
	O = 0
	if d == O {
		R = O
		goto p
	}
	P = c + 32
	Q = c + 16
	aA = d
O:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aB != aC {
		goto P
	}
	aD = 1
	aE = aA + -1
	if aE != 0 {
		P = P + aD
		Q = Q + aD
		aA = aE
		goto O
	}
	R = O
p:
	if 0 < R {
		goto a
	}
	S = 0
	if d == S {
		V = S
		goto q
	}
	T = c + 48
	U = c + 32
	aF = d
Q:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aG != aH {
		goto R
	}
	aI = 1
	aJ = aF + -1
	if aJ != 0 {
		T = T + aI
		U = U + aI
		aF = aJ
		goto Q
	}
	V = S
q:
	if -1 < V {
		goto a
	}
	W = d
S:
	if W < 1 {
		goto T
	}
	aK = -1
	aL = W + aK
	aM = aL + (c + 32)
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	bD = aN + aK
	*B(p.Add(a, u(aM))) = b(bD)
	if aN == 0 {
		W = aL
		goto S
	}
T:
	X = 0
	if d == X {
		aa = X
		goto r
	}
	Y = c + 48
	Z = c + 32
	aO = d
U:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aP != aQ {
		goto V
	}
	aR = 1
	aS = aO + -1
	if aS != 0 {
		Y = Y + aR
		Z = Z + aR
		aO = aS
		goto U
	}
	aa = X
r:
	if aa == 0 {
		goto W
	}
	k = l
	goto n
k:
	m.G0 = c + 80
	return al
a:
	al = 0
	goto k
w:
	Fn2571(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	Fn2573(m, 524384, 894, 366778)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	ak = 0
	Fn2574(m, 34, 107, ak, ak)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	al = ak
	goto k
A:
	a1 = 1483
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b1 == a1 {
		goto X
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
X:
	*I(p.Add(a, v(u(l0))+16)) = a1
	Fn4800(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = Fn5062(m, l0)
	a = m.M
	al = b3
	goto k
y:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = a3
	goto z
c:
	n = n + 1
	goto x
b:
	return 0
B:
	ap = 16
	goto C
D:
	d = 4
	goto E
H:
	if e != 0 {
		goto Y
	}
	aT = -1
Z:
	ab = aT + -1
	ac = 0
	if e == ac {
		f = ac
		goto l
	}
	if ab < 0 {
		f = ac
		goto l
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bO <= ab {
		f = 0
		goto l
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+ab<<2)), 0, 4)))
	f = bQ
l:
	if f == 0 {
		goto c
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if bR != 1 {
		goto c
	}
	aU = c + 64
	ad = 0
	if f == ad {
		t = ad
		goto g
	}
	bS = *I(p.Add(a, u(f)))
	switch bS {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		t = ad
	}
g:
	if t == 0 {
		goto a
	}
	ag = 0
	if d == ag {
		aj = ag
		goto s
	}
	ah = c + 64
	ai = c + 48
	aW = d
ac:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if aX != aY {
		goto ad
	}
	aZ = 1
	a0 = aW + -1
	if a0 != 0 {
		ah = ah + aZ
		ai = ai + aZ
		aW = a0
		goto ac
	}
	aj = ag
s:
	if 1 <= aj {
		goto a
	}
	goto c
F:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aq = be
	goto G
t:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bt = Fn5061(m, c+48, bs, d, 255)
	a = m.M
	r = bt
	goto e
J:
	E = 0
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bq = Fn5061(m, ar, bp, d, E)
	a = m.M
	if bq == E {
		r = E
		goto e
	}
	br = *I(p.Add(a, v(u(g))+4))
	as = br + 4
	goto t
I:
	D = 0
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bn = Fn5061(m, ar, bm, d, D)
	a = m.M
	if bn == D {
		r = D
		goto e
	}
	as = g + 4
	goto t
u:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bC = Fn5061(m, c+16, bB, d, 255)
	a = m.M
	s = bC
	goto f
L:
	H = 0
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = Fn5061(m, at, by, d, H)
	a = m.M
	if bz == H {
		s = H
		goto f
	}
	bA = *I(p.Add(a, v(u(h))+4))
	au = bA + 4
	goto u
K:
	G = 0
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bw = Fn5061(m, at, bv, d, G)
	a = m.M
	if bw == G {
		s = G
		goto f
	}
	au = h + 4
	goto u
N:
	N = aw - ax
	goto o
P:
	R = aB - aC
	goto p
R:
	V = aG - aH
	goto q
W:
	bE = Fn5058(m, c+12, c+64, c+16, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bH = Fn4799(m, e, k, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if e == 0 {
		goto m
	}
	if l < 0 {
		goto m
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bJ <= l {
		goto m
	}
	bK = Fn4787(m, e, l)
	a = m.M
m:
	Fn5045(m, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	Fn5045(m, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto n
V:
	aa = aP - aQ
	goto r
Y:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aT = bN
	goto Z
v:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	b0 = Fn5061(m, c+48, bZ, d, 255)
	a = m.M
	t = b0
	goto g
ab:
	af = 0
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bX = Fn5061(m, aU, bW, d, af)
	a = m.M
	if bX == af {
		t = af
		goto g
	}
	bY = *I(p.Add(a, v(u(f))+4))
	aV = bY + 4
	goto v
aa:
	ae = 0
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bU = Fn5061(m, aU, bT, d, ae)
	a = m.M
	if bU == ae {
		t = ae
		goto g
	}
	aV = f + 4
	goto v
ad:
	aj = aX - aY
	goto s
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var R, b, x, S, T, l, y, U, V, n, z, W, X, c, d, e i
	var o, A, Y, B, f, q, C, Z, D, aa, g, r, E, ab, F, ac i
	var h, s, G, ad, H, ae, k, t, af, w, ag, ah, ai, K, L, N i
	var O, P i
	var aj, ak, al, am, an, ao, ap, aq, Q, ar, as j
	R = m.G0
	b = R - 160
	m.G0 = b
	if l1 == 0 {
		c = l2
		d = l3
		e = l4
		goto a
	}
	if l3 != 0 {
		l = l3
		goto c
	}
	x = Fn3819(m, l1, 66308)
	a = m.M
	if x != 0 {
		goto e
	}
	l = 0
c:
	if l2 != 0 {
		n = l2
		goto d
	}
	y = Fn3819(m, l1, 232944)
	a = m.M
	if y != 0 {
		goto f
	}
	n = 0
d:
	if l4 != 0 {
		c = n
		d = l
		e = l4
		goto a
	}
	z = Fn3819(m, l1, 396023)
	a = m.M
	if z != 0 {
		goto g
	}
	c = n
	d = l
	e = 0
a:
	if d != 0 {
		goto h
	}
	f = b + 32
i:
	if c == 0 {
		g = f
		goto j
	}
	q = b + 12
	C = 0
	if c == C {
		D = C
		goto k
	}
	Z = Fn9478(m, c)
	a = m.M
	D = Z
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = -1
	*I(p.Add(a, v(u(q))+12)) = D
	*I(p.Add(a, v(u(q))+8)) = c
	*I(p.Add(a, v(u(q))+4)) = 4
	*I(p.Add(a, u(q))) = 232944
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = aa
	L = 20
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ak
	g = f + L
j:
	if l5 == 0 {
		h = g
		goto l
	}
	r = b + 12
	E = 0
	if l5 == E {
		F = E
		goto m
	}
	ab = Fn9478(m, l5)
	a = m.M
	F = ab
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = -1
	*I(p.Add(a, v(u(r))+12)) = F
	*I(p.Add(a, v(u(r))+8)) = l5
	*I(p.Add(a, v(u(r))+4)) = 4
	*I(p.Add(a, u(r))) = 155499
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = ac
	N = 20
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = am
	h = g + N
l:
	if e == 0 {
		k = h
		goto n
	}
	s = b + 12
	G = 0
	if e == G {
		H = G
		goto o
	}
	ad = Fn9478(m, e)
	a = m.M
	H = ad
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = -1
	*I(p.Add(a, v(u(s))+12)) = H
	*I(p.Add(a, v(u(s))+8)) = e
	*I(p.Add(a, v(u(s))+4)) = 4
	*I(p.Add(a, u(s))) = 396023
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4))) = ae
	O = 20
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = ao
	k = h + O
n:
	if l6 == 0 {
		w = k
		goto p
	}
	t = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4))) = -1
	*I(p.Add(a, v(u(t))+12)) = l7
	*I(p.Add(a, v(u(t))+8)) = l6
	*I(p.Add(a, v(u(t))+4)) = 5
	*I(p.Add(a, u(t))) = 30181
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 4))) = af
	P = 20
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = aq
	w = k + P
p:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = Q
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 4))) = ag
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = as
	ah = Fn3076(m, l0, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
	K = ah
r:
	m.G0 = b + 160
	return K
b:
	K = 0
	goto r
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if S != 4 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	l = T
	goto c
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if U != 4 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	n = V
	goto d
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if W != 4 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	c = n
	d = l
	e = X
	goto a
h:
	o = b + 32
	A = 0
	if d == A {
		B = A
		goto s
	}
	Y = Fn9478(m, d)
	a = m.M
	B = Y
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = -1
	*I(p.Add(a, v(u(o))+12)) = B
	*I(p.Add(a, v(u(o))+8)) = d
	*I(p.Add(a, v(u(o))+4)) = 4
	*I(p.Add(a, u(o))) = 66308
	f = b + 52
	goto i
q:
	return 0
}
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, B, b, n, e, C, d, D, E, F, G, o, H, J, k, f i
	var K, L, N, O, P, Q, R, S, T, U, V, W, q, r, X, Y i
	var Z, aa, ab, ac, ad, l, ae, s, af, ag, ah, ai, aj, ak, t, al i
	var am, an, g, h, j, ao, ap, w, aq, x, y, z, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, A i
	c = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, u(b))) = c
	e = Fn4600(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		g = c
		h = c
		j = c
		goto c
	}
	d = Fn1365(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = Fn1373(m, d, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	o = i(u(l1+7) >> 3)
	H = Fn6314(m, b+28, o, b+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	k = 0
	if l2 != 0 {
		s = k
		goto d
	}
	f = i(u(l1+15) >> 4)
	K = Fn6314(m, b+28, f, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	N = Fn6314(m, b+28, f, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = Fn6314(m, b+28, f, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = Fn6314(m, b+28, f, b+4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn6314(m, b+28, f, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	V = Fn6314(m, b+28, o, b+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+16))
	r = *I(p.Add(a, v(u(b))+12))
	X = Fn4611(m, e, q, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	g = r
	h = q
	j = d
c:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 522781, 496, 235805)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 9, 524292, w, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	x = g
	y = h
	z = j
f:
	Fn1363(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(b))+24))
	Fn1363(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn1363(m, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn1363(m, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+8))
	Fn1363(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(b))+4))
	Fn1363(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, u(b)))
	Fn1363(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(b))+20))
	Fn1363(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn4602(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = 0
g:
	m.G0 = b + 32
	return A
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 522781, 499, 235805)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 9, 524291, t, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, v(u(b))+16))
	x = am
	y = an
	z = d
	goto f
d:
	af = *I(p.Add(a, v(u(b))+24))
	ag = Fn4610(m, e, af, d, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		g = k
		h = 0
		j = d
		goto c
	}
	ai = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, u(l0))) = ai
	A = e
	goto g
e:
	Z = *I(p.Add(a, v(u(b))+8))
	aa = *I(p.Add(a, v(u(b))+4))
	ab = *I(p.Add(a, u(b)))
	ac = Fn4612(m, e, Z, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		g = k
		h = 0
		j = d
		goto c
	}
	l = 0
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, u(b))) = l
	*I(p.Add(a, v(u(b))+8)) = l
	ae = *I(p.Add(a, v(u(b))+20))
	s = ae
	goto d
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, k, L, c, w, N, x, O, P, Q, R, S, y, T, U, V i
	var W, X, z, Y, l, f, g, Z, aa, ab, ac, d, ad, A, ae, C i
	var af, ag, ah, ai, h, j, aj, ak, al, am, an, ao, ap, aq, D, ar i
	var n, o, as, E, s, F, at, q, t, au, av, G, aw, H, ax, ay i
	var az, J, aA, aB, r, aC, e i
	K = m.G0
	k = K - 80
	m.G0 = k
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if L != 1 {
		goto i
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1 != 0 {
		goto j
	}
	w = 0
	if l2|l4 == w {
		e = w
		goto b
	}
	if l2 == 0 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = N
k:
	x = 1
	if l4 == 0 {
		e = x
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = O
	e = x
b:
	m.G0 = k + 80
	return e
e:
	t = Fn7040(m, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(l0)))
	G = Fn7040(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if t == 0 {
		r = g
		goto d
	}
	if G == 0 {
		r = g
		goto d
	}
	H = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = Fn7041(m, l0, l3, q, H, ax, H, t, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		r = g
		goto d
	}
	J = *I(p.Add(a, v(u(c))+20))
	if J == 0 {
		goto l
	}
	base.MemoryCopy(m, l1, t, J)
l:
	aA = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, u(l2))) = aA
	aB = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, u(l4))) = aB
	r = 1
d:
	Fn2255(m, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = r
	goto b
f:
	if s == f {
		goto m
	}
	Fn3737(m, s, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	q = F
	goto e
c:
	Fn2255(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = n
	s = o
	F = 0
	goto f
g:
	n = l
	o = f
	goto c
i:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 525616, 668, 375823)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 57, 125, D, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = -2
	goto b
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(Q) <= u(P) {
		goto n
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 525616, 566, 252406)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 142, 309219, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = y
	goto b
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(V) <= u(U) {
		goto o
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 525616, 570, 252406)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 142, 309240, z)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		e = z
		goto b
	}
a:
	return 0
o:
	l = *I(p.Add(a, v(u(l0))+28))
	f = *I(p.Add(a, v(u(l0))+24))
	g = 0
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 76, 4)))
	ac = *I(p.Add(a, v(u(l0))+12))
	d = Fn2254(m, Z, ab, g, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		q = g
		goto e
	}
	A = Fn2258(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	if l == 0 {
		goto h
	}
	h = l
	j = f
p:
	aj = Fn7034(m, d, A, j, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		n = h
		o = j
		goto c
	}
	al = Fn2260(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		n = h
		o = j
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	ao = an | 1
	*B(p.Add(a, v(u(d))+8)) = b(ao)
	E = h
	s = j
	F = d
	goto f
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if 66 < u(C) {
		goto g
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = Fn4478(m, af, k, C, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 1 {
		n = l
		o = f
		goto c
	}
	ai = *I(p.Add(a, v(u(c))+28))
	h = ai
	j = k
	goto p
}
func Fn8282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	c := m.M
	var F, a, g, e, o, G, d, H, h, q, k, l, r, s, t, w i
	var x, y, z, n, K, L, N, O, P, Q, R, S, A, T, C, U i
	var D, V, E, W, f, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj j
	_, _, _ = X, aa, ac
	F = m.G0
	a = F - 256
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 248, 8))) = 37
	g = a + 248 | 1
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&2048 == 0 {
		d = g
		goto b
	}
	o = e & 74
	if o == 8 {
		d = g
		goto b
	}
	if o == 64 {
		d = g
		goto b
	}
	G = 43
	*B(p.Add(c, v(u(a))+249)) = b(G)
	d = a + 248 | 2
b:
	if e&512 == 0 {
		h = d
		goto g
	}
	H = 35
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(H)
	h = d + 1
g:
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if q == 0 {
		x = h
		goto h
	}
	k = l5 + 1
	l = h
	r = q
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))) = b(r)
	s = 1
	t = l + s
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w != 0 {
		k = k + s
		l = t
		r = w
		goto i
	}
	x = t
h:
	y = e & 74
	if y != 64 {
		goto j
	}
	n = 111
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))) = b(n)
	K = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if K&1 != 0 {
		goto f
	}
	L = Fn8947(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	O = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = O
	Fn8949(m, 17640228)
	c = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*J(p.Add(c, u(a))) = l4
	A = a + 224
	T = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	C = Fn8261(m, A, 24, T, a+248, a)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = A + C
	V = *I(p.Add(c, v(u(l2))+4))
	switch V&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		f = D
		goto c
	}
d:
	f = a + 224
c:
	X = Fn8422(m, a+20, l2+28)
	c = m.M
	Fn8279(m, a+224, f, D, a+32, a+28, a+24, a+20)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto m
	}
	ac = Fn8423(m, a+20)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(c, v(u(a))+28))
	af = *I(p.Add(c, v(u(a))+24))
	ag = Fn8280(m, l1, a+32, ae, af, l2, l3)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = a + 256
	return ag
j:
	if y != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	z = 120
p:
	n = z
	goto e
n:
	n = 100
	goto e
o:
	z = 88
	goto p
a:
	return 0
k:
	Q = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
l:
	E = i(*B(p.Add(c, v(u(a))+224)))
	switch E + -43 {
	case 0, 2:
		goto q
	default:
	}
	if C < 2 {
		goto d
	}
	if E != 48 {
		goto d
	}
	W = i(*B(p.Add(c, v(u(a))+225)))
	if W|32 != 120 {
		goto d
	}
	f = a + 224 | 2
	goto c
q:
	f = a + 224 | 1
	goto c
m:
	Z = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aa = Fn8423(m, a+20)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
}
func Fn9700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, e, f, s, c, g, t, w, x, y, h, z, k, A, C i
	var D, E, F, G, H, K, L, N, O, P, Q, R, T, l, n, o i
	var U, V, W, X, q, Y, Z, aa, ab, ac, ad, ae, af, ag, d i
	var ah, ai, aj, ak, al, am j
	_ = ab
	r = m.G0
	b = r - 16
	m.G0 = b
	e = 47
	f = Fn9470(m, l0, e)
	a = m.M
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if s == e {
		goto e
	}
	c = 0
f:
	if c == 0 {
		goto g
	}
	if l0 != c {
		goto h
	}
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	d = 0
	goto c
g:
	if l1 == 0 {
		goto i
	}
	Fn9662(m, b+4, l0, l1, l1-l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < ad {
		goto j
	}
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
j:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l2))) = am
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = ag
	goto b
e:
	c = f
	goto f
h:
	if u(l1) <= u(c) {
		goto k
	}
	g = 1
	if l1-c == g {
		d = g
		goto c
	}
	Fn9662(m, b+4, l0, c, c-l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < w {
		goto l
	}
	x = *I(p.Add(a, u(l2)))
	y = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
l:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l2))) = ah
	h = b + 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = z
	k = c + 1
	Fn9662(m, b+4, k, l1, l1-k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < C {
		goto m
	}
	D = *I(p.Add(a, u(l3)))
	E = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
m:
	ai = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, u(l3))) = ai
	F = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4))) = F
	goto b
k:
	if l1 == 0 {
		goto n
	}
	Fn9662(m, b+4, l0, l1, l1-l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < H {
		goto o
	}
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
o:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l2))) = aj
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = N
	goto b
a:
	return 0
n:
	Fn9662(m, b+4, l0, c, c-l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < P {
		goto p
	}
	Q = *I(p.Add(a, u(l2)))
	R = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
p:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l2))) = ak
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = T
	l = 1
	n = c + l
	o = Fn9646(m, b+4, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < V {
		goto q
	}
	W = *I(p.Add(a, u(l3)))
	X = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
q:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(l3))) = al
	q = 8
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+q)), 0, 4))) = Y
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if Z != 0 {
		goto b
	}
	d = l
	goto c
i:
	ab = Fn9646(m, b+4, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, w, x, y, z, A, C, D, E, F, G, H, K, L, g i
	var N, O, P, k, Q, R, S, T, l, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, e, n, o, d, ae, af, q, ag, r, h, ah, ai, aj i
	var ak, al, am, f i
	var s j
	_, _ = D, ac
	t = m.G0
	c = t - 688
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 8))) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 400, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, c+648, c+584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(c))+584)))
	if F&40 == 0 {
		goto d
	}
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1434, 1))))
	if K&96 != 0 {
		goto d
	}
	h = 1
e:
	ah = *I(p.Add(a, v(u(c))+584))
	if ah == 0 {
		goto h
	}
	ai = Fn25226(m, c+12, 512, l1, l2, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+524)) = ai
	ak = *I(p.Add(a, v(u(c))+584))
	al = Fn10785(m, l0, c+12, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		f = 7
		goto b
	}
h:
	f = h
b:
	m.G0 = c + 688
	return f
g:
	L = m.G1
	g = L + 384
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25231(m, N, l3, c+584)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 680, 4)))
	if P != 3 {
		goto f
	}
	base.MemoryCopy(m, c+544, c+648, i(40))
	k = *I(p.Add(a, u(g)))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6328, 1))) = b(Q)
	R = *I(p.Add(a, v(u(k))+1764))
	S = Fn28349(m, R, c+544)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	f = 7
	goto b
a:
	return 0
d:
	h = 7
	goto e
f:
	e = *I(p.Add(a, v(u(c))+584))
	if e&16 == 0 {
		goto j
	}
	d = 1
c:
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 396, 4)))
	q = m.T0[af].(func(*base.Module, i, i, i) i)(m, l0, c+648, c+584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d < q {
		goto k
	}
	r = d
l:
	h = r
	goto e
i:
	l = *I(p.Add(a, u(g)))
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6328, 1))) = b(U)
	V = *I(p.Add(a, v(u(l))+1764))
	W = Fn27291(m, c+544, V, c+528, c+584)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto f
	}
	Y = *I(p.Add(a, v(u(c))+584))
	if Y == 0 {
		goto m
	}
	Z = Fn25226(m, c+12, 512, l1, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+524)) = Z
	ab = *I(p.Add(a, v(u(c))+584))
	ac = Fn10785(m, l0, c+12, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	f = 3
	goto b
j:
	n = 2
	if e&n != 0 {
		d = 3
		goto c
	}
	if e&1 != 0 {
		d = n
		goto c
	}
	if e&40 != 0 {
		goto n
	}
	o = 0
o:
	d = o
	goto c
n:
	o = 7
	goto o
k:
	r = q
	goto l
}
func Fn11030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, c, o, x, y, N, O, P, Q, R, S, z, T, U, V, W i
	var d, e, A, X, f, C, g, h, D, E, q, Y, Z, k, F, l i
	var n, G, K, aa, ab, ac, ad, ae, af, r, ag, ah, ai, aj, ak, s i
	var al, am, an, ao, ap, t, aq, ar, as, at, au, w, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE j
	L = m.G0
	c = L - 96
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	switch o + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
	A = 0
m:
	X = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(X)
	*I(p.Add(a, v(u(c))+32)) = 0
	q = A
n:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aA
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(Y)
	if q != 0 {
		goto o
	}
	Z = 6
	*B(p.Add(a, v(u(c))+28)) = b(Z)
	*I(p.Add(a, v(u(c))+8)) = 0
p:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aC
	aD = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+32)) = aD
	aa = 0
	*B(p.Add(a, v(u(c))+56)) = b(aa)
	ab = Fn28912(m, c+64, c+32, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto q
	}
	ao = i(*B(p.Add(a, v(u(c))+56)))
	if ao != 1 {
		goto e
	}
	ap = i(*B(p.Add(a, v(u(c))+36)))
	if ap&1 != 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(c))+32))
	if t == 0 {
		goto e
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	m.T0[ar].(func(*base.Module, i))(m, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	at = i(*B(p.Add(a, v(u(c))+88)))
	if at != 1 {
		goto f
	}
	au = i(*B(p.Add(a, v(u(c))+68)))
	if au&1 != 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(c))+64))
	if w == 0 {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	m.T0[aw].(func(*base.Module, i))(m, w)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	m.G0 = c + 96
	return ab
r:
	f = c + 32
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	g = y + 1
	h = d + -1
	switch C {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	Fn28795(m, f, C, g, h)
	a = m.M
b:
	q = e
	goto n
c:
	if d != 0 {
		goto r
	}
	A = e
	goto m
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = W
	e = V
	goto c
k:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	z = 16
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	d = T | U<<(uint(z)%32)
	e = R | S<<(uint(z)%32)
	goto c
j:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	d = Q
	e = P
	goto c
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = O
	e = N
	goto c
v:
	E = 1
	Fn28798(m, f, E, g, h, E)
	a = m.M
	goto b
u:
	Fn28798(m, f, 1, g, h, 0)
	a = m.M
	goto b
t:
	Fn28798(m, f, 0, g, h, 1)
	a = m.M
	goto b
s:
	D = 0
	Fn28798(m, f, D, g, h, D)
	a = m.M
	goto b
o:
	k = c + 8
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	l = x + 1
	n = q + -1
	switch F {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	Fn28795(m, k, F, l, n)
	a = m.M
d:
	goto p
z:
	K = 1
	Fn28798(m, k, K, l, n, K)
	a = m.M
	goto d
y:
	Fn28798(m, k, 1, l, n, 0)
	a = m.M
	goto d
x:
	Fn28798(m, k, 0, l, n, 1)
	a = m.M
	goto d
w:
	G = 0
	Fn28798(m, k, G, l, n, G)
	a = m.M
	goto d
q:
	ad = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if ae != 1 {
		goto g
	}
	af = i(*B(p.Add(a, v(u(c))+36)))
	if af&1 != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(c))+32))
	if r == 0 {
		goto g
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	if aj != 1 {
		goto h
	}
	ak = i(*B(p.Add(a, v(u(c))+68)))
	if ak&1 != 0 {
		goto h
	}
	s = *I(p.Add(a, v(u(c))+64))
	if s == 0 {
		goto h
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i))(m, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn11632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, S, f, T, t, V, w, W, X, d, Y, Z, aa, ab, e i
	var g, ac, ad, ae, x, af, ag, ah, y, ai, aj, ak, z, al, am, an i
	var ao, ap, aq, A, ar, as, at, au, o, av, q, aw, C, ax, ay, r i
	var az, aA, D, aB, aC, aD, E, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, F, G, h i
	var H, aT, aU, aV, k, aW, s, K, aX, aY, l, n, aZ, L, a0, N j
	var O, P, Q j
	R = m.G0
	c = R - 80
	m.G0 = c
	S = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if T == 0 {
		goto g
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = t
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 152, 4)))
	d = m.T0[X].(func(*base.Module, i, i) i)(m, w, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 106, 1))))
	if ab != 0 {
		goto b
	}
	e = c + 64
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ac = base.I32_div_s(g+8, i(9))
	if g < 19 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if ad != 0 {
		goto i
	}
	H = 1000000000000000000
j:
	*J(p.Add(a, u(e))) = H
	y = 2
k:
	ai = Fn28811(m, d, 30, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	l = aX
l:
	ao = *I(p.Add(a, v(u(l0))+116))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 106, 1))))
	if aq != 0 {
		goto b
	}
	if 32536771199 < v(l) {
		goto b
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	aZ = j(v(n) >> 63)
	*B(p.Add(a, v(u(l0))+106)) = b(aZ)
	if 0 <= n {
		goto m
	}
	h = 1
c:
	m.G0 = c + 80
	return h
b:
	G = 1
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	h = G
	goto c
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 132, 4)))
	aY = m.T0[am].(func(*base.Module, i) j)(m, z)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 0
		l = aY
		goto l
	}
a:
	return 0
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 8 < u(g+-10) {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aT = j(*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))))
	aU = j(*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))))
	k = aT*1000000000 + aU
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = k
	if u(ae+16) < 17 {
		s = 0
		goto o
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aW = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag+ac<<2)), 0, 4))))
	s = aW
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = s
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if ah != 1 {
		goto p
	}
	K = 0
	*J(p.Add(a, v(u(e))+8)) = K - s
	*J(p.Add(a, u(e))) = K - k
p:
	y = 0
	goto k
i:
	H = -1000000000000000000
	goto j
n:
	if 8 < u(g+-1) {
		k = 0
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aV = j(*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))))
	k = aV
	goto d
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1764, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i, i, j))(m, A, l1, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if au == 0 {
		goto b
	}
	o = 0
	*I(p.Add(a, v(u(c))+4)) = o
	L = base.I64_div_u_s(n, j(1000))
	av = i(*B(p.Add(a, v(u(l0))+104)))
	if av != 0 {
		goto q
	}
	q = o
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = q
	aw = i(*B(p.Add(a, v(u(f))+1436)))
	if aw&1 == 0 {
		goto s
	}
	if q != 0 {
		r = o
		goto e
	}
	C = 0
	*I(p.Add(a, v(u(l1))+24)) = C
	r = C
e:
	Fn27277(m, f, c+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l != 32536771199 {
		goto f
	}
	aA = i(*B(p.Add(a, v(u(l0))+104)))
	if aA&255 == 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(f))+1764))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	m.T0[aC].(func(*base.Module, i, i, j))(m, D, c+8, 32536771199)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = 1
	aE = *I(p.Add(a, v(u(c))+4))
	aF = *I(p.Add(a, v(u(l1))+16))
	aG = *I(p.Add(a, v(u(l1))+12))
	aH = *I(p.Add(a, v(u(l1))+20))
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, v(u(l1))+4))
	aK = *I(p.Add(a, v(u(l1))+8))
	a0 = j(*U(p.Add(a, v(u(l1))+24)))
	N = base.I64_extend_i32_u(aF<<6|aG<<12|aH)<<24 | base.I64_extend_i32_u((aI*13+aJ)<<5|aK)<<41 + a0
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if aL != 0 {
		goto t
	}
	O = N
u:
	aM = *I(p.Add(a, v(u(c))+8))
	aN = *I(p.Add(a, v(u(c))+12))
	aO = *I(p.Add(a, v(u(c))+16))
	aP = *I(p.Add(a, v(u(c))+24))
	aQ = *I(p.Add(a, v(u(c))+20))
	aR = *I(p.Add(a, v(u(c))+28))
	P = base.I64_extend_i32_u((aM*13+aN)<<5|aO)<<41 | base.I64_extend_i32_u(aP<<6|aQ<<12|aR)<<24 | 999999
	aS = i(*B(p.Add(a, v(u(c))+36)))
	if aS != 0 {
		goto v
	}
	Q = P
w:
	F = i(u(aE&2)>>(uint(E)%32)) | base.B2i32(Q < O)
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		h = E
		goto c
	}
f:
	h = r
	goto c
q:
	q = base.I32_wrap_i64(L)
	goto r
s:
	ax = Fn65690(m, l1, base.I32_wrap_i64(n-L*1000), c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = ax
	goto e
t:
	O = 0 - N
	goto u
v:
	Q = 0 - P
	goto w
}
func Fn12211(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, f, l, C, E, F, n, q, e, c, k, G, H, K, r i
	var L, N, O, P, Q, h, R, S, T, U, V, W, X, Y, Z, o i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, s, aj, ak, al, am, an, ao i
	var ap, aq, ar, t, as, at, au, av, aw, ax, ay, az, aA, g, w, aB i
	var aC, aD, x, aE, aF, aG, aH, aI, y i
	var aJ, aK j
	var aL d
	z = 0
	A = m.G0
	f = A - 528
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l0 + 76
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(z)
	l = l0 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		goto e
	}
	F = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	q = 0
	e = C
	c = q
	k = q
f:
	G = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+c)), 0, 4))) = 0
	H = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K+c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+c)), 0, 4))) = L
	N = *I(p.Add(a, v(u(l0))+24))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N+k)), 0, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+28))
	Q = *I(p.Add(a, v(u(l0))+72))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q+c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+c)), 0, 4))) = R
	S = *I(p.Add(a, v(u(l0))+32))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S+c)), 0, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	V = *I(p.Add(a, v(u(h))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+c)), 0, 4))) = V
	W = *I(p.Add(a, u(h)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	aJ = m.T0[X].(func(*base.Module, i) j)(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if aJ&-2305843009213693953 != 0 {
		g = e
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+72))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Z+c)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 111, 1))))
	if aa&1 != 0 {
		g = e
		goto b
	}
	ab = *I(p.Add(a, u(o)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 84, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	switch ad {
	case 0, 4:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		g = e
	}
b:
	w = k + 1
	aB = *I(p.Add(a, u(l)))
	if u(w) < u(aB) {
		e = g
		c = c + 4
		k = w
		goto f
	}
e:
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 28, 4)))
	x = m.T0[aD].(func(*base.Module, i, i, i) i)(m, l0+40, l, f+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(x)
	if x == 0 {
		goto j
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, u(f))) = aG
	*I(p.Add(a, v(u(f))+4)) = f + 16
	Fn52178(m, 1123, 0, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	y = 1
k:
	m.G0 = f + 528
	return y
a:
	return 0
d:
	aA = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+c)), 0, 4))) = e
	g = e + 8
	goto b
h:
	ar = *I(p.Add(a, v(u(l0))+72))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ar+c)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 128, 4)))
	aL = m.T0[at].(func(*base.Module, i) d)(m, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aL
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 72, 4)))
	if aw == 3 {
		goto c
	}
	ax = *I(p.Add(a, v(u(l0))+72))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+c)), 0, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 106, 1))))
	if az != 0 {
		g = e
		goto b
	}
	goto d
i:
	ai = *I(p.Add(a, v(u(l0))+72))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ai+c)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	aK = m.T0[ak].(func(*base.Module, i) j)(m, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aK
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 72, 4)))
	if an == 3 {
		goto c
	}
	ao = *I(p.Add(a, v(u(l0))+72))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+c)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 106, 1))))
	if aq == 0 {
		goto d
	}
	g = e
	goto b
g:
	Fn12213(m, l0, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 72, 4)))
	if ah != 3 {
		g = e
		goto b
	}
	goto c
j:
	aI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))) = b(aI)
	y = 0
	goto k
}
func Fn12384(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, z, c, A, o, C, D, d, E, F, G, H, K, h, L, N i
	var O, q, P, Q, R, T, U, V, r, W, X, Y, Z, aa, ab, s i
	var ac, ad, ae, af, ag, f, ah, e, ai, aj, ak, al, t, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, w, aB, l, aC i
	var aD, aE, aF, x, aG i
	var y, aH, aI, g j
	_, _, _ = G, O, af
	n = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(n)
	*I(p.Add(a, v(u(c))+24)) = n
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	d = m.T0[D].(func(*base.Module, i, i) i)(m, o, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	F = 1
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	g = 0
b:
	aF = i(*B(p.Add(a, v(u(c))+28)))
	if aF != 1 {
		goto f
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	aG = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aG)
	a = m.M
f:
	m.G0 = c + 32
	return g
c:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aC {
		goto g
	}
	aD = *I(p.Add(a, u(e)))
	aE = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
g:
	g = base.I64_extend_i32_u(l ^ 1)
	goto b
a:
	az = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aA != 1 {
		goto h
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	aB = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aB)
	a = m.M
h:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	return 0
e:
	G = Fn11009(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	L = Fn12385(m, h, d, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		g = 0
		goto b
	}
	O = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	P = *I(p.Add(a, k[0]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, q, P, Q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 1
	if U == 0 {
		g = y
		goto b
	}
	r = *I(p.Add(a, k[1]))
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, r, 542566, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		g = y
		goto b
	}
	ab = *I(p.Add(a, k[2]))
	if ab != 2 {
		goto i
	}
	s = *I(p.Add(a, k[3]))
	ac = *I(p.Add(a, u(d)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, s, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4260, 4)))
	ah = *I(p.Add(a, u(d)))
	e = Fn9646(m, c, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 824, 4)))
	ak = Fn15645(m, f, aj, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if ak&233273407 != 0 {
		l = 0
		goto c
	}
	t = 0
	am = *I(p.Add(a, v(u(f))+20))
	an = *I(p.Add(a, v(u(f))+40))
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aq = Fn15651(m, h, f, am, an, f+100, ao, ap, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq != 0 {
		l = t
		goto c
	}
	as = *I(p.Add(a, u(d)))
	at = Fn15191(m, h, as, 0)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		l = at
		goto c
	}
d:
	av = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aw {
		goto j
	}
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
}
func Fn16296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var h u
	a := m.M
	var E, b, F, k, G, l, e, H, K, c, L, N, s, t, w, O i
	var f, P, x, n, y, o, Q, R, T, V, W, X, z, Y, Z, aa i
	var ab, ac, d, A, B, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, g, ax, C, q, D, r, ay i
	var az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK j
	_, _, _ = R, aj, az
	E = m.G0
	b = E - 48
	m.G0 = b
	if l1 != 11 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l2)))
	switch k + -4 {
	case 0, 4:
		goto d
	case 1, 2, 3:
		goto a
	default:
	}
	if k == 16 {
		goto d
	}
	if k != 1 {
		goto a
	}
	G = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	e = l + 16
	H = Fn9563(m, e, G)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	if K == 0 {
		goto e
	}
	c = l + 52
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if L == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+8))
	Fn16302(m, N)
	a = m.M
	s = 0
	*I(p.Add(a, v(u(c))+8)) = s
	t = *I(p.Add(a, v(u(c))+4))
	if t == s {
		goto f
	}
	w = t << 2
	if w == 0 {
		goto f
	}
	O = *I(p.Add(a, u(c)))
	base.MemoryFill(m, O, i(0), w)
f:
	*I(p.Add(a, v(u(c))+12)) = 0
e:
	if H != 0 {
		goto a
	}
h:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = 0
	n = f & 2147483647
	if n == 1 {
		goto i
	}
	y = f + -1
j:
	if n == 2147483647 {
		goto k
	}
	o = y
l:
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(o)))
	if f != Q {
		goto h
	}
	if o != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	if -1 < f {
		goto a
	}
m:
	R = Fn9368(m, e, n)
	a = m.M
a:
	m.G0 = b + 48
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	Fn16291(m, T, V, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if Y < X {
		goto n
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = Z
	aG = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = aG
o:
	d = z + 16
	A = Fn9563(m, d, 0)
	a = m.M
	if A != 0 {
		goto p
	}
	B = d
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = B
	ad = i(*S(p.Add(a, v(u(b))+11)))
	if ad < 0 {
		goto r
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = ae
	aH = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+32)) = aH
s:
	Fn16284(m, z+52, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto t
	}
	au = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < au {
		goto u
	}
	av = *I(p.Add(a, v(u(b))+32))
	aw = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, av, aw&2147483647)
	a = m.M
u:
	if A != 0 {
		goto c
	}
v:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	C = 0
	q = g & 2147483647
	if q == 1 {
		goto w
	}
	D = g + -1
x:
	if q == 2147483647 {
		goto y
	}
	r = D
z:
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(g), base.Ui32(r)))
	if g != ay {
		goto v
	}
	if r != 0 {
		goto c
	}
	if ax != 0 {
		goto A
	}
	if -1 < g {
		goto c
	}
A:
	az = Fn9368(m, d, q)
	a = m.M
c:
	aA = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aA {
		goto B
	}
	aB = *I(p.Add(a, u(b)))
	aC = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
B:
	aD = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aD {
		goto a
	}
	aE = *I(p.Add(a, v(u(b))+16))
	aF = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
	goto a
i:
	y = x
	goto j
k:
	o = x
	goto l
b:
	ap = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aq {
		goto C
	}
	ar = *I(p.Add(a, v(u(b))+16))
	as = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ar, as&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
t:
	return 0
n:
	aa = *I(p.Add(a, v(u(b))+16))
	ab = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, b, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto o
g:
	al = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < am {
		goto D
	}
	an = *I(p.Add(a, u(b)))
	ao = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto b
p:
	B = 0
	goto q
r:
	af = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, b+32, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto s
	}
	ai = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn22857(m, b+44)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto g
w:
	D = C
	goto x
y:
	r = C
	goto z
}
func Fn16578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, s, t, w, x, X, Y, Z, k, l, y, aa, g, ab, z, d i
	var ac, ad, ae, A, af, n, ag, ah, ai, aj, c, C, ak, al, am, an i
	var D, E, ao, h, F, ap, o, aq, ar, as, at, G, H, K, q, L i
	var N, e, au, av, O i
	var aw, ax, ay, az, aA, P, Q, R, r, T, U, f, V j
	_ = as
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 1))))
	if W == 0 {
		goto h
	}
	s = l0 + 576
	t = l0 + 12
	w = 1
	x = *I(p.Add(a, v(u(l0))+4))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 581, 1))))
	if X != w {
		goto i
	}
	Y = Fn16591(m, s, x, t, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = w
		goto b
	}
h:
	k = 0
	l = *I(p.Add(a, v(u(l0))+192))
	if l == k {
		e = k
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if y == 0 {
		e = k
		goto b
	}
	aa = *I(p.Add(a, u(l)))
	g = 0
j:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ax = *J(p.Add(a, v(u(l0))+56))
	if v(ax) <= v(aw) {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(g)>>7)&33554428)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab+g&511<<3)), 4, 4)))
	if z == 0 {
		goto c
	}
	d = z
k:
	Fn18651(m, l0+224, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	A = Fn14820(m, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		goto l
	}
	ay = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = ay + 1
e:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	P = base.I64_extend_i32_u(H)
	if H < 0 {
		goto m
	}
	f = P & 255
f:
	if f == 0 {
		goto c
	}
	V = 1
	d = d + base.I32_wrap_i64(j(v(f)>>(uint(V)%64))^(0-f&V))
	goto k
n:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = O
	*B(p.Add(a, v(u(c))+177)) = b(O)
	return 1
i:
	au = Fn16592(m, s, x, t, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return au
b:
	return e
a:
	return 0
d:
	e = 0
	goto b
c:
	N = g + 1
	if N != y {
		g = N
		goto j
	}
	goto d
l:
	n = 1
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn27328(m, ag, l1, A, n, n, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		e = n
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 581, 1))))
	if aj != 1 {
		goto o
	}
	c = *I(p.Add(a, v(u(l1))+4))
	C = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 468, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, c, C, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto n
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = D
	*B(p.Add(a, v(u(c))+177)) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
o:
	az = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = az + 1
	E = *I(p.Add(a, v(u(l0))+20))
	if E == 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(l0))+16))
	h = ao + 44
	F = E * 56
p:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 1))))
	if ap != 1 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if aq != 1 {
		goto g
	}
	ar = *I(p.Add(a, v(u(o))+8))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	as = Fn27329(m, ar, aA)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	G = F + -56
	if G != 0 {
		h = h + 56
		F = G
		goto p
	}
	goto e
m:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	Q = base.I64_extend_i32_u(K)&255<<7 | P&127
	if -1 < K {
		f = Q
		goto f
	}
	q = d + 2
	R = Q
	r = 14
q:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	T = (base.I64_extend_i32_u(L)&255+-1)<<(uint(r)%64) + R
	if 0 <= L {
		f = T
		goto f
	}
	U = r + 7
	if U == 70 {
		goto c
	}
	q = q + 1
	R = T
	r = U
	goto q
}
func Fn18129(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var L, N, O, P, b, Q, R, S, o, c, q, r, T, U, V, W i
	var d, e, X, Y, Z, s, aa, ab, f, t, w, x, ac, ad, ae, af i
	var g, h, ag, ah, ai, y, z, aj, ak, al, am, an, k, l, ao, ap i
	var aq, A, ar, as, C, D, E, at, au, av, n, aw, ax, ay, F, az i
	var aA i
	var G, K, aB, aC j
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if L&96 != 0 {
		goto h
	}
	N = Fn17719(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn18086(m, l0, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 20
	b = Fn17657(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if S&4096 != 0 {
		goto i
	}
	o = R
j:
	*I(p.Add(a, v(u(l1))+20)) = o
b:
	return 0
h:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 350, 2))))
	if c == 0 {
		goto c
	}
	if c&256 == 0 {
		goto k
	}
	G = *J(p.Add(a, v(u(l0))+328))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 1))))
	if q != 1 {
		goto l
	}
	if v(l2) <= v(G) {
		goto f
	}
c:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 374, 2))))
	if f == 0 {
		goto d
	}
	t = l0 + 352
	if f&256 == 0 {
		goto m
	}
	K = *J(p.Add(a, v(u(l0))+352))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 401, 1))))
	if w != 1 {
		goto n
	}
	if v(K) <= v(l2) {
		goto g
	}
d:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 398, 2))))
	if C == 0 {
		goto e
	}
	if C&256 == 0 {
		goto o
	}
	D = l0 + 376
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	aC = base.I64_rem_u_s(l2, aB)
	if aC == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	m.T0[au].(func(*base.Module, i, j, i))(m, E, l2, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	n = Fn17695(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 2))))
	if ay&4096 != 0 {
		goto p
	}
	F = ax
q:
	*I(p.Add(a, v(u(l1))+20)) = F
	goto b
a:
	return 0
i:
	o = b
	goto j
k:
	if c&128 != 0 {
		goto c
	}
	aa = Fn18132(m, l0, l1, base.F64_convert_i64_u(l2))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	goto c
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 4)))
	m.T0[U].(func(*base.Module, i, j, i, i))(m, r, l2, l0+328, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = i(*B(p.Add(a, v(u(l0))+400)))
	if W != 0 {
		goto r
	}
	d = 4
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = d
	e = Fn18062(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if Z&4096 != 0 {
		goto t
	}
	s = Y
u:
	*I(p.Add(a, v(u(l1))+20)) = s
	goto b
l:
	if v(G) <= v(l2) {
		goto c
	}
	goto f
r:
	d = 5
	goto s
t:
	s = e
	goto u
m:
	if f&128 == 0 {
		goto v
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 401, 1))))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 24, 4)))
	m.T0[al].(func(*base.Module, i, j, i, i))(m, z, l2, t, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*B(p.Add(a, v(u(l0))+401)))
	if an != 0 {
		goto w
	}
	k = 2
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = k
	l = Fn18062(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 2))))
	if aq&4096 != 0 {
		goto y
	}
	A = ap
z:
	*I(p.Add(a, v(u(l1))+20)) = A
	goto b
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	m.T0[ad].(func(*base.Module, i, j, i, i))(m, x, l2, t, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = i(*B(p.Add(a, v(u(l0))+401)))
	if af != 0 {
		goto A
	}
	g = 2
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = g
	h = Fn18062(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 2))))
	if ai&4096 != 0 {
		goto C
	}
	y = ah
D:
	*I(p.Add(a, v(u(l1))+20)) = y
	goto b
n:
	if v(l2) <= v(K) {
		goto d
	}
	goto g
A:
	g = 3
	goto B
C:
	y = h
	goto D
v:
	ar = Fn18133(m, l0, l1, base.F64_convert_i64_u(l2))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
w:
	k = 3
	goto x
y:
	A = l
	goto z
e:
	return 1
o:
	az = Fn18134(m, l0, l1, base.F64_convert_i64_u(l2))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto e
p:
	F = n
	goto q
}
func Fn18711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, e, h, w, f, x, k, y, l, n, z, A, C, o i
	var D, E, F, G, H, d, K, L, N, O, P, Q, R, T, q, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, r, ag, ah, ai, aj i
	var ak, al i
	var g, am, an, ao, ap j
	_, _, _, _, _ = x, A, D, aa, ak
	s = m.G0
	c = s - 176
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 0 {
		goto e
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = g
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = g
	*I(p.Add(a, v(u(c))+84)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*J(p.Add(a, v(u(c))+136)) = 1099511628032
	h = 18399584
	*I(p.Add(a, v(u(c))+132)) = h
	*I(p.Add(a, v(u(c))+128)) = h
	*I(p.Add(a, v(u(c))+124)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 4294967297
	*I(p.Add(a, v(u(c))+156)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 1))) = b(e)
	*B(p.Add(a, v(u(c))+64)) = b(e)
	*I(p.Add(a, v(u(c))+60)) = e
	*J(p.Add(a, v(u(c))+48)) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	x = base.B2i32(f < 0)
	if f < 0 {
		goto f
	}
	k = l1
g:
	y = *I(p.Add(a, v(u(l1))+4))
	if f < 0 {
		goto h
	}
	l = f
i:
	n = Fn9782(m, c+68, k, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn18712(m, c+84, c+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	o = 0
	*B(p.Add(a, v(u(c))+44)) = b(o)
	*I(p.Add(a, v(u(c))+40)) = o
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	D = Fn28991(m, c+84, c+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(c))+28))
	H = *I(p.Add(a, v(u(c))+32))
	d = Fn9782(m, c+16, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 15
	Fn18713(m, c+168, F, d, d, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto k
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
k:
	af = i(*B(p.Add(a, v(u(c))+44)))
	if af != 1 {
		goto l
	}
	r = 0
	*I(p.Add(a, v(u(c))+40)) = r
	*B(p.Add(a, v(u(c))+44)) = b(r)
	ag = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ag)
	a = m.M
l:
	ah = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < ah {
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
m:
	ak = Fn17281(m, c+84)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	Z = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = Fn17281(m, c+84)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
d:
	return
f:
	k = w
	goto g
h:
	l = y
	goto i
c:
	V = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Y = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, X, Y&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
a:
	R = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if T != 1 {
		goto o
	}
	q = 0
	*I(p.Add(a, v(u(c))+40)) = q
	*B(p.Add(a, v(u(c))+44)) = b(q)
	U = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, U)
	a = m.M
o:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto c
j:
	N = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto p
	}
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn20536(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, ad, s, A, t, C, D, h, ae, l, E, F, af, ag, G, n i
	var ah, o, H, K, q, ai, r, L, N, e, aj, f, O, P, Q, R i
	var S, T, U, V, W, X, ak, al, am, w, Y, an, ao, Z, aa, ab i
	var c, ac, x, ap, aq, ar, y, as, at, au, z, av, aw, ax, g, ay j
	var az, aA, aB, aC, aD, aE j
	_ = af
	d = 0
	ad = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1240, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+256)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+264)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+504)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+512)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+752)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+760)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1000)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1008)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1256)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1248)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1504)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1496)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1488, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1752)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1744)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2000)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1992)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8))) = c
	s = 6432
	for {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = 0
		A = s + 28
		if A != 6656 {
			s = A
			continue
		}
		break
		break
	}
	t = 6656
	for {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 4))) = 0
		C = t + 28
		if C != 6880 {
			t = C
			continue
		}
		break
		break
	}
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6880, 8))) = ac
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6900, 1))) = b(D)
	*I(p.Add(a, v(u(l0))+v(k[4]))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[5]))), 0, 8))) = ac
	h = D
	for {
		if u(h) < 8 {
			G = h * 28
			n = l0 + 6408 + G
			*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 0
			ah = m.G0
			o = ah - 32
			aa = 16
			H = o + aa
			y = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = y
			K = o + 24
			*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = y
			*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = y
			as = *J(p.Add(a, v(u(o))+8))
			*J(p.Add(a, u(n))) = as
			at = *J(p.Add(a, u(H)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = at
			au = *J(p.Add(a, u(K)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n+aa)), 0, 8))) = au
			q = l0 + 6632 + G
			*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = 0
			ai = m.G0
			r = ai - 32
			ab = 16
			L = r + ab
			z = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = z
			N = r + 24
			*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = z
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = z
			av = *J(p.Add(a, v(u(r))+8))
			*J(p.Add(a, u(q))) = av
			aw = *J(p.Add(a, u(L)))
			*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = aw
			ax = *J(p.Add(a, u(N)))
			*J(p.Add(a, base.MemoryEA(m, v(u(q+ab)), 0, 8))) = ax
			e = l0 + 5992 + h*52
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 0
			aj = m.G0
			f = aj - 48
			O = 8
			P = f + O
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = g
			Q = 16
			R = f + Q
			*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = g
			S = 24
			T = f + S
			*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = g
			U = 32
			V = f + U
			*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = g
			W = 40
			X = f + W
			*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = g
			ay = *J(p.Add(a, u(f)))
			*J(p.Add(a, u(e))) = ay
			az = *J(p.Add(a, u(P)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 8))) = az
			aA = *J(p.Add(a, u(R)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+Q)), 0, 8))) = aA
			aB = *J(p.Add(a, u(T)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+S)), 0, 8))) = aB
			aC = *J(p.Add(a, u(V)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+U)), 0, 8))) = aC
			aD = *J(p.Add(a, u(X)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8))) = aD
			h = h + 1
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[6]))), 0, 4))) = 0
	ae = m.G0
	l = ae - 32
	E = l + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = x
	F = l + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = x
	ap = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[7]))), 0, 8))) = ap
	aq = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[8]))), 0, 8))) = aq
	ar = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[9]))), 0, 8))) = ar
	af = Fn20537(m, l0+1984, 10213196)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		ak = i(m.ExcTag)
		aE = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = ad
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1988, 4)))
		if -1 < al {
		} else {
			am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1992, 4)))
			Fn9058(m, am)
			a = m.M
		}
		w = 1984
		for {
			Y = l0 + w
			an = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-244)), 0, 4)))
			if -1 < an {
			} else {
				ao = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-240)), 0, 4)))
				Fn9058(m, ao)
				a = m.M
			}
			Z = w + -248
			if Z != 0 {
				w = Z
				continue
			}
			break
			break
		}
		{
			m.ExcTag = u(ak)
			m.ExcVals[0] = v(aE)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn22960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, c, ag, ah, ai, r, L, aj, g, l, s, N, O, P, Q, R i
	var ak, S, al, h, am, an, t, n, T, w, ao, U, ap, V, W, aq i
	var d, ar, as, x, X, o, at, Y, e, Z, y, au, av, aw, aa, f i
	var ax, z, A, ay, az, C, ab, q, ac, D, ad, E, aA, F, G, aB i
	var H, K, aC, aD, aE, aF, aG, aH, aI, aJ i
	var ae, aK j
	_, _, _ = aD, aG, aI
	af = m.G0
	c = af - 144
	m.G0 = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if ag == 0 {
		goto c
	}
	ah = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = ah
	ai = m.G0
	r = ai - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = c + 32
	L = c + 130
	aj = *I(p.Add(a, v(u(r))+12))
	g = c + 64
	l = 1015269
	s = aj
d:
	if g != L {
		goto i
	}
	R = L
j:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ak)
	S = *I(p.Add(a, v(u(l0))+132))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if al != 0 {
		goto k
	}
	h = 11070
l:
	if l1 == 0 {
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 52, 4)))
	t = 0
	n = -40
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[10]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[11]))), 0, 4)))
	if h < w {
		goto e
	}
	if T+w <= h {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	U = 2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+(h-w)<<(uint(U)%32)+t<<(uint(U)%32))), 0, 4)))
	W = ap
o:
	*I(p.Add(a, v(u(c))+20)) = S
	*I(p.Add(a, v(u(c))+16)) = c + 64
	Fn25222(m, l1, 1, 1287, W, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	return
p:
	R = g
	goto j
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(N)
	if N != 0 {
		O = 1
		g = g + O
		l = l + O
		goto d
	}
	P = s + 4
	*I(p.Add(a, v(u(r))+12)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Q != 0 {
		l = Q
		s = P
		goto d
	}
	goto p
k:
	h = 10918
	goto l
m:
	d = Fn9626(m, c+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = 0
	X = Fn64572(m, as, 65536, x, x)
	a = m.M
	if X == x {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 2
q:
	ae = base.I64_extend_i32_u(h)
	o = 0
	at = *I(p.Add(a, u(d)))
	Y = Fn64572(m, at, 2, o, o)
	a = m.M
	if Y == o {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = ae
r:
	e = o
s:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 1))))
	if Z == 47 {
		goto f
	}
	if Z == 92 {
		goto f
	}
	e = e + -1
	goto s
t:
	W = 433701
	goto o
e:
	V = n + 4
	if V != 0 {
		t = T + t
		n = V
		goto n
	}
	goto t
a:
	return
f:
	y = 0
	if e != -5 {
		f = y
		goto b
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 1))))
	if au != 112 {
		f = y
		goto b
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 1))))
	if av != 108 {
		f = y
		goto b
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 1))))
	if aw == 95 {
		goto u
	}
	aa = 0
v:
	f = aa
b:
	if f == 0 {
		goto g
	}
	ax = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, ax, 512, z, z)
	a = m.M
	if A == z {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = f
	ay = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = ay
g:
	az = *I(p.Add(a, u(d)))
	C = 0
	ab = Fn64572(m, az, 128, C, C)
	a = m.M
	if ab == C {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 498
w:
	q = 27
x:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[16]))), 0, 1))))
	if ac == 47 {
		goto h
	}
	if ac == 92 {
		goto h
	}
	D = -1
	ad = q + D
	if ad != D {
		q = ad
		goto x
	}
	E = D
y:
	aA = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, aA, 64, F, F)
	a = m.M
	if G == F {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 26 - E
	*I(p.Add(a, u(G))) = E + 509584
z:
	aB = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, aB, 256, H, H)
	a = m.M
	if K == H {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 21
	*I(p.Add(a, u(K))) = 350297
A:
	aC = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(c))+4)) = aC
	*I(p.Add(a, u(c))) = c + 64
	aD = Fn9627(m, d, ae, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto B
	}
	aI = Fn9629(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
u:
	aa = 305676
	goto v
B:
	aF = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn9629(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
h:
	E = q
	goto y
}
func Fn22999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, e, C, D, E, q, F, G, H, J, K, L, r, N, O i
	var P, s, f, t, d, Q, R, T, U, V, W, X, Y, w, Z, aa i
	var ab, x, ac, y, ad, h, ae, af, ag, k, g, ah, l, ai, aj, ak i
	var al, n, am, z, an, ao, ap, o, aq, ar, as, at, c i
	var au, av j
	A = m.G0
	b = A - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10274128
	*I(p.Add(a, v(u(b))+24)) = 13556
	*I(p.Add(a, v(u(b))+16)) = l0
	e = 0
	Fn12352(m, b+4, l0+24, l1, b+16, e, e, e, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	J = i(*B(p.Add(a, v(u(b))+5)))
	K = i(*B(p.Add(a, v(u(b))+4)))
	L = *I(p.Add(a, v(u(b))+28))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if r == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(b))+16))
	m.T0[r].(func(*base.Module, i))(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
e:
	s = 1
	if (J^s|K)&s != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t&-2 != 2 {
		y = t
		goto g
	}
	d = Fn9646(m, b+4, 9359917)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 825, 1))))
	if R&128 != 0 {
		w = 0
		goto h
	}
	Fn15659(m, b+2, f, 859149, 22)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	Y = i(*B(p.Add(a, v(u(b))+2)))
	w = Y ^ 1
h:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	x = 1
	if w&x != 0 {
		c = x
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+8))
	y = ac
g:
	if y != 4 {
		goto k
	}
	Fn15659(m, b+4, f, 858949, 26)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = 1
	ae = i(*B(p.Add(a, v(u(b))+4)))
	if ae != h {
		c = h
		goto b
	}
	Fn15659(m, b+2, f, 859149, 22)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(b))+2)))
	if ag == 0 {
		c = h
		goto b
	}
k:
	k = 0
	g = *I(p.Add(a, v(u(l0))+4))
	if g == k {
		c = k
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 103, 1))))
	if ah != 0 {
		c = k
		goto b
	}
	l = l0 + 4
	ai = *I(p.Add(a, u(g)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 44, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, g, l1, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 98, 1))))
	if am != 243 {
		o = n
		goto l
	}
	z = 0
	an = Fn9863(m, n, l1, 15, z, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = -1
		goto b
	}
	ap = *I(p.Add(a, u(l)))
	o = ap
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 544, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, o, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = 0 - as
b:
	m.G0 = b + 32
	return c
d:
	D = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if q == 0 {
		goto m
	}
	F = *I(p.Add(a, v(u(b))+16))
	m.T0[q].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
a:
	return 0
n:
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
f:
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
c:
	c = -1
	goto b
i:
	U = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < V {
		goto o
	}
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
}
func Fn23267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, c, s, o, N, O, t, P, w, f, Q, x, R, S i
	var T, V, q, W, X, Y, Z, y, aa, z, ab, ac, g, ad, ae, af i
	var ag, ah, ai, aj, ak, al, am, d, an, ao, ap, h, aq, A, ar, as i
	var at, au, av, aw, ax, ay, l, az, C, aA, aB, aC, D, aD, n, aE i
	var E, aF, aG, aH, aI, aJ, e i
	var r, F, G, aK, aL, aM, aN, H j
	_, _, _, _, _, _, _, _ = N, ag, as, at, aB, aC, aG, aH
	K = m.G0
	b = K - 32
	m.G0 = b
	L = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L+544)), 0, 4)))
	if c == 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	N = 2200
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	t = O & -4
	P = t | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(P))
	w = 1024
	if u(o) < u(w) {
		goto h
	}
	f = w
i:
	if s == 0 {
		goto c
	}
	if o == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c+2212, s, f)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3236, 4))) = f
	Q = t + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(Q))
g:
	x = 1
	base.AtomicStore32_8(m, l1, i(1060), x)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1032, 8)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	T = Fn26109(m, l1, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 0 {
		e = x
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	if F&1024 == 0 {
		goto f
	}
	if F&262144 == 0 {
		g = 0
		goto d
	}
	q = 0
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18379848), 4)))))
	if W == 1 {
		g = q
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	if X != 2 {
		goto f
	}
	Y = *I(p.Add(a, v(u(l0))+36))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	y = 2
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z<<(uint(y)%32))), 17905329, 1))))
	if aa&y != 0 {
		g = q
		goto d
	}
f:
	G = *J(p.Add(a, v(u(l0))+104))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = G
	*J(p.Add(a, v(u(b))+8)) = G
	z = 1
	ab = Fn23268(m, l1, l0, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = z
		goto b
	}
	g = z
d:
	ad = i(*B(p.Add(a, v(u(l1))+1441)))
	if ad&4 != 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(l1))+1032))
	af = *I(p.Add(a, v(u(l1))+1036))
	ag = Fn16040(m, 17823484, l1, 3, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	ai = Fn23263(m, l0, l1, l2, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 72, 4)))
	if al != 2 {
		goto k
	}
	am = m.G0
	d = am - 16
	m.G0 = d
l:
	an = Fn9091(m, d, 0)
	a = m.M
	if an != 0 {
		goto l
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	aM = *J(p.Add(a, v(u(l1))+1376))
	aN = *J(p.Add(a, v(u(l1))+v(k[17])))
	if v(aK*1000000+aL) <= v(aM+aN) {
		goto m
	}
	ao = *I(p.Add(a, v(u(l1))+v(k[18])))
	*I(p.Add(a, v(u(l1))+v(k[18]))) = ao | 2048
m:
	m.G0 = d + 16
	Fn24166(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	if ai == 0 {
		goto n
	}
	h = l1 + 3156
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aq&15 != 0 {
		goto o
	}
	A = 0
	ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(A), base.Ui32(i(10))))
	if ar == A {
		goto p
	}
o:
	as = Fn9547(m, h, 0)
	a = m.M
p:
	*J(p.Add(a, v(u(l1))+1032)) = r
	at = Fn9550(m, h)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[19]))) = 0
	e = 1
b:
	m.G0 = b + 32
	return e
h:
	f = o
	goto i
a:
	return 0
n:
	au = Fn16050(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto e
	}
	if g != 0 {
		goto q
	}
	H = *J(p.Add(a, v(u(l0))+104))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = H
	*J(p.Add(a, u(b))) = H
	aw = Fn23268(m, l1, l0, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn16053(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = l1 + 3156
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if az&15 != 0 {
		goto r
	}
	C = 0
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if aA == C {
		goto s
	}
r:
	aB = Fn9547(m, l, 0)
	a = m.M
s:
	*J(p.Add(a, v(u(l1))+1032)) = r
	aC = Fn9550(m, l)
	a = m.M
	D = 0
	*I(p.Add(a, v(u(l1))+v(k[19]))) = D
	if aw != D {
		e = 1
		goto b
	}
t:
	aI = *I(p.Add(a, v(u(l1))+v(k[20])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 72, 4)))
	e = base.B2i32(aJ == 3)
	goto b
e:
	n = l1 + 3156
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aE&15 != 0 {
		goto u
	}
	E = 0
	aF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if aF == E {
		goto v
	}
u:
	aG = Fn9547(m, n, 0)
	a = m.M
v:
	*J(p.Add(a, v(u(l1))+1032)) = r
	aH = Fn9550(m, n)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[19]))) = 0
	goto t
q:
	Fn16053(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24088(m *base.Module, l0 int32) {
	a := m.M
	var ax, f, ay, az, O, aA, aB, g, aC, aD, P, Q, R, z, S, aE i
	var T, aF, aG, U, W, A, aH, aI, X, Y, Z, aa, aJ, aK, aL, ab i
	var ac, ad, aM, aN, aO, h, c, l, aP, aQ, aR, n, o, aS, aT, aU i
	var q, C, r, aV, aW, aX, s, aY, ae, aZ, af, ag, a0, a1, E, ah i
	var a2, a3, a4, a5, ai, a6, t, w, x, F, aj, a7, G, H, ak, y i
	var K, al, am, an, L, a8, ao, ap i
	var e, a9, ba, aq, N, bb, bc, ar, bd, as, at, au, av, aw, be, bf j
	var bg, bh j
	var bi d
	_, _, _, _ = aE, aF, aI, a4
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6532, 1))))
	Fn26362(m, l0, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, v(u(l0))+v(k[21]))) = e
	O = 0
	*B(p.Add(a, v(u(l0))+v(k[22]))) = b(O)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[23]))), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[24]))), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 1))) = b(O)
	*J(p.Add(a, v(u(l0))+v(k[26]))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[27]))), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[28]))), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[29]))), 0, 8))) = e
	aA = *I(p.Add(a, v(u(l0))+v(k[30])))
	*I(p.Add(a, v(u(l0))+1712)) = aA
	aB = m.G0
	g = aB - 16
	m.G0 = g
g:
	aC = Fn9091(m, g, 0)
	a = m.M
	if aC != 0 {
		goto g
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	ba = *J(p.Add(a, u(g)))
	aq = 0
	*J(p.Add(a, v(u(l0))+v(k[31]))) = aq
	N = a9 + ba*1000000
	*J(p.Add(a, v(u(l0))+v(k[17]))) = N
	bb = *J(p.Add(a, v(u(l0))+v(k[28])))
	bc = *J(p.Add(a, v(u(l0))+v(k[29])))
	if bb|bc == aq {
		goto h
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[28]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[26]))), 0, 8))) = ar
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[29]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[27]))), 0, 8))) = bd
	av = ar
i:
	aD = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aD+544)), 0, 4)))
	if P == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 2192, 8))) = av
j:
	m.G0 = g + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[32]))), 32, 4)))
	if Q == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	if R == 0 {
		goto e
	}
	z = R
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	Fn9018(m, z, 32)
	a = m.M
	if S != 0 {
		z = S
		goto k
	}
e:
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[33]))), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[34]))), 0, 8))) = aw
	aE = 0
	T = 17696844
	aF = Fn9546(m, T)
	a = m.M
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17697776, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17697780, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17697784, 4)))
	A = base.I32_rem_u_s(aG*3+U, W)
	*I(p.Add(a, k[35])) = A
	aH = base.I32_rem_u_s(U+A+33, W)
	*I(p.Add(a, k[36])) = aH
	bi = *D(p.Add(a, base.MemoryEA(m, 0, 17697792, 8)))
	aI = Fn9550(m, T)
	a = m.M
	X = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(A), bi), d(4.294967295e+09)))
	be = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(0), i(14770832), 8)))))
	bf = *J(p.Add(a, v(u(l0))+1432))
	if bf&1048576 == 0 {
		goto l
	}
	Y = 514
m:
	*I(p.Add(a, v(u(l0))+v(k[18]))) = Y
	Z = *I(p.Add(a, v(u(l0))+v(k[37])))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+36)), 0, 4))) = 0
	*J(p.Add(a, v(u(l0))+1328)) = 4742290407612743680
	aa = 1073741823
	*I(p.Add(a, v(u(l0))+1320)) = aa
	*J(p.Add(a, v(u(l0))+v(k[38]))) = 0
	aJ = base.I32_rem_u_s(X+(l0+1312), aa)
	*I(p.Add(a, v(u(l0))+1312)) = aJ
	aK = *I(p.Add(a, v(u(l0))+1688))
	*I(p.Add(a, v(u(l0))+v(k[39]))) = aK
	aL = i(*B(p.Add(a, v(u(l0))+1716)))
	*B(p.Add(a, v(u(l0))+v(k[40]))) = b(aL)
	ab = i(*B(p.Add(a, v(u(l0))+1717)))
	if ab != 0 {
		goto n
	}
	ac = 8
o:
	*I(p.Add(a, v(u(l0))+v(k[41]))) = ac
	if ab != 0 {
		goto p
	}
	ad = 11
q:
	*I(p.Add(a, v(u(l0))+v(k[42]))) = ad
	aM = base.I32_rem_u_s(X+base.I32_wrap_i64(be), i(1073741823))
	*I(p.Add(a, v(u(l0))+1316)) = aM
	aN = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4))) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17820804, 4)))
	*I(p.Add(a, v(u(l0))+v(k[43]))) = aO
	h = 1
	c = *I(p.Add(a, v(u(l0))+1736))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if c == l {
		n = h
		goto b
	}
	if l == 0 {
		n = 1
		goto b
	}
	if l == 15060140 {
		n = 1
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aR = Fn9471(m, aP, aQ)
	a = m.M
	n = base.B2i32(c == 15060140) | base.B2i32(aR == 0)
b:
	*B(p.Add(a, v(u(l0))+v(k[44]))) = b(n)
	o = *I(p.Add(a, v(u(l0))+1752))
	if c == o {
		q = h
		goto c
	}
	if o == 0 {
		q = h
		goto c
	}
	if o == 15060140 {
		q = h
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aU = Fn9471(m, aS, aT)
	a = m.M
	q = base.B2i32(c == 15060140) | base.B2i32(aU == 0)
c:
	*B(p.Add(a, v(u(l0))+v(k[45]))) = b(q)
	C = 1
	r = *I(p.Add(a, v(u(l0))+1732))
	if c == r {
		s = C
		goto d
	}
	if r == 0 {
		s = C
		goto d
	}
	if r == 15060140 {
		s = C
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aX = Fn9471(m, aV, aW)
	a = m.M
	s = base.B2i32(c == 15060140) | base.B2i32(aX == 0)
d:
	*B(p.Add(a, v(u(l0))+v(k[46]))) = b(s)
	aY = *I(p.Add(a, v(u(l0))+v(k[47])))
	if aY != 0 {
		goto r
	}
	ae = 2
	aZ = *I(p.Add(a, v(u(l0))+1640))
	if aZ == ae {
		goto s
	}
	af = 1
t:
	*I(p.Add(a, v(u(l0))+v(k[48]))) = af
r:
	*I(p.Add(a, v(u(l0))+v(k[49]))) = 0
	base.MemoryFill(m, l0+2024, i(0), i(1056))
	*I(p.Add(a, v(u(l0))+v(k[50]))) = 0
	bg = *J(p.Add(a, v(u(l0))+1440))
	bh = j(*B(p.Add(a, v(u(l0))+1680)))
	*J(p.Add(a, v(u(l0))+1440)) = bg&-262145 | bh<<18
	ag = 9012
	a0 = *I(p.Add(a, v(u(l0))+1736))
	Fn22896(m, l0+ag, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	E = ag
u:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i) i)(m, ah, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ai = E + 4
	if ai != 9036 {
		E = ai
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6552, 8))) = 0
	*I(p.Add(a, v(u(l0))+v(k[51]))) = 0
	Fn65744(m, l0+6560)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*I(p.Add(a, v(u(f))+8)) = l0 + 6588
	t = f + 8
	w = 6
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if F != 0 {
		goto v
	}
	y = w
	K = x
w:
	al = i(u(y) >> 5)
	if u(y) < 32 {
		goto f
	}
	am = al << 2
	if am == 0 {
		goto f
	}
	base.MemoryFill(m, K, i(0), am)
f:
	an = y & 31
	if an == 0 {
		goto x
	}
	L = K + al<<2
	*I(p.Add(a, u(t))) = L
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ao = -1
	*I(p.Add(a, u(L))) = a8 & (i(u(ao)>>(uint(32-an)%32)) ^ ao)
x:
	ap = 0
	*B(p.Add(a, v(u(l0))+v(k[52]))) = b(ap)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6888, 4))) = ap
	m.G0 = f + 16
	return
a:
	return
h:
	as = 1000000
	at = base.I64_div_u_s(N, as)
	au = base.I64_extend32_s(at)
	*J(p.Add(a, v(u(l0))+v(k[26]))) = au
	*J(p.Add(a, v(u(l0))+v(k[27]))) = N - at*as
	av = au
	goto i
l:
	Y = 2
	goto m
n:
	ac = 10
	goto o
p:
	ad = 10
	goto q
s:
	af = ae
	goto t
v:
	aj = x + 4
	*I(p.Add(a, u(t))) = aj
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	G = 32 - F
	if u(w) < u(G) {
		goto y
	}
	H = G
z:
	ak = -1
	*I(p.Add(a, u(x))) = a7 & (i(base.Ui32(i(-1))>>(uint(G-H)%32))&(ak<<(uint(F)%32)) ^ ak)
	y = w - H
	K = aj
	goto w
y:
	H = w
	goto z
}
func Fn25269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, e, F, G, g, f, H, h, K, L, N, k, O, w, P, x i
	var Q, R, l, S, n, T, U, V, c, W, o, X, Y, y, q, Z i
	var aa, z, ab, ac, ad, ae, af, A i
	var ag, r, s, t, C, ah j
	var ai, aj, ak, al d
	E = m.G0
	e = E - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*J(p.Add(a, v(u(e))+4)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	G = *I(p.Add(a, u(l3)))
	g = G
b:
	if g != F {
		goto c
	}
	f = Fn25245(m, l1, e+4, l0, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+4))
	if h == 0 {
		goto d
	}
	*I(p.Add(a, v(u(e))+8)) = h
	K = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, h, K-h)
	a = m.M
d:
	if l2 != 0 {
		goto e
	}
	A = f
f:
	m.G0 = e + 16
	return A
g:
	g = g + 8
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	x = *I(p.Add(a, v(u(w))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 160, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, v(u(l))+4))
	if u(S-n) < 136 {
		goto h
	}
	*I(p.Add(a, v(u(l))+4)) = n + 136
	c = n
i:
	if c != 0 {
		goto j
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	q = W & -3
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = R
	*I(p.Add(a, v(u(c))+104)) = Q + P*112
	*I(p.Add(a, v(u(c))+100)) = x
	*I(p.Add(a, v(u(c))+96)) = f
	Z = 41
	*B(p.Add(a, u(c))) = b(Z)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	z = 2
	ab = aa&z | q
	*B(p.Add(a, v(u(c))+2)) = b(ab)
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = ai
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*D(p.Add(a, v(u(c))+64)) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = al
	ah = *J(p.Add(a, v(u(f))+40))
	*J(p.Add(a, v(u(c))+40)) = ah
	ac = i(*B(p.Add(a, v(u(f))+1)))
	*B(p.Add(a, v(u(c))+1)) = b(ac)
	ad = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(c))+4)) = ad
	ae = i(*B(p.Add(a, v(u(f))+2)))
	af = ae&z | q
	*B(p.Add(a, v(u(c))+2)) = b(af)
	A = c
	goto f
a:
	N = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if k == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = k
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9018(m, k, O-k)
	a = m.M
l:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
m:
	return 0
c:
	Fn25253(m, e+4, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	T = Fn52150(m, l, 136)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = T
		goto i
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(o)
	r = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = r
	*I(p.Add(a, v(u(c))+112)) = o
	s = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = s
	t = 0
	*J(p.Add(a, v(u(c))+80)) = t
	*J(p.Add(a, v(u(c))+72)) = s
	*J(p.Add(a, v(u(c))+64)) = s
	C = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = C
	*I(p.Add(a, v(u(c))+48)) = o
	*J(p.Add(a, v(u(c))+40)) = t
	*J(p.Add(a, v(u(c))+32)) = r
	*J(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = C
	*J(p.Add(a, v(u(c))+4)) = t
	X = 255
	*B(p.Add(a, v(u(c))+3)) = b(X)
	Y = i(*B(p.Add(a, v(u(c))+2)))
	y = Y & -4
	*B(p.Add(a, v(u(c))+2)) = b(y)
	q = y
	goto k
}
func Fn25885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, E, F, G, H, K, L, N, O, P, l, n, e, o, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, q, r, aj, f, s, t, g, w, ak, al, am, an, ao, x i
	var h, k, y, ap, aq, ar, as, z, at, au, A, av, aw, ax, ay, az i
	var aA, aB, d i
	var C, aC, aD, aE j
	D = m.G0
	c = D - 64
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 12 {
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 672, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 14 {
		goto c
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	n = l0 + 164
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = base.B2i32(e != l)
	if e == l {
		d = o
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = C
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*J(p.Add(a, u(c))) = C
	R = Fn25885(m, Q, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		n = e
		goto f
	}
	d = o
b:
	m.G0 = c + 64
	return d
c:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 2 {
		goto d
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 672, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 19 {
		goto d
	}
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 188, 4)))
	aC = m.T0[ac].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if aC != 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(af)
	ag = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l0
	ah = Fn13924(m, ag, c+52)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		d = ah
		goto b
	}
a:
	return 0
e:
	d = 0
	goto b
d:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(au)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 2305843009213693951
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = c + 43
	A = 0
	*I(p.Add(a, v(u(c))+56)) = A
	*I(p.Add(a, v(u(c))+52)) = 14888
	*I(p.Add(a, v(u(c))+48)) = A
	*I(p.Add(a, v(u(c))+44)) = 14889
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 308, 4)))
	aD = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+8)) = aD
	aE = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+16)) = aE
	ax = m.T0[aw].(func(*base.Module, i, i, i, i, i) i)(m, l0, c+16, c+60, c+8, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, u(l1)))
	aA = Fn25243(m, ax, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
g:
	q = l0 + 164
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if s == 0 {
		goto h
	}
	t = q
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = base.B2i32(g != f)
	if g == f {
		d = w
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	al = Fn25916(m, ak, s, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = al
	an = Fn13924(m, r, c+52)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		t = g
		goto i
	}
	d = w
	goto b
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if x == f {
		goto e
	}
	h = x
	k = 0
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto k
	}
	ap = Fn25916(m, k, y, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = ap
	ar = Fn13924(m, r, c+52)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		d = 1
		goto b
	}
k:
	z = *I(p.Add(a, u(h)))
	if z == f {
		goto e
	}
	h = z
	k = y
	goto j
}
func Fn26114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, V, e, W, X, Y, Z, aa, ab, ac, f, y, ad, n, ae, af i
	var ag, c, z, ah, o, A, ai, aj, C, q, ak, al, am, an, D, ao i
	var ap, E, aq, ar, r, as, at, au, av, aw, ax, F, G, l, K, L i
	var ay, az, N, s, O, aA, aB, g, aC, aD, P, aE, aF, t, aG, w i
	var Q, aH, aI, aJ, aK, aL, aM, aN, d i
	var aO, R, S, T j
	_ = aA
	x = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	if l2 == x {
		f = x
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA32(m, u(W), 0, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, l2, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa), 8, 12)))
	m.T0[ab].(func(*base.Module, i, i))(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = Y
f:
	y = 0
	*I(p.Add(a, base.MemoryEA32(m, u(l1), 156, 160))) = y
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 6384, 6388))) = l1
	*I(p.Add(a, v(u(l1))+124)) = y
	ad = i(*B(p.Add(a, u(l1))))
	if ad != 1 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+v(k[53])))
	if n == 0 {
		goto b
	}
	ae = i(*B(p.Add(a, v(u(l1))+1)))
	if ae != 1 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+124)) = n
	af = *I(p.Add(a, v(u(l0))+1736))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(af), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(n), 44, 48))) = ag
b:
	c = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8964, 8968)))
	z = *I(p.Add(a, v(u(l0))+12))
	ah = 1
	*B(p.Add(a, base.MemoryEA32(m, u(z), 28, 29))) = b(ah)
	aO = *J(p.Add(a, v(u(l0))+1568))
	*U(p.Add(a, v(u(z))+20)) = u(aO)
	o = 0
	*H(p.Add(a, base.MemoryEA32(m, u(e), 12, 14))) = h(o)
	*I(p.Add(a, v(u(e))+4)) = 10807968
	*I(p.Add(a, v(u(e))+8)) = o
	d = l0 + i(k[54])
	A = *I(p.Add(a, v(u(l0))+v(k[55])))
	if A == o {
		goto g
	}
	*I(p.Add(a, v(u(e))+8)) = A
g:
	*I(p.Add(a, v(u(l0))+v(k[20]))) = l0 + 7648
	*I(p.Add(a, v(u(l0))+v(k[54]))) = c
	*I(p.Add(a, v(u(l0))+v(k[55]))) = e + 4
	ai = Fn24171(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+12))
	q = 0
	*B(p.Add(a, base.MemoryEA32(m, u(C), 28, 29))) = b(q)
	*I(p.Add(a, v(u(C))+20)) = q
	ak = *I(p.Add(a, v(u(l0))+v(k[55])))
	al = *I(p.Add(a, base.MemoryEA32(m, u(ak), 4, 8)))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = al
	am = *I(p.Add(a, v(u(l0))+v(k[56])))
	if am == q {
		goto h
	}
	an = *I(p.Add(a, v(u(l0))+1024))
	D = *I(p.Add(a, base.MemoryEA32(m, u(an), 4, 8)))
	if D == 78 {
		goto d
	}
	if D == 133 {
		goto d
	}
	ao = *I(p.Add(a, v(u(l0))+1024))
	ap = *I(p.Add(a, base.MemoryEA32(m, u(ao), 1096, 1100)))
	if ap != 2 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA32(m, u(c), 640, 644)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 648, 652))) = E
	aq = *I(p.Add(a, v(u(c))+632))
	ar = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 652, 656))) = E + aq + ar
i:
	r = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 64, 68))) = r
	*I(p.Add(a, v(u(c))+44)) = r
	*I(p.Add(a, v(u(c))+52)) = r
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	R = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+636), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA32(m, u(c), 628, 636))) = R
	*I(p.Add(a, base.MemoryEA32(m, u(c), 644, 648))) = 1
d:
	as = *I(p.Add(a, v(u(l0))+v(k[57])))
	if as != 3 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA32(m, u(c), 72, 76)))
	if at == 3 {
		goto c
	}
	au = *I(p.Add(a, v(u(l0))+v(k[58])))
	av = *I(p.Add(a, v(u(c))+72))
	if av == 4 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 600, 604))) = au
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[59]))), 0, 4)))
	*I(p.Add(a, v(u(c))+592)) = aw
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[60]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(c+596), 0, 1))) = b(ax)
	F = 0
	*B(p.Add(a, v(u(c))+597)) = b(F)
	G = c + 76
	l = F
j:
	K = G + l
	if l == 511 {
		goto k
	}
	L = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+7724+l), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(K), 0, 1))) = b(L)
	if L != 0 {
		l = l + 1
		goto j
	}
l:
	az = Fn9478(m, G)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = 3
	*I(p.Add(a, v(u(c))+588)) = az
c:
	N = *I(p.Add(a, v(u(l0))+v(k[61])))
	if N == 0 {
		goto m
	}
	s = N
n:
	O = *I(p.Add(a, base.MemoryEA32(m, u(s), 236, 240)))
	aA = Fn25215(m, c, l0, s)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if O != 0 {
		s = O
		goto n
	}
m:
	g = 0
	*I(p.Add(a, v(u(l0))+v(k[58]))) = g
	*I(p.Add(a, v(u(l0))+v(k[62]))) = g
	*B(p.Add(a, v(u(l0))+v(k[63]))) = b(g)
	*H(p.Add(a, v(u(l0))+v(k[64]))) = h(g)
	S = 0
	*J(p.Add(a, v(u(l0))+v(k[65]))) = S
	*I(p.Add(a, v(u(l0))+v(k[57]))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[66]))), 0, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[67]))), 0, 4))) = g
	aC = *I(p.Add(a, v(u(l0))+1024))
	aD = *I(p.Add(a, base.MemoryEA32(m, u(aC), 1096, 1100)))
	if aD != 2 {
		goto o
	}
	P = *I(p.Add(a, base.MemoryEA32(m, u(d), 640, 644)))
	*I(p.Add(a, base.MemoryEA32(m, u(d), 648, 652))) = P
	aE = *I(p.Add(a, v(u(d))+632))
	aF = *I(p.Add(a, v(u(d))+636))
	*I(p.Add(a, base.MemoryEA32(m, u(d), 652, 656))) = P + aE + aF
o:
	t = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 64, 68))) = t
	*I(p.Add(a, v(u(d))+44)) = t
	*I(p.Add(a, v(u(d))+52)) = t
	*I(p.Add(a, v(u(d))+56)) = 14814388
	*I(p.Add(a, v(u(d))+48)) = l0 + 7700
	*I(p.Add(a, v(u(d))+60)) = l0 + 7704
	Fn52153(m, l0+7652)
	a = m.M
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[68]))), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA32(m, u(d), 628, 636))) = T
	*I(p.Add(a, base.MemoryEA32(m, u(d), 644, 648))) = 1
	aG = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA32(m, u(aG), 1096, 1100))) = 3
h:
	w = 0
	*I(p.Add(a, v(u(l0))+v(k[69]))) = w
	Q = *I(p.Add(a, v(u(l0))+v(k[20])))
	aH = *I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4)))
	*I(p.Add(a, u(Q))) = w
	*I(p.Add(a, v(u(l0))+v(k[20]))) = aH
	if l2 == w {
		goto e
	}
	if f == 0 {
		goto e
	}
	aI = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(aI), 8, 12)))
	m.T0[aJ].(func(*base.Module, i, i))(m, f, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, base.MemoryEA32(m, u(aL), 4, 8)))
	m.T0[aM].(func(*base.Module, i))(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	return ai
a:
	return 0
k:
	ay = 0
	*B(p.Add(a, base.MemoryEA32(m, u(K), 0, 1))) = b(ay)
	goto l
}
func Fn26947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, e, f, D, E, F, g, h, b, k, G, H, K, l, n, o i
	var q, r, s, c, L, N, O, t, P, Q, R, w, d, x, S, T i
	var U, y, V, W, X, z, A, B i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an j
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	C = m.G0
	e = C - 128
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = Fn9471(m, f, D)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn9471(m, F, f)
	a = m.M
	if E < 0 {
		if -1 < g {
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = al
			r = 8
			s = l0 + r
			am = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			c = l1 + r
			an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			*J(p.Add(a, u(s))) = an
			*J(p.Add(a, u(l1))) = ak
			*J(p.Add(a, u(c))) = am
			L = *I(p.Add(a, u(l2)))
			N = *I(p.Add(a, u(l1)))
			O = Fn9471(m, L, N)
			a = m.M
			if -1 < O {
			} else {
				ao = *J(p.Add(a, u(l1)))
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = ap
				aq = *J(p.Add(a, u(c)))
				t = l2 + 8
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
				*J(p.Add(a, u(c))) = ar
				*J(p.Add(a, u(l2))) = ao
				*J(p.Add(a, u(t))) = aq
			}
		} else {
			ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = ah
			n = 8
			o = l0 + n
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
			q = l2 + n
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			*J(p.Add(a, u(o))) = aj
			*J(p.Add(a, u(l2))) = ag
			*J(p.Add(a, u(q))) = ai
		}
	} else {
		if -1 < g {
		} else {
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = Z
			h = 8
			b = l1 + h
			aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			k = l2 + h
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			*J(p.Add(a, u(b))) = ab
			*J(p.Add(a, u(l2))) = Y
			*J(p.Add(a, u(k))) = aa
			G = *I(p.Add(a, u(l1)))
			H = *I(p.Add(a, u(l0)))
			K = Fn9471(m, G, H)
			a = m.M
			if -1 < K {
			} else {
				ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ad = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ad
				l = l0 + 8
				ae = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				af = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(l))) = af
				*J(p.Add(a, u(l1))) = ac
				*J(p.Add(a, u(b))) = ae
			}
		}
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Q = *I(p.Add(a, u(l2)))
	R = Fn9471(m, P, Q)
	a = m.M
	if -1 < R {
	} else {
		as = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		at = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = at
		w = 8
		d = l2 + w
		au = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		x = l3 + w
		av = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, u(d))) = av
		*J(p.Add(a, u(l3))) = as
		*J(p.Add(a, u(x))) = au
		S = *I(p.Add(a, u(l2)))
		T = *I(p.Add(a, u(l1)))
		U = Fn9471(m, S, T)
		a = m.M
		if -1 < U {
		} else {
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			ax = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = ax
			y = l1 + 8
			ay = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			az = *J(p.Add(a, u(d)))
			*J(p.Add(a, u(y))) = az
			*J(p.Add(a, u(l2))) = aw
			*J(p.Add(a, u(d))) = ay
			V = *I(p.Add(a, u(l1)))
			W = *I(p.Add(a, u(l0)))
			X = Fn9471(m, V, W)
			a = m.M
			if -1 < X {
			} else {
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				aB = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aB
				z = 8
				A = l0 + z
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				B = l1 + z
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				*J(p.Add(a, u(A))) = aD
				*J(p.Add(a, u(l1))) = aA
				*J(p.Add(a, u(B))) = aC
			}
		}
	}
	m.G0 = e + 128
	return
}
func Fn29151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, c, f, G, J, g, K, L, l, d, N, O, n, o, q, r i
	var P, s, Q, t, w, R, S, T, U, x, V, W, X, Y, y, Z i
	var aa, z, A, ab, ac, ad, ae, C, af, ag, ah, ai, D, aj, ak, E i
	var e i
	var al, am j
	F = m.G0
	c = F - 64
	m.G0 = c
	f = 1
	G = Fn24184(m, l0, f, l1, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		e = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if K != 3 {
		l = 0
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	l = L
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l
	if l4 != 0 {
		goto e
	}
	d = 9359917
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	N = *I(p.Add(a, v(u(l0))+v(k[30])))
	*I(p.Add(a, v(u(c))+52)) = N
	O = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = O
	n = 0
	*I(p.Add(a, v(u(c))+40)) = n
	o = 1
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+36)) = c + 44
	if l1&o == n {
		goto g
	}
	q = 0
	*B(p.Add(a, v(u(c))+20)) = b(q)
	*I(p.Add(a, v(u(c))+16)) = 9359917
	*I(p.Add(a, v(u(c))+12)) = l0
	*I(p.Add(a, v(u(c))+8)) = q
	r = base.B2i32(u(l3) < 2)
	P = base.B2i32(l3 == 34) | (base.B2i32(l3 == 16) | (base.B2i32(l3 == 14) | base.B2i32(l3&-5 == 11) | r))
	*B(p.Add(a, v(u(c))+21)) = b(P)
	s = l3 + -11
	if 23 < u(s) {
		goto c
	}
	if i(1)<<(uint(s)%32)&8388665 == 0 {
		goto c
	}
h:
	A = *I(p.Add(a, v(u(l0))+v(k[55])))
	if A == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = A
i:
	*I(p.Add(a, v(u(l0))+v(k[55]))) = c + 4
j:
	*I(p.Add(a, v(u(c))+28)) = d
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+4)) = 10840292
	ab = Fn29150(m, l0, l2, c+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	ah = i(*B(p.Add(a, v(u(c))+20)))
	ai = i(*B(p.Add(a, v(u(c))+21)))
	if ai != 1 {
		goto l
	}
	D = *I(p.Add(a, v(u(c))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6944, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	*I(p.Add(a, v(u(D))+v(k[55]))) = ak
l:
	if ah != 0 {
		goto m
	}
	E = ab
n:
	e = E
b:
	m.G0 = c + 64
	return e
a:
	return 0
e:
	d = l4
	goto f
c:
	if r == 0 {
		goto j
	}
	goto h
g:
	Q = 256
	*H(p.Add(a, v(u(c))+20)) = h(Q)
	*I(p.Add(a, v(u(c))+16)) = 9359917
	t = 0
	*I(p.Add(a, v(u(c))+8)) = t
	*I(p.Add(a, v(u(c))+12)) = l0
	w = *I(p.Add(a, v(u(l0))+v(k[55])))
	if w == t {
		goto o
	}
	*I(p.Add(a, v(u(c))+8)) = w
o:
	*I(p.Add(a, v(u(c))+24)) = l2
	*I(p.Add(a, v(u(c))+4)) = 10840108
	*I(p.Add(a, v(u(l0))+v(k[55]))) = c + 4
	R = Fn29150(m, l0, l2, c+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto p
	}
	X = i(*B(p.Add(a, v(u(c))+20)))
	Y = i(*B(p.Add(a, v(u(c))+21)))
	if Y != 1 {
		goto q
	}
	y = *I(p.Add(a, v(u(c))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6944, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(y))+v(k[55]))) = aa
q:
	if X != 0 {
		goto r
	}
	z = R
s:
	e = z
	goto b
p:
	T = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if U != 1 {
		goto t
	}
	x = *I(p.Add(a, v(u(c))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6944, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	*I(p.Add(a, v(u(x))+v(k[55]))) = W
t:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
r:
	z = 0
	goto s
k:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if ae != 1 {
		goto u
	}
	C = *I(p.Add(a, v(u(c))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 6944, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	*I(p.Add(a, v(u(C))+v(k[55]))) = ag
u:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
m:
	E = 0
	goto n
}
func Fn29208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var S, c, e, T, A, V, h, W, X, Y, r, l, C, s, Z, D i
	var aa, E, F, ab, ac, ad, G, ae, n, af, ag, ah, t, o, H, w i
	var ai, J, aj, K, L, ak, N, x, al, am, q, an, ao, ap, aq, ar i
	var d, y, as, O, at, au, z, av, aw, ax, ay, az, aA, aB, aC, f i
	var aD, aE, aF, P, aG, aH, aI, aJ, aK, aL, aM, aN, aO, Q, R, aP i
	var aQ, g i
	var aR j
	_, _ = aN, aP
	S = m.G0
	c = S - 1184
	m.G0 = c
	e = 1
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17703604), 4)))))
	if T == e {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	if A == 0 {
		g = e
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 660, 4)))
	h = 3169
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	r = W
	l = -40
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[10]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[11]))), 0, 4)))
	if h < s {
		goto d
	}
	if C+s <= h {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	D = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(h-s)<<(uint(D)%32)+r<<(uint(D)%32))), 0, 4)))
	F = aa
i:
	m.T0[A].(func(*base.Module, i, i, i))(m, V, h, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	g = e
c:
	m.G0 = c + 1184
	return g
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(6288), 4)))))
	if ad == 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+656))
	if G == 0 {
		g = e
		goto c
	}
	ae = *I(p.Add(a, v(u(l0))+660))
	n = 3169
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	t = af
	o = -40
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[10]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[11]))), 0, 4)))
	if n < w {
		goto e
	}
	if H+w <= n {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	J = 2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+(n-w)<<(uint(J)%32)+t<<(uint(J)%32))), 0, 4)))
	L = aj
l:
	m.T0[G].(func(*base.Module, i, i, i))(m, ae, n, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	g = e
	goto c
m:
	F = 433701
	goto i
d:
	E = l + 4
	if E != 0 {
		r = C + r
		l = E
		goto h
	}
	goto m
b:
	return 0
j:
	N = 1
	x = Fn29180(m, c+1168, l0, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 13, 1))))
	if am != 0 {
		R = N
		goto n
	}
	q = *I(p.Add(a, v(u(l0))+780))
	if l3 == 0 {
		d = q
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1740, 4)))
	if an == l3 {
		d = q
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ap = Fn25075(m, q, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		Q = N
		goto o
	}
	ar = *I(p.Add(a, v(u(l0))+780))
	d = ar
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1068, 4))) = l6
	*I(p.Add(a, v(u(c))+1060)) = 10840500
	base.MemoryCopy(m, c+1072, l4, i(80))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 1))) = b(y)
	*I(p.Add(a, v(u(c))+1160)) = l5
	*B(p.Add(a, v(u(c))+1156)) = b(y)
	*I(p.Add(a, v(u(c))+1152)) = y
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4288, 4)))
	O = c + 1060
	*I(p.Add(a, v(u(d))+v(k[70]))) = O
	*I(p.Add(a, v(u(c))+1064)) = as
	at = Fn29254(m, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.AtomicStore32_8(m, d, i(3296), at)
	z = *I(p.Add(a, v(u(d))+v(k[70])))
	if z == 0 {
		goto p
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 108, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(3300), 4))), u(ax))
p:
	az = *I(p.Add(a, v(u(l0))+780))
	Fn29139(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l1 == 3 {
		goto q
	}
	aB = *I(p.Add(a, v(u(l0))+780))
	Fn26107(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
q:
	f = *I(p.Add(a, v(u(l0))+780))
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 3080, 4))) = aD
	aE = i(*B(p.Add(a, base.MemoryEA(m, 0, 17710416, 1))))
	if aE != 1 {
		goto r
	}
	base.MemoryCopy(m, c, f+2024, i(1056))
	*I(p.Add(a, v(u(f))+3080)) = c
r:
	aF = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aF+544)), 0, 4)))
	if P == 0 {
		goto s
	}
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3240, 1))) = b(aG)
s:
	aH = *I(p.Add(a, v(u(l0))+772))
	if aH == 5 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6164, 4))) = 0
t:
	aI = Fn26106(m, f, l2, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+780))
	Fn24177(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Q = aI
o:
	R = Q
n:
	aP = Fn29184(m, x)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	g = R
	goto c
u:
	L = 433701
	goto l
e:
	K = o + 4
	if K != 0 {
		t = H + t
		o = K
		goto k
	}
	goto u
a:
	aM = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = Fn29184(m, x)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
}
func Fn29543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, aq, b, E, ar, as, at, F, au, c, av, aw, w, G, ax, ay i
	var az, H, aA, aB, J, aC, aD, x, K, d, L, N, g, h, t, aE i
	var e, O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, P, aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, S, be, T, j, U, V, k, l i
	var bf, f, W, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, X, bx, Y, Z, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, aa, bP, ab, bQ, ac, n, ad i
	var o, ae, bR, af, ag, bS, q, bT, A, bU, y, bV, bW, bX, ah, ai i
	var bY, aj, bZ, b0, b1, b2, r, b3, ak, b4, b5, b6, b7, b8, C, b9 i
	var z, ca, cb, cc, al, am, cd, an, ce, cf, cg, ch, s, ao, ci, cj i
	var ck, cl, cm, cn, ap, co i
	D = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 1))))
	if ar != 1 {
		F = D
		goto o
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, v(u(E))+56))
	F = base.B2i32(as == at)
o:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	c = F & au
	av = Fn29563(m, l0)
	a = m.M
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	w = base.B2i32(av == 2) & aw
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 1))))
	if ax != 1 {
		H = D
		goto p
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	az = *I(p.Add(a, v(u(G))+56))
	H = base.B2i32(ay == az)
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	aB = Fn29563(m, l1)
	a = m.M
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aC = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aC
	aD = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = aD
	x = base.B2i32(aB == 2) & J
	K = w | x
	d = H & aA
	if (c|d)&1 != 0 {
		goto q
	}
	if K&1 == 0 {
		goto f
	}
q:
	L = i(*B(p.Add(a, v(u(l2))+10)))
	N = J & 1
	g = b + 12
	h = b + 8
	t = 0
	aE = m.G0
	e = aE - 16
	m.G0 = e
	if d != 0 {
		j = t
		goto c
	}
	if x != 0 {
		j = t
		goto c
	}
	if c == 0 {
		goto r
	}
	if L == 0 {
		goto s
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = O
b:
	j = 1
c:
	m.G0 = e + 16
	if j != 0 {
		goto t
	}
	U = i(*B(p.Add(a, v(u(l2))+8)))
	V = i(*B(p.Add(a, v(u(l2))+9)))
	k = b + 8
	l = b + 12
	bf = m.G0
	f = bf - 16
	m.G0 = f
	if c != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	if U == 0 {
		goto v
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
a:
	m.G0 = f + 16
t:
	bQ = *I(p.Add(a, v(u(b))+12))
	if bQ == 0 {
		goto f
	}
	if x != 0 {
		goto w
	}
	ac = 0
x:
	if d != 0 {
		goto y
	}
	n = ac
z:
	if w != 0 {
		goto A
	}
	ad = 0
B:
	if c != 0 {
		goto C
	}
	o = ad
D:
	ae = i(*B(p.Add(a, v(u(l2))+11)))
	bR = i(*B(p.Add(a, v(u(l2))+10)))
	if (ae|bR)&1 != 0 {
		goto E
	}
	af = 4
F:
	ag = i(*B(p.Add(a, v(u(l2))+9)))
	bS = i(*B(p.Add(a, v(u(l2))+8)))
	if (ag|bS)&1 != 0 {
		goto G
	}
	q = 4
H:
	if ag != 1 {
		goto i
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if bT != 2 {
		goto i
	}
	A = 0
	bU = Fn29551(m, l4)
	a = m.M
	if bU != 0 {
		r = A
		goto d
	}
	y = l4 + 8
	bV = Fn29550(m, y)
	a = m.M
	if bV != 0 {
		r = A
		goto d
	}
	bW = Fn29552(m, l4)
	a = m.M
	if bW == 0 {
		r = A
		goto d
	}
	bX = Fn29553(m, l4)
	a = m.M
	if bX != 0 {
		goto I
	}
	ah = 0
	ai = Fn29522(m, y)
	a = m.M
	bY = Fn29526(m, y)
	a = m.M
	if ai != ah-bY {
		r = ah
		goto d
	}
	if ai != 0 {
		r = 1
		goto d
	}
I:
	aj = *I(p.Add(a, v(u(l4))+12))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	b1 = Fn29554(m, y)
	a = m.M
	b2 = Fn29555(m, bZ, b0, b1)
	a = m.M
	r = base.B2i32(b2 == -1)
d:
	if r != 0 {
		goto J
	}
	b3 = i(*B(p.Add(a, v(u(l2))+11)))
	if b3 != 0 {
		goto j
	}
h:
	cm = *I(p.Add(a, v(u(b))+12))
	cn = *I(p.Add(a, v(u(b))+8))
	ap = 0
	Fn29631(m, l4+32, l5, q, cm, cn, o, n, c, d, ap, ap, l3, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto g
	}
f:
	m.G0 = b + 16
	return K & 1
r:
	if w == 0 {
		j = t
		goto c
	}
	if L == 0 {
		goto K
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	goto b
s:
	if N == 0 {
		j = t
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aG = Fn29560(m, l1)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aI = Fn29558(m, aF, aG, aH)
	a = m.M
	aJ = *I(p.Add(a, v(u(l1))+8))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = Fn29558(m, aJ, aK, aL)
	a = m.M
	aN = *I(p.Add(a, v(u(l1))+8))
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = Fn29560(m, l1)
	a = m.M
	aQ = Fn29558(m, aN, aO, aP)
	a = m.M
	Fn29632(m, e+8, aI, aM, aQ)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aR != 4 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aS != 4 {
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aT != 1 {
		goto k
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aU != 1 {
		goto k
	}
	aV = Fn29521(m, l4)
	a = m.M
	if aV != 0 {
		goto b
	}
k:
	P = 2
	*I(p.Add(a, u(g))) = P
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if aW != 0 {
		goto L
	}
	Q = P
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = Q
	goto b
L:
	Q = 1
	goto M
K:
	if N == 0 {
		j = t
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aY = Fn29560(m, l1)
	a = m.M
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = Fn29558(m, aX, aY, aZ)
	a = m.M
	a1 = *I(p.Add(a, v(u(l1))+8))
	a2 = *I(p.Add(a, v(u(l1))+12))
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = Fn29558(m, a1, a2, a3)
	a = m.M
	a5 = *I(p.Add(a, v(u(l1))+8))
	a6 = *I(p.Add(a, v(u(l1))+12))
	a7 = Fn29560(m, l1)
	a = m.M
	a8 = Fn29558(m, a5, a6, a7)
	a = m.M
	Fn29632(m, e+8, a0, a4, a8)
	a = m.M
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if a9 != 4 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ba != 4 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bb != 3 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bc != 1 {
		goto l
	}
	bd = Fn29521(m, l4)
	a = m.M
	if bd != 0 {
		goto b
	}
l:
	*I(p.Add(a, u(g))) = 3
	S = 1
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(S) < u(be) {
		goto N
	}
	T = 2
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = T
	goto b
N:
	T = S
	goto O
u:
	if x == 0 {
		goto a
	}
	if U == 0 {
		goto P
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Z
	goto a
v:
	if V == 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bh = Fn29560(m, l0)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bj = Fn29558(m, bg, bh, bi)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+8))
	bl = *I(p.Add(a, v(u(l0))+12))
	bm = *I(p.Add(a, v(u(l1))+12))
	bn = Fn29558(m, bk, bl, bm)
	a = m.M
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, v(u(l0))+12))
	bq = Fn29560(m, l0)
	a = m.M
	br = Fn29558(m, bo, bp, bq)
	a = m.M
	Fn29632(m, f+8, bj, bn, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bs != 4 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bt != 4 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bu != 1 {
		goto m
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bv != 1 {
		goto m
	}
	bw = Fn29520(m, l4)
	a = m.M
	if bw != 0 {
		goto a
	}
m:
	X = 2
	*I(p.Add(a, u(k))) = X
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if bx != 0 {
		goto Q
	}
	Y = X
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Y
	goto a
Q:
	Y = 1
	goto R
P:
	if V == 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bz = Fn29560(m, l0)
	a = m.M
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bB = Fn29558(m, by, bz, bA)
	a = m.M
	bC = *I(p.Add(a, v(u(l0))+8))
	bD = *I(p.Add(a, v(u(l0))+12))
	bE = *I(p.Add(a, v(u(l1))+8))
	bF = Fn29558(m, bC, bD, bE)
	a = m.M
	bG = *I(p.Add(a, v(u(l0))+8))
	bH = *I(p.Add(a, v(u(l0))+12))
	bI = Fn29560(m, l0)
	a = m.M
	bJ = Fn29558(m, bG, bH, bI)
	a = m.M
	Fn29632(m, f+8, bB, bF, bJ)
	a = m.M
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bK != 4 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bL != 4 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bM != 3 {
		goto n
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bN != 1 {
		goto n
	}
	bO = Fn29520(m, l4)
	a = m.M
	if bO != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(k))) = 3
	aa = 1
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(aa) < u(bP) {
		goto S
	}
	ab = 2
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
	goto a
S:
	ab = aa
	goto T
w:
	ac = 2
	goto x
y:
	n = 1
	goto z
A:
	ad = 2
	goto B
C:
	o = 1
	goto D
E:
	af = 3
	goto F
G:
	q = af
	goto H
j:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if b8 != 2 {
		goto h
	}
	C = 0
	b9 = Fn29553(m, l4)
	a = m.M
	if b9 != 0 {
		s = C
		goto e
	}
	z = l4 + 8
	ca = Fn29524(m, z)
	a = m.M
	if ca != 0 {
		s = C
		goto e
	}
	cb = Fn29556(m, l4)
	a = m.M
	if cb == 0 {
		s = C
		goto e
	}
	cc = Fn29551(m, l4)
	a = m.M
	if cc != 0 {
		goto U
	}
	al = 0
	am = Fn29523(m, z)
	a = m.M
	cd = Fn29525(m, z)
	a = m.M
	if am != al-cd {
		s = al
		goto e
	}
	if am != 0 {
		s = 1
		goto e
	}
U:
	an = *I(p.Add(a, v(u(l4))+16))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	cg = Fn29557(m, z)
	a = m.M
	ch = Fn29555(m, ce, cf, cg)
	a = m.M
	s = base.B2i32(ch == -1)
e:
	if s == 0 {
		goto h
	}
	ao = l4 + 32
	ci = *I(p.Add(a, v(u(b))+12))
	Fn29631(m, ao, l5, q, ci, 3, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto g
	}
	ck = *I(p.Add(a, v(u(b))+12))
	Fn29631(m, ao, l5, q, ck, 2, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto g
	}
	goto f
i:
	if ae&1 == 0 {
		goto h
	}
	goto j
J:
	ak = l4 + 32
	b4 = *I(p.Add(a, v(u(b))+8))
	Fn29631(m, ak, l5, q, 3, b4, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto g
	}
	b6 = *I(p.Add(a, v(u(b))+8))
	Fn29631(m, ak, l5, q, 2, b6, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto f
	}
g:
	return 0
}
func Fn30024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, E, b, l, F, G, H, n, J, c, K, L, h, o, N, O i
	var P, q, Q, R, r, S, T, j, s, d, U, V, W, X, Y, Z i
	var aa, ab, t, e, w, f, x, ac, y, z, ad, g, ae, af, ag, ah i
	var A, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, au, D i
	var av i
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))))
	if F != 1 {
		n = k
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, v(u(l))+56))
	n = base.B2i32(G == H)
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	c = n & J
	K = Fn30044(m, l0)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	h = base.B2i32(K == 2) & L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 1))))
	if N != 1 {
		q = k
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, v(u(o))+56))
	q = base.B2i32(O == P)
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	R = Fn30044(m, l1)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	T = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = T
	j = base.B2i32(R == 2) & r
	s = h | j
	d = q & Q
	if (c|d)&1 != 0 {
		goto h
	}
	if s&1 == 0 {
		goto b
	}
h:
	U = i(*B(p.Add(a, v(u(l2))+10)))
	V = Fn30092(m, l0, l1, c, h, d, j, U, r&1, l3, l4, l5, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	X = i(*B(p.Add(a, v(u(l2))+8)))
	Y = i(*B(p.Add(a, v(u(l2))+9)))
	Z = Fn30093(m, l1, l0, d, j, c, h, X, Y, l3, l4, l5, b+8, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 0 {
		goto b
	}
	if j != 0 {
		goto j
	}
	t = 0
k:
	if d != 0 {
		goto l
	}
	e = t
m:
	if h != 0 {
		goto n
	}
	w = 0
o:
	if c != 0 {
		goto p
	}
	f = w
q:
	x = i(*B(p.Add(a, v(u(l2))+11)))
	ac = i(*B(p.Add(a, v(u(l2))+10)))
	if (x|ac)&1 != 0 {
		goto r
	}
	y = 4
s:
	z = i(*B(p.Add(a, v(u(l2))+9)))
	ad = i(*B(p.Add(a, v(u(l2))+8)))
	if (z|ad)&1 != 0 {
		goto t
	}
	g = 4
u:
	if z != 1 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if ae != 2 {
		goto d
	}
	af = Fn30003(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto v
	}
	ah = i(*B(p.Add(a, v(u(l2))+11)))
	if ah != 0 {
		goto e
	}
c:
	at = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, v(u(b))+8))
	D = 0
	Fn30094(m, l4+56, l5, g, at, au, f, e, c, d, D, D, l3, l6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return s & 1
a:
	return 0
j:
	t = 2
	goto k
l:
	e = 1
	goto m
n:
	w = 2
	goto o
p:
	f = 1
	goto q
r:
	y = 3
	goto s
t:
	g = y
	goto u
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if am != 2 {
		goto c
	}
	an = Fn30004(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = l4 + 56
	ap = *I(p.Add(a, v(u(b))+12))
	Fn30094(m, C, l5, g, ap, 3, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+12))
	Fn30094(m, C, l5, g, ar, 2, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if x&1 == 0 {
		goto c
	}
	goto e
v:
	A = l4 + 56
	ai = *I(p.Add(a, v(u(b))+8))
	Fn30094(m, A, l5, g, 3, ai, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+8))
	Fn30094(m, A, l5, g, 2, ak, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn30428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, K, L, N, d, O, t, w, h, P, Q, R, S, j, e, T i
	var x, l, U, V, W, X, y, b, Y, z, n, Z, aa, ab, ac, A i
	var ad, ae, af, f, ag, B, C, o, ah, ai, aj, ak, q, g, al, D i
	var r, am, an, ao, ap, E, c, aq, F, s, ar, as, at, au, G, av i
	var aw, ax i
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch L {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	return
c:
	f = Fn9012(m, 20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10844232
	B = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = B
	*J(p.Add(a, v(u(f))+4)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = C
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = f
	if o == B {
		q = C
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	m.T0[ai].(func(*base.Module, i))(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, k[71]))
	q = ak
e:
	g = Fn9012(m, 20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = q
	D = 0
	*I(p.Add(a, v(u(g))+12)) = D
	*J(p.Add(a, v(u(g))+4)) = 0
	*I(p.Add(a, u(g))) = 10844552
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = g
	if r == D {
		E = q
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	m.T0[an].(func(*base.Module, i))(m, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, k[71]))
	E = ap
f:
	c = Fn9012(m, 20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = E
	F = 0
	*I(p.Add(a, v(u(c))+12)) = F
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 10844876
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = c
	if s == F {
		G = c
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l3)))
	G = au
g:
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, u(l2)))
	Fn30430(m, l0, av, aw, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
b:
	d = Fn9012(m, 20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10844076
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = t
	*J(p.Add(a, v(u(d))+4)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = w
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = d
	if h == t {
		j = w
		goto h
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, k[71]))
	j = S
h:
	e = Fn9012(m, 20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = j
	x = 0
	*I(p.Add(a, v(u(e))+12)) = x
	*J(p.Add(a, v(u(e))+4)) = 0
	*I(p.Add(a, u(e))) = 10844356
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = e
	if l == x {
		y = j
		goto i
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	m.T0[V].(func(*base.Module, i))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, k[71]))
	y = X
i:
	b = Fn9012(m, 20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = y
	z = 0
	*I(p.Add(a, v(u(b))+12)) = z
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 10844680
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = b
	if n == z {
		A = b
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l3)))
	A = ac
j:
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, u(l2)))
	Fn30429(m, l0, ad, ae, A)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		return
	}
a:
	return
}
func Fn30578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, o, C, c, E, F, q, r, G, H, K, L, N, e, O i
	var P, Q, R, s, g, S, T, U, V, W, h, k, X, f, Y, Z i
	var t, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, l, n, ak, x i
	var y i
	var z, al, am, an, ao j
	var ap, aq d
	_, _ = af, ah
	A = m.G0
	b = A - 112
	m.G0 = b
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = C
f:
	if c == o {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10843832
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+76)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(b))+92)) = 10843528
	*I(p.Add(a, v(u(b))+72)) = 10843444
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+88)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+72)))
	y = 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = H
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn34589(m, b+68, l1, l2, l3, b+16, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, v(u(c))+96))
	e = N
h:
	if e != L {
		goto i
	}
	O = Fn33130(m, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 4 {
		goto b
	}
	ap = Fn33131(m, b+68, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+56)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	R = m.G0
	s = 16
	g = R - s
	m.G0 = g
	S = Fn29441(m, b+56, b+48, g+15)
	a = m.M
	m.G0 = g + s
	if S != 0 {
		goto b
	}
	if l6 == 1 {
		goto j
	}
	aq = *D(p.Add(a, v(u(b))+56))
	if base.F64_gt(aq, d(0)) == 0 {
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l4, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ah = Fn30684(m, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto l
	}
	aj = Fn31424(m, w)
	a = m.M
	x = aj
m:
	c = x
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 112
	return l4
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn30684(m, b+68)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
k:
	if l6 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10842216
	*J(p.Add(a, v(u(b))+36)) = 313532612757
	*I(p.Add(a, v(u(b))+32)) = 545400
	*I(p.Add(a, v(u(b))+28)) = 243294
	Fn31101(m, b+44, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	goto n
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 4
	k = Fn33873(m, l0, e, W, h)
	a = m.M
	if k == h {
		goto p
	}
	X = Fn31465(m, e, k+16)
	a = m.M
	if X == 0 {
		f = k
		goto q
	}
p:
	f = h
q:
	if f == o {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if Y != 0 {
		goto e
	}
	Z = i(*B(p.Add(a, v(u(f))+72)))
	t = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = am
	Fn34589(m, b+68, l1, l2, l3, b, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	e = e + 12
	goto h
o:
	ad = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	l = c
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ak {
		l = n
		goto r
	}
	x = n
	goto m
}
func Fn30597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, o, C, c, E, F, q, r, G, H, K, L, N, e, O i
	var P, Q, R, s, g, S, T, U, V, W, h, k, X, f, Y, Z i
	var t, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, l, n, ak, x i
	var y i
	var z, al, am, an, ao j
	var ap, aq d
	_, _ = af, ah
	A = m.G0
	b = A - 112
	m.G0 = b
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = C
f:
	if c == o {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10843832
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+76)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(b))+92)) = 10843528
	*I(p.Add(a, v(u(b))+72)) = 10843444
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+88)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+72)))
	y = 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = H
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn33129(m, b+68, l1, l2, l3, b+16, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, v(u(c))+96))
	e = N
h:
	if e != L {
		goto i
	}
	O = Fn33130(m, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 4 {
		goto b
	}
	ap = Fn33131(m, b+68, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+56)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	R = m.G0
	s = 16
	g = R - s
	m.G0 = g
	S = Fn29441(m, b+56, b+48, g+15)
	a = m.M
	m.G0 = g + s
	if S != 0 {
		goto b
	}
	if l6 == 1 {
		goto j
	}
	aq = *D(p.Add(a, v(u(b))+56))
	if base.F64_gt(aq, d(0)) == 0 {
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l4, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ah = Fn30684(m, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto l
	}
	aj = Fn31424(m, w)
	a = m.M
	x = aj
m:
	c = x
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 112
	return l4
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn30684(m, b+68)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
k:
	if l6 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10842216
	*J(p.Add(a, v(u(b))+36)) = 313532612757
	*I(p.Add(a, v(u(b))+32)) = 546951
	*I(p.Add(a, v(u(b))+28)) = 243294
	Fn31101(m, b+44, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	goto n
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 4
	k = Fn33873(m, l0, e, W, h)
	a = m.M
	if k == h {
		goto p
	}
	X = Fn31465(m, e, k+16)
	a = m.M
	if X == 0 {
		f = k
		goto q
	}
p:
	f = h
q:
	if f == o {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if Y != 0 {
		goto e
	}
	Z = i(*B(p.Add(a, v(u(f))+72)))
	t = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = am
	Fn33129(m, b+68, l1, l2, l3, b, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	e = e + 12
	goto h
o:
	ad = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	l = c
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ak {
		l = n
		goto r
	}
	x = n
	goto m
}
func Fn30604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, o, C, c, E, F, q, r, G, H, K, L, N, e, O i
	var P, Q, R, s, g, S, T, U, V, W, h, k, X, f, Y, Z i
	var t, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, l, n, ak, x i
	var y i
	var z, al, am, an, ao j
	var ap, aq d
	_, _ = af, ah
	A = m.G0
	b = A - 112
	m.G0 = b
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = C
f:
	if c == o {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10843832
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+76)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(b))+92)) = 10843528
	*I(p.Add(a, v(u(b))+72)) = 10843444
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+88)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+72)))
	y = 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = H
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn33893(m, b+68, l1, l2, l3, b+16, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, v(u(c))+96))
	e = N
h:
	if e != L {
		goto i
	}
	O = Fn33130(m, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 4 {
		goto b
	}
	ap = Fn33131(m, b+68, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+56)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	R = m.G0
	s = 16
	g = R - s
	m.G0 = g
	S = Fn29441(m, b+56, b+48, g+15)
	a = m.M
	m.G0 = g + s
	if S != 0 {
		goto b
	}
	if l6 == 1 {
		goto j
	}
	aq = *D(p.Add(a, v(u(b))+56))
	if base.F64_gt(aq, d(0)) == 0 {
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l4, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ah = Fn30684(m, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto l
	}
	aj = Fn31424(m, w)
	a = m.M
	x = aj
m:
	c = x
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 112
	return l4
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn30684(m, b+68)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
k:
	if l6 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10842216
	*J(p.Add(a, v(u(b))+36)) = 313532612757
	*I(p.Add(a, v(u(b))+32)) = 546178
	*I(p.Add(a, v(u(b))+28)) = 243294
	Fn31101(m, b+44, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	goto n
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 4
	k = Fn33873(m, l0, e, W, h)
	a = m.M
	if k == h {
		goto p
	}
	X = Fn31465(m, e, k+16)
	a = m.M
	if X == 0 {
		f = k
		goto q
	}
p:
	f = h
q:
	if f == o {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if Y != 0 {
		goto e
	}
	Z = i(*B(p.Add(a, v(u(f))+72)))
	t = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = am
	Fn33893(m, b+68, l1, l2, l3, b, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	e = e + 12
	goto h
o:
	ad = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	l = c
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ak {
		l = n
		goto r
	}
	x = n
	goto m
}
func Fn30637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, o, C, c, E, F, q, r, G, H, K, L, N, e, O i
	var P, Q, R, s, g, S, T, U, V, W, h, k, X, f, Y, Z i
	var t, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, l, n, ak, x i
	var y i
	var z, al, am, an, ao j
	var ap, aq d
	_, _ = af, ah
	A = m.G0
	b = A - 112
	m.G0 = b
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = C
f:
	if c == o {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10843676
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+76)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(b))+92)) = 10843264
	*I(p.Add(a, v(u(b))+72)) = 10843180
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+88)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+72)))
	y = 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = H
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn32605(m, b+68, l1, l2, l3, b+16, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, v(u(c))+96))
	e = N
h:
	if e != L {
		goto i
	}
	O = Fn31099(m, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 4 {
		goto b
	}
	ap = Fn29399(m, b+68, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+56)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	R = m.G0
	s = 16
	g = R - s
	m.G0 = g
	S = Fn29441(m, b+56, b+48, g+15)
	a = m.M
	m.G0 = g + s
	if S != 0 {
		goto b
	}
	if l6 == 1 {
		goto j
	}
	aq = *D(p.Add(a, v(u(b))+56))
	if base.F64_gt(aq, d(0)) == 0 {
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l4, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ah = Fn30680(m, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto l
	}
	aj = Fn31424(m, w)
	a = m.M
	x = aj
m:
	c = x
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 112
	return l4
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn30680(m, b+68)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
k:
	if l6 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10842216
	*J(p.Add(a, v(u(b))+36)) = 313532612757
	*I(p.Add(a, v(u(b))+32)) = 743503
	*I(p.Add(a, v(u(b))+28)) = 243294
	Fn31101(m, b+44, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	goto n
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 4
	k = Fn31912(m, l0, e, W, h)
	a = m.M
	if k == h {
		goto p
	}
	X = Fn31465(m, e, k+16)
	a = m.M
	if X == 0 {
		f = k
		goto q
	}
p:
	f = h
q:
	if f == o {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if Y != 0 {
		goto e
	}
	Z = i(*B(p.Add(a, v(u(f))+72)))
	t = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = am
	Fn32605(m, b+68, l1, l2, l3, b, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	e = e + 12
	goto h
o:
	ad = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	l = c
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ak {
		l = n
		goto r
	}
	x = n
	goto m
}
func Fn30658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, o, C, c, E, F, q, r, G, H, K, L, N, e, O i
	var P, Q, R, s, g, S, T, U, V, W, h, k, X, f, Y, Z i
	var t, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, l, n, ak, x i
	var y i
	var z, al, am, an, ao j
	var ap, aq d
	_, _ = af, ah
	A = m.G0
	b = A - 112
	m.G0 = b
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = C
f:
	if c == o {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10843676
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+76)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(b))+92)) = 10843264
	*I(p.Add(a, v(u(b))+72)) = 10843180
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+88)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+72)))
	y = 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = H
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn31098(m, b+68, l1, l2, l3, b+16, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, v(u(c))+96))
	e = N
h:
	if e != L {
		goto i
	}
	O = Fn31099(m, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 4 {
		goto b
	}
	ap = Fn29399(m, b+68, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+56)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	R = m.G0
	s = 16
	g = R - s
	m.G0 = g
	S = Fn29441(m, b+56, b+48, g+15)
	a = m.M
	m.G0 = g + s
	if S != 0 {
		goto b
	}
	if l6 == 1 {
		goto j
	}
	aq = *D(p.Add(a, v(u(b))+56))
	if base.F64_gt(aq, d(0)) == 0 {
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l4, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ah = Fn30680(m, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto l
	}
	aj = Fn31424(m, w)
	a = m.M
	x = aj
m:
	c = x
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 112
	return l4
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn30680(m, b+68)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
k:
	if l6 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10842216
	*J(p.Add(a, v(u(b))+36)) = 313532612757
	*I(p.Add(a, v(u(b))+32)) = 744844
	*I(p.Add(a, v(u(b))+28)) = 243294
	Fn31101(m, b+44, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	goto n
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 4
	k = Fn31912(m, l0, e, W, h)
	a = m.M
	if k == h {
		goto p
	}
	X = Fn31465(m, e, k+16)
	a = m.M
	if X == 0 {
		f = k
		goto q
	}
p:
	f = h
q:
	if f == o {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if Y != 0 {
		goto e
	}
	Z = i(*B(p.Add(a, v(u(f))+72)))
	t = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = am
	Fn31098(m, b+68, l1, l2, l3, b, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	e = e + 12
	goto h
o:
	ad = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	l = c
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ak {
		l = n
		goto r
	}
	x = n
	goto m
}
func Fn30665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, o, C, c, E, F, q, r, G, H, K, L, N, e, O i
	var P, Q, R, s, g, S, T, U, V, W, h, k, X, f, Y, Z i
	var t, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, l, n, ak, x i
	var y i
	var z, al, am, an, ao j
	var ap, aq d
	_, _ = af, ah
	A = m.G0
	b = A - 112
	m.G0 = b
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = C
f:
	if c == o {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 10843676
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+76)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = q
	*J(p.Add(a, v(u(b))+96)) = z
	*I(p.Add(a, v(u(b))+92)) = 10843264
	*I(p.Add(a, v(u(b))+72)) = 10843180
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+88)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = r
	G = i(*B(p.Add(a, v(u(c))+72)))
	y = 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = H
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn31943(m, b+68, l1, l2, l3, b+16, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	N = *I(p.Add(a, v(u(c))+96))
	e = N
h:
	if e != L {
		goto i
	}
	O = Fn31099(m, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 4 {
		goto b
	}
	ap = Fn29399(m, b+68, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+56)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	R = m.G0
	s = 16
	g = R - s
	m.G0 = g
	S = Fn29441(m, b+56, b+48, g+15)
	a = m.M
	m.G0 = g + s
	if S != 0 {
		goto b
	}
	if l6 == 1 {
		goto j
	}
	aq = *D(p.Add(a, v(u(b))+56))
	if base.F64_gt(aq, d(0)) == 0 {
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l4, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ah = Fn30680(m, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
c:
	w = *I(p.Add(a, v(u(c))+4))
	if w == 0 {
		goto l
	}
	aj = Fn31424(m, w)
	a = m.M
	x = aj
m:
	c = x
	goto f
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 112
	return l4
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn30680(m, b+68)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
d:
	return 0
k:
	if l6 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10842216
	*J(p.Add(a, v(u(b))+36)) = 313532612757
	*I(p.Add(a, v(u(b))+32)) = 744176
	*I(p.Add(a, v(u(b))+28)) = 243294
	Fn31101(m, b+44, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	goto n
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 4
	k = Fn31912(m, l0, e, W, h)
	a = m.M
	if k == h {
		goto p
	}
	X = Fn31465(m, e, k+16)
	a = m.M
	if X == 0 {
		f = k
		goto q
	}
p:
	f = h
q:
	if f == o {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if Y != 0 {
		goto e
	}
	Z = i(*B(p.Add(a, v(u(f))+72)))
	t = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = am
	Fn31943(m, b+68, l1, l2, l3, b, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	e = e + 12
	goto h
o:
	ad = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
l:
	l = c
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ak {
		l = n
		goto r
	}
	x = n
	goto m
}
func Fn34771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, q, r, s, d, t, w, x, y, e, z, A, B, C i
	var f, D, E, F, G, g, H, K, L, N, h, O, P, Q, R, k i
	var S, T, U, V, c, W, l, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as j
	_, _, _, _, _, _, _ = X, Z, ab, ad, af, ah, aj
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r + -1 {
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
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	aj = Fn34766(m, l0+4, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	ah = Fn34766(m, l0+4, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = E
	af = Fn34766(m, l0+4, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = K
	ad = Fn34766(m, l0+4, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = P
	ab = Fn34766(m, l0+4, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = T
	Z = Fn34766(m, l0+4, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
c:
	c = Fn9012(m, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	l = 16
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	X = Fn34766(m, l0+4, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
h:
	k = Fn9012(m, 20)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn30435(m, k, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto p
	}
	goto o
g:
	h = Fn9012(m, 20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn30685(m, h, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto q
	}
	goto n
f:
	g = Fn9012(m, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn34767(m, g, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto r
	}
	goto m
i:
	f = Fn9012(m, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn34765(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto s
	}
	goto l
e:
	e = Fn9012(m, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn30455(m, e, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto t
	}
	goto k
d:
	d = Fn9012(m, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn30459(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto u
	}
	goto j
a:
	return
u:
	y = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
t:
	C = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 44)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
s:
	G = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, f, 20)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
r:
	N = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, g, 20)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
q:
	R = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, h, 20)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
p:
	V = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, k, 20)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn34786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, q, r, s, d, t, w, x, y, e, z, A, B, C i
	var f, D, E, F, G, g, H, K, L, N, h, O, P, Q, R, k i
	var S, T, U, V, c, W, l, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as j
	_, _, _, _, _, _, _ = X, Z, ab, ad, af, ah, aj
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r + -1 {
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
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	aj = Fn34766(m, l0+4, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	ah = Fn34766(m, l0+4, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = E
	af = Fn34766(m, l0+4, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = K
	ad = Fn34766(m, l0+4, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = P
	ab = Fn34766(m, l0+4, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = T
	Z = Fn34766(m, l0+4, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
c:
	c = Fn9012(m, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841392
	l = 16
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	X = Fn34766(m, l0+4, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
h:
	k = Fn9012(m, 20)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn30438(m, k, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto p
	}
	goto o
g:
	h = Fn9012(m, 20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn30686(m, h, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto q
	}
	goto n
f:
	g = Fn9012(m, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn34784(m, g, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto r
	}
	goto m
i:
	f = Fn9012(m, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn34783(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto s
	}
	goto l
e:
	e = Fn9012(m, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn30508(m, e, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto t
	}
	goto k
d:
	d = Fn9012(m, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn30512(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto u
	}
	goto j
a:
	return
u:
	y = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
t:
	C = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 44)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
s:
	G = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, f, 20)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
r:
	N = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, g, 20)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
q:
	R = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, h, 20)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
p:
	V = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, k, 20)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn35161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, w, x, y, h, k, T, l, z, A, B, f, U, V i
	var n, c, C, D, E, W, F, d, e, g, X, Y, Z, aa, G, o i
	var q, ab, H, K, L, N, O, P, Q, R, S, ac, ad, r i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	_ = Z
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(b) {
		goto c
	}
	t = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = t
	*I(p.Add(a, u(b))) = 10841468
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = ae
	w = 24
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = t
	x = 10841392
	*I(p.Add(a, v(u(b))+8)) = x
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ag
	y = 48
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8))) = ah
	*I(p.Add(a, v(u(b))+32)) = x
	r = b + 56
b:
	*I(p.Add(a, v(u(l0))+4)) = r
	return
c:
	h = *I(p.Add(a, u(l0)))
	k = b - h
	T = base.I32_div_s(k, i(56))
	l = T + 1
	if 76695845 <= u(l) {
		goto d
	}
	z = base.I32_div_s(s-h, i(56))
	A = z << 1
	if u(l) < u(A) {
		goto e
	}
	B = l
f:
	if u(z) < 38347922 {
		goto g
	}
	f = 76695844
h:
	if f != 0 {
		goto i
	}
	n = 0
j:
	c = n + k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841468
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ai
	C = 10841392
	*I(p.Add(a, v(u(c))+8)) = C
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aj
	*I(p.Add(a, v(u(c))+32)) = C
	D = 24
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8))) = ak
	E = 48
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 8))) = al
	W = base.I32_div_s(k, i(-56))
	F = c + W*56
	d = F
	e = h
k:
	if e != b {
		goto l
	}
	g = h
m:
	if g == b {
		goto n
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = g + 56
	goto m
d:
	Fn35207(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9770(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 76695845 <= u(f) {
		goto o
	}
	U = Fn9012(m, f*56)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = U
	goto j
e:
	B = A
	goto f
g:
	f = B
	goto h
a:
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10841468
	H = d + 8
	K = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	L = 16
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 8))) = am
	N = 24
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 8))) = an
	O = d + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = K
	P = 10841392
	*I(p.Add(a, u(H))) = P
	Q = 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(e+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+Q)), 0, 8))) = ao
	R = 48
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+R)), 0, 8))) = ap
	*I(p.Add(a, u(O))) = P
	S = 56
	d = d + S
	e = e + S
	goto k
n:
	G = 56
	o = c + G
	*I(p.Add(a, v(u(l0))+4)) = o
	q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = F
	ab = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = n + f*G
	if q == 0 {
		r = o
		goto b
	}
	Fn9018(m, q, ab-q)
	a = m.M
	r = o
	goto b
}
func Fn35355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, aq, b, E, ar, as, at, F, au, c, av, aw, w, G, ax, ay i
	var az, H, aA, aB, J, aC, aD, x, K, d, L, N, g, h, t, aE i
	var e, O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, P, aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, S, be, T, j, U, V, k, l i
	var bf, f, W, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, X, bx, Y, Z, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, aa, bP, ab, bQ, ac, n, ad i
	var o, ae, bR, af, ag, bS, q, bT, A, bU, y, bV, bW, bX, ah, ai i
	var bY, aj, bZ, b0, b1, b2, r, b3, ak, b4, b5, b6, b7, b8, C, b9 i
	var z, ca, cb, cc, al, am, cd, an, ce, cf, cg, ch, s, ao, ci, cj i
	var ck, cl, cm, cn, ap, co i
	D = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 1))))
	if ar != 1 {
		F = D
		goto o
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, v(u(E))+56))
	F = base.B2i32(as == at)
o:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	c = F & au
	av = Fn29563(m, l0)
	a = m.M
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	w = base.B2i32(av == 2) & aw
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 1))))
	if ax != 1 {
		H = D
		goto p
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	az = *I(p.Add(a, v(u(G))+56))
	H = base.B2i32(ay == az)
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	aB = Fn29563(m, l1)
	a = m.M
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aC = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aC
	aD = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = aD
	x = base.B2i32(aB == 2) & J
	K = w | x
	d = H & aA
	if (c|d)&1 != 0 {
		goto q
	}
	if K&1 == 0 {
		goto f
	}
q:
	L = i(*B(p.Add(a, v(u(l2))+10)))
	N = J & 1
	g = b + 12
	h = b + 8
	t = 0
	aE = m.G0
	e = aE - 16
	m.G0 = e
	if d != 0 {
		j = t
		goto c
	}
	if x != 0 {
		j = t
		goto c
	}
	if c == 0 {
		goto r
	}
	if L == 0 {
		goto s
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = O
b:
	j = 1
c:
	m.G0 = e + 16
	if j != 0 {
		goto t
	}
	U = i(*B(p.Add(a, v(u(l2))+8)))
	V = i(*B(p.Add(a, v(u(l2))+9)))
	k = b + 8
	l = b + 12
	bf = m.G0
	f = bf - 16
	m.G0 = f
	if c != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	if U == 0 {
		goto v
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
a:
	m.G0 = f + 16
t:
	bQ = *I(p.Add(a, v(u(b))+12))
	if bQ == 0 {
		goto f
	}
	if x != 0 {
		goto w
	}
	ac = 0
x:
	if d != 0 {
		goto y
	}
	n = ac
z:
	if w != 0 {
		goto A
	}
	ad = 0
B:
	if c != 0 {
		goto C
	}
	o = ad
D:
	ae = i(*B(p.Add(a, v(u(l2))+11)))
	bR = i(*B(p.Add(a, v(u(l2))+10)))
	if (ae|bR)&1 != 0 {
		goto E
	}
	af = 4
F:
	ag = i(*B(p.Add(a, v(u(l2))+9)))
	bS = i(*B(p.Add(a, v(u(l2))+8)))
	if (ag|bS)&1 != 0 {
		goto G
	}
	q = 4
H:
	if ag != 1 {
		goto i
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if bT != 2 {
		goto i
	}
	A = 0
	bU = Fn29551(m, l4)
	a = m.M
	if bU != 0 {
		r = A
		goto d
	}
	y = l4 + 8
	bV = Fn29550(m, y)
	a = m.M
	if bV != 0 {
		r = A
		goto d
	}
	bW = Fn29552(m, l4)
	a = m.M
	if bW == 0 {
		r = A
		goto d
	}
	bX = Fn29553(m, l4)
	a = m.M
	if bX != 0 {
		goto I
	}
	ah = 0
	ai = Fn29522(m, y)
	a = m.M
	bY = Fn29526(m, y)
	a = m.M
	if ai != ah-bY {
		r = ah
		goto d
	}
	if ai != 0 {
		r = 1
		goto d
	}
I:
	aj = *I(p.Add(a, v(u(l4))+12))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	b1 = Fn29554(m, y)
	a = m.M
	b2 = Fn29555(m, bZ, b0, b1)
	a = m.M
	r = base.B2i32(b2 == -1)
d:
	if r != 0 {
		goto J
	}
	b3 = i(*B(p.Add(a, v(u(l2))+11)))
	if b3 != 0 {
		goto j
	}
h:
	cm = *I(p.Add(a, v(u(b))+12))
	cn = *I(p.Add(a, v(u(b))+8))
	ap = 0
	Fn35359(m, l4+32, l5, q, cm, cn, o, n, c, d, ap, ap, l3, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto g
	}
f:
	m.G0 = b + 16
	return K & 1
r:
	if w == 0 {
		j = t
		goto c
	}
	if L == 0 {
		goto K
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	goto b
s:
	if N == 0 {
		j = t
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aG = Fn29560(m, l1)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aI = Fn29558(m, aF, aG, aH)
	a = m.M
	aJ = *I(p.Add(a, v(u(l1))+8))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = Fn29558(m, aJ, aK, aL)
	a = m.M
	aN = *I(p.Add(a, v(u(l1))+8))
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = Fn29560(m, l1)
	a = m.M
	aQ = Fn29558(m, aN, aO, aP)
	a = m.M
	Fn29632(m, e+8, aI, aM, aQ)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aR != 4 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aS != 4 {
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aT != 1 {
		goto k
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aU != 1 {
		goto k
	}
	aV = Fn29521(m, l4)
	a = m.M
	if aV != 0 {
		goto b
	}
k:
	P = 2
	*I(p.Add(a, u(g))) = P
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if aW != 0 {
		goto L
	}
	Q = P
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = Q
	goto b
L:
	Q = 1
	goto M
K:
	if N == 0 {
		j = t
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aY = Fn29560(m, l1)
	a = m.M
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = Fn29558(m, aX, aY, aZ)
	a = m.M
	a1 = *I(p.Add(a, v(u(l1))+8))
	a2 = *I(p.Add(a, v(u(l1))+12))
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = Fn29558(m, a1, a2, a3)
	a = m.M
	a5 = *I(p.Add(a, v(u(l1))+8))
	a6 = *I(p.Add(a, v(u(l1))+12))
	a7 = Fn29560(m, l1)
	a = m.M
	a8 = Fn29558(m, a5, a6, a7)
	a = m.M
	Fn29632(m, e+8, a0, a4, a8)
	a = m.M
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if a9 != 4 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ba != 4 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bb != 3 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bc != 1 {
		goto l
	}
	bd = Fn29521(m, l4)
	a = m.M
	if bd != 0 {
		goto b
	}
l:
	*I(p.Add(a, u(g))) = 3
	S = 1
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(S) < u(be) {
		goto N
	}
	T = 2
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = T
	goto b
N:
	T = S
	goto O
u:
	if x == 0 {
		goto a
	}
	if U == 0 {
		goto P
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Z
	goto a
v:
	if V == 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bh = Fn29560(m, l0)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bj = Fn29558(m, bg, bh, bi)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+8))
	bl = *I(p.Add(a, v(u(l0))+12))
	bm = *I(p.Add(a, v(u(l1))+12))
	bn = Fn29558(m, bk, bl, bm)
	a = m.M
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, v(u(l0))+12))
	bq = Fn29560(m, l0)
	a = m.M
	br = Fn29558(m, bo, bp, bq)
	a = m.M
	Fn29632(m, f+8, bj, bn, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bs != 4 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bt != 4 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bu != 1 {
		goto m
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bv != 1 {
		goto m
	}
	bw = Fn29520(m, l4)
	a = m.M
	if bw != 0 {
		goto a
	}
m:
	X = 2
	*I(p.Add(a, u(k))) = X
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if bx != 0 {
		goto Q
	}
	Y = X
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Y
	goto a
Q:
	Y = 1
	goto R
P:
	if V == 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bz = Fn29560(m, l0)
	a = m.M
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bB = Fn29558(m, by, bz, bA)
	a = m.M
	bC = *I(p.Add(a, v(u(l0))+8))
	bD = *I(p.Add(a, v(u(l0))+12))
	bE = *I(p.Add(a, v(u(l1))+8))
	bF = Fn29558(m, bC, bD, bE)
	a = m.M
	bG = *I(p.Add(a, v(u(l0))+8))
	bH = *I(p.Add(a, v(u(l0))+12))
	bI = Fn29560(m, l0)
	a = m.M
	bJ = Fn29558(m, bG, bH, bI)
	a = m.M
	Fn29632(m, f+8, bB, bF, bJ)
	a = m.M
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bK != 4 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bL != 4 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bM != 3 {
		goto n
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bN != 1 {
		goto n
	}
	bO = Fn29520(m, l4)
	a = m.M
	if bO != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(k))) = 3
	aa = 1
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(aa) < u(bP) {
		goto S
	}
	ab = 2
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
	goto a
S:
	ab = aa
	goto T
w:
	ac = 2
	goto x
y:
	n = 1
	goto z
A:
	ad = 2
	goto B
C:
	o = 1
	goto D
E:
	af = 3
	goto F
G:
	q = af
	goto H
j:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if b8 != 2 {
		goto h
	}
	C = 0
	b9 = Fn29553(m, l4)
	a = m.M
	if b9 != 0 {
		s = C
		goto e
	}
	z = l4 + 8
	ca = Fn29524(m, z)
	a = m.M
	if ca != 0 {
		s = C
		goto e
	}
	cb = Fn29556(m, l4)
	a = m.M
	if cb == 0 {
		s = C
		goto e
	}
	cc = Fn29551(m, l4)
	a = m.M
	if cc != 0 {
		goto U
	}
	al = 0
	am = Fn29523(m, z)
	a = m.M
	cd = Fn29525(m, z)
	a = m.M
	if am != al-cd {
		s = al
		goto e
	}
	if am != 0 {
		s = 1
		goto e
	}
U:
	an = *I(p.Add(a, v(u(l4))+16))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	cg = Fn29557(m, z)
	a = m.M
	ch = Fn29555(m, ce, cf, cg)
	a = m.M
	s = base.B2i32(ch == -1)
e:
	if s == 0 {
		goto h
	}
	ao = l4 + 32
	ci = *I(p.Add(a, v(u(b))+12))
	Fn35359(m, ao, l5, q, ci, 3, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto g
	}
	ck = *I(p.Add(a, v(u(b))+12))
	Fn35359(m, ao, l5, q, ck, 2, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto g
	}
	goto f
i:
	if ae&1 == 0 {
		goto h
	}
	goto j
J:
	ak = l4 + 32
	b4 = *I(p.Add(a, v(u(b))+8))
	Fn35359(m, ak, l5, q, 3, b4, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto g
	}
	b6 = *I(p.Add(a, v(u(b))+8))
	Fn35359(m, ak, l5, q, 2, b6, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto f
	}
g:
	return 0
}
func Fn35754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, E, b, l, F, G, H, n, J, c, K, L, h, o, N, O i
	var P, q, Q, R, r, S, T, j, s, d, U, V, W, X, Y, Z i
	var aa, ab, t, e, w, f, x, ac, y, z, ad, g, ae, af, ag, ah i
	var A, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, au, D i
	var av i
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))))
	if F != 1 {
		n = k
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, v(u(l))+56))
	n = base.B2i32(G == H)
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	c = n & J
	K = Fn30044(m, l0)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	h = base.B2i32(K == 2) & L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 1))))
	if N != 1 {
		q = k
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, v(u(o))+56))
	q = base.B2i32(O == P)
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	R = Fn30044(m, l1)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	T = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = T
	j = base.B2i32(R == 2) & r
	s = h | j
	d = q & Q
	if (c|d)&1 != 0 {
		goto h
	}
	if s&1 == 0 {
		goto b
	}
h:
	U = i(*B(p.Add(a, v(u(l2))+10)))
	V = Fn30092(m, l0, l1, c, h, d, j, U, r&1, l3, l4, l5, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	X = i(*B(p.Add(a, v(u(l2))+8)))
	Y = i(*B(p.Add(a, v(u(l2))+9)))
	Z = Fn30093(m, l1, l0, d, j, c, h, X, Y, l3, l4, l5, b+8, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 0 {
		goto b
	}
	if j != 0 {
		goto j
	}
	t = 0
k:
	if d != 0 {
		goto l
	}
	e = t
m:
	if h != 0 {
		goto n
	}
	w = 0
o:
	if c != 0 {
		goto p
	}
	f = w
q:
	x = i(*B(p.Add(a, v(u(l2))+11)))
	ac = i(*B(p.Add(a, v(u(l2))+10)))
	if (x|ac)&1 != 0 {
		goto r
	}
	y = 4
s:
	z = i(*B(p.Add(a, v(u(l2))+9)))
	ad = i(*B(p.Add(a, v(u(l2))+8)))
	if (z|ad)&1 != 0 {
		goto t
	}
	g = 4
u:
	if z != 1 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if ae != 2 {
		goto d
	}
	af = Fn30003(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto v
	}
	ah = i(*B(p.Add(a, v(u(l2))+11)))
	if ah != 0 {
		goto e
	}
c:
	at = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, v(u(b))+8))
	D = 0
	Fn35758(m, l4+56, l5, g, at, au, f, e, c, d, D, D, l3, l6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return s & 1
a:
	return 0
j:
	t = 2
	goto k
l:
	e = 1
	goto m
n:
	w = 2
	goto o
p:
	f = 1
	goto q
r:
	y = 3
	goto s
t:
	g = y
	goto u
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if am != 2 {
		goto c
	}
	an = Fn30004(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = l4 + 56
	ap = *I(p.Add(a, v(u(b))+12))
	Fn35758(m, C, l5, g, ap, 3, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+12))
	Fn35758(m, C, l5, g, ar, 2, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if x&1 == 0 {
		goto c
	}
	goto e
v:
	A = l4 + 56
	ai = *I(p.Add(a, v(u(b))+8))
	Fn35758(m, A, l5, g, 3, ai, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+8))
	Fn35758(m, A, l5, g, 2, ak, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn38189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, e, g, c, o, r, t, E, s, h, w, F, f, x, G, j i
	var k, d, y, n, z, H, A, l, C, J, q i
	D = m.G0
	e = D - 336
	m.G0 = e
	base.MemoryCopy(m, e+64, l1, i(104))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	c = *I(p.Add(a, v(u(l1))+104))
	base.MemoryCopy(m, e+8, l1+112, i(56))
	o = 0
e:
	r = l1 + o
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+272)), 0, 4)))
	if t < c {
		goto f
	}
	if t != c {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+276)), 0, 4)))
	if g <= E {
		goto b
	}
f:
	o = o + 168
	goto e
b:
	s = r + 168
	if o == 0 {
		goto g
	}
	h = l2 + -168
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if w < c {
		j = h
		goto a
	}
	if w != c {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if F < g {
		j = h
		goto a
	}
i:
	h = h + -168
	goto h
a:
	k = j
	d = s
c:
	if u(k) <= u(d) {
		goto j
	}
	y = 168
	base.MemoryCopy(m, e+y, d, y)
	base.MemoryCopy(m, d, k, i(164))
	base.MemoryCopy(m, k, e+168, i(164))
	n = d + 276
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	if z < c {
		goto l
	}
	if z != c {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g <= H {
		goto d
	}
l:
	n = n + 168
	goto k
g:
	f = l2 + -168
m:
	if u(f+168) <= u(s) {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	if x < c {
		j = f
		goto a
	}
	if x != c {
		goto o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 4)))
	if G < g {
		j = f
		goto a
	}
o:
	f = f + -168
	goto m
n:
	j = f + 168
	goto a
j:
	q = d + -168
	if l1 == q {
		goto p
	}
	base.MemoryCopy(m, l1, q, i(164))
p:
	base.MemoryCopy(m, q, e+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4))) = c
	base.MemoryCopy(m, d+-56, e+8, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(j) <= u(s)))
	*I(p.Add(a, u(l0))) = q
	m.G0 = e + 336
	return
d:
	A = n + -108
	l = k + -168
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+104)), 0, 4)))
	if C < c {
		k = l
		d = A
		goto c
	}
	if C != c {
		goto r
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l+108)), 0, 4)))
	if J < g {
		k = l
		d = A
		goto c
	}
r:
	l = l + -168
	goto q
}
func Fn38491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, e, g, c, o, r, t, E, s, h, w, F, f, x, G, j i
	var k, d, y, n, z, H, A, l, C, J, q i
	D = m.G0
	e = D - 336
	m.G0 = e
	base.MemoryCopy(m, e+64, l1, i(104))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	c = *I(p.Add(a, v(u(l1))+104))
	base.MemoryCopy(m, e+8, l1+112, i(56))
	o = 0
e:
	r = l1 + o
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+272)), 0, 4)))
	if t < c {
		goto f
	}
	if t != c {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+276)), 0, 4)))
	if g <= E {
		goto b
	}
f:
	o = o + 168
	goto e
b:
	s = r + 168
	if o == 0 {
		goto g
	}
	h = l2 + -168
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if w < c {
		j = h
		goto a
	}
	if w != c {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if F < g {
		j = h
		goto a
	}
i:
	h = h + -168
	goto h
a:
	k = j
	d = s
c:
	if u(k) <= u(d) {
		goto j
	}
	y = 168
	base.MemoryCopy(m, e+y, d, y)
	base.MemoryCopy(m, d, k, i(164))
	base.MemoryCopy(m, k, e+168, i(164))
	n = d + 276
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	if z < c {
		goto l
	}
	if z != c {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g <= H {
		goto d
	}
l:
	n = n + 168
	goto k
g:
	f = l2 + -168
m:
	if u(f+168) <= u(s) {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	if x < c {
		j = f
		goto a
	}
	if x != c {
		goto o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 4)))
	if G < g {
		j = f
		goto a
	}
o:
	f = f + -168
	goto m
n:
	j = f + 168
	goto a
j:
	q = d + -168
	if l1 == q {
		goto p
	}
	base.MemoryCopy(m, l1, q, i(164))
p:
	base.MemoryCopy(m, q, e+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4))) = c
	base.MemoryCopy(m, d+-56, e+8, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(j) <= u(s)))
	*I(p.Add(a, u(l0))) = q
	m.G0 = e + 336
	return
d:
	A = n + -108
	l = k + -168
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+104)), 0, 4)))
	if C < c {
		k = l
		d = A
		goto c
	}
	if C != c {
		goto r
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l+108)), 0, 4)))
	if J < g {
		k = l
		d = A
		goto c
	}
r:
	l = l + -168
	goto q
}
func Fn38769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, e, g, c, o, r, t, E, s, h, w, F, f, x, G, j i
	var k, d, y, n, z, H, A, l, C, J, q i
	D = m.G0
	e = D - 336
	m.G0 = e
	base.MemoryCopy(m, e+64, l1, i(104))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	c = *I(p.Add(a, v(u(l1))+104))
	base.MemoryCopy(m, e+8, l1+112, i(56))
	o = 0
e:
	r = l1 + o
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+272)), 0, 4)))
	if t < c {
		goto f
	}
	if t != c {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+276)), 0, 4)))
	if g <= E {
		goto b
	}
f:
	o = o + 168
	goto e
b:
	s = r + 168
	if o == 0 {
		goto g
	}
	h = l2 + -168
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if w < c {
		j = h
		goto a
	}
	if w != c {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if F < g {
		j = h
		goto a
	}
i:
	h = h + -168
	goto h
a:
	k = j
	d = s
c:
	if u(k) <= u(d) {
		goto j
	}
	y = 168
	base.MemoryCopy(m, e+y, d, y)
	base.MemoryCopy(m, d, k, i(164))
	base.MemoryCopy(m, k, e+168, i(164))
	n = d + 276
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	if z < c {
		goto l
	}
	if z != c {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g <= H {
		goto d
	}
l:
	n = n + 168
	goto k
g:
	f = l2 + -168
m:
	if u(f+168) <= u(s) {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	if x < c {
		j = f
		goto a
	}
	if x != c {
		goto o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 4)))
	if G < g {
		j = f
		goto a
	}
o:
	f = f + -168
	goto m
n:
	j = f + 168
	goto a
j:
	q = d + -168
	if l1 == q {
		goto p
	}
	base.MemoryCopy(m, l1, q, i(164))
p:
	base.MemoryCopy(m, q, e+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4))) = c
	base.MemoryCopy(m, d+-56, e+8, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(j) <= u(s)))
	*I(p.Add(a, u(l0))) = q
	m.G0 = e + 336
	return
d:
	A = n + -108
	l = k + -168
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+104)), 0, 4)))
	if C < c {
		k = l
		d = A
		goto c
	}
	if C != c {
		goto r
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l+108)), 0, 4)))
	if J < g {
		k = l
		d = A
		goto c
	}
r:
	l = l + -168
	goto q
}
func Fn39012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, e, g, c, o, r, t, E, s, h, w, F, f, x, G, j i
	var k, d, y, n, z, H, A, l, C, J, q i
	D = m.G0
	e = D - 336
	m.G0 = e
	base.MemoryCopy(m, e+64, l1, i(104))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	c = *I(p.Add(a, v(u(l1))+104))
	base.MemoryCopy(m, e+8, l1+112, i(56))
	o = 0
e:
	r = l1 + o
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+272)), 0, 4)))
	if t < c {
		goto f
	}
	if t != c {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r+276)), 0, 4)))
	if g <= E {
		goto b
	}
f:
	o = o + 168
	goto e
b:
	s = r + 168
	if o == 0 {
		goto g
	}
	h = l2 + -168
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	if w < c {
		j = h
		goto a
	}
	if w != c {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h+108)), 0, 4)))
	if F < g {
		j = h
		goto a
	}
i:
	h = h + -168
	goto h
a:
	k = j
	d = s
c:
	if u(k) <= u(d) {
		goto j
	}
	y = 168
	base.MemoryCopy(m, e+y, d, y)
	base.MemoryCopy(m, d, k, i(164))
	base.MemoryCopy(m, k, e+168, i(164))
	n = d + 276
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	if z < c {
		goto l
	}
	if z != c {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g <= H {
		goto d
	}
l:
	n = n + 168
	goto k
g:
	f = l2 + -168
m:
	if u(f+168) <= u(s) {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	if x < c {
		j = f
		goto a
	}
	if x != c {
		goto o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 4)))
	if G < g {
		j = f
		goto a
	}
o:
	f = f + -168
	goto m
n:
	j = f + 168
	goto a
j:
	q = d + -168
	if l1 == q {
		goto p
	}
	base.MemoryCopy(m, l1, q, i(164))
p:
	base.MemoryCopy(m, q, e+64, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4))) = c
	base.MemoryCopy(m, d+-56, e+8, i(52))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(j) <= u(s)))
	*I(p.Add(a, u(l0))) = q
	m.G0 = e + 336
	return
d:
	A = n + -108
	l = k + -168
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+104)), 0, 4)))
	if C < c {
		k = l
		d = A
		goto c
	}
	if C != c {
		goto r
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l+108)), 0, 4)))
	if J < g {
		k = l
		d = A
		goto c
	}
r:
	l = l + -168
	goto q
}
func Fn39676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, E, b, l, F, G, H, n, J, c, K, L, h, o, N, O i
	var P, q, Q, R, r, S, T, j, s, d, U, V, W, X, Y, Z i
	var aa, ab, t, e, w, f, x, ac, y, z, ad, g, ae, af, ag, ah i
	var A, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, au, D i
	var av i
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))))
	if F != 1 {
		n = k
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, v(u(l))+56))
	n = base.B2i32(G == H)
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	c = n & J
	K = Fn39690(m, l0)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	h = base.B2i32(K == 2) & L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 1))))
	if N != 1 {
		q = k
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, v(u(o))+56))
	q = base.B2i32(O == P)
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	R = Fn39690(m, l1)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	T = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = T
	j = base.B2i32(R == 2) & r
	s = h | j
	d = q & Q
	if (c|d)&1 != 0 {
		goto h
	}
	if s&1 == 0 {
		goto b
	}
h:
	U = i(*B(p.Add(a, v(u(l2))+10)))
	V = Fn39692(m, l0, l1, c, h, d, j, U, r&1, l3, l4, l5, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	X = i(*B(p.Add(a, v(u(l2))+8)))
	Y = i(*B(p.Add(a, v(u(l2))+9)))
	Z = Fn39693(m, l1, l0, d, j, c, h, X, Y, l3, l4, l5, b+8, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 0 {
		goto b
	}
	if j != 0 {
		goto j
	}
	t = 0
k:
	if d != 0 {
		goto l
	}
	e = t
m:
	if h != 0 {
		goto n
	}
	w = 0
o:
	if c != 0 {
		goto p
	}
	f = w
q:
	x = i(*B(p.Add(a, v(u(l2))+11)))
	ac = i(*B(p.Add(a, v(u(l2))+10)))
	if (x|ac)&1 != 0 {
		goto r
	}
	y = 4
s:
	z = i(*B(p.Add(a, v(u(l2))+9)))
	ad = i(*B(p.Add(a, v(u(l2))+8)))
	if (z|ad)&1 != 0 {
		goto t
	}
	g = 4
u:
	if z != 1 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if ae != 2 {
		goto d
	}
	af = Fn39659(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto v
	}
	ah = i(*B(p.Add(a, v(u(l2))+11)))
	if ah != 0 {
		goto e
	}
c:
	at = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, v(u(b))+8))
	D = 0
	Fn30094(m, l4+56, l5, g, at, au, f, e, c, d, D, D, l3, l6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return s & 1
a:
	return 0
j:
	t = 2
	goto k
l:
	e = 1
	goto m
n:
	w = 2
	goto o
p:
	f = 1
	goto q
r:
	y = 3
	goto s
t:
	g = y
	goto u
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if am != 2 {
		goto c
	}
	an = Fn39660(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = l4 + 56
	ap = *I(p.Add(a, v(u(b))+12))
	Fn30094(m, C, l5, g, ap, 3, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+12))
	Fn30094(m, C, l5, g, ar, 2, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if x&1 == 0 {
		goto c
	}
	goto e
v:
	A = l4 + 56
	ai = *I(p.Add(a, v(u(b))+8))
	Fn30094(m, A, l5, g, 3, ai, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+8))
	Fn30094(m, A, l5, g, 2, ak, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn40046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var H, b, z, K, g, f, o, q, r, h, c, L, e, A, N, k i
	var O, P, Q, R, S, s, l, B, C, E, t, F, T, U, V, W i
	var G, X, Y, w, x, y i
	var n, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am d
	_, _ = V, X
	H = m.G0
	b = H - 64
	m.G0 = b
	n = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = n
	*J(p.Add(a, v(u(b))+48)) = n
	z = 10841320
	*I(p.Add(a, v(u(b))+40)) = z
	*J(p.Add(a, v(u(b))+32)) = n
	*J(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, v(u(b))+16)) = z
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn37562(m, b+4, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 8
	f = l1
	o = l1 + -24
	q = 2
	r = 1
b:
	h = f + -24
	c = o
f:
	if c == l2 {
		goto c
	}
	Fn29814(m, b+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c + -24
	A = Fn40028(m, h, e, l3, b+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch A + -1 {
	case 0:
		goto g
	case 1:
		c = e
		goto f
	default:
	}
	k = r & 1
	if k != 0 {
		goto h
	}
	O = *I(p.Add(a, v(u(b))+4))
	P = *I(p.Add(a, v(u(b))+8))
	Fn40047(m, l0, b+40, h, l7, l8, e, O, P+-24, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, h, e, b+4, k, base.F64_eq(am, d(0)))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	Fn40041(m, l0, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	s = -16
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = Z
	w = -8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = ac
	x = 16
	l = *I(p.Add(a, v(u(b))+4))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+x)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+g)), 0, 8))) = ae
	B = *I(p.Add(a, v(u(b))+8))
	C = B + s
	E = B + w
	af = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+x)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+g)), 0, 8))) = ag
	t = 0
	if k == t {
		f = c
		o = e
		q = t
		r = t
		goto b
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+g)), 0, 8))) = ah
	y = 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+y)), 0, 8))) = ai
	aj = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+y)), 0, 8))) = aj
	ak = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+g)), 0, 8))) = ak
	F = 0
	f = c
	o = e
	q = F
	r = F
	goto b
d:
	X = Fn29799(m, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	m.G0 = b + 64
	return G
g:
	G = A
	goto d
a:
	U = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn29799(m, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
e:
	return 0
c:
	Fn40042(m, l0, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = q
	goto d
	goto c
}
func Fn40053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var H, b, z, K, g, f, o, q, r, h, c, L, e, A, N, k i
	var O, P, Q, R, S, s, l, B, C, E, t, F, T, U, V, W i
	var G, X, Y, w, x, y i
	var n, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am d
	_, _ = V, X
	H = m.G0
	b = H - 64
	m.G0 = b
	n = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = n
	*J(p.Add(a, v(u(b))+48)) = n
	z = 10841320
	*I(p.Add(a, v(u(b))+40)) = z
	*J(p.Add(a, v(u(b))+32)) = n
	*J(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, v(u(b))+16)) = z
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn37562(m, b+4, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 8
	f = l1
	o = l1 + -24
	q = 2
	r = 1
b:
	h = f + -24
	c = o
f:
	if c == l2 {
		goto c
	}
	Fn29814(m, b+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c + -24
	A = Fn40028(m, h, e, l3, b+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch A + -1 {
	case 0:
		goto g
	case 1:
		c = e
		goto f
	default:
	}
	k = r & 1
	if k != 0 {
		goto h
	}
	O = *I(p.Add(a, v(u(b))+4))
	P = *I(p.Add(a, v(u(b))+8))
	Fn40054(m, l0, b+40, h, l7, l8, e, O, P+-24, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, h, e, b+4, k, base.F64_eq(am, d(0)))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	Fn40041(m, l0, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	s = -16
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = Z
	w = -8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = ac
	x = 16
	l = *I(p.Add(a, v(u(b))+4))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+x)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+g)), 0, 8))) = ae
	B = *I(p.Add(a, v(u(b))+8))
	C = B + s
	E = B + w
	af = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+x)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+g)), 0, 8))) = ag
	t = 0
	if k == t {
		f = c
		o = e
		q = t
		r = t
		goto b
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+g)), 0, 8))) = ah
	y = 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+y)), 0, 8))) = ai
	aj = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+y)), 0, 8))) = aj
	ak = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+g)), 0, 8))) = ak
	F = 0
	f = c
	o = e
	q = F
	r = F
	goto b
d:
	X = Fn29799(m, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	m.G0 = b + 64
	return G
g:
	G = A
	goto d
a:
	U = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn29799(m, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
e:
	return 0
c:
	Fn40042(m, l0, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = q
	goto d
	goto c
}
func Fn40506(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var ao, b, K, s, L, N, O, ap, aq, P, t, Q, R, S, x, y i
	var c, ar, f, e, z, as, g, A, B, at, h, au, T, j, C, U i
	var w, k, V, W, E, F, av, l, G, aw, n, H, J, ax, o, ay i
	var X, q i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO d
	var aP, aQ, aR, aS, Y, Z, aT, aU, aV, aW, aa, ab, aX, aY, aZ, a0 d
	var ac, ad, a1, a2, a3, a4, ae, af, a5, a6, a7, a8, a9, ba, ag, ah d
	var bb, bc, bd, be, ai, aj, bf, bg, bh, bi, ak, al, bj, bk, bl, bm d
	var am, an, r d
	ao = m.G0
	b = ao - 320
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 8))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4))) = l0
	s = 10841320
	*I(p.Add(a, v(u(b))+280)) = s
	*I(p.Add(a, v(u(b))+256)) = s
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, v(u(b))+288)) = aB
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, v(u(b))+296)) = aC
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, v(u(b))+200)) = aD
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, v(u(b))+208)) = aE
	*I(p.Add(a, v(u(b))+240)) = l1
	*I(p.Add(a, v(u(b))+216)) = s
	*I(p.Add(a, v(u(b))+192)) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*D(p.Add(a, v(u(b))+224)) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	*D(p.Add(a, v(u(b))+232)) = aG
	Fn40511(m, b+16, b+256, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		return d(0)
	}
	aq = *I(p.Add(a, v(u(b))+16))
	if aq != 0 {
		r = d(0)
	} else {
		P = *I(p.Add(a, u(l0)))
		aH = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
		*D(p.Add(a, v(u(b))+24)) = aH
		aI = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
		*D(p.Add(a, v(u(b))+32)) = aI
		t = 10841320
		*I(p.Add(a, v(u(b))+40)) = t
		*I(p.Add(a, v(u(b))+16)) = t
		Q = *I(p.Add(a, v(u(l0))+4))
		aJ = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
		*D(p.Add(a, v(u(b))+48)) = aJ
		aK = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
		*D(p.Add(a, v(u(b))+56)) = aK
		R = *I(p.Add(a, u(l1)))
		aL = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
		*D(p.Add(a, v(u(b))+264)) = aL
		aM = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
		*D(p.Add(a, v(u(b))+272)) = aM
		*I(p.Add(a, v(u(b))+280)) = t
		*I(p.Add(a, v(u(b))+256)) = t
		S = *I(p.Add(a, v(u(l1))+4))
		aN = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
		*D(p.Add(a, v(u(b))+288)) = aN
		aO = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
		*D(p.Add(a, v(u(b))+296)) = aO
		x = b + 256
		y = 16
		c = b + 40
		ar = m.G0
		f = ar - y
		m.G0 = f
		Fn37549(m, f, x, b+y, c)
		a = m.M
		aP = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
		aQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		aR = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
		aS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		m.G0 = f + y
		Y = base.F64_sub(aR, aS)
		Z = base.F64_sub(aP, aQ)
		*D(p.Add(a, v(u(b))+192)) = base.F64_add(base.F64_mul(Y, Y), base.F64_add(base.F64_mul(Z, Z), d(0)))
		e = b + 280
		z = 16
		as = m.G0
		g = as - z
		m.G0 = g
		Fn37549(m, g, e, b+z, c)
		a = m.M
		aT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		aU = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		aV = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		aW = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
		m.G0 = g + z
		aa = base.F64_sub(aV, aW)
		ab = base.F64_sub(aT, aU)
		*D(p.Add(a, v(u(b))+200)) = base.F64_add(base.F64_mul(aa, aa), base.F64_add(base.F64_mul(ab, ab), d(0)))
		A = 16
		B = b + A
		at = m.G0
		h = at - A
		m.G0 = h
		Fn37549(m, h, B, b+256, e)
		a = m.M
		aX = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
		aY = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		aZ = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
		a0 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		m.G0 = h + A
		ac = base.F64_sub(aZ, a0)
		ad = base.F64_sub(aX, aY)
		*D(p.Add(a, v(u(b))+208)) = base.F64_add(base.F64_mul(ac, ac), base.F64_add(base.F64_mul(ad, ad), d(0)))
		au = m.G0
		T = 16
		j = au - T
		m.G0 = j
		Fn37549(m, j, c, b+256, e)
		a = m.M
		a1 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		a2 = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
		a3 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		a4 = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
		m.G0 = j + T
		ae = base.F64_sub(a3, a4)
		af = base.F64_sub(a1, a2)
		*D(p.Add(a, v(u(b))+216)) = base.F64_add(base.F64_mul(ae, ae), base.F64_add(base.F64_mul(af, af), d(0)))
		C = b + 192
		U = b + 224
		if C == U {
			W = C
		} else {
			w = C
			k = b + 200
			for {
				if k == U {
					W = w
					break
				}
				a5 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				a6 = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				if base.F64_lt(a5, a6) != 0 {
					V = k
				} else {
					V = w
				}
				w = V
				k = k + 8
				continue
				break
			}
		}
		switch (W - (b + 192)) >> 3 {
		case 0:
			E = b + 256
			F = 16
			av = m.G0
			l = av - F
			m.G0 = l
			Fn37549(m, l, E, b+F, c)
			a = m.M
			a7 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
			a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			a9 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
			ba = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			m.G0 = l + F
			ag = base.F64_sub(a9, ba)
			ah = base.F64_sub(a7, a8)
			r = base.F64_sqrt(base.F64_add(base.F64_mul(ag, ag), base.F64_add(base.F64_mul(ah, ah), d(0))))
		case 1:
			G = 16
			aw = m.G0
			n = aw - G
			m.G0 = n
			Fn37549(m, n, e, b+G, c)
			a = m.M
			bb = *D(p.Add(a, v(u(e))+8))
			bc = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			bd = *D(p.Add(a, v(u(e))+16))
			be = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			m.G0 = n + G
			ai = base.F64_sub(bd, be)
			aj = base.F64_sub(bb, bc)
			r = base.F64_sqrt(base.F64_add(base.F64_mul(ai, ai), base.F64_add(base.F64_mul(aj, aj), d(0))))
		case 2:
			H = 16
			J = b + H
			ax = m.G0
			o = ax - H
			m.G0 = o
			Fn37549(m, o, J, b+256, e)
			a = m.M
			bf = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
			bg = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
			bh = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
			bi = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			m.G0 = o + H
			ak = base.F64_sub(bh, bi)
			al = base.F64_sub(bf, bg)
			r = base.F64_sqrt(base.F64_add(base.F64_mul(ak, ak), base.F64_add(base.F64_mul(al, al), d(0))))
		default:
			ay = m.G0
			X = 16
			q = ay - X
			m.G0 = q
			Fn37549(m, q, c, b+256, e)
			a = m.M
			bj = *D(p.Add(a, v(u(c))+8))
			bk = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			bl = *D(p.Add(a, v(u(c))+16))
			bm = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			m.G0 = q + X
			am = base.F64_sub(bl, bm)
			an = base.F64_sub(bj, bk)
			r = base.F64_sqrt(base.F64_add(base.F64_mul(am, am), base.F64_add(base.F64_mul(an, an), d(0))))
		}
	}
	m.G0 = b + 320
	return r
}
func Fn40678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ad, c, E, f, l, ae, af, ag, ah, ai, F, G, H, aj, ak, n i
	var al, K, am, g, o, an, q, L, ao, N, h, O, r, ap, e, aq i
	var ar, P, Q, R, S, T, as, s, U, at, au, av, V, aw, k, t i
	var w, x, y, z, W, ax, ay, az, aA, X, Y, aB, aC, Z, aa, aD i
	var ab i
	var A, C, aE, aF, aG, aH, aI, aJ, ac d
	var aK j
	_ = an
	ad = m.G0
	c = ad - 160
	m.G0 = c
	base.MemoryCopy(m, c+104, l0, i(56))
	base.MemoryCopy(m, c+8, l1, i(56))
	E = 0
	f = E
	l = E
c:
	ae = Fn40496(m, c+104, c+8)
	a = m.M
	if ae^1 == 0 {
		goto d
	}
	Fn40494(m, c+104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	f = f + 1
	l = l + 72
	goto c
d:
	if f != 0 {
		goto e
	}
	ab = 0
f:
	m.G0 = c + 160
	return ab
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
	*J(p.Add(a, v(u(c))+88)) = 0
	if u(f) < 29826162 {
		goto g
	}
	Fn40532(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = *I(p.Add(a, v(u(c))+40))
	Z = c + 88
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if aa == 0 {
		goto i
	}
	aD = *I(p.Add(a, u(Z)))
	Fn9018(m, aD, aa*72)
	a = m.M
i:
	ab = aC
	goto f
a:
	aA = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = c + 88
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if Y == 0 {
		goto j
	}
	aB = *I(p.Add(a, u(X)))
	Fn9018(m, aB, Y*72)
	a = m.M
j:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
g:
	ah = Fn9012(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = f
	F = 0
	*I(p.Add(a, v(u(c))+8)) = F
	*I(p.Add(a, v(u(c))+96)) = f
	*I(p.Add(a, v(u(c))+88)) = ah
	*I(p.Add(a, v(u(c))+12)) = c + 88
	G = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == F {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, H, aj*72)
	a = m.M
k:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 137, 1))) = b(ak)
	n = l0 + 8
l:
	al = Fn40496(m, l0, l1)
	a = m.M
	if al^1 == 0 {
		goto m
	}
	K = c + 80
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	g = *I(p.Add(a, u(n)))
	o = *I(p.Add(a, v(u(n))+8))
	an = base.B2i32(g == o)
	if g == o {
		goto n
	}
	q = g
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = q
	if g == o {
		goto p
	}
	L = l0 + 12
q:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if ao&1 != 0 {
		goto r
	}
	N = 24
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = q + N
	h = c + 104
	O = 80
	r = c + O
	ap = m.G0
	e = ap - O
	m.G0 = e
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 33, 1))))
	if aq != 0 {
		goto t
	}
	Fn40539(m, r, h)
	a = m.M
	ar = 1
	*B(p.Add(a, v(u(h))+33)) = b(ar)
u:
	m.G0 = e + 80
	S = *I(p.Add(a, v(u(c))+84))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	T = *I(p.Add(a, v(u(c))+80))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
	ac = d(0.5)
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(base.F64_add(aI, aJ), ac)
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(base.F64_add(aH, aG), ac)
	base.MemoryCopy(m, c+24, l0, i(56))
	as = *I(p.Add(a, v(u(c))+88))
	s = *I(p.Add(a, v(u(c))+92))
	U = as + s*72
	at = *I(p.Add(a, v(u(c))+96))
	if s == at {
		goto v
	}
	base.MemoryCopy(m, U, c+8, i(72))
	*I(p.Add(a, v(u(c))+92)) = s + 1
w:
	Fn40494(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto l
m:
	V = c + 80
	aw = *I(p.Add(a, u(l2)))
	t = 8
	x = 0
	z = 1
	k = t
	w = x
	y = z
x:
	if u(aw) <= u(k) {
		goto y
	}
	t = k << 3
	x = w + 1
	z = k
	k = t
	w = x
	y = z
	goto x
n:
	q = am
	goto o
p:
	L = l0 + 52
	goto q
r:
	N = 0
	goto s
t:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = A
	C = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = C
	Q = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = Q
	*I(p.Add(a, v(u(e))+32)) = Q
	*D(p.Add(a, u(e))) = A
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = A
	*D(p.Add(a, v(u(e))+24)) = C
	*D(p.Add(a, v(u(e))+8)) = C
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = aF
	Fn32292(m, e, e+56)
	a = m.M
	Fn29477(m, h, e)
	a = m.M
	goto u
v:
	Fn40684(m, c+100, c+88, U, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto w
z:
	W = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+4)) = W
	ax = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, u(c))) = W + ax*72
	ay = *I(p.Add(a, u(l2)))
	Fn40685(m, c+8, c+4, c, c+104, ay, c+80, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = i(u(y) >> 2)
	goto z
}
func Fn41011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, d, f, g, b, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, c, H, J, K, L, N, O i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP i
	var aQ, aR, aS j
	e = m.G0
	d = Fn30436(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn30652(m, l0, l1, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	b = Fn30436(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	Fn30651(m, d, l2, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		goto e
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t != 1 {
		goto h
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, l3, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
e:
	c = Fn30434(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	Fn30645(m, l1, l2, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 1 {
		goto i
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, l3, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	ah = *I(p.Add(a, u(l2)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 44, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 1 {
		goto j
	}
	al = *I(p.Add(a, u(l2)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 68, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, l2, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 28, 4)))
	m.T0[aq].(func(*base.Module, i, i))(m, l3, an)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	m.T0[aI].(func(*base.Module, i))(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	m.T0[aL].(func(*base.Module, i))(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	m.T0[aO].(func(*base.Module, i))(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	return
d:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	m.T0[aF].(func(*base.Module, i))(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
b:
	return
c:
	az = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	m.T0[aB].(func(*base.Module, i))(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto d
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l3, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto e
a:
	av = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	m.T0[ax].(func(*base.Module, i))(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto c
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	m.T0[ab].(func(*base.Module, i, i))(m, l3, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
j:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 28, 4)))
	m.T0[at].(func(*base.Module, i, i))(m, l3, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
	goto b
}
func Fn42417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, w, al, aD, b, aE, aF, aG, aH, aI, o, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, z, Z, aW, aX, A, aa, aY, q i
	var B, am, aZ, C, ab, a0, a1, E, ac, a2, a3, F, ad, a4, a5, G i
	var ae, a6, a7, H, af, a8 i
	var an, a9, c, ba, K, L, bb, bc, bd, be, f, bf, ao, ap, ag, bg d
	var aq, ah, bh, bi, bj, bk, N, l, n, g, ai, h, ar, as, bl, bm d
	var at, au, aj, k, bn, O, P, bo, bp, bq, br, r, ak, e, bs, Q d
	var R, bt, bu, bv, bw, s, av, aw, T, bx, U, V, by, bz, bA, bB d
	var t, W, ax, ay, az, bC, aA, x, bD, bE, bF, bG, X, bH, y, bI d
	var bJ, bK, bL, Y, bM d
	var bN, bO, bP, aB j
	_ = aQ
	aC = m.G0
	w = aC - 16
	m.G0 = w
	al = Fn9012(m, 368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto n
	}
	b = Fn41958(m, al, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10930112
	aF = base.AtomicLoad32_8u(m, i(0), i(18374512))
	if aF&1 != 0 {
		goto k
	}
	aG = Fn8947(m, 18374512)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	if aG == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374504, 8))) = 4605249457297304856
	Fn8949(m, 18374512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
k:
	o = Fn9646(m, w+4, 322963)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto l
	}
	an = Fn41900(m, l1, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto o
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aS {
		goto p
	}
	aT = *I(p.Add(a, u(o)))
	aU = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
p:
	*I(p.Add(a, u(b))) = 10929640
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	aV = m.G0
	z = aV - 16
	m.G0 = z
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto q
	}
	if u(Z) < 1045430272 {
		f = c
		goto a
	}
	ba = Fn11985(m, c, d(0), 0)
	a = m.M
	f = ba
a:
	m.G0 = z + 16
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	ao = d(1)
	ap = base.F64_sub(ao, base.F64_mul(f, base.F64_mul(a9, f)))
	ag = base.F64_div(ao, base.F64_sqrt(ap))
	bg = *D(p.Add(a, v(u(b))+40))
	aq = base.F64_div(base.F64_mul(ag, bg), ap)
	ah = base.F64_mul(bf, base.F64_sqrt(base.F64_mul(ag, aq)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = ah
	aX = m.G0
	A = aX - 16
	m.G0 = A
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto r
	}
	if u(aa) < 1044381696 {
		N = c
		goto g
	}
	bh = Fn11988(m, c, d(0), 0)
	a = m.M
	N = bh
g:
	m.G0 = A + 16
	l = base.F64_mul(N, base.F64_sqrt(base.F64_div(aq, ag)))
	aB = base.I64_reinterpret_f64(l)
	q = base.I32_wrap_i64(j(v(aB)>>32)) & 2147483647
	if u(q) < 1141899264 {
		goto s
	}
	if base.F64_ne(l, l) != 0 {
		aj = l
		goto h
	}
	k = base.F64_copysign(d(1.5707963267948966), l)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8))) = k
	aZ = m.G0
	C = aZ - 16
	m.G0 = C
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto t
	}
	if u(ab) < 1045430272 {
		r = k
		goto b
	}
	bn = Fn11985(m, k, d(0), 0)
	a = m.M
	r = bn
b:
	m.G0 = C + 16
	ak = base.F64_div(f, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = ak
	e = base.F64_add(an, an)
	a1 = m.G0
	E = a1 - 16
	m.G0 = E
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto u
	}
	if u(ac) < 1045430272 {
		s = e
		goto c
	}
	bs = Fn11985(m, e, d(0), 0)
	a = m.M
	s = bs
c:
	m.G0 = E + 16
	av = d(1)
	aw = base.F64_div(av, base.F64_mul(ah, base.F64_mul(ah, d(12))))
	T = base.F64_mul(s, aw)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 8))) = T
	a3 = m.G0
	F = a3 - 16
	m.G0 = F
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto v
	}
	if u(ad) < 1044816030 {
		t = d(1)
		goto d
	}
	bx = Fn11982(m, e, d(0))
	a = m.M
	t = bx
d:
	m.G0 = F + 16
	W = base.F64_mul(base.F64_sub(av, t), aw)
	*D(p.Add(a, v(u(b))+336)) = W
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 8))) = base.F64_mul(T, base.F64_mul(W, d(6)))
	*D(p.Add(a, v(u(b))+352)) = base.F64_mul(base.F64_sub(base.F64_mul(W, W), base.F64_mul(T, T)), d(3))
	ax = *D(p.Add(a, v(u(b))+24))
	ay = base.F64_mul(f, ax)
	az = d(1)
	bC = Fn9283(m, base.F64_div(base.F64_add(ay, az), base.F64_sub(az, ay)))
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, 0, 18374504, 8)))
	x = base.F64_add(base.F64_mul(c, d(0.5)), aA)
	a5 = m.G0
	G = a5 - 16
	m.G0 = G
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto w
	}
	if u(ae) < 1044381696 {
		X = x
		goto i
	}
	bD = Fn11988(m, x, d(0), 0)
	a = m.M
	X = bD
i:
	m.G0 = G + 16
	bH = Fn9283(m, X)
	a = m.M
	y = base.F64_add(aA, base.F64_mul(k, d(0.5)))
	a7 = m.G0
	H = a7 - 16
	m.G0 = H
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto x
	}
	if u(af) < 1044381696 {
		Y = y
		goto j
	}
	bI = Fn11988(m, y, d(0), 0)
	a = m.M
	Y = bI
j:
	m.G0 = H + 16
	bM = Fn9283(m, Y)
	a = m.M
	*D(p.Add(a, v(u(b))+328)) = base.F64_add(bM, base.F64_sub(base.F64_mul(bC, base.F64_mul(base.F64_mul(ax, d(0.5)), ak)), base.F64_mul(bH, ak)))
	m.G0 = w + 16
	return b
f:
	aR = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9018(m, al, 368)
	a = m.M
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
n:
	return 0
l:
	aP = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	aQ = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto f
o:
	aL = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aM {
		goto y
	}
	aN = *I(p.Add(a, u(o)))
	aO = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto l
q:
	if !(u(Z) < 2146435072) {
		f = base.F64_sub(c, c)
		goto a
	}
	aW = Fn11984(m, c, z)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	L = *D(p.Add(a, u(z)))
	switch aW & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	bb = Fn11985(m, L, K, 1)
	a = m.M
	f = bb
	goto a
B:
	be = Fn11982(m, L, K)
	a = m.M
	f = base.F64_neg(be)
	goto a
A:
	bd = Fn11985(m, L, K, 1)
	a = m.M
	f = base.F64_neg(bd)
	goto a
z:
	bc = Fn11982(m, L, K)
	a = m.M
	f = bc
	goto a
r:
	if !(u(aa) < 2146435072) {
		N = base.F64_sub(c, c)
		goto g
	}
	aY = Fn11984(m, c, A)
	a = m.M
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	bk = Fn11988(m, bi, bj, aY&1)
	a = m.M
	N = bk
	goto g
h:
	k = aj
	goto m
s:
	if 1071382527 < u(q) {
		goto C
	}
	if 1044381696 <= u(q) {
		g = l
		B = -1
		goto e
	}
	aj = l
	goto h
e:
	ai = base.F64_mul(g, g)
	h = base.F64_mul(ai, ai)
	ar = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	as = base.F64_mul(ai, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(q) {
		goto D
	}
	k = base.F64_sub(g, base.F64_mul(g, base.F64_add(ar, as)))
	goto m
C:
	n = base.F64_abs(l)
	if 1072889855 < u(q) {
		goto E
	}
	if 1072037887 < u(q) {
		goto F
	}
	g = base.F64_div(base.F64_add(base.F64_add(n, n), d(-1)), base.F64_add(n, d(2)))
	B = 0
	goto e
E:
	if 1073971199 < u(q) {
		goto G
	}
	g = base.F64_div(base.F64_add(n, d(-1.5)), base.F64_add(base.F64_mul(n, d(1.5)), d(1)))
	B = 2
	goto e
F:
	g = base.F64_div(base.F64_add(n, d(-1)), base.F64_add(n, d(1)))
	B = 1
	goto e
G:
	g = base.F64_div(d(-1), n)
	B = 3
	goto e
D:
	am = B << 3
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 9826080, 8)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 9826112, 8)))
	at = base.F64_sub(bl, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(ar, as)), bm), g))
	if aB < 0 {
		goto H
	}
	au = at
I:
	aj = au
	goto h
H:
	au = base.F64_neg(at)
	goto I
t:
	if !(u(ab) < 2146435072) {
		r = base.F64_sub(k, k)
		goto b
	}
	a0 = Fn11984(m, k, C)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	P = *D(p.Add(a, u(C)))
	switch a0 & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bo = Fn11985(m, P, O, 1)
	a = m.M
	r = bo
	goto b
L:
	br = Fn11982(m, P, O)
	a = m.M
	r = base.F64_neg(br)
	goto b
K:
	bq = Fn11985(m, P, O, 1)
	a = m.M
	r = base.F64_neg(bq)
	goto b
J:
	bp = Fn11982(m, P, O)
	a = m.M
	r = bp
	goto b
u:
	if !(u(ac) < 2146435072) {
		s = base.F64_sub(e, e)
		goto c
	}
	a2 = Fn11984(m, e, E)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	R = *D(p.Add(a, u(E)))
	switch a2 & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bt = Fn11985(m, R, Q, 1)
	a = m.M
	s = bt
	goto c
O:
	bw = Fn11982(m, R, Q)
	a = m.M
	s = base.F64_neg(bw)
	goto c
N:
	bv = Fn11985(m, R, Q, 1)
	a = m.M
	s = base.F64_neg(bv)
	goto c
M:
	bu = Fn11982(m, R, Q)
	a = m.M
	s = bu
	goto c
v:
	if !(u(ad) < 2146435072) {
		t = base.F64_sub(e, e)
		goto d
	}
	a4 = Fn11984(m, e, F)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	V = *D(p.Add(a, u(F)))
	switch a4 & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	by = Fn11982(m, V, U)
	a = m.M
	t = by
	goto d
R:
	bB = Fn11985(m, V, U, 1)
	a = m.M
	t = bB
	goto d
Q:
	bA = Fn11982(m, V, U)
	a = m.M
	t = base.F64_neg(bA)
	goto d
P:
	bz = Fn11985(m, V, U, 1)
	a = m.M
	t = base.F64_neg(bz)
	goto d
w:
	if !(u(ae) < 2146435072) {
		X = base.F64_sub(x, x)
		goto i
	}
	a6 = Fn11984(m, x, G)
	a = m.M
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	bG = Fn11988(m, bE, bF, a6&1)
	a = m.M
	X = bG
	goto i
x:
	if !(u(af) < 2146435072) {
		Y = base.F64_sub(y, y)
		goto j
	}
	a8 = Fn11984(m, y, H)
	a = m.M
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	bL = Fn11988(m, bJ, bK, a8&1)
	a = m.M
	Y = bL
	goto j
}
func Fn43735(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var l, Y, c, F, Z, n, G, aa, ab, ac, ad, ae, af, ag, ah, o i
	var q, f, H, r, ai, K, aj, L, N, ak, al, O, am, d, an, ao i
	var s, P, ap, t, Q, w, R, aq, x, S, g, T, y, V, z, ar i
	var A, C, as, D, E, at, au, av, aw, ax, ay, az, h, aA, W, aB i
	var aC, aD, aE, e i
	var X, aF j
	_, _, _, _, _ = at, aw, ay, aC, aE
	l = 0
	Y = m.G0
	c = Y - 64
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4)))))
	if Z == 1 {
		e = l
		goto b
	}
	if l2 == 0 {
		e = l
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if v(X) <= v(l2) {
		e = l
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j) i)(m, G, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto f
	}
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 1756, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	o = 13122
	q = 0
	f = -40
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[10]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 4)))
	if o < r {
		goto c
	}
	if H+r <= o {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	K = 2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+(o-r)<<(uint(K)%32)+q<<(uint(K)%32))), 0, 4)))
	N = aj
h:
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 410690
	O = 1
	m.T0[al].(func(*base.Module, i, i, i, i, i))(m, l1, O, 13122, N, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = O
b:
	m.G0 = c + 64
	return e
f:
	*J(p.Add(a, v(u(n))+8)) = l2
	d = Fn9626(m, c+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = 0
	P = Fn64572(m, ao, 65536, s, s)
	a = m.M
	if P == s {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 3
i:
	ap = *I(p.Add(a, u(d)))
	t = 0
	Q = Fn64572(m, ap, 2, t, t)
	a = m.M
	if Q == t {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 10960
j:
	w = 513253
k:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if R == 47 {
		goto d
	}
	if R == 92 {
		goto d
	}
	w = w + -1
	goto k
a:
	return 0
l:
	N = 433701
	goto h
c:
	L = f + 4
	if L != 0 {
		q = H + q
		f = L
		goto g
	}
	goto l
d:
	aq = *I(p.Add(a, u(d)))
	x = 0
	S = Fn64572(m, aq, 128, x, x)
	a = m.M
	if S == x {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 8073
m:
	g = 26
n:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[72]))), 0, 1))))
	if T == 47 {
		goto e
	}
	if T == 92 {
		goto e
	}
	y = -1
	V = g + y
	if V != y {
		g = V
		goto n
	}
	z = y
o:
	ar = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, ar, 64, A, A)
	a = m.M
	if C == A {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 25 - z
	*I(p.Add(a, u(C))) = z + 513228
p:
	as = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, as, 256, D, D)
	a = m.M
	if E == D {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 22
	*I(p.Add(a, u(E))) = 408624
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = X
	*I(p.Add(a, v(u(c))+16)) = l0 + 36
	at = Fn9627(m, d, 10960, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto r
	}
	ay = Fn9629(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = F + 1140
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aA&15 != 0 {
		goto s
	}
	W = 0
	aB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aB == W {
		goto t
	}
s:
	aC = Fn9547(m, h, 0)
	a = m.M
t:
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 6900, 1))) = b(aD)
	aE = Fn9550(m, h)
	a = m.M
	e = 0
	goto b
e:
	z = g
	goto o
r:
	av = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn9629(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
}
func Fn44055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, c, s, Z, t, aa, n, w, x, o, y, z, A, q, B i
	var C, ab, d, ac, D, E, ad, F, G, h, e, H, K, L, f, g i
	var N, O, ae, P, Q, R, af, S, T, k, ag, U, ah, ai, aj, V i
	var ak, al, am, r, l, W, an, ao, ap, X, aq, ar i
	var as, at, au j
	_ = ao
	Y = m.G0
	b = Y - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(c) {
		goto b
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = as
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = Z
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aa == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+8)) = 18233
	*I(p.Add(a, v(u(l1))+12)) = 9916788
c:
	X = c + 16
d:
	*I(p.Add(a, v(u(l0))+4)) = X
	m.G0 = b + 32
	return
e:
	Fn44640(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9770(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *I(p.Add(a, u(l0)))
	w = c - n
	x = w >> 4
	o = x + 1
	if 268435456 <= u(o) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	y = s - n
	z = y >> 3
	if u(o) < u(z) {
		goto g
	}
	A = o
h:
	if u(y) < 2147483632 {
		goto i
	}
	q = 268435455
j:
	if 268435456 <= u(q) {
		goto f
	}
	B = q << 4
	C = Fn9012(m, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = C + w
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = at
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = ac
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = D
	E = C + B
	*I(p.Add(a, v(u(b))+24)) = E
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ad == 0 {
		h = c
		e = n
		H = x
		goto k
	}
	*I(p.Add(a, v(u(l1))+8)) = 18233
	*I(p.Add(a, v(u(l1))+12)) = 9916788
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	h = F
	e = G
	H = (F - G) >> 4
k:
	K = d + 16
	*I(p.Add(a, v(u(b))+20)) = K
	L = d - H<<4
	if e == h {
		r = K
		l = e
		W = E
		goto l
	}
	f = e
	g = L
m:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = au
	N = 8
	O = f + N
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 4))) = ae
	P = 12
	Q = f + P
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 4))) = R
	af = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if af == 0 {
		goto n
	}
	*I(p.Add(a, u(O))) = 18233
	*I(p.Add(a, u(Q))) = 9916788
n:
	S = 16
	T = f + S
	if T != h {
		f = T
		g = g + S
		goto m
	}
	k = e
o:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if U == 0 {
		goto p
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	m.T0[U].(func(*base.Module, i))(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
p:
	V = k + 16
	if V != h {
		k = V
		goto o
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(b))+24))
	am = *I(p.Add(a, v(u(b))+20))
	r = am
	l = ak
	W = al
l:
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, v(u(l0))+4)) = r
	an = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = W
	*I(p.Add(a, v(u(b))+16)) = l
	*I(p.Add(a, v(u(b))+20)) = l
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(b))+24)) = an
	ao = Fn44639(m, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	X = r
	goto d
g:
	A = z
	goto h
i:
	q = A
	goto j
a:
	return
q:
	m.ExcPending = 0
	m.G0 = b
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
func Fn45811(m *base.Module, l0 int32) {
	a := m.M
	var K, L, c, N, O, g, P, Q, R, S, q, r, h, T, s, d i
	var U, V, W, X, Y, Z, aa, ab, t, ac, ad, w, ae, af, ag, ah i
	var l, e, ai, x, aj, ak, y, z, al, A, n, am, C, D, E, o i
	var an, F, ao, ap, aq, ar, G, f, H, as, at, au, av, aw, ax i
	var ay, az j
	_, _ = K, av
	K = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 7105633
	N = Fn9478(m, c+44)
	a = m.M
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 11018144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(O)
	ay = *J(p.Add(a, k[73]))
	*J(p.Add(a, v(u(c))+24)) = ay
	az = *J(p.Add(a, k[74]))
	*J(p.Add(a, v(u(c))+16)) = az
	g = Fn9478(m, c+16)
	a = m.M
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18385180, 1))))
	if P != 0 {
		goto d
	}
	Q = Fn52159(m, 18385184, 0, 14000)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	S = 1
	*B(p.Add(a, k[75])) = b(S)
d:
	q = 1
	r = N + q
	h = *I(p.Add(a, k[1]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	s = l0 + -1
f:
	d = s + 1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+q+U)), 0, 1))))
	if V&8 != 0 {
		s = d
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i, i) i)(m, h, d, r, c+44, r, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18385188, 4)))
	t = i(u(ab+31)>>3) & 536870908
	if t == aa {
		goto b
	}
	ac = *I(p.Add(a, k[76]))
	base.MemoryFill(m, ac, i(255), t)
b:
	m.G0 = c + 48
	return
e:
	au = *I(p.Add(a, k[77]))
	av = Fn9405(m, 1558775, 53, 1, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn9259(m, 1)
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
g:
	ad = 0
	w = *I(p.Add(a, k[1]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i, i, i) i)(m, w, d, g, c+16, g, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		n = d
		goto h
	}
	l = -40
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[78]))), 0, 4)))
	if 13999 < u(e) {
		goto c
	}
	if 4294966295 < u(e+-3000) {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18385184, 4)))
	x = ai + i(u(e)>>3)
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ak = i(j(aj) | j(i(1)<<(uint(e&7)%32)))
	*B(p.Add(a, u(x))) = b(ak)
c:
	y = l + 4
	if y != 0 {
		l = y
		goto i
	}
	z = g + 1
	al = Fn9478(m, d)
	a = m.M
	if u(z) < u(al) {
		goto j
	}
	A = 0
k:
	n = d + A
h:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if am == 0 {
		goto b
	}
	C = n
l:
	D = 0
	E = Fn52295(m, C, 10, D, 2147483647, c+12)
	a = m.M
	if E == D {
		goto b
	}
	o = *I(p.Add(a, v(u(c))+12))
	if 13999 < o {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18385184, 4)))
	F = an + i(u(o)>>3)
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ap = i(j(ao) | j(i(1)<<(uint(o&7)%32)))
	*B(p.Add(a, u(F))) = b(ap)
m:
	aq = *I(p.Add(a, k[1]))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 36, 4)))
	G = E + -1
n:
	f = G + 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if H == 0 {
		goto o
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar+1+H)), 0, 1))))
	if as&4 == 0 {
		G = f
		goto n
	}
o:
	at = i(*B(p.Add(a, u(f))))
	if at != 0 {
		C = f
		goto l
	}
	goto b
j:
	A = z
	goto k
}
func Fn45944(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var ag, ah, d, N, ai, aj, O, ak, P, al, Q, am, an, ao, R, l i
	var g, ap, S, r, T, s, aq, ar, c, as, at, t, V, au, w, W i
	var e, X, x, av, aw, ax, Y, f, ay, y, z, az, aA, A, Z, n i
	var aa, C, ab, D, aB, E, F, aC, G, H, ac, aD, aE, aF, aG, aH i
	var aI, ad, o, h, aJ, ae, K, af, L, aK, aL, aM, aN i
	var aO j
	_, _, _, _, _, _, _ = ai, am, ar, aD, aG, aL, aM
	ag = 0
	ah = m.G0
	d = ah - 32
	m.G0 = d
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	ai = Fn9563(m, N+4, ag)
	a = m.M
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aj)
	O = l0 + 8
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	P = Fn44932(m, O, ak+168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	Q = 0
	am = Fn44923(m, O, d+28, Q, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	R = *I(p.Add(a, k[79]))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ao)
	l = R + 4
j:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	S = 0
	r = g & 2147483647
	if r == 1 {
		goto k
	}
	T = g + -1
l:
	if r == 2147483647 {
		goto m
	}
	s = T
n:
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(g), base.Ui32(s)))
	if g != aq {
		goto j
	}
	if s != 0 {
		goto c
	}
	if ap != 0 {
		goto o
	}
	if -1 < g {
		goto c
	}
o:
	ar = Fn9368(m, l, r)
	a = m.M
c:
	c = Fn9626(m, d+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = 0
	V = Fn64572(m, at, 65536, t, t)
	a = m.M
	if V == t {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 3
p:
	au = *I(p.Add(a, u(c)))
	w = 0
	W = Fn64572(m, au, 2, w, w)
	a = m.M
	if W == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 10377
q:
	e = 49
r:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[80]))), 0, 1))))
	if X == 47 {
		goto d
	}
	if X == 92 {
		goto d
	}
	e = e + -1
	goto r
e:
	m.G0 = d + 32
	return P
s:
	aM = Fn9629(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn9058(m, ac)
	a = m.M
	goto e
i:
	aI = 0
	ad = *I(p.Add(a, k[79]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(aI)
	o = ad + 4
t:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ae = 0
	K = h & 2147483647
	if K == 1 {
		goto u
	}
	af = h + -1
v:
	if K == 2147483647 {
		goto w
	}
	L = af
x:
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(h), base.Ui32(L)))
	if h != aK {
		goto t
	}
	if L != 0 {
		goto f
	}
	if aJ != 0 {
		goto y
	}
	if -1 < h {
		goto f
	}
y:
	aL = Fn9368(m, o, K)
	a = m.M
f:
	goto e
a:
	return 0
k:
	T = S
	goto l
m:
	s = S
	goto n
d:
	x = 0
	if (e+-3)&-5 != 17 {
		f = x
		goto b
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[81]))), 0, 1))))
	if av != 112 {
		f = x
		goto b
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[82]))), 0, 1))))
	if aw != 108 {
		f = x
		goto b
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[83]))), 0, 1))))
	if ax == 95 {
		goto z
	}
	Y = 0
A:
	f = Y
b:
	if f == 0 {
		goto g
	}
	ay = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, ay, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = f
	az = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = az
g:
	aA = *I(p.Add(a, u(c)))
	A = 0
	Z = Fn64572(m, aA, 128, A, A)
	a = m.M
	if Z == A {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 199
B:
	n = 45
C:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[83]))), 0, 1))))
	if aa == 47 {
		goto h
	}
	if aa == 92 {
		goto h
	}
	C = -1
	ab = n + C
	if ab != C {
		n = ab
		goto C
	}
	D = C
D:
	aB = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aB, 64, E, E)
	a = m.M
	if F == E {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 44 - D
	*I(p.Add(a, u(F))) = D + 506420
E:
	aC = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aC, 256, G, G)
	a = m.M
	if H == G {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 20
	*I(p.Add(a, u(H))) = 369067
F:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, u(d))) = ac
	aD = Fn9627(m, c, 10377, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto G
	}
	goto s
z:
	Y = 305676
	goto A
G:
	aF = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aG = Fn9629(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
h:
	D = n
	goto D
u:
	af = ae
	goto v
w:
	L = ae
	goto x
}
func Fn46051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, z, A, B, l, g, c, C, D, n, o, E, F, G, H i
	var d, e, K, L, N, O, P, Q, R, S, T, h, k, q, r, U i
	var V, W, X, s, Y, Z, aa, ab, ac, ad, ae, af, ag, f, t, w i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var x, ar j
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	z = Fn48002(m, l3, l4, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 28, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	*I(p.Add(a, v(u(c))+4)) = 11066220
	*I(p.Add(a, u(c))) = 11066112
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = (V-W)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46054(m, l0, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = Fn47997(m, ac, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
h:
	Fn46052(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto j
	}
	ah = Fn47998(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9018(m, ah, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	m.T0[ak].(func(*base.Module, i))(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return f
a:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	m.T0[ap].(func(*base.Module, i))(m, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto m
	}
	E = Fn47998(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9018(m, E, 12)
	a = m.M
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	d = H
n:
	if d == G {
		goto o
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = d + 4
		goto n
	}
p:
	Fn46052(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 1
	goto c
f:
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
o:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	q = 0
	if h == k {
		goto q
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
r:
	Fn46053(m, k, h, b+12, r, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = q
	goto c
q:
	r = q
	goto r
i:
	ag = *I(p.Add(a, v(u(b))+4))
	g = ag
	goto d
	goto b
}
func Fn46068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, g, c, B, C, n, o, D, E, F, G i
	var d, e, H, J, K, L, N, O, P, Q, R, h, k, q, r, S i
	var T, U, V, W, X, Y, Z, aa, ab, s, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, f, t, w, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw j
	_ = T
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12))) = 0
	y = Fn48002(m, l3, l4, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
	A = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA32(m, u(A), 8, 12)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 208, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	T = Fn49835(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
g:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = c
	W = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(Y), 92, 96)))
	m.T0[Z].(func(*base.Module, i, i))(m, c, (W-X)>>2+1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn46071(m, l0, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA32(m, u(ac), 24, 28)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto i
	}
	ag = *I(p.Add(a, v(u(b))+8))
	ah = Fn47997(m, ag, b+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto j
	}
i:
	Fn46069(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto k
	}
	al = Fn47998(m, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn9018(m, al, 12)
	a = m.M
k:
	if l4 == 0 {
		goto l
	}
	an = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA32(m, u(an), 12, 16)))
	m.T0[ao].(func(*base.Module, i))(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
l:
	m.G0 = b + 16
	return f
a:
	aq = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if l4 == 0 {
		goto m
	}
	as = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA32(m, u(as), 12, 16)))
	m.T0[at].(func(*base.Module, i))(m, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
m:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto n
	}
	D = Fn47998(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9018(m, D, 12)
	a = m.M
n:
	F = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	G = *I(p.Add(a, u(l0)))
	d = G
o:
	if d == F {
		goto p
	}
	e = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA32(m, u(H), 32, 36)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto q
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, base.MemoryEA32(m, u(N), 16, 20)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = d + 4
		goto o
	}
q:
	Fn46069(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = l5
	q = 0
	if h == k {
		goto r
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
s:
	Fn46070(m, k, h, b+12, r, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
	goto c
r:
	r = q
	goto s
h:
	V = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
j:
	ak = *I(p.Add(a, v(u(b))+4))
	g = ak
	goto d
	goto b
}
func Fn46083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, z, A, B, l, g, c, C, D, n, o, E, F, G, H i
	var d, e, K, L, N, O, P, Q, R, S, T, h, k, q, r, U i
	var V, W, X, s, Y, Z, aa, ab, ac, ad, ae, af, ag, f, t, w i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var x, ar j
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	z = Fn48002(m, l3, l4, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 28, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	*I(p.Add(a, v(u(c))+4)) = 11075864
	*I(p.Add(a, u(c))) = 11075764
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = (V-W)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46086(m, l0, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = Fn47997(m, ac, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
h:
	Fn46084(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto j
	}
	ah = Fn47998(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9018(m, ah, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	m.T0[ak].(func(*base.Module, i))(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return f
a:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	m.T0[ap].(func(*base.Module, i))(m, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto m
	}
	E = Fn47998(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9018(m, E, 12)
	a = m.M
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	d = H
n:
	if d == G {
		goto o
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = d + 4
		goto n
	}
p:
	Fn46084(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 1
	goto c
f:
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
o:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	q = 0
	if h == k {
		goto q
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
r:
	Fn46085(m, k, h, b+12, r, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = q
	goto c
q:
	r = q
	goto r
i:
	ag = *I(p.Add(a, v(u(b))+4))
	g = ag
	goto d
	goto b
}
func Fn46399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, c, d, x, e, y, f, z, A, C, D, E, F, G, H, J i
	var K, L, N, O, l, P, Q, o, R, T, U, V, g, W, X, Y i
	var Z, aa, ab, ac, ad, q, r, s, ae, af, ag, t, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, h, n, at, au i
	var av, aw, ax, ay, az j
	_, _, _, _, _ = X, ah, aj, ar, at
	w = m.G0
	c = w - 80
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = d
	base.MemoryFill(m, c+36, i(0), i(40))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = x
	*I(p.Add(a, v(u(d))+184)) = c + 32
	*I(p.Add(a, v(u(c))+28)) = 0
	e = Fn11138(m, c+16, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn11138(m, c+4, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = Fn46994(m, d, e, f, c+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < K {
		goto i
	}
	L = *I(p.Add(a, u(f)))
	Fn9058(m, L)
	a = m.M
i:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto j
	}
	O = *I(p.Add(a, u(e)))
	Fn9058(m, O)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	n = 1
e:
	at = Fn46843(m, c+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	m.G0 = c + 80
	return n
b:
	*B(p.Add(a, v(u(l0))+v(k[4]))) = b(q)
	*B(p.Add(a, v(u(l0))+v(k[84]))) = b(s)
	n = h
	goto e
a:
	aq = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn46843(m, c+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
f:
	return 0
d:
	G = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < H {
		goto l
	}
	J = *I(p.Add(a, u(e)))
	Fn9058(m, J)
	a = m.M
l:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
h:
	D = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < E {
		goto m
	}
	F = *I(p.Add(a, u(f)))
	Fn9058(m, F)
	a = m.M
m:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto d
k:
	l = *I(p.Add(a, v(u(c))+28))
	if l == 0 {
		n = 0
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-148)), 0, 4)))
	o = l + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = Fn11138(m, c+16, 453569)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn27109(m, U, g, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto n
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ac {
		goto o
	}
	ad = *I(p.Add(a, u(g)))
	Fn9058(m, ad)
	a = m.M
o:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))))
	r = 1
	*B(p.Add(a, v(u(l0))+v(k[4]))) = b(r)
	s = i(*B(p.Add(a, v(u(l0))+v(k[84]))))
	*B(p.Add(a, v(u(l0))+v(k[84]))) = b(r)
	ae = *I(p.Add(a, v(u(c))+28))
	af = Fn47000(m, d, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af == 0 {
		goto p
	}
	t = 1
	if l4 == 0 {
		h = t
		goto b
	}
	ah = Fn28317(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = Fn28314(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	h = t
	goto b
n:
	Z = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aa {
		goto q
	}
	ab = *I(p.Add(a, u(g)))
	Fn9058(m, ab)
	a = m.M
q:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
g:
	h = an
	goto b
c:
	ap = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))) = b(q)
	*B(p.Add(a, v(u(l0))+v(k[84]))) = b(s)
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
p:
	if l4 == 0 {
		h = 0
		goto b
	}
	al = Fn28316(m, l0, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		h = 1
		goto b
	}
	an = Fn28312(m, l0, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn46733(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, e, z, d, A, k, l, n, o, C, D, E, F, G i
	var f, g, c, H, J, K, h, L, q, N, r, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, s, ad, ae, t, af, ag, ah i
	var w, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az i
	var aA, aB, aC j
	_, _, _, _, _, _, _, _ = z, L, T, ai, ap, as, aw, ay
	x = m.G0
	b = x - 688
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	z = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	d = l2
f:
	A = *I(p.Add(a, v(u(l2))+4))
	if e < 0 {
		goto g
	}
	k = e
h:
	if k == 0 {
		g = d
		goto d
	}
	l = 0
	n = d
i:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, o, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = n + F
	if f == d+k {
		g = f
		goto d
	}
	if u(l) < 15 {
		l = l + 1
		n = f
		goto i
	}
	g = f
d:
	c = Fn23158(m, b+540)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn46672(m, b+16, d, g, g-d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	L = base.B2i32(h < 0)
	if h < 0 {
		goto j
	}
	q = b + 16
k:
	N = *I(p.Add(a, v(u(b))+20))
	if h < 0 {
		goto l
	}
	r = h
m:
	O = Fn9639(m, c+8, q, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = Fn9639(m, O, 545311, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	T = Fn8127(m, Q, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	Y = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < Y {
		goto n
	}
	Z = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, Z)
	a = m.M
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	Fn23159(m, b, c+12, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab < 0 {
		goto o
	}
	s = l3
p:
	ad = *I(p.Add(a, u(b)))
	ae = i(*S(p.Add(a, v(u(b))+11)))
	if ae < 0 {
		goto q
	}
	t = b
r:
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18385852, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385863, 1))))
	if ah < af {
		goto s
	}
	w = 18385852
t:
	ai = Fn26991(m, b+16, 512, s, t, w, 0, b+15)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto u
	}
	an = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < an {
		goto v
	}
	ao = *I(p.Add(a, u(b)))
	Fn9058(m, ao)
	a = m.M
v:
	ap = Fn11138(m, l0, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	au = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < au {
		goto w
	}
	av = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, av)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	aw = Fn8423(m, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn8075(m, c+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = b + 688
	return
e:
	d = y
	goto f
g:
	k = A
	goto h
a:
	return
b:
	ar = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn23160(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
c:
	V = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < W {
		goto x
	}
	X = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, X)
	a = m.M
x:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
j:
	q = K
	goto k
l:
	r = N
	goto m
u:
	ak = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < al {
		goto y
	}
	am = *I(p.Add(a, u(b)))
	Fn9058(m, am)
	a = m.M
y:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
o:
	s = aa
	goto p
q:
	t = ad
	goto r
s:
	w = ag
	goto t
}
func Fn47499(m *base.Module, l0 int32) {
	a := m.M
	var V, d, W, X, Y, Z, e, aa, ab, l, G, ac, n, H, f, K i
	var o, ad, ae, af, L, g, ag, q, r, ah, ai, s, N, h, O, t i
	var P, w, aj, x, y, ak, z, A, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, C, Q, D, R, c, E, ax, ay, az, aA, aB, F i
	var T, aC, U i
	var aD, aE j
	_, _, _, _, _, _ = W, al, ao, ar, at, av
	V = m.G0
	d = V - 64
	m.G0 = d
	W = Fn47485(m, d+28, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	Fn47495(m, l0, d+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	if Z == 0 {
		goto d
	}
	e = Fn9626(m, d+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = 0
	G = Fn64572(m, ab, 65536, l, l)
	a = m.M
	if G == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 2
h:
	ac = *I(p.Add(a, u(e)))
	n = 0
	H = Fn64572(m, ac, 2, n, n)
	a = m.M
	if H == n {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 10025
i:
	f = 0
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[85]))), 0, 1))))
	if K == 47 {
		goto e
	}
	if K == 92 {
		goto e
	}
	f = f + -1
	goto j
a:
	return
d:
	av = Fn47490(m, d+28)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+224))
	Q = *I(p.Add(a, v(u(l0))+228))
	if C == Q {
		U = C
		goto k
	}
	D = C
	R = Q
l:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c == 0 {
		F = R
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 11027536
	E = 1
	*B(p.Add(a, v(u(c))+80)) = b(E)
	*B(p.Add(a, v(u(c))+32)) = b(E)
	*B(p.Add(a, v(u(c))+8)) = b(E)
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < ax {
		goto n
	}
	ay = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, ay)
	a = m.M
n:
	*I(p.Add(a, v(u(c))+40)) = 11027476
	az = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < az {
		goto o
	}
	aA = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aA)
	a = m.M
o:
	Fn9018(m, c, 128)
	a = m.M
	aB = *I(p.Add(a, v(u(l0))+228))
	F = aB
m:
	T = D + 4
	if T != F {
		D = T
		R = F
		goto l
	}
	aC = *I(p.Add(a, v(u(l0))+224))
	U = aC
k:
	*I(p.Add(a, v(u(l0))+228)) = U
	m.G0 = d + 64
	return
p:
	at = Fn9629(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
b:
	aq = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ar = Fn47490(m, d+28)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
e:
	o = 0
	if f != -17 {
		g = o
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[86]))), 0, 1))))
	if ad != 112 {
		g = o
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[87]))), 0, 1))))
	if ae != 108 {
		g = o
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[88]))), 0, 1))))
	if af == 95 {
		goto q
	}
	L = 0
r:
	g = L
c:
	if g == 0 {
		goto f
	}
	ag = *I(p.Add(a, u(e)))
	q = 0
	r = Fn64572(m, ag, 512, q, q)
	a = m.M
	if r == q {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = g
	ah = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ah
f:
	ai = *I(p.Add(a, u(e)))
	s = 0
	N = Fn64572(m, ai, 128, s, s)
	a = m.M
	if N == s {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 155
s:
	h = 50
t:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[89]))), 0, 1))))
	if O == 47 {
		goto g
	}
	if O == 92 {
		goto g
	}
	t = -1
	P = h + t
	if P != t {
		h = P
		goto t
	}
	w = t
u:
	aj = *I(p.Add(a, u(e)))
	x = 0
	y = Fn64572(m, aj, 64, x, x)
	a = m.M
	if y == x {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 49 - w
	*I(p.Add(a, u(y))) = w + 510381
v:
	ak = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, ak, 256, z, z)
	a = m.M
	if A == z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 8
	*I(p.Add(a, u(A))) = 259016
w:
	al = Fn9627(m, e, 10025, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto x
	}
	goto p
q:
	L = 305676
	goto r
x:
	an = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ao = Fn9629(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
g:
	w = h
	goto u
}
func Fn51508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, c, q, r, s, t, w, x, y, z, A, B, C, D, E i
	var d, F, f, G, g, H, K, L, N, O, P, Q, R, e, T, h i
	var U, k, V, W, X, Y, Z, aa, l, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, n, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az i
	var aA, aB, aC, aD j
	_, _, _, _, _, _ = F, T, ag, ap, aw, ay
	o = m.G0
	b = o - 176
	m.G0 = b
	c = Fn23158(m, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = Fn9639(m, c+8, 1509680, 26)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, r, 1540746, 20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = Fn8119(m, t, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, y, 1536772, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9639(m, A, 1544531, 12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	F = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	f = l0 + 12
e:
	G = *I(p.Add(a, v(u(l0))+16))
	if d < 0 {
		goto f
	}
	g = d
g:
	H = Fn9639(m, C, f, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9639(m, H, 1536772, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9639(m, L, 1528814, 18)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn46547(m, b+12, l0+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	T = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	h = b + 12
i:
	U = *I(p.Add(a, v(u(b))+16))
	if e < 0 {
		goto j
	}
	k = e
k:
	V = Fn9639(m, O, h, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = Fn9639(m, V, 1536772, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn9639(m, X, 1547664, 19)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 60, 4)))
	aA = m.T0[ac].(func(*base.Module, i) j)(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn8127(m, Z, aA)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn9639(m, ae, 10485, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	al = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < al {
		goto l
	}
	am = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, am)
	a = m.M
l:
	n = 12
	Fn23159(m, b+n, c+n, b+175)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ar {
		goto m
	}
	as = *I(p.Add(a, u(l1)))
	Fn9058(m, as)
	a = m.M
m:
	aD = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l1))) = aD
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	au = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < au {
		goto n
	}
	av = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, av)
	a = m.M
n:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	aw = Fn8423(m, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = Fn8075(m, c+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	m.G0 = b + 176
	return
a:
	ao = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = Fn23160(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
c:
	return
d:
	f = E
	goto e
f:
	g = G
	goto g
b:
	ai = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < aj {
		goto o
	}
	ak = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, ak)
	a = m.M
o:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
h:
	h = R
	goto i
j:
	k = U
	goto k
}
func Fn52621(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var A, d, l, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, n, o, U, q, r, g, V, h, s, e, t, w, f, k, c i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, x, ag, y, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, z, av, aw, ax j
	_, _, _, _, _ = P, X, aa, ap, ar
	A = m.G0
	d = A - 192
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if l2 == 0 {
		goto d
	}
	if l != l2 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	m.T0[C].(func(*base.Module, i))(m, l3+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 192
	return
d:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))))
	if E != 0 {
		goto b
	}
	F = i(*B(p.Add(a, v(u(l0))+180)))
	if F&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = d + 16
	G = Fn52597(m, l0+8, d+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+196)) = l
	at = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if l1 != at {
		goto e
	}
	K = i(*B(p.Add(a, v(u(l0))+372)))
	if K != 0 {
		goto e
	}
	L = i(*B(p.Add(a, v(u(l0))+180)))
	if L&1 == 0 {
		goto f
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	m.T0[N].(func(*base.Module, i))(m, l3+24)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
f:
	*I(p.Add(a, v(u(d))+12)) = d + 16
	P = Fn52597(m, G, d+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(l0))+180)))
	if R != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+192))
	n = *I(p.Add(a, v(u(l0))+196))
	o = T + n
	U = *I(p.Add(a, v(u(l0))+200))
	q = U - n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = 0
	V = m.G0
	h = V - 16
	if q == g {
		f = g
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	e = base.I32_ctz(s ^ -1)
	if u(q) <= u(e) {
		f = g
		goto c
	}
	t = e + 1
	w = i(u(s) >> (uint(t) % 32))
	if e != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = w
	k = 1
h:
	if k != 0 {
		goto i
	}
	c = Fn43633(m, d+16, 273571, 244891, 39, 304227)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 0
	X = Fn8150(m, l0+16, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	ad = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, v(u(l0))+164))
	af = *I(p.Add(a, v(u(l0))+172))
	Fn9018(m, ae, af&2147483647)
	a = m.M
k:
	aw = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = aw
	x = 0
	*B(p.Add(a, v(u(c))+148)) = b(x)
	ag = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+176)) = ag
	ax = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+184)) = ax
	y = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = y
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 4))) = ah
	*B(p.Add(a, v(u(c))+159)) = b(x)
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 1))) = b(ai)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 4))) = ak
	*I(p.Add(a, v(u(c))+12)) = 9686584
	al = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = al
	am = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, v(u(c))+44))
	ao = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, an, ao&2147483647)
	a = m.M
l:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ap = Fn8423(m, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn8075(m, c+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
i:
	ac = *I(p.Add(a, v(u(l0))+196))
	*I(p.Add(a, v(u(l0))+196)) = ac + k
	goto b
c:
	k = f
	goto h
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, h+8, o+1, e)
m:
	au = *J(p.Add(a, v(u(h))+8))
	z = au << (uint(base.I64_extend_i32_u(i(u(e+8)>>4)-e+7)) % 64)
	if 4294967295 < v(z) {
		f = 0
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = w | base.I32_wrap_i64(z)
	f = t
	goto c
j:
	Z = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = Fn43635(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
}
func Fn53305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, c, A, an, C, D, ao, E, F, G, K, ap, L, l, N, aq i
	var n, O, P, ar, as, at, o, au, e, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, q, r, f, Q, R, S, aF, T, U, W, X, aG, Y i
	var s, Z, aH, aI, aa, d, ab, ac, t, aJ, w, x, y, ad, ae, aK i
	var af, z, ag, ah, ai, aL, aM, aj, aN, aO, aP, aQ i
	var ak, aR, al, aS, g j
	am = m.G0
	c = am - 16
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if A == 0 {
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if A == an {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	D = 6
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 1))))
	E = i(u(C)>>(uint(D)%32)) & 15
	if E != 0 {
		goto f
	}
	F = 16384
g:
	G = F & 130560
	K = ao<<16&-131072 | G
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = i(u(C)>>1) & 15
	if L != 0 {
		goto h
	}
	l = K & 16645632
	N = G
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(l)
	aq = i(u(l) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))) = b(aq)
	*I(p.Add(a, u(c))) = N | ap&-131072
	n = *I(p.Add(a, k[90]))
	if u(n) < 32769 {
		goto j
	}
	O = 4194304
k:
	if u(n) < 16385 {
		goto l
	}
	P = O
m:
	ar = base.I32_div_u_s(P, n)
	if u(l2) < u(ar) {
		goto n
	}
	ak = *J(p.Add(a, v(u(l0))+96))
	if ak == 0 {
		goto o
	}
	as = *I(p.Add(a, u(c)))
	e = as
	g = ak
b:
	if v(g) < v(base.I64_extend_i32_u(e&131071*l2)) {
		goto c
	}
n:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	aw = i(*B(p.Add(a, v(u(l1))+12)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	if av|aw|ax|ay == 0 {
		goto p
	}
	az = i(*B(p.Add(a, v(u(l1))+9)))
	aA = i(*B(p.Add(a, v(u(l1))+8)))
	aB = i(*B(p.Add(a, v(u(l1))+10)))
	aC = i(*B(p.Add(a, v(u(l1))+11)))
	if (az|aA|aB|aC)&255 != 0 {
		goto q
	}
p:
	aD = 0
	aE = *I(p.Add(a, k[90]))
	d = aE
	ab = aD
r:
	if u(d) < 32769 {
		goto s
	}
	ac = 4194304
t:
	if u(d) < 16385 {
		goto u
	}
	t = ac
v:
	aJ = base.I32_div_u_s(t, d)
	if u(t) < u(d) {
		ah = 0
		goto w
	}
	w = 0
	x = w
	y = w
	ad = w
x:
	ae = 2
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+24+i(u(y)>>(uint(ae)%32)))), 0, 1))))
	af = 1
	z = i(u(aK^-1)>>(uint(x&6)%32))&af + ad
	ag = y + af
	if u(ag) < u(aJ) {
		x = x + ae
		y = ag
		ad = z
		goto x
	}
	if u(l2) < u(z) {
		goto y
	}
	ah = z
w:
	ai = ah + l4
	if u(ai) <= u(l2) {
		aj = 1
		goto z
	}
	aL = Fn53316(m, l0, ai+-1, l1, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aj = aL
z:
	m.G0 = c + 16
	return aj
y:
	Fn58989(m, 366763, 509650, 3085)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1463430, 509650, 3080)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1437829, 509650, 3074)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1437865, 509650, 3073)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = i(512) << (uint(E) % 32)
	goto g
h:
	l = K | 131072
	N = i(512) << (uint(L) % 32) & 130048
	goto i
j:
	O = 2097152
	goto k
l:
	P = 1048576
	goto m
o:
	at = base.AtomicLoad32_8u(m, l0, i(33))
	if at != 1 {
		goto c
	}
	aR = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	if aR == 0 {
		goto c
	}
	o = *I(p.Add(a, u(c)))
	al = *J(p.Add(a, v(u(l0))+96))
	if al != 0 {
		e = o
		g = al
		goto b
	}
	au = base.AtomicLoad32_8u(m, l0, i(33))
	if au != 1 {
		e = o
		g = 0
		goto b
	}
	aS = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	e = o
	g = aS
	goto b
q:
	q = 8
	r = c + q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Q = 24
	R = 65280
	S = f<<(uint(Q)%32) | f&R<<(uint(q)%32) | (i(u(f)>>(uint(q)%32))&R | i(u(f)>>(uint(Q)%32)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	T = i(u(S)>>6) & 15
	if T != 0 {
		goto A
	}
	U = 16384
B:
	W = U & 130560
	X = aF<<16&-131072 | W
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = i(u(S)>>1) & 15
	if Y != 0 {
		goto C
	}
	s = X & 16645632
	Z = W
D:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(s)
	aH = i(u(s) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(aH)
	*I(p.Add(a, u(r))) = Z | aG&-131072
	aI = 0
	aa = *I(p.Add(a, k[90]))
	d = aa
	ab = (aI-aa)&l1 + 150
	goto r
A:
	U = i(512) << (uint(T) % 32)
	goto B
C:
	s = X | 131072
	Z = i(512) << (uint(Y) % 32) & 130048
	goto D
s:
	ac = 2097152
	goto t
u:
	t = 1048576
	goto v
a:
	return 0
}
func Fn53974(m *base.Module, l0 int32) {
	a := m.M
	var X, c, y, n, Y, Z, z, aa, ab, ac, ad, A, C, D, q, E i
	var s, ae, o, F, G, K, af, ag, r, L, f, N, ah, ai, O, aj i
	var P, Q, ak, al, am, d, t, g, R, S, an, ao, ap, T, V, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, w, aC, aD, x i
	var W, aE, aF, aG, l, e, aH, aI, aJ, aK, aL j
	_, _, _, _, _, _, _, _ = ae, ah, ak, an, aq, az, aC, aJ
	X = m.G0
	c = X - 1184
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y&1024 != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+32)) = y | 1024
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if Y != 0 {
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 49, 1))))
	if Z&1 != 0 {
		goto a
	}
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1176, 8))) = W
	z = 0
	*I(p.Add(a, v(u(c))+1168)) = z
	*J(p.Add(a, v(u(c))+1160)) = W
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8)))
	*J(p.Add(a, v(u(c))+1152)) = aE
	aF = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, v(u(c))+1144)) = aF
	aa = *I(p.Add(a, v(u(l0))+24))
	aG = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+16)) = aG
	*I(p.Add(a, v(u(c))+8)) = aa
	Fn53975(m, c+1160, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = 0
	ad = *I(p.Add(a, k[91]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 56, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C == ac {
		r = z
		goto d
	}
	D = A + 4
	q = C
	E = D
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ae = base.B2i32(s < 1)
	if s < 1 {
		goto f
	}
	o = q
g:
	if s < 1 {
		goto h
	}
	F = 0
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 4)))
	if G != 0 {
		q = G
		E = o
		goto e
	}
	K = 0
	if o == D {
		r = K
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if 1 < af {
		r = K
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = ag
d:
	L = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	N = c + 28
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, v(u(c))+8)) = l
	*I(p.Add(a, v(u(c))+548)) = f
	*J(p.Add(a, v(u(c))+540)) = l
	*I(p.Add(a, v(u(c))+12)) = N
	ah = 20
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	O = 1
	aj = ai + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(aj))
	P = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	Q = c + 572
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, v(u(c))+552)) = l
	*I(p.Add(a, v(u(c))+1092)) = f
	*J(p.Add(a, v(u(c))+1084)) = l
	*I(p.Add(a, v(u(c))+556)) = Q
	ak = 564
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	am = al + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(am))
	*I(p.Add(a, v(u(c))+1100)) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = f
	d = c + 8
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	R = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	S = c + 572
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(R))) = S
	an = 556
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ap = ao + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ap))
	*J(p.Add(a, u(d))) = e
	T = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	V = c + 28
	*I(p.Add(a, v(u(d))+4)) = V
	*I(p.Add(a, u(T))) = V
	aq = 12
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	as = ar + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(as))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aH = *J(p.Add(a, v(u(n))+8))
	Fn53900(m, r, aH, c+1144, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn57561(m, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, k[92]))
	aI = *J(p.Add(a, v(u(c))+1128))
	aJ = Fn57512(m, av, aI, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	Fn53899(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	aC = Fn53157(m, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto j
	}
	x = *I(p.Add(a, v(u(c))+1160))
	if x == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1164)) = x
	Fn9058(m, x)
	a = m.M
a:
	m.G0 = c + 1184
	return
c:
	aB = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4)))
	if w == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = w
	Fn9058(m, w)
	a = m.M
k:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
j:
	return
f:
	o = E
	goto g
h:
	F = 4
	goto i
b:
	ay = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn53157(m, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto c
}
func Fn54008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, n, Z, t, aa, w, ab, x, d, y, ac, ad, z i
	var ae, af, f, ag, g, ah, ai, aj, ak, al, am, an, o, ao, ap, aq i
	var ar, h, as, at, au, av, aw, ax, ay i
	var az, A, C, q, D, aA, e, E, r, F, c, G, H, l, K, L j
	var N, O, P, s, aB, Q, R, aC, S, T, aD, aE, aF j
	_, _, _, _ = ae, al, aw, aE
	W = m.G0
	b = W - 80
	m.G0 = b
	if l1 != 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 148
	*I(p.Add(a, v(u(b))+48)) = 501622
	az = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+32)) = az
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, X, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	A = base.I64_extend_i32_u(l0) | -4294967296
	C = 0
	n = 14870720
	q = C
	D = C
j:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(A)>>(uint(q)%64)))&255<<6)), 0, 8)))
	e = aA ^ D
	E = q + 8
	if E != 64 {
		n = n + 8
		q = E
		D = e
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 44, 4)))
	Fn52871(m, b+56, t+16, b+79)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = b + 16
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	F = 0
	c = 32
	G = j(v(e) >> (uint(c) % 64))
	H = j(v(r) >> (uint(c) % 64))
	l = 4294967295
	K = e & l
	L = r & l
	N = K * L
	O = j(v(N)>>(uint(c)%64)) + K*H
	P = O&l + G*L
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = F*r + F*e + G*H + j(v(O)>>(uint(c)%64)) + j(v(P)>>(uint(c)%64))
	*J(p.Add(a, u(w))) = P<<(uint(c)%64) | N&l
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	s = *J(p.Add(a, v(u(b))+56))
	aB = *J(p.Add(a, v(u(b))+24))
	Q = e - s*aB
	if v(Q) < v(s) {
		goto k
	}
	R = s
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ab+base.I32_wrap_i64(Q-R)<<2)), 0, 4)))
	if x == 0 {
		goto c
	}
	d = x
m:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if aC == A {
		goto n
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	if y == 0 {
		goto c
	}
	d = y
	goto m
b:
	m.G0 = b + 80
	return
d:
	if l2 != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 5987
	*I(p.Add(a, v(u(b))+40)) = 505635
	aF = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = aF
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, ao, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn53918(m, o, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	h = *I(p.Add(a, k[93]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(ar))
	as = base.AtomicLoad32_8u(m, h, i(28))
	if as != 1 {
		goto b
	}
	at = 0
	base.AtomicStore32_8(m, h, i(28), at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[94])) = ax + 1
	goto b
e:
	if l2 != 0 {
		goto f
	}
	ag = 0
	g = *I(p.Add(a, k[93]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(ag))
	ah = base.AtomicLoad32_8u(m, g, i(28))
	if ah != 1 {
		goto f
	}
	ai = 0
	base.AtomicStore32_8(m, g, i(28), ai)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[94])) = am + 1
f:
	if f == 0 {
		goto b
	}
	Fn53890(m, f, l2, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = f
	goto d
c:
	f = 0
	goto e
h:
	Fn53890(m, l1, l2, 0)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		o = l1
		goto d
	}
a:
	return
k:
	R = 0
	goto l
n:
	ac = 0
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if ad&16 == ac {
		goto g
	}
	z = 0
	ae = 18427480
	S = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, z, i(18427480), 8)))))
	T = S + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, z, i(18427480), 8))), v(T))
	aD = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if S < aD {
		goto g
	}
	*J(p.Add(a, k[95])) = T
g:
	aE = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8))), base.Ui64(j(1))))
	f = d
	goto e
o:
	Fn53918(m, o, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn55536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, A, C, n, D, o, E, e, F, G, H, J, K, L i
	var N, f, O, P, Q, R, S, T, V, W, g, X, Y, Z, aa, ab i
	var ac, h, ad, ae, af, ag, ah, ai, l, k, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, q, r, av, aw, ax, s, t, ay, az, aA i
	var w, x, aB, d i
	var aC, aD, aE, aF, aG j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, K, P, S, Y, ab, ae, ah, ak, an, ap, ar, at, aw, az
	y = m.G0
	c = y - 160
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z+C<<2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(n != 0))
	D = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if o == 0 {
		goto c
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(6288), 4)))))
	if E == 0 {
		goto c
	}
	e = Fn52838(m, c+8, 3, 13457)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	G = Fn9639(m, e+4, 466766, 45)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	az = Fn59015(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 1317
	x = 0
	Fn52178(m, w, x, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = w
b:
	m.G0 = c + 160
	return d
c:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18409552), 4)))))
	if N != 2 {
		goto e
	}
	f = Fn52838(m, c+8, 3, 13457)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	P = Fn9639(m, f+4, 881943, 52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	aw = Fn59015(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = 3633
	t = 0
	Fn52178(m, s, t, t)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		d = s
		goto b
	}
a:
	return 0
d:
	J = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59015(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
e:
	V = i(*B(p.Add(a, u(l2))))
	if V != 1 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if W == 4 {
		goto h
	}
	g = Fn52838(m, c+8, 3, 13457)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	Y = Fn9639(m, g+4, 466766, 45)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	at = Fn59015(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = 1317
	r = 0
	Fn52178(m, q, r, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = q
	goto b
f:
	R = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn59015(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
j:
	ar = Fn59015(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = 0
	goto b
h:
	l = 0
	if l1 == l {
		d = l
		goto b
	}
	k = Fn52838(m, c+8, 3, 11975)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	ak = Fn9639(m, k+4, 68129, 40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto k
	}
	ap = Fn59015(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = l
	goto b
g:
	h = Fn52838(m, c+8, 3, 13457)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	ae = Fn9639(m, h+4, 315337, 30)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	goto j
i:
	aa = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = Fn59015(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
l:
	ag = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn59015(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
k:
	am = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = Fn59015(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
}
func Fn55664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var ah, c, n, G, ai, K, L, N, O, aj, P, r, Q, ak, al, s i
	var d, R, S, f, t, T, U, V, w, W, am, an, o, x, X, y i
	var Y, ao, ap, aq, z, e, ar, Z, as, q, A, C, aa, ab, at, au i
	var av, aw, g, ac, ax, ad, ay, ae, az, aA, aB, D, aC, aD, aE, af i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, ag, E i
	var F, l, aO j
	_, _, _, _, _ = au, aD, aG, aJ, aM
	ah = m.G0
	c = ah - 224
	m.G0 = c
	n = c + 216
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+222)), 0, 1))))
	K = i(u(G)>>6) & 15
	if K != 0 {
		goto g
	}
	L = 16384
h:
	N = L & 130560
	O = ai<<16&-131072 | N
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = i(u(G)>>1) & 15
	if P != 0 {
		goto i
	}
	r = O & 16645632
	Q = N
j:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(r)
	ak = i(u(r) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+222)), 0, 1))) = b(ak)
	*I(p.Add(a, u(n))) = Q | aj&-131072
	al = *I(p.Add(a, u(n)))
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 8))) = F
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = s
	*J(p.Add(a, v(u(c))+204)) = F
	*B(p.Add(a, v(u(c))+184)) = b(s)
	*J(p.Add(a, v(u(c))+176)) = 2207613190656
	*J(p.Add(a, v(u(c))+188)) = F
	d = al & 131071
	if u(l3) < u(d) {
		E = s
		goto c
	}
	R = c + 20
	S = m.G4
	f = l2
	t = l3
	l = l5
	T = 0
k:
	if u(t) <= 1 {
		goto l
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 2))))
	V = 8
	w = (U<<(uint(V)%32) | i(u(U)>>(uint(V)%32))) & 65535
	switch w + -14 {
	case 0, 2:
		goto m
	default:
		o = T
	}
n:
	if u(o) < u(d) {
		goto o
	}
	x = d
p:
	if w == 16 {
		goto q
	}
	X = d
r:
	if w == 14 {
		goto s
	}
	y = X
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 0
	if l != 0 {
		goto u
	}
	Y = d
v:
	ao = Fn57613(m, c+176, 411604, l4, f, l, Y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 10 {
		goto w
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	z = *I(p.Add(a, u(S)))
	e = c + 16
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ar)
	Z = z + -120
	if 89 < u(Z) {
		goto x
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 11141184, 4)))
	q = e
	A = as
	C = 127
y:
	if C == 0 {
		goto z
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aa)
	ab = 1
	if aa != 0 {
		q = q + ab
		A = A + ab
		C = C + -1
		goto y
	}
d:
	av = i(*B(p.Add(a, u(e))))
	if av == 0 {
		goto A
	}
	aw = Fn9471(m, e, 276951)
	a = m.M
	if aw != 0 {
		goto e
	}
A:
	g = 0
B:
	ac = e + g
	if 127 == g {
		goto C
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[96]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ax)
	ad = g + 1
	if ad != 14 {
		g = ad
		goto B
	}
e:
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = z
	*I(p.Add(a, u(c))) = aq
	ae = 1026
	Fn52178(m, ae, 0, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = ae
c:
	m.G0 = c + 224
	return E
g:
	L = i(512) << (uint(K) % 32)
	goto h
i:
	r = O | 131072
	Q = i(512) << (uint(P) % 32) & 130048
	goto j
D:
	E = 0
	goto c
b:
	ag = t - d
	if u(d) <= u(ag) {
		f = f + d
		t = ag
		l = l + base.I64_extend_i32_u(d)
		T = o
		goto k
	}
	goto D
E:
	aM = Fn59015(m, D)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
l:
	Fn58989(m, 1068929, 503172, 1268)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+33)), 0, 1))))
	o = (W + (am<<8 | an) + 37) & (0 - W)
	goto n
o:
	x = o
	goto p
q:
	X = x
	goto r
s:
	y = x
	goto t
w:
	if l == 0 {
		goto b
	}
	if y == d {
		goto b
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if aA&1 == 0 {
		goto b
	}
	aB = 0
	*B(p.Add(a, v(u(l1))+21)) = b(aB)
	D = Fn52838(m, c+16, 3, 11979)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150376
	aD = Fn9639(m, R, 1545068, 41)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	aF = Fn9478(m, af)
	a = m.M
	aG = Fn9639(m, R, af, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	goto E
u:
	Y = y
	goto v
a:
	return 0
x:
	au = Fn9475(m, z, e, 128)
	a = m.M
	goto d
z:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(at)
	goto d
C:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ay)
	goto e
f:
	aI = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59015(m, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
}
func Fn56020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, K, o, q, e, L, d, N, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, aa, ab, ac, r, ad, s, c, ae, t, af, ag i
	var ah, ai, aj, ak, al, am, w, an, ao, x, ap, f, aq, k, ar, y i
	var z, A, as, at, l, n, au, C, D, E, av, aw, F, ax, ay, az i
	var aA, aB, G, aC, g i
	var aD j
	_, _, _, _, _, _, _ = N, P, R, T, V, Y, aA
	J = m.G0
	b = J - 688
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = l2
	Fn56006(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if q != 0 {
		goto d
	}
	e = Fn52838(m, b+32, 2, 12419)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	d = e + 4
	N = Fn9639(m, d, 1475730, 20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn8119(m, d, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn9639(m, d, 1409934, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = Fn8119(m, d, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn9639(m, d, 478979, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	aA = Fn59015(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+504))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	*I(p.Add(a, v(u(G))+16)) = aC & -5
	g = 1
c:
	m.G0 = b + 688
	return g
a:
	return 0
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	ab = Fn54278(m, q, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+504))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if ab != 0 {
		goto e
	}
	s = 0
f:
	*I(p.Add(a, v(u(r))+16)) = ad&-5 | s
	c = *I(p.Add(a, v(u(l0))+504))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ae&4 != 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(c))+8))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 33, 1))))
	if af&4 == 0 {
		goto h
	}
	ag = *I(p.Add(a, v(u(t))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	Fn52825(m, b+32, 655, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	ak = *I(p.Add(a, v(u(l0))+504))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, v(u(b))+16)) = am
	*I(p.Add(a, v(u(b))+20)) = b + 32
	w = 180
	Fn25222(m, aj, 1, w, 1414476, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = w
	goto c
b:
	X = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = Fn59015(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
e:
	s = 4
	goto f
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if f == 0 {
		goto i
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if aq == 0 {
		goto j
	}
	k = *I(p.Add(a, v(u(c))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	y = 10
	z = 1023
	A = i(u(ar)>>(uint(y)%32)) & z
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(A)
	*H(p.Add(a, v(u(f))+2)) = h(A)
	as = *I(p.Add(a, v(u(k))+40))
	Fn53946(m, f, k, i(u(as)>>(uint(y)%32))&z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+88))
	n = *I(p.Add(a, v(u(c))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	C = 10
	D = 1023
	E = i(u(au)>>(uint(C)%32)) & D
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))) = h(E)
	*H(p.Add(a, v(u(l))+2)) = h(E)
	av = *I(p.Add(a, v(u(n))+40))
	Fn53946(m, l, n, i(u(av)>>(uint(C)%32))&D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	Fn52891(m, l0, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = F
	goto c
h:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	x = 159
	Fn25222(m, ao, 1, x, 51199, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = x
	goto c
j:
	Fn58989(m, 206553, 504723, 1760)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 206589, 504723, 1759)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aH, J, K, aI, aJ, L, aK, aL, aM, N, aN, aO, k, aP, aQ, aR i
	var O, aS, aT, aU, P, aV, aW, l, aX, aY, n, aZ, Q, a0, o, a1 i
	var R, a2, b, a3, c, T, U, V, q, W, a4, a5, X, Y, a6, a7 i
	var Z, a8, a9, ba, aa, bb, bc, r, bd, be, bf, ab, bg, bh, bi, ac i
	var bj, bk, s, bl, bm, t, bn, ad, bo, w, bp, ae, bq, d, br, e i
	var af, ag, ah, x, ai, bs, bt, aj, ak, bu, bv, al, bw, bx, by, am i
	var bz, bA, y, bB, bC, bD, an, bE, bF, bG, ao, bH, bI, z, bJ, bK i
	var A, bL, ap, bM, B, bN, aq, bO, f, bP, g, ar, as, at, C, au i
	var bQ, bR, av, aw, bS, bT, ax, bU, bV, bW, ay, bX, bY, D, bZ, b0 i
	var b1, az, b2, b3, b4, aA, b5, b6, E, b7, b8, F, b9, aB, ca, G i
	var cb, aC, cc, h, cd, j, aD, aE, aF, H, aG, ce, cf i
	_, _, _, _, _, _, _, _ = aZ, a1, bn, bp, bL, bN, b9, cb
	Fn56283(m, l0, l1, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	L = m.T0[aJ].(func(*base.Module, i) i)(m, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-48)), 0, 4)))
	N = L + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	k = m.T0[aO].(func(*base.Module, i) i)(m, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	O = m.T0[aR].(func(*base.Module, i) i)(m, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	P = O + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	l = m.T0[aW].(func(*base.Module, i) i)(m, P)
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
	Q = k
h:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	a1 = base.B2i32(o < 0)
	if o < 0 {
		goto i
	}
	R = l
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
	T = c
p:
	U = Fn9463(m, Q, R, T)
	a = m.M
	if U != 0 {
		q = U
		goto c
	}
	if c == b {
		q = 0
		goto c
	}
	if u(c) < u(b) {
		goto q
	}
	V = 1
r:
	q = V
c:
	W = 0
	if -1 < base.I32_extend8_s(base.B2i32(W < q)-base.B2i32(q < W)) {
		goto b
	}
	a4 = *I(p.Add(a, u(l3)))
	a5 = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = a5
	*I(p.Add(a, u(l4))) = a4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Y = *I(p.Add(a, u(l3)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	Z = m.T0[a7].(func(*base.Module, i) i)(m, Y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+-48)), 0, 4)))
	aa = Z + ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 20, 4)))
	r = m.T0[bc].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	ab = m.T0[bf].(func(*base.Module, i) i)(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh+-48)), 0, 4)))
	ac = ab + bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	s = m.T0[bk].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	bn = base.B2i32(t < 0)
	if t < 0 {
		goto s
	}
	ad = r
t:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	bp = base.B2i32(w < 0)
	if w < 0 {
		goto u
	}
	ae = s
v:
	bq = *I(p.Add(a, v(u(s))+4))
	if w < 0 {
		goto w
	}
	d = w
x:
	br = *I(p.Add(a, v(u(r))+4))
	if t < 0 {
		goto y
	}
	e = t
z:
	if u(d) < u(e) {
		goto A
	}
	af = e
B:
	ag = Fn9463(m, ad, ae, af)
	a = m.M
	if ag != 0 {
		x = ag
		goto d
	}
	if e == d {
		x = 0
		goto d
	}
	if u(e) < u(d) {
		goto C
	}
	ah = 1
D:
	x = ah
d:
	ai = 0
	if -1 < base.I32_extend8_s(base.B2i32(ai < x)-base.B2i32(x < ai)) {
		goto b
	}
	bs = *I(p.Add(a, u(l2)))
	bt = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = bt
	*I(p.Add(a, u(l3))) = bs
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, u(l2)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 20, 4)))
	al = m.T0[bv].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+-48)), 0, 4)))
	am = al + by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 20, 4)))
	y = m.T0[bA].(func(*base.Module, i) i)(m, am)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 20, 4)))
	an = m.T0[bD].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+-48)), 0, 4)))
	ao = an + bG
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 20, 4)))
	z = m.T0[bI].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	bL = base.B2i32(A < 0)
	if A < 0 {
		goto E
	}
	ap = y
F:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	bN = base.B2i32(B < 0)
	if B < 0 {
		goto G
	}
	aq = z
H:
	bO = *I(p.Add(a, v(u(z))+4))
	if B < 0 {
		goto I
	}
	f = B
J:
	bP = *I(p.Add(a, v(u(y))+4))
	if A < 0 {
		goto K
	}
	g = A
L:
	if u(f) < u(g) {
		goto M
	}
	ar = g
N:
	as = Fn9463(m, ap, aq, ar)
	a = m.M
	if as != 0 {
		C = as
		goto e
	}
	if g == f {
		C = 0
		goto e
	}
	if u(g) < u(f) {
		goto O
	}
	at = 1
P:
	C = at
e:
	au = 0
	if -1 < base.I32_extend8_s(base.B2i32(au < C)-base.B2i32(C < au)) {
		goto b
	}
	bQ = *I(p.Add(a, u(l1)))
	bR = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = bR
	*I(p.Add(a, u(l2))) = bQ
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, u(l1)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 20, 4)))
	ax = m.T0[bT].(func(*base.Module, i) i)(m, aw)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV+-48)), 0, 4)))
	ay = ax + bW
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 20, 4)))
	D = m.T0[bY].(func(*base.Module, i) i)(m, ay)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 20, 4)))
	az = m.T0[b1].(func(*base.Module, i) i)(m, av)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+-48)), 0, 4)))
	aA = az + b4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 20, 4)))
	E = m.T0[b6].(func(*base.Module, i) i)(m, aA)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	b9 = base.B2i32(F < 0)
	if F < 0 {
		goto Q
	}
	aB = D
R:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	cb = base.B2i32(G < 0)
	if G < 0 {
		goto S
	}
	aC = E
T:
	cc = *I(p.Add(a, v(u(E))+4))
	if G < 0 {
		goto U
	}
	h = G
V:
	cd = *I(p.Add(a, v(u(D))+4))
	if F < 0 {
		goto W
	}
	j = F
X:
	if u(h) < u(j) {
		goto Y
	}
	aD = j
Z:
	aE = Fn9463(m, aB, aC, aD)
	a = m.M
	if aE != 0 {
		H = aE
		goto f
	}
	if j == h {
		H = 0
		goto f
	}
	if u(j) < u(h) {
		goto aa
	}
	aF = 1
ab:
	H = aF
f:
	aG = 0
	if -1 < base.I32_extend8_s(base.B2i32(aG < H)-base.B2i32(H < aG)) {
		goto b
	}
	ce = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = cf
	*I(p.Add(a, u(l1))) = ce
b:
	return
a:
	return
g:
	Q = aY
	goto h
i:
	R = a0
	goto j
k:
	b = a2
	goto l
m:
	c = a3
	goto n
o:
	T = b
	goto p
q:
	V = -1
	goto r
s:
	ad = bm
	goto t
u:
	ae = bo
	goto v
w:
	d = bq
	goto x
y:
	e = br
	goto z
A:
	af = d
	goto B
C:
	ah = -1
	goto D
E:
	ap = bK
	goto F
G:
	aq = bM
	goto H
I:
	f = bO
	goto J
K:
	g = bP
	goto L
M:
	ar = f
	goto N
O:
	at = -1
	goto P
Q:
	aB = b8
	goto R
S:
	aC = ca
	goto T
U:
	h = cc
	goto V
W:
	j = cd
	goto X
Y:
	aD = h
	goto Z
aa:
	aF = -1
	goto ab
}
func Fn56346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, N, g, d, an, O, o, ao, ap, aq, ar, q, P, r, Q, s i
	var R, S, as, at, t, w, c, l, T, au, x, y, V, av, f, W i
	var aw, ax, z, X, ay, Y, az, aA, Z, aB, aa, aC, aD, aE, ab, A i
	var aF, aG, ac, ad, ae, C, af, D, ag, ah, ai, aH, aI, E, F, e i
	var G, aj, aJ, aK, aL, aM, aN, aO, n, ak, K, aP, aQ, aR, al, aS i
	var am, aT, aU, k, aV, aW, aX, aY, aZ j
	_, _ = aP, aQ
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 100, 4)))
	d = Fn59055(m, L, 1024, L)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	O = d + 16
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = am
	o = d + 24
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = ao
	*I(p.Add(a, u(O))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	aq = ap + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aq))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	ar = *I(p.Add(a, v(u(N))+52))
	q = i(u(ar)>>10) & 1023
	P = q * 20
	r = P + 28
	Q = (P + 35) & 65528
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	aT = j(*U(p.Add(a, v(u(s))+28)))
	if v(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(R)) <= v(aT) {
		t = s
		w = R
		goto d
	}
	S = Fn59052(m, d, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	t = S
	w = at
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = w + Q
	c = t + w
	if r == 0 {
		goto e
	}
	base.MemoryFill(m, c, i(0), r)
e:
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(l)
	*H(p.Add(a, v(u(c))+2)) = h(q)
	*H(p.Add(a, u(c))) = h(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	au = i(*H(p.Add(a, v(u(c))+2)))
	if au == l {
		goto f
	}
	x = 16
	y = 4
	V = 0
g:
	av = *I(p.Add(a, v(u(c))+8))
	f = av + x
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4))) = -1
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 1))) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 4))) = W
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 4)))
	z = ax + y
	X = z + 4
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Y = aw&-256 | ay
	*I(p.Add(a, u(f))) = Y
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = az
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+5)), 0, 2))))
	Z = aA<<8 | Y&-16776961
	*I(p.Add(a, u(f))) = Z
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(f))) = Z&-520093697 | aB&520093696
	aa = V + 1
	aC = i(*H(p.Add(a, v(u(c))+2)))
	if u(aa) < u(aC) {
		x = x + 20
		y = y + 24
		V = aa
		goto g
	}
f:
	Fn53947(m, c, T)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if aE&4 != 0 {
		goto h
	}
	ab = 10
i:
	A = i(u(aD) >> (uint(ab) % 32))
	aF = i(*B(p.Add(a, v(u(g))+32)))
	if aF&64 == 0 {
		ac = A
		goto j
	}
	aG = *I(p.Add(a, v(u(g))+36))
	ac = i(u(aG) >> 13)
j:
	ad = A & 1023
	ae = ad * 20
	C = ae + 28
	af = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	ah = (ae + 35) & 65528
	aU = j(*U(p.Add(a, v(u(D))+28)))
	if v(base.I64_extend_i32_u(ag)+base.I64_extend_i32_u(ah)) <= v(aU) {
		E = ag
		F = D
		goto k
	}
	ai = Fn59052(m, af, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	E = aI
	F = ai
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = E + ah
	e = F + E
	if C == 0 {
		goto l
	}
	base.MemoryFill(m, e, i(0), C)
l:
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))) = h(G)
	aj = A & 1023
	*H(p.Add(a, v(u(e))+2)) = h(aj)
	*H(p.Add(a, u(e))) = h(G)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = G
	*I(p.Add(a, v(u(e))+8)) = e + 28
	*H(p.Add(a, v(u(e))+4)) = h(aj)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	Fn53946(m, e, g, ad)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+8))
	aL = ac & 1023
	*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 2))) = h(aL)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn58918(m, aM, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if n == aO {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	K = *I(p.Add(a, u(n)))
	if ak != K {
		goto m
	}
b:
	aR = *I(p.Add(a, v(u(l1))+12))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 8)))
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 4))) = al
	aS = 128
	*B(p.Add(a, v(u(l0))+18)) = b(aS)
	*B(p.Add(a, v(u(l0))+17)) = b(k)
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+23)), 0, 2))) = h(al)
	aV = j(v(k) >> 8)
	*B(p.Add(a, v(u(l0))+16)) = b(aV)
	aW = j(v(k) >> 16)
	*B(p.Add(a, v(u(l0))+15)) = b(aW)
	aX = j(v(k) >> 24)
	*B(p.Add(a, v(u(l0))+14)) = b(aX)
	aY = j(v(k) >> 32)
	*B(p.Add(a, v(u(l0))+13)) = b(aY)
	aZ = j(v(k) >> 40)
	*B(p.Add(a, v(u(l0))+12)) = b(aZ)
	return
a:
	return
h:
	ab = 20
	goto i
m:
	aP = Fn9494(m, K, 0, (ak-K)>>2)
	a = m.M
	aQ = *I(p.Add(a, v(u(n))+4))
	goto b
}
func Fn57764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, aw, ax, ay, az, ab, bt, aA, aB, ac, bu, aC, aD, P, ad, aE i
	var ae, bv, af, bw, aF, aG, aH, bx, aI, aJ, ag, aK, aL, Q, aM, by i
	var aN, ah, aO, aP, aQ, bz, aR, R, D, T, w, U, aS, bA, ai, V i
	var aT, bB, x, y, bC, aU, aV, aj, aW, aX, aY, E, F, z, G, aZ i
	var a0, bD, ak, bE, a1, bF, bG, a2, a3, bH, bI, bJ, a4, bK, a5, bL i
	var a6, K, bM, al, W, X, a7, L, am, an, ao, bN, bO, bP, a8, a9 i
	var ba, bb, bQ, bR, bc, bd, be, c, bS, Y, g, A, bf, N, bg, ap i
	var l, bh, aq, e, ar, C, O, as, n, at, f, bi, bj, bk, bl, o i
	var au, bT, bU, bV, bW, bX, bm, bY, bZ, q, r, d, b0, b1, b2, b3 i
	var b4, bn, b5, b6, s, b7, t, b8, bo, Z, bp, b9, ca, bq, cb, cc i
	var av, cd, br, ce, bs, cf i
	var cg, ch, ci, cj j
	aa = 0
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 2))))
	ax = 8
	ay = i(u((aw<<(uint(ax)%32)|i(u(aw)>>(uint(ax)%32)))&65528) >> 3)
	az = ay + -2
	if az == aa {
		Q = aa
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 54, 1))))
	aA = bt << 8
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 55, 1))))
	if aA|aB == 0 {
		Q = aa
		goto d
	}
	ac = 0
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if aC != 0 {
		goto j
	}
	aD = ac
k:
	P = aD + ab + -2
	ad = ac
	aE = aA + aB
	ae = az
l:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	af = 8
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+1)), 0, 1))))
	aF = (ac-bu)&l1 + bv<<(uint(af)%32)&16128 + bw
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF+-4)), 0, 2))))
	if u(ay) <= u(i(u((aG<<(uint(af)%32)|i(u(aG)>>(uint(af)%32)))&65528)>>3)) {
		ag = ad
		aK = ae
		goto m
	}
	aH = -1
	bx = Fn57931(m, aF, l2, aH)
	a = m.M
	aI = bx + ad
	aJ = ae + aH
	if aJ == 0 {
		Q = aI
		goto d
	}
	ag = aI
	aK = aJ
m:
	aL = aE + -1
	if aL != 0 {
		P = P + -2
		ad = ag
		aE = aL
		ae = aK
		goto l
	}
	Q = ag
d:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if l4 != -1 {
		ah = l4
		goto n
	}
	by = *I(p.Add(a, v(u(l2))+40))
	if aM&67108864 != 0 {
		goto o
	}
	aN = 10
p:
	ah = i(u(by)>>(uint(aN)%32)) & 1023
n:
	aO = l1 + -6
	aP = 1
	if u(aP) < u(ah) {
		goto q
	}
	aQ = aP
r:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aR = aQ
	R = bz
	D = aO - i(u(aM&1023+7)>>3)
	T = aO
	w = 0
	U = 1
s:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 5, 1))))
	if bA&1 != 0 {
		x = T
		y = U
		goto t
	}
	if U&255 == 0 {
		goto u
	}
	ai = U
	V = T
v:
	aT = ai << 1
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if ai&bB != 0 {
		aU = V
		aV = aT
		goto w
	}
	x = V
	y = aT
t:
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+9)), 0, 2))))
	if bC&16368 == 0 {
		goto x
	}
	aU = x
	aV = y
w:
	E = D
	F = aU
	z = w
	G = aV
c:
	aZ = aR + -1
	if aZ != 0 {
		aR = aZ
		R = R + 12
		D = E
		T = F
		w = z
		U = G
		goto s
	}
	a0 = Q + z
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))))
	if u(bD) <= u(a0) {
		goto y
	}
	ak = 0
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	a1 = (ak - bE) & l1
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 42, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 43, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if a2 != 0 {
		goto z
	}
	a3 = ak
A:
	bH = *I(p.Add(a, u(l0)))
	if l2 == 0 {
		K = l4
		goto f
	}
	bI = i(*B(p.Add(a, v(u(l2))+47)))
	if bI&4 == 0 {
		K = l4
		goto f
	}
	bJ = *I(p.Add(a, v(u(l2))+60))
	a4 = bJ + l4*12
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 16, 4)))
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 2))))
	if bL&4095 != 0 {
		goto B
	}
	a6 = a5 & 32767
C:
	K = a6
f:
	if K == 0 {
		al = ak
		goto D
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l3+K<<2)), 8, 4)))
	al = bM & 268435455
D:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3+K<<2+12)), 0, 4)))
	if 0 <= W {
		goto E
	}
	X = -1
e:
	a7 = -20
	L = bH + a3 + (bF<<8&32512|bG)*-15 + a0*a7
	am = L + 10
	an = l1 + al + X
	ao = an + a7
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = cg
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(an+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+26)), 0, 4))) = bN
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(an+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L+18)), 0, 8))) = ch
	if l5 == 0 {
		goto g
	}
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 1089, 1))) = b(bO)
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 1100, 4)))
	a8 = -3
	if u(a8) < u(bP+a8) {
		goto g
	}
	a9 = *I(p.Add(a, v(u(l5))+552))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 520, 4)))
	if u(ba+35) < 513 {
		bc = a9
		bd = ba
		goto F
	}
	bb = Fn53450(m, l5+544)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto h
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 520, 4)))
	bc = bb
	bd = bR
F:
	be = 49
	c = bc + bd
	bS = 0
	Y = *I(p.Add(a, k[90]))
	g = (bS - Y) & ao
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	bf = 16
	N = i(*B(p.Add(a, v(u(g))+4)))
	bg = 24
	ap = A<<(uint(bf)%32) | N<<(uint(bg)%32)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	bh = 8
	aq = ap | l<<(uint(bh)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	ar = aq | e
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	O = i(*B(p.Add(a, v(u(g))+34)))
	as = C<<(uint(bf)%32) | O<<(uint(bg)%32)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	at = as | n<<(uint(bh)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	bi = at | f
	if bi != 0 {
		goto G
	}
	if u(Y) < 32769 {
		goto H
	}
	bj = 4194304
I:
	if u(Y) < 16385 {
		goto J
	}
	bk = bj
K:
	bl = base.I32_div_u_s(bk, Y)
	if u(ar) < u(bl) {
		goto L
	}
	if u(ar) < u(bl*3) {
		t = c
		goto M
	}
L:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(be)
	au = c + 1
N:
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(f)
	q = au
	r = 1
a:
	d = q + r
	if 127 < u(ar) {
		goto O
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	s = 1
b:
	b7 = *I(p.Add(a, v(u(l5))+1096))
	*I(p.Add(a, v(u(l5))+1096)) = b7 + 1
	t = d + s
M:
	b8 = *I(p.Add(a, k[90]))
	bo = (b8 + -1) & ao
	Z = 8
	bp = 65280
	b9 = bo<<(uint(Z)%32) | i(u(bo&bp)>>(uint(Z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(b9)
	ca = *I(p.Add(a, u(l0)))
	bq = am - ca
	cb = bq<<(uint(Z)%32) | i(u(bq&bp)>>(uint(Z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 2))) = h(cb)
	ci = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 8))) = ci
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(L+18)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = cj
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(L+26)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 4))) = cc
	av = *I(p.Add(a, v(u(l5))+552))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 520, 4)))
	br = t - av + 24
	*I(p.Add(a, v(u(av))+520)) = br
	ce = *I(p.Add(a, v(u(l5))+560))
	bs = -16777217
	*I(p.Add(a, v(u(l5))+560)) = ce - cd&bs + br&bs
g:
	return
y:
	Fn58989(m, 167819, 510303, 1919)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = i(512) << (uint(aC) % 32)
	goto k
o:
	aN = 20
	goto p
q:
	aQ = ah
	goto r
x:
	aj = D + -1
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	if aX&16711680 != 0 {
		goto i
	}
	aY = aX & 255
	switch aY + -14 {
	case 0, 2:
		goto i
	case 1:
		E = aj
		F = x
		z = w
		G = y
		goto c
	default:
	}
	if aY != 5 {
		E = aj
		F = x
		z = w
		G = y
		goto c
	}
i:
	if -1 < aW {
		E = aj
		F = x
		z = w
		G = y
		goto c
	}
	E = D + -2
	F = x
	z = w + i(u(aW)>>6)&1
	G = y
	goto c
u:
	ai = 1
	V = T + -1
	goto v
z:
	a3 = i(512) << (uint(a2) % 32)
	goto A
B:
	a6 = i(u(a5) >> 16)
	goto C
E:
	if W&536870912 != 0 {
		X = -2
		goto e
	}
	if W&268435456 != 0 {
		X = -5
		goto e
	}
	X = W&268435455 - al
	goto e
h:
	return
P:
	if 16383 < u(at) {
		goto Q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	bT = n | 128
	*B(p.Add(a, v(u(c))+1)) = b(bT)
	q = o
	r = 2
	goto a
G:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(be)
	o = c + 1
	if 127 < u(bi) {
		goto P
	}
	au = o
	goto N
H:
	bj = 2097152
	goto I
J:
	bk = 1048576
	goto K
Q:
	if !(2097151 < u(as)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(n)
		bU = C | 192
		*B(p.Add(a, v(u(c))+1)) = b(bU)
		q = o
		r = 3
		goto a
	}
	if !(15 < u(O&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(n)
		*B(p.Add(a, v(u(c))+2)) = b(C)
		bV = O | 224
		*B(p.Add(a, v(u(c))+1)) = b(bV)
		q = o
		r = 4
		goto a
	}
	if !(u(at) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		bW = n & 251
		*B(p.Add(a, v(u(c))+1)) = b(bW)
		q = o
		r = 2
		goto a
	}
	if !(u(as) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(n)
		bX = C & 253
		*B(p.Add(a, v(u(c))+1)) = b(bX)
		q = o
		r = 3
		goto a
	}
	bm = 255
	if O&bm == bm {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(n)
		*B(p.Add(a, v(u(c))+2)) = b(C)
		bY = 254
		*B(p.Add(a, v(u(c))+1)) = b(bY)
		q = o
		r = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(n)
	*B(p.Add(a, v(u(c))+3)) = b(C)
	*B(p.Add(a, v(u(c))+2)) = b(O)
	bZ = 240
	*B(p.Add(a, v(u(c))+1)) = b(bZ)
	q = o
	r = 5
	goto a
O:
	if !(16383 < u(aq)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		b0 = l | 128
		*B(p.Add(a, u(d))) = b(b0)
		s = 2
		goto b
	}
	if !(2097151 < u(ap)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(l)
		b1 = A | 192
		*B(p.Add(a, u(d))) = b(b1)
		s = 3
		goto b
	}
	if !(15 < u(N&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(l)
		*B(p.Add(a, v(u(d))+1)) = b(A)
		b2 = N | 224
		*B(p.Add(a, u(d))) = b(b2)
		s = 4
		goto b
	}
	if !(u(aq) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		b3 = l & 251
		*B(p.Add(a, u(d))) = b(b3)
		s = 2
		goto b
	}
	if !(u(ap) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(l)
		b4 = A & 253
		*B(p.Add(a, u(d))) = b(b4)
		s = 3
		goto b
	}
	bn = 255
	if N&bn == bn {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(l)
		*B(p.Add(a, v(u(d))+1)) = b(A)
		b5 = 254
		*B(p.Add(a, u(d))) = b(b5)
		s = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(l)
	*B(p.Add(a, v(u(d))+2)) = b(A)
	*B(p.Add(a, v(u(d))+1)) = b(N)
	b6 = 240
	*B(p.Add(a, u(d))) = b(b6)
	s = 5
	goto b
}
func Fn58548(m *base.Module) {
	a := m.M
	var H, K, b, L, f, e, N, o, O, P, Q, q, R, S, T, V i
	var W, r, s, X, Y, t, w, Z, aa, ab, ac, x, ad, ae, af, ag i
	var ah, y, ai, aj, ak, al, am, an, z, ao, A, ap, aq, g, c, ar i
	var C, D, as, at, au, d, av, aw, ax, E, ay, F, az, aA, aB i
	var aC, h, aD, l, n, G, aE j
	_, _, _, _ = R, al, ap, aA
	H = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	L = 9
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, H, i(18515076), 4))), u(L))
	aC = *J(p.Add(a, base.MemoryEA(m, 0, 18514968, 8)))
	if aC == 0 {
		goto c
	}
	f = 0
k:
	e = 0
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[97]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if o == 0 {
		goto d
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if O&-2 != 2 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[98]))), 0, 4)))
	m.T0[P].(func(*base.Module, i))(m, e+18514808)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	q = e + 28
	if q != 168 {
		e = q
		goto l
	}
	R = 0
	h = *J(p.Add(a, k[99]))
	S = i(*B(p.Add(a, k[100])))
	if S != 0 {
		l = h
		goto e
	}
	if h&2 == 0 {
		l = h
		goto e
	}
	Fn58523(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *J(p.Add(a, k[99]))
	l = aD
e:
	if l&1 == 0 {
		goto b
	}
	V = i(*B(p.Add(a, k[100])))
	if V != 0 {
		goto f
	}
	W = 0
	r = *I(p.Add(a, k[101]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 4)))
	if s == W {
		t = r
		goto m
	}
	Fn57688(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, k[101]))
	t = Y
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	if w == 0 {
		goto f
	}
	Fn57688(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *I(p.Add(a, k[102]))
	Fn57688(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	x = *I(p.Add(a, k[103]))
	if x == ac {
		goto n
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if ad&-2 == 2 {
		goto b
	}
n:
	ae = Fn57632(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	Fn57640(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = 0
	y = *I(p.Add(a, k[104]))
	if y == ah {
		goto g
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	if ai&-2 != 2 {
		goto g
	}
	aj = *I(p.Add(a, k[105]))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = Fn55057(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *I(p.Add(a, k[92]))
	if z == an {
		goto o
	}
	ao = 0
	A = *I(p.Add(a, k[103]))
	if A == ao {
		c = z
		goto h
	}
	ap = 0
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	g = *I(p.Add(a, k[92]))
	if aq&-2 != 2 {
		c = g
		goto h
	}
	if u(f) < 450000 {
		D = g
		goto p
	}
	c = g
h:
	Fn57327(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 1
	base.AtomicStore32_8(m, c, i(1892), C)
	base.AtomicStore32_8(m, c, i(2560), C)
	D = c
p:
	Fn57329(m, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
o:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18517124), 4)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = 100000
	au = m.G0
	d = au - 16
	m.G0 = d
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8)))
	if n < 1 {
		goto i
	}
	G = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = G
	aE = G*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(aE)
	av = m.G1
q:
	aw = Fn9094(m, d, d)
	a = m.M
	if aw != -1 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av+28)), 0, 4)))
	if ax == 27 {
		goto q
	}
i:
	m.G0 = d + 16
	if at < 1 {
		goto j
	}
	E = f + 1
	if E != 600000 {
		f = E
		goto k
	}
r:
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18517124), 4)))))
	*I(p.Add(a, v(u(b))+152)) = ay
	F = Fn53515(m, b, 2, 12928, b+152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150336
	aA = Fn59015(m, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return
s:
	*J(p.Add(a, k[99])) = 0
	goto c
j:
	if f != 600000 {
		goto s
	}
	goto r
a:
	return
	goto j
}
func Fn58550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, d, o, q, r, e, s, t, f, w, x, y, z i
	var A, B, C, D, g, E, F, h, G, H, J, K, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, k, ad, ae, af i
	var ag, ah, ai, aj, ak, al i
	var am, an, ao j
	_, _, _, _, _ = N, T, ab, ai, ak
	l = m.G0
	b = l - 464
	m.G0 = b
	c = Fn15420(m, b+324)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = c + 4
	if l0 == 0 {
		goto f
	}
	Fn15195(m, b+156, d, b+152)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 167, 1))))
	if r < 0 {
		goto g
	}
	e = b + 156
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	s = Fn59013(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+152)) = s
	f = Fn53500(m, b+172, 1, 12929, b+168, b+152)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	T = Fn59015(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*S(p.Add(a, v(u(b))+167)))
	if -1 < V {
		goto c
	}
	W = *I(p.Add(a, v(u(b))+156))
	X = *I(p.Add(a, v(u(b))+164))
	Fn9018(m, W, X&2147483647)
	a = m.M
c:
	Fn55465(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn58548(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < af {
		goto i
	}
	ag = *I(p.Add(a, v(u(c))+36))
	ah = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	ai = Fn8423(m, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn8075(m, c+56)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = b + 464
		return l1
	}
b:
	return 0
a:
	aa = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = Fn15421(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
f:
	Fn15195(m, b+156, d, b+152)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 167, 1))))
	if D < 0 {
		goto j
	}
	g = b + 156
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = g
	E = Fn59013(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+152)) = E
	h = Fn53500(m, b, 1, 12930, b+168, b+152)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	N = Fn59015(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = i(*S(p.Add(a, v(u(b))+167)))
	if -1 < P {
		goto c
	}
	Q = *I(p.Add(a, v(u(b))+156))
	R = *I(p.Add(a, v(u(b))+164))
	Fn9018(m, Q, R&2147483647)
	a = m.M
	goto c
g:
	e = q
	goto h
d:
	x = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 167, 1))))
	if -1 < y {
		goto l
	}
	z = *I(p.Add(a, v(u(b))+156))
	A = *I(p.Add(a, v(u(b))+164))
	Fn9018(m, z, A&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
j:
	g = C
	goto k
e:
	H = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 167, 1))))
	if -1 < J {
		goto m
	}
	K = *I(p.Add(a, v(u(b))+156))
	L = *I(p.Add(a, v(u(b))+164))
	Fn9018(m, K, L&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
}
func Fn58781(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, c, F, G, K, L, N, O, q, f, r, P, Q, s, R, t i
	var w, S, T, V, d, o, g, x, y, W, X, Y, z, A, Z, aa i
	var ab, ac, ad, C, ae, af, D, ag, ah, ai, aj, n, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var l, e, aD, aE j
	_, _, _, _, _, _, _, _, _, _, _ = G, P, S, W, Z, ae, ai, ap, at, av, aA
	E = m.G0
	c = E - 1152
	m.G0 = c
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	switch F {
	case 0, 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
	}
i:
	Fn58989(m, 0, 512156, 264)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 1152
	return 10
c:
	Fn58782(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
j:
	aA = Fn53157(m, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
k:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4))) = 0
	goto d
h:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if 3 <= u(ax+-2) {
		goto k
	}
	goto i
f:
	av = Fn58957(m, l0, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
g:
	G = Fn58957(m, l0, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	if L == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if N != 0 {
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if O == 0 {
		goto c
	}
l:
	q = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	r = c + 28
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = l
	*I(p.Add(a, v(u(c))+12)) = r
	P = 20
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	s = 1
	R = Q + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(R))
	t = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	w = c + 572
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = l
	*I(p.Add(a, v(u(c))+556)) = w
	S = 564
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	V = T + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(V))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	d = c + 8
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	x = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	y = c + 572
	*I(p.Add(a, v(u(d))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(x))) = y
	W = 556
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	Y = X + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(Y))
	*J(p.Add(a, u(d))) = e
	z = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	A = c + 28
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	Z = 12
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ab = aa + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ab))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ac = *I(p.Add(a, v(u(l0))+384))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = 224
	*I(p.Add(a, v(u(c))+1144)) = 338445
	aD = *J(p.Add(a, v(u(c))+1144))
	*J(p.Add(a, u(c))) = aD
	Fn52839(m, ac+4, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+388))
	if C == 0 {
		goto m
	}
	ae = Fn58978(m, l0, C, 1, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if D == 0 {
		goto n
	}
	Fn58963(m, l0, D, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+392))
	ai = Fn58978(m, l0, ah, 1, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
n:
	n = *I(p.Add(a, v(u(l0))+384))
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, n, i(32))
	if al != 1 {
		goto o
	}
	am = 0
	base.AtomicStore32_8(m, n, i(32), am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[94])) = aq + 1
o:
	Fn57561(m, c+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto j
a:
	return 0
b:
	as = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn53157(m, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
}
func Fn58973(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, as, c, D, E, at, au, F, av, G, K, aw, ax, ay, d, x i
	var k, L, N, az, aA, aB, O, P, aC, aD, aE, aF, Q, aG, R, aH i
	var aI, aJ, o, aK, S, aL, aM, y, aN, aO, g, T, r, s, W, X i
	var Y, z, aP, A, aQ, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aR i
	var aj, aS, aT, ak, l, q, t, al, am, an, ao, aU, aV, ap, aW, aX i
	var aq, aY, C, aZ, ar, w, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be i
	var n, e, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	_, _, _, _, _, _, _, _, _, _, _ = at, aw, az, aC, bb, bd, bf, bg, bh, bi, bj
	f = 0
	as = m.G0
	c = as - 1168
	m.G0 = c
	D = c + 32
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	E = c + 44
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = n
	*I(p.Add(a, v(u(c))+28)) = E
	at = 36
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	F = 1
	av = au + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(av))
	G = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	K = c + 588
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = n
	*I(p.Add(a, v(u(c))+572)) = K
	aw = 580
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	ay = ax + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(ay))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
j:
	d = c + 24
	x = 1
	k = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	L = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = e
	N = c + 588
	*I(p.Add(a, v(u(d))+548)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = k
	*I(p.Add(a, u(L))) = N
	az = 556
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aB = aA + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aB))
	*J(p.Add(a, u(d))) = e
	O = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = k
	P = c + 44
	*I(p.Add(a, v(u(d))+4)) = P
	*I(p.Add(a, u(O))) = P
	aC = 12
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aE = aD + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aE))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 36, 4)))
	if u(Q+51200015) < 399999 {
		goto k
	}
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if Q != aG {
		goto d
	}
k:
	R = *I(p.Add(a, v(u(c))+1124))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 14862258, 1))))
	if aH != 1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+1124)) = 2
l:
	if R != 2 {
		goto d
	}
	aI = i(*B(p.Add(a, v(u(c))+1114)))
	if aI != 1 {
		goto m
	}
	aJ = *I(p.Add(a, v(u(c))+1116))
	o = aJ<<6&8128 + 18416584
	aK = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aK + -1 {
	case 0, 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	bf = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
b:
	S = 0
	*I(p.Add(a, v(u(c))+1116)) = S
	*B(p.Add(a, v(u(c))+1114)) = b(S)
m:
	*I(p.Add(a, v(u(c))+1124)) = 2
d:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	*I(p.Add(a, v(u(c))+20)) = aL
	aM = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(c))+16)) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 127
	*I(p.Add(a, v(u(c))+1160)) = 501171
	bk = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = bk
	y = 0
	aN = Fn53750(m, c+16, l0+184, 2, y, y, c+8, c+24, y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 184, 4)))
	T = *I(p.Add(a, v(u(l0))+196))
	r = *I(p.Add(a, v(u(l0))+192))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	W = 24
	X = 65280
	Y = 8
	if r != s<<(uint(W)%32)|s&X<<(uint(Y)%32)|(i(u(s)>>(uint(Y)%32))&X|i(u(s)>>(uint(W)%32))) {
		ac = 56
		goto r
	}
	z = g + T
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 18, 1))))
	A = 8
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 19, 1))))
	Z = aP<<(uint(A)%32) | aQ
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 30, 2))))
	ab = aa<<(uint(A)%32) | i(u(aa)>>(uint(A)%32))
	if ab&65535 != 0 {
		af = Z
		ag = ab
		goto s
	}
	ac = Z
r:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 2))))
	ae = 8
	af = ac
	ag = ad<<(uint(ae)%32) | i(u(ad)>>(uint(ae)%32))
s:
	ah = ag & 65535
	if af == ah {
		goto t
	}
	ai = -1
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aj = g + ah
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+-2)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+ai)), 0, 1))))
	ak = g + aS<<8 + aT
	bl = Fn58972(m, ak)
	a = m.M
	if v(bl) < v(l1) {
		C = ai
		goto c
	}
	l = ak
u:
	q = l & (0 - aR)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	al = 24
	am = 65280
	an = 8
	if r != t<<(uint(al)%32)|t&am<<(uint(an)%32)|(i(u(t)>>(uint(an)%32))&am|i(u(t)>>(uint(al)%32))) {
		ap = 56
		goto v
	}
	ao = q + T
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 18, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 19, 1))))
	ap = aU<<8 | aV
v:
	if q+ap == l {
		goto e
	}
	if q == 0 {
		goto e
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-1)), 0, 1))))
	aq = q + aW<<8 + aX
	bm = Fn58972(m, aq)
	a = m.M
	if v(bm) < v(l1) {
		goto f
	}
	l = aq
	goto u
w:
	bd = Fn53157(m, c+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto g
	}
	m.G0 = c + 1168
	return
a:
	ba = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn53157(m, c+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
g:
	return
x:
	Fn57561(m, c+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto w
q:
	bj = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
p:
	bi = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
o:
	bh = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
n:
	bg = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	goto x
y:
	if w < 0 {
		goto h
	}
	a1 = *I(p.Add(a, v(u(l0))+176))
	a2 = *I(p.Add(a, v(u(l0))+180))
	a3 = *I(p.Add(a, v(u(l0))+192))
	a4 = *I(p.Add(a, v(u(l0))+200))
	a5 = Fn58970(m, a1, 0, a2, a3, a4, c+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+200)) = a5
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	*I(p.Add(a, v(u(l0))+204)) = a7 + -1
	Fn57561(m, c+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto j
i:
	if w < 1 {
		goto y
	}
	Fn57541(m, g+42, w, 2, c+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto h
t:
	aZ = *I(p.Add(a, v(u(l0))+200))
	if aZ == r {
		goto z
	}
	ar = 0
A:
	w = ar
	goto i
c:
	w = C
	goto i
f:
	C = l - g
	goto c
B:
	aY = *I(p.Add(a, v(u(l0))+200))
	if aY != r {
		C = 0
		goto c
	}
	goto f
e:
	goto B
z:
	ar = -1
	goto A
}
func Fn59224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, x, y, c, ag, z, l, s, ah, aT, ai, aj, A, C, D, aU i
	var E, F, n, G, aV, aW, ak, o, b, aX, J, K, aY, L, al, d i
	var am, an, ao, g, N, aZ, ap, aq, a0, a1, a2, a3, a4, ar, O, P i
	var a5, as, f, a6, at, Q, t, au, a7, av, aw, R, S, U, a8, V i
	var W, q, X, a9, ba, ax, r, j, bb, Y, Z, bc, aa, ay, e, az i
	var aA, aB, k, aC, aD, aE, aF, w, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, aG, ab, ac, bm, aH, bn, bo, ad, ae, bp, aI, aJ, aK, bq, br i
	var bs, aL, bt, aM, aN, bu, bv, bw, bx, aO, by, aP, aQ, bz, bA, aR i
	var aS i
	_, _ = a3, bz
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	x = i(*T(p.Add(a, v(u(l0))+284)))
	if x < 0 {
		goto n
	}
	y = x >> 5
o:
	if y == 0 {
		goto e
	}
	c = l0 + 280
	ag = base.B2i32(l1 == 0)
	z = af
	l = x
	s = y
p:
	ah = 0
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ai = i(*H(p.Add(a, v(u(c))+4)))
	aj = base.I32_extend16_s(ai)
	if aj < ah {
		goto q
	}
	A = aj >> 5
r:
	if s < A {
		goto s
	}
	C = A
t:
	if s < 0 {
		goto u
	}
	D = C
v:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if ai&2 != 0 {
		goto w
	}
	E = aU
x:
	if D < 1 {
		b = D
		goto f
	}
	F = 1
	n = C
y:
	G = n + -1
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+G<<1)), 0, 2))))
	if aV&64512 != 56320 {
		goto g
	}
	if u(n) < 2 {
		goto g
	}
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+-4+n<<1)), 0, 2))))
	if aW&64512 == 55296 {
		goto z
	}
	ak = G
A:
	o = ak
B:
	if F < 2 {
		b = o
		goto f
	}
	if 0 < o {
		F = F + -1
		n = o
		goto y
	}
	b = o
f:
	aX = *I(p.Add(a, v(u(c))+8))
	J = i(*T(p.Add(a, v(u(c))+4)))
	if J < 0 {
		goto C
	}
	K = J >> 5
D:
	if u(K) <= u(b) {
		g = 65535
		goto b
	}
	aY = *I(p.Add(a, v(u(c))+16))
	if J&2 != 0 {
		goto E
	}
	L = aY
F:
	al = L + b<<1
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if d&63488 != 55296 {
		g = d
		goto b
	}
	if d&1024 != 0 {
		goto G
	}
	am = b + 1
	if am == K {
		g = d
		goto b
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+am<<1)), 0, 2))))
	if an&64512 != 56320 {
		g = d
		goto b
	}
	N = d<<10 + an + -56613888
H:
	if ag&1 != 0 {
		goto I
	}
	if b != 0 {
		goto h
	}
	if l&1 == 0 {
		goto h
	}
	aZ = 2
	*H(p.Add(a, v(u(l0))+284)) = h(aZ)
d:
	Fn59224(m, l0, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn60361(m, c, N)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+288))
	O = i(*T(p.Add(a, v(u(l0))+284)))
	if O < 0 {
		goto J
	}
	P = O >> 5
K:
	if P != 0 {
		ag = 1
		z = ar
		l = O
		s = P
		goto p
	}
e:
	return
n:
	y = af
	goto o
I:
	a5 = i(*B(p.Add(a, v(u(l0))+268)))
	if a5&2 == 0 {
		aD = z
		aE = l
		aF = b
		w = N
		goto L
	}
	as = 0
	f = Fn60337(m, c, 1, as, as, 24373)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+288))
	Q = i(*T(p.Add(a, v(u(l0))+284)))
	if Q < 0 {
		goto M
	}
	t = Q >> 5
N:
	au = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	av = i(*H(p.Add(a, v(u(f))+4)))
	aw = base.I32_extend16_s(av)
	if aw < au {
		goto O
	}
	R = aw >> 5
P:
	if t < R {
		goto Q
	}
	S = R
R:
	if t < 0 {
		goto S
	}
	U = S
T:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if av&2 != 0 {
		goto U
	}
	V = a8
V:
	if U < 1 {
		j = U
		goto i
	}
	W = 1
	q = S
W:
	X = q + -1
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+X<<1)), 0, 2))))
	if a9&64512 != 56320 {
		goto j
	}
	if u(q) < 2 {
		goto j
	}
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+-4+q<<1)), 0, 2))))
	if ba&64512 == 55296 {
		goto X
	}
	ax = X
Y:
	r = ax
Z:
	if W < 2 {
		j = r
		goto i
	}
	if 0 < r {
		W = W + -1
		q = r
		goto W
	}
	j = r
i:
	bb = *I(p.Add(a, v(u(f))+8))
	Y = i(*T(p.Add(a, v(u(f))+4)))
	if Y < 0 {
		goto aa
	}
	Z = Y >> 5
ab:
	if u(Z) <= u(j) {
		k = 65535
		goto c
	}
	bc = *I(p.Add(a, v(u(f))+16))
	if Y&2 != 0 {
		goto ac
	}
	aa = bc
ad:
	ay = aa + j<<1
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	if e&63488 != 55296 {
		k = e
		goto c
	}
	if e&1024 != 0 {
		goto ae
	}
	az = j + 1
	if az == Z {
		k = e
		goto c
	}
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa+az<<1)), 0, 2))))
	if aA&64512 != 56320 {
		k = e
		goto c
	}
	aC = e<<10 + aA + -56613888
af:
	aD = at
	aE = Q
	aF = j
	w = aC
L:
	if aF != 0 {
		goto ag
	}
	bd = i(*B(p.Add(a, v(u(l0))+268)))
	if bd&2 == 0 {
		goto k
	}
	be = Fn60411(m, 11515608, w, 34)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto k
	}
	bg = Fn59225(m, l0, 39, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn59223(m, l0, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	aR = i(*H(p.Add(a, v(u(l0))+284)))
	if aR&1 != 0 {
		goto ah
	}
	aS = aR & 30
ai:
	*H(p.Add(a, v(u(l0))+284)) = h(aS)
	goto e
q:
	A = aT
	goto r
s:
	C = s
	goto t
u:
	D = ah
	goto v
w:
	E = l0 + 286
	goto x
g:
	o = G
	goto B
z:
	ak = n + -2
	goto A
b:
	N = g
	goto H
C:
	K = aX
	goto D
E:
	L = l0 + 286
	goto F
G:
	if b < 1 {
		g = d
		goto b
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(al+-2)), 0, 2))))
	if ao&64512 != 55296 {
		g = d
		goto b
	}
	g = d + ao<<10 + -56613888
	goto b
h:
	ap = base.I32_extend16_s(l)
	if ap < 0 {
		goto aj
	}
	aq = ap >> 5
ak:
	if u(aq) <= u(b) {
		goto d
	}
	if 1023 < b {
		goto al
	}
	a0 = l&31 | b<<5
	*H(p.Add(a, v(u(l0))+284)) = h(a0)
	goto d
aj:
	aq = z
	goto ak
al:
	*I(p.Add(a, v(u(l0))+288)) = b
	a1 = l | 65504
	*H(p.Add(a, v(u(l0))+284)) = h(a1)
	goto d
a:
	return
J:
	P = ar
	goto K
M:
	t = at
	goto N
O:
	R = a7
	goto P
Q:
	S = t
	goto R
S:
	U = au
	goto T
U:
	V = f + 6
	goto V
j:
	r = X
	goto Z
X:
	ax = q + -2
	goto Y
c:
	aC = k
	goto af
aa:
	Z = bb
	goto ab
ac:
	aa = f + 6
	goto ad
ae:
	if j < 1 {
		k = e
		goto c
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay+-2)), 0, 2))))
	if aB&64512 != 55296 {
		k = e
		goto c
	}
	k = e + aB<<10 + -56613888
	goto c
ag:
	if -1 < base.I32_extend16_s(aE) {
		goto am
	}
	if 16777215 < aD {
		goto an
	}
am:
	aG = *I(p.Add(a, v(u(l0))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 28, 4)))
	ac = i(*T(p.Add(a, v(u(aG))+24)))
	if -1 < ac {
		ad = ab
		ae = ac
		goto m
	}
	if ab < 16777216 {
		ad = ab
		ae = ac
		goto m
	}
an:
	Fn59216(m, l0, 66324)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 28, 4)))
	bo = i(*H(p.Add(a, v(u(aH))+24)))
	ad = bn
	ae = bo
m:
	bp = *I(p.Add(a, v(u(l0))+268))
	if bp&2 != 0 {
		goto ao
	}
	aI = 4
ap:
	aJ = base.I32_extend16_s(ae)
	if aJ < 0 {
		goto aq
	}
	aK = aJ >> 5
ar:
	bq = Fn59225(m, l0, aI, aK)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn59223(m, l0, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aL = 5
	bt = *I(p.Add(a, v(u(l0))+288))
	aM = i(*T(p.Add(a, v(u(l0))+284)))
	if aM < 0 {
		goto as
	}
	aN = aM >> (uint(aL) % 32)
at:
	bu = Fn59225(m, l0, aL, aN)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn59223(m, l0, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(l0))+8))
	aO = 0
	by = *I(p.Add(a, v(u(l0))+288))
	aP = i(*T(p.Add(a, v(u(l0))+284)))
	if aP < aO {
		goto au
	}
	aQ = aP >> 5
av:
	bz = Fn60383(m, bx+20, c, aO, aQ)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
k:
	bj = Fn59225(m, l0, 3, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn59223(m, l0, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto l
ao:
	aI = 40
	goto ap
aq:
	aK = ad
	goto ar
as:
	aN = bt
	goto at
au:
	aQ = by
	goto av
ah:
	aS = 2
	goto ai
}
func Fn59688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, W, X, K, L, Y, N, b, d, Z, w, aa, ab, ac, ad, x i
	var ae, o, e, af, y, ag, ah, ai, f, h, aj, ak, al, am, an, ao i
	var ap, q, aq, ar, z, l, r, as, n, O, A, at, P, j, C, au i
	var D, Q, av, aw, R, s, S, T, E, ax, F, k, c, ay, G, az i
	var aA, aB, aC, J, aD, t, U, aE, aF, g, aG, aH, aI, aJ i
	if l3 == 1 {
		goto b
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 2))))
	if u(l3) < u(V) {
		goto k
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
	if u(l3) < u(W&65535) {
		goto b
	}
k:
	if l2 < l1 {
		goto b
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 2))))
	K = 65535
	L = l3 & K
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if base.B2i32(u(X) <= u(L))&base.B2i32(u(L) < u(Y&K)) != 0 {
		goto b
	}
	if u(l3) < 64512 {
		goto l
	}
	N = -2147483648
m:
	b = l1
n:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(b) < 1114112 {
		goto o
	}
	o = d + 36
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	af = i(*H(p.Add(a, v(u(l0))+30)))
	if u(l3) < u(af) {
		goto p
	}
	g = e | N
a:
	if g == e {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < aG {
		goto e
	}
	aH = *I(p.Add(a, u(l4)))
	Fn60158(m, aH, b, g, l5)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
e:
	if b != l2 {
		b = b + 1
		goto n
	}
b:
	return
l:
	N = -1073741824
	goto m
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if !(b < Z) {
		o = d + 44
		goto d
	}
	w = i(u(b) >> 4)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+w)), 52, 1))))
	if aa == 0 {
		ab = *I(p.Add(a, u(d)))
		o = ab + w<<2
		goto d
	}
	ac = *I(p.Add(a, v(u(d))+12))
	ad = *I(p.Add(a, u(d)))
	x = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+w<<(uint(x)%32))), 0, 4)))
	o = ac + ae<<(uint(x)%32) + b&15<<(uint(x)%32)
	goto d
q:
	Fn59687(m, l4, b, r, l5)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto e
p:
	y = i(*H(p.Add(a, v(u(l0))+10)))
	if !(u(y) <= u(l3)) {
		g = e | 1073741824
		goto a
	}
	ag = i(*H(p.Add(a, v(u(l0))+22)))
	if u(ag) <= u(l3) {
		goto r
	}
	z = y
	l = l3
	r = b
h:
	if u(l) <= u(z&65535) {
		goto q
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = as + l&65534
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	A = O & 31
	if b != r {
		j = e
		goto i
	}
	if O&128 == 0 {
		j = e
		goto i
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-2)), 0, 1))))
	if at != 0 {
		goto s
	}
	P = e
t:
	j = P
i:
	if A == 0 {
		g = j
		goto a
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 2))))
	if C&64512 != 55296 {
		D = 1
		Q = C
		goto u
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))))
	D = 2
	Q = C<<10 + au + -56613888
u:
	Fn59687(m, l4, b, Q, l5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if u(A) <= u(D) {
		g = j
		goto a
	}
	aw = i(*H(p.Add(a, v(u(l0))+14)))
	if u(l) < u(aw&65535) {
		g = j
		goto a
	}
	R = n + 2
	s = D
v:
	S = 1
	T = s + S
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+s<<(uint(S)%32))), 0, 2))))
	if E&64512 == 55296 {
		goto w
	}
	F = T
	k = E
x:
	c = *I(p.Add(a, u(l4)))
	if u(k) < 1114112 {
		goto y
	}
	t = c + 36
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if U < 0 {
		goto j
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < aE {
		goto j
	}
	Fn60158(m, c, k, U|-2147483648, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
j:
	if F < A {
		s = F
		goto v
	}
	g = j
	goto a
r:
	ah = i(*H(p.Add(a, v(u(l0))+26)))
	if u(ah&65535) <= u(l3) {
		z = y
		l = l3
		r = b
		goto h
	}
	ai = i(*H(p.Add(a, v(u(l0))+24)))
	f = b + i(u(l3)>>3) - ai
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 65535 < u(f) {
		goto z
	}
	ak = *I(p.Add(a, u(h)))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(f)>>5)&134217726)), 0, 2))))
	q = f&63 + al
g:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+q<<1)), 0, 2))))
	ar = i(*H(p.Add(a, v(u(l0))+10)))
	z = ar
	l = aq
	r = f
	goto h
z:
	if 1114111 < u(f) {
		goto A
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if f < am {
		goto B
	}
	an = *I(p.Add(a, v(u(h))+12))
	q = an + -2
	goto g
A:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	q = ap + -1
	goto g
B:
	ao = Fn60021(m, h, f)
	a = m.M
	q = ao
	goto g
s:
	P = e | -2147483648
	goto t
c:
	return
w:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+T<<1)), 0, 2))))
	F = s + 2
	k = E<<10 + ax + -56613888
	goto x
y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if !(k < ay) {
		t = c + 44
		goto f
	}
	G = i(u(k) >> 4)
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+G)), 52, 1))))
	if az == 0 {
		aA = *I(p.Add(a, u(c)))
		t = aA + G<<2
		goto f
	}
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, u(c)))
	J = 2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+G<<(uint(J)%32))), 0, 4)))
	t = aB + aD<<(uint(J)%32) + k&15<<(uint(J)%32)
	goto f
}
func Fn59759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ah, b, B, O, ai, aj, ak, al, am, an, P, n, f, c, o, Q i
	var R, q, C, d, g, ao, S, U, V, r, W, X, ap, Y, D, E i
	var h, s, F, aq, Z, aa, ab, ac, ar, G, t, w, ad, as, at, au i
	var av, l, ae, e, x, K, y, aw, ax, ay, az, aA, aB, k, L, N i
	var aC, aD, aE, aF, aG, z, A, aH, aI i
	var aJ, aK, af, aL, aM, ag, aN j
	_, _ = aF, aH
	ah = m.G0
	b = ah - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = -1
	*I(p.Add(a, v(u(b))+16)) = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(b))+24)) = B
	*I(p.Add(a, v(u(b))+20)) = B
	*I(p.Add(a, v(u(b))+12)) = B
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ai = *I(p.Add(a, v(u(l1))+28))
	if ai < O {
		goto m
	}
	aJ = *J(p.Add(a, v(u(l1))+32))
	af = aJ + base.I64_extend_i32_u(O)
n:
	am = Fn60581(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	P = 0
	n = P
	f = am
	c = P
o:
	if f < 0 {
		z = n
		A = c
		goto c
	}
	if n != 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+28)) = -1
	o = b + 16
	Q = *I(p.Add(a, v(u(b))+20))
	R = Q + 2
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	if u(q) < 48 {
		W = q
		X = R
		goto g
	}
	C = q & 63
	d = q
	g = R
q:
	if 63 < u(d) {
		goto r
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if f != ao {
		goto h
	}
	S = g + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = d + -49
	U = 1
	if d != 48 {
		D = U
		goto d
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if u(V) < 64 {
		D = U
		goto d
	}
	E = i(u(V)>>15) ^ 3
i:
	w = E
s:
	ad = *I(p.Add(a, v(u(l1))+40))
	as = *I(p.Add(a, v(u(l1))+28))
	if as < ad {
		goto t
	}
	aL = *J(p.Add(a, v(u(l1))+32))
	ag = aL + base.I64_extend_i32_u(ad)
u:
	l = n + 1
	ae = base.I32_wrap_i64(ag) - base.I32_wrap_i64(af)
	if u(w) < 2 {
		goto v
	}
	if l3 <= c {
		L = c
		goto w
	}
	if l6 == 0 {
		goto x
	}
	e = *I(p.Add(a, v(u(b))+24))
	x = i(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	K = x & 65535
	if -1 < x {
		goto y
	}
	y = K & 32767
	if u(y) < 16384 {
		k = y
		goto a
	}
	if y == 32767 {
		goto z
	}
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	k = y<<16 | aw + -1073741824
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+c<<2)), 0, 4))) = k
x:
	if l4 == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+c<<2)), 0, 4))) = ae
A:
	if l5 == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+c<<2)), 0, 4))) = l
B:
	L = c + 1
w:
	if w != 2 {
		N = L
		goto j
	}
	z = l
	A = L
c:
	if l7 == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = z
C:
	aH = Fn59986(m, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto k
	}
	m.G0 = b + 32
	return A
b:
	aE = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = Fn59986(m, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto k
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
k:
	return 0
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	aK = m.T0[ak].(func(*base.Module, i) j)(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	af = aK
	goto n
p:
	h = b + 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if s != 0 {
		goto D
	}
	t = 0
e:
	w = t
	goto s
d:
	E = D
	goto i
h:
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = Y
	D = Y
	goto d
g:
	ap = Fn59990(m, o, X, W, f)
	a = m.M
	E = ap
	goto i
E:
	W = C
	X = r
	goto g
r:
	if 32767 < u(d) {
		goto h
	}
	if u(d) < 16448 {
		r = g
		goto l
	}
	if 32703 < u(d) {
		goto F
	}
	r = g + 2
l:
	if base.B2i32(u(C) < 48) == 0 {
		d = C
		g = r
		goto q
	}
	goto E
F:
	r = g + 4
	goto l
D:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if F < 0 {
		goto G
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if f != aq {
		goto H
	}
	Z = s + 2
	*I(p.Add(a, v(u(h))+8)) = Z
	*I(p.Add(a, v(u(h))+12)) = F + -1
	aa = 1
	if F != 0 {
		G = aa
		goto f
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if u(ab) < 64 {
		G = aa
		goto f
	}
	t = i(u(ab)>>15) ^ 3
	goto e
f:
	t = G
	goto e
G:
	ar = Fn59988(m, h, s, f)
	a = m.M
	G = ar
	goto f
H:
	ac = 0
	*I(p.Add(a, v(u(h))+8)) = ac
	t = ac
	goto e
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	aM = m.T0[au].(func(*base.Module, i) j)(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	ag = aM
	goto u
j:
	if l2 <= ae {
		z = l
		A = N
		goto c
	}
	aC = Fn60581(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	n = l
	f = aC
	c = N
	goto o
v:
	if w == 0 {
		z = l
		A = c
		goto c
	}
	N = c
	goto j
y:
	if 16447 < u(x) {
		goto I
	}
	k = i(u(K)>>6) + -1
	goto a
z:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	k = ax<<16 | ay
	goto a
I:
	if !(32703 < u(x)) {
		az = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
		k = K<<10&33488896 | az + -16842752
		goto a
	}
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	k = aA<<16 | aB
	goto a
}
func Fn60815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, o, c, t, an, ao, z, ap, A, C, aq, ar, as, E, at, h i
	var G, w, x, k, au, av, aw, K, L, N, ax, O, ay, y, az, q i
	var aA, aB, n, aC, aD, aE, aF, e, aG, P, aH, aI, Q, R, V, aJ i
	var W, aK, X, aL, Y, aM, Z, aa, r, aN, aO, aP, ab, aQ, aR, aS i
	var aT, aU, aV, aW, aX, s i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, l j
	var ac, ad, g, ae, af j
	var ag, ah, ai f
	var aj, ak, al d
	am = m.G0
	o = am - 16
	m.G0 = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	if t == 0 {
		goto h
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(c))+160)) = an
	ao = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(c))+132)) = ao + -1
	h = t
i:
	*I(p.Add(a, v(u(c))+140)) = 1
	G = *I(p.Add(a, v(u(c))+144))
	if G == 0 {
		goto j
	}
	w = *I(p.Add(a, v(u(c))+80))
	x = w
	k = w
k:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k+464)), 0, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i, i) i)(m, l0, k, l1, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av != 0 {
		goto l
	}
	K = 480
	L = k + K
	if u(L) < u(w+G*480) {
		x = x + K
		k = L
		goto k
	}
j:
	N = *I(p.Add(a, v(u(c))+136))
	if N == 0 {
		goto m
	}
	base.MemoryCopy(m, h, l1, N)
m:
	ax = *I(p.Add(a, v(u(c))+136))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h+ax)), 0, 1))) = b(O)
	ay = *I(p.Add(a, v(u(c))+124))
	y = ay + O
	*I(p.Add(a, v(u(c))+124)) = y
	az = *I(p.Add(a, v(u(c))+128))
	if y != az {
		goto n
	}
	*I(p.Add(a, v(u(c))+128)) = y << 1
n:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	*I(p.Add(a, v(u(l0))+4)) = h
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = aA | 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4)))
	if aB == q {
		s = q
		goto d
	}
	n = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 292, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+aD*480+-464)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	e = l1 + aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 296, 4)))
	switch aG + -2 {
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
		g = 0
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	}
a:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 304, 8)))
	if v(g) < v(ae) {
		goto A
	}
	af = g
B:
	*J(p.Add(a, v(u(n))+304)) = af
	s = q
d:
	m.G0 = o + 16
	return s
e:
	aW = m.G1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+496)), 0, 4)))
	s = aX
	goto d
h:
	z = *I(p.Add(a, v(u(c))+124))
	ap = *I(p.Add(a, v(u(c))+68))
	A = base.I32_rem_u_s(z, ap)
	if A != 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(c))+88))
	if u(z) <= u(C) {
		goto C
	}
	if C != 0 {
		goto D
	}
C:
	aY = *J(p.Add(a, v(u(c))+104))
	aZ = *J(p.Add(a, v(u(c))+96))
	a0 = *J(p.Add(a, v(u(c))+112))
	if v(aY+aZ) < v(a0) {
		goto E
	}
D:
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+496)), 0, 4))) = 135
	goto e
f:
	E = *I(p.Add(a, v(u(c))+12))
	if E == 0 {
		goto e
	}
	at = *I(p.Add(a, v(u(c))+72))
	h = E + at*A
	goto i
E:
	ar = Fn60776(m, c, o+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if ar != 0 {
		goto e
	}
	a1 = *J(p.Add(a, v(u(c))+96))
	a2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))))
	*J(p.Add(a, v(u(c))+96)) = a1 + a2
	goto f
c:
	return 0
l:
	V = *I(p.Add(a, v(u(c))+80))
	aJ = base.I32_div_s(x-V, i(480))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = aJ
	W = -480
	aK = m.G1
	X = aK + 496
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if aL == 48 {
		goto F
	}
	Y = 0
G:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 1))))
	if aM == 1 {
		goto H
	}
	Z = Y
I:
	aa = k + Z
	if u(aa) < u(V) {
		goto g
	}
	r = aa
J:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r+468)), 0, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i, i, i, i) i)(m, l0, r, l1, h, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO != 0 {
		goto g
	}
	ab = r + -480
	aQ = *I(p.Add(a, v(u(c))+80))
	if u(aQ) <= u(ab) {
		r = ab
		goto J
	}
g:
	aR = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = aR
	aS = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(c))+132)) = aS + 1
	*I(p.Add(a, v(u(c))+160)) = h
	aT = *I(p.Add(a, v(u(c))+136))
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+aT)), 0, 1))) = b(aU)
	aV = *I(p.Add(a, u(X)))
	s = aV
	goto d
b:
	ac = 0
	if ac < l {
		goto K
	}
	ad = ac
L:
	g = ad
	goto a
z:
	bc = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = bc
	goto b
w:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	g = bb
	goto a
v:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	l = ba
	goto b
s:
	aj = d(0)
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_le(ak, aj) != 0 {
		goto M
	}
	al = ak
N:
	g = base.I64_trunc_sat_f64_u(al)
	goto a
r:
	ag = f(0)
	ah = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if base.F32_le(ah, ag) != 0 {
		goto O
	}
	ai = ah
P:
	g = base.I64_trunc_sat_f32_u(ai)
	goto a
y:
	a8 = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	a9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	g = a8 | a9<<16
	goto a
x:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	aH = i(*B(p.Add(a, u(e))))
	aI = i(*B(p.Add(a, v(u(e))+1)))
	Q = P&255<<16 | aH | aI<<8
	if P < 0 {
		goto Q
	}
	R = Q
R:
	l = base.I64_extend_i32_s(R)
	goto b
u:
	a7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	g = a7
	goto a
q:
	a6 = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	l = a6
	goto b
t:
	a5 = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	g = a5
	goto a
p:
	a4 = j(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	l = a4
	goto b
o:
	a3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	g = a3
	goto a
Q:
	R = Q | -16777216
	goto R
O:
	ai = ag
	goto P
M:
	al = aj
	goto N
K:
	ad = l
	goto L
A:
	af = ae
	goto B
F:
	Y = W
	goto G
H:
	Z = W
	goto I
}
func Fn61240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, c, q, r, s, t, w, x, y, d, z, A i
	var B, C, D, E, F, e, G, H, J, K, L, N, O, f, P, Q i
	var R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, h, ad, ae i
	var af, ag, ah, ai, aj, j, ak, al, am, an, ao i
	k = m.G0
	b = k - 16
	m.G0 = b
	Fn61239(m, l0, l1, l2, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	*I(p.Add(a, v(u(b))+8)) = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1028, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, c, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if -1 < r {
		goto c
	}
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = w
	*I(p.Add(a, u(l3))) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+12)) = y
	*I(p.Add(a, v(u(b))+8)) = x
	d = *I(p.Add(a, u(l5)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1028, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, d, b+12, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if -1 < A {
		goto c
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(l2))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+12)) = F
	*I(p.Add(a, v(u(b))+8)) = E
	e = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, e, b+12, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if -1 < H {
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, u(l1))) = K
c:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = O
	*I(p.Add(a, v(u(b))+8)) = N
	f = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1028, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, f, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if -1 < Q {
		goto b
	}
	S = *I(p.Add(a, u(l3)))
	T = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = T
	*I(p.Add(a, u(l4))) = S
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(b))+12)) = V
	*I(p.Add(a, v(u(b))+8)) = U
	g = *I(p.Add(a, u(l5)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, g, b+12, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if -1 < X {
		goto b
	}
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = aa
	*I(p.Add(a, u(l3))) = Z
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+12)) = ac
	*I(p.Add(a, v(u(b))+8)) = ab
	h = *I(p.Add(a, u(l5)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1028, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, h, b+12, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if -1 < ae {
		goto b
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ah
	*I(p.Add(a, u(l2))) = ag
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+12)) = aj
	*I(p.Add(a, v(u(b))+8)) = ai
	j = *I(p.Add(a, u(l5)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1028, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, j, b+12, b+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if -1 < al {
		goto b
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ao
	*I(p.Add(a, u(l1))) = an
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn61243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, c, q, r, s, t, w, x, y, d, z, A i
	var B, C, D, E, F, e, G, H, J, K, L, N, O, f, P, Q i
	var R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, h, ad, ae i
	var af, ag, ah, ai, aj, j, ak, al, am, an, ao i
	k = m.G0
	b = k - 16
	m.G0 = b
	Fn61242(m, l0, l1, l2, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	*I(p.Add(a, v(u(b))+8)) = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1028, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, c, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if -1 < r {
		goto c
	}
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = w
	*I(p.Add(a, u(l3))) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+12)) = y
	*I(p.Add(a, v(u(b))+8)) = x
	d = *I(p.Add(a, u(l5)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1028, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, d, b+12, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if -1 < A {
		goto c
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(l2))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+12)) = F
	*I(p.Add(a, v(u(b))+8)) = E
	e = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, e, b+12, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if -1 < H {
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, u(l1))) = K
c:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = O
	*I(p.Add(a, v(u(b))+8)) = N
	f = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1028, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, f, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if -1 < Q {
		goto b
	}
	S = *I(p.Add(a, u(l3)))
	T = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = T
	*I(p.Add(a, u(l4))) = S
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(b))+12)) = V
	*I(p.Add(a, v(u(b))+8)) = U
	g = *I(p.Add(a, u(l5)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, g, b+12, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if -1 < X {
		goto b
	}
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = aa
	*I(p.Add(a, u(l3))) = Z
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+12)) = ac
	*I(p.Add(a, v(u(b))+8)) = ab
	h = *I(p.Add(a, u(l5)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1028, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, h, b+12, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if -1 < ae {
		goto b
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ah
	*I(p.Add(a, u(l2))) = ag
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+12)) = aj
	*I(p.Add(a, v(u(b))+8)) = ai
	j = *I(p.Add(a, u(l5)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1028, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, j, b+12, b+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if -1 < al {
		goto b
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ao
	*I(p.Add(a, u(l1))) = an
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn61246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, c, q, r, s, t, w, x, y, d, z, A i
	var B, C, D, E, F, e, G, H, J, K, L, N, O, f, P, Q i
	var R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, h, ad, ae i
	var af, ag, ah, ai, aj, j, ak, al, am, an, ao i
	k = m.G0
	b = k - 16
	m.G0 = b
	Fn61245(m, l0, l1, l2, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	*I(p.Add(a, v(u(b))+8)) = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1028, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, c, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if -1 < r {
		goto c
	}
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = w
	*I(p.Add(a, u(l3))) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+12)) = y
	*I(p.Add(a, v(u(b))+8)) = x
	d = *I(p.Add(a, u(l5)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1028, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, d, b+12, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if -1 < A {
		goto c
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(l2))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+12)) = F
	*I(p.Add(a, v(u(b))+8)) = E
	e = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, e, b+12, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if -1 < H {
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, u(l1))) = K
c:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = O
	*I(p.Add(a, v(u(b))+8)) = N
	f = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1028, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, f, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if -1 < Q {
		goto b
	}
	S = *I(p.Add(a, u(l3)))
	T = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = T
	*I(p.Add(a, u(l4))) = S
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(b))+12)) = V
	*I(p.Add(a, v(u(b))+8)) = U
	g = *I(p.Add(a, u(l5)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, g, b+12, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if -1 < X {
		goto b
	}
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = aa
	*I(p.Add(a, u(l3))) = Z
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+12)) = ac
	*I(p.Add(a, v(u(b))+8)) = ab
	h = *I(p.Add(a, u(l5)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1028, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, h, b+12, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if -1 < ae {
		goto b
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ah
	*I(p.Add(a, u(l2))) = ag
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+12)) = aj
	*I(p.Add(a, v(u(b))+8)) = ai
	j = *I(p.Add(a, u(l5)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1028, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, j, b+12, b+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if -1 < al {
		goto b
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ao
	*I(p.Add(a, u(l1))) = an
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn61498(m *base.Module) {
	a := m.M
	var Q, e, R, c, S, T, V, l, W, X, o, q, f, r, Y, s i
	var t, Z, w, aa, h, x, ab, d, y, ac, z, ad, ae, A, C, af i
	var D, E, ag, F, ah, ai, aj, ak, al, am, G, an, ao, H, K, ap i
	var n, L, N, O, aq, ar, as, P, at, au, av, g, aw, ax, ay, az j
	var aA j
	Q = m.G0
	e = Q - 16
	m.G0 = e
	R = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(R+544)), 0, 4)))
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2204, 8))) = 0
	S = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if S != 1 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if T != 1 {
		goto e
	}
	V = i(*B(p.Add(a, v(u(c))+436)))
	if V != 1 {
		goto a
	}
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3296, 4)))
	if l == 0 {
		goto a
	}
	W = i(*B(p.Add(a, v(u(c))+2)))
	if W != 0 {
		goto f
	}
	X = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if o == X {
		goto g
	}
	q = *I(p.Add(a, v(u(c))+12))
	f = q
h:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = -1
	r = f + 32
	if u(r) < u(q+o<<5) {
		f = r
		goto h
	}
g:
	Y = 1
	*B(p.Add(a, v(u(c))+2)) = b(Y)
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	t = *I(p.Add(a, v(u(c))+12))
	Z = i(*B(p.Add(a, v(u(l))+5)))
	if Z != 1 {
		goto i
	}
	w = 0
	aa = m.G0
	h = aa - 16
	m.G0 = h
	x = Fn9115(m, w, 1, h+8)
	a = m.M
	if x == w {
		goto j
	}
	ab = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+28)), 0, 4))) = x
k:
	m.G0 = h + 16
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	as = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))))
	P = ar*1000000000 + as
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3312, 8))) = P
	d = t + s<<5
	at = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = at + 1
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	av = *J(p.Add(a, v(u(c))+3304))
	g = P - av
	*J(p.Add(a, v(u(d))+8)) = au + g
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(aw) <= v(g) {
		goto l
	}
	*J(p.Add(a, v(u(d))+16)) = g
l:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(g) <= v(ax) {
		goto c
	}
	*J(p.Add(a, v(u(d))+24)) = g
c:
	ac = i(*B(p.Add(a, k[106])))
	if ac != 1 {
		goto b
	}
	z = c + 3248
	az = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(c))+3264)) = az
	ad = i(*B(p.Add(a, v(u(c))+440)))
	if ad != 1 {
		goto d
	}
	ae = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18695424, 4)))
	if A == ae {
		goto d
	}
	C = *I(p.Add(a, v(u(c))+1376))
	af = *I(p.Add(a, v(u(c))+1380))
	D = 96
	base.MemoryCopy(m, af+C*D, z, D)
	E = C + 1
	if u(E) < u(A) {
		F = E
		goto m
	}
	ag = 1
	*B(p.Add(a, v(u(c))+1372)) = b(ag)
	F = 0
m:
	*I(p.Add(a, v(u(c))+1376)) = F
d:
	ah = i(*B(p.Add(a, v(u(c))+441)))
	if ah != 1 {
		goto b
	}
	ai = 0
	aj = *I(p.Add(a, k[107]))
	if aj == ai {
		goto b
	}
	ak = 0
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ak, i(18689600), 4))), base.Ui32(i(1))))
	am = *I(p.Add(a, k[107]))
	G = base.I32_rem_u_s(al, am)
	if G != 0 {
		goto n
	}
	an = 1
	*B(p.Add(a, k[108])) = b(an)
n:
	ao = *I(p.Add(a, k[109]))
	H = 96
	base.MemoryCopy(m, ao+G*H, z, H)
b:
	*I(p.Add(a, v(u(c))+3296)) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3348, 4)))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*J(p.Add(a, v(u(c))+552)) = aA
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	*I(p.Add(a, v(u(c))+568)) = ap
a:
	m.G0 = e + 16
	return
i:
	y = t + s<<5
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(y))) = ay + 1
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	L = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*J(p.Add(a, u(e))) = O
	aq = L - O*N
	*U(p.Add(a, v(u(e))+8)) = u(aq)
	goto k
}
func Fn61647(m *base.Module, l0 int32) int32 {
	var E u
	a := m.M
	var d, h, F, n, G, H, o, K, L, q, N, O, r, P, Q, s i
	var R, S, T, t, e, l, W, X, Y, Z, w, aa, c, ab, x, y i
	var ac, ad, ae, z, af, ag, A, ah, ai, C, f, aj, ak, al, am, an i
	var ao, ap, aq i
	var D, g j
	_, _ = K, P
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18666880, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, 0, 18666884, 4))) = d
	F = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18666892), 4))), u(F))
	*I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, 0, 18666956, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, 0, 18667084, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 18667088, 4))) = d
	if h == d {
		C = d
		goto c
	}
	n = Fn61769(m, 18659456, h, 4160, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, k[110])) = n
	if n == 0 {
		goto b
	}
	H = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	if o == H {
		goto d
	}
	K = 0
	L = *I(p.Add(a, k[111]))
	q = Fn61769(m, 18659712, L, o, 32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, k[112])) = q
	if q == 0 {
		goto b
	}
d:
	O = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	if r == O {
		goto e
	}
	P = 0
	Q = *I(p.Add(a, k[111]))
	s = Fn61769(m, 18659968, Q, r, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, k[113])) = s
	if s == 0 {
		goto b
	}
e:
	S = 0
	T = *I(p.Add(a, k[111]))
	if T == S {
		goto f
	}
	t = 0
	e = t
	l = t
g:
	E++
	if E&2047 == 0 {
		base.SpinRelax()
	}
	W = 0
	X = *I(p.Add(a, k[113]))
	Y = *I(p.Add(a, k[114]))
	Z = *I(p.Add(a, k[112]))
	w = *I(p.Add(a, k[115]))
	aa = *I(p.Add(a, k[110]))
	c = aa + l
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	x = ab&-4 + 5
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(x))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 4))) = Z + w*e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 1))) = b(W)
	base.MemoryFill(m, c+236, i(0), i(40))
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = -1
	base.MemoryFill(m, c+312, i(0), i(192))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = g
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 1))) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+508)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 4))) = X + Y*e
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c+528, i(0), 8))), v(g))
	ac = *I(p.Add(a, k[1]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+516)), 0, 4))) = ad
	ae = x & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(ae))
	z = e + 1
	af = *I(p.Add(a, k[111]))
	if u(z) < u(af) {
		e = z
		l = l + 4160
		goto g
	}
f:
	ag = 0
	A = *I(p.Add(a, k[110]))
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	ai = ah&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), u(ai))
	C = ag
c:
	return C
b:
	f = 0
	aj = *I(p.Add(a, k[111]))
	ak = *I(p.Add(a, k[110]))
	Fn61770(m, 18659456, aj, 4160, ak)
	a = m.M
	al = *I(p.Add(a, k[111]))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	an = *I(p.Add(a, k[112]))
	Fn61770(m, 18659712, al, am, an)
	a = m.M
	ao = *I(p.Add(a, k[111]))
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	aq = *I(p.Add(a, k[113]))
	Fn61770(m, 18659968, ao, ap, aq)
	a = m.M
	*I(p.Add(a, k[112])) = f
	*I(p.Add(a, k[110])) = f
	*I(p.Add(a, k[113])) = f
	*I(p.Add(a, k[111])) = f
	return 1
a:
	return 0
}
func Fn61881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bH, c, bI, bJ, Z, aa, d, ab, bK, bL, ac, ad, D, n, o, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, bM, bN, ao, ap, e, aq, bO i
	var bP, bQ, bR, ar, as, f, at, bS, bT, au, av, q, g, r, aw, ax i
	var G, ay, az, H, aA, aB, K, s, aC, aD, aE, aF, bU, bV, aG, aH i
	var h, aI, bW, bX, aJ, bY, aK, t, k, w, aL, aM, L, aN, aO, N i
	var aP, aQ, O, x, aR, aS, aT, aU, bZ, b0, aV, aW, l, aX, b1, b2 i
	var aY, aZ, E, y, z, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var b3, bb, F, A, C, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var P, bm, b4, b5, b6, b7, bn, b8, bo, Q, R, S, bp, b9, ca, cb j
	var cc, bq, cd, br, bs, ce, cf, cg, ch, bt, ci, bu, T, U, bv, cj j
	var ck, cl, cm, bw, cn, bx, by, co, cp, cq, cr, bz, cs, bA, V, W j
	var bB, ct, cu, cv, cw, bC, cx, bD, X, bE, cy, cz, cA, cB, bF, cC j
	var bG, Y j
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if bH != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if bI != 0 {
		goto f
	}
	bJ = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if Z == bJ {
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = aa
h:
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = -1
	ab = d + 32
	if u(ab) < u(aa+Z<<5) {
		d = ab
		goto h
	}
g:
	bK = 1
	*B(p.Add(a, v(u(l1))+2)) = b(bK)
f:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if ad == ac {
		goto i
	}
	D = ac
j:
	n = c + D
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if bm == 0 {
		goto k
	}
	o = bL + D
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(o))) = b4 + bm
	ae = 8
	af = o + ae
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	ag = n + ae
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(af))) = b5 + b6
	ah = 16
	ai = o + ah
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	aj = n + ah
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	if v(b7) <= v(bn) {
		goto l
	}
	*J(p.Add(a, u(ai))) = bn
l:
	ak = 24
	al = o + ak
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	am = n + ak
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if v(bo) <= v(b8) {
		goto m
	}
	*J(p.Add(a, u(al))) = bo
m:
	Q = 0
	*J(p.Add(a, u(n))) = Q
	*J(p.Add(a, u(ag))) = Q
	*J(p.Add(a, u(aj))) = -1
	*J(p.Add(a, u(am))) = Q
k:
	an = D + 32
	if u(c+an) < u(c+ad<<5) {
		D = an
		goto j
	}
i:
	return
a:
	return
e:
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if bM != 0 {
		goto n
	}
	bN = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if ao == bN {
		goto o
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = ap
p:
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = -1
	aq = e + 32
	if u(aq) < u(ap+ao<<5) {
		e = aq
		goto p
	}
o:
	bO = 1
	*B(p.Add(a, v(u(l2))+2)) = b(bO)
n:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	if bQ != 0 {
		goto q
	}
	bR = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if ar == bR {
		goto r
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	f = as
s:
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = -1
	at = f + 32
	if u(at) < u(as+ar<<5) {
		f = at
		goto s
	}
r:
	bS = 1
	*B(p.Add(a, v(u(l3))+2)) = b(bS)
q:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if av == au {
		goto t
	}
	q = au
u:
	g = c + q
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if bp == 0 {
		goto v
	}
	r = bP + q
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(r))) = b9 + bp
	aw = 8
	ax = r + aw
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	G = g + aw
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(ax))) = ca + cb
	ay = 16
	az = r + ay
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	H = g + ay
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	if v(cc) <= v(bq) {
		goto w
	}
	*J(p.Add(a, u(az))) = bq
w:
	aA = 24
	aB = r + aA
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	K = g + aA
	br = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if v(br) <= v(cd) {
		goto x
	}
	*J(p.Add(a, u(aB))) = br
x:
	bs = *J(p.Add(a, u(g)))
	if bs == 0 {
		goto c
	}
	s = bT + q
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = ce + bs
	aC = s + 8
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	cg = *J(p.Add(a, u(G)))
	*J(p.Add(a, u(aC))) = cf + cg
	aD = s + 16
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	bt = *J(p.Add(a, u(H)))
	if v(ch) <= v(bt) {
		goto y
	}
	*J(p.Add(a, u(aD))) = bt
y:
	aE = s + 24
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	bu = *J(p.Add(a, u(K)))
	if v(bu) <= v(ci) {
		goto c
	}
	*J(p.Add(a, u(aE))) = bu
c:
	T = 0
	*J(p.Add(a, u(g))) = T
	*J(p.Add(a, u(G))) = T
	*J(p.Add(a, u(H))) = -1
	*J(p.Add(a, u(K))) = T
v:
	aF = q + 32
	if u(c+aF) < u(c+av<<5) {
		q = aF
		goto u
	}
t:
	return
b:
	if l2 == 0 {
		goto z
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if bU != 0 {
		goto A
	}
	bV = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if aG == bV {
		goto B
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = aH
C:
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
	aI = h + 32
	if u(aI) < u(aH+aG<<5) {
		h = aI
		goto C
	}
B:
	bW = 1
	*B(p.Add(a, v(u(l2))+2)) = b(bW)
A:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aJ = 0
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if aK == aJ {
		goto D
	}
	t = aJ
E:
	k = c + t
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if bv == 0 {
		goto F
	}
	w = bX + t
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(w))) = cj + bv
	aL = 8
	aM = w + aL
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	L = k + aL
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(aM))) = ck + cl
	aN = 16
	aO = w + aN
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	N = k + aN
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	if v(cm) <= v(bw) {
		goto G
	}
	*J(p.Add(a, u(aO))) = bw
G:
	aP = 24
	aQ = w + aP
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	O = k + aP
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	if v(bx) <= v(cn) {
		goto H
	}
	*J(p.Add(a, u(aQ))) = bx
H:
	by = *J(p.Add(a, u(k)))
	if by == 0 {
		goto d
	}
	x = bY + t
	co = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(x))) = co + by
	aR = x + 8
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	cq = *J(p.Add(a, u(L)))
	*J(p.Add(a, u(aR))) = cp + cq
	aS = x + 16
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	bz = *J(p.Add(a, u(N)))
	if v(cr) <= v(bz) {
		goto I
	}
	*J(p.Add(a, u(aS))) = bz
I:
	aT = x + 24
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	bA = *J(p.Add(a, u(O)))
	if v(bA) <= v(cs) {
		goto d
	}
	*J(p.Add(a, u(aT))) = bA
d:
	V = 0
	*J(p.Add(a, u(k))) = V
	*J(p.Add(a, u(L))) = V
	*J(p.Add(a, u(N))) = -1
	*J(p.Add(a, u(O))) = V
F:
	aU = t + 32
	if u(c+aU) < u(c+aK<<5) {
		t = aU
		goto E
	}
D:
	return
z:
	if l3 == 0 {
		goto J
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	if bZ != 0 {
		goto K
	}
	b0 = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if aV == b0 {
		goto L
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	l = aW
M:
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
	aX = l + 32
	if u(aX) < u(aW+aV<<5) {
		l = aX
		goto M
	}
L:
	b1 = 1
	*B(p.Add(a, v(u(l3))+2)) = b(b1)
K:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aY = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if aZ == aY {
		goto N
	}
	E = aY
O:
	y = c + E
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if bB == 0 {
		goto P
	}
	z = b2 + E
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(z))) = ct + bB
	a0 = 8
	a1 = z + a0
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	a2 = y + a0
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	*J(p.Add(a, u(a1))) = cu + cv
	a3 = 16
	a4 = z + a3
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	a5 = y + a3
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	if v(cw) <= v(bC) {
		goto Q
	}
	*J(p.Add(a, u(a4))) = bC
Q:
	a6 = 24
	a7 = z + a6
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8)))
	a8 = y + a6
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
	if v(bD) <= v(cx) {
		goto R
	}
	*J(p.Add(a, u(a7))) = bD
R:
	X = 0
	*J(p.Add(a, u(y))) = X
	*J(p.Add(a, u(a2))) = X
	*J(p.Add(a, u(a5))) = -1
	*J(p.Add(a, u(a8))) = X
P:
	a9 = E + 32
	if u(c+a9) < u(c+aZ<<5) {
		E = a9
		goto O
	}
N:
	return
J:
	ba = 0
	b3 = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if bb == ba {
		goto S
	}
	F = ba
T:
	A = c + F
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if bE == 0 {
		goto U
	}
	C = b3 + F
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(C))) = cy + bE
	bc = 8
	bd = C + bc
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	be = A + bc
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	*J(p.Add(a, u(bd))) = cz + cA
	bf = 16
	bg = C + bf
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	bh = A + bf
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	if v(cB) <= v(bF) {
		goto V
	}
	*J(p.Add(a, u(bg))) = bF
V:
	bi = 24
	bj = C + bi
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	bk = A + bi
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	if v(bG) <= v(cC) {
		goto W
	}
	*J(p.Add(a, u(bj))) = bG
W:
	Y = 0
	*J(p.Add(a, u(A))) = Y
	*J(p.Add(a, u(be))) = Y
	*J(p.Add(a, u(bh))) = -1
	*J(p.Add(a, u(bk))) = Y
U:
	bl = F + 32
	if u(c+bl) < u(c+bb<<5) {
		F = bl
		goto T
	}
S:
	goto a
	goto a
}
func Fn63166(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var a2, b, B, V, W, g, j, d, X, e, Y, Z, C, a3, h, aa i
	var a4, ab, ac, ad, ae, af, a5, ag, ah, D, E, a6, a7, ai, a8, a9 i
	var ba, bb, bc, aj, F, ak, l, bd, n, be, bf, al, am, an, bg, bh i
	var ao, G, o, bi, bj, ap, aq, ar, as, bk, at, H, bl, bm, bn, bo i
	var bp, bq, au, J, av, q, br, r, bs, bt, aw, ax, ay, bu, bv, az i
	var K, s, bw, aA, aB, aC, aD, bx, aE, L, by, bz, bA, bB, bC, bD i
	var aF, N, aG, t, bE, w, bF, bG, aH, aI, aJ, bH, bI, aK, O, x i
	var bJ, bK, aL, aM, aN, aO, bL, aP, P, bM, bN, bO, bP, bQ, bR, aQ i
	var Q, aR, y, bS, z, bT, bU, aS, aT, aU, bV, bW, aV, R, A, bX i
	var bY, aW, aX, aY, aZ, bZ, a0, S, b0, b1, b2, b3, b4, b5, a1, b6 i
	var T, f i
	_, _, _, _ = be, bs, bF, bT
	a2 = m.G0
	b = a2 - 32
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+20)) = B
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+24)) = V
	W = 137
	if 8 < u(B) {
		f = W
		goto a
	}
	g = l0 + 24
	j = b + 20
	d = b + 16
	X = B
	e = V
m:
	switch X + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	case 5:
		goto r
	}
b:
	a1 = 0
	*I(p.Add(a, v(u(l0))+24)) = a1
	b6 = *I(p.Add(a, v(u(l0))+20))
	T = b6 + 1
	*I(p.Add(a, v(u(l0))+20)) = T
	if u(T) < 9 {
		X = T
		e = a1
		goto m
	}
	f = W
a:
	m.G0 = b + 32
	return f
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	aQ = 18569360
	*I(p.Add(a, v(u(b))+12)) = aQ
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(Q) {
		goto d
	}
	aR = Q & 255
	y = i(u(Q) >> 8)
s:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	bS = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+y<<2, i(0), 4)))))
	if z == bS {
		goto d
	}
	bT = 68
	bU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	aS = 224
	aT = aR * aS
	aU = bU + aT
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(72), 4)))))
	aV = bV + bW*aS
	if u(aV) <= u(aU) {
		goto e
	}
	R = aT
	A = aU
t:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A+4, i(0), 4)))))
	if bX&3 != 2 {
		goto u
	}
	bY = base.I32_div_s(R, i(224))
	aW = bY + y<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aW
	a0 = aW + 1
	S = A
v:
	*I(p.Add(a, u(d))) = a0
	if S == 0 {
		goto b
	}
	b0 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = b0
	b1 = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = b1 + 1
	b2 = *I(p.Add(a, u(l0)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 84, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, l0, S)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	f = b4
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	aF = 18548520
	*I(p.Add(a, v(u(b))+12)) = aF
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16777215 < u(N) {
		goto f
	}
	aG = N & 4095
	t = i(u(N) >> 12)
w:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	bE = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+t<<2, i(0), 4)))))
	if w == bE {
		goto f
	}
	bF = 68
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	aH = 704
	aI = aG * aH
	aJ = bG + aI
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(72), 4)))))
	aK = bH + bI*aH
	if u(aK) <= u(aJ) {
		goto i
	}
	O = aI
	x = aJ
x:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if bJ&3 != 2 {
		goto y
	}
	bK = base.I32_div_s(O, i(704))
	aL = bK + t<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aL
	aP = aL + 1
	P = x
z:
	*I(p.Add(a, u(d))) = aP
	if P == 0 {
		goto b
	}
	bM = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = bM
	bN = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = bN + 1
	bO = *I(p.Add(a, u(l0)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 80, 4)))
	bQ = m.T0[bP].(func(*base.Module, i, i) i)(m, l0, P)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	f = bQ
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	au = 18547316
	*I(p.Add(a, v(u(b))+12)) = au
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(J) {
		goto g
	}
	av = J & 255
	q = i(u(J) >> 8)
A:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	br = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18547464+q<<2, i(0), 4)))))
	if r == br {
		goto g
	}
	bs = 68
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aw = 6
	ax = av << (uint(aw) % 32)
	ay = bt + ax
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	az = bu + bv<<(uint(aw)%32)
	if u(az) <= u(ay) {
		goto j
	}
	K = ax
	s = ay
B:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s+4, i(0), 4)))))
	if bw&3 != 2 {
		goto C
	}
	aA = K>>6 + q<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aA
	aE = aA + 1
	L = s
D:
	*I(p.Add(a, u(d))) = aE
	if L == 0 {
		goto b
	}
	by = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = by
	bz = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = bz + 1
	bA = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 76, 4)))
	bC = m.T0[bB].(func(*base.Module, i, i) i)(m, l0, L)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	f = bC
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	aj = 18543040
	*I(p.Add(a, v(u(b))+12)) = aj
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 1048575 < u(F) {
		goto h
	}
	ak = F & 1023
	l = i(u(F) >> 10)
E:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	bd = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18543188+l<<2, i(0), 4)))))
	if n == bd {
		goto h
	}
	be = 68
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	al = 72
	am = ak * al
	an = bf + am
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	ao = bg + bh*al
	if u(ao) <= u(an) {
		goto k
	}
	G = am
	o = an
F:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+4, i(0), 4)))))
	if bi&3 != 2 {
		goto G
	}
	bj = base.I32_div_s(G, i(72))
	ap = bj + l<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ap
	at = ap + 1
	H = o
H:
	*I(p.Add(a, u(d))) = at
	if H == 0 {
		goto b
	}
	bl = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = bl
	bm = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = bm + 1
	bn = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 72, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i) i)(m, l0, H)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	f = bp
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 18543032
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = e & 16777215
	Y = 24
	*I(p.Add(a, v(u(b))+16)) = i(u(e) >> (uint(Y) % 32))
	Z = b + 28
	C = b + Y
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 1 < u(aa) {
		goto l
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	ab = aa
	ac = a4
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2+i(k[116]))), 0, 4)))
	*I(p.Add(a, v(u(h))+8)) = ad
	ae = Fn62382(m, ad, h+12, C)
	a = m.M
	af = *I(p.Add(a, u(d)))
	if ae == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = af
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(j))) = a5 + 1
	E = ae
K:
	m.G0 = h + 16
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	a7 = *I(p.Add(a, v(u(b))+24))
	ai = a6<<24 + a7
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ai
	if E == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = ai + 1
	a8 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = a8
	a9 = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 68, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, l0, E)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	f = bb
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 2
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = D
	E = D
	goto K
J:
	*I(p.Add(a, u(d))) = af + 1
	ag = 0
	*I(p.Add(a, u(j))) = ag
	ah = *I(p.Add(a, u(d)))
	if u(ah) < 2 {
		ab = ah
		ac = ag
		goto I
	}
	goto l
c:
	return 0
h:
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aj, i(8), 4)))))
	at = bk
	H = 0
	goto H
k:
	as = l + 1
	if as != 1024 {
		ak = 0
		l = as
		goto E
	}
	goto h
G:
	aq = 72
	ar = o + aq
	if u(ar) < u(ao) {
		G = G + aq
		o = ar
		goto F
	}
	goto k
g:
	bx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, au, i(8), 4)))))
	aE = bx
	L = 0
	goto D
j:
	aD = q + 1
	if aD != 256 {
		av = 0
		q = aD
		goto A
	}
	goto g
C:
	aB = 64
	aC = s + aB
	if u(aC) < u(az) {
		K = K + aB
		s = aC
		goto B
	}
	goto j
f:
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aF, i(8), 4)))))
	aP = bL
	P = 0
	goto z
i:
	aO = t + 1
	if aO != 4096 {
		aG = 0
		t = aO
		goto w
	}
	goto f
y:
	aM = 704
	aN = x + aM
	if u(aN) < u(aK) {
		O = O + aM
		x = aN
		goto x
	}
	goto i
d:
	bZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aQ, i(8), 4)))))
	a0 = bZ
	S = 0
	goto v
e:
	aZ = y + 1
	if aZ != 256 {
		aR = 0
		y = aZ
		goto s
	}
	goto d
u:
	aX = 224
	aY = A + aX
	if u(aY) < u(aV) {
		R = R + aX
		A = aY
		goto t
	}
	goto e
	goto e
}
func Fn63415(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, z, A, C, o, D, q, E, F, G, r, g, H, K, h, s i
	var t, l, c, d, L, N, n, O, P, w, x, y, Q i
	var f, R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag j
	var ah, ai, aj, ak, al, am, an, ao, ap, aq j
	_, _, _, _ = F, N, O, Q
	e = Fn9012(m, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = f
	*I(p.Add(a, v(u(e))+4)) = 15048116
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = f
	*I(p.Add(a, u(e))) = 11562008
	*I(p.Add(a, v(u(e))+8)) = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 8))) = f
	A = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	o = 17822468
	D = i(*B(p.Add(a, base.MemoryEA(m, 17822468, 0, 1))))
	if D&15 != 0 {
		goto c
	}
	q = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if E == q {
		goto d
	}
c:
	F = Fn9547(m, o, 0)
	a = m.M
d:
	G = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17822504, 4)))
	if r == G {
		goto b
	}
	g = Fn13858(m, C+4, r*544)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	K = 0
	h = *I(p.Add(a, k[117]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s == h {
		y = K
		goto e
	}
	t = 0
	l = s
	c = g
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	L = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = L
	N = Fn9465(m, c, d)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4))) = n
	if n != 0 {
		O = Fn9466(m, c+68, d+46, n)
		a = m.M
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 1))) = b(P)
	R = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 8))) = R
	S = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = S
	T = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 352, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 8))) = T
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8))) = V
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 360, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8))) = W
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 364, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 8))) = X
	Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 368, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 8))) = Y
	Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 8))) = Z
	aa = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 376, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = aa
	ab = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 380, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 8))) = ab
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 384, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = ac
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 388, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = ad
	ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 8))) = ae
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 396, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = af
	ag = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 400, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 8))) = ag
	ah = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 404, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8))) = ah
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 408, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 8))) = ai
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 412, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8))) = 0
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 4))))
	*J(p.Add(a, v(u(c))+480)) = ak
	al = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 420, 4))))
	*J(p.Add(a, v(u(c))+488)) = al
	am = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 424, 4))))
	*J(p.Add(a, v(u(c))+496)) = am
	an = *J(p.Add(a, v(u(d))+312))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 8))) = an
	ao = *J(p.Add(a, v(u(d))+320))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 8))) = ao
	ap = *J(p.Add(a, v(u(d))+328))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = ap
	aq = *J(p.Add(a, v(u(d))+336))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 8))) = aq
	w = t + 1
	x = *I(p.Add(a, v(u(l))+4))
	if x != h {
		t = w
		l = x
		c = c + 544
		goto f
	}
	y = w
e:
	*I(p.Add(a, v(u(e))+24)) = y
	*I(p.Add(a, v(u(e))+20)) = g
b:
	Q = Fn9550(m, 17822468)
	a = m.M
	return e
a:
	return 0
}
func Fn64551(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, C, b, D, E, h, l, F, G, H, K, L, N, d, e, O i
	var P, Q, R, S, n, T, g, o, q, U, V, r, s, W, X, Y i
	var Z, aa, t, ab, w, ac, x, ad, y, ae, af, ag, ah, ai, aj, ak i
	var al, c, f i
	var am, an, ao, z, ap, aq, ar j
	A = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, 0, 11578660, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = D
	am = *J(p.Add(a, k[118]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = am
	an = *J(p.Add(a, k[119]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = an
	ao = *J(p.Add(a, k[120]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = ao
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = z
	*J(p.Add(a, u(b))) = z
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch F {
	case 0, 1:
		goto f
	case 2:
		goto d
	default:
		f = A
	}
c:
	m.G0 = b + 80
	return f
d:
	K = Fn55852(m, E, l0+20, h+l, b, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	f = 0
	goto c
f:
	G = Fn64552(m, l0, h, l, b+16)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		f = G
		goto c
	}
a:
	return 0
h:
	f = c
	goto c
g:
	N = *I(p.Add(a, v(u(b))+16))
	if N != 1 {
		goto i
	}
	d = *I(p.Add(a, v(u(b))+4))
	e = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if O == 0 {
		goto j
	}
	P = Fn64552(m, l0, e, d, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
b:
	if c == 0 {
		goto d
	}
	goto h
i:
	ah = *I(p.Add(a, u(b)))
	ai = *I(p.Add(a, v(u(b))+4))
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l0, ah, ai, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto b
j:
	R = 0
	S = *I(p.Add(a, k[121]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = S
	ap = *J(p.Add(a, k[118]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ap
	aq = *J(p.Add(a, k[119]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aq
	ar = *J(p.Add(a, k[120]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ar
	if d < 1 {
		s = R
		goto k
	}
	n = e + d
	T = *I(p.Add(a, v(u(l0))+16))
	g = e
	o = 0
l:
	q = o + 1
	U = Fn65626(m, T, g, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = g + U
	if u(r) < u(n) {
		g = r
		o = q
		goto l
	}
	s = q
k:
	W = i(*B(p.Add(a, v(u(b))+29)))
	if W == 0 {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 23987724, 4)))
	if X <= s {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l0, e, d, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto b
e:
	*I(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+16)) = 2
	t = 0
	ab = *I(p.Add(a, v(u(l0))+4))
	w = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, l0, t, t, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto b
	}
	x = Fn64552(m, l0, e, d, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = 3
	y = 0
	ae = *I(p.Add(a, v(u(l0))+4))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, l0, y, y, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = 1
	c = af
	goto b
}
func Fn65501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Y, b, l, Z, aa, w, ab, e, G, c, x, n, ac, ad, y, ae i
	var H, o, z, af, ag, A, ah, J, K, q, d, L, h, j, N, f i
	var O, r, s, ai, aj, B, ak, P, Q, R, S, T, U, C, g, t i
	var D, E, V, W, X, F, k i
	Y = m.G0
	b = Y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	l = l1 + l2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	w = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w < 1 {
		P = l1
		Q = w
		goto e
	}
	e = l1
	G = w
	c = 0
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	switch x + -43 {
	case 0:
		o = c
		goto b
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if x == 9 {
		o = c
		goto b
	}
	if x == 32 {
		o = c
		goto b
	}
j:
	n = base.I32_div_u_s(i(-1), l3)
	ac = *I(p.Add(a, v(u(l0))+108))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	y = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, e, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 1 <= y {
		goto l
	}
	H = 0
	S = y
	T = H
	U = H
	C = e
m:
	if S == 0 {
		goto n
	}
	g = U
	t = C
	D = T
f:
	if l4 == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
o:
	if t != e {
		goto p
	}
	*I(p.Add(a, u(l5))) = 18
	k = 0
c:
	m.G0 = b + 16
	return k
p:
	if c == 0 {
		goto q
	}
	E = -2147483648
	if u(E) < u(g) {
		F = E
		goto d
	}
	W = E
r:
	if D != 0 {
		F = W
		goto d
	}
	if c != 0 {
		goto s
	}
	X = g
t:
	k = X
	goto c
n:
	if l4 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
u:
	*I(p.Add(a, u(l5))) = 25
	k = 0
	goto c
e:
	if l4 == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = P
v:
	if Q != 0 {
		goto w
	}
	R = 25
x:
	*I(p.Add(a, u(l5))) = R
	k = 0
	goto c
a:
	return 0
l:
	J = 0
	K = y
	q = J
	d = J
	L = e
y:
	h = L + K
	j = *I(p.Add(a, v(u(b))+12))
	N = j + -48
	if u(N) < 10 {
		f = N
		goto g
	}
	if 25 < u(j+-65) {
		goto z
	}
	f = j + -55
g:
	*I(p.Add(a, v(u(b))+12)) = f
	if l3 <= f {
		g = d
		t = h
		D = q
		goto f
	}
	O = 1
	if u(d) <= u(n) {
		goto A
	}
	r = O
	s = d
h:
	ai = *I(p.Add(a, v(u(l0))+108))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	B = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, h, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if B <= 0 {
		S = B
		T = r
		U = s
		C = h
		goto m
	}
	K = B
	q = r
	d = s
	L = h
	goto y
b:
	z = e + G
	af = *I(p.Add(a, v(u(l0))+108))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	A = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, z, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < A {
		e = z
		G = A
		c = o
		goto i
	}
	P = z
	Q = A
	goto e
k:
	o = base.B2i32(c == 0)
	goto b
z:
	if 25 < u(j+-97) {
		g = d
		t = h
		D = q
		goto f
	}
	f = j + -87
	goto g
A:
	if d != n {
		goto B
	}
	if u(n*l3^-1) < u(f) {
		r = O
		s = n
		goto h
	}
B:
	r = q
	s = f + d*l3
	goto h
w:
	R = 18
	goto x
d:
	*I(p.Add(a, u(l5))) = 68
	k = F
	goto c
q:
	V = 2147483647
	if g < 0 {
		F = V
		goto d
	}
	W = V
	goto r
s:
	X = 0 - g
	goto t
}
func Fn65610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, l, n, f, g, d, e, L, q, r, b, s, ag, N, t, O i
	var P, Q, h, R, ah, S, T, U, ai, V, w, x, y, z, j, W i
	var A, C, c, D, aj, X, E, Y, Z, aa, k, ab, ak, ac, ad, ae i
	var al, af, F, G, o, H, J i
	if u(l2) < u(l4) {
		goto j
	}
	K = l4
k:
	if l5 != 0 {
		goto l
	}
	l = l2
m:
	n = 0
	f = n
	g = n
	d = l1
	e = l3
n:
	if d-l1 < l {
		goto o
	}
	L = 0
	if l < 1 {
		y = f
		z = d
		j = L
		goto a
	}
	if f != 0 {
		y = f
		z = d
		j = L
		goto a
	}
	q = 14719360
	r = 1
	b = l1
	s = 5
b:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+ag)), 0, 1))))
	if N != 255 {
		w = N
		x = b
		goto c
	}
	t = 0
p:
	O = t << 3
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 14719616, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q == 0 {
		U = b
		goto q
	}
	h = 0
	R = Q
r:
	if l <= n-l1+b+h {
		goto d
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 1))))
	if R&255 != ah {
		goto d
	}
	S = h + 1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+1+h)), 0, 1))))
	if T != 0 {
		h = S
		R = T
		goto r
	}
	U = b + S
q:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+14719616+s)), 0, 1))))
	w = ai
	x = U + -1
c:
	y = r
	z = x + 1
	j = w & 255
a:
	if e-l3 < l4 {
		goto s
	}
	W = 0
	if l4 < 1 {
		o = W
		H = g
		J = e
		goto e
	}
	if g != 0 {
		o = W
		H = g
		J = e
		goto e
	}
	A = 14719360
	C = 1
	c = l3
	D = 5
f:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+aj)), 0, 1))))
	if X != 255 {
		F = X
		G = c
		goto g
	}
	E = 0
t:
	Y = E << 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 14719616, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aa == 0 {
		ae = c
		goto u
	}
	k = 0
	ab = aa
v:
	if l4 <= n-l3+c+k {
		goto h
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 1))))
	if ab&255 != ak {
		goto h
	}
	ac = k + 1
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+1+k)), 0, 1))))
	if ad != 0 {
		k = ac
		ab = ad
		goto v
	}
	ae = c + ac
u:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+14719616+D)), 0, 1))))
	F = al
	G = ae + -1
g:
	o = F & 255
	H = C
	J = G + 1
e:
	if j == 0 {
		goto w
	}
	if j == o {
		f = y
		g = H
		d = z
		e = J
		goto n
	}
w:
	return j - o
j:
	K = l2
	goto k
l:
	l = K
	goto m
o:
	if f == 0 {
		q = 14719104
		r = 0
		b = d
		s = 4
		goto b
	}
	q = 14719360
	r = 1
	b = d
	s = 5
	goto b
x:
	w = 255
	x = b
	goto c
d:
	V = t + 1
	if V != 40 {
		t = V
		goto p
	}
	goto x
s:
	if g == 0 {
		A = 14719104
		C = 0
		c = e
		D = 4
		goto f
	}
	A = 14719360
	C = 1
	c = e
	D = 5
	goto f
i:
	F = 255
	G = c
	goto g
h:
	af = E + 1
	if af != 40 {
		E = af
		goto t
	}
	goto i
	goto i
}
func Fn65737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, c, d, Q, q, f, g, R, r, s, t, w, n, h, x, y i
	var z, T, U, A, o, C, D, V, e, W, E, X, k, Y, F, Z i
	var G, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, H, K, ak, al, am i
	var an, ao, ap, aq, ar, l, as, L, at, N, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, O, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ i
	var aR, aS, aT, aU j
	_, _, _, _, _, _, _ = Y, aa, as, au, aF, aN, aP
	P = m.G0
	c = P - 208
	m.G0 = c
	d = Fn15194(m, c+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	q = l1
	f = c + 160
	g = 0
d:
	if g == 0 {
		r = f
		goto e
	}
	R = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(R)
	r = f + 1
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 14721328, 4)))
	t = 1
	if t < s {
		goto f
	}
	w = t
g:
	n = q
	h = r
	x = w
h:
	y = 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(z&15)), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+y)), 0, 1))) = b(T)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>4))), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(U)
	A = n + y
	o = h + 2
	C = x + -1
	if C != 0 {
		n = A
		h = o
		x = C
		goto h
	}
	D = g + 1
	if D != 5 {
		q = A
		f = o
		g = D
		goto d
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(V)
	e = Fn9646(m, c, c+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = d + 8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	Y = base.B2i32(k < 0)
	if k < 0 {
		goto i
	}
	F = e
j:
	Z = *I(p.Add(a, v(u(e))+4))
	if k < 0 {
		goto k
	}
	G = k
l:
	aa = Fn9639(m, E, F, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto m
	}
	ag = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, u(e)))
	ai = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	if H < 0 {
		goto o
	}
	K = H
p:
	if K == 0 {
		goto c
	}
	ak = Fn9639(m, E, 1028868, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = i(*S(p.Add(a, v(u(l1))+27)))
	if am < 0 {
		goto q
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = an
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = aS
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	as = base.B2i32(l < 0)
	if l < 0 {
		goto s
	}
	L = c + 160
t:
	at = *I(p.Add(a, v(u(c))+164))
	if l < 0 {
		goto u
	}
	N = l
v:
	au = Fn9639(m, ak, L, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto w
	}
	aA = i(*S(p.Add(a, v(u(c))+171)))
	if -1 < aA {
		goto c
	}
	aB = *I(p.Add(a, v(u(c))+160))
	aC = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
c:
	Fn15195(m, l0, d+12, c+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = O
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(O+-12)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aH)), 0, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 9686584
	aJ = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = aJ
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < aK {
		goto x
	}
	aL = *I(p.Add(a, v(u(d))+44))
	aM = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
x:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	aN = Fn8423(m, d+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = Fn8075(m, d+64)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = c + 208
		return
	}
b:
	return
f:
	w = s
	goto g
a:
	aE = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn15197(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto b
m:
	ac = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ad {
		goto y
	}
	ae = *I(p.Add(a, u(e)))
	af = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
i:
	F = X
	goto j
k:
	G = Z
	goto l
o:
	K = aj
	goto p
q:
	ao = *I(p.Add(a, v(u(l1))+16))
	ap = *I(p.Add(a, v(u(l1))+20))
	Fn7948(m, c+160, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
w:
	aw = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < ax {
		goto z
	}
	ay = *I(p.Add(a, v(u(c))+160))
	az = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, ay, az&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
s:
	L = ar
	goto t
u:
	N = at
	goto v
}
func Fn66477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, q, D, c, E, F, G, H, J, f, h, e, j, r, s i
	var t, g, k, w, x, l, n, y, o, z, d, A, K, L, N, B i
	var O, P, Q, R, S i
	C = m.G0
	b = C - 160
	m.G0 = b
	q = l0 + -12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	c = l0 + -16
	if D^c != 1283669653 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
	if E != l1 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	H = Fn66479(m, F, G, l1+164)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H
	f = l1 + 4
	h = b + 32
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if e < 1 {
		goto d
	}
	j = e
	r = f
e:
	s = j + -1
	t = s << 2
	g = r
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+t)), 20, 4)))
	if k == 0 {
		goto g
	}
	if u(k) < u(c) {
		g = k
		goto f
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 4))) = g
	if 1 < u(j) {
		j = s
		r = g
		goto e
	}
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w <= e {
		o = w
		goto h
	}
	x = e
	l = h + e<<2
i:
	n = x + 1
	*I(p.Add(a, v(u(f))+16)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = f
	y = *I(p.Add(a, v(u(c))+16))
	if n < y {
		x = n
		l = l + 4
		goto i
	}
	o = y
h:
	if o == 0 {
		goto j
	}
	z = o
	d = 20
k:
	A = h + d + -20
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = L
	N = *I(p.Add(a, u(A)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+d)), 0, 4))) = c
	B = z + -1
	if B != 0 {
		z = B
		d = d + 4
		goto k
	}
j:
	*I(p.Add(a, u(q))) = c ^ -1283669654
	Fn66481(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Fn66481(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = b + 160
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1465624
	*I(p.Add(a, u(b))) = 540333
	Fn66502(m, 3, 517768, 496, 195844, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 1465661
	*I(p.Add(a, v(u(b))+16)) = 1426092
	Fn66502(m, 3, 517768, 494, 195844, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
