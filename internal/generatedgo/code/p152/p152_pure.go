package p152

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p151"
	"sync/atomic"
	p "unsafe"
)

func Fn259(m *base.Module, l0 int32) {
	a := m.M
	var k, l, r, s, t, w, x, y, z, g, A, C, D, E, F, G i
	var H, J, K, L, N, O, P, Q, R, S, T, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, e, f, d, h, n, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, o, c, j, q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn i
	_ = r
	if l0 == 0 {
		goto b
	}
	k = 1
	l = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(k)))
	if l != k {
		goto c
	}
	r = base.AtomicFence(m)
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	Fn5522(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	Fn3734(m, w, 531362, 151)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+468)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	Fn3734(m, y, 531362, 154)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+472)) = g
	A = *I(p.Add(a, v(u(l0))+24))
	if A == g {
		goto e
	}
	Fn475(m, l0, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	Fn3576(m, 1, l0, l0+152)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+24))
	Fn3453(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+20))
	Fn5391(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+8))
	Fn4778(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+12))
	Fn4778(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+16))
	Fn4778(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+216))
	Fn186(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+180))
	Fn4796(m, S, 49)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+184))
	Fn4796(m, V, 49)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+168))
	Fn4942(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+172)) = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4)))
	Fn4778(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+308))
	Fn588(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+384))
	Fn3734(m, ad, 531362, 4414)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+392))
	Fn3734(m, af, 531362, 4415)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+400))
	Fn3734(m, ah, 531362, 4416)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+408))
	Fn3734(m, aj, 531362, 4417)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l0))+420))
	Fn3734(m, al, 531362, 4418)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+352))
	Fn3741(m, an, 531362, 4419)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+160))
	Fn260(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+164))
	Fn260(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = 620
f:
	if e != 716 {
		goto g
	}
	f = 716
h:
	if f != 772 {
		goto i
	}
	d = 8
	h = 0
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if u(at) <= u(h) {
		goto k
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n+d+-8)), 0, 4)))
	Fn3734(m, au, 531362, 4429)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+844))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+d+-4)), 0, 4)))
	Fn3734(m, ax, 531362, 4430)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+844))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+d)), 0, 4)))
	Fn3734(m, aA, 531362, 4431)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = d + 40
	h = h + 1
	goto j
b:
	return
c:
	if 1 < l {
		goto b
	}
	goto d
a:
	return
g:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	Fn261(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = e + 4
	goto f
i:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	Fn260(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = f + 4
	goto h
k:
	Fn3734(m, n, 531362, 4433)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = 0
	c = o
	j = o
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 856, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 860, 4)))
	if u(aD) <= u(j) {
		goto m
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	Fn3734(m, aE, 531362, 4435)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+856))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+c+8)), 0, 4)))
	Fn3734(m, aH, 531362, 4436)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(l0))+856))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+c+12)), 0, 4)))
	Fn3734(m, aK, 531362, 4437)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+856))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+c+16)), 0, 4)))
	Fn3734(m, aN, 531362, 4438)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l0))+856))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+c+20)), 0, 4)))
	Fn3734(m, aQ, 531362, 4439)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(l0))+856))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+c+24)), 0, 4)))
	Fn3734(m, aT, 531362, 4440)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+856))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+c+28)), 0, 4)))
	Fn3734(m, aW, 531362, 4441)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(l0))+856))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+c+32)), 0, 4)))
	Fn3734(m, aZ, 531362, 4442)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l0))+856))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+c+36)), 0, 4)))
	Fn3734(m, a2, 531362, 4443)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = c + 60
	j = j + 1
	goto l
m:
	Fn3734(m, q, 531362, 4445)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+220))
	Fn3734(m, a5, 531362, 4446)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l0))+836))
	Fn3734(m, a7, 531362, 4448)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+840))
	Fn3734(m, a9, 531362, 4449)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	Fn3734(m, bb, 531362, 4451)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4)))
	Fn3734(m, bd, 531362, 4452)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l0))+492))
	Fn4029(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l0))+560))
	Fn3734(m, bh, 531362, 4460)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn3734(m, l0, 531362, 4469)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ad, b, q, ae, C, af, D, ag, ah, ai, r, aj, g, ak, al i
	var am, an, ao, ap, aq, ar, c, j, h, s, k, d, E, F, as, at i
	var au, av, G, H, J, K, aw, ax, ay, az, L, N, O, P, Q, aA i
	var aB, aC, aD, R, S, aE, aF, aG, T, aH, aI, aJ, U, V, W, aK i
	var aL, aM, aN, aO, X, aP, aQ, aR, aS, Y, t, l, n, o, w, Z i
	var aT, aU, aV, aW, aX, aY, aZ, a0, x, a1, a2, a3, a4, y, a5, aa i
	var ab, a6, a7, ac, a8, e, z, A, a9, ba i
	f = 0
	ad = m.G0
	b = ad - 2416
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	*I(p.Add(a, v(u(b))+24)) = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4)))
	if q == f {
		g = f
		goto d
	}
	if q != 0 {
		goto f
	}
	C = 0
g:
	if C == 0 {
		g = 0
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+2488))
	D = Fn2834(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if -1 < D {
		g = D
		goto d
	}
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 525115, 1776, 84235)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = 0
	Fn654(m, l0, 80, 786691, r, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = r
b:
	z = 0
	A = b + 1488
h:
	a9 = *I(p.Add(a, v(u(b))+28))
	if u(a9) <= u(z) {
		goto i
	}
	Fn3797(m, A)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	z = z + 1
	A = A + 28
	goto h
d:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, b+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = f
		goto b
	}
	ao = *I(p.Add(a, v(u(l0))+2684))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 44, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, l1, l2, b+8, b+1488, l0+60, b+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		e = f
		goto b
	}
	base.MemoryFill(m, b+32, i(0), i(1452))
	c = b + 32
	j = 0
	h = b + 1488
	s = l1
j:
	k = *I(p.Add(a, v(u(b))+24))
	if u(k+l2) <= u(j) {
		goto k
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	if u(j) < u(k) {
		goto l
	}
	d = s - k<<4
m:
	E = *I(p.Add(a, v(u(l0))+2684))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	if F == 0 {
		goto n
	}
	as = m.T0[F].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+2684))
	G = au
	H = as
o:
	J = 4
	K = H & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(c+J)), 0, 4))) = K
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aw
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i, i, i) i)(m, l0, h, d, K, b+J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto c
	}
	L = c + 20
	N = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = O
	P = c + 24
	Q = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	aA = *I(p.Add(a, v(u(l0))+2492))
	if aA == 0 {
		goto p
	}
	aa = 1836
	ab = 141
q:
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 525115, aa, 84235)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = 0
	Fn654(m, l0, 80, ab, ac, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	e = 0
	goto b
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	C = ae
	goto g
a:
	return 0
k:
	U = 0
	if k == U {
		X = U
		goto r
	}
	V = 0
	W = 1
	aK = *I(p.Add(a, v(u(l0))+2684))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, b+32, W, W, V, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 1 {
		goto s
	}
	aO = *I(p.Add(a, v(u(b))+24))
	X = aO
r:
	aP = *I(p.Add(a, v(u(l0))+2684))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, b+32+X*44, l2, 1, 0, g)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 1 {
		goto t
	}
	Y = 0
	t = l1
	l = Y
	n = Y
	o = b + 32
u:
	w = *I(p.Add(a, v(u(b))+24))
	if u(n) < u(w+l2) {
		goto v
	}
	e = 1
	goto b
l:
	d = b + 8
	goto m
n:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	G = E
	H = av
	goto o
p:
	if N == 0 {
		goto e
	}
	aB = Fn3792(m, h, Q, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto w
	}
	aa = 1841
	ab = 786691
	goto q
e:
	R = *I(p.Add(a, v(u(l0))+2684))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 56, 4)))
	if S == 0 {
		T = R
		goto x
	}
	aE = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, d, h, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	aG = *I(p.Add(a, v(u(l0))+2684))
	T = aG
x:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 60, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i) i)(m, l0, g, h, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto c
	}
	c = c + 44
	j = j + 1
	h = h + 28
	s = s + 16
	goto j
w:
	aD = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(P))) = aD
	goto e
s:
	a2 = *I(p.Add(a, v(u(l0))+2460))
	if a2 != -1 {
		e = V
		goto b
	}
	Fn2571(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2573(m, 525115, 1863, 84235)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = 0
	Fn654(m, l0, 80, 786691, y, y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = y
	goto b
t:
	aY = *I(p.Add(a, v(u(l0))+2460))
	if aY != -1 {
		goto c
	}
	Fn2571(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn2573(m, 525115, 1871, 84235)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = 0
	Fn654(m, l0, 80, 786691, x, x)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = x
	goto b
v:
	if u(n) < u(w) {
		goto y
	}
	Z = t - w<<4
z:
	aT = *I(p.Add(a, v(u(l0))+2684))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 64, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i, i, i) i)(m, l0, g, Z, b+1488+l, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l+76)), 0, 4))) = aX
	t = t + 16
	l = l + 28
	n = n + 1
	o = o + 44
	goto u
y:
	Z = b + 8
	goto z
i:
	m.G0 = b + 2416
	return e
}
func Fn975(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, Y, Z, n, o, q, r, aa, ab, s, ac, ad, ae, af, t, ag i
	var ah, w, ai, c, x, aj, ak, y, al, am, an, z, A, C, ao, D i
	var ap, aq, ar, as, at, au, E, av, aw, ax, ay, az, aA, d, F, aB i
	var aC, G, aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, aM, e, aN, aO i
	var H, aP, aQ, f, K, aR, aS, L, aT, aU, aV, N, O, P, aW, aX i
	var aY, g, Q, aZ, a0, R, a1, a2, a3, S, T, U, a4, a5, a6, a7 i
	var V, a8, W, b i
	var a9, ba, X, bb, k, bc, bd j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	n = Z & 8
	if n != 0 {
		goto k
	}
	o = *I(p.Add(a, u(l)))
	if o < 772 {
		goto k
	}
	if o == 65536 {
		goto k
	}
	q = 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch r + -22 {
	case 0:
		goto t
	case 1, 5, 7, 8, 9, 10, 11, 12, 13, 16, 20, 21, 23, 25, 27:
		goto u
	case 2:
		goto v
	case 3, 4:
		goto w
	case 6:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 22:
		goto D
	case 24, 26:
		goto c
	case 28:
		b = q
		goto d
	default:
	}
	if r == 1 {
		goto E
	}
u:
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn2573(m, 523954, 480, 265808)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	s = 0
	Fn863(m, l0, 80, 786691, s, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	return 0
a:
	return 1
d:
	return b
c:
	W = 1
	*I(p.Add(a, v(u(l0))+116)) = W
	b = W
	goto d
k:
	d = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch F + -21 {
	case 0:
		goto c
	case 1:
		goto F
	case 2:
		b = d
		goto d
	case 3:
		goto G
	case 4:
		goto H
	case 5, 9, 10, 11, 12, 13, 14:
		goto I
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto J
	case 15:
		goto K
	case 16:
		goto L
	case 17:
		goto o
	case 18:
		goto M
	case 19:
		goto N
	default:
	}
	switch F {
	case 0:
		b = d
		goto d
	case 1:
		goto O
	default:
	}
I:
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Fn2573(m, 523954, 622, 265734)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	G = 0
	Fn863(m, l0, 80, 786691, G, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	return 0
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if av == 0 {
		goto p
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 4)))
	if aw == 0 {
		goto p
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2108, 4)))
	if 0 < ax {
		goto a
	}
p:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if ay != 0 {
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3720, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4)))
	if u(aA) < u(az) {
		goto a
	}
	goto c
y:
	ba = Fn4041(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+88)) = ba
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if ar != 4 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+2284)) = 2
Q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3720, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4)))
	if u(au) < u(at) {
		goto R
	}
	E = 1
S:
	*I(p.Add(a, v(u(l0))+116)) = E
	return 1
B:
	*I(p.Add(a, v(u(l0))+116)) = 50
	a9 = Fn4041(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+80)) = a9
	goto a
D:
	*I(p.Add(a, v(u(l0))+116)) = 40
	goto a
w:
	*I(p.Add(a, v(u(l0))+116)) = 44
	goto a
x:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if ao != 3 {
		D = 25
		goto T
	}
	*I(p.Add(a, v(u(l0))+2284)) = 4
	D = 1
T:
	*I(p.Add(a, v(u(l0))+116)) = D
	goto a
C:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if ai == 0 {
		goto U
	}
	*I(p.Add(a, v(u(l0))+116)) = 40
	goto a
A:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if ah == 1 {
		goto V
	}
	w = 41
W:
	*I(p.Add(a, v(u(l0))+116)) = w
	return 1
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if ag&16 == 0 {
		goto X
	}
	if t == 2 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+116)) = 39
	goto a
t:
	*I(p.Add(a, v(u(l0))+116)) = 24
	goto a
E:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2280, 4)))
	if ad == -1 {
		goto Y
	}
	*I(p.Add(a, v(u(l0))+116)) = 46
	goto a
b:
	return 0
Y:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if ae == 3 {
		*I(p.Add(a, v(u(l0))+116)) = 28
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+2108))
	if af < 1 {
		b = q
		goto d
	}
	*I(p.Add(a, v(u(l0))+116)) = 37
	goto a
q:
	*I(p.Add(a, v(u(l0))+116)) = 41
	goto a
X:
	if t != 1 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+116)) = 50
	return 1
V:
	w = 50
	goto W
U:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	if c&1 == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 1))))
	if ak&8 != 0 {
		goto f
	}
	if c&8 == 0 {
		goto f
	}
	y = *I(p.Add(a, u(x)))
	if y < 772 {
		goto f
	}
	if y == 65536 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if al != 3 {
		goto e
	}
f:
	if c&4 == 0 {
		goto Z
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2300, 4)))
	if 0 < am {
		goto e
	}
Z:
	an = *I(p.Add(a, v(u(l0))+604))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	if z&80 != 0 {
		goto e
	}
	A = 1
	if i(u(c&2)>>(uint(A)%32))|base.B2i32(z&4 == 0) != 0 {
		C = A
		goto aa
	}
e:
	C = 0
aa:
	if C != 0 {
		*I(p.Add(a, v(u(l0))+116)) = 28
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 25
	goto a
P:
	as = *I(p.Add(a, v(u(l0))+2104))
	if as == 0 {
		goto c
	}
	goto Q
R:
	E = 37
	goto S
N:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if a8 != 0 {
		b = d
		goto d
	}
	goto c
M:
	*I(p.Add(a, v(u(l0))+116)) = 40
	goto a
L:
	*I(p.Add(a, v(u(l0))+116)) = 39
	goto a
K:
	bd = Fn4041(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+88)) = bd
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if a6 != 0 {
		goto c
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4)))
	if a7 != 0 {
		goto ab
	}
	V = 39
ac:
	*I(p.Add(a, v(u(l0))+116)) = V
	goto a
J:
	bc = Fn4041(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+80)) = bc
	return 2
n:
	*I(p.Add(a, v(u(l0))+116)) = 29
	goto a
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	if g&1 == 0 {
		goto g
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 1))))
	if a0&8 != 0 {
		goto h
	}
	if g&8 == 0 {
		goto h
	}
	R = *I(p.Add(a, u(Q)))
	if R < 772 {
		goto h
	}
	if R == 65536 {
		goto h
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if a1 != 3 {
		goto g
	}
h:
	if g&4 == 0 {
		goto ad
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2300, 4)))
	if 0 < a2 {
		goto g
	}
ad:
	a3 = *I(p.Add(a, v(u(l0))+604))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	if S&80 != 0 {
		goto g
	}
	T = 1
	if i(u(g&2)>>(uint(T)%32))|base.B2i32(S&4 == 0) != 0 {
		U = T
		goto ae
	}
g:
	U = 0
ae:
	if U == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+116)) = 28
	goto a
o:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 1))))
	if aY&6 == 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+116)) = 27
	goto a
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2084, 4)))
	if aW == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+116)) = 38
	goto a
G:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if aN == 0 {
		goto af
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4)))
	if aO == 0 {
		goto ag
	}
	*I(p.Add(a, v(u(l0))+116)) = 37
	goto a
F:
	if n == 0 {
		goto r
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 260, 4)))
	if aI != 0 {
		goto r
	}
	X = 0
	if l0 == 0 {
		k = X
		goto s
	}
	aJ = *I(p.Add(a, u(l0)))
	if aJ != 0 {
		k = X
		goto s
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	k = bb
s:
	if k&8192 != 0 {
		e = 23
		goto l
	}
r:
	h = 24
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4)))
	if aK != 0 {
		e = h
		goto l
	}
	aL = *I(p.Add(a, v(u(l0))+460))
	if aL == 0 {
		e = h
		goto l
	}
	aM = *I(p.Add(a, v(u(l0))+592))
	if aM != 0 {
		goto c
	}
	e = h
l:
	*I(p.Add(a, v(u(l0))+116)) = e
	goto a
O:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if aE == 21 {
		*J(p.Add(a, v(u(l0))+116)) = 21
		goto a
	}
	aF = Fn932(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		b = d
		goto d
	}
	return 0
af:
	H = *I(p.Add(a, v(u(l0))+604))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 1))))
	if aP&84 != 0 {
		goto ah
	}
	*I(p.Add(a, v(u(l0))+116)) = 25
	goto a
ag:
	*I(p.Add(a, v(u(l0))+116)) = 39
	goto a
ah:
	aQ = i(*B(p.Add(a, v(u(H))+16)))
	if aQ&6 != 0 {
		*I(p.Add(a, v(u(l0))+116)) = 27
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1936, 4)))
	if f&1 == 0 {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 1))))
	if aS&8 != 0 {
		goto j
	}
	if f&8 == 0 {
		goto j
	}
	L = *I(p.Add(a, u(K)))
	if L < 772 {
		goto j
	}
	if L == 65536 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if aT != 3 {
		goto i
	}
j:
	if f&4 == 0 {
		goto ai
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2300, 4)))
	if 0 < aU {
		goto i
	}
ai:
	aV = *I(p.Add(a, v(u(l0))+604))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	if N&80 != 0 {
		goto i
	}
	O = 1
	if i(u(f&2)>>(uint(O)%32))|base.B2i32(N&4 == 0) != 0 {
		P = O
		goto aj
	}
i:
	P = 0
aj:
	if P != 0 {
		*I(p.Add(a, v(u(l0))+116)) = 28
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 29
	goto a
ab:
	V = 37
	goto ac
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, l, b, ad, ae, af, ag, ah, t, ai, aj, ak, w, al, am, x i
	var an, ao, ap, aq, ar, n, y, z, as, o, q, r, at, au, A, C i
	var av, aw, D, E, ax, ay, az, aA, F, s, aB, aC, aD, G, H, aE i
	var aF, aG, e, f, K, L, aH, N, O, aI, d, aJ, P, aK, Q, aL i
	var aM, h, R, aN, S, T, aO, U, aP, aQ, V, aR, aS, aT, k, aU i
	var W, aV, aW, aX, aY, aZ, a0, a1, a2, X, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, Y, g, be, bf, Z, bg, bh, bi, bj, aa, bk i
	var bl, bm, c i
	var ab j
	_ = bc
	ac = m.G0
	l = ac - 16
	m.G0 = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch l1 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3, 4, 5, 6, 7, 8:
		goto d
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	default:
	}
	switch l1 + -116 {
	case 0:
		goto o
	case 1:
		goto p
	case 2, 3, 4, 5:
		goto d
	case 6:
		goto q
	default:
	}
	if l1 == 29 {
		goto r
	}
	if l1 != 101 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if ad == 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = ae & -16
	af = *I(p.Add(a, v(u(l0))+44))
	ag = Fn1277(m, af, 101, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+44))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = ai
	aj = *I(p.Add(a, v(u(l0))+28))
	ak = *I(p.Add(a, v(u(t))+28))
	*I(p.Add(a, v(u(l0))+28)) = aj | ak&15
	c = ag
a:
	m.G0 = l + 16
	return c
c:
	c = 0
	goto a
s:
	bi = Fn1277(m, U, 11, l2, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+44))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = bk
	bl = *I(p.Add(a, v(u(l0))+28))
	bm = *I(p.Add(a, v(u(aa))+28))
	*I(p.Add(a, v(u(l0))+28)) = bl | bm&15
	c = bi
	goto a
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if Z == 0 {
		goto c
	}
	bg = Fn1277(m, Z, l1, l2, l3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	c = bg
	goto a
r:
	bc = Fn1244(m, l0, l+15, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l2 < Y {
		goto t
	}
	g = Y
u:
	if g == 0 {
		c = g
		goto a
	}
	be = *I(p.Add(a, v(u(b))+8))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	base.MemoryCopy(m, l3, be+bf, g)
	c = g
	goto a
m:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a7 = Fn1281(m, l3, 117, a6, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 < 1 {
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ba = Fn1281(m, l3, 117, a9, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba <= 0 {
		goto c
	}
	c = 1
	goto a
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if U == 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if aP < 1 {
		goto s
	}
v:
	aQ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = aQ & -16
	V = *I(p.Add(a, v(u(b))+24))
	if V < 1 {
		goto w
	}
	aR = *I(p.Add(a, v(u(l0))+44))
	aS = *I(p.Add(a, v(u(b))+20))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	k = Fn1274(m, aR, aS+aT, V)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+44))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = aV
	aW = *I(p.Add(a, v(u(l0))+28))
	aX = *I(p.Add(a, v(u(W))+28))
	*I(p.Add(a, v(u(l0))+28)) = aW | aX&15
	if k < 1 {
		c = k
		goto a
	}
	aY = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = aY + k
	aZ = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+24)) = aZ - k
	goto v
p:
	if l3 == 0 {
		e = l2
		f = l2
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if aE != 0 {
		goto x
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = l2
	f = aF
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	L = *I(p.Add(a, v(u(b))+8))
	if e < 4097 {
		d = L
		goto g
	}
	aH = *I(p.Add(a, u(b)))
	if e == aH {
		d = L
		goto g
	}
	N = 0
	if l2 < 1 {
		c = N
		goto a
	}
	O = Fn3730(m, l2, 528684, 323)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if O == 0 {
		c = N
		goto a
	}
	d = O
g:
	if f < 4097 {
		h = K
		goto e
	}
	aJ = *I(p.Add(a, v(u(b))+4))
	if f == aJ {
		h = K
		goto e
	}
	P = Fn3730(m, l2, 528684, 328)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if P != 0 {
		h = P
		goto e
	}
	Q = 0
	aL = *I(p.Add(a, v(u(b))+8))
	if d == aL {
		c = Q
		goto a
	}
	Fn3734(m, d, 528684, 331)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = Q
	goto a
q:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if az < l2 {
		goto y
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	G = aA
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = H
	if l2 == H {
		goto A
	}
	base.MemoryCopy(m, G, l3, l2)
A:
	c = 1
	goto a
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D != 0 {
		c = D
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if E == 0 {
		goto c
	}
	ax = Fn1277(m, E, 10, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = ax
	goto a
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if A != 0 {
		c = A
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if C == 0 {
		goto c
	}
	av = Fn1277(m, C, 13, l2, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = av
	goto a
o:
	n = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if n < y {
		goto B
	}
	z = n
C:
	as = *I(p.Add(a, v(u(b))+8))
	o = z
	q = n
	r = as
D:
	if o == 0 {
		c = q
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+at)), 0, 1))))
	o = o + -1
	q = q + base.B2i32(au == 10)
	r = r + 1
	goto D
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	c = ar
	goto a
i:
	x = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if x < an {
		c = x
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ap = Fn1277(m, ao, 2, l2, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = ap
	goto a
h:
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = ab
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if w == 0 {
		goto c
	}
	al = Fn1277(m, w, 1, l2, l3)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		c = al
		goto a
	}
b:
	return 0
B:
	z = y
	goto C
y:
	F = 0
	if l2 < 1 {
		c = F
		goto a
	}
	s = Fn3730(m, l2, 528684, 292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if s == 0 {
		c = F
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn3734(m, aC, 528684, 295)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = s
	G = s
	goto z
x:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = aG
	f = l2
	goto f
e:
	R = *I(p.Add(a, v(u(b))+8))
	if R == d {
		goto E
	}
	Fn3734(m, R, 528684, 336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = d
	*J(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, u(b))) = e
E:
	S = 1
	T = *I(p.Add(a, v(u(b))+20))
	if T == h {
		c = S
		goto a
	}
	Fn3734(m, T, 528684, 343)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+20)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	*I(p.Add(a, v(u(b))+4)) = f
	c = S
	goto a
w:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	a0 = *I(p.Add(a, v(u(l0))+44))
	a1 = Fn1277(m, a0, 11, l2, l3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+44))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = a3
	a4 = *I(p.Add(a, v(u(l0))+28))
	a5 = *I(p.Add(a, v(u(X))+28))
	*I(p.Add(a, v(u(l0))+28)) = a4 | a5&15
	c = a1
	goto a
t:
	g = l2
	goto u
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, af, n, ag, b, G, ah, e, ai, o, aj, j, c, ak, H, q i
	var J, K, al, am, an, ao, ap, aq, ar, as, at, L, au, N, av, aw i
	var ax, ay, r, k, O, az, aA, aB, P, aC, aD, aE, aF, aG, aH, aI i
	var aJ, Q, aK, aL, aM, aN, R, aO, aP, aQ, aR, aS, aT, aU, s, aV i
	var aW, S, T, aX, aY, aZ, a0, a1, a2, t, l, w, a3, a4, a5, x i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, y, z, h, bs, bt, bu, bv, bw, bx, by i
	var U, bz, bA, bB, bC, bD, bE, bF, bG, bH, V, bI, bJ, bK, bL, W i
	var bM, X, bN, bO, bP, bQ, g, d, f, Y, bR, Z, bS, A, aa, ab i
	var ac, B, C, bT, bU, ad, bV, D, E, ae, bW, bX i
	if l1 == 0 {
		return 1
	}
	F = 0
	if l3 != 0 {
		b = l3
		G = F
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	n = Fn1416(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if n != 0 {
		b = n
		G = n
		goto e
	}
	return 0
e:
	Fn1421(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = Fn1423(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = Fn1423(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if o == 0 {
		g = F
		goto c
	}
	j = 0
	c = Fn3730(m, l1<<2, 526294, 1229)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	d = 0
	f = j
b:
	if b == 0 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if Y == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+36)) = Y + -1
l:
	Fn1420(m, G)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	D = l1
	E = d
m:
	if D == 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ae == 0 {
		goto g
	}
	Fn1360(m, ae)
	a = m.M
	bW = m.ExcPending
	if bW == 0 {
		D = D + -1
		E = E + 4
		goto m
	}
a:
	return 0
c:
	d = g
	f = 0
	goto b
j:
	H = l1 + 1
	q = c
n:
	J = H + -1
	if J == 0 {
		goto o
	}
	K = Fn1365(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = K
	if K != 0 {
		H = J
		q = q + 4
		goto n
	}
	d = c
	f = j
	goto b
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if ao == 0 {
		goto p
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	as = Fn1369(m, ap, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = c
		f = j
		goto b
	}
h:
	r = l1 + -1
	k = 0
q:
	if r == 0 {
		goto r
	}
	O = l2 + k + 4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if aB == 0 {
		goto s
	}
	P = c + k
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P+4)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aE = *I(p.Add(a, u(O)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 128, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i, i) i)(m, l0, aC, aD, aF, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		g = c
		goto c
	}
t:
	r = r + -1
	k = k + 4
	goto q
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 152, 4)))
	if N == 0 {
		goto u
	}
	av = m.T0[N].(func(*base.Module, i, i, i) i)(m, l0, L, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto h
	}
	d = c
	f = j
	goto b
u:
	ax = Fn1373(m, L, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		d = c
		f = j
		goto b
	}
	goto h
r:
	R = l1 + -1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c+R<<2)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 140, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i) i)(m, l0, e, aO, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 526294, 1273, 396143)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 16, 524291, s, s)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = c
	f = s
	goto b
s:
	Q = c + k
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q+4)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aM = Fn1369(m, aK, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = c
		goto c
	}
	goto t
v:
	aW = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 144, 4)))
	if S == 0 {
		goto w
	}
	T = 0
	aX = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, e, e, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		d = c
		f = T
		goto b
	}
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 144, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i, i) i)(m, l0, e, e, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		d = c
		f = T
		goto b
	}
w:
	t = R
	l = l1 << 2
x:
	if t == 0 {
		goto y
	}
	w = l2 + l + -4
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	if a5 == 0 {
		goto z
	}
	x = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c+l+-8)), 0, 4)))
	a7 = *I(p.Add(a, u(l0)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 128, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i, i) i)(m, l0, o, a6, e, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		d = c
		f = x
		goto b
	}
	bb = *I(p.Add(a, u(w)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 4)))
	bd = *I(p.Add(a, u(l0)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 128, 4)))
	bf = m.T0[be].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, bc, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		d = c
		f = x
		goto b
	}
	bh = *I(p.Add(a, u(w)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 4)))
	bj = Fn1369(m, bi, o)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		d = c
		f = x
		goto b
	}
z:
	t = t + -1
	l = l + -4
	goto x
y:
	bl = *I(p.Add(a, u(l2)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 16, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	if bn == 0 {
		goto A
	}
	bo = *I(p.Add(a, u(l2)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 16, 4)))
	bq = Fn1369(m, bp, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		g = c
		goto c
	}
A:
	y = l2
	z = l1
B:
	if z == 0 {
		d = c
		f = 1
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	if bt == 0 {
		goto C
	}
	bu = *I(p.Add(a, v(u(h))+16))
	bv = *I(p.Add(a, u(l0)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 132, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i, i) i)(m, l0, e, bu, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		g = c
		goto c
	}
	U = *I(p.Add(a, v(u(h))+8))
	bz = *I(p.Add(a, u(l0)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 128, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i, i, i, i) i)(m, l0, U, U, e, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = c
		goto c
	}
	bD = *I(p.Add(a, v(u(h))+16))
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 128, 4)))
	bG = m.T0[bF].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, e, bD, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		g = c
		goto c
	}
	V = *I(p.Add(a, v(u(h))+12))
	bI = *I(p.Add(a, u(l0)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 128, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i, i, i) i)(m, l0, V, V, e, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		g = c
		goto c
	}
	W = *I(p.Add(a, v(u(h))+16))
	bM = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 152, 4)))
	if X == 0 {
		goto D
	}
	bN = m.T0[X].(func(*base.Module, i, i, i) i)(m, l0, W, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		g = c
		goto c
	}
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = 1
C:
	y = y + 4
	z = z + -1
	goto B
D:
	bP = Fn1373(m, W, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		g = c
		goto c
	}
	goto E
f:
	goto l
k:
	bR = *I(p.Add(a, v(u(b))+24))
	Z = bR + -1
	*I(p.Add(a, v(u(b))+24)) = Z
	bS = *I(p.Add(a, v(u(b))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bS+Z<<2)), 0, 4)))
	aa = *I(p.Add(a, v(u(b))+32))
	if u(aa) <= u(A) {
		goto i
	}
	ab = *I(p.Add(a, v(u(b))+12))
	ac = A - aa
	*I(p.Add(a, v(u(b))+12)) = ab + ac
	B = ac
	C = (ab + -1) & 15
F:
	if B == 0 {
		goto i
	}
	if C != 0 {
		goto G
	}
	bT = *I(p.Add(a, v(u(b))+4))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bU
	ad = 15
H:
	B = B + 1
	C = ad
	goto F
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = A
	goto f
G:
	ad = C + -1
	goto H
d:
	return f
g:
	Fn3734(m, d, 526294, 1357)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, Z, q, aa, ab, ac, ad, ae, af, ag, C, ah, ai, g, D i
	var aj, E, r, s, ak, al, am, e, F, l, an, ao, ap, aq, ar, as i
	var at, au, av, aw, G, ax, ay, H, az, aA, f, J, aB, K, t, w i
	var aC, aD, aE, d, x, aF, aG, aH, aI, aJ, aK, aL, aM, L, aN, aO i
	var N, aP, aQ, aR, aS, aT, h, O, aU, P, y, z, aV, aW, aX, n i
	var Q, aY, aZ, a0, a1, R, a2, a3, a4, a5, a6, j, S, a7, T, A i
	var B, a8, a9, ba, k, bb, bc, o, bd, be, bf, U, V, W, X, bg i
	var bh, c i
	_ = be
	Y = m.G0
	b = Y - 320
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if Z == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4))) = 9359917
	*I(p.Add(a, v(u(b))+176)) = l3
	q = 0
	aa = Fn1302(m, l2, 9324390, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 1 {
		c = q
		goto b
	}
	*I(p.Add(a, v(u(b))+164)) = 9359917
	*I(p.Add(a, v(u(b))+160)) = l3
	ac = Fn1302(m, l2, 1555400, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 1 {
		c = q
		goto b
	}
	ae = *I(p.Add(a, u(l1)))
	af = Fn5241(m, l2, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 1 {
		c = q
		goto b
	}
	C = 0
	ah = Fn1302(m, l2, 9359890, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 1 {
		c = C
		goto b
	}
j:
	g = 0
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if D != 0 {
		goto l
	}
	E = -1
m:
	if g < E {
		goto n
	}
	c = 1
b:
	m.G0 = b + 320
	return c
a:
	return 0
o:
	c = 0
	goto b
n:
	r = *I(p.Add(a, v(u(l1))+4))
	s = 0
	if r == s {
		e = s
		goto d
	}
	if g < 0 {
		e = s
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ak <= g {
		e = 0
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+g<<2)), 0, 4)))
	e = am
d:
	F = g + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = F
	*I(p.Add(a, v(u(b))+148)) = 9359917
	*I(p.Add(a, v(u(b))+144)) = l3
	l = 0
	an = Fn1302(m, l2, 9326094, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 1 {
		c = l
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ap == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+132)) = 9359917
	*I(p.Add(a, v(u(b))+128)) = l3
	aq = Fn1302(m, l2, 9324414, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 1 {
		c = l
		goto b
	}
	*I(p.Add(a, v(u(b))+116)) = 9359917
	*I(p.Add(a, v(u(b))+112)) = l3
	as = Fn1302(m, l2, 1555507, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		c = l
		goto b
	}
	au = *I(p.Add(a, u(e)))
	av = Fn5241(m, l2, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 1 {
		c = l
		goto b
	}
	G = 0
	ax = Fn1302(m, l2, 9359890, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 1 {
		c = G
		goto b
	}
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if H == 0 {
		goto q
	}
	az = Fn5118(m, H, l2, l3+2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = 0
		goto b
	}
q:
	f = 0
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if J != 0 {
		goto r
	}
	K = -1
s:
	if f < K {
		goto t
	}
	g = F
	goto k
l:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = aj
	goto m
t:
	t = *I(p.Add(a, v(u(e))+8))
	w = 0
	if t == w {
		d = w
		goto e
	}
	if f < 0 {
		d = w
		goto e
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aC <= f {
		d = 0
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+f<<2)), 0, 4)))
	d = aE
e:
	x = f + 1
	*I(p.Add(a, v(u(b))+104)) = x
	*I(p.Add(a, v(u(b))+100)) = 9359917
	*I(p.Add(a, v(u(b))+96)) = l3
	aF = Fn1302(m, l2, 9326109, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 1 {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if aH == 0 {
		goto u
	}
	*I(p.Add(a, v(u(b))+84)) = 9359917
	*I(p.Add(a, v(u(b))+80)) = l3
	aI = Fn1302(m, l2, 1539948, b+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 1 {
		goto c
	}
	aK = *I(p.Add(a, v(u(d))+12))
	aL = Fn5112(m, l2, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 1 {
		goto c
	}
	L = 0
	aN = Fn1302(m, l2, 9359890, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 1 {
		c = L
		goto b
	}
u:
	N = *I(p.Add(a, u(d)))
	if N == 0 {
		goto v
	}
	aP = Fn5118(m, N, l2, l3+4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto c
	}
v:
	aR = *I(p.Add(a, v(u(d))+4))
	if aR == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+68)) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l3
	aS = Fn1302(m, l2, 9324881, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 1 {
		goto c
	}
	h = 0
w:
	O = *I(p.Add(a, v(u(d))+4))
	if O != 0 {
		goto x
	}
	P = -1
y:
	if P <= h {
		goto i
	}
	y = *I(p.Add(a, v(u(d))+4))
	z = 0
	if y == z {
		n = z
		goto f
	}
	if h < 0 {
		n = z
		goto f
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if aV <= h {
		n = 0
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+h<<2)), 0, 4)))
	n = aX
f:
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l3
	Q = 0
	aY = Fn1302(m, l2, 1555532, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 1 {
		c = Q
		goto b
	}
	a0 = Fn5112(m, l2, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 1 {
		c = Q
		goto b
	}
	R = 0
	a2 = Fn1302(m, l2, 9359890, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < a2 {
		h = h + 1
		goto w
	}
	c = R
	goto b
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = aB
	goto s
c:
	goto o
i:
	a4 = *I(p.Add(a, v(u(d))+8))
	if a4 == 0 {
		f = x
		goto h
	}
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	a5 = Fn1302(m, l2, 9324940, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 1 {
		c = 0
		goto b
	}
	j = 0
z:
	S = *I(p.Add(a, v(u(d))+8))
	if S != 0 {
		goto A
	}
	T = -1
B:
	if j < T {
		goto C
	}
	f = x
	goto h
x:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = aU
	goto y
C:
	A = *I(p.Add(a, v(u(d))+8))
	B = 0
	if A == B {
		k = B
		goto g
	}
	if j < 0 {
		k = B
		goto g
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if a8 <= j {
		k = 0
		goto g
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+j<<2)), 0, 4)))
	k = ba
g:
	bb = Fn4149(m, k)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = Fn4141(m, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn4148(m, b+192, 128, k, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	U = 9359917
	*I(p.Add(a, v(u(b))+4)) = U
	if o != 0 {
		goto D
	}
	V = U
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = b + 192
	*I(p.Add(a, u(b))) = l3
	if o != 0 {
		goto F
	}
	W = 9359917
G:
	*I(p.Add(a, v(u(b))+12)) = W
	if o != 0 {
		goto H
	}
	X = 9359917
I:
	*I(p.Add(a, v(u(b))+8)) = X
	bg = Fn1302(m, l2, 1561219, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if 0 < bg {
		j = j + 1
		goto z
	}
	c = 0
	goto b
A:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = a7
	goto B
D:
	V = 1475708
	goto E
F:
	W = 1476966
	goto G
H:
	X = o
	goto I
}
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, b, R, e, S, T, s, U, V, W, X, Y, t, Z, aa, ab i
	var ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, w, x, am, an, g i
	var ao, h, ap, aq, ar, j, as, y, at, au, av, aw, ax, ay, k, az i
	var z, aA, aB, aC, aD, A, aE, C, D, aF, aG, aH, aI, aJ, aK, l i
	var aL, E, F, aM, aN, G, aO, aP, aQ, aR, aS, H, J, aT, aU, aV i
	var aW, n, aX, o, aY, aZ, a0, K, a1, L, a2, a3, q, a4, a5, a6 i
	var N, a7, a8, a9, O, ba, P, c, d, bb, bc, r i
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 72, 4)))
	if e != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 520363, 124, 33758)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 13, 786690, s, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = -1
d:
	m.G0 = b + 16
	return r
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if V != 3 {
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if W&7 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 520363, 129, 33758)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 13, 220, t, t)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		r = -1
		goto d
	}
a:
	return 0
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = Fn4149(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn4168(m, ab, b+8, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 520363, 135, 33758)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 199, f, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = -1
	d = f
b:
	bb = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, bb, d, 520363, 224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = c
	goto d
j:
	ai = *I(p.Add(a, v(u(b))+8))
	if ai == 0 {
		goto k
	}
	aj = *I(p.Add(a, v(u(b))+4))
	D = aj
l:
	aF = Fn4140(m, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn3258(m, e, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 520363, 177, 33758)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, 200, l, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = -1
	d = l
	goto b
c:
	o = Fn1124(m, l3, b+12, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 < o {
		goto n
	}
	Fn2571(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn2573(m, 520363, 205, 33758)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 13, 786691, K, K)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = -1
	d = 0
	goto b
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ak == 0 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if al != 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(e))+8))
	if w == 0 {
		goto o
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4)))
	if x != 0 {
		goto p
	}
o:
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 520363, 141, 33758)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 13, 199, g, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = -1
	d = g
	goto b
q:
	C = 1
	if h == C {
		c = C
		d = 0
		goto b
	}
	goto c
f:
	y = *I(p.Add(a, v(u(b))+4))
	if y != 912 {
		D = y
		goto l
	}
	at = Fn3258(m, e, 1010958)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto g
	}
	av = Fn3258(m, e, 794504)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 520363, 166, 33758)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 13, 200, k, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = -1
	d = k
	goto b
p:
	h = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, l4, l0, l3, l1, l2, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if 0 < h {
		goto q
	}
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 520363, 152, 33758)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 13, 524294, j, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = h
	d = j
	goto b
g:
	z = 0
	aA = Fn4519(m, l4, z, l1, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 < aA {
		goto c
	}
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 520363, 171, 33758)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 13, 786691, A, A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = -1
	d = z
	goto b
m:
	E = 0
	F = *I(p.Add(a, v(u(b))+8))
	if F == E {
		H = E
		goto h
	}
	aM = Fn4140(m, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	G = Fn3098(m, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if G != 0 {
		H = G
		goto h
	}
	Fn2571(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2573(m, 520363, 184, 33758)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, u(b))) = aR
	Fn2574(m, 13, 161, 40123, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = -1
	d = 0
	goto b
h:
	J = 0
	aT = Fn3059(m, l4, J, H, J, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 520363, 196, 33758)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 13, 524294, n, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = n
	d = 0
	goto b
n:
	L = *I(p.Add(a, v(u(b))+12))
	if L != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 520363, 210, 33758)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 13, 524301, q, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = -1
	d = q
	goto b
r:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	a6 = *I(p.Add(a, u(l2)))
	N = Fn3065(m, l4, a5, a6, L, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if N <= 0 {
		goto s
	}
	P = 1
t:
	c = P
	d = o
	goto b
s:
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 520363, 219, 33758)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 13, 524294, O, O)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	P = N
	goto t
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var H, aI, y, J, K, aJ, aK, r, c, aL, Y, Z, z, L, aM, aa i
	var N, ab, ac, ad, ae, af, ag, ah, e, n, s, o, t, ai, aN, aO i
	var aP, aQ, aR, aS, aj, aT, O, ak, aU, aV, aW, aX, aY, aZ, P, a0 i
	var al, f, am, h, an, ao, a1, a2, a3, a4, a5, a6, ap, a7, A, aq i
	var a8, a9, ba, bb, bc, ar, bd, be, bf, bg, bh, bi, Q, bj, bk, bl i
	var bm, as, q, k, g, l, w, C, x, at, bn, bo, bp, bq, br, bs i
	var bt, bu, au, av, bv, bw, bx, by, aw, bz, ax, ay, bA, az, bB, aA i
	var aB, R, T, U, D, E, F, bC, bD, aC, aD, bE, G, aE, bF, aF i
	var bG, V, W, bH, X, aG, bI, aH, d, bJ i
	var bK j
	_, _ = aL, bq
	H = 0
	aI = m.G0
	y = aI - 112
	m.G0 = y
	J = base.I32_div_s(l3-l2, i(12))
	if u(J) < 101 {
		r = y
		c = H
		goto c
	}
	K = Fn9055(m, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		d = H
		goto a
	}
	if K != 0 {
		r = K
		c = K
		goto c
	}
	Fn7932(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		d = 0
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bJ = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	if d == 0 {
		goto k
	}
	Fn9058(m, d)
	a = m.M
k:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	return 0
c:
	aL = base.B2i32(l2 == l3)
	if l2 == l3 {
		ag = H
		ah = 0
		goto l
	}
	Y = J
	Z = 0
	z = l2
	L = r
m:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(z+4)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+11)), 0, 1))))
	if aa < 0 {
		goto n
	}
	N = aa
o:
	if N != 0 {
		goto p
	}
	ab = 2
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ab)
	ac = base.B2i32(N == 0)
	ad = Z + ac
	ae = Y - ac
	af = z + 12
	if af != l3 {
		Y = ae
		Z = ad
		z = af
		L = L + 1
		goto m
	}
	ag = ae
	ah = ad
l:
	e = l1
	n = ag
	s = ah
	o = 0
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		O = 1
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if ai != aN {
		goto r
	}
	aO = *I(p.Add(a, u(t)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 36, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		d = c
		goto a
	}
	aj = aQ
s:
	if aj == -1 {
		goto t
	}
	aT = *I(p.Add(a, u(l0)))
	O = base.B2i32(aT == 0)
d:
	if e != 0 {
		goto u
	}
	f = 0
	am = 1
v:
	h = *I(p.Add(a, u(l0)))
	if O == am {
		goto w
	}
	if n != 0 {
		goto x
	}
w:
	an = 1
	if h == 0 {
		A = an
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if ao != a1 {
		goto y
	}
	a2 = *I(p.Add(a, u(h)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		d = c
		goto a
	}
	ap = a4
z:
	if ap == -1 {
		goto A
	}
	a7 = *I(p.Add(a, u(l0)))
	A = base.B2i32(a7 == 0)
e:
	if f != 0 {
		goto B
	}
	if A != 0 {
		goto f
	}
g:
	if l2 == l3 {
		aG = l2
		goto C
	}
	V = l2
	W = r
D:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bH == 2 {
		aH = V
		goto E
	}
	X = V + 12
	if X != l3 {
		V = X
		W = W + 1
		goto D
	}
	aG = X
C:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = bI | 4
	aH = aG
E:
	if c == 0 {
		goto F
	}
	Fn9058(m, c)
	a = m.M
F:
	m.G0 = y + 112
	return aH
n:
	N = aM
	goto o
p:
	ab = 1
	goto q
f:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = bG | 2
	goto g
h:
	if A^base.B2i32(aF == -1) != 0 {
		goto g
	}
	goto f
G:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	aF = bF
	goto h
r:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = aS
	goto s
t:
	*I(p.Add(a, u(l0))) = 0
	O = 1
	goto d
u:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ak != aU {
		goto H
	}
	aV = *I(p.Add(a, u(e)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 36, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		d = c
		goto a
	}
	P = aX
I:
	a0 = base.B2i32(P == -1)
	if P == -1 {
		goto J
	}
	al = e
K:
	f = al
	am = a0
	goto v
H:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	P = aZ
	goto I
J:
	al = 0
	goto K
x:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if ar != bd {
		goto L
	}
	be = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 36, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		d = c
		goto a
	}
	Q = bg
M:
	if l6 != 0 {
		as = Q
		goto N
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 28, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, l4, Q)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		d = c
		goto a
	}
	as = bl
N:
	q = o + 1
	k = n
	g = s
	l = l2
	w = r
	C = 0
O:
	if l != l3 {
		goto P
	}
	if C&1 == 0 {
		e = f
		n = k
		s = g
		o = q
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if at != bn {
		goto Q
	}
	bo = *I(p.Add(a, u(x)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 40, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, x)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		d = c
		goto a
	}
R:
	if u(g+k) < 2 {
		e = f
		n = k
		s = g
		o = q
		goto b
	}
	if l2 == l3 {
		e = f
		n = k
		s = g
		o = q
		goto b
	}
	D = g
	E = r
	F = l2
S:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bC != 2 {
		G = D
		goto i
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(F+4)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(F+11)), 0, 1))))
	if aC < 0 {
		goto T
	}
	aD = aC
U:
	if aD == q {
		G = D
		goto i
	}
	bE = 0
	*B(p.Add(a, u(E))) = b(bE)
	G = D + -1
i:
	aE = F + 12
	if aE != l3 {
		D = G
		E = E + 1
		F = aE
		goto S
	}
	e = f
	n = k
	s = G
	o = q
	goto b
y:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = a6
	goto z
A:
	*I(p.Add(a, u(l0))) = 0
	A = an
	goto e
B:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if aq != a8 {
		goto G
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		d = c
		goto a
	}
	aF = bb
	goto h
L:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	Q = bi
	goto M
Q:
	*I(p.Add(a, v(u(x))+12)) = at + 4
	goto R
P:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if bs != 1 {
		R = k
		T = g
		U = C
		goto j
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if bu < 0 {
		goto V
	}
	au = l
W:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+o<<2)), 0, 4)))
	if l6 != 0 {
		aw = av
		goto X
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 28, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i) i)(m, l4, av)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		d = c
		goto a
	}
	aw = bx
X:
	if as != aw {
		goto Y
	}
	bz = *I(p.Add(a, v(u(l))+4))
	ax = i(*S(p.Add(a, v(u(l))+11)))
	if ax < 0 {
		goto Z
	}
	ay = ax
aa:
	if ay != q {
		R = k
		T = g
		U = 1
		goto j
	}
	bA = 2
	*B(p.Add(a, u(w))) = b(bA)
	az = 1
	aA = g + az
	aB = az
ab:
	R = k + -1
	T = aA
	U = aB
j:
	k = R
	g = T
	l = l + 12
	w = w + 1
	C = U
	goto O
V:
	au = bt
	goto W
Y:
	bB = 0
	*B(p.Add(a, u(w))) = b(bB)
	aA = g
	aB = C
	goto ab
Z:
	ay = bz
	goto aa
T:
	aD = bD
	goto U
}
func Fn9793(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, W, c, w, x, X, Y, o, q, Z, y, aa, ab, ac, z, aN j
	var A, ad j
	var ae, af, B, C, ag, r, E, ah, l, ai, aj, F, g, G, aO, s i
	var ak, aP, al i
	var H, am, I, an, K, ao, ap, aQ, aR, aq, ar, as, L, at, au, av d
	var aw, aS, aT, ax, ay, e, N, O, az, aU, aV, P, aW, aX, aY, aZ d
	var a0, a1, aA, Q, R, S, aB, a2, a3, a4, aC, aD, aE, a5, a6, n d
	var T, a7, a8, a9, ba, bb, U, aF, V, aG, h, t, aH, aI, aJ, aK d
	var aL, aM, f d
	_, _ = aO, aP
	b = base.I64_reinterpret_f64(l1)
	W = 52
	ae = base.I32_wrap_i64(j(v(b)>>(uint(W)%64))) & 2047
	af = ae + -1086
	c = base.I64_reinterpret_f64(l0)
	B = base.I32_wrap_i64(j(v(c) >> (uint(W) % 64)))
	if u(B+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < u(af) {
		q = c
		g = 0
		goto b
	}
g:
	w = b << 1
	if v(w+-1) < 18437736874454810623 {
		goto h
	}
	H = d(1)
	if c == 4607182418800017408 {
		f = H
		goto a
	}
	if w == 0 {
		f = H
		goto a
	}
	x = c << 1
	if 18437736874454810624 < v(x) {
		goto i
	}
	if v(w) < 18437736874454810625 {
		goto j
	}
i:
	return base.F64_add(l0, l1)
a:
	return f
b:
	Z = -134217728
	aq = base.F64_reinterpret_i64(b & Z)
	y = q + -4604531861337669632
	aa = q - y&-4503599627370496
	ar = base.F64_reinterpret_i64((aa + 2147483648) & -4294967296)
	G = base.I32_wrap_i64(j(v(y)>>45)) & 127 << 5
	as = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 9725288, 8)))
	L = base.F64_add(base.F64_mul(ar, as), d(-1))
	aO = 0
	at = *D(p.Add(a, base.MemoryEA(m, 0, 9725232, 8)))
	au = base.F64_mul(L, at)
	av = base.F64_mul(L, au)
	ab = 52
	aw = base.F64_convert_i32_s(base.I32_wrap_i64(y >> (uint(ab) % 64)))
	aS = *D(p.Add(a, k[0]))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 9725304, 8)))
	ax = base.F64_add(base.F64_mul(aw, aS), aT)
	ay = base.F64_mul(as, base.F64_sub(base.F64_reinterpret_i64(aa), ar))
	e = base.F64_add(L, ay)
	N = base.F64_add(ax, e)
	O = base.F64_add(av, N)
	az = base.F64_mul(at, e)
	aU = *D(p.Add(a, k[1]))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 9725312, 8)))
	P = base.F64_mul(e, az)
	aW = *D(p.Add(a, base.MemoryEA(m, 0, 9725280, 8)))
	aX = *D(p.Add(a, k[2]))
	aY = *D(p.Add(a, k[3]))
	aZ = *D(p.Add(a, k[4]))
	a0 = *D(p.Add(a, k[5]))
	a1 = *D(p.Add(a, k[6]))
	aA = base.F64_add(base.F64_add(base.F64_add(av, base.F64_sub(N, O)), base.F64_add(base.F64_mul(ay, base.F64_add(au, az)), base.F64_add(base.F64_add(base.F64_mul(aw, aU), aV), base.F64_add(e, base.F64_sub(ax, N))))), base.F64_mul(base.F64_mul(e, P), base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(e, aW), aX)), base.F64_add(base.F64_mul(e, aY), aZ))), base.F64_add(base.F64_mul(e, a0), a1))))
	Q = base.F64_add(O, aA)
	R = base.F64_reinterpret_i64(base.I64_reinterpret_f64(Q) & Z)
	S = base.F64_mul(aq, R)
	ac = base.I64_reinterpret_f64(S)
	s = base.I32_wrap_i64(j(v(ac)>>(uint(ab)%64))) & 2047
	if u(s+-969) < 63 {
		ak = s
		goto e
	}
	if 968 < u(s) {
		goto k
	}
	if g != 0 {
		goto l
	}
	aB = d(1)
m:
	return aB
h:
	if v(c<<1+-1) < 18437736874454810623 {
		goto n
	}
	I = base.F64_mul(l0, l0)
	if -1 < c {
		K = I
		goto o
	}
	C = base.I32_wrap_i64(j(v(b)>>52)) & 2047
	if u(C) < 1023 {
		r = 0
		goto c
	}
	if 1075 < u(C) {
		r = 2
		goto c
	}
	X = j(1) << (uint(base.I64_extend_i32_u(1075-C)) % 64)
	if (X+-1)&b != 0 {
		r = 0
		goto c
	}
	if X&b == 0 {
		goto p
	}
	ag = 1
q:
	r = ag
c:
	if r == 1 {
		goto r
	}
	an = I
s:
	K = an
o:
	if -1 < b {
		f = K
		goto a
	}
	return base.F64_div(d(1), K)
j:
	if x == 9214364837600034816 {
		f = H
		goto a
	}
	if base.B2i32(v(x) < 9214364837600034816)^base.B2i32(b < 0) != 0 {
		goto t
	}
	am = base.F64_mul(l1, l1)
u:
	return am
t:
	am = d(0)
	goto u
n:
	if -1 < c {
		o = c
		aj = B
		F = 0
		goto f
	}
	E = base.I32_wrap_i64(j(v(b)>>52)) & 2047
	if u(E) < 1023 {
		l = 0
		goto d
	}
	if 1075 < u(E) {
		l = 2
		goto d
	}
	Y = j(1) << (uint(base.I64_extend_i32_u(1075-E)) % 64)
	if (Y+-1)&b != 0 {
		l = 0
		goto d
	}
	if Y&b == 0 {
		goto v
	}
	ah = 1
w:
	l = ah
d:
	if l != 0 {
		goto x
	}
	ao = base.F64_sub(l0, l0)
	return base.F64_div(ao, ao)
p:
	ag = 2
	goto q
r:
	an = base.F64_neg(I)
	goto s
f:
	if 4294967167 < u(af) {
		goto y
	}
	ap = d(1)
	if o == 4607182418800017408 {
		f = ap
		goto a
	}
	if u(ae) < 958 {
		f = ap
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < v(o)) {
		goto z
	}
	aQ = Fn9790(m, 0, d(3.105036184601418e+231))
	a = m.M
	return aQ
x:
	if l == 1 {
		goto A
	}
	ai = 0
B:
	o = base.I64_reinterpret_f64(l0) & 9223372036854775807
	aj = B & 2047
	F = ai
	goto f
v:
	ah = 2
	goto w
A:
	ai = 262144
	goto B
y:
	if aj != 0 {
		q = o
		g = F
		goto b
	}
	q = base.I64_reinterpret_f64(base.F64_mul(l0, d(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	g = F
	goto b
z:
	aR = Fn9790(m, 0, d(1.2882297539194267e-231))
	a = m.M
	return aR
e:
	aP = 0
	a4 = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	aC = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	aD = base.F64_add(base.F64_mul(S, a4), aC)
	aE = base.F64_sub(aD, aC)
	a5 = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	a6 = *D(p.Add(a, k[7]))
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, aq), R), base.F64_mul(l1, base.F64_add(base.F64_add(aA, base.F64_sub(O, Q)), base.F64_sub(Q, R)))), base.F64_add(base.F64_mul(aE, a5), base.F64_add(base.F64_mul(aE, a6), S)))
	T = base.F64_mul(n, n)
	a7 = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	a8 = *D(p.Add(a, k[8]))
	a9 = *D(p.Add(a, k[9]))
	ba = *D(p.Add(a, k[10]))
	z = base.I64_reinterpret_f64(aD)
	al = base.I32_wrap_i64(z) << 4 & 2032
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 9729496, 8)))
	U = base.F64_add(base.F64_mul(base.F64_mul(T, T), base.F64_add(base.F64_mul(n, a7), a8)), base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(n, a9), ba)), base.F64_add(bb, n)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(al+i(k[11]))), 0, 8)))
	A = aN + (z+base.I64_extend_i32_u(g))<<45
	if ak != 0 {
		goto C
	}
	if z&2147483648 != 0 {
		goto D
	}
	aF = base.F64_reinterpret_i64(A + -4544132024016830464)
	aL = base.F64_mul(base.F64_add(base.F64_mul(aF, U), aF), d(5.486124068793689e+303))
E:
	return aL
k:
	if u(s) < 1033 {
		ak = 0
		goto e
	}
	if -1 < ac {
		goto F
	}
	a2 = Fn9790(m, g, d(1.2882297539194267e-231))
	a = m.M
	return a2
l:
	aB = d(-1)
	goto m
F:
	a3 = Fn9790(m, g, d(3.105036184601418e+231))
	a = m.M
	return a3
C:
	aM = base.F64_reinterpret_i64(A)
	f = base.F64_add(base.F64_mul(aM, U), aM)
	goto a
D:
	ad = A + 4602678819172646912
	V = base.F64_reinterpret_i64(ad)
	aG = base.F64_mul(V, U)
	h = base.F64_add(aG, V)
	if base.F64_lt(base.F64_abs(h), d(1)) == 0 {
		aK = h
		goto G
	}
	if base.F64_lt(h, d(0)) != 0 {
		goto H
	}
	t = d(1)
I:
	aH = base.F64_add(h, t)
	aI = base.F64_sub(base.F64_add(aH, base.F64_add(base.F64_add(aG, base.F64_sub(V, h)), base.F64_add(h, base.F64_sub(t, aH)))), t)
	if base.F64_eq(aI, d(0)) != 0 {
		goto J
	}
	aJ = aI
K:
	aK = aJ
G:
	aL = base.F64_mul(aK, d(2.2250738585072014e-308))
	goto E
H:
	t = d(-1)
	goto I
J:
	aJ = base.F64_reinterpret_i64(ad & j(-9223372036854775807-1))
	goto K
}
func Fn9957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, aO, t, aP, w, aQ, aR, c, e, f, aS, aT, x, P, Q, y i
	var R, aU, aV, S, T, U, aW, V, W, z, A, X, aX, Y, g, Z i
	var aY, aa, aZ, a0, h, ab, ac, ad, a1, ae, af, ag, a2, ah, j, C i
	var ai, a3, aj, ak, al, am, a4, an, ao, a5, ap, aq, a6, D, a7, a8 i
	var a9, ba, ar, as, bb, at, E, F, au, bc, av, G, H, bd, aw, be i
	var bf, bg, bh, ax, bi, bj, ay, bk, az, bl, aA, aB, l, J, aC, bm i
	var aD, aE, n, o, bn, bo, bp, bq, br, aF, bs, aG, bt, bu, K, q i
	var aH, aI, r, aJ, bv, bw, L, bx, aK, by, N, aL, s, aM, aN, bz i
	var O i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, v(u(d))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	w = (aP<<2 + 11) & -8
	if u(aO-t) < u(w) {
		goto i
	}
	*I(p.Add(a, v(u(d))+4)) = t + w
	c = t
j:
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, v(u(l0))+164))
	if f != -1 {
		goto k
	}
	x = 1
l:
	P = e + 4
	Q = *I(p.Add(a, v(u(l0))+128))
	if u(Q) < 2 {
		U = x
		goto m
	}
	y = P
	R = x
n:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 105, 1))))
	S = R | aV
	T = y + 8
	if u(T) < u(e+Q<<2) {
		y = T
		R = S
		goto n
	}
	U = S
m:
	aW = U & 1
	*B(p.Add(a, v(u(l0))+105)) = b(aW)
	V = *I(p.Add(a, v(u(l0))+196))
	if u(V) < 2 {
		g = 0
		goto o
	}
	W = i(u(V) >> 1)
	z = P
	A = c
	X = W
p:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = aX
	Y = X + -1
	if Y != 0 {
		z = z + 8
		A = A + 4
		X = Y
		goto p
	}
	g = W
o:
	if f == -1 {
		aa = g
		goto q
	}
	Z = 2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e+f<<(uint(Z)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g<<(uint(Z)%32))), 0, 4))) = aY
	aa = g + 1
q:
	aZ = Fn13018(m, l0, 384066, c, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+98)))
	ab = h + -14
	ac = ab & 255
	if 5 < u(ac) {
		goto r
	}
	if i(base.Ui32(i(57))>>(uint(ac)%32))&1 != 0 {
		goto s
	}
r:
	if u(h) < 17 {
		goto t
	}
	ad = h + -226
u:
	ae = ad
v:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae<<2+i(k[12]))), 0, 4)))
	*I(p.Add(a, v(u(l0))+168)) = af
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+196))
	if u(ag) < 2 {
		al = 0
		goto w
	}
	a2 = *I(p.Add(a, v(u(l0))+116))
	ah = i(u(ag) >> 1)
	j = a2 + 4
	C = c
	ai = ah
x:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if a3 == aj {
		goto y
	}
	*I(p.Add(a, u(j))) = aj
y:
	ak = ai + -1
	if ak != 0 {
		j = j + 8
		C = C + 4
		ai = ak
		goto x
	}
	al = ah
w:
	am = *I(p.Add(a, v(u(l0))+164))
	if am == -1 {
		goto c
	}
	a4 = *I(p.Add(a, v(u(l0))+116))
	an = 2
	ao = a4 + am<<(uint(an)%32)
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c+al<<(uint(an)%32))), 0, 4)))
	if a5 == ap {
		goto c
	}
	*I(p.Add(a, u(ao))) = ap
c:
	aq = *I(p.Add(a, v(u(l0))+160))
	if aq == -1 {
		goto e
	}
	a6 = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(a6+aq<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = D
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 84, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, D)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+172)) = a9
	ar = 1
	as = *I(p.Add(a, v(u(l0))+196))
	if u(as) < 2 {
		G = ar
		goto z
	}
	bb = *I(p.Add(a, v(u(l0))+116))
	at = i(u(as) >> 1)
	E = c + 4
	F = bb
	au = at
A:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = bc
	av = au + -1
	if av != 0 {
		E = E + 4
		F = F + 8
		au = av
		goto A
	}
	G = at + 1
z:
	H = Fn9958(m, c, G, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if H == 0 {
		O = ar
		goto f
	}
	aw = 1
	if H&aw == 0 {
		goto g
	}
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 664, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ax = 1
	bi = Fn13022(m, l0+204, bg, c, G, 7, ax, ax)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		O = aw
		goto f
	}
	ay = *I(p.Add(a, v(u(l0))+116))
	bk = *I(p.Add(a, v(u(l0))+160))
	az = ay + bk<<2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = *I(p.Add(a, u(c)))
	if bl == aA {
		goto B
	}
	*I(p.Add(a, u(az))) = aA
B:
	aB = *I(p.Add(a, v(u(l0))+196))
	if u(aB) < 2 {
		goto g
	}
	l = ay
	J = c + 4
	aC = i(u(aB) >> 1)
C:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if bm == aD {
		goto D
	}
	*I(p.Add(a, u(l))) = aD
D:
	aE = aC + -1
	if aE != 0 {
		l = l + 8
		J = J + 4
		aC = aE
		goto C
	}
g:
	n = 0
	o = l0 + 216
E:
	if i(u(H)>>(uint(n)%32))&1 == 0 {
		goto h
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bn != 0 {
		goto h
	}
	bo = *I(p.Add(a, v(u(l0))+116))
	bp = *I(p.Add(a, v(u(l0))+160))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bo+bp<<2)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	aF = Fn9959(m, l1, n, bq, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, u(o))) = aF
	if aF == 0 {
		goto b
	}
h:
	aG = n + 1
	if aG != 5 {
		n = aG
		o = o + 4
		goto E
	}
	bt = *I(p.Add(a, v(u(l0))+196))
	if bt == 0 {
		goto e
	}
	bu = *I(p.Add(a, v(u(l0))+116))
	K = 0
	q = K
	aH = bu
	aI = K
F:
	r = *I(p.Add(a, v(u(l0))+172))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH+q)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 84, 4)))
	L = m.T0[bw].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+116))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aK+q)), 0, 4)))
	if r != L {
		goto G
	}
	aM = r
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 88, 4))) = aM
	aN = aI + 2
	bz = *I(p.Add(a, v(u(l0))+196))
	if u(aN) < u(bz) {
		q = q + 8
		aH = aK
		aI = aN
		goto F
	}
	O = K
f:
	return O
i:
	aQ = Fn52150(m, d, w)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		c = aQ
		goto j
	}
a:
	return 0
b:
	return 1
k:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e+f<<2)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 105, 1))))
	x = aT
	goto l
s:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab&255<<2)), 9762852, 4)))
	ae = a1
	goto v
t:
	ad = h
	goto u
e:
	return 0
G:
	N = 3
	if r == N {
		s = N
		goto d
	}
	if L == 3 {
		s = N
		goto d
	}
	switch r + -2 {
	case 0, 2:
		goto I
	default:
		s = 1
	}
d:
	aM = s
	goto H
I:
	if (L+-2)&-3 != 0 {
		goto J
	}
	aL = 4
K:
	s = aL
	goto d
J:
	aL = 1
	goto K
}
func Fn10577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, D, ad, ae, af, ag, ah, ai, aj, E, ak, al, am, an, ao i
	var d, F, ap, aq, ar, G, as, at, au, H, av, aw, ax, ay, az, l i
	var aA, aB, K, aC, aD, aE, aF, aG, aH, aI, L, g, e, aJ, n, N i
	var aK, aL, aM, aN, aO, aP, aQ, O, aR, aS, aT, aU, aV, aW, o, aX i
	var aY, aZ, a0, a1, q, a2, a3, a4, a5, a6, a7, P, a8, a9, ba, bb i
	var bc, Q, bd, be, bf, R, bg, r, bh, bi, bj, bk, bl, bm, s, bn i
	var bo, S, bp, bq, br, bs, T, U, V, t, f, w, x, y, z, A i
	var W, bt, bu, bv, bw, bx, B, h, C, by, X, bz, bA, bB, bC, bD i
	var Y, Z, aa, ab, ac, b i
	var bE, bF, bG, bH j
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
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 20, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, P, a8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bd = *I(p.Add(a, v(u(l0))+4))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	R = m.T0[bf].(func(*base.Module, i, i) i)(m, Q, bd)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bb < 0 {
		goto j
	}
	if -1 < R {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+8))
	bh = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = bh
	*I(p.Add(a, v(u(l0))+4)) = r
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, r, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if -1 < bl {
		goto c
	}
	bG = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bG, j(32))
c:
	T = l0 + 12
	if T == l1 {
		b = c
		goto b
	}
	U = 0
	t = l0 + 8
	w = T
	y = U
	A = U
	V = t
	f = w
	x = y
	z = A
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 20, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i) i)(m, W, bt)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if -1 < bw {
		aa = x
		goto d
	}
	B = *I(p.Add(a, u(f)))
	h = z
l:
	C = l0 + h
	by = *I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 4))) = by
	if h != -8 {
		goto m
	}
	Y = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = B
	Z = x + 1
	if Z != 8 {
		aa = Z
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	L = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn10576(m, l0, L, g, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = l1 + -4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 20, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i) i)(m, N, aK)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if -1 < aN {
		b = c
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aQ = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aQ
	*I(p.Add(a, u(n))) = aP
	O = *I(p.Add(a, u(e)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, O, aR)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if -1 < aU {
		b = c
		goto b
	}
	aW = *I(p.Add(a, u(g)))
	o = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = o
	*I(p.Add(a, u(e))) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, o, aX)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if -1 < a0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+8))
	a2 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a2
	*I(p.Add(a, v(u(l0))+4)) = q
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, q, a3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if -1 < a6 {
		b = c
		goto b
	}
	bF = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bF, j(32))
	return 1
h:
	Fn10576(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return 1
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, E, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = l1 + -4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ap = *I(p.Add(a, v(u(l0))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	G = m.T0[ar].(func(*base.Module, i, i) i)(m, F, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if an < 0 {
		goto o
	}
	if -1 < G {
		b = c
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = au
	*I(p.Add(a, u(d))) = at
	H = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, H, av)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if -1 < ay {
		b = c
		goto b
	}
	bE = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bE, j(32))
	return 1
f:
	k = l1 + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, D, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if -1 < ag {
		b = c
		goto b
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = aj
	*I(p.Add(a, u(k))) = ai
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if !(-1 < G) {
		aA = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = aA
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aB
	K = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, K, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if -1 < aE {
		b = c
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aH
	*I(p.Add(a, u(d))) = aG
	return 1
j:
	s = *I(p.Add(a, u(l0)))
	if !(-1 < R) {
		bn = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = s
		*I(p.Add(a, u(l0))) = bn
		goto c
	}
	bo = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = bo
	S = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 20, 4)))
	br = m.T0[bq].(func(*base.Module, i, i) i)(m, S, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if -1 < br {
		goto c
	}
	bH = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bH, j(32))
	goto c
p:
	b = 1
	goto b
d:
	ab = 4
	ac = f + ab
	if ac != l1 {
		t = f
		w = ac
		y = aa
		A = z + ab
		V = t
		f = w
		x = y
		z = A
		goto k
	}
	goto p
e:
	Y = l0 + X + 12
	goto n
m:
	X = h + -4
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 20, 4)))
	bC = m.T0[bB].(func(*base.Module, i, i) i)(m, B, bz)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC < 0 {
		h = X
		goto l
	}
	goto e
	goto e
}
func Fn11984(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var ao, c, w, e, x, l, y, z, A, b i
	var f j
	var B, C, E, F, G, H, I, J, K, L, N, O, P, Q, R, S d
	var T, U, V, W, X, Y, Z, aa, g, k, ab, n, ac, h, ad, o d
	var ae, q, af, ag, r, s, t, ah, ai, aj, ak, al, am, ap, an, aq d
	var ar d
	ao = m.G0
	c = ao - 48
	m.G0 = c
	f = base.I64_reinterpret_f64(l0)
	w = base.I32_wrap_i64(j(v(f) >> 32))
	e = w & 2147483647
	if 1074752122 < u(e) {
		goto d
	}
	if w&1048575 == 598523 {
		goto b
	}
	if 1073928572 < u(e) {
		goto e
	}
	if f < 0 {
		goto f
	}
	B = base.F64_add(l0, d(-1.5707963267341256))
	C = d(-6.077100506506192e-11)
	E = base.F64_add(B, C)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = E
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(B, E), C)
	b = 1
a:
	m.G0 = c + 48
	return b
g:
	if u(e) < 2146435072 {
		goto h
	}
	ah = base.F64_sub(l0, l0)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = ah
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = ah
	b = 0
	goto a
b:
	g = base.F64_add(base.F64_add(base.F64_mul(l0, d(0.6366197723675814)), d(6.755399441055744e+15)), d(-6.755399441055744e+15))
	k = base.F64_add(l0, base.F64_mul(g, d(-1.5707963267341256)))
	ab = base.F64_mul(g, d(6.077100506506192e-11))
	n = base.F64_sub(k, ab)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
	x = i(u(e) >> 20)
	if x-base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>52))&2047 < 17 {
		r = n
		s = k
		t = ab
		goto c
	}
	ac = base.F64_mul(g, d(6.077100506303966e-11))
	h = base.F64_sub(k, ac)
	ad = base.F64_sub(base.F64_mul(g, d(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, h), ac))
	o = base.F64_sub(h, ad)
	*D(p.Add(a, u(l1))) = o
	if 50 <= x-base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>52))&2047 {
		goto i
	}
	r = o
	s = h
	t = ad
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_sub(base.F64_sub(s, r), t)
	b = base.I32_trunc_sat_f64_s(g)
	goto a
d:
	if 1075594811 < u(e) {
		goto j
	}
	if 1075183036 < u(e) {
		goto k
	}
	if e == 1074977148 {
		goto b
	}
	if f < 0 {
		goto l
	}
	P = base.F64_add(l0, d(-4.712388980202377))
	Q = d(-1.8231301519518578e-10)
	R = base.F64_add(P, Q)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = R
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(P, R), Q)
	b = 3
	goto a
e:
	if f < 0 {
		goto m
	}
	I = base.F64_add(l0, d(-3.1415926534682512))
	J = d(-1.2154201013012384e-10)
	K = base.F64_add(I, J)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = K
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(I, K), J)
	b = 2
	goto a
f:
	F = base.F64_add(l0, d(1.5707963267341256))
	G = d(6.077100506506192e-11)
	H = base.F64_add(F, G)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = H
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(F, H), G)
	b = -1
	goto a
m:
	L = base.F64_add(l0, d(3.1415926534682512))
	N = d(1.2154201013012384e-10)
	O = base.F64_add(L, N)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = O
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(L, O), N)
	b = -2
	goto a
j:
	if 1094263290 < u(e) {
		goto g
	}
	goto b
k:
	if e == 1075388923 {
		goto b
	}
	if f < 0 {
		goto n
	}
	V = base.F64_add(l0, d(-6.2831853069365025))
	W = d(-2.430840202602477e-10)
	X = base.F64_add(V, W)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = X
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(V, X), W)
	b = 4
	goto a
l:
	S = base.F64_add(l0, d(4.712388980202377))
	T = d(1.8231301519518578e-10)
	U = base.F64_add(S, T)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = U
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(S, U), T)
	b = -3
	goto a
n:
	Y = base.F64_add(l0, d(6.2831853069365025))
	Z = d(2.430840202602477e-10)
	aa = base.F64_add(Y, Z)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = aa
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_sub(Y, aa), Z)
	b = -4
	goto a
i:
	ae = base.F64_mul(g, d(2.0222662487111665e-21))
	q = base.F64_sub(h, ae)
	af = base.F64_sub(base.F64_mul(g, d(8.4784276603689e-32)), base.F64_sub(base.F64_sub(h, q), ae))
	ag = base.F64_sub(q, af)
	*D(p.Add(a, u(l1))) = ag
	r = ag
	s = q
	t = af
	goto c
h:
	ai = base.F64_reinterpret_i64(f&4503599627370495 | 4710765210229538816)
	aj = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ai))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aj
	ak = d(1.6777216e+07)
	al = base.F64_mul(base.F64_sub(ai, aj), ak)
	am = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(al))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = am
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = base.F64_mul(base.F64_sub(al, am), ak)
	l = c + 32
	y = 4
o:
	z = y + -1
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_eq(ap, d(0)) != 0 {
		l = l + -8
		y = z
		goto o
	}
	A = Fn11983(m, c+16, c, i(u(e)>>20)+-1046, z, 1)
	a = m.M
	an = *D(p.Add(a, u(c)))
	if !(-1 < f) {
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.F64_neg(an)
		aq = *D(p.Add(a, v(u(c))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_neg(aq)
		b = 0 - A
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = an
	ar = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = ar
	b = A
	goto a
}
func Fn12391(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, af, c, l, ag, z, ah, ai, e, aj, ak, A, al, am, q, an i
	var ao, C, ap, aq, r, ar, as, D, at, au, n, av, aw, E, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var F, aP, aQ, aR, aS, aT, aU, G, aV, aW, aX, aY, aZ, s, t, w i
	var a0, f, g, x, H, K, L, N, O, a1, P, Q, a2, y, R, a3 i
	var S, a4, a5, T, a6, a7, a8, a9, ba, bb, U, bc, bd, be, V, bf i
	var bg, bh, bi, bj, bk, bl, W, bm, bn, X, bo, bp, Y, bq, br, Z i
	var bs, bt, aa, bu, bv, ab, bw, bx, ac, by, bz, ad, bA i
	var o, bB, ae, bC, h j
	_, _, _, _, _, _ = aE, aG, aI, aK, aO, a9
	d = 0
	o = 0
	af = m.G0
	c = af - 480
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 1))) = b(d)
	*I(p.Add(a, v(u(c))+472)) = d
	l = 15060140
	*I(p.Add(a, v(u(c))+468)) = l
	*J(p.Add(a, v(u(c))+460)) = o
	*B(p.Add(a, v(u(c))+456)) = b(d)
	*I(p.Add(a, v(u(c))+452)) = d
	*I(p.Add(a, v(u(c))+448)) = l
	*J(p.Add(a, v(u(c))+440)) = o
	*B(p.Add(a, v(u(c))+436)) = b(d)
	*I(p.Add(a, v(u(c))+432)) = d
	*I(p.Add(a, v(u(c))+428)) = l
	*J(p.Add(a, v(u(c))+420)) = o
	*B(p.Add(a, v(u(c))+416)) = b(d)
	*I(p.Add(a, v(u(c))+412)) = d
	*I(p.Add(a, v(u(c))+408)) = l
	*J(p.Add(a, v(u(c))+400)) = o
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 144, 4)))
	e = m.T0[ai].(func(*base.Module, i, i) i)(m, z, c+460)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 4)))
	q = m.T0[am].(func(*base.Module, i, i) i)(m, A, c+440)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 144, 4)))
	r = m.T0[aq].(func(*base.Module, i, i) i)(m, C, c+420)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 144, 4)))
	n = m.T0[au].(func(*base.Module, i, i) i)(m, D, c+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 132, 4)))
	bB = m.T0[ay].(func(*base.Module, i) j)(m, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	aA = *I(p.Add(a, v(u(l0))+116))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if aC != 1 {
		goto g
	}
c:
	aD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	h = 0
b:
	bt = i(*B(p.Add(a, v(u(c))+416)))
	if bt != 1 {
		goto h
	}
	aa = 0
	*I(p.Add(a, v(u(c))+412)) = aa
	*B(p.Add(a, v(u(c))+416)) = b(aa)
	bu = *I(p.Add(a, v(u(c))+400))
	Fn9058(m, bu)
	a = m.M
h:
	bv = i(*B(p.Add(a, v(u(c))+436)))
	if bv != 1 {
		goto i
	}
	ab = 0
	*I(p.Add(a, v(u(c))+432)) = ab
	*B(p.Add(a, v(u(c))+436)) = b(ab)
	bw = *I(p.Add(a, v(u(c))+420))
	Fn9058(m, bw)
	a = m.M
i:
	bx = i(*B(p.Add(a, v(u(c))+456)))
	if bx != 1 {
		goto j
	}
	ac = 0
	*I(p.Add(a, v(u(c))+452)) = ac
	*B(p.Add(a, v(u(c))+456)) = b(ac)
	by = *I(p.Add(a, v(u(c))+440))
	Fn9058(m, by)
	a = m.M
j:
	bz = i(*B(p.Add(a, v(u(c))+476)))
	if bz != 1 {
		goto k
	}
	ad = 0
	*I(p.Add(a, v(u(c))+472)) = ad
	*B(p.Add(a, v(u(c))+476)) = b(ad)
	bA = *I(p.Add(a, v(u(c))+460))
	Fn9058(m, bA)
	a = m.M
k:
	m.G0 = c + 480
	return h
d:
	h = 1
	goto b
e:
	if bi == 0 {
		h = 0
		goto b
	}
	goto d
a:
	bk = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 1))))
	if bl != 1 {
		goto l
	}
	W = 0
	*I(p.Add(a, v(u(c))+412)) = W
	*B(p.Add(a, v(u(c))+416)) = b(W)
	bm = *I(p.Add(a, v(u(c))+400))
	Fn9058(m, bm)
	a = m.M
l:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if bn != 1 {
		goto m
	}
	X = 0
	*I(p.Add(a, v(u(c))+432)) = X
	*B(p.Add(a, v(u(c))+436)) = b(X)
	bo = *I(p.Add(a, v(u(c))+420))
	Fn9058(m, bo)
	a = m.M
m:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 1))))
	if bp != 1 {
		goto n
	}
	Y = 0
	*I(p.Add(a, v(u(c))+452)) = Y
	*B(p.Add(a, v(u(c))+456)) = b(Y)
	bq = *I(p.Add(a, v(u(c))+440))
	Fn9058(m, bq)
	a = m.M
n:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 1))))
	if br != 1 {
		goto o
	}
	Z = 0
	*I(p.Add(a, v(u(c))+472)) = Z
	*B(p.Add(a, v(u(c))+476)) = b(Z)
	bs = *I(p.Add(a, v(u(c))+460))
	Fn9058(m, bs)
	a = m.M
o:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	return 0
g:
	aE = Fn11009(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn11009(m, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn11009(m, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn11009(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aN = Fn9471(m, aM, 921903)
	a = m.M
	aO = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aP = *I(p.Add(a, k[13]))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 32, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i) i)(m, F, aP, aQ)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ae = 1
	if aT == 0 {
		h = ae
		goto b
	}
	G = *I(p.Add(a, k[14]))
	aV = *I(p.Add(a, u(e)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, G, aV, 100811)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		h = ae
		goto b
	}
	s = c + 288
	*I(p.Add(a, v(u(c))+280)) = s
	t = c + 16
	*I(p.Add(a, v(u(c))+8)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	f = c + 284
	g = c + 12
	x = Fn9486(m, w, 64)
	a = m.M
	if x != 0 {
		goto p
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = H
f:
	a3 = *I(p.Add(a, u(f)))
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+a3)), 0, 1))) = b(S)
	a4 = *I(p.Add(a, u(g)))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+a4)), 0, 1))) = b(S)
	a5 = *I(p.Add(a, k[15]))
	if a5 != 2 {
		goto q
	}
	T = *I(p.Add(a, k[16]))
	a6 = *I(p.Add(a, u(e)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 48, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i) i)(m, T, a6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
q:
	bb = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bb+384)), 0, 4)))
	bc = *I(p.Add(a, u(e)))
	bd = *I(p.Add(a, v(u(c))+280))
	be = *I(p.Add(a, v(u(c))+8))
	V = Fn15149(m, U, bc, bd, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if bB == 0 {
		goto r
	}
	h = base.I64_extend_i32_u(V)
	goto b
p:
	K = x - w
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = K
	L = a0 + (K ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = L
	N = *I(p.Add(a, u(f)))
	if u(N) < 97 {
		P = N
		Q = L
		goto s
	}
	O = 96
	*I(p.Add(a, u(f))) = O
	a1 = *I(p.Add(a, u(g)))
	P = O
	Q = a1
s:
	if u(Q) < 256 {
		y = P
		goto t
	}
	*I(p.Add(a, u(g))) = 255
	a2 = *I(p.Add(a, u(f)))
	y = a2
t:
	if y == 0 {
		goto u
	}
	base.MemoryCopy(m, s, w, y)
u:
	R = *I(p.Add(a, u(g)))
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, t, x+1, R)
	goto f
r:
	if V != 0 {
		goto d
	}
	bg = *I(p.Add(a, u(e)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bi = Fn15150(m, U, bg, bh, base.B2i32(aN == 0))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, al, c, am, G, an, ao, t, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, H, w, aC, aD, o, K, L, aE, N, aF, aG i
	var aH, aI, x, O, g, e, h, aJ, P, aK, aL, Q, aM, aN, aO, aP i
	var aQ, R, aR, y, aS, aT, aU, aV, aW, S, T, V, W, aX, aY, aZ i
	var a0, X, Y, a1, l, a2, Z, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, aa, be, ab, ac, n, q, ad, bf, d, bg, bh, A, ae, bi i
	var bj, bk, bl, bm, bn, bo, C, D, z, af, E, bp, ag, bq, ah, ai i
	var br, bs, bt, bu, bv, bw, r, bx, by, F, aj, bz, bA, bB, bC, ak i
	var bD, bE, bF, s i
	var bG, bH, bI j
	_ = aH
	f = 0
	al = m.G0
	c = al - 288
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = f
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 368, 4)))
	if am == f {
		s = f
		goto c
	}
	G = *I(p.Add(a, v(u(l2))+160))
	an = Fn23985(m, l0, l1, l2+32, c+76, c+72, c+68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+76))
	if t == 0 {
		goto h
	}
	ap = *I(p.Add(a, v(u(c))+68))
	if ap != 2 {
		goto h
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 1))) = b(aq)
h:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 494, 1))))
	if ar != 1 {
		r = t
		goto e
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	if as&4 != 0 {
		r = t
		goto e
	}
	if G == 0 {
		r = t
		goto e
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 116, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 1 {
		goto p
	}
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 116, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 13 {
		goto i
	}
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	H = *I(p.Add(a, v(u(l1))+136))
	w = *I(p.Add(a, v(u(l1))+132))
	if w == 0 {
		x = w
		goto j
	}
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if aD == aC {
		x = w
		goto j
	}
	o = 0
q:
	K = c + 80 + o
	if o == 192 {
		goto r
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	if L != 0 {
		o = o + 1
		goto q
	}
s:
	N = *I(p.Add(a, k[16]))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 108, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 48, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, N, c+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = c + 80
j:
	O = 0
	g = G
	e = O
	h = O
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 280, 4)))
	Q = m.T0[aL].(func(*base.Module, i) i)(m, P)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 116, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 1 {
		n = e
		q = h
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aR = *I(p.Add(a, v(u(g))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 140, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, R, aS, aB)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		n = e
		q = h
		goto f
	}
	S = 1
	T = *I(p.Add(a, v(u(y))+136))
	if T == 0 {
		l = S
		goto g
	}
	if H == 0 {
		l = S
		goto g
	}
	V = 0
	W = *I(p.Add(a, k[17]))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 112, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i) i)(m, W, T, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		d = V
		goto b
	}
	X = 2
	if x == 0 {
		l = X
		goto g
	}
	Y = *I(p.Add(a, v(u(y))+132))
	if Y == 0 {
		l = X
		goto g
	}
	a1 = Fn9471(m, Y, x)
	a = m.M
	if a1 != 0 {
		d = V
		goto b
	}
	l = 3
g:
	if l <= h {
		goto t
	}
	n = g
	q = l
f:
	ad = *I(p.Add(a, u(g)))
	if ad != 0 {
		g = ad
		e = n
		h = q
		goto k
	}
	if n == 0 {
		goto i
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	d = bf
b:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 72, 4)))
	if bh == 3 {
		goto d
	}
	A = *I(p.Add(a, v(u(c))+76))
	if d == 0 {
		goto l
	}
	if A == 0 {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 80, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i) i)(m, ae, bi, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto m
	}
	bn = *I(p.Add(a, v(u(l0))+1756))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 52, 4)))
	C = 1052
	D = 0
	z = -40
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[18]))), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[19]))), 0, 4)))
	if C < E {
		goto n
	}
	if af+E <= C {
		goto n
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	ag = 2
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp+(C-E)<<(uint(ag)%32)+D<<(uint(ag)%32))), 0, 4)))
	ai = bq
v:
	br = *I(p.Add(a, u(l1)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 184, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, v(u(l0))+v(k[20])))
	*I(p.Add(a, v(u(c))+36)) = bv
	*I(p.Add(a, v(u(c))+32)) = bt
	Fn25222(m, l0, 1, 1052, ai, c+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
m:
	*I(p.Add(a, u(l3))) = d
	s = f
c:
	m.G0 = c + 288
	return s
d:
	s = 1
	goto c
a:
	return 0
e:
	if r == 0 {
		s = f
		goto c
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 111, 1))))
	if by&8 == 0 {
		goto o
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 76, 4)))
	if l2 != aj {
		goto w
	}
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 920, 8)))
	bH = *J(p.Add(a, v(u(F))+912))
	bI = j(*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 468, 4))))
	if j(v(bG|(bH^-1))>>(uint(bI)%64))&1 == 0 {
		goto o
	}
w:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	*I(p.Add(a, v(u(c))+16)) = bz
	Fn52178(m, 3594, 0, c+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
i:
	d = 0
	goto b
r:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aE)
	goto s
t:
	if e == 0 {
		goto x
	}
	if l != h {
		n = e
		q = h
		goto f
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 80, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i) i)(m, Z, y, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		n = e
		q = h
		goto f
	}
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 184, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = m.G1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+384)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4324, 4)))
	*I(p.Add(a, v(u(c))+48)) = a9
	*I(p.Add(a, v(u(c))+52)) = bd
	aa = 0
	Fn52178(m, 1052, aa, c+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = aa
	goto b
x:
	ab = 0
	ac = *I(p.Add(a, u(g)))
	if ac != 0 {
		g = ac
		e = ab
		goto k
	}
	d = ab
	goto b
l:
	if d == 0 {
		r = A
		goto e
	}
	goto m
y:
	ai = 433701
	goto v
n:
	ah = z + 4
	if ah != 0 {
		D = af + D
		z = ah
		goto u
	}
	goto y
o:
	bB = *I(p.Add(a, v(u(l2))+364))
	bC = *I(p.Add(a, v(u(c))+72))
	ak = bB + bC<<2
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if bD != 0 {
		goto z
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, v(u(c))+4)) = 63620
	*I(p.Add(a, u(c))) = bE
	Fn52178(m, 1247, 0, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
z:
	*I(p.Add(a, u(l3))) = ak
	s = f
	goto c
}
func Fn15176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, O, P, Q, d, R, T, U, V, W, f, X, Y, Z i
	var aa, ab, n, ac, o, ad, ae, q, r, af, ag, s, ah, ai, aj, ak i
	var al, am, g, an, ao, ap, aq, ar, as, at, au, av, e, aw, t, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, w, x, y, z, A i
	var aZ, h, l, a0, a1, a2, a3, C, D, E, F, G, H, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, K i
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE j
	_, _ = aE, bp
	L = m.G0
	c = L - 128
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn15509(m, c+88, N, O, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	Fn15124(m, c+24, T, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	W = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 0
	*J(p.Add(a, v(u(c))+76)) = 0
	f = W
h:
	if f == V {
		goto i
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	if X < 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = Y
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = bs
k:
	n = 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	if ac != n {
		h = 4
		l = n
		goto b
	}
	bt = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+24)) = bt
	bu = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+32)) = bu
	o = 1
	ad = Fn15177(m, l2, c+8, c+24, o, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	q = 1
	if ad != 0 {
		h = q
		l = q
		goto b
	}
	bv = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+24)) = bv
	bw = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+32)) = bw
	r = 0
	af = Fn15177(m, l2, c+8, c+24, r, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	s = 1
	if af != 0 {
		h = s
		l = s
		goto b
	}
	Fn15182(m, c+76, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	h = 0
	l = 0
b:
	a0 = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < a0 {
		goto l
	}
	a1 = *I(p.Add(a, v(u(c))+8))
	a2 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
l:
	switch h {
	case 0, 4:
		goto m
	default:
		C = l
	}
n:
	*I(p.Add(a, v(u(c))+24)) = c + 76
	D = c + 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		goto o
	}
	Fn14958(m, E, F)
	a = m.M
	G = *I(p.Add(a, u(D)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, H, a4-H)
	a = m.M
o:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < a5 {
		goto p
	}
	a6 = *I(p.Add(a, v(u(d))+24))
	a7 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
p:
	a8 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < a8 {
		goto q
	}
	a9 = *I(p.Add(a, v(u(d))+12))
	ba = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
q:
	bb = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bb {
		goto r
	}
	bc = *I(p.Add(a, u(d)))
	bd = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
r:
	K = C
s:
	m.G0 = c + 128
	return K
d:
	bo = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	if bo == 0 {
		goto t
	}
	m.ExcPending = 1
f:
	return 0
e:
	be = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bf {
		goto u
	}
	bg = *I(p.Add(a, v(u(d))+24))
	bh = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
u:
	bi = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bi {
		goto v
	}
	bj = *I(p.Add(a, v(u(d))+12))
	bk = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
v:
	bl = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bl {
		goto w
	}
	bm = *I(p.Add(a, u(d)))
	bn = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto d
a:
	aY = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = c + 76
	w = c + 124
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		goto x
	}
	Fn14958(m, x, y)
	a = m.M
	z = *I(p.Add(a, u(w)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, A, aZ-A)
	a = m.M
x:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto e
i:
	am = *I(p.Add(a, v(u(c))+76))
	g = am
y:
	an = *I(p.Add(a, v(u(c))+80))
	if g == an {
		C = 0
		goto n
	}
	ao = 0
	ap = *I(p.Add(a, k[21]))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if aq < ao {
		goto z
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ar
	by = *J(p.Add(a, u(g)))
	*J(p.Add(a, v(u(c))+8)) = by
A:
	av = 0
	*B(p.Add(a, v(u(c))+20)) = b(av)
	e = Fn15512(m, c+24, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	bz = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = bz
	t = c + 16
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = ax
	*I(p.Add(a, u(t))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	ay = i(*B(p.Add(a, v(u(c))+20)))
	*B(p.Add(a, v(u(c))+72)) = b(ay)
	Fn15180(m, ap, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto B
	}
	aJ = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < aJ {
		goto C
	}
	aK = *I(p.Add(a, v(u(c))+60))
	aL = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
C:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < aM {
		goto D
	}
	aN = *I(p.Add(a, v(u(e))+24))
	aO = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
D:
	aP = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < aP {
		goto E
	}
	aQ = *I(p.Add(a, v(u(e))+12))
	aR = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
E:
	aS = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aS {
		goto F
	}
	aT = *I(p.Add(a, u(e)))
	aU = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
F:
	aV = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aV {
		goto G
	}
	aW = *I(p.Add(a, v(u(c))+8))
	aX = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
G:
	g = g + 12
	goto y
j:
	Z = *I(p.Add(a, v(u(f))+44))
	aa = *I(p.Add(a, v(u(f))+48))
	Fn7948(m, c+8, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
c:
	ai = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aj {
		goto H
	}
	ak = *I(p.Add(a, v(u(c))+8))
	al = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ak, al&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
z:
	as = *I(p.Add(a, u(g)))
	at = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, c+8, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto A
g:
	aF = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aG {
		goto I
	}
	aH = *I(p.Add(a, v(u(c))+8))
	aI = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
B:
	aA = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < aB {
		goto J
	}
	aC = *I(p.Add(a, v(u(e))+36))
	aD = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
J:
	aE = Fn15513(m, e)
	a = m.M
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto g
m:
	a3 = *I(p.Add(a, u(f)))
	f = a3
	goto h
t:
	m.G0 = c
	bp = Fn9042(m, i(bE))
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto f
	}
	K = 1
	goto s
}
func Fn16424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, f, g, O, P, Q, R, S, T, U, V, W, aP, aQ, h, aR i
	var aS, X, x, E, F, G, H, J, j, k, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, aT, aU, l, d, y, ah, aV, ai, aj, n, ak, al, am i
	var an, ao, ap, aq, ar, as, aW, aX, o, at, au, av, q, K, aw, r i
	var s, L, z, b, e, t, w, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aY, aZ, c, aG, a0, N, aH, aI, aJ, aK, aL, A, a1, aM, aN, C i
	var a2, aO i
	switch l3 {
	case 0, 1:
		goto a
	case 2:
		goto f
	default:
	}
	if 128 < l3 {
		goto g
	}
	if l0 == l1 {
		goto a
	}
	X = l0 + 4
	if X == l1 {
		goto a
	}
	E = X
	G = l0
	J = 0
	x = E
	F = G
	H = J
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	k = *I(p.Add(a, u(F)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if Y == Z {
		goto i
	}
	l = base.B2i32(u(Y) < u(Z))
b:
	if l == 0 {
		goto j
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = H
k:
	ah = l0 + y
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+4)), 0, 4))) = aV
	if y != 0 {
		goto l
	}
	at = l0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = d
j:
	au = 4
	av = x + au
	if av != l1 {
		E = av
		G = x
		J = H + au
		x = E
		F = G
		H = J
		goto h
	}
a:
	return
f:
	D = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if O == P {
		goto n
	}
	h = base.B2i32(u(O) < u(P))
c:
	if h == 0 {
		goto a
	}
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(D)))
	*I(p.Add(a, u(l0))) = aS
	*I(p.Add(a, u(D))) = aR
	return
n:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if Q != R {
		h = base.B2i32(u(Q) < u(R))
		goto c
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if S != T {
		h = base.B2i32(u(S) < u(T))
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if U != V {
		h = base.B2i32(u(U) < u(V))
		goto c
	}
	W = 4
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aQ = Fn9463(m, f+W, g+W, aP+-4)
	a = m.M
	h = i(u(aQ) >> 31)
	goto c
g:
	q = i(u(l3) >> 1)
	K = l3 - q
	aw = q << 2
	r = l0 + aw
	if l5 < l3 {
		goto o
	}
	Fn16452(m, l0, r, l2, q, l4)
	a = m.M
	s = l4 + aw
	Fn16452(m, r, l1, l2, K, s)
	a = m.M
	L = l4 + l3<<2
	z = l0
	b = l4
	e = s
p:
	if e == L {
		goto q
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ax == ay {
		goto r
	}
	c = base.B2i32(u(ax) < u(ay))
d:
	if c != 0 {
		goto s
	}
	aG = b
t:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = a0
	if c != 0 {
		goto u
	}
	N = 0
v:
	aH = e + N
	aI = 4
	aJ = z + aI
	if c != 0 {
		goto w
	}
	aK = aI
x:
	aL = b + aK
	if aL == s {
		goto y
	}
	z = aJ
	b = aL
	e = aH
	goto p
i:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	if aa != ab {
		l = base.B2i32(u(aa) < u(ab))
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	if ac != ad {
		l = base.B2i32(u(ac) < u(ad))
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	if ae != af {
		l = base.B2i32(u(ae) < u(af))
		goto b
	}
	ag = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aU = Fn9463(m, j+ag, k+ag, aT+-4)
	a = m.M
	l = i(u(aU) >> 31)
	goto b
z:
	at = aj + 4
	goto m
l:
	ai = y + -4
	aj = ai + l0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ak == al {
		goto A
	}
	o = base.B2i32(u(ak) < u(al))
e:
	if o != 0 {
		y = ai
		goto k
	}
	goto z
A:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if am != an {
		o = base.B2i32(u(am) < u(an))
		goto e
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if ao != ap {
		o = base.B2i32(u(ao) < u(ap))
		goto e
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	if aq != ar {
		o = base.B2i32(u(aq) < u(ar))
		goto e
	}
	as = 4
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aX = Fn9463(m, d+as, n+as, aW+-4)
	a = m.M
	o = i(u(aX) >> 31)
	goto e
y:
	if aH == L {
		goto a
	}
	aN = e + N
	C = 0
B:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aN+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+C)), 0, 4))) = a2
	aO = C + 4
	if aN+aO != L {
		C = aO
		goto B
	}
	goto a
o:
	Fn16424(m, l0, r, l2, q, l4, l5)
	a = m.M
	Fn16424(m, r, l1, l2, K, l4, l5)
	a = m.M
	Fn16453(m, l0, r, l1, l2, q, K, l4, l5)
	a = m.M
	return
q:
	if b == s {
		goto a
	}
	A = 0
C:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+A)), 0, 4))) = a1
	aM = A + 4
	if b+aM != s {
		A = aM
		goto C
	}
	goto a
r:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	if az != aA {
		c = base.B2i32(u(az) < u(aA))
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if aB != aC {
		c = base.B2i32(u(aB) < u(aC))
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))))
	if aD != aE {
		c = base.B2i32(u(aD) < u(aE))
		goto d
	}
	aF = 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aZ = Fn9463(m, t+aF, w+aF, aY+-4)
	a = m.M
	c = i(u(aZ) >> 31)
	goto d
s:
	aG = e
	goto t
u:
	N = 4
	goto v
w:
	aK = 0
	goto x
}
func Fn16452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, h, j, J, K, L, N, O, P, Q, R, S, aL, aM, k, aN i
	var aO, aP, aQ, aR, T, d, e, D, U, l, n, V, W, X, Y, Z i
	var aa, ab, ac, ad, aS, aT, o, aU, E, q, F, ae, r, af, ag, ah i
	var ai, aj, ak, al, am, an, aV, aW, s, aX, ao, G, aY, aZ, ap, aq i
	var x, ar, f, as, b, y, g, t, w, at, au, av, aw, ax, ay, az i
	var aA, aB, a0, a1, c, aC, a2, H, aD, aE, aF, aG, aH, aI, z, a3 i
	var aJ, A, a4, aK, a5 i
	switch l3 {
	case 0:
		goto a
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if 8 < l3 {
		goto i
	}
	if l0 == l1 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aR
	T = l0 + 4
	if T == l1 {
		goto a
	}
	d = l4
	e = T
	D = 0
j:
	U = d + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if V == W {
		goto k
	}
	o = base.B2i32(u(V) < u(W))
b:
	if o == 0 {
		goto l
	}
	aU = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = aU
	if d == l4 {
		G = l4
		goto f
	}
	E = D
m:
	q = *I(p.Add(a, u(e)))
	F = l4 + E
	ae = F + -4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if af == ag {
		goto n
	}
	s = base.B2i32(u(af) < u(ag))
c:
	if s == 0 {
		G = F
		goto f
	}
	aX = *I(p.Add(a, u(ae)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = aX
	ao = E + -4
	if ao != 0 {
		E = ao
		goto m
	}
	G = l4
f:
	aY = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = aY
o:
	ap = 4
	aq = e + ap
	if aq != l1 {
		d = U
		e = aq
		D = D + ap
		goto j
	}
a:
	return
g:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = a5
	goto a
h:
	C = l1 + -4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if J == K {
		goto p
	}
	k = base.B2i32(u(J) < u(K))
d:
	if k != 0 {
		aN = *I(p.Add(a, u(C)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aN
		aO = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = aO
		return
	}
	aP = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aP
	aQ = *I(p.Add(a, u(C)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = aQ
	return
p:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if L != N {
		k = base.B2i32(u(L) < u(N))
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	if O != P {
		k = base.B2i32(u(O) < u(P))
		goto d
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	if Q != R {
		k = base.B2i32(u(Q) < u(R))
		goto d
	}
	S = 4
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aM = Fn9463(m, h+S, j+S, aL+-4)
	a = m.M
	k = i(u(aM) >> 31)
	goto d
i:
	x = i(u(l3) >> 1)
	ar = x << 2
	f = l0 + ar
	Fn16424(m, l0, f, l2, x, l4, x)
	a = m.M
	as = l3 - x
	Fn16424(m, f, l1, l2, as, l4+ar, as)
	a = m.M
	b = l0
	y = l4
	g = f
q:
	if g == l1 {
		goto r
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if at == au {
		goto s
	}
	c = base.B2i32(u(at) < u(au))
e:
	if c != 0 {
		goto t
	}
	aC = b
u:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = a2
	if c != 0 {
		goto v
	}
	H = 0
w:
	aD = g + H
	aE = 4
	aF = y + aE
	if c != 0 {
		goto x
	}
	aG = aE
y:
	aH = b + aG
	if aH != f {
		b = aH
		y = aF
		g = aD
		goto q
	}
	if aD == l1 {
		goto a
	}
	aI = g + H
	z = 0
z:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aI+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+z)), 0, 4))) = a3
	aJ = z + 4
	if aI+aJ != l1 {
		z = aJ
		goto z
	}
	goto a
l:
	aZ = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aZ
	goto o
k:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if X != Y {
		o = base.B2i32(u(X) < u(Y))
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if Z != aa {
		o = base.B2i32(u(Z) < u(aa))
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	if ab != ac {
		o = base.B2i32(u(ab) < u(ac))
		goto b
	}
	ad = 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aT = Fn9463(m, l+ad, n+ad, aS+-4)
	a = m.M
	o = i(u(aT) >> 31)
	goto b
n:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	if ah != ai {
		s = base.B2i32(u(ah) < u(ai))
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	if aj != ak {
		s = base.B2i32(u(aj) < u(ak))
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
	if al != am {
		s = base.B2i32(u(al) < u(am))
		goto c
	}
	an = 4
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aW = Fn9463(m, q+an, r+an, aV+-4)
	a = m.M
	s = i(u(aW) >> 31)
	goto c
r:
	if b == f {
		goto a
	}
	A = 0
A:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+A)), 0, 4))) = a4
	aK = A + 4
	if b+aK != f {
		A = aK
		goto A
	}
	goto a
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	if av != aw {
		c = base.B2i32(u(av) < u(aw))
		goto e
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	if ax != ay {
		c = base.B2i32(u(ax) < u(ay))
		goto e
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))))
	if az != aA {
		c = base.B2i32(u(az) < u(aA))
		goto e
	}
	aB = 4
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a1 = Fn9463(m, t+aB, w+aB, a0+-4)
	a = m.M
	c = i(u(a1) >> 31)
	goto e
t:
	aC = g
	goto u
v:
	H = 4
	goto w
x:
	aG = 0
	goto y
}
func Fn18844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, c, E, am, an, k, ao, s, F, l, G, H, n, K, t, ap i
	var w, aq, b, ar, as, at, f, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, L, aF, aG, aH, aI, aJ, N, O, P, x, Q, g, aK, aL i
	var aM, aN, aO, aP, R, aQ, e, aR, aS, aT, aU, aV, aW, y, aX, aY i
	var aZ, a0, a1, a2, o, a3, T, a4, a5, a6, U, V, W, a7, a8, a9 i
	var z, ba, X, Y, bb, Z, q, aa, r, A, B, C, ab, bc, ac, bd i
	var ad, be, bf, bg, bh, h i
	var bi, ae, bj, bk, bl j
	var af, bm, bn, ag, ah, ai, bo, bp, aj, ak d
	al = m.G0
	c = al - 16
	m.G0 = c
	E = 1
	am = Fn18721(m, l0, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		h = E
		goto c
	}
	k = Fn9646(m, c, 113420)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = l1 + 12
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if F == 0 {
		goto d
	}
	l = F
	G = s
g:
	H = Fn28863(m, l, l+16, k)
	a = m.M
	if H != 0 {
		goto h
	}
	n = l
i:
	if H != 0 {
		goto j
	}
	K = 0
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l+K)), 0, 4)))
	if t != 0 {
		l = t
		G = n
		goto g
	}
	if n == s {
		goto d
	}
	ap = Fn28863(m, t, k, n+16)
	a = m.M
	if ap == 0 {
		w = n
		goto l
	}
d:
	w = s
l:
	if w != l1+12 {
		goto m
	}
	b = 0
n:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, u(k)))
	at = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
o:
	if b != 0 {
		goto p
	}
	f = Fn9646(m, c, 113420)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn18711(m, l2, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto q
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bf {
		goto b
	}
	bg = *I(p.Add(a, u(f)))
	bh = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
b:
	h = 1
c:
	m.G0 = c + 16
	return h
a:
	return 0
h:
	n = G
	goto i
j:
	K = 4
	goto k
m:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	b = aq
	goto n
p:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 7 {
		goto r
	}
	Fn18714(m, l2, b, 16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
q:
	aw = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto s
	}
	ay = *I(p.Add(a, u(f)))
	az = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
r:
	L = l0 + 72
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aG = *I(p.Add(a, v(u(b))+8))
	aH = Fn18834(m, L, (aF-aG)>>2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		h = E
		goto c
	}
	aJ = *I(p.Add(a, v(u(b))+12))
	N = *I(p.Add(a, v(u(b))+8))
	if aJ == N {
		goto e
	}
	O = 0
	P = N
	x = O
	Q = O
t:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(P+x)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 7 {
		goto u
	}
	Fn18714(m, l2, g, 16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	aa = q << 4
	r = *I(p.Add(a, v(u(l0))+76))
	if q == 0 {
		ab = r
		goto v
	}
	A = r
	B = aa + -16
w:
	if B == 0 {
		goto f
	}
	C = A + 16
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if v(bk) <= v(bl) {
		A = C
		B = B + -16
		goto w
	}
	ab = C
v:
	if ab == r+aa {
		goto f
	}
	Fn18714(m, l2, b, 29)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
u:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	R = *I(p.Add(a, v(u(g))+8))
	if aP-R == 8 {
		goto x
	}
	Fn18714(m, l2, g, 17)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
x:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 4 {
		goto y
	}
	Fn18714(m, l2, e, 16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
y:
	aW = *I(p.Add(a, v(u(g))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aX = Fn18724(m, l0, y, c, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(af, d(0)) != 0 {
		goto z
	}
	if base.F64_gt(af, d(1)) == 0 {
		goto A
	}
z:
	Fn18714(m, l2, e, 25)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
A:
	a0 = Fn18692(m, l2, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto B
	}
	Fn18714(m, l2, y, 28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
B:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o != 0 {
		goto C
	}
	bm = *D(p.Add(a, v(u(e))+8))
	ah = bm
D:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if o != a6 {
		z = o
		goto E
	}
	U = o << 1
	V = 20
	if u(V) < u(U) {
		goto F
	}
	W = V
G:
	a7 = Fn18834(m, L, W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto H
	}
	a9 = *I(p.Add(a, v(u(l0))+80))
	z = a9
E:
	*I(p.Add(a, v(u(l0))+80)) = z + 1
	ba = *I(p.Add(a, v(u(l0))+76))
	X = ba + z<<4
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ah
	*J(p.Add(a, u(X))) = ae
H:
	Y = Q + 1
	bb = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, v(u(b))+8))
	if u(Y) < u((bb-Z)>>2) {
		P = Z
		x = x + 4
		Q = Y
		goto t
	}
	goto e
C:
	a3 = *I(p.Add(a, v(u(l0))+76))
	T = a3 + o<<4
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(T+-16)), 0, 8)))
	if v(bj) < v(ae) {
		goto I
	}
	Fn18714(m, l2, y, 29)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
I:
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(T+-8)), 0, 8)))
	ag = *D(p.Add(a, v(u(e))+8))
	if base.F64_gt(bn, ag) == 0 {
		ah = ag
		goto D
	}
	Fn18714(m, l2, e, 32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
F:
	W = U
	goto G
f:
	if q != 0 {
		goto J
	}
	ac = 0
	ai = *D(p.Add(a, v(u(l0))+16))
	if base.F64_eq(ai, d(1)) != 0 {
		h = ac
		goto c
	}
	if base.F64_eq(ai, d(0)) != 0 {
		h = ac
		goto c
	}
	Fn18709(m, l2, 33)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
J:
	ad = 1
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(r+q<<4+-8)), 0, 8)))
	bp = *D(p.Add(a, v(u(l0))+16))
	aj = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bo, bp))), d(-1))
	ak = d(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != ad {
		h = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = ad
	goto c
}
func Fn18858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, c, E, am, an, k, ao, s, F, l, G, H, n, K, t, ap i
	var w, aq, b, ar, as, at, f, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, L, aF, aG, aH, aI, aJ, N, O, P, x, Q, g, aK, aL i
	var aM, aN, aO, aP, R, aQ, e, aR, aS, aT, aU, aV, aW, y, aX, aY i
	var aZ, a0, a1, a2, o, a3, T, a4, a5, a6, U, V, W, a7, a8, a9 i
	var z, ba, X, Y, bb, Z, q, aa, r, A, B, C, ab, bc, ac, bd i
	var ad, be, bf, bg, bh, h i
	var bi, ae, bj, bk, bl j
	var af, bm, bn, ag, ah, ai, bo, bp, aj, ak d
	al = m.G0
	c = al - 16
	m.G0 = c
	E = 1
	am = Fn18721(m, l0, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		h = E
		goto c
	}
	k = Fn9646(m, c, 113420)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = l1 + 12
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if F == 0 {
		goto d
	}
	l = F
	G = s
g:
	H = Fn28863(m, l, l+16, k)
	a = m.M
	if H != 0 {
		goto h
	}
	n = l
i:
	if H != 0 {
		goto j
	}
	K = 0
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l+K)), 0, 4)))
	if t != 0 {
		l = t
		G = n
		goto g
	}
	if n == s {
		goto d
	}
	ap = Fn28863(m, t, k, n+16)
	a = m.M
	if ap == 0 {
		w = n
		goto l
	}
d:
	w = s
l:
	if w != l1+12 {
		goto m
	}
	b = 0
n:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, u(k)))
	at = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
o:
	if b != 0 {
		goto p
	}
	f = Fn9646(m, c, 113420)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn18711(m, l2, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto q
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bf {
		goto b
	}
	bg = *I(p.Add(a, u(f)))
	bh = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
b:
	h = 1
c:
	m.G0 = c + 16
	return h
a:
	return 0
h:
	n = G
	goto i
j:
	K = 4
	goto k
m:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	b = aq
	goto n
p:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 7 {
		goto r
	}
	Fn18714(m, l2, b, 16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
q:
	aw = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto s
	}
	ay = *I(p.Add(a, u(f)))
	az = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
r:
	L = l0 + 72
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aG = *I(p.Add(a, v(u(b))+8))
	aH = Fn18848(m, L, (aF-aG)>>2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		h = E
		goto c
	}
	aJ = *I(p.Add(a, v(u(b))+12))
	N = *I(p.Add(a, v(u(b))+8))
	if aJ == N {
		goto e
	}
	O = 0
	P = N
	x = O
	Q = O
t:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(P+x)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 7 {
		goto u
	}
	Fn18714(m, l2, g, 16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	aa = q << 4
	r = *I(p.Add(a, v(u(l0))+76))
	if q == 0 {
		ab = r
		goto v
	}
	A = r
	B = aa + -16
w:
	if B == 0 {
		goto f
	}
	C = A + 16
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if bk <= bl {
		A = C
		B = B + -16
		goto w
	}
	ab = C
v:
	if ab == r+aa {
		goto f
	}
	Fn18714(m, l2, b, 29)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
u:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	R = *I(p.Add(a, v(u(g))+8))
	if aP-R == 8 {
		goto x
	}
	Fn18714(m, l2, g, 17)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
x:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 4 {
		goto y
	}
	Fn18714(m, l2, e, 16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
y:
	aW = *I(p.Add(a, v(u(g))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aX = Fn18725(m, l0, y, c, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(af, d(0)) != 0 {
		goto z
	}
	if base.F64_gt(af, d(1)) == 0 {
		goto A
	}
z:
	Fn18714(m, l2, e, 25)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
A:
	a0 = Fn18691(m, l2, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto B
	}
	Fn18714(m, l2, y, 28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
B:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o != 0 {
		goto C
	}
	bm = *D(p.Add(a, v(u(e))+8))
	ah = bm
D:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if o != a6 {
		z = o
		goto E
	}
	U = o << 1
	V = 20
	if u(V) < u(U) {
		goto F
	}
	W = V
G:
	a7 = Fn18848(m, L, W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto H
	}
	a9 = *I(p.Add(a, v(u(l0))+80))
	z = a9
E:
	*I(p.Add(a, v(u(l0))+80)) = z + 1
	ba = *I(p.Add(a, v(u(l0))+76))
	X = ba + z<<4
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ah
	*J(p.Add(a, u(X))) = ae
H:
	Y = Q + 1
	bb = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, v(u(b))+8))
	if u(Y) < u((bb-Z)>>2) {
		P = Z
		x = x + 4
		Q = Y
		goto t
	}
	goto e
C:
	a3 = *I(p.Add(a, v(u(l0))+76))
	T = a3 + o<<4
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(T+-16)), 0, 8)))
	if bj < ae {
		goto I
	}
	Fn18714(m, l2, y, 29)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
I:
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(T+-8)), 0, 8)))
	ag = *D(p.Add(a, v(u(e))+8))
	if base.F64_gt(bn, ag) == 0 {
		ah = ag
		goto D
	}
	Fn18714(m, l2, e, 32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
F:
	W = U
	goto G
f:
	if q != 0 {
		goto J
	}
	ac = 0
	ai = *D(p.Add(a, v(u(l0))+16))
	if base.F64_eq(ai, d(1)) != 0 {
		h = ac
		goto c
	}
	if base.F64_eq(ai, d(0)) != 0 {
		h = ac
		goto c
	}
	Fn18709(m, l2, 33)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
J:
	ad = 1
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(r+q<<4+-8)), 0, 8)))
	bp = *D(p.Add(a, v(u(l0))+16))
	aj = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bo, bp))), d(-1))
	ak = d(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != ad {
		h = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = ad
	goto c
}
func Fn18994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, c, an, a9, ba, ao, b, ap, n, aq, B, ar, C, E, bb, F i
	var bc, bd, e, be, o, as, G, at, H, K, bf, L, N, q, O, bg i
	var P, au, Q, av, R, S, bh, T, aw, bi, f, r, ax, U, V, ay i
	var W, X, bj, g, az, bk, bl, aA, aB, bm, bn, aC, bo, Y, aD, Z i
	var aE, aa, ab, bp, ac, h i
	var bq, aF, aG, br, s, t, w, aH, x, aI, aJ, aK d
	var aL, bs, ad, bt, aM, aN, aO, bu, aP, ae, aQ, aR, aS, bv, aT, af j
	var ag, y, k, ah, aU, aV, l, ai, z, A, aW, aX, aj, aY, aZ, a0 j
	var ak, a1, al, bw, a2, a3, a4, am, a5, a6, a7 j
	_, _ = be, bk
	a8 = m.G0
	c = a8 - 176
	m.G0 = c
	an = 1
	if l2 == 0 {
		h = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a9 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
h:
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = bq
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = ba
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	b = l1 + 80
	if ao == b {
		goto i
	}
	ap = l0 + 72
	n = ao
	aL = 0
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aq == 0 {
		goto k
	}
	B = aq
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ar != 0 {
		B = ar
		goto l
	}
	F = B
m:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	ad = bs + aL
	if F != b {
		n = F
		aL = ad
		goto j
	}
	if base.B2i32(ad == 0) == 0 {
		goto n
	}
i:
	bt = *J(p.Add(a, v(u(l1))+24))
	if bt == 0 {
		goto o
	}
	aF = d(1)
p:
	*D(p.Add(a, v(u(l0))+16)) = aF
	h = 0
a:
	m.G0 = c + 176
	return h
n:
	aM = *J(p.Add(a, v(u(l1))+24))
	aG = base.F64_convert_i64_u(aM + ad)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(aM), aG)
	bc = Fn18992(m, ap, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	if bc != 0 {
		h = an
		goto a
	}
	aN = 0
	e = *I(p.Add(a, v(u(l1))+76))
	be = base.B2i32(e == b)
	if e == b {
		ae = aN
		goto q
	}
	aO = aN
	o = e
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if as == 0 {
		goto s
	}
	G = as
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if at != 0 {
		G = at
		goto t
	}
	L = G
u:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8)))
	aP = bu + aO
	if L != b {
		aO = aP
		o = L
		goto r
	}
	ae = aP
q:
	if l2 == 1 {
		z = ae
		goto b
	}
	aQ = 1
	aR = ae << (uint(aQ) % 64)
	aS = base.I64_extend_i32_u(l2 + -1)
	bv = base.I64_div_u_s(aR, aS)
	aT = bv + aQ
	if v(aR) < v(aS) {
		z = aT
		goto b
	}
	af = aT
	N = 0
	ag = 0
v:
	y = j(v(af+ag) >> 1)
	if e == b {
		goto e
	}
	k = 0
	q = e
	O = 1
w:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 8)))
	if base.B2i32(k == 0) == 0 {
		goto x
	}
	aV = 0
	P = O
y:
	if u(P) <= u(l2) {
		goto z
	}
	l = af
	ai = y
A:
	if v(l) <= v(ai+1) {
		z = l
		goto b
	}
	if u(N) < 9 {
		af = l
		N = N + 1
		ag = ai
		goto v
	}
	z = l
b:
	aw = 0
	if e == b {
		h = aw
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	A = 0
	f = e
	aW = A
	aX = A
	r = e + 16
	ax = bi
	aj = A
	aY = A
B:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if U == 0 {
		goto C
	}
	V = U
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ay != 0 {
		V = ay
		goto D
	}
	g = V
E:
	az = ax + -1
	aZ = 1
	a0 = aj + aZ
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	a1 = ak + aX
	al = aW + base.I64_extend_i32_u(base.B2i32(ak == aZ))
	bk = base.B2i32(g == b)
	if g == b {
		goto c
	}
	bl = *I(p.Add(a, v(u(l0))+80))
	if u(az) <= u(l2+(bl^-1)) {
		goto c
	}
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	a2 = ak + aY
	if v(z) < v(bw+a2) {
		goto c
	}
	a5 = al
	Y = U
	aD = r
	a6 = a0
	a7 = a2
F:
	if Y == 0 {
		goto G
	}
	Z = Y
H:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aE != 0 {
		Z = aE
		goto H
	}
	ac = Z
I:
	if ac != b {
		f = ac
		aW = a5
		aX = a1
		r = aD
		ax = az
		aj = a6
		aY = a7
		goto B
	}
	h = aw
	goto a
k:
	C = n
J:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if C != bb {
		C = E
		goto J
	}
	F = E
	goto m
o:
	aF = d(0)
	goto p
d:
	return 0
s:
	H = o
K:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != bf {
		H = K
		goto K
	}
	L = K
	goto u
e:
	l = y
	ai = ag
	goto A
x:
	bg = base.B2i32(v(y) < v(ah+k))
	if v(y) < v(ah+k) {
		goto L
	}
	aU = k
M:
	aV = aU
	P = O + bg
	goto y
L:
	aU = 0
	goto M
z:
	au = *I(p.Add(a, v(u(q))+4))
	if au == 0 {
		goto N
	}
	Q = au
O:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if av != 0 {
		Q = av
		goto O
	}
	T = Q
P:
	if T != b {
		k = aV + ah
		q = T
		O = P
		goto w
	}
	goto e
N:
	R = q
Q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != bh {
		R = S
		goto Q
	}
	T = S
	goto P
R:
	h = 1
	goto a
C:
	W = f
S:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if W != bj {
		W = X
		goto S
	}
	g = X
	goto E
c:
	if base.B2i32(aj == 0) == 0 {
		goto T
	}
	a4 = 1
U:
	base.MemoryCopy(m, c, r, i(40))
	base.MemoryCopy(m, c+136, f+16, i(40))
	aB = 40
	base.MemoryCopy(m, c+aB, c, aB)
	base.MemoryCopy(m, c+80, c+136, i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = a4
	*D(p.Add(a, v(u(c))+120)) = base.F64_div(base.F64_convert_i64_u(a1), aG)
	bm = Fn18993(m, ap, c+40)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	if bm != 0 {
		goto R
	}
	if g == b {
		goto V
	}
	aC = g + 16
W:
	bo = *I(p.Add(a, v(u(f))+4))
	am = 0
	a5 = am
	Y = bo
	aD = aC
	a6 = am
	a7 = am
	goto F
T:
	br = *D(p.Add(a, v(u(l1))+8))
	s = base.F64_mul(base.F64_sqrt(base.F64_div(d(1), br)), base.F64_convert_i64_u(al))
	a3 = base.I64_reinterpret_f64(s)
	aA = base.I32_wrap_i64(j(v(a3)>>52)) & 2047
	if 1074 < u(aA) {
		aJ = s
		goto f
	}
	if 1021 < u(aA) {
		goto X
	}
	aK = base.F64_mul(s, d(0))
Y:
	a4 = a0 - al + base.I64_trunc_sat_f64_u(aK)
	goto U
f:
	aK = aJ
	goto Y
X:
	t = base.F64_abs(s)
	w = base.F64_sub(base.F64_add(base.F64_add(t, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), t)
	if base.F64_gt(w, d(0.5)) == 0 {
		goto Z
	}
	x = base.F64_add(base.F64_add(t, w), d(-1))
g:
	if a3 < 0 {
		goto aa
	}
	aI = x
ab:
	aJ = aI
	goto f
Z:
	aH = base.F64_add(t, w)
	if base.F64_le(w, d(-0.5)) == 0 {
		x = aH
		goto g
	}
	x = base.F64_add(aH, d(1))
	goto g
aa:
	aI = base.F64_neg(x)
	goto ab
V:
	aC = r
	goto W
G:
	aa = f
ac:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aa != bp {
		aa = ab
		goto ac
	}
	ac = ab
	goto I
}
func Fn19086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, F, ad, ae, af, g, h, ag, G, ah, ai, aj, s, ak, t i
	var al, am, w, H, e, an, ao, K, L, N, ap, aq, x, ar, as, at i
	var au, av, y, d, l, O, P, aw, ax, z, ay, az, aA, aB, Q, R i
	var aC, A, aD, aE, T, aF, aG, aH, V, aI, aJ, aK, C, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, q, aW, aX, aY, r, aZ, a0, a1 i
	var n, a2, a3, W, D, a4, f, a5, a6, a7, a8, a9, X, ba, bb, bc i
	var bd, be, bf, bg, bh, Y, bi, bj, bk, bl, bm, bn, bo, bp, Z, bq i
	var br, bs, bt, aa, E, bu, o, ab i
	var bv, bw, bx, by, bz j
	_, _, _, _ = au, aU, aX, a0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	F = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 72, 4)))
	if ae == 3 {
		o = F
		goto b
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if af != 0 {
		o = F
		goto b
	}
	ab = l1 + i(k[22])
	g = l1 + 6936
	h = *I(p.Add(a, v(u(l1))+v(k[22])))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))))
	if ag != 1 {
		goto o
	}
	if h != 0 {
		goto p
	}
	G = 1
	*B(p.Add(a, v(u(l0))+161)) = b(G)
	ah = *I(p.Add(a, v(u(l1))+v(k[23])))
	*I(p.Add(a, v(u(l1))+v(k[23]))) = ah + G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	H = g
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	y = H
i:
	d = y
	l = l0 + 120
j:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = O
	*J(p.Add(a, u(c))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if P == O {
		goto k
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aw == 0 {
		goto k
	}
	Fn20658(m, c, g, 0, 123816, 128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		q = d
		goto c
	}
k:
	z = *I(p.Add(a, v(u(l0))+128))
	if z != 0 {
		goto r
	}
	Q = 1
s:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 25, 1))))
	if aC != 0 {
		goto t
	}
	A = 0
	aD = Fn27396(m, R, l1, A, A, A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		f = 1
		goto d
	}
t:
	if Q == 0 {
		goto l
	}
	T = *I(p.Add(a, u(l)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 4)))
	if aF == 0 {
		goto l
	}
	aG = Fn27403(m, T, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = 1
	if aG != 0 {
		f = V
		goto d
	}
	aI = *I(p.Add(a, u(l)))
	aJ = Fn27404(m, aI, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		f = V
		goto d
	}
l:
	C = *I(p.Add(a, v(u(l0))+128))
	if C == 0 {
		goto u
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i) i)(m, C, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = aN
d:
	a5 = i(*B(p.Add(a, u(c))))
	if a5&1 == 0 {
		goto v
	}
	a6 = *I(p.Add(a, v(u(c))+4))
	a7 = *I(p.Add(a, v(u(c))+8))
	a8 = i(*B(p.Add(a, v(u(c))+2)))
	a9 = i(*B(p.Add(a, v(u(c))+1)))
	if a9 != 0 {
		goto w
	}
	X = 2
x:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 10214465, 1))))
	Fn20663(m, a6, a7, a8, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto y
	}
v:
	bd = i(*B(p.Add(a, v(u(c))+16)))
	if bd&1 == 0 {
		goto z
	}
	be = *I(p.Add(a, v(u(c))+20))
	bf = *I(p.Add(a, v(u(c))+24))
	bg = i(*B(p.Add(a, v(u(c))+18)))
	bh = i(*B(p.Add(a, v(u(c))+17)))
	if bh != 0 {
		goto A
	}
	Y = 2
B:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 10214465, 1))))
	Fn20663(m, be, bf, bg, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto C
	}
z:
	bl = i(*B(p.Add(a, v(u(c))+32)))
	if bl&1 == 0 {
		goto D
	}
	bm = *I(p.Add(a, v(u(c))+36))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	bo = i(*B(p.Add(a, v(u(c))+34)))
	bp = i(*B(p.Add(a, v(u(c))+33)))
	if bp != 0 {
		goto E
	}
	Z = 2
F:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 10214465, 1))))
	Fn20663(m, bm, bn, bo, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto G
	}
D:
	if d == 0 {
		o = f
		goto b
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = bt + -1
	aa = *I(p.Add(a, u(d)))
	if aa == 0 {
		o = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if E == 0 {
		o = f
		goto b
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(E))+4)) = bu + -1
	o = f
b:
	m.G0 = c + 48
	return o
H:
	*I(p.Add(a, v(u(l1))+v(k[20]))) = aP
	f = aR
	goto d
e:
	a2 = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if n == 0 {
		goto f
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = a3 + -1
	W = *I(p.Add(a, u(n)))
	if W == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if D == 0 {
		goto f
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, v(u(D))+4)) = a4 + -1
f:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
g:
	return 0
h:
	aZ = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn10058(m, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		n = r
		goto e
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	n = r
	goto e
c:
	aW = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn10058(m, c+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		r = q
		goto h
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	r = q
	goto h
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if an != 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	N = h
J:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ap == 0 {
		y = e
		goto i
	}
	Fn20658(m, c+16, g, 1, 262443, 128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto K
	}
	x = l0 + 120
	ar = i(*B(p.Add(a, v(u(c))+16)))
	if ar&1 == 0 {
		d = e
		l = x
		goto j
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	bv = j(*U(p.Add(a, base.MemoryEA(m, v(u(at)), 372, 4))))
	au = Fn20667(m, c+16, 1499119, bv)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		q = e
		goto c
	}
	d = e
	l = x
	goto j
o:
	am = 1
	*B(p.Add(a, v(u(l0))+161)) = b(am)
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	if h != 0 {
		e = w
		goto m
	}
	H = w
	goto q
p:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 224, 1))))
	if ai&8 != 0 {
		t = 0
		goto n
	}
	aj = *I(p.Add(a, v(u(l1))+v(k[23])))
	*I(p.Add(a, v(u(l1))+v(k[23]))) = aj + 1
	s = *I(p.Add(a, u(h)))
	if s == 0 {
		t = g
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(s))+4)) = ak + 1
	t = g
n:
	al = 1
	*B(p.Add(a, v(u(l0))+161)) = b(al)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	e = t
	goto m
I:
	Fn20658(m, c+32, g, 1, 0, 128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto L
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = L
	*J(p.Add(a, v(u(c))+16)) = 0
	if K == L {
		y = e
		goto i
	}
	N = K
	goto J
L:
	n = e
	goto e
K:
	r = e
	goto h
a:
	aT = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = Fn10058(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		q = d
		goto c
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	q = d
	goto c
r:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = base.B2i32(aA != 1)
	goto s
u:
	aP = *I(p.Add(a, v(u(l1))+v(k[20])))
	aQ = *I(p.Add(a, u(l)))
	aR = Fn27413(m, aQ, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto H
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	X = 3
	goto x
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Y = 3
	goto B
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Z = 3
	goto F
}
func Fn22612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, U, V, W, X, Y, A, g, o, q, r, s, t, Z, aa, ab i
	var B, h, C, ac, D, E, ad, ae, F, G, H, d, w, J, e, f i
	var x, j, b, c, af, ag, y, K, ah, z, L, N, O, P, Q, k i
	var ai, R, S, l, aj, T i
	switch l3 {
	case 0, 1:
		goto a
	case 2:
		goto b
	default:
	}
	if 128 < l3 {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	A = l0 + 4
	if A == l1 {
		goto a
	}
	o = A
	r = l0
	t = 0
	g = o
	q = r
	s = t
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aa = *I(p.Add(a, u(q)))
	ab = Fn22622(m, l2, Z, aa)
	a = m.M
	if ab == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = s
f:
	C = l0 + h
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 4))) = ac
	if h != 0 {
		goto g
	}
	F = l0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = B
e:
	G = 4
	H = g + G
	if H != l1 {
		o = H
		r = g
		t = s + G
		g = o
		q = r
		s = t
		goto d
	}
a:
	return
b:
	n = l1 + -4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = Fn22622(m, l2, U, V)
	a = m.M
	if W == 0 {
		goto a
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(n))) = X
	return
c:
	d = i(u(l3) >> 1)
	w = l3 - d
	J = d << 2
	e = l0 + J
	if l5 < l3 {
		goto i
	}
	Fn22623(m, l0, e, l2, d, l4)
	a = m.M
	f = l4 + J
	Fn22623(m, e, l1, l2, w, f)
	a = m.M
	x = l4 + l3<<2
	j = l0
	b = l4
	c = f
j:
	if c == x {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = Fn22622(m, l2, af, ag)
	a = m.M
	if y != 0 {
		goto l
	}
	K = b
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = ah
	if y != 0 {
		goto n
	}
	z = 0
o:
	L = c + z
	N = 4
	O = j + N
	if y != 0 {
		goto p
	}
	P = N
q:
	Q = b + P
	if Q == f {
		goto r
	}
	j = O
	b = Q
	c = L
	goto j
s:
	F = E + 4
	goto h
g:
	D = h + -4
	E = D + l0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ae = Fn22622(m, l2, B, ad)
	a = m.M
	if ae != 0 {
		h = D
		goto f
	}
	goto s
r:
	if L == x {
		goto a
	}
	S = c + z
	l = 0
t:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(S+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+l)), 0, 4))) = aj
	T = l + 4
	if S+T != x {
		l = T
		goto t
	}
	goto a
i:
	Fn22612(m, l0, e, l2, d, l4, l5)
	a = m.M
	Fn22612(m, e, l1, l2, w, l4, l5)
	a = m.M
	Fn22624(m, l0, e, l1, l2, d, w, l4, l5)
	a = m.M
	return
k:
	if b == f {
		goto a
	}
	k = 0
u:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 4))) = ai
	R = k + 4
	if b+R != f {
		k = R
		goto u
	}
	goto a
l:
	K = c
	goto m
n:
	z = 4
	goto o
p:
	P = 0
	goto q
}
func Fn22623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, P, Q, R, S, T, U, V, W, w, c, d, n, x, X, Y i
	var Z, aa, o, ab, q, y, ac, ad, ae, z, r, af, ag, A, B, g i
	var C, e, D, b, h, f, ah, ai, s, E, aj, t, F, G, H, J i
	var K, L, j, ak, N, k, al, O, am i
	switch l3 {
	case 0:
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	if 8 < l3 {
		goto e
	}
	if l0 == l1 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = W
	w = l0 + 4
	if w == l1 {
		goto a
	}
	c = l4
	d = w
	n = 0
f:
	x = c + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Z = Fn22622(m, l2, X, Y)
	a = m.M
	if Z == 0 {
		goto g
	}
	aa = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aa
	if c == l4 {
		r = l4
		goto b
	}
	o = n
h:
	ab = *I(p.Add(a, u(d)))
	q = l4 + o
	y = q + -4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ad = Fn22622(m, l2, ab, ac)
	a = m.M
	if ad == 0 {
		r = q
		goto b
	}
	ae = *I(p.Add(a, u(y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = ae
	z = o + -4
	if z != 0 {
		o = z
		goto h
	}
	r = l4
b:
	af = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = af
i:
	A = 4
	B = d + A
	if B != l1 {
		c = x
		d = B
		n = n + A
		goto f
	}
a:
	return
c:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = am
	goto a
d:
	l = l1 + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = Fn22622(m, l2, P, Q)
	a = m.M
	if R != 0 {
		S = *I(p.Add(a, u(l)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = S
		T = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = T
		return
	}
	U = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = U
	V = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = V
	return
e:
	g = i(u(l3) >> 1)
	C = g << 2
	e = l0 + C
	Fn22612(m, l0, e, l2, g, l4, g)
	a = m.M
	D = l3 - g
	Fn22612(m, e, l1, l2, D, l4+C, D)
	a = m.M
	b = l0
	h = l4
	f = e
j:
	if f == l1 {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = Fn22622(m, l2, ah, ai)
	a = m.M
	if s != 0 {
		goto l
	}
	E = b
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = aj
	if s != 0 {
		goto n
	}
	t = 0
o:
	F = f + t
	G = 4
	H = h + G
	if s != 0 {
		goto p
	}
	J = G
q:
	K = b + J
	if K != e {
		b = K
		h = H
		f = F
		goto j
	}
	if F == l1 {
		goto a
	}
	L = f + t
	j = 0
r:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(L+j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+j)), 0, 4))) = ak
	N = j + 4
	if L+N != l1 {
		j = N
		goto r
	}
	goto a
g:
	ag = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ag
	goto i
k:
	if b == e {
		goto a
	}
	k = 0
s:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4))) = al
	O = k + 4
	if b+O != e {
		k = O
		goto s
	}
	goto a
l:
	E = f
	goto m
n:
	t = 4
	goto o
p:
	J = 0
	goto q
}
func Fn22959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, c, o, n, au, y, z, ad, q, av, d, aw, ax, A, ae, r i
	var ay, af, f, ag, C, az, aA, aB, ah, h, aC, D, E, aD, aE, F i
	var ai, s, aj, G, ak, H, aF, K, L, aG, N, O, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, P, aQ, Q, R, al, t, aR, e, aS, aT, S i
	var am, w, aU, an, g, ao, T, aV, aW, aX, ap, l, aY, U, V, aZ i
	var a0, W, aq, x, ar, X, as, Y, a1, Z, aa, a2, ab, ac, a3, a4 i
	var a5, a6, a7, a8, a9, ba i
	var bb, bc j
	_, _, _, _, _, _ = aI, aL, aN, a4, a7, a9
	at = m.G0
	c = at - 48
	m.G0 = c
	o = l0 + 656
	base.MemoryFill(m, o, i(0), i(289))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if au == 0 {
		goto b
	}
	y = *I(p.Add(a, u(n)))
	if o == y {
		goto b
	}
	z = Fn9478(m, y)
	a = m.M
	ad = 32
	if u(z) < u(ad) {
		goto l
	}
	q = ad
m:
	if q == 0 {
		goto n
	}
	base.MemoryCopy(m, o, y, q)
n:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 1))) = b(av)
	if u(z) < 33 {
		goto b
	}
	d = Fn9626(m, c+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = 0
	ae = Fn64572(m, ax, 65536, A, A)
	a = m.M
	if ae == A {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 2
o:
	r = 0
	ay = *I(p.Add(a, u(d)))
	af = Fn64572(m, ay, 2, r, r)
	a = m.M
	if af == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 13606
p:
	f = r
q:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	if ag == 47 {
		goto f
	}
	if ag == 92 {
		goto f
	}
	f = f + -1
	goto q
b:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if aP == 0 {
		goto c
	}
	P = l0 + 689
	aQ = *I(p.Add(a, v(u(l1))+v(k[25])))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	if P == Q {
		goto c
	}
	R = Fn9478(m, Q)
	a = m.M
	al = 255
	if u(R) < u(al) {
		goto r
	}
	t = al
s:
	if t == 0 {
		goto t
	}
	base.MemoryCopy(m, P, Q, t)
t:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+t)), 0, 1))) = b(aR)
	if u(R) < 256 {
		goto c
	}
	e = Fn9626(m, c+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = 0
	am = Fn64572(m, aT, 65536, S, S)
	a = m.M
	if am == S {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 2
u:
	w = 0
	aU = *I(p.Add(a, u(e)))
	an = Fn64572(m, aU, 2, w, w)
	a = m.M
	if an == w {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 13607
v:
	g = w
w:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[24]))), 0, 1))))
	if ao == 47 {
		goto g
	}
	if ao == 92 {
		goto g
	}
	g = g + -1
	goto w
l:
	q = z
	goto m
a:
	return
f:
	C = 0
	if f != -5 {
		h = C
		goto d
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[26]))), 0, 1))))
	if az != 112 {
		h = C
		goto d
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[27]))), 0, 1))))
	if aA != 108 {
		h = C
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[28]))), 0, 1))))
	if aB == 95 {
		goto x
	}
	ah = 0
y:
	h = ah
d:
	if h == 0 {
		goto h
	}
	aC = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, aC, 512, D, D)
	a = m.M
	if E == D {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = h
	aD = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = aD
h:
	aE = *I(p.Add(a, u(d)))
	F = 0
	ai = Fn64572(m, aE, 128, F, F)
	a = m.M
	if ai == F {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 468
z:
	s = 27
A:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[29]))), 0, 1))))
	if aj == 47 {
		goto i
	}
	if aj == 92 {
		goto i
	}
	G = -1
	ak = s + G
	if ak != G {
		s = ak
		goto A
	}
	H = G
B:
	aF = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, aF, 64, K, K)
	a = m.M
	if L == K {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 26 - H
	*I(p.Add(a, u(L))) = H + 509584
C:
	aG = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, aG, 256, N, N)
	a = m.M
	if O == N {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 13
	*I(p.Add(a, u(O))) = 61100
D:
	aH = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 32
	*I(p.Add(a, v(u(c))+16)) = aH
	aI = Fn9627(m, d, 13606, c+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto E
	}
	aN = Fn9629(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
x:
	ah = 305676
	goto y
E:
	aK = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn9629(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
i:
	H = s
	goto B
c:
	m.G0 = c + 48
	return
r:
	t = R
	goto s
g:
	T = 0
	if g != -5 {
		l = T
		goto e
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 1))))
	if aV != 112 {
		l = T
		goto e
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[27]))), 0, 1))))
	if aW != 108 {
		l = T
		goto e
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if aX == 95 {
		goto F
	}
	ap = 0
G:
	l = ap
e:
	if l == 0 {
		goto j
	}
	aY = *I(p.Add(a, u(e)))
	U = 0
	V = Fn64572(m, aY, 512, U, U)
	a = m.M
	if V == U {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = l
	aZ = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = aZ
j:
	a0 = *I(p.Add(a, u(e)))
	W = 0
	aq = Fn64572(m, a0, 128, W, W)
	a = m.M
	if aq == W {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 476
H:
	x = 27
I:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[29]))), 0, 1))))
	if ar == 47 {
		goto k
	}
	if ar == 92 {
		goto k
	}
	X = -1
	as = x + X
	if as != X {
		x = as
		goto I
	}
	Y = X
J:
	a1 = *I(p.Add(a, u(e)))
	Z = 0
	aa = Fn64572(m, a1, 64, Z, Z)
	a = m.M
	if aa == Z {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 26 - Y
	*I(p.Add(a, u(aa))) = Y + 509584
K:
	a2 = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, a2, 256, ab, ab)
	a = m.M
	if ac == ab {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 13
	*I(p.Add(a, u(ac))) = 61100
L:
	a3 = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 255
	*I(p.Add(a, u(c))) = a3
	a4 = Fn9627(m, e, 13607, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto M
	}
	a9 = Fn9629(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
F:
	ap = 305676
	goto G
M:
	a6 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = Fn9629(m, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
k:
	Y = x
	goto J
}
func Fn23844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, av, aw, g, ax, c, V, ay, h, az, W, X, aA, s, t, aB i
	var P, aC, aD, aE, Y, w, d, aF, Z, aG, aH, aa, ab, r, aI, aJ i
	var aK, k, l, aL, y, ac, aM, aN, Q, z, e, aO, R, ad, aP, aQ i
	var ae, af, aR, ag, aS, aT, A, C, D, ah, aU, E, ai, n, G, H i
	var J, aV, x, K, aW, aX, aY, aZ, a0, L, S, aj, o, ak, a1, q i
	var N, al, am, T, a2, an, O, ao, a3, U, a4, ap, a5, aq, ar i
	var as, at, a6 f
	var a7 j
	au = m.G0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	g = Fn23846(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
b:
	d = Fn9012(m, 12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	Z = 0
	*I(p.Add(a, u(d))) = Z
	aG = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = aG
	as = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aH = *I(p.Add(a, v(u(l1))+12))
	at = base.F32_convert_i32_u(aH + 1)
	if c == Z {
		goto q
	}
	if base.F32_lt(base.F32_mul(as, base.F32_convert_i32_u(c)), at) == 0 {
		q = c
		N = w
		goto c
	}
q:
	aa = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ab = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(at, as)))
	if u(ab) < u(aa) {
		goto r
	}
	r = ab
s:
	if r == 1 {
		k = 2
		l = c
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	k = r
	l = c
f:
	if u(l) < u(k) {
		e = k
		goto u
	}
	if u(l) <= u(k) {
		goto a
	}
	aL = *I(p.Add(a, v(u(l1))+12))
	a6 = *F(p.Add(a, v(u(l1))+16))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aL), a6)))
	if u(l) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(l)) {
		goto g
	}
	if u(y) < 2 {
		goto v
	}
	ac = i(1) << (uint(32-base.I32_clz(y+-1)) % 32)
w:
	Q = ac
x:
	if u(Q) < u(k) {
		goto y
	}
	z = Q
z:
	if u(l) <= u(z) {
		goto a
	}
	if z == 0 {
		goto A
	}
	e = z
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aq)
	*I(p.Add(a, u(l0))) = ar
	return
p:
	V = base.I32_popcnt(c)
	if 1 < u(V) {
		goto C
	}
	h = (c + -1) & g
i:
	az = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(az+h<<2)), 0, 4)))
	if W == 0 {
		w = h
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if X == 0 {
		w = h
		goto b
	}
	aA = *I(p.Add(a, u(l2)))
	s = X
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(V) {
		goto F
	}
	P = t & (c + -1)
j:
	if P != h {
		w = h
		goto b
	}
G:
	Y = *I(p.Add(a, u(s)))
	if Y != 0 {
		s = Y
		goto D
	}
	w = h
	goto b
C:
	if u(g) < u(c) {
		h = g
		goto i
	}
	ay = base.I32_rem_u_s(g, c)
	h = ay
	goto i
E:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 28, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 28, 4)))
	if aD != aE {
		goto G
	}
	aq = 0
	ar = s
	goto h
F:
	if u(t) < u(c) {
		P = t
		goto j
	}
	aB = base.I32_rem_u_s(t, c)
	P = aB
	goto j
c:
	al = *I(p.Add(a, u(l1)))
	am = al + N<<2
	T = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if T != 0 {
		goto H
	}
	a2 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = a2
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(am))) = l1 + 8
	an = *I(p.Add(a, u(d)))
	if an == 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = q + -1
	if q&ao != 0 {
		goto I
	}
	U = O & ao
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(al+U<<2)), 0, 4))) = d
k:
	ap = 1
	a5 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = a5 + ap
	aq = ap
	ar = d
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	ak = o + -1
	if o&ak != 0 {
		goto J
	}
	q = o
	N = ak & g
	goto c
K:
	ag = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ad
	if ag == 0 {
		A = ad
		goto L
	}
	aS = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ag, aS<<2)
	a = m.M
	aT = *I(p.Add(a, u(l1)))
	A = aT
L:
	*I(p.Add(a, v(u(l1))+4)) = e
	if R == 0 {
		goto M
	}
	base.MemoryFill(m, A, i(0), R)
M:
	C = *I(p.Add(a, v(u(l1))+8))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ah = base.I32_popcnt(e)
	if 1 < u(ah) {
		goto N
	}
	E = D & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4))) = l1 + 8
	ai = *I(p.Add(a, u(C)))
	if ai == 0 {
		goto a
	}
	n = ai
	G = C
	H = E
O:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(ah) {
		goto P
	}
	x = J & (e + -1)
n:
	if x != H {
		goto Q
	}
	L = n
	S = H
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aj != 0 {
		n = aj
		G = L
		H = S
		goto O
	}
	goto a
A:
	ae = *I(p.Add(a, u(l1)))
	af = 0
	*I(p.Add(a, u(l1))) = af
	if ae == af {
		goto R
	}
	aR = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ae, aR<<2)
	a = m.M
R:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	aQ = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = au
	Fn9018(m, d, 12)
	a = m.M
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto e
r:
	r = aa
	goto s
t:
	aI = Fn7927(m, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, v(u(l1))+4))
	k = aI
	l = aK
	goto f
g:
	aM = Fn7927(m, y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	Q = aM
	goto x
v:
	ac = y
	goto w
y:
	z = k
	goto z
B:
	R = e << 2
	ad = Fn9012(m, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	goto K
N:
	if u(D) < u(e) {
		E = D
		goto m
	}
	aU = base.I32_rem_u_s(D, e)
	E = aU
	goto m
P:
	if u(J) < u(e) {
		x = J
		goto n
	}
	aV = base.I32_rem_u_s(J, e)
	x = aV
	goto n
Q:
	K = A + x<<2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aW == 0 {
		*I(p.Add(a, u(K))) = G
		L = n
		S = x
		goto o
	}
	aX = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = aX
	aY = *I(p.Add(a, u(K)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	*I(p.Add(a, u(n))) = aZ
	a0 = *I(p.Add(a, u(K)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = n
	L = G
	S = H
	goto o
J:
	if !(u(o) <= u(g)) {
		q = o
		N = g
		goto c
	}
	a1 = base.I32_rem_u_s(g, o)
	q = o
	N = a1
	goto c
H:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(d))) = a4
	*I(p.Add(a, u(T))) = d
	goto k
I:
	if u(O) < u(q) {
		U = O
		goto l
	}
	a3 = base.I32_rem_u_s(O, q)
	U = a3
	goto l
}
func Fn27301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var K, c, h, L, N, O, P, b, r, Q, R, t, S, T, U, V i
	var W, X, Y, w, Z, k, l, aa, ab, ac, x, ad, ae, af, ag, ah i
	var ai, aj, ak, al, y, am, z, an, ao, ap, aq, ar, as, at, A, au i
	var n, av, aw, ax, ay, az, aA, aB, aC, aD, o, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, g, d, aQ, C, aR, aS, aT, aU, aV i
	var D, aW, aX, aY, aZ, q, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var E, ba, F, G, bb, bc, s, f, bd, be, bf, bg, bh, bi, H, bj i
	var bk, bl, bm, bn, bo, e i
	var bp, bq j
	_, _, _ = ay, aO, a7
	K = m.G0
	c = K - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	if l3 == 17 {
		goto m
	}
	b = l2
	r = l3
n:
	if r != 1 {
		goto o
	}
	g = 0
	d = b
g:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	if aQ != 1 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if aR != 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 1688, 1))))
	if aT != 0 {
		goto c
	}
	aU = Fn27304(m, d, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = aU
p:
	*I(p.Add(a, v(u(c))+24)) = s
	f = s
h:
	if f != 0 {
		goto q
	}
	e = 0
b:
	m.G0 = c + 32
	return e
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 4)))
	*I(p.Add(a, v(u(c))+28)) = h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, h)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		b = h
		r = O
		goto n
	}
a:
	return 0
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 280, 4)))
	t = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 1 {
		goto r
	}
	X = *I(p.Add(a, u(b)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 280, 4)))
	w = m.T0[Y].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = w
	g = b
	d = w
	goto g
r:
	k = 0
	switch r + -2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 17, 18:
		goto d
	case 9, 19:
		g = k
		d = b
		goto g
	default:
		e = k
		goto b
	case 16:
		goto u
	case 21:
		goto v
	}
i:
	e = n
	goto b
d:
	if l10 == 0 {
		goto w
	}
	aA = *I(p.Add(a, u(b)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 176, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aC
w:
	o = Fn27304(m, b, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if o == 0 {
		e = k
		goto b
	}
	if l8 == 0 {
		goto x
	}
	aF = *I(p.Add(a, u(b)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 252, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, b, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	if l4 == 0 {
		goto e
	}
	if l10 != 0 {
		goto e
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 256, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = o
	*I(p.Add(a, v(u(c))+8)) = b
	aM = Fn27303(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = aM
	aO = Fn13908(m, l4, c+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	e = o
	goto b
s:
	ao = *I(p.Add(a, u(b)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 672, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 49 {
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if l10 == 0 {
		goto y
	}
	at = *I(p.Add(a, v(u(b))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = at
y:
	A = 0
	au = *I(p.Add(a, v(u(b))+56))
	n = Fn27300(m, l0, as, au, l1, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n == 0 {
		e = A
		goto b
	}
	if l8 == 0 {
		goto z
	}
	*I(p.Add(a, v(u(b))+112)) = n
z:
	if l10 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = n
	*I(p.Add(a, v(u(c))+8)) = b
	aw = Fn27303(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = aw
	ay = Fn13908(m, l4, c+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
t:
	af = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 280, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 108, 1))))
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, u(b)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 760, 4)))
	y = m.T0[al].(func(*base.Module, i, i, i) i)(m, b, l7, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	z = 0
	Fn52178(m, 1041, 1024, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = z
	goto b
u:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	ad = Fn13452(m, b, l1, base.B2i32(bq&6291456 != 0))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ad
	goto b
v:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	l = Fn13452(m, b, l1, base.B2i32(bp&6291456 != 0))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = l
	if l == 0 {
		e = k
		goto b
	}
	if l4 == 0 {
		goto j
	}
	if l10 != 0 {
		goto j
	}
	ab = Fn27302(m, l4, c+28, c+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto A
	}
	x = l
B:
	e = x
	goto b
j:
	e = l
	goto b
A:
	x = 0
	goto B
c:
	if l9 == 0 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 168, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, D)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 16 {
		goto k
	}
	q = Fn27304(m, d, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = q
	a1 = *I(p.Add(a, u(d)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 256, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		f = q
		goto h
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = q
	*I(p.Add(a, v(u(c))+8)) = d
	a5 = Fn27303(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = a5
	a7 = Fn13908(m, l4, c+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = q
	goto h
k:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if g != 0 {
		goto C
	}
	E = d
D:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	if l8 != 0 {
		goto E
	}
	F = 0
F:
	if l3 != 13 {
		goto G
	}
	G = 0
H:
	bb = Fn27300(m, l0, a9, ba, l1, G)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	s = bb
	goto p
C:
	E = g
	goto D
E:
	F = d
	goto F
G:
	G = F
	goto H
q:
	if l8 == 0 {
		goto f
	}
	if l3 != 13 {
		goto I
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 252, 4)))
	m.T0[be].(func(*base.Module, i, i))(m, g, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
J:
	H = *I(p.Add(a, v(u(d))+156))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 104, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, H, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto l
	}
	bn = *I(p.Add(a, v(u(d))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = bn
l:
	bo = *I(p.Add(a, v(u(d))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bo
	e = f
	goto b
f:
	if l3 == 11 {
		goto l
	}
	goto J
I:
	bg = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 252, 4)))
	m.T0[bh].(func(*base.Module, i, i))(m, d, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn28596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, av, g, aw, c, W, ax, h, ay, X, Y, az, s, t, aA, P i
	var aB, Z, w, d, aC, Q, aD, aE, aF, aa, ab, r, aG, aH, aI, k i
	var l, aJ, y, ac, aK, aL, R, z, e, aM, S, ad, aN, aO, ae, af i
	var aP, ag, aQ, aR, A, C, D, ah, aS, E, ai, n, G, H, J, aT i
	var x, K, aU, aV, aW, aX, aY, T, L, aj, o, ak, aZ, q, N, al i
	var am, U, a0, an, O, ao, a1, V, a2, ap, a3, aq, ar i
	var as, at, a4 f
	var a5 j
	au = m.G0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn28600(m, l1, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
b:
	d = Fn9012(m, 16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	Q = 0
	*I(p.Add(a, u(d))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = Q
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = aE
	as = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aF = *I(p.Add(a, v(u(l1))+12))
	at = base.F32_convert_i32_u(aF + 1)
	if c == Q {
		goto q
	}
	if base.F32_lt(base.F32_mul(as, base.F32_convert_i32_u(c)), at) == 0 {
		q = c
		N = w
		goto c
	}
q:
	aa = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ab = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(at, as)))
	if u(ab) < u(aa) {
		goto r
	}
	r = ab
s:
	if r == 1 {
		k = c
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	k = c
	l = r
f:
	if u(k) < u(l) {
		e = l
		goto u
	}
	if u(k) <= u(l) {
		goto a
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	a4 = *F(p.Add(a, v(u(l1))+16))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aJ), a4)))
	if u(k) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(k)) {
		goto g
	}
	if u(y) < 2 {
		goto v
	}
	ac = i(1) << (uint(32-base.I32_clz(y+-1)) % 32)
w:
	R = ac
x:
	if u(R) < u(l) {
		goto y
	}
	z = R
z:
	if u(k) <= u(z) {
		goto a
	}
	if z == 0 {
		goto A
	}
	e = z
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aq)
	*I(p.Add(a, u(l0))) = ar
	return
p:
	W = base.I32_popcnt(c)
	if 1 < u(W) {
		goto C
	}
	h = (c + -1) & g
i:
	ay = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ay+h<<2)), 0, 4)))
	if X == 0 {
		w = h
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if Y == 0 {
		w = h
		goto b
	}
	az = *I(p.Add(a, u(l2)))
	s = Y
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(W) {
		goto F
	}
	P = t & (c + -1)
j:
	if P != h {
		w = h
		goto b
	}
G:
	Z = *I(p.Add(a, u(s)))
	if Z != 0 {
		s = Z
		goto D
	}
	w = h
	goto b
C:
	if u(g) < u(c) {
		h = g
		goto i
	}
	ax = base.I32_rem_u_s(g, c)
	h = ax
	goto i
E:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if aB != az {
		goto G
	}
	aq = 0
	ar = s
	goto h
F:
	if u(t) < u(c) {
		P = t
		goto j
	}
	aA = base.I32_rem_u_s(t, c)
	P = aA
	goto j
c:
	al = *I(p.Add(a, u(l1)))
	am = al + N<<2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if U != 0 {
		goto H
	}
	a0 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = a0
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(am))) = l1 + 8
	an = *I(p.Add(a, u(d)))
	if an == 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = q + -1
	if q&ao != 0 {
		goto I
	}
	V = O & ao
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(al+V<<2)), 0, 4))) = d
k:
	ap = 1
	a3 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = a3 + ap
	aq = ap
	ar = d
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	ak = o + -1
	if o&ak != 0 {
		goto J
	}
	q = o
	N = ak & g
	goto c
K:
	ag = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ad
	if ag == 0 {
		A = ad
		goto L
	}
	aQ = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ag, aQ<<2)
	a = m.M
	aR = *I(p.Add(a, u(l1)))
	A = aR
L:
	*I(p.Add(a, v(u(l1))+4)) = e
	if S == 0 {
		goto M
	}
	base.MemoryFill(m, A, i(0), S)
M:
	C = *I(p.Add(a, v(u(l1))+8))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ah = base.I32_popcnt(e)
	if 1 < u(ah) {
		goto N
	}
	E = D & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4))) = l1 + 8
	ai = *I(p.Add(a, u(C)))
	if ai == 0 {
		goto a
	}
	n = ai
	G = E
	H = C
O:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(ah) {
		goto P
	}
	x = J & (e + -1)
n:
	if x != G {
		goto Q
	}
	T = G
	L = n
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aj != 0 {
		n = aj
		G = T
		H = L
		goto O
	}
	goto a
A:
	ae = *I(p.Add(a, u(l1)))
	af = 0
	*I(p.Add(a, u(l1))) = af
	if ae == af {
		goto R
	}
	aP = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ae, aP<<2)
	a = m.M
R:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	aO = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = au
	Fn9018(m, d, 16)
	a = m.M
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto e
r:
	r = aa
	goto s
t:
	aG = Fn7927(m, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(l1))+4))
	k = aI
	l = aG
	goto f
g:
	aK = Fn7927(m, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	R = aK
	goto x
v:
	ac = y
	goto w
y:
	z = l
	goto z
B:
	S = e << 2
	ad = Fn9012(m, S)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	goto K
N:
	if u(D) < u(e) {
		E = D
		goto m
	}
	aS = base.I32_rem_u_s(D, e)
	E = aS
	goto m
P:
	if u(J) < u(e) {
		x = J
		goto n
	}
	aT = base.I32_rem_u_s(J, e)
	x = aT
	goto n
Q:
	K = A + x<<2
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aU == 0 {
		*I(p.Add(a, u(K))) = H
		T = x
		L = n
		goto o
	}
	aV = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aV
	aW = *I(p.Add(a, u(K)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	*I(p.Add(a, u(n))) = aX
	aY = *I(p.Add(a, u(K)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = n
	T = G
	L = H
	goto o
J:
	if !(u(o) <= u(g)) {
		q = o
		N = g
		goto c
	}
	aZ = base.I32_rem_u_s(g, o)
	q = o
	N = aZ
	goto c
H:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(d))) = a2
	*I(p.Add(a, u(U))) = d
	goto k
I:
	if u(O) < u(q) {
		V = O
		goto l
	}
	a1 = base.I32_rem_u_s(O, q)
	V = a1
	goto l
}
func Fn28834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, z, ap, aq, ar, q, as, A, at, R, C, au, S, av, D i
	var aw, ax, ay, az, aA, aB, E, aC, aD, aE, aF, T, r, aG, F, aH i
	var U, e, aI, aJ, s, aK, V, aL, W, g, aM, aN, aO, aP, aQ, G i
	var H, X, h, Y, Z, k, aa, J, aR, K, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, ab, a1, a2, a3, t, w, a4, ac, ad, ae, a5, L, a6 i
	var a7, a8, a9, ba, bb, N, bc, bd, be, af, x, bf, O, bg, ag, f i
	var bh, bi, y, bj, ah, bk, ai, l, bl, bm, bn, bo, bp, bq, br, aj i
	var bs, bt, bu, bv, ak, bw, bx, by, n, o, bz, al, am, an, bA, bB i
	var bC, bD, bE, P, bF, bG, bH, d, bI, bJ, Q, bK, bL, bM i
	var bN j
	_, _, _, _, _ = as, aG, aK, bf, bj
	ao = m.G0
	c = ao - 48
	m.G0 = c
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(z)
	*B(p.Add(a, v(u(c))+20)) = b(z)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(c))+16)) = ap
	aq = *I(p.Add(a, v(u(l0))+84))
	switch aq {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		d = z
	}
b:
	bI = i(*B(p.Add(a, v(u(c))+40)))
	if bI != 1 {
		goto d
	}
	bJ = i(*B(p.Add(a, v(u(c))+20)))
	if bJ&1 != 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(c))+16))
	if Q == 0 {
		goto d
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	m.T0[bL].(func(*base.Module, i))(m, Q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto f
	}
d:
	m.G0 = c + 48
	return d
g:
	d = 0
	goto b
c:
	d = 2
	goto b
o:
	if bA != 0 {
		goto g
	}
	goto c
a:
	bC = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if bD != 1 {
		goto e
	}
	bE = i(*B(p.Add(a, v(u(c))+20)))
	if bE&1 != 0 {
		goto e
	}
	P = *I(p.Add(a, v(u(c))+16))
	if P == 0 {
		goto e
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, P)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
f:
	return 0
n:
	be = *I(p.Add(a, v(u(l0))+8))
	af = l0 + 8
	x = *I(p.Add(a, v(u(l0))+4))
	bf = base.B2i32(x < 0)
	if x < 0 {
		goto p
	}
	O = af
q:
	*I(p.Add(a, v(u(c))+12)) = O
	bg = *I(p.Add(a, v(u(l0))+12))
	if x < 0 {
		goto r
	}
	ag = x
s:
	*I(p.Add(a, v(u(c))+8)) = O + ag<<2 + -4
	f = Fn28835(m, l1, c+12, c+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if f == 0 {
		d = 2
		goto b
	}
	bi = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	bj = base.B2i32(y < 0)
	if y < 0 {
		goto t
	}
	ah = af
u:
	bk = *I(p.Add(a, v(u(l0))+12))
	if y < 0 {
		goto v
	}
	ai = y
w:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah+ai<<2+-4)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 6 {
		goto x
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bp != 0 {
		goto c
	}
	bq = Fn28858(m, f, l+20)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto y
	}
	aj = 2
z:
	d = aj
	goto b
m:
	aF = *I(p.Add(a, v(u(l0))+8))
	T = l0 + 8
	r = *I(p.Add(a, v(u(l0))+4))
	aG = base.B2i32(r < 0)
	if r < 0 {
		goto A
	}
	F = T
B:
	*I(p.Add(a, v(u(c))+12)) = F
	aH = *I(p.Add(a, v(u(l0))+12))
	if r < 0 {
		goto C
	}
	U = r
D:
	*I(p.Add(a, v(u(c))+8)) = F + U<<2 + -4
	e = Fn28835(m, l1, c+12, c+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if e == 0 {
		d = 2
		goto b
	}
	aJ = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	aK = base.B2i32(s < 0)
	if s < 0 {
		goto E
	}
	V = T
F:
	aL = *I(p.Add(a, v(u(l0))+12))
	if s < 0 {
		goto G
	}
	W = s
H:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2+-4)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 6 {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aQ != 0 {
		goto h
	}
	G = g + 20
	H = e + 12
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 4, 4)))
	if X == 0 {
		goto i
	}
	h = X
	Y = H
I:
	Z = Fn28863(m, h, h+16, G)
	a = m.M
	if Z != 0 {
		goto J
	}
	k = h
K:
	if Z != 0 {
		goto L
	}
	aa = 0
M:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h+aa)), 0, 4)))
	if J != 0 {
		h = J
		Y = k
		goto I
	}
	if k == H {
		goto i
	}
	aR = Fn28863(m, J, G, k+16)
	a = m.M
	if aR == 0 {
		K = k
		goto N
	}
i:
	K = H
N:
	if K == e+12 {
		goto O
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	if aS != 0 {
		goto c
	}
O:
	aT = Fn28889(m, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn28845(m, e, G, aT)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = aV
	goto b
l:
	ar = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+4))
	as = base.B2i32(q < 0)
	if q < 0 {
		goto P
	}
	A = l0 + 8
Q:
	*I(p.Add(a, v(u(c))+12)) = A
	at = *I(p.Add(a, v(u(l0))+12))
	if q < 0 {
		goto R
	}
	R = q
S:
	*I(p.Add(a, v(u(c))+8)) = A + R<<2
	C = Fn28835(m, l1, c+12, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if C == 0 {
		d = 2
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	av = i(*B(p.Add(a, v(u(c))+40)))
	if av != 1 {
		goto T
	}
	D = *I(p.Add(a, v(u(c))+16))
	if D != 0 {
		goto U
	}
	E = 0
j:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 28, 4)))
	m.T0[aD].(func(*base.Module, i, i, i))(m, S, C, E)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto g
P:
	A = ar
	goto Q
R:
	R = at
	goto S
T:
	aA = Fn28850(m, c+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = aA
	goto j
U:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 24, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = ay
	goto j
A:
	F = aF
	goto B
C:
	U = aH
	goto D
E:
	V = aJ
	goto F
G:
	W = aL
	goto H
h:
	aX = *I(p.Add(a, u(e)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = 2
	if aZ != 7 {
		d = ab
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if a1 != 1 {
		d = ab
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a3 = *I(p.Add(a, v(u(e))+8))
	t = (a2 - a3) >> 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if a4 != 1 {
		goto V
	}
	if u(w) < u(t) {
		goto W
	}
	ac = 0
X:
	ae = ac
Y:
	a5 = i(*B(p.Add(a, v(u(c))+40)))
	if a5 != 1 {
		goto Z
	}
	L = *I(p.Add(a, v(u(c))+16))
	if L != 0 {
		goto aa
	}
	N = 0
k:
	bc = Fn28843(m, e, ae, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = bc
	goto b
J:
	k = Y
	goto K
L:
	aa = 4
	goto M
V:
	if u(t) < u(w) {
		goto ab
	}
	ad = w
ac:
	ae = ad
	goto Y
W:
	ac = t + (w ^ -1)
	goto X
ab:
	ad = t
	goto ac
Z:
	ba = Fn28850(m, c+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = ba
	goto k
aa:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 24, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, L)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	N = a8
	goto k
p:
	O = be
	goto q
r:
	ag = bg
	goto s
t:
	ah = bi
	goto u
v:
	ai = bk
	goto w
x:
	bs = *I(p.Add(a, u(f)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 8, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 2
	if bu != 7 {
		d = ak
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bw != 1 {
		d = ak
		goto b
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	by = *I(p.Add(a, v(u(f))+8))
	n = (bx - by) >> 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	if bz != 1 {
		goto ad
	}
	if u(o) < u(n) {
		goto ae
	}
	al = 0
af:
	an = al
ag:
	if u(n) <= u(o) {
		goto c
	}
	bA = Fn28870(m, f, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto o
y:
	aj = 0
	goto z
ad:
	if u(n) < u(o) {
		goto ah
	}
	am = o
ai:
	an = am
	goto ag
ae:
	al = n + (o ^ -1)
	goto af
ah:
	am = n
	goto ai
}
func Fn31028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var an, c, ao, ap, aq, ar, as, at, n, o, au, av, E, q, r, F i
	var G, aw, ax, s, K, d, t, L, N, O, f, w, ay, az, aA, aB i
	var x, P, Q, aC, aD, aE, R, y, aF, S, aG, T, aH, U, V, z i
	var aI, aJ, aK, aL, l, aM, aN, aO, aP, aQ, aR, aS, W, e, A, X i
	var Y, Z, aT, aU, g, aV, aW, C, aa, ab, aX, aY, aZ, ac, D, a0 i
	var ad, a1, ae, a2, af, a3, a4, a5, a6, a7, a8, a9, ba, ag, ah, bb i
	var bc, k, bd, be, bf, bg, bh, ai, bi, bj, bk, bl, bm, aj, bn, bo i
	var ak, bp, bq, al, br, bs, am, bt i
	var bu, bv j
	_, _ = bh, bk
	an = m.G0
	c = an - 320
	m.G0 = c
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ao != 1 {
		goto f
	}
	ap = *I(p.Add(a, v(u(l2))+64))
	aq = *I(p.Add(a, v(u(l2))+68))
	if u(ap+1) < u(aq) {
		goto b
	}
f:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if ar != 1 {
		goto g
	}
	as = *I(p.Add(a, v(u(l5))+64))
	at = *I(p.Add(a, v(u(l5))+68))
	if u(as+1) < u(at) {
		goto b
	}
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = n
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+312)) = o
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	av = *I(p.Add(a, v(u(l5))+12))
	E = au + av*20
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = r
	*I(p.Add(a, v(u(c))+304)) = q
	F = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+300)) = aw
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = ax
	s = 0
	*I(p.Add(a, v(u(c))+292)) = s
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = s
	K = c + 312
	d = c + 292
	t = c + 288
	L = c + 284
	N = c + 300
	O = c + 296
	f = 24
	w = l5 + f
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	az = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ay + az*f
	aA = *I(p.Add(a, u(K)))
	aB = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aA + aB*f + f
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = x + f
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = x
	P = x
h:
	Q = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, u(L)))
	if Q == aC {
		R = P
		goto i
	}
	aD = Fn29510(m, G, Q, l2+f, w, l9)
	a = m.M
	if aD != 0 {
		goto j
	}
	aE = *I(p.Add(a, u(t)))
	R = aE
i:
	*I(p.Add(a, u(d))) = R
	T = 1
	*B(p.Add(a, v(u(c))+280)) = b(T)
	*I(p.Add(a, v(u(c))+276)) = n
	*I(p.Add(a, v(u(c))+272)) = o
	aH = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aH
	Fn29670(m, c+268, T)
	a = m.M
	U = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = U
	V = 24
	*I(p.Add(a, v(u(c))+288)) = U + V
	z = l2 + V
	Fn29670(m, c+268, 1)
	a = m.M
k:
	aI = *I(p.Add(a, v(u(c))+288))
	aJ = *I(p.Add(a, v(u(c))+284))
	if aI == aJ {
		goto b
	}
	aK = *I(p.Add(a, v(u(c))+292))
	aL = Fn29510(m, 0-G, aK, z, w, l9)
	a = m.M
	if aL != 0 {
		goto b
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	aM = 1
	*B(p.Add(a, v(u(c))+260)) = b(aM)
	*I(p.Add(a, v(u(c))+256)) = n
	*I(p.Add(a, v(u(c))+252)) = o
	aN = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = aN
	aO = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = aO
	aP = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = aP
	aQ = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = aQ
	*I(p.Add(a, v(u(c))+232)) = l2
	aR = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+228)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = aS
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	W = c + 304
	e = c + 220
	A = c + 216
	X = c + 212
	Y = c + 228
	Z = c + 224
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aU = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aT + aU*g
	aV = *I(p.Add(a, u(W)))
	aW = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = aV + aW*g + g
	C = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	aa = C
l:
	ab = *I(p.Add(a, u(e)))
	aX = *I(p.Add(a, u(X)))
	if ab == aX {
		ac = aa
		goto m
	}
	aY = Fn29510(m, F, ab, l5+g, z, l9)
	a = m.M
	if aY != 0 {
		goto n
	}
	aZ = *I(p.Add(a, u(A)))
	ac = aZ
m:
	*I(p.Add(a, u(e))) = ac
	ae = 1
	*B(p.Add(a, v(u(c))+208)) = b(ae)
	*I(p.Add(a, v(u(c))+204)) = r
	*I(p.Add(a, v(u(c))+200)) = q
	a2 = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = a2
	Fn29670(m, c+196, ae)
	a = m.M
	af = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = af
	*I(p.Add(a, v(u(c))+216)) = af + 24
	Fn29670(m, c+196, 1)
	a = m.M
o:
	a3 = *I(p.Add(a, v(u(c))+216))
	a4 = *I(p.Add(a, v(u(c))+212))
	if a3 == a4 {
		goto c
	}
	a5 = *I(p.Add(a, v(u(c))+220))
	a6 = Fn29510(m, 0-F, a5, w, z, l9)
	a = m.M
	if a6 != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l2))+12))
	a8 = *I(p.Add(a, v(u(l5))+12))
	if a7 != a8 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l2))+16))
	ba = *I(p.Add(a, v(u(l5))+16))
	if a9 != ba {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ag = *I(p.Add(a, v(u(c))+228))
	ah = *I(p.Add(a, v(u(c))+300))
	if l7 == 0 {
		goto q
	}
	if ah < ag {
		goto d
	}
q:
	if ah < ag {
		goto a
	}
e:
	bm = *I(p.Add(a, v(u(c))+220))
	aj = 24
	*I(p.Add(a, v(u(c))+220)) = bm + aj
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bn + aj
	bo = *I(p.Add(a, v(u(c))+228))
	ak = 1
	*I(p.Add(a, v(u(c))+228)) = bo + ak
	Fn29670(m, c+196, ak)
	a = m.M
	bp = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bp + 1
	goto o
b:
	m.G0 = c + 320
	return 1
j:
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + 24
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	S = 1
	*I(p.Add(a, u(N))) = aF + S
	*I(p.Add(a, u(t))) = y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = aG + S
	P = y
	goto h
n:
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ad = 1
	*I(p.Add(a, u(Y))) = a0 + ad
	*I(p.Add(a, u(A))) = D
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = a1 + ad
	aa = D
	goto l
c:
	bq = *I(p.Add(a, v(u(c))+292))
	al = 24
	*I(p.Add(a, v(u(c))+292)) = bq + al
	br = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = br + al
	bs = *I(p.Add(a, v(u(c))+300))
	am = 1
	*I(p.Add(a, v(u(c))+300)) = bs + am
	Fn29670(m, c+268, am)
	a = m.M
	bt = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bt + 1
	goto k
a:
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = r
	*I(p.Add(a, v(u(c))+180)) = q
	bd = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bd
	be = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = be
	bf = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bf
	bg = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bg
	*I(p.Add(a, v(u(c))+160)) = l5
	*H(p.Add(a, v(u(c))+28)) = h(k)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	bh = Fn29511(m, c+32)
	a = m.M
	ai = -1
	*I(p.Add(a, v(u(c))+52)) = ai
	*I(p.Add(a, v(u(c))+36)) = l0
	*I(p.Add(a, v(u(c))+116)) = ai
	*I(p.Add(a, v(u(c))+100)) = l3
	bi = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bi
	bu = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+40)) = bu
	bj = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bj
	bv = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+104)) = bv
	bk = Fn31032(m, c+232, c+160, c, l8, l9, l10)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto r
	}
	goto e
d:
	bb = *I(p.Add(a, v(u(c))+224))
	bc = *I(p.Add(a, v(u(c))+296))
	if bb == bc+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
r:
	return 0
}
func Fn33769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bT, b, aD, bU, aE, bV, bW, a9, aF, bX, bY, F, aG, bZ, b0, G i
	var aH, b1, b2, H, aI, b3, b4, I, aJ, b5, b6, K, aK, b7, b8, L i
	var aL, b9, W, ca, N, aM, cb, cc, ba, aN, cd, aO, ce, aP, cf, cg i
	var bb, aQ, ch, ci, bc, aR, cj, ck, bd, aS, cl, aT, be, bf, X, O i
	var Y, cm, P, aU, cn, co, bg, aV, cp, aW, bh, bi, Z, Q, aa, cq i
	var R, aX, cr, bj, bk, bl, bm i
	var ab, ac, bn, bo, aY, bp, aZ j
	var bq, cs, ct, cu, o, cv, ad, ae, cw, cx, cy, cz, k, cA, af, ag d
	var cB, cC, cD, cE, q, r, cF, ah, ai, cG, cH, cI, cJ, y, s, cK d
	var aj, ak, cL, cM, cN, cO, x, cP, al, am, cQ, cR, cS, cT, l, cU d
	var an, ao, cV, cW, cX, cY, c, a0, e, br, w, bs, t, bt, bu, bv d
	var n, a1, ap, bw, bx, f, cZ, aq, ar, c0, c1, c2, c3, z, by, bz d
	var bA, bB, bC, c4, bD, a2, c5, bE, c6, a3, c7, S, c8, c9, da, T d
	var db, a4, g, C, dc, as, at, dd, de, df, dg, A, au, a5, a6, a7 d
	var dh, U, di, dj, dk, V, dl, a8, h, E, dm, av, aw, dn, do, dp d
	var dq, B, ax, ay, dr, bF, bG, az, bH, ds, bI, bJ, bK, bL, aA, bM d
	var bN, aB, bO, dt, bP, bQ, bR, bS, aC d
	bT = m.G0
	b = bT - 80
	m.G0 = b
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
	aD = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aD)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ab
	bU = m.G0
	aE = bU - aD
	m.G0 = aE
	bV = Fn29441(m, l1, l3, aE+15)
	a = m.M
	m.G0 = aE + aD
	if bV == 0 {
		goto x
	}
	bW = m.G0
	a9 = 16
	aF = bW - a9
	m.G0 = aF
	bX = Fn29441(m, l2, l4, aF+15)
	a = m.M
	m.G0 = aF + a9
	if bX != 0 {
		goto l
	}
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 0
	*J(p.Add(a, v(u(b))+64)) = 4607182418800017408
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bY = m.G0
	F = bY - 16
	m.G0 = F
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto y
	}
	if u(aG) < 1045430272 {
		k = o
		goto c
	}
	cv = Fn11985(m, o, d(0), 0)
	a = m.M
	k = cv
c:
	m.G0 = F + 16
	*D(p.Add(a, v(u(b))+56)) = k
	b0 = m.G0
	G = b0 - 16
	m.G0 = G
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto z
	}
	if u(aH) < 1044816030 {
		q = d(1)
		goto d
	}
	cA = Fn11982(m, o, d(0))
	a = m.M
	q = cA
d:
	m.G0 = G + 16
	*D(p.Add(a, v(u(b))+48)) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	b2 = m.G0
	H = b2 - 16
	m.G0 = H
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto A
	}
	if u(aI) < 1044816030 {
		y = d(1)
		goto e
	}
	cF = Fn11982(m, r, d(0))
	a = m.M
	y = cF
e:
	m.G0 = H + 16
	*D(p.Add(a, v(u(b))+40)) = y
	s = base.F64_sub(ct, cu)
	b4 = m.G0
	I = b4 - 16
	m.G0 = I
	aJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aJ) {
		goto B
	}
	if u(aJ) < 1044816030 {
		x = d(1)
		goto f
	}
	cK = Fn11982(m, s, d(0))
	a = m.M
	x = cK
f:
	m.G0 = I + 16
	b6 = m.G0
	K = b6 - 16
	m.G0 = K
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto C
	}
	if u(aK) < 1045430272 {
		l = r
		goto g
	}
	cP = Fn11985(m, r, d(0), 0)
	a = m.M
	l = cP
g:
	m.G0 = K + 16
	b8 = m.G0
	L = b8 - 16
	m.G0 = L
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto D
	}
	if u(aL) < 1045430272 {
		c = s
		goto h
	}
	cU = Fn11985(m, s, d(0), 0)
	a = m.M
	c = cU
h:
	m.G0 = L + 16
	a0 = base.F64_add(base.F64_mul(k, l), base.F64_mul(x, base.F64_mul(q, y)))
	if base.F64_lt(a0, d(-1)) != 0 {
		e = d(-1)
		goto r
	}
	if base.F64_gt(a0, d(1)) == 0 {
		e = a0
		goto r
	}
	e = d(1)
r:
	ac = base.I64_reinterpret_f64(e)
	W = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(W) < 1072693248 {
		goto E
	}
	if W+-1072693248|base.I32_wrap_i64(ac) != 0 {
		goto F
	}
	if -1 < ac {
		goto G
	}
	br = d(3.141592653589793)
H:
	f = br
m:
	ca = m.G0
	N = ca - 16
	m.G0 = N
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto I
	}
	if u(aM) < 1045430272 {
		z = f
		goto i
	}
	cZ = Fn11985(m, f, d(0), 0)
	a = m.M
	z = cZ
i:
	m.G0 = N + 16
	*D(p.Add(a, v(u(b))+32)) = z
	by = d(1)
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(by, e)
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(e, by)
	bz = base.F64_mul(z, d(3))
	bA = base.F64_add(k, l)
	bB = base.F64_sub(k, l)
	bC = d(0)
	cc = m.G0
	ba = 16
	aN = cc - ba
	m.G0 = aN
	cd = Fn29441(m, b+24, b+72, aN+15)
	a = m.M
	m.G0 = aN + ba
	if cd != 0 {
		bD = bC
		goto J
	}
	c4 = *D(p.Add(a, v(u(b))+24))
	bD = base.F64_div(base.F64_add(f, bz), c4)
J:
	a2 = base.F64_div(base.F64_sub(bq, cs), bq)
	aO = 16
	ce = m.G0
	aP = ce - aO
	m.G0 = aP
	cf = Fn29441(m, b+aO, b+72, aP+15)
	a = m.M
	m.G0 = aP + aO
	if cf != 0 {
		bE = bC
		goto K
	}
	c5 = *D(p.Add(a, v(u(b))+16))
	bE = base.F64_div(base.F64_sub(f, bz), c5)
K:
	c6 = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l0))) = base.F64_mul(c6, base.F64_add(f, base.F64_mul(base.F64_mul(a2, d(-0.25)), base.F64_add(base.F64_mul(bD, base.F64_mul(bB, bB)), base.F64_mul(base.F64_mul(bA, bA), bE)))))
	cg = m.G0
	bb = 16
	aQ = cg - bb
	m.G0 = aQ
	ch = Fn29441(m, b+32, b+72, aQ+15)
	a = m.M
	m.G0 = aQ + bb
	if ch == 0 {
		goto L
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto M
	}
	bn = 0
	*J(p.Add(a, v(u(l0))+8)) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bn
l:
	m.G0 = b + 80
	return
y:
	if !(u(aG) < 2146435072) {
		k = base.F64_sub(o, o)
		goto c
	}
	bZ = Fn11984(m, o, F)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ae = *D(p.Add(a, u(F)))
	switch bZ & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	cw = Fn11985(m, ae, ad, 1)
	a = m.M
	k = cw
	goto c
P:
	cz = Fn11982(m, ae, ad)
	a = m.M
	k = base.F64_neg(cz)
	goto c
O:
	cy = Fn11985(m, ae, ad, 1)
	a = m.M
	k = base.F64_neg(cy)
	goto c
N:
	cx = Fn11982(m, ae, ad)
	a = m.M
	k = cx
	goto c
z:
	if !(u(aH) < 2146435072) {
		q = base.F64_sub(o, o)
		goto d
	}
	b1 = Fn11984(m, o, G)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ag = *D(p.Add(a, u(G)))
	switch b1 & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	cB = Fn11982(m, ag, af)
	a = m.M
	q = cB
	goto d
S:
	cE = Fn11985(m, ag, af, 1)
	a = m.M
	q = cE
	goto d
R:
	cD = Fn11982(m, ag, af)
	a = m.M
	q = base.F64_neg(cD)
	goto d
Q:
	cC = Fn11985(m, ag, af, 1)
	a = m.M
	q = base.F64_neg(cC)
	goto d
A:
	if !(u(aI) < 2146435072) {
		y = base.F64_sub(r, r)
		goto e
	}
	b3 = Fn11984(m, r, H)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ai = *D(p.Add(a, u(H)))
	switch b3 & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	cG = Fn11982(m, ai, ah)
	a = m.M
	y = cG
	goto e
V:
	cJ = Fn11985(m, ai, ah, 1)
	a = m.M
	y = cJ
	goto e
U:
	cI = Fn11982(m, ai, ah)
	a = m.M
	y = base.F64_neg(cI)
	goto e
T:
	cH = Fn11985(m, ai, ah, 1)
	a = m.M
	y = base.F64_neg(cH)
	goto e
B:
	if !(u(aJ) < 2146435072) {
		x = base.F64_sub(s, s)
		goto f
	}
	b5 = Fn11984(m, s, I)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	ak = *D(p.Add(a, u(I)))
	switch b5 & 3 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	cL = Fn11982(m, ak, aj)
	a = m.M
	x = cL
	goto f
Y:
	cO = Fn11985(m, ak, aj, 1)
	a = m.M
	x = cO
	goto f
X:
	cN = Fn11982(m, ak, aj)
	a = m.M
	x = base.F64_neg(cN)
	goto f
W:
	cM = Fn11985(m, ak, aj, 1)
	a = m.M
	x = base.F64_neg(cM)
	goto f
C:
	if !(u(aK) < 2146435072) {
		l = base.F64_sub(r, r)
		goto g
	}
	b7 = Fn11984(m, r, K)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	am = *D(p.Add(a, u(K)))
	switch b7 & 3 {
	default:
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	}
	cQ = Fn11985(m, am, al, 1)
	a = m.M
	l = cQ
	goto g
ab:
	cT = Fn11982(m, am, al)
	a = m.M
	l = base.F64_neg(cT)
	goto g
aa:
	cS = Fn11985(m, am, al, 1)
	a = m.M
	l = base.F64_neg(cS)
	goto g
Z:
	cR = Fn11982(m, am, al)
	a = m.M
	l = cR
	goto g
D:
	if !(u(aL) < 2146435072) {
		c = base.F64_sub(s, s)
		goto h
	}
	b9 = Fn11984(m, s, L)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ao = *D(p.Add(a, u(L)))
	switch b9 & 3 {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	}
	cV = Fn11985(m, ao, an, 1)
	a = m.M
	c = cV
	goto h
ae:
	cY = Fn11982(m, ao, an)
	a = m.M
	c = base.F64_neg(cY)
	goto h
ad:
	cX = Fn11985(m, ao, an, 1)
	a = m.M
	c = base.F64_neg(cX)
	goto h
ac:
	cW = Fn11982(m, ao, an)
	a = m.M
	c = cW
	goto h
E:
	if 1071644671 < u(W) {
		goto af
	}
	if u(W) < 1012924417 {
		bx = d(1.5707963267948966)
		goto s
	}
	w = base.F64_mul(e, e)
	f = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), e), d(1.5707963267948966))
	goto m
F:
	f = base.F64_div(d(0), base.F64_sub(e, e))
	goto m
G:
	br = d(0)
	goto H
s:
	f = bx
	goto m
af:
	if !(-1 < ac) {
		bs = d(1)
		t = base.F64_mul(base.F64_add(e, bs), d(0.5))
		bt = base.F64_sqrt(t)
		bu = base.F64_sub(d(1.5707963267948966), base.F64_add(bt, base.F64_add(base.F64_mul(bt, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bs))), d(-6.123233995736766e-17))))
		f = base.F64_add(bu, bu)
		goto m
	}
	bv = d(1)
	n = base.F64_mul(base.F64_sub(bv, e), d(0.5))
	a1 = base.F64_sqrt(n)
	ap = base.F64_reinterpret_i64(base.I64_reinterpret_f64(a1) & -4294967296)
	bw = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bv)), a1), base.F64_div(base.F64_sub(n, base.F64_mul(ap, ap)), base.F64_add(a1, ap))), ap)
	bx = base.F64_add(bw, bw)
	goto s
I:
	if !(u(aM) < 2146435072) {
		z = base.F64_sub(f, f)
		goto i
	}
	cb = Fn11984(m, f, N)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ar = *D(p.Add(a, u(N)))
	switch cb & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	c0 = Fn11985(m, ar, aq, 1)
	a = m.M
	z = c0
	goto i
ai:
	c3 = Fn11982(m, ar, aq)
	a = m.M
	z = base.F64_neg(c3)
	goto i
ah:
	c2 = Fn11985(m, ar, aq, 1)
	a = m.M
	z = base.F64_neg(c2)
	goto i
ag:
	c1 = Fn11982(m, ar, aq)
	a = m.M
	z = c1
	goto i
L:
	*J(p.Add(a, v(u(b))+24)) = 0
	ck = m.G0
	bd = 16
	aS = ck - bd
	m.G0 = aS
	cl = Fn29441(m, b+40, b+72, aS+15)
	a = m.M
	m.G0 = aS + bd
	if cl == 0 {
		goto aj
	}
	a3 = d(0)
	if base.F64_lt(l, a3) != 0 {
		goto ak
	}
	au = a3
	a5 = d(0)
t:
	*J(p.Add(a, v(u(b))+16)) = 0
	co = m.G0
	bg = 16
	aV = co - bg
	m.G0 = aV
	cp = Fn29441(m, b+48, b+72, aV+15)
	a = m.M
	m.G0 = aV + bg
	if cp == 0 {
		goto al
	}
	a6 = d(0)
	if base.F64_lt(k, a6) != 0 {
		goto am
	}
	ax = d(0)
	ay = a6
u:
	dr = *D(p.Add(a, v(u(b))+32))
	bF = base.F64_div(f, dr)
	bG = base.F64_sub(base.F64_mul(ay, bF), au)
	*D(p.Add(a, v(u(b))+8)) = bG
	*D(p.Add(a, v(u(l0))+8)) = base.F64_sub(a5, bG)
	bj = 8
	bk = l0 + bj
	az = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(b+bj)), 0, 8)))
	ds = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if base.F64_ge(ds, d(0)) == 0 {
		goto an
	}
	if base.F64_ge(bH, d(0)) == 0 {
		goto ao
	}
	bI = d(0)
	if base.F64_lt(az, bI) != 0 {
		aA = bI
		goto n
	}
o:
	bM = base.F64_sub(ay, base.F64_mul(au, bF))
	*D(p.Add(a, v(u(b))+8)) = bM
	if base.F64_ge(ax, d(0)) != 0 {
		goto ap
	}
	bN = d(-3.141592653589793)
aq:
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sub(base.F64_sub(bN, ax), bM)
	bl = 16
	bm = l0 + bl
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	dt = *D(p.Add(a, base.MemoryEA(m, v(u(b+bl)), 0, 8)))
	if base.F64_ge(dt, d(0)) == 0 {
		goto ar
	}
	if base.F64_ge(bO, d(0)) == 0 {
		goto as
	}
	bP = d(0)
	if base.F64_lt(aB, bP) != 0 {
		aC = bP
		goto p
	}
q:
	goto l
M:
	ci = m.G0
	bc = 16
	aR = ci - bc
	m.G0 = aR
	cj = Fn29441(m, b+56, b+64, aR+15)
	a = m.M
	m.G0 = aR + bc
	if cj == 0 {
		*J(p.Add(a, v(u(l0))+16)) = 4614256656552045848
		*J(p.Add(a, v(u(l0))+8)) = 0
		goto l
	}
	*J(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 4614256656552045848
	goto l
aj:
	c7 = *D(p.Add(a, v(u(b))+40))
	S = base.F64_sub(base.F64_mul(q, base.F64_div(l, c7)), base.F64_mul(k, x))
	if base.F64_eq(S, S)&base.F64_eq(c, c) != 0 {
		goto at
	}
	g = base.F64_add(c, S)
a:
	*D(p.Add(a, v(u(b))+24)) = g
	C = base.F64_add(g, g)
	cm = m.G0
	P = cm - 16
	m.G0 = P
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto au
	}
	if u(aU) < 1045430272 {
		A = C
		goto j
	}
	dc = Fn11985(m, C, d(0), 0)
	a = m.M
	A = dc
j:
	m.G0 = P + 16
	au = base.F64_mul(base.F64_mul(base.F64_mul(a2, d(0.5)), base.F64_mul(q, q)), A)
	a5 = g
	goto t
ak:
	*J(p.Add(a, v(u(b))+24)) = 4614256656552045848
	au = a3
	a5 = d(3.141592653589793)
	goto t
at:
	bo = base.I64_reinterpret_f64(S)
	aT = base.I32_wrap_i64(j(v(bo) >> 32))
	be = base.I32_wrap_i64(bo)
	if aT+-1072693248|be == 0 {
		c8 = Fn11980(m, c)
		a = m.M
		g = c8
		goto a
	}
	bf = i(u(aT)>>30) & 2
	aY = base.I64_reinterpret_f64(c)
	X = bf | base.I32_wrap_i64(j(v(aY)>>63))
	O = base.I32_wrap_i64(j(v(aY)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aY) != 0 {
		goto av
	}
	switch X {
	default:
		a4 = c
	case 2:
		goto aw
	case 3:
		goto ax
	}
v:
	g = a4
	goto a
av:
	Y = aT & 2147483647
	if Y|be != 0 {
		goto ay
	}
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto a
ax:
	g = d(-3.141592653589793)
	goto a
aw:
	g = d(3.141592653589793)
	goto a
ay:
	if Y != 2146435072 {
		goto az
	}
	if O == 2146435072 {
		c9 = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826144, 8)))
		g = c9
		goto a
	}
	db = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826176, 8)))
	a4 = db
	goto v
az:
	if O == 2146435072 {
		goto aA
	}
	if u(O) <= u(Y+67108864) {
		goto aB
	}
aA:
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aB:
	if bf == 0 {
		goto aC
	}
	if u(O+67108864) < u(Y) {
		T = d(0)
		goto aD
	}
aC:
	da = Fn11980(m, base.F64_abs(base.F64_div(c, S)))
	a = m.M
	T = da
aD:
	switch X {
	default:
		a4 = T
		goto v
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
	}
	g = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aF:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto a
aE:
	g = base.F64_neg(T)
	goto a
au:
	if !(u(aU) < 2146435072) {
		A = base.F64_sub(C, C)
		goto j
	}
	cn = Fn11984(m, C, P)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	at = *D(p.Add(a, u(P)))
	switch cn & 3 {
	default:
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	}
	dd = Fn11985(m, at, as, 1)
	a = m.M
	A = dd
	goto j
aI:
	dg = Fn11982(m, at, as)
	a = m.M
	A = base.F64_neg(dg)
	goto j
aH:
	df = Fn11985(m, at, as, 1)
	a = m.M
	A = base.F64_neg(df)
	goto j
aG:
	de = Fn11982(m, at, as)
	a = m.M
	A = de
	goto j
al:
	a7 = *D(p.Add(a, v(u(b))+40))
	dh = *D(p.Add(a, v(u(b))+48))
	U = base.F64_sub(base.F64_mul(a7, base.F64_div(k, dh)), base.F64_mul(l, x))
	if base.F64_eq(U, U)&base.F64_eq(c, c) != 0 {
		goto aJ
	}
	h = base.F64_add(c, U)
b:
	*D(p.Add(a, v(u(b))+16)) = h
	E = base.F64_add(h, h)
	cq = m.G0
	R = cq - 16
	m.G0 = R
	aX = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(aX) {
		goto aK
	}
	if u(aX) < 1045430272 {
		B = E
		goto k
	}
	dm = Fn11985(m, E, d(0), 0)
	a = m.M
	B = dm
k:
	m.G0 = R + 16
	ax = h
	ay = base.F64_mul(base.F64_mul(base.F64_mul(a2, d(0.5)), base.F64_mul(a7, a7)), B)
	goto u
am:
	*J(p.Add(a, v(u(b))+16)) = 4614256656552045848
	ax = d(3.141592653589793)
	ay = a6
	goto u
aJ:
	bp = base.I64_reinterpret_f64(U)
	aW = base.I32_wrap_i64(j(v(bp) >> 32))
	bh = base.I32_wrap_i64(bp)
	if aW+-1072693248|bh == 0 {
		di = Fn11980(m, c)
		a = m.M
		h = di
		goto b
	}
	bi = i(u(aW)>>30) & 2
	aZ = base.I64_reinterpret_f64(c)
	Z = bi | base.I32_wrap_i64(j(v(aZ)>>63))
	Q = base.I32_wrap_i64(j(v(aZ)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(aZ) != 0 {
		goto aL
	}
	switch Z {
	default:
		a8 = c
	case 2:
		goto aM
	case 3:
		goto aN
	}
w:
	h = a8
	goto b
aL:
	aa = aW & 2147483647
	if aa|bh != 0 {
		goto aO
	}
	h = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aN:
	h = d(-3.141592653589793)
	goto b
aM:
	h = d(3.141592653589793)
	goto b
aO:
	if aa != 2146435072 {
		goto aP
	}
	if Q == 2146435072 {
		dj = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826144, 8)))
		h = dj
		goto b
	}
	dl = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826176, 8)))
	a8 = dl
	goto w
aP:
	if Q == 2146435072 {
		goto aQ
	}
	if u(Q) <= u(aa+67108864) {
		goto aR
	}
aQ:
	h = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aR:
	if bi == 0 {
		goto aS
	}
	if u(Q+67108864) < u(aa) {
		V = d(0)
		goto aT
	}
aS:
	dk = Fn11980(m, base.F64_abs(base.F64_div(c, U)))
	a = m.M
	V = dk
aT:
	switch Z {
	default:
		a8 = V
		goto w
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
	}
	h = base.F64_add(base.F64_add(V, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aV:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(V, d(-1.2246467991473532e-16)))
	goto b
aU:
	h = base.F64_neg(V)
	goto b
aK:
	if !(u(aX) < 2146435072) {
		B = base.F64_sub(E, E)
		goto k
	}
	cr = Fn11984(m, E, R)
	a = m.M
	av = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aw = *D(p.Add(a, u(R)))
	switch cr & 3 {
	default:
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	}
	dn = Fn11985(m, aw, av, 1)
	a = m.M
	B = dn
	goto k
aY:
	dq = Fn11982(m, aw, av)
	a = m.M
	B = base.F64_neg(dq)
	goto k
aX:
	dp = Fn11985(m, aw, av, 1)
	a = m.M
	B = base.F64_neg(dp)
	goto k
aW:
	do = Fn11982(m, aw, av)
	a = m.M
	B = do
	goto k
n:
	*D(p.Add(a, u(bk))) = aA
	goto o
an:
	if base.F64_le(bH, d(0)) == 0 {
		goto aZ
	}
	bK = d(0)
	if base.F64_gt(az, bK) != 0 {
		aA = bK
		goto n
	}
	goto o
ao:
	bJ = d(3.141592653589793)
	if base.F64_gt(az, bJ) != 0 {
		aA = bJ
		goto n
	}
	goto o
aZ:
	bL = d(-3.141592653589793)
	if base.F64_lt(az, bL) == 0 {
		goto o
	}
	aA = bL
	goto n
ap:
	bN = d(3.141592653589793)
	goto aq
p:
	*D(p.Add(a, u(bm))) = aC
	goto q
ar:
	if base.F64_le(bO, d(0)) == 0 {
		goto a0
	}
	bR = d(0)
	if base.F64_gt(aB, bR) != 0 {
		aC = bR
		goto p
	}
	goto q
as:
	bQ = d(3.141592653589793)
	if base.F64_gt(aB, bQ) != 0 {
		aC = bQ
		goto p
	}
	goto q
a0:
	bS = d(-3.141592653589793)
	if base.F64_lt(aB, bS) == 0 {
		goto q
	}
	aC = bS
	goto p
}
func Fn37190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, c, n, Y, e, f, o, Z, F, q, r, aI, aa, aJ, ab, aK i
	var aL, aM, aN, aO, ac, aP, aQ, G, K, L, N, ad, ae, aR, aS, af i
	var g, O, ag, ah, ai, aT, aj, aU, P, aV, aW, ak, al, am, aX, aY i
	var an, aZ, ao, a0, a1, w, x, ap, a2, a3, aq, Q, y, z, a4, R i
	var a5, a6, S, T, a7, a8, ar, k, U, as, at, au, a9, ba, V, bb i
	var bc, av, aw, bd, be, ax, bf, ay, bg, bh, az, A, aA, bi, bj, aB i
	var W, C, E, bk, s, bl, X, bm, aC, bn, bo, bp, bq, br, bs, t i
	var bt, aD, bu, bv, bw, aE, bx, by, bz, bA, aF, aG, l i
	var bB, bC, bD, bE, bF, bG, bH, bI d
	var bJ, bK j
	_, _ = bm, bp
	aH = m.G0
	c = aH - 304
	m.G0 = c
	n = 1
	Y = 24
	e = l1 + Y
	f = l2 + Y
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bB, bC) != 0 {
		o = n
		goto b
	}
	bD = *D(p.Add(a, u(e)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bD, bE) != 0 {
		o = n
		goto b
	}
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bG = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bF, bG) != 0 {
		o = n
		goto b
	}
	bH = *D(p.Add(a, v(u(e))+8))
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bH, bI) != 0 {
		o = n
		goto b
	}
	o = 0
b:
	if o != 0 {
		l = n
		goto a
	}
	Z = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aI = *I(p.Add(a, v(u(l0))+16))
	aa = *I(p.Add(a, v(u(l0))+12))
	aJ = *I(p.Add(a, v(u(l0))+8))
	ab = *I(p.Add(a, v(u(l0))+4))
	aK = *I(p.Add(a, u(l0)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aL != Z {
		goto h
	}
	aM = *I(p.Add(a, v(u(l1))+64))
	aN = *I(p.Add(a, v(u(l1))+68))
	if u(aM+1) < u(aN) {
		l = Z
		goto a
	}
h:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aO != 1 {
		goto i
	}
	ac = 1
	aP = *I(p.Add(a, v(u(l2))+64))
	aQ = *I(p.Add(a, v(u(l2))+68))
	if u(aP+ac) < u(aQ) {
		l = ac
		goto a
	}
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = N
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aS
	af = c + 296
	g = c + 276
	O = c + 272
	ag = c + 268
	ah = c + 284
	ai = c + 280
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aj = 0
	aU = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aT + (aj-aU)*P
	aV = *I(p.Add(a, u(af)))
	aW = *I(p.Add(a, v(u(l1))+60))
	ak = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = aV + (aj-aW)*P + ak
	al = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = al + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = al
j:
	am = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, u(ag)))
	if am == aX {
		goto c
	}
	aY = Fn29510(m, ae, am+-24, l1+P, f, r)
	a = m.M
	if aY == 0 {
		goto c
	}
	an = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = an + -24
	*I(p.Add(a, u(O))) = an
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(ah))) = aZ + ao
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ai))) = a0 + ao
	goto j
a:
	m.G0 = c + 304
	return l
k:
	w = 1
	*B(p.Add(a, v(u(c))+264)) = b(w)
	*I(p.Add(a, v(u(c))+260)) = G
	*I(p.Add(a, v(u(c))+256)) = K
	x = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = x
	Fn30981(m, c+252, w)
	a = m.M
	*I(p.Add(a, v(u(c))+276)) = x
	ap = x + -24
	*I(p.Add(a, v(u(c))+272)) = ap
	Fn30981(m, c+252, 1)
	a = m.M
	a2 = *I(p.Add(a, v(u(c))+284))
	a3 = *I(p.Add(a, v(u(c))+268))
	aq = x
	Q = ap
	y = a2
l:
	if Q == a3 {
		l = w
		goto a
	}
	z = aq + -24
	a4 = Fn29510(m, 0-ae, z, e, f, r)
	a = m.M
	if a4 != 0 {
		l = w
		goto a
	}
	R = 0
	*B(p.Add(a, v(u(c))+248)) = b(R)
	a5 = 1
	*B(p.Add(a, v(u(c))+244)) = b(a5)
	*I(p.Add(a, v(u(c))+240)) = G
	*I(p.Add(a, v(u(c))+236)) = K
	a6 = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = a6
	*I(p.Add(a, v(u(c))+224)) = z
	*I(p.Add(a, v(u(c))+220)) = y
	*I(p.Add(a, v(u(c))+216)) = l1
	S = -24
	T = Q + S
	*I(p.Add(a, v(u(c))+228)) = T
	a7 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = a8
	ar = c + 288
	k = c + 204
	U = c + 200
	as = c + 196
	at = c + 212
	au = c + 208
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ba = *I(p.Add(a, v(u(l2))+56))
	V = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a9 + (R-ba)*V
	bb = *I(p.Add(a, u(ar)))
	bc = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = bb + (R-bc)*V + S
	av = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = av + S
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = av
m:
	aw = *I(p.Add(a, u(k)))
	bd = *I(p.Add(a, u(as)))
	if aw == bd {
		goto d
	}
	be = Fn29510(m, ad, aw+-24, l2+V, e, r)
	a = m.M
	if be == 0 {
		goto d
	}
	ax = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ax + -24
	*I(p.Add(a, u(U))) = ax
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ay = 1
	*I(p.Add(a, u(at))) = bf + ay
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, u(au))) = bg + ay
	goto m
c:
	a1 = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(g))) = a1
	goto k
n:
	l = 0
	goto a
o:
	az = 1
	*B(p.Add(a, v(u(c))+192)) = b(az)
	*I(p.Add(a, v(u(c))+188)) = L
	*I(p.Add(a, v(u(c))+184)) = N
	A = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = A
	Fn30981(m, c+180, az)
	a = m.M
	*I(p.Add(a, v(u(c))+204)) = A
	aA = A + -24
	*I(p.Add(a, v(u(c))+200)) = aA
	Fn30981(m, c+180, 1)
	a = m.M
	bi = *I(p.Add(a, v(u(c))+212))
	bj = *I(p.Add(a, v(u(c))+196))
	aB = A
	W = aA
	C = bi
p:
	if W == bj {
		goto e
	}
	E = aB + -24
	bk = Fn29510(m, 0-ad, E, f, e, r)
	a = m.M
	if bk != 0 {
		goto e
	}
	s = 0
	*B(p.Add(a, v(u(c))+176)) = b(s)
	*B(p.Add(a, v(u(c))+172)) = b(s)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bl = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bl
	*I(p.Add(a, v(u(c))+152)) = E
	*I(p.Add(a, v(u(c))+148)) = C
	X = W + -24
	*I(p.Add(a, v(u(c))+156)) = X
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(s)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(s)
	*I(p.Add(a, v(u(c))+16)) = s
	bm = Fn35543(m, c+32)
	a = m.M
	aC = -1
	*I(p.Add(a, v(u(c))+52)) = aC
	*I(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+36)) = aK
	*I(p.Add(a, v(u(c))+108)) = aC
	*I(p.Add(a, v(u(c))+104)) = C
	*I(p.Add(a, v(u(c))+92)) = aJ
	bJ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bJ
	bK = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = bK
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bo = *I(p.Add(a, u(q)))
	bp = Fn37211(m, c+216, c+144, c, aI, r, q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto q
	}
	br = *I(p.Add(a, u(q)))
	bs = *I(p.Add(a, v(u(q))+4))
	t = br + (bn - bo)
r:
	if t == bs {
		goto s
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(t+32)), 0, 4)))
	if bt != 4 {
		goto f
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if 247 < u((bu+-58)&255) {
		goto f
	}
	bv = 50
	*B(p.Add(a, u(aD))) = b(bv)
f:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(t+88)), 0, 4)))
	if bw != 4 {
		goto g
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if 247 < u((bx+-58)&255) {
		goto g
	}
	by = 50
	*B(p.Add(a, u(aE))) = b(by)
g:
	t = t + 144
	goto r
d:
	bh = *I(p.Add(a, u(U)))
	*I(p.Add(a, u(k))) = bh
	goto o
e:
	*I(p.Add(a, v(u(c))+276)) = z
	*I(p.Add(a, v(u(c))+272)) = T
	aG = 1
	Fn30981(m, c+252, aG)
	a = m.M
	aq = z
	Q = T
	y = y + aG
	goto l
q:
	return 0
s:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 9, 1))))
	if bA != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+200)) = X
	*I(p.Add(a, v(u(c))+204)) = E
	aF = 1
	Fn30981(m, c+180, aF)
	a = m.M
	aB = E
	W = X
	C = C + aF
	goto p
}
func Fn37279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a3, c, ai, aj, ak, a4, a5, al, am, a6, a7, n, o, an, s, w i
	var ao, x, a8, ap, y, e, a9, aq, ba, ar, as, z, A, B, bb, at i
	var bc, bd, C, au, D, be, bf, E, bg, av, aw, b, bh, ax, bi, l i
	var ay, g, q, F, az, bj, G, aA, H, bk, d, bl, aB, aC, K, L i
	var N, bm, aD, bn, bo, bp, bq, O, aE, P, br, t, aF, bs, bt, h i
	var Q, aG, bu, R, aH, aI, bv, bw, bx, S, aJ, T, by, f, aK, r i
	var U, bz, V, W, aL, aM, X, k, bA, aN, aO, Y, Z, aa, bB, aP i
	var bC, aQ, bD, bE, bF, bG, ab, aR, ac, bH, ad, ae, aS, aT, aU, bI i
	var bJ, af, aV, aW, bK, bL, bM, bN, ag, aX, ah, bO, aY, aZ, bP, bQ i
	var a0, a1, bR, bS, a2, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	a3 = m.G0
	c = a3 - 64
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, v(u(l0))+4))
	if ai == aj {
		goto j
	}
	ak = (ai-aj)<<8 + -1
k:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a5 = *I(p.Add(a, v(u(l0))+16))
	if ak-(a4+a5) != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+16))
	if u(al) < 1024 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+16)) = al + -1024
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = am + 4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = a6
	Fn37291(m, l0, c+44)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	aY = c + 44
	aZ = *I(p.Add(a, v(u(l0))+4))
	bP = *I(p.Add(a, v(u(l0))+16))
	bQ = *I(p.Add(a, v(u(l0))+20))
	a0 = bP + bQ
	a1 = aZ + i(u(a0)>>8)&16777212
	bR = *I(p.Add(a, v(u(l0))+8))
	if bR != aZ {
		goto m
	}
	a2 = 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = a2
	*I(p.Add(a, u(aY))) = a1
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4))) = bU
	bV = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bV + 1
	m.G0 = c + 64
	return
j:
	ak = 0
	goto k
l:
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+4))
	an = n - o
	s = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, u(l0)))
	ao = s - w
	if u(ao) <= u(an) {
		goto o
	}
	x = Fn9012(m, 4096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if s == n {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = x
	*I(p.Add(a, v(u(l0))+8)) = n + 4
	goto b
a:
	return
o:
	av = 1
	if s == w {
		goto q
	}
	aw = ao >> (uint(av) % 32)
r:
	b = Fn37292(m, c+24, aw, an>>2, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ax = Fn9012(m, 4096)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1024
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, v(u(c))+12)) = ax
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l == ay {
		goto s
	}
	t = l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ax
	aF = t + 4
	*I(p.Add(a, v(u(b))+8)) = aF
	*I(p.Add(a, v(u(c))+12)) = 0
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	bt = *I(p.Add(a, v(u(l0))+8))
	h = aF
	Q = bt
t:
	aG = *I(p.Add(a, v(u(l0))+4))
	if Q != aG {
		goto u
	}
	b1 = *J(p.Add(a, u(b)))
	bu = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = bu
	*I(p.Add(a, v(u(b))+4)) = aG
	*J(p.Add(a, u(l0))) = b1
	b2 = *J(p.Add(a, v(u(l0))+8))
	b3 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l0))+8)) = b3
	*J(p.Add(a, v(u(b))+8)) = b2
	R = c + 12
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aH
	if aI == aH {
		goto v
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	Fn9018(m, aI, bv<<2)
	a = m.M
v:
	bw = *I(p.Add(a, v(u(b))+8))
	bx = *I(p.Add(a, v(u(b))+4))
	S = bw
w:
	if S == bx {
		goto x
	}
	aJ = S + -4
	*I(p.Add(a, v(u(b))+8)) = aJ
	S = aJ
	goto w
p:
	if o != w {
		E = o
		goto e
	}
	ap = 1
	if n == o {
		goto y
	}
	y = (s - o) >> (uint(ap) % 32)
z:
	e = Fn37292(m, c+44, y, i(u(y+3)>>2), l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, v(u(l0))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	as = ba - aq
	z = aq
	A = as
	B = ar
A:
	if A == 0 {
		goto B
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = bb
	at = 4
	z = z + at
	A = A + -4
	B = B + at
	goto A
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+-4)), 0, 4))) = x
	*I(p.Add(a, v(u(l0))+4)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = x
	Fn37291(m, l0, c+44)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
y:
	y = ap
	goto z
C:
	bW = *J(p.Add(a, u(l0)))
	bX = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(l0))) = bX
	*J(p.Add(a, u(e))) = bW
	bY = *J(p.Add(a, v(u(l0))+8))
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bZ
	*J(p.Add(a, v(u(e))+8)) = bY
	bc = *I(p.Add(a, v(u(e))+8))
	bd = *I(p.Add(a, v(u(e))+4))
	C = bc
D:
	if C == bd {
		goto E
	}
	au = C + -4
	*I(p.Add(a, v(u(e))+8)) = au
	C = au
	goto D
B:
	*I(p.Add(a, v(u(e))+8)) = ar + as
	goto C
F:
	bf = *I(p.Add(a, v(u(l0))+4))
	E = bf
	goto e
E:
	D = *I(p.Add(a, u(e)))
	if D == 0 {
		goto G
	}
	be = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, D, be-D)
	a = m.M
G:
	goto F
q:
	aw = av
	goto r
c:
	bL = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	bN = *I(p.Add(a, v(u(b))+4))
	ag = bM
H:
	if ag == bN {
		goto I
	}
	aX = ag + -4
	*I(p.Add(a, v(u(b))+8)) = aX
	ag = aX
	goto H
f:
	bJ = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = c + 12
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = aV
	if aW == aV {
		goto J
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	Fn9018(m, aW, bK<<2)
	a = m.M
J:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto c
s:
	g = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, u(b)))
	if u(g) <= u(q) {
		goto K
	}
	F = l - g
	az = 2
	bj = base.I32_div_s((g-q)>>(uint(az)%32)+1, i(-2))
	G = g + bj<<(uint(az)%32)
	if l == g {
		goto g
	}
	if F == 0 {
		goto g
	}
	base.MemoryCopy(m, G, g, F)
g:
	*I(p.Add(a, v(u(b))+4)) = G
	t = G + F
	goto d
K:
	aA = 1
	if l == q {
		goto L
	}
	H = (l - q) >> (uint(aA) % 32)
M:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = Fn37292(m, c+44, H, i(u(H)>>2), bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aC = l - g
	K = g
	L = aC
	N = aB
N:
	if L == 0 {
		goto O
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bm
	aD = 4
	K = K + aD
	L = L + -4
	N = N + aD
	goto N
L:
	H = aA
	goto M
P:
	b0 = *J(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = q
	*I(p.Add(a, v(u(d))+4)) = g
	*J(p.Add(a, u(b))) = b0
	bn = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = l
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = ay
	*I(p.Add(a, v(u(b))+12)) = bo
	bp = *I(p.Add(a, v(u(d))+8))
	bq = *I(p.Add(a, v(u(d))+4))
	O = bp
Q:
	if O == bq {
		goto R
	}
	aE = O + -4
	*I(p.Add(a, v(u(d))+8)) = aE
	O = aE
	goto Q
O:
	*I(p.Add(a, v(u(d))+8)) = aB + aC
	goto P
S:
	t = bn
	goto d
R:
	P = *I(p.Add(a, u(d)))
	if P == 0 {
		goto T
	}
	br = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, P, br-P)
	a = m.M
T:
	goto S
u:
	f = *I(p.Add(a, v(u(b))+4))
	aK = *I(p.Add(a, u(b)))
	if f == aK {
		goto U
	}
	ad = h
	ae = f
h:
	aS = -4
	aT = ae + aS
	*I(p.Add(a, v(u(b))+4)) = aT
	aU = Q + aS
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = bI
	h = ad
	Q = aU
	goto t
x:
	T = *I(p.Add(a, u(b)))
	if T == 0 {
		goto V
	}
	by = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, T, by-T)
	a = m.M
V:
	goto b
U:
	r = *I(p.Add(a, v(u(b))+12))
	if u(r) <= u(h) {
		goto W
	}
	U = 2
	bz = base.I32_div_s((r-h)>>(uint(U)%32)+1, U)
	V = h + bz<<(uint(U)%32)
	W = h - f
	aL = V - W
	if h == f {
		goto i
	}
	if W == 0 {
		goto i
	}
	base.MemoryCopy(m, aL, f, W)
i:
	*I(p.Add(a, v(u(b))+8)) = V
	ad = V
	ae = aL
	goto h
W:
	aM = 1
	if r == f {
		goto X
	}
	X = (r - f) >> (uint(aM) % 32)
Y:
	k = Fn37292(m, c+44, X, i(u(X+3)>>2), bs)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	aO = h - f
	Y = f
	Z = aO
	aa = aN
Z:
	if Z == 0 {
		goto aa
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bB
	aP = 4
	Y = Y + aP
	Z = Z + -4
	aa = aa + aP
	goto Z
X:
	X = aM
	goto Y
ab:
	bC = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(b))) = bC
	*I(p.Add(a, u(k))) = aK
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, v(u(b))+8)) = aQ
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(b))+12)) = bD
	bE = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+48)) = f
	*I(p.Add(a, v(u(c))+52)) = h
	*I(p.Add(a, v(u(c))+56)) = r
	bF = *I(p.Add(a, v(u(k))+8))
	bG = *I(p.Add(a, v(u(k))+4))
	ab = bF
ac:
	if ab == bG {
		goto ad
	}
	aR = ab + -4
	*I(p.Add(a, v(u(k))+8)) = aR
	ab = aR
	goto ac
aa:
	*I(p.Add(a, v(u(k))+8)) = aN + aO
	goto ab
ae:
	ad = aQ
	ae = bE
	goto h
ad:
	ac = *I(p.Add(a, u(k)))
	if ac == 0 {
		goto af
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	Fn9018(m, ac, bH-ac)
	a = m.M
af:
	goto ae
ag:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
I:
	ah = *I(p.Add(a, u(b)))
	if ah == 0 {
		goto ah
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, ah, bO-ah)
	a = m.M
ah:
	goto ag
m:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a2 = bS + a0&1023<<2
	goto n
}
func Fn37434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a3, c, ai, aj, ak, a4, a5, al, am, a6, a7, n, o, an, s, w i
	var ao, x, a8, ap, y, e, a9, aq, ba, ar, as, z, A, B, bb, at i
	var bc, bd, C, au, D, be, bf, E, bg, av, aw, b, bh, ax, bi, l i
	var ay, g, q, F, az, bj, G, aA, H, bk, d, bl, aB, aC, K, L i
	var N, bm, aD, bn, bo, bp, bq, O, aE, P, br, t, aF, bs, bt, h i
	var Q, aG, bu, R, aH, aI, bv, bw, bx, S, aJ, T, by, f, aK, r i
	var U, bz, V, W, aL, aM, X, k, bA, aN, aO, Y, Z, aa, bB, aP i
	var bC, aQ, bD, bE, bF, bG, ab, aR, ac, bH, ad, ae, aS, aT, aU, bI i
	var bJ, af, aV, aW, bK, bL, bM, bN, ag, aX, ah, bO, aY, aZ, bP, bQ i
	var a0, a1, bR, bS, a2, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	a3 = m.G0
	c = a3 - 64
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aj = *I(p.Add(a, v(u(l0))+4))
	if ai == aj {
		goto j
	}
	ak = (ai-aj)<<8 + -1
k:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a5 = *I(p.Add(a, v(u(l0))+16))
	if ak-(a4+a5) != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+16))
	if u(al) < 1024 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+16)) = al + -1024
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = am + 4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = a6
	Fn37442(m, l0, c+44)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	aY = c + 44
	aZ = *I(p.Add(a, v(u(l0))+4))
	bP = *I(p.Add(a, v(u(l0))+16))
	bQ = *I(p.Add(a, v(u(l0))+20))
	a0 = bP + bQ
	a1 = aZ + i(u(a0)>>8)&16777212
	bR = *I(p.Add(a, v(u(l0))+8))
	if bR != aZ {
		goto m
	}
	a2 = 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = a2
	*I(p.Add(a, u(aY))) = a1
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4))) = bU
	bV = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bV + 1
	m.G0 = c + 64
	return
j:
	ak = 0
	goto k
l:
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+4))
	an = n - o
	s = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, u(l0)))
	ao = s - w
	if u(ao) <= u(an) {
		goto o
	}
	x = Fn9012(m, 4096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if s == n {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = x
	*I(p.Add(a, v(u(l0))+8)) = n + 4
	goto b
a:
	return
o:
	av = 1
	if s == w {
		goto q
	}
	aw = ao >> (uint(av) % 32)
r:
	b = Fn37443(m, c+24, aw, an>>2, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ax = Fn9012(m, 4096)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1024
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, v(u(c))+12)) = ax
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l == ay {
		goto s
	}
	t = l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ax
	aF = t + 4
	*I(p.Add(a, v(u(b))+8)) = aF
	*I(p.Add(a, v(u(c))+12)) = 0
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	bt = *I(p.Add(a, v(u(l0))+8))
	h = aF
	Q = bt
t:
	aG = *I(p.Add(a, v(u(l0))+4))
	if Q != aG {
		goto u
	}
	b1 = *J(p.Add(a, u(b)))
	bu = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = bu
	*I(p.Add(a, v(u(b))+4)) = aG
	*J(p.Add(a, u(l0))) = b1
	b2 = *J(p.Add(a, v(u(l0))+8))
	b3 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l0))+8)) = b3
	*J(p.Add(a, v(u(b))+8)) = b2
	R = c + 12
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aH
	if aI == aH {
		goto v
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	Fn9018(m, aI, bv<<2)
	a = m.M
v:
	bw = *I(p.Add(a, v(u(b))+8))
	bx = *I(p.Add(a, v(u(b))+4))
	S = bw
w:
	if S == bx {
		goto x
	}
	aJ = S + -4
	*I(p.Add(a, v(u(b))+8)) = aJ
	S = aJ
	goto w
p:
	if o != w {
		E = o
		goto e
	}
	ap = 1
	if n == o {
		goto y
	}
	y = (s - o) >> (uint(ap) % 32)
z:
	e = Fn37443(m, c+44, y, i(u(y+3)>>2), l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, v(u(l0))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	as = ba - aq
	z = aq
	A = as
	B = ar
A:
	if A == 0 {
		goto B
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = bb
	at = 4
	z = z + at
	A = A + -4
	B = B + at
	goto A
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+-4)), 0, 4))) = x
	*I(p.Add(a, v(u(l0))+4)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = x
	Fn37442(m, l0, c+44)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
y:
	y = ap
	goto z
C:
	bW = *J(p.Add(a, u(l0)))
	bX = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(l0))) = bX
	*J(p.Add(a, u(e))) = bW
	bY = *J(p.Add(a, v(u(l0))+8))
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bZ
	*J(p.Add(a, v(u(e))+8)) = bY
	bc = *I(p.Add(a, v(u(e))+8))
	bd = *I(p.Add(a, v(u(e))+4))
	C = bc
D:
	if C == bd {
		goto E
	}
	au = C + -4
	*I(p.Add(a, v(u(e))+8)) = au
	C = au
	goto D
B:
	*I(p.Add(a, v(u(e))+8)) = ar + as
	goto C
F:
	bf = *I(p.Add(a, v(u(l0))+4))
	E = bf
	goto e
E:
	D = *I(p.Add(a, u(e)))
	if D == 0 {
		goto G
	}
	be = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, D, be-D)
	a = m.M
G:
	goto F
q:
	aw = av
	goto r
c:
	bL = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	bN = *I(p.Add(a, v(u(b))+4))
	ag = bM
H:
	if ag == bN {
		goto I
	}
	aX = ag + -4
	*I(p.Add(a, v(u(b))+8)) = aX
	ag = aX
	goto H
f:
	bJ = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = c + 12
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = aV
	if aW == aV {
		goto J
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	Fn9018(m, aW, bK<<2)
	a = m.M
J:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto c
s:
	g = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, u(b)))
	if u(g) <= u(q) {
		goto K
	}
	F = l - g
	az = 2
	bj = base.I32_div_s((g-q)>>(uint(az)%32)+1, i(-2))
	G = g + bj<<(uint(az)%32)
	if l == g {
		goto g
	}
	if F == 0 {
		goto g
	}
	base.MemoryCopy(m, G, g, F)
g:
	*I(p.Add(a, v(u(b))+4)) = G
	t = G + F
	goto d
K:
	aA = 1
	if l == q {
		goto L
	}
	H = (l - q) >> (uint(aA) % 32)
M:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = Fn37443(m, c+44, H, i(u(H)>>2), bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aC = l - g
	K = g
	L = aC
	N = aB
N:
	if L == 0 {
		goto O
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bm
	aD = 4
	K = K + aD
	L = L + -4
	N = N + aD
	goto N
L:
	H = aA
	goto M
P:
	b0 = *J(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = q
	*I(p.Add(a, v(u(d))+4)) = g
	*J(p.Add(a, u(b))) = b0
	bn = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = l
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = ay
	*I(p.Add(a, v(u(b))+12)) = bo
	bp = *I(p.Add(a, v(u(d))+8))
	bq = *I(p.Add(a, v(u(d))+4))
	O = bp
Q:
	if O == bq {
		goto R
	}
	aE = O + -4
	*I(p.Add(a, v(u(d))+8)) = aE
	O = aE
	goto Q
O:
	*I(p.Add(a, v(u(d))+8)) = aB + aC
	goto P
S:
	t = bn
	goto d
R:
	P = *I(p.Add(a, u(d)))
	if P == 0 {
		goto T
	}
	br = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, P, br-P)
	a = m.M
T:
	goto S
u:
	f = *I(p.Add(a, v(u(b))+4))
	aK = *I(p.Add(a, u(b)))
	if f == aK {
		goto U
	}
	ad = h
	ae = f
h:
	aS = -4
	aT = ae + aS
	*I(p.Add(a, v(u(b))+4)) = aT
	aU = Q + aS
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = bI
	h = ad
	Q = aU
	goto t
x:
	T = *I(p.Add(a, u(b)))
	if T == 0 {
		goto V
	}
	by = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, T, by-T)
	a = m.M
V:
	goto b
U:
	r = *I(p.Add(a, v(u(b))+12))
	if u(r) <= u(h) {
		goto W
	}
	U = 2
	bz = base.I32_div_s((r-h)>>(uint(U)%32)+1, U)
	V = h + bz<<(uint(U)%32)
	W = h - f
	aL = V - W
	if h == f {
		goto i
	}
	if W == 0 {
		goto i
	}
	base.MemoryCopy(m, aL, f, W)
i:
	*I(p.Add(a, v(u(b))+8)) = V
	ad = V
	ae = aL
	goto h
W:
	aM = 1
	if r == f {
		goto X
	}
	X = (r - f) >> (uint(aM) % 32)
Y:
	k = Fn37443(m, c+44, X, i(u(X+3)>>2), bs)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	aO = h - f
	Y = f
	Z = aO
	aa = aN
Z:
	if Z == 0 {
		goto aa
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bB
	aP = 4
	Y = Y + aP
	Z = Z + -4
	aa = aa + aP
	goto Z
X:
	X = aM
	goto Y
ab:
	bC = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(b))) = bC
	*I(p.Add(a, u(k))) = aK
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, v(u(b))+8)) = aQ
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(b))+12)) = bD
	bE = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+48)) = f
	*I(p.Add(a, v(u(c))+52)) = h
	*I(p.Add(a, v(u(c))+56)) = r
	bF = *I(p.Add(a, v(u(k))+8))
	bG = *I(p.Add(a, v(u(k))+4))
	ab = bF
ac:
	if ab == bG {
		goto ad
	}
	aR = ab + -4
	*I(p.Add(a, v(u(k))+8)) = aR
	ab = aR
	goto ac
aa:
	*I(p.Add(a, v(u(k))+8)) = aN + aO
	goto ab
ae:
	ad = aQ
	ae = bE
	goto h
ad:
	ac = *I(p.Add(a, u(k)))
	if ac == 0 {
		goto af
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	Fn9018(m, ac, bH-ac)
	a = m.M
af:
	goto ae
ag:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
I:
	ah = *I(p.Add(a, u(b)))
	if ah == 0 {
		goto ah
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, ah, bO-ah)
	a = m.M
ah:
	goto ag
m:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a2 = bS + a0&1023<<2
	goto n
}
func Fn41393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bG, b, Q, ah, ai, aj, ak, bH, bI, bJ, bK, al, am, an, bL, ao i
	var bM, ap, t, w, aq, ar, as, bN, bO, at, au, av, bP, bQ, bR, bS i
	var x, bT, g, y, aw, z, ax, ay, az, aA, aB, aC, bU, aD, aE, bV i
	var aF, bW, aG, n, h, o, aH, bX, bY, bZ, aI, b0, b1, b2, b3, b4 i
	var b5, aJ, aK, b6, aL, b7, aM, aN, b8, aO, b9, aP, aQ, A, B, aR i
	var ca, d, cb, cc, cd, ce, cf, cg, aS, aT, ch, aU, ci, aV, cj, aW i
	var aX, ck, aY, cl, aZ, a0, C, D, E, a1, cm, c, cn, co, cp, cq i
	var cr, cs, ct, cu, a2, cv, a3, a4, cw, q, k, r, a5, cx, cy, cz i
	var a6, cA, cB, cC, cD, cE, cF, F, cG, R, cH, cI, G, a7, a8, a9 i
	var cJ, ba, bb, bc, bd, cK, be, bf, bg, bh, cL, H, l, cM, K, bi i
	var bj, bk, cN, cO, bl, bm, bn, cP, cQ, cR, cS, L, S, bo, cT, cU i
	var e, s, T, bp, bq, cV, cW, br, cX, N, bs, bt, U, bu, bv, cY i
	var cZ, bw, bx, c0, c1, c2, c3, O, c4, P, by, c5, V, bz, c6, c7 i
	var bA, c8, W, X, Y, c9, bB, f i
	var da, db, dc, dd, de, df, dg, dh, bC, di, dj, dk, dl, dm, bD, dn j
	var do, dp, Z, aa, ab, dq, dr, ds, dt, bE, du, dv, dw, dx, ac, ad j
	var ae, af, dy, dz, dA, bF, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK j
	var ag j
	_, _, _, _, _, _, _, _ = bU, b6, b7, ch, ci, cj, cv, cw
	bG = m.G0
	b = bG - 432
	m.G0 = b
	Q = 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ah != ai {
		goto m
	}
	al = 0
n:
	switch al {
	case 0, 1:
		f = Q
		goto a
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	a2 = b + 328
	dy = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = dy
	cv = Fn33034(m, a2, 2)
	a = m.M
	dz = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = dz
	a3 = 1
	a4 = b + 312
	dA = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8))) = dA
	cw = Fn33034(m, a4, a3)
	a = m.M
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8)))
	*J(p.Add(a, v(u(b))+304)) = bF
	dB = *J(p.Add(a, v(u(b))+320))
	*J(p.Add(a, v(u(b))+24)) = dB
	dC = *J(p.Add(a, v(u(b))+312))
	*J(p.Add(a, v(u(b))+16)) = dC
	*J(p.Add(a, v(u(b))+8)) = bF
	q = b + 24
	k = b + 16
	r = b + 8
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	cy = Fn41388(m, a5, cx)
	a = m.M
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	a6 = Fn41388(m, cz, a5)
	a = m.M
	if cy != 0 {
		goto s
	}
	if a6 == 0 {
		goto b
	}
	Fn33021(m, k, r)
	a = m.M
	cA = *I(p.Add(a, v(u(k))+4))
	cB = *I(p.Add(a, v(u(q))+4))
	cC = Fn41388(m, cA, cB)
	a = m.M
	if cC == 0 {
		goto b
	}
	Fn33021(m, q, k)
	a = m.M
i:
	dD = *J(p.Add(a, v(u(b))+328))
	*J(p.Add(a, v(u(b))+296)) = dD
	F = b + 296
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	R = *I(p.Add(a, u(F)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cI = base.I32_div_s(cG-cH, i(168))
	G = cI + 1
	if G < 1 {
		goto t
	}
	a7 = 24
	a8 = base.I32_div_u_s(G, a7)
	a9 = R + a8<<2
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	be = cJ + (G-a8*a7)*168
	bf = a9
u:
	*I(p.Add(a, v(u(F))+4)) = be
	*I(p.Add(a, u(F))) = bf
	bg = b + 152
	bh = b + 136
	cL = *I(p.Add(a, v(u(b))+300))
	H = 0
	l = cL
j:
	cM = *I(p.Add(a, v(u(l1))+4))
	if l == cM {
		f = a3
		goto a
	}
	K = *I(p.Add(a, v(u(b))+332))
	bi = 44
	bj = l + bi
	bk = K + bi
	cN = Fn29683(m, bj, bk)
	a = m.M
	if cN == 0 {
		goto v
	}
	L = 1
e:
	if L == 0 {
		W = H
		goto k
	}
	S = *I(p.Add(a, v(u(b))+300))
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = dE
	bo = b + 144
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(S+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8))) = dF
	*I(p.Add(a, v(u(b))+128)) = 10841392
	base.MemoryCopy(m, bg, S+24, i(144))
	cT = *I(p.Add(a, v(u(b))+332))
	cU = *I(p.Add(a, v(u(b))+328))
	dG = *J(p.Add(a, v(u(b))+296))
	*J(p.Add(a, v(u(b))+328)) = dG
	e = cT
	s = cU
w:
	T = *I(p.Add(a, v(u(b))+332))
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8))) = dH
	bp = 16
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(e+bp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T+bp)), 0, 8))) = dI
	bq = 24
	base.MemoryCopy(m, T+bq, e+bq, i(144))
	*I(p.Add(a, v(u(b))+332)) = e
	*I(p.Add(a, v(u(b))+328)) = s
	cV = *I(p.Add(a, v(u(l0))+4))
	if e == cV {
		P = e
		goto x
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if e != cW {
		N = e
		bs = s
		goto y
	}
	br = s + -4
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	N = cX + 4032
	bs = br
y:
	bt = b + 128
	U = N + -168
	bu = b + 172
	bv = N + -124
	cY = Fn29683(m, bu, bv)
	a = m.M
	if cY == 0 {
		goto z
	}
	O = 1
f:
	if O != 0 {
		e = U
		s = bs
		goto w
	}
	c4 = *I(p.Add(a, v(u(b))+332))
	P = c4
x:
	dJ = *J(p.Add(a, u(bh)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = dJ
	dK = *J(p.Add(a, u(bo)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+16)), 0, 8))) = dK
	base.MemoryCopy(m, P+24, bg, i(144))
	by = H + 1
	if by != 8 {
		W = by
		goto k
	}
	c5 = *I(p.Add(a, v(u(b))+300))
	V = c5 + 168
	*I(p.Add(a, v(u(b))+300)) = V
	bz = *I(p.Add(a, v(u(b))+296))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if V-c6 != 4032 {
		bA = V
		goto A
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	bA = c7
A:
	c8 = *I(p.Add(a, v(u(l1))+4))
	f = base.B2i32(bA == c8)
a:
	m.G0 = b + 432
	return f
r:
	dq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = dq
	aS = 1
	aT = b + 360
	dr = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = dr
	ch = Fn33034(m, aT, aS)
	a = m.M
	aU = b + 352
	ds = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = ds
	ci = Fn33034(m, aU, 2)
	a = m.M
	aV = b + 344
	dt = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = dt
	cj = Fn33034(m, aV, 3)
	a = m.M
	aW = *I(p.Add(a, v(u(l1))+4))
	aX = *I(p.Add(a, u(l1)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if aW != ck {
		aZ = aW
		goto B
	}
	aY = aX + -4
	*I(p.Add(a, u(l1))) = aY
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	aZ = cl + 4032
B:
	*I(p.Add(a, v(u(l1))+4)) = aZ + -168
	bE = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+336)) = bE
	du = *J(p.Add(a, v(u(b))+368))
	*J(p.Add(a, v(u(b))+120)) = du
	dv = *J(p.Add(a, v(u(b))+360))
	*J(p.Add(a, v(u(b))+112)) = dv
	dw = *J(p.Add(a, v(u(b))+352))
	*J(p.Add(a, v(u(b))+104)) = dw
	dx = *J(p.Add(a, v(u(b))+344))
	*J(p.Add(a, v(u(b))+96)) = dx
	*J(p.Add(a, v(u(b))+88)) = bE
	a0 = b + 120
	C = b + 112
	D = b + 104
	E = b + 96
	a1 = b + 88
	cm = m.G0
	c = cm - 64
	m.G0 = c
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = af
	*J(p.Add(a, u(c))) = ae
	*J(p.Add(a, v(u(c))+24)) = ac
	*J(p.Add(a, v(u(c))+8)) = ad
	*J(p.Add(a, v(u(c))+48)) = af
	*J(p.Add(a, v(u(c))+40)) = ad
	*J(p.Add(a, v(u(c))+32)) = ae
	Fn41389(m, c+24, c+16, c+8, c)
	a = m.M
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	co = Fn41388(m, cn, base.I32_wrap_i64(j(v(ae)>>32)))
	a = m.M
	if co == 0 {
		goto c
	}
	Fn33021(m, E, a1)
	a = m.M
	cp = *I(p.Add(a, v(u(E))+4))
	cq = Fn41388(m, cp, base.I32_wrap_i64(j(v(ad)>>32)))
	a = m.M
	if cq == 0 {
		goto c
	}
	Fn33021(m, D, E)
	a = m.M
	cr = *I(p.Add(a, v(u(D))+4))
	cs = Fn41388(m, cr, base.I32_wrap_i64(j(v(af)>>32)))
	a = m.M
	if cs == 0 {
		goto c
	}
	Fn33021(m, C, D)
	a = m.M
	ct = *I(p.Add(a, v(u(C))+4))
	cu = Fn41388(m, ct, base.I32_wrap_i64(j(v(ac)>>32)))
	a = m.M
	if cu == 0 {
		goto c
	}
	Fn33021(m, a0, C)
	a = m.M
c:
	m.G0 = c + 64
	f = aS
	goto a
q:
	dk = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 8))) = dk
	aJ = 1
	aK = b + 392
	dl = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = dl
	b6 = Fn33034(m, aK, aJ)
	a = m.M
	aL = b + 384
	dm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = dm
	b7 = Fn33034(m, aL, 2)
	a = m.M
	aM = *I(p.Add(a, v(u(l1))+4))
	aN = *I(p.Add(a, u(l1)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if aM != b8 {
		aP = aM
		goto C
	}
	aO = aN + -4
	*I(p.Add(a, u(l1))) = aO
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = b9 + 4032
C:
	*I(p.Add(a, v(u(l1))+4)) = aP + -168
	bD = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+376)) = bD
	dn = *J(p.Add(a, v(u(b))+400))
	*J(p.Add(a, v(u(b))+80)) = dn
	do = *J(p.Add(a, v(u(b))+392))
	*J(p.Add(a, v(u(b))+72)) = do
	dp = *J(p.Add(a, v(u(b))+384))
	*J(p.Add(a, v(u(b))+64)) = dp
	*J(p.Add(a, v(u(b))+56)) = bD
	aQ = b + 80
	A = b + 72
	B = b + 64
	aR = b + 56
	ca = m.G0
	d = ca - 48
	m.G0 = d
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, v(u(d))+8)) = ab
	*J(p.Add(a, v(u(d))+16)) = Z
	*J(p.Add(a, u(d))) = aa
	*J(p.Add(a, v(u(d))+32)) = ab
	*J(p.Add(a, v(u(d))+24)) = aa
	Fn41392(m, d+16, d+8, d)
	a = m.M
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	cc = Fn41388(m, cb, base.I32_wrap_i64(j(v(aa)>>32)))
	a = m.M
	if cc == 0 {
		goto g
	}
	Fn33021(m, B, aR)
	a = m.M
	cd = *I(p.Add(a, v(u(B))+4))
	ce = Fn41388(m, cd, base.I32_wrap_i64(j(v(ab)>>32)))
	a = m.M
	if ce == 0 {
		goto g
	}
	Fn33021(m, A, B)
	a = m.M
	cf = *I(p.Add(a, v(u(A))+4))
	cg = Fn41388(m, cf, base.I32_wrap_i64(j(v(Z)>>32)))
	a = m.M
	if cg == 0 {
		goto g
	}
	Fn33021(m, aQ, A)
	a = m.M
g:
	m.G0 = d + 48
	f = aJ
	goto a
p:
	dg = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 8))) = dg
	aB = 1
	aC = b + 416
	dh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = dh
	bU = Fn33034(m, aC, aB)
	a = m.M
	aD = *I(p.Add(a, v(u(l1))+4))
	aE = *I(p.Add(a, u(l1)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if aD != bV {
		aG = aD
		goto D
	}
	aF = aE + -4
	*I(p.Add(a, u(l1))) = aF
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = bW + 4032
D:
	*I(p.Add(a, v(u(l1))+4)) = aG + -168
	bC = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+408)) = bC
	di = *J(p.Add(a, v(u(b))+424))
	*J(p.Add(a, v(u(b))+48)) = di
	dj = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, v(u(b))+40)) = dj
	*J(p.Add(a, v(u(b))+32)) = bC
	n = b + 48
	h = b + 40
	o = b + 32
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bY = Fn41388(m, aH, bX)
	a = m.M
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aI = Fn41388(m, bZ, aH)
	a = m.M
	if bY != 0 {
		goto E
	}
	if aI == 0 {
		goto d
	}
	Fn33021(m, h, o)
	a = m.M
	b0 = *I(p.Add(a, v(u(h))+4))
	b1 = *I(p.Add(a, v(u(n))+4))
	b2 = Fn41388(m, b0, b1)
	a = m.M
	if b2 == 0 {
		goto d
	}
	Fn33021(m, n, h)
	a = m.M
l:
	f = aB
	goto a
o:
	am = *I(p.Add(a, v(u(l1))+4))
	an = *I(p.Add(a, u(l1)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if am != bL {
		ap = am
		goto F
	}
	ao = an + -4
	*I(p.Add(a, u(l1))) = ao
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = bM + 4032
F:
	*I(p.Add(a, v(u(l1))+4)) = ap + -168
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l0))+4))
	aq = 44
	ar = t + aq
	as = w + aq
	bN = Fn29683(m, ar, as)
	a = m.M
	if bN == 0 {
		goto G
	}
	x = 1
h:
	if x == 0 {
		f = Q
		goto a
	}
	bT = m.G0
	g = bT - 176
	m.G0 = g
	y = *I(p.Add(a, v(u(l1))+4))
	aw = g + 168
	z = *I(p.Add(a, v(u(l0))+4))
	ax = z + 16
	da = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = da
	db = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = db
	ay = z + 24
	base.MemoryCopy(m, g+8, ay, i(144))
	az = y + 16
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(ax))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(z))+8)) = dd
	aA = y + 24
	base.MemoryCopy(m, ay, aA, i(144))
	de = *J(p.Add(a, u(aw)))
	*J(p.Add(a, u(az))) = de
	df = *J(p.Add(a, v(u(g))+160))
	*J(p.Add(a, v(u(y))+8)) = df
	base.MemoryCopy(m, aA, g+8, i(144))
	m.G0 = g + 176
	f = Q
	goto a
m:
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bI = base.I32_div_s(ah-bH, i(168))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bK = base.I32_div_s(ai-bJ, i(-168))
	al = i(u(aj-ak)>>2)*24 + bI + bK
	goto n
G:
	bO = Fn29684(m, ar, as)
	a = m.M
	if bO == 0 {
		x = 0
		goto h
	}
	at = 64
	au = t + at
	av = w + at
	bP = Fn29687(m, au, av)
	a = m.M
	if bP == 0 {
		goto H
	}
	bQ = Fn29296(m, t, w)
	a = m.M
	if bQ != 0 {
		bR = Fn33038(m, 18368308, t, w)
		a = m.M
		x = bR
		goto h
	}
H:
	bS = Fn29606(m, au, av)
	a = m.M
	x = bS
	goto h
d:
	goto l
E:
	if aI != 0 {
		Fn33021(m, n, o)
		a = m.M
		goto l
	}
	Fn33021(m, n, h)
	a = m.M
	b3 = *I(p.Add(a, v(u(o))+4))
	b4 = *I(p.Add(a, v(u(h))+4))
	b5 = Fn41388(m, b3, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	Fn33021(m, h, o)
	a = m.M
	goto d
b:
	goto i
s:
	if a6 != 0 {
		Fn33021(m, q, r)
		a = m.M
		goto i
	}
	Fn33021(m, q, k)
	a = m.M
	cD = *I(p.Add(a, v(u(r))+4))
	cE = *I(p.Add(a, v(u(k))+4))
	cF = Fn41388(m, cD, cE)
	a = m.M
	if cF == 0 {
		goto b
	}
	Fn33021(m, k, r)
	a = m.M
	goto b
t:
	ba = 23 - G
	bb = 24
	bc = base.I32_div_u_s(ba, bb)
	bd = R - bc<<2
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = (bc*bb-ba)*168 + cK + 3864
	bf = bd
	goto u
k:
	ag = *J(p.Add(a, v(u(b))+296))
	*J(p.Add(a, v(u(b))+328)) = ag
	X = base.I32_wrap_i64(j(v(ag)>>32)) + 168
	*I(p.Add(a, v(u(b))+300)) = X
	Y = base.I32_wrap_i64(ag)
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X-c9 != 4032 {
		H = W
		l = X
		goto j
	}
	*I(p.Add(a, v(u(b))+296)) = Y + 4
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, v(u(b))+300)) = bB
	H = W
	l = bB
	goto j
v:
	cO = Fn29684(m, bj, bk)
	a = m.M
	if cO == 0 {
		L = 0
		goto e
	}
	bl = 64
	bm = l + bl
	bn = K + bl
	cP = Fn29687(m, bm, bn)
	a = m.M
	if cP == 0 {
		goto I
	}
	cQ = Fn29296(m, l, K)
	a = m.M
	if cQ != 0 {
		cR = Fn33038(m, 18368308, l, K)
		a = m.M
		L = cR
		goto e
	}
I:
	cS = Fn29606(m, bm, bn)
	a = m.M
	L = cS
	goto e
z:
	cZ = Fn29684(m, bu, bv)
	a = m.M
	if cZ == 0 {
		O = 0
		goto f
	}
	bw = b + 192
	bx = N + -104
	c0 = Fn29687(m, bw, bx)
	a = m.M
	if c0 == 0 {
		goto J
	}
	c1 = Fn29296(m, bt, U)
	a = m.M
	if c1 != 0 {
		c2 = Fn33038(m, 18368308, bt, U)
		a = m.M
		O = c2
		goto f
	}
J:
	c3 = Fn29606(m, bw, bx)
	a = m.M
	O = c3
	goto f
}
func Fn41680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, f, ad, g, k, r, aQ, aR, aS, ae, aT, af, ag, aU, G i
	var aV, l, s, aW, aX, ah, K, L, aY, ai, aj, aZ, N, O, P, ak i
	var al, a0, a1, am, n, Q, an, ao, ap, a2, a3, t, a4, a5, R, aq i
	var ar, a6, a7, a8, as, S, a9, at, ba, A, au, bb, bc, bd, C, T i
	var w, U, be, bf, bg, bh, bi, bj, av, o, V, aw, ax, ay, bk, bl i
	var x, bm, bn, W, az, aA, bo, bp, bq, aB, X, br, aC, bs, Y, aD i
	var bt, bu, bv, E, y, Z, aa, bw, bx, by, bz, bA, bB, z, bC, e i
	var bD, aE, bE, bF, bG, ab, aF, bH, F, bI, aG, aH, bJ, bK, aI, aJ i
	var aK, bL, bM, aL, aM, bN, ac, aN, q i
	var bO, bP, bQ, bR, bS, bT, bU, bV d
	var aO, bW, bX, bY, bZ, b0 j
	_, _, _ = bD, bF, bI
	aP = m.G0
	c = aP - 352
	m.G0 = c
	f = 1
	ad = 24
	g = l1 + ad
	k = l2 + ad
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(bO, bP) != 0 {
		r = f
		goto b
	}
	bQ = *D(p.Add(a, v(u(g))+8))
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	if base.F64_gt(bQ, bR) != 0 {
		r = f
		goto b
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	bT = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(bS, bT) != 0 {
		r = f
		goto b
	}
	bU = *D(p.Add(a, v(u(g))+16))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	if base.F64_gt(bU, bV) != 0 {
		r = f
		goto b
	}
	r = 0
b:
	if r != 0 {
		q = f
		goto a
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if aQ&1 != 0 {
		q = f
		goto a
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aR&1 != 0 {
		q = f
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aT = *I(p.Add(a, v(u(l1))+12))
	af = ae + aT*44
	ag = *I(p.Add(a, v(u(l1))+16))
	if -1 < ag {
		goto f
	}
	G = af + 4
g:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+8))
	aW = *I(p.Add(a, v(u(l0))+4))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	ah = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = K
	L = *I(p.Add(a, v(u(G))+4))
	*I(p.Add(a, v(u(c))+344)) = L
	aY = *I(p.Add(a, v(u(l2))+12))
	ai = ae + aY*44
	aj = *I(p.Add(a, v(u(l2))+16))
	if -1 < aj {
		goto h
	}
	N = ai + 4
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, v(u(c))+340)) = O
	P = *I(p.Add(a, v(u(N))+4))
	*I(p.Add(a, v(u(c))+336)) = P
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+332)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+328)) = a1
	am = c + 344
	n = c + 324
	Q = c + 320
	an = c + 316
	ao = c + 332
	ap = c + 328
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+72))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = a2 + a3*t
	a4 = *I(p.Add(a, u(am)))
	a5 = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = a4 + a5*t + t
	R = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
j:
	ar = *I(p.Add(a, u(n)))
	a6 = *I(p.Add(a, u(an)))
	if ar == a6 {
		as = aq
		goto k
	}
	a7 = Fn30875(m, al, ar, l1+t, k, s)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(Q)))
	as = a8
k:
	*I(p.Add(a, u(n))) = as
	A = 1
	*B(p.Add(a, v(u(c))+312)) = b(A)
	*I(p.Add(a, v(u(c))+308)) = K
	*I(p.Add(a, v(u(c))+304)) = L
	au = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = au
	Fn29670(m, c+300, A)
	a = m.M
	Fn29670(m, c+300, 1)
	a = m.M
	bb = *I(p.Add(a, v(u(c))+328))
	bc = *I(p.Add(a, v(u(c))+332))
	bd = *I(p.Add(a, v(u(c))+316))
	C = au
	T = bb
	w = bc
m:
	U = C + 24
	if U == bd {
		q = A
		goto a
	}
	be = Fn30875(m, 0-al, C, g, k, s)
	a = m.M
	if be != 0 {
		q = A
		goto a
	}
	bf = 0
	*B(p.Add(a, v(u(c))+296)) = b(bf)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = L
	bh = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = bh
	*I(p.Add(a, v(u(c))+276)) = U
	*I(p.Add(a, v(u(c))+272)) = C
	*I(p.Add(a, v(u(c))+268)) = w
	*I(p.Add(a, v(u(c))+264)) = l1
	bi = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+260)) = bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+256)) = bj
	av = c + 336
	o = c + 252
	V = c + 248
	aw = c + 244
	ax = c + 260
	ay = c + 256
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bl = *I(p.Add(a, v(u(l2))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bk + bl*x
	bm = *I(p.Add(a, u(av)))
	bn = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = bm + bn*x + x
	W = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = W + x
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = W
	az = W
n:
	aA = *I(p.Add(a, u(o)))
	bo = *I(p.Add(a, u(aw)))
	if aA == bo {
		aB = az
		goto o
	}
	bp = Fn30875(m, ak, aA, l2+x, g, s)
	a = m.M
	if bp != 0 {
		goto p
	}
	bq = *I(p.Add(a, u(V)))
	aB = bq
o:
	*I(p.Add(a, u(o))) = aB
	Y = 1
	*B(p.Add(a, v(u(c))+240)) = b(Y)
	*I(p.Add(a, v(u(c))+236)) = O
	*I(p.Add(a, v(u(c))+232)) = P
	aD = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = aD
	Fn29670(m, c+228, Y)
	a = m.M
	Fn29670(m, c+228, 1)
	a = m.M
	bt = *I(p.Add(a, v(u(c))+256))
	bu = *I(p.Add(a, v(u(c))+260))
	bv = *I(p.Add(a, v(u(c))+244))
	E = aD
	y = bu
	Z = bt + -1
q:
	aa = E + 24
	if aa == bv {
		goto d
	}
	bw = Fn30875(m, 0-ak, E, k, g, s)
	a = m.M
	if bw != 0 {
		goto d
	}
	bx = *I(p.Add(a, v(u(l1))+12))
	by = *I(p.Add(a, v(u(l2))+12))
	if bx != by {
		goto c
	}
	bz = *I(p.Add(a, v(u(l1))+16))
	bA = *I(p.Add(a, v(u(l2))+16))
	if bz != bA {
		goto c
	}
	if aX&1 == 0 {
		goto c
	}
	if T == Z {
		goto e
	}
	if w != 0 {
		goto c
	}
	bB = *I(p.Add(a, v(u(l1))+84))
	if bB+-2 <= y {
		goto e
	}
c:
	z = 0
	*B(p.Add(a, v(u(c))+224)) = b(z)
	*B(p.Add(a, v(u(c))+220)) = b(z)
	*I(p.Add(a, v(u(c))+216)) = O
	*I(p.Add(a, v(u(c))+212)) = P
	bC = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bC
	*I(p.Add(a, v(u(c))+204)) = aa
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = y
	*I(p.Add(a, v(u(c))+192)) = l2
	e = c + 40
	aO = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aO
	*J(p.Add(a, v(u(e))+8)) = aO
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 2))) = h(z)
	*I(p.Add(a, v(u(e))+32)) = -1
	*B(p.Add(a, v(u(e))+28)) = b(z)
	*I(p.Add(a, v(u(e))+24)) = z
	*I(p.Add(a, u(e))) = 10841320
	bD = Fn31732(m, c+80)
	a = m.M
	aE = -1
	*I(p.Add(a, v(u(c))+100)) = aE
	*I(p.Add(a, v(u(c))+96)) = w
	*I(p.Add(a, v(u(c))+84)) = ah
	*I(p.Add(a, v(u(c))+156)) = aE
	*I(p.Add(a, v(u(c))+152)) = y
	*I(p.Add(a, v(u(c))+140)) = ah
	bW = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+88)) = bW
	bX = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+144)) = bX
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	bF = Fn31729(m, c+264, c+192, e, aW, s, l)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto r
	}
	ab = 16
	aF = c + ab
	bH = m.G0
	F = bH - ab
	m.G0 = F
	Fn31705(m, F+8, l)
	a = m.M
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = bY
	bI = Fn31744(m, aF, bE)
	a = m.M
	m.G0 = F + ab
	aG = c + 8
	aH = *I(p.Add(a, v(u(l))+4))
	bJ = *I(p.Add(a, v(u(l))+16))
	bK = *I(p.Add(a, v(u(l))+20))
	aI = bJ + bK
	aJ = base.I32_div_u_s(aI, i(26))
	aK = aH + aJ<<2
	bL = *I(p.Add(a, v(u(l))+8))
	if bL != aH {
		goto s
	}
	aL = 0
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = aL
	*I(p.Add(a, u(aG))) = aK
	bZ = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+24)) = bZ
	b0 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+32)) = b0
	aM = Fn31743(m, c+24)
	a = m.M
	if aM == 0 {
		goto u
	}
	bN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))) = b(bN)
u:
	if aM != 0 {
		goto v
	}
e:
	ac = 1
	Fn29670(m, c+228, ac)
	a = m.M
	E = aa
	y = y + ac
	Z = Z + ac
	goto q
a:
	m.G0 = c + 352
	return q
f:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4)))
	G = aU + ag*24
	goto g
h:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	N = aZ + aj*24
	goto i
l:
	S = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = S + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = a9 + at
	*I(p.Add(a, u(Q))) = S
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = ba + at
	aq = S
	goto j
v:
	q = 0
	goto a
p:
	X = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = X + 24
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(ax))) = br + aC
	*I(p.Add(a, u(V))) = X
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, u(ay))) = bs + aC
	az = X
	goto n
d:
	aN = 1
	Fn29670(m, c+300, aN)
	a = m.M
	C = U
	T = T + Y
	w = w + aN
	goto m
r:
	return 0
s:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aL = bM + (aI-aJ*26)*152
	goto t
}
func Fn43644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, aq, d, ar, as, at, au, av, aw, l, ax, z, A, C, ay, az i
	var n, D, E, F, aA, aB, G, aC, aD, o, aE, e, aF, aG, aH, aI i
	var aJ, aK, q, K, g, L, aL, N, O, P, aM, aN, aO, f, Q, R i
	var aP, aQ, T, aR, W, r, X, c, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, Y, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, Z, bl, bm, bn, bo, bp, bq, br, aa, bs i
	var bt, bu, bv, ab, bw, bx, by, ac, bz, bA, bB, bC, s, bD, bE, h i
	var bF, bG, bH, ad i
	var bI, ae, af, ag, bJ, bK, bL, bM, t, ah, ai, aj, ak, bN, bO, bP j
	var bQ, w, al, am, an, x, bR, bS, bT, ao, bU, ap, bV, bW, bX, bY j
	var bZ j
	_, _ = az, aF
	y = 0
	aq = m.G0
	d = aq - 544
	m.G0 = d
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if ar&4 == y {
		ad = y
		goto i
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if as != 2 {
		goto j
	}
	at = *I(p.Add(a, v(u(l0))+104))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = *I(p.Add(a, v(u(l0))+56))
	aw = *I(p.Add(a, v(u(l0))+84))
	ae = base.I64_extend_i32_s(au + av - aw)
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	af = 1
	ag = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(18379824), 8))), base.Ui64(af)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 280, 8))) = ag + af
	bJ = *J(p.Add(a, v(u(l))+272))
	if bJ != 0 {
		goto l
	}
	*J(p.Add(a, v(u(l))+272)) = ag
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10996884
	ax = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18377256, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = z
	A = *I(p.Add(a, k[30]))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(base.B2i32(A != ax))
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = C
	*I(p.Add(a, v(u(d))+12)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = 0
	*J(p.Add(a, v(u(d))+48)) = 0
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*U(p.Add(a, v(u(d))+20)) = u(bK)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6280, 4)))
	if u(ay+-1) < 2 {
		h = 1
		goto c
	}
	az = 18379808
	n = *I(p.Add(a, v(u(l1))+v(k[31])))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 280, 8)))
	bM = *J(p.Add(a, base.MemoryEA(m, 18379808, 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+528)), 0, 8))) = bL - bM
	t = *J(p.Add(a, v(u(n))+272))
	ah = *J(p.Add(a, base.MemoryEA(m, 18379808, 32, 8)))
	if ah < t {
		goto m
	}
	ai = ah
n:
	aj = *J(p.Add(a, k[32]))
	if aj < t {
		goto o
	}
	ak = 0
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+520)), 0, 8))) = ak
	D = *I(p.Add(a, v(u(l1))+1024))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	F = E + -36
	if 15 < u(F) {
		goto q
	}
	if i(1)<<(uint(F)%32)&33295 != 0 {
		goto d
	}
q:
	if E != 3 {
		G = 0
		goto r
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1048, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 138, 1))))
	G = aB & 1
r:
	if l4 != 0 {
		goto d
	}
	if G == 0 {
		goto s
	}
d:
	bN = *J(p.Add(a, v(u(n))+280))
	*J(p.Add(a, k[33])) = bN
s:
	Fn45049(m, 18379760, l1, d+528, d+520)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(l1))+v(k[31])))
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 272, 8))) = 0
	o = d + 64
	aE = m.G0
	e = aE - 16
	m.G0 = e
	if o == 0 {
		goto t
	}
	aF = Fn9092(m, 0, e)
	a = m.M
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bO
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aH = base.I32_div_s(aG, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.I64_extend_i32_s(aH)
t:
	m.G0 = e + 16
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	w = bP*1000000 + bQ
	al = *J(p.Add(a, v(u(l1))+1896))
	if al != 36028797018963968 {
		goto u
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if aI != 0 {
		x = 0
		goto e
	}
	aJ = i(*B(p.Add(a, v(u(l1))+1784)))
	if aJ&1 != 0 {
		goto v
	}
	am = w
w:
	aK = *I(p.Add(a, v(u(l1))+1180))
	if aK != 0 {
		goto x
	}
	an = w
y:
	x = an
e:
	q = 0
	K = 17818768
	g = q
z:
	L = Fn9460(m, K, d+64, 10)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if 255 < u(L) {
		f = q
		goto f
	}
	N = *I(p.Add(a, v(u(d))+64))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if g != 0 {
		goto A
	}
	if O&255 != 46 {
		f = q
		goto f
	}
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(d+541+g)), 0, 1))) = b(L)
	P = g + 1
	if P != 3 {
		K = N + base.B2i32(O&255 == 46)
		g = P
		goto z
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 542, 1))))
	aN = i(*B(p.Add(a, v(u(d))+541)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 543, 1))))
	f = aM*100 + aN*10000 + aO
f:
	Q = 999999
	*I(p.Add(a, v(u(l1))+1940)) = Q
	R = *I(p.Add(a, v(u(l1))+1936))
	if R != Q {
		goto B
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if aP != 0 {
		r = 0
		goto g
	}
	aQ = i(*B(p.Add(a, v(u(l1))+1784)))
	if aQ&1 != 0 {
		goto C
	}
	T = f
D:
	aR = *I(p.Add(a, v(u(l1))+1180))
	if aR != 0 {
		goto E
	}
	W = f
F:
	r = W
g:
	X = i(*H(p.Add(a, v(u(l0))+32)))
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 8)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 8)))
	c = Fn44328(m, d+64, l1, X&1, bR, bS, base.B2i32(X&48 != 32), x, w, r, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(l0))+152))
	if aT != 2 {
		goto G
	}
	aU = *I(p.Add(a, v(u(l0))+104))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aW = *I(p.Add(a, v(u(l0))+56))
	aX = *I(p.Add(a, v(u(l0))+84))
	ao = base.I64_extend_i32_s(aV + aW - aX)
H:
	aY = *I(p.Add(a, v(u(l0))+16))
	Fn44356(m, c, ao, base.B2i32(A != 0), aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn43616(m, c+224, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto h
	}
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if a2 == 1 {
		goto I
	}
	a3 = *I(p.Add(a, v(u(l0))+152))
	if a3 != 2 {
		goto J
	}
	a4 = *I(p.Add(a, v(u(l0))+104))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l0))+56))
	a7 = *I(p.Add(a, v(u(l0))+84))
	ap = base.I64_extend_i32_s(a5 + a6 - a7)
K:
	if ap == 0 {
		goto L
	}
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 541, 1))) = b(a8)
	Y = Fn43609(m, l0+48, d, d+541)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = i(*B(p.Add(a, v(u(d))+541)))
	if Y&ba != 1 {
		goto M
	}
	Fn43645(m, 18376512)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
M:
	if Y != 0 {
		goto N
	}
L:
	bc = *I(p.Add(a, k[34]))
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 8)))
	Fn24158(m, l1, 18376548, bV)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
I:
	be = *I(p.Add(a, v(u(l0))+28))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	bX = j(*U(p.Add(a, v(u(l0))+20)))
	bY = j(*U(p.Add(a, v(u(l0))+24)))
	bf = *I(p.Add(a, k[35]))
	Fn43858(m, 18379904, 1, be, l1+6544, bW, bX, bY, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < bw {
		goto O
	}
	bx = *I(p.Add(a, v(u(c))+440))
	by = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, bx, by&2147483647)
	a = m.M
O:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	ac = *I(p.Add(a, v(u(c))+228))
	if ac == 0 {
		goto P
	}
	bz = i(*B(p.Add(a, v(u(c))+232)))
	if bz != 1 {
		goto Q
	}
	Fn9058(m, ac)
	a = m.M
Q:
	*I(p.Add(a, v(u(c))+228)) = 0
P:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bA = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bA {
		goto R
	}
	bB = *I(p.Add(a, v(u(c))+192))
	bC = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
R:
	s = 0
	bD = i(*B(p.Add(a, v(u(l0))+32)))
	if bD&8 == s {
		h = s
		goto c
	}
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bE)
	h = s
c:
	bF = *I(p.Add(a, u(l0)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	m.T0[bG].(func(*base.Module, i))(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ae
	ad = h
i:
	m.G0 = d + 544
	return ad
j:
	bI = *J(p.Add(a, v(u(l0))+64))
	ae = bI
	goto k
m:
	ai = t
	goto n
o:
	ak = ai - aj
	goto p
b:
	return 0
u:
	*J(p.Add(a, v(u(l1))+1896)) = 36028797018963968
	x = al
	goto e
v:
	am = 0
	goto w
x:
	an = am
	goto y
B:
	*I(p.Add(a, v(u(l1))+1936)) = 999999
	r = R
	goto g
C:
	T = 0
	goto D
E:
	W = T
	goto F
G:
	bT = *J(p.Add(a, v(u(l0))+64))
	ao = bT
	goto H
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < bp {
		goto S
	}
	bq = *I(p.Add(a, v(u(c))+440))
	br = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, bq, br&2147483647)
	a = m.M
S:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	aa = *I(p.Add(a, v(u(c))+228))
	if aa == 0 {
		goto T
	}
	bs = i(*B(p.Add(a, v(u(c))+232)))
	if bs != 1 {
		goto U
	}
	Fn9058(m, aa)
	a = m.M
U:
	*I(p.Add(a, v(u(c))+228)) = 0
T:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bt = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bt {
		goto V
	}
	bu = *I(p.Add(a, v(u(c))+192))
	bv = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
V:
	ab = 1
	*I(p.Add(a, v(u(l1))+v(k[36]))) = ab
	h = ab
	goto c
N:
	*I(p.Add(a, v(u(l1))+v(k[36]))) = 1
	goto h
a:
	bh = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < bi {
		goto W
	}
	bj = *I(p.Add(a, v(u(c))+440))
	bk = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
W:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	Z = *I(p.Add(a, v(u(c))+228))
	if Z == 0 {
		goto X
	}
	bl = i(*B(p.Add(a, v(u(c))+232)))
	if bl != 1 {
		goto Y
	}
	Fn9058(m, Z)
	a = m.M
Y:
	*I(p.Add(a, v(u(c))+228)) = 0
X:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bm = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bm {
		goto Z
	}
	bn = *I(p.Add(a, v(u(c))+192))
	bo = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto b
J:
	bU = *J(p.Add(a, v(u(l0))+64))
	ap = bU
	goto K
}
func Fn45314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, az, c, R, aA, aB, f, h, T, V, y, aC, z, aD, aE, W i
	var X, o, k, Y, Z, A, aa, aF, C, ab, aG, aH, aI, q, aJ, ac i
	var D, aK, ad, ae, aL, aM, aN, af, aO, aP, aQ, E, ag, aR, aS, aT i
	var aU, F, aV, aW, ah, aX, r, aY, ai, aZ, aj, a0, a1, e, a2, d i
	var a3, a4, ak, G, a5, al, a6, a7, H, a8, am, a9, ba, K, bb, an i
	var bc, bd, L, be, ao, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, ap, s, l, aq, ar, N, as, bL, O, at, bM i
	var t, bN, bO, bP, bQ, bR, au, w, n, av, aw, P, ax, bS, Q, ay i
	var bT i
	var g, bU, bV, bW, bX, bY, bZ, b0 j
	_, _, _ = aY, bJ, bQ
	x = 0
	g = 0
	az = m.G0
	c = az - 144
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = x
	*J(p.Add(a, v(u(c))+128)) = g
	R = c + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+120)) = g
	*I(p.Add(a, v(u(c))+80)) = 14733720
	*I(p.Add(a, v(u(c))+84)) = x
	*J(p.Add(a, v(u(c))+88)) = g
	*I(p.Add(a, v(u(c))+112)) = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = x
	*J(p.Add(a, v(u(c))+64)) = g
	Fn45363(m, c+8, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = i(*B(p.Add(a, v(u(c))+8)))
	f = c + 128
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if h == 0 {
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == T {
		z = h
		goto f
	}
	V = T
g:
	y = V + -56
	Fn45325(m, y)
	a = m.M
	if y != h {
		V = y
		goto g
	}
	aC = *I(p.Add(a, u(f)))
	z = aC
f:
	*I(p.Add(a, v(u(f))+4)) = h
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, z, aD-z)
	a = m.M
	*I(p.Add(a, v(u(f))+8)) = 0
	*J(p.Add(a, u(f))) = 0
e:
	aE = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+128)) = aE
	bU = *J(p.Add(a, v(u(c))+16))
	W = 0
	*I(p.Add(a, v(u(c))+20)) = W
	*J(p.Add(a, v(u(c))+132)) = bU
	*J(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = c + 12
	X = c + 140
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if k == W {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if k == Y {
		C = k
		ab = o
		goto i
	}
	Z = Y
j:
	A = Z + -56
	Fn45325(m, A)
	a = m.M
	if A != k {
		Z = A
		goto j
	}
	aa = *I(p.Add(a, u(X)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	C = aF
	ab = aa
i:
	*I(p.Add(a, v(u(o))+4)) = k
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	Fn9018(m, C, aG-C)
	a = m.M
h:
	if aB != 0 {
		t = 1
		goto c
	}
	aH = *I(p.Add(a, v(u(c))+132))
	aI = *I(p.Add(a, v(u(c))+128))
	q = aI
k:
	if q != aH {
		goto l
	}
	aJ = *I(p.Add(a, v(u(c))+88))
	ac = 1
	*I(p.Add(a, v(u(c))+88)) = aJ | ac
	D = *I(p.Add(a, v(u(c))+84))
	if D&ac == 0 {
		ad = D
		goto m
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D&-2)), 0, 4)))
	ad = aK
m:
	ae = 17711136
	*I(p.Add(a, v(u(c))+8)) = ae
	aL = Fn9478(m, ae)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = aL
	bV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bV
	Fn66128(m, c+112, c, ad)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bW = Fn45991(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+120)) = bW
	af = 0
	*B(p.Add(a, v(u(c))+75)) = b(af)
	*B(p.Add(a, v(u(c))+64)) = b(af)
	aO = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = aO | 2
	aP = Fn66277(m, c+80, c+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	E = 1
	if aP == 0 {
		t = E
		goto c
	}
	ag = 0
	aR = Fn45980(m, l1, ag, ag)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		t = E
		goto c
	}
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 17703616, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if aW < aT {
		goto n
	}
	ah = F
o:
	aX = *I(p.Add(a, v(u(c))+64))
	r = i(*S(p.Add(a, v(u(c))+75)))
	aY = base.B2i32(r < 0)
	if r < 0 {
		goto p
	}
	ai = c + 64
q:
	aZ = *I(p.Add(a, v(u(c))+68))
	if r < 0 {
		goto r
	}
	aj = r
s:
	a0 = Fn45307(m, E, ah, ai, aj)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = a0
c:
	bN = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bN {
		goto t
	}
	bO = *I(p.Add(a, v(u(c))+64))
	bP = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
t:
	bQ = Fn66030(m, c+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+8)) = c + 128
	au = c + 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == 0 {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if n == av {
		Q = n
		ay = w
		goto v
	}
	aw = av
w:
	P = aw + -56
	Fn45325(m, P)
	a = m.M
	if P != n {
		aw = P
		goto w
	}
	ax = *I(p.Add(a, u(au)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	Q = bS
	ay = ax
v:
	*I(p.Add(a, v(u(w))+4)) = n
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	Fn9018(m, Q, bT-Q)
	a = m.M
u:
	m.G0 = c + 144
	return t
a:
	bF = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bG {
		goto x
	}
	bH = *I(p.Add(a, v(u(c))+64))
	bI = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
x:
	bJ = Fn66030(m, c+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = c + 128
	ap = c + 80
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if l == 0 {
		goto y
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if l == aq {
		O = l
		at = s
		goto z
	}
	ar = aq
A:
	N = ar + -56
	Fn45325(m, N)
	a = m.M
	if N != l {
		ar = N
		goto A
	}
	as = *I(p.Add(a, u(ap)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	O = bL
	at = as
z:
	*I(p.Add(a, v(u(s))+4)) = l
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn9018(m, O, bM-O)
	a = m.M
y:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
d:
	return 0
l:
	e = Fn45317(m, c+8, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = Fn45318(m, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ak = 1
	*I(p.Add(a, v(u(d))+8)) = a4 | ak
	G = *I(p.Add(a, v(u(d))+4))
	if G&ak == 0 {
		al = G
		goto B
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(G&-2)), 0, 4)))
	al = a5
B:
	Fn66129(m, d+16, e, al)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = a7 | 2
	H = *I(p.Add(a, v(u(d))+4))
	if H&1 == 0 {
		am = H
		goto C
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(H&-2)), 0, 4)))
	am = a8
C:
	Fn66129(m, d+20, c+20, am)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	bX = j(*U(p.Add(a, v(u(c))+32)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = bX
	ba = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = ba | 20
	K = *I(p.Add(a, v(u(d))+4))
	if K&1 == 0 {
		an = K
		goto D
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(K&-2)), 0, 4)))
	an = bb
D:
	Fn66129(m, d+24, c+36, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bY = j(*U(p.Add(a, v(u(c))+48)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = bY
	bd = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = bd | 40
	L = *I(p.Add(a, v(u(d))+4))
	if L&1 == 0 {
		ao = L
		goto E
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(L&-2)), 0, 4)))
	ao = be
E:
	Fn66129(m, d+28, c+52, ao)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bt = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < bt {
		goto F
	}
	bu = *I(p.Add(a, v(u(c))+52))
	bv = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
F:
	bw = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < bw {
		goto G
	}
	bx = *I(p.Add(a, v(u(c))+36))
	by = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, bx, by&2147483647)
	a = m.M
G:
	bz = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bz {
		goto H
	}
	bA = *I(p.Add(a, v(u(c))+20))
	bB = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
H:
	bC = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bC {
		goto I
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bE = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
I:
	q = q + 56
	goto k
n:
	ah = aV
	goto o
p:
	ai = aX
	goto q
r:
	aj = aZ
	goto s
b:
	bg = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < bh {
		goto J
	}
	bi = *I(p.Add(a, v(u(e))+44))
	bj = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
J:
	bk = i(*S(p.Add(a, v(u(e))+39)))
	if -1 < bk {
		goto K
	}
	bl = *I(p.Add(a, v(u(e))+28))
	bm = *I(p.Add(a, v(u(e))+36))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
K:
	bn = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < bn {
		goto L
	}
	bo = *I(p.Add(a, v(u(e))+12))
	bp = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
L:
	bq = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bq {
		goto M
	}
	br = *I(p.Add(a, u(e)))
	bs = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
}
func Fn46771(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, g, P, Q, c, R, T, l, U, y, V, z, r, W, A i
	var X, d, Y, Z, n, aa, B, ab, C, s, ac, D, ad, ae, af, e i
	var ag, ah, o, ai, E, aj, F, t, ak, G, al, am, an, h, ao, ap i
	var f, aq, ar, q, as, H, at, K, w, au, L, av, N, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, x, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by j
	_, _, _, _ = U, aa, ai, as
	O = m.G0
	b = O - 144
	m.G0 = b
	g = Fn11138(m, b+84, 1535609)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	c = Fn11138(m, b+72, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto l
	}
	y = c
m:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto n
	}
	z = l
o:
	r = Fn12956(m, g, y, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	A = r + 8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = X
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = bl
	*J(p.Add(a, u(r))) = 0
	*I(p.Add(a, u(A))) = 0
	d = Fn11138(m, b+60, 1533829)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aa = base.B2i32(n < 0)
	if n < 0 {
		goto p
	}
	B = d
q:
	ab = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto r
	}
	C = n
s:
	s = Fn12956(m, b+96, B, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	D = s + 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = ad
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = bm
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, u(D))) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	e = Fn11138(m, b+48, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ai = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	E = e
u:
	aj = *I(p.Add(a, v(u(e))+4))
	if o < 0 {
		goto v
	}
	F = o
w:
	t = Fn12956(m, b+112, E, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	G = t + 8
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 4))) = al
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = bn
	*J(p.Add(a, u(t))) = 0
	*I(p.Add(a, u(G))) = 0
	am = Fn46667(m, l0, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		x = 1
		goto i
	}
	h = Fn11138(m, b+20, 1534373)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, k[37]))
	f = Fn11138(m, b+8, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	as = base.B2i32(q < 0)
	if q < 0 {
		goto x
	}
	H = f
y:
	at = *I(p.Add(a, v(u(f))+4))
	if q < 0 {
		goto z
	}
	K = q
A:
	w = Fn12956(m, h, H, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto k
	}
	L = w + 8
	av = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = av
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = bo
	*J(p.Add(a, u(w))) = 0
	*I(p.Add(a, u(L))) = 0
	N = Fn46667(m, l0, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto B
	}
	a1 = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < a1 {
		goto C
	}
	a2 = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, a2)
	a = m.M
C:
	a3 = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < a3 {
		goto D
	}
	a4 = *I(p.Add(a, u(f)))
	Fn9058(m, a4)
	a = m.M
D:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a5 {
		x = N
		goto i
	}
	a6 = *I(p.Add(a, u(h)))
	Fn9058(m, a6)
	a = m.M
	x = N
i:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 139, 1))))
	if -1 < a7 {
		goto E
	}
	a8 = *I(p.Add(a, v(u(b))+128))
	Fn9058(m, a8)
	a = m.M
E:
	a9 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < a9 {
		goto F
	}
	ba = *I(p.Add(a, u(e)))
	Fn9058(m, ba)
	a = m.M
F:
	bb = i(*S(p.Add(a, v(u(b))+123)))
	if -1 < bb {
		goto G
	}
	bc = *I(p.Add(a, v(u(b))+112))
	Fn9058(m, bc)
	a = m.M
G:
	bd = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bd {
		goto H
	}
	be = *I(p.Add(a, u(d)))
	Fn9058(m, be)
	a = m.M
H:
	bf = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < bf {
		goto I
	}
	bg = *I(p.Add(a, v(u(b))+96))
	Fn9058(m, bg)
	a = m.M
I:
	bh = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bh {
		goto J
	}
	bi = *I(p.Add(a, u(c)))
	Fn9058(m, bi)
	a = m.M
J:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bj {
		goto K
	}
	bk = *I(p.Add(a, u(g)))
	Fn9058(m, bk)
	a = m.M
K:
	m.G0 = b + 144
	return x
b:
	return 0
c:
	aY = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aZ {
		goto L
	}
	a0 = *I(p.Add(a, u(g)))
	Fn9058(m, a0)
	a = m.M
L:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
d:
	aV = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aW {
		goto M
	}
	aX = *I(p.Add(a, u(c)))
	Fn9058(m, aX)
	a = m.M
M:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto c
l:
	y = T
	goto m
n:
	z = V
	goto o
e:
	aS = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < aT {
		goto N
	}
	aU = *I(p.Add(a, v(u(b))+96))
	Fn9058(m, aU)
	a = m.M
N:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto d
f:
	aP = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aQ {
		goto O
	}
	aR = *I(p.Add(a, u(d)))
	Fn9058(m, aR)
	a = m.M
O:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto e
p:
	B = Z
	goto q
r:
	C = ab
	goto s
g:
	aM = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	if -1 < aN {
		goto P
	}
	aO = *I(p.Add(a, v(u(b))+112))
	Fn9058(m, aO)
	a = m.M
P:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto f
h:
	aJ = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aK {
		goto Q
	}
	aL = *I(p.Add(a, u(e)))
	Fn9058(m, aL)
	a = m.M
Q:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto g
t:
	E = ah
	goto u
v:
	F = aj
	goto w
a:
	aG = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 139, 1))))
	if -1 < aH {
		goto R
	}
	aI = *I(p.Add(a, v(u(b))+128))
	Fn9058(m, aI)
	a = m.M
R:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto h
j:
	aD = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aE {
		goto S
	}
	aF = *I(p.Add(a, u(h)))
	Fn9058(m, aF)
	a = m.M
S:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
k:
	aA = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aB {
		goto T
	}
	aC = *I(p.Add(a, u(f)))
	Fn9058(m, aC)
	a = m.M
T:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto j
x:
	H = ar
	goto y
z:
	K = at
	goto A
B:
	ax = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ay {
		goto U
	}
	az = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, az)
	a = m.M
U:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto k
}
func Fn47096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var av, g, aw, c, X, ax, h, ay, Y, Z, s, t, az, Q, aa, w i
	var d, aA, R, aB, aC, ab, ac, r, aD, aE, aF, k, l, aG, y, ad i
	var aH, aI, S, z, e, aJ, T, ae, aK, aL, af, ag, aM, ah, aN, aO i
	var A, C, D, ai, aP, E, aj, n, G, H, K, aQ, x, L, aR, aS i
	var aT, aU, aV, U, N, ak, o, al, aW, q, O, am, an, V, aX, ao i
	var P, ap, aY, W, aZ, aq, a0, ar, as i
	var a1, a2, a3, a4, a5 j
	var at, au, a6 f
	av = m.G0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = Fn25781(m, l1, a1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
b:
	d = Fn9012(m, 24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	R = 0
	*I(p.Add(a, u(d))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = R
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, v(u(d))+8)) = a4
	at = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aC = *I(p.Add(a, v(u(l1))+12))
	au = base.F32_convert_i32_u(aC + 1)
	if c == R {
		goto q
	}
	if base.F32_lt(base.F32_mul(at, base.F32_convert_i32_u(c)), au) == 0 {
		q = c
		O = w
		goto c
	}
q:
	ab = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ac = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(au, at)))
	if u(ac) < u(ab) {
		goto r
	}
	r = ac
s:
	if r == 1 {
		k = c
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	k = c
	l = r
f:
	if u(k) < u(l) {
		e = l
		goto u
	}
	if u(k) <= u(l) {
		goto a
	}
	aG = *I(p.Add(a, v(u(l1))+12))
	a6 = *F(p.Add(a, v(u(l1))+16))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aG), a6)))
	if u(k) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(k)) {
		goto g
	}
	if u(y) < 2 {
		goto v
	}
	ad = i(1) << (uint(32-base.I32_clz(y+-1)) % 32)
w:
	S = ad
x:
	if u(S) < u(l) {
		goto y
	}
	z = S
z:
	if u(k) <= u(z) {
		goto a
	}
	if z == 0 {
		goto A
	}
	e = z
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ar)
	*I(p.Add(a, u(l0))) = as
	return
p:
	X = base.I32_popcnt(c)
	if 1 < u(X) {
		goto C
	}
	h = (c + -1) & g
i:
	ay = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ay+h<<2)), 0, 4)))
	if Y == 0 {
		w = h
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == 0 {
		w = h
		goto b
	}
	a2 = *J(p.Add(a, u(l2)))
	s = Z
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(X) {
		goto F
	}
	Q = t & (c + -1)
j:
	if Q != h {
		w = h
		goto b
	}
G:
	aa = *I(p.Add(a, u(s)))
	if aa != 0 {
		s = aa
		goto D
	}
	w = h
	goto b
C:
	if u(g) < u(c) {
		h = g
		goto i
	}
	ax = base.I32_rem_u_s(g, c)
	h = ax
	goto i
E:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if a3 != a2 {
		goto G
	}
	ar = 0
	as = s
	goto h
F:
	if u(t) < u(c) {
		Q = t
		goto j
	}
	az = base.I32_rem_u_s(t, c)
	Q = az
	goto j
c:
	am = *I(p.Add(a, u(l1)))
	an = am + O<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if V != 0 {
		goto H
	}
	aX = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = aX
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(an))) = l1 + 8
	ao = *I(p.Add(a, u(d)))
	if ao == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = q + -1
	if q&ap != 0 {
		goto I
	}
	W = P & ap
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(am+W<<2)), 0, 4))) = d
k:
	aq = 1
	a0 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = a0 + aq
	ar = aq
	as = d
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	al = o + -1
	if o&al != 0 {
		goto J
	}
	q = o
	O = al & g
	goto c
K:
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ae
	if ah == 0 {
		A = ae
		goto L
	}
	aN = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ah, aN<<2)
	a = m.M
	aO = *I(p.Add(a, u(l1)))
	A = aO
L:
	*I(p.Add(a, v(u(l1))+4)) = e
	if T == 0 {
		goto M
	}
	base.MemoryFill(m, A, i(0), T)
M:
	C = *I(p.Add(a, v(u(l1))+8))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ai = base.I32_popcnt(e)
	if 1 < u(ai) {
		goto N
	}
	E = D & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4))) = l1 + 8
	aj = *I(p.Add(a, u(C)))
	if aj == 0 {
		goto a
	}
	n = aj
	G = E
	H = C
O:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(ai) {
		goto P
	}
	x = K & (e + -1)
n:
	if x != G {
		goto Q
	}
	U = G
	N = n
o:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ak != 0 {
		n = ak
		G = U
		H = N
		goto O
	}
	goto a
A:
	af = *I(p.Add(a, u(l1)))
	ag = 0
	*I(p.Add(a, u(l1))) = ag
	if af == ag {
		goto R
	}
	aM = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, af, aM<<2)
	a = m.M
R:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	aL = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = av
	Fn9018(m, d, 24)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto e
r:
	r = ab
	goto s
t:
	aD = Fn7927(m, r)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	aF = *I(p.Add(a, v(u(l1))+4))
	k = aF
	l = aD
	goto f
g:
	aH = Fn7927(m, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	S = aH
	goto x
v:
	ad = y
	goto w
y:
	z = l
	goto z
B:
	T = e << 2
	ae = Fn9012(m, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	goto K
N:
	if u(D) < u(e) {
		E = D
		goto m
	}
	aP = base.I32_rem_u_s(D, e)
	E = aP
	goto m
P:
	if u(K) < u(e) {
		x = K
		goto n
	}
	aQ = base.I32_rem_u_s(K, e)
	x = aQ
	goto n
Q:
	L = A + x<<2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aR == 0 {
		*I(p.Add(a, u(L))) = H
		U = x
		N = n
		goto o
	}
	aS = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aS
	aT = *I(p.Add(a, u(L)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	*I(p.Add(a, u(n))) = aU
	aV = *I(p.Add(a, u(L)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = n
	U = G
	N = H
	goto o
J:
	if !(u(o) <= u(g)) {
		q = o
		O = g
		goto c
	}
	aW = base.I32_rem_u_s(g, o)
	q = o
	O = aW
	goto c
H:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(d))) = aZ
	*I(p.Add(a, u(V))) = d
	goto k
I:
	if u(P) < u(q) {
		W = P
		goto l
	}
	aY = base.I32_rem_u_s(P, q)
	W = aY
	goto l
}
func Fn47598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var af u
	a := m.M
	var by, d, bz, bA, C, aD, D, aE, bB, q, aF, aG, aH, bC, ag, bD i
	var bE, bF, ah, ai, bG, bH, bI, aI, aJ, f, aj, c, bJ, aK, aL, bK i
	var ak, bL, g, E, r, al, aM, am, F, aN, G, aO, bM, s, aP, aQ i
	var aR, bN, H, K, aS, bO, bP, bQ, h, e, aT, aU, k, aV, bR, L i
	var aW, aX, bS, t, aY, N, aZ, O, a0, bT, w, a1, a2, a3, a4, a5 i
	var bU, a6, a7, P, a8, l, a9, bV, x, ba, bb, bc, y, an, Q, bd i
	var R, be, bW, z, bf, bg, bh, ao, bi, bX, bY, bj, bk, n, bl, bZ i
	var S, bm, bn, b0, ap, b1, b2, aq, b3, b4, b5, ar, as, b6, b7, at i
	var b8, b9, ca, cb, cc, cd, ce, bo, bp, bq, T, cf, A, br, bs, au i
	var o, bt, V, W, X, Y, cg, av, bu, ch, bv, bw, aw, Z, bx, ci i
	var cj, ck, cl, cm i
	var aa, ax, cn, ay, ab, az, co, ac, aA, cp, ad, aB, cq, ae, aC, cr j
	var cs j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bM, bR, bT, bV, bW, bZ, b4, b7, cf, cj, cl
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47575(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	C = l0 + 52
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aD == 0 {
		goto h
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	D = aD
	aE = C
u:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 8)))
	bB = base.B2i32(v(ax) < v(aa))
	if v(ax) < v(aa) {
		goto v
	}
	q = D
w:
	if v(ax) < v(aa) {
		goto x
	}
	aF = 0
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+aF)), 0, 4)))
	if aG != 0 {
		D = aG
		aE = q
		goto u
	}
	if q == C {
		goto h
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(cn) <= v(aa) {
		aH = q
		goto z
	}
h:
	aH = C
z:
	if base.B2i32(aH != C) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ag = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ag, -1)
	a = m.M
b:
	cl = Fn47580(m, d+8)
	a = m.M
	cm = m.ExcPending
	if cm == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ci = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cj = Fn47580(m, d+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aI {
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, v(u(l0))+228)) = aJ
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(aj)
	*B(p.Add(a, v(u(f))+32)) = b(aj)
	*B(p.Add(a, v(u(f))+8)) = b(aj)
	*J(p.Add(a, u(f))) = 0
	ak = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = l2
	Fn46948(m, ak)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	E = g + 16
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	al = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	am = i(*B(p.Add(a, v(u(g))+8)))
	if am != 0 {
		H = aM
		goto i
	}
	F = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	G = aN
	aO = F
E:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bM = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto F
	}
	s = G
G:
	if v(az) < v(ab) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G+aP)), 0, 4)))
	if aQ != 0 {
		G = aQ
		aO = s
		goto E
	}
	if s == F {
		goto j
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(co) <= v(ab) {
		aR = s
		goto J
	}
j:
	aR = F
J:
	if base.B2i32(aR != F) == 0 {
		H = aM
		goto i
	}
	Fn47516(m, l0+48, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = 1
i:
	K = g + 40
	if al&1 != 0 {
		h = H
		goto k
	}
	aS = l0 + 80
	bO = Fn47513(m, aS, K)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == l0+84 {
		h = H
		goto k
	}
	Fn47517(m, aS, K)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = 1
k:
	e = g + 84
	if r&1 != 0 {
		t = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		t = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bR = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	L = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = L
		goto K
	}
	if L == aU {
		t = h
		goto d
	}
	if u(e) < u(L+16) {
		t = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = 1
d:
	if am != 0 {
		goto P
	}
	aY = 0
	N = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	O = aZ
	a0 = N
Q:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 8)))
	bT = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto R
	}
	w = O
S:
	if v(aA) < v(ac) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(O+a1)), 0, 4)))
	if a2 != 0 {
		O = a2
		a0 = w
		goto Q
	}
	if w == N {
		goto l
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if v(cp) <= v(ac) {
		a3 = w
		goto V
	}
l:
	a3 = N
V:
	if base.B2i32(a3 != N) == 0 {
		an = aY
		goto W
	}
P:
	a4 = 1
	if al&a4 != 0 {
		goto X
	}
	a5 = Fn46937(m, l0+64, K)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		y = a7
		goto f
	}
	if r&1 == 0 {
		goto m
	}
	y = a7
f:
	if am != 0 {
		ao = y
		goto Y
	}
	an = y
W:
	Q = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	R = bd
	be = Q
Z:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8)))
	bW = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto aa
	}
	z = R
ab:
	if v(aB) < v(ad) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(R+bf)), 0, 4)))
	if bg != 0 {
		R = bg
		be = z
		goto Z
	}
	if z == Q {
		goto n
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	if v(cq) <= v(ad) {
		bh = z
		goto ae
	}
n:
	bh = Q
ae:
	if bh != Q {
		at = an
		goto o
	}
	ao = an
Y:
	if al&1 != 0 {
		goto af
	}
	bi = Fn46937(m, l0+64, K)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if r&1 == 0 {
		goto p
	}
ag:
	if bY == 0 {
		goto c
	}
	at = ao
o:
	if at == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47576(m, d+8, d+44)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(l0))+228))
	ca = *I(p.Add(a, v(u(l0))+224))
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(cb) < u((b9-ca)>>2) {
		goto ah
	}
	Fn47582(m, l0+224, l3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	q = aE
	goto w
x:
	aF = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ah = l0 + 164
am:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(ai), base.Ui32(ai+1)))
	if ai != bG {
		goto am
	}
	bH = Fn9368(m, ah, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	aK = 1
	*B(p.Add(a, v(u(c))+8)) = b(aK)
	*J(p.Add(a, u(c))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(aK)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	aL = 40
	base.MemoryFill(m, c+aL, i(0), aL)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bK = 1
	*B(p.Add(a, v(u(c))+80)) = b(bK)
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	ak = c
	goto D
F:
	s = aO
	goto G
H:
	aP = 4
	goto I
L:
	L = aV
	goto M
N:
	aW = 4
	goto O
R:
	w = a0
	goto S
T:
	a1 = 4
	goto U
m:
	P = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = P
ao:
	bV = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	x = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = x
		goto ao
	}
	if x == P {
		goto q
	}
	if u(x+16) <= u(e) {
		bc = x
		goto at
	}
q:
	bc = P
at:
	y = base.B2i32(bc != P)
	goto f
X:
	if r&1 != 0 {
		y = a4
		goto f
	}
	goto m
ap:
	x = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	z = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47584(m, l0, d+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l3)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	*I(p.Add(a, v(u(ap))+4)) = b1 + 1
	Fn47208(m, l0, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	aq = l0 + 156
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if b3 != 0 {
		goto au
	}
	b4 = Fn9521(m, aq, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bZ = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	S = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = S
		goto aw
	}
	if S == bk {
		goto c
	}
	if u(S+16) <= u(e) {
		at = ao
		goto o
	}
	goto c
af:
	if r&1 != 0 {
		goto c
	}
	goto p
ax:
	S = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	if b5 == 0 {
		goto aB
	}
	ar = l0 + 164
aC:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	b6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(as), base.Ui32(as+1)))
	if as != b6 {
		goto aC
	}
	b7 = Fn9368(m, ar, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cd = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cd
	Fn47578(m, d+24, d+44)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ai
aj:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	T = bo
aD:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 8)))
	cf = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aE
	}
	A = T
aF:
	if v(aC) < v(ae) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(T+br)), 0, 4)))
	if bs != 0 {
		bq = A
		T = bs
		goto aD
	}
	au = 0
	if A == bp {
		Z = au
		goto g
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(ae) < v(cr) {
		Z = au
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	if o == 0 {
		Z = au
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		aw = bt
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+208))
	W = *I(p.Add(a, v(u(l0))+212))
	if V == W {
		goto s
	}
	X = 0
aI:
	Y = V + X
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cg != o {
		goto aJ
	}
	av = W - V - X + -4
	bu = Y + 4
	if bu != W {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Y + av
	aw = bv
r:
	*I(p.Add(a, v(u(o))+4)) = aw + 1
	Z = o
g:
	bx = Z
	goto ak
aE:
	A = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	aw = 0
	goto r
aJ:
	bw = X + 4
	if V+bw != W {
		X = bw
		goto aI
	}
	goto s
aK:
	if av == 0 {
		goto aM
	}
	base.MemoryCopy(m, Y, bu, av)
aM:
	ch = *I(p.Add(a, v(u(o))+4))
	bv = ch
	goto aL
}
func Fn47625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var af u
	a := m.M
	var by, d, bz, bA, C, aD, D, aE, bB, q, aF, aG, aH, bC, ag, bD i
	var bE, bF, ah, ai, bG, bH, bI, aI, aJ, f, aj, c, bJ, aK, aL, bK i
	var ak, bL, g, E, r, al, aM, am, F, aN, G, aO, bM, s, aP, aQ i
	var aR, bN, H, K, aS, bO, bP, bQ, h, e, aT, aU, k, aV, bR, L i
	var aW, aX, bS, t, aY, N, aZ, O, a0, bT, w, a1, a2, a3, a4, a5 i
	var bU, a6, a7, P, a8, l, a9, bV, x, ba, bb, bc, y, an, Q, bd i
	var R, be, bW, z, bf, bg, bh, ao, bi, bX, bY, bj, bk, n, bl, bZ i
	var S, bm, bn, b0, ap, b1, b2, aq, b3, b4, b5, ar, as, b6, b7, at i
	var b8, b9, ca, cb, cc, cd, ce, bo, bp, bq, T, cf, A, br, bs, au i
	var o, bt, V, W, X, Y, cg, av, bu, ch, bv, bw, aw, Z, bx, ci i
	var cj, ck, cl, cm i
	var aa, ax, cn, ay, ab, az, co, ac, aA, cp, ad, aB, cq, ae, aC, cr j
	var cs j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bM, bR, bT, bV, bW, bZ, b4, b7, cf, cj, cl
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47602(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	C = l0 + 52
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aD == 0 {
		goto h
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	D = aD
	aE = C
u:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 8)))
	bB = base.B2i32(v(ax) < v(aa))
	if v(ax) < v(aa) {
		goto v
	}
	q = D
w:
	if v(ax) < v(aa) {
		goto x
	}
	aF = 0
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+aF)), 0, 4)))
	if aG != 0 {
		D = aG
		aE = q
		goto u
	}
	if q == C {
		goto h
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(cn) <= v(aa) {
		aH = q
		goto z
	}
h:
	aH = C
z:
	if base.B2i32(aH != C) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ag = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ag, -1)
	a = m.M
b:
	cl = Fn47607(m, d+8)
	a = m.M
	cm = m.ExcPending
	if cm == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ci = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cj = Fn47607(m, d+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aI {
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, v(u(l0))+228)) = aJ
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(aj)
	*B(p.Add(a, v(u(f))+32)) = b(aj)
	*B(p.Add(a, v(u(f))+8)) = b(aj)
	*J(p.Add(a, u(f))) = 0
	ak = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = l2
	Fn47018(m, ak)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	E = g + 16
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	al = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	am = i(*B(p.Add(a, v(u(g))+8)))
	if am != 0 {
		H = aM
		goto i
	}
	F = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	G = aN
	aO = F
E:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bM = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto F
	}
	s = G
G:
	if v(az) < v(ab) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G+aP)), 0, 4)))
	if aQ != 0 {
		G = aQ
		aO = s
		goto E
	}
	if s == F {
		goto j
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(co) <= v(ab) {
		aR = s
		goto J
	}
j:
	aR = F
J:
	if base.B2i32(aR != F) == 0 {
		H = aM
		goto i
	}
	Fn47516(m, l0+48, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = 1
i:
	K = g + 40
	if al&1 != 0 {
		h = H
		goto k
	}
	aS = l0 + 80
	bO = Fn47513(m, aS, K)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == l0+84 {
		h = H
		goto k
	}
	Fn47517(m, aS, K)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = 1
k:
	e = g + 84
	if r&1 != 0 {
		t = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		t = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bR = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	L = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = L
		goto K
	}
	if L == aU {
		t = h
		goto d
	}
	if u(e) < u(L+16) {
		t = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = 1
d:
	if am != 0 {
		goto P
	}
	aY = 0
	N = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	O = aZ
	a0 = N
Q:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 8)))
	bT = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto R
	}
	w = O
S:
	if v(aA) < v(ac) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(O+a1)), 0, 4)))
	if a2 != 0 {
		O = a2
		a0 = w
		goto Q
	}
	if w == N {
		goto l
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if v(cp) <= v(ac) {
		a3 = w
		goto V
	}
l:
	a3 = N
V:
	if base.B2i32(a3 != N) == 0 {
		an = aY
		goto W
	}
P:
	a4 = 1
	if al&a4 != 0 {
		goto X
	}
	a5 = Fn47014(m, l0+64, K)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		y = a7
		goto f
	}
	if r&1 == 0 {
		goto m
	}
	y = a7
f:
	if am != 0 {
		ao = y
		goto Y
	}
	an = y
W:
	Q = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	R = bd
	be = Q
Z:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8)))
	bW = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto aa
	}
	z = R
ab:
	if v(aB) < v(ad) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(R+bf)), 0, 4)))
	if bg != 0 {
		R = bg
		be = z
		goto Z
	}
	if z == Q {
		goto n
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	if v(cq) <= v(ad) {
		bh = z
		goto ae
	}
n:
	bh = Q
ae:
	if bh != Q {
		at = an
		goto o
	}
	ao = an
Y:
	if al&1 != 0 {
		goto af
	}
	bi = Fn47014(m, l0+64, K)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if r&1 == 0 {
		goto p
	}
ag:
	if bY == 0 {
		goto c
	}
	at = ao
o:
	if at == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47603(m, d+8, d+44)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(l0))+228))
	ca = *I(p.Add(a, v(u(l0))+224))
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(cb) < u((b9-ca)>>2) {
		goto ah
	}
	Fn47609(m, l0+224, l3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	q = aE
	goto w
x:
	aF = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ah = l0 + 164
am:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(ai), base.Ui32(ai+1)))
	if ai != bG {
		goto am
	}
	bH = Fn9368(m, ah, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	aK = 1
	*B(p.Add(a, v(u(c))+8)) = b(aK)
	*J(p.Add(a, u(c))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(aK)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	aL = 40
	base.MemoryFill(m, c+aL, i(0), aL)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bK = 1
	*B(p.Add(a, v(u(c))+80)) = b(bK)
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	ak = c
	goto D
F:
	s = aO
	goto G
H:
	aP = 4
	goto I
L:
	L = aV
	goto M
N:
	aW = 4
	goto O
R:
	w = a0
	goto S
T:
	a1 = 4
	goto U
m:
	P = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = P
ao:
	bV = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	x = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = x
		goto ao
	}
	if x == P {
		goto q
	}
	if u(x+16) <= u(e) {
		bc = x
		goto at
	}
q:
	bc = P
at:
	y = base.B2i32(bc != P)
	goto f
X:
	if r&1 != 0 {
		y = a4
		goto f
	}
	goto m
ap:
	x = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	z = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47611(m, l0, d+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l3)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	*I(p.Add(a, v(u(ap))+4)) = b1 + 1
	Fn47220(m, l0, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	aq = l0 + 156
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if b3 != 0 {
		goto au
	}
	b4 = Fn9521(m, aq, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bZ = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	S = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = S
		goto aw
	}
	if S == bk {
		goto c
	}
	if u(S+16) <= u(e) {
		at = ao
		goto o
	}
	goto c
af:
	if r&1 != 0 {
		goto c
	}
	goto p
ax:
	S = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	if b5 == 0 {
		goto aB
	}
	ar = l0 + 164
aC:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	b6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(as), base.Ui32(as+1)))
	if as != b6 {
		goto aC
	}
	b7 = Fn9368(m, ar, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cd = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cd
	Fn47605(m, d+24, d+44)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ai
aj:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	T = bo
aD:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 8)))
	cf = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aE
	}
	A = T
aF:
	if v(aC) < v(ae) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(T+br)), 0, 4)))
	if bs != 0 {
		bq = A
		T = bs
		goto aD
	}
	au = 0
	if A == bp {
		Z = au
		goto g
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(ae) < v(cr) {
		Z = au
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	if o == 0 {
		Z = au
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		aw = bt
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+208))
	W = *I(p.Add(a, v(u(l0))+212))
	if V == W {
		goto s
	}
	X = 0
aI:
	Y = V + X
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cg != o {
		goto aJ
	}
	av = W - V - X + -4
	bu = Y + 4
	if bu != W {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Y + av
	aw = bv
r:
	*I(p.Add(a, v(u(o))+4)) = aw + 1
	Z = o
g:
	bx = Z
	goto ak
aE:
	A = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	aw = 0
	goto r
aJ:
	bw = X + 4
	if V+bw != W {
		X = bw
		goto aI
	}
	goto s
aK:
	if av == 0 {
		goto aM
	}
	base.MemoryCopy(m, Y, bu, av)
aM:
	ch = *I(p.Add(a, v(u(o))+4))
	bv = ch
	goto aL
}
func Fn47654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var af u
	a := m.M
	var bx, d, by, bz, C, aD, D, aE, bA, q, aF, aG, aH, bB, ag, bC i
	var bD, bE, ah, ai, bF, bG, bH, aI, aJ, f, aj, c, bI, aK, bJ, ak i
	var bK, g, E, r, al, aL, am, F, aM, G, aN, bL, s, aO, aP, aQ i
	var bM, H, K, aR, bN, bO, bP, h, e, aS, aT, k, aU, bQ, L, aV i
	var aW, bR, t, aX, N, aY, O, aZ, bS, w, a0, a1, a2, a3, a4, bT i
	var a5, a6, P, a7, l, a8, bU, x, a9, ba, bb, y, an, Q, bc, R i
	var bd, bV, z, be, bf, bg, ao, bh, bW, bX, bi, bj, n, bk, bY, S i
	var bl, bm, bZ, ap, b0, b1, aq, b2, b3, b4, ar, as, b5, b6, at, b7 i
	var b8, b9, ca, cb, cc, cd, bn, bo, bp, T, ce, A, bq, br, au, o i
	var bs, V, W, X, Y, cf, av, bt, cg, bu, bv, aw, Z, bw, ch, ci i
	var cj, ck, cl i
	var aa, ax, cm, ay, ab, az, cn, ac, aA, co, ad, aB, cp, ae, aC, cq j
	var cr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bA, bD, bG, bL, bQ, bS, bU, bV, bY, b3, b6, ce, ci, ck
	bx = m.G0
	d = bx - 48
	m.G0 = d
	by = Fn47629(m, d+8, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	C = l0 + 52
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aD == 0 {
		goto h
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	D = aD
	aE = C
u:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 8)))
	bA = base.B2i32(v(ax) < v(aa))
	if v(ax) < v(aa) {
		goto v
	}
	q = D
w:
	if v(ax) < v(aa) {
		goto x
	}
	aF = 0
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+aF)), 0, 4)))
	if aG != 0 {
		D = aG
		aE = q
		goto u
	}
	if q == C {
		goto h
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(cm) <= v(aa) {
		aH = q
		goto z
	}
h:
	aH = C
z:
	if base.B2i32(aH != C) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ag = l0 + 156
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bC != 0 {
		goto A
	}
	bD = Fn9521(m, ag, -1)
	a = m.M
b:
	ck = Fn47634(m, d+8)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bw
	goto b
a:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ci = Fn47634(m, d+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto e
t:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bH == aI {
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, v(u(l0))+228)) = aJ
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 1))) = b(aj)
	*B(p.Add(a, v(u(f))+32)) = b(aj)
	*B(p.Add(a, v(u(f))+8)) = b(aj)
	*J(p.Add(a, u(f))) = 0
	ak = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = l2
	Fn47035(m, ak)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	E = g + 16
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 1))))
	al = i(*B(p.Add(a, v(u(g))+32)))
	aL = 0
	am = i(*B(p.Add(a, v(u(g))+8)))
	if am != 0 {
		H = aL
		goto i
	}
	F = l0 + 52
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aM == 0 {
		goto j
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	G = aM
	aN = F
E:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bL = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto F
	}
	s = G
G:
	if v(az) < v(ab) {
		goto H
	}
	aO = 0
I:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(G+aO)), 0, 4)))
	if aP != 0 {
		G = aP
		aN = s
		goto E
	}
	if s == F {
		goto j
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(cn) <= v(ab) {
		aQ = s
		goto J
	}
j:
	aQ = F
J:
	if base.B2i32(aQ != F) == 0 {
		H = aL
		goto i
	}
	Fn47516(m, l0+48, E)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = 1
i:
	K = g + 40
	if al&1 != 0 {
		h = H
		goto k
	}
	aR = l0 + 80
	bN = Fn47652(m, aR, K)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == l0+84 {
		h = H
		goto k
	}
	Fn47655(m, aR, K)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = 1
k:
	e = g + 100
	if r&1 != 0 {
		t = h
		goto d
	}
	aS = *I(p.Add(a, v(u(l0))+116))
	if aS == 0 {
		t = h
		goto d
	}
	aT = l0 + 116
	k = aS
	aU = aT
K:
	bQ = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	L = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aV = 0
O:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(k+aV)), 0, 4)))
	if aW != 0 {
		k = aW
		aU = L
		goto K
	}
	if L == aT {
		t = h
		goto d
	}
	if u(e) < u(L+16) {
		t = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	t = 1
d:
	if am != 0 {
		goto P
	}
	aX = 0
	N = l0 + 36
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aY == aX {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	O = aY
	aZ = N
Q:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 8)))
	bS = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto R
	}
	w = O
S:
	if v(aA) < v(ac) {
		goto T
	}
	a0 = 0
U:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(O+a0)), 0, 4)))
	if a1 != 0 {
		O = a1
		aZ = w
		goto Q
	}
	if w == N {
		goto l
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if v(co) <= v(ac) {
		a2 = w
		goto V
	}
l:
	a2 = N
V:
	if base.B2i32(a2 != N) == 0 {
		an = aX
		goto W
	}
P:
	a3 = 1
	if al&a3 != 0 {
		goto X
	}
	a4 = Fn47031(m, l0+64, K)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a5 = l0 + 68
	a6 = base.B2i32(a4 != a5)
	if a4 == a5 {
		y = a6
		goto f
	}
	if r&1 == 0 {
		goto m
	}
	y = a6
f:
	if am != 0 {
		ao = y
		goto Y
	}
	an = y
W:
	Q = l0 + 36
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bc == 0 {
		goto n
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	R = bc
	bd = Q
Z:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8)))
	bV = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto aa
	}
	z = R
ab:
	if v(aB) < v(ad) {
		goto ac
	}
	be = 0
ad:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(R+be)), 0, 4)))
	if bf != 0 {
		R = bf
		bd = z
		goto Z
	}
	if z == Q {
		goto n
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	if v(cp) <= v(ad) {
		bg = z
		goto ae
	}
n:
	bg = Q
ae:
	if bg != Q {
		at = an
		goto o
	}
	ao = an
Y:
	if al&1 != 0 {
		goto af
	}
	bh = Fn47031(m, l0+64, K)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = base.B2i32(bh != l0+68)
	if bh != l0+68 {
		goto ag
	}
	if r&1 == 0 {
		goto p
	}
ag:
	if bX == 0 {
		goto c
	}
	at = ao
o:
	if at == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47630(m, d+8, d+44)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+228))
	b9 = *I(p.Add(a, v(u(l0))+224))
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(ca) < u((b8-b9)>>2) {
		goto ah
	}
	Fn47636(m, l0+224, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ai:
	bn = *I(p.Add(a, v(u(l0))+36))
	if bn != 0 {
		goto aj
	}
	bw = 0
ak:
	goto B
v:
	q = aE
	goto w
x:
	aF = 4
	goto y
A:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	if bE == 0 {
		goto al
	}
	ah = l0 + 164
am:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(ai), base.Ui32(ai+1)))
	if ai != bF {
		goto am
	}
	bG = Fn9368(m, ah, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 104, 9685386)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	aK = 1
	*B(p.Add(a, v(u(c))+8)) = b(aK)
	*J(p.Add(a, u(c))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(aK)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	base.MemoryFill(m, c+40, i(0), i(56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027920
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11026808
	bJ = 1
	*B(p.Add(a, v(u(c))+96)) = b(bJ)
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	ak = c
	goto D
F:
	s = aN
	goto G
H:
	aO = 4
	goto I
L:
	L = aU
	goto M
N:
	aV = 4
	goto O
R:
	w = aZ
	goto S
T:
	a0 = 4
	goto U
m:
	P = l0 + 100
	a7 = *I(p.Add(a, v(u(l0))+100))
	if a7 == 0 {
		goto q
	}
	l = a7
	a8 = P
ao:
	bU = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	x = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	a9 = 0
as:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l+a9)), 0, 4)))
	if ba != 0 {
		l = ba
		a8 = x
		goto ao
	}
	if x == P {
		goto q
	}
	if u(x+16) <= u(e) {
		bb = x
		goto at
	}
q:
	bb = P
at:
	y = base.B2i32(bb != P)
	goto f
X:
	if r&1 != 0 {
		y = a3
		goto f
	}
	goto m
ap:
	x = a8
	goto aq
ar:
	a9 = 4
	goto as
aa:
	z = bd
	goto ab
ac:
	be = 4
	goto ad
c:
	Fn47638(m, l0, d+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l3)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	*I(p.Add(a, v(u(ap))+4)) = b0 + 1
	Fn47244(m, l0, ap)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	aq = l0 + 156
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if b2 != 0 {
		goto au
	}
	b3 = Fn9521(m, aq, -1)
	a = m.M
av:
	goto b
p:
	bi = *I(p.Add(a, v(u(l0))+100))
	if bi == 0 {
		goto c
	}
	bj = l0 + 100
	n = bi
	bk = bj
aw:
	bY = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	S = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bl = 0
aA:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n+bl)), 0, 4)))
	if bm != 0 {
		n = bm
		bk = S
		goto aw
	}
	if S == bj {
		goto c
	}
	if u(S+16) <= u(e) {
		at = ao
		goto o
	}
	goto c
af:
	if r&1 != 0 {
		goto c
	}
	goto p
ax:
	S = bk
	goto ay
az:
	bl = 4
	goto aA
au:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	if b4 == 0 {
		goto aB
	}
	ar = l0 + 164
aC:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(as), base.Ui32(as+1)))
	if as != b5 {
		goto aC
	}
	b6 = Fn9368(m, ar, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cc = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cc
	Fn47632(m, d+24, d+44)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bo = l0 + 36
	bp = bo
	T = bn
aD:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 8)))
	ce = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aE
	}
	A = T
aF:
	if v(aC) < v(ae) {
		goto aG
	}
	bq = 0
aH:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T+bq)), 0, 4)))
	if br != 0 {
		bp = A
		T = br
		goto aD
	}
	au = 0
	if A == bo {
		Z = au
		goto g
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(ae) < v(cq) {
		Z = au
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	if o == 0 {
		Z = au
		goto g
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bs != 0 {
		aw = bs
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+208))
	W = *I(p.Add(a, v(u(l0))+212))
	if V == W {
		goto s
	}
	X = 0
aI:
	Y = V + X
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cf != o {
		goto aJ
	}
	av = W - V - X + -4
	bt = Y + 4
	if bt != W {
		goto aK
	}
	bu = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Y + av
	aw = bu
r:
	*I(p.Add(a, v(u(o))+4)) = aw + 1
	Z = o
g:
	bw = Z
	goto ak
aE:
	A = bp
	goto aF
aG:
	bq = 4
	goto aH
s:
	aw = 0
	goto r
aJ:
	bv = X + 4
	if V+bv != W {
		X = bv
		goto aI
	}
	goto s
aK:
	if av == 0 {
		goto aM
	}
	base.MemoryCopy(m, Y, bt, av)
aM:
	cg = *I(p.Add(a, v(u(o))+4))
	bu = cg
	goto aL
}
func Fn47682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var af u
	a := m.M
	var by, d, bz, bA, C, aD, D, aE, bB, q, aF, aG, aH, bC, ag, bD i
	var bE, bF, ah, ai, bG, bH, bI, aI, aJ, f, aj, c, bJ, aK, aL, bK i
	var ak, bL, g, E, r, al, aM, am, F, aN, G, aO, bM, s, aP, aQ i
	var aR, bN, H, K, aS, bO, bP, bQ, h, e, aT, aU, k, aV, bR, L i
	var aW, aX, bS, t, aY, N, aZ, O, a0, bT, w, a1, a2, a3, a4, a5 i
	var bU, a6, a7, P, a8, l, a9, bV, x, ba, bb, bc, y, an, Q, bd i
	var R, be, bW, z, bf, bg, bh, ao, bi, bX, bY, bj, bk, n, bl, bZ i
	var S, bm, bn, b0, ap, b1, b2, aq, b3, b4, b5, ar, as, b6, b7, at i
	var b8, b9, ca, cb, cc, cd, ce, bo, bp, bq, T, cf, A, br, bs, au i
	var o, bt, V, W, X, Y, cg, av, bu, ch, bv, bw, aw, Z, bx, ci i
	var cj, ck, cl, cm i
	var aa, ax, cn, ay, ab, az, co, ac, aA, cp, ad, aB, cq, ae, aC, cr j
	var cs j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bM, bR, bT, bV, bW, bZ, b4, b7, cf, cj, cl
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47659(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	C = l0 + 52
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aD == 0 {
		goto h
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	D = aD
	aE = C
u:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 8)))
	bB = base.B2i32(v(ax) < v(aa))
	if v(ax) < v(aa) {
		goto v
	}
	q = D
w:
	if v(ax) < v(aa) {
		goto x
	}
	aF = 0
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+aF)), 0, 4)))
	if aG != 0 {
		D = aG
		aE = q
		goto u
	}
	if q == C {
		goto h
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(cn) <= v(aa) {
		aH = q
		goto z
	}
h:
	aH = C
z:
	if base.B2i32(aH != C) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ag = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ag, -1)
	a = m.M
b:
	cl = Fn47664(m, d+8)
	a = m.M
	cm = m.ExcPending
	if cm == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ci = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cj = Fn47664(m, d+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aI {
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, v(u(l0))+228)) = aJ
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(aj)
	*B(p.Add(a, v(u(f))+32)) = b(aj)
	*B(p.Add(a, v(u(f))+8)) = b(aj)
	*J(p.Add(a, u(f))) = 0
	ak = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = l2
	Fn46910(m, ak)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	E = g + 16
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	al = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	am = i(*B(p.Add(a, v(u(g))+8)))
	if am != 0 {
		H = aM
		goto i
	}
	F = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	G = aN
	aO = F
E:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bM = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto F
	}
	s = G
G:
	if v(az) < v(ab) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G+aP)), 0, 4)))
	if aQ != 0 {
		G = aQ
		aO = s
		goto E
	}
	if s == F {
		goto j
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(co) <= v(ab) {
		aR = s
		goto J
	}
j:
	aR = F
J:
	if base.B2i32(aR != F) == 0 {
		H = aM
		goto i
	}
	Fn47516(m, l0+48, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = 1
i:
	K = g + 40
	if al&1 != 0 {
		h = H
		goto k
	}
	aS = l0 + 80
	bO = Fn47513(m, aS, K)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == l0+84 {
		h = H
		goto k
	}
	Fn47517(m, aS, K)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = 1
k:
	e = g + 84
	if r&1 != 0 {
		t = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		t = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bR = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	L = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = L
		goto K
	}
	if L == aU {
		t = h
		goto d
	}
	if u(e) < u(L+16) {
		t = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = 1
d:
	if am != 0 {
		goto P
	}
	aY = 0
	N = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	O = aZ
	a0 = N
Q:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 8)))
	bT = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto R
	}
	w = O
S:
	if v(aA) < v(ac) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(O+a1)), 0, 4)))
	if a2 != 0 {
		O = a2
		a0 = w
		goto Q
	}
	if w == N {
		goto l
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if v(cp) <= v(ac) {
		a3 = w
		goto V
	}
l:
	a3 = N
V:
	if base.B2i32(a3 != N) == 0 {
		an = aY
		goto W
	}
P:
	a4 = 1
	if al&a4 != 0 {
		goto X
	}
	a5 = Fn46876(m, l0+64, K)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		y = a7
		goto f
	}
	if r&1 == 0 {
		goto m
	}
	y = a7
f:
	if am != 0 {
		ao = y
		goto Y
	}
	an = y
W:
	Q = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	R = bd
	be = Q
Z:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8)))
	bW = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto aa
	}
	z = R
ab:
	if v(aB) < v(ad) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(R+bf)), 0, 4)))
	if bg != 0 {
		R = bg
		be = z
		goto Z
	}
	if z == Q {
		goto n
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	if v(cq) <= v(ad) {
		bh = z
		goto ae
	}
n:
	bh = Q
ae:
	if bh != Q {
		at = an
		goto o
	}
	ao = an
Y:
	if al&1 != 0 {
		goto af
	}
	bi = Fn46876(m, l0+64, K)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if r&1 == 0 {
		goto p
	}
ag:
	if bY == 0 {
		goto c
	}
	at = ao
o:
	if at == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47660(m, d+8, d+44)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(l0))+228))
	ca = *I(p.Add(a, v(u(l0))+224))
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(cb) < u((b9-ca)>>2) {
		goto ah
	}
	Fn47666(m, l0+224, l3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	q = aE
	goto w
x:
	aF = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ah = l0 + 164
am:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(ai), base.Ui32(ai+1)))
	if ai != bG {
		goto am
	}
	bH = Fn9368(m, ah, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	aK = 1
	*B(p.Add(a, v(u(c))+8)) = b(aK)
	*J(p.Add(a, u(c))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(aK)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	aL = 40
	base.MemoryFill(m, c+aL, i(0), aL)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bK = 1
	*B(p.Add(a, v(u(c))+80)) = b(bK)
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	ak = c
	goto D
F:
	s = aO
	goto G
H:
	aP = 4
	goto I
L:
	L = aV
	goto M
N:
	aW = 4
	goto O
R:
	w = a0
	goto S
T:
	a1 = 4
	goto U
m:
	P = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = P
ao:
	bV = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	x = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = x
		goto ao
	}
	if x == P {
		goto q
	}
	if u(x+16) <= u(e) {
		bc = x
		goto at
	}
q:
	bc = P
at:
	y = base.B2i32(bc != P)
	goto f
X:
	if r&1 != 0 {
		y = a4
		goto f
	}
	goto m
ap:
	x = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	z = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47668(m, l0, d+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l3)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	*I(p.Add(a, v(u(ap))+4)) = b1 + 1
	Fn47256(m, l0, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	aq = l0 + 156
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if b3 != 0 {
		goto au
	}
	b4 = Fn9521(m, aq, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bZ = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	S = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = S
		goto aw
	}
	if S == bk {
		goto c
	}
	if u(S+16) <= u(e) {
		at = ao
		goto o
	}
	goto c
af:
	if r&1 != 0 {
		goto c
	}
	goto p
ax:
	S = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	if b5 == 0 {
		goto aB
	}
	ar = l0 + 164
aC:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	b6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(as), base.Ui32(as+1)))
	if as != b6 {
		goto aC
	}
	b7 = Fn9368(m, ar, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cd = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cd
	Fn47662(m, d+24, d+44)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ai
aj:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	T = bo
aD:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 8)))
	cf = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aE
	}
	A = T
aF:
	if v(aC) < v(ae) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(T+br)), 0, 4)))
	if bs != 0 {
		bq = A
		T = bs
		goto aD
	}
	au = 0
	if A == bp {
		Z = au
		goto g
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(ae) < v(cr) {
		Z = au
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	if o == 0 {
		Z = au
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		aw = bt
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+208))
	W = *I(p.Add(a, v(u(l0))+212))
	if V == W {
		goto s
	}
	X = 0
aI:
	Y = V + X
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cg != o {
		goto aJ
	}
	av = W - V - X + -4
	bu = Y + 4
	if bu != W {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Y + av
	aw = bv
r:
	*I(p.Add(a, v(u(o))+4)) = aw + 1
	Z = o
g:
	bx = Z
	goto ak
aE:
	A = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	aw = 0
	goto r
aJ:
	bw = X + 4
	if V+bw != W {
		X = bw
		goto aI
	}
	goto s
aK:
	if av == 0 {
		goto aM
	}
	base.MemoryCopy(m, Y, bu, av)
aM:
	ch = *I(p.Add(a, v(u(o))+4))
	bv = ch
	goto aL
}
func Fn47707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var af u
	a := m.M
	var by, d, bz, bA, C, aD, D, aE, bB, q, aF, aG, aH, bC, ag, bD i
	var bE, bF, ah, ai, bG, bH, bI, aI, aJ, f, aj, c, bJ, aK, aL, bK i
	var ak, bL, g, E, r, al, aM, am, F, aN, G, aO, bM, s, aP, aQ i
	var aR, bN, H, K, aS, bO, bP, bQ, h, e, aT, aU, k, aV, bR, L i
	var aW, aX, bS, t, aY, N, aZ, O, a0, bT, w, a1, a2, a3, a4, a5 i
	var bU, a6, a7, P, a8, l, a9, bV, x, ba, bb, bc, y, an, Q, bd i
	var R, be, bW, z, bf, bg, bh, ao, bi, bX, bY, bj, bk, n, bl, bZ i
	var S, bm, bn, b0, ap, b1, b2, aq, b3, b4, b5, ar, as, b6, b7, at i
	var b8, b9, ca, cb, cc, cd, ce, bo, bp, bq, T, cf, A, br, bs, au i
	var o, bt, V, W, X, Y, cg, av, bu, ch, bv, bw, aw, Z, bx, ci i
	var cj, ck, cl, cm i
	var aa, ax, cn, ay, ab, az, co, ac, aA, cp, ad, aB, cq, ae, aC, cr j
	var cs j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bM, bR, bT, bV, bW, bZ, b4, b7, cf, cj, cl
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47686(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	C = l0 + 52
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aD == 0 {
		goto h
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	D = aD
	aE = C
u:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 8)))
	bB = base.B2i32(v(ax) < v(aa))
	if v(ax) < v(aa) {
		goto v
	}
	q = D
w:
	if v(ax) < v(aa) {
		goto x
	}
	aF = 0
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+aF)), 0, 4)))
	if aG != 0 {
		D = aG
		aE = q
		goto u
	}
	if q == C {
		goto h
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(cn) <= v(aa) {
		aH = q
		goto z
	}
h:
	aH = C
z:
	if base.B2i32(aH != C) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ag = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ag, -1)
	a = m.M
b:
	cl = Fn47691(m, d+8)
	a = m.M
	cm = m.ExcPending
	if cm == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ci = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cj = Fn47691(m, d+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aI {
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, v(u(l0))+228)) = aJ
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(aj)
	*B(p.Add(a, v(u(f))+32)) = b(aj)
	*B(p.Add(a, v(u(f))+8)) = b(aj)
	*J(p.Add(a, u(f))) = 0
	ak = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = l2
	Fn46927(m, ak)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	E = g + 16
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	al = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	am = i(*B(p.Add(a, v(u(g))+8)))
	if am != 0 {
		H = aM
		goto i
	}
	F = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	G = aN
	aO = F
E:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bM = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto F
	}
	s = G
G:
	if v(az) < v(ab) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G+aP)), 0, 4)))
	if aQ != 0 {
		G = aQ
		aO = s
		goto E
	}
	if s == F {
		goto j
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(co) <= v(ab) {
		aR = s
		goto J
	}
j:
	aR = F
J:
	if base.B2i32(aR != F) == 0 {
		H = aM
		goto i
	}
	Fn47516(m, l0+48, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = 1
i:
	K = g + 40
	if al&1 != 0 {
		h = H
		goto k
	}
	aS = l0 + 80
	bO = Fn47513(m, aS, K)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == l0+84 {
		h = H
		goto k
	}
	Fn47517(m, aS, K)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = 1
k:
	e = g + 84
	if r&1 != 0 {
		t = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		t = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bR = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	L = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = L
		goto K
	}
	if L == aU {
		t = h
		goto d
	}
	if u(e) < u(L+16) {
		t = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = 1
d:
	if am != 0 {
		goto P
	}
	aY = 0
	N = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	O = aZ
	a0 = N
Q:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 8)))
	bT = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto R
	}
	w = O
S:
	if v(aA) < v(ac) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(O+a1)), 0, 4)))
	if a2 != 0 {
		O = a2
		a0 = w
		goto Q
	}
	if w == N {
		goto l
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if v(cp) <= v(ac) {
		a3 = w
		goto V
	}
l:
	a3 = N
V:
	if base.B2i32(a3 != N) == 0 {
		an = aY
		goto W
	}
P:
	a4 = 1
	if al&a4 != 0 {
		goto X
	}
	a5 = Fn46928(m, l0+64, K)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		y = a7
		goto f
	}
	if r&1 == 0 {
		goto m
	}
	y = a7
f:
	if am != 0 {
		ao = y
		goto Y
	}
	an = y
W:
	Q = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	R = bd
	be = Q
Z:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8)))
	bW = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto aa
	}
	z = R
ab:
	if v(aB) < v(ad) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(R+bf)), 0, 4)))
	if bg != 0 {
		R = bg
		be = z
		goto Z
	}
	if z == Q {
		goto n
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8)))
	if v(cq) <= v(ad) {
		bh = z
		goto ae
	}
n:
	bh = Q
ae:
	if bh != Q {
		at = an
		goto o
	}
	ao = an
Y:
	if al&1 != 0 {
		goto af
	}
	bi = Fn46928(m, l0+64, K)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if r&1 == 0 {
		goto p
	}
ag:
	if bY == 0 {
		goto c
	}
	at = ao
o:
	if at == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47687(m, d+8, d+44)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(l0))+228))
	ca = *I(p.Add(a, v(u(l0))+224))
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(cb) < u((b9-ca)>>2) {
		goto ah
	}
	Fn47693(m, l0+224, l3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	q = aE
	goto w
x:
	aF = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ah = l0 + 164
am:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(ai), base.Ui32(ai+1)))
	if ai != bG {
		goto am
	}
	bH = Fn9368(m, ah, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ay
	aK = 1
	*B(p.Add(a, v(u(c))+8)) = b(aK)
	*J(p.Add(a, u(c))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(aK)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	aL = 40
	base.MemoryFill(m, c+aL, i(0), aL)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bK = 1
	*B(p.Add(a, v(u(c))+80)) = b(bK)
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	ak = c
	goto D
F:
	s = aO
	goto G
H:
	aP = 4
	goto I
L:
	L = aV
	goto M
N:
	aW = 4
	goto O
R:
	w = a0
	goto S
T:
	a1 = 4
	goto U
m:
	P = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = P
ao:
	bV = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	x = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = x
		goto ao
	}
	if x == P {
		goto q
	}
	if u(x+16) <= u(e) {
		bc = x
		goto at
	}
q:
	bc = P
at:
	y = base.B2i32(bc != P)
	goto f
X:
	if r&1 != 0 {
		y = a4
		goto f
	}
	goto m
ap:
	x = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	z = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47695(m, l0, d+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l3)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	*I(p.Add(a, v(u(ap))+4)) = b1 + 1
	Fn47268(m, l0, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	aq = l0 + 156
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if b3 != 0 {
		goto au
	}
	b4 = Fn9521(m, aq, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bZ = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	S = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = S
		goto aw
	}
	if S == bk {
		goto c
	}
	if u(S+16) <= u(e) {
		at = ao
		goto o
	}
	goto c
af:
	if r&1 != 0 {
		goto c
	}
	goto p
ax:
	S = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	if b5 == 0 {
		goto aB
	}
	ar = l0 + 164
aC:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	b6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(as), base.Ui32(as+1)))
	if as != b6 {
		goto aC
	}
	b7 = Fn9368(m, ar, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cd = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cd
	Fn47689(m, d+24, d+44)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ai
aj:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	T = bo
aD:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 8)))
	cf = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aE
	}
	A = T
aF:
	if v(aC) < v(ae) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(T+br)), 0, 4)))
	if bs != 0 {
		bq = A
		T = bs
		goto aD
	}
	au = 0
	if A == bp {
		Z = au
		goto g
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(ae) < v(cr) {
		Z = au
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	if o == 0 {
		Z = au
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		aw = bt
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+208))
	W = *I(p.Add(a, v(u(l0))+212))
	if V == W {
		goto s
	}
	X = 0
aI:
	Y = V + X
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cg != o {
		goto aJ
	}
	av = W - V - X + -4
	bu = Y + 4
	if bu != W {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Y + av
	aw = bv
r:
	*I(p.Add(a, v(u(o))+4)) = aw + 1
	Z = o
g:
	bx = Z
	goto ak
aE:
	A = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	aw = 0
	goto r
aJ:
	bw = X + 4
	if V+bw != W {
		X = bw
		goto aI
	}
	goto s
aK:
	if av == 0 {
		goto aM
	}
	base.MemoryCopy(m, Y, bu, av)
aM:
	ch = *I(p.Add(a, v(u(o))+4))
	bv = ch
	goto aL
}
func Fn51282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, bf, bg, Q, bh, bi, bj, R, bk, bl, bm, S, bn, bo, bp i
	var T, bq, br, bs, bt, bu, bv, bw, bx, by, bz, V, bA, bB, bC, W i
	var X, bD, Y, Z, aa, bE, bF, bG, ab, ac, bH, ad, ae, bI, bJ, bK i
	var bL, af, bM, bN, bO, ag, ah, bP, ai, aj, ak, bQ, bR, bS, al, am i
	var bT, an, ao, bU, bV, bW, bX, ap, bY, bZ, b0, aq, ar, b1, as, at i
	var au, b2, av, c, b3, aw, b4, b5, b6, b7, ax, b8, d, b9, ay, ca i
	var az, cb, cc, t, aA, o, cd, aB, ce, w, x, cf, cg, aC, ch, ci i
	var cj, ck, cl, aD, cm, aE, e, cn, aF, co, cp, cq, cr, aG, cs, f i
	var ct, aH, cu, aI, cv, cw, y, aJ, q, cx, aK, cy, z, A, cz, cA i
	var aL, cB, cC, cD, cE, cF, aM, cG, aN, g, cH, aO, cI, cJ, cK, cL i
	var aP, cM, k, cN, aQ, cO, aR, cP, cQ, C, aS, r, cR, aT, cS, D i
	var E, cT, cU, aU, cV, cW, cX, cY, cZ, aV, c0, aW, l, c1, aX, c2 i
	var c3, c4, c5, aY, c6, n, c7, aZ, c8, a0, c9, da, F, a1, s, db i
	var a2, dc, G, K, dd, de, a3, df, dg, dh, di, dj, a4, dk, dl, dm i
	var a5, dn, do, dp i
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, a6, a7, L, a8, a9 j
	var N, ba, bb, O, bc, bd, P, dB j
	_, _, _, _, _, _, _, _, _, _ = bf, bl, bs, bu, bw, by, bI, bK, bU, bW
	be = m.G0
	b = be - 16
	m.G0 = b
	bf = Fn48772(m, l0, l1, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Q = 456059
	bh = Fn17637(m, l2, Q)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bj = *I(p.Add(a, u(l2)))
	if bh != bi+bj*48 {
		goto g
	}
h:
	bl = Fn48773(m, l0+136, l2, 396023)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	S = 455635
	bn = Fn17637(m, l2, S)
	a = m.M
	bo = *I(p.Add(a, v(u(l2))+16))
	bp = *I(p.Add(a, u(l2)))
	if bn == bo+bp*48 {
		goto f
	}
	T = Fn25611(m, l2, S)
	a = m.M
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 22, 1))))
	if bq&64 == 0 {
		goto f
	}
	br = *I(p.Add(a, u(T)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 4))) = br
f:
	bs = Fn48773(m, l0+148, l2, 81146)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn48776(m, l0+164, l2, 537621)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn48773(m, l0+196, l2, 373102)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn48773(m, l0+208, l2, 373007)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	V = 99182
	bA = Fn17637(m, l2, V)
	a = m.M
	bB = *I(p.Add(a, v(u(l2))+16))
	bC = *I(p.Add(a, u(l2)))
	if bA != bB+bC*48 {
		goto i
	}
	Z = 1
j:
	if Z != 0 {
		goto k
	}
	ds = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = u(ds)
k:
	*J(p.Add(a, v(u(b))+8)) = 0
	aa = 389354
	bE = Fn17637(m, l2, aa)
	a = m.M
	bF = *I(p.Add(a, v(u(l2))+16))
	bG = *I(p.Add(a, u(l2)))
	if bE != bF+bG*48 {
		goto l
	}
	ae = 1
m:
	if ae != 0 {
		goto n
	}
	du = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = u(du)
n:
	bI = Fn48773(m, l0+232, l2, 282024)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn48773(m, l0+244, l2, 1031830)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = 0
	af = 350472
	bM = Fn17637(m, l2, af)
	a = m.M
	bN = *I(p.Add(a, v(u(l2))+16))
	bO = *I(p.Add(a, u(l2)))
	if bM != bN+bO*48 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	dw = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = u(dw)
q:
	*J(p.Add(a, v(u(b))+8)) = 0
	ak = 389351
	bQ = Fn17637(m, l2, ak)
	a = m.M
	bR = *I(p.Add(a, v(u(l2))+16))
	bS = *I(p.Add(a, u(l2)))
	if bQ != bR+bS*48 {
		goto r
	}
	ao = 1
s:
	if ao != 0 {
		goto t
	}
	dy = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = u(dy)
t:
	bU = Fn48773(m, l0+264, l2, 282021)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn48773(m, l0+276, l2, 1031797)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = 0
	ap = 350350
	bY = Fn17637(m, l2, ap)
	a = m.M
	bZ = *I(p.Add(a, v(u(l2))+16))
	b0 = *I(p.Add(a, u(l2)))
	if bY != bZ+b0*48 {
		goto u
	}
	at = 1
v:
	if at != 0 {
		goto w
	}
	dA = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = u(dA)
w:
	au = 141830
	b2 = m.G0
	av = 32
	c = b2 - av
	m.G0 = c
	b3 = Fn9478(m, au)
	a = m.M
	aw = c + 24
	a6 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = a6
	*I(p.Add(a, u(aw))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = a6
	b4 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 2))) = h(b4)
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(b3)
	Fn17639(m, c+4, l2, c+8)
	a = m.M
	b5 = *I(p.Add(a, v(u(c))+4))
	m.G0 = c + av
	b6 = *I(p.Add(a, v(u(l2))+16))
	b7 = *I(p.Add(a, u(l2)))
	if b5 == b6+b7*48 {
		goto b
	}
	ax = 141830
	b8 = m.G0
	d = b8 - 32
	m.G0 = d
	b9 = Fn9478(m, ax)
	a = m.M
	ay = d + 16
	a7 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = a7
	*I(p.Add(a, u(ay))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = a7
	ca = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))) = h(ca)
	*J(p.Add(a, u(d))) = base.I64_extend_i32_u(b9)
	Fn17639(m, d+28, l2, d)
	a = m.M
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	cb = *I(p.Add(a, v(u(l2))+16))
	cc = *I(p.Add(a, u(l2)))
	if az == cb+cc*48 {
		goto x
	}
	o = az + 24
y:
	m.G0 = d + 32
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 22, 2))))
	if cd != 4 {
		goto b
	}
	aB = *I(p.Add(a, u(o)))
	if aB == 0 {
		goto b
	}
	ce = *I(p.Add(a, v(u(o))+16))
	w = ce
	x = aB*24 + -24
z:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 332, 4)))
	aC = m.T0[cg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 184, 4)))
	ck = m.T0[cj].(func(*base.Module, i, i, i) i)(m, aC, l1, w)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto b
	}
	if x != 0 {
		w = w + 24
		x = x + -24
		goto z
	}
b:
	aD = 100835
	cm = m.G0
	aE = 32
	e = cm - aE
	m.G0 = e
	cn = Fn9478(m, aD)
	a = m.M
	aF = e + 24
	a8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = a8
	*I(p.Add(a, u(aF))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = a8
	co = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 2))) = h(co)
	*J(p.Add(a, v(u(e))+8)) = base.I64_extend_i32_u(cn)
	Fn17639(m, e+4, l2, e+8)
	a = m.M
	cp = *I(p.Add(a, v(u(e))+4))
	m.G0 = e + aE
	cq = *I(p.Add(a, v(u(l2))+16))
	cr = *I(p.Add(a, u(l2)))
	if cp == cq+cr*48 {
		goto c
	}
	aG = 100835
	cs = m.G0
	f = cs - 32
	m.G0 = f
	ct = Fn9478(m, aG)
	a = m.M
	aH = f + 16
	a9 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = a9
	*I(p.Add(a, u(aH))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a9
	cu = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))) = h(cu)
	*J(p.Add(a, u(f))) = base.I64_extend_i32_u(ct)
	Fn17639(m, f+28, l2, f)
	a = m.M
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	cv = *I(p.Add(a, v(u(l2))+16))
	cw = *I(p.Add(a, u(l2)))
	if aI == cv+cw*48 {
		goto A
	}
	q = aI + 24
B:
	m.G0 = f + 32
	cx = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 22, 2))))
	if cx != 4 {
		goto c
	}
	aK = *I(p.Add(a, u(q)))
	if aK == 0 {
		goto c
	}
	cy = *I(p.Add(a, v(u(q))+16))
	z = cy
	A = aK*24 + -24
C:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 348, 4)))
	aL = m.T0[cA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 116, 4)))
	cE = m.T0[cD].(func(*base.Module, i, i, i) i)(m, aL, l1, z)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto c
	}
	if A != 0 {
		z = z + 24
		A = A + -24
		goto C
	}
c:
	aM = 107068
	cG = m.G0
	aN = 32
	g = cG - aN
	m.G0 = g
	cH = Fn9478(m, aM)
	a = m.M
	aO = g + 24
	ba = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = ba
	*I(p.Add(a, u(aO))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = ba
	cI = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 30, 2))) = h(cI)
	*J(p.Add(a, v(u(g))+8)) = base.I64_extend_i32_u(cH)
	Fn17639(m, g+4, l2, g+8)
	a = m.M
	cJ = *I(p.Add(a, v(u(g))+4))
	m.G0 = g + aN
	cK = *I(p.Add(a, v(u(l2))+16))
	cL = *I(p.Add(a, u(l2)))
	if cJ == cK+cL*48 {
		goto d
	}
	aP = 107068
	cM = m.G0
	k = cM - 32
	m.G0 = k
	cN = Fn9478(m, aP)
	a = m.M
	aQ = k + 16
	bb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = bb
	*I(p.Add(a, u(aQ))) = aP
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bb
	cO = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 2))) = h(cO)
	*J(p.Add(a, u(k))) = base.I64_extend_i32_u(cN)
	Fn17639(m, k+28, l2, k)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	cP = *I(p.Add(a, v(u(l2))+16))
	cQ = *I(p.Add(a, u(l2)))
	if aR == cP+cQ*48 {
		goto D
	}
	r = aR + 24
E:
	m.G0 = k + 32
	cR = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 22, 2))))
	if cR != 4 {
		goto d
	}
	aT = *I(p.Add(a, u(r)))
	if aT == 0 {
		goto d
	}
	cS = *I(p.Add(a, v(u(r))+16))
	D = cS
	E = aT*24 + -24
F:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 444, 4)))
	aU = m.T0[cU].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 88, 4)))
	cY = m.T0[cX].(func(*base.Module, i, i, i) i)(m, aU, l1, D)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto d
	}
	if E != 0 {
		D = D + 24
		E = E + -24
		goto F
	}
d:
	aV = 125809
	c0 = m.G0
	aW = 32
	l = c0 - aW
	m.G0 = l
	c1 = Fn9478(m, aV)
	a = m.M
	aX = l + 24
	bc = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = bc
	*I(p.Add(a, u(aX))) = aV
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bc
	c2 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 30, 2))) = h(c2)
	*J(p.Add(a, v(u(l))+8)) = base.I64_extend_i32_u(c1)
	Fn17639(m, l+4, l2, l+8)
	a = m.M
	c3 = *I(p.Add(a, v(u(l))+4))
	m.G0 = l + aW
	c4 = *I(p.Add(a, v(u(l2))+16))
	c5 = *I(p.Add(a, u(l2)))
	if c3 == c4+c5*48 {
		goto e
	}
	aY = 125809
	c6 = m.G0
	n = c6 - 32
	m.G0 = n
	c7 = Fn9478(m, aY)
	a = m.M
	aZ = n + 16
	bd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = bd
	*I(p.Add(a, u(aZ))) = aY
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bd
	c8 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 2))) = h(c8)
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(c7)
	Fn17639(m, n+28, l2, n)
	a = m.M
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	c9 = *I(p.Add(a, v(u(l2))+16))
	da = *I(p.Add(a, u(l2)))
	if a0 == c9+da*48 {
		goto G
	}
	s = a0 + 24
H:
	m.G0 = n + 32
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 22, 2))))
	if db != 4 {
		goto e
	}
	a2 = *I(p.Add(a, u(s)))
	if a2 == 0 {
		goto e
	}
	dc = *I(p.Add(a, v(u(s))+16))
	G = dc
	K = a2*24 + -24
I:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 372, 4)))
	a3 = m.T0[de].(func(*base.Module, i) i)(m, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 176, 4)))
	di = m.T0[dh].(func(*base.Module, i, i, i) i)(m, a3, l1, G)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		goto e
	}
	if K != 0 {
		G = G + 24
		K = K + -24
		goto I
	}
e:
	a4 = 455581
	dk = Fn17637(m, l2, a4)
	a = m.M
	dl = *I(p.Add(a, v(u(l2))+16))
	dm = *I(p.Add(a, u(l2)))
	if dk != dl+dm*48 {
		goto J
	}
K:
	do = Fn49856(m, l1, l0+448, l2, 456752)
	a = m.M
	dp = m.ExcPending
	if dp == 0 {
		m.G0 = b + 16
		return do
	}
a:
	return 0
g:
	R = Fn25611(m, l2, Q)
	a = m.M
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 23, 1))))
	if bk&1 == 0 {
		goto L
	}
	dq = *J(p.Add(a, u(R)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = dq
L:
	goto h
i:
	W = 1
	X = Fn25611(m, l2, V)
	a = m.M
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 23, 1))))
	if bD&W == 0 {
		Y = W
		goto M
	}
	dr = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = dr
	Y = 0
M:
	Z = Y
	goto j
l:
	ab = 1
	ac = Fn25611(m, l2, aa)
	a = m.M
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 23, 1))))
	if bH&ab == 0 {
		ad = ab
		goto N
	}
	dt = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = dt
	ad = 0
N:
	ae = ad
	goto m
o:
	ag = 1
	ah = Fn25611(m, l2, af)
	a = m.M
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 23, 1))))
	if bP&ag == 0 {
		ai = ag
		goto O
	}
	dv = *J(p.Add(a, u(ah)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = dv
	ai = 0
O:
	aj = ai
	goto p
r:
	al = 1
	am = Fn25611(m, l2, ak)
	a = m.M
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 23, 1))))
	if bT&al == 0 {
		an = al
		goto P
	}
	dx = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = dx
	an = 0
P:
	ao = an
	goto s
u:
	aq = 1
	ar = Fn25611(m, l2, ap)
	a = m.M
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 23, 1))))
	if b1&aq == 0 {
		as = aq
		goto Q
	}
	dz = *J(p.Add(a, u(ar)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = dz
	as = 0
Q:
	at = as
	goto v
x:
	t = m.G1
	aA = t + 400
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(t+416)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(t+408)), 0, 8))) = L
	o = aA
	goto y
A:
	y = m.G1
	aJ = y + 400
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(y+416)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(y+408)), 0, 8))) = N
	q = aJ
	goto B
D:
	C = m.G1
	aS = C + 400
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(C+416)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(C+408)), 0, 8))) = O
	r = aS
	goto E
G:
	F = m.G1
	a1 = F + 400
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(F+416)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(F+408)), 0, 8))) = P
	s = a1
	goto H
J:
	a5 = Fn25611(m, l2, a4)
	a = m.M
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 23, 1))))
	if dn&1 == 0 {
		goto R
	}
	dB = *J(p.Add(a, u(a5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = dB
R:
	goto K
}
func Fn52023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, k, d, bV, R, bW, bX, aQ, A, aR, bY, r, T, aS, bZ, b0 i
	var b1, aT, aU, aV, b2, aW, al, aX, C, b3, aY, l, aZ, b4, a0, V i
	var am, b5, b6, s, t, w, W, a1, a2, b7, D, E, a3, a4, an, F i
	var G, H, X, a5, a6, ao, ap, a7, K, aq, a8, a9, b8, b9, ar, ba i
	var bb, bc, as, L, Y, bd, n, be, ca, at, bf, bg, bh, cb, bi, x i
	var cc, N, Z, cd, bj, O, aa, au, ab, av, bk, f, P, o, c, bl i
	var bm, bn, aw, bo, bp, bq, ce, ax, ac, br, ay, ad, az, ae, cf, bs i
	var aA, aB, af, aC, aD, ag, cg, bt, bu, aE, g, h, bv, aF, bw, aG i
	var aH, bx, ch, by, q, ah, ai, aI, bz, ci, aJ, bA, aK, cj, bB, aL i
	var ck, bC, y, bD, bE, aM, bF, bG, bH, bI, z, cl, bJ, cm, aj, cn i
	var co, aN, aO, cp, bK, bL, cq, bM, cr, cs, ak, ct, cu, Q i
	var cv, bN, bO, bP, bQ, aP, bR, bS, bT, e j
	bU = m.G0
	k = bU - 16
	m.G0 = k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	if u(d) <= u(l0) {
		A = l0
		goto h
	}
	bV = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	R = l0
w:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+1+bW)), 0, 1))))
	if bX&8 == 0 {
		A = R
		goto h
	}
	aQ = R + 1
	if aQ != d {
		R = aQ
		goto w
	}
	A = d
h:
	aR = 8
	if A == d {
		z = aR
		goto d
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	r = A
	T = bY
x:
	if u(d+-1) <= u(r) {
		goto i
	}
	if T&255 != 48 {
		goto i
	}
	aS = 48
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	if bZ == aS {
		r = r + 1
		T = aS
		goto x
	}
	b0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(b0)
	aV = l1 + 12
y:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aW = base.B2i32(b2 == 43)
	al = aV
	aX = 0
z:
	C = r + aW
	if u(C) < u(d) {
		goto A
	}
	s = C
	t = C
	w = 0
f:
	*I(p.Add(a, u(l2))) = t
	W = s - C
	if 0-W == w {
		z = aR
		goto d
	}
	a1 = 8
	a2 = 9
	b7 = base.I32_div_s(w+a1, a2)
	D = base.I32_div_s(W+a1, a2)
	E = *I(p.Add(a, v(u(l1))+8))
	if E < b7+D {
		goto B
	}
	an = D
	F = 0
	G = w
	H = W
	X = 1
j:
	*I(p.Add(a, v(u(l1))+4)) = G
	*I(p.Add(a, u(l1))) = H
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	a6 = a5 + an<<2
	if H == 0 {
		goto k
	}
	ao = H
	ap = a6
	a7 = s
C:
	K = 8
	aq = 11140224
	a8 = 0
D:
	a9 = a7 + K + -9
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = (b8+-48)*b9 + a8
	if K == 0 {
		goto E
	}
	ba = K + -1
	if ao+ba != 8 {
		K = ba
		aq = aq + 4
		a8 = ar
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+-4)), 0, 4))) = ar
k:
	if G == 0 {
		goto l
	}
	as = s
	L = G
	Y = a6
F:
	bd = 0
	n = bd
	be = bd
G:
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(as+1+n)), 0, 1))))
	at = be*10 + ca + -48
	if n == 8 {
		goto H
	}
	bf = n + 1
	if L != bf {
		n = bf
		be = at
		goto G
	}
	bg = 9 - L
	if 8 < u(bg) {
		goto I
	}
	bh = bg
J:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(bh<<2)), 11140224, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = cb * at
l:
	x = t + 1
	if u(d) <= u(x) {
		goto m
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if cc|32 != 101 {
		goto m
	}
	N = k + 12
	Z = k + 8
	cd = m.G0
	bj = cd - 16
	if N != 0 {
		goto K
	}
	O = x
L:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aa == 9 {
		goto n
	}
	if aa == 32 {
		goto n
	}
	if aa == 0 {
		goto M
	}
	f = bj + 12
	P = O
	o = aa
	c = O + 65535
N:
	if o != 45 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = -1
	bl = P + 1
	if bl == c {
		y = f
		goto a
	}
	aw = bl
	bo = 8
	bp = 368547758
	bq = 92233720
P:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	ax = ce
	ac = aw
	br = bo
	ay = bp
	ad = bq
Q:
	if ax&255 != 48 {
		goto R
	}
	az = ac
S:
	ae = az + 1
	if ae != c {
		goto T
	}
	aM = 0
	bF = c
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = bF
	if o == 45 {
		goto V
	}
	bT = base.I64_extend_i32_u(aM)
W:
	e = bT
b:
	bG = *I(p.Add(a, v(u(k))+12))
	if bG == x {
		aj = F
		goto g
	}
	*I(p.Add(a, u(l2))) = bG
	bH = *I(p.Add(a, v(u(k))+8))
	if bH <= 0 {
		goto X
	}
	z = 8
d:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4))) = bJ
	*B(p.Add(a, v(u(l1))+12)) = b(bJ)
	*J(p.Add(a, u(l1))) = 1
	Q = z
e:
	m.G0 = k + 16
	return Q
o:
	cp = *I(p.Add(a, u(l1)))
	bK = 8
	bL = 9
	cq = base.I32_div_s(cp+bK, bL)
	bM = 2
	cr = *I(p.Add(a, v(u(l1))+4))
	cs = base.I32_div_s(cr+bK, bL)
	ak = aO
Y:
	if u(aO+cq<<(uint(bM)%32)+cs<<(uint(bM)%32)) <= u(ak) {
		goto Z
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if ct == 0 {
		ak = ak + 4
		goto Y
	}
	Q = aN
	goto e
m:
	if aX == 0 {
		Q = F
		goto e
	}
	aN = F
	aO = a5
	goto o
g:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if cn != 1 {
		Q = aj
		goto e
	}
	co = *I(p.Add(a, v(u(l1))+16))
	aN = aj
	aO = co
	goto o
aa:
	if X == 0 {
		aj = 2
		goto g
	}
	cm = Fn52021(m, l1, base.I32_wrap_i64(e))
	a = m.M
	aj = cm
	goto g
i:
	b1 = base.B2i32(T&255 == 45)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(b1)
	aT = l1 + 12
	aU = 1
	if T&255 == 45 {
		aW = aU
		al = aT
		aX = aU
		goto z
	}
	aV = aT
	goto y
A:
	b3 = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	aY = b3 + 1
	l = C
ab:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+aZ)), 0, 1))))
	if b4&4 == 0 {
		goto ac
	}
	a0 = l + 1
	if a0 != d {
		l = a0
		goto ab
	}
	s = d
	t = d
	w = 0
	goto f
ac:
	if aZ != 46 {
		s = l
		t = l
		w = 0
		goto f
	}
	V = 1
ad:
	am = l + V
	if u(d) <= u(am) {
		goto ae
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+b5)), 0, 1))))
	if b6&4 != 0 {
		V = V + 1
		goto ad
	}
ae:
	s = l
	t = am
	w = V + -1
	goto f
B:
	if !(E < D) {
		a3 = 1
		an = D
		F = a3
		G = (E - D) * 9
		H = W
		X = a3
		goto j
	}
	a4 = 0
	an = E
	F = 2
	G = a4
	H = E * 9
	X = a4
	goto j
E:
	bb = ap + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4))) = ar
	bc = ao + K
	if bc != 9 {
		ao = bc + -9
		ap = bb
		a7 = a9
		goto C
	}
	goto k
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = at
	bi = -1
	if L+bi != n {
		as = as + n + 1
		L = n ^ bi + L
		Y = Y + 4
		goto F
	}
	goto l
I:
	bh = 0
	goto J
p:
	aM = bD
	bF = bE
	goto U
c:
	*I(p.Add(a, u(Z))) = 34
	if o == 45 {
		goto af
	}
	bS = -1
ag:
	e = bS
	goto b
q:
	e = bR
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 33
	bR = 0
	goto q
K:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if x == au {
		y = N
		goto a
	}
	ab = x
ah:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if av == 32 {
		goto ai
	}
	if av != 9 {
		f = N
		P = ab
		o = av
		c = au
		goto N
	}
ai:
	bk = ab + 1
	if bk != au {
		ab = bk
		goto ah
	}
	y = N
	goto a
M:
	y = bj + 12
	goto a
n:
	O = O + 1
	goto L
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 0
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if bm != 43 {
		ax = bm
		ac = P
		br = 15
		ay = 737095516
		ad = 184467440
		goto Q
	}
	bn = P + 1
	if bn == c {
		y = f
		goto a
	}
	aw = bn
	bo = 15
	bp = 737095516
	bq = 184467440
	goto P
r:
	if u(c) < u(aB) {
		goto aj
	}
	aC = aB
ak:
	if af == aC {
		g = aA
		h = af
		goto al
	}
	aD = aA
	ag = af
am:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bt = (cg + -48) & 255
	if 9 < u(bt) {
		bD = aD
		bE = ag
		goto p
	}
	bu = aD*10 + bt
	aE = ag + 1
	if aE != aC {
		aD = bu
		ag = aE
		goto am
	}
	g = bu
	h = aE
al:
	if h == c {
		bD = g
		bE = h
		goto p
	}
	bv = h + 9
	if u(c) < u(bv) {
		goto an
	}
	aF = bv
ao:
	bw = 0
	aG = bw
	aH = bw
ap:
	bx = h + aG
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	by = (ch + -48) & 255
	if 9 < u(by) {
		aI = bx
		bz = aH
		goto aq
	}
	q = aH*10 + by
	ah = aG + 1
	ai = h + ah
	if ai != aF {
		aG = ah
		aH = q
		goto ap
	}
	if aF != c {
		goto ar
	}
	if ah == 9 {
		goto s
	}
	aI = ai
	bz = q
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aI
	cv = j(*U(p.Add(a, base.MemoryEA(m, v(u((aI-h)<<2)), 14720672, 4))))
	bN = cv*base.I64_extend_i32_u(g) + base.I64_extend_i32_u(bz)
	if o == 45 {
		goto as
	}
	bO = bN
at:
	e = bO
	goto b
R:
	bs = ax + -48
	if 9 < u(bs&255) {
		y = f
		goto a
	}
	aA = bs & 255
	aB = ac + 9
	af = ac + 1
	goto r
au:
	aA = 0
	aB = az + 10
	af = ae
	goto r
T:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if cf == 48 {
		az = ae
		goto S
	}
	goto au
aj:
	aC = c
	goto ak
an:
	aF = c
	goto ao
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aK
	aP = base.I64_extend_i32_u(q)*10 + base.I64_extend_i32_u(g)*10000000000 + base.I64_extend_i32_u(aJ)&255
	if o != 45 {
		bR = aP
		goto q
	}
	if 9223372036854775808 < v(aP) {
		goto c
	}
	e = 0 - aP
	goto b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ai
	bP = base.I64_extend_i32_u(g)*1000000000 + base.I64_extend_i32_u(q)
	if o == 45 {
		goto av
	}
	bQ = bP
aw:
	e = bQ
	goto b
ar:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	aJ = ci + -48
	if 9 < u(aJ&255) {
		goto s
	}
	bA = h + ah
	aK = bA + 1
	if aK == c {
		goto t
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	bB = cj + -48
	if 9 < u(bB&255) {
		goto t
	}
	aL = bA + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aL
	if aL == c {
		goto ax
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if u((ck+-48)&255) < 10 {
		goto c
	}
	if u(g) <= u(ad) {
		goto u
	}
	goto c
as:
	bO = 0 - bN
	goto at
u:
	bC = bB + aJ*10
	if g != ad {
		goto v
	}
	if u(ay) < u(q) {
		goto c
	}
	if q != ay {
		goto v
	}
	if u(br) < u(bC&255) {
		goto c
	}
v:
	e = base.I64_extend_i32_u(q)*100 + base.I64_extend_i32_u(g)*100000000000 + base.I64_extend_i32_u(bC)&255
	goto b
ax:
	if u(ad) < u(g) {
		goto c
	}
	goto u
av:
	bQ = 0 - bP
	goto aw
af:
	bS = j(-9223372036854775807 - 1)
	goto ag
V:
	bT = base.I64_extend_i32_s(0 - aM)
	goto W
X:
	bI = 2
	if 1073741823 < e {
		z = bI
		goto d
	}
	if -1 < e {
		goto ay
	}
	if bH == 0 {
		z = bI
		goto d
	}
ay:
	if X&base.B2i32(e < -1073741824) == 0 {
		goto aa
	}
	z = 1
	goto d
Z:
	cu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(cu)
	Q = aN
	goto e
}
func Fn53140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dp, c, g, at, au, dq, ac, h, F, av, dr, ds, dt, du, bp, bq i
	var dv, br, bs, bt, bu, dw, dx, dy, dz, dA, bv, bw, aw, ax, dB, ad i
	var k, G, bx, ay, dC, dD, dE, dF, by, bz, dG, bA, bB, bC, dH, dI i
	var dJ, dK, dL, az, bD, aA, dM, ae, l, H, bE, aB, dN, dO, dP, dQ i
	var bF, dR, bG, bH, bI, bJ, dS, dT, dU, dV, dW, aC, aD, aE, dX, af i
	var n, K, bK, aF, dY, dZ, d0, d1, bL, d2, bM, bN, bO, d3, d4, d5 i
	var d6, d7, aG, bP, aH, d8, ag, o, L, bQ, aI, d9, ea, eb, ec, bR i
	var ed, bS, bT, bU, bV, ee, ef, eg, eh, ei, bW, aJ, aK, ej, ah, q i
	var N, bX, aL, ek, el, em, en, bY, bZ, eo, b0, b1, b2, ep, eq, er i
	var es, et, b3, aa, ai, b4, eu, d, b5, Z, ab, aM, ev, e, b6, b7 i
	var aN, ew, aj, r, O, b8, aO, ex, ey, ez, eA, b9, ca, eB, cb, cc i
	var cd, ce, eC, eD, eE, eF, eG, aP, cf, aQ, eH, ak, s, P, cg, aR i
	var eI, eJ, eK, eL, ch, ci, eM, cj, ck, cl, eN, eO, eP, eQ, eR, cm i
	var aS, aT, eS, al, t, Q, cn, aU, eT, eU, eV, eW, co, cp, eX, cq i
	var cr, cs, eY, eZ, e0, e1, e2, aV, ct, aW, e3, am, w, R, cu, aX i
	var e4, e5, e6, e7, cv, e8, cw, cx, cy, cz, e9, fa, fb, fc, fd, cA i
	var cB, aY, aZ, fe, an, x, T, cC, a0, ff, fg, fh, fi, cD, cE, fj i
	var cF, cG, cH, fk, fl, fm, fn, fo, a1, cI, a2, fp, ao, y, U, cJ i
	var a3, fq, fr, fs, ft, cK, fu, cL, cM, cN, cO, fv, fw, fx, fy, fz i
	var a4, a5, a6, fA, ap, z, V, cP, a7, fB, fC, fD, fE, cQ, fF, cR i
	var cS, cT, fG, fH, fI, fJ, fK, a8, cU, a9, fL, aq, A, W, cV, ba i
	var fM, fN, fO, fP, cW, fQ, cX, cY, cZ, c0, fR, fS, fT, fU, fV, c1 i
	var bb, bc, fW, ar, C, X, c2, bd, fX, fY, fZ, f0, c3, c4, f1, c5 i
	var c6, c7, f2, f3, f4, f5, f6, c8, c9, da, be, E, bf, bg, bh, bi i
	var bj, f7, f8, db, f9, ga, as, D, dc, dd, gb, gc, gd, de, ge, df i
	var gf, dg, Y, gg, gh, gi, dh, di, dj, dk, f i
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, dl, gt, bk, gu, gv, gw, gx j
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN j
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 j
	var g4, g5, g6, dm, g7, bl, g8, g9, ha, hb, hc, hd, he, hf, hg, hh j
	var dn, hi, bm, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv j
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL j
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 j
	var h2, do, h3, bn, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig j
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw j
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, bo, iJ, iK, iL j
	var iM, iN j
	dp = m.G0
	c = dp - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	g = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		f = g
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	*I(p.Add(a, v(u(c))+24)) = l0 + 32
	cA = l0 + 64
	*I(p.Add(a, v(u(c))+20)) = cA
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	h3 = *J(p.Add(a, v(u(l0))+16))
	bn = *J(p.Add(a, v(u(l0))+48))
	if v(h3) < v(bn) {
		goto m
	}
	if v(do) <= v(bn) {
		goto b
	}
	cB = 24
	aY = 20
	aZ = 0
	fe = m.G0
	an = fe - 32
	m.G0 = an
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+aY)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+cB)), 0, 4)))
	cC = 8
	a0 = T + cC
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, u(a0))) = aZ
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	fh = *I(p.Add(a, u(T)))
	*J(p.Add(a, u(T))) = 0
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(x+cC)), 0, 4)))
	*I(p.Add(a, u(a0))) = fi
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(T))) = h4
	cD = 28
	cE = T + cD
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4)))
	cF = T + aY
	h5 = *J(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 8)))
	h6 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))) = b(aZ)
	*B(p.Add(a, u(x))) = b(aZ)
	cG = an + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 8))) = h5
	cH = an + cB
	*I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4))) = fj
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(x+cD)), 0, 4)))
	*I(p.Add(a, u(cE))) = fk
	h7 = *J(p.Add(a, base.MemoryEA(m, v(u(x+aY)), 0, 8)))
	*J(p.Add(a, u(cF))) = h7
	h8 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 8)))
	*J(p.Add(a, v(u(T))+12)) = h8
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8))) = h6
	fl = i(*S(p.Add(a, v(u(x))+11)))
	if -1 < fl {
		goto n
	}
	fm = *I(p.Add(a, u(x)))
	fn = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, fm, fn&2147483647)
	a = m.M
n:
	*I(p.Add(a, v(u(x))+8)) = ff
	*I(p.Add(a, v(u(x))+4)) = fg
	*I(p.Add(a, u(x))) = fh
	h9 = *J(p.Add(a, v(u(an))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 8))) = h9
	ia = *J(p.Add(a, u(cG)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+20)), 0, 8))) = ia
	fo = *I(p.Add(a, u(cH)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+28)), 0, 4))) = fo
	m.G0 = an + 32
	ib = *J(p.Add(a, v(u(l0))+16))
	ic = *J(p.Add(a, v(u(l0))+48))
	if v(ic) <= v(ib) {
		goto b
	}
	a1 = 28
	cI = 24
	a2 = 0
	fp = m.G0
	ao = fp - 32
	m.G0 = ao
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+cI)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+a1)), 0, 4)))
	cJ = 8
	a3 = U + cJ
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, u(a3))) = a2
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	fs = *I(p.Add(a, u(U)))
	*J(p.Add(a, u(U))) = 0
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(y+cJ)), 0, 4)))
	*I(p.Add(a, u(a3))) = ft
	id = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(U))) = id
	cK = U + a1
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4)))
	cL = 20
	cM = U + cL
	ie = *J(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 8)))
	ig = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))) = b(a2)
	*B(p.Add(a, u(y))) = b(a2)
	cN = ao + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 8))) = ie
	cO = ao + cI
	*I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4))) = fu
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(y+a1)), 0, 4)))
	*I(p.Add(a, u(cK))) = fv
	ih = *J(p.Add(a, base.MemoryEA(m, v(u(y+cL)), 0, 8)))
	*J(p.Add(a, u(cM))) = ih
	ii = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 8)))
	*J(p.Add(a, v(u(U))+12)) = ii
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8))) = ig
	fw = i(*S(p.Add(a, v(u(y))+11)))
	if -1 < fw {
		goto o
	}
	fx = *I(p.Add(a, u(y)))
	fy = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, fx, fy&2147483647)
	a = m.M
o:
	*I(p.Add(a, v(u(y))+8)) = fq
	*I(p.Add(a, v(u(y))+4)) = fr
	*I(p.Add(a, u(y))) = fs
	ij = *J(p.Add(a, v(u(ao))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 8))) = ij
	ik = *J(p.Add(a, u(cN)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+20)), 0, 8))) = ik
	fz = *I(p.Add(a, u(cO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+28)), 0, 4))) = fz
	m.G0 = ao + 32
b:
	c8 = l0 + 96
	if c8 == l1 {
		f = g
		goto a
	}
	c9 = 0
	be = cA
	bf = c8
	bh = c9
	bj = c9
	da = be
	E = bf
	bg = bh
	bi = bj
p:
	iI = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 16, 8)))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	if v(bo) <= v(iI) {
		di = bi
		goto g
	}
	f7 = *I(p.Add(a, v(u(E))+4))
	f8 = *I(p.Add(a, u(E)))
	*J(p.Add(a, u(E))) = 0
	db = E + 8
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	*I(p.Add(a, u(db))) = 0
	iJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	ga = *I(p.Add(a, v(u(E))+12))
	as = bg
q:
	D = l0 + as
	dc = D + 64
	dd = D + 96
	gb = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+107)), 0, 1))))
	if -1 < gb {
		goto r
	}
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 4)))
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(D+104)), 0, 4)))
	Fn9018(m, gc, gd&2147483647)
	a = m.M
r:
	iK = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 8))) = iK
	de = 0
	*B(p.Add(a, u(dc))) = b(de)
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(D+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+104)), 0, 4))) = ge
	*B(p.Add(a, base.MemoryEA(m, v(u(D+75)), 0, 1))) = b(de)
	df = D + 76
	iL = *J(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D+108)), 0, 8))) = iL
	iM = *J(p.Add(a, base.MemoryEA(m, v(u(D+84)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D+116)), 0, 8))) = iM
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(D+92)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+124)), 0, 4))) = gf
	if as != -64 {
		goto s
	}
	Y = l0
t:
	gg = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if -1 < gg {
		goto u
	}
	gh = *I(p.Add(a, u(Y)))
	gi = *I(p.Add(a, v(u(Y))+8))
	Fn9018(m, gh, gi&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(Y))+8)) = f9
	*I(p.Add(a, v(u(Y))+4)) = f7
	*I(p.Add(a, u(Y))) = f8
	*I(p.Add(a, u(df))) = ga
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 8))) = iJ
	*J(p.Add(a, v(u(Y))+16)) = bo
	dh = bi + 1
	if dh != 8 {
		di = dh
		goto g
	}
	f = base.B2i32(E+32 == l1)
a:
	m.G0 = c + 32
	return f
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	b5 = 32
	Z = l0 + b5
	*I(p.Add(a, v(u(c))+24)) = Z
	ab = l0 + 64
	*I(p.Add(a, v(u(c))+20)) = ab
	aM = l0 + 96
	*I(p.Add(a, v(u(c))+16)) = aM
	*I(p.Add(a, v(u(c))+12)) = l1 + -32
	ev = m.G0
	e = ev - b5
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = l0
	*I(p.Add(a, v(u(e))+8)) = ab
	*I(p.Add(a, v(u(e))+4)) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = l0
	*I(p.Add(a, v(u(e))+24)) = Z
	*I(p.Add(a, v(u(e))+20)) = ab
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	hi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8)))
	if v(hi) < v(bm) {
		goto v
	}
	if v(dn) <= v(bm) {
		goto c
	}
	Fn53138(m, e+24, e+20)
	a = m.M
	hj = *J(p.Add(a, v(u(l0))+16))
	hk = *J(p.Add(a, v(u(Z))+16))
	if v(hk) <= v(hj) {
		goto c
	}
	Fn53138(m, e+28, e+24)
	a = m.M
c:
	hn = *J(p.Add(a, v(u(ab))+16))
	ho = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 8)))
	if v(ho) <= v(hn) {
		goto e
	}
	Fn53138(m, e+8, e+4)
	a = m.M
	hp = *J(p.Add(a, v(u(Z))+16))
	hq = *J(p.Add(a, v(u(ab))+16))
	if v(hq) <= v(hp) {
		goto e
	}
	Fn53138(m, e+12, e+8)
	a = m.M
	hr = *J(p.Add(a, v(u(l0))+16))
	hs = *J(p.Add(a, v(u(Z))+16))
	if v(hs) <= v(hr) {
		goto e
	}
	Fn53138(m, e+16, e+12)
	a = m.M
e:
	m.G0 = e + 32
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	if v(hu) <= v(ht) {
		f = g
		goto a
	}
	b6 = 16
	b7 = 12
	aN = 0
	ew = m.G0
	aj = ew - 32
	m.G0 = aj
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+b7)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+b6)), 0, 4)))
	b8 = 8
	aO = O + b8
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	*I(p.Add(a, u(aO))) = aN
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	ez = *I(p.Add(a, u(O)))
	*J(p.Add(a, u(O))) = 0
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(r+b8)), 0, 4)))
	*I(p.Add(a, u(aO))) = eA
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(O))) = hv
	b9 = 28
	ca = O + b9
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cb = 20
	cc = O + cb
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))) = b(aN)
	*B(p.Add(a, u(r))) = b(aN)
	cd = aj + b6
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = hw
	ce = aj + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4))) = eB
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(r+b9)), 0, 4)))
	*I(p.Add(a, u(ca))) = eC
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(r+cb)), 0, 8)))
	*J(p.Add(a, u(cc))) = hy
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 8)))
	*J(p.Add(a, v(u(O))+12)) = hz
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8))) = hx
	eD = i(*S(p.Add(a, v(u(r))+11)))
	if -1 < eD {
		goto w
	}
	eE = *I(p.Add(a, u(r)))
	eF = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, eE, eF&2147483647)
	a = m.M
w:
	*I(p.Add(a, v(u(r))+8)) = ex
	*I(p.Add(a, v(u(r))+4)) = ey
	*I(p.Add(a, u(r))) = ez
	hA = *J(p.Add(a, v(u(aj))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+b7)), 0, 8))) = hA
	hB = *J(p.Add(a, u(cd)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 8))) = hB
	eG = *I(p.Add(a, u(ce)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4))) = eG
	m.G0 = aj + 32
	hC = *J(p.Add(a, v(u(l0))+80))
	hD = *J(p.Add(a, v(u(l0))+112))
	if v(hD) <= v(hC) {
		f = g
		goto a
	}
	aP = 20
	cf = 16
	aQ = 0
	eH = m.G0
	ak = eH - 32
	m.G0 = ak
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+cf)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c+aP)), 0, 4)))
	cg = 8
	aR = P + cg
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(aR))) = aQ
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	eK = *I(p.Add(a, u(P)))
	*J(p.Add(a, u(P))) = 0
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(s+cg)), 0, 4)))
	*I(p.Add(a, u(aR))) = eL
	hE = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(P))) = hE
	ch = 28
	ci = P + ch
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	cj = P + aP
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))) = b(aQ)
	*B(p.Add(a, u(s))) = b(aQ)
	ck = ak + cf
	*J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8))) = hF
	cl = ak + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4))) = eM
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(s+ch)), 0, 4)))
	*I(p.Add(a, u(ci))) = eN
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(s+aP)), 0, 8)))
	*J(p.Add(a, u(cj))) = hH
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 8)))
	*J(p.Add(a, v(u(P))+12)) = hI
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8))) = hG
	eO = i(*S(p.Add(a, v(u(s))+11)))
	if -1 < eO {
		goto x
	}
	eP = *I(p.Add(a, u(s)))
	eQ = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, eP, eQ&2147483647)
	a = m.M
x:
	*I(p.Add(a, v(u(s))+8)) = eI
	*I(p.Add(a, v(u(s))+4)) = eJ
	*I(p.Add(a, u(s))) = eK
	hJ = *J(p.Add(a, v(u(ak))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 8))) = hJ
	hK = *J(p.Add(a, u(ck)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+20)), 0, 8))) = hK
	eR = *I(p.Add(a, u(cl)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4))) = eR
	m.G0 = ak + 32
	hL = *J(p.Add(a, v(u(l0))+48))
	hM = *J(p.Add(a, v(u(l0))+80))
	if v(hM) <= v(hL) {
		f = g
		goto a
	}
	cm = 24
	aS = 20
	aT = 0
	eS = m.G0
	al = eS - 32
	m.G0 = al
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+cm)), 0, 4)))
	cn = 8
	aU = Q + cn
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	*I(p.Add(a, u(aU))) = aT
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	eV = *I(p.Add(a, u(Q)))
	*J(p.Add(a, u(Q))) = 0
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(t+cn)), 0, 4)))
	*I(p.Add(a, u(aU))) = eW
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(Q))) = hN
	co = 28
	cp = Q + co
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	cq = Q + aS
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8)))
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))) = b(aT)
	*B(p.Add(a, u(t))) = b(aT)
	cr = al + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8))) = hO
	cs = al + cm
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4))) = eX
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(t+co)), 0, 4)))
	*I(p.Add(a, u(cp))) = eY
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(t+aS)), 0, 8)))
	*J(p.Add(a, u(cq))) = hQ
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 8)))
	*J(p.Add(a, v(u(Q))+12)) = hR
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8))) = hP
	eZ = i(*S(p.Add(a, v(u(t))+11)))
	if -1 < eZ {
		goto y
	}
	e0 = *I(p.Add(a, u(t)))
	e1 = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, e0, e1&2147483647)
	a = m.M
y:
	*I(p.Add(a, v(u(t))+8)) = eT
	*I(p.Add(a, v(u(t))+4)) = eU
	*I(p.Add(a, u(t))) = eV
	hS = *J(p.Add(a, v(u(al))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = hS
	hT = *J(p.Add(a, u(cr)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 8))) = hT
	e2 = *I(p.Add(a, u(cs)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = e2
	m.G0 = al + 32
	hU = *J(p.Add(a, v(u(l0))+16))
	hV = *J(p.Add(a, v(u(l0))+48))
	if v(hV) <= v(hU) {
		f = g
		goto a
	}
	aV = 28
	ct = 24
	aW = 0
	e3 = m.G0
	am = e3 - 32
	m.G0 = am
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+ct)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c+aV)), 0, 4)))
	cu = 8
	aX = R + cu
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	*I(p.Add(a, u(aX))) = aW
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	e6 = *I(p.Add(a, u(R)))
	*J(p.Add(a, u(R))) = 0
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(w+cu)), 0, 4)))
	*I(p.Add(a, u(aX))) = e7
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(R))) = hW
	cv = R + aV
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cw = 20
	cx = R + cw
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8)))
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))) = b(aW)
	*B(p.Add(a, u(w))) = b(aW)
	cy = am + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8))) = hX
	cz = am + ct
	*I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4))) = e8
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(w+aV)), 0, 4)))
	*I(p.Add(a, u(cv))) = e9
	hZ = *J(p.Add(a, base.MemoryEA(m, v(u(w+cw)), 0, 8)))
	*J(p.Add(a, u(cx))) = hZ
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 8)))
	*J(p.Add(a, v(u(R))+12)) = h0
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8))) = hY
	fa = i(*S(p.Add(a, v(u(w))+11)))
	if -1 < fa {
		goto z
	}
	fb = *I(p.Add(a, u(w)))
	fc = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, fb, fc&2147483647)
	a = m.M
z:
	*I(p.Add(a, v(u(w))+8)) = e4
	*I(p.Add(a, v(u(w))+4)) = e5
	*I(p.Add(a, u(w))) = e6
	h1 = *J(p.Add(a, v(u(am))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 8))) = h1
	h2 = *J(p.Add(a, u(cy)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+20)), 0, 8))) = h2
	fd = *I(p.Add(a, u(cz)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4))) = fd
	m.G0 = am + 32
	f = g
	goto a
k:
	b3 = 32
	aa = l0 + b3
	ai = l0 + 64
	b4 = l1 + -32
	eu = m.G0
	d = eu - b3
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0
	*I(p.Add(a, v(u(d))+8)) = ai
	*I(p.Add(a, v(u(d))+4)) = b4
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = l0
	*I(p.Add(a, v(u(d))+24)) = aa
	*I(p.Add(a, v(u(d))+20)) = ai
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	if v(g7) < v(bl) {
		goto A
	}
	if v(dm) <= v(bl) {
		goto d
	}
	Fn53138(m, d+24, d+20)
	a = m.M
	g8 = *J(p.Add(a, v(u(l0))+16))
	g9 = *J(p.Add(a, v(u(aa))+16))
	if v(g9) <= v(g8) {
		goto d
	}
	Fn53138(m, d+28, d+24)
	a = m.M
d:
	hc = *J(p.Add(a, v(u(ai))+16))
	hd = *J(p.Add(a, base.MemoryEA(m, v(u(b4)), 16, 8)))
	if v(hd) <= v(hc) {
		goto f
	}
	Fn53138(m, d+8, d+4)
	a = m.M
	he = *J(p.Add(a, v(u(aa))+16))
	hf = *J(p.Add(a, v(u(ai))+16))
	if v(hf) <= v(he) {
		goto f
	}
	Fn53138(m, d+12, d+8)
	a = m.M
	hg = *J(p.Add(a, v(u(l0))+16))
	hh = *J(p.Add(a, v(u(aa))+16))
	if v(hh) <= v(hg) {
		goto f
	}
	Fn53138(m, d+16, d+12)
	a = m.M
f:
	m.G0 = d + 32
	f = g
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	*I(p.Add(a, v(u(c))+24)) = l0 + 32
	*I(p.Add(a, v(u(c))+20)) = l1 + -32
	bv = l1 + -16
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if v(gt) < v(bk) {
		goto B
	}
	if v(dl) <= v(bk) {
		f = g
		goto a
	}
	bw = 24
	aw = 20
	ax = 0
	dB = m.G0
	ad = dB - 32
	m.G0 = ad
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+aw)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+bw)), 0, 4)))
	bx = 8
	ay = G + bx
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, u(ay))) = ax
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	dE = *I(p.Add(a, u(G)))
	*J(p.Add(a, u(G))) = 0
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(k+bx)), 0, 4)))
	*I(p.Add(a, u(ay))) = dF
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(G))) = gu
	by = 28
	bz = G + by
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	bA = G + aw
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))) = b(ax)
	*B(p.Add(a, u(k))) = b(ax)
	bB = ad + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8))) = gv
	bC = ad + bw
	*I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4))) = dG
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(k+by)), 0, 4)))
	*I(p.Add(a, u(bz))) = dH
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(k+aw)), 0, 8)))
	*J(p.Add(a, u(bA))) = gx
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8)))
	*J(p.Add(a, v(u(G))+12)) = gy
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = gw
	dI = i(*S(p.Add(a, v(u(k))+11)))
	if -1 < dI {
		goto C
	}
	dJ = *I(p.Add(a, u(k)))
	dK = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, dJ, dK&2147483647)
	a = m.M
C:
	*I(p.Add(a, v(u(k))+8)) = dC
	*I(p.Add(a, v(u(k))+4)) = dD
	*I(p.Add(a, u(k))) = dE
	gz = *J(p.Add(a, v(u(ad))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 8))) = gz
	gA = *J(p.Add(a, u(bB)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+20)), 0, 8))) = gA
	dL = *I(p.Add(a, u(bC)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+28)), 0, 4))) = dL
	m.G0 = ad + 32
	gB = *J(p.Add(a, v(u(l0))+16))
	gC = *J(p.Add(a, v(u(l0))+48))
	if v(gC) <= v(gB) {
		f = g
		goto a
	}
	az = 28
	bD = 24
	aA = 0
	dM = m.G0
	ae = dM - 32
	m.G0 = ae
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+bD)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 4)))
	bE = 8
	aB = H + bE
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, u(aB))) = aA
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	dP = *I(p.Add(a, u(H)))
	*J(p.Add(a, u(H))) = 0
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l+bE)), 0, 4)))
	*I(p.Add(a, u(aB))) = dQ
	gD = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(H))) = gD
	bF = H + az
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bG = 20
	bH = H + bG
	gE = *J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8)))
	gF = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))) = b(aA)
	*B(p.Add(a, u(l))) = b(aA)
	bI = ae + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = gE
	bJ = ae + bD
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = dR
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(l+az)), 0, 4)))
	*I(p.Add(a, u(bF))) = dS
	gG = *J(p.Add(a, base.MemoryEA(m, v(u(l+bG)), 0, 8)))
	*J(p.Add(a, u(bH))) = gG
	gH = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8)))
	*J(p.Add(a, v(u(H))+12)) = gH
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = gF
	dT = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < dT {
		goto D
	}
	dU = *I(p.Add(a, u(l)))
	dV = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, dU, dV&2147483647)
	a = m.M
D:
	*I(p.Add(a, v(u(l))+8)) = dN
	*I(p.Add(a, v(u(l))+4)) = dO
	*I(p.Add(a, u(l))) = dP
	gI = *J(p.Add(a, v(u(ae))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 8))) = gI
	gJ = *J(p.Add(a, u(bI)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 8))) = gJ
	dW = *I(p.Add(a, u(bJ)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = dW
	m.G0 = ae + 32
	f = g
	goto a
i:
	*I(p.Add(a, v(u(c))+4)) = l1 + -32
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	if v(gk) <= v(gj) {
		f = g
		goto a
	}
	at = 8
	au = 0
	dq = m.G0
	ac = dq - 32
	m.G0 = ac
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+at)), 0, 4)))
	av = F + at
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, u(av))) = au
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	dt = *I(p.Add(a, u(F)))
	*J(p.Add(a, u(F))) = 0
	du = *I(p.Add(a, base.MemoryEA(m, v(u(h+at)), 0, 4)))
	*I(p.Add(a, u(av))) = du
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(F))) = gl
	bp = 28
	bq = F + bp
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	br = 20
	bs = F + br
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))) = b(au)
	*B(p.Add(a, u(h))) = b(au)
	bt = ac + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8))) = gm
	bu = ac + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4))) = dv
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(h+bp)), 0, 4)))
	*I(p.Add(a, u(bq))) = dw
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(h+br)), 0, 8)))
	*J(p.Add(a, u(bs))) = gp
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8)))
	*J(p.Add(a, v(u(F))+12)) = gq
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = gn
	dx = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < dx {
		goto E
	}
	dy = *I(p.Add(a, u(h)))
	dz = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, dy, dz&2147483647)
	a = m.M
E:
	*I(p.Add(a, v(u(h))+8)) = dr
	*I(p.Add(a, v(u(h))+4)) = ds
	*I(p.Add(a, u(h))) = dt
	gr = *J(p.Add(a, v(u(ac))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 8))) = gr
	gs = *J(p.Add(a, u(bt)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 8))) = gs
	dA = *I(p.Add(a, u(bu)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+28)), 0, 4))) = dA
	m.G0 = ac + 32
	f = g
	goto a
B:
	if v(dl) <= v(bk) {
		goto F
	}
	aC = 28
	aD = 20
	aE = 0
	dX = m.G0
	af = dX - 32
	m.G0 = af
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+aD)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 4)))
	bK = 8
	aF = K + bK
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, u(aF))) = aE
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	d0 = *I(p.Add(a, u(K)))
	*J(p.Add(a, u(K))) = 0
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+bK)), 0, 4)))
	*I(p.Add(a, u(aF))) = d1
	gK = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(K))) = gK
	bL = K + aC
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	bM = K + aD
	gL = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	gM = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))) = b(aE)
	*B(p.Add(a, u(n))) = b(aE)
	bN = af + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 8))) = gL
	bO = af + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4))) = d2
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(n+aC)), 0, 4)))
	*I(p.Add(a, u(bL))) = d3
	gN = *J(p.Add(a, base.MemoryEA(m, v(u(n+aD)), 0, 8)))
	*J(p.Add(a, u(bM))) = gN
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8)))
	*J(p.Add(a, v(u(K))+12)) = gO
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8))) = gM
	d4 = i(*S(p.Add(a, v(u(n))+11)))
	if -1 < d4 {
		goto G
	}
	d5 = *I(p.Add(a, u(n)))
	d6 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, d5, d6&2147483647)
	a = m.M
G:
	*I(p.Add(a, v(u(n))+8)) = dY
	*I(p.Add(a, v(u(n))+4)) = dZ
	*I(p.Add(a, u(n))) = d0
	gP = *J(p.Add(a, v(u(af))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 8))) = gP
	gQ = *J(p.Add(a, u(bN)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 8))) = gQ
	d7 = *I(p.Add(a, u(bO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = d7
	m.G0 = af + 32
	f = g
	goto a
F:
	aG = 28
	bP = 24
	aH = 0
	d8 = m.G0
	ag = d8 - 32
	m.G0 = ag
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+bP)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+aG)), 0, 4)))
	bQ = 8
	aI = L + bQ
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, u(aI))) = aH
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	eb = *I(p.Add(a, u(L)))
	*J(p.Add(a, u(L))) = 0
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(o+bQ)), 0, 4)))
	*I(p.Add(a, u(aI))) = ec
	gR = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(L))) = gR
	bR = L + aG
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	bS = 20
	bT = L + bS
	gS = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	gT = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))) = b(aH)
	*B(p.Add(a, u(o))) = b(aH)
	bU = ag + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8))) = gS
	bV = ag + bP
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4))) = ed
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(o+aG)), 0, 4)))
	*I(p.Add(a, u(bR))) = ee
	gU = *J(p.Add(a, base.MemoryEA(m, v(u(o+bS)), 0, 8)))
	*J(p.Add(a, u(bT))) = gU
	gV = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8)))
	*J(p.Add(a, v(u(L))+12)) = gV
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = gT
	ef = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < ef {
		goto H
	}
	eg = *I(p.Add(a, u(o)))
	eh = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, eg, eh&2147483647)
	a = m.M
H:
	*I(p.Add(a, v(u(o))+8)) = d9
	*I(p.Add(a, v(u(o))+4)) = ea
	*I(p.Add(a, u(o))) = eb
	gW = *J(p.Add(a, v(u(ag))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 8))) = gW
	gX = *J(p.Add(a, u(bU)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+20)), 0, 8))) = gX
	ei = *I(p.Add(a, u(bV)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = ei
	m.G0 = ag + 32
	gY = *J(p.Add(a, v(u(l0))+48))
	gZ = *J(p.Add(a, u(bv)))
	if v(gZ) <= v(gY) {
		f = g
		goto a
	}
	bW = 24
	aJ = 20
	aK = 0
	ej = m.G0
	ah = ej - 32
	m.G0 = ah
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+bW)), 0, 4)))
	bX = 8
	aL = N + bX
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	*I(p.Add(a, u(aL))) = aK
	el = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	em = *I(p.Add(a, u(N)))
	*J(p.Add(a, u(N))) = 0
	en = *I(p.Add(a, base.MemoryEA(m, v(u(q+bX)), 0, 4)))
	*I(p.Add(a, u(aL))) = en
	g0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(N))) = g0
	bY = 28
	bZ = N + bY
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	b0 = N + aJ
	g1 = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8)))
	g2 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))) = b(aK)
	*B(p.Add(a, u(q))) = b(aK)
	b1 = ah + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 8))) = g1
	b2 = ah + bW
	*I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4))) = eo
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(q+bY)), 0, 4)))
	*I(p.Add(a, u(bZ))) = ep
	g3 = *J(p.Add(a, base.MemoryEA(m, v(u(q+aJ)), 0, 8)))
	*J(p.Add(a, u(b0))) = g3
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 8)))
	*J(p.Add(a, v(u(N))+12)) = g4
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8))) = g2
	eq = i(*S(p.Add(a, v(u(q))+11)))
	if -1 < eq {
		goto I
	}
	er = *I(p.Add(a, u(q)))
	es = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, er, es&2147483647)
	a = m.M
I:
	*I(p.Add(a, v(u(q))+8)) = ek
	*I(p.Add(a, v(u(q))+4)) = el
	*I(p.Add(a, u(q))) = em
	g5 = *J(p.Add(a, v(u(ah))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 8))) = g5
	g6 = *J(p.Add(a, u(b1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+20)), 0, 8))) = g6
	et = *I(p.Add(a, u(b2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = et
	m.G0 = ah + 32
	f = g
	goto a
A:
	if !(v(dm) <= v(bl)) {
		Fn53138(m, d+28, d+20)
		a = m.M
		goto d
	}
	Fn53138(m, d+28, d+24)
	a = m.M
	ha = *J(p.Add(a, v(u(aa))+16))
	hb = *J(p.Add(a, v(u(ai))+16))
	if v(hb) <= v(ha) {
		goto d
	}
	Fn53138(m, d+24, d+20)
	a = m.M
	goto d
v:
	if !(v(dn) <= v(bm)) {
		Fn53138(m, e+28, e+20)
		a = m.M
		goto c
	}
	Fn53138(m, e+28, e+24)
	a = m.M
	hl = *J(p.Add(a, v(u(Z))+16))
	hm = *J(p.Add(a, v(u(ab))+16))
	if v(hm) <= v(hl) {
		goto c
	}
	Fn53138(m, e+24, e+20)
	a = m.M
	goto c
m:
	if v(do) <= v(bn) {
		goto J
	}
	a4 = 28
	a5 = 20
	a6 = 0
	fA = m.G0
	ap = fA - 32
	m.G0 = ap
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+a5)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+a4)), 0, 4)))
	cP = 8
	a7 = V + cP
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, u(a7))) = a6
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	fD = *I(p.Add(a, u(V)))
	*J(p.Add(a, u(V))) = 0
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(z+cP)), 0, 4)))
	*I(p.Add(a, u(a7))) = fE
	il = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(V))) = il
	cQ = V + a4
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	cR = V + a5
	im = *J(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 8)))
	in = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))) = b(a6)
	*B(p.Add(a, u(z))) = b(a6)
	cS = ap + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 8))) = im
	cT = ap + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4))) = fF
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(z+a4)), 0, 4)))
	*I(p.Add(a, u(cQ))) = fG
	io = *J(p.Add(a, base.MemoryEA(m, v(u(z+a5)), 0, 8)))
	*J(p.Add(a, u(cR))) = io
	ip = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 8)))
	*J(p.Add(a, v(u(V))+12)) = ip
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8))) = in
	fH = i(*S(p.Add(a, v(u(z))+11)))
	if -1 < fH {
		goto K
	}
	fI = *I(p.Add(a, u(z)))
	fJ = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, fI, fJ&2147483647)
	a = m.M
K:
	*I(p.Add(a, v(u(z))+8)) = fB
	*I(p.Add(a, v(u(z))+4)) = fC
	*I(p.Add(a, u(z))) = fD
	iq = *J(p.Add(a, v(u(ap))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+12)), 0, 8))) = iq
	ir = *J(p.Add(a, u(cS)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+20)), 0, 8))) = ir
	fK = *I(p.Add(a, u(cT)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+28)), 0, 4))) = fK
	m.G0 = ap + 32
	goto b
J:
	a8 = 28
	cU = 24
	a9 = 0
	fL = m.G0
	aq = fL - 32
	m.G0 = aq
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+cU)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+a8)), 0, 4)))
	cV = 8
	ba = W + cV
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	*I(p.Add(a, u(ba))) = a9
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	fO = *I(p.Add(a, u(W)))
	*J(p.Add(a, u(W))) = 0
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(A+cV)), 0, 4)))
	*I(p.Add(a, u(ba))) = fP
	is = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(W))) = is
	cW = W + a8
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	cX = 20
	cY = W + cX
	it = *J(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 8)))
	iu = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))) = b(a9)
	*B(p.Add(a, u(A))) = b(a9)
	cZ = aq + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 8))) = it
	c0 = aq + cU
	*I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4))) = fQ
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(A+a8)), 0, 4)))
	*I(p.Add(a, u(cW))) = fR
	iv = *J(p.Add(a, base.MemoryEA(m, v(u(A+cX)), 0, 8)))
	*J(p.Add(a, u(cY))) = iv
	iw = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 8)))
	*J(p.Add(a, v(u(W))+12)) = iw
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8))) = iu
	fS = i(*S(p.Add(a, v(u(A))+11)))
	if -1 < fS {
		goto L
	}
	fT = *I(p.Add(a, u(A)))
	fU = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, fT, fU&2147483647)
	a = m.M
L:
	*I(p.Add(a, v(u(A))+8)) = fM
	*I(p.Add(a, v(u(A))+4)) = fN
	*I(p.Add(a, u(A))) = fO
	ix = *J(p.Add(a, v(u(aq))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+12)), 0, 8))) = ix
	iy = *J(p.Add(a, u(cZ)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+20)), 0, 8))) = iy
	fV = *I(p.Add(a, u(c0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+28)), 0, 4))) = fV
	m.G0 = aq + 32
	iz = *J(p.Add(a, v(u(l0))+48))
	iA = *J(p.Add(a, v(u(l0))+80))
	if v(iA) <= v(iz) {
		goto b
	}
	c1 = 24
	bb = 20
	bc = 0
	fW = m.G0
	ar = fW - 32
	m.G0 = ar
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+bb)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+c1)), 0, 4)))
	c2 = 8
	bd = X + c2
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	*I(p.Add(a, u(bd))) = bc
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	fZ = *I(p.Add(a, u(X)))
	*J(p.Add(a, u(X))) = 0
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(C+c2)), 0, 4)))
	*I(p.Add(a, u(bd))) = f0
	iB = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(X))) = iB
	c3 = 28
	c4 = X + c3
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	c5 = X + bb
	iC = *J(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 8)))
	iD = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))) = b(bc)
	*B(p.Add(a, u(C))) = b(bc)
	c6 = ar + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 8))) = iC
	c7 = ar + c1
	*I(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 4))) = f1
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(C+c3)), 0, 4)))
	*I(p.Add(a, u(c4))) = f2
	iE = *J(p.Add(a, base.MemoryEA(m, v(u(C+bb)), 0, 8)))
	*J(p.Add(a, u(c5))) = iE
	iF = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 8)))
	*J(p.Add(a, v(u(X))+12)) = iF
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8))) = iD
	f3 = i(*S(p.Add(a, v(u(C))+11)))
	if -1 < f3 {
		goto M
	}
	f4 = *I(p.Add(a, u(C)))
	f5 = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, f4, f5&2147483647)
	a = m.M
M:
	*I(p.Add(a, v(u(C))+8)) = fX
	*I(p.Add(a, v(u(C))+4)) = fY
	*I(p.Add(a, u(C))) = fZ
	iG = *J(p.Add(a, v(u(ar))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 8))) = iG
	iH = *J(p.Add(a, u(c6)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+20)), 0, 8))) = iH
	f6 = *I(p.Add(a, u(c7)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = f6
	m.G0 = ar + 32
	goto b
N:
	f = 1
	goto a
g:
	dj = 32
	dk = E + dj
	if dk != l1 {
		be = E
		bf = dk
		bh = bg + dj
		bj = di
		da = be
		E = bf
		bg = bh
		bi = bj
		goto p
	}
	goto N
h:
	Y = l0 + dg + 96
	goto t
s:
	dg = as + -32
	iN = *J(p.Add(a, base.MemoryEA(m, v(u(D+48)), 0, 8)))
	if v(iN) < v(bo) {
		as = dg
		goto q
	}
	goto h
	goto h
}
func Fn53371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, aw, g, ax, c, W, ay, h, az, X, Y, aA, s, t, aB, Q i
	var aC, aD, Z, w, d, aE, aa, aF, ab, ac, r, aG, aH, aI, k, l i
	var aJ, y, ad, aK, aL, R, z, e, aM, S, ae, aN, aO, af, ag, aP i
	var ah, aQ, aR, A, C, D, ai, aS, E, aj, n, G, H, K, aT, x i
	var L, aU, aV, aW, aX, aY, T, N, ak, o, al, aZ, q, O, am, an i
	var U, a0, ao, P, ap, a1, V, a2, aq, a3, ar, as i
	var a4, a5 j
	var at, au, a6 f
	av = m.G0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn53612(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
b:
	d = Fn9012(m, 16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	aa = 0
	*I(p.Add(a, u(d))) = aa
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = a4
	at = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aF = *I(p.Add(a, v(u(l1))+12))
	au = base.F32_convert_i32_u(aF + 1)
	if c == aa {
		goto q
	}
	if base.F32_lt(base.F32_mul(at, base.F32_convert_i32_u(c)), au) == 0 {
		q = c
		O = w
		goto c
	}
q:
	ab = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ac = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(au, at)))
	if u(ac) < u(ab) {
		goto r
	}
	r = ac
s:
	if r == 1 {
		k = c
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	k = c
	l = r
f:
	if u(k) < u(l) {
		e = l
		goto u
	}
	if u(k) <= u(l) {
		goto a
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	a6 = *F(p.Add(a, v(u(l1))+16))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aJ), a6)))
	if u(k) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(k)) {
		goto g
	}
	if u(y) < 2 {
		goto v
	}
	ad = i(1) << (uint(32-base.I32_clz(y+-1)) % 32)
w:
	R = ad
x:
	if u(R) < u(l) {
		goto y
	}
	z = R
z:
	if u(k) <= u(z) {
		goto a
	}
	if z == 0 {
		goto A
	}
	e = z
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ar)
	*I(p.Add(a, u(l0))) = as
	return
p:
	W = base.I32_popcnt(c)
	if 1 < u(W) {
		goto C
	}
	h = (c + -1) & g
i:
	az = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(az+h<<2)), 0, 4)))
	if X == 0 {
		w = h
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if Y == 0 {
		w = h
		goto b
	}
	aA = *I(p.Add(a, u(l2)))
	s = Y
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(W) {
		goto F
	}
	Q = t & (c + -1)
j:
	if Q != h {
		w = h
		goto b
	}
G:
	Z = *I(p.Add(a, u(s)))
	if Z != 0 {
		s = Z
		goto D
	}
	w = h
	goto b
C:
	if u(g) < u(c) {
		h = g
		goto i
	}
	ay = base.I32_rem_u_s(g, c)
	h = ay
	goto i
E:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aD = Fn9471(m, aC, aA)
	a = m.M
	if aD != 0 {
		goto G
	}
	ar = 0
	as = s
	goto h
F:
	if u(t) < u(c) {
		Q = t
		goto j
	}
	aB = base.I32_rem_u_s(t, c)
	Q = aB
	goto j
c:
	am = *I(p.Add(a, u(l1)))
	an = am + O<<2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if U != 0 {
		goto H
	}
	a0 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = a0
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(an))) = l1 + 8
	ao = *I(p.Add(a, u(d)))
	if ao == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = q + -1
	if q&ap != 0 {
		goto I
	}
	V = P & ap
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(am+V<<2)), 0, 4))) = d
k:
	aq = 1
	a3 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = a3 + aq
	ar = aq
	as = d
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	al = o + -1
	if o&al != 0 {
		goto J
	}
	q = o
	O = al & g
	goto c
K:
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ae
	if ah == 0 {
		A = ae
		goto L
	}
	aQ = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ah, aQ<<2)
	a = m.M
	aR = *I(p.Add(a, u(l1)))
	A = aR
L:
	*I(p.Add(a, v(u(l1))+4)) = e
	if S == 0 {
		goto M
	}
	base.MemoryFill(m, A, i(0), S)
M:
	C = *I(p.Add(a, v(u(l1))+8))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ai = base.I32_popcnt(e)
	if 1 < u(ai) {
		goto N
	}
	E = D & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4))) = l1 + 8
	aj = *I(p.Add(a, u(C)))
	if aj == 0 {
		goto a
	}
	n = aj
	G = E
	H = C
O:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(ai) {
		goto P
	}
	x = K & (e + -1)
n:
	if x != G {
		goto Q
	}
	T = G
	N = n
o:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ak != 0 {
		n = ak
		G = T
		H = N
		goto O
	}
	goto a
A:
	af = *I(p.Add(a, u(l1)))
	ag = 0
	*I(p.Add(a, u(l1))) = ag
	if af == ag {
		goto R
	}
	aP = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, af, aP<<2)
	a = m.M
R:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	aO = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = av
	Fn9018(m, d, 16)
	a = m.M
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto e
r:
	r = ab
	goto s
t:
	aG = Fn7927(m, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(l1))+4))
	k = aI
	l = aG
	goto f
g:
	aK = Fn7927(m, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	R = aK
	goto x
v:
	ad = y
	goto w
y:
	z = l
	goto z
B:
	S = e << 2
	ae = Fn9012(m, S)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	goto K
N:
	if u(D) < u(e) {
		E = D
		goto m
	}
	aS = base.I32_rem_u_s(D, e)
	E = aS
	goto m
P:
	if u(K) < u(e) {
		x = K
		goto n
	}
	aT = base.I32_rem_u_s(K, e)
	x = aT
	goto n
Q:
	L = A + x<<2
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aU == 0 {
		*I(p.Add(a, u(L))) = H
		T = x
		N = n
		goto o
	}
	aV = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aV
	aW = *I(p.Add(a, u(L)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	*I(p.Add(a, u(n))) = aX
	aY = *I(p.Add(a, u(L)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = n
	T = G
	N = H
	goto o
J:
	if !(u(o) <= u(g)) {
		q = o
		O = g
		goto c
	}
	aZ = base.I32_rem_u_s(g, o)
	q = o
	O = aZ
	goto c
H:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(d))) = a2
	*I(p.Add(a, u(U))) = d
	goto k
I:
	if u(P) < u(q) {
		V = P
		goto l
	}
	a1 = base.I32_rem_u_s(P, q)
	V = a1
	goto l
}
func Fn53756(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var z u
	a := m.M
	var n, A, b, C, D, o, E, q, F, G, K, L, N, f, O, P i
	var Q, R, S, T, W, X, Y, Z, aa, r, e, g, s, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, l, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, w, aP, aQ, aR, aS, aT, aU, x, aV i
	var c, aW, aX, aY, aZ, d i
	var a0, y, a1, a2, a3, a4, a5, a6, a7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, N, X, aa, al, an, aq, at, ax, aF, aI, aM, aN, aO, aR, aZ
	_, _, _, _, _ = a3, a4, a5, a6, a7
	n = l5
	A = m.G0
	b = A - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4539
	*I(p.Add(a, v(u(b))+8)) = 513838
	a0 = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = a0
	Fn53641(m, l1+240, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if D == 5 {
		goto i
	}
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(240), 4))), u(o))
	E = base.AtomicLoad32_8u(m, l1, i(256))
	if E != 1 {
		d = o
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, l1, i(256), q)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = L + 1
	d = q
d:
	m.G0 = b + 16
	return d
a:
	return 0
i:
	N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(i(1))))
	f = i(*B(p.Add(a, v(u(l1))+21)))
	if u(f+-1) < 2 {
		goto f
	}
	if f == 5 {
		goto f
	}
	if f == 0 {
		goto j
	}
	Fn58989(m, 1434845, 501420, 575)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(i(1))))
	d = 0
	goto d
k:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	if y != 0 {
		goto l
	}
	a1 = Fn7923(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+96)) = a1
l:
	Q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(240), 4))), u(Q))
	R = base.AtomicLoad32_8u(m, l1, i(256))
	if R != 1 {
		goto m
	}
	S = 0
	base.AtomicStore32_8(m, l1, i(256), S)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	Fn57688(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = Y + 1
m:
	if l3 == 1 {
		goto n
	}
	Fn53743(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	switch l0 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		l = 8
	}
g:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	if l2 == a2 {
		goto q
	}
	switch l0 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
b:
	aO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(i(1))))
	d = 0
	goto d
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 162, 2))) = h(n)
	*I(p.Add(a, v(u(l1))+152)) = l4
	ao = m.G1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+376)), 0, 4)))
	aq = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(132), 4))), base.Ui32(ap)))
	l = 1
	goto g
p:
	s = 536870912
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(s), base.Ui32(i(0))))
	if ab != s {
		goto u
	}
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(128), 4))), u(ad))
	ae = 1
	base.AtomicStore32_8(m, l1, i(117), ae)
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 2))) = h(n)
	*I(p.Add(a, v(u(l1))+156)) = l4
	l = 2
	goto g
o:
	aa = base.AtomicFence(m)
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if r < 1 {
		goto c
	}
	e = r
v:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(e), base.Ui32(e+-1)))
	if g == e {
		goto t
	}
	if 0 < g {
		e = g
		goto v
	}
	goto c
u:
	af = base.AtomicLoad32_8u(m, l1, i(117))
	if af != 1 {
		goto c
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(128), 4)))))
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+376)), 0, 4)))
	if ag != ai {
		goto c
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aj == 0 {
		goto w
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if ak != -268435456 {
		goto x
	}
w:
	al = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(536870912))))
	goto h
x:
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if -536870912 < am {
		goto c
	}
	an = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	goto h
q:
	w = Fn53755(m, l6, 8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = l
	if y != 0 {
		goto y
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 1088, 1))))
	aR = Fn54536(m, l1, l1+8, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
y:
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	aU = i(*B(p.Add(a, v(u(l1))+23)))
	x = aT + aU*9120
	aV = *I(p.Add(a, v(u(l1))+4))
	c = x + aV&63<<6 + 504
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4544, 4)))
	switch aW + -1 {
	case 0, 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
	}
	a3 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
e:
	d = 1
	goto d
s:
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if az != 0 {
		goto D
	}
	aA = 0
	base.AtomicStore32_8(m, l1, i(117), aA)
D:
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aB == 0 {
		goto E
	}
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aC != -268435456 {
		goto F
	}
E:
	t = 536870912
	aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(t)))
	if aD+t <= 0 {
		goto k
	}
	aE = base.AtomicLoad32_8u(m, l1, i(116))
	if aE != 1 {
		goto b
	}
	aF = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l1, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aG = *I(p.Add(a, v(u(l1))+136))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aJ + 1
	goto b
r:
	ar = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+376)), 0, 4)))
	at = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(132), 4))), base.Ui32(as)))
	au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	if au|268435456 != -1 {
		goto b
	}
	av = *I(p.Add(a, v(u(l1))+140))
	Fn57688(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = ay + 1
	goto b
F:
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aK == -536870912 {
		goto G
	}
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aL != -805306368 {
		goto H
	}
G:
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(536870912))))
	goto b
H:
	aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	goto b
C:
	a7 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto e
B:
	a6 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto e
A:
	a5 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto e
z:
	a4 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto e
}
func Fn53902(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, g, x, y, z, A, C j
	var D, E, F, G, H, I, J, K, L, N, O, P, Q j
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, f i
	var d, e, ag, ah, ai, aj, ak, al, am, h i
	c = l1
	if 4294967295 < v(c) {
		Y = 255
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(Y)
		g = j(v(c) >> 32)
		if 549755813887 < v(c) {
			if 70368744177663 < v(c) {
				if 9007199254740991 < v(c) {
					if 1152921504606846975 < v(c) {
						if v(c) < 18446739675663040512 {
							if v(c) < 18446181123756130304 {
								if v(c) < 18374686479671623680 {
									*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(g)
									af = 240
									*B(p.Add(a, v(u(l0))+1)) = b(af)
									E = j(v(c) >> 40)
									*B(p.Add(a, v(u(l0))+4)) = b(E)
									F = j(v(c) >> 48)
									*B(p.Add(a, v(u(l0))+3)) = b(F)
									G = j(v(c) >> 56)
									*B(p.Add(a, v(u(l0))+2)) = b(G)
									f = 6
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(g)
									ae = 254
									*B(p.Add(a, v(u(l0))+1)) = b(ae)
									C = j(v(c) >> 40)
									*B(p.Add(a, v(u(l0))+3)) = b(C)
									D = j(v(c) >> 48)
									*B(p.Add(a, v(u(l0))+2)) = b(D)
									f = 5
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(g)
								A = j(v(c) >> 40)
								*B(p.Add(a, v(u(l0))+2)) = b(A)
								ad = base.I32_wrap_i64(j(v(c)>>48)) & 253
								*B(p.Add(a, v(u(l0))+1)) = b(ad)
								f = 4
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(g)
							ac = base.I32_wrap_i64(j(v(c)>>40)) & 251
							*B(p.Add(a, v(u(l0))+1)) = b(ac)
							f = 3
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(g)
						y = j(v(c) >> 40)
						*B(p.Add(a, v(u(l0))+3)) = b(y)
						z = j(v(c) >> 48)
						*B(p.Add(a, v(u(l0))+2)) = b(z)
						ab = base.I32_wrap_i64(j(v(c)>>56)) | 224
						*B(p.Add(a, v(u(l0))+1)) = b(ab)
						f = 5
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(g)
					x = j(v(c) >> 40)
					*B(p.Add(a, v(u(l0))+2)) = b(x)
					aa = base.I32_wrap_i64(j(v(c)>>48)) | 192
					*B(p.Add(a, v(u(l0))+1)) = b(aa)
					f = 4
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(g)
				Z = base.I32_wrap_i64(j(v(c)>>40)) | 128
				*B(p.Add(a, v(u(l0))+1)) = b(Z)
				f = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(g)
			f = 2
		}
		d = l0 + f
		e = base.I32_wrap_i64(c)
		if 127 < u(e) {
			if 16383 < u(e) {
				if 2097151 < u(e) {
					if 268435455 < u(e) {
						if u(e) < 4294966272 {
							if u(e) < 4294836224 {
								if u(e) < 4278190080 {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
									am = 240
									*B(p.Add(a, u(d))) = b(am)
									O = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+3)) = b(O)
									P = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+2)) = b(P)
									Q = j(v(c) >> 24)
									*B(p.Add(a, v(u(d))+1)) = b(Q)
									h = 5
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
									al = 254
									*B(p.Add(a, u(d))) = b(al)
									L = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+2)) = b(L)
									N = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+1)) = b(N)
									h = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
								K = j(v(c) >> 8)
								*B(p.Add(a, v(u(d))+1)) = b(K)
								ak = i(u(e)>>16) & 253
								*B(p.Add(a, u(d))) = b(ak)
								h = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
							aj = i(u(e)>>8) & 251
							*B(p.Add(a, u(d))) = b(aj)
							h = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
						I = j(v(c) >> 8)
						*B(p.Add(a, v(u(d))+2)) = b(I)
						J = j(v(c) >> 16)
						*B(p.Add(a, v(u(d))+1)) = b(J)
						ai = i(u(e)>>24) | 224
						*B(p.Add(a, u(d))) = b(ai)
						h = 4
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
					H = j(v(c) >> 8)
					*B(p.Add(a, v(u(d))+1)) = b(H)
					ah = i(u(e)>>16) | 192
					*B(p.Add(a, u(d))) = b(ah)
					h = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
				ag = i(u(e)>>8) | 128
				*B(p.Add(a, u(d))) = b(ag)
				h = 2
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
			h = 1
		}
		return h + f
	}
	if 127 < v(c) {
		if 16383 < v(c) {
			if 2097151 < v(c) {
				if 268435455 < v(c) {
					if v(c) < 4294966272 {
						if v(c) < 4294836224 {
							if v(c) < 4278190080 {
								*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
								X = 240
								*B(p.Add(a, u(l0))) = b(X)
								s = j(v(c) >> 8)
								*B(p.Add(a, v(u(l0))+3)) = b(s)
								t = j(v(c) >> 16)
								*B(p.Add(a, v(u(l0))+2)) = b(t)
								w = j(v(c) >> 24)
								*B(p.Add(a, v(u(l0))+1)) = b(w)
								return 5
							}
							*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(c)
							W = 254
							*B(p.Add(a, u(l0))) = b(W)
							q = j(v(c) >> 8)
							*B(p.Add(a, v(u(l0))+2)) = b(q)
							r = j(v(c) >> 16)
							*B(p.Add(a, v(u(l0))+1)) = b(r)
							return 4
						}
						*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(c)
						o = j(v(c) >> 8)
						*B(p.Add(a, v(u(l0))+1)) = b(o)
						V = i(u(base.I32_wrap_i64(c))>>16) & 253
						*B(p.Add(a, u(l0))) = b(V)
						return 3
					}
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(c)
					U = i(u(base.I32_wrap_i64(c))>>8) & 251
					*B(p.Add(a, u(l0))) = b(U)
					return 2
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(c)
				l = j(v(c) >> 8)
				*B(p.Add(a, v(u(l0))+2)) = b(l)
				n = j(v(c) >> 16)
				*B(p.Add(a, v(u(l0))+1)) = b(n)
				T = i(u(base.I32_wrap_i64(c))>>24) | 224
				*B(p.Add(a, u(l0))) = b(T)
				return 4
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(c)
			k = j(v(c) >> 8)
			*B(p.Add(a, v(u(l0))+1)) = b(k)
			S = i(u(base.I32_wrap_i64(c))>>16) | 192
			*B(p.Add(a, u(l0))) = b(S)
			return 3
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(c)
		R = i(u(base.I32_wrap_i64(c))>>8) | 128
		*B(p.Add(a, u(l0))) = b(R)
		return 2
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(c)
	return 1
}
func Fn54539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, c, e, aj, E, ak, F, al, am, G, an, ao, K, L, s, t i
	var n, ap, N, O, w, d, aq, ar, as, at, au, av, aw, P, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, o, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, q, a2 i
	var f, a3, a4, a5, a6, a7, a8, a9, Q, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, R, r, S, bq, T, V, W i
	var X, br, Y, x, Z, bs, l, y, aa, bt, bu, bv, ab, bw, bx, ac i
	var z, A, by, ad, bz, g, bA, bB, bC, ae, bD, C, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, af, bW i
	var bX, bY, bZ, b0, ag, b1 i
	var b2, b3, b4, b5, D, ah, b6, b7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aq, at, av, ay, aA, aD, aF, aH, aJ, aL, aN, aQ, aS, aV, aY, a3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, a8, bb, bd, bf, bh, bj, bm, bo, bt, bv, bF, bI, bK, bN, bP
	_, _, _, _ = bS, bU, bW, bZ
	ai = m.G0
	c = ai - 176
	m.G0 = c
	e = Fn53374(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if E != 0 {
		G = E
		goto h
	}
	ak = *I(p.Add(a, v(u(e))+20))
	F = Fn53406(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(e))+88))
	if F != am {
		goto i
	}
	G = F
h:
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 154, 1))))
	if ao != 1 {
		goto e
	}
	K = l1 + l2<<2 + -4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	s = L + 1
	if u(s) <= u(G) {
		goto e
	}
	t = *I(p.Add(a, k[39]))
	n = Fn52838(m, c+24, 3, 11968)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	if u(t) < 32769 {
		goto j
	}
	N = 4194304
k:
	if u(t) < 16385 {
		goto l
	}
	O = N
m:
	w = base.I32_div_u_s(O, t)
	d = n + 4
	aq = Fn9639(m, d, 1549412, 23)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *I(p.Add(a, v(u(e))+20))
	at = Fn8119(m, d, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn9639(m, d, 1544980, 13)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(e))+16))
	ax = Fn9478(m, P)
	a = m.M
	ay = Fn9639(m, d, P, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = Fn9639(m, d, 1539928, 19)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(e))+88))
	aD = Fn8119(m, d, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn9639(m, d, 159814, 6)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = Fn9639(m, d, 1516141, 4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if u(w) < u(s) {
		goto n
	}
	o = s
o:
	aJ = Fn8119(m, d, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = Fn9639(m, d, 159814, 6)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = Fn9639(m, d, 1539909, 18)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, u(K)))
	aQ = Fn8119(m, d, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = Fn9639(m, d, 1097538, 17)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aY = Fn59015(m, n)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn53481(m, e, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto e
	}
	q = Fn52838(m, c+24, 1, 11969)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	f = q + 4
	a3 = Fn9639(m, f, 1545983, 29)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	a5 = *I(p.Add(a, v(u(e))+20))
	a6 = Fn8119(m, f, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	a8 = Fn9639(m, f, 1544980, 13)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(e))+16))
	ba = Fn9478(m, Q)
	a = m.M
	bb = Fn9639(m, f, Q, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = Fn9639(m, f, 1516141, 4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	bf = Fn8119(m, f, o)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	bh = Fn9639(m, f, 159814, 6)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	bj = Fn9639(m, f, 1097538, 17)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	bo = Fn59015(m, q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
e:
	R = 16
	r = c + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	T = i(u(S)>>6) & 15
	if T != 0 {
		goto p
	}
	V = 16384
q:
	W = V & 130560
	X = bq<<(uint(R)%32)&-131072 | W
	br = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = i(u(S)>>1) & 15
	if Y != 0 {
		goto r
	}
	x = X & 16645632
	Z = W
s:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(x)
	bs = i(u(x) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(bs)
	*I(p.Add(a, u(r))) = Z | br&-131072
	if l2 == 0 {
		goto t
	}
	l = c + 28
	y = 0
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1+y<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aa
	bt = 0
	b4 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	bu = *I(p.Add(a, k[40]))
	bv = base.AtomicFence(m)
	b5 = base.I64_rem_u_s(base.I64_extend_i32_u(l0)*1048577+base.I64_extend_i32_u(i(u(aa)>>6))^1653893711, b4)
	ab = bu + base.I32_wrap_i64(b5)*9120
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(260), 4)))))
	bx = *I(p.Add(a, k[41]))
	if u(bw) < u(i(u(bx)>>1)) {
		goto v
	}
	ac = ab + 260
	z = 0
	A = 1
w:
	Fn57643(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 10000000
	ad = z + 1
	bz = m.G0
	g = bz - 16
	m.G0 = g
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	if D < 1 {
		goto f
	}
	ah = base.I64_div_u_s(D, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ah
	b6 = ah*3294967296 + D
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = u(b6)
	bA = m.G1
x:
	bB = Fn9094(m, g, g)
	a = m.M
	if bB != -1 {
		goto f
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bA+28)), 0, 4)))
	if bC == 27 {
		goto x
	}
f:
	m.G0 = g + 16
	ae = 1000
	bD = base.I32_div_u_s(A, ae)
	if bD*ae+-1 != z {
		goto y
	}
	C = Fn52838(m, c+24, 1, 11970)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150416
	bF = Fn9639(m, l, 1514737, 11)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	bH = base.I32_div_u_s(ad, i(100))
	bI = Fn8123(m, l, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	bK = Fn9639(m, l, 1514372, 13)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4)))))
	bN = Fn8123(m, l, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto d
	}
	bP = Fn9639(m, l, 166228, 14)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	bU = Fn59015(m, C)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
y:
	af = 1
	bW = 0
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4)))))
	bY = *I(p.Add(a, k[41]))
	if u(i(u(bY)>>(uint(af)%32))) <= u(bX) {
		z = ad
		A = A + af
		goto w
	}
v:
	bZ = Fn54531(m, c+24, 0, 64, 132, c+8, r, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ag = y + 1
	if ag != l2 {
		y = ag
		goto u
	}
t:
	Fn57643(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
g:
	m.G0 = c + 176
	return
a:
	return
i:
	Fn58989(m, 363129, 339549, 2084)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = 2097152
	goto k
l:
	O = 1048576
	goto m
b:
	aU = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn59015(m, n)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
n:
	o = (w + L) & (0 - w)
	goto o
c:
	bl = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn59015(m, q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
p:
	V = i(512) << (uint(T) % 32)
	goto q
r:
	x = X | 131072
	Z = i(512) << (uint(Y) % 32) & 130048
	goto s
d:
	bR = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = Fn59015(m, C)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
}
func Fn57106(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, X, Y, Z, aa, q, ab, ac, ad, ae, af, ag, E, ah, r, ai j
	var aj, ak, al j
	var am, c, an, ao, ap, F, s, G, e, H, t, K, w, x, aq, l i
	var L, d, N, ar, as, at, au, f, av, aw, ax, y, O, g, P, z i
	var Q, A, C, ay, n, R, D, az, aA, aB, aC, aD, aE, S, aF, aG i
	var aH, aI, T, aJ, aK, aL, aM, aN, W, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, o, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK i
	_, _, _, _, _, _, _, _ = aU, a1, a8, bh, bq, bt, bB, bJ
	h = l1
	am = m.G0
	c = am - 96
	m.G0 = c
	an = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if an == 1 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 340
	*I(p.Add(a, v(u(c))+40)) = 510257
	X = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = X
	Fn52839(m, l0+1224, c+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+44)) = 341
	*I(p.Add(a, v(u(c))+40)) = 510257
	Y = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = Y
	Fn52839(m, l0+1600, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	F = l0 + 1648
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = l0 + 1656
	if s == G {
		L = s
		goto h
	}
	e = s
l:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(h) < v(Z) {
		goto m
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	if v(h) < v(aa) {
		L = e
		goto h
	}
m:
	H = *I(p.Add(a, v(u(e))+4))
	if H == 0 {
		goto n
	}
	t = H
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if K != 0 {
		t = K
		goto o
	}
	l = t
p:
	if l != G {
		e = l
		goto l
	}
	d = l
q:
	N = l0 + 1656
	if d != N {
		goto r
	}
	Fn58989(m, 1470379, 510257, 344)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = Fn57280(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(bv))
	bw = base.AtomicLoad32_8u(m, l0, i(1628))
	if bw != 1 {
		goto s
	}
	bx = 0
	base.AtomicStore32_8(m, l0, i(1628), bx)
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	Fn57688(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto t
	}
	bB = 0
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bC + 1
s:
	bD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(bD))
	bE = base.AtomicLoad32_8u(m, l0, i(1252))
	if bE != 1 {
		goto u
	}
	bF = 0
	base.AtomicStore32_8(m, l0, i(1252), bF)
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 4)))
	Fn57688(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto v
	}
	bJ = 0
	bK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bK + 1
u:
	m.G0 = c + 96
	return o
w:
	o = 10
	goto d
k:
	Fn58989(m, 427958, 510257, 338)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	bj = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(bk))
	bl = base.AtomicLoad32_8u(m, l0, i(1252))
	if bl != 1 {
		goto x
	}
	bm = 0
	base.AtomicStore32_8(m, l0, i(1252), bm)
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 4)))
	Fn57688(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto y
	}
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = br + 1
x:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
c:
	ba = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(bb))
	bc = base.AtomicLoad32_8u(m, l0, i(1628))
	if bc != 1 {
		goto z
	}
	bd = 0
	base.AtomicStore32_8(m, l0, i(1628), bd)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	Fn57688(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto A
	}
	bh = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bi + 1
z:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto e
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	f = Fn57273(m, c+40, as, at, 2, au, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aw == 1 {
		goto B
	}
	o = 65
	goto d
h:
	d = L
	goto q
n:
	w = e
C:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aq {
		w = x
		goto C
	}
	l = x
	goto p
B:
	Fn57107(m, 373537)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if q == 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(F))+4))
	O = l0 + 1656
	if y == O {
		R = y
		goto i
	}
	g = y
D:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	if v(q) < v(ab) {
		goto E
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if v(q) < v(ac) {
		R = g
		goto i
	}
E:
	P = *I(p.Add(a, v(u(g))+4))
	if P == 0 {
		goto F
	}
	z = P
G:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Q != 0 {
		z = Q
		goto G
	}
	n = z
H:
	if n != O {
		g = n
		goto D
	}
	D = n
I:
	if D != N {
		goto J
	}
	Fn58989(m, 1470348, 510257, 356)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto f
	}
a:
	a7 = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn57280(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
g:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2864, 4)))
	T = Fn57108(m, l0, f, aI, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if T != 10 {
		o = T
		goto d
	}
	Fn57107(m, 332697)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn57272(m, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+2864))
	switch aM {
	case 0:
		W = 1
		goto j
	case 1:
		goto K
	default:
	}
	Fn58989(m, 0, 510257, 422)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
J:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4)))
	aB = *I(p.Add(a, v(u(d))+28))
	if aA == aB {
		goto g
	}
	aC = 0
	aD = *I(p.Add(a, k[42]))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 2412, 4)))
	if aE == aC {
		goto L
	}
	S = Fn57283(m, f, 1024, 512, l0+1900)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if S != 10 {
		o = S
		goto d
	}
L:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1792, 4)))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
i:
	D = R
	goto I
F:
	A = g
M:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A != ay {
		A = C
		goto M
	}
	n = C
	goto H
j:
	*I(p.Add(a, v(u(l0))+2864)) = W
	Fn57109(m, 376897)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8))), v(h))
	aP = i(*B(p.Add(a, v(u(d))+32)))
	if aP != 1 {
		goto N
	}
	Fn58989(m, 475378, 510257, 395)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
K:
	W = 0
	goto j
N:
	Fn57110(m, 376829)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = 399
	*I(p.Add(a, v(u(c))+32)) = 510257
	ad = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = ad
	Fn52839(m, l0+2688, c+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn57111(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = i(*B(p.Add(a, k[43])))
	*B(p.Add(a, k[44])) = b(aV)
	ae = j(*U(p.Add(a, v(u(l0))+2628)))
	*J(p.Add(a, k[45])) = ae
	af = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*J(p.Add(a, k[46])) = af
	ag = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	*J(p.Add(a, k[47])) = ag
	E = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < E {
		r = E
		goto O
	}
	ah = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	r = ah
O:
	ai = base.I64_div_u_s(r, j(496))
	*J(p.Add(a, k[48])) = r + ai<<4 + 12
	*J(p.Add(a, v(u(l0))+2736)) = 0
	aW = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(aW))
	aX = base.AtomicLoad32_8u(m, l0, i(2716))
	if aX != 1 {
		goto P
	}
	aY = 0
	base.AtomicStore32_8(m, l0, i(2716), aY)
	aZ = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = a2 + 1
P:
	a3 = i(*B(p.Add(a, v(u(l0))+1208)))
	if a3 != 1 {
		goto Q
	}
	Fn57521(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
Q:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2868, 4)))
	Fn57688(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto w
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57472(m *base.Module, l0 int32, l1 int32) int32 {
	var E u
	a := m.M
	var a6, b, F, a7, Z, a8, a9, ba, d, aa, r, G, bb, bc, bd, be i
	var bf, q, ab, bg, ac, bh, bi, ad, bj, ae, s, K, c, L, bk, bl i
	var bm, bn, bo, bp, bq, af, t, N, br, bs, bt, bu, ag, bv, bw, ah i
	var w, ai, bx, aj, by, ak, bz, bA, e, bB, bC, al, O, bD, bE, am i
	var bF, an, ao, ap, P, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, Q, aq, x, g, ar, as, y, at, au, av, aw, ax, R, bR j
	var ay, az, aA, bS, bT, S, aB, f, l, aC, aD, z, aE, aF, aG, aH j
	var aI, T, bU, aJ, aK, aL, V, aM, n, aN, aO, A, aP, aQ, aR, aS j
	var aT, W, bV, aU, aV, bW, bX, X, aW, C, o, aX, aY, D, aZ, a0 j
	var a1, a2, a3, Y, bY, a4, a5 j
	_, _, _, _, _, _, _, _ = ba, bf, bk, bo, bq, bt, bI, bM
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	bP = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	bQ = j(*U(p.Add(a, u(l1))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, b+104, F+16, b+127)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Z = b + 80
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	aq = 0
	x = bP + bQ*1048577 ^ 1653893711
	g = 32
	ar = j(v(x) >> (uint(g) % 64))
	as = j(v(Q) >> (uint(g) % 64))
	y = 4294967295
	at = x & y
	au = Q & y
	av = at * au
	aw = j(v(av)>>(uint(g)%64)) + at*as
	ax = aw&y + ar*au
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8))) = aq*Q + aq*x + ar*as + j(v(aw)>>(uint(g)%64)) + j(v(ax)>>(uint(g)%64))
	*J(p.Add(a, u(Z))) = ax<<(uint(g)%64) | av&y
	R = *J(p.Add(a, v(u(b))+104))
	bR = *J(p.Add(a, v(u(b))+88))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	ba = base.AtomicFence(m)
	ay = x - R*bR
	if v(ay) < v(R) {
		goto d
	}
	az = R
e:
	d = a9 + (a8+-1)&base.I32_wrap_i64(ay-az)*72
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aa < 1 {
		goto f
	}
	r = aa
g:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(r), base.Ui32(r+-1)))
	if G == r {
		goto h
	}
	if 0 < G {
		r = G
		goto g
	}
f:
	aA = base.I64_extend_i32_u(i(501420)) | 3921305141248
	*J(p.Add(a, v(u(b))+72)) = aA
	*J(p.Add(a, v(u(b))+104)) = aA
	Fn58609(m, d, 0, b+72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	bS = j(*U(p.Add(a, v(u(l1))+4)))
	bT = j(*U(p.Add(a, u(l1))))
	q = *I(p.Add(a, v(u(l0))+252))
	ab = q + 16
	Fn52871(m, b+104, ab, b+127)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = b + 48
	S = *J(p.Add(a, v(u(b))+112))
	aB = 0
	f = bS + bT*1048577 ^ 1653893711
	l = 32
	aC = j(v(f) >> (uint(l) % 64))
	aD = j(v(S) >> (uint(l) % 64))
	z = 4294967295
	aE = f & z
	aF = S & z
	aG = aE * aF
	aH = j(v(aG)>>(uint(l)%64)) + aE*aD
	aI = aH&z + aC*aF
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = aB*S + aB*f + aC*aD + j(v(aH)>>(uint(l)%64)) + j(v(aI)>>(uint(l)%64))
	*J(p.Add(a, u(ac))) = aI<<(uint(l)%64) | aG&z
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	bi = *I(p.Add(a, v(u(q))+44))
	T = *J(p.Add(a, v(u(b))+104))
	bU = *J(p.Add(a, v(u(b))+56))
	aJ = f - T*bU
	if v(aJ) < v(T) {
		goto j
	}
	aK = T
k:
	ad = bh + (bi+-1)&base.I32_wrap_i64(aJ-aK)*72
	if ad != d {
		goto l
	}
	w = d
m:
	bW = j(*U(p.Add(a, v(u(l1))+4)))
	bX = j(*U(p.Add(a, u(l1))))
	ai = *I(p.Add(a, v(u(l0))+252))
	Fn52871(m, b+104, ai+16, b+127)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	X = *J(p.Add(a, v(u(b))+112))
	aW = 0
	C = bW + bX*1048577 ^ 1653893711
	o = 32
	aX = j(v(C) >> (uint(o) % 64))
	aY = j(v(X) >> (uint(o) % 64))
	D = 4294967295
	aZ = C & D
	a0 = X & D
	a1 = aZ * a0
	a2 = j(v(a1)>>(uint(o)%64)) + aZ*aY
	a3 = a2&D + aX*a0
	*J(p.Add(a, v(u(b))+8)) = aW*X + aW*C + aX*aY + j(v(a2)>>(uint(o)%64)) + j(v(a3)>>(uint(o)%64))
	*J(p.Add(a, u(b))) = a3<<(uint(o)%64) | a1&D
	aj = 0
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	Y = *J(p.Add(a, v(u(b))+104))
	bY = *J(p.Add(a, v(u(b))+8))
	a4 = C - Y*bY
	if v(a4) < v(Y) {
		goto n
	}
	a5 = Y
o:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(by+base.I32_wrap_i64(a4-a5)<<2)), 0, 4)))
	if ak == 0 {
		P = aj
		goto b
	}
	bz = *I(p.Add(a, v(u(l1))+4))
	bA = *I(p.Add(a, u(l1)))
	e = ak
p:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bB != bA {
		goto q
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if bC == bz {
		goto r
	}
q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if al != 0 {
		e = al
		goto p
	}
	P = aj
b:
	bG = m.G1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+376)), 0, 4)))
	bI = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, w, i(20), 4))), base.Ui32(bH)))
	bJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(i(1))))
	if bJ|268435456 != -1 {
		goto s
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	Fn57688(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	bN = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bN + 1
s:
	m.G0 = b + 128
	return P
a:
	return 0
h:
	bc = 913
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 50, 2))) = h(bc)
	*I(p.Add(a, v(u(d))+40)) = 501420
	bd = m.G1
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+376)), 0, 4)))
	bf = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(be)))
	goto i
d:
	az = 0
	goto e
l:
	aL = base.I64_extend_i32_u(i(501319)) | 597000454144
	bj = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bj+376)), 0, 4)))
	K = d
	L = ad
	s = K
	c = L
t:
	bk = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, s, i(20), 4))), base.Ui32(ae)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(i(1))))
	if bl|268435456 != -1 {
		goto u
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn57688(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bp + 1
u:
	bq = base.AtomicFence(m)
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if af < 1 {
		goto v
	}
	t = af
w:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(t), base.Ui32(t+-1)))
	if N == t {
		goto x
	}
	if 0 < N {
		t = N
		goto w
	}
v:
	*J(p.Add(a, v(u(b))+40)) = aL
	*J(p.Add(a, v(u(b))+104)) = aL
	Fn58609(m, c, 0, b+40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
y:
	Fn52871(m, b+104, ab, b+127)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = b + 16
	V = *J(p.Add(a, v(u(b))+112))
	aM = 0
	n = 32
	aN = j(v(f) >> (uint(n) % 64))
	aO = j(v(V) >> (uint(n) % 64))
	A = 4294967295
	aP = f & A
	aQ = V & A
	aR = aP * aQ
	aS = j(v(aR)>>(uint(n)%64)) + aP*aO
	aT = aS&A + aN*aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = aM*V + aM*f + aN*aO + j(v(aS)>>(uint(n)%64)) + j(v(aT)>>(uint(n)%64))
	*J(p.Add(a, u(ag))) = aT<<(uint(n)%64) | aR&A
	bv = *I(p.Add(a, v(u(q))+48))
	bw = *I(p.Add(a, v(u(q))+44))
	W = *J(p.Add(a, v(u(b))+104))
	bV = *J(p.Add(a, v(u(b))+24))
	aU = f - W*bV
	if v(aU) < v(W) {
		goto z
	}
	aV = W
A:
	ah = bv + (bw+-1)&base.I32_wrap_i64(aU-aV)*72
	if ah != c {
		K = c
		L = ah
		s = K
		c = L
		goto t
	}
	w = c
	goto m
j:
	aK = 0
	goto k
x:
	bs = 139
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 2))) = h(bs)
	*I(p.Add(a, v(u(c))+40)) = 501319
	bt = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(ae)))
	goto y
z:
	aV = 0
	goto A
B:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a5 = 0
	goto o
r:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if u(O+-1) < 2 {
		goto c
	}
	if O == 5 {
		goto c
	}
	if O == 0 {
		goto B
	}
	Fn58989(m, 1434845, 501420, 867)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bE = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9112, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 14870628, 4)))
	an = 112
	if u(e) < u(am+bF*an+an) {
		goto C
	}
	ao = e
D:
	if u(am) <= u(e) {
		goto E
	}
	ap = e
F:
	P = ap
	goto b
C:
	ao = bE
	goto D
E:
	ap = ao
	goto F
}
func Fn57738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, J, K, s, t, L, j, N, l, n, e, O, aL, P, aM, aN i
	var Q, aO, R, w, T, aP, U, aQ, c, aR, V, aS, x, W, X, Y i
	var aT, Z, d, aa, aU, aV, aW, aX, ab, aY, ac, aZ, a0, a1, ad, ae i
	var a2, af, a3, ag, ah, a4, a5, y, ai, a6, a7, f, aj, ak, a8, al i
	var a9, ba, bb, bc, am, bd, be, an, ao, ap, aq, ar, bf, bg, g, as i
	var at, bh, z, au, bi, bj, bk, bl, av, bm, bn, aw, A, C, ax, bo i
	var o, D, bp, E, bq, ay, az, br, aA, aB, aC, bs, bt, bu, bv, aD i
	var bw, aE, bx, by, q, bz, bA, F, aF, aG, bB, bC, aH, bD, bE, r i
	var G, bF, aI, bG, bH, bI, bJ, aJ, bK, bL i
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))))
	J = aK << 8
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	s = J | K
	t = s + -1
	if l2 == t {
		goto a
	}
	L = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	N = l2 << 1
	l = l0 + (j - N)
	n = l + -12
	e = L - j
	O = n & e
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	P = l + -11
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 42, 1))))
	if aN < L {
		goto f
	}
	Q = -6
g:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+aL<<8+aM+Q)), 0, 1))))
	R = aO & 15
	if u(R) < 5 {
		goto h
	}
	w = l + -10
	T = w & e
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	U = l + -9
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	c = T + aP<<8 + aQ
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 42, 1))))
	if aR < 0 {
		goto i
	}
	V = -6
j:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 1))))
	x = aS & 15
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	X = 8
	Y = W<<(uint(X)%32) | i(u(W)>>(uint(X)%32))
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	if -1 < aT {
		goto k
	}
	Z = Y & 65535
	if Z != 0 {
		goto l
	}
	d = 0
m:
	aa = c + -5
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	aV = aU & 240
	*B(p.Add(a, u(aa))) = b(aV)
	if l1 == 0 {
		goto n
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-3)), 0, 1))))
	if aW&7 == 3 {
		goto o
	}
	Fn57769(m, l1, c, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
o:
	ab = d + -5
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	ac = x + 1
	aZ = aY&240 | ac
	*B(p.Add(a, u(ab))) = b(aZ)
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-3)), 0, 1))))
	if a0&7 == 3 {
		q = d
		goto c
	}
	Fn57769(m, l1, d, ac)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	q = d
c:
	bz = 0
	bA = *I(p.Add(a, k[39]))
	F = -1
	aF = (bA + F) & q
	*B(p.Add(a, u(U))) = b(aF)
	aG = 8
	bB = i(u(aF) >> (uint(aG) % 32))
	*B(p.Add(a, u(w))) = b(bB)
	bC = *I(p.Add(a, k[39]))
	aH = (bz - bC) & n
	bD = i(*B(p.Add(a, u(n))))
	bE = i(*B(p.Add(a, u(P))))
	r = aH + bD<<(uint(aG)%32) + bE
	G = R + F
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(aH)), 42, 1))))
	if F < bF {
		goto p
	}
	aI = r + -5
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	bH = bG&240 | G
	*B(p.Add(a, u(aI))) = b(bH)
	if l1 == 0 {
		goto a
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+-3)), 0, 1))))
	if bI&7 == 3 {
		goto a
	}
	Fn57769(m, l1, r, G)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	return
a:
	return
n:
	aE = d + -5
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	by = bx&240 | (x + 1)
	*B(p.Add(a, u(aE))) = b(by)
	q = d
	goto c
h:
	y = l0 + (l2^-1)<<1 + j + -8
	ai = y & e
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	f = ai + a6<<8 + a7
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 42, 1))))
	if aj < 0 {
		goto q
	}
	ak = -6
r:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+ak)), 0, 1))))
	if -1 < aj {
		goto s
	}
	al = f + -5
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	ba = a9 & 240
	*B(p.Add(a, u(al))) = b(ba)
	if l1 == 0 {
		goto d
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-3)), 0, 1))))
	if bb&7 == 3 {
		goto d
	}
	Fn57769(m, l1, f, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
d:
	an = 0
	ao = *I(p.Add(a, k[39]))
	ap = l0 + (ao - N)
	aq = ap + -12
	ar = aq & (an - ao)
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap+-11)), 0, 1))))
	g = ar + bf<<8 + bg
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 42, 1))))
	if as < an {
		goto t
	}
	at = -6
u:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+at)), 0, 1))))
	z = bh&15 + a8&15
	if -1 < as {
		goto v
	}
	au = g + -5
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	bj = bi&240 | z
	*B(p.Add(a, u(au))) = b(bj)
	if l1 == 0 {
		goto e
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-3)), 0, 1))))
	if bk&7 == 3 {
		goto e
	}
	Fn57769(m, l1, g, z)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
e:
	if u(s) <= u(l2+1) {
		goto w
	}
	aw = l0 - l2<<1 + -12
	A = aw
	C = aw
	ax = l2 ^ -1 + (J + K)
x:
	bo = 0
	o = *I(p.Add(a, k[39]))
	D = A + o
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	E = 8
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+1)), 0, 1))))
	ay = -1
	az = ((C+o)&(bo-o) + (bp<<(uint(E)%32) | bq)) & (o + ay)
	br = az<<(uint(E)%32) | i(u(az&65280)>>(uint(E)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(D+2)), 0, 2))) = h(br)
	aA = -2
	aB = ax + ay
	if aB != 0 {
		A = A + aA
		C = C + aA
		ax = aB
		goto x
	}
w:
	aC = 0
	bs = *I(p.Add(a, k[39]))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+(bs-s<<1)+-8)), 0, 2))) = h(aC)
	*B(p.Add(a, v(u(l0))+39)) = b(t)
	bt = i(u(t) >> 8)
	*B(p.Add(a, v(u(l0))+38)) = b(bt)
	if l1 == aC {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bv = *I(p.Add(a, k[39]))
	aD = l0 + 38
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bu+(bv+-1)&aD)), 0, 2))) = h(bw)
	goto a
f:
	Q = -5
	goto g
i:
	V = -5
	goto j
k:
	ad = -6
	ae = c + ad
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	af = 240
	a3 = a2 & af
	*B(p.Add(a, u(ae))) = b(a3)
	ag = c&e + Y&65535
	ah = ag + ad
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	a5 = a4&af | (x + 1)
	*B(p.Add(a, u(ah))) = b(a5)
	q = ag
	goto c
l:
	d = c&e + (j+-1)&(c+Z)
	goto m
b:
	return
q:
	ak = -5
	goto r
s:
	am = f + -6
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	be = bd & 240
	*B(p.Add(a, u(am))) = b(be)
	goto d
t:
	at = -5
	goto u
v:
	av = g + -6
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	bn = bm&240 | z
	*B(p.Add(a, u(av))) = b(bn)
	goto e
p:
	aJ = r + -6
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	bL = bK&240 | G
	*B(p.Add(a, u(aJ))) = b(bL)
	return
}
func Fn58755(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, g, x, y, z, A, C j
	var D, E, F, G, H, I, J, K, L, N, O, P, Q j
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, f i
	var d, e, ag, ah, ai, aj, ak, al, am, h i
	c = l1
	if 4294967295 < v(c) {
		Y = 255
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(Y)
		g = j(v(c) >> 32)
		if 549755813887 < v(c) {
			if 70368744177663 < v(c) {
				if 9007199254740991 < v(c) {
					if 1152921504606846975 < v(c) {
						if v(c) < 18446739675663040512 {
							if v(c) < 18446181123756130304 {
								if v(c) < 18374686479671623680 {
									*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(g)
									af = 240
									*B(p.Add(a, v(u(l0))+1)) = b(af)
									E = j(v(c) >> 40)
									*B(p.Add(a, v(u(l0))+4)) = b(E)
									F = j(v(c) >> 48)
									*B(p.Add(a, v(u(l0))+3)) = b(F)
									G = j(v(c) >> 56)
									*B(p.Add(a, v(u(l0))+2)) = b(G)
									f = 6
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(g)
									ae = 254
									*B(p.Add(a, v(u(l0))+1)) = b(ae)
									C = j(v(c) >> 40)
									*B(p.Add(a, v(u(l0))+3)) = b(C)
									D = j(v(c) >> 48)
									*B(p.Add(a, v(u(l0))+2)) = b(D)
									f = 5
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(g)
								A = j(v(c) >> 40)
								*B(p.Add(a, v(u(l0))+2)) = b(A)
								ad = base.I32_wrap_i64(j(v(c)>>48)) & 253
								*B(p.Add(a, v(u(l0))+1)) = b(ad)
								f = 4
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(g)
							ac = base.I32_wrap_i64(j(v(c)>>40)) & 251
							*B(p.Add(a, v(u(l0))+1)) = b(ac)
							f = 3
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(g)
						y = j(v(c) >> 40)
						*B(p.Add(a, v(u(l0))+3)) = b(y)
						z = j(v(c) >> 48)
						*B(p.Add(a, v(u(l0))+2)) = b(z)
						ab = base.I32_wrap_i64(j(v(c)>>56)) | 224
						*B(p.Add(a, v(u(l0))+1)) = b(ab)
						f = 5
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(g)
					x = j(v(c) >> 40)
					*B(p.Add(a, v(u(l0))+2)) = b(x)
					aa = base.I32_wrap_i64(j(v(c)>>48)) | 192
					*B(p.Add(a, v(u(l0))+1)) = b(aa)
					f = 4
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(g)
				Z = base.I32_wrap_i64(j(v(c)>>40)) | 128
				*B(p.Add(a, v(u(l0))+1)) = b(Z)
				f = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(g)
			f = 2
		}
		d = l0 + f
		e = base.I32_wrap_i64(c)
		if 127 < u(e) {
			if 16383 < u(e) {
				if 2097151 < u(e) {
					if 268435455 < u(e) {
						if u(e) < 4294966272 {
							if u(e) < 4294836224 {
								if u(e) < 4278190080 {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
									am = 240
									*B(p.Add(a, u(d))) = b(am)
									O = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+3)) = b(O)
									P = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+2)) = b(P)
									Q = j(v(c) >> 24)
									*B(p.Add(a, v(u(d))+1)) = b(Q)
									h = 5
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
									al = 254
									*B(p.Add(a, u(d))) = b(al)
									L = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+2)) = b(L)
									N = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+1)) = b(N)
									h = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
								K = j(v(c) >> 8)
								*B(p.Add(a, v(u(d))+1)) = b(K)
								ak = i(u(e)>>16) & 253
								*B(p.Add(a, u(d))) = b(ak)
								h = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
							aj = i(u(e)>>8) & 251
							*B(p.Add(a, u(d))) = b(aj)
							h = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
						I = j(v(c) >> 8)
						*B(p.Add(a, v(u(d))+2)) = b(I)
						J = j(v(c) >> 16)
						*B(p.Add(a, v(u(d))+1)) = b(J)
						ai = i(u(e)>>24) | 224
						*B(p.Add(a, u(d))) = b(ai)
						h = 4
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
					H = j(v(c) >> 8)
					*B(p.Add(a, v(u(d))+1)) = b(H)
					ah = i(u(e)>>16) | 192
					*B(p.Add(a, u(d))) = b(ah)
					h = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
				ag = i(u(e)>>8) | 128
				*B(p.Add(a, u(d))) = b(ag)
				h = 2
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
			h = 1
		}
		return h + f
	}
	if 127 < v(c) {
		if 16383 < v(c) {
			if 2097151 < v(c) {
				if 268435455 < v(c) {
					if v(c) < 4294966272 {
						if v(c) < 4294836224 {
							if v(c) < 4278190080 {
								*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
								X = 240
								*B(p.Add(a, u(l0))) = b(X)
								s = j(v(c) >> 8)
								*B(p.Add(a, v(u(l0))+3)) = b(s)
								t = j(v(c) >> 16)
								*B(p.Add(a, v(u(l0))+2)) = b(t)
								w = j(v(c) >> 24)
								*B(p.Add(a, v(u(l0))+1)) = b(w)
								return 5
							}
							*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(c)
							W = 254
							*B(p.Add(a, u(l0))) = b(W)
							q = j(v(c) >> 8)
							*B(p.Add(a, v(u(l0))+2)) = b(q)
							r = j(v(c) >> 16)
							*B(p.Add(a, v(u(l0))+1)) = b(r)
							return 4
						}
						*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(c)
						o = j(v(c) >> 8)
						*B(p.Add(a, v(u(l0))+1)) = b(o)
						V = i(u(base.I32_wrap_i64(c))>>16) & 253
						*B(p.Add(a, u(l0))) = b(V)
						return 3
					}
					*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(c)
					U = i(u(base.I32_wrap_i64(c))>>8) & 251
					*B(p.Add(a, u(l0))) = b(U)
					return 2
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(c)
				l = j(v(c) >> 8)
				*B(p.Add(a, v(u(l0))+2)) = b(l)
				n = j(v(c) >> 16)
				*B(p.Add(a, v(u(l0))+1)) = b(n)
				T = i(u(base.I32_wrap_i64(c))>>24) | 224
				*B(p.Add(a, u(l0))) = b(T)
				return 4
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(c)
			k = j(v(c) >> 8)
			*B(p.Add(a, v(u(l0))+1)) = b(k)
			S = i(u(base.I32_wrap_i64(c))>>16) | 192
			*B(p.Add(a, u(l0))) = b(S)
			return 3
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(c)
		R = i(u(base.I32_wrap_i64(c))>>8) | 128
		*B(p.Add(a, u(l0))) = b(R)
		return 2
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(c)
	return 1
}
func Fn58758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, ai, G, J, K, L, aj, ak, N, O, P, w, j, o, Q, s i
	var R, x, k, S, y, e, z, c, q, t, A, l, C, f, T, U i
	var V, W, al, am, an, ao, ap, aq, ar, X, as, at, g, d, au, av i
	var aw, ax, ay, Y, az, aA, n, aB, D, r, Z, aC, aa, ab, ac, E i
	var aD, ad, aE, ae, F, aF, af, aG, ag, aH i
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1089, 1))) = b(ah)
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	G = -3
	if u(G) < u(ai+G) {
		goto c
	}
	J = *I(p.Add(a, v(u(l3))+552))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 520, 4)))
	if u(K+280) < 513 {
		N = J
		O = K
		goto e
	}
	L = Fn53450(m, l3+544)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 520, 4)))
	N = L
	O = ak
e:
	P = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	j = (P - w) & l0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 5, 1))))
	Q = 16
	s = i(*B(p.Add(a, v(u(j))+4)))
	R = 24
	x = o<<(uint(Q)%32) | s<<(uint(R)%32)
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))))
	S = 8
	y = x | k<<(uint(S)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 7, 1))))
	z = y | e
	c = N + O
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 35, 1))))
	t = i(*B(p.Add(a, v(u(j))+34)))
	A = q<<(uint(Q)%32) | t<<(uint(R)%32)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 1))))
	C = A | l<<(uint(S)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 37, 1))))
	T = C | f
	if T != 0 {
		goto f
	}
	if u(w) < 32769 {
		goto g
	}
	U = 4194304
h:
	if u(w) < 16385 {
		goto i
	}
	V = U
j:
	W = base.I32_div_u_s(V, w)
	if u(z) < u(W) {
		goto k
	}
	if u(z) < u(W*3) {
		D = P
		goto l
	}
k:
	al = 20
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(al)
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(f)
	g = 2
a:
	d = c + g
	if 127 < u(z) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	n = 1
b:
	aB = *I(p.Add(a, v(u(l3))+1096))
	*I(p.Add(a, v(u(l3))+1096)) = aB + 1
	D = n + g
l:
	r = l2 - l1 + -4
	Z = 8
	aC = r<<(uint(Z)%32) | i(u(r&65280)>>(uint(Z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 2))) = h(aC)
	aa = D + 2
	ab = c + aa
	ac = aa + r
	if 280 < ac {
		goto o
	}
	if r == 0 {
		goto p
	}
	base.MemoryCopy(m, ab, l0+l1+2, r)
p:
	E = *I(p.Add(a, v(u(l3))+552))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 520, 4)))
	ad = c + ac - E
	*I(p.Add(a, v(u(E))+520)) = ad
	aE = *I(p.Add(a, v(u(l3))+560))
	ae = -16777217
	*I(p.Add(a, v(u(l3))+560)) = aE - aD&ae + ad&ae
	return
c:
	return
d:
	return
q:
	if 16383 < u(C) {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	an = l | 128
	*B(p.Add(a, v(u(c))+1)) = b(an)
	g = 3
	goto a
f:
	am = 20
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(am)
	if 127 < u(T) {
		goto q
	}
	goto m
g:
	U = 2097152
	goto h
i:
	V = 1048576
	goto j
r:
	if !(2097151 < u(A)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(l)
		ao = q | 192
		*B(p.Add(a, v(u(c))+1)) = b(ao)
		g = 4
		goto a
	}
	if !(15 < u(t&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(l)
		*B(p.Add(a, v(u(c))+2)) = b(q)
		ap = t | 224
		*B(p.Add(a, v(u(c))+1)) = b(ap)
		g = 5
		goto a
	}
	if !(u(C) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		aq = l & 251
		*B(p.Add(a, v(u(c))+1)) = b(aq)
		g = 3
		goto a
	}
	if !(u(A) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(l)
		ar = q & 253
		*B(p.Add(a, v(u(c))+1)) = b(ar)
		g = 4
		goto a
	}
	X = 255
	if t&X == X {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(l)
		*B(p.Add(a, v(u(c))+2)) = b(q)
		as = 254
		*B(p.Add(a, v(u(c))+1)) = b(as)
		g = 5
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(l)
	*B(p.Add(a, v(u(c))+3)) = b(q)
	*B(p.Add(a, v(u(c))+2)) = b(t)
	at = 240
	*B(p.Add(a, v(u(c))+1)) = b(at)
	g = 6
	goto a
n:
	if !(16383 < u(y)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		au = k | 128
		*B(p.Add(a, u(d))) = b(au)
		n = 2
		goto b
	}
	if !(2097151 < u(x)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(k)
		av = o | 192
		*B(p.Add(a, u(d))) = b(av)
		n = 3
		goto b
	}
	if !(15 < u(s&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(k)
		*B(p.Add(a, v(u(d))+1)) = b(o)
		aw = s | 224
		*B(p.Add(a, u(d))) = b(aw)
		n = 4
		goto b
	}
	if !(u(y) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		ax = k & 251
		*B(p.Add(a, u(d))) = b(ax)
		n = 2
		goto b
	}
	if !(u(x) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(k)
		ay = o & 253
		*B(p.Add(a, u(d))) = b(ay)
		n = 3
		goto b
	}
	Y = 255
	if s&Y == Y {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(k)
		*B(p.Add(a, v(u(d))+1)) = b(o)
		az = 254
		*B(p.Add(a, u(d))) = b(az)
		n = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(k)
	*B(p.Add(a, v(u(d))+2)) = b(o)
	*B(p.Add(a, v(u(d))+1)) = b(s)
	aA = 240
	*B(p.Add(a, u(d))) = b(aA)
	n = 5
	goto b
o:
	F = *I(p.Add(a, v(u(l3))+552))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 520, 4)))
	af = ab - F
	*I(p.Add(a, v(u(F))+520)) = af
	aG = *I(p.Add(a, v(u(l3))+560))
	ag = -16777217
	*I(p.Add(a, v(u(l3))+560)) = aG - aF&ag + af&ag
	Fn57535(m, l3, l0+l1+2, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn58937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, g, c, W, ax, h, ay, X, Y, s, t, az, Q, Z, w, d i
	var aA, aa, aB, aC, ab, ac, r, aD, aE, aF, k, l, aG, y, ad, aH i
	var aI, R, z, e, aJ, S, ae, aK, aL, af, ag, aM, ah, aN, aO, A i
	var C, D, ai, aP, E, aj, G, n, H, K, aQ, x, L, aR, aS, aT i
	var aU, aV, T, N, ak, o, al, aW, q, O, am, an, U, aX, ao, P i
	var ap, aY, V, aZ, aq, a0, ar, as i
	var at, a1, a2, a3 j
	var au, av, a4 f
	aw = m.G0
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = base.I32_wrap_i64(j(v(at) >> 8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
b:
	d = Fn9012(m, 24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	aa = 0
	*I(p.Add(a, u(d))) = aa
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = a2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aB
	au = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aC = *I(p.Add(a, v(u(l1))+12))
	av = base.F32_convert_i32_u(aC + 1)
	if c == aa {
		goto q
	}
	if base.F32_lt(base.F32_mul(au, base.F32_convert_i32_u(c)), av) == 0 {
		q = c
		O = w
		goto c
	}
q:
	ab = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ac = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(av, au)))
	if u(ac) < u(ab) {
		goto r
	}
	r = ac
s:
	if r == 1 {
		k = c
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	k = c
	l = r
f:
	if u(k) < u(l) {
		e = l
		goto u
	}
	if u(k) <= u(l) {
		goto a
	}
	aG = *I(p.Add(a, v(u(l1))+12))
	a4 = *F(p.Add(a, v(u(l1))+16))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aG), a4)))
	if u(k) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(k)) {
		goto g
	}
	if u(y) < 2 {
		goto v
	}
	ad = i(1) << (uint(32-base.I32_clz(y+-1)) % 32)
w:
	R = ad
x:
	if u(R) < u(l) {
		goto y
	}
	z = R
z:
	if u(k) <= u(z) {
		goto a
	}
	if z == 0 {
		goto A
	}
	e = z
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(as)
	*I(p.Add(a, u(l0))) = ar
	return
p:
	W = base.I32_popcnt(c)
	if 1 < u(W) {
		goto C
	}
	h = (c + -1) & g
i:
	ay = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ay+h<<2)), 0, 4)))
	if X == 0 {
		w = h
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if Y == 0 {
		w = h
		goto b
	}
	s = Y
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(W) {
		goto F
	}
	Q = t & (c + -1)
j:
	if Q != h {
		w = h
		goto b
	}
G:
	Z = *I(p.Add(a, u(s)))
	if Z != 0 {
		s = Z
		goto D
	}
	w = h
	goto b
C:
	if u(g) < u(c) {
		h = g
		goto i
	}
	ax = base.I32_rem_u_s(g, c)
	h = ax
	goto i
E:
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if a1 != at {
		goto G
	}
	ar = s
	as = 0
	goto h
F:
	if u(t) < u(c) {
		Q = t
		goto j
	}
	az = base.I32_rem_u_s(t, c)
	Q = az
	goto j
e:
	return
c:
	am = *I(p.Add(a, u(l1)))
	an = am + O<<2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if U != 0 {
		goto H
	}
	aX = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = aX
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(an))) = l1 + 8
	ao = *I(p.Add(a, u(d)))
	if ao == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = q + -1
	if q&ap != 0 {
		goto I
	}
	V = P & ap
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(am+V<<2)), 0, 4))) = d
k:
	aq = 1
	a0 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = a0 + aq
	ar = d
	as = aq
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	al = o + -1
	if o&al != 0 {
		goto J
	}
	q = o
	O = al & g
	goto c
K:
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ae
	if ah == 0 {
		A = ae
		goto L
	}
	aN = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ah, aN<<2)
	a = m.M
	aO = *I(p.Add(a, u(l1)))
	A = aO
L:
	*I(p.Add(a, v(u(l1))+4)) = e
	if S == 0 {
		goto M
	}
	base.MemoryFill(m, A, i(0), S)
M:
	C = *I(p.Add(a, v(u(l1))+8))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ai = base.I32_popcnt(e)
	if 1 < u(ai) {
		goto N
	}
	E = D & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4))) = l1 + 8
	aj = *I(p.Add(a, u(C)))
	if aj == 0 {
		goto a
	}
	G = E
	n = aj
	H = C
O:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(ai) {
		goto P
	}
	x = K & (e + -1)
n:
	if x != G {
		goto Q
	}
	T = G
	N = n
o:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ak != 0 {
		G = T
		n = ak
		H = N
		goto O
	}
	goto a
A:
	af = *I(p.Add(a, u(l1)))
	ag = 0
	*I(p.Add(a, u(l1))) = ag
	if af == ag {
		goto R
	}
	aM = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, af, aM<<2)
	a = m.M
R:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	aL = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = aw
	Fn9018(m, d, 24)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto e
r:
	r = ab
	goto s
t:
	aD = Fn7927(m, r)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	aF = *I(p.Add(a, v(u(l1))+4))
	k = aF
	l = aD
	goto f
g:
	aH = Fn7927(m, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	R = aH
	goto x
v:
	ad = y
	goto w
y:
	z = l
	goto z
B:
	S = e << 2
	ae = Fn9012(m, S)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	goto K
N:
	if u(D) < u(e) {
		E = D
		goto m
	}
	aP = base.I32_rem_u_s(D, e)
	E = aP
	goto m
P:
	if u(K) < u(e) {
		x = K
		goto n
	}
	aQ = base.I32_rem_u_s(K, e)
	x = aQ
	goto n
Q:
	L = A + x<<2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aR == 0 {
		*I(p.Add(a, u(L))) = H
		T = x
		N = n
		goto o
	}
	aS = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aS
	aT = *I(p.Add(a, u(L)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	*I(p.Add(a, u(n))) = aU
	aV = *I(p.Add(a, u(L)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = n
	T = G
	N = H
	goto o
J:
	if !(u(o) <= u(g)) {
		q = o
		O = g
		goto c
	}
	aW = base.I32_rem_u_s(g, o)
	q = o
	O = aW
	goto c
H:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(d))) = aZ
	*I(p.Add(a, u(U))) = d
	goto k
I:
	if u(P) < u(q) {
		V = P
		goto l
	}
	aY = base.I32_rem_u_s(P, q)
	V = aY
	goto l
}
func Fn65521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var ax, aa, ab, ay, c, f, az, aA, aB, ac, N, b, aC, aD, aE, aF i
	var ad, aG, D, E, F, G, aH, aI, aJ, ae, h, d, w, x, o, aK i
	var aL, aM, af, n, ag, aN, aO, aP, aQ, ah, O, H, P, Q, g, q i
	var aR, aS, aT, aU, ai, aj, R, k, l, ak, S, al, J, r, y, aV i
	var T, aW, aX, aY, am, s, K, L, z, t, aZ, e, a0, a1, a2, V i
	var W, a3, a4, X, a5, a6, an, a7, a8, a9, ba, ao, A, C, ap, Y i
	var bb, aq, ar, as, at, Z, au, av, aw j
	if l2 == 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aa = ax - l1
	ab = 4
	ay = base.I32_div_s(aa, ab)
	c = l1 + ay<<2
	if aa < ab {
		b = l1
		goto b
	}
	f = l1
p:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if az != 0 {
		b = f
		goto b
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	if aA != 0 {
		b = f
		goto b
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	if aB != 0 {
		b = f
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	if ac == 32 {
		goto q
	}
	if ac != 9 {
		b = f
		goto b
	}
q:
	N = f + 4
	if u(N) < u(c) {
		f = N
		goto p
	}
	b = N
b:
	if b == c {
		goto a
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aC != 0 {
		goto g
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if aD != 0 {
		goto g
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if aE != 0 {
		goto g
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if aF != 45 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = -1
	ad = b + 4
	if ad == c {
		goto a
	}
	h = 0
	d = ad
	w = 8
	x = 368547758
	o = 92233720
h:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aK != 0 {
		goto a
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if aM != 0 {
		goto a
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if af != 48 {
		goto r
	}
	n = d + 40
s:
	ag = n + -36
	if ag != c {
		goto t
	}
	ap = c
	Y = 0
u:
	*I(p.Add(a, u(l2))) = ap
	if h != 0 {
		goto v
	}
	aw = base.I64_extend_i32_s(0 - Y)
w:
	return aw
c:
	ap = A
	Y = C
	goto u
d:
	*I(p.Add(a, u(l3))) = 34
	if h != 0 {
		goto x
	}
	av = j(-9223372036854775807 - 1)
y:
	return av
l:
	return au
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 33
	au = 0
	goto l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	aG = i(*B(p.Add(a, u(b))))
	if aG != 0 {
		goto a
	}
	D = 15
	E = 737095516
	F = 184467440
	G = 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if aH != 0 {
		h = G
		d = b
		w = D
		x = E
		o = F
		goto h
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if aI != 0 {
		h = G
		d = b
		w = D
		x = E
		o = F
		goto h
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if aJ != 43 {
		h = G
		d = b
		w = D
		x = E
		o = F
		goto h
	}
	ae = b + 4
	if ae == c {
		goto a
	}
	h = G
	d = ae
	w = D
	x = E
	o = F
	goto h
m:
	if u(c) < u(O) {
		goto z
	}
	Q = O
A:
	if H == Q {
		k = H
		l = P
		goto B
	}
	g = H
	q = P
C:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aR != 0 {
		A = g
		C = q
		goto c
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	if aS != 0 {
		A = g
		C = q
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 1))))
	if aT != 0 {
		A = g
		C = q
		goto c
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+3)), 0, 1))))
	ai = (aU + -48) & 255
	if 9 < u(ai) {
		A = g
		C = q
		goto c
	}
	aj = q*10 + ai
	R = g + 4
	if R != Q {
		g = R
		q = aj
		goto C
	}
	k = R
	l = aj
B:
	if k == c {
		A = k
		C = l
		goto c
	}
	ak = k + 36
	if u(c) < u(ak) {
		goto D
	}
	S = ak
E:
	al = 0
	J = al
	r = al
F:
	y = k + J
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aV != 0 {
		z = r
		t = y
		goto i
	}
	T = k + J
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+1)), 0, 1))))
	if aW != 0 {
		z = r
		t = y
		goto i
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+2)), 0, 1))))
	if aX != 0 {
		z = r
		t = y
		goto i
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+3)), 0, 1))))
	am = (aY + -48) & 255
	if 9 < u(am) {
		z = r
		t = y
		goto i
	}
	s = r*10 + am
	K = J + 4
	L = k + K
	if L != S {
		J = K
		r = s
		goto F
	}
	if S != c {
		goto G
	}
	if K == 36 {
		goto e
	}
	z = s
	t = L
i:
	*I(p.Add(a, u(l2))) = t
	bb = j(*U(p.Add(a, base.MemoryEA(m, v(u((t-k)&-4)), 14051184, 4))))
	aq = bb*base.I64_extend_i32_u(l) + base.I64_extend_i32_u(z)
	if h != 0 {
		goto H
	}
	ar = 0 - aq
I:
	return ar
r:
	ah = (af + -48) & 255
	if 9 < u(ah) {
		goto a
	}
	O = d + 36
	H = d + 4
	P = ah
	goto m
J:
	O = n
	H = n + -36
	P = 0
	goto m
t:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aN != 0 {
		goto k
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-35)), 0, 1))))
	if aO != 0 {
		goto k
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-34)), 0, 1))))
	if aP != 0 {
		goto k
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-33)), 0, 1))))
	if aQ == 48 {
		n = n + 4
		goto s
	}
k:
	goto J
z:
	Q = c
	goto A
D:
	S = c
	goto E
f:
	*I(p.Add(a, u(l2))) = W
	Z = base.I64_extend_i32_u(s)*10 + base.I64_extend_i32_u(l)*10000000000 + base.I64_extend_i32_u(V)&255
	if h != 0 {
		au = Z
		goto l
	}
	if 9223372036854775808 < v(Z) {
		goto d
	}
	return 0 - Z
e:
	*I(p.Add(a, u(l2))) = L
	as = base.I64_extend_i32_u(l)*1000000000 + base.I64_extend_i32_u(s)
	if h != 0 {
		goto K
	}
	at = 0 - as
L:
	return at
G:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aZ != 0 {
		goto e
	}
	e = k + K
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if a0 != 0 {
		goto e
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if a1 != 0 {
		goto e
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	V = a2 + -48
	if 9 < u(V&255) {
		goto e
	}
	W = e + 4
	if W == c {
		goto f
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if a3 != 0 {
		goto f
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+5)), 0, 1))))
	if a4 != 0 {
		goto f
	}
	X = e + 6
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if a5 != 0 {
		goto f
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+7)), 0, 1))))
	an = a6 + -48
	if 9 < u(an&255) {
		goto f
	}
	*I(p.Add(a, u(l2))) = X
	if X == c {
		goto j
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+6)), 0, 1))))
	if a7 != 0 {
		goto j
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+7)), 0, 1))))
	if a8 != 0 {
		goto j
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 1))))
	if a9 != 0 {
		goto j
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+9)), 0, 1))))
	if u((ba+-48)&255) < 10 {
		goto d
	}
	if u(l) <= u(o) {
		goto n
	}
	goto d
H:
	ar = aq
	goto I
n:
	ao = an + V*10
	if l != o {
		goto o
	}
	if u(s) < u(x) {
		goto o
	}
	if u(w) < u(ao&255) {
		goto d
	}
o:
	return base.I64_extend_i32_u(s)*100 + base.I64_extend_i32_u(l)*100000000000 + base.I64_extend_i32_u(ao)&255
j:
	if u(o) < u(l) {
		goto d
	}
	goto n
K:
	at = as
	goto L
x:
	av = -1
	goto y
v:
	aw = base.I64_extend_i32_u(Y)
	goto w
}
